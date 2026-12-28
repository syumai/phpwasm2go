package p38

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p32"
	"unsafe"
)

func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b6 = Fn4587(m, b5, l2, b+216)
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
	Fn406(m, R, l2)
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
	Fn4506(m)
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
	bY = Fn4587(m, bX, l2, b+184)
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
	Fn406(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ah = l0
	goto f
e:
	b9 = 46101392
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
	cD = Fn23700(m, Z+16, L+16, bv)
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
	bz = Fn387(m, ay, by)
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
	ab = Fn398(m, l0)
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
	cN = Fn4587(m, cM, l2, b+248)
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
	cP = 46101392
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto Y
	}
	bD = F
Z:
	*(*int32)(unsafe.Add(a, _consts[4])) = bD
	cR = 46101744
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
	cf = Fn23700(m, T+16, H+16, bc)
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
	I = Fn379(m, bf, cg, a8, ch, l0, 0, 14)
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
	cq = Fn23700(m, X+16, K+16, bk)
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
	bp = Fn382(m, J, bn, ax, bo, bo)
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
	bB = Fn398(m, l0)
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
	Fn373(m, d, l1, base.B2i32(j == 2))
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
	Fn360(m, d)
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
	Fn389(m, d)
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
	Fn4614(m, ae)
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
	Fn5027(m, ae)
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
	Fn406(m, B, l2)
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
	Fn377(m, d, l1)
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
	Fn395(m, d)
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
	c9 = Fn23700(m, ag+16, l2+16, bN)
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
	Fn4519(m)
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
	Fn4520(m)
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
	Fn4520(m)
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
	Fn23505(m, aO, bT)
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
func Fn1123(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	if bl != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bm = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bm
	m.StepsLeft = b - 1
	Fn4555(m, bm, 4, 375, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = dv
C:
	m.StepsLeft = b - 1
	dw = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4552(m, bn, l0, dw)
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
	fe = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	ff = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	m.StepsLeft = b - 1
	fg = Fn4594(m, fe, l0, ff, r+16)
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
	Fn969(m, c)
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
	Fn4982(m, C)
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
	bs = Fn1009(m, l0, dA)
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
	c = Fn966(m, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = f
	af = 8848418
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
	am = 8940905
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
	ap = 8937905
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
	as = 8930532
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
	C = Fn5030(m, b6<<3)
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
	aA = Fn5030(m, b8)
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
	D = Fn5030(m, cc*6)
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
	cf = Fn5038(m, ce, cd*20+40)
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
	Fn4982(m, D)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aJ = Fn5030(m, d3)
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
	T = Fn5030(m, base.I32_wrap_i64(c9))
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
	Y = Fn5038(m, 1, W+2)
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
	k = Fn5038(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	d = i + 12
	m.StepsLeft = b - 1
	cr = Fn957(m, d)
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
	df = Fn960(m, d)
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
	dg = Fn960(m, d)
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
	di = Fn960(m, d)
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
	cu = Fn957(m, d)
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
	dm = Fn960(m, d)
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
	dn = Fn960(m, d)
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
	dp = Fn960(m, d)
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
	cC = Fn959(m, cB)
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
	cE = Fn959(m, cB)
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
	Fn956(m, k)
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
	eO = Fn23706(m, eI, eM+eN)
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
	Fn4982(m, T)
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
	Fn4982(m, cq)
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
	E = Fn5030(m, base.I32_wrap_i64(cY)*12)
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
	cl = Fn5030(m, cj<<4)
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
	Fn4982(m, E)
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
	Q = Fn5030(m, base.I32_wrap_i64(c6))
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
	Fn4982(m, Q)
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
	cM = Fn5003(m)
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
	e1 = Fn23706(m, cH, eZ+e0)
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
	eS = Fn968(m, c, eQ, 0, eR)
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
	e5 = Fn968(m, c, e3, 1, e4)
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
	ba = Fn5030(m, Z+1)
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
func Fn2925(m *base.Module, l0 int32, l1 int32) {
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
	a6 = Fn708(m, U, a5)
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
	Fn691(m, as, at, 0, av, au)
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
	f = Fn5033(m, B, 1, 0)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn5033(m, B, 4, 0)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5033(m, B, 4, 0)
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
	F = Fn5030(m, L&-8+24)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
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
	Fn690(m, a4, -1)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8724755, c)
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
	Fn23443(m, 0, 2, 8760994, c+320)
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
	Fn23443(m, bB, 2, 8644260, c+304)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+192)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+192)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
aw:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+208)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+224)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+240)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+240)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
at:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+256)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+256)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+272)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+272)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
ar:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+288)) = y
	m.StepsLeft = a - 1
	Fn4525(m, 8643536, c+288)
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
	eB = Fn4722(m, T)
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
	ez = Fn4722(m, R)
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
	Fn2926(m, aY, 4, aW, al+p)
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
	Fn2926(m, aV, 4, 0, ak+p)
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
	Fn2926(m, aT, 2, aR, aj+p)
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
	Fn2926(m, aQ, 1, 0, ai+p)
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
	bM = Fn4723(m, aI)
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
	Fn4982(m, H)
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
	bG = Fn4723(m, aF)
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
	Fn4982(m, G)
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
	Fn23443(m, 0, 2, 8644101, c+176)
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
	Fn23443(m, bS, 2, 8796233, c+160)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8469757, c+96)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+148)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = E
	m.StepsLeft = a - 1
	Fn4525(m, 8476152, c+144)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = E
	m.StepsLeft = a - 1
	Fn4525(m, 8476152, c+112)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4525(m, 8848019, 0)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = E
	m.StepsLeft = a - 1
	Fn4525(m, 8476152, c+80)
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
	Fn23443(m, 0, 2, 8763260, c+16)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8993726, c+32)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
bN:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8993726, c - -64)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
bO:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8470150, c+48)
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
	dZ = Fn4719(m, a2)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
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
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = q
	m.StepsLeft = a - 1
	Fn4525(m, 8993726, c+128)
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
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn6657(m)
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
	bo = Fn6307(m, 8447744)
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
	dd = Fn6788(m, l0, bo)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gw = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 103, gw, gw)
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
	Fn6658(m, q)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(b, uint32(g)+44))
	m.StepsLeft = a - 1
	Fn11758(m, jY, 9059171, 0)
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
	Fn6261(m, h)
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
	j6 = Fn6360(m, gD, 13, 8742849, g+16)
	b = m.M
	a = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = 9013479
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = gD
	m.StepsLeft = a - 1
	Fn11748(m, 2, g)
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
	Fn11758(m, kh, 9059171, gJ)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	Fn11758(m, kj, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	db = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524295, db, db)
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
	G = Fn6245(m, 3156, 3157)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dc = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524302, dc, dc)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	gx = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524295, gx, gx)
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
	gW = Fn6659(m, e, 512)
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
	gZ = Fn6343(m, H, u, 511)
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
	aE = Fn23713(m, u)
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
	Fn6658(m, e)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn11758(m, he, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, f)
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
	jP = Fn6659(m, e, be+512)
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
	Fn6330(m, do)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g8 = Fn6343(m, ae, u, 511)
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
	dp = Fn23713(m, u)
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
	eu = 8805772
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
	eP = 8711423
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
	a2 = 8879143
	m.StepsLeft = a - 1
	Fn23540(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fr = Fn23705(m, a2, 61)
	b = m.M
	a = m.StepsLeft
	if a2 == fr {
		goto bl
	}
	co = fr - a2
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(co)+uint32(_consts[11]))))
	if iz != 0 {
		ax = aw
		goto h
	}
	cp = *(*int32)(unsafe.Add(b, _consts[12]))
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
	iA = Fn23715(m, a2, cq, co)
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
	iJ = Fn6805(m, l0, P, c+48, X)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dW = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 100, dW, dW)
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
	hF = Fn6805(m, l0, dX, c+44, aO)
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
	dZ = Fn6781(m, l0, dY)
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
	d0 = Fn6788(m, l0, dY)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	d1 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 103, d1, d1)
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
	hM = Fn6659(m, e, 512)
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
	gb = Fn23705(m, t, ga)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	gd = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 122, gd, gd)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = v
	m.StepsLeft = a - 1
	Fn11752(m, 14, 101, 8512403, c+32)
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
	eF = 8711423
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
	A = Fn11754(m, 12, 9059171, 0)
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
	e9 = Fn6307(m, C)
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
	h9 = Fn6805(m, l0, P, A+8, as)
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
	ff = Fn6781(m, l0, P)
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
	fg = Fn6788(m, l0, P)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	fh = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 103, fh, fh)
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
	ii = Fn6273(m, E, A)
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
	au = Fn6249(m, ik, A)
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
	Fn11758(m, ir, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(b, uint32(au)+8))
	m.StepsLeft = a - 1
	Fn11758(m, it, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, au, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524302, fq, fq)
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
	iM = Fn23713(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	iN = Fn23713(m, B)
	b = m.M
	a = m.StepsLeft
	x = iM + iN + 2
	m.StepsLeft = a - 1
	y = Fn11754(m, x, 9059171, 0)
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
	iR = Fn23713(m, fH)
	b = m.M
	a = m.StepsLeft
	iS = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if iS != 0 {
		goto cG
	}
cH:
	a5 = 8962456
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
	iX = Fn23713(m, cB)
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
	i0 = Fn23713(m, cE)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn11758(m, B, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 125, fV, fV)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, ab, 9059171, 0)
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
	Fn11758(m, B, 9059171, 0)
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
	iT = Fn23713(m, y)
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
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[13]))))
	if fN == 0 {
		goto cT
	}
	*(*uint8)(unsafe.Add(b, uint32(fM))) = uint8(fN)
	cy = Z + 1
	if Y^-1+x != cy {
		Z = cy
		goto cS
	}
	cz = Z + 8962457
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
	a8 = Fn6792(m, ab, 8554562)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, ab, 9059171, 0)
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
	ji = Fn6659(m, e, 512)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562601)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	fZ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524303, fZ, fZ)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	jn = Fn6327(m, a8)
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
	fW = Fn6265(m, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	fX = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, fX, 8562601)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fY = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524303, fY, fY)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	je = Fn6327(m, a8)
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
	jg = Fn6273(m, a9, k)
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
	gp = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if base.B2i32(cN == 0)|base.B2i32(cN != gp) != 0 {
		cR = cN
		cS = gp
		goto al
	}
	cO = t + 1
	cP = 8743290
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
	gr = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if base.B2i32(cT == 0)|base.B2i32(cT != gr) != 0 {
		cX = cT
		cY = gr
		goto am
	}
	cU = t + 1
	cV = 8632456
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
	gt = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	if base.B2i32(c0 == cZ)|base.B2i32(c0 != gt) != 0 {
		c4 = c0
		c5 = gt
		goto an
	}
	c1 = t + 1
	c2 = 8536298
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
	Fn11758(m, jM, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gv = Fn6307(m, aB)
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
	jI = Fn6808(m, aB, de)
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
	jK = Fn6808(m, aB, df)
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
	Fn6330(m, gz)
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
	gF = *(*int32)(unsafe.Add(b, _consts[17]))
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
	gG = 45636824
	*(*int32)(unsafe.Add(b, _consts[17])) = gG
	gH = gG
	goto dd
aC:
	c9 = 0
	da = g
	goto q
}
func Fn8395(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn14887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bH, cV, eI, aJ, y, eJ, eK, aK, eL, cW, cX, bI, bJ, cY, cZ int32
	var eM, eN, c0, aL, c1, aM, c2, eO, bK, c3, aN, eP, V, eQ, c4, c5 int32
	var c6, eR, eS, aO, aP, aQ, aR, aS, eT, W, X, eU, c, r, eV, c7 int32
	var Y, c8, c9, eW, eX, eY, eZ, e0, z, e1, A, e2, aT, e3, e4, e5 int32
	var e6, e7, e8, da, e9, fa, fb, fc, fd, Z, db, dc, dd, B, fe, ff int32
	var f, de, df, dg, dh, bL, bM, bN, bO, di, fg, dj, k, l, aa, n int32
	var C, bP, bQ, aU, D, dk, dl, fh, fi, O, dm, fj, fk, P, aV, fl int32
	var dn, fm, bR, fn, fo, ab, ac, do, fp, dp, fq, s, ad, dq, fr, bS int32
	var bT, bU, fs, dr, ds, dt, d, E, F, G, j, ft, fu, bV, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, du, dv, fR, dw, fS, dx, dy, fT, fU, dz, dA, dB int32
	var ae, H, fV, fW, fX, dC, fY, fZ, f0, dD, f1, f2, f3, dE, f4, f5 int32
	var bW, f6, f7, f8, bX, af, dF, aW, bY, f9, I, bZ, b0, b1, aX, b2 int32
	var ga, aY, gb, gc, gd, ge, gf, gg, dG, gh, gi, gj, gk, gl, ag, b3 int32
	var dH, gm, gn, dI, b4, t, b5, u, gp, aZ, gq, gr, gs, gt, gu, gv int32
	var dJ, gw, gx, gy, gz, gA, ah, b6, ai, gB, a0, gC, gD, gE, gF, gG int32
	var gH, dK, gI, gJ, gK, gL, gM, aj, b7, dL, gN, gO, gP, dM, Q, gQ int32
	var gR, a1, ak, b8, al, v, am, a2, gS, gT, gU, gV, gW, gX, dN, gY int32
	var gZ, g0, g1, g2, an, dO, ao, g3, a3, o, e, R, ap, p, h, w int32
	var dP, dQ, dR, dS, g4, g5, dT, dU, dV, dW, a4, b9, ca, a5, g6, g7 int32
	var dX, cb, cc, g8, g9, dY, a6, cd, ce, a7, ha, hb, dZ, hc, d0, a8 int32
	var a9, cf, cg, ba, hd, he, hf, d1, hg, d2, bb, aq, hh, d3, hi, hj int32
	var d4, hk, hl, hm, d5, d6, d7, d8, bc, bd, be, bf, bg, bh, bi, hn int32
	var ch, ar, J, ho, bj, hp, hq, hr, hs, ht, hu, d9, hv, hw, hx, hy int32
	var hz, as, S, hA, ci, bk, hB, hC, hD, hE, bl, bm, bn, bo, ea, hF int32
	var at, cj, ck, hG, hH, eb, cl, cm, cn, hI, hJ, ec, co, cp, cq, hK int32
	var hL, ed, cr, cs, ct, hM, hN, ee, cu, hO, hP, cv, au, K, ef, bp int32
	var hQ, hR, hS, hT, hU, hV, eg, hW, hX, hY, hZ, h0, av, T, h1, h2 int32
	var h3, cw, h4, h5, h6, h7, eh, h8, h9, ia, ei, ib, ic, id, cx, aw int32
	var L, ej, bq, ie, ig, ih, ii, ij, ik, ek, il, im, in, io, ip, ax int32
	var ay, iq, cy, cz, ir, is, it, br, bs, bt, cA, cB, iu, iv, el, cC int32
	var cD, cE, iw, ix, em, cF, cG, cH, iy, iz, en, cI, iA, iB, iC, cJ int32
	var az, N, eo, bu, iD, iE, iF, iG, iH, iI, ep, iJ, iK, iL, iM, iN int32
	var aA, eq, iO, iP, bv, bw, iQ, cK, cL, i, er, q, aB, es, et, bx int32
	var U, by, iR, iS, iT, iU, iV, iW, eu, iX, iY, iZ, i0, i1, aC, bz int32
	var ev, bA, bB, i2, i3, i4, i5, i6, i7, ew, i8, i9, ja, jb, jc, aD int32
	var cM, ex, jd, je, jf, jg, cN, ey, ez, eA, cO, bC, cP, aE, bD, bE int32
	var jh, ji, jj, jk, jl, jm, eB, jn, jo, jp, jq, jr, aF, cQ, bF, js int32
	var jt, ju, jv, jw, jx, eC, jy, jz, jA, jB, jC, aG, cR, eD, jD, jE int32
	var aH, jF, jG, cS, x, eE, jH, jI, jJ, jK, eF, jL, jM, jN, jO, jP int32
	var jQ, bG, jR, cT, jS, jT, jU, jV, jW, eG, eH, jX, jY, cU, jZ, j0 int32
	var aI, j1, j2, j3, j4, j5 int32
	_, _, _, _, _, _ = fn, ft, jJ, jM, jP, jZ
	g = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bH-4) <= 4294967292 {
		goto ae
	}
	aJ = l0 + 48
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eJ == 8 {
		goto af
	}
	bK = y
ag:
	c3 = 1
	if bK != 0 {
		goto ah
	}
	aO = 9
	aP = aJ
	aQ = 18
	aR = g
	aS = c3
y:
	m.StepsLeft = b - 1
	Fn691(m, aO, aS, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	eU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = *(*int32)(unsafe.Add(a, uint32(eU-40)))
	m.StepsLeft = b - 1
	r = Fn14874(m, X, 2)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if r == 0 {
		goto ai
	}
	if W != 0 {
		goto aj
	}
	c7 = 0
ak:
	Y = 0
	if base.B2i32(c == Y)|base.B2i32(r == Y) != 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < c8 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn14472(m, 8959258, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
f:
	j4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	m.T0[j4].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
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
	cV = 1
	m.StepsLeft = b - 1
	Fn690(m, cV, 3)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		aO = cV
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
	eS = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aO = 3
	aP = aJ
	aQ = 0
	aR = eS + 16
	aS = c3
	goto y
z:
	aN = 1
	if bH == aN {
		W = aN
		X = g
		goto e
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eP != 1 {
		goto ao
	}
	V = 0
ap:
	if bH != 3 {
		W = aN
		X = V
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch eQ - 2 {
	case 0:
		goto an
	case 1:
		W = aN
		X = V
		goto e
	default:
	}
	c4 = 3
	c5 = l0 + 80
	m.StepsLeft = b - 1
	c6 = Fn712(m, c5, c4)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if c6 == 2 {
		goto aq
	}
	W = base.B2i32(c6 != 0)
	X = V
	goto e
af:
	if y == 0 {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	if aK == y {
		goto z
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if eL&1 != 0 {
		goto ar
	}
	c0 = aK
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	c1 = base.B2i32(aL == y)
	if aL == y {
		aM = c1
		goto A
	}
	if aL != 0 {
		c0 = aL
		goto as
	}
	aM = c1
A:
	c2 = aM
at:
	if c2 != 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, _consts[18]))
	bK = eO
	goto ag
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if cW == 0 {
		goto au
	}
	cX = cW + 1
	bI = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = cX - 1
	cY = 0
	cZ = base.B2i32(bJ != cY)
	if bJ == cY {
		aM = cZ
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+bI)))
	if eN != y {
		cX = bJ
		bI = bI + 4
		goto av
	}
	aM = cZ
	goto A
au:
	c2 = 0
	goto at
ao:
	V = l0 - -64
	goto ap
aq:
	aO = 9
	aP = c5
	aQ = 2
	aR = 0
	aS = c4
	goto y
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
aj:
	c7 = -1
	goto ak
aw:
	m.StepsLeft = b - 1
	eX = Fn14467(m, c8, c9)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX != 0 {
		goto ax
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if e0 != 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc < 3 {
		B = 1
		goto az
	}
	if uint32(dc) < 17 {
		goto aA
	}
	dd = 8
aB:
	B = dd
az:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if fe != 0 {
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
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if int32(1)<<(uint(B)%32) < ff {
		goto d
	}
	f = B
g:
	de = 1
	switch c7 + de {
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
	Fn14477(m, c)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto f
al:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < c9 {
		goto aw
	}
	goto am
ax:
	m.StepsLeft = b - 1
	Fn14472(m, 8707290, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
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
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e1 <= z {
		goto aI
	}
	A = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e2 <= A {
		goto aK
	}
	aT = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if z < e3 {
		Z = aT
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if e4 < z {
		Z = aT
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if A < e5 {
		Z = aT
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if e6 < A {
		Z = aT
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if e7 != 0 {
		goto aL
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+z<<2)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc+A))))
	Z = fd
h:
	db = Z
aM:
	if db&2130706432 == 0 {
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
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	da = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+z<<(uint(da)%32))))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+A<<(uint(da)%32))))
	db = fa
	goto aM
aA:
	dd = 4
	goto aB
B:
	dk = bP & base.B2i32(D == 3)
	if dk != 0 {
		goto aN
	}
	dl = 0
aO:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = base.I32_div_s(fh*f+31, int32(32))
	O = fi << 2
	dm = 1
	if uint32(dm) < uint32(D-dm) {
		bT = g
		bU = D
		goto C
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if fj != 0 {
		dr = g
		ds = D
		dt = g
		goto J
	}
	fk = m.G0
	P = fk - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	m.StepsLeft = b - 1
	aV = Fn23485(m, 8745591, P+12)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if dn == 0 {
		s = aV
		goto i
	}
	m.StepsLeft = b - 1
	fm = Fn23551(m, dn+16)
	a = m.M
	b = m.StepsLeft
	bR = 0
	if base.B2i32(fm == bR)|base.B2i32(aV == bR) == bR {
		goto aP
	}
	ab = aV
aQ:
	ac = *(*int32)(unsafe.Add(a, uint32(P)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if do&64 != 0 {
		s = ab
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	dp = fp - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		s = ab
		goto i
	}
	if do&128 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn4982(m, ac)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	s = ab
i:
	m.G0 = P + 16
	if s == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	dq = Fn14545(m, s)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if dq != 0 {
		goto aT
	}
	bS = 0
	switch f - 4 {
	case 0, 4:
		bT = s
		bU = bS
		goto C
	default:
		d = r
		E = bS
		F = s
		G = bS
		j = g
	}
D:
	m.StepsLeft = b - 1
	ft = Fn14561(m, 8856321, 2, d)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bV = aa + aU + dl + 14
	m.StepsLeft = b - 1
	Fn14788(m, d, j+bV)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14789(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14789(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, bV)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, aa)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn14788(m, d, fA)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn14788(m, d, fC)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14789(m, d, 1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14789(m, d, f)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, G)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, j)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, int32(uint32(aU)>>2))
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if aa == 108 {
		goto aU
	}
	if dk == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, l)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dx = n
	dy = k
aW:
	m.StepsLeft = b - 1
	Fn14788(m, d, dx)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, dy)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
aV:
	if bQ == 0 {
		goto K
	}
	dz = int32(1) << (uint(f) % 32)
	dA = 0
	if dA < dz {
		goto aX
	}
	dB = dA
aY:
	ae = c + 2064
	H = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == H {
		goto K
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H < fV {
		goto a0
	}
	dE = 0
	m.StepsLeft = b - 1
	Fn14552(m, dE, d)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bW = dE
L:
	m.StepsLeft = b - 1
	Fn14552(m, bW&255, d)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ae = ae + 4
	H = H + 1
	goto aZ
E:
	di = 0
	fg = base.B2i32(uint32(f) < 9)
	if uint32(f) < 9 {
		goto a1
	}
	dj = di
a2:
	k = bO
	l = bN
	aa = 40
	n = bM
	C = di
	bP = 1
	bQ = fg
	aU = dj
	D = bL
	goto B
M:
	bL = dg
	bM = Y
	bN = dh
	bO = g
	goto E
N:
	dg = df
	dh = 0
	goto M
F:
	df = 0
	goto N
O:
	bL = 3
	bM = 2016
	bN = 63488
	bO = 31
	goto E
aE:
	if f == 32 {
		goto a3
	}
	if f != 16 {
		goto F
	}
	goto O
P:
	dg = 2
	dh = 0
	goto M
aG:
	if f != 4 {
		goto d
	}
	goto P
aF:
	if f == 8 {
		df = 1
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
		bL = de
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
a3:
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
a1:
	dj = int32(4) << (uint(f) % 32)
	goto a2
aN:
	dl = 12
	goto aO
J:
	d = r
	E = 0
	F = dr
	G = ds
	j = dt
	goto D
C:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = bT
	ds = bU
	dt = fs * O
	goto J
aP:
	m.StepsLeft = b - 1
	fn = Fn23659(m, aV)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ab = 0
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn23726(m, ac)
	a = m.M
	b = m.StepsLeft
	s = ab
	goto i
aS:
	ad = 0
	switch f - 4 {
	case 0, 4:
		bT = ad
		bU = ad
		goto C
	default:
		d = r
		E = ad
		F = ad
		G = ad
		j = g
		goto D
	}
aT:
	d = dq
	E = r
	F = s
	G = D
	j = g
	goto D
aU:
	m.StepsLeft = b - 1
	Fn14788(m, d, l)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, n)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, k)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, C)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, 1934772034)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	du = 10
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn14788(m, d, dv)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dw = du - 1
	if dw != 0 {
		du = dw
		goto a4
	}
	dx = dv
	dy = 0
	goto aW
K:
	switch f - 4 {
	case 0:
		goto a5
	case 1, 2, 3:
		goto b
	case 4:
		goto a6
	default:
	}
	if f == 32 {
		goto a7
	}
	if f == 16 {
		goto a8
	}
	if f == 24 {
		goto a9
	}
	if f != 1 {
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = f8
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX <= 0 {
		x = j
		goto c
	}
	af = bX - 1
	dF = 0
	aW = dF
	bY = dF
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW < f9 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn14790(m, d, O-bY)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	bX = af
	goto ba
aX:
	dB = dz
	goto aY
a0:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if fW != 0 {
		goto bd
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	dC = fX
be:
	m.StepsLeft = b - 1
	Fn14552(m, dC&255, d)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if fZ != 0 {
		goto bf
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae-1024)))
	dD = f0
bg:
	m.StepsLeft = b - 1
	Fn14552(m, dD&255, d)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if f2 != 0 {
		goto bh
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ae-2048)))
	bW = f3
	goto L
bd:
	dC = H
	goto be
bf:
	dD = int32(uint32(H) >> 8)
	goto bg
bh:
	bW = int32(uint32(H) >> 16)
	goto L
