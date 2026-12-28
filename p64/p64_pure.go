package p64

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p58"
	"math"
	"unsafe"
)

func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, af, ag, ah, ai, aj, ak, v, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, w, aX, aY, aZ, a0, a1, a2, a3, a4, x, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, y, bd, be, z, bf, A, g, bg, B, C, bh, D, bi int32
	var h, bj, E, bk, bl, F, bm, bn, bo, k, f, bp, d, bq, G, br int32
	var bs, bt, bu, bv, bw, H, I, bx, by, bz, bA, e, bB, J, bC, bD int32
	var bE, bF, bG, bH, K, L, bI, bJ, bK, bL, N, bM, bN, bO, bP, O int32
	var bQ, bR, bS, bT, l, n, o, p, P, Q, q, r, s, j, R, t int32
	var u, bU, bV, bW, i, bX, bY, bZ, S, b0, b1, b2, b3, b4, T, b5 int32
	var b6, U, b7, V int32
	var W, X, Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, aj, al, an, ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aN, aP, aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bt, bz, bE
	_, _, _, _, _, _ = bK, bO, bS, bY, b3, b7
	ac = m.G0
	c = ac - 528
	m.G0 = c
	m.StepsLeft = b - 1
	Fn2106(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn10117(m, 8884750, 14, 21504, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn10119(m, 8884844, 21, 8971035, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aj = Fn10119(m, 8884866, 21, ai, 1, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 1
	m.StepsLeft = b - 1
	al = Fn10117(m, 8875565, 14, v, v, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn10117(m, 8849804, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn10117(m, 8905785, 13, 8388608, 1, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn10117(m, 8920980, 14, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn10117(m, 8870755, 14, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn10117(m, 8918288, 15, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn10117(m, 8874500, 14, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn10117(m, 8902471, 16, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn10117(m, 8867272, 15, 256, 1, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn10117(m, 8914013, 15, 1024, 1, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn10117(m, 8887345, 14, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn10117(m, 8926918, 14, 16384, 1, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn10117(m, 8853577, 12, 2048, 1, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn10117(m, 8922176, 15, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn10117(m, 8854426, 14, 65536, 1, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn10117(m, 8892405, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn10117(m, 8913357, 16, 524288, 1, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn10117(m, 8868524, 15, 4194304, 1, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn10117(m, 8903654, 17, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = 1
	m.StepsLeft = b - 1
	aX = Fn10117(m, 8908010, 20, w, w, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn10117(m, 8920210, 21, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn10117(m, 8916456, 20, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn10117(m, 8910073, 15, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	a5 = Fn10117(m, 8902238, 18, x, x, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn10117(m, 8873117, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn10117(m, 8892866, 16, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	bc = Fn11430(m, bb, 8560232, 28)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+336))
	z = 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = 0
	m.StepsLeft = b - 1
	g = Fn9816(m, y+32, be, z, base.B2i32(bf != z), A, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+356))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bh&64 != 0 {
		goto g
	}
	D = 262
h:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	bi = *(*int32)(unsafe.Add(a, uint32(B)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bi
	m.StepsLeft = b - 1
	h = Fn9521(m, 72)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	base.MemoryCopy(m, h+16, int32(8452662), int32(49))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+65)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bl
	F = c + 196
	base.MemoryFill(m, F, E, int32(332))
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, 8545767, 11, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 24074456
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bn
	m.StepsLeft = b - 1
	f = Fn9704(m, F, k, k)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	d = Fn9521(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(G)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bs
	W = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	bt = Fn9716(m, f, d, c+176, 1, G, c+40)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv&64 != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	H = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = I
	X = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = X
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	bz = Fn9716(m, f, by, c+152, 1, I, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	m.StepsLeft = b - 1
	e = Fn9521(m, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(J)
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
	Y = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	m.StepsLeft = b - 1
	bE = Fn9716(m, f, e, c+128, 1, J, c+24)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	K = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
c:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = L
	Z = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Z
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	m.StepsLeft = b - 1
	bK = Fn9716(m, f, bJ, c+104, 1, L, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = N
	aa = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aa
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	bO = Fn9716(m, f, bN, c+80, 1, N, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	ab = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	bS = Fn9716(m, f, bR, c+56, 1, O, c)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l == 0 {
		goto d
	}
	n = 10715424
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(p == 0)|base.B2i32(p != P) != 0 {
		t = p
		u = P
		goto e
	}
	Q = 1
	q = l + Q
	r = o + Q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == 0 {
		t = j
		u = s
		goto e
	}
	R = 1
	if j == s {
		q = q + R
		r = r + R
		goto j
	}
	t = j
	u = s
e:
	if t-u != 0 {
		n = n + 4
		goto i
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bU)
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = 1383
	*(*int32)(unsafe.Add(a, _consts[13])) = 1384
	*(*int32)(unsafe.Add(a, _consts[14])) = 1385
k:
	bW = m.G0
	i = bW - 16
	m.G0 = i
	bX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = 10715436
	m.StepsLeft = b - 1
	bY = Fn11478(m, 75583576, bX, i)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	b0 = Fn26283(m, S)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, _consts[15]))
	b2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	b3 = Fn10117(m, S, b0, b1, 1, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn10125(m, 8849095, 15)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 == 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(T)))
		U = 1
		*(*int32)(unsafe.Add(a, uint32(T))) = b6 + U
		b7 = 58501788
		V = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = V + U
		m.G0 = i + 16
		*(*int32)(unsafe.Add(a, _consts[18])) = V
		m.G0 = c + 528
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	D = 6
	goto h
d:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bV == 0 {
		goto k
	}
	goto f
	goto f
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, e, p, ar, bk, cF, cG, cH, bl, cI, cJ, bm, cK, cL, cM, bn int32
	var bo, bp, bq, c, cN, d, as, f, x, t, at, cO, br, au, aS, av int32
	var cP, bs, aw, aT, ax, cQ, aU, ay, aV, az, cR, bt, bu, y, z, W int32
	var cS, aA, aW, cT, bv, bw, bx, by, aX, bz, aY, F, G, aB, bA, cU int32
	var bB, bC, l, q, aC, cV, cW, H, bD, I, cX, cY, aZ, cZ, bE, J int32
	var c0, c1, c2, c3, bF, bG, bH, bI, c4, a0, h, aD, a1, a2, bJ, bK int32
	var aE, X, bL, bM, n, a3, bN, i, a4, bO, bP, Y, c5, bQ, A, aF int32
	var aG, Z, c6, a5, K, bR, bS, bT, bU, L, g, B, bV, aa, aH, c7 int32
	var c8, c9, bW, da, bX, N, db, dc, dd, de, a6, df, ab, bY, O, dg int32
	var dh, di, dj, dk, bZ, P, dl, dm, dn, do, b0, Q, dp, dq, dr, ds int32
	var r, a7, ac, b1, b2, R, dt, du, dv, dw, ad, dx, b3, ae, dy, af int32
	var dz, b4, j, b5, b6, ag, dA, dB, u, ah, b7, ai, aj, aI, b8, a8 int32
	var dC, dD, b9, S, dE, dF, dG, dH, a9, dI, dJ, ba, dK, ca, bb, T int32
	var cb, cc, cd, aJ, ce, aK, ak, cf, o, bc, cg, k, bd, ch, ci, al int32
	var dL, cj, C, aL, aM, am, dM, be, U, ck, cl, cm, cn, V, v, dN int32
	var w, an, co, cp, dO, bf, aN, dP, aO, bg, cq, aP, dQ, cr, cs, bh int32
	var D, aQ, E, ct, cu, dR, cv, dS, dT, dU, dV, cw, dW, dX, ao, bi int32
	var cx, cy, dY, dZ, aR, d0, ap, d1, d2, cz, s, aq, d3, d4, cA, cB int32
	var d5, d6, bj, d7, cC, cD int32
	cE = m.G0
	e = cE - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 <= uint32(ar) {
		goto P
	}
	if ar != 2 {
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bl = cH
Q:
	switch bl&255 - 254 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
j:
	if e != 0 {
		goto T
	}
	bo = 9
U:
	if bo == 0 {
		goto V
	}
W:
	cz = 21821848
X:
	s = cz
	aq = 0
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + aq
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d4 - aq
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = s
	cA = l2 + 4192
	if s != 0 {
		goto Y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if d5 == 0 {
		goto u
	}
Z:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if d6 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 10866412
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	d7 = base.B2i32(s == bj)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d7)
	if s == bj {
		goto aa
	}
	cC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cC
	if s == bj {
		goto ac
	}
	cD = cA
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cD
	m.G0 = e + 32
	m.StepsLeft = b
	return
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bk != 239 {
		bl = bk
		goto Q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cF != 187 {
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if cG != 191 {
		goto j
	}
	s = 21821848
	aq = 3
	goto r
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cJ != 254 {
		goto j
	}
	s = 21821824
	aq = 2
	goto r
R:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cI != 255 {
		goto j
	}
	s = 21821800
	aq = 2
	goto r
T:
	m.StepsLeft = b - 1
	bm = Fn4868(m, e, 12, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	if bm != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cL = Fn4868(m, e+16, 12, 8)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto d
	}
	bn = cL
af:
	bo = bn
	goto U
d:
	m.StepsLeft = b
	return
ae:
	bn = bm
	goto af
V:
	bp = 1024
	if uint32(bp) <= uint32(ar) {
		goto ag
	}
	bq = ar
ah:
	c = p + bq
	cN = m.G0
	d = cN - 32
	m.G0 = d
	as = e + 16
	f = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if uint32(c) <= uint32(f) {
		w = x
		goto c
	}
	t = c - f
	at = 0
	if base.B2i32(f&3 == at)|base.B2i32(t == at) == at {
		goto ai
	}
	y = f
	z = t
	W = base.B2i32(t != at)
m:
	if W == 0 {
		goto v
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(60 == cS)|base.B2i32(uint32(z) < 4) == 0 {
		goto aj
	}
	bz = y
	aY = z
ak:
	if aY == 0 {
		goto v
	}
	F = bz
	G = aY
k:
	aB = F
	bA = G
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 60 == cU {
		goto am
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		aB = aB + bB
		bA = bC
		goto al
	}
v:
	l = 0
an:
	if l == 0 {
		w = x
		goto c
	}
	q = l + 1
	if q == c {
		w = x
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 63 {
		an = q
		goto n
	}
	if aC != 47 {
		goto ao
	}
	if uint32(c) < uint32(l+5) {
		w = x
		goto c
	}
	aZ = l + 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 25 < uint32((cZ&223-65)&255) {
		an = aZ
		goto n
	}
	bb = aZ
w:
	T = bb
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(T) {
		w = x
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cc = cb - 9
	cd = 0
	if base.B2i32(23 < uint32(cc))|base.B2i32(int32(1)<<(uint(cc)%32)&8388635 == cd) == cd {
		goto aq
	}
	if cb != 62 {
		goto ar
	}
	f = T + 1
	goto b
o:
	m.StepsLeft = b - 1
	Fn5284(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto d
	}
	goto W
as:
	if w != 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dO == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bf == 0 {
		goto o
	}
	aN = 0
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dP - aO
	if bg == aN {
		ap = aN
		goto p
	}
	cq = aO + bg
	aP = aO
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cr = dQ - 9
	cs = 0
	if base.B2i32(23 < uint32(cr))|base.B2i32(int32(1)<<(uint(cr)%32)&8388635 == cs) == cs {
		goto au
	}
	D = aP
av:
	aQ = cq
	E = aO + bg - D
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(D) {
		goto x
	}
	ct = 1
	cu = aQ - ct
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = dR - 9
	if base.B2i32(23 < uint32(cv))|base.B2i32(ct<<(uint(cv)%32)&8388635 == 0) != 0 {
		goto x
	}
	aQ = cu
	E = E - 1
	goto aw
ag:
	bq = bp
	goto ah
n:
	m.StepsLeft = b - 1
	co = Fn26269(m, an, 62, c-an)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		goto ax
	}
	cp = c
ay:
	f = cp
	goto b
c:
	m.G0 = d + 32
	goto as
ai:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cO == 60 {
		goto az
	}
	br = 1
	au = t - br
	aS = 0
	av = f + br
	if base.B2i32(av&3 == aS)|base.B2i32(au == aS) != 0 {
		y = av
		z = au
		W = base.B2i32(au != aS)
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cP == 60 {
		F = av
		G = au
		goto k
	}
	bs = 2
	aw = t - bs
	aT = 0
	ax = f + bs
	if base.B2i32(ax&3 == aT)|base.B2i32(aw == aT) != 0 {
		y = ax
		z = aw
		W = base.B2i32(aw != aT)
		goto m
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cQ == 60 {
		F = ax
		G = aw
		goto k
	}
	aU = 3
	ay = t - aU
	aV = 0
	az = f + aU
	if base.B2i32(az&aU == aV)|base.B2i32(ay == aV) != 0 {
		y = az
		z = ay
		W = base.B2i32(ay != aV)
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cR == 60 {
		F = az
		G = ay
		goto k
	}
	bt = 4
	bu = t - bt
	y = f + bt
	z = bu
	W = base.B2i32(bu != 0)
	goto m
az:
	F = f
	G = t
	goto k
aj:
	aA = y
	aW = z
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bv = cT ^ 1010580540
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		F = aA
		G = aW
		goto k
	}
	bx = 4
	by = aA + bx
	aX = aW - bx
	if 3 < uint32(aX) {
		aA = by
		aW = aX
		goto aA
	}
	bz = by
	aY = aX
	goto ak
am:
	l = aB
	goto an
aB:
	if uint32((aC&223-91)&255) < 230 {
		f = q
		goto b
	}
	if uint32(c) < uint32(l+7) {
		w = x
		goto c
	}
	bE = 4
	J = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bE {
		goto aD
	}
aE:
	if base.B2i32(uint32(bE) <= uint32(J)) == 0 {
		bb = q
		goto w
	}
	bF = l + 6
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	bH = bG - 9
	if int32(1)<<(uint(bH)%32)&8388635 != 0 {
		goto aF
	}
	bI = 0
aG:
	if base.B2i32(bI == 0)&base.B2i32(bG != 47) != 0 {
		bb = bF
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != 0 {
		goto aH
	}
aI:
	a0 = 0
	h = bF
	aD = a0
	a1 = a0
	a2 = a0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(h) {
		ba = h
		goto y
	}
	bJ = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = d + 28
	aE = d + 24
	X = d + 20
	bL = d + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	n = bJ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(c) {
		goto aL
	}
	if n != c {
		goto z
	}
	g = n
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		ba = g
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = bV - B
	if uint32(aa) < 7 {
		h = g
		goto a
	}
	aH = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aH) < uint32(c7) {
		goto aN
	}
	m.StepsLeft = b - 1
	a6 = Fn4872(m, e)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	if a6 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ab == 0 {
		h = g
		goto a
	}
	if aa == 10 {
		goto aO
	}
	b0 = 7
	Q = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != b0 {
		goto aQ
	}
aR:
	if uint32(b0) <= uint32(Q) {
		goto aS
	}
	b9 = 7
	S = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != b9 {
		goto aU
	}
aV:
	if base.B2i32(uint32(b9) <= uint32(S)) == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn4872(m, as)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	if a9 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dJ
	h = g
	a1 = 1
	goto a
ao:
	if aC != 33 {
		goto aB
	}
	if uint32(c) < uint32(l+6) {
		w = x
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cV != 45 {
		an = q
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if cW != 45 {
		an = q
		goto n
	}
	H = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(H) {
		f = H
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn26269(m, H, 62, c-H)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto aW
	}
	I = c
aX:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I-3))))
	if cX != 45 {
		H = I
		goto A
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(I-2))))
	if cY != 45 {
		H = I
		goto A
	}
	f = I
	goto b
aW:
	I = bD + 1
	goto aX
aD:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[19]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[19]))))
	if c1 == c3 {
		J = J + 1
		goto aC
	}
	goto aE
aF:
	bI = base.B2i32(uint32(bH) <= 23)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto aI
q:
	w = 2
	goto c
aY:
	switch a1 {
	case 0:
		goto B
	default:
	case 2:
		goto aZ
	}
s:
	if ba != 0 {
		f = ba
		goto b
	}
	goto q
y:
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	i = n
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(c) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i
a3:
	m.StepsLeft = b - 1
	Y = Fn5287(m, bP, c)
	a = m.M
	b = m.StepsLeft
	if Y == c {
		L = Y
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if c5 != 61 {
		L = Y
		goto f
	}
	bQ = Y
a4:
	m.StepsLeft = b - 1
	A = Fn5287(m, bQ+1, c)
	a = m.M
	b = m.StepsLeft
	if A == c {
		L = A
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aF != 34 {
		goto a5
	}
a6:
	aG = A + 1
	if aG == c {
		L = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	Z = aG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aF == c6 {
		goto a8
	}
	a5 = Z + 1
	if uint32(a5) < uint32(c) {
		Z = a5
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	g = a5
	goto e
z:
	goto a0
C:
	n = n + 1
	goto aK
a9:
	if a3 == 47 {
		goto C
	}
	if a3 != 62 {
		goto z
	}
	g = n + 1
	goto e
aL:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bN = a3 - 9
	if base.B2i32(23 < uint32(bN))|base.B2i32(int32(1)<<(uint(bN)%32)&8388635 == 0) != 0 {
		goto a9
	}
	goto C
D:
	i = i + 1
	goto a1
E:
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	g = i
	goto e
ba:
	if a4 != 47 {
		goto D
	}
	goto E
f:
	g = L
	goto e
a2:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch a4 - 61 {
	case 0:
		goto bb
	case 1:
		goto E
	default:
	}
	bO = a4 - 9
	if base.B2i32(23 < uint32(bO))|base.B2i32(int32(1)<<(uint(bO)%32)&8388635 == 0) != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i + 1
	goto a3
bb:
	if n == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bQ = i
	goto a4
bc:
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	K = A + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) < uint32(c) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	L = K
	goto f
a5:
	if aF == 62 {
		L = A
		goto f
	}
	if aF != 39 {
		goto bc
	}
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	g = Z + 1
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bS - 1
	g = K
	goto e
F:
	goto bf
bg:
	if bT != 62 {
		K = bS
		goto bd
	}
	goto F
be:
	bR = 1
	bS = K + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bU = bT - 9
	if base.B2i32(23 < uint32(bU))|base.B2i32(bR<<(uint(bU)%32)&8388635 == 0) != 0 {
		goto bg
	}
	goto F
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = c8 + c9*aH
	da = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aa == da-bX {
		goto bh
	}
bi:
	aH = aH + 1
	goto aM
bh:
	N = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != aa {
		goto bk
	}
bl:
	if uint32(aa) <= uint32(N) {
		bJ = g
		goto aJ
	}
	goto bi
bk:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bX+N))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[19]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B+N))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[19]))))
	if dc == de {
		N = N + 1
		goto bj
	}
	goto bl
aO:
	bY = 10
	O = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != bY {
		goto bn
	}
bo:
	if base.B2i32(uint32(bY) <= uint32(O)) == 0 {
		h = g
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk-ab != 12 {
		h = g
		goto a
	}
	bZ = 12
	P = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != bZ {
		goto bq
	}
br:
	h = g
	a2 = base.B2i32(uint32(bZ) <= uint32(P)) | a2
	goto a
bn:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[21]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[19]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(B+O))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[19]))))
	if dh == dj {
		O = O + 1
		goto bm
	}
	goto bo
bq:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[22]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[19]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ab+P))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[19]))))
	if dm == do {
		P = P + 1
		goto bp
	}
	goto br
aQ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[23]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[19]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B+Q))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[19]))))
	if dq == ds {
		Q = Q + 1
		goto aP
	}
	goto aR
aS:
	if aD != 0 {
		h = g
		aD = 1
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = d + 24
	ac = ab
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = ac + 7
	if uint32(r) <= uint32(b1) {
		goto g
	}
	b2 = 7
	R = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != b2 {
		goto bt
	}
bu:
	if base.B2i32(uint32(b2) <= uint32(R)) == 0 {
		ac = ac + 1
		goto G
	}
	ad = b1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ad) {
		goto bw
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	b3 = dx - 9
	if base.B2i32(23 < uint32(b3))|base.B2i32(int32(1)<<(uint(b3)%32)&8388635 == 0) != 0 {
		ae = ad
		goto H
	}
	ad = ad + 1
	goto bv
I:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	b8 = 0
	if aI == b8 {
		h = g
		aD = b8
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn4872(m, as)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
	if a8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = aI
	dD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = dD
	h = g
	aD = 1
	a1 = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(a7))) = ai
	aI = aj
	goto I
g:
	aI = 0
	goto I
bx:
	af = ae + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(af) {
		goto bz
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b4 = dz - 9
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388635 == 0) != 0 {
		j = af
		goto J
	}
	af = af + 1
	goto by
bt:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[24]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[19]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+R))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[19]))))
	if du == dw {
		R = R + 1
		goto bs
	}
	goto bu
bA:
	if uint32(r) <= uint32(ae) {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dy != 61 {
		ac = ae
		goto G
	}
	goto bx
H:
	goto bA
bw:
	ae = r
	goto H
bB:
	if uint32(r) <= uint32(j) {
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(b5 != 39)&base.B2i32(b5 != 34) == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	u = j
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(u) {
		ai = u
		aj = j
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	b7 = 2
	if base.B2i32(uint32(ah-9) < uint32(b7))|base.B2i32(uint32(ah-12) < uint32(b7)) != 0 {
		ai = u
		aj = j
		goto l
	}
	switch ah - 32 {
	case 0:
		ai = u
		aj = j
		goto l
	case 1:
		goto bE
	case 2:
		goto g
	default:
	}
	if ah == 39 {
		goto g
	}
	if ah == 59 {
		ai = u
		aj = j
		goto l
	}
bE:
	u = u + 1
	goto bD
J:
	goto bB
bz:
	j = r
	goto J
bC:
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	b6 = j + 1
	ag = b6
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ag) {
		goto g
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dA != dB {
		ag = ag + 1
		goto bF
	}
	ai = ag
	aj = b6
	goto l
aU:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[24]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[19]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B+S))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[19]))))
	if dF == dH {
		S = S + 1
		goto aT
	}
	goto aV
B:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c4 == dK {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if ca == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ca - 1
bG:
	goto s
aZ:
	if a2&1 != 0 {
		goto s
	}
	goto B
aq:
	aJ = T
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(aJ) {
		f = aJ
		goto b
	}
	ce = d + 12
	aK = d + 8
	ak = d + 4
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	o = aJ
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(c) {
		goto bJ
	}
	if o != c {
		goto K
	}
	v = o
h:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dN != 0 {
		aJ = v
		goto bH
	}
	f = v
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = o
	k = o
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(c) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k
bN:
	m.StepsLeft = b - 1
	al = Fn5287(m, ci, c)
	a = m.M
	b = m.StepsLeft
	if al == c {
		V = al
		goto i
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dL != 61 {
		V = al
		goto i
	}
	cj = al
bO:
	m.StepsLeft = b - 1
	C = Fn5287(m, cj+1, c)
	a = m.M
	b = m.StepsLeft
	if C == c {
		V = C
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aL != 34 {
		goto bP
	}
bQ:
	aM = C + 1
	if aM == c {
		V = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	am = aM
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL == dM {
		goto bS
	}
	be = am + 1
	if uint32(be) < uint32(c) {
		am = be
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	v = be
	goto h
K:
	goto bK
L:
	o = o + 1
	goto bI
bT:
	if bc == 47 {
		goto L
	}
	if bc != 62 {
		goto K
	}
	v = o + 1
	goto h
bJ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cg = bc - 9
	if base.B2i32(23 < uint32(cg))|base.B2i32(int32(1)<<(uint(cg)%32)&8388635 == 0) != 0 {
		goto bT
	}
	goto L
M:
	k = k + 1
	goto bL
N:
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	v = k
	goto h
bU:
	if bd != 47 {
		goto M
	}
	goto N
i:
	v = V
	goto h
bM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bd - 61 {
	case 0:
		goto bV
	case 1:
		goto N
	default:
	}
	ch = bd - 9
	if base.B2i32(23 < uint32(ch))|base.B2i32(int32(1)<<(uint(ch)%32)&8388635 == 0) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k + 1
	goto bN
bV:
	if o == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	cj = k
	goto bO
bW:
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	U = C + 1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) < uint32(c) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	V = U
	goto i
bP:
	if aL == 62 {
		V = C
		goto i
	}
	if aL != 39 {
		goto bW
	}
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	v = am + 1
	goto h
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = cl - 1
	v = U
	goto h
O:
	goto bZ
b0:
	if cm != 62 {
		U = cl
		goto bX
	}
	goto O
bY:
	ck = 1
	cl = U + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cn = cm - 9
	if base.B2i32(23 < uint32(cn))|base.B2i32(ck<<(uint(cn)%32)&8388635 == 0) != 0 {
		goto b0
	}
	goto O
ar:
	T = T + 1
	goto ap
ax:
	cp = co + 1
	goto ay
p:
	if ap == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5284(m, e)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto d
	}
	cz = ap
	goto X
au:
	bh = aP + 1
	if uint32(bh) < uint32(cq) {
		aP = bh
		goto at
	}
	D = bh
	goto av
b1:
	if aQ == D {
		ap = aN
		goto p
	}
	dS = 21822240
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D+E-1))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[19]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[19]))))
	dW = *(*int32)(unsafe.Add(a, _consts[25]))
	dX = base.I32_rem_u_s(dU*(cw*cw)+E, dW)
	ao = dX<<4 + 21822256
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cx == bi {
		aR = bi
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if E == cy {
		goto b3
	}
	if uint32(E) < uint32(cy) {
		aR = bi
		goto t
	}
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ao = dS + dZ<<4
	goto b2
x:
	goto b1
b5:
	if aR == 0 {
		ap = aN
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ap = d0
	goto p
t:
	goto b5
b3:
	m.StepsLeft = b - 1
	dY = Fn4917(m, cx, D, E)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto b4
	}
	aR = ao
	goto t
Y:
	cB = 44
	base.MemoryFill(m, l2+cB, int32(0), cB)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = s
	goto Z
aa:
	cC = p
	goto ab
ac:
	cD = 0
	goto ad
}
func Fn3516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, d, B, C, D, k, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, l, ax, n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, p, e, bC, q, r, bD, s int32
	var bE, c, bF, i, t, bG, bH, bI, f, bJ, j, u, bK, v, bL, bM int32
	var bN, w, bO, bP, bQ, bR, h, bS, bT, bU, x, y, bV, bW, bX, bY int32
	var z, bZ, b0 int32
	var b1, b2, b3, b4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, an, ap, ar, at, av, az, aB, aD, aF, aH, aJ, aL, aN, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl
	_, _, _, _, _, _ = bn, bp, br, bt, bv, bx
	g = 0
	A = m.G0
	d = A - 336
	m.G0 = d
	*(*int32)(unsafe.Add(b, _consts[26])) = 516
	*(*int32)(unsafe.Add(b, _consts[27])) = g
	*(*int32)(unsafe.Add(b, _consts[28])) = g
	*(*int32)(unsafe.Add(b, _consts[29])) = g
	*(*int32)(unsafe.Add(b, _consts[30])) = g
	*(*int32)(unsafe.Add(b, _consts[31])) = g
	m.StepsLeft = a - 1
	Fn11605(m, 21688960, l1, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn10117(m, 8847357, 10, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 1
	m.StepsLeft = a - 1
	E = Fn10117(m, 8853739, 9, k, k, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn10117(m, 8913174, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn10117(m, 8846270, 9, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn10117(m, 8875203, 12, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn10117(m, 8910241, 16, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn10117(m, 8878158, 21, 33554432, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn10117(m, 8842782, 20, 16777216, 1, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn10117(m, 8842803, 18, 67108864, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn10117(m, 8909002, 22, 134217728, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn10117(m, 8908978, 23, 268435456, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn10117(m, 8849399, 19, 257, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn10117(m, 8887255, 23, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn10117(m, 8890162, 20, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn10117(m, 8854626, 21, 259, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn10117(m, 8878946, 22, 272, 1, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn10117(m, 8885535, 22, 277, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn10117(m, 8889693, 19, 273, 1, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn10117(m, 8892109, 21, 274, 1, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn10117(m, 8879655, 18, 275, 1, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ar = Fn10117(m, 8923795, 19, 276, 1, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn10117(m, 8851666, 14, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn10117(m, 8845850, 17, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn10117(m, 8901435, 22, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn10117(m, 8919910, 24, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn10117(m, 8920454, 23, 514, 1, l1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aB = Fn10117(m, 8864992, 29, 515, 1, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn10117(m, 8864957, 34, 522, 1, l1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aF = Fn10117(m, 8892087, 21, 517, 1, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn10117(m, 8889673, 19, 518, 1, l1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn10117(m, 8849362, 26, 519, 1, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn10117(m, 8854597, 28, 520, 1, l1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn10117(m, 8868992, 27, 523, 1, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn10117(m, 8895227, 15, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = a - 1
	aR = Fn10117(m, 8892827, 23, o, o, l1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn10117(m, 8843994, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn10117(m, 8845093, 21, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aX = Fn10117(m, 8898960, 22, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn10117(m, 8894973, 26, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a1 = Fn10117(m, 8845115, 22, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn10117(m, 8899001, 23, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a5 = Fn10117(m, 8879519, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn10117(m, 8868223, 28, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn10117(m, 8890948, 29, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn10117(m, 8883527, 26, 4096, 1, l1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn10117(m, 8917253, 26, 8192, 1, l1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn10117(m, 8922788, 28, 16384, 1, l1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bh = Fn10117(m, 8919775, 25, 262144, 1, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn10117(m, 8919693, 26, 524288, 1, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bl = Fn10117(m, 8966680, 16, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn10117(m, 8956651, 16, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn10117(m, 8913408, 24, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn10117(m, 8913382, 25, 8388608, 1, l1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn10117(m, 8913433, 24, 536870912, 1, l1)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bv = Fn10117(m, 8911787, 20, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bx = Fn10117(m, 8914656, 25, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(b, _consts[2]))
	bA = *(*int32)(unsafe.Add(b, uint32(bz)+336))
	bB = *(*int32)(unsafe.Add(b, uint32(l)+12))
	p = 0
	m.StepsLeft = a - 1
	e = Fn9816(m, l+24, bA, 2, base.B2i32(bB&-256 != 2147483392), p, p)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[2]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+360))
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = r
	bD = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if bD&64 != 0 {
		goto c
	}
	s = 262
d:
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = s
	bE = *(*int32)(unsafe.Add(b, uint32(q)+340))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = bE
	m.StepsLeft = a - 1
	c = Fn9521(m, 48)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 128849018880
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+46)) = uint8(i)
	b1 = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = b2
	b3 = *(*int64)(unsafe.Add(b, _consts[34]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = b3
	b4 = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(c)+38)) = b4
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+72)) = 262
	t = *(*int32)(unsafe.Add(b, _consts[2]))
	bG = *(*int32)(unsafe.Add(b, uint32(t)+112))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = bG
	bH = *(*int32)(unsafe.Add(b, uint32(t)+336))
	bI = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	f = Fn9816(m, n+24, bH, 2, base.B2i32(bI&-256 != 2147483392), i, i)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	u = *(*int32)(unsafe.Add(b, uint32(j)+360))
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = u
	bK = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bK&64 != 0 {
		goto e
	}
	v = 262
f:
	*(*int32)(unsafe.Add(b, uint32(f)+48)) = v
	bL = *(*int32)(unsafe.Add(b, uint32(j)+340))
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = bL
	*(*int32)(unsafe.Add(b, uint32(f)+64)) = c
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bM&64 != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bN + 1
	w = 262
h:
	*(*int32)(unsafe.Add(b, uint32(f)+72)) = w
	bO = *(*int32)(unsafe.Add(b, uint32(j)+112))
	*(*int32)(unsafe.Add(b, uint32(f)+56)) = bO
	bP = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if bP == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, _consts[37])) = 2204
	*(*int32)(unsafe.Add(b, _consts[38])) = 2203
j:
	bR = *(*int32)(unsafe.Add(b, _consts[39]))
	h = d + 4
	base.MemoryFill(m, h, int32(0), int32(332))
	bS = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8584936, 22, 1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = x
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 24074456
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bT
	m.StepsLeft = a - 1
	y = Fn9704(m, h, bR, x)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[40])) = y
	base.MemoryFill(m, h, int32(0), int32(332))
	bW = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8585754, 28, 1)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = z
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 24074456
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bX
	m.StepsLeft = a - 1
	bZ = Fn9704(m, h, y, z)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 == 0 {
		*(*int32)(unsafe.Add(b, _consts[41])) = bZ
		m.G0 = d + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	s = 6
	goto d
e:
	v = 6
	goto f
g:
	w = 6
	goto h
i:
	bQ = *(*int32)(unsafe.Add(b, _consts[42]))
	if bQ != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, d, u, v, i, L, bc, al, am, an, k, bd, ao, N, be int32
	var bf, bg, ap, bh, w, aq, ar, bi, as, at, au, bj, O, P, av, bk int32
	var Q, bl, aw, ax, ay, bm, R, az, bn, S, bo, bp, bq, br, l, aA int32
	var bs, x, aB, aC, bt, aD, aE, aF, bu, n, bv, o, bw, T, U, aG int32
	var bx, V, by, aH, aI, aJ, bz, W, aK, bA, X, bB, bC, bD, bE, Y int32
	var bF, y, aL, aM, aN, bG, bH, z, Z, A, B, aO, e, bI, aP, aQ int32
	var aR, g, aS, aT, aa, h, p, f, aU, ab, C, q, aV, bJ, D, aW int32
	var ac, ad, aX, bK, aY, j, ae, E, aZ, a0, F, a1, a2, af, ag, r int32
	var G, a3, a4, ah, a5, bL, bM, a6, ai, bN, bO, bP, bQ, bR, bS, bT int32
	var a7, bU, a8, H, bV, bW, bX, aj, bY, bZ, b0, c int32
	var ak, b1, b2, s, a9, b3, b4, I, J, K, b5, ba float64
	t = 0
	ak = float64(0)
	bb = m.G0
	d = bb - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != v {
		goto s
	}
	N = 0
	be = *(*int32)(unsafe.Add(a, _consts[43]))
	if be != 0 {
		c = N
		goto b
	}
	if l1&268435456 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = N
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
v:
	if l2 == 0 {
		goto w
	}
	ap = 46
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	w = Fn11430(m, bh, 8637158, 7)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		l = ap
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aq == 10 {
		goto x
	}
	as = w
	at = aq
y:
	if at&255 != 6 {
		l = ap
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 1 {
		goto z
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(au)+16)))
	l = br
d:
	aA = 9004350
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	x = Fn11430(m, bs, 8761640, 8)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		n = aA
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aB == 10 {
		goto A
	}
	aD = x
	aE = aB
B:
	if aE != 6 {
		n = aA
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bu == 0 {
		goto C
	}
	n = aF + 16
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	o = Fn11430(m, bv, 8728669, 9)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		s = ak
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bw != 5 {
		goto D
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(o)))
	s = b1
f:
	Y = base.B2i32(o == 0)
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	y = Fn11430(m, bF, 8728659, 9)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto E
	}
	aL = l
	aM = n
	aN = Y
	a9 = s
F:
	z = aL
	Z = aM
	A = aN
	B = 1
	I = a9
	J = ak
g:
	aO = k + v
	m.StepsLeft = b - 1
	e = Fn9571(m, v-i+k+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aO == i {
		goto G
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch aP - 43 {
	case 0, 2:
		goto H
	default:
	}
G:
	aQ = an
	aR = e
I:
	g = aO + u + 16
	aS = aR
	aT = aQ
	aa = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aS
	p = 0
	f = aT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((aU-48)&255) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aU)
	ab = 1
	h = h + ab
	p = p + ab
	f = f + ab
	goto K
s:
	L = i + u
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	al = bc - 9
	if int32(1)<<(uint(al)%32)&8388631 != 0 {
		goto L
	}
	am = 0
M:
	if am != 0 {
		goto N
	}
	an = L + 16
	k = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+u+k+15))))
	ao = bd - 9
	if base.B2i32(23 < uint32(ao))|base.B2i32(int32(1)<<(uint(ao)%32)&8388631 == 0) != 0 {
		goto v
	}
	k = k - 1
	goto O
L:
	am = base.B2i32(uint32(al) <= 23)
	goto M
N:
	i = i + 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		c = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = N
	goto b
E:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bG == 5 {
		goto P
	}
	m.StepsLeft = b - 1
	b4 = Fn11865(m, y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b4
	goto g
w:
	aL = 46
	aM = 9004350
	aN = 1
	a9 = ak
	goto F
x:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bi
	goto y
z:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[42]))
	if P == O {
		R = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk == 1 {
		ay = av
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn10190(m, P)
	a = m.M
	b = m.StepsLeft
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bl - 1 {
	case 0:
		ay = Q
		goto j
	case 1:
		goto Q
	default:
		R = O
	}
i:
	az = R
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	m.StepsLeft = b - 1
	Fn12112(m, 8656208, d+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	S = 0
	bo = *(*int32)(unsafe.Add(a, _consts[43]))
	if bo != 0 {
		c = S
		goto b
	}
	if l1&268435456 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = S
	goto b
j:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	R = bm + 16
	goto i
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aw != 0 {
		goto U
	}
	ax = 8607164
V:
	az = ax
	goto R
U:
	ax = aw + 16
	goto V
S:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = S
	goto b
D:
	m.StepsLeft = b - 1
	b2 = Fn11865(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = b2
	goto f
C:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[42]))
	if U == T {
		W = T
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bx == 1 {
		aJ = aG
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn10190(m, U)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch by - 1 {
	case 0:
		aJ = V
		goto l
	case 1:
		goto W
	default:
		W = T
	}
k:
	aK = W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	m.StepsLeft = b - 1
	Fn12112(m, 8391277, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	X = 0
	bB = *(*int32)(unsafe.Add(a, _consts[43]))
	if bB != 0 {
		c = X
		goto b
	}
	if l1&268435456 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = X
	goto b
A:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = bt
	goto B
l:
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	W = bz + 16
	goto k
W:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aH != 0 {
		goto aa
	}
	aI = 8607164
ab:
	aK = aI
	goto X
aa:
	aI = aH + 16
	goto ab
Y:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = X
	goto b
P:
	b3 = *(*float64)(unsafe.Add(a, uint32(y)))
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b3
	goto g
H:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aP)
	aQ = L + 17
	aR = e + 1
	goto I
c:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aj = 0
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	if bY != 0 {
		c = aj
		goto b
	}
	if l1&268435456 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = aj
	goto b
ae:
	if (ae|32)&255 == 101 {
		goto af
	}
	ah = j
	a5 = E
ag:
	if g != a5 {
		goto c
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bL)
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bM {
		goto c
	}
	a6 = ah - e
	ai = 0
	m.StepsLeft = b - 1
	bN = Fn11846(m, e, a6, d+44, d+32, ai, ai, ai)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	switch bN - 4 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		goto c
	}
aj:
	if g == f {
		goto ak
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if z == C {
		q = f
		goto m
	}
	if C&255|32 != 101 {
		goto al
	}
	q = f
m:
	if (aa|base.B2i32(p == 3))&1 == 0 {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aV != z {
		goto am
	}
	bJ = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bJ)
	D = 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = h + D
	ac = D + q
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(9 < uint32((ad-48)&255))|base.B2i32(uint32(g) <= uint32(ac)) != 0 {
		j = aW
		ae = ad
		E = ac
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ad)
	D = D + 1
	goto an
h:
	goto aj
n:
	goto ae
al:
	if l1&8192 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aX = Fn26275(m, Z, C)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bK == C&255 {
		goto ao
	}
	aY = 0
ap:
	if aY == 0 {
		goto c
	}
	if aa&1 != 0 {
		goto aq
	}
	if p != 3 {
		goto c
	}
ar:
	aS = h
	aT = f + 1
	aa = 0
	goto J
ak:
	q = g
	goto m
am:
	j = h
	ae = aV
	E = q
	goto n
ao:
	aY = aX
	goto ap
aq:
	if 4294967293 <= uint32(p-4) {
		goto ar
	}
	goto c
af:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aZ = 1
	a0 = j + aZ
	F = E + aZ
	if uint32(g) <= uint32(F) {
		af = F
		ag = a0
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch a1 - 43 {
	case 0, 2:
		goto as
	default:
		af = F
		ag = a0
	}
o:
	r = af
	G = ag
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(r) {
		goto p
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((a3-48)&255) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a3)
	a4 = 1
	r = r + a4
	G = G + a4
	goto at
as:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(a1)
	a2 = 2
	af = E + a2
	ag = j + a2
	goto o
au:
	ah = G
	a5 = r
	goto ag
p:
	goto au
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = 0
	goto b
ai:
	K = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.B2i32(a6 < 2)|base.F64_ne(K, float64(0)) == 0 {
		goto av
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto c
	}
aw:
	H = 0
	if base.B2i32(B|base.B2i32(base.F64_lt(J, K) == H) == H)|base.B2i32(A|base.B2i32(base.F64_gt(I, K) == H) == H) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	ba = b5
	goto q
ah:
	if A == 0 {
		goto ax
	}
ay:
	if B == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ba = base.F64_convert_i32_s(bS)
	goto q
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_gt(I, base.F64_convert_i32_s(bP)) != 0 {
		goto c
	}
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_lt(J, base.F64_convert_i32_s(bQ)) != 0 {
		goto c
	}
	goto aA
av:
	m.StepsLeft = b - 1
	bT = Fn26278(m, e, 8949511)
	a = m.M
	b = m.StepsLeft
	a7 = bT + e
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if bU != 0 {
		goto aB
	}
	a8 = 0
aC:
	if a8 != 0 {
		goto c
	}
	goto aw
aB:
	a8 = a7
	goto aC
ac:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = aj
	goto b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, t, h, z, A, o, n, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, N, aw, ax, ay, O, d, B, C, p, P, i, az int32
	var aA, aB, aC, aD, aE, w, aF, Q, aG, R, aH, S, aI, T, U, aJ int32
	var aK, aL, V, e, D, E, q, j, aM, aN, aO, aP, W, aQ, aR, aS int32
	var F, aT, X, aU, aV, aW, aX, aY, Y, aZ, a0, f, G, H, r, k int32
	var a1, a2, a3, a4, a5, a6, u, a7, Z, a8, x, a9, I, ba, aa, ab int32
	var bb, y, ac, bc, ad, g, J, K, s, l, bd, be, bf, bg, bh, bi int32
	var ae, bj, bk, bl, af, bm, ag, bn, ah, bo, bp, bq, L, v, ai, br int32
	var bs, bt int32
	aj = m.G0
	c = aj - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn26535(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	t = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t == 32 {
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		*(*int32)(unsafe.Add(a, uint32(c+128+t))) = bt
		t = t + 4
		continue
		break
	}
	h = -64
	z = c
	A = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			o = c + 128
			n = 2
			ak = *(*int32)(unsafe.Add(a, uint32(z)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(n)%32)+o)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))))
			ao = *(*int32)(unsafe.Add(a, uint32(an<<(uint(n)%32)+o)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))))
			aq = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(n)%32)+o)))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
			as = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(n)%32)+o)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
			au = *(*int32)(unsafe.Add(a, uint32(at<<(uint(n)%32)+o)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
			N = *(*int32)(unsafe.Add(a, uint32(av<<(uint(n)%32)+o)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(n)%32)+o)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
			O = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(n)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(A^-1)&7<<(uint(n)%32)))) = ak + base.I32_rotl(am, int32(21)) + base.I32_rotl(ao&aq^(as&au^N&ax)^N&O^O, int32(25))
			h = h + n
			z = z + 4
			A = A + 1
			continue
		}
		break
		break
	}
	d = -64
	B = 0
	C = 21766464
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			p = c + 128
			P = -1
			i = 2
			az = *(*int32)(unsafe.Add(a, uint32(C)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
			aB = *(*int32)(unsafe.Add(a, uint32(c+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(i)%32)+p)))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
			w = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32)+p)))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+p)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
			R = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+p)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
			S = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(i)%32)+p)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
			T = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+p)))
			U = S & T
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
			aK = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+p)))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
			V = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(i)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(B^P)&7<<(uint(i)%32)))) = az + (aB + base.I32_rotl(aD, int32(21))) + base.I32_rotl(w&(Q&(R^P))^Q&S^U&w^T&R^aK&w^V&w^U^V, int32(25))
			d = d + i
			B = B + 1
			C = C + 4
			continue
		}
		break
		break
	}
	e = -64
	D = 21766656
	E = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			q = c + 128
			j = 2
			aM = *(*int32)(unsafe.Add(a, uint32(D)))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))))
			aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(j)%32))))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
			W = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(j)%32)+q)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
			aR = *(*int32)(unsafe.Add(a, uint32(aQ<<(uint(j)%32)+q)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
			F = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(j)%32)+q)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
			X = *(*int32)(unsafe.Add(a, uint32(aT<<(uint(j)%32)+q)))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+q)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
			aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+q)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
			Y = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+q)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+q)))
			*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(j)%32)))) = aM + (aO + (base.I32_rotl(W&aR^F&(W&X)^aV&X^aX&F^F&Y^Y, int32(25)) + base.I32_rotl(a0, int32(21))))
			e = e + j
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	f = -64
	G = 21766848
	H = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			r = c + 128
			k = 2
			a1 = *(*int32)(unsafe.Add(a, uint32(G)))
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(c+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(k)%32)+r)))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
			u = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(k)%32)+r)))
			a7 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
			Z = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(k)%32)+r)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))))
			x = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(k)%32)+r)))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
			I = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(k)%32)+r)))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
			aa = *(*int32)(unsafe.Add(a, uint32(ba<<(uint(k)%32)+r)))
			ab = aa & u
			bb = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
			y = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(k)%32)+r)))
			ac = u & x
			bc = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))))
			ad = *(*int32)(unsafe.Add(a, uint32(bc<<(uint(k)%32)+r)))
			*(*int32)(unsafe.Add(a, uint32(r+(H^-1)&7<<(uint(k)%32)))) = a1 + (a3 + base.I32_rotl(a5, int32(21))) + base.I32_rotl(u&Z^x&(I&Z)^ab&I^x&aa^y&ac^y&I^x&y^u&y^ad&u^ab^ac^ad, int32(25))
			f = f + k
			G = G + 4
			H = H + 1
			continue
		}
		break
		break
	}
	g = -64
	J = 21767040
	K = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			s = c + 128
			l = 2
			bd = *(*int32)(unsafe.Add(a, uint32(J)))
			be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(l)%32))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
			bh = *(*int32)(unsafe.Add(a, uint32(bg<<(uint(l)%32)+s)))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
			ae = *(*int32)(unsafe.Add(a, uint32(bi<<(uint(l)%32)+s)))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
			bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(l)%32)+s)))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
			af = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(l)%32)+s)))
			bm = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
			ag = *(*int32)(unsafe.Add(a, uint32(bm<<(uint(l)%32)+s)))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
			ah = *(*int32)(unsafe.Add(a, uint32(bn<<(uint(l)%32)+s)))
			bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
			bp = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(l)%32)+s)))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
			L = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(l)%32)+s)))
			*(*int32)(unsafe.Add(a, uint32(s+(K^-1)&7<<(uint(l)%32)))) = bd + (bf + base.I32_rotl(bh, int32(21))) + base.I32_rotl(ae&bk^(af&ag^ah&bp)^af&L^ag&ah&ae&L^L, int32(25))
			g = g + l
			J = J + 4
			K = K + 1
			continue
		}
		break
		break
	}
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if v != 32 {
			ai = l0 + v
			br = *(*int32)(unsafe.Add(a, uint32(ai)))
			bs = *(*int32)(unsafe.Add(a, uint32(c+128+v)))
			*(*int32)(unsafe.Add(a, uint32(ai))) = br + bs
			v = v + 4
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
func Fn4435(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aM, c, n, e, aN, y, aO, aP, R, S, aQ, f, z, aR, aS int32
	var T, U, aT, g, o, A, aU, aV, V, aW, aX, B, aY, aZ, W, a0 int32
	var a1, C, a2, a3, X, a4, a5, p, a6, Y, Z, a7, aa, q, ab, a8 int32
	var a9, ac, h, ad, ba, D, bb, ae, bc, i, af, bd, ag, ah, E, be int32
	var ai, F, aj, bf, bg, ak, bh, bi, bj, bk, al, bl, bm, bn, G, bo int32
	var bp, bq, j, br, bs, bt, r, bu, am, bv, k, bw, an, bx, by, bz int32
	var bA, ao, bB, bC, bD, bE, ap, bF, aq, bG, ar, bH, H, s, bI, as int32
	var bJ, bK, I, J, K, l, L, d, N, at, bL, au, bM, bN, bO, t int32
	var av, bP, aw, bQ, bR, ax, bS, bT, bU, ay, az, bV, bW, aA, bX, aB int32
	var bY, aC, bZ, b0, aD, aE, O, aF, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, P, Q, aG, aH, u, v, w, aI, aJ, aK, aL, cd int32
	x = 0
	aM = m.G0
	c = aM - 80
	m.G0 = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-7) <= 4294967290 {
		goto m
	}
	y = l0 + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO == 6 {
		goto n
	}
	R = 1
	m.StepsLeft = b - 1
	S = Fn9628(m, y, R)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if S == 0 {
		aG = y
		aH = R
		goto i
	}
	f = S
o:
	z = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 6 {
		goto p
	}
	T = 2
	m.StepsLeft = b - 1
	U = Fn9628(m, z, T)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if U == 0 {
		aG = z
		aH = T
		goto i
	}
	g = U
q:
	o = 9104265
	if e == 2 {
		h = o
		goto c
	}
	A = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 4 {
		goto r
	}
	V = 3
	m.StepsLeft = b - 1
	aW = Fn9635(m, A, c+76, V)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		P = A
		Q = V
		goto f
	}
s:
	if uint32(e) < 4 {
		h = o
		goto c
	}
	B = l0 + 96
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == 4 {
		goto t
	}
	W = 4
	m.StepsLeft = b - 1
	a0 = Fn9635(m, B, c+72, W)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		P = B
		Q = W
		goto f
	}
u:
	if e == 4 {
		h = o
		goto c
	}
	C = l0 + 112
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2 == 4 {
		goto v
	}
	X = 5
	m.StepsLeft = b - 1
	a4 = Fn9635(m, C, c+68, X)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = C
		Q = X
		goto f
	}
w:
	if e != 6 {
		h = o
		goto c
	}
	p = l0 + 128
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if a6 != 6 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if aa != 0 {
		q = aa
		goto j
	}
	ac = 0
y:
	h = ac + 16
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(ad-1073741824) <= 3221225472 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(D-1073741824) <= 3221225472 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(ae-1073741824) <= 3221225472 {
		goto B
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(bd) <= uint32(af) {
		goto C
	}
	ag = base.B2i32(D == ad) & base.B2i32(D == ae)
	if ag != 0 {
		goto D
	}
	ah = g
E:
	if ag != 0 {
		goto F
	}
	E = f
G:
	be = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = be
	F = ah
	aj = E
H:
	m.StepsLeft = b - 1
	Fn4257(m, c - -64, c+56, aj+16, ai, c+48)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[56]))
	if bg != 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < ak {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn4257(m, c+60, c+52, F+16, bi, c+48)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[56]))
	if bk != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < al {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	G = Fn4445(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	j = Fn4445(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if G|j < 0 {
		goto K
	}
	if G == 0 {
		goto L
	}
	if j == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	r = Fn4441(m, c+48)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < am {
		goto N
	}
	m.StepsLeft = b - 1
	k = Fn4441(m, c+48)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < an {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn22418(m, r, by, bz, c+48)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < ao {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn22418(m, k, bC, bD, c+48)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < ap {
		goto Q
	}
	m.StepsLeft = b - 1
	aq = Fn25631(m, h, c+48)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < ar {
		goto R
	}
	H = j + 1
	m.StepsLeft = b - 1
	s = Fn9584(m, H, 4, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn9584(m, H, 4, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if as != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn9523(m, s)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn21974(m, aq)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn21974(m, k)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
T:
	m.StepsLeft = b - 1
	Fn21974(m, r)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn9523(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
k:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn9523(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn9611(m, aJ, aK, 0, aL, aI)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn9610(m, 2, 6)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		aI = x
		aJ = n
		aK = x
		aL = x
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	aI = u
	aJ = 9
	aK = v
	aL = w
	goto l
i:
	u = aG
	v = aH
	w = 4
	goto e
n:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	f = aP
	goto o
p:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	g = aS
	goto q
f:
	u = P
	v = Q
	w = 0
	goto e
r:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aV
	goto s
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aZ
	goto u
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a3
	goto w
j:
	ab = 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	a9 = Fn26283(m, q+ab)
	a = m.M
	b = m.StepsLeft
	if a8 == a9 {
		ac = q
		goto y
	}
	u = p
	v = 6
	w = ab
	goto e
x:
	Y = 6
	m.StepsLeft = b - 1
	Z = Fn9628(m, p, Y)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z != 0 {
		q = Z
		goto j
	}
	u = p
	v = Y
	w = 16
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1073741823
	m.StepsLeft = b - 1
	Fn9618(m, 3, 8816049, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1073741823
	m.StepsLeft = b - 1
	Fn9618(m, 4, 8816049, c+16)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1073741823
	m.StepsLeft = b - 1
	Fn9618(m, 5, 8816049, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
C:
	ai = af
	F = g
	aj = f
	goto H
D:
	ah = f
	goto E
F:
	E = g
	goto G
I:
	*(*int32)(unsafe.Add(a, _consts[57])) = ak
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8962530)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
J:
	*(*int32)(unsafe.Add(a, _consts[57])) = al
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8962530)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs * j
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bt = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt * G
	goto b
N:
	*(*int32)(unsafe.Add(a, _consts[57])) = am
	m.StepsLeft = b - 1
	Fn4265(m, 0, 9019864)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto T
O:
	*(*int32)(unsafe.Add(a, _consts[57])) = an
	m.StepsLeft = b - 1
	Fn4265(m, 0, 9019707)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
P:
	*(*int32)(unsafe.Add(a, _consts[57])) = ao
	m.StepsLeft = b - 1
	Fn4265(m, 0, 9019815)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
Q:
	*(*int32)(unsafe.Add(a, _consts[57])) = ap
	m.StepsLeft = b - 1
	Fn4265(m, 0, 9019658)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
R:
	*(*int32)(unsafe.Add(a, _consts[57])) = ar
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8614917)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
S:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	I = H
	J = 0
	K = s
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto V
	}
	L = as
	N = s
	l = L
	d = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn22421(m, r)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn22422(m, r)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if au == -1 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + bO
	t = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn22421(m, k)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn22422(m, k)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aw == -1 {
		goto Z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ax = 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	bT = Fn24977(m, aq, bR+at<<(uint(ax)%32), au-at, bS+av<<(uint(ax)%32), aw-av)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ay = t + l
	az = 4
	bV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bV + bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aB = t + d
	bY = *(*int32)(unsafe.Add(a, uint32(aB+az)))
	aC = bX + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bT != 0 {
		goto aa
	}
	aD = 0
ab:
	aE = bZ + aD
	if aC < aE {
		goto ac
	}
	O = aE
ad:
	if aA < O {
		goto ae
	}
	aF = O
af:
	*(*int32)(unsafe.Add(a, uint32(ay+az))) = aF
	t = t + 4
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	I = I - 1
	J = J + bK
	K = K + 4
	goto U
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(d+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b2
	m.StepsLeft = b - 1
	Fn9523(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto g
Z:
	m.StepsLeft = b - 1
	Fn22424(m, k)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	L = d
	N = l
	l = L
	d = N
	goto W
aa:
	aD = b0
	goto ab
ac:
	O = aC
	goto ad
ae:
	aF = aA
	goto af
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, aF, aG, aH, aI, h, k, l, o, d, U, V, aJ, p, W int32
	var q, f, X, Y, aK, Z, z, aa, ab, ac, ad, r, ae, s, t, aL int32
	var aM, af, ag, ah, g, e, i, A, ai, u, aj, B, ak, C, al, am int32
	var an, ao, D, ap, v, aq, E, ar, F, as, at, au, av, G, aw, w int32
	var ax, H, ay, I, az, aA, aB, j, x, J, aN, aO, aP, aQ, K, aR int32
	var aS, aT, aU, aC, L, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, a4 int32
	var a5, N, a6, a7, O, a8, a9, ba, bb, P, bc, bd, Q, be, y, bf int32
	var bg, bh, R, bi, bj, bk, bl, bm, S, aD, bn, T, bo, bp, bq, br int32
	var bs, bt, bu int32
	aE = m.G0
	c = aE - 16
	m.G0 = c
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	m.StepsLeft = b - 1
	aH = Fn5590(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	h = l0
	k = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto s
	}
	if l3 == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aP = Fn5590(m, l2, c+12, c+8, 3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = 66
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(aR)
	aS = 10267
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 3
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aU
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
t:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bp
	m.StepsLeft = b - 1
	Fn5877(m, d, 3861, l2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	m.StepsLeft = b - 1
	bt = Fn5590(m, l2, c+12, c+8, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		h = i
		k = e
		goto f
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	h = i
	k = e
	goto f
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf != 128 {
		goto u
	}
	m.StepsLeft = b - 1
	bk = Fn5590(m, l2, c+12, c+8, e+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = bm
v:
	aD = 8
	bn = y<<(uint(aD)%32) | int32(uint32(y&65280)>>(uint(aD)%32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bn)
	T = S + 2
	goto g
k:
	if uint32(n) <= 127 {
		goto w
	}
	if uint32(n-161) <= 62 {
		goto x
	}
	if 32382 < uint32(n) {
		goto t
	}
	y = n
	goto h
l:
	if d != 0 {
		goto y
	}
	L = 0
z:
	if L|base.B2i32(d == 0) != 0 {
		n = L
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aW
	m.StepsLeft = b - 1
	Fn5877(m, d, 3861, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn5590(m, l2, c+12, c+8, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		h = i
		k = e
		goto f
	}
	goto b
s:
	l = k - 1
	o = h + 4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) <= 1119 {
		goto A
	}
	U = d << 1
	if uint32(d+-8192) <= 4351 {
		p = U + 22272976
		goto i
	}
	if uint32(d-19968) <= 20991 {
		p = U + 22258128
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(d) < uint32(V) {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(aJ) <= uint32(d) {
		goto m
	}
	p = (d-V)<<1 + 22340048
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if W != 0 {
		q = W
		goto n
	}
m:
	switch d - 65504 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	if d == 165 {
		goto E
	}
	if d != 8741 {
		goto F
	}
	f = 8514
c:
	if base.B2i32(l == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		r = f
		goto o
	}
	X = f
	Y = 0
G:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK != 8419 {
		g = X
		e = l
		i = o
		goto e
	}
	if d == 48 {
		goto H
	}
	Z = d + 10101
I:
	if Y != 0 {
		goto J
	}
	z = Z
K:
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(z&aa, ab)
	ad = 8
	g = ac<<(uint(ad)%32) + (z-ac*ab+2849)&aa
	e = k - 2
	i = h + ad
e:
	if d == 169 {
		goto L
	}
	if d == 174 {
		goto M
	}
	if uint32(d-8194) <= 4759 {
		goto N
	}
	if uint32(d-126980) <= 1724 {
		goto O
	}
	if 1565 < uint32(d-1042477) {
		j = g
		goto d
	}
	av = d - 983040
	G = 14
	aw = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aw
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= w {
		goto R
	}
	ax = w + (G - 1)
	H = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[60]))))
	if av < ay {
		goto S
	}
	if uint32(av) <= uint32(ay) {
		I = H
		goto p
	}
	w = H + 1
	goto Q
o:
	if base.B2i32(l == 0)|base.B2i32(18 < uint32(d-127464)) != 0 {
		g = r
		e = l
		i = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(ae-127463) {
		g = r
		e = l
		i = o
		goto e
	}
	s = 22610992
	t = -40
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		g = r
		e = l
		i = o
		goto e
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aL+127397 == d {
		goto U
	}
V:
	s = s + 2
	t = t + 4
	goto T
W:
	if l == 0 {
		r = q
		goto o
	}
	X = q
	Y = 1
	goto G
n:
	if d == 35 {
		goto W
	}
	f = q
	goto c
A:
	p = d<<1 + 22287120
	goto i
D:
	f = 8780
	goto c
C:
	f = 8562
	goto c
B:
	f = 8561
	goto c
E:
	f = 8559
	goto c
X:
	f = 8541
	goto c
F:
	if d == 65293 {
		goto X
	}
	if d != 65340 {
		q = 0
		goto n
	}
	f = 8512
	goto c
H:
	Z = 10288
	goto I
J:
	z = 9660
	goto K
Y:
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	ag = 94
	ah = base.I32_div_u_s(af, ag)
	g = af - ah*ag + ah<<8 + 2849
	e = k - 2
	i = h + 8
	goto e
U:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if ae == aM+127397 {
		goto Y
	}
	goto V
L:
	y = 30549
	goto h
M:
	y = 30550
	goto h
d:
	if 4294925919 < uint32(j-41377) {
		n = j
		goto k
	}
	x = 11553
	J = 22340512
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 11647 {
		goto aa
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if d == aN {
		aC = x
		goto l
	}
	x = x + 1
	J = J + 2
	goto Z
N:
	A = 112
	ai = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ai
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= u {
		goto ad
	}
	aj = u + (A - 1)
	B = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[62]))))
	if d < ak {
		goto ae
	}
	if uint32(d) <= uint32(ak) {
		C = B
		goto q
	}
	u = B + 1
	goto ac
af:
	if C < 0 {
		j = g
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[63]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = an<<8 + (al-an*am+2849)&65535
	goto d
q:
	goto af
ad:
	C = -1
	goto q
ae:
	A = B
	ai = u
	goto ab
O:
	ao = d - 65536
	D = 508
	ap = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ap
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D <= v {
		goto ai
	}
	aq = v + (D - 1)
	E = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[64]))))
	if ao < ar {
		goto aj
	}
	if uint32(ao) <= uint32(ar) {
		F = E
		goto r
	}
	v = E + 1
	goto ah
ak:
	if F < 0 {
		j = g
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[65]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = au<<8 + (as-au*at+2849)&65535
	goto d
r:
	goto ak
ai:
	F = -1
	goto r
aj:
	D = E
	ap = v
	goto ag
al:
	if I < 0 {
		j = g
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[66]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = aB<<8 + (az-aB*aA+2849)&65535
	goto d
p:
	goto al
R:
	I = -1
	goto p
S:
	G = H
	aw = w
	goto P
aa:
	aC = 0
	goto l
y:
	L = aC
	goto z
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	a4 = Fn5590(m, l2, c+12, c+8, e+4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = 66
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(a6)
	a7 = 10267
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	O = N + 3
an:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(n)
	T = O + 1
	goto g
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a3
	goto an
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 32 {
		goto ao
	}
	m.StepsLeft = b - 1
	ba = Fn5590(m, l2, c+12, c+8, e+4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = 73
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(bc)
	bd = 10267
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 32
	Q = P + 3
ap:
	be = n & 127
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(be)
	T = Q + 1
	goto g
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = a9
	goto ap
u:
	m.StepsLeft = b - 1
	bg = Fn5590(m, l2, c+12, c+8, e+5)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = 66
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(bi)
	bj = 9243
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 128
	S = R + 3
	goto v
}
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn5590(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 22287120
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 22272976
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 22258128
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 22340048
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 22340512
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8194) <= 4759 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 1565 < uint32(c-1042477) {
		goto d
	}
	av = c - 983040
	H = 14
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[60]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 22341040
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn5590(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn5877(m, c, 3870, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn5590(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10101
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (A - ag*af + ag<<8 + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10288
	goto ad
ae:
	A = 9660
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 22610992
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn5877(m, c, 3870, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn5877(m, c, 3870, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn5590(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36181
	goto c
H:
	j = f
	i = e
	h = 36182
	goto c
I:
	B = 112
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[62]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[63]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 508
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[64]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[65]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[66]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn5590(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 22287120
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 22272976
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 22258128
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 22340048
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 22340512
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8482) <= 4471 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 2488 < uint32(c-1041605) {
		goto d
	}
	av = c - 983040
	H = 15
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[67]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 22341040
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn5590(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn5877(m, c, 3871, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn5590(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10226
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (ag<<8 | (A - ag*af) + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10284
	goto ad
ae:
	A = 10263
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 22610992
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn5877(m, c, 3871, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn5877(m, c, 3871, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn5590(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36464
	goto c
H:
	j = f
	i = e
	h = 36465
	goto c
I:
	B = 70
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[69]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[70]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 387
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[71]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[72]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[73]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn6423(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, g, bv, bw, c, bx, w, aw, by, ax, bz, j, x, y, k int32
	var ay, bA, az, aA, bB, aB, l, n, z, o, A, bC, bD, bE, aC, B int32
	var d, C, bF, D, bG, E, bH, bI, bJ, aD, F, bK, bL, aE, G, bM int32
	var bN, p, H, e, I, aF, bO, bP, bQ, q, aG, h, aH, bR, J, aI int32
	var K, bS, L, bT, bU, aJ, bV, aK, aL, aM, bW, bX, N, bY, O, bZ int32
	var P, b0, b1, b2, Q, aN, b3, b4, b5, b6, R, b7, S, b8, T, b9 int32
	var ca, cb, U, aO, cc, cd, aP, r, V, aQ, aR, ce, W, cf, cg, s int32
	var aS, X, aT, aU, ch, Y, t, Z, aV, aa, ci, ab, cj, ck, aW, cl int32
	var aX, aY, aZ, cm, ac, a0, ad, cn, ae, co, cp, a1, cq, a2, a3, a4 int32
	var cr, cs, a5, af, ct, ag, cu, ah, cv, cw, cx, ai, a6, cy, cz, cA int32
	var aj, a7, ak, cB, al, cC, cD, a8, cE, a9, ba, bb, bc, cF, cG, cH int32
	var bd, u, am, be, an, cI, ao, cJ, cK, bf, cL, bg, bh, bi, bj, cM int32
	var ap, cN, aq, cO, ar, cP, cQ, cR, as, bk, cS, cT, bl, f, cU, v int32
	var at, bm, au, cV, av, cW, cX, bn, cY, bo, bp, bq, br, cZ, bs, c0 int32
	var bt, c1 int32
	_, _, _, _, _, _, _, _, _, _, _ = bH, bT, b0, b9, cj, co, cv, cC, cJ, cP, cW
	i = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn11967(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx - 7 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	bl = 9104265
	m.StepsLeft = b - 1
	f = Fn9778(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != 0 {
		goto f
	}
	av = v
g:
	m.StepsLeft = b - 1
	cW = Fn11962(m, l0, av, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = av
	bp = bn
	bq = cY
h:
	if v != 0 {
		goto i
	}
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto c
	}
	if bs&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = a7 + 7
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cB) {
		a9 = aj
		ba = ak
		bb = a7
		goto m
	}
	al = ak
n:
	m.StepsLeft = b - 1
	cC = Fn11962(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = al
	bb = cE
m:
	bc = a9 + bb
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cF
	cG = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto o
	}
	ao = u
p:
	m.StepsLeft = b - 1
	cJ = Fn11962(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ao
	bh = bf
	bi = cL
q:
	if u != 0 {
		goto r
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cN + 1
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(cO) {
		as = aq
		bk = ap
		goto u
	}
	ar = aq
v:
	m.StepsLeft = b - 1
	cP = Fn11962(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bk = cR
u:
	cS = 41
	*(*uint8)(unsafe.Add(a, uint32(as+bk+15))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = as
	goto c
d:
	w = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == 0 {
		d = w
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by&4 != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = bB * 24
	n = aB + 20
	z = aB
	o = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = base.B2i32(l == 0)
	if l == 0 {
		d = A
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bC != 0 {
		goto y
	}
	aC = o
z:
	B = 24
	l = l - B
	n = n + B
	z = z + B
	o = aC
	goto x
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto A
	}
	E = w
B:
	m.StepsLeft = b - 1
	bH = Fn11962(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bJ
	F = E
C:
	bK = 91
	*(*uint8)(unsafe.Add(a, uint32(aD+F+15))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = F
	aE = g + 31
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	p = 0
	H = 1
	e = bN
	I = bM
	aF = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ct + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(cu) {
		ai = ag
		a6 = af
		goto G
	}
	ah = ag
H:
	m.StepsLeft = b - 1
	cv = Fn11962(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah
	a6 = cx
G:
	cy = 93
	*(*uint8)(unsafe.Add(a, uint32(ai+a6+15))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ai
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == ax {
		d = w
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ax << 4
	x = bz
	y = i
	k = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(j == 0)
	if j == 0 {
		d = ay
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bA != 0 {
		goto J
	}
	az = k
K:
	aA = 16
	j = j - aA
	x = x + aA
	y = y + 1
	k = az
	goto I
J:
	if y != k {
		d = ay
		goto b
	}
	az = k + 1
	goto K
y:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD != 0 {
		d = A
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if bE != o {
		d = A
		goto b
	}
	aC = o + 1
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bG) {
		aD = C
		F = D
		goto C
	}
	E = D
	goto B
E:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bO&4 != 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = bQ
	aG = p
	h = bP
	aH = e + 24
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR != 0 {
		goto N
	}
	a5 = H
O:
	p = aG
	H = a5
	e = aH
	I = I - 1
	aF = h
	goto D
L:
	q = p
	aG = p + 1
	h = aF
	aH = e + 16
	goto M
N:
	if H&1 == 0 {
		goto P
	}
Q:
	if d == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn6423(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a5 = 0
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aI + 2
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bS) {
		aK = J
		aL = K
		aM = aI
		goto U
	}
	L = K
V:
	m.StepsLeft = b - 1
	bT = Fn11962(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = bV
U:
	bW = 8236
	*(*uint16)(unsafe.Add(a, uint32(aK+aM)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aL
	goto Q
T:
	L = 2
	goto V
R:
	if h != 0 {
		goto W
	}
	if q < 0 {
		goto X
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cg)
	s = q
	aS = aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aS - 1
	aT = 10
	aU = base.I32_div_u_s(s, aT)
	ch = s - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ch)
	if 9 < uint32(s) {
		s = aU
		aS = X
		goto Y
	}
	Y = X
Z:
	t = aE - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto aa
	}
	ab = t
ab:
	m.StepsLeft = b - 1
	cj = Fn11962(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = ab
	aY = aW
	aZ = cl
ac:
	if t != 0 {
		goto ad
	}
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = aX
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = a0 + 4
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cn) {
		a2 = ac
		a3 = ad
		a4 = a0
		goto ah
	}
	ae = ad
ai:
	m.StepsLeft = b - 1
	co = Fn11962(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ae
	a4 = cq
ah:
	*(*int32)(unsafe.Add(a, uint32(a2+a4)+16)) = 540949792
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a3
	goto S
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bZ) {
		Q = O
		aN = N
		goto ak
	}
	P = O
al:
	m.StepsLeft = b - 1
	b0 = Fn11962(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aN = b2
ak:
	b3 = 39
	*(*uint8)(unsafe.Add(a, uint32(Q+aN+15))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn11963(m, l0, h+16, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(b8) {
		U = S
		aO = R
		goto an
	}
	T = S
ao:
	m.StepsLeft = b - 1
	b9 = Fn11962(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aO = cb
an:
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(U+aO+15))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = U
	goto af
aj:
	P = 1
	goto al
am:
	T = 1
	goto ao
X:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aP)
	r = aP - q
	V = g + 30
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 10
	aR = base.I32_div_u_s(r, aQ)
	ce = r - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ce)
	W = V - 1
	if 9 < uint32(r) {
		r = aR
		V = W
		goto ap
	}
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cf)
	Y = W
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aV + t
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ci) {
		aX = aa
		aY = Z
		aZ = aV
		goto ac
	}
	ab = aa
	goto ab
ad:
	base.MemoryCopy(m, aY+aZ+16, Y, t)
	goto ae
ag:
	ae = 4
	goto ai
F:
	ah = 1
	goto H
l:
	al = 7
	goto n
o:
	be = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = be + u
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cI) {
		bg = an
		bh = am
		bi = be
		goto q
	}
	ao = an
	goto p
r:
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bd+bj, u)
	goto s
t:
	ar = 1
	goto v
f:
	bm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bm + v
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(cV) {
		bo = au
		bp = at
		bq = bm
		goto h
	}
	av = au
	goto g
i:
	br = 16
	base.MemoryCopy(m, bp+bq+br, f+br, v)
	goto j
k:
	m.StepsLeft = b - 1
	Fn26296(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn7585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, i, ar, bw, bx, as, L, by, f, bz, at, au, bA, av, N int32
	var bB, bC, bD, bE, aw, w, bF, j, bG, O, P, ax, x, bH, ay, az int32
	var bI, aA, Q, bJ, bK, bL, bM, aB, y, bN, bO, bP, bQ, p, R, S int32
	var T, aC, z, bR, aD, aE, bS, aF, U, bT, bU, bV, bW, aG, A, bX int32
	var aH, bY, aI, bZ, d, B, V, q, r, b0, b1, b2, aJ, b3, aK, aL int32
	var b4, aM, W, b5, b6, b7, b8, aN, C, b9, X, ca, cb, cc, s, Y int32
	var aO, aP, aQ, cd, ce, e, D, Z, cf, aa, ab, ac, aR, aS, aT, ad int32
	var aU, ae, cg, ch, aV, ci, cj, ck, aW, cl, cm, cn, aX, co, af, cp int32
	var aY, cq, aZ, k, E, cr, a0, a1, cs, a2, ag, ct, cu, cv, cw, a3 int32
	var F, cx, cy, cz, a4, cA, cB, a5, cC, G, ah, cD, cE, cF, t, ai int32
	var a6, a7, cG, cH, n, a8, cI, cJ, cK, cL, a9, cM, cN, cO, cP, cQ int32
	var aj, cR, cS, ba, bb, H, g, ak, bc, cT, cU, cV, I, bd, be, bf int32
	var bg, bh, cW, cX, cY, o, h, bi, cZ, c0, al, am, c1, bj, an, bk int32
	var J, K, c2, bl, c3, c4, bm, ao, bn, ap, bo, bp, c5, c6, c7, c8 int32
	var l, c9, da, u, bq, aq, db, br, dc, bs, bt, dd, de, bu, df int32
	var v, dg int64
	_, _ = cI, cZ
	bv = m.G0
	c = bv - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto C
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bx&8 == 0 {
		goto D
	}
	as = 10
E:
	L = 0
	m.StepsLeft = b - 1
	Fn9611(m, as, i, L, L, L)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
D:
	f = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch bG {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	k = l0 - -64
	E = 1
	v = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != i {
		goto J
	}
	if v == 0 {
		goto K
	}
	if 33554432 <= uint64(v) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	a5 = 0
	m.StepsLeft = b - 1
	Fn11433(m, c+116, base.I32_wrap_i64(v), a5, a5)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != i {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	m.StepsLeft = b - 1
	cP = Fn11437(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ba = 0
	bb = ba
	H = ba
	g = cS
	ak = cR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 116
	if ak != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn11494(m, c+116)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
C:
	ar = 1
	m.StepsLeft = b - 1
	Fn9610(m, ar, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		as = ar
		goto E
	}
a:
	m.StepsLeft = b
	return
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 10 {
		goto Q
	}
	av = f
	N = at
R:
	switch N {
	case 0:
		aw = 8631063
		goto n
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	bE = Fn9606(m, N)
	a = m.M
	b = m.StepsLeft
	w = bE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8609020, c+80)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	N = bA
	goto R
n:
	w = aw
	goto g
T:
	aw = 8679681
	goto n
S:
	w = 8694079
	goto g
U:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	w = bD + 16
	goto g
H:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = bP
	R = bQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aH == 6 {
		goto X
	}
	if aH != 0 {
		goto Y
	}
	p = p + (bO<<1&8 ^ 24)
	R = R - 1
	goto V
G:
	O = 1
	P = f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == i {
		goto aa
	}
	ax = O + 1
	x = P + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P+24))))
	if bH == 7 {
		O = ax
		P = x
		goto Z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ay == 10 {
		goto ab
	}
	aA = x
	Q = ay
ac:
	switch Q {
	case 0:
		aB = 8631063
		goto o
	default:
	case 2:
		goto ad
	case 3:
		goto ae
	case 8:
		goto af
	}
	m.StepsLeft = b - 1
	bM = Fn9606(m, Q)
	a = m.M
	b = m.StepsLeft
	y = bM
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	m.StepsLeft = b - 1
	Fn9617(m, ax, 8609020, c+32)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto b
ab:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	Q = bI
	goto ac
o:
	y = aB
	goto h
ae:
	aB = 8679681
	goto o
ad:
	y = 8694079
	goto h
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y = bL + 16
	goto h
p:
	V = 0
	q = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != i {
		goto ah
	}
	if d == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cm&64 != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
i:
	if V != 0 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if aY&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cq + 1
	goto b
Y:
	m.StepsLeft = b - 1
	aI = Fn11866(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = aI
	B = aI
	goto p
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	d = 0
	B = bY
	goto p
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto b
W:
	S = 1
	T = f
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == i {
		goto aj
	}
	aC = S + 1
	z = T + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T+24))))
	if bR == 7 {
		S = aC
		T = z
		goto ak
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD == 10 {
		goto al
	}
	aF = z
	U = aD
am:
	switch U {
	case 0:
		aG = 8631063
		goto q
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	bW = Fn9606(m, U)
	a = m.M
	b = m.StepsLeft
	A = bW
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn9617(m, aC, 8609020, c+48)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
al:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	aF = aE + 8
	U = bS
	goto am
q:
	A = aG
	goto j
ao:
	aG = 8679681
	goto q
an:
	A = 8694079
	goto j
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	A = bV + 16
	goto j
r:
	V = aZ
	q = q + 1
	goto ag
c:
	aZ = 1
	goto r
ah:
	r = f + q<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b0 != 7 {
		goto aq
	}
	if V != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	s = cb
	Y = cc
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if Y == aO {
		aZ = aO
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP != 6 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	e = 0
	D = ce
at:
	if B != D {
		goto au
	}
av:
	if e == 0 {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cg&64 != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		goto k
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b1&64 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aK == 10 {
		goto aw
	}
	aM = r
	W = aK
ax:
	switch W {
	case 0:
		aN = 8631063
		goto s
	default:
	case 2:
		goto ay
	case 3:
		goto az
	case 8:
		goto aA
	}
	m.StepsLeft = b - 1
	b8 = Fn9606(m, W)
	a = m.M
	b = m.StepsLeft
	C = b8
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	m.StepsLeft = b - 1
	Fn9617(m, q+1, 8609020, c - -64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	aM = aL + 8
	W = b4
	goto ax
s:
	C = aN
	goto l
az:
	aN = 8679681
	goto s
ay:
	C = 8694079
	goto l
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C = b7 + 16
	goto l
d:
	s = s + (ca<<1&8 ^ 24)
	Y = Y - 1
	goto ar
t:
	if e == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cj&64 != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = ck - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
as:
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn11866(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aQ
	D = aQ
	goto at
au:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if Z != cf {
		goto t
	}
	aa = 0
	if Z == aa {
		ae = aa
		goto u
	}
	ab = B + 16
	ac = D + 16
	aR = Z
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == aT {
		goto aC
	}
	ae = aS - aT
u:
	if ae != 0 {
		goto t
	}
	goto av
aC:
	ad = 1
	aU = aR - ad
	if aU != 0 {
		ab = ab + ad
		ac = ac + ad
		aR = aU
		goto aB
	}
	ae = aa
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto b
J:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cr == 7 {
		cy = *(*int32)(unsafe.Add(a, uint32(k)))
		dg = int64(*(*uint32)(unsafe.Add(a, uint32(cy)+24)))
		k = k + 16
		E = E + 1
		v = v + dg
		goto I
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 10 {
		goto aD
	}
	a2 = k
	ag = a0
aE:
	switch ag {
	case 0:
		a3 = 8631063
		goto v
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	case 8:
		goto aH
	}
	m.StepsLeft = b - 1
	cw = Fn9606(m, ag)
	a = m.M
	b = m.StepsLeft
	F = cw
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	Fn9617(m, E+1, 8609020, c+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	ag = cs
	goto aE
v:
	F = a3
	goto m
aG:
	a3 = 8679681
	goto v
aF:
	F = 8694079
	goto m
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	F = cv + 16
	goto m
K:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if a4&65280 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554432
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8422006, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
N:
	ah = *(*int32)(unsafe.Add(a, uint32(f+G<<4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	t = cE
	ai = cF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aJ
	}
	G = G + 1
	goto M
e:
	t = t + (cD<<1&8 ^ 24)
	ai = ai - 1
	goto aI
w:
	m.StepsLeft = b - 1
	cI = Fn11465(m, c+116, a8, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto e
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	n = 0
	a8 = cH
	goto w
aJ:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a6 == 6 {
		goto aK
	}
	if a6 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn11866(m, t)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = a7
	a8 = a7
	goto w
f:
	bb = I
	H = bd
	g = bf
	ak = ak - 1
	goto O
x:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi == 0 {
		goto aL
	}
	al = bi
aM:
	am = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am+(c1|al)<<2)))
	if bj == -1 {
		goto y
	}
	an = bj + am
	bk = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bk == h {
		ap = an
		goto z
	}
	J = an
	K = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(c2 != al) != 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bl != c3 {
		goto A
	}
	m.StepsLeft = b - 1
	c4 = Fn26270(m, K+16, h+16, bl)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		ap = J
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == -1 {
		goto y
	}
	ao = bm + am
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bn != h {
		J = ao
		K = bn
		goto aN
	}
	ap = ao
z:
	bo = ap
aO:
	if bo == 0 {
		goto aP
	}
aQ:
	if o == 0 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dd&64 != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = de - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9523(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto f
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	h = cY
	goto x
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cT&4 != 0 {
		goto aS
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = cU
	bd = H
	be = cV
	bf = g + 24
aT:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bg == 6 {
		goto aR
	}
	if bg == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn11866(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	o = bh
	h = bh
	goto x
aS:
	I = bb
	bd = H + 1
	be = H
	bf = g + 16
	goto aT
aL:
	m.StepsLeft = b - 1
	cZ = Fn11993(m, h)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = c0
	goto aM
y:
	bo = 0
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	c7 = Fn11481(m, bp, be, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	l = c7
aV:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if c9 == 0 {
		goto B
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(da != 10)|base.B2i32(bq != 1) == 0 {
		goto aW
	}
	bs = bq
	bt = u
aX:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
B:
	goto aQ
aU:
	m.StepsLeft = b - 1
	c5 = Fn11468(m, bp, I, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	l = c5
	goto aV
aW:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if br&65280 == 0 {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = dc
	bt = aq
	goto aX
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(af)%32)))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = 4
	aC = i + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32((by<<(uint(F)%32)|int32(uint32(bz)>>(uint(F)%32)))&aD)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = i + af
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32((bB<<(uint(af)%32)|int32(uint32(bC)>>6))&aD)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[76]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(al)%32)))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	B = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32((aX<<(uint(B)%32)|int32(uint32(aY)>>(uint(B)%32)))&255)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	a1 = 61
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0<<(uint(al)%32)&252)+uint32(_consts[76]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>2))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aR = 15677
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aR)
	H = 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ<<(uint(H)%32)&240)+uint32(_consts[76]))))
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
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aq)%32)))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ar = 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	as = 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32((bl<<(uint(ar)%32)|int32(uint32(bm)>>(uint(ar)%32)))&as)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32((bo<<(uint(aq)%32)|int32(uint32(bp)>>6))&as)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[76]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ad)%32)))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	an = 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32((a9<<(uint(an)%32)|int32(uint32(ba)>>(uint(an)%32)))&ao)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32((bc<<(uint(ad)%32)|int32(uint32(bd)>>6))&ao)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[76]))))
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
func Fn11889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, L, W, aS, X, k, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var Z, a0, a1, E, a2, aa, a3, y, F, g, a4, ab, ac, a5, N, a6 int32
	var v, a7, a8, a9, ba, bb, ad, bc, bd, ae, be, af, bf, bg, ag, bh int32
	var O, c, d, G, e, f, w, bi, bj, p, bk, ah, bl, ai, bm, aj int32
	var bn, ak, al, bo, bp, am, an, bq, z, br, bs, q, bt, ao, bu, ap int32
	var bv, aq, bw, ar, as, bx, by, at, au, bz, P, Q, av, bA, aw, bB int32
	var bC, bD, ax, bE, ay, bF, r, bG, bH, s, bI, az, bJ, aA, bK, aB int32
	var bL, aC, aD, bM, bN, aE, bO, A, bP, bQ, x, bR, bS, aF, aG, bT int32
	var bU, B, aH, bV, bW, aI, bX, i, bY, aJ, bZ, t, b0, aK, b1, aL int32
	var b2, aM, b3, aN, aO, b4, h, j, l, n, b5, aP, b6, H, I, R int32
	var S, J, K, b7, b8, aQ, b9, o, C, T, ca, cb, aR, cc, u int32
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 6 {
	case 0:
		goto z
	default:
		X = U
		k = l1
	case 4:
		goto A
	}
B:
	if X != 8 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if Y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aV = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto f
	}
j:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return u
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(-25-z) < uint32(w) {
		goto E
	}
	r = w + z
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0 == G {
		goto F
	}
	m.StepsLeft = b - 1
	i = Fn9571(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if w != 0 {
		goto G
	}
H:
	if l0 != l1 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL == 26 {
		goto J
	}
	aN = t
	aO = aL
K:
	if aO&-1008 != 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn11377(m, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b5 | Q&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aP = h + 16
	if z != 0 {
		goto L
	}
M:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+r))) = uint8(b6)
	H = j
	I = l
	R = n
q:
	if R == 0 {
		o = H
		C = I
		goto g
	}
	J = H
	K = I
N:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		o = J
		C = K
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		o = J
		C = K
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = J
	C = K
g:
	if C == 0 {
		goto j
	}
	T = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ca&64 != 0 {
		u = T
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = cb - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		u = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = T
	goto b
m:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch a4 - 6 {
	case 0:
		N = l2
		goto r
	default:
		v = l2
	case 4:
		goto O
	}
P:
	if F != 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bc = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, y, v)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto j
	}
t:
	m.StepsLeft = b - 1
	ae = Fn11862(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		goto Q
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
R:
	y = k
	F = aa
	g = E
	goto m
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1
	F = D
	g = a3
	goto m
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = V + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if W != 6 {
		X = W
		k = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	y = L
	F = D
	g = aS
	goto m
f:
	m.StepsLeft = b - 1
	E = Fn11862(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E == 0 {
		goto S
	}
	aa = 1
	if base.B2i32(l0 != k)|base.B2i32(l2 != k) != 0 {
		goto R
	}
	O = l2
	c = E
	d = E
	G = l2
	e = D
	f = aa
	goto l
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 8 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if Z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto j
	}
	goto f
a:
	m.StepsLeft = b
	return 0
S:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	c = a6
	d = g
	G = y
	e = D
	f = F
	goto l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a5 != 6 {
		v = ac
		goto P
	}
	N = ac
	goto r
Q:
	af = 1
	O = v
	c = ae
	d = g
	G = y
	e = af
	f = af
	goto l
n:
	S = 0
	if f == S {
		u = S
		goto b
	}
	J = c
	K = S
	goto N
C:
	if l0 == O {
		goto T
	}
U:
	if l0 != l1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bk - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 26 {
		goto W
	}
	ak = p
	al = ai
X:
	if al&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11377(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = bp & 64
	if e != 0 {
		goto Y
	}
	if am != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto n
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12032(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bm&2 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = bn
	goto X
Y:
	if am != 0 {
		goto aa
	}
	an = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	goto n
aa:
	an = 6
	goto ab
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto n
D:
	if l0 == G {
		goto ac
	}
ad:
	if l0 != l1 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ap == 26 {
		goto af
	}
	ar = q
	as = ap
ag:
	if as&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11377(m, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = by & 64
	if at != 0 {
		goto ah
	}
	au = 262
ai:
	if f != 0 {
		P = au
		goto v
	}
	if at != 0 {
		P = 6
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	P = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	o = c
	C = e
	goto g
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn12032(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bv&2 == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = aq
	as = bw
	goto ag
ah:
	au = 6
	goto ai
E:
	av = 0
	if f&base.B2i32(Q&64 == av) == av {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if e == 0 {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bC&64 != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	ay = 0
	m.StepsLeft = b - 1
	Fn12108(m, ay, 8417448, ay)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
h:
	h = B
	j = B
	l = 0
	n = aH
	goto c
F:
	if f != 0 {
		goto aj
	}
	aE = Q
ak:
	if aE&64 != 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	A = Fn9576(m, d, 1, r, 24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bQ & -513
	B = A
y:
	aH = 0
	if c != d {
		h = B
		j = c
		l = e
		n = aH
		goto c
	}
	if e == 0 {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn9571(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = bS + 1
	if aF != 0 {
		goto al
	}
am:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		B = x
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU - 1
	B = x
	goto y
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	az = bI - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az == 0 {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aA == 26 {
		goto ao
	}
	aC = s
	aD = aA
ap:
	if aD&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11377(m, aC)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = bN
	goto ak
an:
	m.StepsLeft = b - 1
	Fn12032(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if bK&2 == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = aB
	aD = bL
	goto ap
al:
	aG = 16
	base.MemoryCopy(m, x+aG, d+aG, aF)
	goto am
G:
	aJ = 16
	base.MemoryCopy(m, i+aJ, d+aJ, w)
	goto H
I:
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
	goto c
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if b2&2 == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = b3
	goto K
L:
	base.MemoryCopy(m, aP+w, j+16, z)
	goto M
}
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, y, e, i, ah, n, o, p, ai, z, A, B, aj, f int32
	var ak, al, am, an, ao, C, D, E, g, q, F, ap, aq, G, r, j int32
	var k, ar, as, H, I, at, J, K, h, L, au, av, aw, ax, N, s int32
	var ay, O, az, aA, P, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, aK int32
	var aL, aM, aN, R, aO, aP, t, aQ, aR, S, aS, aT, T, aU, U, V int32
	var aV, W, aW, X, u, v, Y, Z, aX, aY, w, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var x, aa, bk, ab, bl, bm int32
	var l, bn, bo, ac, bp, ad, ae, af, bq, br, bs int64
	_, _, _, _, _, _ = ai, aQ, aS, aX, aZ, a0
	d = 0
	l = 0
	ag = m.G0
	c = ag - 112
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	if y != 0 {
		goto n
	}
	e = l0 & 30719
	i = l0 & 4437
	if i == 0 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	if o != 0 {
		goto p
	}
	if n&1 == 0 {
		j = d
		k = d
		goto e
	}
h:
	m.StepsLeft = b - 1
	f = Fn9545(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if al&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if an&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	E = D + 1
	g = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(g) < uint32(E) {
		goto u
	}
	G = C
	r = D
v:
	*(*int32)(unsafe.Add(a, uint32(G+r<<2))) = f
	*(*int32)(unsafe.Add(a, _consts[79])) = E
	if i == 0 {
		goto c
	}
	j = r
	k = g
e:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ar == 1 {
		goto w
	}
x:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = H
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	if I == H {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	if at == 2 {
		goto i
	}
	if i == 0 {
		goto b
	}
	J = 75658104
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == K {
		s = K
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 0 {
		goto z
	}
A:
	J = h + 32
	goto y
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = y + 1
	goto c
o:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ah != 0 {
		goto h
	}
	j = d
	k = d
	goto e
p:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = p
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(p)
	ai = 75658288
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = p
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	Fn12098(m, o, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = B
	*(*int32)(unsafe.Add(a, _consts[81])) = A
	*(*int32)(unsafe.Add(a, _consts[79])) = o
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[84])) = z
	if n&1 != 0 {
		goto h
	}
	j = z
	k = A
	goto e
a:
	m.StepsLeft = b
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
	goto t
u:
	if g != 0 {
		goto B
	}
	q = 2
C:
	m.StepsLeft = b - 1
	F = Fn9572(m, C, q<<2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = q
	*(*int32)(unsafe.Add(a, _consts[80])) = F
	aq = *(*int32)(unsafe.Add(a, _consts[79]))
	G = F
	r = aq
	goto v
B:
	q = int32(uint32(g)>>1) + g
	goto C
w:
	m.StepsLeft = b - 1
	Fn12033(m, 75658056)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
b:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aD == 1 {
		goto D
	}
E:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	if aG&e == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, _consts[87]))
	if aH == 0 {
		goto F
	}
k:
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	if e != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	if x == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aa == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+24)))
	if bl != 73 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bm == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[89])) = 255
	goto c
i:
	if i == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if az&1 == 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aA&1 == 0 {
		goto b
	}
	P = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	m.StepsLeft = b - 1
	Fn9894(m, 75658056, P, aB<<1&2, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn10150(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = O
	if s == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto b
G:
	av = *(*int32)(unsafe.Add(a, _consts[92]))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+24)))
	if ax == 149 {
		goto H
	}
	N = 0
I:
	s = N
	goto j
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if au != 1 {
		goto G
	}
	goto A
H:
	N = av
	goto I
D:
	m.StepsLeft = b - 1
	Fn11826(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	if base.I32_popcnt(e) != 1 {
		goto l
	}
	Q = base.I32_ctz(e)
	if base.B2i32(7 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&245 == 0) != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aM&64 == 0 {
		goto J
	}
	R = 6
K:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	if l1 == 0 {
		t = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aO&64 != 0 {
		t = 6
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	t = 262
m:
	aQ = 75658304
	aR = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	bn = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	S = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if S != 1 {
		goto L
	}
	aS = 75657360
	aT = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	T = *(*int32)(unsafe.Add(a, _consts[96]))
	if T != 0 {
		goto M
	}
	U = d
	ac = l
N:
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	if V != 0 {
		goto O
	}
	W = d
	ad = l
P:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aW)
	X = aT
	u = V
	v = T
	Y = U
	Z = W
	ae = ac
	af = ad
Q:
	aX = 75659036
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(w)
	aZ = 75659040
	bq = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	a0 = 75659048
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	m.StepsLeft = b - 1
	a2 = Fn10203(m, w, c+16, c+32, 4, c+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(aY)
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[79])) = br
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[80])) = a4
	if a2 == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	if S != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn12033(m, c+80)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, c - -64)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bh == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn12033(m, c+16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	R = 262
	goto K
L:
	X = 0
	u = j
	v = k
	Y = d
	Z = d
	ae = l
	af = l
	goto Q
M:
	bo = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[100]))
	U = aU
	ac = bo
	goto N
O:
	bp = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	*(*int64)(unsafe.Add(a, _consts[97])) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[103]))
	W = aV
	ad = bp
	goto P
R:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	switch a5 {
	case 0:
		goto g
	default:
	case 2:
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn12033(m, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
V:
	a6 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, _consts[95])) = X
	if v != 0 {
		goto X
	}
Y:
	if u != 0 {
		goto Z
	}
aa:
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(be)
	goto T
X:
	m.StepsLeft = b - 1
	Fn11977(m, 75657344)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[98])) = ae
	*(*int32)(unsafe.Add(a, _consts[96])) = v
	*(*int32)(unsafe.Add(a, _consts[100])) = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn11977(m, 75657636)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[101])) = af
	*(*int32)(unsafe.Add(a, _consts[97])) = u
	*(*int32)(unsafe.Add(a, _consts[103])) = Z
	goto aa
U:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, _consts[86])) = bi
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[93])) = bs
	goto f
}
func Fn12263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bt, bu, bv, bw, bx, by, bz, bA, y, bB, i, h, an, ao, ap int32
	var z, aq, ar, A, as, at, K, bC, au, av, bD, aw, bE, ax, L, N int32
	var O, bF, f, ay, az, bG, aA, P, Q, bH, aB, aC, aD, aE, R, bI int32
	var bJ, d, aF, aG, aH, bK, aI, aJ, bL, aK, bM, bN, bO, s, bP, aL int32
	var aM, bQ, bR, aN, S, B, T, aO, C, aP, aQ, D, aR, aS, aT, U int32
	var bS, t, aU, aV, bT, bU, j, aW, V, W, X, bV, Y, bW, aX, q int32
	var Z, bX, bY, E, bZ, aa, aY, aZ, a0, a1, b0, a2, b1, u, a3, b2 int32
	var b3, b4, b5, b6, F, b7, G, ab, a4, b8, e, a5, b9, a6, k, c int32
	var a7, a8, ca, ac, a9, ba, cb, bb, cc, cd, g, v, ce, ad, ae, af int32
	var w, cf, cg, ch, ci, ag, H, x, n, bc, cj, bd, ck, cl, cm, I int32
	var be, cn, co, cp, r, ah, cq, cr, J, cs, ai, bf, bg, bh, bi, ct int32
	var aj, bj, cu, bk, bl, bm, cv, bn, bo, cw, ak, al, cx, o, bp, cy int32
	var bq, cz, cA, am, cB, p, br, cC, bs, cD, cE, cF int32
	_, _, _ = by, b4, ce
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if bv&64 != 0 {
		y = l
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < bw-bx {
		y = l
		goto i
	}
	m.StepsLeft = b - 1
	by = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = bA
i:
	bB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	i = y
	h = bB
	an = 0
	ao = bt
	ap = bu
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z != 10 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ax = h
	L = bE + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	O = ax + N
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bF == 10 {
		ax = O
		L = L + N
		goto u
	}
	h = O
	goto f
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = W
	b8 = m.G0
	e = b8 - 352
	m.G0 = e
	m.StepsLeft = b - 1
	a5 = Fn12328(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if a5 == 2097152 {
		goto w
	}
	a6 = a5
x:
	k = 0
	c = a6
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == 38)|base.B2i32(c == 60) != 0 {
		goto c
	}
	if c <= 255 {
		goto z
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto j
	}
	if 1048576 <= uint32(c-65536) {
		goto c
	}
j:
	g = e + 32 + k
	v = 0
	if base.B2i32(g == v)|base.B2i32(c < v) != 0 {
		ag = v
		goto k
	}
	if 128 <= uint32(c) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	ag = 1
k:
	H = ag
g:
	x = H + k
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cj == 10 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cl + 1
D:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bc + cm
	if x < 300 {
		goto E
	}
	I = 0
	be = e + 32
	*(*uint8)(unsafe.Add(a, uint32(be+x))) = uint8(I)
	m.StepsLeft = b - 1
	Fn12264(m, l0, be, x, I)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+52)))
	if cp&64 != 0 {
		aj = I
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = cq - cr
	if uint32(J) < 81 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	ai = Fn12133(m, cs, J-80)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto F
	}
	bi = J
G:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	Fn12145(m, ct, r, bi)
	a = m.M
	b = m.StepsLeft
m:
	aj = I
l:
	m.StepsLeft = b - 1
	bj = Fn12328(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if bj == 2097152 {
		goto H
	}
	bk = bj
I:
	k = aj
	c = bk
	goto y
J:
	f = i
	ay = z
	az = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aA = ay
	P = az
	Q = bG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA&255)+uint32(_consts[104]))))
	if bH != 0 {
		goto M
	}
	d = P
	aF = Q
N:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aG != 10 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = d
	S = bR + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	T = aN + B
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == 10 {
		aN = T
		S = S + B
		goto P
	}
	aA = aO
	P = T
	Q = B
	goto L
t:
	if z == 32 {
		bD = *(*int32)(unsafe.Add(a, uint32(i)+32))
		aw = 1
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = bD + aw
		h = h + aw
		goto f
	}
	if z != 60 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(h) <= uint32(aq) {
		goto b
	}
	ar = i + 16
	A = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1000000000
	at = h - A
	if uint32(as) <= uint32(at) {
		goto R
	}
	K = at
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = A + K
	m.StepsLeft = b - 1
	Fn12264(m, l0, A, K, 1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if uint32(av) < uint32(h) {
		ar = au + 16
		A = av
		goto Q
	}
	goto b
R:
	K = as
	goto S
h:
	aP = f + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(aQ) < uint32(d) {
		goto T
	}
	j = f
	aW = aP
	V = ao
	W = ap
U:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X != 13 {
		goto V
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bV != 10 {
		goto n
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + Y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Y
	bW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bW + Y
	G = j
	ab = d + 2
W:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(31 < a4)|base.B2i32(uint32((a4-9)&255) < 2) != 0 {
		i = G
		h = ab
		an = C
		ao = V
		ap = W
		goto f
	}
	goto v
X:
	C = an
	goto h
M:
	aB = P
	aC = Q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	R = aB + aD
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[104]))))
	if bJ != 0 {
		aB = R
		aC = aE
		goto Y
	}
	d = R
	aF = aE
	goto N
O:
	if aG != 93 {
		goto X
	}
	aH = 1
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = bK - d
	if uint32(aI) < 2 {
		goto Z
	}
	aJ = 0
aa:
	if aJ != 0 {
		C = aH
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bL != 93 {
		s = f
		goto o
	}
	if uint32(aI) < 3 {
		goto ab
	}
	aK = 0
ac:
	if aK != 0 {
		C = aH
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bM != 62 {
		s = f
		goto o
	}
	m.StepsLeft = b - 1
	Fn12322(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = bO
o:
	bP = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bP + aL
	aM = d + aL
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	f = s
	ay = bQ
	az = aM
	goto K
Z:
	aJ = l1
	goto aa
ab:
	aK = l1
	goto ac
T:
	D = aQ
	aR = aP
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1000000000
	aT = d - D
	if uint32(aS) <= uint32(aT) {
		goto ae
	}
	U = aT
af:
	*(*int32)(unsafe.Add(a, uint32(aR))) = D + U
	m.StepsLeft = b - 1
	Fn12264(m, l0, D, U, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = t + 16
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if uint32(aV) < uint32(d) {
		D = aV
		aR = aU
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+32))
	j = t
	aW = aU
	V = bU
	W = bT
	goto U
ae:
	U = aS
	goto af
n:
	if C != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aX&64 != 0 {
		goto ag
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = bX - bY
	if uint32(E) < 81 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	aa = Fn12133(m, bZ, E-80)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ah
	}
	a1 = E
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	Fn12145(m, b0, q, a1)
	a = m.M
	b = m.StepsLeft
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	u = a2
	a3 = b1
aj:
	if a3&64 != 0 {
		F = u
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 249 < b2-b3 {
		F = u
		goto q
	}
	m.StepsLeft = b - 1
	b4 = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = b6
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = F
	ab = b7
	goto W
V:
	if base.B2i32(X == 38)|base.B2i32(X == 60) != 0 {
		goto b
	}
	goto n
ag:
	u = j
	a3 = aX
	goto aj
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	aZ = aY + aa
	if uint32(aZ) < uint32(aY) {
		goto ak
	}
	a0 = aZ
al:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = a0
	a1 = E - aa
	goto ai
ak:
	a0 = -1
	goto al
w:
	a6 = 65533
	goto x
am:
	if k != 0 {
		goto an
	}
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if uint32(cw) <= uint32(bo) {
		goto d
	}
	if c <= 59 {
		goto ap
	}
	if base.B2i32(c == 60)|base.B2i32(c == 93) != 0 {
		goto d
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	am = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 9, 3, am, am, am, c, 9084694, e)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cC == 10 {
		goto aq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cE + 1
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = br + cF
d:
	m.G0 = e + 352
	goto b
c:
	goto am
e:
	*(*uint8)(unsafe.Add(a, uint32(e+32+k))) = uint8(c)
	x = k + 1
	goto B
as:
	if c == 93 {
		goto at
	}
	if 127 < uint32(c) {
		goto j
	}
	goto e
z:
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto au
	}
	a7 = 0
av:
	if a7 != 0 {
		goto e
	}
	if 31 < c {
		goto as
	}
	goto c
au:
	a7 = base.B2i32(uint32(c) <= 13)
	goto av
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	a9 = ca - ac
	if uint32(a9) < 2 {
		goto aw
	}
	ba = 0
ax:
	if ba != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cb != 93 {
		goto e
	}
	if uint32(a9) < 3 {
		goto ay
	}
	bb = 0
az:
	if bb != 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if cc != 62 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12322(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
aw:
	ba = l1
	goto ax
ay:
	bb = l1
	goto az
A:
	ce = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto aA
	}
	if uint32(c) < 65536 {
		goto aB
	}
	if 1114111 < uint32(c) {
		ag = 0
		goto k
	}
	ad = 240
	ae = 18
	af = 1
	w = 12
s:
	cf = ad | int32(uint32(c)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
	cg = int32(uint32(c)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cg)
	if uint32(c) < 2048 {
		goto aC
	}
	ch = int32(uint32(c)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ch)
	if af == 0 {
		goto aD
	}
	ci = int32(uint32(c)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ci)
	H = g + 4 - g
	goto g
aA:
	ad = 192
	ae = 6
	af = v
	w = 0
	goto s
aB:
	ad = 224
	ae = 12
	af = v
	w = 6
	goto s
aC:
	H = g + 2 - g
	goto g
aD:
	H = g + 3 - g
	goto g
C:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bd
	ck = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ck + bd
	goto D
E:
	aj = x
	goto l
F:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bg = bf + ai
	if uint32(bg) < uint32(bf) {
		goto aE
	}
	bh = bg
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bh
	bi = J - ai
	goto G
aE:
	bh = -1
	goto aF
H:
	bk = 65533
	goto I
an:
	bl = e + 32
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+k))) = uint8(bm)
	m.StepsLeft = b - 1
	Fn12264(m, l0, bl, k, bm)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ao
aG:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if ak == 0 {
		goto r
	}
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 9, 3, al, al, al, ak, 9085773, e+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cy == 10 {
		goto aH
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp + 1
	goto d
ap:
	if c == 0 {
		goto aG
	}
	if c != 38 {
		goto r
	}
	goto d
aH:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bq
	cz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cz + bq
	goto aI
aq:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cD + bs
	goto ar
}
func Fn12786(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bx, X, s, e, by, d, bz, ay, C, bA, D, bB, bC, az, aA int32
	var Y, bD, bE, aB, bF, E, aC, Z, aD, aE, bG, F, aF, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aa, aG, bP, ab, aH, bQ, bR, aI, bS, bT, c int32
	var aJ, bU, aK, G, aL, ac, H, t, bV, aM, bW, bX, aN, bY, bZ, b0 int32
	var b1, aO, b2, h, ad, aP, ae, j, b3, I, f, af, b4, ag, aQ, u int32
	var v, b5, J, b6, ah, K, b7, aR, b8, b9, aS, ca, k, cb, aT, aU int32
	var ai, aj, aV, cc, aW, aX, cd, ce, L, aY, cf, l, n, aZ, o, w int32
	var N, cg, ak, a0, al, am, O, a1, a2, g, a3, ch, ci, a4, cj, ck int32
	var cl, a5, cm, an, a6, P, cn, co, cp, a7, i, x, a8, a9, ba, p int32
	var bb, bc, bd, be, bf, ao, bg, ap, bh, bi, bj, y, q, aq, ar, bk int32
	var Q, as, bl, cq, z, bm, A, bn, cr, cs, R, ct, r, bo, S, at int32
	var bp, au, cu, bq, T, br, U, bs, av, V, B, cv, bt, cw, cx, bu int32
	var cy, cz, cA, cB, bv, cC, W, aw, bw int32
	ax = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bx == ax {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if X <= 0 {
		N = X
		goto g
	}
	s = ax
	e = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(by+s<<2)))
	if d == 0 {
		c = e
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bz != 1 {
		c = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ay - 2 {
	case 0, 3:
		c = e
		goto a
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if bA != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if base.B2i32(D < 0)|base.B2i32(s == D) != 0 {
		c = e
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(ay == 1)|base.B2i32(0 <= bB) != 0 {
		c = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= bC {
		c = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if az <= 0 {
		goto m
	}
	aA = az
	Y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE+Y<<(uint(aB)%32))))
	E = *(*int32)(unsafe.Add(a, uint32(bD+bF<<(uint(aB)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if 0 < aC {
		goto v
	}
	ab = aA
w:
	aH = Y + 1
	if aH < ab {
		aA = ab
		Y = aH
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ != 2 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = 2
	bS = *(*int32)(unsafe.Add(a, uint32(bR+D<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = bT
a:
	aJ = s + 1
	if aJ < c {
		s = aJ
		e = c
		goto t
	}
	if c <= 0 {
		N = c
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = 0
	G = aK
	aL = aK
	ac = c
	H = bU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if t == 0 {
		h = ac
		ad = H
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV != 5 {
		h = ac
		ad = H
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aM != 0 {
		goto y
	}
z:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if aN != 0 {
		goto A
	}
B:
	b0 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[b0].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(aO+G))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = b2
	ad = aO
n:
	aP = aL + 1
	if aP < h {
		G = G + 4
		aL = aP
		ac = h
		H = ad
		goto x
	}
	if h <= 0 {
		N = h
		goto g
	}
	ae = h
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = ae - 1
	f = *(*int32)(unsafe.Add(a, uint32(b3+I<<2)))
	if f == 0 {
		o = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if af == 0 {
		goto D
	}
	if af <= 0 {
		o = j
		goto d
	}
	ag = 8
	aQ = 0
	u = af
	v = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	J = b5 + ag
	b6 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b6 != 0 {
		l = u
		n = v
		goto e
	}
	ah = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(ah)))
	if K < 0 {
		l = u
		n = v
		goto e
	}
	if I == K {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if 0 <= b7 {
		l = u
		n = v
		goto e
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ah))) = -2
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn12791(m, l0, I, K, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aS = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(ca+K<<2)))
	if k == aS {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cb) < 2 {
		goto h
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU <= aT {
		goto h
	}
	ai = 4
	aj = aU
	aV = aS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aW = cc + ai
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX < 0 {
		L = aj
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	if cd != 0 {
		L = aj
		goto o
	}
	m.StepsLeft = b - 1
	Fn12792(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(k)+24))
	L = ce
o:
	aY = aV + 1
	if aY < L {
		ai = ai + 20
		aj = L
		aV = aY
		goto G
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = cf
	n = aR
e:
	aZ = aQ + 1
	if aZ < l {
		ag = ag + 20
		aQ = aZ
		u = l
		v = n
		goto E
	}
	o = n
d:
	if 1 < ae {
		ae = I
		j = o
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto H
	}
	N = w
g:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = N
	x = cg
I:
	a8 = 0
	if i <= a8 {
		y = i
		q = x
		aq = a8
		goto p
	}
	a9 = i & 3
	ba = 0
	if 4 <= uint32(i) {
		goto J
	}
	bg = ba
K:
	ap = x + bg<<2
	bh = a9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bi != 0 {
		goto M
	}
N:
	bj = bh - 1
	if bj != 0 {
		ap = ap + 4
		bh = bj
		goto L
	}
O:
	y = i
	q = x
	aq = 1
p:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar == 0 {
		goto q
	}
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bk
	Q = ar
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 2
	as = 0
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if as < bl {
		goto Q
	}
	S = as
R:
	if S != 0 {
		goto S
	}
	if y < 2 {
		T = S
		goto i
	}
	at = q + 4
	bp = y - bk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		goto U
	}
V:
	bq = bp - 1
	if bq != 0 {
		at = at + 4
		bp = bq
		goto T
	}
q:
	if aq == 0 {
		goto l
	}
	br = 0
	U = br
	bs = br
	av = y
	V = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+V)))
	if B == 0 {
		W = av
		aw = V
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cv != 0 {
		W = av
		aw = V
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if bt != 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if bu != 0 {
		goto Z
	}
s:
	cA = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bv+U))) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = cC
	aw = bv
r:
	bw = bs + 1
	if bw < W {
		U = U + 4
		bs = bw
		av = W
		V = aw
		goto W
	}
l:
	m.StepsLeft = b
	return
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = 0
	if w <= a0 {
		y = w
		q = ak
		aq = a0
		goto p
	}
	al = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if am == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if O <= 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	a2 = 0
	if O != 1 {
		goto ab
	}
	a6 = a2
ac:
	P = a1 + a6*20
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 0 <= co {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if cp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1
c:
	a7 = al + 1
	if a7 != w {
		al = a7
		goto aa
	}
	i = w
	x = ak
	goto I
v:
	Z = 12
	aD = 0
	aE = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = bG + Z
	aF = F - 8
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if s == bH {
		goto ae
	}
	aa = aE
af:
	aG = aD + 1
	if aG < aa {
		Z = Z + 20
		aD = aG
		aE = aa
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bP
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	bI = *(*int32)(unsafe.Add(a, uint32(F-12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+D<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(F-4)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn12790(m, l0, E, bI, bK, bL, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(E)+24))
		aa = bO
		goto af
	}
b:
	m.StepsLeft = b
	return
y:
	bW = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto z
A:
	bY = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto B
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b4 == 2 {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	o = j
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(ah))) = -1
	l = u
	n = v
	goto e
ab:
	g = a1
	a3 = a2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if ch != 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 0 <= ci {
		goto j
	}
	a4 = g + 4
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cj < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = -1
j:
	ck = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ck != 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if 0 <= cl {
		goto k
	}
	a5 = g + 24
	cm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cm < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = -1
k:
	an = a3 + 2
	if O&2147483646 != an {
		g = g + 40
		a3 = an
		goto ag
	}
	if O&1 == 0 {
		goto c
	}
	a6 = an
	goto ac
J:
	p = x
	bb = ba
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc != 0 {
		goto ai
	}
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bd != 0 {
		goto ak
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if be != 0 {
		goto am
	}
an:
	bf = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bf != 0 {
		goto ao
	}
ap:
	ao = bb + 4
	if i&2147483644 != ao {
		p = p + 16
		bb = ao
		goto ah
	}
	if a9 == 0 {
		goto O
	}
	bg = ao
	goto K
ai:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 0
	goto N
Q:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	z = cq
	bm = bl
	A = as
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bn < 0 {
		r = A
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		goto ar
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(q+bn<<2)))
	if R == 0 {
		r = A
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ct != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1
	r = R
f:
	bo = bm - 1
	if bo != 0 {
		z = z + 20
		bm = bo
		A = r
		goto aq
	}
	S = r
	goto R
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cs < 0 {
		r = A
		goto f
	}
	goto as
i:
	if T != 0 {
		Q = T
		goto P
	}
	goto q
S:
	T = S
	goto i
U:
	cu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cu == 1 {
		T = au
		goto i
	}
	goto V
X:
	cw = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto Y
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn12821(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, f, g, J, D, ah, d, ai, v, aj, ak, al, E, am, an, ao int32
	var K, L, N, n, ap, aq, w, ar, i, O, as, P, Q, R, o, at int32
	var au, x, av, aw, F, ax, S, T, U, p, ay, az, y, aA, V, aB int32
	var W, X, Y, q, aC, aD, z, aE, aF, Z, G, aG, aa, ab, ac, r int32
	var aH, aI, A, aJ, s, aK, c, aL, B, aM, ad, ae, aN, aO, aP, af int32
	var aQ, aR, u, t, aS, aT, aU, aV, h, H, aW, e, aX, C, aY, aZ int32
	var a0, I, a1, a2, a3 int32
	var j, k, l int64
	_, _, _ = am, aT, a1
	ag = m.G0
	f = ag - 80
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 92 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if i != 80 {
		goto j
	}
	V = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aB != 123 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn12824(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG != 125 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
b:
	m.G0 = f + 80
	m.StepsLeft = b
	return
i:
	if J == 46 {
		goto o
	}
	K = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 8838754
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	n = 0
	m.StepsLeft = b - 1
	ap = Fn12206(m, n, n, n, n, n, 14, K, 3, n, N, L, n, g-L, 9074754, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	m.StepsLeft = b - 1
	Fn12196(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ak != 3 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	m.StepsLeft = b - 1
	am = Fn12823(m, l0, D, al, 6, E, E, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao + 1
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	m.StepsLeft = b - 1
	Fn12196(m, v, v, v, 14, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
r:
	if i&252 == 40 {
		goto g
	}
	switch i - 33 {
	case 0, 1, 2, 3, 4, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 84, 90, 91, 92, 93:
		goto g
	default:
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	case 50:
		goto v
	case 54:
		goto w
	case 66:
		goto x
	case 67:
		goto y
	case 72:
		goto z
	case 82:
		h = 7
		goto c
	case 86:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn12789(m, l0, 9038042)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
j:
	if i != 112 {
		goto r
	}
	O = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if as != 123 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn12824(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ax != 125 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
	goto b
B:
	P = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 9029371
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	o = 0
	m.StepsLeft = b - 1
	at = Fn12206(m, o, o, o, o, o, 14, P, 3, o, R, Q, o, O-Q, 9074754, f+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 <= at {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	x = 0
	m.StepsLeft = b - 1
	Fn12196(m, x, x, x, 14, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	S = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 9029353
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	p = 0
	m.StepsLeft = b - 1
	ay = Fn12206(m, p, p, p, p, p, 14, S, 3, p, U, T, p, F-T, 9074754, f+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	m.StepsLeft = b - 1
	Fn12196(m, y, y, y, 14, y)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	W = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 9029371
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Y
	q = 0
	m.StepsLeft = b - 1
	aC = Fn12206(m, q, q, q, q, q, 14, W, 3, q, Y, X, q, V-X, 9074754, f - -64)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 0 <= aC {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn12196(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 1
	goto m
n:
	aa = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 9029353
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ac
	r = 0
	m.StepsLeft = b - 1
	aH = Fn12206(m, r, r, r, r, r, 14, aa, 3, r, ac, ab, r, G-ab, 9074754, f+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	m.StepsLeft = b - 1
	Fn12196(m, A, A, A, 14, A)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H == 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aZ != 3 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	m.StepsLeft = b - 1
	a1 = Fn12823(m, l0, H, a0, h, I, I, I)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
w:
	h = 16
	goto c
A:
	h = 15
	goto c
t:
	h = 14
	goto c
y:
	h = 13
	goto c
s:
	h = 12
	goto c
x:
	h = 11
	goto c
u:
	h = 10
	goto c
z:
	h = 9
	goto c
v:
	h = 8
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aP != 3 {
		goto d
	}
	switch i - 110 {
	case 0:
		goto F
	default:
		u = s
		t = i
	case 4:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aT = Fn12823(m, l0, u, aS, 2, t, t, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	goto b
E:
	aK = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	c = m.T0[aK].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	ad = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	switch i - 110 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	m.StepsLeft = b - 1
	Fn12196(m, B, B, B, 14, B)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
N:
	m.StepsLeft = b - 1
	ae = Fn12825(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ae < 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+32)) = ae
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 13
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 10
	goto d
I:
	m.StepsLeft = b - 1
	af = Fn12825(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aR
	t = af
	goto e
H:
	u = s
	t = 9
	goto e
G:
	u = s
	t = 13
	goto e
F:
	u = s
	t = 10
	goto e
D:
	aW = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	e = m.T0[aW].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto O
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	C = 0
	m.StepsLeft = b - 1
	Fn12196(m, C, C, C, 14, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, s, hd, i, he, jN, t, hf, jO, u, v, w, hg, jP, jQ, x int32
	var y, z, hh, jR, A, B, C, hi, jS, jT, D, E, F, e, G, H int32
	var jU, I, hj, jV, J, K, L, hk, jW, jX, N, O, P, hl, jY, Q int32
	var R, S, hm, jZ, j0, T, U, V, j1, W, hn, j2, X, Y, Z, ho int32
	var j3, j4, aa, ab, ac, hp, j5, ad, ae, af, hq, j6, j7, ag, ah, ai int32
	var k, hr, hs, j8, aj, ht, j9, ak, al, am, hu, ka, kb, an, ao, ap int32
	var hv, kc, aq, ar, as, hw, kd, ke, at, au, av, l, kf, aw, hx, kg int32
	var ax, ay, az, hy, kh, ki, aA, aB, aC, hz, kj, aD, aE, aF, hA, kk int32
	var kl, aG, aH, n, km, aI, hB, kn, aJ, aK, aL, hC, ko, kp, aM, aN int32
	var aO, hD, kq, aP, aQ, aR, hE, kr, ks, aS, aT, o, kt, aU, hF, ku int32
	var aV, aW, aX, hG, kv, kw, aY, aZ, a0, hH, kx, a1, a2, a3, hI, ky int32
	var kz, a4, a5, a6, kA, a7, hJ, kB, a8, a9, ba, hK, kC, kD, bb, bc int32
	var bd, hL, kE, be, bf, bg, hM, kF, kG, bh, bi, bj, kH, bk, hN, kI int32
	var bl, bm, bn, hO, kJ, kK, bo, bp, bq, hP, kL, br, bs, bt, hQ, kM int32
	var kN, bu, bv, bw, kO, bx, hR, kP, by, bz, bA, hS, kQ, kR, bB, bC int32
	var bD, hT, kS, bE, bF, bG, hU, kT, kU, bH, bI, bJ, kV, bK, hV, kW int32
	var bL, bM, bN, hW, kX, kY, bO, bP, bQ, hX, kZ, bR, bS, bT, hY, k0 int32
	var k1, bU, bV, bW, k2, bX, hZ, k3, bY, bZ, b0, h0, k4, k5, b1, b2 int32
	var b3, h1, k6, b4, b5, b6, h2, k7, k8, b7, b8, b9, k9, ca, h3, la int32
	var cb, cc, cd, h4, lb, lc, ce, cf, cg, h5, ld, ch, ci, cj, h6, le int32
	var lf, ck, cl, cm, lg, cn, h7, lh, co, cp, cq, h8, li, lj, cr, cs int32
	var ct, h9, lk, cu, cv, cw, ia, ll, lm, cx, cy, cz, ln, cA, ib, lo int32
	var cB, cC, cD, ic, lp, lq, cE, cF, cG, id, lr, cH, cI, cJ, ie, ls int32
	var lt, cK, cL, cM, lu, cN, ig, lv, cO, cP, cQ, ih, lw, lx, cR, cS int32
	var cT, ii, ly, cU, cV, cW, ij, lz, lA, cX, cY, cZ, lB, c0, ik, lC int32
	var c1, c2, c3, il, lD, lE, c4, c5, c6, im, lF, c7, c8, c9, in, lG int32
	var lH, da, db, dc, lI, dd, io, lJ, de, df, dg, ip, lK, lL, dh, di int32
	var dj, iq, lM, dk, dl, dm, ir, lN, lO, dn, do, dp, is, lP, dq, it int32
	var lQ, dr, ds, dt, iu, lR, lS, du, dv, dw, iv, lT, dx, dy, dz, iw int32
	var lU, lV, dA, dB, dC, lW, dD, ix, lX, dE, dF, dG, iy, lY, lZ, dH int32
	var dI, dJ, iz, l5, dK, dL, dM, iA, l6, l7, dN, dO, dP, iB, iC, iD int32
	var iE, l8, dQ, iF, l9, dR, dS, dT, iG, ma, mb, dU, dV, dW, iH, mc int32
	var dX, dY, dZ, iI, md, me, d0, d1, d2, mf, d3, iJ, mg, d4, d5, d6 int32
	var iK, mh, mi, d7, d8, d9, iL, mj, ea, eb, ec, iM, mk, ml, ed, ee int32
	var ef, mm, eg, iN, mn, eh, ei, ej, iO, mo, mp, ek, el, em, iP, mq int32
	var en, eo, ep, iQ, mr, ms, eq, er, es, et, iR, iS, mt, eu, iT, mu int32
	var ev, ew, ex, iU, mv, mw, ey, ez, eA, iV, mx, eB, eC, eD, iW, my int32
	var mz, eE, eF, eG, mA, eH, iX, mB, eI, eJ, eK, iY, mC, mD, eL, eM int32
	var eN, iZ, mE, eO, eP, eQ, i0, mF, mG, eR, eS, eT, p, j, mH, eU int32
	var i1, mI, eV, eW, eX, i2, mJ, mK, eY, eZ, e0, i3, mL, e1, e2, e3 int32
	var i4, mM, mN, e4, e5, e6, mO, e7, i5, mP, e8, e9, fa, i6, mQ, mR int32
	var fb, fc, fd, i7, mS, fe, ff, fg, i8, mT, mU, fh, fi, fj, mV, fk int32
	var i9, mW, fl, fm, fn, ja, mX, mY, fo, fp, fq, jb, mZ, fr, fs, ft int32
	var jc, m0, m1, fu, fv, fw, m2, fx, jd, m3, fy, fz, fA, je, m4, m5 int32
	var fB, fC, fD, jf, m6, fE, fF, fG, jg, m7, m8, fH, fI, fJ, m9, fK int32
	var jh, na, fL, fM, fN, ji, nb, nc, fO, fP, fQ, jj, nd, fR, fS, fT int32
	var jk, ne, nf, fU, fV, fW, ng, fX, jl, nh, fY, fZ, f0, jm, ni, nj int32
	var f1, f2, f3, jn, nk, f4, f5, f6, jo, nl, nm, f7, f8, f9, nn, ga int32
	var jp, no, gb, gc, gd, jq, np, nq, ge, gf, gg, jr, nr, gh, gi, gj int32
	var js, ns, nt, gk, gl, gm, jt, ju, gn, gp, gq, h, jv, gr, jw, jx int32
	var gs, gt, gu, q, jy, gv, gw, r, nu, gx, gy, gz, jz, nv, gA, gB int32
	var gC, jA, nw, nx, gD, gE, gF, jB, ny, gG, gH, gI, jC, nz, nA, gJ int32
	var gK, gL, jD, jE, f, nB, gM, jF, nC, gN, gO, gP, jG, nD, nE, gQ int32
	var gR, gS, jH, nF, gT, gU, gV, jI, nG, nH, gW, gX, gY, nI, gZ, jJ int32
	var nJ, g0, g1, g2, jK, nK, nL, g3, g4, g5, jL, nM, g6, g7, g8, jM int32
	var nN, nO, g9, ha, hb, c, d, hc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jN, jU, j1, j8, kf, km, kt, kA, kH, kO, kV, k2, k9, lg, ln, lu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lB, lI, lP, lW, l8, mf, mm, mt, mA, mH, mO, mV, m2, m9, ng, nn
	_, _, _ = nu, nB, nI
	g = 0
	switch l0 - 1 {
	case 0, 2, 3, 4:
		hc = -1
		goto e
	case 1:
		goto aE
	case 5:
		goto aF
	case 6:
		s = g
		goto N
	case 7:
		goto aG
	case 8:
		i = g
		goto O
	case 9:
		goto aH
	case 10:
		e = g
		goto P
	case 11:
		goto aI
	case 12:
		hs = g
		goto Q
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15:
		l = g
		goto R
	default:
		f = g
	case 99:
		goto aL
	case 100:
		goto aM
	case 101:
		goto aN
	case 102:
		goto aO
	case 103:
		goto aP
	case 104:
		goto aQ
	case 105:
		goto aR
	case 106:
		goto aS
	case 107:
		goto aT
	case 108:
		goto aU
	case 109:
		goto aV
	case 110:
		goto aW
	case 111:
		goto aX
	case 112:
		goto aY
	case 113:
		goto aZ
	case 114:
		goto a0
	case 115:
		goto a1
	case 116:
		goto a2
	case 117:
		goto a3
	case 118:
		goto a4
	case 119:
		goto a5
	case 120:
		goto a6
	case 121:
		goto a7
	case 122:
		goto a8
	case 123:
		goto a9
	case 124:
		goto ba
	case 125:
		goto bb
	case 126:
		goto bc
	case 127:
		goto bd
	case 128:
		goto be
	case 129:
		goto bf
	case 130:
		goto bg
	case 131:
		goto bh
	case 132:
		goto bi
	case 133:
		goto bj
	case 135:
		goto bk
	}
b:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a
	return hc
a:
	if d == 0 {
		hc = c
		goto e
	}
	hc = base.B2i32(c == 0)
	goto e
S:
	if l1 == 95 {
		c = k
		d = e
		goto a
	}
	if 256 <= l1 {
		goto bl
	}
	c = base.B2i32(l1 == 183)
	d = e
	goto a
bm:
	if l1 == 171 {
		f = et
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(l1 == 8249)
T:
	m.StepsLeft = a
	return base.B2i32(l1 == 1114109)
bn:
	if int32(1)<<(uint(hr)%32)&8195 == 0 {
		goto S
	}
	c = k
	d = e
	goto a
bo:
	switch l1 - 1048573 {
	case 0, 3:
		f = jt
		goto b
	default:
		goto T
	}
bk:
	ju = 0
	if l4 == ju {
		jE = -1
		goto bp
	}
	gn = ju
	gp = 127
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = base.I32_div_s(gn+gp, int32(2))
	h = gq * 20
	jv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[107])))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	jw = int32(*(*uint8)(unsafe.Add(b, uint32(jv))))
	if base.B2i32(gr == 0)|base.B2i32(gr != jw) != 0 {
		gv = gr
		gw = jw
		goto U
	}
	jx = 1
	gs = l4 + jx
	gt = jv + jx
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(gt))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(gs))))
	if q == 0 {
		gv = q
		gw = gu
		goto U
	}
	jy = 1
	if q == gu {
		gs = gs + jy
		gt = gt + jy
		goto br
	}
	gv = q
	gw = gu
U:
	r = gv - gw
	if r != 0 {
		goto bs
	}
	if h+24148100 == 0 {
		goto c
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	gF = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[108])))
	jB = 0
	if base.B2i32(gF == jB)|base.B2i32(gF <= jB) != 0 {
		goto c
	}
	ny = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[109])))
	gG = gF - 1
	gH = 0
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gI = int32(uint32(gG+gH) >> 1)
	jC = ny + gI<<3
	nz = *(*int32)(unsafe.Add(b, uint32(jC)))
	if uint32(l1) < uint32(nz) {
		goto bv
	}
	nA = *(*int32)(unsafe.Add(b, uint32(jC)+4))
	if uint32(l1) <= uint32(nA) {
		goto bw
	}
	gJ = gG
	gK = gI + 1
bx:
	if gK <= gJ {
		gG = gJ
		gH = gK
		goto bu
	}
c:
	gL = 0
V:
	jD = gL
by:
	jE = jD
bp:
	f = jE
	goto b
bj:
	jt = 1
	if 1048572 < l1 {
		goto bo
	}
	if base.B2i32(l1 == 57344)|base.B2i32(l1 == 63743)|base.B2i32(l1 == 983040) != 0 {
		f = jt
		goto b
	}
	goto T
bi:
	nn = 24148000
	if uint32(l1) <= 65535 {
		goto bz
	}
	gg = *(*int32)(unsafe.Add(b, _consts[110]))
	jr = 0
	if base.B2i32(gg == jr)|base.B2i32(gg <= jr) != 0 {
		goto f
	}
	nr = *(*int32)(unsafe.Add(b, _consts[111]))
	gh = gg - 1
	gi = 0
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gj = int32(uint32(gh+gi) >> 1)
	js = nr + gj<<3
	ns = *(*int32)(unsafe.Add(b, uint32(js)))
	if uint32(l1) < uint32(ns) {
		goto bB
	}
	nt = *(*int32)(unsafe.Add(b, uint32(js)+4))
	if uint32(l1) <= uint32(nt) {
		goto bC
	}
	gk = gh
	gl = gj + 1
bD:
	if gl <= gk {
		gh = gk
		gi = gl
		goto bA
	}
f:
	gm = 0
W:
	m.StepsLeft = a
	return gm
bh:
	m.StepsLeft = a
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33)
bg:
	ng = 24137156
	if uint32(l1) <= 65535 {
		goto bE
	}
	f3 = *(*int32)(unsafe.Add(b, _consts[112]))
	jn = 0
	if base.B2i32(f3 == jn)|base.B2i32(f3 <= jn) != 0 {
		goto g
	}
	nk = *(*int32)(unsafe.Add(b, _consts[113]))
	f4 = f3 - 1
	f5 = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = int32(uint32(f4+f5) >> 1)
	jo = nk + f6<<3
	nl = *(*int32)(unsafe.Add(b, uint32(jo)))
	if uint32(l1) < uint32(nl) {
		goto bG
	}
	nm = *(*int32)(unsafe.Add(b, uint32(jo)+4))
	if uint32(l1) <= uint32(nm) {
		goto bH
	}
	f7 = f4
	f8 = f6 + 1
bI:
	if f8 <= f7 {
		f4 = f7
		f5 = f8
		goto bF
	}
g:
	f9 = 0
X:
	m.StepsLeft = a
	return f9
bf:
	m9 = 24147480
	if uint32(l1) <= 65535 {
		goto bJ
	}
	fQ = *(*int32)(unsafe.Add(b, _consts[114]))
	jj = 0
	if base.B2i32(fQ == jj)|base.B2i32(fQ <= jj) != 0 {
		goto h
	}
	nd = *(*int32)(unsafe.Add(b, _consts[115]))
	fR = fQ - 1
	fS = 0
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int32(uint32(fR+fS) >> 1)
	jk = nd + fT<<3
	ne = *(*int32)(unsafe.Add(b, uint32(jk)))
	if uint32(l1) < uint32(ne) {
		goto bL
	}
	nf = *(*int32)(unsafe.Add(b, uint32(jk)+4))
	if uint32(l1) <= uint32(nf) {
		goto bM
	}
	fU = fR
	fV = fT + 1
bN:
	if fV <= fU {
		fR = fU
		fS = fV
		goto bK
	}
h:
	fW = 0
Y:
	m.StepsLeft = a
	return fW
be:
	m2 = 24147364
	if uint32(l1) <= 65535 {
		goto bO
	}
	fD = *(*int32)(unsafe.Add(b, _consts[116]))
	jf = 0
	if base.B2i32(fD == jf)|base.B2i32(fD <= jf) != 0 {
		goto i
	}
	m6 = *(*int32)(unsafe.Add(b, _consts[117]))
	fE = fD - 1
	fF = 0
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fG = int32(uint32(fE+fF) >> 1)
	jg = m6 + fG<<3
	m7 = *(*int32)(unsafe.Add(b, uint32(jg)))
	if uint32(l1) < uint32(m7) {
		goto bQ
	}
	m8 = *(*int32)(unsafe.Add(b, uint32(jg)+4))
	if uint32(l1) <= uint32(m8) {
		goto bR
	}
	fH = fE
	fI = fG + 1
bS:
	if fI <= fH {
		fE = fH
		fF = fI
		goto bP
	}
i:
	fJ = 0
Z:
	m.StepsLeft = a
	return fJ
bd:
	mV = 24147296
	if uint32(l1) <= 65535 {
		goto bT
	}
	fq = *(*int32)(unsafe.Add(b, _consts[118]))
	jb = 0
	if base.B2i32(fq == jb)|base.B2i32(fq <= jb) != 0 {
		goto j
	}
	mZ = *(*int32)(unsafe.Add(b, _consts[119]))
	fr = fq - 1
	fs = 0
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ft = int32(uint32(fr+fs) >> 1)
	jc = mZ + ft<<3
	m0 = *(*int32)(unsafe.Add(b, uint32(jc)))
	if uint32(l1) < uint32(m0) {
		goto bV
	}
	m1 = *(*int32)(unsafe.Add(b, uint32(jc)+4))
	if uint32(l1) <= uint32(m1) {
		goto bW
	}
	fu = fr
	fv = ft + 1
bX:
	if fv <= fu {
		fr = fu
		fs = fv
		goto bU
	}
j:
	fw = 0
aa:
	m.StepsLeft = a
	return fw
bc:
	mO = 24147008
	if uint32(l1) <= 65535 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(b, _consts[120]))
	i7 = 0
	if base.B2i32(fd == i7)|base.B2i32(fd <= i7) != 0 {
		goto k
	}
	mS = *(*int32)(unsafe.Add(b, _consts[121]))
	fe = fd - 1
	ff = 0
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(uint32(fe+ff) >> 1)
	i8 = mS + fg<<3
	mT = *(*int32)(unsafe.Add(b, uint32(i8)))
	if uint32(l1) < uint32(mT) {
		goto b0
	}
	mU = *(*int32)(unsafe.Add(b, uint32(i8)+4))
	if uint32(l1) <= uint32(mU) {
		goto b1
	}
	fh = fe
	fi = fg + 1
b2:
	if fi <= fh {
		fe = fh
		ff = fi
		goto bZ
	}
k:
	fj = 0
ab:
	m.StepsLeft = a
	return fj
bb:
	mH = 24146288
	if uint32(l1) <= 65535 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(b, _consts[122]))
	i3 = 0
	if base.B2i32(e0 == i3)|base.B2i32(e0 <= i3) != 0 {
		goto l
	}
	mL = *(*int32)(unsafe.Add(b, _consts[123]))
	e1 = e0 - 1
	e2 = 0
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e3 = int32(uint32(e1+e2) >> 1)
	i4 = mL + e3<<3
	mM = *(*int32)(unsafe.Add(b, uint32(i4)))
	if uint32(l1) < uint32(mM) {
		goto b5
	}
	mN = *(*int32)(unsafe.Add(b, uint32(i4)+4))
	if uint32(l1) <= uint32(mN) {
		goto b6
	}
	e4 = e1
	e5 = e3 + 1
b7:
	if e5 <= e4 {
		e1 = e4
		e2 = e5
		goto b4
	}
l:
	e6 = 0
ac:
	m.StepsLeft = a
	return e6
ba:
	m.StepsLeft = a
	return base.B2i32(l1 == 8233)
a9:
	m.StepsLeft = a
	return base.B2i32(l1 == 8232)
a8:
	p = 1
	if l1 <= 5759 {
		goto b8
	}
	if base.B2i32(l1 == 5760)|base.B2i32(l1 == 6158) != 0 {
		j = p
		goto d
	}
b9:
	if base.B2i32(l1 == 8239)|base.B2i32(uint32(l1+-8192) < 11)|base.B2i32(l1 == 8287) != 0 {
		j = p
		goto d
	}
	j = base.B2i32(l1 == 12288)
d:
	m.StepsLeft = a
	return j
a7:
	mA = 24137104
	if uint32(l1) <= 65535 {
		goto ca
	}
	eN = *(*int32)(unsafe.Add(b, _consts[124]))
	iZ = 0
	if base.B2i32(eN == iZ)|base.B2i32(eN <= iZ) != 0 {
		goto m
	}
	mE = *(*int32)(unsafe.Add(b, _consts[125]))
	eO = eN - 1
	eP = 0
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eQ = int32(uint32(eO+eP) >> 1)
	i0 = mE + eQ<<3
	mF = *(*int32)(unsafe.Add(b, uint32(i0)))
	if uint32(l1) < uint32(mF) {
		goto cc
	}
	mG = *(*int32)(unsafe.Add(b, uint32(i0)+4))
	if uint32(l1) <= uint32(mG) {
		goto cd
	}
	eR = eO
	eS = eQ + 1
ce:
	if eS <= eR {
		eO = eR
		eP = eS
		goto cb
	}
m:
	eT = 0
ad:
	m.StepsLeft = a
	return eT
a6:
	mt = 24145964
	if uint32(l1) <= 65535 {
		goto cf
	}
	eA = *(*int32)(unsafe.Add(b, _consts[126]))
	iV = 0
	if base.B2i32(eA == iV)|base.B2i32(eA <= iV) != 0 {
		goto n
	}
	mx = *(*int32)(unsafe.Add(b, _consts[127]))
	eB = eA - 1
	eC = 0
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(uint32(eB+eC) >> 1)
	iW = mx + eD<<3
	my = *(*int32)(unsafe.Add(b, uint32(iW)))
	if uint32(l1) < uint32(my) {
		goto ch
	}
	mz = *(*int32)(unsafe.Add(b, uint32(iW)+4))
	if uint32(l1) <= uint32(mz) {
		goto ci
	}
	eE = eB
	eF = eD + 1
cj:
	if eF <= eE {
		eB = eE
		eC = eF
		goto cg
	}
n:
	eG = 0
ae:
	m.StepsLeft = a
	return eG
a5:
	iS = 1
	switch l1 - 8217 {
	case 0, 4:
		f = iS
		goto b
	case 1, 2, 3:
		goto ck
	default:
	}
	if l1 == 187 {
		f = iS
		goto b
	}
ck:
	m.StepsLeft = a
	return base.B2i32(l1 == 8250)
a4:
	et = 1
	iR = l1 - 8216
	if base.B2i32(7 < uint32(iR))|base.B2i32(et<<(uint(iR)%32)&153 == 0) != 0 {
		goto bm
	}
	f = et
	goto b
a3:
	mm = 24145684
	if uint32(l1) <= 65535 {
		goto cl
	}
	em = *(*int32)(unsafe.Add(b, _consts[128]))
	iP = 0
	if base.B2i32(em == iP)|base.B2i32(em <= iP) != 0 {
		goto o
	}
	mq = *(*int32)(unsafe.Add(b, _consts[129]))
	en = em - 1
	eo = 0
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(uint32(en+eo) >> 1)
	iQ = mq + ep<<3
	mr = *(*int32)(unsafe.Add(b, uint32(iQ)))
	if uint32(l1) < uint32(mr) {
		goto cn
	}
	ms = *(*int32)(unsafe.Add(b, uint32(iQ)+4))
	if uint32(l1) <= uint32(ms) {
		goto co
	}
	eq = en
	er = ep + 1
cp:
	if er <= eq {
		en = eq
		eo = er
		goto cm
	}
o:
	es = 0
af:
	m.StepsLeft = a
	return es
a2:
	mf = 24145404
	if uint32(l1) <= 65535 {
		goto cq
	}
	d9 = *(*int32)(unsafe.Add(b, _consts[130]))
	iL = 0
	if base.B2i32(d9 == iL)|base.B2i32(d9 <= iL) != 0 {
		goto p
	}
	mj = *(*int32)(unsafe.Add(b, _consts[131]))
	ea = d9 - 1
	eb = 0
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(uint32(ea+eb) >> 1)
	iM = mj + ec<<3
	mk = *(*int32)(unsafe.Add(b, uint32(iM)))
	if uint32(l1) < uint32(mk) {
		goto cs
	}
	ml = *(*int32)(unsafe.Add(b, uint32(iM)+4))
	if uint32(l1) <= uint32(ml) {
		goto ct
	}
	ed = ea
	ee = ec + 1
cu:
	if ee <= ed {
		ea = ed
		eb = ee
		goto cr
	}
p:
	ef = 0
ag:
	m.StepsLeft = a
	return ef
a1:
	l8 = 24145344
	if uint32(l1) <= 65535 {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(b, _consts[132]))
	iH = 0
	if base.B2i32(dW == iH)|base.B2i32(dW <= iH) != 0 {
		goto q
	}
	mc = *(*int32)(unsafe.Add(b, _consts[133]))
	dX = dW - 1
	dY = 0
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(uint32(dX+dY) >> 1)
	iI = mc + dZ<<3
	md = *(*int32)(unsafe.Add(b, uint32(iI)))
	if uint32(l1) < uint32(md) {
		goto cx
	}
	me = *(*int32)(unsafe.Add(b, uint32(iI)+4))
	if uint32(l1) <= uint32(me) {
		goto cy
	}
	d0 = dX
	d1 = dZ + 1
cz:
	if d1 <= d0 {
		dX = d0
		dY = d1
		goto cw
	}
q:
	d2 = 0
ah:
	m.StepsLeft = a
	return d2
a0:
	iB = 1
	iC = l1 - 8255
	if iB<<(uint(iC)%32)&2097155 != 0 {
		goto cA
	}
	iD = 0
cB:
	if base.B2i32(l1 == 95)|base.B2i32(l1 == 12539)|iD|(base.B2i32(uint32(l1-65075) < 2)|base.B2i32(uint32(l1-65101) < 3)|base.B2i32(l1 == 65343)) != 0 {
		goto cC
	}
	iE = base.B2i32(l1 == 65381)
cD:
	m.StepsLeft = a
	return iE
aZ:
	lW = 24136736
	if uint32(l1) <= 65535 {
		goto cE
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[134]))
	iz = 0
	if base.B2i32(dJ == iz)|base.B2i32(dJ <= iz) != 0 {
		goto r
	}
	l5 = *(*int32)(unsafe.Add(b, _consts[135]))
	dK = dJ - 1
	dL = 0
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dM = int32(uint32(dK+dL) >> 1)
	iA = l5 + dM<<3
	l6 = *(*int32)(unsafe.Add(b, uint32(iA)))
	if uint32(l1) < uint32(l6) {
		goto cG
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(iA)+4))
	if uint32(l1) <= uint32(l7) {
		goto cH
	}
	dN = dK
	dO = dM + 1
cI:
	if dO <= dN {
		dK = dN
		dL = dO
		goto cF
	}
r:
	dP = 0
ai:
	m.StepsLeft = a
	return dP
aY:
	lP = 24145224
	if uint32(l1) <= 65535 {
		goto cJ
	}
	dw = *(*int32)(unsafe.Add(b, _consts[136]))
	iv = 0
	if base.B2i32(dw == iv)|base.B2i32(dw <= iv) != 0 {
		goto s
	}
	lT = *(*int32)(unsafe.Add(b, _consts[137]))
	dx = dw - 1
	dy = 0
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(uint32(dx+dy) >> 1)
	iw = lT + dz<<3
	lU = *(*int32)(unsafe.Add(b, uint32(iw)))
	if uint32(l1) < uint32(lU) {
		goto cL
	}
	lV = *(*int32)(unsafe.Add(b, uint32(iw)+4))
	if uint32(l1) <= uint32(lV) {
		goto cM
	}
	dA = dx
	dB = dz + 1
cN:
	if dB <= dA {
		dx = dA
		dy = dB
		goto cK
	}
s:
	dC = 0
aj:
	m.StepsLeft = a
	return dC
aX:
	is = 3
	m.StepsLeft = a
	return base.B2i32(uint32(l1-5870) < uint32(is)) | base.B2i32(uint32(l1-12344) < uint32(is)) | (base.B2i32(l1 == 12295) | base.B2i32(uint32(l1-12321) < 9)) | base.B2i32(uint32(l1-8544) < 36) | base.B2i32(l1 == 66378)
aW:
	lI = 24136604
	if uint32(l1) <= 65535 {
		goto cO
	}
	dj = *(*int32)(unsafe.Add(b, _consts[138]))
	iq = 0
	if base.B2i32(dj == iq)|base.B2i32(dj <= iq) != 0 {
		goto t
	}
	lM = *(*int32)(unsafe.Add(b, _consts[139]))
	dk = dj - 1
	dl = 0
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = int32(uint32(dk+dl) >> 1)
	ir = lM + dm<<3
	lN = *(*int32)(unsafe.Add(b, uint32(ir)))
	if uint32(l1) < uint32(lN) {
		goto cQ
	}
	lO = *(*int32)(unsafe.Add(b, uint32(ir)+4))
	if uint32(l1) <= uint32(lO) {
		goto cR
	}
	dn = dk
	do = dm + 1
cS:
	if do <= dn {
		dk = dn
		dl = do
		goto cP
	}
t:
	dp = 0
ak:
	m.StepsLeft = a
	return dp
aV:
	lB = 24144992
	if uint32(l1) <= 65535 {
		goto cT
	}
	c6 = *(*int32)(unsafe.Add(b, _consts[140]))
	im = 0
	if base.B2i32(c6 == im)|base.B2i32(c6 <= im) != 0 {
		goto u
	}
	lF = *(*int32)(unsafe.Add(b, _consts[141]))
	c7 = c6 - 1
	c8 = 0
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c9 = int32(uint32(c7+c8) >> 1)
	in = lF + c9<<3
	lG = *(*int32)(unsafe.Add(b, uint32(in)))
	if uint32(l1) < uint32(lG) {
		goto cV
	}
	lH = *(*int32)(unsafe.Add(b, uint32(in)+4))
	if uint32(l1) <= uint32(lH) {
		goto cW
	}
	da = c7
	db = c9 + 1
cX:
	if db <= da {
		c7 = da
		c8 = db
		goto cU
	}
u:
	dc = 0
al:
	m.StepsLeft = a
	return dc
aU:
	if base.B2i32(l1 == 1758)|base.B2i32(uint32(l1-1160) < 2)|base.B2i32(uint32(l1-8413) < 4) != 0 {
		f = 1
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(uint32(l1-8418) < 3)
aT:
	lu = 24144728
	if uint32(l1) <= 65535 {
		goto cY
	}
	cT = *(*int32)(unsafe.Add(b, _consts[142]))
	ii = 0
	if base.B2i32(cT == ii)|base.B2i32(cT <= ii) != 0 {
		goto v
	}
	ly = *(*int32)(unsafe.Add(b, _consts[143]))
	cU = cT - 1
	cV = 0
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(uint32(cU+cV) >> 1)
	ij = ly + cW<<3
	lz = *(*int32)(unsafe.Add(b, uint32(ij)))
	if uint32(l1) < uint32(lz) {
		goto c0
	}
	lA = *(*int32)(unsafe.Add(b, uint32(ij)+4))
	if uint32(l1) <= uint32(lA) {
		goto c1
	}
	cX = cU
	cY = cW + 1
c2:
	if cY <= cX {
		cU = cX
		cV = cY
		goto cZ
	}
v:
	cZ = 0
am:
	m.StepsLeft = a
	return cZ
aS:
	ln = 24144240
	if uint32(l1) <= 65535 {
		goto c3
	}
	cG = *(*int32)(unsafe.Add(b, _consts[144]))
	id = 0
	if base.B2i32(cG == id)|base.B2i32(cG <= id) != 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(b, _consts[145]))
	cH = cG - 1
	cI = 0
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(uint32(cH+cI) >> 1)
	ie = lr + cJ<<3
	ls = *(*int32)(unsafe.Add(b, uint32(ie)))
	if uint32(l1) < uint32(ls) {
		goto c5
	}
	lt = *(*int32)(unsafe.Add(b, uint32(ie)+4))
	if uint32(l1) <= uint32(lt) {
		goto c6
	}
	cK = cH
	cL = cJ + 1
c7:
	if cL <= cK {
		cH = cK
		cI = cL
		goto c4
	}
w:
	cM = 0
an:
	m.StepsLeft = a
	return cM
aR:
	lg = 24143712
	if uint32(l1) <= 65535 {
		goto c8
	}
	ct = *(*int32)(unsafe.Add(b, _consts[146]))
	h9 = 0
	if base.B2i32(ct == h9)|base.B2i32(ct <= h9) != 0 {
		goto x
	}
	lk = *(*int32)(unsafe.Add(b, _consts[147]))
	cu = ct - 1
	cv = 0
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(uint32(cu+cv) >> 1)
	ia = lk + cw<<3
	ll = *(*int32)(unsafe.Add(b, uint32(ia)))
	if uint32(l1) < uint32(ll) {
		goto da
	}
	lm = *(*int32)(unsafe.Add(b, uint32(ia)+4))
	if uint32(l1) <= uint32(lm) {
		goto db
	}
	cx = cu
	cy = cw + 1
dc:
	if cy <= cx {
		cu = cx
		cv = cy
		goto c9
	}
x:
	cz = 0
ao:
	m.StepsLeft = a
	return cz
aQ:
	k9 = 24142688
	if uint32(l1) <= 65535 {
		goto dd
	}
	cg = *(*int32)(unsafe.Add(b, _consts[148]))
	h5 = 0
	if base.B2i32(cg == h5)|base.B2i32(cg <= h5) != 0 {
		goto y
	}
	ld = *(*int32)(unsafe.Add(b, _consts[149]))
	ch = cg - 1
	ci = 0
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(uint32(ch+ci) >> 1)
	h6 = ld + cj<<3
	le = *(*int32)(unsafe.Add(b, uint32(h6)))
	if uint32(l1) < uint32(le) {
		goto df
	}
	lf = *(*int32)(unsafe.Add(b, uint32(h6)+4))
	if uint32(l1) <= uint32(lf) {
		goto dg
	}
	ck = ch
	cl = cj + 1
dh:
	if cl <= ck {
		ch = ck
		ci = cl
		goto de
	}
y:
	cm = 0
ap:
	m.StepsLeft = a
	return cm
aP:
	k2 = 24142584
	if uint32(l1) <= 65535 {
		goto di
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[150]))
	h1 = 0
	if base.B2i32(b3 == h1)|base.B2i32(b3 <= h1) != 0 {
		goto z
	}
	k6 = *(*int32)(unsafe.Add(b, _consts[151]))
	b4 = b3 - 1
	b5 = 0
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(uint32(b4+b5) >> 1)
	h2 = k6 + b6<<3
	k7 = *(*int32)(unsafe.Add(b, uint32(h2)))
	if uint32(l1) < uint32(k7) {
		goto dk
	}
	k8 = *(*int32)(unsafe.Add(b, uint32(h2)+4))
	if uint32(l1) <= uint32(k8) {
		goto dl
	}
	b7 = b4
	b8 = b6 + 1
dm:
	if b8 <= b7 {
		b4 = b7
		b5 = b8
		goto dj
	}
z:
	b9 = 0
aq:
	m.StepsLeft = a
	return b9
aO:
	kV = 24142528
	if uint32(l1) <= 65535 {
		goto dn
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[152]))
	hX = 0
	if base.B2i32(bQ == hX)|base.B2i32(bQ <= hX) != 0 {
		goto A
	}
	kZ = *(*int32)(unsafe.Add(b, _consts[153]))
	bR = bQ - 1
	bS = 0
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(uint32(bR+bS) >> 1)
	hY = kZ + bT<<3
	k0 = *(*int32)(unsafe.Add(b, uint32(hY)))
	if uint32(l1) < uint32(k0) {
		goto dp
	}
	k1 = *(*int32)(unsafe.Add(b, uint32(hY)+4))
	if uint32(l1) <= uint32(k1) {
		goto dq
	}
	bU = bR
	bV = bT + 1
dr:
	if bV <= bU {
		bR = bU
		bS = bV
		goto do
	}
A:
	bW = 0
ar:
	m.StepsLeft = a
	return bW
aN:
	kO = 24140696
	if uint32(l1) <= 65535 {
		goto ds
	}
	bD = *(*int32)(unsafe.Add(b, _consts[154]))
	hT = 0
	if base.B2i32(bD == hT)|base.B2i32(bD <= hT) != 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(b, _consts[155]))
	bE = bD - 1
	bF = 0
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(uint32(bE+bF) >> 1)
	hU = kS + bG<<3
	kT = *(*int32)(unsafe.Add(b, uint32(hU)))
	if uint32(l1) < uint32(kT) {
		goto du
	}
	kU = *(*int32)(unsafe.Add(b, uint32(hU)+4))
	if uint32(l1) <= uint32(kU) {
		goto dv
	}
	bH = bE
	bI = bG + 1
dw:
	if bI <= bH {
		bE = bH
		bF = bI
		goto dt
	}
B:
	bJ = 0
as:
	m.StepsLeft = a
	return bJ
aM:
	kH = 24138864
	if uint32(l1) <= 65535 {
		goto dx
	}
	bq = *(*int32)(unsafe.Add(b, _consts[156]))
	hP = 0
	if base.B2i32(bq == hP)|base.B2i32(bq <= hP) != 0 {
		goto C
	}
	kL = *(*int32)(unsafe.Add(b, _consts[157]))
	br = bq - 1
	bs = 0
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(uint32(br+bs) >> 1)
	hQ = kL + bt<<3
	kM = *(*int32)(unsafe.Add(b, uint32(hQ)))
	if uint32(l1) < uint32(kM) {
		goto dz
	}
	kN = *(*int32)(unsafe.Add(b, uint32(hQ)+4))
	if uint32(l1) <= uint32(kN) {
		goto dA
	}
	bu = br
	bv = bt + 1
dB:
	if bv <= bu {
		br = bu
		bs = bv
		goto dy
	}
C:
	bw = 0
at:
	m.StepsLeft = a
	return bw
aL:
	kA = 24137320
	if uint32(l1) <= 65535 {
		goto dC
	}
	bd = *(*int32)(unsafe.Add(b, _consts[158]))
	hL = 0
	if base.B2i32(bd == hL)|base.B2i32(bd <= hL) != 0 {
		goto D
	}
	kE = *(*int32)(unsafe.Add(b, _consts[159]))
	be = bd - 1
	bf = 0
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(uint32(be+bf) >> 1)
	hM = kE + bg<<3
	kF = *(*int32)(unsafe.Add(b, uint32(hM)))
	if uint32(l1) < uint32(kF) {
		goto dE
	}
	kG = *(*int32)(unsafe.Add(b, uint32(hM)+4))
	if uint32(l1) <= uint32(kG) {
		goto dF
	}
	bh = be
	bi = bg + 1
dG:
	if bi <= bh {
		be = bh
		bf = bi
		goto dD
	}
D:
	bj = 0
au:
	m.StepsLeft = a
	return bj
R:
	kf = 24136736
	if uint32(l1) <= 65535 {
		goto dH
	}
	aC = *(*int32)(unsafe.Add(b, _consts[134]))
	hz = 0
	if base.B2i32(aC == hz)|base.B2i32(aC <= hz) != 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(b, _consts[135]))
	aD = aC - 1
	aE = 0
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(uint32(aD+aE) >> 1)
	hA = kj + aF<<3
	kk = *(*int32)(unsafe.Add(b, uint32(hA)))
	if uint32(l1) < uint32(kk) {
		goto dJ
	}
	kl = *(*int32)(unsafe.Add(b, uint32(hA)+4))
	if uint32(l1) <= uint32(kl) {
		goto dK
	}
	aG = aD
	aH = aF + 1
dL:
	if aH <= aG {
		aD = aG
		aE = aH
		goto dI
	}
E:
	n = 0
av:
	if n != 0 {
		c = n
		d = l
		goto a
	}
	km = 24137104
	if uint32(l1) <= 65535 {
		goto dM
	}
	aO = *(*int32)(unsafe.Add(b, _consts[124]))
	hD = 0
	if base.B2i32(aO == hD)|base.B2i32(aO <= hD) != 0 {
		goto F
	}
	kq = *(*int32)(unsafe.Add(b, _consts[125]))
	aP = aO - 1
	aQ = 0
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(uint32(aP+aQ) >> 1)
	hE = kq + aR<<3
	kr = *(*int32)(unsafe.Add(b, uint32(hE)))
	if uint32(l1) < uint32(kr) {
		goto dO
	}
	ks = *(*int32)(unsafe.Add(b, uint32(hE)+4))
	if uint32(l1) <= uint32(ks) {
		goto dP
	}
	aS = aP
	aT = aR + 1
dQ:
	if aT <= aS {
		aP = aS
		aQ = aT
		goto dN
	}
F:
	o = 0
aw:
	if o != 0 {
		c = o
		d = l
		goto a
	}
	kt = 24137156
	if uint32(l1) <= 65535 {
		goto dR
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[112]))
	hH = 0
	if base.B2i32(a0 == hH)|base.B2i32(a0 <= hH) != 0 {
		goto G
	}
	kx = *(*int32)(unsafe.Add(b, _consts[113]))
	a1 = a0 - 1
	a2 = 0
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(uint32(a1+a2) >> 1)
	hI = kx + a3<<3
	ky = *(*int32)(unsafe.Add(b, uint32(hI)))
	if uint32(l1) < uint32(ky) {
		goto dT
	}
	kz = *(*int32)(unsafe.Add(b, uint32(hI)+4))
	if uint32(l1) <= uint32(kz) {
		goto dU
	}
	a4 = a1
	a5 = a3 + 1
dV:
	if a5 <= a4 {
		a1 = a4
		a2 = a5
		goto dS
	}
G:
	a6 = 0
ax:
	c = a6
	d = l
	goto a
aK:
	l = 1
	goto R
Q:
	j8 = 24136604
	if uint32(l1) <= 65535 {
		goto dW
	}
	ap = *(*int32)(unsafe.Add(b, _consts[138]))
	hv = 0
	if base.B2i32(ap == hv)|base.B2i32(ap <= hv) != 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(b, _consts[139]))
	aq = ap - 1
	ar = 0
dX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(uint32(aq+ar) >> 1)
	hw = kc + as<<3
	kd = *(*int32)(unsafe.Add(b, uint32(hw)))
	if uint32(l1) < uint32(kd) {
		goto dY
	}
	ke = *(*int32)(unsafe.Add(b, uint32(hw)+4))
	if uint32(l1) <= uint32(ke) {
		goto dZ
	}
	at = aq
	au = as + 1
d0:
	if au <= at {
		aq = at
		ar = au
		goto dX
	}
H:
	av = 0
ay:
	c = av
	d = hs
	goto a
aJ:
	hs = 1
	goto Q
P:
	if l1 <= 255 {
		goto d1
	}
	H = 1
	jU = 24099876
	if uint32(l1) <= 65535 {
		goto d2
	}
	P = *(*int32)(unsafe.Add(b, _consts[160]))
	hl = 0
	if base.B2i32(P == hl)|base.B2i32(P <= hl) != 0 {
		goto I
	}
	jY = *(*int32)(unsafe.Add(b, _consts[161]))
	Q = P - 1
	R = 0
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(uint32(Q+R) >> 1)
	hm = jY + S<<3
	jZ = *(*int32)(unsafe.Add(b, uint32(hm)))
	if uint32(l1) < uint32(jZ) {
		goto d4
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(hm)+4))
	if uint32(l1) <= uint32(j0) {
		goto d5
	}
	T = Q
	U = S + 1
d6:
	if U <= T {
		Q = T
		R = U
		goto d3
	}
I:
	V = 0
az:
	if V|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = H
		d = e
		goto a
	}
	j1 = 24100360
	if uint32(l1) <= 65535 {
		goto d7
	}
	ac = *(*int32)(unsafe.Add(b, _consts[162]))
	hp = 0
	if base.B2i32(ac == hp)|base.B2i32(ac <= hp) != 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(b, _consts[163]))
	ad = ac - 1
	ae = 0
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(uint32(ad+ae) >> 1)
	hq = j5 + af<<3
	j6 = *(*int32)(unsafe.Add(b, uint32(hq)))
	if uint32(l1) < uint32(j6) {
		goto d9
	}
	j7 = *(*int32)(unsafe.Add(b, uint32(hq)+4))
	if uint32(l1) <= uint32(j7) {
		goto ea
	}
	ag = ad
	ah = af + 1
eb:
	if ah <= ag {
		ad = ag
		ae = ah
		goto d8
	}
J:
	ai = 0
aA:
	if ai != 0 {
		c = H
		d = e
		goto a
	}
	k = H
ec:
	hr = l1 - 45
	if uint32(hr) <= 13 {
		goto bn
	}
	goto S
aI:
	e = 1
	goto P
O:
	if l1 <= 255 {
		goto ed
	}
	jN = 24099876
	if uint32(l1) <= 65535 {
		goto ee
	}
	z = *(*int32)(unsafe.Add(b, _consts[160]))
	hh = 0
	if base.B2i32(z == hh)|base.B2i32(z <= hh) != 0 {
		goto K
	}
	jR = *(*int32)(unsafe.Add(b, _consts[161]))
	A = z - 1
	B = 0
ef:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(uint32(A+B) >> 1)
	hi = jR + C<<3
	jS = *(*int32)(unsafe.Add(b, uint32(hi)))
	if uint32(l1) < uint32(jS) {
		goto eg
	}
	jT = *(*int32)(unsafe.Add(b, uint32(hi)+4))
	if uint32(l1) <= uint32(jT) {
		goto eh
	}
	D = A
	E = C + 1
ei:
	if E <= D {
		A = D
		B = E
		goto ef
	}
K:
	F = 0
aB:
	if F|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = 1
		d = i
		goto a
	}
ej:
	c = base.B2i32(l1 == 58)
	d = i
	goto a
aH:
	i = 1
	goto O
N:
	if uint32(l1) <= 13 {
		goto ek
	}
el:
	c = base.B2i32(l1 == 32)
	d = s
	goto a
aG:
	s = 1
	goto N
aE:
	m.StepsLeft = a
	return base.B2i32(l1 <= l3) & base.B2i32(l2 <= l1)
aF:
	m.StepsLeft = a
	return base.B2i32(l1 != 10) & base.B2i32(l1 != 13)
ek:
	hd = 1
	if hd<<(uint(l1)%32)&9728 != 0 {
		c = hd
		d = s
		goto a
	}
	goto el
ed:
	he = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(l1 == 95)|base.B2i32(247 < l1)) != 0 {
		c = he
		d = i
		goto a
	}
	if 31 <= uint32(l1-216) {
		goto ej
	}
	c = he
	d = i
	goto a
ee:
	t = *(*int32)(unsafe.Add(b, _consts[164]))
	hf = 0
	if base.B2i32(t == hf)|base.B2i32(t <= hf) != 0 {
		goto K
	}
	jO = *(*int32)(unsafe.Add(b, _consts[165]))
	u = t - 1
	v = 0
em:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(uint32(u+v) >> 1)
	hg = jO + w<<2
	jP = int32(*(*uint16)(unsafe.Add(b, uint32(hg))))
	if l1 < jP {
		goto en
	}
	jQ = int32(*(*uint16)(unsafe.Add(b, uint32(hg)+2)))
	if uint32(l1&65535) <= uint32(jQ) {
		goto eo
	}
	x = u
	y = w + 1
ep:
	if y <= x {
		u = x
		v = y
		goto em
	}
	goto K
en:
	x = w - 1
	y = v
	goto ep
eo:
	F = 1
	goto aB
eg:
	D = C - 1
	E = B
	goto ei
eh:
	F = 1
	goto aB
d1:
	G = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(uint32(l1-48) < 10)|base.B2i32(247 < l1)) != 0 {
		c = G
		d = e
		goto a
	}
	if 31 <= uint32(l1-216) {
		k = G
		goto ec
	}
	c = G
	d = e
	goto a
d2:
	I = *(*int32)(unsafe.Add(b, _consts[164]))
	hj = 0
	if base.B2i32(I == hj)|base.B2i32(I <= hj) != 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(b, _consts[165]))
	J = I - 1
	K = 0
eq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(uint32(J+K) >> 1)
	hk = jV + L<<2
	jW = int32(*(*uint16)(unsafe.Add(b, uint32(hk))))
	if l1 < jW {
		goto er
	}
	jX = int32(*(*uint16)(unsafe.Add(b, uint32(hk)+2)))
	if uint32(l1&65535) <= uint32(jX) {
		goto es
	}
	N = J
	O = L + 1
et:
	if O <= N {
		J = N
		K = O
		goto eq
	}
	goto I
er:
	N = L - 1
	O = K
	goto et
es:
	V = 1
	goto az
d4:
	T = S - 1
	U = R
	goto d6
d5:
	V = 1
	goto az
d7:
	W = *(*int32)(unsafe.Add(b, _consts[166]))
	hn = 0
	if base.B2i32(W == hn)|base.B2i32(W <= hn) != 0 {
		goto J
	}
	j2 = *(*int32)(unsafe.Add(b, _consts[167]))
	X = W - 1
	Y = 0
eu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(uint32(X+Y) >> 1)
	ho = j2 + Z<<2
	j3 = int32(*(*uint16)(unsafe.Add(b, uint32(ho))))
	if l1 < j3 {
		goto ev
	}
	j4 = int32(*(*uint16)(unsafe.Add(b, uint32(ho)+2)))
	if uint32(l1&65535) <= uint32(j4) {
		goto ew
	}
	aa = X
	ab = Z + 1
ex:
	if ab <= aa {
		X = aa
		Y = ab
		goto eu
	}
	goto J
ev:
	aa = Z - 1
	ab = Y
	goto ex
ew:
	ai = 1
	goto aA
d9:
	ag = af - 1
	ah = ae
	goto eb
ea:
	ai = 1
	goto aA
dW:
	aj = *(*int32)(unsafe.Add(b, _consts[168]))
	ht = 0
	if base.B2i32(aj == ht)|base.B2i32(aj <= ht) != 0 {
		goto H
	}
	j9 = *(*int32)(unsafe.Add(b, _consts[169]))
	ak = aj - 1
	al = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(uint32(ak+al) >> 1)
	hu = j9 + am<<2
	ka = int32(*(*uint16)(unsafe.Add(b, uint32(hu))))
	if l1 < ka {
		goto ez
	}
	kb = int32(*(*uint16)(unsafe.Add(b, uint32(hu)+2)))
	if uint32(l1&65535) <= uint32(kb) {
		goto eA
	}
	an = ak
	ao = am + 1
eB:
	if ao <= an {
		ak = an
		al = ao
		goto ey
	}
	goto H
ez:
	an = am - 1
	ao = al
	goto eB
eA:
	av = 1
	goto ay
dY:
	at = as - 1
	au = ar
	goto d0
dZ:
	av = 1
	goto ay
dH:
	aw = *(*int32)(unsafe.Add(b, _consts[170]))
	hx = 0
	if base.B2i32(aw == hx)|base.B2i32(aw <= hx) != 0 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(b, _consts[171]))
	ax = aw - 1
	ay = 0
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(uint32(ax+ay) >> 1)
	hy = kg + az<<2
	kh = int32(*(*uint16)(unsafe.Add(b, uint32(hy))))
	if l1 < kh {
		goto eD
	}
	ki = int32(*(*uint16)(unsafe.Add(b, uint32(hy)+2)))
	if uint32(l1&65535) <= uint32(ki) {
		goto eE
	}
	aA = ax
	aB = az + 1
eF:
	if aB <= aA {
		ax = aA
		ay = aB
		goto eC
	}
	goto E
eD:
	aA = az - 1
	aB = ay
	goto eF
eE:
	n = 1
	goto av
dJ:
	aG = aF - 1
	aH = aE
	goto dL
dK:
	n = 1
	goto av
dM:
	aI = *(*int32)(unsafe.Add(b, _consts[172]))
	hB = 0
	if base.B2i32(aI == hB)|base.B2i32(aI <= hB) != 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(b, _consts[173]))
	aJ = aI - 1
	aK = 0
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(aJ+aK) >> 1)
	hC = kn + aL<<2
	ko = int32(*(*uint16)(unsafe.Add(b, uint32(hC))))
	if l1 < ko {
		goto eH
	}
	kp = int32(*(*uint16)(unsafe.Add(b, uint32(hC)+2)))
	if uint32(l1&65535) <= uint32(kp) {
		goto eI
	}
	aM = aJ
	aN = aL + 1
eJ:
	if aN <= aM {
		aJ = aM
		aK = aN
		goto eG
	}
	goto F
eH:
	aM = aL - 1
	aN = aK
	goto eJ
eI:
	o = 1
	goto aw
dO:
	aS = aR - 1
	aT = aQ
	goto dQ
dP:
	o = 1
	goto aw
dR:
	aU = *(*int32)(unsafe.Add(b, _consts[174]))
	hF = 0
	if base.B2i32(aU == hF)|base.B2i32(aU <= hF) != 0 {
		goto G
	}
	ku = *(*int32)(unsafe.Add(b, _consts[175]))
	aV = aU - 1
	aW = 0
eK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(uint32(aV+aW) >> 1)
	hG = ku + aX<<2
	kv = int32(*(*uint16)(unsafe.Add(b, uint32(hG))))
	if l1 < kv {
		goto eL
	}
	kw = int32(*(*uint16)(unsafe.Add(b, uint32(hG)+2)))
	if uint32(l1&65535) <= uint32(kw) {
		goto eM
	}
	aY = aV
	aZ = aX + 1
eN:
	if aZ <= aY {
		aV = aY
		aW = aZ
		goto eK
	}
	goto G
eL:
	aY = aX - 1
	aZ = aW
	goto eN
eM:
	a6 = 1
	goto ax
dT:
	a4 = a3 - 1
	a5 = a2
	goto dV
dU:
	a6 = 1
	goto ax
dC:
	a7 = *(*int32)(unsafe.Add(b, _consts[176]))
	hJ = 0
	if base.B2i32(a7 == hJ)|base.B2i32(a7 <= hJ) != 0 {
		goto D
	}
	kB = *(*int32)(unsafe.Add(b, _consts[177]))
	a8 = a7 - 1
	a9 = 0
eO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(uint32(a8+a9) >> 1)
	hK = kB + ba<<2
	kC = int32(*(*uint16)(unsafe.Add(b, uint32(hK))))
	if l1 < kC {
		goto eP
	}
	kD = int32(*(*uint16)(unsafe.Add(b, uint32(hK)+2)))
	if uint32(l1&65535) <= uint32(kD) {
		goto eQ
	}
	bb = a8
	bc = ba + 1
eR:
	if bc <= bb {
		a8 = bb
		a9 = bc
		goto eO
	}
	goto D
eP:
	bb = ba - 1
	bc = a9
	goto eR
eQ:
	bj = 1
	goto au
dE:
	bh = bg - 1
	bi = bf
	goto dG
dF:
	bj = 1
	goto au
dx:
	bk = *(*int32)(unsafe.Add(b, _consts[178]))
	hN = 0
	if base.B2i32(bk == hN)|base.B2i32(bk <= hN) != 0 {
		goto C
	}
	kI = *(*int32)(unsafe.Add(b, _consts[179]))
	bl = bk - 1
	bm = 0
eS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(uint32(bl+bm) >> 1)
	hO = kI + bn<<2
	kJ = int32(*(*uint16)(unsafe.Add(b, uint32(hO))))
	if l1 < kJ {
		goto eT
	}
	kK = int32(*(*uint16)(unsafe.Add(b, uint32(hO)+2)))
	if uint32(l1&65535) <= uint32(kK) {
		goto eU
	}
	bo = bl
	bp = bn + 1
eV:
	if bp <= bo {
		bl = bo
		bm = bp
		goto eS
	}
	goto C
eT:
	bo = bn - 1
	bp = bm
	goto eV
eU:
	bw = 1
	goto at
dz:
	bu = bt - 1
	bv = bs
	goto dB
dA:
	bw = 1
	goto at
ds:
	bx = *(*int32)(unsafe.Add(b, _consts[180]))
	hR = 0
	if base.B2i32(bx == hR)|base.B2i32(bx <= hR) != 0 {
		goto B
	}
	kP = *(*int32)(unsafe.Add(b, _consts[181]))
	by = bx - 1
	bz = 0
eW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(uint32(by+bz) >> 1)
	hS = kP + bA<<2
	kQ = int32(*(*uint16)(unsafe.Add(b, uint32(hS))))
	if l1 < kQ {
		goto eX
	}
	kR = int32(*(*uint16)(unsafe.Add(b, uint32(hS)+2)))
	if uint32(l1&65535) <= uint32(kR) {
		goto eY
	}
	bB = by
	bC = bA + 1
eZ:
	if bC <= bB {
		by = bB
		bz = bC
		goto eW
	}
	goto B
eX:
	bB = bA - 1
	bC = bz
	goto eZ
eY:
	bJ = 1
	goto as
du:
	bH = bG - 1
	bI = bF
	goto dw
dv:
	bJ = 1
	goto as
dn:
	bK = *(*int32)(unsafe.Add(b, _consts[182]))
	hV = 0
	if base.B2i32(bK == hV)|base.B2i32(bK <= hV) != 0 {
		goto A
	}
	kW = *(*int32)(unsafe.Add(b, _consts[183]))
	bL = bK - 1
	bM = 0
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(uint32(bL+bM) >> 1)
	hW = kW + bN<<2
	kX = int32(*(*uint16)(unsafe.Add(b, uint32(hW))))
	if l1 < kX {
		goto e1
	}
	kY = int32(*(*uint16)(unsafe.Add(b, uint32(hW)+2)))
	if uint32(l1&65535) <= uint32(kY) {
		goto e2
	}
	bO = bL
	bP = bN + 1
e3:
	if bP <= bO {
		bL = bO
		bM = bP
		goto e0
	}
	goto A
e1:
	bO = bN - 1
	bP = bM
	goto e3
e2:
	bW = 1
	goto ar
dp:
	bU = bT - 1
	bV = bS
	goto dr
dq:
	bW = 1
	goto ar
di:
	bX = *(*int32)(unsafe.Add(b, _consts[184]))
	hZ = 0
	if base.B2i32(bX == hZ)|base.B2i32(bX <= hZ) != 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(b, _consts[185]))
	bY = bX - 1
	bZ = 0
e4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(uint32(bY+bZ) >> 1)
	h0 = k3 + b0<<2
	k4 = int32(*(*uint16)(unsafe.Add(b, uint32(h0))))
	if l1 < k4 {
		goto e5
	}
	k5 = int32(*(*uint16)(unsafe.Add(b, uint32(h0)+2)))
	if uint32(l1&65535) <= uint32(k5) {
		goto e6
	}
	b1 = bY
	b2 = b0 + 1
e7:
	if b2 <= b1 {
		bY = b1
		bZ = b2
		goto e4
	}
	goto z
e5:
	b1 = b0 - 1
	b2 = bZ
	goto e7
e6:
	b9 = 1
	goto aq
dk:
	b7 = b6 - 1
	b8 = b5
	goto dm
dl:
	b9 = 1
	goto aq
dd:
	ca = *(*int32)(unsafe.Add(b, _consts[186]))
	h3 = 0
	if base.B2i32(ca == h3)|base.B2i32(ca <= h3) != 0 {
		goto y
	}
	la = *(*int32)(unsafe.Add(b, _consts[187]))
	cb = ca - 1
	cc = 0
e8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(uint32(cb+cc) >> 1)
	h4 = la + cd<<2
	lb = int32(*(*uint16)(unsafe.Add(b, uint32(h4))))
	if l1 < lb {
		goto e9
	}
	lc = int32(*(*uint16)(unsafe.Add(b, uint32(h4)+2)))
	if uint32(l1&65535) <= uint32(lc) {
		goto fa
	}
	ce = cb
	cf = cd + 1
fb:
	if cf <= ce {
		cb = ce
		cc = cf
		goto e8
	}
	goto y
e9:
	ce = cd - 1
	cf = cc
	goto fb
fa:
	cm = 1
	goto ap
df:
	ck = cj - 1
	cl = ci
	goto dh
dg:
	cm = 1
	goto ap
c8:
	cn = *(*int32)(unsafe.Add(b, _consts[188]))
	h7 = 0
	if base.B2i32(cn == h7)|base.B2i32(cn <= h7) != 0 {
		goto x
	}
	lh = *(*int32)(unsafe.Add(b, _consts[189]))
	co = cn - 1
	cp = 0
fc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(uint32(co+cp) >> 1)
	h8 = lh + cq<<2
	li = int32(*(*uint16)(unsafe.Add(b, uint32(h8))))
	if l1 < li {
		goto fd
	}
	lj = int32(*(*uint16)(unsafe.Add(b, uint32(h8)+2)))
	if uint32(l1&65535) <= uint32(lj) {
		goto fe
	}
	cr = co
	cs = cq + 1
ff:
	if cs <= cr {
		co = cr
		cp = cs
		goto fc
	}
	goto x
fd:
	cr = cq - 1
	cs = cp
	goto ff
fe:
	cz = 1
	goto ao
da:
	cx = cw - 1
	cy = cv
	goto dc
db:
	cz = 1
	goto ao
c3:
	cA = *(*int32)(unsafe.Add(b, _consts[190]))
	ib = 0
	if base.B2i32(cA == ib)|base.B2i32(cA <= ib) != 0 {
		goto w
	}
	lo = *(*int32)(unsafe.Add(b, _consts[191]))
	cB = cA - 1
	cC = 0
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(uint32(cB+cC) >> 1)
	ic = lo + cD<<2
	lp = int32(*(*uint16)(unsafe.Add(b, uint32(ic))))
	if l1 < lp {
		goto fh
	}
	lq = int32(*(*uint16)(unsafe.Add(b, uint32(ic)+2)))
	if uint32(l1&65535) <= uint32(lq) {
		goto fi
	}
	cE = cB
	cF = cD + 1
fj:
	if cF <= cE {
		cB = cE
		cC = cF
		goto fg
	}
	goto w
fh:
	cE = cD - 1
	cF = cC
	goto fj
fi:
	cM = 1
	goto an
c5:
	cK = cJ - 1
	cL = cI
	goto c7
c6:
	cM = 1
	goto an
cY:
	cN = *(*int32)(unsafe.Add(b, _consts[192]))
	ig = 0
	if base.B2i32(cN == ig)|base.B2i32(cN <= ig) != 0 {
		goto v
	}
	lv = *(*int32)(unsafe.Add(b, _consts[193]))
	cO = cN - 1
	cP = 0
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(uint32(cO+cP) >> 1)
	ih = lv + cQ<<2
	lw = int32(*(*uint16)(unsafe.Add(b, uint32(ih))))
	if l1 < lw {
		goto fl
	}
	lx = int32(*(*uint16)(unsafe.Add(b, uint32(ih)+2)))
	if uint32(l1&65535) <= uint32(lx) {
		goto fm
	}
	cR = cO
	cS = cQ + 1
fn:
	if cS <= cR {
		cO = cR
		cP = cS
		goto fk
	}
	goto v
fl:
	cR = cQ - 1
	cS = cP
	goto fn
fm:
	cZ = 1
	goto am
c0:
	cX = cW - 1
	cY = cV
	goto c2
c1:
	cZ = 1
	goto am
cT:
	c0 = *(*int32)(unsafe.Add(b, _consts[194]))
	ik = 0
	if base.B2i32(c0 == ik)|base.B2i32(c0 <= ik) != 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(b, _consts[195]))
	c1 = c0 - 1
	c2 = 0
fo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = int32(uint32(c1+c2) >> 1)
	il = lC + c3<<2
	lD = int32(*(*uint16)(unsafe.Add(b, uint32(il))))
	if l1 < lD {
		goto fp
	}
	lE = int32(*(*uint16)(unsafe.Add(b, uint32(il)+2)))
	if uint32(l1&65535) <= uint32(lE) {
		goto fq
	}
	c4 = c1
	c5 = c3 + 1
fr:
	if c5 <= c4 {
		c1 = c4
		c2 = c5
		goto fo
	}
	goto u
fp:
	c4 = c3 - 1
	c5 = c2
	goto fr
fq:
	dc = 1
	goto al
cV:
	da = c9 - 1
	db = c8
	goto cX
cW:
	dc = 1
	goto al
cO:
	dd = *(*int32)(unsafe.Add(b, _consts[168]))
	io = 0
	if base.B2i32(dd == io)|base.B2i32(dd <= io) != 0 {
		goto t
	}
	lJ = *(*int32)(unsafe.Add(b, _consts[169]))
	de = dd - 1
	df = 0
fs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = int32(uint32(de+df) >> 1)
	ip = lJ + dg<<2
	lK = int32(*(*uint16)(unsafe.Add(b, uint32(ip))))
	if l1 < lK {
		goto ft
	}
	lL = int32(*(*uint16)(unsafe.Add(b, uint32(ip)+2)))
	if uint32(l1&65535) <= uint32(lL) {
		goto fu
	}
	dh = de
	di = dg + 1
fv:
	if di <= dh {
		de = dh
		df = di
		goto fs
	}
	goto t
ft:
	dh = dg - 1
	di = df
	goto fv
fu:
	dp = 1
	goto ak
cQ:
	dn = dm - 1
	do = dl
	goto cS
cR:
	dp = 1
	goto ak
cJ:
	dq = *(*int32)(unsafe.Add(b, _consts[196]))
	it = 0
	if base.B2i32(dq == it)|base.B2i32(dq <= it) != 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(b, _consts[197]))
	dr = dq - 1
	ds = 0
fw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = int32(uint32(dr+ds) >> 1)
	iu = lQ + dt<<2
	lR = int32(*(*uint16)(unsafe.Add(b, uint32(iu))))
	if l1 < lR {
		goto fx
	}
	lS = int32(*(*uint16)(unsafe.Add(b, uint32(iu)+2)))
	if uint32(l1&65535) <= uint32(lS) {
		goto fy
	}
	du = dr
	dv = dt + 1
fz:
	if dv <= du {
		dr = du
		ds = dv
		goto fw
	}
	goto s
fx:
	du = dt - 1
	dv = ds
	goto fz
fy:
	dC = 1
	goto aj
cL:
	dA = dz - 1
	dB = dy
	goto cN
cM:
	dC = 1
	goto aj
cE:
	dD = *(*int32)(unsafe.Add(b, _consts[170]))
	ix = 0
	if base.B2i32(dD == ix)|base.B2i32(dD <= ix) != 0 {
		goto r
	}
	lX = *(*int32)(unsafe.Add(b, _consts[171]))
	dE = dD - 1
	dF = 0
fA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dG = int32(uint32(dE+dF) >> 1)
	iy = lX + dG<<2
	lY = int32(*(*uint16)(unsafe.Add(b, uint32(iy))))
	if l1 < lY {
		goto fB
	}
	lZ = int32(*(*uint16)(unsafe.Add(b, uint32(iy)+2)))
	if uint32(l1&65535) <= uint32(lZ) {
		goto fC
	}
	dH = dE
	dI = dG + 1
fD:
	if dI <= dH {
		dE = dH
		dF = dI
		goto fA
	}
	goto r
fB:
	dH = dG - 1
	dI = dF
	goto fD
fC:
	dP = 1
	goto ai
cG:
	dN = dM - 1
	dO = dL
	goto cI
cH:
	dP = 1
	goto ai
cA:
	iD = base.B2i32(uint32(iC) <= 21)
	goto cB
cC:
	iE = iB
	goto cD
cv:
	dQ = *(*int32)(unsafe.Add(b, _consts[198]))
	iF = 0
	if base.B2i32(dQ == iF)|base.B2i32(dQ <= iF) != 0 {
		goto q
	}
	l9 = *(*int32)(unsafe.Add(b, _consts[199]))
	dR = dQ - 1
	dS = 0
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(uint32(dR+dS) >> 1)
	iG = l9 + dT<<2
	ma = int32(*(*uint16)(unsafe.Add(b, uint32(iG))))
	if l1 < ma {
		goto fF
	}
	mb = int32(*(*uint16)(unsafe.Add(b, uint32(iG)+2)))
	if uint32(l1&65535) <= uint32(mb) {
		goto fG
	}
	dU = dR
	dV = dT + 1
fH:
	if dV <= dU {
		dR = dU
		dS = dV
		goto fE
	}
	goto q
fF:
	dU = dT - 1
	dV = dS
	goto fH
fG:
	d2 = 1
	goto ah
cx:
	d0 = dZ - 1
	d1 = dY
	goto cz
cy:
	d2 = 1
	goto ah
cq:
	d3 = *(*int32)(unsafe.Add(b, _consts[200]))
	iJ = 0
	if base.B2i32(d3 == iJ)|base.B2i32(d3 <= iJ) != 0 {
		goto p
	}
	mg = *(*int32)(unsafe.Add(b, _consts[201]))
	d4 = d3 - 1
	d5 = 0
fI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(uint32(d4+d5) >> 1)
	iK = mg + d6<<2
	mh = int32(*(*uint16)(unsafe.Add(b, uint32(iK))))
	if l1 < mh {
		goto fJ
	}
	mi = int32(*(*uint16)(unsafe.Add(b, uint32(iK)+2)))
	if uint32(l1&65535) <= uint32(mi) {
		goto fK
	}
	d7 = d4
	d8 = d6 + 1
fL:
	if d8 <= d7 {
		d4 = d7
		d5 = d8
		goto fI
	}
	goto p
fJ:
	d7 = d6 - 1
	d8 = d5
	goto fL
fK:
	ef = 1
	goto ag
cs:
	ed = ec - 1
	ee = eb
	goto cu
ct:
	ef = 1
	goto ag
cl:
	eg = *(*int32)(unsafe.Add(b, _consts[202]))
	iN = 0
	if base.B2i32(eg == iN)|base.B2i32(eg <= iN) != 0 {
		goto o
	}
	mn = *(*int32)(unsafe.Add(b, _consts[203]))
	eh = eg - 1
	ei = 0
fM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = int32(uint32(eh+ei) >> 1)
	iO = mn + ej<<2
	mo = int32(*(*uint16)(unsafe.Add(b, uint32(iO))))
	if l1 < mo {
		goto fN
	}
	mp = int32(*(*uint16)(unsafe.Add(b, uint32(iO)+2)))
	if uint32(l1&65535) <= uint32(mp) {
		goto fO
	}
	ek = eh
	el = ej + 1
fP:
	if el <= ek {
		eh = ek
		ei = el
		goto fM
	}
	goto o
fN:
	ek = ej - 1
	el = ei
	goto fP
fO:
	es = 1
	goto af
cn:
	eq = ep - 1
	er = eo
	goto cp
co:
	es = 1
	goto af
cf:
	eu = *(*int32)(unsafe.Add(b, _consts[204]))
	iT = 0
	if base.B2i32(eu == iT)|base.B2i32(eu <= iT) != 0 {
		goto n
	}
	mu = *(*int32)(unsafe.Add(b, _consts[205]))
	ev = eu - 1
	ew = 0
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(uint32(ev+ew) >> 1)
	iU = mu + ex<<2
	mv = int32(*(*uint16)(unsafe.Add(b, uint32(iU))))
	if l1 < mv {
		goto fR
	}
	mw = int32(*(*uint16)(unsafe.Add(b, uint32(iU)+2)))
	if uint32(l1&65535) <= uint32(mw) {
		goto fS
	}
	ey = ev
	ez = ex + 1
fT:
	if ez <= ey {
		ev = ey
		ew = ez
		goto fQ
	}
	goto n
fR:
	ey = ex - 1
	ez = ew
	goto fT
fS:
	eG = 1
	goto ae
ch:
	eE = eD - 1
	eF = eC
	goto cj
ci:
	eG = 1
	goto ae
ca:
	eH = *(*int32)(unsafe.Add(b, _consts[172]))
	iX = 0
	if base.B2i32(eH == iX)|base.B2i32(eH <= iX) != 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(b, _consts[173]))
	eI = eH - 1
	eJ = 0
fU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eK = int32(uint32(eI+eJ) >> 1)
	iY = mB + eK<<2
	mC = int32(*(*uint16)(unsafe.Add(b, uint32(iY))))
	if l1 < mC {
		goto fV
	}
	mD = int32(*(*uint16)(unsafe.Add(b, uint32(iY)+2)))
	if uint32(l1&65535) <= uint32(mD) {
		goto fW
	}
	eL = eI
	eM = eK + 1
fX:
	if eM <= eL {
		eI = eL
		eJ = eM
		goto fU
	}
	goto m
fV:
	eL = eK - 1
	eM = eJ
	goto fX
fW:
	eT = 1
	goto ad
cc:
	eR = eQ - 1
	eS = eP
	goto ce
cd:
	eT = 1
	goto ad
b8:
	if l1 == 32 {
		j = p
		goto d
	}
	if l1 != 160 {
		goto b9
	}
	j = p
	goto d
b3:
	eU = *(*int32)(unsafe.Add(b, _consts[206]))
	i1 = 0
	if base.B2i32(eU == i1)|base.B2i32(eU <= i1) != 0 {
		goto l
	}
	mI = *(*int32)(unsafe.Add(b, _consts[207]))
	eV = eU - 1
	eW = 0
fY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eX = int32(uint32(eV+eW) >> 1)
	i2 = mI + eX<<2
	mJ = int32(*(*uint16)(unsafe.Add(b, uint32(i2))))
	if l1 < mJ {
		goto fZ
	}
	mK = int32(*(*uint16)(unsafe.Add(b, uint32(i2)+2)))
	if uint32(l1&65535) <= uint32(mK) {
		goto f0
	}
	eY = eV
	eZ = eX + 1
f1:
	if eZ <= eY {
		eV = eY
		eW = eZ
		goto fY
	}
	goto l
fZ:
	eY = eX - 1
	eZ = eW
	goto f1
f0:
	e6 = 1
	goto ac
b5:
	e4 = e3 - 1
	e5 = e2
	goto b7
b6:
	e6 = 1
	goto ac
bY:
	e7 = *(*int32)(unsafe.Add(b, _consts[208]))
	i5 = 0
	if base.B2i32(e7 == i5)|base.B2i32(e7 <= i5) != 0 {
		goto k
	}
	mP = *(*int32)(unsafe.Add(b, _consts[209]))
	e8 = e7 - 1
	e9 = 0
f2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(uint32(e8+e9) >> 1)
	i6 = mP + fa<<2
	mQ = int32(*(*uint16)(unsafe.Add(b, uint32(i6))))
	if l1 < mQ {
		goto f3
	}
	mR = int32(*(*uint16)(unsafe.Add(b, uint32(i6)+2)))
	if uint32(l1&65535) <= uint32(mR) {
		goto f4
	}
	fb = e8
	fc = fa + 1
f5:
	if fc <= fb {
		e8 = fb
		e9 = fc
		goto f2
	}
	goto k
f3:
	fb = fa - 1
	fc = e9
	goto f5
f4:
	fj = 1
	goto ab
b0:
	fh = fg - 1
	fi = ff
	goto b2
b1:
	fj = 1
	goto ab
bT:
	fk = *(*int32)(unsafe.Add(b, _consts[210]))
	i9 = 0
	if base.B2i32(fk == i9)|base.B2i32(fk <= i9) != 0 {
		goto j
	}
	mW = *(*int32)(unsafe.Add(b, _consts[211]))
	fl = fk - 1
	fm = 0
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fn = int32(uint32(fl+fm) >> 1)
	ja = mW + fn<<2
	mX = int32(*(*uint16)(unsafe.Add(b, uint32(ja))))
	if l1 < mX {
		goto f7
	}
	mY = int32(*(*uint16)(unsafe.Add(b, uint32(ja)+2)))
	if uint32(l1&65535) <= uint32(mY) {
		goto f8
	}
	fo = fl
	fp = fn + 1
f9:
	if fp <= fo {
		fl = fo
		fm = fp
		goto f6
	}
	goto j
f7:
	fo = fn - 1
	fp = fm
	goto f9
f8:
	fw = 1
	goto aa
bV:
	fu = ft - 1
	fv = fs
	goto bX
bW:
	fw = 1
	goto aa
bO:
	fx = *(*int32)(unsafe.Add(b, _consts[212]))
	jd = 0
	if base.B2i32(fx == jd)|base.B2i32(fx <= jd) != 0 {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(b, _consts[213]))
	fy = fx - 1
	fz = 0
ga:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fA = int32(uint32(fy+fz) >> 1)
	je = m3 + fA<<2
	m4 = int32(*(*uint16)(unsafe.Add(b, uint32(je))))
	if l1 < m4 {
		goto gb
	}
	m5 = int32(*(*uint16)(unsafe.Add(b, uint32(je)+2)))
	if uint32(l1&65535) <= uint32(m5) {
		goto gc
	}
	fB = fy
	fC = fA + 1
gd:
	if fC <= fB {
		fy = fB
		fz = fC
		goto ga
	}
	goto i
gb:
	fB = fA - 1
	fC = fz
	goto gd
gc:
	fJ = 1
	goto Z
bQ:
	fH = fG - 1
	fI = fF
	goto bS
bR:
	fJ = 1
	goto Z
bJ:
	fK = *(*int32)(unsafe.Add(b, _consts[214]))
	jh = 0
	if base.B2i32(fK == jh)|base.B2i32(fK <= jh) != 0 {
		goto h
	}
	na = *(*int32)(unsafe.Add(b, _consts[215]))
	fL = fK - 1
	fM = 0
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = int32(uint32(fL+fM) >> 1)
	ji = na + fN<<2
	nb = int32(*(*uint16)(unsafe.Add(b, uint32(ji))))
	if l1 < nb {
		goto gf
	}
	nc = int32(*(*uint16)(unsafe.Add(b, uint32(ji)+2)))
	if uint32(l1&65535) <= uint32(nc) {
		goto gg
	}
	fO = fL
	fP = fN + 1
gh:
	if fP <= fO {
		fL = fO
		fM = fP
		goto ge
	}
	goto h
gf:
	fO = fN - 1
	fP = fM
	goto gh
gg:
	fW = 1
	goto Y
bL:
	fU = fT - 1
	fV = fS
	goto bN
bM:
	fW = 1
	goto Y
bE:
	fX = *(*int32)(unsafe.Add(b, _consts[174]))
	jl = 0
	if base.B2i32(fX == jl)|base.B2i32(fX <= jl) != 0 {
		goto g
	}
	nh = *(*int32)(unsafe.Add(b, _consts[175]))
	fY = fX - 1
	fZ = 0
gi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = int32(uint32(fY+fZ) >> 1)
	jm = nh + f0<<2
	ni = int32(*(*uint16)(unsafe.Add(b, uint32(jm))))
	if l1 < ni {
		goto gj
	}
	nj = int32(*(*uint16)(unsafe.Add(b, uint32(jm)+2)))
	if uint32(l1&65535) <= uint32(nj) {
		goto gk
	}
	f1 = fY
	f2 = f0 + 1
gl:
	if f2 <= f1 {
		fY = f1
		fZ = f2
		goto gi
	}
	goto g
gj:
	f1 = f0 - 1
	f2 = fZ
	goto gl
gk:
	f9 = 1
	goto X
bG:
	f7 = f6 - 1
	f8 = f5
	goto bI
bH:
	f9 = 1
	goto X
bz:
	ga = *(*int32)(unsafe.Add(b, _consts[216]))
	jp = 0
	if base.B2i32(ga == jp)|base.B2i32(ga <= jp) != 0 {
		goto f
	}
	no = *(*int32)(unsafe.Add(b, _consts[217]))
	gb = ga - 1
	gc = 0
gm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gd = int32(uint32(gb+gc) >> 1)
	jq = no + gd<<2
	np = int32(*(*uint16)(unsafe.Add(b, uint32(jq))))
	if l1 < np {
		goto gn
	}
	nq = int32(*(*uint16)(unsafe.Add(b, uint32(jq)+2)))
	if uint32(l1&65535) <= uint32(nq) {
		goto gp
	}
	ge = gb
	gf = gd + 1
gq:
	if gf <= ge {
		gb = ge
		gc = gf
		goto gm
	}
	goto f
gn:
	ge = gd - 1
	gf = gc
	goto gq
gp:
	gm = 1
	goto W
bB:
	gk = gj - 1
	gl = gi
	goto bD
bC:
	gm = 1
	goto W
bs:
	nu = base.B2i32(r < 0)
	if r < 0 {
		goto gr
	}
	gx = gq + 1
gs:
	if r < 0 {
		goto gt
	}
	gy = gp
gu:
	if gx <= gy {
		gn = gx
		gp = gy
		goto bq
	}
	jD = -1
	goto by
gr:
	gx = gn
	goto gs
gt:
	gy = gq - 1
	goto gu
bt:
	gz = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[218])))
	jz = 0
	if base.B2i32(gz == jz)|base.B2i32(gz <= jz) != 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[219])))
	gA = gz - 1
	gB = 0
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gC = int32(uint32(gA+gB) >> 1)
	jA = nv + gC<<2
	nw = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if l1 < nw {
		goto gw
	}
	nx = int32(*(*uint16)(unsafe.Add(b, uint32(jA)+2)))
	if uint32(l1&65535) <= uint32(nx) {
		goto gx
	}
	gD = gA
	gE = gC + 1
gy:
	if gE <= gD {
		gA = gD
		gB = gE
		goto gv
	}
	goto c
gw:
	gD = gC - 1
	gE = gB
	goto gy
gx:
	gL = 1
	goto V
bv:
	gJ = gI - 1
	gK = gH
	goto bx
bw:
	gL = 1
	goto V
bl:
	nB = 24100284
	if uint32(l1) <= 65535 {
		goto gz
	}
	gS = *(*int32)(unsafe.Add(b, _consts[220]))
	jH = 0
	if base.B2i32(gS == jH)|base.B2i32(gS <= jH) != 0 {
		goto L
	}
	nF = *(*int32)(unsafe.Add(b, _consts[221]))
	gT = gS - 1
	gU = 0
gA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gV = int32(uint32(gT+gU) >> 1)
	jI = nF + gV<<3
	nG = *(*int32)(unsafe.Add(b, uint32(jI)))
	if uint32(l1) < uint32(nG) {
		goto gB
	}
	nH = *(*int32)(unsafe.Add(b, uint32(jI)+4))
	if uint32(l1) <= uint32(nH) {
		goto gC
	}
	gW = gT
	gX = gV + 1
gD:
	if gX <= gW {
		gT = gW
		gU = gX
		goto gA
	}
L:
	gY = 0
aC:
	if gY != 0 {
		c = k
		d = e
		goto a
	}
	nI = 24100424
	if uint32(l1) <= 65535 {
		goto gE
	}
	g5 = *(*int32)(unsafe.Add(b, _consts[222]))
	jL = 0
	if base.B2i32(g5 == jL)|base.B2i32(g5 <= jL) != 0 {
		goto M
	}
	nM = *(*int32)(unsafe.Add(b, _consts[223]))
	g6 = g5 - 1
	g7 = 0
gF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g8 = int32(uint32(g6+g7) >> 1)
	jM = nM + g8<<3
	nN = *(*int32)(unsafe.Add(b, uint32(jM)))
	if uint32(l1) < uint32(nN) {
		goto gG
	}
	nO = *(*int32)(unsafe.Add(b, uint32(jM)+4))
	if uint32(l1) <= uint32(nO) {
		goto gH
	}
	g9 = g6
	ha = g8 + 1
gI:
	if ha <= g9 {
		g6 = g9
		g7 = ha
		goto gF
	}
M:
	hb = 0
aD:
	c = base.B2i32(hb != 0)
	d = e
	goto a
gz:
	gM = *(*int32)(unsafe.Add(b, _consts[224]))
	jF = 0
	if base.B2i32(gM == jF)|base.B2i32(gM <= jF) != 0 {
		goto L
	}
	nC = *(*int32)(unsafe.Add(b, _consts[225]))
	gN = gM - 1
	gO = 0
gJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gP = int32(uint32(gN+gO) >> 1)
	jG = nC + gP<<2
	nD = int32(*(*uint16)(unsafe.Add(b, uint32(jG))))
	if l1 < nD {
		goto gK
	}
	nE = int32(*(*uint16)(unsafe.Add(b, uint32(jG)+2)))
	if uint32(l1&65535) <= uint32(nE) {
		goto gL
	}
	gQ = gN
	gR = gP + 1
gM:
	if gR <= gQ {
		gN = gQ
		gO = gR
		goto gJ
	}
	goto L
gK:
	gQ = gP - 1
	gR = gO
	goto gM
gL:
	gY = 1
	goto aC
gB:
	gW = gV - 1
	gX = gU
	goto gD
gC:
	gY = 1
	goto aC
gE:
	gZ = *(*int32)(unsafe.Add(b, _consts[226]))
	jJ = 0
	if base.B2i32(gZ == jJ)|base.B2i32(gZ <= jJ) != 0 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(b, _consts[227]))
	g0 = gZ - 1
	g1 = 0
gN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g2 = int32(uint32(g0+g1) >> 1)
	jK = nJ + g2<<2
	nK = int32(*(*uint16)(unsafe.Add(b, uint32(jK))))
	if l1 < nK {
		goto gO
	}
	nL = int32(*(*uint16)(unsafe.Add(b, uint32(jK)+2)))
	if uint32(l1&65535) <= uint32(nL) {
		goto gP
	}
	g3 = g0
	g4 = g2 + 1
gQ:
	if g4 <= g3 {
		g0 = g3
		g1 = g4
		goto gN
	}
	goto M
gO:
	g3 = g2 - 1
	g4 = g1
	goto gQ
gP:
	hb = 1
	goto aD
gG:
	g9 = g8 - 1
	ha = g7
	goto gI
gH:
	hb = 1
	goto aD
}
func Fn13441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, fe, g, L, bS, ay, ff, az, N, i, Y, j, bT, x, fg, bU int32
	var aA, Z, aB, bV, bW, bX, bY, aC, bZ, b0, aD, b1, b2, aE, aF, aG int32
	var fh, b3, aa, aH, ab, b4, b5, b6, k, l, r, b7, b8, b9, ca, cb int32
	var cc, cd, y, ce, ac, O, ad, cf, aI, fi, aJ, P, n, ae, o, cg int32
	var z, fj, ch, aK, af, aL, ci, cj, ck, cl, aM, cm, cn, aN, co, cp int32
	var aO, aP, aQ, fk, cq, ag, aR, ah, cr, cs, ct, p, q, s, cu, cv int32
	var cw, cx, cy, cz, cA, A, cB, ai, aS, cC, fl, fm, fn, fo, cD, aT int32
	var G, fp, Q, cE, fq, cF, cG, u, fr, fs, ft, fu, fv, cH, R, H int32
	var cI, aU, I, fw, S, cJ, fx, cK, cL, v, fy, fz, fA, fB, fC, cM int32
	var J, aj, cN, fD, h, fE, cO, fF, T, cP, U, cQ, aV, cR, cS, B int32
	var cT, fG, aW, d, aX, ak, cU, fH, cV, fI, fJ, cW, fK, fL, cX, fM int32
	var fN, cY, fO, fP, cZ, fQ, aY, fR, fS, al, c0, fT, c1, fU, aZ, w int32
	var c2, V, fV, fW, a0, am, c3, fX, t, fY, c4, c5, c6, a1, c7, c8 int32
	var C, c9, fZ, a2, e, a3, an, da, f0, a4, f1, f2, db, dc, f3, dd int32
	var f4, f5, de, f6, f7, f8, df, dg, f9, ga, dh, di, gb, gc, a5, gd int32
	var ge, ao, dj, gf, gg, dk, D, dl, W, gh, gi, a6, ap, dm, gj, f int32
	var dn, a7, do, dp, E, dq, gk, a8, c, a9, aq, dr, gl, F, ds, dt int32
	var gm, gn, du, dv, gp, gq, dw, dx, gr, dy, ba, dz, bb, gs, gt, dA int32
	var dB, gu, dC, gv, gw, dD, dE, gx, dF, dG, dH, dI, gy, gz, dJ, dK int32
	var gA, gB, gC, gD, dL, dM, dN, gE, gF, dO, dP, gG, dQ, gH, gI, dR int32
	var dS, gJ, gK, dT, gL, gM, dU, dV, gN, gO, dW, dX, gP, gQ, dY, dZ int32
	var gR, gS, d0, d1, gT, d2, d3, gU, gV, d4, d5, gW, d6, bc, d7, gX int32
	var bd, d8, ar, d9, gY, ea, eb, ec, be, ed, gZ, bf, ee, bg, bh, bi int32
	var bj, g0, g1, as, ef, g2, g3, g4, eg, eh, g5, g6, ei, g7, ej, bk int32
	var g8, g9, ek, el, ha, em, hb, hc, en, eo, hd, ep, he, hf, eq, er int32
	var hg, hh, hi, hj, es, hk, hl, et, hm, bl, hn, ho, at, eu, hp, hq int32
	var hr, hs, ht, hu, ev, hv, hw, hx, hy, au, ew, hz, ex, ey, hA, hB int32
	var hC, hD, ez, hE, hF, av, eA, hG, X int32
	var hH, hI, bm, hJ, hK, eB, hL, bn, hM, bo, bp, eC, hN, hO, hP, aw int64
	var hQ, hR, ax, eD, bq, eE, hS, eF, br, eG, hT, eH, eI, bs, eJ, hU int64
	var hV, eK, eL, bt, eM, hW, bu, bv, hX, eN, bw, hY, bx, eO, hZ, eP int64
	var by, bz, h0, bA, eQ, h1, bB, eR, h2, bC, eS, h3, bD, eT, h4, bE int64
	var eU, h5, bF, eV, h6, bG, eW, h7, bH, h8, bI, eX, h9, bJ, eY, ia int64
	var eZ, e0, e1, bK, e2, ib, bL, e3, ic, bM, e4, id, bN, e5, ie, bO int64
	var e6, ig, bP, e7, ih, bQ, e8, ii, e9, fa, fb, bR, fc, ij, ik, fd int64
	_, _ = fg, fj
	K = 0
	fe = m.G0
	g = fe - 48
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if L == K {
		goto aD
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bS == 0 {
		goto aE
	}
	ce = bS
aF:
	ac = ce
aG:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ad = 0
	if O == ad {
		goto aH
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cf == 0 {
		goto aI
	}
	cB = cf
aJ:
	ai = cB
aK:
	aS = 1
	cC = 0
	if base.B2i32(base.B2i32(ac == 2)&base.B2i32(ai == aS) == cC)&(base.B2i32(ai != 2)|base.B2i32(uint32(aS) < uint32(ac-aS))) == cC {
		goto aL
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	fo = fn & 63487
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(fo)
	if ac == 2 {
		goto aM
	}
	H = K
aN:
	if l2&256 != 0 {
		goto aO
	}
	if ai != 2 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aU = l0 + 8
	I = 0
	fw = m.G0
	S = fw - 16
	m.G0 = S
	m.StepsLeft = b - 1
	cJ = Fn13586(m, cI, S+12, 64, I)
	a = m.M
	b = m.StepsLeft
	if cJ == I {
		J = I
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cK = fx + 5
	if 65536 <= uint32(cK) {
		goto aQ
	}
	cL = 0
	m.StepsLeft = b - 1
	v = Fn13424(m, cL, base.I64_extend_i32_u(cK))
	a = m.M
	b = m.StepsLeft
	if v == cL {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn13431(m, v, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fy = Fn13583(m, cI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13429(m, v, fy)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn13427(m, v, cJ, fz)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if fA == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	hI = Fn13426(m, v)
	a = m.M
	b = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	fC = Fn13467(m, 25461, base.I32_wrap_i64(hI)&65535, fB)
	a = m.M
	b = m.StepsLeft
	cM = fC
aT:
	m.StepsLeft = b - 1
	Fn13414(m, v)
	a = m.M
	b = m.StepsLeft
	J = cM
i:
	m.G0 = S + 16
	if J == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	h = J
j:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+92)))
	fF = fE&65534 | base.B2i32(cO != 0)
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(fF)
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if 4294967294 < uint64(bm) {
		T = 1
		goto k
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967294 < uint64(hJ) {
		T = 1
		goto k
	}
	if l2&512 != 0 {
		goto aV
	}
aW:
	T = 0
k:
	cP = 1280
	U = T | base.B2i32(l2&cP == cP)
	if U != 1 {
		goto aX
	}
	eB = 28
	cQ = 0
	if g == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	cS = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		aW = cQ
		goto o
	}
	B = cS
	cT = g
aZ:
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cT
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(base.B2i32(g == 0))
	aW = B
o:
	d = aW
a0:
	if d == 0 {
		goto a1
	}
	cV = l2 & 1024
	if l2&256 != 0 {
		goto a2
	}
	if cV != 0 {
		goto a3
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 < uint64(hQ) {
		ax = aw
		goto p
	}
	if 4294967295 < uint64(aw) {
		eD = aw
		goto a4
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	if uint64(hR) < 4294967296 {
		goto d
	}
	ax = aw
p:
	if uint64(ax) < 4294967295 {
		goto l
	}
	eD = ax
a4:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fK != 1 {
		goto q
	}
	bq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(bq) {
		goto q
	}
	eE = bq + 8
	hS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(eE) <= uint64(hS) {
		goto a5
	}
q:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fL)
l:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 <= uint64(eF) {
		goto a6
	}
a7:
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	if uint64(eH) < 4294967295 {
		goto d
	}
	eI = eH
a8:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fO != 1 {
		goto r
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(bs) {
		goto r
	}
	eJ = bs + 8
	hU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(eJ) <= uint64(hU) {
		goto a9
	}
r:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fP)
d:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fQ == 0 {
		goto ba
	}
	c1 = 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fU == c1 {
		goto bb
	}
	eK = 0
bc:
	aZ = base.I32_wrap_i64(eK) & 65535
	m.StepsLeft = b - 1
	w = Fn26295(m, 12)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto bd
	}
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aZ)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if aZ != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
bf:
	V = w
s:
	if d != 0 {
		goto bg
	}
bh:
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	t = V
bj:
	fY = base.B2i32(uint64(bm) < 20)
	c4 = cO - 257
	c5 = c4 & 65535
	if 2 < uint32(c5) {
		goto bk
	}
	eL = 7
	c6 = 0
	if g == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	c8 = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		a2 = c6
		goto t
	}
	C = c8
	c9 = g
bm:
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c9
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fZ)
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(base.B2i32(g == 0))
	a2 = C
t:
	e = a2
bn:
	if e == 0 {
		goto bo
	}
	if uint64(bm) < 20 {
		goto bp
	}
	a4 = 1
bq:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f1 != 1 {
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551613 < uint64(bt) {
		goto u
	}
	eM = bt + 2
	hW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(eM) <= uint64(hW) {
		goto br
	}
u:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f2)
v:
	dd = 2
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f4 != 1 {
		goto w
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bv = bu + base.I64_extend_i32_u(dd)
	if uint64(bv) < uint64(bu) {
		goto w
	}
	hX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(bv) <= uint64(hX) {
		goto bs
	}
w:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f5)
x:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f7 != 1 {
		goto y
	}
	eN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bw = eN + 1
	if bw == 0 {
		goto y
	}
	hY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(bw) <= uint64(hY) {
		goto bt
	}
y:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f8)
z:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f9 != 1 {
		goto A
	}
	bx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551613 < uint64(bx) {
		goto A
	}
	eO = bx + 2
	hZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(eO) <= uint64(hZ) {
		goto bu
	}
A:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ga)
B:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gc == 0 {
		goto bv
	}
	gg = 39169
	dk = 7
	m.StepsLeft = b - 1
	D = Fn26295(m, 12)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto bw
	}
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(dk)
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	m.StepsLeft = b - 1
	dl = Fn13505(m, g, dk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dl
	if dl != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn26296(m, D)
	a = m.M
	b = m.StepsLeft
	W = 0
C:
	if e != 0 {
		goto by
	}
bz:
	if W == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	f = W
bB:
	eP = 46
	dn = 0
	if g == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	dp = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		a8 = dn
		goto D
	}
	E = dp
	dq = g
bD:
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dq
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(base.B2i32(g == 0))
	a8 = E
D:
	c = a8
bE:
	if c == 0 {
		goto bF
	}
	F = l2 & 256
	if F != 0 {
		goto bG
	}
	ds = 9104259
bH:
	dt = 4
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gm != 1 {
		goto E
	}
	by = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bz = by + base.I64_extend_i32_u(dt)
	if uint64(bz) < uint64(by) {
		goto E
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bz) <= uint64(h0) {
		goto bI
	}
E:
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gn)
F:
	if F == 0 {
		goto bJ
	}
bK:
	dy = 45
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if uint32(ba) <= uint32(dy) {
		goto bL
	}
	dz = ba
bM:
	if T != 0 {
		goto bN
	}
	bb = ba
bO:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gs != 1 {
		goto G
	}
	bB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bB) {
		goto G
	}
	eR = bB + 2
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eR) <= uint64(h2) {
		goto bP
	}
G:
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gt)
H:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gv != 1 {
		goto I
	}
	bC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bC) {
		goto I
	}
	eS = bC + 2
	h3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eS) <= uint64(h3) {
		goto bQ
	}
I:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gw)
J:
	if 3 <= uint32(c4&65535) {
		goto bR
	}
	dH = 99
bS:
	dI = dH & 65535
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gy != 1 {
		goto K
	}
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bD) {
		goto K
	}
	eT = bD + 2
	h4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eT) <= uint64(h4) {
		goto bT
	}
K:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gz)
L:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gB&8 != 0 {
		goto bU
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	dL = gC
	dM = gD
bV:
	dN = dL & 65535
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gE != 1 {
		goto M
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bE) {
		goto M
	}
	eU = bE + 2
	h5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eU) <= uint64(h5) {
		goto bW
	}
M:
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gF)
N:
	dQ = dM & 65535
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gH != 1 {
		goto O
	}
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bF) {
		goto O
	}
	eV = bF + 2
	h6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eV) <= uint64(h6) {
		goto bX
	}
O:
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gI)
P:
	if base.B2i32(uint32(c5) < 3)&fY != 0 {
		goto bY
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dT = gK
bZ:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gL != 1 {
		goto Q
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bG) {
		goto Q
	}
	eW = bG + 4
	h7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eW) <= uint64(h7) {
		goto b0
	}
Q:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gM)
R:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if F != 0 {
		goto b1
	}
	if 4294967294 < uint64(bH) {
		dX = -1
		goto b2
	}
b3:
	dX = base.I32_wrap_i64(bH)
b2:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gP != 1 {
		goto S
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bJ) {
		goto S
	}
	eY = bJ + 4
	ia = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eY) <= uint64(ia) {
		goto b4
	}
S:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gQ)
T:
	eZ = 4294967295
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if uint64(eZ) <= uint64(e0) {
		goto b5
	}
	e1 = e0
b6:
	dZ = base.I32_wrap_i64(e1)
b7:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gR != 1 {
		goto U
	}
	bK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bK) {
		goto U
	}
	e2 = bK + 4
	ib = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e2) <= uint64(ib) {
		goto b8
	}
U:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gS)
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if d1 != 0 {
		goto b9
	}
	d2 = 0
ca:
	d3 = d2 & 65535
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gU != 1 {
		goto W
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bL) {
		goto W
	}
	e3 = bL + 2
	ic = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e3) <= uint64(ic) {
		goto cb
	}
W:
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gV)
X:
	d6 = 0
	if f == d6 {
		goto cc
	}
	bc = f
	d7 = d6
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	bd = d7 + gX + 4
	if 65535 < uint32(bd) {
		goto ce
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if d8 != 0 {
		bc = d8
		d7 = bd
		goto cd
	}
	ar = bd
Y:
	d9 = 0
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gY&8 == d9 {
		goto cf
	}
	bh = d9
cg:
	if 0 <= ar|bh {
		goto ch
	}
ci:
	bj = l0 + 8
	if bj != 0 {
		goto cj
	}
ck:
	if c != 0 {
		goto cl
	}
cm:
	if f != 0 {
		goto cn
	}
a:
	X = -1
h:
	m.G0 = g + 48
	m.StepsLeft = b
	return X
aD:
	ac = 1
	goto aG
aE:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if ay == 0 {
		goto co
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	az = 1
	N = 0
	i = K
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = N + ff
	j = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 0 <= base.I32_extend8_s(j) {
		goto cq
	}
	x = 1
	fg = base.B2i32(j&224 == 192)
	if j&224 == 192 {
		goto cr
	}
	if j&240 == 224 {
		goto cs
	}
	bU = 0
	if j&248 != 240 {
		k = bU
		l = i
		r = x
		goto b
	}
	aA = bU
	Z = 3
	aB = 7
Z:
	bV = N + Z
	if uint32(ay) <= uint32(bV) {
		goto ct
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if bW&192 != 128 {
		goto cu
	}
	bX = j & aB
	bY = bX << 6
	aC = bY | bW&63
	if j&224 == 192 {
		goto cv
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if bZ&192 != 128 {
		goto cw
	}
	b0 = aC << 6
	aD = b0 | bZ&63
	if aA != 0 {
		goto cx
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if b1&192 != 128 {
		goto cy
	}
	b2 = aD << 6
	aE = b2 | b1&63
	aF = b2
	aG = aD
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[228])))
	if uint32(aE) < uint32(fh) {
		goto cz
	}
	b3 = 0
	if base.B2i32(aG&131040 == 864)|base.B2i32(1114111 < uint32(aF)) != 0 {
		k = b3
		l = i
		r = x
		goto b
	}
	aa = b3
	aH = bV
	ab = i
ab:
	b4 = aH + 1
	if uint32(b4) < uint32(ay) {
		az = aa
		N = b4
		i = ab
		goto cp
	}
	b5 = aa
	b6 = ab
cA:
	k = b5
	l = b6
	r = 0
b:
	switch K {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2, 3:
		goto cD
	default:
		y = 4
	case 5:
		goto cE
	}
e:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	ce = y
	goto aF
co:
	b5 = 1
	b6 = K
	goto cA
cq:
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto cF
	}
	bT = 0
cG:
	if base.B2i32(31 < uint32(j))|bT != 0 {
		aa = az
		aH = N
		ab = i
		goto ab
	}
	aa = az
	aH = N
	ab = 1
	goto ab
cF:
	bT = base.B2i32(uint32(j) <= 13)
	goto cG
cr:
	aA = 0
	Z = 1
	aB = 31
	goto Z
cs:
	aA = 1
	Z = 2
	aB = 15
	goto Z
ct:
	k = 0
	l = i
	r = x
	goto b
cu:
	k = 0
	l = i
	r = x
	goto b
cv:
	aE = aC
	aF = bY
	aG = bX
	goto aa
cw:
	k = 0
	l = i
	r = x
	goto b
cx:
	aE = aD
	aF = b0
	aG = aC
	goto aa
cy:
	k = 0
	l = i
	r = x
	goto b
cz:
	k = 0
	l = i
	r = x
	goto b
cE:
	y = 5
	goto e
cB:
	ca = 1
	if (k^-1|l)&ca == 0 {
		y = ca
		goto e
	}
	cb = 4
	if k&l != 0 {
		goto cH
	}
	cc = 3
cI:
	if r != 0 {
		goto cJ
	}
	cd = cc
cK:
	y = cd
	goto e
cC:
	if l != 0 {
		goto cL
	}
	b8 = 1
cM:
	if k != 0 {
		goto cN
	}
	b9 = 5
cO:
	y = b9
	goto e
cD:
	if r != 0 {
		goto cP
	}
	b7 = 2
cQ:
	y = b7
	goto e
cP:
	b7 = 5
	goto cQ
cL:
	b8 = 5
	goto cM
cN:
	b9 = b8
	goto cO
cH:
	cc = cb
	goto cI
cJ:
	cd = cb
	goto cK
aH:
	ai = 1
	goto aK
aI:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if aI == 0 {
		goto cR
	}
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	aJ = 1
	P = 0
	n = ad
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = P + fi
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 0 <= base.I32_extend8_s(o) {
		goto cT
	}
	z = 1
	fj = base.B2i32(o&224 == 192)
	if o&224 == 192 {
		goto cU
	}
	if o&240 == 224 {
		goto cV
	}
	ch = 0
	if o&248 != 240 {
		p = ch
		q = n
		s = z
		goto c
	}
	aK = ch
	af = 3
	aL = 7
ac:
	ci = P + af
	if uint32(aI) <= uint32(ci) {
		goto cW
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if cj&192 != 128 {
		goto cX
	}
	ck = o & aL
	cl = ck << 6
	aM = cl | cj&63
	if o&224 == 192 {
		goto cY
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if cm&192 != 128 {
		goto cZ
	}
	cn = aM << 6
	aN = cn | cm&63
	if aK != 0 {
		goto c0
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if co&192 != 128 {
		goto c1
	}
	cp = aN << 6
	aO = cp | co&63
	aP = cp
	aQ = aN
ad:
	fk = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[228])))
	if uint32(aO) < uint32(fk) {
		goto c2
	}
	cq = 0
	if base.B2i32(aQ&131040 == 864)|base.B2i32(1114111 < uint32(aP)) != 0 {
		p = cq
		q = n
		s = z
		goto c
	}
	ag = cq
	aR = ci
	ah = n
ae:
	cr = aR + 1
	if uint32(cr) < uint32(aI) {
		aJ = ag
		P = cr
		n = ah
		goto cS
	}
	cs = ag
	ct = ah
c3:
	p = cs
	q = ct
	s = 0
c:
	switch ad {
	case 0:
		goto c4
	case 1:
		goto c5
	case 2, 3:
		goto c6
	default:
		A = 4
	case 5:
		goto c7
	}
f:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = A
	cB = A
	goto aJ
cR:
	cs = 1
	ct = ad
	goto c3
cT:
	if int32(1)<<(uint(o)%32)&9728 != 0 {
		goto c8
	}
	cg = 0
c9:
	if base.B2i32(31 < uint32(o))|cg != 0 {
		ag = aJ
		aR = P
		ah = n
		goto ae
	}
	ag = aJ
	aR = P
	ah = 1
	goto ae
c8:
	cg = base.B2i32(uint32(o) <= 13)
	goto c9
cU:
	aK = 0
	af = 1
	aL = 31
	goto ac
cV:
	aK = 1
	af = 2
	aL = 15
	goto ac
cW:
	p = 0
	q = n
	s = z
	goto c
cX:
	p = 0
	q = n
	s = z
	goto c
cY:
	aO = aM
	aP = cl
	aQ = ck
	goto ad
cZ:
	p = 0
	q = n
	s = z
	goto c
c0:
	aO = aN
	aP = cn
	aQ = aM
	goto ad
c1:
	p = 0
	q = n
	s = z
	goto c
c2:
	p = 0
	q = n
	s = z
	goto c
c7:
	A = 5
	goto f
c4:
	cx = 1
	if (p^-1|q)&cx == 0 {
		A = cx
		goto f
	}
	cy = 4
	if p&q != 0 {
		goto da
	}
	cz = 3
db:
	if s != 0 {
		goto dc
	}
	cA = cz
dd:
	A = cA
	goto f
c5:
	if q != 0 {
		goto de
	}
	cv = 1
df:
	if p != 0 {
		goto dg
	}
	cw = 5
dh:
	A = cw
	goto f
c6:
	if s != 0 {
		goto di
	}
	cu = 2
dj:
	A = cu
	goto f
di:
	cu = 5
	goto dj
de:
	cv = 5
	goto df
dg:
	cw = cv
	goto dh
da:
	cz = cy
	goto db
dc:
	cA = cy
	goto dd
aL:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	fm = fl | 2048
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(fm)
	h = 0
	goto j
aM:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aT = l0 + 8
	G = 0
	fp = m.G0
	Q = fp - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	cE = Fn13586(m, cD, Q+12, 64, G)
	a = m.M
	b = m.StepsLeft
	if cE == G {
		R = G
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cF = fq + 5
	if 65536 <= uint32(cF) {
		goto dk
	}
	cG = 0
	m.StepsLeft = b - 1
	u = Fn13424(m, cG, base.I64_extend_i32_u(cF))
	a = m.M
	b = m.StepsLeft
	if u == cG {
		goto dl
	}
	m.StepsLeft = b - 1
	Fn13431(m, u, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fr = Fn13583(m, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13429(m, u, fr)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	Fn13427(m, u, cE, fs)
	a = m.M
	b = m.StepsLeft
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ft == 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	hH = Fn13426(m, u)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	fv = Fn13467(m, 28789, base.I32_wrap_i64(hH)&65535, fu)
	a = m.M
	b = m.StepsLeft
	cH = fv
dn:
	m.StepsLeft = b - 1
	Fn13414(m, u)
	a = m.M
	b = m.StepsLeft
	R = cH
m:
	m.G0 = Q + 16
	if R == 0 {
		goto a
	}
	H = R
	goto aN
dk:
	m.StepsLeft = b - 1
	Fn13460(m, aT, 18, 0)
	a = m.M
	b = m.StepsLeft
	R = G
	goto m
dl:
	m.StepsLeft = b - 1
	Fn13460(m, aT, 14, 0)
	a = m.M
	b = m.StepsLeft
	R = G
	goto m
dm:
	m.StepsLeft = b - 1
	Fn13460(m, aT, 20, 0)
	a = m.M
	b = m.StepsLeft
	cH = G
	goto dn
aO:
	h = H
	goto j
aP:
	h = H
	goto j
aQ:
	m.StepsLeft = b - 1
	Fn13460(m, aU, 18, 0)
	a = m.M
	b = m.StepsLeft
	J = I
	goto i
aR:
	m.StepsLeft = b - 1
	Fn13460(m, aU, 14, 0)
	a = m.M
	b = m.StepsLeft
	J = I
	goto i
aS:
	m.StepsLeft = b - 1
	Fn13460(m, aU, 20, 0)
	a = m.M
	b = m.StepsLeft
	cM = I
	goto aT
aU:
	if H != 0 {
		goto do
	}
dp:
	goto a
do:
	aj = H
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	Fn26296(m, fD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, aj)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		aj = cN
		goto dq
	}
	goto dp
aV:
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	if 4294967294 < uint64(hK) {
		T = 1
		goto k
	}
	goto aW
aX:
	t = h
	goto bj
aY:
	m.StepsLeft = b - 1
	aV = Fn26295(m, base.I32_wrap_i64(eB))
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		aW = cQ
		goto o
	}
	m.StepsLeft = b - 1
	cR = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		B = cR
		cT = aV
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn26296(m, aV)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a0
a1:
	aX = l0 + 8
	if aX != 0 {
		goto dr
	}
ds:
	if h != 0 {
		goto dt
	}
du:
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = 14
	goto ds
dt:
	ak = h
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	fH = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	m.StepsLeft = b - 1
	Fn26296(m, fH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, ak)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		ak = cU
		goto dv
	}
	goto du
a2:
	if cV != 0 {
		goto dw
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hM = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 < uint64(hM) {
		bo = bn
		goto af
	}
	if uint64(bn) < 4294967296 {
		goto d
	}
	bo = bn
af:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fI != 1 {
		goto ag
	}
	bp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(bp) {
		goto ag
	}
	eC = bp + 8
	hN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(eC) <= uint64(hN) {
		goto dx
	}
ag:
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fJ)
ah:
	hO = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	eI = hO
	goto a8
dw:
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bo = hL
	goto af
dx:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cW == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eC
	*(*int64)(unsafe.Add(a, uint32(cW+base.I32_wrap_i64(bp)))) = bo
	goto ah
a3:
	hP = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ax = hP
	goto p
a5:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cX == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eE
	*(*int64)(unsafe.Add(a, uint32(cX+base.I32_wrap_i64(bq)))) = eD
	goto l
a6:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fM != 1 {
		goto ai
	}
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(br) {
		goto ai
	}
	eG = br + 8
	hT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(eG) <= uint64(hT) {
		goto dy
	}
ai:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fN)
aj:
	goto a7
dy:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cY == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	*(*int64)(unsafe.Add(a, uint32(cY+base.I32_wrap_i64(br)))) = eF
	goto aj
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cZ == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eJ
	*(*int64)(unsafe.Add(a, uint32(cZ+base.I32_wrap_i64(bs)))) = eI
	goto d
ba:
	aY = l0 + 8
	if aY != 0 {
		goto dz
	}
dA:
	if d != 0 {
		goto dB
	}
dC:
	if h != 0 {
		goto dD
	}
dE:
	goto a
dz:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = 20
	goto dA
dB:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fR == 1 {
		goto dF
	}
dG:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto dC
dF:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fS)
	a = m.M
	b = m.StepsLeft
	goto dG
dD:
	al = h
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	fT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	Fn26296(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, al)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		al = c0
		goto dH
	}
	goto dE
bb:
	hV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eK = hV
	goto bc
bd:
	V = 0
	goto s
be:
	m.StepsLeft = b - 1
	c2 = Fn13505(m, g, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c2
	if c2 != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn26296(m, w)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto s
bg:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fV == 1 {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto bh
dI:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fW)
	a = m.M
	b = m.StepsLeft
	goto dJ
bi:
	a0 = l0 + 8
	if a0 != 0 {
		goto dK
	}
dL:
	if h != 0 {
		goto dM
	}
dN:
	goto a
dK:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = 14
	goto dL
dM:
	am = h
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	fX = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	Fn26296(m, fX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, am)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		am = c3
		goto dO
	}
	goto dN
bk:
	f = t
	goto bB
bl:
	m.StepsLeft = b - 1
	a1 = Fn26295(m, base.I32_wrap_i64(eL))
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		a2 = c6
		goto t
	}
	m.StepsLeft = b - 1
	c7 = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		C = c7
		c9 = a1
		goto bm
	}
	m.StepsLeft = b - 1
	Fn26296(m, a1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto bn
bo:
	a3 = l0 + 8
	if a3 != 0 {
		goto dP
	}
dQ:
	if t != 0 {
		goto dR
	}
dS:
	goto a
dP:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = 14
	goto dQ
dR:
	an = t
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	f0 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	Fn26296(m, f0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, an)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		an = da
		goto dT
	}
	goto dS
bp:
	a4 = 2
	goto bq
br:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if db == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eM
	dc = db + base.I32_wrap_i64(bt)
	f3 = int32(uint32(a4) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(f3)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(a4)
	goto v
bs:
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if de == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bv
	base.MemoryCopy(m, de+base.I32_wrap_i64(bu), int32(8916105), dd)
	goto x
bt:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if df == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bw
	*(*uint8)(unsafe.Add(a, uint32(df+base.I32_wrap_i64(eN)))) = uint8(f6)
	goto z
bu:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dh == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eO
	di = dh + base.I32_wrap_i64(bx)
	gb = int32(uint32(dg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(di)+1)) = uint8(gb)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dg)
	goto B
bv:
	a5 = l0 + 8
	if a5 != 0 {
		goto dU
	}
dV:
	if e != 0 {
		goto dW
	}
dX:
	if t != 0 {
		goto dY
	}
dZ:
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = 20
	goto dV
dW:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gd == 1 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
	goto dX
d0:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn26296(m, ge)
	a = m.M
	b = m.StepsLeft
	goto d1
dY:
	ao = t
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	gf = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.StepsLeft = b - 1
	Fn26296(m, gf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, ao)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		ao = dj
		goto d2
	}
	goto dZ
bw:
	W = 0
	goto C
bx:
	W = D
	goto C
by:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gh == 1 {
		goto d3
	}
d4:
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
	goto bz
d3:
	gi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn26296(m, gi)
	a = m.M
	b = m.StepsLeft
	goto d4
bA:
	a6 = l0 + 8
	if a6 != 0 {
		goto d5
	}
d6:
	if t != 0 {
		goto d7
	}
d8:
	goto a
d5:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = 14
	goto d6
d7:
	ap = t
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	gj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = b - 1
	Fn26296(m, gj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, ap)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		ap = dm
		goto d9
	}
	goto d8
bC:
	m.StepsLeft = b - 1
	a7 = Fn26295(m, base.I32_wrap_i64(eP))
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		a8 = dn
		goto D
	}
	m.StepsLeft = b - 1
	do = Fn26295(m, 24)
	a = m.M
	b = m.StepsLeft
	if do != 0 {
		E = do
		dq = a7
		goto bD
	}
	m.StepsLeft = b - 1
	Fn26296(m, a7)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto bE
bF:
	a9 = l0 + 8
	if a9 != 0 {
		goto ea
	}
eb:
	if f != 0 {
		goto ec
	}
ed:
	goto a
ea:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = 14
	goto eb
ec:
	aq = f
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	gl = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.StepsLeft = b - 1
	Fn26296(m, gl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, aq)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		aq = dr
		goto ee
	}
	goto ed
bG:
	ds = 9104254
	goto bH
bI:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if du == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz
	base.MemoryCopy(m, du+base.I32_wrap_i64(by), ds, dt)
	goto F
bJ:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gp != 1 {
		goto ak
	}
	bA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bA) {
		goto ak
	}
	eQ = bA + 2
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eQ) <= uint64(h1) {
		goto ef
	}
ak:
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gq)
al:
	goto bK
ef:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dw == 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eQ
	dx = dw + base.I32_wrap_i64(bA)
	gr = int32(uint32(dv) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dx)+1)) = uint8(gr)
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dv)
	goto al
bL:
	dz = dy
	goto bM
bN:
	bb = dz
	goto bO
bP:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dA == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eR
	dB = dA + base.I32_wrap_i64(bB)
	gu = int32(uint32(bb) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dB)+1)) = uint8(gu)
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(bb)
	goto H
bQ:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dD == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS
	dE = dD + base.I32_wrap_i64(bC)
	gx = int32(uint32(dC) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(gx)
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(dC)
	goto J
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dF == -1 {
		goto eg
	}
	dG = dF
eh:
	dH = dG
	goto bS
eg:
	dG = 8
	goto eh
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dJ == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	dK = dJ + base.I32_wrap_i64(bD)
	gA = int32(uint32(dI) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dK)+1)) = uint8(gA)
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dI)
	goto L
bU:
	dL = 48128
	dM = 8600
	goto bV
bW:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dO == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eU
	dP = dO + base.I32_wrap_i64(bE)
	gG = int32(uint32(dN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dP)+1)) = uint8(gG)
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(dN)
	goto N
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dR == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eV
	dS = dR + base.I32_wrap_i64(bF)
	gJ = int32(uint32(dQ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dS)+1)) = uint8(gJ)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(dQ)
	goto P
bY:
	dT = 0
	goto bZ
b0:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dU == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eW
	*(*int32)(unsafe.Add(a, uint32(dU+base.I32_wrap_i64(bG)))) = dT
	goto R
b1:
	if uint64(bH) <= 4294967294 {
		goto ei
	}
ej:
	dV = -1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gN != 1 {
		goto am
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bI) {
		goto am
	}
	eX = bI + 4
	h9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eX) <= uint64(h9) {
		goto ek
	}
am:
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gO)
an:
	dZ = dV
	goto b7
ei:
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if uint64(h8) < 4294967295 {
		goto b3
	}
	goto ej
ek:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dW == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eX
	*(*int32)(unsafe.Add(a, uint32(dW+base.I32_wrap_i64(bI)))) = dV
	goto an
b4:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dY == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eY
	*(*int32)(unsafe.Add(a, uint32(dY+base.I32_wrap_i64(bJ)))) = dX
	goto T
b5:
	e1 = eZ
	goto b6
b8:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d0 == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e2
	*(*int32)(unsafe.Add(a, uint32(d0+base.I32_wrap_i64(bK)))) = dZ
	goto V
b9:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+4)))
	d2 = gT
	goto ca
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d4 == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e3
	d5 = d4 + base.I32_wrap_i64(bL)
	gW = int32(uint32(d3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d5)+1)) = uint8(gW)
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(d3)
	goto X
cc:
	ar = 0
	goto Y
ce:
	ar = -1
	goto Y
cf:
	if F != 0 {
		goto el
	}
	ea = 56
em:
	eb = *(*int32)(unsafe.Add(a, uint32(l1+ea)))
	ec = 0
	if eb == ec {
		goto en
	}
	be = eb
	ed = ec
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	bf = ed + gZ + 4
	if 65535 < uint32(bf) {
		goto ep
	}
	ee = *(*int32)(unsafe.Add(a, uint32(be)))
	if ee != 0 {
		be = ee
		ed = bf
		goto eo
	}
	bg = bf
ao:
	bh = bg
	goto cg
el:
	ea = 52
	goto em
en:
	bg = 0
	goto ao
ep:
	bg = -1
	goto ao
eq:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g3 != 1 {
		goto ap
	}
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bM) {
		goto ap
	}
	e4 = bM + 2
	id = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e4) <= uint64(id) {
		goto er
	}
ap:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g4)
aq:
	if F == 0 {
		goto es
	}
et:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hm == 0 {
		goto eu
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hq == 1 {
		goto ev
	}
	fd = 0
ew:
	m.StepsLeft = b - 1
	hr = Fn13504(m, l0, g, fd)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto g
	}
	if c != 0 {
		goto ex
	}
ey:
	if hr < 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ev != 0 {
		goto ez
	}
eA:
	if f != 0 {
		goto eB
	}
eC:
	if f != 0 {
		goto eD
	}
eE:
	if F != 0 {
		goto eF
	}
	ex = 56
eG:
	ey = *(*int32)(unsafe.Add(a, uint32(l1+ex)))
	if ey == 0 {
		goto ar
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hA&8 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	hB = Fn13473(m, l0, ey)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto g
	}
	if hB < 0 {
		goto a
	}
ar:
	if F != 0 {
		X = U
		goto h
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hD&8 != 0 {
		X = U
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ez == 0 {
		X = U
		goto h
	}
	m.StepsLeft = b - 1
	hE = Fn13589(m, l0, ez)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto g
	}
	if 0 <= hE {
		X = U
		goto h
	}
	goto a
ch:
	bi = ar + bh
	if uint32(bi) < 65536 {
		goto eq
	}
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = 36
	goto ck
cl:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g0 == 1 {
		goto eH
	}
eI:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto cm
eH:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26296(m, g1)
	a = m.M
	b = m.StepsLeft
	goto eI
cn:
	as = f
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	g2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn26296(m, g2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, as)
	a = m.M
	b = m.StepsLeft
	if ef != 0 {
		as = ef
		goto eJ
	}
	goto a
er:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eg == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e4
	eh = eg + base.I32_wrap_i64(bM)
	g5 = int32(uint32(bi) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eh)+1)) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(bi)
	goto aq
es:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if g6&8 != 0 {
		goto eK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ei != 0 {
		goto eL
	}
	ej = 0
eM:
	bk = ej & 65535
eN:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g8 != 1 {
		goto as
	}
	bN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bN) {
		goto as
	}
	e5 = bN + 2
	ie = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e5) <= uint64(ie) {
		goto eO
	}
as:
	g9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g9)
at:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hb != 1 {
		goto au
	}
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bO) {
		goto au
	}
	e6 = bO + 2
	ig = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e6) <= uint64(ig) {
		goto eP
	}
au:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hc)
av:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if he != 1 {
		goto aw
	}
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bP) {
		goto aw
	}
	e7 = bP + 2
	ih = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e7) <= uint64(ih) {
		goto eQ
	}
aw:
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hf)
ax:
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hi != 1 {
		goto ay
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bQ) {
		goto ay
	}
	e8 = bQ + 4
	ii = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e8) <= uint64(ii) {
		goto eR
	}
ay:
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hj)
az:
	e9 = 4294967295
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	if uint64(e9) <= uint64(fa) {
		goto eS
	}
	fb = fa
eT:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hk != 1 {
		goto aA
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bR) {
		goto aA
	}
	fc = bR + 4
	ij = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fc) <= uint64(ij) {
		goto eU
	}
aA:
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hl)
aB:
	goto et
eK:
	bk = 0
	goto eN
eL:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+4)))
	ej = g7
	goto eM
eO:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ek == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e5
	el = ek + base.I32_wrap_i64(bN)
	ha = int32(uint32(bk) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(el)+1)) = uint8(ha)
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(bk)
	goto at
eP:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if en == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e6
	eo = en + base.I32_wrap_i64(bO)
	hd = int32(uint32(em) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eo)+1)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(em)
	goto av
eQ:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e7
	er = eq + base.I32_wrap_i64(bP)
	hg = int32(uint32(ep) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(er)+1)) = uint8(hg)
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(ep)
	goto ax
eR:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if es == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e8
	*(*int32)(unsafe.Add(a, uint32(es+base.I32_wrap_i64(bQ)))) = hh
	goto az
eS:
	fb = e9
	goto eT
eU:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if et == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fc
	*(*int32)(unsafe.Add(a, uint32(et+base.I32_wrap_i64(bR)))) = base.I32_wrap_i64(fb)
	goto aB
eu:
	bl = l0 + 8
	if bl != 0 {
		goto eV
	}
eW:
	if c != 0 {
		goto eX
	}
eY:
	if f != 0 {
		goto eZ
	}
e0:
	goto a
eV:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = 20
	goto eW
eX:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hn == 1 {
		goto e1
	}
e2:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto eY
e1:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26296(m, ho)
	a = m.M
	b = m.StepsLeft
	goto e2
eZ:
	at = f
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(at)))
	hp = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	Fn26296(m, hp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, at)
	a = m.M
	b = m.StepsLeft
	if eu != 0 {
		at = eu
		goto e3
	}
	goto e0
ev:
	ik = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fd = ik
	goto ew
g:
	m.StepsLeft = b
	return 0
ex:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ht == 1 {
		goto e4
	}
e5:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto ey
e4:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26296(m, hu)
	a = m.M
	b = m.StepsLeft
	goto e5
n:
	if f != 0 {
		goto e6
	}
aC:
	goto a
ez:
	m.StepsLeft = b - 1
	hv = Fn13589(m, l0, ev)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto g
	}
	if hv < 0 {
		goto n
	}
	goto eA
eB:
	m.StepsLeft = b - 1
	hx = Fn13473(m, l0, f)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto g
	}
	if hx < 0 {
		goto n
	}
	goto eC
eD:
	au = f
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	hz = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	Fn26296(m, hz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, au)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		au = ew
		goto e7
	}
	goto eE
eF:
	ex = 52
	goto eG
e6:
	av = f
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	hG = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.StepsLeft = b - 1
	Fn26296(m, hG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, av)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		av = eA
		goto e8
	}
	goto aC
	goto aC
}
func Fn13828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var I, aA, l, i, o, v, J, K, w, L, N, O, p, x, P, Q int32
	var R, S, n, T, U, y, V, W, q, X, Y, Z, k, aa, z, ab int32
	var ac, ad, ae, af, e, f, A, ag, ah, a, B, ai, C, r, aB, D int32
	var aj, ak, al, am, an, ao, s, E, F, G, ap, aq, aC, aD, H, t int32
	var aE, aF, h, ar, as, u, at, au, av, aw, ax, ay, az, c, d, j int32
	I = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= I {
		goto o
	}
	aA = m.G0
	l = aA - 16
	m.G0 = l
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if 125 < uint32((i+127)&255) {
		goto p
	}
	if uint32(l3) < 2 {
		e = -2
		goto b
	}
	if uint32((i+95)&255) <= 86 {
		goto q
	}
	if 160 < uint32(i) {
		goto k
	}
	p = -1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	P = base.I32_extend8_s(x)
	if base.B2i32(p <= P)&base.B2i32(62 < uint32((x+-64)&255)) != 0 {
		e = p
		goto b
	}
	if P < 0 {
		goto r
	}
	Q = -64
s:
	R = i*190 + x + Q - 24510
	if 6079 < uint32(R) {
		e = p
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(R<<1)+uint32(_consts[229]))))
	if S == 65533 {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = S
g:
	e = 2
b:
	m.G0 = l + 16
	if e != -1 {
		j = e
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	switch f - 162 {
	case 0, 2, 3, 4, 5, 6, 7, 53:
		goto t
	case 1, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52:
		goto l
	default:
	}
	if f != 254 {
		goto l
	}
t:
	if uint32(l3) < 2 {
		goto u
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	ag = base.I32_extend8_s(A)
	if base.B2i32(-1 <= ag)&base.B2i32(62 < uint32((A+-64)&255)) != 0 {
		goto c
	}
	if ag < 0 {
		goto v
	}
	ah = -64
w:
	a = f*190 + A + ah - 24510
	switch f - 162 {
	case 0:
		goto x
	case 1, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52:
		goto c
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 53:
		goto E
	default:
	}
	if f != 254 {
		goto c
	}
	if 23845 < uint32(a) {
		goto m
	}
	aF = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[230])))
	h = aF
d:
	if h == 65533 {
		goto c
	}
	c = h
	d = 2
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = d
e:
	m.StepsLeft = g
	return j
o:
	c = I
	d = 1
	goto a
p:
	e = -1
	goto b
k:
	if 168 <= uint32(i) {
		goto F
	}
	if i != 162 {
		goto G
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if uint32((af+85)&255) < 246 {
		e = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = af + 8399
	goto g
j:
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(o)
	*(*uint8)(unsafe.Add(b, uint32(l)+14)) = uint8(i)
	n = -1
	T = l + 14
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	switch U - 166 {
	case 0, 2:
		goto H
	default:
		k = n
	}
h:
	if k != -1 {
		e = k
		goto b
	}
	goto k
q:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if i != 161 {
		goto I
	}
	switch o - 164 {
	case 0:
		goto J
	default:
	case 6:
		goto K
	}
I:
	if 93 < uint32((o+95)&255) {
		goto k
	}
	v = i & 127
	J = 255
	if base.B2i32(8 < uint32((v-33)&J))&base.B2i32(71 < uint32((v-48)&J)) != 0 {
		goto j
	}
	K = o & 127
	if 93 < uint32((K-33)&255) {
		goto j
	}
	w = v*94 + K
	if 4544 < uint32(w) {
		goto L
	}
	if 3965 < uint32(w) {
		goto j
	}
	L = 24259680
	N = -6270
M:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(N+(L+w<<1)))))
	if O == 65533 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = O
	goto g
K:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 8212
	goto g
J:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 183
	goto g
L:
	L = 24261344
	N = -9090
	goto M
r:
	Q = -65
	goto s
H:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(T)+1)))
	V = base.I32_extend8_s(y)
	if base.B2i32(-1 <= V)&base.B2i32(62 < uint32((y+-64)&255)) != 0 {
		k = n
		goto h
	}
	if V < 0 {
		goto N
	}
	W = -64
O:
	q = U*190 + y + W - 24510
	if uint32(q) <= 7409 {
		goto P
	}
	if 5 < uint32(q-7532) {
		k = n
		goto h
	}
	X = 24356012
	Y = -15064
Q:
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(Y+(X+q<<1)))))
	if Z == 65533 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = Z
	k = 2
	goto h
N:
	W = -65
	goto O
P:
	if 22 <= uint32(q-7189) {
		k = n
		goto h
	}
	X = 24355968
	Y = -14378
	goto Q
F:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if 86 < uint32((aa+88)&255) {
		goto R
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	ab = base.I32_extend8_s(z)
	if base.B2i32(ab < -95)|base.B2i32(uint32((z+-64)&255) <= 62) == 0 {
		goto S
	}
	if ab < 0 {
		goto T
	}
	ac = -64
U:
	ad = aa*96 + z + ac - 12384
	if 12015 < uint32(ad) {
		goto V
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(ad<<1)+uint32(_consts[231]))))
	if ae == 65533 {
		e = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = ae
	goto g
R:
	e = -1
	goto b
S:
	e = -1
	goto b
T:
	ac = -65
	goto U
V:
	e = -1
	goto b
G:
	e = -1
	goto b
i:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 9 < uint32((au-48)&255) {
		goto W
	}
	av = -2
	if l3 == 2 {
		j = av
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if 125 < uint32((aw+127)&255) {
		goto X
	}
	if uint32(l3) < 4 {
		j = av
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	if 9 < uint32((ax-48)&255) {
		goto Y
	}
	ay = 10
	az = ((f*ay+au)*126+aw)*ay + ax
	if uint32(az-2924794) < 4293918720 {
		j = -1
		goto e
	}
	c = az - 1810682
	d = 4
	goto a
n:
	if 83 < uint32((f+112)&255) {
		goto Z
	}
	if 2 <= uint32(l3) {
		goto i
	}
	m.StepsLeft = g
	return -2
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if base.B2i32(u == 127)|base.B2i32(uint32((u+94)&255) < 158) != 0 {
		goto i
	}
	if base.I32_extend8_s(u) < 0 {
		goto aa
	}
	at = -64
ab:
	c = f*96 + u + at + 43110
	d = 2
	goto a
ac:
	if 6 < uint32((f+95)&255) {
		goto n
	}
	if 2 <= uint32(l3) {
		goto f
	}
	m.StepsLeft = g
	return -2
m:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if uint32((ar+1)&255) < 162 {
		goto n
	}
	if 247 < uint32(f) {
		goto ad
	}
	as = -170
ae:
	c = (as+f)*94 + ar + 57183
	d = 2
	goto a
c:
	switch f - 170 {
	case 0, 1, 2, 3, 4, 5, 78, 79, 80, 81, 82, 83, 84:
		goto af
	default:
		goto ac
	}
l:
	if 3 < uint32((f+127)&255) {
		goto c
	}
	D = -2
	if uint32(l3) < 2 {
		j = D
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 9 < uint32((aj-48)&255) {
		goto c
	}
	if l3 == 2 {
		j = D
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if 125 < uint32((ak+127)&255) {
		goto c
	}
	if uint32(l3) < 4 {
		j = D
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	if 9 < uint32((al-48)&255) {
		goto c
	}
	am = 10
	an = ((f*am+aj)*126+ak)*am + al
	if 1726637 < uint32(an) {
		goto c
	}
	ao = 4
	s = an - 1687218
	if s == 7457 {
		goto ag
	}
	E = 205
	F = 0
ah:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	G = E + F
	ap = 1
	aq = int32(uint32(G) >> (uint(ap) % 32))
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(G<<(uint(ap)%32)|2)+uint32(_consts[232]))))
	if uint32(s) <= uint32(aC) {
		goto ai
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(G&2147483646<<1)+uint32(_consts[233]))))
	if uint32(s&65535) < uint32(aD) {
		goto c
	}
	H = E
	t = aq + 1
aj:
	if uint32(t) < uint32(H) {
		E = H
		F = t
		goto ah
	}
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(t<<1)+uint32(_consts[234]))))
	c = s + aE
	d = ao
	goto a
u:
	m.StepsLeft = g
	return -2
v:
	ah = -65
	goto w
E:
	if 5 <= uint32(a-16525) {
		goto i
	}
	h = a + 42883
	goto d
D:
	r = 2
	switch a - 7624 {
	case 0:
		c = 59362
		d = r
		goto a
	default:
	case 3:
		goto ak
	}
	if uint32(a-7629) <= 2 {
		goto al
	}
	if uint32(a-7672) <= 12 {
		goto am
	}
	if uint32(a-7686) <= 12 {
		goto an
	}
	if 15 <= uint32(a-7775) {
		goto i
	}
	h = a + 51618
	goto d
C:
	if uint32(a-7495) <= 10 {
		goto ao
	}
	C = 2
	switch a - 7533 {
	case 0:
		c = 7743
		d = C
		goto a
	default:
	case 3:
		goto ap
	}
	if uint32(a-7538) <= 3 {
		goto aq
	}
	if 21 <= uint32(a-7579) {
		goto i
	}
	h = a + 51762
	goto d
B:
	if uint32(a-7349) <= 14 {
		goto ar
	}
	if 13 <= uint32(a-7397) {
		goto f
	}
	h = a + 51914
	goto d
A:
	if uint32(a-7150) <= 7 {
		goto as
	}
	if uint32(a-7183) <= 1 {
		goto at
	}
	if uint32(a-7182) <= 8 {
		goto au
	}
	if uint32(a-7201) <= 1 {
		goto av
	}
	if a == 7208 {
		goto aw
	}
	if 9 <= uint32(a-7211) {
		goto f
	}
	h = a + 52076
	goto d
z:
	if 8 <= uint32(a-7022) {
		goto f
	}
	h = a + 52239
	goto d
y:
	if 11 <= uint32(a-6829) {
		goto f
	}
	h = a + 52421
	goto d
x:
	if uint32(a-6376) <= 5 {
		goto ax
	}
	B = 2
	switch a - 6432 {
	case 0:
		c = 8364
		d = B
		goto a
	case 1:
		goto ay
	default:
	}
	ai = a & -2
	if ai == 6444 {
		goto az
	}
	if ai != 6458 {
		goto f
	}
	h = a + 52790
	goto d
ax:
	c = a + 52862
	d = 2
	goto a
ay:
	c = 59245
	d = B
	goto a
az:
	c = a + 52802
	d = B
	goto a
as:
	c = a + 52119
	d = 2
	goto a
at:
	c = 72225 - a
	d = 2
	goto a
au:
	c = a + 57858
	d = 2
	goto a
av:
	c = a + 57846
	d = 2
	goto a
aw:
	c = 65049
	d = 2
	goto a
ar:
	c = a + 51947
	d = 2
	goto a
ao:
	c = a + 51829
	d = 2
	goto a
ap:
	c = 505
	d = C
	goto a
aq:
	c = a + 51799
	d = C
	goto a
ak:
	c = 59363
	d = r
	goto a
al:
	c = a + 51735
	d = r
	goto a
am:
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[235]))))
	h = aB
	goto d
an:
	c = a + 51694
	d = r
	goto a
ag:
	c = 59335
	d = ao
	goto a
ai:
	H = aq
	t = F
	goto aj
af:
	if 2 <= uint32(l3) {
		goto m
	}
	m.StepsLeft = g
	return -2
ad:
	as = -242
	goto ae
aa:
	at = -65
	goto ab
Z:
	m.StepsLeft = g
	return -1
W:
	m.StepsLeft = g
	return -1
X:
	m.StepsLeft = g
	return -1
Y:
	m.StepsLeft = g
	return -1
}
func Fn13888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, K, bF, C, bG, ab, bH, bI, bJ, bK, bL, bM, ac, ad, D, bN int32
	var ae, L, bO, af, N, bP, ag, ah, ai, E, aj, ak, l, al, bQ, bR int32
	var bS, bT, F, n, am, s, t, G, an, bU, bV, bW, bX, bY, bZ, y int32
	var o, ao, ap, b0, p, b1, aq, ar, b2, b3, as, at, b4, b5, au, av int32
	var b6, b7, aw, ax, b8, b9, ay, az, ca, cb, aA, aB, cc, cd, aC, aD int32
	var ce, cf, q, aE, z, cg, ch, r, u, v, aF, aG, H, O, ci, P int32
	var aH, A, cj, ck, cl, Q, aI, cm, cn, aJ, co, aK, cp, aL, cq, cr int32
	var R, aM, cs, aN, ct, cu, cv, B, aO, aP, aQ, cw, aR, cx, cy, cz int32
	var cA, cB, cC, cD, cE, w, S, aS, I, cF, T, aT, cG, U, aU, cH int32
	var cI, aV, aW, x, cJ, aX, aY, cK, aZ, cL, a0, cM, cN, cO, cP, a1 int32
	var cQ, cR, cS, V, cT, a2, a3, cU, cV, cW, W, X, cX, a4, cY, i int32
	var c, a5, a6, a7, cZ, c0, a8, c1, c2, a9, ba, c3, c4, c5, c6, bb int32
	var bc, bd, f, c7, c8, c9, da, db, dc, be, dd, de, df, bf, J, bg int32
	var Y, dg, bh, dh, j, d, bi, bj, bk, di, dj, bl, dk, dl, bm, bn int32
	var dm, dn, do, dp, bo, bp, bq, g, dq, dr, ds, dt, du, dv, br, dw int32
	var dx, dy, bs, dz, dA, dB, Z, dC, bt, dD, k, e, bu, bv, bw, dE int32
	var dF, bx, dG, dH, by, bz, dI, dJ, dK, dL, bA, bB, bC, h, dM, dN int32
	var dO, dP, dQ, dR, bD, dS, dT, dU, aa int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bE) <= 261 {
		goto l
	}
m:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+C+2))))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ac = bI & int32(int64(bK)^int64(bL<<(uint(bM)%32)))
	ad = bH + ac<<(uint(ab)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(bF+C&bG<<(uint(ab)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ac
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(C)
	if D == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bN-262) < uint32(C-D) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bO) {
		goto n
	}
	af = int32(uint32(ae) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = N - bP + 262
	if uint32(ag) <= uint32(N) {
		goto p
	}
	ah = 0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ai) < uint32(E) {
		goto r
	}
	aj = E
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = ak + N
	al = L + l
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	am = af
	s = bQ
	t = bR
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + ak
	an = G + n
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bU != s {
		r = n
		u = s
		v = t
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	if bV != t {
		r = n
		u = s
		v = t
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bW != bX {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = y + l
	ao = 3
	ap = o + ao
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	p = y + G
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ao))))
	if b0 != b1 {
		q = ap
		goto a
	}
	aq = 4
	ar = o + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+aq))))
	if b2 != b3 {
		q = ar
		goto a
	}
	as = 5
	at = o + as
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+as))))
	if b4 != b5 {
		q = at
		goto a
	}
	au = 6
	av = o + au
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+au))))
	if b6 != b7 {
		q = av
		goto a
	}
	aw = 7
	ax = o + aw
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+aw))))
	if b8 != b9 {
		q = ax
		goto a
	}
	ay = 8
	az = o + ay
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+ay))))
	if ca != cb {
		q = az
		goto a
	}
	aA = 9
	aB = o + aA
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+aA))))
	if cc != cd {
		q = aB
		goto a
	}
	aC = y + 8
	aD = 10
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(o+aD))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+aD))))
	if ce == cf {
		goto v
	}
w:
	q = aC + l + 2
a:
	aE = q - (l + 258)
	z = aE + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if aj <= z {
		goto x
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aE+l+257))))
	r = z
	u = cg
	v = ch
b:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bT+F&bS<<1))))
	if uint32(aF) <= uint32(ah) {
		H = r
		goto f
	}
	aG = am - 1
	if aG != 0 {
		F = aF
		n = r
		am = aG
		s = u
		t = v
		goto t
	}
	H = r
f:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cI))))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aW + x
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+cJ))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aY + x
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cK))) = uint8(aX)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aZ + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	*(*uint8)(unsafe.Add(a, uint32(aZ+cL))) = uint8(aV)
	a0 = l0 + 148 + aV<<2
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cN = cM + x
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cO - x
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a1 = cP + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a1
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[238])))
	if cQ != cR {
		goto c
	}
	W = a1
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= X {
		goto C
	}
	a4 = 0
D:
	m.StepsLeft = b - 1
	Fn13901(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cY
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c3))) = uint8(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = uint16(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	bb = c6 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto h
	}
	if f != 0 {
		goto J
	}
K:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c9 + f
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = da + f
	db = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dc - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
h:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if df != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[242]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	if dB == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= Z {
		goto P
	}
	bt = 0
Q:
	m.StepsLeft = b - 1
	Fn13901(m, l0, bt, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	if bu == 16 {
		goto R
	}
	if bu < 8 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[241]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	bA = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239]))) = bA
S:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bB) < uint32(bC) {
		goto U
	}
	h = bC
V:
	if h == 0 {
		goto j
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bD - h
	if bD != h {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
j:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
d:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ci
	goto A
l:
	m.StepsLeft = b - 1
	Fn13884(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1|base.B2i32(262 <= uint32(K)) == 0 {
		goto Y
	}
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
Y:
	m.StepsLeft = b
	return 0
n:
	af = ae
	goto o
p:
	ah = ag
	goto q
r:
	aj = ai
	goto s
v:
	if uint32(y+2) < 250 {
		y = aC
		goto u
	}
	goto w
x:
	H = z
	goto f
y:
	O = H
	goto z
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cS + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = cT + V
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cU & int32(int64(cV)^int64(a3<<(uint(cW)%32)))
	if aP != aQ {
		goto c
	}
	W = V
	goto g
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aH + A
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = ck - cl
	*(*uint8)(unsafe.Add(a, uint32(aH+cj))) = uint8(Q)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aI + A
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	cn = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aI+cm))) = uint8(cn)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236]))) = aJ + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[237])))
	aK = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aJ+co))) = uint8(aK)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aK&255)+uint32(_consts[243]))))
	aL = l0 + 1176 + cp<<2
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cr = cq + A
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cr)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto aa
	}
	aM = int32(uint32(R)>>7) + 24992336
ab:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = l0 + 2440 + cs<<2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	cu = ct + 1
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aO = cv - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[238])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[236])))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if base.B2i32(uint32(aO) < 3)|base.B2i32(uint32(cw) < uint32(B)) != 0 {
		goto Z
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aR
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cx + aR
	S = B - 2
	aS = cy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(w+cD+2))))
	T = int32(int64(cF)^int64(aS<<(uint(cE)%32))) & cC
	aT = cB + T<<(uint(I)%32)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(cA+w&cz<<(uint(I)%32)))) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(w)
	U = w + I
	aU = S - I
	if aU != -1 {
		w = U
		S = aU
		aS = T
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aP != aQ {
		goto c
	}
	W = U
	goto g
aa:
	aM = R + 24992080
	goto ab
C:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cX + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+cZ))) = uint8(c0)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c1))) = uint8(c2)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c7, c8, f)
	goto K
M:
	bg = bf
	goto N
e:
	m.StepsLeft = b
	return aa
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= Y {
		goto ad
	}
	bh = 0
ae:
	m.StepsLeft = b - 1
	Fn13901(m, l0, bh, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dh
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	if bi == 16 {
		goto af
	}
	if bi < 8 {
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn + 1
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dm))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[241]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))) = uint16(do)
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	bo = dp - 8
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))) = bo
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bp) < uint32(bq) {
		goto ai
	}
	g = bq
aj:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto ak
	}
al:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ds + g
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dt + g
	du = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dv - g
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br - g
	if br != g {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dw
k:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	if dy == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return 3
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = dg + Y
	goto ae
af:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj + bk
	di = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+di))) = uint8(dj)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl + bk
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[241]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dk))) = uint8(dl)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))) = uint16(bm)
	bo = bm
	goto ah
ai:
	g = bp
	goto aj
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, dq, dr, g)
	goto al
am:
	bs = 2
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dz != 0 {
		aa = bs
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dA != 0 {
		aa = bs
		goto e
	}
	goto an
i:
	aa = 1
	goto e
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bt = dC + Z
	goto Q
R:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bv + bw
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(bv+dE))) = uint8(dF)
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + bw
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[241]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dG))) = uint8(dH)
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = uint16(by)
	bA = by
	goto T
U:
	h = bB
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn14130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, aM, L, aN, ab, aO, h, aP, N, aQ, aR, u, ac, aS, k int32
	var ad, o, v, aT, aU, aV, aW, aX, aY, ae, aZ, a0, a1, a2, a3, a4 int32
	var E, O, P, w, F, af, a5, ag, ah, ai, Q, aj, i, a6, ak, a7 int32
	var a8, a9, ba, al, bb, bc, bd, R, be, am, an, bf, bg, bh, S, T int32
	var U, ao, ap, aq, ar, l, p, e, d, V, bi, as, bj, bk, at, au int32
	var av, bl, j, x, aw, ax, bm, bn, bo, bp, bq, br, ay, y, bs, az int32
	var bt, bu, bv, bw, bx, by, bz, bA, q, bB, aA, bC, z, bD, bE, bF int32
	var aB, bG, bH, W, r, bI, G, bJ, bK, f, aC, aD, aE, aF, A, bL int32
	var bM, bN, bO, bP, bQ, aG, bR, bS, bT, bU, bV, bW, H, B, I, s int32
	var bX, J, bY, bZ, b0, b1, aH, b2, n, C, X, K, Y, Z, aI, t int32
	var D, aJ, b3, g int32
	var b4, aK, aa, b5 int64
	aL = m.G0
	c = aL - 96
	m.G0 = c
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(L)+24)))
	if uint32(aN) <= uint32(aM) {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn14073(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+40))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aR-u) < uint32(N-aQ) {
		goto t
	}
	if uint32(l1) < uint32(u) {
		goto u
	}
	P = 0
	w = l2
	F = l1 - u
	af = l3
v:
	if P|base.B2i32(w == 0) != 0 {
		t = P
		D = w
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(N+ag)))
	ai = 16711935
	Q = base.I32_rotr(ah&ai, int32(8)) | base.I32_rotr(ah, int32(24))&ai
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Q
	aj = 4
	i = a5 - aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6&aj == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = base.I32_div_u_s(F, i)
	T = *(*int32)(unsafe.Add(a, uint32(bh+S<<2)))
	if T == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = T
	ao = S
	ap = T
	aq = F - S*i
x:
	if l4 != 0 {
		goto y
	}
	ar = 2
z:
	l = w
	p = ap
	e = aq
	d = af
	V = ao << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if uint32(bi) < uint32(p) {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = bk + V
	*(*int32)(unsafe.Add(a, uint32(at))) = p
	if uint32(i) <= uint32(e) {
		goto C
	}
	if uint32(i) < uint32(l+e) {
		goto D
	}
	j = l
E:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if l4|e != 0 {
		q = x
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		q = x
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+228))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != 0 {
		q = x
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp&32768 == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	y = d - 4
	if uint32(y) < uint32(l3) {
		q = ay
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+36)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, y, j+4, b5*base.I64_extend_i32_u(p-1))
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bx | (by<<16 | bz<<24 | bA<<8)
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	n = bv
	C = 0
e:
	X = l - j
	if X == 0 {
		g = n
		goto b
	}
	if n != 0 {
		t = n
		D = X
		goto d
	}
	K = X
	Y = C
	Z = j + d
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aI != 0 {
		l = K
		p = aI
		e = Y
		d = Z
		V = V + 4
		goto A
	}
	t = 0
	D = K
d:
	if t|base.B2i32(D == 0) != 0 {
		g = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79488
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8583454
	aJ = 11
	m.StepsLeft = b - 1
	Fn13917(m, aJ, 8838113, c+16)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = aJ
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 79308
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8583454
	ab = 11
	m.StepsLeft = b - 1
	Fn13917(m, ab, 8838113, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		g = ab
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79323
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583454
	ac = 11
	m.StepsLeft = b - 1
	Fn13917(m, ac, 8838113, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = ac
	goto b
u:
	if uint32(u) < uint32(l1+l2) {
		goto G
	}
	k = l2
H:
	ad = l1 + N
	if l4 != 0 {
		goto I
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, l3, ad, k)
f:
	O = 0
k:
	P = O
	w = l2 - k
	F = 0
	af = l3 + k
	goto v
G:
	k = u - l1
	goto H
I:
	o = *(*int32)(unsafe.Add(a, uint32(L)+72))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if aT&4 == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(aU) < uint32(aV) {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if aW == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aX = Fn14009(m, o)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = aX
m:
	if E != 0 {
		O = E
		goto k
	}
J:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, ad, l3, k)
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if ae != 0 {
		O = ae
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+156))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+168))
	if uint32(a0) < uint32(aZ) {
		goto K
	}
	m.StepsLeft = b - 1
	a3 = Fn14011(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	E = a3
	goto m
K:
	m.StepsLeft = b - 1
	a1 = Fn14010(m, o)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	E = a1
	goto m
i:
	U = 0
	if Q == U {
		t = U
		D = w
		goto d
	}
	ao = U
	ap = Q
	aq = F
	goto x
w:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aK = base.I64_extend_i32_u(i)
	aa = base.I64_div_s(b4+(aK+(base.I64_extend_i32_u(ag)^-1)), aK)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(a8) < aa<<2 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = ba
L:
	an = base.I32_wrap_i64(aa) << 2
	if an != 0 {
		goto M
	}
N:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bg = bf | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bg)
	goto i
n:
	al = *(*int32)(unsafe.Add(a, _consts[245]))
	if al == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bb = m.T0[al].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		g = 7
		goto b
	}
O:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	R = Fn13930(m, bd, aa<<3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if R != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
		am = R
		goto L
	}
	g = 7
	goto b
M:
	base.MemoryFill(m, am, int32(0), an)
	goto N
y:
	ar = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 79396
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8583454
	as = 11
	m.StepsLeft = b - 1
	Fn13917(m, as, 8838113, c+32)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = as
	goto b
C:
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	av = Fn14254(m, h, p, 0, c+92)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av != 0 {
		t = av
		D = l
		goto d
	}
	K = l
	Y = e - i
	Z = d
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = au
	K = l
	Y = e - i
	Z = d
	goto j
D:
	j = i - e
	goto E
c:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+220))
	m.StepsLeft = b - 1
	aA = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, p, c+88, ar)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aA != 0 {
		n = aA
		C = e
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if l4 == 0 {
		f = z
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if bD == 1 {
		goto Q
	}
R:
	aB = *(*int32)(unsafe.Add(a, _consts[245]))
	if aB != 0 {
		goto S
	}
	r = z
T:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if bI&32 == 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = bK - 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 79468
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8583454
	aH = 11
	m.StepsLeft = b - 1
	Fn13917(m, aH, 8838113, c+48)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = aH
	goto b
F:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	q = br
	goto c
U:
	m.StepsLeft = b - 1
	Fn13974(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto o
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = base.I32_rotr(aD&aE, int32(8)) | base.I32_rotr(aD, int32(24))&aE
	aF = aC + e + 4
	if l4 != 0 {
		goto V
	}
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, d, aF, j)
h:
	B = 0
p:
	I = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if s == I {
		n = B
		C = I
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if bX&32 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn13974(m, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	n = B
	C = I
	goto e
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF == 0 {
		f = z
		goto g
	}
	goto R
S:
	m.StepsLeft = b - 1
	bG = m.T0[aB].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bG != 0 {
		f = W
		goto g
	}
	if W == 0 {
		goto o
	}
	r = W
	goto T
V:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bL&4 == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bM) < uint32(bN) {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if bO == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bP = Fn14009(m, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	H = bP
r:
	if H != 0 {
		B = H
		goto p
	}
X:
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, aF, d, j)
	goto h
q:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if aG != 0 {
		B = aG
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+168))
	if uint32(bS) < uint32(bR) {
		goto Y
	}
	m.StepsLeft = b - 1
	bV = Fn14011(m, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	H = bV
	goto r
Y:
	m.StepsLeft = b - 1
	bT = Fn14010(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	H = bT
	goto r
W:
	J = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = bZ - 1
	n = B
	C = I
	goto e
}
func Fn14159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, v, K, L, N, O, n, o, ay, az, P, Q, R, S, T int32
	var U, V, p, aA, aB, w, x, y, W, aC, aD, X, Y, e, q, h int32
	var z, aE, aF, aG, r, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, Z, aa, A, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ab int32
	var s, ac, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ad, bg int32
	var bh, bi, t, bj, bk, bl, bm, bn, B, bo, bp, bq, C, br, bs, ae int32
	var bt, c, bu, i, af, D, ag, bv, j, bw, ah, bx, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, ai, bJ, aj, ak, al, am, k, d int32
	var an, bK, bL, f, ao, l, F, ap, aq, bM, bN, bO, g, ar, u, G int32
	var as, H, at int32
	var au, av, aw, ax int64
	_, _, _, _, _, _, _, _, _ = aN, aP, aY, a0, a8, ba, bp, bC, bE
	I = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 0 {
		goto i
	}
	n = I
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
	Q = l0 + 4
	R = l0 + 8
l:
	S = 75670044
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if T == 0 {
		e = S
		goto c
	}
	U = R
	V = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if n != aA {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = l1
	x = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if y == W {
		goto o
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[246]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[246]))))
	if aC != aD {
		goto f
	}
p:
	X = 1
	w = w + X
	x = x + X
	goto n
i:
	v = l1 + 1
	K = J
	L = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (L + K&223) * -1640531535
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O != 0 {
		v = v + 1
		K = O
		L = N
		goto q
	}
	n = N
	goto j
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = base.I32_rem_u_s(n, ay)
	P = o + az<<3
	Q = P
	R = P + 4
	goto l
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q != 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
t:
	as = 0
u:
	m.StepsLeft = b
	return as
v:
	e = S
	goto c
f:
	Y = V - 1
	if Y != 0 {
		U = p
		V = Y
		goto m
	}
	goto v
o:
	if y != 0 {
		goto p
	}
	e = p
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b
	return at
r:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
		m.StepsLeft = b
		return q
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
z:
	if h != 0 {
		goto A
	}
B:
	if o != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[247]))
	if aJ != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aT - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z != 0 {
		as = q
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto G
	}
H:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return q
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = base.I32_rem_u_s(aE, aF)
	r = o + aG<<3
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e == aH {
		goto K
	}
L:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI - 1
	goto D
K:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	goto L
E:
	aK = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		aN = 75669648
		aO = *(*int32)(unsafe.Add(a, _consts[249]))
		*(*int32)(unsafe.Add(a, _consts[249])) = aO - aL
		aP = 75669684
		aQ = *(*int32)(unsafe.Add(a, _consts[250]))
		*(*int32)(unsafe.Add(a, _consts[250])) = aQ - 1
		goto F
	}
a:
	m.StepsLeft = b
	return 0
G:
	aU = *(*int32)(unsafe.Add(a, _consts[247]))
	if aU != 0 {
		goto M
	}
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto H
M:
	aV = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 75669648
	aZ = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = aZ - aW
	a0 = 75669684
	a1 = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, _consts[250])) = a1 - 1
	goto N
I:
	s = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, _consts[247]))
	if a4 != 0 {
		goto P
	}
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto O
	}
	goto J
P:
	a5 = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 75669648
	a9 = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = a9 - a6
	ba = 75669684
	bb = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, _consts[250])) = bb - 1
	goto Q
s:
	be = *(*int32)(unsafe.Add(a, _consts[247]))
	if be != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	ae = m.T0[bs].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		goto e
	}
	m.StepsLeft = b
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = bu + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if uint32(i) < 5 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) <= uint32(af<<1) {
		goto b
	}
	if 1024 < uint32(i*24) {
		goto S
	}
	D = i * 3
T:
	if D == af {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[252]))
	if ag != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	j = Fn13928(m, base.I64_extend_i32_u(D<<3))
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[253]))
	if ah != 0 {
		goto W
	}
X:
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	bI = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	ai = m.T0[bI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = int32(uint32(ai) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = ai & -8
	if ak != 0 {
		goto aa
	}
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	if al == am {
		goto b
	}
	k = 0
	d = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = base.I32_rem_u_s(bK, aj)
	f = j + bL<<3
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if F != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
af:
	ap = d
ag:
	if an != 0 {
		k = ap
		d = an
		goto ac
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = base.I32_rem_u_s(bM, bN)
	g = aq + bO<<3
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if G != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
aj:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	goto t
R:
	bf = *(*int32)(unsafe.Add(a, _consts[254]))
	m.StepsLeft = b - 1
	ad = m.T0[bf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[255]))
	if uint32(bh) <= 19 {
		goto ak
	}
al:
	au = *(*int64)(unsafe.Add(a, _consts[256]))
	if au <= 0 {
		goto h
	}
	av = int64(*(*uint32)(unsafe.Add(a, _consts[249])))
	aw = base.I64_extend_i32_s(ad)
	if au-aw <= av {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[257])) = 0
h:
	bi = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	t = m.T0[bi].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if t == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[249]))
	B = bl + bn
	*(*int32)(unsafe.Add(a, _consts[249])) = B
	bo = *(*int32)(unsafe.Add(a, _consts[258]))
	if uint32(bo) < uint32(B) {
		goto ao
	}
ap:
	bp = 75669684
	bq = *(*int32)(unsafe.Add(a, _consts[250]))
	C = bq + 1
	*(*int32)(unsafe.Add(a, _consts[250])) = C
	br = *(*int32)(unsafe.Add(a, _consts[259]))
	if uint32(C) <= uint32(br) {
		c = t
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[259])) = C
	c = t
	goto e
ak:
	*(*int32)(unsafe.Add(a, _consts[255])) = 20
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[257])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[260]))
	if base.B2i32(ax == 0)|base.B2i32(av < ax-aw) != 0 {
		goto h
	}
	m.StepsLeft = b
	return l2
an:
	m.StepsLeft = b
	return l2
ao:
	*(*int32)(unsafe.Add(a, _consts[258])) = B
	goto ap
S:
	D = 128
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
Y:
	by = *(*int32)(unsafe.Add(a, _consts[247]))
	if by != 0 {
		goto aq
	}
ar:
	bG = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Z
aq:
	bz = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 75669648
	bD = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = bD - bA
	bE = 75669684
	bF = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, _consts[250])) = bF - 1
	goto ar
aa:
	base.MemoryFill(m, j, int32(0), ak)
	goto ab
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	ap = k
	goto ag
as:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	goto at
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto aj
w:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	goto x
}
func Fn14516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, p, c, bf, bg, ac, bh, ad, bi, bj, ae, af, bk, C, ag, D int32
	var E, bl, bm, bn, ah, bo, ai, bp, bq, br, bs, bt, bu, F, bv, aj int32
	var bw, bx, ak, by, bz, bA, al, bB, bC, am, bD, bE, bF, bG, bH, q int32
	var e, an, r, d, bI, ao, G, bJ, s, t, u, ap, aq, bK, ar, as int32
	var at, bL, au, av, bM, n, aw, ax, v, bN, H, I, J, ay, bO, bP int32
	var az, w, K, aA, bQ, bR, aB, aC, L, aD, aE, aF, N, aG, bS, bT int32
	var aH, aI, aJ, aK, aL, aM, aN, x, bU, bV, O, P, Q, aO, bW, bX int32
	var aP, aQ, R, aR, aS, o, aT, aU, bY, bZ, aV, S, aW, b0, f, aX int32
	var g, aY, T, b1, b2, b3, U, b4, b5, b6, b7, b8, aZ, b9, ca, cb int32
	var a0, cc, h, V, cd, a1, ce, cf, cg, y, z, ch, a2, ci, cj, a3 int32
	var W, a4, ck, i, a5, j, a6, X, cl, cm, cn, Y, co, cp, cq, cr int32
	var cs, a7, ct, cu, cv, a8, cw, k, Z, cx, a9, cy, cz, cA, A, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, ba, cT, cU, cV, bb, cW, l, aa, cX, ab, cY, cZ, c0, B, c1 int32
	var bc, c2 int32
	var bd int64
	_, _, _, _, _, _, _ = b1, ce, cl, cy, cM, cO, cY
	be = m.G0
	p = be - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if bf != 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(bh)
	ad = l0 + 4
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+78)))
	if bj&1 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= C {
		goto r
	}
s:
	if bi&1 == 0 {
		goto t
	}
u:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if bq == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = br | 16
h:
	if l1 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ak = Fn14529(m, c, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 <= ak {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bA != 0 {
		goto i
	}
	q = l1
	e = 0
j:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	d = Fn13942(m, c, base.I64_extend_i32_u(r)+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if r != 0 {
		goto x
	}
y:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(ao)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[261]))))
	if bJ < ao {
		goto z
	}
A:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au < av {
		goto B
	}
C:
	o = 0
D:
	if o != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	z = Fn14103(m, l0, 0, d, e)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if a2 == 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	a3 = -1
	W = cj + 12
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if a2 != ck {
		a3 = a4
		W = W + 16
		goto G
	}
	i = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a5 != 0 {
		goto I
	}
	j = l0
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	X = int32(1) << (uint(i) % 32)
	if a6&X != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = int32(int64(X) | int64(a6))
	if i != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	cl = Fn13999(m, j)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = int32(int64(cn) | int64(X))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y + 3
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn14680(m, l0, i, Y, co, 8634857)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn14681(m, l0, z, 0, Y, cq+1, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 == 0 {
		goto K
	}
	k = a7
L:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if cx <= Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Z + 1
	cA = *(*int32)(unsafe.Add(a, uint32(k)+104))
	A = cA + Z*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = 155
c:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(cB) <= uint32(d) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cC) <= uint32(d) {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(cE) {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
b:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cS != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ba == 0 {
		goto O
	}
	l = ba
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+108))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if cX <= aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = aa + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	B = c0 + aa*20
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(B)+1)) = bd
	c1 = 170
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(B)+9)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
d:
	m.G0 = p + 16
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c2 + 1
	goto d
p:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn14114(m, c, ae, ad, ae)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if af != 0 {
		bc = af
		goto m
	}
	goto q
a:
	m.StepsLeft = b
	return
r:
	ag = 4
	D = C + 1
	E = C<<(uint(ag)%32) - ag
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+E)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+78)))
	if bn&1 == 0 {
		goto S
	}
T:
	ai = D - 1
	if 2 < uint32(ai) {
		D = ai
		E = E - 16
		goto R
	}
	goto s
S:
	m.StepsLeft = b - 1
	ah = Fn14114(m, c, D-2, ad, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ah != 0 {
		bc = ah
		goto m
	}
	goto T
t:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp & -2
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bs <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14679(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bu < 3 {
		goto b
	}
	F = 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn14679(m, l0, F)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = F + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj < bw {
		F = aj
		goto U
	}
	goto b
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+201)))
	if bB != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	am = Fn14529(m, al, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if am < 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bF == 0 {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am<<4)))
	q = l2
	e = bH
	goto j
w:
	m.StepsLeft = b - 1
	Fn14679(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8695330, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8855010, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
X:
	q = l2
	e = 0
	goto j
x:
	base.MemoryCopy(m, d, an, r)
	goto y
z:
	if G == 91 {
		goto Y
	}
	s = G
Z:
	t = d
	u = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	if s == ap {
		goto ab
	}
	ar = ap
	as = u
ac:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	at = 1
	t = t + at
	u = as + at
	goto aa
Y:
	s = 93
	goto Z
ad:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bL)
	goto A
ab:
	aq = u + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aq))))
	if s != bK {
		goto ad
	}
	ar = s
	as = aq
	goto ac
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = au
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(uint32(n) < 2)
	ax = bM + (n^aw)<<4
	v = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if e == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = bN
	I = e
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == ay {
		goto ag
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[246]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[246]))))
	if bO != bP {
		goto ah
	}
ai:
	az = 1
	H = H + az
	I = I + az
	goto af
f:
	aS = n + 1
	if aS != av {
		n = aS
		goto ae
	}
	goto C
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 0 {
		goto aj
	}
	aC = aB
	L = d + 1
	aD = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = (aD + aC&223) * -1640531535
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF != 0 {
		aC = aF
		L = L + 1
		aD = aE
		goto ak
	}
	N = aE
al:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if aG != 0 {
		goto am
	}
	aI = v + 28
	aJ = v + 32
an:
	aK = 75670044
	aL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aL == 0 {
		R = aK
		goto g
	}
	aM = aJ
	aN = aL
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if N != bU {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = bV
	P = d
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aO {
		goto aq
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[246]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[246]))))
	if bW != bX {
		goto n
	}
ar:
	aP = 1
	O = O + aP
	P = P + aP
	goto ap
ah:
	if aw != n {
		goto f
	}
	w = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[262]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	if K == aA {
		goto at
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[246]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[246]))))
	if bQ != bR {
		goto f
	}
au:
	w = w + 1
	goto as
ag:
	if J != 0 {
		goto ai
	}
	goto e
at:
	if K != 0 {
		goto au
	}
	goto e
aj:
	N = 0
	goto al
am:
	bS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bT = base.I32_rem_u_s(N, bS)
	aH = aG + bT<<3
	aI = aH
	aJ = aH + 4
	goto an
g:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aR != 0 {
		o = aR
		goto D
	}
	goto f
av:
	R = aK
	goto g
n:
	aQ = aN - 1
	if aQ != 0 {
		aM = x
		aN = aQ
		goto ao
	}
	goto av
aq:
	if Q != 0 {
		goto ar
	}
	R = x
	goto g
E:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	if aU == 0 {
		goto aw
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	aV = -1
	S = bZ + 12
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU != b0 {
		aV = aW
		S = S + 16
		goto ax
	}
	f = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aX != 0 {
		goto az
	}
	g = l0
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+92))
	T = int32(1) << (uint(f) % 32)
	if aY&T != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = int32(int64(T) | int64(aY))
	if f != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	b1 = Fn13999(m, g)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = int32(int64(b3) | int64(T))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U + 3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn14680(m, l0, f, U, b4, 8415200)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn14681(m, l0, aT, o, U, b6+1, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ == 0 {
		goto aB
	}
	h = aZ
aC:
	V = *(*int32)(unsafe.Add(a, uint32(h)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if cd <= V {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = V + 1
	cg = *(*int32)(unsafe.Add(a, uint32(h)+104))
	y = cg + V*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y))) = 155
	goto c
aw:
	f = -32768
	goto ay
az:
	g = aX
	goto aA
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b9 == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	a0 = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	h = a0
	goto aC
aE:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cb = ca | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cb)
	goto aF
aD:
	a1 = 0
	m.StepsLeft = b - 1
	ce = Fn14121(m, h, 155, f, a1, a1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
F:
	i = -32768
	goto H
I:
	j = a5
	goto J
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ct == 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	a8 = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
	k = a8
	goto L
aG:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cv = cu | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cv)
	goto aH
M:
	a9 = 0
	m.StepsLeft = b - 1
	cy = Fn14121(m, k, 155, i, a9, a9)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
l:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cG != 0 {
		goto aI
	}
	cI = *(*int32)(unsafe.Add(a, _consts[247]))
	if cI != 0 {
		goto aJ
	}
aK:
	cQ = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	m.T0[cQ].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
N:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
aI:
	m.StepsLeft = b - 1
	Fn13922(m, c, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
aJ:
	cJ = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 75669648
	cN = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = cN - cK
	cO = 75669684
	cP = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, _consts[250])) = cP - 1
	goto aK
O:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cT == 0 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	bb = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bb == 0 {
		goto d
	}
	l = bb
	goto P
aL:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cV = cU | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cV)
	goto aM
Q:
	ab = 0
	m.StepsLeft = b - 1
	cY = Fn14121(m, l, 170, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aA, d, c, f, s, aB, t, aC, u, K, L, N, O, v, w int32
	var aD, P, aE, aF, aG, aH, Q, R, S, T, aI, x, aJ, aK, aL, aM int32
	var aN, aO, aP, U, y, V, W, g, aQ, aR, X, z, Y, A, aS, B int32
	var Z, aT, aU, aa, aV, aW, ab, h, ac, i, ad, aX, ae, af, aY, ag int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, ah, n, ai, bb int32
	var bc, bd, be, bf, bg, bh, aj, bi, bj, bk, bl, ak, bm, C, bn, bo int32
	var bp, bq, br, bs, al, j, bt, bu, bv, bw, D, bx, by, bz, bA, e int32
	var o, bB, am, E, an, bC, F, bD, ao, bE, bF, bG, p, ap, aq, ar int32
	var q, bH, bI, bJ, bK, bL, as, at, G, bM, au, bN, bO, bP, r, av int32
	var aw, ax, bQ, H, bR, bS, bT, bU, k, ay, I, bV, az, J, bW int32
	_, _, _, _ = by, bE, bN, bS
	l = 0
	aA = m.G0
	d = aA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if base.B2i32(l1 == l)|base.B2i32(c == l) != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch f - 19 {
	case 0:
		goto k
	default:
		as = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		h = l3
		ac = f
		goto f
	case 156:
		goto q
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at&268435457 == 268435456 {
		goto s
	}
	if at&536870913 == 536870912 {
		goto b
	}
	aw = base.B2i32(as != 0)
	m.StepsLeft = b - 1
	ax = Fn14700(m, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bR <= H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	k = bU + H*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(k))) = 16
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay == 0 {
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(I) {
		goto g
	}
	bV = I + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(l0+I<<2)+132)) = ay
g:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(J) {
		goto c
	}
	bW = J + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0+J<<2)+132)) = az
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	if l3 != 0 {
		goto u
	}
	an = E
v:
	m.StepsLeft = b - 1
	Fn14705(m, l0, l1, E, an)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bD <= F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = bG + F*20
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(p))) = 9
x:
	aq = 0
	ar = aq - am
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+64))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bH+bI < aq {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(bK+ar<<2))) = bL
	goto b
n:
	m.StepsLeft = b - 1
	Fn14706(m, l0, l1, l2, 8669, l3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
p:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	C = Fn14700(m, l0, bm, d+12)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bo == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+83)))
	if bq == 0 {
		goto z
	}
	j = 75670064
A:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bt != C {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bu != 95 {
		goto d
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	bw = bv | 128
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bw)
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bx <= D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = bA + D*20
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(o)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(o)
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 176 {
		goto C
	}
	ae = ad
D:
	af = ae & 255
	if af != 177 {
		goto E
	}
	ag = i
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1 < a0 {
		as = h
		goto r
	}
G:
	if h == 128 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a1&4194304 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a2 = Fn14702(m, l0, l1, d+4, d, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = a4
	n = a2
	ai = a5
H:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn14701(m, l0, bb, bc, ac, ah, ai, l2, h, int32(uint32(bd)>>10)&1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	if h != 0 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+83)))
	if bk != 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = bl + n*20
K:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bi
	goto b
m:
	if f == 45 {
		goto L
	}
	ab = 53
M:
	h = 128
	ac = ab
	goto f
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if V&532480 == 0 {
		A = y
		goto i
	}
	W = V
	g = y
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W&524288 != 0 {
		goto O
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR != 114 {
		A = g
		goto i
	}
	X = g + 12
P:
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Y&532480 != 0 {
		W = Y
		g = z
		goto N
	}
	A = z
i:
	aS = base.B2i32(U == 46)
	if U == 46 {
		goto Q
	}
	B = 0
R:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	aa = 0
	if aS^base.B2i32(aU != aa) == aa {
		goto S
	}
	m.StepsLeft = b - 1
	Fn14609(m, l0, Z, l2, B)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn14609(m, l0, aO, l2, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((s-43)&255) {
		v = l1
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn14710(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	u = Fn14710(m, aC)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&268435457 != 268435456 {
		goto T
	}
U:
	if s == 44 {
		goto V
	}
	N = u
W:
	w = N
X:
	if l1 != w {
		goto Y
	}
	P = l1 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	if aF&64 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	if aH&64 != 0 {
		goto j
	}
	Q = P
	R = l1 + 16
Z:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == 44 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn14674(m, l0, T, l2, l3)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14674(m, l0, S, l2, l3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	w = v
	goto X
ab:
	if base.B2i32(K&536870913 != 536870912)&base.B2i32(L&268435457 != 268435456) != 0 {
		v = l1
		goto e
	}
	if s == 44 {
		goto ac
	}
	O = t
ad:
	v = O
	goto e
T:
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if L&536870913 != 536870912 {
		goto ab
	}
	goto U
V:
	N = t
	goto W
ac:
	O = u
	goto ad
Y:
	m.StepsLeft = b - 1
	Fn14674(m, l0, w, l2, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	Q = l1 + 16
	R = P
	goto Z
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = aI - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	m.StepsLeft = b - 1
	Fn14609(m, l0, T, x, l3^16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14674(m, l0, S, l2, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14596(m, c, x)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = aQ + 8
	goto P
Q:
	B = 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn14674(m, l0, Z, l2, B)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
L:
	ab = 54
	goto M
C:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = aX
	goto D
E:
	if af != 139 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ag = aY
	goto F
h:
	m.StepsLeft = b - 1
	a6 = Fn14700(m, l0, i, d+12)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a9 = Fn14700(m, l0, a8, d+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = a6
	n = 0
	ai = a9
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+83)))
	if bg != 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = bh + n*20
af:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l2
	goto b
ae:
	aj = 75670064
	goto af
J:
	ak = 75670064
	goto K
z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = 20
	j = br + bs*al - al
	goto A
B:
	m.StepsLeft = b - 1
	by = Fn14121(m, c, f, C, l2, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
u:
	an = l2
	goto v
w:
	ao = 0
	m.StepsLeft = b - 1
	bE = Fn14121(m, c, 9, ao, l2, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn14673(m, q, c, ar)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(bM <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = G + 1
		bP = *(*int32)(unsafe.Add(a, uint32(c)+104))
		r = bP + G*20
		av = 0
		*(*int32)(unsafe.Add(a, uint32(r)+16)) = av
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(r)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(r))) = 9
		goto b
	}
	au = 0
	m.StepsLeft = b - 1
	bN = Fn14121(m, c, 9, au, l2, au)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bS = Fn14121(m, c, 16, ax, l2, aw)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14766(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, cv, d, cw, a5, bM, bN, cx, a6, cy, a7, cz, bO, cA, n, f int32
	var V, u, o, B, C, D, v, E, F, G, H, I, J, K, cB, a8 int32
	var bP, cC, cD, bQ, bR, W, c, a9, X, bS, Y, L, bT, g, w, ba int32
	var N, Z, x, y, aa, O, ab, P, ak, cE, cF, cG, bU, cH, cI, bV int32
	var cJ, cK, cL, cM, cN, cO, cP, bb, cQ, cR, al, ac, bW, bc, bX, bd int32
	var bY, be, bf, h, bg, i, bh, j, cS, cT, q, k, l, cU, cV, r int32
	var ad, Q, bZ, bi, bj, b0, b1, b2, b3, b4, p, bk, bl, cW, cX, am int32
	var bm, b5, bn, cY, bo, b6, bp, bq, br, cZ, bs, b7, b8, b9, c0, an int32
	var ca, cb, cc, ao, ap, cd, ce, cf, c1, bt, cg, ch, ci, cj, ck, c2 int32
	var cl, c3, aq, cm, s, cn, co, bu, ar, as, bv, at, au, av, aw, ax int32
	var ay, bw, az, aA, aB, aC, aD, aE, aF, aG, aH, cp, aI, bx, e, ae int32
	var aJ, af, by, bz, bA, ag, bB, bC, bD, bE, aK, bF, c4, c5, cq, cr int32
	var ah, bG, c6, c7, c8, bH, c9, aL, aM, R, aN, aO, S, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, ai, aX, aY, aZ, cs, bI, bJ int32
	var z, T, U, da, db, dc, dd, de, t, A, df, dg, aj, dh, ct, a0 int64
	var a1, bK, bL, cu, di, a2, a3 int64
	_, _ = cY, cZ
	a4 = 0
	z = 0
	cv = m.G0
	d = cv - 608
	m.G0 = d
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	a7 = cx + cy*48
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+20)))
	if cz&16|base.B2i32(bN <= a4) != 0 {
		bI = d
		bJ = a4
		goto g
	}
	bO = 8
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	n = l0
	T = l1
	U = l2
	f = d
	V = 0
	u = a6
	o = bM
	B = a4
	C = d + 120
	D = a5
	v = cA
	E = a6 + 24
	F = d + bO
	G = d - -64
	H = bM + bN*48
	I = a7 + bO
	J = d + 130
	K = d + 128
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if cB&2 == 0 {
		goto m
	}
	da = *(*int64)(unsafe.Add(a, uint32(u)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	db = *(*int64)(unsafe.Add(a, uint32(a8)+416))
	if da&db == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if cC&1 == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bP)+36))
	if cD == v {
		goto h
	}
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
d:
	if S != 0 {
		bI = R
		bJ = S
		goto g
	}
	cs = aP + 48
	if uint32(cs) < uint32(ai) {
		n = aM
		T = a2
		U = a3
		f = R
		V = aN
		u = aO
		o = cs
		B = aQ
		C = aR
		D = aS
		v = aT
		E = aU
		F = aV
		G = aW
		H = ai
		I = aX
		J = aY
		K = aZ
		goto l
	}
	bI = R
	bJ = S
g:
	m.G0 = bI + 608
	m.StepsLeft = b
	return bJ
m:
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
	goto d
n:
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
	goto d
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = de
	bR = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = f + 56
	if bQ <= 0 {
		goto o
	}
	W = n
	t = T
	A = U
	c = f
	a9 = V
	X = u
	bS = 0
	Y = o
	L = bR
	bT = B
	g = C
	w = D
	ba = 1
	N = v
	Z = E
	x = F
	y = G
	aa = H
	O = I
	ab = J
	P = K
	ak = bR + bQ*48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+13)))
	if cE&4 != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cG != N {
		ar = W
		a0 = t
		a1 = A
		as = c
		bv = a9
		at = X
		au = bS
		av = Y
		aw = bT
		ax = g
		ay = w
		bw = ba
		az = N
		aA = Z
		aB = x
		aC = y
		aD = aa
		aE = O
		aF = ab
		aG = P
		aH = ak
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = L
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = bU
	cH = 44
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cI
	bV = c + 192
r:
	cJ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bV
	cK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+43)))
	if cL == 1 {
		goto s
	}
	m.StepsLeft = b - 1
	cO = Fn14765(m, c+168, t)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto e
	}
	bb = cO
t:
	if bb == 0 {
		goto u
	}
	al = bb
v:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if ac == 0 {
		goto w
	}
	if ba != 0 {
		goto x
	}
	bc = a9 & 65535
	bX = bc << 4
	if bX != 0 {
		goto y
	}
z:
	bd = 0
	if bc != 0 {
		goto A
	}
	bu = bd
B:
	ar = W
	a0 = t
	a1 = A
	as = c
	bv = bu
	at = X
	au = al
	av = Y
	aw = bu
	ax = g
	ay = w
	bw = bd
	az = N
	aA = Z
	aB = x
	aC = y
	aD = aa
	aE = O
	aF = ab
	aG = P
	aH = ak
i:
	cp = L + 48
	if uint32(cp) < uint32(aH) {
		W = ar
		t = a0
		A = a1
		c = as
		a9 = bv
		X = at
		bS = au
		Y = av
		L = cp
		bT = aw
		g = ax
		w = ay
		ba = bw
		N = az
		Z = aA
		x = aB
		y = aC
		aa = aD
		O = aE
		ab = aF
		P = aG
		ak = aH
		goto p
	}
	aI = ar
	bK = a0
	bL = a1
	bx = as
	e = at
	ae = au
	aJ = av
	af = aw
	by = ax
	bz = ay
	bA = az
	ag = aA
	bB = aB
	bC = aC
	bD = aD
	bE = aE
	aK = aF
	bF = aG
j:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aJ
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8192
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(cq)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cq)
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = cu
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cu
	if ae != 0 {
		aL = ae
		goto f
	}
	cr = af & 65535
	if cr == 0 {
		aL = ae
		goto f
	}
	ah = aK
	bG = 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(c6)
	di = *(*int64)(unsafe.Add(a, uint32(ah-10)))
	*(*int64)(unsafe.Add(a, uint32(e))) = di
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	c8 = c7 + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(c8)
	m.StepsLeft = b - 1
	bH = Fn14811(m, aI, e)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto e
	}
	if bH != 0 {
		aL = bH
		goto f
	}
	if uint32(bG) < uint32(cr) {
		ah = ah + 16
		bG = bG + 1
		goto C
	}
	aL = bH
f:
	aM = aI
	a2 = bK
	a3 = bL
	R = bx
	aN = af
	aO = e
	S = aL
	aP = aJ
	aQ = af
	aR = by
	aS = bz
	aT = bA
	aU = ag
	aV = bB
	aW = bC
	ai = bD
	aX = bE
	aY = aK
	aZ = bF
	goto d
o:
	aI = n
	bK = T
	bL = U
	bx = f
	e = u
	ae = 0
	aJ = o
	af = B
	by = C
	bz = D
	bA = v
	ag = E
	bB = F
	bC = G
	bD = H
	bE = I
	aK = J
	bF = K
	goto j
q:
	cF = *(*int32)(unsafe.Add(a, uint32(L)+24))
	bV = cF
	goto r
s:
	m.StepsLeft = b - 1
	cM = Fn14764(m, c+168, t, A)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN == 0 {
		bb = cM
		goto t
	}
e:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	cQ = Fn14766(m, c+168, t, A)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto e
	}
	al = cQ
	goto v
w:
	aI = W
	bK = t
	bL = A
	bx = c
	e = X
	ae = al
	aJ = Y
	af = 0
	by = g
	bz = w
	bA = N
	ag = Z
	bB = x
	bC = y
	bD = aa
	bE = O
	aK = ab
	bF = P
	goto j
x:
	bW = ac << 4
	if bW != 0 {
		goto D
	}
E:
	ar = W
	a0 = t
	a1 = A
	as = c
	bv = ac
	at = X
	au = al
	av = Y
	aw = ac
	ax = g
	ay = w
	bw = 0
	az = N
	aA = Z
	aB = x
	aC = y
	aD = aa
	aE = O
	aF = ab
	aG = P
	aH = ak
	goto i
D:
	base.MemoryCopy(m, g, y, bW)
	goto E
y:
	base.MemoryCopy(m, x, g, bX)
	goto z
A:
	bY = bd
	be = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = x + be<<4
	h = bY
	bg = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*int16)(unsafe.Add(a, uint32(bf)+8)))
	bh = y + bg<<4
	j = int32(*(*int16)(unsafe.Add(a, uint32(bh)+8)))
	if j <= i {
		goto H
	}
	if i+49 < j {
		q = j
		goto a
	}
	if i+31 < j {
		goto I
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j-i)+uint32(_consts[263]))))
	q = j + cT
a:
	df = *(*int64)(unsafe.Add(a, uint32(bh)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(bf)+10)))
	l = int32(*(*int16)(unsafe.Add(a, uint32(bh)+10)))
	if l <= k {
		goto J
	}
	if k+49 < l {
		r = l
		goto b
	}
	if k+31 < l {
		goto K
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l-k)+uint32(_consts[263]))))
	r = l + cV
b:
	dg = *(*int64)(unsafe.Add(a, uint32(bf)))
	aj = df | dg
	ad = h & 65535
	if ad == 0 {
		goto k
	}
	Q = P
	bZ = h
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = Q - 8
	bj = base.I32_extend16_s(q)
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
	if bj <= b0 {
		goto M
	}
N:
	if b0 <= bj {
		goto O
	}
P:
	b1 = bZ - 1
	if b1&65535 != 0 {
		Q = Q + 16
		bZ = b1
		goto L
	}
	if uint32(ad) < 3 {
		goto k
	}
	b2 = ad - 1
	b3 = 3
	b4 = b2 & b3
	if uint32(b3) <= uint32((h-2)&65535) {
		goto Q
	}
	cb = g
	cc = 1
R:
	ao = g + cc<<4
	ap = cb
	cd = b4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*int16)(unsafe.Add(a, uint32(ap)+8)))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(ao+8))))
	c1 = base.B2i32(ce < cf)
	if ce < cf {
		goto T
	}
	bt = ap
U:
	cg = cd - 1
	if cg != 0 {
		ao = ao + 16
		ap = bt
		cd = cg
		goto S
	}
	ch = bt
	ci = ap
	cj = c1
V:
	if cj != 0 {
		goto W
	}
	ck = ci + 8
X:
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	if c2 <= bj {
		s = h
		goto c
	}
	aq = ch
	cm = h
Y:
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(aq))) = aj
	*(*uint16)(unsafe.Add(a, uint32(aq)+10)) = uint16(r)
	s = cm
c:
	cn = bg + 1
	if cn != ac {
		h = s
		bg = cn
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(s)
	co = be + 1
	if co != bc {
		bY = s
		be = co
		goto F
	}
	bu = s
	goto B
H:
	if j+49 < i {
		q = i
		goto a
	}
	if !(j+31 < i) {
		cS = int32(*(*uint8)(unsafe.Add(a, uint32(i-j)+uint32(_consts[263]))))
		q = i + cS
		goto a
	}
	q = i + 1
	goto a
I:
	q = j + 1
	goto a
J:
	if l+49 < k {
		r = k
		goto b
	}
	if !(l+31 < k) {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(k-l)+uint32(_consts[263]))))
		r = k + cU
		goto b
	}
	r = k + 1
	goto b
K:
	r = l + 1
	goto b
k:
	aq = g + ad<<4
	cm = h + 1
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(bi))) = aj
	cl = Q + 2
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(cl))))
	if c3 <= base.I32_extend16_s(r) {
		s = h
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(r)
	s = h
	goto c
M:
	dh = *(*int64)(unsafe.Add(a, uint32(bi)))
	if dh&aj == aj {
		goto Z
	}
	goto N
O:
	ct = *(*int64)(unsafe.Add(a, uint32(bi)))
	if ct&aj == ct {
		s = h
		goto c
	}
	goto P
Q:
	p = c + 112
	bk = g
	bl = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*int16)(unsafe.Add(a, uint32(bk)+8)))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(p+32))))
	if cW < cX {
		goto ab
	}
	am = bk
ac:
	bm = int32(*(*int16)(unsafe.Add(a, uint32(am)+8)))
	b5 = p + 48
	bn = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
	cY = base.B2i32(bm < bn)
	if bm < bn {
		goto ad
	}
	bo = am
ae:
	if bm < bn {
		goto af
	}
	b6 = am + 8
ag:
	bp = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	bq = p - -64
	br = int32(*(*int16)(unsafe.Add(a, uint32(bq))))
	cZ = base.B2i32(bp < br)
	if bp < br {
		goto ah
	}
	bs = bo
ai:
	if bp < br {
		goto aj
	}
	b7 = bo + 8
ak:
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(b7))))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(p+80))))
	c0 = base.B2i32(b8 < b9)
	if b8 < b9 {
		goto al
	}
	an = bs
am:
	ca = bl + 4
	if b2&-4 != ca {
		p = bq
		bk = an
		bl = ca
		goto aa
	}
	if b4 == 0 {
		ch = an
		ci = bs
		cj = c0
		goto V
	}
	cb = an
	cc = bl + 5
	goto R
ab:
	am = p + 24
	goto ac
ad:
	bo = p + 40
	goto ae
af:
	b6 = b5
	goto ag
ah:
	bs = p + 56
	goto ai
aj:
	b7 = bq
	goto ak
al:
	an = p + 72
	goto am
T:
	bt = ao
	goto U
W:
	ck = c + 112 + ad<<4
	goto X
}
func Fn15503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aV, c, aW, t, aX, aY, V, aZ, W, a0, B, a1, X, a2, Y int32
	var Z, a3, a4, aa, a5, ab, a6, ac, a7, g, J, ad, a8, a9, ba, ae int32
	var bb, bc, af, C, bd, be, bf, ag, i, ah, bg, bh, bi, bj, K, bk int32
	var D, bl, bm, bn, bo, bp, bq, br, bs, o, p, q, bt, ai, bu, bv int32
	var e, bw, bx, aj, by, ak, bz, r, j, L, bA, E, s, u, bB, N int32
	var bC, O, bD, al, am, bE, an, ao, bF, bG, bH, P, bI, ap, bJ, bK int32
	var bL, bM, bN, aq, F, bO, ar, bP, as, Q, bQ, G, bR, bS, bT, R int32
	var bU, at, bV, au, bW, bX, bY, av, v, S, bZ, b0, b1, H, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aw, ax, ce, ay, cf, az int32
	var cg, aA, ch, k, aB, w, ci, aC, cj, aD, aE, ck, cl, aF, cm, aG int32
	var x, I, cn, co, cp, aH, cq, cr, T, cs, aI, ct, aJ, l, cu, cv int32
	var aK, cw, aL, cx, aM, aN, cy, n, cz, h, cA, cB, aO, cC, aP, cD int32
	var cE, aQ, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aR, cR int32
	var cS, cT, U, cU, cV, cW, aS, cX, y, z, A, cY, aT, cZ, c0, c1 int32
	var c2, c3, c4, aU, c5, c6, c7, c8, c9, d int32
	f = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	aW = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch aW {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8437126)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 154, aU, aU)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
r:
	c6 = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	Fn15078(m, c6, n, U)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16335(m, l)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16337(m, h)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = 1
	goto b
q:
	m.StepsLeft = a - 1
	c1 = Fn15528(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = c1
	goto b
p:
	aB = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aB
	if l0 != 0 {
		goto s
	}
	w = aB
t:
	ci = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aC = Fn17277(m, ci)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aC == 1059 {
		goto u
	}
	aD = 0
v:
	if aC == 23 {
		goto w
	}
	aE = aD
x:
	switch aE - 1 {
	case 0, 1:
		goto y
	default:
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701330)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aF = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 107, aF, aF)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = f
	goto b
o:
	bv = m.G0
	e = bv - 16
	m.G0 = e
	bw = *(*int32)(unsafe.Add(b, uint32(l1)))
	if bw != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	L = Fn15498(m, l0)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(r)+28))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	u = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if u == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(b, uint32(u)))
	N = bB
B:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	if N != 0 {
		goto C
	}
	if s == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if s == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(b, uint32(s)+16))
	an = bE
E:
	if an&67108864 == 0 {
		goto j
	}
	ao = 0
	bF = *(*int32)(unsafe.Add(b, uint32(s)+48))
	m.StepsLeft = a - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ao, 41, ao, e+12)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if P == 0 {
		goto j
	}
	if P == 0 {
		goto F
	}
	bI = *(*int32)(unsafe.Add(b, uint32(P)+16))
	ap = bI & 983047
G:
	if ap != 65538 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	bK = Fn16396(m, bJ)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	F = bK
h:
	if E == 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(b, uint32(E)))
	ar = bO
I:
	if E == 0 {
		goto J
	}
	bP = *(*int32)(unsafe.Add(b, uint32(E)+4))
	as = bP
K:
	m.StepsLeft = a - 1
	Q = Fn16360(m, ar, F, as)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	G = 0
	m.StepsLeft = a - 1
	bR = Fn16351(m, u, Q, G, G, G)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16335(m, Q)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bR == 0 {
		k = G
		goto d
	}
L:
	R = *(*int32)(unsafe.Add(b, uint32(r)+4))
	bU = *(*int32)(unsafe.Add(b, uint32(R)))
	if bU == -1 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, az, 8437248)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 196, aA, aA)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = az
d:
	m.G0 = e + 16
	d = k
	goto b
n:
	if l0 != 0 {
		goto N
	}
	t = 0
O:
	aX = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aX != 0 {
		goto P
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	X = Fn17277(m, a1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if X == 1059 {
		goto Q
	}
	Y = 0
R:
	if X == 23 {
		goto S
	}
	Z = Y
T:
	switch Z - 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701330)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 107, aa, aa)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = f
f:
	J = *(*int32)(unsafe.Add(b, uint32(B)+24))
	if J != 0 {
		goto W
	}
	if t == 0 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(b, uint32(t)))
	ae = ba
Y:
	bb = *(*int32)(unsafe.Add(b, uint32(B)+20))
	if t == 0 {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(b, uint32(t)+4))
	af = bc
aa:
	m.StepsLeft = a - 1
	C = Fn16712(m, ae, bb, af)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if C == 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	be = Fn16199(m, C)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 < be {
		i = C
		goto k
	}
	ag = 0
	o = C
	p = ag
	q = ag
e:
	m.StepsLeft = a - 1
	Fn16711(m, o)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(B)+24)) = ai
	m.StepsLeft = a - 1
	Fn17007(m, q, 9104265, ai)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = p
	goto b
N:
	t = l0 + 8
	goto O
P:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, V, 8437185)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 124, W, W)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		d = V
		goto b
	}
a:
	m.StepsLeft = a
	return 0
V:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ac == 0 {
		g = f
		goto f
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(ac)+12))
	g = a7
	goto f
U:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ab == 0 {
		g = f
		goto f
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	g = a6
	goto f
Q:
	Y = 2
	goto R
S:
	Z = 1
	goto T
k:
	ah = 0
	bg = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	bi = Fn16204(m, i, ah, c+4, bg, bh)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto ac
	}
	K = 0
	bk = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	D = Fn17003(m, bk, 9104265, K)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if D == 0 {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	bo = Fn16204(m, i, D, c+4, bm, bn)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		o = i
		p = K
		q = D
		goto e
	}
	bq = *(*int32)(unsafe.Add(b, uint32(B)+12))
	br = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15078(m, bq, D, br)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = i
	p = 1
	q = 0
	goto e
W:
	ad = 0
	m.StepsLeft = a - 1
	a8 = Fn15497(m, l1, ad)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		i = J
		goto k
	}
	o = J
	p = 0
	q = ad
	goto e
X:
	ae = 0
	goto Y
Z:
	af = 0
	goto aa
ab:
	d = 0
	goto b
ac:
	o = i
	p = 0
	q = ah
	goto e
ad:
	o = i
	p = K
	q = 0
	goto e
z:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, aj, 8437248)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 181, ak, ak)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = aj
	goto d
A:
	N = 0
	goto B
c:
	k = 0
	goto d
C:
	if u == 0 {
		goto ae
	}
	bC = *(*int32)(unsafe.Add(b, uint32(u)))
	O = bC
af:
	if O == 0 {
		goto ag
	}
	bD = *(*int32)(unsafe.Add(b, uint32(O)+16))
	al = bD & 983047
ah:
	if al == 65538 {
		goto L
	}
	goto c
ae:
	O = 0
	goto af
ag:
	al = 0
	goto ah
j:
	m.StepsLeft = a - 1
	bM = Fn16388(m, s)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 44 {
		F = 8571555
		goto h
	}
	if am < 17 {
		F = 8571647
		goto h
	}
	if uint32(am) < 25 {
		goto ai
	}
	aq = 8571697
aj:
	F = aq
	goto h
D:
	an = 0
	goto E
F:
	ap = 0
	goto G
ai:
	aq = 8571755
	goto aj
H:
	ar = 0
	goto I
J:
	as = 0
	goto K
M:
	*(*int32)(unsafe.Add(b, uint32(R))) = 2
	m.StepsLeft = a - 1
	at = Fn15124(m, 58526484)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = at
	if at == 0 {
		goto c
	}
	au = 0
	m.StepsLeft = a - 1
	bW = Fn15497(m, l1, au)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		k = au
		goto d
	}
	if j == 0 {
		goto ak
	}
	bY = *(*int32)(unsafe.Add(b, uint32(j)))
	av = bY
al:
	if av <= 0 {
		k = 1
		goto d
	}
	v = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 0
	if base.B2i32(j == S)|base.B2i32(v < S) != 0 {
		H = S
		goto l
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(j)))
	if bZ <= v {
		H = 0
		goto l
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(j)+4))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0+v<<2)))
	H = b1
l:
	b2 = *(*int32)(unsafe.Add(b, uint32(r)+20))
	b3 = *(*int32)(unsafe.Add(b, uint32(H)+8))
	m.StepsLeft = a - 1
	b4 = Fn16449(m, b2, b3)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(L)+16))
	b7 = *(*int32)(unsafe.Add(b, uint32(L)+20))
	m.StepsLeft = a - 1
	b8 = Fn15493(m, e+8, e+4, b6, b7, r, 1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(b, uint32(H)+4))
	cb = *(*int32)(unsafe.Add(b, uint32(e)+8))
	cc = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn15078(m, ca, cb, cc)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aw = 1
	ax = v + aw
	if j == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(b, uint32(j)))
	ay = ce
ao:
	if ax < ay {
		v = ax
		goto am
	}
	k = aw
	goto d
ak:
	av = -1
	goto al
an:
	ay = -1
	goto ao
s:
	w = l0 + 8
	goto t
y:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aG == 0 {
		d = f
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if x == 0 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if cn == 0 {
		goto ap
	}
	cr = *(*int32)(unsafe.Add(b, uint32(I)+20))
	switch cr - 16 {
	case 0:
		T = 8880825
		goto i
	default:
	case 8:
		goto aq
	case 16:
		goto ar
	}
as:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, aK, 8437216)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 118, aL, aL)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = 0
	y = aM
	z = aM
	A = aK
g:
	m.StepsLeft = a - 1
	Fn16335(m, z)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = a - 1
	Fn17007(m, A, 9104265, aT)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16337(m, y)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = aT
	goto b
u:
	aD = 2
	goto v
w:
	aE = 1
	goto x
ap:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8437216)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 130, aH, aH)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = f
	goto b
at:
	aN = 0
	cy = *(*int32)(unsafe.Add(b, uint32(x)+20))
	m.StepsLeft = a - 1
	n = Fn17003(m, cy+8, 9104265, aN)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if n == 0 {
		goto au
	}
	m.StepsLeft = a - 1
	h = Fn16336(m)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if h == 0 {
		goto av
	}
	m.StepsLeft = a - 1
	Fn16407(m, h)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aQ = 0
	cF = *(*int32)(unsafe.Add(b, uint32(I)+16))
	m.StepsLeft = a - 1
	cG = Fn16351(m, h, l, aQ, cF, aQ)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(b, uint32(x)+16))
	cJ = *(*int32)(unsafe.Add(b, uint32(x)+20))
	m.StepsLeft = a - 1
	cK = Fn16345(m, h, n, c+12, cI, cJ)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	cN = Fn16349(m, h, n+cM, c+8)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto aw
	}
m:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8437216)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 159, aR, aR)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	y = h
	z = l
	A = n
	goto g
i:
	if w == 0 {
		goto ax
	}
	cs = *(*int32)(unsafe.Add(b, uint32(w)))
	aI = cs
ay:
	if w == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(b, uint32(w)+4))
	aJ = ct
aA:
	m.StepsLeft = a - 1
	l = Fn16360(m, aI, T, aJ)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if l != 0 {
		goto at
	}
	goto as
ar:
	T = 8880838
	goto i
aq:
	T = 8880861
	goto i
ax:
	aI = 0
	goto ay
az:
	aJ = 0
	goto aA
au:
	y = aN
	z = l
	A = 0
	goto g
av:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, aO, 8437216)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 524294, aP, aP)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	y = aO
	z = l
	A = n
	goto g
aw:
	cS = *(*int32)(unsafe.Add(b, uint32(c)+12))
	cT = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = cS + cT
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	cU = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if U == cU+8 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8437216)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 159, aS, aS)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	y = h
	z = l
	A = n
	goto g
}
func Fn15593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, s, bc, bd, be, bf, k, C, D, ap, L, bg, N, aq, O, P int32
	var bh, ar, bi, as, t, Q, bj, bk, at, bl, au, R, bm, bn, bo, l int32
	var bp, n, c, bq, br, bs, av, bt, aw, o, d, bu, bv, bw, bx, by int32
	var bz, S, bA, T, bB, bC, bD, ax, bE, ay, p, bF, az, aA, U, V int32
	var bG, bH, bI, aB, q, bJ, bK, aC, bL, aD, bM, bN, bO, W, g, bP int32
	var bQ, bR, bS, aE, bT, bU, bV, bW, bX, bY, bZ, aF, aG, u, X, b0 int32
	var b1, b2, E, b3, b4, Y, e, b5, b6, b7, b8, aH, b9, Z, ca, cb int32
	var cc, h, cd, aI, v, aa, ce, cf, cg, F, aJ, aK, aL, ab, G, ac int32
	var ad, aM, aN, ae, aO, aP, aQ, aR, aS, aT, ch, aU, aV, ci, aW, aX int32
	var cj, af, w, ck, aY, cl, cm, cn, aZ, co, ag, cp, cq, cr, cs, ct int32
	var cu, cv, r, f, cw, a0, cx, a1, cy, ah, a2, a3, cz, cA, H, cB int32
	var cC, cD, ai, cE, cF, cG, cH, x, cI, cJ, cK, cL, cM, a4, cN, I int32
	var a5, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, a6, c6, a7, i, c7, c8, y, z, J, A, B, aj, ak int32
	var al, am, an, c9, a8, ao, a9, ba, da, bb, K, db, dc, dd, de int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bn, bu, by, bJ, bN, bQ, bV, bX, b3, cX, c4, db, dd
	j = 0
	m.StepsLeft = a - 1
	s = Fn16798(m, l0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l1 != 0 {
		n = l1
		goto i
	}
	bf = m.G0
	k = bf - 16
	m.G0 = k
	C = 8904041
	D = 0
	m.StepsLeft = a - 1
	Fn26104(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ap = Fn26275(m, C, 61)
	b = m.M
	a = m.StepsLeft
	if C == ap {
		goto t
	}
	L = ap - C
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[264]))))
	if bg != 0 {
		t = D
		goto d
	}
	N = *(*int32)(unsafe.Add(b, _consts[265]))
	if N == 0 {
		t = D
		goto d
	}
	aq = *(*int32)(unsafe.Add(b, uint32(N)))
	if aq == 0 {
		t = D
		goto d
	}
	O = aq
	P = N + 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bh = Fn26285(m, C, O, L)
	b = m.M
	a = m.StepsLeft
	if bh == 0 {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(b, uint32(P)))
	if as != 0 {
		O = as
		P = P + 4
		goto u
	}
	t = D
d:
	Q = t
x:
	if Q != 0 {
		goto y
	}
	at = 0
	m.StepsLeft = a - 1
	bl = Fn26283(m, 8628113)
	b = m.M
	a = m.StepsLeft
	au = bl + 13
	m.StepsLeft = a - 1
	R = Fn17003(m, au, 9104265, at)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if R == 0 {
		l = at
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = 8628113
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 8671496
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = 8999730
	m.StepsLeft = a - 1
	bn = Fn15253(m, R, au, 8521354, k)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	l = R
j:
	m.G0 = k + 16
	if l == 0 {
		goto z
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if bp != 0 {
		n = l
		goto i
	}
	aj = l3
	ak = 1
	al = l
	am = j
	an = s
k:
	m.StepsLeft = a - 1
	Fn17007(m, al, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a8 = aj
	ao = ak
	a9 = am
	ba = an
A:
	m.StepsLeft = a - 1
	Fn15579(m, a9)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if ba != 0 {
		goto B
	}
	bb = 1
C:
	if a8&2 != 0 {
		goto D
	}
	K = ao
E:
	if 0 < K {
		goto F
	}
	m.StepsLeft = a - 1
	dd = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de == 0 {
		m.StepsLeft = a
		return K
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	c = Fn15578(m, l0)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if c == 0 {
		y = l3
		z = j
		J = n
		A = c
		B = s
		goto e
	}
	m.StepsLeft = a - 1
	br = Fn15580(m, c, n)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		goto G
	}
	o = m.G0
	d = o + -64
	m.G0 = d
	if c == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = 0
	m.StepsLeft = a - 1
	bu = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bw = Fn15576(m, c, 0, 8518411, o+-4)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	by = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if 0 < bw {
		goto I
	}
	m.StepsLeft = a - 1
	bH = Fn16798(m, S)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aB = base.B2i32(bH == 0)
J:
	if aB != 0 {
		goto K
	}
	q = l3 & -24
L:
	m.StepsLeft = a - 1
	bJ = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if l2 != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	aD = Fn15575(m, c, 0, 8671436)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aD != 0 {
		W = aD
		goto l
	}
O:
	m.StepsLeft = a - 1
	bN = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = d - -64
	m.StepsLeft = a - 1
	c7 = Fn16798(m, l0)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	y = l3
	z = i
	J = n
	A = c
	B = c7
e:
	if l1 != 0 {
		a8 = y
		ao = z
		a9 = A
		ba = B
		goto A
	}
	aj = y
	ak = z
	al = J
	am = A
	an = B
	goto k
t:
	Q = 0
	goto x
P:
	t = ar + 1
	goto d
v:
	ar = O + L
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bi == 61 {
		goto P
	}
	goto w
y:
	m.StepsLeft = a - 1
	bj = Fn17017(m, Q)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = bj
	goto j
z:
	aj = l3
	ak = j
	al = 0
	am = j
	an = s
	goto k
G:
	if l3&16 == 0 {
		y = l3
		z = j
		J = n
		A = c
		B = s
		goto e
	}
	m.StepsLeft = a - 1
	av = Fn16173(m)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if av < 0 {
		goto Q
	}
	aw = 8388607
R:
	y = l3
	z = base.B2i32(aw&av == 114)
	J = n
	A = c
	B = s
	goto e
Q:
	aw = 2147483647
	goto R
H:
	i = 1
	goto b
I:
	bA = *(*int32)(unsafe.Add(b, uint32(d)+60))
	T = 0
	if S != 0 {
		V = S
		goto m
	}
	m.StepsLeft = a - 1
	bB = Fn17183(m, 75670456, 9680)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		p = T
		goto n
	}
	bD = *(*int32)(unsafe.Add(b, _consts[266]))
	if bD == 0 {
		p = T
		goto n
	}
	ax = *(*int32)(unsafe.Add(b, _consts[267]))
	if uint32(ax) <= 255 {
		goto S
	}
	ay = 0
T:
	p = ay
n:
	bF = int32(*(*uint8)(unsafe.Add(b, _consts[268])))
	az = bF & 1
	if az != 0 {
		goto U
	}
	aA = p
V:
	if p != 0 {
		goto W
	}
	U = aA
X:
	if p != 0 {
		V = U
		goto m
	}
	if az == 0 {
		goto Y
	}
	V = U
m:
	*(*int32)(unsafe.Add(b, uint32(V)+160)) = base.B2i32(T < bA)
Y:
	bG = *(*int32)(unsafe.Add(b, uint32(d)+60))
	aB = base.B2i32(bG <= 0)
	goto J
S:
	bE = *(*int32)(unsafe.Add(b, uint32(ax<<3)+uint32(_consts[269])))
	ay = bE
	goto T
U:
	aA = 75670288
	goto V
W:
	U = p
	goto X
K:
	q = l3
	goto L
l:
	m.StepsLeft = a - 1
	g = Fn15574(m, c, W)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if g == 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	bX = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if g == 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(g)))
	aF = bZ
ab:
	if aF <= 0 {
		i = 1
		goto b
	}
	aG = q & 4
	u = j
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 0
	if base.B2i32(g == X)|base.B2i32(u < X) != 0 {
		E = X
		goto o
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(g)))
	if b0 <= u {
		E = 0
		goto o
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(b, uint32(b1+u<<2)))
	E = b2
o:
	m.StepsLeft = a - 1
	b3 = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(E)+8))
	e = *(*int32)(unsafe.Add(b, uint32(E)+4))
	m.StepsLeft = a - 1
	b5 = Fn17183(m, 75670216, 9107)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, _consts[270])))
	if b7&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	b8 = Fn26283(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aH = Fn26271(m, e, 46, b8+1)
	b = m.M
	a = m.StepsLeft
	if aH != 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	b9 = Fn26283(m, e)
	b = m.M
	a = m.StepsLeft
	Z = b9
ae:
	m.StepsLeft = a - 1
	ca = Fn17183(m, 75670224, 9108)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(b, _consts[271]))
	if cc == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, _consts[272]))
	if h == 0 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(b, uint32(h)))
	aI = cd
ag:
	if aI <= 0 {
		goto p
	}
	v = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 0
	if base.B2i32(h == aa)|base.B2i32(v < aa) != 0 {
		F = aa
		goto q
	}
	ce = *(*int32)(unsafe.Add(b, uint32(h)))
	if ce <= v {
		F = 0
		goto q
	}
	cf = *(*int32)(unsafe.Add(b, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(b, uint32(cf+v<<2)))
	F = cg
q:
	aJ = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if Z == 0 {
		goto ai
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if aK == 0 {
		goto aj
	}
	aL = 1
	ab = aJ + aL
	G = e
	ac = Z - aL
	ad = aK
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = 0
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if base.B2i32(ac == aM)|(base.B2i32(ad != aN)|base.B2i32(aN == aM)) != 0 {
		aQ = G
		aR = ad
		goto al
	}
	ae = 1
	aO = G + ae
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if aP != 0 {
		ab = ab + ae
		G = aO
		ac = ac - ae
		ad = aP
		goto ak
	}
	aQ = aO
	aR = 0
al:
	aS = aQ
	aT = aR
am:
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	aU = aT - ch
an:
	if aU != 0 {
		goto ao
	}
	r = F
ap:
	m.StepsLeft = a - 1
	f = Fn17003(m, 20, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if f != 0 {
		goto aq
	}
ar:
	if aG != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8580280)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = Y
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = e
	m.StepsLeft = a - 1
	Fn16181(m, 14, 109, 8813369, o+-48)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
c:
	if q&1 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	cX = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	i = -1
	goto b
M:
	m.StepsLeft = a - 1
	aC = Fn15575(m, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aC != 0 {
		W = aC
		goto l
	}
	if q&32 == 0 {
		goto O
	}
	goto N
Z:
	if q&4 == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bV = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	i = 0
	goto b
as:
	m.StepsLeft = a - 1
	bQ = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, aE, 8804804)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = W
	m.StepsLeft = a - 1
	Fn16181(m, 14, 124, 8522029, d)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	i = aE
	goto b
aa:
	aF = -1
	goto ab
at:
	i = 1
	goto b
r:
	m.StepsLeft = a - 1
	c4 = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a6 = u + 1
	if g == 0 {
		goto au
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(g)))
	a7 = c6
av:
	if a6 < a7 {
		u = a6
		goto ac
	}
	goto at
aw:
	cZ = *(*int32)(unsafe.Add(b, uint32(r)+16))
	*(*int32)(unsafe.Add(b, uint32(r)+16)) = cZ + 1
	c0 = *(*int32)(unsafe.Add(b, uint32(o+-4)))
	*(*int32)(unsafe.Add(b, _consts[273])) = c0
	c1 = *(*int32)(unsafe.Add(b, _consts[274]))
	m.StepsLeft = a - 1
	Fn17176(m, c1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15244(m, ai)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto r
ad:
	Z = aH - e
	goto ae
f:
	if q&8 == 0 {
		goto ax
	}
ay:
	if aG != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8580280)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = e
	m.StepsLeft = a - 1
	Fn16181(m, 14, 113, 8522171, o+-32)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto c
p:
	goto f
af:
	aI = -1
	goto ag
ai:
	aU = 0
	goto an
aj:
	aS = e
	aT = 0
	goto am
ao:
	aV = v + 1
	if h == 0 {
		goto az
	}
	ci = *(*int32)(unsafe.Add(b, uint32(h)))
	aW = ci
aA:
	if aV < aW {
		v = aV
		goto ah
	}
	goto p
az:
	aW = -1
	goto aA
ax:
	m.StepsLeft = a - 1
	aX = Fn15549(m, c, Y, 8650024)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aX != 0 {
		goto aB
	}
	af = e
aC:
	m.StepsLeft = a - 1
	w = Fn15762(m, 0, af)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if w == 0 {
		ag = 110
		goto s
	}
	m.StepsLeft = a - 1
	aY = Fn15763(m, w, 8454780)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aY == 0 {
		ag = 112
		goto s
	}
	m.StepsLeft = a - 1
	cm = Fn15763(m, w, 8650585)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn15592(m, w, e, aY, cm)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aZ != 0 {
		r = aZ
		goto ap
	}
	ag = 0
s:
	m.StepsLeft = a - 1
	Fn15761(m, w)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8573569)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = af
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = e
	m.StepsLeft = a - 1
	Fn16181(m, 14, ag, 8522003, o+-16)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ay
aB:
	af = aX
	goto aC
aq:
	*(*int32)(unsafe.Add(b, uint32(f))) = r
	m.StepsLeft = a - 1
	a0 = Fn17017(m, e)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = a0
	m.StepsLeft = a - 1
	a1 = Fn17017(m, Y)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = a1
	if base.B2i32(a0 == ah)|base.B2i32(a1 == ah) != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if a2 == 0 {
		goto aD
	}
	a3 = 1
	m.StepsLeft = a - 1
	cz = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, c)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz <= 0 {
		I = a3
		goto h
	}
	H = a3
aE:
	m.StepsLeft = a - 1
	cB = Fn17183(m, 75670224, 9108)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		I = H
		goto h
	}
	cD = *(*int32)(unsafe.Add(b, _consts[271]))
	if cD == 0 {
		I = H
		goto h
	}
	ai = *(*int32)(unsafe.Add(b, _consts[273]))
	if ai == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	cG = Fn17698(m, ai)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	x = cG
aG:
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = x
	if x == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	cI = Fn17710(m, x, f)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto aw
	}
	m.StepsLeft = a - 1
	Fn15244(m, x)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
aH:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454592)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = a - 1
	Fn16181(m, 14, 524303, a4, a4)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	I = H
h:
	if I == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if a5 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	m.T0[a5].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
g:
	cP = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn17007(m, cP, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn17007(m, cR, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, f, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ar
aD:
	H = 0
	goto aE
aF:
	m.StepsLeft = a - 1
	cE = Fn17702(m, 0)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	x = cE
	goto aG
au:
	a7 = -1
	goto av
B:
	bb = ao
	goto C
D:
	K = bb
	goto E
F:
	m.StepsLeft = a - 1
	db = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = a
	return K
}
func Fn16299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c4, b, d, w, x, W, X, g, S, p, Y, Z, aa, ab, T, y int32
	var h, ac, ad, z, ae, af, ag, ah, ai, A, aj, ak, B, al, am, an int32
	var ao, C, ap, aq, ar, as, s, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, k, e, aL, c5, aM, aN, aO int32
	var c6, aP, aQ, aR, c7, aS, aT, aU, c8, aV, aW, aX, c9, aY, aZ, a0 int32
	var a1, da, a2, a3, a4, a5, db, a6, a7, a8, a9, dc, ba, bb, bc, l int32
	var dd, t, de, r, bd, df, be, bf, dg, bg, bh, dh, bi, bj, bk, bl int32
	var di, bm, bn, dj, bo, bp, dk, bq, br, bs, dl, bt, dm, bu, bv, dn int32
	var do, bw, dp, bx, dq, by, dr, bz, ds, dt, du, dv, dw, D, E, bA int32
	var bB, bC, i, U, q, bD, bE, bF, bG, F, V, j, bH, bI, G, bJ int32
	var bK, bL, bM, bN, H, bO, bP, I, bQ, bR, bS, bT, J, bU, bV, bW int32
	var bX, u, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, n, f, cg, dx, ch, ci, cj, dy, ck, cl, cm, dz int32
	var cn, co, cp, dA, cq, cr, cs, dB, ct, cu, cv, cw, dC, cx, cy, cz int32
	var cA, dD, cB, cC, cD, cE, dE, v, cF, K, dF, cG, dG, cH, cI, dH int32
	var dI, cJ, dJ, cK, dK, cL, dL, cM, dM, dN, dO, dP, dQ, L, N, o int32
	var dR, O, dS, P, cN, dT, cO, cP, dU, cQ, cR, dV, cS, cT, cU, cV int32
	var dW, cW, cX, dX, cY, cZ, dY, c0, c1, c2, c3, Q, R int32
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	if l2 <= 64 {
		goto F
	}
G:
	m.G0 = b + 32
	m.StepsLeft = c
	return
F:
	d = int32(uint32(l2+7) >> 3)
	w = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	if l8 != 0 {
		goto H
	}
	if uint32(l3) < uint32(d) {
		Q = x
		R = w
		goto a
	}
	bB = 8
	bC = base.I32_div_s(l2, bB)
	i = l2 - bC<<3
	if i != 0 {
		goto I
	}
	U = bB
J:
	q = 8 - i
	bD = d - 1
	bE = l0
	bF = l1
	bG = l3
	F = w
	V = x
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	j = b + 24
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = 4
	bJ = 252645135
	bK = (bH ^ int32(uint32(bI)>>(uint(G)%32))) & bJ
	bL = bK<<(uint(G)%32) ^ bI
	bM = 65535
	bN = bH ^ bK
	H = 16
	bO = bL&bM ^ int32(uint32(bN)>>(uint(H)%32))
	bP = bO ^ bL
	I = 2
	bQ = bO<<(uint(H)%32) ^ bN
	bR = 858993459
	bS = (int32(uint32(bP)>>(uint(I)%32)) ^ bQ) & bR
	bT = bS ^ bQ
	J = 8
	bU = bS<<(uint(I)%32) ^ bP
	bV = 16711935
	bW = (int32(uint32(bT)>>(uint(J)%32)) ^ bU) & bV
	bX = bW ^ bU
	u = 1
	bY = bW<<(uint(J)%32) ^ bT
	bZ = 1431655765
	b0 = (int32(uint32(bX)>>(uint(u)%32)) ^ bY) & bZ
	*(*int32)(unsafe.Add(a, uint32(j))) = b0 ^ bY
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b0<<(uint(u)%32) ^ bX
	m.StepsLeft = c - 1
	Fn16293(m, j, l4, u)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn16293(m, j, l5, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn16293(m, j, l6, u)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = (b1 ^ int32(uint32(b2)>>(uint(u)%32))) & bZ
	b4 = b3 ^ b1
	b5 = b3<<(uint(u)%32) ^ b2
	b6 = (int32(uint32(b4)>>(uint(J)%32)) ^ b5) & bV
	b7 = b6 ^ b5
	b8 = b6<<(uint(J)%32) ^ b4
	b9 = (int32(uint32(b7)>>(uint(I)%32)) ^ b8) & bR
	ca = b9<<(uint(I)%32) ^ b7
	cb = b8 ^ b9
	cc = ca&bM ^ int32(uint32(cb)>>(uint(H)%32))
	cd = cc ^ ca
	ce = cc<<(uint(H)%32) ^ cb
	cf = (int32(uint32(cd)>>(uint(G)%32)) ^ ce) & bJ
	*(*int32)(unsafe.Add(a, uint32(j))) = cf ^ ce
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cf<<(uint(G)%32) ^ cd
	n = bE + d
	f = 0
	switch bD {
	case 0:
		cB = f
		cC = n
		cD = f
		goto b
	case 1:
		cx = f
		cy = n
		cz = f
		goto c
	case 2:
		ct = f
		cu = n
		cv = f
		goto d
	case 3:
		cq = f
		cr = n
		goto e
	case 4:
		cn = f
		co = n
		goto f
	case 5:
		ck = f
		cl = n
		goto g
	case 6:
		ch = f
		ci = n
		goto h
	case 7:
		goto L
	default:
		v = f
		cF = n
		K = f
	}
M:
	if l2 == 32 {
		goto N
	}
	if base.B2i32(l2 != 64) == 0 {
		L = v
		N = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if U != 0 {
		goto O
	}
P:
	if i != 0 {
		goto Q
	}
R:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = dP
	N = dQ
i:
	o = bF + d
	dR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = dR ^ K
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = dS ^ v
	switch bD {
	case 0:
		c0 = o
		goto j
	case 1:
		cY = o
		goto k
	case 2:
		cW = o
		goto l
	case 3:
		cU = o
		goto m
	case 4:
		cS = o
		goto n
	case 5:
		cQ = o
		goto o
	case 6:
		cO = o
		goto p
	case 7:
		goto S
	default:
		c2 = o
	}
T:
	c3 = bG - d
	if uint32(d) <= uint32(c3) {
		bE = cF + d
		bF = c2 + d
		bG = c3
		F = N
		V = L
		goto K
	}
	Q = L
	R = N
a:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l7))) = Q
	goto G
H:
	if uint32(l3) < uint32(d) {
		Q = x
		R = w
		goto a
	}
	W = 8
	X = base.I32_div_s(l2, W)
	g = l2 - X<<3
	if g != 0 {
		goto U
	}
	S = W
V:
	p = 8 - g
	Y = d - 1
	Z = l0
	aa = l1
	ab = l3
	T = x
	y = w
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	h = b + 24
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = 4
	ae = 252645135
	af = (ac ^ int32(uint32(ad)>>(uint(z)%32))) & ae
	ag = af<<(uint(z)%32) ^ ad
	ah = 65535
	ai = ac ^ af
	A = 16
	aj = ag&ah ^ int32(uint32(ai)>>(uint(A)%32))
	ak = aj ^ ag
	B = 2
	al = aj<<(uint(A)%32) ^ ai
	am = 858993459
	an = (int32(uint32(ak)>>(uint(B)%32)) ^ al) & am
	ao = an ^ al
	C = 8
	ap = an<<(uint(B)%32) ^ ak
	aq = 16711935
	ar = (int32(uint32(ao)>>(uint(C)%32)) ^ ap) & aq
	as = ar ^ ap
	s = 1
	at = ar<<(uint(C)%32) ^ ao
	au = 1431655765
	av = (int32(uint32(as)>>(uint(s)%32)) ^ at) & au
	*(*int32)(unsafe.Add(a, uint32(h))) = av ^ at
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = av<<(uint(s)%32) ^ as
	m.StepsLeft = c - 1
	Fn16293(m, h, l4, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn16293(m, h, l5, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn16293(m, h, l6, s)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = (aw ^ int32(uint32(ax)>>(uint(s)%32))) & au
	az = ay ^ aw
	aA = ay<<(uint(s)%32) ^ ax
	aB = (int32(uint32(az)>>(uint(C)%32)) ^ aA) & aq
	aC = aB ^ aA
	aD = aB<<(uint(C)%32) ^ az
	aE = (int32(uint32(aC)>>(uint(B)%32)) ^ aD) & am
	aF = aE<<(uint(B)%32) ^ aC
	aG = aD ^ aE
	aH = aF&ah ^ int32(uint32(aG)>>(uint(A)%32))
	aI = aH ^ aF
	aJ = aH<<(uint(A)%32) ^ aG
	aK = (int32(uint32(aI)>>(uint(z)%32)) ^ aJ) & ae
	*(*int32)(unsafe.Add(a, uint32(h))) = aK ^ aJ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK<<(uint(z)%32) ^ aI
	k = Z + d
	e = 0
	switch Y {
	case 0:
		a6 = k
		a7 = e
		a8 = e
		goto q
	case 1:
		a2 = k
		a3 = e
		a4 = e
		goto r
	case 2:
		aY = k
		aZ = e
		a0 = e
		goto s
	case 3:
		aV = k
		aW = e
		goto t
	case 4:
		aS = k
		aT = e
		goto u
	case 5:
		aP = k
		aQ = e
		goto v
	case 6:
		aM = k
		aN = e
		goto w
	case 7:
		goto X
	default:
		ba = k
		bb = e
		bc = e
	}
Y:
	l = aa + d
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = dd ^ bc
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = de ^ bb
	switch Y {
	case 0:
		bq = l
		goto x
	case 1:
		bo = l
		goto y
	case 2:
		bm = l
		goto z
	case 3:
		bk = l
		goto A
	case 4:
		bi = l
		goto B
	case 5:
		bg = l
		goto C
	case 6:
		be = l
		goto D
	case 7:
		goto Z
	default:
		bs = l
	}
aa:
	if l2 == 32 {
		goto ab
	}
	if base.B2i32(l2 != 64) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if S != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = dv
	E = dw
E:
	bA = ab - d
	if uint32(d) <= uint32(bA) {
		Z = ba + d
		aa = bs + d
		ab = bA
		T = D
		y = E
		goto W
	}
	Q = D
	R = E
	goto a
U:
	S = 9
	goto V
q:
	a9 = a6 - 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = a9
	bb = a8 | dc
	bc = a7
	goto Y
r:
	a5 = a2 - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = a5
	a7 = a4
	a8 = db<<8 | a3
	goto q
s:
	a1 = aY - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = a1
	a3 = da<<16 | aZ
	a4 = a0
	goto r
t:
	aX = aV - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = aX
	aZ = c9 << 24
	a0 = aW
	goto s
u:
	aU = aS - 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = aU
	aW = aT | c8
	goto t
v:
	aR = aP - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = aR
	aT = c7<<8 | aQ
	goto u
w:
	aO = aM - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = aO
	aQ = c6<<16 | aN
	goto v
X:
	aL = k - 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = aL
	aN = c5 << 24
	goto w
x:
	br = bq - 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(r)
	bs = br
	goto aa
y:
	bp = bo - 1
	dk = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dk)
	bq = bp
	goto x
z:
	bn = bm - 1
	dj = int32(uint32(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(dj)
	bo = bn
	goto y
A:
	bl = bk - 1
	di = int32(uint32(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(di)
	bm = bl
	goto z
B:
	bj = bi - 1
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(t)
	bk = bj
	goto A
C:
	bh = bg - 1
	dh = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(dh)
	bi = bh
	goto B
D:
	bf = be - 1
	dg = int32(uint32(t) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dg)
	bg = bf
	goto C
Z:
	bd = l - 1
	df = int32(uint32(t) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(df)
	be = bd
	goto D
ab:
	D = y
	E = r
	goto E
ac:
	D = r
	E = t
	goto E
ad:
	base.MemoryCopy(m, b, X+b, S)
	goto ae
af:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dm = int32(int64(dl<<(uint(g)%32)) | int64(int32(uint32(bt)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dm)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dn = int32(int64(bu<<(uint(g)%32)) | int64(int32(uint32(bv)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dn)
	do = int32(int64(bt<<(uint(g)%32)) | int64(int32(uint32(bu)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(do)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dp = int32(int64(bv<<(uint(g)%32)) | int64(int32(uint32(bw)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dp)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dq = int32(int64(bw<<(uint(g)%32)) | int64(int32(uint32(bx)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dq)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dr = int32(int64(bx<<(uint(g)%32)) | int64(int32(uint32(by)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dr)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ds = int32(int64(by<<(uint(g)%32)) | int64(int32(uint32(bz)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	du = int32(int64(bz<<(uint(g)%32)) | int64(int32(uint32(dt)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(du)
	goto ag
I:
	U = 9
	goto J
b:
	cE = cC - 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	v = cB | dE
	cF = cE
	K = cD
	goto M
c:
	cA = cy - 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	cB = dD<<8 | cx
	cC = cA
	cD = cz
	goto b
d:
	cw = cu - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = dC<<16 | ct
	cy = cw
	cz = cv
	goto c
e:
	cs = cr - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ct = dB << 24
	cu = cs
	cv = cq
	goto d
f:
	cp = co - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	cq = cn | dA
	cr = cp
	goto e
g:
	cm = cl - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	cn = dz<<8 | ck
	co = cm
	goto f
h:
	cj = ci - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	ck = dy<<16 | ch
	cl = cj
	goto g
L:
	cg = n - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ch = dx << 24
	ci = cg
	goto h
N:
	L = F
	N = v
	goto i
O:
	base.MemoryCopy(m, b, bC+b, U)
	goto P
Q:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dG = int32(int64(dF<<(uint(i)%32)) | int64(int32(uint32(cG)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dH = int32(int64(cH<<(uint(i)%32)) | int64(int32(uint32(cI)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dH)
	dI = int32(int64(cG<<(uint(i)%32)) | int64(int32(uint32(cH)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dJ = int32(int64(cI<<(uint(i)%32)) | int64(int32(uint32(cJ)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dK = int32(int64(cJ<<(uint(i)%32)) | int64(int32(uint32(cK)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dL = int32(int64(cK<<(uint(i)%32)) | int64(int32(uint32(cL)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dM = int32(int64(cL<<(uint(i)%32)) | int64(int32(uint32(cM)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dO = int32(int64(cM<<(uint(i)%32)) | int64(int32(uint32(dN)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dO)
	goto R
j:
	c1 = c0 - 1
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(P)
	c2 = c1
	goto T
k:
	cZ = cY - 1
	dY = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(dY)
	c0 = cZ
	goto j
l:
	cX = cW - 1
	dX = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(dX)
	cY = cX
	goto k
m:
	cV = cU - 1
	dW = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(dW)
	cW = cV
	goto l
n:
	cT = cS - 1
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(O)
	cU = cT
	goto m
o:
	cR = cQ - 1
	dV = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(dV)
	cS = cR
	goto n
p:
	cP = cO - 1
	dU = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(dU)
	cQ = cP
	goto o
S:
	cN = o - 1
	dT = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(dT)
	cO = cN
	goto p
}
func Fn17122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, c, bI, i, bJ, bK, aO, aP, bL, aQ, bM, aR, bN, o, N, bO int32
	var bP, bQ, y, p, z, aS, O, aT, aU, bR, P, j, bS, Q, bT, aV int32
	var aW, q, r, s, R, bU, bV, bW, A, B, aX, aY, aZ, bX, S, e int32
	var T, a0, U, V, W, C, a1, X, Y, Z, a2, aa, ab, ac, D, a3 int32
	var ad, ae, bY, bZ, af, a4, ag, ah, ai, E, a5, aj, ak, al, a6, am int32
	var an, ao, F, a7, ap, aq, b0, b1, f, g, a8, b2, a9, b3, ba, t int32
	var b4, b5, b6, k, b7, ar, bb, u, as, b8, b9, ca, at, bc, au, bd int32
	var be, av, aw, ax, G, bf, ay, az, bg, H, cb, cc, cd, bh, ce, cf int32
	var cg, ch, ci, aA, bi, cj, bj, ck, cl, bk, h, cm, cn, bl, co, cp int32
	var aB, cq, bm, I, cr, cs, J, ct, cu, cv, cw, cx, cy, bn, cz, cA int32
	var cB, cC, bo, aC, cD, bp, cE, cF, cG, cH, cI, cJ, cK, cL, l, cM int32
	var K, cN, cO, cP, cQ, cR, bq, cS, aD, br, aE, cT, bs, bt, bu, cU int32
	var aF, cV, bv, n, aG, cW, cX, cY, cZ, bw, d, c0, c1, c2, bx, c3 int32
	var c4, c5, c6, by, c7, c8, c9, da, bz, db, dc, dd, aH, aI, de, df int32
	var dg, dh, bA, aJ, di, aK, dj, aL, dk, bB, dl, aM, v, w, aN, dm int32
	var dn, do, dp, dq, dr, x, bC, bD, ds, bE, L int32
	var bF, bG, dt, du int64
	_, _ = cx, cI
	bH = m.G0
	c = bH - 48
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn15574(m, l1, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if i != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, aQ, 8454317)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 105, aR, aR)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	L = aQ
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return L
D:
	o = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	if base.B2i32(i == N)|base.B2i32(o < N) != 0 {
		y = N
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO <= o {
		y = 0
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+o<<2)))
	y = bQ
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	aT = 46
	m.StepsLeft = b - 1
	aU = Fn26275(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if bR == aT {
		goto F
	}
	P = O
G:
	m.StepsLeft = b - 1
	j = Fn15574(m, l1, z)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if j != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8804834)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn16181(m, 15, 105, 8758381, c)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
h:
	L = 0
	goto g
a:
	m.StepsLeft = b
	return 0
C:
	if i == 0 {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = bK
J:
	if aO <= 0 {
		L = 1
		goto g
	}
	aP = c + 20
	goto D
I:
	aO = -1
	goto J
F:
	P = aU
	goto G
b:
	if x < 0 {
		goto h
	}
	bC = 1
	bD = o + bC
	if i == 0 {
		goto K
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = ds
L:
	if bD < bE {
		o = bD
		goto E
	}
	L = bC
	goto g
c:
	aN = c + 16
	dm = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn17007(m, dm, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.StepsLeft = b - 1
	Fn17007(m, do, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	Fn17713(m, dq, 9852)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	x = w
	goto b
l:
	w = 0
	goto c
i:
	m.StepsLeft = b - 1
	aF = Fn17702(m, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aF == 0 {
		goto M
	}
	bv = 0
	n = c + 16
	m.StepsLeft = b - 1
	aG = Fn17124(m, bv, n, bv, z, l1, aF)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15244(m, aF)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if aG <= 0 {
		w = aG
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cY|cZ == 0 {
		w = aG
		goto c
	}
	bw = 0
	m.StepsLeft = b - 1
	d = Fn16795(m, p, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c8 != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8699272)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bz = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 786690, bz, bz)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	v = 0
j:
	if v != 0 {
		x = v
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	bu = Fn17017(m, bt)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	if bu == 0 {
		w = 0
		goto c
	}
	goto i
n:
	m.StepsLeft = b - 1
	aE = Fn17017(m, br)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	if aD != 0 {
		goto Q
	}
	bs = 0
R:
	if bs != 0 {
		bt = aD
		goto m
	}
	if aE != 0 {
		goto i
	}
	goto l
S:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(aP))) = bG
	aD = 0
	br = Q
	goto n
o:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8686354)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bq = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 786691, bq, bq)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	x = -1
	goto b
H:
	if P != 0 {
		goto T
	}
	Q = aS
U:
	if j == 0 {
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = bT
W:
	if aV <= 0 {
		goto S
	}
	aW = 0
	q = aW
	r = aW
	s = Q
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	if base.B2i32(j == R)|base.B2i32(q < R) != 0 {
		A = R
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if bU <= q {
		A = 0
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+q<<2)))
	A = bW
p:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aY = 46
	m.StepsLeft = b - 1
	aZ = Fn26275(m, aX, aY)
	a = m.M
	b = m.StepsLeft
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if bX == aY {
		goto Y
	}
	S = 0
Z:
	if S != 0 {
		goto aa
	}
	e = aX
ab:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[275])))
	if base.B2i32(T == 0)|base.B2i32(T != a0) != 0 {
		X = T
		Y = a0
		goto q
	}
	U = e + 1
	V = 8391807
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if C == 0 {
		X = C
		Y = W
		goto q
	}
	a1 = 1
	if C == W {
		U = U + a1
		V = V + a1
		goto ac
	}
	X = C
	Y = W
q:
	if X-Y == 0 {
		goto ad
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[276])))
	if base.B2i32(Z == 0)|base.B2i32(Z != a2) != 0 {
		ad = Z
		ae = a2
		goto r
	}
	aa = e + 1
	ab = 8804795
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D == 0 {
		ad = D
		ae = ac
		goto r
	}
	a3 = 1
	if D == ac {
		aa = aa + a3
		ab = ab + a3
		goto ae
	}
	ad = D
	ae = ac
r:
	if ad-ae == 0 {
		goto af
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	if base.B2i32(af == 0)|base.B2i32(af != a4) != 0 {
		aj = af
		ak = a4
		goto s
	}
	ag = e + 1
	ah = 8718817
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if E == 0 {
		aj = E
		ak = ai
		goto s
	}
	a5 = 1
	if E == ai {
		ag = ag + a5
		ah = ah + a5
		goto ag
	}
	aj = E
	ak = ai
s:
	if aj-ak == 0 {
		goto ah
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	if base.B2i32(al == 0)|base.B2i32(al != a6) != 0 {
		ap = al
		aq = a6
		goto t
	}
	am = e + 1
	an = 8686369
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if F == 0 {
		ap = F
		aq = ao
		goto t
	}
	a7 = 1
	if F == ao {
		am = am + a7
		an = an + a7
		goto ai
	}
	ap = F
	aq = ao
t:
	if ap-aq != 0 {
		f = r
		g = s
		goto e
	}
	m.StepsLeft = b - 1
	b0 = Fn17123(m, e, B, c+40)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto h
	}
	f = r
	g = s
e:
	a8 = q + 1
	if j == 0 {
		goto aj
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = b2
ak:
	if a8 < a9 {
		q = a8
		r = f
		s = g
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b3 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF
	if g != 0 {
		aD = f
		br = g
		goto n
	}
	if f == 0 {
		goto i
	}
	bt = f
	goto m
T:
	Q = P + 1
	goto U
V:
	aV = -1
	goto W
Y:
	S = aZ
	goto Z
aa:
	e = S + 1
	goto ab
ad:
	f = r
	g = B
	goto e
af:
	m.StepsLeft = b - 1
	bY = Fn17123(m, e, B, c+44)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		f = r
		g = s
		goto e
	}
	goto h
ah:
	f = B
	g = s
	goto e
aj:
	a9 = -1
	goto ak
al:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	t = Fn16795(m, p, 16)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if t != 0 {
		goto am
	}
an:
	goto o
ao:
	k = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if k == 0 {
		goto u
	}
	if k == 0 {
		goto ap
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = b7
aq:
	if ar <= 0 {
		goto u
	}
	bb = 0
	u = bb
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 0
	if base.B2i32(k == as)|base.B2i32(u < as) != 0 {
		at = as
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b8 <= u {
		at = 0
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+u<<2)))
	at = ca
v:
	bc = *(*int32)(unsafe.Add(a, uint32(at)+20))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(au == 0)|base.B2i32(au != bd) != 0 {
		ay = au
		az = bd
		goto w
	}
	be = 1
	av = bc + be
	aw = g + be
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if G == 0 {
		ay = G
		az = ax
		goto w
	}
	bf = 1
	if G == ax {
		av = av + bf
		aw = aw + bf
		goto as
	}
	ay = G
	az = ax
w:
	if ay-az == 0 {
		K = bb
		goto f
	}
	bg = u + 1
	if ar != bg {
		u = bg
		goto ar
	}
u:
	m.StepsLeft = b - 1
	H = Fn16795(m, p, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if H == 0 {
		goto at
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if base.B2i32(cg == 1) == 0 {
		aA = 0
		goto x
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(H)+36)))
	ci = ch & 254
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(ci)
	aA = 1
x:
	if aA == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bi = Fn17131(m, p, g, 1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if bi != 0 {
		h = bi
		goto y
	}
	m.StepsLeft = b - 1
	bj = Fn17133(m, p, g, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if bj != 0 {
		h = bj
		goto y
	}
	if ba != 0 {
		goto au
	}
av:
	if ba != 0 {
		goto aw
	}
	bk = -1
ax:
	x = bk
	goto b
am:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 == 1 {
		goto ao
	}
	goto an
f:
	x = K
	goto b
ap:
	ar = -1
	goto aq
at:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8699215)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 786691, bh, bh)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aA = 0
	goto x
y:
	if f != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	aB = Fn17702(m, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aB == 0 {
		goto aA
	}
	bm = 0
	m.StepsLeft = b - 1
	I = Fn17124(m, h, bm, bm, z, l1, aB)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15244(m, aB)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if I == 1 {
		goto aB
	}
	if 0 < I {
		K = I
		goto f
	}
	l = I
d:
	m.StepsLeft = b - 1
	Fn17129(m, h)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	K = l
	goto f
au:
	m.StepsLeft = b - 1
	Fn16166(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto av
aw:
	bk = 0
	goto ax
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	Fn17007(m, cm, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bl
	if f == bl {
		goto aC
	}
	m.StepsLeft = b - 1
	co = Fn17017(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = co
aC:
	goto az
aA:
	l = -1
	goto d
aB:
	J = 0
	m.StepsLeft = b - 1
	ct = Fn17139(m, h, 1, J)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		l = J
		goto d
	}
	m.StepsLeft = b - 1
	cv = Fn17137(m, h, c+16)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bn == h {
		goto z
	}
	m.StepsLeft = b - 1
	cz = Fn17139(m, bn, 1, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn17129(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	l = J
	goto d
aD:
	m.StepsLeft = b - 1
	cx = Fn17138(m, h, 1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	l = J
	goto d
z:
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bo == 0 {
		goto aE
	}
	bp = bo
aF:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	cF = Fn17710(m, bp, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		K = 1
		goto f
	}
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	cI = Fn17138(m, cH, 1)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn17129(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	l = 0
	goto d
aE:
	m.StepsLeft = b - 1
	aC = Fn17702(m, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aC
	if aC == 0 {
		goto aG
	}
	bp = aC
	goto aF
Q:
	bs = aE
	goto R
M:
	w = -1
	goto c
O:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if base.B2i32(dd == 1) == 0 {
		v = 0
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aH == 0 {
		goto aH
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aH != df {
		goto aI
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bA = aH + 10
	m.StepsLeft = b - 1
	aJ = Fn17006(m, dh, bA*20, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aJ == 0 {
		aM = bw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	aK = aJ
B:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = aK + dj*20
	dk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = dk
	dt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = du
	bB = 1
	dl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dl + bB
	aM = bB
A:
	v = aM
	goto j
N:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8699215)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 786691, bx, bx)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8699272)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 786691, by, by)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	v = 0
	goto j
aH:
	m.StepsLeft = b - 1
	aI = Fn17004(m, 200, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aI
	if aI == 0 {
		aM = bw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 10
	aK = aI
	goto B
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = dg
	goto B
K:
	bE = -1
	goto L
}
func Fn18163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, d, b, k, aH, L, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, N, aU, s, aV, aW, aX, aY, aZ, a0, a1, a2, O, a3, f int32
	var a4, P, Q, a5, R, w, x, a6, S, y, T, U, V, z, W, t int32
	var X, a7, Y, Z, A, aa, a8, ab, B, a9, C, ba, o, bb, bc, bd int32
	var ac, be, ad, ae, bf, bg, bh, bi, af, bj, bk, bl, ag, bm, bn, bo int32
	var D, bp, bq, br, bs, h, bt, ah, p, E, bu, bv, bw, l, bx, ai int32
	var u, by, bz, bA, aj, ak, bB, al, bC, am, i, bD, an, ao, ap, q int32
	var F, bE, bF, bG, g, r, bH, bI, aq, G, bJ, ar, bK, bL, H, v int32
	var bM, bN, bO, bP, bQ, as, j, bR, at, I, J, bS, bT, bU, n, bV int32
	var au, bW, av, bX, bY, bZ, b0, aw, b1, ax, ay, b2, az, b3, b4, b5 int32
	var aA, b6, b7, b8, aB, aC, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aD, cn, co, cp, aE, aF, cq, e int32
	var K, cr, cs int64
	aG = m.G0
	d = aG - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	switch l0 - k {
	case 0:
		goto d
	default:
		e = k
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 14:
		goto y
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
y:
	if b == 0 {
		e = k
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	Fn17007(m, co, 9104265, 0)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aD == aE {
		e = k
		goto b
	}
	m.StepsLeft = c - 1
	aF = Fn17017(m, aD)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	e = base.B2i32(aF != 0)
	goto b
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	b9 = m.T0[aC].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto c
	}
	e = 0
	goto b
x:
	s = b + 104
	m.StepsLeft = c - 1
	aV = Fn16397(m, 58547820, 8988466)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX&1048832 != 256 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aY
	cr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(s))) = cs
	O = 1
z:
	if O == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	f = Fn18057(m, b, 770, d+8)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	if f != 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh == -1 {
		goto f
	}
D:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi | 128
f:
	m.StepsLeft = c - 1
	af = Fn18057(m, b, 90, d+8)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if af != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk == -1 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl | 128
g:
	m.StepsLeft = c - 1
	ag = Fn18057(m, b, 88, d+8)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	if ag != 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == -1 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo | 128
h:
	m.StepsLeft = c - 1
	D = Fn18057(m, b, 140, d+8)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if D == 0 {
		goto E
	}
F:
	if D == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br != 0 {
		goto i
	}
G:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs | 128
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bt
I:
	if ah <= 0 {
		goto j
	}
	p = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = 0
	if base.B2i32(h == E)|base.B2i32(p < E) != 0 {
		l = E
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu <= p {
		l = 0
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+p<<2)))
	l = bw
k:
	if l == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = bx
L:
	m.StepsLeft = c - 1
	u = Fn17277(m, ai)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if u == 857 {
		goto M
	}
N:
	if l == 0 {
		goto O
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = base.B2i32(0 < bA)
P:
	ak = 0
	if base.B2i32(aj == ak)|base.B2i32(u == 90)|(base.B2i32(u == 140)|base.B2i32(u == 770)) == ak {
		goto Q
	}
	al = p + 1
	if h == 0 {
		goto R
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	am = bC
S:
	if al < am {
		p = al
		goto J
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	an = bD
U:
	if an <= 0 {
		goto l
	}
	ao = 0
	ap = ao
	q = ao
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = 0
	if base.B2i32(i == F)|base.B2i32(q < F) != 0 {
		g = F
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if bE <= q {
		g = 0
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+q<<2)))
	g = bG
m:
	m.StepsLeft = c - 1
	r = Fn18062(m, g, 771, d+12)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if r == 0 {
		goto W
	}
X:
	if r != 0 {
		goto Y
	}
	H = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	m.StepsLeft = c - 1
	v = Fn18062(m, g, 141, d+12)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if v == 0 {
		goto aa
	}
ab:
	if v != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -1
ad:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == as {
		goto ae
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	at = bR
af:
	if at <= 0 {
		goto n
	}
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	if base.B2i32(j == J)|base.B2i32(I < J) != 0 {
		n = J
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bS <= I {
		n = 0
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	n = bU
o:
	if n == 0 {
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = base.B2i32(0 < bV)
ai:
	if au == 0 {
		goto p
	}
	if n == 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	av = bW
ak:
	m.StepsLeft = c - 1
	bX = Fn17277(m, av)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 771 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ | 512
n:
	ay = q + 1
	if i == 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	az = b2
am:
	if ay < az {
		ap = H
		q = ay
		goto V
	}
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if aA == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	b6 = m.T0[aA].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto q
	}
	e = 0
	goto b
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 32895
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = K
	aU = *(*int32)(unsafe.Add(a, _consts[279]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	e = k
	goto b
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if L == 0 {
		goto an
	}
	m.StepsLeft = c - 1
	aI = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = 0
		goto b
	}
an:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17798(m, aK)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn17814(m, aM)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn15077(m, aO)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn15077(m, aQ)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn17713(m, aS, 10365)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	a1 = Fn15545(m, 58639272, 58547820, b, s, 0, aZ, a0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = a1
	goto z
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3 | 1048576
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = P | 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 <= 0 {
		goto ao
	}
	R = P | 5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	w = R
	x = 1
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < a6 {
		goto aq
	}
	y = w
	T = x
ar:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = base.B2i32(0 < U)
	if 0 < U {
		goto as
	}
	z = y
at:
	W = T + V
	if 1 < uint32(W) {
		goto au
	}
	t = z
av:
	X = 0
	if base.B2i32(V == X)&base.B2i32(uint32(W) < 2) == X {
		goto aw
	}
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 0 < a7 {
		goto ay
	}
	Z = t
az:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto aA
	}
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		ae = 1
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb == 1 {
		goto aD
	}
	ad = 1
aE:
	ae = ad
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf != 1 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3
r:
	if ae == 0 {
		goto D
	}
	goto f
ao:
	w = Q
	x = 0
	goto ap
aq:
	S = w | 8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	y = S
	T = x + 1
	goto ar
as:
	z = y | 16
	goto at
au:
	t = z | 2
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto ax
ay:
	Y = t | 32
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = Y
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z | 64
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if aa <= 0 {
		goto aF
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if aa == 1 {
		C = B
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	C = a9<<8 | B
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C & 32895
	goto aB
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = a8
	goto s
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	Fn18173(m, bc)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ac = Fn17819(m, o, ba)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	ad = base.B2i32(ac != 0)
	goto aE
E:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != -1 {
		goto G
	}
	goto F
H:
	ah = -1
	goto I
K:
	ai = 0
	goto L
M:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz | 4096
	goto N
O:
	aj = 0
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB | 512
	goto j
R:
	am = -1
	goto S
T:
	an = -1
	goto U
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4 | 128
	goto l
aG:
	m.StepsLeft = c - 1
	Fn17783(m, r)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = 0
	goto b
W:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bI != -1 {
		goto t
	}
	goto X
u:
	goto aG
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto aH
	}
	ar = aq
aI:
	m.StepsLeft = c - 1
	bK = Fn17710(m, ar, r)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto u
	}
	H = r
	goto Z
aH:
	m.StepsLeft = c - 1
	G = Fn17702(m, 0)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	if G == 0 {
		goto u
	}
	ar = G
	goto aI
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bN != -1 {
		goto t
	}
	goto ab
ac:
	m.StepsLeft = c - 1
	bO = Fn15030(m, v)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bO
	m.StepsLeft = c - 1
	Fn15077(m, v)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ad
ae:
	at = -1
	goto af
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if j == 0 {
		goto aJ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = b1
aK:
	if aw < ax {
		goto ag
	}
	goto n
ah:
	au = 0
	goto ai
aj:
	av = 0
	goto ak
aJ:
	ax = -1
	goto aK
al:
	az = -1
	goto am
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8 | 256
	e = 1
	goto b
c:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17798(m, cb)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn17814(m, cd)
	a = m.M
	c = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn15077(m, cf)
	a = m.M
	c = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn15077(m, ch)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn17713(m, cj, 10365)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	Fn17007(m, cl, 9104265, 0)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn20954(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var D, c, ad, d, E, t, aB, u, p, aC, aD, aE, aF, aG, aH, aI int32
	var ae, F, G, H, af, aJ, aK, ag, e, ah, f, I, v, aL, w, q int32
	var aM, aN, aO, aP, aQ, aR, aS, ai, J, K, L, aj, aT, aU, ak, g int32
	var al, h, N, x, aV, y, r, aW, aX, aY, aZ, a0, a1, a2, am, O int32
	var P, Q, an, a3, a4, ao, i, ap, j, R, z, a5, A, s, a6, a7 int32
	var a8, a9, ba, bb, bc, aq, S, T, U, ar, bd, be, as, bf, bg, bh int32
	var k, at, l, V, B, bi, bj, bk, bl, au, W, X, Y, av, bm, aw int32
	var n, ax, o, Z, C, bn, bo, bp, bq, ay, aa, ab, ac, az, br, aA int32
	var bs, bt, bu int32
	var bv int64
	D = 0
	base.MemoryFill(m, l1, D, int32(196))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(c)
	if c == D {
		goto a
	}
	ad = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	F = D
h:
	G = F<<2 + l0 + 188
	H = F<<1 + l1 + 12
	af = ad
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = int32(uint32(aJ+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aK)
	ag = af - 1
	if ag != 0 {
		G = G + 4
		H = H + 2
		af = ag
		goto i
	}
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+185)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(e)
	if e == 0 {
		goto b
	}
	ah = e & 3
	if 4 <= uint32(e) {
		goto j
	}
	J = 0
k:
	K = J<<2 + l0 + 244
	L = J<<1 + l1 + 40
	aj = ah
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	aU = int32(uint32(aT+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aU)
	ak = aj - 1
	if ak != 0 {
		K = K + 4
		L = L + 2
		aj = ak
		goto l
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+186)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(g)
	if g == 0 {
		goto c
	}
	al = g & 3
	if 4 <= uint32(g) {
		goto m
	}
	O = 0
n:
	P = O<<2 + l0 + 284
	Q = O<<1 + l1 + 60
	an = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	a4 = int32(uint32(a3+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a4)
	ao = an - 1
	if ao != 0 {
		P = P + 4
		Q = Q + 2
		an = ao
		goto o
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+187)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(i)
	if i == 0 {
		goto d
	}
	ap = i & 3
	if 4 <= uint32(i) {
		goto p
	}
	S = 0
q:
	T = S<<2 + l0 + 340
	U = S<<1 + l1 + 88
	ar = ap
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	be = int32(uint32(bd+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(be)
	as = ar - 1
	if as != 0 {
		T = T + 4
		U = U + 2
		ar = as
		goto r
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bf
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+384))
	*(*int64)(unsafe.Add(a, uint32(l1)+112)) = bv
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*uint16)(unsafe.Add(a, uint32(l1)+120)) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*uint16)(unsafe.Add(a, uint32(l1)+122)) = uint16(bh)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+400)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+124)) = uint8(k)
	if k == 0 {
		goto e
	}
	at = k & 3
	if 4 <= uint32(k) {
		goto s
	}
	W = 0
t:
	X = W<<2 + l0 + 404
	Y = W<<1 + l1 + 128
	av = at
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bm)
	aw = av - 1
	if aw != 0 {
		X = X + 4
		Y = Y + 2
		av = aw
		goto u
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+401)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+125)) = uint8(n)
	if n == 0 {
		goto f
	}
	ax = n & 3
	if 4 <= uint32(n) {
		goto v
	}
	aa = 0
w:
	ab = aa<<2 + l0 + 456
	ac = aa<<1 + l1 + 154
	az = ax
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(br)
	aA = az - 1
	if aA != 0 {
		ab = ab + 4
		ac = ac + 2
		az = aA
		goto x
	}
f:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+508)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+126)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bu
	m.StepsLeft = b
	return
g:
	d = l1 + 18
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = l0 + E
	aB = *(*int32)(unsafe.Add(a, uint32(t+188)))
	u = 32768
	p = 16
	aC = int32(uint32(aB+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-6))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(t+192)))
	aE = int32(uint32(aD+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-4))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(t+196)))
	aG = int32(uint32(aF+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-2))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(t+200)))
	aI = int32(uint32(aH+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aI)
	ae = E + p
	if c<<2&1008 != ae {
		d = d + 8
		E = ae
		goto y
	}
	if ad == 0 {
		goto a
	}
	F = c & 252
	goto h
j:
	f = l1 + 46
	I = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l0 + I
	aL = *(*int32)(unsafe.Add(a, uint32(v+244)))
	w = 32768
	q = 16
	aM = int32(uint32(aL+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-6))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(v+248)))
	aO = int32(uint32(aN+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-4))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(v+252)))
	aQ = int32(uint32(aP+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-2))) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(v+256)))
	aS = int32(uint32(aR+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	ai = I + q
	if e<<2&1008 != ai {
		f = f + 8
		I = ai
		goto z
	}
	if ah == 0 {
		goto b
	}
	J = e & 252
	goto k
m:
	h = l1 + 66
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l0 + N
	aV = *(*int32)(unsafe.Add(a, uint32(x+284)))
	y = 32768
	r = 16
	aW = int32(uint32(aV+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-6))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(x+288)))
	aY = int32(uint32(aX+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-4))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(x+292)))
	a0 = int32(uint32(aZ+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-2))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(x+296)))
	a2 = int32(uint32(a1+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a2)
	am = N + r
	if g<<2&1008 != am {
		h = h + 8
		N = am
		goto A
	}
	if al == 0 {
		goto c
	}
	O = g & 252
	goto n
p:
	j = l1 + 94
	R = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = l0 + R
	a5 = *(*int32)(unsafe.Add(a, uint32(z+340)))
	A = 32768
	s = 16
	a6 = int32(uint32(a5+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-6))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(z+344)))
	a8 = int32(uint32(a7+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-4))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(z+348)))
	ba = int32(uint32(a9+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-2))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(z+352)))
	bc = int32(uint32(bb+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bc)
	aq = R + s
	if i<<2&1008 != aq {
		j = j + 8
		R = aq
		goto B
	}
	if ap == 0 {
		goto d
	}
	S = i & 252
	goto q
s:
	l = l1 + 134
	V = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l0 + V
	bi = *(*int32)(unsafe.Add(a, uint32(B+404)))
	*(*uint16)(unsafe.Add(a, uint32(l-6))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(B+408)))
	*(*uint16)(unsafe.Add(a, uint32(l-4))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(B+412)))
	*(*uint16)(unsafe.Add(a, uint32(l-2))) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(B+416)))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bl)
	au = V + 16
	if k<<2&1008 != au {
		l = l + 8
		V = au
		goto C
	}
	if at == 0 {
		goto e
	}
	W = k & 252
	goto t
v:
	o = l1 + 160
	Z = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = l0 + Z
	bn = *(*int32)(unsafe.Add(a, uint32(C+456)))
	*(*uint16)(unsafe.Add(a, uint32(o-6))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(C+460)))
	*(*uint16)(unsafe.Add(a, uint32(o-4))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(C+464)))
	*(*uint16)(unsafe.Add(a, uint32(o-2))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(C+468)))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bq)
	ay = Z + 16
	if n<<2&1008 != ay {
		o = o + 8
		Z = ay
		goto D
	}
	if ax == 0 {
		goto f
	}
	aa = n & 252
	goto w
}
func Fn21141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var B, aO, C, c, ae, d, D, af, t, aP, e, ag, aQ, aR, aS, ah int32
	var E, F, G, ai, aT, aj, f, ak, g, H, u, aU, q, al, aV, aW int32
	var aX, am, I, J, K, an, aY, ao, h, ap, i, L, v, aZ, r, aq int32
	var a0, a1, a2, ar, N, O, P, as, a3, at, j, au, k, Q, w, a4 int32
	var s, av, a5, a6, a7, aw, R, S, T, ax, a8, ay, a9, ba, bb, l int32
	var az, n, U, x, bc, aA, bd, be, bf, aB, V, W, X, aC, bg, aD int32
	var o, aE, p, Y, y, bh, aF, bi, bj, bk, aG, Z, aa, ab, aH, bl int32
	var aI, bm, bn, aJ, z, ac, aK, aL, ad, A, aM, aN int32
	var bo, bp int64
	B = 0
	aO = m.G0
	C = aO - 16
	base.MemoryFill(m, l2, B, int32(648))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+184)) = uint8(c)
	if c == B {
		goto a
	}
	ae = c & 3
	if 4 <= uint32(c) {
		goto h
	}
	E = B
i:
	F = E<<1 + l1 + 12
	G = E<<2 + l2 + 188
	ai = ae
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*int32)(unsafe.Add(a, uint32(G))) = aT << 16
	aj = ai - 1
	if aj != 0 {
		F = F + 2
		G = G + 4
		ai = aj
		goto j
	}
a:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+185)) = uint8(f)
	if f == 0 {
		goto b
	}
	ak = f & 3
	if 4 <= uint32(f) {
		goto k
	}
	I = 0
l:
	J = I<<1 + l1 + 40
	K = I<<2 + l2 + 244
	an = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*int32)(unsafe.Add(a, uint32(K))) = aY << 16
	ao = an - 1
	if ao != 0 {
		J = J + 2
		K = K + 4
		an = ao
		goto m
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+186)) = uint8(h)
	if h == 0 {
		goto c
	}
	ap = h & 3
	if 4 <= uint32(h) {
		goto n
	}
	N = 0
o:
	O = N<<1 + l1 + 60
	P = N<<2 + l2 + 284
	as = ap
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(P))) = a3 << 16
	at = as - 1
	if at != 0 {
		O = O + 2
		P = P + 4
		as = at
		goto p
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+187)) = uint8(j)
	if j == 0 {
		goto d
	}
	au = j & 3
	if 4 <= uint32(j) {
		goto q
	}
	R = 0
r:
	S = R<<1 + l1 + 88
	T = R<<2 + l2 + 340
	ax = au
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 << 16
	ay = ax - 1
	if ay != 0 {
		S = S + 2
		T = T + 4
		ax = ay
		goto s
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l2)+380)) = a9
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l2)+384)) = bo
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = ba
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+122)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = bb
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(l)
	if l == 0 {
		goto e
	}
	az = l & 3
	if 4 <= uint32(l) {
		goto t
	}
	V = 0
u:
	W = V<<1 + l1 + 128
	X = V<<2 + l2 + 404
	aC = az
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	*(*int32)(unsafe.Add(a, uint32(X))) = bg
	aD = aC - 1
	if aD != 0 {
		W = W + 2
		X = X + 4
		aC = aD
		goto v
	}
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+125)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+401)) = uint8(o)
	if o == 0 {
		goto f
	}
	aE = o & 3
	if 4 <= uint32(o) {
		goto w
	}
	Z = 0
x:
	aa = Z<<1 + l1 + 154
	ab = Z<<2 + l2 + 456
	aH = aE
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	aI = aH - 1
	if aI != 0 {
		aa = aa + 2
		ab = ab + 4
		aH = aI
		goto y
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+126)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+508)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+516)) = bn
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+180))
	*(*int64)(unsafe.Add(a, uint32(l2)+520)) = base.I64_rotl(bp, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l2)+548)) = l2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	if z == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = z
	if z == 0 {
		goto g
	}
	ac = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = ac<<13 ^ ac
	aL = int32(uint32(aK)>>17) ^ aK
	ad = aL<<5 ^ aL
	if ad < 0 {
		ac = ad
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+60)) = ad
	m.StepsLeft = b
	return
h:
	d = l2 + 200
	D = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 12
	t = l1 + D
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(t+af))))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(d-af))) = aP << (uint(e) % 32)
	ag = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(t+14))))
	*(*int32)(unsafe.Add(a, uint32(d-ag))) = aQ << (uint(e) % 32)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t+e))))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = aR << (uint(e) % 32)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(t+18))))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS << (uint(e) % 32)
	ah = D + ag
	if c<<1&504 != ah {
		d = d + e
		D = ah
		goto A
	}
	if ae == 0 {
		goto a
	}
	E = c & 252
	goto i
k:
	g = l2 + 256
	H = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = l1 + H
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(u+40))))
	q = 16
	*(*int32)(unsafe.Add(a, uint32(g-12))) = aU << (uint(q) % 32)
	al = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(u+42))))
	*(*int32)(unsafe.Add(a, uint32(g-al))) = aV << (uint(q) % 32)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(u+44))))
	*(*int32)(unsafe.Add(a, uint32(g-4))) = aW << (uint(q) % 32)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(u+46))))
	*(*int32)(unsafe.Add(a, uint32(g))) = aX << (uint(q) % 32)
	am = H + al
	if f<<1&504 != am {
		g = g + q
		H = am
		goto B
	}
	if ak == 0 {
		goto b
	}
	I = f & 252
	goto l
n:
	i = l2 + 296
	L = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l1 + L
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(v+60))))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(i-12))) = aZ << (uint(r) % 32)
	aq = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+62))))
	*(*int32)(unsafe.Add(a, uint32(i-aq))) = a0 << (uint(r) % 32)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(v - -64))))
	*(*int32)(unsafe.Add(a, uint32(i-4))) = a1 << (uint(r) % 32)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(v+66))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 << (uint(r) % 32)
	ar = L + aq
	if h<<1&504 != ar {
		i = i + r
		L = ar
		goto C
	}
	if ap == 0 {
		goto c
	}
	N = h & 252
	goto o
q:
	k = l2 + 352
	Q = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l1 + Q
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(w+88))))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(k-12))) = a4 << (uint(s) % 32)
	av = 8
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(w+90))))
	*(*int32)(unsafe.Add(a, uint32(k-av))) = a5 << (uint(s) % 32)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+92))))
	*(*int32)(unsafe.Add(a, uint32(k-4))) = a6 << (uint(s) % 32)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(w+94))))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 << (uint(s) % 32)
	aw = Q + av
	if j<<1&504 != aw {
		k = k + s
		Q = aw
		goto D
	}
	if au == 0 {
		goto d
	}
	R = j & 252
	goto r
t:
	n = l2 + 416
	U = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + U
	bc = int32(*(*int16)(unsafe.Add(a, uint32(x+128))))
	*(*int32)(unsafe.Add(a, uint32(n-12))) = bc
	aA = 8
	bd = int32(*(*int16)(unsafe.Add(a, uint32(x+130))))
	*(*int32)(unsafe.Add(a, uint32(n-aA))) = bd
	be = int32(*(*int16)(unsafe.Add(a, uint32(x+132))))
	*(*int32)(unsafe.Add(a, uint32(n-4))) = be
	bf = int32(*(*int16)(unsafe.Add(a, uint32(x+134))))
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	aB = U + aA
	if l<<1&504 != aB {
		n = n + 16
		U = aB
		goto E
	}
	if az == 0 {
		goto e
	}
	V = l & 252
	goto u
w:
	p = l2 + 468
	Y = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = l1 + Y
	bh = int32(*(*int16)(unsafe.Add(a, uint32(y+154))))
	*(*int32)(unsafe.Add(a, uint32(p-12))) = bh
	aF = 8
	bi = int32(*(*int16)(unsafe.Add(a, uint32(y+156))))
	*(*int32)(unsafe.Add(a, uint32(p-aF))) = bi
	bj = int32(*(*int16)(unsafe.Add(a, uint32(y+158))))
	*(*int32)(unsafe.Add(a, uint32(p-4))) = bj
	bk = int32(*(*int16)(unsafe.Add(a, uint32(y+160))))
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	aG = Y + aF
	if o<<1&504 != aG {
		p = p + 16
		Y = aG
		goto F
	}
	if aE == 0 {
		goto f
	}
	Z = o & 252
	goto x
g:
	A = C + 4 ^ (C + 8 ^ (C + 12))
	aM = int32(uint32(A)>>10) ^ int32(uint32(A)>>20)
	if A == aM {
		goto G
	}
	aN = aM ^ A
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = aN
	m.StepsLeft = b
	return
G:
	aN = 29572
	goto H
}
func Fn21380(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, i, G, bg, an, bh, H, c, ao, s, ap, t, aq, ar, as, d int32
	var at, au, I, av, J, aw, ax, bi, ay, bj, bk, bl, bm, bn, w, bo int32
	var j, k, bp, az, bq, q, br, bs, aA, bt, bu, aB, l, x, y, z int32
	var A, aC, K, bv, aD, aE, L, aF, aG, aH, bw, bx, by, bz, n, r int32
	var bA, u, aI, bB, aJ, N, bC, aK, aL, O, aM, aN, aO, bD, bE, bF int32
	var bG, B, o, P, aP, bH, Q, bI, bJ, aQ, aR, R, aS, aT, S, bK int32
	var bL, bM, aU, bN, aV, bO, C, bP, bQ, aW, bR, bS, bT, T, bU, p int32
	var D, E, aX, aY, aZ, U, a0, e, g, V, W, X, Y, Z, aa, F int32
	var bV, v, a1, bW, a2, a3, ab, a4, a5, bX, ac, ad, a6, bY, a7, a8 int32
	var ae, a9, f, h, bZ, af, ag, ah, ai, aj, ak, ba, b0, b1, bb, b2 int32
	var bc, bd, be, al, b3, am int32
	bf = m.G0
	i = bf - 224
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 2147483647
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	an = l0 + 48
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = bh
	c = G
	ao = 1
	s = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap - H
	if 0 < t {
		goto u
	}
	ay = c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj + (t<<2+15)&-16
	if ao != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bm = Fn20784(m, an, 25304480, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	w = bm
x:
	if w != 98 {
		goto y
	}
	bc = t >> 1
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	be = s + 4
	al = bc + bd
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = al
	c = b3
	ao = 0
	s = be
	goto t
B:
	m.G0 = i + 224
	m.StepsLeft = b
	return am
u:
	aq = t & 7
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	as = 0
	if uint32(H-ap) <= 4294967288 {
		goto C
	}
	av = as
D:
	J = ar + av<<2
	aw = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	ax = aw - 1
	if ax != 0 {
		J = J + 4
		aw = ax
		goto E
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = bi
	goto v
C:
	d = ar
	at = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	au = 8
	*(*int32)(unsafe.Add(a, uint32(d+au))) = c
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	I = at + au
	if t&2147483640 != I {
		d = d + 32
		at = I
		goto G
	}
	if aq == 0 {
		goto F
	}
	av = I
	goto D
d:
	goto B
w:
	m.StepsLeft = b - 1
	bk = Fn20784(m, an, 25304480, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		w = bk
		goto x
	}
c:
	m.StepsLeft = b
	return 0
y:
	if w != 0 {
		am = w
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = bo & 2
	if j != 0 {
		goto H
	}
	k = -2147483648
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bp != 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bO <= aV {
		goto e
	}
	C = aV
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bP+(C-bQ)<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW == bR {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = bS - C*bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = aW
	D = 0
	E = bU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX <= E {
		goto b
	}
	aY = D >> 9
	if aY&k != 0 {
		goto M
	}
	aZ = 0
N:
	U = aY ^ aZ
	if j != 0 {
		goto O
	}
	a0 = 255
P:
	if 255 < U {
		goto Q
	}
	e = U
R:
	g = E + T
	V = aX - E
	switch V {
	case 0:
		goto b
	case 1:
		goto S
	case 2:
		aa = g
		goto g
	case 3:
		Z = g
		goto h
	case 4:
		Y = g
		goto i
	case 5:
		X = g
		goto j
	case 6:
		W = g
		goto k
	case 7:
		goto T
	default:
	}
	if V == 0 {
		goto b
	}
	base.MemoryFill(m, g, e, V)
b:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = bV<<9 + D
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if v == a1 {
		ac = F
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F < bW {
		ac = F
		goto l
	}
	a2 = (v - a1) >> 9
	if a2&k != 0 {
		goto U
	}
	a3 = 0
V:
	ab = a2 ^ a3
	if j != 0 {
		goto W
	}
	a4 = -1
X:
	if 255 < ab {
		goto Y
	}
	a5 = ab
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+T))) = uint8(a5)
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = bX
l:
	ad = ac + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 != bY {
		p = a6
		D = v
		E = ad
		goto L
	}
	if v == 0 {
		goto a
	}
	a7 = v >> 9
	if a7&k != 0 {
		goto aa
	}
	a8 = 0
ab:
	ae = a7 ^ a8
	if j != 0 {
		goto ac
	}
	a9 = 255
ad:
	if 255 < ae {
		goto ae
	}
	f = ae
af:
	h = ad + T
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = bZ - ad
	switch af {
	case 0:
		goto a
	case 1:
		goto ag
	case 2:
		ak = h
		goto m
	case 3:
		aj = h
		goto n
	case 4:
		ai = h
		goto o
	case 5:
		ah = h
		goto p
	case 6:
		ag = h
		goto q
	case 7:
		goto ah
	default:
	}
	if af == 0 {
		goto a
	}
	base.MemoryFill(m, h, f, af)
a:
	ba = C + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ba < b0 {
		C = ba
		goto K
	}
e:
	if i == s {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	bb = s - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = bb
	al = b2
	goto A
H:
	k = 256
	goto I
J:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bq <= az {
		goto e
	}
	q = az
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(br+(q-bs)<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == bt {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = 0
	l = aA
	x = aB
	y = aB
	z = bu
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(x == 0)|base.B2i32(A <= z) != 0 {
		n = A
		r = y
		goto s
	}
	aC = i + 128
	K = aC + y*6
	bv = A - z
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(z)
	aD = x >> 9
	if aD&k != 0 {
		goto al
	}
	aE = 0
am:
	L = aD ^ aE
	if j != 0 {
		goto an
	}
	aF = -1
ao:
	if 255 < L {
		goto ap
	}
	aG = L
aq:
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(aG)
	aH = y + 1
	if aH != 16 {
		n = A
		r = aH
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32))(m, q, 16, aC, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	n = bz
	r = 0
s:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = bA<<9 + x
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == aI {
		B = n
		o = r
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n < bB {
		B = n
		o = r
		goto f
	}
	aJ = i + 128
	N = aJ + r*6
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(bC)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(n)
	aK = (u - aI) >> 9
	if aK&k != 0 {
		goto ar
	}
	aL = 0
as:
	O = aK ^ aL
	if j != 0 {
		goto at
	}
	aM = -1
au:
	if 255 < O {
		goto av
	}
	aN = O
aw:
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(aN)
	aO = r + 1
	if aO != 16 {
		B = n
		o = aO
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32, int32))(m, q, 16, aJ, bD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	B = bG
	o = 0
f:
	P = B + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP != bH {
		l = aP
		x = u
		y = o
		z = P
		goto ak
	}
	if u != 0 {
		goto ax
	}
	S = o
ay:
	if S == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, q, S, i+128, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
r:
	aU = q + 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aU < bN {
		q = aU
		goto aj
	}
	goto e
al:
	aE = -1
	goto am
an:
	aF = L
	goto ao
ap:
	aG = aF
	goto aq
ar:
	aL = -1
	goto as
at:
	aM = O
	goto au
av:
	aN = aM
	goto aw
ax:
	Q = i + 128 + o*6
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(P)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = bI - P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(bJ)
	aQ = u >> 9
	if aQ&k != 0 {
		goto az
	}
	aR = 0
aA:
	R = aQ ^ aR
	if j != 0 {
		goto aB
	}
	aS = -1
aC:
	if 255 < R {
		goto aD
	}
	aT = R
aE:
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(aT)
	S = o + 1
	goto ay
az:
	aR = -1
	goto aA
aB:
	aS = R
	goto aC
aD:
	aT = aS
	goto aE
M:
	aZ = -1
	goto N
O:
	a0 = U
	goto P
Q:
	e = a0
	goto R
g:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(e)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(e)
	aa = Z + 1
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e)
	Z = Y + 1
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(e)
	Y = X + 1
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(e)
	X = W + 1
	goto j
T:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	W = g + 1
	goto k
S:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto b
U:
	a3 = -1
	goto V
W:
	a4 = ab
	goto X
Y:
	a5 = a4
	goto Z
aa:
	a8 = -1
	goto ab
ac:
	a9 = ae
	goto ad
ae:
	f = a9
	goto af
m:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(f)
	goto a
n:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(f)
	ak = aj + 1
	goto m
o:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(f)
	aj = ai + 1
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(f)
	ai = ah + 1
	goto o
q:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(f)
	ah = ag + 1
	goto p
ah:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	ag = h + 1
	goto q
ag:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	goto a
ai:
	am = 0
	goto d
z:
	am = 98
	goto d
}
func Fn21385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var al, am, bc, Z, an, bd, aa, ab, ao, f, v, ap, aq, ar, ac, as int64
	var K int64
	var L, at, n, q, c, d, au, w, N, o, av, e, r, be, bf, bg int32
	var bh, aw, ax, ay, az, x, aA, O, aB, aC, ad, g, bi, bj, aD, ae int32
	var bk, y, af, P, bl, bm, ag, bn, bo, bp, aE, aF, aG, aH, z, Q int32
	var aI, aJ, aK, ah, h, bq, br, s, aL, aM, aN, t, A, B, C, R int32
	var aO, aP, bs, bt, S, aQ, bu, bv, aR, T, aS, aT, bw, bx, U, by int32
	var bz, aU, i, j, D, E, bA, bB, bC, aV, aW, aX, aY, F, V, aZ int32
	var a0, a1, ai, k, bD, bE, G, bF, H, aj, a2, bG, bH, I, bI, bJ int32
	var bK, a3, a4, a5, a6, J, W, a7, a8, a9, ak, l, bL, bM, u, p int32
	var X, Y, ba, bb, bN, bO int32
	al = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	at = 8
	n = L >> (uint(at) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l2 >> (uint(at) % 32)
	if base.B2i32(q <= n)&base.B2i32(q <= c) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(n < d)&base.B2i32(c < d) != 0 {
		goto a
	}
	au = 255
	w = L & au
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = N & au
	av = 8
	e = N >> (uint(av) % 32)
	r = l1 >> (uint(av) % 32)
	if base.B2i32(n != c)|base.B2i32(e != r) == 0 {
		goto g
	}
	if l2 == L {
		goto h
	}
	ae = l2 - L
	if l1 == N {
		goto i
	}
	aM = l1 - N
	am = base.I64_extend_i32_s(aM)
	if e != r {
		goto j
	}
	Z = al
k:
	an = base.I64_extend_i32_s(ae)
	if n != c {
		goto l
	}
	aa = al
m:
	aN = 8
	ab = base.I64_extend_i32_s(ae << (uint(aN) % 32))
	ao = base.I64_extend_i32_s(aM << (uint(aN) % 32))
	t = w
	A = n
	B = e
	C = o
	f = am*base.I64_extend_i32_u(w) - base.I64_extend_i32_u(o)*an
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f - ao
	ap = 0
	if base.B2i32(v <= ap)|base.B2i32(ap < f) == 0 {
		goto o
	}
	aq = v + ab
	ar = 0
	if base.B2i32(aq <= ar)|base.B2i32(ar < v) == 0 {
		goto p
	}
	ac = f + ab
	as = 0
	if base.B2i32(ac < as)|base.B2i32(as < aq) == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = by - t
	bz = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aU = base.I32_wrap_i64(int64(uint64(0-f*aa) >> 32))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bz - (C+aU)*t
	i = A - 1
	j = B
	D = aU
	K = f + ao
	E = 256
b:
	if base.B2i32(i < d)|base.B2i32(q <= i) == 0 {
		goto r
	}
s:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = bB
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	if base.B2i32(j != r)|base.B2i32(i != c) != 0 {
		t = E
		A = i
		B = j
		C = D
		f = K
		goto n
	}
	p = G
	X = E
	Y = D
d:
	ba = 255
	bb = l2&ba - X
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb + bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bO + (Y+l1&ba)*bb
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	m.StepsLeft = b
	return
g:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = be
	X = w
	Y = o
	goto d
h:
	if base.B2i32(c < d)|base.B2i32(q <= c) == 0 {
		goto t
	}
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bg
	goto a
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = bh + (c-d)<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r < az {
		goto w
	}
	x = r
x:
	if ay <= x {
		goto y
	}
	ad = aw
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == bi {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g + 16
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	aD = g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aD
	goto a
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < bf {
		goto v
	}
	goto u
w:
	x = az - 1
	goto x
y:
	aA = ay
	O = ax
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == x {
		aD = O
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC <= x {
		aA = aC
		O = aB
		goto C
	}
	ad = O + 12
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	goto a
D:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = bF
	aj = 256 - w
	a2 = n
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bG + aj
	bH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bH + aj*(o<<1)
	I = a2 + 1
	if base.B2i32(I < d)|base.B2i32(q <= I) == 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = bJ
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	if I != c {
		H = u
		aj = 256
		a2 = I
		goto E
	}
	p = u
	X = 0
	Y = o
	goto d
i:
	if 0 < ae {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = bk
	af = w
	P = n
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bl - af
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bm + af*(0-o<<1)
	ag = P - 1
	if base.B2i32(P <= d)|base.B2i32(q < P) == 0 {
		goto I
	}
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = bo
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aL = 256
	if ag != c {
		y = s
		af = aL
		P = ag
		goto H
	}
	p = s
	X = aL
	Y = o
	goto d
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aE = bp + (ag-d)<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < aH {
		goto L
	}
	z = e
M:
	if aG <= z {
		goto N
	}
	ah = aE
O:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == bq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h + 16
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	s = h
	goto f
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < bn {
		goto K
	}
	goto J
L:
	z = aH - 1
	goto M
N:
	Q = aF
	aI = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == aI {
		s = Q
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK <= z {
		Q = aJ
		aI = aK
		goto Q
	}
	ah = Q + 12
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	s = h
	goto f
j:
	bc = base.I64_div_s(int64(4294967295), am)
	Z = bc
	goto k
l:
	bd = base.I64_div_s(int64(4294967295), an)
	aa = bd
	goto m
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aO = base.I32_wrap_i64(int64(uint64(f*Z) >> 32))
	aP = aO - t
	bs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aP + bs
	bt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bt + aP*C
	i = A
	j = B - 1
	D = 256
	K = f - ab
	E = aO
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = 256 - t
	bu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aQ + bu
	bv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aR = base.I32_wrap_i64(int64(uint64(0-v*aa) >> 32))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bv + (C+aR)*aQ
	i = A + 1
	j = B
	D = aR
	K = v
	E = 0
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = base.I32_wrap_i64(int64(uint64(ac*Z) >> 32))
	aT = aS - t
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT + bw
	bx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bx + aT*(C+256)
	i = A
	j = B + 1
	D = 0
	K = ac
	E = aS
	goto b
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = bC + (i-d)<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < aY {
		goto S
	}
	F = j
T:
	if aX <= F {
		goto U
	}
	ai = aV
V:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == bD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 16
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = k
	G = k
	goto c
r:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < bA {
		goto R
	}
	goto s
S:
	F = aY - 1
	goto T
U:
	V = aW
	aZ = aX
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == F {
		G = V
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 <= F {
		V = a0
		aZ = a1
		goto X
	}
	ai = V + 12
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	G = k
	goto c
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = bK + (I-d)<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < a6 {
		goto Z
	}
	J = e
aa:
	if a5 <= J {
		goto ab
	}
	ak = a3
ac:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == bL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 16
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	u = l
	goto e
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < bI {
		goto Y
	}
	goto G
Z:
	J = a6 - 1
	goto aa
ab:
	W = a4
	a7 = a5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == a7 {
		u = W
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 <= J {
		W = a8
		a7 = a9
		goto ae
	}
	ak = W + 12
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	u = l
	goto e
}
func Fn24725(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aC, c, aD, aE, aF, v, aG, aH, d, aI, w, aJ, q, J, K int32
	var aK, aL, aM, aN, e, aO, x, aP, r, L, N, aQ, aR, aS, aT, O int32
	var P, aU, Q, aV, R, S, aW, aX, aY, aZ, a0, f, T, a1, s, a2 int32
	var U, V, W, j, a3, X, k, h, y, a4, Y, a5, a6, a7, Z, a8 int32
	var l, t, n, a9, z, aa, ab, o, ac, ba, ad, bb, ae, bc, A, bd int32
	var af, ag, ah, be, ai, aj, bf, bg, bh, bi, u, ak, bj, bk, bl, bm int32
	var al, bn, B, am, bo, an, C, ao, bp, bq, ap, br, bs, bt, bu, bv int32
	var D, bw, bx, by, bz, aq, bA, bB, p, bC, bD, bE, g, ar, bF, bG int32
	var bH, bI, as, bJ, bK, at, bL, bM, bN, bO, au, bP, bQ, bR, av, bS int32
	var aw, bT, bU, bV, bW, bX, bY, bZ, b0, ax, b1, b2, b3, b4, E, b5 int32
	var i, b6, b7, F, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	var cp, ay, az, cq, cr float64
	var cs, ct, cu, cv, cw, G, cx, cy, cz, cA, cB, H, aA, aB int64
	_, _, _, _, _, _, _, _, _, _ = aG, aL, aR, bH, bN, bQ, bZ, cj, cl, cn
	I = 0
	aC = m.G0
	c = aC - 288
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD <= I {
		goto j
	}
k:
	m.G0 = c + 288
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn24710(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25677624
	v = c + 224
	m.StepsLeft = b - 1
	aG = Fn23024(m, v, l0+4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 57589218
	d = c + 96
	aI = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	w = *(*int32)(unsafe.Add(a, uint32(c+92)))
	if w == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	q = Fn23267(m, w)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if q <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	K = J | -32
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 1
o:
	m.StepsLeft = b - 1
	Fn22998(m, c+160, v, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 57589230
	e = c + 24
	aO = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	x = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if x == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	r = Fn23267(m, x)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if r <= 1023 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	N = L | -32
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + 1
s:
	m.StepsLeft = b - 1
	Fn22998(m, d, v, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Q = Fn21879(m, 76)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
	if P != 0 {
		goto u
	}
	R = c + 160
v:
	S = 1000
	m.StepsLeft = b - 1
	aW = Fn25572(m, Q, R, aU*S, P*S)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aW
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	f = base.I32_extend16_s(aY + (aZ + a0))
	if f <= 0 {
		goto d
	}
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(T)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+s&65535))))
	if a2 == 0 {
		goto x
	}
	W = 65535
	if s&W == f&W {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn21879(m, f<<3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+88)))
	if 0 < X {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn21881(m, j)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bl))))
	m.StepsLeft = b - 1
	al = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if al == 0 {
		goto B
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if B < am {
		goto C
	}
	C = base.I32_extend16_s(B - am)
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if C < ao {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = bq + base.I32_extend16_s(C-ao)<<3
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(ap+4))))
	H = cA<<32 | cB
f:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bm<<2)))
	m.StepsLeft = b - 1
	bu = Fn25605(m, al, base.F64_mul(base.F64_convert_i64_s(H), float64(1000)), br, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bu
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if D == 0 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = az
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	m.StepsLeft = b - 1
	p = m.T0[bB].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = p
	if by != 0 {
		goto E
	}
	if p == 0 {
		goto F
	}
	au = c + 224
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	bQ = Fn23024(m, au, bP+4)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn21879(m, 344)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if av == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bT = *(*int32)(unsafe.Add(a, uint32(aw)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	m.StepsLeft = b - 1
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bX = Fn25592(m, av, au, bV, 0, c+8, 1, 2)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ax = bX
H:
	if f <= 0 {
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+f-1))))
	b4 = *(*int32)(unsafe.Add(a, uint32(b1+b3<<2)))
	E = b4
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	i = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if i == 0 {
		goto K
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(i))) = 57610076
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = i
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = cr
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if E != 0 {
		goto L
	}
	F = b5
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m.StepsLeft = b - 1
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25613(m, b7, ca)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	Fn25614(m, cd, ax)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	cj = Fn23018(m, c+96)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn23018(m, c+160)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cn = Fn23018(m, c+224)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aJ)
	goto o
m:
	K = J&31 | q<<5
	goto n
p:
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aP)
	goto s
q:
	N = L&31 | r<<5
	goto r
b:
	m.StepsLeft = b - 1
	Fn24710(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto b
u:
	R = c + 96
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(ch+h<<2))) = 0
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn24710(m, l0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, j)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
x:
	U = s + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(U)
	V = base.I32_extend16_s(U)
	if V < f {
		s = V
		goto w
	}
	goto d
z:
	k = X
	h = I
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	if f <= y {
		u = k
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	cp = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	l = y
	t = a4 + y<<3
	n = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+a8))))
	if h != a9 {
		o = n
		goto h
	}
	if l < Y {
		goto R
	}
	z = base.I32_extend16_s(l - Y)
	if z < Z {
		goto S
	}
	aa = a7 + base.I32_extend16_s(z-Z)<<3
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(aa+4))))
	G = cv<<32 | cw
i:
	ay = base.F64_mul(base.F64_convert_i64_s(G), float64(1000))
	if base.F64_le(ay, cp) != 0 {
		goto T
	}
	ab = a5
U:
	if ab != 0 {
		o = n
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(j+n<<3))) = ay
	o = n + 1
h:
	ac = l + 1
	if ac < f {
		l = ac
		t = t + 8
		n = o
		goto Q
	}
	if o <= 0 {
		u = k
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ad = ba + h<<3
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 0 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(k)
	m.StepsLeft = b - 1
	A = Fn21879(m, base.I32_extend16_s(k)<<2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A
	if A == 0 {
		goto O
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if af <= 0 {
		goto e
	}
	ag = af << 2
	if ag == 0 {
		goto e
	}
	base.MemoryFill(m, A, int32(0), ag)
e:
	m.StepsLeft = b - 1
	ah = Fn21879(m, 344)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ah == 0 {
		goto N
	}
	if ae != 0 {
		goto V
	}
	ai = c + 160
W:
	aj = 1000
	m.StepsLeft = b - 1
	bf = Fn25592(m, ah, ai, bb*aj, ae*aj, j, o, 2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(bh+h<<2))) = bf
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	u = bi
g:
	ak = h + 1
	if ak < base.I32_extend16_s(u) {
		k = u
		h = ak
		goto P
	}
	goto A
R:
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(t+4))))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	G = cs | ct<<32
	goto i
S:
	cu = int64(*(*int32)(unsafe.Add(a, uint32(a6+z<<2))))
	G = cu
	goto i
T:
	ab = 0
	goto U
V:
	ai = c + 96
	goto W
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = bo + B<<3
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(an+4))))
	H = cx<<32 | cy
	goto f
D:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(bp+C<<2))))
	H = cz
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
X:
	cq = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cq
	m.StepsLeft = b - 1
	bZ = Fn25607(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ax = at
	goto H
E:
	if p == 0 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+116)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = bD
	g = c + 24
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(g))) = 57610076
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aA
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, float64, int32, int32) int32)(m, ar, az, 0, g)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	m.StepsLeft = b - 1
	at = m.T0[bK].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if at != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn24710(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn25607(m, g)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
I:
	E = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto b
L:
	F = E
	goto M
}
func Fn24838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, J, g, d, ag, p, ah, ai, q, aj, ak, r, K, al, am int32
	var an, ao, s, ap, aq, ar, t, u, as, v, L, w, h, N, O, at int32
	var au, av, aw, x, ax, ay, az, aA, y, aB, aC, aD, aE, aF, z, aG int32
	var aH, aI, aJ, aK, e, aL, aM, A, aN, aO, aP, aQ, B, i, aR, aS int32
	var aT, aU, P, aV, aW, aX, Q, R, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, S, T, a7, a8, f, a9, ba, C, bb, bc, bd, D, j, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, k, bu int32
	var U, E, l, V, n, W, X, Y, bv, bw, bx, Z, by, bz, bA, bB int32
	var aa, bC, bD, bE, F, bF, bG, bH, bI, bJ, ab, G, ac, bK, bL, bM int32
	var o, H, bN, bO int32
	var ad, I, ae int64
	_, _, _, _, _, _, _ = aq, ay, aH, aV, bC, bG, bL
	af = m.G0
	c = af - 400
	m.G0 = c
	J = 192
	if l3&J != J {
		o = l3
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 6, 12:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	default:
	}
b:
	m.G0 = c + 400
	m.StepsLeft = b
	return
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32, int64))(m, H, base.I64_extend_i32_u(o<<8&65280)|(base.I64_extend_i32_u(o<<16&-16777216)|base.I64_extend_i32_u(o&-65536)<<32))
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b - 1
	bL = Fn24818(m, c+8)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, s)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 192
	if G&ac == ac {
		d = G
		goto g
	}
	o = G
	goto c
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = bJ + int32(uint32(d)>>11)&2097148
	goto d
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bt != 0 {
		goto u
	}
v:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(bE) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if bF == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, F)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
q:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = bs
	goto d
o:
	a8 = m.G0
	f = a8 - 112
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	C = ba + int32(uint32(d)>>12)&1048574
	if d&256 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C + 4
	D = l0 + 640
	m.StepsLeft = b - 1
	j = Fn22963(m, f+12, f+8, D)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bf
	m.StepsLeft = b - 1
	bg = Fn22965(m, j, D)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto e
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	m.StepsLeft = b - 1
	Fn22964(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.G0 = f + 112
	goto b
n:
	aK = m.G0
	e = aK - 112
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	A = aM + int32(uint32(d)>>12)&1048574
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	m.StepsLeft = b - 1
	Fn24838(m, l0, l1, l2, aN<<16|aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aQ != 0 {
		goto A
	}
B:
	m.G0 = e + 112
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto C
	}
D:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(aF) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aG == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, z)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto F
	}
G:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(aw) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ax == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, x)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto I
	}
J:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(ao) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ap != 0 {
		goto t
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn22894(m, s, l1, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int64))(m, q, base.I64_extend_i32_u(d&-256))
	a = m.M
	b = m.StepsLeft
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int64))(m, p, base.I64_extend_i32_u(d&-256)<<32|83887360)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if 0 < ag {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 5
	goto b
I:
	K = -16777216
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = base.I64_extend_i32_u(d<<16&K | 1280)
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = base.I64_extend_i32_u(int32(uint32(d)>>8)&65280) | base.I64_extend_i32_u(d&K)<<32 | 83886080
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, r, l0+392, 2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
F:
	u = int32(uint32(d)>>8) & 31
	if u != 0 {
		goto K
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, t, l0+392, u)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto G
K:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = as + int32(uint32(d)>>11)&2097148
	L = u
	w = l0 + 392
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	N = h & 255
	if uint32(N) <= 191 {
		goto N
	}
	ad = base.I64_extend_i32_u(h & -256)
	if h&15 != 1 {
		I = ad
		goto f
	}
	I = ad<<32 | 83887360
f:
	*(*int64)(unsafe.Add(a, uint32(w))) = I
	O = L - 1
	if O != 0 {
		v = v + 4
		L = O
		w = w + 8
		goto M
	}
	goto L
N:
	I = base.I64_extend_i32_u(N<<8) | (base.I64_extend_i32_u(h<<16&-16777216) | base.I64_extend_i32_u(h&-65536)<<32)
	goto f
H:
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn22894(m, x, l1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
C:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, y, aB+int32(uint32(d)>>10)&4194296, int32(uint32(d)>>8)&31)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
E:
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn22894(m, z, l1, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A + 4
	B = l0 + 640
	m.StepsLeft = b - 1
	i = Fn22963(m, e+12, e+8, B)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	m.StepsLeft = b - 1
	aT = Fn22965(m, i, B)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto O
	}
P:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if S&1 != 0 {
		goto Q
	}
	T = S & 30
R:
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(T)
	m.StepsLeft = b - 1
	Fn22964(m, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto B
O:
	P = l0 + 324
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aV = Fn23024(m, P, i+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if Q < 0 {
		goto T
	}
	R = Q >> 5
U:
	m.StepsLeft = b - 1
	Fn23060(m, P, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	m.StepsLeft = b - 1
	Fn24838(m, l0, l1, l2, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn22965(m, i, B)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto S
	}
	goto P
T:
	R = aX
	goto U
Q:
	T = 2
	goto R
x:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	Fn24838(m, l0, l1, l2, bb|bc<<16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = j + 24
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 32 <= uint32(bk) {
		goto V
	}
W:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+92))
	m.StepsLeft = b - 1
	Fn24838(m, l0, l1, l2, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn22965(m, j, D)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto e
	}
	goto z
V:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn24839(m, l0, l1, l2, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto W
u:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+380)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = -1
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ae
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57612716
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	if l1 <= l2 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	bC = Fn24818(m, c+8)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto v
X:
	U = l0 + 640
	E = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(E)
	l = c + 8
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l)+360)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if n != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = c + 8
	Y = c + 6
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Y
	m.StepsLeft = b - 1
	bv = Fn24821(m, l, U)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 < bx {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32, int32, int32))(m, Z, by, bv-1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aa = E + 1
	if l2+1 != aa {
		E = aa
		goto Z
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+132)) = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	if W&1 != 0 {
		goto ac
	}
	X = W & 30
ad:
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(X)
	goto ab
ac:
	X = 2
	goto ad
w:
	if F == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bG = Fn22894(m, F, l1, l2)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, g, as, n, ea, at, au, eb, bx, I, ec, by, av, ed, bz int32
	var J, aw, bA, bB, ee, K, bC, bD, bE, L, ef, N, bF, eg, bG, bH int32
	var o, p, bI, bJ, d, bK, eh, bL, O, P, ax, bM, ei, ay, az, ej int32
	var Q, bN, bO, aA, bP, bQ, bR, bS, bT, bU, bV, ek, aB, q, el, bW int32
	var em, bX, R, bY, bZ, r, aC, en, b0, aD, eo, b1, S, b2, b3, aE int32
	var b4, b5, ep, T, b6, b7, b8, U, eq, V, b9, er, ca, cb, s, i int32
	var es, aF, aG, aH, et, cc, eu, cd, t, ce, ev, ew, ex, cf, ey, cg int32
	var ch, ci, ez, eA, eB, f, eC, aI, eD, aJ, cj, eE, ck, eF, cl, eG int32
	var cm, eH, eI, cn, eJ, eK, eL, j, eM, co, cp, W, aK, cq, eN, aL int32
	var X, cr, cs, aM, ct, Y, eO, cu, cv, cw, cx, eP, aN, aO, cy, eQ int32
	var cz, cA, eR, eS, eT, eU, cB, u, eV, eW, eX, eY, cC, eZ, cD, cE int32
	var Z, aP, cF, e0, aQ, aa, cG, cH, aR, cI, ab, e1, cJ, cK, cL, cM int32
	var e2, aS, aT, cN, e3, ac, e4, e5, e6, cO, e7, cP, e8, cQ, e9, fa int32
	var l, k, fb, fc, aU, fd, cR, ad, ae, cS, fe, aV, af, aW, cT, cU int32
	var cV, v, ff, cW, fg, aX, aY, cX, cY, aZ, cZ, a0, c0, c1, c2, c3 int32
	var c4, w, a1, fh, c5, ag, ah, c6, fi, a2, ai, a3, c7, c8, c9, x int32
	var fj, da, fk, a4, a5, db, dc, a6, dd, a7, de, df, dg, dh, di, y int32
	var fl, fm, a8, fn, dj, aj, ak, dk, fo, a9, al, ba, dl, dm, dn, z int32
	var fp, do, fq, bb, bc, dp, dq, bd, dr, be, ds, dt, du, dv, dw, A int32
	var fr, fs, ft, fu, dx, fv, fw, bf, B, fx, fy, fz, bg, fA, dy, am int32
	var an, dz, fB, bh, ao, bi, dA, dB, dC, C, fC, dD, fD, bj, bk, dE int32
	var dF, bl, dG, bm, dH, dI, dJ, dK, dL, D, dM, fE, bn, fF, bo, fG int32
	var dN, ap, aq, dO, fH, bp, ar, bq, dP, dQ, dR, E, fI, dS, fJ, br int32
	var bs, dT, dU, bt, dV, bu, dW, dX, dY, dZ, d0, F, e, bv, fK, fL int32
	var fM, fN, bw int32
	var fO, d1, fP, d2, d3, d4, d5, fQ, d6, d7 int64
	var G, d8, H, d9 float64
	_, _, _, _, _, _ = ez, eR, eT, eW, fK, fM
	h = m.G0
	c = h + -64
	m.G0 = c
	g = l0 + 16
	as = -44
	n = -1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[280])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	au = 0
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bx < au {
		goto u
	}
	I = bx >> 5
v:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if by&2 != 0 {
		goto w
	}
	av = ec
x:
	ed = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = base.I32_extend16_s(by)
	if bz < 0 {
		goto y
	}
	J = bz >> 5
z:
	if au < J {
		goto A
	}
	aw = J
B:
	bA = av + aw<<1
	bB = 0
	ee = m.G0
	K = ee - 16
	m.G0 = K
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(at)
	bC = J - aw
	if I < bC {
		goto C
	}
	bD = bC
D:
	bE = 0
	if bE <= I {
		goto E
	}
	L = bE
F:
	if L <= 0 {
		o = bB
		goto h
	}
	if at&63488 == 55296 {
		goto G
	}
	N = bA
	bF = L << 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if at == eg {
		goto I
	}
	bG = 2
	bH = bF - bG
	if bH != 0 {
		N = N + bG
		bF = bH
		goto H
	}
	o = bB
h:
	m.G0 = K + 16
	if o != 0 {
		goto J
	}
	p = -1
K:
	if p < n {
		goto L
	}
	bI = n
M:
	if n == -1 {
		goto N
	}
	bJ = bI
O:
	if p == -1 {
		goto P
	}
	d = bJ
Q:
	bK = as + 4
	if bK != 0 {
		as = bK
		n = d
		goto t
	}
	if d == -1 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bL < 0 {
		goto S
	}
	O = bL >> 5
T:
	P = O >> 31 & O
	ax = O - P
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bM&1 != 0 {
		bV = -1
		goto U
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = base.I32_extend16_s(bM)
	if ay&2 != 0 {
		goto V
	}
	az = ei
W:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ay < 0 {
		goto X
	}
	Q = ay >> 5
Y:
	if P < Q {
		goto Z
	}
	bN = Q
aa:
	bO = 0
	if bO <= P {
		goto ab
	}
	aA = bO
ac:
	bP = Q - aA
	if ax < bP {
		goto ad
	}
	bQ = bP
ae:
	bR = 0
	if bR <= ax {
		goto af
	}
	bS = bR
ag:
	m.StepsLeft = b - 1
	bT = Fn23265(m, az+aA<<1, bS, 57596376, 3)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto ah
	}
	bU = -1
ai:
	bV = bU
U:
	if bV == d {
		goto aj
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aB < 0 {
		goto ak
	}
	q = aB >> 5
al:
	if uint32(d) < uint32(q) {
		goto am
	}
	bX = 65535
an:
	R = bX & 65535
	bY = d + 1
	if bY < q {
		goto ao
	}
	bZ = q
ap:
	if -1 <= d {
		goto aq
	}
	r = 0
ar:
	aC = q - r
	en = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if b0&2 != 0 {
		goto as
	}
	aD = en
at:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b1 = base.I32_extend16_s(b0)
	if b1 < 0 {
		goto au
	}
	S = b1 >> 5
av:
	if r < S {
		goto aw
	}
	b2 = S
ax:
	b3 = 0
	if b3 <= r {
		goto ay
	}
	aE = b3
az:
	b4 = aD + aE<<1
	b5 = 0
	ep = m.G0
	T = ep - 16
	m.G0 = T
	*(*uint16)(unsafe.Add(a, uint32(T)+14)) = uint16(R)
	b6 = S - aE
	if aC < b6 {
		goto aA
	}
	b7 = b6
aB:
	b8 = 0
	if b8 <= aC {
		goto aC
	}
	U = b8
aD:
	if U <= 0 {
		s = b5
		goto i
	}
	if R&63488 == 55296 {
		goto aE
	}
	V = b4
	b9 = U << 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if R == er {
		goto aG
	}
	ca = 2
	cb = b9 - ca
	if cb != 0 {
		V = V + ca
		b9 = cb
		goto aF
	}
	s = b5
i:
	m.G0 = T + 16
	if s != 0 {
		goto aH
	}
	i = -1
aI:
	if base.B2i32(i == -1)|base.B2i32(R != 60) != 0 {
		t = i
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aF < 0 {
		goto aJ
	}
	aG = aF >> 5
aK:
	if aG-1 <= i {
		ce = i
		goto k
	}
	aH = i + 1
	if uint32(aG) <= uint32(aH) {
		t = i
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aF&2 != 0 {
		goto aL
	}
	cc = et
aM:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1+cc))))
	if eu == 60 {
		goto aN
	}
	cd = i
aO:
	t = cd
j:
	if t != -1 {
		ce = t
		goto k
	}
	bw = 0
l:
	m.G0 = c - -64
	m.StepsLeft = b
	return bw
u:
	I = eb
	goto v
w:
	av = l0 + 22
	goto x
y:
	J = ed
	goto z
A:
	aw = au
	goto B
C:
	bD = I
	goto D
E:
	L = bD
	goto F
G:
	m.StepsLeft = b - 1
	ef = Fn23265(m, bA, L, K+14, 1)
	a = m.M
	b = m.StepsLeft
	o = ef
	goto h
I:
	o = N
	goto h
J:
	p = (o - av) >> 1
	goto K
L:
	bI = p
	goto M
N:
	bJ = p
	goto O
P:
	d = n
	goto Q
R:
	bw = 0
	goto l
k:
	ev = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ev)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ew&1 != 0 {
		goto aP
	}
aQ:
	cf = 0
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cg < cf {
		goto aR
	}
	ch = cg >> 5
aS:
	ci = ce - d + 1
	m.StepsLeft = b - 1
	ez = Fn23054(m, c, cf, ch, g, d, ci)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = 0
	eC = m.G0
	aI = eC - 16
	m.G0 = aI
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aJ < f {
		goto aT
	}
	cj = aJ >> 5
aU:
	if cj == 0 {
		e = f
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aJ&2 != 0 {
		goto aV
	}
	ck = eE
aW:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	switch eF - 60 {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	e = f
b:
	m.G0 = aI + 16
	bv = 0
	m.StepsLeft = b - 1
	fK = Fn23015(m, g, d, ci, bv, bv, bv)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fM = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bw = e
	goto l
S:
	O = eh
	goto T
V:
	az = l0 + 22
	goto W
X:
	Q = ej
	goto Y
Z:
	bN = P
	goto aa
ab:
	aA = bN
	goto ac
ad:
	bQ = ax
	goto ae
af:
	bS = bQ
	goto ag
ah:
	bU = (bT - az) >> 1
	goto ai
aj:
	t = d + 2
	goto j
ak:
	q = ek
	goto al
am:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aB&2 != 0 {
		goto a0
	}
	bW = el
a1:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+bW))))
	bX = em
	goto an
a0:
	bW = l0 + 22
	goto a1
ao:
	bZ = bY
	goto ap
aq:
	r = bZ
	goto ar
as:
	aD = l0 + 22
	goto at
au:
	S = eo
	goto av
aw:
	b2 = r
	goto ax
ay:
	aE = b2
	goto az
aA:
	b7 = aC
	goto aB
aC:
	U = b7
	goto aD
aE:
	m.StepsLeft = b - 1
	eq = Fn23265(m, b4, U, T+14, 1)
	a = m.M
	b = m.StepsLeft
	s = eq
	goto i
aG:
	s = V
	goto i
aH:
	i = (s - aD) >> 1
	goto aI
aJ:
	aG = es
	goto aK
aL:
	cc = l0 + 22
	goto aM
aN:
	cd = aH
	goto aO
aP:
	ex = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ex)
	goto aQ
aR:
	ch = ey
	goto aS
a:
	m.StepsLeft = b
	return 0
aT:
	cj = eD
	goto aU
aY:
	m.StepsLeft = b - 1
	dM = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if dM == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	bn = Fn24761(m, dM, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 57590224
	bo = 0
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dN < bo {
		goto a2
	}
	ap = dN >> 5
a3:
	aq = 2
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dO&1 != 0 {
		F = 255
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = base.I32_extend16_s(dO)
	if bp < 0 {
		goto a4
	}
	ar = bp >> 5
a5:
	if bo < ar {
		goto a6
	}
	bq = ar
a7:
	dP = ar - bq
	if ap < dP {
		goto a8
	}
	dQ = dP
a9:
	dR = 0
	if dR <= ap {
		goto ba
	}
	E = dR
bb:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = 57590284
	fJ = base.B2i32(E < aq)
	br = base.B2i32(aq < E) - fJ
	if E < aq {
		goto bc
	}
	bs = aq
bd:
	if bs <= 0 {
		F = br
		goto c
	}
	if bp&2 != 0 {
		goto be
	}
	dT = fI
bf:
	dU = bq<<1 + dT
	if dU == dS {
		F = br
		goto c
	}
	bt = dU
	dV = bs + 1
	bu = dS
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dW == dX {
		goto bh
	}
	F = int32(uint32(dW-dX)>>15) | 1
c:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 57590284
	if base.I32_extend8_s(F) != 0 {
		e = bn
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	e = bn
	goto b
aZ:
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	d6 = fQ + 4
	if uint64(d6) <= 3 {
		goto bi
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if fu != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	dx = Fn21879(m, 32)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if dx == 0 {
		e = f
		goto b
	}
	fw = m.G0
	bf = fw - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	B = Fn24761(m, dx, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 57590300
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	d7 = Fn24757(m, fy, fz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = d7
	if d7 == 0 {
		goto bk
	}
bl:
	bg = 0
	fA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dy < bg {
		goto bm
	}
	am = dy >> 5
bn:
	an = 3
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dz&1 != 0 {
		D = 255
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = base.I32_extend16_s(dz)
	if bh < 0 {
		goto bo
	}
	ao = bh >> 5
bp:
	if bg < ao {
		goto bq
	}
	bi = ao
br:
	dA = ao - bi
	if am < dA {
		goto bs
	}
	dB = dA
bt:
	dC = 0
	if dC <= am {
		goto bu
	}
	C = dC
bv:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dD = 57590360
	fD = base.B2i32(C < an)
	bj = base.B2i32(an < C) - fD
	if C < an {
		goto bw
	}
	bk = an
bx:
	if bk <= 0 {
		D = bj
		goto d
	}
	if bh&2 != 0 {
		goto by
	}
	dE = fC
bz:
	dF = bi<<1 + dE
	if dF == dD {
		D = bj
		goto d
	}
	bl = dF
	dG = bk + 1
	bm = dD
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if dH == dI {
		goto bB
	}
	D = int32(uint32(dH-dI)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 57590360
	if base.I32_extend8_s(D) == 0 {
		goto bC
	}
bD:
	m.G0 = bf + 16
	e = B
	goto b
aX:
	fO = *(*int64)(unsafe.Add(a, uint32(l0)))
	d1 = fO + 4
	if uint64(d1) <= 3 {
		goto bE
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if eI != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	cN = Fn21879(m, 32)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cN == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	ac = Fn24761(m, cN, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 57590544
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	d5 = Fn24757(m, e5, e6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = d5
	if d5 == 0 {
		goto bG
	}
bH:
	e = ac
	goto b
aV:
	ck = h + -58
	goto aW
bE:
	if base.I32_wrap_i64(d1) == 3 {
		goto bI
	}
	m.StepsLeft = b - 1
	cl = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cl == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	cm = Fn24761(m, cl, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = 57590704
	e = cm
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	e = f
	goto b
bF:
	m.StepsLeft = b - 1
	cn = Fn21879(m, 40)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if cn == 0 {
		e = f
		goto b
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = base.F64_convert_i64_s(fP)
	eK = *(*int32)(unsafe.Add(a, uint32(eB)+364))
	eL = m.G0
	j = eL - 80
	m.G0 = j
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if co < 0 {
		goto bJ
	}
	cp = co >> 5
bK:
	W = 2
	aK = cp - W
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cq&1 != 0 {
		goto bL
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = base.I32_extend16_s(cq)
	if aL < 0 {
		goto bM
	}
	X = aL >> 5
bN:
	if aK < X {
		goto bO
	}
	cr = X
bP:
	cs = 0
	if cs <= aK {
		goto bQ
	}
	aM = cs
bR:
	ct = X - aM
	if W < ct {
		goto bS
	}
	Y = ct
bT:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = 57590442
	if W != Y {
		goto bU
	}
	cv = 1
	if Y == 0 {
		aN = cv
		goto m
	}
	if aL&2 != 0 {
		goto bV
	}
	cw = eO
bW:
	cx = aM<<1 + cw
	if cx == cu {
		aN = cv
		goto m
	}
	m.StepsLeft = b - 1
	eP = Fn23278(m, cx, cu, Y)
	a = m.M
	b = m.StepsLeft
	aN = base.B2i32(eP == 0)
m:
	aO = aN
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 57590442
	if aO != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	eT = Fn23012(m, j+16, c)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
bY:
	cB = j + 16
	m.StepsLeft = b - 1
	u = Fn24761(m, cn, d, eK, cB, l3)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eW = Fn23018(m, cB)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(u))) = 57590992
	m.StepsLeft = b - 1
	eY = Fn22159(m, G)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		goto bZ
	}
	d8 = float64(-1.8014398509481984e+16)
	if base.F64_lt(G, d8) != 0 {
		H = d8
		goto o
	}
	if base.F64_gt(G, float64(1.8014398509481984e+16)) == 0 {
		H = G
		goto o
	}
	H = float64(1.8014398509481984e+16)
o:
	cC = base.F64_lt(H, float64(0))
	if cC != 0 {
		goto b0
	}
	d9 = H
b1:
	d2 = base.I64_trunc_sat_f64_s(base.F64_floor(d9))
	if cC != 0 {
		goto b2
	}
	d3 = d2
b3:
	d4 = d3
b4:
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = d4
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cD < 0 {
		goto b5
	}
	cE = cD >> 5
b6:
	Z = 2
	aP = cE - Z
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cF&1 != 0 {
		goto b7
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = base.I32_extend16_s(cF)
	if aQ < 0 {
		goto b8
	}
	aa = aQ >> 5
b9:
	if aP < aa {
		goto ca
	}
	cG = aa
cb:
	cH = 0
	if cH <= aP {
		goto cc
	}
	aR = cH
cd:
	cI = aa - aR
	if Z < cI {
		goto ce
	}
	ab = cI
cf:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = 57590442
	if Z != ab {
		goto cg
	}
	cK = 1
	if ab == 0 {
		aS = cK
		goto p
	}
	if aQ&2 != 0 {
		goto ch
	}
	cL = e1
ci:
	cM = aR<<1 + cL
	if cM == cJ {
		aS = cK
		goto p
	}
	m.StepsLeft = b - 1
	e2 = Fn23278(m, cM, cJ, ab)
	a = m.M
	b = m.StepsLeft
	aS = base.B2i32(e2 == 0)
p:
	aT = aS
q:
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 57590442
	m.G0 = j + 80
	e = u
	goto b
bJ:
	cp = eM
	goto bK
bL:
	aO = 0
	goto n
bM:
	X = eN
	goto bN
bO:
	cr = aK
	goto bP
bQ:
	aM = cr
	goto bR
bS:
	Y = W
	goto bT
bU:
	aO = 0
	goto n
bV:
	cw = h + -58
	goto bW
bX:
	cy = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cz < cy {
		goto cj
	}
	cA = cz >> 5
ck:
	m.StepsLeft = b - 1
	eR = Fn23016(m, j+16, c, cy, cA-1)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto bY
cj:
	cA = eQ
	goto ck
bZ:
	d4 = 0
	goto b4
b0:
	d9 = base.F64_neg(H)
	goto b1
b2:
	d3 = 0 - d2
	goto b3
b5:
	cE = eZ
	goto b6
b7:
	aT = 0
	goto q
b8:
	aa = e0
	goto b9
ca:
	cG = aP
	goto cb
cc:
	aR = cG
	goto cd
ce:
	ab = Z
	goto cf
cg:
	aT = 0
	goto q
ch:
	cL = h + -58
	goto ci
bG:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bH
bi:
	if base.I32_wrap_i64(d6) == 3 {
		goto cl
	}
	m.StepsLeft = b - 1
	cQ = Fn21879(m, 20)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cQ == 0 {
		e = f
		goto b
	}
	fa = m.G0
	l = fa - 16
	m.G0 = l
	m.StepsLeft = b - 1
	k = Fn24761(m, cQ, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = 256
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(k))) = 57590376
	aU = 0
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cR < aU {
		goto cm
	}
	ad = cR >> 5
cn:
	ae = 2
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cS&1 != 0 {
		w = 255
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = base.I32_extend16_s(cS)
	if aV < 0 {
		goto co
	}
	af = aV >> 5
cp:
	if aU < af {
		goto cq
	}
	aW = af
cr:
	cT = af - aW
	if ad < cT {
		goto cs
	}
	cU = cT
ct:
	cV = 0
	if cV <= ad {
		goto cu
	}
	v = cV
cv:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = 57590436
	fg = base.B2i32(v < ae)
	aX = base.B2i32(ae < v) - fg
	if v < ae {
		goto cw
	}
	aY = ae
cx:
	if aY <= 0 {
		w = aX
		goto e
	}
	if aV&2 != 0 {
		goto cy
	}
	cX = ff
cz:
	cY = aW<<1 + cX
	if cY == cW {
		w = aX
		goto e
	}
	aZ = cY
	cZ = aY + 1
	a0 = cW
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if c0 == c1 {
		goto cB
	}
	w = int32(uint32(c0-c1)>>15) | 1
e:
	if base.I32_extend8_s(w) == 0 {
		goto cC
	}
	a1 = 0
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if c5 < a1 {
		goto cD
	}
	ag = c5 >> 5
cE:
	ah = 3
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if c6&1 != 0 {
		y = 255
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = base.I32_extend16_s(c6)
	if a2 < 0 {
		goto cF
	}
	ai = a2 >> 5
cG:
	if a1 < ai {
		goto cH
	}
	a3 = ai
cI:
	c7 = ai - a3
	if ag < c7 {
		goto cJ
	}
	c8 = c7
cK:
	c9 = 0
	if c9 <= ag {
		goto cL
	}
	x = c9
cM:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	da = 57590360
	fk = base.B2i32(x < ah)
	a4 = base.B2i32(ah < x) - fk
	if x < ah {
		goto cN
	}
	a5 = ah
cO:
	if a5 <= 0 {
		y = a4
		goto f
	}
	if a2&2 != 0 {
		goto cP
	}
	db = fj
cQ:
	dc = a3<<1 + db
	if dc == da {
		y = a4
		goto f
	}
	a6 = dc
	dd = a5 + 1
	a7 = da
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if de == df {
		goto cS
	}
	y = int32(uint32(de-df)>>15) | 1
f:
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 57590360
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 57590436
	if base.I32_extend8_s(y) == 0 {
		goto r
	}
	if l1 != fl {
		goto cT
	}
r:
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fm)
	a8 = 0
	fn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dj < a8 {
		goto cU
	}
	aj = dj >> 5
cV:
	ak = 3
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dk&1 != 0 {
		A = 255
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = base.I32_extend16_s(dk)
	if a9 < 0 {
		goto cW
	}
	al = a9 >> 5
cX:
	if a8 < al {
		goto cY
	}
	ba = al
cZ:
	dl = al - ba
	if aj < dl {
		goto c0
	}
	dm = dl
c1:
	dn = 0
	if dn <= aj {
		goto c2
	}
	z = dn
c3:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = 57590360
	fq = base.B2i32(z < ak)
	bb = base.B2i32(ak < z) - fq
	if z < ak {
		goto c4
	}
	bc = ak
c5:
	if bc <= 0 {
		A = bb
		goto g
	}
	if a9&2 != 0 {
		goto c6
	}
	dp = fp
c7:
	dq = ba<<1 + dp
	if dq == do {
		A = bb
		goto g
	}
	bd = dq
	dr = bc + 1
	be = do
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if ds == dt {
		goto c9
	}
	A = int32(uint32(ds-dt)>>15) | 1
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = 57590360
	if base.I32_extend8_s(A) != 0 {
		goto s
	}
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(fr)
s:
	m.G0 = l + 16
	e = k
	goto b
cl:
	m.StepsLeft = b - 1
	cO = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if cO == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	cP = Fn24761(m, cO, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = 57590872
	e = cP
	goto b
cT:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(fs)+120)) = uint8(ft)
	goto s
cm:
	ad = fd
	goto cn
co:
	af = fe
	goto cp
cq:
	aW = aU
	goto cr
cs:
	cU = ad
	goto ct
cu:
	v = cU
	goto cv
cw:
	aY = v
	goto cx
cy:
	cX = h + -58
	goto cz
cB:
	c2 = 2
	c3 = 1
	c4 = cZ - c3
	if c3 < c4 {
		aZ = aZ + c2
		cZ = c4
		a0 = a0 + c2
		goto cA
	}
	w = aX
	goto e
cC:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 57590436
	goto r
cD:
	ag = fh
	goto cE
cF:
	ai = fi
	goto cG
cH:
	a3 = a1
	goto cI
cJ:
	c8 = ag
	goto cK
cL:
	x = c8
	goto cM
cN:
	a5 = x
	goto cO
cP:
	db = h + -58
	goto cQ
cS:
	dg = 2
	dh = 1
	di = dd - dh
	if dh < di {
		a6 = a6 + dg
		dd = di
		a7 = a7 + dg
		goto cR
	}
	y = a4
	goto f
cU:
	aj = fn
	goto cV
cW:
	al = fo
	goto cX
cY:
	ba = a8
	goto cZ
c0:
	dm = aj
	goto c1
c2:
	z = dm
	goto c3
c4:
	bc = z
	goto c5
c6:
	dp = h + -58
	goto c7
c9:
	du = 2
	dv = 1
	dw = dr - dv
	if dv < dw {
		bd = bd + du
		dr = dw
		be = be + du
		goto c8
	}
	A = bb
	goto g
bj:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	e = f
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bl
bm:
	am = fA
	goto bn
bo:
	ao = fB
	goto bp
bq:
	bi = bg
	goto br
bs:
	dB = am
	goto bt
bu:
	C = dB
	goto bv
bw:
	bk = C
	goto bx
by:
	dE = h + -58
	goto bz
bB:
	dJ = 2
	dK = 1
	dL = dG - dK
	if dK < dL {
		bl = bl + dJ
		dG = dL
		bm = bm + dJ
		goto bA
	}
	D = bj
	goto d
bC:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l2
	goto bD
a2:
	ap = fG
	goto a3
a4:
	ar = fH
	goto a5
a6:
	bq = bo
	goto a7
a8:
	dQ = ap
	goto a9
ba:
	E = dQ
	goto bb
bc:
	bs = E
	goto bd
be:
	dT = h + -58
	goto bf
bh:
	dY = 2
	dZ = 1
	d0 = dV - dZ
	if dZ < d0 {
		bt = bt + dY
		dV = d0
		bu = bu + dY
		goto bg
	}
	F = br
	goto c
}
func Fn25123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, c, aT, aU, y, aV, X, Y, Z, aW, aa, E, ab, o, h, aX int32
	var aY, d, F, G, ac, ad, aZ, ae, p, q, af, a0, ag, H, a1, a2 int32
	var a3, g, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ah, be, ai, bf int32
	var aj, I, bg, J, ak, al, bh, am, bi, bj, an, bk, bl, bm, bn, bo int32
	var e, ao, ap, K, bp, aq, ar, L, as, bq, br, bs, N, bt, bu, bv int32
	var bw, at, au, bx, by, bz, z, bA, bB, bC, bD, r, av, bE, bF, bG int32
	var O, bH, bI, bJ, bK, aw, bL, bM, bN, A, bO, bP, bQ, bR, t, P int32
	var bS, ax, bT, bU, Q, bV, bW, bX, bY, bZ, i, b0, ay, az, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var R, aA, aB, s, cj, aC, ck, cl, S, cm, cn, co, cp, cq, cr, T int32
	var aD, cs, ct, cu, u, aE, cv, cw, cx, v, cy, cz, cA, cB, cC, cD int32
	var aF, cE, cF, cG, cH, cI, cJ, aG, j, cK, cL, k, cM, aH, aI, B int32
	var w, C, aJ, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, U, c2, c3, c4, aK int32
	var x, l, aL, f, aM, n, aN, D, V, aO, W, aP, aQ, aR, c5 float64
	_, _, _, _, _, _, _ = b2, b4, b6, b8, cf, ch, cR
	aS = m.G0
	c = aS - 144
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aT {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aU != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if Z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aa = Z
	E = aW
	ab = l0 + 72
q:
	o = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if o <= 0 {
		goto r
	}
	m.StepsLeft = b - 1
	h = Fn21879(m, o)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	if o != 0 {
		goto t
	}
u:
	d = E
	x = float64(-1.84303902528e+17)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+68))
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(ac)
	ad = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	m.StepsLeft = b - 1
	Fn25569(m, d, c+72)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = 0
	p = ae
	q = ae
	l = float64(1.838821689216e+17)
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = p + h
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a0 != 0 {
		e = q
		f = l
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = 0
	if p < H {
		g = H
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a1 <= p {
		g = H
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+p<<2)))
	g = a3
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, g, x, F, G, 0, c+136)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn25569(m, g, c+8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		e = q
		f = l
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ah&1 != 0 {
		goto y
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if ai&1 != 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = base.I32_extend16_s(ah)
	if aj < 0 {
		goto z
	}
	I = aj >> 5
A:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	J = base.I32_extend16_s(ai)
	if J < 0 {
		goto B
	}
	ak = J >> 5
C:
	if I != ak {
		goto d
	}
	al = c + 8
	bh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if J&2 != 0 {
		goto D
	}
	am = bh
E:
	bi = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if bj&2 != 0 {
		goto F
	}
	an = bi
G:
	m.StepsLeft = b - 1
	bk = Fn26270(m, an, am, I<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bk == 0) == 0 {
		goto d
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bl != bm {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bn == bo {
		e = q
		f = l
		goto c
	}
d:
	aL = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(aL, l) == 0 {
		e = q
		f = l
		goto c
	}
	e = g
	f = aL
c:
	ao = p + 1
	if o != ao {
		p = ao
		q = e
		l = f
		goto w
	}
	if e != 0 {
		goto l
	}
	ap = o
	K = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bp == 0 {
		goto l
	}
	aq = 1
	ar = ap - aq
	if ar != 0 {
		ap = ar
		K = K + aq
		goto I
	}
J:
	m.StepsLeft = b - 1
	b6 = Fn23018(m, c+8)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b8 = Fn23018(m, c+72)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, h)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = cb
	aA = d
	aO = x
K:
	if R == 0 {
		goto j
	}
	aB = R
	s = aA
	W = aO
L:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cj != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aC = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aC == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	S = Fn23368(m, aC, 16358, 0, l1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cn {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	T = cr
P:
	aD = 0
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if cs <= aD {
		u = aD
		goto Q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+0)))
	u = cu
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if cv <= 1 {
		v = 0
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	v = cx
R:
	cy = *(*int32)(unsafe.Add(a, uint32(s)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+72))
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, u, W, cy, cz, 0, c+72)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aF = 0
	cE = *(*int32)(unsafe.Add(a, uint32(s)+68))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, v, W, cE, cF, aF, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto S
	}
	aG = aF
T:
	if aG == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	j = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cL {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
m:
	m.StepsLeft = b - 1
	k = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = 0
	if k|base.B2i32(aI < aH) == aI {
		goto V
	}
	if 0 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	aP = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = base.F64_lt(aP, aQ)
	if B != 0 {
		goto X
	}
	w = v
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	if B != 0 {
		goto Z
	}
	aR = aQ
aa:
	*(*float64)(unsafe.Add(a, uint32(j))) = aR
	if B != 0 {
		goto ab
	}
	C = u
ac:
	if B != 0 {
		goto ad
	}
	aJ = c + 8
ae:
	c5 = *(*float64)(unsafe.Add(a, uint32(aJ)))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+72))
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+36))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, C, c5, cN, cO, 0, k)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn23375(m, cT, j, l1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn23375(m, cV, k, l1)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cX {
		goto b
	}
j:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(cY)
f:
	m.G0 = c + 144
	m.StepsLeft = b
	return
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if U != 0 {
		goto af
	}
n:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aK
	goto f
o:
	m.StepsLeft = b - 1
	Fn21881(m, h)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
g:
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn23071(m, j)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
W:
	if k == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn23071(m, k)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto g
p:
	aV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aV != 2 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 27
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if Y != 0 {
		aa = Y
		E = X
		ab = l0 + 72
		goto q
	}
	aB = y
	s = X
	W = float64(-1.84303902528e+17)
	goto L
r:
	R = y
	aA = E
	aO = float64(-1.84303902528e+17)
	goto K
a:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn21881(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
t:
	base.MemoryFill(m, h, int32(0), o)
	goto u
x:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(a8)
	e = q
	f = l
	goto c
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if be&1 != 0 {
		goto H
	}
	goto d
z:
	I = bf
	goto A
B:
	ak = bg
	goto C
D:
	am = c + 78
	goto E
F:
	an = c + 14
	goto G
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(i))) = V
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn23375(m, cc, i, l1)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cf = Fn23018(m, c+8)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ch = Fn23018(m, c+72)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ce <= 0 {
		d = P
		x = V
		goto v
	}
	goto o
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		t = e
		D = f
		goto h
	}
	as = 0
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bq <= as {
		N = as
		goto ah
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br+0)))
	N = bs
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, N, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		r = e
		n = f
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	au = 0
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bx <= au {
		z = au
		goto ai
	}
	by = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by+0)))
	z = bz
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, z, x, F, G, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		r = e
		n = f
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(aM, f) == 0 {
		r = e
		n = f
		goto i
	}
	r = z
	n = aM
i:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bE <= 1 {
		O = 0
		goto aj
	}
	bF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	O = bG
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, O, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		t = r
		D = n
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bL <= 1 {
		A = 0
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	A = bN
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+36))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, A, x, F, G, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		t = r
		D = n
		goto h
	}
	aN = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(aN, n) != 0 {
		P = A
		V = aN
		goto al
	}
	t = r
	D = n
h:
	if t == 0 {
		goto J
	}
	P = t
	V = D
al:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bS == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	i = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = 0
	if i|base.B2i32(az < ay) == az {
		goto ao
	}
	if ay <= 0 {
		goto ag
	}
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23071(m, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	b2 = Fn23018(m, c+8)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn23018(m, c+72)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto o
am:
	m.StepsLeft = b - 1
	ax = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if ax == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Q = Fn23368(m, ax, 16358, 0, l1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Q
	goto an
ap:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bU {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
M:
	T = aB
	goto P
N:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
O:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	m.StepsLeft = b - 1
	m.T0[cp].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
S:
	aG = cC
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto g
X:
	w = u
	goto Y
Z:
	aR = aP
	goto aa
ab:
	C = v
	goto ac
ad:
	aJ = c + 72
	goto ae
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn25663(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aT, c, u, v, aU, aV, T, U, aW, aX, aY, aZ, a0, a1, a2 int32
	var V, a3, w, W, x, y, z, a4, a5, a6, X, Y, a7, d, e, A int32
	var a8, a9, ba, bb, j, Z, aa, bc, bd, be, bf, ab, ac, bg, ad, l int32
	var B, ae, bh, bi, bj, bk, af, bl, ag, ah, ai, aj, ak, bm, bn, bo int32
	var C, bp, al, bq, br, bs, bt, bu, bv, D, f, bw, bx, by, bz, bA int32
	var E, F, bB, am, an, bC, bD, bE, bF, bG, ao, ap, G, aq, ar, bH int32
	var as, bI, bJ, H, at, bK, bL, bM, I, bN, bO, bP, bQ, au, bR, bS int32
	var bT, bU, av, aw, n, ax, bV, bW, bX, ay, g, bY, h, J, bZ, az int32
	var K, aA, aB, b0, b1, b2, b3, b4, o, b5, b6, b7, aC, b8, L, b9 int32
	var ca, N, cb, cc, cd, aD, ce, cf, cg, ch, ci, cj int32
	var aE, O, aF, p, aG, aH, aI, P, aJ, ck, cl, cm, aK, cn, co, cp float64
	var cq, q, r, s, aL, t, aM, aN, aO, cr float64
	var Q, k, R, cs, aP, aQ, S, aR, ct, cu, aS, cv int64
	_, _, _ = bm, bT, b6
	i = 0
	aT = m.G0
	c = aT - 304
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(base.F64_lt(l2, float64(0)) == i)|base.B2i32(u < 2) == i {
		goto n
	}
	O = l2
	v = 1
o:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = c + 256
	if u < 7 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aV {
		goto c
	}
	T = u - 1
	m.StepsLeft = b - 1
	U = Fn21879(m, T<<3)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if aX != 0 {
		goto p
	}
q:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = U
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a1 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = a2<<3 - 8
	if V != 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < w {
		goto t
	}
	aJ = O
u:
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = aJ
	Y = c + 240
	a7 = m.G0
	d = a7 + -64
	m.G0 = d
	e = c + 296
	ck = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(base.F64_abs(ck), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	cl = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(cl)&9223372036854775807))|base.B2i32(l3 == 0) != 0 {
		goto h
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d))) = 57577524
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = k
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(A)
	cm = *(*float64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn24213(m, d, cm)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24487(m, l3, d, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ba {
		goto b
	}
	m.StepsLeft = b - 1
	aK = Fn24200(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = aK
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = j - 1
	if Z == 0 {
		goto b
	}
	aa = Z << 2
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aa+bc)))
	m.StepsLeft = b - 1
	cn = Fn25674(m, bd, aK)
	a = m.M
	b = m.StepsLeft
	R = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(cn, float64(1.0000000000000002))))
	if R <= 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be+aa)))
	m.StepsLeft = b - 1
	co = Fn25673(m, bf, base.F64_convert_i64_u(R))
	a = m.M
	b = m.StepsLeft
	cp = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(cp, co)
	ab = 3
	ac = j << (uint(ab) % 32)
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	ad = ac + bg - 16
	cs = *(*int64)(unsafe.Add(a, uint32(ad)))
	aP = cs + R
	*(*int64)(unsafe.Add(a, uint32(ad))) = aP
	if j < ab {
		goto b
	}
	l = j<<2 - 8
	B = ac
	ae = j - 1
	aQ = aP
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+l)))
	m.StepsLeft = b - 1
	cq = Fn25674(m, bi, base.F64_convert_i64_s(aQ))
	a = m.M
	b = m.StepsLeft
	S = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(cq, float64(1.0000000000000002))))
	if S <= 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+l)))
	m.StepsLeft = b - 1
	q = Fn25673(m, bk, base.F64_convert_i64_u(S))
	a = m.M
	b = m.StepsLeft
	aR = base.I64_reinterpret_f64(q)
	af = base.I32_wrap_i64(int64(uint64(aR)>>52)) & 2047
	if uint32(af) <= 1074 {
		goto w
	}
	aN = q
x:
	aO = aN
y:
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	ag = bl + B
	ah = ag - 16
	ct = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ct - base.I64_trunc_sat_f64_s(aO)
	ai = ag - 24
	cu = *(*int64)(unsafe.Add(a, uint32(ai)))
	aS = cu + S
	*(*int64)(unsafe.Add(a, uint32(ai))) = aS
	aj = 1
	ak = ae - aj
	if aj < ak {
		l = l - 4
		B = B - 8
		ae = ak
		aQ = aS
		goto v
	}
b:
	m.StepsLeft = b - 1
	bm = Fn24176(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
h:
	m.G0 = d - -64
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = c + 224
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C < 5 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn21879(m, C<<2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if al == 0 {
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if br != 0 {
		goto z
	}
A:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = al
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bv {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D <= 0 {
		goto e
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+296))
	f = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f < D-1 {
		goto C
	}
	m.StepsLeft = b - 1
	bz = Fn23834(m, c+112, base.F64_mul(cr, base.F64_convert_i32_s(v)))
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = bz
D:
	m.StepsLeft = b - 1
	F = Fn21879(m, 12)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	am = 4
	an = c + am
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	m.StepsLeft = b - 1
	Fn24083(m, an, bD+am, l4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24273(m, F, an, l4)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, c+56)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ao {
		goto E
	}
F:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bK == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn21881(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	I = Fn21879(m, 112)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if I != 0 {
		goto G
	}
H:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+212))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	au = 2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+f<<(uint(au)%32))))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bP+bS<<(uint(au)%32)))) = I
	m.StepsLeft = b - 1
	bT = Fn23840(m, E)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	av = f + 1
	if av != D {
		f = av
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aw <= 0 {
		goto e
	}
	n = 0
	ax = aw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bV {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+212))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+n)))
	ay = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == bY {
		goto J
	}
K:
	m.StepsLeft = b - 1
	o = Fn21879(m, 112)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if o != 0 {
		goto L
	}
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b8+aC<<2))) = o
	L = o
j:
	if L != 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b9 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
f:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+212))
	N = *(*int32)(unsafe.Add(a, uint32(ca+n)))
	if N != 0 {
		goto N
	}
O:
	aD = ax - 1
	if aD != 0 {
		n = n + 4
		ax = aD
		goto I
	}
e:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if ce == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	Fn21881(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
g:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if ch != 0 {
		goto P
	}
k:
	m.G0 = c + 304
	m.StepsLeft = b
	return
n:
	aE = base.F64_neg(l2)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = aE
	O = aE
	v = -1
	goto o
a:
	m.StepsLeft = b
	return
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+240))
	m.StepsLeft = b - 1
	Fn21881(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	base.MemoryFill(m, a3, int32(0), V)
	goto s
t:
	W = 0
	aF = O
	x = W
	y = W
	z = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+x)))
	m.StepsLeft = b - 1
	p = Fn25673(m, a5, aF)
	a = m.M
	b = m.StepsLeft
	if z < w-1 {
		goto R
	}
	P = p
S:
	X = z + 1
	if w != X {
		aF = P
		x = x + 4
		y = y + 8
		z = X
		goto Q
	}
	aJ = P
	goto u
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		goto T
	}
	Q = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(p, float64(1.0000000000000002))))
U:
	*(*int64)(unsafe.Add(a, uint32(a6+y))) = Q
	aG = float64(0)
	aH = base.F64_sub(p, base.F64_convert_i64_s(Q))
	if base.F64_lt(aH, aG) != 0 {
		goto V
	}
	aI = aH
W:
	P = aI
	goto S
T:
	Q = 0
	goto U
V:
	aI = aG
	goto W
w:
	if uint32(af) <= 1021 {
		goto X
	}
	r = base.F64_abs(q)
	s = base.F64_sub(base.F64_add(base.F64_add(r, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), r)
	if base.F64_gt(s, float64(0.5)) != 0 {
		goto Y
	}
	aL = base.F64_add(r, s)
	if base.F64_le(s, float64(-0.5)) == 0 {
		t = aL
		goto l
	}
	t = base.F64_add(aL, float64(1))
l:
	if aR < 0 {
		goto Z
	}
	aM = t
aa:
	aN = aM
	goto x
X:
	aO = base.F64_mul(q, float64(0))
	goto y
Y:
	t = base.F64_add(base.F64_add(r, s), float64(-1))
	goto l
Z:
	aM = base.F64_neg(t)
	goto aa
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	Fn21881(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto A
C:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+240))
	cv = *(*int64)(unsafe.Add(a, uint32(bw+f<<3)))
	m.StepsLeft = b - 1
	bx = Fn23835(m, c+112, cv*base.I64_extend_i32_s(v))
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	E = bx
	goto D
E:
	ap = 0
	G = ap
	aq = ao
	ar = ap
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bH+G)))
	if as != 0 {
		goto ac
	}
	H = aq
ad:
	at = ar + 1
	if at < H {
		G = G + 4
		aq = H
		ar = at
		goto ab
	}
	goto F
ac:
	m.StepsLeft = b - 1
	Fn23071(m, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = bJ
	goto ad
G:
	m.StepsLeft = b - 1
	Fn24094(m, I, E, F, l4)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto H
J:
	if g == 8 {
		goto ae
	}
	h = g << 1
af:
	if h <= 0 {
		L = ay
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn21879(m, h<<2)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if J == 0 {
		L = ay
		goto j
	}
	if g <= 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < az {
		goto ag
	}
	K = az
ah:
	if K < h {
		goto ai
	}
	aA = h
aj:
	aB = aA << 2
	if aB == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, J, b0, aB)
m:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if b1 != 0 {
		goto ak
	}
al:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto K
ae:
	h = 32
	goto af
ag:
	K = g
	goto ah
ai:
	aA = K
	goto aj
ak:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn21881(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto al
L:
	m.StepsLeft = b - 1
	b6 = Fn24095(m, o, bX)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto O
P:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+240))
	m.StepsLeft = b - 1
	Fn21881(m, ci)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto k
	goto k
}
