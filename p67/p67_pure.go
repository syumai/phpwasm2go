package p67

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p61"
	"unsafe"
)

func Fn891(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, z, P, Q, aI, R, S, T, aJ, U, aK, V, aL, W, aM int32
	var aN, X, aO, Y, aP, aQ, e, A, f, g, aR, Z, aa, aS, h, aT int32
	var aU, aV, aW, ab, aX, B, i, j, aY, ac, ad, aZ, k, a0, a1, a2 int32
	var a3, ae, a4, C, l, n, a5, af, ag, a6, o, a7, a8, a9, ba, ah int32
	var bb, bc, ai, bd, p, be, bf, bg, bh, aj, bi, D, bj, q, bk, bl int32
	var bm, bn, ak, bo, bp, bq, br, r, E, al, bs, am, F, an, v, w int32
	var bt, ao, bu, bv, ap, G, aq, H, s, bw, ar, bx, as, by, bz, t int32
	var I, at, bA, au, J, av, x, y, bB, aw, bC, bD, ax, K, ay, L int32
	var u, bE, az, bF, N, aA, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, aB, bW, aC, bX, bY, aD, bZ, b0, b1, b2 int32
	var b3, b4, aE, b5 int32
	var b6, d, aF, O, aG float64
	_, _, _, _, _ = bq, by, bK, bP, b3
	aH = m.G0
	c = aH - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z == 0 {
		goto f
	}
	P = 83
	m.StepsLeft = b - 1
	Q = Fn23705(m, z, P)
	a = m.M
	b = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI == P {
		goto r
	}
	R = 0
s:
	if R == 0 {
		goto t
	}
u:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aK == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aL - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn4697(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	X = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y != 0 {
		goto v
	}
	e = X
w:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn23713(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	Z = g + 16
	if f != 0 {
		goto x
	}
y:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Z))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	h = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, 8844597, 13, aa)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4589(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aV&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn23713(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if i != 0 {
		goto z
	}
A:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ac))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	k = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, 8814930, 11, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4589(m, e, k, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn23713(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn5030(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	af = n + 16
	if l != 0 {
		goto B
	}
C:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l+af))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	o = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, 8817533, 15, ag)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4589(m, e, o, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a9&64 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = ba - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4982(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	b6 = Fn1392(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = b6
	ai = 0
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	p = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, 8823794, 18, ai)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4589(m, e, p, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bg&64 != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4982(m, p)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		D = ai
		goto i
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto D
	}
	D = base.I32_trunc_sat_f64_s(d)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	q = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 8875937, 12, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4589(m, e, q, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bn - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4982(m, q)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	if bp != 0 {
		goto E
	}
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bR != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8654228, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn887(m, bT, 46131952)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn895(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn4588(m, 46101656, l0, 46131952)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b5 + 1
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
f:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bV == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn4697(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	aD = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = aD
	m.StepsLeft = b - 1
	Fn4567(m, aD)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
r:
	R = Q
	goto s
t:
	S = 115
	m.StepsLeft = b - 1
	T = Fn23705(m, z, S)
	a = m.M
	b = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aJ == S {
		goto F
	}
	U = 0
G:
	if U == 0 {
		goto f
	}
	goto u
F:
	U = T
	goto G
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, 46131952)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	e = aQ
	goto w
x:
	base.MemoryCopy(m, Z, A, f)
	goto y
z:
	base.MemoryCopy(m, ac, B, i)
	goto A
B:
	base.MemoryCopy(m, af, C, l)
	goto C
D:
	aF = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aF)), d)
	if base.F64_lt(O, float64(0)) != 0 {
		goto H
	}
	aG = O
I:
	D = base.I32_trunc_sat_f64_u(aG)
	goto i
H:
	aG = base.F64_add(base.F64_ceil(O), aF)
	goto I
E:
	bq = 46101656
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(br)+204))
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	am = *(*int32)(unsafe.Add(a, uint32(E+(al|bs)<<2)))
	if am == -1 {
		goto l
	}
	F = am + E
	an = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if an == r {
		H = F
		goto m
	}
	v = F
	w = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bt != al) != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ao != bu {
		goto n
	}
	m.StepsLeft = b - 1
	bv = Fn23700(m, w+16, r+16, ao)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		H = v
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ap == -1 {
		goto l
	}
	G = ap + E
	aq = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aq != r {
		v = G
		w = aq
		goto J
	}
	H = G
m:
	s = H
K:
	if s == 0 {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bw == 12 {
		goto L
	}
	as = s
M:
	by = 46101656
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(bz)+200))
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	au = *(*int32)(unsafe.Add(a, uint32(I+(at|bA)<<2)))
	if au == -1 {
		goto o
	}
	J = au + I
	av = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if av == t {
		L = J
		goto p
	}
	x = J
	y = av
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bB != at) != 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aw != bC {
		goto q
	}
	m.StepsLeft = b - 1
	bD = Fn23700(m, y+16, t+16, aw)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		L = x
		goto p
	}
q:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ax == -1 {
		goto o
	}
	K = ax + I
	ay = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ay != t {
		x = K
		y = ay
		goto N
	}
	L = K
p:
	u = L
O:
	if u == 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bE == 12 {
		goto P
	}
	N = u
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bG + 1
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+200))
	m.StepsLeft = b - 1
	bK = Fn4588(m, bH, bJ, N)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+204))
	m.StepsLeft = b - 1
	bP = Fn4588(m, bM, bO, as)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
l:
	s = 0
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bx == 0 {
		goto b
	}
	as = ar
	goto M
o:
	u = 0
	goto O
P:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if bF == 0 {
		goto b
	}
	N = az
	goto Q
}
func Fn1833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, k, p, am, x, an, y, v, h, ao, K, L, ap, N, z, aq int32
	var ar, as, at, O, w, au, av, aw, d, P, ax, ay, e, q, az, aA int32
	var aB, aC, Q, aD, aE, R, A, B, C, aF, aG, D, aH, S, aI, aJ int32
	var aK, aL, aM, aN, T, aO, f, aP, aQ, aR, U, aS, V, aT, E, l int32
	var r, n, W, X, aU, o, F, aV, aW, aX, Y, Z, aa, ab, c, aY int32
	var aZ, a0, a1, i, G, ac, ad, a2, j, g, a3, ae, a4, af, ag, a5 int32
	var s, a6, a7, a8, a9, ba, bb, bc, bd, ah, be, ai, bf, bg, bh, bi int32
	var bj, bk, aj, ak, bl, bm, t, H, I, J, bn, bo, bp, bq int32
	var u, br, bs, bt int64
	_, _ = bj, bo
	al = m.G0
	k = al - 32
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if am&8 != 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return
k:
	x = 0
	m.StepsLeft = b - 1
	Fn691(m, 10, p, x, x, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	y = l0 + 48
	v = 0
	h = y
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != p {
		goto n
	}
	if 33554432 <= uint64(u) {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if p != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ay != 0 {
		goto c
	}
	e = d
	q = y
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = R
	B = aE * 24
	C = R + 20
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if S&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto a
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ao == 7 {
		av = *(*int32)(unsafe.Add(a, uint32(h)))
		br = int64(*(*uint32)(unsafe.Add(a, uint32(av)+24)))
		v = v + 1
		h = h + 16
		u = u + br
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 10 {
		goto u
	}
	N = h
	z = K
v:
	switch z {
	case 0:
		O = 8615200
		goto g
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	at = Fn686(m, z)
	a = m.M
	b = m.StepsLeft
	w = at
d:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	m.StepsLeft = b - 1
	Fn697(m, v+1, 8594894, k+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	z = ap
	goto v
g:
	w = O
	goto d
x:
	O = 8660671
	goto g
w:
	w = 8674610
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	w = as + 16
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554432
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8418880, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	c = Fn4559(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4567(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a1
	G = a0 * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto B
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ac == 0 {
		goto h
	}
	if ac != 10 {
		j = i
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a2 != 1 {
		j = i
		goto i
	}
	j = ad + 8
i:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a3 != 0 {
		goto C
	}
D:
	if g != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bj = Fn4603(m, c, j)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
h:
	aj = 24
	i = i + aj
	G = G - aj
	goto A
p:
	e = P
	q = l0 - -64
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	goto a
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aF != 0 {
		goto F
	}
G:
	D = 24
	A = A + D
	B = B - D
	C = C + D
	goto s
F:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		goto c
	}
	goto G
e:
	I = l0 - -64
	J = p - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto I
	}
	if H == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bq + 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bm + (n - bl)
	t = f
	H = ak
	goto e
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK != aL {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&192 != 0 {
		goto f
	}
	T = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO == T {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		t = d
		H = T
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4559(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = 4
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aR << (uint(U) % 32)
	l = aT
	r = aS + V<<(uint(U)%32)
	n = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if W != 10 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if aU != 1 {
		o = l
		goto j
	}
	o = X + 8
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aV != 0 {
		goto M
	}
	Y = F
N:
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	Z = r + 16
	aa = n + 1
O:
	ab = 16
	E = E - ab
	l = l + ab
	r = Z
	n = aa
	goto K
L:
	if W != 0 {
		o = l
		goto j
	}
	Z = r
	aa = n
	goto O
M:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aX
	goto N
B:
	t = c
	H = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
	goto D
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + 1
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	ag = af * 24
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ag + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = bt
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 & -17
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 == 0 {
		goto Q
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bd = Fn4537(m, g+16, bc)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bd
	}
P:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ah
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = (ah | be) << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(ai+bf)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bh+ai))) = ag
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 1
	goto h
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
	goto R
I:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bo = Fn1830(m, t, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	I = I + 16
	J = J - 1
	goto H
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ax, c, i, ay, az, aA, aB, t, K, L, aC, g, N, O, P int32
	var aD, Q, A, aE, aF, aG, aH, R, u, aI, aJ, aK, f, aL, aM, aN int32
	var aO, S, T, aP, aQ, B, aR, aS, aT, l, C, D, U, aU, k, V int32
	var W, X, aV, Y, E, aW, aX, aY, aZ, Z, v, a0, F, a1, a2, n int32
	var e, aa, o, ab, ac, a3, a4, a5, a6, ad, a7, p, a8, a9, ba, bb int32
	var bc, ae, bd, be, bf, af, bg, j, w, ag, ah, bh, q, ai, aj, ak int32
	var bi, al, G, bj, bk, bl, bm, am, x, bn, an, bo, h, bp, bq, br int32
	var r, ao, bs, bt, bu, bv, bw, bx, by, ap, bz, bA, bB, H, bC, aq int32
	var bD, bE, y, ar, bF, as, bG, at, au, bH, d, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, s, av, bQ, bR, I, J, bS, aw, bT int32
	var bU int64
	_ = a9
	z = 0
	ax = m.G0
	c = ax - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	m.StepsLeft = b - 1
	i = Fn1908(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if l3 != 0 {
		goto r
	}
	h = 0
s:
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	if 2 <= uint32(bp) {
		goto t
	}
	r = l0
u:
	ao = l1 + l2
	m.StepsLeft = b - 1
	bs = Fn1915(m, r, c+108, ao, c+104)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(ao) <= uint32(ap) {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	if bz != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap - l1
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8498574, c+16)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
i:
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	if 2 <= uint32(bB) {
		goto w
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bE == 0 {
		d = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ar == 26 {
		goto x
	}
	at = y
	au = ar
y:
	if au&-1008 != 0 {
		d = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, at)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = h
b:
	if d == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5027(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
j:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = az
	bL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = aA
	bM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = aB
	bN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1909(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bP != 10 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if av == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av - 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if aw&65280 == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bT + 1
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	t = Fn4552(m, l3, 8500511, 15)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		j = z
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if K == 10 {
		goto A
	}
	g = t
	N = K
B:
	switch N&255 - 2 {
	case 0, 1:
		goto C
	default:
	case 5:
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O == 10 {
		goto D
	}
	Q = g
	A = O
E:
	switch A {
	case 0:
		R = 8615200
		goto l
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn686(m, A)
	a = m.M
	b = m.StepsLeft
	u = aH
f:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	m.StepsLeft = b - 1
	Fn4523(m, 8596256, c - -64)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	m.StepsLeft = b - 1
	w = Fn4552(m, l3, 8629431, 9)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto I
	}
J:
	h = j
	goto s
k:
	m.StepsLeft = b - 1
	f = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aM == 7 {
		goto K
	}
	S = 0
L:
	T = 0
	m.StepsLeft = b - 1
	Fn4555(m, f, S, T, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if f == 0 {
		j = z
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aQ != 7 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+20))
	l = aS
	C = aT
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if D == 0 {
		goto c
	}
	if D == 10 {
		goto N
	}
	k = l
	V = D
O:
	switch V&255 - 6 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if W == 10 {
		goto R
	}
	Y = k
	E = W
S:
	switch E {
	case 0:
		Z = 8615200
		goto n
	default:
	case 2:
		goto T
	case 3:
		goto U
	case 8:
		goto V
	}
	m.StepsLeft = b - 1
	aZ = Fn686(m, E)
	a = m.M
	b = m.StepsLeft
	v = aZ
g:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l4
	m.StepsLeft = b - 1
	Fn4523(m, 8595975, c+80)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = f
	goto b
C:
	m.StepsLeft = b - 1
	aJ = Fn4737(m, g)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		j = z
		goto e
	}
	goto k
A:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	g = L + 8
	N = aC
	goto B
D:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	A = aD
	goto E
l:
	u = R
	goto f
G:
	R = 8660671
	goto l
F:
	u = 8674610
	goto f
H:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u = aG + 16
	goto f
K:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	S = aO
	goto L
m:
	j = f
	goto e
c:
	l = l + (aR<<1&8 ^ 24)
	C = C - 1
	goto M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != aa {
		goto X
	}
Y:
	if base.B2i32(uint32(aa) <= uint32(o)) == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	p = Fn4781(m, n, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn4600(m, f, p)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bb&64 != 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = bc - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4982(m, p)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
p:
	if e == 0 {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if be&64 != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bf - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	n = a2
	e = 0
	goto o
Q:
	m.StepsLeft = b - 1
	F = Fn4720(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if F != 0 {
		n = F
		e = F
		goto o
	}
	d = f
	goto b
N:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	k = U + 8
	V = aU
	goto O
R:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	E = aV
	goto S
n:
	v = Z
	goto g
U:
	Z = 8660671
	goto n
T:
	v = 8674610
	goto g
V:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	v = aY + 16
	goto g
X:
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o+(n+16)))))
	a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>3)&28)+uint32(_consts[17])))
	if int32(uint32(a3)>>(uint(ac)%32))&ab != 0 {
		o = o + ab
		goto W
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l4
	m.StepsLeft = b - 1
	Fn4525(m, 8599199, c+96)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		d = f
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&64 != 0 {
		d = f
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = f
	goto b
I:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ag == 10 {
		goto aa
	}
	q = w
	ai = ag
ab:
	if ai&255 != 4 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an < 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	goto J
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	q = ah + 8
	ai = bh
	goto ab
ac:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aj == 10 {
		goto ae
	}
	al = q
	G = aj
af:
	switch G {
	case 0:
		am = 8615200
		goto q
	default:
	case 2:
		goto ag
	case 3:
		goto ah
	case 8:
		goto ai
	}
	m.StepsLeft = b - 1
	bm = Fn686(m, G)
	a = m.M
	b = m.StepsLeft
	x = bm
h:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	m.StepsLeft = b - 1
	Fn4523(m, 8595449, c+48)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = j
	goto b
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	al = ak + 8
	G = bi
	goto af
q:
	x = am
	goto h
ah:
	am = 8660671
	goto q
ag:
	x = 8674610
	goto h
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	x = bl + 16
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	m.StepsLeft = b - 1
	Fn4525(m, 8958680, c+32)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = j
	goto b
t:
	m.StepsLeft = b - 1
	bq = Fn1914(m, c+104)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	r = bq
	goto u
v:
	bu = *(*int32)(unsafe.Add(a, _consts[16]))
	if bu == 0 {
		goto aj
	}
ak:
	bx = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bx) <= 1 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = h
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	bv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv - l1
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8498542, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto am
w:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	if aq&65280 == 0 {
		d = h
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	d = h
	goto b
x:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if bF&2 == 0 {
		d = h
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = as
	au = bG
	goto y
z:
	bU = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	m.StepsLeft = b - 1
	Fn5026(m, s)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, aQ, c, aR, aS, ak, al, aT, j, aU, aV, B, aW, aX, aY int32
	var aZ, g, am, R, an, S, p, q, T, a0, a1, ao, ap, aq, C, D int32
	var a2, a3, a4, ar, U, as, V, r, s, W, a5, a6, at, au, av, E int32
	var F, a7, a8, a9, aw, X, ax, Y, t, u, Z, ba, bb, ay, az, aA int32
	var G, H, bc, bd, be, I, aB, aC, aa, v, w, ab, bf, bg, aD, aE int32
	var aF, J, K, bh, bi, bj, aG, L, bk, h, bl, bm, bn, bo, aH, ac int32
	var N, bp, bq, O, x, br, bs, bt, i, l, bu, bv, bw, bx, e, ad int32
	var by, bz, bA, bB, aI, bC, bD, bE, bF, bG, k, aJ, bH, bI, bJ, bK int32
	var P, aK, bL, bM, bN, bO, bP, bQ, bR, bS, y, ae, bT, bU, bV, af int32
	var bW, ag, bX, bY, Q, n, ah, bZ, b0, b1, b2, d, ai, b3, b4, b5 int32
	var b6, aL, b7, aM, b8, b9, aj, ca, cb, z, cc, cd, ce, o int32
	var aN, aO, aP int64
	f = l2
	A = 0
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	if l1 == A {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8540652, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
l:
	ak = 46
	m.StepsLeft = b - 1
	al = Fn23705(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aT == ak {
		goto u
	}
	j = 0
v:
	if j == 0 {
		o = A
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn1404(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		o = A
		goto b
	}
	B = j + 1
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aY = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = aY
x:
	am = 8723841
	R = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == R {
		C = am
		D = R
		goto e
	}
	S = j + 2
	p = am
	q = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto z
	}
	if q == T {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn23599(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn23599(m, T)
	a = m.M
	b = m.StepsLeft
	if a0 == a1 {
		goto m
	}
	C = p
	D = q
e:
	m.StepsLeft = b - 1
	a2 = Fn23599(m, D)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	a4 = Fn23599(m, a3)
	a = m.M
	b = m.StepsLeft
	if a2-a4 == 0 {
		L = 1
		goto f
	}
	ar = 8724401
	U = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as == U {
		E = ar
		F = U
		goto g
	}
	V = j + 2
	r = ar
	s = as
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto B
	}
	if s == W {
		goto n
	}
	m.StepsLeft = b - 1
	a5 = Fn23599(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn23599(m, W)
	a = m.M
	b = m.StepsLeft
	if a5 == a6 {
		goto n
	}
	E = r
	F = s
g:
	m.StepsLeft = b - 1
	a7 = Fn23599(m, F)
	a = m.M
	b = m.StepsLeft
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	a9 = Fn23599(m, a8)
	a = m.M
	b = m.StepsLeft
	if a7-a9 == 0 {
		L = 2
		goto f
	}
	aw = 8723817
	X = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax == X {
		G = aw
		H = X
		goto h
	}
	Y = j + 2
	t = aw
	u = ax
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z == 0 {
		goto D
	}
	if u == Z {
		goto o
	}
	m.StepsLeft = b - 1
	ba = Fn23599(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn23599(m, Z)
	a = m.M
	b = m.StepsLeft
	if ba == bb {
		goto o
	}
	G = t
	H = u
h:
	m.StepsLeft = b - 1
	bc = Fn23599(m, H)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	be = Fn23599(m, bd)
	a = m.M
	b = m.StepsLeft
	if bc-be == 0 {
		L = 3
		goto f
	}
	I = 0
	aB = 8724377
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aC == I {
		J = aB
		K = I
		goto i
	}
	aa = j + 2
	v = aB
	w = aC
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ab == 0 {
		goto F
	}
	if w == ab {
		goto p
	}
	m.StepsLeft = b - 1
	bf = Fn23599(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn23599(m, ab)
	a = m.M
	b = m.StepsLeft
	if bf == bg {
		goto p
	}
	J = v
	K = w
i:
	m.StepsLeft = b - 1
	bh = Fn23599(m, K)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	m.StepsLeft = b - 1
	bj = Fn23599(m, bi)
	a = m.M
	b = m.StepsLeft
	if bh-bj != 0 {
		goto G
	}
	aG = 4
H:
	L = aG
f:
	if l1 != 0 {
		goto I
	}
	h = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(f)
	if f != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bn = Fn5039(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aH = bn
L:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	switch L - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aj != 0 {
		goto R
	}
	if f == 0 {
		goto q
	}
S:
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	j = al
	goto v
w:
	m.StepsLeft = b - 1
	aW = Fn4980(m, 144)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = aW
	goto x
T:
	C = ap
	D = R
	goto e
z:
	C = p
	D = q
	goto e
m:
	ao = 1
	ap = p + ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aq != 0 {
		S = S + ao
		p = ap
		q = aq
		goto y
	}
	goto T
U:
	E = au
	F = U
	goto g
B:
	E = r
	F = s
	goto g
n:
	at = 1
	au = r + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if av != 0 {
		V = V + at
		r = au
		s = av
		goto A
	}
	goto U
V:
	G = az
	H = X
	goto h
D:
	G = t
	H = u
	goto h
o:
	ay = 1
	az = t + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aA != 0 {
		Y = Y + ay
		t = az
		u = aA
		goto C
	}
	goto V
W:
	J = aE
	K = I
	goto i
F:
	J = v
	K = w
	goto i
p:
	aD = 1
	aE = v + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aF != 0 {
		aa = aa + aD
		v = aE
		w = aF
		goto E
	}
	goto W
G:
	aG = I
	goto H
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bk
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn5061(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aH = bl
	goto L
r:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	cd = Fn1403(m, 9685556, g, f, 1, cc)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	o = cd
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	goto r
s:
	if f != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	b1 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = b1
Y:
	if n != 0 {
		goto Z
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	z = d
	goto c
k:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	Q = aK
	n = ag
	ah = bX | bY<<1&2
	goto s
t:
	ag = 0
	goto k
aa:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = aO
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	z = e
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if h != 0 {
		goto ab
	}
ac:
	if f != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bR = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = bR
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae != 0 {
		goto af
	}
	af = 0
	m.StepsLeft = b - 1
	Fn1973(m, y, af, af, af, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto r
	}
	goto Q
O:
	if h == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1965(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1966(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1972(m, h, c+19, 8397816, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1972(m, h, c+18, 8422933, 19)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aK) <= 3 {
		goto ai
	}
	if P != 0 {
		ag = P
		goto k
	}
	m.StepsLeft = b - 1
	bM = Fn5039(m, 9059067)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	ag = bM
	goto k
N:
	if f != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bF = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = bF
ak:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 641
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 642
	*(*int32)(unsafe.Add(a, uint32(k))) = 643
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = aN
	z = k
	goto c
M:
	N = 0
	if h == N {
		i = N
		l = ac
		goto d
	}
	m.StepsLeft = b - 1
	Fn1965(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1966(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(x) <= 3 {
		goto al
	}
	if O != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bs = Fn5039(m, 9059067)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	i = bs
	l = x
d:
	if f != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bw = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = bw
ao:
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bA = Fn5040(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = bA
aq:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = e
	goto c
al:
	if O == 0 {
		i = N
		l = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, O)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = N
	l = x
	goto d
am:
	i = O
	l = x
	goto d
an:
	m.StepsLeft = b - 1
	bu = Fn4980(m, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
	goto ao
ap:
	m.StepsLeft = b - 1
	by = Fn5041(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = by
	goto aq
aj:
	m.StepsLeft = b - 1
	bD = Fn4980(m, 28)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = bD
	goto ak
ah:
	aJ = 0
	Q = aJ
	n = ac
	ah = aJ
	goto s
ai:
	if P == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4982(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto t
ab:
	m.StepsLeft = b - 1
	Fn1965(m, h, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	bP = Fn4980(m, 44)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = bP
	goto ae
af:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1973(m, y, ae, bT, 1, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, ae)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ag
X:
	m.StepsLeft = b - 1
	bZ = Fn4980(m, 48)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = bZ
	goto Y
ar:
	m.StepsLeft = b - 1
	Fn4982(m, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	if f != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
Z:
	if uint32(Q) < 4 {
		goto ar
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	if f != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	b5 = Fn5040(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aL = b5
au:
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	m.StepsLeft = b - 1
	Fn4982(m, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = d
	goto c
at:
	m.StepsLeft = b - 1
	b3 = Fn5041(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aL = b3
	goto au
as:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto j
q:
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = 0
	goto b
av:
	m.StepsLeft = b - 1
	Fn4982(m, aj)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto q
R:
	if f == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn23726(m, aj)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn1975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, au, av, bh, bi, bj, bk, bl, bm, bn, G, H, I, J, K, L int32
	var N, s, t, u, v, w, x, y, k, p, z, l, q, n, A, r int32
	var aw, ax, ay, bo, bp, O, B, az, bq, br, bs, aA, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, P, ak, al, Q, aH, c, d, e, g, f, h int32
	var i, am, bt, bu, bv, j, bw, bx, by, aI, an, bz, bA, bB, aJ, aK int32
	var aL, R, S, C, ao, bC, aM, bD, aN, aO, bE, bF, bG, bH, aP, ap int32
	var bI, bJ, bK, D, T, U, aq, aQ, aR, aS, bL, bM, bN, aT, ar, bO int32
	var bP, bQ, o, E, V, bR, bS, bT, as, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, at, a9, ba, bb, bc, bd, be, bf int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, bg int32
	F = 0
	if base.B2i32(l1 == F)|base.B2i32(l2 == F) == F {
		goto p
	}
	bg = F
q:
	m.StepsLeft = b
	return bg
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = au & 1
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = bi
	H = bh
	I = bl
	J = bm
	K = bk
	L = bj
	N = bn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = s
	z = v
	l = t
	q = w
	n = y
	A = u
	r = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		ah = s
		ai = t
		aj = u
		P = v
		ak = w
		al = x
		Q = y
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	if base.B2i32(ax == ay)|base.B2i32(r == ay) != 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(n+aw))))
	if bo != bp {
		goto s
	}
	O = n + 1
	if uint32(O) < uint32(ax) {
		goto t
	}
	if uint32(l) < uint32(O) {
		Z = p
		aa = z
		ab = l
		ac = q
		ad = n
		ae = A
		af = r
		ag = 2
		goto a
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = p + B
	if B != O {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = 0
	aB = az
	aC = aA
	aD = l + (n ^ -1)
	aE = bs
	aF = aA
w:
	aG = 1
	p = aB
	z = aC
	l = aD
	q = q + aG
	n = aF
	A = aE
	r = r - aG
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	bg = ag
	goto q
b:
	Z = W
	aa = g
	ab = X
	ac = f
	ad = i
	ae = Y
	af = h
	ag = 2
	goto a
x:
	Z = be
	aa = g
	ab = 0
	ac = f
	ad = i
	ae = bf
	af = h
	ag = 2
	goto a
h:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	at = 1
	a9 = e - at
	ba = d - at
	bb = c + at
	if am == 0 {
		goto z
	}
	bc = 1
	bd = 0
	G = bb
	H = ba
	I = a9
	J = bd
	K = f + bc
	L = h - bc
	N = bd
	goto c
i:
	am = base.B2i32(uint32(i) <= uint32(g))
	if am == 0 {
		goto A
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = bv
B:
	if base.B2i32(j != 32)&base.B2i32(j != 9)|(k|av) == 0 {
		goto C
	}
	if au&2 != 0 {
		goto D
	}
E:
	if base.B2i32(64 < uint32(j-62))&base.B2i32(28 <= uint32(j-33)) != 0 {
		goto j
	}
	if 1 < uint32(e) {
		D = c
		T = d
		U = e
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF == 0 {
		D = c
		T = d
		U = e
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bG+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bH = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	aP = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = ap + aP
	T = d + (bJ ^ -1)
	U = bK
k:
	if T == 0 {
		be = D
		bf = U
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
	aq = 1
	aQ = U - aq
	aR = T - aq
	aS = D + aq
	if uint32(i) <= uint32(g) {
		aZ = aS
		a0 = aR
		a1 = aQ
		a2 = k
		goto l
	}
	a5 = aS
	a6 = aR
	a7 = aQ
	a8 = k
H:
	s = a5
	t = a6
	u = a7
	v = g + 1
	w = f
	x = h
	y = i
	k = a8
	goto d
f:
	if base.B2i32(uint32(P) < uint32(Q))|al != 0 {
		c = ah
		d = ai
		e = aj
		g = P
		f = ak
		h = al
		i = Q
		goto i
	}
	aH = 0
	Z = ah
	aa = P
	ab = ai
	ac = ak
	ad = Q
	ae = aj
	af = aH
	ag = aH
	goto a
I:
	ah = p
	ai = l
	aj = A
	P = z
	ak = q
	al = r
	Q = n
	goto f
g:
	goto I
s:
	c = p
	d = l
	e = A
	g = z
	f = q
	h = r
	i = n
	goto i
t:
	aB = p
	aC = z
	aD = l
	aE = A
	aF = O
	goto w
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+B))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(br)
	B = B + 1
	goto u
e:
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt+g))))
	j = bu
	goto B
C:
	if 1 < uint32(e) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bx+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	by = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	aI = c + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = an + aI
	H = d + (bA ^ -1)
	I = bB
	J = g
	K = f
	L = h
	N = i
	goto c
m:
	if d == 0 {
		be = c
		bf = e
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto e
	}
	aK = 1
	aL = 0
	R = aL
	S = aL
	C = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h-aK != S {
		goto M
	}
N:
	if C != 0 {
		s = c
		t = d
		u = e
		v = g
		w = f
		x = h
		y = i
		k = C
		goto d
	}
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI, bz, an)
	goto K
n:
	R = aN
	S = S + 1
	C = aO
	goto L
O:
	if base.B2i32(ao != 32)&base.B2i32(ao != 9)|R != 0 {
		goto e
	}
	aN = 0
	aO = C + 1
	goto n
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aJ+R))))
	if ao != bC {
		goto O
	}
	aM = R + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) < uint32(bD) {
		aN = aM
		aO = C
		goto n
	}
	goto N
l:
	a3 = 1
	a4 = 0
	s = aZ
	t = a0
	u = a1
	v = a4
	w = f + a3
	x = h - a3
	y = a4
	k = a2
	goto d
j:
	if 3 < uint32(e) {
		o = c
		E = d
		V = e
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bL == 0 {
		o = c
		E = d
		V = e
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bM+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bN = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bN)
	aT = c + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = ar + aT
	E = d + (bP ^ -1)
	V = bQ
o:
	if uint32(E) < 3 {
		W = o
		X = E
		Y = V
		goto b
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bT)
	as = 3
	aU = V - as
	aV = E - as
	aW = o + as
	aX = 0
	aY = k - base.B2i32(k != aX)
	if am == aX {
		a5 = aW
		a6 = aV
		a7 = aU
		a8 = aY
		goto H
	}
	aZ = aW
	a0 = aV
	a1 = aU
	a2 = aY
	goto l
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bE) <= uint32(e) {
		goto j
	}
	goto E
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aP, bI, ap)
	goto G
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aT, bO, ar)
	goto Q
z:
	G = bb
	H = ba
	I = a9
	J = g + 1
	K = f
	L = h
	N = i
	goto c
}
func Fn2856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b7, e, b8, aN, b9, w, ca, cb, aO, aP, cc, aQ, aR, aS, aT int32
	var cd, d, s, ce, x, aU, cf, cg, c, aV, aW, aX, q, aY, aZ, a0 int32
	var y, z, A, B, ch, ci, a1, a2, C, cj, ck, f, D, a3, cl, a4 int32
	var a5, a6, E, F, G, H, cm, cn, a7, a8, I, co, cp, g, J, a9 int32
	var cq, ba, bb, bc, K, L, N, O, cr, cs, bd, be, P, ct, cu, h int32
	var Q, bf, cv, bg, bh, bi, R, S, T, U, cw, cx, bj, bk, V, cy int32
	var cz, i, W, bl, cA, bm, bn, bo, X, Y, Z, aa, cB, cC, bp, bq int32
	var ab, cD, cE, j, ac, br, cF, bs, bt, bu, ad, ae, af, ag, cG, cH int32
	var bv, bw, ah, cI, cJ, k, ai, bx, cK, by, bz, bA, aj, ak, al, am int32
	var cL, cM, bB, bC, an, cN, cO, l, ao, bD, cP, bE, bF, bG, ap, aq int32
	var ar, as, cQ, cR, bH, bI, at, cS, cT, n, au, bJ, cU, bK, bL, bM int32
	var av, aw, ax, ay, cV, cW, bN, bO, az, cX, cY, o, bP, bQ, cZ, bR int32
	var bS, bT, aA, aB, aC, aD, c0, c1, bU, bV, aE, c2, c3, c4, c5, c6 int32
	var bW, r, c7, bX, bY, bZ, aF, aG, aH, aI, c8, c9, b0, b1, aJ, da int32
	var db, dc, dd, de, df, t, dg, dh, p, di, dj, dk, dl, dm, dn, do int32
	var aK, dp, b2, dq, dr, u, b3, ds, dt, aL, aM, du, b4, dv, dw, dx int32
	var dy, b5, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM int64
	var b6 float64
	_, _ = dF, dJ
	v = 0
	b7 = m.G0
	e = b7 - 16
	m.G0 = e
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b8 != 2 {
		goto A
	}
	w = l0 - -64
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ca == 6 {
		goto B
	}
	aO = 2
	m.StepsLeft = b - 1
	aP = Fn708(m, w, aO)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aP != 0 {
		d = aP
		goto f
	}
	aQ = w
	aR = aO
	aS = 4
	aT = 9
C:
	m.StepsLeft = b - 1
	Fn691(m, aT, aR, 0, aS, aQ)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ce == 0 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	cf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if aU&65280 == 0 {
		c = e
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cg + 1
	c = e
g:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+176))
	q = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if aV == q {
		goto E
	}
	f = aV
	D = aW
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+216))
	cl = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if cl == f {
		goto G
	}
	g = f
	J = D
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+220))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if cq == g {
		goto I
	}
	h = g
	Q = J
J:
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+180))
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if cv == h {
		goto K
	}
	i = h
	W = Q
L:
	bl = *(*int32)(unsafe.Add(a, uint32(W)+120))
	cA = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if cA == i {
		goto M
	}
	j = i
	ac = W
N:
	br = *(*int32)(unsafe.Add(a, uint32(ac)+184))
	cF = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cF == j {
		goto O
	}
	k = j
	ai = ac
P:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if cK == k {
		goto Q
	}
	l = k
	ao = ai
R:
	bD = *(*int32)(unsafe.Add(a, uint32(ao)+212))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if cP == l {
		goto S
	}
	n = l
	au = ao
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+172))
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if cU == n {
		goto U
	}
	o = n
	bP = au
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+248))
	cZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if o != cZ {
		goto h
	}
	bR = 16
	bS = d + bR
	bT = bQ + bR
	if bS == bT {
		goto W
	}
	aA = bS
	aB = bT
	aC = o
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto Y
	}
	aD = 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[19]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[19]))))
	if bU == bV {
		aA = aA + aD
		aB = aB + aD
		aC = aC - aD
		goto X
	}
	aE = bU - bV
i:
	if aE != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4713(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
b:
	if c == e {
		goto Z
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
A:
	aN = 2
	m.StepsLeft = b - 1
	Fn690(m, aN, aN)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 == 0 {
		aQ = v
		aR = v
		aS = v
		aT = 1
		goto C
	}
a:
	m.StepsLeft = b
	return
B:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	d = cb
	goto f
D:
	c = s + 8
	goto g
k:
	m.StepsLeft = b - 1
	Fn4715(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aa:
	df = m.G0
	t = df - 16
	m.G0 = t
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dg - 1 {
	case 0:
		goto ab
	default:
	case 4:
		goto ac
	case 6:
		goto ad
	case 7:
		goto e
	case 9:
		goto ae
	}
l:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dx
	dM = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dM
	m.StepsLeft = b - 1
	Fn739(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, b5)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	m.StepsLeft = b - 1
	dF = Fn4590(m, dB, dE, t)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
e:
	m.G0 = t + 16
	goto b
af:
	m.StepsLeft = b - 1
	Fn4721(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn4712(m, c)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn4710(m, c)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
E:
	aY = 16
	aZ = d + aY
	a0 = aX + aY
	if aZ == a0 {
		goto ag
	}
	y = aZ
	z = a0
	A = q
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto ai
	}
	B = 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[19]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[19]))))
	if a1 == a2 {
		y = y + B
		z = z + B
		A = A - B
		goto ah
	}
	C = a1 - a2
o:
	if C == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = ck
	D = cj
	goto F
ag:
	C = 0
	goto o
ai:
	C = base.B2i32(uint32(q) < uint32(q)) - base.B2i32(uint32(q) < uint32(q))
	goto o
G:
	a4 = 16
	a5 = d + a4
	a6 = a3 + a4
	if a5 == a6 {
		goto aj
	}
	E = a5
	F = a6
	G = f
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto al
	}
	H = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[19]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[19]))))
	if a7 == a8 {
		E = E + H
		F = F + H
		G = G - H
		goto ak
	}
	I = a7 - a8
p:
	if I == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = cp
	J = co
	goto H
aj:
	I = 0
	goto p
al:
	I = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto p
I:
	ba = 16
	bb = d + ba
	bc = a9 + ba
	if bb == bc {
		goto am
	}
	K = bb
	L = bc
	N = g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto ao
	}
	O = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[19]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[19]))))
	if bd == be {
		K = K + O
		L = L + O
		N = N - O
		goto an
	}
	P = bd - be
q:
	if P == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, _consts[12]))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = cu
	Q = ct
	goto J
am:
	P = 0
	goto q
ao:
	P = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto q
K:
	bg = 16
	bh = d + bg
	bi = bf + bg
	if bh == bi {
		goto ap
	}
	R = bh
	S = bi
	T = h
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto ar
	}
	U = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[19]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[19]))))
	if bj == bk {
		R = R + U
		S = S + U
		T = T - U
		goto aq
	}
	V = bj - bk
r:
	if V == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = cz
	W = cy
	goto L
ap:
	V = 0
	goto r
ar:
	V = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto r
h:
	if c == e {
		goto as
	}
at:
	c6 = *(*int32)(unsafe.Add(a, _consts[12]))
	bW = *(*int32)(unsafe.Add(a, uint32(c6)+188))
	r = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != c7 {
		goto s
	}
	bX = 16
	bY = d + bX
	bZ = bW + bX
	if bY == bZ {
		goto au
	}
	aF = bY
	aG = bZ
	aH = r
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto aw
	}
	aI = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[19]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[19]))))
	if b0 == b1 {
		aF = aF + aI
		aG = aG + aI
		aH = aH - aI
		goto av
	}
	aJ = b0 - b1
t:
	if aJ != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4525(m, 8686167, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
ax:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c3 == 6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4716(m, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
M:
	bm = 16
	bn = d + bm
	bo = bl + bm
	if bn == bo {
		goto ay
	}
	X = bn
	Y = bo
	Z = i
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto aA
	}
	aa = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[19]))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[19]))))
	if bp == bq {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto az
	}
	ab = bp - bq
u:
	if ab == 0 {
		goto ax
	}
	cD = *(*int32)(unsafe.Add(a, _consts[12]))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = cE
	ac = cD
	goto N
ay:
	ab = 0
	goto u
aA:
	ab = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto u
O:
	bs = 16
	bt = d + bs
	bu = br + bs
	if bt == bu {
		goto aB
	}
	ad = bt
	ae = bu
	af = j
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto aD
	}
	ag = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[19]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[19]))))
	if bv == bw {
		ad = ad + ag
		ae = ae + ag
		af = af - ag
		goto aC
	}
	ah = bv - bw
v:
	if ah == 0 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = cJ
	ai = cI
	goto P
aB:
	ah = 0
	goto v
aD:
	ah = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto v
Q:
	by = 16
	bz = d + by
	bA = bx + by
	if bz == bA {
		goto aE
	}
	aj = bz
	ak = bA
	al = k
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto aG
	}
	am = 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[19]))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[19]))))
	if bB == bC {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto aF
	}
	an = bB - bC
w:
	if an == 0 {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = cO
	ao = cN
	goto R
aE:
	an = 0
	goto w
aG:
	an = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto w
S:
	bE = 16
	bF = d + bE
	bG = bD + bE
	if bF == bG {
		goto aH
	}
	ap = bF
	aq = bG
	ar = l
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aJ
	}
	as = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[19]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[19]))))
	if bH == bI {
		ap = ap + as
		aq = aq + as
		ar = ar - as
		goto aI
	}
	at = bH - bI
x:
	if at == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, _consts[12]))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = cT
	au = cS
	goto T
aH:
	at = 0
	goto x
aJ:
	at = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto x
U:
	bK = 16
	bL = d + bK
	bM = bJ + bK
	if bL == bM {
		goto aK
	}
	av = bL
	aw = bM
	ax = n
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto aM
	}
	ay = 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[19]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[19]))))
	if bN == bO {
		av = av + ay
		aw = aw + ay
		ax = ax - ay
		goto aL
	}
	az = bN - bO
y:
	if az == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, _consts[12]))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = cY
	bP = cX
	goto V
aK:
	az = 0
	goto y
aM:
	az = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto y
W:
	aE = 0
	goto i
Y:
	aE = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto i
as:
	m.StepsLeft = b - 1
	Fn4698(m, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto at
s:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8686315, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
au:
	aJ = 0
	goto t
aw:
	aJ = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto t
ac:
	b6 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(b6, b6) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4714(m, 8)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto l
ae:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b3 == 1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b3 - 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	du = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if b4&65280 == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = dv + 1
	goto d
ab:
	m.StepsLeft = b - 1
	Fn739(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto e
ad:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	p = Fn4644(m, dh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dj&64 != 0 {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm != p {
		goto aP
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = do - 1
	aK = p
z:
	dp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	b2 = Fn4413(m, dp)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	goto e
aO:
	m.StepsLeft = b - 1
	dk = Fn4584(m, p)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aK = dk
	goto z
aP:
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aK = p
	goto z
aN:
	dL = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(c))) = dL
	m.StepsLeft = b - 1
	Fn5026(m, u)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	dJ = Fn794(m, dI, e)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, g, L, aw, B, ax, ay, N, O, az, h, z, C, D int32
	var P, aA, Q, aB, R, E, aC, aD, S, aE, aF, T, U, V, W, i int32
	var j, k, l, aG, n, X, aH, F, G, Y, Z, aa, ab, aI, H, ac int32
	var o, p, aJ, aK, aL, aM, aN, ad, ae, aO, q, aP, aQ, r, aR, aS int32
	var aT, aU, aV, af, aW, ag, ah, s, aX, aY, aZ, t, a0, a1, a2, a3 int32
	var ai, a4, aj, a5, u, a6, a7, v, a8, ak, al, a9, ba, bb, am, bc int32
	var an, bd, w, be, bf, bg, bh, bi, I, f, x, bj, bk, bl, ao, bm int32
	var ap, bn, bo, aq, bp, y, bq, br, ar, bs, bt, bu, bv int32
	var J, bw, as, K, A float64
	var at, au, av int64
	_ = aS
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-7) <= 4294967289 {
		goto t
	}
	B = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto u
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn708(m, B, N)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if O != 0 {
		h = O
		goto k
	}
	i = B
	j = 4
	k = 9
	l = N
c:
	m.StepsLeft = b - 1
	Fn691(m, k, l, 0, j, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H != 0 {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aN&16 != 0 {
		q = 0
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[21]))
	if ad != 0 {
		q = ad
		goto f
	}
	m.StepsLeft = b - 1
	ae = Fn3214(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ae
	q = ae
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aP&1 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	r = Fn3168(m, h+16, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r + 16
	m.StepsLeft = b - 1
	aS = Fn4496(m, e+-20, 0, 8512329, e+-48)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aU&64 != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	af = aV - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, r)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	ag = 0
	if base.F64_lt(A, float64(0))|base.F64_ge(A, float64(1.844674407370955e+13)) == ag {
		goto w
	}
	ah = ag
x:
	if o == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aX != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4699(m, s+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
m:
	if p == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a0 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4699(m, t+8)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 6
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a3
n:
	ai = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	u = Fn837(m, h+ai, a4, 8, int32(uint32(aj)>>1)&2|aj<<3&ai, a5, ah, q, e+-32, e+-24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3102(m, q)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn1662(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ak != 0 {
		goto A
	}
	al = 8532440
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8971340, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ba&64 != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	am = bb - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4982(m, v)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if an != 0 {
		goto C
	}
D:
	if u == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if y == 0 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bq&64 != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = br - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4982(m, y)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+64)))
	bv = bu | 16
	*(*uint16)(unsafe.Add(a, uint32(u)+64)) = uint16(bv)
	goto e
o:
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	H = Y
	ac = ab
	o = Z
	p = aa
	A = base.F64_convert_i32_s(aI)
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Y = d
	Z = F
	aa = G
	ab = l1 + 8
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	X = l1 + 8
	if R != 0 {
		Y = n
		Z = z
		aa = C
		ab = X
		goto o
	}
	if uint64(base.I64_reinterpret_f64(K)&9223372036854775807) < 9218868437227405312 {
		H = n
		ac = X
		o = z
		p = C
		A = K
		goto l
	}
	m.StepsLeft = b - 1
	Fn698(m, 4, 8663366, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
t:
	L = 1
	m.StepsLeft = b - 1
	Fn690(m, L, 6)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		i = d
		j = d
		k = L
		l = d
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	if g == 1 {
		F = d
		G = d
		goto j
	}
	z = l0 - -64
	if uint32(g) < 3 {
		F = z
		G = d
		goto j
	}
	C = l0 + 80
	if g == 3 {
		F = z
		G = C
		goto j
	}
	D = l0 + 96
	P = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aA - P {
	case 0:
		R = P
		K = float64(0)
		goto p
	default:
	case 4:
		goto F
	}
	Q = 4
	m.StepsLeft = b - 1
	J = Fn718(m, D, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		as = J
		goto q
	}
	i = D
	j = 21
	k = 9
	l = Q
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	h = ay
	goto k
p:
	if uint32(g) < 5 {
		n = d
		goto d
	}
	E = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 4 {
		goto G
	}
	S = 5
	m.StepsLeft = b - 1
	aE = Fn715(m, E, e+-28, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto r
	}
	i = E
	j = d
	k = 9
	l = S
	goto c
q:
	R = 0
	K = as
	goto p
F:
	bw = *(*float64)(unsafe.Add(a, uint32(D)))
	as = bw
	goto q
r:
	T = 6
	if g != T {
		n = d
		goto d
	}
	U = l0 + 128
	V = 9
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if W == V {
		goto H
	}
	if W == 1 {
		n = d
		goto d
	}
	i = U
	j = 15
	k = V
	l = T
	goto c
G:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aD
	goto r
H:
	n = U
	goto d
v:
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aL = Fn101(m, H, 8421123, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = aL
	goto f
w:
	at = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+06)))
	au = 1000000
	av = base.I64_div_u_s(at, au)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at - av*au
	ah = e + -16
	goto x
y:
	m.StepsLeft = b - 1
	Fn797(m, s, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto m
z:
	m.StepsLeft = b - 1
	Fn799(m, t)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto n
A:
	al = ak + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn4982(m, an)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
E:
	if o == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if be != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4699(m, w+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 4
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bi
s:
	I = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(p == I)|base.B2i32(f == I) == I {
		goto J
	}
	if f == 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bn&64 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	goto e
I:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn797(m, w, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto s
J:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bj != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4699(m, x+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ao
	bm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bm&64 != 0 {
		goto L
	}
	ap = 262
M:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ap
	goto b
K:
	m.StepsLeft = b - 1
	Fn800(m, x, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
L:
	ap = 6
	goto M
}
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, c, d, ax, s, ay, t, az, aA, E, F, G, aB, aC, u int32
	var H, aD, aE, I, aF, aG, aH, J, K, h, aI, v, n, i, aJ, aK int32
	var L, aL, aM, N, w, O, aN, P, j, Q, R, S, T, U, V, W int32
	var X, Y, aO, aP, Z, x, aa, ab, y, aQ, aR, ac, aS, z, aT, o int32
	var aU, aV, ad, aW, ae, aX, af, aY, aZ, a0, a1, k, A, a2, p, a3 int32
	var a4, ag, a5, ah, a6, ai, a7, a8, a9, ba, bb, bc, aj, bd, be, bf int32
	var q, ak, l, al, bg, am, bh, an, bi, bj, ao, B, bk, bl, bm, e int32
	var C, bn, bo, bp, ap, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, f, bE, aq, bF, ar, bG, as, bH, at, au, bI, bJ, D int32
	var bK, av, r int32
	var bL int64
	_, _, _, _, _ = bm, br, bt, bx, bz
	aw = m.G0
	g = aw - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay != 0 {
		goto m
	}
	t = 536870912
n:
	if s&(t|2048) == 0 {
		goto g
	}
	if s&2048 != 0 {
		goto o
	}
	E = s
p:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = 0
	if F|base.B2i32(E&t == G) == G {
		goto q
	}
	u = F
r:
	if u == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto s
	}
	I = H
t:
	if I&255 != 0 {
		q = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	q = g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B&134479872 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
c:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bC != 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bD == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = bE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar == 26 {
		goto y
	}
	at = f
	au = ar
z:
	if au&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, at)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	bJ = *(*int32)(unsafe.Add(a, _consts[16]))
	if bJ != 0 {
		goto A
	}
	r = l1 + 28
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF == 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 != 0 {
		goto C
	}
	k = g
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if a2&260 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p == 0 {
		goto e
	}
	if p&1 != 0 {
		goto E
	}
	ag = p
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a5 == 1 {
		goto G
	}
	ah = 46006452
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ag + a6<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a7 == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn159(m, c, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	if bb == c {
		goto I
	}
J:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if be == 1 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[26])) = l0
	q = k
	goto h
m:
	t = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn3298(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
		E = aA
		goto p
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aC
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	I = aE
	goto t
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG != 0 {
		goto M
	}
	J = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	K = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aI) < uint32(h) {
		goto O
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aP&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + h*28
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(h) < uint32(Z) {
		goto P
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 != 0 {
		goto R
	}
	ac = y
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if aT&260 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if o == 0 {
		goto f
	}
	if o&1 != 0 {
		goto T
	}
	ad = o
U:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aW == 1 {
		goto V
	}
	ae = 46006452
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ad + aX<<2
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn159(m, c, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	r = aS | 1
	goto d
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aH
	goto N
O:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aJ&1 == 0 {
		goto X
	}
Y:
	L = v << 4
	aL = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+60))
	N = aL + aM
	if i == N {
		goto Z
	}
	j = c + L
	Q = 0
	R = i - v
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = j + (N-i)<<4
	T = 40
	U = j + T
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S+T))) = V
	W = 32
	bL = *(*int64)(unsafe.Add(a, uint32(j+W)))
	*(*int64)(unsafe.Add(a, uint32(S+W))) = bL
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	X = Q | V
	Y = R + 1
	if Y != 0 {
		j = j - 16
		Q = X
		R = Y
		goto aa
	}
	if X&65280 == 0 {
		goto j
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 524288
j:
	goto i
X:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + i*28
	goto Y
Z:
	w = c + L + 41
	O = i - v
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aN != 0 {
		goto ab
	}
	P = O + 1
	if P != 0 {
		w = w - 16
		O = P
		goto ac
	}
	goto j
P:
	x = h<<4 + c + 56
	aa = h - Z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ab = aa + 1
	if ab != 0 {
		x = x + 16
		aa = ab
		goto ad
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y)))
	ac = aR
	goto S
T:
	aU = *(*int32)(unsafe.Add(a, _consts[29]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+o)))
	ad = aV
	goto U
V:
	ae = 46006456
	goto W
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + a1
	goto D
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[29]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+p)))
	ag = a4
	goto F
G:
	ah = 46006456
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	if bc != 0 {
		goto ae
	}
	aj = k
af:
	m.StepsLeft = b - 1
	Fn163(m, c, aj)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto J
ae:
	aj = 0
	goto af
K:
	m.StepsLeft = b - 1
	Fn3330(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
u:
	l = c + 48
	al = ak
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bg == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bh - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4697(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	ao = al - 1
	if ao != 0 {
		l = l + 16
		al = ao
		goto ag
	}
	goto v
w:
	if B&134217728 != 0 {
		goto ah
	}
ai:
	if B&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	goto c
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3338(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ai
aj:
	bm = 46101800
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[25])) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, _consts[31])) = bo
	*(*int32)(unsafe.Add(a, _consts[30])) = C
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = bp - e
	if ap == 16384 {
		goto ak
	}
	bv = *(*int32)(unsafe.Add(a, _consts[32]))
	if 31 < uint32(bv) {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	if ap == bw {
		bx = 46102908
		by = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = by
		*(*int32)(unsafe.Add(a, _consts[34])) = e
		bz = 46102912
		bA = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, _consts[32])) = bA + 1
		goto c
	}
l:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
ak:
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	if 31 < uint32(bq) {
		goto l
	}
	br = 46102916
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	*(*int32)(unsafe.Add(a, _consts[36])) = e
	bt = 46102920
	bu = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bu + 1
	goto c
x:
	m.StepsLeft = b - 1
	Fn4697(m, f)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bG&2 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = as
	au = bH
	goto z
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if bK == 149 {
		r = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = D
	av = 46102176
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	r = av
	goto d
}
func Fn5068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a5, c, a6, i, Y, j, a7, k, a8, a9, Z, ba, aa, ab, ac int32
	var bb, l, ad, n, bc, o, bd, be, ae, bf, af, ag, ah, bg, p, ai int32
	var q, bh, r, bi, bj, aj, bk, ak, al, am, an, bl, bm, bn, bo, bp int32
	var ao, s, ap, d, t, aq, ar, bq, u, br, bs, e, as, v, at, au int32
	var bt, w, f, x, av, y, bu, z, bv, bw, aw, bx, ax, ay, az, by int32
	var A, bz, B, bA, C, bB, bC, bD, aA, D, bE, bF, E, aB, aC, bG int32
	var bH, F, aD, G, bI, H, bJ, bK, aE, bL, aF, aG, aH, aI, bM, bN int32
	var bO, I, bP, J, bQ, K, bR, bS, bT, L, aJ, bU, bV, aK, bW, aL int32
	var bX, aM, g, N, aN, O, bY, P, bZ, b0, aO, b1, aP, aQ, aR, aS int32
	var b2, Q, aT, R, b3, S, b4, b5, aU, b6, aV, aW, aX, b7, b8, b9 int32
	var aY, h, T, aZ, U, ca, V, cb, cc, a0, cd, a1, a2, a3, a4, ce int32
	var W int32
	var cf float64
	_, _, _, _, _, _, _, _, _, _ = a8, bd, bi, bv, bB, bJ, bR, bZ, b4, cb
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(X) <= 6 {
		goto d
	}
	aK = -1
	if X != 8 {
		W = aK
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	if bX&16 == 0 {
		W = aK
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto e
	}
	P = g
f:
	m.StepsLeft = b - 1
	bZ = Fn5063(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = P
	aQ = aO
	aR = b1
g:
	if g != 0 {
		goto h
	}
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aP
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aT + 2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(b3) {
		aV = Q
		aW = R
		aX = aT
		goto k
	}
	S = R
l:
	m.StepsLeft = b - 1
	b4 = Fn5063(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = aU
	aW = S
	aX = b6
k:
	b7 = 14906
	*(*uint16)(unsafe.Add(a, uint32(aV+aX)+16)) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = aW
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto m
	}
	V = h
n:
	m.StepsLeft = b - 1
	cb = Fn5063(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = V
	a2 = a0
	a3 = cd
o:
	if h != 0 {
		goto p
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a1
r:
	W = 0
c:
	m.StepsLeft = b
	return W
d:
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a6 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Y + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(a7) {
		aa = i
		ab = j
		ac = Y
		goto y
	}
	k = j
z:
	m.StepsLeft = b - 1
	a8 = Fn5063(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = Z
	ab = k
	ac = ba
y:
	*(*int32)(unsafe.Add(a, uint32(aa+ac)+16)) = 1280070990
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ab
b:
	m.G0 = c + 32
	goto r
w:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bA) {
		aA = A
		D = B
		goto B
	}
	C = B
C:
	m.StepsLeft = b - 1
	bB = Fn5063(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = bD
	D = C
B:
	bE = 39
	*(*uint8)(unsafe.Add(a, uint32(aA+D+15))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(aB) {
		goto D
	}
	aC = aB
E:
	m.StepsLeft = b - 1
	Fn5064(m, l0, E+16, aC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(bH) {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bQ) {
		L = J
		aJ = I
		goto I
	}
	K = J
J:
	m.StepsLeft = b - 1
	bR = Fn5063(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = K
	aJ = bT
I:
	bU = 39
	*(*uint8)(unsafe.Add(a, uint32(L+aJ+15))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = L
	goto b
u:
	ao = c + 31
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto K
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bs)
	e = s
	as = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = as - 1
	at = 10
	au = base.I32_div_u_s(e, at)
	bt = e - au*at | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bt)
	if 9 < uint32(e) {
		e = au
		as = v
		goto L
	}
	w = v
M:
	f = ao - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto N
	}
	z = f
O:
	m.StepsLeft = b - 1
	bv = Fn5063(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = z
	az = bx
P:
	if f != 0 {
		goto Q
	}
R:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ay
	goto b
v:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	Fn5065(m, l0, cf, bo, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ai + 5
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bh) {
		ak = p
		al = q
		am = ai
		goto T
	}
	r = q
U:
	m.StepsLeft = b - 1
	bi = Fn5063(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = r
	am = bk
T:
	an = ak + am
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(an)+20)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = al
	goto b
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = ad + 4
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(bc) {
		af = l
		ag = n
		ah = ad
		goto W
	}
	o = n
X:
	m.StepsLeft = b - 1
	bd = Fn5063(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = o
	ah = bf
W:
	*(*int32)(unsafe.Add(a, uint32(af+ah)+16)) = 1702195828
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ag
	goto b
x:
	k = 4
	goto z
a:
	m.StepsLeft = b
	return 0
V:
	o = 4
	goto X
S:
	r = 5
	goto U
K:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ap)
	d = ap - s
	t = c + 30
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 10
	ar = base.I32_div_u_s(d, aq)
	bq = d - ar*aq | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	u = t - 1
	if 9 < uint32(d) {
		d = ar
		t = u
		goto Y
	}
	br = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(br)
	w = u
	goto M
N:
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = av + f
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bu) {
		ax = x
		ay = y
		az = av
		goto P
	}
	z = y
	goto O
Q:
	base.MemoryCopy(m, ax+az+16, w, f)
	goto R
A:
	C = 1
	goto C
D:
	aC = l2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aD + 3
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bI) {
		aF = F
		aG = G
		aH = aD
		goto aa
	}
	H = G
ab:
	m.StepsLeft = b - 1
	bJ = Fn5063(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = H
	aH = bL
aa:
	aI = aF + aH
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(aI)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(aI)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aG
	goto G
Z:
	H = 3
	goto ab
H:
	K = 1
	goto J
e:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aN + g
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bY) {
		aP = O
		aQ = N
		aR = aN
		goto g
	}
	P = O
	goto f
h:
	aS = 16
	base.MemoryCopy(m, aQ+aR+aS, aM+aS, g)
	goto i
j:
	S = 2
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aZ + h
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(ca) {
		a1 = U
		a2 = T
		a3 = aZ
		goto o
	}
	V = U
	goto n
p:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, aY+a4, h)
	goto q
}
func Fn5203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, e, h, f, X, Y, y, i, Z, aa, o, z, ab, aE, aF, ac int32
	var aG, aH, aI, ad, ae, af, aJ, aK, G, aL, aM, c, s, H, ag, ah int32
	var I, ai, aN, J, d, K, L, aO, aj, p, aP, A, B, k, N, O int32
	var aQ, ak, t, u, aR, aS, C, l, P, Q, aT, al, v, w, g, R int32
	var am, D, j, an, ao, q, S, ap, aq, ar, as, aU, x, aV, at, aW int32
	var aX, au, aY, aZ, E, av, a0, a1, a2, a3, a4, T, r, a5, U, aw int32
	var ax, ay, V, az, aA, aB, F, aC, W, n int32
	aD = m.G0
	e = aD - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = 0
	if l0 == Y {
		o = Y
		goto d
	}
	y = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = 255
	if base.B2i32(uint32((i-48)&Z) < 10)|base.B2i32(uint32((i&223-65)&Z) < 26)|(base.B2i32(i == 95)|base.B2i32(uint32(i-45) < 2))|base.B2i32(i == 126) != 0 {
		o = y
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa&1 != 0 {
		goto z
	}
	if aa&4 == 0 {
		goto p
	}
	if base.I32_extend8_s(i) < 33 {
		o = y
		goto d
	}
	switch i - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		o = y
		goto d
	default:
	}
p:
	o = 0
d:
	if o != 0 {
		goto j
	}
	z = X - 33
	if 31 < uint32(z) {
		c = h
		goto e
	}
	if int32(1)<<(uint(z)%32)&369102825 != 0 {
		goto j
	}
	if z != 4 {
		goto A
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((ad-48)&255) < 10 {
		goto q
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto q
	default:
		c = h
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == 91 {
		goto B
	}
	if 9 < uint32((s-48)&255) {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((I-48)&255) {
		J = I
		d = c + 1
		goto o
	}
	if s == 48 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((ai-48)&255) {
		goto C
	}
	switch s - 49 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
a:
	g = c
	R = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 0
	if l0 == am {
		q = am
		goto f
	}
	D = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	an = 255
	if base.B2i32(uint32((j-48)&an) < 10)|base.B2i32(uint32((j&223-65)&an) < 26)|(base.B2i32(j == 95)|base.B2i32(uint32(j-45) < 2))|base.B2i32(j == 126) != 0 {
		q = D
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao&1 != 0 {
		goto F
	}
	if ao&4 == 0 {
		goto s
	}
	if base.I32_extend8_s(j) < 33 {
		q = D
		goto f
	}
	switch j - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		q = D
		goto f
	default:
	}
s:
	q = 0
f:
	if q != 0 {
		goto k
	}
	S = R&255 - 33
	if 28 < uint32(S) {
		x = g
		goto l
	}
	if int32(1)<<(uint(S)%32)&335548393 != 0 {
		goto k
	}
	if S != 4 {
		x = g
		goto l
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((ap-48)&255) < 10 {
		goto t
	}
	switch ap - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		x = g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
G:
	if l0 == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au != 0 {
		goto K
	}
L:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != E {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	r = E
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a5 != 58 {
		W = r
		goto v
	}
	U = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32((aw-48)&255) {
		n = U
		goto b
	}
	ax = r + 1
	ay = aw
	V = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < V {
		n = U
		goto b
	}
	az = V * 10
	aA = (ay - 48) & 255
	if aA^2147483647 < az {
		n = U
		goto b
	}
	aB = aA + az
	F = ax + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((aC-48)&255) < 10 {
		ax = F
		ay = aC
		V = aB
		goto N
	}
	if l0 == 0 {
		W = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	W = F
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	n = 0
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
w:
	c = f + 1
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	if G == 0 {
		goto O
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aL == 64 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = aM
	goto e
P:
	m.StepsLeft = b - 1
	aJ = Fn5208(m, h, ac)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	G = aJ
	goto x
j:
	if X == 37 {
		goto Q
	}
	af = 1
R:
	f = f + af
	goto y
z:
	switch i - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		o = y
		goto d
	default:
		goto p
	}
A:
	if z != 31 {
		c = h
		goto e
	}
	if l0 == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto S
	}
T:
	ac = f - h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aG&2 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aH = Fn5073(m, h, ac)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	G = aH
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		goto T
	}
c:
	m.StepsLeft = b
	return 0
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((ae-48)&255) < 10 {
		goto j
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
		c = h
		goto e
	}
Q:
	af = 3
	goto R
O:
	n = -1
	goto b
U:
	n = 1
	goto b
B:
	H = c + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ag == 0 {
		goto U
	}
	ah = H + 1
	if ag != 93 {
		H = ah
		goto V
	}
	x = ah
	goto l
o:
	if J&255 != 46 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((K-48)&255) {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((L-48)&255) {
		p = d + 2
		goto g
	}
	if K == 48 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 9 < uint32((aO-48)&255) {
		p = d + 3
		goto g
	}
	switch K - 49 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto a
	}
C:
	J = ai
	d = c + 2
	goto o
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	J = aN
	d = c + 3
	goto o
D:
	if 53 < uint32(I&255) {
		goto a
	}
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aP != 46 {
		goto a
	}
	A = e + 12
	B = 1
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((N-48)&255) {
		u = B
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((O-48)&255) {
		t = k + 1
		goto h
	}
	if N == 48 {
		u = B
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((aQ-48)&255) {
		t = k + 2
		goto h
	}
	switch N - 49 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		u = B
	}
m:
	if u != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS != 46 {
		goto a
	}
	C = 1
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((P-48)&255) {
		w = C
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((Q-48)&255) {
		v = l + 1
		goto i
	}
	if P == 48 {
		w = C
		goto n
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 9 < uint32((aT-48)&255) {
		v = l + 2
		goto i
	}
	switch P - 49 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		w = C
	}
n:
	if w == 0 {
		goto G
	}
	goto a
X:
	aj = d + 4
	if uint32(L) <= 52 {
		p = aj
		goto g
	}
	if L != 53 {
		goto a
	}
	p = aj
	goto g
W:
	p = d + 4
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	u = 0
	goto m
Z:
	ak = k + 3
	if uint32(O) <= 52 {
		t = ak
		goto h
	}
	if O != 53 {
		u = B
		goto m
	}
	t = ak
	goto h
Y:
	t = k + 3
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	w = 0
	goto n
ab:
	al = l + 3
	if uint32(Q) <= 52 {
		v = al
		goto i
	}
	if Q != 53 {
		w = C
		goto n
	}
	v = al
	goto i
aa:
	v = l + 3
	goto i
k:
	if R&255 == 37 {
		goto ac
	}
	ar = 1
ad:
	as = g + ar
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	g = as
	R = aU
	goto E
F:
	switch j - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		q = D
		goto f
	default:
		goto s
	}
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((aq-48)&255) < 10 {
		goto k
	}
	switch aq - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		x = g
		goto l
	}
ac:
	ar = 3
	goto ad
H:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = aV
	goto u
I:
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto J
K:
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	goto L
M:
	av = E - c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if a0&2 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	a3 = Fn5208(m, c, av)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	T = a3
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	if T != 0 {
		r = E
		goto u
	}
	n = -1
	goto b
ae:
	m.StepsLeft = b - 1
	a1 = Fn5073(m, c, av)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	T = a1
	goto af
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ax, e, i, ay, az, P, x, n, Q, R, S, T, y, U, V int32
	var z, aA, aB, r, aC, W, A, X, Y, Z, B, C, aD, aE, aF, h int32
	var aa, D, E, ab, aG, ac, s, aH, aI, aJ, aK, F, aL, aM, aN, ad int32
	var aO, aP, c, aQ, ae, aR, aS, af, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, t, a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, ag, bd int32
	var be, v, bf, j, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, bw, bx, ah, by, bz, bA, bB, bC, bD, p int32
	var bE, bF, bG, bH, bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ai, I, aj, ak, bT, bU, bV, bW, w, bX, bY, k, bZ, b0, b1, b2 int32
	var al, b3, J, b4, b5, b6, b7, b8, b9, am, ca, cb, cc, cd, ce, an int32
	var K, f, ao, q, L, cf, cg, ap, ch, N, aq, ci, cj, ar, as, at int32
	var ck, cl, au, av, cm, g, cn, co, cp, aw, cq, cr, d int32
	var l int64
	_, _, _, _ = aC, b6, cd, co
	O = 0
	ax = m.G0
	e = ax - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if l2 == O {
		goto g
	}
	i = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == ay {
		h = i
		goto e
	}
	if l2 != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z == 2147483647 {
		h = i
		goto e
	}
	B = Z
	C = Y
r:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if B < aD {
		h = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+B*20)))
	h = aF
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = h
	if h != 0 {
		goto g
	}
	aa = 8614254
	if l2 == aa {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	D = l2
	E = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != aG {
		goto v
	}
	ac = 1
	if ab != 0 {
		D = D + ac
		E = E + ac
		goto u
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aI = Fn5486(m, aH, l2, e+76)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if F != 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ad = m.T0[aN].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		goto k
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	P = Fn5552(m, az, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	n = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == 0 {
		h = i
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = (n - 1) & P
	S = Q + R<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		h = i
		goto e
	}
	y = S
	U = R
	V = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(z == 2147483647)|base.B2i32(P != V) == 0 {
		goto y
	}
z:
	r = U + 1
	aC = base.B2i32(r == n)
	if r == n {
		goto A
	}
	W = r
B:
	if r == n {
		goto C
	}
	A = y + 8
D:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		y = A
		U = W
		V = X
		goto x
	}
	h = i
	goto e
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+z<<3)))
	if aB == l2 {
		B = z
		C = x
		goto r
	}
	goto z
A:
	W = 0
	goto B
C:
	A = Q
	goto D
s:
	s = 1
	goto i
t:
	s = 0
	goto i
v:
	s = 0
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if aS != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	af = Fn5074(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if af != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	if aV == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[46]))
	if aW == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a0 != 0 {
		goto n
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a1 != 0 {
		goto F
	}
	if uint32(l4) <= uint32(l3) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	a5 = Fn5451(m, a4, c, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	H = Fn5073(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if H == 0 {
		goto H
	}
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if bM != 0 {
		goto J
	}
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bQ = Fn5414(m, l0+108, bO, bP, c, H)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bQ & bS
	ai = 136
	I = H
	aj = -9
L:
	ak = l0 + ai
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bT & aj
	if I != 0 {
		aw = I
		goto o
	}
	d = c
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aM - 1
	c = F
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto l
n:
	if l3 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	u = Fn5253(m, l0, a8, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	goto d
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	t = Fn5253(m, l0, a2, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c
	goto d
o:
	cq = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = c
	goto b
f:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bU&8 != 0 {
		d = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if bW != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = c
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bX != 3 {
		d = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bY != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 != 105 {
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b1 != 100 {
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b2 != 0 {
		goto h
	}
	al = 1
	m.StepsLeft = b - 1
	b3 = Fn24003(m, k, al, al)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto M
	}
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b6 = Fn5397(m, l0+108, b5, k, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = c
	goto b
G:
	v = l3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l4) <= uint32(v) {
		goto P
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bf != 38 {
		v = v + 1
		goto O
	}
	m.StepsLeft = b - 1
	j = Fn6113(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bh == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	G = Fn5073(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	br = Fn5414(m, l0+108, bp, bq, c, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = 100
	I = G
	aj = br
	goto L
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if bt == 0 {
		p = j
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn5430(m, l1, l2, e+16, 50)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ah = Fn5412(m, l0+108, bw, bx, o, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if bz != 1 {
		goto V
	}
W:
	if base.B2i32(o == e+16)|base.B2i32(l1 == o) == 0 {
		goto X
	}
Y:
	if ah == 0 {
		p = j
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = ah
j:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bG = Fn5414(m, l0+108, bE, bF, c, p)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bG & bI
	aw = p
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bk = Fn5414(m, l0+108, bi, bj, c, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bk & bm
	d = c
	goto b
S:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = j
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Y
H:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bN | 8
	goto K
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	am = Fn5399(m, b8, b9, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if am < 0 {
		goto Z
	}
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	if c == f {
		g = f
		goto c
	}
	if an == 0 {
		goto ab
	}
	q = an
ac:
	L = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if L == 0 {
		goto ad
	}
ae:
	if K == 0 {
		g = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg == 13 {
		g = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto af
	}
	N = 0
ag:
	if L == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if aq == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	ar = Fn5161(m, aq, ci, N, cj)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		av = ar
		goto ah
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if as == 0 {
		g = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if at == 0 {
		g = f
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	au = Fn5161(m, at, ck, N, cl)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		g = f
		goto c
	}
	av = au
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(av)+40))
	g = base.B2i32(uint32(cm-3) < 2)
c:
	if g == 0 {
		d = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	co = Fn5403(m, l0+108, cn, k, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 539, 2, k, J, J, J, 9037178, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto N
Z:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = c
	goto b
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cd = Fn5397(m, l0+108, cc, k, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = c
	goto b
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao == 0 {
		g = f
		goto c
	}
	q = ao
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if cf == 0 {
		g = f
		goto c
	}
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = ch
	goto ag
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cT, c, ah, cU, R, ai, a8, cV, g, a9, ba, i, cW, bb, t int32
	var aj, u, cX, S, cY, cZ, bc, c0, c1, c2, c3, v, ak, bd, w, al int32
	var x, c4, T, c5, c6, be, c7, c8, c9, da, U, y, db, dc, dd, de int32
	var df, dg, V, W, z, A, B, dh, X, di, dj, bf, dk, dl, dm, dn int32
	var C, bg, D, am, bh, E, do, Y, dp, dq, bi, dr, ds, dt, du, F int32
	var bj, bk, Z, dv, dw, d, bl, bm, dx, dy, dz, bn, dA, o, G, an int32
	var ao, bo, bp, aa, dB, ap, ab, dC, bq, dD, H, I, dE, br, bs, bt int32
	var aq, ar, bu, ac, bv, bw, as, bx, dF, ad, dG, by, dH, e, J, bz int32
	var bA, ae, dI, dJ, at, dK, au, av, aw, bB, dL, bC, K, bD, bE, bF int32
	var bG, dM, dN, L, bH, dO, dP, dQ, bI, dR, ax, ay, dS, dT, bJ, dU int32
	var af, bK, bL, bM, p, l, bN, bO, bP, bQ, bR, bS, bT, az, bU, aA int32
	var bV, bW, aB, bX, bY, bZ, b0, aC, aD, aE, aF, b1, b2, aG, b3, b4 int32
	var b5, j, aH, b6, dV, b7, dW, dX, dY, dZ, d0, b8, aI, aJ, b9, d1 int32
	var q, ca, r, n, cb, cc, cd, ce, cf, cg, ch, aK, ci, aL, cj, ck int32
	var aM, cl, cm, cn, co, aN, aO, aP, aQ, cp, cq, aR, cr, cs, ct, k int32
	var aS, cu, d2, cv, d3, d4, d5, d6, d7, cw, aT, aU, cx, d8, s, cy int32
	var cz, cA, d9, ea, aV, aW, aX, aY, aZ, cB, eb, cC, N, cD, cE, cF int32
	var cG, ec, ed, O, ee, cH, a0, a1, a2, a3, cI, ef, cJ, P, cK, cL int32
	var cM, eg, eh, ag, ei, a4, a5, a6, cN, ej, cO, Q, cP, cQ, cR, cS int32
	var ek, el, a7, em, en, eo, ep, eq, f int32
	_, _, _, _, _, _, _, _ = dv, dy, dI, dM, d9, ec, eg, ek
	h = 0
	cT = m.G0
	c = cT - 176
	m.G0 = c
	if l1 == h {
		f = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ah == 0 {
		goto J
	}
	if l2 == 0 {
		f = h
		goto c
	}
K:
	if l3 == 0 {
		f = h
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		f = h
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		f = h
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if a8 != 0 {
		goto L
	}
	g = 0
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if a9 == 0 {
		V = ah
		W = R
		z = ai
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if ba == 0 {
		V = ah
		W = R
		z = ai
		goto t
	}
	m.StepsLeft = b - 1
	i = Fn5430(m, R, ba, c+112, 50)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if i == 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bb == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if t == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = 0
	cX = m.G0
	S = cX - 16
	m.G0 = S
	if base.B2i32(t == u)|base.B2i32(aj == u) != 0 {
		v = u
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cY == 0 {
		v = u
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = 0
	m.StepsLeft = b - 1
	c0 = Fn5154(m, cZ, aj, g, i, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c1 = Fn5155(m, t, aj, g, i, c0, S+12)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if c2 == bc {
		v = u
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	v = c3
k:
	m.G0 = S + 16
	if v != 0 {
		y = v
		goto l
	}
u:
	ak = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bd == ak {
		y = ak
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if w == 0 {
		y = ak
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = 0
	c4 = m.G0
	T = c4 - 16
	m.G0 = T
	if base.B2i32(w == x)|base.B2i32(al == x) != 0 {
		U = x
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c5 == 0 {
		U = x
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	be = 0
	m.StepsLeft = b - 1
	c7 = Fn5154(m, c6, al, g, i, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c8 = Fn5155(m, w, al, g, i, c7, T+12)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if c9 == be {
		U = x
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	U = da
m:
	m.G0 = T + 16
	y = U
l:
	if i == c+112 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[dc].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
v:
	if y != 0 {
		d = y
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = dg
	W = df
	z = de
t:
	if V == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if A == 0 {
		goto w
	}
	B = 0
	dh = m.G0
	X = dh - 16
	m.G0 = X
	if base.B2i32(A == B)|base.B2i32(z == B) != 0 {
		C = B
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if di == 0 {
		C = B
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bf = 0
	m.StepsLeft = b - 1
	dk = Fn5154(m, dj, z, g, W, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn5155(m, A, z, g, W, dk, X+12)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if dm == bf {
		C = B
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	C = dn
o:
	m.G0 = X + 16
	if C != 0 {
		d = C
		goto n
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bg == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	if D == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = 0
	do = m.G0
	Y = do - 16
	m.G0 = Y
	if base.B2i32(D == E)|base.B2i32(am == E) != 0 {
		F = E
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dp == 0 {
		F = E
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bi = 0
	m.StepsLeft = b - 1
	dr = Fn5154(m, dq, am, g, bh, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ds = Fn5155(m, D, am, g, bh, dr, Y+12)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dt == bi {
		F = E
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	F = du
p:
	m.G0 = Y + 16
	if F != 0 {
		d = F
		goto n
	}
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	m.StepsLeft = b - 1
	dv = Fn5378(m, l0, l2, 533, 2, bj, bk, Z, Z, 9028095, c)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	f = Z
c:
	m.G0 = c + 176
	m.StepsLeft = b
	return f
J:
	if l2 == 0 {
		f = h
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cU != 0 {
		goto K
	}
	f = h
	goto c
L:
	cV = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	g = cV
	goto M
N:
	m.StepsLeft = b - 1
	Fn5375(m, l0)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	f = 0
	goto c
n:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if bl == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bm == 0 {
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	dy = Fn5168(m, bm, dx, 2899)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
y:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = bn
	if l1 != 0 {
		goto O
	}
	o = 0
P:
	switch bn - 2 {
	case 0, 1, 3, 8:
		goto Q
	case 2, 4:
		goto R
	case 5:
		goto S
	case 6, 7:
		goto T
	default:
		e = 1
	}
a:
	J = e
f:
	if J == 0 {
		goto U
	}
	at = 1
V:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dK != 4 {
		L = at
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l4 == au {
		goto W
	}
	if l4 == 0 {
		goto X
	}
	if au == 0 {
		goto Y
	}
	av = l4
	aw = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bB != dL {
		goto aa
	}
	bC = 1
	if bB != 0 {
		av = av + bC
		aw = aw + bC
		goto Z
	}
	K = 1
g:
	if K != 0 {
		L = at
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bD
	bG = 0
	m.StepsLeft = b - 1
	dM = Fn5378(m, l0, l2, 500, 2, bD, bE, bF, bG, 9056457, c+80)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	L = bG
z:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bH == 2 {
		goto ab
	}
	ax = bH
	ay = L
ac:
	if uint32(ax-3) <= 1 {
		goto ad
	}
	af = ay
	bK = ax
ae:
	if bK != 10 {
		O = af
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bM == 0 {
		goto A
	}
	p = *(*int32)(unsafe.Add(a, uint32(bM)+36))
	if p == 0 {
		goto A
	}
	l = 0
	if base.B2i32(p == l)|base.B2i32(l4 == l) != 0 {
		q = l
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bN == 0 {
		q = l
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bP = base.I32_rotl(bO, int32(15))
	bQ = bO ^ 15104
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bR != 0 {
		goto af
	}
	aB = bQ
	bX = bP
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = aB * 81
	b0 = 7
	aC = 5
	aD = base.I32_rotl(bZ+base.I32_rotl(bX+aB*9, b0)*aC, b0) * aC
	aE = aD ^ bZ + base.I32_rotl(aD, int32(14))
	aF = aE ^ aD + base.I32_rotl(aE, int32(26))
	b1 = aF ^ aE + base.I32_rotl(aF, aC)
	b2 = b1 ^ aF + base.I32_rotl(b1, int32(24))
	aG = bN - 1
	b3 = b2 & aG
	b4 = bY + b3*20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 0 {
		q = l
		goto d
	}
	j = b4
	aH = 0
	b6 = b5
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 != b2|-2147483648 {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(dV == 0)|base.B2i32(b7 != l4) != 0 {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dX == 0 {
		goto C
	}
B:
	m.StepsLeft = b - 1
	dY = Fn23706(m, b7, l4)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dZ != 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d0 == 0 {
		goto C
	}
r:
	b8 = aH + (b3 + 1)
	if b8&aG != 0 {
		goto ai
	}
	aI = bY
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		q = l
		goto d
	}
	b9 = aH + 1
	if uint32(b9) <= uint32((b8-aJ)&aG) {
		j = aI
		aH = b9
		b6 = aJ
		goto ah
	}
	q = l
d:
	if q != 0 {
		aV = af
		goto D
	}
A:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ca == 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	if r == 0 {
		goto E
	}
	n = 0
	if base.B2i32(r == n)|base.B2i32(l4 == n) != 0 {
		s = n
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cb == 0 {
		s = n
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cd = base.I32_rotl(cc, int32(15))
	ce = cc ^ 15104
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cf != 0 {
		goto ak
	}
	aM = ce
	cl = cd
al:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = aM * 81
	co = 7
	aN = 5
	aO = base.I32_rotl(cn+base.I32_rotl(cl+aM*9, co)*aN, co) * aN
	aP = aO ^ cn + base.I32_rotl(aO, int32(14))
	aQ = aP ^ aO + base.I32_rotl(aP, int32(26))
	cp = aQ ^ aP + base.I32_rotl(aQ, aN)
	cq = cp ^ aQ + base.I32_rotl(cp, int32(24))
	aR = cb - 1
	cr = cq & aR
	cs = cm + cr*20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == 0 {
		s = n
		goto e
	}
	k = cs
	aS = 0
	cu = ct
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != cq|-2147483648 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(d2 == 0)|base.B2i32(cv != l4) != 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d3 != 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d4 == 0 {
		goto G
	}
F:
	m.StepsLeft = b - 1
	d5 = Fn23706(m, cv, l4)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d6 != 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d7 == 0 {
		goto G
	}
s:
	cw = aS + (cr + 1)
	if cw&aR != 0 {
		goto an
	}
	aT = cm
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		s = n
		goto e
	}
	cx = aS + 1
	if uint32(cx) <= uint32((cw-aU)&aR) {
		k = aT
		aS = cx
		cu = aU
		goto am
	}
	s = n
e:
	if s != 0 {
		aV = af
		goto D
	}
E:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	cA = 0
	m.StepsLeft = b - 1
	d9 = Fn5378(m, l0, l2, 537, 2, l4, cy, cz, cA, 9032776, c - -64)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	aV = cA
D:
	if bL != 0 {
		goto ap
	}
aq:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	cG = 0
	m.StepsLeft = b - 1
	ec = Fn5378(m, l0, l2, 527, 2, l4, cE, cF, cG, 9025469, c+48)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	O = cG
q:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ee != 9 {
		ag = O
		goto H
	}
	cH = d + 52
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if a0 != 0 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	cM = 0
	m.StepsLeft = b - 1
	eg = Fn5378(m, l0, l2, 502, 2, l4, cK, cL, cM, 9024298, c+32)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	ag = cM
H:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ei != 4 {
		a7 = ag
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if a4 == l4 {
		goto at
	}
	if a4 == 0 {
		goto au
	}
	if l4 == 0 {
		goto av
	}
	a5 = a4
	a6 = l4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cN != ej {
		goto ax
	}
	cO = 1
	if cN != 0 {
		a5 = a5 + cO
		a6 = a6 + cO
		goto aw
	}
	Q = 1
h:
	if Q != 0 {
		a7 = ag
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cS = 0
	m.StepsLeft = b - 1
	ek = Fn5378(m, l0, l2, 502, 2, cP, cQ, cR, cS, 9056799, c+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	a7 = cS
I:
	em = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	en = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	eo = Fn5415(m, l0, l1, em, en, l4)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep == 0 {
		f = eo & a7
		goto c
	}
b:
	m.StepsLeft = b
	return 0
O:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	o = dA & 4
	goto P
ay:
	J = base.B2i32(bu == 0)
	goto f
S:
	ad = 0
	if l4 == ad {
		e = ad
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dG == 0 {
		e = ad
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn6115(m, l4, -1, o|2)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		e = ad
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	J = base.B2i32(dH == 0)
	goto f
T:
	H = 0
	if l4 == H {
		e = H
		goto a
	}
	I = l4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	br = dE - 9
	bs = 0
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388627 == bs) == bs {
		goto aA
	}
	bt = o | 2
	m.StepsLeft = b - 1
	aq = Fn6115(m, I, -1, bt)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aq == 0)|base.B2i32(aq == I) != 0 {
		e = H
		goto a
	}
	ar = aq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bu != 32 {
		goto ay
	}
	ac = ar
	bv = 32
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = bv & 255
	if bw != 32 {
		goto aD
	}
	bx = ac + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ac = bx
	bv = dF
	goto aC
Q:
	ab = 0
	if l4 == ab {
		e = ab
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dC == 0 {
		e = ab
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn6115(m, l4, -1, o)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		e = ab
		goto a
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	J = base.B2i32(dD == 0)
	goto f
R:
	G = 0
	if l4 == G {
		e = G
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn6115(m, l4, -1, o)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(an == 0)|base.B2i32(an == l4) != 0 {
		e = G
		goto a
	}
	ao = an
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bo != 32 {
		J = base.B2i32(bo == 0)
		goto f
	}
	bp = ao
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bp + 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dB == 32 {
		bp = aa
		goto aF
	}
	m.StepsLeft = b - 1
	ap = Fn6115(m, aa, -1, o)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		e = G
		goto a
	}
	if ap != aa {
		ao = ap
		goto aE
	}
	e = G
	goto a
aA:
	I = I + 1
	goto az
aD:
	if bw == 0 {
		e = 1
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn6115(m, ac, -1, bt)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		e = H
		goto a
	}
	if ac != as {
		ar = as
		goto aB
	}
	e = H
	goto a
U:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bz
	m.StepsLeft = b - 1
	dI = Fn5378(m, l0, l2, 502, 2, bz, bA, ae, ae, 9038569, c+96)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	at = ae
	goto V
W:
	K = 1
	goto g
X:
	K = 0
	goto g
Y:
	K = 0
	goto g
aa:
	K = 0
	goto g
ab:
	if l0 != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	dP = Fn5397(m, l0, l1, l4, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	if dP != 0 {
		goto aI
	}
	bI = 0
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ax = dR
	ay = bI
	goto ac
aG:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dO&8 != 0 {
		O = L
		goto q
	}
	goto aH
aI:
	bI = L
	goto aJ
ad:
	m.StepsLeft = b - 1
	dS = Fn5403(m, l0, l1, l4, l3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	if dS != 0 {
		goto aK
	}
	bJ = 0
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	af = bJ
	bK = dU
	goto ae
aK:
	bJ = ay
	goto aL
af:
	bS = bR
	bT = bQ
	az = l4 + 1
	bU = bP
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (bT + bS&255) * 9
	bV = base.I32_rotl(aA+bU, int32(7)) * 5
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bW != 0 {
		bS = bW
		bT = aA
		az = az + 1
		bU = bV
		goto aM
	}
	aB = aA
	bX = bV
	goto ag
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = d1
	goto d
C:
	goto aN
ai:
	aI = j + 20
	goto aj
ak:
	cg = cf
	ch = ce
	aK = l4 + 1
	ci = cd
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = (ch + cg&255) * 9
	cj = base.I32_rotl(aL+ci, int32(7)) * 5
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ck != 0 {
		cg = ck
		ch = aL
		aK = aK + 1
		ci = cj
		goto aO
	}
	aM = aL
	cl = cj
	goto al
aP:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = d8
	goto e
G:
	goto aP
an:
	aT = k + 20
	goto ao
ap:
	aW = bL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == l4 {
		goto aR
	}
	if aX == 0 {
		goto aS
	}
	if l4 == 0 {
		goto aT
	}
	aY = aX
	aZ = l4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cB != eb {
		goto aV
	}
	cC = 1
	if cB != 0 {
		aY = aY + cC
		aZ = aZ + cC
		goto aU
	}
	N = 1
i:
	if N != 0 {
		O = aV
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cD != 0 {
		aW = cD
		goto aQ
	}
	goto aq
aR:
	N = 1
	goto i
aS:
	N = 0
	goto i
aT:
	N = 0
	goto i
aV:
	N = 0
	goto i
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == l4 {
		goto aW
	}
	if a1 == 0 {
		goto aX
	}
	if l4 == 0 {
		goto aY
	}
	a2 = a1
	a3 = l4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cI != ef {
		goto a0
	}
	cJ = 1
	if cI != 0 {
		a2 = a2 + cJ
		a3 = a3 + cJ
		goto aZ
	}
	P = 1
j:
	if P == 0 {
		cH = a0
		goto ar
	}
	ag = O
	goto H
aW:
	P = 1
	goto j
aX:
	P = 0
	goto j
aY:
	P = 0
	goto j
a0:
	P = 0
	goto j
at:
	Q = 1
	goto h
au:
	Q = 0
	goto h
av:
	Q = 0
	goto h
ax:
	Q = 0
	goto h
}
func Fn5702(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, x, C, ag, ah, ai, aj, ak, r, D, al, am, an, ao, bh int32
	var h, ap, bi, e, aq, ar, as, at, au, av, bj, E, l, F, aw, ax int32
	var ay, az, bk, G, c, aA, aB, aC, bl, bm, bn, bo, d, bp, aD, bq int32
	var j, aE, s, br, aF, H, bs, bt, I, bu, bv, bw, J, K, aG, aH int32
	var aI, bx, by, bz, y, aJ, aK, aL, aM, t, aN, L, aO, aP, aQ, bA int32
	var i, aR, N, bB, f, aS, aT, aU, aV, aW, bC, O, n, P, aX, aY int32
	var aZ, a0, bD, Q, g, a1, a2, a3, bE, bF, bG, bH, a4, u, bI, bJ int32
	var bK, bL, bM, a5, bN, bO, R, bP, z, A, bQ, S, T, U, a6, bR int32
	var a7, v, bS, a8, bT, a9, bU, bV, bW, bX, V, bY, ba, W, B, bZ int32
	var b0, b1, o, b2, b3, b4, b5, bb, b6, bc, b7, b8, b9, ca, cb, cc int32
	var k, bd, w, cd, be, X, ce, cf, Y, cg, ch, Z, bf, aa, ab, ac int32
	var ad, bg, ci, cj, ck, cl, p, q, cm, cn, co, cp, cq, cr, cs, ct int32
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = af
	C = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = ag - 9
	if int32(1)<<(uint(ah)%32)&8388627 != 0 {
		goto q
	}
	ai = 0
r:
	if ai != 0 {
		goto s
	}
	r = x + 1
	D = C
	al = ag
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al&255 - 9
	an = 0
	if base.B2i32(23 < uint32(am))|base.B2i32(int32(1)<<(uint(am)%32)&8388627 == an) == an {
		goto u
	}
	h = r - 1
	ap = 50000
	bi = m.G0
	e = bi - 16
	m.G0 = e
	aq = 58
	ar = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if ar < 0 {
		goto v
	}
	at = ar & 255
	if aq == at {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	au = at
w:
	av = 0
	m.StepsLeft = b - 1
	bj = Fn6117(m, au, av)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		c = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ap) < uint32(E) {
		goto i
	}
	l = h + E
	F = ap - E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aw {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	ay = Fn5091(m, l, e+12)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		c = l
		goto c
	}
	az = ay
z:
	m.StepsLeft = b - 1
	bk = Fn6116(m, az, av)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		c = l
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(F) < uint32(G) {
		goto i
	}
	l = l + G
	F = F - G
	goto x
b:
	m.StepsLeft = b
	return
e:
	if p == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
j:
	if q == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj != 0 {
		p = ac
		q = ad
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	p = ac
	q = ad
	goto e
h:
	ac = 0
	ad = ae
	bg = ab
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	m.StepsLeft = b
	return
q:
	ai = base.B2i32(uint32(ah) <= 23)
	goto r
s:
	aj = 1
	ak = x + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	x = ak
	C = C + aj
	goto p
l:
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	ao = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	r = r + ao
	D = D + ao
	al = bh
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by < 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bz == 58 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bd < w {
		goto D
	}
	if w <= 0 {
		goto E
	}
	if 178956970 < uint32(w) {
		goto F
	}
	be = 1
	X = int32(uint32(w+be)>>(uint(be)%32)) + w
G:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cf = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Y = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, ce, X*12)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if Y == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Y
	ch = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Z = ch
	bf = Y
I:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z + 1
	aa = bf + Z*12
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aa))) = 4
	goto b
J:
	aA = 0
	if base.B2i32(c == aA)|base.B2i32(c == h) == aA {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp < 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bq == 42 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.G0 = e + 16
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	as = Fn5091(m, h, e+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= as {
		au = as
		goto w
	}
	c = h
	goto c
i:
	c = 0
	goto c
y:
	ax = aw & 255
	if aq == ax {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	az = ax
	goto z
K:
	aB = c - D
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bn = Fn5073(m, h, aB)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = bn
N:
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	bl = Fn5554(m, aC, h, aB)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm == 0 {
		d = bl
		goto N
	}
a:
	m.StepsLeft = b
	return
L:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aE < s {
		goto O
	}
	if s <= 0 {
		goto P
	}
	if 178956970 < uint32(s) {
		goto l
	}
	aF = 1
	H = int32(uint32(s+aF)>>(uint(aF)%32)) + s
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bt = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	I = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, bs, H*12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = I
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = bv
	K = bw
	aG = I
R:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K + 1
	aH = aG + K*12
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bx == aI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	m.StepsLeft = b
	return
O:
	br = *(*int32)(unsafe.Add(a, uint32(j)+28))
	J = aD
	K = aE
	aG = br
	goto R
P:
	H = 10
	goto Q
C:
	y = 1
	aJ = c + y
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aL = aK - 9
	aM = 0
	if base.B2i32(23 < uint32(aL))|base.B2i32(y<<(uint(aL)%32)&8388627 == aM) == aM {
		ab = y
		goto h
	}
	t = c + 2
	aN = aK
	L = aJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = aN&255 - 9
	aP = 0
	if base.B2i32(23 < uint32(aO))|base.B2i32(int32(1)<<(uint(aO)%32)&8388627 == aP) == aP {
		goto T
	}
	i = t - 1
	aR = 50000
	N = 0
	bB = m.G0
	f = bB - 16
	m.G0 = f
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if aS < N {
		goto U
	}
	aU = aS & 255
	if N == aU {
		g = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	aV = aU
V:
	aW = 0
	m.StepsLeft = b - 1
	bC = Fn6117(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		g = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aR) < uint32(O) {
		goto m
	}
	n = i + O
	P = aR - O
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	m.StepsLeft = b - 1
	aZ = Fn5091(m, n, f+12)
	a = m.M
	b = m.StepsLeft
	if aZ < 0 {
		g = n
		goto d
	}
	a0 = aZ
Y:
	m.StepsLeft = b - 1
	bD = Fn6116(m, a0, aW)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		g = n
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(P) < uint32(Q) {
		goto m
	}
	n = n + Q
	P = P - Q
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aQ = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	t = t + aQ
	aN = bA
	L = L + aQ
	goto S
Z:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(i == g) == a1 {
		goto aa
	}
	u = ae
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bI != 120 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bJ != 109 {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bK != 108 {
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bL != 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if a5 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	bN = Fn5554(m, a5, 8730950, -1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	o = bN
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto ad
	}
ae:
	if u == 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cb = Fn5701(m, l0, ca, 4, u, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		p = o
		q = u
		goto e
	}
	goto b
d:
	m.G0 = f + 16
	goto Z
U:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	m.StepsLeft = b - 1
	aT = Fn5091(m, i, f+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= aT {
		aV = aT
		goto V
	}
	g = i
	goto d
m:
	g = 0
	goto d
X:
	aY = aX & 255
	if N == aY {
		g = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	a0 = aY
	goto Y
aa:
	a2 = g - L
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a3 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bG = Fn5073(m, i, a2)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a4 = bG
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	u = a4
	goto ab
ag:
	m.StepsLeft = b - 1
	bE = Fn5554(m, a3, i, a2)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a4 = bE
	goto ah
ac:
	m.StepsLeft = b - 1
	b0 = Fn5074(m, 8730950)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	o = b0
	goto n
f:
	R = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R < bP {
		goto ai
	}
	ba = R
aj:
	W = ba
	B = 0
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bZ <= W {
		ac = B
		ad = u
		bg = y
		goto k
	}
	o = B
	goto n
ai:
	z = 0
	A = R
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(bQ+z+4)))
	if S == d {
		goto al
	}
	if S == 0 {
		goto am
	}
	if d == 0 {
		goto an
	}
	T = S
	U = d
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a6 != bR {
		goto ap
	}
	a7 = 1
	if a6 != 0 {
		T = T + a7
		U = U + a7
		goto ao
	}
	v = 1
g:
	if v != 0 {
		goto aq
	}
	V = A + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V < bY {
		z = z + 8
		A = V
		goto ak
	}
	ba = V
	goto aj
al:
	v = 1
	goto g
am:
	v = 0
	goto g
an:
	v = 0
	goto g
ap:
	v = 0
	goto g
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(bS+z)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if a9 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bW = Fn5074(m, a8)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	W = A
	B = bW
	goto o
ar:
	m.StepsLeft = b - 1
	bU = Fn5554(m, a9, a8, -1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	W = A
	B = bU
	goto o
ad:
	b4 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ae
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if b6 != 42 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		p = o
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
	bc = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b8 = Fn5701(m, l0, b7, 4, bc, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		p = o
		q = bc
		goto e
	}
	goto b
D:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Z = bd
	bf = cd
	goto I
E:
	X = 10
	goto G
F:
	ab = -1
	goto h
H:
	ab = -1
	goto h
}
func Fn6916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, fq, fr, fs, ft, fu, fv, fw, fx, bM, fy, fz, fA, fB, fC, bN int32
	var fD, fE, F, i, fF, c, fG, fH, fI, fJ, fK, fL, bO, fM, bP, fN int32
	var bQ, fO, bR, fP, bS, fQ, bT, fR, bU, fS, bV, fT, bW, fU, r, fV int32
	var h, fW, g, fX, fY, fZ, f0, f1, am, an, ao, f2, bX, f3, ap, ae int32
	var bY, bZ, b0, aq, b1, b2, ar, as, b3, b4, at, au, b5, av, aw, b6 int32
	var ax, ay, b7, b8, b9, ca, cb, cc, cd, ce, f4, az, cf, cg, aA, ch int32
	var aB, aC, ci, aD, aE, cj, aF, aG, ck, cl, y, aH, G, f5, f6, f7 int32
	var f8, f9, ga, gb, aI, aJ, aK, gc, cm, gd, aL, af, cn, co, cp, aM int32
	var cq, cr, aN, aO, cs, ct, aP, aQ, cu, aR, aS, cv, aT, aU, cw, cx int32
	var cy, cz, cA, cB, cC, cD, ge, aV, cE, cF, aW, cG, aX, aY, cH, aZ int32
	var a0, cI, a1, a2, cJ, cK, a3, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, a4, cL, gs, gt, gu, a5, a6, gv, cM, gw, H, j, cN int32
	var gx, cO, gy, cP, gz, cQ, gA, cR, gB, cS, cT, X, I, cU, gC, cV int32
	var cW, gD, cX, a7, gE, cY, cZ, c0, gF, c1, a8, c2, c3, a9, gG, c4 int32
	var c5, c6, gH, gI, gJ, d, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, c7, hc, hd, he, c8, hf, hg, hh, hi, hj, hk, ba, J, bb int32
	var ag, bc, c9, hl, hm, hn, ah, ai, z, s, bd, ho, da, hp, K, k int32
	var db, hq, dc, hr, dd, hs, de, ht, df, hu, dg, dh, Y, L, di, hv int32
	var dj, dk, hw, dl, be, hx, dm, dn, do, hy, dp, bf, dq, dr, bg, hz int32
	var ds, dt, du, hA, A, t, bh, hB, dv, hC, N, l, dw, hD, dx, hE int32
	var dy, hF, dz, hG, dA, hH, dB, dC, Z, O, dD, hI, dE, dF, hJ, dG int32
	var bi, hK, dH, dI, dJ, hL, dK, bj, dL, dM, bk, hM, dN, dO, dP, hN int32
	var B, u, bl, hO, dQ, hP, P, n, dR, hQ, dS, hR, dT, hS, dU, hT int32
	var dV, hU, dW, dX, aa, Q, dY, hV, dZ, d0, hW, d1, bm, hX, d2, d3 int32
	var d4, hY, d5, bn, d6, d7, bo, hZ, d8, d9, ea, h0, eb, h1, ec, h2 int32
	var h3, ed, h4, h5, h6, h7, h8, h9, bp, C, v, bq, ia, ee, ib, R int32
	var o, ef, ic, eg, id, eh, ie, ei, ig, ej, ih, ek, el, ab, S, em int32
	var ii, en, eo, ij, ep, br, ik, eq, er, es, il, et, bs, eu, ev, bt int32
	var im, ew, ex, ey, in, D, w, bu, io, ez, ip, T, p, eA, iq, eB int32
	var ir, eC, is, eD, it, eE, iu, eF, eG, ac, U, eH, iv, eI, eJ, iw int32
	var eK, bv, ix, eL, eM, eN, iy, eO, bw, eP, eQ, bx, iz, eR, eS, eT int32
	var iA, E, x, by, iB, eU, iC, V, q, eV, iD, eW, iE, eX, iF, eY int32
	var iG, eZ, iH, e0, e1, ad, W, e2, iI, e3, e4, iJ, e5, bz, iK, e6 int32
	var e7, e8, iL, e9, bA, fa, fb, bB, iM, fc, fd, fe, iN, ff, iO, fg int32
	var iP, iQ, fh, iR, iS, e, f, iT, iU, fi, iV, bC, bD, iW, iX, fj int32
	var iY, fk, bE, iZ, aj, bF, ak, bG, fl, bH, fm, i0, i1, bI, bJ, fn int32
	var bK, i2, i3, bL, i4, i5, fo, fp int32
	al = 0
	if l3 == al {
		goto c
	}
	m.StepsLeft = b - 1
	fq = Fn8084(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fs = Fn8080(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = b
	return fs
c:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if fA == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6445(m, l4)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	F = 524304
	m.StepsLeft = b - 1
	i = Fn8066(m, l0)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if i == 0 {
		e = F
		f = al
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn8066(m, l0)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	if l3 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	fK = Fn8067(m, i, l3)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK == 0 {
		e = F
		f = c
		goto b
	}
z:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = fM | 4
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = fN | 4
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fO | 4
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = fP | 4
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = fQ | 4
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = fR | 4
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = fS | 4
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = fT | 4
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fU | 4
	m.StepsLeft = b - 1
	r = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if g == 0 {
		goto A
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f0 = Fn6465(m, r, fY, fZ, l4)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		goto B
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao = an - 1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if f2&4 != 0 {
		goto C
	}
	if an == 0 {
		goto D
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(f4+ao<<2)))
	cf = 0
	cg = 16
	aA = int32(uint32(az) >> (uint(cg) % 32))
	if aA != 0 {
		goto E
	}
	ch = cf
F:
	if aA != 0 {
		goto G
	}
	aB = az
H:
	aC = int32(uint32(aB) >> 8)
	if aC != 0 {
		goto I
	}
	ci = 0
J:
	if aC != 0 {
		goto K
	}
	aD = aB
L:
	aE = int32(uint32(aD) >> 4)
	if aE != 0 {
		goto M
	}
	cj = 0
N:
	if aE != 0 {
		goto O
	}
	aF = aD
P:
	aG = int32(uint32(aF) >> 2)
	if aG != 0 {
		goto Q
	}
	ck = 0
R:
	if aG != 0 {
		goto S
	}
	cl = aF
T:
	y = ao<<5 | base.B2i32(az != cf) | ch | ci | cj | ck + base.B2i32(1 < uint32(cl))
d:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = aH + 2
	m.StepsLeft = b - 1
	f5 = Fn6515(m, g, G)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	f7 = Fn6515(m, h, G)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	f9 = Fn6514(m, g, l2)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 == 0 {
		goto W
	}
	gb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gb | 4
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = aJ - 1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gc&4 != 0 {
		goto X
	}
	if aJ == 0 {
		goto Y
	}
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(ge+aK<<2)))
	cE = 0
	cF = 16
	aW = int32(uint32(aV) >> (uint(cF) % 32))
	if aW != 0 {
		goto Z
	}
	cG = cE
aa:
	if aW != 0 {
		goto ab
	}
	aX = aV
ac:
	aY = int32(uint32(aX) >> 8)
	if aY != 0 {
		goto ad
	}
	cH = 0
ae:
	if aY != 0 {
		goto af
	}
	aZ = aX
ag:
	a0 = int32(uint32(aZ) >> 4)
	if a0 != 0 {
		goto ah
	}
	cI = 0
ai:
	if a0 != 0 {
		goto aj
	}
	a1 = aZ
ak:
	a2 = int32(uint32(a1) >> 2)
	if a2 != 0 {
		goto al
	}
	cJ = 0
am:
	if a2 != 0 {
		goto an
	}
	cK = a1
ao:
	a3 = aK<<5 | base.B2i32(aV != cE) | cG | cH | cI | cJ + base.B2i32(1 < uint32(cK))
e:
	if a3 <= y {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	gg = Fn6478(m, g, g, r, l4)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != 0 {
		goto f
	}
	e = 524291
	f = c
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8548614)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fi = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, e, fi, fi)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bC = f
	bD = al
g:
	m.StepsLeft = b - 1
	Fn8063(m, i)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8064(m, bC)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if l4 != 0 {
		goto ar
	}
h:
	m.StepsLeft = b
	return bD
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8548614)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bM = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 114, bM, bM)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8548614)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 164, bN, bN)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
x:
	e = F
	f = 0
	goto b
y:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	fI = Fn8067(m, i, fH)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI != 0 {
		goto z
	}
	e = F
	f = c
	goto b
A:
	e = 524291
	f = c
	goto b
B:
	e = 524291
	f = c
	goto b
C:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < bX {
		goto as
	}
	cd = am
at:
	if an != 0 {
		goto au
	}
	ce = 0
av:
	y = ce
	goto d
as:
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = f3
	ae = ao
	bY = am
	bZ = bX
	b0 = am
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto ax
	}
	aq = -1
ay:
	b1 = 0
	b2 = 16
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	as = int32(uint32(ar) >> (uint(b2) % 32))
	if as != 0 {
		goto az
	}
	b3 = b1
aA:
	b4 = 0
	if as != 0 {
		goto aB
	}
	at = ar
aC:
	au = int32(uint32(at) >> 8)
	if au != 0 {
		goto aD
	}
	b5 = b4
aE:
	if au != 0 {
		goto aF
	}
	av = at
aG:
	aw = int32(uint32(av) >> 4)
	if aw != 0 {
		goto aH
	}
	b6 = 0
aI:
	if aw != 0 {
		goto aJ
	}
	ax = av
aK:
	ay = int32(uint32(ax) >> 2)
	if ay != 0 {
		goto aL
	}
	b7 = 0
aM:
	if ay != 0 {
		goto aN
	}
	b8 = ax
aO:
	if ae != 0 {
		goto aP
	}
	b9 = b3 | base.B2i32(ar != b4) | b5 | b6 | b7 + base.B2i32(1 < uint32(b8))
aQ:
	ca = (aq^-1)&32 + bY + b9
	cb = 1
	cc = bZ - cb
	if cc != 0 {
		ap = ap + 4
		ae = ae - cb
		bY = ca
		bZ = cc
		b0 = aq
		goto aw
	}
	cd = ca
	goto at
ax:
	aq = b0
	goto ay
az:
	b3 = b2
	goto aA
aB:
	at = as
	goto aC
aD:
	b5 = 8
	goto aE
aF:
	av = au
	goto aG
aH:
	b6 = 4
	goto aI
aJ:
	ax = aw
	goto aK
aL:
	b7 = 2
	goto aM
aN:
	b8 = ay
	goto aO
aP:
	b9 = b1
	goto aQ
au:
	ce = cd
	goto av
D:
	y = 0
	goto d
E:
	ch = cg
	goto F
G:
	aB = aA
	goto H
I:
	ci = 8
	goto J
K:
	aD = aC
	goto L
M:
	cj = 4
	goto N
O:
	aF = aE
	goto P
Q:
	ck = 2
	goto R
S:
	cl = aG
	goto T
U:
	e = 524291
	f = c
	goto b
V:
	e = 524291
	f = c
	goto b
W:
	e = 524291
	f = c
	goto b
f:
	m.StepsLeft = b - 1
	gi = Fn6914(m, g, aH)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	gk = Fn6474(m, h, g, r)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	gm = Fn6914(m, h, aH+1)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm == 0 {
		goto aT
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gp | 4
	m.StepsLeft = b - 1
	gq = Fn6474(m, g, h, r)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq == 0 {
		goto aU
	}
	a4 = 0
	if y < a4 {
		a5 = a4
		goto i
	}
	cL = int32(uint32(y) >> 5)
	gs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gs <= cL {
		a5 = a4
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+cL<<2)))
	a5 = int32(uint32(gu)>>(uint(y)%32)) & 1
i:
	a6 = 0
	gv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gw = m.G0
	H = gw - 16
	if a5 != 0 {
		goto aV
	}
	j = a6
aW:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	cN = j & (cM ^ gv)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cM ^ cN
	gx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gx ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	cP = j & (cO ^ gy)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cO ^ cP
	gz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gz ^ cP
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	cR = j & (cQ ^ gA) & 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cQ ^ cR
	gB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gB ^ cR
	if G <= 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 1 {
		goto aX
	}
	c2 = a6
aY:
	c3 = c2 << 2
	a9 = cS + c3
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	c4 = c3 + cT
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	c6 = j & (c5 ^ gG)
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 ^ c6
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH ^ c6
j:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	m.StepsLeft = b - 1
	gK = Fn6515(m, gI, d)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		goto aZ
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	gN = Fn6515(m, gM, d)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN == 0 {
		goto a0
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gQ = Fn6515(m, gP, d)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ == 0 {
		goto a1
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gT = Fn6515(m, gS, d)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT == 0 {
		goto a2
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	gW = Fn6515(m, gV, d)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		goto a3
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	gZ = Fn6515(m, gY, d)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		goto a4
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	g2 = Fn6515(m, g1, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 == 0 {
		goto a5
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	g5 = Fn6515(m, g4, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 == 0 {
		goto a6
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	g8 = Fn6515(m, g7, d)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 0 {
		goto a7
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ha == 0 {
		goto a8
	}
a9:
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = *(*int32)(unsafe.Add(a, uint32(he)+212))
	if c8 != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	hh = Fn8067(m, c, i)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh == 0 {
		ba = 0
		goto k
	}
	m.StepsLeft = b - 1
	hj = Fn8086(m, l0, l1, c, l4)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ba = base.B2i32(hj != 0)
k:
	if ba == 0 {
		goto bb
	}
	J = 1
	bb = y
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bb {
		goto bd
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = 0
	ia = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ib = m.G0
	R = ib - 16
	if J != 0 {
		goto be
	}
	o = bq
bf:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ef = o & (ee ^ ia)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ee ^ ef
	ic = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ic ^ ef
	eg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	id = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eh = o & (eg ^ id)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = eg ^ eh
	ie = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ie ^ eh
	ei = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ej = o & (ei ^ ig) & 4
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ei ^ ej
	ih = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ih ^ ej
	if d <= 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != 1 {
		goto bg
	}
	eu = bq
bh:
	ev = eu << 2
	bt = ek + ev
	im = *(*int32)(unsafe.Add(a, uint32(bt)))
	ew = ev + el
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ey = o & (ex ^ im)
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex ^ ey
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = in ^ ey
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = 0
	io = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ip = m.G0
	T = ip - 16
	if J != 0 {
		goto bi
	}
	p = bu
bj:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eA = p & (ez ^ io)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ez ^ eA
	iq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = iq ^ eA
	eB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eC = p & (eB ^ ir)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eB ^ eC
	is = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = is ^ eC
	eD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	it = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eE = p & (eD ^ it) & 4
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = eD ^ eE
	iu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iu ^ eE
	if d <= 0 {
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	if d != 1 {
		goto bk
	}
	eP = bu
bl:
	eQ = eP << 2
	bx = eF + eQ
	iz = *(*int32)(unsafe.Add(a, uint32(bx)))
	eR = eQ + eG
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eT = p & (eS ^ iz)
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS ^ eT
	iA = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = iA ^ eT
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = 0
	iB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iC = m.G0
	V = iC - 16
	if J != 0 {
		goto bm
	}
	q = by
bn:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	eV = q & (eU ^ iB)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eU ^ eV
	iD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iD ^ eV
	eW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	eX = q & (eW ^ iE)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eW ^ eX
	iF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = iF ^ eX
	eY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	eZ = q & (eY ^ iG) & 4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eY ^ eZ
	iH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = iH ^ eZ
	if d <= 0 {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	e1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d != 1 {
		goto bo
	}
	fa = by
bp:
	fb = fa << 2
	bB = e0 + fb
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	fc = fb + e1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	fe = q & (fd ^ iM)
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd ^ fe
	iN = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = iN ^ fe
n:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fg = J & (ff ^ iO)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fg ^ ff
	iP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iP ^ fg
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(iQ)+220))
	if fh == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	iR = m.T0[fh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, i, l4)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR != 0 {
		goto br
	}
	e = 136
	f = c
	goto b
X:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cm {
		goto bs
	}
	cC = aI
bt:
	if aJ != 0 {
		goto bu
	}
	cD = 0
bv:
	a3 = cD
	goto e
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = gd
	af = aK
	cn = aI
	co = cm
	cp = aI
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto bx
	}
	aM = -1
by:
	cq = 0
	cr = 16
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = int32(uint32(aN) >> (uint(cr) % 32))
	if aO != 0 {
		goto bz
	}
	cs = cq
bA:
	ct = 0
	if aO != 0 {
		goto bB
	}
	aP = aN
bC:
	aQ = int32(uint32(aP) >> 8)
	if aQ != 0 {
		goto bD
	}
	cu = ct
bE:
	if aQ != 0 {
		goto bF
	}
	aR = aP
bG:
	aS = int32(uint32(aR) >> 4)
	if aS != 0 {
		goto bH
	}
	cv = 0
bI:
	if aS != 0 {
		goto bJ
	}
	aT = aR
bK:
	aU = int32(uint32(aT) >> 2)
	if aU != 0 {
		goto bL
	}
	cw = 0
bM:
	if aU != 0 {
		goto bN
	}
	cx = aT
bO:
	if af != 0 {
		goto bP
	}
	cy = cs | base.B2i32(aN != ct) | cu | cv | cw + base.B2i32(1 < uint32(cx))
bQ:
	cz = (aM^-1)&32 + cn + cy
	cA = 1
	cB = co - cA
	if cB != 0 {
		aL = aL + 4
		af = af - cA
		cn = cz
		co = cB
		cp = aM
		goto bw
	}
	cC = cz
	goto bt
bx:
	aM = cp
	goto by
bz:
	cs = cr
	goto bA
bB:
	aP = aO
	goto bC
bD:
	cu = 8
	goto bE
bF:
	aR = aQ
	goto bG
bH:
	cv = 4
	goto bI
bJ:
	aT = aS
	goto bK
bL:
	cw = 2
	goto bM
bN:
	cx = aU
	goto bO
bP:
	cy = cq
	goto bQ
bu:
	cD = cC
	goto bv
Y:
	a3 = 0
	goto e
Z:
	cG = cF
	goto aa
ab:
	aX = aW
	goto ac
ad:
	cH = 8
	goto ae
af:
	aZ = aY
	goto ag
ah:
	cI = 4
	goto ai
aj:
	a1 = a0
	goto ak
al:
	cJ = 2
	goto am
an:
	cK = a2
	goto ao
ap:
	gf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(gf != 0) == 0 {
		goto f
	}
	goto aq
aR:
	e = 524291
	f = c
	goto b
aS:
	e = 524291
	f = c
	goto b
aT:
	e = 524291
	f = c
	goto b
aU:
	e = 524291
	f = c
	goto b
aV:
	j = -1
	goto aW
aX:
	X = cT
	I = cS
	cU = a6
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	cW = j & (cV ^ gC)
	*(*int32)(unsafe.Add(a, uint32(X))) = cV ^ cW
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gD ^ cW
	cX = 4
	a7 = I + cX
	gE = *(*int32)(unsafe.Add(a, uint32(a7)))
	cY = X + cX
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	c0 = j & (cZ ^ gE)
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ ^ c0
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gF ^ c0
	c1 = 8
	a8 = cU + 2
	if G&2147483646 != a8 {
		X = X + c1
		I = I + c1
		cU = a8
		goto bR
	}
	if G&1 == 0 {
		goto j
	}
	c2 = a8
	goto aY
aZ:
	e = 524291
	f = c
	goto b
a0:
	e = 524291
	f = c
	goto b
a1:
	e = 524291
	f = c
	goto b
a2:
	e = 524291
	f = c
	goto b
a3:
	e = 524291
	f = c
	goto b
a4:
	e = 524291
	f = c
	goto b
a5:
	e = 524291
	f = c
	goto b
a6:
	e = 524291
	f = c
	goto b
a7:
	e = 524291
	f = c
	goto b
a8:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(hb)+108))
	if c7 == 0 {
		e = F
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	hc = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l4)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc == 0 {
		e = F
		f = c
		goto b
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	hf = m.T0[c8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, i, l4)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ba = hf
	goto k
bb:
	e = 153
	f = c
	goto b
bd:
	ag = bb - 1
	bc = 0
	if ag < bc {
		ah = bc
		goto o
	}
	c9 = int32(uint32(ag) >> 5)
	hl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hl <= c9 {
		ah = bc
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+c9<<2)))
	ah = int32(uint32(hn)>>(uint(ag)%32)) & 1
o:
	ai = J ^ ah
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = 0
	ho = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hp = m.G0
	K = hp - 16
	if ai != 0 {
		goto bS
	}
	k = bd
bT:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	db = k & (da ^ ho)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = da ^ db
	hq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hq ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dd = k & (dc ^ hr)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dc ^ dd
	hs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hs ^ dd
	de = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	df = k & (de ^ ht) & 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = de ^ df
	hu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = hu ^ df
	if d <= 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if d != 1 {
		goto bU
	}
	dq = bd
bV:
	dr = dq << 2
	bg = dg + dr
	hz = *(*int32)(unsafe.Add(a, uint32(bg)))
	ds = dr + dh
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	du = k & (dt ^ hz)
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt ^ du
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = hA ^ du
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = 0
	hB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hC = m.G0
	N = hC - 16
	if ai != 0 {
		goto bW
	}
	l = bh
bX:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dw = l & (dv ^ hB)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dv ^ dw
	hD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hD ^ dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dy = l & (dx ^ hE)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dx ^ dy
	hF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hF ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dA = l & (dz ^ hG) & 4
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dz ^ dA
	hH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hH ^ dA
	if d <= 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if d != 1 {
		goto bY
	}
	dL = bh
bZ:
	dM = dL << 2
	bk = dB + dM
	hM = *(*int32)(unsafe.Add(a, uint32(bk)))
	dN = dM + dC
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dP = l & (dO ^ hM)
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO ^ dP
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hN ^ dP
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = 0
	hO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hP = m.G0
	P = hP - 16
	if ai != 0 {
		goto b0
	}
	n = bl
b1:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dR = n & (dQ ^ hO)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dQ ^ dR
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = hQ ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dT = n & (dS ^ hR)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dS ^ dT
	hS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hS ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dV = n & (dU ^ hT) & 4
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dU ^ dV
	hU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hU ^ dV
	if d <= 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != 1 {
		goto b2
	}
	d6 = bl
b3:
	d7 = d6 << 2
	bo = dW + d7
	hZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	d8 = d7 + dX
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	ea = n & (d9 ^ hZ)
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9 ^ ea
	h0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = h0 ^ ea
r:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = ai & (eb ^ h1)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ec ^ eb
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h2 ^ ec
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(h3)+216))
	if ed != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	h6 = Fn8085(m, l0, c, l1, c, l4)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 == 0 {
		bp = 0
		goto s
	}
	m.StepsLeft = b - 1
	h8 = Fn8086(m, l0, l1, l1, l4)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	bp = h8
s:
	if bp != 0 {
		J = ah
		bb = ag
		goto bc
	}
	e = 162
	f = c
	goto b
bS:
	k = -1
	goto bT
bU:
	Y = dh
	L = dg
	di = bd
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dk = k & (dj ^ hv)
	*(*int32)(unsafe.Add(a, uint32(Y))) = dj ^ dk
	hw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = hw ^ dk
	dl = 4
	be = L + dl
	hx = *(*int32)(unsafe.Add(a, uint32(be)))
	dm = Y + dl
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	do = k & (dn ^ hx)
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn ^ do
	hy = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = hy ^ do
	dp = 8
	bf = di + 2
	if d&2147483646 != bf {
		Y = Y + dp
		L = L + dp
		di = bf
		goto b5
	}
	if d&1 == 0 {
		goto p
	}
	dq = bf
	goto bV
bW:
	l = -1
	goto bX
bY:
	Z = dC
	O = dB
	dD = bh
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(O)))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dF = l & (dE ^ hI)
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE ^ dF
	hJ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = hJ ^ dF
	dG = 4
	bi = O + dG
	hK = *(*int32)(unsafe.Add(a, uint32(bi)))
	dH = Z + dG
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dJ = l & (dI ^ hK)
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI ^ dJ
	hL = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hL ^ dJ
	dK = 8
	bj = dD + 2
	if d&2147483646 != bj {
		Z = Z + dK
		O = O + dK
		dD = bj
		goto b6
	}
	if d&1 == 0 {
		goto q
	}
	dL = bj
	goto bZ
b0:
	n = -1
	goto b1
b2:
	aa = dX
	Q = dW
	dY = bl
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(Q)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d0 = n & (dZ ^ hV)
	*(*int32)(unsafe.Add(a, uint32(aa))) = dZ ^ d0
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = hW ^ d0
	d1 = 4
	bm = Q + d1
	hX = *(*int32)(unsafe.Add(a, uint32(bm)))
	d2 = aa + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d4 = n & (d3 ^ hX)
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 ^ d4
	hY = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = hY ^ d4
	d5 = 8
	bn = dY + 2
	if d&2147483646 != bn {
		aa = aa + d5
		Q = Q + d5
		dY = bn
		goto b7
	}
	if d&1 == 0 {
		goto r
	}
	d6 = bn
	goto b3
b4:
	m.StepsLeft = b - 1
	h4 = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, i, l4)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	bp = h4
	goto s
be:
	o = -1
	goto bf
bg:
	ab = el
	S = ek
	em = bq
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eo = o & (en ^ ii)
	*(*int32)(unsafe.Add(a, uint32(ab))) = en ^ eo
	ij = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ij ^ eo
	ep = 4
	br = S + ep
	ik = *(*int32)(unsafe.Add(a, uint32(br)))
	eq = ab + ep
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	es = o & (er ^ ik)
	*(*int32)(unsafe.Add(a, uint32(eq))) = er ^ es
	il = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = il ^ es
	et = 8
	bs = em + 2
	if d&2147483646 != bs {
		ab = ab + et
		S = S + et
		em = bs
		goto b8
	}
	if d&1 == 0 {
		goto l
	}
	eu = bs
	goto bh
bi:
	p = -1
	goto bj
bk:
	ac = eG
	U = eF
	eH = bu
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = *(*int32)(unsafe.Add(a, uint32(U)))
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eJ = p & (eI ^ iv)
	*(*int32)(unsafe.Add(a, uint32(ac))) = eI ^ eJ
	iw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iw ^ eJ
	eK = 4
	bv = U + eK
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	eL = ac + eK
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eN = p & (eM ^ ix)
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM ^ eN
	iy = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy ^ eN
	eO = 8
	bw = eH + 2
	if d&2147483646 != bw {
		ac = ac + eO
		U = U + eO
		eH = bw
		goto b9
	}
	if d&1 == 0 {
		goto m
	}
	eP = bw
	goto bl
bm:
	q = -1
	goto bn
bo:
	ad = e1
	W = e0
	e2 = by
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(W)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e4 = q & (e3 ^ iI)
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3 ^ e4
	iJ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = iJ ^ e4
	e5 = 4
	bz = W + e5
	iK = *(*int32)(unsafe.Add(a, uint32(bz)))
	e6 = ad + e5
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e8 = q & (e7 ^ iK)
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7 ^ e8
	iL = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iL ^ e8
	e9 = 8
	bA = e2 + 2
	if d&2147483646 != bA {
		ad = ad + e9
		W = W + e9
		e2 = bA
		goto ca
	}
	if d&1 == 0 {
		goto n
	}
	fa = bA
	goto bp
bq:
	bC = c
	bD = 1
	goto g
br:
	bC = c
	bD = 1
	goto g
ar:
	fj = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fj != 0 {
		goto cb
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	fk = iY - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = fk
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	iZ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(iZ+fk<<2)))
	if uint32(bE) <= uint32(aj) {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ak = bE - aj
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bF - ak
	bG = 1
	fl = (bF - bG) & 15
	if ak&bG == 0 {
		bI = ak
		bJ = fl
		goto u
	}
	bH = 1
	fm = ak - bH
	if bF&15 != bH {
		bI = fm
		bJ = fl - bH
		goto u
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = i1
	bI = fm
	bJ = 15
u:
	if bE == aj+bG {
		goto t
	}
	fn = bI
	bK = bJ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto cd
	}
	bL = bK - 1
ce:
	if bL != 0 {
		goto cf
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = i5
	fo = 15
cg:
	fp = fn - 2
	if fp != 0 {
		fn = fp
		bK = fo
		goto cc
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = aj
	goto h
cb:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = fj - 1
	goto h
cd:
	i2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = i3
	bL = 15
	goto ce
cf:
	fo = bL - 1
	goto cg
}
func Fn7102(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var x, a5, b, Z, aa, ab, q, k, a6, C, y, ac, ad, D, l, e int32
	var d, E, F, ae, af, r, a7, ag, a8, a9, ah, g, G, z, H, ai int32
	var ba, bb, s, aj, I, ak, al, am, bc, an, bd, be, J, ao, bf, ap int32
	var K, bg, aq, bh, ar, A, as, at, au, av, aw, bi, bj, bk, bl, h int32
	var i, ax, n, L, bm, B, N, o, bn, ay, t, u, O, f, az, bo int32
	var bp, aA, bq, br, P, aB, bs, Q, bt, bu, aC, bv, bw, aD, bx, by int32
	var R, bz, aE, aF, bA, bB, S, aG, T, aH, U, aI, bC, bD, bE, v int32
	var V, w, W, bF, aJ, aK, aL, bG, aM, bH, aN, bI, bJ, bK, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, bL, aW, aX, aY, aZ, bM, X, a0, bN, a1 int32
	var a2, a3, bO, Y, a4, c int32
	var p, bP, bQ, bR, bS, bT, bU int64
	x = 0
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch Z - 23 {
	case 0:
		aa = 5
		ab = 13
		q = 6
		goto d
	case 1:
		goto k
	default:
		c = x
	}
a:
	m.G0 = b + 48
	m.StepsLeft = j
	return c
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < ab {
		c = x
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = a6 & 256
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = 1
	ad = 0
	D = ad
	l = ad
	e = x
	d = x
	E = Z
l:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	F = l + y
	ae = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if C|base.B2i32(l != aa<<(uint(ac)%32)) != 0 {
		goto e
	}
	af = ae & 255
	switch af - 43 {
	case 0, 2:
		n = l
		L = E
		goto f
	case 1:
		goto e
	default:
	}
	if af == 90 {
		n = l
		L = E
		goto f
	}
e:
	r = 0
	if base.B2i32(base.B2i32(uint32(ae-48) < 10) == 0)|base.B2i32(l == k-ac) != 0 {
		c = r
		goto a
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ag = F + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(base.B2i32(uint32(a8-48) < 10) == 0)|base.B2i32(l == k-2) != 0 {
		c = r
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	ah = a9 + a7*10
	g = ah - 528
	G = D + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 23 {
		goto m
	}
	H = D
n:
	ai = H << 2
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48])))
	if g < ba {
		c = r
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	if bb < g {
		c = r
		goto a
	}
	s = ah - 480
	switch H {
	case 0:
		goto o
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
	default:
		h = e
		i = d
	}
b:
	ax = l + 2
	if G != q {
		D = G
		l = ax
		e = h
		d = i
		E = z
		goto l
	}
	n = ax
	L = z
f:
	if L != 24 {
		t = n
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	if bm != 46 {
		t = n
		goto g
	}
	B = 0
	if C != 0 {
		c = B
		goto a
	}
	N = n | 1
	if k <= N {
		c = B
		goto a
	}
	o = 0
v:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(o+(N+y)))))
	if uint32(bn-48) < 10 {
		goto w
	}
	if base.B2i32(o == 0)|base.B2i32(n^-1+k == o) != 0 {
		c = B
		goto a
	}
	t = o + N
g:
	u = t + y
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 90 {
		goto x
	}
	if t+1 != k {
		c = 0
		goto a
	}
c:
	a4 = 1
	if l0 == 0 {
		c = a4
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	c = a4
	goto a
k:
	aa = 6
	ab = 15
	q = 7
	goto d
m:
	H = G
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = e
	i = d
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = e
	i = d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = e
	i = d
	goto b
r:
	if d == 1 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[50])))
	J = be
h:
	if J < g {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	ao = 2
	bf = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ao)%32))+uint32(_consts[51])))
	ap = s + bf - 49
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	if ao <= d {
		goto z
	}
	A = e + 1899
	as = d + 14
A:
	at = 100
	au = base.I32_div_s(A, at)
	av = A - au*at
	aw = 5
	bi = base.I32_div_s(as*13, aw)
	bj = base.I32_div_s(A, int32(400))
	bk = base.I32_div_s(base.I32_extend8_s(av), int32(4))
	bl = base.I32_rem_s(av+(s+bi)+bj+au*aw+base.I32_extend8_s(bk)-42, int32(7))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	h = e
	i = d
	goto b
q:
	al = s - 49
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	h = e
	i = al
	goto b
p:
	if z == 23 {
		goto B
	}
	ak = g + e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	h = ak
	i = d
	goto b
o:
	aj = g*100 - 1900
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	h = aj
	i = d
	goto b
B:
	if s < 98 {
		goto C
	}
	I = g
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	h = I
	i = d
	goto b
C:
	I = s + 52
	goto D
y:
	am = e + 1900
	bc = base.I32_rem_s(am, int32(400))
	if bc == 0 {
		J = 29
		goto h
	}
	an = 0
	bd = base.I32_rem_s(am, int32(100))
	J = base.B2i32(e&3 == an)&base.B2i32(bd != an) | 28
	goto h
z:
	K = e + 1900
	bg = base.I32_rem_s(K, int32(400))
	if bg != 0 {
		goto E
	}
	ar = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + ap
	A = K
	as = d + 2
	goto A
E:
	aq = 0
	bh = base.I32_rem_s(K, int32(100))
	ar = base.B2i32(e&3 == aq) & base.B2i32(bh != aq)
	goto F
w:
	ay = o + 1
	if n^-1+k != ay {
		o = ay
		goto v
	}
	c = B
	goto a
x:
	f = 0
	if C != 0 {
		c = f
		goto a
	}
	switch O - 43 {
	case 0, 2:
	default:
		c = f
		goto a
	}
	if t+5 != k {
		c = f
		goto a
	}
	az = u + 1
	bo = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(uint32(bo-48) < 10) == 0 {
		c = f
		goto a
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	aA = u + 2
	bq = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(uint32(bq-48) < 10) == 0 {
		c = f
		goto a
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	P = br + bp*10 - 528
	aB = q + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs == 23 {
		goto G
	}
	Q = q
H:
	bt = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[48])))
	if P < bt {
		c = f
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[49])))
	if bu < P {
		c = f
		goto a
	}
	aC = u + 3
	bv = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(uint32(bv-48) < 10) == 0 {
		c = f
		goto a
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	aD = u + 4
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if base.B2i32(uint32(bx-48) < 10) == 0 {
		c = f
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	R = by + bw*10 - 528
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bz == 23 {
		goto I
	}
	aE = aB
J:
	aF = aE << 2
	bA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	if R < bA {
		c = f
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	if bB < R {
		c = f
		goto a
	}
	if l0 == 0 {
		goto c
	}
	S = R*60 + P*3600
	if S == 0 {
		goto c
	}
	aG = 0
	if O == 45 {
		goto K
	}
	T = aG - S
L:
	aH = 86400
	U = base.I32_div_s(T, aH)
	aI = U + aG
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = bC + (U*-86400 + T + bD*3600 + bE*60)
	if aH <= v {
		goto M
	}
	if 0 <= v {
		V = aI
		w = v
		goto i
	}
	V = aI - 1
	w = v + 86400
i:
	W = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = 12
	aL = base.I32_div_s(aJ-13, aK)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = aL + bG
	bH = base.I32_div_s(aM*1461+9788700, int32(4))
	aN = 367
	bI = base.I32_div_s((aJ+aL*-12)*aN-aN, aK)
	bJ = base.I32_div_s(aM+6800, int32(100))
	bK = base.I32_div_s(bJ*3, int32(-4))
	aO = V + bF + bH + bI + bK - 32075
	if aO < W {
		Y = W
		goto j
	}
	aP = aO + 68569
	aQ = 2
	aR = 146097
	aS = base.I32_div_u_s(aP<<(uint(aQ)%32), aR)
	aT = aP - int32(uint32(aS*aR+3)>>(uint(aQ)%32))
	aU = 4000
	aV = base.I32_div_s(aT*aU+aU, int32(1461001))
	bL = base.I32_div_s(aV*1461, int32(-4))
	aW = aT + bL + 31
	aX = aW * 80
	aY = base.I32_div_s(aX, int32(26917))
	aZ = aS*100 + aV + aY
	if uint32(aZ-14900) < 4294959196 {
		Y = W
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ - 6800
	bM = base.I32_div_s(w, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	X = 60
	a0 = base.I32_div_s(w, X)
	bN = base.I32_rem_s(a0, X)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	a1 = 1
	a2 = 2447
	a3 = base.I32_div_s(aX, a2)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + aY*-12 + a1
	*(*int32)(unsafe.Add(a, uint32(b))) = w - a0*X
	bO = base.I32_div_s(a3*a2, int32(-80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + aW
	Y = a1
j:
	if Y != 0 {
		goto c
	}
	c = f
	goto a
G:
	Q = aB
	goto H
I:
	aE = q + 2
	goto J
K:
	T = S
	goto L
M:
	V = U + 1
	w = v - 86400
	goto i
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, a3, d, S, s, T, a4, U, V, t, W, u, X, a5, Y, Z int32
	var v, a6, a7, aa, a8, a9, ba, ab, bb, ac, bc, o, ad, w, ae, bd int32
	var af, ag, x, be, bf, ah, y, ai, bg, aj, ak, p, bh, bi, bj, bk int32
	var al, bl, bm, bn, z, bo, am, A, an, bp, ao, ap, B, aq, C, ar int32
	var bq, as, at, D, br, bs, au, bt, bu, bv, bw, av, bx, g, E, by int32
	var bz, aw, bA, bB, n, c, bC, ax, F, G, ay, az, H, aA, bD, aB int32
	var aC, I, bE, bF, bG, bH, bI, bJ, bK, aD, e, bL, bM, bN, f, bO int32
	var bP, bQ, bR, bS, aE, bT, aF, bU, aG, bV, bW, aH, bX, bY, aI, bZ int32
	var b0, aJ, b1, b2, aK, J, b3, b4, b5, K, aL, b6, b7, b8, L, b9 int32
	var ca, cb, cc, aM, cd, aN, aO, ce, cf, cg, ch, ci, cj, aP, ck, cl int32
	var cm, cn, co, cp, cq, aQ, cr, cs, ct, cu, cv, aR, cw, cx, aS, cy int32
	var cz, cA, aT, cB, aU, cC, aV, cD, cE, cF, aW, cG, aX, cH, aY, cI int32
	var N, O, P, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, q int32
	var r, aZ, Q, R, h, i, j, k, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, a0, a1, c8, a2 int32
	_ = cm
	l = 0
	a3 = m.G0
	d = a3 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l
	if l0 != 0 {
		goto z
	}
	a2 = l
A:
	m.G0 = d + 48
	m.StepsLeft = a
	return a2
z:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	if S == 0 {
		goto g
	}
	s = l1
	T = S
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a4 = Fn23706(m, 8602976, T)
	b = m.M
	a = m.StepsLeft
	if a4 == 0 {
		goto C
	}
	U = s + 20
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	if V != 0 {
		s = U
		T = V
		goto B
	}
g:
	t = 0
D:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	if W == 0 {
		goto h
	}
	u = l1
	X = W
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a5 = Fn23706(m, 8732752, X)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto F
	}
	Y = u + 20
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	if Z != 0 {
		u = Y
		X = Z
		goto E
	}
h:
	v = 0
G:
	if t == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	a6 = Fn6732(m, t, d+32)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = 0
	if base.B2i32(a6 == aa)|base.B2i32(v == aa) != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	a8 = Fn6732(m, v, d+28)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto H
	}
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ab, 8800287)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786690, ac, ac)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Q = ab
j:
	R = 0
	h = R
	i = Q
	j = R
	k = R
b:
	cV = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	Fn6511(m, cV)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	Fn6511(m, cX)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	Fn6511(m, cZ)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	Fn6509(m, c1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn6509(m, c3)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, i, 3728)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, j, 3728)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, h, 3728)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a0 = k
	a1 = 0
I:
	m.StepsLeft = a - 1
	Fn6444(m, a0)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a2 = a1
	goto A
C:
	t = s
	goto D
F:
	v = u
	goto G
H:
	o = 0
	if l2 == o {
		g = l
		E = l
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ad == 0 {
		goto k
	}
	w = l1
	ae = ad
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bd = Fn23706(m, 8554704, ae)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		goto K
	}
	af = w + 20
	ag = *(*int32)(unsafe.Add(b, uint32(af)))
	if ag != 0 {
		w = af
		ae = ag
		goto J
	}
k:
	x = 0
L:
	if x != 0 {
		goto M
	}
N:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ah == 0 {
		goto l
	}
	y = l1
	ai = ah
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bg = Fn23706(m, 8790547, ai)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		goto P
	}
	aj = y + 20
	ak = *(*int32)(unsafe.Add(b, uint32(aj)))
	if ak != 0 {
		y = aj
		ai = ak
		goto O
	}
l:
	p = 0
Q:
	if p == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	bh = Fn6732(m, p, d+24)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786690, al, al)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		Q = o
		goto j
	}
a:
	m.StepsLeft = a
	return 0
n:
	Q = o
	goto j
c:
	aZ = 0
	h = aZ
	i = q
	j = aZ
	k = r
	goto b
e:
	by = *(*int32)(unsafe.Add(b, uint32(d)+32))
	bz = *(*int32)(unsafe.Add(b, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	bA = Fn8696(m, l0, by, bz, aw)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		q = o
		r = g
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = n
	if aw == n {
		N = n
		O = o
		P = n
		goto o
	}
	m.StepsLeft = a - 1
	c = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if c == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(b, _consts[52]))
	if ax != 0 {
		goto S
	}
T:
	m.StepsLeft = a - 1
	e = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bM = Fn7906(m, e, l1, 45659296)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		h = n
		i = c
		j = e
		k = g
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bP = Fn7906(m, f, l1, 45659344)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		h = f
		i = c
		j = e
		k = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if bR == 0 {
		goto f
	}
	if e == 0 {
		goto U
	}
	bS = *(*int32)(unsafe.Add(b, uint32(e)))
	aE = bS
V:
	if aE != 0 {
		goto f
	}
	if f == 0 {
		goto W
	}
	bT = *(*int32)(unsafe.Add(b, uint32(f)))
	aF = bT
X:
	if aF != 0 {
		goto f
	}
	if c == 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(b, uint32(c)))
	aG = bU
Z:
	if aG <= 1 {
		goto aa
	}
	if c == 0 {
		goto ab
	}
	bY = *(*int32)(unsafe.Add(b, uint32(c)))
	aI = bY
ac:
	if E|base.B2i32(aI < 3) == 0 {
		goto ad
	}
	if c == 0 {
		goto ae
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(c)))
	aK = b2
af:
	if aK == 2 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	cm = Fn6508(m, cl)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
	}
	m.StepsLeft = a - 1
	cn = Fn7882(m, l0, c, e, f)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto ah
	}
	m.StepsLeft = a - 1
	cs = Fn8709(m, l0, c, e, f)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, aR, aR)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
K:
	x = w
	goto L
M:
	m.StepsLeft = a - 1
	be = Fn6717(m, x, d+20)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto n
	}
	goto N
m:
	bm = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if bm == 0 {
		g = l
		E = p
		goto e
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	z = Fn6440(m, bn)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if z == 0 {
		goto n
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(b, uint32(l1)))
	if am == 0 {
		goto p
	}
	A = l1
	an = am
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bp = Fn23706(m, 8949702, an)
	b = m.M
	a = m.StepsLeft
	if bp == 0 {
		goto aj
	}
	ao = A + 20
	ap = *(*int32)(unsafe.Add(b, uint32(ao)))
	if ap != 0 {
		A = ao
		an = ap
		goto ai
	}
p:
	B = 0
ak:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aq == 0 {
		goto q
	}
	C = l1
	ar = aq
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bq = Fn23706(m, 8940637, ar)
	b = m.M
	a = m.StepsLeft
	if bq == 0 {
		goto am
	}
	as = C + 20
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	if at != 0 {
		C = as
		ar = at
		goto al
	}
q:
	D = 0
an:
	if B == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	br = Fn6732(m, B, d+40)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	au = 0
	if base.B2i32(br == au)|base.B2i32(D == au) != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	bt = Fn6732(m, D, d+36)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		g = z
		E = p
		goto e
	}
r:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786690, av, av)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	q = o
	r = z
	goto c
P:
	p = y
	goto Q
aj:
	B = A
	goto ak
am:
	D = C
	goto an
o:
	m.StepsLeft = a - 1
	cJ = Fn8711(m, l0)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	Fn6509(m, cO)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn6509(m, cQ)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, O)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, P)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, N)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a0 = g
	a1 = 1
	goto I
R:
	h = n
	i = 0
	j = n
	k = g
	goto b
S:
	F = 45659252
	G = ax
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 0
	if base.B2i32(l1 == ay)|base.B2i32(G == ay) != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)))
	if az == 0 {
		goto s
	}
	H = l1
	aA = az
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bD = Fn23706(m, G, aA)
	b = m.M
	a = m.StepsLeft
	if bD == 0 {
		goto ar
	}
	aB = H + 20
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	if aC != 0 {
		H = aB
		aA = aC
		goto aq
	}
s:
	I = 0
as:
	if I == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = 0
	m.StepsLeft = a - 1
	bE = Fn6732(m, I, d+44)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		q = c
		r = g
		goto c
	}
	bG = *(*int32)(unsafe.Add(b, uint32(d)+44))
	m.StepsLeft = a - 1
	bH = Fn6273(m, c, bG)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(d)+44))
	m.StepsLeft = a - 1
	Fn6509(m, bJ)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = c
	r = g
	goto c
t:
	aD = *(*int32)(unsafe.Add(b, uint32(F)))
	if aD != 0 {
		F = F + 4
		G = aD
		goto ap
	}
	goto T
ar:
	I = H
	goto as
d:
	if c == 0 {
		goto at
	}
	cA = *(*int32)(unsafe.Add(b, uint32(c)))
	aT = cA
au:
	if aT != 0 {
		goto u
	}
	if e == 0 {
		goto av
	}
	cB = *(*int32)(unsafe.Add(b, uint32(e)))
	aU = cB
aw:
	if aU != 0 {
		goto u
	}
	if f == 0 {
		goto ax
	}
	cC = *(*int32)(unsafe.Add(b, uint32(f)))
	aV = cC
ay:
	if aV == 0 {
		N = f
		O = c
		P = e
		goto o
	}
u:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c == 0 {
		goto az
	}
	cF = *(*int32)(unsafe.Add(b, uint32(c)))
	aW = cF
aA:
	if e == 0 {
		goto aB
	}
	cG = *(*int32)(unsafe.Add(b, uint32(e)))
	aX = cG
aC:
	if f == 0 {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(b, uint32(f)))
	aY = cH
aE:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aY
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aX
	*(*int32)(unsafe.Add(b, uint32(d))) = aW
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, 9025576, d)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
f:
	if c == 0 {
		goto aF
	}
	cx = *(*int32)(unsafe.Add(b, uint32(c)))
	aS = cx
aG:
	if aS == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	cy = Fn8709(m, l0, c, e, f)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		h = f
		i = c
		j = e
		k = g
		goto b
	}
	goto d
U:
	aE = -1
	goto V
W:
	aF = -1
	goto X
Y:
	aG = -1
	goto Z
aa:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786690, aH, aH)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
ab:
	aI = -1
	goto ac
ad:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786690, aJ, aJ)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
ae:
	aK = -1
	goto af
ag:
	J = 0
	if base.B2i32(c == J)|0 != 0 {
		K = J
		goto v
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(c)))
	if b3 <= J {
		K = 0
		goto v
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(b, uint32(b4+0)))
	K = b5
v:
	aL = 0
	if base.B2i32(c == aL)|0 != 0 {
		L = aL
		goto w
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(c)))
	if b6 <= 1 {
		L = 0
		goto w
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(b, uint32(b7+4)))
	L = b8
w:
	m.StepsLeft = a - 1
	b9 = Fn8697(m, l0, K, L)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto aH
	}
	if c == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)))
	if aN == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aN - 1
x:
	if c == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(b, uint32(c)))
	if aO == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aO - 1
y:
	ce = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	cf = Fn6508(m, ce)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cg = Fn7876(m, l0, cf, 0, g)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, aP, aP)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
aH:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, aM, aM)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
ah:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, aQ, aQ)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	h = f
	i = c
	j = e
	k = g
	goto b
aF:
	aS = -1
	goto aG
at:
	aT = -1
	goto au
av:
	aU = -1
	goto aw
ax:
	aV = -1
	goto ay
az:
	aW = -1
	goto aA
aB:
	aX = -1
	goto aC
aD:
	aY = -1
	goto aE
ao:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800287)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 4, 171, 9024755, 0)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = N
	i = O
	j = P
	k = g
	goto b
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	t := m.StepsLeft
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	a := m.M
	var v, N, x, O, b, P, z, Q, C, D, E, R, S, T, U, V int32
	var F, c, e, u, f, d, g, h, i, j, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, k int32
	var l, n, o, p, q, r, s, aX, aY, aZ, a0, a1, w, a2, a3, a4 int32
	var G, H, a5, a6, a7, a8, a9, I, ba, J, bb, K, bc, bd, L, A int32
	var be, bf, bg, bh, B, y int32
	_, _ = bc, bf
	v = 0
	N = m.G0
	x = N - 16
	m.G0 = x
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = t - 1
	b = Fn11755(m, 132, 9059171, v)
	a = m.M
	t = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if b == 0 {
		y = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	m.StepsLeft = t - 1
	z = Fn6757(m, l1)
	a = m.M
	t = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if z == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	F = 0
	c = F
	e = F
	u = O
	f = v
	d = v
	g = v
	h = v
	i = v
	j = v
j:
	t--
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	switch W {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	default:
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 40:
		goto E
	case 41:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 44:
		goto I
	case 45:
		goto J
	case 46:
		goto K
	}
a:
	c = k
	e = l
	u = u + 8
	f = n
	d = o
	g = p
	h = q
	i = r
	j = s
	goto j
c:
	m.G0 = x + 16
	m.StepsLeft = t
	return y
b:
	m.StepsLeft = t
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C - D
	if D < C {
		y = v
		goto c
	}
	E = 0
	m.StepsLeft = t - 1
	Fn11758(m, E, 9059171, E)
	a = m.M
	t = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = t - 1
	Fn11509(m, S)
	a = m.M
	t = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = t - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	t = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	y = v
	goto c
k:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 == 0 {
		goto d
	}
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = -3
	if base.B2i32(a1 == 0)|i&w|(j&w|g&w)|(f&w|(h&w|e&w)) != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 != 0 {
		goto f
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G - H
	if G <= H {
		goto L
	}
g:
	m.StepsLeft = t - 1
	Fn11750(m)
	a = m.M
	t = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	I = 0
	m.StepsLeft = t - 1
	Fn11751(m, 9059171, I, 8607032)
	a = m.M
	t = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	J = 0
	m.StepsLeft = t - 1
	Fn11752(m, 6, 193, J, J)
	a = m.M
	t = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	y = I
	goto c
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	k = c
	l = e
	n = f + base.B2i32(d == 0)
	o = d + 1
	p = g
	q = h
	r = i
	s = j
	goto a
H:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	k = c
	l = e
	n = f + base.B2i32(d == 0)
	o = d + 1
	p = g
	q = h
	r = i
	s = j
	goto a
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	k = c
	l = e
	n = f + 1
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
J:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	k = c + 1
	l = e + base.B2i32(c == 0)
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
F:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	k = c + 1
	l = e + base.B2i32(c == 0)
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
E:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	k = c
	l = e + 1
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
I:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
A:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j + 1
	goto a
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j + 1
	goto a
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i + 1
	s = j
	goto a
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i + 1
	s = j
	goto a
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ap != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h + 1
	r = i
	s = j
	goto a
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h + 1
	r = i
	s = j
	goto a
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	k = c
	l = e
	n = f
	o = d
	p = g + 1
	q = h
	r = i
	s = j
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	k = c
	l = e
	n = f
	o = d
	p = g + 1
	q = h
	r = i
	s = j
	goto a
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	K = 0
	if l2 == K {
		B = K
		goto h
	}
	m.StepsLeft = t - 1
	bc = Fn11512(m, l2)
	a = m.M
	t = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = A
	if L == A {
		B = A
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = t - 1
	bf = Fn8868(m, L, be, 3886, x+12)
	a = m.M
	t = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	B = bh
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	y = b
	goto c
L:
	m.StepsLeft = t - 1
	Fn11758(m, z, 9059171, 0)
	a = m.M
	t = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = t - 1
	Fn11509(m, a6)
	a = m.M
	t = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	m.StepsLeft = t - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	t = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aO, c, p, x, X, y, aP, Y, aQ, Z, aR, aa, aS, ab, ac int32
	var z, A, B, aT, aU, aV, q, ad, aW, r, s, aX, aY, aZ, ae, a0 int32
	var a1, a2, af, a3, ag, ah, a4, ai, a5, C, t, u, D, aj, E, a6 int32
	var ak, a7, al, a8, am, an, d, k, a9, h, ao, ap, ba, bb, bc, aq int32
	var e, bd, ar, be, bf, bg, as, l, F, G, H, bh, I, at, i, au int32
	var av, J, v, w, j, bi, K, bj, aw, ax, ay, L, bk, N, O, P int32
	var az, aA, aB, Q, aC, R, aD, aE, aF, aG, aH, aI, aJ, bl, aK, bm int32
	var bn, bo, aL, bp, bq, br, S, bs, n, bt, bu, aM, bv, o int32
	var f, g, T, bw, U, V, bx, by, bz, aN int64
	W = 0
	f = 0
	aO = m.G0
	c = aO - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 64
	p = W
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l2 + p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == 0 {
		goto d
	}
	y = c + 24 + p
	aP = X & 223
	*(*uint8)(unsafe.Add(a, uint32(y+8))) = uint8(aP)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if Y == 0 {
		goto d
	}
	aQ = Y & 223
	*(*uint8)(unsafe.Add(a, uint32(y+9))) = uint8(aQ)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	if Z == 0 {
		goto d
	}
	aR = Z & 223
	*(*uint8)(unsafe.Add(a, uint32(y+10))) = uint8(aR)
	aa = p + 3
	if aa != 63 {
		p = aa
		goto r
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ab = Fn6408(m, aS, c+24)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto s
	}
t:
	if 0 < l1 {
		goto u
	}
	m.StepsLeft = b - 1
	ad = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	r = ad
v:
	m.StepsLeft = b - 1
	s = Fn6307(m, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aY = Fn6273(m, r, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto h
	}
	ae = 0
	if ae < l1 {
		t = l1
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	a1 = Fn6273(m, a0, r)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto w
	}
	af = 0
x:
	m.StepsLeft = b - 1
	Fn6276(m, r, 4164)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = af
y:
	ah = 0
	m.StepsLeft = b - 1
	Fn11758(m, ag, 9059171, ah)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = ah
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return o
s:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		o = ac
		goto c
	}
	goto t
b:
	o = 0
	goto c
u:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = l1 - 1
	B = 0
	if base.B2i32(z == B)|base.B2i32(A < B) != 0 {
		q = B
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if aT <= A {
		q = 0
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+A<<2)))
	q = aV
j:
	if q != 0 {
		r = q
		goto v
	}
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	u = ae
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = l2 + u
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 0 {
		goto e
	}
	E = c + 24 + u
	a6 = aj & 223
	*(*uint8)(unsafe.Add(a, uint32(E+8))) = uint8(a6)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	if ak == 0 {
		goto e
	}
	a7 = ak & 223
	*(*uint8)(unsafe.Add(a, uint32(E+9))) = uint8(a7)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	if al == 0 {
		goto e
	}
	a8 = al & 223
	*(*uint8)(unsafe.Add(a, uint32(E+10))) = uint8(a8)
	am = u + 3
	if am != 63 {
		u = am
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	an = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = c + 24
	a9 = m.G0
	h = a9 - 16
	m.G0 = h
	ao = c + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == an {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bb == 1 {
		goto B
	}
	aq = 20
C:
	m.StepsLeft = b - 1
	e = Fn11754(m, aq, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if e == 0 {
		n = 0
		goto f
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if be == ar {
		goto D
	}
	as = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		G = l
		H = F
		goto k
	}
	base.MemoryCopy(m, as, F, l)
	G = l
	H = F
k:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	T = m.T0[bh].(func(*base.Module, int32, int32) int64)(m, H, G)
	a = m.M
	b = m.StepsLeft
	I = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	U = bw & T
	au = -1
	V = U
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = base.I32_wrap_i64(V)
	J = 0
	v = au
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = av<<6 | 8 + J<<4
	j = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(bi+w)))
	if K == 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int64)(unsafe.Add(a, uint32(bj+w-8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(h)))
	if T != by {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ay == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L != bk {
		goto g
	}
	N = 0
	if L == N {
		R = N
		goto m
	}
	O = ax
	P = ay
	az = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aA == aB {
		goto K
	}
	R = aA - aB
m:
	if R != 0 {
		goto l
	}
g:
	S = 0
n:
	m.StepsLeft = b - 1
	Fn11758(m, e, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = S
f:
	m.G0 = h + 16
	if n == 0 {
		o = an
		goto c
	}
	if 0 < n {
		o = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8694482)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 132, aM, aM)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	C = a5
M:
	if C == 0 {
		goto b
	}
	t = C
	goto i
h:
	if 0 < l1 {
		ag = s
		goto y
	}
	af = s
	goto x
L:
	C = -1
	goto M
A:
	n = 0
	goto f
B:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = bc + 20
	goto C
D:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = bf
	H = bg
	goto k
N:
	aL = -1
	if I == 5 {
		S = aL
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	bq = Fn6406(m, d, bp)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		I = I + 1
		goto E
	}
	S = aL
	goto n
o:
	aI = aG << 4
	aJ = aH << 6
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aI+(aJ+bl)))) = T
	aK = 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm + aK
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(bn+aJ+aI+8))) = bo
	n = aK
	goto f
p:
	aG = aF
	aH = base.I32_wrap_i64(U)
	goto o
O:
	if v == -1 {
		goto N
	}
	aF = v
	goto p
P:
	if at != 0 {
		goto Q
	}
q:
	goto O
l:
	aE = j + 1
	if aE != 4 {
		w = w + 16
		j = aE
		goto H
	}
	goto P
R:
	aD = 3
	if base.B2i32(j == aD) == 0 {
		J = j + 1
		v = j
		goto G
	}
	aF = aD
	goto p
I:
	if at == 0 {
		goto R
	}
	aG = j
	aH = av
	goto o
K:
	Q = 1
	aC = az - Q
	if aC != 0 {
		O = O + Q
		P = P + Q
		az = aC
		goto J
	}
	R = N
	goto m
Q:
	bz = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aN = bz & (V + 1)
	if aN != U {
		au = v
		V = aN
		goto F
	}
	goto q
	goto q
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, c, ai, aj, ak, al, B, am, an, f, ao, q, ap, aq, ar, C int32
	var as, at, au, av, aw, D, ax, ay, e, E, F, G, az, aA, aB, H int32
	var aC, aD, aE, I, J, K, aF, aG, aH, aI, y, z, A, aJ, b, L int32
	var u, N, O, aK, aL, aM, P, r, aN, aO, Q, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var R, s, t int32
	var g, h, S, i, n, j, o, k, p, T, U, V, W, X, l, Y int64
	var Z, v, aa, ab, ac, ad, ae, af, ag, w, bG, bH, bI, bJ, bK, bL int64
	var ah, bM, bN, bO int64
	x = 0
	c = l0 + 16
	if l2 == x {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ax&1 != 0 {
		goto g
	}
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if L == 0 {
		goto h
	}
	u = -1
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L - N
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	O = 127
	aK = base.I32_wrap_i64(ah) & O
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aM = aL & O
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aM)
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	r = 0
	m.StepsLeft = d - 1
	aN = Fn8554(m, P, r, r, b, N)
	a = m.M
	d = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		s = r
		t = u
		goto b
	}
	Q = b + 16
	m.StepsLeft = d - 1
	aP = Fn8556(m, P, l1, Q, l2, l3)
	a = m.M
	d = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		s = r
		t = u
		goto b
	}
	m.StepsLeft = d - 1
	aR = Fn9061(m, c, Q, l1, l3)
	a = m.M
	d = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		s = r
		t = u
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	a7 = a5 ^ a6
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	ba = a8 ^ a9
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	bd = bb ^ bc
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	bp = bn ^ bo
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	bs = bq ^ br
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bv = bt ^ bu
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	by = bw ^ bx
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	bB = bz ^ bA
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	bE = bC ^ bD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bE)
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bN|bO == 0 {
		goto i
	}
	m.StepsLeft = d - 1
	Fn6420(m, l1, l3)
	a = m.M
	d = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	R = u
j:
	s = 0
	t = R
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	m.G0 = b + 32
	m.StepsLeft = d
	return base.B2i32(0 < s)
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = d
	return base.B2i32(ai == 0)
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aj == 0 {
		goto k
	}
	an = m.G0
	f = an - 32
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	h = 56
	S = g << (uint(h) % 64)
	i = 65280
	n = 40
	j = 16711680
	o = 24
	k = 4278190080
	p = 8
	T = g&j<<(uint(o)%64) | g&k<<(uint(p)%64)
	U = S | g&i<<(uint(n)%64) | T
	V = U | (int64(uint64(g)>>(uint(p)%64))&k | int64(uint64(g)>>(uint(o)%64))&j | (int64(uint64(g)>>(uint(n)%64))&i | int64(uint64(g)>>(uint(h)%64))))
	W = 1
	X = V << (uint(W) % 64)
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = l << (uint(h) % 64)
	Z = 63
	v = X | int64(uint64(Y)>>(uint(Z)%64))
	aa = 7
	ab = 23
	ac = 39
	*(*int64)(unsafe.Add(a, uint32(c))) = v<<(uint(h)%64) | v&i<<(uint(n)%64) | (v&j<<(uint(o)%64) | v&k<<(uint(p)%64)) | (int64(uint64(V)>>(uint(aa)%64))&k | int64(uint64(T)>>(uint(ab)%64))&j | (int64(uint64(U)>>(uint(ac)%64))&i | int64(uint64(X)>>(uint(h)%64))))
	ad = l&j<<(uint(o)%64) | l&k<<(uint(p)%64)
	ae = ad | (Y | l&i<<(uint(n)%64))
	af = ae | (int64(uint64(l)>>(uint(p)%64))&k | int64(uint64(l)>>(uint(o)%64))&j | (int64(uint64(l)>>(uint(n)%64))&i | int64(uint64(l)>>(uint(h)%64))))
	ag = af << (uint(W) % 64)
	w = ag ^ S>>(uint(Z)%64)&135
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w<<(uint(h)%64) | w&i<<(uint(n)%64) | (w&j<<(uint(o)%64) | w&k<<(uint(p)%64)) | (int64(uint64(af)>>(uint(aa)%64))&k | int64(uint64(ad)>>(uint(ab)%64))&j | (int64(uint64(ae)>>(uint(ac)%64))&i | int64(uint64(ag)>>(uint(h)%64))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = d - 1
	q = Fn8666(m, ao)
	a = m.M
	d = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = d - 1
	aq = Fn8669(m, q, l2, l3)
	a = m.M
	d = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	C = 16
	m.StepsLeft = d - 1
	as = Fn8670(m, q, f+C, f+12, C)
	a = m.M
	d = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if au == 16 {
		goto l
	}
c:
	m.StepsLeft = d - 1
	Fn7028(m, q)
	a = m.M
	d = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
m:
	m.G0 = f + 32
	m.StepsLeft = d
	return base.B2i32(D == 1)
k:
	m.StepsLeft = d - 1
	Fn11750(m)
	a = m.M
	d = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11751(m, 9059171, 0, 8545743)
	a = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = d - 1
	Fn11752(m, 57, 240, B, B)
	a = m.M
	d = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		m.StepsLeft = d
		return 0
	}
a:
	m.StepsLeft = d
	return 0
l:
	m.StepsLeft = d - 1
	Fn7028(m, q)
	a = m.M
	d = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)))
	bH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bG ^ bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bI ^ bJ
	D = 1
	goto m
g:
	ay = m.G0
	e = ay - 32
	m.G0 = e
	E = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if F == 0 {
		z = E
		A = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F - 1
	G = e + 8
	m.StepsLeft = d - 1
	az = Fn9061(m, c, G, l2, l3)
	a = m.M
	d = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		z = E
		A = x
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bL
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	H = 127
	aC = aB & H
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aE = aD & H
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aE)
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l3
	J = 1
	K = 0
	m.StepsLeft = d - 1
	aF = Fn8554(m, I, K, K, G, J)
	a = m.M
	d = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto n
	}
	y = J
o:
	z = 0 - y
	A = y ^ 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	m.G0 = e + 32
	m.StepsLeft = d
	return base.B2i32(0 < A)
n:
	m.StepsLeft = d - 1
	aH = Fn8556(m, I, l1, e+28, l2, l3)
	a = m.M
	d = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = base.B2i32(aH == 0)
	goto o
h:
	R = -1
	goto j
i:
	s = 1
	t = 0
	goto b
}
func Fn11333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn12254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, c, aS, O int32
	var aT, aU, aV, aW, y, aX, aY, aZ, aa, a0, a1, a2, a3, z, a4, a5 int32
	var ab, a6, ac, P, ad, Q, q, r, R, a7, a8, ae, af, ag, A, B int32
	var a9, ba, bb, s, bc, bd, ah, be, bf, bg, bh, ai, C, aj, ak, al int32
	var S, am, bi, bj, bk, D, bl, f, bm, bn, bo, an, T, ao, U, t int32
	var u, V, bp, bq, ap, aq, ar, E, F, br, bs, bt, g, G, v, bu int32
	var bv, as, bw, bx, by, bz, H, I, at, au, av, W, aw, bA, bB, bC int32
	var J, bD, h, X, K, ax, ay, az, aA, Y, bE, bF, bG, L, bH, i int32
	var N, aB, aC, aD, Z, aE, bI, bJ, bK, bL, bM, bN, w, x, k, bO int32
	var bP, l, j, n, bQ, bR, bS, aF, aG, aH, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, o int32
	e = l2
	p = 0
	aI = m.G0
	d = aI - 128
	m.G0 = d
	if l1 == p {
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 8 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l0
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 8192, 8779147, d+112)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	if aL != 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aM = Fn1404(m, l1, d+124)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		o = p
		goto b
	}
	if e != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aQ = Fn5038(m, 1, 80)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
r:
	if c == 0 {
		goto s
	}
	O = 32768
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 7819
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 7820
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aV = Fn5022(m, 32768)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = aV
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	if y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if e != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a2 = Fn5030(m, aa)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = a2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	if z == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	ac = 8668885
	P = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == P {
		A = ac
		B = P
		goto g
	}
	Q = l0 + 1
	q = ac
	r = ad
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R == 0 {
		goto A
	}
	if r == R {
		goto l
	}
	m.StepsLeft = b - 1
	a7 = Fn23599(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn23599(m, R)
	a = m.M
	b = m.StepsLeft
	if a7 == a8 {
		goto l
	}
	A = q
	B = r
g:
	m.StepsLeft = b - 1
	a9 = Fn23599(m, B)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	m.StepsLeft = b - 1
	bb = Fn23599(m, ba)
	a = m.M
	b = m.StepsLeft
	if a9-bb == 0 {
		goto B
	}
	an = 8668922
	T = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao == T {
		E = an
		F = T
		goto h
	}
	U = l0 + 1
	t = an
	u = ao
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if V == 0 {
		goto D
	}
	if u == V {
		goto m
	}
	m.StepsLeft = b - 1
	bp = Fn23599(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn23599(m, V)
	a = m.M
	b = m.StepsLeft
	if bp == bq {
		goto m
	}
	E = t
	F = u
h:
	m.StepsLeft = b - 1
	br = Fn23599(m, F)
	a = m.M
	b = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	bt = Fn23599(m, bs)
	a = m.M
	b = m.StepsLeft
	if br-bt != 0 {
		goto E
	}
	g = 9
	G = -15
	v = -1
	if l1 == 0 {
		l = v
		j = G
		n = g
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bu - 4 {
	case 0:
		goto F
	case 1, 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	}
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8763226, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = v
	j = G
	n = g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	m.StepsLeft = b - 1
	bQ = Fn12227(m, c, l, 8, j, n, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(bS)
	aF = bQ
	aG = 11096200
J:
	if aF == 0 {
		goto K
	}
E:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4982(m, aH)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4982(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
M:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
k:
	o = 0
b:
	m.G0 = d + 128
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	aO = Fn5060(m, 1, 80)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8498481, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = p
	goto b
t:
	m.StepsLeft = b - 1
	aT = Fn4980(m, 32768)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = aT
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8498481, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = p
	goto b
N:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	o = p
	goto b
w:
	m.StepsLeft = b - 1
	a0 = Fn4980(m, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = a0
	goto x
n:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a4
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8498481, d+32)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4982(m, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto M
O:
	m.StepsLeft = b - 1
	Fn23726(m, ab)
	a = m.M
	b = m.StepsLeft
	goto n
K:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.StepsLeft = b - 1
	bY = Fn1403(m, aG, c, e, 1, bX)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	o = bY
	goto b
P:
	A = af
	B = P
	goto g
A:
	A = q
	B = r
	goto g
l:
	ae = 1
	af = q + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ag != 0 {
		Q = Q + ae
		q = af
		r = ag
		goto z
	}
	goto P
B:
	s = -15
	if l1 == 0 {
		f = s
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bc - 7 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		f = s
	}
d:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b - 1
	bn = Fn2143(m, c, f)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aF = bn
	aG = 11096184
	goto J
o:
	m.StepsLeft = b - 1
	C = Fn4552(m, ai, 8415375, 6)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		f = s
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aj == 12 {
		goto S
	}
	S = C
	am = aj
T:
	if am == 4 {
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn4711(m, S, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = bj
V:
	if 4294967232 < uint32(D-48) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8976627, d+48)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = s
	goto d
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = bg
	goto o
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = bd
	goto o
S:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if al == 0 {
		f = s
		goto d
	}
	S = ak
	am = al
	goto T
U:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	D = bi
	goto V
W:
	f = D
	goto d
X:
	E = aq
	F = T
	goto h
D:
	E = t
	F = u
	goto h
m:
	ap = 1
	aq = t + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ar != 0 {
		U = U + ap
		t = aq
		u = ar
		goto C
	}
	goto X
e:
	if 4294967284 < uint32(k-10) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8976762, d - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	l = v
	j = w
	n = x
	goto c
G:
	m.StepsLeft = b - 1
	bM = Fn4711(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = G
	x = g
	k = bM
	goto e
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = G
	x = g
	k = bL
	goto e
f:
	X = -15
	m.StepsLeft = b - 1
	K = Fn4552(m, H, 8415375, 6)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		i = X
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ax == 12 {
		goto Z
	}
	aA = ax
	Y = K
aa:
	if aA == 4 {
		goto ab
	}
	m.StepsLeft = b - 1
	bF = Fn4711(m, Y, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	L = bF
ac:
	if 4294967248 < uint32(L-32) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = L
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8976627, d+80)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	i = X
i:
	m.StepsLeft = b - 1
	N = Fn4552(m, H, 8617771, 5)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		l = v
		j = i
		n = h
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aB == 12 {
		goto ae
	}
	Z = N
	aE = aB
af:
	if aE == 4 {
		goto ag
	}
	m.StepsLeft = b - 1
	bJ = Fn4711(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	w = i
	x = h
	k = bJ
	goto e
p:
	m.StepsLeft = b - 1
	I = Fn4552(m, H, 8395604, 6)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		h = g
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at == 12 {
		goto ah
	}
	W = I
	aw = at
ai:
	if aw == 4 {
		goto aj
	}
	m.StepsLeft = b - 1
	bB = Fn4711(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	J = bB
ak:
	if 4294967286 < uint32(J-10) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = J
	m.StepsLeft = b - 1
	Fn23443(m, 8587559, 2, 8976581, d+96)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = g
	goto f
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(as)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	H = by
	goto p
H:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = bv
	goto p
ah:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if av == 0 {
		h = g
		goto f
	}
	W = au
	aw = av
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	J = bA
	goto ak
al:
	h = J
	goto f
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if az == 0 {
		i = X
		goto i
	}
	aA = az
	Y = ay
	goto aa
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	L = bE
	goto ac
ad:
	i = L
	goto i
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if aD == 0 {
		l = v
		j = i
		n = h
		goto c
	}
	Z = aC
	aE = aD
	goto af
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = i
	x = h
	k = bI
	goto e
Y:
	l = k
	j = w
	n = x
	goto c
L:
	m.StepsLeft = b - 1
	Fn23726(m, aH)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23726(m, bT)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn12387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aR, c, Z, aa, aS, d, ab, K, k, z, aT, ac, ad, L, N int32
	var ae, af, aU, aV, ag, A, ah, B, ai, aW, aX, aj, aY, ak, aZ, a0 int32
	var al, a1, g, O, P, a2, a3, am, an, ao, a4, a5, a6, a7, ap, aq int32
	var a8, ar, Q, a9, ba, bb, bc, as, C, bd, R, S, T, U, be, e int32
	var at, bf, bg, bh, bi, bj, f, bk, h, bl, i, l, n, au, V, D int32
	var o, bm, av, aw, bn, bo, p, ax, bp, bq, q, br, ay, W, E, r int32
	var bs, az, aA, bt, bu, s, aB, bv, bw, t, bx, aC, F, by, G, u int32
	var bz, aD, aE, bA, bB, v, aF, bC, bD, w, bE, aG, aH, bF, H, bG int32
	var bH, bI, aI, bJ, bK, I, aJ, bL, bM, x, bN, aK, bO, bP, aL, aM int32
	var aN, X, aO, bQ, bR, bS, aP, bT, bU, J, aQ, bV, bW, y, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, Y, b6 int32
	_, _ = bJ, bT
	j = 0
	aR = m.G0
	c = aR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Z-3) <= 4294967293 {
		goto t
	}
	d = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto u
	}
	aj = ab
v:
	switch aj - 4 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	ak = 1
	m.StepsLeft = b - 1
	aZ = Fn722(m, d, c+72, c+68, ak)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto y
	}
z:
	g = 0
d:
	O = 1
	if Z == O {
		e = O
		goto e
	}
	P = l0 - -64
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a2 - 1 {
	case 0:
		am = O
		an = 0
		goto i
	default:
	case 3:
		goto A
	}
	ao = 2
	m.StepsLeft = b - 1
	a4 = Fn715(m, P, c - -64, ao)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto B
	}
	R = 9
	S = P
	T = ao
	U = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, R, T, 0, U, S)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	bf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = at
	m.StepsLeft = b - 1
	bh = Fn12385(m, c+60, c+76, g, bf, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto C
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f < 0 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i-8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch l2 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4, 5, 6, 7, 8, 9:
		goto J
	case 10:
		goto K
	default:
	}
	if e != 0 {
		goto L
	}
	D = h
M:
	m.StepsLeft = b - 1
	o = Fn12323(m, l, n, D)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(D) < uint32(av) {
		goto N
	}
	aw = av
O:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	bo = Fn12319(m, o, bn)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bo != 0 {
		goto P
	}
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ax - 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q+(bp+bq)))))
	if br|base.B2i32(q == -1) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	q = q - 1
	goto R
B:
	e = 0
	goto e
t:
	aa = 1
	m.StepsLeft = b - 1
	Fn690(m, aa, 2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		R = aa
		S = j
		T = j
		U = j
		goto j
	}
a:
	m.StepsLeft = b
	return
y:
	a6 = *(*int32)(unsafe.Add(a, _consts[53]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap == 10 {
		goto S
	}
	ar = d
	Q = ap
T:
	switch Q {
	case 0:
		as = 8615200
		goto l
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	bc = Fn686(m, Q)
	a = m.M
	b = m.StepsLeft
	C = bc
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	m.StepsLeft = b - 1
	Fn697(m, 1, 8597213, c+32)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	R = 1
	S = d
	T = ak
	U = 0
	goto j
w:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a1
	g = al
	goto d
x:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aY
	goto z
u:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == 0 {
		g = K
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if z == k {
		g = K
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aT&1 != 0 {
		goto X
	}
	ag = z
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(A == k)
	if A == k {
		B = ah
		goto h
	}
	if A != 0 {
		ag = A
		goto Y
	}
	B = ah
h:
	ai = B
Z:
	if ai != 0 {
		goto aa
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aj = aX
	goto v
X:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+272))
	if ac == 0 {
		goto ab
	}
	ad = ac + 1
	L = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ad - 1
	ae = 0
	af = base.B2i32(N != ae)
	if N == ae {
		B = af
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+L)))
	if aV != k {
		ad = N
		L = L + 4
		goto ac
	}
	B = af
	goto h
ab:
	ai = 0
	goto Z
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	g = aW
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	e = am
	goto e
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	am = 0
	an = a3
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	ar = aq + 8
	Q = a8
	goto T
l:
	C = as
	goto g
V:
	as = 8660671
	goto l
U:
	C = 8674610
	goto g
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	C = bb + 16
	goto g
c:
	if g == 0 {
		goto ad
	}
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b5 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Y = Fn12352(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y-12))) = b4
	*(*int32)(unsafe.Add(a, uint32(Y-8))) = b3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto f
b:
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12312(m, c+60)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto f
C:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8767389, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 1, 8789797, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 2, 8789797, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
K:
	bY = *(*int32)(unsafe.Add(a, uint32(i-12)))
	m.StepsLeft = b - 1
	bZ = Fn12388(m, l, n, c+56, bY, c+52, e, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != -1 {
		goto c
	}
	goto b
ae:
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aQ == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	y = aQ - 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y+(bV+bW)))))
	if bX|base.B2i32(y == -1) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = y
	y = y - 1
	goto af
J:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if e != 0 {
		goto ag
	}
	aO = h
ah:
	m.StepsLeft = b - 1
	bQ = Fn12337(m, l, n, c+56, aO)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto ae
	}
	bS = *(*int32)(unsafe.Add(a, _consts[54]))
	aP = 0
	m.StepsLeft = b - 1
	bT = Fn545(m, bS, aP, 8561581, aP)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
H:
	if e == 0 {
		H = h
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i-12)))
	aH = aG + 10
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	if uint32(aG) < 2147483638 {
		H = aH
		goto o
	}
	m.StepsLeft = b - 1
	Fn4525(m, 8707050, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
G:
	if e == 0 {
		G = h
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i-12)))
	F = aC + f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	if base.B2i32(uint32(aC) <= uint32(F))&base.B2i32(0 <= F) != 0 {
		G = F
		goto p
	}
	m.StepsLeft = b - 1
	Fn4525(m, 8707050, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
F:
	if e != 0 {
		goto ai
	}
	E = h
aj:
	m.StepsLeft = b - 1
	r = Fn12328(m, l, n, E)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(E) < uint32(az) {
		goto ak
	}
	aA = az
al:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	bu = Fn12319(m, r, bt)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu != 0 {
		goto am
	}
an:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aB == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aB - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t+(bv+bw)))))
	if bx|base.B2i32(t == -1) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	t = t - 1
	goto ao
L:
	au = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if uint32(f) < uint32(au) {
		goto ap
	}
	V = f
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	D = V
	goto M
ap:
	V = au
	goto aq
N:
	aw = D
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	goto Q
k:
	goto c
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if uint32(f) < uint32(ay) {
		goto ar
	}
	W = f
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	E = W
	goto aj
ar:
	W = ay
	goto as
ak:
	aA = E
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	goto an
q:
	goto c
p:
	m.StepsLeft = b - 1
	u = Fn12329(m, l, n, G)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(G) < uint32(aD) {
		goto at
	}
	aE = aD
au:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	bB = Fn12319(m, u, bA)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bB != 0 {
		goto av
	}
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aF == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aF - 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w+(bC+bD)))))
	if bE|base.B2i32(w == -1) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	w = w - 1
	goto ax
at:
	aE = G
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	goto aw
r:
	goto c
o:
	m.StepsLeft = b - 1
	bG = Fn12334(m, l, n, c+56, H)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto ay
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aJ == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	x = aJ - 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(x+(bL+bM)))))
	if bN|base.B2i32(x == -1) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = x
	x = x - 1
	goto az
ay:
	bI = *(*int32)(unsafe.Add(a, _consts[54]))
	aI = 0
	m.StepsLeft = b - 1
	bJ = Fn545(m, bI, aI, 8561596, aI)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
aA:
	if e == 0 {
		goto c
	}
	aK = 10
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aL = H - bP
	if uint32(aK) <= uint32(aL) {
		goto aB
	}
	aM = aL
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H - aM
	goto c
s:
	goto aA
aB:
	aM = aK
	goto aC
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if uint32(f) < uint32(aN) {
		goto aD
	}
	X = f
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	aO = X
	goto ah
aD:
	X = aN
	goto aE
n:
	goto c
ad:
	m.StepsLeft = b - 1
	Fn12312(m, c+60)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, z, as, A, i, at, B, n, au, av, aw, ax, ay, az int32
	var aA, C, D, aB, e, c, aC, aD, aE, aF, aG, E, F, G, H, aH int32
	var aI, aJ, aK, j, aL, aM, I, J, K, o, aN, aO, L, k, f, N int32
	var aP, aQ, O, aR, P, Q, aS, aT, aU, aV, p, R, aW, aX, aY, S int32
	var aZ, T, U, a0, g, V, W, q, r, X, Y, Z, s, aa, ab, a1 int32
	var a2, ac, a3, ad, t, ae, af, a4, a5, ag, a6, ah, ai, u, aj, v int32
	var ak, a7, a8, h, a9, ba, bb, bc, bd, be, bf, w, al, am, bg, bh int32
	var bi, an, bj, bk, bl, ao, bm, bn, bo, bp, d, bq, br, bs, ap, aq int32
	var ar int32
	_, _ = aN, bf
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if l == 1 {
		goto q
	}
	z = 0
r:
	if z == 0 {
		goto s
	}
	i = x
t:
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch at - 2 {
	case 0:
		goto b
	case 1:
		goto u
	default:
	}
e:
	m.StepsLeft = b - 1
	ax = Fn12815(m, i)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aA&1 != 0 {
		goto w
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = br
x:
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if aq != 0 {
		goto y
	}
	ar = l1
z:
	m.StepsLeft = b
	return ar
q:
	z = x
	goto r
s:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(as+l<<2-4)))
	if A == 0 {
		goto b
	}
	i = A
	goto t
u:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(B-128) <= 4 {
		goto A
	}
	if B != 16 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if av&1 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aw != 177 {
		goto e
	}
	goto b
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if au&1 == 0 {
		goto B
	}
	if n != 2 {
		goto e
	}
	goto b
B:
	if base.B2i32(n == 118)|base.B2i32(n == 127) != 0 {
		goto e
	}
	goto b
k:
	if D == 1 {
		goto b
	}
	aB = m.G0
	e = aB - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aC&1 != 0 {
		goto C
	}
	switch c - 91 {
	case 0, 1, 2, 3, 4, 5, 6, 9, 11, 14, 22, 25, 32, 33:
		goto d
	case 7, 8, 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 26, 27, 28, 29, 30, 31:
		goto g
	default:
	}
	E = c - 28
	if int32(1)<<(uint(E)%32)&260114717 != 0 {
		goto D
	}
	F = 0
E:
	if F != 0 {
		goto d
	}
	G = c - 150
	if int32(1)<<(uint(G)%32)&292684545 != 0 {
		goto F
	}
	H = 0
G:
	if base.B2i32(uint32(c-191) < 4)|H != 0 {
		goto d
	}
	switch c - 2 {
	case 0:
		goto H
	case 1:
		goto g
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	switch c - 141 {
	case 0, 4:
		goto d
	case 1, 2, 3:
		goto g
	default:
	}
	if base.B2i32(c == 22)|base.B2i32(c == 84)|base.B2i32(c == 136) != 0 {
		goto d
	}
g:
	m.StepsLeft = b - 1
	aH = Fn12809(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
c:
	m.G0 = e + 16
	ap = d
	goto x
a:
	m.StepsLeft = b
	return 0
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = az
	goto k
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if C != 2 {
		D = C
		goto k
	}
	goto b
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if bn == 0 {
		goto K
	}
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(bp)+144)) = 3
	d = 1
	goto c
i:
	m.StepsLeft = b - 1
	ao = Fn12824(m, l2, e+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = ao
	if ao == 0 {
		d = S
		goto c
	}
	goto h
I:
	m.StepsLeft = b - 1
	bk = Fn12825(m, l2, l1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 2
	goto h
J:
	m.StepsLeft = b - 1
	Fn12814(m, l2, l1, 35)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = 1
	goto c
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a3 != 84 {
		goto j
	}
	ad = l1 + 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if t != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	a4 = Fn12809(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = a4
O:
	d = an
	goto c
C:
	if base.B2i32(c == 32)|base.B2i32(c == 145) != 0 {
		goto d
	}
	if c == 161 {
		goto P
	}
	m.StepsLeft = b - 1
	aF = Fn12808(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto c
P:
	m.StepsLeft = b - 1
	aD = Fn12807(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto c
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aJ != 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	m.StepsLeft = b - 1
	aU = Fn12645(m, l1, e+8, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = aU
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = p
	if p != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == 0 {
		goto S
	}
	S = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+41)))
	if aZ != S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = R + T
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	g = T
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == U {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a0 == V {
		goto U
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[56]))))
	if a1 == 2 {
		ac = 1
		goto l
	}
m:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+41)) = uint8(a2)
	goto i
D:
	F = base.B2i32(uint32(E) <= 27)
	goto E
F:
	H = base.B2i32(uint32(G) <= 28)
	goto G
Q:
	m.StepsLeft = b - 1
	Fn12814(m, l2, l1, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = e + 8
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = I - (J + K) + J*3
	m.StepsLeft = b - 1
	aN = Fn2618(m, j, aM, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		Q = 2
		goto V
	}
	k = K
	f = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(I) {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+o))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	Q = P
V:
	p = Q
	goto R
X:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		goto Y
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aQ)
	O = f + 3
Z:
	k = k + 1
	f = O
	goto W
Y:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(N)
	O = f + 1
	goto Z
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	m.StepsLeft = b - 1
	Fn2621(m, e+8, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 1
	goto c
l:
	g = g + ac
	goto T
U:
	if uint32(U-g) < 3 {
		goto m
	}
	W = 3
	q = g
	r = 10623216
	X = W
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y == Z {
		goto ab
	}
	ab = Y - Z
ac:
	if ab != 0 {
		goto m
	}
	ac = W
	goto l
ab:
	s = 1
	aa = X - s
	if aa != 0 {
		q = q + s
		r = r + s
		X = aa
		goto aa
	}
	ab = 0
	goto ac
j:
	ag = 0
	m.StepsLeft = b - 1
	Fn12814(m, l2, l1, ag)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	u = ag
	aj = ai
	v = base.B2i32(ai == 0)
	ak = ah
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto ad
	}
	h = u
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 == 3 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	bb = Fn12815(m, h)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bd == 2 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	bf = Fn2390(m, be)
	a = m.M
	b = m.StepsLeft
	w = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am == w {
		h = w
		goto ae
	}
	u = w
	aj = am
	v = 0
	ak = al
	goto n
N:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	switch af - 6 {
	case 0, 4:
		goto j
	case 1, 2, 3:
		goto o
	default:
	}
	if af == 29 {
		goto j
	}
o:
	ad = t + 28
	goto M
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aj<<2-4)))
	u = a8
	v = 1
	goto n
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = bh
	goto O
f:
	goto ah
af:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ba-128) < 5 {
		goto f
	}
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 16
	goto L
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aq
	ar = 0
	goto z
}
func Fn13007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aK, f, aL, aM, O, aN, C, o, P, h, k, l, Q, R, S, D int32
	var r, T, U, aO, V, W, X, Y, Z, aa, aP, ab, aQ, aR, s, t int32
	var u, aS, aT, E, aU, aV, F, G, ac, ad, ae, aW, af, ag, p, v int32
	var ah, ai, aX, H, c, d, e, aj, aY, aZ, a0, a1, ak, a2, a3, a4 int32
	var a5, al, a6, a7, am, a8, a9, n, ba, bb, an, bc, bd, be, bf, ao int32
	var bg, bh, i, w, ap, bi, bj, x, bk, bl, aq, ar, I, as, g, at int32
	var au, av, aw, y, J, K, L, ax, q, ay, az, aA, aB, N, aC, aD int32
	var aE, z, A, bm, aF, bn, bo, bp, bq, br, aG, aH, aI, bs, bt, bu int32
	var bv, aJ, bw, bx, B, by, j int32
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if base.B2i32(aL != 1)|base.B2i32(uint32(l3) < uint32(l2+3)) != 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if aM != 43 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if O != 63 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 13
	C = 1
	o = l2 + 2
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 0
	h = P
	k = P
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k + o
	if base.B2i32(k == 6)|base.B2i32(uint32(l3) <= uint32(l)) != 0 {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[58]))))
	if R == 255 {
		goto B
	}
	h = h<<4 | R
	k = k + 1
	goto A
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
f:
	m.StepsLeft = a - 1
	u = Fn12986(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if base.B2i32(u == 0)|base.B2i32(uint32(l3) <= uint32(u)) != 0 {
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aT != 40 {
		goto l
	}
	E = u + 1
	aU = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if aU != 3 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	F = aV
	G = 11274064
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[59]))))
	ae = 0
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(aW)+uint32(_consts[59]))))
	if base.B2i32(ac == ae)|base.B2i32(ad != af) == ae {
		goto D
	}
	if base.B2i32(af == ad) == 0 {
		goto m
	}
	p = E
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) <= uint32(p) {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ah = 2
	if base.B2i32(uint32(v-9) < uint32(ah))|base.B2i32(uint32(v-12) < uint32(ah)) != 0 {
		goto n
	}
	switch v - 32 {
	case 0:
		goto n
	case 1:
		goto F
	case 2:
		goto g
	default:
	}
	if v == 39 {
		goto g
	}
F:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ai
	aX = 0
	*(*uint8)(unsafe.Add(b, uint32(ai))) = uint8(aX)
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = p
	H = p
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = H
	d = H
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l3) {
		goto H
	}
	ak = c - d
	if 0 < ak {
		goto I
	}
J:
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12640(m, a4, c, 3)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	x = c
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 7
	m.StepsLeft = a - 1
	bk = Fn12978(m, l0, l1, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = bk
	goto c
x:
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[58]))))
	if aN == 255 {
		goto f
	}
	goto y
K:
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = s
	j = t
	goto c
d:
	goto K
L:
	if C == 0 {
		s = h
		t = l
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = h
	aa = k + o
	if uint32(l3) < uint32(aa+2) {
		s = h
		t = l
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aP != 45 {
		s = h
		t = l
		goto d
	}
	ab = aa + 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[58]))))
	if aR != 255 {
		C = 0
		o = ab
		goto z
	}
	s = h
	t = l
	goto d
k:
	goto L
B:
	if (C^-1|base.B2i32(Q != 63))&1 != 0 {
		goto k
	}
	S = l3 - o
	D = -5
	r = k + 1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == S {
		V = S - k
		W = l3
		goto N
	}
	T = 1
	U = r + T
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(r+o))))
	if aO == 63 {
		goto O
	}
P:
	V = D + 6
	W = U + o - 1
N:
	X = V << 2
	Y = h << (uint(X) % 32)
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = Y
	Z = -1
	s = int32(int64(Y) | int64(int32(int64(Z<<(uint(X)%32))^int64(Z))))
	t = W
	goto d
O:
	if r != 6 {
		D = D + T
		r = U
		goto M
	}
	goto P
b:
	j = 0
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 1
	j = u
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	j = E
	goto c
D:
	ag = 1
	F = F + ag
	G = G + ag
	goto C
n:
	p = p + 1
	goto E
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	j = E
	goto c
o:
	m.StepsLeft = a - 1
	B = Fn12983(m, l0, n, l3)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = B
	if B != 0 {
		c = B
		d = B
		goto h
	}
	goto b
p:
	m.StepsLeft = a - 1
	bw = Fn13008(m, l0, l1, aJ, l3)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = bw
	goto c
e:
	aI = c - d
	if 0 < aI {
		goto Q
	}
q:
	bu = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12640(m, bu, c, 5)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aJ = c
	goto p
r:
	aH = c + 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = aH
	c = aH
	d = aG
	goto h
s:
	if base.I32_extend8_s(e) < 0 {
		goto R
	}
	if base.B2i32(uint32(e) < 9)|base.B2i32(uint32((e-14)&255) < 18) != 0 {
		goto e
	}
	aG = d
	goto r
S:
	if e != 127 {
		goto s
	}
	goto e
t:
	ao = c - d
	if 0 < ao {
		goto T
	}
U:
	i = c + 1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(l3) {
		goto W
	}
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12640(m, bi, i, 3)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	x = i
	goto i
u:
	if e != 92 {
		goto X
	}
	am = c - d
	if 0 < am {
		goto Y
	}
Z:
	n = c + 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	if uint32(l3) <= uint32(n) {
		goto aa
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(13 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&13312 == 0) != 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12640(m, bc, n, 6)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	be = Fn13008(m, l0, l1, n, l3)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = be
	goto c
H:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 13 < uint32(e) {
		goto u
	}
	if e != 0 {
		goto ab
	}
	aj = c - d
	if 0 < aj {
		goto ac
	}
ad:
	m.StepsLeft = a - 1
	a0 = Fn12976(m, l0, 8388638, 3)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto b
	}
	aG = c + 1
	goto r
ab:
	if int32(1)<<(uint(e)%32)&13824 != 0 {
		goto t
	}
	if e != 11 {
		goto u
	}
	goto e
ac:
	m.StepsLeft = a - 1
	aY = Fn12976(m, l0, d, aj)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto b
	}
	goto ad
I:
	m.StepsLeft = a - 1
	a2 = Fn12976(m, l0, d, ak)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	goto J
X:
	switch e - 32 {
	case 0:
		goto t
	case 1, 3, 4, 5, 6:
		goto s
	case 2, 7, 8:
		goto e
	case 9:
	default:
		goto S
	}
	al = c - d
	if 0 < al {
		goto ae
	}
af:
	x = c + 1
	goto i
ae:
	m.StepsLeft = a - 1
	a6 = Fn12976(m, l0, d, al)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto b
	}
	goto af
Y:
	m.StepsLeft = a - 1
	a8 = Fn12976(m, l0, d, am)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
	goto Z
aa:
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12640(m, ba, n, 6)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto o
T:
	m.StepsLeft = a - 1
	bg = Fn12976(m, l0, d, ao)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	goto U
ag:
	i = i + 1
	goto V
W:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ap = 2
	if base.B2i32(uint32(w-9) < uint32(ap))|base.B2i32(uint32(w-12) < uint32(ap))|base.B2i32(w == 32) != 0 {
		goto ag
	}
	if w != 41 {
		aJ = i
		goto p
	}
	x = i + 1
	goto i
R:
	aq = f + 12
	ar = 1
	I = *(*int32)(unsafe.Add(b, uint32(aq)))
	as = I + ar
	g = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if uint32(g) <= 223 {
		goto ah
	}
	if uint32(g) <= 239 {
		goto ai
	}
	if 244 < uint32(g) {
		goto v
	}
	if g == 244 {
		goto aj
	}
	av = 191
ak:
	if g == 240 {
		goto al
	}
	aw = 128
am:
	y = 3
	J = av
	K = aw
	L = 7
w:
	ax = L & g
	q = as
	ay = y
	az = J
	aA = K
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 2097151
	if uint32(l3) <= uint32(q) {
		z = aB
		A = q
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(uint32(N) < uint32(aA))|base.B2i32(uint32(az) < uint32(N)) != 0 {
		z = aB
		A = q
		goto j
	}
	aC = N&63 | ax<<6
	aD = 1
	aE = ay - aD
	if aE != 0 {
		ax = aC
		q = q + aD
		ay = aE
		az = 191
		aA = 128
		goto an
	}
	z = aC
	A = I + y + 1
j:
	*(*int32)(unsafe.Add(b, uint32(aq))) = A
	if z != 2097151 {
		goto ao
	}
	aF = c - d
	if 0 < aF {
		goto ap
	}
aq:
	m.StepsLeft = a - 1
	bp = Fn12976(m, l0, 8388638, 3)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(b, uint32(f)+12))
	H = br
	goto G
v:
	z = 2097151
	A = as
	goto j
ah:
	if uint32(g) < 194 {
		goto v
	}
	y = ar
	J = 191
	K = 128
	L = 31
	goto w
ai:
	if g == 237 {
		goto ar
	}
	at = 191
as:
	if g == 224 {
		goto at
	}
	au = 128
au:
	y = 2
	J = at
	K = au
	L = 15
	goto w
ar:
	at = 159
	goto as
at:
	au = 160
	goto au
aj:
	av = 143
	goto ak
al:
	aw = 144
	goto am
ao:
	bm = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = bm
	goto h
ap:
	m.StepsLeft = a - 1
	bn = Fn12976(m, l0, d, aF)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	goto aq
Q:
	m.StepsLeft = a - 1
	bs = Fn12976(m, l0, d, aI)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn13183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, e, ao, B, C, ap, aq, p, j, D, ar, as, at, au, E, F int32
	var av, aw, ax, d, c, q, ay, G, H, az, I, J, K, aA, aB, aC int32
	var aD, L, N, r, aE, O, aF, s, aG, aH, aI, P, t, Q, R, S int32
	var T, aJ, aK, U, V, aL, aM, aN, u, aO, aP, aQ, f, aR, W, aS int32
	var aT, aU, aV, v, aW, X, Y, aX, Z, aY, aa, aZ, a0, a1, ab, w int32
	var a2, a3, a4, ac, a5, ad, k, a6, a7, a8, a9, ae, ba, x, bb, bc int32
	var bd, be, af, ag, bf, bg, ah, bh, ai, bi, aj, l, bj, bk, bl, bm int32
	var ak, bn, y, bo, bp, bq, br, bs, bt, z, h, bu, n, bv, bw, bx int32
	var by, bz, A, i, al, bA, o, bB, bC, bD, bE, g, bF, am, bG int32
	_, _ = aG, aS
	an = m.G0
	e = an - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto o
	}
	B = 46116336
p:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = e + 92
	m.StepsLeft = b - 1
	ap = Fn728(m, ao, 9010780, e - -64)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = p - 16
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+92))
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	F = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if F == 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if l2 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(P))|int32(base.Ui32(int32(10855))>>(uint(P)%32)))&1 == 0 {
		goto t
	}
	t = p - 12
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != 0 {
		goto u
	}
v:
	S = 11277096
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	m.StepsLeft = b - 1
	aJ = Fn13184(m, d, c, T, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto x
	}
	if q == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if V == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if d != aO {
		goto A
	}
	if u != c {
		f = u
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = aQ
e:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aR != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if W == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aS = Fn5471(m, c, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn13180(m, c, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	X = aW + 1
	if X == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
g:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto B
	}
	if Y != 0 {
		goto C
	}
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch af - 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if af == 11 {
		goto G
	}
h:
	m.StepsLeft = b - 1
	y = Fn5480(m, d, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn13545(m, bp, y)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = y
c:
	m.StepsLeft = b - 1
	Fn13496(m, g, l1, j)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	m.G0 = e + 96
	m.StepsLeft = b
	return
o:
	B = 46116384
	goto p
a:
	m.StepsLeft = b
	return
q:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	av = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aw
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = 1
	H = base.I32_rotl(ay-G, int32(31))
	if (base.B2i32(6 < uint32(H))|int32(base.Ui32(int32(14))>>(uint(H)%32)))&G != 0 {
		goto H
	}
	I = 0
	if q != 0 {
		goto I
	}
	L = I
J:
	N = p - 12
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		s = I
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	O = aE + 1
	if O == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	s = aF
i:
	m.StepsLeft = b - 1
	aG = Fn13123(m, s, c, d, L)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13496(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn12458(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
I:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if K != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(K)))
		L = aD
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aB
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
K:
	s = r
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		S = R
		goto w
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	f = 0
	goto e
z:
	aL = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn12458(m, 8, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	am = 0
	m.StepsLeft = b - 1
	Fn4521(m, am, 8711565, am)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto M
	}
N:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn13547(m, bD, i, bz)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = i
	goto c
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto O
	}
P:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn13547(m, bx, h, bt)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = h
	goto c
Q:
	m.StepsLeft = b - 1
	Fn13496(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = b - 1
	Fn13496(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
B:
	if Y != 0 {
		goto S
	}
T:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Z - 2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	if Z == 11 {
		goto L
	}
j:
	m.StepsLeft = b - 1
	x = Fn5478(m, f, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn13545(m, bc, x)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = x
	goto c
S:
	m.StepsLeft = b - 1
	Fn5482(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto T
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ac != 0 {
		goto W
	}
	ad = 0
X:
	m.StepsLeft = b - 1
	k = Fn5517(m, a3, a4, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a7 == 16 {
		goto k
	}
	if k == c {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5482(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6234(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	ae = Fn5478(m, f, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ae != 0 {
		g = ae
		goto c
	}
	goto d
V:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY != 3 {
		goto Y
	}
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ab != 0 {
		goto aa
	}
ab:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		g = c
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a2 != f {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	g = c
	goto c
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aZ != 3 {
		goto j
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = c
	goto ab
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = a5
	goto X
C:
	m.StepsLeft = b - 1
	Fn5482(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto D
E:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ai != 0 {
		goto ac
	}
	aj = 0
ad:
	m.StepsLeft = b - 1
	l = Fn5517(m, d, bh, aj)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk == 16 {
		goto l
	}
	if l == c {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn5482(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6234(m, l)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	ak = Fn5480(m, d, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ak == 0 {
		goto d
	}
	g = ak
	goto c
F:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bf != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bg != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(ah)+24)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	g = c
	goto c
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = bi
	goto ad
O:
	if z == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = h
af:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	n = h
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == bv {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	n = bw
	goto ag
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto af
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto P
m:
	goto ah
M:
	if A == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bA
al:
	o = i
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = d
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == bB {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	o = bC
	goto am
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	goto al
an:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto N
n:
	goto an
}
func Fn13579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, j, aq, k, ar, as, at, au, l, Y, F, av, t, aw, ax int32
	var ay, az, u, v, w, x, n, d, G, aA, aB, aC, Z, o, g, H int32
	var aa, ab, f, I, J, K, ac, aD, ad, y, L, aE, aF, aG, N, O int32
	var aH, P, aI, aJ, aK, ae, z, A, af, p, ag, Q, aL, aM, R, aN int32
	var aO, aP, S, ah, T, U, q, B, V, C, ai, aj, aQ, ak, al, h int32
	var r, aR, s, am, aS, aT, an, W, D, E, ao, i, X, aU, aV, aW int32
	var aX, c int32
	e = 0
	ap = m.G0
	j = ap - 16
	m.G0 = j
	if l2 == e {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	k = Fn4552(m, aq, 8707496, 9)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		l = e
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ar == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	at = Fn4711(m, k, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	l = at
f:
	Y = 0
	F = base.B2i32(k == Y)
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	t = Fn4552(m, av, 8707486, 9)
	a = m.M
	b = m.StepsLeft
	if t == Y {
		u = F
		v = l
		w = e
		x = e
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aw == 4 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn4711(m, t, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	u = F
	v = l
	w = ay
	x = 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d == 0 {
		goto q
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	o = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != d {
		goto s
	}
	L = 0
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	if aE != 0 {
		c = L
		goto a
	}
	if l1&268435456 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = L
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
n:
	u = 1
	v = e
	w = e
	x = e
	goto e
o:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	l = as
	goto f
b:
	m.StepsLeft = b
	return 0
p:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	u = F
	v = l
	w = ax
	x = 1
	goto e
q:
	G = 0
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	if aA != 0 {
		c = G
		goto a
	}
	if l1&268435456 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = G
	goto a
v:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = G
	goto a
x:
	N = 0
	switch H - 43 {
	case 0:
		S = e
		goto g
	default:
	case 2:
		goto y
	case 5:
		goto z
	}
	q = g + 17
	B = H
	V = g + 16
	C = e
h:
	ai = ac + 16
	if base.B2i32(8 < uint32((B-49)&255))|base.B2i32(uint32(ai) <= uint32(V)) != 0 {
		goto c
	}
	aj = d - q
	if 10 < aj-J {
		goto c
	}
	if aj == K {
		goto A
	}
B:
	ak = (B - 48) & 255
	if C != 0 {
		goto C
	}
	al = ak
D:
	h = al
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(r) {
		i = h
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = (aR - 48) & 255
	if 9 < uint32(s) {
		goto c
	}
	am = r + 1
	if C == 0 {
		goto E
	}
	aT = base.I32_div_u_s(-2147483648-s, int32(10))
	if h < 0-aT {
		goto c
	}
	h = h*10 - s
	r = am
	goto i
s:
	g = o + n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	aa = H - 9
	if int32(1)<<(uint(aa)%32)&8388631 != 0 {
		goto F
	}
	ab = 0
G:
	if ab != 0 {
		goto H
	}
	f = o
	I = n
	J = -16 - n
	K = -6 - n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = I + d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ac+15))))
	ad = aD - 9
	if base.B2i32(23 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&8388631 == 0) != 0 {
		goto x
	}
	y = 1
	f = f + y
	I = I - y
	J = J + y
	K = K + y
	goto I
F:
	ab = base.B2i32(uint32(aa) <= 23)
	goto G
H:
	o = o + 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = L
	goto a
J:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	c = 0
	goto a
c:
	X = 0
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	if aU != 0 {
		c = X
		goto a
	}
	if l1&268435456 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = X
	goto a
d:
	if (u^-1)&base.B2i32(i < v) != 0 {
		goto c
	}
	if x&base.B2i32(w < i) == 0 {
		goto J
	}
	goto c
j:
	D = N
	E = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an+W) <= uint32(E) {
		i = D
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao&248 != 48 {
		goto c
	}
	if uint32(D) < 536870912 {
		D = (ao-48)&255 | D<<3
		E = E + 1
		goto M
	}
	goto c
N:
	if d-1 != f {
		goto c
	}
	i = N
	goto d
g:
	ah = g + 18
	T = g + 17
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d-2 != f {
		q = ah
		B = U
		V = T
		C = S
		goto h
	}
	if U == 48 {
		i = N
		goto d
	}
	q = ah
	B = U
	V = T
	C = S
	goto h
y:
	S = 1
	goto g
z:
	O = g + 17
	if l1&2 == 0 {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aH|32 != 120 {
		goto k
	}
	if f == d-2 {
		goto O
	}
	ae = g + 18
	z = ae
	A = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = base.B2i32(uint32(ae+(d-f-2)) <= uint32(z))
	if af == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = A
l:
	if af == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = aL
	goto d
k:
	if l1&1 == 0 {
		goto N
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aM|32 != 111 {
		goto R
	}
	if f != d-2 {
		goto S
	}
	R = 0
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	if aN != 0 {
		c = R
		goto a
	}
	if l1&268435456 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = R
	goto a
O:
	P = 0
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	if aI != 0 {
		c = P
		goto a
	}
	if l1&268435456 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = P
	goto a
V:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = P
	goto a
Q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ag = p - 48
	if uint32(ag&255) < 10 {
		Q = ag
		goto m
	}
	if uint32((p-97)&255) <= 5 {
		goto X
	}
	if 5 < uint32((p-65)&255) {
		goto l
	}
	Q = p - 55
m:
	if 268435455 < uint32(A) {
		goto l
	}
	z = z + 1
	A = Q&255 + A<<4
	goto P
X:
	Q = p - 87
	goto m
R:
	an = f ^ -1 + d
	W = O
	goto j
S:
	an = d - f - 2
	W = g + 18
	goto j
T:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = R
	goto a
A:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 50 < aQ {
		goto c
	}
	goto B
C:
	al = 0 - ak
	goto D
E:
	aS = base.I32_div_u_s(s^2147483646, int32(10))
	if aS < h {
		goto c
	}
	h = h*10 + s
	r = am
	goto i
K:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = X
	goto a
}
func Fn13768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var X, Y, g, n, c, Z, d, bg, bh, aa, o, ab, bi, ac, bj, ad int32
	var ae, bk, bl, af, ag, ah, ai, h, p, q, bm, z, A, aj, B, ak int32
	var C, D, r, i, E, al, am, F, bn, an, G, ao, H, bo, ap, s int32
	var I, J, aq, ar, as, K, bp, at, au, L, N, av, aw, ax, t, ay int32
	var u, az, f, aA, aB, aC, O, aD, P, aE, v, e, aF, Q, aG, aH int32
	var aI, R, aJ, aK, aL, w, aM, aN, aO, aP, aQ, S, aR, aS, aT, T int32
	var x, aU, aV, k, aW, bq, br, bs, bt, bu, aX, aY int32
	var bv, aZ, a0, y, a1, a2, a3, a4, bw, a5, l, bx, a6, a7, a8, a9 int64
	var by, ba, bz, bb, j, bA, bc, bd, U, V, W, be, bf int64
	_ = bm
	X = 0
	if l2 != 0 {
		goto g
	}
	Y = 12
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	n = l0 + l2*516
	c = n + 48
	if l2 != 0 {
		goto i
	}
	Z = 4
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+556))
	if d == bg {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if aa == 0 {
		goto a
	}
	o = l0 + 796
	ab = aa
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o+20))))
	if bi&16 == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if ad != 0 {
		goto o
	}
	ai = 40
p:
	if l2 == 0 {
		goto a
	}
	bv = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	aZ = bv * base.I64_extend_i32_s(d)
	h = base.I32_wrap_i64(int64(uint64(aZ+aZ>>63+32768) >> 16))
	p = (ai + h) & -64
	if p == h {
		goto a
	}
	q = 0
	a0 = base.I64_extend_i32_s(h)
	bm = base.B2i32(h < q)
	if h < q {
		goto q
	}
	y = a0
r:
	if y == 0 {
		goto s
	}
	a1 = base.I64_extend_i32_s(p)
	if p < 0 {
		goto t
	}
	a2 = a1
u:
	a3 = base.I64_extend_i32_s(d)
	if d < 0 {
		goto v
	}
	a4 = a3
w:
	bw = base.I64_div_u_s(a2*a4+int64(uint64(y)>>1), y)
	z = base.I32_wrap_i64(bw)
x:
	A = 0
	aj = d>>31 | 1
	if p < A {
		goto y
	}
	B = aj
z:
	if h < q {
		goto A
	}
	ak = B
B:
	if ak < 0 {
		goto C
	}
	C = z
D:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if r == 0 {
		L = D
		goto e
	}
	if r != 1 {
		goto E
	}
	J = D
	aq = X
F:
	ar = l0 + 784 + aq*36
	as = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if as < J {
		goto G
	}
	K = as
H:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = 0 - bp
	if at < K {
		goto I
	}
	au = at
J:
	L = au
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	a5 = base.I64_extend_i32_s(L) * base.I64_extend_i32_s(C-d)
	if uint32(base.I32_wrap_i64(int64(uint64(a5+a5>>63+32768)>>16))+127) < 255 {
		goto K
	}
	N = d
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	ax = 12
	t = N
	ay = 20
M:
	*(*int32)(unsafe.Add(a, uint32(ay+l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+ax))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto N
	}
	l = base.I64_extend_i32_s(t)
	az = 0
	if u != 1 {
		goto O
	}
	aD = az
P:
	P = n + 60 + aD*12
	bz = int64(*(*int32)(unsafe.Add(a, uint32(P))))
	bb = bz * l
	aE = base.I32_wrap_i64(int64(uint64(bb+bb>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aE
	j = l
f:
	bA = int64(*(*int32)(unsafe.Add(a, uint32(c)+208)))
	bc = j * bA
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(base.B2i32(base.I32_wrap_i64(int64(uint64(bc+bc>>63+32768)>>16)) < 40))
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if v == 0 {
		goto b
	}
	e = l0 + l2*516
	aF = v
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = e + 300
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG & -2
	aH = e + 276
	aI = *(*int32)(unsafe.Add(a, uint32(e+268)))
	bd = j * base.I64_extend_i32_s(aI)
	U = 63
	V = 32768
	W = 16
	R = g + base.I32_wrap_i64(int64(uint64(bd+bd>>(uint(U)%64)+V)>>(uint(W)%64)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*int32)(unsafe.Add(a, uint32(e+272))) = R
	aJ = e + 288
	aK = *(*int32)(unsafe.Add(a, uint32(e+280)))
	be = j * base.I64_extend_i32_s(aK)
	aL = g + base.I32_wrap_i64(int64(uint64(be+be>>(uint(U)%64)+V)>>(uint(W)%64)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	*(*int32)(unsafe.Add(a, uint32(e+284))) = aL
	bf = j * base.I64_extend_i32_s(aI-aK)
	w = base.I32_wrap_i64(int64(uint64(bf+bf>>(uint(U)%64)+V) >> (uint(W) % 64)))
	if uint32(w+48) <= 96 {
		goto R
	}
S:
	aT = aF - 1
	if aT != 0 {
		e = e + 36
		aF = aT
		goto Q
	}
	T = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = n + 268 + T*36
	aU = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aV = 5
	if aU&aV != aV {
		goto c
	}
	k = l2*516 + l0 + 300
	aW = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if bq&5 != 1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(k-24)))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if bs < br {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k-12)))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bt < bu {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = aU & -2
c:
	aY = T + 1
	if aY != v {
		T = aY
		goto T
	}
b:
	m.StepsLeft = b
	return
g:
	Y = 16
	goto h
i:
	Z = 8
	goto j
k:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if bh == g {
		goto b
	}
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if l2 != 0 {
		goto V
	}
	av = 8
W:
	if l2 != 0 {
		goto X
	}
	aw = 16
Y:
	ax = av
	t = d
	ay = aw
	goto M
n:
	ac = ab - 1
	if ac != 0 {
		o = o + 36
		ab = ac
		goto m
	}
	goto a
o:
	ae = 40
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+12)))
	if uint32(af) <= uint32(ad) {
		goto Z
	}
	ag = ae
aa:
	if uint32(af) <= 5 {
		goto ab
	}
	ah = ag
ac:
	ai = ah
	goto p
Z:
	ag = 52
	goto aa
ab:
	ah = ae
	goto ac
q:
	y = 0 - a0
	goto r
s:
	z = 2147483647
	goto x
t:
	a2 = 0 - a1
	goto u
v:
	a4 = 0 - a3
	goto w
y:
	B = A - aj
	goto z
A:
	ak = A - B
	goto B
C:
	C = q - z
	goto D
E:
	i = l0 + 848
	E = D
	al = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(i-40)))
	if am < E {
		goto ae
	}
	F = am
af:
	bn = *(*int32)(unsafe.Add(a, uint32(i-36)))
	an = 0 - bn
	if an < F {
		goto ag
	}
	G = an
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if ao < G {
		goto ai
	}
	H = ao
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = 0 - bo
	if ap < H {
		goto ak
	}
	s = ap
al:
	I = al + 2
	if r&-2 != I {
		i = i + 72
		E = s
		al = I
		goto ad
	}
	if r&1 == 0 {
		L = s
		goto e
	}
	J = s
	aq = I
	goto F
ae:
	F = E
	goto af
ag:
	G = F
	goto ah
ai:
	H = G
	goto aj
ak:
	s = H
	goto al
G:
	K = J
	goto H
I:
	au = K
	goto J
K:
	N = C
	goto L
V:
	av = 12
	goto W
X:
	aw = 20
	goto Y
N:
	j = base.I64_extend_i32_s(t)
	goto f
O:
	f = l0 + l2*516
	aA = az
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int64(*(*int32)(unsafe.Add(a, uint32(f+60))))
	a6 = bx * l
	a7 = 63
	a8 = 32768
	a9 = 16
	aB = base.I32_wrap_i64(int64(uint64(a6+a6>>(uint(a7)%64)+a8) >> (uint(a9) % 64)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = aB
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = aB
	by = int64(*(*int32)(unsafe.Add(a, uint32(f+72))))
	ba = by * l
	aC = base.I32_wrap_i64(int64(uint64(ba+ba>>(uint(a7)%64)+a8) >> (uint(a9) % 64)))
	*(*int32)(unsafe.Add(a, uint32(f+80))) = aC
	*(*int32)(unsafe.Add(a, uint32(f+76))) = aC
	O = aA + 2
	if u&-2 != O {
		f = f + 24
		aA = O
		goto am
	}
	if u&1 == 0 {
		j = l
		goto f
	}
	aD = O
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG | 1
	aM = 32
	aN = (R + aM) & -64
	*(*int32)(unsafe.Add(a, uint32(aH))) = aN
	aO = w >> 31
	aP = w ^ aO - aO
	if uint32(aP) < 48 {
		goto an
	}
	aQ = 64
ao:
	if 32 <= uint32(aP) {
		goto ap
	}
	S = 0
aq:
	aR = 0
	if w < aR {
		goto ar
	}
	aS = aR - S
as:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aN + aS
	goto S
an:
	aQ = aM
	goto ao
ap:
	S = aQ
	goto aq
ar:
	aS = S
	goto as
d:
	aX = aW - 1
	if aX != 0 {
		k = k + 36
		aW = aX
		goto U
	}
	goto c
	goto c
}
func Fn14881(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, az, g, aA, aB, aC, aD, aE, aF, f, aG, e, aH, P, B, aI int32
	var aJ, d, Q, aK, aL, s, aM, aN, aO, t, j, C, k, R, h, D int32
	var u, v, E, S, aP, aQ, aR, aS, T, aT, aU, aV, n, F, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, U, bf, V, G, bg, c, w, x, W, H, X, Y, Z, bh, bi int32
	var bj, bk, aa, bl, ab, bm, bn, bo, bp, ac, bq, br, ad, bs, ae, bt int32
	var af, bu, bv, o, ag, y, bw, bx, I, J, i, ah, ai, by, bz, bA int32
	var bB, aj, bC, ak, bD, bE, bF, bG, al, bH, bI, am, bJ, an, bK, ao int32
	var bL, bM, p, l, bN, ap, q, aq, K, bO, ar, as, L, r, at, bP int32
	var N, bQ, bR, O, au, z, av, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var aw, ax, b1, b2, ay int32
	_ = aP
	A = 0
	az = m.G0
	g = az - 32
	m.G0 = g
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 24
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 28
	m.StepsLeft = b - 1
	aC = Fn728(m, aA, 9009254, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != -1 {
		goto i
	}
j:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = *(*int32)(unsafe.Add(a, uint32(aF-40)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	e = Fn14874(m, aG, 2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	ay = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if aI != 0 {
		goto m
	}
n:
	aJ = m.G0
	d = aJ - 30368
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if aK != 0 {
		goto o
	}
	j = f
	C = A
p:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k < 3 {
		h = 1
		goto b
	}
	if uint32(k) < 5 {
		h = 2
		goto b
	}
	if uint32(k) < 9 {
		h = 3
		goto b
	}
	if uint32(k) < 17 {
		h = 4
		goto b
	}
	if uint32(k) < 33 {
		h = 5
		goto b
	}
	if uint32(k) < 65 {
		h = 6
		goto b
	}
	if uint32(k) < 129 {
		h = 7
		goto b
	}
	if uint32(k) < 257 {
		goto q
	}
	R = 0
r:
	h = R
b:
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = 0
	base.MemoryFill(m, d+36, E, int32(30332))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u * v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if D < E {
		goto s
	}
	S = 8808259
t:
	m.StepsLeft = b - 1
	aP = Fn14561(m, S, 6, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, v, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, u, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = h - 1
	m.StepsLeft = b - 1
	Fn14552(m, (T<<4|T|128)&255, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = j + 2064
	F = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(uint32(F)>>(uint(h)%32)) == 0 {
		goto v
	}
	if 0 <= D {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn14552(m, 44, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, 0, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, 0, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, v, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14813(m, u, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Q != 0 {
		goto y
	}
	U = 0
z:
	m.StepsLeft = b - 1
	Fn14552(m, U, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = 2
	if uint32(h) <= uint32(V) {
		goto A
	}
	G = h
B:
	m.StepsLeft = b - 1
	Fn14552(m, G, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = e
	w = 1
	x = G + w
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = W
	H = w << (uint(x-w) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = H
	X = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(int64(X<<(uint(x)%32)) ^ int64(X))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = int32(int64(H) + int64(w))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = int32(int64(H) + int64(int32(2)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y == W {
		goto C
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y - Z
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bj = Fn14491(m, j, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bk + Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != bl {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bm == ab {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch bo {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
c:
	ag = bj
I:
	base.MemoryFill(m, d+88, int32(255), int32(19968))
	y = 76
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 32 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn14816(m, bw, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	I = d + 20056
	J = d + 44
	i = ag
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah == 0 {
		goto L
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah - ai
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bA = Fn14491(m, j, by, bz)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bB + ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != bC {
		goto d
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bD == ak {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch bF {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	}
d:
	l = bA
R:
	if l != -1 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn14816(m, i, c)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	m.StepsLeft = b - 1
	Fn14816(m, bV, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 59, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn14477(m, C)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
h:
	m.G0 = d + 30368
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if b0 != 0 {
		goto T
	}
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ay = 3
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = 0
	goto n
o:
	aL = m.G0
	s = aL - 16
	m.G0 = s
	m.StepsLeft = b - 1
	aM = Fn14717(m, f, 1, 256, s+12)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.G0 = s + 16
	if aM != 0 {
		goto V
	}
	t = 0
W:
	if t == 0 {
		goto h
	}
	j = t
	C = t
	goto p
V:
	t = aO
	goto W
q:
	R = 8
	goto r
s:
	S = 8808266
	goto t
v:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n-2048))))
	m.StepsLeft = b - 1
	Fn14552(m, aW, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n-1024))))
	m.StepsLeft = b - 1
	Fn14552(m, aY, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	Fn14552(m, a0, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = n + 4
	F = F + 1
	goto u
w:
	m.StepsLeft = b - 1
	Fn14552(m, 33, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 249, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 4, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 1, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, D&255, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14552(m, 0, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto x
y:
	U = 64
	goto z
A:
	G = V
	goto B
C:
	ag = -1
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	goto c
D:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bn + 1
	goto e
H:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bv + 2
	goto e
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = bt + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af < bu {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	o = 1
	goto e
F:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = br + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad < bs {
		goto c
	}
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	o = ae
	goto e
E:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = bp + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac < bq {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	o = 4
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(c+y))) = -1
	y = y - 4
	goto J
L:
	l = -1
	goto R
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	goto d
M:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = bE + 1
	goto f
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = bM + 2
	goto f
P:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = bK + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao < bL {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	p = 1
	goto f
O:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = bI + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am < bJ {
		goto d
	}
	an = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	p = an
	goto f
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = bG + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al < bH {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	p = 4
	goto f
S:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = bN + 1
	ap = l << 4
	q = ap ^ i
	aq = *(*int32)(unsafe.Add(a, uint32(J+q<<2)))
	K = l<<12 + i
	if aq == K {
		goto X
	}
	if 0 <= aq {
		goto Y
	}
	N = q
Z:
	m.StepsLeft = b - 1
	Fn14816(m, i, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = bR + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if O <= 4095 {
		goto aa
	}
	base.MemoryFill(m, d+88, int32(255), int32(19968))
	z = 76
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 32 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = 1
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = av + 2
	m.StepsLeft = b - 1
	Fn14816(m, av, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	i = l
	goto g
X:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(I+q<<1))))
	i = bO
	goto g
Y:
	if i == ap {
		goto ad
	}
	ar = q - 5003
ae:
	as = q
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = as + ar
	if L < 0 {
		goto ag
	}
	r = L
ah:
	at = *(*int32)(unsafe.Add(a, uint32(J+r<<2)))
	if K == at {
		goto ai
	}
	if 0 < at {
		as = r
		goto af
	}
	N = r
	goto Z
ad:
	ar = -1
	goto ae
ag:
	r = L + 5003
	goto ah
ai:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(I+r<<1))))
	i = bP
	goto g
aa:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = O + au
	*(*uint16)(unsafe.Add(a, uint32(I+N<<(uint(au)%32)))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(J+N<<2))) = K
	i = l
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = -1
	z = z - 4
	goto ab
T:
	aw = 3
	if base.B2i32(B == aw)|base.B2i32(uint32(aw) < uint32(B)) == 0 {
		goto aj
	}
ak:
	goto U
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = B
	if uint32(P) <= 10 {
		goto al
	}
	ax = 0
am:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = ax
	goto ak
al:
	ax = P
	goto am
}
func Fn15047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var y, an, z, e, A, bS, ao, ap, B, aq, ar, as, k, f, at, C int32
	var au, D, av, g, l, n, aw, o, ax, ay, az, aA, aB, aC, E, aD int32
	var aE, aF, aG, F, G, H, p, aH, aI, aJ, aK, aL, aM, aN, I, aO int32
	var aP, J, K, aQ, L, bT, aR, aS, N, O, aT, aU, aV, aW, aX, P int32
	var q, Q, d, aY, aZ, R, bU, a0, h, a, a1, a2, r, i, a3, S int32
	var a4, T, a5, j, s, t, a6, a7, u, a8, a9, ba, bb, bc, bd, v int32
	var be, bf, U, bg, bh, bi, V, W, X, bj, Y, w, bk, bl, bm, bn int32
	var bo, bp, bq, Z, br, bs, aa, ab, ac, bt, ad, bV, bu, bv, ae, af int32
	var bw, bx, by, bz, bA, x, ag, bB, ah, bC, bD, bE, bF, bG, bH, ai int32
	var bI, bJ, bK, bL, aj, bM, ak, bW, bN, bO, al, bP, bQ, bR, am int32
	y = 0
	if l2 == y {
		goto e
	}
	an = l2 << 2
	z = l0 + an
	e = z - 4
	if l3 < 0 {
		goto f
	}
	aX = 0
	if l2 == aX {
		q = e
		Q = y
		d = aX
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1+l2<<2-4)))
	if uint32(l3) <= uint32(P) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	if l2 == 1 {
		am = P
		goto d
	}
	q = z - 8
	Q = P
	d = l2 - 1
c:
	if uint32(l3) < 256 {
		goto h
	}
	aY = 9
i:
	if uint32(l3) < 16777216 {
		goto j
	}
	aZ = 25
k:
	if uint32(l3) < 65536 {
		goto l
	}
	R = aZ
m:
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l3)>>(uint(R)%32)))+uint32(_consts[75]))))
	a0 = R + bU
	h = 33 - a0
	a = l3 << (uint(h) % 32)
	a1 = int32(int64(a) ^ int64(int32(-1)))
	a2 = 16
	r = int32(uint32(a) >> (uint(a2) % 32))
	i = base.I32_div_u_s(a1, r)
	a3 = 65535
	S = (a1-r*i)<<(uint(a2)%32) | a3
	a4 = a & a3
	T = a4 * i
	if uint32(T) <= uint32(S) {
		s = i
		t = S
		goto a
	}
	a5 = i - 1
	j = int32(int64(a) + int64(S))
	if uint32(j) < uint32(a) {
		goto n
	}
	if uint32(T) <= uint32(j) {
		goto o
	}
	s = i - 2
	t = int32(int64(a) + int64(j))
a:
	a6 = Q << (uint(h) % 32)
	a7 = t - T
	u = base.I32_div_u_s(a7, r)
	a8 = (a7-u*r)<<16 | 65535
	a9 = u * a4
	if uint32(a8) < uint32(a9) {
		goto p
	}
	v = u
q:
	if d != 0 {
		goto r
	}
	bR = a6
s:
	am = int32(uint32(bR) >> (uint(h) % 32))
d:
	m.StepsLeft = c
	return am
e:
	m.StepsLeft = c
	return 0
f:
	if l2 != 0 {
		goto t
	}
	ap = e
	B = y
	aq = -1
u:
	ar = l3 ^ -1
	as = 16
	k = int32(uint32(l3) >> (uint(as) % 32))
	f = base.I32_div_u_s(ar, k)
	at = 65535
	C = (ar-f*k)<<(uint(as)%32) | at
	au = l3 & at
	D = f * au
	if uint32(D) <= uint32(C) {
		l = f
		n = C
		goto b
	}
	av = f - 1
	g = l3 + C
	if uint32(g) < uint32(l3) {
		goto v
	}
	if uint32(D) <= uint32(g) {
		goto w
	}
	l = f - 2
	n = l3 + g
b:
	aw = n - D
	o = base.I32_div_u_s(aw, k)
	ax = (aw-o*k)<<16 | 65535
	ay = o * au
	if uint32(ax) < uint32(ay) {
		goto x
	}
	E = o
y:
	if 0 <= aq {
		goto z
	}
	aW = B
A:
	am = aW
	goto d
t:
	A = *(*int32)(unsafe.Add(b, uint32(l1+an-4)))
	bS = base.B2i32(uint32(l3) <= uint32(A))
	*(*int32)(unsafe.Add(b, uint32(e))) = bS
	if uint32(l3) <= uint32(A) {
		goto B
	}
	ao = 0
C:
	ap = z - 8
	B = A - ao
	aq = l2 - 2
	goto u
B:
	ao = l3
	goto C
v:
	l = av
	n = g
	goto b
w:
	l = av
	n = g
	goto b
x:
	az = -1
	aA = l3 + ax
	if uint32(aA) < uint32(ay) {
		goto D
	}
	aB = az
E:
	if uint32(aA) < uint32(l3) {
		goto F
	}
	aC = aB
G:
	E = o + aC
	goto y
D:
	aB = -2
	goto E
F:
	aC = az
	goto G
z:
	aD = 16
	aE = int32(uint32(E|l<<(uint(aD)%32)) >> (uint(aD) % 32))
	aF = E & 65535
	aG = 1
	if uint32(l2) <= uint32(aG) {
		goto H
	}
	F = l2
I:
	G = ap
	H = F<<2 + l1 - 8
	p = B
	aH = F - 1
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 16
	aJ = int32(uint32(p) >> (uint(aI) % 32))
	aK = aJ * aE
	aL = aJ * aF
	aM = p & 65535
	aN = aM * aF
	I = aL + aM*aE + int32(uint32(aN)>>(uint(aI)%32))
	if uint32(I) < uint32(aL) {
		goto K
	}
	aO = aK
L:
	aP = 16
	J = *(*int32)(unsafe.Add(b, uint32(H)))
	K = J + (aN&65535 | I<<(uint(aP)%32))
	aQ = p + (aO + int32(uint32(I)>>(uint(aP)%32))) + base.B2i32(uint32(K) < uint32(J)) + 1
	L = J - l3*aQ
	bT = base.B2i32(uint32(K) < uint32(L))
	aR = aQ - bT
	if uint32(K) < uint32(L) {
		goto M
	}
	aS = 0
N:
	N = aS + L
	if uint32(l3) <= uint32(N) {
		goto O
	}
	O = N
	aT = aR
P:
	*(*int32)(unsafe.Add(b, uint32(G))) = aT
	aU = 4
	aV = aH - 1
	if 0 < aV {
		G = G - aU
		H = H - aU
		p = O
		aH = aV
		goto J
	}
	aW = O
	goto A
H:
	F = aG
	goto I
K:
	aO = aK + 65536
	goto L
M:
	aS = l3
	goto N
O:
	O = N - l3
	aT = aR + 1
	goto P
g:
	q = e
	Q = 0
	d = l2
	goto c
h:
	aY = 1
	goto i
j:
	aZ = 17
	goto k
l:
	R = aY
	goto m
n:
	s = a5
	t = j
	goto a
o:
	s = a5
	t = j
	goto a
p:
	ba = -1
	bb = int32(int64(a) + int64(a8))
	if uint32(bb) < uint32(a9) {
		goto Q
	}
	bc = ba
R:
	if uint32(bb) < uint32(a) {
		goto S
	}
	bd = bc
T:
	v = u + bd
	goto q
Q:
	bc = -2
	goto R
S:
	bd = ba
	goto T
r:
	be = v | s<<16
	bf = l1 + d<<2
	U = *(*int32)(unsafe.Add(b, uint32(bf-4)))
	bg = 1
	bh = a0 - bg
	bi = int32(int64(int32(uint32(U)>>(uint(bh)%32))) | int64(a6))
	if d <= bg {
		goto U
	}
	V = int32(uint32(be) >> 16)
	W = v & 65535
	X = q
	bj = d - 1
	Y = bf - 8
	w = bi
	bk = U
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = 16
	bm = int32(uint32(w) >> (uint(bl) % 32))
	bn = bm * V
	bo = bm * W
	bp = w & 65535
	bq = bp * W
	Z = bo + bp*V + int32(uint32(bq)>>(uint(bl)%32))
	if uint32(Z) < uint32(bo) {
		goto W
	}
	br = bn
X:
	bs = 16
	aa = *(*int32)(unsafe.Add(b, uint32(Y)))
	ab = int32(int64(bk<<(uint(h)%32)) | int64(int32(uint32(aa)>>(uint(bh)%32))))
	ac = ab + (bq&65535 | Z<<(uint(bs)%32))
	bt = w + (br + int32(uint32(Z)>>(uint(bs)%32))) + base.B2i32(uint32(ac) < uint32(ab)) + 1
	ad = ab - a*bt
	bV = base.B2i32(uint32(ac) < uint32(ad))
	bu = bt - bV
	if uint32(ac) < uint32(ad) {
		goto Y
	}
	bv = 0
Z:
	ae = bv + ad
	if uint32(a) <= uint32(ae) {
		goto aa
	}
	af = ae
	bw = bu
ab:
	*(*int32)(unsafe.Add(b, uint32(X))) = bw
	bx = 4
	by = X - bx
	bz = bj - 1
	if 0 < bz {
		X = by
		bj = bz
		Y = Y - bx
		w = af
		bk = aa
		goto V
	}
	bA = by
	x = af
	ag = W
	bB = aa
	ah = V
ac:
	bC = 16
	bD = int32(uint32(x) >> (uint(bC) % 32))
	bE = bD * ah
	bF = bD * ag
	bG = x & 65535
	bH = bG * ag
	ai = bF + bG*ah + int32(uint32(bH)>>(uint(bC)%32))
	if uint32(ai) < uint32(bF) {
		goto ad
	}
	bI = bE
ae:
	bJ = 16
	bK = bH&65535 | ai<<(uint(bJ)%32)
	bL = bB << (uint(h) % 32)
	aj = int32(int64(bK) + int64(bL))
	bM = x + (bI + int32(uint32(ai)>>(uint(bJ)%32))) + base.B2i32(uint32(aj) < uint32(bK)) + 1
	ak = bL - bM*a
	bW = base.B2i32(uint32(aj) < uint32(ak))
	bN = bM - bW
	if uint32(aj) < uint32(ak) {
		goto af
	}
	bO = 0
ag:
	al = bO + ak
	if uint32(a) <= uint32(al) {
		goto ah
	}
	bP = al
	bQ = bN
ai:
	*(*int32)(unsafe.Add(b, uint32(bA))) = bQ
	bR = bP
	goto s
U:
	bA = q
	x = bi
	ag = v & 65535
	bB = U
	ah = int32(uint32(be) >> 16)
	goto ac
W:
	br = bn + 65536
	goto X
Y:
	bv = a
	goto Z
aa:
	af = ae - a
	bw = bu + 1
	goto ab
ad:
	bI = bE + 65536
	goto ae
af:
	bO = a
	goto ag
ah:
	bP = al - a
	bQ = bN + 1
	goto ai
}
func Fn15077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, c, a3, a4, a5, ae, a6, a7, a8, e, h, a9, af, n, o int32
	var ba, ag, ah, C, j, ai, aj, ak, D, E, al, bb, am, F, G, an int32
	var ao, H, I, p, q, bc, J, bd, ap, be, aq, bf, ar, as, at, au int32
	var av, r, K, s, L, t, bg, aw, bh, ax, bi, N, bj, ay, az, aA int32
	var O, P, aB, bk, aC, aD, k, bl, bm, bn, f, i, aE, u, v, aF int32
	var aG, l, Q, aH, R, S, T, aI, bo, aJ, U, V, aK, aL, W, X int32
	var w, x, bp, Y, bq, aM, br, aN, bs, aO, aP, aQ, aR, aS, y, Z int32
	var z, aa, A, bt, aT, bu, aU, bv, ab, bw, aV, aW, aX, ac, ad, aY int32
	var bx, aZ, a0, a1, by, a2, g int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d <= c {
		goto d
	}
	k = 0 - c
	if B < k {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = bn
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aE - 1
	if aE == 0 {
		goto g
	}
	if base.B2i32(i == f)|base.B2i32(uint32(k) < 2) != 0 {
		goto b
	}
	aQ = c ^ -1
	aR = 3
	aS = aQ & aR
	if uint32(aR) <= uint32(c+4) {
		goto h
	}
	aW = 1
i:
	aX = aW << 2
	ac = i + aX
	ad = aX + f
	aY = aS
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx
	aZ = 4
	a0 = aY - 1
	if a0 != 0 {
		ac = ac + aZ
		ad = ad + aZ
		aY = a0
		goto j
	}
b:
	a1 = -1
	by = *(*int32)(unsafe.Add(a, uint32(f+(c^a1)<<2)))
	if by != 0 {
		goto k
	}
	a2 = a1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2 - c
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(e+c<<2))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0 - (c + g)
	m.StepsLeft = b
	return
d:
	if c == 0 {
		goto m
	}
	if B <= c {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = a8
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	af = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af == 0 {
		goto p
	}
	if base.B2i32(c == 1)|base.B2i32(h == e) != 0 {
		g = d
		goto a
	}
	at = c - 1
	au = 3
	av = at & au
	if uint32(au) <= uint32(c-2) {
		goto q
	}
	az = 1
r:
	aA = az << 2
	O = h + aA
	P = aA + e
	aB = av
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	aC = 4
	aD = aB - 1
	if aD != 0 {
		O = O + aC
		P = P + aC
		aB = aD
		goto s
	}
	g = d
	goto a
m:
	if B <= 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = a5
u:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	a3 = Fn14974(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		ae = a3
		goto u
	}
c:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	a6 = Fn14974(m, l0, c+1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	e = a6
	goto o
p:
	n = 4
	o = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == c-1 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+h)))
	ag = 1
	ah = ba + ag
	*(*int32)(unsafe.Add(a, uint32(n+e))) = ah
	C = n + 4
	j = o + ag
	if ah == 0 {
		n = C
		o = j
		goto v
	}
	if h == e {
		g = d
		goto a
	}
	ai = o + 2
	if c <= ai {
		g = d
		goto a
	}
	aj = c ^ 2
	if (aj-j+1)&3 != 0 {
		goto x
	}
	G = ai
y:
	if uint32(c-j-2) < 3 {
		g = d
		goto a
	}
	an = G << 2
	ao = c - G
	H = h
	I = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = I + an
	q = H + an
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	J = 4
	bd = *(*int32)(unsafe.Add(a, uint32(q+J)))
	*(*int32)(unsafe.Add(a, uint32(p+J))) = bd
	ap = 8
	be = *(*int32)(unsafe.Add(a, uint32(q+ap)))
	*(*int32)(unsafe.Add(a, uint32(p+ap))) = be
	aq = 12
	bf = *(*int32)(unsafe.Add(a, uint32(q+aq)))
	*(*int32)(unsafe.Add(a, uint32(p+aq))) = bf
	ar = 16
	as = ao - J
	if as != 0 {
		ao = as
		H = H + ar
		I = I + ar
		goto z
	}
	g = d
	goto a
w:
	g = 1
	goto a
x:
	ak = 0
	D = C + h
	E = C + e
	al = ak
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	am = 4
	F = al - 1
	if ak-(aj-(j-1))&3 != F {
		D = D + am
		E = E + am
		al = F
		goto A
	}
	G = j - F + 1
	goto y
q:
	r = 0
	K = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + e
	L = 4
	t = r + h
	bg = *(*int32)(unsafe.Add(a, uint32(t+L)))
	*(*int32)(unsafe.Add(a, uint32(s+L))) = bg
	aw = 8
	bh = *(*int32)(unsafe.Add(a, uint32(t+aw)))
	*(*int32)(unsafe.Add(a, uint32(s+aw))) = bh
	ax = 12
	bi = *(*int32)(unsafe.Add(a, uint32(t+ax)))
	*(*int32)(unsafe.Add(a, uint32(s+ax))) = bi
	N = 16
	bj = *(*int32)(unsafe.Add(a, uint32(t+N)))
	*(*int32)(unsafe.Add(a, uint32(s+N))) = bj
	ay = K + L
	if at&-4 != ay {
		r = r + N
		K = ay
		goto B
	}
	if av == 0 {
		g = d
		goto a
	}
	az = K + 5
	goto r
e:
	m.StepsLeft = b - 1
	bl = Fn14974(m, l0, k)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	f = bl
	goto f
g:
	u = 4
	v = -3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v+c == -4 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u+i)))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(u+f))) = aF - aG
	l = v + aG
	Q = u + 4
	if aF == 0 {
		u = Q
		v = l
		goto C
	}
	if i == f {
		goto b
	}
	aH = v + 5
	if k <= aH {
		goto b
	}
	if (k-l)&3 != 0 {
		goto D
	}
	V = aH
E:
	if uint32(l+c+7) < 3 {
		goto b
	}
	aK = V << 2
	aL = 0 - (V + c)
	W = f
	X = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = W + aK
	x = X + aK
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	Y = 4
	bq = *(*int32)(unsafe.Add(a, uint32(x+Y)))
	*(*int32)(unsafe.Add(a, uint32(w+Y))) = bq
	aM = 8
	br = *(*int32)(unsafe.Add(a, uint32(x+aM)))
	*(*int32)(unsafe.Add(a, uint32(w+aM))) = br
	aN = 12
	bs = *(*int32)(unsafe.Add(a, uint32(x+aN)))
	*(*int32)(unsafe.Add(a, uint32(w+aN))) = bs
	aO = 16
	aP = aL - Y
	if aP != 0 {
		aL = aP
		W = W + aO
		X = X + aO
		goto F
	}
	goto b
D:
	R = 0
	S = Q + i
	T = Q + f
	aI = R
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bo
	aJ = 4
	U = aI - 1
	if R-(R-(l+c))&3 != U {
		S = S + aJ
		T = T + aJ
		aI = U
		goto G
	}
	V = l - U + 4
	goto E
h:
	y = 0
	Z = d
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + f
	aa = 4
	A = y + i
	bt = *(*int32)(unsafe.Add(a, uint32(A+aa)))
	*(*int32)(unsafe.Add(a, uint32(z+aa))) = bt
	aT = 8
	bu = *(*int32)(unsafe.Add(a, uint32(A+aT)))
	*(*int32)(unsafe.Add(a, uint32(z+aT))) = bu
	aU = 12
	bv = *(*int32)(unsafe.Add(a, uint32(A+aU)))
	*(*int32)(unsafe.Add(a, uint32(z+aU))) = bv
	ab = 16
	bw = *(*int32)(unsafe.Add(a, uint32(A+ab)))
	*(*int32)(unsafe.Add(a, uint32(z+ab))) = bw
	aV = Z + aa
	if aQ&2147483644 != aV {
		y = y + ab
		Z = aV
		goto H
	}
	if aS == 0 {
		goto b
	}
	aW = Z + 5
	goto i
k:
	a2 = 0
	goto l
}
func Fn16046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, v, aU, aV, K, L, aW, aX, aY, o, aZ, a0, al, am, a1, a2 int32
	var d, an, ao, e, N, w, x, y, z, O, ap, aq, ar, as, at, a3 int32
	var p, a4, au, P, a5, A, i, av, aw, ax, Q, R, f, S, q, j int32
	var B, k, a6, T, ay, a7, az, aA, a8, l, a9, aB, U, C, V, ba int32
	var bb, bc, c, bd, be, bf, aC, aD, bg, aE, aF, bh, bi, D, r, s int32
	var aG, aH, aI, W, n, X, Y, Z, aa, ab, bj, bk, bl, g, bm, bn int32
	var bo, aJ, ac, aK, aL, aM, aN, aO, E, F, G, H, I, aP, t, ad int32
	var ae, J, af, ag, bp, bq, ah, ai, br, bs, bt, h, aQ, bu, aR, bv int32
	var bw, aS, aT, u, aj int32
	ak = 0
	if 1114111 < uint32(l1) {
		u = -1
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU <= l1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 != 0 {
		goto n
	}
	d = am
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = -1
	e = l1
	N = ao
	w = ak
	x = d
	y = ak
	z = ao
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if O != 0 {
		goto q
	}
	ap = 0
r:
	if base.B2i32(65535 < e)|ap == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto t
	}
	at = 2040
u:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(e)>>13)&524286+at))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(e)>>8)&62+a3<<1))))
	if base.B2i32(z != p)|base.B2i32(e-l1 < 512) == 0 {
		goto v
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if a4 == p {
		goto w
	}
	A = p
	i = 16
	av = p
	aw = 32
	ax = int32(uint32(e)>>4) & 31
x:
	Q = 1
	R = i - Q
	f = e
	S = N
	q = w
	j = x
	B = y
	k = ax
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) <= 32767 {
		goto z
	}
	T = 1
	ay = an + A&32767<<(uint(Q)%32) + k&2147483640<<(uint(T)%32) + k>>3<<(uint(T)%32)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	az = k << (uint(T) % 32) & 14
	aA = 2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+az+aA))))
	l = a7<<(uint(az+aA)%32)&196608 | a8
A:
	if base.B2i32(l != S)|base.B2i32(f-l1 < i) == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a9 == l {
		goto C
	}
	C = l + f&R
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		c = -1
	}
c:
	if B&1 != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = base.B2i32(c == aD)
	if c == aD {
		goto H
	}
	aE = c
I:
	aF = 0
	if base.B2i32(l2 == aF)|bg == aF {
		goto J
	}
	D = aE
K:
	if l3 == 0 {
		r = c
		s = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	r = c
	s = D
d:
	aG = 1
	aH = f + aG
	if aH&R == 0 {
		goto L
	}
	aI = 1
	W = C + aI
	n = f
	X = r
	Y = W
	Z = W << 2
	aa = W << (uint(aI) % 32)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		g = -1
	}
e:
	if g != X {
		goto Q
	}
	ac = X
R:
	aK = 1
	aL = 2
	if (n+aL)&R != 0 {
		n = n + aK
		X = ac
		Y = Y + aK
		Z = Z + 4
		aa = aa + aL
		goto M
	}
	aM = n + 2
	aN = ac
	aO = 1
S:
	E = aM
	F = l
	G = aN
	H = s
	I = aO
i:
	aP = k + 1
	if aP < aw {
		f = E
		S = F
		q = G
		j = H
		B = I
		k = aP
		goto y
	}
	t = E
	ad = F
	ae = G
	J = H
	af = I
	ag = av
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t < bp {
		e = t
		N = ad
		w = ae
		x = J
		y = af
		z = ag
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = bq - 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		h = -1
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bu = base.B2i32(h == aQ)
	if h == aQ {
		goto W
	}
	aR = h
X:
	if base.B2i32(l2 == 0)|bu != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bv = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, h)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aS = bv
Z:
	if aS == J {
		goto aa
	}
	aT = t - 1
ab:
	u = aT
b:
	m.StepsLeft = b
	return u
g:
	m.StepsLeft = b
	return aj - 1
m:
	if l3 == 0 {
		u = 1114111
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = aV - 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		o = -1
	}
h:
	if l2 != 0 {
		goto af
	}
	al = o
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	m.StepsLeft = b
	return 1114111
ae:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	o = aY
	goto h
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(L+K<<2)))
	o = aX
	goto h
ac:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(L+K<<1))))
	o = aW
	goto h
af:
	m.StepsLeft = b - 1
	aZ = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		al = aZ
		goto ag
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	a1 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, am)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = a1
	goto o
q:
	ap = base.B2i32(4096 <= e)
	goto r
s:
	aq = 64
	if O != 0 {
		goto ah
	}
	ar = 1024
ai:
	A = 0
	i = aq
	av = z
	aw = ar
	ax = e >> 6
	goto x
ah:
	ar = aq
	goto ai
t:
	at = 128
	goto u
v:
	t = e + 512
	ad = N
	ae = w
	J = x
	af = y
	ag = z
	goto j
w:
	if y&1 != 0 {
		goto aj
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		P = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	P = au
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = e&-512 + 512
	ad = a5
	ae = P
	J = d
	af = 1
	ag = p
	goto j
aj:
	if d == x {
		P = w
		goto k
	}
	aj = e
	goto g
z:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(an+A<<(uint(Q)%32)+k<<1))))
	l = a6
	goto A
B:
	E = f + i
	F = S
	G = q
	H = j
	I = B
	goto i
C:
	if B&1 != 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		U = aB
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	U = aB
l:
	E = (f + i) & (0 - i)
	F = l
	G = U
	H = d
	I = 1
	goto i
ak:
	if d == j {
		U = q
		goto l
	}
	aj = f
	goto g
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C+V))))
	c = bc
	goto c
E:
	bb = *(*int32)(unsafe.Add(a, uint32(V+C<<2)))
	c = bb
	goto c
D:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(V+C<<1))))
	c = ba
	goto c
G:
	if c == q {
		goto al
	}
	if l2 != 0 {
		goto am
	}
an:
	aj = f
	goto g
al:
	r = q
	s = j
	goto d
am:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bd != c {
		goto ao
	}
	aC = d
ap:
	if aC == j {
		r = c
		s = j
		goto d
	}
	goto an
ao:
	m.StepsLeft = b - 1
	be = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aC = be
	goto ap
H:
	aE = d
	goto I
J:
	m.StepsLeft = b - 1
	bh = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	D = bh
	goto K
L:
	aM = aH
	aN = r
	aO = aG
	goto S
P:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab+Y))))
	g = bl
	goto e
O:
	bk = *(*int32)(unsafe.Add(a, uint32(ab+Z)))
	g = bk
	goto e
N:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ab+aa))))
	g = bj
	goto e
Q:
	if l2 == 0 {
		u = n
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bm != g {
		goto aq
	}
	aJ = d
ar:
	if aJ != s {
		u = n
		goto b
	}
	ac = g
	goto R
aq:
	m.StepsLeft = b - 1
	bn = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aJ = bn
	goto ar
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ai))))
	h = bt
	goto f
U:
	bs = *(*int32)(unsafe.Add(a, uint32(ai+ah<<2)))
	h = bs
	goto f
T:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ai+ah<<1))))
	h = br
	goto f
W:
	aR = d
	goto X
Y:
	aS = aR
	goto Z
aa:
	aT = 1114111
	goto ab
}
func Fn16346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ai, e, aj, G, c, d, ak, k, al, am, H, h, I, an, ao int32
	var J, K, ap, aq, ar, l, as, at, q, au, L, av, y, aw, ax, ay int32
	var az, aA, aB, aC, aD, z, N, O, aE, r, P, Q, aF, R, s, t int32
	var A, aG, aH, aI, aJ, S, aK, u, aL, aM, n, aN, f, aO, aP, T int32
	var i, U, aQ, aR, V, W, aS, aT, j, X, aU, v, Y, B, aV, aW int32
	var Z, aX, aa, aY, aZ, a0, a1, a2, a3, o, a4, a5, w, a6, a7, C int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, D, ab, ac, bh, x, ad, bi int32
	var E, bj, ae, bk, g, bl, F, bm, bn, bo, bp, af, ag, ah int32
	p = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < aj {
		goto i
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	c = e + 8
	d = e + 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	k = Fn15735(m, ak, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ar {
		s = p
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	q = m.T0[at].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if av == L {
		goto p
	}
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15725(m, ay, q, l, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aA {
		s = p
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aB + 1
	s = p
d:
	t = s
e:
	if t != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aH {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	S = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
		*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL + 1
	}
s:
	aM = m.G0
	n = aM - 16
	m.G0 = n
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn15735(m, aN, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	m.StepsLeft = b - 1
	w = m.T0[a5].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a3
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a7 == 0 {
		goto u
	}
v:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15725(m, ba, w, o, n+12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < bc {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bd + 1
c:
	m.StepsLeft = b - 1
	Fn16332(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	m.G0 = n + 16
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != bj {
		goto b
	}
	ae = E
w:
	m.StepsLeft = b - 1
	Fn16006(m, ae)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < bl {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g == F {
		goto j
	}
	if F != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if g == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn + 1
z:
	m.StepsLeft = b - 1
	Fn16006(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
k:
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ag <= af {
		goto A
	}
	ah = af
B:
	if ah != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+8))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N - O
	if N != O {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE - 1
l:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == 0 {
		t = 1
		goto e
	}
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Q + P
	if Q != 0 {
		s = P
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF + R
	t = R
	goto e
a:
	m.StepsLeft = b
	return
n:
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h != 0 {
		goto C
	}
	if H != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aq != 0 {
		goto g
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I + 1
	if I == 0 {
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J - K
	if J == K {
		goto G
	}
H:
	if base.B2i32(H == 0)&base.B2i32(h == ao) != 0 {
		goto D
	}
	goto g
E:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an + 1
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap - 1
	goto H
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	t = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(y)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + y
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax + y
	goto q
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A == aG {
		ae = A
		goto w
	}
	goto b
h:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab - ac
	if ab != ac {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bh - 1
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ad + 1
	if ad != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi + 1
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	goto c
t:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i != 0 {
		goto J
	}
	if T != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aT != 0 {
		goto h
	}
K:
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aU
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Y == 0 {
		goto L
	}
M:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = aX - Z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	if aa != 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY - 1
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
J:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + 1
	if U == 0 {
		goto N
	}
O:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V - W
	if V == W {
		goto P
	}
Q:
	if base.B2i32(T == 0)&base.B2i32(i == aR) != 0 {
		goto K
	}
	goto h
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ + 1
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS - 1
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l0
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(B)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV + B
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW + B
	goto M
u:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(C)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9 + C
	goto v
j:
	if g == 0 {
		goto k
	}
	goto z
x:
	m.StepsLeft = b - 1
	Fn16006(m, F)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto y
A:
	ah = bp
	goto B
}
func Fn16397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var bf, t, R, aq, i, ar, as, at, au, o, bg, S, A, bh, u, av int32
	var bi, F, aw, ax, ay, az, T, aA, bj, v, w, p, g, bk, aB, U int32
	var V, b, W, G, X, q, f, x, Y, Z, aC, bl, aD, B, aE, bm int32
	var aF, H, bn, aG, aH, aI, aJ, aK, aL, I, aa, bo, aM, aN, ab, aO int32
	var J, c, j, k, ac, aP, ad, ae, af, r, aQ, aR, aS, aT, bp, aU int32
	var ag, ah, K, aV, ai, aj, aW, ak, aX, aY, y, C, L, N, d, aZ int32
	var a0, a1, bq, a2, O, s, a3, br, D, a4, a5, a6, a7, bs, a8, a9 int32
	var bt, ba, bb, P, bc, al, z, am, an, ao, Q, bd, bu, l, n, bv int32
	var be, ap, E, e int32
	bf = m.G0
	t = bf - 16
	m.G0 = t
	switch l2 {
	case 0, 3:
		i = l1
		goto g
	case 1:
		goto o
	case 2, 4:
		goto p
	default:
		e = -1
	}
a:
	m.G0 = t + 16
	m.StepsLeft = h
	return e
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < v {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aU = 1
	ag = v + aU
	ah = p - aU
	K = w - 4
s:
	aV = 0
	if base.B2i32(K <= aV)|base.B2i32(aV <= ag) != 0 {
		l = ah
		n = K
		goto d
	}
	ai = ag
	aj = ah
	aW = K
t:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	ak = 1
	aX = aW - ak
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aX
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aX+g))))
	if 0 <= aY {
		goto u
	}
	y = t + 12
	C = aY & 255
	if C&192 != 128 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L <= 0 {
		goto b
	}
	N = L - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+N))))
	if uint32((d+62)&255) <= 50 {
		goto v
	}
	if base.B2i32(N <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto b
	}
	a2 = C & 63
	O = L - 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+O))))
	if uint32((s+32)&255) <= 20 {
		goto w
	}
	if base.B2i32(O <= 0)|base.B2i32(-65 < base.I32_extend8_s(s)) != 0 {
		goto b
	}
	a8 = L - 3
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+a8))))
	if 4 < uint32((a9+16)&255) {
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[76]))))
	ba = a9 & 7
	if int32(uint32(bt)>>(uint(ba)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	bb = s<<12&258048 | ba<<18
	P = bb | (d<<6&4032 | a2)
	bc = 65534
	if base.B2i32(uint32(P) < 64976)|1|(base.B2i32(P&bc != bc)|base.B2i32(1114111 < uint32(bb)))&base.B2i32(65008 <= uint32(P)) != 0 {
		al = P
		goto h
	}
	z = 1114111
e:
	if z < 65536 {
		am = ak
		an = -1
		goto l
	}
	if -1 <= ai {
		goto x
	}
	am = 2
	an = -2
l:
	ao = aj + an
	Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = ai + am
	if 0 <= bd {
		l = ao
		n = Q
		goto d
	}
	if 0 < Q {
		ai = bd
		aj = ao
		aW = Q
		goto t
	}
	l = ao
	n = Q
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = bv
	ap = l
	E = n
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	if 0 <= be {
		goto z
	}
	if 1 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	e = E
	goto a
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = av
	w = bj
	p = u
	goto k
m:
	ax = 0
	if F <= ax-l1 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < ay-F {
		v = l1
		w = F
		p = aw
		goto k
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	if T < az {
		goto D
	}
	aA = T
E:
	e = aA
	goto a
F:
	if l1 == 0 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = bi
	aw = R
	goto m
H:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(i) {
		goto I
	}
	S = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(S <= A)&base.B2i32(uint32(int32(uint32(A)>>1)) <= uint32(i)) == S {
		goto J
	}
	if o < 0 {
		goto K
	}
	if i-A <= o-i {
		u = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	u = o
i:
	av = i - u
	if av != 0 {
		goto B
	}
	e = u
	goto a
L:
	as = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	if l1 < at {
		F = au
		aw = as
		goto m
	}
	e = -2
	goto a
g:
	ar = 0
	if ar < i {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = ar
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq < 0 {
		goto L
	}
	i = l1 + aq
	goto g
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R < 0 {
		goto F
	}
	i = l1 + R
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	e = o
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = S
	goto i
K:
	u = A
	goto i
G:
	e = -2
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = ax
	goto a
D:
	aA = -2
	goto E
q:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bk != 0 {
		goto M
	}
	U = v
	V = p
N:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(U == 0)|base.B2i32(b <= w) != 0 {
		ad = w
		ae = V
		goto j
	}
	W = U
	G = w
	X = V
O:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	q = -1
	f = G + 1
	x = int32(*(*int8)(unsafe.Add(a, uint32(G+g))))
	if base.B2i32(f == b)|base.B2i32(0 <= x) != 0 {
		J = f
		goto f
	}
	Y = x & 255
	if 4294967264 <= uint32(x) {
		goto P
	}
	if uint32(x) < 4294967234 {
		J = f
		goto f
	}
	I = f
	aa = Y & 31
Q:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I+g))))
	aM = bo ^ -128
	if 63 < uint32(aM&255) {
		J = I
		goto f
	}
	aN = 1
	ab = I + aN
	if uint32(aa) < 1024 {
		c = ab
		j = aN
		k = q
		goto c
	}
	if 1 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM&255 | aa<<6
	aO = 1
	af = ab
	r = X + aO
	aQ = -1
	aR = aO
S:
	if af != b {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS < 0 {
		goto U
	}
	if 0 <= p {
		l = r
		n = b
		goto d
	}
	aT = aS + aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT
	be = aT
	ap = r
	E = b
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aB = 1
	U = v - aB
	V = p + aB
	goto N
j:
	af = ad
	r = ae
	aQ = 0
	aR = 0
	goto S
V:
	ad = c
	ae = ac
	goto j
c:
	ac = X + j
	aP = W + k
	if aP <= 0 {
		ad = c
		ae = ac
		goto j
	}
	if c < b {
		W = aP
		G = c
		X = ac
		goto O
	}
	goto V
f:
	c = J
	j = 1
	k = q
	goto c
P:
	if uint32(x) <= 4294967279 {
		goto W
	}
	if 4294967284 < uint32(x) {
		J = f
		goto f
	}
	B = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aE)>>4))+uint32(_consts[77]))))
	aF = Y - 240
	if int32(uint32(bm)>>(uint(aF)%32))&B == 0 {
		goto X
	}
	H = G + 2
	if b == H {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H+g))))
	aG = bn ^ -128
	if 63 < uint32(aG&255) {
		goto Z
	}
	aH = aG
	aI = H
	aJ = B
	aK = aE&63 | aF<<6
aa:
	aL = aI + 1
	if b == aL {
		goto ab
	}
	I = aL
	aa = aH&255 | aK<<6
	goto Q
W:
	Z = 1
	aC = Y & 15
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[78]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	if int32(uint32(bl)>>(uint(int32(uint32(aD)>>5))%32))&Z != 0 {
		aH = aD & 63
		aI = f
		aJ = Z
		aK = aC
		goto aa
	}
	c = f
	j = Z
	k = q
	goto c
X:
	c = f
	j = B
	k = q
	goto c
Y:
	c = b
	j = B
	k = q
	goto c
Z:
	c = H
	j = B
	k = q
	goto c
ab:
	c = b
	j = aJ
	k = q
	goto c
R:
	c = ab
	j = 2
	k = -2
	goto c
T:
	l = r
	n = af
	goto d
U:
	if p < 0 {
		l = r
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR + r
	l = r
	n = b
	goto d
r:
	ag = v
	ah = p
	K = w
	goto s
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	bu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	l = aj - 1
	n = bu + 4
	goto d
u:
	am = ak
	an = -1
	goto l
n:
	z = 65533
	goto e
h:
	z = al
	goto e
ac:
	al = 65533
	goto h
b:
	goto ac
v:
	if uint32(d) <= 223 {
		goto ad
	}
	if uint32(d) <= 239 {
		goto ae
	}
	a0 = d & 7
	a1 = int32(uint32(C)>>4)&11 + 11519472
af:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if int32(uint32(bq)>>(uint(a0)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	goto n
ad:
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	z = C&63 | d<<6 - 12288
	goto e
ae:
	aZ = 5
	a0 = int32(uint32(C)>>(uint(aZ)%32)) & aZ
	a1 = d&15 + 8957455
	goto af
w:
	if uint32(s) <= 239 {
		goto ag
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[76]))))
	if int32(uint32(bs)>>(uint(s&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	goto n
ag:
	a3 = s & 15
	br = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[78]))))
	if int32(uint32(br)>>(uint(int32(uint32(d)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	D = d<<6&4032 | a3<<12 | a2
	if base.B2i32(uint32(D) < 64976)|1 != 0 {
		al = D
		goto h
	}
	a4 = 65535
	a5 = 65534
	if D&a5 == a5 {
		goto ah
	}
	a6 = D
ai:
	if uint32(D) < 65008 {
		goto aj
	}
	a7 = a6
ak:
	z = a7
	goto e
ah:
	a6 = a4
	goto ai
aj:
	a7 = a4
	goto ak
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	e = ap
	goto a
A:
	e = -2
	goto a
}
func Fn17208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, am, j, d, e, an, ao, ap, p, t, aq, H, ar, as, at, u int32
	var au, I, av, aw, ax, ay, J, az, q, v, aA, K, aB, aC, aD, aE int32
	var aF, aG, aH, L, aI, aJ, aK, aL, c, aM, N, aN, aO, aP, aQ, aR int32
	var aS, k, aT, f, aU, aV, O, g, aW, h, aX, aY, z, aZ, a0, a1 int32
	var a2, a3, P, a4, n, a5, a6, a7, Q, r, R, A, S, a8, B, a9 int32
	var w, i, T, U, V, o, C, W, X, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, Y, Z, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, D int32
	var bu, bv, bw, bx, aa, by, ab, ac, bz, bA, bB, ad, ae, s, af, E int32
	var ag, ah, bC, bD, bE, ai, bF, bG, bH, bI, bJ, bK, aj, ak, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, l, bW, al, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, x, b5, b6 int32
	var F, G int64
	_, _, _, _, _, _, _, _, _, _ = aw, aG, bf, bk, bm, bq, bH, bM, bO, bS
	y = 0
	am = m.G0
	j = am - 272
	m.G0 = j
	d = j + 140
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(y)
	e = j + 8
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 20
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch ap {
	case 0, 3:
		goto n
	case 1, 4:
		goto o
	case 2:
		H = 0
		goto h
	case 5, 6:
		goto p
	case 7, 8:
		goto q
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = l0 + 264
	m.StepsLeft = b - 1
	Fn17721(m, ao, 1, H, ar, as, at, 0, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = l0 + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	aw = Fn17094(m, u, d, 0, I, av, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch az {
	case 0, 3:
		goto s
	case 1, 4:
		goto t
	case 2:
		K = J
		goto i
	case 5, 6:
		goto u
	case 7, 8:
		goto v
	default:
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto r
e:
	aq = *(*int32)(unsafe.Add(a, uint32(t+p<<2)))
	H = aq
	goto h
q:
	if 4 <= uint32(p) {
		goto c
	}
	t = 43741796
	goto e
p:
	if 4 <= uint32(p) {
		goto c
	}
	t = 43741780
	goto e
o:
	if 4 <= uint32(p) {
		goto c
	}
	t = 43741764
	goto e
n:
	if 4 <= uint32(p) {
		goto c
	}
	t = 43741748
	goto e
a:
	m.StepsLeft = b
	return 0
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	m.StepsLeft = b - 1
	Fn17721(m, ay, J, K, aB, aC, aD, 0, u)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	aG = Fn17094(m, u, e, 0, I, aF, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	l = Fn15493(m, 284)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if l == 0 {
		x = y
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(al)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 43714956
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	Fn17045(m, l+4, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17045(m, l+136, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+269)) = uint8(b1)
	b4 = bZ ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l)+268)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(l+272))) = 0
	x = l
g:
	m.StepsLeft = b - 1
	Fn17044(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17044(m, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.G0 = j + 272
	m.StepsLeft = b
	return x
i:
	goto w
f:
	aA = *(*int32)(unsafe.Add(a, uint32(v+q<<2)))
	K = aA
	goto i
v:
	if 4 <= uint32(q) {
		goto d
	}
	v = 43741796
	goto f
u:
	if 4 <= uint32(q) {
		goto d
	}
	v = 43741780
	goto f
t:
	if 4 <= uint32(q) {
		goto d
	}
	v = 43741764
	goto f
s:
	if 4 <= uint32(q) {
		goto d
	}
	v = 43741748
	goto f
x:
	m.StepsLeft = b - 1
	c = Fn15493(m, 716)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c == 0 {
		x = y
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = aP ^ 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = m.G0
	f = aT - 304
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 43714956
	m.StepsLeft = b - 1
	Fn17045(m, c+4, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17045(m, c+136, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = O
	*(*uint8)(unsafe.Add(a, uint32(c)+269)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43714860
	g = c + 284
	F = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(g))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c + 336
	aW = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 11519572
	h = c + 500
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = G
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(h))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 552
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = 11519572
	z = c + 436
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aZ <= 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a3 != 0 {
		goto y
	}
	P = j + 224
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+(a1+P)-1))))
	if a4 != 39 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if n == 0 {
		C = -1
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a7 != 0 {
		goto A
	}
	Q = j + 144
B:
	r = a5<<1 + Q
	R = 1
	A = n - R
	S = int32(*(*uint16)(unsafe.Add(a, uint32(r+A<<(uint(R)%32)))))
	if base.B2i32(S&64512 != 56320)|base.B2i32(n < 2) == 0 {
		goto C
	}
	w = A
	i = S
D:
	if i&63488 != 55296 {
		o = i
		goto b
	}
	if i&1024 == 0 {
		goto E
	}
	if w <= 0 {
		o = i
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(r+w<<1-2))))
	if V&64512 != 55296 {
		o = i
		goto b
	}
	o = i + V<<10 - 56613888
b:
	C = o
k:
	W = f + 152
	X = 0
	m.StepsLeft = b - 1
	Fn17082(m, W, k, X, X, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bb = Fn16092(m, W, C)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn16077(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, z)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
G:
	m.StepsLeft = b - 1
	bq = Fn16079(m, f+152)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
H:
	D = c + 652
	bu = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if bu <= 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bx != 0 {
		goto I
	}
	aa = j + 92
J:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aa))))
	if by != 39 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if ab != 0 {
		goto K
	}
	ag = -1
L:
	ah = f + 152
	m.StepsLeft = b - 1
	Fn17082(m, ah, k, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn16092(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn16077(m, h)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, D)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
N:
	m.StepsLeft = b - 1
	bS = Fn16079(m, f+152)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
O:
	m.G0 = f + 304
	x = c
	goto g
j:
	m.StepsLeft = b - 1
	Fn16077(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, z)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto H
y:
	P = a2
	goto z
A:
	Q = a6
	goto B
C:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r+n<<1-4))))
	if a8&64512 == 55296 {
		goto P
	}
	B = A
Q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(r+B<<1))))
	w = B
	i = a9
	goto D
P:
	B = n - 2
	goto Q
E:
	T = w + 1
	if n == T {
		o = i
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(r+T<<1))))
	if U&64512 != 56320 {
		o = i
		goto b
	}
	C = i<<10 + U - 56613888
	goto k
F:
	m.StepsLeft = b - 1
	Fn17082(m, f, k, 1, 0, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16075(m, g, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn16079(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16129(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bi {
		goto R
	}
	Y = k + 2772
S:
	m.StepsLeft = b - 1
	Z = Fn15601(m, f, Y)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn15615(m, z, Z)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bm = Fn15607(m, Z)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto G
R:
	Y = k + 1860
	goto S
l:
	m.StepsLeft = b - 1
	Fn16077(m, h)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, D)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto O
I:
	aa = bw
	goto J
K:
	ac = 1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB != 0 {
		goto T
	}
	ad = j + 12
U:
	ae = bz<<(uint(ac)%32) + ad
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(ab == ac)|base.B2i32(s&63488 != 55296)|s&1024 != 0 {
		E = s
		goto m
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if af&64512 != 56320 {
		E = s
		goto m
	}
	E = s<<10 + af - 56613888
m:
	ag = E
	goto L
T:
	ad = bA
	goto U
M:
	ai = 1
	m.StepsLeft = b - 1
	Fn17082(m, f, k, ai, ai, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16075(m, h, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bH = Fn16079(m, f)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16129(m, h)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bK {
		goto V
	}
	aj = k + 2580
W:
	m.StepsLeft = b - 1
	ak = Fn15601(m, f, aj)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn15615(m, D, ak)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn15607(m, ak)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto N
V:
	aj = k + 1860
	goto W
}
func Fn17523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, cF, w, c, cG, g, f, x, ar, bn, cH, cI, cJ, cK, bo, bp int32
	var as, cL, cM, cN, E, cO, cP, bq, br, at, bs, y, z, bt, bu, T int32
	var U, A, B, bv, V, bw, bx, by, au, av, bz, O, C, bA, s, bB int32
	var t, cQ, bC, bD, cR, aw, cS, ax, ay, cT, W, X, bE, p, F, cU int32
	var P, bF, bG, bH, G, D, az, bI, H, h, I, cV, cW, q, bJ, Y int32
	var bK, cX, aA, cY, bL, cZ, J, aB, aC, bM, bN, bO, bP, u, i, v int32
	var Z, aD, aE, aF, c0, aG, aH, aa, aI, aJ, aK, aL, aM, c1, aN, aO int32
	var aP, ab, aQ, ac, ad, ae, af, K, Q, j, bQ, bR, aR, bS, aS, c2 int32
	var aT, bT, bU, bV, bW, bX, bY, k, bZ, l, c3, b0, c4, b1, c5, b2 int32
	var c6, b3, c7, b4, c8, b5, c9, b6, da, ag, b7, aU, b8, ah, b9, ai int32
	var aj, db, dc, ca, dd, de, cb, aV, cc, cd, ce, aW, cf, aX, df, cg int32
	var ch, ci, aY, cj, dg, R, dh, d, e, di, ak, dj, ck, dk, aZ, cl int32
	var dl, dm, dn, do, cm, dp, dq, al, am, L, a0, a1, a2, a3, dr, a4 int32
	var a5, an, a6, a7, a8, a9, ba, ds, bb, bc, bd, ao, be, bf, bg, bh int32
	var bi, S, ap, r, cn, co, bj, cp, bk, dt, bl, cq, cr, cs, ct, cu int32
	var cv, n, cw, o, du, cx, dv, cy, dw, cz, dx, cA, dy, cB, dz, cC int32
	var dA, cD, dB, aq, cE, bm int32
	_ = cT
	N = 0
	cF = m.G0
	w = cF - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(N)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if c != 0 {
		goto w
	}
x:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if dh&128 == 0 {
		goto b
	}
	if 65536 <= uint32(l2) {
		goto y
	}
	if 40870 <= uint32(l2) {
		goto z
	}
	if uint32(l2) < 1106 {
		goto b
	}
	if uint32(l2) < 7743 {
		goto A
	}
	if l2 == 7743 {
		goto b
	}
	if 8208 <= uint32(l2) {
		goto k
	}
	d = -7744
	e = 43723488
a:
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = di + (d + l2) - 1687218
	dj = base.I32_div_u_s(ak, int32(12600))
	ck = 127
	dk = dj - ck
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(dk)
	aZ = 10
	cl = base.I32_div_u_s(ak, aZ)
	dl = base.I32_rem_u_s(cl, int32(126))
	dm = dl - ck
	*(*uint8)(unsafe.Add(a, uint32(w)+14)) = uint8(dm)
	dn = base.I32_div_u_s(ak, int32(1260))
	do = base.I32_rem_u_s(dn, aZ)
	cm = 48
	dp = do | cm
	*(*uint8)(unsafe.Add(a, uint32(w)+13)) = uint8(dp)
	dq = ak - cl*aZ | cm
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(dq)
	al = w + 12
	am = 4
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if a0 == 0 {
		goto l
	}
	if uint32(L) < uint32(l6) {
		goto B
	}
	bf = al
	bg = L
	bh = am
	bi = a0
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = bi
	S = bf
	ap = bg
	r = bh
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap
	if 0 < r {
		goto C
	}
D:
	bm = N
n:
	m.G0 = w + 16
	m.StepsLeft = b
	return bm
w:
	cG = m.G0
	g = cG - 48
	m.G0 = g
	f = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l0)+35)))
	if c == f {
		H = f
		goto d
	}
	bn = l2 >> 10
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cH <= bn {
		H = f
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = c + cK
	bp = 3
	as = 1
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bo+bn<<(uint(as)%32)))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(l2)>>(uint(bp)%32))&126+cL<<(uint(as)%32)))))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+cJ+cM<<(uint(bp)%32)+l2&15<<(uint(as)%32)))))
	E = *(*int32)(unsafe.Add(a, uint32(c+cI+cN<<2)))
	if E == 0 {
		H = f
		goto d
	}
	if uint32(E) <= 2031615 {
		goto E
	}
	if E&536870912 != 0 {
		H = f
		goto d
	}
	bG = 0
	if base.B2i32(ar != bG)|base.B2i32(1073741823 < uint32(E))|base.B2i32(uint32(l2-57344) < 6400)|base.B2i32(uint32(l2-983040) < 131072) == bG {
		H = f
		goto d
	}
	az = E
	bI = 2
F:
	if az == -2147483647 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = az
	H = bI
d:
	h = H
i:
	if 2 <= h {
		goto H
	}
	if h < 0 {
		goto I
	}
	cj = 0
	if h != 1 {
		R = cj
		goto f
	}
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(dg)
	R = cj
f:
	m.G0 = g + 48
	if R != 0 {
		bm = N
		goto n
	}
	goto x
c:
	if D != 0 {
		az = G
		bI = D
		goto F
	}
	h = 0
	goto i
J:
	if l9 != 0 {
		G = A
		D = B
		goto c
	}
	bH = y + z
	if 19 < bH {
		G = A
		D = B
		goto c
	}
	h = -2 - bH
	goto i
E:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = l2 - 57344
	br = l2 - 983040
	at = E
	bs = 0
	y = f
	z = f
	bt = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = c + cO + at<<2
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	U = 0
	if base.B2i32(T == U)|T&536870912|base.B2i32(base.B2i32(ar != U)|base.B2i32(1073741823 < uint32(T))|base.B2i32(uint32(bq) < 6400)|base.B2i32(uint32(br) < 131072) == U) == U {
		goto L
	}
	A = bs
	B = bt
M:
	bv = c + cP + at<<1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if y < f {
		goto N
	}
	if (l4-x)>>1 <= z {
		goto J
	}
	bx = 1
	by = x + z<<(uint(bx)%32)
	au = y
	av = z + bx
O:
	bz = 2
	O = bv + bz
	C = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	bA = 0
	if uint32(V) < uint32(bz) {
		p = bA
		F = V
		goto e
	}
	s = bA
	bB = V
	t = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bB) <= 4 {
		goto Q
	}
	ax = base.I32_div_s(s+t, int32(2))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(O+ax<<1))))
	cT = base.B2i32(uint32(C) < uint32(ay))
	if uint32(C) < uint32(ay) {
		goto R
	}
	W = t
S:
	if uint32(C) < uint32(ay) {
		goto T
	}
	X = ax
U:
	bE = W - X
	if 1 < bE {
		s = X
		bB = bE
		t = W
		goto P
	}
	p = X
	F = W
e:
	if base.B2i32(p < 0)|base.B2i32(F <= p) != 0 {
		G = A
		D = B
		goto c
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(O+p<<1))))
	if C != cU {
		G = A
		D = B
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(bu+4+p<<2)))
	if uint32(P) < 16777216 {
		at = P
		bs = A
		y = au
		z = av
		bt = B
		goto K
	}
	bF = 0
	if base.B2i32(base.B2i32(ar != bF)|base.B2i32(1073741823 < uint32(P))|base.B2i32(uint32(bq) < 6400)|base.B2i32(uint32(br) < 131072) == bF)|P&536870912 != 0 {
		G = A
		D = B
		goto c
	}
	G = P
	D = au + av + 2
	goto c
L:
	A = T
	B = y + z + 2
	goto M
N:
	bw = 1
	by = f + y<<(uint(bw)%32)
	au = y + bw
	av = z
	goto O
Q:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(O+s<<1))))
	if uint32(C) <= uint32(cQ) {
		p = s
		F = t
		goto e
	}
	bC = 1
	bD = s + bC
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(O+bD<<(uint(bC)%32)))))
	if uint32(C) <= uint32(cR) {
		goto V
	}
	aw = s + 2
	if t <= aw {
		goto o
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(O+aw<<1))))
	if uint32(cS) < uint32(C) {
		goto o
	}
	p = aw
	F = t
	goto e
V:
	p = bD
	F = t
	goto e
o:
	p = s + 3
	F = t
	goto e
R:
	W = ax
	goto S
T:
	X = s
	goto U
G:
	h = 1
	goto i
H:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I&520093696 == 16777216 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + h<<1 - 4
	q = int32(uint32(I)>>24) & 31
	if uint32(q) <= 3 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	J = c + cZ + I&16777215
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aB == 0 {
		u = J
		i = q
		goto q
	}
	aC = 1
	if base.B2i32(q != aC)|base.B2i32(aB <= aC) != 0 {
		goto Z
	}
	bM = aC
	bN = 15
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bM
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bN)
	bO = 0
	bP = g + 16 | 1
	if base.B2i32(q == bO)|base.B2i32(J == bP) == bO {
		goto ab
	}
ac:
	u = g + 16
	i = q + 1
q:
	v = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l7)))
	if Z == 0 {
		goto r
	}
	if i <= 0 {
		goto ad
	}
	if uint32(v) < uint32(l6) {
		goto ae
	}
	ac = u
	ad = v
	ae = i
	af = Z
j:
	*(*int32)(unsafe.Add(a, uint32(l7))) = af
	K = ac
	Q = ad
	j = ae
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q
	if 0 < j {
		goto af
	}
ag:
	R = 1
	goto f
W:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+200)))
	if cW == 219 {
		R = 0
		goto f
	}
	goto X
Y:
	bJ = 1
	Y = g + 16 | bJ
	switch q - bJ {
	case 0:
		bL = Y
	case 1:
		aA = Y
		goto s
	case 2:
		goto ah
	default:
		J = Y
		goto p
	}
ai:
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(I)
	J = Y
	goto p
s:
	cY = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cY)
	bL = aA + 1
	goto ai
ah:
	bK = 16
	cX = int32(uint32(I) >> (uint(bK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cX)
	aA = g + bK | 2
	goto s
Z:
	if base.B2i32(aB != 1)|base.B2i32(uint32(q) < 2) != 0 {
		u = J
		i = q
		goto q
	}
	bM = 2
	bN = 14
	goto aa
ab:
	base.MemoryCopy(m, bP, J, q)
	goto ac
ae:
	aJ = u
	aK = i
	aL = v
	aM = Z
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(aM))) = l8
	aN = 1
	aO = aK - aN
	aP = aM + 4
	ab = aL + aN
	aQ = aJ + aN
	if uint32(aK) < 2 {
		ac = aQ
		ad = ab
		ae = aO
		af = aP
		goto j
	}
	if uint32(ab) < uint32(l6) {
		aJ = aQ
		aK = aO
		aL = ab
		aM = aP
		goto aj
	}
	ac = aQ
	ad = ab
	ae = aO
	af = aP
	goto j
r:
	if i <= 0 {
		goto ak
	}
	if uint32(l6) <= uint32(v) {
		goto al
	}
	aD = u
	aE = i
	aF = v
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(c0)
	aG = 1
	aH = aE - aG
	aa = aF + aG
	aI = aD + aG
	if uint32(aE) < 2 {
		K = aI
		Q = aa
		j = aH
		goto g
	}
	if uint32(aa) < uint32(l6) {
		aD = aI
		aE = aH
		aF = aa
		goto am
	}
	K = aI
	Q = aa
	j = aH
	goto g
ad:
	ac = u
	ad = v
	ae = i
	af = Z
	goto j
ak:
	K = u
	Q = v
	j = i
	goto g
al:
	K = u
	Q = v
	j = i
	goto g
af:
	if l0 == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(j)
	bQ = l0 + 76
	bR = j & 7
	if bR == 0 {
		goto an
	}
	aR = K
	bS = bR
	aS = bQ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c2)
	aT = 1
	bT = aS + aT
	bU = aR + aT
	bV = bS - aT
	if bV != 0 {
		aR = bU
		bS = bV
		aS = bT
		goto ao
	}
	bW = bU
	bX = bT
	bY = j & -8
ap:
	if uint32(j) < 8 {
		goto t
	}
	k = bW
	bZ = bY + 8
	l = bX
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c3)
	b0 = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b0))))
	*(*uint8)(unsafe.Add(a, uint32(l+b0))) = uint8(c4)
	b1 = 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b1))))
	*(*uint8)(unsafe.Add(a, uint32(l+b1))) = uint8(c5)
	b2 = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b2))))
	*(*uint8)(unsafe.Add(a, uint32(l+b2))) = uint8(c6)
	b3 = 4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b3))))
	*(*uint8)(unsafe.Add(a, uint32(l+b3))) = uint8(c7)
	b4 = 5
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b4))))
	*(*uint8)(unsafe.Add(a, uint32(l+b4))) = uint8(c8)
	b5 = 6
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b5))))
	*(*uint8)(unsafe.Add(a, uint32(l+b5))) = uint8(c9)
	b6 = 7
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k+b6))))
	*(*uint8)(unsafe.Add(a, uint32(l+b6))) = uint8(da)
	ag = 8
	b7 = bZ - ag
	if ag < b7 {
		k = k + ag
		bZ = b7
		l = l + ag
		goto aq
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto ag
an:
	bW = K
	bX = bQ
	bY = j
	goto ap
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l2
	aU = -2 - h
	if 4294967293 < uint32(h) {
		aY = x
		goto u
	}
	b8 = aU & 3
	if uint32(h) <= 4294967290 {
		goto ar
	}
	cd = x
	ce = N
as:
	aW = ce<<1 + l0 + 184
	cf = b8
	aX = cd
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(df)
	cg = 2
	ch = aX + cg
	ci = cf - 1
	if ci != 0 {
		aW = aW + cg
		cf = ci
		aX = ch
		goto at
	}
	aY = ch
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
	R = 1
	goto f
ar:
	ah = 0
	b9 = N
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = l0 + ah
	aj = ah + x
	db = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(ai+184))) = uint16(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(aj+2))))
	*(*uint16)(unsafe.Add(a, uint32(ai+186))) = uint16(dc)
	ca = 4
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ca))))
	*(*uint16)(unsafe.Add(a, uint32(ai+188))) = uint16(dd)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aj+6))))
	*(*uint16)(unsafe.Add(a, uint32(ai+190))) = uint16(de)
	cb = ah + 8
	aV = b9 + ca
	if aU&-4 != aV {
		ah = cb
		b9 = aV
		goto au
	}
	cc = cb + x
	if b8 == 0 {
		aY = cc
		goto u
	}
	cd = cc
	ce = aV
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 10
	bm = l2
	goto n
y:
	if 1114111 < uint32(l2) {
		goto b
	}
	d = -65536
	e = 43723440
	goto a
k:
	if 4294963000 < uint32(l2-63788) {
		goto av
	}
	if uint32(l2) < 9795 {
		goto b
	}
	if uint32(l2) < 11905 {
		goto aw
	}
	if 4294966265 < uint32(l2-65072) {
		goto ax
	}
	if 4294966410 < uint32(l2-16470) {
		goto ay
	}
	if uint32(l2) < 13851 {
		goto b
	}
	if uint32(l2) < 14616 {
		goto az
	}
	if 4294966592 < uint32(l2-19575) {
		goto aA
	}
	if uint32(l2) < 16736 {
		goto b
	}
	if uint32(l2) < 17207 {
		goto aB
	}
	if 4294966854 < uint32(l2-18759) {
		goto aC
	}
	if uint32(l2) < 17623 {
		goto b
	}
	if uint32(l2) < 17996 {
		goto aD
	}
	if uint32(l2) <= 65509 {
		goto b
	}
	d = -65510
	e = 43723648
	goto a
z:
	if 55295 < uint32(l2) {
		goto k
	}
	d = -40870
	e = 43723456
	goto a
A:
	d = -1106
	e = 43723472
	goto a
av:
	d = -59493
	e = 43723504
	goto a
aw:
	d = -9795
	e = 43723520
	goto a
ax:
	d = -64042
	e = 43723536
	goto a
ay:
	d = -15585
	e = 43723552
	goto a
az:
	d = -13851
	e = 43723568
	goto a
aA:
	d = -18872
	e = 43723584
	goto a
aB:
	d = -16736
	e = 43723600
	goto a
aC:
	d = -18318
	e = 43723616
	goto a
aD:
	d = -17623
	e = 43723632
	goto a
B:
	a7 = al
	a8 = am
	a9 = L
	ba = a0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(ba))) = l8
	bb = 1
	bc = a8 - bb
	bd = ba + 4
	ao = a9 + bb
	be = a7 + bb
	if uint32(a8) < 2 {
		bf = be
		bg = ao
		bh = bc
		bi = bd
		goto m
	}
	if uint32(ao) < uint32(l6) {
		a7 = be
		a8 = bc
		a9 = ao
		ba = bd
		goto aE
	}
	bf = be
	bg = ao
	bh = bc
	bi = bd
	goto m
l:
	if uint32(l6) <= uint32(L) {
		goto aF
	}
	a1 = al
	a2 = am
	a3 = L
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(dr)
	a4 = 1
	a5 = a2 - a4
	an = a3 + a4
	a6 = a1 + a4
	if uint32(a2) < 2 {
		S = a6
		ap = an
		r = a5
		goto h
	}
	if uint32(an) < uint32(l6) {
		a1 = a6
		a2 = a5
		a3 = an
		goto aG
	}
	S = a6
	ap = an
	r = a5
	goto h
aF:
	S = al
	ap = L
	r = am
	goto h
C:
	if l0 == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(r)
	cn = l0 + 76
	co = r & 7
	if co == 0 {
		goto aH
	}
	bj = S
	cp = co
	bk = cn
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dt)
	bl = 1
	cq = bk + bl
	cr = bj + bl
	cs = cp - bl
	if cs != 0 {
		bj = cr
		cp = cs
		bk = cq
		goto aI
	}
	ct = cr
	cu = cq
	cv = r & -8
aJ:
	if uint32(r) < 8 {
		goto v
	}
	n = ct
	cw = cv + 8
	o = cu
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(du)
	cx = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n+cx))))
	*(*uint8)(unsafe.Add(a, uint32(o+cx))) = uint8(dv)
	cy = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(n+cy))))
	*(*uint8)(unsafe.Add(a, uint32(o+cy))) = uint8(dw)
	cz = 3
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(n+cz))))
	*(*uint8)(unsafe.Add(a, uint32(o+cz))) = uint8(dx)
	cA = 4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n+cA))))
	*(*uint8)(unsafe.Add(a, uint32(o+cA))) = uint8(dy)
	cB = 5
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n+cB))))
	*(*uint8)(unsafe.Add(a, uint32(o+cB))) = uint8(dz)
	cC = 6
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n+cC))))
	*(*uint8)(unsafe.Add(a, uint32(o+cC))) = uint8(dA)
	cD = 7
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(n+cD))))
	*(*uint8)(unsafe.Add(a, uint32(o+cD))) = uint8(dB)
	aq = 8
	cE = cw - aq
	if aq < cE {
		n = n + aq
		cw = cE
		o = o + aq
		goto aK
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto D
aH:
	ct = S
	cu = cn
	cv = r
	goto aJ
}
func Fn17549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var ag, N, O, o, bq, s, P, y, ah, br, i, ai, p, aj, z, ak int32
	var A, c, Q, f, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, B int32
	var C, R, aM, S, aN, aO, d, e, aP, aQ, aR, aS, T, aT, aU, aV int32
	var j, t, u, k, l, v, D, E, aW, q, U, aX, aY, F, V, G int32
	var W, X, w, Y, Z, H, bs, aZ, a0, aa, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, I, n, J, r, x, bd, ab, K, be, ac int32
	var ad, ae, bf, bg, bh, bi, bj, bk, bl, g, h, bm, bn, af, bo, bp int32
	var L, bt, bu int32
	_ = bs
	ag = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if O != 0 {
		goto e
	}
	o = ag
f:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = (P - y) >> 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = br - i
	if ah < ai {
		goto g
	}
	p = ai
h:
	aj = 0
	if base.B2i32(O == 0)|base.B2i32(p <= aj) == aj {
		goto i
	}
	if bq == 43723892 {
		goto j
	}
	z = 127
k:
	if p < 16 {
		goto l
	}
	ak = int32(uint32(p) >> 4)
	A = ak
	c = y
	Q = ag
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = i + Q
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	am = 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+am))))
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(an)
	ao = 4
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao))))
	*(*uint8)(unsafe.Add(a, uint32(f+am))) = uint8(ap)
	aq = 6
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(ar)
	as = 8
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as))))
	*(*uint8)(unsafe.Add(a, uint32(f+ao))) = uint8(at)
	au = 10
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au))))
	*(*uint8)(unsafe.Add(a, uint32(f+5))) = uint8(av)
	aw = 12
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+aw))))
	*(*uint8)(unsafe.Add(a, uint32(f+aq))) = uint8(ax)
	ay = 14
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	*(*uint8)(unsafe.Add(a, uint32(f+7))) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	*(*uint8)(unsafe.Add(a, uint32(f+as))) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+18))))
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+22))))
	*(*uint8)(unsafe.Add(a, uint32(f+11))) = uint8(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+24))))
	*(*uint8)(unsafe.Add(a, uint32(f+aw))) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+26))))
	*(*uint8)(unsafe.Add(a, uint32(f+13))) = uint8(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	*(*uint8)(unsafe.Add(a, uint32(f+ay))) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+30))))
	*(*uint8)(unsafe.Add(a, uint32(f+15))) = uint8(aH)
	if uint32(z) < uint32(aG|(aF|(aE|(aD|(aC|(aB|(aA|(az|(ax|(av|(at|(ar|(ap|(al|an)))))))))))))|aH) {
		aL = A
		B = f
		C = c
		goto n
	}
	aI = Q + 16
	aJ = c + 32
	aK = 1
	if aK < A {
		A = A - aK
		c = aJ
		Q = aI
		goto m
	}
	aL = 0
	B = i + aI
	C = aJ
n:
	R = ak - aL
	aM = R << 4
	S = p - aM
	if s == 0 {
		goto o
	}
	aN = aM + i
	if R <= 0 {
		j = o
		t = B
		u = C
		k = s
		l = aN
		v = S
		goto a
	}
	aO = R + 1
	d = o
	e = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e+60))) = d + 15
	*(*int32)(unsafe.Add(a, uint32(e+56))) = d + 14
	*(*int32)(unsafe.Add(a, uint32(e+52))) = d + 13
	aP = 12
	*(*int32)(unsafe.Add(a, uint32(e+48))) = d + aP
	*(*int32)(unsafe.Add(a, uint32(e+44))) = d + 11
	*(*int32)(unsafe.Add(a, uint32(e+40))) = d + 10
	*(*int32)(unsafe.Add(a, uint32(e+36))) = d + 9
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(e+32))) = d + aQ
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d + 7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d + 5
	aR = 16
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(e+aR))) = d + aS
	*(*int32)(unsafe.Add(a, uint32(e+aP))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(e+aQ))) = d + 2
	T = 1
	*(*int32)(unsafe.Add(a, uint32(e+aS))) = d + T
	aT = e - -64
	aU = d + aR
	aV = aO - T
	if uint32(T) < uint32(aV) {
		aO = aV
		d = aU
		e = aT
		goto p
	}
	j = aU
	t = B
	u = C
	k = aT
	l = aN
	v = S
a:
	if v <= 0 {
		I = j
		n = t
		J = u
		r = k
		x = l
		goto c
	}
	D = t
	E = u
	aW = v + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(q) <= uint32(z) {
		goto r
	}
	F = D
s:
	V = E + 2
	if uint32(q) <= uint32(z) {
		I = j
		n = F
		J = V
		r = k
		x = l
		goto c
	}
	if q&64512 != 55296 {
		aa = q
		a1 = j
		a2 = F
		a3 = V
		a4 = k
		a5 = l
		goto t
	}
	G = q
	W = j
	X = F
	w = V
	Y = k
	Z = l
u:
	if uint32(P) <= uint32(w) {
		a7 = G
		a8 = W
		a9 = X
		ba = w
		bb = Y
		bc = Z
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bs = base.B2i32(H&64512 == 56320)
	if H&64512 == 56320 {
		goto w
	}
	aZ = G
x:
	if H&64512 == 56320 {
		goto y
	}
	a0 = 0
z:
	aa = aZ
	a1 = W
	a2 = X
	a3 = w + a0
	a4 = Y
	a5 = Z
t:
	if aa&-2048 == 55296 {
		goto A
	}
	a6 = 10
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	a7 = aa
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
v:
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = a7
	I = a8
	n = a9
	J = ba
	r = bb
	x = bc
c:
	bd = 0
	if r == bd {
		L = bd
		goto b
	}
	ab = n - x
	if ab == 0 {
		goto C
	}
	K = ab & 7
	if K != 0 {
		goto D
	}
	bi = K
	bj = I
	bk = r
	bl = ab
E:
	if 4294967288 < uint32(x-n) {
		L = bi
		goto b
	}
	g = bk
	h = bj
	bm = bl
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g+28))) = h + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = h + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = h + 5
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = h + bn
	*(*int32)(unsafe.Add(a, uint32(g+12))) = h + 3
	af = 8
	*(*int32)(unsafe.Add(a, uint32(g+af))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(g+bn))) = h + 1
	bo = g + 32
	bp = bm - af
	if bp != 0 {
		g = bo
		h = h + af
		bm = bp
		goto F
	}
	L = bo
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(0 < bt)|base.B2i32(uint32(P) <= uint32(J)) != 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(bu) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	m.StepsLeft = b
	return
e:
	o = -1
	goto f
g:
	p = ah
	goto h
i:
	G = O
	W = o
	X = i
	w = y
	Y = s
	Z = i
	goto u
j:
	z = 255
	goto k
l:
	j = o
	t = i
	u = y
	k = s
	l = i
	v = p
	goto a
o:
	j = o
	t = B
	u = C
	k = 0
	l = i
	v = S
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(q)
	U = 1
	aX = D + U
	aY = aW - U
	if U < aY {
		D = aX
		E = E + 2
		aW = aY
		goto q
	}
	F = aX
	goto s
w:
	aZ = H + G<<10 - 56613888
	goto x
y:
	a0 = 2
	goto z
A:
	a6 = 12
	goto B
C:
	L = r
	goto b
D:
	be = K
	ac = I
	ad = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	ae = ad + 4
	bf = 1
	bg = ac + bf
	bh = be - bf
	if bh != 0 {
		be = bh
		ac = bg
		ad = ae
		goto G
	}
	bi = ae
	bj = bg
	bk = ae
	bl = n - x - K
	goto E
}
func Fn18380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aO, N, aP, aQ, aR, aS, O, c, P, y, Q, R, aT, S, n int32
	var T, o, U, V, aU, W, X, aV, h, aW, aX, z, aY, aZ, a0, a1 int32
	var a2, a3, e, a4, a5, a6, a7, g, i, Y, s, Z, aa, a8, ab, t int32
	var p, a9, ac, ba, ad, ae, af, ag, bb, bc, bd, A, be, q, r, bf int32
	var bg, bh, bi, ah, bj, ai, bk, aj, bl, ak, bm, B, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, j, bn, ay, az, aA, k, C int32
	var aB, aC, aD, D, E, aE, F, aF, aG, G, H, f int32
	var aH, u, aI, aJ, I, aK, aL, aM, bo, J, bp, bq, br, bs, bt, bu int64
	var bv, bw, v, K, l, bx, w, aN, x, L int64
	d = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < aO {
		f = d
		goto b
	}
	N = 192
	if l3&N != N {
		goto n
	}
	switch l3&15 - 10 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		O = -1
		goto q
	}
n:
	O = l3
q:
	c = O
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = 192
	y = c & 15
	if base.B2i32(c&P == P)&base.B2i32(uint32(y-3) < 4294967294) == 0 {
		goto r
	}
	switch y - 4 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		f = d
	case 5:
		goto v
	case 10:
		goto w
	}
b:
	m.StepsLeft = b
	return f
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	c = aS
	goto e
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+int32(uint32(l3)>>11)&2097148)))
	c = aQ
	goto e
f:
	aN = int64(uint64(w) >> 32)
	if aN == 0 {
		f = d
		goto b
	}
	j = base.I32_wrap_i64(aN)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if uint32(bn) < uint32(j) {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	az = base.B2i32(uint32(j) < uint32(ay))
	aA = base.I32_wrap_i64(w)
	if az&base.B2i32(aA&-16384 != 83886080)|base.B2i32(uint32(aA&16128) < 1280) != 0 {
		f = d
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(x == 0) == 0 {
		goto x
	}
y:
	f = base.B2i32((w|x)&192 == 0)
	goto b
c:
	if l != 0 {
		w = l
		goto f
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return base.B2i32(bx == 0)
r:
	Q = c & 255
	if uint32(Q) <= 191 {
		goto z
	}
	aH = base.I64_extend_i32_u(c & -256)
	if y != 1 {
		u = aH
		goto g
	}
	u = aH<<32 | 83887360
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	l = u
	goto c
z:
	u = base.I64_extend_i32_u(Q<<8) | (base.I64_extend_i32_u(c<<16&-16777216) | base.I64_extend_i32_u(c&-65536)<<32)
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	w = K
	goto f
s:
	ax = -16777216
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(c<<16&ax | 1280)
	K = base.I64_extend_i32_u(int32(uint32(c)>>8)&65280) | base.I64_extend_i32_u(c&ax)<<32 | 83886080
	goto h
w:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint32(bm+int32(uint32(c)>>10)&4194296)))
	B = base.I32_wrap_i64(v)
	al = 255
	am = (l2-B>>8)*(B&127) + base.I32_wrap_i64(int64(uint64(v)>>40))&al - 2
	an = base.I32_div_s(am, int32(254))
	ao = an + base.I32_wrap_i64(int64(uint64(v)>>48))&al
	if B&128 != 0 {
		goto A
	}
	as = ao - 2
	at = 254
	au = base.I32_div_s(as, at)
	av = au
	aw = (as-au*at)<<16 + 131072
B:
	K = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(v)>>32))&-16777216+av<<24|(aw|((am-an*254)<<8+512)))<<32 | 83887360
	goto h
v:
	X = 0
	aV = m.G0
	h = aV - 112
	m.G0 = h
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aW <= X {
		goto C
	}
	ak = d
D:
	m.G0 = h + 112
	m.StepsLeft = b
	return ak
u:
	V = int32(uint32(c)>>8) & 31
	if 2 < uint32(V) {
		f = d
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = aU + int32(uint32(c)>>10)&4194296
	J = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	if V != 2 {
		l = J
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	l = J
	goto c
t:
	R = int32(uint32(c)>>8) & 31
	if 2 < uint32(R) {
		f = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = aT + int32(uint32(c)>>11)&2097148
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = n & 255
	if uint32(T) <= 191 {
		goto E
	}
	aI = base.I64_extend_i32_u(n & -256)
	if n&15 == 1 {
		goto F
	}
	aJ = aI
G:
	I = aJ
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	if R != 2 {
		l = I
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = o & 255
	if uint32(U) <= 191 {
		goto I
	}
	aK = base.I64_extend_i32_u(o & -256)
	if o&15 == 1 {
		goto J
	}
	aL = aK
K:
	aM = aL
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = bo
	goto c
E:
	I = base.I64_extend_i32_u(T<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	goto H
F:
	aJ = aI<<32 | 83887360
	goto G
I:
	aM = base.I64_extend_i32_u(U<<8) | (base.I64_extend_i32_u(o<<16&-16777216) | base.I64_extend_i32_u(o&-65536)<<32)
	goto L
J:
	aL = aK<<32 | 83887360
	goto K
C:
	bq = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aX + int32(uint32(c)>>12)&1048574
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	m.StepsLeft = b - 1
	a0 = Fn18380(m, l0, l1, -1, aY<<16|aZ, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn18381(m, l0, 511, 4311744768, 0, l4)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z + 4
	m.StepsLeft = b - 1
	e = Fn16435(m, h+12, h+8, l4)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a5
	m.StepsLeft = b - 1
	a6 = Fn16437(m, e, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto i
	}
	g = -1
	i = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	s = int32(*(*int16)(unsafe.Add(a, uint32(e)+28)))
	Z = s >> 5
	if s < 0 {
		goto O
	}
	aa = Z
P:
	if aa == 0 {
		q = g
		r = i
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if s&2 != 0 {
		goto Q
	}
	ab = a8
R:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if 384 <= uint32(t) {
		goto S
	}
	p = t
T:
	if g == p {
		goto U
	}
	if i != 0 {
		goto V
	}
	ad = s
	ae = Z
	af = Y
W:
	if ad < 0 {
		goto X
	}
	ag = ae
Y:
	if ag == 1 {
		goto Z
	}
aa:
	A = p
ab:
	m.StepsLeft = b - 1
	Fn18381(m, l0, A, 4311744768, 0, l4)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	q = A
	r = 0
d:
	m.StepsLeft = b - 1
	bf = Fn16437(m, e, l4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		g = q
		i = r
		goto j
	}
	if r == 0 {
		goto i
	}
	ah = q
ac:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn18381(m, l0, ah, bv, bw, l4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
i:
	ai = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bk <= ai {
		goto ad
	}
	aj = ai
ae:
	m.StepsLeft = b - 1
	Fn16436(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		ak = aj
		goto D
	}
a:
	m.StepsLeft = b
	return 0
M:
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn18381(m, l0, 511, br, bs, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto N
af:
	m.StepsLeft = b - 1
	bh = Fn16437(m, e, l4)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		g = p
		i = 1
		goto j
	}
	ah = p
	goto ac
O:
	aa = Y
	goto P
Q:
	ab = e + 30
	goto R
S:
	if uint32((t-8256)&65535) < 65472 {
		q = g
		r = i
		goto d
	}
	p = t - 7808
	goto T
U:
	if i != 0 {
		A = g
		goto ab
	}
	q = g
	r = 0
	goto d
V:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn18381(m, l0, g, bt, bu, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(e)+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = ac
	ae = ac >> 5
	af = ba
	goto W
X:
	ag = af
	goto Y
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+92))
	m.StepsLeft = b - 1
	bc = Fn18380(m, l0, l1, -1, bb, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto af
	}
	goto aa
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq | 6442450944
	aj = 1
	goto ae
A:
	ap = ao - 4
	aq = 251
	ar = base.I32_div_s(ap, aq)
	av = ar
	aw = (ap-ar*aq)<<16 + 262144
	goto B
x:
	L = int64(uint64(x) >> 32)
	k = base.I32_wrap_i64(L)
	if L == 0 {
		goto ag
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if uint32(C) <= uint32(j) {
		goto ah
	}
	if uint32(C) <= uint32(k) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	aC = base.B2i32(uint32(aB) < uint32(j))
	aD = base.B2i32(uint32(aB) < uint32(k))
	if aD|aC != 0 {
		aG = aC & aD
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	if uint32(D) < uint32(j) {
		goto ai
	}
	aF = D
aj:
	G = base.B2i32(uint32(k) <= uint32(aF))
m:
	if G == 0 {
		f = d
		goto b
	}
ak:
	H = base.I32_wrap_i64(x)
	if base.B2i32(uint32(H) < 65536)|base.B2i32(H&-16384 != 83886080)&base.B2i32(L != 0)&base.B2i32(uint32(k) < uint32(ay))|base.B2i32(uint32(H&16128) < 1280) != 0 {
		f = d
		goto b
	}
	goto y
ag:
	if az == 0 {
		goto ak
	}
	f = d
	goto b
ah:
	G = base.B2i32(uint32(C) <= uint32(k))
	goto m
l:
	G = aG
	goto m
k:
	aG = 0
	goto l
ai:
	E = l0 + 7240
	aE = D
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(aE) {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(F) < uint32(j) {
		E = E + 4
		aE = F
		goto al
	}
	aF = F
	goto aj
}
func Fn18567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bZ, g, e, Q, a3, R, S, T, B, a4, U, V, W, X, a5 int32
	var b0, a6, Y, a7, Z, aa, ab, C, a8, ac, ad, v, b1, a9, b2, ae int32
	var ba, af, ag, ah, D, bb, ai, aj, E, bc, w, b3, bd, b4, be, ak int32
	var al, q, bf, bg, bh, F, G, bi, b5, b6, b7, f, c, h, b8, b9 int32
	var x, ca, cb, y, cc, bj, bk, bl, bm, cd, ce, H, cf, d, am, bn int32
	var an, ao, ap, I, bo, aq, ar, as, cg, at, i, ch, J, j, bp, bq int32
	var au, ci, cj, r, ck, br, cl, bs, cm, bt, bu, av, bv, bw, aw, bx int32
	var ax, ay, az, K, by, aA, aB, aC, cn, aD, k, co, l, bz, aE, bA int32
	var L, cp, cq, s, cr, bB, cs, bC, ct, bD, bE, aF, bF, bG, aG, bH int32
	var aH, aI, aJ, N, bI, aK, aL, cu, cv, bJ, aM, bK, aN, aO, aP, O int32
	var bL, aQ, aR, aS, cw, aT, n, cx, t, o, bM, bN, cy, cz, u, cA int32
	var bO, cB, bP, cC, bQ, bR, aU, bS, bT, aV, bU, aW, aX, aY, P, bV int32
	var aZ, a0, cD, cE, a1, bW, z, cF, cG, bX, cH, a2, cI, cJ, cK, bY int32
	var cL, cM, cN, p int32
	A = 0
	bZ = m.G0
	g = bZ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	m.StepsLeft = b - 1
	e = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	if 156 < uint32(e) {
		p = A
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if base.B2i32(Q == 0)|base.B2i32(Q != a3) != 0 {
		U = Q
		V = a3
		goto k
	}
	R = l1 + 1
	S = 8656541
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if B == 0 {
		U = B
		V = T
		goto k
	}
	a4 = 1
	if B == T {
		R = R + a4
		S = S + a4
		goto D
	}
	U = B
	V = T
k:
	if U-V == 0 {
		goto c
	}
	W = 43760944
	X = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a5 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	b0 = Fn23702(m, l0, a5)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		a6 = X
		goto l
	}
	W = W + 4
	X = X + 1
	goto E
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
d:
	p = 0
	goto b
m:
	c = 512
	h = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	H = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	d = H
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if base.B2i32(am == 0)|base.B2i32(am != bn) != 0 {
		aq = am
		ar = bn
		goto o
	}
	an = l1 + 1
	ao = 8434279
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if I == 0 {
		aq = I
		ar = ap
		goto o
	}
	bo = 1
	if I == ap {
		an = an + bo
		ao = ao + bo
		goto I
	}
	aq = I
	ar = ap
o:
	if aq-ar == 0 {
		goto J
	}
	bw = c
K:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(aw == 0)|base.B2i32(aw != bx) != 0 {
		aA = aw
		aB = bx
		goto p
	}
	ax = l1 + 1
	ay = 8709348
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if K == 0 {
		aA = K
		aB = az
		goto p
	}
	by = 1
	if K == az {
		ax = ax + by
		ay = ay + by
		goto L
	}
	aA = K
	aB = az
p:
	if aA-aB == 0 {
		goto M
	}
	bG = bw
N:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(aG == 0)|base.B2i32(aG != bH) != 0 {
		aK = aG
		aL = bH
		goto q
	}
	aH = l1 + 1
	aI = 8591416
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if N == 0 {
		aK = N
		aL = aJ
		goto q
	}
	bI = 1
	if N == aJ {
		aH = aH + bI
		aI = aI + bI
		goto O
	}
	aK = N
	aL = aJ
q:
	if aK-aL == 0 {
		goto P
	}
	bJ = bG
Q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if base.B2i32(aM == 0)|base.B2i32(aM != bK) != 0 {
		aQ = aM
		aR = bK
		goto r
	}
	aN = l1 + 1
	aO = 8446874
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if O == 0 {
		aQ = O
		aR = aP
		goto r
	}
	bL = 1
	if O == aP {
		aN = aN + bL
		aO = aO + bL
		goto R
	}
	aQ = O
	aR = aP
r:
	if aQ-aR == 0 {
		goto S
	}
	bT = bJ
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if base.B2i32(aV == 0)|base.B2i32(aV != bU) != 0 {
		aZ = aV
		a0 = bU
		goto s
	}
	aW = l1 + 1
	aX = 8656541
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if P == 0 {
		aZ = P
		a0 = aY
		goto s
	}
	bV = 1
	if P == aY {
		aW = aW + bV
		aX = aX + bV
		goto U
	}
	aZ = P
	a0 = aY
s:
	if aZ-a0 == 0 {
		goto V
	}
	a1 = bT
W:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < bW {
		goto X
	}
	z = a1
Y:
	if c < z {
		c = z
		h = d
		goto G
	}
	if z != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cF&64 != 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = cG - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
t:
	a2 = 0
	if f == a2 {
		p = a2
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	p = a2
	goto b
c:
	m.StepsLeft = b - 1
	b6 = Fn5039(m, l0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f = b6
	goto m
aa:
	if 0 <= base.I32_extend16_s(a6) {
		goto ab
	}
	if l3 == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(ae == 0)|base.B2i32(ae != ba) != 0 {
		ai = ae
		aj = ba
		goto u
	}
	af = l1 + 1
	ag = 8709348
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if D == 0 {
		ai = D
		aj = ah
		goto u
	}
	bb = 1
	if D == ah {
		af = af + bb
		ag = ag + bb
		goto ac
	}
	ai = D
	aj = ah
u:
	if ai-aj|base.B2i32(uint32(e) < 2) != 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(base.B2i32(E == 73)|base.B2i32(E == 88)|base.B2i32(E == 120) == 0)&base.B2i32(E != 105) != 0 {
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if base.B2i32(bc != 95)&base.B2i32(bc != 45) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5030(m, e&248+24)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bd = w + 16
	if e != 0 {
		goto ad
	}
ae:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+e))) = uint8(b4)
	p = w
	goto b
l:
	goto aa
F:
	a6 = 65535
	goto l
ab:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(Y == 0)|base.B2i32(Y != a7) != 0 {
		ac = Y
		ad = a7
		goto v
	}
	Z = l1 + 1
	aa = 8709348
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if C == 0 {
		ac = C
		ad = ab
		goto v
	}
	a8 = 1
	if C == ab {
		Z = Z + a8
		aa = aa + a8
		goto af
	}
	ac = C
	ad = ab
v:
	if ac-ad != 0 {
		p = A
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn5030(m, e&248+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	a9 = v + 16
	if e != 0 {
		goto ag
	}
ah:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+e))) = uint8(b2)
	p = v
	goto b
a:
	m.StepsLeft = b
	return 0
ag:
	base.MemoryCopy(m, a9, l0, e)
	goto ah
e:
	be = 0
	ak = -1
	if l0 == be {
		F = ak
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		F = ak
		goto f
	}
	q = be
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == al {
		F = ak
		goto f
	}
	bf = l0 + q
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if base.B2i32(bg != 95)&base.B2i32(bg != 45) != 0 {
		goto g
	}
	if q == 1 {
		goto aj
	}
	if uint32(al) <= uint32(q+2) {
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf+2))))
	if base.B2i32(bh != 95)&base.B2i32(bh != 45) != 0 {
		goto g
	}
	F = q + 1
f:
	G = F
ak:
	if G == 0 {
		goto d
	}
	if G <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn5040(m, l0, G-1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if bi != 0 {
		f = bi
		goto m
	}
	goto c
ad:
	base.MemoryCopy(m, bd, l0, e)
	goto ae
g:
	q = q + 1
	goto ai
aj:
	G = 0
	goto ak
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if f != 0 {
		goto al
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	p = d
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cJ&64 != 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = cK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
x:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto d
y:
	d = y
	goto n
H:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b8&64 != 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b9 != 1 {
		goto z
	}
	m.StepsLeft = b - 1
	x = Fn5035(m, h, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cb & -513
	d = x
	goto n
z:
	m.StepsLeft = b - 1
	y = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(c) < uint32(bj) {
		goto an
	}
	bk = bj
ao:
	bl = bk + 1
	if bl != 0 {
		goto ap
	}
aq:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cd&64 != 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ce - 1
	goto y
an:
	bk = c
	goto ao
ap:
	bm = 16
	base.MemoryCopy(m, y+bm, h+bm, bl)
	goto aq
J:
	as = 0
	cg = m.G0
	at = cg - 32
	m.G0 = at
	i = g + 12
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if ch <= as {
		goto ar
	}
	bv = as
as:
	m.G0 = at + 32
	bw = bv
	goto K
ar:
	J = 0
	j = at + 8
	bp = d + 16
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(j))) = 11520320
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(J)
	if J < c {
		goto at
	}
	bq = J
au:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
	au = 0
	m.StepsLeft = b - 1
	Fn15984(m, f, J, j, au, au, au, i)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < cj {
		av = as
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if ck != 0 {
		goto av
	}
	br = 0
	if base.B2i32(i == br)|base.B2i32(r < br) != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < cl {
		goto h
	}
	if r < c {
		goto aw
	}
	if c == r {
		goto ax
	}
	bt = 15
ay:
	bu = bt
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
h:
	av = r
A:
	bv = av
	goto as
at:
	bq = c
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	av = r
	goto A
aw:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+r))) = uint8(bs)
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm == -124 {
		bu = bs
		goto az
	}
	goto h
ax:
	bt = -124
	goto ay
M:
	aC = 0
	cn = m.G0
	aD = cn - 32
	m.G0 = aD
	k = g + 12
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if co <= aC {
		goto aA
	}
	bF = aC
aB:
	m.G0 = aD + 32
	bG = bF
	goto N
aA:
	l = aD + 8
	bz = d + 16
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(l))) = 11520320
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(aE)
	if aE < c {
		goto aC
	}
	bA = aE
aD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bA
	L = 0
	m.StepsLeft = b - 1
	Fn15984(m, f, l, L, L, L, L, k)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < cq {
		aF = aC
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if cr != 0 {
		goto aE
	}
	bB = 0
	if base.B2i32(k == bB)|base.B2i32(s < bB) != 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < cs {
		goto i
	}
	if s < c {
		goto aF
	}
	if c == s {
		goto aG
	}
	bD = 15
aH:
	bE = bD
aI:
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
i:
	aF = s
B:
	bF = aF
	goto aB
aC:
	bA = c
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(k))) = 15
	aF = s
	goto B
aF:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(bz+s))) = uint8(bC)
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if ct == -124 {
		bE = bC
		goto aI
	}
	goto i
aG:
	bD = -124
	goto aH
P:
	m.StepsLeft = b - 1
	cu = Fn15992(m, f, d+16, c, g+12)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bJ = cu
	goto Q
S:
	aS = 0
	cw = m.G0
	aT = cw - 32
	m.G0 = aT
	n = g + 12
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if cx <= aS {
		goto aJ
	}
	bS = aS
aK:
	m.G0 = aT + 32
	bT = bS
	goto T
aJ:
	t = 0
	o = aT + 8
	bM = d + 16
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(o))) = 11520320
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(t)
	if t < c {
		goto aL
	}
	bN = t
aM:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bN
	m.StepsLeft = b - 1
	Fn15984(m, f, t, t, t, o, 0, n)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < cz {
		aU = aS
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if cA != 0 {
		goto aN
	}
	bO = 0
	if base.B2i32(n == bO)|base.B2i32(u < bO) != 0 {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < cB {
		goto j
	}
	if u < c {
		goto aO
	}
	if c == u {
		goto aP
	}
	bQ = 15
aQ:
	bR = bQ
aR:
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
j:
	aU = u
C:
	bS = aU
	goto aK
aL:
	bN = c
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(n))) = 15
	aU = u
	goto C
aO:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+u))) = uint8(bP)
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if cC == -124 {
		bR = bP
		goto aR
	}
	goto j
aP:
	bQ = -124
	goto aQ
V:
	m.StepsLeft = b - 1
	cD = Fn15997(m, f, d+16, c, g+12)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a1 = cD
	goto W
X:
	if bW != 15 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	z = a1 + 1
	goto Y
al:
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn18761(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, e, am, an, n, ao, ap, aq, d, i, ar, as, at, au, D, E int32
	var F, av, o, G, p, H, I, J, aw, q, r, c, j, ax, ay, az int32
	var k, K, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, f, aO, L, aP, N, aQ, aR, aS, t, aT, O, u, P, Q, v int32
	var w, x, R, aU, S, aV, aW, aX, aY, y, z, T, U, V, W, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, X int32
	var Y, Z, bf, A, aa, B, ab, ac, ad, bg, C, bh, ae, g, bi, bj int32
	var bk, bl, af, bm, bn, l, ag, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, h, by, bz, bA, bB, ah, bC, bD, ai, bE, bF, bG, bH, aj, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, ak, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4 int64
	_, _, _, _, _, _, _ = aR, a8, ba, bc, bu, bE, bN
	al = m.G0
	e = al - 80
	m.G0 = e
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if am == 0 {
		goto i
	}
j:
	m.G0 = e + 80
	m.StepsLeft = b
	return
i:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+221)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 43764236
	m.StepsLeft = b - 1
	n = Fn15713(m, 9999, 10000, 0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = n
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= 0 {
		goto k
	}
l:
	aq = m.G0
	d = aq - 80
	m.G0 = d
	i = e + 68
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+208))
	m.StepsLeft = b - 1
	Fn15841(m, as, 9059171, i, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < au {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = d + 76
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(D)+28))
	o = F * 12
	G = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = G + 1
	if av <= p {
		q = 0
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	I = 12
	J = o + I
	aw = *(*int32)(unsafe.Add(a, uint32(H+o+I)))
	if aw < 0 {
		o = J
		G = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	q = J + H
n:
	if q == 0 {
		goto d
	}
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c != 43764892 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = d + 76
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+28))
	A = Z * 12
	aa = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aa + 1
	if bf <= B {
		C = 0
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(X)))
	ac = 12
	ad = A + ac
	bg = *(*int32)(unsafe.Add(a, uint32(ab+A+ac)))
	if bg < 0 {
		A = ad
		aa = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = B
	C = ad + ab
s:
	if C != 0 {
		r = C
		goto o
	}
d:
	m.G0 = d + 80
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bh {
		goto e
	}
	ae = 0
	m.StepsLeft = b - 1
	g = Fn18931(m, 1, ae, ae, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj <= 0 {
		goto t
	}
	if g == 0 {
		goto e
	}
c:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 43764236
	bW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	Fn15718(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 10551
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 11938
	goto l
p:
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	ax = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	if uint32(ax) < 5 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if ay^1635018093|(az^58) != 0 {
		goto f
	}
	k = c + 4
	K = 5
	m.StepsLeft = b - 1
	aA = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn15599(m, d+12, j+K, aA-K)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+216))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE == 43764890 {
		goto u
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 43764890 {
		goto w
	}
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG == 43764890 {
		goto y
	}
z:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aH == 43764890 {
		goto A
	}
B:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aI == 43764890 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aJ == 43764890 {
		goto E
	}
F:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aK == 43764890 {
		goto G
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL <= 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	aR = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		goto d
	}
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	bc = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto g
f:
	m.StepsLeft = b - 1
	t = Fn15599(m, d+12, j, -1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if u < 0 {
		goto L
	}
	P = u >> 5
M:
	if 0 < P {
		goto N
	}
O:
	W = c + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+212))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 == 43764890 {
		goto P
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 == 43764890 {
		goto R
	}
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 == 43764890 {
		goto T
	}
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 == 43764890 {
		goto V
	}
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 == 43764890 {
		goto X
	}
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a6 == 43764890 {
		goto Z
	}
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a7 == 43764890 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	a8 = Fn18746(m, a0, W, t, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn15607(m, t)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto H
I:
	m.StepsLeft = b - 1
	aM = Fn18722(m, s)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(k)))
	bZ = *(*int64)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int64)(unsafe.Add(a, uint32(c+20)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c+28))))
	if bY|bZ|(b0|b1) == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, 32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if f == 0 {
		goto K
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(L)
	b2 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b4
	aP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aP
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(L)
	N = f
ae:
	m.StepsLeft = b - 1
	Fn15725(m, aD, aM, N, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto J
ad:
	N = 43764220
	goto ae
L:
	P = O
	goto M
N:
	Q = 0
	v = Q
	w = Q
	x = u
	R = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if x&2 != 0 {
		goto ag
	}
	S = aU
ah:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(S+w))))
	if aV == 58 {
		goto ai
	}
	y = x
	z = R
aj:
	T = v + 1
	U = base.I32_extend16_s(y)
	if U < 0 {
		goto ak
	}
	V = U >> 5
al:
	if T < V {
		v = T
		w = w + 2
		x = y
		R = z
		goto af
	}
	goto O
ag:
	S = d + 18
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn15641(m, t, v, 47)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	y = aY
	z = aX
	goto aj
ak:
	V = z
	goto al
P:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto ac
t:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	m.StepsLeft = b - 1
	af = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bn {
		goto c
	}
	l = af
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ag = Fn15601(m, e+4, l)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	m.StepsLeft = b - 1
	bq = Fn15639(m, ag)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn15723(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bu = Fn18744(m, l0, l, l1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	m.StepsLeft = b - 1
	h = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz <= 0 {
		goto an
	}
	if h == 0 {
		goto h
	}
b:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	bN = Fn15607(m, ag)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	m.StepsLeft = b - 1
	ak = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bS <= 0 {
		l = ak
		goto am
	}
	goto c
an:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	m.StepsLeft = b - 1
	ah = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bD {
		goto b
	}
	ai = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bE = Fn18745(m, l0, ai, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	m.StepsLeft = b - 1
	aj = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bJ <= 0 {
		ai = aj
		goto ao
	}
	goto b
	goto b
}
func Fn20255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, be, i, bf, ai, aj, ak, x, n, y, o, al, bg, z, am, an int32
	var ao, ap, aq, ar, O, P, as, at, au, p, A, q, av, k, bh, Q int32
	var aw, ax, ay, az, R, aA, aB, aC, d, j, bi, S, aD, r, B, aE int32
	var T, aF, aG, C, aH, D, bj, U, aI, E, bk, V, aJ, F, W, aK int32
	var G, bl, X, aL, aM, s, aN, aO, bm, l, f, t, g, Y, aP, aQ int32
	var aR, Z, aS, aa, H, ab, I, aT, aU, J, aV, aW, bn, aX, aY, aZ int32
	var a0, a1, ac, u, K, ad, bo, bp, bq, ae, a2, br, af, a3, ag, a4 int32
	var a5, a6, ah, bs, v, L, w, N, a7, a8, h, a9, ba, bb, bc, bd int32
	var e int32
	c = 0
	be = m.G0
	i = be - 4000
	m.G0 = i
	if l4 == c {
		e = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < bf {
		e = c
		goto a
	}
	ai = 0
	if l2|base.B2i32(l3 == ai) != 0 {
		goto h
	}
	aj = 1
i:
	if aj != 0 {
		goto j
	}
	if 1001 <= l1 {
		goto k
	}
	switch l1 + 1 {
	case 0:
		goto l
	case 1:
		h = l1
		goto b
	default:
	}
	p = c
	A = i
	q = c
	av = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0+p<<1))))
	if uint32(k) <= 127 {
		goto n
	}
	if k&63488 == 55296 {
		goto o
	}
	ax = p
	ay = k
p:
	*(*int32)(unsafe.Add(b, uint32(A))) = ay
	az = ax
	R = q
q:
	aA = 1
	aB = av + aA
	aC = az + aA
	if aC < l1 {
		p = aC
		A = A + 4
		q = R
		av = aB
		goto m
	}
	d = R
	j = aB
r:
	if 0 < d {
		goto s
	}
	S = d
t:
	if j <= d {
		h = S
		goto b
	}
	aD = S
	r = 128
	B = d
	aE = 72
	T = c
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = 2147483647
	aG = 0
	if j != 1 {
		goto v
	}
	aK = aG
	G = aF
w:
	bl = *(*int32)(unsafe.Add(b, uint32(i+aK<<2)))
	X = bl & 2147483647
	if uint32(X) < uint32(G) {
		goto x
	}
	aL = G
y:
	if X < r {
		goto z
	}
	aM = aL
A:
	s = aM
B:
	aN = s - r
	aO = B + 1
	bm = base.I32_div_s(B+T^2147483647, aO)
	if bm < aN {
		goto C
	}
	l = aD
	f = aN*aO + T
	t = B
	g = aE
	Y = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(i+Y<<2)))
	aQ = aP & 2147483647
	if uint32(aQ) < uint32(s) {
		goto E
	}
	if aQ != s {
		v = l
		L = f
		w = t
		N = g
		goto e
	}
	if g <= 10 {
		goto F
	}
	aR = 36 - g
G:
	if 35 < g {
		goto H
	}
	Z = aR
I:
	if f < Z {
		goto J
	}
	aS = f
	aa = l
	H = 46
	ab = l2 + l<<1
	I = Z
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = aS - I
	aU = 36 - I
	J = base.I32_div_s(aT, aU)
	if aa < l3 {
		goto L
	}
M:
	aX = 1
	aY = aa + aX
	aZ = 26
	a0 = H + (0 - g) + aZ
	if H < g {
		goto N
	}
	a1 = aZ
O:
	if a0 <= 0 {
		goto P
	}
	ac = a1
Q:
	if ac <= J {
		aS = J
		aa = aY
		H = H + 36
		ab = ab + 2
		I = ac
		goto K
	}
	u = J
	K = aY
R:
	if K < l3 {
		goto S
	}
T:
	bp = base.I32_div_s(f, int32(700))
	bq = base.I32_div_s(f, int32(2))
	if d == t {
		goto U
	}
	ae = bq
V:
	a2 = t + 1
	br = base.I32_div_s(ae, a2)
	af = br + ae
	if af < 456 {
		goto W
	}
	a3 = 0
	ag = af
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = a3 + 36
	a5 = base.I32_div_u_s(ag, int32(35))
	if 15959 < uint32(ag) {
		a3 = a4
		ag = a5
		goto X
	}
	a6 = a4
	ah = a5
Y:
	bs = base.I32_div_s(ah*36, ah+38)
	v = K + 1
	L = 0
	w = a2
	N = bs + a6
e:
	a7 = Y + 1
	if a7 != j {
		l = v
		f = L
		t = w
		g = N
		Y = a7
		goto D
	}
	a8 = 1
	if w < j {
		aD = v
		r = s + a8
		B = w
		aE = N
		T = L + a8
		goto u
	}
	h = v
b:
	a9 = 0
	if base.B2i32(l4 == a9)|base.B2i32(h < a9) != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < ba {
		goto c
	}
	if h < l3 {
		goto Z
	}
	if l3 == h {
		goto aa
	}
	bc = 15
ab:
	bd = bc
ac:
	*(*int32)(unsafe.Add(b, uint32(l4))) = bd
c:
	e = h
a:
	m.G0 = i + 4000
	m.StepsLeft = a
	return e
h:
	aj = base.B2i32(l0 == ai) | base.B2i32(l1 < -1)
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	e = c
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 31
	e = c
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	e = 0
	goto a
l:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if ak == 0 {
		goto ad
	}
	x = ak
	n = c
	y = i
	o = c
	al = c
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 1000 <= n {
		goto af
	}
	if uint32(x&65535) <= 127 {
		goto ag
	}
	z = x & 65535
	if z&63488 == 55296 {
		goto ah
	}
	ap = n
	aq = z
ai:
	*(*int32)(unsafe.Add(b, uint32(y))) = aq
	ar = ap
	O = o
aj:
	P = 1
	as = al + P
	at = ar + P
	au = int32(*(*uint16)(unsafe.Add(b, uint32(l0+at<<(uint(P)%32)))))
	if au != 0 {
		x = au
		n = at
		y = y + 4
		o = O
		al = as
		goto ae
	}
	d = O
	j = as
	goto r
ad:
	h = 0
	goto b
af:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 31
	e = 0
	goto a
ag:
	*(*int32)(unsafe.Add(b, uint32(y))) = 0
	if o < l3 {
		goto ak
	}
al:
	ar = n
	O = o + 1
	goto aj
ak:
	bg = base.I32_extend8_s(x)
	*(*uint16)(unsafe.Add(b, uint32(l2+o<<1))) = uint16(bg)
	goto al
ah:
	if z&56320 != 55296 {
		goto f
	}
	am = 1
	an = n + am
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(l0+an<<(uint(am)%32)))))
	if ao&64512 != 56320 {
		goto f
	}
	ap = an
	aq = z<<10 + ao - 56613888
	goto ai
n:
	*(*int32)(unsafe.Add(b, uint32(A))) = 0
	if q < l3 {
		goto am
	}
an:
	az = p
	R = q + 1
	goto q
am:
	bh = base.I32_extend8_s(k)
	*(*uint16)(unsafe.Add(b, uint32(l2+q<<1))) = uint16(bh)
	goto an
o:
	if k&56320 != 55296 {
		goto d
	}
	Q = p + 1
	if l1 <= Q {
		goto d
	}
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(l0+Q<<1))))
	if aw&64512 != 56320 {
		goto d
	}
	ax = Q
	ay = k<<10 + aw - 56613888
	goto p
s:
	if d < l3 {
		goto ao
	}
ap:
	S = d + 1
	goto t
ao:
	bi = 45
	*(*uint16)(unsafe.Add(b, uint32(l2+d<<1))) = uint16(bi)
	goto ap
v:
	C = i
	aH = aG
	D = aF
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(C)))
	U = bj & 2147483647
	if uint32(U) < uint32(D) {
		goto ar
	}
	aI = D
as:
	if U < r {
		goto at
	}
	E = aI
au:
	bk = *(*int32)(unsafe.Add(b, uint32(C+4)))
	V = bk & 2147483647
	if uint32(V) < uint32(E) {
		goto av
	}
	aJ = E
aw:
	if V < r {
		goto ax
	}
	F = aJ
ay:
	W = aH + 2
	if j&-2 != W {
		C = C + 8
		aH = W
		D = F
		goto aq
	}
	if j&1 == 0 {
		s = F
		goto B
	}
	aK = W
	G = F
	goto w
ar:
	aI = U
	goto as
at:
	E = D
	goto au
av:
	aJ = V
	goto aw
ax:
	F = E
	goto ay
x:
	aL = X
	goto y
z:
	aM = G
	goto A
C:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 5
	e = 0
	goto a
E:
	v = l
	L = f + 1
	w = t
	N = g
	goto e
F:
	aR = 26
	goto G
H:
	Z = 1
	goto I
J:
	u = f
	K = l
	goto R
L:
	aV = aT - J*aU + I
	if aV < 26 {
		goto az
	}
	aW = 22
aA:
	bn = base.I32_extend8_s(aW + aV)
	*(*uint16)(unsafe.Add(b, uint32(ab))) = uint16(bn)
	goto M
az:
	aW = 97
	goto aA
N:
	a1 = a0
	goto O
P:
	ac = aX
	goto Q
S:
	if u <= 25 {
		goto aB
	}
	ad = u + 22
g:
	bo = base.I32_extend8_s(ad)
	*(*uint16)(unsafe.Add(b, uint32(l2+K<<1))) = uint16(bo)
	goto T
aB:
	if aP < 0 {
		ad = u + 65
		goto g
	}
	ad = u + 97
	goto g
U:
	ae = bp
	goto V
W:
	a6 = 0
	ah = af
	goto Y
Z:
	bb = 0
	*(*uint16)(unsafe.Add(b, uint32(l2+h<<1))) = uint16(bb)
	if ba == -124 {
		bd = bb
		goto ac
	}
	goto c
aa:
	bc = -124
	goto ab
}
func Fn20487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, k, G, H, I, J, K, L, N, O, P, Q, s, t, R int32
	var S, u, T, U, c, v, w, V, W, X, x, Y, l, n, e, f int32
	var y, Z, aa, ab, ac, ad, ae, af, ag, z, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, o, p, g, h, A, av, aw, ax int32
	var ay, az, aA, aB, aC, B, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, C, i, j, D, aQ, aR, aS, aT, aU, aV, aW, aX, E int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, d int32
	_, _, _, _, _, _, _ = J, ab, an, ax, aJ, aS, a4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if q != 0 {
		goto h
	}
	if l0 == 43 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 127 < uint32(l0) {
		goto j
	}
	m.StepsLeft = b - 1
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto c
	}
b:
	d = 0
d:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return -1
j:
	F = -1
	m.StepsLeft = b - 1
	ba = m.T0[w].(func(*base.Module, int32, int32) int32)(m, F, v)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		d = F
		goto d
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = C & 268369920
	j = C&65535 | c
	D = j & -1024
	if D != 56320 {
		goto l
	}
	if i != 0 {
		goto m
	}
	E = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, E, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aP | c<<6
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = o&65535 | int32(uint32(c)>>4)
	g = o & 268369920
	h = c << 12 & 61440
	A = o & 64512
	if A != 56320 {
		goto p
	}
	if g != 0 {
		goto q
	}
	B = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, B, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		d = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = au | c<<2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = at | c<<8
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l&65535 | int32(uint32(c)>>2)
	e = l & 268369920
	f = c << 14 & 49152
	y = l & 64512
	if y != 56320 {
		goto u
	}
	if e != 0 {
		goto v
	}
	z = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, z, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		d = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	goto b
w:
	x = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Y | c<<(uint(x)%32)
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = X | c<<10
	goto b
h:
	r = 255
	k = l0 & r
	if uint32((l0-65)&r) <= 25 {
		goto y
	}
	if uint32((l0-97)&255) <= 25 {
		goto z
	}
	if uint32((l0-48)&255) <= 9 {
		goto A
	}
	switch l0&255 - 43 {
	case 0:
		c = 62
		goto e
	default:
	case 4:
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if G != 0 {
		goto C
	}
D:
	if l0 == 45 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto F
	}
	u = -1
	m.StepsLeft = b - 1
	T = m.T0[t].(func(*base.Module, int32, int32) int32)(m, u, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		d = u
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto b
e:
	switch q - 3 {
	case 0:
		goto w
	case 1:
		goto t
	case 2:
		goto s
	case 3:
		goto r
	case 4:
		goto o
	case 5:
		goto n
	case 6:
		goto k
	default:
		goto x
	}
y:
	c = k - 65
	goto e
z:
	c = k - 71
	goto e
A:
	c = k + 4
	goto e
B:
	c = 63
	goto e
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, -1, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return 0
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if L != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 43, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 <= P {
		goto f
	}
	goto c
F:
	m.StepsLeft = b - 1
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto c
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto b
G:
	if e != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, n, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	goto b
u:
	if y != 55296 {
		goto G
	}
	if e != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n<<16&67043328 | f + 4194304
	goto b
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, -1, Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto K
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, n&1023|int32(uint32(e)>>6), ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	goto b
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, -1, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto I
L:
	if g != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, p, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto c
	}
	goto b
p:
	if A != 55296 {
		goto L
	}
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p<<16&67043328 | h + 4194304
	goto b
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, -1, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, p&1023|int32(uint32(g)>>6), az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		goto c
	}
	goto b
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, -1, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto N
Q:
	if i != 0 {
		goto R
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		goto c
	}
	goto b
l:
	if D != 55296 {
		goto Q
	}
	if i != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&67043328 + 4194304
	goto b
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, -1, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto T
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, j&1023|int32(uint32(i)>>6), aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		goto c
	}
	goto b
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, -1, a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, f, L, ad, bn, N, bo, bp, ae, af, bq, O, P, br, bs int32
	var ag, ah, bt, Q, bu, R, ai, aj, ak, bv, bw, s, al, z, i, A int32
	var x, bx, by, am, S, B, an, T, U, ao, ap, aq, ar, bz, as, bA int32
	var bB, bC, bD, bE, V, at, au, W, X, Y, Z, bF, e, C, D, bG int32
	var E, av, bH, aw, ax, o, bI, bJ, bK, ay, F, t, j, k, az, aa int32
	var c, aA, ab, u, y, aB, aC, aD, aE, aF, aG, G, bL, bM, bN, bO int32
	var bP, bQ, aH, ac, bR, bS, bT, bU, bV, aI, aJ, bW, bX, aK, aL, v int32
	var aM, aN, aO, aP, bY, aQ, aR, aS, bZ, aT, aU, p, g, aV, H, b0 int32
	var b1, l, aW, d, aX, aY, aZ, a0, a1, a2, b2, a3, b3, a4, a5, b4 int32
	var b5, a6, a7, w, a8, a9, ba, bb, b6, bc, bd, be, b7, bf, bg, q int32
	var h, bh, b8, I, J, bi, b9, ca, cb, bj, cc, K, bk, n, cd, ce int32
	var cf, cg, ch, bl int32
	var ci int64
	r = 0
	bm = m.G0
	f = bm - 848
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-4) <= 4294967292 {
		goto C
	}
	N = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto D
	}
	ae = 1
	m.StepsLeft = b - 1
	af = Fn708(m, N, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if af == 0 {
		at = N
		au = ae
		goto l
	}
	O = af
E:
	if L == 1 {
		goto F
	}
	P = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 6 {
		goto G
	}
	ag = 2
	m.StepsLeft = b - 1
	ah = Fn708(m, P, ag)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if ah == 0 {
		at = P
		au = ag
		goto l
	}
	Q = ah
H:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if L != 3 {
		s = r
		goto h
	}
	R = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	s = bw
h:
	al = Q + 16
	z = al
	i = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(al+bu) {
		goto K
	}
	am = i & int32(uint32(i)>>8) & 255
	if am != 0 {
		goto L
	}
	as = 48
	if i&as == as {
		goto M
	}
	if i&8192 != 0 {
		goto N
	}
	if i&4096 == 0 {
		e = i
		C = s
		goto g
	}
	if i&128 != 0 {
		goto O
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496191, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
d:
	m.G0 = f + 848
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn20612(m, C, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = O + 16
	E = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	ci = *(*int64)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	av = Fn5030(m, E+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_rotl(ci, int64(32))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = av
	aw = av + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = E + aw
	ax = E
	o = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		goto Q
	}
	K = f + 40
	bk = 0
	n = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd - n - 16
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(bk)
	if D != 44498688 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cf == 4 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cg | 512
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ch&64 != 0 {
		goto R
	}
	bl = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	goto d
i:
	m.StepsLeft = b - 1
	Fn691(m, W, Y, 0, Z, X)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	goto d
C:
	ad = 1
	m.StepsLeft = b - 1
	Fn690(m, ad, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn == 0 {
		W = ad
		X = r
		Y = r
		Z = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
l:
	W = 9
	X = at
	Y = au
	Z = 4
	goto i
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bp
	goto E
F:
	e = 65552
	C = r
	goto g
G:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bs
	goto H
I:
	if ai == 1 {
		s = r
		goto h
	}
	aj = 3
	m.StepsLeft = b - 1
	ak = Fn708(m, R, aj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if ak != 0 {
		s = ak
		goto h
	}
	W = 9
	X = R
	Y = aj
	Z = 5
	goto i
j:
	z = z + 1
	i = V | i
	goto J
T:
	V = 1792
	goto j
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 65 {
		V = 7
		goto j
	}
	if A == 97 {
		goto T
	}
	x = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 17 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn698(m, 2, 8993813, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto d
W:
	V = int32(1) << (uint(x) % 32)
	goto j
V:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))))
	if A == bx {
		goto W
	}
	x = x + 1
	goto U
L:
	S = am
	B = 45996672
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&1 == 0 {
		goto Y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch U - 78 {
	case 0, 4:
		goto Z
	default:
		ap = U
	}
aa:
	switch T - 110 {
	case 0, 4:
		goto ab
	default:
		ar = T
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_extend8_s(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_extend8_s(ap)
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496261, f+16)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto d
Y:
	an = 1
	S = int32(uint32(S) >> (uint(an) % 32))
	B = B + an
	goto X
Z:
	if i&1 != 0 {
		goto ad
	}
	ao = U
ae:
	ap = ao
	goto aa
ad:
	ao = 65
	goto ae
ab:
	if i&256 != 0 {
		goto af
	}
	aq = T
ag:
	ar = aq
	goto ac
af:
	aq = 97
	goto ag
M:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496298, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	goto d
N:
	if i&128 != 0 {
		goto ah
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496226, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto d
ah:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496368, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	goto d
O:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8496333, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	goto d
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f+72, f+68, f+592+o<<2, 64-o, f+76)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	ay = bJ + o
	if ay != 0 {
		goto ai
	}
	bj = o
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ax = cc
	o = bj
	goto P
ai:
	F = ay - 1
	t = 0
	j = f + 80
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(t) {
		goto ak
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(k)
	az = f + 592
	aa = 2
	c = *(*int32)(unsafe.Add(a, uint32(az+t<<(uint(aa)%32))))
	aA = 1
	ab = t + aA
	u = *(*int32)(unsafe.Add(a, uint32(az+ab<<(uint(aa)%32))))
	y = f + 35
	aB = f + 36
	aC = 92
	if base.B2i32(base.B2i32(e&aA == k)|(base.B2i32(c == aC)|base.B2i32(c == 39)|(base.B2i32(c == 34)|base.B2i32(uint32(aC) < uint32(c-33)))) == k)|(base.B2i32(base.B2i32(e&aa == k)|base.B2i32(25 < uint32(c&-33-65)) == k)|base.B2i32(base.B2i32(e&4 == k)|base.B2i32(9 < uint32(c-48)) == k)) == k {
		goto al
	}
	g = c + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	aV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aV != 0 {
		goto am
	}
	H = j + 4
an:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if b0 != 1 {
		goto ao
	}
	if ab != F {
		goto ap
	}
	I = H
	J = 0
k:
	bi = f + 80
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32, int32, int32))(m, bi, (I-bi)>>2, f+40, base.B2i32(b9 == 0))
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bj = J
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if b1 == 0 {
		goto aq
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+592+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = b8
	I = j
	J = 1
	goto k
ar:
	g = c - 65248
	goto a
al:
	aD = 0
	if base.B2i32(e&8 == aD)|base.B2i32(c != 32) == aD {
		goto as
	}
	if e&48 == 0 {
		goto o
	}
	aE = c - 65377
	aF = base.B2i32(62 < uint32(aE))
	aG = 65552
	if aF|base.B2i32(e&aG != aG) == 0 {
		goto at
	}
	aH = 65568
	if aF|base.B2i32(e&aH != aH) == 0 {
		goto au
	}
	aI = base.B2i32(62 < uint32(aE))
	aJ = 0
	if aI|base.B2i32(e&16 == aJ) == aJ {
		goto av
	}
	if aI|base.B2i32(e&32 == 0) != 0 {
		goto o
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	g = bX | 12288
	goto a
as:
	g = 12288
	goto a
o:
	if e&64 == 0 {
		goto p
	}
	if c != 34 {
		goto aw
	}
	g = 8221
	goto a
at:
	G = c - 65376
	if 62 < uint32(u-65377) {
		goto q
	}
	if u == 65438 {
		goto ax
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bO = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[92]))))
		g = bP + 12290
		goto a
	}
q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[92]))))
	g = bQ | 12288
	goto a
ax:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) == 0 {
		goto ay
	}
	if G != 19 {
		goto q
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bN)
	g = 12532
	goto a
ay:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[92]))))
	g = bM + 12289
	goto a
au:
	ac = c - 65376
	if 62 < uint32(u-65377) {
		goto r
	}
	if u == 65438 {
		goto az
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bT = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bT)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))))
		g = bU + 12290
		goto a
	}
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))))
	g = bV | 12288
	goto a
az:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) != 0 {
		goto r
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))))
	g = bS + 12289
	goto a
av:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	g = bW | 12288
	goto a
e:
	g = p
	goto a
aA:
	p = 34
	goto e
s:
	g = 126
	goto a
t:
	g = 65507
	goto a
p:
	if e&3840 == 0 {
		goto u
	}
	aL = e & 256
	v = 0
	if base.B2i32(base.B2i32(aL == v)|(base.B2i32(c == 65340)|base.B2i32(c == 65287)|(base.B2i32(c == 65282)|base.B2i32(92 < uint32(c-65281)))) == v)|(base.B2i32(base.B2i32(e&512 == v)|base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == v)|base.B2i32(base.B2i32(e&1024 == v)|base.B2i32(9 < uint32(c-65296)) == v)) != 0 {
		goto ar
	}
	aM = 0
	if base.B2i32(e&2048 == aM)|base.B2i32(c != 12288) == aM {
		goto aB
	}
	if base.B2i32(aL == 0)|base.B2i32(c != 8722) != 0 {
		goto u
	}
	g = 45
	goto a
aw:
	if c == 8254 {
		goto t
	}
	aK = 65509
	if c == 92 {
		p = aK
		goto e
	}
	if c == 126 {
		goto t
	}
	if c == 165 {
		p = aK
		goto e
	}
	if c != 39 {
		goto p
	}
	g = 8217
	goto a
u:
	if e&12288 == 0 {
		goto aC
	}
	aN = 0
	if base.B2i32(e&4096 == aN)|base.B2i32(83 < uint32(c-12449)) == aN {
		goto aD
	}
	aQ = 0
	if base.B2i32(e&8192 == aQ)|base.B2i32(82 < uint32(c-12353)) == aQ {
		goto aE
	}
	switch c - 12289 {
	case 0:
		p = 65380
		goto e
	case 1:
		goto aF
	default:
	}
	switch c - 12300 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	switch c - 12443 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	switch c - 12539 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
aC:
	if e&32896 == 0 {
		goto v
	}
	aT = 0
	if base.B2i32(e&128 == aT)|base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) == aT {
		goto aM
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto v
	}
	g = c - 96
	goto a
aB:
	g = 32
	goto a
aD:
	aO = c << 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[95]))))
	if aP != 0 {
		goto aN
	}
aO:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[96]))))
	g = bY | 65280
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aP | 65280
	goto aO
aE:
	aR = c << 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[97]))))
	if aS != 0 {
		goto aP
	}
aQ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[98]))))
	g = bZ | 65280
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS | 65280
	goto aQ
aK:
	g = 65381
	goto a
aL:
	g = 65392
	goto a
aJ:
	g = 65439
	goto a
aI:
	g = 65438
	goto a
aH:
	g = 65379
	goto a
aG:
	g = 65378
	goto a
aF:
	g = 65377
	goto a
v:
	if e&16384 == 0 {
		goto aR
	}
	aU = 92
	switch c - 65507 {
	case 0:
		goto s
	case 1:
		goto aS
	case 2:
		p = aU
		goto e
	default:
	}
	if c == 8254 {
		goto s
	}
	if c == 65340 {
		p = aU
		goto e
	}
aS:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto e
	default:
	case 4:
		goto aA
	}
aR:
	g = c
	goto a
aM:
	g = c + 96
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	H = j + 8
	goto an
ao:
	t = ab
	j = H
	goto n
ap:
	t = t + 2
	j = H
	goto n
aq:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	aW = 2
	d = *(*int32)(unsafe.Add(a, uint32(f+592+F<<(uint(aW)%32))))
	aX = f + 36
	aY = 92
	if base.B2i32(base.B2i32(e&1 == l)|(base.B2i32(d == aY)|base.B2i32(d == 39)|(base.B2i32(d == 34)|base.B2i32(uint32(aY) < uint32(d-33)))) == l)|(base.B2i32(base.B2i32(e&aW == l)|base.B2i32(25 < uint32(d&-33-65)) == l)|base.B2i32(base.B2i32(e&4 == l)|base.B2i32(9 < uint32(d-48)) == l)) == l {
		goto aT
	}
	h = d + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bh == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	I = j + 8
	J = o
	goto k
aV:
	h = d - 65248
	goto b
aT:
	aZ = 0
	if base.B2i32(e&8 == aZ)|base.B2i32(d != 32) == aZ {
		goto aW
	}
	if e&48 == 0 {
		goto w
	}
	a0 = d - 65377
	a1 = base.B2i32(62 < uint32(a0))
	a2 = 65552
	if a1|base.B2i32(e&a2 != a2) == 0 {
		goto aX
	}
	a3 = 65568
	if a1|base.B2i32(e&a3 != a3) == 0 {
		goto aY
	}
	a4 = base.B2i32(62 < uint32(a0))
	a5 = 0
	if a4|base.B2i32(e&16 == a5) == a5 {
		goto aZ
	}
	if a4|base.B2i32(e&32 == 0) != 0 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
	h = b5 | 12288
	goto b
aW:
	h = 12288
	goto b
w:
	if e&64 == 0 {
		goto x
	}
	if d != 34 {
		goto a0
	}
	h = 8221
	goto b
aX:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[92]))))
	h = b2 | 12288
	goto b
aY:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[93]))))
	h = b3 | 12288
	goto b
aZ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	h = b4 | 12288
	goto b
f:
	h = q
	goto b
a1:
	q = 34
	goto f
y:
	h = 126
	goto b
z:
	h = 65507
	goto b
x:
	if e&3840 == 0 {
		goto A
	}
	a7 = e & 256
	w = 0
	if base.B2i32(base.B2i32(a7 == w)|(base.B2i32(d == 65340)|base.B2i32(d == 65287)|(base.B2i32(d == 65282)|base.B2i32(92 < uint32(d-65281)))) == w)|(base.B2i32(base.B2i32(e&512 == w)|base.B2i32(25 < uint32(d-65345))&base.B2i32(26 <= uint32(d-65313)) == w)|base.B2i32(base.B2i32(e&1024 == w)|base.B2i32(9 < uint32(d-65296)) == w)) != 0 {
		goto aV
	}
	a8 = 0
	if base.B2i32(e&2048 == a8)|base.B2i32(d != 12288) == a8 {
		goto a2
	}
	if base.B2i32(a7 == 0)|base.B2i32(d != 8722) != 0 {
		goto A
	}
	h = 45
	goto b
a0:
	if d == 8254 {
		goto z
	}
	a6 = 65509
	if d == 92 {
		q = a6
		goto f
	}
	if d == 126 {
		goto z
	}
	if d == 165 {
		q = a6
		goto f
	}
	if d != 39 {
		goto x
	}
	h = 8217
	goto b
A:
	if e&12288 == 0 {
		goto a3
	}
	a9 = 0
	if base.B2i32(e&4096 == a9)|base.B2i32(83 < uint32(d-12449)) == a9 {
		goto a4
	}
	bc = 0
	if base.B2i32(e&8192 == bc)|base.B2i32(82 < uint32(d-12353)) == bc {
		goto a5
	}
	switch d - 12289 {
	case 0:
		q = 65380
		goto f
	case 1:
		goto a6
	default:
	}
	switch d - 12300 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	switch d - 12443 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch d - 12539 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
a3:
	if e&32896 == 0 {
		goto B
	}
	bf = 0
	if base.B2i32(e&128 == bf)|base.B2i32(1 < uint32(d-12445))&base.B2i32(83 <= uint32(d-12353)) == bf {
		goto bd
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(d-12541))&base.B2i32(83 <= uint32(d-12449)) != 0 {
		goto B
	}
	h = d - 96
	goto b
a2:
	h = 32
	goto b
a4:
	ba = d << 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[95]))))
	if bb != 0 {
		goto be
	}
bf:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[96]))))
	h = b6 | 65280
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bb | 65280
	goto bf
a5:
	bd = d << 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[97]))))
	if be != 0 {
		goto bg
	}
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[98]))))
	h = b7 | 65280
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(aX))) = be | 65280
	goto bh
bb:
	h = 65381
	goto b
bc:
	h = 65392
	goto b
ba:
	h = 65439
	goto b
a9:
	h = 65438
	goto b
a8:
	h = 65379
	goto b
a7:
	h = 65378
	goto b
a6:
	h = 65377
	goto b
B:
	if e&16384 == 0 {
		goto bi
	}
	bg = 92
	switch d - 65507 {
	case 0:
		goto y
	case 1:
		goto bj
	case 2:
		q = bg
		goto f
	default:
	}
	if d == 8254 {
		goto y
	}
	if d == 65340 {
		q = bg
		goto f
	}
bj:
	switch d&-2 - 8216 {
	case 0:
		q = 39
		goto f
	default:
	case 4:
		goto a1
	}
bi:
	h = d
	goto b
bd:
	h = d + 96
	goto b
aU:
	I = j + 4
	J = o
	goto k
R:
	bl = 6
	goto S
}
func Fn20783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, c, Q, aY, aZ, a0, a1, R, g, h, a2, S, T, D, E, U int32
	var V, a3, a4, W, l, X, n, Y, a5, o, a6, Z, aa, F, a7, a8 int32
	var a9, ba, p, bb, bc, bd, be, G, bf, ab, bg, bh, bi, ac, bj, bk int32
	var bl, bm, ad, i, j, bn, ae, af, H, I, ag, ah, bo, bp, ai, q int32
	var aj, r, ak, bq, s, br, al, am, J, bs, bt, bu, bv, K, bw, t int32
	var k, bx, an, ao, L, N, ap, aq, by, bz, ar, u, as, v, at, au int32
	var bA, bB, bC, bD, d, e, bE, bF, bG, av, bH, bI, f, bJ, aw, ax int32
	var bK, w, ay, az, bL, aA, bM, aB, bN, x, aC, bO, aD, bP, aE, bQ int32
	var y, aF, aG, bR, aH, bS, aI, bT, z, aJ, bU, aK, bV, aL, bW, A int32
	var aM, aN, bX, aO, bY, aP, bZ, B, aQ, b0, aR, b1, aS, b2, C, aT int32
	var b3, aU, aV, b4, O, b5, b6, b7, b8, b9, ca, aW, cb, cc, cd, P int32
	var ce, cf, cg int32
	_ = bC
	aX = m.G0
	c = aX - 128
	m.G0 = c
	if l2 != 0 {
		goto h
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ac
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	m.StepsLeft = b - 1
	bk = Fn728(m, bj, 8614481, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	if i != j {
		goto i
	}
	al = ad
	am = i
j:
	J = c + 80
	m.StepsLeft = b - 1
	bs = Fn20784(m, J, am, al)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = J
	K = J
f:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	if t == k {
		goto g
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bx&1 != 0 {
		goto k
	}
	ar = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = base.B2i32(u == k)
	if u == k {
		v = as
		goto c
	}
	if u != 0 {
		ar = u
		goto l
	}
	v = as
c:
	at = v
m:
	if at != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if au != 0 {
		goto n
	}
o:
	bB = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	bC = Fn524(m, bB, 8763281, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 120
	m.StepsLeft = b - 1
	aZ = Fn728(m, aY, 8615457, c+Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	h = *(*int32)(unsafe.Add(a, _consts[99]))
	if g != h {
		goto p
	}
	Z = R
	aa = g
q:
	F = c + 80
	m.StepsLeft = b - 1
	a7 = Fn20784(m, F, aa, Z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
	p = F
r:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	be = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = be
	G = c + 96
	bf = *(*int32)(unsafe.Add(a, _consts[102]))
	ab = c + 32
	m.StepsLeft = b - 1
	bg = Fn738(m, G, bf, 2, ab, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, ab)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bg == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = G
	K = G
	goto f
a:
	m.StepsLeft = b
	return
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+124))
	p = ba
	goto r
p:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a2&1 != 0 {
		goto t
	}
	W = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(l == h)
	if l == h {
		n = X
		goto d
	}
	if l != 0 {
		W = l
		goto u
	}
	n = X
d:
	Y = n
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	if Y == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = o
	aa = a6
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if S == 0 {
		goto w
	}
	T = S + 1
	D = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = T - 1
	U = 0
	V = base.B2i32(E != U)
	if E == U {
		n = V
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+D)))
	if a4 != h {
		T = E
		D = D + 4
		goto x
	}
	n = V
	goto d
w:
	Y = 0
	goto v
y:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	K = bv
	goto f
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bn&1 != 0 {
		goto z
	}
	ai = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(q == j)
	if q == j {
		r = aj
		goto e
	}
	if q != 0 {
		ai = q
		goto A
	}
	r = aj
e:
	ak = r
B:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	if ak == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)+16))
	al = s
	am = br
	goto j
z:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if ae == 0 {
		goto C
	}
	af = ae + 1
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = af - 1
	ag = 0
	ah = base.B2i32(I != ag)
	if I == ag {
		r = ah
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+288))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+H)))
	if bp != j {
		af = I
		H = H + 4
		goto D
	}
	r = ah
	goto e
C:
	ak = 0
	goto B
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 88
	m.StepsLeft = b - 1
	Fn20785(m, e)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d-84))) = av
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(d-80))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*uint8)(unsafe.Add(a, uint32(d-68))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d-72))) = -1
	*(*int32)(unsafe.Add(a, uint32(d-76))) = bI
	f = d - 36
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	m.StepsLeft = b - 1
	ax = Fn4552(m, aw+44, 8582001, 14)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto E
	}
	w = 0
F:
	ay = d + -64
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	az = 0
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bL != l1 {
		goto G
	}
	aA = az
H:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aB = Fn4552(m, bM+44, 8582016, 12)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto I
	}
	x = 0
J:
	aC = d - 60
	*(*int32)(unsafe.Add(a, uint32(aC))) = x
	bO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bO != l1 {
		goto K
	}
	aD = 0
L:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aE = Fn4552(m, bP+44, 8599671, 15)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto M
	}
	y = az
N:
	aF = d - 56
	*(*int32)(unsafe.Add(a, uint32(aF))) = y
	aG = 0
	bR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bR != l1 {
		goto O
	}
	aH = aG
P:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aI = Fn4552(m, bS+44, 8599655, 15)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto Q
	}
	z = 0
R:
	aJ = d - 52
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	bU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bU != l1 {
		goto S
	}
	aK = 0
T:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aL = Fn4552(m, bV+44, 8599687, 13)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto U
	}
	A = aG
V:
	aM = d - 48
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
	aN = 0
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bX != l1 {
		goto W
	}
	aO = aN
X:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aP = Fn4552(m, bY+44, 8599701, 11)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto Y
	}
	B = 0
Z:
	aQ = d - 44
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b0 != l1 {
		goto aa
	}
	aR = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aS = Fn4552(m, b1+44, 8444527, 11)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto ac
	}
	C = aN
ad:
	aT = d - 40
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b3 != l1 {
		goto ae
	}
	aU = 0
af:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+256))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, O, aV, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = O
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cc)+28)) = 4
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+32)) = P
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ce)+36)) = P
	cf = *(*int32)(unsafe.Add(a, _consts[16]))
	if cf == P {
		goto b
	}
	m.StepsLeft = b - 1
	Fn20785(m, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
k:
	an = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if an == 0 {
		goto ag
	}
	ao = an + 1
	L = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ao - 1
	ap = 0
	aq = base.B2i32(N != ap)
	if N == ap {
		v = aq
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+288))
	bz = *(*int32)(unsafe.Add(a, uint32(by+L)))
	if bz != k {
		ao = N
		L = L + 4
		goto ah
	}
	v = aq
	goto c
ag:
	at = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn4698(m, au)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto o
E:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = bK
	goto F
G:
	aA = w
	goto H
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = bN
	goto J
K:
	aD = x
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	y = bQ
	goto N
O:
	aH = y
	goto P
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = bT
	goto R
S:
	aK = z
	goto T
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = bW
	goto V
W:
	aO = A
	goto X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = bZ
	goto Z
aa:
	aR = B
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = b2
	goto ad
ae:
	aU = C
	goto af
}
func Fn20814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, d, y, av, aw, ax, ay, az, z, aA, L, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, i, h, N, aK, aL, aM, aN, aO, aP, e, j int32
	var aQ, O, P, A, B, Q, R, aR, aS, S, n, T, o, U, V, f int32
	var aT, aU, W, X, C, D, Y, Z, aV, aW, aa, p, ab, q, ac, aX int32
	var aY, aZ, a0, ad, a1, a2, a3, a4, a5, a6, k, a7, a8, E, a9, ba int32
	var bb, bc, bd, ae, be, r, bf, bg, bh, F, bi, bj, s, bk, bl, bm int32
	var af, bn, ag, G, bo, H, bp, bq, br, bs, ah, bt, bu, bv, g, l int32
	var bw, ai, aj, I, J, ak, al, bx, by, am, t, an, u, ao, K, bz int32
	var bA, bB, bC, ap, bD, v, bE, aq, bF, ar, bG, as, at, w, bH, bI int32
	var x, bJ, bK, bL, bM int32
	_, _ = ay, aZ
	au = m.G0
	c = au - 192
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = d - 48
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av != -1 {
		goto l
	}
	switch l3 - 1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 7, 8:
		goto p
	case 9, 10:
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	m.StepsLeft = b - 1
	br = Fn728(m, bq, 8849953, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto c
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	ay = Fn545(m, ax, 0, 8729263, c+112)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d-120))) = at
	*(*int32)(unsafe.Add(a, uint32(d-112))) = 776
	if l3 != 4 {
		goto r
	}
	x = as
s:
	*(*int32)(unsafe.Add(a, uint32(d-104))) = x
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d-100))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)+256))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, x, w, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-96))) = bL
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = l3
	bE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = v
	at = bG
	w = ar
	goto h
c:
	v = 0
	goto d
i:
	l = *(*int32)(unsafe.Add(a, _consts[99]))
	if g == l {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bw&1 != 0 {
		goto t
	}
	am = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == l)
	if t == l {
		u = an
		goto e
	}
	if t != 0 {
		am = t
		goto u
	}
	u = an
e:
	ao = u
v:
	if ao != 0 {
		goto j
	}
	v = g
	goto d
w:
	ah = d - 40
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt | i&65535
	m.StepsLeft = b - 1
	bu = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(d-16))) = bu
	goto c
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = d - 40
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 188
	m.StepsLeft = b - 1
	bk = Fn728(m, bj, 8870285, c+96)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bm == 46102480 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d-28)))
	if G != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if H == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	goto c
p:
	ad = d - 40
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+84))) = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 180
	m.StepsLeft = b - 1
	a2 = Fn728(m, a1, 8615478, c - -64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if 5 <= uint32(a4) {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[101]))
	k = c + 128
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[104])) = a6
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	E = d - 32
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	ba = Fn12168(m, a9)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[105])) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[104])) = bd
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(d-24))) = be
	r = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bf&64 == 0 {
		goto E
	}
	F = ae
F:
	*(*int32)(unsafe.Add(a, uint32(d-28))) = r
	bi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bi + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 184
	m.StepsLeft = b - 1
	aM = Fn728(m, aL, 9010751, c+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	if e == j {
		v = e
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aQ&1 != 0 {
		goto G
	}
	S = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(n == j)
	if n == j {
		o = T
		goto f
	}
	if n != 0 {
		S = n
		goto H
	}
	o = T
f:
	U = o
I:
	if U != 0 {
		v = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if V == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	f = Fn3261(m, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if e != f {
		goto K
	}
L:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if aX != 0 {
		g = f
		goto i
	}
k:
	aY = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	aZ = Fn524(m, aY, 8702601, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 128
	m.StepsLeft = b - 1
	aI = Fn728(m, aH, 8611958, c+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+128))
	h = 1
	if uint32(h) < uint32(int32(uint32(i)>>(uint(h)%32))&h+i&h+int32(uint32(i)>>2)&h+int32(uint32(i)>>3)&h) {
		goto M
	}
	N = 0
N:
	if N == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8844748, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
m:
	z = d - 40
	*(*int64)(unsafe.Add(a, uint32(z))) = -4294967296
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 188
	m.StepsLeft = b - 1
	aB = Fn728(m, aA, 8614498, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD < 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if -2 < aF {
		goto c
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 8954283, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8958705, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
M:
	N = -1
	goto N
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if O == 0 {
		goto P
	}
	P = O + 1
	A = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = P - 1
	Q = 0
	R = base.B2i32(B != Q)
	if B == Q {
		o = R
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+A)))
	if aS != j {
		P = B
		A = A + 4
		goto Q
	}
	o = R
	goto f
P:
	U = 0
	goto I
J:
	g = e
	goto i
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aU&1 != 0 {
		goto R
	}
	aa = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == f)
	if p == f {
		q = ab
		goto g
	}
	if p != 0 {
		aa = p
		goto S
	}
	q = ab
g:
	ac = q
T:
	if ac == 0 {
		goto k
	}
	goto L
R:
	W = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if W == 0 {
		goto U
	}
	X = W + 1
	C = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = X - 1
	Y = 0
	Z = base.B2i32(D != Y)
	if D == Y {
		q = Z
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+C)))
	if aW != f {
		X = D
		C = C + 4
		goto V
	}
	q = Z
	goto g
U:
	ac = 0
	goto T
B:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8880558, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a8
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bh
	goto F
x:
	m.StepsLeft = b - 1
	af = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, af, ag, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	goto y
z:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto A
j:
	K = c + 128
	bz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.StepsLeft = b - 1
	bB = Fn20784(m, K, g, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = K
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = 4
	as = bD
	at = ap
	w = K
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if ai == 0 {
		goto W
	}
	aj = ai + 1
	I = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aj - 1
	ak = 0
	al = base.B2i32(J != ak)
	if J == ak {
		u = al
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+288))
	by = *(*int32)(unsafe.Add(a, uint32(bx+I)))
	if by != l {
		aj = J
		I = I + 4
		goto X
	}
	u = al
	goto e
W:
	ao = 0
	goto v
r:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	x = bI
	goto s
}
func Fn21355(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, p, q, e, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, k, d, l, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, n, o, i, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, X, Z, as, au, aJ, aL, a3, a5, bj, bl
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if j == 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	m.StepsLeft = c - 1
	Fn21360(m, j, p<<1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(r) <= uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(s) <= uint32(e) {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(e) < uint32(u) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if k != 0 {
		goto p
	}
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = c - 1
	Fn21360(m, ae, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ah) <= uint32(f) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ai) <= uint32(f) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(f) < uint32(ak) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if g == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ay) <= uint32(g) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(az) <= uint32(g) {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(g) < uint32(aB) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = c - 1
	Fn21361(m, b, aP, aQ)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(aS) <= uint32(h) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aT) <= uint32(h) {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(h) < uint32(aV) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if n != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(a9) <= uint32(l0) {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ba) <= uint32(l0) {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(l0) < uint32(bc) {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if w != 0 {
		goto v
	}
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	if y != 0 {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	goto b
v:
	m.StepsLeft = c - 1
	Fn21357(m, b, e)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
w:
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 46129364
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = D - A
	E = 46129400
	F = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = F - 1
	goto x
p:
	d = k
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	Fn21361(m, b, I, J)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(L) <= uint32(d) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(N) <= uint32(d) {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
f:
	if l != 0 {
		d = l
		goto y
	}
	goto q
m:
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	if T != 0 {
		goto A
	}
B:
	ab = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if R == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn21357(m, b, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto f
A:
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 46129364
	Y = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = Y - V
	Z = 46129400
	aa = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = aa - 1
	goto B
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if am != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, _consts[108]))
	if ao != 0 {
		goto D
	}
E:
	aw = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	goto d
C:
	m.StepsLeft = c - 1
	Fn21357(m, b, f)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
D:
	ap = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 46129364
	at = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = at - aq
	au = 46129400
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = av - 1
	goto E
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aD != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, _consts[108]))
	if aF != 0 {
		goto G
	}
H:
	aN = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	goto c
F:
	m.StepsLeft = c - 1
	Fn21357(m, b, g)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
G:
	aG = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 46129364
	aK = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aK - aH
	aL = 46129400
	aM = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = aM - 1
	goto H
j:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aX != 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[108]))
	if aZ != 0 {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[a7].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
t:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h
	goto e
I:
	m.StepsLeft = c - 1
	Fn21357(m, b, h)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 46129364
	a4 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = a4 - a1
	a5 = 46129400
	a6 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = a6 - 1
	goto K
l:
	if n != 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, _consts[108]))
	if bf != 0 {
		goto M
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c
	return
u:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	m.StepsLeft = c
	return
L:
	m.StepsLeft = c - 1
	Fn21357(m, b, l0)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = c
	return
M:
	bg = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 46129364
	bk = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = bk - bh
	bl = 46129400
	bm = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = bm - 1
	goto N
}
func Fn21919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, g, f, c, C, p, q, Y, Z, aa, D, ab, ac, E, u, ad int32
	var ae, af, ag, ah, e, ai, F, G, v, H, I, aj, h, J, ak, K int32
	var al, am, w, an, ao, ap, aq, ar, as, d, i, at, au, av, aw, L int32
	var x, ax, ay, az, N, aA, j, y, aB, z, aC, aD, aE, r, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, k, a2, s, a3, O, a4, a5, a6, t, P, A int32
	var a7, a8, a9, ba, Q, bb, B, bc, bd, be, bf, l, R, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, S, bp, T, bq, U, V, n, br, W int32
	var X int64
	_, _, _, _, _ = ay, aC, aV, aX, bd
	o = m.G0
	g = o + -64
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if C != 0 {
		goto e
	}
f:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = D
	ab = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if ab <= D {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if ac == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	Fn22091(m, c, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn21562(m, bh+8, bg, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 0
b:
	m.G0 = g - -64
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	m.StepsLeft = b - 1
	q = Fn21377(m, c, base.I64_extend_i32_s(p)+1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn21524(m, l0, f, q)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
i:
	if p != 0 {
		goto k
	}
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+q))) = uint8(Z)
	goto j
k:
	base.MemoryCopy(m, q, C, p)
	goto l
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if E != 0 {
		goto m
	}
	u = l0
n:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(u)+27)))
	ae = ad | 2
	*(*uint16)(unsafe.Add(a, uint32(u)+27)) = uint16(ae)
	if l1 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = l0 + 212
	m.StepsLeft = b - 1
	e = Fn21513(m, c, 8824157, o+-16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if G == 0 {
		goto q
	}
	v = F + 12
	H = -1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H + 1
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if G != aj {
		v = v + 16
		H = I
		goto r
	}
	h = I
s:
	J = h << 4
	ak = *(*int32)(unsafe.Add(a, uint32(F+J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(o+-32))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	m.StepsLeft = b - 1
	Fn21944(m, l0, 8787476, o+-48)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto t
	}
	d = w
	i = w
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au+J)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	L = aw + 1
	x = *(*int32)(unsafe.Add(a, uint32(i)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ax <= x {
		goto v
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = x + N
	aA = *(*int32)(unsafe.Add(a, uint32(i)+104))
	j = aA + x*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = 101
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aB <= y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = y + 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	r = aE + y*20
	X = 0
	*(*int64)(unsafe.Add(a, uint32(r)+1)) = X
	aF = 170
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(r)+9)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
y:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	m.StepsLeft = b - 1
	aH = Fn21513(m, c, 8846581, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21946(m, d, h, aH, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(aK) <= uint32(e) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aL) <= uint32(e) {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(aN) {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if a3 <= s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = s + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	t = a6 + s*20
	P = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(t))) = 118
	A = s
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+83)))
	if a8 == 0 {
		goto C
	}
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bc <= B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = B + 1
	bf = *(*int32)(unsafe.Add(a, uint32(d)+104))
	l = bf + B*20
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = 175
	goto b
m:
	u = E
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = af + (ag - ah)
	goto p
q:
	h = -32768
	goto s
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aq = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = aq
	i = as
	goto u
F:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ap = ao | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ap)
	goto G
v:
	m.StepsLeft = b - 1
	ay = Fn21529(m, i, 101, h, 1, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto w
x:
	z = 0
	m.StepsLeft = b - 1
	aC = Fn21529(m, d, 170, z, z, z)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto y
d:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aP != 0 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, _consts[108]))
	if aR != 0 {
		goto I
	}
J:
	aZ = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto c
H:
	m.StepsLeft = b - 1
	Fn21357(m, c, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
I:
	aS = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 46129364
	aW = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aW - aT
	aX = 46129400
	aY = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = aY - 1
	goto J
A:
	O = 0
	m.StepsLeft = b - 1
	a4 = Fn21529(m, d, 118, O, k, O)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	A = a4
	goto B
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if A < 0 {
		goto K
	}
	Q = A
L:
	m.StepsLeft = b - 1
	Fn21519(m, d, a9+Q*20, a2, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto D
K:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+108))
	Q = ba - 1
	goto L
E:
	m.StepsLeft = b - 1
	bd = Fn21529(m, d, 175, h, k, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
h:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bl != 0 {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bm != 0 {
		goto b
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bo {
		goto M
	}
N:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(S)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bp + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if T == S {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21414(m, T, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 7
	V = *(*int32)(unsafe.Add(a, uint32(U)+164))
	if V == 0 {
		goto b
	}
	n = V
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	br = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = br + 1
	W = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if W != 0 {
		n = W
		goto O
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto N
}
func Fn22286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aY, f, ac, aZ, a0, a1, a2, b, ad, C, a3, a4, a5, u, D, a6 int32
	var ae, af, ag, ah, ai, j, E, a7, a8, aj, p, a9, ba, bb, bc, k int32
	var F, bd, be, ak, q, bf, bg, bh, bi, bj, c, v, w, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, bk, bl, x, G, bm, aw, ax, ay int32
	var az, aA, l, H, bn, bo, aB, r, bp, bq, br, bs, bt, bu, bv, d int32
	var y, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var bw, aN, bx, I, by, aO, i, aP, bz, bA, aQ, bB, s, J, A, t int64
	var bC, aR, bD, g, aS, bE, bF, bG, aT, bH, h, B, aU, aV, bI int64
	var aW, bJ, bK, n, K, bL, bM, bN, bO, bP, L, N, O, P, bQ, bR float64
	var bS, bT, bU, Q, R, bV, bW, bX, bY, bZ, S, T, b0, b1, b2, b3 float64
	var b4, b5, b6, o, U, b7, b8, b9, ca, cb, V, aX, W, X, cc, cd float64
	var ce, cf, cg, Y, Z, ch, ci, cj, ck, cl, aa, ab, cm, cn, co, cp float64
	var cq float64
	_, _, _ = bc, bi, bs
	aY = m.G0
	f = aY - 32
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(ac)+16)))
	if 0 <= aZ {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b = a2
l:
	ad = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	aN = int64(1) << (uint(bw) % 64)
	if base.B2i32(aN&1125899907104772 == 0) == ad {
		goto m
	}
	I = aN
n:
	if base.B2i32(b == ad)|base.B2i32(I&6148914691236517205 == 0) != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by + 1
	aO = I & 1347440720
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a4 == 0 {
		goto o
	}
	if base.B2i32(aO == 0) == 0 {
		goto p
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bl)
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if G&8 != 0 {
		goto q
	}
	if G&36 != 0 {
		goto r
	}
	if G&18 == 0 {
		o = float64(0)
		goto e
	}
	m.StepsLeft = e - 1
	b6 = Fn21369(m, x)
	a = m.M
	e = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	o = b6
e:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = o
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(U, o)
	aw = f + 16
	ax = f + 24
	ay = base.F64_gt(base.F64_abs(U), base.F64_abs(o))
	if ay != 0 {
		goto s
	}
	az = ax
t:
	b7 = *(*float64)(unsafe.Add(a, uint32(az)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto u
	}
	aA = aw
v:
	b9 = *(*float64)(unsafe.Add(a, uint32(aA)))
	ca = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b8, base.F64_add(b9, base.F64_sub(b7, ca)))
	cb = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cb
a:
	m.G0 = f + 32
	m.StepsLeft = e
	return
k:
	m.StepsLeft = e - 1
	a0 = Fn21498(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		b = a0
		goto l
	}
f:
	m.StepsLeft = e
	return
m:
	m.StepsLeft = e - 1
	Fn21508(m, C, 0)
	a = m.M
	e = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	bx = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	I = int64(1) << (uint(bx) % 64)
	goto n
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if H&36 != 0 {
		goto w
	}
	if H&8 != 0 {
		goto x
	}
	aT = 0
	if H&18 == 0 {
		h = aT
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bn == 0 {
		h = aT
		goto b
	}
	bo = m.G0
	aB = 16
	r = bo - aB
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	m.StepsLeft = e - 1
	bs = Fn21510(m, bp, r+8, bq, br)
	a = m.M
	e = m.StepsLeft
	bH = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + aB
	h = bH
b:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bt)
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(B-4503599627370496) <= 18437736874454810624 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B)
	aX = float64(0)
z:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aX
	bv = m.G0
	d = bv - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto A
	}
	aa = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ab, aa)
	aI = d + 16
	aJ = d + 24
	aK = base.F64_gt(base.F64_abs(ab), base.F64_abs(aa))
	if aK != 0 {
		goto B
	}
	aL = aJ
C:
	cm = *(*float64)(unsafe.Add(a, uint32(aL)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto D
	}
	aM = aI
E:
	co = *(*float64)(unsafe.Add(a, uint32(aM)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cn, base.F64_add(co, base.F64_sub(cm, cp)))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cq
F:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI + h
	goto a
o:
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aO == 0 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if E&36 != 0 {
		goto H
	}
	if E&8 != 0 {
		goto I
	}
	aQ = 0
	if E&18 == 0 {
		t = aQ
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == 0 {
		t = aQ
		goto d
	}
	a8 = m.G0
	aj = 16
	p = a8 - aj
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	m.StepsLeft = e - 1
	bc = Fn21510(m, a9, p+8, ba, bb)
	a = m.M
	e = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aj
	s = bB
i:
	if s < 0 {
		A = s
		goto j
	}
	J = s
J:
	if base.B2i32(i <= 0)|base.B2i32(uint64(J) <= uint64(i^9223372036854775807)) != 0 {
		t = J
		goto d
	}
	goto h
G:
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i)
	aW = float64(0)
L:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aW
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	if D&8 != 0 {
		goto M
	}
	if D&36 != 0 {
		goto N
	}
	if D&18 == 0 {
		n = float64(0)
		goto g
	}
	m.StepsLeft = e - 1
	bK = Fn21369(m, u)
	a = m.M
	e = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	n = bK
g:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = n
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(K, n)
	ae = f + 16
	af = f + 24
	ag = base.F64_gt(base.F64_abs(K), base.F64_abs(n))
	if ag != 0 {
		goto O
	}
	ah = af
P:
	bL = *(*float64)(unsafe.Add(a, uint32(ah)))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ag != 0 {
		goto Q
	}
	ai = ae
R:
	bN = *(*float64)(unsafe.Add(a, uint32(ai)))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bM, base.F64_add(bN, base.F64_sub(bL, bO)))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bP
	goto a
K:
	aP = base.I64_rem_s(i, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i - aP)
	aW = base.F64_convert_i64_s(aP)
	goto L
M:
	bJ = *(*float64)(unsafe.Add(a, uint32(u)))
	n = bJ
	goto g
N:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	n = base.F64_convert_i64_s(bz)
	goto g
O:
	ah = ae
	goto P
Q:
	ai = af
	goto R
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t + i
	goto a
j:
	if 0 <= i {
		t = A
		goto d
	}
	if A+1 < -9223372036854775807-i {
		goto h
	}
	t = A
	goto d
H:
	bA = *(*int64)(unsafe.Add(a, uint32(j)))
	s = bA
	goto i
I:
	L = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		A = int64(-9223372036854775807 - 1)
		goto j
	}
	if base.F64_gt(L, float64(9.223372036854775e+18)) != 0 {
		J = 9223372036854775807
		goto J
	}
	s = base.I64_trunc_sat_f64_s(L)
	goto i
p:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if F&36 != 0 {
		goto S
	}
	if F&8 != 0 {
		goto T
	}
	aR = 0
	if F&18 == 0 {
		g = aR
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bd == 0 {
		g = aR
		goto c
	}
	be = m.G0
	ak = 16
	q = be - ak
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	bi = Fn21510(m, bf, q+8, bg, bh)
	a = m.M
	e = m.StepsLeft
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + ak
	g = bD
c:
	bj = m.G0
	c = bj - 32
	if uint64(g-4503599627370496) <= 18437736874454810624 {
		goto U
	}
	S = base.F64_convert_i64_s(g)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(T, S)
	ar = c + 16
	as = c + 24
	at = base.F64_gt(base.F64_abs(T), base.F64_abs(S))
	if at != 0 {
		goto V
	}
	au = as
W:
	b0 = *(*float64)(unsafe.Add(a, uint32(au)))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = ar
Y:
	b2 = *(*float64)(unsafe.Add(a, uint32(av)))
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b1, base.F64_add(b2, base.F64_sub(b0, b3)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = b4
Z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bk == 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE + g
	goto a
S:
	bC = *(*int64)(unsafe.Add(a, uint32(k)))
	g = bC
	goto c
T:
	N = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto aa
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto ab
	}
	g = base.I64_trunc_sat_f64_s(N)
	goto c
aa:
	g = int64(-9223372036854775807 - 1)
	goto c
ab:
	g = 9223372036854775807
	goto c
U:
	aS = base.I64_rem_s(g, int64(16384))
	O = base.F64_convert_i64_s(g - aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	v = c + 16
	w = c + 24
	al = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if al != 0 {
		goto ac
	}
	am = w
ad:
	bQ = *(*float64)(unsafe.Add(a, uint32(am)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto ae
	}
	an = v
af:
	bS = *(*float64)(unsafe.Add(a, uint32(an)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bR, base.F64_add(bS, base.F64_sub(bQ, bT)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bU
	Q = base.F64_convert_i64_s(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(R, Q)
	ao = base.F64_gt(base.F64_abs(R), base.F64_abs(Q))
	if ao != 0 {
		goto ag
	}
	ap = w
ah:
	bV = *(*float64)(unsafe.Add(a, uint32(ap)))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ao != 0 {
		goto ai
	}
	aq = v
aj:
	bX = *(*float64)(unsafe.Add(a, uint32(aq)))
	bY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bW, base.F64_add(bX, base.F64_sub(bV, bY)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bZ
	goto Z
ac:
	am = v
	goto ad
ae:
	an = w
	goto af
ag:
	ap = v
	goto ah
ai:
	aq = w
	goto aj
V:
	au = ar
	goto W
X:
	av = as
	goto Y
q:
	b5 = *(*float64)(unsafe.Add(a, uint32(x)))
	o = b5
	goto e
r:
	bF = *(*int64)(unsafe.Add(a, uint32(x)))
	o = base.F64_convert_i64_s(bF)
	goto e
s:
	az = aw
	goto t
u:
	aA = ax
	goto v
w:
	bG = *(*int64)(unsafe.Add(a, uint32(l)))
	h = bG
	goto b
x:
	V = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(V, float64(-9.223372036854775e+18)) != 0 {
		goto ak
	}
	if base.F64_gt(V, float64(9.223372036854775e+18)) != 0 {
		goto al
	}
	h = base.I64_trunc_sat_f64_s(V)
	goto b
ak:
	h = int64(-9223372036854775807 - 1)
	goto b
al:
	h = 9223372036854775807
	goto b
y:
	aU = base.I64_rem_s(B, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B - aU)
	aX = base.F64_convert_i64_s(aU)
	goto z
A:
	aV = base.I64_rem_s(h, int64(16384))
	W = base.F64_convert_i64_s(h - aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = X
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(X, W)
	y = d + 16
	z = d + 24
	aC = base.F64_gt(base.F64_abs(X), base.F64_abs(W))
	if aC != 0 {
		goto am
	}
	aD = z
an:
	cc = *(*float64)(unsafe.Add(a, uint32(aD)))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aC != 0 {
		goto ao
	}
	aE = y
ap:
	ce = *(*float64)(unsafe.Add(a, uint32(aE)))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cd, base.F64_add(ce, base.F64_sub(cc, cf)))
	cg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cg
	Y = base.F64_convert_i64_s(aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(Z, Y)
	aF = base.F64_gt(base.F64_abs(Z), base.F64_abs(Y))
	if aF != 0 {
		goto aq
	}
	aG = z
ar:
	ch = *(*float64)(unsafe.Add(a, uint32(aG)))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aF != 0 {
		goto as
	}
	aH = y
at:
	cj = *(*float64)(unsafe.Add(a, uint32(aH)))
	ck = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ci, base.F64_add(cj, base.F64_sub(ch, ck)))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cl
	goto F
am:
	aD = y
	goto an
ao:
	aE = z
	goto ap
aq:
	aG = y
	goto ar
as:
	aH = z
	goto at
B:
	aL = aI
	goto C
D:
	aM = aJ
	goto E
}
func Fn22421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, c, f, o, ai, aj, d, N, ak, al, am, an, e, ao, ap int32
	var aq, ar, j, as, at, O, P, Q, au, av, R, k, S, T, g, l int32
	var A, U, aw, ax, ay, h, B, az, aA, V, p, aB, aC, aD, aE, q int32
	var t, C, aF, aG, aH, aI, n, u, aJ, aK, W, aL, aM, aN, D, i int32
	var r, aO, X, aP, v, Y, aQ, w, aR, aS, E, aT, aU, F, aV, aW int32
	var Z, aX, aa, G, H, aY, aZ, a0, ab, a1, x, a2, a3, a4, I, a5 int32
	var a6, a7, s, a8, a9, ba, bb, bc, bd, ac, be, bf, ad, bg, bh, bi int32
	var bj, bk, bl, bm, ae, bn, bo, bp int32
	var bq, af, br, bs, J, bt, ag, bu int64
	var K, bv, bw, y, L float64
	_, _ = aE, bh
	z = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	if l4 != 0 {
		goto m
	}
	f = z
n:
	o = f + l1
	if o != 0 {
		goto o
	}
	d = z
p:
	if l4 != 0 {
		goto q
	}
	k = z
r:
	S = 0
	if S < l1 {
		goto s
	}
	T = S
t:
	g = l2
	l = d + f<<4
	A = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	if aQ&4 == 0 {
		F = Y
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, w, aS, int32(156))
	E = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aT&64 != 0 {
		F = w
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
	F = w
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = 0
	m.StepsLeft = b - 1
	Fn3256(m, F, aV, aW, c, o, d, Z, Z)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d != 0 {
		goto w
	}
x:
	if l4 != 0 {
		goto y
	}
	ab = 0
z:
	if ab == 0 {
		goto A
	}
	if k == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4698(m, bl+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
d:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bo == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
m:
	f = 2
	goto n
o:
	m.StepsLeft = b - 1
	ai = Fn5033(m, o, 16, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		d = ai
		goto p
	}
a:
	m.StepsLeft = b
	return
q:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(N)+16)))
	if 0 <= ak {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e = an
C:
	if e == 0 {
		goto D
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ap != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	j = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	at = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	bq = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bq
	O = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	P = j
	Q = O
F:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = av + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	k = e
	goto r
B:
	m.StepsLeft = b - 1
	al = Fn21498(m, l3, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
E:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = aq
	Q = ar
	goto F
s:
	T = l1
	goto t
v:
	U = 1
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax&63)+uint32(_consts[115]))))
	switch ay - U {
	case 0:
		goto G
	case 1:
		goto H
	default:
	case 4:
		v = U
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aH = Fn21475(m, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if u&2 == 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aJ != 1 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = aK
j:
	m.StepsLeft = b - 1
	r = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	X = r + 16
	if i != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aP)
	v = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = v
	g = g + 4
	l = l + 16
	A = A - 1
	goto u
H:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	if C&8 != 0 {
		goto K
	}
	if C&36 != 0 {
		goto L
	}
	if C&18 == 0 {
		y = float64(0)
		goto g
	}
	m.StepsLeft = b - 1
	bw = Fn21369(m, t)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = bw
g:
	*(*float64)(unsafe.Add(a, uint32(l))) = y
	v = 5
	goto f
G:
	af = 0
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if B&36 != 0 {
		goto M
	}
	if B&8 != 0 {
		goto N
	}
	if B&18 == 0 {
		J = af
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if az == 0 {
		J = af
		goto k
	}
	aA = m.G0
	V = 16
	p = aA - V
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	aE = Fn21510(m, aB, p+8, aC, aD)
	a = m.M
	b = m.StepsLeft
	bs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + V
	J = bs
k:
	q = base.I32_wrap_i64(J)
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	v = 4
	goto f
M:
	br = *(*int64)(unsafe.Add(a, uint32(h)))
	q = base.I32_wrap_i64(br)
	goto c
N:
	K = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(K, float64(-9.223372036854775e+18)) != 0 {
		q = 0
		goto c
	}
	if base.F64_gt(K, float64(9.223372036854775e+18)) != 0 {
		q = -1
		goto c
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
	goto c
K:
	bv = *(*float64)(unsafe.Add(a, uint32(t)))
	y = bv
	goto g
L:
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	y = base.F64_convert_i64_s(bt)
	goto g
i:
	if u&16 != 0 {
		goto O
	}
	if u&1 != 0 {
		D = 0
		goto l
	}
	m.StepsLeft = b - 1
	aM = Fn21476(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = aM
l:
	i = D
	goto j
O:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if u&1024 == 0 {
		D = W
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	i = aL + W
	goto j
I:
	base.MemoryCopy(m, X, aH, i)
	goto J
w:
	if o < f {
		goto P
	}
	aa = o
Q:
	G = aa - f
	H = d + f<<4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto S
	}
	if l4 != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto x
P:
	aa = f
	goto Q
S:
	m.StepsLeft = b - 1
	Fn4698(m, H)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = G - 1
	H = H + 16
	goto R
T:
	m.StepsLeft = b - 1
	Fn4698(m, d+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto U
y:
	ab = l2
	goto z
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch a1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
	m.StepsLeft = b - 1
	bc = Fn4719(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto b
	}
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.StepsLeft = b - 1
	Fn21481(m, l3, ac+16, be, 1, -1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4698(m, k)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
V:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ad
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	bh = Fn21418(m, bg, 8625727, 0, ad, -1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
Y:
	L = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if a8&144 != 0 {
		goto aa
	}
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(ba)
ab:
	if base.F64_eq(L, L) != 0 {
		goto ac
	}
ad:
	goto b
W:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if a5&144 != 0 {
		goto ae
	}
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(a7)
af:
	goto b
X:
	ag = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if a2&144 != 0 {
		goto ag
	}
	a4 = 4
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(x))) = ag
ah:
	goto b
ag:
	m.StepsLeft = b - 1
	Fn21417(m, x, ag)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto ah
ae:
	m.StepsLeft = b - 1
	Fn21419(m, I)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto af
aa:
	m.StepsLeft = b - 1
	Fn21419(m, s)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto ab
ac:
	bb = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bb)
	*(*float64)(unsafe.Add(a, uint32(s))) = L
	goto ad
}
func Fn22476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, c, a9, ab, t, ba, ac, ad, ae, bb, af, o, ag, bc, bd, E int32
	var be, bf, u, v, j, ah, bg, bh, bi, d, f, bj, ai, aj, ak, bk int32
	var al, am, bl, bm, an, bn, ao, bo, w, x, y, bp, ap, aq, p, F int32
	var bq, br, bs, bt, bu, ar, as, z, at, au, av, bv, aw, ax, bw, n int32
	var g, h, G, bx, by, bz, bA, k, bB, H, ay, az, A, bC, aA, aB int32
	var aC, aD, aE, bD, bE, bF, aF, aG, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var q, bM, bN, bO, bP, r, s, bQ, aJ, bR, bS, bT, bU, aK, aL, bV int32
	var I, J, K, bW, i, L, N, aM, O, B, P, Q, aN, aO, R, aP int32
	var aQ, aR, aS, aT, aU, bX, aV, aW, bY, bZ, S, T, b0, aX, U, aY int32
	var C, D, b1, aZ, b2, b3, a0, V, a1, W, X, b4, b5, a2, a3, b6 int32
	var Y, b7, b8, b9, ca, cb, cc, l, cd, ce, cf, cg, ch, ci, a4, a5 int32
	var cj, ck, cl, cm, cn, a6, co, cp, cq, cr, cs, ct, cu, Z, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, a7, cK, cL int32
	var cM, cN, cO, cP, aa, cQ, cR, cS, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, be, bp, bz, bE, bH, bY, b4, b7, cm, cr, cC, cM
	a8 = m.G0
	c = a8 - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = l1
	if l2 != 0 {
		goto t
	}
	ab = 0
u:
	if l4 != 0 {
		goto v
	}
w:
	if l5 == 0 {
		goto k
	}
	t = 0
	if l2 == t {
		o = t
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ac = base.B2i32(ba == 47)
	ad = l2 - ac
	if uint32(ad) < 5 {
		o = t
		goto g
	}
	ae = l1 + ac
	m.StepsLeft = b - 1
	bb = Fn23700(m, ae, 8552637, 5)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		o = t
		goto g
	}
	if ad == 5 {
		o = 1
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	o = base.B2i32(af == 47) | base.B2i32(af == 92)
g:
	if o == 0 {
		goto k
	}
	if l4 == 0 {
		goto l
	}
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn4496(m, l4, 4096, 8451764, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	e = ag
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return e
t:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	ab = base.B2i32(a9 == 47)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto w
l:
	e = 0
	goto a
k:
	if l2|l3 == 0 {
		goto x
	}
	u = c + 332
	v = c + 328
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	switch ah - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 91 {
		goto A
	}
	if uint32(f) <= 236 {
		goto B
	}
	if uint32(f) <= 240 {
		goto C
	}
	if uint32(f) < 244 {
		goto D
	}
	al = 7
	am = 8541490
	if f != 244 {
		g = al
		h = am
		goto c
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= bl {
		g = al
		h = am
		goto c
	}
m:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= bv {
		goto d
	}
	aw = 2
E:
	ax = aw + d
	bw = int32(*(*int8)(unsafe.Add(a, uint32(ax)+1)))
	if -64 <= bw {
		goto d
	}
	n = ax + 1
f:
	d = n + 1
	goto e
b:
	m.StepsLeft = b
	return 0
x:
	E = 0
	if l4 == E {
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	be = Fn4496(m, l4, 4096, 8391273, c+160)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	e = E
	goto a
F:
	if 2 <= uint32(g) {
		goto G
	}
	k = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bB&8 != 0 {
		e = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if ab != 0 {
		goto H
	}
	az = H
I:
	A = l0 + 36
	bC = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	aA = Fn4552(m, A, bC, az)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto J
	}
	if l3 == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	bL = Fn4552(m, l0+80, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn5038(m, 1, 112)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+106)))
	bO = bN | 40
	*(*uint16)(unsafe.Add(a, uint32(q)+106)) = uint16(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+332))
	r = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	s = Fn5030(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aJ = s + 16
	if r != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = s
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aJ))) = uint8(bR)
	e = q
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c+324))) = h
	goto F
z:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bh != 46 {
		goto h
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bi != 46 {
		goto h
	}
	g = 3
	h = 8727985
	goto c
y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bg != 46 {
		goto h
	}
	g = 4
	h = 8727957
	goto c
M:
	g = 7
	h = 8541490
	goto c
d:
	goto M
i:
	aw = 1
	goto E
N:
	ar = 4
	as = 8727957
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if z == 0 {
		g = ar
		h = as
		goto c
	}
	if uint32(z) < 46 {
		d = p
		goto e
	}
	if z != 46 {
		goto O
	}
	at = 3
	au = 8727985
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if av == 47 {
		g = at
		h = au
		goto c
	}
	if av != 0 {
		d = p
		goto e
	}
	g = at
	h = au
	goto c
D:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bu {
		goto d
	}
	goto m
P:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((bt+112)&255) {
		goto d
	}
	goto m
Q:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= bs {
		goto d
	}
	goto i
o:
	br = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= br {
		goto d
	}
	goto i
R:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bq {
		goto d
	}
	n = d + 1
	goto f
S:
	p = d + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(F) < 46 {
		d = p
		goto e
	}
	if F == 46 {
		goto N
	}
	if 48 <= uint32(F) {
		d = p
		goto e
	}
	g = 2
	h = 8633637
	goto c
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bm == 47 {
		goto U
	}
	w = j
	x = ah
V:
	y = 1
	bp = base.B2i32(d+y+(w^-1) == x)
	if d+y+(w^-1) == x {
		goto W
	}
	ap = 7
X:
	if d+y+(w^-1) == x {
		goto Y
	}
	aq = 8541490
Z:
	g = ap
	h = aq
	goto c
A:
	if uint32(f) <= 41 {
		goto aa
	}
	if uint32(f) <= 47 {
		goto ab
	}
	if f != 63 {
		n = d
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bj == 47 {
		goto ac
	}
	aj = j
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = d + 1 + (aj ^ -1)
	ak = 0
	g = ak
	h = ak
	goto c
aa:
	if uint32(f) <= 12 {
		goto ae
	}
	if uint32(f) < 26 {
		goto d
	}
	n = d
	goto f
ae:
	if f == 0 {
		goto T
	}
	goto d
ab:
	if f == 47 {
		goto S
	}
	if f != 42 {
		n = d
		goto f
	}
	g = 6
	h = 8552160
	goto c
ac:
	ai = j + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	aj = ai
	goto ad
B:
	if uint32(f) <= 193 {
		goto af
	}
	if uint32(f) < 224 {
		goto R
	}
	if f != 224 {
		goto o
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&224 != 160 {
		goto d
	}
	goto i
af:
	if f == 92 {
		goto ag
	}
	if base.I32_extend8_s(f) < 0 {
		goto d
	}
	n = d
	goto f
ag:
	g = 5
	h = 8633626
	goto c
C:
	switch f - 237 {
	case 0:
		goto Q
	default:
		goto o
	case 3:
		goto P
	}
U:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = j + an
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = bn - an
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	w = bo
	x = ao
	goto V
W:
	ap = y
	goto X
Y:
	aq = 0
	goto Z
O:
	if 48 <= uint32(z) {
		d = p
		goto e
	}
	g = ar
	h = as
	goto c
G:
	G = 0
	if l4 == G {
		e = G
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	m.StepsLeft = b - 1
	bz = Fn4496(m, l4, 4096, 8515298, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	e = G
	goto a
H:
	if uint32(H) < 2 {
		e = k
		goto a
	}
	ay = H - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ay
	az = ay
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+106)))
	if aC&4 != 0 {
		e = k
		goto a
	}
	aD = aC & 8
	aE = 0
	if l3|base.B2i32(aD == aE) == aE {
		goto ah
	}
	aF = 0
	aG = base.B2i32(aD == aF) & base.B2i32(l3 == 2)
	if aG != 0 {
		goto ai
	}
	aH = aB
aj:
	aI = 0
	if base.B2i32(l4 == aI)|base.B2i32(aG == aI) != 0 {
		e = aH
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bG
	m.StepsLeft = b - 1
	bH = Fn4496(m, l4, 4096, 8394459, c+128)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	goto l
ah:
	if l4 == 0 {
		e = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bD
	m.StepsLeft = b - 1
	bE = Fn4496(m, l4, 4096, 8394527, c+144)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	e = k
	goto a
ai:
	aH = aF
	goto aj
n:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if bS&8 != 0 {
		e = k
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bT == 0 {
		e = k
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+328))
	I = bU * 24
	J = aK
	K = aK + 20
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		e = k
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if bW == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(bV) <= uint32(L) {
		goto j
	}
	N = i + 16
	if L == 0 {
		goto al
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aM == 0 {
		goto am
	}
	O = i + 17
	B = aL
	P = L - 1
	Q = aM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(P == aN)|(base.B2i32(Q != aO)|base.B2i32(aO == aN)) != 0 {
		aR = B
		aS = Q
		goto ao
	}
	R = 1
	aP = B + R
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aQ != 0 {
		O = O + R
		B = aP
		P = P - R
		Q = aQ
		goto an
	}
	aR = aP
	aS = 0
ao:
	aT = aR
	aU = aS
ap:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aV = aU - bX
aq:
	if aV != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aW == 0 {
		goto ar
	}
	S = aW
as:
	T = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(T+(b0|S)<<2)))
	if aX == -1 {
		goto p
	}
	U = aX + T
	aY = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aY == i {
		W = U
		goto q
	}
	C = U
	D = aY
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(b1 != S) != 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aZ != b2 {
		goto r
	}
	m.StepsLeft = b - 1
	b3 = Fn23700(m, D+16, i+16, aZ)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		W = C
		goto q
	}
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a0 == -1 {
		goto p
	}
	V = a0 + T
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a1 != i {
		C = V
		D = a1
		goto at
	}
	W = V
q:
	X = W
au:
	if X == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if a3 != 0 {
		goto aw
	}
ax:
	Y = 0
	if l4 == Y {
		e = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	m.StepsLeft = b - 1
	b7 = Fn4496(m, l4, 4096, 8632926, c+32)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	e = Y
	goto a
K:
	base.MemoryCopy(m, aJ, bP, r)
	goto L
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	e = cQ
	goto a
j:
	aa = 24
	I = I - aa
	J = J + aa
	K = K + aa
	goto ak
al:
	aV = 0
	goto aq
am:
	aT = aL
	aU = 0
	goto ap
ar:
	m.StepsLeft = b - 1
	bY = Fn4536(m, i)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = bZ
	goto as
p:
	X = 0
	goto au
av:
	if l4 == 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	b4 = Fn4496(m, l4, 4096, 8428729, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	e = k
	goto a
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a3
	ca = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b9 + ca
	m.StepsLeft = b - 1
	cb = Fn4496(m, c+320, 4096, 8512211, c+112)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	l = 0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	ce = Fn3208(m, cd, l, c+176, l)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if ce != 0 {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+200))
	a4 = ci & 16384
	a5 = 0
	if l3|base.B2i32(a4 == a5) == a5 {
		goto aB
	}
	a6 = 0
	if base.B2i32(l3 == a6)|a4 == a6 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	Z = Fn5040(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+320))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	cy = Fn22470(m, l0, cw, cb, Z, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	if cy != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4982(m, Z)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	a7 = Fn4552(m, A, cI, cJ)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ay
	}
	if l4 != 0 {
		goto aE
	}
s:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, cO)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	e = l
	goto a
aw:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+106)))
	if b6&16 != 0 {
		goto az
	}
	goto ax
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	e = l
	goto a
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if l4 == 0 {
		e = l
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cl
	m.StepsLeft = b - 1
	cm = Fn4496(m, l4, 4096, 8394527, c+96)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	e = l
	goto a
aC:
	co = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if l4 == 0 {
		e = l
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	m.StepsLeft = b - 1
	cr = Fn4496(m, l4, 4096, 8394459, c+48)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	e = l
	goto a
aD:
	if l4 != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn4982(m, Z)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4982(m, cF)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	e = l
	goto a
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cB
	m.StepsLeft = b - 1
	cC = Fn4496(m, l4, 4096, 8753356, c+80)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto aG
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cL
	m.StepsLeft = b - 1
	cM = Fn4496(m, l4, 4096, 8753267, c - -64)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn22955(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aN, b, aO, aP, aQ, f, K, aR, aS, L, aT, N, O, aU, aV, j int32
	var aW, P, Q, aX, aY, R, g, k, aZ, a0, a1, S, a2, T, U, V int32
	var W, l, a3, a4, a5, X, a6, Y, Z, a7, t, aa, a8, a9, u, ba int32
	var bb, ab, bc, ac, ad, ae, bd, be, bf, bg, bh, bi, n, o, bj, bk int32
	var v, af, w, bl, x, bm, bn, ag, bo, ah, ai, p, aj, y, bp, bq int32
	var br, ak, bs, al, am, bt, an, bu, ao, z, q, A, ap, B, bv, C int32
	var bw, bx, aq, by, r, ar, as, at, au, D, bz, bA, bB, av, bC, aw int32
	var ax, ay, bD, bE, bF, bG, az, bH, E, aA, F, bI, G, bJ, bK, aB int32
	var bL, aC, aD, aE, aF, bM, bN, bO, s, bP, bQ, bR, aG, bS, H, aH int32
	var bT, d, e, bU, bV, bW, i, bX, bY, h, bZ, aI, aJ, aK, aL, b0 int32
	var b1, I, J, b2, aM int32
	var b3 int64
	_, _, _, _, _, _, _, _, _, _ = aU, a0, a4, ba, bm, bq, bw, bA, bJ, bP
	aN = m.G0
	b = aN - 32
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aO != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if f == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = 12
	O = b + 24
	m.StepsLeft = c - 1
	aU = Fn5063(m, O, N, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	Q = aW + j
	aX = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aX
	b3 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = b3
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = g + P
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aZ) <= uint32(k) {
		goto g
	}
	T = j
	U = N
h:
	if g != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	l = g + 14
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a3) <= uint32(l) {
		goto k
	}
	Y = W
	Z = k
l:
	a7 = 23840
	*(*uint16)(unsafe.Add(a, uint32(Z+Y)+16)) = uint16(a7)
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if a9 != 0 {
		goto m
	}
	s = g + 15
	if uint32(aa) <= uint32(s) {
		goto n
	}
	aG = t
o:
	bS = 10
	*(*uint8)(unsafe.Add(a, uint32(s+aG+15))) = uint8(bS)
	H = s
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+H)+16)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bU) <= uint32(e) {
		goto q
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bV&64 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	i = Fn5035(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bY & -513
	I = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = I
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b2&64 != 0 {
		goto s
	}
	aM = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn689(m)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	if K != 0 {
		goto u
	}
v:
	L = 0
	m.StepsLeft = c - 1
	Fn4521(m, L, 8459948, L)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aS = *(*int32)(unsafe.Add(a, _consts[118]))
	if aR == aS {
		goto b
	}
	goto v
g:
	m.StepsLeft = c - 1
	a0 = Fn5063(m, O, k, 0)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = a2
	goto h
i:
	V = 16
	base.MemoryCopy(m, T+U+V, R+V, g)
	goto j
k:
	m.StepsLeft = c - 1
	a4 = Fn5063(m, b+24, l, 0)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = a6
	goto l
m:
	u = g + 17
	if uint32(aa) <= uint32(u) {
		goto w
	}
	ac = t
	ad = l
x:
	ae = ad + ac
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+18)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = u
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	m.StepsLeft = c - 1
	Fn5066(m, b+24, 9019878, b+16)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = 0
	o = 32
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if uint32(bk) <= uint32(n) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	an = b + 24
	m.StepsLeft = c - 1
	Fn5066(m, an, 9014085, b)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ao+o)))
	if z != 0 {
		goto A
	}
	az = ao
B:
	m.StepsLeft = c - 1
	Fn22730(m, an, az+o+8)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aA + 3
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(F) < uint32(bI) {
		aC = E
		aD = F
		aE = aA
		goto D
	}
	G = F
E:
	m.StepsLeft = c - 1
	bJ = Fn5063(m, b+24, G, 0)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = G
	aE = bL
D:
	aF = aC + aE
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aD
	n = n + 1
	o = o + 24
	goto y
w:
	m.StepsLeft = c - 1
	ba = Fn5063(m, b+24, u, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = bc
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = af + 4
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(w) < uint32(bl) {
		ah = v
		ai = af
		p = w
		goto G
	}
	x = w
H:
	m.StepsLeft = c - 1
	bm = Fn5063(m, b+24, x, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = bo
	p = x
G:
	*(*int32)(unsafe.Add(a, uint32(ah+ai)+16)) = 175972384
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	y = p + 2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bp) <= uint32(y) {
		goto I
	}
	al = aj
	am = p
J:
	bt = 2685
	*(*uint16)(unsafe.Add(a, uint32(am+al)+16)) = uint16(bt)
	H = y
	goto p
F:
	x = 4
	goto H
I:
	m.StepsLeft = c - 1
	bq = Fn5063(m, b+24, y, 0)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = bs
	goto J
A:
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 0 {
		goto K
	}
	C = q
L:
	m.StepsLeft = c - 1
	bw = Fn5063(m, b+24, C, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	r = C
	ar = aq
	as = by
M:
	if q != 0 {
		goto N
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = r
	D = r + 3
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bz) <= uint32(D) {
		goto P
	}
	aw = au
	ax = r
Q:
	ay = ax + aw
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+18)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = bG
	goto B
K:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ap + q
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(B) < uint32(bv) {
		r = B
		ar = A
		as = ap
		goto M
	}
	C = B
	goto L
N:
	at = 16
	base.MemoryCopy(m, ar+as+at, z+at, q)
	goto O
P:
	m.StepsLeft = c - 1
	bA = Fn5063(m, b+24, D, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = av
	ax = bC
	goto Q
C:
	G = 3
	goto E
n:
	m.StepsLeft = c - 1
	bP = Fn5063(m, b+24, s, 0)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = bR
	goto o
q:
	J = d
	goto r
c:
	m.StepsLeft = c - 1
	h = Fn5030(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aI) {
		goto R
	}
	aJ = aI
S:
	aK = aJ + 1
	if aK != 0 {
		goto T
	}
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b0&64 != 0 {
		I = h
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 - 1
	I = h
	goto d
R:
	aJ = e
	goto S
T:
	aL = 16
	base.MemoryCopy(m, h+aL, d+aL, aK)
	goto U
s:
	aM = 6
	goto t
}
func Fn23636(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, q, r, R, k, s, S, h, T, U, t, f, u int32
	var l, V, W int32
	var c, X, d, Y, v, w, Z, aa, ab, ac, ad, n, o, ae, x, af int64
	var ag, ah, y, aK, z, ai int64
	var aj, ak, A, al, B, am, aL, aM, an, ao, ap, C, aq, ar, as, at float64
	var aN, aO, au, av, e, D, E, aw, aP, aQ, F, aR, aS, aT, aU, aV float64
	var aW, ax, G, H, I, ay, aX, aY, aZ, az, aA, aB, a0, a1, i, J float64
	var a2, a3, a4, a5, a6, K, aC, L, aD, g, p, aE, aF, aG, aH, aI float64
	var aJ, j float64
	N = 0
	c = base.I64_reinterpret_f64(l1)
	X = 52
	O = 2047
	P = base.I32_wrap_i64(int64(uint64(c)>>(uint(X)%64))) & O
	Q = P - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(X) % 64)))
	if base.B2i32(4294967167 < uint32(Q))&base.B2i32(4294965250 <= uint32(q-O)) != 0 {
		o = d
		f = N
		goto d
	}
	Y = 1
	v = c << (uint(Y) % 64)
	if 18437736874454810623 <= uint64(v-Y) {
		goto f
	}
	Z = 1
	if 18437736874454810623 <= uint64(d<<(uint(Z)%64)-Z) {
		goto g
	}
	if d < 0 {
		goto h
	}
	n = d
	U = q
	t = N
i:
	if uint32(Q) <= 4294967167 {
		goto j
	}
	if U != 0 {
		o = n
		f = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	f = t
d:
	ae = -134217728
	an = base.F64_reinterpret_i64(c & ae)
	x = o - 4604531861337669632
	af = o - x&-4503599627370496
	ao = base.F64_reinterpret_i64((af + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	ap = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	C = base.F64_add(base.F64_mul(ao, ap), float64(-1))
	aq = *(*float64)(unsafe.Add(a, _consts[126]))
	ar = base.F64_mul(C, aq)
	as = base.F64_mul(C, ar)
	ag = 52
	at = base.F64_convert_i64_s(x >> (uint(ag) % 64))
	aN = *(*float64)(unsafe.Add(a, _consts[127]))
	aO = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	au = base.F64_add(base.F64_mul(at, aN), aO)
	av = base.F64_mul(ap, base.F64_sub(base.F64_reinterpret_i64(af), ao))
	e = base.F64_add(C, av)
	D = base.F64_add(au, e)
	E = base.F64_add(as, D)
	aw = base.F64_mul(aq, e)
	aP = *(*float64)(unsafe.Add(a, _consts[129]))
	aQ = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	F = base.F64_mul(e, aw)
	aR = *(*float64)(unsafe.Add(a, _consts[131]))
	aS = *(*float64)(unsafe.Add(a, _consts[132]))
	aT = *(*float64)(unsafe.Add(a, _consts[133]))
	aU = *(*float64)(unsafe.Add(a, _consts[134]))
	aV = *(*float64)(unsafe.Add(a, _consts[135]))
	aW = *(*float64)(unsafe.Add(a, _consts[136]))
	ax = base.F64_add(base.F64_add(base.F64_add(as, base.F64_sub(D, E)), base.F64_add(base.F64_mul(av, base.F64_add(ar, aw)), base.F64_add(base.F64_add(base.F64_mul(at, aP), aQ), base.F64_add(e, base.F64_sub(au, D))))), base.F64_mul(base.F64_mul(e, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU))), base.F64_add(base.F64_mul(e, aV), aW))))
	G = base.F64_add(E, ax)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & ae)
	I = base.F64_mul(an, H)
	ah = base.I64_reinterpret_f64(I)
	l = base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64))) & 2047
	if uint32(l-969) < 63 {
		V = l
		goto e
	}
	if uint32(l) <= 968 {
		goto k
	}
	if uint32(l) < 1033 {
		V = 0
		goto e
	}
	if ah < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aY = Fn23621(m, f, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
a:
	m.StepsLeft = b
	return j
f:
	aj = float64(1)
	if base.B2i32(v == 0)|base.B2i32(d == 4607182418800017408) != 0 {
		j = aj
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto m
	}
	if w == 9214364837600034816 {
		j = aj
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto n
	}
	ak = base.F64_mul(l1, l1)
o:
	m.StepsLeft = b
	return ak
m:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
n:
	ak = float64(0)
	goto o
g:
	A = base.F64_mul(l0, l0)
	if d < 0 {
		goto p
	}
	B = A
q:
	if 0 <= c {
		j = B
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), B)
p:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	aa = 1
	ab = aa << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ab-aa)&c != 0 {
		k = 0
		goto b
	}
	if c&ab == 0 {
		goto r
	}
	R = 1
s:
	k = R
b:
	if k == 1 {
		goto t
	}
	al = A
u:
	B = al
	goto q
r:
	R = 2
	goto s
t:
	al = base.F64_neg(A)
	goto u
h:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		h = 0
		goto c
	}
	if 1075 < uint32(s) {
		h = 2
		goto c
	}
	ac = 1
	ad = ac << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ad-ac)&c != 0 {
		h = 0
		goto c
	}
	if c&ad == 0 {
		goto v
	}
	S = 1
w:
	h = S
c:
	if h == 0 {
		goto x
	}
	if h == 1 {
		goto y
	}
	T = 0
z:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	U = q & 2047
	t = T
	goto i
v:
	S = 2
	goto w
x:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
y:
	T = 262144
	goto z
j:
	if base.B2i32(uint32(P) < 958)|base.B2i32(n == 4607182418800017408) != 0 {
		j = float64(1)
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aM = Fn23621(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aM
	}
	m.StepsLeft = b - 1
	aL = Fn23621(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aL
e:
	aZ = *(*float64)(unsafe.Add(a, _consts[137]))
	az = *(*float64)(unsafe.Add(a, _consts[138]))
	aA = base.F64_add(base.F64_mul(I, aZ), az)
	aB = base.F64_sub(aA, az)
	a0 = *(*float64)(unsafe.Add(a, _consts[139]))
	a1 = *(*float64)(unsafe.Add(a, _consts[140]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, an), H), base.F64_mul(l1, base.F64_add(base.F64_add(ax, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(aB, a0), base.F64_add(base.F64_mul(aB, a1), I)))
	J = base.F64_mul(i, i)
	a2 = *(*float64)(unsafe.Add(a, _consts[141]))
	a3 = *(*float64)(unsafe.Add(a, _consts[142]))
	a4 = *(*float64)(unsafe.Add(a, _consts[143]))
	a5 = *(*float64)(unsafe.Add(a, _consts[144]))
	y = base.I64_reinterpret_f64(aA)
	W = base.I32_wrap_i64(y) << 4 & 2032
	a6 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, a2), a3)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a4), a5)), base.F64_add(a6, i)))
	aK = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	z = aK + (y+base.I64_extend_i32_u(f))<<45
	if V == 0 {
		goto A
	}
	aJ = base.F64_reinterpret_i64(z)
	j = base.F64_add(base.F64_mul(aJ, K), aJ)
	goto a
k:
	if f != 0 {
		goto B
	}
	ay = float64(1)
C:
	m.StepsLeft = b
	return ay
B:
	ay = float64(-1)
	goto C
l:
	m.StepsLeft = b - 1
	aX = Fn23621(m, f, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aX
A:
	if y&2147483648 == 0 {
		goto D
	}
	ai = z + 4602678819172646912
	L = base.F64_reinterpret_i64(ai)
	aD = base.F64_mul(L, K)
	g = base.F64_add(aD, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) != 0 {
		goto E
	}
	aH = g
F:
	aI = base.F64_mul(aH, float64(2.2250738585072014e-308))
G:
	m.StepsLeft = b
	return aI
D:
	aC = base.F64_reinterpret_i64(z - 4544132024016830464)
	aI = base.F64_mul(base.F64_add(base.F64_mul(aC, K), aC), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	aE = base.F64_add(g, p)
	aF = base.F64_sub(base.F64_add(aE, base.F64_add(base.F64_add(aD, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(p, aE)))), p)
	if base.F64_eq(aF, float64(0)) != 0 {
		goto J
	}
	aG = aF
K:
	aH = aG
	goto F
H:
	p = float64(-1)
	goto I
J:
	aG = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto K
}
func Fn23647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, h, n, o, p, C, q, r, s, i, j, t, u, v int32
	var w, d, x, y, k, e, z, A, l, B int32
	if l3 != 0 {
		goto d
	}
	c = 62910400
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		l = -2
		goto b
	}
	if f != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if n != 0 {
		goto i
	}
	o = 62910020
	*(*int32)(unsafe.Add(a, _consts[147])) = o
	p = o
j:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto k
	}
	q = g - 194
	if 50 < uint32(q) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[148])))
	s = l2 - 1
	if s == 0 {
		B = r
		goto c
	}
	i = l1 + 1
	j = r
	t = s
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(uint32(u) >> 3)
	if 7 < uint32(v-16|(j>>26+v)) {
		goto a
	}
	w = 1
	d = t - w
	x = j
	y = u
	k = i + w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = y&255 - 128 | x<<6
	if 0 <= e {
		goto n
	}
	if d == 0 {
		B = e
		goto c
	}
	z = 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if A < -64 {
		d = d - z
		x = e
		y = A
		k = k + z
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, _consts[149])) = 25
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	l = -1
b:
	m.StepsLeft = b
	return l
d:
	c = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return -2
f:
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = l1
	j = f
	t = l2
	goto l
h:
	if l0 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return base.B2i32(h != 0)
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto p
i:
	p = n
	goto j
k:
	if l0 == 0 {
		l = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & 57343
	m.StepsLeft = b
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l0 != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return l2 - d
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto r
}