G:
	if aI == 0 {
		goto d
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	m.StepsLeft = b - 1
	m.T0[j1].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto d
Q:
	eH = 0
	if base.B2i32(E == 0)|base.B2i32(eG == eH) == eH {
		goto bi
	}
	cU = E
bj:
	if F == 0 {
		aI = cU
		goto G
	}
	m.StepsLeft = b - 1
	jZ = Fn23659(m, F)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	aI = cU
	goto G
c:
	eE = 1
	if uint32(G-eE) <= uint32(eE) {
		goto bk
	}
bl:
	if F == 0 {
		aI = E
		goto G
	}
	m.StepsLeft = b - 1
	jP = Fn14563(m, d, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn5042(m, 1024)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if bG != 0 {
		goto R
	}
bm:
	eG = 1
	goto Q
b:
	eG = base.B2i32(F != 0)
	goto Q
bn:
	cK = dI
	cL = j
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK <= 0 {
		x = cL
		goto c
	}
	i = cK - 1
	er = 0
	q = er
	aB = er
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q < es {
		goto bq
	}
	if aB < 0 {
		goto b
	}
	aH = aB
j:
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	cK = i
	cL = aH + cL + 2
	goto bo
k:
	m.StepsLeft = b - 1
	Fn4982(m, Q)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	x = bw
	goto c
br:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = iC
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ <= 0 {
		x = j
		goto c
	}
	az = cJ - 1
	N = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < eo {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn14790(m, d, O-eo)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	cJ = az
	goto bs
a8:
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = id
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx <= 0 {
		x = j
		goto c
	}
	aw = cx - 1
	L = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L < ej {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn14790(m, d, O-ej<<1)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	cx = aw
	goto bv
a9:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = hP
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cv <= 0 {
		x = j
		goto c
	}
	au = cv - 1
	K = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K < ef {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn14790(m, d, ef*-3+O)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	cv = au
	goto by
a7:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = hn
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch <= 0 {
		x = j
		goto c
	}
	ar = ch - 1
	J = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ho <= J {
		ch = ar
		goto bB
	}
	bj = 0
	hp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if ar < hp {
		as = bj
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if hq < ar {
		as = bj
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if J < hr {
		as = bj
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if hs < J {
		as = bj
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if ht != 0 {
		goto bD
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+ar<<2)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+J))))
	as = hz
l:
	S = as
bE:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if hA != 0 {
		goto bF
	}
	bk = S << 2
	hB = *(*int32)(unsafe.Add(a, uint32(c+6200+bk)))
	hC = *(*int32)(unsafe.Add(a, uint32(bk+(c+2064))))
	hD = *(*int32)(unsafe.Add(a, uint32(bk+(c+1040))))
	hE = *(*int32)(unsafe.Add(a, uint32(bk+(c+16))))
	bl = hB
	bm = hC
	bn = hD
	bo = hE
bG:
	if bl <= 0 {
		at = 255
		goto S
	}
	if 126 < uint32(bl) {
		at = 0
		goto S
	}
	ea = 127
	hF = base.I32_div_u_s((ea-bl)*255&65535, ea)
	at = hF
S:
	cj = 0
	if l == cj {
		cl = cj
		goto T
	}
	m.StepsLeft = b - 1
	ck = Fn14801(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hG = Fn14802(m, l)
	a = m.M
	b = m.StepsLeft
	if ck <= 0 {
		cl = cj
		goto T
	}
	hH = base.I32_div_u_s(bo<<(uint(ck)%32)-bo+127, int32(255))
	if 32 <= uint32(ck) {
		goto bH
	}
	eb = hH
bI:
	cl = eb << (uint(hG) % 32) & l
T:
	cm = 0
	if n == cm {
		co = cm
		goto U
	}
	m.StepsLeft = b - 1
	cn = Fn14801(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hI = Fn14802(m, n)
	a = m.M
	b = m.StepsLeft
	if cn <= 0 {
		co = cm
		goto U
	}
	hJ = base.I32_div_u_s(bn<<(uint(cn)%32)-bn+127, int32(255))
	if 32 <= uint32(cn) {
		goto bJ
	}
	ec = hJ
bK:
	co = ec << (uint(hI) % 32) & n
U:
	cp = 0
	if k == cp {
		cr = cp
		goto V
	}
	m.StepsLeft = b - 1
	cq = Fn14801(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hK = Fn14802(m, k)
	a = m.M
	b = m.StepsLeft
	if cq <= 0 {
		cr = cp
		goto V
	}
	hL = base.I32_div_u_s(bm<<(uint(cq)%32)-bm+127, int32(255))
	if 32 <= uint32(cq) {
		goto bL
	}
	ed = hL
bM:
	cr = ed << (uint(hK) % 32) & k
V:
	cs = 0
	if C == cs {
		cu = cs
		goto W
	}
	m.StepsLeft = b - 1
	ct = Fn14801(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hM = Fn14802(m, C)
	a = m.M
	b = m.StepsLeft
	if ct <= 0 {
		cu = cs
		goto W
	}
	hN = base.I32_div_u_s(at<<(uint(ct)%32)-at+127, int32(255))
	if 32 <= uint32(ct) {
		goto bN
	}
	ee = hN
bO:
	cu = ee << (uint(hM) % 32) & C
W:
	m.StepsLeft = b - 1
	Fn14788(m, d, cl|co|cr|cu)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	J = J + 1
	goto bC
a6:
	if G != 1 {
		goto br
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = 1
	m.StepsLeft = b - 1
	Q = Fn5043(m, gP<<(uint(dM)%32), dM)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = gR
	ak = j
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = base.B2i32(a1 <= 0)
	if a1 <= 0 {
		bv = b8
		bw = ak
		goto k
	}
	al = a1 - 1
	v = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v < am {
		goto bR
	}
	m.StepsLeft = b - 1
	ao = Fn5042(m, am)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if ao == 0 {
		bv = b8
		bw = ak
		goto k
	}
	if am != 0 {
		goto bS
	}
bT:
	a3 = 0
	o = ao
	e = a3
	R = a3
	ap = a3
	p = ao
	h = Q
	w = a3
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R < am {
		goto bV
	}
	if e != 0 {
		goto bW
	}
	aq = w
bX:
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if aq < 0 {
		bv = b8
		bw = ak
		goto k
	}
	d3 = aq + ak
	m.StepsLeft = b - 1
	hi = Fn14561(m, Q, aq, d)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != aq {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a1 = al
	ak = d3 + 2
	goto bP
a5:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 2 {
		goto bn
	}
	b4 = dI
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 <= 0 {
		x = j
		goto c
	}
	t = b4 - 1
	b5 = O
	u = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < gp {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn14790(m, d, b5)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	b4 = t
	goto bZ
bc:
	bZ = aW
	b1 = 0
	b2 = 7
	I = bZ
	b0 = b1
	aX = b2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == -1 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ga <= I {
		goto X
	}
	aY = 0
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if af < gb {
		ag = aY
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if gc < af {
		ag = aY
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if I < gd {
		ag = aY
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if ge < I {
		ag = aY
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if gf != 0 {
		goto b3
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+af<<2)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+I))))
	ag = gl
m:
	b3 = ag
b4:
	if 1 < uint32(b3) {
		goto b
	}
	dH = 1
	bZ = I + dH
	b1 = int32(int64(b3<<(uint(aX)%32)) | int64(b0))
	b2 = aX - dH
	I = bZ
	b0 = b1
	aX = b2
	goto b2
b5:
	m.StepsLeft = b - 1
	Fn14552(m, b0, d)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aW = aW + 8
	bY = bY + 1
	goto bb
X:
	goto b5
b3:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	dG = 2
	gh = *(*int32)(unsafe.Add(a, uint32(gg+af<<(uint(dG)%32))))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+I<<(uint(dG)%32))))
	b3 = gi
	goto b4
b1:
	aZ = 0
	gq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if t < gq {
		ah = aZ
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if gr < t {
		ah = aZ
		goto n
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if u < gs {
		ah = aZ
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if gt < u {
		ah = aZ
		goto n
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if gu != 0 {
		goto b6
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+t<<2)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+u))))
	ah = gA
n:
	b6 = ah
b7:
	if 15 < uint32(b6) {
		goto b
	}
	ai = u + 1
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai < gB {
		goto b8
	}
	dL = 0
b9:
	m.StepsLeft = b - 1
	Fn14552(m, dL|b6<<4, d)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	b5 = b5 - 1
	u = u + 2
	goto b0
b6:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	dJ = 2
	gw = *(*int32)(unsafe.Add(a, uint32(gv+t<<(uint(dJ)%32))))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+u<<(uint(dJ)%32))))
	b6 = gx
	goto b7
b8:
	a0 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if t < gC {
		aj = a0
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if gD < t {
		aj = a0
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if ai < gE {
		aj = a0
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if gF < ai {
		aj = a0
		goto o
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if gG != 0 {
		goto ca
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+t<<2)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+ai))))
	aj = gM
o:
	b7 = aj
cb:
	if 15 < uint32(b7) {
		goto b
	}
	dL = b7
	goto b9
ca:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	dK = 2
	gI = *(*int32)(unsafe.Add(a, uint32(gH+t<<(uint(dK)%32))))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+ai<<(uint(dK)%32))))
	b7 = gJ
	goto cb
bR:
	a2 = 0
	gS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if al < gS {
		an = a2
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if gT < al {
		an = a2
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if v < gU {
		an = a2
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if gV < v {
		an = a2
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if gW != 0 {
		goto cc
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+al<<2)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+v))))
	an = g2
p:
	dO = an
cd:
	*(*uint8)(unsafe.Add(a, uint32(v+Q))) = uint8(dO)
	v = v + 1
	goto bQ
cc:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	dN = 2
	gY = *(*int32)(unsafe.Add(a, uint32(gX+al<<(uint(dN)%32))))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+v<<(uint(dN)%32))))
	dO = gZ
	goto cd
bS:
	base.MemoryCopy(m, ao, Q, am)
	goto bT
q:
	o = bc
	e = bi
	R = bd + 1
	ap = be
	p = bf
	h = bg
	w = bh
	goto bU
Y:
	d8 = 1
	bc = o + d8
	bd = R
	be = 0
	bf = p
	bg = h
	bh = w
	bi = e + d8
	goto q
Z:
	bc = o
	bd = R - 1
	be = d6
	bf = p
	bg = d5 + h
	bh = d7
	bi = 0
	goto q
bV:
	switch e {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	if ap != 1 {
		goto cg
	}
	if 127 < e {
		goto ch
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dT = g5
	dU = g4
ci:
	dV = 255
	if dT&dV == dU&dV {
		goto cj
	}
ch:
	dW = 1
	if uint32(e) <= 128 {
		goto ck
	}
	dX = 0
cl:
	cb = dX
cm:
	d5 = cb
	d6 = dW
	d7 = cb + w
	goto Z
cg:
	if e <= 127 {
		goto cn
	}
co:
	dY = 0
	if uint32(e) <= 128 {
		goto cp
	}
	d0 = 0
cq:
	a8 = d0
aa:
	d5 = a8
	d6 = dY
	d7 = a8 + w
	goto Z
cj:
	cc = 1
	bc = o + cc
	bd = R
	be = cc
	bf = p
	bg = h
	bh = w
	bi = e + cc
	goto q
cf:
	dQ = 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o-dQ))))
	if base.B2i32(ap == dQ)|base.B2i32(dR == dS) != 0 {
		dT = dR
		dU = dS
		goto ci
	}
	goto Y
ce:
	dP = 1
	bc = o + dP
	bd = R
	be = 0
	bf = o
	bg = h
	bh = w
	bi = dP
	goto q
ck:
	if dW|base.B2i32(2 < uint32(e)) == 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(g7)
	cb = 2
	goto cm
cs:
	dX = e << 1
	goto cl
cr:
	a4 = h
	b9 = e
	ca = p
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 == 0 {
		goto cs
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(a4+a5))) = uint8(g6)
	a4 = a4 + 2
	b9 = b9 - a5
	ca = ca + a5
	goto ct
cn:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if g8 != g9 {
		goto Y
	}
	goto co
cp:
	if dY|base.B2i32(2 < uint32(e)) == 0 {
		goto cu
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hb)
	dZ = h + 2
	if e != 0 {
		goto cv
	}
cw:
	if e&1 == 0 {
		goto cx
	}
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+e))) = uint8(hc)
	a8 = e + 3
	goto aa
cy:
	d0 = e << 1
	goto cq
cu:
	a6 = h
	cd = e
	ce = p
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto cy
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(ha)
	a6 = a6 + 2
	cd = cd - a7
	ce = ce + a7
	goto cz
cv:
	base.MemoryCopy(m, dZ, p, e)
	goto cw
cx:
	a8 = e + 2
	goto aa
bW:
	if uint32(e) <= 128 {
		goto cA
	}
	d2 = 0
cB:
	bb = d2
H:
	aq = bb + w
	goto bX
cA:
	if ap|base.B2i32(2 < uint32(e)) == 0 {
		goto cC
	}
	if ap != 0 {
		goto cD
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hf)
	d1 = h + 2
	if e != 0 {
		goto cE
	}
cF:
	if e&1 == 0 {
		goto cG
	}
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(d1+e))) = uint8(hg)
	bb = e + 3
	goto H
cH:
	d2 = e << 1
	goto cB
cC:
	a9 = h
	cf = e
	cg = p
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		goto cH
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*uint8)(unsafe.Add(a, uint32(a9+ba))) = uint8(hd)
	a9 = a9 + 2
	cf = cf - ba
	cg = cg + ba
	goto cI
cD:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(he)
	bb = 2
	goto H
cE:
	base.MemoryCopy(m, d1, p, e)
	goto cF
cG:
	bb = e + 2
	goto H
bY:
	d4 = 0
	m.StepsLeft = b - 1
	Fn14472(m, 9031774, d4)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bv = d4
	bw = d3
	goto k
bD:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	d9 = 2
	hv = *(*int32)(unsafe.Add(a, uint32(hu+ar<<(uint(d9)%32))))
	hw = *(*int32)(unsafe.Add(a, uint32(hv+J<<(uint(d9)%32))))
	S = hw
	goto bE
bF:
	ci = 255
	bl = int32(uint32(S)>>24) & 127
	bm = S & ci
	bn = int32(uint32(S)>>8) & ci
	bo = int32(uint32(S)>>16) & ci
	goto bG
bH:
	eb = bo << 24
	goto bI
bJ:
	ec = bn << 24
	goto bK
bL:
	ed = bm << 24
	goto bM
bN:
	ee = at << 24
	goto bO
bA:
	bp = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if au < hQ {
		av = bp
		goto r
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if hR < au {
		av = bp
		goto r
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if K < hS {
		av = bp
		goto r
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if hT < K {
		av = bp
		goto r
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if hU != 0 {
		goto cJ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+au<<2)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+K))))
	av = h0
r:
	T = av
cK:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if h1 != 0 {
		goto cL
	}
	cw = T << 2
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2064+cw))))
	m.StepsLeft = b - 1
	Fn14552(m, h4, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if h6 != 0 {
		goto cM
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cw+(c+1040))))
	eh = h7
cN:
	m.StepsLeft = b - 1
	Fn14552(m, eh&255, d)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if h9 == 0 {
		goto cO
	}
cP:
	ei = int32(uint32(T) >> 16)
cQ:
	m.StepsLeft = b - 1
	Fn14552(m, ei&255, d)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	K = K + 1
	goto bz
cJ:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	eg = 2
	hW = *(*int32)(unsafe.Add(a, uint32(hV+au<<(uint(eg)%32))))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+K<<(uint(eg)%32))))
	T = hX
	goto cK
cO:
	ia = *(*int32)(unsafe.Add(a, uint32(cw+(c+16))))
	ei = ia
	goto cQ
cL:
	m.StepsLeft = b - 1
	Fn14552(m, T&255, d)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, int32(uint32(T)>>8)&255, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto cP
cM:
	eh = int32(uint32(T) >> 8)
	goto cN
bx:
	bq = 0
	ie = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if aw < ie {
		ax = bq
		goto s
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if ig < aw {
		ax = bq
		goto s
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if L < ih {
		ax = bq
		goto s
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if ii < L {
		ax = bq
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if ij != 0 {
		goto cR
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	io = *(*int32)(unsafe.Add(a, uint32(in+aw<<2)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+L))))
	ax = ip
s:
	ay = ax
cS:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if iq != 0 {
		goto cT
	}
	cz = ay << 2
	ir = *(*int32)(unsafe.Add(a, uint32(c+2064+cz)))
	is = *(*int32)(unsafe.Add(a, uint32(cz+(c+1040))))
	it = *(*int32)(unsafe.Add(a, uint32(cz+(c+16))))
	br = ir
	bs = is
	bt = it
cU:
	cA = 0
	if l == cA {
		cC = cA
		goto ab
	}
	m.StepsLeft = b - 1
	cB = Fn14801(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iu = Fn14802(m, l)
	a = m.M
	b = m.StepsLeft
	if cB <= 0 {
		cC = cA
		goto ab
	}
	iv = base.I32_div_u_s(bt<<(uint(cB)%32)-bt+127, int32(255))
	if 32 <= uint32(cB) {
		goto cV
	}
	el = iv
cW:
	cC = el << (uint(iu) % 32) & l
ab:
	cD = 0
	if n == cD {
		cF = cD
		goto ac
	}
	m.StepsLeft = b - 1
	cE = Fn14801(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn14802(m, n)
	a = m.M
	b = m.StepsLeft
	if cE <= 0 {
		cF = cD
		goto ac
	}
	ix = base.I32_div_u_s(bs<<(uint(cE)%32)-bs+127, int32(255))
	if 32 <= uint32(cE) {
		goto cX
	}
	em = ix
cY:
	cF = em << (uint(iw) % 32) & n
ac:
	cG = 0
	if k == cG {
		cI = cG
		goto ad
	}
	m.StepsLeft = b - 1
	cH = Fn14801(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iy = Fn14802(m, k)
	a = m.M
	b = m.StepsLeft
	if cH <= 0 {
		cI = cG
		goto ad
	}
	iz = base.I32_div_u_s(br<<(uint(cH)%32)-br+127, int32(255))
	if 32 <= uint32(cH) {
		goto cZ
	}
	en = iz
c0:
	cI = en << (uint(iy) % 32) & k
ad:
	m.StepsLeft = b - 1
	Fn14789(m, d, cC|cF|cI)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	L = L + 1
	goto bw
cR:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	ek = 2
	il = *(*int32)(unsafe.Add(a, uint32(ik+aw<<(uint(ek)%32))))
	im = *(*int32)(unsafe.Add(a, uint32(il+L<<(uint(ek)%32))))
	ay = im
	goto cS
cT:
	cy = 255
	br = ay & cy
	bs = int32(uint32(ay)>>8) & cy
	bt = int32(uint32(ay)>>16) & cy
	goto cU
cV:
	el = bt << 24
	goto cW
cX:
	em = bs << 24
	goto cY
cZ:
	en = br << 24
	goto c0
bu:
	bu = 0
	iD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if az < iD {
		aA = bu
		goto t
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if iE < az {
		aA = bu
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if N < iF {
		aA = bu
		goto t
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if iG < N {
		aA = bu
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if iH != 0 {
		goto c1
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+az<<2)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM+N))))
	aA = iN
t:
	eq = aA
c2:
	m.StepsLeft = b - 1
	Fn14552(m, eq&255, d)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	N = N + 1
	goto bt
c1:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	ep = 2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+az<<(uint(ep)%32))))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+N<<(uint(ep)%32))))
	eq = iK
	goto c2
I:
	q = q + U
	aB = cS
	goto bp
bq:
	et = 255
	bx = es - q
	if et <= bx {
		goto c3
	}
	U = bx
c4:
	if bx <= 2 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, U, d)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	cN = 1
	ey = U + cN
	ez = int32(uint32(ey) >> (uint(cN) % 32))
	eA = aB + ez
	cO = ez
	bC = cN
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO != 0 {
		goto c7
	}
	if ey&2 == 0 {
		cS = eA + 2
		goto I
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	cS = eA + 3
	goto I
c3:
	U = et
	goto c4
c5:
	by = 0
	iR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if i < iR {
		aC = by
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if iS < i {
		aC = by
		goto u
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if q < iT {
		aC = by
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if iU < q {
		aC = by
		goto u
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if iV != 0 {
		goto c8
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+i<<2)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0+q))))
	aC = i1
u:
	bz = aC
c9:
	if 15 < uint32(bz) {
		goto da
	}
	if bx == 2 {
		goto db
	}
	ex = bz
dc:
	m.StepsLeft = b - 1
	Fn14552(m, U&255, d)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, ex|bz<<4, d)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cS = aB + 2
	goto I
c8:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	eu = 2
	iX = *(*int32)(unsafe.Add(a, uint32(iW+i<<(uint(eu)%32))))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+q<<(uint(eu)%32))))
	bz = iY
	goto c9
da:
	aH = 1
	goto j
db:
	ev = 1
	bA = q + ev
	bB = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if i < i2 {
		aD = bB
		goto v
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if i3 < i {
		aD = bB
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if bA < i4 {
		aD = bB
		goto v
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if i5 < bA {
		aD = bB
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if i6 != 0 {
		goto dd
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja+i<<2)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+bA))))
	aD = jc
v:
	cM = aD
de:
	if 15 < uint32(cM) {
		aH = ev
		goto j
	}
	ex = cM
	goto dc
dd:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	ew = 2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+i<<(uint(ew)%32))))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+bA<<(uint(ew)%32))))
	cM = i9
	goto de
c7:
	cP = 1
	aE = bC + q
	bD = aE - cP
	bE = 0
	jh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if i < jh {
		aF = bE
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if ji < i {
		aF = bE
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if bD < jj {
		aF = bE
		goto w
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if jk < bD {
		aF = bE
		goto w
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if jl != 0 {
		goto df
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp+i<<2)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+bD))))
	aF = jr
w:
	cQ = aF
dg:
	if 15 < uint32(cQ) {
		aH = cP
		goto j
	}
	if bC < U {
		goto dh
	}
	eD = 0
di:
	m.StepsLeft = b - 1
	Fn14552(m, eD|cQ<<4, d)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	cO = cO - 1
	bC = bC + 2
	goto c6
df:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	eB = 2
	jn = *(*int32)(unsafe.Add(a, uint32(jm+i<<(uint(eB)%32))))
	jo = *(*int32)(unsafe.Add(a, uint32(jn+bD<<(uint(eB)%32))))
	cQ = jo
	goto dg
dh:
	bF = 0
	js = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if i < js {
		aG = bF
		goto x
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if jt < i {
		aG = bF
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if aE < ju {
		aG = bF
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if jv < aE {
		aG = bF
		goto x
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if jw != 0 {
		goto dj
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+i<<2)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+aE))))
	aG = jC
x:
	cR = aG
dk:
	if 15 < uint32(cR) {
		aH = cP
		goto j
	}
	eD = cR
	goto di
dj:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	eC = 2
	jy = *(*int32)(unsafe.Add(a, uint32(jx+i<<(uint(eC)%32))))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+aE<<(uint(eC)%32))))
	cR = jz
	goto dk
bk:
	m.StepsLeft = b - 1
	Fn14552(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 1, d)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn14563(m, d, 2)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	eF = x + 2
	m.StepsLeft = b - 1
	Fn14788(m, d, eF+bV)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jM = Fn14563(m, d, 34)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14788(m, d, eF)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto bl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cT = Fn14562(m, bG, 1024, d)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if 4294967293 < uint32(cT-1) {
		goto dl
	}
	m.StepsLeft = b - 1
	jT = Fn14561(m, bG, cT, E)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == cT {
		goto R
	}
	m.StepsLeft = b - 1
	Fn14472(m, 9031774, 0)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
dl:
	m.StepsLeft = b - 1
	Fn4982(m, bG)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto bm
bi:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	m.T0[jX].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	cU = 0
	goto bj
}
func Fn15144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	be = Fn15145(m, l3, l0, l1, l2, aS, l4)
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
	c5 = Fn15142(m, as, l0, l1, y, l3, l4)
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
	c6 = Fn15142(m, at, l0, l1, y, l3, l4)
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
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(G)>>(uint(aE)%32)))+uint32(_consts[25]))))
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
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(d)>>(uint(bE)%32)))+uint32(_consts[25]))))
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
	bT = Fn15142(m, l2, l0, l1, y, l3, l4)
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
	b7 = Fn15142(m, B, z, A, C, l3, l4)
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
	c2 = Fn15142(m, ar, an, ap, aX, l3, l4)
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
	eP = Fn15144(m, l0+de, l1+de, bf, D, df)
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
	Fn15138(m, l3, D, df)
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
	dg = Fn15142(m, ae, l0, l1, y, l3, l4)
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
	di = Fn15142(m, dh, l0, l1, y, l3, l4)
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
	Fn15137(m, l3, ah, l4)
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
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>(uint(aw)%32)))+uint32(_consts[25]))))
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
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(e)>>(uint(bv)%32)))+uint32(_consts[25]))))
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
func Fn15145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	fy = Fn15144(m, l5, l5+l3<<(uint(cm)%32)-l4<<(uint(cm)%32), B, l0, l5+B<<3)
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
	fT = Fn14981(m, r+12, cG)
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
	Fn15039(m, d, c, l1, g, f5, s, R)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn15039(m, i, c, l2, g, f7, o, R)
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
	Fn15039(m, i, c, l1, g, f9, p, R)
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
	Fn15039(m, d, c, l2, g, gc, t, R)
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
	Fn14982(m, ff)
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
	bw = Fn15148(m, l1+bv, l2+bv, l3-l4, l0, l5)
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
	fh = Fn15139(m, l0, bw+l4, l1, l2, l4, l5)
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
	fM = Fn15146(m, l2, v, l1, u, fL, p)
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
	fP = Fn15146(m, l1, u, l2, v, fO, o)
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
	fR = Fn15028(m, cz, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fS = Fn15029(m, cz, fR)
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
func Fn15148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn15145(m, l3, l0, l1, l2, p, l4)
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
	x = Fn15142(m, j, l0, l1, e, l3, l4)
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
	y = Fn15142(m, f, l0, l1, e, l3, l4)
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
	u = Fn15142(m, J, l0, l1, e, l3, l4)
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
	F = Fn15148(m, l0+E, l1+E, r, c, s)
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
	S = Fn15139(m, c, k+F, l0, l1, k, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15138(m, l3, c, s)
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
func Fn15161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hQ, aW, cx, hR, cy, cz, cA, cB, aX, aY, hS, cC, hT, cD, hU, cE int32
	var aZ, a0, cF, cG, hV, hW, cH, cI, cJ, cK, hX, g, k, a1, cL, cM int32
	var d, j, X, cN, cO, a2, hY, a3, f, a4, a5, hZ, h0, cP, a6, a7 int32
	var cQ, a8, cR, cS, h1, a9, ba, cT, cU, cV, cW, bb, bc, cX, cY, Y int32
	var cZ, Z, c0, c1, c2, c3, c4, c5, c6, c7, bd, be, aa, B, h2, K int32
	var h, c8, c9, ab, L, da, bf, db, bg, dc, N, ac, ad, dd, ae, de int32
	var df, dg, dh, di, dj, dk, bh, dl, O, h3, dm, F, dn, bi, do, dp int32
	var dq, dr, ds, dt, du, dv, bj, dw, dx, bk, dy, dz, dA, dB, bl, af int32
	var dC, dD, C, bm, bn, h4, h5, bo, D, h6, G, dE, bp, dF, h7, h8 int32
	var l, dG, bq, dH, br, dI, dJ, dK, dL, dM, dN, dO, dP, bs, dQ, dR int32
	var ag, dS, bt, dT, dU, dV, ah, P, dW, Q, h9, bu, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, ia, bv, ai, d5, d6, d7, bw, d8, d9, ea, eb, ec int32
	var ed, bx, ee, ef, eg, eh, aj, by, ei, ak, ej, R, ek, S, ib, bz int32
	var el, em, en, eo, ep, eq, bA, bB, er, ic, es, et, al, bC, id, eu int32
	var ev, ew, ex, bD, ey, ez, ie, ig, eA, T, E, eB, bE, eC, ih, ii int32
	var c, eD, am, bF, an, eE, eF, eG, eH, bG, eI, eJ, eK, eL, eM, bH int32
	var eN, eO, eP, bI, ao, eQ, eR, ap, eS, n, eT, o, ij, bJ, ik, eU int32
	var il, eV, im, eW, in, eX, io, eY, ip, eZ, e0, e1, e2, bK, bL, e int32
	var e3, aq, ar, e4, p, bM, e5, e6, as, e7, e8, iq, e9, fa, H, bN int32
	var at, fb, fc, fd, au, fe, ff, fg, av, aw, bO, fh, fi, fj, fk, ax int32
	var q, fl, r, ir, bP, is, fm, it, fn, iu, fo, iv, fp, iw, fq, ix int32
	var fr, fs, ft, fu, bQ, bR, iy, bS, fv, ay, fw, fx, fy, az, aA, bT int32
	var fz, fA, fB, fC, aB, s, fD, t, iz, bU, iA, fE, iB, fF, iC, fG int32
	var iD, fH, iE, fI, iF, fJ, fK, fL, fM, bV, bW, aC, fN, iG, iH, fO int32
	var fP, U, bX, aD, fQ, fR, fS, fT, aE, fU, fV, fW, aF, bY, fX, fY int32
	var aG, fZ, f0, aH, u, f1, v, iI, bZ, iJ, f2, iK, f3, iL, f4, iM int32
	var f5, iN, f6, iO, f7, f8, f9, ga, gb, gc, iP, b0, gd, aI, ge, gf int32
	var gg, aJ, aK, b1, gh, gi, gj, gk, aL, w, gl, x, iQ, b2, iR, gm int32
	var iS, gn, iT, gp, iU, gq, iV, gr, iW, gs, gt, gu, gv, b3, b4, i int32
	var gw, gx, aM, aN, gy, gz, gA, b5, b6, gB, gC, gD, gE, b7, b8, gF int32
	var gG, aO, gH, aP, gI, gJ, gK, gL, gM, gN, gO, gP, b9, ca, gQ, cb int32
	var iX, aQ, V, iY, cc, aR, gR, cd, gS, gT, gU, gV, gW, ce, gX, gY int32
	var gZ, g0, g1, g2, cf, g3, cg, g4, I, J, g5, g6, g7, g8, ch, g9 int32
	var ha, hb, hc, hd, he, hf, hg, ci, cj, W, aS, ck, iZ, hh, y, i0 int32
	var i1, i2, cl, cm, aT, hi, hj, hk, hl, cn, hm, hn, ho, hp, hq, co int32
	var hr, hs, ht, cp, aU, hu, hv, aV, hw, z, hx, A, i3, cq, i4, hy int32
	var i5, hz, i6, hA, i7, hB, i8, hC, i9, hD, hE, hF, hG, cr, cs, hH int32
	var ja, ct, jb, hI, jc, hJ, jd, hK, hL, cu, cv, hM, hN, je, jf, hO int32
	var hP, cw int32
	var jg, jh, ji, jj, jk, jl int64
	_, _ = iG, i1
	m.StepsLeft = b - 1
	Fn15158(m, l2, l1, l3, l0)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	aW = 1
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch cx {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if cx <= 0 {
		goto w
	}
	cA = 1
x:
	cB = cA
y:
	aX = cB
f:
	if aX == 0 {
		cw = aW
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aY != hS {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if hT^hU != 1 {
		goto g
	}
	cE = aY<<2 - 4
	aZ = cE + cC
	a0 = cD + cE
	cF = aY + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = cF - 1
	if cG < 2 {
		goto A
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hW = *(*int32)(unsafe.Add(a, uint32(a0)))
	cH = 4
	if hW == hV {
		aZ = aZ - cH
		a0 = a0 - cH
		cF = cG
		goto z
	}
g:
	cI = 0
	if uint32(l4) < 2 {
		cw = cI
		goto c
	}
	cJ = 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 0
	hX = m.G0
	g = hX - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn14973(m)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return cw
v:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(hR)))
	if uint32(aW) < uint32(cy) {
		cB = 1
		goto y
	}
	if uint32(cy) < uint32(aW) {
		goto D
	}
	cz = 0
E:
	aX = cz
	goto f
u:
	aX = -1
	goto f
D:
	cz = -1
	goto E
w:
	cA = -1
	goto x
A:
	m.StepsLeft = b
	return 1
F:
	cw = cI
	goto c
b:
	m.G0 = g + 16
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ct != jb {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if jc^jd != 1 {
		goto h
	}
	hK = ct << 2
	hL = 4
	cu = hK + hI - hL
	cv = hJ + hK - hL
	hM = ct + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = hM - 1
	if hN < 2 {
		goto H
	}
	je = *(*int32)(unsafe.Add(a, uint32(cu)))
	jf = *(*int32)(unsafe.Add(a, uint32(cv)))
	hO = 4
	if jf == je {
		cu = cu - hO
		cv = cv - hO
		hM = hN
		goto G
	}
h:
	hP = cJ + 1
	if hP != l4 {
		cJ = hP
		goto B
	}
	goto F
i:
	eB = d + 1
	bE = (d + eB) << 3
	if uint32(bE) <= 32512 {
		goto I
	}
	m.StepsLeft = b - 1
	ih = Fn14981(m, g+12, bE)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	c = ih
J:
	eD = 2
	am = c + d<<(uint(eD)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	an = E - 1
	if an == 0 {
		goto K
	}
	eE = an & 7
	if eE == 0 {
		goto L
	}
	eF = T
	eG = bF
	eH = eE
	bG = c
	eI = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eG
	eJ = 1
	eK = eI - eJ
	eL = 4
	eM = bG + eL
	bH = eF + eL
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	eO = eH - eJ
	if eO != 0 {
		eF = bH
		eG = eN
		eH = eO
		bG = eM
		eI = eK
		goto M
	}
	eP = bH
	bI = eN
	ao = eM
	eQ = eK
N:
	if uint32(E-2) < 7 {
		bK = bI
		bL = ao
		goto j
	}
	eR = bI
	ap = 0
	eS = eQ
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = ap + ao
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	eT = 4
	o = eP + ap
	ij = *(*int32)(unsafe.Add(a, uint32(o+eT)))
	*(*int32)(unsafe.Add(a, uint32(n+eT))) = ij
	bJ = 8
	ik = *(*int32)(unsafe.Add(a, uint32(o+bJ)))
	*(*int32)(unsafe.Add(a, uint32(n+bJ))) = ik
	eU = 12
	il = *(*int32)(unsafe.Add(a, uint32(o+eU)))
	*(*int32)(unsafe.Add(a, uint32(n+eU))) = il
	eV = 16
	im = *(*int32)(unsafe.Add(a, uint32(o+eV)))
	*(*int32)(unsafe.Add(a, uint32(n+eV))) = im
	eW = 20
	in = *(*int32)(unsafe.Add(a, uint32(o+eW)))
	*(*int32)(unsafe.Add(a, uint32(n+eW))) = in
	eX = 24
	io = *(*int32)(unsafe.Add(a, uint32(o+eX)))
	*(*int32)(unsafe.Add(a, uint32(n+eX))) = io
	eY = 28
	ip = *(*int32)(unsafe.Add(a, uint32(o+eY)))
	*(*int32)(unsafe.Add(a, uint32(n+eY))) = ip
	eZ = 32
	e0 = ap + eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(o+eZ)))
	e2 = eS - bJ
	if e2 != 0 {
		eR = e1
		ap = e0
		eS = e2
		goto O
	}
	bK = e1
	bL = e0 + ao
j:
	e = eB<<(uint(eD)%32) + am
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	e3 = k >> 31
	aq = k ^ e3 - e3
	ar = 2
	e4 = aq - ar
	p = c + aq<<3
	bM = j & 7
	e5 = bM << (uint(ar) % 32)
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	as = E
	e7 = ar << (uint(32-e6) % 32)
	e8 = e6 - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15042(m, e, c, as)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	e9 = as << 1
	fa = *(*int32)(unsafe.Add(a, uint32(e+as<<3-4)))
	H = e9 - base.B2i32(fa == 0)
	if H < d {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn15159(m, e, H, B, d, g, am)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto R
	}
	if bM == 0 {
		goto S
	}
	fv = bS
	ay = 0
	fw = j
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+ay))) = fv
	fx = fw - 1
	fy = *(*int32)(unsafe.Add(a, uint32(ay+p+8)))
	az = ay + 4
	if az != e5 {
		fv = fy
		ay = az
		fw = fx
		goto T
	}
	aA = c + az
	bT = fy
	fz = fx
	fA = az + p + 4
U:
	if uint32(e4) < 7 {
		bV = aA
		bW = bT
		goto k
	}
	fB = bT
	fC = fz
	aB = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = aA + aB
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	fD = 4
	t = aB + fA
	iz = *(*int32)(unsafe.Add(a, uint32(t+fD)))
	*(*int32)(unsafe.Add(a, uint32(s+fD))) = iz
	bU = 8
	iA = *(*int32)(unsafe.Add(a, uint32(t+bU)))
	*(*int32)(unsafe.Add(a, uint32(s+bU))) = iA
	fE = 12
	iB = *(*int32)(unsafe.Add(a, uint32(t+fE)))
	*(*int32)(unsafe.Add(a, uint32(s+fE))) = iB
	fF = 16
	iC = *(*int32)(unsafe.Add(a, uint32(t+fF)))
	*(*int32)(unsafe.Add(a, uint32(s+fF))) = iC
	fG = 20
	iD = *(*int32)(unsafe.Add(a, uint32(t+fG)))
	*(*int32)(unsafe.Add(a, uint32(s+fG))) = iD
	fH = 24
	iE = *(*int32)(unsafe.Add(a, uint32(t+fH)))
	*(*int32)(unsafe.Add(a, uint32(s+fH))) = iE
	fI = 28
	iF = *(*int32)(unsafe.Add(a, uint32(t+fI)))
	*(*int32)(unsafe.Add(a, uint32(s+fI))) = iF
	fJ = 32
	fK = aB + fJ
	fL = *(*int32)(unsafe.Add(a, uint32(t+fJ)))
	fM = fC - bU
	if fM != 0 {
		fB = fL
		fC = fM
		aB = fK
		goto V
	}
	bV = aA + fK
	bW = fL
k:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	aC = d
W:
	fN = e7 << 1
	if 0 <= fN {
		i = aC
		goto d
	}
	m.StepsLeft = b - 1
	iG = Fn15015(m, e, c, aC, T, E)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	fO = aC + E
	fP = *(*int32)(unsafe.Add(a, uint32(e+fO<<2-4)))
	U = fO - base.B2i32(fP == 0)
	if U < d {
		goto X
	}
	m.StepsLeft = b - 1
	Fn15159(m, e, U, B, d, g, am)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto Y
	}
	if bM == 0 {
		goto Z
	}
	gd = b0
	aI = 0
	ge = j
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+aI))) = gd
	gf = ge - 1
	gg = *(*int32)(unsafe.Add(a, uint32(aI+p+8)))
	aJ = aI + 4
	if aJ != e5 {
		gd = gg
		aI = aJ
		ge = gf
		goto aa
	}
	aK = c + aJ
	b1 = gg
	gh = gf
	gi = aJ + p + 4
