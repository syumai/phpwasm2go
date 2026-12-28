package p73

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p67"
	"unsafe"
)

func Fn822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, g, d, h, al, am, u, v, F, G, H, w, I, J, an, K int32
	var j, ao, i, L, x, y, N, O, o, ap, P, aq, Q, z, ar, R int32
	var as, q, S, at, r, T, p, au, A, B, U, V, k, s, av, aw int32
	var W, l, ax, X, ay, e, az, aA, aB, f, aC, aD, Y, aE, aF, aG int32
	var Z, c, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, n, a5, a6, a7, aa, a8 int32
	var a9, C, ab, ba, ac, t, bb, bc, bd, D, be, ad, bf, ae, bg, af int32
	var bh, bi, bj, bk, bl, ag, ah, bm, bn, bo, bp, bq, E, ai, br, aj int32
	var bs, bt, bu, bv, bw, bx, by int64
	_, _, _, _ = aE, aS, bi, bl
	ak = m.G0
	g = ak - 80
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch h - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if 1 < uint32(h) {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	q = an
h:
	S = base.I32_extend8_s(q)
	if 57 < S {
		goto b
	}
	if S <= 47 {
		goto n
	}
o:
	r = d + 16
	T = g + 4
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = base.B2i32(au == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(r+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		l = p
		goto d
	}
	U = h - A
	V = 10
	if base.B2i32(V < U)|base.B2i32(U == V)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	s = A + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	if h == s {
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	W = (aw - 48) & 255
	if 9 < uint32(W) {
		l = p
		goto d
	}
	k = k*10 + W
	s = s + 1
	goto p
i:
	m.G0 = g + 80
	m.StepsLeft = b
	return aj
g:
	aj = -1
	goto i
c:
	aj = 0
	goto i
b:
	X = d + 16
	m.StepsLeft = b - 1
	ay = Fn23713(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4550(m, 9012487, 6, X, ay, 8912267, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = m.G0
	f = aB - 160
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aC&64 == 0 {
		goto r
	}
	Y = 6
s:
	aE = 46101093
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = Y
	Z = 8
	c = f + Z
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	aN = 46008176
	bs = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bt
	m.StepsLeft = b - 1
	Fn431(m, aN, 4)
	a = m.M
	b = m.StepsLeft
	bu = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bu
	aO = 46008212
	bv = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bv
	m.StepsLeft = b - 1
	Fn431(m, aO, Z)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP
	bw = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bx
	m.StepsLeft = b - 1
	Fn550(m)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	aS = 46101068
	by = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(by, int64(32))
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a2
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a3
	m.StepsLeft = b - 1
	Fn668(m, f+144, aA)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	m.StepsLeft = b - 1
	n = Fn5022(m, 32768)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 16
	m.StepsLeft = b - 1
	a6 = Fn648(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	if a6 != 0 {
		goto t
	}
	t = aa
u:
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(g+76))) = bb
	m.StepsLeft = b - 1
	Fn657(m, f+8)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aF)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if bd == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+144))
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = be - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4982(m, D)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
j:
	m.G0 = f + 160
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&64 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bg - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto f
	}
	if ae&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	if t == 0 {
		goto g
	}
	bi = 46101336
	bj = *(*int32)(unsafe.Add(a, _consts[28]))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, _consts[28])) = bk
	bl = 46101144
	ag = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ag | 320
	ah = g + 8
	m.StepsLeft = b - 1
	Fn4795(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4836(m, l0, t+12, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = ag
	*(*int32)(unsafe.Add(a, _consts[28])) = bj
	m.StepsLeft = b - 1
	Fn4796(m, ah)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn621(m, t)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+76))
	E = bq
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	Fn4982(m, E)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ai != 0 {
		E = ai
		goto w
	}
	goto c
e:
	K = d + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(j != 39)&base.B2i32(j != 34) != 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+K-1))))
	if ao != j {
		goto k
	}
	i = h - 2
	if i != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		goto b
	}
	z = Q
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	ar = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ar&64 != 0 {
		goto z
	}
	R = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	goto c
m:
	u = d + 16
	v = 8674610
	F = 5
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G == H {
		goto C
	}
	J = G - H
D:
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if al == 1819047278 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if am != 1702195828 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
C:
	w = 1
	I = F - w
	if I != 0 {
		u = u + w
		v = v + w
		F = I
		goto B
	}
	J = 0
	goto D
k:
	if h != 2 {
		q = j
		goto h
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if as != 23899 {
		q = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10696252
	goto c
x:
	L = d + 17
	x = i
	y = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	o = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	P = o + 16
	if i != 0 {
		goto H
	}
I:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(aq)
	z = o
	goto y
G:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if N == 92 {
		goto b
	}
	O = 1
	if j != N {
		x = x - O
		y = y + O
		goto F
	}
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	base.MemoryCopy(m, P, L, i)
	goto I
z:
	R = 6
	goto A
n:
	if q != 45 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((at-58)&255) < 246 {
		goto b
	}
	goto o
J:
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto c
d:
	goto J
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 45 {
		goto K
	}
	if k < 0 {
		l = p
		goto d
	}
L:
	l = 1
	goto d
K:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0 - k
	goto L
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	Y = 262
	goto s
t:
	m.StepsLeft = b - 1
	Fn621(m, aa)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	C = a9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn4982(m, C)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ab != 0 {
		C = ab
		goto M
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ac
	t = ac
	goto u
v:
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, c, at, h, v, bl, bm, au, av, J, K, L, N, bn, bo, aw int32
	var ax, O, ay, bp, bq, br, bs, az, bt, w, bu, aA, aB, P, Q, R int32
	var S, bv, bw, aC, aD, T, bx, x, aE, by, y, bz, i, j, bA, aF int32
	var bB, aG, d, aH, bC, bD, U, V, bE, aI, W, aJ, z, A, bF, aK int32
	var bG, bH, aL, X, aM, Y, B, bI, aN, bJ, bK, bL, bM, Z, k, C int32
	var aO, aa, bN, D, aP, l, bO, ab, ac, aQ, aR, f, E, bP, bQ, aS int32
	var g, bR, bS, bT, bU, bV, bW, bX, bY, F, G, bZ, n, o, b0, aT int32
	var b1, aU, e, H, aV, aW, aX, ad, p, ae, q, af, aY, b2, b3, ag int32
	var aZ, a0, a1, ah, ai, b4, b5, b6, a2, a3, a4, aj, r, ak, s, al int32
	var a5, b7, b8, am, a6, a7, a8, an, ao, b9, ca, cb, a9, ap, ba, t int32
	var cc, cd, bb, bc, u, bd, be, ce, bf, cf, cg, ch, ci, cj, I, aq int32
	var ar, bg, bh, bi, bj, ck, cl, cm, as, cn, co int32
	_ = bC
	bk = m.G0
	c = bk - 32
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, _consts[30]))
	if at != 0 {
		goto r
	}
	h = l4
s:
	switch l3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	h = at
	goto s
g:
	I = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bb + I
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bg = 0
	if base.B2i32(base.B2i32(ar == 9)|base.B2i32(ar == 61) == bg)&base.B2i32(ar != 32) == bg {
		goto x
	}
	bh = u - I - 4
	m.StepsLeft = b - 1
	bi = Fn4552(m, l4, aq, bh)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto y
	}
	as = bi
z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if cn != 7 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, _consts[30])) = co
	goto b
h:
	cj = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(cj)
	goto b
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	m.StepsLeft = b - 1
	cg = Fn5040(m, bf+16, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cg
	m.StepsLeft = b - 1
	Fn85(m, 46014152, c+8)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
u:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(H) < 4 {
		goto h
	}
	aV = e + 16
	aW = 8864838
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aX != 0 {
		goto B
	}
	a1 = aW
C:
	ah = a1
	ai = 0
i:
	m.StepsLeft = b - 1
	b4 = Fn23599(m, ai)
	a = m.M
	b = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	m.StepsLeft = b - 1
	b6 = Fn23599(m, b5)
	a = m.M
	b = m.StepsLeft
	if b4-b6 == 0 {
		goto D
	}
	a3 = 8817294
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if a4 != 0 {
		goto E
	}
	a8 = a3
F:
	an = a8
	ao = 0
j:
	m.StepsLeft = b - 1
	b9 = Fn23599(m, ao)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	m.StepsLeft = b - 1
	cb = Fn23599(m, ca)
	a = m.M
	b = m.StepsLeft
	if b9-cb != 0 {
		goto h
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(a9)
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(a9)
	ap = e + 20
	ba = H - 4
	t = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(ap+ba) {
		goto H
	}
	bb = ap
	bc = ba
I:
	if bc == 0 {
		goto b
	}
	u = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 4 {
		goto g
	}
	bd = e + 15 + u
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if base.B2i32(be != 92)&base.B2i32(be != 47) != 0 {
		goto g
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ce)
	u = u - 1
	goto J
v:
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == 0 {
		goto K
	}
	U = aH
L:
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(V+(bE|U)<<2)))
	if aI == -1 {
		goto k
	}
	W = aI + V
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aJ == d {
		Y = W
		goto l
	}
	z = W
	A = aJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(bF != U) != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK != bG {
		goto m
	}
	m.StepsLeft = b - 1
	bH = Fn23700(m, A+16, d+16, aK)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		Y = z
		goto l
	}
m:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == -1 {
		goto k
	}
	X = aL + V
	aM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aM != d {
		z = X
		A = aM
		goto M
	}
	Y = X
l:
	B = Y
N:
	if B != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	aN = Fn23725(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	m.StepsLeft = b - 1
	Fn4555(m, aN, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bL = Fn4588(m, h, bK, c+8)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Z = bL
Q:
	if l2 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < aa {
		goto d
	}
	if aa <= 47 {
		goto R
	}
S:
	D = k + 16
	aP = c + 28
	l = 0
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ab = base.B2i32(bO == 45)
	ac = int32(*(*int8)(unsafe.Add(a, uint32(D+ab))))
	if base.B2i32(ac == 48)&base.B2i32(2 <= uint32(C)) != 0 {
		g = l
		goto c
	}
	aQ = C - ab
	aR = 10
	if base.B2i32(aR < aQ)|base.B2i32(aQ == aR)&base.B2i32(51 <= ac) != 0 {
		g = l
		goto c
	}
	f = ac - 48
	E = ab + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	if C == E {
		goto U
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	aS = (bQ - 48) & 255
	if 9 < uint32(aS) {
		g = l
		goto c
	}
	f = f*10 + aS
	E = E + 1
	goto T
t:
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bl != 0 {
		x = v
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bm == 9 {
		goto V
	}
	w = v
W:
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bu != 14 {
		x = w
		goto e
	}
	aA = w + 16
	aB = 8590161
	if aA == aB {
		goto X
	}
	P = aA
	Q = aB
	R = 14
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto Z
	}
	S = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[33]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[33]))))
	if aC == aD {
		P = P + S
		Q = Q + S
		R = R - S
		goto Y
	}
	T = aC - aD
o:
	if T == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = bx
e:
	m.StepsLeft = b - 1
	aE = Fn4588(m, h, x, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bz&64 != 0 {
		goto aa
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	j = Fn4980(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	aF = j + 16
	if i != 0 {
		goto ab
	}
ac:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aF))) = uint8(bB)
	aG = j
ad:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	goto b
V:
	au = v + 16
	av = 8590780
	if au == av {
		goto ae
	}
	J = au
	K = av
	L = 9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto ag
	}
	N = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[33]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[33]))))
	if aw == ax {
		J = J + N
		K = K + N
		L = L - N
		goto af
	}
	O = aw - ax
p:
	if O == 0 {
		goto ah
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bt != 0 {
		x = az
		goto e
	}
	w = az
	goto W
ae:
	O = 0
	goto p
ag:
	O = 0
	goto p
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	bq = Fn5040(m, ay+16, bp)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	m.StepsLeft = b - 1
	Fn85(m, 46014180, c+8)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
X:
	T = 0
	goto o
Z:
	T = 0
	goto o
aa:
	aG = y
	goto ad
ab:
	base.MemoryCopy(m, aF, y+16, i)
	goto ac
K:
	m.StepsLeft = b - 1
	bC = Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = bD
	goto L
k:
	B = 0
	goto N
O:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bI == 7 {
		Z = B
		goto Q
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bZ&64 != 0 {
		goto ai
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	o = Fn4980(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	aT = o + 16
	if n != 0 {
		goto aj
	}
ak:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aT))) = uint8(b1)
	aU = o
	goto q
n:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	bX = Fn4602(m, bW, l1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	F = bX
	goto f
d:
	m.StepsLeft = b - 1
	bU = Fn4588(m, aO, k, l1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	F = bU
	goto f
R:
	if aa != 45 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((bN-58)&255) < 246 {
		goto d
	}
	goto S
al:
	if g == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bS = Fn4604(m, aO, bR, l1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = bS
	goto f
c:
	goto al
U:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bP == 45 {
		goto am
	}
	if f < 0 {
		g = l
		goto c
	}
an:
	g = 1
	goto c
am:
	if f-1 < 0 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0 - f
	goto an
ai:
	aU = G
	goto q
aj:
	base.MemoryCopy(m, aT, G+16, n)
	goto ak
B:
	ad = e + 17
	p = aW
	ae = 3
	q = aX
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = 0
	if base.B2i32(af == aY)|base.B2i32(ae == aY) != 0 {
		ah = p
		ai = q
		goto i
	}
	if q != af {
		goto ap
	}
aq:
	ag = 1
	aZ = p + ag
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 != 0 {
		ad = ad + ag
		p = aZ
		ae = ae - ag
		q = a0
		goto ao
	}
	a1 = aZ
	goto C
ap:
	m.StepsLeft = b - 1
	b2 = Fn23599(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn23599(m, af)
	a = m.M
	b = m.StepsLeft
	if b2 != b3 {
		ah = p
		ai = q
		goto i
	}
	goto aq
D:
	a2 = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(a2)
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(a2)
	bb = e + 20
	bc = H - 4
	goto I
E:
	aj = e + 17
	r = a3
	ak = 3
	s = a4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a5 = 0
	if base.B2i32(al == a5)|base.B2i32(ak == a5) != 0 {
		an = r
		ao = s
		goto j
	}
	if s != al {
		goto as
	}
at:
	am = 1
	a6 = r + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a7 != 0 {
		aj = aj + am
		r = a6
		ak = ak - am
		s = a7
		goto ar
	}
	a8 = a6
	goto F
as:
	m.StepsLeft = b - 1
	b7 = Fn23599(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn23599(m, al)
	a = m.M
	b = m.StepsLeft
	if b7 != b8 {
		an = r
		ao = s
		goto j
	}
	goto at
H:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cd)
	t = t + 1
	goto G
x:
	I = I + 1
	goto w
y:
	m.StepsLeft = b - 1
	bj = Fn23725(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	m.StepsLeft = b - 1
	Fn4555(m, bj, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn4595(m, l4, aq, bh, c+8)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	as = cl
	goto z
}
func Fn1909(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, av, i, aw, ax, ay, J, az, c, r, K, aA, aB, j, L, g int32
	var N, h, s, t, aC, d, aD, u, v, O, aE, P, aF, e, Q, aG int32
	var aH, w, x, aI, R, y, S, k, l, aJ, T, aK, aL, U, z, V int32
	var A, B, aM, W, aN, aO, X, aP, n, aQ, aR, Y, aS, Z, aa, aT int32
	var aU, aV, aW, aX, C, aY, ab, aZ, o, ac, ad, ae, a0, p, D, a1 int32
	var a2, af, a3, a4, a5, ag, ah, ai, a6, E, a7, a8, a9, aj, ak, ba int32
	var F, bb, bc, al, am, bd, G, H, be, an, bf, bg, ao, bh, q, bi int32
	var f, bj, ap, bk, aq, bl, ar, bm, as, at, bn, bo, bp, bq, au, br int32
	var bs, bt, bu, bv, bw, bx int32
	_, _, _, _, _, _ = ax, aG, aN, aU, a4, bb
	I = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	aw = *(*int32)(unsafe.Add(a, _consts[35]))
	if aw == I {
		goto l
	}
m:
	az = m.G0
	c = az - 16
	m.G0 = c
	r = i + 12
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+36))
	j = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn5029(m, j, 4080)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	j = bv
	goto n
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
l:
	ax = 46097572
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn4982(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
o:
	L = I
	g = aA
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if au != 0 {
		goto s
	}
e:
	m.G0 = c + 16
	goto p
r:
	N = 0
	h = L
	s = N
	t = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if t < aC {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn5029(m, g, 4088)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = h
	g = bo
	goto q
u:
	d = g + s
	aD = *(*int32)(unsafe.Add(a, uint32(d+20)))
	switch aD - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		q = h
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if bi == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = bj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq == 26 {
		goto y
	}
	as = f
	at = aq
z:
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, as)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	h = q
	s = s + 16
	t = t + 1
	goto t
f:
	q = 1
	goto c
w:
	if h&1 == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bh | 256
	goto f
v:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if h&1 != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(v)+4))
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = aX | 256
		goto f
	}
	O = 0
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = aE + 44
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	e = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == O {
		goto B
	}
	w = Q
C:
	x = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aI|w)<<2)))
	if R == -1 {
		goto g
	}
	y = R + x
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == e {
		A = y
		goto h
	}
	k = y
	l = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aJ != w) != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != aK {
		goto i
	}
	m.StepsLeft = b - 1
	aL = Fn23700(m, l+16, e+16, T)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		A = k
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == -1 {
		goto g
	}
	z = U + x
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != e {
		k = z
		l = V
		goto D
	}
	A = z
h:
	B = A
E:
	if B != 0 {
		goto F
	}
	W = O
G:
	aN = 46097556
	aO = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3256(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 46097556
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aV - 1
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = Z
	goto c
B:
	m.StepsLeft = b - 1
	aG = Fn4536(m, e)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = aH
	goto C
g:
	B = 0
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	W = aM
	goto G
a:
	m.StepsLeft = b
	return
H:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT | 256
	goto I
A:
	C = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if ab&65280 != 0 {
		goto J
	}
K:
	o = d + 8
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	if a0&32 == ad {
		goto j
	}
	p = ac + 40
	D = ad
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(a1) <= uint32(D) {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a2 == 0 {
		goto M
	}
	af = p + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 | 2
M:
	p = p + 16
	D = D + 1
	goto L
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	goto K
N:
	a4 = 46097556
	a5 = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[35])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn3256(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	a9 = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 46097556
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bc - 1
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	if bd&32 == F {
		goto k
	}
	G = al + 40
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(be) <= uint32(H) {
		goto k
	}
	an = G + 4
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf & -3
	G = G + 16
	H = H + 1
	goto Q
j:
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba | 256
	goto P
R:
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = base.B2i32(aj != F)
	goto c
k:
	goto R
x:
	m.StepsLeft = b - 1
	Fn4697(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bl&2 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	at = bm
	goto z
s:
	m.StepsLeft = b - 1
	Fn4614(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn5027(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, ap, c, t, I, aq, l, ar, u, v, w, J, as, x, at, K int32
	var L, N, au, y, O, av, aw, f, ax, ay, z, az, P, Q, A, B int32
	var C, D, aA, aB, R, S, E, n, T, U, V, aC, aD, aE, aF, o int32
	var d, aG, aH, aI, W, aJ, aK, i, aL, X, Y, aM, aN, Z, aO, aa int32
	var aP, aQ, ab, aR, aS, aT, aU, aV, aW, aX, F, aY, aZ, a0, a1, ac int32
	var a2, a3, a4, a5, a6, ad, a7, a8, a9, ba, bb, bc, ae, af, ag, g int32
	var bd, ah, j, be, bf, bg, bh, bi, bj, bk, bl, ai, bm, bn, aj, bo int32
	var p, bp, ak, h, bq, al, k, br, bs, bt, bu, bv, bw, am, bx, by int32
	var bz, an, G, bA, bB, ao, bC, bD, H, bE, q, bF, bG, bH, r, s int32
	_, _, _, _, _, _, _, _, _ = aP, aT, a3, a5, a7, a9, bk, by, bG
	e = 0
	ap = m.G0
	c = ap - 624
	m.G0 = c
	if l3 == e {
		l = e
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn3215(m, l3, 8556481, 8477248)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		l = e
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(t)+8)))
	if I == 1 {
		l = e
		goto d
	}
	if I != 6 {
		u = e
		goto q
	}
	aq = *(*int32)(unsafe.Add(b, uint32(t)))
	l = aq
d:
	m.StepsLeft = a - 1
	ar = Fn2720(m, l)
	b = m.M
	a = m.StepsLeft
	u = ar
q:
	if u == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	aw = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn2722(m, u, l1, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		s = e
		goto e
	}
	ay = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if ay == 0 {
		r = e
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z == 0 {
		n = e
		goto g
	}
	az = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if az != 4 {
		n = e
		goto g
	}
	P = z + 16
	Q = 8485300
	if P == Q {
		goto s
	}
	A = P
	B = Q
	C = 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto u
	}
	D = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[33]))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[33]))))
	if R == S {
		A = A + D
		B = B + D
		C = C - D
		goto t
	}
	E = R - S
h:
	n = base.B2i32(E == 0)
g:
	T = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if T == 0 {
		goto v
	}
	V = T
w:
	aC = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = V
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = aC
	m.StepsLeft = a - 1
	aD = Fn4496(m, c+108, 0, 8787214, c+96)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+108))
	o = 0
	m.StepsLeft = a - 1
	d = Fn837(m, aF, aD, 8, 2, o, o, l3, o, o)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn4982(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = 0
	if d == W {
		q = W
		goto i
	}
	m.StepsLeft = a - 1
	Fn3212(m, d, l3)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l3 == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aK == 0 {
		goto j
	}
	i = 0
	m.StepsLeft = a - 1
	Fn3176(m, l3, 2, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
j:
	X = c + 112
	m.StepsLeft = a - 1
	Y = Fn2825(m, d, X)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if uint32(Y-300) <= 4294967195 {
		goto x
	}
	aa = 0
	if n != 0 {
		goto y
	}
	ae = aa
	af = e
z:
	ag = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if ag != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	bk = Fn3181(m, d, 9058688, 16)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
B:
	ai = c + 112
	m.StepsLeft = a - 1
	bm = Fn2825(m, d, ai)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = bm - 300
	if uint32(aj) <= 99 {
		goto C
	}
	if 4294967196 <= uint32(aj) {
		goto c
	}
b:
	q = d
i:
	m.StepsLeft = a - 1
	Fn2723(m, f)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bG = Fn3171(m, q, 3)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
k:
	s = 0
e:
	m.G0 = c + 624
	m.StepsLeft = a
	return s
f:
	if l5 == 0 {
		s = r
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = f
	s = r
	goto e
c:
	if l6 != 0 {
		goto D
	}
E:
	if l7 != 0 {
		goto F
	}
G:
	if l4 == 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = ae
	r = d
	goto f
r:
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[41]))
	if w == v {
		y = v
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(w)+12))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if as == 1 {
		N = J
		goto m
	}
	m.StepsLeft = a - 1
	x = Fn3240(m, w)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	switch at - 1 {
	case 0:
		N = x
		goto m
	case 1:
		goto H
	default:
		y = v
	}
l:
	O = y
I:
	*(*int32)(unsafe.Add(b, uint32(c))) = O
	m.StepsLeft = a - 1
	Fn4525(m, 8571434, c)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
m:
	au = *(*int32)(unsafe.Add(b, uint32(N)+8))
	y = au + 16
	goto l
H:
	K = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if K != 0 {
		goto J
	}
	L = 8593089
K:
	O = L
	goto I
J:
	L = K + 16
	goto K
a:
	m.StepsLeft = a
	return 0
s:
	E = 0
	goto h
u:
	E = 0
	goto h
v:
	U = 21
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = U
	V = U
	goto w
x:
	if l3 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aN == 0 {
		goto b
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn3176(m, l3, 9, 2, X, Y, Z, Z)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	aP = Fn3181(m, d, 9058948, 10)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = c + 112
	m.StepsLeft = a - 1
	aR = Fn2825(m, d, ab)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 234 {
		F = aa
		goto n
	}
	m.StepsLeft = a - 1
	aT = Fn3181(m, d, 9058968, 10)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn2825(m, d, ab)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 334 {
		F = d
		goto n
	}
	m.StepsLeft = a - 1
	Fn3110(m, l0, l3, l2, 56, 8965884, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	aY = Fn838(m, d, 57, 0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 <= aY {
		goto L
	}
M:
	ac = 0
	m.StepsLeft = a - 1
	Fn3110(m, l0, l3, l2, 56, 8713437, ac)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn3171(m, d, 3)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = ac
	goto i
N:
	m.StepsLeft = a - 1
	a5 = Fn3181(m, d, 9059027, 8)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = c + 112
	m.StepsLeft = a - 1
	a7 = Fn2825(m, d, ad)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn3181(m, d, 9058959, 8)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn2825(m, d, ad)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = F
	af = base.B2i32(F != 0) | base.B2i32(uint32(bb-200) < 100)
	goto z
L:
	m.StepsLeft = a - 1
	a0 = Fn839(m, d, 1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto N
	}
	goto M
A:
	m.StepsLeft = a - 1
	g = Fn2827(m, ag)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != ah {
		goto P
	}
Q:
	if base.B2i32(uint32(j) < uint32(ah)) == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = g + 16
	m.StepsLeft = a - 1
	Fn3110(m, l0, l3, l2, 66, 8517162, c - -64)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
P:
	be = int32(*(*uint8)(unsafe.Add(b, uint32(j+(g+16)))))
	m.StepsLeft = a - 1
	bf = Fn23592(m, be)
	b = m.M
	a = m.StepsLeft
	if bf == 0 {
		j = j + 1
		goto O
	}
	goto Q
R:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = g
	m.StepsLeft = a - 1
	Fn3189(m, d, 9058884, c+80)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	if l3 == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bo == 0 {
		goto o
	}
	p = 0
	m.StepsLeft = a - 1
	Fn3176(m, l3, 3, p, ai, p, p, p)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	ak = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if ak != 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(b, _consts[42]))
	if am != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	by = Fn3181(m, d, 9058671, 16)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
p:
	an = c + 112
	m.StepsLeft = a - 1
	G = Fn2825(m, d, an)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if uint32(G-300) <= 4294967195 {
		goto U
	}
	if l3 == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bD == 0 {
		goto c
	}
	H = 0
	m.StepsLeft = a - 1
	Fn3176(m, l3, 10, H, c+112, G, H, H)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
S:
	m.StepsLeft = a - 1
	h = Fn2827(m, ak)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(h)+12))
	k = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != al {
		goto W
	}
X:
	if base.B2i32(uint32(k) < uint32(al)) == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h + 16
	m.StepsLeft = a - 1
	Fn3110(m, l0, l3, l2, 66, 8518354, c+32)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, h)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
W:
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+(h+16)))))
	m.StepsLeft = a - 1
	bs = Fn23592(m, br)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		k = k + 1
		goto V
	}
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h
	m.StepsLeft = a - 1
	Fn3189(m, d, 9058862, c+48)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, h)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto p
T:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = am
	m.StepsLeft = a - 1
	Fn3189(m, d, 9058862, c+16)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto p
U:
	if l3 == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bB == 0 {
		goto b
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn3176(m, l3, 10, 2, an, G, ao, ao)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(b, uint32(l6))) = n
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l7))) = af
	goto G
}
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, d9, d, ae, ea, eb, ec, ed, cn, N, bl, bm, co, cp, ee int32
	var af, bn, cq, bo, ef, bp, eg, eh, cr, ei, bq, cs, ct, cu, br, ej int32
	var bs, ek, bt, el, em, en, bu, cv, eo, ag, cw, ep, cx, eq, er, es int32
	var O, et, eu, cy, ev, ew, x, e, f, c, ah, ex, ai, bv, aj, ey int32
	var ak, bw, al, ez, cz, am, bx, an, eA, cA, i, j, P, cB, eB, ao int32
	var by, eC, cC, cD, cE, cF, bz, cG, bA, y, z, ap, cH, eD, cI, cJ int32
	var cK, aq, eE, ar, bB, as, eF, at, bC, au, eG, cL, av, bD, aw, eH int32
	var cM, k, l, Q, cN, eI, ax, bE, eJ, cO, cP, cQ, cR, bF, cS, bG int32
	var A, B, ay, cT, eK, cU, cV, cW, az, eL, aA, bH, aB, eM, aC, bI int32
	var aD, eN, cX, aE, bJ, aF, eO, cY, n, o, R, cZ, eP, aG, bK, eQ int32
	var c0, c1, c2, c3, bL, c4, bM, C, D, aH, c5, eR, c6, c7, c8, aI int32
	var eS, aJ, bN, aK, eT, aL, bO, aM, eU, c9, aN, bP, aO, eV, da, p int32
	var q, S, eW, aP, bQ, eX, db, dc, dd, de, bR, df, bS, E, F, aQ int32
	var dg, eY, dh, di, dj, aR, eZ, aS, bT, aT, e0, aU, bU, aV, e1, dk int32
	var aW, bV, aX, e2, dl, r, s, T, e3, aY, bW, e4, dm, dn, do, dp int32
	var bX, dq, bY, G, H, aZ, dr, e5, ds, dt, du, a0, e6, a1, bZ, a2 int32
	var e7, a3, b0, a4, e8, dv, a5, b1, a6, e9, dw, t, u, U, fa, a7 int32
	var b2, fb, dx, dy, dz, dA, b3, dB, b4, I, J, a8, dC, fc, dD, dE int32
	var dF, a9, fd, ba, b5, bb, fe, bc, b6, bd, ff, dG, be, b7, bf, fg int32
	var dH, v, w, V, fh, bg, b8, fi, dI, dJ, dK, dL, b9, dM, ca, K int32
	var L, bh, dN, fj, dO, dP, dQ, cb, fk, cc, fl, cd, fm, fn, fo, bi int32
	var dR, dS, W, X, Y, dT, bj, dU, Z, fp, fq, fr, fs, dV, dW, ft int32
	var ce, cf, cg, ch, aa, fu, fv, fw, fx, dX, dY, bk, fy, fz, fA, fB int32
	var dZ, ci, d0, cj, fC, ck, fD, fE, d1, fF, cl, d2, d3, ab, d4, ac int32
	var cm, fG, fH, fI, d5, fJ, d6, d7, fK, fL, fM, d8, fN, ad int32
	_, _, _, _, _, _, _, _ = eg, el, fm, fq, fv, fz, fD, fH
	h = l2
	g = l3
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	cn = base.B2i32(l4 == -1)
	N = eb
	bl = ec
	bm = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl != 0 {
		goto E
	}
	if l5 != 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ej + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bs) < uint32(ek) {
		bu = bs
		cv = br
		goto H
	}
	bt = bs
I:
	m.StepsLeft = b - 1
	el = Fn5063(m, d+8, bt, 0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = bt
	cv = en
H:
	eo = 10
	*(*uint8)(unsafe.Add(a, uint32(bu+cv+15))) = uint8(eo)
	ag = bu
t:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+ag)+16)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	er = Fn3181(m, l0, cx+16, eq)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto r
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if et&64 != 0 {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	cy = eu - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4982(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return er
c:
	N = N + (ea<<1&8 ^ 24)
	bl = bl - 1
	bm = ad
	goto D
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = ab
	ac = bm + 1
	if ed != ac {
		goto J
	}
K:
	if x == 0 {
		ad = ac
		goto c
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fL&64 != 0 {
		ad = ac
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(x)))
	d8 = fM - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		ad = ac
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, x)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ad = ac
	goto c
L:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci != 0 {
		goto M
	}
	ck = c
N:
	m.StepsLeft = b - 1
	fD = Fn5063(m, d+8, ck, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cl = ck
	d2 = d1
	d3 = fF
O:
	if c == 0 {
		ab = cl
		goto s
	}
	base.MemoryCopy(m, d2+d3+16, f, c)
	ab = cl
	goto s
b:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto P
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fk + 1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cc) < uint32(fl) {
		bi = cc
		dR = cb
		goto Q
	}
	cd = cc
R:
	m.StepsLeft = b - 1
	fm = Fn5063(m, d+8, cd, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cd
	dR = fo
Q:
	*(*uint8)(unsafe.Add(a, uint32(bi+dR+15))) = uint8(g)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bi
	W = bi
	X = f
	Y = dS
	dT = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < uint32(f+c) {
		goto T
	}
	bk = W + 1
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fy) <= uint32(bk) {
		goto U
	}
	dZ = Y
V:
	*(*uint8)(unsafe.Add(a, uint32(bk+dZ+15))) = uint8(g)
	ab = bk
	goto s
u:
	f = e + 16
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = 0
	if base.B2i32(f&3 == ah)|base.B2i32(c == ah) == ah {
		goto W
	}
	i = f
	j = c
	P = base.B2i32(c != ah)
k:
	if P == 0 {
		goto v
	}
	cB = h & 255
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(cB == eB)|base.B2i32(uint32(j) < 4) == 0 {
		goto X
	}
	cG = i
	bA = j
Y:
	if bA == 0 {
		goto v
	}
	y = cG
	z = bA
d:
	ap = y
	cH = z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if h&255 == eD {
		goto aa
	}
	cI = 1
	cJ = cH - cI
	if cJ != 0 {
		ap = ap + cI
		cH = cJ
		goto Z
	}
v:
	cK = 0
ab:
	if cK != 0 {
		goto b
	}
	aq = 0
	if base.B2i32(f&3 == aq)|base.B2i32(c == aq) == aq {
		goto ac
	}
	k = f
	l = c
	Q = base.B2i32(c != aq)
l:
	if Q == 0 {
		goto w
	}
	cN = g & 255
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(cN == eI)|base.B2i32(uint32(l) < 4) == 0 {
		goto ad
	}
	cS = k
	bG = l
ae:
	if bG == 0 {
		goto w
	}
	A = cS
	B = bG
e:
	ay = A
	cT = B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if g&255 == eK {
		goto ag
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		ay = ay + cU
		cT = cV
		goto af
	}
w:
	cW = 0
ah:
	if cW != 0 {
		goto b
	}
	if cn == 0 {
		goto ai
	}
aj:
	aI = 0
	if base.B2i32(f&3 == aI)|base.B2i32(c == aI) == aI {
		goto ak
	}
	p = f
	q = c
	S = base.B2i32(c != aI)
m:
	if S == 0 {
		goto x
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(10 == eW)|base.B2i32(uint32(q) < 4) == 0 {
		goto al
	}
	df = p
	bS = q
am:
	if bS == 0 {
		goto x
	}
	E = df
	F = bS
f:
	aQ = E
	dg = F
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if 10 == eY {
		goto ao
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aQ = aQ + dh
		dg = di
		goto an
	}
x:
	dj = 0
ap:
	if dj != 0 {
		goto b
	}
	aR = 0
	if base.B2i32(f&3 == aR)|base.B2i32(c == aR) == aR {
		goto aq
	}
	r = f
	s = c
	T = base.B2i32(c != aR)
n:
	if T == 0 {
		goto y
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(13 == e3)|base.B2i32(uint32(s) < 4) == 0 {
		goto ar
	}
	dq = r
	bY = s
as:
	if bY == 0 {
		goto y
	}
	G = dq
	H = bY
g:
	aZ = G
	dr = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 13 == e5 {
		goto au
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		aZ = aZ + ds
		dr = dt
		goto at
	}
y:
	du = 0
av:
	if du != 0 {
		goto b
	}
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(c == a0) == a0 {
		goto aw
	}
	t = f
	u = c
	U = base.B2i32(c != a0)
o:
	if U == 0 {
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(9 == fa)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	dB = t
	b4 = u
ay:
	if b4 == 0 {
		goto z
	}
	I = dB
	J = b4
h:
	a8 = I
	dC = J
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if 9 == fc {
		goto aA
	}
	dD = 1
	dE = dC - dD
	if dE != 0 {
		a8 = a8 + dD
		dC = dE
		goto az
	}
z:
	dF = 0
aB:
	if dF != 0 {
		goto b
	}
	a9 = 0
	if base.B2i32(f&3 == a9)|base.B2i32(c == a9) == a9 {
		goto aC
	}
	v = f
	w = c
	V = base.B2i32(c != a9)
p:
	if V == 0 {
		goto A
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(32 == fh)|base.B2i32(uint32(w) < 4) == 0 {
		goto aD
	}
	dM = v
	ca = w
aE:
	if ca == 0 {
		goto A
	}
	K = dM
	L = ca
i:
	bh = K
	dN = L
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if 32 == fj {
		goto aG
	}
	dO = 1
	dP = dN - dO
	if dP != 0 {
		bh = bh + dO
		dN = dP
		goto aF
	}
A:
	dQ = 0
aH:
	if dQ == 0 {
		goto L
	}
	goto b
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	x = 0
	e = ew
	goto u
E:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if co == 6 {
		goto aI
	}
	if co == 0 {
		ad = bm
		goto c
	}
	m.StepsLeft = b - 1
	cp = Fn4723(m, N)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		x = cp
		e = cp
		goto u
	}
a:
	m.StepsLeft = b
	return 0
F:
	af = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 0 {
		goto aJ
	}
	bp = af
aK:
	m.StepsLeft = b - 1
	eg = Fn5063(m, d+8, bp, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bq = bp
	cs = cr
	ct = ei
aL:
	if af == 0 {
		ag = bq
		goto t
	}
	cu = 16
	base.MemoryCopy(m, cs+ct+cu, l5+cu, af)
	ag = bq
	goto t
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = cq + af
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bo) < uint32(ef) {
		bq = bo
		cs = bn
		ct = cq
		goto aL
	}
	bp = bo
	goto aK
G:
	bt = 1
	goto I
W:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ex == h&255 {
		goto aM
	}
	ai = c - 1
	bv = 0
	aj = e + 17
	if base.B2i32(aj&3 == bv)|base.B2i32(ai == bv) != 0 {
		i = aj
		j = ai
		P = base.B2i32(ai != bv)
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey == h&255 {
		y = aj
		z = ai
		goto d
	}
	ak = c - 2
	bw = 0
	al = e + 18
	if base.B2i32(al&3 == bw)|base.B2i32(ak == bw) != 0 {
		i = al
		j = ak
		P = base.B2i32(ak != bw)
		goto k
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ez == h&255 {
		y = al
		z = ak
		goto d
	}
	cz = 3
	am = c - cz
	bx = 0
	an = e + 19
	if base.B2i32(an&cz == bx)|base.B2i32(am == bx) != 0 {
		i = an
		j = am
		P = base.B2i32(am != bx)
		goto k
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eA == h&255 {
		y = an
		z = am
		goto d
	}
	cA = c - 4
	i = e + 20
	j = cA
	P = base.B2i32(cA != 0)
	goto k
aM:
	y = f
	z = c
	goto d
X:
	ao = i
	by = j
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = eC ^ cB*16843009
	cD = -2139062144
	if (16843008-cC|cC)&cD != cD {
		y = ao
		z = by
		goto d
	}
	cE = 4
	cF = ao + cE
	bz = by - cE
	if 3 < uint32(bz) {
		ao = cF
		by = bz
		goto aN
	}
	cG = cF
	bA = bz
	goto Y
aa:
	cK = ap
	goto ab
ac:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eE == g&255 {
		goto aO
	}
	ar = c - 1
	bB = 0
	as = e + 17
	if base.B2i32(as&3 == bB)|base.B2i32(ar == bB) != 0 {
		k = as
		l = ar
		Q = base.B2i32(ar != bB)
		goto l
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eF == g&255 {
		A = as
		B = ar
		goto e
	}
	at = c - 2
	bC = 0
	au = e + 18
	if base.B2i32(au&3 == bC)|base.B2i32(at == bC) != 0 {
		k = au
		l = at
		Q = base.B2i32(at != bC)
		goto l
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eG == g&255 {
		A = au
		B = at
		goto e
	}
	cL = 3
	av = c - cL
	bD = 0
	aw = e + 19
	if base.B2i32(aw&cL == bD)|base.B2i32(av == bD) != 0 {
		k = aw
		l = av
		Q = base.B2i32(av != bD)
		goto l
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eH == g&255 {
		A = aw
		B = av
		goto e
	}
	cM = c - 4
	k = e + 20
	l = cM
	Q = base.B2i32(cM != 0)
	goto l
aO:
	A = f
	B = c
	goto e
ad:
	ax = k
	bE = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	cO = eJ ^ cN*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		A = ax
		B = bE
		goto e
	}
	cQ = 4
	cR = ax + cQ
	bF = bE - cQ
	if 3 < uint32(bF) {
		ax = cR
		bE = bF
		goto aP
	}
	cS = cR
	bG = bF
	goto ae
ag:
	cW = ay
	goto ah
ai:
	az = 0
	if base.B2i32(f&3 == az)|base.B2i32(c == az) == az {
		goto aQ
	}
	n = f
	o = c
	R = base.B2i32(c != az)
q:
	if R == 0 {
		goto B
	}
	cZ = l4 & 255
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(cZ == eP)|base.B2i32(uint32(o) < 4) == 0 {
		goto aR
	}
	c4 = n
	bM = o
aS:
	if bM == 0 {
		goto B
	}
	C = c4
	D = bM
j:
	aH = C
	c5 = D
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if l4&255 == eR {
		goto aU
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aH = aH + c6
		c5 = c7
		goto aT
	}
B:
	c8 = 0
aV:
	if c8 != 0 {
		goto b
	}
	goto aj
aQ:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eL == l4&255 {
		goto aW
	}
	aA = c - 1
	bH = 0
	aB = e + 17
	if base.B2i32(aB&3 == bH)|base.B2i32(aA == bH) != 0 {
		n = aB
		o = aA
		R = base.B2i32(aA != bH)
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eM == l4&255 {
		C = aB
		D = aA
		goto j
	}
	aC = c - 2
	bI = 0
	aD = e + 18
	if base.B2i32(aD&3 == bI)|base.B2i32(aC == bI) != 0 {
		n = aD
		o = aC
		R = base.B2i32(aC != bI)
		goto q
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eN == l4&255 {
		C = aD
		D = aC
		goto j
	}
	cX = 3
	aE = c - cX
	bJ = 0
	aF = e + 19
	if base.B2i32(aF&cX == bJ)|base.B2i32(aE == bJ) != 0 {
		n = aF
		o = aE
		R = base.B2i32(aE != bJ)
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eO == l4&255 {
		C = aF
		D = aE
		goto j
	}
	cY = c - 4
	n = e + 20
	o = cY
	R = base.B2i32(cY != 0)
	goto q
aW:
	C = f
	D = c
	goto j
aR:
	aG = n
	bK = o
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = eQ ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		C = aG
		D = bK
		goto j
	}
	c2 = 4
	c3 = aG + c2
	bL = bK - c2
	if 3 < uint32(bL) {
		aG = c3
		bK = bL
		goto aX
	}
	c4 = c3
	bM = bL
	goto aS
aU:
	c8 = aH
	goto aV
ak:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eS == 10 {
		goto aY
	}
	aJ = c - 1
	bN = 0
	aK = e + 17
	if base.B2i32(aK&3 == bN)|base.B2i32(aJ == bN) != 0 {
		p = aK
		q = aJ
		S = base.B2i32(aJ != bN)
		goto m
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eT == 10 {
		E = aK
		F = aJ
		goto f
	}
	aL = c - 2
	bO = 0
	aM = e + 18
	if base.B2i32(aM&3 == bO)|base.B2i32(aL == bO) != 0 {
		p = aM
		q = aL
		S = base.B2i32(aL != bO)
		goto m
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eU == 10 {
		E = aM
		F = aL
		goto f
	}
	c9 = 3
	aN = c - c9
	bP = 0
	aO = e + 19
	if base.B2i32(aO&c9 == bP)|base.B2i32(aN == bP) != 0 {
		p = aO
		q = aN
		S = base.B2i32(aN != bP)
		goto m
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eV == 10 {
		E = aO
		F = aN
		goto f
	}
	da = c - 4
	p = e + 20
	q = da
	S = base.B2i32(da != 0)
	goto m
aY:
	E = f
	F = c
	goto f
al:
	aP = p
	bQ = q
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	db = eX ^ 168430090
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		E = aP
		F = bQ
		goto f
	}
	dd = 4
	de = aP + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aP = de
		bQ = bR
		goto aZ
	}
	df = de
	bS = bR
	goto am
ao:
	dj = aQ
	goto ap
aq:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eZ == 13 {
		goto a0
	}
	aS = c - 1
	bT = 0
	aT = e + 17
	if base.B2i32(aT&3 == bT)|base.B2i32(aS == bT) != 0 {
		r = aT
		s = aS
		T = base.B2i32(aS != bT)
		goto n
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e0 == 13 {
		G = aT
		H = aS
		goto g
	}
	aU = c - 2
	bU = 0
	aV = e + 18
	if base.B2i32(aV&3 == bU)|base.B2i32(aU == bU) != 0 {
		r = aV
		s = aU
		T = base.B2i32(aU != bU)
		goto n
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e1 == 13 {
		G = aV
		H = aU
		goto g
	}
	dk = 3
	aW = c - dk
	bV = 0
	aX = e + 19
	if base.B2i32(aX&dk == bV)|base.B2i32(aW == bV) != 0 {
		r = aX
		s = aW
		T = base.B2i32(aW != bV)
		goto n
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if e2 == 13 {
		G = aX
		H = aW
		goto g
	}
	dl = c - 4
	r = e + 20
	s = dl
	T = base.B2i32(dl != 0)
	goto n
a0:
	G = f
	H = c
	goto g
ar:
	aY = r
	bW = s
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	dm = e4 ^ 218959117
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		G = aY
		H = bW
		goto g
	}
	do = 4
	dp = aY + do
	bX = bW - do
	if 3 < uint32(bX) {
		aY = dp
		bW = bX
		goto a1
	}
	dq = dp
	bY = bX
	goto as
au:
	du = aZ
	goto av
aw:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e6 == 9 {
		goto a2
	}
	a1 = c - 1
	bZ = 0
	a2 = e + 17
	if base.B2i32(a2&3 == bZ)|base.B2i32(a1 == bZ) != 0 {
		t = a2
		u = a1
		U = base.B2i32(a1 != bZ)
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e7 == 9 {
		I = a2
		J = a1
		goto h
	}
	a3 = c - 2
	b0 = 0
	a4 = e + 18
	if base.B2i32(a4&3 == b0)|base.B2i32(a3 == b0) != 0 {
		t = a4
		u = a3
		U = base.B2i32(a3 != b0)
		goto o
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if e8 == 9 {
		I = a4
		J = a3
		goto h
	}
	dv = 3
	a5 = c - dv
	b1 = 0
	a6 = e + 19
	if base.B2i32(a6&dv == b1)|base.B2i32(a5 == b1) != 0 {
		t = a6
		u = a5
		U = base.B2i32(a5 != b1)
		goto o
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if e9 == 9 {
		I = a6
		J = a5
		goto h
	}
	dw = c - 4
	t = e + 20
	u = dw
	U = base.B2i32(dw != 0)
	goto o
a2:
	I = f
	J = c
	goto h
ax:
	a7 = t
	b2 = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a7)))
	dx = fb ^ 151587081
	dy = -2139062144
	if (16843008-dx|dx)&dy != dy {
		I = a7
		J = b2
		goto h
	}
	dz = 4
	dA = a7 + dz
	b3 = b2 - dz
	if 3 < uint32(b3) {
		a7 = dA
		b2 = b3
		goto a3
	}
	dB = dA
	b4 = b3
	goto ay
aA:
	dF = a8
	goto aB
aC:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fd == 32 {
		goto a4
	}
	ba = c - 1
	b5 = 0
	bb = e + 17
	if base.B2i32(bb&3 == b5)|base.B2i32(ba == b5) != 0 {
		v = bb
		w = ba
		V = base.B2i32(ba != b5)
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fe == 32 {
		K = bb
		L = ba
		goto i
	}
	bc = c - 2
	b6 = 0
	bd = e + 18
	if base.B2i32(bd&3 == b6)|base.B2i32(bc == b6) != 0 {
		v = bd
		w = bc
		V = base.B2i32(bc != b6)
		goto p
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ff == 32 {
		K = bd
		L = bc
		goto i
	}
	dG = 3
	be = c - dG
	b7 = 0
	bf = e + 19
	if base.B2i32(bf&dG == b7)|base.B2i32(be == b7) != 0 {
		v = bf
		w = be
		V = base.B2i32(be != b7)
		goto p
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if fg == 32 {
		K = bf
		L = be
		goto i
	}
	dH = c - 4
	v = e + 20
	w = dH
	V = base.B2i32(dH != 0)
	goto p
a4:
	K = f
	L = c
	goto i
aD:
	bg = v
	b8 = w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = fi ^ 538976288
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		K = bg
		L = b8
		goto i
	}
	dK = 4
	dL = bg + dK
	b9 = b8 - dK
	if 3 < uint32(b9) {
		bg = dL
		b8 = b9
		goto a5
	}
	dM = dL
	ca = b9
	goto aE
aG:
	dQ = bh
	goto aH
P:
	cd = 1
	goto R
T:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cn == 0 {
		goto a6
	}
a7:
	dU = 0
	if dT|base.B2i32(g != bj) != 0 {
		ce = W
		cf = bj
		cg = Y
		ch = dU
		goto C
	}
	Z = W + 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fp) <= uint32(Z) {
		goto a8
	}
	dV = Y
a9:
	*(*uint8)(unsafe.Add(a, uint32(Z+dV+15))) = uint8(g)
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = Z
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ce = Z
	cf = ft
	cg = dW
	ch = dU
C:
	aa = ce + 1
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fu) <= uint32(aa) {
		goto ba
	}
	dX = cg
bb:
	*(*uint8)(unsafe.Add(a, uint32(aa+dX+15))) = uint8(cf)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = aa
	W = aa
	X = X + 1
	Y = dY
	dT = ch
	goto S
a6:
	if l4 == bj {
		ce = W
		cf = bj
		cg = Y
		ch = 1
		goto C
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	fq = Fn5063(m, d+8, Z, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = fs
	goto a9
ba:
	m.StepsLeft = b - 1
	fv = Fn5063(m, d+8, aa, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = fx
	goto bb
U:
	m.StepsLeft = b - 1
	fz = Fn5063(m, d+8, bk, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = fB
	goto V
M:
	d0 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = d0 + c
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cj) < uint32(fC) {
		cl = cj
		d2 = ci
		d3 = d0
		goto O
	}
	ck = cj
	goto N
J:
	cm = ab + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fG) <= uint32(cm) {
		goto bc
	}
	d6 = d4
	d7 = ab
bd:
	*(*uint8)(unsafe.Add(a, uint32(d7+d6)+16)) = uint8(h)
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = cm
	goto K
bc:
	m.StepsLeft = b - 1
	fH = Fn5063(m, d+8, cm, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = fJ
	goto bd
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ac, c, s, z, A, ad, B, C, g, o, d, l, p, D, ae int32
	var af, ag, ah, ai, E, aj, F, ak, al, am, G, an, t, ao, ap, aq int32
	var ar, as, H, at, u, au, av, I, aw, ax, ay, J, az, aA, aB, h int32
	var f, i, aC, j, aD, K, L, aE, N, v, aF, aG, aH, aI, O, q int32
	var aJ, aK, aL, P, Q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R int32
	var aW, S, aX, T, aY, U, aZ, a0, a1, e, k, a2, V, W, a3, X int32
	var w, a4, a5, a6, a7, Y, r, a8, a9, ba, bb, bc, bd, be, Z, bf int32
	var aa, bg, ab, bh, x, n int32
	var bi, bj, bk, bl, bm int64
	_, _, _ = aM, aS, bb
	y = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == y {
		goto q
	}
	if s&1 != 0 {
		goto r
	}
	B = l0 + 24
	C = l0 + 28
s:
	g = 0
	o = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(C) {
		goto u
	}
	F = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ak == 0 {
		n = F
		goto c
	}
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bj
	n = F
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return n
q:
	n = 1
	goto c
r:
	z = s & -2
	A = z + 8
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = A + ad<<2
	goto s
d:
	g = x
	o = o + 4
	goto t
b:
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	bm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	m.StepsLeft = b - 1
	k = Fn4817(m, e+16)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 10 {
		goto v
	}
	X = l1
	w = V
w:
	switch w {
	case 0:
		Y = 8615200
		goto k
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	a7 = Fn686(m, w)
	a = m.M
	b = m.StepsLeft
	r = a7
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bb = Fn4819(m, ba, e+28, e+24, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	m.StepsLeft = b - 1
	Fn4523(m, 8829383, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	ab = 32
	m.G0 = e + ab
	m.StepsLeft = b - 1
	Fn4698(m, c+ab)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = 0
	goto c
g:
	h = m.G0
	f = h + -64
	m.G0 = f
	bk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bk
	m.StepsLeft = b - 1
	i = Fn4817(m, h+-16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bl
	m.StepsLeft = b - 1
	j = Fn4817(m, h+-24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto B
	}
	N = l1
	v = K
C:
	switch v {
	case 0:
		O = 8615200
		goto l
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	aI = Fn686(m, v)
	a = m.M
	b = m.StepsLeft
	q = aI
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = h + -4
	Q = h + -8
	m.StepsLeft = b - 1
	aM = Fn4819(m, aL, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aS = Fn4819(m, aR, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = j
	aU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	m.StepsLeft = b - 1
	Fn4523(m, 8588558, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	S = aW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto i
	}
	if R&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if T&64 != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aY - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto j
	}
	if T&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4982(m, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	m.G0 = f - -64
	m.StepsLeft = b - 1
	Fn4698(m, c+32)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	n = 0
	goto c
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if H&65280 != 0 {
		goto J
	}
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = c + 16
	m.StepsLeft = b - 1
	aw = Fn3281(m, av, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto L
	}
	J = c + 16
	m.StepsLeft = b - 1
	az = Fn4760(m, c+32, J)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if az != 0 {
		x = g
		goto d
	}
	goto g
m:
	x = d
	goto d
n:
	if g != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if G&65280 != 0 {
		goto M
	}
N:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aq = Fn3281(m, ap, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto m
o:
	if base.B2i32(l&32 == 0)|base.B2i32(p != 4) != 0 {
		goto b
	}
	goto n
u:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(l)>>(uint(p)%32))&1 != 0 {
		goto p
	}
	D = 0
	if base.B2i32(l&29360128 == D)|base.B2i32(p != 8) == D {
		goto O
	}
	if l2 != 0 {
		goto o
	}
	if p == 1 {
		goto b
	}
P:
	E = 12
	if l&112|base.B2i32(l&E == E) != 0 {
		goto n
	}
	goto b
p:
	if g == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aj == 0 {
		x = g
		goto d
	}
	goto g
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	m.StepsLeft = b - 1
	ah = Fn3289(m, ae, c+8, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	if l2 == 0 {
		goto P
	}
	goto o
a:
	m.StepsLeft = b
	return 0
M:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	goto N
J:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4698(m, I)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	v = aE
	goto C
l:
	q = O
	goto h
E:
	O = 8660671
	goto l
D:
	q = 8674610
	goto h
F:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = aH + 16
	goto h
G:
	m.StepsLeft = b - 1
	Fn23726(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
H:
	m.StepsLeft = b - 1
	Fn23726(m, j)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	w = a3
	goto w
k:
	r = Y
	goto e
y:
	Y = 8660671
	goto k
x:
	r = 8674610
	goto e
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	r = a6 + 16
	goto e
A:
	m.StepsLeft = b - 1
	Fn23726(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, B, C, ag, k, n, D, E, F, G, c, H, I int32
	var g, ah, J, K, ai, L, aj, ak, al, q, am, N, an, O, ao, ap int32
	var aq, P, ar, as, at, au, av, r, aw, Q, ax, R, ay, az, S, aA int32
	var aB, aC, aD, s, aE, T, aF, U, aG, aH, aI, aJ, h, aK, aL, aM int32
	var aN, aO, V, aP, aQ, d, i, aR, W, aS, aT, aU, aV, t, aW, e int32
	var aX, aY, u, aZ, a0, v, a1, a2, a3, a4, a5, X, a6, w, a7, l int32
	var a8, o, a9, x, ba, bb, y, Y, bc, j, bd, Z, be, bf, bg, bh int32
	var z, bi, aa, bj, ab, bk, bl, bm, bn, bo, A, bp, ac, bq, ad, br int32
	var bs, bt int32
	var bu int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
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
	Fn3511(m)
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
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4697(m, bk)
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
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4697(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bt + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ag
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4584(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = W
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3512(m, t, aW, l0)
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
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto v
	}
	w = e
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
i:
	bu = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	o = l
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Y&65280 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z == 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3510(m, c, as, l0+at, l1, l0)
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
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4697(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ai == J {
		goto z
	}
	L = 0
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3509(m, g, K+L, l0+aj, l1, l0)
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
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4697(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4420(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	L = 16
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3318(m, S)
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
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aF - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4697(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4556(m)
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
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto B
	}
	X = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = X
		goto i
	}
	w = X
	goto w
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3324(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn4697(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, r, B, C, ae, p, l, D, E, F, G, c, H, I int32
	var h, af, ag, J, ah, ai, K, L, s, N, aj, ak, al, am, O, an int32
	var ao, ap, P, aq, ar, as, at, i, au, av, aw, ax, ay, Q, az, aA int32
	var R, aB, aC, aD, t, aE, aF, S, aG, d, j, aH, T, aI, aJ, aK int32
	var aL, u, aM, e, aN, U, V, aO, aP, n, aQ, aR, v, aS, aT, aU int32
	var aV, aW, W, aX, w, aY, f, aZ, a0, q, x, a1, X, a2, o, a3 int32
	var y, a4, a5, z, Y, a6, k, a7, Z, a8, a9, ba, bb, bc, bd, A int32
	var be, aa, bf, ab, bg, bh, bi int32
	ac = m.G0
	g = ac - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ad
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
	Fn3511(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aB != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3321(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if be == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bf - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4697(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bi + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ae
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	T = Fn4584(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&64 != 0 {
		u = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3516(m, u, l0+aM, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aO == 0 {
		goto u
	}
	n = V
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		f = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto w
	}
	w = e
x:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aY
	f = w
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ == 10 {
		goto y
	}
	q = n
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if X&65280 == 0 {
		o = f
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	o = f
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a5
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if Y&65280 == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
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
e:
	m.StepsLeft = b - 1
	Fn3509(m, h, K, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4420(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn3321(m, L, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 46101488
	goto e
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3510(m, c, l0+ak, l0+al, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ah == 0 {
		goto C
	}
	K = J
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N == 0 {
		goto B
	}
	if N != 10 {
		t = s
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto e
C:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		K = 46101488
		goto D
	}
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn3318(m, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aq == 0 {
		goto E
	}
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	i = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if av != 2 {
		d = c
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	m.StepsLeft = b - 1
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn3321(m, P, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto F
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn3321(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 46101488
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto G
	}
	W = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		f = W
		goto i
	}
	w = W
	goto x
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3324(m, e, n, 8, int32(uint32(aU)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto j
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = a0 + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4697(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ax, f, T, U, ay, az, c, e, V, aA, aB, q, aC, r, aD int32
	var aE, i, aF, w, aG, aH, d, x, aI, aJ, aK, aL, j, W, aM, aN int32
	var X, Y, aO, y, z, Z, aP, aa, A, ab, s, t, aQ, ac, aR, aS int32
	var ad, B, ae, C, D, af, aT, aU, aV, ag, ah, aW, aX, E, ai, aY int32
	var k, aZ, a0, a1, a2, F, a3, a4, G, aj, a5, H, a6, ak, a7, a8 int32
	var al, I, J, a9, ba, bb, g, bc, bd, K, be, bf, bg, bh, bi, am int32
	var bj, L, bk, h, bl, bm, u, N, bn, an, bo, o, bp, O, bq, br int32
	var P, ao, bs, l, bt, bu, bv, bw, ap, bx, by, bz, bA, bB, bC, Q int32
	var bD, aq, p, ar, as, at, bE, R, au, bF, v, bG, av, bH, n, bI int32
	var aw, bJ, bK, bL, bM int32
	var bN int64
	_, _ = aK, a0
	S = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if ay == S {
		goto n
	}
	c = U
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != aC {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto p
	}
	if r < 0 {
		goto q
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a6&33554431 != 0 {
		goto r
	}
	ak = 0
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	al = a7
	I = ak
t:
	J = al + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if I == 0 {
		g = J
		goto e
	}
	m.StepsLeft = b - 1
	ba = Fn3540(m, I, J, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Q = ba
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(Q == aq) != 0 {
		goto b
	}
	p = Q
v:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar&65280 == 0 {
		v = p
		goto f
	}
	if ar&255 == 10 {
		goto w
	}
	R = p
x:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
	v = R
f:
	bN = *(*int64)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bG
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = bI - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bK&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bM + 56
n:
	m.StepsLeft = b - 1
	Fn3321(m, T, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		c = 46101488
		goto o
	}
a:
	m.StepsLeft = b
	return 0
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 10 {
		goto z
	}
	ap = c
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bu, ap, bx+by)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = bB
	goto u
e:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto B
	}
	L = g
C:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = L
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bl == 10 {
		goto D
	}
	u = c
E:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if an&65280 == 0 {
		o = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	o = h
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + br
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if ao&65280 == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	goto b
p:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = r
	I = aD
	goto t
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	p = 46101488
	goto v
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aF) {
		goto G
	}
	d = e
	x = V
H:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aI != 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aK = Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aT != 0 {
		l = d
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU&128 == 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV == 10 {
		goto K
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aX == 0 {
		k = c
		goto j
	}
	E = c
L:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	k = E
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a0 = Fn4590(m, aZ, i, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if aj&65280 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	goto b
G:
	m.StepsLeft = b - 1
	w = Fn4429(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(W) {
		goto M
	}
	y = j
N:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aP)<<2)))
	if aa == -1 {
		goto k
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == i {
		C = A
		goto l
	}
	s = A
	t = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aQ != Z) != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn23700(m, t+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		C = s
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ad == -1 {
		goto k
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != i {
		s = B
		t = ae
		goto O
	}
	C = B
l:
	D = C
P:
	if D != 0 {
		g = D
		goto e
	}
	goto J
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aM&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = aN
R:
	m.StepsLeft = b - 1
	Y = Fn4584(m, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto N
Q:
	X = j
	goto R
k:
	D = 0
	goto P
K:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aW != 0 {
		E = ah
		goto L
	}
	k = ah
	goto j
r:
	ak = H
	goto s
B:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if be != 0 {
		goto S
	}
	am = K + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bj == 0 {
		h = am
		goto g
	}
	L = am
	goto C
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3324(m, g, c, 8, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bm + 8
	goto E
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bw + 8
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = as + 8
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bE == 0 {
		v = at
		goto f
	}
	R = at
	goto x
y:
	m.StepsLeft = b - 1
	Fn4697(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, J, K, L, N, O, P, Q, R, S, h, T int32
	var U, V, W, i, j, X, Y, k, q, Z, aa, ab, ac, ad, ae, r int32
	var af, ag, ah, s, ai, t, aj, ak, al, u, l, am, n, an, ao, d int32
	var v, ap, aq, ar, as, w, at, au, av, x, aw, g, ax, y, f, ay int32
	var az, z, A, aA, aB, aC, aD, aE, e, o, aF, aG, aH, B, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p, aY int32
	var C, D, aZ, a0, a1, E int32
	_, _, _, _, _ = aE, aJ, aL, aP, aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3771(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != 0 {
		goto j
	}
	switch c + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if S != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if T != 62 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if U != 1 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	if V != 1727 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + Y
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if q&65280 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
f:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return E
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = a1
	goto g
j:
	if uint32(c-1) <= 4294967293 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto d
m:
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 2
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 3
	goto b
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad != 0 {
		goto o
	}
	r = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = ah + 3
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = ai & 776
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 1 {
		goto q
	}
	u = s
r:
	l = u << 4
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(am-n) < uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = n + l
	d = n
	v = t | 1114112
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ap&16 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ar = Fn3272(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = ar
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	at = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if au != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		f = x
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn5030(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), y)
	f = g
h:
	if f&1 != 0 {
		goto y
	}
	z = f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	if A == 1727 {
		goto A
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB | 131072
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aD&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = d
e:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	if aX == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aY != 149 {
		goto C
	}
	D = p
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ&6 == 0 {
		E = D
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	goto d
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ae
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = al + s
	goto r
s:
	m.StepsLeft = b - 1
	an = Fn3276(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	v = t | 1376256
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn3273(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, _consts[46]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+f)))
	z = az
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aA | 1
B:
	aE = 46101800
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[45])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[44])) = aG
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aH - e
	if B == 16384 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, _consts[48]))
	if 31 < uint32(aN) {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	if B == aO {
		aP = 46102908
		aQ = *(*int32)(unsafe.Add(a, _consts[50]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
		*(*int32)(unsafe.Add(a, _consts[50])) = e
		aR = 46102912
		aS = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = aS + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	if 31 < uint32(aI) {
		goto i
	}
	aJ = 46102916
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[52])) = e
	aL = 46102920
	aM = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aM + 1
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[53])) = p
	C = 46102176
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = C
	goto D
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, P, Q, R, S, T, U, V, aJ, aK, aL, aM, W, e, aN int32
	var aO, aP, j, aQ, g, X, aR, h, aS, Y, aT, Z, aU, aV, aa, v int32
	var aW, w, aX, aY, d, ab, ac, aZ, x, a0, a1, ad, ae, af, y, ag int32
	var ah, a2, n, a3, f, ai, a4, a5, o, p, a6, a7, z, a8, aj, A int32
	var B, C, ak, al, am, D, an, E, a9, F, G, ao, ba, ap, H, aq int32
	var q, r, bb, ar, bc, bd, as, I, at, J, s, be, bf, au, av, bg int32
	var i, aw, ax, ay, bh, K, az, bi, t, bj, aA, bk, bl, bm, bn, bo int32
	var bp, c, bq, br, aB, aC, aD, bs, L, aE, bt, u, bu, aF, bv, bw int32
	var k, aG, bx, by, N, O, bz, aH, bA, bB int32
	var bC, bD, bE int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch P - 8 {
	case 0:
		W = l
		goto f
	default:
		U = l
		V = P
	case 2:
		goto n
	}
o:
	if V == 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn684(m, U, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bB + 28
f:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aO + aP&-2
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aQ {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= g {
		au = g
		goto g
	}
	if 0 < g {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g != -1 {
		goto s
	}
	F = n
t:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G+(ao|ba)<<2)))
	if ap == -1 {
		goto h
	}
	H = ap + G
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq == f {
		J = H
		goto i
	}
	q = H
	r = aq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bb != ao) != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != bc {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn23700(m, r+16, f+16, ar)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		J = q
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == -1 {
		goto h
	}
	I = as + G
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at != f {
		q = I
		r = at
		goto u
	}
	J = I
i:
	s = J
v:
	if s == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf - s - 2
	i = s
e:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw&65280 == 0 {
		t = i
		goto k
	}
	if aw&255 == 10 {
		goto w
	}
	K = i
x:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
	t = K
k:
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(aA))) = bC
	m.StepsLeft = b
	return l1 + 28
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 8
	S = Q + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if T == R {
		W = S
		goto f
	}
	U = S
	V = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto q
	}
c:
	m.StepsLeft = b
	return 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	m.StepsLeft = b - 1
	c = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, bm, 0, j, l0+bn)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+br {
		goto y
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if aH&65280 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	goto a
g:
	av = au + e
	bg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bg == 0 {
		goto b
	}
	i = av
	goto e
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g&2 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(X)))
		au = a2
		goto g
	}
	if g&8 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)+36))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Z = aT + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU != Y {
		goto A
	}
	aa = Z
B:
	v = aa << 4
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(aW-w) < uint32(v) {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = w + v
	d = w
	ab = 2097928
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aZ
	x = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if x&1 != 0 {
		goto E
	}
	ad = x
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	ae = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if ae != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b
	return ah | 1
A:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aa = aV + Z
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn3276(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	d = aX
	ab = 2360072
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[46]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	ad = a1
	goto F
G:
	af = ae
	y = d + 56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ag = af - 1
	if ag != 0 {
		af = ag
		y = y + 16
		goto I
	}
	goto H
s:
	ai = -2 - g
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(a4*24) <= uint32(ai) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = a5 + ai
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == f {
		i = o
		goto e
	}
	if p == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != a7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != a8 {
		goto d
	}
	aj = 16
	A = 0
	if z == A {
		E = A
		goto l
	}
	B = p + aj
	C = f + aj
	ak = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto K
	}
	E = al - am
l:
	if E == 0 {
		i = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	F = a9
	goto t
K:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto J
	}
	E = A
	goto l
h:
	s = 0
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = ax + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bh == 0 {
		t = ay
		goto k
	}
	K = ay
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB&65280 == 0 {
		u = c
		goto m
	}
	if aB&255 == 10 {
		goto L
	}
	L = c
M:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
	u = L
m:
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(aF))) = bD
	goto a
L:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if bs == 0 {
		u = aD
		goto m
	}
	L = aD
	goto M
z:
	bE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn5026(m, k)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var t, j, D, c, n, P, ai, z, aj, Q, ak, R, u, o, E, A int32
	var S, F, al, am, an, T, ao, ap, aq, k, l, ar, as, U, V, p int32
	var at, W, au, q, e, G, X, v, H, av, I, Y, aw, ax, ay, az int32
	var aA, Z, aB, aC, aD, J, aE, aa, d, K, aF, r, i, L, f, ab int32
	var B, ac, aG, aH, aI, ad, aJ, aK, aL, ae, aM, af, aN, g, h, w int32
	var s, N, C, ag, O, aO, aP, aQ, ah, aR, aS, aT, x, y int32
	t = 0
	if base.B2i32(l0 == t)|base.B2i32(l2 == t)|(base.B2i32(l3 == t)|base.B2i32(l4 == t)) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j <= 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == D {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n == 0 {
		goto f
	}
	if l1 != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = ai
j:
	if l5 != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if R <= 0 {
		goto m
	}
	u = R
	o = 0
	E = 1
	A = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u + 1
	F = *(*int32)(unsafe.Add(a, uint32(n+4+(A+z<<2*S))))
	if F <= 0 {
		k = u
		l = o
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if al < F {
		k = u
		l = o
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(n+(F-1)*S<<2)))
	if am == 4 {
		k = u
		l = o
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + T
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+A)))
	*(*int32)(unsafe.Add(a, uint32(l4+o<<2))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = aq
	l = o + T
d:
	if k <= E {
		goto o
	}
	if l < j {
		u = k
		o = l
		E = E + 1
		A = A + 4
		goto n
	}
o:
	if base.B2i32(k <= 0)|base.B2i32(j <= l) != 0 {
		goto a
	}
	w = k
	s = l
	N = 1
	C = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = w + 1
	O = *(*int32)(unsafe.Add(a, uint32(n+4+(C+z<<2*ag))))
	if O <= 0 {
		x = w
		y = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aO < O {
		x = w
		y = s
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+(O-1)*ag<<2)))
	if aP != 4 {
		x = w
		y = s
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ + ah
	aR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+C)))
	*(*int32)(unsafe.Add(a, uint32(l4+s<<2))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	x = aT
	y = s + ah
e:
	if x <= N {
		goto a
	}
	if y < j {
		w = x
		s = y
		N = N + 1
		C = C + 4
		goto p
	}
a:
	m.StepsLeft = b
	return
f:
	if l5 != 0 {
		goto q
	}
r:
	if l1 != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V == 0 {
		goto a
	}
	p = V
t:
	at = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if at <= 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	W = 44
w:
	au = *(*int32)(unsafe.Add(a, uint32(p)+28))
	q = au
	e = 0
	G = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if X < 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v == 0 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H == 0 {
		d = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if av&-2 == 1193046 {
		d = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 0 <= I {
		goto y
	}
	if c == 0 {
		d = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aA+X<<2)))
	if Z == 0 {
		d = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aB == 4 {
		d = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if aC == 0 {
		J = H
		goto g
	}
z:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+24))
	J = aD
g:
	*(*int32)(unsafe.Add(a, uint32(l4+e<<2))) = J
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + aa
	d = e + aa
b:
	K = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if G < K {
		goto A
	}
B:
	if base.B2i32(K <= 0)|base.B2i32(j <= d) != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+28))
	r = aF
	i = K
	L = 1
	f = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ab < 0 {
		g = i
		h = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == 0 {
		g = i
		h = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == 0 {
		g = i
		h = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aG&-2 == 1193046 {
		g = i
		h = f
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 0 <= aH {
		g = i
		h = f
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aI+ab<<2)))
	if ad == 0 {
		g = i
		h = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ != 4 {
		g = i
		h = f
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aK != 0 {
		goto D
	}
	ae = ac
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + af
	*(*int32)(unsafe.Add(a, uint32(l4+f<<2))) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(p)+24))
	g = aN
	h = f + af
c:
	if g <= L {
		goto a
	}
	if h < j {
		r = r + 20
		i = g
		L = L + 1
		f = h
		goto C
	}
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if P != -1 {
		z = P
		goto j
	}
	goto a
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = 2
	ak = *(*int32)(unsafe.Add(a, uint32(n+(aj+1)*z<<(uint(Q)%32))))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(ak == Q)
	goto l
m:
	m.StepsLeft = b
	return
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(as == 2)
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if U == 0 {
		goto a
	}
	p = U
	goto t
u:
	m.StepsLeft = b
	return
v:
	W = 84
	goto w
y:
	if c == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+I<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y+I<<3)+4))
	if ay <= ax {
		d = e
		goto b
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if az != 0 {
		goto z
	}
	J = H
	goto g
A:
	if d < j {
		q = q + 20
		e = d
		G = G + 1
		goto x
	}
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ae = aL
	goto E
}
func Fn5306(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aV, b, X, Y, Z, w, aW, n, aX, aa, ab, ac, ad, ae, af, ag int32
	var ah, k, ai, o, x, l, e, r, y, aj, z, ak, al, aY, A, aZ int32
	var f, B, p, s, t, a0, a1, a2, am, a3, C, a4, an, a5, a6, ao int32
	var a7, ap, a8, D, h, a9, ba, aq, ar, bb, d, E, as, F, G, at int32
	var au, g, H, av, bc, aw, ax, I, ay, az, J, aA, aB, K, aC, aD int32
	var L, aE, aF, N, aG, aH, O, aI, P, aJ, i, j, bd, aK, aL, aM int32
	var q, aN, u, aO, Q, aP, aQ, be, aR, bf, R, bg, bh, bi, v, S int32
	var aS, aT, T, aU, U, V, bj, W int32
	_ = bb
	aV = m.G0
	b = aV - 16
	m.G0 = b
	X = l1 & 1
	if X != 0 {
		goto l
	}
	Y = 10762688
m:
	if l1&4 != 0 {
		w = Y
		goto g
	}
	if l1&8 != 0 {
		w = 10762816
		goto g
	}
	if X != 0 {
		goto n
	}
	Z = 10763072
o:
	w = Z
g:
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	n = m.T0[aW].(func(*base.Module, int32) int32)(m, 51)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if n == 0 {
		W = 0
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa == 0 {
		goto p
	}
	ab = b + 14
	ac = b + 13
	ad = b + 12
	ae = b + 11
	af = b + 10
	ag = b + 9
	ah = b + 8
	k = l0
	ai = aa
	o = n
	x = n
	l = 50
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	r = -1
	y = ai
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 <= base.I32_extend8_s(y) {
		goto s
	}
	if l1&2 != 0 {
		goto t
	}
	ak = r
u:
	al = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k+e+al))))
	e = e + al
	r = ak
	y = aY
	goto r
l:
	Y = 10762560
	goto m
n:
	Z = 10762944
	goto o
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return W
c:
	m.StepsLeft = c
	return 0
e:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bj)
	W = U
	goto d
p:
	U = n
	V = n
	goto e
v:
	U = v
	V = T
	goto e
h:
	Q = e + q
	aP = x - o
	if uint32(l-aP) < uint32(Q) {
		goto w
	}
	v = o
	S = x
	aS = l
x:
	if e != 0 {
		goto y
	}
z:
	aT = e + S
	if q != 0 {
		goto A
	}
B:
	T = aT + q
	if aO != 0 {
		U = v
		V = T
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU != 0 {
		k = u
		ai = aU
		o = v
		x = T
		l = aS
		goto q
	}
	goto v
i:
	q = aK
	aN = aM
	u = aL
	aO = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	f = k + e
	B = 0
	if base.B2i32(f == B)|base.B2i32(b == B) == B {
		goto D
	}
	if b == 0 {
		goto E
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
E:
	D = -1
j:
	h = D
f:
	a9 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a9)
	ba = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ba)
	aq = 65533
	if h&2147483646 == 65534 {
		goto F
	}
	ar = h
G:
	bb = base.B2i32(h < 0)
	if h < 0 {
		goto H
	}
	d = ar
I:
	E = d & 65280
	if E != 0 {
		goto J
	}
	as = 0
K:
	F = d & 16711680
	if F != 0 {
		goto L
	}
	G = as
M:
	if E != 0 {
		goto N
	}
	at = d
O:
	if F != 0 {
		goto P
	}
	au = at
Q:
	if au&15790320 != 0 {
		goto R
	}
	g = G
S:
	H = int32(uint32(d)>>(uint(g)%32)) & 15
	if uint32(H) < 10 {
		goto T
	}
	av = H + 55
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(av)
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 0 {
		goto V
	}
	aw = bc
W:
	if g == 0 {
		i = b + 7
		j = ah
		goto b
	}
	ax = g - 4
	I = int32(uint32(d)>>(uint(ax)%32)) & 15
	if uint32(I) < 10 {
		goto X
	}
	ay = I + 55
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ay)
	if ax == 0 {
		i = ah
		j = ag
		goto b
	}
	az = g - 8
	J = int32(uint32(d)>>(uint(az)%32)) & 15
	if uint32(J) < 10 {
		goto Z
	}
	aA = J + 55
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aA)
	if az == 0 {
		i = ag
		j = af
		goto b
	}
	aB = g - 12
	K = int32(uint32(d)>>(uint(aB)%32)) & 15
	if uint32(K) < 10 {
		goto ab
	}
	aC = K + 55
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aC)
	if aB == 0 {
		i = af
		j = ae
		goto b
	}
	aD = g - 16
	L = int32(uint32(d)>>(uint(aD)%32)) & 15
	if uint32(L) < 10 {
		goto ad
	}
	aE = L + 55
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aE)
	if aD == 0 {
		i = ae
		j = ad
		goto b
	}
	aF = g - 20
	N = int32(uint32(d)>>(uint(aF)%32)) & 15
	if uint32(N) < 10 {
		goto af
	}
	aG = N + 55
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aG)
	if aF == 0 {
		i = ad
		j = ac
		goto b
	}
	aH = g - 24
	O = int32(uint32(d)>>(uint(aH)%32)) & 15
	if uint32(O) < 10 {
		goto ah
	}
	aI = O + 55
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aI)
	if aH == 0 {
		i = ac
		j = ab
		goto b
	}
	P = int32(uint32(d)>>(uint(g-28)%32)) & 15
	if uint32(P) < 10 {
		goto aj
	}
	aJ = P + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aJ)
	i = ab
	j = b + 15
b:
	bd = 59
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bd)
	aK = i - b - 2
	aL = k + aw + e
	aM = b + 4
	goto i
k:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))))
	aK = aZ
	aL = k + e + 1
	aM = A + 10763201
	goto i
t:
	if r < 0 {
		goto C
	}
	A = r
	goto k
s:
	aj = y & 255
	z = int32(*(*int8)(unsafe.Add(a, uint32(w+aj))))
	if z < 0 {
		ak = z
		goto u
	}
	if aj != 0 {
		A = z
		goto k
	}
	q = 0
	aN = 9059171
	u = k + e
	aO = 1
	goto h
D:
	p = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	s = p & 255
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= p {
		goto al
	}
	if t < 2 {
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < a0 {
		goto a
	}
	if uint32(p) <= 4294967263 {
		goto am
	}
	if t == 2 {
		goto a
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -65 < a2 {
		goto a
	}
	if uint32(p) <= 4294967279 {
		goto an
	}
	if uint32(t) < 4 {
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < a5 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ao = s<<18&1835008 | a6&63<<12
	if uint32(ao-1114112) < 4293918720 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ap = 63
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	h = a7&ap | a8&ap<<6 | ao
	goto f
al:
	if t <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = s
	goto f
am:
	if uint32(p) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	h = s<<6&1984 | a1&63
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	am = s << 12 & 61440
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	C = am | a3&63<<6
	if uint32(C) < 2048 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	an = C | a4&63
	if uint32(C) < 55296 {
		D = an
		goto j
	}
	if uint32(am) < 57344 {
		goto a
	}
	D = an
	goto j
F:
	ar = aq
	goto G
H:
	d = aq
	goto I
J:
	as = 8
	goto K
L:
	G = 16
	goto M
N:
	at = E
	goto O
P:
	au = F
	goto Q
R:
	g = G | 4
	goto S
T:
	av = H | 48
	goto U
V:
	aw = 1
	goto W
X:
	ay = I | 48
	goto Y
Z:
	aA = J | 48
	goto aa
ab:
	aC = K | 48
	goto ac
ad:
	aE = L | 48
	goto ae
af:
	aG = N | 48
	goto ag
ah:
	aI = O | 48
	goto ai
aj:
	aJ = P | 48
	goto ak
w:
	aQ = 0
	if base.B2i32(l < aQ)|base.B2i32(uint32(l^2147483647) < uint32(Q)) == aQ {
		goto ao
	}
ap:
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = c - 1
	m.T0[bh].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	W = 0
	goto d
aq:
	v = R
	S = R + aP
	aS = aR
	goto x
ao:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aR = (Q + l) << (uint(base.B2i32(be != 0)) % 32)
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = c - 1
	R = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, o, int32(int64(aR)+int64(int32(1))))
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if R != 0 {
		goto aq
	}
	goto ap
y:
	base.MemoryCopy(m, S, k, e)
	goto z
A:
	base.MemoryCopy(m, aT, aN, q)
	goto B
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bi, bj, f, P, e, au, bk, bl, Q, bm, R, av, bn, aw, ax int32
	var ay, bo, p, bp, F, bq, br, bs, bt, bu, A, bv, bw, bx, az, by int32
	var bz, t, bA, bB, bC, bD, bE, bF, G, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, aA, bP, H, I, aB, bQ, B, g, bR, aC, aD, i, S, aE int32
	var T, aF, U, aG, aH, q, u, v, aI, V, J, aJ, j, C, W, bS int32
	var X, aK, Y, c, aL, aM, bT, Z, bU, aa, aN, r, aO, bV, bW, D int32
	var h, bX, aP, aQ, k, ab, aR, ac, aS, ad, aT, aU, s, w, x, aV int32
	var ae, K, aW, l, E, af, bY, ag, aX, ah, d, aY, aZ, bZ, L, a0 int32
	var b0, b1, b2, b3, a1, b4, N, b5, b6, b7, ai, a2, b8, b9, aj, ca int32
	var O, cb, cc, cd, ce, y, ak, al, am, a3, cf, a4, z, a5, cg, a6 int32
	var a7, a8, ch, an, ao, ap, a9, ba, bb, ci, cj, ck, aq, bc, ar, bd int32
	var be, as, bf, bg, cl, cm, cn, at, bh, co, cp, cq, cr, cs, ct, cu int32
	var cv, n, cw, cx int32
	o = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bi - 1 {
	case 0, 8:
		goto u
	default:
		n = o
	}
d:
	m.StepsLeft = b
	return n
j:
	cw = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch bj - 1 {
	case 0, 8:
	default:
		n = o
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		n = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P <= 0 {
		n = o
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == 0 {
		n = o
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 0 {
		n = o
		goto d
	}
	if l3 == 0 {
		goto v
	}
w:
	ay = 0
	bo = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	p = m.T0[bo].(func(*base.Module, int32) int32)(m, P<<2)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	A = m.T0[bu].(func(*base.Module, int32) int32)(m, bt<<2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if A == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	az = bx << 2
	if az != 0 {
		goto z
	}
A:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	t = m.T0[bz].(func(*base.Module, int32) int32)(m, by<<2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	G = m.T0[bF].(func(*base.Module, int32) int32)(m, bE<<2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if G == 0 {
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bO << 2
	if aA != 0 {
		goto D
	}
E:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP <= 0 {
		ar = ay
		goto k
	}
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H << 2
	aB = A + I
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(bQ+I)))
	g = 0
	if B == g {
		c = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bR != 9 {
		goto G
	}
	m.StepsLeft = b - 1
	aC = Fn5499(m, B)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		i = aC
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aD == 0 {
		c = g
		goto b
	}
	i = aD
l:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(S) {
		c = g
		goto b
	}
	aE = int32(1) << (uint(S) % 32)
	if aE&408 == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if U == 0 {
		c = g
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG == 0 {
		c = g
		goto b
	}
	aL = U
	aM = aG
I:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	Z = bT<<8 | aM
m:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Z
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bU {
		goto J
	}
K:
	a6 = H + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 < a7 {
		H = a6
		goto F
	}
	an = a7
	ao = 0
L:
	if an <= 0 {
		ar = ao
		goto k
	}
	ap = p
	a9 = 0
	ba = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bb != 0 {
		goto N
	}
	aq = ba
O:
	bc = a9 + 1
	if bc < aq {
		ap = ap + 4
		a9 = bc
		ba = aq
		goto M
	}
	ar = ao
k:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bd {
		goto P
	}
Q:
	co = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	n = ar
	goto d
v:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = o
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+Q<<2)))
	R = bk
	av = au
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if bn != bm {
		goto T
	}
	m.StepsLeft = b
	return 1
U:
	ax = Q + 1
	if ax != P {
		Q = ax
		goto R
	}
	goto w
T:
	aw = av - 1
	if aw != 0 {
		R = R + 4
		av = aw
		goto S
	}
	goto U
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		n = ay
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)+132))
	br = *(*int32)(unsafe.Add(a, uint32(F)+128))
	m.StepsLeft = b - 1
	Fn5532(m, bq, 0, br, 12, F+136)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto j
z:
	base.MemoryFill(m, p, int32(0), az)
	goto A
B:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto j
C:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
D:
	base.MemoryFill(m, t, int32(0), aA)
	goto E
n:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	an = ch
	ao = a8
	goto L
V:
	a8 = z ^ l3
	goto n
b:
	Z = c
	goto m
G:
	i = B
	goto l
W:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aH == 0 {
		c = g
		goto b
	}
	q = aH
	u = g
	v = 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 1 < uint32(aI-3) {
		j = u
		C = v
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if V == 0 {
		j = u
		C = v
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if J == 0 {
		j = u
		C = v
		goto f
	}
	if v == 1 {
		goto X
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if aJ != 0 {
		goto Y
	}
	j = J
	C = 1
f:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == 0 {
		goto p
	}
	switch aI - 5 {
	case 0, 9:
		goto p
	default:
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bS != 17 {
		q = W
		u = j
		v = C
		goto o
	}
p:
	if q == i {
		c = j
		goto b
	}
	X = q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aK != 0 {
		q = aK
		u = j
		v = C
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y == 0 {
		c = j
		goto b
	}
	if Y != i {
		X = Y
		goto Z
	}
	c = j
	goto b
H:
	if aE&6 != 0 {
		goto W
	}
	if S != 18 {
		c = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T == 0 {
		c = g
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aF == 0 {
		c = g
		goto b
	}
	aL = T
	aM = aF
	goto I
Y:
	c = aJ<<8 | J
	goto b
X:
	Z = J<<8 + u
	goto m
J:
	aa = I + p
	aN = 0
	r = aN
	aO = aN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bW+r)))
	h = 0
	if D == h {
		d = h
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bX != 9 {
		goto ac
	}
	m.StepsLeft = b - 1
	aP = Fn5499(m, D)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		k = aP
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aQ == 0 {
		d = h
		goto c
	}
	k = aQ
q:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 18 < uint32(ab) {
		d = h
		goto c
	}
	aR = int32(1) << (uint(ab) % 32)
	if aR&408 == 0 {
		goto ad
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if ad == 0 {
		d = h
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aT == 0 {
		d = h
		goto c
	}
	aY = ad
	aZ = aT
ae:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	L = bZ<<8 | aZ
r:
	*(*int32)(unsafe.Add(a, uint32(r+G))) = L
	a0 = L
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if a0 != b0 {
		goto ag
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b1 != 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+I)))
	m.StepsLeft = b - 1
	a1 = Fn5489(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	if a1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+132))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+128))
	m.StepsLeft = b - 1
	Fn5532(m, b5, 0, b6, 12, N+136)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	ai = r + t
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a2 != 0 {
		y = a2
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+r)))
	m.StepsLeft = b - 1
	aj = Fn5489(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		y = aj
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+128))
	m.StepsLeft = b - 1
	Fn5532(m, cb, 0, cc, 12, O+136)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = ce
h:
	ak = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ak == y {
		goto ai
	}
	if ak == 0 {
		goto aj
	}
	if y == 0 {
		goto ak
	}
	al = ak
	am = y
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a3 != cf {
		goto am
	}
	a4 = 1
	if a3 != 0 {
		al = al + a4
		am = am + a4
		goto al
	}
	z = 1
e:
	if z != l3 {
		goto V
	}
an:
	a5 = aO + 1
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 < cg {
		r = r + 4
		aO = a5
		goto aa
	}
	goto K
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(r+G)))
	a0 = bV
	goto af
c:
	L = d
	goto r
ac:
	k = D
	goto q
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aU == 0 {
		d = h
		goto c
	}
	s = aU
	w = h
	x = 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 1 < uint32(aV-3) {
		l = w
		E = x
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if ae == 0 {
		l = w
		E = x
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if K == 0 {
		l = w
		E = x
		goto i
	}
	if x == 1 {
		goto ap
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if aW != 0 {
		goto aq
	}
	l = K
	E = 1
i:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af == 0 {
		goto t
	}
	switch aV - 5 {
	case 0, 9:
		goto t
	default:
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bY != 17 {
		s = af
		w = l
		x = E
		goto s
	}
t:
	if s == k {
		d = l
		goto c
	}
	ag = s
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if aX != 0 {
		s = aX
		w = l
		x = E
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ah == 0 {
		d = l
		goto c
	}
	if ah != k {
		ag = ah
		goto ar
	}
	d = l
	goto c
ad:
	if aR&6 != 0 {
		goto ao
	}
	if ab != 18 {
		d = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac == 0 {
		d = h
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == 0 {
		d = h
		goto c
	}
	aY = ac
	aZ = aS
	goto ae
aq:
	d = aW<<8 | K
	goto c
ap:
	L = K<<8 + w
	goto r
ag:
	if l3 == 0 {
		goto an
	}
	a8 = 1
	goto n
ah:
	y = 0
	goto h
ai:
	z = 1
	goto e
aj:
	z = 0
	goto e
ak:
	z = 0
	goto e
am:
	z = 0
	goto e
N:
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, bb)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = ck
	goto O
P:
	be = bd
	as = t
	bf = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if bg != 0 {
		goto at
	}
	at = be
au:
	bh = bf + 1
	if bh < at {
		be = at
		as = as + 4
		bf = bh
		goto as
	}
	goto Q
at:
	cl = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	at = cn
	goto au
}
func Fn6877(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, a0, c, a1, a2, X, Y, a3, Z, d, a4, aa, a5, ab, a6, a7 int32
	var ac, a8, A, ad, k, B, C, a9, ba, bb, i, bc, u, bd, be, bf int32
	var bg, bh, ae, bi, af, bj, bk, ag, D, h, bl, bm, ah, bn, ai, bo int32
	var bp, aj, bq, br, ak, bs, al, bt, l, E, am, bu, an, n, o, bv int32
	var ao, p, v, ap, bw, aq, F, w, ar, bx, as, G, at, au, by, q int32
	var H, r, x, bz, av, bA, aw, ax, ay, az, I, aA, bB, aB, J, aC int32
	var aD, K, aE, aF, bC, aG, aH, bD, bE, bF, bG, aI, aJ, bH, aK, bI int32
	var aL, bJ, aM, bK, y, bL, aN, s, L, N, bM, bN, bO, O, aO, P int32
	var bP, aP, aQ, bQ, aR, Q, R, bR, S, bS, aS, aT, T, t, U, bT int32
	var bU, bV, V, aU, W, bW, aV, bX, aW, z, aX, e, f, g, bY, bZ int32
	var aY, aZ int32
	j = 0
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11758(m, a1, 9059171, j)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = X
	Y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if Y == X {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(Y)))
	Z = a3
l:
	if Z == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8570072)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524303, ac, ac)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = j
	f = j
	g = c
b:
	m.StepsLeft = a - 1
	Fn6652(m, f, 45637100)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, d, 3209)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aY = e
	aZ = g
o:
	m.G0 = aZ + 16
	m.StepsLeft = a
	return aY
a:
	m.StepsLeft = a
	return 0
k:
	Z = -1
	goto l
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	aY = 1
	aZ = c
	goto o
d:
	aX = 0
	e = aX
	f = aX
	g = c
	goto b
e:
	y = 0
	if d == y {
		goto p
	}
	bL = *(*int32)(unsafe.Add(b, uint32(d)))
	aN = bL
q:
	if 0 < aN {
		goto r
	}
	Q = y
s:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = Q
	m.StepsLeft = a - 1
	R = Fn11754(m, Q, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = R
	if R == 0 {
		z = y
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = R
	S = 1
	if d == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(b, uint32(d)))
	aS = bS
u:
	if aS <= 0 {
		z = S
		goto c
	}
	aT = 0
	T = aT
	t = aT
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 0
	if base.B2i32(d == U)|base.B2i32(t < U) != 0 {
		V = U
		goto f
	}
	bT = *(*int32)(unsafe.Add(b, uint32(d)))
	if bT <= t {
		V = 0
		goto f
	}
	bU = *(*int32)(unsafe.Add(b, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(b, uint32(bU+t<<2)))
	V = bV
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = V
	aU = -1
	m.StepsLeft = a - 1
	W = Fn6594(m, c+12, c+4, 45637288, aU, aU)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if base.B2i32(W < 0)|base.B2i32(W^2147483647 < T) != 0 {
		z = S
		goto c
	}
	aV = t + 1
	if d == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(b, uint32(d)))
	aW = bX
x:
	if aV < aW {
		T = W + T
		t = aV
		goto v
	}
	z = S
c:
	e = z
	f = 0
	g = c
	goto b
y:
	A = -1
	ad = j
	k = j
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = 0
	if base.B2i32(B == C)|base.B2i32(k < C) != 0 {
		i = C
		goto g
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	if a9 <= k {
		i = 0
		goto g
	}
	ba = *(*int32)(unsafe.Add(b, uint32(B)+4))
	bb = *(*int32)(unsafe.Add(b, uint32(ba+k<<2)))
	i = bb
g:
	bc = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if A != bc {
		goto A
	}
	ag = A
	D = ad
B:
	m.StepsLeft = a - 1
	h = Fn6600(m, 45637100)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if h == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	aj = Fn6554(m, bp)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = aj
	if aj == 0 {
		goto D
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+4))
	E = *(*int32)(unsafe.Add(b, uint32(i)+4))
	am = *(*int32)(unsafe.Add(b, uint32(E)+4))
	if uint32(am) <= 30 {
		goto E
	}
	an = 0
F:
	if an&10582 != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	bD = Fn6426(m, l, E)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto h
	}
	e = 0
	f = h
	g = c
	goto b
n:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aa == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(aa)))
	ab = a5
I:
	if ab <= 0 {
		goto e
	}
	goto y
H:
	ab = -1
	goto I
J:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aL, 8570072)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524303, aM, aM)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = aL
	f = h
	g = c
	goto b
A:
	m.StepsLeft = a - 1
	u = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	be = Fn6273(m, d, u)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		bk = *(*int32)(unsafe.Add(b, uint32(i)+8))
		ag = bk
		D = u
		goto B
	}
	m.StepsLeft = a - 1
	Fn6261(m, u)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ae, 8570072)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524303, af, af)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = 0
	f = ae
	g = c
	goto b
C:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ah, 8570072)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524301, ai, ai)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = 0
	f = ah
	g = c
	goto b
D:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ak, 8570072)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524296, al, al)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = ak
	f = h
	g = c
	goto b
h:
	m.StepsLeft = a - 1
	bF = Fn6273(m, D, h)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto K
	}
	goto J
E:
	bu = *(*int32)(unsafe.Add(b, uint32(am<<2)+uint32(_consts[58])))
	an = bu
	goto F
G:
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = 12
	n = l + 8
	m.StepsLeft = a - 1
	o = Fn6864(m, n, E)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = o
	if o == -1 {
		goto L
	}
	if o <= 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(b, uint32(n)))
	p = o
	v = ao
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if uint32(ap) <= 127 {
		goto N
	}
	aq = 0
O:
	if aq != 0 {
		goto P
	}
	w = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(w+(o+ao-1)))))
	if uint32(ar) <= 127 {
		goto R
	}
	as = 0
S:
	if as == 0 {
		goto T
	}
	G = 1
	at = w - G
	if G < p+at+G {
		w = at
		goto Q
	}
i:
	au = *(*int32)(unsafe.Add(b, uint32(n)))
	aG = au
	aH = au
U:
	*(*int32)(unsafe.Add(b, uint32(l))) = aG - aH
	goto h
L:
	e = 0
	f = h
	g = c
	goto b
T:
	by = *(*int32)(unsafe.Add(b, uint32(n)))
	q = by
	H = 0
	r = v
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if x < 0 {
		goto W
	}
	if uint32(x) <= 127 {
		goto X
	}
	av = 0
Y:
	if av != 0 {
		goto Z
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if uint32(J-65) < 26 {
		goto aa
	}
	aC = J
ab:
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(aC)
ac:
	aD = 1
	K = H + aD
	aE = r + aD
ad:
	aF = q + 1
	if K < w+p {
		q = aF
		H = K
		r = aE
		goto V
	}
	bC = *(*int32)(unsafe.Add(b, uint32(n)))
	aG = aF
	aH = bC
	goto U
N:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(ap<<1)+uint32(_consts[59]))))
	aq = base.B2i32(8&bw != 0)
	goto O
P:
	F = 1
	if F < p {
		p = p - F
		v = v + F
		goto M
	}
	goto i
R:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(ar<<1)+uint32(_consts[59]))))
	as = base.B2i32(8&bx != 0)
	goto S
W:
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(x)
	goto ac
X:
	bz = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[59]))))
	av = base.B2i32(8&bz != 0)
	goto Y
Z:
	bA = 32
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(bA)
	aw = H
	ax = r
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 1
	az = aw + ay
	I = ax + ay
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if uint32(aA) <= 127 {
		goto af
	}
	aB = 0
ag:
	if aB != 0 {
		aw = az
		ax = I
		goto ae
	}
	K = az
	aE = I
	goto ad
af:
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(aA<<1)+uint32(_consts[59]))))
	aB = base.B2i32(8&bB != 0)
	goto ag
aa:
	aC = J ^ 32
	goto ab
K:
	aI = k + 1
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aJ == 0 {
		goto ah
	}
	bH = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aK = bH
ai:
	if aK <= aI {
		goto e
	}
	A = ag
	ad = D
	k = aI
	goto z
ah:
	aK = -1
	goto ai
p:
	aN = -1
	goto q
r:
	s = 0
	L = y
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 0
	if base.B2i32(d == N)|base.B2i32(s < N) != 0 {
		O = N
		goto j
	}
	bM = *(*int32)(unsafe.Add(b, uint32(d)))
	if bM <= s {
		O = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(b, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(b, uint32(bN+s<<2)))
	O = bO
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = O
	aO = -1
	m.StepsLeft = a - 1
	P = Fn6594(m, c+8, 0, 45637288, aO, aO)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if base.B2i32(P < 0)|base.B2i32(P^2147483647 < L) != 0 {
		goto d
	}
	aP = L + P
	aQ = s + 1
	if d == 0 {
		goto ak
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(d)))
	aR = bQ
al:
	if aQ < aR {
		s = aQ
		L = aP
		goto aj
	}
	Q = aP
	goto s
ak:
	aR = -1
	goto al
t:
	aS = -1
	goto u
w:
	aW = -1
	goto x
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, d, e, f, g, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, b, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al + am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an + ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ar - as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at - au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = av - aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax - ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aB - aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aD - aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF - aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aH - aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aJ - aK
	d = 80
	m.StepsLeft = c - 1
	Fn7329(m, l0+d, l0, l2)
	a = m.M
	c = m.StepsLeft
	e = 40
	f = l0 + e
	m.StepsLeft = c - 1
	Fn7329(m, f, f, l2+e)
	a = m.M
	c = m.StepsLeft
	g = 120
	m.StepsLeft = c - 1
	Fn7329(m, l0+g, l2+d, l1+g)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h - i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j - k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l - n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q - r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s - t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w - x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y - z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + z
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + x
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u + v
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + r
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + p
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h + i
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B - A
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b = 1
	D = aU << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = C + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	F = aT << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E + F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = aS << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = G + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	J = aR << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I + J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	L = aQ << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = K + L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	O = aP << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Q = aO << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	S = aN << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R + S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	U = aM << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = T + U
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = D - C
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = F - E
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = H - G
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = J - I
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = L - K
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = O - N
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Q - P
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = S - R
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = U - T
	V = aL << (uint(b) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = V - W
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V + W
	m.StepsLeft = c
	return
}
func Fn7346(m *base.Module, l0 int32) {
	c := m.M
	var K, b, L, N, a, O, g, P, e, Q, d, R, S, h, i, T int64
	var U, V, j, k, W, X, Y, l, n, Z, aa, aw, ab, o, ac, p int64
	var ad, ae, af, q, r, ag, ah, ai, s, t, aj, ak, u, v, w, f int64
	var x, al, y, z, am, A, B, an, C, D, ao, E, F, ap, G, H int64
	var aq, I, J int64
	var ar, as, at, au, av int32
	K = *(*int64)(unsafe.Add(c, uint32(l0)+56))
	b = 56
	L = int64(uint64(K) >> (uint(b) % 64))
	N = *(*int64)(unsafe.Add(c, uint32(l0)))
	a = 72057594037927935
	O = L + N&a
	g = O - a
	P = g & a
	e = 1
	Q = base.I64_extend_i32_u(base.B2i32(uint64(g) < uint64(O))) - e
	d = 8
	R = Q<<(uint(d)%64) | int64(uint64(g)>>(uint(b)%64))
	ar = l0 + 8
	S = *(*int64)(unsafe.Add(c, uint32(ar)))
	h = R + (S&a + int64(uint64(N)>>(uint(b)%64)))
	i = h - a
	T = Q + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(R))) + base.I64_extend_i32_u(base.B2i32(uint64(i) < uint64(h))) - e
	U = T<<(uint(d)%64) | int64(uint64(i)>>(uint(b)%64))
	as = l0 + 16
	V = *(*int64)(unsafe.Add(c, uint32(as)))
	j = U + (V&a + int64(uint64(S)>>(uint(b)%64)))
	k = j - a
	W = T>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(U))) + base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(j))) - e
	X = W<<(uint(d)%64) | int64(uint64(k)>>(uint(b)%64))
	at = l0 + 24
	Y = *(*int64)(unsafe.Add(c, uint32(at)))
	l = X + (Y&a + int64(uint64(V)>>(uint(b)%64)))
	n = l - a
	Z = W>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(X))) + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) - e
	aa = Z<<(uint(d)%64) | int64(uint64(n)>>(uint(b)%64))
	aw = *(*int64)(unsafe.Add(c, uint32(l0)+32))
	ab = aw + L
	o = aa + (ab&a + int64(uint64(Y)>>(uint(b)%64)))
	ac = 72057594037927934
	p = o - ac
	ad = Z>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) - e
	ae = ad<<(uint(d)%64) | int64(uint64(p)>>(uint(b)%64))
	au = l0 + 40
	af = *(*int64)(unsafe.Add(c, uint32(au)))
	q = ae + (af&a + int64(uint64(ab)>>(uint(b)%64)))
	r = q - a
	ag = ad>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q))) - e
	ah = ag<<(uint(d)%64) | int64(uint64(r)>>(uint(b)%64))
	av = l0 + 48
	ai = *(*int64)(unsafe.Add(c, uint32(av)))
	s = ah + (ai&a + int64(uint64(af)>>(uint(b)%64)))
	t = s - a
	aj = ag>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - e
	ak = aj<<(uint(d)%64) | int64(uint64(t)>>(uint(b)%64))
	u = ak + (K&a + int64(uint64(ai)>>(uint(b)%64)))
	v = u - a
	w = (aj>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(ak)))+base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))))<<(uint(d)%64) | int64(uint64(v)>>(uint(b)%64)) - 256
	f = w & a
	x = P + f
	*(*int64)(unsafe.Add(c, uint32(l0))) = x & a
	al = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(P)))<<(uint(d)%64) | int64(uint64(x)>>(uint(b)%64))
	y = al + i&a
	z = y + f
	*(*int64)(unsafe.Add(c, uint32(ar))) = z & a
	am = (base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(al)))+base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))))<<(uint(d)%64) | int64(uint64(z)>>(uint(b)%64))
	A = am + k&a
	B = A + f
	*(*int64)(unsafe.Add(c, uint32(as))) = B & a
	an = (base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(am)))+base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))))<<(uint(d)%64) | int64(uint64(B)>>(uint(b)%64))
	C = an + n&a
	D = C + f
	*(*int64)(unsafe.Add(c, uint32(at))) = D & a
	ao = (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))))<<(uint(d)%64) | int64(uint64(D)>>(uint(b)%64))
	E = ao + p&a
	F = E + w&ac
	*(*int64)(unsafe.Add(c, uint32(l0)+32)) = F & a
	ap = (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(ao)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(d)%64) | int64(uint64(F)>>(uint(b)%64))
	G = ap + r&a
	H = G + f
	*(*int64)(unsafe.Add(c, uint32(au))) = H & a
	aq = (base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(ap)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(d)%64) | int64(uint64(H)>>(uint(b)%64))
	I = aq + t&a
	J = f + I
	*(*int64)(unsafe.Add(c, uint32(av))) = J & a
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aq)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(d)%64) | int64(uint64(J)>>(uint(b)%64)) + v + w) & a
	return
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aG, f, aH, R, aI, S, aJ, aK, i, aL, aM, T, aN, U, aO int32
	var aP, aQ, V, aR, aS, W, aT, t, u, X, v, g, w, x, aU, aV int32
	var aW, y, Y, aX, aY, z, aZ, Z, aa, a0, A, a1, o, c, p, B int32
	var ab, C, a2, ac, D, ad, ae, j, E, F, a3, a4, a5, q, a6, af int32
	var k, G, a7, a8, a9, e, ag, ba, bb, ah, bc, bd, be, ai, bf, l int32
	var bg, H, I, bh, bi, bj, J, bk, bl, bm, aj, bn, bo, n, bp, bq int32
	var br, r, h, s, bs, ak, bt, bu, bv, bw, bx, d, by, bz, bA, bB int32
	var bC, bD, bE, al, bF, bG, bH, bI, am, bJ, an, bK, bL, bM, bN, ao int32
	var bO, bP, bQ, bR, ap, bS, aq, bT, ar, as, K, bU, bV, bW, at, bX int32
	var au, bY, bZ, av, b0, b1, b2, b3, aw, b4, ax, b5, b6, ay, az, aA int32
	var b7, aB, aC, L, N, aD, b8, aE, O, P int32
	var aF int64
	Q = 0
	aG = m.G0
	f = aG - 80
	m.G0 = f
	if l0 == Q {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aK != 0 {
		goto m
	}
	aE = f
n:
	O = 1
	P = aE
d:
	m.G0 = P + 80
	m.StepsLeft = b
	return O
l:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, R, 8805166)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11752(m, 60, 786690, S, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		O = R
		P = f
		goto d
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	i = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7400(m, l1, 3395, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if i == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	V = aQ
q:
	if l2 == 0 {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	t = aT
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = 3396
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if X != v {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	if 0 < t {
		goto x
	}
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6280(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if v != aZ {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
B:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == Z {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = a0
D:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	a1 = l0
	o = A
	c = f
	p = i
	B = f + 52
	ab = V
	C = Q
	a2 = f + 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	D = o
	ad = ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ae) < uint32(D) {
		goto G
	}
	aB = D
	aC = ad
H:
	L = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if uint32(L) < 2 {
		D = aB
		ad = L
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	if N != aD {
		goto I
	}
e:
	m.StepsLeft = b - 1
	Fn6276(m, p, 3397)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aE = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, T, 8805166)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11752(m, 60, 524303, U, U)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = T
	P = f
	goto d
p:
	V = -1
	goto q
r:
	m.StepsLeft = b - 1
	aR = Fn6383(m, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto B
	}
	goto s
t:
	t = -1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	goto w
x:
	g = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 0
	if base.B2i32(w == x)|base.B2i32(g < x) != 0 {
		y = x
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU <= g {
		y = 0
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	y = aW
f:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = g
	Y = g + 1
	if t != Y {
		g = Y
		goto J
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	goto A
C:
	A = -1
	goto D
G:
	j = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	F = 0
	if base.B2i32(E == F)|base.B2i32(j < F) != 0 {
		q = F
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 <= j {
		q = 0
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+j<<2)))
	q = a5
g:
	if q != 0 {
		goto L
	}
	af = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	if ab != 0 {
		goto N
	}
O:
	az = j + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(az) < uint32(aA) {
		j = az
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = aA
	aC = b7
	goto H
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = a6
	goto M
N:
	k = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 0
	if base.B2i32(p == G)|base.B2i32(k < G) != 0 {
		e = G
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a7 <= k {
		e = 0
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+k<<2)))
	e = a9
h:
	m.StepsLeft = b - 1
	ag = Fn7397(m, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ag == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+108))
	ah = bb
R:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bd = Fn7399(m, e, bc, a2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ai) < uint32(bf) {
		goto S
	}
T:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	n = m.T0[bo].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bq == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if r == 0 {
		goto c
	}
	h = c + 32
	s = 0
	if base.B2i32(r == s)|s == s {
		goto U
	}
	ak = s
V:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8676580
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(B))) = aF
	bt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	ay = k + 1
	if ay != ab {
		k = ay
		goto P
	}
	goto O
Q:
	ah = 0
	goto R
S:
	l = ai
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	I = 0
	if base.B2i32(H == I)|base.B2i32(l < I) != 0 {
		J = I
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if bh <= l {
		J = 0
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+l<<2)))
	J = bj
i:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bk == bm {
		goto b
	}
	aj = l + 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aj) < uint32(bn) {
		l = aj
		goto W
	}
	goto T
c:
	m.StepsLeft = b - 1
	d = Fn7387(m, e, n)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		goto X
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch bB {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as != 0 {
		au = as
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = K
	if K != 0 {
		au = K
		goto k
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8423723)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11752(m, 60, 524303, at, at)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto ab
	}
	aw = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn7224(m, aw)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, ax)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
U:
	m.StepsLeft = b - 1
	bs = Fn23713(m, r)
	a = m.M
	b = m.StepsLeft
	ak = bs
	goto V
X:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bM = Fn7399(m, e, bL, d+16)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao != 0 {
		goto ad
	}
	ap = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn7224(m, ap)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, aq)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bD = Fn7399(m, e, bC, d+16)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 0 {
		goto af
	}
	am = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn7224(m, am)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, an)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
af:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bI
	goto ag
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, bO)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bR
	goto ae
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b6 + 1
	goto b
k:
	m.StepsLeft = b - 1
	bY = Fn6273(m, au, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if 0 < bY {
		goto ah
	}
	goto aa
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+28))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = b3
	goto ac
I:
	if uint32(C) < 10 {
		o = N
		C = C + 1
		goto E
	}
	goto e
	goto e
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, bi, c, bj, w, ay, h, bk, H, bl, bm, bn, I, az, J, aA int32
	var K, L, N, x, aB, O, P, k, Q, R, S, bo, bp, bq, i, l int32
	var T, aC, U, V, W, y, aD, X, Y, br, aE, bs, bt, j, Z, aF int32
	var aa, ab, ac, z, aG, ad, ae, aH, aI, af, aJ, ag, ah, ai, A, aK int32
	var aj, ak, aL, aM, al, am, aN, an, aO, bu, e, bv, aP, bw, aQ, bx int32
	var ao, aR, ap, aq, ar, B, aS, as, at, by, au, bz, aT, aU, aV, bA int32
	var bB, bC, aW, bD, aX, bE, av, bF, bG, aY, bH, bI, bJ, C, bK, bL int32
	var aZ, a0, D, a1, bM, bN, a2, a3, E, bO, bP, bQ, a4, bR, bS, bT int32
	var bU, bV, a5, bW, bX, F, bY, a6, bZ, a7, b0, f, a8, a9, ba, b1 int32
	var n, b2, o, b3, bb, b4, bc, b5, bd, b6, p, b7, q, b8, b9, be int32
	var ca, bf, cb, cc, cd, ce, cf, bg, cg, aw, ax, g, G, r, s, t int32
	var u, v, ch, ci, cj, ck, cl, cm, bh int32
	var cn int64
	_, _ = bF, bK
	d = 0
	bi = m.G0
	c = bi - 48
	m.G0 = c
	if l2 == d {
		goto r
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l2)))
	w = bj
s:
	ay = 0
	m.StepsLeft = a - 1
	h = Fn6600(m, 45643636)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if h == 0 {
		r = ay
		s = d
		t = d
		u = d
		v = d
		goto c
	}
	if w == 1 {
		goto t
	}
	if 0 < w {
		goto g
	}
	an = d
	aO = d
u:
	if l1 == 0 {
		goto v
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bu&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aP, 8882674)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 121, aQ, aQ)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = aP
b:
	G = 0
	r = g
	s = G
	t = G
	u = G
	v = G
c:
	m.StepsLeft = a - 1
	Fn6261(m, t)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8489(m, s)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6871(m, v)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, u)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, r)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7438(m, h)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bh = d
x:
	m.G0 = c + 48
	m.StepsLeft = a
	return bh
r:
	w = -1
	goto s
a:
	m.StepsLeft = a
	return 0
d:
	bh = h
	goto x
w:
	av = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	bF = Fn6322(m)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if aY != 0 {
		goto y
	}
	C = base.B2i32(e == av)
z:
	m.StepsLeft = a - 1
	bK = Fn6323(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aZ = an & 255
	if aZ != 2 {
		goto A
	}
B:
	D = 0
	m.StepsLeft = a - 1
	a1 = Fn7468(m, e, 82)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if a1 < 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(b, uint32(e)+56))
	m.StepsLeft = a - 1
	a2 = Fn7450(m, bN, a1)
	b = m.M
	a = m.StepsLeft
	a3 = 0
	if base.B2i32(a2 == a3)|base.B2i32((base.B2i32(e != av)|C)&1 == a3) != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn7782(m, a2)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if E == 0 {
		g = D
		goto b
	}
	bP = *(*int32)(unsafe.Add(b, uint32(E)))
	if bP != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn6430(m, E)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
h:
	if e != av {
		F = D
		goto i
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if a4 == 0 {
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	m.StepsLeft = a - 1
	bR = Fn7422(m, c+44, a4)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto D
	}
	a5 = D
E:
	bW = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn7420(m, bW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	F = a5
i:
	if base.B2i32(an&255 != 2)|F != 0 {
		f = F
		goto e
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, a6, 8882674)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 123, a7, a7)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = a6
	goto b
v:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aW, 8882674)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aX = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 786690, aX, aX)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = aW
	goto b
F:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if base.B2i32(ao == 0)|base.B2i32(ao != aR) != 0 {
		as = ao
		at = aR
		goto j
	}
	ap = j + 1
	aq = 8689289
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if B == 0 {
		as = B
		at = ar
		goto j
	}
	aS = 1
	if B == ar {
		ap = ap + aS
		aq = aq + aS
		goto G
	}
	as = B
	at = ar
j:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, au, 8882674)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(i)+4))
	aU = 0
	if as-at != 0 {
		goto H
	}
	aV = 1
I:
	if aV != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aT
	m.StepsLeft = a - 1
	Fn11752(m, 34, 172, 8512693, c+16)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = au
	goto b
g:
	k = ay
	Q = d
	R = d
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 0
	if base.B2i32(l2 == S)|base.B2i32(k < S) != 0 {
		i = S
		goto k
	}
	bo = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bo <= k {
		i = 0
		goto k
	}
	bp = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(b, uint32(bp+k<<2)))
	i = bq
k:
	l = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if l == 0 {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	aC = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if base.B2i32(T == 0)|base.B2i32(T != aC) != 0 {
		X = T
		Y = aC
		goto m
	}
	U = l + 1
	V = 8464897
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if y == 0 {
		X = y
		Y = W
		goto m
	}
	aD = 1
	if y == W {
		U = U + aD
		V = V + aD
		goto L
	}
	X = y
	Y = W
m:
	if X-Y == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aE, 8882674)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(i)+4))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = cn
	m.StepsLeft = a - 1
	Fn11752(m, 34, 120, 8512482, c+32)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = aE
	goto b
t:
	H = 0
	if base.B2i32(l2 == H)|0 != 0 {
		I = H
		goto n
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bl <= H {
		I = 0
		goto n
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(b, uint32(bm+0)))
	I = bn
n:
	az = *(*int32)(unsafe.Add(b, uint32(I)+4))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	aA = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if base.B2i32(J == 0)|base.B2i32(J != aA) != 0 {
		O = J
		P = aA
		goto o
	}
	K = az + 1
	L = 8689289
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if x == 0 {
		O = x
		P = N
		goto o
	}
	aB = 1
	if x == N {
		K = K + aB
		L = L + aB
		goto M
	}
	O = x
	P = N
o:
	if O-P == 0 {
		goto d
	}
	goto g
N:
	an = al
	aO = am
	goto u
l:
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aF = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aF) != 0 {
		ad = Z
		ae = aF
		goto p
	}
	aa = j + 1
	ab = 8742936
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if z == 0 {
		ad = z
		ae = ac
		goto p
	}
	aG = 1
	if z == ac {
		aa = aa + aG
		ab = ab + aG
		goto O
	}
	ad = z
	ae = ac
p:
	aH = ad - ae
	if aH|Q&255 == 0 {
		goto P
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aJ = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if base.B2i32(af == 0)|base.B2i32(af != aJ) != 0 {
		aj = af
		ak = aJ
		goto q
	}
	ag = j + 1
	ah = 8537794
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if A == 0 {
		aj = A
		ak = ai
		goto q
	}
	aK = 1
	if A == ai {
		ag = ag + aK
		ah = ah + aK
		goto Q
	}
	aj = A
	ak = ai
q:
	aL = aj - ak
	if aL|R&255 != 0 {
		goto F
	}
	if l != 0 {
		goto R
	}
	aM = 1
S:
	al = Q
	am = aM
T:
	aN = k + 1
	if w != aN {
		k = aN
		Q = al
		R = am
		goto K
	}
	goto N
P:
	if l != 0 {
		goto U
	}
	aI = 1
V:
	al = aI
	am = R
	goto T
U:
	aI = 2
	goto V
R:
	aM = 2
	goto S
H:
	aV = base.B2i32(aL == aU) | base.B2i32(aH == aU)
	goto I
J:
	*(*int32)(unsafe.Add(b, uint32(c))) = aT
	m.StepsLeft = a - 1
	Fn11752(m, 34, 171, 8512693, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = au
	goto b
y:
	bH = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	bI = Fn8483(m, bH, aY)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = base.B2i32(bI != 0)
	goto z
e:
	a8 = aO & 255
	if a8 != 2 {
		goto W
	}
X:
	b1 = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	n = Fn6872(m, b1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn6428(m, e+4)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if o != 0 {
		goto Y
	}
	bb = 0
Z:
	if bb == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	p = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if p != 0 {
		goto ab
	}
ac:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, be, 8882674)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bf, bf)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	r = f
	s = be
	t = p
	u = o
	v = n
	goto c
A:
	a0 = 1
	if (base.B2i32(aZ != a0)|C)&a0 != 0 {
		f = 0
		goto e
	}
	goto B
C:
	f = E
	goto e
D:
	bT = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	bU = Fn7460(m, bT)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a5 = bU
	goto E
f:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = ax
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = aw
	*(*int32)(unsafe.Add(b, uint32(h))) = f
	goto d
W:
	a9 = 0
	ba = 1
	if (base.B2i32(a8 != ba)|C)&ba != 0 {
		goto ad
	}
	if f != 0 {
		aw = 0
		ax = a9
		goto f
	}
	goto X
ad:
	aw = 0
	ax = a9
	goto f
Y:
	bb = n
	goto Z
aa:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, bc, 8882674)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bd = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 122, bd, bd)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	r = f
	s = 0
	t = bc
	u = o
	v = n
	goto c
ae:
	m.StepsLeft = a - 1
	cc = Fn6273(m, p, q)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(q))) = 4
	aw = p
	ax = o
	goto f
ab:
	m.StepsLeft = a - 1
	q = Fn6600(m, 45672184)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if q != 0 {
		goto ae
	}
	goto ac
af:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8882674)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, bg, bg)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = f
	s = q
	t = p
	u = o
	v = n
	goto c
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bA, c, bB, bC, d, bD, e, bE, at, t, bF, f, bG, g, bH int32
	var bI, bJ, bK, bL, bM, bN, H, bO, bP, bQ, u, au, bR, bS, bT, A int32
	var bU, av, q, bV, bW, bX, bY, bZ, b0, b1, b2, I, b3, b4, aw, b5 int32
	var b6, J, b7, b8, b9, K, ca, cb, L, cc, cd, ax, ce, cf, ay, cg int32
	var az, ch, ci, cj, ck, cl, cm, cn, aA, v, N, co, cp, cq, O, h int32
	var cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, aC, cA, aD, w, cB, x int32
	var cC, P, j, cD, cE, cF, cG, aE, cH, cI, cJ, cK, cL, cM, aF, cN int32
	var cO, cP, aG, Q, R, S, cQ, cR, cS, T, y, cT, cU, cV, cW, cX int32
	var aH, cY, cZ, aI, c0, aJ, B, c1, aK, c2, c3, c4, U, V, c5, c6 int32
	var c7, W, c8, c9, da, aL, db, dc, dd, aM, r, X, Y, de, df, dg int32
	var Z, C, dh, aa, di, dj, dk, ab, dl, dm, dn, aN, do, dp, aO, aP int32
	var dq, aQ, aR, s, D, ac, aS, E, aT, aU, z, ad, aV, k, l, n int32
	var o, p, aW, aX, aY, aZ, a0, a1, ae, af, ag, ah, ai, aj, ak, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, dr, ds, dt, du, dv, dw int32
	var bt, dx, bu, al, dy, F, am, G, an, bv, ao, bw, dz, dA, ap, aq int32
	var bx, ar, dB, dC, as, dD, dE, by, bz, dF, dG, dH, dI int32
	i = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn6440(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	t = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bI | 4
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bJ | 4
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bK | 4
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	bM = Fn6514(m, f, bL)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto b
	}
	H = 0
	if base.B2i32(l1 == H)|0 != 0 {
		u = H
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bO <= H {
		u = 0
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+0)))
	u = bQ
f:
	au = 0
	if base.B2i32(l1 == au)|0 != 0 {
		A = au
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bR <= 1 {
		A = 0
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	A = bT
g:
	if l1 == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = bU
B:
	if 0 < av {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ch = Fn6477(m, f, u, 45600040)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		E = i
		goto d
	}
	m.StepsLeft = b - 1
	cj = Fn6477(m, g, A, 45600040)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cl = Fn6465(m, t, f, g, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
	if l1 == 0 {
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = cn
F:
	if 3 <= aA {
		goto G
	}
H:
	m.StepsLeft = b - 1
	w = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if x == 0 {
		goto I
	}
	j = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cE = Fn6473(m, j, w, cD, f, c)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto h
	}
	if l2 == 0 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = cG
K:
	m.StepsLeft = b - 1
	cH = Fn6267(m, l2, w, aE)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cK = Fn6473(m, 0, x, cJ, g, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto i
	}
	if l2 == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = cM
M:
	m.StepsLeft = b - 1
	cN = Fn6267(m, l2, x, aF)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto i
	}
	if l1 == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = cP
O:
	if aG < 3 {
		goto j
	}
	Q = 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q - 2
	S = 0
	if base.B2i32(e == S)|base.B2i32(R < S) != 0 {
		T = S
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ <= R {
		T = 0
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+R<<2)))
	T = cS
k:
	m.StepsLeft = b - 1
	y = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cV = Fn6473(m, 0, y, cU, T, c)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto Q
	}
	if l2 == 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = cX
S:
	m.StepsLeft = b - 1
	cY = Fn6267(m, l2, y, aH)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto T
	}
	k = 0
	l = y
	n = j
	o = d
	p = e
c:
	aW = k
	aX = l
	aY = 0
	aZ = n
	a0 = o
	a1 = p
U:
	ae = aW
	af = aX
	ag = aY
	ah = 0
	ai = aZ
	aj = a0
	ak = a1
l:
	a2 = ae
	a3 = af
	a4 = ag
	a5 = 0
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = ak
V:
	ba = a2
	bb = a3
	bc = 0
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
W:
	bj = ba
	bk = 0
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
X:
	m.StepsLeft = b - 1
	Fn6511(m, bj)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6511(m, bl)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6511(m, bq)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6511(m, bm)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6276(m, br, 3729)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6276(m, bs, 3729)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if c != 0 {
		goto Y
	}
m:
	m.StepsLeft = b - 1
	Fn6444(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, bn)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, bp)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, bo)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
e:
	aV = 0
	k = aV
	l = i
	n = i
	o = aV
	p = i
	goto c
a:
	m.StepsLeft = b
	return 0
z:
	at = 0
	k = at
	l = i
	n = i
	o = d
	p = at
	goto c
b:
	ad = 0
	k = ad
	l = ad
	n = ad
	o = d
	p = e
	goto c
n:
	z = 0
	ba = z
	bb = z
	bc = aU
	bd = z
	be = z
	bf = z
	bg = i
	bh = d
	bi = e
	goto W
A:
	av = -1
	goto B
C:
	q = i
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch q {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	J = 0
	if base.B2i32(l1 == J)|base.B2i32(q < J) != 0 {
		K = J
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b7 <= q {
		K = 0
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+q<<2)))
	K = b9
o:
	m.StepsLeft = b - 1
	ca = Fn6465(m, f, f, K, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn6513(m, f)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	if d == 0 {
		goto ac
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = cd
ad:
	m.StepsLeft = b - 1
	ce = Fn6267(m, d, L, ax)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		aU = L
		goto n
	}
p:
	ay = q + 1
	if l1 == 0 {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = cg
af:
	if ay < az {
		q = ay
		goto Z
	}
	goto D
ab:
	m.StepsLeft = b - 1
	b1 = Fn6465(m, f, u, A, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn6513(m, f)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	if d == 0 {
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = b4
ah:
	m.StepsLeft = b - 1
	b5 = Fn6267(m, d, I, aw)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto p
	}
	aU = I
	goto n
aa:
	m.StepsLeft = b - 1
	bV = Fn6477(m, g, u, 45600040)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bX | 4
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bZ = Fn6494(m, f, g, bY, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto b
	}
	goto p
ag:
	aw = -1
	goto ah
ac:
	ax = -1
	goto ad
ae:
	az = -1
	goto af
d:
	aT = 0
	k = aT
	l = aT
	n = E
	o = d
	p = e
	goto c
E:
	aA = -1
	goto F
G:
	v = 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	if base.B2i32(l1 == N)|base.B2i32(v < N) != 0 {
		O = N
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	if co <= v {
		O = 0
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+v<<2)))
	O = cq
q:
	m.StepsLeft = b - 1
	h = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cs | 4
	m.StepsLeft = b - 1
	ct = Fn6477(m, h, O, 45600040)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		E = h
		goto d
	}
	m.StepsLeft = b - 1
	cv = Fn6465(m, t, t, h, c)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		E = h
		goto d
	}
	if e == 0 {
		goto aj
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = cx
ak:
	m.StepsLeft = b - 1
	cy = Fn6267(m, e, h, aB)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		E = h
		goto d
	}
	aC = v + 1
	if l1 == 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = cA
am:
	if aC < aD {
		v = aC
		goto ai
	}
	goto H
aj:
	aB = -1
	goto ak
al:
	aD = -1
	goto am
I:
	P = 0
	aW = P
	aX = P
	aY = w
	aZ = P
	a0 = d
	a1 = e
	goto U
h:
	aS = 0
	ae = aS
	af = aS
	ag = w
	ah = x
	ai = j
	aj = d
	ak = e
	goto l
J:
	aE = -1
	goto K
i:
	ac = 0
	ae = ac
	af = ac
	ag = ac
	ah = x
	ai = j
	aj = d
	ak = e
	goto l
L:
	aF = -1
	goto M
j:
	m.StepsLeft = b - 1
	B = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	aK = 0
	if base.B2i32(l1 == aK)|0 != 0 {
		U = aK
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c2 <= 1 {
		U = 0
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	U = c4
r:
	V = 0
	if base.B2i32(l1 == V)|0 != 0 {
		W = V
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c5 <= V {
		W = 0
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+0)))
	W = c7
s:
	m.StepsLeft = b - 1
	c8 = Fn6494(m, B, U, W, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto t
	}
	if l3 == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = da
ao:
	m.StepsLeft = b - 1
	db = Fn6267(m, l3, B, aL)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto t
	}
	if l1 == 0 {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = dd
aq:
	if aM < 3 {
		goto ar
	}
	r = 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = r - 2
	Y = 0
	if base.B2i32(d == Y)|base.B2i32(X < Y) != 0 {
		Z = Y
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if de <= X {
		Z = 0
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+X<<2)))
	Z = dg
u:
	m.StepsLeft = b - 1
	C = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	aa = 0
	if base.B2i32(l1 == aa)|base.B2i32(r < aa) != 0 {
		ab = aa
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	if di <= r {
		ab = 0
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+r<<2)))
	ab = dk
v:
	m.StepsLeft = b - 1
	dl = Fn6494(m, C, Z, ab, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto w
	}
	if l3 == 0 {
		goto at
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = dn
au:
	m.StepsLeft = b - 1
	do = Fn6267(m, l3, C, aN)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		goto w
	}
	aO = 1
	aP = r + aO
	if l1 == 0 {
		goto av
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = dq
aw:
	if aP < aQ {
		r = aP
		goto as
	}
	aR = aO
ax:
	s = 0
	bj = s
	bk = aR
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = j
	br = d
	bs = e
	goto X
N:
	aG = -1
	goto O
Q:
	k = 0
	l = y
	n = j
	o = d
	p = e
	goto c
R:
	aH = -1
	goto S
T:
	aI = Q + 1
	if l1 == 0 {
		goto ay
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = c0
az:
	if aJ <= aI {
		goto j
	}
	Q = aI
	goto P
ay:
	aJ = -1
	goto az
t:
	D = 0
	a2 = D
	a3 = D
	a4 = D
	a5 = B
	a6 = D
	a7 = j
	a8 = d
	a9 = e
	goto V
an:
	aL = -1
	goto ao
w:
	k = C
	l = 0
	n = j
	o = d
	p = e
	goto c
ap:
	aM = -1
	goto aq
ar:
	aR = 1
	goto ax
at:
	aN = -1
	goto au
av:
	aQ = -1
	goto aw
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bt != 0 {
		goto aA
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = dx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(dy+bu<<2)))
	if uint32(al) <= uint32(F) {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = al - F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am - G
	an = 1
	bv = (am - an) & 15
	if G&an == 0 {
		ap = G
		aq = bv
		goto y
	}
	ao = 1
	bw = G - ao
	if am&15 != ao {
		ap = bw
		aq = bv - ao
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	ap = bw
	aq = 15
y:
	if al == F+an {
		goto x
	}
	bx = ap
	ar = aq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aC
	}
	as = ar - 1
aD:
	if as != 0 {
		goto aE
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dE
	by = 15
aF:
	bz = bx - 2
	if bz != 0 {
		bx = bz
		ar = by
		goto aB
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt - 1
	goto m
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dC
	as = 15
	goto aD
aE:
	by = as - 1
	goto aF
}
func Fn7883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bj, j, x, h, bk, f, bl, bm, ai, bn, aj, bo, o, k, y, z int32
	var A, bp, ak, bq, B, p, al, am, an, C, ao, ap, D, E, aq, ar int32
	var F, G, as, H, I, at, J, K, au, av, aw, ax, ay, az, aA, aB int32
	var br, L, aC, aD, N, aE, O, P, aF, Q, R, aG, S, T, aH, aI int32
	var q, bs, bt, aJ, bu, aK, bv, aL, bw, aM, bx, U, V, r, by, bz int32
	var aN, bA, W, bB, aO, bC, aP, bD, s, X, bE, bF, aQ, bG, aR, bH int32
	var g, c, bI, aS, aT, bJ, bK, aU, aV, aW, t, l, bL, u, bM, bN int32
	var aX, aY, bO, bP, bQ, aZ, a0, bR, bS, bT, a1, a2, bU, bV, bW, Y int32
	var Z, v, aa, a3, bX, bY, bZ, ab, a4, b0, b1, w, n, a5, b2, a6 int32
	var b3, a7, b4, ac, a8, a9, b5, ba, b6, b7, i, b8, b9, ca, cb, cc int32
	var cd, ce, cf, bb, cg, ch, ad, ae, af, bc, bd, be, ag, bf, ah, ci int32
	var cj, bg, ck, bh, bi, d, e, cl, cm int32
	bj = m.G0
	j = bj - 80
	m.G0 = j
	x = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	h = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8593(m, l2)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f <= 0 {
		goto c
	}
	if x == -1 {
		o = f
		goto d
	}
	if -5 < x {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ai, 8950248)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 136, aj, aj)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = ai
	e = 0
b:
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, h)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.G0 = j + 80
	m.StepsLeft = a
	return d
c:
	bi = 0
	d = bi
	e = bi
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	y = 0
	z = *(*int32)(unsafe.Add(b, uint32(k)+4))
	A = z - 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(k)+16)))
	if bp&4 != 0 {
		goto i
	}
	if z == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(b, uint32(k)))
	L = *(*int32)(unsafe.Add(b, uint32(br+A<<2)))
	aC = 0
	aD = 16
	N = int32(uint32(L) >> (uint(aD) % 32))
	if N != 0 {
		goto k
	}
	aE = aC
l:
	if N != 0 {
		goto m
	}
	O = L
n:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto o
	}
	aF = 0
p:
	if P != 0 {
		goto q
	}
	Q = O
r:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto s
	}
	aG = 0
t:
	if R != 0 {
		goto u
	}
	S = Q
v:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto w
	}
	aH = 0
x:
	if T != 0 {
		goto y
	}
	aI = S
z:
	q = A<<5 | base.B2i32(L != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
e:
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	bt = Fn6508(m, bs)
	b = m.M
	a = m.StepsLeft
	aJ = base.I32_div_s(bt+7, int32(8))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	aK = (q - 1) & 7
	if int32(uint32(bu)>>(uint(aK)%32)) != 0 {
		goto A
	}
	U = q & 7
	V = base.B2i32(U == 1)
	r = aJ - V
	if r < f+2 {
		goto B
	}
	W = r - f - 2
	if o == -3 {
		s = W
		goto f
	}
	if o <= W {
		s = o
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aO, 8950248)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 109, aP, aP)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = aO
	e = 0
	goto b
i:
	ak = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if 0 < ak {
		goto C
	}
	aA = y
D:
	if z != 0 {
		goto E
	}
	aB = 0
F:
	q = aB
	goto e
C:
	bq = *(*int32)(unsafe.Add(b, uint32(k)))
	B = bq
	p = A
	al = y
	am = ak
	an = y
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p != 0 {
		goto H
	}
	C = -1
I:
	ao = 0
	ap = 16
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	E = int32(uint32(D) >> (uint(ap) % 32))
	if E != 0 {
		goto J
	}
	aq = ao
K:
	ar = 0
	if E != 0 {
		goto L
	}
	F = D
M:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto N
	}
	as = ar
O:
	if G != 0 {
		goto P
	}
	H = F
Q:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto R
	}
	at = 0
S:
	if I != 0 {
		goto T
	}
	J = H
U:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto V
	}
	au = 0
W:
	if K != 0 {
		goto X
	}
	av = J
Y:
	if p != 0 {
		goto Z
	}
	aw = aq | base.B2i32(D != ar) | as | at | au + base.B2i32(1 < uint32(av))
aa:
	ax = (C^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		B = B + 4
		p = p - ay
		al = ax
		am = az
		an = C
		goto G
	}
	aA = ax
	goto D
H:
	C = an
	goto I
J:
	aq = ap
	goto K
L:
	F = E
	goto M
N:
	as = 8
	goto O
P:
	H = G
	goto Q
R:
	at = 4
	goto S
T:
	J = I
	goto U
V:
	au = 2
	goto W
X:
	av = K
	goto Y
Z:
	aw = ao
	goto aa
E:
	aB = aA
	goto F
j:
	q = 0
	goto e
k:
	aE = aD
	goto l
m:
	O = N
	goto n
o:
	aF = 8
	goto p
q:
	Q = P
	goto r
s:
	aG = 4
	goto t
u:
	S = R
	goto v
w:
	aH = 2
	goto x
y:
	aI = T
	goto z
A:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aL, 8950248)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 133, aM, aM)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = aL
	e = 0
	goto b
B:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8950248)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 109, aN, aN)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = 0
	e = 0
	goto b
f:
	X = l4 + V
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(X+r-1))))
	if bE != 188 {
		goto ab
	}
	g = r + (f ^ -1)
	m.StepsLeft = a - 1
	c = Fn11754(m, g, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	aS = g + X
	if l3 != 0 {
		goto ac
	}
	aT = l2
ad:
	m.StepsLeft = a - 1
	bJ = Fn8659(m, c, g, aS, f, aT)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ < 0 {
		goto ae
	}
	if g <= 0 {
		goto g
	}
	aU = 3
	aV = g & aU
	aW = 0
	if uint32(aU) <= uint32(W) {
		goto af
	}
	Z = aW
ag:
	v = Z + c
	aa = l4 + (Z + V)
	a3 = aV
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	bZ = bX ^ bY
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(bZ)
	ab = 1
	a4 = a3 - ab
	if a4 != 0 {
		v = v + ab
		aa = aa + ab
		a3 = a4
		goto ah
	}
g:
	if U != 1 {
		goto ai
	}
aj:
	w = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = w + 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(w+c))))
	if a5 != 0 {
		goto al
	}
	if w < g-1 {
		w = n
		goto ak
	}
al:
	if a5 != 1 {
		goto am
	}
	ac = g - n
	if U == 1 {
		goto an
	}
	a8 = 0
ao:
	a9 = f - aJ - a8
	if base.B2i32(s&-3 == -4)|base.B2i32(a9+s+n == -1) == 0 {
		goto ap
	}
	i = 0
	m.StepsLeft = a - 1
	b8 = Fn8453(m, h, l2, i)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		d = i
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	ca = Fn8454(m, h, 10884752, 8)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		d = i
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	cc = Fn8454(m, h, l1, f)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		d = i
		e = c
		goto b
	}
	if n+a9 != -1 {
		goto aq
	}
ar:
	bb = j + 16
	m.StepsLeft = a - 1
	cg = Fn8456(m, h, bb, 0)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		d = i
		e = c
		goto b
	}
	ad = 0
	if f == ad {
		ah = ad
		goto h
	}
	ae = bb
	af = aS
	bc = f
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if bd == be {
		goto at
	}
	ah = bd - be
h:
	if ah == 0 {
		goto au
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
	Fn11751(m, 9059171, 0, 8950248)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 104, bg, bg)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bh = i
av:
	*(*int32)(unsafe.Add(b, uint32(l5))) = ac
	d = bh
	e = c
	goto b
ab:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aQ, 8950248)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 134, aR, aR)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = aQ
	e = 0
	goto b
ac:
	aT = l3
	goto ad
ae:
	d = 0
	e = c
	goto b
af:
	t = aW
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = t + c
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	u = t + X
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	bN = bL ^ bM
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(bN)
	aX = 1
	aY = l + aX
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(u+aX))))
	bQ = bO ^ bP
	*(*uint8)(unsafe.Add(b, uint32(aY))) = uint8(bQ)
	aZ = 2
	a0 = l + aZ
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(u+aZ))))
	bT = bR ^ bS
	*(*uint8)(unsafe.Add(b, uint32(a0))) = uint8(bT)
	a1 = 3
	a2 = l + a1
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(u+a1))))
	bW = bU ^ bV
	*(*uint8)(unsafe.Add(b, uint32(a2))) = uint8(bW)
	Y = t + 4
	if g&2147483644 != Y {
		t = Y
		goto aw
	}
	if aV == 0 {
		goto g
	}
	Z = Y
	goto ag
ai:
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	b1 = b0 & int32(base.Ui32(int32(255))>>(uint(8-aK)%32))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(b1)
	goto aj
am:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, a6, 8950248)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 135, a7, a7)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = a6
	e = c
	goto b
an:
	a8 = -1
	goto ao
ap:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ba, 8950248)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(j))) = s
	m.StepsLeft = a - 1
	Fn11752(m, 4, 136, 8790332, j)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = ba
	e = c
	goto b
aq:
	m.StepsLeft = a - 1
	ce = Fn8454(m, h, n+c, ac)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		d = i
		e = c
		goto b
	}
	goto ar
at:
	ag = 1
	bf = bc - ag
	if bf != 0 {
		ae = ae + ag
		af = af + ag
		bc = bf
		goto as
	}
	ah = ad
	goto h
au:
	bh = 1
	goto av
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, aR, f, c, q, h, i, r, V, aS, C, W, X, Y, Z, s int32
	var aa, aT, aU, aV, aW, ab, D, aX, ac, E, ad, ae, af, d, j, k int32
	var ag, ah, t, F, ai, aj, ak, al, u, aY, am, an, ao, ap, aq, v int32
	var g, G, H, ar, l, w, as, at, au, I, av, aw, J, K, n, x int32
	var ax, ay, az, aA, aB, aZ, aC, y, aD, a0, a1, a2, a3, aE, L, a4 int32
	var aF, N, O, aG, z, aH, a5, aI, P, o, Q, aJ, aK, aL, R, S int32
	var aM, T, p, A, aN, aO, aP, B, aQ, e int32
	_ = aY
	U = 0
	if 2 <= uint32(l3) {
		goto k
	}
	if l1 == 0 {
		goto a
	}
l:
	f = l0
	c = 1
	q = l1
	h = U
	i = U
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if r == 42 {
		goto n
	}
	Z = 255
	if base.B2i32(25 < uint32((r&223-65)&Z))&base.B2i32(10 <= uint32((r-48)&Z)) == 0 {
		goto o
	}
	switch r - 45 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
a:
	if l4&32768 != 0 {
		goto r
	}
	ao = l0
	ap = l1
s:
	if ap == l3 {
		aL = ao
		goto f
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return e
f:
	if l3 == 0 {
		goto t
	}
	R = aL
	S = l2
	aM = l3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 0
	p = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if p == T {
		e = T
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if uint32((A-65)&255) < 26 {
		goto v
	}
	aN = A
w:
	aO = 255
	if uint32((p-65)&aO) < 26 {
		goto x
	}
	aP = p
y:
	if base.B2i32(A != p)&base.B2i32(aN&aO != aP) != 0 {
		e = T
		goto c
	}
	B = 1
	aQ = aM - B
	if aQ != 0 {
		R = R + B
		S = S + B
		aM = aQ
		goto u
	}
	e = B
	goto c
z:
	aq = l0 + l1
	v = aq + (d ^ -1)
	g = d - l0
	if uint32(l3) < uint32(v+g) {
		goto b
	}
	if g != 0 {
		goto A
	}
B:
	aw = d + 1
	if v != 0 {
		goto C
	}
D:
	if g != 0 {
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if aZ != 46 {
		goto g
	}
	if l3 != v {
		goto E
	}
	goto b
k:
	if l1 == 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if aR != 46 {
		goto l
	}
	goto a
F:
	if k&5|base.B2i32(j < 2) != 0 {
		goto a
	}
	if d != 0 {
		goto z
	}
	goto a
d:
	ag = 1
	ah = q - ag
	if ah != 0 {
		f = f + ag
		c = k
		q = ah
		h = d
		i = j
		goto m
	}
	goto F
n:
	V = 1
	if q != V {
		goto G
	}
	C = V
H:
	if h|(c&8|i) != 0 {
		goto a
	}
	W = 1
	X = c & W
	Y = 0
	if base.B2i32(base.B2i32(l4&4 == 0)|X&C == Y)|base.B2i32((X|C)&W == Y) != 0 {
		goto a
	}
	d = f
	j = 0
	k = c & -10
	goto d
G:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	C = base.B2i32(aS == 46)
	goto H
o:
	if base.B2i32(c&1 == 0)|base.B2i32(uint32(q) < 4) != 0 {
		goto I
	}
	s = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = f + s
	aT = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	m.StepsLeft = a - 1
	aU = Fn6294(m, aT)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(s)+uint32(_consts[64]))))
	m.StepsLeft = a - 1
	aW = Fn6294(m, aV)
	b = m.M
	a = m.StepsLeft
	ab = aU - aW
	if ab != 0 {
		E = ab
		goto h
	}
	D = 0
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aX == D {
		E = D
		goto h
	}
	ac = s + 1
	if uint32(ac) < 4 {
		s = ac
		goto J
	}
	E = D
h:
	if E != 0 {
		goto K
	}
	ad = 8
L:
	ae = ad
M:
	d = h
	j = i
	k = ae & -6
	goto d
I:
	ae = c
	goto M
K:
	ad = c
	goto L
p:
	if c&1 != 0 {
		goto a
	}
	d = h
	j = i
	k = c | 4
	goto d
q:
	if c&5 != 0 {
		goto a
	}
	af = 1
	d = h
	j = i + af
	k = af
	goto d
r:
	if uint32(l1) <= uint32(l3) {
		al = l0
		u = l1
		goto i
	}
	t = l0
	F = l1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(ai == 0)|base.B2i32(l4&16 != 0)&base.B2i32(ai == 46) != 0 {
		al = t
		u = F
		goto i
	}
	aj = 1
	ak = F - aj
	if uint32(l3) < uint32(ak) {
		t = t + aj
		F = ak
		goto N
	}
	aL = l0 + (l1 - l3)
	goto f
i:
	aY = base.B2i32(l3 == u)
	if l3 == u {
		goto O
	}
	am = l1
P:
	if l3 == u {
		goto Q
	}
	an = l0
R:
	ao = an
	ap = am
	goto s
O:
	am = l3
	goto P
Q:
	an = al
	goto R
A:
	G = l0
	H = l2
	ar = l0 - d
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if l == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if uint32((w-65)&255) < 26 {
		goto T
	}
	as = w
U:
	at = 255
	if uint32((l-65)&at) < 26 {
		goto V
	}
	au = l
W:
	if base.B2i32(l == w)|base.B2i32(as&at == au) == 0 {
		goto b
	}
	I = 1
	av = ar + I
	if av != 0 {
		G = G + I
		H = H + I
		ar = av
		goto S
	}
	goto B
T:
	as = w | 32
	goto U
V:
	au = l | 32
	goto W
C:
	J = aw
	K = d - aq + 1
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(K+(l2+l3)))))
	if n == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if uint32((x-65)&255) < 26 {
		goto Y
	}
	ax = x
Z:
	ay = 255
	if uint32((n-65)&ay) < 26 {
		goto aa
	}
	az = n
ab:
	if base.B2i32(n == x)|base.B2i32(ax&ay == az) == 0 {
		goto b
	}
	aA = 1
	aB = K + aA
	if aB != 0 {
		J = J + aA
		K = aB
		goto X
	}
	goto D
Y:
	ax = x | 32
	goto Z
aa:
	az = n | 32
	goto ab
e:
	aG = l2 + g
	z = 1
	aH = l3 - v
	if aH == g+z {
		goto ac
	}
	if aH == g {
		e = z
		goto c
	}
ad:
	aI = l3 - l1 + 1
	P = aG
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	Q = 255
	if base.B2i32(uint32((o-48)&Q) < 10)|base.B2i32(uint32((o-65)&Q) < 26)|(O&base.B2i32(o == 46)|base.B2i32(o == 45))|base.B2i32(uint32((o-97)&Q) <= 25) == 0 {
		goto b
	}
	aJ = 1
	aK = aI - aJ
	if aK != 0 {
		aI = aK
		P = P + aJ
		goto ae
	}
	e = z
	goto c
E:
	O = int32(uint32(l4&8) >> 3)
	goto e
g:
	if uint32(l3) < 4 {
		O = 0
		goto e
	}
	aC = 0
	y = aC
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = l2 + y
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(aD))))
	m.StepsLeft = a - 1
	a1 = Fn6294(m, a0)
	b = m.M
	a = m.StepsLeft
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(y)+uint32(_consts[64]))))
	m.StepsLeft = a - 1
	a3 = Fn6294(m, a2)
	b = m.M
	a = m.StepsLeft
	aE = a1 - a3
	if aE != 0 {
		N = aE
		goto j
	}
	L = 0
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if a4 == L {
		N = L
		goto j
	}
	aF = y + 1
	if uint32(aF) < 4 {
		y = aF
		goto af
	}
	N = L
j:
	if N == 0 {
		e = aC
		goto c
	}
	O = 0
	goto e
ac:
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if a5 != 42 {
		goto ad
	}
	e = z
	goto c
t:
	m.StepsLeft = a
	return 1
v:
	aN = A | 32
	goto w
x:
	aP = p | 32
	goto y
}
func Fn8517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, c, bi, f, bj, bk, aD, o, E, bl, bm, bn, u, F, G, aE int32
	var bo, aF, bp, H, d, bq, br, aG, aH, aI, aJ, aK, p, v, q, r int32
	var I, bs, bt, bu, j, g, h, J, aL, K, L, N, w, aM, O, P int32
	var bv, bw, bx, by, Q, aN, R, S, T, x, aO, U, V, bz, bA, bB int32
	var bC, W, aP, X, Y, Z, y, aQ, aa, ab, aR, bD, bE, bF, ac, aS int32
	var ad, ae, af, z, aT, ag, ah, ai, aU, aj, ak, al, A, aV, am, an int32
	var ao, aW, ap, aq, ar, B, aX, as, at, k, l, n, aY, bG, aZ, bH int32
	var au, av, aw, ax, bI, s, bJ, a0, bK, bL, bM, a1, bN, bO, C, bP int32
	var ay, az, bQ, bR, bS, aA, bT, bU, i, bV, e, bW, bX, bY, bZ, b0 int32
	var b1, a2, b2, a3, b3, b4, a4, t, a5, aB, b5, b6, a6, b7, b8, a7 int32
	var a8, b9, a9, ca, ba, cb, bb, cc, cd, bc, ce, cf, cg, ch, bd, ci int32
	var be, cj, aC, ck, cl, bf, cm, bg, cn, D int32
	var co, cp int64
	_ = bL
	bh = m.G0
	c = bh - 32
	m.G0 = c
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = Fn6814(m, l1, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ba, 8449435)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bb = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 172, bb, bb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = ba
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return D
e:
	m.StepsLeft = b - 1
	Fn6276(m, aC, 3456)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bf, 8449435)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 219, bg, bg)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	D = bf
	goto d
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8669225)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci
	if bd != 0 {
		goto u
	}
	be = F
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	m.StepsLeft = b - 1
	Fn11752(m, 13, 218, 8512645, c+16)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aC = d
	goto e
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bc, 8669225)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn11752(m, 13, 218, 8512627, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf == 0 {
		aC = bc
		goto e
	}
a:
	m.StepsLeft = b
	return 0
t:
	if f == 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = bk
x:
	if aD <= 0 {
		D = 1
		goto d
	}
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	if base.B2i32(f == E)|base.B2i32(o < E) != 0 {
		u = E
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl <= o {
		u = 0
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+o<<2)))
	u = bn
h:
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	aE = Fn6576(m, G)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if aE == 0 {
		goto z
	}
	H = aE
A:
	m.StepsLeft = b - 1
	d = Fn8502(m, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if d == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = br
C:
	if aG <= 0 {
		goto D
	}
	aJ = -1
	aK = 0
	p = aK
	v = aK
	q = aJ
	r = aJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	if base.B2i32(d == I)|base.B2i32(p < I) != 0 {
		j = I
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs <= p {
		j = 0
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+p<<2)))
	j = bu
i:
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if base.B2i32(J == 0)|base.B2i32(J != aL) != 0 {
		O = J
		P = aL
		goto j
	}
	K = h + 1
	L = 8592263
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if w == 0 {
		O = w
		P = N
		goto j
	}
	aM = 1
	if w == N {
		K = K + aM
		L = L + aM
		goto F
	}
	O = w
	P = N
j:
	if O-P == 0 {
		goto G
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(Q == 0)|base.B2i32(Q != aN) != 0 {
		U = Q
		V = aN
		goto k
	}
	R = h + 1
	S = 8413342
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if x == 0 {
		U = x
		V = T
		goto k
	}
	aO = 1
	if x == T {
		R = R + aO
		S = S + aO
		goto H
	}
	U = x
	V = T
k:
	if U-V == 0 {
		goto I
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if base.B2i32(W == 0)|base.B2i32(W != aP) != 0 {
		aa = W
		ab = aP
		goto l
	}
	X = h + 1
	Y = 8622181
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if y == 0 {
		aa = y
		ab = Z
		goto l
	}
	aQ = 1
	if y == Z {
		X = X + aQ
		Y = Y + aQ
		goto J
	}
	aa = y
	ab = Z
l:
	if aa-ab == 0 {
		goto K
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if base.B2i32(ac == 0)|base.B2i32(ac != aS) != 0 {
		ag = ac
		ah = aS
		goto m
	}
	ad = h + 1
	ae = 8496398
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if z == 0 {
		ag = z
		ah = af
		goto m
	}
	aT = 1
	if z == af {
		ad = ad + aT
		ae = ae + aT
		goto L
	}
	ag = z
	ah = af
m:
	if ag-ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if base.B2i32(ai == 0)|base.B2i32(ai != aU) != 0 {
		am = ai
		an = aU
		goto n
	}
	aj = g + 1
	ak = 8622167
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if A == 0 {
		am = A
		an = al
		goto n
	}
	aV = 1
	if A == al {
		aj = aj + aV
		ak = ak + aV
		goto M
	}
	am = A
	an = al
n:
	if am-an == 0 {
		goto N
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(ao == 0)|base.B2i32(ao != aW) != 0 {
		as = ao
		at = aW
		goto o
	}
	ap = g + 1
	aq = 8689289
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if B == 0 {
		as = B
		at = ar
		goto o
	}
	aX = 1
	if B == ar {
		ap = ap + aX
		aq = aq + aX
		goto O
	}
	as = B
	at = ar
o:
	if as-at != 0 {
		goto b
	}
	k = 1
	l = q
	n = r
c:
	aY = p + 1
	if d == 0 {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = bG
Q:
	if aY < aZ {
		p = aY
		v = k
		q = l
		r = n
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = k
	av = l
	aw = n
	ax = bH
R:
	bI = m.G0
	s = bI - 32
	m.G0 = s
	bJ = *(*int32)(unsafe.Add(a, _consts[70]))
	if bJ == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	bL = Fn11714(m, 64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a1 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6280(m, a1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	C = Fn6270(m, bO, s+12)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if C < 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, _consts[70]))
	az = 0
	if base.B2i32(ay == az)|base.B2i32(C < az) != 0 {
		aA = az
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bQ <= C {
		aA = 0
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+C<<2)))
	aA = bS
q:
	i = aA
U:
	if i == 0 {
		goto r
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bV&1 == 0 {
		goto r
	}
	t = i
V:
	if 0 <= av {
		goto W
	}
X:
	if 0 <= aw {
		goto Y
	}
Z:
	if ax != 0 {
		goto aa
	}
ab:
	a5 = 1
	if au == 0 {
		aB = a5
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au | 1
	aB = a5
s:
	m.G0 = s + 32
	if aB == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6276(m, d, 3456)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a7 = 1
	a8 = o + a7
	if f == 0 {
		goto ad
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = b9
ae:
	if a8 < a9 {
		o = a8
		goto y
	}
	D = a7
	goto d
w:
	aD = -1
	goto x
z:
	m.StepsLeft = b - 1
	aF = Fn6577(m, G)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aF == 0 {
		goto g
	}
	H = aF
	goto A
B:
	aG = -1
	goto C
D:
	aH = -1
	aI = 0
	au = aI
	av = aH
	aw = aH
	ax = aI
	goto R
G:
	m.StepsLeft = b - 1
	bv = Fn23696(m, g, c+28, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by != 0 {
		goto b
	}
	k = v
	l = bv
	n = r
	goto c
I:
	m.StepsLeft = b - 1
	bz = Fn23696(m, g, c+28, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC != 0 {
		goto b
	}
	k = v
	l = q
	n = bz
	goto c
K:
	aR = c + 24
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	m.StepsLeft = b - 1
	bD = Fn8528(m, g, 124, 1, 3435, aR)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bF != 0 {
		k = v
		l = q
		n = r
		goto c
	}
	goto b
N:
	k = 2
	l = q
	n = r
	goto c
P:
	aZ = -1
	goto Q
af:
	if i != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	a4 = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	t = e
	goto V
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, a2, 8778000)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524301, a3, a3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aB = a2
	goto s
S:
	m.StepsLeft = b - 1
	a0 = Fn6265(m, 3196)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = a0
	if a0 == 0 {
		goto f
	}
	goto T
r:
	m.StepsLeft = b - 1
	e = Fn11755(m, 20, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	bY = Fn6273(m, bX, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn11758(m, e, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto f
p:
	m.StepsLeft = b - 1
	bT = Fn6583(m, s+12, 10793408, 28, 20, 3195)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	i = bT
	goto U
ag:
	co = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cp
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = b4 | 1
	goto ah
W:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8669225)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524301, a6, a6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aC = d
	goto e
ad:
	a9 = -1
	goto ae
u:
	be = bd
	goto v
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, a5, e, x, a6, S, r, y, z, T, U, a7, V, a8, W, A int32
	var a9, c, ba, f, g, X, bb, Y, j, bc, Z, bd, aa, be, ab, bf int32
	var ac, bg, ad, bh, ae, bi, af, bj, ag, bk, ah, bl, ai, bm, aj, bn int32
	var ak, bo, al, bp, bq, br, am, bs, bt, an, ao, bu, bv, bw, bx, ap int32
	var s, B, t, C, aq, D, ar, E, l, F, G, as, at, au, by, av int32
	var bz, aw, H, bA, d, bB, h, i, ax, bC, ay, k, bD, az, bE, aA int32
	var bF, aB, bG, aC, bH, aD, bI, aE, bJ, aF, bK, aG, bL, aH, bM, aI int32
	var bN, aJ, bO, aK, bP, aL, bQ, bR, bS, aM, bT, bU, aN, I, aO, aP int32
	var bV, bW, bX, aQ, aR, aS, n, u, o, bY, bZ, b0, aT, p, aU, aV int32
	var b1, aW, b2, b3, J, b4, b5, b6, K, v, b7, b8, b9, ca, L int32
	var N, q, aX, aY, O, w, P, Q, cb, cc, aZ, cd, ce, a0, a1, a2 int64
	var cf, cg, ch, ci, cj, ck, a3, cl, cm, cn, co, a4, cp, cq, cr, cs int64
	R = 0
	a5 = m.G0
	e = a5 - 16
	m.G0 = e
	N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	x = int32(uint32(l3) >> 4)
	q = N + base.I64_extend_i32_u(x)
	if base.B2i32(x == R)|base.B2i32(4294967295 < uint64(q)) != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 == 0 {
		goto c
	}
	S = base.I32_clz(int32(uint32(base.I32_wrap_i64(q)) >> 1))
	r = 32 - S
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(y) < uint32(r) {
		goto g
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ao == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, l2, x, bu, bv+1, l0+120, ao, l0+136)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ap = l3 & -16
	n = l1 + ap
	u = l2 + ap
d:
	o = l3 & 15
	if o != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = q
	L = 1
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
b:
	L = 0
	goto e
c:
	aX = N + 1
	if uint64(q) < uint64(aX) {
		n = l1
		u = l2
		goto d
	}
	B = l1
	C = l2
	O = N
	P = aX
	s = B
	t = C
	aY = O
	w = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY&1 == 0 {
		I = 0
		goto f
	}
	aq = 0
	D = -1
	Q = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	E = aq - ar
	if Q&2 == 0 {
		aq = E
		D = D - ar
		Q = int64(uint64(Q) >> 1)
		goto l
	}
	l = 0 - E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) <= uint32(F) {
		I = l
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(G) <= uint32(l) {
		goto m
	}
n:
	aw = D + F
	H = F << 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = bA + H
	bB = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = 1
	i = d + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bC = ax << (uint(h) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(bC)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k = 7
	bD = ay<<(uint(h)%32) | int32(uint32(ax)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bD)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bE = az<<(uint(h)%32) | int32(uint32(ay)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bE)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bF = aA<<(uint(h)%32) | int32(uint32(az)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bF)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bG = aB<<(uint(h)%32) | int32(uint32(aA)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(bG)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	bH = aC<<(uint(h)%32) | int32(uint32(aB)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(bH)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	bI = aD<<(uint(h)%32) | int32(uint32(aC)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(bI)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bJ = aE<<(uint(h)%32) | int32(uint32(aD)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bJ)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bK = aF<<(uint(h)%32) | int32(uint32(aE)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bK)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	bL = aG<<(uint(h)%32) | int32(uint32(aF)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(bL)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	bM = aH<<(uint(h)%32) | int32(uint32(aG)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(bM)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bN = aI<<(uint(h)%32) | int32(uint32(aH)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bN)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bO = aJ<<(uint(h)%32) | int32(uint32(aI)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bO)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bP = aK<<(uint(h)%32) | int32(uint32(aJ)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bP)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bQ = aL<<(uint(h)%32) | int32(uint32(aK)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bS = bR<<(uint(h)%32) | int32(uint32(aL)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bS)
	aM = d + 31
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bU = bT ^ int32(uint32(bB)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bU)
	aN = aw + 1
	if aN != 0 {
		aw = aN
		H = H + 16
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	I = l
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aO == 0 {
		goto b
	}
	aP = aO + I<<4
	cb = *(*int64)(unsafe.Add(a, uint32(aP)))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aZ = cb ^ cc
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aZ
	cd = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	a0 = cd ^ ce
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(s)))
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = a2 ^ cf
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = a1 ^ cg
	*(*int64)(unsafe.Add(a, uint32(e))) = a2 ^ aZ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a0 ^ a1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32, int32, int32))(m, e, e, bV)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	ci = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ci ^ cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ch ^ ck
	aQ = 16
	aR = t + aQ
	aS = s + aQ
	a3 = w + 1
	if uint64(a3) <= uint64(q) {
		B = aS
		C = aR
		O = w
		P = a3
		s = B
		t = C
		aY = O
		w = P
		goto k
	}
	n = aS
	u = aR
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(z) <= uint32(r) {
		goto p
	}
q:
	W = S + y - 32
	A = y << 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = a9 + A
	ba = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 1
	g = c + 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bb = X << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bb)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	j = 7
	bc = Y<<(uint(f)%32) | int32(uint32(X)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(bc)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bd = Z<<(uint(f)%32) | int32(uint32(Y)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(bd)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	be = aa<<(uint(f)%32) | int32(uint32(Z)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(be)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bf = ab<<(uint(f)%32) | int32(uint32(aa)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(bf)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bg = ac<<(uint(f)%32) | int32(uint32(ab)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bg)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bh = ad<<(uint(f)%32) | int32(uint32(ac)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(bh)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bi = ae<<(uint(f)%32) | int32(uint32(ad)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bi)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bj = af<<(uint(f)%32) | int32(uint32(ae)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(bj)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bk = ag<<(uint(f)%32) | int32(uint32(af)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(bk)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bl = ah<<(uint(f)%32) | int32(uint32(ag)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(bl)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bm = ai<<(uint(f)%32) | int32(uint32(ah)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bm)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bn = aj<<(uint(f)%32) | int32(uint32(ai)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bn)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bo = ak<<(uint(f)%32) | int32(uint32(aj)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bo)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bp = al<<(uint(f)%32) | int32(uint32(ak)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	br = bq<<(uint(f)%32) | int32(uint32(al)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(br)
	am = c + 31
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bt = bs ^ int32(uint32(ba)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bt)
	an = W + 1
	if an != 0 {
		W = an
		A = A + 16
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	goto h
p:
	T = 4
	U = z + (r-z)&60 + T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	V = Fn11757(m, a7, U<<(uint(T)%32), 9059171, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if V == 0 {
		L = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	goto q
a:
	m.StepsLeft = b
	return 0
m:
	as = 0
	at = 4
	au = G + (as-(E+G))&-4 + at
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	av = Fn11757(m, by, au<<(uint(at)%32), 9059171, as)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = av
	goto n
i:
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = cl ^ cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	co = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cn ^ co
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, int32, int32))(m, l0+120, e, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = 0
	if o != 1 {
		goto s
	}
	v = aT
t:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+e))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(u+v))) = uint8(b9)
u:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	if o != 0 {
		goto v
	}
w:
	ca = 128
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(ca)
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	cq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cp ^ cq
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = cr ^ cs
	goto j
s:
	p = aT
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = u + p
	aV = p + e
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	aW = n + p
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	b3 = b1 ^ b2
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(b3)
	J = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+J))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+J))))
	b6 = b4 ^ b5
	*(*uint8)(unsafe.Add(a, uint32(aU+J))) = uint8(b6)
	K = p + 2
	if l3&14 != K {
		p = K
		goto x
	}
	if l3&1 == 0 {
		goto u
	}
	v = K
	goto t
v:
	base.MemoryCopy(m, e, n, o)
	goto w
}
func Fn9669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Y, c, Z, aa, ab, ac, ad, ae, y, af, o, z, A, B, ag int32
	var ah, ai, C, aj, ak, al, am, D, an, ao, E, ap, F, aq, p, G int32
	var H, I, J, t, ar, K, L, N, O, as, at, l, n, P, u, au int32
	var av, aw, Q, q, ax, ay, az, R, S, aA, i, aB, aC, j, aD, T int32
	var aE, v, e, r, k, s, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, U, V, aQ, aR, aS, W, aT, aU, aV, aW, aX, aY, aZ, g, h int32
	var a0, a1, w, x, a2, a3, f int32
	var X, a4, a5, a6, a7 int64
	d = 0
	Y = m.G0
	c = Y - 96
	m.G0 = c
	if l3 == d {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn9670(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = d
		goto b
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aY = Fn9671(m, o, aU, aV, aW, aX, 0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659409)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 132, y, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = d
	goto b
d:
	m.StepsLeft = b - 1
	Fn6420(m, c, 64)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7028(m, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = x
	goto b
c:
	if i == 0 {
		w = g
		x = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn11760(m, i, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7028(m, g)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = h
	goto b
i:
	g = 0
	h = d
	goto c
e:
	g = e
	h = 1
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	B = Fn8673(m, A, 8888389)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ak != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659409)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 137, E, E)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = d
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	t = Fn11755(m, p, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if t == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	K = t
	L = p
s:
	if uint32(l2-1073741825) < 3221225472 {
		f = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 1073741824 < uint32(N) {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 1073741824 < uint32(O) {
		f = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	P = 0
	if B != 0 {
		i = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8606030
	u = c + 72
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(u))) = X
	au = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = a5
	m.StepsLeft = b - 1
	av = Fn8672(m, l, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto g
	}
	if n == 0 {
		goto t
	}
	if l2 == n {
		goto k
	}
	Q = base.I32_rotl(n-20, int32(30))
	if base.B2i32(11 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&2189 == 0) != 0 {
		goto g
	}
k:
	q = c + 72
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 8656227
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	ay = Fn8672(m, l, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(R) < 65 {
		i = P
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn11755(m, R, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if S != 0 {
		i = S
		goto f
	}
g:
	w = 0
	x = d
	goto d
u:
	m.StepsLeft = b - 1
	F = Fn8593(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if F <= 0 {
		f = d
		goto b
	}
	p = F
	G = d
	H = d
	goto j
o:
	if o != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659409)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 129, C, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = d
	goto b
p:
	m.StepsLeft = b - 1
	al = Fn8673(m, A, 8917525)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto v
	}
	D = 132
w:
	p = D
	G = 10914304
	H = 3
	goto j
v:
	D = 164
	goto w
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if J != 0 {
		K = I
		L = J
		goto s
	}
	goto r
f:
	m.StepsLeft = b - 1
	aB = Fn8668(m, l, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	j = Fn8667(m, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	if i == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16777216
	m.StepsLeft = b - 1
	T = Fn8666(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T == 0 {
		goto i
	}
	if i != 0 {
		goto A
	}
	v = c
B:
	e = T
	r = l1
	k = l2
	s = 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn8669(m, e, c+72, 4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aH = Fn8669(m, e, at, N)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aJ = Fn8669(m, e, as, O)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto F
	}
	if uint32(j) <= uint32(k) {
		goto G
	}
	m.StepsLeft = b - 1
	aN = Fn8670(m, e, v, 0, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto H
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, r, v, k)
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l2
	goto k
x:
	g = 0
	h = d
	goto c
y:
	if 64 < uint32(j) {
		w = 0
		x = d
		goto d
	}
	goto z
A:
	v = i
	goto B
I:
	g = 0
	h = d
	goto c
D:
	g = e
	h = d
	goto c
E:
	g = e
	h = d
	goto c
F:
	g = e
	h = d
	goto c
J:
	m.StepsLeft = b - 1
	Fn7028(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = base.I32_rotr(s, int32(24))&U | base.I32_rotr(s&U, int32(8))
	m.StepsLeft = b - 1
	V = Fn8666(m, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V != 0 {
		e = V
		r = r + j
		k = k - j
		s = s + 1
		goto C
	}
	goto I
G:
	m.StepsLeft = b - 1
	aL = Fn8670(m, e, r, 0, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto K
	}
	if k != j {
		goto J
	}
	goto e
K:
	g = e
	h = d
	goto c
H:
	g = e
	h = d
	goto c
n:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659409)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 129, W, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = d
	goto b
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, K, L, w, j, aD, N, aE, O, aF, aG, aH, aI, aJ, c int32
	var x, aK, e, aL, l, aM, aN, aO, g, P, Q, R, i, d, S, T int32
	var U, n, aP, h, aQ, V, W, aR, X, aS, Y, aT, aU, Z, aV, aW int32
	var aa, ab, ac, ad, ae, y, o, af, z, ag, aX, aY, ah, p, A, ai int32
	var B, q, aZ, a0, a1, a2, C, D, aj, ak, E, al, a3, am, an, r int32
	var F, G, H, a4, a5, a6, s, a7, ao, ap, aq, a8, a9, ar, ba, bb int32
	var bc, bd, be, bf, as, at, bg, au, bh, bi, bj, bk, t, bl, bm, bn int32
	var bo, av, aw, bp, bq, u, ax, ay, I, J, br, az, bs, bt, bu, aA int32
	var aB, bv, bw, bx, aC, k int32
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(v)+144))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	w = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = *(*int32)(unsafe.Add(a, uint32(v)+148))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	N = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+152))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l5, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, l5, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = m.G0
	c = aJ - 2288
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+144))
	e = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(x)+152))
	l = *(*int32)(unsafe.Add(a, uint32(x)+148))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	aN = Fn6705(m, c+36, c - -64, 2144)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	aw = f
f:
	m.G0 = c + 2288
	if aw == 0 {
		k = f
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32, int32))(m, l5, 2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
h:
	k = 1
b:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
e:
	g = e << 1
	P = 0
	if e == P {
		r = P
		goto c
	}
	Q = e & 3
	R = c + 2208
	if 4 <= uint32(e) {
		goto i
	}
	ad = l3
	ae = R
j:
	y = ad
	o = ae
	af = Q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = ag & 15
	*(*uint8)(unsafe.Add(a, uint32(o+z))) = uint8(aX)
	aY = int32(uint32(ag) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aY)
	ah = af - z
	if ah != 0 {
		y = y + z
		o = o + 2
		af = ah
		goto k
	}
l:
	p = 0
	if g == p {
		r = p
		goto c
	}
	A = 0
	if 4 <= uint32(g) {
		goto m
	}
	aj = p
	ak = A
n:
	E = A
	al = aj
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E+(c+2208+ak)))))
	am = al + a3
	an = E + 1
	if an != 2 {
		E = an
		al = am
		goto o
	}
	r = am
c:
	F = c + 2208 + g
	G = 15
	H = g*G - r
	a4 = H & G
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(a4)
	a5 = int32(uint32(H&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(a5)
	a6 = int32(uint32(H)>>8) & G
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a6)
	s = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l5, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ao) < uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao - e
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap + e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+2208+s))))
	m.StepsLeft = b - 1
	a8 = Fn10222(m, l0, ap, aq, (15-aq)&255, l4, l5, c+36)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto r
	}
	t = 0
d:
	m.StepsLeft = b - 1
	bl = Fn6709(m, c+36)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, c - -64, 2144)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, c+2208, 67)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bl != 0 {
		goto s
	}
	av = 0
t:
	aw = av
	goto f
i:
	i = l3
	d = R
	S = e & -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = 15
	aP = U & n
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(aP)
	h = 4
	aQ = int32(uint32(U) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aQ)
	V = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	aR = W & n
	*(*uint8)(unsafe.Add(a, uint32(d+V))) = uint8(aR)
	X = 2
	aS = int32(uint32(W) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aS)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i+X))))
	aT = Y & n
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aT)
	aU = int32(uint32(Y) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(aU)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+V))))
	aV = Z & n
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(aV)
	aW = int32(uint32(Z) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aW)
	aa = i + h
	ab = d + 8
	ac = S - h
	if ac != 0 {
		i = aa
		d = ab
		S = ac
		goto u
	}
	if Q == 0 {
		goto l
	}
	ad = aa
	ae = ab
	goto j
m:
	ai = p
	B = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = c + 2208 + B
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	C = ai + aZ + a0 + a1 + a2
	D = B + 4
	if g&-4 != D {
		ai = C
		B = D
		goto v
	}
	if g&2 == 0 {
		r = C
		goto c
	}
	aj = C
	ak = D
	goto n
w:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+40))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32))(m, c, l5)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32, int32))(m, c, l5)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	as = 0
	at = c + 32
	if at == as {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+36)+12))
	*(*int32)(unsafe.Add(a, uint32(at))) = bg
	au = 1
y:
	if au == 0 {
		t = as
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, c, c - -64, bh, l6, 32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = bj
	goto d
q:
	t = 0
	goto d
r:
	ar = s + 1
	if g+3 == ar {
		goto w
	}
	s = ar
	goto p
x:
	au = 0
	goto y
s:
	av = t
	goto t
g:
	u = l1
	ax = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ay) < uint32(w) {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ay - w
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + w
	J = ax + 1
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, l5, J)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if u&1 == 0 {
		goto A
	}
	aA = 1
	aB = int32(uint32(u-aA) >> (uint(aA) % 32))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, l5, aB)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, I, l6, l6, 32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		k = f
		goto b
	}
	aC = aB
B:
	if J != L {
		u = aC
		ax = J
		goto z
	}
	goto h
A:
	az = int32(uint32(u) >> 1)
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, l5, az)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l6, I, l6, 32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		aC = az
		goto B
	}
	k = f
	goto b
}
func Fn10601(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, ad, bb, bc, p, bd, be, bf, o, v, bg, l, q, ae, af int32
	var bh, bi, ag, bj, d, bk, bl, bm, ah, bn, bo, e, bp, bq, br, ai int32
	var bs, aj, bt, n, bu, ak, bv, al, bw, am, bx, an, by, ao, bz, w int32
	var bA, bB, bC, ap, bD, bE, bF, bG, bH, aq, bI, bJ, bK, ar, bL, bM int32
	var bN, bO, bP, bQ, as, bR, bS, bT, bU, bV, bW, at, bX, bY, bZ, b0 int32
	var b1, au, b2, b3, b4, b5, b6, av, b7, x, y, z, b8, aw, b9, A int32
	var r, ax, ay, az, B, aA, aB, C, D, aC, aD, E, F, aE, G, H int32
	var aF, I, J, aG, aH, aI, aJ, aK, aL, aM, aN, ca, K, aO, aP, L int32
	var aQ, N, O, aR, P, Q, aS, R, S, aT, aU, T, f, g, cb, cc int32
	var aV, cd, ce, cf, aW, cg, ch, ci, cj, ck, cl, aX, cm, cn, co, aY int32
	var cp, cq, cr, cs, ct, aZ, cu, cv, cw, a0, cx, cy, cz, cA, cB, cC int32
	var a1, cD, U, h, c, i, j, cE, a2, cF, a3, V, cG, s, W, t int32
	var X, a4, Y, a5, cH, cI, Z, aa, a6, ab, cJ, cK, ac, cL, cM, a7 int32
	var a8, cN, cO, cP, cQ, cR, cS, a9, cT, ba int32
	k = 0
	u = 1
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if ad&u != 0 {
		goto k
	}
	ba = u
l:
	m.StepsLeft = a
	return ba
k:
	bb = ad & 254
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	p = Fn11755(m, bc, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bg = m.G0
	l = bg - 16
	m.G0 = l
	q = *(*int32)(unsafe.Add(b, uint32(v)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(v)+16))
	af = 0
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(af)
	if ae == af {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(b, uint32(v)+48))
	m.StepsLeft = a - 1
	e = Fn6440(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn6445(m, e)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bE = Fn8452(m, d, be)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto q
	}
	if 8191 <= uint32(o) {
		goto r
	}
	bM = int32(uint32(o) >> 5)
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(bM)
	m.StepsLeft = a - 1
	bN = Fn8454(m, d, l+15, 1)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto s
	}
	bS = o << 3
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(bS)
	m.StepsLeft = a - 1
	bT = Fn8454(m, d, l+15, 1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto t
	}
	if o == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bY = Fn8454(m, d, bf, o)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524294, au, au)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
c:
	m.StepsLeft = a - 1
	Fn11758(m, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
f:
	m.StepsLeft = a - 1
	Fn6444(m, c)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, i)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.G0 = l + 16
	if j == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	cR = Fn8454(m, cP, p, cQ)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		a9 = u
		goto v
	}
d:
	a9 = 0
v:
	m.StepsLeft = a - 1
	Fn11758(m, p, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT == 0 {
		ba = a9
		goto l
	}
a:
	m.StepsLeft = a
	return 0
g:
	U = 0
	h = U
	c = U
	i = U
	j = k
	goto c
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 786690, ag, ag)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524294, ah, ah)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
o:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524291, ai, ai)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = 0
	h = aj
	c = aj
	i = d
	j = k
	goto c
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524291, ap, ap)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
q:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524294, aq, aq)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
r:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 111, ar, ar)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
s:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524294, as, as)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
t:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524294, at, at)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
e:
	m.StepsLeft = a - 1
	b3 = Fn8076(m, q, n, ak, al, e)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto w
	}
	x = 0
	y = *(*int32)(unsafe.Add(b, uint32(n)+4))
	z = y - 1
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	if b8&4 != 0 {
		goto x
	}
	if y == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(b, uint32(n)))
	K = *(*int32)(unsafe.Add(b, uint32(ca+z<<2)))
	aO = 0
	aP = 16
	L = int32(uint32(K) >> (uint(aP) % 32))
	if L != 0 {
		goto z
	}
	aQ = aO
A:
	if L != 0 {
		goto B
	}
	N = K
C:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto D
	}
	aR = 0
E:
	if O != 0 {
		goto F
	}
	P = N
G:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto H
	}
	aS = 0
I:
	if Q != 0 {
		goto J
	}
	R = P
K:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto L
	}
	aT = 0
M:
	if S != 0 {
		goto N
	}
	aU = R
O:
	T = z<<5 | base.B2i32(K != aO) | aQ | aR | aS | aT + base.B2i32(1 < uint32(aU))
h:
	f = base.I32_div_s(T+7, int32(8))
	m.StepsLeft = a - 1
	g = Fn11755(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if g == 0 {
		goto P
	}
	if f < 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	cc = Fn6522(m, ak, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aV = cc
R:
	if aV < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cd = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	if f < 0 {
		goto S
	}
	m.StepsLeft = a - 1
	cf = Fn6522(m, al, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aW = cf
T:
	if aW < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cg = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	cj = Fn8083(m, q, ci, am, an, e)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	if f < 0 {
		goto U
	}
	m.StepsLeft = a - 1
	cl = Fn6522(m, am, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aX = cl
V:
	if aX < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cm = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
	if f < 0 {
		goto W
	}
	m.StepsLeft = a - 1
	co = Fn6522(m, an, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aY = co
X:
	if aY < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cp = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cr = Fn8083(m, q, ae, ao, w, e)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto b
	}
	if f < 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	ct = Fn6522(m, ao, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aZ = ct
Z:
	if aZ < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cu = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto b
	}
	if f < 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	cw = Fn6522(m, w, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	a0 = cw
ab:
	if a0 < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cx = Fn8454(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cz = Fn8455(m, d, p, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	h = g
	c = e
	i = d
	j = 1
	goto c
w:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 524304, av, av)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
x:
	aw = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if 0 < aw {
		goto ac
	}
	aM = x
ad:
	if y != 0 {
		goto ae
	}
	aN = 0
af:
	T = aN
	goto h
ac:
	b9 = *(*int32)(unsafe.Add(b, uint32(n)))
	A = b9
	r = z
	ax = x
	ay = aw
	az = x
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto ah
	}
	B = -1
ai:
	aA = 0
	aB = 16
	C = *(*int32)(unsafe.Add(b, uint32(A)))
	D = int32(uint32(C) >> (uint(aB) % 32))
	if D != 0 {
		goto aj
	}
	aC = aA
ak:
	aD = 0
	if D != 0 {
		goto al
	}
	E = C
am:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto an
	}
	aE = aD
ao:
	if F != 0 {
		goto ap
	}
	G = E
aq:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto ar
	}
	aF = 0
as:
	if H != 0 {
		goto at
	}
	I = G
au:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto av
	}
	aG = 0
aw:
	if J != 0 {
		goto ax
	}
	aH = I
ay:
	if r != 0 {
		goto az
	}
	aI = aC | base.B2i32(C != aD) | aE | aF | aG + base.B2i32(1 < uint32(aH))
aA:
	aJ = (B^-1)&32 + ax + aI
	aK = 1
	aL = ay - aK
	if aL != 0 {
		A = A + 4
		r = r - aK
		ax = aJ
		ay = aL
		az = B
		goto ag
	}
	aM = aJ
	goto ad
ah:
	B = az
	goto ai
aj:
	aC = aB
	goto ak
al:
	E = D
	goto am
an:
	aE = 8
	goto ao
ap:
	G = F
	goto aq
ar:
	aF = 4
	goto as
at:
	I = H
	goto au
av:
	aG = 2
	goto aw
ax:
	aH = J
	goto ay
az:
	aI = aA
	goto aA
ae:
	aN = aM
	goto af
y:
	T = 0
	goto h
z:
	aQ = aP
	goto A
B:
	N = L
	goto C
D:
	aR = 8
	goto E
F:
	P = O
	goto G
H:
	aS = 4
	goto I
J:
	R = Q
	goto K
L:
	aT = 2
	goto M
N:
	aU = S
	goto O
P:
	h = 0
	c = e
	i = d
	j = k
	goto c
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428116)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a1 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 53, 786691, a1, a1)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	h = g
	c = e
	i = d
	j = k
	goto c
Q:
	aV = -1
	goto R
S:
	aW = -1
	goto T
U:
	aX = -1
	goto V
W:
	aY = -1
	goto X
Y:
	aZ = -1
	goto Z
aa:
	a0 = -1
	goto ab
u:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if a2 != 0 {
		goto aB
	}
	cF = *(*int32)(unsafe.Add(b, uint32(c)+24))
	a3 = cF - 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = a3
	V = *(*int32)(unsafe.Add(b, uint32(c)+32))
	cG = *(*int32)(unsafe.Add(b, uint32(c)+20))
	s = *(*int32)(unsafe.Add(b, uint32(cG+a3<<2)))
	if uint32(V) <= uint32(s) {
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = V - s
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = W - t
	X = 1
	a4 = (W - X) & 15
	if t&X == 0 {
		Z = t
		aa = a4
		goto j
	}
	Y = 1
	a5 = t - Y
	if W&15 != Y {
		Z = a5
		aa = a4 - Y
		goto j
	}
	cH = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(b, uint32(cH)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cI
	Z = a5
	aa = 15
j:
	if V == s+X {
		goto i
	}
	a6 = Z
	ab = aa
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab == 0 {
		goto aD
	}
	ac = ab - 1
aE:
	if ac != 0 {
		goto aF
	}
	cL = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(b, uint32(cL)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cM
	a7 = 15
aG:
	a8 = a6 - 2
	if a8 != 0 {
		a6 = a8
		ab = a7
		goto aC
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = s
	goto f
aB:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = a2 - 1
	goto f
aD:
	cJ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(b, uint32(cJ)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cK
	ac = 15
	goto aE
aF:
	a7 = ac - 1
	goto aG
}
func Fn12248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, x, t, O, P, k, u, v, b, as, at, au, av, aw, Q, ax int32
	var ay, az, y, R, aA, aB, aC, aD, aE, aF, aG, aH, aI, z, d, g int32
	var h, A, l, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, T, aS, aT int32
	var aU, aV, U, B, f, aW, V, W, X, aX, i, C, Y, aY, w, D int32
	var E, Z, aa, ab, ac, ad, aZ, a0, a1, a2, a3, a4, a5, e, n, F int32
	var q, G, r, ae, s, a6, o, af, a7, ag, a8, ah, ai, aj, ak, al int32
	var a9, ba, bb, bc, j, p, H, I, bd, be, J, bf, bg, bh, am, an int32
	var bi int32
	var bj, K, ao, L, ap, bk, aq, bl, ar, bm int64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = l1
	t = l2
	O = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 2147483647
	if uint32(P) <= uint32(t) {
		goto r
	}
	k = t
s:
	u = 0
	v = -1
	b = *(*int32)(unsafe.Add(a, uint32(N)))
	if b == u {
		j = v
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as != 7247 {
		j = v
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch at + 5 {
	case 0, 5:
		goto g
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		j = v
		goto b
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		goto t
	}
u:
	if k < 0 {
		goto v
	}
	if k == 0 {
		o = u
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(bj == 0) == 0 {
		goto h
	}
w:
	d = k
	g = x
	h = u
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP != 2 {
		s = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ != 0 {
		s = h
		goto e
	}
	m.StepsLeft = c - 1
	Fn12237(m, b, -5, 8700120)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = h
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		o = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	o = s
d:
	if o != 0 {
		j = o
		goto b
	}
	af = -1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch a7 + 5 {
	case 0, 5:
		goto z
	default:
		j = af
	}
b:
	p = j
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == H {
		J = H
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bd != 7247 {
		J = H
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)+76))
	J = be
k:
	if J != 0 {
		goto A
	}
B:
	if p < 0 {
		goto C
	}
	am = p + O
	an = t - k
	if an != 0 {
		goto D
	}
l:
	m.StepsLeft = c
	return am
r:
	k = P
	goto s
t:
	Q = 0
	m.StepsLeft = c - 1
	Fn12237(m, b, Q, Q)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto u
	}
a:
	m.StepsLeft = c
	return 0
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch ay + 5 {
	case 0, 5:
	default:
		j = v
		goto b
	}
	m.StepsLeft = c - 1
	Fn12237(m, b, -2, 8438173)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = -1
	goto j
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD != 2 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn12237(m, b, -5, 8700120)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	z = 0
o:
	if z == -1 {
		o = u
		goto d
	}
	goto w
F:
	z = 0
	goto o
p:
	if ar != 0 {
		goto h
	}
	goto F
E:
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ao = base.I64_extend_i32_u(y)
	if K < ao {
		goto G
	}
	L = ao
H:
	R = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(b))) = y - R
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + R
	ap = L & 4294967295
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap + bk
	aq = K - ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = aq
	goto p
G:
	L = K
	goto H
m:
	m.StepsLeft = c - 1
	aG = Fn12242(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 0 {
		z = -1
		goto o
	}
I:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ar = bl
	goto p
J:
	if q == 0 {
		o = r
		goto d
	}
	s = r
	goto e
f:
	if F != 0 {
		goto K
	}
	ae = q
L:
	if ae != 0 {
		d = q
		g = G
		h = r
		goto x
	}
	goto J
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm + base.I64_extend_i32_u(e)
	F = n
	q = d - e
	G = e + g
	r = e + h
	goto f
y:
	if uint32(A) < uint32(d) {
		goto M
	}
	l = d
N:
	if l != 0 {
		goto O
	}
P:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + l
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL - l
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto Q
	}
	S = 0
R:
	e = l
	n = S
	goto c
M:
	l = A
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, g, aJ, l)
	goto P
Q:
	S = -1
	goto R
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto S
	}
T:
	m.StepsLeft = c - 1
	aT = Fn12242(m, b)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		F = 0
		q = d
		G = g
		r = h
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV != 0 {
		goto U
	}
	U = -1
V:
	F = U
	q = d
	G = g
	r = h
	goto f
W:
	if T == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	m.StepsLeft = c - 1
	a3 = Fn12243(m, b)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = a5
	n = a3
	goto c
S:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aS<<1) <= uint32(d) {
		goto W
	}
	goto T
U:
	U = 0
	goto V
X:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	f = B
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = 1073741824
	W = d - f
	if uint32(V) <= uint32(W) {
		goto Z
	}
	X = W
aa:
	aX = m.G0
	i = aX - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f + g
	m.StepsLeft = c - 1
	C = Fn23527(m, aW, i+8, 1, i+4)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aY
ac:
	m.G0 = i + 16
	if w <= 0 {
		goto ad
	}
	D = f + w
	if uint32(D) < uint32(d) {
		f = D
		goto Y
	}
	e = D
	n = 0
	goto c
ad:
	if w < 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	e = f
	n = 0
	goto c
Z:
	X = V
	goto aa
ab:
	if C == 76 {
		goto af
	}
	Y = C
ag:
	*(*int32)(unsafe.Add(a, _consts[71])) = Y
	w = -1
	goto ac
af:
	Y = 8
	goto ag
ae:
	E = *(*int32)(unsafe.Add(a, _consts[71]))
	if E != 6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	if f != 0 {
		e = f
		n = 0
		goto c
	}
ah:
	Z = -1
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	if aa == 0 {
		goto ai
	}
	ac = aa
aj:
	if uint32(E) <= 76 {
		goto ak
	}
	ad = 0
al:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[73]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m.StepsLeft = c - 1
	a1 = Fn23601(m, aZ+44714472, a0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn12237(m, b, Z, a1)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = f
	n = Z
	goto c
ai:
	ab = 62910020
	*(*int32)(unsafe.Add(a, _consts[72])) = ab
	ac = ab
	goto aj
ak:
	ad = E
	goto al
K:
	ae = 0
	goto L
z:
	ag = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 == ag {
		p = ag
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[71]))
	ai = *(*int32)(unsafe.Add(a, _consts[72]))
	if ai == 0 {
		goto am
	}
	ak = ai
an:
	if uint32(ah) <= 76 {
		goto ao
	}
	al = 0
ap:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[73]))))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m.StepsLeft = c - 1
	bb = Fn23601(m, a9+44714472, ba)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn12237(m, b, -1, bb)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	j = af
	goto b
am:
	aj = 62910020
	*(*int32)(unsafe.Add(a, _consts[72])) = aj
	ak = aj
	goto an
ao:
	al = ah
	goto ap
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bg = bf | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bg)
	goto B
C:
	m.StepsLeft = c - 1
	Fn12247(m, l0, k, 8786025)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = c
	return p
D:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bi&8 == 0 {
		x = x + p
		t = an
		O = am
		goto q
	}
	goto l
	goto l
}
func Fn13327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, ah, ai, aj, ak, u, J, al, am, an, p, K, ao, ap, aq int32
	var v, L, N, O, ar, as, at, q, au, P, Q, R, av, aw, ax, g int32
	var ay, az, r, aA, aB, aC, aD, S, d, T, aE, w, l, aF, e, aG int32
	var U, aH, aI, V, x, aJ, aK, aL, aM, aN, aO, aP, y, aQ, i, n int32
	var aR, W, aS, X, Y, aT, z, aU, aV, aW, A, B, s, aX, j, aY int32
	var Z, C, aa, ab, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, ac int32
	var a9, t, ad, D, ba, bb, E, F, G, bc, bd, H, be, bf, bg, bh int32
	var bi, k, I, ae, o, bj, af, bk, bl, ag, bm, bn int32
	_, _, _, _ = aN, aU, a6, bh
	h = m.G0
	c = h + -64
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + -4
	m.StepsLeft = b - 1
	aj = Fn728(m, ah, 9010781, h+-32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if J == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = u - 12
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	ap = Fn13486(m, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L != 0 {
		goto j
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	B = h + -8
	s = h + -12
	aX = m.G0
	j = aX - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	m.StepsLeft = b - 1
	Fn6058(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	if base.B2i32(B == Z)|base.B2i32(s == Z) != 0 {
		goto c
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if p == C {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if aa != 0 {
		goto k
	}
	ab = 8857999
l:
	m.StepsLeft = b - 1
	aZ = Fn5288(m, ab, 1, j+12)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	f = Fn5314(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5195(m, f, p, 0, v)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn5316(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a8 == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	bh = Fn5315(m, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if I != 0 {
		goto p
	}
	ae = 0
q:
	if ae == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	o = Fn5030(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	af = o + 16
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(k+af))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ag = bl
u:
	bm = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	al = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if O == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if p != au {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	g = m.T0[ax].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	d = 0
y:
	if d == 0 {
		goto z
	}
	w = 0
	if d == w {
		e = w
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5314(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l == 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 2885
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	e = l
d:
	if e == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aI == 11 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5197(m, e, q, v)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aM == 0 {
		goto C
	}
	X = 2
	Y = 0
	m.StepsLeft = b - 1
	Fn23443(m, Y, X, 8711748, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b - 1
	aU = Fn5315(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5188(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, h+-48)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(K)))
	if P != 0 {
		goto D
	}
E:
	R = 11277096
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	m.StepsLeft = b - 1
	Fn12458(m, 4, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		R = Q
		goto F
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 1099511627776
	az = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	r = m.T0[az].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	if r == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aD)
	S = g
H:
	d = S
	goto y
G:
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = 0
	goto H
z:
	T = 0
	m.StepsLeft = b - 1
	Fn23443(m, T, 2, 8547602, T)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	m.StepsLeft = b - 1
	Fn5188(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn23443(m, U, 2, 8547415, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	V = q + 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5197(m, e, x, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aK == 0 {
		V = x + 24
		goto I
	}
	goto e
C:
	m.StepsLeft = b - 1
	aN = Fn5316(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aP
K:
	if y == 0 {
		goto L
	}
	if d == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aQ
N:
	m.StepsLeft = b - 1
	n = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if i != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aS)
	z = 262
	goto f
J:
	y = 0
	goto K
L:
	z = 2
	goto f
M:
	i = 0
	goto N
O:
	base.MemoryCopy(m, W, y, i)
	goto P
k:
	ab = aa
	goto l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn5293(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
n:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ac != 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = a9
	ad = f + 16
R:
	D = 0
	if t == D {
		E = D
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if ba&3 != 0 {
		E = D
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	E = bb
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	F = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = 0
	if F == G {
		H = G
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if bc&3 != 0 {
		H = G
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	H = bd
h:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	bf = Fn5073(m, H, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	goto o
Q:
	t = ac
	ad = f + 20
	goto R
p:
	ae = k
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ag = I
	goto u
s:
	base.MemoryCopy(m, af, I, k)
	goto t
}
func Fn13384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cl, c, cm, cn, co, g, e, R, cp, bd, S, aC, T, cq, be, U int32
	var aD, V, cr, aE, W, aF, X, cs, bf, bg, k, l, G, ct, Y, aG int32
	var cu, bh, bi, bj, bk, aH, bl, aI, u, v, Z, bm, cv, bn, bo, bp int32
	var i, cw, cx, aJ, cy, cz, aa, cA, bq, ab, aK, ac, cB, br, ad, aL int32
	var ae, cC, aM, af, aN, ag, cD, bs, bt, n, o, H, cE, ah, aO, cF int32
	var bu, bv, bw, bx, aP, by, aQ, w, x, ai, bz, cG, bA, bB, bC, j int32
	var cH, cI, aR, cJ, cK, bD, cL, cM, bE, cN, bF, cO, cP, bG, bH, cQ int32
	var bI, d, aS, aT, f, aj, cR, bJ, ak, aU, al, cS, bK, am, aV, an int32
	var cT, aW, ao, aX, ap, cU, bL, bM, p, q, I, cV, aq, aY, cW, bN int32
	var bO, bP, bQ, aZ, bR, a0, y, z, ar, bS, cX, bT, bU, a1, J, as int32
	var cY, bV, at, a2, au, cZ, bW, av, a3, aw, c0, a4, ax, a5, ay, c1 int32
	var bX, bY, r, s, K, c2, az, a6, c3, bZ, b0, b1, b2, a7, b3, a8 int32
	var A, B, aA, b4, c4, b5, b6, a9, L, c5, ba, C, c6, c7, c8, c9 int32
	var b7, b8, N, O, da, db, dc, b9, dd, ca, cb, cc, aB, de, df, dg int32
	var dh, cd, ce, P, di, dj, dk, dl, cf, dm, D, dn, do, dp, cg, dq int32
	var dr, bb, bc, ds, h, t, dt, du, dv, Q, dw, dx, E, dy, ch, ci int32
	var cj, ck, dz, dA, dB, F int32
	_, _, _, _, _, _ = cL, c5, c7, db, df, dj
	cl = m.G0
	c = cl - 32
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	cn = Fn728(m, cm, 8560527, c)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = 0
	if base.B2i32(g&3 == R)|base.B2i32(e == R) == R {
		goto q
	}
	k = g
	l = e
	G = base.B2i32(e != R)
h:
	if G == 0 {
		goto l
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(39 == ct)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bl = k
	aI = l
s:
	if aI == 0 {
		goto l
	}
	u = bl
	v = aI
c:
	Z = u
	bm = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 39 == cv {
		goto u
	}
	bn = 1
	bo = bm - bn
	if bo != 0 {
		Z = Z + bn
		bm = bo
		goto t
	}
l:
	bp = 0
v:
	if bp == 0 {
		goto w
	}
	aa = 0
	if base.B2i32(g&3 == aa)|base.B2i32(e == aa) == aa {
		goto x
	}
	n = g
	o = e
	H = base.B2i32(e != aa)
i:
	if H == 0 {
		goto m
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(34 == cE)|base.B2i32(uint32(o) < 4) == 0 {
		goto y
	}
	by = n
	aQ = o
z:
	if aQ == 0 {
		goto m
	}
	w = by
	x = aQ
d:
	ai = w
	bz = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 34 == cG {
		goto B
	}
	bA = 1
	bB = bz - bA
	if bB != 0 {
		ai = ai + bA
		bz = bB
		goto A
	}
m:
	bC = 0
C:
	if bC == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bD = 7
	m.StepsLeft = b - 1
	cL = Fn5063(m, c+16, bD, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE + cN
	cO = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bF)+19)) = cO
	cP = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = cP
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 7
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = bH + cQ
	d = bH
	aS = bD
	aT = bG
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(d) {
		goto F
	}
	f = bI - d
	aj = 0
	if base.B2i32(d&3 == aj)|base.B2i32(f == aj) == aj {
		goto G
	}
	p = d
	q = f
	I = base.B2i32(f != aj)
j:
	if I == 0 {
		goto n
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(39 == cV)|base.B2i32(uint32(q) < 4) == 0 {
		goto H
	}
	bR = p
	a0 = q
I:
	if a0 == 0 {
		goto n
	}
	y = bR
	z = a0
e:
	ar = y
	bS = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 39 == cX {
		goto K
	}
	bT = 1
	bU = bS - bT
	if bU != 0 {
		ar = ar + bT
		bS = bU
		goto J
	}
n:
	a1 = 0
L:
	if a1 != 0 {
		goto M
	}
	J = f
N:
	as = 0
	if base.B2i32(d&3 == as)|base.B2i32(f == as) == as {
		goto O
	}
	r = d
	s = f
	K = base.B2i32(f != as)
k:
	if K == 0 {
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(34 == c2)|base.B2i32(uint32(s) < 4) == 0 {
		goto P
	}
	b3 = r
	a8 = s
Q:
	if a8 == 0 {
		goto o
	}
	A = b3
	B = a8
f:
	aA = A
	b4 = B
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 34 == c4 {
		goto S
	}
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aA = aA + b5
		b4 = b6
		goto R
	}
o:
	a9 = 0
T:
	if a9 != 0 {
		goto U
	}
	L = f
V:
	c5 = base.B2i32(uint32(L) < uint32(J))
	if uint32(L) < uint32(J) {
		goto W
	}
	ba = 34
X:
	C = aS + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(c6) <= uint32(C) {
		goto Y
	}
	b7 = aT
Z:
	*(*uint8)(unsafe.Add(a, uint32(b7+C+15))) = uint8(ba)
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = C
	if uint32(L) < uint32(J) {
		goto aa
	}
	N = L
ab:
	O = N + C
	da = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(da) <= uint32(O) {
		goto ac
	}
	ca = C
	cb = b8
ad:
	if N != 0 {
		goto ae
	}
af:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = O
	aB = O + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(de) <= uint32(aB) {
		goto ag
	}
	cd = cc
ah:
	*(*uint8)(unsafe.Add(a, uint32(cd+aB+15))) = uint8(ba)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aB
	P = O + 2
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(di) <= uint32(P) {
		goto ai
	}
	cf = ce
aj:
	dm = 44
	*(*uint8)(unsafe.Add(a, uint32(P+cf+15))) = uint8(dm)
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	dn = *(*int32)(unsafe.Add(a, _consts[39]))
	if dn == 0 {
		d = d + N
		aS = P
		aT = D
		goto E
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if do&64 != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D)))
	cg = dp - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, D)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 39 {
		goto ak
	}
	bd = 1
	S = e - bd
	aC = 0
	T = g + bd
	if base.B2i32(T&3 == aC)|base.B2i32(S == aC) != 0 {
		k = T
		l = S
		G = base.B2i32(S != aC)
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cq == 39 {
		u = T
		v = S
		goto c
	}
	be = 2
	U = e - be
	aD = 0
	V = g + be
	if base.B2i32(V&3 == aD)|base.B2i32(U == aD) != 0 {
		k = V
		l = U
		G = base.B2i32(U != aD)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cr == 39 {
		u = V
		v = U
		goto c
	}
	aE = 3
	W = e - aE
	aF = 0
	X = g + aE
	if base.B2i32(X&aE == aF)|base.B2i32(W == aF) != 0 {
		k = X
		l = W
		G = base.B2i32(W != aF)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cs == 39 {
		u = X
		v = W
		goto c
	}
	bf = 4
	bg = e - bf
	k = g + bf
	l = bg
	G = base.B2i32(bg != 0)
	goto h
ak:
	u = g
	v = e
	goto c
r:
	Y = k
	aG = l
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = cu ^ 656877351
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		u = Y
		v = aG
		goto c
	}
	bj = 4
	bk = Y + bj
	aH = aG - bj
	if 3 < uint32(aH) {
		Y = bk
		aG = aH
		goto al
	}
	bl = bk
	aI = aH
	goto s
u:
	bp = Z
	goto v
w:
	m.StepsLeft = b - 1
	i = Fn5044(m, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	cx = 39
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aJ != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	cz = 39
	*(*uint16)(unsafe.Add(a, uint32(i+aJ+17))) = uint16(cz)
	goto b
am:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	base.MemoryCopy(m, i+17, cy, aJ)
	goto an
x:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cA == 34 {
		goto ao
	}
	bq = 1
	ab = e - bq
	aK = 0
	ac = g + bq
	if base.B2i32(ac&3 == aK)|base.B2i32(ab == aK) != 0 {
		n = ac
		o = ab
		H = base.B2i32(ab != aK)
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cB == 34 {
		w = ac
		x = ab
		goto d
	}
	br = 2
	ad = e - br
	aL = 0
	ae = g + br
	if base.B2i32(ae&3 == aL)|base.B2i32(ad == aL) != 0 {
		n = ae
		o = ad
		H = base.B2i32(ad != aL)
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cC == 34 {
		w = ae
		x = ad
		goto d
	}
	aM = 3
	af = e - aM
	aN = 0
	ag = g + aM
	if base.B2i32(ag&aM == aN)|base.B2i32(af == aN) != 0 {
		n = ag
		o = af
		H = base.B2i32(af != aN)
		goto i
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cD == 34 {
		w = ag
		x = af
		goto d
	}
	bs = 4
	bt = e - bs
	n = g + bs
	o = bt
	H = base.B2i32(bt != 0)
	goto i
ao:
	w = g
	x = e
	goto d
y:
	ah = n
	aO = o
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = cF ^ 572662306
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		w = ah
		x = aO
		goto d
	}
	bw = 4
	bx = ah + bw
	aP = aO - bw
	if 3 < uint32(aP) {
		ah = bx
		aO = aP
		goto ap
	}
	by = bx
	aQ = aP
	goto z
B:
	bC = ai
	goto C
D:
	m.StepsLeft = b - 1
	j = Fn5044(m, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	cI = 34
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e + 2
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aR != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	cK = 34
	*(*uint16)(unsafe.Add(a, uint32(j+aR+17))) = uint16(cK)
	goto b
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	base.MemoryCopy(m, j+17, cJ, aR)
	goto ar
F:
	dr = 41
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+15))) = uint8(dr)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bb != 0 {
		goto as
	}
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	F = dB
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
G:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cR == 39 {
		goto at
	}
	bJ = 1
	ak = f - bJ
	aU = 0
	al = d + bJ
	if base.B2i32(al&3 == aU)|base.B2i32(ak == aU) != 0 {
		p = al
		q = ak
		I = base.B2i32(ak != aU)
		goto j
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cS == 39 {
		y = al
		z = ak
		goto e
	}
	bK = 2
	am = f - bK
	aV = 0
	an = d + bK
	if base.B2i32(an&3 == aV)|base.B2i32(am == aV) != 0 {
		p = an
		q = am
		I = base.B2i32(am != aV)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cT == 39 {
		y = an
		z = am
		goto e
	}
	aW = 3
	ao = f - aW
	aX = 0
	ap = d + aW
	if base.B2i32(ap&aW == aX)|base.B2i32(ao == aX) != 0 {
		p = ap
		q = ao
		I = base.B2i32(ao != aX)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cU == 39 {
		y = ap
		z = ao
		goto e
	}
	bL = 4
	bM = f - bL
	p = d + bL
	q = bM
	I = base.B2i32(bM != 0)
	goto j
at:
	y = d
	z = f
	goto e
H:
	aq = p
	aY = q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = cW ^ 656877351
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		y = aq
		z = aY
		goto e
	}
	bP = 4
	bQ = aq + bP
	aZ = aY - bP
	if 3 < uint32(aZ) {
		aq = bQ
		aY = aZ
		goto au
	}
	bR = bQ
	a0 = aZ
	goto I
K:
	a1 = ar
	goto L
M:
	J = a1 - d
	goto N
O:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cY == 34 {
		goto av
	}
	bV = 1
	at = f - bV
	a2 = 0
	au = d + bV
	if base.B2i32(au&3 == a2)|base.B2i32(at == a2) != 0 {
		r = au
		s = at
		K = base.B2i32(at != a2)
		goto k
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cZ == 34 {
		A = au
		B = at
		goto f
	}
	bW = 2
	av = f - bW
	a3 = 0
	aw = d + bW
	if base.B2i32(aw&3 == a3)|base.B2i32(av == a3) != 0 {
		r = aw
		s = av
		K = base.B2i32(av != a3)
		goto k
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c0 == 34 {
		A = aw
		B = av
		goto f
	}
	a4 = 3
	ax = f - a4
	a5 = 0
	ay = d + a4
	if base.B2i32(ay&a4 == a5)|base.B2i32(ax == a5) != 0 {
		r = ay
		s = ax
		K = base.B2i32(ax != a5)
		goto k
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if c1 == 34 {
		A = ay
		B = ax
		goto f
	}
	bX = 4
	bY = f - bX
	r = d + bX
	s = bY
	K = base.B2i32(bY != 0)
	goto k
av:
	A = d
	B = f
	goto f
P:
	az = r
	a6 = s
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(az)))
	bZ = c3 ^ 572662306
	b0 = -2139062144
	if (16843008-bZ|bZ)&b0 != b0 {
		A = az
		B = a6
		goto f
	}
	b1 = 4
	b2 = az + b1
	a7 = a6 - b1
	if 3 < uint32(a7) {
		az = b2
		a6 = a7
		goto aw
	}
	b3 = b2
	a8 = a7
	goto Q
S:
	a9 = aA
	goto T
U:
	L = a9 - d
	goto V
W:
	ba = 39
	goto X
Y:
	m.StepsLeft = b - 1
	c7 = Fn5063(m, c+16, C, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = c9
	goto Z
aa:
	N = J
	goto ab
ac:
	m.StepsLeft = b - 1
	db = Fn5063(m, c+16, O, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = dd
	cb = b9
	goto ad
ae:
	base.MemoryCopy(m, ca+cb+16, d, N)
	goto af
ag:
	m.StepsLeft = b - 1
	df = Fn5063(m, c+16, aB, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = dh
	goto ah
ai:
	m.StepsLeft = b - 1
	dj = Fn5063(m, c+16, P, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = dl
	goto aj
as:
	bc = 0
	ds = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*uint8)(unsafe.Add(a, uint32(bb+ds)+16)) = uint8(bc)
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == bc {
		F = bc
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dt) <= uint32(t) {
		goto ax
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if du&64 != 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if dv != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Q = Fn5035(m, h, 1, t, 24)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = t
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dx & -513
	F = Q
	goto g
ax:
	F = h
	goto g
p:
	m.StepsLeft = b - 1
	E = Fn5030(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(t) < uint32(ch) {
		goto ay
	}
	ci = ch
az:
	cj = ci + 1
	if cj != 0 {
		goto aA
	}
aB:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dz&64 != 0 {
		F = E
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dA - 1
	F = E
	goto g
ay:
	ci = t
	goto az
aA:
	ck = 16
	base.MemoryCopy(m, E+ck, h+ck, cj)
	goto aB
}
func Fn13477(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, c, aa, ab, ac, ad, B, C, D, E, F, ae, af, ag, r int32
	var ah, ai, aj, ak, k, g, G, al, s, am, t, an, H, ao, I, ap int32
	var J, aq, l, n, u, ar, as, K, at, au, av, v, e, aw, L, ax int32
	var ay, az, N, d, aA, w, aB, aC, aD, aE, aF, o, O, P, p, Q int32
	var R, S, T, q, x, h, aG, aH, aI, aJ, aK, aL, y, z, aM, aN int32
	var i, U, aO, V, W, X, A, Y, j, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2 int32
	_, _ = aR, aT
	f = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - -64
	m.StepsLeft = b - 1
	ac = Fn728(m, aa, 9010785, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if C == B {
		k = B
		g = f
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = D - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ah == 10 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aj == 0 {
		k = E
		g = r
		goto e
	}
	m.StepsLeft = b - 1
	Fn12458(m, 4, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if G == 0 {
		v = f
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	s = Fn13550(m, al, c+52, c+56, 1, G)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s != 0 {
		l = t
		n = s
		u = f
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		l = t
		n = s
		u = f
		goto g
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	I = Fn5437(m, H, ao, t)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	J = 14
m:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = aq
	n = J
	u = I
g:
	if l != 0 {
		goto n
	}
o:
	if n == 0 {
		v = u
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn12458(m, n, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
j:
	ae = *(*int32)(unsafe.Add(a, uint32(D)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8460372, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn5449(m, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	if g != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if N != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn13496(m, e, l1, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1
	m.StepsLeft = b - 1
	Fn6233(m, k, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
l:
	J = H
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
p:
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto t
u:
	m.StepsLeft = b - 1
	d = Fn5462(m, e, v, N, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	o = 0
	if base.B2i32(e == o)|base.B2i32(d == o) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 18 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P == 0 {
		goto z
	}
	p = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = 1
	S = base.B2i32(Q != R)
	if Q == R {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if T != 0 {
		p = T
		goto A
	}
	q = o
	x = S
h:
	if d != q {
		goto C
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto v
y:
	if g != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn5450(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
D:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto E
z:
	q = o
	x = 1
	goto h
B:
	q = p
	x = S
	goto h
C:
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h != 0 {
		goto F
	}
G:
	y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z != 0 {
		goto H
	}
I:
	if y != 0 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	m.StepsLeft = b - 1
	aM = Fn5471(m, d, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if x != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aT = Fn5483(m, q, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
F:
	if O == 2 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == aI {
		goto N
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != d {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aL
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto G
M:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if aG != d {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = aH
	goto d
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = y
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	goto K
L:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(U == 18)|base.B2i32(d == i) != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 18 {
		goto b
	}
	if U == 2 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if W != 0 {
		goto Q
	}
	X = i
R:
	j = X
S:
	if d == j {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	aR = Fn5476(m, aP, d, aQ, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto b
i:
	A = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if Y != 0 {
		A = Y
		goto T
	}
	j = A
	goto S
Q:
	X = W
	goto R
}
func Fn13595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aj, c, F, G, ak, al, am, H, I, an, ao, ap, aq, ar, as int32
	var g, s, x, at, J, p, au, y, z, K, L, h, t, av, aw, N int32
	var i, u, ax, ay, az, O, aA, P, aB, Q, R, v, aC, aD, A, S int32
	var T, aE, aF, aG, U, V, aH, aI, aJ, aK, W, e, f, aL, j, aM int32
	var X, Y, aN, aO, aP, Z, B, k, C, D, aQ, l, aR, aa, aS, ab int32
	var ac, aT, aU, aV, aW, aX, aY, aZ, ad, a0, d, q, a1, a2, a3, ae int32
	var E, a4, a5, a6, r, a7, a8, af, a9, ag, ba, bb, bc, bd, ah, ai int32
	var be, n, bf, w int32
	o = 0
	aj = m.G0
	c = aj - 32
	m.G0 = c
	switch l0 {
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
	default:
		B = o
		k = o
		C = 1
		D = o
	}
j:
	if l3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 6
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
k:
	if B != 0 {
		goto v
	}
w:
	if C != 0 {
		goto x
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aY == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	ad = Fn4723(m, c+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = ad
	q = ad
z:
	if l4 != 0 {
		goto A
	}
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4982(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ae != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	ba = Fn5039(m, 9059171)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
l:
	if d == 0 {
		goto m
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = bd - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		n = k
		goto d
	}
	ai = k
D:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = ai
d:
	m.StepsLeft = b - 1
	Fn4698(m, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = n
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
e:
	w = 0
	goto g
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	j = Fn5044(m, l3, 1, 24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	X = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if l3 != 0 {
		goto E
	}
F:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+Y))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn881(m, l1, c, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	if aP != 0 {
		goto e
	}
	Z = 1
	B = Z
	k = X
	C = Z
	D = f
	goto j
n:
	e = 46117960
	f = W
	goto b
f:
	m.StepsLeft = b - 1
	aK = Fn4552(m, g, l1, s)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto e
	}
	W = 46131936
	goto n
G:
	W = 46131936
	goto n
r:
	B = o
	k = 1
	C = 0
	D = o
	goto j
s:
	U = 46131968
	V = 46117976
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aH != 0 {
		e = V
		f = U
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 775
	*(*int32)(unsafe.Add(a, _consts[79])) = aI
	e = V
	f = U
	goto b
t:
	S = 46131952
	T = 46117992
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if aE != 0 {
		e = T
		f = S
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 775
	*(*int32)(unsafe.Add(a, _consts[81])) = aF
	e = T
	f = S
	goto b
q:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aq == 0 {
		goto H
	}
I:
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	s = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < x {
		goto f
	}
	if x <= 47 {
		goto J
	}
K:
	J = c + 16
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		i = p
		goto c
	}
	K = s - y
	L = 10
	if base.B2i32(L < K)|base.B2i32(K == L)&base.B2i32(51 <= z) != 0 {
		i = p
		goto c
	}
	h = z - 48
	t = y + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	if s == t {
		goto M
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	N = (aw - 48) & 255
	if 9 < uint32(N) {
		i = p
		goto c
	}
	h = h*10 + N
	t = t + 1
	goto L
p:
	H = 46131920
	I = 46117944
	an = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if an != 0 {
		e = I
		f = H
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 775
	*(*int32)(unsafe.Add(a, _consts[85])) = ao
	e = I
	f = H
	goto b
o:
	F = 46131904
	G = 46117928
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ak != 0 {
		e = G
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	al = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		*(*int32)(unsafe.Add(a, _consts[86])) = 775
		*(*int32)(unsafe.Add(a, _consts[87])) = al
		e = G
		f = F
		goto b
	}
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	ar = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 775
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	goto I
J:
	if x != 45 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((at-58)&255) < 246 {
		goto f
	}
	goto K
N:
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ax&4 != 0 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = P + (aB|u)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto h
	}
	v = R + P
	aC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == aC {
		goto Q
	}
R:
	Q = v + 12
	goto P
c:
	goto N
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if av == 45 {
		goto S
	}
	if h < 0 {
		i = p
		goto c
	}
T:
	i = 1
	goto c
S:
	if h-1 < 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0 - h
	goto T
U:
	if A == 0 {
		goto G
	}
	goto e
i:
	goto U
h:
	A = 0
	goto i
O:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ay) <= uint32(u) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = az + u<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aA != 0 {
		A = O
		goto i
	}
	goto h
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aD == 0 {
		A = v
		goto i
	}
	goto R
E:
	base.MemoryCopy(m, Y, aL, l3)
	goto F
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	l = Fn5044(m, l3, 1, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if l3 != 0 {
		goto V
	}
W:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+aa))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	if ab == 516 {
		goto k
	}
	ac = 0
	aT = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Fn13599(m, c+16, ab, aT, ac)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	if aV == 0 {
		goto k
	}
	w = ac
	goto g
V:
	base.MemoryCopy(m, aa, aQ, l3)
	goto W
v:
	m.StepsLeft = b - 1
	Fn881(m, l1, c+16, D)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto w
x:
	w = k
	goto g
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
	q = aZ
	goto z
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a1
	goto B
m:
	n = k
	goto d
C:
	m.StepsLeft = b - 1
	E = Fn5042(m, ae+1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	if E == 0 {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = a9 + 1
	if ag == 0 {
		goto l
	}
	base.MemoryCopy(m, E, q+16, ag)
	goto l
X:
	m.StepsLeft = b - 1
	a5 = Fn5039(m, 9059171)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if l4 != 0 {
		goto Y
	}
Z:
	r = 0
	if d == r {
		n = r
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		n = r
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af == 0 {
		ai = r
		goto D
	}
	n = r
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto Z
}
func Fn13900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, g, i, ab, ac, ad, ae, af, c, ag, ah, ai, z, aj, ak int32
	var al, s, A, t, am, an, ao, ap, u, aq, ar, as, at, au, av, aw int32
	var ax, ay, v, B, C, az, aA, l, aB, e, D, p, n, aC, aD, w int32
	var aE, E, F, q, r, G, x, aF, aG, H, I, aH, J, aI, y, K int32
	var L, aJ, N, j, o, aK, aL, aM, aN, aO, aP, aQ, O, aR, aS, P int32
	var Q, aT, aU, aV, aW, aX, h, R, S, T, aY, aZ, a0, U, V, a1 int32
	var W, X, Y, Z, a2, a3, a4, a5, k, a6, f, a7, a8, a9, ba, bb int32
	var bc int32
	var bd, be, bf, bg int64
	aa = m.G0
	d = aa - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if i != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	c = Fn13622(m, g, 44, d+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != 0 {
		f = c
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	z = Fn13705(m, l1, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		f = c
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = be
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	s = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	A = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if A != 0 {
		goto k
	}
l:
	S = l0 + 464
	T = c + 4
	bf = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bg
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c)+6)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aY
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 65535
	V = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (a0 + U) >> (uint(V) % 32)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (a1 + U) >> (uint(V) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X < W {
		goto m
	}
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a4 == 0 {
		k = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5 | 64
	k = 0
b:
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	f = k
f:
	if f != 0 {
		goto o
	}
g:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 32
	m.StepsLeft = b
	return bc
i:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	Fn13624(m, g, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	Fn13624(m, g, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	m.StepsLeft = b - 1
	Fn13624(m, g, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	t = d + 12
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	u = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, am, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	if u == 0 {
		goto p
	}
	v = u
q:
	if v&255 == 2 {
		goto r
	}
	R = v
s:
	if R != 0 {
		k = c
		goto b
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 132
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8891
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(s)+36))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	av = *(*int32)(unsafe.Add(a, uint32(s)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = ay
	goto q
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) < 7 {
		k = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if 3 < uint32(az) {
		k = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+2))
	if aA != B {
		k = c
		goto b
	}
	l = 0
	aB = m.G0
	e = aB - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(p) < uint32(n+101) {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+99)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+100)))
	w = aC + (n + 99 + aD<<8)
	if uint32(p) < uint32(w+36) {
		h = l
		goto c
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+18)))
	if uint32(aE) < 18 {
		h = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if E == 0 {
		h = l
		goto c
	}
	F = n + E
	q = F + 2
	if uint32(p) < uint32(q) {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if uint32(p) < uint32(q+r<<2) {
		goto d
	}
	if r == 0 {
		h = l
		goto c
	}
	G = 0
	m.StepsLeft = b - 1
	x = Fn13680(m, D, 16, G, r, G, e+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	I = H << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if J <= 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = aI
	K = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if aJ != 7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
h:
	if I != 0 {
		goto v
	}
	P = x
	Q = H
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aH
	m.StepsLeft = b - 1
	Fn23694(m, P, Q, 16, 8892)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aU != 0 {
		goto e
	}
	h = 0
c:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	R = h
	goto s
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn13624(m, D, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = aX
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	goto e
u:
	N = K - 1
	if N != 0 {
		y = y + 4
		K = N
		goto t
	}
	goto h
v:
	j = x
	o = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	aL = Fn13659(m, l0, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	m.StepsLeft = b - 1
	aO = Fn13659(m, l0, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = aO
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aQ
	O = o + 4
	if uint32(O) < uint32(q+I) {
		j = j + 16
		o = O
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = aS
	Q = aR
	goto w
m:
	Y = 32768
	Z = 16
	a2 = int32(uint32(X+Y) >> (uint(Z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(a2)
	a3 = int32(uint32(W+Y) >> (uint(Z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(a3)
	goto n
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	Fn13624(m, g, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	Fn13624(m, g, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	Fn13624(m, g, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn14368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a0, c, h, a1, O, a2, P, Q, a3, i, R, d, a4, a5, S int32
	var T, U, V, W, j, X, Y, Z, aa, ab, f, ac, p, ad, ae, w int32
	var af, ag, ah, x, y, ai, aj, ak, al, q, am, z, a6, a7, an, ao int32
	var A, B, ap, aq, a8, ar, as, a9, r, at, au, s, av, aw, C, ba int32
	var bb, ax, ay, D, E, az, aA, bc, aB, aC, bd, t, aD, aE, u, aF int32
	var aG, F, be, bf, aH, aI, G, H, aJ, aK, bg, aL, aM, bh, I, J int32
	var K, bi, bj, bk, bl, aN, aO, v, bm, aP, bn, bo, aQ, bp, bq, aR int32
	var L, N, aS, aT, br, k, l, bs, aU, bt, aV, bu, aW, bv, aX, aY int32
	var n, e, g, bw, bx, by, aZ int32
	o = 0
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	O = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1129333068, l1, c+4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	if O != 0 {
		g = o
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(P) < 12 {
		e = o
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn13704(m, l1, P, c+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if Q != 0 {
		g = o
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = c + 12
	m.StepsLeft = b - 1
	d = Fn13622(m, h, 20, R)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		g = d
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	T = 8
	U = S<<(uint(T)%32) | int32(uint32(S)>>(uint(T)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
	V = U & 65535
	if 1 < uint32(V) {
		e = d
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	j = 8
	X = W<<(uint(j)%32) | int32(uint32(W)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	Z = Y<<(uint(j)%32) | int32(uint32(Y)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+700)) = uint16(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	ab = aa<<(uint(j)%32) | int32(uint32(aa)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ab)
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Z & 65535
	p = ac << 1
	if uint32(f) < uint32(p+12) {
		e = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = 16711935
	w = base.I32_rotr(ad&ae, int32(8)) | base.I32_rotr(ad, int32(24))&ae
	if uint32(f) <= uint32(w) {
		e = d
		goto a
	}
	af = 65535
	ag = ab & af
	if base.B2i32(uint32(f-w) < uint32(ag<<2))|base.B2i32(uint32(ag) < uint32(X&af)) != 0 {
		e = d
		goto a
	}
	ah = i + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w + x
	if V != 1 {
		I = f
		J = x
		goto e
	}
	if uint32(f) < uint32(p+24) {
		e = d
		goto a
	}
	y = p + ah
	ai = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	al = 16711935
	q = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
	if q != 0 {
		goto g
	}
	r = f
	at = x
h:
	au = 16711935
	s = base.I32_rotr(aj, int32(24))&au | base.I32_rotr(aj&au, int32(8))
	if s != 0 {
		goto i
	}
	t = r
	aD = at
j:
	aE = 16711935
	u = base.I32_rotr(ai, int32(24))&aE | base.I32_rotr(ai&aE, int32(8))
	if u == 0 {
		I = t
		J = aD
		goto e
	}
	if uint32(t) <= uint32(u) {
		e = d
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+712)))
	if uint32(t-u) < uint32(aF<<1) {
		e = d
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	F = Fn13680(m, h, 2, aG, aF, aG, c+12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bf != 0 {
		g = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+712)))
	if aI != 0 {
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = F
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = bh
	J = aH
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = d
	K = 0
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+712)))
	m.StepsLeft = b - 1
	bj = Fn13627(m, h, 4, K, bi, K, c+12)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = bj
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl != 0 {
		g = d
		goto c
	}
	aN = 0
	aO = 6
	v = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if v == aN {
		n = aO
		goto d
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+700)))
	if uint32(bm) <= uint32(aN) {
		n = aO
		goto d
	}
	aP = 8
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aQ = bo + 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	aR = bp<<(uint(aP)%32) | bq
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+712)))
	if uint32(bn) < uint32(aR+L) {
		n = aP
		goto d
	}
	N = 0
	if L == N {
		n = N
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	aT = 2
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = aS
	l = br + aR<<(uint(aT)%32)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bs)
	aU = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+aU))))
	*(*uint8)(unsafe.Add(a, uint32(k+aU))) = uint8(bt)
	aV = 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l+aV))))
	*(*uint8)(unsafe.Add(a, uint32(k+aV))) = uint8(bu)
	aW = 3
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l+aW))))
	*(*uint8)(unsafe.Add(a, uint32(k+aW))) = uint8(bv)
	aX = 4
	aY = k + aX
	if uint32(aY) < uint32(aS+L<<(uint(aT)%32)) {
		k = aY
		l = l + aX
		goto l
	}
	n = N
d:
	if n == 0 {
		aZ = K
		goto m
	}
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	g = e
c:
	m.StepsLeft = b - 1
	Fn13706(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13624(m, h, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = by
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return aZ
b:
	m.StepsLeft = b
	return 0
g:
	if base.B2i32(uint32(f) <= uint32(q))|base.B2i32(uint32(f-q) < uint32(p)) != 0 {
		e = d
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	z = Fn13680(m, h, 2, am, ac, am, R)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 0 {
		g = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+700)))
	if ao != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = z
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = a9
	at = an
	goto h
n:
	A = z
	B = q + an
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aq = 8
	a8 = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a8)
	ar = 2
	as = A + ar
	if uint32(as) < uint32(z+ao<<1) {
		A = as
		B = B + ar
		goto p
	}
	goto o
i:
	if uint32(r) <= uint32(s) {
		e = d
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+700)))
	if uint32(r-s) < uint32(av<<1) {
		e = d
		goto a
	}
	aw = 0
	m.StepsLeft = b - 1
	C = Fn13680(m, h, 2, aw, av, aw, c+12)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		g = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+700)))
	if ay != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = C
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = bd
	aD = ax
	goto j
q:
	D = C
	E = s + ax
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aA = 8
	bc = az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bc)
	aB = 2
	aC = D + aB
	if uint32(aC) < uint32(C+ay<<1) {
		D = aC
		E = E + aB
		goto s
	}
	goto r
k:
	G = F
	H = u + aH
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aK = 8
	bg = aJ<<(uint(aK)%32) | int32(uint32(aJ)>>(uint(aK)%32))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bg)
	aL = 2
	aM = G + aL
	if uint32(aM) < uint32(F+aI<<1) {
		G = aM
		H = H + aL
		goto t
	}
	goto f
	goto f
}
func Fn14370(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, au, d, F, av, aw, G, ax, H, I, J, ay, f, b, az, aA int32
	var K, L, N, O, P, n, Q, e, R, S, o, aB, T, U, p, V int32
	var W, q, r, X, Y, s, t, k, Z, aa, l, aC, ab, ac, i, u int32
	var ad, ae, v, af, ag, ah, ai, aj, ak, w, x, al, aD, am, an, y int32
	var ao, ap, z, A, aE, aF, aG, aH, aq, aI, ar, aJ, B, aK, aL, as int32
	var aM, aN, g, C, at, aO, aP, aQ, aR, j, aS, aT, aU, D int32
	var E int64
	h = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if av == h {
		D = 3
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = c - 1
	G = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1129270354, l1, d+4)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if G != 0 {
		j = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(I) < 14 {
		j = h
		goto c
	}
	m.StepsLeft = c - 1
	J = Fn13704(m, l1, I, d+8)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	if J != 0 {
		j = h
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	b = Fn13622(m, F, 88, d+12)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA != 0 {
		j = b
		goto c
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	L = 8
	N = K<<(uint(L)%32) | int32(uint32(K)>>(uint(L)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(N)
	O = N & 65535
	if 1 < uint32(O) {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	n = 8
	Q = P<<(uint(n)%32) | int32(uint32(P)>>(uint(n)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(Q)
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = 16711935
	o = base.I32_rotr(R&S, n) | base.I32_rotr(R, int32(24))&S
	aB = base.I32_div_u_s(e-o, int32(6))
	if base.B2i32(uint32(e) <= uint32(o))|base.B2i32(uint32(aB) < uint32(Q&65535)) != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	p = 8
	V = U<<(uint(p)%32) | int32(uint32(U)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(V)
	W = 16711935
	q = base.I32_rotr(T, int32(24))&W | base.I32_rotr(T&W, p)
	if base.B2i32(uint32(e) <= uint32(q))|base.B2i32(uint32(int32(uint32(e-q)>>2)) < uint32(V&65535)) != 0 {
		goto a
	}
	if O != 1 {
		g = e
		goto d
	}
	if uint32(e) < 34 {
		goto a
	}
	r = e - 4
	X = *(*int32)(unsafe.Add(a, uint32(f)+14))
	Y = 16711935
	s = base.I32_rotr(X&Y, int32(8)) | base.I32_rotr(X, int32(24))&Y
	if uint32(r) <= uint32(s) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = t + s
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = 16711935
	l = base.I32_rotr(Z&aa, int32(8)) | base.I32_rotr(Z, int32(24))&aa
	aC = base.I32_div_u_s(r-s, int32(6))
	if uint32(aC) < uint32(l) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(f)+18))
	ac = 16711935
	i = base.I32_rotr(ab&ac, int32(8)) | base.I32_rotr(ab, int32(24))&ac
	if uint32(e) <= uint32(i) {
		goto a
	}
	if i != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ai = k + l*6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+22))
	ak = 16711935
	w = base.I32_rotr(aj&ak, int32(8)) | base.I32_rotr(aj, int32(24))&ak
	if uint32(e) <= uint32(w) {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	if w != 0 {
		goto i
	}
	al = x
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if aD&1 == 0 {
		g = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+26))
	an = 16711935
	y = base.I32_rotr(am&an, int32(8)) | base.I32_rotr(am, int32(24))&an
	if uint32(e) <= uint32(y) {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+30))
	ap = 16711935
	z = base.I32_rotr(ao&ap, int32(8)) | base.I32_rotr(ao, int32(24))&ap
	if uint32(e) <= uint32(z) {
		goto a
	}
	if z == 0 {
		g = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if aE == 0 {
		goto k
	}
f:
	aq = b + 40
	aI = *(*int32)(unsafe.Add(a, uint32(A)+52))
	m.StepsLeft = c - 1
	ar = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l0, z+H, aq)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		g = B
		goto d
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aK == 0 {
		g = B
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)+48))
	m.StepsLeft = c - 1
	as = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y+H, b+68, aq, B)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if as != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aN
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C + o
	D = 0
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return D
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn13706(m, l1, d+8)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn13624(m, F, j)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = aU
	goto e
a:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	aO = *(*int32)(unsafe.Add(a, uint32(at)+64))
	m.StepsLeft = c - 1
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, b+68)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+60))
	m.StepsLeft = c - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l0, b+40)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8
	j = b
	goto c
g:
	if uint32(r) <= uint32(i) {
		goto a
	}
	u = i + t
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = 16711935
	v = base.I32_rotr(ad&ae, int32(8)) | base.I32_rotr(ad, int32(24))&ae
	if uint32(int32(uint32(e-i)>>2)) < uint32(v) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	af = k + l*6
	ag = u + v<<2
	if uint32(af) < uint32(ag) {
		goto l
	}
	ah = ag
m:
	ai = ah
	goto h
l:
	ah = af
	goto m
i:
	al = w + t
	goto j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = c - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, be, b, o, n, aa, bf, p, bg, ab, ac, t, bh, ad, f, ae int32
	var bi, bj, bk, bl, bm, bn, bo, g, af, ag, ah, k, ai, aj, ak, al int32
	var am, an, ao, ap, aq, bp, ar, O, P, Q, R, l, as, S, at, bq int32
	var u, h, au, br, bs, bt, bu, q, T, av, aw, U, i, V, bv, bw int32
	var bx, by, r, W, ax, ay, az, j, X, bz, bA, bB, bC, s, Y, aA int32
	var bD, Z, aB, bE, bF, bG, bH, aC, d int32
	var aD, aE, v, w, x, aF, aG, aH, aI, aJ, aK, bI, aL, y, z, A int64
	var aM, bJ, aN, bK, aO, bL, aP, aQ, bM, aR, B, C, D, aS, bN, aT int64
	var bO, aU, bP, aV, aW, bQ, aX, E, F, G, aY, bR, aZ, bS, a0, bT int64
	var a1, a2, bU, a3, H, I, J, a4, bV, a5, bW, a6, bX, a7, a8, bY int64
	var a9, K, L, N, ba, bZ, bb, b0, bc, b1, bd, b2, b3, b4, b5 int64
	c = 0
	be = m.G0
	b = be - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	if o == c {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if n == 0 {
		d = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+84))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = aa + bf
	if uint32(p-5) < uint32(n) {
		d = c
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bg != 1 {
		d = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+1))
	ac = 16711935
	t = base.I32_rotr(ab&ac, int32(8)) | base.I32_rotr(ab, int32(24))&ac
	bh = base.I32_div_u_s(aa, int32(7))
	if uint32(bh) < uint32(t) {
		d = c
		goto a
	}
	ad = n + 5
	if base.B2i32(t == 0)|base.B2i32(uint32(p+t*-7) < uint32(ad)) != 0 {
		d = c
		goto a
	}
	f = ad
	ae = t
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(l1) < uint32(bi|bj<<8) {
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if uint32(bk|bl<<8) < uint32(l1) {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	g = bm + (n + bn<<16 + bo<<8)
	if uint32(p-1) < uint32(g) {
		d = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(2 < uint32(af))|base.B2i32(uint32(p-8) < uint32(g+1)) != 0 {
		d = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(ag)+20)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(g)+7)))
	k = 8
	aE = aD * base.I64_extend16_s(base.I64_extend_i32_u(ah<<(uint(k)%32)|int32(uint32(ah)>>(uint(k)%32))))
	v = 63
	w = 32768
	x = 16
	ai = base.I32_wrap_i64(int64(uint64(aE+aE>>(uint(v)%64)+w) >> (uint(x) % 64)))
	aF = int64(*(*int32)(unsafe.Add(a, uint32(ag)+16)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+5)))
	aG = aF * base.I64_extend16_s(base.I64_extend_i32_u(aj<<(uint(k)%32)|int32(uint32(aj)>>(uint(k)%32))))
	ak = base.I32_wrap_i64(int64(uint64(aG+aG>>(uint(v)%64)+w) >> (uint(x) % 64)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g)+3)))
	aH = base.I64_extend16_s(base.I64_extend_i32_u(al<<(uint(k)%32)|int32(uint32(al)>>(uint(k)%32)))) * aD
	am = base.I32_wrap_i64(int64(uint64(aH+aH>>(uint(v)%64)+w) >> (uint(x) % 64)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	aI = aF * base.I64_extend16_s(base.I64_extend_i32_u(an<<(uint(k)%32)|int32(uint32(an)>>(uint(k)%32))))
	ao = base.I32_wrap_i64(int64(uint64(aI+aI>>(uint(v)%64)+w) >> (uint(x) % 64)))
	if af == 2 {
		goto d
	}
	O = ai
	P = ak
	Q = am
	R = ao
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	as = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if as&1 != 0 {
		goto f
	}
	u = as
	h = l
g:
	au = u & 2
	if au != 0 {
		goto h
	}
i:
	if u&1 != 0 {
		goto j
	}
	U = u
	i = h
	V = au
k:
	if V != 0 {
		goto l
	}
m:
	if U&1 != 0 {
		goto n
	}
	az = U
	j = i
	X = V
o:
	if X != 0 {
		goto p
	}
q:
	if az&1 != 0 {
		goto r
	}
	Z = j
	aB = X
s:
	if aB != 0 {
		goto t
	}
u:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = b5
	d = 1
a:
	m.G0 = b + 32
	m.StepsLeft = e
	return d
v:
	d = c
	goto a
b:
	aC = ae - 1
	if aC != 0 {
		f = f + 7
		ae = aC
		goto c
	}
	goto v
d:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	if uint32(p-4) < uint32(g+9) {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+9))
	aq = 16711935
	m.StepsLeft = e - 1
	Fn14376(m, l0, o, base.I32_rotr(ap&aq, int32(8))|base.I32_rotr(ap, int32(24))&aq, 4, b)
	a = m.M
	e = m.StepsLeft
	bp = m.ExcPending
	if bp == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		aK = int64(*(*int32)(unsafe.Add(a, uint32(ar)+20)))
		bI = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
		aL = aK * bI
		y = 63
		z = 32768
		A = 16
		aM = int64(*(*int32)(unsafe.Add(a, uint32(ar)+16)))
		bJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
		aN = aM * bJ
		bK = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
		aO = aK * bK
		bL = int64(*(*int32)(unsafe.Add(a, uint32(b))))
		aP = aM * bL
		O = base.I32_wrap_i64(int64(uint64(aL+aL>>(uint(y)%64)+z)>>(uint(A)%64))) + ai
		P = base.I32_wrap_i64(int64(uint64(aN+aN>>(uint(y)%64)+z)>>(uint(A)%64))) + ak
		Q = base.I32_wrap_i64(int64(uint64(aO+aO>>(uint(y)%64)+z)>>(uint(A)%64))) + am
		R = base.I32_wrap_i64(int64(uint64(aP+aP>>(uint(y)%64)+z)>>(uint(A)%64))) + ao
		goto e
	}
	m.StepsLeft = e
	return 0
f:
	S = 0
	if base.B2i32(b == S)|base.B2i32(l == S) == S {
		goto w
	}
x:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bq = *(*int32)(unsafe.Add(a, uint32(at)+24))
	u = bq
	h = at
	goto g
w:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	bM = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	aR = aQ * bM
	B = 63
	C = 32768
	D = 16
	aS = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	bN = int64(*(*int32)(unsafe.Add(a, uint32(l)+8)))
	aT = aS * bN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.I32_wrap_i64(int64(uint64(aR+aR>>(uint(B)%64)+C)>>(uint(D)%64))) + base.I32_wrap_i64(int64(uint64(aT+aT>>(uint(B)%64)+C)>>(uint(D)%64)))
	bO = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	aU = aQ * bO
	bP = int64(*(*int32)(unsafe.Add(a, uint32(l))))
	aV = aS * bP
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_wrap_i64(int64(uint64(aU+aU>>(uint(B)%64)+C)>>(uint(D)%64))) + base.I32_wrap_i64(int64(uint64(aV+aV>>(uint(B)%64)+C)>>(uint(D)%64)))
	goto x
h:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = br + bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + bu
	goto i
j:
	q = b | 8
	T = 0
	if base.B2i32(q == T)|base.B2i32(h == T) == T {
		goto y
	}
z:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	U = aw
	i = av
	V = aw & 2
	goto k
y:
	aW = int64(*(*int32)(unsafe.Add(a, uint32(q)+4)))
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	aX = aW * bQ
	E = 63
	F = 32768
	G = 16
	aY = int64(*(*int32)(unsafe.Add(a, uint32(q))))
	bR = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	aZ = aY * bR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = base.I32_wrap_i64(int64(uint64(aX+aX>>(uint(E)%64)+F)>>(uint(G)%64))) + base.I32_wrap_i64(int64(uint64(aZ+aZ>>(uint(E)%64)+F)>>(uint(G)%64)))
	bS = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	a0 = aW * bS
	bT = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	a1 = aY * bT
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(E)%64)+F)>>(uint(G)%64))) + base.I32_wrap_i64(int64(uint64(a1+a1>>(uint(E)%64)+F)>>(uint(G)%64)))
	goto z
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv + bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + by
	goto m
n:
	r = b + 16
	W = 0
	if base.B2i32(r == W)|base.B2i32(i == W) == W {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	az = ay
	j = ax
	X = ay & 2
	goto o
A:
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	bU = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	a3 = a2 * bU
	H = 63
	I = 32768
	J = 16
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(r))))
	bV = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	a5 = a4 * bV
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = base.I32_wrap_i64(int64(uint64(a3+a3>>(uint(H)%64)+I)>>(uint(J)%64))) + base.I32_wrap_i64(int64(uint64(a5+a5>>(uint(H)%64)+I)>>(uint(J)%64)))
	bW = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	a6 = a2 * bW
	bX = int64(*(*int32)(unsafe.Add(a, uint32(i))))
	a7 = a4 * bX
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(int64(uint64(a6+a6>>(uint(H)%64)+I)>>(uint(J)%64))) + base.I32_wrap_i64(int64(uint64(a7+a7>>(uint(H)%64)+I)>>(uint(J)%64)))
	goto B
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz + bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + bC
	goto q
r:
	s = b + 24
	Y = 0
	if base.B2i32(s == Y)|base.B2i32(j == Y) == Y {
		goto C
	}
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	Z = aA
	aB = bD & 2
	goto s
C:
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(s)+4)))
	bY = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	a9 = a8 * bY
	K = 63
	L = 32768
	N = 16
	ba = int64(*(*int32)(unsafe.Add(a, uint32(s))))
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	bb = ba * bZ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = base.I32_wrap_i64(int64(uint64(a9+a9>>(uint(K)%64)+L)>>(uint(N)%64))) + base.I32_wrap_i64(int64(uint64(bb+bb>>(uint(K)%64)+L)>>(uint(N)%64)))
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	bc = a8 * b0
	b1 = int64(*(*int32)(unsafe.Add(a, uint32(j))))
	bd = ba * b1
	*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_wrap_i64(int64(uint64(bc+bc>>(uint(K)%64)+L)>>(uint(N)%64))) + base.I32_wrap_i64(int64(uint64(bd+bd>>(uint(K)%64)+L)>>(uint(N)%64)))
	goto D
t:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE + bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + bH
	goto u
}
func Fn14773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, s, g, t, B, ad, ae, C, h, D, E, i, j, k, l, u int32
	var F, af, ag, n, ah, ai, G, H, v, o, I, J, aj, c, ak, al int32
	var K, L, N, f, p, w, q, O, P, am, Q, x, an, ao, ap, aq int32
	var ar, r, y, as, at, au, R, e, av, z, S, aw, ax, T, U, V int32
	var W, ay, az, aA, X, A, Y, aB, Z, aa, aC, ab, aD, d int32
	_ = ad
	ac = m.G0
	s = ac - 272
	m.G0 = s
	if l2 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != 0 {
		goto f
	}
	G = l1 + 65572
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	v = l1 + 32804
	if uint32(H) <= uint32(v) {
		goto g
	}
	ab = H - 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = ab
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = aD
a:
	m.G0 = s + 272
	m.StepsLeft = b
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l3
	g = 1
	t = g << (uint(l3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3 + g
	B = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = B << (uint(l3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(t) + int64(g))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(int64(t) + int64(B))
	m.StepsLeft = b - 1
	ad = Fn14776(m, l0, l1+65576, 0, g, l4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = 4096
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h <= C {
		goto h
	}
	D = h
i:
	E = 0
	if E < h {
		goto j
	}
	i = E
k:
	j = 0
	k = l1 + 16420
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k-16384))) = 0
	j = j + 1
	k = k + 4
	goto l
b:
	m.StepsLeft = b
	return 0
h:
	D = C
	goto i
j:
	i = h
	goto k
m:
	l = i<<2 + l1 + 16420
	u = D - i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = l1 + 32804
		d = 0
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l-16384))) = F
	l = l + 4
	u = u - 1
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn14776(m, l0, l1+65576, ag, 0, l4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n == ai {
		goto o
	}
	d = n
	goto a
g:
	o = l1 + 16420
	I = l1 + 36
	J = l1 + 65576
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn14776(m, l0, J, aj, 0, l4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if c < 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if al == c {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ao == c {
		goto s
	}
	r = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if y == G {
		d = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as <= c {
		goto t
	}
	R = c
u:
	e = R
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if av <= e {
		goto w
	}
	if 4095 < e {
		d = r
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = U + 4
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 4095 < V {
		goto c
	}
	W = V << 2
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(I+W))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(W+o))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = X
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(X < A)|base.B2i32(4095 < A) != 0 {
		goto c
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = A << (uint(Y) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB + Y
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if uint32(Z) <= uint32(v) {
		goto p
	}
	aa = Z - 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = aC
	goto a
q:
	d = c
	goto a
r:
	K = 4096
	L = K - c
	if uint32(L) <= uint32(K) {
		goto x
	}
	N = 0
y:
	f = 0
	p = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == c {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p-16384))) = 0
	f = f + 1
	p = p + 4
	goto z
x:
	N = L
	goto y
A:
	w = c
	q = l1 + c<<2 + 16420
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != N+f {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = v
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c << (uint(P) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = am + P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	m.StepsLeft = b - 1
	x = Fn14776(m, l0, J, Q, 0, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = x
	d = x
	goto a
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	*(*int32)(unsafe.Add(a, uint32(q-16384))) = O
	w = w + 1
	q = q + 4
	goto B
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap == 0 {
		goto d
	}
D:
	d = -2
	goto a
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aq = Fn14772(m, l0, s, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if 0 < aq {
		goto d
	}
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = y + 4
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = au
	goto u
w:
	if 4095 < e {
		d = r
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if z == G {
		d = r
		goto a
	}
	S = e << 2
	aw = *(*int32)(unsafe.Add(a, uint32(o+S)))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = z + 4
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(S+I)))
	e = ax
	goto v
}
func Fn14903(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, av, c, aw, U, ax, x, n, ay, az, y, aA, V, W, G, H int32
	var X, Y, aB, aC, Z, z, aa, A, ab, aD, I, ac, J, aE, aF, ad int32
	var aG, aH, aI, K, aJ, aK, ae, aL, aM, L, af, aN, aO, aP, aQ, N int32
	var aR, aS, ag, aT, aU, O, aV, ah, ai, aW, aX, h, i, j, k, l int32
	var aY, aZ, d, o, s, p, t, a0, e, q, g, r, u, v, w, aj int32
	var B, ak, al, P, am, C, an, Q, R, ao, D, ap, S, aq, E, T int32
	var ar, F, as, at, au int32
	f = 0
	av = m.G0
	c = av - 32
	m.G0 = c
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aw != 6 {
		goto k
	}
	x = l0 + 48
	n = *(*int32)(unsafe.Add(b, _consts[92]))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ay == 8 {
		goto l
	}
	I = n
m:
	ac = 1
	if I != 0 {
		goto n
	}
	h = 18
	i = f
	j = ac
	k = x
	l = 9
a:
	m.StepsLeft = a - 1
	Fn691(m, l, j, i, h, k)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = *(*int32)(unsafe.Add(b, uint32(c)+24))
	t = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(b, uint32(x)))
	e = *(*int32)(unsafe.Add(b, uint32(a0-40)))
	q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[93])))
	if base.B2i32(o != s)|base.B2i32(p != t)|base.B2i32(q != 1) == 0 {
		goto p
	}
	if s < o {
		goto q
	}
	g = o
r:
	if o < s {
		goto s
	}
	r = o
t:
	if t < p {
		goto u
	}
	u = p
v:
	if p < t {
		goto w
	}
	v = p
x:
	if 2 <= q {
		goto y
	}
	if base.B2i32(o != s)&base.B2i32(p != t) == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn14495(m, e, g, u, r, u, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn14495(m, e, g, v, r, v, d)
	b = m.M
	a = m.StepsLeft
	as = 1
	at = u + as
	au = v - as
	m.StepsLeft = a - 1
	Fn14495(m, e, g, at, g, au, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn14495(m, e, r, at, r, au, d)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto o
A:
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = aZ
	goto f
k:
	U = 6
	m.StepsLeft = a - 1
	Fn690(m, U, U)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		h = 0
		i = f
		j = f
		k = f
		l = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	K = l0 + 80
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aJ == 4 {
		goto B
	}
	ae = 3
	m.StepsLeft = a - 1
	aL = Fn715(m, K, c+24, ae)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto h
	}
	h = 0
	i = f
	j = ae
	k = K
	l = 9
	goto a
n:
	aI = *(*int32)(unsafe.Add(b, uint32(I)+4))
	h = 0
	i = aI + 16
	j = ac
	k = x
	l = 3
	goto a
d:
	J = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aE == 4 {
		goto C
	}
	ad = 2
	m.StepsLeft = a - 1
	aG = Fn715(m, J, c+28, ad)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto g
	}
	h = 0
	i = f
	j = ad
	k = J
	l = 9
	goto a
l:
	if n == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(az)+16))
	if y == n {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	if aA&1 != 0 {
		goto D
	}
	Z = y
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	aa = base.B2i32(z == n)
	if z == n {
		A = aa
		goto e
	}
	if z != 0 {
		Z = z
		goto E
	}
	A = aa
e:
	ab = A
F:
	if ab != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, _consts[92]))
	I = aD
	goto m
D:
	V = *(*int32)(unsafe.Add(b, uint32(y)+272))
	if V == 0 {
		goto G
	}
	W = V + 1
	G = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = W - 1
	X = 0
	Y = base.B2i32(H != X)
	if H == X {
		A = Y
		goto e
	}
	aB = *(*int32)(unsafe.Add(b, uint32(y)+288))
	aC = *(*int32)(unsafe.Add(b, uint32(aB+G)))
	if aC != n {
		W = H
		G = G + 4
		goto H
	}
	A = Y
	goto e
G:
	ab = 0
	goto F
C:
	aF = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = aF
	goto g
h:
	L = l0 + 96
	af = 4
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aN == af {
		goto I
	}
	m.StepsLeft = a - 1
	aP = Fn715(m, L, c+20, 4)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto i
	}
	h = 0
	i = f
	j = af
	k = L
	l = 9
	goto a
B:
	aK = *(*int32)(unsafe.Add(b, uint32(K)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = aK
	goto h
i:
	N = l0 + 112
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if aR == 4 {
		goto J
	}
	ag = 5
	m.StepsLeft = a - 1
	aT = Fn715(m, N, c+16, ag)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		goto j
	}
	h = 0
	i = f
	j = ag
	k = N
	l = 9
	goto a
I:
	aO = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aO
	goto i
j:
	O = l0 + 128
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if aV == 4 {
		goto K
	}
	ai = 6
	m.StepsLeft = a - 1
	aW = Fn715(m, O, c+12, ai)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto A
	}
	h = 0
	i = f
	j = ai
	k = O
	l = 9
	goto a
J:
	aS = *(*int32)(unsafe.Add(b, uint32(N)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aS
	goto j
K:
	ah = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ah
	d = ah
	goto f
p:
	m.StepsLeft = a - 1
	Fn14489(m, e, o, p, d)
	b = m.M
	a = m.StepsLeft
	goto c
q:
	g = s
	goto r
s:
	r = s
	goto t
u:
	u = t
	goto v
w:
	v = t
	goto x
y:
	w = int32(uint32(q) >> 1)
	aj = g - w
	B = r + w
	ak = u - w
	al = ak + q
	P = al
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ak < P {
		goto M
	}
	an = w + v
	Q = an - q
	R = Q
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R < an {
		goto O
	}
	ap = al - 1
	S = ap
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S < Q {
		goto Q
	}
	T = ap
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q <= T {
		goto c
	}
	ar = T + 1
	F = B - q
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= F-1 {
		T = ar
		goto R
	}
	m.StepsLeft = a - 1
	Fn14489(m, e, F, ar, d)
	b = m.M
	a = m.StepsLeft
	F = F + 1
	goto S
M:
	am = P - 1
	C = aj
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= C-1 {
		P = am
		goto L
	}
	m.StepsLeft = a - 1
	Fn14489(m, e, C, am, d)
	b = m.M
	a = m.StepsLeft
	C = C + 1
	goto T
O:
	ao = R + 1
	D = g - w
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= D-1 {
		R = ao
		goto N
	}
	m.StepsLeft = a - 1
	Fn14489(m, e, D, ao, d)
	b = m.M
	a = m.StepsLeft
	D = D + 1
	goto U
Q:
	aq = S + 1
	E = g - w
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj+q <= E-1 {
		S = aq
		goto P
	}
	m.StepsLeft = a - 1
	Fn14489(m, e, E, aq, d)
	b = m.M
	a = m.StepsLeft
	E = E + 1
	goto V
z:
	m.StepsLeft = a - 1
	Fn14495(m, e, g, u, r, v, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn16491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bC, P, bD, k, d, Q, bE, bF, bG, i, an, ao, bH, ap, aq int32
	var bI, ar, as, at, l, au, bJ, bK, z, R, n, r, A, S, av, bL int32
	var aw, ax, bM, ay, T, bN, az, aA, aB, aC, aD, aE, B, bO, aF, e int32
	var aG, bP, aH, U, aI, bQ, V, aJ, bR, bS, aK, bT, aL, C, aM, aN int32
	var W, aO, bU, bV, D, X, o, s, E, Y, aP, bW, aQ, aR, bX, aS int32
	var Z, bY, aT, aU, aV, aW, aX, aY, F, bZ, aZ, f, a0, b0, a1, aa int32
	var c, a2, b1, a3, ab, b2, a4, ac, b3, a5, G, a6, v, a7, a8, a9 int32
	var b4, ad, b5, ba, ae, H, bb, b6, bc, g, L, b7, w, x, p, bd int32
	var be, bf, b8, bg, b9, I, af, q, t, J, ag, bh, ca, bi, bj, cb int32
	var bk, ah, cc, bl, bm, bn, bo, bp, bq, K, cd, br, h, bs, ce, bt int32
	var ai, cf, N, cg, ch, ci, bu, bv, cj, ck, bw, cl, cm, cn, co, y int32
	var O, cp, aj, ak, cq, bx, cr, al, u, by, cs, ct, cu, cv, bz, cw int32
	var bA, bB, am, cx, cy int32
	j = l0 + 380
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch bC {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
u:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bB
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return 192
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = am
	m.StepsLeft = b - 1
	cx = Fn16493(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto x
	}
	if cx != 0 {
		goto j
	}
	goto w
r:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bz
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if bz != cw {
		goto y
	}
	bA = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bA
	goto j
e:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct+u>>5<<1))))
	cv = *(*int32)(unsafe.Add(a, uint32(cs+cu<<4+u&31<<2)))
	m.StepsLeft = b
	return cv
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if aj < 0 {
		goto A
	}
	ak = aj >> 5
B:
	if O == ak {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	if uint32(O) < uint32(ak) {
		goto C
	}
	al = 65535
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	u = al
	goto e
f:
	m.StepsLeft = b
	return y
s:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if cm == cn {
		goto v
	}
	m.StepsLeft = b - 1
	co = Fn16481(m, l0, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = co
	goto f
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if P == bD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = P + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k+P))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = base.I32_extend8_s(d)
	if 0 <= Q {
		goto F
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if Q&-16 == -32 {
		goto G
	}
	if 29 < uint32((Q+62)&255) {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI == i {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+k))))
	V = (bQ ^ -128) & 255
	if 63 < uint32(V) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = 1
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+d<<(uint(aK)%32))+3776)))
	aL = 2
	C = *(*int32)(unsafe.Add(a, uint32(bR+bT<<(uint(aL)%32)+V<<(uint(aL)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d<<6&1984 | V
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aN = aM + aK
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aN
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W < 192 {
		y = C
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W)>>5))+uint32(_consts[94]))))
	if aO == 0 {
		y = C
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[95])))
	if int32(uint32(bU)>>(uint(W)%32))&1 == 0 {
		y = C
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aN == bV {
		y = C
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+X))))
	if base.B2i32(uint32(o) < 204)|base.B2i32(o != 234)&base.B2i32(uint32((o+28)&255) < 10) != 0 {
		goto H
	}
	s = 65533
	E = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if E == Y {
		f = s
		goto b
	}
	if 224 <= uint32(o) {
		goto I
	}
	aY = E
	F = o & 31
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+D))))
	aZ = bZ ^ -128
	if 63 < uint32(aZ&255) {
		f = s
		goto b
	}
	if 1023 < uint32(F) {
		goto K
	}
	if uint32(F) < 12 {
		goto L
	}
	f = aZ&255 | F<<6
b:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[96]))))
	if a0 == 0 {
		goto M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[97])))
	a1 = int32(uint32(b0)>>(uint(f)%32)) & 1
N:
	aa = a1
m:
	if aa == 0 {
		y = C
		goto f
	}
	am = aM - 1
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return 192
F:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+d<<2)))
	m.StepsLeft = b
	return bG
g:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(i == c)|base.B2i32(244 < d) != 0 {
		g = c
		goto a
	}
	if 240 <= d {
		goto O
	}
	if 224 <= d {
		goto P
	}
	if d < 194 {
		g = c
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	bc = (b6 ^ -128) & 255
	if 63 < uint32(bc) {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 1
	p = d<<6 + bc - 12288
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p == 65533 {
		goto Q
	}
	bd = int32(uint32(p) >> 10)
	be = (bd + 55232) & 65535
	if uint32(be) < 192 {
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>5))+uint32(_consts[94]))))
	if bf == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[95])))
	if int32(uint32(b8)>>(uint(bd)%32))&1 == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if bg == b9 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I+af))))
	if base.B2i32(uint32(q) < 204)|base.B2i32(q != 234)&base.B2i32(uint32((q+28)&255) < 10) != 0 {
		goto R
	}
	t = 65533
	J = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if J == ag {
		h = t
		goto c
	}
	if 224 <= uint32(q) {
		goto S
	}
	bq = J
	K = q & 31
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bq+I))))
	br = cd ^ -128
	if 63 < uint32(br&255) {
		h = t
		goto c
	}
	if 1023 < uint32(K) {
		goto U
	}
	if uint32(K) < 12 {
		goto V
	}
	h = br&255 | K<<6
c:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>5))+uint32(_consts[96]))))
	if bs == 0 {
		goto W
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[97])))
	bt = int32(uint32(ce)>>(uint(h)%32)) & 1
X:
	ai = bt
o:
	if ai == 0 {
		goto i
	}
	am = bg - 4
	goto k
G:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(i <= an+1)&base.B2i32(0 <= i) != 0 {
		goto g
	}
	ao = d & 15
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[98]))))
	ap = an + k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if int32(uint32(bH)>>(uint(int32(uint32(aq)>>5))%32))&1 == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	ar = (bI ^ -128) & 255
	if 63 < uint32(ar) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq<<6&4032 | ao<<12 | ar
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = as + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < 192 {
		u = l
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[94]))))
	if au == 0 {
		u = l
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[95])))
	if int32(uint32(bJ)>>(uint(l)%32))&1 == 0 {
		u = l
		goto e
	}
	if l&2096897 != 3841 {
		goto Y
	}
Z:
	am = as - 1
	goto k
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if at == bK {
		u = l
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(z+R))))
	if base.B2i32(uint32(n) < 204)|base.B2i32(n != 234)&base.B2i32(uint32((n+28)&255) < 10) != 0 {
		goto aa
	}
	r = 65533
	A = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if A == S {
		e = r
		goto d
	}
	if 224 <= uint32(n) {
		goto ab
	}
	aE = A
	B = n & 31
ac:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aE+z))))
	aF = bO ^ -128
	if 63 < uint32(aF&255) {
		e = r
		goto d
	}
	if 1023 < uint32(B) {
		goto ad
	}
	if uint32(B) < 12 {
		goto ae
	}
	e = aF&255 | B<<6
d:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[96]))))
	if aG == 0 {
		goto af
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[97])))
	aH = int32(uint32(bP)>>(uint(e)%32)) & 1
ag:
	U = aH
p:
	if U == 0 {
		u = l
		goto e
	}
	goto Z
aa:
	aH = 0
	goto ag
ab:
	if uint32(n) <= 239 {
		goto ah
	}
	if 244 < uint32(n) {
		e = r
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ax)>>4))+uint32(_consts[99]))))
	ay = n - 240
	if int32(uint32(bM)>>(uint(ay)%32))&1 == 0 {
		e = r
		goto d
	}
	T = R + 2
	if T == S {
		e = r
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(T+z))))
	az = bN ^ -128
	if 63 < uint32(az&255) {
		e = r
		goto d
	}
	aA = ax&63 | ay<<6
	aB = az
	aC = T
ai:
	aD = aC + 1
	if aD == S {
		e = r
		goto d
	}
	aE = aD
	B = aB&255 | aA<<6
	goto ac
ah:
	av = n & 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[98]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	if int32(uint32(bL)>>(uint(int32(uint32(aw)>>5))%32))&1 == 0 {
		e = r
		goto d
	}
	aA = av
	aB = aw & 63
	aC = A
	goto ai
ad:
	e = int32(uint32(B)>>4) + 55232
	goto d
ae:
	U = 0
	goto p
af:
	U = 0
	goto p
H:
	a1 = 0
	goto N
I:
	if uint32(o) <= 239 {
		goto aj
	}
	if 244 < uint32(o) {
		f = s
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aR)>>4))+uint32(_consts[99]))))
	aS = o - 240
	if int32(uint32(bX)>>(uint(aS)%32))&1 == 0 {
		f = s
		goto b
	}
	Z = X + 2
	if Z == Y {
		f = s
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Z+D))))
	aT = bY ^ -128
	if 63 < uint32(aT&255) {
		f = s
		goto b
	}
	aU = aR&63 | aS<<6
	aV = aT
	aW = Z
ak:
	aX = aW + 1
	if aX == Y {
		f = s
		goto b
	}
	aY = aX
	F = aV&255 | aU<<6
	goto J
aj:
	aP = o & 15
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[98]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	if int32(uint32(bW)>>(uint(int32(uint32(aQ)>>5))%32))&1 == 0 {
		f = s
		goto b
	}
	aU = aP
	aV = aQ & 63
	aW = E
	goto ak
K:
	f = int32(uint32(F)>>4) + 55232
	goto b
L:
	aa = 0
	goto m
M:
	aa = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	p = w
	goto n
al:
	w = 65533
	x = g
	goto h
l:
	b7 = *(*int32)(unsafe.Add(a, uint32((L-c)<<2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	p = b7
	goto n
a:
	goto al
O:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>4))+uint32(_consts[101]))))
	a3 = d & 7
	if int32(uint32(b1)>>(uint(a3)%32))&1 == 0 {
		g = c
		goto a
	}
	ab = c + 1
	if i == ab {
		goto am
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+ab))))
	a4 = b2 ^ 128
	if 63 < uint32(a4) {
		g = ab
		goto a
	}
	ac = c + 2
	if i == ac {
		g = i
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+k))))
	a5 = (b3 ^ -128) & 255
	if 63 < uint32(a5) {
		g = ac
		goto a
	}
	G = c + 3
	a6 = a2<<12&258048 | a3<<18
	v = a6 | (a4<<6 | a5)
	if base.B2i32(uint32(v) < 64976)|1 != 0 {
		w = v
		x = G
		goto h
	}
	if uint32(v) < 65008 {
		L = G
		goto l
	}
	a7 = 65534
	if v&a7 != a7 {
		w = v
		x = G
		goto h
	}
	if uint32(a6) < 1114112 {
		L = G
		goto l
	}
	w = v
	x = G
	goto h
am:
	g = i
	goto a
P:
	a8 = d & 15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[98]))))
	if int32(uint32(b4)>>(uint(int32(uint32(a9)>>5))%32))&1 == 0 {
		g = c
		goto a
	}
	ad = c + 1
	if i == ad {
		g = i
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+k))))
	ba = (b5 ^ -128) & 255
	if 63 < uint32(ba) {
		g = ad
		goto a
	}
	ae = c + 2
	H = a9<<6&4032 | a8<<12 | ba
	if base.B2i32(uint32(H) < 64976)|1 != 0 {
		w = H
		x = ae
		goto h
	}
	bb = 65534
	if base.B2i32(H&bb == bb)|base.B2i32(uint32(H) < 65008) != 0 {
		L = ae
		goto l
	}
	w = H
	x = ae
	goto h
Q:
	m.StepsLeft = b
	return -195323
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if ch <= p {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(bu+p>>11<<(uint(bv)%32))+uint32(_consts[102]))))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bu+int32(uint32(p)>>4)&126+cj<<(uint(bv)%32)))))
	bw = p&31 + ck<<2
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(cg+bw<<2)))
	m.StepsLeft = b
	return cl
R:
	bt = 0
	goto X
S:
	if uint32(q) <= 239 {
		goto ap
	}
	if 244 < uint32(q) {
		h = t
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bj)>>4))+uint32(_consts[99]))))
	bk = q - 240
	if int32(uint32(cb)>>(uint(bk)%32))&1 == 0 {
		h = t
		goto c
	}
	ah = af + 2
	if ah == ag {
		h = t
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+I))))
	bl = cc ^ -128
	if 63 < uint32(bl&255) {
		h = t
		goto c
	}
	bm = bj&63 | bk<<6
	bn = bl
	bo = ah
aq:
	bp = bo + 1
	if bp == ag {
		h = t
		goto c
	}
	bq = bp
	K = bn&255 | bm<<6
	goto T
ap:
	bh = q & 15
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[98]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	if int32(uint32(ca)>>(uint(int32(uint32(bi)>>5))%32))&1 == 0 {
		h = t
		goto c
	}
	bm = bh
	bn = bi & 63
	bo = J
	goto aq
U:
	h = int32(uint32(K)>>4) + 55232
	goto c
V:
	ai = 0
	goto o
W:
	ai = 0
	goto o
an:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+36))
	bw = ci
	goto ao
A:
	ak = cp
	goto B
C:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if aj&2 != 0 {
		goto ar
	}
	bx = cq
as:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+bx))))
	al = cr
	goto D
ar:
	bx = l0 + 410
	goto as
y:
	bA = 2
	goto z
x:
	m.StepsLeft = b
	return 0
}
func Fn16656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, f, c, Y, Z, aa, ab, x, ac, ad, ae, t, i, af, y, ag int32
	var z, ah, ai, aj, d, ak, e, al, j, am, an, o, g, A, u, ao int32
	var ap, aq, B, C, p, D, E, F, ar, as, at, au, av, aw, ax, ay int32
	var az, G, aA, aB, H, aC, aD, q, I, aE, aF, aG, aH, J, K, L int32
	var aI, aJ, aK, aL, aM, aN, v, N, aO, aP, aQ, O, aR, k, aS, aT int32
	var r, h, P, w, aU, aV, aW, Q, R, s, S, T, U, aX, V, aY int32
	var aZ, a0, a1, a2, a3, W, a4, a5, X, a6, a7, n, a8, a9, ba, bb int32
	var bc int64
	_, _, _, _, _, _ = av, ax, aE, aG, aZ, a1
	l = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	m.StepsLeft = b - 1
	Fn16610(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = f + -20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -16
	if aa == 8 {
		goto g
	}
	x = 0
h:
	m.StepsLeft = b - 1
	ac = Fn729(m, Z, x, 8611943, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = t - 16
	m.StepsLeft = b - 1
	Fn16610(m, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = t - 8
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	d = Fn4584(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = t - 12
	al = m.G0
	j = al - 16
	m.G0 = j
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = 0
	g = an
	A = l
	u = am
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao&4 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = aq
	C = o
	p = ap
	D = g + 24
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E != 0 {
		goto m
	}
n:
	o = C
	g = D
	A = p
	u = u - 1
	goto j
a:
	m.StepsLeft = b
	return
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
g:
	x = l1 + 16
	goto h
i:
	z = 0
	m.StepsLeft = b - 1
	Fn4521(m, z, 8746109, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	m.G0 = j + 16
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < G {
		goto p
	}
	H = G
q:
	*(*int32)(unsafe.Add(a, _consts[104])) = H
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < aC {
		goto r
	}
	q = f + -8
	if q != 0 {
		goto s
	}
	I = 46127340
t:
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	aE = 46127320
	bc = *(*int64)(unsafe.Add(a, _consts[105]))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[105])) = aF
	aG = 46127332
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if J == 1 {
		goto u
	}
	K = 10516
v:
	if J == 2 {
		goto w
	}
	L = K
x:
	*(*int32)(unsafe.Add(a, _consts[106])) = L
	*(*int32)(unsafe.Add(a, _consts[107])) = q
	m.StepsLeft = b - 1
	Fn4639(m, d, 152, 10517, base.B2i32(l0 != 0))
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aH
	*(*int64)(unsafe.Add(a, _consts[105])) = bc
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if aJ != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < aM {
		goto z
	}
	m.StepsLeft = b - 1
	Fn16610(m, f+-8)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = 0
	aR = m.G0
	k = aR - 16
	m.G0 = k
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = O
	h = aT
	P = O
	w = aS
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aU&4 != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = aW
	R = r
	s = aV
	S = h + 24
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 0 {
		goto D
	}
E:
	r = R
	h = S
	P = s
	w = w - 1
	goto A
c:
	goto o
k:
	B = o
	C = o + 1
	p = A
	D = g + 16
	goto l
m:
	if E != 6 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	as = Fn16605(m, F+16, ar, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < au {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if p != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ax = Fn4604(m, d, B, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < az {
		goto c
	}
	goto n
F:
	m.StepsLeft = b - 1
	av = Fn4588(m, d, p, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
p:
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	H = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn16618(m, i, 8926880)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
s:
	I = q
	goto t
u:
	K = 10515
	goto v
w:
	L = 10514
	goto x
y:
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16610(m, q)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if N != 0 {
		goto G
	}
	if i != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[104])) = v
J:
	m.StepsLeft = b - 1
	Fn16610(m, f+-8)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	Fn16617(m, i, v, N+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	goto I
K:
	m.G0 = k + 16
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < W {
		goto L
	}
	X = W
M:
	*(*int32)(unsafe.Add(a, _consts[104])) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < a6 {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	m.StepsLeft = b - 1
	Fn4698(m, f+-40)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto b
e:
	goto K
B:
	Q = r
	R = r + 1
	s = P
	S = h + 16
	goto C
D:
	if T != 6 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	V = Fn16606(m, U+16, int32(uint32(aX)>>1), e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	a1 = Fn4604(m, d, Q, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < a3 {
		goto e
	}
	goto E
O:
	m.StepsLeft = b - 1
	aZ = Fn4588(m, d, s, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
L:
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	X = a5
	goto M
N:
	m.StepsLeft = b - 1
	Fn16618(m, i, 8918625)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn16691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, u, Y, Z, aa, f, h, v, ab, ac, ad, g, w, ae, af, ag int32
	var ah, ai, aj, ak, al, am, d, c, e, an, ao, ap, aq, x, ar, as int32
	var y, at, z, au, av, aw, A, ax, ay, B, az, C, aA, aB, aC, D int32
	var aD, aE, E, aF, F, aG, aH, aI, G, aJ, aK, H, aL, I, aM, J int32
	var aN, aO, k, K, aP, aQ, L, N, l, aR, O, n, P, Q, o, i int32
	var R, p, q, aS, aT, aU, S, T, r, j, U, V, s, aV, W, t int32
	var aW, aX, aY int32
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		f = 3596
		goto c
	}
	if 919551 < uint32(l0) {
		f = 13368
		goto c
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[108]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+Z<<1)+uint32(_consts[109]))))
	f = l0&31 + aa<<2
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[109]))))
	if h&8 == 0 {
		goto g
	}
	g = int32(uint32(h)>>3) & 8190
	w = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))))
	if w < 0 {
		goto h
	}
	if l0 == 305 {
		goto b
	}
	if l0 != 105 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, ak, 73)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[109]))))
	f = l0&31 + X<<2
	goto c
f:
	if uint32(l0) < 56320 {
		goto i
	}
	u = 0
j:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[109]))))
	f = l0&31 + Y<<2
	goto c
i:
	u = 640
	goto j
g:
	if h&3 == 0 {
		goto b
	}
	v = base.I32_extend16_s(h) >> 7
	if v == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, ab, l0+v)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	d = g + 43646098
	c = w & 65535
	e = c & 256
	if c&1 != 0 {
		goto k
	}
l:
	if c&2 != 0 {
		goto m
	}
n:
	if c&4 != 0 {
		goto o
	}
p:
	if c&8 != 0 {
		goto q
	}
r:
	if c&16 != 0 {
		goto s
	}
t:
	if c&64 != 0 {
		goto u
	}
	O = 0
	n = 0
v:
	if c&128 != 0 {
		goto w
	}
	r = O
x:
	if n == 0 {
		goto b
	}
	j = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = j + U
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+j<<(uint(U)%32)))))
	if s&64512 != 55296 {
		goto z
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(r+V<<1))))
	W = aV + s<<10 - 56613888
	t = j + 2
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, aW, W)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if t < n {
		j = t
		goto y
	}
	goto b
h:
	if l0 != 304 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, ah, 43644448, 2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
B:
	if l0 != 73 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, ae, 105)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto C
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
	x = ap<<16 | aq
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, an, x)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
C:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
	x = ao
	goto D
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c&1)+uint32(_consts[113]))))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto E
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+y<<1))))
	A = aw
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, at, A)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
E:
	z = d + y<<2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	A = au<<16 | av
	goto F
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c&3)+uint32(_consts[113]))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto G
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d+B<<1))))
	D = aC
H:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, az, D)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto p
G:
	C = d + B<<2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	D = aA<<16 | aB
	goto H
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c&7)+uint32(_consts[113]))))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto I
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+E<<1))))
	G = aI
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32))(m, aF, G)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto r
I:
	F = d + E<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	G = aG<<16 | aH
	goto J
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[113]))))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = 0
	if e == I {
		goto K
	}
	J = d + H<<2
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	k = aN<<16 | aO
L:
	if c&1024 != 0 {
		goto M
	}
	K = k
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32, int32))(m, aL, l0+K)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
K:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+H<<1))))
	k = aM
	goto L
M:
	K = I - k
	goto N
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c&63)+uint32(_consts[113]))))
	N = 2
	if e != 0 {
		goto O
	}
	l = d + L<<1
P:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	O = l + 2
	n = aR & 15
	goto v
O:
	l = d + L<<(uint(N)%32) + N
	goto P
w:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c&127)+uint32(_consts[113]))))
	Q = 2
	if e != 0 {
		goto Q
	}
	o = d + P<<1
R:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	R = 15
	p = o + i&R<<1 + 2
	q = int32(uint32(i)>>4) & R
	if q != 0 {
		goto S
	}
	S = p
T:
	T = 30
	r = S + int32(uint32(i)>>7)&T + int32(uint32(i)>>11)&T
	goto x
Q:
	o = d + P<<(uint(Q)%32) + Q
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, aS, p, q)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = p + q<<1
	goto T
z:
	W = s
	t = V
	goto A
}
func Fn17123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, y, z, ak, al, A, B, r, C, D, am, an, ao int32
	var E, F, ap, aq, ar, s, as, at, au, G, H, l, av, aw, I, ax int32
	var J, K, L, ay, az, aA, N, d, e, aB, O, P, Q, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, g, t, R, aK, aL, aM, aN, S, h, T, n int32
	var u, aO, U, aP, V, aQ, W, v, X, Y, o, aR, aS, c, w, aT int32
	var Z, aU, aV, aW, aa, ab, ac, ad, aX, aY, i, x, j, p, aZ, a0 int32
	var a1, a2, ae, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, f, bl, bm, bn, bo int32
	var q, k, af int64
	var bp float64
	_ = aP
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ah&1 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ai {
	case 0, 9:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bl != 0 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0 - f
	goto c
f:
	f = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto f
q:
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn16931(m, l1, bh, bi, 1, l2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	f = bk
	goto b
p:
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn16936(m, l1, bd, be, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	f = bg
	goto b
o:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aS = m.G0
	c = aS - 160
	m.G0 = c
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = k
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(w)
	if 9223372036854775809 <= uint64(q) {
		goto s
	}
	if q == 0 {
		goto g
	}
	af = q
t:
	Z = c + 96
	m.StepsLeft = b - 1
	Fn16928(m, Z, af)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16926(m, Z)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aW == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ab = aa + o
	*(*int32)(unsafe.Add(a, uint32(c+104))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ad = ac + o
	*(*int32)(unsafe.Add(a, uint32(c+128))) = ad
	if (base.B2i32(o < 0)^base.B2i32(ab < aa)|(base.B2i32(o < 0)^base.B2i32(ad < ac)))&255 == 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+104))
		aY = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(c+8))) = aX + aY
	}
g:
	i = c + 8
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 20
	j = c + 68
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = x
	m.StepsLeft = b - 1
	p = Fn16929(m, c+96, i, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn16930(m, l1, p, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a2 {
		goto d
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn16931(m, l1, ae, aR, ae, l2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn16932(m, l1, p, l2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a6 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 43711492
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if a9 == 1 {
		goto w
	}
x:
	m.G0 = c + 160
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	f = bc
	goto b
n:
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	K = -1
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if L != K {
		goto y
	}
	d = -2147483648
z:
	if J == K {
		goto A
	}
	e = 0 - J
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto C
	}
	if d < e {
		goto D
	}
	P = d
E:
	Q = P
F:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC == 0 {
		g = d
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn16936(m, l1, Q, aF, l2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH == 0 {
		g = d
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = d + base.B2i32(d == e)&base.B2i32(aI+aJ-1 != aD+aE-1)
h:
	t = 0
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(aL == t) == 0 {
		goto G
	}
	S = t
H:
	if R != 0 {
		goto I
	}
	h = 2147483647
J:
	T = 1
	n = S - aK + T
	u = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aO == T {
		goto K
	}
	aP = base.B2i32(e < g)
	if e < g {
		goto L
	}
	V = n
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		v = V
		goto i
	}
	if e < g {
		goto N
	}
	W = h
O:
	v = W
i:
	X = u - v
	if X < u {
		goto P
	}
	Y = X
Q:
	f = Y
	goto b
m:
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if D == -1 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if am == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = an + ao - 1
T:
	F = E - D + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn16936(m, l1, F, ap, l2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	s = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as == s {
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = at + au - 1 ^ -1
W:
	H = G + ar
	if H < s {
		goto X
	}
	l = H
Y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(av == 0) == 0 {
		f = l
		goto b
	}
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aw <= 0 {
		f = l
		goto b
	}
	I = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ax < I {
		goto Z
	}
aa:
	f = l
	goto b
l:
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	if y == -1 {
		goto ab
	}
	z = 0 - y
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn16936(m, l1, z, ak, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = 0
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if B != 0 {
		goto ad
	}
	r = -2147483647
ae:
	if r < A {
		goto af
	}
	C = r
ag:
	f = C
	goto b
k:
	m.StepsLeft = b - 1
	Fn16959(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
ab:
	z = -2147483648
	goto ac
ad:
	r = B
	goto ae
af:
	C = A
	goto ag
R:
	F = -2147483648
	goto U
S:
	E = 0
	goto T
V:
	G = -1
	goto W
X:
	l = s
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = I
	goto aa
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay == 0 {
		goto ah
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = az + aA - 1
ai:
	d = N - L + 1
	goto z
ah:
	N = 0
	goto ai
A:
	e = -2147483648
	goto B
C:
	if e < d {
		goto aj
	}
	O = d
ak:
	Q = O
	goto F
aj:
	O = e
	goto ak
D:
	P = e
	goto E
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = aM + aN - 1
	goto H
I:
	h = t - R
	goto J
K:
	if h < n {
		goto al
	}
	U = n
am:
	v = U
	goto i
al:
	U = h
	goto am
L:
	V = h
	goto M
N:
	W = n
	goto O
P:
	Y = u
	goto Q
s:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aT)
	af = 0 - q
	goto t
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn15495(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto v
w:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn15495(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto x
r:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	m.StepsLeft = b - 1
	bp = m.T0[bn].(func(*base.Module, int32, int32) float64)(m, l1, 3)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if base.F64_eq(bp, float64(0)) != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn17503(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var G, H, ar, as, at, v, e, au, Q, k, R, S, T, U, b, I int32
	var c, w, d, h, n, x, f, V, av, W, aw, ax, ay, X, Y, g int32
	var B, l, C, D, az, i, aA, Z, aB, J, aa, y, ab, ac, ad, aC int32
	var aD, K, aE, ae, aF, aG, af, ag, ah, L, N, ai, aj, z, E, o int32
	var aH, aI, ak, aJ, A, F, al, aK, am, aL, an, aM, O, P, ao, ap int32
	var aq, p, q, r, s, t, u int32
	_ = az
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = m.G0
	v = at - 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(R) < uint32(k) {
		goto h
	}
	S = G
i:
	if S != 0 {
		goto j
	}
	T = G
	U = 0
k:
	b = R
	I = U
	c = ar
	w = Q
	d = T
	h = as
	n = G
b:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if I == 0 {
		goto l
	}
	if uint32(H) <= uint32(h) {
		goto c
	}
	if w&1024 != 0 {
		goto d
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if Y&64512 != 56320 {
		goto d
	}
	g = w<<10 + Y - 56613888
	B = h + 2
	l = n + 1
m:
	C = 3
	D = k - b
	az = base.B2i32(C < D)
	if C < D {
		goto n
	}
	i = v + 12
o:
	if 65535 < g {
		goto p
	}
	J = 2
	aa = int32(uint32(g)>>12) | -32
	y = v + 14
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	ab = J + i
	ac = 63
	ad = 128
	aC = g&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aC)
	aD = int32(uint32(g)>>6)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(ab-1))) = uint8(aD)
	if b != i {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aj = J + 1
	if 65536 <= g {
		goto s
	}
t:
	p = b + aj
	q = c + aj<<2
	r = g
	s = l
	t = B
	u = l
a:
	b = p
	I = 0
	c = q
	w = r
	d = s
	h = t
	n = u
	goto b
h:
	S = Q
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	T = -1
	U = 1
	goto k
p:
	if C < D {
		goto u
	}
	Z = v + 12
v:
	aB = int32(uint32(g)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(aB)
	J = C
	aa = int32(uint32(g)>>18) | -16
	y = v + 15
	goto q
e:
	if base.B2i32(uint32(b) < uint32(k))|base.B2i32(uint32(H) <= uint32(h)) != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aA {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	m.StepsLeft = j
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	goto c
l:
	if base.B2i32(uint32(H) <= uint32(h))|base.B2i32(uint32(k) <= uint32(b)) != 0 {
		goto e
	}
	x = h + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(f) <= 127 {
		goto w
	}
	if uint32(f) <= 2047 {
		goto x
	}
	X = d + 1
	if base.B2i32(au == 43722636)|base.B2i32(f&63488 != 55296) != 0 {
		g = f
		B = x
		l = X
		goto m
	}
	I = 1
	w = f
	h = x
	n = X
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	V = 1
	p = b + V
	q = c + 4
	r = f
	s = d + V
	t = x
	u = n
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	av = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	W = b + 1
	if !(uint32(W) < uint32(k)) {
		ax = f&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(ax)
		ay = 1
		*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(ay)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		p = W
		q = c + 4
		r = f
		s = d
		t = x
		u = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aw = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aw)
	p = b + 2
	q = c + 8
	r = f
	s = d + 1
	t = x
	u = n
	goto a
n:
	i = b
	goto o
u:
	Z = b
	goto v
g:
	p = ap
	q = aq
	r = g
	s = l
	t = B
	u = l
	goto a
y:
	z = L
	E = N
	o = ai
z:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(z) < uint32(k) {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aJ = ak + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(ak+K))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	A = z
	F = E
B:
	if uint32(k) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	an = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+an))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aM)
	O = A + an
	P = F + 4
D:
	ao = o + 2
	if uint32(ao) <= uint32(y) {
		z = O
		E = P
		o = ao
		goto z
	}
	ap = O
	aq = P
	goto g
r:
	if uint32(y) < uint32(i) {
		goto E
	}
	K = e + 76
	if (i+y)&1 != 0 {
		goto F
	}
	if uint32(k) <= uint32(b) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	af = c + 4
	ag = b + 1
H:
	if 3 < D {
		goto I
	}
	ah = v + 12
J:
	L = ag
	N = af
	ai = ah + 1
K:
	if i != y {
		goto y
	}
	ap = L
	aq = N
	goto g
E:
	p = b
	q = c
	r = g
	s = l
	t = B
	u = l
	goto a
F:
	L = b
	N = c
	ai = i
	goto K
G:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aF = ae + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(ae+K))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	af = c
	ag = b
	goto H
I:
	ah = b
	goto J
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aH)
	A = z + 1
	F = E + 4
	goto B
C:
	al = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o+al))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aL = am + al
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(am+K))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = A
	P = F
	goto D
}
func Fn17659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, d, U, aB, C, e, D, V, W, w, X, c, g, r, Y, E int32
	var Z, s, aa, aC, x, F, o, ab, ac, aD, ad, aE, ae, aF, aG, aH int32
	var af, aI, ag, G, ah, aJ, H, ai, I, aK, aj, ak, J, p, aL, K int32
	var al, t, aM, y, aN, L, am, aO, aP, N, an, aQ, aR, O, ao, aS int32
	var P, Q, f, i, ap, u, q, aq, ar, as, at, au, z, A, aT, av int32
	var R, aw, aU, aV, v, S, T, ax, B, aW, ay, aX, az, aY, aZ, h int32
	var j, k, l, n int32
	aA = m.G0
	d = aA - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = 28
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(V) <= uint32(W) {
		goto h
	}
	w = W
i:
	if w != 0 {
		goto j
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(w)
	X = *(*int32)(unsafe.Add(a, uint32(C)+80))
	if uint32(e) <= uint32(D) {
		k = D
		l = U
		n = X
		goto a
	}
	c = D
	g = U
	r = X
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(Y) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = c
	l = g
	n = r
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	w = V
	goto i
j:
	base.MemoryCopy(m, d+4, l0, w)
	goto k
n:
	k = h
	l = j
	n = i
	goto a
d:
	if i == 0 {
		goto o
	}
	if uint32(e) <= uint32(f) {
		h = f
		j = g
		goto b
	}
	z = e - f
	if z < 2 {
		R = z
		goto e
	}
	A = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A+f))))
	if aT == 27 {
		goto q
	}
	av = A + 1
	if z != av {
		A = av
		goto p
	}
	R = z
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(C+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + R
	m.StepsLeft = b - 1
	Fn17518(m, d+4, l1)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aU
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= 0 {
		h = T
		j = S
		goto b
	}
	if ax != 15 {
		k = T
		l = S
		n = i
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(v)+65)))
	if 0 < B {
		goto r
	}
	az = B
s:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aY)+65)) = uint8(az)
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+65)) = uint8(aZ)
	k = T
	l = S
	n = i
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = E + 37
	s = int32(*(*int8)(unsafe.Add(a, uint32(E)+36)))
	if 0 < s {
		goto t
	}
	aa = c
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aC != 27 {
		f = c
		i = r
		goto d
	}
	x = 0
	F = 43740689
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	ab = 27
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab & 255
	if o < s {
		goto x
	}
	ad = o + (c - s)
	if uint32(e) <= uint32(ad) {
		goto y
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aE != ac {
		goto c
	}
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+F))))
	if ae != 0 {
		o = o + 1
		ab = ae
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == 11 {
		goto f
	}
	m.StepsLeft = b - 1
	aG = Fn23713(m, x*5+43740688)
	a = m.M
	b = m.StepsLeft
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(aH)
	f = c + (aG - s)
	i = x
	goto d
t:
	aa = Z
	goto u
f:
	if uint32(e) <= uint32(c) {
		goto A
	}
	ag = (e - c) & 3
	if ag == 0 {
		goto B
	}
	G = c
	ah = ag
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(H)+36)))
	I = 1
	aK = ai + I
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(H+ai+37))) = uint8(aJ)
	aj = G + I
	ak = ah - I
	if ak != 0 {
		G = aj
		ah = ak
		goto C
	}
	J = aj
D:
	if 4294967292 < uint32(c-e) {
		Q = J
		goto g
	}
	p = J
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = int32(*(*int8)(unsafe.Add(a, uint32(K)+36)))
	t = 1
	aM = al + t
	*(*uint8)(unsafe.Add(a, uint32(K)+36)) = uint8(aM)
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(K+al+y))) = uint8(aL)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p+t))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = int32(*(*int8)(unsafe.Add(a, uint32(L)+36)))
	aO = am + t
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(L+am+y))) = uint8(aN)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(N)+36)))
	aQ = an + t
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(N+an+y))) = uint8(aP)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(O)+36)))
	aS = ao + t
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(O+ao+y))) = uint8(aR)
	P = p + 4
	if P != e {
		p = P
		goto E
	}
	Q = P
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	k = Q
	l = g
	n = r
	goto a
F:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aI == 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	k = c + base.B2i32(s == 0)
	l = g
	n = r
	goto a
c:
	af = x + 1
	if af != 20 {
		x = af
		F = F + 5
		goto v
	}
	goto F
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o+Z))))
	if aD != ac {
		goto c
	}
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto c
A:
	Q = c
	goto g
B:
	J = c
	goto D
b:
	if uint32(h) < uint32(e) {
		c = h
		g = j
		r = i
		goto l
	}
	goto n
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	h = u
	j = q
	goto b
o:
	if uint32(e) <= uint32(f) {
		h = f
		j = g
		goto b
	}
	ap = e - f
	u = f
	q = g
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aq == 27 {
		h = u
		j = q
		goto b
	}
	if uint32(Y) <= uint32(q) {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aq)
	ar = q + 2
	as = 1
	at = u + as
	au = ap - as
	if au != 0 {
		ap = au
		u = at
		q = ar
		goto H
	}
	h = at
	j = ar
	goto b
q:
	R = A
	goto e
r:
	if B != 0 {
		goto I
	}
J:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+65)))
	az = aX
	goto s
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = 116
	base.MemoryCopy(m, aW+ay, v+ay, B)
	goto J
}
func Fn17787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Q = Fn16092(m, O, P)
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
	q = Fn17759(m, e+4, bt, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = q + 4
	m.StepsLeft = b - 1
	bv = Fn15615(m, k+8, J)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 43742792
	bx = *(*int32)(unsafe.Add(a, uint32(q)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	*(*uint8)(unsafe.Add(a, uint32(k)+76)) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn15607(m, J)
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
	be = Fn16092(m, bd, l2)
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
	c = Fn17774(m, u+8, aF, aG, aH, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn17815(m, C+300, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 43743740
	m.StepsLeft = b - 1
	Fn15975(m, c+784)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn15607(m, c+720)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn15607(m, c+656)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn15607(m, c+592)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn15607(m, c+528)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn15607(m, c+464)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn15607(m, c+400)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn15607(m, c+336)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn15607(m, c+272)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn15607(m, c+208)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn15607(m, c+144)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn15607(m, c+76)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn15607(m, c+12)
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
	t = Fn17767(m, e+4, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	B = t + 4
	m.StepsLeft = b - 1
	aw = Fn15615(m, o+232, B)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 43742792
	ay = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+296)) = ay
	m.StepsLeft = b - 1
	az = Fn15607(m, B)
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
	s = Fn17764(m, e+4, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = s + 4
	m.StepsLeft = b - 1
	al = Fn15615(m, n+160, A)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 43742792
	an = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = an
	m.StepsLeft = b - 1
	ao = Fn15607(m, A)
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
	l = Fn17770(m, e+4, X, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = l + 4
	m.StepsLeft = b - 1
	Z = Fn15615(m, i+84, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 43742792
	ab = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+72)))
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(ac)
	m.StepsLeft = b - 1
	ad = Fn15607(m, z)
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
	j = Fn15493(m, 8)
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
	w = Fn15493(m, h<<2)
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
	Fn15495(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = 43744196
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	goto t
}
func Fn18055(m *base.Module, l0 int32, l1 int32) {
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
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R-S*a6))+uint32(_consts[114]))))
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
	k = Fn15595(m, ag, d, (B-d)>>1)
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
	bU = Fn15645(m, l1, k, ar, at)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn15607(m, k)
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
	c3 = Fn23632(m, base.F64_convert_i64_u(a8))
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c4 = Fn23632(m, base.F64_convert_i32_s(cg))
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
	cj = Fn15588(m, l1, c+80, 0, 1)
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
	cm = Fn15588(m, l1, aR, 0, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(co)
	m.StepsLeft = b - 1
	cp = Fn15588(m, l1, aR, 0, 1)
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
	cw = Fn15588(m, l1, c+80, 0, 1)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
c:
	cy = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 11519572
	aV = c + 80
	m.StepsLeft = b - 1
	cz = Fn15589(m, aV, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 11519572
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
	cT = Fn15645(m, l1, a2, a3, a5)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+606)) = uint16(cV)
	m.StepsLeft = b - 1
	cW = Fn15588(m, l1, c+606, 0, 1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cY = Fn15607(m, c+16)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn15607(m, a2)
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
	bJ = Fn15588(m, l1, 43747586, 0, 3)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43747586
	goto b
j:
	m.StepsLeft = b - 1
	bH = Fn15588(m, l1, 43747594, 0, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43747594
	goto b
k:
	bz = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bz)
	v = c + 80
	m.StepsLeft = b - 1
	bA = Fn15588(m, l1, v, 0, 1)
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
	bC = Fn15588(m, bA, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bE)
	m.StepsLeft = b - 1
	bF = Fn15588(m, bC, v, 0, 1)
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
	bs = Fn15588(m, l1, u, 0, 1)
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
	bu = Fn15588(m, bs, u, 0, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bw)
	m.StepsLeft = b - 1
	bx = Fn15588(m, bu, u, 0, 1)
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
	bk = Fn15588(m, l1, t, 0, 1)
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
	bm = Fn15588(m, bk, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bo)
	m.StepsLeft = b - 1
	bp = Fn15588(m, bm, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	bh = Fn15588(m, l1, 43747580, 0, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43747580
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
	b0 = Fn15588(m, l1, d, 0, 1)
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
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(U-V*a7))+uint32(_consts[114]))))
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
	r = Fn15595(m, ag, d, (H-d)>>1)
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
	cb = Fn15645(m, l1, r, aE, aG)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn15607(m, r)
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
	cI = Fn15643(m, aV, cG, N, aW, N, aY)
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
	cQ = Fn15643(m, c+80, cO, P, aZ, P, a1)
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
func Fn18219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43752448
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43750276
	j = l0 + 4
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(j))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43750952
	f = l0 + 156
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(f))) = 43451620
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
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(g))) = 43451620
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(h))) = 43451620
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
	Fn15716(m, y, 10156, 10035, t, d+104)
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
	az = Fn16730(m, l3)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 43750980
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 11519572
	cv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	k = d + 104
	m.StepsLeft = b - 1
	Fn15646(m, k, d+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16827(m, f, k, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn16123(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 43751012
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 11519572
	cw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cw
	m.StepsLeft = b - 1
	Fn15646(m, k, d+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16827(m, g, k, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn16123(m, g)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 43751082
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 11519572
	cx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	m.StepsLeft = b - 1
	Fn15646(m, k, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16827(m, h, k, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn16123(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 43751148
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 11519572
	cy = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	z = d + 40
	m.StepsLeft = b - 1
	Fn15646(m, z, d+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn16825(m, d+104, z, l3)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn15607(m, z)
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
	ct = Fn16079(m, S)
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
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 10034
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
	T = Fn15942(m, l+24, 8806731, A, A, A)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn16241(m, l+228, 8524909, T, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bd = Fn15938(m, T)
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
	bE = Fn16242(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 43751264
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 11519572
	cz = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(e))) = cz
	D = e + 56
	m.StepsLeft = b - 1
	Fn15646(m, D, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn16825(m, e+120, D, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn15607(m, D)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn16123(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = e + 8
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 43493664
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	if r == ac {
		goto r
	}
	m.StepsLeft = b - 1
	bO = Fn16088(m, r)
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
	bT = Fn16090(m, bS, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bV = Fn16089(m, bU, ag)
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
	b5 = Fn15757(m, b4, G)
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
	cp = Fn16473(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn16079(m, r)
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
	Fn16244(m, l+12, U, 8488538, l3)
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
	bm = Fn15828(m, bl, n+12, X, l3)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 11519572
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
	C = Fn15493(m, 64)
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
	Fn15728(m, bu, C, 1, l3)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn15607(m, l+24)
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
	bC = Fn16242(m, l+12)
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
	br = Fn15534(m, u)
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
	bw = Fn15601(m, C, i)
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
	bZ = Fn16090(m, bY, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	b1 = Fn16089(m, b0, E)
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
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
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
	I = Fn15493(m, 64)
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
	Fn15728(m, b8, I, 1, l3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn15607(m, o)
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
	co = Fn15757(m, cn, L)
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
	ca = Fn15601(m, I, o)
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
	ci = Fn16090(m, ch, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ck = Fn16089(m, cj, J)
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
func Fn18440(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aa, a8, a9, ab, ac, ad, ae, af, x, ba, bb, ag, c, j, d, ah int32
	var e, ai, bc, bd, aj, ak, y, al, f, k, am, p, z, an, ao, A int32
	var B, ap, aq, ar, C, D, as, at, q, l, be, r, E, s, au, av int32
	var F, aw, ax, ay, az, aA, aB, aC, G, bf, aD, aE, aF, aG, aH, H int32
	var aI, aJ, bg, bh, aK, aL, h, I, aM, g, n, aN, t, J, aO, aP int32
	var K, L, aQ, aR, aS, N, O, aT, aU, u, o, bi, v, P, w, aV int32
	var aW, aX, aY, aZ, a0, a1, Q, a2, R, S, T, a3, U, bj, a4, a5 int32
	var V int32
	var a6, W, i, a7, X, Y, Z int64
	_, _ = be, bi
	aa = base.I32_wrap_i64(l1) & 3
	if 2 <= uint32(aa) {
		goto i
	}
	ae = aa
	i = l1
j:
	af = 256
	if i&8 != 0 {
		V = af
		goto c
	}
	if ae != 0 {
		goto k
	}
	x = 1280
l:
	if base.B2i32(i&3 == 0) == 0 {
		goto m
	}
	Y = i
n:
	if Y&8 != 0 {
		V = af
		goto c
	}
	c = x
	Z = Y
d:
	j = l0 + 24
	d = base.I32_wrap_i64(int64(uint64(Z) >> 32))
	if l2 == 1 {
		goto o
	}
	if l1&3 != 2 {
		goto p
	}
	aF = base.I32_wrap_i64(int64(uint64(l1) >> 48))
q:
	aG = c<<16 | aF
	if d == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(b, uint32(j)+4))
	aK = 1
	aL = bh - aK
	h = *(*int32)(unsafe.Add(b, uint32(j)))
	I = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if aL <= I+aK {
		w = I
		goto a
	}
	aM = 4
	g = I
	n = aL
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = 2
	t = base.I32_div_s(g+n, aN)
	J = t << (uint(aN) % 32)
	aO = *(*int32)(unsafe.Add(b, uint32(h+J)))
	if aO&128 == 0 {
		u = t
		o = aO
		goto e
	}
	aP = t + 1
	if aP == n {
		goto f
	}
	K = J + (h + aM)
	L = aP
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(K)))
	if aQ&128 != 0 {
		goto u
	}
	u = L
	o = aQ
e:
	bi = base.B2i32(uint32(d) < uint32(o&-256))
	if uint32(d) < uint32(o&-256) {
		goto v
	}
	v = u
w:
	if uint32(d) < uint32(o&-256) {
		goto x
	}
	P = n
y:
	if v+1 < P {
		g = v
		n = P
		goto s
	}
	w = v
a:
	aV = 83887360
	aW = w + 1
	aX = *(*int32)(unsafe.Add(b, uint32(h+aW<<2)))
	aY = aX & -129
	if uint32(aV) <= uint32(aY) {
		goto z
	}
	aZ = aY
A:
	if aX&128 != 0 {
		goto B
	}
	a0 = 83887360
C:
	a1 = aW
	Q = 256
	a2 = h
	R = a0
D:
	if uint32(R) < uint32(aG) {
		goto E
	}
	a5 = Q
F:
	V = a5 & 65535
c:
	m.StepsLeft = a
	return V
i:
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)+488))
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+476))
	a6 = l1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = base.I32_wrap_i64(int64(uint64(a6)>>28)) & 1048575
	if a9 <= ab {
		goto H
	}
	ac = 3
	W = *(*int64)(unsafe.Add(b, uint32(a8+ab<<(uint(ac)%32))))
	ad = base.I32_wrap_i64(W) & ac
	if 1 < uint32(ad) {
		a6 = W
		goto G
	}
	ae = ad
	i = W
	goto j
H:
	c = 1280
	Z = 0
	goto d
k:
	x = base.I32_wrap_i64(int64(uint64(i) >> 48))
	goto l
m:
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+488))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+476))
	a7 = i
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = base.I32_wrap_i64(int64(uint64(a7)>>28)) & 1048575
	if bb <= ag {
		goto J
	}
	X = *(*int64)(unsafe.Add(b, uint32(ba+ag<<3)))
	if X&3 != 0 {
		a7 = X
		goto I
	}
	Y = X
	goto n
J:
	c = x
	Z = 0
	goto d
o:
	ah = 0
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if d == ah {
		goto K
	}
	bd = *(*int32)(unsafe.Add(b, uint32(j)+4))
	aj = 1
	ak = bd - aj
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if ak <= y+aj {
		s = y
		goto b
	}
	al = 4
	f = y
	k = ak
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 2
	p = base.I32_div_s(f+k, am)
	z = p << (uint(am) % 32)
	an = *(*int32)(unsafe.Add(b, uint32(e+z)))
	if an&128 == 0 {
		q = p
		l = an
		goto g
	}
	ao = p + 1
	if ao == k {
		goto h
	}
	A = ao
	B = z + (e + al)
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(B)))
	if ap&128 != 0 {
		goto N
	}
	q = A
	l = ap
g:
	be = base.B2i32(uint32(d) < uint32(l&-256))
	if uint32(d) < uint32(l&-256) {
		goto O
	}
	r = q
P:
	if uint32(d) < uint32(l&-256) {
		goto Q
	}
	E = k
R:
	if r+1 < E {
		f = r
		k = E
		goto L
	}
	s = r
b:
	au = 83887360
	av = s + 1
	F = *(*int32)(unsafe.Add(b, uint32(e+av<<2)))
	if uint32(au) <= uint32(F) {
		goto S
	}
	aw = F
T:
	if F&128 != 0 {
		goto U
	}
	ax = 83887360
V:
	ay = 256
	az = av
	aA = ax
W:
	aB = int32(uint32(aA) >> 16)
	if uint32(aB) < uint32(c) {
		goto X
	}
	aE = ay
Y:
	m.StepsLeft = a
	return aE
K:
	ai = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(b, uint32(e+ai<<2)))
	ay = ah
	az = ai
	aA = bc
	goto W
h:
	ar = p - 1
	if ar == f {
		s = f
		goto b
	}
	C = ar
	D = z + (e - al)
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(D)))
	if as&128 == 0 {
		q = C
		l = as
		goto g
	}
	at = C - 1
	if at != f {
		C = at
		D = D - 4
		goto Z
	}
	s = f
	goto b
N:
	aq = A + 1
	if aq != k {
		A = aq
		B = B + 4
		goto M
	}
	goto h
O:
	r = f
	goto P
Q:
	E = q
	goto R
S:
	aw = au
	goto T
U:
	ax = aw
	goto V
X:
	aC = aB
	G = e + az<<2
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = *(*int32)(unsafe.Add(b, uint32(G)))
	aD = int32(uint32(bf) >> 16)
	if uint32(aD) < uint32(c) {
		aC = aD
		G = G + 4
		goto aa
	}
	aE = aC
	goto Y
p:
	aF = 1280
	goto q
r:
	if c != 0 {
		goto ab
	}
	aH = 0
ac:
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	if c != 0 {
		goto ad
	}
	aI = 0
ae:
	aJ = *(*int32)(unsafe.Add(b, uint32(H+aI)))
	bg = *(*int32)(unsafe.Add(b, uint32(H+aJ<<2)))
	a1 = aJ
	Q = aH
	a2 = H
	R = bg & -129
	goto D
ab:
	aH = 256
	goto ac
ad:
	aI = 4
	goto ae
f:
	aS = t - 1
	if aS == g {
		w = g
		goto a
	}
	N = J + (h - aM)
	O = aS
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = *(*int32)(unsafe.Add(b, uint32(N)))
	if aT&128 == 0 {
		u = O
		o = aT
		goto e
	}
	aU = O - 1
	if aU != g {
		N = N - 4
		O = aU
		goto af
	}
	w = g
	goto a
u:
	aR = L + 1
	if aR != n {
		K = K + 4
		L = aR
		goto t
	}
	goto f
v:
	v = g
	goto w
x:
	P = u
	goto y
z:
	aZ = aV
	goto A
B:
	a0 = aZ
	goto C
E:
	S = R
	T = a2 + a1<<2
	a3 = Q
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if int32(uint32(S)>>16) == c {
		goto ah
	}
	U = a3
ai:
	bj = *(*int32)(unsafe.Add(b, uint32(T)))
	a4 = bj & -129
	if uint32(a4) < uint32(aG) {
		S = a4
		T = T + 4
		a3 = U
		goto ag
	}
	a5 = U
	goto F
ah:
	U = S
	goto ai
}
func Fn19336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, c, p, A, B, t, d, q, S, T, U, V, W, C, X int32
	var D, Y, Z, aa, ab, ac, ad, E, ae, e, i, af, u, j, ag, v int32
	var k, ah, F, ai, aj, ak, al, G, w, am, H, r, s, f, an, I int32
	var ao, ap, l, aq, x, ar, J, K, L, h, y, as, at, au, av, N int32
	var O, aw, P, ax, z, Q, n, ay int32
	var g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO int64
	_, _, _ = Y, aa, aj
	o = 0
	R = m.G0
	c = R - 80
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+60)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+52)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = g
	p = l3 + 68
	base.MemoryFill(m, p, o, int32(65))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	A = 4
	B = l2 + A
	t = l3 + 100
	d = l3 + A
	q = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, q, c+76)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	C = Fn15605(m, c+12, l1, q, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = D + 1
	m.StepsLeft = b - 1
	Y = Fn15615(m, B+D<<6, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn15607(m, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if ad < 50 {
		q = ac + q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
g:
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = B + e<<6
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if u < 0 {
		goto i
	}
	j = u >> 5
j:
	if j == 0 {
		h = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u&2 != 0 {
		goto k
	}
	v = ag
l:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if k == 39 {
		goto m
	}
	if 2 <= j {
		goto n
	}
o:
	r = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 86 {
		h = e
		goto b
	}
	s = r
	f = r<<4 + 43784464
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if k != an {
		goto r
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+16))))
	if ao == k {
		goto s
	}
t:
	if s < 0 {
		h = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(l3+84+l))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l+p))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l+t))) = uint8(k)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	*(*uint8)(unsafe.Add(a, uint32(l+(l3+116)))) = uint8(aq)
	x = int32(*(*int16)(unsafe.Add(a, uint32(f+8))))
	if 0 < x {
		goto u
	}
	L = x
v:
	*(*int32)(unsafe.Add(a, uint32(d+l<<2))) = base.I32_extend16_s(L)
	h = e
b:
	y = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	as = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if y < as {
		e = y
		goto h
	}
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+96)))
	if at == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+98)))
	if au == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+97)))
	if av != 0 {
		goto c
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+129)) = uint8(N)
	O = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+113)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l3)+97)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l3)+81)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 257
c:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+95)))
	if aw == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+79)))
	if base.B2i32(P != 104)&base.B2i32(P != 75) == 0 {
		goto x
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = n
d:
	az = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aO
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+132)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(ay)
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if ae <= E {
		goto w
	}
	goto g
a:
	m.StepsLeft = b
	return
i:
	j = af
	goto j
k:
	v = i + 6
	goto l
m:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	F = c + 12
	m.StepsLeft = b - 1
	Fn19337(m, l2, F, c+8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn15607(m, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = al
	goto b
n:
	G = j - 1
	w = v + 2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if k != am {
		h = e
		goto b
	}
	H = G - 1
	if H != 0 {
		G = H
		w = w + 2
		goto y
	}
	goto o
r:
	I = s + 1
	if I != 86 {
		s = I
		f = f + 16
		goto q
	}
	h = e
	goto b
s:
	ap = int32(*(*int16)(unsafe.Add(a, uint32(f+26))))
	if ap <= j {
		r = s + 1
		goto p
	}
	goto t
u:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	J = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if J < 0 {
		goto z
	}
	K = J >> 5
A:
	L = x + K
	goto v
z:
	K = ar
	goto A
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	if ax != 0 {
		goto d
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(z)
	Q = 97
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l3)+132)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = -259
	goto d
}
func Fn19554(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aI, d, aJ, R, aK, S, aL, z, aM, aN, T, U, aO, V, W int32
	var X, Y, aP, A, aQ, aR, aS, aT, aU, aV, Z, f, aW, B, g, aa int32
	var ab, n, aX, C, aY, ac, o, p, ad, aZ, D, q, E, ae, af, ag int32
	var h, a0, ah, a1, F, G, ai, aj, H, ak, I, al, am, an, ao, ap int32
	var i, a2, a3, c, j, a4, a5, a6, J, a7, a8, aq, K, ar, a9, as int32
	var k, ba, l, r, bb, e, s, bc, bd, at, au, be, av, aw, bf, ax int32
	var ay, bg, bh, bi, bj, bk, L, bl, az, t, aA, bm, u, aB, bn, N int32
	var v, O, aC, aD, aE, w, bo, aF, bp, x, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, aG, P, bI, Q int32
	var bJ, aH, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT int64
	_, _, _, _, _, _, _, _ = bh, bj, bp, br, bt, bD, bP, bR
	y = 0
	aI = m.G0
	d = aI - 144
	m.G0 = d
	m.StepsLeft = b - 1
	Fn16610(m, y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	R = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != R {
		goto g
	}
	z = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 6 {
		goto h
	}
	T = 1
	m.StepsLeft = b - 1
	U = Fn708(m, z, T)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if U != 0 {
		A = U
		goto c
	}
	V = 9
	W = z
	X = T
	Y = 4
i:
	m.StepsLeft = b - 1
	Fn691(m, V, X, 0, Y, W)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
j:
	m.G0 = d + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 11519572
	m.StepsLeft = b - 1
	aS = Fn16676(m, d+76, A+16, aQ, d+140)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto k
	}
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11519572
	f = d + 76
	aW = m.G0
	B = aW - 16
	m.G0 = B
	g = d + 12
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if aa&1 != 0 {
		goto l
	}
	ab = aa & 30
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ab)
	n = d + 140
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < aX {
		goto d
	}
	C = 0
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ac < C {
		goto n
	}
	o = ac >> 5
o:
	p = 11
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ad&1 != 0 {
		i = 255
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = base.I32_extend16_s(ad)
	if D < 0 {
		goto p
	}
	q = D >> 5
q:
	if C < q {
		goto r
	}
	E = q
s:
	ae = q - E
	if o < ae {
		goto t
	}
	af = ae
u:
	ag = 0
	if ag <= o {
		goto v
	}
	h = ag
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 43766592
	a1 = base.B2i32(h < p)
	F = base.B2i32(p < h) - a1
	if h < p {
		goto x
	}
	G = p
y:
	if G <= 0 {
		i = F
		goto b
	}
	if D&2 != 0 {
		goto z
	}
	ai = a0
A:
	aj = E<<1 + ai
	if aj == ah {
		i = F
		goto b
	}
	H = aj
	ak = G + 1
	I = ah
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if al == am {
		goto C
	}
	i = int32(uint32(al-am)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 43766592
	if base.I32_extend8_s(i) == 0 {
		goto D
	}
	a3 = m.G0
	c = a3 - 352
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn18712(m, f, n)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if j != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn15590(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
G:
	m.G0 = c + 352
d:
	m.G0 = B + 16
	bF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, _consts[104])) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if 0 < bG {
		goto H
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	P = base.I32_extend16_s(aG)
	if aG&17 != 0 {
		Q = 0
		goto e
	}
	if P&2 != 0 {
		Q = d + 18
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Q = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P < 0 {
		goto I
	}
	aH = P >> 5
J:
	m.StepsLeft = b - 1
	bK = Fn16606(m, Q, aH, d+140)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, _consts[104])) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if 0 < bN {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
f:
	m.StepsLeft = b - 1
	bP = Fn15607(m, d+12)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
L:
	m.StepsLeft = b - 1
	bR = Fn15607(m, d+76)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto j
g:
	S = 1
	m.StepsLeft = b - 1
	Fn690(m, S, S)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = R
	W = y
	X = y
	Y = 0
	goto i
h:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aN
	goto c
k:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+140))
	m.StepsLeft = b - 1
	Fn16616(m, aU, 8926788)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto L
l:
	ab = Z
	goto m
n:
	o = aY
	goto o
p:
	q = aZ
	goto q
r:
	E = C
	goto s
t:
	af = o
	goto u
v:
	h = af
	goto w
x:
	G = h
	goto y
z:
	ai = d + 82
	goto A
C:
	an = 2
	ao = 1
	ap = ak - ao
	if ao < ap {
		H = H + an
		ak = ap
		I = I + an
		goto B
	}
	i = F
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	m.StepsLeft = b - 1
	Fn15590(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
M:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = J
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 11519572
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if a8 != 0 {
		goto N
	}
	as = J
O:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = j
	bT = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	k = c + 284
	m.StepsLeft = b - 1
	Fn15646(m, k, c+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = c + 144
	m.StepsLeft = b - 1
	r = Fn17675(m, l, 8962456)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = c + 32
	m.StepsLeft = b - 1
	s = Fn17675(m, e, 8913361)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+292))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+288)))
	if at < 0 {
		goto P
	}
	au = at >> 5
Q:
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if av < 0 {
		goto R
	}
	aw = av >> 5
S:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if ax < 0 {
		goto T
	}
	ay = ax >> 5
U:
	m.StepsLeft = b - 1
	Fn15637(m, k, au, r, aw, s, ay)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn15607(m, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	L = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+292))
	az = int32(*(*int16)(unsafe.Add(a, uint32(c)+288)))
	if az < L {
		goto V
	}
	t = az >> 5
W:
	aA = 129
	bm = m.G0
	u = bm - 16
	m.G0 = u
	aB = 0
	if base.B2i32(l == aB)|0 == aB {
		goto X
	}
Y:
	m.G0 = u + 16
	base.MemoryFill(m, e, int32(0), int32(112))
	x = c + 348
	m.StepsLeft = b - 1
	Fn15857(m, e, 43763834, x)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn15843(m, e, 43763873, e, x)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn15843(m, e, 43763854, e, x)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	bv = Fn15845(m, e, l, c+28, x)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if bx <= 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn15600(m, g, 1, c+20, -1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
aa:
	m.StepsLeft = b - 1
	Fn15818(m, e)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn15607(m, c+284)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto G
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 <= 0 {
		goto M
	}
	goto F
N:
	aq = J
	K = j + 2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq + 1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a9 != 0 {
		aq = ar
		K = K + 2
		goto ab
	}
	as = ar
	goto O
P:
	au = bd
	goto Q
R:
	aw = be
	goto S
T:
	ay = bf
	goto U
V:
	t = bl
	goto W
X:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if N < 0 {
		goto ac
	}
	v = N >> 5
ad:
	if L < v {
		goto ae
	}
	O = v
af:
	aC = v - O
	if t < aC {
		goto ag
	}
	aD = aC
ah:
	aE = 0
	if aE <= t {
		goto ai
	}
	w = aE
aj:
	if w <= aA {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	m.StepsLeft = b - 1
	bp = Fn15549(m, l, aA, w, u+12)
	a = m.M
	b = m.StepsLeft
	goto Y
ac:
	v = bn
	goto ad
ae:
	O = L
	goto af
ag:
	aD = t
	goto ah
ai:
	w = aD
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if N&2 != 0 {
		goto am
	}
	aF = bo
an:
	m.StepsLeft = b - 1
	Fn15521(m, O<<1+aF, l, w)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	aF = c + 290
	goto an
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	m.StepsLeft = b - 1
	Fn15600(m, g, 1, c+24, -1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	goto aa
H:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8883442)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
I:
	aH = bJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8926788)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn20371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, D, E, u, F, G, l, n, e, d, v, w, H, h, f int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, x, X int32
	var Y, Z, aa, o, ab, ac, p, g, ad, ae, af, ag, q, ah, ai, y int32
	var i, z, aj, ak, al, am, an, ao, A, B, j, ap, aq, ar, as, at int32
	var au, r, av, aw, s, ax, k, ay, az, aA, t, aB, aC, aD, aE int32
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	u = l1 << 1
	m.StepsLeft = c - 1
	F = Fn20312(m, l2, b+12, b+8, u)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = l0
	n = l1
	e = u + 2
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto k
	}
	if l3 == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	az = Fn20312(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = 66
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(aB)
	aC = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 3
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aE
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
k:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) <= 1119 {
		goto l
	}
	v = d << 1
	if uint32(d+-8192) <= 4351 {
		h = v + 43846976
		goto d
	}
	if uint32(d-19968) <= 20991 {
		h = v + 43832128
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(d) < uint32(w) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(H) <= uint32(d) {
		goto g
	}
	h = (d-w)<<1 + 43914048
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if f != 0 {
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
	if d == 165 {
		goto r
	}
	if d == 65340 {
		goto s
	}
	if d != 65293 {
		goto t
	}
	g = 8541
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 3 {
		goto u
	}
	m.StepsLeft = c - 1
	af = Fn20312(m, l2, b+12, b+8, e+1)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 66
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ah)
	ai = 9243
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ai)
	y = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	i = q + y
v:
	z = 127
	aj = g & z
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aj)
	ak = int32(uint32(g)>>8) & z
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ak)
	k = i + 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
h:
	l = l + 4
	n = n - 1
	e = e - 2
	goto j
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 1 {
		goto w
	}
	m.StepsLeft = c - 1
	at = Fn20312(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = 74
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(av)
	aw = 10267
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	s = r + 3
x:
	ax = 92
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ax)
	k = s + 1
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 4 {
		goto z
	}
	m.StepsLeft = c - 1
	an = Fn20312(m, l2, b+12, b+8, e+2)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = 1143481371
	B = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	j = A + B
A:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ap)
	aq = f & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aq)
	k = j + 2
	goto e
B:
	if 32895 < uint32(f) {
		goto y
	}
	g = f
	goto c
i:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Z = Fn20312(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = 66
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(ab)
	ac = 10267
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	p = o + 3
D:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	k = p + 1
	goto e
m:
	if base.B2i32(uint32(f) <= 32896)&base.B2i32(8352 < uint32((f-128)&65535)) == 0 {
		goto E
	}
	if 127 < uint32(f) {
		goto B
	}
	x = f
	goto i
l:
	h = d<<1 + 43861120
	goto d
F:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
	m.StepsLeft = c - 1
	Fn20559(m, d, 13322, l2)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	O = Fn20312(m, l2, b+12, b+8, e-4)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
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
q:
	x = 0
	goto i
s:
	g = 8512
	goto c
t:
	if d != 8741 {
		goto F
	}
	g = 8514
	goto c
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = R
	m.StepsLeft = c - 1
	Fn20559(m, d, 13322, l2)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	V = Fn20312(m, l2, b+12, b+8, e-4)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto h
	}
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = Y
	goto D
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = ae
	goto v
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = am
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = as
	goto x
}
func Fn20428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var y, R, o, k, g, t, h, l, j, e, z, A, d, B, C, i int32
	var D, r, u, E, s, v, F, w, S, T, G, U, H, I, J, K int32
	var L, p, n, V, W, N, X, q, a, b, O, P, Q, x int32
	y = *(*int32)(unsafe.Add(c, uint32(l0)))
	R = *(*int32)(unsafe.Add(c, uint32(l1)))
	o = y + R
	k = l2
	g = y
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(o) <= uint32(g))|base.B2i32(uint32(l2+l3<<2) <= uint32(k)) == 0 {
		goto k
	}
	Q = k
	x = g
l:
	*(*int32)(unsafe.Add(c, uint32(l1))) = o - x
	*(*int32)(unsafe.Add(c, uint32(l0))) = x
	m.StepsLeft = f
	return (Q - l2) >> 2
k:
	t = g + 1
	h = int32(*(*int8)(unsafe.Add(c, uint32(g))))
	l = h & 255
	if 0 <= h {
		a = t
		b = l
		goto a
	}
	if base.B2i32(l == 128)|base.B2i32(l == 255) != 0 {
		q = t
		goto b
	}
	if t == o {
		goto m
	}
	j = g + 2
	e = int32(*(*uint8)(unsafe.Add(c, uint32(g)+1)))
	if 4294967173 <= uint32(h) {
		goto n
	}
	if uint32(e) < 48 {
		goto f
	}
o:
	if 57 < uint32(e) {
		goto d
	}
	if uint32(o) <= uint32(j) {
		goto p
	}
	z = g + 3
	A = int32(*(*uint8)(unsafe.Add(c, uint32(g)+2)))
	if base.B2i32(uint32(o) <= uint32(z))|base.B2i32(125 < uint32((A+127)&255)) != 0 {
		q = z
		goto b
	}
	d = g + 4
	B = int32(*(*uint8)(unsafe.Add(c, uint32(g)+3)))
	if 9 < uint32((B-48)&255) {
		q = d
		goto b
	}
	C = 10
	i = ((l*C+e)*126+A)*C + B
	if uint32((h+112)&255) <= 83 {
		goto q
	}
	switch i - 1726294 {
	case 0:
		a = d
		b = 59277
		goto a
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if uint32(i-1726297) <= 6 {
		goto t
	}
	switch i - 1706275 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if i != 1694675 {
		goto w
	}
	a = d
	b = 59335
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = b
	k = k + 4
	g = a
	goto j
g:
	Q = O
	x = P
	goto l
b:
	a = q
	b = -1
	goto a
m:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	O = k + 4
	P = o
	goto g
e:
	I = 255
	J = e + -64
	if base.B2i32(e == 127)|base.B2i32(6 < uint32((h+95)&I))|base.B2i32(96 < uint32(J&I)) == 0 {
		goto x
	}
	if base.B2i32(e == 127)|base.B2i32(190 < uint32(J&255)) != 0 {
		q = j
		goto b
	}
	L = l*192 + e
	p = L - 24832
	if uint32(p) < 6443 {
		goto c
	}
	n = L - 24768
	if uint32(p) <= 7870 {
		goto y
	}
	if uint32(p) < 16698 {
		goto c
	}
	if uint32(p) <= 16702 {
		goto z
	}
	if 80 < uint32(n-24080) {
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[117]))))
	if N != 0 {
		a = j
		b = N
		goto a
	}
c:
	if base.B2i32(base.B2i32(uint32(h) < 4294967210)|base.B2i32(uint32((h+80)&255) < 72) == 0)&base.B2i32(160 < uint32(e)) != 0 {
		q = j
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(c, uint32(p<<1)+uint32(_consts[118]))))
	a = j
	b = X
	goto a
h:
	if 4294967287 < uint32(h) {
		goto A
	}
	H = -170
B:
	a = j
	b = (H+l)*94 + e + 57183
	goto a
C:
	if uint32((e+1)&255) < 162 {
		goto e
	}
	goto h
f:
	if uint32(h) < 4294967288 {
		goto e
	}
	if 162 <= uint32((e+1)&255) {
		goto h
	}
	goto e
d:
	if uint32((h+86)&255) < 6 {
		goto C
	}
	goto f
n:
	if 83 < uint32((h+112)&255) {
		goto d
	}
	if 47 < uint32(e) {
		goto o
	}
	goto d
p:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	O = k + 4
	P = j
	goto g
q:
	if 2924793 < uint32(i) {
		goto D
	}
	D = i - 1810682
E:
	a = d
	b = D
	goto a
D:
	D = -1
	goto E
r:
	a = d
	b = 59279
	goto a
s:
	a = d
	b = 59278
	goto a
t:
	a = d
	b = i - 1667017
	goto a
w:
	if uint32(i-1706277) <= 1 {
		goto F
	}
	switch i - 1706279 {
	case 0:
		a = d
		b = 59442
		goto a
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
	r = i - 1687218
	if 39419 < uint32(r) {
		q = d
		goto b
	}
	u = 206
	E = 0
J:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	s = E
K:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if u <= s {
		goto L
	}
	v = s + (u - 1)
	F = 1
	w = v >> (uint(F) % 32)
	S = int32(*(*uint16)(unsafe.Add(c, uint32(v&2147483646<<(uint(F)%32))+uint32(_consts[119]))))
	if uint32(r) < uint32(S) {
		goto M
	}
	T = int32(*(*uint16)(unsafe.Add(c, uint32(v<<1|2)+uint32(_consts[119]))))
	if uint32(r&65535) <= uint32(T) {
		G = w
		goto i
	}
	s = w + 1
	goto K
v:
	a = d
	b = 59430
	goto a
u:
	a = d
	b = 59422
	goto a
F:
	a = d
	b = i - 1646842
	goto a
I:
	a = d
	b = 59492
	goto a
H:
	a = d
	b = 59476
	goto a
G:
	a = d
	b = 59459
	goto a
N:
	U = int32(*(*uint16)(unsafe.Add(c, uint32(G<<1)+uint32(_consts[120]))))
	a = d
	b = r + U
	goto a
i:
	goto N
L:
	G = -1
	goto i
M:
	u = w
	E = s
	goto J
A:
	H = -242
	goto B
x:
	if base.I32_extend8_s(e) < 0 {
		goto O
	}
	K = -64
P:
	a = j
	b = l*96 + e + K + 43110
	goto a
O:
	K = -65
	goto P
y:
	if base.B2i32(n == 6563)|base.B2i32(n == 7679)|(base.B2i32(p == 7807)|base.B2i32(4294967282 < uint32(n-7830))) != 0 {
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[121]))))
	a = j
	b = V
	goto a
z:
	W = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[122]))))
	a = j
	b = W
	goto a
}
func Fn20451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, D, g, v, i, E, j, w, k, h, l, F, f, n, G int32
	var x, y, z, A, H, I, e, J, o, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, d, ab, p, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, B, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, C, ay, q, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, r, aP, s, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	if uint32(l0) <= 1119 {
		g = l0<<1 + 43861120
		goto f
	}
	if l0 == 8254 {
		goto p
	}
	t = l0 << 1
	if uint32(l0+-8192) <= 4351 {
		g = t + 43846976
		goto f
	}
	if uint32(l0-19968) <= 20991 {
		g = t + 43832128
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	if l0 < u {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	if D <= l0 {
		goto h
	}
	g = (l0-u)<<1 + 43914048
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if v != 0 {
		j = v
		goto i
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
	if l0 == 65340 {
		goto v
	}
	if l0 != 65293 {
		goto w
	}
	d = 8541
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ab<<8 != 512 {
		goto x
	}
y:
	B = -1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		c = B
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d&255, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 <= au {
		goto d
	}
	c = B
b:
	m.StepsLeft = b
	return c
d:
	c = 0
	goto b
e:
	m.StepsLeft = b
	return -1
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aP<<8 != 1024 {
		goto z
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, r&127, a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 <= a4 {
		goto d
	}
	goto e
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ay != 0 {
		goto A
	}
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, C, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 <= aN {
		goto d
	}
	goto e
l:
	C = 0
	goto k
C:
	if 65535 < uint32(e) {
		r = e
		goto g
	}
	m.StepsLeft = b - 1
	aw = Fn20554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto e
	}
	goto d
m:
	if uint32(e-160) <= 63 {
		goto D
	}
	if 37502 < uint32(e) {
		goto C
	}
	d = e
	goto c
n:
	h = 11553
	l = 43914512
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 11647 {
		goto F
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if l0 == F {
		A = h
		goto o
	}
	h = h + 1
	l = l + 2
	goto E
i:
	w = 32896
	if j&w == w {
		goto n
	}
	k = j & 65535
	if 127 < uint32(k) {
		e = k
		goto m
	}
	C = k
	goto k
h:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto q
	}
	E = base.I32_div_u_s(i&65535, int32(94))
	j = E*162 + i + 32545
	goto i
p:
	r = 65662
	goto g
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
	r = 65628
	goto g
v:
	d = 8512
	goto c
w:
	if l0 != 8741 {
		goto n
	}
	d = 8514
	goto c
G:
	if l0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn20554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto e
	}
	goto d
o:
	if l0 != 0 {
		e = A
		goto m
	}
	goto l
F:
	f = 0
	n = 43915040
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 376 {
		goto G
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if G == l0 {
		x = 65535
		y = 94
		z = base.I32_div_u_s(f&x, y)
		A = (f - z*y + z<<8 + 31009) & x
		goto o
	}
	f = f + 1
	n = n + 2
	goto H
a:
	m.StepsLeft = b
	return 0
D:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if J<<8 != 1280 {
		goto I
	}
J:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e-128, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto e
	}
	goto d
I:
	o = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 27, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		c = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 40, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		c = o
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, 73, T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto J
x:
	p = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, 27, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		c = p
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, 36, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		c = p
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 66, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	goto y
A:
	q = -1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, 27, az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		c = q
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
		c = q
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 66, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto B
z:
	s = -1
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
		c = s
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 40, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = s
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 74, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = s
		goto b
	}
	goto j
	goto j
}
func Fn20494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, T, U, V, W, p, f, d, i, j, k, l, g, h, e int32
	var X, Y, q, x, Z, r, aa, s, y, t, ab, ac, z, A, ad, ae int32
	var af, ag, ah, u, B, ai, aj, ak, al, C, D, am, o, an, ao, ap int32
	var E, aq, F, G, ar, as, at, au, av, H, aw, ax, I, v, J, K int32
	var ay, L, N, O, az, aA, aB, P, aC, Q, R, aD, aE int32
	var w, n int64
	S = m.G0
	b = S - 16
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	V = Fn20312(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = l0
	d = l1
	i = p
	j = int32(uint32(p) >> 4)
	k = int32(uint32(p)>>1) & 7
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = i
	g = j
	h = k
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != 0 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	Q = 1
	R = 255
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&Q | h&R<<(uint(Q)%32) | g&R<<4
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aE
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&1 != 0 {
		goto h
	}
	if e == 38 {
		goto i
	}
	if uint32(e-32) <= 94 {
		goto j
	}
	if 1114112 <= uint32(e) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = 38
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ay)
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + L
	l = L
	goto d
h:
	if uint32(e-32) <= 94 {
		goto l
	}
	y = f + 4
	t = d - 1
	if 1114112 <= uint32(e) {
		goto m
	}
	if 65536 <= uint32(e) {
		goto n
	}
	m.StepsLeft = c - 1
	ak = Fn20312(m, l2, b+12, b+8, 4)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	C = 16
	w = base.I64_extend_i32_u(e | g&255<<(uint(C)%32))
	D = C
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = am
	n = base.I64_extend_i32_u(D+h) & 255
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 6 <= uint64(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = y
	d = t
	i = 1
	j = base.I32_wrap_i64(w)
	k = base.I32_wrap_i64(n)
	goto c
l:
	m.StepsLeft = c - 1
	X = Fn20312(m, l2, b+12, b+8, d+2)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = h & 255
	if x != 0 {
		goto r
	}
	r = q
s:
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
	s = 0
	l = s
	g = s
	h = s
	goto d
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-x)%32)&63)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	r = q + 1
	goto s
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ac
	z = 255
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h&z<<(uint(A)%32) | g&z<<4 | A
	m.StepsLeft = c - 1
	Fn20559(m, e, 13436, l2)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	m.StepsLeft = c - 1
	ag = Fn20312(m, l2, b+12, b+8, t)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = 1
	f = y
	d = t
	i = u & B
	j = int32(uint32(u) >> 4)
	k = int32(uint32(u)>>(uint(B)%32)) & 7
	goto c
n:
	m.StepsLeft = c - 1
	ai = Fn20312(m, l2, b+12, b+8, 7)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	w = base.I64_extend_i32_u(e&1023) | (base.I64_extend_i32_u((e<<6+62914560)&67043328) | base.I64_extend_i32_u(g)&255<<32) | 3623934976
	D = 32
	goto o
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(n+4294967290)%64)))&63)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(an)
	o = o + 1
	n = n - 6
	goto p
i:
	m.StepsLeft = c - 1
	ao = Fn20312(m, l2, b+12, b+8, d+1)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = 11558
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 2
	f = f + 4
	d = d - 1
	i = 0
	j = g
	k = h
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(e)
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + G
	f = f + 4
	d = d - G
	i = 0
	j = g
	k = h
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = as
	m.StepsLeft = c - 1
	Fn20559(m, e, 13436, l2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	H = d - 1
	m.StepsLeft = c - 1
	aw = Fn20312(m, l2, b+12, b+8, H)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	I = 4
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = 1
	f = f + I
	d = H
	i = v & J
	j = int32(uint32(v) >> (uint(I) % 32))
	k = int32(uint32(v)>>(uint(J)%32)) & 7
	goto c
g:
	N = h & 255
	if N != 0 {
		goto t
	}
u:
	if l&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	aA = Fn20312(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	goto e
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-N)%32)&63)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	goto u
}
func Fn20601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, c, F, G, al, r, s, H, I, J, am, K, L, N, O int32
	var an, P, t, ao, ap, Q, n, aq, ar, as, at, u, v, au, av, aw int32
	var R, ax, S, e, o, w, x, ay, d, f, az, aA, aB, i, aC, aD int32
	var h, aE, T, U, V, W, aF, aG, y, aH, j, aI, X, aJ, z, aK int32
	var A, aL, aM, aN, Y, B, aO, Z, p, aP, aa, q, ab, C, aQ, D int32
	var aR, aS, ac, aT, ad, ae, af, ag, aU, g, ah, ai, k, l, aV, aj int32
	var aW int32
	_, _ = aL, aR
	E = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto n
	}
	r = 46127420
	if F == 0 {
		g = r
		goto b
	}
	s = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto o
	}
	I = 1
	if H == I {
		g = r
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn708(m, s, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J != 0 {
		t = J
		goto f
	}
	K = 9
	L = 5
	N = s
	O = I
p:
	m.StepsLeft = b - 1
	Fn691(m, K, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ao != 1 {
		goto r
	}
	Q = 46127424
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	switch n - 67 {
	case 0:
		goto g
	case 1, 2, 3, 5, 7, 8:
		goto d
	case 4:
		g = Q
		goto b
	case 6:
		goto h
	case 9:
		goto i
	default:
	}
	switch n - 99 {
	case 0:
		goto g
	case 1, 2, 3, 5, 7, 8:
		goto d
	case 4:
		g = Q
		goto b
	case 6:
		goto h
	case 9:
		goto i
	default:
	}
	switch n - 80 {
	case 0:
		goto j
	case 1, 2:
		goto d
	case 3:
		goto k
	default:
	}
	switch n - 112 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
d:
	m.StepsLeft = b - 1
	Fn698(m, 1, 9006859, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		g = r
		goto b
	}
	t = P
	goto f
n:
	G = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, G)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		K = G
		L = E
		N = 0
		O = E
		goto p
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn698(m, 1, 9006859, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
i:
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	if R == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, _consts[125]))
	S = 0
	e = S
	o = S
	w = ax
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == R {
		goto u
	}
	if o != 0 {
		goto v
	}
	p = e
w:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	q = Fn23713(m, aa)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto x
	}
	D = q
y:
	m.StepsLeft = b - 1
	aR = Fn5063(m, c+8, D, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ac
	ae = D
	af = aT
z:
	if q != 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	e = ag
	o = o + 1
	w = w + 4
	goto t
h:
	aq = *(*int32)(unsafe.Add(a, _consts[124]))
	ar = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	as = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	u = aq
	v = ar
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	Fn756(m, l1, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = u - 1
	v = v + 4
	goto C
k:
	g = 46127436
	goto b
g:
	g = 46127432
	goto b
j:
	g = 46127428
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
u:
	if e != 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aH
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI&64 != 0 {
		goto E
	}
	X = 262
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto c
D:
	x = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+ay)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == x {
		j = x
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(az) <= uint32(f) {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn5035(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aD & -513
	y = i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	j = y
	goto e
G:
	j = d
	goto e
l:
	m.StepsLeft = b - 1
	h = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(T) {
		goto H
	}
	U = T
I:
	V = U + 1
	if V != 0 {
		goto J
	}
K:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		y = h
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG - 1
	y = h
	goto m
H:
	U = f
	goto I
J:
	W = 16
	base.MemoryCopy(m, h+W, d+W, V)
	goto K
E:
	X = 6
	goto F
v:
	if e == 0 {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < uint32(aK) {
		Y = e
		B = z
		goto M
	}
	A = z
N:
	m.StepsLeft = b - 1
	aL = Fn5063(m, c+8, A, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = aN
	B = A
M:
	aO = 44
	*(*uint8)(unsafe.Add(a, uint32(Y+B+15))) = uint8(aO)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = B
	p = Z
	goto w
L:
	A = 1
	goto N
x:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = ab + q
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) < uint32(aQ) {
		ad = p
		ae = C
		af = ab
		goto z
	}
	D = C
	goto y
A:
	base.MemoryCopy(m, ad+af+16, aa, q)
	goto B
q:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	k = Fn23713(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn5030(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aj = l + 16
	if k != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aj))) = uint8(aW)
	goto c
O:
	base.MemoryCopy(m, aj, ai, k)
	goto P
}
func Fn21418(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, h, o, v, e, w, x, y, p, z int64
	var W, X, Y, c, f, A, q, Z, l, aa, ab, B, C, D, g, d int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, E, F, n, G, ax, H, ay, I, az, aA, aB int32
	var aC, aD, J, K, aE, aF, aG, i, aH, aI, aJ, aK, aL, aM, aN, L int32
	var N, j, O, r, P, Q, R, S, T, aO, aP, aQ, s, U, t, aR int32
	var aS, aT, aU, aV, aW, k int32
	_, _ = an, ap
	u = 0
	if l1 == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto k
	}
	h = 1000000000
l:
	f = l3 & 31
	if l2 < 0 {
		goto m
	}
	if f != 0 {
		goto n
	}
	B = 16
o:
	C = 1
	if uint32(f) <= uint32(C) {
		goto p
	}
	D = f
q:
	g = D
	d = B
	e = l2
c:
	if h < e {
		goto r
	}
	if l4 == -1 {
		goto s
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aE&144 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn21472(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l4 == 14118 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	if l4 != 0 {
		goto x
	}
	N = 8192
y:
	j = d | N
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	O = base.I32_wrap_i64(e) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	r = 0
	P = 2
	if base.B2i32(base.I32_extend8_s(l3) < r)|base.B2i32(uint32(g) < uint32(P))|base.B2i32(uint32(O) < uint32(P)) != 0 {
		k = r
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(S != 255)|base.B2i32(R != 254) != 0 {
		goto z
	}
	T = 2
A:
	m.StepsLeft = b - 1
	aO = Fn21479(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = aQ - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	if s != 0 {
		goto C
	}
D:
	t = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aR+aS))) = uint8(t)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aT+aU+1))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(T)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aW = aV | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aW)
	k = t
e:
	m.StepsLeft = b
	return k
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if W&144 == 0 {
		Y = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Y)
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b - 1
	Fn21419(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
k:
	V = int64(*(*int32)(unsafe.Add(a, uint32(c)+128)))
	h = V
	goto l
m:
	A = 1
	if f != A {
		goto E
	}
	m.StepsLeft = b - 1
	Z = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	g = A
	d = 514
	e = base.I64_extend_i32_u(Z)
	goto c
F:
	l = l1
	o = u
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa|ab == 0 {
		goto H
	}
	v = o + 2
	if v <= h {
		l = l + 2
		o = v
		goto G
	}
	g = f
	d = q
	e = h&9223372036854775806 + 2
	goto c
E:
	q = 514
	if 0 <= h {
		goto F
	}
	g = f
	d = q
	e = u
	goto c
H:
	g = f
	d = q
	e = o
	goto c
n:
	B = 2
	goto o
p:
	D = C
	goto q
r:
	if 4294967293 < uint32(l4-1) {
		goto b
	}
	if l4 == 14118 {
		goto I
	}
	m.StepsLeft = b - 1
	m.T0[l4].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if au&144 != 0 {
		goto J
	}
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aw)
K:
	E = 18
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		k = E
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(F)+280))
	if n == 0 {
		k = E
		goto e
	}
	G = 18
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ax + 1
	m.StepsLeft = b
	return G
I:
	if c == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(ac) <= uint32(l1) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(ad) <= uint32(l1) {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l1) < uint32(af) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l1
	goto b
g:
	aj = *(*int32)(unsafe.Add(a, _consts[126]))
	if aj != 0 {
		goto M
	}
N:
	ar = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if ah == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
L:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l1
	goto b
M:
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 46129364
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ao - al
	ap = 46129400
	aq = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aq - 1
	goto N
J:
	m.StepsLeft = b - 1
	Fn21419(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto K
s:
	if g == 1 {
		goto O
	}
	w = 2
P:
	x = 0
	if l2 < x {
		goto Q
	}
	y = x
R:
	p = y + e
	if p <= 32 {
		goto S
	}
	z = p
T:
	H = base.I32_wrap_i64(z)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H <= ay {
		goto U
	}
	m.StepsLeft = b - 1
	aB = Fn21415(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = aD
W:
	K = base.I32_wrap_i64(p)
	if K == 0 {
		j = d
		goto d
	}
	base.MemoryCopy(m, J, l1, K)
	j = d
	goto d
O:
	w = 1
	goto P
Q:
	y = w
	goto R
S:
	z = 32
	goto T
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aA = az & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aA)
	J = I
	goto W
V:
	m.StepsLeft = b
	return 7
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF == 0 {
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if uint32(aH) <= uint32(l1) {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(aI) <= uint32(l1) {
		L = 128
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+360))
	if uint32(l1) < uint32(aJ) {
		goto f
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+318)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	j = d
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	j = d
	goto d
f:
	aL = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = aM
	goto i
x:
	N = 4096
	goto y
z:
	if base.B2i32(S != 254)|base.B2i32(R != 255) != 0 {
		k = r
		goto e
	}
	T = 3
	goto A
B:
	m.StepsLeft = b
	return 7
C:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, U, U+2, s)
	goto D
}
func Fn21440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, at, o, d, f, r, H, s, i, t, u, I, au, J, av, n int32
	var j, v, K, L, aw, ax, N, O, P, Q, R, S, w, T, U, V int32
	var W, X, x, y, z, e, Y, g, Z, aa, c, ay, az, aA, p, A int32
	var ab, ac, ad, ae, af, aB, ag, aC, aD, ah, ai, aj, aE, aF, ak, aG int32
	var al, aH, aI, aJ, am, aK, aL, aM, B, C, aN, an, D, ao, E, ap int32
	var aO, aq, aP, aQ, aR, aS, aT, F, G, ar, k int32
	var l, h, aU, aV, as int64
	q = 0
	at = m.G0
	o = at - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if f <= q {
		k = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(d)+100))
	i = q
	t = s + 60
	u = f + 7
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = s + i<<5
	au = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(au) < uint32(r) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(av) <= uint32(H) {
		goto b
	}
	n = J
	j = H
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aw) <= 4000 {
		goto j
	}
	N = n + 12
	O = base.I32_rem_u_s(j, int32(125))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if P == 0 {
		goto b
	}
	Q = P
	R = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == j+1 {
		goto d
	}
	S = R + 1
	if S != 125 {
		goto l
	}
	w = 0
m:
	T = *(*int32)(unsafe.Add(a, uint32(N+w<<2)))
	if T != 0 {
		Q = T
		R = w
		goto k
	}
b:
	V = i + 1
	if f <= V {
		goto e
	}
	if (f+(i^-1))&7 != 0 {
		goto n
	}
	z = V
o:
	if uint32(f-i-2) < 7 {
		goto e
	}
	e = s + z<<5
	Y = f - z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e+252))) = g
	*(*int32)(unsafe.Add(a, uint32(e+220))) = g
	*(*int32)(unsafe.Add(a, uint32(e+188))) = g
	*(*int32)(unsafe.Add(a, uint32(e+156))) = g
	*(*int32)(unsafe.Add(a, uint32(e+124))) = g
	*(*int32)(unsafe.Add(a, uint32(e+92))) = g
	*(*int32)(unsafe.Add(a, uint32(e+60))) = g
	*(*int32)(unsafe.Add(a, uint32(e+28))) = g
	Z = Y - 8
	if Z != 0 {
		e = e + 256
		Y = Z
		goto p
	}
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aa != 2 {
		goto q
	}
	B = f
	C = r
r:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aN + 1
	if B <= 0 {
		goto s
	}
	an = 0
	D = 16
	ao = an
	E = an
	ap = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+100))
	aq = aO + D
	aP = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if uint32(C) <= uint32(aP) {
		goto u
	}
	F = E
	G = ap
v:
	ar = ao + 1
	if ar < G {
		D = D + 32
		ao = ar
		E = F
		ap = G
		goto t
	}
	k = F
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return k
w:
	k = 0
	goto a
d:
	U = i + 1
	if U != f {
		i = U
		t = t + 32
		u = u + 7
		goto g
	}
	goto w
i:
	K = base.I32_div_u_s(j, v)
	L = *(*int32)(unsafe.Add(a, uint32(n+K<<2)+12))
	if L != 0 {
		n = L
		j = j - v*K
		goto h
	}
	goto b
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(j)>>3))+12)))
	if int32(uint32(ax)>>(uint(j&7)%32))&1 == 0 {
		goto b
	}
	goto d
l:
	w = S
	goto m
n:
	W = 0
	X = W
	x = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = X - 1
	if W-u&7 != y {
		X = y
		x = x + 32
		goto x
	}
	z = i - y + 1
	goto o
q:
	c = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != 0 {
		goto f
	}
	if aa != 4 {
		goto y
	}
z:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	ac = -1
	ad = aA
	ae = 1020
A:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 44643496
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	aV = *(*int64)(unsafe.Add(a, uint32(d)+168))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = 16711935
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	as = aU * (aV + 4)
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m.StepsLeft = b - 1
	ak = m.T0[aF].(func(*base.Module, int32, int32, int32, int64) int32)(m, ah, o+12, 4, as)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if ak != 0 {
		k = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.StepsLeft = b - 1
	am = m.T0[aJ].(func(*base.Module, int32, int32, int32, int64) int32)(m, al, aD, aH, as+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if am != 0 {
		k = am
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	B = aM
	C = aL
	goto r
B:
	af = 0
	aB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	ag = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, af, c, 8222, af)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if ag != 0 {
		k = ag
		goto a
	}
	goto f
C:
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	if p == 0 {
		goto B
	}
	if p <= 0 {
		goto D
	}
	ab = p
E:
	ac = p
	ad = A
	ae = ab
	goto A
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if az == 0 {
		goto C
	}
	goto z
D:
	ab = 1020
	goto E
c:
	m.StepsLeft = b
	return 0
s:
	k = 0
	goto a
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	aR = Fn21579(m, aQ, C)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	F = aR | E
	G = aT
	goto v
}
func Fn21952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ai, f, g, aj, c, s, O, t, ak, i, u, P, v, w, x int32
	var Q, al, am, R, o, y, S, an, ao, j, p, ap, T, e, z, aq int32
	var A, B, d, U, C, ar, k, D, V, E, F, G, W, as, at, X int32
	var q, H, Y, au, av, r, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, Z, aQ, aa, I, J, aR int32
	var aS, aT, ab, aU, ac, aV, aW, ad, aX, K, aY, L, ae, af, aZ, a0 int32
	var a1, ag, ah, a2, N, l, n int32
	var a3 int64
	_, _ = aJ, aL
	h = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if s == h {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = O - 1
	if O <= 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = t
	u = ak + t<<4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto i
	}
	v = P
	w = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == Q {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[132]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[132]))))
	if al != am {
		goto i
	}
u:
	R = 1
	v = v + R
	w = w + R
	goto s
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p == 0 {
		l = f
		n = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < ap {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if K == 0 {
		l = f
		n = h
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if aY <= 0 {
		l = f
		n = h
		goto c
	}
	L = 20
	ae = K
	af = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+ae)))
	m.StepsLeft = b - 1
	a0 = Fn21798(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		N = f
		goto e
	}
	ag = af + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ag < a2 {
		L = L + 24
		ae = ah
		af = ag
		goto x
	}
	l = f
	n = h
c:
	m.G0 = l + 16
	m.StepsLeft = b
	return n
p:
	j = -1
	goto a
q:
	j = t
	goto a
y:
	j = -1
	goto a
i:
	if i != 0 {
		goto j
	}
	o = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[133]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+s))))
	if y == S {
		goto A
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[132]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[132]))))
	if an != ao {
		goto j
	}
B:
	o = o + 1
	goto z
t:
	if x != 0 {
		goto u
	}
	j = i
	goto a
j:
	if 0 < i {
		i = i - 1
		u = u - 16
		goto r
	}
	goto y
A:
	if y != 0 {
		goto B
	}
	j = 0
	goto a
e:
	l = N
	n = 2
	goto c
v:
	T = p + 8
	e = T
	z = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if aq != 0 {
		goto f
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if A&4 != 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if B&1 != 0 {
		I = A
		J = B
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if d == 0 {
		I = A
		J = B
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = U - 1
	if U <= 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = C
	D = ar + C<<4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V == 0 {
		goto k
	}
	E = V
	F = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == W {
		goto G
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[132]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[132]))))
	if as != at {
		goto k
	}
H:
	X = 1
	E = E + X
	F = F + X
	goto F
f:
	ab = T + z*48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+14)))
	if aU&8 != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if ac == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aV = Fn21515(m, g+4, ac)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		N = f
		goto e
	}
l:
	ad = z + 1
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad < aX {
		e = e + 48
		z = ad
		goto C
	}
	goto w
g:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aS = J | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aS)
	aT = I | 256
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aR
	goto f
d:
	if r != j {
		goto I
	}
	if c == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(ay) <= uint32(d) {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(az) <= uint32(d) {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(aB) {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
h:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	Z = aP | 1024
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(Z)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	aa = aQ | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aa)
	I = Z
	J = aa
	goto g
D:
	r = C
	goto d
K:
	r = -1
	goto d
k:
	if k != 0 {
		goto o
	}
	q = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[133]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
	if H == Y {
		goto M
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[132]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[132]))))
	if au != av {
		goto o
	}
N:
	q = q + 1
	goto L
G:
	if G != 0 {
		goto H
	}
	r = k
	goto d
o:
	if 0 < k {
		k = k - 1
		D = D - 16
		goto E
	}
	goto K
M:
	if H != 0 {
		goto N
	}
	r = 0
	goto d
I:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = a3
	m.StepsLeft = b - 1
	Fn21414(m, aw, 8517773, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		N = f
		goto e
	}
b:
	m.StepsLeft = b
	return 0
m:
	aF = *(*int32)(unsafe.Add(a, _consts[126]))
	if aF != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto h
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aD == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto h
J:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto h
O:
	aG = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = 46129364
	aK = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aK - aH
	aL = 46129400
	aM = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aM - 1
	goto P
}
func Fn22538(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ac, b, s, ad, ae, k, i, af, z, A, t, u, B, C, ag int32
	var ah, D, l, E, n, F, ai, aj, ak, al, am, an, o, f, ao, ap int32
	var G, aq, ar, H, I, as, e, at, au, J, av, aw, ax, ay, az, K int32
	var aA, j, aB, aC, L, aD, N, O, aE, aF, aG, aH, P, aI, aJ, h int32
	var g, Q, aK, R, p, S, aL, T, aM, aN, q, aO, aP, U, aQ, v int32
	var aR, V, W, X, w, aS, x, aT, r, aU, aV, Y, aW, aX, aY, d int32
	var aZ, a0, Z, a1, a2, a3, a4, a5, a6, aa, a7, a8, a9, ab, ba, bb int32
	var bc, bd, be, bf, bg int32
	_, _, _, _, _ = aq, aE, aI, aM, be
	y = 0
	ac = m.G0
	b = ac - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	i = *(*int32)(unsafe.Add(a, _consts[134]))
	if k != i {
		goto k
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	m.StepsLeft = c - 1
	aj = Fn728(m, ai, 8621701, b+16)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	o = 1
m:
	f = s - ae
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao != 0 {
		goto n
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = c - 1
	e = Fn22662(m, I+16, as, b+52, base.B2i32(o == H), 2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	J = e
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.StepsLeft = c - 1
	aw = Fn22653(m, J, av, o, 8, b+88, b+100)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4982(m, e)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	if aw == -1 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	if o != 0 {
		goto r
	}
	if g&128 == 0 {
		v = g
		goto g
	}
	S = 8497173
s:
	aL = *(*int32)(unsafe.Add(a, _consts[135]))
	T = 0
	m.StepsLeft = c - 1
	aM = Fn545(m, aL, T, S, T)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	U = aP - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, q)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	m.StepsLeft = c
	return
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	m.StepsLeft = c - 1
	am = Fn728(m, al, 9010756, b+32)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	o = 0
	goto m
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if af&1 != 0 {
		goto u
	}
	D = k
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(l == i)
	if l == i {
		n = E
		goto d
	}
	if l != 0 {
		D = l
		goto v
	}
	n = E
d:
	F = n
w:
	if F == 0 {
		goto t
	}
	goto l
u:
	z = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if z == 0 {
		goto x
	}
	A = z + 1
	t = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = A - 1
	B = 0
	C = base.B2i32(u != B)
	if u == B {
		n = C
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+288))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+t)))
	if ah != i {
		A = u
		t = t + 4
		goto y
	}
	n = C
	goto d
x:
	F = 0
	goto w
a:
	m.StepsLeft = c
	return
n:
	ap = *(*int32)(unsafe.Add(a, _consts[136]))
	G = 0
	m.StepsLeft = c - 1
	aq = Fn545(m, ap, G, 8729719, G)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = au
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4982(m, j)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	N = *(*int32)(unsafe.Add(a, _consts[135]))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O != 0 {
		goto z
	}
	P = 0
	m.StepsLeft = c - 1
	aI = Fn545(m, N, P, 8770196, P)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	m.StepsLeft = c - 1
	aE = Fn545(m, N, 0, 8524179, b)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn4982(m, aG)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
g:
	if v&256 == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 44667076
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = V + 16
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	aX = Fn4549(m, 8961338, 7, W, X)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	if a0&64 != 0 {
		goto D
	}
	Z = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	a1 = *(*int32)(unsafe.Add(a, _consts[137]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+188))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	Fn3257(m, a2, a3, b+72, b+56)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn4982(m, d)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+237)))
	if a9&1 == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	if bc != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	m.StepsLeft = c - 1
	be = Fn4594(m, 46130000, bd, 4, b+112)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
i:
	bg = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bg
	goto b
r:
	Q = 0
	if base.B2i32(g&64 == Q)|base.B2i32(g&8 == Q) != 0 {
		p = g
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK != 3 {
		p = g
		goto j
	}
	R = g&-97 | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+236)) = uint16(R)
	p = R
j:
	if p&128 != 0 {
		v = p
		goto g
	}
	S = 8497101
	goto s
A:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = aR + 1
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = c - 1
	x = Fn4550(m, 8961338, 7, W, X, w+16, aS)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aU&64 != 0 {
		d = x
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = aV - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		d = x
		goto f
	}
	m.StepsLeft = c - 1
	Fn4982(m, r)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = x
	goto f
D:
	Z = 6
	goto E
F:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+236)))
	bb = ba&65407 | v&128
	*(*uint16)(unsafe.Add(a, uint32(ab)+236)) = uint16(bb)
	goto i
}
func Fn23267(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, C, b, i, j, k, D, E, F, G, H, I, h, J, l, K int32
	var L, N, O, P, Q, n, o, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, p, ad, ae, af, q, r, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, s, au, t, av, u, aw, ax, ay, v int32
	var w, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, x int32
	var y, f, aN, aO, z, aP, d, aQ, aR, aS, A, aT, aU, aV, B int32
	var g int64
	e = 0
	C = m.G0
	b = C - 288
	m.G0 = b
	i = b + 232
	j = 48
	base.MemoryFill(m, i, e, j)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	k = b + 160
	base.MemoryFill(m, k, e, j)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b+112))) = k
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 284
	m.StepsLeft = c - 1
	F = Fn723(m, D, 9010819, b+96)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	h = b + 208
	m.StepsLeft = c - 1
	Fn727(m, h)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = b + 136
	m.StepsLeft = c - 1
	Fn727(m, l)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	m.StepsLeft = c - 1
	O = Fn723(m, L, 8838958, b - -64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	p = b + 136
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 160
	m.StepsLeft = c - 1
	ad = Fn723(m, ab, 9010813, b+32)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 128
	m.StepsLeft = c - 1
	as = Fn723(m, aq, 8838953, b+16)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn727(m, b+208)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, b+136)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 120
	m.StepsLeft = c - 1
	aL = Fn728(m, aJ, 8389570, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if base.B2i32(y == 1)|base.B2i32(y == 6) == 0 {
		goto h
	}
i:
	z = 3
j:
	m.StepsLeft = c - 1
	Fn697(m, z, 8614744, 0)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = b + 288
	m.StepsLeft = c
	return
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if aQ == 1 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn23268(m, d+12, b+208)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn23268(m, d+32, b+136)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(B)+20)) = 15105
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = 15104
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+284))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I - 280
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = 0
	m.StepsLeft = c - 1
	Fn23443(m, o, 8192, 8934911, o)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[40]))
	if S != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(n-272)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.StepsLeft = c - 1
	X = Fn23266(m, 3, V, W, b+136)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn727(m, b+208)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, b+136)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = c - 1
	Fn727(m, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, l)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	d = n - 280
	goto c
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	r = 0
	m.StepsLeft = c - 1
	Fn23443(m, r, 8192, 8934911, r)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	if ah != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q-272)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.StepsLeft = c - 1
	am = Fn23266(m, 2, ak, al, b+208)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn727(m, b+208)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, b+136)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn727(m, b+208)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, p)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	d = q - 280
	goto c
g:
	s = b + 208
	m.StepsLeft = c - 1
	Fn727(m, s)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = b + 136
	m.StepsLeft = c - 1
	Fn727(m, t)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = c - 1
	Fn23443(m, u, 8192, 8934911, u)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	w = v - 272
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.StepsLeft = c - 1
	aB = Fn23266(m, 2, az, aA, s)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.StepsLeft = c - 1
	aF = Fn23266(m, 3, aD, aE, t)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
	d = v - 280
	goto c
h:
	f = 0
	m.StepsLeft = c - 1
	aN = Fn790(m, x, f, f, f, f, f)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		z = 2
		goto j
	}
	goto i
k:
	m.StepsLeft = c - 1
	Fn727(m, b+208)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, b+136)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = c - 1
	Fn4521(m, A, 8642309, A)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, cA, i, x, y, z, cB, u, j, R, au, N, cC, g, a3, ao int32
	var s, e, cD, A, av, cE, cF, S, a4, a5, a6, a7, a8, aw, T, B int32
	var U, a9, ba, bb, bc, n, bd, be, cG, cH, cI, cJ, ax, ay, c, k int32
	var V, cK, cL, cM, bf, cN, bg, bh, cO, cP, ap, W, C, az, cQ, cR int32
	var X, bi, bj, bk, bl, bm, aA, Y, D, Z, bn, bo, o, bp, bq, cS int32
	var cT, cU, cV, aB, aC, v, aD, br, bs, bt, cW, aE, bu, bv, O, aF int32
	var bw, bx, by, cX, E, aG, cY, bz, bA, bB, cZ, c0, bC, bD, bE, bF int32
	var c1, c2, aa, aq, bG, bH, aH, c3, bI, bJ, c4, bK, bL, ar, ab, ac int32
	var F, aI, c5, c6, ad, bM, bN, bO, bP, bQ, G, ae, aJ, af, bR, bS int32
	var p, bT, bU, c7, c8, c9, da, aK, aL, bV, bW, db, aM, P, bX, dc int32
	var h, bY, as, t, f, dd, H, aN, de, df, ag, bZ, b0, b1, b2, b3 int32
	var aO, ah, I, ai, b4, b5, b6, b7, q, b8, b9, dg, dh, di, dj, aP int32
	var aQ, d, l, aj, dk, dl, dm, ca, dn, cb, cc, do, dp, at, ak, J int32
	var aR, dq, dr, al, cd, ce, cf, cg, ch, aS, am, K, an, ci, cj, r int32
	var ck, cl, ds, dt, du, dv, aT, aU, w, aV, cm, cn, co, dw, aW, cp int32
	var cq, Q, aX, cr, cs, ct, dx, L, aY, dy, cu, cv, cw, aZ, cx, cy int32
	var cz, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, cL, cO, cQ, cT, c5, c8, de, dh, dl, do, dq, dt
	a2 = 0
	if l0 == a2 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	i = (l1 + 19) & -16
y:
	x = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y & -8
	if y&3 == 0 {
		goto z
	}
	u = l0 - 8
	j = u + z
	if uint32(i) <= uint32(z) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[140]))
	if cZ == j {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[141]))
	if c1 == j {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar&2 != 0 {
		goto g
	}
	ab = ar&-8 + z
	if uint32(ab) < uint32(i) {
		goto g
	}
	ac = ab - i
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ar) <= 255 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F != j {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bN != 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bO == 0 {
		goto G
	}
	bP = bO
	bQ = j + 16
H:
	ae = bP
	af = bQ
	G = ae
	aJ = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bR != 0 {
		ae = bR
		af = G + 20
		G = ae
		aJ = af
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bS != 0 {
		ae = bS
		af = G + 16
		G = ae
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	p = G
q:
	if ad == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bU = bT << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142])))
	if c7 == j {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if j == da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = p
K:
	if p == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = p
h:
	if uint32(ac) <= 15 {
		goto O
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&aM | 2
	P = i + u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac | 3
	bX = u + ab
	dc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dc | aM
	h = P + ac
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bY&aM != 0 {
		d = P
		l = ac
		goto a
	}
	if bY&2 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	t = as + ac
	f = P - as
	dd = *(*int32)(unsafe.Add(a, _consts[141]))
	if f != dd {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = 3
	if b6&b7 != b7 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6 & -2
	*(*int32)(unsafe.Add(a, _consts[143])) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 1
c:
	m.StepsLeft = b
	return l0
v:
	m.StepsLeft = b - 1
	cA = Fn23725(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cA
w:
	*(*int32)(unsafe.Add(a, _consts[71])) = 48
	m.StepsLeft = b
	return 0
x:
	i = 16
	goto y
j:
	m.StepsLeft = b
	return a1
g:
	m.StepsLeft = b - 1
	aZ = Fn23725(m, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&3 != 0 {
		goto R
	}
	cy = -8
S:
	cz = cy + cx&-8
	if uint32(cz) < uint32(l1) {
		goto T
	}
	a0 = l1
U:
	if a0 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn23726(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = aZ
	goto j
z:
	if base.B2i32(uint32(i) < 256)|base.B2i32(uint32(z) <= uint32(i)) != 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(z-i) <= uint32(cB<<1) {
		a1 = l0
		goto j
	}
	goto g
A:
	R = z - i
	if uint32(R) < 16 {
		a1 = l0
		goto j
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&au | 2
	N = i + u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R | 3
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC | au
	g = N + R
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a3&au != 0 {
		c = N
		k = R
		goto b
	}
	if a3&2 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ao + R
	e = N - ao
	cD = *(*int32)(unsafe.Add(a, _consts[141]))
	if e != cD {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = 3
	if bb&bc != bc {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb & -2
	*(*int32)(unsafe.Add(a, _consts[143])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
d:
	m.StepsLeft = b
	return l0
k:
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
Z:
	if uint32(v) <= 255 {
		goto aa
	}
	if uint32(v) <= 16777215 {
		goto ab
	}
	O = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = O << 2
	bw = *(*int32)(unsafe.Add(a, _consts[145]))
	bx = int32(1) << (uint(O) % 32)
	if bw&bx == 0 {
		goto ad
	}
	if O != 31 {
		goto ae
	}
	by = 0
af:
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[142])))
	E = cX
	aG = v << (uint(by) % 32)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cY&-8 == v {
		goto ah
	}
	bz = E + int32(uint32(aG)>>29)&4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bA != 0 {
		E = bA
		aG = aG << 1
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
l:
	if S == 0 {
		c = e
		k = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = bd << 2
	cG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[142])))
	if cG == e {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == cJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = n
ak:
	if n == 0 {
		c = e
		k = s
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax != 0 {
		goto am
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay == 0 {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = n
	c = e
	k = s
	goto b
ao:
	n = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	c = e
	k = s
	goto b
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ao) <= 255 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != A {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == 0 {
		goto ao
	}
	a7 = a6
	a8 = e + 16
at:
	T = a8
	U = a7
	aw = T
	B = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a9 != 0 {
		T = B + 20
		U = a9
		aw = T
		B = U
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ba != 0 {
		T = B + 16
		U = ba
		aw = T
		B = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	n = B
	goto l
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != av {
		goto ap
	}
	cE = 62912504
	cF = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = cF & base.I32_rotl(int32(-2), int32(uint32(ao)>>3))
	c = e
	k = s
	goto b
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a4
	n = A
	goto l
as:
	a7 = a5
	a8 = e + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[142]))) = n
	if n != 0 {
		goto al
	}
	cH = 62912508
	cI = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = cI & base.I32_rotl(int32(-2), bd)
	c = e
	k = s
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = n
	goto an
e:
	*(*int32)(unsafe.Add(a, uint32(c+W))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W | 1
	if c != bh {
		v = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = W
	goto d
m:
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = bp << 2
	cS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[142])))
	if cS == g {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if g == cV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
aw:
	if o == 0 {
		goto e
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB != 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = o
	goto e
aA:
	o = 0
	goto m
Y:
	cK = *(*int32)(unsafe.Add(a, _consts[140]))
	if cK == g {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, _consts[141]))
	if bh == g {
		goto aC
	}
	W = V&-8 + k
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) <= 255 {
		goto aD
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != g {
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bj != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bk == 0 {
		goto aA
	}
	bl = bk
	bm = g + 16
aG:
	Y = bm
	Z = bl
	aA = Y
	D = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bn != 0 {
		Y = D + 20
		Z = bn
		aA = Y
		D = Z
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bo != 0 {
		Y = D + 16
		Z = bo
		aA = Y
		D = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	o = D
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	cL = 62912516
	cM = *(*int32)(unsafe.Add(a, _consts[147]))
	bf = cM + k
	*(*int32)(unsafe.Add(a, _consts[147])) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf | 1
	cN = *(*int32)(unsafe.Add(a, _consts[141]))
	if c != cN {
		goto k
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = bg
	*(*int32)(unsafe.Add(a, _consts[141])) = bg
	goto d
aC:
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	cO = 62912512
	cP = *(*int32)(unsafe.Add(a, _consts[143]))
	ap = cP + k
	*(*int32)(unsafe.Add(a, _consts[143])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap | 1
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = ap
	goto d
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az != C {
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = C
		goto e
	}
	cQ = 62912504
	cR = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = cR & base.I32_rotl(int32(-2), int32(uint32(V)>>3))
	goto e
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	o = C
	goto m
aF:
	bl = bj
	bm = g + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[142]))) = o
	if o != 0 {
		goto ax
	}
	cT = 62912508
	cU = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = cU & base.I32_rotl(int32(-2), bp)
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = o
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = o
	goto az
aa:
	aD = v & 248
	br = aD + 62912544
	bs = *(*int32)(unsafe.Add(a, _consts[146]))
	bt = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if bs&bt == 0 {
		goto aH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[148])))
	aE = cW
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[148]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	goto d
aH:
	*(*int32)(unsafe.Add(a, _consts[146])) = int32(int64(bt) | int64(bs))
	aE = br
	goto aI
ab:
	bu = base.I32_clz(int32(uint32(v) >> 8))
	bv = 1
	O = int32(uint32(v)>>(uint(38-bu)%32))&bv | bu<<(uint(bv)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[142]))) = c
	*(*int32)(unsafe.Add(a, _consts[145])) = int32(int64(bw) | int64(bx))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF + 62912808
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ae:
	by = 25 - int32(uint32(O)>>1)
	goto af
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	goto k
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[147]))
	bC = c0 + z
	if uint32(bC) <= uint32(i) {
		goto g
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bD | 2
	bE = i + u
	*(*int32)(unsafe.Add(a, _consts[140])) = bE
	bF = bC - i
	*(*int32)(unsafe.Add(a, _consts[147])) = bF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bF | bD
	m.StepsLeft = b
	return l0
C:
	c2 = *(*int32)(unsafe.Add(a, _consts[143]))
	aa = c2 + z
	if uint32(aa) < uint32(i) {
		goto g
	}
	aq = aa - i
	if 16 <= uint32(aq) {
		goto aJ
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bI | aa | 2
	bJ = aa + u
	c4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c4 | bI
	bK = 0
	bL = a2
aK:
	*(*int32)(unsafe.Add(a, _consts[141])) = bL
	*(*int32)(unsafe.Add(a, _consts[143])) = bK
	m.StepsLeft = b
	return l0
aJ:
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bG | 2
	bH = i + u
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aq | bG
	aH = aa + u
	*(*int32)(unsafe.Add(a, uint32(aH))) = aq
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c3 & -2
	bK = aq
	bL = bH
	goto aK
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI != F {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = F
		goto h
	}
	c5 = 62912504
	c6 = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = c6 & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	goto h
E:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bM
	p = F
	goto q
G:
	p = 0
	goto q
F:
	bP = bN
	bQ = j + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142]))) = p
	if p != 0 {
		goto L
	}
	c8 = 62912508
	c9 = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = c9 & base.I32_rotl(int32(-2), bT)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = p
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = p
	goto N
O:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bV | ab | 2
	bW = u + ab
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | bV
	m.StepsLeft = b
	return l0
i:
	goto c
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aM:
	if uint32(w) <= 255 {
		goto aN
	}
	if uint32(w) <= 16777215 {
		goto aO
	}
	Q = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aX = Q << 2
	cr = *(*int32)(unsafe.Add(a, _consts[145]))
	cs = int32(1) << (uint(Q) % 32)
	if cr&cs == 0 {
		goto aQ
	}
	if Q != 31 {
		goto aR
	}
	ct = 0
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[142])))
	L = dx
	aY = w << (uint(ct) % 32)
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dy&-8 == w {
		goto aU
	}
	cu = L + int32(uint32(aY)>>29)&4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		L = cv
		aY = aY << 1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cu+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto c
n:
	if ag == 0 {
		d = f
		l = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b9 = b8 << 2
	dg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[142])))
	if dg == f {
		goto aV
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if f == dj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
aX:
	if q == 0 {
		d = f
		l = t
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aP != 0 {
		goto aZ
	}
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	d = f
	l = t
	goto a
a1:
	q = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	d = f
	l = t
	goto a
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) <= 255 {
		goto a3
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != H {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto a1
	}
	b2 = b1
	b3 = f + 16
a6:
	ah = b3
	ai = b2
	aO = ah
	I = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if b4 != 0 {
		ah = I + 20
		ai = b4
		aO = ah
		I = ai
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b5 != 0 {
		ah = I + 16
		ai = b5
		aO = ah
		I = ai
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	q = I
	goto n
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aN {
		goto a2
	}
	de = 62912504
	df = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = df & base.I32_rotl(int32(-2), int32(uint32(as)>>3))
	d = f
	l = t
	goto a
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bZ
	q = H
	goto n
a5:
	b2 = b0
	b3 = f + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[142]))) = q
	if q != 0 {
		goto aY
	}
	dh = 62912508
	di = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = di & base.I32_rotl(int32(-2), b8)
	d = f
	l = t
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = q
	goto a0
f:
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak | 1
	if d != cc {
		w = ak
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = ak
	goto c
o:
	if al == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cl = ck << 2
	ds = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[142])))
	if ds == h {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == dv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
a9:
	if r == 0 {
		goto f
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT != 0 {
		goto bb
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aU == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = r
	goto f
bd:
	r = 0
	goto o
aL:
	dk = *(*int32)(unsafe.Add(a, _consts[140]))
	if dk == h {
		goto be
	}
	cc = *(*int32)(unsafe.Add(a, _consts[141]))
	if cc == h {
		goto bf
	}
	ak = aj&-8 + l
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aj) <= 255 {
		goto bg
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if J != h {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ce != 0 {
		goto bi
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cf == 0 {
		goto bd
	}
	cg = cf
	ch = h + 16
bj:
	am = ch
	an = cg
	aS = am
	K = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ci != 0 {
		am = K + 20
		an = ci
		aS = am
		K = an
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 0 {
		am = K + 16
		an = cj
		aS = am
		K = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	r = K
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[140])) = d
	dl = 62912516
	dm = *(*int32)(unsafe.Add(a, _consts[147]))
	ca = dm + l
	*(*int32)(unsafe.Add(a, _consts[147])) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca | 1
	dn = *(*int32)(unsafe.Add(a, _consts[141]))
	if d != dn {
		goto i
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = cb
	*(*int32)(unsafe.Add(a, _consts[141])) = cb
	goto c
bf:
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	do = 62912512
	dp = *(*int32)(unsafe.Add(a, _consts[143]))
	at = dp + l
	*(*int32)(unsafe.Add(a, _consts[143])) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at | 1
	*(*int32)(unsafe.Add(a, uint32(d+at))) = at
	goto c
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aR != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = J
		goto f
	}
	dq = 62912504
	dr = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = dr & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto f
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cd
	r = J
	goto o
bi:
	cg = ce
	ch = h + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[142]))) = r
	if r != 0 {
		goto ba
	}
	dt = 62912508
	du = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = du & base.I32_rotl(int32(-2), ck)
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = r
	goto bc
aN:
	aV = w & 248
	cm = aV + 62912544
	cn = *(*int32)(unsafe.Add(a, _consts[146]))
	co = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cn&co == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[148])))
	aW = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[148]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	goto c
bk:
	*(*int32)(unsafe.Add(a, _consts[146])) = int32(int64(co) | int64(cn))
	aW = cm
	goto bl
aO:
	cp = base.I32_clz(int32(uint32(w) >> 8))
	cq = 1
	Q = int32(uint32(w)>>(uint(38-cp)%32))&cq | cp<<(uint(cq)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[142]))) = d
	*(*int32)(unsafe.Add(a, _consts[145])) = int32(int64(cr) | int64(cs))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 62912808
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto c
aR:
	ct = 25 - int32(uint32(Q)>>1)
	goto aS
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	goto i
Q:
	m.StepsLeft = b
	return 0
R:
	cy = -4
	goto S
T:
	a0 = cz
	goto U
V:
	base.MemoryCopy(m, aZ, l0, a0)
	goto W
}
func Fn23810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, al, L, k, A, N, am, c, an, ao, ap, aq, O, ar, as, at int32
	var s, l, t, j, au, av, aw, ax, ay, P, az, g, aA, aB, Q, aC int32
	var R, aD, S, T, aE, aF, aG, aH, B, U, C, d, aI, V, aJ, aK int32
	var D, E, e, aL, W, X, aM, aN, Y, n, u, Z, aO, aP, aQ, aR int32
	var aS, aa, ab, aT, aU, aV, aW, aX, aY, aZ, ac, F, G, H, a0, a1 int32
	var ad, a2, h, i, ae, af, a3, f, a4, a5, a6, v, w, x, ag, ah int32
	var y, a7, a8, a9, ba, I, J, bb, ai, bc, aj, bd, ak, o, r, p int32
	var be, bf, bg, bh, K, bi, z int32
	var bj int64
	q = 0
	al = m.G0
	L = 16
	k = al - L
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = l5
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = q
	A = k + 12
	N = k + 8
	am = m.G0
	c = am - 1104
	m.G0 = c
	m.StepsLeft = a - 1
	an = Fn6335(m, l0, c+L, 24)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 24 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	m.StepsLeft = a - 1
	as = Fn11118(m, c+12, A, c+8, c+4)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		z = q
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = s + l
	m.StepsLeft = a - 1
	j = Fn11754(m, t, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	m.StepsLeft = a - 1
	av = Fn6335(m, l0, j, t)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != t {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = j
	m.StepsLeft = a - 1
	g = Fn8547(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	if s == 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aG = Fn7166(m, c+48, 1024, 0, l2)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = aG
p:
	if B < 0 {
		goto q
	}
	C = 0
	m.StepsLeft = a - 1
	d = Fn11754(m, l+8, 9059171, C)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	aJ = Fn11120(m, c+1072, j, s, c+48, B, l3, l4)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		h = d
		i = C
		goto b
	}
	D = s + j
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = D
	if uint32(l) < 8 {
		goto s
	}
	bj = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(d))) = bj
	E = D + 8
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = E
	m.StepsLeft = a - 1
	e = Fn8571(m, l3, 8930787, l4)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	X = c + 1072
	m.StepsLeft = a - 1
	aM = Fn8564(m, g, e, X, 0)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		h = d
		i = e
		goto b
	}
	Y = 8
	n = d + Y
	u = c + 44
	Z = l - Y
	m.StepsLeft = a - 1
	aO = Fn8557(m, g, n, u, E, Z)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		h = d
		i = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	aR = Fn8561(m, g, n+aQ, u)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		h = d
		i = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(n)))
	if base.B2i32(aa == 843141970)|base.B2i32(aa == 844321604) != 0 {
		goto f
	}
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(c)+1084)) = ab
	*(*int64)(unsafe.Add(b, uint32(c)+1077)) = 0
	m.StepsLeft = a - 1
	aT = Fn8564(m, g, e, X, ab)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		h = d
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	aV = Fn8557(m, g, n, u, E, Z)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		h = d
		i = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	aY = Fn8561(m, g, n+aX, u)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		h = d
		i = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(n)))
	if base.B2i32(ac == 843141970)|base.B2i32(ac == 844321604) != 0 {
		goto f
	}
	F = d
	G = e
	H = 101
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402558)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, H, ad, ad)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = F
	i = G
b:
	o = h
	r = i
	p = 0
c:
	m.StepsLeft = a - 1
	Fn8548(m, g)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8546(m, r)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if o == 0 {
		K = p
		goto h
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+1072, 20)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = p
h:
	m.StepsLeft = a - 1
	Fn11760(m, j, t, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = K
d:
	m.G0 = c + 1104
	m.G0 = k + 16
	m.StepsLeft = a
	return z
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562358)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, 124, O, O)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = q
	goto d
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562358)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, 124, P, P)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = q
	goto h
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, Q, 8402558)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, 524294, R, R)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = 0
	o = Q
	r = S
	p = S
	goto c
i:
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	a4 = *(*int32)(unsafe.Add(b, uint32(c+1100)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = a4
	m.StepsLeft = a - 1
	a5 = Fn11111(m, f+12, l, f+4, f+8, A, N)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		J = 122
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+8))
	w = int32(uint32(v+7) >> 3)
	x = *(*int32)(unsafe.Add(b, uint32(N)))
	ag = *(*int32)(unsafe.Add(b, uint32(A)))
	if ag != 0 {
		goto u
	}
	if x != 0 {
		y = w + 4
		goto e
	}
	ah = 4
	y = int32(uint32(v+15)>>(uint(ah)%32))*5 + w<<1 + ah
e:
	if uint32(l-16) < uint32(y) {
		J = 123
		goto j
	}
	if ag == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	a9 = Fn11114(m, f+12, v, x)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	I = a9
w:
	if I != 0 {
		ak = I
		goto x
	}
	J = 110
j:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ai, 8402882)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, J, aj, aj)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = ai
x:
	m.G0 = f + 16
	o = ae
	r = af
	p = ak
	goto c
n:
	T = 0
	ae = T
	af = T
	goto i
f:
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = d
	ae = d
	af = e
	goto i
o:
	m.StepsLeft = a - 1
	aE = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+48, 1024, 0, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = aE
	goto p
q:
	U = 0
	F = U
	G = U
	H = 104
	goto g
r:
	V = 0
	o = V
	r = C
	p = V
	goto c
s:
	F = d
	G = 0
	H = 125
	goto g
t:
	W = 0
	o = d
	r = W
	p = W
	goto c
u:
	if x != 0 {
		y = w*3 + 44
		goto e
	}
	y = w<<1 - -64
	goto e
v:
	m.StepsLeft = a - 1
	a7 = Fn11113(m, f+12, v, x)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	I = a7
	goto w
}
