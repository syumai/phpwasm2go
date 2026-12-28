package p68

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p62"
	"unsafe"
)

func Fn65(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, t, Q, aD, aE, aF, R, aG, aH, aI, aJ, A, S, aK, T, U int64
	var aL, c, V, W, X, l, aM, u, aN, aO, B, C, aP, aQ, Y, n int32
	var aR, h, k, aS, Z, o, aT, aa, ab, D, ac, aU, aV, aW, aX, aY int32
	var i, j, aZ, E, a0, a1, a2, a3, F, a4, a5, e, a6, a7, a8, a9 int32
	var ba, bb, p, ad, ae, bc, bd, be, G, bf, H, bg, q, r, v, bh int32
	var d, af, ag, w, I, ah, ai, bi, bj, bk, aj, bl, bm, bn, ak, bo int32
	var bp, bq, al, am, br, bs, bt, an, ao, J, ap, K, aq, bu, L, bv int32
	var ar, s, as, bw, bx, by, x, N, bz, at, O, bA, bB, f, g, bC int32
	var bD, au, av, bE, aw, ax, bF, y, bG, ay, bH, az, bI, bJ, P, aA int32
	var aB, aC, bK, bL, bM, bN int32
	_, _, _, _ = aI, aR, aT, bG
	z = 0
	aL = m.G0
	c = aL - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = z
	V = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	W = l0
	X = V
	t = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(W) {
		goto e
	}
	l = c + 48
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aO) <= uint32(aN) {
		C = 0
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn61(m, l, u+8)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		C = B
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aD = int64(uint64(Q) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(aD)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_wrap_i64(Q) & 7
	C = B
f:
	m.G0 = u + 16
	if C == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch aP - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	e = c + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch a6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = bb
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ad = p
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(ae) < uint32(ad) {
		goto q
	}
r:
	A = t
g:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = bd
	X = bc
	t = A
	goto i
s:
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	G = c - -64
	bf = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bf < 0 {
		goto t
	}
	H = G
u:
	bg = m.G0
	q = bg - 16
	m.G0 = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	v = c + 36
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	S = *(*int64)(unsafe.Add(a, _consts[3]))
	if base.B2i32(S == 0)|base.B2i32(t != S) != 0 {
		x = 1
		goto c
	}
	bh = m.G0
	d = bh - 192
	m.G0 = d
	af = -1
	ag = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 1 {
		goto w
	}
	ai = ag
x:
	if ai == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 4
z:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = ar
	s = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.G0 = d + 192
	as = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if as|base.B2i32(uint32(s) < 256) == ar {
		goto A
	}
	if as|base.B2i32(s == 4) != 1 {
		x = s
		goto c
	}
	by = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(by)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	x = s
c:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = N
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bz != 0 {
		goto B
	}
	at = x
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = at
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = O + N + 8
	bA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	Fn48(m, v, 46132176, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	f = c + 24
	m.StepsLeft = b - 1
	g = Fn57(m, c+12, v)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if au < 0 {
		goto F
	}
	av = au
G:
	if av != 0 {
		goto H
	}
I:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bI < 0 {
		goto J
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	T = base.I64_extend_i32_u(aA) | base.I64_extend_i32_u(P)<<32
M:
	U = T
N:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC != 0 {
		goto O
	}
P:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if bK < 0 {
		goto Q
	}
R:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(G)+11)))
	if bM < 0 {
		goto S
	}
T:
	m.G0 = c + 80
	m.StepsLeft = b
	return U
e:
	goto s
k:
	h = c + 36
	k = c + 48
	aS = m.G0
	Z = 16
	o = aS - Z
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	aT = Fn61(m, k, o+8)
	a = m.M
	b = m.StepsLeft
	aF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.I32_wrap_i64(aF)
	if uint32(aa) < uint32(ab+D) {
		goto U
	}
	m.StepsLeft = b - 1
	Fn48(m, h, ab, D)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + D
V:
	aY = m.G0
	i = aY - 32
	m.G0 = i
	j = c - -64
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aZ < 0 {
		goto W
	}
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	m.G0 = i + 32
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a4 < F {
		goto Y
	}
Z:
	A = t
	goto g
j:
	aQ = m.G0
	Y = 16
	n = aQ - Y
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	aR = Fn61(m, c+48, n+8)
	a = m.M
	b = m.StepsLeft
	aE = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + Y
	A = aE
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	ac = 9059171
	m.StepsLeft = b - 1
	aU = Fn23713(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn48(m, h, ac, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		goto V
	}
a:
	m.StepsLeft = b
	return 0
W:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if a0 < E {
		goto aa
	}
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	goto X
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn23726(m, a1)
	a = m.M
	b = m.StepsLeft
	goto ab
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn23726(m, a5)
	a = m.M
	b = m.StepsLeft
	goto Z
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	p = ba + 4
	goto b
n:
	m.StepsLeft = b - 1
	aJ = Fn55(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	p = a9 + base.I32_wrap_i64(aJ)
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	p = a8 + 8
	goto b
l:
	m.StepsLeft = b - 1
	aI = Fn55(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a7
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	goto r
t:
	H = be
	goto u
w:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	I = d + 16
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	ah = d + 12
	if 0|base.B2i32(ah == w) == w {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ai = w
	goto x
ac:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	goto ad
y:
	m.StepsLeft = b - 1
	bi = Fn23713(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3264(m, H, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	if bj != 0 {
		goto ae
	}
af:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bl == 46007436 {
		goto ag
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bo == 2 {
		goto ah
	}
	am = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = am
	m.StepsLeft = b - 1
	Fn519(m, ak, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto d
	}
h:
	m.StepsLeft = b - 1
	Fn1335(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs == 0 {
		goto z
	}
d:
	bt = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bt == 0 {
		goto aj
	}
	m.ExcPending = 1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 2
	goto af
ag:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bm | 256
	m.StepsLeft = b - 1
	Fn522(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	goto h
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bp == bq {
		goto ak
	}
	al = 4
al:
	am = al
	goto ai
ak:
	al = 2
	goto al
aj:
	an = int32(aK)
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	J = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = d + 12
	K = 0
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.B2i32(aq == K)|base.B2i32(ap == K) == K {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if L == 0 {
		goto ao
	}
	af = L
	ag = ao
	goto v
am:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if bu == ap {
		goto ap
	}
	L = 0
aq:
	goto an
ap:
	L = aq
	goto aq
ao:
	m.StepsLeft = b - 1
	Fn23505(m, J, ao)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bw = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bw)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	m.StepsLeft = b - 1
	Fn23493(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = s
	goto c
B:
	at = 3
	goto C
D:
	base.MemoryCopy(m, N+46132184, int32(54520800), O)
	goto E
F:
	av = bD
	goto G
H:
	m.StepsLeft = b - 1
	Fn62(m, f, 1, 2)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aw < 0 {
		goto ar
	}
	ax = aw
as:
	m.StepsLeft = b - 1
	Fn63(m, f, base.I64_extend_i32_u(ax))
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bG = base.B2i32(y < 0)
	if y < 0 {
		goto at
	}
	ay = g
au:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto av
	}
	az = y
aw:
	m.StepsLeft = b - 1
	Fn64(m, f, ay, az)
	a = m.M
	b = m.StepsLeft
	goto I
ar:
	ax = bE
	goto as
at:
	ay = bF
	goto au
av:
	az = bH
	goto aw
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn23726(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if P == 0 {
		T = 0
		goto M
	}
	m.StepsLeft = b - 1
	Fn23726(m, P)
	a = m.M
	b = m.StepsLeft
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	U = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn23726(m, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto P
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn23726(m, bL)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn23726(m, bN)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, H, bB, bC, ax, bD, q, i, bE, cP, d, I, J, j, ay, eO int32
	var cQ, az, bF, aA, eP, cR, aB, bG, aC, eQ, bH, aD, bI, aE, eR, cS int32
	var cT, r, s, ah, cU, eS, aF, bJ, eT, cV, cW, cX, cY, bK, cZ, bL int32
	var K, L, aG, c0, eU, c1, c2, c3, c4, c5, eV, f, N, k, aH, eW int32
	var c6, aI, bM, aJ, eX, c7, aK, bN, aL, eY, bO, aM, bP, aN, eZ, c8 int32
	var c9, t, u, ai, da, e0, aO, bQ, e1, db, dc, dd, de, bR, df, bS int32
	var O, P, aP, dg, e2, dh, di, Q, e3, bT, bU, bV, dj, dk, dl, bW int32
	var dm, bX, e4, aj, aQ, aR, bY, e5, dn, do, v, ak, e6, e7, e8, e9 int32
	var dp, aS, dq, bZ, dr, aT, fa, fb, ds, b0, fc, dt, aU, fd, w, du int32
	var c, R, S, l, aV, fe, dv, aW, b1, aX, ff, dw, aY, b2, aZ, fg int32
	var b3, a0, b4, a1, fh, dx, dy, x, y, al, dz, fi, a2, b5, fj, dA int32
	var dB, dC, dD, b6, dE, b7, T, U, a3, dF, fk, dG, dH, dI, dJ, dK int32
	var fl, g, V, n, a4, fm, dL, a5, b8, a6, fn, dM, a7, b9, a8, fo int32
	var ca, a9, cb, ba, fp, dN, dO, z, A, am, dP, fq, bb, cc, fr, dQ int32
	var dR, dS, dT, cd, dU, ce, W, X, bc, dV, fs, dW, dX, Y, ft, cf int32
	var cg, ch, dY, dZ, d0, ci, d1, cj, fu, an, bd, be, ck, fv, d2, d3 int32
	var B, ao, fw, fx, fy, fz, d4, bf, cl, cm, d5, fA, cn, d6, fB, co int32
	var cp, cq, d7, d8, d9, cr, ea, cs, fC, ap, fD, eb, fE, fF, fG, fH int32
	var aq, e, Z, o, bg, fI, ec, bh, ct, bi, fJ, ed, bj, cu, bk, fK int32
	var cv, bl, cw, bm, fL, ee, ef, C, D, ar, eg, fM, bn, cx, fN, eh int32
	var ei, ej, ek, cy, el, cz, aa, ab, bo, em, fO, en, eo, ep, eq, er int32
	var fP, h, ac, p, bp, fQ, es, bq, cA, br, fR, et, bs, cB, bt, fS int32
	var cC, bu, cD, bv, fT, eu, ev, E, F, as, ew, fU, bw, cE, fV, ex int32
	var ey, ez, eA, cF, eB, cG, ad, ae, bx, eC, fW, eD, eE, af, fX, cH int32
	var cI, cJ, eF, eG, eH, cK, eI, cL, fY, at, by, bz, cM, fZ, eJ, eK int32
	var G, au, f0, f1, f2, f3, eL, bA, cN, av, aw, f4, eM, f5, cO, f6 int32
	var f7, f8, eN int32
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(ag) {
		goto O
	}
	if uint32(ag) < uint32(l2) {
		goto g
	}
	co = 0
	if ag == co {
		cs = co
		goto x
	}
	cp = l0 + 16
	cq = l1
	d7 = ag
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if d8 == d9 {
		goto Q
	}
	cs = d8 - d9
x:
	if cs != 0 {
		goto g
	}
	fC = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fC + 1
	if 2 <= uint32(l4) {
		goto R
	}
	if l4 == 0 {
		goto S
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	fH = *(*int32)(unsafe.Add(b, uint32(fG<<2)+uint32(_consts[11])))
	eN = fH
T:
	m.StepsLeft = a
	return eN
y:
	m.StepsLeft = a
	return l0
g:
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f7&64 != 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f8 + 1
	goto y
U:
	aq = 0
	e = q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bA = e
		goto r
	case 1:
		goto W
	default:
	}
	eq = i - e
	if uint32(eq) < uint32(l2) {
		goto h
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == er)&base.B2i32(1023 < uint32(eq)) == er {
		goto X
	}
	fY = m.G0
	at = fY - 1024
	m.G0 = at
	if uint32(i-e) <= uint32(l2-1) {
		goto s
	}
	by = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if by == 1024 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(by+at))) = l2 + 1
	by = by + 4
	goto Y
O:
	H = l2 - 2
	bB = 1
	bC = l1 + bB
	ax = l2 - bB
	bD = l1 + ax
	q = l0 + 16
	i = ag + q
	bE = i - l2
	cP = bE + bB
	if l2 == l4 {
		goto U
	}
	d = q
	I = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		aS = d
		goto t
	case 1:
		goto ab
	default:
	}
	c4 = i - d
	if uint32(c4) < uint32(l2) {
		goto i
	}
	c5 = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == c5)&base.B2i32(1023 < uint32(c4)) == c5 {
		goto ac
	}
	e4 = m.G0
	aj = e4 - 1024
	m.G0 = aj
	if uint32(i-d) <= uint32(l2-1) {
		goto u
	}
	aQ = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aQ == 1024 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(aQ+aj))) = l2 + 1
	aQ = aQ + 4
	goto ad
af:
	if I == 0 {
		goto g
	}
	bZ = l4 - l2
	if uint32(l2) < uint32(l4) {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ds = fb + bZ*I
	m.StepsLeft = a - 1
	b0 = Fn5030(m, ds&-8+24)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b0))) = 94489280513
	dt = ds
	aU = b0
ah:
	*(*int32)(unsafe.Add(b, uint32(aU)+12)) = dt
	fd = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = q + fd
	du = w + (0 - l2)
	c = q
	R = aU + 16
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bf = c
		goto v
	case 1:
		goto aj
	default:
	}
	dJ = w - c
	if uint32(dJ) < uint32(l2) {
		goto k
	}
	dK = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == dK)&base.B2i32(1023 < uint32(dJ)) == dK {
		goto ak
	}
	fu = m.G0
	an = fu - 1024
	m.G0 = an
	if uint32(w-c) <= uint32(l2-1) {
		goto w
	}
	bd = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bd == 1024 {
		goto am
	}
	*(*int32)(unsafe.Add(b, uint32(bd+an))) = l2 + 1
	bd = bd + 4
	goto al
i:
	goto af
z:
	d = l2 + dq
	I = I + 1
	goto aa
t:
	if aS == 0 {
		goto i
	}
	dq = aS
	goto z
ab:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	j = i - d
	ay = 0
	if base.B2i32(d&3 == ay)|base.B2i32(j == ay) == ay {
		goto an
	}
	r = d
	s = j
	ah = base.B2i32(j != ay)
l:
	if ah == 0 {
		goto A
	}
	cU = J & 255
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(cU == eS)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	cZ = r
	bL = s
ap:
	if bL == 0 {
		goto A
	}
	K = cZ
	L = bL
a:
	aG = K
	c0 = L
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if J&255 == eU {
		goto ar
	}
	c1 = 1
	c2 = c0 - c1
	if c2 != 0 {
		aG = aG + c1
		c0 = c2
		goto aq
	}
A:
	c3 = 0
as:
	aS = c3
	goto t
an:
	eO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eO == J&255 {
		goto at
	}
	cQ = 1
	az = j - cQ
	bF = 0
	aA = d + cQ
	if base.B2i32(aA&3 == bF)|base.B2i32(az == bF) != 0 {
		r = aA
		s = az
		ah = base.B2i32(az != bF)
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if eP == J&255 {
		K = aA
		L = az
		goto a
	}
	cR = 2
	aB = j - cR
	bG = 0
	aC = d + cR
	if base.B2i32(aC&3 == bG)|base.B2i32(aB == bG) != 0 {
		r = aC
		s = aB
		ah = base.B2i32(aB != bG)
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if eQ == J&255 {
		K = aC
		L = aB
		goto a
	}
	bH = 3
	aD = j - bH
	bI = 0
	aE = d + bH
	if base.B2i32(aE&bH == bI)|base.B2i32(aD == bI) != 0 {
		r = aE
		s = aD
		ah = base.B2i32(aD != bI)
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eR == J&255 {
		K = aE
		L = aD
		goto a
	}
	cS = 4
	cT = j - cS
	r = d + cS
	s = cT
	ah = base.B2i32(cT != 0)
	goto l
at:
	K = d
	L = j
	goto a
ao:
	aF = r
	bJ = s
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eT = *(*int32)(unsafe.Add(b, uint32(aF)))
	cV = eT ^ cU*16843009
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		K = aF
		L = bJ
		goto a
	}
	cX = 4
	cY = aF + cX
	bK = bJ - cX
	if 3 < uint32(bK) {
		aF = cY
		bJ = bK
		goto au
	}
	cZ = cY
	bL = bK
	goto ap
ar:
	c3 = aG
	goto as
ac:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	f = d
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(f) {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	k = cP - f
	aH = 0
	if base.B2i32(f&3 == aH)|base.B2i32(k == aH) == aH {
		goto aw
	}
	t = f
	u = k
	ai = base.B2i32(k != aH)
m:
	if ai == 0 {
		goto B
	}
	da = N & 255
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(da == e0)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	df = t
	bS = u
ay:
	if bS == 0 {
		goto B
	}
	O = df
	P = bS
b:
	aP = O
	dg = P
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if N&255 == e2 {
		goto aA
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aP = aP + dh
		dg = di
		goto az
	}
B:
	Q = 0
aB:
	if Q == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+ax))))
	if e3 == eV {
		goto aC
	}
aD:
	f = Q + 1
	goto av
aw:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eW == N&255 {
		goto aE
	}
	c6 = 1
	aI = k - c6
	bM = 0
	aJ = f + c6
	if base.B2i32(aJ&3 == bM)|base.B2i32(aI == bM) != 0 {
		t = aJ
		u = aI
		ai = base.B2i32(aI != bM)
		goto m
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eX == N&255 {
		O = aJ
		P = aI
		goto b
	}
	c7 = 2
	aK = k - c7
	bN = 0
	aL = f + c7
	if base.B2i32(aL&3 == bN)|base.B2i32(aK == bN) != 0 {
		t = aL
		u = aK
		ai = base.B2i32(aK != bN)
		goto m
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if eY == N&255 {
		O = aL
		P = aK
		goto b
	}
	bO = 3
	aM = k - bO
	bP = 0
	aN = f + bO
	if base.B2i32(aN&bO == bP)|base.B2i32(aM == bP) != 0 {
		t = aN
		u = aM
		ai = base.B2i32(aM != bP)
		goto m
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eZ == N&255 {
		O = aN
		P = aM
		goto b
	}
	c8 = 4
	c9 = k - c8
	t = f + c8
	u = c9
	ai = base.B2i32(c9 != 0)
	goto m
aE:
	O = f
	P = k
	goto b
ax:
	aO = t
	bQ = u
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(aO)))
	db = e1 ^ da*16843009
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		O = aO
		P = bQ
		goto b
	}
	dd = 4
	de = aO + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aO = de
		bQ = bR
		goto aF
	}
	df = de
	bS = bR
	goto ay
aA:
	Q = aP
	goto aB
aC:
	bT = 0
	if H == bT {
		bX = bT
		goto C
	}
	bU = bC
	bV = Q + 1
	dj = H
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bU))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	if dk == dl {
		goto aH
	}
	bX = dk - dl
C:
	if bX == 0 {
		dq = Q
		goto z
	}
	goto aD
aH:
	bW = 1
	dm = dj - bW
	if dm != 0 {
		bU = bU + bW
		bV = bV + bW
		dj = dm
		goto aG
	}
	bX = bT
	goto C
aI:
	aS = dp
	goto t
D:
	m.G0 = aj + 1024
	goto aI
u:
	dp = 0
	goto D
ae:
	aR = l2
	bY = l1
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR != 0 {
		goto aK
	}
	do = i - l2
	v = d
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(do) < uint32(v) {
		goto u
	}
	ak = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ak {
		dp = v
		goto D
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ak))))
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(v+ak))))
	if e6 == e7 {
		ak = ak + 1
		goto aM
	}
	if v == do {
		goto u
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(v+l2))))
	e9 = *(*int32)(unsafe.Add(b, uint32(aj+e8<<2)))
	v = v + e9
	goto aL
aK:
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	*(*int32)(unsafe.Add(b, uint32(aj+e5<<2))) = aR
	dn = 1
	aR = aR - dn
	bY = bY + dn
	goto aJ
ag:
	dr = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aT = Fn5044(m, I, bZ, dr&-8+24)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto j
	}
	if aT == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(b, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aT))) = 94489280513
	dt = dr + bZ*I
	aU = aT
	goto ah
j:
	m.StepsLeft = a
	return 0
aN:
	m.StepsLeft = a
	return 0
aO:
	if uint32(c) < uint32(w) {
		goto aP
	}
	d6 = R
aQ:
	fB = 0
	*(*uint8)(unsafe.Add(b, uint32(d6))) = uint8(fB)
	m.StepsLeft = a
	return aU
k:
	goto aO
E:
	cm = cl - c
	if cm != 0 {
		goto aR
	}
aS:
	d5 = cm + R
	if l4 != 0 {
		goto aT
	}
aU:
	fA = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fA + 1
	c = l2 + cl
	R = d5 + l4
	goto ai
v:
	if bf == 0 {
		goto k
	}
	cl = bf
	goto E
aj:
	S = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	l = w - c
	aV = 0
	if base.B2i32(c&3 == aV)|base.B2i32(l == aV) == aV {
		goto aV
	}
	x = c
	y = l
	al = base.B2i32(l != aV)
n:
	if al == 0 {
		goto F
	}
	dz = S & 255
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if base.B2i32(dz == fi)|base.B2i32(uint32(y) < 4) == 0 {
		goto aW
	}
	dE = x
	b7 = y
aX:
	if b7 == 0 {
		goto F
	}
	T = dE
	U = b7
c:
	a3 = T
	dF = U
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if S&255 == fk {
		goto aZ
	}
	dG = 1
	dH = dF - dG
	if dH != 0 {
		a3 = a3 + dG
		dF = dH
		goto aY
	}
F:
	dI = 0
a0:
	bf = dI
	goto v
aV:
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fe == S&255 {
		goto a1
	}
	dv = 1
	aW = l - dv
	b1 = 0
	aX = c + dv
	if base.B2i32(aX&3 == b1)|base.B2i32(aW == b1) != 0 {
		x = aX
		y = aW
		al = base.B2i32(aW != b1)
		goto n
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if ff == S&255 {
		T = aX
		U = aW
		goto c
	}
	dw = 2
	aY = l - dw
	b2 = 0
	aZ = c + dw
	if base.B2i32(aZ&3 == b2)|base.B2i32(aY == b2) != 0 {
		x = aZ
		y = aY
		al = base.B2i32(aY != b2)
		goto n
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if fg == S&255 {
		T = aZ
		U = aY
		goto c
	}
	b3 = 3
	a0 = l - b3
	b4 = 0
	a1 = c + b3
	if base.B2i32(a1&b3 == b4)|base.B2i32(a0 == b4) != 0 {
		x = a1
		y = a0
		al = base.B2i32(a0 != b4)
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if fh == S&255 {
		T = a1
		U = a0
		goto c
	}
	dx = 4
	dy = l - dx
	x = c + dx
	y = dy
	al = base.B2i32(dy != 0)
	goto n
a1:
	T = c
	U = l
	goto c
aW:
	a2 = x
	b5 = y
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = *(*int32)(unsafe.Add(b, uint32(a2)))
	dA = fj ^ dz*16843009
	dB = -2139062144
	if (16843008-dA|dA)&dB != dB {
		T = a2
		U = b5
		goto c
	}
	dC = 4
	dD = a2 + dC
	b6 = b5 - dC
	if 3 < uint32(b6) {
		a2 = dD
		b5 = b6
		goto a2
	}
	dE = dD
	b7 = b6
	goto aX
aZ:
	dI = a3
	goto a0
ak:
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	g = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(du) < uint32(g) {
		goto k
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	n = du + 1 - g
	a4 = 0
	if base.B2i32(g&3 == a4)|base.B2i32(n == a4) == a4 {
		goto a4
	}
	z = g
	A = n
	am = base.B2i32(n != a4)
o:
	if am == 0 {
		goto G
	}
	dP = V & 255
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(dP == fq)|base.B2i32(uint32(A) < 4) == 0 {
		goto a5
	}
	dU = z
	ce = A
a6:
	if ce == 0 {
		goto G
	}
	W = dU
	X = ce
d:
	bc = W
	dV = X
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if V&255 == fs {
		goto a8
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		bc = bc + dW
		dV = dX
		goto a7
	}
G:
	Y = 0
a9:
	if Y == 0 {
		goto k
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(Y+ax))))
	if ft == fl {
		goto ba
	}
bb:
	g = Y + 1
	goto a3
a4:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fm == V&255 {
		goto bc
	}
	dL = 1
	a5 = n - dL
	b8 = 0
	a6 = g + dL
	if base.B2i32(a6&3 == b8)|base.B2i32(a5 == b8) != 0 {
		z = a6
		A = a5
		am = base.B2i32(a5 != b8)
		goto o
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fn == V&255 {
		W = a6
		X = a5
		goto d
	}
	dM = 2
	a7 = n - dM
	b9 = 0
	a8 = g + dM
	if base.B2i32(a8&3 == b9)|base.B2i32(a7 == b9) != 0 {
		z = a8
		A = a7
		am = base.B2i32(a7 != b9)
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if fo == V&255 {
		W = a8
		X = a7
		goto d
	}
	ca = 3
	a9 = n - ca
	cb = 0
	ba = g + ca
	if base.B2i32(ba&ca == cb)|base.B2i32(a9 == cb) != 0 {
		z = ba
		A = a9
		am = base.B2i32(a9 != cb)
		goto o
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if fp == V&255 {
		W = ba
		X = a9
		goto d
	}
	dN = 4
	dO = n - dN
	z = g + dN
	A = dO
	am = base.B2i32(dO != 0)
	goto o
bc:
	W = g
	X = n
	goto d
a5:
	bb = z
	cc = A
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(bb)))
	dQ = fr ^ dP*16843009
	dR = -2139062144
	if (16843008-dQ|dQ)&dR != dR {
		W = bb
		X = cc
		goto d
	}
	dS = 4
	dT = bb + dS
	cd = cc - dS
	if 3 < uint32(cd) {
		bb = dT
		cc = cd
		goto bd
	}
	dU = dT
	ce = cd
	goto a6
a8:
	Y = bc
	goto a9
ba:
	cf = 0
	if H == cf {
		cj = cf
		goto H
	}
	cg = bC
	ch = Y + 1
	dY = H
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if dZ == d0 {
		goto bf
	}
	cj = dZ - d0
H:
	if cj == 0 {
		cl = Y
		goto E
	}
	goto bb
bf:
	ci = 1
	d1 = dY - ci
	if d1 != 0 {
		cg = cg + ci
		ch = ch + ci
		dY = d1
		goto be
	}
	cj = cf
	goto H
bg:
	bf = d4
	goto v
I:
	m.G0 = an + 1024
	goto bg
w:
	d4 = 0
	goto I
am:
	be = l2
	ck = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 0 {
		goto bi
	}
	d3 = w - l2
	B = c
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d3) < uint32(B) {
		goto w
	}
	ao = 0
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ao {
		d4 = B
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ao))))
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(B+ao))))
	if fw == fx {
		ao = ao + 1
		goto bk
	}
	if B == d3 {
		goto w
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(B+l2))))
	fz = *(*int32)(unsafe.Add(b, uint32(an+fy<<2)))
	B = B + fz
	goto bj
bi:
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	*(*int32)(unsafe.Add(b, uint32(an+fv<<2))) = be
	d2 = 1
	be = be - d2
	ck = ck + d2
	goto bh
aR:
	base.MemoryCopy(m, R, c, cm)
	goto aS
aT:
	base.MemoryCopy(m, d5, l3, l4)
	goto aU
aP:
	cn = w - c
	if cn != 0 {
		goto bl
	}
bm:
	d6 = cn + R
	goto aQ
bl:
	base.MemoryCopy(m, R, c, cn)
	goto bm
Q:
	cr = 1
	ea = d7 - cr
	if ea != 0 {
		cp = cp + cr
		cq = cq + cr
		d7 = ea
		goto P
	}
	cs = co
	goto x
R:
	m.StepsLeft = a - 1
	ap = Fn5033(m, l4, 1, 24)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(ap)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ap))) = 94489280513
	eb = ap + 16
	if l4 != 0 {
		goto bn
	}
bo:
	fE = 0
	*(*uint8)(unsafe.Add(b, uint32(eb+l4))) = uint8(fE)
	m.StepsLeft = a
	return ap
bn:
	base.MemoryCopy(m, eb, l3, l4)
	goto bo
S:
	fF = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a
	return fF
bp:
	if aq != 0 {
		eN = aq
		goto T
	}
	goto g
h:
	goto bp
J:
	if aq == 0 {
		goto bq
	}
	cO = aq
br:
	if l2 != 0 {
		goto bs
	}
bt:
	f6 = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = f6 + 1
	aq = cO
	e = l2 + cN
	goto V
r:
	if bA == 0 {
		goto h
	}
	cN = bA
	goto J
W:
	Z = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	o = i - e
	bg = 0
	if base.B2i32(e&3 == bg)|base.B2i32(o == bg) == bg {
		goto bu
	}
	C = e
	D = o
	ar = base.B2i32(o != bg)
p:
	if ar == 0 {
		goto K
	}
	eg = Z & 255
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if base.B2i32(eg == fM)|base.B2i32(uint32(D) < 4) == 0 {
		goto bv
	}
	el = C
	cz = D
bw:
	if cz == 0 {
		goto K
	}
	aa = el
	ab = cz
e:
	bo = aa
	em = ab
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if Z&255 == fO {
		goto by
	}
	en = 1
	eo = em - en
	if eo != 0 {
		bo = bo + en
		em = eo
		goto bx
	}
K:
	ep = 0
bz:
	bA = ep
	goto r
bu:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fI == Z&255 {
		goto bA
	}
	ec = 1
	bh = o - ec
	ct = 0
	bi = e + ec
	if base.B2i32(bi&3 == ct)|base.B2i32(bh == ct) != 0 {
		C = bi
		D = bh
		ar = base.B2i32(bh != ct)
		goto p
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if fJ == Z&255 {
		aa = bi
		ab = bh
		goto e
	}
	ed = 2
	bj = o - ed
	cu = 0
	bk = e + ed
	if base.B2i32(bk&3 == cu)|base.B2i32(bj == cu) != 0 {
		C = bk
		D = bj
		ar = base.B2i32(bj != cu)
		goto p
	}
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if fK == Z&255 {
		aa = bk
		ab = bj
		goto e
	}
	cv = 3
	bl = o - cv
	cw = 0
	bm = e + cv
	if base.B2i32(bm&cv == cw)|base.B2i32(bl == cw) != 0 {
		C = bm
		D = bl
		ar = base.B2i32(bl != cw)
		goto p
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if fL == Z&255 {
		aa = bm
		ab = bl
		goto e
	}
	ee = 4
	ef = o - ee
	C = e + ee
	D = ef
	ar = base.B2i32(ef != 0)
	goto p
bA:
	aa = e
	ab = o
	goto e
bv:
	bn = C
	cx = D
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = *(*int32)(unsafe.Add(b, uint32(bn)))
	eh = fN ^ eg*16843009
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		aa = bn
		ab = cx
		goto e
	}
	ej = 4
	ek = bn + ej
	cy = cx - ej
	if 3 < uint32(cy) {
		bn = ek
		cx = cy
		goto bB
	}
	el = ek
	cz = cy
	goto bw
by:
	ep = bo
	goto bz
X:
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	h = e
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(h) {
		goto h
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	p = cP - h
	bp = 0
	if base.B2i32(h&3 == bp)|base.B2i32(p == bp) == bp {
		goto bD
	}
	E = h
	F = p
	as = base.B2i32(p != bp)
q:
	if as == 0 {
		goto L
	}
	ew = ac & 255
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ew == fU)|base.B2i32(uint32(F) < 4) == 0 {
		goto bE
	}
	eB = E
	cG = F
bF:
	if cG == 0 {
		goto L
	}
	ad = eB
	ae = cG
f:
	bx = ad
	eC = ae
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if ac&255 == fW {
		goto bH
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		bx = bx + eD
		eC = eE
		goto bG
	}
L:
	af = 0
bI:
	if af == 0 {
		goto h
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(af+ax))))
	if fX == fP {
		goto bJ
	}
bK:
	h = af + 1
	goto bC
bD:
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if fQ == ac&255 {
		goto bL
	}
	es = 1
	bq = p - es
	cA = 0
	br = h + es
	if base.B2i32(br&3 == cA)|base.B2i32(bq == cA) != 0 {
		E = br
		F = bq
		as = base.B2i32(bq != cA)
		goto q
	}
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fR == ac&255 {
		ad = br
		ae = bq
		goto f
	}
	et = 2
	bs = p - et
	cB = 0
	bt = h + et
	if base.B2i32(bt&3 == cB)|base.B2i32(bs == cB) != 0 {
		E = bt
		F = bs
		as = base.B2i32(bs != cB)
		goto q
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if fS == ac&255 {
		ad = bt
		ae = bs
		goto f
	}
	cC = 3
	bu = p - cC
	cD = 0
	bv = h + cC
	if base.B2i32(bv&cC == cD)|base.B2i32(bu == cD) != 0 {
		E = bv
		F = bu
		as = base.B2i32(bu != cD)
		goto q
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if fT == ac&255 {
		ad = bv
		ae = bu
		goto f
	}
	eu = 4
	ev = p - eu
	E = h + eu
	F = ev
	as = base.B2i32(ev != 0)
	goto q
bL:
	ad = h
	ae = p
	goto f
bE:
	bw = E
	cE = F
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fV = *(*int32)(unsafe.Add(b, uint32(bw)))
	ex = fV ^ ew*16843009
	ey = -2139062144
	if (16843008-ex|ex)&ey != ey {
		ad = bw
		ae = cE
		goto f
	}
	ez = 4
	eA = bw + ez
	cF = cE - ez
	if 3 < uint32(cF) {
		bw = eA
		cE = cF
		goto bM
	}
	eB = eA
	cG = cF
	goto bF
bH:
	af = bx
	goto bI
bJ:
	cH = 0
	if H == cH {
		cL = cH
		goto M
	}
	cI = bC
	cJ = af + 1
	eF = H
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eG == eH {
		goto bO
	}
	cL = eG - eH
M:
	if cL == 0 {
		cN = af
		goto J
	}
	goto bK
bO:
	cK = 1
	eI = eF - cK
	if eI != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eF = eI
		goto bN
	}
	cL = cH
	goto M
bP:
	bA = eL
	goto r
N:
	m.G0 = at + 1024
	goto bP
s:
	eL = 0
	goto N
Z:
	bz = l2
	cM = l1
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bz != 0 {
		goto bR
	}
	eK = i - l2
	G = e
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eK) < uint32(G) {
		goto s
	}
	au = 0
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == au {
		eL = G
		goto N
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+au))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(G+au))))
	if f0 == f1 {
		au = au + 1
		goto bT
	}
	if G == eK {
		goto s
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+l2))))
	f3 = *(*int32)(unsafe.Add(b, uint32(at+f2<<2)))
	G = G + f3
	goto bS
bR:
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(at+fZ<<2))) = bz
	eJ = 1
	bz = bz - eJ
	cM = cM + eJ
	goto bQ
bq:
	av = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aw = Fn5030(m, av&-8+24)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(aw)+12)) = av
	*(*int32)(unsafe.Add(b, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aw))) = 94489280513
	eM = aw + 16
	if av != 0 {
		goto bU
	}
bV:
	f5 = 0
	*(*uint8)(unsafe.Add(b, uint32(eM+av))) = uint8(f5)
	cO = aw
	goto br
bU:
	base.MemoryCopy(m, eM, q, av)
	goto bV
bs:
	base.MemoryCopy(m, cO+(cN-q)+16, l3, l2)
	goto bt
}
func Fn1829(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, c, N, aT, A, B, aU, O, aV, aW, ae, aX, aY, aZ, a0 int32
	var P, af, a1, a2, ag, ah, ai, a3, a4, aj, a5, ak, al, am, a6, p int32
	var a7, an, Q, ao, k, R, C, ap, aq, S, D, E, T, U, ar, a8 int32
	var F, d, l, as, q, a9, at, au, G, V, H, ba, av, aw, ax, I int32
	var W, J, bb, ay, az, X, e, K, bc, bd, Y, aA, be, bf, bg, bh int32
	var bi, bj, bk, f, bl, bm, r, aB, Z, bn, aC, bo, aD, aE, aF, s int32
	var aa, aG, bp, g, bq, aH, h, t, i, br, aI, aJ, bs, n, ab, bt int32
	var bu, bv, aK, aL, aM, u, ac, L, bw, bx, by, o, bz, bA, bB, v int32
	var aN, ad, bC, aO, bD, aP, aQ, aR, bE, bF, w, x, y, z, bG int32
	var bH int64
	j = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto n
	}
	A = l0 + 48
	B = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 7 {
		goto o
	}
	O = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto p
	}
	ae = 2
	m.StepsLeft = b - 1
	aX = Fn715(m, O, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	w = O
	x = j
	y = ae
	z = B
c:
	m.StepsLeft = b - 1
	Fn691(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn690(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if N == 2 {
		goto q
	}
	P = l0 + 80
	af = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - af {
	case 0:
		ag = af
		ah = j
		goto h
	default:
	case 3:
		goto r
	}
	ai = 3
	m.StepsLeft = b - 1
	a3 = Fn715(m, P, c+8, ai)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	aj = 0
t:
	if N != 4 {
		p = 0
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a5 - 2 {
	case 0:
		goto u
	case 1:
		p = 1
		goto d
	default:
	}
	ak = 4
	al = l0 + 96
	m.StepsLeft = b - 1
	am = Fn712(m, al, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am == 2 {
		w = al
		x = 2
		y = ak
		z = B
		goto c
	}
	p = base.B2i32(am != 0)
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if aj == 0 {
		k = an
		R = p
		goto v
	}
	Q = an
	ao = p
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	k = Q
	R = ao
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto A
	}
	if uint32(E+D) <= uint32(k) {
		U = E
		goto B
	}
	T = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	U = T
B:
	if U <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn4559(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(F)+20))
	as = *(*int32)(unsafe.Add(a, uint32(F)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if a9&4 != 0 {
		goto E
	}
	if as == l {
		goto F
	}
	ax = l * 24
	I = d
	W = ax
	J = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		X = d + ax
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if bb != 0 {
		goto H
	}
	ay = J
I:
	az = 24
	I = I + az
	W = W - az
	J = ay
	goto G
p:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto g
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	Q = a0
	ao = 0
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aj = ag
	goto t
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	ag = 0
	ah = a2
	goto h
s:
	w = P
	x = 1
	y = ai
	z = B
	goto c
u:
	p = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	goto b
y:
	ap = k + C
	aq = 0
	if aq < ap {
		goto J
	}
	S = aq
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	D = S
	goto z
J:
	S = ap
	goto K
A:
	T = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	goto b
f:
	aa = 0
	aG = d + l<<4
	if R&(base.B2i32(q != aa)|at) == aa {
		goto L
	}
	u = s
	ac = (s - d) >> 4
	L = aa
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aG {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bw != 0 {
		goto N
	}
	aR = L
O:
	u = u + 16
	ac = ac + 1
	L = aR
	goto M
E:
	at = base.B2i32(as != l)
	if at == 0 {
		goto P
	}
	au = l << 4
	G = d
	V = au
	H = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		s = d + au
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if ba != 0 {
		goto R
	}
	av = H
S:
	aw = 16
	G = G + aw
	V = V - aw
	H = av
	goto Q
P:
	s = d + q<<4
	goto f
R:
	if !(q <= H) {
		av = H + 1
		goto S
	}
	s = G
	goto f
e:
	e = X
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+l*24 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bc != 0 {
		goto U
	}
	aF = K
V:
	e = e + 24
	K = aF
	goto T
F:
	X = d + q*24
	goto e
H:
	if !(q <= J) {
		ay = J + 1
		goto I
	}
	X = I
	goto e
U:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= K {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aA != 0 {
		goto W
	}
	if R != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bj = Fn4603(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bl == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(bm != 10)|base.B2i32(aB != 1) == 0 {
		goto Y
	}
	aD = aB
	aE = r
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
j:
	aF = K + 1
	goto V
W:
	m.StepsLeft = b - 1
	be = Fn4590(m, Y, aA, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto i
X:
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bh = Fn4601(m, Y, bg, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto i
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if aC&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aD = bo
	aE = Z
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF + (i - bE)
	goto b
L:
	m.StepsLeft = b - 1
	Fn4565(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = s
	t = bq + aH<<4
	i = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aG {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(br) <= uint32(i) {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aI != 0 {
		goto ab
	}
	aL = t
	aM = i
ac:
	h = h + 16
	t = aL
	i = aM
	goto aa
ab:
	if aI != 10 {
		n = h
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs != 1 {
		n = h
		goto l
	}
	n = aJ + 8
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bt != 0 {
		goto ad
	}
	aK = ab
ae:
	bH = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = t + 16
	aM = i + 1
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = bv
	goto ae
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= L {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn4601(m, by, ac, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bB != 10)|base.B2i32(aN != 1) == 0 {
		goto af
	}
	aP = aN
	aQ = v
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
m:
	aR = L + 1
	goto O
af:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if aO&65280 == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = bD
	aQ = ad
	goto ag
}
func Fn1836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, e, C, Y, aI, Z, D, aa, aJ, r, aK, ab, ac, ad, aL int32
	var ae, s, c, f, t, aM, aN, af, ag, E, d, ah, u, aO, aP, aQ int32
	var ai, i, aj, ak, v, aR, aS, aT, aU, p, q, aV, aW, F, aX, al int32
	var G, H, I, am, an, ao, J, ap, K, aY, aZ, a0, a1, a2, a3, a4 int32
	var L, a5, a6, a7, aq, a8, a9, g, ba, N, ar, as, bb, bc, bd, w int32
	var x, O, be, bf, n, o, y, at, P, z, bg, bh, bi, j, au, av int32
	var aw, bj, bk, bl, Q, ax, ay, A, bm, bn, R, h, az, B, bo, bp int32
	var bq, aA, k, aB, aC, S, aD, br, aE, aF, aG, bs, bt, bu, bv, bw int32
	var T, bx, by, bz, U, V, W, X, bA int32
	var bB, bC, bD, bE float64
	_, _ = a6, by
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto p
	}
	D = l0 + 48
	aa = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto q
	}
	if C == 1 {
		ae = l
		goto i
	}
	r = l0 - -64
	if C != 3 {
		s = l
		c = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aK - 2 {
	case 0:
		ae = r
		goto i
	case 1:
		s = 1
		c = r
		goto e
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn712(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ad == 2 {
		U = ac
		V = 2
		W = ab
		X = aa
		goto f
	}
	s = base.B2i32(ad != 0)
	c = r
e:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn4559(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	m.StepsLeft = b - 1
	Fn4565(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = 4
	as = ba + N<<(uint(ar)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&ar == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto j
	}
	w = as
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 4
	w = w + 16
	x = x + 1
	goto t
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn691(m, X, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn690(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		Z = 0
		U = Z
		V = Z
		W = l
		X = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
q:
	U = D
	V = 6
	W = 1
	X = aa
	goto f
i:
	s = 0
	c = ae
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	goto d
v:
	R = af
	h = ag
	az = l
	B = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = bq
	k = bp
	aB = B
	aC = h + 24
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 0 {
		goto g
	}
	if S == 10 {
		goto z
	}
	aE = h
	aF = S
A:
	aG = aF & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != bs {
		goto g
	}
	if 4 <= uint32(aG) {
		goto B
	}
C:
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	T = 4
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	by = Fn4603(m, bx, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	R = R - 1
	h = aC
	az = k
	B = aB
	goto w
s:
	m.StepsLeft = b - 1
	aM = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto v
	}
	E = af
	d = ag
	ah = l
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aO&4 != 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aQ
	i = aP
	aj = u
	ak = d + 24
G:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aR - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn4754(m, c, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
b:
	E = E - 1
	d = ak
	ah = i
	u = aj
	goto E
F:
	ai = u
	i = ah
	aj = u + 1
	ak = d + 16
	goto G
c:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	L = 4
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a6 = Fn4603(m, a5, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
L:
	bE = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(bE, base.F64_convert_i32_s(a2)) != 0 {
		goto b
	}
	goto c
J:
	if v != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if aV <= 57 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F != aX {
		goto b
	}
	al = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = p + al
	I = q + al
	am = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto P
	}
	K = an - ao
m:
	if K == 0 {
		goto c
	}
	goto b
I:
	switch v - 4 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto h
	}
H:
	switch v - 4 {
	case 0:
	case 1:
		goto L
	default:
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == aT {
		goto c
	}
	goto b
Q:
	bD = *(*float64)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bD, base.F64_convert_i32_s(aU)) != 0 {
		goto c
	}
	goto b
R:
	bB = *(*float64)(unsafe.Add(a, uint32(c)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bB, bC) != 0 {
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	aY = Fn4785(m, p, q)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	goto b
M:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if aW < 58 {
		goto S
	}
	goto N
P:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto O
	}
	K = G
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a3&64 != 0 {
		L = 6
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	L = 262
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + (A - bm)
	goto d
u:
	A = N + t
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	n = as
	o = bf
	y = N
	at = 0
	P = be
	z = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		A = y
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = bh
	au = z
	av = bi
	aw = o + 24
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj != 0 {
		goto W
	}
	ax = n
	ay = y
X:
	n = ax
	o = aw
	y = ay
	at = j
	P = P - 1
	z = au
	goto T
U:
	j = at
	au = z + 1
	av = z
	aw = o + 16
	goto V
W:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	Q = 4
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ax = n + 16
	ay = y + 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bk&64 != 0 {
		Q = 6
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
	Q = 262
	goto o
x:
	aA = B
	k = az
	aB = B + 1
	aC = h + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
	goto A
B:
	m.StepsLeft = b - 1
	bt = Fn4760(m, c, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto g
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bv&64 != 0 {
		T = 6
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	T = 262
	goto k
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, j, Z, C, aa, ab, D, l, ac, ad, c, v, E, ae, af int32
	var ag, F, d, ah, ai, aj, G, ak, H, al, am, an, ao, I, ap, aq int32
	var ar, J, as, at, au, av, aw, ax, K, ay, az, aA, L, aB, aC, aD int32
	var aE, aF, aG, aH, aI, w, k, x, e, N, aJ, q, g, O, h, r int32
	var aK, s, aL, P, t, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, Q int32
	var aV, aW, R, aX, aY, aZ, n, a0, a1, S, o, a2, y, a3, a4, T int32
	var U, i, p, a5, V, W, z, a6, a7, a8, a9, u, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, bi, B, bj int32
	if uint32(l2) <= uint32(l1) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 47 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+72)) = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bd - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto l
	default:
		B = l1
	}
h:
	m.StepsLeft = b
	return B
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 1
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn2297(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
k:
	j = l1 + 1
	if uint32(l2) <= uint32(j) {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ab - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	case 58:
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Q
	i = j
c:
	p = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a5 != 47 {
		goto r
	}
	V = 0
	W = p + 1
	m.StepsLeft = b - 1
	z = Fn2292(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		u = V
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn2293(m, l0, W, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		p = z
		goto p
	}
	m.StepsLeft = b - 1
	Fn2297(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	u = V
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2265(m, ba, 9705424)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = C
	i = l2
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = D
	if uint32(l2) <= uint32(l) {
		T = l2
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 58 {
		goto u
	}
	S = l + 1
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(l2) {
		goto w
	}
	y = l2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+44)) = y
	T = y
t:
	U = T
y:
	i = U
	goto c
e:
	if n == 0 {
		goto d
	}
	i = n
	goto c
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = R
	m.StepsLeft = b - 1
	aY = Fn2305(m, l0, d+1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	c = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto B
	default:
	}
	if v != 64 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = K
	m.StepsLeft = b - 1
	ay = Fn2306(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
	goto e
o:
	D = l1 + 2
	m.StepsLeft = b - 1
	l = Fn2302(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	if c == j {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c
	aE = 9705424
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aG
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if k != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn2297(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	E = Fn2303(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	c = E
	goto A
C:
	if v != 58 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	d = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto z
	default:
	case 4:
		goto H
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto I
	case 31:
		goto J
	}
	m.StepsLeft = b - 1
	au = Fn2304(m, l0, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	i = d
	goto c
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = d + 1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = J
	m.StepsLeft = b - 1
	as = Fn2306(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto e
H:
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = G
	m.StepsLeft = b - 1
	H = Fn2290(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		B = G
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn2305(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
	goto e
G:
	m.StepsLeft = b - 1
	ah = Fn2304(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		i = l2
		goto c
	}
	goto f
I:
	d = d + 1
	goto F
D:
	m.StepsLeft = b - 1
	Fn2299(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = 0
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	g = 1
	if base.B2i32(k == N)|base.B2i32(x == N)|base.B2i32(uint32(e) <= uint32(x)) != 0 {
		f = g
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(O)
	h = q + 12
	m.StepsLeft = b - 1
	r = Fn2287(m, h, x, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r == O)|base.B2i32(uint32(e) <= uint32(r)) != 0 {
		f = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2284(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2287(m, h, r+1, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(s == 0)|base.B2i32(uint32(e) <= uint32(s)) != 0 {
		f = g
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL != 46 {
		f = g
		goto b
	}
	P = 1
	m.StepsLeft = b - 1
	Fn2284(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn2287(m, h, s+P, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == 0)|base.B2i32(uint32(e) <= uint32(t)) != 0 {
		f = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2284(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn2287(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2284(m, h, k+3)
	a = m.M
	b = m.StepsLeft
	f = 0
b:
	m.G0 = q + 16
	if f == 0 {
		i = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9705424, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	i = c
	goto c
u:
	U = l
	goto y
K:
	o = o + 1
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((a2-48)&255) <= 9 {
		goto K
	}
	y = o
	goto x
q:
	u = l2
	goto g
r:
	u = p
	goto g
l:
	m.StepsLeft = b - 1
	A = Fn2296(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bf = Fn2293(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn2294(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, h, l, g, S, e, T, n, aM, U, V, aN, aO, W, aP int32
	var aQ, B, aR, aS, w, q, d, X, o, C, Y, aT, aU, D, aV, aW int32
	var Z, aX, aY, aZ, a0, aa, ab, ac, a1, ad, x, ae, a2, f, a3, af int32
	var E, r, y, ag, ah, a4, ai, a5, a6, j, s, a7, F, k, aj, i int32
	var z, a8, a9, ak, al, am, ba, bb, t, bc, bd, be, an, bf, bg, bh int32
	var ao, bi, G, H, ap, aq, ar, I, as, bj, bk, bl, J, bm, bn, bo int32
	var at, bp, K, au, bq, br, bs, A, bt, bu, bv, av, bw, aw, bx, by int32
	var bz, ax, bA, bB, ay, u, p, bC, az, aA, bD, aB, aC, bE, aD, aE int32
	var bF, bG, aF, aG, v, L, N, bH, bI, aH, bJ, aI, bK, bL, aJ, O int32
	var aK, P, Q, bM, R int32
	var bN, bO int64
	_, _ = aM, bt
	aL = m.G0
	c = aL - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = c + 16384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = l1
	h = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = c
	l = c
	g = c
	S = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = l3
	X = g + (l-g)&-4
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(X) {
		goto v
	}
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
	if uint32(o) < uint32(X) {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	br = Fn2611(m, g, (bq-g)>>2, c+16388)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = br
h:
	if g == c {
		R = A
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn2376(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = A
i:
	m.G0 = c + 16416
	m.StepsLeft = b
	return R
y:
	R = 2
	goto i
z:
	m.StepsLeft = b - 1
	bv = Fn2600(m, d)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	if av != 0 {
		goto A
	}
	aw = 2
B:
	switch aw&255&255 - 3 {
	case 0:
		P = l
		Q = g
		goto j
	case 1:
		goto C
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if uint32(l) < uint32(bJ) {
		goto D
	}
	m.StepsLeft = b - 1
	aI = Fn2609(m, g, c, c+16408, c+16404, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	aJ = aI
	O = bL
E:
	aK = O + 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = aK
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	P = aK
	Q = aJ
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	l = P
	g = Q
	S = bM
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = T & 255
	if 0 <= T {
		goto F
	}
	if n&224 == 192 {
		goto G
	}
	if n&240 == 224 {
		goto H
	}
	if n&248 == 240 {
		goto I
	}
	w = e + 1
g:
	q = w
	d = 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = q
	if uint32(d) <= 1114111 {
		goto z
	}
	A = 12
	goto h
F:
	aM = base.B2i32(h-e <= 0)
	if h-e <= 0 {
		goto J
	}
	U = e + 1
K:
	if h-e <= 0 {
		goto L
	}
	V = n
M:
	q = U
	d = V
	goto d
J:
	U = h
	goto K
L:
	V = 2097151
	goto M
G:
	if h-e < 2 {
		w = h
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	d = n<<6&1984 | aN&127
	goto d
H:
	if h-e < 3 {
		w = h
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	W = 127
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 3
	d = aO&W | (n<<12&61440 | aP&W<<6)
	goto d
I:
	if h-e < 4 {
		w = h
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	B = 127
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	q = e + 4
	d = aQ&B | (n<<18&1835008 | aR&B<<12 | aS&B<<6)
	goto d
v:
	C = o + 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aT = Fn2600(m, Y)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	D = aU << 3
	if D+10471808 != 10471808 {
		goto N
	}
	if 11171 < uint32(Y-44032) {
		o = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if aY&36 == 0 {
		o = C
		goto f
	}
l:
	goto w
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[22]))))
	if aV&aW != 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(Z) < uint32(aX) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	o = C
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	aa = 2
	ab = c + 16388
	ac = 0
	a1 = m.G0
	ad = 16
	x = a1 - ad
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 830
	ae = x + 12
	a2 = m.G0
	f = a2 - ad
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	E = ac
	r = af
	y = g
	ag = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, f+4, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto P
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	K = 2
n:
	au = 16
	m.G0 = f + au
	m.G0 = x + au
	A = K
	goto h
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	r = j
	y = bp
	goto m
R:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		J = r
		goto o
	}
	as = r - 8
	if I == as {
		J = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, I, as, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bl
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bn = Fn2599(m, l0, bm, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	K = bn
	goto n
O:
	if uint32(g+(a0-g)>>(uint(aa)%32)<<(uint(aa)%32)) <= uint32(y) {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y + 4
	E = 1
	ag = ah
	goto m
a:
	m.StepsLeft = b
	return 0
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = a6
	s = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(j) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a7 != 0 {
		goto S
	}
	F = j - 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, aj, F, j+8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((t-k)>>3) < uint32(bd) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	an = Fn2599(m, l0, be, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		K = an
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	G = k
	H = k + (s - ao)
r:
	ap = G + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	j = ap
	s = H
	goto p
S:
	G = j
	H = s
	goto r
T:
	i = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(k) < uint32(i)) {
		al = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
		am = al + 8
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
		j = am
		goto p
	}
	z = i - 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if uint32(a8) <= uint32(a9) {
		i = z
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	*(*int64)(unsafe.Add(a, uint32(z))) = bN
	if uint32(i) < uint32(F) {
		goto U
	}
	ak = z
V:
	i = ak
	goto s
U:
	ak = i + 8
	goto V
q:
	G = t
	H = s
	goto r
k:
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = v
	P = v
	Q = aG
	goto j
C:
	if 1114110 < uint32(d) {
		u = 9871184
		goto e
	}
	if uint32(d) <= 210041 {
		goto X
	}
	if uint32(d) < 917505 {
		goto b
	}
	if uint32(d) <= 983040 {
		goto Y
	}
	if uint32(d) < 1048573 {
		goto b
	}
	ay = 9871408
	if uint32(d) < 1048577 {
		u = ay
		goto e
	}
	if uint32(d) < 1114109 {
		goto b
	}
	if d != 1114110 {
		u = ay
		goto e
	}
b:
	u = 9871184
e:
	p = u
c:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	az = bC << 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[24]))))
	if aA != 0 {
		goto Z
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = aB
	aC = aB
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if uint32(bE) < uint32(l+aD<<2) {
		goto ab
	}
	aF = l
	aG = g
ac:
	v = aF
	L = 0
	N = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if uint32(bH) <= uint32(L) {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	aH = 4
	v = v + aH
	L = L + 1
	N = N + aH
	goto ad
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[26]))))
	aw = bw
	goto B
X:
	if uint32(d) <= 83526 {
		goto ae
	}
	if uint32(d) < 90368 {
		goto b
	}
	if uint32(d) <= 101874 {
		goto af
	}
	if uint32(d) < 110576 {
		goto b
	}
	ax = 2
	bA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32))+uint32(_consts[27])))
	p = bA<<(uint(ax)%32) + 9871184
	goto c
ae:
	if uint32(d) <= 57344 {
		goto ag
	}
	if uint32(d) < 63743 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[28]))))
	p = by<<2 + 9871184
	goto c
ag:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[29]))))
	p = bx<<2 + 9871184
	goto c
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[30]))))
	p = bz<<2 + 9871184
	goto c
Y:
	if uint32(d) <= 917999 {
		goto ah
	}
	if d != 983040 {
		goto b
	}
	u = 9871408
	goto e
ah:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[31]))))
	p = bB<<2 + 9871184
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = aA
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[32]))))
	aC = bD<<2 + 10556608
	goto aa
ab:
	m.StepsLeft = b - 1
	aE = Fn2609(m, g, c, c+16408, c+16404, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	aF = bG
	aG = aE
	goto ac
D:
	aJ = g
	O = l
	goto E
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, k, al, l, am, an, c, d, p, ao, x, ap, y, aq, ar, z int32
	var r, as, A, at, B, au, av, C, D, aw, E, ax, F, h, ay, az int32
	var G, aA, H, I, aB, J, aC, aD, K, L, i, aE, N, s, aF, O int32
	var aG, P, aH, aI, Q, aJ, aK, aL, R, q, aM, aN, n, aO, aP, aQ int32
	var aR, e, aS, o, aT, aU, aV, aW, f, S, aX, T, aY, U, aZ, a0 int32
	var V, W, a1, X, a2, Y, a3, a4, Z, aa, j, a5, ab, t, a6, ac int32
	var a7, a8, a9, ad, ba, bb, ae, bc, bd, be, af, u, bf, bg, v, bh int32
	var ag, bi, ah, bj, bk, bl, w, bm, ai, bn, aj, bo, bp, bq, g int32
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am != 6 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an != 6 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D & aw & 512
	if D&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto f
	}
	F = p + r
	m.StepsLeft = b - 1
	h = Fn5035(m, d, 1, F, 24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = az & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aA + 1
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G | E
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		g = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		q = c
		goto d
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aQ = Fn4723(m, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	aV = Fn4723(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto u
	}
	aa = S + W
	m.StepsLeft = b - 1
	j = Fn5030(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ab = j + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = a6 + 1
	if ac != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a7&a8&512 | 22
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	af = be - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto c
	}
	u = f
j:
	m.StepsLeft = b - 1
	Fn4982(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bh == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4697(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bm == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4697(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bq
	goto b
d:
	m.StepsLeft = b - 1
	Fn4982(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = l1
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ao
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto z
	}
	y = 262
A:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		g = l1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		q = d
		goto d
	}
	g = l1
	goto b
z:
	y = 6
	goto A
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + as
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&64 != 0 {
		goto B
	}
	B = 262
C:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		g = l1
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
B:
	B = 6
	goto C
f:
	L = p + r
	m.StepsLeft = b - 1
	i = Fn5030(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	N = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aF + 1
	if O != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E | 22
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		g = l1
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = l1
		goto b
	}
	q = c
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	I = 16
	base.MemoryCopy(m, h+p+I, c+I, H)
	goto q
D:
	base.MemoryCopy(m, N, d+16, s)
	goto E
F:
	base.MemoryCopy(m, N+s, c+16, O)
	goto G
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aO&64 != 0 {
		e = n
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		f = o
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	f = o
	goto h
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aX
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY&64 != 0 {
		goto H
	}
	U = 262
I:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		u = e
		goto j
	}
	goto c
H:
	U = 6
	goto I
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = l0 + a1
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto J
	}
	Y = 262
K:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Y
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		u = f
		goto j
	}
	goto c
J:
	Y = 6
	goto K
v:
	base.MemoryCopy(m, ab, e+16, t)
	goto w
x:
	base.MemoryCopy(m, ab+t, f+16, ac)
	goto y
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, c, R, S, T, h, U, t, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, k, al, am, l int32
	var v, an, ao, ap, aq, ar, as, w, at, au, av, x, aw, y, ax, ay int32
	var az, z, n, aA, o, aB, aC, d, A, aD, aE, aF, aG, B, aH, aI int32
	var aJ, C, aK, g, aL, D, f, aM, aN, E, F, aO, p, aP, G, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, e, q, aZ, a0, a1, I, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, r, bk, K, bl, L, bm, bn, bo, bp, bq, s, br, N, bs int32
	var O, bt, bu, bv, bw int32
	_, _, _, _, _ = aY, a3, a5, a9, bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3771(m, l0+P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if S != 0 {
		goto m
	}
	switch c + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ag != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah != 62 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ai != 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[33]))
	if aj != 1727 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + am
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
f:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bs - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4697(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bv + 28
a:
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4697(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	if uint32(c-1) <= 4294967293 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto d
p:
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 2
	goto b
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto r
	}
	w = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = av + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aw & 776
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 1 {
		goto t
	}
	z = x
u:
	n = z << 4
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(aA-o) < uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = o + n
	d = o
	A = y | 1114112
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aD&16 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aF = Fn3272(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = aF
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		f = C
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn5030(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		f = g
		goto i
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
i:
	if f&1 != 0 {
		goto B
	}
	E = f
C:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[36])) = d
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	if F == 1727 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV | 131072
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aX&4 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = d
e:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bi != 149 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bl - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4697(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo&6 == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bp)+8)) = 0
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + as
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = az + x
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn3276(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	A = y | 1376256
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn3273(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[37]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+f)))
	E = aN
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aP == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4697(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
k:
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b
	return aU | 1
E:
	aY = 46101800
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[35])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[34])) = a0
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a1 - e
	if I == 16384 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 31 < uint32(a7) {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if I == a8 {
		a9 = 46102908
		ba = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
		*(*int32)(unsafe.Add(a, _consts[41])) = e
		bb = 46102912
		bc = *(*int32)(unsafe.Add(a, _consts[39]))
		*(*int32)(unsafe.Add(a, _consts[39])) = bc + 1
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if 31 < uint32(a2) {
		goto l
	}
	a3 = 46102916
	a4 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, _consts[43])) = e
	a5 = 46102920
	a6 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = a6 + 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[44])) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 46102176
	goto G
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, ao, p, C, D, ap, c, q, E, aq, d, F, G, ar, f int32
	var as, at, H, i, I, au, J, av, h, aw, K, ax, ay, az, aA, r int32
	var aB, aC, aD, aE, s, aF, L, aG, N, aH, aI, t, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, u, aS, O, aT, P, aU, aV, Q, aW, g, aX int32
	var aY, R, j, S, aZ, T, a0, v, k, U, a1, a2, a3, V, a4, a5 int32
	var a6, a7, n, a8, a9, W, ba, bb, bc, bd, w, be, X, bf, Y, bg int32
	var bh, bi, Z, bj, bk, bl, bm, bn, x, bo, aa, bp, ab, bq, br, bs int32
	var bt, bu, bv, y, bw, ac, bx, ad, by, bz, bA, ae, bB, af, ag, bC int32
	var ah, z, bD, bE, bF, bG, ai, o, bH, bI, aj, bJ, bK, A, bL, ak int32
	var bM, al, bN, bO, bP, am, bQ, B, bR, bS, bT, e int32
	var bU, bV, bW, bX int64
	_ = aM
	an = m.G0
	l = an - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto o
	}
	c = p
	q = C
p:
	if q&255 == 10 {
		goto q
	}
	d = c
	F = q
r:
	switch F&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 10 {
		goto u
	}
	ah = d
	z = af
v:
	switch z {
	case 0:
		ai = 8615200
		goto e
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn686(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8595615, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aj
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+12)) = -1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bL == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4697(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn3344(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	c = D
	q = ap
	goto p
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bT
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	if aK == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bt = Fn3797(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bw == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4697(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	if bA != 0 {
		goto c
	}
	if bt != 0 {
		goto A
	}
	e = l1 + 28
	goto b
s:
	if c != d {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	H = f
	i = f + 8
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = bV
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aw) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	K = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		r = K
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aA
i:
	m.StepsLeft = b - 1
	aB = Fn4580(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4697(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	d = E + 8
	F = aq
	goto r
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	i = d
	I = ar + 1
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	r = h
	goto i
z:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aL) < 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4429(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	if aO == 0 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4697(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
k:
	if c != d {
		goto G
	}
	m.StepsLeft = b - 1
	g = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = g
	j = g + 8
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(T))) = bX
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) < 2 {
		n = v
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	V = a3
J:
	m.StepsLeft = b - 1
	a4 = Fn4584(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a7
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	m.StepsLeft = b - 1
	W = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bk = Fn4580(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bo == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4697(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bs + 28
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Q
	j = d
	S = aW + 1
	goto H
I:
	V = k
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+12)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if be == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4697(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bB == 1 {
		B = ae
		goto g
	}
	e = ae
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	z = bC
	goto v
e:
	o = ai
	goto d
x:
	ai = 8660671
	goto e
w:
	o = 8674610
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn5563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, a1, a2, F, G, a3, a4, aa, s, a5, ab, ac, H, a6, I int32
	var ad, a7, a8, ae, af, v, w, x, c, y, l, z, A, a9, ag, t int32
	var ba, ah, ai, J, bb, K, aj, bc, u, n, q, L, ak, al, B, bd int32
	var am, an, N, ao, O, g, be, bf, P, Q, bg, bh, d, e, bi, bj int32
	var C, ap, D, aq, ar, as, f, at, au, E, av, aw, ax, ay, o, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, R, aI, aJ, bk, bl, bm, bn, bo int32
	var bp, bq, aK, aL, S, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, T int32
	var aV, aW, br, bs, bt, bu, bv, bw, bx, aX, aY, U, j, k, V, W int32
	var aZ, by, bz, bA, bB, X, Y, bC, bD, a0, Z, p int32
	h = 0
	if l0 == h {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	if l0 == l1 {
		goto r
	}
	i = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch a1 - i {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 6, 7:
		goto u
	default:
		c = l0
		y = h
		l = h
		z = i
	case 17:
		p = i
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 18 < uint32(A) {
		u = h
		goto f
	}
	if int32(1)<<(uint(A)%32)&408 == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 0 {
		goto w
	}
	ai = l1
x:
	J = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if J == 0 {
		u = l1
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bb != 1 {
		u = l1
		goto f
	}
	K = J
	aj = 2
y:
	bc = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bc {
		u = l1
		goto f
	}
	n = K
	q = aj
	L = l1
k:
	if n == c {
		goto z
	}
	if base.B2i32(q != 3)|base.B2i32(uint32(l) < 2) != 0 {
		goto l
	}
	an = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if N == 0 {
		goto l
	}
	if N != n {
		an = N
		goto A
	}
d:
	m.StepsLeft = b
	return 1
p:
	m.StepsLeft = b
	return -2
q:
	m.StepsLeft = b
	return -2
r:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return p
c:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bi == e {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bj == e {
		goto b
	}
	C = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ap != 0 {
		goto B
	}
	f = C
	at = d
C:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if au != 0 {
		goto D
	}
	ay = e
	o = C
E:
	if ay != at {
		goto F
	}
	if o <= f {
		S = e
		r = o
		goto m
	}
	az = (o - f) & 7
	if az == 0 {
		goto G
	}
	aA = o
	aB = e
	aC = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aA - aD
	aF = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	aG = aC - aD
	if aG != 0 {
		aA = aE
		aB = aF
		aC = aG
		goto H
	}
	aH = aE
	R = aF
I:
	if 4294967288 < uint32(f-o) {
		S = R
		r = f
		goto m
	}
	aI = aH
	aJ = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	aL = aI - 8
	if f < aL {
		aI = aL
		aJ = aK
		goto J
	}
	S = aK
	r = f
m:
	if f <= r {
		U = d
		goto n
	}
	aM = (f - r) & 7
	if aM == 0 {
		goto K
	}
	aN = f
	aO = d
	aP = aM
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	aR = aN - aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aT = aP - aQ
	if aT != 0 {
		aN = aR
		aO = aS
		aP = aT
		goto L
	}
	aU = aR
	T = aS
M:
	if 4294967288 < uint32(r-f) {
		U = T
		goto n
	}
	aV = aU
	aW = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	aY = aV - 8
	if r < aY {
		aV = aY
		aW = aX
		goto N
	}
	U = aX
n:
	j = U
	k = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if V == W {
		goto P
	}
	if V == 0 {
		goto Q
	}
	if W != 0 {
		j = W
		k = V
		goto O
	}
	m.StepsLeft = b
	return -2
i:
	d = l1
	e = l0
	goto c
g:
	c = v
	y = l0
	l = w
	z = x
	goto h
o:
	v = ae
	w = af
	x = 0
	goto g
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = a8
	af = 1
	goto o
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto R
	}
	ac = l0
S:
	H = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if H == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if a6 != 1 {
		goto U
	}
	I = H
	ad = 2
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if a7 < 0 {
		ae = I
		af = ad
		goto o
	}
	v = l0
	w = 0
	x = i
	goto g
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != 1 {
		c = l0
		y = h
		l = h
		z = i
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 <= F {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 0 <= G {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a3 != a4 {
		goto i
	}
	if G < F {
		goto d
	}
	if !(G <= F) {
		goto b
	}
	c = l0
	y = 0
	l = h
	z = i
	goto h
R:
	s = aa
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a5 == 1 {
		I = s
		ad = 3
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ab != 0 {
		s = ab
		goto W
	}
	ac = s
	goto S
T:
	v = l0
	w = h
	x = i
	goto g
U:
	v = l0
	w = h
	x = i
	goto g
j:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be != 1 {
		d = g
		e = c
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf != 1 {
		d = g
		e = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= P {
		d = g
		e = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= Q {
		d = g
		e = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bg != bh {
		d = g
		e = c
		goto c
	}
	if Q < P {
		goto d
	}
	if Q <= P {
		d = g
		e = c
		goto c
	}
	goto b
f:
	if z != 0 {
		g = l1
		goto j
	}
	n = l1
	q = 0
	L = u
	goto k
v:
	if A == 2 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		n = a9
		q = 1
		L = l1
		goto k
	}
	if A != 18 {
		u = h
		goto f
	}
	goto d
w:
	t = ag
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ba == 1 {
		K = t
		aj = 3
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ah != 0 {
		t = ah
		goto X
	}
	ai = t
	goto x
z:
	if q == l {
		goto Y
	}
	if l < q {
		goto Z
	}
	am = -1
aa:
	m.StepsLeft = b
	return am
Y:
	ak = L
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = -1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if B == 0 {
		p = al
		goto a
	}
	if B == y {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bd != 1 {
		ak = B
		goto ab
	}
	p = al
	goto a
Z:
	am = 1
	goto aa
l:
	if base.B2i32(l != 3)|base.B2i32(q < 2) != 0 {
		g = n
		goto j
	}
	ao = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if O == 0 {
		g = n
		goto j
	}
	if O != c {
		ao = O
		goto ac
	}
	p = -1
	goto a
B:
	D = ap
	aq = C
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == e {
		p = 1
		goto a
	}
	ar = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if as != 0 {
		D = as
		aq = ar
		goto ad
	}
	f = ar
	at = D
	goto C
D:
	E = au
	av = C
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		goto b
	}
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ax != 0 {
		E = ax
		av = aw
		goto ae
	}
	ay = E
	o = aw
	goto E
F:
	m.StepsLeft = b
	return -2
G:
	aH = o
	R = e
	goto I
K:
	aU = f
	T = d
	goto M
P:
	aZ = 1
	by = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if k == by {
		p = aZ
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bz == k {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bA != 1 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 1 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= X {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= Y {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bC != bD {
		goto e
	}
	if Y < X {
		goto d
	}
	if Y <= X {
		goto e
	}
	goto b
Q:
	m.StepsLeft = b
	return -2
e:
	a0 = k
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if Z == 0 {
		goto b
	}
	if j != Z {
		a0 = Z
		goto af
	}
	p = aZ
	goto a
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, X, Y, Z, aa, ab, ac, ad, a5, e, a6, ae, j, o, af int32
	var y, a7, z, a8, a9, ba, bb, bc, bd, be, bf, ag, ah, ai, f, aj int32
	var bg, c, bh, bi, bj, ak, A, B, d, C, al, am, D, r, bk, E int32
	var an, ao, g, F, p, G, bl, ap, H, bm, bn, bo, I, aq, ar, as int32
	var at, bp, au, bq, av, aw, ax, J, br, s, bs, K, ay, az, h, L int32
	var q, N, bt, aA, O, bu, bv, bw, P, aB, aC, aD, aE, bx, aF, by int32
	var aG, aH, aI, aJ, Q, R, aK, k, t, S, bz, bA, bB, bC, aL, l int32
	var u, bD, bE, bF, aM, aN, bG, bH, bI, aO, bJ, bK, aP, bL, bM, bN int32
	var aQ, bO, bP, bQ, bR, bS, T, bT, bU, aR, aS, i, aT, aU, v, aV int32
	var bV, bW, U, w, bX, aW, aX, aY, bY, aZ, bZ, b0, b1, V, x, a0 int32
	var W, a1, b2, b3, b4, a2, b5, b6, a3, b7, b8 int32
	n = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a4 != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto o
	}
	ad = X
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	e = m.T0[a5].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if e == 0 {
		aW = n
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		goto q
	}
	f = n
	aj = 1
r:
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		U = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	bi = Fn5148(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	if f == 0 {
		goto s
	}
	ak = 1
	A = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	d = A + 1
	if uint32(d) < uint32(f) {
		goto u
	}
v:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if R == Q {
		v = Q
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK == 0 {
		v = Q
		goto h
	}
	k = ak
	t = aK
	S = R
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	switch bz - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = -1
	}
d:
	aT = S + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		k = i
		t = aU
		S = aT
		goto w
	}
	v = i
h:
	if d != f {
		ak = v
		A = d
		goto t
	}
	aV = v
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if aj == 0 {
		goto A
	}
B:
	switch aV - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	m.StepsLeft = b
	return
o:
	Z = X
	aa = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z + 4
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if ac != 0 {
		Z = ab
		aa = ac
		goto E
	}
	ad = ab
	goto p
i:
	if V != 0 {
		goto F
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
f:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aY == aX {
		goto H
	}
	aZ = aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5532(m, aY, aZ, b0, 18, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	V = aW
	goto i
a:
	m.StepsLeft = b
	return
g:
	if l1 != 0 {
		aW = U
		goto f
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5532(m, w, w, w, 18, w)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	V = U
	goto i
q:
	j = ae
	o = e
	af = n
	y = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	z = m.T0[a7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z == 0 {
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ba = Fn5750(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn5750(m, l1, j, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	ag = y + 1
	ah = af + base.B2i32(a9 == 3)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai != 0 {
		j = ai
		o = o + 4
		af = ah
		y = ag
		goto J
	}
	f = ag
	aj = base.B2i32(ah == 0)
	goto r
s:
	aV = 1
	goto z
u:
	C = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e + C<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if D == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if r == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if bk == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto c
	}
	an = r + 4
	ao = 0
	g = D
	F = E
	p = an
	G = base.B2i32(base.B2i32(E == ao) == ao)
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bn = Fn5751(m, bm, F)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = p + 4
	if I == 0 {
		av = g
		aw = I
		ax = aq
		goto k
	}
	ar = g
	as = I
	at = aq
N:
	g = ar
	F = as
	p = at
	G = 1
	goto j
b:
	aJ = C + 1
	if aJ != f {
		C = aJ
		goto K
	}
	goto v
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if J == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	s = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if s == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if bs == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto b
	}
	ay = s + 4
	az = 0
	h = J
	L = K
	q = ay
	N = base.B2i32(base.B2i32(K == az) == az)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bv = Fn5751(m, bu, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = q + 4
	if P == 0 {
		aG = h
		aH = P
		aI = aB
		goto m
	}
	aC = h
	aD = P
	aE = aB
Q:
	h = aC
	L = aD
	q = aE
	N = 1
	goto l
k:
	g = av
	F = aw
	p = ax
	G = 0
	goto j
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 0
	m.StepsLeft = b - 1
	Fn5735(m, l1, bp, 1021, 9034924, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl == 0 {
		goto c
	}
	ap = g + 4
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		av = ap
		aw = H
		ax = p
		goto k
	}
	ar = ap
	as = H
	at = an
	goto N
m:
	h = aG
	L = aH
	q = aI
	N = 0
	goto l
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 0
	m.StepsLeft = b - 1
	Fn5735(m, l1, bx, 1001, 9034965, aF, aF)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
O:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt == 0 {
		goto b
	}
	aA = h + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == 0 {
		aG = aA
		aH = O
		aI = q
		goto m
	}
	aC = aA
	aD = O
	aE = ay
	goto Q
y:
	l = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u != 0 {
		goto R
	}
	if l == 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bR = Fn5158(m, aQ, 8398443, l, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = bR
n:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	if bU != 0 {
		goto U
	}
	aR = k
V:
	if T != 0 {
		goto W
	}
	aS = aR
X:
	i = aS
	goto d
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bB = Fn5158(m, bA, 8421706, 0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto Y
	}
	aL = k
Z:
	i = aL
	goto d
Y:
	aL = -1
	goto Z
R:
	if l == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bG == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bJ = Fn5158(m, aN, u, l, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto ac
	}
	aP = k
ad:
	i = aP
	goto d
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bE = Fn5158(m, bD, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto ae
	}
	aM = k
af:
	i = aM
	goto d
ae:
	aM = -1
	goto af
ab:
	m.StepsLeft = b - 1
	bH = Fn5158(m, aN, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	aO = k
ah:
	i = aO
	goto d
ag:
	aO = -1
	goto ah
ac:
	aP = -1
	goto ad
S:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bM = Fn5158(m, bL, 8398443, 0, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = bM
	goto n
T:
	m.StepsLeft = b - 1
	bP = Fn5158(m, aQ, 8398443, 0, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = bP
	goto n
U:
	aR = 2
	goto V
W:
	aS = -1
	goto X
A:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bW = bV | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bW)
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b
	return
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = bY
	goto I
F:
	x = e
	a0 = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if W != 0 {
		goto aj
	}
ak:
	a3 = a0 - 1
	if a3 != 0 {
		x = x + 4
		a0 = a3
		goto ai
	}
	goto G
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a1 != 0 {
		goto al
	}
	a2 = W
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ak
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = b4
	goto am
}
func Fn5860(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ao, e, c, E, ap, f, F, aq, ar, g, G, as, at, H, au int32
	var av, aw, h, I, ax, ay, i, J, az, aA, K, aB, aC, aD, aE, aF int32
	var j, L, aG, aH, k, N, aI, aJ, O, aK, P, aL, aM, aN, l, Q int32
	var aO, aP, n, R, aQ, aR, aS, aT, o, S, aU, aV, p, T, aW, aX int32
	var aY, aZ, q, U, a0, a1, r, V, a2, a3, s, W, a4, a5, a6, a7 int32
	var a8, a9, t, X, ba, bb, u, Y, bc, bd, be, bf, v, Z, bg, bh int32
	var w, aa, bi, bj, ab, x, ac, bk, bl, ad, bm, bn, bo, bp, y, ae int32
	var bq, br, z, af, bs, bt, A, ag, bu, bv, ah, bw, bx, ai, d, aj int32
	var ak, by, bz, bA, bB, bC, B, al, bD, bE, C, am, bF, bG, bH, bI int32
	var bJ, bK, an, bL int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
n:
	if 0 < D {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto o
p:
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(ao+e<<2)))
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	switch E - 2 {
	case 0, 19:
		goto s
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto b
	case 2, 3:
		goto t
	case 4, 5, 6:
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
	case 20, 21, 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	default:
	}
	switch E - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	an = e + 1
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if an < bL {
		e = an
		goto r
	}
	goto q
D:
	bJ = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bJ].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
z:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(B)))
	bD = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bD].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	C = al
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(C)))
	bF = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bF].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if am != 0 {
		C = am
		goto F
	}
c:
	bH = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bH].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(y)))
	bq = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bq].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	z = ae
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(z)))
	bs = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bs].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if af != 0 {
		z = af
		goto G
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A != 0 {
		goto H
	}
I:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if ai != 0 {
		goto J
	}
K:
	bB = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bB].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(v)))
	bg = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	w = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(w)))
	bi = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bi].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aa != 0 {
		w = aa
		goto L
	}
e:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if ab != 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ad != 0 {
		goto O
	}
P:
	bo = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bo].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
y:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(t)))
	ba = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	u = X
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)))
	bc = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bc].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		u = Y
		goto Q
	}
f:
	be = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[be].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if q == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(q)))
	a0 = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
	r = U
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(r)))
	a2 = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto R
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if s != 0 {
		goto S
	}
T:
	a8 = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[a8].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
u:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(o)))
	aU = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	p = S
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(p)))
	aW = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T != 0 {
		p = T
		goto U
	}
h:
	aY = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	aO = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto i
	}
	n = Q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)))
	aQ = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto V
	}
i:
	aS = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(j)))
	aG = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aG].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	k = L
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	aI = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aI].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto W
	}
j:
	O = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if O != 0 {
		goto X
	}
Y:
	P = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if P != 0 {
		goto Z
	}
aa:
	aM = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	aE = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	ax = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	i = I
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	az = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[az].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if J != 0 {
		i = J
		goto ab
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if K != 0 {
		goto ac
	}
ad:
	aC = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	aq = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[aq].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	g = F
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	as = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto ae
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if H != 0 {
		goto af
	}
ag:
	av = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn5856(m, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
af:
	m.StepsLeft = a - 1
	Fn6035(m, H)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto ag
ac:
	m.StepsLeft = a - 1
	Fn6035(m, K)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ad
X:
	m.StepsLeft = a - 1
	Fn5123(m, O)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn6035(m, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto aa
S:
	W = *(*int32)(unsafe.Add(b, uint32(s)))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
ah:
	a4 = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, W)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto ai
M:
	x = ab
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	bk = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ac != 0 {
		x = ac
		goto aj
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, ad)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
H:
	ag = *(*int32)(unsafe.Add(b, uint32(A)+16))
	if ag != 0 {
		goto ak
	}
	ah = A
al:
	bw = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bw].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
ak:
	m.StepsLeft = a - 1
	Fn5697(m, ag)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ah = bv
	goto al
J:
	d = ai
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if ak != 0 {
		goto an
	}
m:
	bz = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		d = aj
		goto am
	}
	goto K
an:
	m.StepsLeft = a - 1
	Fn5697(m, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aF, e, aG, aH, j, aI, S, t, aJ, aK, T, aL, aM, aN, aO int32
	var U, aP, aQ, u, k, v, aR, aS, aT, V, w, aU, aV, aW, aX, aY int32
	var W, x, f, d, X, Y, G, Z, l, aa, n, ab, y, ac, aZ, ad int32
	var a0, z, A, a1, ae, B, af, ag, H, a2, ah, ai, a3, a4, a5, aj int32
	var I, a6, a7, a8, a9, ak, ba, h, J, bb, g, bc, al, K, bd, C int32
	var L, be, N, am, bf, an, ao, bg, ap, aq, O, ar, bh, as, bi, o int32
	var at, bj, au, bk, bl, bm, D, av, aw, bn, ax, ay, P, az, bo, p int32
	var E, aA, bp, q, i, Q, bq, F, R, br, bs, aB, bt, bu, aC, bv int32
	var bw, r, aD, bx, by, aE, bz, bA, c int32
	var bB int64
	_ = a1
	s = 0
	aF = m.G0
	e = aF - 32
	m.G0 = e
	if l1 == s {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aG != aH {
		goto f
	}
	c = s
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j <= aI {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 2147483647 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+v*20)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aS == aT {
		goto q
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if aV&32 == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<3)+4))
	if aW != aY {
		goto c
	}
	c = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto g
m:
	if j <= 0 {
		goto r
	}
	if 89478485 < uint32(j) {
		goto d
	}
	S = 1
	t = int32(uint32(j+S)>>(uint(S)%32)) + j
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	T = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, aJ, t<<3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if T == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	U = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, aN, t*20)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if U == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U
	goto n
r:
	t = 16
	goto s
b:
	m.StepsLeft = b
	return 0
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	F = bq + i<<3
	if l1 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = bu + i*20
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aC
	aD = bw
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = by
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = i + aE
	c = aE
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = x & (d - 1)
	G = X + Y<<3
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != 0 {
		goto w
	}
	ag = G
	H = s
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = 1
	if uint32(int32(uint32(d)>>(uint(ah)%32))) < uint32(a2+ah) {
		goto y
	}
	if H != 0 {
		goto z
	}
	ai = ag
A:
	p = f
	E = ai
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aA
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bp + 1
	q = p
	i = aA
	Q = 2147483647
	goto e
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 0 {
		goto v
	}
	goto p
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	q = k
	i = W
	Q = v
	goto e
q:
	if l3 != 0 {
		goto B
	}
	V = 8488963
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 42, 3, V, w, w, w, 9039547, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = w
	goto a
B:
	c = 0
	goto a
h:
	if d != 0 {
		goto C
	}
	h = 16
D:
	J = h << 3
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	g = m.T0[bb].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if g == 0 {
		goto g
	}
	if J != 0 {
		goto E
	}
F:
	al = h - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bd != 0 {
		goto G
	}
	au = K
H:
	bk = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	av = al & x
	aw = g + av<<3
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bn == 0 {
		p = D
		E = aw
		goto i
	}
	ax = av
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	if ay != h {
		goto J
	}
	P = 0
K:
	az = g + P<<3
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if bo != 0 {
		ax = P
		goto I
	}
	p = D
	E = az
	goto i
y:
	if 0 <= d {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	c = -1
	goto a
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+y*20)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a4 == a5 {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a7&32 == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if a8 != a9 {
		goto j
	}
	c = 0
	goto a
w:
	l = G
	aa = Y
	n = s
	ab = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y == 2147483647 {
		goto O
	}
	if ab != x {
		z = n
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ad = aZ + y<<3
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a0 == u {
		goto L
	}
	z = n
k:
	A = aa + 1
	a1 = base.B2i32(A == d)
	if A == d {
		goto P
	}
	ae = A
Q:
	if A == d {
		goto R
	}
	B = l + 8
S:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 0 {
		l = B
		aa = ae
		n = z
		ab = af
		goto N
	}
	ag = B
	H = z
	goto x
O:
	if n != 0 {
		goto T
	}
	ac = l
U:
	z = ac
	goto k
T:
	ac = n
	goto U
P:
	ae = 0
	goto Q
R:
	B = X
	goto S
z:
	ai = H
	goto A
M:
	if l3 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aj = 8488963
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	I = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 42, 3, aj, u, I, I, 9039490, e+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	c = I
	goto a
V:
	c = 0
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	q = f
	i = ak
	Q = y
	goto e
C:
	h = d << 1
	goto D
E:
	base.MemoryFill(m, g, int32(0), J)
	goto F
G:
	C = K
	L = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	N = be + L<<3
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if am == 0 {
		o = C
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bf == 2147483647 {
		o = C
		goto l
	}
	an = am & al
	ao = g + an<<3
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bg != 0 {
		goto X
	}
	as = ao
Y:
	bB = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = bB
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	o = bi
l:
	at = L + 1
	bj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(at) < uint32(bj) {
		C = o
		L = at
		goto W
	}
	au = o
	goto H
X:
	ap = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	if aq != h {
		goto aa
	}
	O = 0
ab:
	ar = g + O<<3
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bh != 0 {
		ap = O
		goto Z
	}
	as = ar
	goto Y
aa:
	O = aq
	goto ab
J:
	P = ay
	goto K
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	br = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = bs + i*20
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	r = aB
	aD = R
	goto u
}
func Fn6187(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, cs, aD, bo, ct, bp, aE, W, bq, X, cu, cv, aF, Y, cw, e int32
	var f, c, Z, cx, aa, aG, ab, cy, ac, aH, ad, cz, br, ae, aI, af int32
	var cA, bs, k, l, A, cB, ag, aJ, cC, bt, bu, bv, bw, aK, bx, aL int32
	var s, t, ah, by, cD, bz, bA, aM, ai, cE, aj, aN, ak, cF, al, aO int32
	var am, cG, bB, an, aP, ao, cH, bC, n, o, B, cI, ap, aQ, cJ, bD int32
	var bE, bF, bG, aR, bH, aS, u, v, aq, bI, cK, bJ, bK, bL, bM, bN int32
	var aT, C, aU, D, aV, bO, cL, cM, aW, bP, bQ, bR, aX, aY, cN, cO int32
	var cP, aZ, p, a0, a1, bS, bT, g, d, a2, bU, a3, bV, E, ar, as int32
	var cQ, cR, bW, a4, at, bX, bY, F, bZ, b0, b1, a5, a6, au, av, cS int32
	var b2, b3, a7, a8, aw, b4, b5, G, b6, b7, b8, a9, ax, H, ba, b9 int32
	var w, I, cT, J, ca, x, cU, cV, cb, bb, K, ay, cW, cc, q, cX int32
	var cd, bc, L, h, bd, N, ce, cf, az, cY, cg, cZ, c0, ch, ci, O int32
	var c1, y, c2, aA, P, j, c3, be, c4, cj, z, ck, bf, cl, c5, Q int32
	var bg, r, cm, cn, bh, R, bi, S, bj, co, c6, c7, bk, cp, cq, cr int32
	var bl, bm, c8, c9, da, aB, bn, db, aC, T, dc, U, V int32
	i = 0
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cs != 7 {
		V = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	bo = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	ct = *(*int32)(unsafe.Add(b, uint32(aD)+16))
	bp = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	aE = bp
	W = ct + bp*(bo<<1&8^24)
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == 0 {
		V = i
		goto a
	}
	if bo&4 != 0 {
		goto E
	}
	X = W - 24
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(W-16))))
	if cu != 12 {
		goto F
	}
	cv = *(*int32)(unsafe.Add(b, uint32(X)))
	aF = X
	Y = cv
o:
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if cw != 6 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(Y)))
	f = e + 16
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	Z = 0
	if base.B2i32(f&3 == Z)|base.B2i32(c == Z) == Z {
		goto G
	}
	k = f
	l = c
	A = base.B2i32(c != Z)
e:
	if A == 0 {
		goto p
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(58 == cB)|base.B2i32(uint32(l) < 4) == 0 {
		goto H
	}
	bx = k
	aL = l
I:
	if aL == 0 {
		goto p
	}
	s = bx
	t = aL
b:
	ah = s
	by = t
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 58 == cD {
		goto K
	}
	bz = 1
	bA = by - bz
	if bA != 0 {
		ah = ah + bz
		by = bA
		goto J
	}
p:
	aM = 0
L:
	if aM == 0 {
		V = i
		goto a
	}
	ai = 0
	if base.B2i32(f&3 == ai)|base.B2i32(c == ai) == ai {
		goto M
	}
	n = f
	o = c
	B = base.B2i32(c != ai)
f:
	if B == 0 {
		goto q
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(32 == cI)|base.B2i32(uint32(o) < 4) == 0 {
		goto N
	}
	bH = n
	aS = o
O:
	if aS == 0 {
		goto q
	}
	u = bH
	v = aS
c:
	aq = u
	bI = v
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if 32 == cK {
		goto Q
	}
	bJ = 1
	bK = bI - bJ
	if bK != 0 {
		aq = aq + bJ
		bI = bK
		goto P
	}
q:
	bL = 0
R:
	if uint32(bL) < uint32(aM) {
		V = i
		goto a
	}
	if uint32(c) < 13 {
		goto h
	}
	bM = 8912911
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bN != 0 {
		goto S
	}
	bR = bM
T:
	aX = bR
	aY = 0
r:
	m.StepsLeft = a - 1
	cN = Fn23599(m, aY)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	m.StepsLeft = a - 1
	cP = Fn23599(m, cO)
	b = m.M
	a = m.StepsLeft
	if cN-cP != 0 {
		goto h
	}
	aZ = c + f
	p = e + 29
	a0 = e + 30
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) <= uint32(p) {
		goto s
	}
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	switch a1 - 10 {
	case 0, 3:
		bS = 1
		goto V
	default:
	}
	bS = base.B2i32(a1 == 9) | base.B2i32(a1 == 32)
V:
	if bS == 0 {
		goto s
	}
	bT = 1
	p = p + bT
	a0 = a0 + bT
	goto U
a:
	m.StepsLeft = a
	return V
h:
	aE = aE - 1
	W = aF
	goto D
E:
	bq = W - 16
	aF = bq
	Y = bq
	goto o
F:
	aF = X
	Y = X
	goto o
G:
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cx == 58 {
		goto W
	}
	aa = c - 1
	aG = 0
	ab = e + 17
	if base.B2i32(ab&3 == aG)|base.B2i32(aa == aG) != 0 {
		k = ab
		l = aa
		A = base.B2i32(aa != aG)
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cy == 58 {
		s = ab
		t = aa
		goto b
	}
	ac = c - 2
	aH = 0
	ad = e + 18
	if base.B2i32(ad&3 == aH)|base.B2i32(ac == aH) != 0 {
		k = ad
		l = ac
		A = base.B2i32(ac != aH)
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cz == 58 {
		s = ad
		t = ac
		goto b
	}
	br = 3
	ae = c - br
	aI = 0
	af = e + 19
	if base.B2i32(af&br == aI)|base.B2i32(ae == aI) != 0 {
		k = af
		l = ae
		A = base.B2i32(ae != aI)
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cA == 58 {
		s = af
		t = ae
		goto b
	}
	bs = c - 4
	k = e + 20
	l = bs
	A = base.B2i32(bs != 0)
	goto e
W:
	s = f
	t = c
	goto b
H:
	ag = k
	aJ = l
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = *(*int32)(unsafe.Add(b, uint32(ag)))
	bt = cC ^ 976894522
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		s = ag
		t = aJ
		goto b
	}
	bv = 4
	bw = ag + bv
	aK = aJ - bv
	if 3 < uint32(aK) {
		ag = bw
		aJ = aK
		goto X
	}
	bx = bw
	aL = aK
	goto I
K:
	aM = ah
	goto L
M:
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cE == 32 {
		goto Y
	}
	aj = c - 1
	aN = 0
	ak = e + 17
	if base.B2i32(ak&3 == aN)|base.B2i32(aj == aN) != 0 {
		n = ak
		o = aj
		B = base.B2i32(aj != aN)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cF == 32 {
		u = ak
		v = aj
		goto c
	}
	al = c - 2
	aO = 0
	am = e + 18
	if base.B2i32(am&3 == aO)|base.B2i32(al == aO) != 0 {
		n = am
		o = al
		B = base.B2i32(al != aO)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cG == 32 {
		u = am
		v = al
		goto c
	}
	bB = 3
	an = c - bB
	aP = 0
	ao = e + 19
	if base.B2i32(ao&bB == aP)|base.B2i32(an == aP) != 0 {
		n = ao
		o = an
		B = base.B2i32(an != aP)
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cH == 32 {
		u = ao
		v = an
		goto c
	}
	bC = c - 4
	n = e + 20
	o = bC
	B = base.B2i32(bC != 0)
	goto f
Y:
	u = f
	v = c
	goto c
N:
	ap = n
	aQ = o
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(ap)))
	bD = cJ ^ 538976288
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		u = ap
		v = aQ
		goto c
	}
	bF = 4
	bG = ap + bF
	aR = aQ - bF
	if 3 < uint32(aR) {
		ap = bG
		aQ = aR
		goto Z
	}
	bH = bG
	aS = aR
	goto O
Q:
	bL = aq
	goto R
S:
	aT = e + 17
	C = bM
	aU = 12
	D = bN
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bO = 0
	if base.B2i32(aV == bO)|base.B2i32(aU == bO) != 0 {
		aX = C
		aY = D
		goto r
	}
	if D != aV {
		goto ab
	}
ac:
	aW = 1
	bP = C + aW
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if bQ != 0 {
		aT = aT + aW
		C = bP
		aU = aU - aW
		D = bQ
		goto aa
	}
	bR = bP
	goto T
ab:
	m.StepsLeft = a - 1
	cL = Fn23599(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn23599(m, aV)
	b = m.M
	a = m.StepsLeft
	if cL != cM {
		aX = C
		aY = D
		goto r
	}
	goto ac
ad:
	g = aZ
	d = aZ
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(p) {
		goto af
	}
	a2 = 1
	bU = d - a2
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(bU))))
	switch a3 - 10 {
	case 0, 3:
		bV = a2
		goto ag
	default:
	}
	bV = base.B2i32(a3 == 9) | base.B2i32(a3 == 32)
ag:
	if bV != 0 {
		g = g - a2
		d = bU
		goto ae
	}
af:
	E = 0
	ar = a0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = E + p
	cQ = base.B2i32(uint32(d) <= uint32(as))
	if uint32(d) <= uint32(as) {
		goto t
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cR == 47 {
		goto t
	}
	bW = 1
	E = E + bW
	ar = ar + bW
	goto ah
s:
	goto ad
ai:
	if E == 0 {
		goto aj
	}
	a4 = p
	at = E
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = 0
	bY = base.B2i32(at != bX)
	if at == bX {
		a5 = bY
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	bZ = F - 33
	if int32(1)<<(uint(bZ)%32)&13949 != 0 {
		goto al
	}
	b0 = 0
am:
	if b0|base.B2i32(uint32(F-94) < 3) != 0 {
		goto j
	}
	switch F - 124 {
	case 0, 2:
		goto j
	default:
	}
	if uint32((F-48)&255) < 10 {
		goto j
	}
	if 25 < uint32((F&223-65)&255) {
		a5 = bY
		goto i
	}
j:
	b1 = 1
	a4 = a4 + b1
	at = at - b1
	goto ak
t:
	goto ai
d:
	V = U
	goto a
an:
	if a5|cQ != 0 {
		U = i
		goto d
	}
	a6 = as + 1
	au = ar
	av = a6
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(av) {
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if cS == 59 {
		goto u
	}
	b2 = 1
	au = au + b2
	av = av + b2
	goto ao
i:
	goto an
aj:
	a5 = 1
	goto i
al:
	b0 = base.B2i32(uint32(bZ) <= 13)
	goto am
ap:
	if uint32(g) < uint32(au) {
		goto aq
	}
	b3 = au
ar:
	a7 = b3 - ar
	if a7 == 0 {
		goto as
	}
	a8 = a6
	aw = a7
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = 0
	b5 = base.B2i32(aw != b4)
	if aw == b4 {
		a9 = b5
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	b6 = G - 33
	if int32(1)<<(uint(b6)%32)&13949 != 0 {
		goto au
	}
	b7 = 0
av:
	if b7|base.B2i32(uint32(G-94) < 3) != 0 {
		goto l
	}
	switch G - 124 {
	case 0, 2:
		goto l
	default:
	}
	if uint32((G-48)&255) < 10 {
		goto l
	}
	if 25 < uint32((G&223-65)&255) {
		a9 = b5
		goto k
	}
l:
	b8 = 1
	a8 = a8 + b8
	aw = aw - b8
	goto at
u:
	goto ap
aq:
	b3 = g
	goto ar
aw:
	if a9 != 0 {
		U = i
		goto d
	}
	ax = a7 + a6
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(ax) {
		U = i
		goto d
	}
	H = ax + 1
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(H) {
		goto ay
	}
	ba = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	switch ba - 10 {
	case 0, 3:
		b9 = 1
		goto az
	default:
	}
	b9 = base.B2i32(ba == 9) | base.B2i32(ba == 32)
az:
	if b9 == 0 {
		w = H
		goto w
	}
	H = H + 1
	goto ax
k:
	goto aw
as:
	a9 = 1
	goto k
au:
	b7 = base.B2i32(uint32(b6) <= 13)
	goto av
aA:
	I = w
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(I) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	switch cT - 59 {
	case 0, 2:
		J = I
		goto x
	default:
	}
	I = I + 1
	goto aB
w:
	goto aA
ay:
	w = g
	goto w
aD:
	ca = J - w
	x = w + ca
	if uint32(d) <= uint32(x) {
		U = i
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cU == 59 {
		ax = x
		goto v
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(x)+1)))
	if cV != 34 {
		goto aE
	}
	m.StepsLeft = a - 1
	q = Fn5030(m, (J^-1+g)&-8+24)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	cd = q + 16
	bc = x
	L = 0
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = h + bc
	N = bd + 2
	if uint32(d) <= uint32(N) {
		goto y
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if base.B2i32(ce == 34)|base.B2i32(ce == 92) != 0 {
		goto y
	}
	h = h + 1
	goto aG
x:
	goto aD
aC:
	J = g
	goto x
g:
	*(*int32)(unsafe.Add(b, uint32(T))) = 0
	m.StepsLeft = a - 1
	Fn4982(m, T)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto m
	}
	ax = aC
	goto v
aH:
	db = 0
	*(*uint8)(unsafe.Add(b, uint32(be))) = uint8(db)
	aC = aA
	T = j
	goto g
n:
	if ca != 7 {
		aC = Q
		T = r
		goto g
	}
	cm = 8453095
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cn != 0 {
		goto aI
	}
	cr = cm
aJ:
	bl = cr
	bm = 0
z:
	m.StepsLeft = a - 1
	c8 = Fn23599(m, bm)
	b = m.M
	a = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	m.StepsLeft = a - 1
	da = Fn23599(m, c9)
	b = m.M
	a = m.StepsLeft
	if c8-da != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = 0
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == bg {
		goto aL
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(aB+r+16))))
	if base.B2i32(bn != 9)&(base.B2i32(bn == 127)|base.B2i32(uint32(bn) < 32)) != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = aB + 1
	goto aK
A:
	P = aA - bb
	m.StepsLeft = a - 1
	j = Fn5030(m, P&-8+24)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	be = j + 16
	if P != 0 {
		goto aM
	}
aN:
	c4 = 0
	*(*uint8)(unsafe.Add(b, uint32(P+be))) = uint8(c4)
	if uint32(g) < uint32(ay) {
		goto aO
	}
	cj = ay
aP:
	z = cj - J - 2
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == -1 {
		goto aH
	}
	ck = z + j
	bf = int32(*(*int8)(unsafe.Add(b, uint32(ck+16))))
	switch bf - 10 {
	case 0, 3:
		cl = 1
		goto aR
	default:
	}
	cl = base.B2i32(bf == 9) | base.B2i32(bf == 32)
aR:
	if cl != 0 {
		goto aS
	}
	c5 = 0
	*(*uint8)(unsafe.Add(b, uint32(ck+17))) = uint8(c5)
	Q = aA
	bg = z + 1
	r = j
	goto n
aE:
	cb = 1
	bb = x + cb
	K = bb
	ay = J + cb
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(K) {
		goto aU
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if cW == 59 {
		aA = K
		goto A
	}
	cc = 1
	K = K + cc
	ay = ay + cc
	goto aT
aU:
	aA = g
	goto A
m:
	m.StepsLeft = a
	return 0
B:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = O
	c1 = 0
	*(*uint8)(unsafe.Add(b, uint32(O+cd))) = uint8(c1)
	y = ci
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(y) {
		Q = y
		bg = O
		r = q
		goto n
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if c2 == 59 {
		Q = y
		bg = O
		r = q
		goto n
	}
	y = y + 1
	goto aV
aW:
	ci = ch
	O = h + L
	goto B
aX:
	cf = L + cd
	if h != 0 {
		goto aY
	}
aZ:
	if uint32(d) <= uint32(N) {
		goto a0
	}
	az = bd + 3
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cY != 92 {
		ch = az
		goto C
	}
	if uint32(d) <= uint32(az) {
		goto a1
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	*(*uint8)(unsafe.Add(b, uint32(h+cf))) = uint8(c0)
	bc = N
	L = h + L + 1
	goto aF
y:
	goto aX
aY:
	base.MemoryCopy(m, cf, bc+2, h)
	goto aZ
C:
	goto aW
a0:
	ch = bd + 2
	goto C
a1:
	cg = h + L
	cZ = 92
	*(*uint8)(unsafe.Add(b, uint32(q+cg+16))) = uint8(cZ)
	ci = az
	O = cg + 1
	goto B
aM:
	base.MemoryCopy(m, be, bb, P)
	goto aN
aO:
	cj = g
	goto aP
aS:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = z
	z = z - 1
	goto aQ
aI:
	bh = w + 1
	R = cm
	bi = 6
	S = cn
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	co = 0
	if base.B2i32(bj == co)|base.B2i32(bi == co) != 0 {
		bl = R
		bm = S
		goto z
	}
	if S != bj {
		goto a3
	}
a4:
	bk = 1
	cp = R + bk
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if cq != 0 {
		bh = bh + bk
		R = cp
		bi = bi - bk
		S = cq
		goto a2
	}
	cr = cp
	goto aJ
a3:
	m.StepsLeft = a - 1
	c6 = Fn23599(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c7 = Fn23599(m, bj)
	b = m.M
	a = m.StepsLeft
	if c6 != c7 {
		bl = R
		bm = S
		goto z
	}
	goto a4
aL:
	U = r
	goto d
}
func Fn7108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aJ, h, aK, p, I, aL, e, aM, i, d, aN, aO, aP, ab, aQ int32
	var aR, aS, aT, aU, aV, q, aW, aX, aY, ac, aZ, a0, ad, a1, ae, r int32
	var s, J, a2, a3, a4, B, a5, t, af, C, ag, ah, K, ai, aj, L int32
	var N, O, D, ak, P, Q, a6, al, R, a7, j, a8, a9, ba, bb, am int32
	var bc, bd, be, bf, bg, bh, bi, n, S, bj, bk, bl, u, bm, bn, bo int32
	var an, bp, bq, T, ao, br, bs, g, v, bt, bu, bv, c, bw, bx, w int32
	var U, E, V, f, by, bz, bA, k, bB, bC, bD, bE, ap, aq, ar, bF int32
	var as, at, W, bG, au, av, bH, aw, l, ax, F, x, X, bI, bJ, bK int32
	var Y, bL, bM, ay, az, aA, y, z, A, Z, bN, bO, bP, o, G, aB int32
	var bQ, aC, bR, bS, aD, bT, bU, bV, aE, aF, bW, bX, aa, bY, bZ, b0 int32
	var b1, b2, b3, aG, b4, aH, b5, b6, b7, b8, aI int32
	_, _, _ = aT, bT, b2
	H = 0
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	if l2 != 0 {
		goto p
	}
	p = H
q:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l3
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	aL = m.G0
	e = aL - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 3331
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 3330
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3329
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 3328
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	if p == I {
		goto r
	}
	if p == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+40))
	aa = bX
t:
	m.StepsLeft = b - 1
	bY = Fn11558(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn11558(m, aa)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY != b0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	m.StepsLeft = b - 1
	b2 = Fn6756(m, p, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
f:
	m.G0 = e + 32
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aG != 0 {
		goto u
	}
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, 0, l2, l4)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aI = b7
v:
	m.G0 = h + 32
	m.StepsLeft = b
	return aI
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = aK
	goto q
r:
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	d = Fn11564(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	aR = Fn11562(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto y
	}
z:
	if d == 0 {
		goto c
	}
	aV = m.G0
	q = aV - 128
	m.G0 = q
	base.MemoryFill(m, q+12, int32(0), int32(116))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if base.B2i32(aX == 1) == 0 {
		v = H
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	ac = 1
	if aY&ac == 0 {
		v = ac
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if base.B2i32(a0 == 1) == 0 {
		v = 0
		goto d
	}
	ad = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if a1&ad != 0 {
		goto A
	}
	v = ad
d:
	m.G0 = q + 128
	if v == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu == 1) == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn6260(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if c == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bx
C:
	if w <= 0 {
		goto D
	}
	U = w
	E = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	f = U - 1
	if base.B2i32(c == V)|base.B2i32(f < V) != 0 {
		k = V
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= f {
		k = 0
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+f<<2)))
	k = bA
h:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC == 1) == 0 {
		az = U
		aA = E
		goto i
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bD&2 != 0 {
		goto F
	}
	at = 0
	if base.B2i32(c == at)|base.B2i32(f < at) != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= f {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = bG + f<<2
	if W-1 != f {
		goto G
	}
	aw = f
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
j:
	l = E - 1
I:
	ax = 1
	if uint32(ax) < uint32(f+ax) {
		U = f
		E = l
		goto E
	}
	F = 0
	if l <= F {
		y = F
		z = l
		goto e
	}
	x = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	if base.B2i32(c == X)|base.B2i32(x < X) != 0 {
		Y = X
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI <= x {
		Y = 0
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+x<<2)))
	Y = bK
k:
	m.StepsLeft = b - 1
	bL = Fn6756(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto K
	}
	ay = x + 1
	if l != ay {
		x = ay
		goto J
	}
	y = F
	z = l
e:
	if y < z {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn6261(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	goto f
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8679459)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 786691, ab, ab)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	aT = Fn11714(m, 64)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
b:
	v = g
	goto d
N:
	r = 45808048
	s = ae
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if a2&1 != 0 {
		goto P
	}
	T = J
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ao != 0 {
		r = r + 20
		s = ao
		J = T
		goto O
	}
	if T <= 0 {
		goto R
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	bs = br & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bs)
	g = 1
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	if ae != 0 {
		goto N
	}
	g = 0
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = s
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	B = Fn6270(m, a4, q+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if B == -1 {
		goto S
	}
	n = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(S == n)|base.B2i32(B < n) != 0 {
		u = n
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if bj <= B {
		u = 0
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+B<<2)))
	u = bl
l:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+104)))
	if bm&1 != 0 {
		g = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(bo == 1) == 0 {
		g = n
		goto b
	}
	an = 0
	m.StepsLeft = b - 1
	bp = Fn11520(m, u, an, an)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp < 0 {
		g = n
		goto b
	}
T:
	T = J + 1
	goto Q
S:
	t = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if af == t {
		R = t
		goto m
	}
	C = a3
	ag = af
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(K == 0)|base.B2i32(K != ai) != 0 {
		P = K
		Q = ai
		goto n
	}
	aj = 1
	L = ah + aj
	N = s + aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if D == 0 {
		P = D
		Q = O
		goto n
	}
	ak = 1
	if D == O {
		L = L + ak
		N = N + ak
		goto V
	}
	P = D
	Q = O
n:
	if P-Q == 0 {
		goto W
	}
	al = ag - 1
	if al != 0 {
		C = C + 20
		ag = al
		goto U
	}
	R = 0
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	j = Fn11516(m, s, a7, R)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if j == 0 {
		g = t
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a9
	m.StepsLeft = b - 1
	ba = Fn11747(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ba
	am = 0
	m.StepsLeft = b - 1
	bc = Fn11520(m, j, am, am)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = d
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bg = Fn6273(m, bf, j)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn11509(m, j)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = t
	goto b
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	R = a6
	goto m
X:
	m.StepsLeft = b - 1
	Fn11509(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = t
	goto b
R:
	g = 0
	goto b
i:
	y = az
	z = aA
	goto e
B:
	w = -1
	goto C
D:
	az = 0
	aA = w
	goto i
F:
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = 1
	aq = bE + ap
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	ar = k + 16
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bF + ap
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(i+12))) = as
	l = E
	goto I
G:
	av = (W + (f ^ -1)) << 2
	if av != 0 {
		goto Y
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bH - 1
	goto H
Y:
	base.MemoryCopy(m, au, au+4, av)
	goto Z
K:
	y = F
	z = l
	goto e
L:
	A = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(c == Z)|base.B2i32(A < Z) != 0 {
		o = Z
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN <= A {
		o = 0
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+A<<2)))
	o = bP
o:
	G = o + 16
	aB = i + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bR <= 0 {
		goto ab
	}
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = bV - 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aE
	aF = A + 1
	if z != aF {
		A = aF
		goto aa
	}
	goto M
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = bS + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	m.StepsLeft = b - 1
	bT = Fn11507(m, o, 0, 1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ac
s:
	aa = 0
	goto t
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	aH = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, aG, l2, l4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aH != 0 {
		aI = aH
		goto v
	}
	goto g
	goto g
}
func Fn7254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, ds, dt, E, du, F, bc, bd, be, bf, bg, l, bh, bi, bj int32
	var bk, n, d, dv, bl, dw, dx, bm, dy, dz, o, bn, bo, f, bp, bq int32
	var p, br, bs, bt, bu, bv, q, bw, j, r, bx, G, by, dA, dB, H int32
	var dC, bz, bA, bB, bC, dD, dE, I, J, K, dF, bD, dG, L, s, bE int32
	var bF, bG, N, bH, bI, O, P, bJ, bK, Q, R, bL, S, T, bM, U int32
	var V, bN, bO, bP, bQ, bR, bS, bT, bU, dH, W, bV, bW, X, bX, Y int32
	var Z, bY, aa, ab, bZ, ac, ad, b0, b1, ae, b2, b3, dI, dJ, dK, b4 int32
	var af, dL, b5, dM, dN, ag, b6, dO, dP, ah, b7, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, ai, aj, ak, d0, b8, d1, al, t, b9, ca, cb int32
	var am, cc, cd, an, ao, ce, cf, ap, aq, cg, ar, as, ch, at, au, ci int32
	var cj, ck, cl, cm, cn, co, cp, d2, av, cq, cr, aw, cs, ax, ay, ct int32
	var az, aA, cu, aB, aC, cv, cw, aD, cx, d3, d4, aE, d5, d6, u, cy int32
	var cz, g, cA, cB, v, cC, cD, cE, cF, cG, w, cH, k, x, cI, aF int32
	var cJ, d7, d8, aG, d9, cK, cL, ea, eb, aH, cM, cN, ec, ed, cO, ee int32
	var cP, aI, ef, y, aJ, z, aK, cQ, aL, cR, eg, eh, aM, aN, cS, aO int32
	var ei, ej, aP, ek, el, cT, cU, em, en, cV, eo, cW, aQ, ep, A, aR int32
	var B, aS, cX, aT, cY, eq, er, aU, aV, cZ, aW, es, et, aX, eu, ev int32
	var c0, c1, c2, ew, c3, ex, ey, ez, eA, eB, aY, aZ, c4, eC, eD, eE int32
	var c5, h, eF, eG, eH, eI, eJ, c6, eK, eL, eM, eN, eO, c7, c8, c int32
	var eP, c9, eQ, da, a0, eR, C, a1, D, a2, db, a3, dc, eS, eT, a4 int32
	var a5, dd, a6, eU, eV, a7, eW, eX, de, df, dg, eY, eZ, dh, e0 int32
	var di, a8, dj, e1, e2, dk, e3, a9, dl, e4, e5, dm, dn, ba, do, e6 int64
	var e7, dp, e8, bb, dq, e9, fa, dr int64
	e = 0
	if base.B2i32(base.B2i32(l1 == 3)|base.B2i32(5 < uint32(l1))|(base.B2i32(l2 == e)|l3) == e)|base.B2i32(l1 <= 1) == e {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8940104)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	dh = 0
	m.StepsLeft = b - 1
	Fn11752(m, 3, 118, dh, dh)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b - 1
	i = Fn11755(m, 4096, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if i != 0 {
		goto G
	}
	dg = e
H:
	m.StepsLeft = b
	return dg
a:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn6445(m, l6)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn6447(m, l6)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if E == 0 {
		c = e
		goto b
	}
	if 2048 < l1 {
		goto I
	}
	F = 64
J:
	if l2 != 0 {
		goto K
	}
	bc = 3
L:
	if l2 != 0 {
		goto M
	}
	bd = 1
N:
	if uint32(l1) < 513 {
		goto O
	}
	be = 128
P:
	if uint32(l1) < 4097 {
		goto Q
	}
	bf = 2048
R:
	if uint32(l1) < 2049 {
		goto S
	}
	bg = bf
T:
	if uint32(l1) < 1025 {
		goto U
	}
	l = bg
V:
	bh = 1
	bi = l - bh
	bj = l << (uint(bh) % 32)
	bk = base.B2i32(uint32(l1) < 32)
	n = e
	d = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn6445(m, l6)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[50]))))
	m.StepsLeft = b - 1
	af = Fn6447(m, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b5 {
		goto X
	}
	if b5 != 1 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ag = dN
g:
	if uint32(b4) < uint32(ag) {
		goto Z
	}
	b7 = b4
aa:
	m.StepsLeft = b - 1
	dQ = Fn6918(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto c
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dS = Fn6473(m, 0, af, l0, l3, l6)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dU = Fn6477(m, l0, l0, af)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto c
	}
	if l4 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	dY = Fn6474(m, l0, l0, l4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto c
	}
ad:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = aj - 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d0&4 != 0 {
		goto ae
	}
	if aj == 0 {
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d2+ak<<2)))
	cq = 0
	cr = 16
	aw = int32(uint32(av) >> (uint(cr) % 32))
	if aw != 0 {
		goto ag
	}
	cs = cq
ah:
	if aw != 0 {
		goto ai
	}
	ax = av
aj:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto ak
	}
	ct = 0
al:
	if ay != 0 {
		goto am
	}
	az = ax
an:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto ao
	}
	cu = 0
ap:
	if aA != 0 {
		goto aq
	}
	aB = az
ar:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto as
	}
	cv = 0
at:
	if aC != 0 {
		goto au
	}
	cw = aB
av:
	aD = ak<<5 | base.B2i32(av != cq) | cs | ct | cu | cv + base.B2i32(1 < uint32(cw))
h:
	if l1 <= aD {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	d5 = Fn6474(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto c
	}
ay:
	u = 2
	cy = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))))
	dn = 0
	if cz == 0 {
		goto aA
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto aB
	}
	ba = base.I64_extend_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto aC
	}
	cG = g
	dq = dn
aD:
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+cG<<2-4))))
	fa = base.I64_rem_u_s(e9|dq<<32, ba)
	dr = fa
aE:
	w = base.I32_wrap_i64(dr)
i:
	if w == -1 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(w)
	cH = cy + 1
	if l != cH {
		u = u + 2
		cy = cH
		goto az
	}
	k = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 2
	cI = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[51]))))
	if bk&base.B2i32(0 <= k) != 0 {
		goto aH
	}
aI:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+i))))
	cK = base.I32_rem_u_s(k+d9, aF)
	if l2 != 0 {
		goto aJ
	}
	if cK != 0 {
		goto j
	}
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < cL {
		goto aL
	}
	if cL != 1 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = eb
k:
	cM = aH + k
	if uint32(b7^-1) < uint32(cM) {
		goto aN
	}
	k = cM
	goto aF
b:
	m.StepsLeft = b - 1
	Fn11758(m, i, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if l6 != 0 {
		goto aO
	}
l:
	dg = c
	goto H
I:
	F = 128
	goto J
K:
	bc = 5
	goto L
M:
	bd = 3
	goto N
O:
	be = 64
	goto P
Q:
	bf = 1024
	goto R
S:
	bg = 384
	goto T
U:
	l = be
	goto V
aP:
	c = c7
	goto b
m:
	if l5 == 0 {
		goto d
	}
	c2 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch ew - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		c = c2
		goto b
	}
W:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[50]))))
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn6920(m, l0, l1, bl, bl, l6)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		c = n
		goto b
	}
	bm = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dy = Fn6529(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto n
	}
	c = bm
	goto b
aT:
	c = b2
	goto b
n:
	o = 2
	bn = 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))))
	di = 0
	if bo == 0 {
		goto aV
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		goto aW
	}
	a8 = base.I64_extend_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 1 {
		goto aX
	}
	bv = f
	dl = di
aY:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(bp+bv<<2-4))))
	e5 = base.I64_rem_u_s(e4|dl<<32, a8)
	dm = e5
aZ:
	q = base.I32_wrap_i64(dm)
o:
	if q == -1 {
		goto a0
	}
	*(*uint16)(unsafe.Add(a, uint32(o+i))) = uint16(q)
	bw = bn + 1
	if l != bw {
		o = o + 2
		bn = bw
		goto aU
	}
	j = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	bx = bi
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[51]))))
	if bk&base.B2i32(0 <= j) != 0 {
		goto a3
	}
a4:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(r+i))))
	bz = base.I32_rem_u_s(j+dC, G)
	if l2 != 0 {
		goto a5
	}
	if bz != 0 {
		goto p
	}
	bA = 2
a6:
	bB = bA + j
	if uint32(bB) <= uint32(dv^-1) {
		j = bB
		goto a1
	}
a7:
	b2 = 0
	b3 = 1
	m.StepsLeft = b - 1
	dI = Fn6920(m, l0, l1, b3, b3, l6)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		bm = b2
		goto aS
	}
	goto aT
aV:
	q = -1
	goto o
aW:
	q = 0
	goto o
aX:
	bq = f & 2147483646
	p = f<<2 + bp - 8
	br = f
	dj = di
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(p+4))))
	dk = 32
	e3 = base.I64_rem_u_s(e2|dj<<(uint(dk)%64), a8)
	a9 = base.I64_rem_u_s(e1|e3<<(uint(dk)%64), a8)
	bs = 2
	bt = br - bs
	bu = bq - bs
	if bu != 0 {
		bq = bu
		p = p - 8
		br = bt
		dj = a9
		goto a8
	}
	if f&1 == 0 {
		dm = a9
		goto aZ
	}
	bv = bt
	dl = a9
	goto aY
a0:
	c = 0
	goto b
a9:
	m.StepsLeft = b - 1
	dD = Fn6490(m, l0, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto ba
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = J - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dF&4 != 0 {
		goto bb
	}
	if J == 0 {
		goto bc
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(dH+K<<2)))
	bV = 0
	bW = 16
	X = int32(uint32(W) >> (uint(bW) % 32))
	if X != 0 {
		goto bd
	}
	bX = bV
be:
	if X != 0 {
		goto bf
	}
	Y = W
bg:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto bh
	}
	bY = 0
bi:
	if Z != 0 {
		goto bj
	}
	aa = Y
bk:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto bl
	}
	bZ = 0
bm:
	if ab != 0 {
		goto bn
	}
	ac = aa
bo:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto bp
	}
	b0 = 0
bq:
	if ad != 0 {
		goto br
	}
	b1 = ac
bs:
	ae = K<<5 | base.B2i32(W != bV) | bX | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
q:
	if ae == l1 {
		goto m
	}
	goto a7
r:
	goto a9
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < by {
		goto bt
	}
	if by != 1 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	H = dB
s:
	if uint32(H+j) < uint32(G*G) {
		goto r
	}
	goto a4
bt:
	H = -1
	goto s
bu:
	H = 0
	goto s
p:
	bC = bx - 1
	if bC != 0 {
		r = r + 2
		bx = bC
		goto a2
	}
	goto r
a5:
	if 2 <= uint32(bz) {
		goto p
	}
	bA = 4
	goto a6
ba:
	c = 0
	goto b
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bD {
		goto bv
	}
	bT = I
bw:
	if J != 0 {
		goto bx
	}
	bU = 0
by:
	ae = bU
	goto q
bv:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = dG
	s = K
	bE = I
	bF = bD
	bG = I
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto bA
	}
	N = -1
bB:
	bH = 0
	bI = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(bI) % 32))
	if P != 0 {
		goto bC
	}
	bJ = bH
bD:
	bK = 0
	if P != 0 {
		goto bE
	}
	Q = O
bF:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto bG
	}
	bL = bK
bH:
	if R != 0 {
		goto bI
	}
	S = Q
bJ:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto bK
	}
	bM = 0
bL:
	if T != 0 {
		goto bM
	}
	U = S
bN:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto bO
	}
	bN = 0
bP:
	if V != 0 {
		goto bQ
	}
	bO = U
bR:
	if s != 0 {
		goto bS
	}
	bP = bJ | base.B2i32(O != bK) | bL | bM | bN + base.B2i32(1 < uint32(bO))
bT:
	bQ = (N^-1)&32 + bE + bP
	bR = 1
	bS = bF - bR
	if bS != 0 {
		L = L + 4
		s = s - bR
		bE = bQ
		bF = bS
		bG = N
		goto bz
	}
	bT = bQ
	goto bw
bA:
	N = bG
	goto bB
bC:
	bJ = bI
	goto bD
bE:
	Q = P
	goto bF
bG:
	bL = 8
	goto bH
bI:
	S = R
	goto bJ
bK:
	bM = 4
	goto bL
bM:
	U = T
	goto bN
bO:
	bN = 2
	goto bP
bQ:
	bO = V
	goto bR
bS:
	bP = bH
	goto bT
bx:
	bU = bT
	goto by
bc:
	ae = 0
	goto q
bd:
	bX = bW
	goto be
bf:
	Y = X
	goto bg
bh:
	bY = 8
	goto bi
bj:
	aa = Z
	goto bk
bl:
	bZ = 4
	goto bm
bn:
	ac = ab
	goto bo
bp:
	b0 = 2
	goto bq
br:
	b1 = ad
	goto bs
c:
	if l6 != 0 {
		goto bU
	}
t:
	c = 0
	goto b
X:
	ag = -1
	goto g
Y:
	ag = 0
	goto g
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b6 {
		goto bV
	}
	if b6 != 1 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ah = dP
u:
	b7 = ah
	goto aa
bV:
	ah = -1
	goto u
bW:
	ah = 0
	goto u
ac:
	m.StepsLeft = b - 1
	dW = Fn6490(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto ad
	}
	goto c
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b8 {
		goto bX
	}
	co = ai
bY:
	if aj != 0 {
		goto bZ
	}
	cp = 0
b0:
	aD = cp
	goto h
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = d1
	t = ak
	b9 = ai
	ca = b8
	cb = ai
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto b2
	}
	am = -1
b3:
	cc = 0
	cd = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(cd) % 32))
	if ao != 0 {
		goto b4
	}
	ce = cc
b5:
	cf = 0
	if ao != 0 {
		goto b6
	}
	ap = an
b7:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto b8
	}
	cg = cf
b9:
	if aq != 0 {
		goto ca
	}
	ar = ap
cb:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto cc
	}
	ch = 0
cd:
	if as != 0 {
		goto ce
	}
	at = ar
cf:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto cg
	}
	ci = 0
ch:
	if au != 0 {
		goto ci
	}
	cj = at
cj:
	if t != 0 {
		goto ck
	}
	ck = ce | base.B2i32(an != cf) | cg | ch | ci + base.B2i32(1 < uint32(cj))
cl:
	cl = (am^-1)&32 + b9 + ck
	cm = 1
	cn = ca - cm
	if cn != 0 {
		al = al + 4
		t = t - cm
		b9 = cl
		ca = cn
		cb = am
		goto b1
	}
	co = cl
	goto bY
b2:
	am = cb
	goto b3
b4:
	ce = cd
	goto b5
b6:
	ap = ao
	goto b7
b8:
	cg = 8
	goto b9
ca:
	ar = aq
	goto cb
cc:
	ch = 4
	goto cd
ce:
	at = as
	goto cf
cg:
	ci = 2
	goto ch
ci:
	cj = au
	goto cj
ck:
	ck = cc
	goto cl
bZ:
	cp = co
	goto b0
af:
	aD = 0
	goto h
ag:
	cs = cr
	goto ah
ai:
	ax = aw
	goto aj
ak:
	ct = 8
	goto al
am:
	az = ay
	goto an
ao:
	cu = 4
	goto ap
aq:
	aB = aA
	goto ar
as:
	cv = 2
	goto at
au:
	cw = aC
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cx {
		goto cm
	}
	if cx != 1 {
		goto cn
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aE = d4
v:
	if uint32(bc) <= uint32(aE) {
		goto ay
	}
	goto ax
cm:
	aE = -1
	goto v
cn:
	aE = 0
	goto v
aA:
	w = -1
	goto i
aB:
	w = 0
	goto i
aC:
	cB = g & 2147483646
	v = g<<2 + cA - 8
	cC = g
	do = dn
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	dp = 32
	e8 = base.I64_rem_u_s(e7|do<<(uint(dp)%64), ba)
	bb = base.I64_rem_u_s(e6|e8<<(uint(dp)%64), ba)
	cD = 2
	cE = cC - cD
	cF = cB - cD
	if cF != 0 {
		cB = cF
		v = v - 8
		cC = cE
		do = bb
		goto co
	}
	if g&1 == 0 {
		dr = bb
		goto aE
	}
	cG = cE
	dq = bb
	goto aD
aN:
	m.StepsLeft = b - 1
	em = Fn6918(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto ab
	}
	goto c
cp:
	m.StepsLeft = b - 1
	ec = Fn6490(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l6 != 0 {
		goto cq
	}
w:
	if ec != 0 {
		goto m
	}
	c = 0
	goto b
x:
	goto cp
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cJ {
		goto cr
	}
	if cJ != 1 {
		goto cs
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aG = d8
y:
	if uint32(aG+k) < uint32(aF*aF) {
		goto x
	}
	goto aI
cr:
	aG = -1
	goto y
cs:
	aG = 0
	goto y
j:
	cN = cI - 1
	if cN != 0 {
		x = x + 2
		cI = cN
		goto aG
	}
	goto x
aJ:
	if uint32(cK) < 2 {
		goto aK
	}
	goto j
aL:
	aH = -1
	goto k
aM:
	aH = 0
	goto k
cq:
	cO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cO != 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cP = ee - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cP
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	y = *(*int32)(unsafe.Add(a, uint32(ef+cP<<2)))
	if uint32(aI) <= uint32(y) {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	z = aI - y
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aJ - z
	aK = 1
	cQ = (aJ - aK) & 15
	if z&aK == 0 {
		aM = z
		aN = cQ
		goto A
	}
	aL = 1
	cR = z - aL
	if aJ&15 != aL {
		aM = cR
		aN = cQ - aL
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eh
	aM = cR
	aN = 15
A:
	if aI == y+aK {
		goto z
	}
	cS = aM
	aO = aN
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto cv
	}
	aP = aO - 1
cw:
	if aP != 0 {
		goto cx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = el
	cT = 15
cy:
	cU = cS - 2
	if cU != 0 {
		cS = cU
		aO = cT
		goto cu
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = y
	goto w
ct:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cO - 1
	goto w
cv:
	ei = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ej
	aP = 15
	goto cw
cx:
	cT = aP - 1
	goto cy
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cV != 0 {
		goto cz
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cW
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	A = *(*int32)(unsafe.Add(a, uint32(ep+cW<<2)))
	if uint32(aQ) <= uint32(A) {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	B = aQ - A
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aR - B
	aS = 1
	cX = (aR - aS) & 15
	if B&aS == 0 {
		aU = B
		aV = cX
		goto C
	}
	aT = 1
	cY = B - aT
	if aR&15 != aT {
		aU = cY
		aV = cX - aT
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = er
	aU = cY
	aV = 15
C:
	if aQ == A+aS {
		goto B
	}
	cZ = aU
	aW = aV
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto cB
	}
	aX = aW - 1
cC:
	if aX != 0 {
		goto cD
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ev
	c0 = 15
cE:
	c1 = cZ - 2
	if c1 != 0 {
		cZ = c1
		aW = c0
		goto cA
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = A
	goto t
cz:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cV - 1
	goto t
cB:
	es = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = et
	aX = 15
	goto cC
cD:
	c0 = aX - 1
	goto cE
d:
	aY = d + 1
	if l2 == 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	eD = Fn6468(m, E, l0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto cG
	}
	c5 = F
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	m.StepsLeft = b - 1
	eF = Fn7255(m, l0, 1, l6, h, l5)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	switch eF + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	m.StepsLeft = b - 1
	eH = Fn7255(m, E, 1, l6, 0, l5)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	switch eH + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	if l5 == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch eJ - 1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
		c = h
		goto b
	}
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, l5)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		c = c2
		goto b
	}
	goto d
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32, int32, int32))(m, 0, d, ex)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto d
cF:
	aZ = 0
	m.StepsLeft = b - 1
	c4 = Fn7255(m, l0, F, l6, aZ, l5)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c4 == 0 {
		n = aZ
		d = aY
		goto f
	}
	if c4 == -1 {
		c = aZ
		goto b
	}
	c = 1
	goto b
cG:
	c = 0
	goto b
e:
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		c5 = c8
		goto cH
	}
	goto aP
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, 2, d, l5)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		c = h
		goto b
	}
	goto e
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c6 == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, 2, d, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto e
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if c9 != 0 {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	da = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = da
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	C = *(*int32)(unsafe.Add(a, uint32(eR+da<<2)))
	if uint32(a0) <= uint32(C) {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	D = a0 - C
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = a1 - D
	a2 = 1
	db = (a1 - a2) & 15
	if D&a2 == 0 {
		a4 = D
		a5 = db
		goto E
	}
	a3 = 1
	dc = D - a3
	if a1&15 != a3 {
		a4 = dc
		a5 = db - a3
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eT
	a4 = dc
	a5 = 15
E:
	if a0 == C+a2 {
		goto D
	}
	dd = a4
	a6 = a5
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto cM
	}
	a7 = a6 - 1
cN:
	if a7 != 0 {
		goto cO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eX
	de = 15
cP:
	df = dd - 2
	if df != 0 {
		dd = df
		a6 = de
		goto cL
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = C
	goto l
cK:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = c9 - 1
	goto l
cM:
	eU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eV
	a7 = 15
	goto cN
cO:
	de = a7 - 1
	goto cP
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, aO, k, d, aP, H, aQ, I, aR, e, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at, aS int32
	var g, aT, aU, au, aV, av, aW, aX, aw, aY, ax, aZ, c, ay, a0, az int32
	var a1, h, aA, aB, a2, w, i, a3, aC, a4, l, a5, x, a6, a7, a8 int32
	var n, a9, ba, bb, o, p, bc, bd, y, z, be, q, aD, bf, r, bg int32
	var bh, bi, bj, s, A, bk, bl, bm, t, bn, u, bo, bp, aE, bq, br int32
	var bs, bt, bu, aF, aG, bv, v, B, bw, bx, by, aH, bz, bA, C, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aI, bM, bN, bO, aJ, bP int32
	var D, bQ, bR, bS, bT, bU, aK, bV, bW, bX, aL, bY, bZ, b0, b1, E int32
	var b2, b3, b4, b5, aM, b6, b7, j, b8, aN, b9, ca, F int32
	G = 0
	aO = m.G0
	k = aO - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == G {
		goto o
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	J = 8617342
	m.StepsLeft = a - 1
	K = Fn23713(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn23715(m, e, J, K)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e+K))))
	O = base.B2i32(N != 46) & base.B2i32(N != 0)
q:
	if O == 0 {
		f = 1
		goto b
	}
	P = 8862953
	m.StepsLeft = a - 1
	Q = Fn23713(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	R = Fn23715(m, e, P, Q)
	b = m.M
	a = m.StepsLeft
	if R != 0 {
		goto r
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e+Q))))
	T = base.B2i32(S != 46) & base.B2i32(S != 0)
s:
	if T == 0 {
		f = 6
		goto b
	}
	U = 8834698
	m.StepsLeft = a - 1
	V = Fn23713(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn23715(m, e, U, V)
	b = m.M
	a = m.StepsLeft
	if W != 0 {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e+V))))
	Y = base.B2i32(X != 46) & base.B2i32(X != 0)
u:
	if Y == 0 {
		f = 2
		goto b
	}
	Z = 8882744
	m.StepsLeft = a - 1
	aa = Fn23713(m, Z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn23715(m, e, Z, aa)
	b = m.M
	a = m.StepsLeft
	if ab != 0 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e+aa))))
	ad = base.B2i32(ac != 46) & base.B2i32(ac != 0)
w:
	if ad == 0 {
		f = 8
		goto b
	}
	ae = 8847856
	m.StepsLeft = a - 1
	af = Fn23713(m, ae)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn23715(m, e, ae, af)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(e+af))))
	ai = base.B2i32(ah != 46) & base.B2i32(ah != 0)
y:
	if ai == 0 {
		f = 7
		goto b
	}
	aj = 8696921
	m.StepsLeft = a - 1
	ak = Fn23713(m, aj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn23715(m, e, aj, ak)
	b = m.M
	a = m.StepsLeft
	if al != 0 {
		goto z
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e+ak))))
	an = base.B2i32(am != 46) & base.B2i32(am != 0)
A:
	if an == 0 {
		f = 4
		goto b
	}
	ao = 8696967
	m.StepsLeft = a - 1
	ap = Fn23713(m, ao)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn23715(m, e, ao, ap)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(e+ap))))
	as = base.B2i32(ar != 46) & base.B2i32(ar != 0)
C:
	if as != 0 {
		goto D
	}
	f = 0
b:
	at = 0
	aS = m.G0
	g = aS - 48
	m.G0 = g
	if d == at {
		goto E
	}
	if l0 != 0 {
		c = l0
		goto i
	}
	m.StepsLeft = a - 1
	av = Fn6600(m, 45672184)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if av != 0 {
		c = av
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aw = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aw, 8877050)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, ax, ax)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	j = aw
d:
	m.G0 = g + 48
	F = j
j:
	m.G0 = k + 16
	m.StepsLeft = a
	return F
o:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, H, 8412793)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 124, I, I)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		F = H
		goto j
	}
a:
	m.StepsLeft = a
	return 0
D:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aN, 8412793)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = e
	m.StepsLeft = a - 1
	Fn11752(m, 34, 117, 8512693, k)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	F = aN
	goto j
p:
	O = L
	goto q
r:
	T = R
	goto s
t:
	Y = W
	goto u
v:
	ad = ab
	goto w
x:
	ai = ag
	goto y
z:
	an = al
	goto A
B:
	as = aq
	goto C
E:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 124, au, au)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = at
	goto d
i:
	switch f {
	case 0:
		goto F
	case 1, 2, 6:
		goto G
	default:
	case 4:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 167, aJ, aJ)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto K
	}
k:
	j = 0
	goto d
f:
	m.StepsLeft = a - 1
	Fn6871(m, t)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7789(m, l1, E)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 149, aM, aM)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	j = c
	goto d
L:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = d
	m.StepsLeft = a - 1
	Fn11752(m, 34, 119, 8512655, g)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = a - 1
	D = Fn6432(m, 22)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = D
	if D != 0 {
		goto M
	}
	aK = 0
N:
	m.StepsLeft = a - 1
	Fn6430(m, aK)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, aL, aL)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
F:
	aF = 59
	m.StepsLeft = a - 1
	aG = Fn23705(m, d, aF)
	b = m.M
	a = m.StepsLeft
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bv == aF {
		goto O
	}
	v = 0
P:
	if v == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	B = Fn6600(m, 45672024)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = B
	if B == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(b, uint32(B)+4))
	m.StepsLeft = a - 1
	Fn6625(m, bx)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn7440(m, v+1, l1)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(bA)+4)) = aH
	if aH == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	C = Fn6308(m, d, v-d)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	bC = Fn6575(m, C, 0)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(bE))) = bC
	m.StepsLeft = a - 1
	Fn11758(m, C, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(b, uint32(bG)))
	if bH != 0 {
		goto e
	}
m:
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6652(m, bI, 45672024)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 147, aI, aI)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
H:
	m.StepsLeft = a - 1
	t = Fn6600(m, 45637176)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if t == 0 {
		E = G
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn7788(m, l1, d)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if u == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	bs = Fn8514(m, t, u)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		E = u
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = t
	m.StepsLeft = a - 1
	Fn7789(m, l1, u)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
I:
	if l3 != 0 {
		goto R
	}
	z = 0
	be = m.G0
	q = be - 16
	m.G0 = q
	m.StepsLeft = a - 1
	aD = Fn8510(m, q, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if aD == 0 {
		s = z
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if r == 0 {
		s = z
		goto g
	}
	m.StepsLeft = a - 1
	bh = Fn6589(m, r, q, aD)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn6430(m, r)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	s = z
g:
	m.G0 = q + 16
	A = s
T:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8877050)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn11752(m, 34, 118, 8512655, g+16)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = a - 1
	ay = Fn6575(m, d, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ay == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	j = c
	goto d
R:
	az = 0
	a1 = m.G0
	h = a1 - 32
	m.G0 = h
	aA = 47
	m.StepsLeft = a - 1
	aB = Fn23705(m, d, aA)
	b = m.M
	a = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if a2 == aA {
		goto U
	}
	w = az
V:
	if w != 0 {
		goto W
	}
X:
	y = 0
n:
	m.G0 = h + 32
	A = y
	goto T
U:
	w = aB
	goto V
W:
	m.StepsLeft = a - 1
	i = Fn6307(m, d)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if i == 0 {
		y = az
		goto n
	}
	aC = i + (w - d)
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(aC))) = uint8(a4)
	m.StepsLeft = a - 1
	l = Fn8510(m, h, i)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l == 0 {
		goto Y
	}
	x = 0
	m.StepsLeft = a - 1
	a6 = Fn8510(m, h+l, aC+1)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a6 != l {
		goto Z
	}
	m.StepsLeft = a - 1
	n = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if n == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	ba = Fn6589(m, n, h, l<<1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		y = n
		goto n
	}
	o = x
	p = n
h:
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, p)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto X
Y:
	o = i
	p = 0
	goto h
Z:
	o = x
	p = 0
	goto h
aa:
	o = x
	p = 0
	goto h
S:
	s = r
	goto g
Q:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aE, 8693209)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = d
	m.StepsLeft = a - 1
	Fn11752(m, 34, 150, 8512508, g+32)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	E = aE
	goto f
O:
	v = aG
	goto P
M:
	m.StepsLeft = a - 1
	bR = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bS = Fn6427(m, D, d, bR)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aK = bU
	goto N
K:
	m.StepsLeft = a - 1
	Fn8489(m, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, c, G, s, t, d, l, n, i, H, I, o, J, K, L int32
	var e, N, u, j, O, P, p, Q, R, S, f, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, k, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, h, aW, aX, v, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, x, bm, bn, bo, bp, y, bq, z, br, bs, bt, bu, bv, bw int32
	var bx, by, A, bz, B, C, bA, D int32
	var E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, O, U, X, Z, ac, ae, ag, aj, am, ap, ar, at, av, az, aC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aJ, aM, aP, aR, aU, a2, a5, a8, ba, bh, br, bv, bx
	r = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	if l1 == r {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = G
h:
	if 0 < s {
		goto i
	}
j:
	m.G0 = c + 288
	m.StepsLeft = b
	return 1
g:
	s = -1
	goto h
i:
	t = l3 + 12
	d = l3 + 8
	l = l3 + 6
	n = l3 + 4
	i = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 9059171
	m.StepsLeft = b - 1
	H = Fn6354(m, l2, 9049990, c+256)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l1 == o)|base.B2i32(i < o) != 0 {
		e = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J <= i {
		e = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	e = L
e:
	if e == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N
m:
	if 0 < u {
		goto n
	}
o:
	C = i + 1
	if l1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = bA
q:
	if C < D {
		i = C
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	u = -1
	goto m
n:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 9059171
	m.StepsLeft = b - 1
	O = Fn6354(m, l2, 9049978, c+240)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	if base.B2i32(e == p)|base.B2i32(j < p) != 0 {
		f = p
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= j {
		f = 0
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
	f = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	A = j + 1
	if e == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	B = bz
x:
	if A < B {
		j = A
		goto r
	}
	goto o
b:
	m.StepsLeft = b - 1
	bx = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 9059171
	m.StepsLeft = b - 1
	ae = Fn6354(m, l2, 9049874, c+224)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	m.StepsLeft = b - 1
	ag = Fn6354(m, l2, 8511513, c+208)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn6342(m, l2, 9050410)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9059171
	m.StepsLeft = b - 1
	at = Fn6354(m, l2, 9042908, c+176)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9059171
	m.StepsLeft = b - 1
	av = Fn6354(m, l2, 9016742, c+160)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn7561(m, l2, k+4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	az = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aB != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9059171
	m.StepsLeft = b - 1
	aJ = Fn6354(m, l2, 9042933, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto B
	}
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9059171
	m.StepsLeft = b - 1
	aU = Fn6354(m, l2, 9050371, c+96)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 0
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aZ = Fn6642(m, c+280, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+280))
	if uint64(E) <= 2 {
		goto E
	}
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a4 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9059171
	m.StepsLeft = b - 1
	bc = Fn6354(m, l2, 9016679, c+48)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	q = h + 20
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bf = Fn6558(m, l2, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bh = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	bj = Fn6354(m, l2, 9016939, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		goto b
	}
	w = h + 28
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	x = Fn6581(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn7578(m, x, c+272, c+276)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	y = Fn8846(m, 0, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	br = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, q, w, t, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9059171
	m.StepsLeft = b - 1
	Z = Fn6354(m, l2, 9016530, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ac = Fn7497(m, l2, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9059171
	m.StepsLeft = b - 1
	U = Fn6354(m, l2, 9017099, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	X = Fn7497(m, l2, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 9059171
	m.StepsLeft = b - 1
	am = Fn6354(m, l2, 9050168, c+192)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ap = Fn8515(m, l2, ao, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9059171
	m.StepsLeft = b - 1
	aC = Fn6354(m, l2, 9017381, c+144)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	aF = Fn7562(m, l2, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9059171
	m.StepsLeft = b - 1
	aM = Fn6354(m, l2, 9017099, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aP = Fn7497(m, l2, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8849380)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 786690, v, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9059171
	a1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)<<2)+uint32(_consts[52])))
	m.StepsLeft = b - 1
	a2 = Fn6354(m, l2, a1, c+80)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9059171
	m.StepsLeft = b - 1
	a5 = Fn6354(m, l2, 9016398, c - -64)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	a8 = Fn6558(m, l2, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto H
d:
	m.StepsLeft = b - 1
	bt = Fn6338(m, l2, 9059145, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn7698(m, l2, w, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
w:
	B = -1
	goto x
p:
	D = -1
	goto q
}
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, p, c, w, ak, al, x, am, an, ao, ap, aq, i, y, z, A int32
	var j, B, q, k, ar, l, as, at, au, r, s, C, D, E, F, t int32
	var av, G, H, I, J, K, aw, ax, L, N, ay, az, aA, aB, O, u int32
	var aC, aD, aE, P, aF, aG, aH, f, g, Q, R, aI, S, T, aJ, e int32
	var aK, v, U, aL, aM, aN, n, V, aO, W, X, aP, aQ, aR, aS, aT int32
	var aU, Y, aV, aW, aX, Z, aY, aZ, aa, ab, a0, a1, a2, o, a3, ac int32
	var a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, af, h, bo, bp, ag, bq, br, bs, bt, ah int32
	var bu, bv, bw, d int32
	var ai int64
	_ = bm
	aj = m.G0
	p = aj - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6, 7, 8, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 28:
		goto n
	default:
	}
	switch l1 - 101 {
	case 0:
		goto o
	default:
	case 15:
		goto p
	case 16:
		goto q
	case 21:
		goto r
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ag == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bq = Fn6341(m, ag, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	d = bq
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b - 1
	bs = Fn6341(m, Z, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bv | bw&15
	d = bs
	goto a
n:
	m.StepsLeft = b - 1
	bm = Fn7834(m, l0, p+15, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 < af {
		goto u
	}
	h = af
v:
	if h == 0 {
		d = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, l3, bo+bp, h)
	d = h
	goto a
l:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bh = Fn6346(m, l3, bg, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if 0 < bh {
		goto w
	}
x:
	d = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aY <= 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ & -16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < aa {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	bb = Fn6341(m, ba, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be | bf&15
	d = bb
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aQ == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aR & -16
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	aT = Fn6341(m, aS, 101, l2, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aW | aX&15
	d = aT
	goto a
q:
	if l3 == 0 {
		f = l2
		g = l2
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aH
	g = l2
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 4097 {
		e = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == aI {
		e = R
		goto e
	}
	if l2 <= 0 {
		goto D
	}
	S = 0
	m.StepsLeft = b - 1
	T = Fn11754(m, l2, 9059171, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if T == 0 {
		d = S
		goto a
	}
	e = T
e:
	if g < 4097 {
		n = Q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == aK {
		n = Q
		goto c
	}
	v = 0
	m.StepsLeft = b - 1
	U = Fn11754(m, l2, 9059171, v)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if U != 0 {
		n = U
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == aM {
		d = v
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, e, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	d = v
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 <= aA {
		goto E
	}
	if l2 <= 0 {
		goto F
	}
	O = 0
	m.StepsLeft = b - 1
	u = Fn11754(m, l2, 9059171, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if u == 0 {
		d = O
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11758(m, aD, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	P = u
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 != 0 {
		goto H
	}
I:
	d = 1
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		d = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ay = Fn6341(m, N, 10, l2, l3)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = ay
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		d = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aw = Fn6341(m, K, 13, l2, l3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = aw
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i <= 0 {
		goto L
	}
	y = i & 3
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 0
	if 4 <= uint32(i) {
		goto M
	}
	C = j
	D = j
N:
	E = y
	F = C
	t = A + (D + z)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = F + base.B2i32(av == 10)
	H = 1
	I = E - H
	if I != 0 {
		E = I
		F = G
		t = t + H
		goto O
	}
	d = G
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = aq
	goto a
g:
	x = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < am {
		d = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	ao = Fn6341(m, an, 2, l2, l3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = ao
	goto a
f:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ak = Fn6341(m, w, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = ak
	goto a
P:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
L:
	d = 0
	goto a
M:
	B = j
	q = j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + (A + z)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 10
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	r = B + base.B2i32(ar == l) + base.B2i32(as == l) + base.B2i32(at == l) + base.B2i32(au == l)
	s = q + 4
	if i&2147483644 != s {
		B = r
		q = s
		goto Q
	}
	if y == 0 {
		d = r
		goto a
	}
	C = r
	D = s
	goto N
K:
	d = 0
	goto a
J:
	d = 0
	goto a
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = aB
	goto G
F:
	d = 0
	goto a
H:
	base.MemoryCopy(m, P, l3, l2)
	goto I
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = l2
	g = aG
	goto d
D:
	d = 0
	goto a
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != V {
		goto R
	}
S:
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == n {
		d = W
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, X, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	d = W
	goto a
R:
	m.StepsLeft = b - 1
	Fn11758(m, V, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto S
B:
	d = 0
	goto a
y:
	d = 0
	goto a
z:
	ab = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	o = Fn6338(m, a0, a1+a2, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a5 | a6&15
	if o <= 0 {
		d = o
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + o
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8 - o
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a9 & -16
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < ad {
		ab = ad
		goto T
	}
	goto A
w:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bk = Fn6346(m, l3, bj, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if 0 < bk {
		d = 1
		goto a
	}
	goto x
u:
	h = l2
	goto v
s:
	d = 0
	goto a
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, ap, l, r, aq, ar, as, at, g, G, H, au, av, aw int32
	var ax, I, w, ay, n, h, az, aA, aB, aC, J, K, aD, aE, aF, aG int32
	var L, x, aH, aI, aJ, aK, N, O, P, Q, R, aL, aM, aN, aO, S int32
	var s, aP, T, o, U, aQ, aR, aS, aT, V, W, e, y, aU, aV, aW int32
	var aX, X, Y, Z, aa, ab, aY, aZ, a0, a1, ac, z, i, c, d, a2 int32
	var a3, a4, a5, ad, ae, A, a6, a7, a8, a9, t, B, C, ba, bb, bc int32
	var bd, af, u, ag, p, ah, ai, be, aj, bf, bg, ak, bh, bi, bj, D int32
	var v, bk, bl, bm, bn, bo, bp, bq, q, br, bs, bt, bu, al, bv, bw int32
	var am, bx, by, f, bz, bA, an, j int32
	var bB, bC, bD, ao, bE, bF, bG, bH, bI int64
	k = 0
	if base.B2i32(uint32(l5) < 16)|base.B2i32(uint32(l3) < uint32(l5)) != 0 {
		j = k
		goto c
	}
	if l1 != 0 {
		goto h
	}
	an = l5
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	j = 1
c:
	m.StepsLeft = b
	return j
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&16 != 0 {
		j = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E&2 != 0 {
		goto j
	}
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		j = k
		goto c
	}
b:
	if f == 0 {
		j = k
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bA = bz | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bA)
	an = f
	goto i
j:
	switch F {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
	default:
		j = k
		goto c
	}
	aP = m.G0
	T = 16
	o = aP - T
	m.G0 = o
	if l5 == T {
		goto p
	}
	W = l5 & 15
	if W != 0 {
		goto q
	}
	e = 16
r:
	y = l5 - e
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, y)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		z = 0
		goto f
	}
	X = 16 - e
	if X != 0 {
		goto s
	}
t:
	Y = 0
	Z = base.B2i32(e == Y)
	if Z == Y {
		goto u
	}
v:
	aa = l1 + y
	ab = aa - 16
	if Z == 0 {
		goto w
	}
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ab, o, 16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto y
	}
	ac = 0
z:
	z = ac
f:
	m.G0 = o + 16
	f = z
	goto b
o:
	ay = m.G0
	n = ay - 16
	m.G0 = n
	h = l5 & 15
	if h == 0 {
		goto A
	}
	if l5 == 16 {
		goto B
	}
	x = l5 & -16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		s = 0
		goto e
	}
	N = 16 - h
	if N != 0 {
		goto C
	}
D:
	O = 0
	P = base.B2i32(h == O)
	if P == O {
		goto E
	}
F:
	Q = l1 + x
	R = Q - 16
	if P == 0 {
		goto G
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, R, n, 16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto I
	}
	S = 0
J:
	s = S
e:
	m.G0 = n + 16
	f = s
	goto b
n:
	ap = m.G0
	l = ap - 16
	m.G0 = l
	r = l5 & -16
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto K
	}
	g = l5 & 15
	if g == 0 {
		w = r
		goto g
	}
	G = 16 - g
	if G != 0 {
		goto L
	}
M:
	if g != 0 {
		goto N
	}
O:
	H = 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+r+g-H, l, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto P
	}
	I = 0
Q:
	w = I
g:
	m.G0 = l + 16
	f = w
	goto b
a:
	m.StepsLeft = b
	return 0
K:
	w = 0
	goto g
L:
	base.MemoryFill(m, g+l, int32(0), G)
	goto M
N:
	base.MemoryCopy(m, l, r+l4, g)
	goto O
P:
	I = l5
	goto Q
A:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto R
	}
	J = 0
S:
	s = J
	goto e
R:
	J = l5
	goto S
B:
	K = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto T
	}
	L = 0
U:
	s = L
	goto e
T:
	L = K
	goto U
C:
	base.MemoryFill(m, h+n, int32(0), N)
	goto D
E:
	base.MemoryCopy(m, n, l4+x, h)
	goto F
G:
	base.MemoryCopy(m, Q, R, h)
	goto H
I:
	S = l5
	goto J
p:
	U = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, U)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto V
	}
	V = 0
W:
	z = V
	goto f
V:
	V = U
	goto W
q:
	e = W
	goto r
s:
	base.MemoryFill(m, e+o, int32(0), X)
	goto t
u:
	base.MemoryCopy(m, o, l4+y, e)
	goto v
w:
	base.MemoryCopy(m, aa, ab, e)
	goto x
y:
	ac = l5
	goto z
m:
	m.StepsLeft = b - 1
	bx = Fn8966(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto b
l:
	if l5&15 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bv = Fn8966(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = bv
Y:
	f = am
	goto b
k:
	i = m.G0
	c = i + -64
	m.G0 = c
	d = l5 & 15
	if d == 0 {
		goto Z
	}
	ae = d | 16
	if ae != l5 {
		goto aa
	}
	t = l1
	B = l4
ab:
	C = B + d
	bB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, C, 16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto ac
	}
	if d != 0 {
		goto ad
	}
ae:
	af = 16 - d
	if af != 0 {
		goto af
	}
ag:
	u = l0 + 32
	ag = 0
	if d != 1 {
		goto ah
	}
	v = ag
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+-32+v))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(t+16+v))) = uint8(bm)
aj:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(u))) = bG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, i+-32, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto ak
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
	q = l5
d:
	m.G0 = c - -64
	f = q
	goto b
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto al
	}
	ad = 0
am:
	q = ad
	goto d
al:
	ad = l5
	goto am
aa:
	A = l5 - ae
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		t = l1 + A
		B = l4 + A
		goto ab
	}
	q = 0
	goto d
ac:
	q = 0
	goto d
ad:
	base.MemoryCopy(m, i+-32, B, d)
	goto ae
af:
	base.MemoryCopy(m, i+-32+d, c+d, af)
	goto ag
ah:
	p = ag
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = t + p
	ai = c + p
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = i + -32 + p
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(ah+16))) = uint8(bg)
	ak = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ak))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ak))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(ah+17))) = uint8(bj)
	D = p + 2
	if l5&14 != D {
		p = D
		goto an
	}
	if l5&1 == 0 {
		goto aj
	}
	v = D
	goto ai
ak:
	q = 0
	goto d
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto ao
	}
	al = 0
ap:
	am = al
	goto Y
ao:
	al = l5
	goto ap
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, as, f, at, au, av, aw, ax, ay, G, az, aA, aB, aC, aD, aE int32
	var aF, aG, H, aH, aI, aJ, aK, I, aL, u, aM, aN, J, aO, v, w int32
	var aP, aQ, K, aR, x, aS, aT, aU, L, aV, aW, aX, y, N, O, P int32
	var Q, R, S, T, U, V, aY, d, W, X, z, A, Y, aZ, a0, Z int32
	var a1, aa, a2, a3, g, a4, l, a5, a6, a7, B, ab, ac, ad, C, a8 int32
	var a9, ba, bb, D, ae, r, bc, bd, be, h, i, bf, bg, af, bh, ag int32
	var bi, ah, bj, bk, ai, aj, ak, al, bl, o, am, an, bm, ao, bn, ap int32
	var bo, p, bp, k, bq, q, br, bs, bt, bu, bv, s, n, t, bw, bx int32
	var by, bz, E, bA, bB, aq, bC, bD, ar, bE, bF, e, bG, bH, bI, F int32
	var bJ, j int32
	c = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	m.StepsLeft = a - 1
	at = Fn9736(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		j = c
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if av == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aw == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 198, G, G)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
f:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aB != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aD != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aE == 0 {
		goto g
	}
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 115, H, H)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = c
	goto c
g:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aI == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if u == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if v != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 144, K, K)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = c
	goto c
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 132, I, I)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = c
	goto c
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 129, J, J)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = c
	goto c
o:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if uint32(aS) < 1073741824 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659541)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 200, L, L)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = c
	goto c
m:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w != 0 {
		goto o
	}
	goto n
h:
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if aW != 0 {
		goto p
	}
	y = 0
q:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	aY = m.G0
	d = aY - 48
	m.G0 = d
	W = 0
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = W
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = W
	if uint32(y) <= 16777215 {
		goto r
	}
	af = c
s:
	m.G0 = d + 48
	if af == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+4))
	al = *(*int32)(unsafe.Add(b, uint32(f)+12))
	bl = m.G0
	o = bl + -64
	m.G0 = o
	am = 1073741824
	an = 0
	if base.B2i32(base.B2i32(uint32(am) < uint32(ai))|base.B2i32(uint32(am) < uint32(ak)) == an)&base.B2i32(3221225471 < uint32(l2-1073741825)) == an {
		goto u
	}
	m.StepsLeft = a - 1
	p = Fn8593(m, u)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p <= 0 {
		goto v
	}
	m.StepsLeft = a - 1
	k = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if k == 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	bs = Fn8452(m, q, u)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(al))) = 16777216
	m.StepsLeft = a - 1
	bu = Fn8461(m, k, q)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto z
	}
	s = l1
	n = l2
	t = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bw = Fn8454(m, k, bk, ai)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	by = Fn8454(m, k, aj, ak)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto C
	}
	if uint32(p) <= uint32(n) {
		goto D
	}
	aq = 0
	m.StepsLeft = a - 1
	bC = Fn8456(m, k, o, aq)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		e = aq
		goto b
	}
	if n != 0 {
		goto E
	}
F:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn8447(m, k)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, q)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, o, 64)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	F = e
i:
	m.G0 = o - -64
	m.StepsLeft = a - 1
	Fn11758(m, aj, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = F
	goto c
p:
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	y = aX
	goto q
r:
	X = 12
	z = d + X
	A = 0
	Y = y << 3
	m.StepsLeft = a - 1
	aZ = Fn9740(m, z, A, A, v, w, N, O, x, P, Q, R, S, T, U, V, Y, A)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		h = c
		i = c
		goto d
	}
	Z = d + 40
	if Z == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	*(*int32)(unsafe.Add(b, uint32(Z))) = a1
	aa = 1
H:
	if aa == 0 {
		h = c
		i = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn6714(m, z)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	g = Fn11755(m, a3, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	l = d + 12
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	a6 = Fn9740(m, l, g, a5, v, w, N, O, x, P, Q, R, S, T, U, V, Y, d+44)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		h = c
		i = g
		goto d
	}
	B = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ab == B {
		goto J
	}
	C = ab
K:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+24)))
	if a8&1 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l)+8))
	D = C + bb
j:
	ae = D
M:
	if ae != g {
		h = c
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if r == 0 {
		h = c
		i = g
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bc != 4 {
		h = c
		i = g
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(r)+1)))
	if bd != 4 {
		h = c
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f+X))) = r + 2
	be = *(*int32)(unsafe.Add(b, uint32(d)+40))
	*(*int32)(unsafe.Add(b, uint32(f+4))) = be
	*(*int32)(unsafe.Add(b, uint32(f+8))) = g
	h = 1
	i = 0
d:
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6714(m, d+12)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = h
	goto s
G:
	aa = 0
	goto H
I:
	h = c
	i = 0
	goto d
J:
	ac = *(*int32)(unsafe.Add(b, uint32(l)))
	if ac == 0 {
		D = B
		goto j
	}
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	if ad == 0 {
		D = B
		goto j
	}
	C = ad
	goto K
L:
	a9 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	ba = *(*int32)(unsafe.Add(b, uint32(l)+8))
	ae = C + a9 - ba
	goto M
t:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ag, 8659541)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 141, ah, ah)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = ag
	goto c
u:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ao, 8609819)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 142, ap, ap)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = ao
	goto i
v:
	F = 0
	goto i
w:
	e = 0
	goto b
x:
	e = 0
	goto b
y:
	e = 0
	goto b
z:
	e = 0
	goto b
N:
	e = E
	goto b
B:
	e = 0
	goto b
C:
	e = 0
	goto b
O:
	ar = 16711935
	*(*int32)(unsafe.Add(b, uint32(al))) = base.I32_rotr(t, int32(24))&ar | base.I32_rotr(t&ar, int32(8))
	m.StepsLeft = a - 1
	bE = Fn8461(m, k, q)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		s = s + p
		n = n - p
		t = t + 1
		goto A
	}
	goto N
D:
	E = 0
	m.StepsLeft = a - 1
	bA = Fn8456(m, k, s, E)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		e = E
		goto b
	}
	if n != p {
		goto O
	}
	e = 1
	goto b
E:
	base.MemoryCopy(m, s, o, n)
	goto F
}
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a0, a1, cp, a2, cq, K, cr, L, a3, Z, cs, ct, cu, a4, cv int32
	var cw, cx, cy, a5, N, a6, cz, O, H, y, aa, ab, ac, cA, a7, cB int32
	var ad, P, a8, a9, ba, ae, bb, bc, af, ag, bd, be, ah, ai, bf, aj int32
	var ak, bg, al, am, bh, bi, bj, bk, bl, bm, bn, bo, cC, an, bp, bq int32
	var ao, br, ap, aq, bs, ar, as, bt, at, au, bu, bv, av, cD, v, x int32
	var cE, bw, cF, bx, by, c, cG, aw, bz, cH, bA, u, cI, bB, bC, d int32
	var cJ, cK, bD, cL, ax, cM, e, cN, bE, f, cO, g, cP, w, h, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bF, bG, c1, bH, bI, c2 int32
	var c3, bJ, bK, ay, bL, Q, c4, c5, c6, c7, az, aA, bM, bN, aB, bO int32
	var bP, c8, bQ, bR, bS, bT, bU, I, bV, bW, c9, bX, da, db, aC, dc int32
	var dd, de, aD, R, df, dg, dh, z, t, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, J, bY, S, bZ, T, dt, U, du, b0, dv, dw, b1 int32
	var dx, dy, b2, dz, dA, aE, aF, aG, b3, aH, aI, b4, b5, dB, dC, b6 int32
	var aJ, b7, b8, b9, V, W, ca, cb, cc, cd, ce, j, k, l, n, o int32
	var p, q, r, dD, dE, cf, dF, A, B, C, D, E, F, G, aK, cg int32
	var aL, aM, i, aN, aO, aP, aQ, aR, dG, dH, dI, dJ, ch, dK, ci, aS int32
	var dL, X, aT, Y, aU, cj, aV, ck, dM, dN, aW, aX, cl, aY, dO, dP int32
	var aZ, dQ, dR, cm, cn, dS, dT, dU, co int32
	s = 0
	a0 = l0 + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == s {
		goto k
	}
	K = a1
l:
	if l1 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 0
	cz = m.G0
	O = cz - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l4
	H = *(*int32)(unsafe.Add(a, uint32(N)+12))
	y = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if y != 0 {
		goto n
	}
	v = a6
o:
	m.StepsLeft = b - 1
	x = Fn8593(m, K)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+48))
	cF = *(*int32)(unsafe.Add(a, uint32(N)+52))
	bx = 0
	if base.B2i32(v == bx)|base.B2i32(x <= bx) != 0 {
		A = a6
		B = s
		C = s
		D = s
		E = s
		F = s
		G = s
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	c = Fn6673(m, 0, O+12, l5, 45753912)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aw = 104
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cH != x {
		V = aw
		W = c
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cI) < uint32(u) {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	m.StepsLeft = b - 1
	d = Fn6440(m, bw)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6445(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn6447(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn6447(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if ax == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	e = Fn11755(m, u, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bE = v << 1
	m.StepsLeft = b - 1
	f = Fn11755(m, bE, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11755(m, x, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	if g == 0 {
		goto x
	}
	w = 0
	m.StepsLeft = b - 1
	h = Fn8066(m, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if h == 0 {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cT = Fn8081(m, H, h, cR, cS, d)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	cW = Fn8088(m, H, h, 0, h, cV, d)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cY = Fn8083(m, H, h, bD, ax, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto B
	}
	if v < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	c0 = Fn6522(m, bD, f, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bF = c0
D:
	if bF < 0 {
		goto E
	}
	bG = v + f
	if v < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	c1 = Fn6522(m, ax, bG, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bH = c1
G:
	if bH < 0 {
		goto H
	}
	bI = 0
	m.StepsLeft = b - 1
	c2 = Fn8343(m, e, u, f, bE, bI, bI, K, bw, cF)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto I
	}
	if u == 0 {
		j = w
		k = aw
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	bJ = u & 3
	bK = 0
	if 4 <= uint32(u) {
		goto J
	}
	bM = w
	bN = bK
K:
	aB = bM + e
	bO = bN
	bP = bJ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bQ = c8 | bO
	bR = 1
	bS = bP - bR
	if bS != 0 {
		aB = aB + bR
		bO = bQ
		bP = bS
		goto L
	}
	bT = bQ
M:
	if bT&255 == 0 {
		goto N
	}
	bU = 0
	if u != 1 {
		goto O
	}
	R = bU
P:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(R+bC))))
	dh = df ^ dg
	*(*uint8)(unsafe.Add(a, uint32(l1+R))) = uint8(dh)
Q:
	z = 524294
	m.StepsLeft = b - 1
	t = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if t == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	dj = Fn8452(m, t, K)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dl = Fn8454(m, t, f, v)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dn = Fn8454(m, t, l1, u)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dp = Fn8454(m, t, bG, v)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dr = Fn8455(m, t, g, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	J = 0
	if x == J {
		goto S
	}
	bY = x & 3
	if 4 <= uint32(x) {
		goto T
	}
	aG = J
	b3 = J
U:
	aH = g + aG
	aI = bB + aG
	b4 = b3
	b5 = bY
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = dB ^ dC | b4
	aJ = 1
	b7 = b5 - aJ
	if b7 != 0 {
		aH = aH + aJ
		aI = aI + aJ
		b4 = b6
		b5 = b7
		goto V
	}
	b8 = b6
W:
	b9 = b8 & 255
X:
	if b9 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	aL = t
	aM = 1
	i = d
	aN = e
	aO = h
	aP = c
	aQ = f
	aR = g
e:
	m.StepsLeft = b - 1
	Fn11758(m, aN, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, aQ, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, aR, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8063(m, aO)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
f:
	m.StepsLeft = b - 1
	Fn6444(m, i)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6652(m, aP, 45753912)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8447(m, aL)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.G0 = O + 16
	co = aM
aa:
	m.StepsLeft = b
	return co
k:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a2 = Fn8896(m, a0, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a2 == 0 {
		co = s
		goto aa
	}
	K = a2
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	cr = m.G0
	L = cr - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l4
	a3 = 0
	m.StepsLeft = b - 1
	Z = Fn6673(m, a3, L+12, l5, 45753912)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if Z == 0 {
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cx
	m.StepsLeft = b - 1
	Fn6652(m, Z, 45753912)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a5 = 1
ac:
	m.G0 = L + 16
	m.StepsLeft = b
	return base.B2i32(a5 != 0)
ab:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8655427)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 53, 104, a4, a4)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = a3
	goto ac
n:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = ab - 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if cA&4 != 0 {
		goto ad
	}
	if ab == 0 {
		goto ae
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(cC+ac<<2)))
	bp = 0
	bq = 16
	ao = int32(uint32(an) >> (uint(bq) % 32))
	if ao != 0 {
		goto af
	}
	br = bp
ag:
	if ao != 0 {
		goto ah
	}
	ap = an
ai:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto aj
	}
	bs = 0
ak:
	if aq != 0 {
		goto al
	}
	ar = ap
am:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto an
	}
	bt = 0
ao:
	if as != 0 {
		goto ap
	}
	at = ar
aq:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ar
	}
	bu = 0
as:
	if au != 0 {
		goto at
	}
	bv = at
au:
	av = ac<<5 | base.B2i32(an != bp) | br | bs | bt | bu + base.B2i32(1 < uint32(bv))
g:
	cD = base.I32_div_s(av+7, int32(8))
	v = cD
	goto o
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < a7 {
		goto av
	}
	bn = aa
aw:
	if ab != 0 {
		goto ax
	}
	bo = 0
ay:
	av = bo
	goto g
av:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = cB
	P = ac
	a8 = aa
	a9 = a7
	ba = aa
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto aA
	}
	ae = -1
aB:
	bb = 0
	bc = 16
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = int32(uint32(af) >> (uint(bc) % 32))
	if ag != 0 {
		goto aC
	}
	bd = bb
aD:
	be = 0
	if ag != 0 {
		goto aE
	}
	ah = af
aF:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto aG
	}
	bf = be
aH:
	if ai != 0 {
		goto aI
	}
	aj = ah
aJ:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto aK
	}
	bg = 0
aL:
	if ak != 0 {
		goto aM
	}
	al = aj
aN:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto aO
	}
	bh = 0
aP:
	if am != 0 {
		goto aQ
	}
	bi = al
aR:
	if P != 0 {
		goto aS
	}
	bj = bd | base.B2i32(af != be) | bf | bg | bh + base.B2i32(1 < uint32(bi))
aT:
	bk = (ae^-1)&32 + a8 + bj
	bl = 1
	bm = a9 - bl
	if bm != 0 {
		ad = ad + 4
		P = P - bl
		a8 = bk
		a9 = bm
		ba = ae
		goto az
	}
	bn = bk
	goto aw
aA:
	ae = ba
	goto aB
aC:
	bd = bc
	goto aD
aE:
	ah = ag
	goto aF
aG:
	bf = 8
	goto aH
aI:
	aj = ai
	goto aJ
aK:
	bg = 4
	goto aL
aM:
	al = ak
	goto aN
aO:
	bh = 2
	goto aP
aQ:
	bi = am
	goto aR
aS:
	bj = bb
	goto aT
ax:
	bo = bn
	goto ay
ae:
	av = 0
	goto g
af:
	br = bq
	goto ag
ah:
	ap = ao
	goto ai
aj:
	bs = 8
	goto ak
al:
	ar = aq
	goto am
an:
	bt = 4
	goto ao
ap:
	at = as
	goto aq
ar:
	bu = 2
	goto as
at:
	bv = au
	goto au
c:
	aK = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg == aK {
		aL = A
		aM = aK
		i = B
		aN = C
		aO = D
		aP = E
		aQ = F
		aR = G
		goto e
	}
	base.MemoryFill(m, l1, int32(0), cg)
	aL = A
	aM = aK
	i = B
	aN = C
	aO = D
	aP = E
	aQ = F
	aR = G
	goto e
p:
	base.MemoryFill(m, l1, int32(255), by)
	goto q
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8433615)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = b - 1
	Fn11752(m, 53, k, cf, cf)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	A = j
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	goto c
h:
	j = 0
	k = cb
	l = cc
	n = s
	o = ce
	p = cd
	q = s
	r = s
	goto b
d:
	ca = 0
	cb = V
	cc = ca
	cd = W
	ce = ca
	goto h
r:
	V = 100
	W = 0
	goto d
s:
	V = 107
	W = c
	goto d
t:
	V = 524291
	W = c
	goto d
u:
	cb = 524291
	cc = d
	cd = c
	ce = 0
	goto h
v:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
w:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
x:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
y:
	j = w
	k = 524304
	l = d
	n = e
	o = 0
	p = c
	q = f
	r = g
	goto b
z:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
A:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
B:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
C:
	bF = -1
	goto D
E:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
F:
	bH = -1
	goto G
H:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
I:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
J:
	ay = w
	bL = bK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ay + e
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = c4 | (c5 | (c6 | (c7 | bL)))
	aA = ay + 4
	if u&-4 != aA {
		ay = aA
		bL = az
		goto aU
	}
	if bJ == 0 {
		bT = az
		goto M
	}
	bM = aA
	bN = az
	goto K
N:
	j = 0
	k = aw
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
O:
	I = bU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = l1 + I
	bW = I + e
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = I + bC
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	db = c9 ^ da
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(db)
	aC = 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aC))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bX+aC))))
	de = dc ^ dd
	*(*uint8)(unsafe.Add(a, uint32(bV+aC))) = uint8(de)
	aD = I + 2
	if u&-2 != aD {
		I = aD
		goto aV
	}
	if u&1 == 0 {
		goto Q
	}
	R = aD
	goto P
R:
	j = 0
	k = z
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
S:
	b9 = 0
	goto X
T:
	S = J
	bZ = J
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = g + S
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = bB + S
	du = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b0 = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(T+b0))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(U+b0))))
	b1 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T+b1))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(U+b1))))
	b2 = 3
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(T+b2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U+b2))))
	aE = bZ | (dt ^ du) | (dv ^ dw) | (dx ^ dy) | (dz ^ dA)
	aF = S + 4
	if x&-4 != aF {
		S = aF
		bZ = aE
		goto aW
	}
	if bY == 0 {
		b8 = aE
		goto W
	}
	aG = aF
	b3 = aE
	goto U
Y:
	j = t
	k = 102
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ch != 0 {
		goto aX
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = dK - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = *(*int32)(unsafe.Add(a, uint32(dL+ci<<2)))
	if uint32(aS) <= uint32(X) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = aS - X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT - Y
	aU = 1
	cj = (aT - aU) & 15
	if Y&aU == 0 {
		aW = Y
		aX = cj
		goto j
	}
	aV = 1
	ck = Y - aV
	if aT&15 != aV {
		aW = ck
		aX = cj - aV
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dN
	aW = ck
	aX = 15
j:
	if aS == X+aU {
		goto i
	}
	cl = aW
	aY = aX
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto aZ
	}
	aZ = aY - 1
a0:
	if aZ != 0 {
		goto a1
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dR
	cm = 15
a2:
	cn = cl - 2
	if cn != 0 {
		cl = cn
		aY = cm
		goto aY
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = X
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ch - 1
	goto f
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dP
	aZ = 15
	goto a0
a1:
	cm = aZ - 1
	goto a2
}
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kW, c, eT, kX, h, kY, eU, kZ, n, V, W, X, k0, eV, k1, Y int32
	var F, eW, eX, eY, Z, eZ, e0, aa, ab, e1, e2, ac, ad, e3, ae, af int32
	var e4, ag, ah, e5, e6, e7, e8, e9, fa, fb, fc, k2, ai, fd, fe, aj int32
	var ff, ak, al, fg, am, an, fh, ao, ap, fi, fj, aq, k3, j, k4, k5 int32
	var k6, fk, k7, o, ar, as, at, k8, fl, k9, au, G, fm, fn, fo, av int32
	var fp, fq, aw, ax, fr, fs, ay, az, ft, aA, aB, fu, aC, aD, fv, fw int32
	var fx, fy, fz, fA, fB, fC, la, aE, fD, fE, aF, fF, aG, aH, fG, aI int32
	var aJ, fH, aK, aL, fI, fJ, aM, lb, fK, fL, lc, ld, fM, fN, fO, le int32
	var lf, lg, p, aN, aO, aP, lh, fP, li, aQ, H, fQ, fR, fS, aR, fT int32
	var fU, aS, aT, fV, fW, aU, aV, fX, aW, aX, fY, aY, aZ, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, lj, a0, f7, f8, a1, f9, a2, a3, ga, a4, a5 int32
	var gb, a6, a7, gc, gd, a8, lk, q, r, a9, ba, bb, ll, ge, lm, bc int32
	var I, gf, gg, gh, bd, gi, gj, be, bf, gk, gl, bg, bh, gm, bi, bj int32
	var gn, bk, bl, gp, gq, gr, gs, gt, gu, gv, gw, ln, bm, gx, gy, bn int32
	var gz, bo, bp, gA, bq, br, gB, bs, bt, gC, gD, bu, lo, s, bv, bw int32
	var bx, lp, gE, lq, by, J, gF, gG, gH, bz, gI, gJ, bA, bB, gK, gL int32
	var bC, bD, gM, bE, bF, gN, bG, bH, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var lr, bI, gW, gX, bJ, gY, bK, bL, gZ, bM, bN, g0, bO, bP, g1, g2 int32
	var bQ, ls, t, bR, bS, bT, lt, g3, lu, bU, K, g4, g5, g6, bV, g7 int32
	var g8, bW, bX, g9, ha, bY, bZ, hb, b0, b1, hc, b2, b3, hd, he, hf int32
	var hg, hh, hi, hj, hk, lv, b4, hl, hm, b5, hn, b6, b7, ho, b8, b9 int32
	var hp, ca, cb, hq, hr, cc, lw, u, cd, ce, cf, lx, hs, ly, cg, L int32
	var ht, hu, hv, ch, hw, hx, ci, cj, hy, hz, ck, cl, hA, cm, cn, hB int32
	var co, cp, hC, hD, hE, hF, hG, hH, hI, hJ, lz, cq, hK, hL, cr, hM int32
	var cs, ct, hN, cu, cv, hO, cw, cx, hP, hQ, cy, lA, lB, lC, hR, lD int32
	var N, lE, lF, cz, lG, v, hS, hT, lH, lI, w, cA, cB, cC, lJ, hU int32
	var lK, cD, O, hV, hW, hX, cE, hY, hZ, cF, cG, h0, h1, cH, cI, h2 int32
	var cJ, cK, h3, cL, cM, h4, h5, h6, h7, h8, h9, ia, ib, lL, cN, ic int32
	var id, cO, ie, cP, cQ, ig, cR, cS, ih, cT, cU, ii, ij, e, x, cV int32
	var cW, cX, lM, ik, lN, cY, P, il, im, in, cZ, io, ip, c0, c1, iq int32
	var ir, c2, c3, is, c4, c5, it, c6, c7, iu, iv, iw, ix, iy, iz, iA int32
	var iB, lO, c8, iC, iD, c9, iE, da, db, iF, dc, dd, iG, de, df, iH int32
	var iI, dg, y, dh, di, dj, lP, iJ, lQ, dk, Q, iK, iL, iM, dl, iN int32
	var iO, dm, dn, iP, iQ, do, dp, iR, dq, dr, iS, ds, dt, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, lR, du, i1, i2, dv, i3, dw, dx, i4, dy, dz int32
	var i5, dA, dB, i6, i7, dC, z, dD, dE, dF, lS, i8, lT, dG, R, i9 int32
	var ja, jb, dH, jc, jd, dI, dJ, je, jf, dK, dL, jg, dM, dN, jh, dO int32
	var dP, ji, jj, jk, jl, jm, jn, jo, jp, lU, dQ, jq, jr, dR, js, dS int32
	var dT, jt, dU, dV, ju, dW, dX, jv, jw, dY, jx, A, dZ, d0, d1, lV int32
	var jy, lW, d2, S, jz, jA, jB, d3, jC, jD, d4, d5, jE, jF, d6, d7 int32
	var jG, d8, d9, jH, ea, eb, jI, jJ, jK, jL, jM, jN, jO, jP, lX, ec int32
	var jQ, jR, ed, jS, ee, ef, jT, eg, eh, jU, ei, ej, jV, jW, ek, lY int32
	var lZ, jX, l3, jY, jZ, j0, j1, j2, el, em, en, eo, l, B, ep, eq int32
	var l4, i, l5, l6, j3, er, g, l7, l8, l9, C, ma, mb, j4, j5, j6 int32
	var mc, md, me, mf, j7, mg, mh, j8, j9, mi, ka, kb, mj, mk, kc, kd int32
	var ml, mm, mn, mo, ke, d, kf, mp, mq, kg, kh, mr, ms, ki, kj, mt int32
	var mu, kk, kl, mv, mw, km, kn, mx, my, ko, mz, es, mA, D, et, eu int32
	var mB, mC, E, ev, ew, ex, mD, kp, mE, ey, T, kq, kr, ks, ez, kt int32
	var ku, eA, eB, kv, kw, eC, eD, kx, eE, eF, ky, eG, eH, kz, kA, kB int32
	var kC, kD, kE, kF, kG, mF, eI, kH, kI, eJ, kJ, eK, eL, kK, eM, eN int32
	var kL, eO, eP, kM, kN, eQ, mG, k, kO, mH, mI, kP, kQ, mJ, mK, kR int32
	var kS, mL, kT, mM, kU, U, kV, mN, eR, mO, f int32
	var eS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mg, mi, mp, mr, mt, mv, mx, mz, mH, mJ, mL, mN
	kW = m.G0
	c = kW - 32
	m.G0 = c
	m.StepsLeft = b - 1
	eT = Fn8255(m, l1, 8891480)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if eT != 0 {
		goto v
	}
	N = -1
	m.StepsLeft = b - 1
	lE = Fn8255(m, l1, 8891528)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE == 0 {
		f = N
		goto b
	}
	m.StepsLeft = b - 1
	cz = Fn8248(m, l1)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b - 1
	Fn7199(m, cz+8, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	hS = c + 16
	hT = c + 12
	if hS != 0 {
		goto w
	}
x:
	if hT != 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cC = cB - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if lJ&4 != 0 {
		goto A
	}
	if cB == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(w)))
	cN = *(*int32)(unsafe.Add(a, uint32(lL+cC<<2)))
	ic = 0
	id = 16
	cO = int32(uint32(cN) >> (uint(id) % 32))
	if cO != 0 {
		goto C
	}
	ie = ic
D:
	if cO != 0 {
		goto E
	}
	cP = cN
F:
	cQ = int32(uint32(cP) >> 8)
	if cQ != 0 {
		goto G
	}
	ig = 0
H:
	if cQ != 0 {
		goto I
	}
	cR = cP
J:
	cS = int32(uint32(cR) >> 4)
	if cS != 0 {
		goto K
	}
	ih = 0
L:
	if cS != 0 {
		goto M
	}
	cT = cR
N:
	cU = int32(uint32(cT) >> 2)
	if cU != 0 {
		goto O
	}
	ii = 0
P:
	if cU != 0 {
		goto Q
	}
	ij = cT
R:
	e = cC<<5 | base.B2i32(cN != ic) | ie | ig | ih | ii + base.B2i32(1 < uint32(ij))
f:
	if e&7 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cV = 0
	cW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cX = cW - 1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lM&4 != 0 {
		goto S
	}
	if cW == 0 {
		goto T
	}
	lO = *(*int32)(unsafe.Add(a, uint32(x)))
	c8 = *(*int32)(unsafe.Add(a, uint32(lO+cX<<2)))
	iC = 0
	iD = 16
	c9 = int32(uint32(c8) >> (uint(iD) % 32))
	if c9 != 0 {
		goto U
	}
	iE = iC
V:
	if c9 != 0 {
		goto W
	}
	da = c8
X:
	db = int32(uint32(da) >> 8)
	if db != 0 {
		goto Y
	}
	iF = 0
Z:
	if db != 0 {
		goto aa
	}
	dc = da
ab:
	dd = int32(uint32(dc) >> 4)
	if dd != 0 {
		goto ac
	}
	iG = 0
ad:
	if dd != 0 {
		goto ae
	}
	de = dc
af:
	df = int32(uint32(de) >> 2)
	if df != 0 {
		goto ag
	}
	iH = 0
ah:
	if df != 0 {
		goto ai
	}
	iI = de
aj:
	dg = cX<<5 | base.B2i32(c8 != iC) | iE | iF | iG | iH + base.B2i32(1 < uint32(iI))
g:
	if dg != 160 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dh = 0
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dj = di - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if lP&4 != 0 {
		goto ak
	}
	if di == 0 {
		goto al
	}
	lR = *(*int32)(unsafe.Add(a, uint32(y)))
	du = *(*int32)(unsafe.Add(a, uint32(lR+dj<<2)))
	i1 = 0
	i2 = 16
	dv = int32(uint32(du) >> (uint(i2) % 32))
	if dv != 0 {
		goto am
	}
	i3 = i1
an:
	if dv != 0 {
		goto ao
	}
	dw = du
ap:
	dx = int32(uint32(dw) >> 8)
	if dx != 0 {
		goto aq
	}
	i4 = 0
ar:
	if dx != 0 {
		goto as
	}
	dy = dw
at:
	dz = int32(uint32(dy) >> 4)
	if dz != 0 {
		goto au
	}
	i5 = 0
av:
	if dz != 0 {
		goto aw
	}
	dA = dy
ax:
	dB = int32(uint32(dA) >> 2)
	if dB != 0 {
		goto ay
	}
	i6 = 0
az:
	if dB != 0 {
		goto aA
	}
	i7 = dA
aB:
	dC = dj<<5 | base.B2i32(du != i1) | i3 | i4 | i5 | i6 + base.B2i32(1 < uint32(i7))
h:
	if e < dC {
		goto d
	}
	if l2 != 0 {
		goto aC
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d1 = d0 - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if lV&4 != 0 {
		goto aD
	}
	if d0 == 0 {
		goto aE
	}
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(lX+d1<<2)))
	jQ = 0
	jR = 16
	ed = int32(uint32(ec) >> (uint(jR) % 32))
	if ed != 0 {
		goto aF
	}
	jS = jQ
aG:
	if ed != 0 {
		goto aH
	}
	ee = ec
aI:
	ef = int32(uint32(ee) >> 8)
	if ef != 0 {
		goto aJ
	}
	jT = 0
aK:
	if ef != 0 {
		goto aL
	}
	eg = ee
aM:
	eh = int32(uint32(eg) >> 4)
	if eh != 0 {
		goto aN
	}
	jU = 0
aO:
	if eh != 0 {
		goto aP
	}
	ei = eg
aQ:
	ej = int32(uint32(ei) >> 2)
	if ej != 0 {
		goto aR
	}
	jV = 0
aS:
	if ej != 0 {
		goto aT
	}
	jW = ei
aU:
	ek = d1<<5 | base.B2i32(ec != jQ) | jS | jT | jU | jV + base.B2i32(1 < uint32(jW))
i:
	if ek < 161 {
		goto aV
	}
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8804790)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	jX = 0
	m.StepsLeft = b - 1
	Fn11752(m, 9, 126, jX, jX)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	f = N
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
e:
	B = em + 16
	if l0 == 0 {
		f = B
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ep == 0 {
		goto aW
	}
	i = ep
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = en
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(l5)
	l6 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(l6)
	if l != 0 {
		goto aY
	}
	j3 = 6
aZ:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(j3)
	er = i + 16
	if eT != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	es = Fn8248(m, l1)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	m.StepsLeft = b - 1
	Fn7199(m, es+8, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	et = c + 16
	eu = c + 12
	if et != 0 {
		goto a1
	}
a2:
	if eu != 0 {
		goto a3
	}
a4:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ex = ew - 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if mD&4 != 0 {
		goto a5
	}
	if ew == 0 {
		goto a6
	}
	mF = *(*int32)(unsafe.Add(a, uint32(E)))
	eI = *(*int32)(unsafe.Add(a, uint32(mF+ex<<2)))
	kH = 0
	kI = 16
	eJ = int32(uint32(eI) >> (uint(kI) % 32))
	if eJ != 0 {
		goto a7
	}
	kJ = kH
a8:
	if eJ != 0 {
		goto a9
	}
	eK = eI
ba:
	eL = int32(uint32(eK) >> 8)
	if eL != 0 {
		goto bb
	}
	kK = 0
bc:
	if eL != 0 {
		goto bd
	}
	eM = eK
be:
	eN = int32(uint32(eM) >> 4)
	if eN != 0 {
		goto bf
	}
	kL = 0
bg:
	if eN != 0 {
		goto bh
	}
	eO = eM
bi:
	eP = int32(uint32(eO) >> 2)
	if eP != 0 {
		goto bj
	}
	kM = 0
bk:
	if eP != 0 {
		goto bl
	}
	kN = eO
bm:
	eQ = ex<<5 | base.B2i32(eI != kH) | kJ | kK | kL | kM + base.B2i32(1 < uint32(kN))
j:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = base.I32_div_s(eQ+7, int32(8))
	if k < 0 {
		goto bn
	}
	kO = 1
	m.StepsLeft = b - 1
	mH = Fn6522(m, mG, er, k, kO, kO)
	a = m.M
	b = m.StepsLeft
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kP = k + er
	kQ = 1
	m.StepsLeft = b - 1
	mJ = Fn6522(m, mI, kP, 20, kQ, kQ)
	a = m.M
	b = m.StepsLeft
	mK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kR = kP + 20
	if k < 0 {
		goto bo
	}
	kS = 1
	m.StepsLeft = b - 1
	mL = Fn6522(m, mK, kR, k, kS, kS)
	a = m.M
	b = m.StepsLeft
bo:
	if l != 0 {
		goto bp
	}
	kT = et
bq:
	mM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = k + kR
	if l != 0 {
		goto br
	}
	U = k
bs:
	if U < 0 {
		goto k
	}
	kV = 1
	m.StepsLeft = b - 1
	mN = Fn6522(m, mM, kU, U, kV, kV)
	a = m.M
	b = m.StepsLeft
k:
	eR = U + kU
	eS = -1
	*(*int64)(unsafe.Add(a, uint32(eR)+16)) = eS
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(eR))) = eS
l:
	if ep == 0 {
		f = B
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = mO + B
	f = B
	goto b
m:
	el = jZ
	em = j2
	en = j0
	eo = j1
	l = 1
	goto e
bt:
	jY = 4
	jZ = j
	j0 = 41984
	j1 = 843141970
	j2 = int32(uint32(j+15)>>(uint(jY)%32))*5 + int32(uint32(j+7)>>2)&1073741822 + jY
	goto m
bu:
	el = j
	em = int32(uint32(j+7)>>3) + 4
	en = 41984
	eo = 826364754
	l = 0
	goto e
aV:
	if e == 0 {
		f = N
		goto b
	}
	jZ = e
	j0 = 8704
	j1 = 844321604
	j2 = int32(uint32(e)>>2) - -64
	goto m
bv:
	if j != 0 {
		goto bu
	}
	f = -1
	goto b
bw:
	if j != 0 {
		goto bt
	}
	f = -1
	goto b
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	h = Fn7247(m, l1)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	eU = c + 28
	if eU != 0 {
		goto bx
	}
by:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = W - 1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if k0&4 != 0 {
		goto bz
	}
	if W == 0 {
		goto bA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(k2+X<<2)))
	fd = 0
	fe = 16
	aj = int32(uint32(ai) >> (uint(fe) % 32))
	if aj != 0 {
		goto bB
	}
	ff = fd
bC:
	if aj != 0 {
		goto bD
	}
	ak = ai
bE:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto bF
	}
	fg = 0
bG:
	if al != 0 {
		goto bH
	}
	am = ak
bI:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto bJ
	}
	fh = 0
bK:
	if an != 0 {
		goto bL
	}
	ao = am
bM:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bN
	}
	fi = 0
bO:
	if ap != 0 {
		goto bP
	}
	fj = ao
bQ:
	aq = X<<5 | base.B2i32(ai != fd) | ff | fg | fh | fi + base.B2i32(1 < uint32(fj))
n:
	if 32 < aq {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	j = Fn6508(m, k3)
	a = m.M
	b = m.StepsLeft
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	k5 = Fn6508(m, k4)
	a = m.M
	b = m.StepsLeft
	k6 = base.I32_div_s(k5+7, int32(8))
	if l2 != 0 {
		goto bv
	}
	fk = c + 24
	if fk != 0 {
		goto bR
	}
bS:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = as - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if k8&4 != 0 {
		goto bT
	}
	if as == 0 {
		goto bU
	}
	la = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(la+at<<2)))
	fD = 0
	fE = 16
	aF = int32(uint32(aE) >> (uint(fE) % 32))
	if aF != 0 {
		goto bV
	}
	fF = fD
bW:
	if aF != 0 {
		goto bX
	}
	aG = aE
bY:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto bZ
	}
	fG = 0
b0:
	if aH != 0 {
		goto b1
	}
	aI = aG
b2:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto b3
	}
	fH = 0
b4:
	if aJ != 0 {
		goto b5
	}
	aK = aI
b6:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto b7
	}
	fI = 0
b8:
	if aL != 0 {
		goto b9
	}
	fJ = aK
ca:
	aM = at<<5 | base.B2i32(aE != fD) | fF | fG | fH | fI + base.B2i32(1 < uint32(fJ))
o:
	lb = base.I32_div_s(aM+7, int32(8))
	if k6 < lb {
		goto c
	}
	fK = c + 20
	fL = c + 16
	if fK != 0 {
		goto cb
	}
cc:
	if fL != 0 {
		goto cd
	}
ce:
	fM = c + 8
	fN = c + 4
	fO = c + 12
	if fM != 0 {
		goto cf
	}
cg:
	if fN != 0 {
		goto ch
	}
ci:
	if fO != 0 {
		goto cj
	}
ck:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = aO - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if lh&4 != 0 {
		goto cl
	}
	if aO == 0 {
		goto cm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(lj+aP<<2)))
	f7 = 0
	f8 = 16
	a1 = int32(uint32(a0) >> (uint(f8) % 32))
	if a1 != 0 {
		goto cn
	}
	f9 = f7
co:
	if a1 != 0 {
		goto cp
	}
	a2 = a0
cq:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto cr
	}
	ga = 0
cs:
	if a3 != 0 {
		goto ct
	}
	a4 = a2
cu:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto cv
	}
	gb = 0
cw:
	if a5 != 0 {
		goto cx
	}
	a6 = a4
cy:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto cz
	}
	gc = 0
cA:
	if a7 != 0 {
		goto cB
	}
	gd = a6
cC:
	a8 = aP<<5 | base.B2i32(a0 != f7) | f9 | ga | gb | gc + base.B2i32(1 < uint32(gd))
p:
	lk = base.I32_div_s(a8+7, int32(8))
	q = (j + 15) >> 4
	if q < lk {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = ba - 1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ll&4 != 0 {
		goto cD
	}
	if ba == 0 {
		goto cE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(ln+bb<<2)))
	gx = 0
	gy = 16
	bn = int32(uint32(bm) >> (uint(gy) % 32))
	if bn != 0 {
		goto cF
	}
	gz = gx
cG:
	if bn != 0 {
		goto cH
	}
	bo = bm
cI:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto cJ
	}
	gA = 0
cK:
	if bp != 0 {
		goto cL
	}
	bq = bo
cM:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto cN
	}
	gB = 0
cO:
	if br != 0 {
		goto cP
	}
	bs = bq
cQ:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto cR
	}
	gC = 0
cS:
	if bt != 0 {
		goto cT
	}
	gD = bs
cU:
	bu = bb<<5 | base.B2i32(bm != gx) | gz | gA | gB | gC + base.B2i32(1 < uint32(gD))
q:
	lo = base.I32_div_s(bu+7, int32(8))
	if q < lo {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = bw - 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if lp&4 != 0 {
		goto cV
	}
	if bw == 0 {
		goto cW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(lr+bx<<2)))
	gW = 0
	gX = 16
	bJ = int32(uint32(bI) >> (uint(gX) % 32))
	if bJ != 0 {
		goto cX
	}
	gY = gW
cY:
	if bJ != 0 {
		goto cZ
	}
	bK = bI
c0:
	bL = int32(uint32(bK) >> 8)
	if bL != 0 {
		goto c1
	}
	gZ = 0
c2:
	if bL != 0 {
		goto c3
	}
	bM = bK
c4:
	bN = int32(uint32(bM) >> 4)
	if bN != 0 {
		goto c5
	}
	g0 = 0
c6:
	if bN != 0 {
		goto c7
	}
	bO = bM
c8:
	bP = int32(uint32(bO) >> 2)
	if bP != 0 {
		goto c9
	}
	g1 = 0
da:
	if bP != 0 {
		goto db
	}
	g2 = bO
dc:
	bQ = bx<<5 | base.B2i32(bI != gW) | gY | gZ | g0 | g1 + base.B2i32(1 < uint32(g2))
r:
	ls = base.I32_div_s(bQ+7, int32(8))
	if q < ls {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = bS - 1
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if lt&4 != 0 {
		goto dd
	}
	if bS == 0 {
		goto de
	}
	lv = *(*int32)(unsafe.Add(a, uint32(t)))
	b4 = *(*int32)(unsafe.Add(a, uint32(lv+bT<<2)))
	hl = 0
	hm = 16
	b5 = int32(uint32(b4) >> (uint(hm) % 32))
	if b5 != 0 {
		goto df
	}
	hn = hl
dg:
	if b5 != 0 {
		goto dh
	}
	b6 = b4
di:
	b7 = int32(uint32(b6) >> 8)
	if b7 != 0 {
		goto dj
	}
	ho = 0
dk:
	if b7 != 0 {
		goto dl
	}
	b8 = b6
dm:
	b9 = int32(uint32(b8) >> 4)
	if b9 != 0 {
		goto dn
	}
	hp = 0
do:
	if b9 != 0 {
		goto dp
	}
	ca = b8
dq:
	cb = int32(uint32(ca) >> 2)
	if cb != 0 {
		goto dr
	}
	hq = 0
ds:
	if cb != 0 {
		goto dt
	}
	hr = ca
du:
	cc = bT<<5 | base.B2i32(b4 != hl) | hn | ho | hp | hq + base.B2i32(1 < uint32(hr))
s:
	lw = base.I32_div_s(cc+7, int32(8))
	if q < lw {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cf = ce - 1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if lx&4 != 0 {
		goto dv
	}
	if ce == 0 {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(u)))
	cq = *(*int32)(unsafe.Add(a, uint32(lz+cf<<2)))
	hK = 0
	hL = 16
	cr = int32(uint32(cq) >> (uint(hL) % 32))
	if cr != 0 {
		goto dx
	}
	hM = hK
dy:
	if cr != 0 {
		goto dz
	}
	cs = cq
dA:
	ct = int32(uint32(cs) >> 8)
	if ct != 0 {
		goto dB
	}
	hN = 0
dC:
	if ct != 0 {
		goto dD
	}
	cu = cs
dE:
	cv = int32(uint32(cu) >> 4)
	if cv != 0 {
		goto dF
	}
	hO = 0
dG:
	if cv != 0 {
		goto dH
	}
	cw = cu
dI:
	cx = int32(uint32(cw) >> 2)
	if cx != 0 {
		goto dJ
	}
	hP = 0
dK:
	if cx != 0 {
		goto dL
	}
	hQ = cw
dM:
	cy = cf<<5 | base.B2i32(cq != hK) | hM | hN | hO | hP + base.B2i32(1 < uint32(hQ))
t:
	lA = base.I32_div_s(cy+7, int32(8))
	if lA <= q {
		goto bw
	}
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8804216)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	hR = 0
	m.StepsLeft = b - 1
	Fn11752(m, 9, 126, hR, hR)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	f = -1
	goto b
bx:
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(eU))) = kZ
	goto by
bz:
	eV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < eV {
		goto dN
	}
	fb = V
dO:
	if W != 0 {
		goto dP
	}
	fc = 0
dQ:
	aq = fc
	goto n
dN:
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = k1
	F = X
	eW = V
	eX = eV
	eY = V
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto dS
	}
	Z = -1
dT:
	eZ = 0
	e0 = 16
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = int32(uint32(aa) >> (uint(e0) % 32))
	if ab != 0 {
		goto dU
	}
	e1 = eZ
dV:
	e2 = 0
	if ab != 0 {
		goto dW
	}
	ac = aa
dX:
	ad = int32(uint32(ac) >> 8)
	if ad != 0 {
		goto dY
	}
	e3 = e2
dZ:
	if ad != 0 {
		goto d0
	}
	ae = ac
d1:
	af = int32(uint32(ae) >> 4)
	if af != 0 {
		goto d2
	}
	e4 = 0
d3:
	if af != 0 {
		goto d4
	}
	ag = ae
d5:
	ah = int32(uint32(ag) >> 2)
	if ah != 0 {
		goto d6
	}
	e5 = 0
d7:
	if ah != 0 {
		goto d8
	}
	e6 = ag
d9:
	if F != 0 {
		goto ea
	}
	e7 = e1 | base.B2i32(aa != e2) | e3 | e4 | e5 + base.B2i32(1 < uint32(e6))
eb:
	e8 = (Z^-1)&32 + eW + e7
	e9 = 1
	fa = eX - e9
	if fa != 0 {
		Y = Y + 4
		F = F - e9
		eW = e8
		eX = fa
		eY = Z
		goto dR
	}
	fb = e8
	goto dO
dS:
	Z = eY
	goto dT
dU:
	e1 = e0
	goto dV
dW:
	ac = ab
	goto dX
dY:
	e3 = 8
	goto dZ
d0:
	ae = ad
	goto d1
d2:
	e4 = 4
	goto d3
d4:
	ag = af
	goto d5
d6:
	e5 = 2
	goto d7
d8:
	e6 = ah
	goto d9
ea:
	e7 = eZ
	goto eb
dP:
	fc = fb
	goto dQ
bA:
	aq = 0
	goto n
bB:
	ff = fe
	goto bC
bD:
	ak = aj
	goto bE
bF:
	fg = 8
	goto bG
bH:
	am = al
	goto bI
bJ:
	fh = 4
	goto bK
bL:
	ao = an
	goto bM
bN:
	fi = 2
	goto bO
bP:
	fj = ap
	goto bQ
bR:
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(fk))) = k7
	goto bS
bT:
	fl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < fl {
		goto ec
	}
	fB = ar
ed:
	if as != 0 {
		goto ee
	}
	fC = 0
ef:
	aM = fC
	goto o
ec:
	k9 = *(*int32)(unsafe.Add(a, uint32(o)))
	au = k9
	G = at
	fm = ar
	fn = fl
	fo = ar
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto eh
	}
	av = -1
ei:
	fp = 0
	fq = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(fq) % 32))
	if ax != 0 {
		goto ej
	}
	fr = fp
ek:
	fs = 0
	if ax != 0 {
		goto el
	}
	ay = aw
em:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto en
	}
	ft = fs
eo:
	if az != 0 {
		goto ep
	}
	aA = ay
eq:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto er
	}
	fu = 0
es:
	if aB != 0 {
		goto et
	}
	aC = aA
eu:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto ev
	}
	fv = 0
ew:
	if aD != 0 {
		goto ex
	}
	fw = aC
ey:
	if G != 0 {
		goto ez
	}
	fx = fr | base.B2i32(aw != fs) | ft | fu | fv + base.B2i32(1 < uint32(fw))
eA:
	fy = (av^-1)&32 + fm + fx
	fz = 1
	fA = fn - fz
	if fA != 0 {
		au = au + 4
		G = G - fz
		fm = fy
		fn = fA
		fo = av
		goto eg
	}
	fB = fy
	goto ed
eh:
	av = fo
	goto ei
ej:
	fr = fq
	goto ek
el:
	ay = ax
	goto em
en:
	ft = 8
	goto eo
ep:
	aA = az
	goto eq
er:
	fu = 4
	goto es
et:
	aC = aB
	goto eu
ev:
	fv = 2
	goto ew
ex:
	fw = aD
	goto ey
ez:
	fx = fp
	goto eA
ee:
	fC = fB
	goto ef
bU:
	aM = 0
	goto o
bV:
	fF = fE
	goto bW
bX:
	aG = aF
	goto bY
bZ:
	fG = 8
	goto b0
b1:
	aI = aH
	goto b2
b3:
	fH = 4
	goto b4
b5:
	aK = aJ
	goto b6
b7:
	fI = 2
	goto b8
b9:
	fJ = aL
	goto ca
cb:
	lc = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(fK))) = lc
	goto cc
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(fL))) = ld
	goto ce
cf:
	le = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(fM))) = le
	goto cg
ch:
	lf = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(fN))) = lf
	goto ci
cj:
	lg = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(fO))) = lg
	goto ck
cl:
	fP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < fP {
		goto eB
	}
	f5 = aN
eC:
	if aO != 0 {
		goto eD
	}
	f6 = 0
eE:
	a8 = f6
	goto p
eB:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = li
	H = aP
	fQ = aN
	fR = fP
	fS = aN
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto eG
	}
	aR = -1
eH:
	fT = 0
	fU = 16
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aT = int32(uint32(aS) >> (uint(fU) % 32))
	if aT != 0 {
		goto eI
	}
	fV = fT
eJ:
	fW = 0
	if aT != 0 {
		goto eK
	}
	aU = aS
eL:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto eM
	}
	fX = fW
eN:
	if aV != 0 {
		goto eO
	}
	aW = aU
eP:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto eQ
	}
	fY = 0
eR:
	if aX != 0 {
		goto eS
	}
	aY = aW
eT:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto eU
	}
	fZ = 0
eV:
	if aZ != 0 {
		goto eW
	}
	f0 = aY
eX:
	if H != 0 {
		goto eY
	}
	f1 = fV | base.B2i32(aS != fW) | fX | fY | fZ + base.B2i32(1 < uint32(f0))
eZ:
	f2 = (aR^-1)&32 + fQ + f1
	f3 = 1
	f4 = fR - f3
	if f4 != 0 {
		aQ = aQ + 4
		H = H - f3
		fQ = f2
		fR = f4
		fS = aR
		goto eF
	}
	f5 = f2
	goto eC
eG:
	aR = fS
	goto eH
eI:
	fV = fU
	goto eJ
eK:
	aU = aT
	goto eL
eM:
	fX = 8
	goto eN
eO:
	aW = aV
	goto eP
eQ:
	fY = 4
	goto eR
eS:
	aY = aX
	goto eT
eU:
	fZ = 2
	goto eV
eW:
	f0 = aZ
	goto eX
eY:
	f1 = fT
	goto eZ
eD:
	f6 = f5
	goto eE
cm:
	a8 = 0
	goto p
cn:
	f9 = f8
	goto co
cp:
	a2 = a1
	goto cq
cr:
	ga = 8
	goto cs
ct:
	a4 = a3
	goto cu
cv:
	gb = 4
	goto cw
cx:
	a6 = a5
	goto cy
cz:
	gc = 2
	goto cA
cB:
	gd = a7
	goto cC
cD:
	ge = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < ge {
		goto e0
	}
	gv = a9
e1:
	if ba != 0 {
		goto e2
	}
	gw = 0
e3:
	bu = gw
	goto q
e0:
	lm = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = lm
	I = bb
	gf = a9
	gg = ge
	gh = a9
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto e5
	}
	bd = -1
e6:
	gi = 0
	gj = 16
	be = *(*int32)(unsafe.Add(a, uint32(bc)))
	bf = int32(uint32(be) >> (uint(gj) % 32))
	if bf != 0 {
		goto e7
	}
	gk = gi
e8:
	gl = 0
	if bf != 0 {
		goto e9
	}
	bg = be
fa:
	bh = int32(uint32(bg) >> 8)
	if bh != 0 {
		goto fb
	}
	gm = gl
fc:
	if bh != 0 {
		goto fd
	}
	bi = bg
fe:
	bj = int32(uint32(bi) >> 4)
	if bj != 0 {
		goto ff
	}
	gn = 0
fg:
	if bj != 0 {
		goto fh
	}
	bk = bi
fi:
	bl = int32(uint32(bk) >> 2)
	if bl != 0 {
		goto fj
	}
	gp = 0
fk:
	if bl != 0 {
		goto fl
	}
	gq = bk
fm:
	if I != 0 {
		goto fn
	}
	gr = gk | base.B2i32(be != gl) | gm | gn | gp + base.B2i32(1 < uint32(gq))
fo:
	gs = (bd^-1)&32 + gf + gr
	gt = 1
	gu = gg - gt
	if gu != 0 {
		bc = bc + 4
		I = I - gt
		gf = gs
		gg = gu
		gh = bd
		goto e4
	}
	gv = gs
	goto e1
e5:
	bd = gh
	goto e6
e7:
	gk = gj
	goto e8
e9:
	bg = bf
	goto fa
fb:
	gm = 8
	goto fc
fd:
	bi = bh
	goto fe
ff:
	gn = 4
	goto fg
fh:
	bk = bj
	goto fi
fj:
	gp = 2
	goto fk
fl:
	gq = bl
	goto fm
fn:
	gr = gi
	goto fo
e2:
	gw = gv
	goto e3
cE:
	bu = 0
	goto q
cF:
	gz = gy
	goto cG
cH:
	bo = bn
	goto cI
cJ:
	gA = 8
	goto cK
cL:
	bq = bp
	goto cM
cN:
	gB = 4
	goto cO
cP:
	bs = br
	goto cQ
cR:
	gC = 2
	goto cS
cT:
	gD = bt
	goto cU
cV:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < gE {
		goto fp
	}
	gU = bv
fq:
	if bw != 0 {
		goto fr
	}
	gV = 0
fs:
	bQ = gV
	goto r
fp:
	lq = *(*int32)(unsafe.Add(a, uint32(s)))
	by = lq
	J = bx
	gF = bv
	gG = gE
	gH = bv
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto fu
	}
	bz = -1
fv:
	gI = 0
	gJ = 16
	bA = *(*int32)(unsafe.Add(a, uint32(by)))
	bB = int32(uint32(bA) >> (uint(gJ) % 32))
	if bB != 0 {
		goto fw
	}
	gK = gI
fx:
	gL = 0
	if bB != 0 {
		goto fy
	}
	bC = bA
fz:
	bD = int32(uint32(bC) >> 8)
	if bD != 0 {
		goto fA
	}
	gM = gL
fB:
	if bD != 0 {
		goto fC
	}
	bE = bC
fD:
	bF = int32(uint32(bE) >> 4)
	if bF != 0 {
		goto fE
	}
	gN = 0
fF:
	if bF != 0 {
		goto fG
	}
	bG = bE
fH:
	bH = int32(uint32(bG) >> 2)
	if bH != 0 {
		goto fI
	}
	gO = 0
fJ:
	if bH != 0 {
		goto fK
	}
	gP = bG
fL:
	if J != 0 {
		goto fM
	}
	gQ = gK | base.B2i32(bA != gL) | gM | gN | gO + base.B2i32(1 < uint32(gP))
fN:
	gR = (bz^-1)&32 + gF + gQ
	gS = 1
	gT = gG - gS
	if gT != 0 {
		by = by + 4
		J = J - gS
		gF = gR
		gG = gT
		gH = bz
		goto ft
	}
	gU = gR
	goto fq
fu:
	bz = gH
	goto fv
fw:
	gK = gJ
	goto fx
fy:
	bC = bB
	goto fz
fA:
	gM = 8
	goto fB
fC:
	bE = bD
	goto fD
fE:
	gN = 4
	goto fF
fG:
	bG = bF
	goto fH
fI:
	gO = 2
	goto fJ
fK:
	gP = bH
	goto fL
fM:
	gQ = gI
	goto fN
fr:
	gV = gU
	goto fs
cW:
	bQ = 0
	goto r
cX:
	gY = gX
	goto cY
cZ:
	bK = bJ
	goto c0
c1:
	gZ = 8
	goto c2
c3:
	bM = bL
	goto c4
c5:
	g0 = 4
	goto c6
c7:
	bO = bN
	goto c8
c9:
	g1 = 2
	goto da
db:
	g2 = bP
	goto dc
dd:
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < g3 {
		goto fO
	}
	hj = bR
fP:
	if bS != 0 {
		goto fQ
	}
	hk = 0
fR:
	cc = hk
	goto s
fO:
	lu = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = lu
	K = bT
	g4 = bR
	g5 = g3
	g6 = bR
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto fT
	}
	bV = -1
fU:
	g7 = 0
	g8 = 16
	bW = *(*int32)(unsafe.Add(a, uint32(bU)))
	bX = int32(uint32(bW) >> (uint(g8) % 32))
	if bX != 0 {
		goto fV
	}
	g9 = g7
fW:
	ha = 0
	if bX != 0 {
		goto fX
	}
	bY = bW
fY:
	bZ = int32(uint32(bY) >> 8)
	if bZ != 0 {
		goto fZ
	}
	hb = ha
f0:
	if bZ != 0 {
		goto f1
	}
	b0 = bY
f2:
	b1 = int32(uint32(b0) >> 4)
	if b1 != 0 {
		goto f3
	}
	hc = 0
f4:
	if b1 != 0 {
		goto f5
	}
	b2 = b0
f6:
	b3 = int32(uint32(b2) >> 2)
	if b3 != 0 {
		goto f7
	}
	hd = 0
f8:
	if b3 != 0 {
		goto f9
	}
	he = b2
ga:
	if K != 0 {
		goto gb
	}
	hf = g9 | base.B2i32(bW != ha) | hb | hc | hd + base.B2i32(1 < uint32(he))
gc:
	hg = (bV^-1)&32 + g4 + hf
	hh = 1
	hi = g5 - hh
	if hi != 0 {
		bU = bU + 4
		K = K - hh
		g4 = hg
		g5 = hi
		g6 = bV
		goto fS
	}
	hj = hg
	goto fP
fT:
	bV = g6
	goto fU
fV:
	g9 = g8
	goto fW
fX:
	bY = bX
	goto fY
fZ:
	hb = 8
	goto f0
f1:
	b0 = bZ
	goto f2
f3:
	hc = 4
	goto f4
f5:
	b2 = b1
	goto f6
f7:
	hd = 2
	goto f8
f9:
	he = b3
	goto ga
gb:
	hf = g7
	goto gc
fQ:
	hk = hj
	goto fR
de:
	cc = 0
	goto s
df:
	hn = hm
	goto dg
dh:
	b6 = b5
	goto di
dj:
	ho = 8
	goto dk
dl:
	b8 = b7
	goto dm
dn:
	hp = 4
	goto do
dp:
	ca = b9
	goto dq
dr:
	hq = 2
	goto ds
dt:
	hr = cb
	goto du
dv:
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 0 < hs {
		goto gd
	}
	hI = cd
ge:
	if ce != 0 {
		goto gf
	}
	hJ = 0
gg:
	cy = hJ
	goto t
gd:
	ly = *(*int32)(unsafe.Add(a, uint32(u)))
	cg = ly
	L = cf
	ht = cd
	hu = hs
	hv = cd
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto gi
	}
	ch = -1
gj:
	hw = 0
	hx = 16
	ci = *(*int32)(unsafe.Add(a, uint32(cg)))
	cj = int32(uint32(ci) >> (uint(hx) % 32))
	if cj != 0 {
		goto gk
	}
	hy = hw
gl:
	hz = 0
	if cj != 0 {
		goto gm
	}
	ck = ci
gn:
	cl = int32(uint32(ck) >> 8)
	if cl != 0 {
		goto gp
	}
	hA = hz
gq:
	if cl != 0 {
		goto gr
	}
	cm = ck
gs:
	cn = int32(uint32(cm) >> 4)
	if cn != 0 {
		goto gt
	}
	hB = 0
gu:
	if cn != 0 {
		goto gv
	}
	co = cm
gw:
	cp = int32(uint32(co) >> 2)
	if cp != 0 {
		goto gx
	}
	hC = 0
gy:
	if cp != 0 {
		goto gz
	}
	hD = co
gA:
	if L != 0 {
		goto gB
	}
	hE = hy | base.B2i32(ci != hz) | hA | hB | hC + base.B2i32(1 < uint32(hD))
gC:
	hF = (ch^-1)&32 + ht + hE
	hG = 1
	hH = hu - hG
	if hH != 0 {
		cg = cg + 4
		L = L - hG
		ht = hF
		hu = hH
		hv = ch
		goto gh
	}
	hI = hF
	goto ge
gi:
	ch = hv
	goto gj
gk:
	hy = hx
	goto gl
gm:
	ck = cj
	goto gn
gp:
	hA = 8
	goto gq
gr:
	cm = cl
	goto gs
gt:
	hB = 4
	goto gu
gv:
	co = cn
	goto gw
gx:
	hC = 2
	goto gy
gz:
	hD = cp
	goto gA
gB:
	hE = hw
	goto gC
gf:
	hJ = hI
	goto gg
dw:
	cy = 0
	goto t
dx:
	hM = hL
	goto dy
dz:
	cs = cr
	goto dA
dB:
	hN = 8
	goto dC
dD:
	cu = ct
	goto dE
dF:
	hO = 4
	goto dG
dH:
	cw = cv
	goto dI
dJ:
	hP = 2
	goto dK
dL:
	hQ = cx
	goto dM
w:
	lH = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	*(*int32)(unsafe.Add(a, uint32(hS))) = lH
	goto x
y:
	lI = *(*int32)(unsafe.Add(a, uint32(cz)+68))
	*(*int32)(unsafe.Add(a, uint32(hT))) = lI
	goto z
A:
	hU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < hU {
		goto gD
	}
	ia = cA
gE:
	if cB != 0 {
		goto gF
	}
	ib = 0
gG:
	e = ib
	goto f
gD:
	lK = *(*int32)(unsafe.Add(a, uint32(w)))
	cD = lK
	O = cC
	hV = cA
	hW = hU
	hX = cA
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto gI
	}
	cE = -1
gJ:
	hY = 0
	hZ = 16
	cF = *(*int32)(unsafe.Add(a, uint32(cD)))
	cG = int32(uint32(cF) >> (uint(hZ) % 32))
	if cG != 0 {
		goto gK
	}
	h0 = hY
gL:
	h1 = 0
	if cG != 0 {
		goto gM
	}
	cH = cF
gN:
	cI = int32(uint32(cH) >> 8)
	if cI != 0 {
		goto gO
	}
	h2 = h1
gP:
	if cI != 0 {
		goto gQ
	}
	cJ = cH
gR:
	cK = int32(uint32(cJ) >> 4)
	if cK != 0 {
		goto gS
	}
	h3 = 0
gT:
	if cK != 0 {
		goto gU
	}
	cL = cJ
gV:
	cM = int32(uint32(cL) >> 2)
	if cM != 0 {
		goto gW
	}
	h4 = 0
gX:
	if cM != 0 {
		goto gY
	}
	h5 = cL
gZ:
	if O != 0 {
		goto g0
	}
	h6 = h0 | base.B2i32(cF != h1) | h2 | h3 | h4 + base.B2i32(1 < uint32(h5))
g1:
	h7 = (cE^-1)&32 + hV + h6
	h8 = 1
	h9 = hW - h8
	if h9 != 0 {
		cD = cD + 4
		O = O - h8
		hV = h7
		hW = h9
		hX = cE
		goto gH
	}
	ia = h7
	goto gE
gI:
	cE = hX
	goto gJ
gK:
	h0 = hZ
	goto gL
gM:
	cH = cG
	goto gN
gO:
	h2 = 8
	goto gP
gQ:
	cJ = cI
	goto gR
gS:
	h3 = 4
	goto gT
gU:
	cL = cK
	goto gV
gW:
	h4 = 2
	goto gX
gY:
	h5 = cM
	goto gZ
g0:
	h6 = hY
	goto g1
gF:
	ib = ia
	goto gG
B:
	e = 0
	goto f
C:
	ie = id
	goto D
E:
	cP = cO
	goto F
G:
	ig = 8
	goto H
I:
	cR = cQ
	goto J
K:
	ih = 4
	goto L
M:
	cT = cS
	goto N
O:
	ii = 2
	goto P
Q:
	ij = cU
	goto R
S:
	ik = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < ik {
		goto g2
	}
	iA = cV
g3:
	if cW != 0 {
		goto g4
	}
	iB = 0
g5:
	dg = iB
	goto g
g2:
	lN = *(*int32)(unsafe.Add(a, uint32(x)))
	cY = lN
	P = cX
	il = cV
	im = ik
	in = cV
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto g7
	}
	cZ = -1
g8:
	io = 0
	ip = 16
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	c1 = int32(uint32(c0) >> (uint(ip) % 32))
	if c1 != 0 {
		goto g9
	}
	iq = io
ha:
	ir = 0
	if c1 != 0 {
		goto hb
	}
	c2 = c0
hc:
	c3 = int32(uint32(c2) >> 8)
	if c3 != 0 {
		goto hd
	}
	is = ir
he:
	if c3 != 0 {
		goto hf
	}
	c4 = c2
hg:
	c5 = int32(uint32(c4) >> 4)
	if c5 != 0 {
		goto hh
	}
	it = 0
hi:
	if c5 != 0 {
		goto hj
	}
	c6 = c4
hk:
	c7 = int32(uint32(c6) >> 2)
	if c7 != 0 {
		goto hl
	}
	iu = 0
hm:
	if c7 != 0 {
		goto hn
	}
	iv = c6
ho:
	if P != 0 {
		goto hp
	}
	iw = iq | base.B2i32(c0 != ir) | is | it | iu + base.B2i32(1 < uint32(iv))
hq:
	ix = (cZ^-1)&32 + il + iw
	iy = 1
	iz = im - iy
	if iz != 0 {
		cY = cY + 4
		P = P - iy
		il = ix
		im = iz
		in = cZ
		goto g6
	}
	iA = ix
	goto g3
g7:
	cZ = in
	goto g8
g9:
	iq = ip
	goto ha
hb:
	c2 = c1
	goto hc
hd:
	is = 8
	goto he
hf:
	c4 = c3
	goto hg
hh:
	it = 4
	goto hi
hj:
	c6 = c5
	goto hk
hl:
	iu = 2
	goto hm
hn:
	iv = c7
	goto ho
hp:
	iw = io
	goto hq
g4:
	iB = iA
	goto g5
T:
	dg = 0
	goto g
U:
	iE = iD
	goto V
W:
	da = c9
	goto X
Y:
	iF = 8
	goto Z
aa:
	dc = db
	goto ab
ac:
	iG = 4
	goto ad
ae:
	de = dd
	goto af
ag:
	iH = 2
	goto ah
ai:
	iI = df
	goto aj
ak:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < iJ {
		goto hr
	}
	iZ = dh
hs:
	if di != 0 {
		goto ht
	}
	i0 = 0
hu:
	dC = i0
	goto h
hr:
	lQ = *(*int32)(unsafe.Add(a, uint32(y)))
	dk = lQ
	Q = dj
	iK = dh
	iL = iJ
	iM = dh
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto hw
	}
	dl = -1
hx:
	iN = 0
	iO = 16
	dm = *(*int32)(unsafe.Add(a, uint32(dk)))
	dn = int32(uint32(dm) >> (uint(iO) % 32))
	if dn != 0 {
		goto hy
	}
	iP = iN
hz:
	iQ = 0
	if dn != 0 {
		goto hA
	}
	do = dm
hB:
	dp = int32(uint32(do) >> 8)
	if dp != 0 {
		goto hC
	}
	iR = iQ
hD:
	if dp != 0 {
		goto hE
	}
	dq = do
hF:
	dr = int32(uint32(dq) >> 4)
	if dr != 0 {
		goto hG
	}
	iS = 0
hH:
	if dr != 0 {
		goto hI
	}
	ds = dq
hJ:
	dt = int32(uint32(ds) >> 2)
	if dt != 0 {
		goto hK
	}
	iT = 0
hL:
	if dt != 0 {
		goto hM
	}
	iU = ds
hN:
	if Q != 0 {
		goto hO
	}
	iV = iP | base.B2i32(dm != iQ) | iR | iS | iT + base.B2i32(1 < uint32(iU))
hP:
	iW = (dl^-1)&32 + iK + iV
	iX = 1
	iY = iL - iX
	if iY != 0 {
		dk = dk + 4
		Q = Q - iX
		iK = iW
		iL = iY
		iM = dl
		goto hv
	}
	iZ = iW
	goto hs
hw:
	dl = iM
	goto hx
hy:
	iP = iO
	goto hz
hA:
	do = dn
	goto hB
hC:
	iR = 8
	goto hD
hE:
	dq = dp
	goto hF
hG:
	iS = 4
	goto hH
hI:
	ds = dr
	goto hJ
hK:
	iT = 2
	goto hL
hM:
	iU = dt
	goto hN
hO:
	iV = iN
	goto hP
ht:
	i0 = iZ
	goto hu
al:
	dC = 0
	goto h
am:
	i3 = i2
	goto an
ao:
	dw = dv
	goto ap
aq:
	i4 = 8
	goto ar
as:
	dy = dx
	goto at
au:
	i5 = 4
	goto av
aw:
	dA = dz
	goto ax
ay:
	i6 = 2
	goto az
aA:
	i7 = dB
	goto aB
aC:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dF = dE - 1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if lS&4 != 0 {
		goto hQ
	}
	if dE == 0 {
		goto hR
	}
	lU = *(*int32)(unsafe.Add(a, uint32(z)))
	dQ = *(*int32)(unsafe.Add(a, uint32(lU+dF<<2)))
	jq = 0
	jr = 16
	dR = int32(uint32(dQ) >> (uint(jr) % 32))
	if dR != 0 {
		goto hS
	}
	js = jq
hT:
	if dR != 0 {
		goto hU
	}
	dS = dQ
hV:
	dT = int32(uint32(dS) >> 8)
	if dT != 0 {
		goto hW
	}
	jt = 0
hX:
	if dT != 0 {
		goto hY
	}
	dU = dS
hZ:
	dV = int32(uint32(dU) >> 4)
	if dV != 0 {
		goto h0
	}
	ju = 0
h1:
	if dV != 0 {
		goto h2
	}
	dW = dU
h3:
	dX = int32(uint32(dW) >> 2)
	if dX != 0 {
		goto h4
	}
	jv = 0
h5:
	if dX != 0 {
		goto h6
	}
	jw = dW
h7:
	dY = dF<<5 | base.B2i32(dQ != jq) | js | jt | ju | jv + base.B2i32(1 < uint32(jw))
u:
	if e < dY {
		goto d
	}
	if e == 0 {
		f = N
		goto b
	}
	jx = 3
	el = e
	em = int32(uint32(e)>>(uint(jx)%32))*jx + 44
	en = 8704
	eo = 827544388
	l = 0
	goto e
hQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 0 < i8 {
		goto h8
	}
	jo = dD
h9:
	if dE != 0 {
		goto ia
	}
	jp = 0
ib:
	dY = jp
	goto u
h8:
	lT = *(*int32)(unsafe.Add(a, uint32(z)))
	dG = lT
	R = dF
	i9 = dD
	ja = i8
	jb = dD
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto id
	}
	dH = -1
ie:
	jc = 0
	jd = 16
	dI = *(*int32)(unsafe.Add(a, uint32(dG)))
	dJ = int32(uint32(dI) >> (uint(jd) % 32))
	if dJ != 0 {
		goto ig
	}
	je = jc
ih:
	jf = 0
	if dJ != 0 {
		goto ii
	}
	dK = dI
ij:
	dL = int32(uint32(dK) >> 8)
	if dL != 0 {
		goto ik
	}
	jg = jf
il:
	if dL != 0 {
		goto im
	}
	dM = dK
in:
	dN = int32(uint32(dM) >> 4)
	if dN != 0 {
		goto io
	}
	jh = 0
ip:
	if dN != 0 {
		goto iq
	}
	dO = dM
ir:
	dP = int32(uint32(dO) >> 2)
	if dP != 0 {
		goto is
	}
	ji = 0
it:
	if dP != 0 {
		goto iu
	}
	jj = dO
iv:
	if R != 0 {
		goto iw
	}
	jk = je | base.B2i32(dI != jf) | jg | jh | ji + base.B2i32(1 < uint32(jj))
ix:
	jl = (dH^-1)&32 + i9 + jk
	jm = 1
	jn = ja - jm
	if jn != 0 {
		dG = dG + 4
		R = R - jm
		i9 = jl
		ja = jn
		jb = dH
		goto ic
	}
	jo = jl
	goto h9
id:
	dH = jb
	goto ie
ig:
	je = jd
	goto ih
ii:
	dK = dJ
	goto ij
ik:
	jg = 8
	goto il
im:
	dM = dL
	goto in
io:
	jh = 4
	goto ip
iq:
	dO = dN
	goto ir
is:
	ji = 2
	goto it
iu:
	jj = dP
	goto iv
iw:
	jk = jc
	goto ix
ia:
	jp = jo
	goto ib
hR:
	dY = 0
	goto u
hS:
	js = jr
	goto hT
hU:
	dS = dR
	goto hV
hW:
	jt = 8
	goto hX
hY:
	dU = dT
	goto hZ
h0:
	ju = 4
	goto h1
h2:
	dW = dV
	goto h3
h4:
	jv = 2
	goto h5
h6:
	jw = dX
	goto h7
aD:
	jy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 0 < jy {
		goto iy
	}
	jO = dZ
iz:
	if d0 != 0 {
		goto iA
	}
	jP = 0
iB:
	ek = jP
	goto i
iy:
	lW = *(*int32)(unsafe.Add(a, uint32(A)))
	d2 = lW
	S = d1
	jz = dZ
	jA = jy
	jB = dZ
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != 0 {
		goto iD
	}
	d3 = -1
iE:
	jC = 0
	jD = 16
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d5 = int32(uint32(d4) >> (uint(jD) % 32))
	if d5 != 0 {
		goto iF
	}
	jE = jC
iG:
	jF = 0
	if d5 != 0 {
		goto iH
	}
	d6 = d4
iI:
	d7 = int32(uint32(d6) >> 8)
	if d7 != 0 {
		goto iJ
	}
	jG = jF
iK:
	if d7 != 0 {
		goto iL
	}
	d8 = d6
iM:
	d9 = int32(uint32(d8) >> 4)
	if d9 != 0 {
		goto iN
	}
	jH = 0
iO:
	if d9 != 0 {
		goto iP
	}
	ea = d8
iQ:
	eb = int32(uint32(ea) >> 2)
	if eb != 0 {
		goto iR
	}
	jI = 0
iS:
	if eb != 0 {
		goto iT
	}
	jJ = ea
iU:
	if S != 0 {
		goto iV
	}
	jK = jE | base.B2i32(d4 != jF) | jG | jH | jI + base.B2i32(1 < uint32(jJ))
iW:
	jL = (d3^-1)&32 + jz + jK
	jM = 1
	jN = jA - jM
	if jN != 0 {
		d2 = d2 + 4
		S = S - jM
		jz = jL
		jA = jN
		jB = d3
		goto iC
	}
	jO = jL
	goto iz
iD:
	d3 = jB
	goto iE
iF:
	jE = jD
	goto iG
iH:
	d6 = d5
	goto iI
iJ:
	jG = 8
	goto iK
iL:
	d8 = d7
	goto iM
iN:
	jH = 4
	goto iO
iP:
	ea = d9
	goto iQ
iR:
	jI = 2
	goto iS
iT:
	jJ = eb
	goto iU
iV:
	jK = jC
	goto iW
iA:
	jP = jO
	goto iB
aE:
	ek = 0
	goto i
aF:
	jS = jR
	goto aG
aH:
	ee = ed
	goto aI
aJ:
	jT = 8
	goto aK
aL:
	eg = ef
	goto aM
aN:
	jU = 4
	goto aO
aP:
	ei = eh
	goto aQ
aR:
	jV = 2
	goto aS
aT:
	jW = ej
	goto aU
aW:
	m.StepsLeft = b - 1
	eq = Fn11754(m, B, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if eq != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = eq
		i = eq
		goto aX
	}
	f = -1
	goto b
aY:
	j3 = 7
	goto aZ
a0:
	m.StepsLeft = b - 1
	g = Fn7247(m, l1)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	l9 = Fn6508(m, l8)
	a = m.M
	b = m.StepsLeft
	C = base.I32_div_s(l9+7, int32(8))
	ma = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	mb = Fn6508(m, ma)
	a = m.M
	b = m.StepsLeft
	j4 = c + 28
	j5 = c + 20
	j6 = c + 24
	if j4 != 0 {
		goto iX
	}
iY:
	if j5 != 0 {
		goto iZ
	}
i0:
	if j6 != 0 {
		goto i1
	}
i2:
	mf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j7 = 1
	m.StepsLeft = b - 1
	mg = Fn6522(m, mf, er, 4, j7, j7)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j8 = i + 20
	if C < 0 {
		goto i3
	}
	j9 = 1
	m.StepsLeft = b - 1
	mi = Fn6522(m, mh, j8, C, j9, j9)
	a = m.M
	b = m.StepsLeft
i3:
	if l == 0 {
		goto l
	}
	ka = c + 16
	kb = c + 12
	if ka != 0 {
		goto i4
	}
i5:
	if kb != 0 {
		goto i6
	}
i7:
	kc = c + 4
	kd = c + 8
	if kc != 0 {
		goto i8
	}
i9:
	if c != 0 {
		goto ja
	}
jb:
	if kd != 0 {
		goto jc
	}
jd:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ke = j8 + C
	d = (mb + 15) >> 4
	if d < 0 {
		goto je
	}
	kf = 1
	m.StepsLeft = b - 1
	mp = Fn6522(m, mo, ke, d, kf, kf)
	a = m.M
	b = m.StepsLeft
je:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = d + ke
	if d < 0 {
		goto jf
	}
	kh = 1
	m.StepsLeft = b - 1
	mr = Fn6522(m, mq, kg, d, kh, kh)
	a = m.M
	b = m.StepsLeft
jf:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ki = d + kg
	if d < 0 {
		goto jg
	}
	kj = 1
	m.StepsLeft = b - 1
	mt = Fn6522(m, ms, ki, d, kj, kj)
	a = m.M
	b = m.StepsLeft
jg:
	mu = *(*int32)(unsafe.Add(a, uint32(c)))
	kk = d + ki
	if d < 0 {
		goto jh
	}
	kl = 1
	m.StepsLeft = b - 1
	mv = Fn6522(m, mu, kk, d, kl, kl)
	a = m.M
	b = m.StepsLeft
jh:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	km = d + kk
	if d < 0 {
		goto ji
	}
	kn = 1
	m.StepsLeft = b - 1
	mx = Fn6522(m, mw, km, d, kn, kn)
	a = m.M
	b = m.StepsLeft
ji:
	my = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C < 0 {
		goto jj
	}
	ko = 1
	m.StepsLeft = b - 1
	mz = Fn6522(m, my, d+km, C, ko, ko)
	a = m.M
	b = m.StepsLeft
jj:
	goto l
iX:
	mc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(j4))) = mc
	goto iY
iZ:
	md = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j5))) = md
	goto i0
i1:
	me = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(j6))) = me
	goto i2
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(ka))) = mj
	goto i5
i6:
	mk = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(kb))) = mk
	goto i7
i8:
	ml = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ml
	goto i9
ja:
	mm = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	goto jb
jc:
	mn = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(kd))) = mn
	goto jd
a1:
	mB = *(*int32)(unsafe.Add(a, uint32(es)+64))
	*(*int32)(unsafe.Add(a, uint32(et))) = mB
	goto a2
a3:
	mC = *(*int32)(unsafe.Add(a, uint32(es)+68))
	*(*int32)(unsafe.Add(a, uint32(eu))) = mC
	goto a4
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < kp {
		goto jk
	}
	kF = ev
jl:
	if ew != 0 {
		goto jm
	}
	kG = 0
jn:
	eQ = kG
	goto j
jk:
	mE = *(*int32)(unsafe.Add(a, uint32(E)))
	ey = mE
	T = ex
	kq = ev
	kr = kp
	ks = ev
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto jp
	}
	ez = -1
jq:
	kt = 0
	ku = 16
	eA = *(*int32)(unsafe.Add(a, uint32(ey)))
	eB = int32(uint32(eA) >> (uint(ku) % 32))
	if eB != 0 {
		goto jr
	}
	kv = kt
js:
	kw = 0
	if eB != 0 {
		goto jt
	}
	eC = eA
ju:
	eD = int32(uint32(eC) >> 8)
	if eD != 0 {
		goto jv
	}
	kx = kw
jw:
	if eD != 0 {
		goto jx
	}
	eE = eC
jy:
	eF = int32(uint32(eE) >> 4)
	if eF != 0 {
		goto jz
	}
	ky = 0
jA:
	if eF != 0 {
		goto jB
	}
	eG = eE
jC:
	eH = int32(uint32(eG) >> 2)
	if eH != 0 {
		goto jD
	}
	kz = 0
jE:
	if eH != 0 {
		goto jF
	}
	kA = eG
jG:
	if T != 0 {
		goto jH
	}
	kB = kv | base.B2i32(eA != kw) | kx | ky | kz + base.B2i32(1 < uint32(kA))
jI:
	kC = (ez^-1)&32 + kq + kB
	kD = 1
	kE = kr - kD
	if kE != 0 {
		ey = ey + 4
		T = T - kD
		kq = kC
		kr = kE
		ks = ez
		goto jo
	}
	kF = kC
	goto jl
jp:
	ez = ks
	goto jq
jr:
	kv = ku
	goto js
jt:
	eC = eB
	goto ju
jv:
	kx = 8
	goto jw
jx:
	eE = eD
	goto jy
jz:
	ky = 4
	goto jA
jB:
	eG = eF
	goto jC
jD:
	kz = 2
	goto jE
jF:
	kA = eH
	goto jG
jH:
	kB = kt
	goto jI
jm:
	kG = kF
	goto jn
a6:
	eQ = 0
	goto j
a7:
	kJ = kI
	goto a8
a9:
	eK = eJ
	goto ba
bb:
	kK = 8
	goto bc
bd:
	eM = eL
	goto be
bf:
	kL = 4
	goto bg
bh:
	eO = eN
	goto bi
bj:
	kM = 2
	goto bk
bl:
	kN = eP
	goto bm
bp:
	kT = eu
	goto bq
br:
	U = 20
	goto bs
	goto k
}
func Fn11334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+68))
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
	U = *(*int32)(unsafe.Add(a, uint32(l1)+64))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c, d, C, D, E, l, u, F, G, ay, az, aA, aB, aC, H int32
	var I, v, J, K, w, aD, aE, aF, L, N, g, x, O, P, n, aG int32
	var Q, R, e, h, aH, S, aI, aJ, aK, aL, o, aM, T, y, U, aN int32
	var aO, aP, aQ, aR, V, W, z, X, Y, Z, aS, aT, aU, aV, aW, aa int32
	var ab, p, ac, ad, aX, aY, aZ, a0, ae, af, ag, ah, A, ai, a1, a2 int32
	var aj, ak, q, al, am, r, a3, an, ao, f, i, a4, ap, a5, a6, a7 int32
	var a8, s, a9, aq, B, ba, bb, bc, ar, as, at, au, bd, be, bf, j int32
	var k, bg, av, bh, bi, bj, bk, aw, t int32
	_, _, _, _, _, _ = aP, aS, aU, ba, bd, bi
	ax = m.G0
	c = ax - 16
	m.G0 = c
	d = l7 & 512
	C = l7 & 256
	if l3 != 0 {
		goto i
	}
	if C != 0 {
		goto j
	}
	aj = 0
	if aj < l5 {
		goto k
	}
	ak = aj
l:
	q = l2
	al = ak + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al - 1
	if am != 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ar = l4 - l5
	if uint32(ar) <= uint32(l4) {
		goto o
	}
	as = 0
p:
	at = as + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at - 1
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bd = Fn4603(m, l0, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	if bf == 0 {
		at = au
		goto q
	}
c:
	t = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	if l6 != 0 {
		goto r
	}
s:
	bk = *(*int32)(unsafe.Add(a, _consts[53]))
	if bk != 0 {
		goto t
	}
	aw = 0
u:
	t = aw
	goto d
i:
	if C != 0 {
		goto v
	}
	L = 0
	if L < l5 {
		goto w
	}
	N = L
x:
	g = l2
	x = l3
	O = N + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P != 0 {
		goto z
	}
	if d == 0 {
		goto b
	}
	V = l4 - l5
	if uint32(V) <= uint32(l4) {
		goto A
	}
	W = 0
B:
	z = l3 + l5<<2
	X = W + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X - 1
	if Y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	aU = Fn4603(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[53]))
	if aW == 0 {
		z = z + 4
		X = Y
		goto C
	}
	goto c
v:
	D = 0
	if D < l5 {
		goto F
	}
	E = D
G:
	l = l2
	u = l3
	F = E + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G != 0 {
		goto I
	}
	if d == 0 {
		goto b
	}
	H = l4 - l5
	if uint32(H) <= uint32(l4) {
		goto J
	}
	I = 0
K:
	v = l3 + l5<<2
	J = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K == 0 {
		goto b
	}
	w = -1
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn12176(m, l0, 0, w, w, aD, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[53]))
	if aF == 0 {
		v = v + 4
		J = K
		goto L
	}
	t = w
	goto d
F:
	E = l5
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12176(m, l0, l1, ay, az, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[53]))
	if aC == 0 {
		l = l + 8
		u = u + 4
		F = G
		goto H
	}
	goto c
a:
	m.StepsLeft = b
	return 0
J:
	I = H
	goto K
w:
	N = l5
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == -1 {
		goto M
	}
	Q = l1 + n
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e = R - n
	if 2 <= uint32(e) {
		goto N
	}
	if n == R {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[11])))
	o = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 != 0 {
		goto P
	}
	T = 262
Q:
	y = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	aP = Fn4603(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[53]))
	if aR == 0 {
		g = g + 8
		x = x + 4
		O = P
		goto y
	}
	goto c
M:
	if d != 0 {
		y = 1
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = 6
	goto f
N:
	m.StepsLeft = b - 1
	h = Fn5033(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = h + 16
	if e != 0 {
		goto T
	}
U:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(aI)
	o = h
	goto e
T:
	base.MemoryCopy(m, S, Q, e)
	goto U
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	o = aJ
	goto e
P:
	T = 6
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12180(m, l0, U, c, base.B2i32(aN == -1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto S
A:
	W = V
	goto B
D:
	m.StepsLeft = b - 1
	aS = Fn4587(m, l0, Z, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto E
j:
	aa = 0
	if aa < l5 {
		goto V
	}
	ab = aa
W:
	p = l2
	ac = ab + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac - 1
	if ad != 0 {
		goto Y
	}
	if d == 0 {
		goto b
	}
	ae = l4 - l5
	if uint32(ae) <= uint32(l4) {
		goto Z
	}
	af = 0
aa:
	ag = af + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag - 1
	if ah == 0 {
		goto b
	}
	A = -1
	ai = 0
	m.StepsLeft = b - 1
	Fn12176(m, l0, ai, A, A, ai, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a2 == 0 {
		ag = ah
		goto ab
	}
	t = A
	goto d
V:
	ab = l5
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	m.StepsLeft = b - 1
	Fn12176(m, l0, l1, aX, aY, 0, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a0 == 0 {
		p = p + 8
		ac = ad
		goto X
	}
	goto c
Z:
	af = ae
	goto aa
k:
	ak = l5
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto ac
	}
	an = l1 + r
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ao - r
	if 2 <= uint32(f) {
		goto ad
	}
	if r == ao {
		goto ae
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[11])))
	s = a8
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a9&64 != 0 {
		goto af
	}
	aq = 262
ag:
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	ba = Fn4603(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[53]))
	if bc == 0 {
		q = q + 8
		al = am
		goto m
	}
	goto c
ac:
	if d != 0 {
		B = 1
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	B = 6
	goto h
ad:
	m.StepsLeft = b - 1
	i = Fn5033(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ap = i + 16
	if f != 0 {
		goto ah
	}
ai:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ap))) = uint8(a5)
	s = i
	goto g
ah:
	base.MemoryCopy(m, ap, an, f)
	goto ai
ae:
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	s = a6
	goto g
af:
	aq = 6
	goto ag
o:
	as = ar
	goto p
r:
	m.StepsLeft = b - 1
	j = Fn23713(m, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn5030(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	av = k + 16
	if j != 0 {
		goto aj
	}
ak:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	bi = Fn4595(m, l0, 8861305, 4, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto s
aj:
	base.MemoryCopy(m, av, l6, j)
	goto ak
t:
	aw = -1
	goto u
}
func Fn13807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bO, h, aB, o, aC, bP, bQ, c, bR, aD, aE, bS, bT, w, aF int32
	var bU, U, V, aG, bV, bW, aH, aI, x, W, bX, aJ, aK, bY, bZ, aL int32
	var b0, b1, b2, aM, b3, aN, b4, aO, b5, b6, j, aP, aQ, y, aR, b7 int32
	var b8, X, p, e, aS, q, k, aT, Y, Z, aa, z, A, b9, ab, ac int32
	var aU, ad, aV, aW, ae, B, C, ca, af, ag, aX, ah, aY, aZ, r, a0 int32
	var ai, cb, aj, a1, a2, s, a3, a4, D, E, F, cc, a5, cd, a6, ce int32
	var a7, cf, a8, a9, ba, ak, al, bb, cg, bc, bd, t, ch, G, be, am int32
	var d, l, an, ci, bf, cj, bg, ck, cl, cm, cn, ao, u, bh, f, v int32
	var n, ap, aq, ar, H, I, co, as, at, bi, au, bj, bk, av, J, K int32
	var cp, aw, ax, bl, ay, bm, bn, L, bo, az, bp, bq, N, cq, br, cr int32
	var cs, ct, O, P, cu, bs, aA, bt, cv, i int32
	var bu, Q, bv, bw, bx, by, cw, bz, R, bA, bB, bC, bD, cx, bE, S int64
	var bF, bG, bH, bI, cy, bJ, T, bK, bL, bM, bN, cz int64
	_, _, _, _ = b9, ca, co, cp
	g = 0
	bO = m.G0
	h = bO - 16
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if aB == g {
		i = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = 65535
	if base.B2i32(o == 0)|base.B2i32(l2 == aC)&base.B2i32(l3 == aC) != 0 {
		i = g
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bP) <= uint32(l2) {
		i = g
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = bQ + l2*20
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bR) <= uint32(l3) {
		i = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		i = g
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = h + 12
	m.StepsLeft = b - 1
	aK = Fn13680(m, x, 4, W, bX, W, aJ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aK
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bZ == 0 {
		goto l
	}
	aN = aK
m:
	m.StepsLeft = b - 1
	Fn13624(m, x, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aO
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn13624(m, x, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	t = aO
c:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ch != 0 {
		G = t
		goto d
	}
	i = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return i
d:
	if aE != 0 {
		goto n
	}
	be = 1
o:
	am = 0
	d = bT + (aD+bS)<<(uint(base.B2i32(aE != am))%32)*l3
	l = am
	an = am
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ci+l<<2)))
	if G != 0 {
		goto q
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if bg == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+bf<<2)))
	ao = cl
	u = cn
	bh = bg
	f = 65536
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.B2i32(v == n)|base.B2i32(v == 0) != 0 {
		L = f
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if n <= ap {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aq <= n {
		goto e
	}
	if n < v {
		goto t
	}
	av = aq - n
	J = aq - v
	K = 0
	bJ = base.I64_extend_i32_s(J)
	cp = base.B2i32(J < K)
	if J < K {
		goto u
	}
	T = bJ
v:
	if T == 0 {
		goto w
	}
	bK = base.I64_extend_i32_s(av)
	if av < 0 {
		goto x
	}
	bL = bK
y:
	bM = base.I64_extend_i32_s(f)
	if f < 0 {
		goto z
	}
	bN = bM
A:
	cz = base.I64_div_u_s(bL*bN+int64(uint64(T)>>1), T)
	aw = base.I32_wrap_i64(cz)
B:
	ax = 0
	bl = f>>31 | 1
	if av < ax {
		goto C
	}
	ay = bl
D:
	if J < K {
		goto E
	}
	bm = ay
F:
	if bm < 0 {
		goto G
	}
	bn = aw
H:
	L = bn
h:
	bo = bh - 1
	if bo != 0 {
		ao = ao + 4
		u = u + 12
		bh = bo
		f = L
		goto s
	}
	az = L
I:
	if az == 0 {
		goto e
	}
	bp = az
J:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cq != 0 {
		goto K
	}
	if uint32(l) < uint32(bq) {
		goto L
	}
	O = base.I32_extend8_s(N)
	P = d + 1
f:
	bs = P
	aA = O*bp + an
M:
	bt = l + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bt) < uint32(cv) {
		d = bs
		l = bt
		an = aA
		goto p
	}
	i = (aA + 32768) >> 16
	goto a
i:
	if j == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aP != 0 {
		goto O
	}
P:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if s == 0 {
		t = j
		goto c
	}
	a3 = s & 3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 4 <= uint32(s) {
		goto Q
	}
	a9 = 0
R:
	ba = a9 << 2
	ak = ba + a4
	al = o + ba
	bb = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	bc = 4
	bd = bb - 1
	if bd != 0 {
		ak = ak + bc
		al = al + bc
		bb = bd
		goto S
	}
	t = j
	goto c
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if aF == 0 {
		G = w
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = o
	V = bU
	aG = aF
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV != bW {
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
		j = w
		goto i
	}
	aH = 4
	aI = aG - 1
	if aI != 0 {
		U = U + aH
		V = V + aH
		aG = aI
		goto T
	}
	G = w
	goto d
b:
	m.StepsLeft = b
	return 0
l:
	aL = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	m.StepsLeft = b - 1
	b1 = Fn13680(m, x, 4, aL, b0, aL, aJ)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b3 == 0 {
		j = aM
		goto i
	}
	aN = aM
	goto m
N:
	t = 0
	goto c
O:
	aQ = aP
	y = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 0 {
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+y<<2)))
	X = o
	p = b8
	e = 65536
	aS = aR
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	if q == k {
		r = e
		goto g
	}
	if q == 0 {
		r = e
		goto g
	}
	aT = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if k <= Y {
		ai = aT
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if Z <= k {
		ai = aT
		goto j
	}
	if k < q {
		goto X
	}
	ae = Z - k
	B = Z - q
	C = 0
	bz = base.I64_extend_i32_s(B)
	ca = base.B2i32(B < C)
	if B < C {
		goto Y
	}
	R = bz
Z:
	if R == 0 {
		goto aa
	}
	bA = base.I64_extend_i32_s(ae)
	if ae < 0 {
		goto ab
	}
	bB = bA
ac:
	bC = base.I64_extend_i32_s(e)
	if e < 0 {
		goto ad
	}
	bD = bC
ae:
	cx = base.I64_div_u_s(bB*bD+int64(uint64(R)>>1), R)
	af = base.I32_wrap_i64(cx)
af:
	ag = 0
	aX = e>>31 | 1
	if ae < ag {
		goto ag
	}
	ah = aX
ah:
	if B < C {
		goto ai
	}
	aY = ah
aj:
	if aY < 0 {
		goto ak
	}
	aZ = af
al:
	r = aZ
g:
	a0 = aS - 1
	if a0 != 0 {
		X = X + 4
		p = p + 12
		e = r
		aS = a0
		goto W
	}
	ai = r
j:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = cb
	a1 = ai
am:
	*(*int32)(unsafe.Add(a, uint32(j+y<<2))) = a1
	a2 = y + 1
	if uint32(a2) < uint32(aj) {
		aQ = aj
		y = a2
		goto U
	}
	goto P
V:
	aj = aQ
	a1 = 65536
	goto am
X:
	aa = k - Y
	z = q - Y
	A = 0
	bu = base.I64_extend_i32_s(z)
	b9 = base.B2i32(z < A)
	if z < A {
		goto an
	}
	Q = bu
ao:
	if Q == 0 {
		goto ap
	}
	bv = base.I64_extend_i32_s(aa)
	if aa < 0 {
		goto aq
	}
	bw = bv
ar:
	bx = base.I64_extend_i32_s(e)
	if e < 0 {
		goto as
	}
	by = bx
at:
	cw = base.I64_div_u_s(bw*by+int64(uint64(Q)>>1), Q)
	ab = base.I32_wrap_i64(cw)
au:
	ac = 0
	aU = e>>31 | 1
	if aa < ac {
		goto av
	}
	ad = aU
aw:
	if z < A {
		goto ax
	}
	aV = ad
ay:
	if aV < 0 {
		goto az
	}
	aW = ab
aA:
	r = aW
	goto g
an:
	Q = 0 - bu
	goto ao
ap:
	ab = 2147483647
	goto au
aq:
	bw = 0 - bv
	goto ar
as:
	by = 0 - bx
	goto at
av:
	ad = ac - aU
	goto aw
ax:
	aV = ac - ad
	goto ay
az:
	aW = A - ab
	goto aA
Y:
	R = 0 - bz
	goto Z
aa:
	af = 2147483647
	goto af
ab:
	bB = 0 - bA
	goto ac
ad:
	bD = 0 - bC
	goto ae
ag:
	ah = ag - aX
	goto ah
ai:
	aY = ag - ah
	goto aj
ak:
	aZ = C - af
	goto al
Q:
	D = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + a4
	F = D + o
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	a5 = 4
	cd = *(*int32)(unsafe.Add(a, uint32(F+a5)))
	*(*int32)(unsafe.Add(a, uint32(E+a5))) = cd
	a6 = 8
	ce = *(*int32)(unsafe.Add(a, uint32(F+a6)))
	*(*int32)(unsafe.Add(a, uint32(E+a6))) = ce
	a7 = 12
	cf = *(*int32)(unsafe.Add(a, uint32(F+a7)))
	*(*int32)(unsafe.Add(a, uint32(E+a7))) = cf
	a8 = D + 16
	if s<<2&262128 != a8 {
		D = a8
		goto aB
	}
	if a3 == 0 {
		t = j
		goto c
	}
	a9 = s & 65532
	goto R
n:
	be = 2
	goto o
e:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bs = int32(int64(d) + int64(be<<(uint(base.B2i32(uint32(l) < uint32(cu)))%32)))
	aA = an
	goto M
q:
	cj = *(*int32)(unsafe.Add(a, uint32(G+bf<<2)))
	az = cj
	goto I
r:
	bp = 65536
	goto J
t:
	ar = n - ap
	H = v - ap
	I = 0
	bE = base.I64_extend_i32_s(H)
	co = base.B2i32(H < I)
	if H < I {
		goto aC
	}
	S = bE
aD:
	if S == 0 {
		goto aE
	}
	bF = base.I64_extend_i32_s(ar)
	if ar < 0 {
		goto aF
	}
	bG = bF
aG:
	bH = base.I64_extend_i32_s(f)
	if f < 0 {
		goto aH
	}
	bI = bH
aI:
	cy = base.I64_div_u_s(bG*bI+int64(uint64(S)>>1), S)
	as = base.I32_wrap_i64(cy)
aJ:
	at = 0
	bi = f>>31 | 1
	if ar < at {
		goto aK
	}
	au = bi
aL:
	if H < I {
		goto aM
	}
	bj = au
aN:
	if bj < 0 {
		goto aO
	}
	bk = as
aP:
	L = bk
	goto h
aC:
	S = 0 - bE
	goto aD
aE:
	as = 2147483647
	goto aJ
aF:
	bG = 0 - bF
	goto aG
aH:
	bI = 0 - bH
	goto aI
aK:
	au = at - bi
	goto aL
aM:
	bj = at - au
	goto aN
aO:
	bk = I - as
	goto aP
u:
	T = 0 - bJ
	goto v
w:
	aw = 2147483647
	goto B
x:
	bL = 0 - bK
	goto y
z:
	bN = 0 - bM
	goto A
C:
	ay = ax - bl
	goto D
E:
	bm = ax - ay
	goto F
G:
	bn = K - aw
	goto H
K:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if !(uint32(l) < uint32(bq)) {
		O = base.I32_extend16_s(N<<8 | br)
		P = d + 2
		goto f
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	O = cr | (br<<16 | N<<24 | cs<<8)
	P = d + 4
	goto f
L:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	O = base.I32_extend16_s(ct | N<<8)
	P = d + 2
	goto f
}
func Fn13925(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, i, aR, d, aS, aT, c, j, l, aU, aV, aW, n, aX, aY, aZ int32
	var g, P, e, Q, a0, a1, a2, R, S, a3, T, U, a4, a5, V, W int32
	var a6, a7, X, a8, a9, u, ba, Y, Z, k, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, v, aa, w, ab, bn, bo, bp, ac, ad, bq int32
	var br, ae, bs, f, h, af, x, bt, bu, bv, ag, bw, bx, by, bz, bA int32
	var ah, bB, bC, bD, o, y, bE, p, bF, bG, ai, bH, aj, bI, ak, bJ int32
	var bK, bL, bM, z, A, bN, bO, al, q, B, am, an, C, r, D, E int32
	var ao, ap, F, aq, ar, as, at, au, av, bP, aw, ax, G, s, H, I int32
	var ay, az, J, aA, aB, aC, aD, aE, aF, bQ, aG, aH, K, t, L, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, bR int32
	_, _, _, _, _ = bc, bf, bi, bl, bo
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(c) {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(j != 91)&base.B2i32(9 < uint32((j-48)&255)) == 0 {
		goto o
	}
	if uint32(d) <= uint32(c+17) {
		goto f
	}
	am = 8649667
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an == 0 {
		goto p
	}
	C = c + 1
	r = am
	D = 15
	E = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(D == ao)|(base.B2i32(E != ap)|base.B2i32(ap == ao)) != 0 {
		as = r
		at = E
		goto r
	}
	F = 1
	aq = r + F
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 0 {
		C = C + F
		r = aq
		D = D - F
		E = ar
		goto q
	}
	as = aq
	at = 0
r:
	au = as
	av = at
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av-bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 2
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 91 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = aV
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(aZ) {
		goto b
	}
	g = l1 + 100
	P = 256
	if P <= n {
		goto v
	}
	e = n
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if Q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn13624(m, l, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn13624(m, l, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if S == R {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = e
	T = 0
	U = i + 12
	m.StepsLeft = b - 1
	a4 = Fn13680(m, l, 2, T, e, T, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = a4
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V != 0 {
		B = V
		goto d
	}
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn13680(m, l, 4, W, e, W, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a6
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != 0 {
		B = X
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	u = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, g, e, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if u != 0 {
		B = u
		goto d
	}
	if n <= 0 {
		goto h
	}
	Y = e & 3
	Z = 0
	if 4 <= uint32(e) {
		goto x
	}
	aa = Z
y:
	w = aa
	ab = Y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, w, 8654567, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		w = w + ac
		ab = ad
		goto z
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ae) {
		q = c
		goto e
	}
	bs = base.B2i32(j == 91)
	f = ae
	h = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch af - 93 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
c:
	ag = 0
	if base.B2i32(bs == ag)&base.B2i32(9 < uint32((af-48)&255)) == ag {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bD != 0 {
		goto b
	}
	z = f
	A = h
i:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(al) < uint32(d) {
		f = al
		h = A
		goto A
	}
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	n = 256
	goto u
v:
	e = P
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	goto b
x:
	k = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 8654567, 8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+1, 8654567, 8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+2, 8654567, 8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+3, 8654567, 8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = k + 4
	if v != e&-4 {
		k = v
		goto E
	}
	if Y == 0 {
		goto h
	}
	aa = v
	goto y
B:
	q = f + 1
	goto e
C:
	x = f + 3
	if uint32(d) <= uint32(x) {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bt != 101 {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bu != 102 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch bv {
	case 0, 9, 10, 12, 13, 32, 37, 40, 41, 47, 60, 62, 91, 93, 123, 125:
		q = x
		goto e
	default:
		goto c
	}
j:
	if uint32(d) <= uint32(o+2) {
		goto k
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(bE != 47)|base.B2i32(n <= h) != 0 {
		goto k
	}
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ai) {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bH != 0 {
		goto b
	}
	if h < e {
		goto F
	}
G:
	z = p
	A = h + 1
	goto i
D:
	if j == 91 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != ah {
		o = ah
		y = bx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
H:
	o = f
	y = h
	goto j
k:
	if j != 91 {
		z = o
		A = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
F:
	aj = ai - p
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	ak = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, y, p, aj+1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak
	if ak != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+y<<2)))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+aj))) = uint8(bM)
	goto G
f:
	if uint32(d) <= uint32(c+15) {
		goto l
	}
	aw = 8649502
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 0 {
		goto I
	}
	G = c + 1
	s = aw
	H = 13
	I = ax
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(H == ay)|(base.B2i32(I != az)|base.B2i32(az == ay)) != 0 {
		aC = s
		aD = I
		goto K
	}
	J = 1
	aA = s + J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aB != 0 {
		G = G + J
		s = aA
		H = H - J
		I = aB
		goto J
	}
	aC = aA
	aD = 0
K:
	aE = aC
	aF = aD
L:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-bQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 4
	goto b
p:
	au = am
	av = 0
	goto s
l:
	if uint32(d) <= uint32(c+18) {
		goto m
	}
	aG = 8649684
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == 0 {
		goto M
	}
	K = c + 1
	t = aG
	L = 16
	N = aH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(L == aI)|(base.B2i32(N != aJ)|base.B2i32(aJ == aI)) != 0 {
		aM = t
		aN = N
		goto O
	}
	O = 1
	aK = t + O
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL != 0 {
		K = K + O
		t = aK
		L = L - O
		N = aL
		goto N
	}
	aM = aK
	aN = 0
O:
	aO = aM
	aP = aN
P:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP-bR != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 3
	goto b
I:
	aE = aw
	aF = 0
	goto L
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 162
	goto b
M:
	aO = aG
	aP = 0
	goto P
}
func Fn14071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, d, aN, aO, j, Z, aa, aP, z, aQ, aR, A, ab, aS, aT int32
	var aU, aV, aW, k, ac, o, aX, ad, ae, aY, aZ, a0, a1, a2, B, l int32
	var a3, p, a4, a5, a6, af, a7, q, a8, a9, ba, ag, bb, n, bc, bd int32
	var ah, be, bf, bg, ai, C, f, e, g, h, aj, ak, bh, bi, bj, bk int32
	var bl, al, bm, r, am, bn, an, ao, D, ap, bo, aq, bp, E, bq, br int32
	var bs, bt, bu, ar, F, as, G, H, I, s, at, J, K, au, av, aw int32
	var L, N, bv, bw, bx, by, ax, bz, bA, bB, ay, az, bC, aA, bD, bE int32
	var bF, bG, O, bH, P, Q, R, bI, bJ, aB, t, i, u, bK, S, T int32
	var aC, U, V, W, v, aD, X, Y, bL, bM, bN, aE, bO, bP, bQ, bR int32
	var bS, bT, aF, bU, aG, w, bV, bW, bX, bY, bZ, aH, b0, b1, b2, b3 int32
	var b4, b5, aI, b6, b7, b8, b9, ca, cb, aJ, cc, cd, ce, cf, cg, ch int32
	var aK, ci, cj, ck, cl, cm, cn, aL, co, cp, cq, cr, cs, ct, aM, cu int32
	var c int32
	_ = bA
	x = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = 3
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(Z) {
		c = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((aa-48)&255) <= 9 {
		goto i
	}
	if aa != 60 {
		c = j
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(k) {
		goto j
	}
	ac = k
	o = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = aX - 47
	if ad != 0 {
		goto l
	}
	ae = o + 1
m:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(B) < uint32(d) {
		ac = B
		o = ae
		goto k
	}
	l = B
d:
	if uint32(d) <= uint32(l) {
		c = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if a3 != 0 {
		c = j
		goto b
	}
	p = l1 + 192
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	af = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, p, a4, y)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if af != 0 {
		c = af
		goto b
	}
	q = l1 + 144
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	ag = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, q, a8, y)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ag != 0 {
		c = ag
		goto b
	}
	n = l1 + 240
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	ah = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, n, 4, y)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ah != 0 {
		c = ah
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ai) {
		goto n
	}
	C = 0
	f = ai
	e = C
	g = C
	h = C
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj != 101 {
		goto p
	}
	ak = f + 3
	if uint32(d) <= uint32(ak) {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bh != 110 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bi != 100 {
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch bj {
	case 0, 9, 10, 12, 13, 32:
		t = e
		i = g
		u = h
		goto f
	default:
	}
e:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(al) {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bm != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch r - 40 {
	case 0, 7:
		goto r
	default:
		P = e
		Q = g
		R = h
	}
s:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aB) < uint32(d) {
		f = aB
		e = P
		g = Q
		h = R
		goto o
	}
	t = P
	i = Q
	u = R
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = t
	if u&255 == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	S = *(*int32)(unsafe.Add(a, uint32(bK)))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(T == 0)|base.B2i32(T != aC) != 0 {
		X = T
		Y = aC
		goto g
	}
	U = 8654568
	V = S + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if v == 0 {
		X = v
		Y = W
		goto g
	}
	aD = 1
	if v == W {
		U = U + aD
		V = V + aD
		goto u
	}
	X = v
	Y = W
g:
	if X-Y == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aE = m.T0[bN].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 0, S, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aE != 0 {
		c = aE
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aF = m.T0[bT].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 1, bQ, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aF != 0 {
		c = aF
		goto b
	}
	aG = 2
	w = i << (uint(aG) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(w+bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+w)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aH = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, aG, bW, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aH != 0 {
		c = aH
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+w)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+w)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aI = m.T0[b5].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 3, b2, b4)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aI != 0 {
		c = aI
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aJ = m.T0[cb].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, i, b8, ca)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aJ != 0 {
		c = aJ
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aK = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, i, ce, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aK != 0 {
		c = aK
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aL = m.T0[cn].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, 0, ck, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aL != 0 {
		c = aL
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aM = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, 0, cq, cs)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aM == 0 {
		goto c
	}
	c = aM
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	z = m.T0[aP].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = z
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aR != 0 {
		goto c
	}
	if z < 0 {
		c = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = (d - A) >> 2
	if z <= ab {
		l = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ab
	l = A
	goto d
j:
	l = k
	goto d
l:
	if ad != 15 {
		ae = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = o
	l = k
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	c = 3
	goto b
p:
	if aj == 62 {
		t = e
		i = g
		u = h
		goto f
	}
	goto e
q:
	c = 3
	goto b
r:
	am = 3
	bn = base.B2i32(r == 40)
	if r == 40 {
		goto v
	}
	an = 2
w:
	if uint32(d) <= uint32(f+an) {
		c = am
		goto b
	}
	ao = 1
	D = f + ao
	ap = al - D - bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aq = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, e, D, ap+ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aq != 0 {
		c = aq
		goto b
	}
	E = e << 2
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	br = *(*int32)(unsafe.Add(a, uint32(E+bq)))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+br))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bt == 46 {
		goto x
	}
	L = g
	N = h
y:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if r == 40 {
		goto z
	}
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ay) {
		c = 3
		goto b
	}
	az = ay - ax
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aA = m.T0[bC].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, e, ax, az+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aA != 0 {
		c = aA
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+E)))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+az))) = uint8(bG)
	O = e + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bH <= O {
		t = O
		i = L
		u = N
		goto f
	}
	P = O
	Q = L
	R = N
	goto s
v:
	an = am
	goto w
x:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(bu+E)))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(F == 0)|base.B2i32(F != as) != 0 {
		J = F
		K = as
		goto h
	}
	G = 8654568
	H = ar + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if s == 0 {
		J = s
		K = I
		goto h
	}
	at = 1
	if s == I {
		G = G + at
		H = H + at
		goto B
	}
	J = s
	K = I
h:
	au = J - K
	if au != 0 {
		goto C
	}
	av = 1
D:
	if au != 0 {
		goto E
	}
	aw = e
F:
	L = aw
	N = av
	goto y
C:
	av = h
	goto D
E:
	aw = g
	goto F
z:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto A
t:
	c = 3
	goto b
}
func Fn14126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, h, at, L, au, av, aw, d, ax, ay, az, N, aA, aB, aC int32
	var n, O, aD, P, o, aE, Q, p, q, aF, R, r, S, aG, i, T int32
	var s, aH, U, t, u, aI, V, v, W, aJ, j, X, aK, w, aL, aM int32
	var Y, aN, Z, aa, aO, ab, aP, x, ac, aQ, ad, aR, ae, aS, aT, aU int32
	var aV, af, y, aW, aX, aY, aZ, a0, a1, a2, a3, e, z, a4, k, f int32
	var ag, a5, ah, a6, a7, a8, a9, ba, A, ai, bb, aj, B, bc, ak, C int32
	var D, bd, al, E, am, be, l, an, F, bf, ao, G, H, bg, ap, I int32
	var aq, bh, J, g, bi, bj, ar, bk, bl, K, bm int32
	as = m.G0
	c = as - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	L = Fn13639(m, l1, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	j = l0 + 108
	m.StepsLeft = b - 1
	X = Fn13639(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	af = X
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == aW {
		goto k
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = a2 + a3<<4
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 82 <= uint32(z) {
		goto m
	}
	k = z<<4 + 11337280
n:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	switch ag - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		g = f
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	ar = Fn13638(m, g, bi, bj, h)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	if ar != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bl + 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return bm
a:
	m.StepsLeft = b
	return 0
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	d = av + aw<<4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ax - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
	default:
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(aH)>>(uint(s&7)%32))&1 == 0 {
		goto t
	}
	U = s
	t = 0
	u = l2 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(t) {
		goto v
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[56]))))
	V = aI + t*10
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	W = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(aJ)>>(uint(v&7)%32))&W != 0 {
		U = v
		t = V
		u = u + W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	goto b
s:
	n = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aD = base.B2i32(O == 45)
	P = l2 + aD
	o = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(aE)>>(uint(o&7)%32))&1 == n {
		i = n
		goto e
	}
	Q = o
	p = n
	q = P + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < p {
		goto x
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[56]))))
	R = aF + p*10
	r = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	S = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(aG)>>(uint(r&7)%32))&S != 0 {
		Q = r
		p = R
		q = q + S
		goto w
	}
	i = R
e:
	if O == 45 {
		goto y
	}
	T = i
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn13624(m, h, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if l2 == N {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn13726(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	goto b
x:
	i = 2147483647
	goto e
y:
	T = 0 - i
	goto z
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	aL = Fn13639(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aU = Fn13639(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = aU
	goto j
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Z = c + 12
	m.StepsLeft = b - 1
	aa = Fn13680(m, w, 16, Y, Y+1, aN, Z)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		K = ab
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = aa + aP<<4
	m.StepsLeft = b - 1
	ac = Fn13726(m, w, l1, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		K = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	ae = Fn13638(m, ac, aR+82, j, w)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae != 0 {
		K = ae
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aT + 1
	goto B
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	aY = Fn13680(m, h, 16, y, y+1, aX, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a1 + 1
	goto l
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	k = a4 + z<<4 - 1312
	goto n
q:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(bf)>>(uint(F&7)%32))&1 == 0 {
		goto C
	}
	ao = F
	G = 0
	H = l2 + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(G) {
		goto E
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[56]))))
	ap = bg + G*10
	I = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aq = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(bh)>>(uint(I&7)%32))&aq != 0 {
		ao = I
		G = ap
		H = H + aq
		goto D
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	g = f
	goto c
p:
	A = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bb = base.B2i32(ai == 45)
	aj = l2 + bb
	B = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(bc)>>(uint(B&7)%32))&1 == A {
		l = A
		goto g
	}
	ak = B
	C = aj + 1
	D = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < D {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[56]))))
	al = bd + D*10
	E = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	am = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E&248)>>3))+uint32(_consts[55]))))
	if int32(uint32(be)>>(uint(E&7)%32))&am != 0 {
		ak = E
		C = C + am
		D = al
		goto F
	}
	l = al
g:
	if ai == 45 {
		goto H
	}
	an = l
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	g = f
	goto c
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if l2 == ah {
		g = f
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a6 == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	a7 = Fn13726(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ba
	goto c
G:
	l = 2147483647
	goto g
H:
	an = 0 - l
	goto I
C:
	J = 0
	goto f
E:
	J = -1
	goto f
}
func Fn14382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, g, aN, aO, aP, X, aQ, C, aR, o, aS, D, p, aT, E, q int32
	var aU, F, r, aV, G, aW, Y, s, Z, t, u, aa, ab, ac, aX, ad int32
	var aY, aZ, a0, a1, H, I, ae, a2, af, a3, ag, a4, a5, ah, a6, a7 int32
	var a8, a9, ba, bb, ai, v, bc, bd, J, be, w, bf, bg, bh, bi, c int32
	var h, i, j, bj, K, bk, bl, bm, bn, aj, ak, bo, al, bp, am, L int32
	var an, ao, N, ap, O, e, aq, d, bq, k, x, br, bs, bt, ar, bu int32
	var bv, P, bw, bx, as, at, by, bz, bA, bB, bC, bD, bE, bF, au, av int32
	var bG, bH, Q, R, aw, bI, ax, ay, l, bJ, bK, bL, y, az, S, T int32
	var aA, aB, U, aC, aD, aE, f, z, bM, bN, A, bO, bP, aF, bQ, bR int32
	var bS, aG, bT, bU, bV, aH, bW, bX, bY, bZ, n, aI, b0, b1, aJ, V int32
	var W, aK, b2, aL, B int32
	var b3 int64
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if aN == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	D = o - aS
	p = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	E = p - aT
	q = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	F = q + aU
	r = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	G = r + aV
	if base.B2i32(base.B2i32(G < F)|base.B2i32(q < r)|base.B2i32(p < o) == 0)&base.B2i32(E <= D) != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if F < G {
		goto g
	}
	Y = F
h:
	if r < q {
		goto i
	}
	s = q
j:
	Z = Y - s
	t = Z << 2
	if o < p {
		goto k
	}
	u = o
l:
	if E < D {
		goto m
	}
	aa = D
n:
	ab = u - aa
	m.StepsLeft = b - 1
	ac = Fn13627(m, aW, t, 0, ab, 0, g+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		B = ad
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if aY != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn13648(m, l2, ac)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = 1651078259
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+156))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a6 | 1
e:
	if l1 == 65535 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	w = be + l1<<2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	c = bf
	h = bh
	i = bg
	j = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aj = bj + K*(bk-bl) + (bm-bn)<<2
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	switch bo - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = 18
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return B
f:
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(l2)+94)) = uint8(aO)
	aP = 256
	*(*uint16)(unsafe.Add(a, uint32(l2)+92)) = uint16(aP)
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+100))
	*(*int64)(unsafe.Add(a, uint32(l2)+100)) = b3
	X = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = X << 2
	m.StepsLeft = b - 1
	C = Fn13649(m, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	if C == 0 {
		goto e
	}
	B = C
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	Y = G
	goto h
i:
	s = r
	goto j
k:
	u = p
	goto l
m:
	aa = E
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	H = ac + (u-aZ)*t + (a0-s)<<2
	I = a1
	ae = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	af = a2 << 2
	if af != 0 {
		goto u
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ag = ae + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if uint32(ag) < uint32(a4) {
		H = H + t
		I = I + a3
		ae = ag
		goto t
	}
	goto p
u:
	base.MemoryCopy(m, H, I, af)
	goto v
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+728)))
	if a7 != 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if ai != 0 {
		goto x
	}
y:
	J = 0
	c = 255
	h = J
	i = J
	j = J
	goto d
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+730)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+729)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+731)))
	c = a8
	h = ba
	i = a9
	j = bb
	goto d
x:
	v = 255
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+720)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bc<<1))))
	if bd&2 != 0 {
		c = v
		h = v
		i = v
		j = v
		goto d
	}
	goto y
a:
	B = 0
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if ay == 0 {
		goto a
	}
	l = 255
	bJ = base.I32_div_u_s(j&l*c, l)
	bK = base.I32_div_u_s(c*i, l)
	bL = base.I32_div_u_s(c*h, l)
	y = c ^ l
	az = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	S = az
	T = aj
	aA = K
	aB = az
	U = ak
	aC = ay
	aD = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto A
	}
	aJ = S
	V = aA
	W = aC
	aK = 0
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = aD + 1
	if uint32(aL) < uint32(W) {
		S = aJ
		T = T + V
		aA = V
		aB = aK
		U = U + b2
		aC = W
		aD = aL
		goto z
	}
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if al == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	am = al
	L = aj
	an = K
	ao = bp
	N = ak
	ap = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		goto D
	}
	Q = am
	R = an
	aw = 0
E:
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ax = ap + 1
	if uint32(ax) < uint32(Q) {
		am = Q
		L = L + R
		an = R
		ao = aw
		N = N + bI
		ap = ax
		goto C
	}
	goto a
D:
	O = 0
	e = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = e + 3
	d = 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	k = base.I32_div_u_s(bq*c, d)
	x = d - k
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = base.I32_div_u_s(x*br, d)
	bt = bs + k
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bt)
	ar = e + 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bv = base.I32_div_u_s(x*bu, d)
	P = 65535
	bw = base.I32_div_u_s(k*(j&255)&P, d)
	bx = bv + bw
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bx)
	as = 1
	at = e + as
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bz = base.I32_div_u_s(x*by, d)
	bA = base.I32_div_u_s(k*i&P, d)
	bB = bz + bA
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bD = base.I32_div_u_s(x*bC, d)
	bE = base.I32_div_u_s(k*h&P, d)
	bF = bD + bE
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bF)
	au = O + as
	av = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if uint32(au) < uint32(av) {
		O = au
		e = e + 4
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	Q = bH
	R = bG
	aw = av
	goto E
A:
	aE = S
	f = T
	z = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(z)>>3)))))
	if bM<<(uint(z&7)%32)&128 != 0 {
		goto H
	}
	n = aE
I:
	aI = z + 1
	if uint32(aI) < uint32(n) {
		aE = n
		f = f + 4
		z = aI
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aJ = n
	V = b1
	W = b0
	aK = n
	goto B
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = 255
	bO = base.I32_div_u_s(y*bN, A)
	bP = bO + bL
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bP)
	aF = f + 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bR = base.I32_div_u_s(y*bQ, A)
	bS = c + bR
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bS)
	aG = f + 2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = base.I32_div_u_s(y*bT, A)
	bV = bU + bJ
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bV)
	aH = f + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bX = base.I32_div_u_s(y*bW, A)
	bY = bX + bK
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	n = bZ
	goto I
}
func Fn16161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, R, S, an, ao, C, ap, aq, ar, as, T, at, au, U, av, g int32
	var j, bq, br, bs, bt, bu, bv, bw, D, aw, k, bx, by, bz, bA, ax int32
	var E, ay, F, h, G, H, d, s, l, az, aA, bB, bC, aB, aC, t int32
	var aD, u, bD, bE, I, bF, aE, bG, aF, aG, V, aH, aI, bH, W, aJ int32
	var aK, bI, aL, bJ, aM, bK, aN, aO, aP, aQ, n, c, aR, X, bL, bM int32
	var bN, J, v, aS, bO, bP, aT, bQ, o, aU, aV, w, bR, bS, K, bT int32
	var aW, bU, aX, aY, Y, aZ, a0, bV, Z, a1, a2, bW, a3, bX, a4, bY int32
	var a5, a6, aa, bZ, ab, ac, x, b0, a7, i, ad, b1, b2, b3, b4, ae int32
	var p, y, a8, b5, b6, b7, b8, z, a9, b9, ca, cb, ba, L, af, ag int32
	var e, N, A, bb, cc, cd, bc, ce, q, bd, be, B, cf, cg, O, ch int32
	var bf, ci, bg, bh, ah, bi, bj, cj, ai, bk, bl, ck, bm, cl, bn, cm int32
	var aj, cn, P, Q, r, co, f, bo, cp, cq, cr, cs, ak, bp, ct, al int32
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if l2 != 0 {
		F = l1
		h = l2
		goto j
	}
	R = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1+R))))
	if an == 0 {
		goto t
	}
	if uint32(an) < uint32(am) {
		R = S
		goto s
	}
t:
	ao = l1 + S
	C = ao - 2
	ap = 0
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aq == ap {
		au = C
		goto u
	}
	ar = C
	as = aq
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto w
	}
	T = ar + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if at != ap {
		ar = T
		as = at
		goto v
	}
	au = T
u:
	U = au
x:
	if S == 2 {
		F = l1
		h = U
		goto j
	}
	av = ao - 4
	g = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if g&-1024 == 55296 {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(g) <= 65535 {
		goto z
	}
	if uint32(g) <= 1114111 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = bw - 1
c:
	aw = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bq+D<<(uint(aw)%32)))))
	if k&aw == 0 {
		goto B
	}
	if base.B2i32(l3 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(k) < uint32(bx) {
		goto k
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(by) <= uint32(k) {
		goto k
	}
	E = base.B2i32(uint32(k&6) < 3)
d:
	if E != 0 {
		goto D
	}
	ay = av
E:
	F = ay
	h = U
j:
	G = F
	H = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == H {
		al = H
		goto l
	}
	d = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(am) <= uint32(s) {
		goto H
	}
I:
	n = d + 2
e:
	if h != n {
		d = n
		goto G
	}
	al = n
l:
	m.StepsLeft = b
	return al
w:
	U = 0
	goto x
y:
	E = 1
	goto d
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(g)>>5)&134217726))))
	D = bs + g&63
	goto c
A:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if !(bt <= g) {
		m.StepsLeft = b - 1
		bv = Fn16041(m, j, g)
		a = m.M
		b = m.StepsLeft
		D = bv
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = bu - 2
	goto c
B:
	E = 0
	goto d
C:
	ax = 1
J:
	E = ax
	goto d
k:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+k&65534))))
	ax = base.B2i32(uint32(bA) < 512)
	goto J
D:
	ay = C
	goto E
f:
	al = y
	goto l
K:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto f
L:
	X = 1
	if G == d {
		goto M
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(c) < uint32(bL) {
		ae = X
		goto g
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bM) <= uint32(c) {
		goto N
	}
O:
	J = d - 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if v&63488 != 55296 {
		goto P
	}
	if G != J {
		goto Q
	}
	aT = 0
R:
	if aT == 0 {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = d - 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if aV&64512 != 55296 {
		aa = o
		goto m
	}
	w = v + aV<<10 - 56613888
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bR <= w {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if bT != 0 {
		goto U
	}
	aW = 2040
V:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(K+w>>14<<1+aW))))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(K+int32(uint32(w)>>8)&62+bU<<1))))
	aY = aX & 65535
	Y = int32(uint32(w) >> 4)
	aZ = Y & 31
	if 0 <= aX {
		goto W
	}
	Z = 1
	a1 = 2
	a2 = K + aY&32767<<(uint(Z)%32) + Y&24<<(uint(Z)%32) + int32(uint32(aZ)>>(uint(a1)%32))&6
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	a3 = Y & 7 << (uint(Z) % 32)
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a2+a3)+2)))
	a4 = bW<<(uint(a3+a1)%32)&196608 | bX
X:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = bY
	a6 = a4 + w&15
Y:
	ab = a5
	ac = a6
	x = aU
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b0+ac<<(uint(a7)%32)))))
	if i&a7 == 0 {
		p = i
		y = x
		goto a
	}
	if l3 == 0 {
		goto b
	}
	ad = i & 65535
	if ad == 1 {
		goto b
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(b1) <= uint32(ad) {
		goto Z
	}
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+i&65534))))
	if uint32(b4) < 512 {
		goto b
	}
	p = i
	y = x
a:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(c) < uint32(a8) {
		goto o
	}
	if 64512 <= uint32(c) {
		goto ab
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(b5) <= uint32(c) {
		L = 0
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+(b7+(c-a8))&-2+1))))
	z = b8
ac:
	if l3 == 0 {
		L = z
		goto h
	}
	a9 = int32(uint32(z) >> 8)
	if a9 == 0 {
		L = z
		goto h
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(b9) < uint32(p&65535) {
		goto ad
	}
	ba = 0
ae:
	if uint32(a9) < uint32(ba&255) {
		goto o
	}
	L = z
h:
	af = L
	ag = c
	e = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= 65025 {
		goto af
	}
ag:
	if e == h {
		goto ah
	}
	N = e + 2
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A&63488 != 55296 {
		goto ai
	}
	bc = 0
	if base.B2i32(A&1024 == bc)&base.B2i32(h != N) == bc {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if bd&64512 != 56320 {
		aj = q
		goto q
	}
	be = e + 4
	B = A<<10 + bd - 56613888
	cf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cf <= B {
		goto ak
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q)+22)))
	if ch != 0 {
		goto al
	}
	bf = 2040
am:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(O+B>>14<<1+bf))))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(O+int32(uint32(B)>>8)&62+ci<<1))))
	bh = bg & 65535
	ah = int32(uint32(B) >> 4)
	bi = ah & 31
	if 0 <= bg {
		goto an
	}
	ai = 1
	bk = 2
	bl = O + bh&32767<<(uint(ai)%32) + ah&24<<(uint(ai)%32) + int32(uint32(bi)>>(uint(bk)%32))&6
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	bm = ah & 7 << (uint(ai) % 32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bl+bm)+2)))
	bn = ck<<(uint(bm+bk)%32)&196608 | cl
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = cm
	Q = bn + B&15
	r = be
i:
	co = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(co+Q<<1))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bo) <= uint32(f) {
		goto ap
	}
aq:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(f) < uint32(ct) {
		G = e
		H = r
		goto F
	}
o:
	goto K
r:
	goto L
ar:
	t = d + 2
	if s&64512 != 55296 {
		c = aB
		aR = t
		goto r
	}
	if h == t {
		n = t
		goto e
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aD&64512 != 56320 {
		n = t
		goto e
	}
	u = s<<10 + aD - 56613888
	bD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bD <= u {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if bF != 0 {
		goto at
	}
	aE = 2040
au:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(I+u>>14<<1+aE))))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(u)>>8)&62+bG<<1))))
	aG = aF & 65535
	V = int32(uint32(u) >> 4)
	aH = V & 31
	if 0 <= aF {
		goto av
	}
	W = 1
	aJ = 2
	aK = I + aG&32767<<(uint(W)%32) + V&24<<(uint(W)%32) + int32(uint32(aH)>>(uint(aJ)%32))&6
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = V & 7 << (uint(W) % 32)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aL)+2)))
	aM = bI<<(uint(aL+aJ)%32)&196608 | bJ
aw:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aN = aM + u&15
	aO = bK
ax:
	aP = d + 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(az+aN<<1))))
	if uint32(aO&65535) <= uint32(aQ) {
		c = aQ
		aR = aP
		goto r
	}
	n = aP
	goto e
H:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB+int32(uint32(s)>>5)&2046))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az+s&63<<(uint(aA)%32)+bC<<(uint(aA)%32)))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(aC) <= uint32(aB) {
		goto ar
	}
	goto I
as:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = bE - 2
	aO = aC
	goto ax
at:
	aE = 128
	goto au
av:
	aI = 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(I+aH<<(uint(aI)%32)+aG<<(uint(aI)%32)))))
	aM = bH
	goto aw
M:
	p = X
	y = G
	goto a
g:
	p = ae
	y = d
	goto a
N:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(c) < uint32(bN) {
		ae = X
		goto g
	}
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO+int32(uint32(v)>>5)&2046))))
	ab = aS
	ac = bP + v&63
	x = J
	goto n
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = aa
	ac = bZ - 1
	x = J
	goto n
Q:
	aT = v & 1024
	goto R
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = bQ
	goto m
T:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = o
	a6 = bS - 2
	goto Y
U:
	aW = 128
	goto V
W:
	a0 = 1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(K+aZ<<(uint(a0)%32)+aY<<(uint(a0)%32)))))
	a4 = bV
	goto X
b:
	ae = 1
	goto g
ay:
	if 2 < uint32(i&6) {
		p = i
		y = x
		goto a
	}
	goto b
Z:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ad) < uint32(b2) {
		goto ay
	}
	goto aa
ab:
	z = int32(uint32(c)>>1) & 255 * 257
	goto ac
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+p&65534)+1)))
	ba = cb
	goto ae
af:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto ag
ah:
	m.StepsLeft = b
	return e
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+int32(uint32(A)>>5)&2046))))
	P = bb
	Q = cd + A&63
	r = N
	goto i
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	P = aj
	Q = cn - 1
	r = N
	goto i
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = ce
	goto q
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	P = q
	Q = cg - 2
	r = be
	goto i
al:
	bf = 128
	goto am
an:
	bj = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(O+bi<<(uint(bj)%32)+bh<<(uint(bj)%32)))))
	bn = cj
	goto ao
ap:
	if 64512 <= uint32(f) {
		goto az
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cp) <= uint32(f) {
		af = 0
		ag = f
		e = r
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cq+(cr+(f-bo))&-2+1))))
	ak = cs
aA:
	bp = int32(uint32(ak) >> 8)
	if base.B2i32(uint32(af&255) <= uint32(bp))|base.B2i32(bp == 0) != 0 {
		af = ak
		ag = f
		e = r
		goto p
	}
	goto aq
az:
	ak = int32(uint32(f)>>1) & 255 * 257
	goto aA
}
func Fn16396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, aa, o, u, x, N, i, c, p, O, ab, aQ, ac, ad, aR, ae int32
	var y, aS, af, P, ag, ah, ai, aj, z, ak, aT, al, j, g, am, A int32
	var B, aU, aV, an, ao, k, e, ap, Q, C, R, l, d, q, S, aq int32
	var aW, ar, as, aX, at, D, aY, au, av, aw, ax, ay, E, az, aZ, aA int32
	var T, n, h, aB, F, G, a0, H, a1, U, V, v, I, W, f, r int32
	var X, aC, aD, a2, aE, Y, aF, a3, aG, J, a4, aH, aI, aJ, aK, aL int32
	var K, aM, a5, aN, aO, L, w, s, aP, Z int32
	t = 0
	switch l1 {
	case 0, 3:
		H = t
		goto e
	case 1:
		goto o
	case 2, 4:
		goto p
	default:
	}
	H = -1
e:
	m.StepsLeft = b
	return H
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U < v {
		goto q
	}
	Z = V
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	m.StepsLeft = b
	return Z
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = k
	V = ap + base.B2i32(a1 != 0)
	goto g
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= ao {
		H = ao
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= ap {
		goto s
	}
	Q = 0
	if k <= Q {
		F = Q
		G = t
		goto h
	}
	C = Q
	R = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	d = C + l
	q = int32(*(*int8)(unsafe.Add(a, uint32(C+e))))
	if 0 <= q {
		n = l
		h = d
		goto a
	}
	if d == k {
		n = l
		h = d
		goto a
	}
	S = q & 255
	if 4294967264 <= uint32(q) {
		goto u
	}
	if uint32(q) < 4294967234 {
		n = l
		h = d
		goto a
	}
	E = d
	az = S & 31
v:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(E+e))))
	if aZ <= -65 {
		goto w
	}
	n = l
	h = E
a:
	aB = R + n
	if h < k {
		C = h
		R = aB
		goto t
	}
	F = h
	G = aB
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - base.B2i32(a0 != 0)
	U = F
	V = G
	goto g
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aa {
		H = aa
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	N = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	c = x + i
	p = int32(*(*int8)(unsafe.Add(a, uint32(x+u))))
	if 0 <= p {
		j = i
		g = c
		goto b
	}
	if c == o {
		j = i
		g = c
		goto b
	}
	O = p & 255
	if 4294967264 <= uint32(p) {
		goto z
	}
	if uint32(p) < 4294967234 {
		j = i
		g = c
		goto b
	}
	z = c
	ak = O & 31
A:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(z+u))))
	if aT <= -65 {
		goto B
	}
	j = i
	g = z
b:
	am = j + N
	if g < o {
		x = g
		N = am
		goto y
	}
	A = g
	B = am
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == A {
		goto C
	}
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = B - base.B2i32(aV != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	m.StepsLeft = b
	return an
x:
	A = 0
	B = t
	goto i
B:
	if uint32(ak) < 1024 {
		goto E
	}
	al = 2
F:
	j = al
	g = z + 1
	goto b
j:
	A = o
	B = N + 1
	goto i
z:
	if uint32(p) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(p) {
		j = i
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[57]))))
	ae = O - 240
	if int32(uint32(aR)>>(uint(ae)%32))&1 == 0 {
		P = c
		goto k
	}
	y = x + 2
	if y == o {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y+u))))
	af = aS ^ -128
	if uint32(af&255) <= 63 {
		goto H
	}
	P = y
k:
	j = i
	g = P
	goto b
l:
	aj = ag + 1
	if aj == o {
		goto j
	}
	z = aj
	ak = ai&255 | ah<<6
	goto A
H:
	ag = y
	ah = ad&63 | ae<<6
	ai = af
	goto l
G:
	ab = O & 15
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	if int32(uint32(aQ)>>(uint(int32(uint32(ac)>>5))%32))&1 == 0 {
		P = c
		goto k
	}
	ag = c
	ah = ab
	ai = ac & 63
	goto l
E:
	al = 1
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto D
f:
	n = l
	h = T
	goto a
w:
	if uint32(az) < 1024 {
		goto I
	}
	aA = 2
J:
	n = aA
	h = E + 1
	goto a
m:
	F = k
	G = R + 1
	goto h
u:
	if uint32(q) <= 4294967279 {
		goto K
	}
	if 4294967284 < uint32(q) {
		n = l
		h = d
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(as)>>4))+uint32(_consts[57]))))
	at = S - 240
	if int32(uint32(aX)>>(uint(at)%32))&1 == 0 {
		T = d
		goto f
	}
	D = C + 2
	if D == k {
		goto m
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	au = aY ^ -128
	if 63 < uint32(au&255) {
		T = D
		goto f
	}
	av = D
	aw = as&63 | at<<6
	ax = au
L:
	ay = av + 1
	if ay == k {
		goto m
	}
	E = ay
	az = ax&255 | aw<<6
	goto v
K:
	aq = S & 15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[58]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	if int32(uint32(aW)>>(uint(int32(uint32(ar)>>5))%32))&1 == 0 {
		T = d
		goto f
	}
	av = d
	aw = aq
	ax = ar & 63
	goto L
I:
	aA = 1
	goto J
q:
	I = U
	W = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if base.B2i32(v == f)|base.B2i32(0 <= r) != 0 {
		L = f
		goto c
	}
	X = r & 255
	if 4294967264 <= uint32(r) {
		goto N
	}
	if uint32(r) < 4294967234 {
		L = f
		goto c
	}
	K = f
	aM = X & 31
O:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(K+e))))
	if -65 < a5 {
		L = K
		goto c
	}
	if uint32(aM) < 1024 {
		goto P
	}
	aN = 2
Q:
	w = aN
	s = K + 1
d:
	aP = W + w
	if s < v {
		I = s
		W = aP
		goto M
	}
	Z = aP
	goto r
c:
	w = 1
	s = L
	goto d
n:
	aO = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	m.StepsLeft = b
	return aO
N:
	if uint32(r) <= 4294967279 {
		goto R
	}
	if 4294967284 < uint32(r) {
		L = f
		goto c
	}
	Y = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aF)>>4))+uint32(_consts[57]))))
	aG = X - 240
	if int32(uint32(a3)>>(uint(aG)%32))&Y == 0 {
		w = Y
		s = f
		goto d
	}
	J = I + 2
	if J == v {
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	aH = a4 ^ -128
	if 63 < uint32(aH&255) {
		w = Y
		s = J
		goto d
	}
	aI = J
	aJ = aF&63 | aG<<6
	aK = aH
S:
	aL = aI + 1
	if aL == v {
		goto n
	}
	K = aL
	aM = aK&255 | aJ<<6
	goto O
R:
	aC = 1
	aD = X & 15
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[58]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if int32(uint32(a2)>>(uint(int32(uint32(aE)>>5))%32))&aC == 0 {
		w = aC
		s = f
		goto d
	}
	aI = f
	aJ = aD
	aK = aE & 63
	goto S
P:
	aN = 1
	goto Q
}
func Fn16410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, dr, d, ds, dt, du, dv, dw, aQ, dx, dy, dz, aR, dA, aS, T int32
	var dB, dC, h, e, dD, U, dE, B, aT, aU, V, dF, dG, dH, dI, i int32
	var dJ, aV, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aW, dV, dW int32
	var dX, dY, dZ, d0, W, d1, d2, aX, d3, X, d4, d5, aY, d6, f, Y int32
	var d7, aZ, a0, Z, a1, a2, aa, ab, ac, C, a3, ad, ae, d8, d9, ea int32
	var a4, eb, ec, ed, a5, D, ee, c, ef, eg, a6, a7, a8, af, ag, o int32
	var E, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ah, bj, bk, ai, aj int32
	var p, F, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, ak, bv, bw, al int32
	var am, q, G, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, an, bH, bI int32
	var ao, ap, r, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aq, bT int32
	var bU, ar, as, s, I, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, at int32
	var b5, b6, au, av, t, J, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var aw, ch, ci, ax, ay, u, K, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, az, ct, cu, aA, aB, v, L, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, aC, cF, cG, aD, aE, w, N, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, aF, cR, cS, aG, aH, x, O, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, aI, c3, c4, aJ, aK, y, P, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, aL, g, eh, ei, ej, ek, el, df, dg, em, en int32
	var dh, Q, j, R, aM, aN, di, eo, ep, eq, er, es, et, eu, ev, dj int32
	var z, aO, dk, dl, ew, ex, ey, l, ez, eA, aP, eB, eC, eD, eE, eF int32
	var dm, n, eG, eH, eI, eJ, dn, do, dp, dq, k, eK, eL, eM, A int32
	_, _, _, _, _, _, _ = dw, dG, dM, dO, dS, dZ, eI
	S = 0
	dr = m.G0
	d = dr - 1888
	m.G0 = d
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < ds {
		A = S
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if dt != 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, _consts[59]))
	if du == 0 {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, _consts[59]))
	if dv == 2 {
		goto h
	}
	dw = 46121564
	aQ = 0
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if dx == aQ {
		goto z
	}
A:
	dz = *(*int32)(unsafe.Add(a, _consts[59]))
	if dz == 0 {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, _consts[59]))
	if dA != 1 {
		aS = aQ
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 1888
	m.StepsLeft = b
	return A
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	A = S
	goto e
i:
	Y = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y < d7 {
		A = Y
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(Z == 0)|base.B2i32(Z != a1) != 0 {
		ad = Z
		ae = a1
		goto l
	}
	a2 = 1
	aa = aZ + a2
	ab = a0 + a2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if C == 0 {
		ad = C
		ae = ac
		goto l
	}
	a3 = 1
	if C == ac {
		aa = aa + a3
		ab = ab + a3
		goto C
	}
	ad = C
	ae = ac
l:
	if ad-ae == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	d9 = Fn15964(m, l0, 8397752, d+864, 1024, l1)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a4 = 1
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eb {
		goto E
	}
	if d9 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ec = Fn15964(m, l0, 8557079, d+864, 1024, l1)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a5 {
		goto F
	}
	if ec != 0 {
		goto m
	}
	if a5 == -124 {
		goto G
	}
H:
	D = -56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	c = d + 864
	m.StepsLeft = b - 1
	ef = Fn15964(m, l0, ee, c, 1024, l1)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(0 < a6)|base.B2i32(a6 == -124) != 0 {
		goto c
	}
	if ef != 0 {
		goto J
	}
K:
	df = D + 8
	if df != 0 {
		D = df
		goto I
	}
	dg = d + 864
	m.StepsLeft = b - 1
	em = Fn15964(m, l0, 8547797, dg, 1024, l1)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(0 < dh)|base.B2i32(dh == -124) != 0 {
		goto c
	}
	if em != 0 {
		goto L
	}
M:
	l = d + 864
	m.StepsLeft = b - 1
	ez = Fn15964(m, l0, 8416852, l, 1024, l1)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(0 < aP)|base.B2i32(aP == -124) != 0 {
		goto c
	}
	if ez == 0 {
		k = aP
		goto d
	}
	m.StepsLeft = b - 1
	eB = Fn15529(m, l, 8731710)
	a = m.M
	b = m.StepsLeft
	if eB == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	eC = Fn15529(m, l, 8457969)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	eD = Fn15529(m, l, 8614078)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	eE = Fn15529(m, l, 8406900)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	eF = Fn15529(m, l, 8450387)
	a = m.M
	b = m.StepsLeft
	if eF != 0 {
		goto R
	}
	dm = 4100
S:
	n = dm
f:
	if n < 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+100))
	m.StepsLeft = b - 1
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, f, n, l1)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dn <= 0 {
		k = dn
		goto d
	}
	do = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = do
	k = do
d:
	if k <= 0 {
		goto T
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	m.StepsLeft = b - 1
	m.T0[eL].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	A = Y
	goto e
j:
	m.StepsLeft = b - 1
	W = Fn16345(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d2 <= 0 {
		goto U
	}
V:
	X = 0
	if W == X {
		f = X
		goto i
	}
	aY = X
W:
	m.StepsLeft = b - 1
	Fn16006(m, W)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	f = aY
	goto i
h:
	dU = *(*int32)(unsafe.Add(a, _consts[62]))
	if dU == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aW = Fn15940(m, d+864)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	dX = Fn16376(m, dW, l0, -1, aW, l1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn15938(m, aW)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	f = dX
	goto i
X:
	if aS == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn15493(m, 360)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if T != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[62])) = T
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = 10208
	*(*int32)(unsafe.Add(a, _consts[64])) = 10338
	*(*int32)(unsafe.Add(a, _consts[59])) = 2
	goto h
z:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	dy = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(dy)
	goto A
k:
	goto X
B:
	aR = 1
	*(*int32)(unsafe.Add(a, _consts[59])) = aR
	aS = aR
	goto k
a:
	m.StepsLeft = b
	return 0
Y:
	dC = m.G0
	h = dC - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 43493336
	e = h + 16
	dD = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	U = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if U == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	B = Fn15534(m, U)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if B <= 1023 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	aU = aT | -32
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + 1
ad:
	m.StepsLeft = b - 1
	V = Fn16374(m, T, e)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dG = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(V))) = 43493000
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	i = Fn15493(m, 136)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if i != 0 {
		goto ae
	}
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+36))
	m.StepsLeft = b - 1
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, V, i, h+8)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.G0 = h + 80
	goto Z
aa:
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dE)
	goto ad
ab:
	aU = aT&31 | B<<5
	goto ac
ae:
	m.StepsLeft = b - 1
	aV = Fn15599(m, e, 8615435, -1)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 0
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(i))) = 43452960
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(i))) = 43453104
	m.StepsLeft = b - 1
	dM = Fn15601(m, i+72, aV)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dO = Fn15607(m, aV)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 43492912
	goto af
ag:
	m.StepsLeft = b - 1
	d4 = Fn16538(m, aX, W)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aY = d4
	goto W
U:
	m.StepsLeft = b - 1
	aX = Fn15493(m, 232)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if aX != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto V
D:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = d8
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	k = a4
	goto d
m:
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq
	k = dq
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	k = a4
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto H
c:
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dp
	k = dp
	goto d
J:
	if c == 0 {
		goto ah
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != 0 {
		goto ai
	}
	bg = a7
aj:
	if bg&255 != 0 {
		goto ak
	}
	bh = 0
al:
	bi = bh
am:
	ah = bi
n:
	if ah == 0 {
		g = 43493248
		goto b
	}
	if c == 0 {
		goto an
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bk != 0 {
		goto ao
	}
	bs = bj
ap:
	if bs&255 != 0 {
		goto aq
	}
	bt = 0
ar:
	bu = bt
as:
	ak = bu
o:
	if ak == 0 {
		g = 43493256
		goto b
	}
	if c == 0 {
		goto at
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bw != 0 {
		goto au
	}
	bE = bv
av:
	if bE&255 != 0 {
		goto aw
	}
	bF = 0
ax:
	bG = bF
ay:
	an = bG
p:
	if an == 0 {
		g = 43493264
		goto b
	}
	if c == 0 {
		goto az
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 0 {
		goto aA
	}
	bQ = bH
aB:
	if bQ&255 != 0 {
		goto aC
	}
	bR = 0
aD:
	bS = bR
aE:
	aq = bS
q:
	if aq == 0 {
		g = 43493272
		goto b
	}
	if c == 0 {
		goto aF
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU != 0 {
		goto aG
	}
	b2 = bT
aH:
	if b2&255 != 0 {
		goto aI
	}
	b3 = 0
aJ:
	b4 = b3
aK:
	at = b4
r:
	if at == 0 {
		g = 43493280
		goto b
	}
	if c == 0 {
		goto aL
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b6 != 0 {
		goto aM
	}
	ce = b5
aN:
	if ce&255 != 0 {
		goto aO
	}
	cf = 0
aP:
	cg = cf
aQ:
	aw = cg
s:
	if aw == 0 {
		g = 43493288
		goto b
	}
	if c == 0 {
		goto aR
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ci != 0 {
		goto aS
	}
	cq = ch
aT:
	if cq&255 != 0 {
		goto aU
	}
	cr = 0
aV:
	cs = cr
aW:
	az = cs
t:
	if az == 0 {
		g = 43493296
		goto b
	}
	if c == 0 {
		goto aX
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cu != 0 {
		goto aY
	}
	cC = ct
aZ:
	if cC&255 != 0 {
		goto a0
	}
	cD = 0
a1:
	cE = cD
a2:
	aC = cE
u:
	if aC == 0 {
		g = 43493304
		goto b
	}
	if c == 0 {
		goto a3
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cG != 0 {
		goto a4
	}
	cO = cF
a5:
	if cO&255 != 0 {
		goto a6
	}
	cP = 0
a7:
	cQ = cP
a8:
	aF = cQ
v:
	if aF == 0 {
		g = 43493312
		goto b
	}
	if c == 0 {
		goto a9
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cS != 0 {
		goto ba
	}
	c0 = cR
bb:
	if c0&255 != 0 {
		goto bc
	}
	c1 = 0
bd:
	c2 = c1
be:
	aI = c2
w:
	if aI == 0 {
		g = 43493320
		goto b
	}
	if c == 0 {
		goto bf
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c4 != 0 {
		goto bg
	}
	dc = c3
bh:
	if dc&255 != 0 {
		goto bi
	}
	dd = 0
bj:
	de = dd
bk:
	aL = de
x:
	if aL != 0 {
		goto c
	}
	g = 43493328
b:
	eh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+92))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32, int32, int32))(m, f, eh, ei, l1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto K
ah:
	ah = -1
	goto n
ai:
	af = d + 865
	ag = 8397881
	o = a7
	E = a8
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o&255 == 0 {
		goto bm
	}
	if uint32((E-65)&255) < 26 {
		goto bn
	}
	a9 = E
bo:
	ba = 255
	if uint32((o-65)&ba) < 26 {
		goto bp
	}
	bb = o
bq:
	bc = a9&ba - bb&255
	if bc != 0 {
		bi = bc
		goto am
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bf = 1
	if be != 0 {
		af = af + bf
		ag = ag + bf
		o = bd
		E = be
		goto bl
	}
	bg = bd
	goto aj
bm:
	ah = 1
	goto n
bn:
	a9 = E | 32
	goto bo
bp:
	bb = o | 32
	goto bq
ak:
	bh = -1
	goto al
an:
	ak = -1
	goto o
ao:
	ai = d + 865
	aj = 8398047
	p = bj
	F = bk
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p&255 == 0 {
		goto bs
	}
	if uint32((F-65)&255) < 26 {
		goto bt
	}
	bl = F
bu:
	bm = 255
	if uint32((p-65)&bm) < 26 {
		goto bv
	}
	bn = p
bw:
	bo = bl&bm - bn&255
	if bo != 0 {
		bu = bo
		goto as
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	br = 1
	if bq != 0 {
		ai = ai + br
		aj = aj + br
		p = bp
		F = bq
		goto br
	}
	bs = bp
	goto ap
bs:
	ak = 1
	goto o
bt:
	bl = F | 32
	goto bu
bv:
	bn = p | 32
	goto bw
aq:
	bt = -1
	goto ar
at:
	an = -1
	goto p
au:
	al = d + 865
	am = 8397889
	q = bv
	G = bw
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q&255 == 0 {
		goto by
	}
	if uint32((G-65)&255) < 26 {
		goto bz
	}
	bx = G
bA:
	by = 255
	if uint32((q-65)&by) < 26 {
		goto bB
	}
	bz = q
bC:
	bA = bx&by - bz&255
	if bA != 0 {
		bG = bA
		goto ay
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bD = 1
	if bC != 0 {
		al = al + bD
		am = am + bD
		q = bB
		G = bC
		goto bx
	}
	bE = bB
	goto av
by:
	an = 1
	goto p
bz:
	bx = G | 32
	goto bA
bB:
	bz = q | 32
	goto bC
aw:
	bF = -1
	goto ax
az:
	aq = -1
	goto q
aA:
	ao = d + 865
	ap = 8397742
	r = bH
	H = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r&255 == 0 {
		goto bE
	}
	if uint32((H-65)&255) < 26 {
		goto bF
	}
	bJ = H
bG:
	bK = 255
	if uint32((r-65)&bK) < 26 {
		goto bH
	}
	bL = r
bI:
	bM = bJ&bK - bL&255
	if bM != 0 {
		bS = bM
		goto aE
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bP = 1
	if bO != 0 {
		ao = ao + bP
		ap = ap + bP
		r = bN
		H = bO
		goto bD
	}
	bQ = bN
	goto aB
bE:
	aq = 1
	goto q
bF:
	bJ = H | 32
	goto bG
bH:
	bL = r | 32
	goto bI
aC:
	bR = -1
	goto aD
aF:
	at = -1
	goto r
aG:
	ar = d + 865
	as = 8621325
	s = bT
	I = bU
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&255 == 0 {
		goto bK
	}
	if uint32((I-65)&255) < 26 {
		goto bL
	}
	bV = I
bM:
	bW = 255
	if uint32((s-65)&bW) < 26 {
		goto bN
	}
	bX = s
bO:
	bY = bV&bW - bX&255
	if bY != 0 {
		b4 = bY
		goto aK
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b1 = 1
	if b0 != 0 {
		ar = ar + b1
		as = as + b1
		s = bZ
		I = b0
		goto bJ
	}
	b2 = bZ
	goto aH
bK:
	at = 1
	goto r
bL:
	bV = I | 32
	goto bM
bN:
	bX = s | 32
	goto bO
aI:
	b3 = -1
	goto aJ
aL:
	aw = -1
	goto s
aM:
	au = d + 865
	av = 8562059
	t = b5
	J = b6
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t&255 == 0 {
		goto bQ
	}
	if uint32((J-65)&255) < 26 {
		goto bR
	}
	b7 = J
bS:
	b8 = 255
	if uint32((t-65)&b8) < 26 {
		goto bT
	}
	b9 = t
bU:
	ca = b7&b8 - b9&255
	if ca != 0 {
		cg = ca
		goto aQ
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cd = 1
	if cc != 0 {
		au = au + cd
		av = av + cd
		t = cb
		J = cc
		goto bP
	}
	ce = cb
	goto aN
bQ:
	aw = 1
	goto s
bR:
	b7 = J | 32
	goto bS
bT:
	b9 = t | 32
	goto bU
aO:
	cf = -1
	goto aP
aR:
	az = -1
	goto t
aS:
	ax = d + 865
	ay = 8496782
	u = ch
	K = ci
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u&255 == 0 {
		goto bW
	}
	if uint32((K-65)&255) < 26 {
		goto bX
	}
	cj = K
bY:
	ck = 255
	if uint32((u-65)&ck) < 26 {
		goto bZ
	}
	cl = u
b0:
	cm = cj&ck - cl&255
	if cm != 0 {
		cs = cm
		goto aW
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cp = 1
	if co != 0 {
		ax = ax + cp
		ay = ay + cp
		u = cn
		K = co
		goto bV
	}
	cq = cn
	goto aT
bW:
	az = 1
	goto t
bX:
	cj = K | 32
	goto bY
bZ:
	cl = u | 32
	goto b0
aU:
	cr = -1
	goto aV
aX:
	aC = -1
	goto u
aY:
	aA = d + 865
	aB = 8754124
	v = ct
	L = cu
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v&255 == 0 {
		goto b2
	}
	if uint32((L-65)&255) < 26 {
		goto b3
	}
	cv = L
b4:
	cw = 255
	if uint32((v-65)&cw) < 26 {
		goto b5
	}
	cx = v
b6:
	cy = cv&cw - cx&255
	if cy != 0 {
		cE = cy
		goto a2
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cB = 1
	if cA != 0 {
		aA = aA + cB
		aB = aB + cB
		v = cz
		L = cA
		goto b1
	}
	cC = cz
	goto aZ
b2:
	aC = 1
	goto u
b3:
	cv = L | 32
	goto b4
b5:
	cx = v | 32
	goto b6
a0:
	cD = -1
	goto a1
a3:
	aF = -1
	goto v
a4:
	aD = d + 865
	aE = 8702776
	w = cF
	N = cG
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w&255 == 0 {
		goto b8
	}
	if uint32((N-65)&255) < 26 {
		goto b9
	}
	cH = N
ca:
	cI = 255
	if uint32((w-65)&cI) < 26 {
		goto cb
	}
	cJ = w
cc:
	cK = cH&cI - cJ&255
	if cK != 0 {
		cQ = cK
		goto a8
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cN = 1
	if cM != 0 {
		aD = aD + cN
		aE = aE + cN
		w = cL
		N = cM
		goto b7
	}
	cO = cL
	goto a5
b8:
	aF = 1
	goto v
b9:
	cH = N | 32
	goto ca
cb:
	cJ = w | 32
	goto cc
a6:
	cP = -1
	goto a7
a9:
	aI = -1
	goto w
ba:
	aG = d + 865
	aH = 8537348
	x = cR
	O = cS
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x&255 == 0 {
		goto ce
	}
	if uint32((O-65)&255) < 26 {
		goto cf
	}
	cT = O
cg:
	cU = 255
	if uint32((x-65)&cU) < 26 {
		goto ch
	}
	cV = x
ci:
	cW = cT&cU - cV&255
	if cW != 0 {
		c2 = cW
		goto be
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cZ = 1
	if cY != 0 {
		aG = aG + cZ
		aH = aH + cZ
		x = cX
		O = cY
		goto cd
	}
	c0 = cX
	goto bb
ce:
	aI = 1
	goto w
cf:
	cT = O | 32
	goto cg
ch:
	cV = x | 32
	goto ci
bc:
	c1 = -1
	goto bd
bf:
	aL = -1
	goto x
bg:
	aJ = d + 865
	aK = 8542106
	y = c3
	P = c4
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&255 == 0 {
		goto ck
	}
	if uint32((P-65)&255) < 26 {
		goto cl
	}
	c5 = P
cm:
	c6 = 255
	if uint32((y-65)&c6) < 26 {
		goto cn
	}
	c7 = y
co:
	c8 = c5&c6 - c7&255
	if c8 != 0 {
		de = c8
		goto bk
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	db = 1
	if da != 0 {
		aJ = aJ + db
		aK = aK + db
		y = c9
		P = da
		goto cj
	}
	dc = c9
	goto bh
ck:
	aL = 1
	goto x
cl:
	c5 = P | 32
	goto cm
cn:
	c7 = y | 32
	goto co
bi:
	dd = -1
	goto bj
L:
	Q = 0
	j = dg
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 213 {
		goto c
	}
	R = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = R + j
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	di = 0
	if base.B2i32(aN == di)|base.B2i32(aN == 45) == di {
		goto cr
	}
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eo)
	if R == 4 {
		goto cs
	}
	m.StepsLeft = b - 1
	er = Fn15529(m, j, 8731710)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	es = Fn15529(m, j, 8457969)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	et = Fn15529(m, j, 8614078)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	eu = Fn15529(m, j, 8406900)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	ev = Fn15529(m, j, 8450387)
	a = m.M
	b = m.StepsLeft
	if ev != 0 {
		goto cx
	}
	dj = 4100
cy:
	z = dj
g:
	aO = z
cz:
	if aO < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+Q<<2))) = aO
	dk = 1
	dl = Q + dk
	if aN != 0 {
		Q = dl
		j = aM + dk
		goto cp
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32, int32, int32))(m, f, d, dl, l1)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto M
cr:
	R = R + 1
	goto cq
cs:
	m.StepsLeft = b - 1
	ep = Fn15889(m, 4106, j)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	aO = ep
	goto cz
ct:
	z = 4096
	goto g
cu:
	z = 4097
	goto g
cv:
	z = 4098
	goto g
cw:
	z = 4099
	goto g
cx:
	dj = -1
	goto cy
N:
	n = 4096
	goto f
O:
	n = 4097
	goto f
P:
	n = 4098
	goto f
Q:
	n = 4099
	goto f
R:
	dm = -1
	goto S
T:
	A = f
	goto e
}
func Fn16516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, X, a4, h, a5, Y, a6, Z, a7, l, a8, aa, a9, ab, ac, ba int32
	var bb, bc, ad, bd, be, bf, K, bg, c, bh, ae, bi, bj, bk, bl, af int32
	var bm, d, bn, ag, e, bo, bp, ah, ai, p, bq, br, bs, bt, bu, bv int32
	var bw, C, x, bx, L, by, q, bz, bA, aj, r, bB, bC, s, bD, bE int32
	var bF, bG, bH, bI, D, bJ, j, ak, bK, bL, bM, bN, al, am, an, ao int32
	var ap, bO, y, n, aq, N, bP, bQ, bR, bS, bT, bU, bV, bW, ar, as int32
	var bX, f, bY, g, bZ, b0, at, au, t, b1, b2, b3, b4, b5, b6, b7 int32
	var E, z, b8, O, b9, u, ca, cb, av, v, cc, cd, w, ce, cf, cg int32
	var ch, ci, cj, F, ck, k, aw, cl, cm, cn, co, ax, ay, az, aA, aB int32
	var cp, A, G, cq, cr, cs, ct, cu, aC, cv, aD, aE, cw, cx, cy, cz int32
	var aF, cA, aG, aH, cB, aI, aJ, aK, aL, cC, cD, aM, P, aN, aO, cE int32
	var cF, cG, Q, cH, cI, aP, aQ, cJ, cK, cL, H, aR, aS, cM, cN, cO int32
	var cP, cQ, cR, aT, cS, aU, cT, B, aV, R, I, cU, S, T, cV, U int32
	var aW, i, aX, aY, aZ, o, V, a0, cW, a1, cX, W, cY, cZ, a2, a3 int32
	var c0, c1, c2, c3, c4, c5 int32
	_, _, _, _, _, _, _, _, _, _, _ = bb, be, bQ, bT, bV, cr, ct, cF, cH, cN, c3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch J - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if J < 3 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aV == 0 {
		goto o
	}
	R = l0 + 400
	I = aV - 1
	cU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if S < 0 {
		goto B
	}
	T = S >> 5
C:
	if uint32(T) <= uint32(I) {
		o = 65535
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if S&2 != 0 {
		goto D
	}
	U = cV
E:
	aW = U + I<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if i&63488 != 55296 {
		o = i
		goto b
	}
	if i&1024 == 0 {
		goto F
	}
	if I <= 0 {
		o = i
		goto b
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aW-2))))
	if aZ&64512 != 55296 {
		o = i
		goto b
	}
	o = i + aZ<<10 - 56613888
b:
	V = o
G:
	if uint32(V) < 65536 {
		goto H
	}
	a0 = -2
I:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a0 + cW
	m.StepsLeft = b
	return V
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 1
	goto h
c:
	m.StepsLeft = b
	return B
A:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if cP == cQ {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	aT = Fn16394(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if uint32(aT) < 65536 {
		goto J
	}
	aU = -2
K:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aU + cT
	B = aT
	goto c
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	m.StepsLeft = b - 1
	h = m.T0[a4].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h < 0 {
		goto L
	}
	if uint32(h) < 768 {
		B = h
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>5))+uint32(_consts[77]))))
	if Y == 0 {
		B = h
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[78])))
	if int32(uint32(a6)>>(uint(h)%32))&1 == 0 {
		B = h
		goto c
	}
	if h&2096897 != 3841 {
		goto M
	}
	ab = -1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 <= ab {
		goto O
	}
P:
	K = 0
	bg = m.G0
	c = bg + -64
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh <= K {
		goto Q
	}
	aP = K
R:
	m.G0 = c - -64
	if aP != 0 {
		goto h
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = 2
	m.StepsLeft = b
	return -1
i:
	if h&2147482624 != 56320 {
		aR = l
		goto q
	}
	if l < 0 {
		goto S
	}
	H = l
T:
	if H&-1024 != 55296 {
		aR = H
		goto q
	}
	m.StepsLeft = b
	return h + H<<10 - 56613888
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	m.StepsLeft = b - 1
	l = m.T0[a7].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l < 192 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[79]))))
	if aa == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[80])))
	if int32(uint32(a9)>>(uint(l)%32))&1 == 0 {
		goto i
	}
	ab = l
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ae, 1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bj
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	af = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	d = Fn16394(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if d < 0 {
		goto r
	}
	ag = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(d) < uint32(bo) {
		N = ag
		goto s
	}
	if uint32(d) <= 65535 {
		goto V
	}
W:
	if d&-1024 != 55296 {
		goto X
	}
	L = 1
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(L) < uint32(by) {
		j = L
		goto f
	}
	q = L
Y:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bz) <= uint32(q) {
		y = 0
		goto d
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bA) <= uint32(q) {
		j = q
		goto f
	}
	aj = q & 6
	if 3 <= uint32(aj) {
		goto Z
	}
	n = int32(uint32(aj) >> 1)
t:
	aq = n & 255
	if aq != 0 {
		goto aa
	}
	N = n
s:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(bP) <= 31 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	bT = Fn16393(m, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
r:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aM < 0 {
		goto ac
	}
	P = aM >> 5
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = cC - P
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, aO, P, aN)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	Q = aN
u:
	m.StepsLeft = b - 1
	cH = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aP = Q
	goto R
v:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		af = aL
		goto U
	}
	goto r
aa:
	m.StepsLeft = b - 1
	bV = Fn15618(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ar = af & 255
	if uint32(ar) < uint32(aq) {
		goto ae
	}
	as = 0
af:
	if as == 0 {
		goto ag
	}
	if uint32(n) < 256 {
		goto j
	}
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	f = Fn16394(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if f < 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(f) < uint32(bZ) {
		goto x
	}
	if uint32(f) <= 65535 {
		goto ah
	}
ai:
	if f&-1024 != 55296 {
		goto aj
	}
	O = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(O) < uint32(b9) {
		k = O
		goto g
	}
	u = O
ak:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	if uint32(ca) <= uint32(u) {
		A = 0
		goto e
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(cb) <= uint32(u) {
		k = u
		goto g
	}
	av = u & 6
	if 3 <= uint32(av) {
		goto al
	}
	G = int32(uint32(av) >> 1)
y:
	if G != 0 {
		goto am
	}
x:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	cr = Fn16393(m, cq)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
j:
	aC = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aD < aC {
		goto an
	}
	aE = aD >> 5
ao:
	m.StepsLeft = b - 1
	Fn15649(m, c, aE)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn16148(m, cx, c, l0+400, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cz {
		Q = aC
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 4
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aF
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aG < 0 {
		goto ap
	}
	aH = aG >> 5
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aF - aH
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aI < 0 {
		goto ar
	}
	aJ = aI >> 5
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aJ
	Q = 1
	goto u
V:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(d)>>8)))))
	ai = 0
	if base.B2i32(ah == ai)|base.B2i32(int32(1)<<(uint(int32(uint32(d)>>5)&7)%32)&ah == ai) != 0 {
		N = ag
		goto s
	}
	goto W
d:
	n = y
	goto t
f:
	ak = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(j) <= uint32(bK) {
		y = ak
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if j == bL|1 {
		y = ak
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(j) < uint32(al) {
		goto at
	}
	am = bN + (j - al)
au:
	an = bM + am&65534
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ap = int32(uint32(ao) >> 8)
	if ao&128 == 0 {
		y = ap
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	y = bO<<8 | ap
	goto d
X:
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(d) <= 65535 {
		goto av
	}
	if uint32(d) <= 1114111 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bw - 1
k:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bq+C<<1))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(x) < uint32(bx) {
		j = x
		goto f
	}
	if uint32(x) < 64512 {
		q = x
		goto Y
	}
	n = int32(uint32(x)>>1) & 255 * 257
	goto t
av:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(d)>>5)&134217726))))
	C = bs + d&63
	goto k
aw:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bt <= d) {
		m.StepsLeft = b - 1
		bv = Fn16041(m, p, d)
		a = m.M
		b = m.StepsLeft
		C = bv
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bu - 2
	goto k
Z:
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	s = d + int32(uint32(q)>>3) - bC
	if uint32(s) <= 65535 {
		goto ax
	}
	if uint32(s) <= 1114111 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI - 1
l:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bB+D<<1))))
	j = bJ
	goto f
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(s)>>5)&134217726))))
	D = bE + s&63
	goto l
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bF <= s) {
		m.StepsLeft = b - 1
		bH = Fn16041(m, r, s)
		a = m.M
		b = m.StepsLeft
		D = bH
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bG - 2
	goto l
at:
	am = j
	goto au
ab:
	m.StepsLeft = b - 1
	bQ = Fn15618(m, c, d)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = N
	goto v
ae:
	as = ar
	goto af
ag:
	switch n - 33154 {
	case 0, 2:
		goto w
	default:
		aK = n
		goto v
	}
az:
	goto j
am:
	m.StepsLeft = b - 1
	ct = Fn15618(m, c, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 255 < uint32(G) {
		goto w
	}
	goto az
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(f)>>8)))))
	au = 0
	if base.B2i32(at == au)|base.B2i32(int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&at == au) != 0 {
		goto x
	}
	goto ai
e:
	G = A
	goto y
g:
	aw = 0
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if uint32(k) <= uint32(cl) {
		A = aw
		goto e
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if k == cm|1 {
		A = aw
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(k) < uint32(ax) {
		goto aA
	}
	ay = co + (k - ax)
aB:
	az = cn + ay&65534
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aB = int32(uint32(aA) >> 8)
	if aA&128 == 0 {
		A = aB
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	A = cp<<8 | aB
	goto e
aj:
	t = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(f) <= 65535 {
		goto aC
	}
	if uint32(f) <= 1114111 {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b7 - 1
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b1+E<<1))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(z) < uint32(b8) {
		k = z
		goto g
	}
	if uint32(z) < 64512 {
		u = z
		goto ak
	}
	G = int32(uint32(z)>>1) & 255 * 257
	goto y
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+int32(uint32(f)>>5)&134217726))))
	E = b3 + f&63
	goto m
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(b4 <= f) {
		m.StepsLeft = b - 1
		b6 = Fn16041(m, t, f)
		a = m.M
		b = m.StepsLeft
		E = b6
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b5 - 2
	goto m
al:
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	w = f + int32(uint32(u)>>3) - cd
	if uint32(w) <= 65535 {
		goto aE
	}
	if uint32(w) <= 1114111 {
		goto aF
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = cj - 1
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cc+F<<1))))
	k = ck
	goto g
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce+int32(uint32(w)>>5)&134217726))))
	F = cf + w&63
	goto n
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(cg <= w) {
		m.StepsLeft = b - 1
		ci = Fn16041(m, v, w)
		a = m.M
		b = m.StepsLeft
		F = ci
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = ch - 2
	goto n
aA:
	ay = k
	goto aB
an:
	aE = cv
	goto ao
ap:
	aH = cA
	goto aq
ar:
	aJ = cB
	goto as
ac:
	P = cD
	goto ad
q:
	if aR < 0 {
		B = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	H = cK
	goto T
J:
	aU = -1
	goto K
o:
	switch J {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = c5
	goto p
B:
	T = cU
	goto C
D:
	U = l0 + 406
	goto E
F:
	aX = I + 1
	if aX == T {
		o = i
		goto b
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(U+aX<<1))))
	if aY&64512 != 56320 {
		o = i
		goto b
	}
	V = i<<10 + aY - 56613888
	goto G
H:
	a0 = -1
	goto I
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, a3, c0-c1, 1)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aI
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	m.StepsLeft = b - 1
	W = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, a1, 1)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if W == cZ {
		goto aJ
	}
	a2 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = a2
	goto h
aJ:
	a2 = 1
	goto aK
}
func Fn16843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fp, c, g, fq, fr, fs, ft, ch, fu, ci, l, cj, aF, fv, fw, w int32
	var fx, ck, aG, fy, fz, n, x, cl, aH, cm, fA, cn, fB, fC, co, cp int32
	var cq, cr, aI, cs, aJ, aK, aL, y, ct, aM, aN, h, fD, fE, fF, fG int32
	var cu, fH, cv, o, cw, aO, fI, fJ, z, fK, cx, aP, fL, fM, p, A int32
	var cy, aQ, cz, fN, cA, fO, fP, cB, cC, cD, cE, aR, cF, aS, aT, aU int32
	var B, cG, aV, aW, cH, fQ, fR, fS, fT, fU, cI, cJ, i, aX, fV, cK int32
	var aY, cL, cM, fW, cN, fX, fY, cO, fZ, f0, f1, f2, d, j, f3, C int32
	var f4, cP, cQ, f5, f6, f7, f8, k, D, cR, f9, ga, cS, aZ, gb, cT int32
	var E, gc, cU, a0, gd, cV, F, a1, cW, ge, a2, cX, cY, cZ, a3, G int32
	var c0, gf, c1, c2, H, c3, a4, gg, gh, gi, c4, a5, gj, c5, I, gk int32
	var c6, a6, gl, c7, J, a7, c8, gm, a8, c9, da, db, a9, K, dc, gn int32
	var dd, de, L, df, ba, gp, gq, gr, dg, bb, gs, dh, N, gt, di, bc int32
	var gu, dj, O, bd, dk, gv, be, dl, dm, dn, bf, P, do, gw, dp, dq int32
	var Q, dr, bg, gx, gy, gz, ds, bh, gA, dt, R, gB, du, bi, gC, dv int32
	var S, bj, dw, gD, bk, dx, dy, dz, bl, T, dA, gE, dB, dC, U, dD int32
	var bm, gF, gG, gH, dE, bn, gI, dF, V, gJ, dG, bo, gK, dH, W, bp int32
	var dI, gL, bq, dJ, dK, dL, br, X, dM, gM, dN, dO, Y, dP, bs, gN int32
	var gO, gP, dQ, bt, gQ, dR, Z, gR, dS, bu, gS, dT, aa, bv, dU, gT int32
	var bw, dV, dW, dX, bx, ab, dY, gU, dZ, d0, ac, d1, by, gV, gW, gX int32
	var d2, bz, gY, d3, ad, gZ, d4, bA, g0, d5, ae, bB, d6, g1, bC, d7 int32
	var d8, d9, bD, af, ea, g2, eb, ec, ag, ed, bE, g3, g4, g5, ee, bF int32
	var g6, ef, ah, g7, eg, bG, g8, eh, ai, bH, ei, g9, bI, ej, ek, el int32
	var bJ, aj, em, ha, en, eo, ak, ep, bK, hb, hc, hd, eq, bL, he, er int32
	var al, hf, es, bM, hg, et, am, bN, eu, hh, bO, ev, ew, ex, bP, an int32
	var ey, hi, ez, eA, ao, eB, bQ, hj, hk, hl, eC, bR, hm, eD, ap, hn int32
	var eE, bS, ho, eF, aq, bT, eG, hp, bU, eH, eI, eJ, bV, ar, eK, hq int32
	var eL, eM, as, eN, bW, hr, hs, ht, eO, bX, hu, eP, at, hv, eQ, bY int32
	var hw, eR, au, bZ, eS, hx, b0, eT, eU, eV, b1, av, eW, hy, eX, eY int32
	var aw, eZ, hz, e0, b2, hA, e1, ax, hB, e2, b3, hC, e3, ay, b4, e4 int32
	var hD, b5, e5, e6, e7, b6, az, e8, hE, e9, fa, aA, fb, hF, hG, hH int32
	var hI, fc, hJ, hK, hL, q, e, b7, hM, fd, r, fe, b8, hN, hO, aB int32
	var hP, b9, hQ, hR, s, aC, ff, ca, fg, hS, fh, hT, hU, fi, cb, t int32
	var f, cc, hV, fj, u, fk, cd, hW, hX, aD, hY, ce, hZ, h0, v, aE int32
	var fl, cf, fm, h1, fn, h2, h3, fo, cg int32
	_, _, _, _, _, _, _, _, _, _, _, _ = gh, gq, gy, gG, gO, gW, g4, hc, hk, hs, hH, hK
	fp = m.G0
	c = fp - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l1
	g = c + 108
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+44))
	m.StepsLeft = b - 1
	m.T0[fr].(func(*base.Module, int32, int32, int32))(m, g, l2, l4)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ft {
		goto c
	}
	ch = 0
	fu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fu <= ch {
		cp = ch
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if ci != 0 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = 0
	aG = *(*int32)(unsafe.Add(a, uint32(fx+ck)))
	if ck <= aG {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n = w
	x = fz + aG&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = x
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cl != 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+0)))
	co = fC
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = co
	cp = 1
C:
	if cp == 0 {
		goto c
	}
	cq = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(aI == 0)|base.B2i32(aI != cs) != 0 {
		aM = aI
		aN = cs
		goto h
	}
	aJ = cr + 1
	aK = 8670552
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if y == 0 {
		aM = y
		aN = aL
		goto h
	}
	ct = 1
	if y == aL {
		aJ = aJ + ct
		aK = aK + ct
		goto I
	}
	aM = y
	aN = aL
h:
	if aM-aN == 0 {
		goto i
	}
	h = c + 84
	fD = *(*int32)(unsafe.Add(a, uint32(l2)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32, int32, int32))(m, h, l2, l4)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fG {
		goto c
	}
	cu = 0
	fH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if fH <= cu {
		cC = cu
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = 0
	aP = *(*int32)(unsafe.Add(a, uint32(fK+cx)))
	if cx <= aP {
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = z
	A = fM + aP&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = A
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cy != 0 {
		goto M
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+0)))
	cB = fP
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cB
	cC = 1
J:
	if cC == 0 {
		goto i
	}
	cD = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if base.B2i32(aR == 0)|base.B2i32(aR != cF) != 0 {
		aV = aR
		aW = cF
		goto j
	}
	aS = cE + 1
	aT = 8445703
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if B == 0 {
		aV = B
		aW = aU
		goto j
	}
	cG = 1
	if B == aU {
		aS = aS + cG
		aT = aT + cG
		goto P
	}
	aV = B
	aW = aU
j:
	cH = aV - aW
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+40))
	m.StepsLeft = b - 1
	m.T0[fR].(func(*base.Module, int32, int32, int32))(m, c+68, l2, l4)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fT {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fU <= 0 {
		goto Q
	}
	if cH != 0 {
		goto R
	}
	cI = 46123020
S:
	if cH != 0 {
		goto T
	}
	cJ = 46123024
U:
	i = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = c + 68
	if i < 0 {
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if fV <= i {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cK != 0 {
		goto W
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+i<<2)))
	cO = fY
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cO
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+16))
	m.StepsLeft = b - 1
	f1 = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+140, l4)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f1
	d = c + 4
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f3 = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	C = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if C == 0 {
		goto Y
	}
	cP = -1
	cQ = base.B2i32(j == cP)
	if cQ&0|base.B2i32(j < cP) != 0 {
		goto l
	}
	if cQ|0 != 0 {
		goto Z
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(C+j<<1))))
	if f5 != 0 {
		goto l
	}
	k = j
	D = 8
m:
	if k <= 1023 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	cR = D | -32
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 1
n:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ga {
		goto ac
	}
	cS = 46
	aZ = 0
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cT = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if cT < aZ {
		goto ad
	}
	E = cT >> 5
ae:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cU&2 != 0 {
		goto af
	}
	a0 = gc
ag:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cV = base.I32_extend16_s(cU)
	if cV < 0 {
		goto ah
	}
	F = cV >> 5
ai:
	if aZ < F {
		goto aj
	}
	a1 = F
ak:
	cW = 0
	ge = m.G0
	a2 = ge - 16
	m.G0 = a2
	*(*uint16)(unsafe.Add(a, uint32(a2)+14)) = uint16(cS)
	cX = F - a1
	if E < cX {
		goto al
	}
	cY = cX
am:
	cZ = 0
	if cZ <= E {
		goto an
	}
	a3 = cZ
ao:
	if a3 <= 0 {
		H = cW
		goto o
	}
	G = a0 + a1<<1
	c0 = a3 << 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cS == gf {
		goto aq
	}
	c1 = 2
	c2 = c0 - c1
	if c2 != 0 {
		G = G + c1
		c0 = c2
		goto ap
	}
	H = cW
o:
	m.G0 = a2 + 16
	if H != 0 {
		goto ar
	}
	c3 = -1
as:
	if c3 != -1 {
		goto at
	}
	c4 = 44
	a5 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if c5 < a5 {
		goto au
	}
	I = c5 >> 5
av:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if c6&2 != 0 {
		goto aw
	}
	a6 = gk
ax:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = base.I32_extend16_s(c6)
	if c7 < 0 {
		goto ay
	}
	J = c7 >> 5
az:
	if a5 < J {
		goto aA
	}
	a7 = J
aB:
	c8 = 0
	gm = m.G0
	a8 = gm - 16
	m.G0 = a8
	*(*uint16)(unsafe.Add(a, uint32(a8)+14)) = uint16(c4)
	c9 = J - a7
	if I < c9 {
		goto aC
	}
	da = c9
aD:
	db = 0
	if db <= I {
		goto aE
	}
	a9 = db
aF:
	if a9 <= 0 {
		L = c8
		goto p
	}
	K = a6 + a7<<1
	dc = a9 << 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if c4 == gn {
		goto aH
	}
	dd = 2
	de = dc - dd
	if de != 0 {
		K = K + dd
		dc = de
		goto aG
	}
	L = c8
p:
	m.G0 = a8 + 16
	if L != 0 {
		goto aI
	}
	df = -1
aJ:
	if df != -1 {
		goto aK
	}
	dg = 43
	bb = 0
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if dh < bb {
		goto aL
	}
	N = dh >> 5
aM:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if di&2 != 0 {
		goto aN
	}
	bc = gt
aO:
	gu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = base.I32_extend16_s(di)
	if dj < 0 {
		goto aP
	}
	O = dj >> 5
aQ:
	if bb < O {
		goto aR
	}
	bd = O
aS:
	dk = 0
	gv = m.G0
	be = gv - 16
	m.G0 = be
	*(*uint16)(unsafe.Add(a, uint32(be)+14)) = uint16(dg)
	dl = O - bd
	if N < dl {
		goto aT
	}
	dm = dl
aU:
	dn = 0
	if dn <= N {
		goto aV
	}
	bf = dn
aW:
	if bf <= 0 {
		Q = dk
		goto q
	}
	P = bc + bd<<1
	do = bf << 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if dg == gw {
		goto aY
	}
	dp = 2
	dq = do - dp
	if dq != 0 {
		P = P + dp
		do = dq
		goto aX
	}
	Q = dk
q:
	m.G0 = be + 16
	if Q != 0 {
		goto aZ
	}
	dr = -1
a0:
	if dr != -1 {
		goto a1
	}
	ds = 45
	bh = 0
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if dt < bh {
		goto a2
	}
	R = dt >> 5
a3:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if du&2 != 0 {
		goto a4
	}
	bi = gB
a5:
	gC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dv = base.I32_extend16_s(du)
	if dv < 0 {
		goto a6
	}
	S = dv >> 5
a7:
	if bh < S {
		goto a8
	}
	bj = S
a9:
	dw = 0
	gD = m.G0
	bk = gD - 16
	m.G0 = bk
	*(*uint16)(unsafe.Add(a, uint32(bk)+14)) = uint16(ds)
	dx = S - bj
	if R < dx {
		goto ba
	}
	dy = dx
bb:
	dz = 0
	if dz <= R {
		goto bc
	}
	bl = dz
bd:
	if bl <= 0 {
		U = dw
		goto r
	}
	T = bi + bj<<1
	dA = bl << 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if ds == gE {
		goto bf
	}
	dB = 2
	dC = dA - dB
	if dC != 0 {
		T = T + dB
		dA = dC
		goto be
	}
	U = dw
r:
	m.G0 = bk + 16
	if U != 0 {
		goto bg
	}
	dD = -1
bh:
	if dD != -1 {
		goto bi
	}
	dE = 36
	bn = 0
	gI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if dF < bn {
		goto bj
	}
	V = dF >> 5
bk:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dG&2 != 0 {
		goto bl
	}
	bo = gJ
bm:
	gK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = base.I32_extend16_s(dG)
	if dH < 0 {
		goto bn
	}
	W = dH >> 5
bo:
	if bn < W {
		goto bp
	}
	bp = W
bq:
	dI = 0
	gL = m.G0
	bq = gL - 16
	m.G0 = bq
	*(*uint16)(unsafe.Add(a, uint32(bq)+14)) = uint16(dE)
	dJ = W - bp
	if V < dJ {
		goto br
	}
	dK = dJ
bs:
	dL = 0
	if dL <= V {
		goto bt
	}
	br = dL
bu:
	if br <= 0 {
		Y = dI
		goto s
	}
	X = bo + bp<<1
	dM = br << 1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if dE == gM {
		goto bw
	}
	dN = 2
	dO = dM - dN
	if dO != 0 {
		X = X + dN
		dM = dO
		goto bv
	}
	Y = dI
s:
	m.G0 = bq + 16
	if Y != 0 {
		goto bx
	}
	dP = -1
by:
	if dP != -1 {
		goto bz
	}
	dQ = 163
	bt = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if dR < bt {
		goto bA
	}
	Z = dR >> 5
bB:
	gR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dS&2 != 0 {
		goto bC
	}
	bu = gR
bD:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dT = base.I32_extend16_s(dS)
	if dT < 0 {
		goto bE
	}
	aa = dT >> 5
bF:
	if bt < aa {
		goto bG
	}
	bv = aa
bH:
	dU = 0
	gT = m.G0
	bw = gT - 16
	m.G0 = bw
	*(*uint16)(unsafe.Add(a, uint32(bw)+14)) = uint16(dQ)
	dV = aa - bv
	if Z < dV {
		goto bI
	}
	dW = dV
bJ:
	dX = 0
	if dX <= Z {
		goto bK
	}
	bx = dX
bL:
	if bx <= 0 {
		ac = dU
		goto t
	}
	ab = bu + bv<<1
	dY = bx << 1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if dQ == gU {
		goto bN
	}
	dZ = 2
	d0 = dY - dZ
	if d0 != 0 {
		ab = ab + dZ
		dY = d0
		goto bM
	}
	ac = dU
t:
	m.G0 = bw + 16
	if ac != 0 {
		goto bO
	}
	d1 = -1
bP:
	if d1 != -1 {
		goto bQ
	}
	d2 = 8377
	bz = 0
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if d3 < bz {
		goto bR
	}
	ad = d3 >> 5
bS:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if d4&2 != 0 {
		goto bT
	}
	bA = gZ
bU:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d5 = base.I32_extend16_s(d4)
	if d5 < 0 {
		goto bV
	}
	ae = d5 >> 5
bW:
	if bz < ae {
		goto bX
	}
	bB = ae
bY:
	d6 = 0
	g1 = m.G0
	bC = g1 - 16
	m.G0 = bC
	*(*uint16)(unsafe.Add(a, uint32(bC)+14)) = uint16(d2)
	d7 = ae - bB
	if ad < d7 {
		goto bZ
	}
	d8 = d7
b0:
	d9 = 0
	if d9 <= ad {
		goto b1
	}
	bD = d9
b2:
	if bD <= 0 {
		ag = d6
		goto u
	}
	af = bA + bB<<1
	ea = bD << 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if d2 == g2 {
		goto b4
	}
	eb = 2
	ec = ea - eb
	if ec != 0 {
		af = af + eb
		ea = ec
		goto b3
	}
	ag = d6
u:
	m.G0 = bC + 16
	if ag != 0 {
		goto b5
	}
	ed = -1
b6:
	if ed != -1 {
		goto b7
	}
	ee = 165
	bF = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ef = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if ef < bF {
		goto b8
	}
	ah = ef >> 5
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eg&2 != 0 {
		goto ca
	}
	bG = g7
cb:
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eh = base.I32_extend16_s(eg)
	if eh < 0 {
		goto cc
	}
	ai = eh >> 5
cd:
	if bF < ai {
		goto ce
	}
	bH = ai
cf:
	ei = 0
	g9 = m.G0
	bI = g9 - 16
	m.G0 = bI
	*(*uint16)(unsafe.Add(a, uint32(bI)+14)) = uint16(ee)
	ej = ai - bH
	if ah < ej {
		goto cg
	}
	ek = ej
ch:
	el = 0
	if el <= ah {
		goto ci
	}
	bJ = el
cj:
	if bJ <= 0 {
		ak = ei
		goto v
	}
	aj = bG + bH<<1
	em = bJ << 1
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if ee == ha {
		goto cl
	}
	en = 2
	eo = em - en
	if eo != 0 {
		aj = aj + en
		em = eo
		goto ck
	}
	ak = ei
v:
	m.G0 = bI + 16
	if ak != 0 {
		goto cm
	}
	ep = -1
cn:
	if ep != -1 {
		goto co
	}
	eq = 8361
	bL = 0
	he = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if er < bL {
		goto cp
	}
	al = er >> 5
cq:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if es&2 != 0 {
		goto cr
	}
	bM = hf
cs:
	hg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	et = base.I32_extend16_s(es)
	if et < 0 {
		goto ct
	}
	am = et >> 5
cu:
	if bL < am {
		goto cv
	}
	bN = am
cw:
	eu = 0
	hh = m.G0
	bO = hh - 16
	m.G0 = bO
	*(*uint16)(unsafe.Add(a, uint32(bO)+14)) = uint16(eq)
	ev = am - bN
	if al < ev {
		goto cx
	}
	ew = ev
cy:
	ex = 0
	if ex <= al {
		goto cz
	}
	bP = ex
cA:
	if bP <= 0 {
		ao = eu
		goto w
	}
	an = bM + bN<<1
	ey = bP << 1
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eq == hi {
		goto cC
	}
	ez = 2
	eA = ey - ez
	if eA != 0 {
		an = an + ez
		ey = eA
		goto cB
	}
	ao = eu
w:
	m.G0 = bO + 16
	if ao != 0 {
		goto cD
	}
	eB = -1
cE:
	if eB != -1 {
		goto cF
	}
	eC = 37
	bR = 0
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eD = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if eD < bR {
		goto cG
	}
	ap = eD >> 5
cH:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eE&2 != 0 {
		goto cI
	}
	bS = hn
cJ:
	ho = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eF = base.I32_extend16_s(eE)
	if eF < 0 {
		goto cK
	}
	aq = eF >> 5
cL:
	if bR < aq {
		goto cM
	}
	bT = aq
cN:
	eG = 0
	hp = m.G0
	bU = hp - 16
	m.G0 = bU
	*(*uint16)(unsafe.Add(a, uint32(bU)+14)) = uint16(eC)
	eH = aq - bT
	if ap < eH {
		goto cO
	}
	eI = eH
cP:
	eJ = 0
	if eJ <= ap {
		goto cQ
	}
	bV = eJ
cR:
	if bV <= 0 {
		as = eG
		goto x
	}
	ar = bS + bT<<1
	eK = bV << 1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if eC == hq {
		goto cT
	}
	eL = 2
	eM = eK - eL
	if eM != 0 {
		ar = ar + eL
		eK = eM
		goto cS
	}
	as = eG
x:
	m.G0 = bU + 16
	if as != 0 {
		goto cU
	}
	eN = -1
cV:
	if eN != -1 {
		goto cW
	}
	eO = 8240
	bX = 0
	hu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if eP < bX {
		goto cX
	}
	at = eP >> 5
cY:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eQ&2 != 0 {
		goto cZ
	}
	bY = hv
c0:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = base.I32_extend16_s(eQ)
	if eR < 0 {
		goto c1
	}
	au = eR >> 5
c2:
	if bX < au {
		goto c3
	}
	bZ = au
c4:
	eS = 0
	hx = m.G0
	b0 = hx - 16
	m.G0 = b0
	*(*uint16)(unsafe.Add(a, uint32(b0)+14)) = uint16(eO)
	eT = au - bZ
	if at < eT {
		goto c5
	}
	eU = eT
c6:
	eV = 0
	if eV <= at {
		goto c7
	}
	b1 = eV
c8:
	if b1 <= 0 {
		aw = eS
		goto y
	}
	av = bY + bZ<<1
	eW = b1 << 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if eO == hy {
		goto da
	}
	eX = 2
	eY = eW - eX
	if eY != 0 {
		av = av + eX
		eW = eY
		goto c9
	}
	aw = eS
y:
	m.G0 = b0 + 16
	if aw != 0 {
		goto db
	}
	eZ = -1
dc:
	if eZ != -1 {
		goto dd
	}
	e0 = 8217
	b2 = 0
	hA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if e1 < b2 {
		goto de
	}
	ax = e1 >> 5
df:
	hB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if e2&2 != 0 {
		goto dg
	}
	b3 = hB
dh:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = base.I32_extend16_s(e2)
	if e3 < 0 {
		goto di
	}
	ay = e3 >> 5
dj:
	if b2 < ay {
		goto dk
	}
	b4 = ay
dl:
	e4 = 0
	hD = m.G0
	b5 = hD - 16
	m.G0 = b5
	*(*uint16)(unsafe.Add(a, uint32(b5)+14)) = uint16(e0)
	e5 = ay - b4
	if ax < e5 {
		goto dm
	}
	e6 = e5
dn:
	e7 = 0
	if e7 <= ax {
		goto do
	}
	b6 = e7
dp:
	if b6 <= 0 {
		aA = e4
		goto z
	}
	az = b3 + b4<<1
	e8 = b6 << 1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if e0 == hE {
		goto dr
	}
	e9 = 2
	fa = e8 - e9
	if fa != 0 {
		az = az + e9
		e8 = fa
		goto dq
	}
	aA = e4
z:
	m.G0 = b5 + 16
	if aA != 0 {
		goto ds
	}
	fb = -1
dt:
	if fb == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16844(m, 7, d, l4)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
b:
	hG = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	hH = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if 0 < hG {
		goto c
	}
	fc = i + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fc < hJ {
		i = fc
		goto V
	}
Q:
	q = c + 84
	e = cD + 1
	b7 = 0
	if e < b7 {
		cb = b7
		goto A
	}
	hM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if hM <= e {
		cb = b7
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	if fd != 0 {
		goto du
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(hP+e<<2)))
	if 0 <= b9 {
		goto dv
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	s = aB
	aC = hR + b9&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = aC
	ff = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ff != 0 {
		goto dw
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+e<<2)))
	fi = hU
dx:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = fi
	cb = 1
A:
	if cb != 0 {
		cD = e
		goto O
	}
i:
	t = c + 108
	f = cq + 1
	cc = 0
	if f < cc {
		cg = cc
		goto B
	}
	hV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if hV <= f {
		cg = cc
		goto B
	}
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	if fj != 0 {
		goto dy
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(hY+f<<2)))
	if 0 <= ce {
		goto dz
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	v = aD
	aE = h0 + ce&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = aE
	fl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fl != 0 {
		goto dA
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+f<<2)))
	fo = h3
dB:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = fo
	cg = 1
B:
	if cg != 0 {
		cq = f
		goto H
	}
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
D:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ci+0))))
	if !(aF < cj) {
		fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		x = fw + aF - cj
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	x = fv + aF
	goto d
E:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = w
	x = fy + aG
	goto d
F:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cl+0))))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if cm <= aH {
		goto dC
	}
	cn = aH
dD:
	co = cn | 1610612736
	goto G
dC:
	fA = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cn = fA + (aH - cm)
	goto dD
K:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(cv+0))))
	if !(aO < cw) {
		fJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
		p = o
		A = fJ + aO - cw
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o
	A = fI + aO
	goto e
L:
	fL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = z
	A = fL + aP
	goto e
M:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(cy+0))))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if cz <= aQ {
		goto dE
	}
	cA = aQ
dF:
	cB = cA | 1610612736
	goto N
dE:
	fN = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cA = fN + (aQ - cz)
	goto dF
R:
	cI = 46123028
	goto S
T:
	cJ = 46123032
	goto U
ac:
	m.StepsLeft = b - 1
	hK = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto c
W:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(cK+i<<1))))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+32))
	if cM <= aY {
		goto dG
	}
	cN = aY
dH:
	cO = cN | 1610612736
	goto X
dG:
	fW = *(*int32)(unsafe.Add(a, uint32(cL)+28))
	cN = fW + (aY - cM)
	goto dH
Y:
	f4 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f4)
	goto n
Z:
	if j != -1 {
		k = j
		D = 8
		goto m
	}
	m.StepsLeft = b - 1
	f7 = Fn15534(m, C)
	a = m.M
	b = m.StepsLeft
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = f7
	D = f8
	goto m
l:
	f6 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto n
aa:
	cR = D&31 | k<<5
	goto ab
ad:
	E = gb
	goto ae
af:
	a0 = c + 10
	goto ag
ah:
	F = gd
	goto ai
aj:
	a1 = aZ
	goto ak
al:
	cY = E
	goto am
an:
	a3 = cY
	goto ao
aq:
	H = G
	goto o
ar:
	c3 = (H - a0) >> 1
	goto as
at:
	m.StepsLeft = b - 1
	a4 = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if a4 != 0 {
		goto dI
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a4
	goto b
dI:
	m.StepsLeft = b - 1
	gh = Fn16825(m, a4, d, l4)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto dJ
au:
	I = gj
	goto av
aw:
	a6 = c + 10
	goto ax
ay:
	J = gl
	goto az
aA:
	a7 = a5
	goto aB
aC:
	da = I
	goto aD
aE:
	a9 = da
	goto aF
aH:
	L = K
	goto p
aI:
	df = (L - a6) >> 1
	goto aJ
aK:
	m.StepsLeft = b - 1
	ba = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if ba != 0 {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(cI))) = ba
	goto b
dK:
	m.StepsLeft = b - 1
	gq = Fn16825(m, ba, d, l4)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto dL
aL:
	N = gs
	goto aM
aN:
	bc = c + 10
	goto aO
aP:
	O = gu
	goto aQ
aR:
	bd = bb
	goto aS
aT:
	dm = N
	goto aU
aV:
	bf = dm
	goto aW
aY:
	Q = P
	goto q
aZ:
	dr = (Q - bc) >> 1
	goto a0
a1:
	m.StepsLeft = b - 1
	bg = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if bg != 0 {
		goto dM
	}
dN:
	*(*int32)(unsafe.Add(a, _consts[83])) = bg
	goto b
dM:
	m.StepsLeft = b - 1
	gy = Fn16825(m, bg, d, l4)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto dN
a2:
	R = gA
	goto a3
a4:
	bi = c + 10
	goto a5
a6:
	S = gC
	goto a7
a8:
	bj = bh
	goto a9
ba:
	dy = R
	goto bb
bc:
	bl = dy
	goto bd
bf:
	U = T
	goto r
bg:
	dD = (U - bi) >> 1
	goto bh
bi:
	m.StepsLeft = b - 1
	bm = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if bm != 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, _consts[84])) = bm
	goto b
dO:
	m.StepsLeft = b - 1
	gG = Fn16825(m, bm, d, l4)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto dP
bj:
	V = gI
	goto bk
bl:
	bo = c + 10
	goto bm
bn:
	W = gK
	goto bo
bp:
	bp = bn
	goto bq
br:
	dK = V
	goto bs
bt:
	br = dK
	goto bu
bw:
	Y = X
	goto s
bx:
	dP = (Y - bo) >> 1
	goto by
bz:
	m.StepsLeft = b - 1
	bs = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if bs != 0 {
		goto dQ
	}
dR:
	*(*int32)(unsafe.Add(a, _consts[85])) = bs
	goto b
dQ:
	m.StepsLeft = b - 1
	gO = Fn16825(m, bs, d, l4)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto dR
bA:
	Z = gQ
	goto bB
bC:
	bu = c + 10
	goto bD
bE:
	aa = gS
	goto bF
bG:
	bv = bt
	goto bH
bI:
	dW = Z
	goto bJ
bK:
	bx = dW
	goto bL
bN:
	ac = ab
	goto t
bO:
	d1 = (ac - bu) >> 1
	goto bP
bQ:
	m.StepsLeft = b - 1
	by = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if by != 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, _consts[86])) = by
	goto b
dS:
	m.StepsLeft = b - 1
	gW = Fn16825(m, by, d, l4)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto dT
bR:
	ad = gY
	goto bS
bT:
	bA = c + 10
	goto bU
bV:
	ae = g0
	goto bW
bX:
	bB = bz
	goto bY
bZ:
	d8 = ad
	goto b0
b1:
	bD = d8
	goto b2
b4:
	ag = af
	goto u
b5:
	ed = (ag - bA) >> 1
	goto b6
b7:
	m.StepsLeft = b - 1
	bE = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if bE != 0 {
		goto dU
	}
dV:
	*(*int32)(unsafe.Add(a, _consts[87])) = bE
	goto b
dU:
	m.StepsLeft = b - 1
	g4 = Fn16825(m, bE, d, l4)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto dV
b8:
	ah = g6
	goto b9
ca:
	bG = c + 10
	goto cb
cc:
	ai = g8
	goto cd
ce:
	bH = bF
	goto cf
cg:
	ek = ah
	goto ch
ci:
	bJ = ek
	goto cj
cl:
	ak = aj
	goto v
cm:
	ep = (ak - bG) >> 1
	goto cn
co:
	m.StepsLeft = b - 1
	bK = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if bK != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, _consts[88])) = bK
	goto b
dW:
	m.StepsLeft = b - 1
	hc = Fn16825(m, bK, d, l4)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto dX
cp:
	al = he
	goto cq
cr:
	bM = c + 10
	goto cs
ct:
	am = hg
	goto cu
cv:
	bN = bL
	goto cw
cx:
	ew = al
	goto cy
cz:
	bP = ew
	goto cA
cC:
	ao = an
	goto w
cD:
	eB = (ao - bM) >> 1
	goto cE
cF:
	m.StepsLeft = b - 1
	bQ = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if bQ != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, _consts[89])) = bQ
	goto b
dY:
	m.StepsLeft = b - 1
	hk = Fn16825(m, bQ, d, l4)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto dZ
cG:
	ap = hm
	goto cH
cI:
	bS = c + 10
	goto cJ
cK:
	aq = ho
	goto cL
cM:
	bT = bR
	goto cN
cO:
	eI = ap
	goto cP
cQ:
	bV = eI
	goto cR
cT:
	as = ar
	goto x
cU:
	eN = (as - bS) >> 1
	goto cV
cW:
	m.StepsLeft = b - 1
	bW = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bW != 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, _consts[90])) = bW
	goto b
d0:
	m.StepsLeft = b - 1
	hs = Fn16825(m, bW, d, l4)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto d1
cX:
	at = hu
	goto cY
cZ:
	bY = c + 10
	goto c0
c1:
	au = hw
	goto c2
c3:
	bZ = bX
	goto c4
c5:
	eU = at
	goto c6
c7:
	b1 = eU
	goto c8
da:
	aw = av
	goto y
db:
	eZ = (aw - bY) >> 1
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn16844(m, 14, d, l4)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto b
de:
	ax = hA
	goto df
dg:
	b3 = c + 10
	goto dh
di:
	ay = hC
	goto dj
dk:
	b4 = b2
	goto dl
dm:
	e6 = ax
	goto dn
do:
	b6 = e6
	goto dp
dr:
	aA = az
	goto z
ds:
	fb = (aA - b3) >> 1
	goto dt
du:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(fd+e<<1))))
	if !(b8 < fe) {
		hO = *(*int32)(unsafe.Add(a, uint32(r)+12))
		s = r
		aC = hO + b8 - fe
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	aC = hN + b8
	goto f
dv:
	hQ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	s = aB
	aC = hQ + b9
	goto f
dw:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(ff+e<<1))))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if fg <= ca {
		goto d2
	}
	fh = ca
d3:
	fi = fh | 1610612736
	goto dx
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fh = hS + (ca - fg)
	goto d3
dy:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(fj+f<<1))))
	if !(cd < fk) {
		hX = *(*int32)(unsafe.Add(a, uint32(u)+12))
		v = u
		aE = hX + cd - fk
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = u
	aE = hW + cd
	goto g
dz:
	hZ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	v = aD
	aE = hZ + ce
	goto g
dA:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(fl+f<<1))))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if fm <= cf {
		goto d4
	}
	fn = cf
d5:
	fo = fn | 1610612736
	goto dB
d4:
	h1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	fn = h1 + (cf - fm)
	goto d5
}
func Fn17338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, F, c, j, c0, aV, i, c1, aW, aX, h, aY, G, H, c2, aZ int32
	var a0, a1, a2, c3, c4, I, J, K, a3, a4, L, c5, a5, a6, a7, a8 int32
	var a9, ba, bb, c6, e, N, O, c7, d, k, bc, c8, bd, P, c9, be int32
	var Q, da, bf, db, dc, R, bg, dd, l, bh, de, bi, S, df, bj, T int32
	var dg, bk, dh, di, U, bl, dj, n, bm, dk, bn, V, dl, bo, W, dm int32
	var bp, dn, do, X, bq, dp, o, br, dq, bs, Y, dr, bt, Z, ds, bu int32
	var dt, du, aa, bv, dv, bw, p, bx, dw, by, ab, dx, bz, ac, dy, bA int32
	var dz, dA, ad, bB, dB, bC, q, bD, dC, bE, ae, dD, bF, af, dE, bG int32
	var dF, dG, ag, bH, dH, r, bI, dI, bJ, ah, dJ, bK, ai, dK, bL, dL int32
	var dM, aj, bM, dN, s, bN, dO, bO, ak, dP, bP, al, dQ, bQ, dR, dS int32
	var am, bR, dT, t, bS, dU, bT, an, dV, bU, ao, dW, bV, dX, dY, ap int32
	var bW, dZ, u, bX, d0, bY, aq, d1, bZ, ar, d2, b0, d3, d4, as, b1 int32
	var d5, v, b2, d6, b3, at, d7, b4, au, d8, b5, d9, ea, av, b6, eb int32
	var w, b7, ec, b8, aw, ed, b9, ax, ee, ca, ef, eg, ay, cb, eh, x int32
	var cc, ei, cd, az, ej, ce, aA, ek, cf, el, em, aB, cg, en, y, ch int32
	var eo, ci, aC, ep, cj, aD, eq, ck, er, es, aE, cl, et, z, cm, eu int32
	var cn, aF, ev, co, aG, ew, cp, ex, ey, aH, cq, ez, A, cr, eA, cs int32
	var aI, eB, ct, aJ, eC, cu, eD, eE, aK, cv, eF, B, cw, eG, cx, aL int32
	var eH, cy, aM, eI, cz, eJ, eK, aN, cA, eL, C, cB, eM, cC, aO, eN int32
	var cD, aP, eO, cE, eP, eQ, aQ, cF, eR, D, cG, eS, cH, aR, eT, cI int32
	var aS, eU, cJ, eV, eW, aT, cK, eX, cL, cM, cN, eY, f, cO, eZ, cP int32
	var e0, cQ, cR, e1, g, cS, e2, cT, e3 int32
	var cU, cV, e4, E, cW, cX int64
	var e5, e6, e7, e8, cY, e9, fa, fb, cZ, fc, fd, fe, ff, fg, fh float64
	aU = 0
	F = m.G0
	c = F + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j <= aU {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aU
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+i))))
	if c1 != 94 {
		goto x
	}
	h = F + -40
	aY = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY < G {
		goto y
	}
	H = G
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + c2
	aZ = G - H
	if i < aZ {
		goto A
	}
	a0 = aZ
B:
	a1 = 0
	if a1 <= i {
		goto C
	}
	a2 = a1
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a2
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	I = i + 1
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I < K {
		goto E
	}
	a3 = K
F:
	a4 = 0
	if a4 <= I {
		goto G
	}
	L = a4
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + c5
	a5 = K - L
	if J < a5 {
		goto I
	}
	a6 = a5
J:
	a7 = 0
	if a7 <= J {
		goto K
	}
	a8 = a7
L:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a8
	cU = *(*int64)(unsafe.Add(a, uint32(h)))
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cV
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cV
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(a9)
	ba = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ba
	bb = base.I32_wrap_i64(int64(uint64(cU) >> 32))
	m.StepsLeft = b - 1
	e5 = Fn16911(m, h, base.I32_wrap_i64(cU), bb, F+-44)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bb != c6 {
		goto M
	}
N:
	e = base.I32_trunc_sat_f64_s(e5)
	N = c4
	O = c3
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = e4
	c7 = m.G0
	d = c7 - 48
	m.G0 = d
	k = d + 40
	bc = 8611881
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	m.StepsLeft = b - 1
	c8 = Fn23713(m, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c8
	bd = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if P != c9 {
		R = bd
		goto c
	}
	if P == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(be+Q))))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bf+Q))))
	if da != db {
		R = bd
		goto c
	}
	m.StepsLeft = b - 1
	dc = Fn23700(m, be, bf, Q)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(dc == 0)
c:
	bg = R
P:
	if bg != 0 {
		goto Q
	}
	l = d + 40
	bh = 8940845
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	m.StepsLeft = b - 1
	de = Fn23713(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = de
	bi = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if S != df {
		U = bi
		goto d
	}
	if S == 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	T = S - 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bj+T))))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bk+T))))
	if dg != dh {
		U = bi
		goto d
	}
	m.StepsLeft = b - 1
	di = Fn23700(m, bj, bk, T)
	a = m.M
	b = m.StepsLeft
	U = base.B2i32(di == 0)
d:
	bl = U
S:
	if bl != 0 {
		goto T
	}
	n = d + 40
	bm = 8936394
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	m.StepsLeft = b - 1
	dk = Fn23713(m, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dk
	bn = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V != dl {
		X = bn
		goto e
	}
	if V == 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	W = V - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bo+W))))
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bp+W))))
	if dm != dn {
		X = bn
		goto e
	}
	m.StepsLeft = b - 1
	do = Fn23700(m, bo, bp, W)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(do == 0)
e:
	bq = X
V:
	if bq != 0 {
		goto W
	}
	o = d + 40
	br = 8936404
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	m.StepsLeft = b - 1
	dq = Fn23713(m, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dq
	bs = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Y != dr {
		aa = bs
		goto f
	}
	if Y == 0 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Y - 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt+Z))))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bu+Z))))
	if ds != dt {
		aa = bs
		goto f
	}
	m.StepsLeft = b - 1
	du = Fn23700(m, bt, bu, Z)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(du == 0)
f:
	bv = aa
Y:
	if bv != 0 {
		goto Z
	}
	p = d + 40
	bx = 8936384
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	m.StepsLeft = b - 1
	dw = Fn23713(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dw
	by = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ab != dx {
		ad = by
		goto g
	}
	if ab == 0 {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bz+ac))))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ac))))
	if dy != dz {
		ad = by
		goto g
	}
	m.StepsLeft = b - 1
	dA = Fn23700(m, bz, bA, ac)
	a = m.M
	b = m.StepsLeft
	ad = base.B2i32(dA == 0)
g:
	bB = ad
ab:
	if bB != 0 {
		goto ac
	}
	q = d + 40
	bD = 8936360
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	m.StepsLeft = b - 1
	dC = Fn23713(m, bD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dC
	bE = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ae != dD {
		ag = bE
		goto h
	}
	if ae == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	af = ae - 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bF+af))))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bG+af))))
	if dE != dF {
		ag = bE
		goto h
	}
	m.StepsLeft = b - 1
	dG = Fn23700(m, bF, bG, af)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(dG == 0)
h:
	bH = ag
ae:
	if bH != 0 {
		goto af
	}
	r = d + 40
	bI = 8870020
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	m.StepsLeft = b - 1
	dI = Fn23713(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dI
	bJ = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ah != dJ {
		aj = bJ
		goto i
	}
	if ah == 0 {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = ah - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ai))))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bL+ai))))
	if dK != dL {
		aj = bJ
		goto i
	}
	m.StepsLeft = b - 1
	dM = Fn23700(m, bK, bL, ai)
	a = m.M
	b = m.StepsLeft
	aj = base.B2i32(dM == 0)
i:
	bM = aj
ah:
	if bM != 0 {
		goto ai
	}
	s = d + 40
	bN = 8391399
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	m.StepsLeft = b - 1
	dO = Fn23713(m, bN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dO
	bO = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ak != dP {
		am = bO
		goto j
	}
	if ak == 0 {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	al = ak - 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+al))))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+al))))
	if dQ != dR {
		am = bO
		goto j
	}
	m.StepsLeft = b - 1
	dS = Fn23700(m, bP, bQ, al)
	a = m.M
	b = m.StepsLeft
	am = base.B2i32(dS == 0)
j:
	bR = am
ak:
	if bR != 0 {
		goto al
	}
	t = d + 40
	bS = 8650728
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	m.StepsLeft = b - 1
	dU = Fn23713(m, bS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dU
	bT = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if an != dV {
		ap = bT
		goto k
	}
	if an == 0 {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = an - 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bU+ao))))
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ao))))
	if dW != dX {
		ap = bT
		goto k
	}
	m.StepsLeft = b - 1
	dY = Fn23700(m, bU, bV, ao)
	a = m.M
	b = m.StepsLeft
	ap = base.B2i32(dY == 0)
k:
	bW = ap
an:
	if bW != 0 {
		goto ao
	}
	u = d + 40
	bX = 8476929
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	m.StepsLeft = b - 1
	d0 = Fn23713(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d0
	bY = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aq != d1 {
		as = bY
		goto l
	}
	if aq == 0 {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq - 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+ar))))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+ar))))
	if d2 != d3 {
		as = bY
		goto l
	}
	m.StepsLeft = b - 1
	d4 = Fn23700(m, bZ, b0, ar)
	a = m.M
	b = m.StepsLeft
	as = base.B2i32(d4 == 0)
l:
	b1 = as
aq:
	if b1 != 0 {
		goto ar
	}
	v = d + 40
	b2 = 8698296
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	m.StepsLeft = b - 1
	d6 = Fn23713(m, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d6
	b3 = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if at != d7 {
		av = b3
		goto m
	}
	if at == 0 {
		goto as
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = at - 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+au))))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+au))))
	if d8 != d9 {
		av = b3
		goto m
	}
	m.StepsLeft = b - 1
	ea = Fn23700(m, b4, b5, au)
	a = m.M
	b = m.StepsLeft
	av = base.B2i32(ea == 0)
m:
	b6 = av
at:
	if b6 != 0 {
		goto au
	}
	w = d + 40
	b7 = 8816602
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	m.StepsLeft = b - 1
	ec = Fn23713(m, b7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ec
	b8 = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aw != ed {
		ay = b8
		goto n
	}
	if aw == 0 {
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw - 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ax))))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ax))))
	if ee != ef {
		ay = b8
		goto n
	}
	m.StepsLeft = b - 1
	eg = Fn23700(m, b9, ca, ax)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(eg == 0)
n:
	cb = ay
aw:
	if cb != 0 {
		goto ax
	}
	x = d + 40
	cc = 8863196
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	m.StepsLeft = b - 1
	ei = Fn23713(m, cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ei
	cd = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az != ej {
		aB = cd
		goto o
	}
	if az == 0 {
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = az - 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ce+aA))))
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cf+aA))))
	if ek != el {
		aB = cd
		goto o
	}
	m.StepsLeft = b - 1
	em = Fn23700(m, ce, cf, aA)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(em == 0)
o:
	cg = aB
az:
	if cg != 0 {
		goto aA
	}
	y = d + 40
	ch = 8553234
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	m.StepsLeft = b - 1
	eo = Fn23713(m, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eo
	ci = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aC != ep {
		aE = ci
		goto p
	}
	if aC == 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC - 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cj+aD))))
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ck+aD))))
	if eq != er {
		aE = ci
		goto p
	}
	m.StepsLeft = b - 1
	es = Fn23700(m, cj, ck, aD)
	a = m.M
	b = m.StepsLeft
	aE = base.B2i32(es == 0)
p:
	cl = aE
aC:
	if cl != 0 {
		goto aD
	}
	z = d + 40
	cm = 8738347
	*(*int32)(unsafe.Add(a, uint32(z))) = cm
	m.StepsLeft = b - 1
	eu = Fn23713(m, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eu
	cn = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aF != ev {
		aH = cn
		goto q
	}
	if aF == 0 {
		goto aE
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = aF - 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(co+aG))))
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cp+aG))))
	if ew != ex {
		aH = cn
		goto q
	}
	m.StepsLeft = b - 1
	ey = Fn23700(m, co, cp, aG)
	a = m.M
	b = m.StepsLeft
	aH = base.B2i32(ey == 0)
q:
	cq = aH
aF:
	if cq != 0 {
		goto aG
	}
	A = d + 40
	cr = 8936374
	*(*int32)(unsafe.Add(a, uint32(A))) = cr
	m.StepsLeft = b - 1
	eA = Fn23713(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eA
	cs = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aI != eB {
		aK = cs
		goto r
	}
	if aI == 0 {
		goto aH
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = aI - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aJ))))
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cu+aJ))))
	if eC != eD {
		aK = cs
		goto r
	}
	m.StepsLeft = b - 1
	eE = Fn23700(m, ct, cu, aJ)
	a = m.M
	b = m.StepsLeft
	aK = base.B2i32(eE == 0)
r:
	cv = aK
aI:
	if cv != 0 {
		goto aJ
	}
	B = d + 40
	cw = 8940833
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	m.StepsLeft = b - 1
	eG = Fn23713(m, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eG
	cx = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aL != eH {
		aN = cx
		goto s
	}
	if aL == 0 {
		goto aK
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = aL - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cy+aM))))
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aM))))
	if eI != eJ {
		aN = cx
		goto s
	}
	m.StepsLeft = b - 1
	eK = Fn23700(m, cy, cz, aM)
	a = m.M
	b = m.StepsLeft
	aN = base.B2i32(eK == 0)
s:
	cA = aN
aL:
	if cA != 0 {
		goto aM
	}
	C = d + 40
	cB = 8611870
	*(*int32)(unsafe.Add(a, uint32(C))) = cB
	m.StepsLeft = b - 1
	eM = Fn23713(m, cB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = eM
	cC = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aO != eN {
		aQ = cC
		goto t
	}
	if aO == 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = aO - 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cD+aP))))
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cE+aP))))
	if eO != eP {
		aQ = cC
		goto t
	}
	m.StepsLeft = b - 1
	eQ = Fn23700(m, cD, cE, aP)
	a = m.M
	b = m.StepsLeft
	aQ = base.B2i32(eQ == 0)
t:
	cF = aQ
aO:
	if cF != 0 {
		goto aP
	}
	D = d + 40
	cG = 8816524
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	m.StepsLeft = b - 1
	eS = Fn23713(m, cG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eS
	cH = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aR != eT {
		aT = cH
		goto u
	}
	if aR == 0 {
		goto aQ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = aR - 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aS))))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+aS))))
	if eU != eV {
		aT = cH
		goto u
	}
	m.StepsLeft = b - 1
	eW = Fn23700(m, cI, cJ, aS)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(eW == 0)
u:
	cK = aT
aR:
	if cK != 0 {
		goto aS
	}
	cZ = base.F64_convert_i32_s(e)
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	if l2 == -1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	cQ = d + 16
	cR = 0
	e1 = m.G0
	g = e1 - 48
	m.G0 = g
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cX
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(cR)
	cS = 9059171
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cS
	e2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cT = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	m.StepsLeft = b - 1
	ff = Fn16911(m, g+8, e2, cT, g+4)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e3 != cT {
		goto aU
	}
aV:
	m.G0 = g + 48
	fg = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	fh = Fn23636(m, ff, cZ)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(fg, fh)
a:
	m.G0 = d + 48
	m.G0 = c - -64
	m.StepsLeft = b
	return
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 1
	N = c0
	O = j
	goto b
x:
	aW = 1
	aX = i + aW
	if j != aX {
		i = aX
		goto w
	}
	e = aW
	N = aV
	O = j
	goto b
y:
	H = aY
	goto z
A:
	a0 = i
	goto B
C:
	a2 = a0
	goto D
E:
	a3 = I
	goto F
G:
	L = a3
	goto H
I:
	a6 = J
	goto J
K:
	a8 = a6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto N
O:
	bg = 1
	goto P
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dd + l2*e
	goto a
R:
	bl = 1
	goto S
T:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dj + l2*e<<1
	goto a
U:
	bq = 1
	goto V
W:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dp + l2*e*3
	goto a
X:
	bv = 1
	goto Y
Z:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = l2 * e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dv + bw*3
	e6 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e7 = Fn23636(m, float64(1728), base.F64_convert_i32_s(bw))
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(e6, e7)
	goto a
aa:
	bB = 1
	goto ab
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = l2 * e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dB + bC*3
	e8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cY = base.F64_convert_i32_s(bC)
	m.StepsLeft = b - 1
	e9 = Fn23636(m, float64(231), cY)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(e8, e9)
	fa = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	fb = Fn23636(m, float64(1728), cY)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(fa, fb)
	goto a
ad:
	bH = 1
	goto ae
af:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dH + l2*e
	goto a
ag:
	bM = 1
	goto ah
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dN + l2*e
	goto a
aj:
	bR = 1
	goto ak
al:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dT + l2*e
	goto a
am:
	bW = 1
	goto an
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dZ + l2*e
	goto a
ap:
	b1 = 1
	goto aq
ar:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d5 + l2*e
	goto a
as:
	b6 = 1
	goto at
au:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb + l2*e
	goto a
av:
	cb = 1
	goto aw
ax:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eh + l2*e
	goto a
ay:
	cg = 1
	goto az
aA:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = en + l2*e
	goto a
aB:
	cl = 1
	goto aC
aD:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = et + l2*e
	goto a
aE:
	cq = 1
	goto aF
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ez + l2*e
	goto a
aH:
	cv = 1
	goto aI
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eF + l2*e
	goto a
aK:
	cA = 1
	goto aL
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eL + l2*e
	goto a
aN:
	cF = 1
	goto aO
aP:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = eR + l2*e
	goto a
aQ:
	cK = 1
	goto aR
aS:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eX + l2*e
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = E
	cL = 8
	cM = d + cL
	cN = 0
	eY = m.G0
	f = eY - 48
	m.G0 = f
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cW
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(cN)
	cO = 9059171
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cO
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cO
	eZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	m.StepsLeft = b - 1
	fc = Fn16911(m, f+cL, eZ, cP, f+4)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e0 != cP {
		goto aW
	}
aX:
	m.G0 = f + 48
	fd = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	fe = Fn23636(m, fc, cZ)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(fd, fe)
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aX
aU:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aV
}
func Fn17654(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var j, aF, aG, G, b8, aH, aI, b9, aJ, aK, aL, aM, V, p, W, q int32
	var h, u, r, aN, X, v, aO, w, x, i, aP, aQ, Y, aR, aS, Z int32
	var aT, aU, y, H, I, J, ca, K, cb, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, l, b, aa, f, n, g, s, z, A, L, a3, ab, k, N, ac int32
	var a4, a5, a6, a7, a8, c, o, cc, a9, ba, O, bb, bc, bd, ad, be int32
	var ae, af, bf, bg, bh, P, bi, cd, bj, bk, bl, bm, bn, ag, ce, bo int32
	var ah, bp, bq, ai, cf, br, cg, aj, ch, bs, ak, bt, bu, al, ci, bv int32
	var bw, am, cj, bx, ck, by, bz, bA, bB, an, bC, bD, bE, bF, ao, cl int32
	var bG, bH, ap, bI, aq, bJ, bK, Q, cm, bL, bM, bN, ar, bO, bP, bQ int32
	var bR, as, cn, bS, bT, R, bU, at, bV, bW, au, av, S, T, co, bX int32
	var U, cp, bY, cq, bZ, e, b0, B, C, cr, cs, aw, b1, ax, ct, ay int32
	var cu, b2, az, cv, aA, cw, aB, b3, b4, b5, b6, b7, aC, aD, aE, D int32
	var t, E, F int32
	_ = cb
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aF != 0 {
		goto p
	}
	aG = 64
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+56))
	aI = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = b9 - aJ
	if aI < aK {
		goto r
	}
	aL = aI
s:
	aM = 0
	V = 0
	p = aJ
	W = base.B2i32(base.B2i32(aL == aM) == aM)
	q = aH
	h = b8
	u = aK
	r = aG
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if W == 0 {
		goto t
	}
	if uint32(h) < uint32(G) {
		goto u
	}
	D = p
	t = 0 - q
	E = h
	F = r
b:
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = (0 - t) & (t >> 31)
	m.StepsLeft = d
	return
p:
	aG = aF
	goto q
r:
	aL = aH
	goto s
g:
	l = aX
	b = p
	aa = aY
	f = aZ
	n = a0
	g = a1
	s = a2
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if aa == 0 {
		goto v
	}
	c = f - s
	if uint32(f-55204) <= 4294924443 {
		o = f&-128 | 64
		goto c
	}
	if uint32(f) < 12448 {
		o = 12400
		goto c
	}
	if uint32(f-19968) < 20902 {
		o = 30481
		goto c
	}
	if 44031 < uint32(f) {
		o = 49617
		goto c
	}
	o = f&65408 | 64
c:
	if uint32(c - -64) <= 127 {
		goto w
	}
	if base.B2i32(uint32(g) < 2)|base.B2i32(21025 < uint32(c+10513)) == 0 {
		goto x
	}
	if -64 <= c {
		goto y
	}
	if 4294956783 <= uint32(c) {
		goto z
	}
	if 4294779636 <= uint32(c) {
		goto A
	}
	bT = -187660 - c
	R = 243
	bU = base.I32_div_u_s(bT, R)
	at = bT - bU*R
	bV = 0
	bW = bU + base.B2i32(at != bV)
	au = base.I32_div_u_s(bW, R)
	av = bW - au*R
	if av != 0 {
		goto B
	}
	S = bV - au
C:
	if at != 0 {
		goto D
	}
	T = 0
E:
	if 20 <= uint32(T) {
		goto F
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))))
	bX = co
G:
	if av != 0 {
		goto H
	}
	U = 0
I:
	if 20 <= uint32(U) {
		goto J
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[92]))))
	bY = cp
K:
	if -223 <= S {
		goto L
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[93]))))
	bZ = cq
M:
	e = bX | bY<<8 | bZ<<16 | 553648128
a:
	b0 = e >> 24
	if 67108864 <= uint32(e) {
		goto N
	}
	B = b0
O:
	if B <= g {
		goto P
	}
	b1 = j + 76
	ax = B - g
	switch ax - 1 {
	case 0:
		b2 = b1
		goto i
	case 1:
		ay = b1
		goto j
	case 2:
		goto Q
	default:
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(j)+63)) = uint8(ax)
	az = e >> (uint(ax<<3) % 32)
	switch g - 1 {
	case 0:
		aB = b
		goto k
	case 1:
		aA = b
		goto l
	case 2:
		goto S
	default:
		b3 = b
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	D = b3
	t = f
	E = n
	F = o
	goto b
t:
	aN = (G - h) >> 1
	if u < aN {
		goto U
	}
	X = aN
V:
	if X <= 0 {
		goto W
	}
	v = p
	aO = X + 1
	w = h
	x = r
X:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 12287 < uint32(i) {
		y = v
		H = i
		I = w
		J = x
		goto d
	}
	if uint32(i) <= 32 {
		goto Y
	}
	aQ = i - x
	if 127 < uint32(aQ - -64) {
		y = v
		H = i
		I = w
		J = x
		goto d
	}
	Y = i&16256 | 64
	aR = aQ - 112
Z:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	aS = w + 2
	Z = 1
	aT = v + Z
	aU = aO - Z
	if Z < aU {
		v = aT
		aO = aU
		w = aS
		x = Y
		goto X
	}
	y = aT
	H = i
	I = aS
	J = Y
d:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = y
	aY = 0
	aZ = H
	a0 = I
	a1 = ca - y
	a2 = J
	goto g
U:
	X = u
	goto V
W:
	y = p
	H = q
	I = h
	J = r
	goto d
Y:
	if i != 32 {
		goto aa
	}
	aP = x
ab:
	Y = aP
	aR = i
	goto Z
aa:
	aP = 64
	goto ab
u:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	cb = base.B2i32(K&64512 == 56320)
	if K&64512 == 56320 {
		goto ac
	}
	aV = q
ad:
	if K&64512 == 56320 {
		goto ae
	}
	aW = 0
af:
	aX = V
	aY = 1
	aZ = aV
	a0 = h + aW
	a1 = u
	a2 = r
	goto g
ac:
	aV = K + q<<10 - 56613888
	goto ad
ae:
	aW = 2
	goto af
ag:
	b = ab
	aa = 1
	f = k
	n = a7
	g = a8
	s = L
	goto h
e:
	l = aC
	b = aD
	aa = 0
	g = aE
	s = o
	goto h
ah:
	V = O
	p = O
	W = 0
	q = f
	h = n
	u = ba
	r = o
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	D = b7
	t = b4
	E = b5
	F = b6
	goto b
ai:
	b4 = k
	b5 = ac
	b6 = N
	b7 = l + a5
	goto m
v:
	if uint32(G) <= uint32(n) {
		goto aj
	}
	if g <= 0 {
		b4 = f
		b5 = n
		b6 = s
		b7 = l
		goto m
	}
	z = 0
	A = n
	L = s
	a3 = 1
ak:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = l + z
	k = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if 32 < uint32(k) {
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(k)
	if k != 32 {
		goto am
	}
	N = L
an:
	ac = A + 2
	if uint32(ac) < uint32(G) {
		goto ao
	}
	D = l + z + 1
	t = k
	E = A + 2
	F = N
	goto b
aj:
	D = l
	t = f
	E = n
	F = s
	goto b
al:
	a7 = A + 2
	a8 = g - z
	if k&64512 != 55296 {
		goto ag
	}
	V = l
	p = ab
	W = 1
	q = k
	h = a7
	u = a8
	r = L
	goto f
am:
	N = 64
	goto an
ao:
	a4 = 1
	a5 = z + a4
	a6 = a3 - a4
	if g+a6 < 2 {
		goto ai
	}
	z = a5
	A = ac
	L = N
	a3 = a6
	goto ak
w:
	cc = c - 112
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cc)
	a9 = 1
	ba = g - a9
	O = b + a9
	if f < 12288 {
		goto ah
	}
	aC = O
	aD = O
	aE = ba
	goto e
x:
	if 0 <= c {
		goto ap
	}
	ad = 243
	be = -64 - c
	ae = base.I32_div_u_s(be, ad)
	af = be - ae*ad
	if af != 0 {
		goto aq
	}
	bf = 0 - ae
ar:
	bg = bf + 80
	if af == 0 {
		goto as
	}
	bh = bg
	P = ad - af
at:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bh)
	if P < 20 {
		bi = P
		goto n
	}
	bj = P + 13
au:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bj)
	bk = 2
	aC = b + bk
	aD = b
	aE = g - bk
	goto e
n:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[92]))))
	bj = cd
	goto au
as:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bg)
	bi = 0
	goto n
ap:
	bb = c + -64
	bc = 243
	bd = base.I32_div_s(base.I32_extend16_s(bb), bc)
	bh = (bd + 208) & 65535
	P = base.I32_extend16_s(bb - bd*bc)
	goto at
aq:
	bf = ae ^ -1
	goto ar
y:
	if c <= 10512 {
		goto av
	}
	if uint32(c) <= 187659 {
		goto aw
	}
	ak = c - 187660
	bt = 243
	bu = base.I32_div_u_s(ak, bt)
	al = ak - bu*bt
	if 20 <= uint32(al) {
		goto ax
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(al)+uint32(_consts[92]))))
	bv = ci
ay:
	bw = base.I32_div_u_s(ak, int32(59049))
	am = base.I32_rem_u_s(bu, int32(243))
	if 20 <= uint32(am) {
		goto az
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(am)+uint32(_consts[92]))))
	bx = cj
aA:
	if 1368640 <= uint32(c) {
		goto aB
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(bw)+uint32(_consts[92]))))
	by = ck
aC:
	e = bv | bx<<8 | by<<16 | -33554432
	goto a
av:
	bl = c + -64
	bm = 243
	bn = base.I32_div_s(base.I32_extend16_s(bl), bm)
	ag = base.I32_extend16_s(bl - bn*bm)
	if 20 <= ag {
		goto aD
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ag)+uint32(_consts[92]))))
	bo = ce
aE:
	e = bo | (bn&65535<<8 + 53248) | 33554432
	goto a
aD:
	bo = ag + 13
	goto aE
aw:
	ah = c - 10513
	bp = 243
	bq = base.I32_div_u_s(ah, bp)
	ai = ah - bq*bp
	if 20 <= uint32(ai) {
		goto aF
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[92]))))
	br = cf
aG:
	cg = base.I32_div_u_s(ah, int32(59049))
	aj = base.I32_rem_u_s(bq&65535, int32(243))
	if 20 <= uint32(aj) {
		goto aH
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[92]))))
	bs = ch
aI:
	e = br | (cg<<16 + 16449536) | bs<<8 | 50331648
	goto a
aF:
	br = ai + 13
	goto aG
aH:
	bs = aj + 13
	goto aI
ax:
	bv = al + 13
	goto ay
az:
	bx = am + 13
	goto aA
aB:
	by = bw + 13
	goto aC
z:
	bz = -64 - c
	bA = 65535
	bB = 243
	an = base.I32_div_u_s(bz&bA, bB)
	bC = bz - an*bB
	bD = bC & bA
	if bD != 0 {
		goto aJ
	}
	bE = 0 - an
aK:
	if bD != 0 {
		goto aL
	}
	bF = 0
aM:
	ao = bF & 65535
	if 20 <= uint32(ao) {
		goto aN
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(ao)+uint32(_consts[92]))))
	bG = cl
aO:
	e = bG | (bE<<8 + 20480) | 33554432
	goto a
aJ:
	bE = an ^ -1
	goto aK
aL:
	bF = 243 - bC
	goto aM
aN:
	bG = ao + 13
	goto aO
A:
	bH = -10513 - c
	ap = 243
	bI = base.I32_div_u_s(bH, ap)
	aq = bH - bI*ap
	bJ = 0
	bK = bI + base.B2i32(aq != bJ)
	if aq != 0 {
		goto aP
	}
	Q = bJ
aQ:
	if 20 <= uint32(Q) {
		goto aR
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[92]))))
	bL = cm
aS:
	bM = 65535
	bN = 243
	ar = base.I32_div_u_s(bK&bM, bN)
	bO = bK - ar*bN
	bP = bO & bM
	if bP != 0 {
		goto aT
	}
	bQ = 0 - ar
aU:
	if bP != 0 {
		goto aV
	}
	bR = 0
aW:
	as = bR & 65535
	if 20 <= uint32(as) {
		goto aX
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[92]))))
	bS = cn
aY:
	e = bL | (bQ<<16 + 2424832) | bS<<8 | 50331648
	goto a
aP:
	Q = ap - aq
	goto aQ
aR:
	bL = Q + 13
	goto aS
aT:
	bQ = ar ^ -1
	goto aU
aV:
	bR = 243 - bO
	goto aW
aX:
	bS = as + 13
	goto aY
B:
	S = au ^ -1
	goto C
D:
	T = 243 - at
	goto E
F:
	bX = T + 13
	goto G
H:
	U = 243 - av
	goto I
J:
	bY = U + 13
	goto K
L:
	bZ = S + 256
	goto M
N:
	B = 4
	goto O
P:
	switch B - 3 {
	case 0:
		C = b
		goto o
	case 1:
		goto aZ
	default:
		aw = b
	}
a0:
	aC = aw
	aD = aw
	aE = g - B
	goto e
o:
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(e)
	cr = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(cr)
	cs = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cs)
	aw = C + 3
	goto a0
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b0)
	C = b + 1
	goto o
i:
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(e)
	goto R
j:
	cu = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cu)
	b2 = ay + 1
	goto i
Q:
	ct = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(j)+76)) = uint8(ct)
	ay = j + 77
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(az)
	b3 = aB + 1
	goto T
l:
	cw = int32(uint32(az) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cw)
	aB = aA + 1
	goto k
S:
	cv = int32(uint32(az) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cv)
	aA = b + 1
	goto l
}
func Fn18717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aS, d, Y, Z, v, aT, w, p, aU, q, aV, G, aW, H, aX int32
	var aY, aa, aZ, a0, ab, a1, a2, a3, ac, a4, ad, ae, a5, af, a6, a7 int32
	var ag, a8, a9, ba, ah, bb, bc, bd, be, bf, bg, bh, bi, ai, aj, bj int32
	var I, bk, c, bl, J, f, bm, bn, bo, ak, bp, bq, br, bs, bt, al int32
	var bu, K, L, bv, am, x, an, r, ao, bw, y, ap, bx, N, z, O int32
	var aq, ar, as, A, by, at, bz, au, bA, B, av, bB, bC, C, bD, bE int32
	var bF, aw, bG, ax, j, ay, e, bH, az, bI, bJ, bK, aA, aB, bL, bM int32
	var bN, bO, aC, aD, bP, aE, bQ, g, bR, aF, aG, aH, bS, P, bT, bU int32
	var bV, bW, bX, bY, Q, bZ, b0, D, b1, b2, aI, b3, R, b4, b5, aJ int32
	var h, i, b6, o, b7, b8, b9, ca, S, cb, cc, cd, k, aK, ce, cf int32
	var cg, ch, ci, cj, ck, cl, aL, cm, T, cn, aM, aN, aO, s, U, co int32
	var aP, E, cp, F, t, cq, aQ, u, cr, V, cs, W, ct, cu, cv, cw int32
	var cx, X, cy, cz, cA, aR, l int32
	var cB, cC float64
	_, _, _, _, _, _, _, _ = aX, a0, bg, bn, bB, b9, cj, ct
	n = 0
	aS = m.G0
	d = aS - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	Y = d + 12
	Z = 129
	v = d + 284
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if w < n {
		goto s
	}
	p = w >> 5
t:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if aU <= 0 {
		goto u
	}
h:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY
	aa = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if base.B2i32(0 < aa)|base.B2i32(aa == -124) != 0 {
		l = n
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[94]))
	if aZ == 2 {
		goto i
	}
	a0 = 46124840
	ab = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if a1 == ab {
		goto v
	}
w:
	a3 = *(*int32)(unsafe.Add(a, _consts[94]))
	if a3 == 0 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[94]))
	if a4 != 1 {
		ad = ab
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = aT
	goto t
u:
	if w&1|0 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto h
A:
	if base.B2i32(Z < p)|base.B2i32(p <= 0) != 0 {
		H = q
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w&2 != 0 {
		goto B
	}
	G = aV
C:
	if G == q {
		H = q
		goto k
	}
	m.StepsLeft = b - 1
	Fn15544(m, q, G, p)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	H = aW
k:
	m.StepsLeft = b - 1
	aX = Fn15548(m, H, Z, p, v)
	a = m.M
	b = m.StepsLeft
	goto h
y:
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q|0 != 0 {
		goto A
	}
	goto z
B:
	G = l0 + 6
	goto C
c:
	m.G0 = d + 288
	m.StepsLeft = b
	return l
l:
	ah = 46124820
	bb = *(*int32)(unsafe.Add(a, _consts[95]))
	if bb != 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, _consts[95]))
	if bc != 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bd == 0 {
		goto D
	}
E:
	bf = *(*int32)(unsafe.Add(a, _consts[95]))
	if bf != 0 {
		goto d
	}
	bg = 46120644
	bh = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ah
	*(*int32)(unsafe.Add(a, _consts[97])) = bh
	*(*int32)(unsafe.Add(a, _consts[95])) = ah
d:
	bi = *(*int32)(unsafe.Add(a, _consts[98]))
	ai = d + 16
	m.StepsLeft = b - 1
	aj = Fn15723(m, bi, ai)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aj != 0 {
		l = aj
		goto c
	}
	I = 0
	bk = m.G0
	c = bk - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = I
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 11519572
	J = c + 220
	m.StepsLeft = b - 1
	f = Fn15856(m, I, 43763890, J)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bn = Fn15843(m, f, 43763913, f, J)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn18712(m, l0, J)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ak != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn15590(m, c+156)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
H:
	al = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if al < bu {
		o = al
		goto e
	}
	K = c + 156
	L = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+164))
	am = int32(*(*int16)(unsafe.Add(a, uint32(c)+160)))
	if am < L {
		goto I
	}
	x = am >> 5
J:
	an = 16
	r = c + an
	ao = 129
	bw = m.G0
	y = bw - an
	m.G0 = y
	ap = 0
	if base.B2i32(r == ap)|0 == ap {
		goto K
	}
	au = 0
L:
	m.G0 = y + 16
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(au+r))) = uint8(bA)
	B = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if av != 47 {
		goto N
	}
	bG = 58
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bG)
O:
	B = B + 1
	goto M
i:
	a9 = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < a9 {
		l = n
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ba {
		l = n
		goto c
	}
	goto l
P:
	if ad == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = 10208
	*(*int32)(unsafe.Add(a, _consts[100])) = 11933
	m.StepsLeft = b - 1
	ae = Fn15713(m, 10031, 10032, 0, v)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 11934
	a6 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 10034
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	ag = a7
R:
	*(*int32)(unsafe.Add(a, _consts[99])) = ag
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if a8 <= 0 {
		goto l
	}
	l = n
	goto c
v:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(a2)
	goto w
j:
	goto P
x:
	ac = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = ac
	ad = ac
	goto j
a:
	m.StepsLeft = b
	return 0
Q:
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	ag = af
	goto R
D:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(be)
	goto E
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	m.StepsLeft = b - 1
	Fn15600(m, c+156, 1, c+16, -1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	goto H
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if bq <= 0 {
		goto S
	}
	goto G
e:
	m.StepsLeft = b - 1
	Fn15818(m, f)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	b9 = Fn15607(m, c+156)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b8 <= 0 {
		goto T
	}
	S = 0
	if o == S {
		k = S
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	k = S
m:
	m.G0 = c + 224
	if k == 0 {
		l = I
		goto c
	}
	aK = 46124820
	ce = *(*int32)(unsafe.Add(a, _consts[95]))
	if ce != 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, _consts[95]))
	if cf != 0 {
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if cg == 0 {
		goto U
	}
V:
	ci = *(*int32)(unsafe.Add(a, _consts[95]))
	if ci != 0 {
		goto f
	}
	cj = 46120644
	ck = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aK
	*(*int32)(unsafe.Add(a, _consts[97])) = ck
	*(*int32)(unsafe.Add(a, _consts[95])) = aK
f:
	cl = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aL = Fn15723(m, cl, ai)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aL != 0 {
		X = aL
		goto g
	}
	T = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aM < T {
		goto W
	}
	aN = aM >> 5
X:
	aO = 1
	s = aN + aO
	m.StepsLeft = b - 1
	U = Fn15493(m, s<<(uint(aO)%32))
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if U == 0 {
		X = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	aP = d + 8
	E = d + 284
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if F < 0 {
		goto Y
	}
	t = F >> 5
Z:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if cq <= 0 {
		goto aa
	}
n:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	cv = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	Fn15725(m, cv, U, k, E)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < cx {
		X = T
		goto g
	}
	aR = k
ab:
	l = aR
	goto c
I:
	x = bv
	goto J
K:
	bx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if N < 0 {
		goto ac
	}
	z = N >> 5
ad:
	if L < z {
		goto ae
	}
	O = z
af:
	aq = z - O
	if x < aq {
		goto ag
	}
	ar = aq
ah:
	as = 0
	if as <= x {
		goto ai
	}
	A = as
aj:
	if A <= ao {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	m.StepsLeft = b - 1
	bz = Fn15549(m, r, ao, A, y+12)
	a = m.M
	b = m.StepsLeft
	au = bz
	goto L
ac:
	z = bx
	goto ad
ae:
	O = L
	goto af
ag:
	ar = x
	goto ah
ai:
	A = ar
	goto aj
ak:
	by = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if N&2 != 0 {
		goto am
	}
	at = by
an:
	m.StepsLeft = b - 1
	Fn15521(m, O<<1+at, r, A)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	at = c + 162
	goto an
b:
	m.StepsLeft = b - 1
	Fn15818(m, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	o = i
	goto e
ao:
	ax = 0
	j = C
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = c + 220
	m.StepsLeft = b - 1
	e = Fn15831(m, f, ax, ay)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	bI = Fn15833(m, e, az, az, ay)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e == 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aA = bK
ar:
	if aA != 3 {
		goto as
	}
	aB = c + 220
	m.StepsLeft = b - 1
	bL = Fn15833(m, e, 1, 0, aB)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn15833(m, e, 2, 0, aB)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aC = bL
	aD = bN
at:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bP {
		goto o
	}
	aE = c + 220
	m.StepsLeft = b - 1
	cB = Fn18718(m, aC, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cC = Fn18718(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bQ {
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aG = 0
	if g|base.B2i32(aG < aF) == aG {
		goto au
	}
	if aF <= 0 {
		goto av
	}
	if g == 0 {
		h = e
		i = j
		goto b
	}
	aI = j
aw:
	m.StepsLeft = b - 1
	Fn15508(m, g)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	h = e
	i = aI
	goto b
N:
	if av != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bB = Fn15843(m, f, c+16, f, c+220)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	C = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if C < bD {
		o = C
		goto e
	}
	if f == 0 {
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aw = base.B2i32(bE < bF-1)
ay:
	if aw != 0 {
		goto ao
	}
	h = 0
	i = C
	goto b
ax:
	aw = 0
	goto ay
az:
	h = e
	i = R
	goto b
aq:
	aA = 0
	goto ar
as:
	aC = 43763936
	aD = 43763984
	goto at
p:
	if f == 0 {
		goto aA
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aJ = base.B2i32(b4 < b5-1)
aB:
	if aJ != 0 {
		ax = e
		j = R
		goto ap
	}
	goto az
o:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	R = j
	goto p
au:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 7
	h = e
	i = j
	goto b
av:
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = cC
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if j != 0 {
		D = j
		goto q
	}
	m.StepsLeft = b - 1
	aH = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aH != 0 {
		goto aC
	}
	Q = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if Q < bZ {
		aI = Q
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 7
	m.StepsLeft = b - 1
	Fn15508(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	h = e
	i = Q
	goto b
q:
	m.StepsLeft = b - 1
	Fn15753(m, D, g, c+220)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if b2 <= 0 {
		R = D
		goto p
	}
	h = e
	i = D
	goto b
aC:
	m.StepsLeft = b - 1
	P = Fn15746(m, aH, 11935, 0, c+220)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if bU <= 0 {
		D = P
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, g)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	h = e
	i = 0
	goto b
aA:
	aJ = 0
	goto aB
T:
	k = o
	goto m
U:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	ch = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(ch)
	goto V
g:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	m.T0[cz].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aR = X
	goto ab
W:
	aN = cn
	goto X
Y:
	t = cp
	goto Z
aa:
	aQ = 0
	if F&1|base.B2i32(s < aQ) == aQ {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto n
aF:
	if base.B2i32(s < t)|base.B2i32(t <= 0) != 0 {
		W = u
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F&2 != 0 {
		goto aG
	}
	V = cr
aH:
	if V == u {
		W = u
		goto r
	}
	m.StepsLeft = b - 1
	Fn15544(m, u, V, t)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(aP)))
	W = cs
r:
	m.StepsLeft = b - 1
	ct = Fn15548(m, W, s, t, E)
	a = m.M
	b = m.StepsLeft
	goto n
aD:
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	if u|base.B2i32(s == 0) != 0 {
		goto aF
	}
	goto aE
aG:
	V = l0 + 6
	goto aH
}
func Fn18777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, a5, e, a6, a7, a8, al, a9, ba, bb, am, bc, an, ao, bd, ap int32
	var be, aq, ar, w, bf, O, as, at, bg, x, p, bh, q, bi, P, bj int32
	var Q, bk, bl, bm, bn, au, R, bo, y, r, av, bp, aw, z, bq, S int32
	var ax, br, bs, bt, bu, bv, bw, bx, by, T, bz, ay, bA, A, bB, bC int32
	var az, bD, U, bE, bF, bG, aA, s, bH, bI, V, aB, W, aC, bJ, B int32
	var aD, bK, X, C, Y, aE, aF, aG, D, bL, aH, bM, aI, aJ, bN, i int32
	var bO, aK, c, Z, bP, aa, ab, E, bQ, bR, j, bS, aL, bT, bU, ac int32
	var bV, bW, aM, aN, bX, bY, bZ, b0, b1, t, F, b2, b3, aO, b4, f int32
	var ad, k, b5, aP, ae, G, af, b6, b7, b8, u, b9, v, H, ca, aQ int32
	var aR, aS, aT, aU, I, J, aV, K, cb, aW, L, cc, aX, ag, aY, cd int32
	var ce, cf, aZ, g, h, l, cg, ch, ci, ah, ai, a0, cj, ck, a1, cl int32
	var n, cm, d, a2, cn, co, a3, cp, cq, cr, cs, ct, cu, cv, cw, N int32
	var cx, a4, aj, o int32
	_, _, _ = a8, bk, bw
	ak = 0
	a5 = m.G0
	e = a5 - 432
	m.G0 = e
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak < a6 {
		o = ak
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[101]))
	if a7 == 2 {
		goto h
	}
	a8 = 46124912
	al = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if a9 == al {
		goto q
	}
r:
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	if bb == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[101]))
	if bc != 1 {
		an = al
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 432
	m.StepsLeft = b
	return o
j:
	w = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < bf {
		o = w
		goto c
	}
	O = e + 160
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = O
	as = e + 156
	at = 128
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x < 0 {
		goto t
	}
	p = x >> 5
u:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh <= 0 {
		goto v
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bm {
		o = w
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if au < 0 {
		goto w
	}
	R = au >> 5
x:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(R<<1+O))) = uint16(bo)
	y = O
	r = R
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r < 0 {
		goto z
	}
	if r == 0 {
		goto A
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aw = r - 1
	z = bp
B:
	if uint32(z) <= 127 {
		goto C
	}
D:
	S = 0
l:
	if S == 0 {
		goto E
	}
	ax = 46124876
	br = *(*int32)(unsafe.Add(a, _consts[102]))
	if br != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, _consts[102]))
	if bs != 0 {
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bt == 0 {
		goto F
	}
G:
	bv = *(*int32)(unsafe.Add(a, _consts[102]))
	if bv != 0 {
		goto e
	}
	bw = 46120644
	bx = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ax
	*(*int32)(unsafe.Add(a, _consts[103])) = bx
	*(*int32)(unsafe.Add(a, _consts[102])) = ax
e:
	by = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	T = Fn15723(m, by, e+160)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if T == 0 {
		goto H
	}
	if T != 43764220 {
		goto I
	}
	a4 = 0
J:
	aj = a4
m:
	o = aj
	goto c
h:
	ar = *(*int32)(unsafe.Add(a, _consts[105]))
	if ar <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	o = 0
	goto c
K:
	if an == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn15713(m, 10031, 10032, 0, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = 11939
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = 10208
	*(*int32)(unsafe.Add(a, _consts[106])) = 11940
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = be
M:
	*(*int32)(unsafe.Add(a, _consts[105])) = aq
	*(*int32)(unsafe.Add(a, _consts[101])) = 2
	goto j
q:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	ba = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(ba)
	goto r
i:
	goto K
s:
	am = 1
	*(*int32)(unsafe.Add(a, _consts[101])) = am
	an = am
	goto i
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	aq = ap
	goto M
t:
	p = bg
	goto u
v:
	if x&1|0 == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto k
P:
	if base.B2i32(at < p)|base.B2i32(p <= 0) != 0 {
		Q = q
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x&2 != 0 {
		goto Q
	}
	P = bi
R:
	if P == q {
		Q = q
		goto n
	}
	m.StepsLeft = b - 1
	Fn15544(m, q, P, p)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	Q = bj
n:
	m.StepsLeft = b - 1
	bk = Fn15548(m, Q, at, p, l1)
	a = m.M
	b = m.StepsLeft
	goto k
N:
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	if q|0 != 0 {
		goto P
	}
	goto O
Q:
	P = l0 + 6
	goto R
w:
	R = bn
	goto x
z:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		aw = r
		z = av
		goto B
	}
	S = 1
	goto l
A:
	S = 1
	goto l
C:
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(bq)>>(uint(z)%32))&1 != 0 {
		y = y + 2
		r = aw
		goto y
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = w
	goto c
F:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	bu = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(bu)
	goto G
H:
	m.StepsLeft = b - 1
	ay = Fn15856(m, 8689101, 8503538, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn15843(m, ay, 43764208, ay, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bC {
		goto f
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(az) <= 31 {
		goto S
	}
	U = 0
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = base.I32_extend16_s(az)
	if aA < U {
		goto T
	}
	s = aA >> 5
U:
	if uint32(s-124) <= 4294967165 {
		goto V
	}
	V = 0
	aB = 16
	W = e + aB | 5
	aC = 124
	bJ = m.G0
	B = bJ - aB
	m.G0 = B
	aD = 0
	if base.B2i32(W == aD)|0 == aD {
		goto W
	}
	aI = V
X:
	m.G0 = B + 16
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+e+21))) = uint8(aJ)
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ < bN {
		N = U
		goto g
	}
Y:
	i = 0
	bO = m.G0
	aK = 16
	c = bO - aK
	m.G0 = c
	Z = e + aK
	if base.B2i32(A == i)|base.B2i32(Z == i) != 0 {
		d = i
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bP == 0 {
		d = i
		goto b
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = c + 12
	m.StepsLeft = b - 1
	E = Fn15843(m, A, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bR {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn15493(m, 8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if j == 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aL = c + 8
	m.StepsLeft = b - 1
	bT = Fn15845(m, E, 8478847, aL, ab)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ac = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = base.B2i32(bV != ac) & base.B2i32(bW <= ac)
	if aM != 0 {
		goto Z
	}
	aN = ac
aa:
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	bX = Fn15845(m, E, 8733255, aL, ab)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bZ {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bX
ab:
	t = 0
	m.StepsLeft = b - 1
	F = Fn15843(m, E, 8488708, t, c+12)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < b3 {
		goto ac
	}
	aO = 1
	if F == 0 {
		goto ad
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+108))
	f = b4
ae:
	if f <= 0 {
		g = t
		h = f
		l = aO
		goto d
	}
	ad = f << 2
	m.StepsLeft = b - 1
	k = Fn15493(m, ad)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if k == 0 {
		g = t
		h = f
		l = aO
		goto d
	}
	if ad != 0 {
		goto af
	}
ag:
	aP = 0
	ae = t
	G = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	af = Fn15833(m, F, ae, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < b7 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn15493(m, b8+1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	if u == 0 {
		goto aj
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 0 {
		goto p
	}
	if v&1 != 0 {
		goto ak
	}
	aS = af
	aT = u
	aU = v
al:
	if v == 1 {
		goto p
	}
	I = aS
	J = aT
	aV = aU + 2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(K) <= 127 {
		goto an
	}
ao:
	aW = 0
ap:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aW)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	if uint32(L) <= 127 {
		goto aq
	}
ar:
	aX = 0
as:
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(aX)
	ag = 2
	aY = aV - ag
	if ag < aY {
		I = I + 4
		J = J + ag
		aV = aY
		goto am
	}
p:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(cd+ce))) = uint8(cf)
	aZ = ae + 1
	if f != aZ {
		ae = aZ
		G = G + 4
		goto ah
	}
	g = k
	h = f
	l = 1
d:
	m.StepsLeft = b - 1
	Fn15818(m, F)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15818(m, E)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	n = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if n == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n))) = 43764312
	d = n
b:
	m.G0 = c + 16
	m.StepsLeft = b - 1
	a2 = Fn18722(m, l0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if a2 != 0 {
		goto av
	}
	if d == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
f:
	N = 0
g:
	m.StepsLeft = b - 1
	Fn15818(m, A)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aj = N
	goto m
S:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bD)
	goto Y
T:
	s = bG
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bH)
	m.StepsLeft = b - 1
	Fn15818(m, A)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = U
	goto m
W:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if X < 0 {
		goto aw
	}
	C = X >> 5
ax:
	if V < C {
		goto ay
	}
	Y = C
az:
	aE = C - Y
	if s < aE {
		goto aA
	}
	aF = aE
aB:
	aG = 0
	if aG <= s {
		goto aC
	}
	D = aG
aD:
	if D <= aC {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	m.StepsLeft = b - 1
	bM = Fn15549(m, W, aC, D, B+12)
	a = m.M
	b = m.StepsLeft
	aI = bM
	goto X
aw:
	C = bK
	goto ax
ay:
	Y = V
	goto az
aA:
	aF = s
	goto aB
aC:
	D = aF
	goto aD
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X&2 != 0 {
		goto aG
	}
	aH = bL
aH:
	m.StepsLeft = b - 1
	Fn15521(m, Y<<1+aH, W, D)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	aH = l0 + 6
	goto aH
Z:
	aN = bT
	goto aa
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	if aM != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = i
	goto b
ac:
	g = t
	h = 0
	l = 1
	goto d
ad:
	f = 0
	goto ae
af:
	base.MemoryFill(m, k, int32(0), ad)
	goto ag
ai:
	g = k
	h = f
	l = aP
	goto d
aj:
	g = k
	h = f
	l = aP
	goto d
ak:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if uint32(H) <= 127 {
		goto aI
	}
aJ:
	aQ = 0
aK:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aQ)
	aR = 1
	aS = af + 2
	aT = u + aR
	aU = v - aR
	goto al
aI:
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(ca)>>(uint(H)%32))&1 != 0 {
		aQ = H
		goto aK
	}
	goto aJ
an:
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(cb)>>(uint(K)%32))&1 != 0 {
		aW = K
		goto ap
	}
	goto ao
aq:
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(cc)>>(uint(L)%32))&1 != 0 {
		aX = L
		goto as
	}
	goto ar
at:
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ah = 0
	if g == ah {
		d = ah
		goto b
	}
	if 0 < h {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	Fn15495(m, g)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ah
	goto b
aL:
	ai = g
	a0 = h
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn15495(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a1 = a0 - 1
	if a1 != 0 {
		ai = ai + 4
		a0 = a1
		goto aN
	}
	goto aM
au:
	d = 0
	goto b
av:
	co = *(*int32)(unsafe.Add(a, _consts[104]))
	if d != 0 {
		goto aO
	}
	a3 = 43764220
aP:
	m.StepsLeft = b - 1
	Fn15725(m, co, a2, a3, l1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if d == 0 {
		N = d
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cq <= 0 {
		N = d
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto f
aO:
	a3 = d
	goto aP
I:
	a4 = T
	goto J
}
func Fn19176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bg, c, bh, O, bi, bj, bk, bl, P, bm, i, bn, bo, bp, au int32
	var q, bq, br, bs, bt, bu, bv, Q, bw, j, bx, by, av, r, bz, bA int32
	var bB, bC, bD, bE, R, bF, k, bG, bH, aw, s, bI, bJ, bK, bL, bM int32
	var bN, S, bO, bP, bQ, l, bR, bS, ax, t, bT, bU, bV, bW, bX, bY int32
	var T, bZ, b0, b1, d, b2, b3, ay, u, b4, b5, b6, b7, b8, b9, U int32
	var ca, cb, cc, e, cd, ce, az, v, cf, cg, ch, ci, cj, ck, V, cl int32
	var cm, cn, f, co, cp, aA, w, cq, cr, cs, ct, cu, cv, W, cw, cx int32
	var cy, n, cz, cA, aB, x, cB, cC, cD, cE, cF, cG, X, cH, cI, cJ int32
	var g, cK, cL, aC, y, cM, cN, cO, cP, cQ, cR, Y, cS, cT, cU, o int32
	var cV, cW, aD, z, cX, cY, cZ, c0, c1, c2, Z, c3, c4, c5, c6, aa int32
	var c7, c8, c9, p, da, db, aE, A, dc, dd, de, df, dg, dh, ab, di int32
	var dj, dk, dl, ac, dm, dn, do, dp, ad, dq, dr, ds, dt, ae, du, dv int32
	var B, h, dw, af, aF, dx, dy, ag, dz, dA, dB, aG, dC, dD, aH, dE int32
	var dF, dG, ah, dH, dI, dJ, dK, dL, aI int32
	var dM, dN, aJ, dO, dP, dQ, aK, dR, dS, dT, aL, dU, dV, dW, aM, dX int64
	var dY, dZ, aN, d0, d1, d2, aO, d3, d4, d5, aP, d6, d7, d8, aQ, d9 int64
	var ea, eb, aR, ec, ed, ee, aS, ef, eg, eh, aT, ei int64
	var C, aU, aV, ai, D, aW, aX, aj, E, aY, aZ, ak, F, a0, a1, al float64
	var G, a2, a3, am, H, a4, a5, an, I, a6, a7, ao, J, a8, a9, ap float64
	var K, ba, bb, aq, L, bc, bd, ar, N, be, bf, as float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bq, bz, bI, bT, b4, cf, cq, cB, cM, cX, c4, dc
	at = 0
	bg = m.G0
	c = bg - 16
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bh <= at {
		goto K
	}
	aI = at
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return aI
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	switch l0 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	case 14:
		goto aa
	case 15:
		goto ab
	case 16:
		goto ac
	case 17:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
b:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = dL
	goto L
aa:
	m.StepsLeft = b - 1
	ah = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if ah != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, ah, l2)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	ae = Fn15493(m, 648)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if ae != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, ae, l2)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	ad = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if ad != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, ad, l2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	ac = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if ac != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, ac, l2)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
W:
	m.StepsLeft = b - 1
	ab = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if ab != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, ab, l2)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	aa = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if aa != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, aa, l2)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
U:
	m.StepsLeft = b - 1
	Z = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if Z != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, Z, l2)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Y = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if Y != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, Y, l2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
ab:
	m.StepsLeft = b - 1
	X = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if X != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, X, l2)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	W = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if W != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, W, l2)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	V = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if V != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, V, l2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = b - 1
	U = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if U != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, U, l2)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ac:
	m.StepsLeft = b - 1
	T = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if T != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, T, l2)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
Q:
	m.StepsLeft = b - 1
	S = Fn15493(m, 616)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if S != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, S, l2)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	R = Fn15493(m, 648)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if R != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, R, l2)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Q = Fn15493(m, 648)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if Q != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, Q, l2)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
N:
	m.StepsLeft = b - 1
	P = Fn15493(m, 648)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if P != 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, P, l2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	O = Fn15493(m, 648)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if O != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn17457(m, c+12, O, l2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
aM:
	m.StepsLeft = b - 1
	bj = Fn19257(m, O, l1, l2)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aN
aK:
	m.StepsLeft = b - 1
	i = Fn19257(m, P, l1, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 43767180
	m.StepsLeft = b - 1
	Fn18957(m, l2)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = m.G0
	au = 16
	q = bp - au
	m.G0 = q
	m.StepsLeft = b - 1
	bq = Fn23514(m, q)
	a = m.M
	b = m.StepsLeft
	dM = *(*int64)(unsafe.Add(a, uint32(q)))
	dN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + au
	aJ = 1000
	dO = base.I64_div_s(dN, aJ)
	C = base.F64_convert_i64_s(dM*aJ + dO)
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br <= 0 {
		goto aO
	}
z:
	goto aL
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto z
aO:
	aU = float64(1.838821689216e+17)
	if base.F64_gt(C, aU) != 0 {
		goto aP
	}
	aV = float64(-1.84303902528e+17)
	if base.F64_lt(C, aV) != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	bu = Fn15569(m, C)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		ai = C
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(i)+232)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16777217
	base.MemoryFill(m, i+8, int32(0), int32(216))
	goto z
aP:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	if bs != 0 {
		ai = aU
		goto d
	}
	goto c
aQ:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	if bt != 0 {
		ai = aV
		goto d
	}
	goto c
aI:
	m.StepsLeft = b - 1
	j = Fn19257(m, Q, l1, l2)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 43767468
	by = m.G0
	av = 16
	r = by - av
	m.G0 = r
	m.StepsLeft = b - 1
	bz = Fn23514(m, r)
	a = m.M
	b = m.StepsLeft
	dP = *(*int64)(unsafe.Add(a, uint32(r)))
	dQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + av
	aK = 1000
	dR = base.I64_div_s(dQ, aK)
	D = base.F64_convert_i64_s(dP*aK + dR)
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA <= 0 {
		goto aR
	}
A:
	goto aJ
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto A
aR:
	aW = float64(1.838821689216e+17)
	if base.F64_gt(D, aW) != 0 {
		goto aS
	}
	aX = float64(-1.84303902528e+17)
	if base.F64_lt(D, aX) != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	bD = Fn15569(m, D)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		aj = D
		goto f
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(j)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16777217
	base.MemoryFill(m, j+8, int32(0), int32(216))
	goto A
aS:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+240)))
	if bB != 0 {
		aj = aW
		goto f
	}
	goto e
aT:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+240)))
	if bC != 0 {
		aj = aX
		goto f
	}
	goto e
aG:
	m.StepsLeft = b - 1
	k = Fn19257(m, R, l1, l2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 43767756
	bH = m.G0
	aw = 16
	s = bH - aw
	m.G0 = s
	m.StepsLeft = b - 1
	bI = Fn23514(m, s)
	a = m.M
	b = m.StepsLeft
	dS = *(*int64)(unsafe.Add(a, uint32(s)))
	dT = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + aw
	aL = 1000
	dU = base.I64_div_s(dT, aL)
	E = base.F64_convert_i64_s(dS*aL + dU)
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ <= 0 {
		goto aU
	}
B:
	goto aH
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto B
aU:
	aY = float64(1.838821689216e+17)
	if base.F64_gt(E, aY) != 0 {
		goto aV
	}
	aZ = float64(-1.84303902528e+17)
	if base.F64_lt(E, aZ) != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	bM = Fn15569(m, E)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		ak = E
		goto h
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(k)+232)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16777217
	base.MemoryFill(m, k+8, int32(0), int32(216))
	goto B
aV:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+240)))
	if bK != 0 {
		ak = aY
		goto h
	}
	goto g
aW:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+240)))
	if bL != 0 {
		ak = aZ
		goto h
	}
	goto g
aE:
	m.StepsLeft = b - 1
	bP = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn19182(m, S, bP, l1, l2)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 43768044
	bS = m.G0
	ax = 16
	t = bS - ax
	m.G0 = t
	m.StepsLeft = b - 1
	bT = Fn23514(m, t)
	a = m.M
	b = m.StepsLeft
	dV = *(*int64)(unsafe.Add(a, uint32(t)))
	dW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + ax
	aM = 1000
	dX = base.I64_div_s(dW, aM)
	F = base.F64_convert_i64_s(dV*aM + dX)
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bU <= 0 {
		goto aX
	}
C:
	goto aF
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto C
aX:
	a0 = float64(1.838821689216e+17)
	if base.F64_gt(F, a0) != 0 {
		goto aY
	}
	a1 = float64(-1.84303902528e+17)
	if base.F64_lt(F, a1) != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn15569(m, F)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		al = F
		goto j
	}
	goto i
j:
	*(*float64)(unsafe.Add(a, uint32(l)+232)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16777217
	base.MemoryFill(m, l+8, int32(0), int32(216))
	goto C
aY:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+240)))
	if bV != 0 {
		al = a0
		goto j
	}
	goto i
aZ:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+240)))
	if bW != 0 {
		al = a1
		goto j
	}
	goto i
aC:
	m.StepsLeft = b - 1
	b0 = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn19182(m, T, b0, l1, l2)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 43769008
	b3 = m.G0
	ay = 16
	u = b3 - ay
	m.G0 = u
	m.StepsLeft = b - 1
	b4 = Fn23514(m, u)
	a = m.M
	b = m.StepsLeft
	dY = *(*int64)(unsafe.Add(a, uint32(u)))
	dZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + ay
	aN = 1000
	d0 = base.I64_div_s(dZ, aN)
	G = base.F64_convert_i64_s(dY*aN + d0)
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 <= 0 {
		goto a0
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 43769884
	goto aD
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto D
a0:
	a2 = float64(1.838821689216e+17)
	if base.F64_gt(G, a2) != 0 {
		goto a1
	}
	a3 = float64(-1.84303902528e+17)
	if base.F64_lt(G, a3) != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	b8 = Fn15569(m, G)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		am = G
		goto l
	}
	goto k
l:
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16777217
	base.MemoryFill(m, d+8, int32(0), int32(216))
	goto D
a1:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	if b6 != 0 {
		am = a2
		goto l
	}
	goto k
a2:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	if b7 != 0 {
		am = a3
		goto l
	}
	goto k
aA:
	m.StepsLeft = b - 1
	cb = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn19182(m, U, cb, l1, l2)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 43769008
	ce = m.G0
	az = 16
	v = ce - az
	m.G0 = v
	m.StepsLeft = b - 1
	cf = Fn23514(m, v)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	d2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	m.G0 = v + az
	aO = 1000
	d3 = base.I64_div_s(d2, aO)
	H = base.F64_convert_i64_s(d1*aO + d3)
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg <= 0 {
		goto a3
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = 43769640
	goto aB
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto E
a3:
	a4 = float64(1.838821689216e+17)
	if base.F64_gt(H, a4) != 0 {
		goto a4
	}
	a5 = float64(-1.84303902528e+17)
	if base.F64_lt(H, a5) != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	cj = Fn15569(m, H)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		an = H
		goto n
	}
	goto m
n:
	*(*float64)(unsafe.Add(a, uint32(e)+232)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16777217
	base.MemoryFill(m, e+8, int32(0), int32(216))
	goto E
a4:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if ch != 0 {
		an = a4
		goto n
	}
	goto m
a5:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if ci != 0 {
		an = a5
		goto n
	}
	goto m
ay:
	m.StepsLeft = b - 1
	cm = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn19182(m, V, cm, l1, l2)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 43769008
	cp = m.G0
	aA = 16
	w = cp - aA
	m.G0 = w
	m.StepsLeft = b - 1
	cq = Fn23514(m, w)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int64)(unsafe.Add(a, uint32(w)))
	d5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	m.G0 = w + aA
	aP = 1000
	d6 = base.I64_div_s(d5, aP)
	I = base.F64_convert_i64_s(d4*aP + d6)
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr <= 0 {
		goto a6
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = 43771884
	goto az
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto F
a6:
	a6 = float64(1.838821689216e+17)
	if base.F64_gt(I, a6) != 0 {
		goto a7
	}
	a7 = float64(-1.84303902528e+17)
	if base.F64_lt(I, a7) != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	cu = Fn15569(m, I)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		ao = I
		goto p
	}
	goto o
p:
	*(*float64)(unsafe.Add(a, uint32(f)+232)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16777217
	base.MemoryFill(m, f+8, int32(0), int32(216))
	goto F
a7:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	if cs != 0 {
		ao = a6
		goto p
	}
	goto o
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	if ct != 0 {
		ao = a7
		goto p
	}
	goto o
aw:
	m.StepsLeft = b - 1
	cx = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn19182(m, W, cx, l1, l2)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 43769008
	cA = m.G0
	aB = 16
	x = cA - aB
	m.G0 = x
	m.StepsLeft = b - 1
	cB = Fn23514(m, x)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int64)(unsafe.Add(a, uint32(x)))
	d8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + aB
	aQ = 1000
	d9 = base.I64_div_s(d8, aQ)
	J = base.F64_convert_i64_s(d7*aQ + d9)
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cC <= 0 {
		goto a9
	}
G:
	goto ax
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto G
a9:
	a8 = float64(1.838821689216e+17)
	if base.F64_gt(J, a8) != 0 {
		goto ba
	}
	a9 = float64(-1.84303902528e+17)
	if base.F64_lt(J, a9) != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	cF = Fn15569(m, J)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		ap = J
		goto r
	}
	goto q
r:
	*(*float64)(unsafe.Add(a, uint32(n)+232)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16777217
	base.MemoryFill(m, n+8, int32(0), int32(216))
	goto G
ba:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+240)))
	if cD != 0 {
		ap = a8
		goto r
	}
	goto q
bb:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+240)))
	if cE != 0 {
		ap = a9
		goto r
	}
	goto q
au:
	m.StepsLeft = b - 1
	cI = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn19182(m, X, cI, l1, l2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 43769008
	cL = m.G0
	aC = 16
	y = cL - aC
	m.G0 = y
	m.StepsLeft = b - 1
	cM = Fn23514(m, y)
	a = m.M
	b = m.StepsLeft
	ea = *(*int64)(unsafe.Add(a, uint32(y)))
	eb = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + aC
	aR = 1000
	ec = base.I64_div_s(eb, aR)
	K = base.F64_convert_i64_s(ea*aR + ec)
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cN <= 0 {
		goto bc
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = 43770128
	goto av
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto H
bc:
	ba = float64(1.838821689216e+17)
	if base.F64_gt(K, ba) != 0 {
		goto bd
	}
	bb = float64(-1.84303902528e+17)
	if base.F64_lt(K, bb) != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	cQ = Fn15569(m, K)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		aq = K
		goto t
	}
	goto s
t:
	*(*float64)(unsafe.Add(a, uint32(g)+232)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16777217
	base.MemoryFill(m, g+8, int32(0), int32(216))
	goto H
bd:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if cO != 0 {
		aq = ba
		goto t
	}
	goto s
be:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if cP != 0 {
		aq = bb
		goto t
	}
	goto s
as:
	m.StepsLeft = b - 1
	cT = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn19182(m, Y, cT, l1, l2)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 43772348
	cW = m.G0
	aD = 16
	z = cW - aD
	m.G0 = z
	m.StepsLeft = b - 1
	cX = Fn23514(m, z)
	a = m.M
	b = m.StepsLeft
	ed = *(*int64)(unsafe.Add(a, uint32(z)))
	ee = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aD
	aS = 1000
	ef = base.I64_div_s(ee, aS)
	L = base.F64_convert_i64_s(ed*aS + ef)
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cY <= 0 {
		goto bf
	}
I:
	goto at
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto I
bf:
	bc = float64(1.838821689216e+17)
	if base.F64_gt(L, bc) != 0 {
		goto bg
	}
	bd = float64(-1.84303902528e+17)
	if base.F64_lt(L, bd) != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	c1 = Fn15569(m, L)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		ar = L
		goto v
	}
	goto u
v:
	*(*float64)(unsafe.Add(a, uint32(o)+232)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16777217
	base.MemoryFill(m, o+8, int32(0), int32(216))
	goto I
bg:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+240)))
	if cZ != 0 {
		ar = bc
		goto v
	}
	goto u
bh:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+240)))
	if c0 != 0 {
		ar = bd
		goto v
	}
	goto u
aq:
	m.StepsLeft = b - 1
	c4 = Fn19082(m, Z, l1, l2)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ar
ao:
	m.StepsLeft = b - 1
	c8 = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn19182(m, aa, c8, l1, l2)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 43775196
	db = m.G0
	aE = 16
	A = db - aE
	m.G0 = A
	m.StepsLeft = b - 1
	dc = Fn23514(m, A)
	a = m.M
	b = m.StepsLeft
	eg = *(*int64)(unsafe.Add(a, uint32(A)))
	eh = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + aE
	aT = 1000
	ei = base.I64_div_s(eh, aT)
	N = base.F64_convert_i64_s(eg*aT + ei)
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dd <= 0 {
		goto bi
	}
J:
	goto ap
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto J
bi:
	be = float64(1.838821689216e+17)
	if base.F64_gt(N, be) != 0 {
		goto bj
	}
	bf = float64(-1.84303902528e+17)
	if base.F64_lt(N, bf) != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	dg = Fn15569(m, N)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		as = N
		goto x
	}
	goto w
x:
	*(*float64)(unsafe.Add(a, uint32(p)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16777217
	base.MemoryFill(m, p+8, int32(0), int32(216))
	goto J
bj:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(p)+240)))
	if de != 0 {
		as = be
		goto x
	}
	goto w
bk:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(p)+240)))
	if df != 0 {
		as = bf
		goto x
	}
	goto w
am:
	m.StepsLeft = b - 1
	dj = Fn19126(m, ab, l1, l2)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = 43776524
	goto an
ak:
	m.StepsLeft = b - 1
	dn = Fn19126(m, ac, l1, l2)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = 43776800
	goto al
ai:
	m.StepsLeft = b - 1
	dr = Fn19126(m, ad, l1, l2)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = 43777036
	goto aj
ag:
	dv = m.G0
	B = dv - 16
	m.G0 = B
	m.StepsLeft = b - 1
	h = Fn19257(m, ae, l1, l2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 43766764
	af = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	aF = B + 12
	m.StepsLeft = b - 1
	dx = Fn15964(m, l1, 8415476, af, af, aF)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = b - 1
	dz = Fn15964(m, l1, 8638112, ag, ag, aF)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dx != ag-dz {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 0 < dB {
		goto y
	}
	aG = 2
	dC = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if dC == aG {
		goto y
	}
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = aG
y:
	aH = 4
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+260)))
	if aH != dE {
		goto bl
	}
bm:
	m.G0 = B + 16
	goto ah
bl:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(h)+260)) = uint8(aH)
	goto bm
ae:
	m.StepsLeft = b - 1
	dI = Fn19082(m, ah, l1, l2)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = 43777364
	goto af
}
func Fn19344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, c, aO, p, aP, af, aQ, aR, O, aS, h, P, C, ag, ah int32
	var D, ai, E, aj, F, ak, G, e, al, am, an, ao, ap, j, aq, d int32
	var i, v, w, H, x, aT, aU, ar, Q, aV, as, at, au, av, R, S int32
	var aw, ax, T, I, f, ay, az, aW, aA, U, aB, y, aC, aD, J, V int32
	var K, q, r, W, s, X, Y, Z, aX, aE, aF, k, n, t, aG, aH int32
	var aY, L, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, aI, aa, aJ, aK, z, l, bf, aL, A, ab, ac, N, u int32
	var aM, bg, ad, bh, bi, bj, ae, bk, B int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce int64
	o = 0
	aN = m.G0
	c = aN - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < aO {
		B = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn15493(m, 140)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	if p != 0 {
		goto p
	}
	ae = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < bk {
		B = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	B = ae
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43785916
	*(*int32)(unsafe.Add(a, uint32(p))) = 43785880
	af = 0
	base.MemoryFill(m, p+72, af, int32(65))
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af < aQ {
		goto q
	}
	h = p
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if P == 0 {
		ad = o
		goto i
	}
	C = 8
	ag = P + C
	ah = 120
	D = h + ah
	ai = 104
	E = h + ai
	aj = 88
	F = h + aj
	ak = 72
	G = h + ak
	e = h + C
	al = 4
	am = P + al
	an = c + ah
	ao = c + ai
	ap = c + aj
	j = c + C
	aq = c + ak
	d = c + al
	i = o
	v = o
	w = 2147483647
	H = -1
	x = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(am+i<<2)))
	if aU != 0 {
		goto f
	}
u:
	if i == 51 {
		u = x
		goto g
	}
	ar = i - 51
	Q = ag + i<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aV != 0 {
		goto f
	}
	as = ar + 1
	if as != 0 {
		ar = as
		Q = Q + 4
		goto v
	}
	u = x
g:
	aM = 0
	if base.B2i32(l5 == aM)|base.B2i32(u == aM) != 0 {
		ad = u
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bg
	ad = u
i:
	if h != 0 {
		goto w
	}
j:
	B = ad
	goto b
q:
	m.StepsLeft = b - 1
	Fn15508(m, p)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	O = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O < aS {
		B = O
		goto b
	}
	h = O
	goto r
f:
	if v != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(am+i<<2)))
	if au != 0 {
		T = i
		I = au
		goto k
	}
y:
	av = i + 1
	if av == 52 {
		goto l
	}
	R = av
	S = ag + i<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if aw == 0 {
		goto A
	}
	T = R
	I = aw
k:
	f = *(*int32)(unsafe.Add(a, uint32(I)+68))
	bl = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(f)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+76))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(G))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+92))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+84))
	*(*int64)(unsafe.Add(a, uint32(F))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(f)+100))
	*(*int64)(unsafe.Add(a, uint32(E))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(f)+108))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(f)+116))
	*(*int64)(unsafe.Add(a, uint32(D))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(f)+124))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bA
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	*(*uint8)(unsafe.Add(a, uint32(h)+136)) = uint8(ay)
	aA = ay
	U = T
	aB = I
B:
	bB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43785916
	*(*int32)(unsafe.Add(a, uint32(c))) = 43785880
	bJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(an))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = bQ
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(aA)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	if y == 0 {
		goto m
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	bS = *(*int64)(unsafe.Add(a, uint32(y)+72))
	aC = 80
	bT = *(*int64)(unsafe.Add(a, uint32(c+aC)))
	bU = *(*int64)(unsafe.Add(a, uint32(y+aC)))
	if bR^bS|(bT^bU) != 0 {
		goto m
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	bW = *(*int64)(unsafe.Add(a, uint32(y)+88))
	aD = 96
	bX = *(*int64)(unsafe.Add(a, uint32(c+aD)))
	bY = *(*int64)(unsafe.Add(a, uint32(y+aD)))
	if bV^bW|(bX^bY) == 0 {
		ab = w
		ac = H
		N = x
		goto n
	}
m:
	J = 0
	V = J
	K = j
	q = J
	r = J
	W = l1 + C
	s = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(1) << (uint(V) % 32)
	if X&l2 != 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if aX == 0 {
		k = q
		n = r
		t = s
		goto c
	}
E:
	k = q + 65536
	n = r
	t = int32(int64(s) | int64(X))
c:
	aG = 4
	aH = V + 1
	if aH != 16 {
		V = aH
		K = K + aG
		q = k
		r = n
		W = W + aG
		s = t
		goto C
	}
	if (base.B2i32(k != w)|base.B2i32(n <= H))&base.B2i32(w <= k) != 0 {
		ab = w
		ac = H
		N = x
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	L = c + 140
	if L != 0 {
		goto F
	}
G:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if aZ != 0 {
		g = 0
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	if a0 != 0 {
		g = 1
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	if a1 != 0 {
		g = 2
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	if a2 != 0 {
		g = 3
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if a3 != 0 {
		g = 4
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	if a4 != 0 {
		g = 5
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	if a5 != 0 {
		g = 6
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	if a6 != 0 {
		g = 7
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if a7 != 0 {
		g = 8
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+125)))
	if a8 != 0 {
		g = 9
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+126)))
	if a9 != 0 {
		g = 10
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+127)))
	if ba != 0 {
		g = 11
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if bb != 0 {
		g = 12
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if bc != 0 {
		g = 13
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+130)))
	if bd != 0 {
		g = 14
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+131)))
	if be == 0 {
		goto H
	}
	g = 15
a:
	aI = c + 104
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g+aI))))
	if uint32(aa-65) < 26 {
		goto I
	}
	if 25 < uint32(aa-97) {
		goto J
	}
	aJ = -280
K:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+aY+aa&65535<<2)))
	if aK != 0 {
		goto L
	}
M:
	A = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = n
	if k == 0 {
		u = A
		goto g
	}
	ab = k
	ac = n
	N = A
n:
	if U < 52 {
		i = U
		v = aB
		w = ab
		H = ac
		x = N
		goto s
	}
	u = N
	goto g
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if aT == 0 {
		goto u
	}
	goto f
l:
	az = 0
	base.MemoryFill(m, e, az, int32(128))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+136)))
	aA = aW
	U = 52
	aB = az
	goto B
x:
	at = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if at == 0 {
		goto y
	}
	T = i
	I = at
	goto k
A:
	ax = R + 1
	if ax != 52 {
		R = ax
		S = S + 4
		goto z
	}
	goto l
N:
	aE = Y - Z
	aF = aE >> 31
	k = q + (aE ^ aF - aF)
	n = r
	t = s
	goto c
D:
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if Y == Z {
		k = q
		n = r
		t = s
		goto c
	}
	if Y == 0 {
		goto E
	}
	if Z != 0 {
		goto N
	}
	k = q + 4096
	n = int32(int64(r) | int64(X))
	t = s
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto G
H:
	A = 0
	goto h
I:
	aJ = -256
	goto K
J:
	A = 0
	goto h
L:
	z = aK
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if L != 0 {
		goto P
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l)+100))
	b8 = *(*int64)(unsafe.Add(a, uint32(aI)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l+108)))
	ca = *(*int64)(unsafe.Add(a, uint32(c+112)))
	if b7^b8|(b9^ca) != 0 {
		goto d
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l)+116))
	cc = *(*int64)(unsafe.Add(a, uint32(d)+116))
	cd = *(*int64)(unsafe.Add(a, uint32(l+124)))
	ce = *(*int64)(unsafe.Add(a, uint32(c+128)))
	if base.B2i32(cb^cc|(cd^ce) == 0) == 0 {
		goto d
	}
o:
	A = z + 72
	goto h
d:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+140))
	if aL != 0 {
		z = aL
		goto O
	}
	goto M
P:
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+68))
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+68))
	b1 = *(*int64)(unsafe.Add(a, uint32(l+76)))
	b2 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if bZ^b0|(b1^b2) != 0 {
		goto d
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+84))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+84))
	b5 = *(*int64)(unsafe.Add(a, uint32(l+92)))
	b6 = *(*int64)(unsafe.Add(a, uint32(c+96)))
	if base.B2i32(b3^b4|(b5^b6) == 0) == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+136)))
	if bf == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	goto o
w:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto e
	}
	goto j
	goto j
}
func Fn20368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, e, A, B, C, D, E, F, l, f, G int32
	var H, I, J, K, n, o, L, N, p, q, d, r, s, t, u, O int32
	var v, w, x, P, y, z, c int32
	b = 0
	g = 92
	if base.B2i32(base.B2i32(l4&1 == b)|(base.B2i32(l0 == g)|base.B2i32(l0 == 39)|(base.B2i32(l0 == 34)|base.B2i32(uint32(g) < uint32(l0-33)))) == b)|(base.B2i32(base.B2i32(l4&2 == b)|base.B2i32(25 < uint32(l0&-33-65)) == b)|base.B2i32(base.B2i32(l4&4 == b)|base.B2i32(9 < uint32(l0-48)) == b)) == b {
		goto j
	}
	return l0 + 65248
k:
	return l0 - 65248
j:
	h = 0
	if base.B2i32(l4&8 == h)|base.B2i32(l0 != 32) == h {
		goto l
	}
	if l4&48 == 0 {
		goto b
	}
	i = l0 - 65377
	j = base.B2i32(62 < uint32(i))
	k = 65552
	if j|base.B2i32(l4&k != k) == 0 {
		goto m
	}
	l = 65568
	if j|base.B2i32(l4&l != l) == 0 {
		goto n
	}
	n = base.B2i32(62 < uint32(i))
	o = 0
	if n|base.B2i32(l4&16 == o) == o {
		goto o
	}
	if n|base.B2i32(l4&32 == 0) != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))))
	return N | 12288
l:
	return 12288
b:
	if l4&64 == 0 {
		goto c
	}
	if l0 != 34 {
		goto p
	}
	return 8221
m:
	e = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto d
	}
	if l1 == 65438 {
		goto q
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(D)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))))
		return E + 12290
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))))
	return F | 12288
q:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) == 0 {
		goto r
	}
	if e != 19 {
		goto d
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	return 12532
r:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))))
	return B + 12289
n:
	f = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto e
	}
	if l1 == 65438 {
		goto s
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
		J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
		return J + 12290
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
	return K | 12288
s:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
	return H + 12289
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))))
	return L | 12288
a:
	return c
t:
	c = 34
	goto a
f:
	return 126
g:
	return 65507
c:
	if l4&3840 == 0 {
		goto h
	}
	q = l4 & 256
	d = 0
	if base.B2i32(base.B2i32(q == d)|(base.B2i32(l0 == 65340)|base.B2i32(l0 == 65287)|(base.B2i32(l0 == 65282)|base.B2i32(92 < uint32(l0-65281)))) == d)|(base.B2i32(base.B2i32(l4&512 == d)|base.B2i32(25 < uint32(l0-65345))&base.B2i32(26 <= uint32(l0-65313)) == d)|base.B2i32(base.B2i32(l4&1024 == d)|base.B2i32(9 < uint32(l0-65296)) == d)) != 0 {
		goto k
	}
	r = 0
	if base.B2i32(l4&2048 == r)|base.B2i32(l0 != 12288) == r {
		goto u
	}
	if base.B2i32(q == 0)|base.B2i32(l0 != 8722) != 0 {
		goto h
	}
	return 45
p:
	if l0 == 8254 {
		goto g
	}
	p = 65509
	if l0 == 92 {
		c = p
		goto a
	}
	if l0 == 126 {
		goto g
	}
	if l0 == 165 {
		c = p
		goto a
	}
	if l0 != 39 {
		goto c
	}
	return 8217
h:
	if l4&12288 == 0 {
		goto v
	}
	s = 0
	if base.B2i32(l4&4096 == s)|base.B2i32(83 < uint32(l0-12449)) == s {
		goto w
	}
	v = 0
	if base.B2i32(l4&8192 == v)|base.B2i32(82 < uint32(l0-12353)) == v {
		goto x
	}
	switch l0 - 12289 {
	case 0:
		c = 65380
		goto a
	case 1:
		goto y
	default:
	}
	switch l0 - 12300 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	switch l0 - 12443 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch l0 - 12539 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
v:
	if l4&32896 == 0 {
		goto i
	}
	y = 0
	if base.B2i32(l4&128 == y)|base.B2i32(1 < uint32(l0-12445))&base.B2i32(83 <= uint32(l0-12353)) == y {
		goto F
	}
	if base.B2i32(l4&32768 == 0)|base.B2i32(1 < uint32(l0-12541))&base.B2i32(83 <= uint32(l0-12449)) != 0 {
		goto i
	}
	return l0 - 96
u:
	return 32
w:
	t = l0 << 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))))
	if u != 0 {
		goto G
	}
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[116]))))
	return O | 65280
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u | 65280
	goto H
x:
	w = l0 << 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[117]))))
	if x != 0 {
		goto I
	}
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[118]))))
	return P | 65280
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x | 65280
	goto J
D:
	return 65381
E:
	return 65392
C:
	return 65439
B:
	return 65438
A:
	return 65379
z:
	return 65378
y:
	return 65377
i:
	if l4&16384 == 0 {
		goto K
	}
	z = 92
	switch l0 - 65507 {
	case 0:
		goto f
	case 1:
		goto L
	case 2:
		c = z
		goto a
	default:
	}
	if l0 == 8254 {
		goto f
	}
	if l0 == 65340 {
		c = z
		goto a
	}
L:
	switch l0&-2 - 8216 {
	case 0:
		c = 39
		goto a
	default:
	case 4:
		goto t
	}
K:
	return l0
F:
	return l0 + 96
}
func Fn20435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var y, c, z, A, B, C, k, f, a, l, D, h, o, E, F, G int32
	var p, q, r, H, e, g, i, I, J, K, L, N, O, P, s, Q int32
	var R, t, S, T, U, u, V, v, W, X, w, Y, Z, aa, ab, j int32
	var ac, ad, n, ae, af, ag, x, ah, ai, aj int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	m.StepsLeft = d - 1
	B = Fn20312(m, l2, c+12, c+8, l1)
	b = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	k = l0
	f = l1 + 1
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if f != 1 {
		goto g
	}
	if l3 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ae == 0 {
		goto d
	}
	m.StepsLeft = d - 1
	af = Fn20312(m, l2, c+12, c+8, 2)
	b = m.M
	d = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ah = 32126
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(ah)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x + 2
d:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = ai
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aj
c:
	m.G0 = c + 16
	m.StepsLeft = d
	return
b:
	m.StepsLeft = d
	return
g:
	a = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a) <= 1105 {
		goto h
	}
	if uint32(a+-8192) <= 1602 {
		goto i
	}
	if uint32(a-12288) <= 981 {
		goto j
	}
	if uint32(a-19968) <= 20903 {
		goto k
	}
	if 254 < uint32(a-65280) {
		goto l
	}
	p = a & 255
	if p == 4 {
		goto m
	}
	if p == 94 {
		goto n
	}
	if uint32(a-65281) <= 92 {
		goto o
	}
	if a&65534 != 65504 {
		goto p
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[119]))))
	e = H
a:
	g = e & -32897
	i = 0
	if base.B2i32(base.B2i32(g == i)&base.B2i32(a != i) == i)&base.B2i32(8352 < uint32(g-128)) == i {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if uint32(g) <= 127 {
		goto r
	}
	if s != 1 {
		goto s
	}
	m.StepsLeft = d - 1
	Z = Fn20312(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = ab
t:
	ac = e & 127
	*(*uint8)(unsafe.Add(b, uint32(j)+1)) = uint8(ac)
	ad = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ad)
	n = j + 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
u:
	k = k + 4
	f = f - 1
	goto f
h:
	l = 0
	if a&2046 == 714 {
		e = l
		goto a
	}
	switch a - 324 {
	case 0, 4:
		e = l
		goto a
	case 1, 2, 3:
		goto v
	default:
	}
	if base.B2i32(a == 183)|base.B2i32(a == 593)|(base.B2i32(a == 609)|base.B2i32(a == 729)) != 0 {
		e = l
		goto a
	}
v:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[120]))))
	e = D
	goto a
i:
	if a == 8213 {
		goto w
	}
	h = 0
	if base.B2i32(a == 8481)|base.B2i32(a == 8457)|(base.B2i32(a == 8453)|base.B2i32(a&10223 == 8229))|(base.B2i32(a == 8214)|base.B2i32(a == 8211)|(base.B2i32(a&10235 == 8208)|base.B2i32(uint32(a-8560) < 10))) != 0 {
		e = h
		goto a
	}
	o = a & 10238
	if base.B2i32(o == 8806)|base.B2i32(uint32(a-8598) < 4) != 0 {
		e = h
		goto a
	}
	switch a - 8735 {
	case 0, 4:
		e = h
		goto a
	case 1, 2, 3:
		goto x
	default:
	}
	if base.B2i32(a == 8725)|base.B2i32(a == 8786)|base.B2i32(a == 8853) != 0 {
		e = h
		goto a
	}
x:
	if base.B2i32(a == 8895)|base.B2i32(uint32(a-9552) < 36)|(base.B2i32(a == 9737)|base.B2i32(uint32(a-9601) < 15))|(base.B2i32(o == 9660)|base.B2i32(uint32(a-9698) < 4)|base.B2i32(uint32(a-9619) < 3)) != 0 {
		e = h
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[121]))))
	e = E
	goto a
w:
	e = 41386
	goto a
j:
	if a == 12539 {
		goto y
	}
	if base.B2i32(a == 12963)|base.B2i32(13055 < uint32(a))|(base.B2i32(a == 12849)|base.B2i32(a == 12306))|(base.B2i32(a&13310 == 12294)|base.B2i32(uint32(a-12312) < 41)|(base.B2i32(uint32(a-12443) < 4)|base.B2i32(uint32(a-12540) < 3))) != 0 {
		e = 0
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[122]))))
	e = F
	goto a
y:
	e = 41380
	goto a
k:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[123]))))
	e = G
	goto a
l:
	e = 0
	goto a
m:
	e = 41447
	goto a
n:
	e = 41387
	goto a
o:
	e = a - 23392
	goto a
p:
	if a == 65507 {
		goto z
	}
	q = 0
A:
	if a == 65509 {
		goto B
	}
	r = q
C:
	e = r
	goto a
z:
	q = 41982
	goto A
B:
	r = 41892
	goto C
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J
	m.StepsLeft = d - 1
	Fn20559(m, a, 13347, l2)
	b = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = L
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = N
	m.StepsLeft = d - 1
	O = Fn20312(m, l2, c+12, c+8, f-2)
	b = m.M
	d = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto u
	}
	goto c
r:
	if s != 0 {
		goto D
	}
E:
	if g == 126 {
		goto F
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(g)
	n = v + 1
	goto e
D:
	m.StepsLeft = d - 1
	Q = Fn20312(m, l2, c+12, c+8, f+1)
	b = m.M
	d = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	S = 32126
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(S)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t + 2
	goto E
F:
	m.StepsLeft = d - 1
	T = Fn20312(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	V = 32382
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(V)
	n = u + 2
	goto e
s:
	m.StepsLeft = d - 1
	W = Fn20312(m, l2, c+12, c+8, f+2)
	b = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = 31614
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(Y)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	j = w + 2
	goto t
}
func Fn20443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, ac, k, N, d, l, n, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, g, u, O, p, P, v, Q int32
	var w, at, R, x, S, q, T, y, U, z, au, V, A, W, r, X int32
	var B, Y, C, av, f, e, Z, D, E, aw, h, F, j, G, s, H int32
	var ax, ay, az, i, I, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, a9, ab, K, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, c int32
	t = l0 << 1
	if uint32(l0) <= 1119 {
		k = t + 43861120
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		k = t + 43846976
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		k = t + 43832128
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[124]))
	if l0 < L {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[125]))
	if ac <= l0 {
		goto j
	}
	k = (l0-L)<<1 + 43914048
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		d = N
		goto d
	}
j:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		goto t
	}
	d = 8512
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l&15 != 1 {
		goto u
	}
	n = l & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto v
	}
	if l&65280 != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	g = 0
y:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto z
	}
	if l0 == 169 {
		f = g
		e = 10204
		goto e
	}
	if l0 == 174 {
		f = g
		e = 10205
		goto e
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto c
	}
	V = l0 - 983040
	A = 14
	W = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= r {
		goto E
	}
	X = r + (A - 1)
	B = int32(uint32(X) >> 1)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X&-2)+uint32(_consts[126]))))
	if V < Y {
		goto F
	}
	if uint32(V) <= uint32(Y) {
		C = B
		goto k
	}
	r = B + 1
	goto D
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
G:
	d = 8541
	goto d
H:
	d = 8514
	goto d
t:
	if l0 == 8741 {
		goto H
	}
	if l0 == 65293 {
		goto G
	}
	if l0 != 165 {
		d = 0
		goto d
	}
	d = 8559
	goto d
b:
	m.StepsLeft = b
	return c
f:
	c = 0
	goto b
h:
	G = 0
	if base.B2i32(F&base.B2i32(41376 < h) == G)&base.B2i32(G < h) == G {
		goto I
	}
	if uint32(h) <= 127 {
		ab = h
		goto l
	}
	i = h
J:
	if uint32(i-161) <= 62 {
		goto K
	}
	if 32382 < uint32(i) {
		goto f
	}
	if j&65280 != 512 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	aa = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, int32(uint32(i)>>8), a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		c = aa
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i&127, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto f
	}
	c = aa
	goto b
c:
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E&255 != D {
		h = d
		F = D
		j = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aw != 0 {
		goto f
	}
	h = d
	F = D
	j = E
	goto h
e:
	Z = base.I32_div_s(e, int32(94))
	h = Z<<8 + 8448 | (e + Z*-94 + 33) - 5632
	F = 0
	j = f
	goto h
u:
	g = l
	goto y
v:
	if o == 35 {
		f = n
		e = 9660
		goto e
	}
	if o == 48 {
		f = n
		e = 10288
		goto e
	}
	f = n
	e = o + 10101
	goto e
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 27, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 40, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 66, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto c
	}
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g | 1
	goto c
A:
	u = 112
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= p {
		goto P
	}
	P = p + (u - 1)
	v = int32(uint32(P) >> 1)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P&-2)+uint32(_consts[127]))))
	if l0 < Q {
		goto Q
	}
	if uint32(l0) <= uint32(Q) {
		w = v
		goto m
	}
	p = v + 1
	goto O
R:
	if w < 0 {
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[128]))))
	f = g
	e = at
	goto e
m:
	goto R
P:
	w = -1
	goto m
Q:
	u = v
	O = p
	goto N
B:
	R = l0 - 65536
	x = 508
	S = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = S
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= q {
		goto U
	}
	T = q + (x - 1)
	y = int32(uint32(T) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T&-2)+uint32(_consts[129]))))
	if R < U {
		goto V
	}
	if uint32(R) <= uint32(U) {
		z = y
		goto n
	}
	q = y + 1
	goto T
W:
	if z < 0 {
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[130]))))
	f = g
	e = au
	goto e
n:
	goto W
U:
	z = -1
	goto n
V:
	x = y
	S = q
	goto S
X:
	if C < 0 {
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[131]))))
	f = g
	e = av
	goto e
k:
	goto X
E:
	C = -1
	goto k
F:
	A = B
	W = r
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
i:
	m.StepsLeft = b
	return -1
l:
	if j&65280 != 0 {
		goto Z
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ab, bm)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= bo {
		goto Y
	}
	goto i
p:
	ab = 0
	goto l
I:
	s = 11553
	H = 43914512
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 11647 {
		goto ab
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ax != l0 {
		goto ac
	}
	if l0 != 0 {
		i = s
		goto J
	}
	goto p
ab:
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn20554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		goto i
	}
	goto f
ac:
	s = s + 1
	H = H + 2
	goto aa
K:
	if j&65280 != 256 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i&127, aM)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto i
	}
	goto f
ad:
	I = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 27, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = I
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
	if aG < 0 {
		c = I
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 73, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		c = I
		goto b
	}
	goto ae
L:
	J = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, 27, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		c = J
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 36, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = J
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 66, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = J
		goto b
	}
	goto M
Z:
	K = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 27, ba)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = K
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, 40, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		c = K
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, 66, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 0 {
		c = K
		goto b
	}
	goto o
	goto o
}
func Fn21630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, f, i, J, o, aG, aH, K, aI, L, aJ, aK, aL, N, aM, O int32
	var P, c, aN, z, aO, Q, aP, l, j, A, R, S, aQ, T, U, V int32
	var W, X, Y, B, Z, aR, aa, aS, C, ab, D, ac, ad, ae, af, E int32
	var ag, ah, aT, ai, aj, ak, F, v, al, w, am, aU, aV, aW, aX, an int32
	var ao, G, aY, ap, aZ, aq, a0, ar, a1, a2, a3, n, a4, p, x, a5 int32
	var a6, d, a7, a8, q, a9, as, h, ba, bb, r, at, au, av, bc, aw int32
	var bd, be, ax, bf, bg, bh, bi, ay, bj, bk, bl, g, y, az, bm, k int32
	var H, bn, bo, bp, bq, s, t, I, aA, br, bs, bt, bu, bv, e int32
	var bw, bx, by, bz, aB, u, bA, aC, bB, bC, aD, bD, bE, bF, aE, bG int64
	var bH int64
	aF = m.G0
	f = aF - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l3 != 0 {
		goto l
	}
	J = 72
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = b - 1
	K = m.T0[aH].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, f+12, 4, bw)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if K != 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m.StepsLeft = b - 1
	N = m.T0[aL].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, i, aJ, bx+4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if N != 0 {
		e = N
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aB = by + (bz + base.I64_extend_i32_u(l3<<2+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	O = 101
	P = 16711935
	c = base.I32_rotr(L, int32(24))&P | base.I32_rotr(L&P, int32(8))
	if c == 0 {
		e = O
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c == aN {
		e = O
		goto a
	}
	z = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aO) < uint32(c) {
		e = z
		goto a
	}
	if l2 == 0 {
		goto c
	}
	Q = c - 1
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aP) <= uint32(Q) {
		goto c
	}
	l = l2
	j = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(aQ) {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(j)>>3))+12)))
	if int32(uint32(aR)>>(uint(j&7)%32))&1 != 0 {
		e = z
		goto a
	}
c:
	if l3 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn21632(m, o, aB-4, f+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aa != 0 {
		e = aa
		goto a
	}
	if l4 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = ab - 200
	if D <= 0 {
		G = C
		goto i
	}
	ac = ab - 201
	ad = base.I32_div_u_s(ac, int32(200))
	ae = 3
	if ad&ae != ae {
		goto q
	}
	ak = D
	F = C
r:
	if uint32(ac) < 600 {
		G = F
		goto i
	}
	v = ak - 600
	al = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + i
	am = 600
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+400))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+200))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	an = al + aU + aV + aW + aX
	ao = 800
	if ao < v+am {
		v = v - ao
		al = an
		goto s
	}
	G = an
i:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != aY {
		e = 101
		goto a
	}
h:
	if l2 != 0 {
		goto t
	}
u:
	if c != 1 {
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+150)))
	if aq == a0 {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(aq)
j:
	ar = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	n = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a2, c, ar)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if n != 0 {
		goto v
	}
	as = ar
w:
	h = as
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	if l3 != 0 {
		goto y
	}
	if h == 0 {
		r = 1
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	r = base.B2i32(bb&8 == 0)
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(av) <= 3 {
		goto z
	}
	if r == 0 {
		goto f
	}
A:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	bc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	aw = m.T0[bc].(func(*base.Module, int32, int32, int32, int64) int32)(m, at, i, base.I32_wrap_i64(aE), aE*base.I64_extend_i32_u(c-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(be) < uint32(c) {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ax == 0 {
		s = aw
		t = h
		goto g
	}
	m.StepsLeft = b - 1
	Fn21633(m, ax, c, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	s = aw
	t = h
g:
	if t == 0 {
		e = s
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aA != 0 {
		goto D
	}
E:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if c == 1 {
		goto F
	}
G:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn21408(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	e = s
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
l:
	J = 68
	goto m
b:
	m.StepsLeft = b
	return 0
o:
	R = base.I32_div_u_s(j, A)
	S = *(*int32)(unsafe.Add(a, uint32(l+R<<2)+12))
	if S != 0 {
		l = S
		j = j - A*R
		goto n
	}
	goto c
p:
	T = l + 12
	U = base.I32_rem_u_s(j, int32(125))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if V == 0 {
		goto c
	}
	W = V
	X = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == j+1 {
		e = z
		goto a
	}
	Y = X + 1
	if Y != 125 {
		goto I
	}
	B = 0
J:
	Z = *(*int32)(unsafe.Add(a, uint32(T+B<<2)))
	if Z != 0 {
		W = Z
		X = B
		goto H
	}
	goto c
I:
	B = Y
	goto J
q:
	af = (ad + 1) & 3
	E = D
	ag = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E - 200
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E+i))))
	ai = ag + aT
	aj = af - 1
	if aj != 0 {
		af = aj
		E = ah
		ag = ai
		goto K
	}
	ak = ah
	F = ai
	goto r
t:
	m.StepsLeft = b - 1
	ap = Fn21579(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ap != 0 {
		e = ap
		goto a
	}
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		bC = *(*int64)(unsafe.Add(a, uint32(p)+16))
		aD = 1
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = bC + aD
		bD = *(*int64)(unsafe.Add(a, uint32(x)+32))
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = bD + aD
		as = x
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 == 0 {
		d = q
		goto L
	}
	bA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bA + aC
	bB = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bB + aC
	h = q
	goto x
y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ba != 0 {
		r = 1
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	r = base.B2i32(bE <= bF)
	goto e
f:
	if l3|h != 0 {
		s = 0
		t = h
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bh = bg | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	ay = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, f+8, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bl = bk & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bl)
	if ay != 0 {
		e = ay
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+28)))
	if y&17 == 0 {
		goto d
	}
	az = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(az)
	if y&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	bm = az ^ 3
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bm)
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	if H != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bn == 0 {
		goto k
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(bo)
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	if y&8 != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bp != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
d:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	t = bq
	goto g
z:
	if base.B2i32(av == 0)&r != 0 {
		goto A
	}
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	goto C
M:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = g
	goto k
D:
	base.MemoryCopy(m, I, i, aA)
	goto E
F:
	bG = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bH
	goto G
}
func Fn21695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, c, D, am, an, bB, E, F, bC, bD, bE, bF, ao, G, ap int32
	var bG, bH, bI, aq, bJ, bK, bL, bM, ar, as, bN, H, I, at, bO, bP int32
	var bQ, J, au, av, K, L, aw, n, N, ax, bR, bS, bT, r, ay, bU int32
	var O, e, bV, az, aA, bW, aB, P, aC, bX, Q, bY, aD, aE, aF, aG int32
	var aH, aI, o, aJ, R, S, aK, aL, T, bZ, aM, s, t, U, V, aN int32
	var b0, g, aO, W, aP, b1, X, b2, aQ, aR, aS, aT, aU, aV, p, aW int32
	var Y, Z, aX, y, aY, aa, aZ, b3, q, a0, a1, ab, b4, a2, b5, d int32
	var f, a3, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a4, cg, a5, ch int32
	var ci, cj, ck, a6, a7, a8, cl, ac, cm, cn, ad, ae, co, cp, a9, cq int32
	var cr, ba, cs, u, ct, bb, bc, i, h, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, bd, cE, z, A, be, bf, af, bg, bh, cF, cG, j, cH int32
	var bi, ag, B, v, bj, w, bk, ah, bl, bm, bn, bo, bp, cI, k, bq int64
	var C, br, ai, bs, bt, bu, bv, bw, cJ, l, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aj int64
	var bx, ak, al, by, bz int64
	_, _ = cy, cA
	x = 0
	bi = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if D == x {
		j = x
		goto c
	}
	am = 64
	if uint32(am) <= uint32(D) {
		goto o
	}
	an = D
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = bB
	ag = bi
	B = bi
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	if F != -2 {
		goto r
	}
s:
	v = int64(1)<<(uint(ag)%64) | B
j:
	bj = ag + 1
	if base.I64_extend_i32_u(an) != bj {
		E = E + 2
		ag = bj
		B = v
		goto q
	}
	if v == 0 {
		j = x
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF != 0 {
		j = x
		goto c
	}
	ao = 0
	G = ao
	ap = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bI = bH & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bI)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if aq != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bL = Fn21710(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = bL
	I = ar
	at = base.B2i32(ar == 0)
w:
	if at != 0 {
		goto x
	}
y:
	if H == 101 {
		goto z
	}
	J = H
	au = 20
	av = I
A:
	if av&255 != 0 {
		j = J
		goto c
	}
	K = J
	L = au
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		z = K
		A = aw
		goto g
	}
	n = aw
	N = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	bf = n
	af = 0
E:
	bg = 0
	if l4|base.B2i32(L < bg)|(af|base.B2i32(bf == bg)) != 0 {
		j = af
		goto c
	}
	m.StepsLeft = b - 1
	bh = Fn21493(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cG == 0 {
		K = bh
		L = -1
		goto B
	}
	j = bh
c:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cH
	m.G0 = c + 96
	m.StepsLeft = b
	return j
o:
	an = am
	goto p
r:
	if F < 0 {
		v = B
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+F*12)+10)))
	if bE&32 == 0 {
		v = B
		goto j
	}
	goto s
F:
	as = 1
	bN = aq - as
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(bN)
	H = 0
	I = ap
	at = as
	goto w
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if bK != 0 {
		goto F
	}
	goto v
a:
	m.StepsLeft = b
	return 0
x:
	if uint32(G) < 9 {
		G = G + 1
		ap = I
		goto t
	}
	goto y
z:
	m.StepsLeft = b - 1
	bO = Fn21493(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = bO
	au = -1
	av = bQ
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	if z != 101 {
		goto G
	}
	be = 0
H:
	bf = A
	af = be
	goto E
I:
	z = bd
	A = h
	goto g
d:
	cu = *(*int32)(unsafe.Add(a, _consts[133]))
	if cu != 0 {
		goto J
	}
K:
	cC = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if i|base.B2i32(h == 0) != 0 {
		z = i
		A = h
		goto g
	}
	m.StepsLeft = b - 1
	bd = Fn21492(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bd == 0 {
		n = h
		N = N + 1
		goto C
	}
	goto I
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(bZ)+8)))
	if bq == 0 {
		goto L
	}
	s = aL
	t = T
	U = 20
	V = 0
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(s) {
		goto N
	}
	g = s + e
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= aO {
		goto O
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aP = W & 255
	if 0 <= W {
		goto P
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= X {
		goto Q
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	br = base.I64_extend_i32_u(aQ) & 255
	if 0 <= aQ {
		l = br
		p = g
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ai = 255
	bs = base.I64_extend_i32_u(aR)&ai ^ (base.I64_extend_i32_u(W)&ai<<14 ^ base.I64_extend_i32_u(X)&ai<<7 ^ br<<21) ^ 270548992
	if 0 <= aR {
		l = bs
		p = g + 3
		goto e
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	bt = base.I64_extend_i32_u(aS)&255 ^ bs<<7 ^ 16384
	if 0 <= aS {
		l = bt
		p = g + 4
		goto e
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bu = base.I64_extend_i32_u(aT)&255 ^ bt<<7 ^ 16384
	if 0 <= aT {
		l = bu
		p = g + 5
		goto e
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bv = base.I64_extend_i32_u(aU)&255 ^ bu<<7 ^ 16384
	if 0 <= aU {
		l = bv
		p = g + 6
		goto e
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bw = base.I64_extend_i32_u(aV)&255 ^ bv<<7 ^ 16384
	if 0 <= aV {
		l = bw
		p = g + 7
		goto e
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	l = cJ | bw<<8 ^ 32768
	p = g + 8
e:
	if 4294967296 <= uint64(l) {
		goto R
	}
	aW = base.I32_wrap_i64(l)
S:
	Y = aW
	Z = p - g + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	aX = Z&255 + s
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(y) < 128 {
		aa = y
		aZ = aX
		goto m
	}
	aY = 1
	q = y
	a0 = aX
	a1 = aY
	ab = int32(uint32(y-12) >> (uint(aY) % 32))
T:
	b4 = base.B2i32(uint32(ab+t) <= uint32(r))
	if b4 == 0 {
		goto U
	}
	d = t + e
	f = c + 56
	switch q {
	case 0, 11:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9:
		goto ad
	case 10:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(q-12) >> (uint(ac) % 32))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q&ac<<(uint(ac)%32))+uint32(_consts[135]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cm)
b:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = cn + V
	if base.B2i32(int64(uint64(v)>>(uint(C)%64))&1 == 0)|base.B2i32(63 < uint64(C)) != 0 {
		goto h
	}
	ae = 0
	if l4 == ae {
		u = ae
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&8 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cp&8 == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(ad)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(al) < uint64(ak) {
		goto af
	}
	by = al - ak
ag:
	if uint64(by) < 3 {
		u = ae
		goto i
	}
h:
	a9 = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+U)))
	m.StepsLeft = b - 1
	ba = Fn21687(m, c+56, ad, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ba != 0 {
		i = a9
		h = ba
		goto d
	}
	u = a9
i:
	if a1 != 0 {
		goto ah
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[136]))))
	bb = ct
ai:
	bc = 0
	bz = C + 1
	if uint64(bq) <= uint64(bz) {
		i = u
		h = bc
		goto d
	}
	if uint32(ab+t) <= uint32(r) {
		s = a0
		t = bb + t
		U = U + 4
		V = V + 40
		C = bz
		goto M
	}
	i = u
	h = bc
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	j = 7
	goto c
D:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	m.StepsLeft = b - 1
	Fn21494(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r < 0 {
		goto ak
	}
	O = r + 5
	m.StepsLeft = b - 1
	e = Fn21363(m, base.I64_extend_i32_u(O))
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	if O != 0 {
		goto al
	}
am:
	az = 0
	m.StepsLeft = b - 1
	aA = Fn21538(m, l0, az, r, e, az)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aA != 0 {
		i = aA
		h = n
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aB {
		goto an
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aC = P & 255
	if 0 <= P {
		goto ao
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= Q {
		goto ap
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bk = base.I64_extend_i32_u(aD) & 255
	if 0 <= aD {
		k = bk
		o = e
		goto f
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ah = 255
	bl = base.I64_extend_i32_u(aE)&ah ^ (base.I64_extend_i32_u(P)&ah<<14 ^ base.I64_extend_i32_u(Q)&ah<<7 ^ bk<<21) ^ 270548992
	if 0 <= aE {
		k = bl
		o = e + 3
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	bm = base.I64_extend_i32_u(aF)&255 ^ bl<<7 ^ 16384
	if 0 <= aF {
		k = bm
		o = e + 4
		goto f
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bn = base.I64_extend_i32_u(aG)&255 ^ bm<<7 ^ 16384
	if 0 <= aG {
		k = bn
		o = e + 5
		goto f
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bo = base.I64_extend_i32_u(aH)&255 ^ bn<<7 ^ 16384
	if 0 <= aH {
		k = bo
		o = e + 6
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bp = base.I64_extend_i32_u(aI)&255 ^ bo<<7 ^ 16384
	if 0 <= aI {
		k = bp
		o = e + 7
		goto f
	}
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	k = cI | bp<<8 ^ 32768
	o = e + 8
f:
	if 4294967296 <= uint64(k) {
		goto aq
	}
	aJ = base.I32_wrap_i64(k)
ar:
	R = aJ
	S = o - e + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(aK) <= 98307 {
		aL = S & 255
		T = aK
		goto k
	}
	i = 11
	h = n
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8571027
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8928741
	ay = 11
	m.StepsLeft = b - 1
	Fn21352(m, ay, 8808890, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = ay
	goto c
al:
	base.MemoryFill(m, e, int32(0), O)
	goto am
an:
	aL = 1
	T = aB
	goto k
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = bX&127<<7 | aC
	S = 2
	goto n
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = Q&255 | (aC<<7&16256 | bY&127<<14)
	S = 3
	goto n
aq:
	aJ = -1
	goto ar
L:
	aM = 0
	i = aM
	h = aM
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 94551
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8571027
	aN = 11
	m.StepsLeft = b - 1
	Fn21352(m, aN, 8808890, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = aN
	h = 0
	goto d
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[136]))))
	q = aa
	a0 = aZ
	a1 = 0
	ab = b3
	goto T
O:
	aa = aO
	aZ = s + 1
	goto m
P:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = b1&127<<7 | aP
	Z = 2
	goto l
Q:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = X&255 | (aP<<7&16256 | b2&127<<14)
	Z = 3
	goto l
R:
	aW = -1
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 94557
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8571027
	a2 = 11
	m.StepsLeft = b - 1
	Fn21352(m, a2, 8808890, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = a2
	goto i
ad:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(q - 8)
	goto b
ac:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aj = cX + (cY<<48 | cZ<<56 | c0<<40 | c1<<32 | c2<<24 | c3<<16 | c4<<8)
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	a6 = 8
	if aj&4503599627370495 != 0 {
		goto as
	}
	a7 = a6
at:
	bx = 9218868437227405312
	if aj&bx != bx {
		goto au
	}
	a8 = a7
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a8)
	goto b
ab:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cP + (cV<<48 | cW<<56 | cU<<40 | cT<<32 | cS<<24 | cR<<16 | cQ<<8)
	goto b
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f))) = cL | (cN<<16 | cO<<24 | cM<<8) | base.I64_extend_i32_u(ch|ci<<8)<<32
	goto b
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cg)
	a5 = 16711935
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(base.I32_rotr(a4, int32(24))&a5 | base.I32_rotr(a4&a5, int32(8)))
	goto b
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(cc | (cd<<8 | ce<<16))
	goto b
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(b9 | ca<<8)
	goto b
W:
	cK = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	b8 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	goto b
V:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b7)
	goto b
ae:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	b6 = 1025
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto b
as:
	a7 = 1
	goto at
au:
	a8 = a6
	goto av
af:
	by = ak - al
	goto ag
ah:
	bb = int32(uint32(q-12) >> 1)
	goto ai
J:
	cv = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 46129364
	cz = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = cz - cw
	cA = 46129400
	cB = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = cB - 1
	goto K
G:
	be = z
	goto H
}
func Fn22289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, aF, R, aG, y, aH, g, aI, aJ, i, q, S, r, z, s, T int64
	var aK, U, aL, t, n, u, V, W, aM, X, aN int64
	var aO, c, Y, aP, aQ, aR, aS, b, Z, A, aT, aU, h, B, aV, aW int32
	var aa, o, aX, aY, aZ, a0, a1, f, j, a2, a3, ab, p, a4, a5, a6 int32
	var a7, a8, d, v, w, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, l, an, ao, ap, aq, ar, as, at, au, av, a9, ba, bb, aw, ax int32
	var ay, az, aA int32
	var C, aB, D, E, F, bc, bd, be, bf, bg, G, H, bh, bi, bj, bk float64
	var bl, I, J, bm, bn, bo, bp, bq, K, aC, br, bs, bt, bu, bv, L float64
	var aD, bw, bx, by, bz, bA, N, aE, bB, bC, bD, bE, bF, bG, bH, bI float64
	var bJ, x, O, P, bK, bL, bM, bN, bO float64
	_, _ = a0, a7
	Q = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(Y)+16)))
	if 0 <= aP {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b = aS
m:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	R = int64(1) << (uint(aF) % 64)
	if base.B2i32(R&1125899907104772 == 0) == Z {
		goto n
	}
	y = R
o:
	if base.B2i32(b == Z)|base.B2i32(y&6148914691236517205 == 0) != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aU == 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(y&1347440720 == 0) == 0 {
		goto r
	}
	if j&8 != 0 {
		goto s
	}
	if j&36 != 0 {
		goto t
	}
	if j&18 == 0 {
		x = float64(0)
		goto b
	}
	m.StepsLeft = e - 1
	bJ = Fn21369(m, f)
	a = m.M
	e = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	x = bJ
b:
	O = base.F64_neg(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	aw = c + 16
	ax = c + 24
	ay = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if ay != 0 {
		goto u
	}
	az = ax
v:
	bK = *(*float64)(unsafe.Add(a, uint32(az)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto w
	}
	aA = aw
x:
	bM = *(*float64)(unsafe.Add(a, uint32(aA)))
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bL, base.F64_add(bM, base.F64_sub(bK, bN)))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bO
a:
	m.G0 = c + 32
	m.StepsLeft = e
	return
l:
	m.StepsLeft = e - 1
	aQ = Fn21498(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		b = aQ
		goto m
	}
f:
	m.StepsLeft = e
	return
n:
	m.StepsLeft = e - 1
	Fn21508(m, A, 0)
	a = m.M
	e = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aG = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = int64(1) << (uint(aG) % 64)
	goto o
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if B&36 != 0 {
		goto y
	}
	if B&8 != 0 {
		goto z
	}
	if B&18 == 0 {
		q = Q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV == 0 {
		q = Q
		goto c
	}
	aW = m.G0
	aa = 16
	o = aW - aa
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = e - 1
	a0 = Fn21510(m, aX, o+8, aY, aZ)
	a = m.M
	e = m.StepsLeft
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aa
	i = aJ
g:
	if i != int64(-9223372036854775807-1) {
		goto A
	}
B:
	if !(0 <= g) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g & 9223372036854775807
		goto a
	}
h:
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(a1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(s-4503599627370496) <= 18437736874454810624 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s)
	aB = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aB
	goto q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g - z
	goto a
i:
	if 0 <= g {
		z = r
		goto d
	}
	if 1-r < -9223372036854775807-g {
		goto h
	}
	z = r
	goto d
c:
	S = 0
	if base.B2i32(g <= S)|base.B2i32(uint64(S-q) <= uint64(g^9223372036854775807)) != 0 {
		z = q
		goto d
	}
	goto h
A:
	if 0 < i {
		r = i
		goto i
	}
	q = i
	goto c
y:
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	i = aI
	goto g
z:
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(C, float64(-9.223372036854775e+18)) != 0 {
		goto B
	}
	if base.F64_gt(C, float64(9.223372036854775e+18)) != 0 {
		r = 9223372036854775807
		goto i
	}
	i = base.I64_trunc_sat_f64_s(C)
	goto g
C:
	T = base.I64_rem_s(s, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s - T)
	aB = base.F64_convert_i64_s(T)
	goto D
r:
	if j&36 != 0 {
		goto E
	}
	if j&8 != 0 {
		goto F
	}
	U = 0
	if j&18 == 0 {
		n = U
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a2 == 0 {
		n = U
		goto e
	}
	a3 = m.G0
	ab = 16
	p = a3 - ab
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = e - 1
	a7 = Fn21510(m, a4, p+8, a5, a6)
	a = m.M
	e = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + ab
	t = aL
j:
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	n = t
e:
	u = 0 - n
	a8 = m.G0
	d = a8 - 32
	if uint64(u-4503599627370496) <= 18437736874454810624 {
		goto G
	}
	I = base.F64_convert_i64_s(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(J, I)
	ai = d + 16
	aj = d + 24
	ak = base.F64_gt(base.F64_abs(J), base.F64_abs(I))
	if ak != 0 {
		goto H
	}
	al = aj
I:
	bm = *(*float64)(unsafe.Add(a, uint32(al)))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ak != 0 {
		goto J
	}
	am = ai
K:
	bo = *(*float64)(unsafe.Add(a, uint32(am)))
	bp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bn, base.F64_add(bo, base.F64_sub(bm, bp)))
	bq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bq
L:
	W = n
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a9 == 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = aM - W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(bG, bH), base.F64_convert_i64_s(X)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ba)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(K, aC)
	k = c + 16
	l = c + 24
	an = base.F64_gt(base.F64_abs(K), base.F64_abs(aC))
	if an != 0 {
		goto N
	}
	ao = l
O:
	br = *(*float64)(unsafe.Add(a, uint32(ao)))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if an != 0 {
		goto P
	}
	ap = k
Q:
	bt = *(*float64)(unsafe.Add(a, uint32(ap)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bs, base.F64_add(bt, base.F64_sub(br, bu)))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = L
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(L, aD)
	aq = base.F64_gt(base.F64_abs(L), base.F64_abs(aD))
	if aq != 0 {
		goto R
	}
	ar = l
S:
	bw = *(*float64)(unsafe.Add(a, uint32(ar)))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto T
	}
	as = k
U:
	by = *(*float64)(unsafe.Add(a, uint32(as)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bx, base.F64_add(by, base.F64_sub(bw, bz)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = N
	aE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(N, aE)
	at = base.F64_gt(base.F64_abs(N), base.F64_abs(aE))
	if at != 0 {
		goto V
	}
	au = l
W:
	bB = *(*float64)(unsafe.Add(a, uint32(au)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = k
Y:
	bD = *(*float64)(unsafe.Add(a, uint32(av)))
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bC, base.F64_add(bD, base.F64_sub(bB, bE)))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bF
	W = int64(-9223372036854775807 - 1)
	goto M
E:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	t = aK
	goto j
F:
	D = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(D, float64(-9.223372036854775e+18)) != 0 {
		goto k
	}
	if base.F64_gt(D, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto e
	}
	t = base.I64_trunc_sat_f64_s(D)
	goto j
G:
	V = base.I64_rem_s(u, int64(16384))
	E = base.F64_convert_i64_s(u - V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(F, E)
	v = d + 16
	w = d + 24
	ac = base.F64_gt(base.F64_abs(F), base.F64_abs(E))
	if ac != 0 {
		goto Z
	}
	ad = w
aa:
	bc = *(*float64)(unsafe.Add(a, uint32(ad)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto ab
	}
	ae = v
ac:
	be = *(*float64)(unsafe.Add(a, uint32(ae)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bd, base.F64_add(be, base.F64_sub(bc, bf)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bg
	G = base.F64_convert_i64_s(V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(H, G)
	af = base.F64_gt(base.F64_abs(H), base.F64_abs(G))
	if af != 0 {
		goto ad
	}
	ag = w
ae:
	bh = *(*float64)(unsafe.Add(a, uint32(ag)))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto af
	}
	ah = v
ag:
	bj = *(*float64)(unsafe.Add(a, uint32(ah)))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bi, base.F64_add(bj, base.F64_sub(bh, bk)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bl
	goto L
Z:
	ad = v
	goto aa
ab:
	ae = w
	goto ac
ad:
	ag = v
	goto ae
af:
	ah = w
	goto ag
H:
	al = ai
	goto I
J:
	am = aj
	goto K
N:
	ao = k
	goto O
P:
	ap = l
	goto Q
R:
	ar = k
	goto S
T:
	as = l
	goto U
V:
	au = k
	goto W
X:
	av = l
	goto Y
s:
	bI = *(*float64)(unsafe.Add(a, uint32(f)))
	x = bI
	goto b
t:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	x = base.F64_convert_i64_s(aN)
	goto b
u:
	az = aw
	goto v
w:
	aA = ax
	goto x
}
func Fn22412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, al, am, e, an int64
	var c, r, v, ao, ap, w, aq, ar, as, at, au, D, E, f, F, av int32
	var G, H, aw, d, x, ax, ay, I, l, az, aA, aB, aC, J, K, L int32
	var aD, aE, aF, N, aG, O, aH, aI, aJ, aK, n, aL, o, aM, P, aN int32
	var Q, g, R, aO, S, T, aP, k, y, aQ, U, V, W, aR, aS, aT int32
	var X, h, Y, aU, aV, aW, Z, aa, aX, ab, aY, aZ, ac, ad, ae, a0 int32
	var a1, a2, af, z, a3, i, a4, p, a5, ag, a6, a7, a8, a9, s, ba int32
	var ah, bb, A, bc, bd, be, bf, j, bg, q, bh, ai, bi, bj, bk, bl int32
	var t, bm, aj, ak int32
	var B, bn, bo, u float64
	_ = aC
	C = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto n
	}
	ak = 0
o:
	m.StepsLeft = b
	return ak
n:
	v = 0
	if r == v {
		w = v
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if ao == 0 {
		w = v
		goto e
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	w = ap
e:
	if w <= l1 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	at = Fn21503(m, as, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	switch at - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	case 4:
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn21424(m, bb, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if A == 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	j = Fn21502(m, bf, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 2 <= uint32(j) {
		goto v
	}
	if j == 0 {
		goto w
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[11])))
	t = bl
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bm&64 != 0 {
		goto x
	}
	aj = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
c:
	ak = 1
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn22419(m, aq, l0, 8795602, 301)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aV = Fn21473(m, 44644816)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	i = Fn21502(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto B
	}
	if i == 0 {
		goto C
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[11])))
	s = a9
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ba&64 != 0 {
		goto D
	}
	ah = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ah
	goto c
r:
	Q = 44644816
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		k = Q
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if R == 0 {
		goto i
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	if uint32(aO) <= uint32(l1) {
		goto i
	}
	k = R + l1*40
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if y&8 != 0 {
		goto F
	}
	if y&36 != 0 {
		goto G
	}
	if y&18 == 0 {
		u = float64(0)
		goto d
	}
	m.StepsLeft = b - 1
	bo = Fn21369(m, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	u = bo
d:
	if g != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	goto c
q:
	E = 44644816
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		d = E
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if F == 0 {
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if uint32(av) <= uint32(l1) {
		goto k
	}
	d = F + l1*40
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if x&36 != 0 {
		goto J
	}
	if x&8 != 0 {
		goto K
	}
	if x&18 == 0 {
		e = C
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 0 {
		e = C
		goto b
	}
	ay = m.G0
	I = 16
	l = ay - I
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	aC = Fn21510(m, az, l+8, aA, aB)
	a = m.M
	b = m.StepsLeft
	am = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + I
	e = am
b:
	if f != 0 {
		goto L
	}
M:
	if uint64(e-2147483648) <= 18446744069414584319 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(e)
	goto c
t:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	m.StepsLeft = b
	return D
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 25
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = H
	m.StepsLeft = b - 1
	Fn21422(m, G, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = E
	goto j
J:
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	e = al
	goto b
K:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(B, float64(-9.223372036854775e+18)) != 0 {
		goto O
	}
	if base.F64_gt(B, float64(9.223372036854775e+18)) != 0 {
		goto P
	}
	e = base.I64_trunc_sat_f64_s(B)
	goto b
O:
	e = int64(-9223372036854775807 - 1)
	goto b
P:
	e = 9223372036854775807
	goto b
L:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if K == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	aE = Fn21413(m, J, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = aE
S:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	goto M
Q:
	L = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+83)))
	if aD == L {
		N = L
		goto S
	}
	goto R
N:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	O = Fn21424(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if O == 0 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	n = Fn21502(m, aK, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5030(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	P = o + 16
	if n != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n+P))) = uint8(aN)
	goto c
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn22419(m, aI, l0, 8795602, 315)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
U:
	base.MemoryCopy(m, P, O, n)
	goto V
i:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = 25
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = T
	m.StepsLeft = b - 1
	Fn21422(m, S, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = Q
	goto h
F:
	bn = *(*float64)(unsafe.Add(a, uint32(k)))
	u = bn
	goto d
G:
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	u = base.F64_convert_i64_s(an)
	goto d
H:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if V == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	aS = Fn21413(m, U, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = aS
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = X
	goto I
W:
	W = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U)+83)))
	if aR == W {
		X = W
		goto Y
	}
	goto X
l:
	m.StepsLeft = b - 1
	aY = Fn21473(m, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ad == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	a1 = Fn21413(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = a1
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = af
	z = aY
	goto A
m:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = 25
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = aa
	m.StepsLeft = b - 1
	Fn21422(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 44644816
	goto l
z:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if Y == 0 {
		goto m
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+144)))
	if uint32(aU) <= uint32(l1) {
		goto m
	}
	ab = Y + l1*40
	goto l
Z:
	ae = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+83)))
	if a0 == ae {
		af = ae
		goto ab
	}
	goto aa
B:
	m.StepsLeft = b - 1
	p = Fn5033(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ag = p + 16
	if i != 0 {
		goto ac
	}
ad:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ag))) = uint8(a6)
	s = p
	goto g
ac:
	base.MemoryCopy(m, ag, z, i)
	goto ad
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	s = a7
	goto g
D:
	ah = 6
	goto E
u:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn22419(m, bd, l0, 8795602, 340)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	q = Fn5033(m, j, 1, 24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ai = q + 16
	if j != 0 {
		goto ae
	}
af:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ai))) = uint8(bi)
	t = q
	goto f
ae:
	base.MemoryCopy(m, ai, A, j)
	goto af
w:
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	t = bj
	goto f
x:
	aj = 6
	goto y
}
func Fn22491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bc, c, bd, be, at, au, bf, X, K, w, bg, j, Y, L, av int32
	var x, Z, aw, ax, ay, y, bh, az, bi, z, N, p, bj, k, aa, aA int32
	var aB, bk, ab, O, aC, A, ac, aD, aE, f, bl, bm, ad, ae, bn, af int32
	var bo, bp, bq, br, ag, g, bs, bt, bu, bv, bw, h, bx, by, bz, aF int32
	var bA, bB, aG, bC, l, bD, bE, bF, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, aJ, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var B, q, b1, aK, b2, b3, b4, P, Q, r, b5, n, ah, aL, aM, b6 int32
	var ai, R, aN, C, aj, aO, aP, s, b7, D, ak, S, aQ, aR, aS, aT int32
	var aU, aV, aW, E, T, U, b8, b9, ca, cb, cc, o, cd, ce, cf, al int32
	var F, i, cg, t, am, aX, ch, an, aY, aZ, G, ci, ao, H, cj, a0 int32
	var ap, e, d, I, a1, a2, aq, ck, a3, V, a4, cl, cm, a5, a6, a7 int32
	var a8, a9, cn, co, cp, cq, W, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, cK, v, J, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ba int32
	var ar, bb, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _ = bd, bq, bt, bA, bN, bV, ci, cl, co, cR
	as = 0
	bc = m.G0
	c = bc - 1376
	m.G0 = c
	m.StepsLeft = b - 1
	bd = Fn3190(m, l1, as, as)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = l0 + 200
	au = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if au != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch X - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	if uint32(X-16) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 3
m:
	z = c + 80
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(z))) = -4942790177982912921
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 352
	m.StepsLeft = b - 1
	p = Fn3177(m, l1, N, 1024)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn23852(m, c+288, c+80, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bm)
	cU = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cX
	v = f
	J = 32
c:
	m.StepsLeft = b - 1
	cL = Fn22490(m, v+16, J, at)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cL
	ba = v
r:
	m.G0 = c + 1376
	m.StepsLeft = b
	return ba
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4982(m, au)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto j
b:
	ba = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn8243(m, g)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8447(m, h)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cQ + 16
	m.StepsLeft = b - 1
	cR = Fn4496(m, l2, 0, 9000027, c+32)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
k:
	al = c + 80
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 352
	m.StepsLeft = b - 1
	i = Fn3177(m, l1, F, 1024)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if i != 0 {
		goto u
	}
	e = c + 288
	d = c + 80
	I = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 63
	aq = a1 & a2
	ck = 128
	*(*uint8)(unsafe.Add(a, uint32(I+aq))) = uint8(ck)
	a3 = aq + 1
	V = aq ^ a2
	if 7 < uint32(V) {
		goto v
	}
	if V != 0 {
		goto w
	}
x:
	a4 = 64
	m.StepsLeft = b - 1
	cl = Fn3226(m, d, I, a4)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 0
	a6 = a4
	a7 = cm
y:
	a8 = a6 - 8
	if a8 != 0 {
		goto z
	}
A:
	a9 = a7 << 3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cn
	m.StepsLeft = b - 1
	co = Fn3226(m, d, I, 64)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = 8
	cr = int32(uint32(cq) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cr)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = int32(uint32(cv) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = int32(uint32(cA) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = int32(uint32(cF) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cI)
	m.StepsLeft = b - 1
	Fn23698(m, d, 152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(cK)
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c1
	v = u
	J = 16
	goto c
l:
	P = c + 80
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(P))) = -1167088121787636991
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = c + 352
	m.StepsLeft = b - 1
	r = Fn3177(m, l1, Q, 1024)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	s = c + 80
	b7 = m.G0
	D = b7 - 16
	m.G0 = D
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	S = 16711935
	aQ = 8
	aR = 24
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = base.I32_rotr(ak&S, aQ) | base.I32_rotr(ak, aR)&S
	aS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = base.I32_rotr(aS&S, aQ) | base.I32_rotr(aS, aR)&S
	aT = 56
	aU = int32(uint32(ak)>>3) & 63
	if uint32(aU) < uint32(aT) {
		goto D
	}
	aV = 120
E:
	m.StepsLeft = b - 1
	Fn1549(m, s, 9682832, aV-aU)
	a = m.M
	b = m.StepsLeft
	aW = 8
	m.StepsLeft = b - 1
	Fn1549(m, s, D+aW, aW)
	a = m.M
	b = m.StepsLeft
	E = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 20 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn23698(m, s, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	m.StepsLeft = b - 1
	o = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(ce)
	cY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cZ
	cf = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cf
	v = o
	J = 20
	goto c
o:
	switch X - 17 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	ad = 45672452
e:
	ae = *(*int32)(unsafe.Add(a, _consts[140]))
	if ae != 0 {
		goto J
	}
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 16
	m.StepsLeft = b - 1
	bq = Fn4496(m, l2, 0, 8677153, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn23853(m, c+80, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	a = m.M
	b = m.StepsLeft
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 352
	m.StepsLeft = b - 1
	w = Fn3177(m, l1, K, 1024)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
	ay = c + 288
	m.StepsLeft = b - 1
	Fn23854(m, ay, c+80, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	az = 64
	base.MemoryCopy(m, y+16, ay, az)
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+80)) = uint8(bi)
	v = y
	J = az
	goto c
M:
	j = c + 80
	ar = *(*int64)(unsafe.Add(a, uint32(j)+64))
	bb = ar + base.I64_extend_i32_u(w)<<3
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = bb
	Y = int32(uint32(base.I32_wrap_i64(ar))>>3) & 127
	if uint64(bb) < uint64(ar) {
		goto N
	}
O:
	L = 128 - Y
	if uint32(w) < uint32(L) {
		goto P
	}
	av = c + 160
	if L != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn15294(m, j, av)
	a = m.M
	b = m.StepsLeft
	x = L
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(x+127) {
		goto T
	}
	m.StepsLeft = b - 1
	Fn15294(m, j, K+x)
	a = m.M
	b = m.StepsLeft
	x = x + 128
	goto S
N:
	cT = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = cT + 1
	goto O
f:
	ax = w - Z
	if ax != 0 {
		goto U
	}
V:
	goto L
P:
	Z = 0
	aw = Y
	goto f
Q:
	base.MemoryCopy(m, Y+av, K, L)
	goto R
T:
	Z = x
	aw = 0
	goto f
U:
	base.MemoryCopy(m, j+aw+80, K+Z, ax)
	goto V
q:
	k = c + 80
	aa = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aA = 3
	aB = aa + p<<(uint(aA)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aB
	bk = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bk + base.B2i32(uint32(aB) < uint32(aa)) + int32(uint32(p)>>29)
	ab = int32(uint32(aa)>>(uint(aA)%32)) & 63
	O = 64 - ab
	if uint32(p) < uint32(O) {
		goto W
	}
	aC = c + 120
	if O != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn15288(m, k, aC)
	a = m.M
	b = m.StepsLeft
	A = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(A+63) {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn15288(m, k, N+A)
	a = m.M
	b = m.StepsLeft
	A = A - -64
	goto Z
g:
	aE = p - ac
	if aE != 0 {
		goto ab
	}
ac:
	goto p
W:
	ac = 0
	aD = ab
	goto g
X:
	base.MemoryCopy(m, ab+aC, N, O)
	goto Y
aa:
	ac = A
	aD = 0
	goto g
ab:
	base.MemoryCopy(m, k+aD+40, N+ac, aE)
	goto ac
H:
	ad = 45672716
	goto e
I:
	ad = 45673244
	goto e
ad:
	ag = 0
	m.StepsLeft = b - 1
	g = Fn10818(m, af, ag, 9059171, ag, ag, 135)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn6327(m, af)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	h = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aG = Fn8265(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	m.StepsLeft = b - 1
	l = Fn5030(m, aG+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn8452(m, h, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto s
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = c + 352
	m.StepsLeft = b - 1
	aI = Fn3177(m, l1, aH, 1024)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bH = Fn8454(m, h, aH, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn8243(m, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8447(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM + 16
	m.StepsLeft = b - 1
	bN = Fn4496(m, l2, 0, 9000080, c - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
J:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	af = Fn7114(m, ae+16, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if af != 0 {
		goto ad
	}
	goto K
ae:
	m.StepsLeft = b - 1
	bv = Fn5039(m, 8403918)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv
	goto b
af:
	m.StepsLeft = b - 1
	Fn8243(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz + aF
	m.StepsLeft = b - 1
	bA = Fn4496(m, l2, 0, 9000027, c+aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
ah:
	aJ = 0
	m.StepsLeft = b - 1
	bP = Fn7828(m, h, l, c+80, g, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bX))) = uint8(bY)
	m.StepsLeft = b - 1
	Fn8243(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8447(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	q = Fn5030(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aK = q + 16
	if B != 0 {
		goto aj
	}
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(b2)
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	v = q
	J = b4
	goto c
ai:
	m.StepsLeft = b - 1
	Fn8243(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8447(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU + 16
	m.StepsLeft = b - 1
	bV = Fn4496(m, l2, 0, 8677215, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
aj:
	base.MemoryCopy(m, aK, l, B)
	goto ak
C:
	n = c + 80
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = 3
	aM = ah + r<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b6 + base.B2i32(uint32(aM) < uint32(ah)) + int32(uint32(r)>>29)
	ai = int32(uint32(ah)>>(uint(aL)%32)) & 63
	R = 64 - ai
	if uint32(r) < uint32(R) {
		goto al
	}
	aN = c + 108
	if R != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1552(m, n, aN)
	a = m.M
	b = m.StepsLeft
	C = R
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(C+63) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1552(m, n, Q+C)
	a = m.M
	b = m.StepsLeft
	C = C - -64
	goto ao
h:
	aP = r - aj
	if aP != 0 {
		goto aq
	}
ar:
	goto B
al:
	aj = 0
	aO = ai
	goto h
am:
	base.MemoryCopy(m, ai+aN, Q, R)
	goto an
ap:
	aj = C
	aO = 0
	goto h
aq:
	base.MemoryCopy(m, n+aO+28, Q+aj, aP)
	goto ar
D:
	aV = aT
	goto E
G:
	T = c + 288 + E
	U = s + E
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = int32(uint32(ca) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(cc)
	E = E + 4
	goto F
u:
	t = c + 80
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = (am + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch + base.B2i32(uint32(aX) < uint32(am)) + int32(uint32(i)>>29)
	an = am & 63
	if an != 0 {
		goto as
	}
	ao = F
	H = i
at:
	if uint32(H) < 64 {
		goto au
	}
	m.StepsLeft = b - 1
	cj = Fn3226(m, t, ao, H&-64)
	a = m.M
	b = m.StepsLeft
	a0 = cj
	ap = H & 63
av:
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, c+104, a0, ap)
d:
	goto t
as:
	aY = c + 104
	aZ = aY + an
	G = 64 - an
	if uint32(i) < uint32(G) {
		goto aw
	}
	if G != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	ci = Fn3226(m, t, aY, 64)
	a = m.M
	b = m.StepsLeft
	ao = F + G
	H = i - G
	goto at
aw:
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, aZ, F, i)
	goto d
ax:
	base.MemoryCopy(m, aZ, F, G)
	goto ay
au:
	a0 = ao
	ap = H
	goto av
v:
	a5 = a3
	a6 = V
	a7 = a1
	goto y
w:
	base.MemoryFill(m, a3+I, int32(0), V)
	goto x
z:
	base.MemoryFill(m, a5+I, int32(0), a8)
	goto A
}
func Fn22670(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aj, b, D, e, f, d, E, r, ak, al, am, q, F, s, G int32
	var H, an, t, I, J, u, K, L, ao, l, v, ap, aq, i, ar, as int32
	var j, at, w, N, au, av, aw, ax, ay, n, O, az, P, aA, aB, k int32
	var Q, aC, R, aD, aE, aF, S, T, aG, aH, U, aI, aJ, aK, aL, aM int32
	var V, aN, aO, aP, W, aQ, aR, h, aS, aT, x, X, Y, g, o, y int32
	var Z, aU, aa, aV, ab, z, ac, aW, ad, aX, aY, aZ, ae, af, A, ag int32
	var B, ah, a0, C, a1, a2, a3, a4, ai int32
	var a5 int64
	_, _, _ = aN, aQ, aS
	p = 0
	aj = m.G0
	b = aj - 240
	m.G0 = b
	D = -1
	e = p
	f = p
	d = p
	E = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 1 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ak = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ai = al
l:
	m.G0 = b + 240
	m.StepsLeft = c
	return ai
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto m
a:
	aZ = int32(m.ExcTag)
	a5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = c
	return 0
g:
	Z = 0
	if y == Z {
		goto q
	}
	ab = Z
	z = d
r:
	*(*int32)(unsafe.Add(a, _consts[4])) = o
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4982(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	if y == 0 {
		ai = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4506(m)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
i:
	g = e
	o = f
	y = E
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	q = r + 16
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 0 {
		goto v
	}
	G = s - 1
	H = G + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 47 {
		s = G
		goto u
	}
	t = H
w:
	if t != 0 {
		goto x
	}
	I = q
y:
	J = I
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	u = Fn23721(m, J, 8552637)
	a = m.M
	c = m.StepsLeft
	K = 0
	if u == K {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if L != 46 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	ao = Fn23721(m, q, 8961404)
	a = m.M
	c = m.StepsLeft
	l = 0
	if ao != 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	v = 0
	m.StepsLeft = c - 1
	ap = Fn22635(m, q, F, v, v, b+224, v)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+236)))
	if ar&96 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+170)))
	if aH&240 == 0 {
		h = l
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 14646
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 14647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aJ&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(i)+180))
	W = 0
	m.StepsLeft = c - 1
	aQ = Fn3190(m, aP, W, W)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = l
b:
	aS = 46101744
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	x = b + 16
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	X = b + 12
	Y = 0
	if 0|base.B2i32(X == Y) == Y {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto t
	}
	goto k
v:
	t = 0
	goto w
x:
	I = t + 1
	goto y
A:
	h = 0
	goto b
B:
	if L != 0 {
		J = u + 5
		goto z
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8558958
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	m.StepsLeft = c - 1
	j = Fn4498(m, 4096, 8514031, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	w = b + 184
	N = 0
	base.MemoryFill(m, w, N, int32(40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 == N {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+204))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if O&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	if O&128 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4982(m, n)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto d
	}
	if Q&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4982(m, k)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aF != 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, T)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	base.MemoryCopy(m, l0, b+184, int32(40))
	h = j
	goto b
G:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	goto H
I:
	m.StepsLeft = c - 1
	Fn23726(m, n)
	a = m.M
	c = m.StepsLeft
	goto e
J:
	m.StepsLeft = c - 1
	Fn23726(m, k)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aK = *(*int32)(unsafe.Add(a, _consts[143]))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL*12)))
	V = 0
	m.StepsLeft = c - 1
	aN = Fn3190(m, aM, V, V)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = l
	goto b
K:
	g = h
	o = aT
	y = K
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	goto K
q:
	*(*int32)(unsafe.Add(a, _consts[144])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	aU = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = c - 1
	aa = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = aa
	z = aa
	goto r
s:
	m.StepsLeft = c - 1
	Fn23726(m, g)
	a = m.M
	c = m.StepsLeft
	goto c
o:
	ae = int32(a5)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 12
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.B2i32(ah == B)|base.B2i32(ag == B) == B {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if C != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn23505(m, A, af)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 == ag {
		goto O
	}
	C = 0
P:
	goto M
O:
	C = ah
	goto P
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	D = C
	e = a1
	f = a2
	d = a3
	E = af
	goto h
}
func Fn23126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, i, aP, aQ, w, P, aR, aS, Q, aT, e, R, x, S, aU int32
	var T, U, V, aV, y, aW, W, X, aX, aY, Y, aZ, g, z, a0, A int32
	var B, C, Z, a1, aa, l, D, a2, q, ab, a3, ac, a4, ad, a5, r int32
	var a6, a7, a8, E, a9, ba, ae, af, ag, ah, ai, aj, bb, bc, bd, be int32
	var bf, bg, bh, bi, ak, al, F, bj, am, f, bk, an, bl, bm, bn, G int32
	var bo, bp, ao, bq, br, s, bs, n, ap, H, bt, bu, bv, bw, bx, by int32
	var bz, j, h, aq, ar, d, bA, bB, bC, as, bD, at, I, bE, au, av int32
	var aw, ax, bF, bG, bH, J, bI, bJ, ay, bK, bL, bM, az, K, bN, t int32
	var aA, bO, aB, bP, aC, bQ, u, v, aD, aE, aF, aG, bR, k, o, bS int32
	var aH, bT, aI, L, bU, aJ, aK, bV, bW, N, bX, bY, aL, bZ, b0, p int32
	var b1, O, b2, b3, b4, b5, b6, aM, b7, b8, b9, ca, cb, aN, cc, cd int32
	var ce int32
	_, _, _ = bq, bK, b7
	aO = m.G0
	c = aO - 32
	m.G0 = c
	i = l0 - 72
	if l1 != 0 {
		goto t
	}
	w = l0 + -64
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if P != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	e = Q
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 0 {
		goto v
	}
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4521(m, S, 8745873, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
t:
	m.StepsLeft = b - 1
	aP = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		e = aP
		goto m
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn4617(m, P)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	e = aS
	goto m
x:
	T = l0 - 44
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(l1 == 0)&base.B2i32(U == 2) != 0 {
		goto f
	}
	if U == 1 {
		goto y
	}
	y = x
z:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aW == 17 {
		goto f
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	X = l0 - 56
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if aX != 0 {
		goto A
	}
	Y = W
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+44))
	g = aZ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	if Y != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if D == 0 {
		goto F
	}
	if q == 0 {
		goto G
	}
H:
	if a2 != 0 {
		goto I
	}
	ac = 8
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	if D != 0 {
		goto K
	}
	ad = 0
L:
	m.StepsLeft = b - 1
	a5 = Fn5077(m, a4, ad)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		r = 1
		goto i
	}
G:
	r = 0
i:
	if r == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	E = Fn23129(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ba&64 != 0 {
		goto M
	}
	ae = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ag = Fn23713(m, af)
	a = m.M
	b = m.StepsLeft
	ah = 0
	if ah < ag {
		goto P
	}
	ai = ah
Q:
	aj = ai
R:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 0 {
		goto S
	}
T:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn747(m, c, bf, aj, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[53]))
	if bh != 0 {
		goto b
	}
n:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	g = bi
	goto C
v:
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x != 0 {
		goto x
	}
	goto w
b:
	m.StepsLeft = b - 1
	Fn4617(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 0 {
		goto U
	}
V:
	F = 0
	m.StepsLeft = b - 1
	Fn4521(m, F, 8745873, F)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = F
W:
	m.StepsLeft = b - 1
	f = Fn23127(m, i, am)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if an == 3 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl == 2 {
		goto X
	}
	s = 0
	switch an {
	case 0:
		goto Y
	default:
	case 2:
		j = f
		h = s
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto Z
	}
aa:
	ap = 0
	j = ap
	h = ap
d:
	aq = l0 - 48
	ar = l0 - 52
	d = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bA != 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bC != 0 {
		goto j
	}
	if d == 0 {
		goto p
	}
	as = 1
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(as) < uint32(bD-3) {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if at == 0 {
		au = as
		goto ab
	}
	I = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bE {
	case 0:
		goto ad
	default:
	case 9, 10, 13, 32:
		goto ae
	}
p:
	au = 0
ab:
	av = au
af:
	if av == 0 {
		goto ag
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == 3 {
		goto e
	}
	az = aw
ah:
	if az == 1 {
		goto ai
	}
aj:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto e
	}
	if v == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	aD = Fn23713(m, v)
	a = m.M
	b = m.StepsLeft
	aE = 0
	if aE < aD {
		goto al
	}
	aF = aE
am:
	aG = aF
an:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bS != 3 {
		goto k
	}
	if o == 0 {
		goto q
	}
	aH = 1
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aH) < uint32(bT-3) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if aI == 0 {
		aJ = aH
		goto ao
	}
	L = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch bU {
	case 0:
		goto aq
	default:
	case 9, 10, 13, 32:
		goto ar
	}
q:
	aJ = 0
ao:
	aK = aJ
as:
	if aK != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn23129(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if bY&64 != 0 {
		goto at
	}
	aL = 262
au:
	aM = aL
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if h != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn23130(m, e, v, aG, c+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	if ca != 0 {
		goto b
	}
e:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cb == 17 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		d = aN
		goto o
	}
	m.StepsLeft = b - 1
	cc = Fn23133(m, i, aN, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = cc
	goto o
y:
	m.StepsLeft = b - 1
	V = Fn23127(m, i, x)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	y = V
	goto z
A:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = base.B2i32(aY == 3)
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	A = a0 + 16
	if z == A {
		goto ax
	}
	if z == 0 {
		goto ay
	}
	if A == 0 {
		goto az
	}
	B = z
	C = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Z != a1 {
		goto aB
	}
	aa = 1
	if Z != 0 {
		B = B + aa
		C = C + aa
		goto aA
	}
	l = 1
g:
	if l == 0 {
		goto n
	}
	goto E
ax:
	l = 1
	goto g
ay:
	l = 0
	goto g
az:
	l = 0
	goto g
aB:
	l = 0
	goto g
F:
	ab = 1
	if q == 0 {
		r = ab
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a3 != 0 {
		goto H
	}
	r = ab
	goto i
I:
	ac = 12
	goto J
K:
	ad = D + 16
	goto L
M:
	ae = 6
	goto N
O:
	aj = 0
	goto R
P:
	ai = ag
	goto Q
S:
	m.StepsLeft = b - 1
	bc = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn23130(m, e, 8499269, 11, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto T
U:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		am = al
		goto W
	}
	goto V
Z:
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bt == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bu != 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bv != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bw == bx {
		j = n
		h = s
		goto d
	}
	m.StepsLeft = b - 1
	by = Fn23131(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = by
	h = 1
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	G = Fn23129(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bp&64 != 0 {
		goto aC
	}
	ao = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	m.StepsLeft = b - 1
	bq = Fn4602(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto aa
aC:
	ao = 6
	goto aD
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bs
	h = s
	goto d
h:
	j = n
	h = s
	goto d
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax != 3 {
		az = ax
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	J = Fn23129(m, bH, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bJ&64 != 0 {
		goto aE
	}
	ay = 262
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	m.StepsLeft = b - 1
	bK = Fn4602(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	if bM == 0 {
		goto e
	}
	goto b
ad:
	av = 1
	goto af
ae:
	I = I + 1
	goto ac
aE:
	ay = 6
	goto aF
ai:
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if K == 0 {
		goto aG
	}
	if t == 0 {
		goto aH
	}
aI:
	if bN != 0 {
		goto aJ
	}
	aB = 8
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(t+aB)))
	if K != 0 {
		goto aL
	}
	aC = 0
aM:
	m.StepsLeft = b - 1
	bQ = Fn5077(m, bP, aC)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		u = 1
		goto l
	}
aH:
	u = 0
l:
	if u == 0 {
		goto e
	}
	goto aj
aG:
	aA = 1
	if t == 0 {
		u = aA
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bO != 0 {
		goto aI
	}
	u = aA
	goto l
aJ:
	aB = 12
	goto aK
aL:
	aC = K + 16
	goto aM
ak:
	aG = 0
	goto an
al:
	aF = aD
	goto am
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	p = Fn23132(m, bZ, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = b2 + 1
	if k == 0 {
		goto s
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if b3 == 0 {
		goto s
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b4&64 == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
s:
	m.StepsLeft = b - 1
	Fn6231(m, p, d, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p + 72
	aM = 776
	goto av
aq:
	aK = 1
	goto as
ar:
	L = L + 1
	goto ap
at:
	aL = 6
	goto au
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
	goto aO
aw:
	m.StepsLeft = b - 1
	b7 = Fn4602(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn23423(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, c, af, ag, ah, A, ai, aj, ak, al, d, B, am, an, C int32
	var ao, ap, aq, D, ar, r, j, s, q, t, as, w, x, u, E, F int32
	var at, G, au, H, av, I, aw, J, ax, ay, g, h, az, aA, K, aB int32
	var aC, v, aD, k, aE, aF, f, aG, y, aH, aI, l, aJ, aK, aL, n int32
	var aM, aN, aO, o, aP, aQ, aR, L, aS, aT, N, O, aU, aV, P, aW int32
	var aX, Q, aY, R, aZ, S, a0, T, a1, U, a2, a3, V, W, a4, a5 int32
	var X, a6, a7, Y, a8, z, a9, Z, ba, bb, aa, bc, e, ab, bd, i int32
	var ac, ad int32
	_, _, _, _, _ = az, aE, aJ, aM, aP
	p = 0
	ae = m.G0
	c = ae - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(p)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 99
	*(*int32)(unsafe.Add(a, uint32(c+44))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+60))) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 116
	if ag == 8 {
		goto f
	}
	A = p
g:
	m.StepsLeft = b - 1
	ai = Fn729(m, af, A, 9009432, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if d == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+124))
	C = 0
	m.StepsLeft = b - 1
	ao = Fn24003(m, an, C, C)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	j = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = 0
	as = base.B2i32(s|q == t)
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+99)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if u != 0 {
		goto j
	}
	E = t
k:
	if as&base.B2i32(w == t)|E != 0 {
		i = j
		goto c
	}
	if s|q == t {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn23379(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J == -1 {
		i = j
		goto c
	}
	ay = m.G0
	g = ay - 80
	m.G0 = g
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
o:
	if v == 0 {
		goto p
	}
	f = -1
	if v == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = aG
r:
	if y == 0 {
		e = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch aH - 13 {
	case 0:
		goto e
	default:
	case 2:
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9058039
	n = 0
	m.StepsLeft = b - 1
	aM = Fn5542(m, n, n, n, aL, n, 25, 1, 3, n, n, n, n, n, 8524179, g+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = f
b:
	m.G0 = g + 80
	if e < 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn23361(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ab == -1 {
		i = j
		goto c
	}
	i = e + J + ab
c:
	ac = i
t:
	if ac == -1 {
		goto u
	}
	ad = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return
f:
	A = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	B = 0
	m.StepsLeft = b - 1
	Fn4521(m, B, 8459385, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8695093
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	if ap == 8 {
		goto w
	}
	D = 2
x:
	m.StepsLeft = b - 1
	Fn698(m, D, 8598905, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
w:
	D = 1
	goto x
j:
	E = x
	goto k
l:
	F = 0
	if base.B2i32(r == F)|base.B2i32(w == F) != 0 {
		i = j
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn23379(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn23364(m, d, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if H == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn23361(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == -1 {
		i = j
		goto c
	}
	ac = G + H + I
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9058315
	h = 0
	m.StepsLeft = b - 1
	az = Fn5542(m, h, h, h, h, h, 25, 1, 3, h, h, h, h, h, 8524179, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = -1
	goto b
n:
	v = 0
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9058039
	k = 0
	m.StepsLeft = b - 1
	aE = Fn5542(m, k, k, k, aD, k, 25, 1, 3, k, k, k, k, k, 8524179, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = -1
	goto b
q:
	y = 0
	goto r
e:
	if s != 0 {
		goto y
	}
	R = 0
	if q == R {
		z = R
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	S = Fn5339(m, aZ, 8855435)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if S < 0 {
		e = f
		goto b
	}
	T = S
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn5339(m, a1, 9018264)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if U < 0 {
		e = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d + 28
	m.StepsLeft = b - 1
	W = Fn5308(m, a3, 1, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W < 0 {
		e = f
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = Fn5339(m, a5, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if X < 0 {
		e = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn5308(m, a7, 1, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if Y < 0 {
		e = f
		goto b
	}
	z = T + U + W + X + Y
z:
	if u == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Z = Fn5339(m, a9, 9015491)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Z < 0 {
		e = f
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = Fn5339(m, bb, u)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if aa < 0 {
		e = f
		goto b
	}
	e = z + Z + aa
	goto b
s:
	if u == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 9057725
	l = 0
	m.StepsLeft = b - 1
	aJ = Fn5542(m, l, l, l, aI, l, 25, 1, 3, l, l, l, l, l, 8524179, g - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = f
	goto b
y:
	if q == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	L = Fn5339(m, aR, 9015482)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L < 0 {
		e = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	N = d + 28
	m.StepsLeft = b - 1
	O = Fn5308(m, aT, 1, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 0 {
		e = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn5339(m, aV, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P < 0 {
		e = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn5308(m, aX, 1, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if Q < 0 {
		e = f
		goto b
	}
	T = L + O + P + Q
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 9058387
	o = 0
	m.StepsLeft = b - 1
	aP = Fn5542(m, o, o, o, aO, o, 25, 1, 3, o, o, o, o, o, 8524179, g+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = f
	goto b
B:
	e = z
	goto b
u:
	ad = 2
	goto v
}
func Fn23731(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if base.B2i32(l3|h == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if h == i {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	s = aW
	av = n
	K = l
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = bb
	j = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = 16 - aY
	av = a7
	K = a8
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