ab:
	if uint32(e4) < 7 {
		b3 = aK
		b4 = b1
		goto l
	}
	gj = b1
	gk = gh
	aL = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aK + aL
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	gl = 4
	x = aL + gi
	iQ = *(*int32)(unsafe.Add(a, uint32(x+gl)))
	*(*int32)(unsafe.Add(a, uint32(w+gl))) = iQ
	b2 = 8
	iR = *(*int32)(unsafe.Add(a, uint32(x+b2)))
	*(*int32)(unsafe.Add(a, uint32(w+b2))) = iR
	gm = 12
	iS = *(*int32)(unsafe.Add(a, uint32(x+gm)))
	*(*int32)(unsafe.Add(a, uint32(w+gm))) = iS
	gn = 16
	iT = *(*int32)(unsafe.Add(a, uint32(x+gn)))
	*(*int32)(unsafe.Add(a, uint32(w+gn))) = iT
	gp = 20
	iU = *(*int32)(unsafe.Add(a, uint32(x+gp)))
	*(*int32)(unsafe.Add(a, uint32(w+gp))) = iU
	gq = 24
	iV = *(*int32)(unsafe.Add(a, uint32(x+gq)))
	*(*int32)(unsafe.Add(a, uint32(w+gq))) = iV
	gr = 28
	iW = *(*int32)(unsafe.Add(a, uint32(x+gr)))
	*(*int32)(unsafe.Add(a, uint32(w+gr))) = iW
	gs = 32
	gt = aL + gs
	gu = *(*int32)(unsafe.Add(a, uint32(x+gs)))
	gv = gk - b2
	if gv != 0 {
		gj = gu
		gk = gv
		aL = gt
		goto ac
	}
	b3 = aK + gt
	b4 = gu
l:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	i = d
d:
	gw = e8 - 1
	if gw != 0 {
		as = i
		e7 = fN
		e8 = gw
		goto P
	}
	if a3 != 33 {
		goto ad
	}
	W = i
ae:
	if W <= 0 {
		y = W
		goto m
	}
	aS = W
	ck = W<<2 + c - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if iZ != 0 {
		y = aS
		goto m
	}
	hh = 1
	if hh < aS {
		aS = aS - hh
		ck = ck - 4
		goto af
	}
	y = 0
m:
	i0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i0 < y {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	if y != 0 {
		goto ai
	}
aj:
	hH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hH == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, hH)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto b
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	cL = 1
	cM = k >> 31
	d = k ^ cM - cM
	j = d - cL
	X = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	if uint32(X) < 256 {
		goto ak
	}
	cN = 9
al:
	if uint32(X) < 16777216 {
		goto am
	}
	cO = 25
an:
	if uint32(X) < 65536 {
		goto ao
	}
	a2 = cO
ap:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(a2)%32)))+uint32(_consts[25]))))
	a3 = a2 + hY
	f = 33 - a3
	if a3 == 33 {
		goto aq
	}
	a4 = d << 2
	if uint32(a4) <= 32512 {
		goto ar
	}
	m.StepsLeft = b - 1
	hZ = Fn14981(m, g+12, a4)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	cP = g
	a6 = hZ
as:
	a7 = 32 - f
	cQ = d << 2
	a8 = a6 + cQ
	cR = a1 + cQ
	cS = cR - 4
	h1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	a9 = h1 << (uint(f) % 32)
	ba = d - 1
	if ba == 0 {
		bd = a9
		be = a8
		goto n
	}
	if ba&1 != 0 {
		goto at
	}
	cW = cS
	bb = a9
	bc = a8
	cX = ba
au:
	if d == 2 {
		bd = bb
		be = bc
		goto n
	}
	cY = 8
	Y = cW - cY
	cZ = bb
	Z = bc - cY
	c0 = cX
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(Y+c1)))
	*(*int32)(unsafe.Add(a, uint32(Z+c1))) = cZ | int32(uint32(c2)>>(uint(a7)%32))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(c2<<(uint(f)%32)) | int64(int32(uint32(c3)>>(uint(a7)%32))))
	c4 = 8
	c5 = Z - c4
	c6 = c3 << (uint(f) % 32)
	c7 = c0 - 2
	if c7 != 0 {
		Y = Y - c4
		cZ = c6
		Z = c5
		c0 = c7
		goto av
	}
	bd = c6
	be = c5 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(be-4))) = bd
	aa = cP
	B = a6
aw:
	if d != 1 {
		goto ax
	}
	K = cK
ay:
	h = *(*int32)(unsafe.Add(a, uint32(B+j<<2)))
	c8 = h ^ -1
	c9 = 16
	ab = int32(uint32(h) >> (uint(c9) % 32))
	L = base.I32_div_u_s(c8, ab)
	da = 65535
	bf = (c8-L*ab)<<(uint(c9)%32) | da
	db = h & da
	bg = L * db
	if uint32(bg) <= uint32(bf) {
		ac = L
		ad = bf
		goto e
	}
	dc = L - 1
	N = bf + h
	if uint32(N) < uint32(h) {
		goto az
	}
	if uint32(bg) <= uint32(N) {
		goto aA
	}
	ac = L - 2
	ad = N + h
e:
	dd = ad - bg
	ae = base.I32_div_u_s(dd, ab)
	de = (dd-ab*ae)<<16 | 65535
	df = ae * db
	if uint32(de) < uint32(df) {
		goto aB
	}
	dk = ae
aC:
	bh = dk | ac<<16
	dl = bh * h
	O = dl + K
	if uint32(O) < uint32(dl) {
		goto aD
	}
	F = bh
	dn = O
aE:
	bi = 16
	do = int32(uint32(F) >> (uint(bi) % 32))
	dp = int32(uint32(K) >> (uint(bi) % 32))
	dq = do * dp
	dr = 65535
	ds = F & dr
	dt = dp * ds
	du = K & dr
	dv = du * ds
	bj = dt + do*du + int32(uint32(dv)>>(uint(bi)%32))
	if uint32(bj) < uint32(dt) {
		goto aF
	}
	dw = dq
aG:
	dx = dw + int32(uint32(bj)>>16)
	bk = dn + dx
	if uint32(dx) <= uint32(bk) {
		bl = F
		goto o
	}
	dy = F - 1
	if uint32(bk) < uint32(h) {
		goto aH
	}
	dz = F - 2
	if uint32(dv&65535|bj<<16) < uint32(K) {
		goto aI
	}
	dA = dz
aJ:
	if uint32(bk) <= uint32(h) {
		goto aK
	}
	dB = dz
aL:
	bl = dB
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dD = dC >> 31
	C = dC ^ dD - dD
	if uint32(d) < uint32(C) {
		goto aM
	}
	ew = aa
	ex = af
	bD = C
aN:
	if bD != 0 {
		eA = ew
		T = ex
		E = bD
		goto i
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ez == ey {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, ez)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto b
ak:
	cN = cL
	goto al
am:
	cO = 17
	goto an
ao:
	a2 = cN
	goto ap
aq:
	aa = g
	B = a1
	goto aw
ar:
	a5 = g - (a4+15)&-16
	m.G0 = a5
	cP = a5
	a6 = a5
	goto as
at:
	cT = a8 - 4
	cU = cR - 8
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = int32(int64(a9) | int64(int32(uint32(cV)>>(uint(a7)%32))))
	cW = cU
	bb = cV << (uint(f) % 32)
	bc = cT
	cX = d - 2
	goto au
ax:
	h2 = *(*int32)(unsafe.Add(a, uint32(B+d<<2-8)))
	K = h2
	goto ay
az:
	ac = dc
	ad = N
	goto e
aA:
	ac = dc
	ad = N
	goto e
aB:
	dg = -1
	dh = de + h
	if uint32(dh) < uint32(df) {
		goto aO
	}
	di = dg
aP:
	if uint32(dh) < uint32(h) {
		goto aQ
	}
	dj = di
aR:
	dk = ae + dj
	goto aC
aO:
	di = -2
	goto aP
aQ:
	dj = dg
	goto aR
aD:
	h3 = base.B2i32(uint32(h) <= uint32(O))
	if uint32(h) <= uint32(O) {
		goto aS
	}
	dm = 0
aT:
	F = h3 ^ -1 + bh
	dn = O - (h + dm)
	goto aE
aS:
	dm = h
	goto aT
aF:
	dw = dq + 65536
	goto aG
aH:
	bl = dy
	goto o
aI:
	dA = dy
	goto aJ
aK:
	dB = dA
	goto aL
aM:
	bm = d << 2
	if uint32(bm) <= 32512 {
		goto aU
	}
	m.StepsLeft = b - 1
	h4 = Fn14981(m, g+12, bm)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	bo = aa
	D = h4
aV:
	h6 = m.G0
	G = h6 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	dE = 1
	bp = (C<<(uint(dE)%32) | dE - d) << 2
	if uint32(bp) <= 32512 {
		goto aW
	}
	m.StepsLeft = b - 1
	h7 = Fn14981(m, G+12, bp)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	l = h7
aX:
	dG = *(*int32)(unsafe.Add(a, uint32(af)))
	bq = C - 1
	dH = bq & 7
	if dH == 0 {
		goto aY
	}
	br = l
	dI = bq
	dJ = dG
	dK = af
	dL = dH
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dJ
	dM = 1
	dN = dI - dM
	dO = 4
	dP = br + dO
	bs = dK + dO
	dQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	dR = dL - dM
	if dR != 0 {
		br = dP
		dI = dN
		dJ = dQ
		dK = bs
		dL = dR
		goto aZ
	}
	ag = dP
	dS = dN
	bt = dQ
	dT = bs
a0:
	if 9 <= uint32(C) {
		goto a1
	}
	d3 = bt
	d4 = ag
a2:
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3
	m.StepsLeft = b - 1
	Fn15159(m, l, C, B, d, g, l+C<<2)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = d - 1
	if ai == 0 {
		bA = D
		bB = bv
		goto p
	}
	d5 = ai & 7
	if d5 != 0 {
		goto a3
	}
	eg = ai
	eh = l
	aj = D
	by = bv
a4:
	if uint32(d-2) < 7 {
		bA = aj
		bB = by
		goto p
	}
	ei = eg
	ak = 0
	ej = by
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = ak + aj
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	ek = 4
	S = eh + ak
	ib = *(*int32)(unsafe.Add(a, uint32(S+ek)))
	*(*int32)(unsafe.Add(a, uint32(R+ek))) = ib
	bz = 8
	jj = *(*int64)(unsafe.Add(a, uint32(S+bz)))
	*(*int64)(unsafe.Add(a, uint32(R+bz))) = jj
	el = 16
	jk = *(*int64)(unsafe.Add(a, uint32(S+el)))
	*(*int64)(unsafe.Add(a, uint32(R+el))) = jk
	em = 24
	jl = *(*int64)(unsafe.Add(a, uint32(S+em)))
	*(*int64)(unsafe.Add(a, uint32(R+em))) = jl
	en = 32
	eo = ak + en
	ep = *(*int32)(unsafe.Add(a, uint32(S+en)))
	eq = ei - bz
	if eq != 0 {
		ei = eq
		ak = eo
		ej = ep
		goto a5
	}
	bA = eo + aj
	bB = ep
p:
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	er = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if er != 0 {
		goto a6
	}
a7:
	m.G0 = G + 16
	es = 0 - k
	if es < k {
		goto a8
	}
	et = es
a9:
	al = d
	bC = et<<2 + D - 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(bC)))
	if id != 0 {
		goto bb
	}
	eu = 1
	ev = al - eu
	if eu < al {
		al = ev
		bC = bC - 4
		goto ba
	}
	ew = bo
	ex = D
	bD = ev
	goto aN
aU:
	bn = aa - (bm+15)&-16
	m.G0 = bn
	bo = bn
	D = bn
	goto aV
aW:
	dF = G - (bp+15)&-16
	m.G0 = dF
	l = dF
	goto aX
aY:
	ag = l
	dS = bq
	bt = dG
	dT = af
	goto a0
a1:
	dU = dS
	dV = bt
	ah = cK
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ag + ah
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	dW = 4
	Q = dT + ah
	h9 = *(*int32)(unsafe.Add(a, uint32(Q+dW)))
	*(*int32)(unsafe.Add(a, uint32(P+dW))) = h9
	bu = 8
	jg = *(*int64)(unsafe.Add(a, uint32(Q+bu)))
	*(*int64)(unsafe.Add(a, uint32(P+bu))) = jg
	dX = 16
	jh = *(*int64)(unsafe.Add(a, uint32(Q+dX)))
	*(*int64)(unsafe.Add(a, uint32(P+dX))) = jh
	dY = 24
	ji = *(*int64)(unsafe.Add(a, uint32(Q+dY)))
	*(*int64)(unsafe.Add(a, uint32(P+dY))) = ji
	dZ = 32
	d0 = ah + dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(Q+dZ)))
	d2 = dU - bu
	if d2 != 0 {
		dU = d2
		dV = d1
		ah = d0
		goto bc
	}
	d3 = d1
	d4 = ag + d0
	goto a2
a3:
	d6 = ai
	d7 = l
	bw = D
	d8 = bv
	d9 = d5
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d8
	ea = 1
	eb = d6 - ea
	ec = 4
	ed = bw + ec
	bx = d7 + ec
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	ef = d9 - ea
	if ef != 0 {
		d6 = eb
		d7 = bx
		bw = ed
		d8 = ee
		d9 = ef
		goto bd
	}
	eg = eb
	eh = bx
	aj = ed
	by = ee
	goto a4
a6:
	m.StepsLeft = b - 1
	Fn14982(m, er)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto a7
a8:
	et = k
	goto a9
bb:
	eA = bo
	T = D
	E = al
	goto i
I:
	eC = eA - (bE+15)&-16
	m.G0 = eC
	c = eC
	goto J
K:
	bK = bF
	bL = c
	goto j
L:
	eP = T
	bI = bF
	ao = c
	eQ = an
	goto N
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	at = H - 1
	if at == 0 {
		goto be
	}
	if fa != 0 {
		goto bf
	}
	fb = -1
bg:
	fc = at & 7
	if fc == 0 {
		goto bh
	}
	fd = bN
	au = 0
	fe = at
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+au))) = fd
	ff = fe - 1
	fg = *(*int32)(unsafe.Add(a, uint32(au+p+8)))
	av = au + 4
	if av != fc<<2 {
		fd = fg
		au = av
		fe = ff
		goto bi
	}
	aw = c + av
	bO = fg
	fh = ff
	fi = av + p + 4
bj:
	if uint32(e9+fb-2) < 7 {
		bQ = aw
		bR = bO
		goto q
	}
	fj = bO
	fk = fh
	ax = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = aw + ax
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	fl = 4
	r = ax + fi
	ir = *(*int32)(unsafe.Add(a, uint32(r+fl)))
	*(*int32)(unsafe.Add(a, uint32(q+fl))) = ir
	bP = 8
	is = *(*int32)(unsafe.Add(a, uint32(r+bP)))
	*(*int32)(unsafe.Add(a, uint32(q+bP))) = is
	fm = 12
	it = *(*int32)(unsafe.Add(a, uint32(r+fm)))
	*(*int32)(unsafe.Add(a, uint32(q+fm))) = it
	fn = 16
	iu = *(*int32)(unsafe.Add(a, uint32(r+fn)))
	*(*int32)(unsafe.Add(a, uint32(q+fn))) = iu
	fo = 20
	iv = *(*int32)(unsafe.Add(a, uint32(r+fo)))
	*(*int32)(unsafe.Add(a, uint32(q+fo))) = iv
	fp = 24
	iw = *(*int32)(unsafe.Add(a, uint32(r+fp)))
	*(*int32)(unsafe.Add(a, uint32(q+fp))) = iw
	fq = 28
	ix = *(*int32)(unsafe.Add(a, uint32(r+fq)))
	*(*int32)(unsafe.Add(a, uint32(q+fq))) = ix
	fr = 32
	fs = ax + fr
	ft = *(*int32)(unsafe.Add(a, uint32(r+fr)))
	fu = fk - bP
	if fu != 0 {
		fj = ft
		fk = fu
		ax = fs
		goto bk
	}
	bQ = aw + fs
	bR = ft
q:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	aC = H
	goto W
be:
	bQ = c
	bR = bN
	goto q
bf:
	fb = 0
	goto bg
bh:
	aw = c
	bO = bN
	fh = at
	fi = e
	goto bj
R:
	bV = c
	bW = bS
	goto k
S:
	aA = c
	bT = bS
	fz = j
	fA = e
	goto U
X:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = U - 1
	if aD == 0 {
		goto bl
	}
	if aq < H {
		goto bm
	}
	fQ = H
bn:
	if fP != 0 {
		goto bo
	}
	fR = -1
bp:
	fS = aD & 7
	if fS == 0 {
		goto bq
	}
	fT = bX
	aE = 0
	fU = aD
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = fT
	fV = fU - 1
	fW = *(*int32)(unsafe.Add(a, uint32(aE+p+8)))
	aF = aE + 4
	if aF != fS<<2 {
		fT = fW
		aE = aF
		fU = fV
		goto br
	}
	bY = fW
	fX = fV
	fY = aF + p + 4
	aG = c + aF
bs:
	if 7 <= uint32(E-ar+fQ+fR) {
		goto bt
	}
	gb = bY
	gc = aG
bu:
	*(*int32)(unsafe.Add(a, uint32(gc))) = gb
	i = U
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	i = U
	goto d
bm:
	fQ = aq
	goto bn
bo:
	fR = 0
	goto bp
bq:
	bY = bX
	fX = aD
	fY = e
	aG = c
	goto bs
bt:
	fZ = bY
	f0 = fX
	aH = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aG + aH
	*(*int32)(unsafe.Add(a, uint32(u))) = fZ
	f1 = 4
	v = aH + fY
	iI = *(*int32)(unsafe.Add(a, uint32(v+f1)))
	*(*int32)(unsafe.Add(a, uint32(u+f1))) = iI
	bZ = 8
	iJ = *(*int32)(unsafe.Add(a, uint32(v+bZ)))
	*(*int32)(unsafe.Add(a, uint32(u+bZ))) = iJ
	f2 = 12
	iK = *(*int32)(unsafe.Add(a, uint32(v+f2)))
	*(*int32)(unsafe.Add(a, uint32(u+f2))) = iK
	f3 = 16
	iL = *(*int32)(unsafe.Add(a, uint32(v+f3)))
	*(*int32)(unsafe.Add(a, uint32(u+f3))) = iL
	f4 = 20
	iM = *(*int32)(unsafe.Add(a, uint32(v+f4)))
	*(*int32)(unsafe.Add(a, uint32(u+f4))) = iM
	f5 = 24
	iN = *(*int32)(unsafe.Add(a, uint32(v+f5)))
	*(*int32)(unsafe.Add(a, uint32(u+f5))) = iN
	f6 = 28
	iO = *(*int32)(unsafe.Add(a, uint32(v+f6)))
	*(*int32)(unsafe.Add(a, uint32(u+f6))) = iO
	f7 = 32
	f8 = aH + f7
	f9 = *(*int32)(unsafe.Add(a, uint32(v+f7)))
	ga = f0 - bZ
	if ga != 0 {
		fZ = f9
		f0 = ga
		aH = f8
		goto bv
	}
	gb = f9
	gc = aG + f8
	goto bu
Y:
	b3 = c
	b4 = b0
	goto l
Z:
	aK = c
	b1 = b0
	gh = j
	gi = e
	goto ab
ad:
	gx = i << 2
	aM = e + gx
	aN = 32 - f
	gy = c + gx
	gz = gy - 4
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	b5 = gA << (uint(f) % 32)
	b6 = i - 1
	if b6 == 0 {
		b9 = b5
		ca = aM
		goto r
	}
	if b6&1 != 0 {
		goto bw
	}
	gE = gz
	b7 = b5
	b8 = aM
	gF = b6
bx:
	if i == 2 {
		b9 = b7
		ca = b8
		goto r
	}
	gG = 8
	aO = gE - gG
	gH = b7
	aP = b8 - gG
	gI = gF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = 4
	gK = *(*int32)(unsafe.Add(a, uint32(aO+gJ)))
	*(*int32)(unsafe.Add(a, uint32(aP+gJ))) = gH | int32(uint32(gK)>>(uint(aN)%32))
	gL = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = int32(int64(gK<<(uint(f)%32)) | int64(int32(uint32(gL)>>(uint(aN)%32))))
	gM = 8
	gN = aP - gM
	gO = gL << (uint(f) % 32)
	gP = gI - 2
	if gP != 0 {
		aO = aO - gM
		gH = gO
		aP = gN
		gI = gP
		goto by
	}
	b9 = gO
	ca = gN + 8
r:
	*(*int32)(unsafe.Add(a, uint32(ca-4))) = b9
	gQ = int32(uint32(gA) >> (uint(aN) % 32))
	*(*int32)(unsafe.Add(a, uint32(aM))) = gQ
	cb = i + base.B2i32(gQ != 0)
	if d <= cb {
		goto bz
	}
	aQ = cb
bA:
	V = 32 - f
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = int32(uint32(iY) >> (uint(f) % 32))
	aR = aQ - 1
	if aR == 0 {
		ci = c
		cj = cc
		goto s
	}
	gR = aR & 3
	if gR != 0 {
		goto bB
	}
	cf = c
	g3 = e
	cg = cc
	g4 = aR
bC:
	if uint32(aQ-2) < 3 {
		ci = cf
		cj = cg
		goto s
	}
	I = cf
	J = g3 + 16
	g5 = cg
	g6 = g4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = 12
	g8 = *(*int32)(unsafe.Add(a, uint32(J-g7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(g8<<(uint(V)%32)) + int64(g5))
	ch = 4
	g9 = 8
	ha = *(*int32)(unsafe.Add(a, uint32(J-g9)))
	*(*int32)(unsafe.Add(a, uint32(I+ch))) = int32(int64(ha<<(uint(V)%32)) | int64(int32(uint32(g8)>>(uint(f)%32))))
	hb = *(*int32)(unsafe.Add(a, uint32(J-ch)))
	*(*int32)(unsafe.Add(a, uint32(I+g9))) = int32(int64(hb<<(uint(V)%32)) | int64(int32(uint32(ha)>>(uint(f)%32))))
	hc = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I+g7))) = int32(int64(hc<<(uint(V)%32)) | int64(int32(uint32(hb)>>(uint(f)%32))))
	hd = 16
	he = I + hd
	hf = int32(uint32(hc) >> (uint(f) % 32))
	hg = g6 - ch
	if hg != 0 {
		I = he
		J = J + hd
		g5 = hf
		g6 = hg
		goto bD
	}
	ci = he
	cj = hf
s:
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	W = aQ
	goto ae
bw:
	gB = aM - 4
	gC = gy - 8
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = int32(int64(b5) | int64(int32(uint32(gD)>>(uint(aN)%32))))
	gE = gC
	b7 = gD << (uint(f) % 32)
	b8 = gB
	gF = i - 2
	goto bx
bz:
	m.StepsLeft = b - 1
	Fn15159(m, e, cb, B, d, g, am)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	aQ = d
	goto bA
bB:
	cd = c
	gS = e
	gT = gR
	gU = cc
	gV = aR
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 4
	ce = gS + gW
	gX = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = int32(int64(gU) + int64(gX<<(uint(V)%32)))
	gY = 1
	gZ = gV - gY
	g0 = cd + gW
	g1 = int32(uint32(gX) >> (uint(f) % 32))
	g2 = gT - gY
	if g2 != 0 {
		cd = g0
		gS = ce
		gT = g2
		gU = g1
		gV = gZ
		goto bE
	}
	cf = g0
	g3 = ce
	cg = g1
	g4 = gZ
	goto bC
ag:
	m.StepsLeft = b - 1
	i1 = Fn14974(m, l2, y)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = y - 1
	if aT == 0 {
		cr = cl
		cs = cm
		goto t
	}
	hi = aT & 7
	if hi != 0 {
		goto bF
	}
	ht = c
	cp = cl
	aU = cm
	hu = aT
bG:
	if uint32(y-2) < 7 {
		cr = cp
		cs = aU
		goto t
	}
	hv = cp
	aV = 0
	hw = hu
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = aV + aU
	*(*int32)(unsafe.Add(a, uint32(z))) = hv
	hx = 4
	A = ht + aV
	i3 = *(*int32)(unsafe.Add(a, uint32(A+hx)))
	*(*int32)(unsafe.Add(a, uint32(z+hx))) = i3
	cq = 8
	i4 = *(*int32)(unsafe.Add(a, uint32(A+cq)))
	*(*int32)(unsafe.Add(a, uint32(z+cq))) = i4
	hy = 12
	i5 = *(*int32)(unsafe.Add(a, uint32(A+hy)))
	*(*int32)(unsafe.Add(a, uint32(z+hy))) = i5
	hz = 16
	i6 = *(*int32)(unsafe.Add(a, uint32(A+hz)))
	*(*int32)(unsafe.Add(a, uint32(z+hz))) = i6
	hA = 20
	i7 = *(*int32)(unsafe.Add(a, uint32(A+hA)))
	*(*int32)(unsafe.Add(a, uint32(z+hA))) = i7
	hB = 24
	i8 = *(*int32)(unsafe.Add(a, uint32(A+hB)))
	*(*int32)(unsafe.Add(a, uint32(z+hB))) = i8
	hC = 28
	i9 = *(*int32)(unsafe.Add(a, uint32(A+hC)))
	*(*int32)(unsafe.Add(a, uint32(z+hC))) = i9
	hD = 32
	hE = aV + hD
	hF = *(*int32)(unsafe.Add(a, uint32(A+hD)))
	hG = hw - cq
	if hG != 0 {
		hv = hF
		aV = hE
		hw = hG
		goto bH
	}
	cr = hF
	cs = hE + aU
t:
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	goto aj
bF:
	hj = c
	hk = cl
	hl = hi
	cn = cm
	hm = aT
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hk
	hn = 1
	ho = hm - hn
	hp = 4
	hq = cn + hp
	co = hj + hp
	hr = *(*int32)(unsafe.Add(a, uint32(co)))
	hs = hl - hn
	if hs != 0 {
		hj = co
		hk = hr
		hl = hs
		cn = hq
		hm = ho
		goto bI
	}
	ht = co
	cp = hr
	aU = hq
	hu = ho
	goto bG
H:
	m.StepsLeft = b
	return 1
}
func Fn16322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, eK, c, eL, b7, eM, eN, eO, eP, eQ, eR, eS, b8, b9, ca, Y int32
	var d, a1, a2, h, cb, cc, eT, eU, a3, eV, i, cd, ce, eW, B, a4 int32
	var a5, a6, a7, Z, a8, a9, aa, eX, cf, cg, ba, ch, q, s, C, u int32
	var ci, eY, bb, eZ, cj, ab, e0, e1, ck, cl, e2, bc, ac, ad, e3, e4 int32
	var ae, e5, r, e6, e7, e8, bd, cm, cn, e9, co, fa, l, fb, cp, cq int32
	var cr, be, fc, fd, cs, D, fe, f, ct, cu, ff, bf, af, cv, cw, cx int32
	var fg, bg, ag, bh, cy, cz, cA, fh, cB, fi, bi, fj, cC, bj, cD, bk int32
	var fk, fl, cE, cF, cG, fm, bl, ah, bm, cH, fn, bn, fo, cI, cJ, k int32
	var fp, fq, cK, fr, bo, fs, cL, ai, bp, ft, fu, bq, p, cM, fv, cN int32
	var fw, fx, br, cO, E, cP, v, bs, aj, fy, cQ, fz, cR, fA, fB, cS int32
	var bt, cT, bu, bv, cU, fC, cV, ak, cW, bw, fD, fE, cX, bx, al, fF int32
	var by, cY, fG, cZ, F, c0, bz, c1, am, c2, fH, c3, c4, bA, bB, c5 int32
	var fI, c6, fJ, fK, bC, an, ao, bD, c7, c8, ap, aq, G, c9, da, fL int32
	var ar, db, fM, fN, dc, fO, bE, dd, de, df, bF, fP, fQ, dg, fR, dh int32
	var fS, H, fT, fU, fV, fW, fX, di, bG, t, dj, as, dk, bH, I, fY int32
	var dl, at, dm, dn, bI, fZ, au, av, do, J, f0, dp, dq, f1, f2, f3 int32
	var dr, f4, f5, f6, f7, ds, f8, dt, du, f9, bJ, aw, dv, dw, ga, j int32
	var K, dx, dy, dz, gb, bK, ax, bL, dA, dB, bM, dC, dD, dE, bN, dF int32
	var gc, gd, ge, gf, bO, gg, dG, gh, dH, dI, bP, n, ay, az, L, dJ int32
	var dK, gi, gj, aA, gk, aB, aC, w, aD, N, aE, gl, dL, dM, gm, x int32
	var dN, dO, O, aF, aG, P, dP, aH, gn, dQ, dR, gp, bQ, dS, dT, gq int32
	var aI, dU, dV, aJ, dW, dX, dY, aK, dZ, d0, d1, d2, d3, y, d4, gr int32
	var gs, gt, gu, d5, bR, bS, bT, d6, d7, d8, bU, d9, bV, gv, bW, bX int32
	var ea, eb, ec, bY, ed, ee, g, gw, aL, Q, aM, ef, gx, gy, eg, eh int32
	var ei, gz, ej, gA, R, ek, gB, bZ, S, gC, gD, gE, gF, gG, el, gH int32
	var gI, gJ, gK, gL, b0, b1, b2, gM, em, aN, b3, gN, gO, b4, aO, aP int32
	var T, en, eo, gP, gQ, aQ, gR, aR, aS, z, aT, U, aU, gS, ep, eq int32
	var gT, A, er, es, V, aV, aW, W, et, aX, gU, eu, ev, gV, b5, ew int32
	var ex, gW, aY, ey, ez, aZ, eA, eB, eC, a0, eD, eE, eF, eG, eH, X int32
	var e int32
	var b6, gX, gY, gZ, eI, eJ int64
	_, _, _ = fW, fZ, f2
	o = 0
	eK = m.G0
	c = eK - 784
	m.G0 = c
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < eL {
		e = c
		goto a
	}
	if l0 != 0 {
		goto S
	}
	if l1 == 0 {
		goto o
	}
	ca = l1
	Y = l2
T:
	if uint32(Y) <= 7 {
		goto o
	}
	d = ca
	a1 = Y
	a2 = base.B2i32(0 <= Y)
U:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = 2
	cc = 0
	if base.B2i32(cb <= h)&base.B2i32(a2&base.B2i32(a1 < h<<(uint(cb)%32)) == cc) == cc {
		goto V
	}
	if 20 <= uint32(h) {
		goto W
	}
	if uint32(h) < 6 {
		a3 = 0
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d+h<<2-4)))
	a3 = eU
p:
	if base.B2i32(a1 < a3)&a2 != 0 {
		goto X
	}
	if l0 != 0 {
		goto Y
	}
	i = o
Z:
	cd = -1
	if uint32(h) < 6 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == 6 {
		B = ce
		a4 = cd
		a5 = o
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = ce
	a4 = eW
	a5 = 1
q:
	a6 = 0
	a7 = a4 - B
	if a7 < 4 {
		q = a6
		s = o
		C = o
		u = a6
		goto r
	}
	if i == 0 {
		goto ab
	}
	Z = int32(uint32(a7) >> 2)
	a8 = B + d
	a9 = B + a7&-4 + d - 4
	aa = a6
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(eX) < 65536 {
		goto ad
	}
	cf = aa + 1
	if Z != cf {
		a9 = a9 - 4
		aa = cf
		goto ac
	}
	ba = Z
ae:
	ch = Z - ba
	q = ba
	s = ch
	C = a8
	u = a8 + ch<<2
r:
	ci = -1
	if a5 != 0 {
		goto af
	}
	bb = ci
ag:
	if 8 <= h {
		goto ah
	}
	cj = -1
ai:
	if 256 <= cj-bb {
		goto aj
	}
	ab = 0
ak:
	if i == 0 {
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if e0 == e1<<24 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
a:
	m.G0 = e + 784
	m.StepsLeft = b
	return
al:
	d = b9
	a1 = l2
	a2 = 0
	goto U
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto a
S:
	if 23 < uint32(l2) {
		goto am
	}
	b7 = 0
an:
	if b7 == 0 {
		goto ao
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if eM != 218 {
		goto t
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if eN != 39 {
		goto t
	}
	m.StepsLeft = b - 1
	eO = Fn23870(m, l3+292, l1+4, 5, 108, 111, 67, 85)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		goto ap
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
am:
	b7 = l1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto a
ap:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+294)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+293)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+294)))
	if eP<<4|int32(uint32(eQ)>>6) != eR<<4|int32(uint32(eS)>>6) {
		goto aq
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	b9 = l1 + b8
	if l2 < 0 {
		goto al
	}
	ca = b9
	Y = l2 - b8
	goto T
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 28
	e = c
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
W:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	a3 = eT
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
Y:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = eV
	goto Z
aa:
	B = -1
	a4 = cd
	a5 = o
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
ad:
	if aa != 0 {
		ba = aa
		goto ae
	}
	cg = 0
	q = cg
	s = Z
	C = a8
	u = cg
	goto r
af:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = eY
	goto ag
ah:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cj = eZ
	goto ai
aj:
	if s != 0 {
		ab = bb + d
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
s:
	ck = -1
	if h < 8 {
		bc = ck
		ac = ci
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if h == 8 {
		bc = ck
		ac = cl
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = e2
	ac = cl
u:
	ad = bc - ac
	if 8 <= ad {
		goto ar
	}
	if i == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = i
	f = 0
at:
	ct = -1
	if h < 10 {
		goto au
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if h == 10 {
		bf = ct
		af = cu
		goto v
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = ff
	af = cu
v:
	cv = bf - af
	if 8 <= cv {
		goto av
	}
aw:
	cw = -1
	if h < 12 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h == 12 {
		bg = cw
		ag = cx
		bh = o
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bg = fg
	ag = cx
	bh = 1
w:
	cy = bg - ag
	if 4 <= cy {
		goto ay
	}
az:
	if h < 5 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cz < 0 {
		goto x
	}
	if f != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
ar:
	m.StepsLeft = b - 1
	e3 = Fn16312(m, l3, l4)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	if e3 == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+296))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = i
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = e5 << 24
	r = d + ac
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e6 <= 0 {
		goto aD
	}
	cs = o
aE:
	D = cs
j:
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+312)) = D
	fe = *(*int32)(unsafe.Add(a, uint32(l4)))
	if fe <= 0 {
		f = ae
		goto at
	}
	e = c
	goto a
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	D = 0
	goto j
aD:
	if r&3|base.B2i32(ad <= 0) != 0 {
		goto aF
	}
	if uint32(ad) <= 15 {
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if e7 != 1416784178 {
		goto e
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if e8&15 != 1 {
		goto e
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	cn = bd<<1 + cm<<4 + 16
	if uint32(ad) < uint32(cn) {
		goto e
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	m.StepsLeft = b - 1
	l = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	if l == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 0
	cp = 2
	cq = cm << (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = cq - 4
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = e9 << 11
	*(*uint16)(unsafe.Add(a, uint32(l)+22)) = uint16(co)
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = r
	cr = r + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	be = cr + bd<<1
	fc = *(*int32)(unsafe.Add(a, uint32(be+co<<(uint(cp)%32))))
	fd = *(*int32)(unsafe.Add(a, uint32(be)+512))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = fd
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = fc
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	cs = l
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	D = 0
	goto j
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	D = 0
	goto j
au:
	bf = ct
	af = -1
	goto v
av:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = int32(uint32(cv) >> 3)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
ax:
	bg = cw
	ag = -1
	bh = o
	goto w
ay:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = int32(uint32(cy) >> 2)
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + ag
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
y:
	if bh != 0 {
		goto aH
	}
	bi = -1
aI:
	if 14 <= h {
		goto aJ
	}
	cC = -1
aK:
	bj = cC - bi
	if bj < 4 {
		goto z
	}
	if 19 < uint32(bj) {
		goto aL
	}
	cD = 0
aM:
	if cD == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = int32(uint32(bj) >> 2)
	bk = d + bi
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bk
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if fk != 83887360 {
		goto aO
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if 1157627903 < uint32(fl) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cB
	goto y
aP:
	cB = cA + cz<<2
	goto A
x:
	if f == 0 {
		goto y
	}
	if i != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cA != 0 {
		goto aP
	}
	goto aB
aQ:
	fh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cB = fh
	goto A
aH:
	fi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = fi
	goto aI
z:
	cE = -1
	cF = 0
	if h < 14 {
		goto aR
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if h == 14 {
		bl = cE
		ah = cG
		bm = cF
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bl = fm
	ah = cG
	bm = 1
B:
	cH = bl - ah
	if 2 <= cH {
		goto aS
	}
aT:
	if bm != 0 {
		goto aU
	}
	bn = -1
aV:
	if 16 <= h {
		goto aW
	}
	cI = -1
aX:
	cJ = cI - bn
	if 2 <= cJ {
		goto aY
	}
	if f == 0 {
		j = c
		K = o
		goto f
	}
	if i == 0 {
		goto aC
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = f7
aZ:
	ds = base.B2i32(i != 0)
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = 0
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if f8<<16 != 131072 {
		j = c
		K = ds
		goto f
	}
	dt = -1
	if h < 16 {
		goto a0
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if h == 16 {
		bJ = dt
		aw = du
		goto C
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bJ = f9
	aw = du
C:
	dv = bJ - aw
	if 2 <= dv {
		goto a1
	}
	if i == 0 {
		goto a2
	}
	gX = *(*int64)(unsafe.Add(a, uint32(i)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = gX
	j = c
	K = 1
f:
	dx = -1
	dy = 0
	if h < 17 {
		goto a3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if h == 17 {
		bK = dx
		ax = dz
		bL = dy
		goto D
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bK = gb
	ax = dz
	bL = 1
D:
	dA = bK - ax
	if 2 <= dA {
		goto a4
	}
	if K == 0 {
		goto E
	}
	gY = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = gZ
E:
	if bL != 0 {
		goto a5
	}
	bO = -1
a6:
	if 19 <= h {
		goto a7
	}
	dG = -1
a8:
	if 256 <= dG-bO {
		goto a9
	}
	if f == 0 {
		goto F
	}
	if i != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cC = fj
	goto aK
aL:
	cD = f
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
aR:
	bl = cE
	ah = -1
	bm = cF
	goto B
aS:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+40)) = int32(uint32(cH) >> 1)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = d + ah
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
aU:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bn = fn
	goto aV
aW:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cI = fo
	goto aX
aY:
	if f == 0 {
		goto bb
	}
	if i == 0 {
		goto bc
	}
	fq = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = b - 1
	cK = Fn16084(m, fq)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+316)) = cK
	if cK != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	e = c
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
G:
	cZ = 0
	if c == cZ {
		bB = cZ
		goto H
	}
	F = d + bn
	c0 = 0
	bz = int32(uint32(cJ) >> 1)
	if base.B2i32(F == c0)|base.B2i32(bz == c0) != 0 {
		goto k
	}
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(F))))
	am = c1 & 65535
	if c1 < 0 {
		goto bd
	}
	if uint32(bz) <= uint32(am) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	c3 = am
	c4 = F + 2
be:
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	bB = 1
H:
	if bB == 0 {
		goto bf
	}
	if c != 0 {
		goto bg
	}
	bC = 0
bh:
	if 0 < bC {
		goto bi
	}
bj:
	bG = 55296
	t = 65536
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+316))
	as = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if dk <= t {
		goto bl
	}
	dp = dk
bm:
	dq = base.B2i32(t+1023 < dp)
bn:
	if dq == 0 {
		goto bo
	}
bp:
	dr = bG + 1
	if dr != 56320 {
		bG = dr
		t = t + 1024
		goto bk
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+316))
	m.StepsLeft = b - 1
	Fn16129(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+316))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = f6
	goto aZ
bq:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = b6
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = b6
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bo
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(k))) = 43451620
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 52
	fs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bo < fs {
		goto br
	}
	ai = int32(*(*int16)(unsafe.Add(a, _consts[27])))
	bp = 0
	ft = base.B2i32(bp <= ai)
	if ft == bp {
		goto bs
	}
	bq = ai
bt:
	p = bq & 65535
	cM = ai&32767 - p
	fv = base.I32_div_s(cM, int32(2))
	cN = fv + p
	m.StepsLeft = b - 1
	fw = Fn16070(m, k, cN+1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	if fw != 0 {
		goto bu
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+316)) = k
	fG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fG {
		e = c
		goto a
	}
	goto G
bc:
	m.StepsLeft = b - 1
	k = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	if k != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l3)+316)) = 0
	e = c
	goto a
br:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 1114112
	goto I
bs:
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	bq = fu
	goto bt
bu:
	if bp <= ai {
		goto bv
	}
	br = 2
bw:
	cO = br<<1 + 43490192
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if p == 0 {
		goto J
	}
	cP = p & 3
	if 4 <= uint32(p) {
		goto bx
	}
	bt = o
by:
	cT = 1
	bu = br<<(uint(cT)%32) + bt<<(uint(cT)%32) + 43490192
	bv = E + bt<<2
	cU = cP
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	*(*int32)(unsafe.Add(a, uint32(bv))) = fC
	cV = cU - 1
	if cV != 0 {
		bu = bu + 2
		bv = bv + 4
		cU = cV
		goto bz
	}
J:
	if 2 <= cM {
		goto bA
	}
	if bq&65535 != 0 {
		al = p
		goto K
	}
	by = 0
bB:
	*(*int32)(unsafe.Add(a, uint32(E+by<<2))) = 1114112
	cY = by + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cY
	goto I
bv:
	br = 1
	goto bw
bx:
	v = E
	bs = o
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = cO + bs
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	*(*int32)(unsafe.Add(a, uint32(v))) = fy
	cQ = 4
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(aj+2))))
	*(*int32)(unsafe.Add(a, uint32(v+cQ))) = fz
	cR = 8
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(aj+cQ))))
	*(*int32)(unsafe.Add(a, uint32(v+cR))) = fA
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aj+6))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = fB
	cS = bs + cR
	if p<<1&131064 != cS {
		v = v + 16
		bs = cS
		goto bD
	}
	if cP == 0 {
		goto J
	}
	bt = p & 65532
	goto by
K:
	fF = *(*int32)(unsafe.Add(a, uint32(E+al<<2-4)))
	if fF == 1114112 {
		cY = al
		goto bC
	}
	by = al
	goto bB
bA:
	ak = cO + p<<1
	cW = p
	bw = E + p<<2
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	*(*int32)(unsafe.Add(a, uint32(bw))) = fD | fE<<16
	cX = 4
	bx = cW + 1
	if bx < cN {
		ak = ak + cX
		cW = bx
		bw = bw + cX
		goto bE
	}
	al = bx
	goto K
k:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	bB = bA
	goto H
bd:
	c2 = am & 32767
	if uint32(bz) < uint32(c2+2) {
		goto k
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fH
	c3 = c2
	c4 = F + 4
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
bg:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = 2
	fJ = base.I32_div_s(fI-c5, c6)
	fK = base.I32_div_s(c5+fJ+1, c6)
	bC = fK
	goto bh
bi:
	an = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	bD = c + 780
	c7 = c + 776
	if base.B2i32(c == ao)|base.B2i32(an < ao)|(base.B2i32(bD == ao)|base.B2i32(c7 == ao)) != 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = an << 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq < G {
		goto bG
	}
	bE = (aq - G) << 1
	dd = c8 - G
	if dd <= bE {
		goto L
	}
	de = 1
	df = ap + G<<(uint(de)%32)
	bF = df + bE<<(uint(de)%32)
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+2)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fP<<16 | fQ
	dg = bE + 2
	if dd <= dg {
		H = 1114111
		goto g
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+6)))
	dh = 1
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(df+dg<<(uint(dh)%32)))))
	H = fR | fS<<16 - dh
g:
	*(*int32)(unsafe.Add(a, uint32(c7))) = H
L:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+316))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+780))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	fW = Fn16069(m, fT, fU, fV)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto b
	}
	di = an + 1
	if bC != di {
		an = di
		goto bF
	}
	goto bj
bG:
	c9 = 1
	da = ap + aq<<(uint(c9)%32)
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fL
	ar = aq | c9
	if uint32(ar) < uint32(G) {
		goto bH
	}
	if c8 <= ar {
		H = 1114111
		goto g
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(da)+4)))
	dc = 1
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ar<<(uint(dc)%32)))))
	H = fN | fO<<16 - dc
	goto g
bH:
	db = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ar<<(uint(db)%32)))))
	H = fM - db
	goto g
bl:
	bH = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	I = bH - 1
	if bH < 2 {
		J = I
		goto l
	}
	fY = *(*int32)(unsafe.Add(a, uint32(as+bH<<2-8)))
	if fY <= t {
		J = I
		goto l
	}
	dl = int32(uint32(I) >> 1)
	if dl == 0 {
		J = I
		goto l
	}
	at = dl
	dm = 0
	dn = I
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(as+at<<2)))
	fZ = base.B2i32(t < bI)
	if t < bI {
		goto bJ
	}
	au = at
bK:
	if t < bI {
		goto bL
	}
	av = dn
bM:
	do = int32(uint32(au+av) >> 1)
	if au != do {
		at = do
		dm = au
		dn = av
		goto bI
	}
	J = av
l:
	if J&1 != 0 {
		dq = 0
		goto bn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(as+J<<2)))
	dp = f0
	goto bm
bJ:
	au = dm
	goto bK
bL:
	av = at
	goto bM
bo:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+316))
	m.StepsLeft = b - 1
	f2 = Fn16072(m, f1, bG)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto b
	}
	goto bp
a0:
	bJ = dt
	aw = -1
	goto C
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = int32(uint32(dv) >> 1)
	dw = d + aw
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dw
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+1)))
	if ga<<8 == 512 {
		j = c
		K = ds
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = c
	goto a
a2:
	j = c
	K = 0
	goto f
a3:
	bK = dx
	ax = -1
	bL = dy
	goto D
a4:
	if f == 0 {
		goto bN
	}
	dB = d + ax
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bM
	dC = int32(uint32(dA)>>1) - bM
	dD = dC - 17
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dD
	if uint32(dC-274) <= 4294967041 {
		goto bO
	}
	dE = dB + 2
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dE
	bN = dE + bM<<1
	dF = bN + 32
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dF
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+32)))
	if gc != 0 {
		goto M
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+34)))
	if gd != 768 {
		goto M
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(dF+dD<<1-2))))
	if ge == 65280 {
		goto E
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
a5:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bO = gf
	goto a6
F:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ay = 0
	az = -1
	L = *(*int32)(unsafe.Add(a, uint32(bP)+52))
	if L == ay {
		y = az
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dJ&12 != 0 {
		goto bP
	}
	aA = 3071
bQ:
	gk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if gk != 0 {
		goto bR
	}
	dT = 1
bS:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aI = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = j + aI
	dV = L + gq<<1 + aI
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	if uint32(aA) < uint32(aJ) {
		goto bU
	}
	dW = 0
bV:
	if 4095 < uint32(aJ) {
		goto bW
	}
	dX = dW
bX:
	*(*uint16)(unsafe.Add(a, uint32(dU))) = uint16(dX)
	dY = 2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(dV+dY))))
	if uint32(aA) < uint32(aK) {
		goto bY
	}
	dZ = 0
bZ:
	if 4095 < uint32(aK) {
		goto b0
	}
	d0 = dZ
b1:
	*(*uint16)(unsafe.Add(a, uint32(dU+dY))) = uint16(d0)
	d1 = aI + 4
	if d1 != 768 {
		aI = d1
		goto bT
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d3 = 0
	if dT&base.B2i32(d2&2 == d3) == d3 {
		goto b2
	}
b3:
	y = d2 | aA<<16
h:
	d4 = dI & 65535
	gr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d4 != gr {
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if gs == 0 {
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if s != gt {
		goto d
	}
	if s != 0 {
		goto b4
	}
b5:
	gv = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if y != gv {
		goto d
	}
	if y < 0 {
		e = j
		goto a
	}
	bW = j
	bX = n + 56
	ea = 768
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eb == ec {
		goto b7
	}
	ee = eb - ec
b8:
	if ee == 0 {
		e = j
		goto a
	}
d:
	m.StepsLeft = b - 1
	g = Fn16552(m, l3+20)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	if g == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d4
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	Q = int32(uint32(dI)>>4)&7 | 4096
	aM = 0
	if Q < aM {
		R = aM
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+60))
	if Q < ef {
		goto ca
	}
	if Q&2147483640 != 4096 {
		R = aM
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	eg = 1
	eh = gy + ef<<(uint(eg)%32) + Q<<(uint(eg)%32) + -8192
cb:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if ei == 0 {
		R = aM
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	ej = 1
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gz+ei<<(uint(ej)%32))+2)))
	R = gA<<16 - ej
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	if R == 0 {
		goto cc
	}
	if s != 0 {
		goto cd
	}
ce:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aO = 0
	aP = -1
	T = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	if T == aO {
		X = aP
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if en&12 != 0 {
		goto cf
	}
	aQ = 3071
cg:
	gR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if gR != 0 {
		goto ch
	}
	ex = 1
ci:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aY = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = g + 56 + aY
	ez = T + gW<<1 + aY
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if uint32(aQ) < uint32(aZ) {
		goto ck
	}
	eA = 0
cl:
	if 4095 < uint32(aZ) {
		goto cm
	}
	eB = eA
cn:
	*(*uint16)(unsafe.Add(a, uint32(ey))) = uint16(eB)
	eC = 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ez+eC))))
	if uint32(aQ) < uint32(a0) {
		goto co
	}
	eD = 0
cp:
	if 4095 < uint32(a0) {
		goto cq
	}
	eE = eD
cr:
	*(*uint16)(unsafe.Add(a, uint32(ey+eC))) = uint16(eE)
	eF = aY + 4
	if eF != 768 {
		aY = eF
		goto cj
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eH = 0
	if ex&base.B2i32(eG&2 == eH) == eH {
		goto cs
	}
ct:
	X = eG | aQ<<16
i:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X
	e = j
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dH
	goto F
cu:
	dH = d + bO
	goto N
a7:
	gg = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dG = gg
	goto a8
a9:
	if f != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
ba:
	gh = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dH = gh
	goto N
bP:
	dK = int32(uint32(dJ)>>4)&7 + 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(gi) <= uint32(dK) {
		y = az
		goto h
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(L+dK<<1))))
	aA = gj
	goto bQ
bR:
	aB = 4096
	aC = 0
	w = ay
	aD = ay
	N = ay
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn16021(m, bP, aB)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gl+int32(uint32(aE)>>24)))))
	dM = 0
	if base.B2i32(2 <= uint32(aE))&base.B2i32(dL == dM) == dM {
		goto cw
	}
	m.StepsLeft = b - 1
	gm = Fn16029(m, n, aE)
	a = m.M
	b = m.StepsLeft
	x = gm
cx:
	if aB == 4100 {
		goto cy
	}
	if x == 0 {
		O = aC
		aF = w
		aG = aD
		P = N
		goto O
	}
	if uint32(x) < uint32(w) {
		y = az
		goto h
	}
	if w == aD {
		goto cz
	}
	dN = 0
cA:
	if base.B2i32(aC == 0)|N != 0 {
		goto cB
	}
	dO = dN
cC:
	O = aC
	aF = x
	aG = aD
	P = dO
O:
	dP = aB + 1
	if dP != 4104 {
		aB = dP
		aC = O
		w = aF
		aD = aG
		N = P
		goto cv
	}
	m.StepsLeft = b - 1
	aH = Fn16021(m, bP, 25)
	a = m.M
	b = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(gn+int32(uint32(aH)>>24)))))
	dR = 0
	if base.B2i32(2 <= uint32(aH))&base.B2i32(dQ == dR) == dR {
		goto cD
	}
	m.StepsLeft = b - 1
	gp = Fn16029(m, n, aH)
	a = m.M
	b = m.StepsLeft
	bQ = gp
cE:
	if uint32(bQ) < uint32(aF) {
		y = az
		goto h
	}
	if P != 0 {
		goto cF
	}
	dS = bQ
cG:
	dT = base.B2i32(uint32(O) < uint32(dS)) & base.B2i32(uint32(aG) < uint32(O))
	goto bS
cw:
	x = aE&16777215 | dL<<24
	goto cx
cy:
	O = x
	aF = w
	aG = w
	P = N
	goto O
cz:
	dN = x
	goto cA
cB:
	dO = N
	goto cC
cD:
	bQ = aH&16777215 | dQ<<24
	goto cE
cF:
	dS = P
	goto cG
bU:
	dW = aJ & 4088
	goto bV
bW:
	dX = aJ & 64512
	goto bX
bY:
	dZ = aK & 4088
	goto bZ
b0:
	d0 = aK & 64512
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(j+112))) = 0
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(j+104))) = eI
	*(*int64)(unsafe.Add(a, uint32(j+96))) = eI
	goto b3
b4:
	gu = *(*int32)(unsafe.Add(a, uint32(n)+40))
	d5 = s << 2
	bR = 0
	if d5 == bR {
		bV = bR
		goto P
	}
	bS = C
	bT = gu
	d6 = d5
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if d7 == d8 {
		goto cI
	}
	bV = d7 - d8
P:
	if bV != 0 {
		goto d
	}
	goto b5
cI:
	bU = 1
	d9 = d6 - bU
	if d9 != 0 {
		bS = bS + bU
		bT = bT + bU
		d6 = d9
		goto cH
	}
	bV = bR
	goto P
b7:
	bY = 1
	ed = ea - bY
	if ed != 0 {
		bW = bW + bY
		bX = bX + bY
		ea = ed
		goto b6
	}
	ee = 0
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	e = j
	goto a
ca:
	gx = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	eh = gx + Q<<1
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = j
	goto a
cd:
	ek = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gB <= ek {
		goto cJ
	}
n:
	goto ce
c:
	m.StepsLeft = b - 1
	Fn16028(m, g, i, C, s, l4)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto b
	}
	goto n
cJ:
	if ab == 0 {
		goto c
	}
	if q == 0 {
		goto cK
	}
	if q < 2 {
		goto c
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if gH != 0 {
		goto c
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(u+q<<2-4))))
	if gI == 0 {
		goto c
	}
cL:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if gJ != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	b0 = 0
	if q <= b0 {
		aN = b0
		goto Q
	}
	b1 = u
	b2 = b0
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+2)))
	if gM != 0 {
		aN = b2
		goto Q
	}
	em = b2 + 1
	if q != em {
		b1 = b1 + 4
		b2 = em
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	goto n
cK:
	bZ = ek
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bZ + ab
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if gC == 0 {
		goto c
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if gD == 0 {
		goto c
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if gE == 0 {
		goto c
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(S+4))))
	if gF == 0 {
		goto c
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(S+5))))
	if gG == 0 {
		goto c
	}
	el = bZ + 5
	if el != 255 {
		bZ = el
		goto cQ
	}
	goto cL
cM:
	gK = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn15495(m, gK)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	goto cN
Q:
	if q == aN {
		goto cP
	}
	b3 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u + aN<<(uint(b3)%32)
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(u+q<<(uint(b3)%32)-b3))))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q - aN
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = gN << 16
	goto n
cf:
	eo = int32(uint32(en)>>4)&7 + 1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(gP) <= uint32(eo) {
		X = aP
		goto i
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(T+eo<<1))))
	aQ = gQ
	goto cg
ch:
	aR = 4096
	aS = 0
	z = aO
	aT = aO
	U = aO
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aU = Fn16021(m, b4, aR)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(aU)>>24)))))
	eq = 0
	if base.B2i32(2 <= uint32(aU))&base.B2i32(ep == eq) == eq {
		goto cS
	}
	m.StepsLeft = b - 1
	gT = Fn16029(m, g, aU)
	a = m.M
	b = m.StepsLeft
	A = gT
cT:
	if aR == 4100 {
		goto cU
	}
	if A == 0 {
		V = aS
		aV = z
		aW = aT
		W = U
		goto R
	}
	if uint32(A) < uint32(z) {
		X = aP
		goto i
	}
	if z == aT {
		goto cV
	}
	er = 0
cW:
	if base.B2i32(aS == 0)|U != 0 {
		goto cX
	}
	es = er
cY:
	V = aS
	aV = A
	aW = aT
	W = es
R:
	et = aR + 1
	if et != 4104 {
		aR = et
		aS = V
		z = aV
		aT = aW
		U = W
		goto cR
	}
	m.StepsLeft = b - 1
	aX = Fn16021(m, b4, 25)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(gU+int32(uint32(aX)>>24)))))
	ev = 0
	if base.B2i32(2 <= uint32(aX))&base.B2i32(eu == ev) == ev {
		goto cZ
	}
	m.StepsLeft = b - 1
	gV = Fn16029(m, g, aX)
	a = m.M
	b = m.StepsLeft
	b5 = gV
c0:
	if uint32(b5) < uint32(aV) {
		X = aP
		goto i
	}
	if W != 0 {
		goto c1
	}
	ew = b5
c2:
	ex = base.B2i32(uint32(V) < uint32(ew)) & base.B2i32(uint32(aW) < uint32(V))
	goto ci
cS:
	A = aU&16777215 | ep<<24
	goto cT
cU:
	V = A
	aV = z
	aW = z
	W = U
	goto R
cV:
	er = A
	goto cW
cX:
	es = U
	goto cY
cZ:
	b5 = aX&16777215 | eu<<24
	goto c0
c1:
	ew = W
	goto c2
ck:
	eA = aZ & 4088
	goto cl
cm:
	eB = aZ & 64512
	goto cn
co:
	eD = a0 & 4088
	goto cp
cq:
	eE = a0 & 64512
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(g+168))) = 0
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(g+160))) = eJ
	*(*int64)(unsafe.Add(a, uint32(g+152))) = eJ
	goto ct
}
func Fn17415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, d, aU, cq, aV, cr, g, h, ac, cs, ct, aW, cu, cv, cw, B int32
	var cx, cy, cz, aX, aY, C, cA, aZ, cB, cC, cD, cE, a0, D, E, ad int32
	var ae, af, a1, a2, ag, ah, ai, F, a3, aj, ak, G, cF, a4, a5, al int32
	var cG, a6, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c, c6, a7, H, I int32
	var c7, J, a8, c8, c9, da, db, am, a9, dc, an, ba, bb, dd, de, bc int32
	var df, dg, bd, be, ao, bf, bg, dh, bh, di, dj, ap, bi, dk, dl, dm int32
	var v, dn, i, j, bj, do, dp, dq, bk, dr, ds, dt, k, l, bl, du int32
	var dv, dw, bm, dx, dy, dz, dA, dB, dC, dD, aq, bn, dE, bo, dF, ar int32
	var dG, dH, bp, as, dI, dJ, dK, dL, dM, dN, K, dO, dP, bq, at, dQ int32
	var au, dR, br, bs, dS, dT, L, bt, dU, r, av, N, dV, n, dW, bu int32
	var dX, dY, dZ, O, bv, d0, d1, o, d2, bw, d3, d4, d5, P, bx, d6 int32
	var s, aw, ax, p, d7, by, d8, d9, ea, Q, bz, eb, bA, ay, bB, bC int32
	var q, ec, bD, ed, ee, ef, R, bE, eg, bF, az, S, aA, f, w, eh int32
	var T, ei, bG, bH, ej, ek, el, em, x, U, bI, en, bJ, bK, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var bL, bM, eG, aB, eH, eI, e, eJ, bN, eK, eL, V, bO, t, aC, aD int32
	var W, eM, bP, eN, eO, bQ, bR, eP, eQ, eR, bS, bT, eS, eT, eU, eV int32
	var eW, aE, bU, eX, eY, y, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, bV, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, z, bW, fp, fq, fr, A, u, fs, bX, bY, X, ft, bZ, fu, fv int32
	var fw, fx, b0, Y, Z, aF, aG, aH, b1, b2, aI, aJ, aK, aa, b3, aL int32
	var aM, ab, fy, b4, b5, aN, fz, b6, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, b7, b8, b9, aO, ca, gE, cb int32
	var gF, gG, aP, cc, gH, gI, gJ, gK, cd, ce, cf, aQ, cg, gL, ch, gM int32
	var gN, aR, ci, gO, gP, gQ, gR, cj, ck, cl, aS, cm, gS, cn, gT, gU int32
	var aT, co, gV, gW, gX int32
	var gY, gZ, g0, g1, g2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cC, cF, cH, cJ, cL, cN, cP, cR, cT, cV, cX, cZ, c1, c3, dd, ds
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dy, dC, dK, eq, et, ev, ex, ez, eB, eD, eN, eS, e2, e5, e7, e9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fb, fd, ff, fh, fj, fl, fn, fv, fy, fA, fC, fE, fG, fI, fK, fM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fO, fQ, fS, fU, fW, fY, f0, f2, f4, f6, f8, ga, gc, ge, gg, gi
	_, _, _, _, _, _, _, _ = gk, gm, gp, gr, gt, gv, gx, gz
	cp = m.G0
	d = cp - 832
	m.G0 = d
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if aU == -1 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[29])))
	aV = cq
z:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cr != 0 {
		goto A
	}
	c5 = m.G0
	c = c5 - 3040
	m.G0 = c
	c6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < c6 {
		goto b
	}
	if l6 == 0 {
		goto B
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2948)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+2944)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+2932)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2940)) = c + 2952
	H = c + 2984
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 2993
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3036)) = I
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+2984))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+2840)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+2836)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+2832)) = c + 2844
	*(*int64)(unsafe.Add(a, uint32(c)+2824)) = 0
	J = c + 2876
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 2885
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2928)) = a8
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+2876))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(a8)
	m.StepsLeft = b - 1
	Fn17315(m, c+2000, l1, l7)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l7)))
	if da <= 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn15975(m, c+2052)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	if 0 < b7 {
		goto D
	}
E:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	if gH == 0 {
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+2008))
	m.StepsLeft = b - 1
	Fn15495(m, gI)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn15975(m, J)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+2828))
	if 0 < cd {
		goto F
	}
G:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2840)))
	if gO != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn15975(m, H)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+2936))
	if 0 < cj {
		goto J
	}
K:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2948)))
	if gV == 0 {
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+2940))
	m.StepsLeft = b - 1
	Fn15495(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
b:
	m.G0 = c + 3040
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
L:
	m.G0 = d + 832
	m.StepsLeft = b
	return
y:
	aV = 9059171
	goto z
A:
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+644)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+580)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+452)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+388)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+324)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+260)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+196)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+132)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(g)
	h = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+640)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+576)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	ac = d - -64
	m.StepsLeft = b - 1
	Fn17416(m, l0, l1, l2, l3, ac, l7)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17417(m, l0, l1, ac, l7)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aW = d + 704
	cu = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cu {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
	m.StepsLeft = b - 1
	Fn17418(m, l6, ac, 43, l7)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+708)))
	if cw&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn15601(m, d, aW)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(d)+828)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if aX < 0 {
		goto M
	}
	aY = aX >> 5
N:
	if aY == 0 {
		goto O
	}
	C = d + 772
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(C))) = d + 781
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = aZ
	cB = *(*int32)(unsafe.Add(a, uint32(d)+772))
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(aZ)
	m.StepsLeft = b - 1
	cC = Fn15564(m, C, B, d+828)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+828))
	if 0 < cE {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+772))
	D = 0
	E = 7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= D {
		goto R
	}
	ad = int32(uint32(D+E) >> 1)
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[30])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(af == 0)|base.B2i32(af != a1) != 0 {
		aj = af
		ak = a1
		goto k
	}
	a2 = 1
	ag = a0 + a2
	ah = ae + a2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if F == 0 {
		aj = F
		ak = ai
		goto k
	}
	a3 = 1
	if F == ai {
		ag = ag + a3
		ah = ah + a3
		goto S
	}
	aj = F
	ak = ai
k:
	G = aj - ak
	cF = base.B2i32(0 < G)
	if 0 < G {
		goto T
	}
	a4 = ad
U:
	if 0 < G {
		goto V
	}
	a5 = D
W:
	if G != 0 {
		D = a5
		E = a4
		goto Q
	}
	al = ae
l:
	m.StepsLeft = b - 1
	Fn15975(m, d+772)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a6 = al
X:
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = a6
	m.StepsLeft = b - 1
	cH = Fn15607(m, B)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	cJ = Fn15607(m, aW)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn15607(m, d+640)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cN = Fn15607(m, d+576)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cP = Fn15607(m, d+512)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cR = Fn15607(m, d+448)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn15607(m, d+384)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn15607(m, d+320)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cX = Fn15607(m, d+256)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cZ = Fn15607(m, d+192)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c1 = Fn15607(m, d+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c3 = Fn15607(m, d - -64)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 == 0 {
		goto L
	}
a:
	m.StepsLeft = b
	return
M:
	aY = cz
	goto N
O:
	a6 = 9059171
	goto X
P:
	al = 9059171
	goto l
R:
	al = 9059171
	goto l
T:
	a4 = E
	goto U
V:
	a5 = ad + 1
	goto W
B:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
	goto b
C:
	db = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	if 0 < db {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn15975(m, c+2052)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	if 0 < bd {
		goto aa
	}
ab:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	if dk != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	v = Fn17422(m, c+2704, l0, 8675711, 8542291)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2644)) = uint16(i)
	j = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+2640)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2580)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2576)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2516)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2512)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2452)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2448)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2388)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2384)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2324)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2320)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2260)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2256)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2196)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2192)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2132)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2128)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2068)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2064)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2004)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+2000)) = j
	m.StepsLeft = b - 1
	bj = Fn15943(m, c+1796, l0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dq != 0 {
		goto ae
	}
	bk = dp
af:
	m.StepsLeft = b - 1
	Fn17423(m, c+2932, bj, l2, bk, c+2000, l7)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ds = Fn15938(m, bj)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1732)) = uint16(k)
	l = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1668)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1664)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1604)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1540)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1536)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1476)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1472)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1412)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1348)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1344)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1284)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1220)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1216)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1156)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1152)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1092)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = l
	m.StepsLeft = b - 1
	bl = Fn15943(m, c+884, l0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)+64))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if dw != 0 {
		goto ag
	}
	bm = dv
ah:
	m.StepsLeft = b - 1
	Fn17423(m, c+2824, bl, l2, bm, c+1088, l7)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn15938(m, bl)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+824)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 11519572
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1668)))
	if dB&1 == 0 {
		goto ai
	}
	aq = c + 748
	bn = 8542291
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn
	m.StepsLeft = b - 1
	dE = Fn23713(m, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dE
	gY = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gY
	bo = c + 756
	m.StepsLeft = b - 1
	Fn17424(m, bo, c+8, l0, l2, l7)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+688)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, c+680, bo, ar, ar, l7)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dH {
		goto aj
	}
	bp = c + 616
	m.StepsLeft = b - 1
	as = Fn15601(m, bp, c+1088 - -64)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if dJ&1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	dK = Fn15613(m, as, c+1408)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if dM&1 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
m:
	dN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+556)) = uint16(dN)
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 11519572
	K = c + 548
	m.StepsLeft = b - 1
	Fn17377(m, K, bp, 0, 1, l7)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dP {
		goto ak
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(K)+8)))
	at = base.I32_extend16_s(bq)
	if bq&17 != 0 {
		au = 0
		goto n
	}
	if at&2 != 0 {
		au = c + 558
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	au = dQ
n:
	dR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if at < 0 {
		goto al
	}
	br = at >> 5
am:
	bs = 0
	m.StepsLeft = b - 1
	Fn17382(m, c+484, au, br, bs, bs)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+492))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+488)))
	if L < 0 {
		goto an
	}
	bt = L >> 5
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = bt
	if L&17 != 0 {
		r = 0
		goto o
	}
	if L&2 != 0 {
		r = c + 490
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+500))
	r = dU
o:
	av = 0
	N = c + 480
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if dV <= av {
		aA = r
		goto p
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(n) <= 55295 {
		goto ap
	}
	if uint32(n) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(n) {
		O = 4876
		goto c
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[31]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+dY<<1)+uint32(_consts[32]))))
	O = n&31 + dZ<<2
c:
	bv = 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(bv)%32))+uint32(_consts[32]))))
	if int32(base.Ui32(int32(28672))>>(uint(d0)%32))&bv == 0 {
		goto ar
	}
as:
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	if s <= 0 {
		az = s
		S = av
		goto q
	}
	aw = r
	ax = av
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32(p) <= 55295 {
		goto au
	}
	if uint32(p) <= 65535 {
		goto av
	}
	if 1114111 < uint32(p) {
		Q = 4876
		goto d
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[31]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+d9<<1)+uint32(_consts[32]))))
	Q = p&31 + ea<<2
d:
	bz = 1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(bz)%32))+uint32(_consts[32]))))
	if int32(base.Ui32(int32(28672))>>(uint(eb)%32))&bz == 0 {
		goto aw
	}
	bF = ax + 1
	if s != bF {
		aw = aw + 2
		ax = bF
		goto at
	}
	az = s
	S = s
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = az - S
	aA = r + S<<1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = aA
	f = c + 416
	w = *(*int32)(unsafe.Add(a, uint32(c)+480))
	eh = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	T = *(*int32)(unsafe.Add(a, uint32(c+412)))
	if T == 0 {
		goto ax
	}
	bG = -1
	bH = base.B2i32(w == bG)
	if bH&1|base.B2i32(w < bG) != 0 {
		goto r
	}
	if bH|1 != 0 {
		goto ay
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(T+w<<1))))
	if ej != 0 {
		goto r
	}
	x = w
	U = 8
s:
	if x <= 1023 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	bI = U | -32
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x + 0
t:
	en = *(*int32)(unsafe.Add(a, uint32(c)+412))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = en
	bJ = c + 680
	m.StepsLeft = b - 1
	bK = Fn16841(m, c+348, 43720636)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17380(m, bJ, bK, f, c+820, l7)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn15607(m, bK)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	et = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ev = Fn15607(m, c+484)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ex = Fn17376(m, c+548)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ez = Fn15607(m, c+616)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eB = Fn17376(m, bJ)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eD = Fn15607(m, c+756)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if 0 < es {
		goto e
	}
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+828))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(c)+824)))
	if bL < 0 {
		goto aC
	}
	bM = bL >> 5
aD:
	if bM == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	aB = Fn15601(m, c+284, c+820)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = m.G0
	e = eI - 384
	m.G0 = e
	eJ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+324)) = uint16(eJ)
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 11519572
	bN = 1
	m.StepsLeft = b - 1
	Fn17377(m, e+316, aB, bN, bN, l7)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < eL {
		goto u
	}
	V = e + 92
	bO = e + 28
	t = l6 + 76
	aC = c + 2000
	aD = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	W = Fn15601(m, e+252, aC)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+256)))
	if bP&1 == 0 {
		bR = bP
		goto v
	}
	m.StepsLeft = b - 1
	eN = Fn15613(m, W, c+2320)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+256)))
	if bQ&1 == 0 {
		bR = bQ
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
f:
	m.StepsLeft = b - 1
	fj = Fn15607(m, W)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
u:
	m.StepsLeft = b - 1
	fl = Fn17376(m, e+316)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.G0 = e + 384
	m.StepsLeft = b - 1
	fn = Fn15607(m, aB)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
aG:
	z = c + 220
	m.StepsLeft = b - 1
	bW = Fn15943(m, c+16, l0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17425(m, z, bW, 8542291, c+2000, c+1088, l7)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l7)))
	A = m.G0
	u = A + -64
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if bX < 0 {
		goto aH
	}
	bY = bX >> 5
aI:
	if bY == 0 {
		goto aJ
	}
	X = A + -60
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(X))) = A + -51
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = bZ
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(bZ)
	m.StepsLeft = b - 1
	fv = Fn15564(m, X, z, A+-4)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if 0 < fx {
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Y = 7
	Z = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y <= Z {
		goto aM
	}
	aF = int32(uint32(Y+Z) >> 1)
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[30])))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if base.B2i32(aH == 0)|base.B2i32(aH != b1) != 0 {
		aL = aH
		aM = b1
		goto w
	}
	b2 = 1
	aI = b0 + b2
	aJ = aG + b2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aa == 0 {
		aL = aa
		aM = aK
		goto w
	}
	b3 = 1
	if aa == aK {
		aI = aI + b3
		aJ = aJ + b3
		goto aN
	}
	aL = aa
	aM = aK
w:
	ab = aL - aM
	fy = base.B2i32(0 < ab)
	if 0 < ab {
		goto aO
	}
	b4 = aF
aP:
	if 0 < ab {
		goto aQ
	}
	b5 = Z
aR:
	if ab != 0 {
		Y = b4
		Z = b5
		goto aL
	}
	aN = aG
x:
	m.StepsLeft = b - 1
	Fn15975(m, A+-60)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	b6 = aN
aS:
	m.G0 = u - -64
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = b6
	m.StepsLeft = b - 1
	fA = Fn15607(m, z)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fC = Fn15938(m, bW)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	fQ = Fn15607(m, c+820)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fS = Fn15607(m, c+1728)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn15607(m, c+1664)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fW = Fn15607(m, c+1600)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fY = Fn15607(m, c+1536)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f0 = Fn15607(m, c+1472)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f2 = Fn15607(m, c+1408)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f4 = Fn15607(m, c+1344)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn15607(m, c+1280)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f8 = Fn15607(m, c+1216)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ga = Fn15607(m, c+1152)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gc = Fn15607(m, c+1088)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn15607(m, c+2640)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn15607(m, c+2576)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn15607(m, c+2512)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gk = Fn15607(m, c+2448)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gm = Fn15607(m, c+2384)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gp = Fn15607(m, c+2320)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gr = Fn15607(m, c+2256)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gt = Fn15607(m, c+2192)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gv = Fn15607(m, c+2128)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gx = Fn15607(m, c+2064)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gz = Fn15607(m, c+2000)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, v - -64)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, v+8)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto i
Y:
	am = 0
	a9 = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+2008))
	an = *(*int32)(unsafe.Add(a, uint32(dc+am)))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ba <= 0 {
		goto aU
	}
	bb = c + 2932
aV:
	m.StepsLeft = b - 1
	dd = Fn17306(m, bb, an, l7)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bc = a9 + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	if bc < df {
		am = am + 4
		a9 = bc
		goto aT
	}
	goto Z
aU:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0 - ba
	bb = c + 2824
	goto aV
aa:
	be = 0
	ao = be
	bf = be
	bg = bd
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+2008))
	bh = *(*int32)(unsafe.Add(a, uint32(dh+ao)))
	if bh != 0 {
		goto aX
	}
	ap = bg
aY:
	bi = bf + 1
	if bi < ap {
		ao = ao + 4
		bf = bi
		bg = ap
		goto aW
	}
	goto ab
aX:
	m.StepsLeft = b - 1
	Fn15508(m, bh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	ap = dj
	goto aY
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+2008))
	m.StepsLeft = b - 1
	Fn15495(m, dl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ad
ae:
	bk = l3
	goto af
ag:
	bm = l3
	goto ah
ak:
	m.StepsLeft = b - 1
	fI = Fn17376(m, c+548)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn15607(m, c+616)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fM = Fn17376(m, c+680)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fO = Fn15607(m, c+756)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto e
aj:
	m.StepsLeft = b - 1
	fE = Fn17376(m, c+680)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fG = Fn15607(m, c+756)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto e
ai:
	m.StepsLeft = b - 1
	dC = Fn15613(m, c+820, c+1664)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aB
al:
	br = dR
	goto am
an:
	bt = dT
	goto ao
ap:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[32]))))
	O = n&31 + dW<<2
	goto c
aq:
	if uint32(n) < 56320 {
		goto aZ
	}
	bu = 0
a0:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+bu)+uint32(_consts[32]))))
	O = n&31 + dX<<2
	goto c
aZ:
	bu = 640
	goto a0
ar:
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r+d1<<1-2))))
	if uint32(o) <= 55295 {
		goto a1
	}
	if uint32(o) <= 65535 {
		goto a2
	}
	if 1114111 < uint32(o) {
		P = 4876
		goto g
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[31]))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+d4<<1)+uint32(_consts[32]))))
	P = o&31 + d5<<2
g:
	bx = 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(bx)%32))+uint32(_consts[32]))))
	if int32(base.Ui32(int32(28672))>>(uint(d6)%32))&bx == 0 {
		aA = r
		goto p
	}
	goto as
a1:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[32]))))
	P = o&31 + d2<<2
	goto g
a2:
	if uint32(o) < 56320 {
		goto a3
	}
	bw = 0
a4:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+bw)+uint32(_consts[32]))))
	P = o&31 + d3<<2
	goto g
a3:
	bw = 640
	goto a4
au:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[32]))))
	Q = p&31 + d7<<2
	goto d
av:
	if uint32(p) < 56320 {
		goto a5
	}
	by = 0
a6:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+by)+uint32(_consts[32]))))
	Q = p&31 + d8<<2
	goto d
a5:
	by = 640
	goto a6
aw:
	bA = 1
	ay = s<<(uint(bA)%32) + r - 2
	bB = s + bA
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB - 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32(q) <= 55295 {
		goto a8
	}
	if uint32(q) <= 65535 {
		goto a9
	}
	if 1114111 < uint32(q) {
		R = 4876
		goto h
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[31]))))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+ee<<1)+uint32(_consts[32]))))
	R = q&31 + ef<<2
h:
	bE = 1
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(bE)%32))+uint32(_consts[32]))))
	if int32(base.Ui32(int32(28672))>>(uint(eg)%32))&bE != 0 {
		ay = ay - 2
		bB = bC
		goto a7
	}
	az = bC
	S = ax
	goto q
a8:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[32]))))
	R = q&31 + ec<<2
	goto h
a9:
	if uint32(q) < 56320 {
		goto ba
	}
	bD = 0
bb:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+bD)+uint32(_consts[32]))))
	R = q&31 + ed<<2
	goto h
ba:
	bD = 640
	goto bb
ax:
	ei = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ei)
	goto t
ay:
	if w != -1 {
		x = w
		U = 8
		goto s
	}
	m.StepsLeft = b - 1
	el = Fn15534(m, T)
	a = m.M
	b = m.StepsLeft
	em = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	x = el
	U = em
	goto s
r:
	ek = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ek)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto t
az:
	bI = U&31 | x<<5
	goto aA
aC:
	bM = eF
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn17418(m, l6, c+2000, 43, l7)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aG
bc:
	m.StepsLeft = b - 1
	ff = Fn17376(m, e+120)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fh = Fn15607(m, e+188)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto f
bd:
	m.StepsLeft = b - 1
	fd = Fn15607(m, e+188)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto f
v:
	eP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < eP {
		goto f
	}
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+192)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = 11519572
	eR = *(*int32)(unsafe.Add(a, uint32(e)+260))
	bS = base.I32_extend16_s(bR)
	if bS < 0 {
		goto be
	}
	bT = bS >> 5
bf:
	if bT == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn17378(m, e+316, W, e+188, l7)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < eV {
		goto bd
	}
bh:
	eW = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+128)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 11519572
	aE = e + 120
	bU = e + 188
	m.StepsLeft = b - 1
	Fn17377(m, aE, bU, 0, 1, l7)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < eY {
		goto bc
	}
	y = e + 12
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = l6 + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eZ
	gZ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gZ
	m.StepsLeft = b - 1
	e0 = Fn17067(m, e+24, aE, 43, e)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e2 = Fn15615(m, t+-64, bO)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = 43714660
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = e4
	g0 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(t))) = g2
	m.StepsLeft = b - 1
	e5 = Fn15607(m, bO)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e7 = Fn17376(m, aE)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e9 = Fn15607(m, bU)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fb = Fn15607(m, W)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bV = aD + 1
	if bV != 8 {
		t = t + 96
		aC = aC - -64
		aD = bV
		goto aF
	}
	goto u
be:
	bT = eR
	goto bf
bg:
	m.StepsLeft = b - 1
	eS = Fn15613(m, e+188, aB)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bh
aH:
	bY = fs
	goto aI
aJ:
	b6 = 9059171
	goto aS
aK:
	aN = 9059171
	goto x
aM:
	aN = 9059171
	goto x
aO:
	b4 = Y
	goto aP
aQ:
	b5 = aF + 1
	goto aR
D:
	b8 = 0
	b9 = b8
	aO = b8
	ca = b7
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+2008))
	cb = *(*int32)(unsafe.Add(a, uint32(gE+aO)))
	if cb != 0 {
		goto bj
	}
	aP = ca
bk:
	cc = b9 + 1
	if cc < aP {
		b9 = cc
		aO = aO + 4
		ca = aP
		goto bi
	}
	goto E
bj:
	m.StepsLeft = b - 1
	Fn15508(m, cb)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+2004))
	aP = gG
	goto bk
F:
	ce = 0
	cf = ce
	aQ = ce
	cg = cd
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+2832))
	ch = *(*int32)(unsafe.Add(a, uint32(gL+aQ)))
	if ch != 0 {
		goto bm
	}
	aR = cg
bn:
	ci = cf + 1
	if ci < aR {
		cf = ci
		aQ = aQ + 4
		cg = aR
		goto bl
	}
	goto G
bm:
	m.StepsLeft = b - 1
	Fn15508(m, ch)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+2828))
	aR = gN
	goto bn
H:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+2832))
	m.StepsLeft = b - 1
	Fn15495(m, gP)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto I
J:
	ck = 0
	cl = ck
	aS = ck
	cm = cj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+2940))
	cn = *(*int32)(unsafe.Add(a, uint32(gS+aS)))
	if cn != 0 {
		goto bp
	}
	aT = cm
bq:
	co = cl + 1
	if co < aT {
		cl = co
		aS = aS + 4
		cm = aT
		goto bo
	}
	goto K
bp:
	m.StepsLeft = b - 1
	Fn15508(m, cn)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+2936))
	aT = gU
	goto bq
}
func Fn17640(m *base.Module, l0 int32, l1 int32) {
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
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[33]))))
	if uint32(h) < 161 {
		ab = ci
		goto j
	}
	aa = ci
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa&127)+uint32(_consts[34]))))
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))))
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
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(am&114)+uint32(_consts[34]))))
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
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[36]))))
	c0 = cZ << 7
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c0)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[37]))))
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
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(bT)%32))+uint32(_consts[33]))))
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
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[33]))))
	aa = dG
	goto aa
a:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I&255)+uint32(_consts[34]))))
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
	l = 43738076
	goto a
a0:
	l = 43738072
	goto a
a1:
	l = 43738068
	goto a
a2:
	l = 43738064
	goto a
a3:
	l = 43738060
	goto a
a4:
	l = 43738056
	goto a
a5:
	l = 43738052
	goto a
a6:
	l = 43738048
	goto a
a7:
	l = 43738044
	goto a
a8:
	l = 43738040
	goto a
a9:
	l = 43738036
	goto a
ba:
	l = 43738032
	goto a
bb:
	l = 43738028
	goto a
bc:
	l = 43738024
	goto a
az:
	switch B&255 - 161 {
	case 0:
		goto ba
	default:
		goto w
	case 5:
		l = 43738020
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
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[38]))))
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
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[35]))))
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
func Fn18443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eN, d, eO, eP, eQ, bU, eR, eS, eT, eU, eV, eW, bV, eX, eY, eZ int32
	var e0, e1, e2, aK, aL, e3, aM, bW, bX, bY, bZ, e4, A, e5, b0, e6 int32
	var b1, e7, e8, l, aN, b2, b3, aO, p, aP, b4, b5, aQ, n, I, aR int32
	var e9, fa, b6, fb, J, aS, b7, aT, fc, aU, b8, af, ag, fd, fe, ah int32
	var ff, fg, b9, ca, cb, ai, cc, aj, S, fh, f, fi, T, cd, ce, ak int32
	var cf, cg, ch, ci, aV, aW, cj, ck, cl, cm, B, cn, aX, fj, U, al int32
	var co, fk, fl, cp, cq, fm, fn, cr, fo, am, an, aY, cs, aZ, ao, ap int32
	var aq, ct, fp, fq, cu, cv, cw, fr, fs, cx, cy, ar, cz, cA, cB, ft int32
	var fu, fv, fw, cC, fx, fy, fz, fA, fB, fC, fD, cD, fE, cE, fF, fG int32
	var fH, fI, fJ, fK, as, cF, cG, fL, cH, fM, cI, a0, fN, a1, cJ, fO int32
	var cK, fP, at, a2, V, cL, cM, fQ, cN, fR, cO, a3, fS, a4, cP, fT int32
	var cQ, fU, au, fV, cR, fW, a5, cS, fX, fY, fZ, f0, cT, f1, cU, f2 int32
	var f3, f4, f5, cV, f6, a6, cW, f7, cX, f8, av, f9, ga, gb, i, K int32
	var gc, C, e, a7, gd, aw, ge, gf, gg, gh, a8, cY, a9, cZ, c0, c1 int32
	var gi, gj, gk, gl, ba, gm, gn, ax, gp, gq, c, gr, gs, c2, bb, q int32
	var ay, gt, bc, bd, gu, be, c3, r, c4, c5, c6, D, W, c7, gv, gw int32
	var gx, gy, c8, c9, h, gz, gA, gB, gC, bf, bg, da, gD, gE, db, gF int32
	var dc, dd, gG, gH, de, gI, gJ, gK, df, az, gL, dg, gM, dh, bh, gN int32
	var gO, gP, gQ, bi, bj, gR, gS, gT, gU, bk, di, dj, dk, g, gV, gW int32
	var gX, gY, o, E, v, gZ, bl, g0, dl, dm, L, dn, g1, aA, w, do int32
	var g2, dp, dq, X, g3, dr, aB, ds, dt, x, g4, aC, Y, g5, du, g6 int32
	var bm, dv, dw, bn, dx, dy, g7, bo, aD, dz, dA, bp, dB, N, g8, dC int32
	var bq, g9, Z, ha, br, bs, dD, dE, bt, dF, bu, dG, dH, dI, dJ, dK int32
	var aa, dL, dM, hb, hc, dN, hd, dO, dP, he, hf, hg, hh, dQ, hi, dR int32
	var dS, hj, hk, hl, hm, j, s, bv, aE, bw, hn, dT, dU, ho, bx, by int32
	var hp, bz, dV, t, dW, dX, dY, F, bA, dZ, hq, hr, hs, ht, O, ab int32
	var d0, bB, d1, d2, hu, bC, bD, hv, bE, d3, u, d4, d5, d6, G, ac int32
	var d7, hw, hx, aF, hy, d8, d9, hz, hA, ea, hB, hC, bF, eb, hD, hE int32
	var hF, hG, ec, hH, ed, ee, ef, eg, eh, hI, hJ, y, ei, hK, ej, P int32
	var hL, hM, hN, ek, hO, hP, el, bG, bH, em, en, eo, ep, hQ, hR, bI int32
	var hS, hT, hU, hV, aG, hW, eq, hX, er, bJ, hY, hZ, h0, h1, bK, bL int32
	var h2, h3, h4, h5, bM, es, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var et, eu, ih, ii, ij, k, ik, il, bN, im, in, ev int32
	var z, ew, ex, io, ey, bO, aH, ez, eA, ip, eB, bP, aI, eC, bQ, eD int64
	var eE, eF, Q, eG, eH, aJ, eI, bR, eJ, eK, eL, H, bS, R, ad, ae int64
	var iq, ir, bT, eM, is, it int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eT, eZ, fp, fr, fz, fF, fH, gX, he, hl, hz, hB, hD, hF, hI, h6
	_, _, _, _, _, _, _ = h8, ia, ic, ie, ih, ik, im
	eN = m.G0
	d = eN - 192
	m.G0 = d
	eO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eO <= 0 {
		goto Q
	}
	ev = d
R:
	m.G0 = ev + 192
	m.StepsLeft = b
	return
Q:
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+132)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 11519572
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(eQ) < 32 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bU)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	m.StepsLeft = b - 1
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, l2, d+128, l6)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eV <= 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8410488
	bN = d
S:
	m.StepsLeft = b - 1
	im = Fn15607(m, bN+128)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	ev = bN
	goto R
u:
	eW = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 11519572
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(bV)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	m.StepsLeft = b - 1
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, bV, l3, d - -64, l6)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < e1 {
		goto T
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(d)+68)))
	if aK < 0 {
		goto U
	}
	aL = aK >> 5
V:
	if aL < 2 {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aK&2 != 0 {
		goto W
	}
	aM = e3
X:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	bX = 65535
	if base.B2i32(uint32((bW-4371)&bX) <= 65516)&base.B2i32(uint32((bW-4470)&bX) < 65515) == 0 {
		goto Y
	}
	bY = aM + aL<<1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY-2))))
	if uint32((bZ-4371)&65535) <= 65516 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8752074
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = d
b:
	m.StepsLeft = b - 1
	ik = Fn15607(m, k - -64)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il == 0 {
		bN = k
		goto S
	}
a:
	m.StepsLeft = b
	return
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8644044
	k = d
	goto b
n:
	if l1 != 15 {
		goto ab
	}
ac:
	aj = d - -64
	S = 0
	bQ = 0
	fh = m.G0
	f = fh - 400
	m.G0 = f
	fi = *(*int32)(unsafe.Add(a, uint32(l6)))
	if S < fi {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if T <= 0 {
		goto i
	}
	if T != 1 {
		goto ad
	}
	cj = S
	ck = S
ae:
	eF = *(*int64)(unsafe.Add(a, uint32(l0+200+cj<<3)))
	cl = base.I32_wrap_i64(eF)
	if uint32(cl-1174405120) < 3221225472 {
		goto af
	}
	cm = base.B2i32(cl&768 == 0)
ag:
	B = ck + cm
ah:
	if B != 0 {
		goto ai
	}
	cy = T
	eL = bQ
aj:
	ar = l0 + 200
	cz = cy
	H = eL
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int64)(unsafe.Add(a, uint32(ar)))
	R = bS & -49153
	cA = base.I32_wrap_i64(R)
	if uint32(cA-1174405120) <= 3221225471 {
		goto al
	}
	switch int32(uint32(cA)>>8) & 3 {
	case 0:
		goto v
	default:
		ad = R
		ae = H
	case 2:
		goto w
	}
j:
	*(*int64)(unsafe.Add(a, uint32(ar))) = ad
	cB = cz - 1
	if cB != 0 {
		ar = ar + 8
		cz = cB
		H = ae
		goto ak
	}
i:
	m.G0 = f + 400
	ft = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ft {
		k = d
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 32 <= uint32(fv) {
		goto am
	}
an:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if fJ != 0 {
		goto ao
	}
	as = d + 128
	cF = 0
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if cG&1 != 0 {
		goto ap
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	if cH&1 != 0 {
		at = cF
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cI = base.I32_extend16_s(cG)
	if cI < 0 {
		goto aq
	}
	a0 = cI >> 5
ar:
	fN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	a1 = base.I32_extend16_s(cH)
	if a1 < 0 {
		goto as
	}
	cJ = a1 >> 5
at:
	if a0 != cJ {
		at = cF
		goto o
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if a1&2 != 0 {
		goto au
	}
	cK = fO
av:
	m.StepsLeft = b - 1
	fP = Fn15619(m, l2, cK, a0)
	a = m.M
	b = m.StepsLeft
	at = base.B2i32(fP != 0)
o:
	if base.B2i32(at == 0) == 0 {
		goto aw
	}
	cR = -1
	fW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < fW {
		i = cR
		goto h
	}
	a5 = cR
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(cS)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	m.StepsLeft = b - 1
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, cS, l2, l6)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == 0 {
		i = a5
		goto h
	}
	cT = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < f1 {
		av = cT
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+44))
	m.StepsLeft = b - 1
	f4 = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, cU, l3, l6)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		av = cT
		goto p
	}
	cV = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if a6 < cV {
		goto ay
	}
	cW = a6 >> 5
az:
	if cW == 0 {
		av = cV
		goto p
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if a6&2 != 0 {
		goto aA
	}
	cX = f7
aB:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	av = base.B2i32(uint32((f8+21504)&65535) < 11172)
p:
	if av != 0 {
		i = a5
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	m.StepsLeft = b - 1
	ga = Fn18445(m, l0, l2, l3, l0+200, f9, -1, l6)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	i = ga
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if gc != 0 {
		et = i
		eu = K
		goto x
	}
	C = d + 128
	e = d - -64
	a7 = l0 + 200
	gd = m.G0
	aw = gd - 256
	m.G0 = aw
	ge = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ge {
		ax = i
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	gg = Fn18414(m, gf, C, e, aw)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != K {
		goto y
	}
	if K <= 0 {
		ax = i
		goto q
	}
	a8 = aw
	cY = K
	a9 = a7
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int64)(unsafe.Add(a, uint32(a9)))
	ir = *(*int64)(unsafe.Add(a, uint32(a8)))
	if iq != ir {
		goto y
	}
	cZ = 8
	c0 = cY - 1
	if c0 != 0 {
		a8 = a8 + cZ
		cY = c0
		a9 = a9 + cZ
		goto aC
	}
	ax = i
q:
	m.StepsLeft = b - 1
	Fn18446(m, l0, C, e, a7, K, ax, l6)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = m.G0
	c = gq - 896
	m.G0 = c
	gr = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gr {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if c2 < 0 {
		goto aD
	}
	bb = c2 >> 5
aE:
	if bb == 0 {
		goto k
	}
	q = bb
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = q - 1
	gt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if bc < 0 {
		goto aG
	}
	bd = bc >> 5
aH:
	if uint32(bd) <= uint32(ay) {
		D = 65535
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bc&2 != 0 {
		goto aI
	}
	be = gu
aJ:
	c3 = be + ay<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if r&63488 != 55296 {
		D = r
		goto d
	}
	if r&1024 == 0 {
		goto aK
	}
	if ay <= 0 {
		D = r
		goto d
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c3-2))))
	if c6&64512 != 55296 {
		D = r
		goto d
	}
	D = r + c6<<10 - 56613888
d:
	W = D
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(c7)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+40))
	m.StepsLeft = b - 1
	gx = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c7, W)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx == 0 {
		goto aM
	}
	if uint32(W) < 65536 {
		goto aN
	}
	c8 = -2
aO:
	c9 = c8 + q
	if c9 != 0 {
		q = c9
		goto aF
	}
k:
	m.G0 = c + 896
	m.G0 = aw + 256
aP:
	ij = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ij {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = fu
	k = d
	goto b
U:
	aL = e2
	goto V
W:
	aM = d + 70
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8752138
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = d
	goto b
Z:
	if uint32((bZ-4470)&65535) < 65515 {
		goto n
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bY-4))))
	if uint32((e4-4371)&65535) < 65517 {
		goto n
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	A = Fn18438(m, l0, l1, l5, l6)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b0 = l0 + 200
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	z = *(*int64)(unsafe.Add(a, uint32(b0+e6<<3-8)))
	if l1 == 0 {
		goto aR
	}
	ew = 0
	if base.B2i32(l1 != 3)|base.B2i32(z != ew) != 0 {
		b1 = base.B2i32(z == ew)
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8750799
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = d
	goto b
z:
	e7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if e7 <= 0 {
		goto aS
	}
	ah = 0
aT:
	ff = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ff {
		goto aU
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	b9 = base.I32_wrap_i64(z)
	if 3221225472 <= uint32(b9-1174405120) {
		goto aV
	}
	if 72057594037927935 < uint64(z) {
		ai = 0
		goto A
	}
	if b1 != 0 {
		goto aW
	}
	ca = 2
aX:
	if z&4278190080 == 0 {
		goto aY
	}
	cb = 1
aZ:
	ai = cb
A:
	if l1 < ai {
		goto a0
	}
	cc = ai
a1:
	*(*int64)(unsafe.Add(a, uint32(b0+fg<<3-8))) = base.I64_extend_i32_s(cc<<8) + (base.I64_extend_i32_u(ah<<24&1056964608) | (base.I64_extend_i32_u(ah&1040384)<<43 | base.I64_extend_i32_u(ah&8128)<<42)) + 4629700417037541376
	goto ac
aR:
	if base.B2i32(uint32(base.I32_wrap_i64(z)-1174405120) <= 3221225471)&base.B2i32(uint64(z) < 4294967296) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 8750860
		*(*int32)(unsafe.Add(a, uint32(l6))) = 16
		k = d
		goto b
	}
	b1 = base.B2i32(z == 0)
	goto z
aS:
	if l1 <= 0 {
		goto a2
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if base.B2i32(A < 0)|base.B2i32(l <= A) != 0 {
		p = A
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	ex = *(*int64)(unsafe.Add(a, uint32(aN+A<<3)))
	if ex&64 == 0 {
		p = A
		goto r
	}
	b2 = base.I32_wrap_i64(ex)
	if b2&3 != 0 {
		p = A
		goto r
	}
	b3 = int32(uint32(b2)>>8) & 1048575
	if b3 < l {
		goto a3
	}
	ey = 0
a4:
	bO = ey
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(uint32(base.I32_wrap_i64(bO))>>8) & 1048575
	if l <= aO {
		bO = 0
		goto B
	}
	aH = *(*int64)(unsafe.Add(a, uint32(aN+aO<<3)))
	ez = 0
	if base.B2i32(aH&8 != ez)|(base.B2i32(aH&2 != ez)|base.B2i32(uint64(aH) < 360287970189639680)) != 0 {
		bO = aH
		goto B
	}
	p = aO
r:
	if base.B2i32(l1 == 1)|base.B2i32(p < 0)|base.B2i32(l <= p) != 0 {
		n = p
		I = l
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	eA = *(*int64)(unsafe.Add(a, uint32(aP+p<<3)))
	if eA&32 == 0 {
		n = p
		I = l
		goto l
	}
	b4 = base.I32_wrap_i64(eA)
	if b4&2 != 0 {
		n = p
		I = l
		goto l
	}
	b5 = int32(uint32(b4)>>8) & 1048575
	if b5 < l {
		goto a5
	}
	eB = 0
a6:
	bP = eB
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(uint32(base.I32_wrap_i64(bP))>>8) & 1048575
	if l <= aQ {
		bP = 0
		goto C
	}
	aI = *(*int64)(unsafe.Add(a, uint32(aP+aQ<<3)))
	eC = 3
	if base.B2i32(aI&8 != 0)|(base.B2i32(aI&eC == eC)|base.B2i32(uint64(aI) < 360287970189639680)) != 0 {
		bP = aI
		goto C
	}
	n = aQ
	I = l
l:
	aR = 0
	if base.B2i32(n < aR)|base.B2i32(I <= n) != 0 {
		af = n
		ag = aR
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+n<<3)))
	b6 = int32(uint32(fa)>>8) & 1048575
	if b6 == 0 {
		af = n
		ag = aR
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	aS = b6
	aT = n
	J = aS
	b7 = aT
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J < I {
		goto a8
	}
	aU = 0
a9:
	if aU&3 <= l1 {
		goto ba
	}
	b8 = int32(uint32(aU)>>8) & 1048575
	if b8 != 0 {
		aS = b8
		aT = J
		J = aS
		b7 = aT
		goto a7
	}
	af = J
	ag = 0
s:
	m.StepsLeft = b - 1
	fd = Fn18441(m, l0, af, ag, base.I64_extend_i32_s(l1|8), l6)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ah = fd
	goto aT
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	n = A
	I = e8
	goto l
a3:
	io = *(*int64)(unsafe.Add(a, uint32(aN+b3<<3)))
	ey = io
	goto a4
a5:
	ip = *(*int64)(unsafe.Add(a, uint32(aP+b5<<3)))
	eB = ip
	goto a6
ba:
	af = b7
	ag = J
	goto s
a8:
	fc = *(*int32)(unsafe.Add(a, uint32(fb+J<<3)))
	aU = fc
	goto a9
aU:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8471091
	k = d
	goto b
aV:
	ai = int32(uint32(b9)>>8) & 3
	goto A
aW:
	ca = 15
	goto aX
aY:
	cb = ca
	goto aZ
a0:
	cc = l1
	goto a1
ad:
	cd = S
	ce = S
	ak = l0 + 208
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int64)(unsafe.Add(a, uint32(ak-8)))
	cf = base.I32_wrap_i64(eD)
	if uint32(cf-1174405120) < 3221225472 {
		goto bc
	}
	cg = base.B2i32(cf&768 == 0)
bd:
	eE = *(*int64)(unsafe.Add(a, uint32(ak)))
	ch = base.I32_wrap_i64(eE)
	if uint32(ch-1174405120) < 3221225472 {
		goto be
	}
	ci = base.B2i32(ch&768 == 0)
bf:
	aV = ce + cg + ci
	aW = cd + 2
	if T&2147483646 != aW {
		cd = aW
		ce = aV
		ak = ak + 16
		goto bb
	}
	if T&1 == 0 {
		B = aV
		goto ah
	}
	cj = aW
	ck = aV
	goto ae
bc:
	cg = base.B2i32(72057594037927935 < uint64(eD))
	goto bd
be:
	ci = base.B2i32(72057594037927935 < uint64(eE))
	goto bf
af:
	cm = base.B2i32(72057594037927935 < uint64(eF))
	goto ag
ai:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	aX = base.I32_extend16_s(cn)
	if cn&17 != 0 {
		U = 0
		goto D
	}
	if aX&2 != 0 {
		U = aj + 6
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	U = fj
D:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+380)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(f)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+368)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+388)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+384)) = U
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 43493364
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 48
	fk = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aX < al {
		goto bg
	}
	cp = aX >> 5
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+392)) = U + cp<<1
	m.StepsLeft = b - 1
	cq = Fn16172(m, f+8, l6)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fn <= 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8644484
	m.StepsLeft = b - 1
	fp = Fn16169(m, f+8)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto i
bg:
	cp = fl
	goto bh
E:
	if cw != 0 {
		goto bj
	}
	eK = eJ<<(uint(base.I64_extend_i32_u(B<<1-2))%64) | bR
bk:
	m.StepsLeft = b - 1
	fr = Fn16169(m, f+8)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if cx <= 0 {
		goto i
	}
	cy = cx
	eL = eK
	goto aj
F:
	cw = base.B2i32(cu < B)
	bR = eI
	eJ = base.I64_extend_i32_u(cv)
	goto E
bl:
	cu = ao
	cv = 1
	eI = Q
	goto F
bi:
	if cq < 2 {
		cw = 1
		bR = bQ
		eJ = 0
		goto E
	}
	cr = 0
	fo = *(*int32)(unsafe.Add(a, uint32(f)+32))
	am = cr
	an = cr
	aY = fo
	cs = cq - 1
	Q = bQ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int64)(unsafe.Add(a, uint32(aY)))
	if uint64(eG) < 4294967296 {
		ap = am
		aq = an
		aJ = Q
		goto G
	}
	aZ = int32(uint32(base.I32_wrap_i64(eG))>>14) & 3
	ao = am + 1
	if ao < B {
		goto bn
	}
	if ao == B {
		goto bo
	}
	if an != aZ {
		goto bl
	}
	eH = Q
bp:
	ap = ao
	aq = an
	aJ = eH
G:
	ct = cs - 1
	if ct != 0 {
		am = ap
		an = aq
		aY = aY + 8
		cs = ct
		Q = aJ
		goto bm
	}
	cu = ap
	cv = aq
	eI = aJ
	goto F
bn:
	eH = base.I64_extend_i32_u(aZ)<<(uint(base.I64_extend_i32_u(am<<1))%64) | Q
	goto bp
bo:
	ap = B
	aq = aZ
	aJ = Q
	goto G
bj:
	eK = bR
	goto bk
w:
	ad = R | 32768
	ae = H
	goto j
v:
	ad = R | H<<14&49152
	ae = H >> 2
	goto j
al:
	if 72057594037927935 < uint64(bS) {
		goto v
	}
	if bS&4278190080 != 0 {
		ad = R
		ae = H
		goto j
	}
	if base.B2i32(R == 0) == 0 {
		goto w
	}
	ad = 0
	ae = H
	goto j
am:
	fw = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(cC)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	m.StepsLeft = b - 1
	fz = m.T0[fy].(func(*base.Module, int32, int32, int32, int32) int32)(m, cC, l4, d, l6)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fB <= 0 {
		goto bq
	}
	cE = 8590422
br:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cE
	m.StepsLeft = b - 1
	fF = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	k = d
	goto b
bs:
	m.StepsLeft = b - 1
	fH = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto an
bq:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	m.StepsLeft = b - 1
	cD = Fn18412(m, fC, d, l0+200, fD)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = cD
	if cD < 32 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	cE = 8973065
	goto br
x:
	m.StepsLeft = b - 1
	ih = Fn18445(m, l0, d+128, d - -64, l0+200, eu, et, l6)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto aP
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	et = -1
	eu = fK
	goto x
ap:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	at = fL & 1
	goto o
aq:
	a0 = fM
	goto ar
as:
	cJ = fN
	goto at
au:
	cK = d + 134
	goto av
aw:
	a2 = -1
	V = d - -64
	cL = 0
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if cM&1 != 0 {
		goto bt
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if cN&1 != 0 {
		au = cL
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cO = base.I32_extend16_s(cM)
	if cO < 0 {
		goto bu
	}
	a3 = cO >> 5
bv:
	fS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	a4 = base.I32_extend16_s(cN)
	if a4 < 0 {
		goto bw
	}
	cP = a4 >> 5
bx:
	if a3 != cP {
		au = cL
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if a4&2 != 0 {
		goto by
	}
	cQ = fT
bz:
	m.StepsLeft = b - 1
	fU = Fn15619(m, l3, cQ, a3)
	a = m.M
	b = m.StepsLeft
	au = base.B2i32(fU != 0)
t:
	if base.B2i32(au == 0) == 0 {
		i = a2
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fV <= 0 {
		a5 = a2
		goto ax
	}
	i = a2
	goto h
bt:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	au = fQ & 1
	goto t
bu:
	a3 = fR
	goto bv
bw:
	cP = fS
	goto bx
by:
	cQ = V + 6
	goto bz
ay:
	cW = f6
	goto az
aA:
	cX = l3 + 6
	goto aB
y:
	if i == -1 {
		goto bA
	}
	ba = i
bB:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn18401(m, gm, C, e, ba, l6)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ax = ba
	goto q
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gi = *(*int32)(unsafe.Add(a, uint32(c1)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+16))
	m.StepsLeft = b - 1
	gk = m.T0[gj].(func(*base.Module, int32, int32, int32, int32) int32)(m, c1, a7, K, l6)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	ba = gk
	goto bB
aD:
	bb = gs
	goto aE
aM:
	if 4294967276 < uint32(W-4371) {
		goto k
	}
	h = c + 488
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(gz)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(h))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 540
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	gB = Fn16168(m, gA, W, h)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if gB != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	ie = Fn16079(m, h)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto k
aG:
	bd = gt
	goto aH
aI:
	be = e + 6
	goto aJ
aK:
	c4 = ay + 1
	if c4 == bd {
		D = r
		goto d
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(be+c4<<1))))
	if c5&64512 != 56320 {
		D = r
		goto d
	}
	W = r<<10 + c5 - 56613888
	goto aL
aN:
	c8 = -1
	goto aO
bC:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+428)) = uint16(bf)
	bg = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = bg
	*(*uint16)(unsafe.Add(a, uint32(c)+364)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = bg
	*(*uint16)(unsafe.Add(a, uint32(c)+300)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = bg
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = da
	*(*int32)(unsafe.Add(a, uint32(c))) = 43493664
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h == da {
		goto bE
	}
	m.StepsLeft = b - 1
	gD = Fn16088(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gD - 1
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(gE)+44))
	if db != 0 {
		goto bF
	}
	dc = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dc
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dd
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	gG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gG < dd {
		goto H
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	de = 0
	m.StepsLeft = b - 1
	gI = Fn16090(m, gH, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gK = Fn16089(m, gJ, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gK
H:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = df
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if az <= gL {
		goto bH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dg < gM {
		goto bI
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if gR <= bj {
		di = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj + 1
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+44))
	m.StepsLeft = b - 1
	gU = Fn15757(m, gT, bj)
	a = m.M
	b = m.StepsLeft
	bk = gU
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk
	di = 1
bJ:
	if di != 0 {
		goto J
	}
bK:
	m.StepsLeft = b - 1
	h6 = Fn16473(m, c)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h8 = Fn15607(m, c+296)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ia = Fn15607(m, c+360)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn15607(m, c+424)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	eM = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = eM
	goto H
bF:
	gF = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = gF
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az + 1
	bk = 0
	goto I
bI:
	dh = 1
	bh = dg + dh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bh
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gO = Fn16090(m, gN, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gQ = Fn16089(m, gP, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gQ
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi + dh
	bk = 0
	goto I
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = c + 424
	gV = *(*int32)(unsafe.Add(a, uint32(dj)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+28))
	m.StepsLeft = b - 1
	gX = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, dj, dk, g)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	o = c + 360
	E = c + 296
	v = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if v < gZ {
		y = v
		goto c
	}
	bl = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	dm = base.I32_extend16_s(dl)
	if dm < bl {
		goto bL
	}
	L = dm >> 5
bM:
	if bl < L {
		goto bN
	}
	dn = L
bO:
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dl&2 != 0 {
		goto bP
	}
	aA = g1
bQ:
	w = dn
	do = 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w < L {
		goto bS
	}
	if 0 <= L {
		x = w
		goto K
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(aA+w<<1))))
	if dp == 0 {
		x = w
		goto K
	}
	dq = dp
bT:
	X = w + 1
	if dq&64512 != 55296 {
		aB = X
		goto L
	}
	if X == L {
		aB = X
		goto L
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(aA+X<<1))))
	if g3&64512 == 56320 {
		goto bU
	}
	dr = X
bV:
	aB = dr
L:
	ds = 1
	dt = do - ds
	if ds < dt {
		w = aB
		do = dt
		goto bR
	}
	x = aB
K:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aC < 0 {
		goto bW
	}
	Y = aC >> 5
bX:
	if x == Y {
		y = v
		goto c
	}
	if aC&1 != 0 {
		goto bY
	}
	du = 2147483647
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aC&2 != 0 {
		goto bZ
	}
	bm = g6
b0:
	if x < Y {
		goto b1
	}
	dv = Y
b2:
	dw = 0
	if dw <= x {
		goto b3
	}
	bn = dw
b4:
	dx = Y - bn
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dy&1 != 0 {
		aa = 255
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = base.I32_extend16_s(dy)
	if bo < 0 {
		goto b5
	}
	aD = bo >> 5
b6:
	if q < aD {
		goto b7
	}
	dz = aD
b8:
	dA = 0
	if dA <= q {
		goto b9
	}
	bp = dA
ca:
	dB = aD - bp
	if du < dB {
		goto cb
	}
	N = dB
cc:
	if bm == 0 {
		goto cd
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dC = bn << 1
	bq = bm + dC
	if dx < 0 {
		goto ce
	}
	Z = dx
cf:
	ha = base.B2i32(N < Z)
	br = base.B2i32(Z < N) - ha
	if N < Z {
		goto cg
	}
	bs = Z
ch:
	if bs <= 0 {
		aa = br
		goto m
	}
	if bo&2 != 0 {
		goto ci
	}
	dD = g8
cj:
	dE = bp<<1 + dD
	if dE == bq {
		aa = br
		goto m
	}
	bt = dE
	dF = bs + 1
	bu = bq
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dG == dH {
		goto cl
	}
	aa = int32(uint32(dG-dH)>>15) | 1
m:
	dL = base.I32_extend8_s(aa)
cm:
	dM = dL
cn:
	if dM == 0 {
		y = v
		goto c
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if hb&1 != 0 {
		goto co
	}
cp:
	dN = 0
	hd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dO = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if dO < dN {
		goto cq
	}
	dP = dO >> 5
cr:
	m.StepsLeft = b - 1
	he = Fn15643(m, o, dN, dP, e, 0, q)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if hg&1 != 0 {
		goto cs
	}
ct:
	dQ = 0
	hi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if dR < dQ {
		goto cu
	}
	dS = dR >> 5
cv:
	m.StepsLeft = b - 1
	hj = Fn15643(m, E, dQ, dS, e, 0, q-x)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hl = Fn15618(m, hj, dk)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	j = x
	s = q
	bv = v
	aE = -1
	bw = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE < 0 {
		goto cw
	}
	O = aE
	ab = bw
cx:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	d1 = bB >> 5
	if bB < 0 {
		goto cy
	}
	d2 = d1
cz:
	if j < d2 {
		goto cA
	}
	if O < 0 {
		ed = bB
		ee = d1
		ef = d0
		goto N
	}
	eb = 255
	if uint32(ab&eb) < uint32(bv&eb) {
		y = v
		goto c
	}
	m.StepsLeft = b - 1
	hD = Fn15645(m, o, e, s, 2147483647)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hF = Fn15645(m, E, e, s, 2147483647)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	ei = 1
cB:
	if ei == 0 {
		goto e
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ej = c + 48
	m.StepsLeft = b - 1
	P = Fn18414(m, hK, C, o, ej)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if 31 < P {
		goto e
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hM {
		goto e
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ek = c + 640
	m.StepsLeft = b - 1
	hO = Fn18414(m, hN, C, E, ek)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != P {
		goto O
	}
	if P <= 0 {
		goto e
	}
	el = P
	bG = ek
	bH = ej
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int64)(unsafe.Add(a, uint32(bH)))
	it = *(*int64)(unsafe.Add(a, uint32(bG)))
	if is != it {
		goto O
	}
	em = 8
	en = el - 1
	if en != 0 {
		el = en
		bG = bG + em
		bH = bH + em
		goto cC
	}
e:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aG <= hW {
		goto cD
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eq < hX {
		goto cE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h2 <= bL {
		es = 0
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bL + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
	m.StepsLeft = b - 1
	h5 = Fn15757(m, h4, bL)
	a = m.M
	b = m.StepsLeft
	bM = h5
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	es = 1
cF:
	if es != 0 {
		goto J
	}
	goto bK
c:
	ei = y
	goto cB
bL:
	L = g0
	goto bM
bN:
	dn = bl
	goto bO
bP:
	aA = c + 430
	goto bQ
bS:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(aA+w<<1))))
	dq = g2
	goto bT
bU:
	dr = w + 2
	goto bV
bW:
	Y = g4
	goto bX
bY:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	dM = (g5 ^ -1) & 1
	goto cn
bZ:
	bm = c + 430
	goto b0
b1:
	dv = x
	goto b2
b3:
	bn = dv
	goto b4
b5:
	aD = g7
	goto b6
b7:
	dz = q
	goto b8
b9:
	bp = dz
	goto ca
cb:
	N = du
	goto cc
cd:
	dL = base.I32_extend8_s(base.B2i32(N != 0))
	goto cm
ce:
	m.StepsLeft = b - 1
	g9 = Fn15534(m, bq+dC)
	a = m.M
	b = m.StepsLeft
	Z = g9
	goto cf
cg:
	bs = N
	goto ch
ci:
	dD = e + 6
	goto cj
cl:
	dI = 2
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		bt = bt + dI
		dF = dK
		bu = bu + dI
		goto ck
	}
	aa = br
	goto m
co:
	hc = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hc)
	goto cp
cq:
	dP = hd
	goto cr
cs:
	hh = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(hh)
	goto ct
cu:
	dS = hi
	goto cv
N:
	eg = 1
	if ed < 0 {
		goto cG
	}
	eh = ee
cH:
	if eh <= j {
		y = eg
		goto c
	}
	m.StepsLeft = b - 1
	hI = Fn15645(m, o, g, j, 2147483647)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	y = eg
	goto c
cI:
	ec = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	hH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ed = ec
	ee = ec >> 5
	ef = hH
	goto N
cw:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dT < 0 {
		goto cJ
	}
	dU = dT >> 5
cK:
	if dU <= s {
		goto cI
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if bx < 0 {
		goto cL
	}
	by = bx >> 5
cM:
	if uint32(by) <= uint32(s) {
		F = 65535
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bx&2 != 0 {
		goto cN
	}
	bz = hp
cO:
	dV = bz + s<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	if t&63488 != 55296 {
		F = t
		goto f
	}
	if t&1024 == 0 {
		goto cP
	}
	if s <= 0 {
		F = t
		goto f
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dV-2))))
	if dY&64512 != 55296 {
		F = t
		goto f
	}
	F = t + dY<<10 - 56613888
f:
	bA = F
cQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+40))
	m.StepsLeft = b - 1
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, dZ, bA)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	O = bA
	ab = hs
	goto cx
cJ:
	dU = hn
	goto cK
cL:
	by = ho
	goto cM
cN:
	bz = e + 6
	goto cO
cP:
	dW = s + 1
	if dW == by {
		F = t
		goto f
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(bz+dW<<1))))
	if dX&64512 != 56320 {
		F = t
		goto f
	}
	bA = t<<10 + dX - 56613888
	goto cQ
cy:
	d2 = d0
	goto cz
cA:
	hu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bC < 0 {
		goto cR
	}
	bD = bC >> 5
cS:
	if uint32(bD) <= uint32(j) {
		G = 65535
		goto g
	}
	hv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bC&2 != 0 {
		goto cT
	}
	bE = hv
cU:
	d3 = bE + j<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	if u&63488 != 55296 {
		G = u
		goto g
	}
	if u&1024 == 0 {
		goto cV
	}
	if j <= 0 {
		G = u
		goto g
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d3-2))))
	if d6&64512 != 55296 {
		G = u
		goto g
	}
	G = u + d6<<10 - 56613888
g:
	ac = G
cW:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(d7)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+40))
	m.StepsLeft = b - 1
	aF = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, d7, ac)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d8 = 255
	d9 = ab & d8
	if uint32(d9) <= uint32((aF-1)&d8) {
		y = v
		goto c
	}
	if uint32(aF) < uint32(d9) {
		goto cX
	}
	if ac != O {
		y = v
		goto c
	}
	m.StepsLeft = b - 1
	hB = Fn15618(m, o, O)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if uint32(O) < 65536 {
		goto cY
	}
	bF = 2
cZ:
	j = j + bF
	s = bF + s
	bv = aF
	aE = -1
	bw = ab
	goto M
cR:
	bD = hu
	goto cS
cT:
	bE = c + 430
	goto cU
cV:
	d4 = j + 1
	if d4 == bD {
		G = u
		goto g
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(bE+d4<<1))))
	if d5&64512 != 56320 {
		G = u
		goto g
	}
	ac = u<<10 + d5 - 56613888
	goto cW
cX:
	m.StepsLeft = b - 1
	hz = Fn15618(m, o, ac)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if uint32(ac) < 65536 {
		goto c0
	}
	ea = 2
c1:
	j = ea + j
	bv = aF
	aE = O
	bw = ab
	goto M
c0:
	ea = 1
	goto c1
cY:
	bF = 1
	goto cZ
cG:
	eh = ef
	goto cH
O:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ep = c + 48
	hQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	m.StepsLeft = b - 1
	bI = m.T0[hR].(func(*base.Module, int32, int32, int32, int32) int32)(m, eo, ep, P, l6)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn18401(m, hT, C, c+296, bI, l6)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if bI == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn18446(m, l0, C, c+360, ep, P, bI, l6)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto e
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 1
	bM = 0
	goto P
cE:
	er = 1
	bJ = eq + er
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ
	hY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	hZ = Fn16090(m, hY, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	h1 = Fn16089(m, h0, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bK + er
	bM = 0
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8471120
	k = d
	goto b
}
func Fn18902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 43677768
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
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
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[39]))))
	hZ = 32
	f = c + hZ
	h0 = c + 240
	h1 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(h1)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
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
	Fn15590(m, f)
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
	oO = Fn18910(m, l0, l2, u, L+12)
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
	Fn15590(m, f)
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
	o7 = Fn18910(m, l0, l2, v, N+12)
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
	Fn15590(m, f)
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
	jz = Fn15757(m, pr, bF)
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
	pw = Fn18906(m, l0, O, cu, f)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	jG = Fn15757(m, py, cu)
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
	jN = Fn18907(m, l0, jM)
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
	qC = Fn15607(m, f)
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
	qE = Fn15607(m, e)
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
	nY = Fn18906(m, l0, aa, bw, e)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n0 = Fn18920(m, nY)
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
	Fn15590(m, e)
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
	nT = Fn18920(m, e)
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
	nj = Fn18909(m, l2, c+228, e)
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
	nn = Fn18920(m, nj)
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
	nd = Fn18908(m, l2, c+228, e)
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
	nh = Fn18920(m, nd)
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
	hD = 46125020
	mW = *(*int32)(unsafe.Add(a, _consts[40]))
	if mW != 0 {
		goto D
	}
	mX = *(*int32)(unsafe.Add(a, _consts[40]))
	if mX != 0 {
		goto D
	}
	mY = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if mY == 0 {
		goto bG
	}
bH:
	m0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if m0 != 0 {
		goto D
	}
	m1 = 46120644
	m2 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = hD
	*(*int32)(unsafe.Add(a, _consts[43])) = m2
	*(*int32)(unsafe.Add(a, _consts[40])) = hD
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
	dK = Fn18876(m, m7, l2, d, dJ, e, c+240, c+224)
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
	hn = Fn15757(m, mw, b6)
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
	mD = Fn18906(m, l0, A, bt, e)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mF = Fn18920(m, mD)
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
	mp = Fn18723(m, az)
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
	lK = Fn18723(m, bl)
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
	k2 = Fn18910(m, l0, l2, z, fE)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if 0 < fF {
		goto cj
	}
	m.StepsLeft = b - 1
	k3 = Fn18911(m, l0, l2, z, fE)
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
	k7 = Fn16736(m, l2, z, aN, fI, aN&(aN>>31), fK)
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
	kN = Fn18910(m, l0, l2, y, fo)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if 0 < fp {
		goto cx
	}
	m.StepsLeft = b - 1
	kO = Fn18911(m, l0, l2, y, fo)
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
	kS = Fn16736(m, l2, y, aJ, fs, aJ&(aJ>>31), fu)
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
	kZ = Fn18904(m, aK)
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
	kK = Fn18723(m, aj)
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
	kn = Fn18910(m, l0, l2, t, C+12)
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
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 43677768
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
	ku = Fn16736(m, l2, t, aE, e5, aE&(aE>>31), e7)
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
	kp = Fn18911(m, l0, l2, t, C+12)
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
	kl = Fn18910(m, l0, l2, t, eU)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 < eV {
		eZ = kl
		e0 = eV
		goto cN
	}
	m.StepsLeft = b - 1
	km = Fn18911(m, l0, l2, t, eU)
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
	e9 = 43766272
	m.StepsLeft = b - 1
	cC = Fn15534(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kv = Fn16736(m, l2, t, cC, e9, bM, cC)
	a = m.M
	b = m.StepsLeft
	if kv == bM {
		cF = cC
		goto H
	}
	fa = 43766280
	m.StepsLeft = b - 1
	cD = Fn15534(m, fa)
	a = m.M
	b = m.StepsLeft
	fb = 0
	m.StepsLeft = b - 1
	kw = Fn16736(m, l2, t, cD, fa, fb, cD)
	a = m.M
	b = m.StepsLeft
	if kw == fb {
		cF = cD
		goto H
	}
	fc = 43766288
	m.StepsLeft = b - 1
	cE = Fn15534(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = 0
	m.StepsLeft = b - 1
	kx = Fn16736(m, l2, t, cE, fc, fd, cE)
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
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 43766336
	D = c + 240
	kD = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kD)
	*(*int32)(unsafe.Add(a, uint32(D))) = 11519572
	cI = *(*int32)(unsafe.Add(a, uint32(c+160)))
	if cI == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	bN = Fn15534(m, cI)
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
	kF = Fn18920(m, D)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kH = Fn15607(m, D)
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
	fw = 43766272
	m.StepsLeft = b - 1
	cK = Fn15534(m, fw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kT = Fn16736(m, l2, y, cK, fw, bO, cK)
	a = m.M
	b = m.StepsLeft
	if kT == bO {
		cN = cK
		goto I
	}
	fx = 43766280
	m.StepsLeft = b - 1
	cL = Fn15534(m, fx)
	a = m.M
	b = m.StepsLeft
	fy = 0
	m.StepsLeft = b - 1
	kU = Fn16736(m, l2, y, cL, fx, fy, cL)
	a = m.M
	b = m.StepsLeft
	if kU == fy {
		cN = cL
		goto I
	}
	fz = 43766288
	m.StepsLeft = b - 1
	cM = Fn15534(m, fz)
	a = m.M
	b = m.StepsLeft
	fA = 0
	m.StepsLeft = b - 1
	kV = Fn16736(m, l2, y, cM, fz, fA, cM)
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
	fM = 43766272
	m.StepsLeft = b - 1
	cP = Fn15534(m, fM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k8 = Fn16736(m, l2, z, cP, fM, bP, cP)
	a = m.M
	b = m.StepsLeft
	if k8 == bP {
		cS = cP
		goto J
	}
	fN = 43766280
	m.StepsLeft = b - 1
	cQ = Fn15534(m, fN)
	a = m.M
	b = m.StepsLeft
	fO = 0
	m.StepsLeft = b - 1
	k9 = Fn16736(m, l2, z, cQ, fN, fO, cQ)
	a = m.M
	b = m.StepsLeft
	if k9 == fO {
		cS = cQ
		goto J
	}
	fP = 43766288
	m.StepsLeft = b - 1
	cR = Fn15534(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = 0
	m.StepsLeft = b - 1
	la = Fn16736(m, l2, z, cR, fP, fQ, cR)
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
	le = Fn18904(m, aO)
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
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 43677768
	cV = 0
	cW = h + 20
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	lj = m.G0
	o = lj - 32
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	lk = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = lk
	qG = *(*int64)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 43677768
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 43766336
	F = c + 240
	lD = 8
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(lD)
	*(*int32)(unsafe.Add(a, uint32(F))) = 11519572
	de = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if de == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	bW = Fn15534(m, de)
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
	lF = Fn18920(m, F)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lH = Fn15607(m, F)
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
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 43677768
	dh = 0
	di = i + 20
	bm = *(*int32)(unsafe.Add(a, uint32(di)+4))
	lQ = m.G0
	p = lQ - 32
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	lR = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = lR
	qH = *(*int64)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 43677768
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 43766336
	H = c + 240
	mi = 8
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(mi)
	*(*int32)(unsafe.Add(a, uint32(H))) = 11519572
	dA = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dA == 0 {
		goto en
	}
	m.StepsLeft = b - 1
	b4 = Fn15534(m, dA)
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
	mk = Fn18920(m, H)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mm = Fn15607(m, H)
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
	b8 = Fn18907(m, l0, hu)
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
	hy = Fn15757(m, mR, ca)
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
	hr = Fn15757(m, mA, bt)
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
	mC = *(*int32)(unsafe.Add(a, uint32(hs<<2)+uint32(_consts[46])))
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
	nb = Fn18920(m, e)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	mZ = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(mZ)
	goto bH
bI:
	m.StepsLeft = b - 1
	m4 = Fn18871(m, l0+320, c+224)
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
	hJ = Fn15757(m, nw, bx)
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
	nB = Fn18810(m, I, cd, e)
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
	*(*int32)(unsafe.Add(a, uint32(ab))) = 11519572
	if hQ == hR {
		goto eR
	}
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = hQ
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 32
eS:
	m.StepsLeft = b - 1
	nF = Fn18811(m, I, cd, ab)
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
	nL = Fn15607(m, ab)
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
	hL = Fn15757(m, ny, bx)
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
	hV = Fn15757(m, nV, bw)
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
	nX = *(*int32)(unsafe.Add(a, uint32(hW<<2)+uint32(_consts[46])))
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
	of = Fn18723(m, aG)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 43766336
	J = c + 240
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(J))) = 11519572
	dQ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dQ == 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	ci = Fn15534(m, dQ)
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
	oa = Fn18920(m, J)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn15607(m, J)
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
	pE = Fn18904(m, a6)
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
	pC = Fn18904(m, a2)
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
	pA = Fn18904(m, bD)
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
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 43677768
	dT = 0
	dU = j + 20
	by = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	oo = m.G0
	r = oo - 32
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	op = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = op
	qI = *(*int64)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 43677768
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
	oV = Fn16736(m, l2, u, a1, iU, a1&(a1>>31), iW)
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
	oQ = Fn18911(m, l0, l2, u, L+12)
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
	oM = Fn18910(m, l0, l2, u, iJ)
	a = m.M
	b = m.StepsLeft
	iK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 < iK {
		iO = oM
		iP = iK
		goto a6
	}
	m.StepsLeft = b - 1
	oN = Fn18911(m, l0, l2, u, iJ)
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
	iY = 43766272
	m.StepsLeft = b - 1
	ef = Fn15534(m, iY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oW = Fn16736(m, l2, u, ef, iY, cr, ef)
	a = m.M
	b = m.StepsLeft
	if oW == cr {
		ei = ef
		goto N
	}
	iZ = 43766280
	m.StepsLeft = b - 1
	eg = Fn15534(m, iZ)
	a = m.M
	b = m.StepsLeft
	i0 = 0
	m.StepsLeft = b - 1
	oX = Fn16736(m, l2, u, eg, iZ, i0, eg)
	a = m.M
	b = m.StepsLeft
	if oX == i0 {
		ei = eg
		goto N
	}
	i1 = 43766288
	m.StepsLeft = b - 1
	eh = Fn15534(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = 0
	m.StepsLeft = b - 1
	oY = Fn16736(m, l2, u, eh, i1, i2, eh)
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
	pe = Fn16736(m, l2, v, a5, jh, a5&(a5>>31), jj)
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
	o9 = Fn18911(m, l0, l2, v, N+12)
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
	o5 = Fn18910(m, l0, l2, v, i6)
	a = m.M
	b = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < i7 {
		jb = o5
		jc = i7
		goto a9
	}
	m.StepsLeft = b - 1
	o6 = Fn18911(m, l0, l2, v, i6)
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
	jl = 43766272
	m.StepsLeft = b - 1
	em = Fn15534(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pf = Fn16736(m, l2, v, em, jl, ct, em)
	a = m.M
	b = m.StepsLeft
	if pf == ct {
		ep = em
		goto O
	}
	jm = 43766280
	m.StepsLeft = b - 1
	en = Fn15534(m, jm)
	a = m.M
	b = m.StepsLeft
	jn = 0
	m.StepsLeft = b - 1
	pg = Fn16736(m, l2, v, en, jm, jn, en)
	a = m.M
	b = m.StepsLeft
	if pg == jn {
		ep = en
		goto O
	}
	jo = 43766288
	m.StepsLeft = b - 1
	eo = Fn15534(m, jo)
	a = m.M
	b = m.StepsLeft
	jp = 0
	m.StepsLeft = b - 1
	ph = Fn16736(m, l2, v, eo, jo, jp, eo)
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
	jB = Fn15757(m, pt, bF)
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
	j8 = Fn18876(m, j7, l2, d, 7, e, c+28, eJ)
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
	qk = Fn15589(m, f, e, 0)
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
	qn = Fn18908(m, l2, c+228, e)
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
	qq = Fn15589(m, f, qn, kc)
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
	qs = Fn18909(m, l2, c+228, e)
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
	qv = Fn15589(m, f, qs, ke)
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
	pV = Fn18906(m, l0, x, eC, f)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	j2 = Fn15757(m, pX, eC)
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
	jT = Fn15757(m, pQ, bI)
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
	jV = Fn15757(m, pS, bI)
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
	j6 = 46125020
	p6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if p6 != 0 {
		goto S
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if p7 != 0 {
		goto S
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if p8 == 0 {
		goto gu
	}
gv:
	qa = *(*int32)(unsafe.Add(a, _consts[40]))
	if qa != 0 {
		goto S
	}
	qb = 46120644
	qc = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = j6
	*(*int32)(unsafe.Add(a, _consts[43])) = qc
	*(*int32)(unsafe.Add(a, _consts[40])) = j6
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	p9 = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(p9)
	goto gv
gw:
	m.StepsLeft = b - 1
	qe = Fn18871(m, l0+320, eJ)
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
	qA = Fn18904(m, bK)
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
	qy = Fn18920(m, f)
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
func Fn20281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d6 = Fn4704(m, l1, l2, c+4, c+8, F, F, F)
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
	ej = Fn5063(m, l0, R, 1)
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
	en = Fn5063(m, l0, W, 0)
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
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>3)&28)+uint32(_consts[47])))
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
	eu = Fn5063(m, l0, ac, 0)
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
	hr = Fn5063(m, l0, bt, 0)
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
	d0 = Fn5063(m, l0, E, 0)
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
	Fn20282(m, l0, dX, l3)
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
	ed = Fn5063(m, l0, O, 0)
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
	ey = *(*int32)(unsafe.Add(a, _consts[48]))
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
	j = Fn1287(m, 0, i, s-d, c+16, c+8)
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
	eW = Fn5063(m, l0, am, 0)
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
	fB = Fn5063(m, l0, aG, 0)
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
	e6 = Fn5063(m, l0, as, 0)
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct&au)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>12))+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs)>>14)&au)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>8)&au)+uint32(_consts[49]))))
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
	ff = Fn5063(m, l0, ax, 0)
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
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(k&az)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&az)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&az)+uint32(_consts[49]))))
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
	eB = Fn5063(m, l0, af, 0)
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
	eP = Fn5063(m, l0, aj, 0)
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
	eS = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(ch)+20)) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[51]))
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
	eI = Fn5063(m, l0, ah, 0)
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
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+18)) = uint8(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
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
	e1 = Fn5063(m, l0, ap, 0)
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
	hj = Fn5063(m, l0, bn, 0)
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
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+21)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[49]))))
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
	hd = Fn5063(m, l0, bj, 0)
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
	gZ = Fn5063(m, l0, be, 0)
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
	gL = Fn5063(m, l0, a9, 0)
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
	gx = Fn5063(m, l0, a4, 0)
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
	gi = Fn5063(m, l0, a0, 0)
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
	gc = Fn5063(m, l0, aX, 0)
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
	f6 = Fn5063(m, l0, aU, 0)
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
	f0 = Fn5063(m, l0, aR, 0)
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
	fU = Fn5063(m, l0, aO, 0)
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
	fO = Fn5063(m, l0, aL, 0)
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
	fv = Fn5063(m, l0, aE, 0)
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
	fo = Fn5063(m, l0, aC, 0)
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
	fr = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(cJ)+20)) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, _consts[55]))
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
	fI = Fn5063(m, l0, aI, 0)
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
	gp = Fn5063(m, l0, a2, 0)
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
	gs = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(du)+20)) = uint16(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[57]))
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
	gD = Fn5063(m, l0, a7, 0)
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
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, _consts[59]))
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
	gR = Fn5063(m, l0, bc, 0)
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
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+20)) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, _consts[61]))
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
	g5 = Fn5063(m, l0, bh, 0)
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
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(dP)+20)) = uint16(g8)
	g9 = *(*int32)(unsafe.Add(a, _consts[63]))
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
func Fn22061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c3, c, bp, i, n, c4, c5, bq, U, br, bs, bt, j, d, av, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, aw, dg, ax, bu, bv, V, ay int32
	var dh, di, bw, dj, dk, bx, dl, by, dm, dn, bz, do, dp, dq, dr, ds int32
	var bA, dt, bB, az, du, bC, bD, dv, dw, dx, O, W, dy, X, aA, dz int32
	var E, dA, dB, P, dC, dD, bE, bF, bG, dE, bH, dF, dG, dH, aB, dI int32
	var dJ, dK, bI, dL, dM, bJ, dN, dO, dP, dQ, bK, bL, aC, bM, aD, bN int32
	var bO, dR, dS, dT, dU, bP, dV, bQ, aE, bR, dW, bS, Y, bT, dX, dY int32
	var dZ, d0, d1, d2, bU, d3, d4, d5, d6, aF, d7, bV, Z, d8, d9, aa int32
	var bW, aG, ea, eb, ec, bX, ed, ee, ef, eg, eh, bY, ei, bZ, ab, ej int32
	var ek, el, em, en, eo, ep, b0, aH, b1, eq, er, es, b2, aI, et, eu int32
	var ev, ew, ex, ey, b3, b4, ez, eA, eB, aJ, eC, eD, u, ac, aK, aL int32
	var eE, b5, eF, eG, aM, b6, b7, eH, b8, b9, ca, aN, cb, ad, aO, cc int32
	var eI, eJ, eK, B, cd, eL, eM, ce, ae, eN, Q, F, G, cf, eO, cg int32
	var C, ch, eP, af, eQ, ci, eR, eS, cj, eT, eU, ck, eV, eW, aP, cl int32
	var ag, cm, eX, eY, cn, ah, aQ, aR, co, aS, cp, aT, aU, cq, cr, cs int32
	var aV, aW, ct, cu, cv, D, x, k, e, aX, v, aY, w, aZ, y, z int32
	var R, ai, aj, eZ, cw, f, cx, e0, e1, cy, cz, H, a0, e2, e3, cA int32
	var I, e4, cB, cC, cD, a1, e5, e6, a2, cE, S, e7, e8, ak, a3, cF int32
	var cG, e9, cH, a4, al, cI, cJ, cK, a5, a6, a7, cL, fa, fb, cM, am int32
	var fc, an, fd, fe, ff, fg, fh, cN, a8, ao, fi, fj, ap, a9, fk, fl int32
	var fm, fn, fo, fp, ba, s, fq, fr, fs, ft, fu, aq, J, bb, fv, fw int32
	var fx, fy, cO, cP, fz, fA, fB, bc, fC, fD, fE, fF, fG, fH, fI, bd int32
	var cQ, fJ, fK, fL, cR, fM, t, fN, ar, fO, be, l, fP, fQ, fR, cS int32
	var bf, cT, fS, fT, fU, fV, bg, K, as, A, bh, bi, T, bj, L, cU int32
	var cV, cW, bk, cX, at, cY, bl, bm, fW, cZ, fX, c0, fY, p, o, q int32
	var r, c1, g, h int32
	var bn, c2, bo, au, N int64
	_, _, _, _ = do, dG, ez, fA
	c3 = m.G0
	c = c3 - 96
	m.G0 = c
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bp&4 != 0 {
		g = c
		h = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp&64 == 0 {
		goto A
	}
	U = c + 20
	br = c + 80
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 2
	d = l1
	av = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c6 | 4
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 0
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(U))) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	c8 = Fn21938(m, c+16, c7)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		g = c
		h = j
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if da&1 != 0 {
		goto C
	}
D:
	if n != 0 {
		goto E
	}
F:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 0 < dg {
		goto G
	}
	bC = aw
H:
	if n == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if bD == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bD - 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16385
	dv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	dw = Fn21937(m, c+16, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		g = c
		h = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O|W&16 != 0 {
		goto I
	}
	X = W & -16402
J:
	aA = X | 128
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dz
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E != 0 {
		goto K
	}
	bJ = aA
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bJ | 1048576
	dN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	dO = Fn21938(m, c+16, dN)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		g = c
		h = j
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dQ & -1048577
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 0 < bL {
		goto M
	}
N:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(dW) < 2 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bS == 0 {
		goto p
	}
	Y = bS
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = c + 16
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	dY = Fn21937(m, bT, dX)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		g = c
		h = j
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	d1 = Fn21937(m, bT, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		g = c
		h = j
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	if bU != 0 {
		Y = bU
		goto O
	}
p:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d3 | 16385
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if d4&1 == 0 {
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d7
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+40)) = bV
	Z = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if Z == bV {
		goto f
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if 1 < uint32(d8) {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d9 <= 0 {
		goto f
	}
	aa = Z + 20
	bW = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aa - 12
	ea = *(*int32)(unsafe.Add(a, uint32(aG)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+5)))
	if eb&2 != 0 {
		goto q
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	m.StepsLeft = b - 1
	bX = Fn22025(m, i, aF, ec-1)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if bX == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.StepsLeft = b - 1
	eg = Fn22140(m, i, ee, ef)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
q:
	bY = bW + 1
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY < ei {
		aa = aa + 16
		bW = bY
		goto P
	}
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ab = 0
	if base.B2i32(bZ == ab)|base.B2i32(av == ab)&base.B2i32(bs != ab) == ab {
		goto Q
	}
R:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+83)))
	if el != 0 {
		g = c
		h = j
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = em & -16385
	if O == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	en = Fn22141(m, c+16, d, O, 8847142)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		g = c
		h = j
		goto b
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+83)))
	if ep != 0 {
		g = c
		h = j
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b0 <= 0 {
		goto r
	}
	aH = O + 8
	b1 = b0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+4)))
	if er&16 != 0 {
		goto T
	}
	b2 = b1 - 1
	if b2 != 0 {
		aH = aH + 16
		b1 = b2
		goto S
	}
r:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aI == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eu == ew {
		goto s
	}
	m.StepsLeft = b - 1
	Fn22029(m, i, aI)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	g = c
	h = j
b:
	m.G0 = g + 96
	m.StepsLeft = b
	return h
A:
	m.StepsLeft = b - 1
	Fn21970(m, i, l1, n)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if c5 != 0 {
		goto U
	}
	bq = 1
V:
	g = c
	h = bq
	goto b
a:
	m.StepsLeft = b
	return 0
U:
	bq = 2
	goto V
W:
	if bs != 0 {
		goto X
	}
	c1 = c
Y:
	g = c1
	h = 1
	goto b
C:
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(dd)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto D
E:
	df = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = df + 1
	goto F
G:
	ax = 52
	bu = aw
	bv = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = ax + bu
	ay = V - 31
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dh&4 == 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	bw = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	if dj&4 != 0 {
		goto j
	}
	if n != 0 {
		goto aa
	}
	bx = 0
ab:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+280))
	by = *(*int32)(unsafe.Add(a, uint32(V-44)))
	if by != 0 {
		goto ac
	}
	bz = bw
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 14182
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 14183
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	m.StepsLeft = b - 1
	do = Fn21798(m, c+68, bz)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = dl
	dq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if dq != 0 {
		g = c
		h = j
		goto b
	}
	if n == 0 {
		goto j
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bx < ds {
		goto ae
	}
	bA = 0
af:
	dt = dr&65519 | bA
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(dt)
j:
	bB = bv + 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if bB < du {
		ax = ax + 48
		bu = az
		bv = bB
		goto Z
	}
	bC = az
	goto H
aa:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bx = dk
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = by
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bz = dn
	goto ad
ae:
	bA = 16
	goto af
I:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dy | W&134221824 | 8
	X = W & -16385
	goto J
K:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dA&8 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(P)+248))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bE = dC + dD
	*(*int32)(unsafe.Add(a, uint32(P)+248)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 14183
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA & -134270993
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bF
	if X&524288 != 0 {
		goto ah
	}
	bG = 14182
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bG
	dE = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = *(*int32)(unsafe.Add(a, uint32(dE)+140))
	if bH < bE {
		goto aj
	}
	m.StepsLeft = b - 1
	dG = Fn21515(m, c+68, E)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dI = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = dI - dJ
	dK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dK | bI&32784
	dL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 0 < dL {
		g = c
		h = j
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if 0 < dM {
		g = c
		h = j
		goto b
	}
	bJ = bI | X&134254608
	goto L
ag:
	m.StepsLeft = b - 1
	Fn21414(m, i, 8397175, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g = c
	h = j
	goto b
ah:
	bG = bF
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	m.StepsLeft = b - 1
	Fn21414(m, P, 8976897, c)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	g = c
	h = j
	goto b
M:
	aC = 40
	bM = 0
	aD = bK
	bN = bL
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = aC + aD
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bO-19))))
	if dR&8 != 0 {
		goto al
	}
	bQ = aD
	aE = bN
am:
	bR = bM + 1
	if bR < aE {
		aC = aC + 48
		bM = bR
		aD = bQ
		bN = aE
		goto ak
	}
	goto N
al:
	dS = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.StepsLeft = b - 1
	dT = Fn21937(m, c+16, dS)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		g = c
		h = j
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = bP
	aE = dV
	goto am
Q:
	m.StepsLeft = b - 1
	ej = Fn22141(m, c+16, d, bZ, 8845355)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		g = c
		h = j
		goto b
	}
	goto R
T:
	m.StepsLeft = b - 1
	Fn21414(m, i, 8672737, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	g = c
	h = j
	goto b
s:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if ey&64 != 0 {
		goto an
	}
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ce != 0 {
		d = ce
		av = av + 1
		goto B
	}
	goto W
an:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 14201
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 14202
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 52
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b4 != 0 {
		goto ap
	}
	aJ = b3
aq:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eC & -1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 0 < eD {
		goto ar
	}
as:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if eM != 0 {
		g = c
		h = j
		goto b
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	ez = Fn21515(m, c+68, b4)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = eB
	goto aq
ar:
	u = aJ
	ac = 0
	aK = 68
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = u + ac*48
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+21)))
	if eE&8 == 0 {
		B = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	b5 = aL + 8
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+12)))
	if eF&80 == 0 {
		goto au
	}
	b9 = aL + 24
av:
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ca
	if ca < 0 {
		B = u
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	if aN == 0 {
		B = u
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cb <= 0 {
		B = u
		goto e
	}
	ad = cb
	aO = aN + 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cc != 0 {
		goto ax
	}
	if ad < 2 {
		goto k
	}
ay:
	ad = ad - 1
	aO = aO + 16
	goto aw
e:
	cd = ac + 1
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if cd < eL {
		u = B
		ac = cd
		aK = aK + 48
		goto at
	}
	goto as
au:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = u + aK
	b6 = ac
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = b6 + 1
	if eG <= b7 {
		B = u
		goto e
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	b8 = aM + 48
	if eH&32 == 0 {
		aM = b8
		b6 = b7
		goto az
	}
	b9 = b8 - 92
	goto av
aA:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = eK
	goto e
k:
	goto aA
ax:
	m.StepsLeft = b - 1
	eI = Fn21515(m, c+68, cc)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		goto k
	}
	if 1 < ad {
		goto ay
	}
	goto k
X:
	ae = 0
	eN = m.G0
	Q = eN - 112
	m.G0 = Q
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if F == ae {
		p = ae
		o = c
		q = Q
		r = j
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+136))
	if G <= eO {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn21414(m, i, 8672703, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	p = 1
	o = c
	q = Q
	r = j
c:
	m.G0 = q + 112
	if p != 0 {
		g = o
		h = r
		goto b
	}
	c1 = o
	goto Y
aB:
	if G <= 0 {
		goto t
	}
	cg = G & 3
	if 4 <= uint32(G) {
		goto aC
	}
	cl = ae
aD:
	ag = cl<<4 + F + 17
	cm = cg
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	eY = eX & 65531
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(eY)
	cn = cm - 1
	if cn != 0 {
		ag = ag + 16
		cm = cn
		goto aE
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	ah = l1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	if aQ != 0 {
		goto aG
	}
	aR = ah
	co = G
	aS = c
	cp = i
	aT = Q
	aU = F + 8
	cq = Q + 60
	cr = F
	cs = cf
	aV = j
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co <= 0 {
		goto aI
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	ct = 8
	cu = 0
	cv = cu
	D = aR
	x = aS
	k = cp
	e = aT
	aX = aU
	v = aU
	aY = cu
	w = cq
	aZ = cr
	y = cs
	z = aV
	R = aW
	ai = aW - ct
	aj = aW + ct
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if eZ&4 != 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if cw == 0 {
		goto l
	}
	f = cw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cx&532480 == 0 {
		goto u
	}
	if cx&524288 != 0 {
		goto aL
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e1 != 114 {
		goto u
	}
	cy = f + 12
aM:
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz != 0 {
		f = cz
		goto aK
	}
l:
	bg = D
	K = x
	as = k
	A = e
	bh = aX
	bi = w
	T = aZ
	bj = y
	L = z
	cU = R
	cV = ai
	cW = aj
	bk = cv
aN:
	cX = aY + 1
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if cX < at {
		cv = bk
		D = bg
		x = K
		k = as
		e = A
		aX = bh
		v = v + 16
		aY = cX
		w = bi
		aZ = T
		y = bj
		z = L
		R = cU
		ai = cV
		aj = cW
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	if cY == 0 {
		goto aO
	}
	if bk != 0 {
		aR = cY
		co = at
		aS = K
		cp = as
		aT = A
		aU = bh
		cq = bi
		cr = T
		cs = bj
		aV = L
		goto aH
	}
aO:
	if at <= 0 {
		goto aP
	}
	bl = T + 17
	bm = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fW&4 == 0 {
		goto aR
	}
	c0 = bm + 1
	if at != c0 {
		bl = bl + 16
		bm = c0
		goto aQ
	}
	p = 0
	o = K
	q = A
	r = L
	goto c
aC:
	C = F + 65
	ch = ae
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	af = 65531
	eQ = eP & af
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(eQ)
	ci = C - 48
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	eS = eR & af
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(eS)
	cj = C - 32
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	eU = eT & af
	*(*uint16)(unsafe.Add(a, uint32(cj))) = uint16(eU)
	ck = C - 16
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	eW = eV & af
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(eW)
	aP = ch + 4
	if G&2147483644 != aP {
		C = C - -64
		ch = aP
		goto aS
	}
	if cg == 0 {
		goto t
	}
	cl = aP
	goto aD
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+48)) = ah
	ah = aQ
	goto aF
aT:
	if a3&1073741824 != 0 {
		p = S
		o = x
		q = e
		r = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e8)+68)) = cF
	p = S
	o = x
	q = e
	r = z
	goto c
aI:
	p = 0
	o = aS
	q = aT
	r = aV
	goto c
aU:
	H = f
	a0 = 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if e2&8 != 0 {
		a1 = H
		goto v
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch e3 - 173 {
	case 0:
		goto aW
	case 1:
		cC = H
		goto w
	default:
	}
g:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e9 != 60 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)))
	if cH <= 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = aj + al<<4
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+9)))
	if cJ&3 != 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if cK == 0 {
		goto aY
	}
	if a4 == 0 {
		goto h
	}
	a5 = cK
	a6 = a4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7 == cL {
		goto a0
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[64]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[64]))))
	if fa != fb {
		goto h
	}
a1:
	cM = 1
	a5 = a5 + cM
	a6 = a6 + cM
	goto aZ
u:
	goto aU
aL:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cy = e0 + 8
	goto aM
n:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+9)))
	fV = fU | 4
	*(*uint16)(unsafe.Add(a, uint32(v)+9)) = uint16(fV)
	goto l
x:
	m.StepsLeft = b - 1
	l = Fn21377(m, y, 52)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if l == 0 {
		goto a2
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(l))) = N
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = be
	fQ = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+34)) = uint16(fQ)
	fR = 156
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == cS {
		goto a3
	}
	bf = cS
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if fS == 114 {
		bf = cT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = l
a5:
	m.StepsLeft = b - 1
	Fn21358(m, y, f)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(be)
	goto n
i:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+242)))
	if 1 < uint32(fO) {
		goto n
	}
	be = ar
	goto x
a6:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	if e5 != 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = e6 * a0
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(0 < a2)&base.B2i32(a2 <= cE) != 0 {
		ar = a2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8845355
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aY + S
	m.StepsLeft = b - 1
	Fn21414(m, k, 8789589, e+32)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = f
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a3&81920 != 0 {
		p = S
		o = x
		q = e
		r = z
		goto c
	}
	if a3&3 == 0 {
		goto a8
	}
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cG != 0 {
		ak = cG
		goto a7
	}
	p = S
	o = x
	q = e
	r = z
	goto c
v:
	goto a6
w:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if cD != 0 {
		H = cD
		a0 = 0 - a0
		goto aV
	}
	goto g
aW:
	cA = H
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if I == 0 {
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if e4&8 != 0 {
		a1 = I
		goto v
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cB == 173 {
		cA = I
		goto ba
	}
	if cB != 174 {
		goto g
	}
	cC = I
	goto w
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if 0 < cF {
		goto aT
	}
	goto a9
m:
	a8 = 0
	m.StepsLeft = b - 1
	ao = Fn21947(m, y, f, a8, a8)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+83)))
	if fj != 0 {
		t = a8
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bo
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(w))) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+87)) = uint8(fl)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 524417
	fm = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fm
	m.StepsLeft = b - 1
	fn = Fn21938(m, e+48, ao)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(a9)+87)) = uint8(fk)
	if fn != 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fp <= 0 {
		goto y
	}
	ba = ap + 8
	s = 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	fr = Fn22108(m, 0, fq, ao, -1)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if uint32(fr) < 2 {
		goto bc
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s < ft {
		ba = ba + 16
		s = s + 1
		goto bb
	}
y:
	t = 0
d:
	if ao != 0 {
		goto bd
	}
be:
	if t <= 0 {
		bg = D
		K = x
		as = k
		A = e
		bh = aX
		bi = w
		T = aZ
		bj = y
		L = z
		cU = R
		cV = ai
		cW = aj
		bk = 1
		goto aN
	}
	ar = t
	goto i
h:
	cN = al + 1
	if cN != cH {
		al = cN
		goto aX
	}
	goto m
z:
	am = al + 1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+242)))
	if uint32(fc) < 2 {
		be = am
		goto x
	}
	if cJ&256 == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(ai+am<<4)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fd != 168 {
		ar = am
		goto i
	}
	fe = 168
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(an)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ff
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(an)+32)))
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(an)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = fh
	ar = am
	goto i
aY:
	if a4 == 0 {
		goto z
	}
	goto h
a0:
	if a7 != 0 {
		goto a1
	}
	goto z
bc:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+242)))
	if uint32(fu) < 2 {
		t = s
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	au = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(w))) = au
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+87)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aq
	fw = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fw
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = e + 48
	fx = *(*int32)(unsafe.Add(a, uint32(k)+248))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cO = fx + fy
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 524417
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 14183
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = k
	cP = *(*int32)(unsafe.Add(a, uint32(J)+140))
	if cP < cO {
		goto bf
	}
	m.StepsLeft = b - 1
	fA = Fn21515(m, e+84, f)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fC = *(*int32)(unsafe.Add(a, uint32(bc)+248))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bc)+248)) = fC - fD
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fE | fF&32784
	fG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if 0 < fG {
		goto bg
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	*(*uint8)(unsafe.Add(a, uint32(J)+87)) = uint8(bb)
	if 0 < fH {
		t = s
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fI <= 0 {
		t = s
		goto d
	}
	bd = aq + 8
	cQ = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	fK = Fn22108(m, 0, fJ, f, -1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if uint32(fK) < 2 {
		t = s
		goto d
	}
	cR = cQ + 1
	fM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cR < fM {
		bd = bd + 16
		cQ = cR
		goto bh
	}
	t = s
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cP
	m.StepsLeft = b - 1
	Fn21414(m, k, 8976897, e+16)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(J)+87)) = uint8(bb)
	t = s
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(J)+87)) = uint8(bb)
	t = s
	goto d
bd:
	m.StepsLeft = b - 1
	Fn21358(m, y, ao)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto be
a2:
	p = 1
	o = x
	q = e
	r = z
	goto c
a3:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	goto a5
aP:
	p = 0
	o = K
	q = A
	r = L
	goto c
aR:
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm + cZ
	m.StepsLeft = b - 1
	Fn21414(m, as, 8454651, A)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	p = cZ
	o = K
	q = A
	r = L
	goto c
}
func Fn22227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bO = Fn22076(m, l0, l1, l2, G+-32, G+-36)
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
	d = Fn21377(m, c, 82)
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
	y = Fn21377(m, dL, 52)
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
	v = Fn21377(m, dU, 56)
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
	d5 = Fn21889(m, d4, aP)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	d7 = Fn21880(m, l0, d5, v, aL, ac, ac, ac, ac, ac)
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
	i = Fn21377(m, c, 84)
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
	w = Fn21377(m, ec, 56)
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
	am = Fn21377(m, c, base.I64_extend_i32_u(ab+1))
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
	el = Fn21966(m, c, ai, 1)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = el
	m.StepsLeft = b - 1
	en = Fn21965(m, c, al, 1)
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
	j = Fn21377(m, ep, 52)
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
	Fn21358(m, ey, E)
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
	e = Fn21377(m, c, 56)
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
	n = Fn21377(m, c, ap)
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
	ax = Fn21867(m, l0, 142, e, n)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn21377(m, c, base.I64_extend_i32_u(A+53))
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
	cf = Fn22235(m, l0, ax, o, l1, a6, cd, a4, base.B2i32(1 < ce))
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn21904(m, l0, aY, cf)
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
	bi = Fn21377(m, c, 52)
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
	dd = Fn21958(m, dc, z, D)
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
	bT = Fn23713(m, H)
	a = m.M
	b = m.StepsLeft
	l = bT & 1073741823
	goto an
ao:
	m.StepsLeft = b - 1
	bW = Fn23713(m, Z)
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
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(e)+52)) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	f = Fn21377(m, c, 56)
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
	p = Fn21377(m, c, ap)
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
	cr = Fn21867(m, l0, 142, f, p)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn21377(m, c, 56)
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
	q = Fn21377(m, c, ap)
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
	cC = Fn21867(m, l0, 142, g, q)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cE = Fn21867(m, l0, 45, cr, cC)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn21904(m, l0, au, cE)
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
	cl = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	cw = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(g)+52)) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 14157
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = l0
	if C == bf {
		goto p
	}
	m.StepsLeft = b - 1
	c0 = Fn21515(m, G+-28, C)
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
	c2 = Fn21947(m, c, C, bg, bg)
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
	h = Fn21377(m, c, 56)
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
	r = Fn21377(m, c, ap)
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
	cR = Fn21867(m, l0, 142, h, r)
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
	cL = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(h)+52)) = uint16(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	bh = Fn21377(m, c, 52)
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
	ag = Fn21377(m, dg, base.I64_extend_i32_u(A+1))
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
	c9 = Fn21889(m, c8, D)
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
	dr = *(*int32)(unsafe.Add(a, _consts[69]))
	if dr != 0 {
		goto a3
	}
a4:
	dz = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn21357(m, c, x)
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
	ds = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = 46129364
	dw = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = dw - dt
	dx = 46129400
	dy = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = dy - 1
	goto a4
x:
	m.StepsLeft = b - 1
	dC = Fn23713(m, F)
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
	Fn21358(m, dS, d)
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
	eI = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = eI
	eJ = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(d)+73)) = eL
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(bl)
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn21377(m, dG, 52)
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
	Fn21414(m, l0, 8976897, G+-48)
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
	dW = Fn23713(m, F)
	a = m.M
	b = m.StepsLeft
	aQ = dW + 1
	bM = base.I64_extend_i32_u(aQ)
	if c != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	dZ = Fn21363(m, bM)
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
	dX = Fn21377(m, c, bM)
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
	ej = Fn21947(m, c, ad, 1, 0)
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
	ew = Fn21947(m, c, j, 1, 0)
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
	Fn21414(m, l0, 8976897, t)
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
	Fn21358(m, c, ad)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn21358(m, c, an)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn21535(m, c, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn21759(m, c, al, 1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn21728(m, c, i)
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
func Fn22667(m *base.Module, l0 int32) {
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
	Fn4555(m, d, V, 14643, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	X = Fn4594(m, d, 8485333, 4, c)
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
	Y = Fn4594(m, d, 8796284, 1, c)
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
	Z = Fn4594(m, d, 8794597, 2, c)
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
	aa = Fn4594(m, d, 8556822, 3, c)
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
	ab = Fn4594(m, d, 8966708, 3, c)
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
	ac = Fn4594(m, d, 8733171, 3, c)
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
	ad = Fn4594(m, d, 8637697, 1, c)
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
	ae = Fn4594(m, d, 8638401, 3, c)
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
	af = Fn4594(m, d, 8638430, 3, c)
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
	ag = Fn4594(m, d, 8419472, 3, c)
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
	ah = Fn4594(m, d, 8733200, 3, c)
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
	ai = Fn4594(m, d, 8558979, 3, c)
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
	aj = Fn4594(m, d, 8791772, 3, c)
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
	ak = Fn4594(m, d, 8626393, 3, c)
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
	al = Fn4594(m, d, 8557495, 3, c)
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
	am = Fn4594(m, d, 8476900, 3, c)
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
	an = Fn4594(m, d, 8654122, 3, c)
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
	ao = Fn4594(m, d, 8605598, 3, c)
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
	ap = Fn4594(m, d, 8614377, 4, c)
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
	aq = Fn4594(m, d, 8492905, 5, c)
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
	ar = Fn4594(m, d, 8567060, 3, c)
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
	as = Fn4594(m, d, 8688517, 3, c)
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
	at = Fn4594(m, d, 8638119, 3, c)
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
	au = Fn4594(m, d, 8651205, 4, c)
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
	av = Fn4594(m, d, 8494012, 2, c)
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
	aw = Fn4594(m, d, 8628755, 4, c)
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
	ax = Fn4594(m, d, 8743604, 3, c)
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
	ay = Fn4594(m, d, 8734603, 3, c)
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
	az = Fn4594(m, d, 8416541, 3, c)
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
	aA = Fn4594(m, d, 8936340, 3, c)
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
	aB = Fn4594(m, d, 8638115, 3, c)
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
	aC = Fn4594(m, d, 8651188, 4, c)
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
	aD = Fn4594(m, d, 8654676, 3, c)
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
	aE = Fn4594(m, d, 8638473, 3, c)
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
	aF = Fn4594(m, d, 8652264, 3, c)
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
	aG = Fn4594(m, d, 8654040, 3, c)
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
	aH = Fn4594(m, d, 8654359, 4, c)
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
	aI = Fn4594(m, d, 8417295, 3, c)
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
	aJ = Fn4594(m, d, 8610160, 3, c)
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
	aK = Fn4594(m, d, 8614254, 3, c)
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
	fj = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fj
	fr = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[81])) = fr
	fs = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[83])) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[85])) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[87])) = fu
	fv = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[89])) = fv
	fw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[91])) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, _consts[93])) = fx
	fk = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[95])) = fk
	fl = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[97])) = fl
	fm = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fm
	fn = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[101])) = fn
	fo = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = fo
	fp = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[105])) = fp
	fq = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[107])) = fq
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
	aR = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8614357
	goto c
aD:
	m.StepsLeft = b - 1
	aP = Fn4980(m, 12)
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
	aY = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8593140
	goto e
aF:
	m.StepsLeft = b - 1
	aW = Fn4980(m, 12)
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
	a5 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 8593140
	goto g
aH:
	m.StepsLeft = b - 1
	a3 = Fn4980(m, 12)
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
	bc = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8593140
	goto i
aJ:
	m.StepsLeft = b - 1
	ba = Fn4980(m, 12)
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
	bj = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8593140
	goto k
aL:
	m.StepsLeft = b - 1
	bh = Fn4980(m, 12)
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
	bq = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8593140
	goto m
aN:
	m.StepsLeft = b - 1
	bo = Fn4980(m, 12)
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
	bx = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 8593140
	goto o
aP:
	m.StepsLeft = b - 1
	bv = Fn4980(m, 12)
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
	bE = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 8593140
	goto q
aR:
	m.StepsLeft = b - 1
	bC = Fn4980(m, 12)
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
	bL = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = 8593140
	goto s
aT:
	m.StepsLeft = b - 1
	bJ = Fn4980(m, 12)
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
	bS = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(o))) = 8593140
	goto u
aV:
	m.StepsLeft = b - 1
	bQ = Fn4980(m, 12)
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
	bZ = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(p))) = 8593140
	goto w
aX:
	m.StepsLeft = b - 1
	bX = Fn4980(m, 12)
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
	b6 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 9059171
	goto y
aZ:
	m.StepsLeft = b - 1
	b4 = Fn4980(m, 12)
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
	cd = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 9059171
	goto A
a1:
	m.StepsLeft = b - 1
	cb = Fn4980(m, 12)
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
	ck = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 8626387
	goto C
a3:
	m.StepsLeft = b - 1
	ci = Fn4980(m, 12)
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
	cr = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 8557484
	goto E
a5:
	m.StepsLeft = b - 1
	cp = Fn4980(m, 12)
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
	cy = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(u))) = 8476895
	goto G
a7:
	m.StepsLeft = b - 1
	cw = Fn4980(m, 12)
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
	cF = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(v))) = 8654111
	goto I
a9:
	m.StepsLeft = b - 1
	cD = Fn4980(m, 12)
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
	cM = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 8614357
	goto K
bb:
	m.StepsLeft = b - 1
	cK = Fn4980(m, 12)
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
	cT = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(x))) = 8614357
	goto M
bd:
	m.StepsLeft = b - 1
	cR = Fn4980(m, 12)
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
	c0 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(y))) = 8614357
	goto O
bf:
	m.StepsLeft = b - 1
	cY = Fn4980(m, 12)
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
	c7 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(z))) = 8567052
	goto Q
bh:
	m.StepsLeft = b - 1
	c5 = Fn4980(m, 12)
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
	de = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(A))) = 8651193
	goto S
bj:
	m.StepsLeft = b - 1
	dc = Fn4980(m, 12)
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
	dl = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(B))) = 8651193
	goto U
bl:
	m.StepsLeft = b - 1
	dj = Fn4980(m, 12)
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
	ds = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(C))) = 8651193
	goto W
bn:
	m.StepsLeft = b - 1
	dq = Fn4980(m, 12)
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
	dz = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(D))) = 8433931
	goto Y
bp:
	m.StepsLeft = b - 1
	dx = Fn4980(m, 12)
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
	dG = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(E))) = 8628749
	goto aa
br:
	m.StepsLeft = b - 1
	dE = Fn4980(m, 12)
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
	dN = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 8628749
	goto ac
bt:
	m.StepsLeft = b - 1
	dL = Fn4980(m, 12)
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
	dU = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = 8734572
	goto ae
bv:
	m.StepsLeft = b - 1
	dS = Fn4980(m, 12)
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
	d1 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(H))) = 8690972
	goto ag
bx:
	m.StepsLeft = b - 1
	dZ = Fn4980(m, 12)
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
	d8 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(I))) = 8936334
	goto ai
bz:
	m.StepsLeft = b - 1
	d6 = Fn4980(m, 12)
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
	ef = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(J))) = 8651182
	goto ak
bB:
	m.StepsLeft = b - 1
	ed = Fn4980(m, 12)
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
	em = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(K))) = 8651182
	goto am
bD:
	m.StepsLeft = b - 1
	ek = Fn4980(m, 12)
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
	et = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(L))) = 8654664
	goto ao
bF:
	m.StepsLeft = b - 1
	er = Fn4980(m, 12)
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
	eA = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(N))) = 8638462
	goto aq
bH:
	m.StepsLeft = b - 1
	ey = Fn4980(m, 12)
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
	eH = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(O))) = 8633650
	goto as
bJ:
	m.StepsLeft = b - 1
	eF = Fn4980(m, 12)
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
	eO = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(P))) = 8654347
	goto au
bL:
	m.StepsLeft = b - 1
	eM = Fn4980(m, 12)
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
	eV = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8654347
	goto aw
bN:
	m.StepsLeft = b - 1
	eT = Fn4980(m, 12)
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
	e2 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(R))) = 8417289
	goto ay
bP:
	m.StepsLeft = b - 1
	e0 = Fn4980(m, 12)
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
	e9 = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(S))) = 8610149
	goto aA
bR:
	m.StepsLeft = b - 1
	e7 = Fn4980(m, 12)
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
	fg = Fn5004(m)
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
	*(*int32)(unsafe.Add(a, uint32(T))) = 8614188
	goto aC
bT:
	m.StepsLeft = b - 1
	fe = Fn4980(m, 12)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	T = fe
	goto bU
}
func Fn22684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto p
	}
	S = r
q:
	m.StepsLeft = b - 1
	ek = Fn5063(m, l0, S, 0)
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
	T = 9014213
v:
	m.StepsLeft = b - 1
	s = Fn23713(m, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto w
	}
	W = s
x:
	m.StepsLeft = b - 1
	er = Fn5063(m, l0, W, 0)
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
	ex = Fn5063(m, l0, aa, 0)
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
	Fn5066(m, l0, 8513941, c+208)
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
	ae = Fn4553(m, b4+44, eL)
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
	b7 = 8827718
L:
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = eP
	m.StepsLeft = b - 1
	Fn5066(m, l0, b7, c+192)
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
	Fn5066(m, l0, 8829269, c+176)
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
	e2 = Fn5063(m, l0, ak, 0)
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
	fX = Fn5063(m, l0, aJ, 0)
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
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(dd)+24)) = uint8(f0)
	hx = *(*int64)(unsafe.Add(a, _consts[109]))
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
	gb = Fn5063(m, l0, aQ, 0)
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
	gg = Fn5063(m, l0, aT, 0)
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
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	*(*uint8)(unsafe.Add(a, uint32(ds)+20)) = uint8(gj)
	gk = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn5066(m, c+216, 9018136, c+144)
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
	gB = Fn5063(m, l0, aZ, 0)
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
	Fn5066(m, l0, 9019995, c+128)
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
	Fn5066(m, l0, 9018313, c+96)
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
	gS = Fn5063(m, l0, a8, 0)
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
	Fn5066(m, l0, 9019947, c+80)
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
	Fn5066(m, l0, 9018136, c - -64)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22685(m, l0, l1, ba, j, base.B2i32(uint32(j) < uint32(gP)))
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
	g4 = Fn5063(m, l0, bd, 0)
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
	ee = Fn5063(m, l0, p, 0)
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
	n = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto aF
	}
	I = n
aG:
	m.StepsLeft = b - 1
	d3 = Fn5063(m, l0, I, 0)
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
	d8 = Fn5063(m, l0, L, 0)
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
	k = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto aP
	}
	A = k
aQ:
	m.StepsLeft = b - 1
	dQ = Fn5063(m, l0, A, 0)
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
	dV = Fn5063(m, l0, D, 0)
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
	bL = 9014175
a0:
	T = bL
	goto v
aZ:
	bL = 9014224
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
	bW = 8620072
a2:
	base.MemoryCopy(m, bU+bV+16, bW, i)
	goto H
a1:
	bW = 8541882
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
	eD = Fn5063(m, l0, ad, 0)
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
	eG = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = eG
	hs = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = hs
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = b0
	goto J
a3:
	ad = 12
	goto a5
K:
	b6 = t
	b7 = 8826916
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
	eV = Fn5063(m, l0, ah, 0)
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
	eY = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(cf)+20)) = uint16(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[115]))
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
	e8 = Fn5063(m, l0, an, 0)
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
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(cr)+24)) = uint8(fb)
	ht = *(*int64)(unsafe.Add(a, _consts[117]))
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
	ff = Fn5063(m, l0, ar, 0)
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
	fi = int32(*(*uint16)(unsafe.Add(a, _consts[118])))
	*(*uint16)(unsafe.Add(a, uint32(cx)+20)) = uint16(fi)
	fj = *(*int32)(unsafe.Add(a, _consts[119]))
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
	fn = Fn5063(m, l0, au, 0)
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
	fq = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(cE)+19)) = fq
	fr = *(*int32)(unsafe.Add(a, _consts[121]))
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
	fL = Fn5063(m, l0, aC, 0)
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
	fO = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(aD)+31)) = fO
	hv = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[124]))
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
	fR = Fn5063(m, l0, aG, 0)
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
	fU = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(c7)+19)) = fU
	fV = *(*int32)(unsafe.Add(a, _consts[126]))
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
	fG = Fn5063(m, l0, aA, 0)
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
	fJ = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(cW)+24)) = uint16(fJ)
	hu = *(*int64)(unsafe.Add(a, _consts[128]))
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
	fC = Fn5063(m, l0, ay, 0)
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
	fw = Fn5063(m, l0, aw, 0)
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
	fz = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cL)+19)) = fz
	fA = *(*int32)(unsafe.Add(a, _consts[130]))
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
	f5 = Fn5063(m, l0, aM, 0)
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
	Fn5066(m, l0, 9022117, c+160)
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
	Fn5066(m, l0, 9041100, c+112)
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
	Fn5066(m, l0, 9018313, c)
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
	Fn5066(m, l0, 9018313, c+48)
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
	Fn4982(m, g)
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
	dD = 8568409
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dD
	m.StepsLeft = b - 1
	Fn5066(m, l0, 9014163, c+32)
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
	h = Fn4817(m, c+24)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn5066(m, l0, 9014352, c+16)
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
	Fn4982(m, h)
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
	hm = Fn5063(m, l0, bh, 0)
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
	dD = 8568325
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn23726(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
bM:
	bh = 2
	goto bO
}
