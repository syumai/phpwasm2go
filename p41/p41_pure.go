//go:build !arm64 && !amd64

package p41

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p35"
	"unsafe"
)

func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, q, J, x, y, aw, ax, r, ay, az, aA, e, aB, aC, h, aD int32
	var aE, aF, aG, aH, aI, K, aJ, L, aK, aL, c, aM, N, aN, aO, aP int32
	var aQ, i, O, P, aR, z, aS, aT, Q, s, aU, aV, j, R, S, aW int32
	var A, aX, aY, T, f, aZ, k, t, a0, l, U, V, a1, B, a2, a3 int32
	var W, a4, a5, a6, a7, a8, d, a9, g, ba, bb, n, X, Y, bc, C int32
	var bd, be, Z, aa, bf, bg int32
	var u, bh, bi, ab, D, ac, E, F, ad, v, bj, bk, bl, bm, bn, o int64
	var bo, bp, G, bq, H, ae, br, bs, bt, af, I, bu, ag, bv, bw, bx int64
	var by, bz, bA, bB, p, bC, bD, bE, bF, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, w, bG, bH int64
	_, _, _, _, _ = aF, aT, aY, a3, be
	av = m.G0
	q = av - 16
	m.G0 = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J - 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r-8))))
	if ay == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aB == 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	L = 0
	m.StepsLeft = b - 1
	Fn9110(m, L, 2, 8591677, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return
g:
	aw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn1863(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn1863(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
l:
	aL = *(*int32)(unsafe.Add(a, uint32(r-12)))
	if aL == 2 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn2073(m, y)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, d+72, int32(0), int32(104))
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto n
	}
	ai = 0 - ah
o:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto p
	}
	ak = 0 - aj
q:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if g != 0 {
		goto r
	}
	am = 0 - al
s:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if g != 0 {
		goto t
	}
	ao = 0 - an
u:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if g != 0 {
		goto v
	}
	aq = 0 - ap
w:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if g != 0 {
		goto x
	}
	as = 0 - ar
y:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	if g != 0 {
		goto z
	}
	au = 0 - at
A:
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = au
	m.StepsLeft = b - 1
	Fn2089(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = m.G0
	n = bb - 16
	m.G0 = n
	w = *(*int64)(unsafe.Add(a, uint32(d)+176))
	X = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch bc - 1 {
	case 0, 1:
		goto B
	case 2:
		goto C
	default:
	}
	m.StepsLeft = b - 1
	Fn2092(m, d, w)
	a = m.M
	b = m.StepsLeft
c:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	aa = d
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn2071(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aC == 0 {
		goto l
	}
	goto j
k:
	m.StepsLeft = b - 1
	h = Fn10193(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 16
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aF = Fn10176(m, aE, 0, 8591671, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	c = Fn2073(m, y)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aN == N {
		goto E
	}
F:
	base.MemoryCopy(m, c+72, e, int32(104))
	m.StepsLeft = b - 1
	Fn2089(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	u = *(*int64)(unsafe.Add(a, uint32(c)+176))
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aR - 1 {
	case 0, 1:
		goto G
	case 2:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	Fn2092(m, c, u)
	a = m.M
	b = m.StepsLeft
d:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	m.G0 = i + 16
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if a6 == 3 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	aa = c
	goto D
L:
	s = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto M
	}
	D = 0 - ab
N:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto O
	}
	E = 0 - ac
P:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto Q
	}
	ad = 0 - F
R:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ad
	if base.B2i32(D|(F|E) == 0) == 0 {
		goto S
	}
T:
	if s != 0 {
		goto U
	}
	v = 1
V:
	bj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if bj == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	f = Fn2075(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = f + 48
	t = f + 40
	G = *(*int64)(unsafe.Add(a, uint32(k)))
	if G < 0 {
		goto X
	}
	I = G
Y:
	if 1000000 <= uint64(I) {
		goto Z
	}
aa:
	by = *(*int64)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int64)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+176))
	p = bB - v*(bz*60+by*3600+bA)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch a1 - 1 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	m.StepsLeft = b - 1
	Fn2092(m, c, p)
	a = m.M
	b = m.StepsLeft
e:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	m.G0 = l + 16
	bE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bE - bF*v
	m.StepsLeft = b - 1
	Fn2087(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2089(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1466(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
ad:
	m.StepsLeft = b - 1
	Fn2087(m, c)
	a = m.M
	b = m.StepsLeft
	goto I
E:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aO == 0 {
		goto L
	}
	goto F
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aT = Fn2060(m, u, aS, i+12, z, z)
	a = m.M
	b = m.StepsLeft
	bh = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn2092(m, c, bh+bi)
	a = m.M
	b = m.StepsLeft
	goto d
G:
	m.StepsLeft = b - 1
	Fn2092(m, c, base.I64_extend_i32_s(O*3600)+(u+base.I64_extend_i32_s(P)))
	a = m.M
	b = m.StepsLeft
	goto d
M:
	D = ab
	goto N
O:
	E = ac
	goto P
Q:
	ad = F
	goto R
S:
	m.StepsLeft = b - 1
	Fn2089(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto T
U:
	v = -1
	goto V
W:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+176))
	o = bn - v*(bl*60+bk*3600+bm)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	aV = m.G0
	j = aV - 16
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aW - 1 {
	case 0, 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = b - 1
	Fn2092(m, c, o)
	a = m.M
	b = m.StepsLeft
f:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	m.G0 = j + 16
	goto ad
af:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	aX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aY = Fn2060(m, o, aX, j+12, A, A)
	a = m.M
	b = m.StepsLeft
	bo = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bp = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn2092(m, c, bo+bp)
	a = m.M
	b = m.StepsLeft
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2092(m, c, base.I64_extend_i32_s(R*3600)+(o+base.I64_extend_i32_s(S)))
	a = m.M
	b = m.StepsLeft
	goto f
X:
	bq = *(*int64)(unsafe.Add(a, uint32(t)))
	H = -1
	ae = 1000000
	br = base.I64_div_u_s(G^H, ae)
	*(*int64)(unsafe.Add(a, uint32(t))) = bq + (br ^ H)
	bs = *(*int64)(unsafe.Add(a, uint32(k)))
	bt = base.I64_rem_s(bs^H, ae)
	af = 999999 - bt
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	I = af
	goto Y
Z:
	bu = *(*int64)(unsafe.Add(a, uint32(t)))
	ag = 1000000
	bv = base.I64_div_u_s(I, ag)
	*(*int64)(unsafe.Add(a, uint32(t))) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)))
	bx = base.I64_rem_s(bw, ag)
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
	goto aa
ac:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	a3 = Fn2060(m, p, a2, l+12, B, B)
	a = m.M
	b = m.StepsLeft
	bC = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bD = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn2092(m, c, bC+bD)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	m.StepsLeft = b - 1
	Fn2092(m, c, base.I64_extend_i32_s(U*3600)+(p+base.I64_extend_i32_s(V)))
	a = m.M
	b = m.StepsLeft
	goto e
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn2096(m, c, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
n:
	ai = ah
	goto o
p:
	ak = aj
	goto q
r:
	am = al
	goto s
t:
	ao = an
	goto u
v:
	aq = ap
	goto w
x:
	as = ar
	goto y
z:
	au = at
	goto A
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	bd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	be = Fn2060(m, w, bd, n+12, C, C)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn2092(m, d, bG+bH)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	Fn2092(m, d, base.I64_extend_i32_s(X*3600)+(w+base.I64_extend_i32_s(Y)))
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, g2, c, i, g3, g4, g5, dd, aC, g6, de, df, dg, z, g7, g8 int32
	var g9, aD, ha, dh, di, hb, dj, dk, f, x, hc, dl, hd, dm, he, hf int32
	var dn, do, dp, r, dq, dr, ds, s, aE, dt, aF, aG, aH, V, du, aI int32
	var aJ, hg, dv, dw, dx, hh, hi, aK, W, hj, X, dy, hk, hl, hm, aL int32
	var aM, dz, dA, dB, dC, hn, ho, dD, hp, hq, A, Y, hr, d, dE, aN int32
	var dF, dG, aO, aP, aQ, Z, dH, aR, aS, hs, dI, ht, dJ, hu, hv, hw int32
	var hx, dK, dL, hy, hz, hA, aT, aU, n, dM, hB, dN, hC, aV, dO, dP int32
	var hD, dQ, aW, aa, aX, aY, dR, dS, ab, ac, hE, F, hF, dT, dU, hG int32
	var hH, hI, dV, dW, ad, dX, aZ, dY, a0, a1, a2, ae, dZ, a3, a4, d0 int32
	var d1, a5, hJ, a6, d2, d3, hK, hL, hM, hN, hO, hP, a7, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var d4, h9, d5, d6, ia, ib, ic, a8, a9, id, ie, ig, ih, ii, ij, ik int32
	var d7, il, im, in, io, ip, iq, ir, is, it, iu, d8, ba, iv, iw, ix int32
	var iy, iz, d9, iA, iB, iC, iD, iE, iF, ea, bb, iG, iH, iI, eb, iJ int32
	var G, af, iK, t, iL, ec, iM, iN, iO, bc, H, iP, I, ag, iQ, u int32
	var iR, ed, iS, ee, iT, iU, iV, ef, iW, iX, iY, iZ, J, bd, eg, eh int32
	var i0, ei, ej, be, ek, bf, K, L, bg, i1, i2, el, em, en, ah, ai int32
	var i3, i4, i5, eo, i6, N, aj, i7, v, i8, ep, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, eq, ji, jj, jk, jl, bh, jm, jn, er, jo, jp, jq int32
	var jr, bi, es, et, js, jt, ju, jv, jw, jx, jy, jz, jA, j, eu, ak int32
	var jB, jC, ev, jD, jE, ew, ex, ey, jF, bj, ez, jG, jH, jI, jJ, jK int32
	var jL, y, jM, jN, eA, jO, jP, jQ, jR, eB, jS, jT, jU, jV, bk, eC int32
	var jW, jX, jY, jZ, j0, j1, j2, eD, j3, bl, eE, bm, bn, bo, al, eF int32
	var bp, bq, j4, eG, br, j5, j6, j7, B, C, q, eH, j8, eI, h, eJ int32
	var bs, eK, O, P, j9, eL, ka, eM, kb, kc, kd, ke, D, kf, kg, kh int32
	var ki, eN, kj, bt, bu, o, kk, kl, km, bv, eO, eP, kn, eQ, bw, am int32
	var bx, by, eR, eS, an, ao, ko, Q, kp, eT, eU, kq, kr, ks, eV, eW int32
	var R, kt, eX, ku, eY, eZ, e0, e1, k, bz, e2, bA, bB, bC, ap, e3 int32
	var bD, bE, kv, e4, e5, kw, S, e6, kx, ky, kz, bF, bG, e7, kA, e8 int32
	var e9, bH, fa, fb, bI, bJ, bK, aq, fc, bL, bM, T, kB, kC, fd, fe int32
	var kD, kE, ar, bN, kF, as, ff, kG, kH, kI, bO, bP, fg, kJ, bQ, kK int32
	var kL, kM, kN, kO, kP, at, kQ, kR, kS, kT, kU, bR, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, p, k6, k7, k8, fh, k9, fi, g, au int32
	var bS, bT, fj, fk, fl, bU, fm, fn, bV, bW, fo, fp, fq, bX, fr, fs int32
	var bY, bZ, ft, fu, fv, b0, fw, fx, b1, b2, fy, fz, fA, b3, fB, fC int32
	var b4, b5, fD, fE, fF, b6, fG, fH, b7, b8, fI, fJ, fK, b9, fL, fM int32
	var E, ca, cb, cc, fN, fO, fP, cd, fQ, ce, cf, cg, ch, fR, fS, fT int32
	var ci, fU, cj, ck, cl, cm, fV, fW, fX, cn, fY, co, cp, cq, fZ, f0 int32
	var f1, cr, f2, f3, cs, ct, f4, f5, f6, cu, f7, f8, la, lb, f9, cv int32
	var cw, cx, ga, gb, gc, cy, gd, cz, cA, cB, ge, gf, gg, cC, gh, gi int32
	var gj, cD, cE, cF, gk, gl, gm, cG, gn, cH, cI, cJ, gp, gq, gr, cK int32
	var gs, gt, cL, cM, gu, gv, gw, cN, gx, gy, lc, ld, le, lf, lg, lh int32
	var l, li, lj, lk, gz, ll, gA, lm, gB, cO, gC, cP, cQ, gD, ln, gE int32
	var av, gF, gG, cR, gH, gI, lo, cS, lp, cT, gJ, aw, lq, lr, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, gK, lI int32
	var gL, lJ, cU, lK, cV, gM, cW, cX, cY, ax, gN, cZ, c0, gO, U, gP int32
	var gQ, gR, ay, c1, gS, c2, c3, c4, az, gT, c5, c6, lL, w, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, gU, c7, gV, c8, c9, da, aA, gW, db, dc int32
	var gX, lU, lV, lW, lX, gY, lY, gZ, g0, g1, lZ, l7, e int32
	var l8 int64
	_, _, _, _ = hp, hO, jM, kT
	aB = 0
	g2 = m.G0
	c = g2 - 176
	m.G0 = c
	i = -1
	g3 = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	switch g3 - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	default:
	case 6:
		goto ax
	case 7:
		goto ay
	case 8, 12:
		goto az
	case 10:
		goto aA
	}
	jy = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	jz = Fn12590(m, jy)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz < 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	eu = 0
	if base.B2i32(j == eu)|base.B2i32(l2 == eu) != 0 {
		bk = -1
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ak&16 != 0 {
		goto aB
	}
	jC = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if jC == 18 {
		goto A
	}
	ev = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if ev == 0 {
		goto A
	}
	if ak&64 != 0 {
		goto q
	}
	jD = *(*int32)(unsafe.Add(b, uint32(ev)+4))
	if int32(uint32(ak&32)>>5)|base.B2i32(jD != 13) == 0 {
		goto q
	}
aC:
	m.StepsLeft = a - 1
	Fn12705(m, j, l2)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
B:
	bk = 0
z:
	eC = bk
aD:
	if eC < 0 {
		e = i
		goto b
	}
	jW = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	jX = Fn12714(m, jW)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX < 0 {
		e = i
		goto b
	}
	jZ = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if jZ != 14 {
		e = 0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j1 = Fn12582(m, j0, 1, 9104214)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	e = j1
b:
	m.G0 = c + 176
	m.StepsLeft = a
	return e
C:
	if g0 == 0 {
		goto aE
	}
D:
	m.StepsLeft = a - 1
	Fn11494(m, c+8)
	b = m.M
	a = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	e = g1
	goto b
c:
	gY = *(*int32)(unsafe.Add(b, uint32(c)+52))
	lY = *(*int32)(unsafe.Add(b, uint32(gY)))
	gZ = lY - 1
	*(*int32)(unsafe.Add(b, uint32(gY))) = gZ
	g0 = gZ
	g1 = -1
	goto C
i:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	eH = 0
	m.StepsLeft = a - 1
	Fn11433(m, c - -64, 8, eH, eH)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	eI = dj
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(eI)))
	if h != 0 {
		goto aG
	}
	m.StepsLeft = a - 1
	Fn11494(m, c - -64)
	b = m.M
	a = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	p = 0
	k6 = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k6 != 0 {
		l = p
		goto g
	}
	k7 = *(*int32)(unsafe.Add(b, _consts[1]))
	if k7 != 0 {
		l = p
		goto g
	}
	k8 = *(*int32)(unsafe.Add(b, _consts[2]))
	fh = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if fh == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	k9 = Fn2695(m, fh, k8)
	b = m.M
	a = m.StepsLeft
	fi = k9
aI:
	if fi != 0 {
		goto aJ
	}
	lf = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lg = Fn12582(m, lf, 1, 8999730)
	b = m.M
	a = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg < 0 {
		goto c
	}
	l = 1
g:
	li = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lj = Fn12582(m, li, 1, 8947328)
	b = m.M
	a = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj < 0 {
		goto c
	}
	if l == 0 {
		goto aK
	}
aL:
	gK = *(*int32)(unsafe.Add(b, uint32(c)+52))
	lI = *(*int32)(unsafe.Add(b, uint32(gK)))
	gL = lI - 1
	*(*int32)(unsafe.Add(b, uint32(gK))) = gL
	g0 = gL
	g1 = 0
	goto C
E:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = eD
	j3 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = j3
	if f == 0 {
		br = l3
		goto F
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	eE = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	if base.B2i32(bl == 0)|base.B2i32(bl != eE) != 0 {
		bp = bl
		bq = eE
		goto G
	}
	bm = f + 1
	bn = 8753213
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if al == 0 {
		bp = al
		bq = bo
		goto G
	}
	eF = 1
	if al == bo {
		bm = bm + eF
		bn = bn + eF
		goto aM
	}
	bp = al
	bq = bo
G:
	if bp-bq == 0 {
		br = l3
		goto F
	}
	j4 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j4 != 0 {
		goto aN
	}
	eG = 0
aO:
	br = eG
F:
	j5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j6 = Fn3314(m, j5, c+56)
	b = m.M
	a = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 < 0 {
		goto c
	}
	B = br
	C = 0
	goto i
f:
	e = -1
	goto b
au:
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if es == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(b, uint32(es)+12))
	if et == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	js = Fn12611(m, bi, et)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ju = Fn12582(m, bi, 1, 8949227)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju < 0 {
		e = i
		goto b
	}
H:
	m.StepsLeft = a - 1
	jw = Fn3319(m, bi, l2)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	e = jw
	goto b
aw:
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	jm = Fn12582(m, bh, 9, 8838789)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if jm < 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if er != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = a - 1
	jq = Fn12582(m, bh, 3, 8946929)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	e = jq
	goto b
ax:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	eg = 58
	m.StepsLeft = a - 1
	eh = Fn26275(m, bd, eg)
	b = m.M
	a = m.StepsLeft
	i0 = int32(*(*uint8)(unsafe.Add(b, uint32(eh))))
	if i0 == eg {
		goto aR
	}
	ei = 0
aS:
	if ei != 0 {
		goto f
	}
	ej = 8630014
	be = 0
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if ek == be {
		ah = ej
		ai = be
		goto s
	}
	bf = bd + 1
	K = ej
	L = ek
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bg == 0 {
		goto aU
	}
	if L == bg {
		goto I
	}
	m.StepsLeft = a - 1
	i1 = Fn26165(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i2 = Fn26165(m, bg)
	b = m.M
	a = m.StepsLeft
	if i1 == i2 {
		goto I
	}
	ah = K
	ai = L
s:
	m.StepsLeft = a - 1
	i3 = Fn26165(m, ai)
	b = m.M
	a = m.StepsLeft
	i4 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	m.StepsLeft = a - 1
	i5 = Fn26165(m, i4)
	b = m.M
	a = m.StepsLeft
	if i3-i5 == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eo == 0 {
		goto r
	}
	i6 = m.G0
	N = i6 - 16
	m.G0 = N
	aj = eo
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i7 = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if i7 == 0 {
		ep = 0
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(N)+12)) = 4
	m.StepsLeft = a - 1
	v = Fn12633(m, aj, N+12)
	b = m.M
	a = m.StepsLeft
	if v < 0 {
		goto l
	}
	if uint32(v) <= 255 {
		goto aW
	}
	if base.B2i32(uint32(v) < 55296)|base.B2i32(uint32(v-57344) < 8190) != 0 {
		goto t
	}
	if 1048575 < uint32(v-65536) {
		goto l
	}
t:
	i8 = *(*int32)(unsafe.Add(b, uint32(N)+12))
	aj = aj + i8
	goto aV
ay:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if H == 0 {
		goto m
	}
	iP = m.G0
	I = iP - 16
	m.G0 = I
	ag = H
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iQ = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if iQ == 0 {
		ed = 0
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = 4
	m.StepsLeft = a - 1
	u = Fn12633(m, ag, I+12)
	b = m.M
	a = m.StepsLeft
	if u < 0 {
		goto n
	}
	if uint32(u) <= 255 {
		goto aY
	}
	if base.B2i32(uint32(u) < 55296)|base.B2i32(uint32(u-57344) < 8190) != 0 {
		goto u
	}
	if 1048575 < uint32(u-65536) {
		goto n
	}
u:
	iR = *(*int32)(unsafe.Add(b, uint32(I)+12))
	ag = ag + iR
	goto aX
av:
	iI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto v
	}
	eb = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eb == 0 {
		goto v
	}
	iJ = m.G0
	G = iJ - 16
	m.G0 = G
	af = eb
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iK = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if iK == 0 {
		ec = 0
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn12633(m, af, G+12)
	b = m.M
	a = m.StepsLeft
	if t < 0 {
		goto o
	}
	if uint32(t) <= 255 {
		goto a0
	}
	if base.B2i32(uint32(t) < 55296)|base.B2i32(uint32(t-57344) < 8190) != 0 {
		goto w
	}
	if 1048575 < uint32(t-65536) {
		goto o
	}
w:
	iL = *(*int32)(unsafe.Add(b, uint32(G)+12))
	af = af + iL
	goto aZ
az:
	ix = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	iy = Fn12590(m, ix)
	b = m.M
	a = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy < 0 {
		e = i
		goto b
	}
	d9 = c - -64
	base.MemoryCopy(m, d9, l2, int32(96))
	*(*int64)(unsafe.Add(b, uint32(c)+76)) = 0
	iA = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	iB = Fn12701(m, iA, d9)
	b = m.M
	a = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB < 0 {
		e = i
		goto b
	}
	iD = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	iE = Fn12714(m, iD)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE < 0 {
		e = i
		goto b
	}
	ea = l2 + 12
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(ea)))
	if bb == 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	iG = Fn3311(m, l0, l1, bb, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if 0 <= iG {
		ea = bb + 24
		goto a1
	}
	e = i
	goto b
aA:
	d8 = l2 + 12
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = *(*int32)(unsafe.Add(b, uint32(d8)))
	if ba == 0 {
		e = 0
		goto b
	}
	m.StepsLeft = a - 1
	iv = Fn3311(m, l0, l1, ba, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if 0 <= iv {
		d8 = ba + 24
		goto a3
	}
	goto f
at:
	if l6 != 0 {
		goto a4
	}
a5:
	if l5 < 0 {
		z = aB
		goto x
	}
	dd = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if dd == 0 {
		z = aB
		goto x
	}
	aC = dd
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g6 = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	de = g6 - 6
	df = base.B2i32(uint32(de) < 4294967293)
	if 4294967292 < uint32(de) {
		z = df
		goto x
	}
	dg = *(*int32)(unsafe.Add(b, uint32(aC)+24))
	if dg != 0 {
		aC = dg
		goto a6
	}
	z = df
x:
	g7 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	g8 = Fn12582(m, g7, 1, 8947776)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 < 0 {
		e = i
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = 0
	aD = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aD
	ha = *(*int32)(unsafe.Add(b, uint32(aD)))
	*(*int32)(unsafe.Add(b, uint32(aD))) = ha + 1
	dh = 8
	di = 0
	m.StepsLeft = a - 1
	Fn11433(m, c+dh, dh, di, di)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dj = l2 + 44
	dk = dj
	f = aB
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(dk)))
	if x != 0 {
		goto a8
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if Y != 0 {
		goto a9
	}
	d = 0
ba:
	if d != l3 {
		goto bb
	}
bc:
	hs = *(*int32)(unsafe.Add(b, _consts[4]))
	dI = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if dI == 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	ht = Fn2695(m, dI, hs)
	b = m.M
	a = m.StepsLeft
	dJ = ht
be:
	if dJ != 0 {
		goto bf
	}
bg:
	hu = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = hu
	hv = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hw = Fn3314(m, hv, c+56)
	b = m.M
	a = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if hw < 0 {
		goto c
	}
	B = l3
	C = base.B2i32(f != 0)
	goto i
a4:
	g4 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	g5 = Fn26348(m, g4, 0, 1)
	b = m.M
	a = m.StepsLeft
	if g5 != 0 {
		e = i
		goto b
	}
	goto a5
a:
	m.StepsLeft = a
	return 0
a8:
	hc = *(*int32)(unsafe.Add(b, _consts[5]))
	dl = *(*int32)(unsafe.Add(b, uint32(x)+36))
	if dl == 0 {
		goto bh
	}
	m.StepsLeft = a - 1
	hd = Fn2695(m, dl, hc)
	b = m.M
	a = m.StepsLeft
	dm = hd
bi:
	if dm == 0 {
		A = f
		goto j
	}
	he = *(*int32)(unsafe.Add(b, uint32(x)+36))
	hf = *(*int32)(unsafe.Add(b, uint32(he)+12))
	if hf == 0 {
		goto bj
	}
	r = *(*int32)(unsafe.Add(b, uint32(x)+8))
	dq = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if dq != 0 {
		goto bk
	}
	s = 9104265
bl:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	if base.B2i32(aE == 0)|base.B2i32(aE != dt) != 0 {
		aI = aE
		aJ = dt
		goto M
	}
	aF = s + 1
	aG = 8753213
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if V == 0 {
		aI = V
		aJ = aH
		goto M
	}
	du = 1
	if V == aH {
		aF = aF + du
		aG = aG + du
		goto bm
	}
	aI = V
	aJ = aH
M:
	if aI-aJ == 0 {
		A = f
		goto j
	}
	hg = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	dv = Fn26283(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dw = Fn11430(m, hg, s, dv)
	b = m.M
	a = m.StepsLeft
	if dw == 0 {
		goto N
	}
	dx = *(*int32)(unsafe.Add(b, uint32(dw)))
	hh = *(*int32)(unsafe.Add(b, uint32(dx)+20))
	hi = *(*int32)(unsafe.Add(b, uint32(dx)+16))
	aK = hh << 4
	W = hi
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK == 0 {
		goto N
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(W+8))))
	if hj != 0 {
		goto bo
	}
bp:
	dz = 16
	aK = aK - dz
	W = W + dz
	goto bn
j:
	dk = x + 24
	f = A
	goto a7
bh:
	dm = 0
	goto bi
bj:
	dn = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if dn == 0 {
		goto bq
	}
	do = *(*int32)(unsafe.Add(b, uint32(dn)+40))
	if do != 0 {
		goto br
	}
	dp = 9104265
bs:
	A = dp
	goto j
bq:
	A = 9104265
	goto j
br:
	dp = do
	goto bs
bk:
	dr = *(*int32)(unsafe.Add(b, uint32(dq)+40))
	if dr != 0 {
		goto bt
	}
	ds = 9104265
bu:
	s = ds
	goto bl
bt:
	ds = dr
	goto bu
N:
	dA = 0
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if dB != 0 {
		goto bv
	}
	dC = dA
bw:
	m.StepsLeft = a - 1
	Fn3310(m, c+52, r, dA, dC, dv)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ho = Fn26283(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	if dB != 0 {
		goto bx
	}
	dD = 9104265
by:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = dD
	m.StepsLeft = a - 1
	hp = Fn11472(m, c+8, r, ho, c - -64)
	b = m.M
	a = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	A = f
	goto j
bo:
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	dy = 1
	if X == r {
		aL = dy
		goto O
	}
	if X == 0 {
		goto bz
	}
	if r == 0 {
		goto bA
	}
	m.StepsLeft = a - 1
	hm = Fn26276(m, X, r)
	b = m.M
	a = m.StepsLeft
	aL = base.B2i32(hm == 0)
O:
	aM = aL
P:
	if aM != 0 {
		A = f
		goto j
	}
	goto bp
bz:
	if r == 0 {
		aL = dy
		goto O
	}
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aM = base.B2i32(hk == 0)
	goto P
bA:
	hl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	aM = base.B2i32(hl == 0)
	goto P
bv:
	dC = s
	goto bw
bx:
	dD = s
	goto by
Q:
	if Y == 0 {
		goto R
	}
	dK = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	if dK == 0 {
		goto R
	}
	n = dK
	dM = 0
bB:
	if d != 0 {
		goto bC
	}
	dN = 0
bD:
	hC = *(*int32)(unsafe.Add(b, uint32(c+52)))
	if d != 0 {
		goto bE
	}
	aV = 9104265
bF:
	m.StepsLeft = a - 1
	dO = Fn11430(m, hC, aV, dN)
	b = m.M
	a = m.StepsLeft
	if dO == 0 {
		goto bG
	}
	dP = *(*int32)(unsafe.Add(b, uint32(dO)))
	hD = *(*int32)(unsafe.Add(b, uint32(dP)+16))
	dQ = *(*int32)(unsafe.Add(b, uint32(dP)+20))
	aW = hD + dQ<<4
	aa = 0
	aX = dQ
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = aW
	dR = 0 - aX
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dS = 1
	ab = dR + dS
	if ab == dS {
		dV = aa
		goto bI
	}
	ac = aY - 16
	hE = int32(*(*uint8)(unsafe.Add(b, uint32(aY-8))))
	if hE == 0 {
		aY = ac
		dR = ab
		goto bH
	}
	F = *(*int32)(unsafe.Add(b, uint32(ac)))
	m.StepsLeft = a - 1
	hF = Fn26283(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dT = Fn11430(m, c+8, F, hF)
	b = m.M
	a = m.StepsLeft
	if dT != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = a - 1
	hI = Fn3313(m, n, F)
	b = m.M
	a = m.StepsLeft
	if hI == 0 {
		goto bL
	}
	dV = F
bI:
	ad = dV
bM:
	if dM == 0 {
		goto bN
	}
	if ad != 0 {
		eD = ad
		goto E
	}
bO:
	if f != 0 {
		goto bP
	}
bQ:
	id = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = id
	ie = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ig = Fn3314(m, ie, c+56)
	b = m.M
	a = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig < 0 {
		goto c
	}
	ii = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ij = Fn12582(m, ii, 8, 9049465)
	b = m.M
	a = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij < 0 {
		goto c
	}
	d7 = 1
	il = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	im = Fn3317(m, il, d, d7)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im < 0 {
		goto c
	}
	io = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ip = Fn12582(m, io, 1, 9051781)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip < 0 {
		goto c
	}
	B = d
	C = d7
	goto i
a9:
	hr = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	d = hr
	goto ba
bb:
	dE = 0
	if base.B2i32(l3 == dE)|base.B2i32(d == dE) != 0 {
		goto Q
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(aN == 0)|base.B2i32(aN != dF) != 0 {
		aR = aN
		aS = dF
		goto T
	}
	dG = 1
	aO = l3 + dG
	aP = d + dG
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if Z == 0 {
		aR = Z
		aS = aQ
		goto T
	}
	dH = 1
	if Z == aQ {
		aO = aO + dH
		aP = aP + dH
		goto bR
	}
	aR = Z
	aS = aQ
T:
	if aR-aS != 0 {
		goto Q
	}
	goto bc
bd:
	dJ = 0
	goto be
bf:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 8630014
	goto bg
R:
	dL = 1
	if d == f {
		aT = dL
		goto U
	}
	if d == 0 {
		goto bS
	}
	if f == 0 {
		goto bT
	}
	m.StepsLeft = a - 1
	hA = Fn26276(m, d, f)
	b = m.M
	a = m.StepsLeft
	aT = base.B2i32(hA == 0)
U:
	aU = aT
V:
	if aU != 0 {
		goto bO
	}
	n = 0
	dM = 1
	goto bB
bS:
	if f == 0 {
		aT = dL
		goto U
	}
	hy = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	aU = base.B2i32(hy == 0)
	goto V
bT:
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aU = base.B2i32(hz == 0)
	goto V
bC:
	m.StepsLeft = a - 1
	hB = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	dN = hB
	goto bD
bE:
	aV = d
	goto bF
bG:
	ad = 0
	goto bM
bL:
	if aa != 0 {
		goto bU
	}
	dW = F
bV:
	aW = ac
	aa = dW
	aX = 0 - ab
	goto S
bJ:
	dU = 0
	hG = *(*int32)(unsafe.Add(b, uint32(dT)))
	m.StepsLeft = a - 1
	hH = Fn3313(m, hG, aV)
	b = m.M
	a = m.StepsLeft
	if hH == dU {
		aW = ac
		aX = dU - ab
		goto S
	}
	goto bK
bU:
	dW = aa
	goto bV
bN:
	dX = 0
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	dY = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	if base.B2i32(aZ == dX)|base.B2i32(aZ != dY) != 0 {
		a3 = aZ
		a4 = dY
		goto W
	}
	a0 = n + 1
	a1 = 8496679
bW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ae == 0 {
		a3 = ae
		a4 = a2
		goto W
	}
	dZ = 1
	if ae == a2 {
		a0 = a0 + dZ
		a1 = a1 + dZ
		goto bW
	}
	a3 = ae
	a4 = a2
W:
	d0 = a3 - a4
	if d0 != 0 {
		goto bX
	}
	d1 = l6
bY:
	if d1 != 0 {
		goto c
	}
	if d0 != 0 {
		goto bZ
	}
	a5 = n
b0:
	if a5 != 0 {
		eD = a5
		goto E
	}
	if d != 0 {
		goto b1
	}
	a6 = 0
b2:
	d2 = c + 8
	m.StepsLeft = a - 1
	d3 = Fn26283(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	hK = Fn11430(m, d2, n, d3)
	b = m.M
	a = m.StepsLeft
	if hK != 0 {
		goto b3
	}
	m.StepsLeft = a - 1
	Fn3310(m, c+52, n, 0, d, a6)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	m.StepsLeft = a - 1
	hO = Fn11472(m, c+8, n, d3, c - -64)
	b = m.M
	a = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	a7 = n
b4:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = a7
	hQ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = hQ
	hR = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hS = Fn3314(m, hR, c+56)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS < 0 {
		goto c
	}
	hU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hV = Fn12582(m, hU, 7, 8948371)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV < 0 {
		goto c
	}
	hX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hY = Fn12611(m, hX, a7)
	b = m.M
	a = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY < 0 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h1 = Fn12582(m, h0, 2, 9049658)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 < 0 {
		goto c
	}
	h3 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h4 = Fn3317(m, h3, d, 1)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if h4 < 0 {
		goto c
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h7 = Fn12582(m, h6, 1, 9051781)
	b = m.M
	a = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 < 0 {
		goto c
	}
	if f == 0 {
		goto b5
	}
	d4 = 0
	h9 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if h9 != 0 {
		goto b6
	}
	d5 = d4
b7:
	B = d5
	C = d4
	goto i
bX:
	d1 = dX
	goto bY
bZ:
	a5 = ad
	goto b0
b1:
	m.StepsLeft = a - 1
	hJ = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	a6 = hJ
	goto b2
b3:
	m.StepsLeft = a - 1
	hL = Fn3316(m, c+52, d2, d, a6, l4)
	b = m.M
	a = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	a7 = hL
	goto b4
b5:
	B = l3
	C = 0
	goto i
b6:
	d5 = f
	goto b7
b8:
	ir = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = ir
	is = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	it = Fn3314(m, is, c+56)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it < 0 {
		goto c
	}
	B = d
	C = 0
	goto i
bP:
	d6 = 1
	if f == d {
		a8 = d6
		goto X
	}
	if f == 0 {
		goto b9
	}
	if d == 0 {
		goto ca
	}
	m.StepsLeft = a - 1
	ic = Fn26276(m, f, d)
	b = m.M
	a = m.StepsLeft
	a8 = base.B2i32(ic == 0)
X:
	a9 = a8
Y:
	if a9 != 0 {
		goto b8
	}
	goto bQ
b9:
	if d == 0 {
		a8 = d6
		goto X
	}
	ia = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	a9 = base.B2i32(ia == 0)
	goto Y
ca:
	ib = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	a9 = base.B2i32(ib == 0)
	goto Y
a2:
	e = 0
	goto b
v:
	iM = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	m.StepsLeft = a - 1
	iN = Fn3317(m, iI, iM, 0)
	b = m.M
	a = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	e = iN
	goto b
cb:
	if ec < 0 {
		e = i
		goto b
	}
	goto v
L:
	m.G0 = G + 16
	goto cb
cc:
	ec = -1
	goto L
o:
	goto cc
a0:
	if 31 < uint32(t) {
		goto w
	}
	if 13 < uint32(t) {
		goto o
	}
	if int32(1)<<(uint(t)%32)&9728 != 0 {
		goto w
	}
	goto o
m:
	m.StepsLeft = a - 1
	iU = Fn12582(m, bc, 4, 9004633)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU < 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if ef != 0 {
		goto cd
	}
ce:
	m.StepsLeft = a - 1
	iY = Fn12582(m, bc, 3, 8947130)
	b = m.M
	a = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	e = iY
	goto b
cf:
	if ed < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	iS = Fn26291(m, H, 9004635)
	b = m.M
	a = m.StepsLeft
	if iS != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ee = Fn26283(m, H)
	b = m.M
	a = m.StepsLeft
	if ee == 0 {
		goto m
	}
	iT = int32(*(*uint8)(unsafe.Add(b, uint32(H+ee-1))))
	if iT == 45 {
		e = i
		goto b
	}
	goto m
K:
	m.G0 = I + 16
	goto cf
cg:
	ed = -1
	goto K
n:
	goto cg
aY:
	if 31 < uint32(u) {
		goto u
	}
	if 13 < uint32(u) {
		goto n
	}
	if int32(1)<<(uint(u)%32)&9728 != 0 {
		goto u
	}
	goto n
cd:
	m.StepsLeft = a - 1
	iW = Fn12611(m, bc, ef)
	b = m.M
	a = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if iW < 0 {
		e = i
		goto b
	}
	goto ce
r:
	m.StepsLeft = a - 1
	jb = Fn12582(m, J, 2, 8931239)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb < 0 {
		goto f
	}
	jd = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	je = Fn12611(m, J, jd)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	jg = Fn12582(m, J, 1, 9061882)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg < 0 {
		goto f
	}
	eq = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eq != 0 {
		goto ch
	}
ci:
	m.StepsLeft = a - 1
	jk = Fn12582(m, J, 2, 8946957)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	e = jk
	goto b
aR:
	ei = eh
	goto aS
cj:
	ah = em
	ai = be
	goto s
aU:
	ah = K
	ai = L
	goto s
I:
	el = 1
	em = K + el
	en = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if en != 0 {
		bf = bf + el
		K = em
		L = en
		goto aT
	}
	goto cj
ck:
	if ep < 0 {
		goto f
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	m.StepsLeft = a - 1
	ja = Fn26291(m, i9, 8946957)
	b = m.M
	a = m.StepsLeft
	if ja != 0 {
		goto f
	}
	goto r
J:
	m.G0 = N + 16
	goto ck
cl:
	ep = -1
	goto J
l:
	goto cl
aW:
	if 31 < uint32(v) {
		goto t
	}
	if 13 < uint32(v) {
		goto l
	}
	if int32(1)<<(uint(v)%32)&9728 != 0 {
		goto t
	}
	goto l
ch:
	m.StepsLeft = a - 1
	ji = Fn12611(m, J, eq)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji < 0 {
		e = i
		goto b
	}
	goto ci
aP:
	m.StepsLeft = a - 1
	jo = Fn12611(m, bh, er)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo < 0 {
		e = i
		goto b
	}
	goto aQ
aB:
	m.StepsLeft = a - 1
	Fn12704(m, j, l2)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto B
q:
	m.StepsLeft = a - 1
	Fn12390(m)
	b = m.M
	a = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(b, uint32(j)))
	if ew == 0 {
		goto cm
	}
	jS = *(*int32)(unsafe.Add(b, uint32(j)+8))
	jT = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	Fn12694(m, jS, l2, ew, jT&1)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto B
A:
	if ak&64 == 0 {
		goto aC
	}
	goto q
cm:
	ex = 0
	ey = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if ey != 0 {
		goto cn
	}
	bj = ex
co:
	if bj != 0 {
		goto cp
	}
	ez = 8890855
cq:
	m.StepsLeft = a - 1
	jG = Fn12703(m, j, ez)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG < 0 {
		bk = ex
		goto z
	}
	jI = *(*int32)(unsafe.Add(b, uint32(j)+8))
	jJ = *(*int32)(unsafe.Add(b, uint32(j)))
	jK = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	Fn12694(m, jI, l2, jJ, jK&1)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	jM = Fn12590(m, y)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if eA != 0 {
		goto cr
	}
cs:
	eB = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = eB
	eC = eB
	goto aD
cn:
	jF = *(*int32)(unsafe.Add(b, uint32(ey)+60))
	bj = jF
	goto co
cp:
	ez = bj
	goto cq
cr:
	m.StepsLeft = a - 1
	Fn12178(m, eA)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = 0
	jP = *(*int32)(unsafe.Add(b, uint32(y)+16))
	m.StepsLeft = a - 1
	Fn12132(m, jP)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(b, uint32(y)+20))
	*(*int32)(unsafe.Add(b, uint32(y)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(y)+16)) = jR
	goto cs
aN:
	eG = f
	goto aO
ct:
	m.StepsLeft = a - 1
	Fn11494(m, c - -64)
	b = m.M
	a = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto c
e:
	goto ct
p:
	eI = h + 24
	goto aF
h:
	m.StepsLeft = a - 1
	lM = Fn12582(m, q, 1, 9061882)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if lM < 0 {
		goto e
	}
	if w != 0 {
		goto cu
	}
cv:
	if l6 == 0 {
		goto Z
	}
	lS = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	lT = Fn26348(m, lS, 0, 1)
	b = m.M
	a = m.StepsLeft
	if lT != 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(gU))))
	gV = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	if base.B2i32(c7 == 0)|base.B2i32(c7 != gV) != 0 {
		db = c7
		dc = gV
		goto aa
	}
	c8 = gU + 1
	c9 = 8496679
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(c9))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c8))))
	if aA == 0 {
		db = aA
		dc = da
		goto aa
	}
	gW = 1
	if aA == da {
		c8 = c8 + gW
		c9 = c9 + gW
		goto cw
	}
	db = aA
	dc = da
aa:
	if db-dc != 0 {
		goto Z
	}
	gX = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if gX == 0 {
		goto e
	}
	lU = *(*int32)(unsafe.Add(b, uint32(gX)+8))
	if lU == 0 {
		goto e
	}
Z:
	m.StepsLeft = a - 1
	lV = Fn3319(m, q, h)
	b = m.M
	a = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV < 0 {
		goto e
	}
	goto p
k:
	lJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	cU = *(*int32)(unsafe.Add(b, uint32(lJ)+12))
	if cU != 0 {
		goto cx
	}
	U = R
cy:
	if l6 == 0 {
		w = U
		goto h
	}
	gP = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if gP != 0 {
		goto cz
	}
	ay = 9104265
cA:
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	gS = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if base.B2i32(c1 == 0)|base.B2i32(c1 != gS) != 0 {
		c5 = c1
		c6 = gS
		goto ab
	}
	c2 = ay + 1
	c3 = 8996946
cB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(c3))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	if az == 0 {
		c5 = az
		c6 = c4
		goto ab
	}
	gT = 1
	if az == c4 {
		c2 = c2 + gT
		c3 = c3 + gT
		goto cB
	}
	c5 = az
	c6 = c4
ab:
	if c5-c6 == 0 {
		goto e
	}
	if U == 0 {
		w = U
		goto h
	}
	lL = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if lL == 0 {
		goto e
	}
	w = U
	goto h
aG:
	if l6 != 0 {
		goto cC
	}
cD:
	bt = 0
	bu = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if bu == bt {
		w = bt
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	if o == 0 {
		w = bt
		goto h
	}
	kk = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	m.StepsLeft = a - 1
	kl = Fn26283(m, o)
	b = m.M
	a = m.StepsLeft
	km = *(*int32)(unsafe.Add(b, uint32(c+52)))
	if o != 0 {
		goto cE
	}
	bv = 9104265
cF:
	m.StepsLeft = a - 1
	eO = Fn11430(m, km, bv, kl)
	b = m.M
	a = m.StepsLeft
	if eO == 0 {
		goto cG
	}
	eP = *(*int32)(unsafe.Add(b, uint32(eO)))
	kn = *(*int32)(unsafe.Add(b, uint32(eP)+16))
	eQ = *(*int32)(unsafe.Add(b, uint32(eP)+20))
	bw = kn + eQ<<4
	am = 0
	bx = eQ
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = bw
	eR = 0 - bx
cH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = 1
	an = eR + eS
	if an == eS {
		eV = am
		goto cI
	}
	ao = by - 16
	ko = int32(*(*uint8)(unsafe.Add(b, uint32(by-8))))
	if ko == 0 {
		by = ao
		eR = an
		goto cH
	}
	Q = *(*int32)(unsafe.Add(b, uint32(ao)))
	m.StepsLeft = a - 1
	kp = Fn26283(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eT = Fn11430(m, c+8, Q, kp)
	b = m.M
	a = m.StepsLeft
	if eT != 0 {
		goto cJ
	}
cK:
	m.StepsLeft = a - 1
	ks = Fn3313(m, kk, Q)
	b = m.M
	a = m.StepsLeft
	if ks == 0 {
		goto cL
	}
	eV = Q
cI:
	R = eV
cM:
	kt = *(*int32)(unsafe.Add(b, _consts[5]))
	eX = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if eX == 0 {
		goto cN
	}
	m.StepsLeft = a - 1
	ku = Fn2695(m, eX, kt)
	b = m.M
	a = m.StepsLeft
	eY = ku
cO:
	if eY != 0 {
		goto cP
	}
	if R != 0 {
		w = R
		goto h
	}
	kJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	bQ = *(*int32)(unsafe.Add(b, uint32(kJ)+12))
	if bQ != 0 {
		goto cQ
	}
cR:
	m.StepsLeft = a - 1
	kM = Fn26283(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kN = Fn3316(m, c+52, c+8, o, kM, l4)
	b = m.M
	a = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bR = kN
cS:
	m.StepsLeft = a - 1
	kV = Fn12582(m, q, 7, 8948371)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	kX = Fn12611(m, q, bR)
	b = m.M
	a = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	kZ = Fn12582(m, q, 2, 9049658)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k1 = Fn3317(m, q, o, 1)
	b = m.M
	a = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k3 = Fn12582(m, q, 1, 9051781)
	b = m.M
	a = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 < 0 {
		goto e
	}
	w = bR
	goto h
cC:
	eJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if eJ != 0 {
		goto cT
	}
cU:
	eK = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	O = Fn26283(m, eK)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	P = Fn9571(m, O&-8+24)
	b = m.M
	a = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = O
	*(*int32)(unsafe.Add(b, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(P))) = 94489280513
	eL = P + 16
	if O != 0 {
		goto cV
	}
cW:
	ka = 0
	*(*uint8)(unsafe.Add(b, uint32(O+eL))) = uint8(ka)
	D = P
cX:
	m.StepsLeft = a - 1
	kf = Fn11479(m, c - -64, D)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(b, uint32(D)+4)))
	if kh&64 != 0 {
		goto ad
	}
	ki = *(*int32)(unsafe.Add(b, uint32(D)))
	eN = ki - 1
	*(*int32)(unsafe.Add(b, uint32(D))) = eN
	if eN != 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	Fn9523(m, D)
	b = m.M
	a = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
ad:
	if kf == 0 {
		goto e
	}
	goto cD
cY:
	eM = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	kb = Fn26283(m, bs)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kc = Fn26283(m, eM)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kd = Fn12007(m, bs, kb, 9104265, 1, eM, kc)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	D = kd
	goto cX
cT:
	bs = *(*int32)(unsafe.Add(b, uint32(eJ)+8))
	if bs != 0 {
		goto cY
	}
	goto cU
cV:
	base.MemoryCopy(m, eL, eK, O)
	goto cW
cE:
	bv = o
	goto cF
cG:
	R = 0
	goto cM
cL:
	if am != 0 {
		goto cZ
	}
	eW = Q
c0:
	bw = ao
	am = eW
	bx = 0 - an
	goto ac
cJ:
	eU = 0
	kq = *(*int32)(unsafe.Add(b, uint32(eT)))
	m.StepsLeft = a - 1
	kr = Fn3313(m, kq, bv)
	b = m.M
	a = m.StepsLeft
	if kr == eU {
		bw = ao
		bx = eU - an
		goto ac
	}
	goto cK
cZ:
	eW = am
	goto c0
cN:
	eY = 0
	goto cO
cP:
	eZ = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if eZ != 0 {
		goto c1
	}
	k = 9104265
c2:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e2 = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	if base.B2i32(bz == 0)|base.B2i32(bz != e2) != 0 {
		bD = bz
		bE = e2
		goto ae
	}
	bA = k + 1
	bB = 8753213
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	if ap == 0 {
		bD = ap
		bE = bC
		goto ae
	}
	e3 = 1
	if ap == bC {
		bA = bA + e3
		bB = bB + e3
		goto c3
	}
	bD = ap
	bE = bC
ae:
	if bD-bE == 0 {
		goto p
	}
	kv = *(*int32)(unsafe.Add(b, uint32(h)+36))
	e4 = *(*int32)(unsafe.Add(b, uint32(kv)+12))
	if C != 0 {
		goto c4
	}
	if e4 == 0 {
		goto k
	}
c5:
	e7 = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	kA = Fn26283(m, e7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e8 = Fn11430(m, c+8, e7, kA)
	b = m.M
	a = m.StepsLeft
	if e8 != 0 {
		goto c6
	}
c7:
	T = *(*int32)(unsafe.Add(b, uint32(h)+8))
	kB = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	kC = Fn26283(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fd = Fn11430(m, kB, k, kC)
	b = m.M
	a = m.StepsLeft
	if fd == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(b, uint32(fd)))
	kD = *(*int32)(unsafe.Add(b, uint32(fe)+20))
	kE = *(*int32)(unsafe.Add(b, uint32(fe)+16))
	ar = kE
	bN = kD << 4
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bN == 0 {
		goto k
	}
	kF = int32(*(*uint8)(unsafe.Add(b, uint32(ar+8))))
	if kF != 0 {
		goto c9
	}
da:
	fg = 16
	ar = ar + fg
	bN = bN - fg
	goto c8
c1:
	e0 = *(*int32)(unsafe.Add(b, uint32(eZ)+40))
	if e0 != 0 {
		goto db
	}
	e1 = 9104265
dc:
	k = e1
	goto c2
db:
	e1 = e0
	goto dc
c4:
	if e4 != 0 {
		goto c5
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if e5 != 0 {
		goto dd
	}
	S = 0
de:
	e6 = 1
	if S == k {
		bF = e6
		goto af
	}
	if S == 0 {
		goto df
	}
	if k == 0 {
		goto dg
	}
	m.StepsLeft = a - 1
	kz = Fn26276(m, S, k)
	b = m.M
	a = m.StepsLeft
	bF = base.B2i32(kz == 0)
af:
	bG = bF
ag:
	if bG == 0 {
		goto p
	}
	goto k
dd:
	kw = *(*int32)(unsafe.Add(b, uint32(e5)+8))
	S = kw
	goto de
df:
	if k == 0 {
		bF = e6
		goto af
	}
	kx = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	bG = base.B2i32(kx == 0)
	goto ag
dg:
	ky = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bG = base.B2i32(ky == 0)
	goto ag
c6:
	e9 = *(*int32)(unsafe.Add(b, uint32(e8)))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(e9))))
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bH == 0)|base.B2i32(bH != fa) != 0 {
		bL = bH
		bM = fa
		goto ah
	}
	fb = 1
	bI = e9 + fb
	bJ = k + fb
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if aq == 0 {
		bL = aq
		bM = bK
		goto ah
	}
	fc = 1
	if aq == bK {
		bI = bI + fc
		bJ = bJ + fc
		goto dh
	}
	bL = aq
	bM = bK
ah:
	if bL-bM == 0 {
		goto k
	}
	goto c7
c9:
	as = *(*int32)(unsafe.Add(b, uint32(ar)))
	ff = 1
	if as == T {
		bO = ff
		goto ai
	}
	if as == 0 {
		goto di
	}
	if T == 0 {
		goto dj
	}
	m.StepsLeft = a - 1
	kI = Fn26276(m, as, T)
	b = m.M
	a = m.StepsLeft
	bO = base.B2i32(kI == 0)
ai:
	bP = bO
aj:
	if bP != 0 {
		goto p
	}
	goto da
di:
	if T == 0 {
		bO = ff
		goto ai
	}
	kG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bP = base.B2i32(kG == 0)
	goto aj
dj:
	kH = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	bP = base.B2i32(kH == 0)
	goto aj
dk:
	kP = *(*int32)(unsafe.Add(b, uint32(h)+36))
	at = *(*int32)(unsafe.Add(b, uint32(kP)+12))
	m.StepsLeft = a - 1
	kQ = Fn26283(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3310(m, c+52, at, 0, o, kQ)
	b = m.M
	a = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	kS = Fn26283(m, at)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = o
	m.StepsLeft = a - 1
	kT = Fn11472(m, c+8, at, kS, c+160)
	b = m.M
	a = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bR = at
	goto cS
cQ:
	m.StepsLeft = a - 1
	kK = Fn26283(m, bQ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kL = Fn11430(m, c+8, bQ, kK)
	b = m.M
	a = m.StepsLeft
	if kL == 0 {
		goto dk
	}
	goto cR
aH:
	fi = 0
	goto aI
aJ:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	au = Fn26283(m, g)
	b = m.M
	a = m.StepsLeft
	switch au - 2 {
	case 0:
		goto dl
	case 1:
		goto dm
	case 2:
		goto dn
	case 3:
		goto do
	case 4:
		goto dp
	case 5:
		goto dq
	case 6:
		goto dr
	default:
		l = p
		goto g
	}
d:
	lc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ld = Fn12582(m, lc, 2, 8999729)
	b = m.M
	a = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld < 0 {
		goto c
	}
	l = 1
	goto g
dp:
	cI = g
	cJ = 8616429
	gp = 7
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if gq == gr {
		goto dt
	}
	gt = gq - gr
du:
	if gt == 0 {
		goto d
	}
	cL = g
	cM = 8748965
	gu = 7
dv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(cL))))
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	if gv == gw {
		goto dw
	}
	gy = gv - gw
dx:
	if gy != 0 {
		l = p
		goto g
	}
	goto d
dr:
	cA = g
	cB = 8440247
	ge = 9
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gf = int32(*(*uint8)(unsafe.Add(b, uint32(cA))))
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	if gf == gg {
		goto dz
	}
	gi = gf - gg
dA:
	if gi == 0 {
		goto d
	}
	gj = au + 1
	cD = 0
	if gj == cD {
		cH = cD
		goto ak
	}
	cE = g
	cF = 8624870
	gk = gj
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(cF))))
	if gl == gm {
		goto dC
	}
	cH = gl - gm
ak:
	if cH == 0 {
		goto d
	}
	l = p
	goto g
dm:
	la = *(*int32)(unsafe.Add(b, uint32(g)))
	if la == 7106403 {
		goto d
	}
	lb = *(*int32)(unsafe.Add(b, uint32(g)))
	if lb == 6778217 {
		goto d
	}
	f9 = au + 1
	cv = 0
	if f9 == cv {
		cz = cv
		goto al
	}
	cw = g
	cx = 8563690
	ga = f9
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(cw))))
	gc = int32(*(*uint8)(unsafe.Add(b, uint32(cx))))
	if gb == gc {
		goto dE
	}
	cz = gb - gc
al:
	if cz == 0 {
		goto d
	}
	l = p
	goto g
dl:
	cp = g
	cq = 8563776
	fZ = 3
dF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if f0 == f1 {
		goto dG
	}
	f3 = f0 - f1
dH:
	if f3 == 0 {
		goto d
	}
	cs = g
	ct = 8547503
	f4 = 3
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(cs))))
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if f5 == f6 {
		goto dJ
	}
	f8 = f5 - f6
dK:
	if f8 == 0 {
		goto d
	}
	l = p
	goto g
do:
	b4 = g
	b5 = 8804091
	fD = 6
dL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if fE == fF {
		goto dM
	}
	fH = fE - fF
dN:
	if fH == 0 {
		goto d
	}
	b7 = g
	b8 = 8713386
	fI = 6
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(b8))))
	if fJ == fK {
		goto dP
	}
	fM = fJ - fK
dQ:
	if fM == 0 {
		goto d
	}
	E = au + 1
	ca = 0
	if E == ca {
		ce = ca
		goto am
	}
	cb = g
	cc = 8425817
	fN = E
dR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(cb))))
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	if fO == fP {
		goto dS
	}
	ce = fO - fP
am:
	if ce == 0 {
		goto d
	}
	cf = 0
	if E == cf {
		cj = cf
		goto an
	}
	cg = g
	ch = 8626165
	fR = E
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if fS == fT {
		goto dU
	}
	cj = fS - fT
an:
	if cj == 0 {
		goto d
	}
	ck = 0
	if E == ck {
		co = ck
		goto ao
	}
	cl = g
	cm = 8641852
	fV = E
dV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(cm))))
	if fW == fX {
		goto dW
	}
	co = fW - fX
ao:
	if co == 0 {
		goto d
	}
	l = p
	goto g
dq:
	l8 = *(*int64)(unsafe.Add(b, uint32(g)))
	if l8 == 28268948331128674 {
		goto d
	}
	l = p
	goto g
dn:
	bS = g
	bT = 8836867
	fj = 5
dX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if fk == fl {
		goto dY
	}
	fn = fk - fl
dZ:
	if fn == 0 {
		goto d
	}
	bV = g
	bW = 8695711
	fo = 5
d0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if fp == fq {
		goto d1
	}
	fs = fp - fq
d2:
	if fs == 0 {
		goto d
	}
	bY = g
	bZ = 8639649
	ft = 5
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if fu == fv {
		goto d4
	}
	fx = fu - fv
d5:
	if fx == 0 {
		goto d
	}
	b1 = g
	b2 = 8828431
	fy = 5
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if fz == fA {
		goto d7
	}
	fC = fz - fA
d8:
	if fC == 0 {
		goto d
	}
	l = p
	goto g
dY:
	bU = 1
	fm = fj - bU
	if fm != 0 {
		bS = bS + bU
		bT = bT + bU
		fj = fm
		goto dX
	}
	fn = 0
	goto dZ
d1:
	bX = 1
	fr = fo - bX
	if fr != 0 {
		bV = bV + bX
		bW = bW + bX
		fo = fr
		goto d0
	}
	fs = 0
	goto d2
d4:
	b0 = 1
	fw = ft - b0
	if fw != 0 {
		bY = bY + b0
		bZ = bZ + b0
		ft = fw
		goto d3
	}
	fx = 0
	goto d5
d7:
	b3 = 1
	fB = fy - b3
	if fB != 0 {
		b1 = b1 + b3
		b2 = b2 + b3
		fy = fB
		goto d6
	}
	fC = 0
	goto d8
dM:
	b6 = 1
	fG = fD - b6
	if fG != 0 {
		b4 = b4 + b6
		b5 = b5 + b6
		fD = fG
		goto dL
	}
	fH = 0
	goto dN
dP:
	b9 = 1
	fL = fI - b9
	if fL != 0 {
		b7 = b7 + b9
		b8 = b8 + b9
		fI = fL
		goto dO
	}
	fM = 0
	goto dQ
dS:
	cd = 1
	fQ = fN - cd
	if fQ != 0 {
		cb = cb + cd
		cc = cc + cd
		fN = fQ
		goto dR
	}
	ce = ca
	goto am
dU:
	ci = 1
	fU = fR - ci
	if fU != 0 {
		cg = cg + ci
		ch = ch + ci
		fR = fU
		goto dT
	}
	cj = cf
	goto an
dW:
	cn = 1
	fY = fV - cn
	if fY != 0 {
		cl = cl + cn
		cm = cm + cn
		fV = fY
		goto dV
	}
	co = ck
	goto ao
dG:
	cr = 1
	f2 = fZ - cr
	if f2 != 0 {
		cp = cp + cr
		cq = cq + cr
		fZ = f2
		goto dF
	}
	f3 = 0
	goto dH
dJ:
	cu = 1
	f7 = f4 - cu
	if f7 != 0 {
		cs = cs + cu
		ct = ct + cu
		f4 = f7
		goto dI
	}
	f8 = 0
	goto dK
dE:
	cy = 1
	gd = ga - cy
	if gd != 0 {
		cw = cw + cy
		cx = cx + cy
		ga = gd
		goto dD
	}
	cz = cv
	goto al
dz:
	cC = 1
	gh = ge - cC
	if gh != 0 {
		cA = cA + cC
		cB = cB + cC
		ge = gh
		goto dy
	}
	gi = 0
	goto dA
dC:
	cG = 1
	gn = gk - cG
	if gn != 0 {
		cE = cE + cG
		cF = cF + cG
		gk = gn
		goto dB
	}
	cH = cD
	goto ak
dt:
	cK = 1
	gs = gp - cK
	if gs != 0 {
		cI = cI + cK
		cJ = cJ + cK
		gp = gs
		goto ds
	}
	gt = 0
	goto du
dw:
	cN = 1
	gx = gu - cN
	if gx != 0 {
		cL = cL + cN
		cM = cM + cN
		gu = gx
		goto dv
	}
	gy = 0
	goto dx
aK:
	gz = l5 + 1
	ll = *(*int32)(unsafe.Add(b, _consts[2]))
	gA = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if gA == 0 {
		goto d9
	}
	m.StepsLeft = a - 1
	lm = Fn2695(m, gA, ll)
	b = m.M
	a = m.StepsLeft
	gB = lm
ea:
	if gB == 0 {
		goto ap
	}
	cO = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	gC = 8688106
	if cO == gC {
		goto eb
	}
	if cO == 0 {
		goto ec
	}
	cP = cO
	cQ = gC
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	ln = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if gD != ln {
		goto ee
	}
	gE = 1
	if gD != 0 {
		cP = cP + gE
		cQ = cQ + gE
		goto ed
	}
	av = 1
y:
	if av == 0 {
		goto ap
	}
	gF = 0
	gG = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if gG == gF {
		cT = gF
		goto aq
	}
	cR = 0
	gH = *(*int32)(unsafe.Add(b, uint32(gG)+60))
	if gH == cR {
		cS = cR
		goto ar
	}
	m.StepsLeft = a - 1
	gI = Fn11506(m, gH, base.I32_rotl(l2, int32(29)))
	b = m.M
	a = m.StepsLeft
	if gI == 0 {
		cS = cR
		goto ar
	}
	lo = *(*int32)(unsafe.Add(b, uint32(gI)))
	cS = lo
ar:
	cT = cS
aq:
	if z != 0 {
		goto ef
	}
	gJ = -1
eg:
	aw = cT
eh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw != 0 {
		goto ei
	}
	if z != 0 {
		goto ej
	}
ek:
	lz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lA = Fn12582(m, lz, 2, 8997238)
	b = m.M
	a = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA < 0 {
		goto c
	}
	lC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lD = Fn3314(m, lC, c+56)
	b = m.M
	a = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD < 0 {
		goto c
	}
	lF = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lG = Fn12582(m, lF, 1, 8947328)
	b = m.M
	a = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG < 0 {
		goto c
	}
	goto aL
ap:
	lp = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	cT = lp
	goto aq
d9:
	gB = 0
	goto ea
eb:
	av = 1
	goto y
ec:
	av = 0
	goto y
ee:
	av = 0
	goto y
ef:
	gJ = gz
	goto eg
ei:
	if z != 0 {
		goto el
	}
em:
	m.StepsLeft = a - 1
	lt = Fn3311(m, l0, c+52, aw, B, l4, gJ, l6)
	b = m.M
	a = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if lt < 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(b, uint32(aw)+24))
	aw = lv
	goto eh
el:
	lq = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lr = Fn3320(m, lq, gz)
	b = m.M
	a = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr < 0 {
		goto c
	}
	goto em
ej:
	lw = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lx = Fn3320(m, lw, l5)
	b = m.M
	a = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx < 0 {
		goto c
	}
	goto ek
cx:
	lK = 8496678
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(cU))))
	gM = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	if base.B2i32(cV == 0)|base.B2i32(cV != gM) != 0 {
		cZ = cV
		c0 = gM
		goto as
	}
	cW = cU + 1
	cX = 8496679
en:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(cX))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	if ax == 0 {
		cZ = ax
		c0 = cY
		goto as
	}
	gN = 1
	if ax == cY {
		cW = cW + gN
		cX = cX + gN
		goto en
	}
	cZ = ax
	c0 = cY
as:
	if cZ-c0 != 0 {
		goto eo
	}
	gO = lK
ep:
	U = gO
	goto cy
eo:
	gO = R
	goto ep
cz:
	gQ = *(*int32)(unsafe.Add(b, uint32(gP)+40))
	if gQ != 0 {
		goto eq
	}
	gR = 9104265
er:
	ay = gR
	goto cA
eq:
	gR = gQ
	goto er
cu:
	m.StepsLeft = a - 1
	lO = Fn12611(m, q, w)
	b = m.M
	a = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	lQ = Fn12582(m, q, 1, 8949227)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ < 0 {
		goto e
	}
	goto cv
aE:
	m.StepsLeft = a - 1
	Fn3312(m, c+52)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cv, c, ba, D, E, U, cw, V, cx, cy, bb, w, cz, cA, cB, cC int32
	var az, aA, K, cD, cE, bc, cF, aB, aC, L, bd, cG, be, bf, bg, aD int32
	var x, cH, cI, f, i, aE, bh, bi, cJ, cK, aF, bj, bk, bl, F, cL int32
	var q, W, X, bm, bn, bo, Y, aG, Z, aa, cM, cN, cO, cP, cQ, cR int32
	var cS, bp, cT, aH, bq, ab, ac, aI, br, aJ, ad, aK, bs, y, z, cU int32
	var cV, aL, bt, bu, bv, aM, cW, cX, cY, cZ, bw, N, c0, c1, bx, by int32
	var c2, c3, bz, c4, c5, bA, c6, c7, bB, O, aN, c8, c9, da, db, bC int32
	var bD, dc, bE, P, bF, aO, ae, d, bG, g, bH, dd, G, af, bI, de int32
	var df, dg, dh, di, dj, l, r, j, H, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, aP, bJ, bK, ag, A int32
	var aQ, aR, bL, bM, bN, bO, dC, dD, dE, dF, dG, dH, dI, Q, bP, ah int32
	var B, bQ, bR, dJ, ai, dK, dL, bS, aj, dM, dN, aS, dO, dP, dQ, dR int32
	var dS, ak, R, dT, al, dU, s, bT, dV, aT, dW, dX, bU, dY, dZ, bV int32
	var bW, d0, aU, d1, d2, d3, d4, e, d5, aV, d6, d7, am, an, ao, bX int32
	var bY, k, n, o, p, d8, d9, t, aW, aX, ap, aY, ea, eb, aZ, aq int32
	var ec, ed, bZ, ee, ef, b0, eg, eh, b1, b2, b3, ei, ej, ar, ek, el int32
	var b4, em, en, b5, eo, ep, I, as, S, at, b6, b7, b8, au, eq, a0 int32
	var b9, er, J, av, C, u, ca, a1, cb, cc, a2, a3, es, cd, ce, aw int32
	var cf, cg, a4, a5, a6, et, ch, eu, ci, cj, ev, a7, ew, ax, ay, ck int32
	var ex, a8, cl, a9, T, cm, cn, ey, ez, eA, co, eB, eC, eD, eE, eF int32
	var eG, eH, h int32
	var eI, eJ, eK, eL, eM, eN, cp, eO, eP, eQ, eR, v, eS, eT, cq, eU int64
	var eV, eW, eX, cr, cs, eY, eZ, ct, cu int64
	var e0 float32
	var e1 float64
	_, _, _, _ = dg, di, dO, dY
	cv = m.G0
	c = cv - 1408
	m.G0 = c
	ba = -1
	D = c + 276
	E = c + 272
	U = c + 268
	cw = m.G0
	V = cw - 16
	m.G0 = V
	cx = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	bb = cx * cy
	if uint32(bb) <= 27 {
		goto D
	}
	if uint32(bb) <= 47 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l7)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cz)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(cA)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(cB)
	eI = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = eJ
	cC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cC
	az = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	aA = V + 12
	K = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if 1073741823 < uint32(K) {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	bc = cD * cE
	if uint32(bc) < uint32(K+8) {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l7)))
	aB = cF + K
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(67108863 < uint32(aC))|base.B2i32(uint32(bc) < uint32(K+aC)) != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if 4194303 < uint32(L) {
		goto c
	}
	m.StepsLeft = b - 1
	bd = Fn3484(m, E, aA, L)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = be + L
	bf = *(*int32)(unsafe.Add(a, uint32(l7)))
	bg = K + bf
	aD = bg + 8
	x = aB + aC
	if uint32(x) <= uint32(aD) {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uint32(cH*cI) < uint32(x-bf) {
		goto g
	}
	f = 0
	i = bd + be<<4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) <= uint32(f) {
		bt = 0
		goto s
	}
	aE = aD + f<<3
	bh = aE + 8
	bi = *(*int32)(unsafe.Add(a, uint32(l7)))
	if uint32(bh) < uint32(bi) {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uint32(cJ*cK) < uint32(bh-bi) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bj = 8
	if base.B2i32(uint32(aF) < uint32(bj))|base.B2i32(uint32(x-aD) < uint32(aF-bj)) != 0 {
		goto c
	}
	bk = 4
	bl = f << (uint(bk) % 32)
	F = i + bl
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	q = aF + bg
	W = x - q
	if uint32(W) < uint32(bk) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	bm = X & 4096
	if bm == 0 {
		goto G
	}
	if uint32(W) < 8 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(bo-100001) < 4294867296 {
		goto c
	}
	Y = bo
	aG = 2
H:
	if X&57344 != 0 {
		goto h
	}
	Z = aG << 2
	aa = X & 4095
	switch aa {
	case 0, 1:
		y = f
		z = i
		goto i
	case 2:
		goto I
	case 3, 4, 11, 19:
		goto J
	case 5, 20, 21:
		goto t
	case 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18:
		goto h
	default:
	}
	if uint32(aa-30) < 2 {
		goto K
	}
	if aa == 64 {
		goto t
	}
	if aa != 71 {
		goto h
	}
	if bm == 0 {
		y = f
		z = i
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	y = f
	z = i
i:
	f = y + 1
	i = z
	goto F
m:
	m.G0 = V + 16
	if aM == -1 {
		t = ba
		goto e
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if cW&1040 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	cX = Fn3419(m, l0, 8447384, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		t = ba
		goto e
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+276)))
	if cZ == 65534 {
		goto L
	}
	bw = 8669357
M:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bw
	N = -2
	m.StepsLeft = b - 1
	c0 = Fn3419(m, l0, 8617628, c+256)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == -1 {
		t = N
		goto e
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+282)))
	switch bx - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bx
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+280)))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bA & 255
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = int32(uint32(bA) >> 8)
	m.StepsLeft = b - 1
	c6 = Fn3419(m, l0, 8814409, c+208)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == -1 {
		t = N
		goto e
	}
u:
	if l8 == 0 {
		goto k
	}
	bB = l8 + 80
	O = 21687040
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if aN == 0 {
		goto v
	}
	eK = *(*int64)(unsafe.Add(a, uint32(bB)))
	eL = *(*int64)(unsafe.Add(a, uint32(O)))
	if eK == eL {
		goto Q
	}
R:
	O = O + 24
	goto P
D:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	aM = -1
	goto m
E:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	aM = -1
	goto m
s:
	bu = -1
	if bt == bu {
		goto S
	}
	bv = 0
T:
	aM = bv
	goto m
c:
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn9523(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(aA))) = aL
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	bt = -1
	goto s
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	goto c
a:
	m.StepsLeft = b
	return 0
G:
	bn = 1
	Y = bn
	aG = bn
	goto H
K:
	if 2 <= uint32(Y) {
		goto U
	}
	aH = i
V:
	bq = Z
	ab = aH + bl + 12
	ac = 0
	aI = aG
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = f + ac
	if base.B2i32(uint32(L) <= uint32(br))|base.B2i32(uint32(Y) <= uint32(ac)) == 0 {
		goto X
	}
	y = br - 1
	z = aH
	goto i
t:
	m.StepsLeft = b - 1
	cQ = Fn3485(m, F, q+Z, x, 8)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto h
	}
	y = f
	z = i
	goto i
J:
	m.StepsLeft = b - 1
	cO = Fn3485(m, F, q+Z, x, 4)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto h
	}
	y = f
	z = i
	goto i
I:
	m.StepsLeft = b - 1
	cM = Fn3485(m, F, q+Z, x, 2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto h
	}
	y = f
	z = i
	goto i
U:
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	bp = Fn3484(m, E, aA, Y)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	aH = bp + (i - cS)
	goto V
X:
	aJ = bq + 4
	if uint32(W) < uint32(aJ) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+aI<<2)))
	if uint32(W) < uint32(ad+aJ) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = q + aJ
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = ad
	aK = 1
	bs = int32(uint32(ad&aK+ad)>>(uint(aK)%32)) + aI
	bq = bs << 2
	ab = ab + 16
	ac = ac + aK
	aI = bs
	goto W
S:
	bv = bu
	goto T
d:
	m.G0 = c + 1408
	m.StepsLeft = b
	return h
Y:
	if p != 0 {
		h = 1
		goto d
	}
	aW = 0
	aX = aW
	ap = aW
	aY = aW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 0 {
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b0&1040 != 0 {
		b2 = b0
		b3 = ap
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	m.StepsLeft = b - 1
	eg = Fn3419(m, l0, 8534156, c+32)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != -1 {
		goto j
	}
	h = -1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 8575416
	h = t
	goto d
k:
	da = *(*int32)(unsafe.Add(a, uint32(c)+268))
	db = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = cp
	bC = 0
	if l8 == bC {
		aO = bC
		goto n
	}
	bD = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dc&1040 == bD {
		aO = bD
		goto n
	}
	bE = l8 + 80
	P = 21687168
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if bF == 0 {
		goto x
	}
	eO = *(*int64)(unsafe.Add(a, uint32(bE)))
	eP = *(*int64)(unsafe.Add(a, uint32(P)))
	if eO == eP {
		goto ac
	}
ad:
	P = P + 24
	goto ab
L:
	bw = 8718855
	goto M
N:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+280)))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = int32(uint32(bz) >> 8)
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bz & 255
	m.StepsLeft = b - 1
	c4 = Fn3419(m, l0, 8814382, c+240)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != -1 {
		goto u
	}
	t = N
	goto e
O:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+280)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = by & 255
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = int32(uint32(by) >> 8)
	m.StepsLeft = b - 1
	c2 = Fn3419(m, l0, 8814353, c+224)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != -1 {
		goto u
	}
	t = N
	goto e
ae:
	if aN == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aN
	m.StepsLeft = b - 1
	c8 = Fn3419(m, l0, 8533777, c+192)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == -1 {
		t = N
		goto e
	}
	goto k
v:
	goto ae
Q:
	eM = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(O+8)))
	if eM == eN {
		goto v
	}
	goto R
n:
	ae = 0
	d = aO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != da {
		goto ag
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if d5&16 == 0 {
		goto y
	}
	if d == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	d6 = Fn3419(m, l0, 8523601, c+48)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != -1 {
		goto y
	}
	am = -2
	an = 1
	ao = 0
o:
	k = am
	n = 1
	o = an
	p = ao
f:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	Fn9523(m, d8)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if o == 0 {
		goto Y
	}
	t = k
	goto e
ai:
	aO = bF
	goto n
x:
	goto ai
ac:
	eQ = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(P+8)))
	if eQ == eR {
		goto x
	}
	goto ad
y:
	bX = 1
	bY = 0
	k = bX
	n = bY
	o = bY
	p = bX
	goto f
ag:
	bG = c + 1328
	g = db + ae<<4
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	dd = m.G0
	G = dd - 32
	m.G0 = G
	af = -168
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = af + 8
	if bI == 0 {
		goto ak
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	if de != bH {
		af = bI
		goto aj
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = df
	m.StepsLeft = b - 1
	dg = Fn9301(m, bG, 64, 8534156, G+16)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
al:
	m.G0 = G + 32
	l = -2
	r = 0
	j = 1
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch H - j {
	case 0:
		e = d
		goto b
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
	}
	if uint32(H-30) < 2 {
		goto aq
	}
	if H == 19 {
		goto ar
	}
	if H == 64 {
		goto as
	}
	if H == 71 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	m.StepsLeft = b - 1
	di = Fn9301(m, bG, 64, 8415894, G)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto al
b:
	ae = ae + 1
	d = e
	goto af
as:
	v = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if v == 0 {
		e = d
		goto b
	}
	if v <= 999999999999999 {
		goto at
	}
	ak = c + 1392
	m.StepsLeft = b - 1
	Fn3467(m, ak, v)
	a = m.M
	b = m.StepsLeft
	R = c + 304
	dT = m.G0
	al = dT - 16
	m.G0 = al
	cr = *(*int64)(unsafe.Add(a, uint32(ak)))
	if cr <= 253402318799 {
		goto au
	}
	ct = cr
av:
	*(*int64)(unsafe.Add(a, uint32(al))) = ct
	m.StepsLeft = b - 1
	dY = Fn9301(m, R, 26, 9065223, al)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aw:
	m.G0 = al + 16
	if R == 0 {
		goto z
	}
	bV = 10
	m.StepsLeft = b - 1
	bW = Fn26275(m, R, bV)
	a = m.M
	b = m.StepsLeft
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if d0 == bV {
		goto ax
	}
	aU = 0
ay:
	if aU == 0 {
		goto z
	}
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(d1)
z:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if d2&1040 != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c + 1328
	m.StepsLeft = b - 1
	d3 = Fn3419(m, l0, 8529477, c+176)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == -1 {
		am = l
		an = j
		ao = r
		goto o
	}
	e = d
	goto b
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aP < 2 {
		e = d
		goto b
	}
	if H == 31 {
		goto az
	}
	bJ = 1
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = bK
	A = 0
	aQ = aP
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aQ == 0)|(base.B2i32(1023 < uint32(A))|base.B2i32(uint32(bK+aP) <= uint32(ag))) != 0 {
		goto A
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aR == 0 {
		goto A
	}
	if uint32((aR-32)&255) <= 94 {
		goto aC
	}
	bL = A
aD:
	ag = ag + bJ
	A = bL
	aQ = aQ - 1
	goto aB
ap:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dz&1040 != 0 {
		e = d
		goto b
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 1328
	m.StepsLeft = b - 1
	dA = Fn3419(m, l0, 8670580, c+128)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != -1 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
ao:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dw&1040 != 0 {
		e = d
		goto b
	}
	e0 = *(*float32)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_promote_f32(e0)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 1328
	m.StepsLeft = b - 1
	dx = Fn3419(m, l0, 8670580, c+112)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != -1 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
ar:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if ds&1040 != 0 {
		e = d
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 1328
	m.StepsLeft = b - 1
	du = Fn3419(m, l0, 8422589, c+96)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
an:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if do&1040 != 0 {
		e = d
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 1328
	m.StepsLeft = b - 1
	dq = Fn3419(m, l0, 8818012, c+80)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != -1 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
am:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dk&1040 != 0 {
		e = d
		goto b
	}
	dl = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 1328
	m.StepsLeft = b - 1
	dm = Fn3419(m, l0, 8769278, c - -64)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != -1 {
		e = d
		goto b
	}
	k = l
	n = 1
	o = j
	p = r
	goto f
az:
	bJ = 2
	goto aA
aE:
	bM = c + 304
	if A == 1024 {
		goto aF
	}
	bN = A
aG:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+bN))) = uint8(bO)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dC&1040 == bO {
		goto aH
	}
	if d != 0 {
		e = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if dG != 18 {
		e = 0
		goto b
	}
	m.StepsLeft = b - 1
	dH = Fn3488(m, c+304, 21687088)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	e = dH
	goto b
A:
	goto aE
aC:
	*(*uint8)(unsafe.Add(a, uint32(c+304+A))) = uint8(aR)
	bL = A + 1
	goto aD
aF:
	bN = 1023
	goto aG
aH:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if dD == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 1328
	m.StepsLeft = b - 1
	dE = Fn3419(m, l0, 8529477, c+144)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != -1 {
		e = d
		goto b
	}
	am = l
	an = j
	ao = 0
	goto o
at:
	Q = c + 304
	bP = 0
	ah = m.G0
	B = ah + -64
	m.G0 = B
	eS = base.I64_div_s(v, int64(36000000000))
	bQ = base.I32_rem_s(base.I32_wrap_i64(eS), int32(24))
	eT = base.I64_div_s(v, int64(600000000))
	cq = 60
	eU = base.I64_rem_s(eT, cq)
	eV = base.I64_div_s(v, int64(10000000))
	eW = base.I64_rem_s(eV, cq)
	if uint64(v-864000000000) <= 18446742345709551616 {
		goto aI
	}
	if bQ == 0 {
		aj = bP
		goto aJ
	}
	ai = bP
aK:
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bQ
	m.StepsLeft = b - 1
	dK = Fn9301(m, ai+Q, 64-ai, 8948927, ah+-32)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bS = dK + ai
	if 64 <= uint32(bS) {
		goto p
	}
	aj = bS
aJ:
	*(*uint32)(unsafe.Add(a, uint32(B)+16)) = uint32(eU)
	m.StepsLeft = b - 1
	dM = Fn9301(m, aj+Q, 64-aj, 8948927, ah+-48)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aS = dM + aj
	if 64 <= uint32(aS) {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(eW)
	m.StepsLeft = b - 1
	dO = Fn9301(m, aS+Q, 64-aS, 8813656, B)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
p:
	m.G0 = B - -64
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dQ&1040 != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 1328
	m.StepsLeft = b - 1
	dR = Fn3419(m, l0, 8529477, c+160)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != -1 {
		e = d
		goto b
	}
	am = l
	an = j
	ao = r
	goto o
aI:
	eX = base.I64_div_s(v, int64(864000000000))
	*(*uint32)(unsafe.Add(a, uint32(B)+48)) = uint32(eX)
	m.StepsLeft = b - 1
	bR = Fn9301(m, Q, 64, 9004707, ah+-16)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if uint32(bR) < 64 {
		ai = bR
		goto aK
	}
	goto p
au:
	dU = m.G0
	s = dU - 48
	m.G0 = s
	cs = *(*int64)(unsafe.Add(a, uint32(ak)))
	if 18310926899920143615 <= uint64(cs-67908586878892801) {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[8])) = 61
	aT = 0
aN:
	if aT != 0 {
		goto aO
	}
	bU = 0
aP:
	m.G0 = s + 48
	if bU != 0 {
		goto aw
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	ct = eZ
	goto av
aL:
	bT = 0
	m.StepsLeft = b - 1
	Fn26142(m, s+32, s+36, bT, s+40)
	a = m.M
	b = m.StepsLeft
	eY = int64(*(*int32)(unsafe.Add(a, uint32(s)+36)))
	m.StepsLeft = b - 1
	dV = Fn26141(m, cs+eY, s)
	a = m.M
	b = m.StepsLeft
	if bT <= dV {
		aT = s
		goto aN
	}
	goto aM
aO:
	m.StepsLeft = b - 1
	dW = Fn26139(m, aT, R)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bU = dW
	goto aP
ax:
	aU = bW
	goto ay
ah:
	aV = 0
	k = aV
	n = 1
	o = aV
	p = aV
	goto f
j:
	h = 1
	goto d
B:
	if n == 0 {
		h = k
		goto d
	}
	ar = -1
	m.StepsLeft = b - 1
	ek = Fn3483(m, l1, l2, l3, l4, l5, l6, 8655721, l7)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == -1 {
		h = ar
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b4&1040 == 0 {
		goto aQ
	}
	if b4&16 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	eG = Fn3419(m, l0, 8978092, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == -1 {
		h = ar
		goto d
	}
	goto j
w:
	if b2&16 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b3
	m.StepsLeft = b - 1
	ei = Fn3419(m, l0, 8523601, c+16)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != -1 {
		goto j
	}
	h = -1
	goto d
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b1&1040 == 0 {
		goto B
	}
	b2 = b1
	b3 = 8752919
	goto w
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if uint32(ea) <= uint32(aX) {
		goto aR
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l6)))
	aZ = eb + aY
	aq = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != 32 {
		goto aT
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ed&1040 != 0 {
		goto aU
	}
	bZ = 21686944
aV:
	m.StepsLeft = b - 1
	ee = Fn3488(m, c+1328, bZ)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aX = aX + 1
	ap = ee
	aY = aY + 136
	goto Z
aT:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(c+1328+aq))) = uint8(ec)
	aZ = aZ + 2
	aq = aq + 1
	goto aS
aU:
	bZ = 21686992
	goto aV
aQ:
	m.StepsLeft = b - 1
	em = Fn3419(m, l0, 8838806, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == -1 {
		h = ar
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	eo = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	I = b5 + eo*ep
	as = b5
	S = -528
	at = 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < uint32(as+2) {
		goto q
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if b6 == 0 {
		goto q
	}
	b7 = b6 + as
	if uint32(I) < uint32(b7) {
		goto q
	}
	as = b7
	S = S + 528
	at = at - 1
	goto aW
aX:
	b8 = -1
	if at == 1 {
		a7 = b8
		goto r
	}
	m.StepsLeft = b - 1
	au = Fn9583(m, S+536)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+276))) = au
	if au == 0 {
		a7 = b8
		goto r
	}
	a0 = au + 8
	if S != 0 {
		goto aY
	}
aZ:
	b9 = 0
	er = *(*int32)(unsafe.Add(a, uint32(l7)))
	J = b9
	av = 0
	C = er
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b9-at) <= uint32(J) {
		goto C
	}
	u = a0 + av*528
	if uint32(I) < uint32(C+2) {
		goto l
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ca)
	a1 = a0 + J*528
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(ca)
	cb = C + 8
	if uint32(I) < uint32(cb) {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cc & 65535
	a2 = C + 16
	if uint32(I) < uint32(a2) {
		goto l
	}
	cu = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = cu
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(a3) <= 13 {
		goto a1
	}
	cd = 255
	ce = (a3 - 14) & 65535
	if uint32(cd) <= uint32(ce) {
		goto a2
	}
	aw = ce
a3:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aw)
	cf = aw << 1
	if uint32(I) < uint32(a2+cf) {
		goto l
	}
	cg = u + 16
	a4 = a2
	a5 = cg
	a6 = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6) < uint32(aw) {
		goto a5
	}
	eu = 0
	*(*uint16)(unsafe.Add(a, uint32(cg+cf))) = uint16(eu)
	ci = J + 1
	cj = J
a6:
	J = ci
	av = cj
	C = C + a3
	goto a0
q:
	goto aX
r:
	if a7 == -1 {
		h = ar
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ax = ew + 552
	ay = 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ex = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(ex) <= uint32(ay) {
		goto a8
	}
	a8 = c + 304
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ax-16))))
	a9 = ax
	T = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != cl {
		goto ba
	}
	cn = cl
bb:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+a8))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(c)+276))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if ay == eA-1 {
		goto bc
	}
	co = 9061476
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = co
	m.StepsLeft = b - 1
	eB = Fn3419(m, l0, 8521639, c)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != -1 {
		ax = ax + 528
		ay = ay + 1
		goto a7
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	Fn9523(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	h = -1
	goto d
aY:
	base.MemoryFill(m, a0, int32(0), S)
	goto aZ
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	a7 = 0
	goto r
be:
	ev = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ev)
	goto C
l:
	goto be
a1:
	es = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(es)
	ci = J
	cj = av
	goto a6
a2:
	aw = cd
	goto a3
a5:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(et)
	ch = 2
	a4 = a4 + ch
	a5 = a5 + ch
	a6 = a6 + 1
	goto a4
a8:
	m.StepsLeft = b - 1
	Fn9523(m, ck)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto j
bf:
	*(*uint8)(unsafe.Add(a, uint32(T+a8))) = uint8(cm)
	a9 = a9 + 2
	T = T + 1
	goto a9
ba:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if cm != 0 {
		goto bf
	}
	cn = T
	goto bb
bc:
	co = 8838725
	goto bd
}
func Fn3712(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, dp, d, h, dq, dr, ds, aw, dt, du, dv, dw, dx, dy, j, dz int32
	var dA, dB, c, dC, k, dD, dE, i, bp, dF, dG, ax, dH, dI, bq, dJ int32
	var dK, br, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bs, dV, dW, bt int32
	var dX, dY, ay, bu, bv, dZ, d0, d1, d2, bw, bx, by, d3, d4, bz, bA int32
	var bB, d5, d6, d7, d8, bC, d9, ea, bD, eb, ec, ed, ee, ef, l, bE int32
	var bF, bG, eg, bH, eh, ei, az, ej, ek, bI, el, em, bJ, en, eo, aA int32
	var ep, bK, bL, bM, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, aB, bN, bO, eE, bP, bQ, bR, eF, eG, aC, aD, aE, bS, eH int32
	var eI, bT, bU, eJ, eK, eL, eM, eN, K, L, aF, eO, eP, bV, bW, bX int32
	var bY, eQ, eR, bZ, eS, b0, eT, eU, b1, aG, b2, q, eV, aH, eW, b3 int32
	var b4, eX, eY, eZ, e0, e1, e2, e3, g, e4, e5, f, n, b5, b6, aI int32
	var e6, aJ, b7, b8, e7, e8, e9, fa, fb, fc, b9, fd, fe, ff, fg, fh int32
	var fi, fj, ca, r, cb, fk, cc, N, fl, cd, ce, fm, fn, fo, fp, s int32
	var fq, O, cf, fr, fs, cg, ft, o, aK, fu, fv, fw, fx, fy, fz, ch int32
	var ci, cj, aL, fA, P, Q, R, fB, fC, ck, fD, fE, fF, fG, fH, fI int32
	var fJ, t, cl, fK, cm, S, fL, cn, co, fM, fN, cp, fO, fP, T, U int32
	var aM, fQ, V, cq, cr, cs, aN, fR, fS, aO, u, W, aP, fT, X, ct int32
	var cu, cv, aQ, fU, fV, aR, v, Y, aS, fW, Z, cw, cx, cy, aT, fX int32
	var fY, aU, w, x, aV, fZ, aa, cz, cA, cB, aW, f0, f1, aX, y, aY int32
	var f2, aZ, a0, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ab, ac int32
	var a1, ge, ad, cC, cD, cE, a2, gf, gg, a3, z, ae, a4, gh, af, cF int32
	var cG, cH, a5, gi, gj, a6, A, ag, a7, gk, ah, cI, cJ, cK, a8, gl int32
	var gm, a9, B, C, ba, gn, ai, cL, cM, cN, bb, gp, gq, bc, D, bd int32
	var gr, be, cO, cP, cQ, aj, ak, al, am, cR, gs, cS, bf, cT, E, gt int32
	var gu, cU, an, ao, cV, bg, cW, gv, gw, gx, gy, gz, cX, gA, gB, gC int32
	var gD, gE, gF, gG, gH, F, cY, gI, cZ, ap, gJ, c0, c1, gK, gL, bh int32
	var gM, gN, aq, gO, c2, gP, gQ, gR, bi, gS, bj, c3, c4, gT, gU, gV int32
	var gW, gX, gY, c5, gZ, g0, g1, g2, g3, g4, g5, g6, c6, G, c7, g7 int32
	var bk, H, g8, bl, g9, ha, hb, ar, hc, c8, hd, c9, he, hf, as, hg int32
	var da, hh, db, dc, hi, hj, hk, hl, bm, hm, bn, dd, de, hn, ho, hp int32
	var hq, hr, hs, df, ht, hu, hv, hw, hx, hy, hz, dg, I, dh, hA, di int32
	var at, hB, dj, dk, hC, hD, hE, hF, au, bo, dl, hG, hH, av, hI, dm int32
	var hJ, dn, e, hK, hL, hM, hN, J int32
	var do int64
	p = 0
	dp = m.G0
	d = dp - 48
	m.G0 = d
	m.StepsLeft = b - 1
	h = Fn3479(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if h == 0 {
		J = p
		goto h
	}
	m.StepsLeft = b - 1
	dr = Fn3810(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto e
	}
	aw = h + 4
	m.StepsLeft = b - 1
	dt = Fn3812(m, aw, l0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dv = Fn3810(m, h+8, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dx = Fn3810(m, h+10, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto e
	}
	j = h + 12
	m.StepsLeft = b - 1
	dz = Fn3812(m, j, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto e
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if dB != 19778 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn3479(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = c + 4
	m.StepsLeft = b - 1
	dD = Fn3812(m, k, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	switch i - 12 {
	case 0:
		goto R
	case 1, 2, 3:
		goto b
	case 4:
		goto o
	default:
	}
	switch i - 52 {
	case 0, 4:
		goto i
	case 1, 2, 3:
		goto b
	default:
	}
	if i == 40 {
		goto i
	}
	if i == 64 {
		goto o
	}
	if i == 124 {
		goto i
	}
	if i != 108 {
		goto b
	}
i:
	bp = c + 8
	m.StepsLeft = b - 1
	dF = Fn3812(m, bp, l0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto b
	}
	ax = c + 12
	m.StepsLeft = b - 1
	dH = Fn3812(m, ax, l0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto b
	}
	bq = c + 18
	m.StepsLeft = b - 1
	dJ = Fn3810(m, bq, l0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		goto b
	}
	br = c + 20
	m.StepsLeft = b - 1
	dL = Fn3810(m, br, l0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn3812(m, c+24, l0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dP = Fn3812(m, c+28, l0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dR = Fn3812(m, c+32, l0)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dT = Fn3812(m, c+36, l0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto b
	}
	bs = c + 40
	m.StepsLeft = b - 1
	dV = Fn3812(m, bs, l0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto b
	}
	bt = c + 44
	m.StepsLeft = b - 1
	dX = Fn3812(m, bt, l0)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = -2147483648
	if ay|bu == bu {
		goto b
	}
	if ay < 0 {
		goto S
	}
	bv = p
T:
	dZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dZ)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bv)
	if uint32(i) < 41 {
		goto p
	}
	if uint32(i) < 52 {
		goto b
	}
	d0 = base.B2i32(55 < uint32(i))
	m.StepsLeft = b - 1
	d1 = Fn3713(m, l0, c, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto b
	}
	if 55 < uint32(i) {
		goto U
	}
	bw = -12
V:
	bx = bw + i - 39
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bx - 1
	if by == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	d3 = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		bx = by
		goto W
	}
b:
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	J = p
h:
	m.G0 = d + 48
	m.StepsLeft = b
	return J
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	J = p
	goto h
q:
	J = 0
	goto h
r:
	if g == 0 {
		goto X
	}
	f = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	switch n - f {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2, 4, 5, 6:
		e = f
		goto c
	case 3:
		goto aa
	case 7:
		goto ab
	default:
	}
	b5 = 16
	b6 = n - b5
	if uint32(b5) < uint32(b6) {
		e = f
		goto c
	}
	if int32(1)<<(uint(b6)%32)&65793 != 0 {
		goto ac
	}
	e = f
c:
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if e == 0 {
		J = g
		goto h
	}
	m.StepsLeft = b - 1
	Fn3862(m, g)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto q
ad:
	m.StepsLeft = b - 1
	e2 = Fn3860(m, b4, b3)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	g = e2
	goto r
j:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS < eH+14 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(aE != 1)|base.B2i32(eI|bS < 0) != 0 {
		goto b
	}
	bT = 1
	bU = aC&65535 - bT
	if base.B2i32(31 < uint32(bU))|base.B2i32(bT<<(uint(bU)%32)&-2139062133 == 0) != 0 {
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eJ != 0 {
		goto ae
	}
af:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	eM = Fn3835(m, aD, eL)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if L < 0 {
		goto b
	}
	aF = 0
	if base.B2i32(K == aF)|base.B2i32(L == aF) == aF {
		goto ag
	}
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(6 < uint32(bV))|base.B2i32(int32(1)<<(uint(bV)%32)&73 == 0) != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	eQ = Fn3835(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ != 0 {
		goto b
	}
	bZ = bX * bY
	if 2147483616 < bZ {
		goto b
	}
	eS = base.I32_div_s(bZ+31, int32(32))
	b0 = eS << 2
	m.StepsLeft = b - 1
	eT = Fn3835(m, b0, bW)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = b0 * bW
	if b1 != aG {
		goto ai
	}
	b2 = 0
aj:
	if b2 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	if q == 0 {
		goto k
	}
	if aG < 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = eV + aG
	if q < aH {
		goto ak
	}
al:
	if q <= aH {
		goto k
	}
	if 1048577 <= q-aH {
		goto b
	}
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if eX < 16 {
		goto ad
	}
	m.StepsLeft = b - 1
	eY = Fn3861(m, b4, b3)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	g = eY
	goto r
o:
	m.StepsLeft = b - 1
	eh = Fn3812(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto b
	}
	az = c + 12
	m.StepsLeft = b - 1
	ej = Fn3812(m, az, l0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto b
	}
	bI = c + 18
	m.StepsLeft = b - 1
	el = Fn3810(m, bI, l0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto b
	}
	bJ = c + 20
	m.StepsLeft = b - 1
	en = Fn3810(m, bJ, l0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	aA = c + 24
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ep == 16 {
		goto am
	}
	m.StepsLeft = b - 1
	eq = Fn3812(m, aA, l0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	es = Fn3812(m, c+28, l0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eu = Fn3812(m, c+32, l0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ew = Fn3812(m, c+36, l0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ey = Fn3812(m, c+40, l0)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eA = Fn3812(m, c+44, l0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eC = Fn3814(m, d, 24, l0)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
an:
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	bN = -2147483648
	if aB|bN == bN {
		goto b
	}
	if aB < 0 {
		goto ao
	}
	bO = p
ap:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(eE)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP <= 0 {
		goto b
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bI))))
	if bQ <= 0 {
		goto b
	}
	bR = int32(*(*int16)(unsafe.Add(a, uint32(bJ))))
	if bR <= 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eF < 0 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eG < 0 {
		goto b
	}
	aC = bR
	aD = bP
	aE = bQ
	goto j
R:
	m.StepsLeft = b - 1
	d7 = Fn3810(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto b
	}
	bC = c + 12
	m.StepsLeft = b - 1
	d9 = Fn3810(m, bC, l0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto b
	}
	bD = c + 18
	m.StepsLeft = b - 1
	eb = Fn3810(m, bD, l0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ed = Fn3810(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		goto b
	}
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ef)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	switch l - 4 {
	case 0, 4:
		goto s
	case 1, 2, 3:
		goto b
	default:
	}
	if base.B2i32(l == 1)|base.B2i32(l == 24) != 0 {
		goto s
	}
	if l != 16 {
		goto b
	}
s:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bE)
	if uint32(l) < 9 {
		goto aq
	}
	bF = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG <= 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eg <= 0 {
		goto b
	}
	bH = int32(*(*int16)(unsafe.Add(a, uint32(bD))))
	if bH <= 0 {
		goto b
	}
	aC = l
	aD = bG
	aE = bH
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0 - ay
	bv = 1
	goto T
p:
	bz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bz <= 0 {
		goto b
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(bq))))
	if bA <= 0 {
		goto b
	}
	bB = int32(*(*int16)(unsafe.Add(a, uint32(br))))
	if bB <= 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d5 < 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 0 <= d6 {
		aC = bB
		aD = bz
		aE = bA
		goto j
	}
	goto b
U:
	bw = -16
	goto V
aq:
	bF = bE << (uint(l) % 32)
	goto ar
am:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(aA))) = do
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bK
	bL = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if bL < 9 {
		goto as
	}
	bM = bK
at:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	goto an
as:
	bM = int32(1) << (uint(bL) % 32)
	goto at
ao:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0 - aB
	bO = 1
	goto ap
ae:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(eK-1) < 2 {
		goto b
	}
	goto af
ag:
	eO = base.I32_div_u_s(K, L)
	if 1000 < uint32(eO) {
		goto b
	}
	eP = base.I32_div_u_s(L, K)
	if 1000 < uint32(eP) {
		goto b
	}
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if q != eW+14 {
		goto b
	}
	goto al
X:
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto q
d:
	e = 1
	goto c
Z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm
	hm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hm != 0 {
		e = f
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bn == 0 {
		goto au
	}
	if 4 < uint32(bn) {
		e = f
		goto c
	}
	de = bn
av:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	ho = Fn3714(m, g, l0, de, base.B2i32(hn == 2))
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		e = f
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hq
	m.StepsLeft = b - 1
	hr = Fn3816(m, l0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if hr != df {
		goto aw
	}
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hw = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	hx = Fn3715(m, hv, hw, d+44)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 0 {
		e = f
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dg = 0
	I = dg
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dh <= I {
		e = dg
		goto c
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if hA != 0 {
		goto az
	}
	di = dh + (I ^ -1)
aA:
	at = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hB <= at {
		goto aC
	}
	m.StepsLeft = b - 1
	hE = Fn3808(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	if hE == 0 {
		goto d
	}
	au = 6
	bo = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au < 0 {
		goto t
	}
	dl = bo>>1 + at
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hG <= dl {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	av = hH >> (uint(au) % 32) & 3
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	hI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hI <= av {
		goto d
	}
	dm = g + 3088 + av<<2
	hJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hJ != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn3874(m, g, dl, di, av)
	a = m.M
	b = m.StepsLeft
	dn = 2
	au = au - dn
	bo = bo + dn
	goto aD
g:
	e = 0
	goto c
aa:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bi
	gS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch gS {
	case 0, 2:
		goto aG
	default:
		e = f
		goto c
	}
ab:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cR
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1 < uint32(gs) {
		e = f
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bf == 0 {
		goto aH
	}
	if 1024 < uint32(bf) {
		e = f
		goto c
	}
	E = bf
aI:
	gt = *(*int32)(unsafe.Add(a, uint32(j)))
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if cS == 2 {
		goto aJ
	}
	cU = 3
aK:
	an = base.I32_div_s(gt-gu-14, cU)
	if an <= 0 {
		e = f
		goto c
	}
	if uint32(E) < uint32(an) {
		goto aL
	}
	ao = an
aM:
	if base.B2i32(uint32(ao) < 257)&base.B2i32(uint32(E) <= uint32(an)) == 0 {
		goto aN
	}
	cW = E
aO:
	m.StepsLeft = b - 1
	gv = Fn3714(m, g, l0, cW, base.B2i32(cS == 2))
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		e = f
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gx
	m.StepsLeft = b - 1
	gy = Fn3816(m, l0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if gy != cX {
		goto aP
	}
aQ:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gD = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	gE = Fn3715(m, gC, gD, d+44)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 0 {
		e = f
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch gG {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
		e = f
		goto c
	}
ac:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 32 {
		goto aT
	}
	switch aK {
	case 0:
		ch = 65280
		ci = 16711680
		cj = 255
		goto u
	default:
		e = f
		goto c
	case 3:
		goto l
	case 6:
		goto m
	}
Y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aI
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e6 != 0 {
		e = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aJ == 0 {
		goto aU
	}
	if 2 < uint32(aJ) {
		e = f
		goto c
	}
	b8 = aJ
aV:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	e8 = Fn3714(m, g, l0, b8, base.B2i32(e7 == 2))
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		e = f
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	m.StepsLeft = b - 1
	fb = Fn3816(m, l0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb != b9 {
		goto aW
	}
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	fh = Fn3715(m, ff, fg, d+44)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		e = f
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ca = 0
	r = ca
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cb <= r {
		e = ca
		goto c
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fk != 0 {
		goto aZ
	}
	cc = cb + (r ^ -1)
a0:
	N = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fl <= N {
		goto a2
	}
	m.StepsLeft = b - 1
	fo = Fn3808(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto d
	}
	s = 0
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 8 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	O = int32(uint32(fq<<(uint(s)%32)&128) >> 7)
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	cf = N + s
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fr <= cf {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fs <= O {
		goto d
	}
	cg = g + 3088 + O<<2
	ft = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ft != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn3874(m, g, cf, cc, O)
	a = m.M
	b = m.StepsLeft
	s = s + 1
	goto a3
aU:
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b7
	b8 = b7
	goto aV
aW:
	m.StepsLeft = b - 1
	fd = Fn3815(m, l0, b9)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd == 0 {
		e = f
		goto c
	}
	goto aX
aZ:
	cc = r
	goto a0
a6:
	r = r + 1
	goto aY
a2:
	cd = fj + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = cd - 1
	if ce <= 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	fm = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		cd = ce
		goto a7
	}
	goto d
a8:
	N = N + 8
	goto a1
v:
	goto a8
a4:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	goto a5
f:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	fA = base.B2i32(aL != 16)
	if base.B2i32(aL != 32)&fA != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if P == 0 {
		e = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Q == 0 {
		e = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(R == 0)|Q&P|(R&P|Q&R) != 0 {
		e = f
		goto c
	}
	if aL != 16 {
		goto w
	}
	if 65535 < uint32(Q|P|R) {
		e = f
		goto c
	}
w:
	m.StepsLeft = b - 1
	fB = Fn3816(m, l0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if fB != ck {
		goto a9
	}
ba:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fG = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	fH = Fn3715(m, fF, fG, d)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH != 0 {
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl <= t {
		goto g
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fK != 0 {
		goto bc
	}
	cm = cl + (t ^ -1)
bd:
	S = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fL <= S {
		goto bf
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cp != 24 {
		goto bg
	}
	a0 = 1
	m.StepsLeft = b - 1
	f3 = Fn3808(m, d+36, l0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 == 0 {
		e = a0
		goto c
	}
	m.StepsLeft = b - 1
	f5 = Fn3808(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		e = a0
		goto c
	}
	m.StepsLeft = b - 1
	f7 = Fn3808(m, d+44, l0)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 == 0 {
		e = a0
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aj = gb
	ak = f9
	al = ga
	am = 0
n:
	m.StepsLeft = b - 1
	Fn3874(m, g, S, cm, al<<8+ak+aj<<16+am<<24)
	a = m.M
	b = m.StepsLeft
	S = S + 1
	goto be
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ci
	goto f
m:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if fx != 40 {
		goto f
	}
	m.StepsLeft = b - 1
	fy = Fn3713(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		e = f
		goto c
	}
	goto f
bh:
	if n != 16 {
		e = f
		goto c
	}
	goto m
l:
	fu = *(*int32)(unsafe.Add(a, uint32(k)))
	if fu != 40 {
		goto f
	}
	m.StepsLeft = b - 1
	fv = Fn3713(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto d
	}
	goto f
bi:
	switch aK {
	case 0:
		goto f
	default:
		e = f
		goto c
	case 3:
		goto bj
	case 6:
		goto bh
	}
aT:
	if n != 16 {
		goto bi
	}
	switch aK {
	case 0:
		ch = 992
		ci = 31744
		cj = 31
		goto u
	default:
		e = f
		goto c
	case 3:
		goto l
	case 6:
		goto m
	}
bj:
	if n == 24 {
		e = f
		goto c
	}
	goto l
a9:
	m.StepsLeft = b - 1
	fD = Fn3815(m, l0, ck)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		goto d
	}
	goto ba
bc:
	cm = t
	goto bd
x:
	aj = cO
	ak = cP
	al = cQ
	am = 0
	goto n
bk:
	t = t + 1
	goto bb
bf:
	cn = fJ + 1
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = cn - 1
	if co <= 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	fM = Fn3808(m, d+44, l0)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		cn = co
		goto bl
	}
	goto d
bm:
	m.StepsLeft = b - 1
	gc = Fn3812(m, d+28, l0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a1 = 0
	if ac == a1 {
		a3 = a1
		goto y
	}
	m.StepsLeft = b - 1
	ge = Fn3720(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn3719(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad <= 0 {
		a3 = a1
		goto y
	}
	cC = int32(uint32(ab&ac) >> (uint(ge) % 32))
	if 32 <= uint32(ad) {
		goto bn
	}
	cD = cC * 255
	cE = -1
	a2 = int32(int64(cE<<(uint(ad)%32)) ^ int64(cE))
	if 8 <= uint32(ad) {
		goto bo
	}
	gg = base.I32_div_u_s(int32(uint32(a2)>>1)+cD, a2)
	a3 = gg
y:
	z = a3
z:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = 0
	if ae == a4 {
		a6 = a4
		goto A
	}
	m.StepsLeft = b - 1
	gh = Fn3720(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn3719(m, ae)
	a = m.M
	b = m.StepsLeft
	if af <= 0 {
		a6 = a4
		goto A
	}
	cF = int32(uint32(ab&ae) >> (uint(gh) % 32))
	if 32 <= uint32(af) {
		goto bp
	}
	cG = cF * 255
	cH = -1
	a5 = int32(int64(cH<<(uint(af)%32)) ^ int64(cH))
	if 8 <= uint32(af) {
		goto bq
	}
	gj = base.I32_div_u_s(int32(uint32(a5)>>1)+cG, a5)
	a6 = gj
A:
	A = a6
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a7 = 0
	if ag == a7 {
		a9 = a7
		goto C
	}
	m.StepsLeft = b - 1
	gk = Fn3720(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn3719(m, ag)
	a = m.M
	b = m.StepsLeft
	if ah <= 0 {
		a9 = a7
		goto C
	}
	cI = int32(uint32(ab&ag) >> (uint(gk) % 32))
	if 32 <= uint32(ah) {
		goto br
	}
	cJ = cI * 255
	cK = -1
	a8 = int32(int64(cK<<(uint(ah)%32)) ^ int64(cK))
	if 8 <= uint32(ah) {
		goto bs
	}
	gm = base.I32_div_u_s(int32(uint32(a8)>>1)+cJ, a8)
	a9 = gm
C:
	B = a9
D:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C == 0 {
		cO = z
		cP = B
		cQ = A
		goto x
	}
	ba = 0
	if C == ba {
		bc = ba
		goto E
	}
	m.StepsLeft = b - 1
	gn = Fn3720(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn3719(m, C)
	a = m.M
	b = m.StepsLeft
	if ai <= 0 {
		bc = ba
		goto E
	}
	cL = int32(uint32(ab&C) >> (uint(gn) % 32))
	if 32 <= uint32(ai) {
		goto bt
	}
	cM = cL * 255
	cN = -1
	bb = int32(int64(cN<<(uint(ai)%32)) ^ int64(cN))
	if 8 <= uint32(ai) {
		goto bu
	}
	gq = base.I32_div_u_s(int32(uint32(bb)>>1)+cM, bb)
	bc = gq
E:
	D = bc
F:
	if D <= 0 {
		goto bv
	}
	if 254 < uint32(D) {
		goto bw
	}
	bd = 127
	gr = base.I32_div_u_s((D*bd+bd)&65535, int32(255))
	be = bd - gr
G:
	aj = z
	ak = B
	al = A
	am = be
	goto n
bg:
	if cp != 16 {
		goto bm
	}
	m.StepsLeft = b - 1
	fO = Fn3810(m, d+34, l0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = 0
	if U == aM {
		aO = aM
		goto H
	}
	m.StepsLeft = b - 1
	fQ = Fn3720(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn3719(m, U)
	a = m.M
	b = m.StepsLeft
	if V <= 0 {
		aO = aM
		goto H
	}
	cq = int32(uint32(T&U) >> (uint(fQ) % 32))
	if 32 <= uint32(V) {
		goto bx
	}
	cr = cq * 255
	cs = -1
	aN = int32(int64(cs<<(uint(V)%32)) ^ int64(cs))
	if 8 <= uint32(V) {
		goto by
	}
	fS = base.I32_div_u_s(int32(uint32(aN)>>1)+cr, aN)
	aO = fS
H:
	u = aO
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = 0
	if W == aP {
		aR = aP
		goto J
	}
	m.StepsLeft = b - 1
	fT = Fn3720(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn3719(m, W)
	a = m.M
	b = m.StepsLeft
	if X <= 0 {
		aR = aP
		goto J
	}
	ct = int32(uint32(T&W) >> (uint(fT) % 32))
	if 32 <= uint32(X) {
		goto bz
	}
	cu = ct * 255
	cv = -1
	aQ = int32(int64(cv<<(uint(X)%32)) ^ int64(cv))
	if 8 <= uint32(X) {
		goto bA
	}
	fV = base.I32_div_u_s(int32(uint32(aQ)>>1)+cu, aQ)
	aR = fV
J:
	v = aR
K:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aS = 0
	if Y == aS {
		aU = aS
		goto L
	}
	m.StepsLeft = b - 1
	fW = Fn3720(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn3719(m, Y)
	a = m.M
	b = m.StepsLeft
	if Z <= 0 {
		aU = aS
		goto L
	}
	cw = int32(uint32(T&Y) >> (uint(fW) % 32))
	if 32 <= uint32(Z) {
		goto bB
	}
	cx = cw * 255
	cy = -1
	aT = int32(int64(cy<<(uint(Z)%32)) ^ int64(cy))
	if 8 <= uint32(Z) {
		goto bC
	}
	fY = base.I32_div_u_s(int32(uint32(aT)>>1)+cx, aT)
	aU = fY
L:
	w = aU
M:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if x == 0 {
		cO = u
		cP = w
		cQ = v
		goto x
	}
	aV = 0
	if x == aV {
		aX = aV
		goto N
	}
	m.StepsLeft = b - 1
	fZ = Fn3720(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn3719(m, x)
	a = m.M
	b = m.StepsLeft
	if aa <= 0 {
		aX = aV
		goto N
	}
	cz = int32(uint32(T&x) >> (uint(fZ) % 32))
	if 32 <= uint32(aa) {
		goto bD
	}
	cA = cz * 255
	cB = -1
	aW = int32(int64(cB<<(uint(aa)%32)) ^ int64(cB))
	if 8 <= uint32(aa) {
		goto bE
	}
	f1 = base.I32_div_u_s(int32(uint32(aW)>>1)+cA, aW)
	aX = f1
N:
	y = aX
O:
	if y <= 0 {
		goto bF
	}
	if 254 < uint32(y) {
		goto bG
	}
	aY = 127
	f2 = base.I32_div_u_s((y*aY+aY)&65535, int32(255))
	aZ = aY - f2
P:
	aj = u
	ak = w
	al = v
	am = aZ
	goto n
bx:
	u = int32(uint32(cq) >> 24)
	goto I
by:
	fR = base.I32_div_u_s(cr, aN)
	u = fR
	goto I
bz:
	v = int32(uint32(ct) >> 24)
	goto K
bA:
	fU = base.I32_div_u_s(cu, aQ)
	v = fU
	goto K
bB:
	w = int32(uint32(cw) >> 24)
	goto M
bC:
	fX = base.I32_div_u_s(cx, aT)
	w = fX
	goto M
bD:
	y = int32(uint32(cz) >> 24)
	goto O
bE:
	f0 = base.I32_div_u_s(cA, aW)
	y = f0
	goto O
bF:
	aZ = 127
	goto P
bG:
	aZ = 0
	goto P
bn:
	z = int32(uint32(cC) >> 24)
	goto z
bo:
	gf = base.I32_div_u_s(cD, a2)
	z = gf
	goto z
bp:
	A = int32(uint32(cF) >> 24)
	goto B
bq:
	gi = base.I32_div_u_s(cG, a5)
	A = gi
	goto B
br:
	B = int32(uint32(cI) >> 24)
	goto D
bs:
	gl = base.I32_div_u_s(cJ, a8)
	B = gl
	goto D
bt:
	D = int32(uint32(cL) >> 24)
	goto F
bu:
	gp = base.I32_div_u_s(cM, bb)
	D = gp
	goto F
bv:
	be = 127
	goto G
bw:
	be = 0
	goto G
aH:
	cT = 256
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cT
	E = cT
	goto aI
aJ:
	cU = 4
	goto aK
aL:
	ao = E
	goto aM
aN:
	cV = 256
	if uint32(cV) <= uint32(ao) {
		goto bH
	}
	bg = ao
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bg
	cW = bg
	goto aO
bH:
	bg = cV
	goto bI
aP:
	m.StepsLeft = b - 1
	gA = Fn3815(m, l0, cX)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		e = f
		goto c
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	gQ = Fn3718(m, g, l0, c)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ != 0 {
		e = f
		goto c
	}
	goto g
aR:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cY <= F {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if gI != 0 {
		goto bK
	}
	cZ = cY + (F ^ -1)
bL:
	ap = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gJ <= ap {
		goto bN
	}
	bh = 1
	m.StepsLeft = b - 1
	gM = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 0 {
		e = bh
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		e = bh
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if gO <= aq {
		e = bh
		goto c
	}
	c2 = g + 3088 + aq<<2
	gP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if gP != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	Fn3874(m, g, ap, cZ, aq)
	a = m.M
	b = m.StepsLeft
	ap = ap + 1
	goto bM
bK:
	cZ = F
	goto bL
bQ:
	F = F + 1
	goto bJ
bN:
	c0 = gH + 1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = c0 - 1
	if c1 <= 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	gK = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		c0 = c1
		goto bR
	}
	goto d
bO:
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	goto bP
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bj == 0 {
		goto bS
	}
	if 16 < uint32(bj) {
		e = f
		goto c
	}
	c4 = bj
bT:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	gU = Fn3714(m, g, l0, c4, base.B2i32(gT == 2))
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		e = f
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gW
	m.StepsLeft = b - 1
	gX = Fn3816(m, l0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if gX != c5 {
		goto bU
	}
bV:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	g3 = Fn3715(m, g1, g2, d+44)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 != 0 {
		e = f
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch g5 {
	case 0:
		goto bW
	default:
		e = f
		goto c
	case 2:
		goto bX
	}
bS:
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c3
	c4 = c3
	goto bT
bU:
	m.StepsLeft = b - 1
	gZ = Fn3815(m, l0, c5)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		e = f
		goto c
	}
	goto bV
bX:
	m.StepsLeft = b - 1
	hk = Fn3718(m, g, l0, c)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk != 0 {
		e = f
		goto c
	}
	goto g
bW:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c6 = g + 3088
	G = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c7 <= G {
		goto g
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if g7 != 0 {
		goto bZ
	}
	bk = c7 + (G ^ -1)
b0:
	H = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g8 <= H {
		goto Q
	}
	bl = 1
	m.StepsLeft = b - 1
	g9 = Fn3808(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		e = bl
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ar = int32(uint32(hb)>>4) & 15
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	hc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hc <= ar {
		e = bl
		goto c
	}
	c8 = c6 + ar<<2
	hd = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd != 0 {
		goto b2
	}
b3:
	m.StepsLeft = b - 1
	Fn3874(m, g, H, bk, ar)
	a = m.M
	b = m.StepsLeft
	c9 = H + 1
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if he <= c9 {
		goto Q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	as = hf & 15
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	hg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hg <= as {
		e = bl
		goto c
	}
	da = c6 + as<<2
	hh = *(*int32)(unsafe.Add(a, uint32(da)))
	if hh != 0 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	Fn3874(m, g, c9, bk, as)
	a = m.M
	b = m.StepsLeft
	H = H + 2
	goto b1
bZ:
	bk = G
	goto b0
b6:
	db = g6 + 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = db - 1
	if 0 < dc {
		goto b8
	}
	G = G + 1
	goto bY
Q:
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	goto b5
b8:
	m.StepsLeft = b - 1
	hi = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != 0 {
		db = dc
		goto b7
	}
	goto d
au:
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dd
	de = dd
	goto av
aw:
	m.StepsLeft = b - 1
	ht = Fn3815(m, l0, df)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht == 0 {
		e = f
		goto c
	}
	goto ax
az:
	di = I
	goto aA
b9:
	I = I + 1
	goto ay
aC:
	dj = hz + 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = dj - 1
	if dk <= 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	hC = Fn3808(m, d, l0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC != 0 {
		dj = dk
		goto ca
	}
	goto d
cb:
	at = at + 4
	goto aB
t:
	goto cb
aE:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	goto aF
}
func Fn5624(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, en, c, eo, aU, b7, b8, ep, K, eq, aV, aW, er, es, aX, aY int32
	var et, eu, aZ, a0, ev, w, b9, ca, a1, ew, al, ex, cb, cc, ey, cd int32
	var ez, am, ce, cf, eA, an, cg, ao, a2, eB, ch, ci, eC, cj, ap, eD int32
	var eE, aq, ar, eF, ck, cl, eG, cm, eH, as, cn, eI, co, a3, at, eJ int32
	var eK, cp, cq, eL, cr, eM, L, a4, au, cs, ct, cu, eN, cv, av, eO int32
	var eP, C, eQ, eR, eS, eT, eU, eV, eW, eX, h, N, cw, eY, eZ, a5 int32
	var D, f, e, i, t, a6, d, a7, cx, l, cy, aw, O, e0, cz, e1 int32
	var cA, cB, cC, a8, E, e2, cD, e3, cE, cF, e4, P, e5, e6, e7, cG int32
	var e8, e9, a9, fa, fb, cH, fc, cI, fd, ba, x, F, fe, cJ, cK, cL int32
	var ff, Q, fg, fh, fi, cM, fj, fk, fl, fm, cN, fn, cO, bb, bc, cP int32
	var R, S, T, U, cQ, cR, ax, ay, az, aA, V, W, X, Y, Z, cS int32
	var aB, fo, cT, cU, fp, bd, aa, be, cV, u, cW, bf, fq, ab, fr, cX int32
	var fs, bg, ft, fu, G, cY, bh, cZ, bi, ac, ad, bj, fv, fw, c0, c1 int32
	var c2, aC, aD, fx, fy, fz, c3, bk, fA, ae, fB, c4, fC, bl, fD, fE int32
	var y, fF, fG, bm, fH, n, aE, fI, c5, fJ, bn, c6, fK, fL, aF, bo int32
	var af, fM, aG, c7, c8, fN, c9, fO, ag, bp, aH, fP, da, db, aI, dc int32
	var fQ, bq, aJ, dd, fR, fS, fT, fU, fV, fW, de, df, ah, g, z, fX int32
	var dg, dh, fY, fZ, f0, f1, f2, di, br, dj, ai, f3, f4, aK, f5, dk int32
	var f6, bs, aL, dl, f7, dm, f8, aM, f9, ga, dn, gb, do, gc, gd, ge int32
	var dp, gf, A, gg, H, dq, bt, gh, bu, gi, gj, dr, gk, ds, dt, bv int32
	var du, gl, dv, bw, bx, gm, by, gn, gp, dw, gq, aN, dx, dy, dz, bz int32
	var gr, aj, bA, dA, bB, gs, bC, gt, gu, dB, gv, dC, dD, bD, dE, gw int32
	var dF, bE, bF, gx, bG, gy, gz, dG, gA, bH, dH, dI, bI, bJ, gB, aO int32
	var bK, dJ, bL, dK, bM, gC, gD, dL, gE, gF, aP, aQ, dM, dN, dO, gG int32
	var bN, bO, gH, gI, dP, gJ, dQ, dR, gK, aR, o, dS, bP, gL, bQ, gM int32
	var gN, dT, gO, dU, bR, dV, dW, gP, dX, bS, bT, gQ, bU, gR, gS, dY int32
	var gT, dZ, bV, d0, aS, gU, bW, gV, bX, bY, aT, bZ, d1, b0, gW, b1 int32
	var gX, gY, d2, gZ, b2, d3, d4, d5, g0, d6, d7, b3, j, v, g1, g2 int32
	var g3, ak, g4, g5, I, g6, d8, d9, ea, eb, g7, g8, b4, b5, g9, J int32
	var ha, ec, hb, hc, b6, ed, hd, he, B, ee, hf, hg, ef, hh, hi, eg int32
	var hj, hk, eh, hl, ei, hm, ej, hn, ho, hp, hq, ek, hr, el, em, p int32
	var q, r, s, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fd, fj, f9, gi, gn, gt, gy, gC, gH, gM, gR, gX
	k = 0
	en = m.G0
	c = en - 96
	m.G0 = c
	eo = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = -52
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aU + 4
	if b7 == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ep != eo {
		aU = b7
		goto S
	}
	K = b8
U:
	if K == 0 {
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aV = 58500080
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		goto X
	}
Y:
	es = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aX = 58500080
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		goto aa
	}
ab:
	eu = *(*int32)(unsafe.Add(a, uint32(K)+24))
	aZ = 58500080
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		goto ad
	}
ae:
	w = aW
	b9 = base.B2i32(aY == 22256884)
	ca = a0
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a1-6) <= 4294967292 {
		goto ag
	}
	al = l0 + 48
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ex != 6 {
		goto ah
	}
	cd = *(*int32)(unsafe.Add(a, uint32(al)))
	if cd != 0 {
		am = cd
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, 12))
	an = ez
	cg = 0
ai:
	ao = l0 - -64
	a2 = 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eB != 6 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cj != 0 {
		ap = cj
		goto v
	}
	aq = 0
ak:
	ar = l0 + 80
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if eF != 6 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm != 0 {
		as = cm
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, 12))
	co = 0
	a3 = eH
am:
	if a1 == 3 {
		h = k
		N = k
		goto g
	}
	at = l0 + 96
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch eJ - 6 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	cp = 4
	m.StepsLeft = b - 1
	cq = Fn9628(m, at, cp)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if cq == 0 {
		goto ap
	}
	cr = cq
aq:
	L = cr
	a4 = 0
ar:
	if a1 != 5 {
		C = k
		goto h
	}
	au = l0 + 112
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cs != 6 {
		goto as
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if cv == 0 {
		C = k
		goto h
	}
	av = cv
at:
	eO = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	eP = Fn26283(m, av+16)
	a = m.M
	b = m.StepsLeft
	if eO == eP {
		C = av
		goto h
	}
	p = 5
	q = 17
	r = au
	s = 9
b:
	m.StepsLeft = b - 1
	Fn9611(m, s, p, 0, q, r)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return
T:
	K = 0
	goto U
V:
	w = 22933712
	b9 = 1
	ca = 22256884
	goto af
X:
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	if er != eq {
		aV = aV + 4
		goto W
	}
	goto Y
aa:
	et = *(*int32)(unsafe.Add(a, uint32(aY)))
	if et != es {
		aX = aX + 4
		goto Z
	}
	goto ab
ad:
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ev != eu {
		aZ = aZ + 4
		goto ac
	}
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn9610(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew == 0 {
		p = k
		q = k
		r = k
		s = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
u:
	ce = 16
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m.StepsLeft = b - 1
	eA = Fn26283(m, am+ce)
	a = m.M
	b = m.StepsLeft
	if cf == eA {
		an = cf
		cg = am
		goto ai
	}
	p = 1
	q = ce
	r = al
	s = 9
	goto b
ah:
	cb = 1
	m.StepsLeft = b - 1
	cc = Fn9628(m, al, cb)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if cc != 0 {
		am = cc
		goto u
	}
	p = cb
	q = 16
	r = al
	s = 9
	goto b
x:
	p = el
	q = a2
	r = em
	s = 9
	goto b
v:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	eE = Fn26283(m, ap+16)
	a = m.M
	b = m.StepsLeft
	if eD == eE {
		aq = ap
		goto ak
	}
	p = 2
	q = a2
	r = ao
	s = 9
	goto b
aj:
	ch = 2
	m.StepsLeft = b - 1
	ci = Fn9628(m, ao, ch)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if ci != 0 {
		ap = ci
		goto v
	}
	el = ch
	em = ao
	goto x
w:
	cn = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	eI = Fn26283(m, as+16)
	a = m.M
	b = m.StepsLeft
	if cn == eI {
		co = as
		a3 = cn
		goto am
	}
	p = 3
	q = a2
	r = ar
	s = 9
	goto b
al:
	ck = 3
	m.StepsLeft = b - 1
	cl = Fn9628(m, ar, ck)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cl == 0 {
		el = ck
		em = ar
		goto x
	}
	as = cl
	goto w
g:
	cw = 0
	m.StepsLeft = b - 1
	Fn11433(m, c+36, cw, 278, cw)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = 0
	D = h + 16
	f = a5
	e = a5
	i = a5
	t = -1
	a6 = eZ
	d = k
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a7 - 9 {
	case 0:
		goto z
	case 1:
		goto av
	case 2, 3:
		goto A
	case 4:
		goto aw
	default:
	}
	if a7 == 32 {
		goto z
	}
	if a7 != 58 {
		goto A
	}
	cx = 1
	l = e + base.B2i32(t == cx)
	if uint32(i) <= uint32(cx) {
		goto ax
	}
	ax = f
	ay = l + 1
	az = i
	aA = d
k:
	V = ax
	W = ay
	X = az
	Y = 0
	Z = aA
i:
	cS = 1
	D = D + cS
	f = V
	e = W
	i = X
	t = Y
	a6 = a6 - cS
	d = Z
	goto au
ao:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	L = 0
	a4 = eM
	goto ar
ap:
	p = cp
	q = 26
	r = at
	s = 9
	goto b
an:
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	cr = eK
	goto aq
h:
	if L != 0 {
		goto ay
	}
	if a4 == 0 {
		h = k
		N = C
		goto g
	}
	m.StepsLeft = b - 1
	eV = Fn8033(m, a4)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, _consts[13]))
	if eX != 0 {
		goto d
	}
	h = eV
	N = C
	goto g
as:
	if cs == 1 {
		C = k
		goto h
	}
	ct = 5
	m.StepsLeft = b - 1
	cu = Fn9628(m, au, ct)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if cu != 0 {
		av = cu
		goto at
	}
	p = ct
	q = 17
	r = au
	s = 9
	goto b
ay:
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	eR = Fn26283(m, L+16)
	a = m.M
	b = m.StepsLeft
	if eQ != eR {
		goto az
	}
	m.StepsLeft = b - 1
	eT = Fn8207(m, L, 2)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h = eT
	N = C
	goto g
az:
	m.StepsLeft = b - 1
	Fn9618(m, 4, 8506848, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	aB = Fn11430(m, c+36, 8701448, 12)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		n = w
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	cT = 59
	m.StepsLeft = b - 1
	cU = Fn26275(m, fo+16, cT)
	a = m.M
	b = m.StepsLeft
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if fp == cT {
		goto aA
	}
	bd = 0
aB:
	if bd == 0 {
		n = w
		goto e
	}
	aa = bd + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if base.B2i32(be == 9)|base.B2i32(be == 32) != 0 {
		goto aD
	}
	if be == 0 {
		n = w
		goto e
	}
	cV = 9059277
	u = c + 80
	if aa != 0 {
		bf = aa
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if cW != 0 {
		bf = cW
		goto B
	}
	G = 0
l:
	if G == 0 {
		n = w
		goto e
	}
	cY = 8458538
	bh = 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cZ == bh {
		aC = cY
		aD = bh
		goto m
	}
	bi = G + 1
	ac = cY
	ad = cZ
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bj == 0 {
		goto aF
	}
	if ad == bj {
		goto C
	}
	m.StepsLeft = b - 1
	fv = Fn26165(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fw = Fn26165(m, bj)
	a = m.M
	b = m.StepsLeft
	if fv == fw {
		goto C
	}
	aC = ac
	aD = ad
m:
	m.StepsLeft = b - 1
	fx = Fn26165(m, aD)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	fz = Fn26165(m, fy)
	a = m.M
	b = m.StepsLeft
	if fx-fz != 0 {
		n = w
		goto e
	}
	c3 = 9051759
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk != 0 {
		goto aG
	}
	y = 0
n:
	if y != 0 {
		goto aH
	}
	bm = w
aI:
	if bm != 0 {
		n = bm
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8645205, c+16)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	n = 22927760
e:
	m.StepsLeft = b - 1
	aE = Fn11430(m, c+36, 8666728, 25)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		aF = ca
		goto D
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aE)))
	c5 = fI + 16
	m.StepsLeft = b - 1
	fJ = Fn26283(m, c5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bn = Fn5915(m, c5, fJ)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 7 < uint32(c6) {
		goto E
	}
	if int32(1)<<(uint(c6)%32)&196 != 0 {
		aF = bn
		goto D
	}
E:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fK + 16
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8455745, c)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aF = 22939988
D:
	bo = cg + 16
	if an == 0 {
		aJ = bo
		goto F
	}
	m.StepsLeft = b - 1
	af = Fn9581(m, bo, an)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	aG = an
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto G
	}
	c7 = 1
	c8 = aG + af - c7
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	c9 = fN - 9
	if base.B2i32(23 < uint32(c9))|base.B2i32(c7<<(uint(c9)%32)&8388639 == 0) != 0 {
		goto G
	}
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(fO)
	aG = aG - 1
	goto aJ
f:
	cQ = 1
	if t == cQ {
		goto aK
	}
	cR = cQ
aL:
	ax = R
	ay = S + cR
	az = T
	aA = U
	goto k
H:
	R = D
	S = 0
	T = cP
	U = d
	goto f
o:
	R = D
	S = bc
	T = bb
	U = 0
	goto f
I:
	bb = cO
	bc = 0
	goto o
y:
	if i&-2 != 2 {
		goto c
	}
	fd = base.B2i32(i == 2)
	if i == 2 {
		goto aM
	}
	ba = f
aN:
	if ba == 0 {
		goto J
	}
	if i == 2 {
		goto aO
	}
	x = e
aP:
	if x == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	F = Fn9571(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	cJ = F + 16
	if x != 0 {
		goto aQ
	}
aR:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(x+cJ))) = uint8(cK)
	if d == cK {
		goto c
	}
	cL = d + 16
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = cL
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) < uint32(cL+ff) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	fi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fi&64 != 0 {
		goto aU
	}
	cM = 262
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cM
	m.StepsLeft = b - 1
	fj = Fn11466(m, c+36, d, c+80)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
aW:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fl&64 != 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = fm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto c
A:
	switch i {
	case 0:
		goto aX
	default:
		R = f
		S = e
		T = i
		U = d
		goto f
	case 2:
		goto aY
	case 3:
		goto aZ
	case 4:
		goto a0
	}
z:
	switch t + 1 {
	case 0:
		goto a1
	default:
		cC = e
	case 2:
		goto a2
	}
a3:
	ax = f
	ay = cC + base.B2i32(i&-3 == 1)
	az = i
	aA = d
	goto k
aw:
	cA = 1
	V = f
	W = e + base.B2i32(t == cA)
	X = i
	Y = cA
	Z = d
	goto i
av:
	if t == -1 {
		goto y
	}
	V = f
	W = e
	X = i
	Y = -1
	Z = d
	goto i
ax:
	cy = 2
	aw = 0
	if base.B2i32(f == aw)|base.B2i32(l == aw) != 0 {
		V = f
		W = l
		X = cy
		Y = aw
		Z = d
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn9571(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	cz = O + 16
	if l != 0 {
		goto a4
	}
a5:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+cz))) = uint8(e1)
	V = f
	W = l
	X = cy
	Y = aw
	Z = O
	goto i
a4:
	base.MemoryCopy(m, cz, f, l)
	goto a5
a2:
	cC = e + 1
	goto a3
a1:
	if i == 3 {
		goto a6
	}
	cB = 5
a7:
	ax = f
	ay = e
	az = cB
	aA = d
	goto k
a6:
	cB = 4
	goto a7
K:
	R = f
	S = cI
	T = 3
	U = d
	goto f
a0:
	cI = e + 1
	goto K
L:
	a8 = 0
	if base.B2i32(f == a8)|base.B2i32(e == a8) == a8 {
		goto a8
	}
	if d != 0 {
		goto M
	}
	cO = 1
	goto I
aZ:
	if t != -1 {
		cI = e
		goto K
	}
	goto L
aY:
	if t == -1 {
		goto L
	}
	cP = 3
	goto H
aX:
	cP = 1
	goto H
M:
	a9 = 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fa&64 != 0 {
		bb = a9
		bc = 0
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = fb - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		bb = a9
		bc = 0
		goto o
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cO = a9
	goto I
a9:
	cF = d + 16
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = cF
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) < uint32(cF+e4) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e7&64 != 0 {
		goto bc
	}
	cG = 262
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cG
	m.StepsLeft = b - 1
	e8 = Fn11466(m, c+36, d, c+80)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto M
a8:
	m.StepsLeft = b - 1
	E = Fn9571(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	cD = E + 16
	if e != 0 {
		goto be
	}
bf:
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+cD))) = uint8(e3)
	if d != 0 {
		goto a9
	}
	cE = 0
	R = D
	S = cE
	T = 1
	U = cE
	goto f
be:
	base.MemoryCopy(m, cD, f, e)
	goto bf
bb:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e6)
	P = P + 1
	goto ba
bc:
	cG = 6
	goto bd
J:
	if d == 0 {
		goto c
	}
	goto aW
aM:
	ba = 9104265
	goto aN
aO:
	x = 0
	goto aP
aQ:
	base.MemoryCopy(m, cJ, ba, x)
	goto aR
aT:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fh)
	Q = Q + 1
	goto aS
aU:
	cM = 6
	goto aV
aK:
	cR = 2
	goto aL
aA:
	bd = cU
	goto aB
aD:
	aa = aa + 1
	goto aC
B:
	m.StepsLeft = b - 1
	fq = Fn26290(m, bf, cV)
	a = m.M
	b = m.StepsLeft
	ab = fq + bf
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	fs = Fn26278(m, ab, cV)
	a = m.M
	b = m.StepsLeft
	bg = fs + ab
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ft != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	G = ab
	goto l
bg:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	G = cX
	goto l
bh:
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	G = ab
	goto l
bi:
	aC = c1
	aD = bh
	goto m
aF:
	aC = ac
	aD = ad
	goto m
C:
	c0 = 1
	c1 = ac + c0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if c2 != 0 {
		bi = bi + c0
		ac = c1
		ad = c2
		goto aE
	}
	goto bi
aG:
	m.StepsLeft = b - 1
	fA = Fn26290(m, bk, c3)
	a = m.M
	b = m.StepsLeft
	ae = fA + bk
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fB == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	fC = Fn26278(m, ae, c3)
	a = m.M
	b = m.StepsLeft
	bl = fC + ae
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fD != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	y = ae
	goto n
bj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	y = c4
	goto n
bk:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
	y = ae
	goto n
aH:
	m.StepsLeft = b - 1
	fF = Fn26283(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn5915(m, y, fF)
	a = m.M
	b = m.StepsLeft
	bm = fG
	goto aI
F:
	dd = *(*int32)(unsafe.Add(a, _consts[15]))
	if dd == 22940036 {
		goto bl
	}
	de = dd
bm:
	df = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if df != 0 {
		goto bn
	}
	ah = 9104136
bo:
	if df != 0 {
		goto bp
	}
	g = 2
bq:
	m.StepsLeft = b - 1
	z = Fn5625(m, aq, de, n, b9, ah, g, g+26)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	dg = co + 16
	dh = *(*int32)(unsafe.Add(a, _consts[15]))
	if dh == 22940036 {
		goto br
	}
	di = dh
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	br = 1
	dj = c + 32
	m.StepsLeft = b - 1
	ai = Fn5876(m, dg, a3, di, n, 63, br, dj)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	aK = Fn5876(m, ai+16, f4, 22939988, aF, 63, 1, dj)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if dk&64 != 0 {
		goto N
	}
	if dk&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn9523(m, ai)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	if h == 0 {
		A = br
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bs == 0 {
		A = br
		goto j
	}
	aL = 0
	dl = h + 15
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+dl))))
	dm = bs - base.B2i32(f7 == 10)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(dm+dl))))
	aM = dm - base.B2i32(f8 == 13)
	m.StepsLeft = b - 1
	f9 = Fn11962(m, c+80, aM, aL)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if aM != 0 {
		goto bu
	}
bv:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = aM
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if gd&64 != 0 {
		A = aL
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	dp = ge - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		A = aL
		goto j
	}
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	A = aL
j:
	m.StepsLeft = b - 1
	gg = Fn11430(m, c+36, 8602810, 12)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto bw
	}
	if aB != 0 {
		aR = A
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A != 0 {
		goto bx
	}
	if aj == 0 {
		bC = g
		goto by
	}
	bA = aj
bz:
	dA = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = dA + g
	gs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bB) < uint32(gs) {
		dC = bA
		dD = dA
		bD = bB
		goto bA
	}
	bC = bB
by:
	m.StepsLeft = b - 1
	gt = Fn11962(m, c+80, bC, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gv = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = dB
	dD = gv
	bD = bC
bA:
	if g != 0 {
		goto bB
	}
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bD
	dF = dE
	bE = bD
bD:
	bF = bE + 24
	gx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bF) < uint32(gx) {
		bH = dF
		dH = bF
		dI = bE
		goto bE
	}
	bG = bF
bF:
	m.StepsLeft = b - 1
	gy = Fn11962(m, c+80, bG, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bH = dG
	dH = bG
	dI = gA
bE:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dH
	bI = bH + dI
	hv = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(bI)+32)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = hx
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bJ != 0 {
		goto bG
	}
bH:
	aO = 0
bI:
	if aO == 0 {
		aR = 0
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bK == 0 {
		goto bJ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = dJ + 10
	dK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bL) < uint32(dK) {
		aP = bK
		aQ = bL
		dM = dJ
		dN = dK
		goto bK
	}
	bM = bL
bL:
	m.StepsLeft = b - 1
	gC = Fn11962(m, c+80, bM, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gE = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aP = dL
	aQ = bM
	dM = gE
	dN = gF
bK:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	dO = aP + dM
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(dO)+24)) = uint16(gG)
	hy = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = hy
	m.StepsLeft = b - 1
	bN = Fn26283(m, aO)
	a = m.M
	b = m.StepsLeft
	bO = bN + aQ
	if uint32(dN) <= uint32(bO) {
		goto bM
	}
	dQ = aP
	dR = aQ
bN:
	if bN != 0 {
		goto bO
	}
bP:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = bO
	aR = 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aE == 0 {
		goto bQ
	}
	if o == 0 {
		goto bR
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d6 = g0
	d7 = o
bS:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d6+d7)+16)) = uint8(b3)
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if j == b3 {
		b5 = b3
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(g1) <= uint32(v) {
		goto bT
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if g2&64 != 0 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if g3 != 1 {
		goto P
	}
	m.StepsLeft = b - 1
	ak = Fn9576(m, j, 1, v, 24)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = v
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g5 & -513
	b4 = ak
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v
	b5 = b4
O:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	J = b5
bU:
	ha = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ec = Fn11430(m, ha, 8487747, 27)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto bV
	}
	b6 = 0
bW:
	if b6 == 0 {
		goto bX
	}
	ed = b6
bY:
	m.StepsLeft = b - 1
	hd = Fn7725(m, ed)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	B = hd
bZ:
	ee = 16
	m.StepsLeft = b - 1
	hf = Fn8037(m, aJ, z+ee, aK+16, J+ee, B)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto b0
	}
	ef = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ef
	if B == 0 {
		goto q
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if hh&64 != 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	eg = hi - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9523(m, B)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
q:
	if aJ != bo {
		goto b2
	}
b3:
	eh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eh&64 != 0 {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(z)))
	ei = hl - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto r
	}
	if eh&128 != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn9523(m, z)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
r:
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ej&64 != 0 {
		goto R
	}
	if ej&128 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn9523(m, aK)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
R:
	m.StepsLeft = b - 1
	Fn11494(m, c+36)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if hp&64 != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	ek = hq - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9523(m, J)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto d
b6:
	ag = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = ag + af
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if aH == 0 {
		aJ = af
		goto F
	}
	if base.B2i32(aH == 127)|base.B2i32(uint32(aH) < 32) == 0 {
		bq = ag
		goto s
	}
	if aH != 13 {
		goto t
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if fP != 10 {
		goto t
	}
	da = ag + 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(af+da))))
	if base.B2i32(db != 32)&base.B2i32(db != 9) != 0 {
		goto t
	}
	aI = da
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aI+af+1))))
	if base.B2i32(dc != 32)&base.B2i32(dc != 9) != 0 {
		goto b9
	}
	aI = aI + 1
	goto b8
G:
	goto b6
s:
	ag = bq + 1
	goto b7
b9:
	bq = aI
	goto s
t:
	fQ = 32
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fQ)
	bq = ag
	goto s
bl:
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fS = *(*int32)(unsafe.Add(a, _consts[23]))
	fT = *(*int32)(unsafe.Add(a, _consts[24]))
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	m.StepsLeft = b - 1
	fV = Fn5593(m, aq+16, fR, fS, fT, fU, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	de = fV
	goto bm
bn:
	ah = 9104214
	goto bo
bp:
	g = 1
	goto bq
br:
	fY = *(*int32)(unsafe.Add(a, _consts[23]))
	fZ = *(*int32)(unsafe.Add(a, _consts[24]))
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	m.StepsLeft = b - 1
	f1 = Fn5593(m, dg, a3, fY, fZ, f0, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	di = f1
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn26296(m, ai)
	a = m.M
	b = m.StepsLeft
	goto N
bu:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gb = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = 16
	base.MemoryCopy(m, dn+gb+do, h+do, aM)
	goto bv
bx:
	if aj == 0 {
		goto ca
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dF = aj
	bE = gw
	goto bD
bw:
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A == 0 {
		goto cb
	}
	if H == 0 {
		goto cc
	}
	gl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dv = H
	bw = gl
cd:
	bx = bw + 17
	gm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bx) < uint32(gm) {
		aN = dv
		dx = bx
		dy = bw
		goto ce
	}
	by = bx
cf:
	m.StepsLeft = b - 1
	gn = Fn11962(m, c+80, by, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gq = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	aN = dw
	dx = by
	dy = gq
ce:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dx
	dz = 0
	bz = aN + dy
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+32)) = uint8(gr)
	ht = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(bz)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = hu
	if aB == dz {
		bA = aN
		goto bz
	}
	aR = dz
	goto p
cb:
	if H != 0 {
		goto cg
	}
	bu = g
ch:
	m.StepsLeft = b - 1
	gi = Fn11962(m, c+80, bu, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gk = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = gk
	bv = bu
ci:
	if g != 0 {
		goto cj
	}
ck:
	du = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bv
	dv = du
	bw = bv
	goto cd
cg:
	dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bt = dq + g
	gh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bt) < uint32(gh) {
		ds = H
		dt = dq
		bv = bt
		goto ci
	}
	bu = bt
	goto ch
cj:
	base.MemoryCopy(m, ds+dt+16, ah, g)
	goto ck
cc:
	by = 17
	goto cf
bB:
	base.MemoryCopy(m, dC+dD+16, ah, g)
	goto bC
ca:
	bG = 24
	goto bF
bG:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gB != 0 {
		aO = bJ
		goto bI
	}
	goto bH
bJ:
	bM = 10
	goto bL
bM:
	m.StepsLeft = b - 1
	gH = Fn11962(m, c+80, bO, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gJ = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = dP
	dR = gJ
	goto bN
bO:
	base.MemoryCopy(m, dQ+dR+16, aO, bN)
	goto bP
bR:
	g9 = *(*int32)(unsafe.Add(a, _consts[29]))
	J = g9
	goto bU
bQ:
	if aR == 0 {
		goto cl
	}
	if o == 0 {
		goto cm
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dX = o
	bS = gP
cn:
	bT = bS + 27
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bT) < uint32(gQ) {
		dZ = bT
		bV = dX
		d0 = bS
		goto co
	}
	bU = bT
cp:
	m.StepsLeft = b - 1
	gR = Fn11962(m, c+80, bU, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gT = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = bU
	bV = dY
	d0 = gT
co:
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dZ
	aS = bV + d0
	gU = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(aS)+39)) = gU
	hz = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(aS)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = hB
	bW = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bW != 0 {
		goto cq
	}
cr:
	bX = 0
cs:
	if bX != 0 {
		goto ct
	}
	bY = 8455807
cu:
	m.StepsLeft = b - 1
	aT = Fn26283(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bZ != 0 {
		goto cv
	}
	b1 = aT
cw:
	m.StepsLeft = b - 1
	gX = Fn11962(m, c+80, b1, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gZ = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	b2 = b1
	d3 = d2
	d4 = gZ
cx:
	if aT != 0 {
		goto cy
	}
cz:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = b2
	d6 = b2
	d7 = d5
	goto bS
cl:
	if o != 0 {
		goto cA
	}
	bQ = g
cB:
	m.StepsLeft = b - 1
	gM = Fn11962(m, c+80, bQ, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gO = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	bR = bQ
	dV = gO
cC:
	if g != 0 {
		goto cD
	}
cE:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = bR
	dX = dW
	bS = bR
	goto cn
cA:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = dS + g
	gL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bP) < uint32(gL) {
		dU = o
		bR = bP
		dV = dS
		goto cC
	}
	bQ = bP
	goto cB
cD:
	base.MemoryCopy(m, dU+dV+16, ah, g)
	goto cE
cm:
	bU = 27
	goto cp
cq:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gV != 0 {
		bX = bW
		goto cs
	}
	goto cr
ct:
	bY = bX
	goto cu
cv:
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = d1 + aT
	gW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(b0) < uint32(gW) {
		b2 = b0
		d3 = bZ
		d4 = d1
		goto cx
	}
	b1 = b0
	goto cw
cy:
	base.MemoryCopy(m, d3+d4+16, bY, aT)
	goto cz
bT:
	b5 = j
	goto O
P:
	m.StepsLeft = b - 1
	I = Fn9571(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(v) < uint32(d8) {
		goto cF
	}
	d9 = d8
cG:
	ea = d9 + 1
	if ea != 0 {
		goto cH
	}
cI:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if g7&64 != 0 {
		b4 = I
		goto Q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g8 - 1
	b4 = I
	goto Q
cF:
	d9 = v
	goto cG
cH:
	eb = 16
	base.MemoryCopy(m, I+eb, j+eb, ea)
	goto cI
bV:
	hb = *(*int32)(unsafe.Add(a, uint32(ec)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	b6 = hc
	goto bW
bX:
	if N == 0 {
		B = 0
		goto bZ
	}
	ed = N
	goto bY
b0:
	ef = 3
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn9523(m, aJ)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn26296(m, z)
	a = m.M
	b = m.StepsLeft
	goto r
b5:
	m.StepsLeft = b - 1
	Fn26296(m, aK)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn8150(m *base.Module, l0 int32, l1 int32) {
	ao := m.StepsLeft
	d := m.M
	var du, e, dk, ap, j, by, aq, k, dl, dm, l, ar, bz, n, bA, dn int32
	var c, o, as, bB, bC, p, q, at, do, r, au, bD, s, t, u, av int32
	var v, w, bE, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aw, am, an, ax, ay int32
	var az, aA, aB, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b, aC int32
	var aD, bL, aE, bM, bN, aF, aG, bO, bP, aH, aI, bQ, aJ, bR, bS, aK int32
	var aL, bT, bU, aM, aN, bV, aO, bW, bX, aP, aQ, bY, bZ, aR, aS, aT int32
	var b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aU, aV, cG, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, cH, bx, cI, cJ, i, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du + -64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(d, uint32(l0)))
	k = 0
	for {
		ao--
		if ao < 0 {
			ao = base.StepsOut(m, ao)
		}
		if k != 64 {
			dl = *(*int32)(unsafe.Add(d, uint32(l1+k)))
			dm = 16711935
			*(*int32)(unsafe.Add(d, uint32(k+e))) = base.I32_rotr(dl&dm, int32(8)) | base.I32_rotr(dl, int32(24))&dm
			k = k + 4
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(d, uint32(e)+56))
	ar = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	n = *(*int32)(unsafe.Add(d, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	c = 1
	o = base.I32_rotl(n^(bA^dn^ar), c)
	as = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+12))
	p = base.I32_rotl(o^(as^(bB^bC)), c)
	q = base.I32_rotl(l^(ar^bz)^p, c)
	at = *(*int32)(unsafe.Add(d, uint32(e)+36))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	r = base.I32_rotl(at^(bC^do)^l, c)
	au = *(*int32)(unsafe.Add(d, uint32(e)+48))
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	s = base.I32_rotl(r^(au^(bz^bD)), c)
	t = base.I32_rotl(at^as^r^q, c)
	u = base.I32_rotl(t^(l^au^s), c)
	av = *(*int32)(unsafe.Add(d, uint32(e)+40))
	v = *(*int32)(unsafe.Add(d, uint32(e)+60))
	w = base.I32_rotl(v^(bA^bD^av), c)
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	x = base.I32_rotl(w^(bE^bB^n), c)
	y = base.I32_rotl(av^ar^o^x, c)
	z = base.I32_rotl(y^(n^as^p), c)
	A = base.I32_rotl(z^(l^o^q), c)
	B = base.I32_rotl(A^(p^r^t), c)
	C = base.I32_rotl(q^s^u^B, c)
	D = base.I32_rotl(at^bE^v^s, c)
	E = base.I32_rotl(D^(av^au^w), c)
	F = base.I32_rotl(r^v^D^u, c)
	G = base.I32_rotl(E^(s^w)^F, c)
	H = base.I32_rotl(t^D^F^C, c)
	I = base.I32_rotl(H^(u^E^G), c)
	J = base.I32_rotl(n^v^x^E, c)
	K = base.I32_rotl(J^(o^w^y), c)
	L = base.I32_rotl(K^(p^x^z), c)
	N = base.I32_rotl(L^(q^y^A), c)
	O = base.I32_rotl(N^(t^z^B), c)
	P = base.I32_rotl(O^(u^A^C), c)
	Q = base.I32_rotl(P^(B^F^H), c)
	R = base.I32_rotl(C^G^I^Q, c)
	S = base.I32_rotl(x^D^J^G, c)
	T = base.I32_rotl(S^(y^E^K), c)
	U = base.I32_rotl(F^J^S^I, c)
	V = base.I32_rotl(T^(G^K)^U, c)
	W = base.I32_rotl(H^S^U^R, c)
	X = base.I32_rotl(W^(I^T^V), c)
	Y = base.I32_rotl(z^J^L^T, c)
	Z = base.I32_rotl(Y^(A^K^N), c)
	aa = base.I32_rotl(Z^(B^L^O), c)
	ab = base.I32_rotl(aa^(C^N^P), c)
	ac = base.I32_rotl(ab^(H^O^Q), c)
	ad = base.I32_rotl(ac^(I^P^R), c)
	ae = base.I32_rotl(ad^(Q^U^W), c)
	af = base.I32_rotl(R^V^X^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = af
	ag = base.I32_rotl(L^S^Y^V, c)
	ah = base.I32_rotl(N^T^Z^ag, c)
	ai = base.I32_rotl(ah^(O^Y^aa), c)
	aj = base.I32_rotl(U^Y^ag^X, c)
	ak = base.I32_rotl(aj^(V^Z^ah), c)
	al = base.I32_rotl(ag^aa^ai^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = al
	aw = base.I32_rotl(W^ag^aj^af, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = aw
	am = base.I32_rotl(P^Z^ab^ai, c)
	an = base.I32_rotl(am^(Q^aa^ac), c)
	ax = base.I32_rotl(an^(R^ab^ad), c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = ax
	ay = base.I32_rotl(ab^ah^am^al, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ay
	az = base.I32_rotl(W^ac^ae^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = az
	aA = base.I32_rotl(ac^ai^an^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = aA
	aB = base.I32_rotl(X^ah^ak^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aB
	bF = base.I32_rotl(X^ad^af^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(ai^aj^al^aB, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ae^aj^aw^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(ad^am^ax^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(ak^am^ay^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(al^an^aA^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(af^ak^aB^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(ae^an^az^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(aq, a) + dk + ((ap^j)&by ^ ap)) + f
	b = 30
	aC = base.I32_rotl(bK, b)
	aD = base.I32_rotl(by, b)
	bL = do + (ap + ((aD^j)&aq ^ j)) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(aq, b)
	bM = bA + j + (bK&(aD^aE) ^ aD) + base.I32_rotl(bL, a) + f
	bN = bC + aD + (bL&(aC^aE) ^ aE) + base.I32_rotl(bM, a) + f
	aF = base.I32_rotl(bM, b)
	aG = base.I32_rotl(bL, b)
	bO = aE + bD + (bM&(aC^aG) ^ aC) + base.I32_rotl(bN, a) + f
	bP = bB + aC + (bN&(aF^aG) ^ aG) + base.I32_rotl(bO, a) + f
	aH = base.I32_rotl(bP, b)
	aI = base.I32_rotl(bN, b)
	bQ = aG + bz + (bO&(aF^aI) ^ aF) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bO, b)
	bR = aF + bE + (bP&(aJ^aI) ^ aI) + base.I32_rotl(bQ, a) + f
	bS = ar + aI + (bQ&(aH^aJ) ^ aJ) + base.I32_rotl(bR, a) + f
	aK = base.I32_rotl(bR, b)
	aL = base.I32_rotl(bQ, b)
	bT = aJ + at + (bR&(aL^aH) ^ aH) + base.I32_rotl(bS, a) + f
	bU = av + aH + (bS&(aK^aL) ^ aL) + base.I32_rotl(bT, a) + f
	aM = base.I32_rotl(bU, b)
	aN = base.I32_rotl(bS, b)
	bV = aL + as + (bT&(aN^aK) ^ aK) + base.I32_rotl(bU, a) + f
	aO = base.I32_rotl(bT, b)
	bW = aK + au + (bU&(aO^aN) ^ aN) + base.I32_rotl(bV, a) + f
	bX = n + aN + (bV&(aM^aO) ^ aO) + base.I32_rotl(bW, a) + f
	aP = base.I32_rotl(bW, b)
	aQ = base.I32_rotl(bV, b)
	bY = l + aO + (bW&(aM^aQ) ^ aM) + base.I32_rotl(bX, a) + f
	bZ = v + aM + (bX&(aP^aQ) ^ aQ) + base.I32_rotl(bY, a) + f
	aR = base.I32_rotl(bZ, b)
	aS = base.I32_rotl(bY, b)
	aT = base.I32_rotl(bX, b)
	b0 = o + aQ + (bY&(aT^aP) ^ aP) + base.I32_rotl(bZ, a) + f
	b1 = r + aP + (bZ&(aS^aT) ^ aT) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = aT + w + (b0&(aR^aS) ^ aS) + base.I32_rotl(b1, a) + f
	b5 = aS + p + (b1&(aR^b3) ^ aR) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = s + aR + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = b3 + x + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = q + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = b9 + D + (b8 ^ b7 ^ ca) + base.I32_rotl(cb, a) + g
	cf = b8 + y + (b7 ^ cd ^ cb) + base.I32_rotl(ce, a) + g
	cg = t + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = cd + E + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = cc + z + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = cj + u + (ci ^ ch ^ ck) + base.I32_rotl(cl, a) + g
	cp = ci + J + (ch ^ cn ^ cl) + base.I32_rotl(co, a) + g
	cq = A + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = cn + F + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = cm + K + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = ct + B + (cs ^ cr ^ cu) + base.I32_rotl(cv, a) + g
	cz = cs + G + (cr ^ cx ^ cv) + base.I32_rotl(cy, a) + g
	cA = L + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = cx + C + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cE = base.I32_rotl(cz, b)
	cF = cw + S + (cC ^ cE ^ cA) + base.I32_rotl(cD, a) + g
	aU = N + cC + (cD ^ (cB ^ cE)) + base.I32_rotl(cF, a) + g
	aV = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cD, b)
	aW = cE + H + (cB ^ cG ^ cF) + base.I32_rotl(aU, a) + g
	h = 1894007588
	aX = T + cB + ((aU|aV)&cG | aU&aV) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aX, b)
	aZ = base.I32_rotl(aU, b)
	a0 = base.I32_rotl(aW, b)
	a1 = cG + O + ((aZ|aW)&aV | aZ&aW) + base.I32_rotl(aX, a) - h
	a2 = aV + I + ((aX|a0)&aZ | aX&a0) + base.I32_rotl(a1, a) - h
	a3 = Y + aZ + (a0&(a1|aY) | a1&aY) + base.I32_rotl(a2, a) - h
	a4 = base.I32_rotl(a2, b)
	a5 = base.I32_rotl(a1, b)
	a6 = a0 + P + ((a2|a5)&aY | a2&a5) + base.I32_rotl(a3, a) - h
	a7 = U + aY + ((a3|a4)&a5 | a3&a4) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a7, b)
	a9 = base.I32_rotl(a3, b)
	ba = base.I32_rotl(a6, b)
	bb = a5 + Z + ((a6|a9)&a4 | a6&a9) + base.I32_rotl(a7, a) - h
	bc = a4 + Q + ((a7|ba)&a9 | a7&ba) + base.I32_rotl(bb, a) - h
	bd = V + a9 + (ba&(bb|a8) | bb&a8) + base.I32_rotl(bc, a) - h
	be = base.I32_rotl(bc, b)
	bf = base.I32_rotl(bb, b)
	bg = ba + aa + ((bf|bc)&a8 | bf&bc) + base.I32_rotl(bd, a) - h
	bh = R + a8 + ((bd|be)&bf | bd&be) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bh, b)
	bj = base.I32_rotl(bd, b)
	bk = base.I32_rotl(bg, b)
	bl = bf + ag + ((bg|bj)&be | bg&bj) + base.I32_rotl(bh, a) - h
	bm = be + ab + ((bh|bk)&bj | bh&bk) + base.I32_rotl(bl, a) - h
	bn = W + bj + (bk&(bl|bi) | bl&bi) + base.I32_rotl(bm, a) - h
	bo = base.I32_rotl(bm, b)
	bp = base.I32_rotl(bl, b)
	bq = bk + ah + ((bp|bm)&bi | bp&bm) + base.I32_rotl(bn, a) - h
	br = ac + bi + ((bn|bo)&bp | bn&bo) + base.I32_rotl(bq, a) - h
	bs = base.I32_rotl(br, b)
	bt = base.I32_rotl(bn, b)
	bu = base.I32_rotl(bq, b)
	bv = bp + X + ((bq|bt)&bo | bq&bt) + base.I32_rotl(br, a) - h
	bw = bo + ai + (bt&(br|bu) | br&bu) + base.I32_rotl(bv, a) - h
	cH = base.I32_rotl(bw, b)
	bx = base.I32_rotl(bv, b)
	cI = bt + ad + ((bv|bs)&bu | bv&bs) + base.I32_rotl(bw, a) - h
	cJ = bu + aj + ((bw|bx)&bs | bw&bx) + base.I32_rotl(cI, a) - h
	i = 899497514
	cK = am + bs + (cH ^ bx ^ cI) + base.I32_rotl(cJ, a) - i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = bx + ae + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) - i
	cP = cH + ak + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) - i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = cN + an + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) - i
	cT = cM + af + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) - i
	cU = al + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) - i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = cR + ax + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) - i
	cZ = cQ + aw + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) - i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = cX + ay + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) - i
	c3 = cW + az + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) - i
	c4 = aB + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = c1 + aA + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	c9 = c0 + bF + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = c7 + bG + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) - i
	dd = c6 + bI + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) - i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) - i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = dk + df
	dg = base.I32_rotl(dc, b)
	dh = db + bJ + (dg ^ da ^ dd) + base.I32_rotl(de, a) - i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ap + ds
	di = base.I32_rotl(dd, b)
	dj = da + dr + (di ^ dg ^ de) + base.I32_rotl(dh, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = j + base.I32_rotl(dj, b)
	dt = dg + dq + (df ^ di ^ dh) + base.I32_rotl(dj, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + by
	*(*int32)(unsafe.Add(d, uint32(l0))) = aq + dp + di + (df ^ ds ^ dj) + base.I32_rotl(dt, a) - i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e - -64
	m.StepsLeft = ao
	return
}
func Fn10204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cl, c, cm, aD, cn, co, cp, cq, cr, X, cs, aE, N, Y, aF int32
	var aG, ct, cu, cv, cw, aH, cx, x, cy, cz, cA, cB, cC, cD, cE, aI int32
	var aJ, cF, cG, q, d, aK, y, cH, cI, cJ, aL, e, Z, aM, cK, cL int32
	var cM, z, cN, aN, cO, O, cP, aO, cQ, cR, aP, aQ, aR, aa, cS, ab int32
	var cT, cU, t, aS, aT, cV, ac, aU, A, j, cW, l, aV, aW, k, aX int32
	var ad, aY, cX, ae, aZ, cY, a0, a1, cZ, c0, a2, c1, c2, c3, c4, c5 int32
	var c6, i, a3, c7, c8, a4, af, c9, da, a5, db, a6, dc, u, dd, de int32
	var df, dg, dh, a7, P, di, dj, dk, a8, h, ag, a9, ah, dl, dm, dn int32
	var B, ba, do, bb, dp, dq, bc, dr, ds, bd, dt, du, dv, be, bf, dw int32
	var bg, bh, v, ai, aj, ak, bi, dx, bj, bk, dy, dz, dA, bl, dB, dC int32
	var dD, dE, bm, dF, C, dG, dH, dI, dJ, dK, r, al, dL, bn, dM, bo int32
	var dN, bp, dO, am, Q, dP, dQ, dR, an, bq, D, br, dS, bs, dT, bt int32
	var dU, dV, bu, dW, ao, dX, dY, n, ap, dZ, d0, d1, bv, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, E, ef, bw, eg, aq, bx int32
	var eh, by, ei, ej, bz, ek, el, em, en, eo, g, ep, ar, eq, er, es int32
	var bA, bB, F, et, as, R, G, eu, ev, bC, ew, ex, bD, at, bE, ey int32
	var bF, H, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ez, bP, au, bQ, bR int32
	var av, eA, eB, bS, eC, eD, eE, eF, eG, eH, eI, aw, eJ, eK, eL, eM int32
	var eN, eO, bT, eP, bU, eQ, S, eR, eS, eT, eU, eV, w, eW, bV, I int32
	var bW, eX, bX, eY, bY, eZ, e0, bZ, e1, ax, e2, T, e3, e4, b0, e5 int32
	var e6, e7, e8, e9, fa, fb, b1, fc, fd, fe, ff, fg, fh, b2, fi, fj int32
	var b3, fk, J, fl, b4, fm, fn, fo, fp, b5, fq, fr, fs, b6, ft, fu int32
	var o, ay, fv, fw, fx, b7, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, s, fK, U, fL, b8, fM, b9, fN, fO, az, ca, K, cb, fP int32
	var cc, fQ, cd, fR, fS, ce, fT, V, cf, fU, fV, cg, fW, ch, ci, fX int32
	var p, aA, fY, fZ, f0, cj, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, L, ge, ck, gf, aB, gg, aC, gh, f int32
	var gi, gj, gk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dY, d3, d5, d9, eb, ek, eJ, fa, fu, fz, fB, fF, fH, fX, f2, f4
	_, _ = f8, ga
	W = 0
	cl = m.G0
	c = cl - 48
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = W
	aD = -1
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cn != 1 {
		f = aD
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	if co != 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, _consts[13]))
	if cr == 0 {
		goto K
	}
L:
	X = 0
	if l1 == X {
		f = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn9647(m, l1)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = X
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
K:
	if l1 == 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 0 {
		q = l1
		d = aE
		goto N
	}
	N = l1
O:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aF = 8
	aG = l0 + aF
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	cu = Fn9714(m, aG, ct, Y, Y, N, c+aF)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	q = N
	d = cG
N:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK&16 == 0 {
		goto Q
	}
R:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = aK
	e = 0
	Z = 33685504
	aM = cH
S:
	if aL&2048 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10247(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[13]))
	if cL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9647(m, q)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	z = 0
	if e == z {
		f = z
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = cN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN == 0 {
		aC = z
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cO&-1008 != 0 {
		f = z
		goto b
	}
	aB = z
r:
	m.StepsLeft = b - 1
	Fn11377(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = aB
	goto b
J:
	m.StepsLeft = b - 1
	Fn9599(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[13]))
	if cq != 0 {
		goto L
	}
	f = aD
	goto b
a:
	m.StepsLeft = b
	return 0
M:
	N = c + 24
	goto O
P:
	cw = *(*int32)(unsafe.Add(a, _consts[13]))
	if cw != 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	x = Fn9711(m, aG, cx)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8533519, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9523(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cD&64 != 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = cE - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	aJ = x
U:
	m.StepsLeft = b - 1
	Fn9523(m, aJ)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
h:
	f = 0
	goto b
T:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		aJ = aH
		goto U
	}
	goto h
V:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cI + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = cJ
	e = y
	Z = 33686280
	aM = y
	goto S
Q:
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if y != 0 {
		goto V
	}
	goto R
g:
	m.StepsLeft = b - 1
	Fn11805(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	f = aC
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = O + cP + 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ != 1 {
		goto W
	}
	aR = aO
X:
	aa = aR << 4
	cS = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(cS-ab) < uint32(aa) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ab + aa
	t = ab
	aS = Z
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aT != 0 {
		goto aa
	}
	ac = W
ab:
	aU = aT
	A = 0
	j = W
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(aU) {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P == 0 {
		Q = a7
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di + 1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+16))
	a8 = 0
	h = dk
	ag = a8
	a9 = a8
	ah = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto af
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if dm&4 != 0 {
		goto ag
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = dn
	ba = h + 24
ah:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if do == 0 {
		am = ag
		goto t
	}
	if B != 0 {
		goto ai
	}
	if ag&1 != 0 {
		goto aj
	}
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	if 17 <= uint32(ds-bd) {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 1
	m.StepsLeft = b - 1
	bf = Fn10284(m, du, dv-be, be)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = bf
al:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bg + bh<<4 + 32
	ai = bh
am:
	aj = ai - 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = base.B2i32(uint32(aj) < uint32(ak))
	if bi == 0 {
		goto an
	}
	bj = aj
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bj*20)+11)))
	if dy&6 == 0 {
		goto u
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dz == 10 {
		r = h
		goto c
	}
	if bi == 0 {
		goto ap
	}
	bl = aj
aq:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bl*20)+11)))
	if dB&4 != 0 {
		r = h
		goto c
	}
ar:
	m.StepsLeft = b - 1
	Fn10259(m, d, ai)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[13]))
	if dD != 0 {
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if dE != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	C = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	gj = *(*int64)(unsafe.Add(a, uint32(h)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(v))) = C
v:
	if B != 0 {
		am = 1
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = dN + bp
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dO + bp
	am = 0
t:
	h = ba
	ag = am
	a9 = B
	ah = ah - 1
	goto ae
W:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aP) < uint32(O) {
		goto au
	}
	aQ = O
av:
	aR = cR + aO - aQ
	goto X
au:
	aQ = aP
	goto av
Y:
	m.StepsLeft = b - 1
	cT = Fn10225(m, aa)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	t = cT
	aS = Z | 262144
	goto Z
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = cV
	goto ab
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if ca != 0 {
		goto aw
	}
	V = az
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if cf&134217728 != 0 {
		goto ay
	}
	ch = V
	ci = cf
az:
	if ci&262144 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ch
i:
	m.StepsLeft = b - 1
	Fn9647(m, q)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	L = 0
	if e == L {
		f = L
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = ge - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck == 0 {
		aC = L
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gf&-1008 != 0 {
		f = L
		goto b
	}
	aB = L
	goto r
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = cW + A
	aV = j + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aW + A
	aX = k + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ad == 0 {
		goto aB
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = base.B2i32(uint32(j) < uint32(ae))
	if aZ == 0 {
		goto aC
	}
	a0 = j
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a0*20)+11)))
	if cZ&6 == 0 {
		goto w
	}
	if ad == 10 {
		i = k
		goto d
	}
	if aZ == 0 {
		goto aE
	}
	a2 = j
aF:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2*20)+11)))
	if c1&4 != 0 {
		i = k
		goto d
	}
aG:
	m.StepsLeft = b - 1
	Fn10259(m, d, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c3 == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = j
	goto f
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = dh
	A = A + 16
	j = aV
	goto ac
aB:
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = cX | 67108864
	goto e
aH:
	a5 = A + aW
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a5+9))))
	if db != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	u = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 111669149697
	de = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	df = *(*int32)(unsafe.Add(a, uint32(aX)))
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(l+48))) = u
	goto e
d:
	a3 = 0
	if base.B2i32(int32(1)<<(uint(j)%32)&ac == a3)|(base.B2i32(ac == a3)|base.B2i32(31 < uint32(j))) != 0 {
		goto x
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c7 == 10 {
		goto x
	}
	if i == k {
		goto aK
	}
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = af
	*(*int32)(unsafe.Add(a, uint32(l+56))) = a4
	*(*int32)(unsafe.Add(a, uint32(l+52))) = c8
	if a4&65280 == 0 {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = c9 + 1
	goto e
w:
	if ad != 10 {
		i = k
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if c5&4 != 0 {
		i = k
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	i = c6 + 8
	goto d
aC:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cY&64 == 0 {
		goto w
	}
	a0 = ae
	goto aD
aE:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if c0&64 == 0 {
		goto aG
	}
	a2 = ae
	goto aF
aK:
	gi = *(*int64)(unsafe.Add(a, uint32(i)+4))
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = da
	*(*int64)(unsafe.Add(a, uint32(l+52))) = gi
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto e
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dc + 1
	goto aJ
s:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+27)))
	if dP&4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = 0
	m.StepsLeft = b - 1
	dQ = Fn10290(m, Q)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if bq != 0 {
		goto aL
	}
	ao = an
aM:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+26)))
	if dX&4 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ao
j:
	m.StepsLeft = b - 1
	Fn9647(m, q)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	E = 0
	if e == E {
		f = E
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = ef - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw == 0 {
		aC = E
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eg&-1008 == 0 {
		aB = E
		goto r
	}
	f = E
	goto b
af:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Q = dl
	goto s
ag:
	B = a9
	ba = h + 16
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	bb = Fn10289(m, c+44, B, c+20, c+8)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bb == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bb
	ai = dq
	goto am
aj:
	bc = 0
	m.StepsLeft = b - 1
	Fn12108(m, bc, 8446494, bc)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[37])) = bd + 16
	dt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = dt
	goto al
c:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if bn&65280 == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dM + 1
	goto v
u:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dI != 10 {
		r = h
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if dJ&4 != 0 {
		r = h
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	r = dK + 8
	goto c
an:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dx&64 == 0 {
		goto u
	}
	bj = ak
	goto ao
ap:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dA&64 == 0 {
		goto ar
	}
	bl = ak
	goto aq
as:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	dF = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dF + 1
	goto at
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&4194304 != 0 {
		goto aO
	}
	bz = aq
aP:
	if bz&262144 != 0 {
		goto aQ
	}
aR:
	ek = 75658108
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if em == 2 {
		goto aS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eJ = 75658104
	eK = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = eK
	*(*int32)(unsafe.Add(a, _consts[39])) = aw
	eL = *(*int32)(unsafe.Add(a, _consts[40]))
	if eL != -1 {
		goto aT
	}
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bT = *(*int32)(unsafe.Add(a, _consts[41]))
	if bT != 0 {
		goto aV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bU = eP
aW:
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32, int32))(m, eN, eO)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eR = *(*int32)(unsafe.Add(a, _consts[40]))
	if eR == -1 {
		w = S
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, _consts[42]))
	if S != eS {
		w = S
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11822(m, S, eT)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = eV
z:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, _consts[39])) = eW
	bV = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bV != 0 {
		goto aX
	}
	ax = w
aY:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+27)))
	if e2&8 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if e3&64 != 0 {
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	b0 = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11496(m, T)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
k:
	e6 = *(*int32)(unsafe.Add(a, _consts[13]))
	if e6 == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn12033(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = 0
A:
	fa = 75658142
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	b1 = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(b1)
	if fb&1 == b1 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if fc == 1 {
		goto aZ
	}
	fd = *(*int32)(unsafe.Add(a, _consts[35]))
	if fd != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b2 == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+26)))
	if fk&32 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(J)))
	b4 = fl - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 == 0 {
		goto a1
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fn&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11377(m, J)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[38])) = el
	if e == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = fp - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 == 0 {
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fr&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11377(m, e)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+26)))
	if ft&4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = b6
o:
	s = 0
	fK = *(*int32)(unsafe.Add(a, _consts[13]))
	if fK == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[39]))
	if U == 0 {
		goto a4
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if b8 == 0 {
		f = s
		goto b
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fM == 1 {
		f = s
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+24)))
	if fN == 149 {
		f = s
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = b9
	*(*int32)(unsafe.Add(a, uint32(U))) = 75658472
	f = s
	goto b
aL:
	D = an + 48
	br = bq
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if dS == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	dT = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dT - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn12032(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
B:
	bu = br - 1
	if bu != 0 {
		D = D + 16
		br = bu
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = dW
	goto aM
aN:
	dY = 75658096
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, _consts[37])) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, _consts[36])) = d0
	*(*int32)(unsafe.Add(a, _consts[47])) = ap
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = d1 - n
	if bv == 16384 {
		goto a6
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if 31 < uint32(d7) {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if bv == d8 {
		d9 = 75659204
		ea = *(*int32)(unsafe.Add(a, _consts[50]))
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = ea
		*(*int32)(unsafe.Add(a, _consts[50])) = n
		eb = 75659208
		ec = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = ec + 1
		goto j
	}
C:
	m.StepsLeft = b - 1
	Fn9523(m, n)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto j
a6:
	d2 = *(*int32)(unsafe.Add(a, _consts[51]))
	if 31 < uint32(d2) {
		goto C
	}
	d3 = 75659212
	d4 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d4
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	d5 = 75659216
	d6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = d6 + 1
	goto j
aO:
	bx = d - 48
	eh = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eh + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ei = *(*int32)(unsafe.Add(a, uint32(by)+24))
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = ei | aq&12582912
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = ej
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aR
aS:
	en = *(*int32)(unsafe.Add(a, _consts[53]))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ep = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ep
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ar&1 != 0 {
		goto a7
	}
	if ar != 0 {
		goto D
	}
a8:
	m.StepsLeft = b - 1
	Fn10282(m, d)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
D:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(et) < uint32(F) {
		goto a9
	}
	if bB&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + F*28
p:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(F) < uint32(bP) {
		goto ba
	}
bb:
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if av&1 != 0 {
		goto bc
	}
	bS = av
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int32)(unsafe.Add(a, _consts[39])) = g
	eC = *(*int32)(unsafe.Add(a, _consts[40]))
	if eC != -1 {
		goto be
	}
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eG = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, eF)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = en
	goto A
a7:
	eq = *(*int32)(unsafe.Add(a, _consts[55]))
	er = *(*int32)(unsafe.Add(a, uint32(eq+ar)))
	if er == 0 {
		goto a8
	}
	goto D
a9:
	if bB&262144 != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(R)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if eu&1 == 0 {
		goto bg
	}
bh:
	bC = as << 4
	ew = *(*int32)(unsafe.Add(a, uint32(R)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(R)+60))
	bD = ew + ex
	if G == bD {
		goto bi
	}
	H = g + bC
	bG = 0
	bH = G - as
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = H + (bD-G)<<4
	bJ = 40
	bK = H + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ))) = bL
	bM = 32
	gk = *(*int64)(unsafe.Add(a, uint32(H+bM)))
	*(*int64)(unsafe.Add(a, uint32(bI+bM))) = gk
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bN = bG | bL
	bO = bH + 1
	if bO != 0 {
		H = H - 16
		bG = bN
		bH = bO
		goto bj
	}
	if bN&65280 == 0 {
		goto E
	}
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ez | 524288
E:
	goto p
bg:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev + G*28
	goto bh
bi:
	at = g + bC + 41
	bE = G - as
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ey != 0 {
		goto bk
	}
	bF = bE + 1
	if bF != 0 {
		at = at - 16
		bE = bF
		goto bl
	}
	goto E
ba:
	au = F<<4 + g + 56
	bQ = F - bP
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bR = bQ + 1
	if bR != 0 {
		au = au + 16
		bQ = bR
		goto bm
	}
	goto bb
bc:
	eA = *(*int32)(unsafe.Add(a, _consts[55]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+av)))
	bS = eB
	goto bd
be:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn11821(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bf
aT:
	m.StepsLeft = b - 1
	Fn11821(m, aw)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aU
aV:
	bU = bT
	goto aW
aX:
	I = w + 48
	bW = bV
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	if eX == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eY - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn12032(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
F:
	bZ = bW - 1
	if bZ != 0 {
		I = I + 16
		bW = bZ
		goto bn
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = e1
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10205(m)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn9599(m)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn12033(m, ff)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = 0
	goto l
a1:
	m.StepsLeft = b - 1
	Fn11805(m, J)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto m
a2:
	m.StepsLeft = b - 1
	Fn11805(m, e)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto n
a3:
	fu = 75658096
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, _consts[37])) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, _consts[36])) = fw
	*(*int32)(unsafe.Add(a, _consts[47])) = ay
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = fx - o
	if b7 == 16384 {
		goto bo
	}
	fD = *(*int32)(unsafe.Add(a, _consts[48]))
	if 31 < uint32(fD) {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, _consts[49]))
	if b7 == fE {
		fF = 75659204
		fG = *(*int32)(unsafe.Add(a, _consts[50]))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = fG
		*(*int32)(unsafe.Add(a, _consts[50])) = o
		fH = 75659208
		fI = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = fI + 1
		goto o
	}
G:
	m.StepsLeft = b - 1
	Fn9523(m, o)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto o
bo:
	fy = *(*int32)(unsafe.Add(a, _consts[51]))
	if 31 < uint32(fy) {
		goto G
	}
	fz = 75659212
	fA = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fA
	*(*int32)(unsafe.Add(a, _consts[52])) = o
	fB = 75659216
	fC = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = fC + 1
	goto o
a4:
	m.StepsLeft = b - 1
	Fn10149(m, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	f = s
	goto b
aw:
	K = az + 48
	cb = ca
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K+9))))
	if fP == 0 {
		goto H
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn12032(m, fR)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
H:
	ce = cb - 1
	if ce != 0 {
		K = K + 16
		cb = ce
		goto bp
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = fT
	goto ax
ay:
	fU = *(*int32)(unsafe.Add(a, uint32(V)+44))
	m.StepsLeft = b - 1
	Fn10287(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	ch = cg
	ci = fW
	goto az
aA:
	fX = 75658096
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, _consts[37])) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, _consts[36])) = fZ
	*(*int32)(unsafe.Add(a, _consts[47])) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = f0 - p
	if cj == 16384 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[48]))
	if 31 < uint32(f6) {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if cj == f7 {
		f8 = 75659204
		f9 = *(*int32)(unsafe.Add(a, _consts[50]))
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = f9
		*(*int32)(unsafe.Add(a, _consts[50])) = p
		ga = 75659208
		gb = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = gb + 1
		goto i
	}
I:
	m.StepsLeft = b - 1
	Fn9523(m, p)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto i
bq:
	f1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if 31 < uint32(f1) {
		goto I
	}
	f2 = 75659212
	f3 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[52])) = p
	f4 = 75659216
	f5 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = f5 + 1
	goto i
}
func Fn12504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eb, c, ec, al, ed, aE, by, bz, L, N, bA, q, bB, bC, bD int32
	var bE, aF, ee, bF, ef, eg, bG, o, bH, am, bI, r, bJ, bK, bL, bM int32
	var aG, eh, bN, ei, an, ao, ej, e, f, aH, bO, O, P, bP, aI, bQ int32
	var s, bR, bS, bT, bU, aJ, ek, bV, el, em, Q, t, R, bW, aK, en int32
	var bX, bY, eo, bZ, ep, aL, b0, b1, eq, er, u, b2, b3, b4, b5, aM int32
	var es, b6, et, S, eu, aN, aO, b7, T, U, b8, aP, b9, v, ca, cb int32
	var cc, cd, aQ, ev, ce, ew, ex, V, w, cf, aR, aS, ey, cg, ch, ez int32
	var ci, eA, aT, cj, ck, ap, aq, eB, cl, eC, aU, eD, ar, as, aV, cm int32
	var aW, W, at, cn, x, co, cp, cq, cr, aX, eE, cs, eF, eG, au, ct int32
	var cu, cv, cw, cx, y, p, cy, cz, cA, eH, eI, eJ, aY, cB, cC, eK int32
	var eL, eM, eN, cD, eO, av, eP, cE, cF, cG, X, Y, cH, aZ, cI, z int32
	var cJ, cK, cL, cM, a0, eQ, cN, eR, eS, Z, A, cO, a1, a2, eT, cP int32
	var cQ, eU, cR, eV, a3, cS, cT, eW, eX, cU, eY, g, h, j, aw, cV int32
	var eZ, e0, cW, a4, a5, cX, e1, cY, ax, cZ, e2, c0, e3, a6, a7, e4 int32
	var e5, e6, c1, c2, a8, e7, a9, ba, bb, c3, aa, ab, c4, bc, c5, B int32
	var c6, c7, c8, c9, bd, e8, da, e9, fa, ac, C, db, be, bf, fb, dc int32
	var dd, fc, de, fd, bg, df, dg, n, l, fe, bh, ff, dh, fg, ay, fh int32
	var di, dj, dk, ad, bi, bj, bk, D, dl, dm, dn, do, bl, fi, dp, fj int32
	var fk, dq, az, dr, ds, fl, fm, dt, fn, aA, fo, du, dv, dw, ae, af int32
	var dx, bm, dy, E, dz, dA, dB, dC, bn, fp, dD, fq, fr, ag, F, dE int32
	var bo, bp, fs, dF, dG, ft, dH, fu, bq, dI, dJ, i, k, fv, G, dK int32
	var dL, dM, dN, br, fw, dO, fx, aB, fy, dP, dQ, dR, ah, ai, dS, bs int32
	var dT, H, dU, dV, dW, dX, bt, fz, dY, fA, fB, aj, I, dZ, bu, bv int32
	var fC, d0, d1, fD, d2, fE, bw, d3, d4, J, aC, ak, d5, d6, d7, d8 int32
	var d9, fF, ea, fG, bx, fH, d, fI, fJ, aD int32
	K = 0
	eb = m.G0
	c = eb - 16
	m.G0 = c
	if l0 == K {
		aD = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 80
	ec = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	al = m.T0[ec].(func(*base.Module, int32) int32)(m, 81)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	if al == 0 {
		aD = K
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto s
	}
	e = al
	f = 0
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH != 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eq == 0 {
		goto v
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < u {
		goto x
	}
	if u <= 0 {
		goto y
	}
	if 1048575 < uint32(u) {
		d = e
		goto a
	}
	b2 = 1048576
	b3 = 1
	b4 = int32(uint32(u+b3) >> (uint(b3) % 32))
	if uint32(b2-b4) < uint32(u) {
		goto z
	}
	b5 = b4 + u
A:
	aM = b5
B:
	es = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	b6 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, e, aM+1)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	if b6 == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	S = b6
C:
	eu = 12079
	*(*uint16)(unsafe.Add(a, uint32(S+f))) = uint16(eu)
	aN = f + 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO != 0 {
		goto D
	}
	ar = S
	as = aN
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aV == 0 {
		goto F
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cm == 0 {
		goto G
	}
	aW = aV
	W = ar
	at = as
	cn = cm
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= at {
		goto I
	}
	au = W
	ct = cn
J:
	*(*uint8)(unsafe.Add(a, uint32(au+at))) = uint8(ct)
	cu = 1
	cv = at + cu
	cw = aW + cu
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx != 0 {
		aW = cw
		W = au
		at = cv
		cn = cx
		goto H
	}
	y = au
	p = cv
i:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cy <= 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p+10 < cz {
		goto L
	}
	m.StepsLeft = b - 1
	cA = Fn12505(m, y, c+12)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	if cA == 0 {
		d = y
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cA
	cB = eJ
	cC = eI
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	m.StepsLeft = b - 1
	eK = Fn26248(m, aY+p, cB-p, 8814319, c)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	g = aY
	h = eK + p
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw == 0 {
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cV != 47 {
		goto O
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((eZ&223-65)&255) {
		goto e
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if e0 != 58 {
		goto e
	}
	cW = 8721216
	if aw == cW {
		goto P
	}
	if aw == 0 {
		goto Q
	}
	a4 = aw
	a5 = cW
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cX != e1 {
		goto S
	}
	cY = 1
	if cX != 0 {
		a4 = a4 + cY
		a5 = a5 + cY
		goto R
	}
	ax = 1
g:
	if ax == 0 {
		goto e
	}
	cZ = h + 3
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e2 <= cZ {
		goto T
	}
	a6 = g
U:
	a7 = a6 + h
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(e4)
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(a7+1))) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	*(*uint8)(unsafe.Add(a, uint32(a7+2))) = uint8(e6)
	c1 = a6
	c2 = cZ
	a8 = j + 3
V:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = c1
	ba = c2
	bb = e7
	c3 = a8
W:
	if bb&255 == 0 {
		goto X
	}
	aa = ba
	ab = a9
	c4 = bb
	bc = c3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = aa + 3
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B <= c5 {
		goto Z
	}
	ac = ab
	C = c4
aa:
	db = 255
	if base.B2i32(uint32((C-48)&db) < 10)|base.B2i32(uint32((C&-33-65)&db) < 26) != 0 {
		goto j
	}
	be = C & 255
	switch be - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 26, 28, 31, 62, 93:
		goto j
	default:
	}
	bf = aa + ac
	fb = 37
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(fb)
	dc = C & 15
	if 9 < uint32(dc) {
		goto ab
	}
	dd = 48
ac:
	fc = dd + dc
	*(*uint8)(unsafe.Add(a, uint32(bf+2))) = uint8(fc)
	if 159 < uint32(be) {
		goto ad
	}
	de = 48
ae:
	fd = int32(uint32(be)>>4) + de
	*(*uint8)(unsafe.Add(a, uint32(bf+1))) = uint8(fd)
	bg = c5
af:
	df = bc + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg != 0 {
		aa = bg
		ab = ac
		c4 = dg
		bc = df
		goto Y
	}
	n = bg
	l = ac
k:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fe != 0 {
		goto ag
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fl == 0 {
		goto ah
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n+3 < fm {
		goto ai
	}
	m.StepsLeft = b - 1
	dt = Fn12505(m, l, c+12)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	if dt == 0 {
		d = l
		goto a
	}
	aA = dt
aj:
	fo = 63
	*(*uint8)(unsafe.Add(a, uint32(aA+n))) = uint8(fo)
	du = n + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if dw == 0 {
		goto ak
	}
	ae = aA
	af = du
	dx = dw
	bm = dv
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = af + 3
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E <= dy {
		goto am
	}
	ag = ae
	F = dx
an:
	dE = 255
	if base.B2i32(uint32((F-48)&dE) < 10)|base.B2i32(uint32((F&-33-65)&dE) < 26) != 0 {
		goto l
	}
	bo = F & 255
	switch bo - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto l
	default:
	}
	bp = ag + af
	fs = 37
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fs)
	dF = F & 15
	if 9 < uint32(dF) {
		goto ao
	}
	dG = 48
ap:
	ft = dG + dF
	*(*uint8)(unsafe.Add(a, uint32(bp+2))) = uint8(ft)
	if 159 < uint32(bo) {
		goto aq
	}
	dH = 48
ar:
	fu = int32(uint32(bo)>>4) + dH
	*(*uint8)(unsafe.Add(a, uint32(bp+1))) = uint8(fu)
	bq = dy
as:
	dI = bm + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ != 0 {
		ae = ag
		af = bq
		dx = dJ
		bm = dI
		goto al
	}
	i = ag
	k = bq
d:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fv == 0 {
		J = i
		aC = k
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k+3 < G {
		goto at
	}
	if G <= 0 {
		goto au
	}
	if 1048575 < uint32(G) {
		d = i
		goto a
	}
	dK = 1048576
	dL = 1
	dM = int32(uint32(G+dL) >> (uint(dL) % 32))
	if uint32(dK-dM) < uint32(G) {
		goto av
	}
	dN = dM + G
aw:
	br = dN
ax:
	fw = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	dO = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, i, br+1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	if dO == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	aB = dO
ay:
	fy = 35
	*(*uint8)(unsafe.Add(a, uint32(aB+k))) = uint8(fy)
	dP = k + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dR == 0 {
		goto az
	}
	ah = aB
	ai = dP
	dS = dR
	bs = dQ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = ai + 3
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H <= dT {
		goto aB
	}
	aj = ah
	I = dS
aC:
	dZ = 255
	if base.B2i32(uint32((I-48)&dZ) < 10)|base.B2i32(uint32((I&-33-65)&dZ) < 26) != 0 {
		goto n
	}
	bu = I & 255
	switch bu - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto n
	default:
	}
	bv = aj + ai
	fC = 37
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(fC)
	d0 = I & 15
	if 9 < uint32(d0) {
		goto aD
	}
	d1 = 48
aE:
	fD = d1 + d0
	*(*uint8)(unsafe.Add(a, uint32(bv+2))) = uint8(fD)
	if 159 < uint32(bu) {
		goto aF
	}
	d2 = 48
aG:
	fE = int32(uint32(bu)>>4) + d2
	*(*uint8)(unsafe.Add(a, uint32(bv+1))) = uint8(fE)
	bw = dT
aH:
	d3 = bs + 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if d4 != 0 {
		ah = aj
		ai = bw
		dS = d4
		bs = d3
		goto aA
	}
	J = aj
	aC = bw
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC < ak {
		goto aI
	}
	if ak <= 0 {
		goto aJ
	}
	if 1048575 < uint32(ak) {
		d = J
		goto a
	}
	d5 = 1
	d6 = ak + d5
	d7 = int32(uint32(d6) >> (uint(d5) % 32))
	if uint32(1048576-d7) < uint32(ak) {
		goto aK
	}
	d8 = d6 + d7
aL:
	d9 = d8
aM:
	fF = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	ea = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, J, d9)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto b
	}
	if ea == 0 {
		d = J
		goto a
	}
	bx = ea
aN:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+bx))) = uint8(fH)
	aD = bx
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return aD
b:
	m.StepsLeft = b
	return 0
a:
	fI = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	aD = 0
	goto f
s:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if by == 0 {
		an = al
		ao = K
		goto o
	}
	bz = by
	L = al
	N = K
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = N + aE
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= N {
		goto aP
	}
	bG = bz
	o = L
aQ:
	*(*uint8)(unsafe.Add(a, uint32(o+N))) = uint8(bG)
	bH = 1
	am = N + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bA+bH))))
	if bI != 0 {
		bz = bI
		L = o
		N = am
		goto aO
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am < r {
		an = o
		ao = am
		goto o
	}
	if r <= 0 {
		goto aR
	}
	if 1048575 < uint32(r) {
		d = o
		goto a
	}
	bJ = 1048576
	bK = 1
	bL = int32(uint32(r+bK) >> (uint(bK) % 32))
	if uint32(bJ-bL) < uint32(r) {
		goto aS
	}
	bM = bL + r
aT:
	aG = bM
aU:
	eh = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bN = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, o, aG+1)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if bN == 0 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	an = bN
	ao = am
o:
	ej = 58
	*(*uint8)(unsafe.Add(a, uint32(an+ao))) = uint8(ej)
	e = an
	f = ao + 1
	goto t
aP:
	if q <= 0 {
		goto aV
	}
	if 1048575 < uint32(q) {
		d = L
		goto a
	}
	bB = 1048576
	bC = 1
	bD = int32(uint32(q+bC) >> (uint(bC) % 32))
	if uint32(bB-bD) < uint32(q) {
		goto aW
	}
	bE = bD + q
aX:
	aF = bE
aY:
	ee = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bF = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, L, aF+1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	if bF == 0 {
		d = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bG = eg
	o = bF
	goto aQ
aV:
	aF = 80
	goto aY
aW:
	bE = bB
	goto aX
aR:
	aG = 80
	goto aU
aS:
	bM = bJ
	goto aT
u:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bO == 0 {
		i = e
		k = f
		goto d
	}
	O = e
	P = f
	bP = bO
	aI = aH
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = P + 3
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s <= bQ {
		goto a0
	}
	Q = O
	t = bP
a1:
	R = t & 255
	switch R - 36 {
	case 0, 2, 7, 8, 11, 22, 23, 25, 27, 28, 55, 57:
		goto h
	default:
	}
	bW = 255
	if base.B2i32(uint32((t-48)&bW) < 10)|base.B2i32(uint32((t&-33-65)&bW) < 26) != 0 {
		goto h
	}
	switch R - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		goto h
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto p
	default:
	}
	if R != 126 {
		goto p
	}
h:
	*(*uint8)(unsafe.Add(a, uint32(Q+P))) = uint8(t)
	aL = P + 1
a2:
	b0 = aI + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 != 0 {
		O = Q
		P = aL
		bP = b1
		aI = b0
		goto aZ
	}
	i = Q
	k = aL
	goto d
a0:
	if s <= 0 {
		goto a3
	}
	if 1048575 < uint32(s) {
		d = O
		goto a
	}
	bR = 1048576
	bS = 1
	bT = int32(uint32(s+bS) >> (uint(bS) % 32))
	if uint32(bR-bT) < uint32(s) {
		goto a4
	}
	bU = bT + s
a5:
	aJ = bU
a6:
	ek = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bV = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, O, aJ+1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	if bV == 0 {
		d = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	Q = bV
	t = em
	goto a1
a3:
	aJ = 80
	goto a6
a4:
	bU = bR
	goto a5
p:
	aK = Q + P
	en = 37
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(en)
	bX = t & 15
	if 9 < uint32(bX) {
		goto a7
	}
	bY = 48
a8:
	eo = bY + bX
	*(*uint8)(unsafe.Add(a, uint32(aK+2))) = uint8(eo)
	if 159 < uint32(R) {
		goto a9
	}
	bZ = 48
ba:
	ep = int32(uint32(R)>>4) + bZ
	*(*uint8)(unsafe.Add(a, uint32(aK+1))) = uint8(ep)
	aL = bQ
	goto a2
a7:
	bY = 55
	goto a8
a9:
	bZ = 55
	goto ba
bb:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eM != 0 {
		goto bc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eW == 0 {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < eX {
		goto be
	}
	m.StepsLeft = b - 1
	cU = Fn12505(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	if cU == 0 {
		d = e
		goto a
	}
	g = cU
	h = f
	goto c
v:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if er == 0 {
		goto bb
	}
	goto w
x:
	S = e
	goto C
y:
	aM = 80
	goto B
z:
	b5 = b2
	goto A
D:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b7 == 0 {
		goto bf
	}
	T = S
	U = aN
	b8 = b7
	aP = aO
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = U + 3
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v <= b9 {
		goto bh
	}
	V = T
	w = b8
bi:
	cf = 255
	if base.B2i32(uint32((w-48)&cf) < 10)|base.B2i32(uint32((w&-33-65)&cf) < 26) != 0 {
		goto q
	}
	aR = w & 255
	switch aR - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 62, 93:
		goto q
	default:
	}
	aS = V + U
	ey = 37
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ey)
	cg = w & 15
	if 9 < uint32(cg) {
		goto bj
	}
	ch = 48
bk:
	ez = ch + cg
	*(*uint8)(unsafe.Add(a, uint32(aS+2))) = uint8(ez)
	if 159 < uint32(aR) {
		goto bl
	}
	ci = 48
bm:
	eA = int32(uint32(aR)>>4) + ci
	*(*uint8)(unsafe.Add(a, uint32(aS+1))) = uint8(eA)
	aT = b9
bn:
	cj = aP + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ck != 0 {
		T = V
		U = aT
		b8 = ck
		aP = cj
		goto bg
	}
	ap = V
	aq = aT
bo:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq+3 < eB {
		goto bp
	}
	m.StepsLeft = b - 1
	cl = Fn12505(m, ap, c+12)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if cl == 0 {
		d = ap
		goto a
	}
	aU = cl
bq:
	eD = 64
	*(*uint8)(unsafe.Add(a, uint32(aU+aq))) = uint8(eD)
	ar = aU
	as = aq + 1
	goto E
bf:
	ap = S
	aq = aN
	goto bo
bh:
	if v <= 0 {
		goto br
	}
	if 1048575 < uint32(v) {
		d = T
		goto a
	}
	ca = 1048576
	cb = 1
	cc = int32(uint32(v+cb) >> (uint(cb) % 32))
	if uint32(ca-cc) < uint32(v) {
		goto bs
	}
	cd = cc + v
bt:
	aQ = cd
bu:
	ev = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	ce = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, T, aQ+1)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	if ce == 0 {
		d = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	V = ce
	w = ex
	goto bi
br:
	aQ = 80
	goto bu
bs:
	cd = ca
	goto bt
q:
	*(*uint8)(unsafe.Add(a, uint32(V+U))) = uint8(w)
	aT = U + 1
	goto bn
bj:
	ch = 55
	goto bk
bl:
	ci = 55
	goto bm
bp:
	aU = ap
	goto bq
F:
	y = ar
	p = as
	goto i
G:
	y = ar
	p = as
	goto i
I:
	if x <= 0 {
		goto bv
	}
	if 1048575 < uint32(x) {
		d = W
		goto a
	}
	co = 1048576
	cp = 1
	cq = int32(uint32(x+cp) >> (uint(cp) % 32))
	if uint32(co-cq) < uint32(x) {
		goto bw
	}
	cr = cq + x
bx:
	aX = cr
by:
	eE = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	cs = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, W, aX+1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	if cs == 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	au = cs
	ct = eG
	goto J
bv:
	aX = 80
	goto by
bw:
	cr = co
	goto bx
K:
	g = y
	h = p
	goto c
L:
	aY = y
	cB = cz
	cC = cy
	goto M
bc:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < eN {
		goto bz
	}
	m.StepsLeft = b - 1
	cD = Fn12505(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	if cD == 0 {
		d = e
		goto a
	}
	av = cD
bA:
	eP = 12079
	*(*uint16)(unsafe.Add(a, uint32(av+f))) = uint16(eP)
	cE = f + 2
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == 0 {
		g = av
		h = cE
		goto c
	}
	X = av
	Y = cE
	cH = cG
	aZ = cF
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = Y + 3
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z <= cI {
		goto bC
	}
	Z = X
	A = cH
bD:
	cO = 255
	if base.B2i32(uint32((A-48)&cO) < 10)|base.B2i32(uint32((A&-33-65)&cO) < 26) != 0 {
		goto r
	}
	a1 = A & 255
	switch a1 - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 31, 62, 93:
		goto r
	default:
	}
	a2 = Z + Y
	eT = 37
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(eT)
	cP = A & 15
	if 9 < uint32(cP) {
		goto bE
	}
	cQ = 48
bF:
	eU = cQ + cP
	*(*uint8)(unsafe.Add(a, uint32(a2+2))) = uint8(eU)
	if 159 < uint32(a1) {
		goto bG
	}
	cR = 48
bH:
	eV = int32(uint32(a1)>>4) + cR
	*(*uint8)(unsafe.Add(a, uint32(a2+1))) = uint8(eV)
	a3 = cI
bI:
	cS = aZ + 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cT != 0 {
		X = Z
		Y = a3
		cH = cT
		aZ = cS
		goto bB
	}
	g = Z
	h = a3
	goto c
bz:
	av = e
	goto bA
bC:
	if z <= 0 {
		goto bJ
	}
	if 1048575 < uint32(z) {
		d = X
		goto a
	}
	cJ = 1048576
	cK = 1
	cL = int32(uint32(z+cK) >> (uint(cK) % 32))
	if uint32(cJ-cL) < uint32(z) {
		goto bK
	}
	cM = cL + z
bL:
	a0 = cM
bM:
	eQ = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	cN = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, X, a0+1)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	if cN == 0 {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	Z = cN
	A = eS
	goto bD
bJ:
	a0 = 80
	goto bM
bK:
	cM = cJ
	goto bL
r:
	*(*uint8)(unsafe.Add(a, uint32(Z+Y))) = uint8(A)
	a3 = Y + 1
	goto bI
bE:
	cQ = 55
	goto bF
bG:
	cR = 55
	goto bH
bd:
	g = e
	h = f
	goto c
be:
	g = e
	h = f
	goto c
N:
	n = h
	l = g
	goto k
e:
	c1 = g
	c2 = h
	a8 = j
	goto V
O:
	a9 = g
	ba = h
	bb = cV
	c3 = j
	goto W
P:
	ax = 1
	goto g
Q:
	ax = 0
	goto g
S:
	ax = 0
	goto g
T:
	m.StepsLeft = b - 1
	c0 = Fn12505(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	if c0 == 0 {
		d = g
		goto a
	}
	a6 = c0
	goto U
X:
	n = ba
	l = a9
	goto k
Z:
	if B <= 0 {
		goto bN
	}
	if 1048575 < uint32(B) {
		d = ab
		goto a
	}
	c6 = 1048576
	c7 = 1
	c8 = int32(uint32(B+c7) >> (uint(c7) % 32))
	if uint32(c6-c8) < uint32(B) {
		goto bO
	}
	c9 = c8 + B
bP:
	bd = c9
bQ:
	e8 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	da = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ab, bd+1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if da == 0 {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ac = da
	C = fa
	goto aa
bN:
	bd = 80
	goto bQ
bO:
	c9 = c6
	goto bP
j:
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(C)
	bg = aa + 1
	goto af
ab:
	dd = 55
	goto ac
ad:
	de = 55
	goto ae
ag:
	bh = n + 1
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh < ff {
		goto bR
	}
	m.StepsLeft = b - 1
	dh = Fn12505(m, l, c+12)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if dh == 0 {
		d = l
		goto a
	}
	ay = dh
bS:
	fh = 63
	*(*uint8)(unsafe.Add(a, uint32(n+ay))) = uint8(fh)
	di = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if dj == 0 {
		goto bT
	}
	dk = dj
	ad = ay
	bi = bh
	bj = di
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bi + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D <= bk {
		goto bV
	}
	dq = dk
	az = ad
bW:
	*(*uint8)(unsafe.Add(a, uint32(az+bi))) = uint8(dq)
	dr = bj + 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if ds != 0 {
		dk = ds
		ad = az
		bi = bk
		bj = dr
		goto bU
	}
	i = az
	k = bk
	goto d
bR:
	ay = l
	goto bS
bT:
	i = ay
	k = bh
	goto d
bV:
	if D <= 0 {
		goto bX
	}
	if 1048575 < uint32(D) {
		d = ad
		goto a
	}
	dl = 1048576
	dm = 1
	dn = int32(uint32(D+dm) >> (uint(dm) % 32))
	if uint32(dl-dn) < uint32(D) {
		goto bY
	}
	do = dn + D
bZ:
	bl = do
b0:
	fi = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	dp = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ad, bl+1)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	if dp == 0 {
		d = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dq = fk
	az = dp
	goto bW
bX:
	bl = 80
	goto b0
bY:
	do = dl
	goto bZ
ah:
	i = l
	k = n
	goto d
ai:
	aA = l
	goto aj
ak:
	i = aA
	k = du
	goto d
am:
	if E <= 0 {
		goto b1
	}
	if 1048575 < uint32(E) {
		d = ae
		goto a
	}
	dz = 1048576
	dA = 1
	dB = int32(uint32(E+dA) >> (uint(dA) % 32))
	if uint32(dz-dB) < uint32(E) {
		goto b2
	}
	dC = dB + E
b3:
	bn = dC
b4:
	fp = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	dD = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ae, bn+1)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	if dD == 0 {
		d = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ag = dD
	F = fr
	goto an
b1:
	bn = 80
	goto b4
b2:
	dC = dz
	goto b3
l:
	*(*uint8)(unsafe.Add(a, uint32(ag+af))) = uint8(F)
	bq = af + 1
	goto as
ao:
	dG = 55
	goto ap
aq:
	dH = 55
	goto ar
at:
	aB = i
	goto ay
au:
	br = 80
	goto ax
av:
	dN = dK
	goto aw
az:
	J = aB
	aC = dP
	goto m
aB:
	if H <= 0 {
		goto b5
	}
	if 1048575 < uint32(H) {
		d = ah
		goto a
	}
	dU = 1048576
	dV = 1
	dW = int32(uint32(H+dV) >> (uint(dV) % 32))
	if uint32(dU-dW) < uint32(H) {
		goto b6
	}
	dX = dW + H
b7:
	bt = dX
b8:
	fz = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	dY = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, ah, bt+1)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	if dY == 0 {
		d = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	aj = dY
	I = fB
	goto aC
b5:
	bt = 80
	goto b8
b6:
	dX = dU
	goto b7
n:
	*(*uint8)(unsafe.Add(a, uint32(aj+ai))) = uint8(I)
	bw = ai + 1
	goto aH
aD:
	d1 = 55
	goto aE
aF:
	d2 = 55
	goto aG
aI:
	bx = J
	goto aN
aJ:
	d9 = 81
	goto aM
aK:
	d8 = 1048577
	goto aL
}
func Fn20904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, ia, d, ib, dc, g, aj, L, D, E, N, dd, de, df, bG, aN int32
	var ic, id, dg, dh, di, ie, bH, dj, ig, dk, v, ih, dl, dm, ii, ij int32
	var dn, do, dp, dq, dr, ik, ds, dt, du, il, bI, im, F, in, dv, dw int32
	var io, dx, ip, dy, iq, ir, bJ, dz, is, it, dA, dB, dC, f, iu, iv int32
	var w, dD, iw, ix, dE, dF, iy, dG, iz, iA, iB, dH, iC, iD, h, iE int32
	var i, iF, ak, bK, dI, dJ, dK, iG, iH, iI, iJ, dL, iK, aO, iL, iM int32
	var iN, iO, x, iP, bL, aP, bM, bN, dM, dN, j, O, al, dO, iQ, dP int32
	var bO, P, bP, am, dQ, iR, iS, iT, dR, iU, iV, iW, dS, iX, iY, iZ int32
	var i0, an, i1, dT, i2, i3, i4, bQ, i5, bR, i6, i7, i8, y, i9, bS int32
	var aQ, bT, bU, dU, dV, k, Q, ao, dW, ja, dX, bV, R, bW, ap, dY int32
	var jb, jc, jd, dZ, je, jf, jg, d0, jh, ji, jj, jk, aq, jl, bX, jm int32
	var jn, d1, aR, bY, bZ, jo, b0, d2, aS, aT, d3, jp, l, s, d4, d5 int32
	var d6, d7, aU, S, jq, jr, b1, T, U, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, b2, V, eh, ei, ej, ek, el, em, en, eo, aV, js, jt, ju int32
	var ep, b3, eq, aW, ar, W, X, z, Y, as, Z, at, au, av, aw, er int32
	var es, jv, et, jw, jx, jy, aa, ab, eu, ac, ax, ev, ew, ad, ex, ey int32
	var aX, ez, eA, A, aY, aZ, eB, eC, b4, eD, a0, a1, ay, b5, az, aA int32
	var jz, eE, eF, eG, eH, eI, eJ, jA, eK, eL, ae, a2, jB, jC, eM, eN int32
	var eO, eP, eQ, b6, b7, eR, eS, G, eT, B, eU, eV, q, b8, jD, eW int32
	var eX, a3, jE, b9, ca, eY, cb, eZ, e0, cc, H, cd, jF, e1, e2, a4 int32
	var jG, ce, cf, e3, cg, e4, e5, ch, ci, a5, a6, jH, jI, cj, e6, e7 int32
	var e8, e9, fa, fb, a7, fc, fd, ck, fe, ff, fg, fh, cl, fi, jJ, aB int32
	var fj, cm, fk, aC, fl, fm, cn, co, cp, cq, cr, cs, ct, t, af, c int32
	var e, u, I, a8, fn, fo, fp, a9, ba, fq, bb, bc, fr, cu, cv, bd int32
	var jK, fs, ft, jL, fu, fv, cw, jM, fw, fx, cx, jN, fy, fz, cy, aD int32
	var cz, jO, jP, cA, aE, aF, be, fA, fB, n, fC, jQ, fD, fE, jR, fF int32
	var jS, fG, jT, fH, jU, fI, jV, fJ, jW, fK, jX, fL, fM, fN, aG, fO int32
	var jY, fP, jZ, fQ, fR, fS, cB, j0, fT, fU, j1, j2, fV, j3, fW, j4 int32
	var cC, fX, cD, fY, cE, bf, fZ, f0, j5, cF, f1, cG, bg, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, cH, ge, gf, gg, gh, gi, cI int32
	var cJ, j6, j7, j8, j9, ka, gj, cK, r, gk, cL, gl, aH, gm, gn, cM int32
	var gp, cN, J, aI, bh, gq, gr, o, gs, kb, gt, gu, kc, gv, kd, gw int32
	var ke, gx, kf, gy, kg, gz, kh, gA, ki, gB, gC, gD, aJ, gE, kj, gF int32
	var kk, gG, cO, ag, cP, bi, bj, bk, bl, cQ, cR, cS, cT, bm, cU, cV int32
	var bn, cW, cX, gH, cY, cZ, c0, c1, kl, ah, c2, km, gI, c3, kn, ko int32
	var kp, kq, kr, ks, kt, gJ, ku, kv, kw, kx, gK, ky, kz, kA, c4, gL int32
	var gM, p, C, kB int32
	var K, kC, kD, kE, kF, kG, kH, kI, gN, gO, kJ, gP, gQ, gR, kK, gS int64
	var gT, bo, gU, gV, kL, bp, c5, gW, gX, gY, gZ, aK, c6, g0, c7, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, aL, c8, hb, c9, da, db, hc int64
	var hd, bq, he, hf, hg, kM, br, hh, hi, hj, kN, hk, hl, hm, kO, bs int64
	var hn, ho, hp, kP, kQ, kR, kS, kT, hq, hr, bt, bu, bv, hs, ht, hu int64
	var hv, kU, kV, kW, kX, kY, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var ai, bw, hG, kZ, hH, k0, hI, k1, hJ, k2, hK, k3, hL, bx, by, bz int64
	var hM, k4, hN, k5, hO, k6, hP, k7, k8, hQ, k9, hR, hS, hT, hU, la int64
	var lb, hV, lc, ld, le, lf, lg, hW, hX, bA, bB, bC, hY, hZ, h0, h1 int64
	var h2, lh, h3, bD, bE, bF, h4, li, h5, lj, h6, lk, h7, ll, lm, h8 int64
	var ln, lo, h9 int64
	_, _ = jE, jG
	aM = 0
	K = 0
	ia = m.G0
	d = ia - 6816
	m.G0 = d
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = d - -64
	base.MemoryFill(m, dc|4, aM, int32(2756))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ib
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+88))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dc
	D = *(*int32)(unsafe.Add(a, uint32(g)+84))
	E = *(*int32)(unsafe.Add(a, uint32(D)+156))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dd == aM {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)+4))
	df = int32(uint32(l4)>>16) & 15
	if de == df {
		dg = de
		dh = dd
		goto H
	}
	bG = df
I:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bG
	aN = L + 8
	ic = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = ic
	kC = *(*int64)(unsafe.Add(a, uint32(aj)+28))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(aj)+12))
	*(*int64)(unsafe.Add(a, uint32(aN))) = kE
	id = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dg = bG
	dh = id
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = dh
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = g
	di = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = di
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = dg
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ie = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = ie
	bH = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	if bH == di {
		goto J
	}
	v = bH
K:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(ih) <= uint32(l3) {
		p = d
		C = 6
		goto b
	}
	dl = v + 16
	dm = l3 << 1
	ii = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dm+ii))))
	dn = ij & 8191
	do = dl + dn<<2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp != 0 {
		f = dp
		goto h
	}
	dq = do
	dr = dn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = *(*int32)(unsafe.Add(a, uint32(ik)+100))
	dt = 2
	du = *(*int32)(unsafe.Add(a, uint32(dr<<(uint(dt)%32))+uint32(_consts[66])))
	il = *(*int32)(unsafe.Add(a, uint32(du)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(il<<(uint(dt)%32))+uint32(_consts[67])))
	im = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	F = Fn20718(m, ds, im, d+6768)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if dv != 0 {
		p = d
		C = dv
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if dw == 0 {
		goto p
	}
	io = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, F, io)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = dx
	if dx == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if dy != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn20720(m, ds, F)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if bJ == -1 {
		goto O
	}
	if bJ != 0 {
		p = d
		C = bJ
		goto b
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	iu = *(*int32)(unsafe.Add(a, uint32(f)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	w = *(*int32)(unsafe.Add(a, uint32(iv<<2)+uint32(_consts[67])))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dD != 0 {
		goto P
	}
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ix
	kF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = kH
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if dE != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	dG = Fn20717(m, g, l3, l4&-10246|10241)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if dG != 0 {
		p = d
		C = dG
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if iA != 1 {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(g)+128))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(iB)+56)))
	if dH != 0 {
		goto T
	}
U:
	iD = m.G0
	h = iD - 32
	m.G0 = h
	iE = *(*int32)(unsafe.Add(a, uint32(g)+84))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(iF)+40))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bK
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+364)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	iG = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = iG
	kI = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kI
	if dK == bK {
		cn = f
		co = l3
		cp = d
		cq = D
		cr = E
		cs = N
		ct = w
		goto q
	}
	iH = *(*int32)(unsafe.Add(a, uint32(f)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[67])))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	if dL == 0 {
		cn = f
		co = l3
		cp = d
		cq = D
		cr = E
		cs = N
		ct = w
		goto q
	}
	m.StepsLeft = b - 1
	m.T0[dL].(func(*base.Module, int32, int32, int32))(m, f, h+24, h+28)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if dI == dJ {
		goto V
	}
W:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+12)))
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(iO)+388))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	m.StepsLeft = b - 1
	bL = Fn20770(m, 65536000, iP<<16)
	a = m.M
	b = m.StepsLeft
	if 655 <= bL {
		goto X
	}
	dT = 0
Y:
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = i2
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+364)) = uint16(i3)
	kJ = int64(*(*int32)(unsafe.Add(a, uint32(ak)+12)))
	gP = kJ * base.I64_extend_i32_s(dT)
	*(*int32)(unsafe.Add(a, uint32(i)+376)) = (base.I32_wrap_i64(int64(uint64(gP+gP>>63+32768)>>16)) + 32768) >> 16
	if dI == dJ {
		goto j
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bR = i4
Z:
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i6)+12)))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i8)+388))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	m.StepsLeft = b - 1
	bS = Fn20770(m, 65536000, i9<<16)
	a = m.M
	b = m.StepsLeft
	if 655 <= bS {
		goto aa
	}
	bX = 0
ab:
	jm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = jm
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+364)) = uint16(jn)
	kK = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	gS = kK * base.I64_extend_i32_s(bX)
	d1 = 16
	*(*int32)(unsafe.Add(a, uint32(i)+380)) = (base.I32_wrap_i64(int64(uint64(gS+gS>>63+32768)>>16)) + 32768) >> (uint(d1) % 32)
	aR = dK << (uint(d1) % 32)
	bY = aR - bX - 524288
	bZ = 0
	gT = base.I64_extend_i32_s(aR)
	jo = base.B2i32(aR < bZ)
	if aR < bZ {
		goto ac
	}
	bo = gT
ad:
	if bo == 0 {
		goto ae
	}
	gU = base.I64_extend_i32_s(bY)
	if bY < 0 {
		goto af
	}
	gV = gU
ag:
	kL = base.I64_div_u_s(gV<<16+int64(uint64(bo)>>1), bo)
	b0 = base.I32_wrap_i64(kL)
ah:
	if base.B2i32(bY < 0)^jo != 0 {
		goto ai
	}
	d2 = b0
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+384)) = d2
r:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+376))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+380))
	d3 = 0
	jp = m.G0
	l = jp - 16
	m.G0 = l
	s = iE + 108
	d4 = 1
	if base.B2i32(s == d3)|base.B2i32(uint32(aT+d4) < 3)&base.B2i32(uint32(aS+d4) <= 2) != 0 {
		goto c
	}
	d5 = 2
	d6 = base.I32_div_s(aT, d5)
	d7 = base.I32_div_s(aS, d5)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if jq != 0 {
		goto ak
	}
	if aU == 0 {
		goto c
	}
al:
	aV = 1
am:
	c6 = base.I64_extend_i32_s(d6)
	js = base.B2i32(aT < -1)
	if aT < -1 {
		goto an
	}
	g0 = c6
ao:
	c7 = base.I64_extend_i32_s(d7)
	jt = base.B2i32(aS < -1)
	if aS < -1 {
		goto ap
	}
	g1 = c7
aq:
	ju = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ep = -1
	b3 = aM
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	aW = ep + eq
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ju+b3<<(uint(eq)%32)))))
	if aW == ar {
		goto s
	}
	W = 0
	X = ar
	z = aW
	Y = W
	as = W
	Z = -1
	at = W
	au = W
	av = W
	aw = W
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != Z {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = av
	a2 = au
au:
	if Y == 0 {
		goto av
	}
	if Z < 0 {
		goto aw
	}
	eM = Z
	eN = au
	eO = av
	eP = aw
ax:
	eQ = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g2 = base.I64_extend_i32_s(b6)
	g3 = base.I64_extend_i32_s(at)
	g4 = g2 * g3
	g5 = 63
	g6 = 32768
	g7 = 16
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g8 = base.I64_extend_i32_s(b7)
	g9 = base.I64_extend_i32_s(as)
	ha = g8 * g9
	eR = base.I32_wrap_i64(int64(uint64(g4+g4>>(uint(g5)%64)+g6)>>(uint(g7)%64))) + base.I32_wrap_i64(int64(uint64(ha+ha>>(uint(g5)%64)+g6)>>(uint(g7)%64)))
	if eR < -61439 {
		ch = eQ
		ci = eQ
		goto t
	}
	eS = at + b6
	if aV != 0 {
		goto ay
	}
	G = eS
az:
	eT = as + b7
	aL = base.I64_extend_i32_u(eR + 65536)
	if Y < a2 {
		goto aA
	}
	B = a2
aB:
	c8 = base.I64_extend_i32_s(B)
	hb = aL * c8
	c9 = 63
	da = 32768
	db = 16
	eU = base.I32_wrap_i64(int64(uint64(hb+hb>>(uint(c9)%64)+da) >> (uint(db) % 64)))
	hc = g3 * g8
	hd = g2 * g9
	eV = base.I32_wrap_i64(int64(uint64(hc+hc>>(uint(c9)%64)+da)>>(uint(db)%64))) - base.I32_wrap_i64(int64(uint64(hd+hd>>(uint(c9)%64)+da)>>(uint(db)%64)))
	if aV != 0 {
		goto aC
	}
	q = eV
aD:
	bq = base.I64_extend_i32_s(q)
	he = bq * c7
	if base.I32_wrap_i64(int64(uint64(he+he>>63+32768)>>16)) <= eU {
		goto aE
	}
	a3 = 0
	jE = base.B2i32(q < a3)
	if q < a3 {
		goto aF
	}
	br = base.I64_extend_i32_u(q)
aG:
	if br == 0 {
		goto aH
	}
	hh = base.I64_extend_i32_s(G)
	if G < 0 {
		goto aI
	}
	hi = hh
aJ:
	if B < 0 {
		goto aK
	}
	hj = base.I64_extend_i32_u(B)
aL:
	kN = base.I64_div_u_s(hi*hj+int64(uint64(br)>>1), br)
	b9 = base.I32_wrap_i64(kN)
aM:
	ca = 0
	eY = G>>31 | 1
	if B < ca {
		goto aN
	}
	cb = eY
aO:
	if q < a3 {
		goto aP
	}
	eZ = cb
aQ:
	if eZ < 0 {
		goto aR
	}
	e0 = b9
aS:
	cc = e0
aT:
	if aV != 0 {
		goto aU
	}
	H = 0 - eT
aV:
	hk = bq * c6
	if base.I32_wrap_i64(int64(uint64(hk+hk>>63+32768)>>16)) <= eU {
		goto aW
	}
	a4 = 0
	jG = base.B2i32(q < a4)
	if q < a4 {
		goto aX
	}
	bs = base.I64_extend_i32_u(q)
aY:
	if bs == 0 {
		goto aZ
	}
	hn = base.I64_extend_i32_s(H)
	if H < 0 {
		goto a0
	}
	ho = hn
a1:
	if B < 0 {
		goto a2
	}
	hp = base.I64_extend_i32_u(B)
a3:
	kP = base.I64_div_u_s(ho*hp+int64(uint64(bs)>>1), bs)
	ce = base.I32_wrap_i64(kP)
a4:
	cf = 0
	e3 = H>>31 | 1
	if B < cf {
		goto a5
	}
	cg = e3
a6:
	if q < a4 {
		goto a7
	}
	e4 = cg
a8:
	if e4 < 0 {
		goto a9
	}
	e5 = ce
ba:
	ch = cc
	ci = e5
t:
	if X != z {
		goto bb
	}
bc:
	e6 = b7
	e7 = eM
	e8 = eN
	e9 = eO
	fa = eP
	fb = b6
bd:
	a7 = z
	fc = a2
	fd = e6
	ck = e7
	fe = fb
	ff = e8
	fg = e9
	fh = fa
be:
	if z < ar {
		goto bf
	}
	cl = aW
bg:
	if cl == a7 {
		goto s
	}
	if a7 != ck {
		X = a7
		z = cl
		Y = fc
		as = fd
		Z = ck
		at = fe
		au = ff
		av = fg
		aw = fh
		goto as
	}
s:
	fi = b3 + 1
	if fi != aU {
		ep = ar
		b3 = fi
		goto ar
	}
c:
	m.G0 = l + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+384))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jJ
	aB = h + 8
	fj = 0
	if base.B2i32(s == fj)|base.B2i32(aB == fj) != 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cm == 0 {
		goto k
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if fk == 0 {
		goto k
	}
	kQ = int64(*(*int32)(unsafe.Add(a, uint32(aB)+12)))
	kR = int64(*(*int32)(unsafe.Add(a, uint32(aB)+8)))
	kS = int64(*(*int32)(unsafe.Add(a, uint32(aB)+4)))
	kT = int64(*(*int32)(unsafe.Add(a, uint32(aB))))
	aC = cm
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = aC + 4
	hq = int64(*(*int32)(unsafe.Add(a, uint32(fl))))
	hr = kQ * hq
	bt = 63
	bu = 32768
	bv = 16
	hs = int64(*(*int32)(unsafe.Add(a, uint32(aC))))
	ht = kR * hs
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.I32_wrap_i64(int64(uint64(hr+hr>>(uint(bt)%64)+bu)>>(uint(bv)%64))) + base.I32_wrap_i64(int64(uint64(ht+ht>>(uint(bt)%64)+bu)>>(uint(bv)%64)))
	hu = hq * kS
	hv = hs * kT
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.I32_wrap_i64(int64(uint64(hu+hu>>(uint(bt)%64)+bu)>>(uint(bv)%64))) + base.I32_wrap_i64(int64(uint64(hv+hv>>(uint(bt)%64)+bu)>>(uint(bv)%64)))
	fm = aC + 8
	if uint32(fm) < uint32(cm+fk<<3) {
		aC = fm
		goto bh
	}
k:
	cn = f
	co = l3
	cp = d
	cq = D
	cr = E
	cs = N
	ct = w
q:
	m.G0 = h + 32
	t = cn
	af = co
	c = cp
	e = cq
	u = cr
	I = cs
	a8 = ct
i:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fn)
	if fn == 0 {
		goto l
	}
	kU = *(*int64)(unsafe.Add(a, uint32(u)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(u)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(u)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = kY
	fo = 6
	fp = c + 6768
	if fp == 0 {
		cy = fo
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	hw = base.I64_extend_i32_s(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	hx = base.I64_extend_i32_s(ba)
	hy = hw * hx
	hz = 63
	hA = 32768
	hB = 16
	fq = base.I32_wrap_i64(int64(uint64(hy+hy>>(uint(hz)%64)+hA) >> (uint(hB) % 64)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	hC = base.I64_extend_i32_s(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	hD = base.I64_extend_i32_s(bc)
	hE = hC * hD
	fr = base.I32_wrap_i64(int64(uint64(hE+hE>>(uint(hz)%64)+hA) >> (uint(hB) % 64)))
	if fq == fr {
		cy = fo
		goto u
	}
	cu = 0
	cv = fq - fr
	hF = base.I64_extend_i32_s(cv)
	bd = base.B2i32(cv < cu)
	if cv < cu {
		goto bi
	}
	ai = hF
bj:
	bw = int64(uint64(ai) >> 1)
	jK = base.B2i32(bb < 0)
	if bb < 0 {
		goto bk
	}
	hG = base.I64_extend_i32_u(bb)
bl:
	kZ = base.I64_div_u_s(bw+hG<<16, ai)
	fs = base.I32_wrap_i64(kZ)
	if bd^jK != 0 {
		goto bm
	}
	ft = 0 - fs
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = ft
	jL = base.B2i32(bc < 0)
	if bc < 0 {
		goto bo
	}
	hH = base.I64_extend_i32_u(bc)
bp:
	k0 = base.I64_div_u_s(bw+hH<<16, ai)
	fu = base.I32_wrap_i64(k0)
	if bd^jL != 0 {
		goto bq
	}
	fv = 0 - fu
br:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = fv
	cw = 0
	jM = base.B2i32(ba < cw)
	if ba < cw {
		goto bs
	}
	hI = base.I64_extend_i32_u(ba)
bt:
	k1 = base.I64_div_u_s(bw+hI<<16, ai)
	fw = base.I32_wrap_i64(k1)
	if bd^jM != 0 {
		goto bu
	}
	fx = fw
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = fx
	cx = 0
	jN = base.B2i32(a9 < cx)
	if a9 < cx {
		goto bw
	}
	hJ = base.I64_extend_i32_u(a9)
bx:
	k2 = base.I64_div_u_s(bw+hJ<<16, ai)
	fy = base.I32_wrap_i64(k2)
	if bd^jN != 0 {
		goto by
	}
	fz = fy
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = fz
	cy = cu
u:
	if cy != 0 {
		goto l
	}
	aD = c + 36
	cz = 0
	if base.B2i32(aD == cz)|base.B2i32(fp == cz) == cz {
		goto bA
	}
l:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if jO != 1869968492 {
		cJ = 7
		goto v
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if jP != 0 {
		goto bB
	}
bC:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fS
	k7 = int64(*(*int32)(unsafe.Add(a, uint32(c)+68)))
	k8 = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	hQ = k7 * k8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fR + base.I32_wrap_i64(int64(uint64(hQ+hQ>>63+32768)>>16))
	cB = 0
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	if j0 == cB {
		cJ = cB
		goto v
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if fT != 0 {
		goto bD
	}
bE:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if j2 != 1 {
		goto bF
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f9 = 32
	ga = -64
	gb = (f8 + f9) & ga
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gb
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = gb - f8
	gc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gd = (gc + f9) & ga
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gd
	cI = gd - gc
w:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cI
	cJ = cB
v:
	k9 = int64(*(*int32)(unsafe.Add(a, uint32(t)+8)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	hR = k9 * base.I64_extend_i32_s(j6-j7)
	hS = 63
	hT = 32768
	hU = 16
	la = int64(uint64(hR+hR>>(uint(hS)%64)+hT) >> (uint(hU) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint32(la)
	lb = int64(*(*int32)(unsafe.Add(a, uint32(t)+12)))
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hV = lb * base.I64_extend_i32_s(j8-j9)
	lc = int64(uint64(hV+hV>>(uint(hS)%64)+hT) >> (uint(hU) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint32(lc)
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ka != 0 {
		goto bG
	}
bH:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if gp != 0 {
		goto bI
	}
bJ:
	cO = I + 20
	ag = 0
	if base.B2i32(cO == ag)|base.B2i32(c+6768 == ag) == ag {
		goto bK
	}
bL:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	ah = -64
	c2 = kl & ah
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c2
	km = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	gI = 63
	c3 = (km + gI) & ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c3
	kn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c3 - kn&ah
	ko = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = (ko+gI)&ah - c2
	kp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = (kp + c2) & ah
	kq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = (kq + c3) & ah
	kr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if kr == 1 {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+8)))
	if kt&4 == 0 {
		goto bM
	}
x:
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = 0
	ll = int64(*(*int32)(unsafe.Add(a, uint32(t)+8)))
	lm = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	h8 = ll * lm
	c4 = base.I32_wrap_i64(int64(uint64(h8+h8>>63+32768) >> 16))
y:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 1869968492
	gL = 32
	gM = -64
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = (c4 + gL) & gM
	ln = int64(*(*int32)(unsafe.Add(a, uint32(t)+12)))
	lo = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	h9 = ln * lo
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = (base.I32_wrap_i64(int64(uint64(h9+h9>>63+32768)>>16)) + gL) & gM
	p = c
	C = cJ
b:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	m.StepsLeft = b - 1
	Fn20894(m, p - -64)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.G0 = p + 6816
	m.StepsLeft = b
	return C
G:
	bG = int32(uint32(l4)>>16) & 15
	goto I
J:
	m.StepsLeft = b - 1
	dj = Fn20905(m, g, d|4, l0)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if dj != 0 {
		p = d
		C = dj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = 13594
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = dk
	v = dk
	goto K
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(dq))) = F
	f = F
	goto h
M:
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto N
O:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = dz
	is = *(*int32)(unsafe.Add(a, uint32(v)+8))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(is+dm))))
	dA = it & 8191
	dB = dl + dA<<2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == dz {
		dq = dB
		dr = dA
		goto L
	}
	f = dC
	goto h
P:
	m.StepsLeft = b - 1
	m.T0[dD].(func(*base.Module, int32, int32))(m, f, d+6788)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, d - -64, f)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if dF != 0 {
		p = d
		C = dF
		goto b
	}
	goto S
T:
	if 0 <= dH {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if iC != 0 {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	goto U
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bQ <= 0 {
		goto r
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if bQ == i5 {
		goto r
	}
	bR = bQ
	goto Z
V:
	if aO <= 0 {
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if aO == iL {
		goto j
	}
	goto W
X:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dM = 262144
	dN = iN << 16
	if dN <= dM {
		goto bN
	}
	j = dN
bO:
	if aO <= 0 {
		goto bP
	}
	gN = base.I64_extend_i32_s(aO<<16) * base.I64_extend_i32_u(bL)
	O = base.I32_wrap_i64(int64(uint64(gN>>63+gN+32768) >> 16))
bQ:
	if 15 <= base.I32_clz(j)^31-base.I32_clz(O) {
		goto bR
	}
	gO = base.I64_extend_i32_s(O) * base.I64_extend_i32_u(j)
	al = base.I32_wrap_i64(int64(uint64(gO>>63+gO+32768) >> 16))
bS:
	dO = bM << 16
	if al < dO {
		goto bT
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+44))
	P = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+36))
	am = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dQ = am << 16
	if al < dQ {
		goto bU
	}
	dR = P << 16
	if dR <= al {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	iU = Fn20770(m, dQ, j)
	a = m.M
	b = m.StepsLeft
	if P == am {
		goto bX
	}
	m.StepsLeft = b - 1
	iV = Fn20752(m, O-iU, bO-bP, P-am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iW = Fn20770(m, bP<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iV + iW
e:
	m.StepsLeft = b - 1
	i1 = Fn20770(m, an, bL)
	a = m.M
	b = m.StepsLeft
	dT = i1
	goto Y
bN:
	j = dM
	goto bO
bP:
	O = 4915200
	goto bQ
bR:
	al = aP << 16
	goto bS
bT:
	m.StepsLeft = b - 1
	iQ = Fn20770(m, bN<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iQ
	goto e
z:
	m.StepsLeft = b - 1
	i0 = Fn20770(m, dP<<16, j)
	a = m.M
	b = m.StepsLeft
	an = i0
	goto e
A:
	m.StepsLeft = b - 1
	iX = Fn20770(m, dS, j)
	a = m.M
	b = m.StepsLeft
	if P == aP {
		goto z
	}
	m.StepsLeft = b - 1
	iY = Fn20752(m, O-iX, dP-bO, aP-P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iZ = Fn20770(m, bO<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iY + iZ
	goto e
bV:
	if aP<<16 <= al {
		goto z
	}
	dS = dR
	goto A
bU:
	m.StepsLeft = b - 1
	iR = Fn20770(m, dO, j)
	a = m.M
	b = m.StepsLeft
	if am == bM {
		goto bW
	}
	m.StepsLeft = b - 1
	iS = Fn20752(m, O-iR, bP-bN, am-bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iT = Fn20770(m, bN<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iS + iT
	goto e
bX:
	dS = P << 16
	goto A
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dU = 262144
	dV = i7 << 16
	if dV <= dU {
		goto bY
	}
	k = dV
bZ:
	if bR <= 0 {
		goto b0
	}
	gQ = base.I64_extend_i32_s(bR<<16) * base.I64_extend_i32_u(bS)
	Q = base.I32_wrap_i64(int64(uint64(gQ>>63+gQ+32768) >> 16))
b1:
	if 15 <= base.I32_clz(k)^31-base.I32_clz(Q) {
		goto b2
	}
	gR = base.I64_extend_i32_s(Q) * base.I64_extend_i32_u(k)
	ao = base.I32_wrap_i64(int64(uint64(gR>>63+gR+32768) >> 16))
b3:
	dW = bT << 16
	if ao < dW {
		goto b4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	R = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dY = ap << 16
	if ao < dY {
		goto b5
	}
	dZ = R << 16
	if dZ <= ao {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	je = Fn20770(m, dY, k)
	a = m.M
	b = m.StepsLeft
	if R == ap {
		goto b8
	}
	m.StepsLeft = b - 1
	jf = Fn20752(m, Q-je, bV-bW, R-ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jg = Fn20770(m, bW<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jf + jg
f:
	m.StepsLeft = b - 1
	jl = Fn20770(m, aq, bS)
	a = m.M
	b = m.StepsLeft
	bX = jl
	goto ab
bY:
	k = dU
	goto bZ
b0:
	Q = 4915200
	goto b1
b2:
	ao = aQ << 16
	goto b3
b4:
	m.StepsLeft = b - 1
	ja = Fn20770(m, bU<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = ja
	goto f
B:
	m.StepsLeft = b - 1
	jk = Fn20770(m, dX<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jk
	goto f
C:
	m.StepsLeft = b - 1
	jh = Fn20770(m, d0, k)
	a = m.M
	b = m.StepsLeft
	if R == aQ {
		goto B
	}
	m.StepsLeft = b - 1
	ji = Fn20752(m, Q-jh, dX-bV, aQ-R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jj = Fn20770(m, bV<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = ji + jj
	goto f
b6:
	if aQ<<16 <= ao {
		goto B
	}
	d0 = dZ
	goto C
b5:
	m.StepsLeft = b - 1
	jb = Fn20770(m, dW, k)
	a = m.M
	b = m.StepsLeft
	if ap == bT {
		goto b7
	}
	m.StepsLeft = b - 1
	jc = Fn20752(m, Q-jb, bW-bU, ap-bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn20770(m, bU<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jc + jd
	goto f
b8:
	d0 = R << 16
	goto C
ac:
	bo = 0 - gT
	goto ad
ae:
	b0 = 2147483647
	goto ah
af:
	gV = 0 - gU
	goto ag
ai:
	d2 = bZ - b0
	goto aj
ak:
	if aU == 0 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = d3
	T = -1
	bp = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(jr+b1<<1))))
	if U <= T {
		aK = bp
		goto D
	}
	d8 = S + U<<3
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if (U-T)&1 == 0 {
		goto ca
	}
	eb = T + 1
	ec = S + eb<<3
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)))
	ef = ee
	eg = ed
	b2 = eb
	c5 = (base.I64_extend_i32_s(ed)-base.I64_extend_i32_s(ea))*(base.I64_extend_i32_s(ee)+base.I64_extend_i32_s(d9)) + bp
cb:
	if T == U-1 {
		aK = c5
		goto D
	}
	V = S + 12 + b2<<3
	eh = ef
	ei = eg
	ej = U - b2
	gW = c5
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 4
	gX = int64(*(*int32)(unsafe.Add(a, uint32(V-ek))))
	el = *(*int32)(unsafe.Add(a, uint32(V+ek)))
	em = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gY = int64(*(*int32)(unsafe.Add(a, uint32(V))))
	gZ = (gX+base.I64_extend_i32_s(el))*(base.I64_extend_i32_s(em)-gY) + ((base.I64_extend_i32_s(eh)+gX)*(gY-base.I64_extend_i32_s(ei)) + gW)
	en = ej - 2
	if en != 0 {
		V = V + 16
		eh = el
		ei = em
		ej = en
		gW = gZ
		goto cc
	}
	aK = gZ
D:
	eo = b1 + 1
	if eo != aU {
		b1 = eo
		T = U
		bp = aK
		goto b9
	}
	if 0 < aK {
		aV = 0
		goto am
	}
	if base.B2i32(aK == 0) == 0 {
		goto al
	}
	goto c
ca:
	ef = d9
	eg = ea
	b2 = T
	c5 = bp
	goto cb
an:
	g0 = 0 - c6
	goto ao
ap:
	g1 = 0 - c7
	goto aq
at:
	er = 3
	es = S + z<<(uint(er)%32)
	jv = *(*int32)(unsafe.Add(a, uint32(es)))
	et = S + X<<(uint(er)%32)
	jw = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jv - jw
	jx = *(*int32)(unsafe.Add(a, uint32(es)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(et)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = jx - jy
	aa = l + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eu = ab >> 31
	ac = ab ^ eu - eu
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax == 0 {
		goto cd
	}
	ew = ax >> 31
	ad = ax ^ ew - ew
	if ab == 0 {
		goto ce
	}
	ey = 1
	if uint32(ac) < uint32(ad) {
		goto cf
	}
	aX = ac + int32(uint32(ad)>>(uint(ey)%32))
cg:
	ez = base.I32_clz(aX)
	if uint32(aX) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(ez)%32))) {
		goto ch
	}
	eA = -16
ci:
	A = eA + ez
	if 0 < A {
		goto cj
	}
	b4 = 0 - A
	eD = int32(uint32(aX) >> (uint(b4) % 32))
	a0 = int32(uint32(ac) >> (uint(b4) % 32))
	a1 = int32(uint32(ad) >> (uint(b4) % 32))
ck:
	ay = 65536 - eD
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 16
	az = ay*a1>>(uint(b5)%32) + a1
	aA = ay*a0>>(uint(b5)%32) + a0
	jz = base.I32_div_s(az*az+aA*aA, int32(-512))
	eE = jz * ((ay + 65536) >> 8)
	if 65535 < eE {
		ay = int32(uint32(eE)>>(uint(b5)%32)) + ay
		goto cl
	}
	eF = 0
	if ab < eF {
		goto cm
	}
	eG = aA
cn:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = eG
	eH = 0
	if ax < eH {
		goto co
	}
	eI = az
cp:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eI
	eJ = 65536
	jA = base.I32_div_s(a1*az+a0*aA, eJ)
	eK = jA + eJ
	if 0 < A {
		goto cq
	}
	ae = eK << (uint(0-A) % 32)
g:
	if ae != 0 {
		a2 = ae
		goto au
	}
	a7 = X
	fc = Y
	fd = as
	ck = Z
	fe = at
	ff = au
	fg = av
	fh = aw
	goto be
cd:
	if ab == 0 {
		goto cr
	}
	if ab < 0 {
		goto cs
	}
	ev = 65536
ct:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ev
	ae = ac
	goto g
cr:
	ae = 0
	goto g
cs:
	ev = -65536
	goto ct
ce:
	if ax < 0 {
		goto cu
	}
	ex = 65536
cv:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	ae = ad
	goto g
cu:
	ex = -65536
	goto cv
cf:
	aX = int32(uint32(ac)>>(uint(ey)%32)) + ad
	goto cg
ch:
	eA = -15
	goto ci
cj:
	aY = ad << (uint(A) % 32)
	aZ = ac << (uint(A) % 32)
	eB = 1
	if uint32(aZ) < uint32(aY) {
		goto cw
	}
	eC = int32(int64(int32(uint32(aY)>>(uint(eB)%32))) + int64(aZ))
cx:
	eD = eC
	a0 = aZ
	a1 = aY
	goto ck
cw:
	eC = int32(int64(aY) + int64(int32(uint32(aZ)>>(uint(eB)%32))))
	goto cx
cm:
	eG = eF - aA
	goto cn
co:
	eI = eH - az
	goto cp
cq:
	eL = 1
	ae = int32(uint32(int32(int64(eK)+int64(eL<<(uint(A-eL)%32)))) >> (uint(A) % 32))
	goto g
av:
	jB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e6 = jB
	e7 = Z
	e8 = au
	e9 = av
	fa = aw
	fb = jC
	goto bd
aw:
	eM = X
	eN = Y
	eO = as
	eP = at
	goto ax
ay:
	G = 0 - eS
	goto az
aA:
	B = Y
	goto aB
aC:
	q = 0 - eV
	goto aD
aE:
	b8 = 0
	hf = base.I64_extend_i32_s(G)
	jD = base.B2i32(G < b8)
	if G < b8 {
		goto cy
	}
	hg = hf
cz:
	kM = base.I64_div_u_s(hg*g1+int64(uint64(aL)>>1), aL)
	eW = base.I32_wrap_i64(kM)
	if jD^jt != 0 {
		goto cA
	}
	eX = eW
cB:
	cc = eX
	goto aT
cy:
	hg = 0 - hf
	goto cz
cA:
	eX = b8 - eW
	goto cB
aF:
	br = 0 - bq
	goto aG
aH:
	b9 = 2147483647
	goto aM
aI:
	hi = 0 - hh
	goto aJ
aK:
	hj = 0 - c8
	goto aL
aN:
	cb = ca - eY
	goto aO
aP:
	eZ = ca - cb
	goto aQ
aR:
	e0 = a3 - b9
	goto aS
aU:
	H = eT
	goto aV
aW:
	cd = 0
	hl = base.I64_extend_i32_s(H)
	jF = base.B2i32(H < cd)
	if H < cd {
		goto cC
	}
	hm = hl
cD:
	kO = base.I64_div_u_s(hm*g0+int64(uint64(aL)>>1), aL)
	e1 = base.I32_wrap_i64(kO)
	if jF^js != 0 {
		goto cE
	}
	e2 = e1
cF:
	ch = cc
	ci = e2
	goto t
cC:
	hm = 0 - hl
	goto cD
cE:
	e2 = cd - e1
	goto cF
aX:
	bs = 0 - bq
	goto aY
aZ:
	ce = 2147483647
	goto a4
a0:
	ho = 0 - hn
	goto a1
a2:
	hp = 0 - c8
	goto a3
a5:
	cg = cf - e3
	goto a6
a7:
	e4 = cf - cg
	goto a8
a9:
	e5 = a4 - ce
	goto ba
bb:
	a5 = X
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = S + a5<<3
	jH = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + d7 + jH
	jI = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ci + d6 + jI
	if a5 < ar {
		goto cH
	}
	cj = aW
cI:
	if cj != z {
		a5 = cj
		goto cG
	}
	goto bc
cH:
	cj = a5 + 1
	goto cI
bf:
	cl = z + 1
	goto bg
bi:
	ai = 0 - hF
	goto bj
bk:
	hG = 0 - hC
	goto bl
bm:
	ft = fs
	goto bn
bo:
	hH = 0 - hD
	goto bp
bq:
	fv = fu
	goto br
bs:
	hI = 0 - hx
	goto bt
bu:
	fx = cw - fw
	goto bv
bw:
	hJ = 0 - hw
	goto bx
by:
	fz = cx - fy
	goto bz
bA:
	hK = int64(*(*int32)(unsafe.Add(a, uint32(aD)+4)))
	k3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	hL = hK * k3
	bx = 63
	by = 32768
	bz = 16
	hM = int64(*(*int32)(unsafe.Add(a, uint32(aD))))
	k4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	hN = hM * k4
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = base.I32_wrap_i64(int64(uint64(hL+hL>>(uint(bx)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(hN+hN>>(uint(bx)%64)+by)>>(uint(bz)%64)))
	k5 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	hO = hK * k5
	k6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	hP = hM * k6
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(int64(uint64(hO+hO>>(uint(bx)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(hP+hP>>(uint(bx)%64)+by)>>(uint(bz)%64)))
	goto l
bB:
	cA = e + 108
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cA == 0 {
		goto m
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(cA)+2)))
	if be == 0 {
		goto m
	}
	fA = be & 3
	fB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if 4 <= uint32(be) {
		goto cJ
	}
	fN = fB
cK:
	aG = fN
	fO = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = jY + aE
	fP = aG + 4
	jZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = jZ + aF
	fQ = fO + 1
	if fQ&65535 != fA {
		aG = aG + 8
		fO = fQ
		goto cL
	}
m:
	goto bC
cJ:
	n = fB
	fC = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jQ + aE
	fD = 4
	fE = n + fD
	jR = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = jR + aF
	fF = n + 8
	jS = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = jS + aE
	fG = n + 12
	jT = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = jT + aF
	fH = n + 16
	jU = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = jU + aE
	fI = n + 20
	jV = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = jV + aF
	fJ = n + 24
	jW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jW + aE
	fK = n + 28
	jX = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = jX + aF
	fL = n + 32
	fM = fC + fD
	if fM&65535 != be&65532 {
		n = fL
		fC = fM
		goto cM
	}
	if fA == 0 {
		goto m
	}
	fN = fL
	goto cK
bD:
	m.StepsLeft = b - 1
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32, int32) int32)(m, af, c - -64, I+20, t)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if fU != 0 {
		p = c
		C = fU
		goto b
	}
	goto bE
E:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gf = 32
	gg = -64
	gh = (ge + gf) & gg
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gh
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = gh - ge
	gi = (cH + gf) & gg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gi
	cI = gi - cH
	goto w
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(fV) <= 1 {
		goto cN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2812)))
	if j4&4 != 0 {
		cH = fW
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fY = fX - cD
	if cD < 24 {
		goto cO
	}
	cE = fY
cP:
	bf = (cE + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	fZ = cC + fV*44
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ-36)))
	j5 = *(*int32)(unsafe.Add(a, uint32(fZ-40)))
	cF = fW - j5
	f1 = f0 + cF
	if cF < 24 {
		goto cQ
	}
	cG = f1
cR:
	bg = (cG + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bg
	f2 = 0
	if base.B2i32(bf < fX)|base.B2i32(cD <= f2) == f2 {
		goto cS
	}
	f4 = bf
cT:
	f5 = 0
	if base.B2i32(cF <= f5)|base.B2i32(f0 < bg) == f5 {
		goto cU
	}
	f7 = bg
cV:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = f4 - cE
	cI = f7 - cG
	goto w
cN:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cH = j3
	goto E
cO:
	cE = fY - 8
	goto cP
cQ:
	cG = f1 + 8
	goto cR
cS:
	f3 = bf + -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f3
	f4 = f3
	goto cT
cU:
	f6 = bg - -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f6
	f7 = f6
	goto cV
bG:
	gj = 20
	cK = I + gj
	r = c + gj
	gk = 0
	if base.B2i32(cK == gk)|base.B2i32(r == gk) != 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto n
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+2)))
	if gl == 0 {
		goto n
	}
	ld = int64(*(*int32)(unsafe.Add(a, uint32(r)+12)))
	le = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	lf = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	lg = int64(*(*int32)(unsafe.Add(a, uint32(r))))
	aH = cL
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = aH + 4
	hW = int64(*(*int32)(unsafe.Add(a, uint32(gm))))
	hX = ld * hW
	bA = 63
	bB = 32768
	bC = 16
	hY = int64(*(*int32)(unsafe.Add(a, uint32(aH))))
	hZ = le * hY
	*(*int32)(unsafe.Add(a, uint32(gm))) = base.I32_wrap_i64(int64(uint64(hX+hX>>(uint(bA)%64)+bB)>>(uint(bC)%64))) + base.I32_wrap_i64(int64(uint64(hZ+hZ>>(uint(bA)%64)+bB)>>(uint(bC)%64)))
	h0 = hW * lf
	h1 = hY * lg
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.I32_wrap_i64(int64(uint64(h0+h0>>(uint(bA)%64)+bB)>>(uint(bC)%64))) + base.I32_wrap_i64(int64(uint64(h1+h1>>(uint(bA)%64)+bB)>>(uint(bC)%64)))
	gn = aH + 8
	if uint32(gn) < uint32(cL+gl<<3) {
		aH = gn
		goto cW
	}
n:
	cM = 0
	if base.B2i32(c+6760 == cM)|base.B2i32(r == cM) == cM {
		goto cX
	}
cY:
	goto bH
cX:
	h2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	lh = int64(*(*int32)(unsafe.Add(a, uint32(r)+12)))
	h3 = h2 * lh
	bD = 63
	bE = 32768
	bF = 16
	h4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	li = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	h5 = h4 * li
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = base.I32_wrap_i64(int64(uint64(h3+h3>>(uint(bD)%64)+bE)>>(uint(bF)%64))) + base.I32_wrap_i64(int64(uint64(h5+h5>>(uint(bD)%64)+bE)>>(uint(bF)%64)))
	lj = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	h6 = h2 * lj
	lk = int64(*(*int32)(unsafe.Add(a, uint32(r))))
	h7 = h4 * lk
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = base.I32_wrap_i64(int64(uint64(h6+h6>>(uint(bD)%64)+bE)>>(uint(bF)%64))) + base.I32_wrap_i64(int64(uint64(h7+h7>>(uint(bD)%64)+bE)>>(uint(bF)%64)))
	goto cY
bI:
	cN = I + 20
	J = 0
	aI = J - gp
	if cN == J {
		goto o
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+2)))
	if bh == 0 {
		goto o
	}
	gq = bh & 3
	gr = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if 4 <= uint32(bh) {
		goto cZ
	}
	gD = gr
c0:
	aJ = gD
	gE = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kj + aI
	gF = aJ + 4
	kk = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = kk + J
	gG = gE + 1
	if gG&65535 != gq {
		aJ = aJ + 8
		gE = gG
		goto c1
	}
o:
	goto bJ
cZ:
	o = gr
	gs = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = kb + aI
	gt = 4
	gu = o + gt
	kc = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = kc + J
	gv = o + 8
	kd = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = kd + aI
	gw = o + 12
	ke = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ke + J
	gx = o + 16
	kf = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = kf + aI
	gy = o + 20
	kg = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kg + J
	gz = o + 24
	kh = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = kh + aI
	gA = o + 28
	ki = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = ki + J
	gB = o + 32
	gC = gs + gt
	if gC&65535 != bh&65532 {
		o = gB
		gs = gC
		goto c2
	}
	if gq == 0 {
		goto o
	}
	gD = gB
	goto c0
bK:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+2)))
	if cP == 0 {
		goto c3
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cP == 1 {
		goto c4
	}
	bl = bi + 8
	cQ = bj
	cR = bj
	cS = bk
	cT = bk
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if cQ < bm {
		goto c6
	}
	cU = cQ
c7:
	if bm < cR {
		goto c8
	}
	cV = cR
c9:
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cT < bn {
		goto da
	}
	cW = cT
db:
	if bn < cS {
		goto dc
	}
	cX = cS
dd:
	gH = bl + 8
	if uint32(gH) < uint32(bi+cP<<3) {
		bl = gH
		cQ = cU
		cR = cV
		cS = cX
		cT = cW
		goto c5
	}
	cY = cU
	cZ = cV
	c0 = cX
	c1 = cW
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = cZ
	goto bL
c3:
	cY = 0
	cZ = ag
	c0 = ag
	c1 = ag
	goto F
c4:
	cY = bj
	cZ = bj
	c0 = bk
	c1 = bk
	goto F
c6:
	cU = bm
	goto c7
c8:
	cV = bm
	goto c9
da:
	cW = bn
	goto db
dc:
	cX = bn
	goto dd
d:
	gK = 0
	ky = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ky == gK {
		c4 = gK
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c4 = kz - kA
	goto y
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if uint32(ku) <= uint32(af) {
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	kw = int32(*(*int16)(unsafe.Add(a, uint32(kv+af<<1))))
	if 0 <= kw {
		goto d
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	if kx == 0 {
		goto d
	}
	goto x
	goto x
}
func Fn20915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, eH, c, l, aK, eI, f, eJ, b4, eK, eL, aL, V, eM, eN, b5 int32
	var eO, y, t, o, b6, W, X, Y, eP, b7, u, I, Z, b8, aa, eQ int32
	var eR, eS, eT, b9, eU, ca, ab, cb, cc, eV, eW, ac, J, K, cd, eX int32
	var z, eY, ce, g, ad, eZ, e0, e1, aM, cf, e2, e3, aN, e4, ae, e5 int32
	var e6, cg, e7, ch, e8, e9, fa, ci, af, fb, fc, fd, fe, L, d, aO int32
	var ff, fg, fh, fi, cj, fj, ck, fk, cl, fl, aP, fm, cm, cn, fn, fo int32
	var fp, co, fq, cp, fr, cq, fs, ft, cr, ag, fu, cs, ct, cu, i, fv int32
	var r, fw, cv, fx, cw, fy, aQ, fz, cx, fA, fB, fC, fD, cy, n, fE int32
	var aR, v, N, fF, cz, fG, cA, cB, fH, cC, fI, cD, cE, fJ, fK, A int32
	var w, fL, cF, fM, cG, fN, cH, fO, cI, fP, aS, aT, j, fQ, fR, cJ int32
	var fS, cK, fT, cL, fU, ah, aU, cM, fV, cN, ai, aV, aW, aj, ak, al int32
	var am, cO, an, aX, aY, x, ao, ap, aq, cP, aZ, a0, cQ, a1, a2, a3 int32
	var cR, cS, cT, cU, a4, a5, p, a6, ar, q, a7, a8, a9, O, P, ba int32
	var B, fW, cV, cW, cX, bb, Q, fX, fY, cY, fZ, f0, cZ, f1, f2, c0 int32
	var f3, f4, bc, c1, as, c2, f5, f6, c3, c4, C, f7, f8, bd, D, f9 int32
	var ga, be, E, gb, gc, R, c5, c6, bf, S, gd, ge, c7, gf, gg, c8 int32
	var gh, gi, c9, gj, gk, bg, da, at, db, gl, gm, dc, dd, de, gn, bh int32
	var df, gp, e, gq, dg, dh, gr, di, bi, dj, dk, dl, dm, gs, dn, bj int32
	var do, bk, dp, dq, bl, dr, gt, gu, ds, gv, dt, du, dv, gw, dw, gx int32
	var bm, dx, gy, bn, dy, bo, bp, dz, bq, dA, dB, gz, au, dC, gA, br int32
	var dD, dE, dF, gB, dG, T, dH, dI, dJ, F, dK, gC, dL, av, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, aw, bs, dV, bt, bu, dW, dX, dY, bv int32
	var G, bw, ax, ay, gD, bx, by, dZ, bz, d0, d1, az, d2, gE, gF, d3 int32
	var d4, d5, gG, bA, gH, d6, d7, aA, bB, d8, H, aB, aC, aD, d9, gI int32
	var ea, eb, ec, U, ed, ee, aE, gJ, bC, gK, gL, gM, gN, ef, eg, gO int32
	var gP, eh, gQ, s, gR, ei, gS, gT, gU, bD, bE, ej, bF, bG, bH, aF int32
	var ek, bI, bJ, bK, el, bL, bM, bN, aG, em, bO, bP, en, gV, gW, bQ int32
	var eo, bR, bS, bT, aH, ep, bU, bV, eq, bW, er, bX, bY, bZ, aI, es int32
	var b0, b1, et, eu, gX, gY, gZ, g0, ev, g1, g2, h int32
	var b2, ew, ex, g3, b3, ey, ez, eA, eB, g4, eC, aJ, eD, eE, eF, eG int64
	var g5 int64
	_ = gD
	k = 0
	eH = m.G0
	c = eH - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	m.StepsLeft = b - 1
	aK = Fn20793(m, l0, k)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK
	if aK != 0 {
		h = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	f = Fn20718(m, l, 48, c+24)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b4 == 0 {
		goto P
	}
	if f == 0 {
		L = b4
		d = k
		goto Q
	}
	af = k
l:
	fb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn20720(m, l, fb)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	m.StepsLeft = b - 1
	Fn20720(m, l, f)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = fe
	d = af
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	if L&255 != 176 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn20918(m, l1)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	h = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
P:
	eK = 32767
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(f))) = 20480
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13619
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	V = Fn20765(m, aL, 1024, c+28)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eN != 0 {
		z = V
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn20799(m, l0, V, 1024)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if b5 == 0 {
		z = V
		goto c
	}
	y = 1024
	t = b5
	o = V
	b6 = 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	X = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(W) {
		u = W
		goto w
	}
	Y = W
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(Y+o))))
	if 31 < eP {
		u = Y
		goto w
	}
	b7 = Y + 1
	if t != b7 {
		Y = b7
		goto U
	}
	u = t
w:
	I = u + o
	Z = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(Z+u+1) {
		goto W
	}
	b8 = 1
	aa = Z + b8
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(Z+I+b8))))
	if 31 < eQ {
		Z = aa
		goto V
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+I))) = uint8(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if eS != 35 {
		goto X
	}
Y:
	ca = 1
	W = aa + u + ca
	X = X + ca
	goto T
c:
	m.StepsLeft = b - 1
	Fn20720(m, aL, z)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ce == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn20917(m, g)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	Fn20720(m, l, e9)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ci
	af = ci
	goto l
ab:
	z = K
	goto c
W:
	if u == 0 {
		goto ac
	}
	ab = t - u
	if ab == 0 {
		ac = y
		J = ab
		K = o
		goto x
	}
	base.MemoryCopy(m, o, I, ab)
	ac = y
	J = ab
	K = o
x:
	m.StepsLeft = b - 1
	cd = Fn20799(m, l0, J+K, ac-J)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if cd != 0 {
		y = ac
		t = cd + J
		o = K
		b6 = X
		goto S
	}
	goto ab
X:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	b9 = m.T0[eT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, aa, X, f, c+8)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b9
	if b9 != 0 {
		z = o
		goto c
	}
	goto Y
ad:
	cb = y << 2
	m.StepsLeft = b - 1
	cc = Fn20776(m, aL, 1, y, cb, o, c+28)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eW != 0 {
		z = cc
		goto c
	}
	ac = cb
	J = t
	K = cc
	goto x
ac:
	if uint32(y) < 65536 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	z = o
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	af = 0
	goto l
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto af
	}
	if ad&1 == 0 {
		goto ae
	}
ag:
	if ad&32 != 0 {
		goto ah
	}
	ch = 185
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ch
	goto aa
af:
	if ad&4096 == 0 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if eZ|e0 == 0 {
		goto m
	}
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	cf = e1 - aM
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cf != e2 {
		goto aj
	}
ak:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if e3 != aM&65535 {
		goto al
	}
am:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+18)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if aN != e4 {
		goto an
	}
ao:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if ae != e5 {
		goto ap
	}
aq:
	cg = base.I32_extend16_s(ae) + base.I32_extend16_s(aN)
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if cg == e7 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cg)
m:
	if ad&1 != 0 {
		goto ag
	}
	af = g
	goto l
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cf)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aM)
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(aN)
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ae)
	e6 = 0 - ae
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(e6)
	goto aq
ah:
	ch = 186
	goto ai
n:
	m.StepsLeft = b - 1
	B = Fn20765(m, fu, a6, c+8)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = B
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cV != 0 {
		h = cV
		goto b
	}
	if ar != 0 {
		goto ar
	}
	C = B
as:
	if a8 == 0 {
		goto at
	}
	D = C
au:
	if a5 == 0 {
		goto av
	}
	E = D
aw:
	if ba != 0 {
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if gb != E {
		goto ay
	}
	R = E
az:
	if q != 0 {
		goto aA
	}
aB:
	if q == 0 {
		goto y
	}
	c5 = q & 3
	c6 = 0
	if 4 <= uint32(q) {
		goto aC
	}
	da = c6
aD:
	at = R + da
	db = c5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gl == 32 {
		goto aF
	}
aG:
	dc = 1
	dd = db - dc
	if dd != 0 {
		at = at + dc
		db = dd
		goto aE
	}
y:
	de = R + q
aH:
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gn)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	if bh != 0 {
		h = bh
		goto b
	}
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = df
	gp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gp + df
	m.StepsLeft = b - 1
	e = Fn20718(m, l, 16, c+20)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dg != 0 {
		h = dg
		goto b
	}
	m.StepsLeft = b - 1
	dh = Fn20919(m, d, 8851083)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if dh == 0 {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bi
	dj = d + 36
	if bi < 32768 {
		dk = bi
		dl = dj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = 32767
A:
	m.StepsLeft = b - 1
	dm = Fn20919(m, d, 8851038)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if dm == 0 {
		goto aJ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bj
	do = d + 40
	if bj < 32768 {
		bk = bj
		dp = do
		goto B
	}
	dq = do
	bl = 32767
aK:
	*(*int32)(unsafe.Add(a, uint32(dq))) = bl
	dr = bl
aL:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gu = dr + gt
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gu)
	m.StepsLeft = b - 1
	ds = Fn20919(m, d, 8898055)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if ds != 0 {
		goto aM
	}
	gw = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	dw = 1
	gx = base.I32_div_s(gw<<(uint(dw)%32)|dw, int32(3))
	bm = gx
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bm)
	m.StepsLeft = b - 1
	dx = Fn20919(m, d, 8905467)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if dx != 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bq != 0 {
		goto aO
	}
	gz = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	au = gz << 6
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	m.StepsLeft = b - 1
	dC = Fn20919(m, d, 8905522)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if dC != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	dF = Fn20919(m, d, 8843313)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if dF != 0 {
		goto aR
	}
	dG = d + 20
aS:
	T = *(*int32)(unsafe.Add(a, uint32(dG)))
	if T == 0 {
		F = 0
		goto D
	}
	if uint32(T-32768) < 4294901761 {
		F = 32767
		goto D
	}
	dH = 0
	dI = 16
	if T < dH {
		goto aT
	}
	dJ = T
aU:
	F = dJ
D:
	m.StepsLeft = b - 1
	dK = Fn20919(m, d, 8839188)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if dK != 0 {
		goto aV
	}
	dL = d + 24
aW:
	av = *(*int32)(unsafe.Add(a, uint32(dL)))
	if av != 0 {
		goto aX
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dQ != 0 {
		az = dQ
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dR
	az = dR
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	m.StepsLeft = b - 1
	d2 = Fn20919(m, d, 8878185)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if d2 != 0 {
		goto aY
	}
	d3 = -1
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d5 = 0
	gG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	bA = Fn20776(m, l, 8, d5, gG, d5, c+20)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bA
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d6 != 0 {
		h = d6
		goto b
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = d7
	aA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aA == d7 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aA != 1 {
		goto a0
	}
	U = 0
a1:
	ed = bA + U<<3
	*(*uint16)(unsafe.Add(a, uint32(ed)+4)) = uint16(U)
	ee = *(*int32)(unsafe.Add(a, uint32(d4+U*36)+4))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	if ee != bB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = U
q:
	m.StepsLeft = b - 1
	aE = Fn20919(m, d, 8839514)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn20919(m, d, 8902746)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if base.B2i32(aE == 0)|base.B2i32(bC == 0) != 0 {
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if gL != 1 {
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if gM != 1 {
		goto e
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if gN == 0 {
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ef == 0 {
		goto e
	}
	eg = c + 20
	m.StepsLeft = b - 1
	gO = Fn20822(m, l, ef, eg)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = gO
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eh != 0 {
		h = eh
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m.StepsLeft = b - 1
	s = Fn20822(m, l, gQ, eg)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = s
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ei != 0 {
		h = ei
		goto b
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gS|32 != 105 {
		goto i
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gT|32 != 115 {
		goto i
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if gU|32 != 111 {
		goto i
	}
	bD = s + 3
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(bE == 0)|base.B2i32(bE != ej) != 0 {
		bI = bE
		bJ = ej
		goto E
	}
	bF = s + 4
	bG = 8961657
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if aF == 0 {
		bI = aF
		bJ = bH
		goto E
	}
	ek = 1
	if aF == bH {
		bF = bF + ek
		bG = bG + ek
		goto a2
	}
	bI = aF
	bJ = bH
E:
	if bI-bJ == 0 {
		goto F
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if base.B2i32(bK == 0)|base.B2i32(bK != el) != 0 {
		bO = bK
		bP = el
		goto G
	}
	bL = s + 4
	bM = 8949557
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if aG == 0 {
		bO = aG
		bP = bN
		goto G
	}
	em = 1
	if aG == bN {
		bL = bL + em
		bM = bM + em
		goto a3
	}
	bO = aG
	bP = bN
G:
	if bO-bP != 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if gV != 49 {
		goto H
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1)))
	if gW == 0 {
		goto F
	}
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if base.B2i32(bQ == 0)|base.B2i32(bQ != eo) != 0 {
		bU = bQ
		bV = eo
		goto I
	}
	bR = s + 4
	bS = 8988711
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if aH == 0 {
		bU = aH
		bV = bT
		goto I
	}
	ep = 1
	if aH == bT {
		bR = bR + ep
		bS = bS + ep
		goto a4
	}
	bU = aH
	bV = bT
I:
	if bU-bV != 0 {
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if base.B2i32(bW == 0)|base.B2i32(bW != er) != 0 {
		b0 = bW
		b1 = er
		goto J
	}
	bX = eq + 1
	bY = 8846029
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if aI == 0 {
		b0 = aI
		b1 = bZ
		goto J
	}
	es = 1
	if aI == bZ {
		bX = bX + es
		bY = bY + es
		goto a5
	}
	b0 = aI
	b1 = bZ
J:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	if b0-b1 != 0 {
		goto K
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 281489831782755
K:
	ev = 0
	m.StepsLeft = b - 1
	g1 = Fn20777(m, 25231344, ev, c+8, ev)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	h = g1
	goto b
L:
	cT = 0
	cU = 1
	a4 = cT
	a5 = 1
	p = ct
	a6 = cs
	ar = cu
	q = ag
	a7 = cT
	a8 = cU
	a9 = k
	O = k
	P = k
	ba = cU
	goto n
r:
	if n != 0 {
		goto a7
	}
	aZ = an
	a0 = k
a8:
	if x != 0 {
		goto a9
	}
	a1 = aZ
	a2 = 0
ba:
	a3 = 0
	cR = base.B2i32(n == a3)
	cS = base.B2i32(x == a3)
	if a1 == a3 {
		a4 = n
		a5 = cR
		p = ct
		a6 = cs
		ar = cu
		q = a2
		a7 = x
		a8 = aq
		a9 = ao
		O = ap
		P = a0
		ba = cS
		goto n
	}
	a4 = n
	a5 = cR
	p = aX
	a6 = a1
	ar = aY
	q = a2
	a7 = x
	a8 = aq
	a9 = ao
	O = ap
	P = a0
	ba = cS
	goto n
s:
	if A != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	cO = Fn26283(m, w)
	a = m.M
	b = m.StepsLeft
	an = am + cO + 1
	aX = aj
	aY = ak
	x = al
	ao = w
	ap = cO
	aq = 0
	goto r
t:
	aj = r
	ak = aV
	al = aW
	am = 0
	goto s
j:
	aV = 0
	aW = ai
	goto t
bc:
	cN = 0
	aj = r
	ak = cN
	al = j
	am = cN
	goto s
R:
	if L != 0 {
		h = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	aO = 0
	if base.B2i32(l2&65535 == aO)|base.B2i32(l2 <= aO) == aO {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fg | 18
	if d == 0 {
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fh == 0 {
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	cj = Fn20735(m, 8903221, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if cj == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ck == 0 {
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+fk<<4)+12))
	if cl == 0 {
		goto d
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	switch fl - 67 {
	case 0, 32:
		goto be
	default:
	case 10, 42:
		goto bf
	case 13, 45:
		aP = 8
		goto u
	}
d:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cm = 16
	cn = fm - cm
	if base.B2i32(cn == 0)|base.B2i32(cn == cm) != 0 {
		goto bg
	}
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fo == 0 {
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	co = Fn20735(m, 8910788, fp)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if co == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cp == 0 {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+fr<<4)+12))
	if cq == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	fs = Fn20822(m, l, cq, c+20)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fs
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cr == 0 {
		goto M
	}
	h = cr
	goto b
bd:
	m.StepsLeft = b - 1
	Fn20918(m, l1)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	h = 6
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP
	goto d
be:
	aP = 32
	goto u
bf:
	aP = 16
	goto u
bg:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fn | 4
	goto bh
M:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	cs = 8
	ct = 7
	cu = 8564184
	i = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i == ag {
		goto L
	}
	fv = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fv == 0 {
		goto L
	}
	r = 0
	fw = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cv = Fn20735(m, 8851197, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if cv == 0 {
		n = r
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cw == 0 {
		n = r
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cv)))
	aQ = cw + fy<<4
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fz != 1 {
		n = r
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if cx == 0 {
		n = r
		goto f
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	switch fA - 73 {
	case 0, 6, 32, 38:
		goto bi
	default:
		n = r
	}
f:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fE == 0 {
		goto bj
	}
	v = 0
	N = 1
	fF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cz = Fn20735(m, 8911411, fF)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if cz == 0 {
		A = N
		w = v
		goto g
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cB == cA {
		A = N
		w = cA
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	cC = cB + fH<<4
	fI = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if fI != 1 {
		A = N
		w = 0
		goto g
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if cE == cD {
		A = N
		w = cD
		goto g
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fJ|32 != 98 {
		A = N
		w = 0
		goto g
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fK | 2
	A = 0
	w = 8762884
g:
	fL = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fL == 0 {
		ai = v
		goto j
	}
	cF = 0
	fM = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cG = Fn20735(m, 8911686, fM)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if cG == 0 {
		j = v
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cH == 0 {
		j = v
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = cH + fO<<4
	fP = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if fP != 1 {
		j = v
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if aS == 0 {
		j = v
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if base.B2i32(aT == 0)|base.B2i32(aT == 78)|base.B2i32(aT == 110) != 0 {
		j = v
		goto h
	}
	j = aS
h:
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fQ == 0 {
		aV = cF
		aW = j
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cJ = Fn20735(m, 8911700, fR)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if cJ == 0 {
		ai = j
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cK == 0 {
		ai = j
		goto j
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = cK + fT<<4
	fU = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if fU != 1 {
		aV = cF
		aW = j
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if ah == 0 {
		ai = j
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(aU == 0)|base.B2i32(aU == 78)|base.B2i32(aU == 110) != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	cM = Fn26283(m, ah)
	a = m.M
	b = m.StepsLeft
	aj = cM
	ak = ah
	al = j
	am = cM + 1
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto M
bi:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fB | 1
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if fD&223 == 79 {
		goto bk
	}
	cy = 8820950
bl:
	n = cy
	goto f
bk:
	cy = 8679751
	goto bl
bj:
	aR = 0
	an = aR
	aX = r
	aY = aR
	x = aR
	ao = k
	ap = k
	aq = 1
	goto r
bb:
	an = am
	aX = aj
	aY = ak
	x = al
	ao = 0
	ap = k
	aq = 1
	goto r
a7:
	m.StepsLeft = b - 1
	cP = Fn26283(m, n)
	a = m.M
	b = m.StepsLeft
	aZ = an + cP + 1
	a0 = cP
	goto a8
a9:
	m.StepsLeft = b - 1
	cQ = Fn26283(m, x)
	a = m.M
	b = m.StepsLeft
	a1 = aZ + cQ + 1
	a2 = cQ
	goto ba
ar:
	if p != 0 {
		goto bm
	}
bn:
	if p == 0 {
		goto N
	}
	cW = p & 3
	cX = 0
	if 4 <= uint32(p) {
		goto bo
	}
	c1 = cX
bp:
	as = B + c1
	c2 = cW
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if f5 == 32 {
		goto br
	}
bs:
	c3 = 1
	c4 = c2 - c3
	if c4 != 0 {
		as = as + c3
		c2 = c4
		goto bq
	}
N:
	C = p + B
	goto as
bm:
	base.MemoryCopy(m, B, ar, p)
	goto bn
bo:
	bb = cX
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = B + bb
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fX == 32 {
		goto bu
	}
bv:
	cY = Q + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fZ == 32 {
		goto bw
	}
bx:
	cZ = Q + 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if f1 == 32 {
		goto by
	}
bz:
	c0 = Q + 3
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if f3 == 32 {
		goto bA
	}
bB:
	bc = bb + 4
	if p&-4 != bc {
		bb = bc
		goto bt
	}
	if cW == 0 {
		goto N
	}
	c1 = bc
	goto bp
bu:
	fY = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fY)
	goto bv
bw:
	f0 = 45
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(f0)
	goto bx
by:
	f2 = 45
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(f2)
	goto bz
bA:
	f4 = 45
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(f4)
	goto bB
br:
	f6 = 45
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(f6)
	goto bs
at:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f7 != C {
		goto bC
	}
	bd = C
bD:
	if O != 0 {
		goto bE
	}
bF:
	D = bd + O
	goto au
bC:
	f8 = 32
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(f8)
	bd = C + 1
	goto bD
bE:
	base.MemoryCopy(m, bd, a9, O)
	goto bF
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f9 != D {
		goto bG
	}
	be = D
bH:
	if P != 0 {
		goto bI
	}
bJ:
	E = be + P
	goto aw
bG:
	ga = 32
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ga)
	be = D + 1
	goto bH
bI:
	base.MemoryCopy(m, be, a4, P)
	goto bJ
ax:
	de = E
	goto aH
ay:
	gc = 32
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(gc)
	R = E + 1
	goto az
aA:
	base.MemoryCopy(m, R, a7, q)
	goto aB
aC:
	bf = c6
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + bf
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gd == 32 {
		goto bL
	}
bM:
	c7 = S + 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gf == 32 {
		goto bN
	}
bO:
	c8 = S + 2
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if gh == 32 {
		goto bP
	}
bQ:
	c9 = S + 3
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if gj == 32 {
		goto bR
	}
bS:
	bg = bf + 4
	if q&-4 != bg {
		bf = bg
		goto bK
	}
	if c5 == 0 {
		goto y
	}
	da = bg
	goto aD
bL:
	ge = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ge)
	goto bM
bN:
	gg = 45
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(gg)
	goto bO
bP:
	gi = 45
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(gi)
	goto bQ
bR:
	gk = 45
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(gk)
	goto bS
aF:
	gm = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gm)
	goto aG
z:
	if 0 <= dk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	goto A
aI:
	di = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = di
	dk = di
	dl = d + 36
	goto z
B:
	if 0 <= bk {
		dr = bk
		goto aL
	}
	dq = dp
	bl = 0
	goto aK
aJ:
	dn = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dn
	bk = dn
	dp = d + 40
	goto B
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if uint32(dt-327666) < 4294311965 {
		bm = 32767
		goto C
	}
	du = base.I32_div_s(dt+5, int32(10))
	dv = du >> 31
	bm = du ^ dv - dv
	goto C
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if uint32(bn-328899) < 4294309499 {
		au = 32767
		goto o
	}
	dy = bn >> 31
	bo = bn ^ dy - dy
	b2 = base.I64_extend_i32_s(int32(72270))
	if b2 == 0 {
		goto bT
	}
	ew = base.I64_extend_i32_s(bo)
	if bo < 0 {
		goto bU
	}
	ex = ew
bV:
	g3 = base.I64_div_u_s(base.I64_extend_i32_s(int32(460800))*ex+int64(uint64(b2)>>1), b2)
	bp = base.I32_wrap_i64(g3)
bW:
	if bo>>31|1 < 0 {
		goto bX
	}
	dz = bp
bY:
	au = dz
	goto o
bT:
	bp = 2147483647
	goto bW
bU:
	ex = 0 - ew
	goto bV
bX:
	dz = 0 - bp
	goto bY
aO:
	dA = 32767
	if uint32(dA) < uint32(bq) {
		goto bZ
	}
	dB = bq << 6
b0:
	au = dB
	goto o
bZ:
	dB = dA
	goto b0
aP:
	br = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	dD = br >> 31
	if uint32(br-32768) < 4294901761 {
		goto b1
	}
	dE = (br ^ dD - dD) << 6
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dE
	goto aQ
b1:
	dE = 2097088
	goto b2
aR:
	dG = dF + 12
	goto aS
aT:
	dJ = (dH - T<<(uint(dI)%32)) >> (uint(dI) % 32)
	goto aU
v:
	if F == 0 {
		az = G
		goto p
	}
	ax = bw & 65535
	ay = 0
	eC = base.I64_extend_i32_s(ax)
	gD = base.B2i32(ax < ay)
	if ax < ay {
		goto b3
	}
	aJ = eC
b4:
	if aJ == 0 {
		goto b5
	}
	eD = base.I64_extend_i32_s(F)
	if F < 0 {
		goto b6
	}
	eE = eD
b7:
	eF = base.I64_extend_i32_s(G)
	if G < 0 {
		goto b8
	}
	eG = eF
b9:
	g5 = base.I64_div_u_s(eE*eG+int64(uint64(aJ)>>1), aJ)
	bx = base.I32_wrap_i64(g5)
ca:
	by = 0
	dZ = G>>31 | 1
	if F < by {
		goto cb
	}
	bz = dZ
cc:
	if ax < ay {
		goto cd
	}
	d0 = bz
ce:
	if d0 < 0 {
		goto cf
	}
	d1 = bx
cg:
	az = d1
	goto p
O:
	bt = bs & 65535
	b3 = base.I64_extend_i32_s(int32(72))
	if b3 == 0 {
		goto ch
	}
	ey = base.I64_extend_i32_s(bt)
	if bt < 0 {
		goto ci
	}
	ez = ey
cj:
	eA = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto ck
	}
	eB = eA
cl:
	g4 = base.I64_div_u_s(ez*eB+int64(uint64(b3)>>1), b3)
	bu = base.I32_wrap_i64(g4)
cm:
	dW = 0
	dX = aw>>31 | 1
	if bt < dW {
		goto cn
	}
	dY = dX
co:
	if dY < 0 {
		goto cp
	}
	bv = bu
cq:
	*(*int32)(unsafe.Add(a, uint32(dV))) = bv
	G = bv
	bw = bs
	goto v
cr:
	dS = 32767
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dT != 0 {
		G = dT
		bw = dS
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dU
	aw = dU
	bs = dS
	dV = e + 12
	goto O
aV:
	dL = dK + 12
	goto aW
aX:
	if uint32(av-32768) < 4294901761 {
		goto cr
	}
	dM = av >> 31
	dN = av ^ dM - dM
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dO != 0 {
		G = dO
		bw = dN
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dP
	aw = dP
	bs = dN
	dV = e + 12
	goto O
ch:
	bu = 2147483647
	goto cm
ci:
	ez = 0 - ey
	goto cj
ck:
	eB = 0 - eA
	goto cl
cn:
	dY = dW - dX
	goto co
cp:
	bv = 0 - bu
	goto cq
b3:
	aJ = 0 - eC
	goto b4
b5:
	bx = 2147483647
	goto ca
b6:
	eE = 0 - eD
	goto b7
b8:
	eG = 0 - eF
	goto b9
cb:
	bz = by - dZ
	goto cc
cd:
	d0 = by - bz
	goto ce
cf:
	d1 = ay - bx
	goto cg
aY:
	gF = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = gF
	goto aZ
a0:
	d8 = 1
	H = bA
	aB = d4 + 40
	aC = d8
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC - 1
	*(*uint16)(unsafe.Add(a, uint32(H+4))) = uint16(aD)
	d9 = *(*int32)(unsafe.Add(a, uint32(aB-36)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if bB == d9 {
		goto ct
	}
cu:
	gI = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(gI)
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ea
	if bB == ea {
		goto cv
	}
cw:
	eb = 2
	ec = aC + eb
	if aD+eb != aA&-2 {
		H = H + 16
		aB = aB + 72
		aC = ec
		goto cs
	}
	if aA&d8 == 0 {
		goto q
	}
	U = ec - 1
	goto a1
ct:
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aD
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aC
	goto cw
F:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto a6
e:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 31159766850
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	et = 0
	m.StepsLeft = b - 1
	eu = Fn20777(m, 25231344, et, c+8, et)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if gY == 0 {
		h = eu
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = g0
	h = eu
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto K
}
func Fn21228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = Fn20723(m, l, 12, fi, fg*fh, fi, am+-20)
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
	Fn20720(m, cE, cF)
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
	ao = Fn20765(m, u, 16, d)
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
	Fn20720(m, u, an)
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
	l6 = Fn21232(m, u, d, 32, am+-16)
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
	l4 = Fn21231(m, u, d, e5, am+-16)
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
	g = Fn20765(m, u, 40, d)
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
	Fn20720(m, u, cY)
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
func Fn21368(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, e0, c, bV, e1, e2, e3, e4, Z, e5, bW, aa, ab, o, aL, e6 int32
	var e7, e8, e9, bX, fa, fb, fc, bY, fd, fe, ac, bZ, aM, aN, b0, p int32
	var aO, ff, fg, fh, fi, b1, fj, fk, fl, b2, fm, fn, ad, b3, aP, aQ int32
	var b4, q, aR, fo, fp, fq, fr, b5, fs, ft, fu, b6, fv, fw, ae, b7 int32
	var aS, aT, b8, af, ag, ah, ai, fx, fy, fz, aU, aV, fA, fB, fC, fD int32
	var fE, Q, b9, fF, ca, cb, fG, fH, fI, fJ, cc, fK, fL, cd, ce, aW int32
	var cf, fM, fN, fO, aj, fP, fQ, cg, fR, fS, fT, fU, ch, fV, fW, i int32
	var fX, fY, j, fZ, ci, cj, ck, aX, cl, cm, cn, aY, co, aZ, cp, a0 int32
	var cq, cr, A, H, ak, cs, ct, cu, a1, cv, cw, a2, al, cx, a3, am int32
	var an, a4, cy, cz, cA, cB, f0, cC, f1, cD, cE, cF, a5, a6, ao, a7 int32
	var cG, a8, cH, a9, f2, f3, f4, f5, f6, f7, f8, k, f9, ga, l, gb int32
	var cI, cJ, cK, ba, cL, cM, cN, bb, cO, bc, cP, bd, cQ, cR, B, I int32
	var ap, cS, cT, cU, be, cV, cW, bf, aq, cX, bg, ar, as, bh, cY, cZ int32
	var c0, c1, gc, c2, gd, ge, v, c3, c4, C, gf, gg, gh, gi, at, gj int32
	var gk, bi, R, c5, c6, au, bj, bk, bl, c7, gl, c8, av, bm, bn, c9 int32
	var da, bo, bp, gm, db, dc, bq, dd, n, r, de, gn, df, gp, dg, gq int32
	var dh, gr, di, gs, dj, gt, dk, gu, dl, br, gv, dm, f, gw, bs, dn int32
	var bt, bu, gx, do, gy, dp, dq, dr, ds, dt, du, dv, aw, J, D, ax int32
	var K, S, bv, gz, bw, bx, by, bz, L, T, bA, bB, gA, bC, gB, dw int32
	var U, bD, ay, dx, gC, gD, V, az, dy, dz, bE, gE, N, W, dA, dB int32
	var bF, gF, O, aA, dC, bG, X, gG, dD, dE, gH, bH, gI, gJ, dF, dG int32
	var gK, s, bI, dH, gL, gM, gN, gO, gP, gQ, gR, dI, gS, gT, aB, dJ int32
	var bJ, bK, dK, gU, gV, gW, gX, gY, bL, gZ, g0, g1, g2, g3, bM, E int32
	var t, dL, d, aC, P, bN, bO, bP, dM, dN, dO, dP, dQ, dR, aD, aE int32
	var dS, dT, e, dU, dV, dW, g, dX, dY, F, dZ, h, g4, d0, g5, d1 int32
	var g6, d2, d3, g7, d4, d5, g8, d6, d7, g9, d8, d9, ha, ea, eb, ec int32
	var hb, ed, ee, ef, hc, eg, eh, ei, hd, ej, ek, el, he, em, en, eo int32
	var ep, hf, eq, er, es, et, hg, eu, ev, ew, ex, hh, ey, ez, eA, eB int32
	var hi, eC, eD, eE, eF, eG, hj, bQ, hk, eH, eI, eJ, Y, eK, w, aF int32
	var eL, aG, aH, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aI int32
	var bR, bS, x, y, G, hl, hm, bT, hn, eY, ho, hp, hq, hr, hs, eZ int32
	var u, z, aJ, aK int32
	_, _, _ = fH, fN, fT
	bU = 0
	e0 = m.G0
	c = e0 - 48
	m.G0 = c
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	if bV != 0 {
		aJ = bV
		aK = c
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if e1 == 0 {
		goto v
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if e2&32767 == 0 {
		goto U
	}
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if e5 == 0 {
		goto W
	}
X:
	cb = 0
	fG = *(*int32)(unsafe.Add(a, uint32(e4)+68))
	m.StepsLeft = b - 1
	fH = m.T0[fG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c+40, c+36, cb, c+32)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = fJ & 2147418112
	if cc == 0 {
		goto r
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if fK&128 != 0 {
		goto r
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	ce = int32(uint32(cc) >> 16)
	aW = *(*int32)(unsafe.Add(a, uint32(cd+ce*12-4)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if base.B2i32(aW != 6)&base.B2i32(32511 < uint32(aW-256)) != 0 {
		goto Y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	m.StepsLeft = b - 1
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, l0, aW, c)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	cg = fQ
aa:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(cg+(ce-1)*12)+4)))
	fS = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	m.StepsLeft = b - 1
	fT = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, l0, fR, c+20)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ch == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	m.StepsLeft = b - 1
	fW = Fn26283(m, ch)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn20765(m, Z, fV+fW+2, c+44)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fY != 0 {
		goto ab
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if (j^i)&3 != 0 {
		goto ac
	}
	if j&3 == 0 {
		A = j
		H = i
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ci)
	if ci == 0 {
		goto g
	}
	cj = 1
	ck = i + cj
	aX = j + cj
	if aX&3 == 0 {
		goto ad
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cl)
	if cl == 0 {
		goto g
	}
	cm = 2
	cn = i + cm
	aY = j + cm
	if aY&3 == 0 {
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(co)
	if co == 0 {
		goto g
	}
	aZ = 3
	cp = i + aZ
	a0 = j + aZ
	if a0&aZ == 0 {
		goto af
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(cq)
	if cq == 0 {
		goto g
	}
	cr = 4
	A = j + cr
	H = i + cr
i:
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	cs = -2139062144
	if (16843008-ak|ak)&cs != cs {
		a3 = A
		am = ak
		an = H
		goto w
	}
	ct = A
	cu = ak
	a1 = H
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cu
	cv = 4
	cw = a1 + cv
	a2 = ct + cv
	al = *(*int32)(unsafe.Add(a, uint32(a2)))
	cx = -2139062144
	if (16843008-al|al)&cx == cx {
		ct = a2
		cu = al
		a1 = cw
		goto ag
	}
	a3 = a2
	am = al
	an = cw
w:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	if am&255 == 0 {
		goto g
	}
	a4 = a3 + 1
	cy = an
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = 1
	cA = cy + cz
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cB)
	if cB != 0 {
		a4 = a4 + cz
		cy = cA
		goto ah
	}
g:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	cC = i + f0
	f1 = 45
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(f1)
	cD = cC + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if cF != 0 {
		goto ai
	}
	a9 = cD
aj:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn20720(m, Z, f3)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bM = a9 + 1
	E = i
x:
	t = bM - E
	if 128 <= t {
		goto ak
	}
al:
	u = E
	z = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+768)) = u
	aJ = u
	aK = z
q:
	m.G0 = aK + 48
	m.StepsLeft = b
	return aJ
v:
	dF = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dF
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+358)))
	if dG == 0 {
		goto am
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	s = gK
	bI = bU
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 6
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(s+dH))))
	if gL != dH {
		goto c
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(s+8))))
	if gM == 0 {
		goto c
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch gN - 1 {
	case 0:
		goto ao
	default:
	case 2:
		goto ap
	}
c:
	dJ = bI + 1
	if dG != dJ {
		s = s + 20
		bI = dJ
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= bK {
		goto y
	}
	dK = 0
	if bJ < dK {
		aJ = dK
		aK = c
		goto q
	}
	if bK != -1 {
		goto y
	}
	bL = 0
aq:
	if base.B2i32(bJ == -1)|bL != 0 {
		u = bL
		z = c
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	m.StepsLeft = b - 1
	g2 = Fn21371(m, gZ, g0, g1+bJ*20, 13898)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	u = g2
	z = c
	goto b
U:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if e3&128 == 0 {
		goto v
	}
	goto V
W:
	bW = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bW
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+358)))
	if aa == 0 {
		goto ar
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	o = ab
	aL = bU
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	if e6 != 25 {
		goto d
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(o+8))))
	if e7 == 0 {
		goto d
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch e8 - 1 {
	case 0:
		goto at
	default:
	case 2:
		goto au
	}
d:
	bZ = aL + 1
	if aa != bZ {
		o = o + 20
		aL = bZ
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= aN {
		ah = aM
		ai = aN
		goto j
	}
	if 0 <= aM {
		af = aM
		ag = aN
		goto z
	}
	b0 = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b0
	p = ab
	aO = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if ff != 16 {
		goto e
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(p+8))))
	if fg == 0 {
		goto e
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	switch fh - 1 {
	case 0:
		goto aw
	default:
	case 2:
		goto ax
	}
e:
	b3 = aO + 1
	if aa != b3 {
		p = p + 20
		aO = b3
		goto av
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= aQ {
		ah = aP
		ai = aQ
		goto j
	}
	if 0 <= aP {
		af = aP
		ag = aQ
		goto z
	}
	b4 = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b4
	q = ab
	aR = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(q+6))))
	if fo != 1 {
		goto f
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(q+8))))
	if fp == 0 {
		goto f
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch fq - 1 {
	case 0:
		goto az
	default:
	case 2:
		goto aA
	}
f:
	b7 = aR + 1
	if aa != b7 {
		q = q + 20
		aR = b7
		goto ay
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= aT {
		ah = aS
		ai = aT
		goto j
	}
	b8 = 0
	if aS < b8 {
		u = b8
		z = c
		goto b
	}
	af = aS
	ag = aT
z:
	if ag != -1 {
		ah = af
		ai = ag
		goto j
	}
	aU = af
	aV = 0
aB:
	if aV|base.B2i32(aU == -1) == 0 {
		goto aC
	}
	Q = aV
aD:
	if Q == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	b9 = Fn26283(m, Q)
	a = m.M
	b = m.StepsLeft
	if 92 <= uint32(b9) {
		goto aF
	}
	ca = b9
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+792)) = Q
	goto X
ar:
	u = 0
	z = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	goto d
at:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if fc != 0 {
		goto d
	}
	bY = c + 24
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if fd == 0 {
		ac = bY
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fe != -1 {
		goto d
	}
	ac = bY
	goto k
au:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if 1 < uint32(e9) {
		goto d
	}
	bX = c + 28
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if fa == 1033 {
		ac = bX
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fb == -1 {
		ac = bX
		goto k
	}
	goto d
j:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	m.StepsLeft = b - 1
	fy = Fn21370(m, Z, fx, ab+ai*20, 13897)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aU = ah
	aV = fy
	goto aB
l:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO
	goto e
aw:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if fl != 0 {
		goto e
	}
	b2 = c + 24
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if fm == 0 {
		ad = b2
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fn != -1 {
		goto e
	}
	ad = b2
	goto l
ax:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if 1 < uint32(fi) {
		goto e
	}
	b1 = c + 28
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if fj == 1033 {
		ad = b1
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fk == -1 {
		ad = b1
		goto l
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR
	goto f
az:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	if fu != 0 {
		goto f
	}
	b6 = c + 24
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if fv == 0 {
		ae = b6
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fw != -1 {
		goto f
	}
	ae = b6
	goto m
aA:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	if 1 < uint32(fr) {
		goto f
	}
	b5 = c + 28
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if fs == 1033 {
		ae = b5
		goto m
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ft == -1 {
		ae = b5
		goto m
	}
	goto f
a:
	m.StepsLeft = b
	return 0
aC:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	m.StepsLeft = b - 1
	fD = Fn21371(m, fA, fB, fC+aU*20, 13897)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Q = fD
	goto aD
aE:
	u = 0
	z = c
	goto b
aF:
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+91)) = uint8(fF)
	ca = 91
	goto aG
Z:
	m.StepsLeft = b - 1
	gJ = Fn26283(m, aj)
	a = m.M
	b = m.StepsLeft
	bM = gJ + aj + 1
	E = aj
	goto x
r:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	k = Fn20765(m, Z, f7+f8*17+1, c+44)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ga != 0 {
		u = cb
		z = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if (l^k)&3 != 0 {
		goto aH
	}
	if l&3 == 0 {
		B = l
		I = k
		goto n
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cI)
	if cI == 0 {
		goto h
	}
	cJ = 1
	cK = k + cJ
	ba = l + cJ
	if ba&3 == 0 {
		goto aI
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(cL)
	if cL == 0 {
		goto h
	}
	cM = 2
	cN = k + cM
	bb = l + cM
	if bb&3 == 0 {
		goto aJ
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cO)
	if cO == 0 {
		goto h
	}
	bc = 3
	cP = k + bc
	bd = l + bc
	if bd&bc == 0 {
		goto aK
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(cQ)
	if cQ == 0 {
		goto h
	}
	cR = 4
	B = l + cR
	I = k + cR
n:
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	cS = -2139062144
	if (16843008-ap|ap)&cS != cS {
		bg = B
		ar = ap
		as = I
		goto A
	}
	cT = B
	cU = ap
	be = I
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	cV = 4
	cW = be + cV
	bf = cT + cV
	aq = *(*int32)(unsafe.Add(a, uint32(bf)))
	cX = -2139062144
	if (16843008-aq|aq)&cX == cX {
		cT = bf
		cU = aq
		be = cW
		goto aL
	}
	bg = bf
	ar = aq
	as = cW
A:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ar)
	if ar&255 == 0 {
		goto h
	}
	bh = bg + 1
	cY = as
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 1
	c0 = cY + cZ
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	if c1 != 0 {
		bh = bh + cZ
		cY = c0
		goto aM
	}
h:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	c2 = k + gc
	gd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if gd != 0 {
		goto aN
	}
	bH = c2
aO:
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(gI)
	bM = bH + 1
	E = k
	goto x
Y:
	cg = cd
	goto aa
ab:
	u = 0
	z = c
	goto b
ac:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a3 = j
	am = fZ
	an = i
	goto w
ad:
	A = aX
	H = ck
	goto i
ae:
	A = aY
	H = cn
	goto i
af:
	A = a0
	H = cp
	goto i
ai:
	a5 = cF
	a6 = cE + 1
	ao = cD
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = base.I32_extend8_s(a5)
	cG = 0
	if base.B2i32(base.B2i32(uint32(a7-48) < 10)|base.B2i32(uint32(a7-65) < 26) == cG)&base.B2i32(25 < uint32(a7-97)) == cG {
		goto aQ
	}
	a8 = ao
aR:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cH != 0 {
		a5 = cH
		a6 = a6 + 1
		ao = a8
		goto aP
	}
	a9 = a8
	goto aj
aQ:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a5)
	a8 = ao + 1
	goto aR
aH:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bg = l
	ar = gb
	as = k
	goto A
aI:
	B = ba
	I = cK
	goto n
aJ:
	B = bb
	I = cN
	goto n
aK:
	B = bd
	I = cP
	goto n
aN:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = c2
	c3 = ge
	c4 = 0
	C = f6
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c3)))
	gg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gf == gg {
		X = v
		goto s
	}
	gh = 95
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gh)
	gi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(gi)))
	if at == 0 {
		goto aT
	}
	if 0 <= at {
		goto aU
	}
	gk = 45
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(gk)
	bi = 0 - at
	R = v + 2
aV:
	c5 = bi & 65535
	c6 = int32(uint32(bi) >> 16)
	if c6 == 0 {
		f = R
		goto t
	}
	au = c6
	bj = 1
	bk = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 10
	c7 = base.I32_div_u_s(au, bl)
	gl = au - c7*bl | 48
	*(*uint8)(unsafe.Add(a, uint32(c+bk))) = uint8(gl)
	c8 = 1
	av = bk + c8
	if base.B2i32(uint32(au) < uint32(bl)) == 0 {
		au = c7
		bj = bj + c8
		bk = av
		goto aW
	}
	bm = c + av
	if uint32(bm) <= uint32(c) {
		f = R
		goto t
	}
	if av&7 != 0 {
		goto aX
	}
	bq = R
	dd = bm
aY:
	if 4294967288 < uint32(0-av) {
		f = bq
		goto t
	}
	n = bq
	r = dd
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(r-de))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(gn)
	df = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(r-df))))
	*(*uint8)(unsafe.Add(a, uint32(n+de))) = uint8(gp)
	dg = 3
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(r-dg))))
	*(*uint8)(unsafe.Add(a, uint32(n+df))) = uint8(gq)
	dh = 4
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(r-dh))))
	*(*uint8)(unsafe.Add(a, uint32(n+dg))) = uint8(gr)
	di = 5
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(r-di))))
	*(*uint8)(unsafe.Add(a, uint32(n+dh))) = uint8(gs)
	dj = 6
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(r-dj))))
	*(*uint8)(unsafe.Add(a, uint32(n+di))) = uint8(gt)
	dk = 7
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(r-dk))))
	*(*uint8)(unsafe.Add(a, uint32(n+dj))) = uint8(gu)
	dl = 8
	br = r - dl
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(n+dk))) = uint8(gv)
	dm = n + dl
	if uint32(c) < uint32(br) {
		n = dm
		r = br
		goto aZ
	}
	f = dm
t:
	if c5 == 0 {
		U = f
		goto B
	}
	gw = 46
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(gw)
	bs = 10
	dn = c5*bs + 5
	bt = 16
	bu = 48
	gx = int32(uint32(dn)>>(uint(bt)%32)) + bu
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(gx)
	do = dn & 65535 * bs
	gy = int32(uint32(do)>>(uint(bt)%32)) | bu
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(gy)
	dp = do & 65534 * bs
	dq = int32(uint32(dp)>>(uint(bt)%32)) | bu
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(dq)
	dr = dp & 65532
	if dr == 0 {
		goto a0
	}
	ds = dr * 10
	dt = int32(uint32(ds)>>16) | 48
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(dt)
	du = ds & 65528
	if du == 0 {
		goto a1
	}
	dv = du * 10
	aw = int32(uint32(dv) >> 16)
	J = aw | 48
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(J)
	D = f + 5
	ax = dv & 65520
	if ax == 0 {
		K = D
		S = J
		goto u
	}
	if 34480 <= uint32(ax) {
		L = D
		T = J
		goto o
	}
	if aw == 1 {
		bv = D
		goto C
	}
	if ax == 17232 {
		goto a2
	}
	if 17231 < uint32(ax) {
		L = D
		T = J
		goto o
	}
	bw = D
	bx = J
a3:
	if bx == 48 {
		bA = bw
		goto D
	}
	by = bw
	bz = bx - 1
a4:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bz)
	L = by
	T = bz
o:
	if T != 48 {
		dw = L
		goto a5
	}
	bA = L
D:
	bB = bA
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(gA)
	bC = bB - 1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gB == 48 {
		bB = bC
		goto a6
	}
	dw = bC
a5:
	U = dw + 1
B:
	bD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ay = bD >> 24
	dx = 0
	if base.B2i32(ay == 32)|base.B2i32(base.B2i32(uint32(ay-48) < 10)|base.B2i32(uint32(ay-65) < 26) == dx)&base.B2i32(25 < uint32(ay-97)) == dx {
		goto a7
	}
	V = U
	az = bD
a8:
	dy = int32(uint32(az) >> 16)
	dz = dy << 24
	if dz == 536870912 {
		N = V
		W = az
		goto E
	}
	bE = dz >> 24
	if base.B2i32(base.B2i32(uint32(bE-48) < 10)|base.B2i32(uint32(bE-65) < 26) == 0)&base.B2i32(25 < uint32(bE-97)) != 0 {
		N = V
		W = az
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(dy)
	gE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	N = V + 1
	W = gE
E:
	dA = int32(uint32(W) >> 8)
	dB = dA << 24
	if dB == 536870912 {
		O = N
		aA = W
		goto F
	}
	bF = dB >> 24
	if base.B2i32(base.B2i32(uint32(bF-48) < 10)|base.B2i32(uint32(bF-65) < 26) == 0)&base.B2i32(25 < uint32(bF-97)) != 0 {
		O = N
		aA = W
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dA)
	gF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	O = N + 1
	aA = gF
F:
	dC = aA << 24
	if dC == 536870912 {
		X = O
		goto s
	}
	bG = dC >> 24
	if base.B2i32(base.B2i32(uint32(bG-48) < 10)|base.B2i32(uint32(bG-65) < 26) == 0)&base.B2i32(25 < uint32(bG-97)) != 0 {
		X = O
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aA)
	X = O + 1
s:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dD = gG + 4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dD
	dE = c4 + 1
	gH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(dE) < uint32(gH) {
		v = X
		c3 = dD
		c4 = dE
		C = C + 24
		goto aS
	}
	bH = X
	goto aO
aT:
	gj = 48
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(gj)
	U = v + 2
	goto B
aU:
	bi = at
	R = v + 1
	goto aV
aX:
	bn = R
	c9 = bm
	da = bj & 7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = c9 - bo
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(gm)
	db = bn + bo
	dc = da - bo
	if dc != 0 {
		bn = db
		c9 = bp
		da = dc
		goto a9
	}
	bq = db
	dd = bp
	goto aY
C:
	gz = 48
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(gz)
	bA = bv
	goto D
u:
	if K-f != 5 {
		L = K
		T = S
		goto o
	}
	if S != 49 {
		bw = K
		bx = S
		goto a3
	}
	bv = K
	goto C
a0:
	K = f + 3
	S = dq
	goto u
a1:
	K = f + 4
	S = dt
	goto u
a2:
	if aw&1 == 0 {
		L = D
		T = J
		goto o
	}
	by = D
	bz = aw + 47
	goto a4
a7:
	gC = int32(uint32(bD) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	V = U + 1
	az = gD
	goto a8
am:
	aJ = 0
	aK = c
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bI
	goto c
ao:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if gR != 0 {
		goto c
	}
	dI = c + 44
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(s+4))))
	if gS == 0 {
		aB = dI
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if gT != -1 {
		goto c
	}
	aB = dI
	goto p
ap:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if 1 < uint32(gO) {
		goto c
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(s+4))))
	if gP == 1033 {
		aB = c
		goto p
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gQ == -1 {
		aB = c
		goto p
	}
	goto c
y:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	m.StepsLeft = b - 1
	gX = Fn21370(m, gU, gV, gW+bK*20, 13898)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bL = gX
	goto aq
ak:
	dL = t & 2147483632
	d = dL + E
	aC = 123456789
	P = E + (dL - t&-16)
	bN = aC
	bO = aC
	bP = aC
	dM = aC
	dN = int32(uint32(t) >> 4)
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	dP = 597399067
	dQ = 17
	dR = -1425107063
	aD = 5
	aE = (base.I32_rotl((int32(uint32(dO*dP)>>(uint(dQ)%32))|dO*-888307712)*dR^dM, int32(19))+bN)*aD + 1444728091
	dS = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dT = -1578923117
	e = (aE+base.I32_rotl(bP^(int32(uint32(dS*dT)>>14)|dS*776732672)*dP, int32(13)))*aD + 850148119
	dU = *(*int32)(unsafe.Add(a, uint32(P+8)))
	dV = 951274213
	dW = 15
	g = (bP+base.I32_rotl(bO^(int32(uint32(dU*dV)>>(uint(dW)%32))|dU*-1781923840)*dT, dW))*aD - 1764942795
	dX = *(*int32)(unsafe.Add(a, uint32(P+4)))
	dY = 16
	F = (bO+base.I32_rotl(bN^(int32(uint32(dX*dR)>>(uint(dY)%32))|dX*-1752629248)*dV, dQ))*aD + 197830471
	dZ = dN - 1
	if dZ != 0 {
		P = P + dY
		bN = F
		bO = g
		bP = e
		dM = aE
		dN = dZ
		goto ba
	}
	h = 0
	switch t&15 - 1 {
	case 0:
		ey = h
		ez = F
		eA = g
		eB = e
		goto G
	case 1:
		eu = h
		ev = F
		ew = g
		ex = e
		goto H
	case 2:
		eq = h
		er = F
		es = g
		et = e
		goto I
	case 3:
		en = F
		eo = g
		ep = e
		goto J
	case 4:
		ej = h
		ek = g
		el = e
		goto K
	case 5:
		eg = h
		eh = g
		ei = e
		goto L
	case 6:
		ed = h
		ee = g
		ef = e
		goto M
	case 7:
		eb = g
		ec = e
		goto N
	case 8:
		d8 = h
		d9 = e
		goto O
	case 9:
		d6 = h
		d7 = e
		goto P
	case 10:
		d4 = h
		d5 = e
		goto Q
	case 11:
		d3 = e
		goto R
	case 12:
		d1 = h
		goto S
	case 13:
		d0 = h
		goto T
	case 14:
		goto bb
	default:
		eD = F
		eE = g
		eF = e
		eG = aE
	}
bc:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	bQ = E + hj
	hk = 45
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(bQ)+33)) = 3026478
	eH = eD ^ t
	eI = eE ^ t
	eJ = eF ^ t
	Y = eH + (eI + eJ) + (eG ^ t)
	eK = Y + eH
	w = 16
	aF = -2048144789
	eL = (int32(uint32(eK)>>(uint(w)%32)) ^ eK) * aF
	aG = 13
	aH = -1028477387
	eM = (int32(uint32(eL)>>(uint(aG)%32)) ^ eL) * aH
	eN = int32(uint32(eM)>>(uint(w)%32)) ^ eM
	eO = (int32(uint32(Y)>>(uint(w)%32)) ^ Y) * aF
	eP = (int32(uint32(eO)>>(uint(aG)%32)) ^ eO) * aH
	eQ = Y + eI
	eR = (int32(uint32(eQ)>>(uint(w)%32)) ^ eQ) * aF
	eS = (int32(uint32(eR)>>(uint(aG)%32)) ^ eR) * aH
	eT = int32(uint32(eS)>>(uint(w)%32)) ^ eS
	eU = Y + eJ
	eV = (int32(uint32(eU)>>(uint(w)%32)) ^ eU) * aF
	eW = (int32(uint32(eV)>>(uint(aG)%32)) ^ eV) * aH
	eX = int32(uint32(eW)>>(uint(w)%32)) ^ eW
	aI = eN + (int32(uint32(eP)>>(uint(w)%32)) ^ eP) + eT + eX
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI + eX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + eT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI + eN
	bR = 32
	bS = c | 12
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = bR + bQ
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	G = 15
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(y&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hl)
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>28))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-7))) = uint8(hm)
	bT = 4
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(bT)%32))&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-1))) = uint8(hn)
	eY = 8
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(eY)%32))&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-2))) = uint8(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>12)&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-3))) = uint8(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>16)&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-bT))) = uint8(hq)
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>20)&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-5))) = uint8(hr)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>24)&G)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(x-6))) = uint8(hs)
	eZ = bR - eY
	if eZ != 0 {
		bR = eZ
		bS = bS - bT
		goto bd
	}
	goto al
G:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eC = ey ^ hi
	eD = ez
	eE = eA
	eF = eB
	eG = (int32(uint32(eC*597399067)>>17)|eC*-888307712)*-1425107063 ^ aE
	goto bc
H:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ey = hh<<8 ^ eu
	ez = ev
	eA = ew
	eB = ex
	goto G
I:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eu = hg<<16 | eq
	ev = er
	ew = es
	ex = et
	goto H
J:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eq = hf << 24
	er = en
	es = eo
	et = ep
	goto I
K:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	em = ej ^ he
	en = (int32(uint32(em*-1425107063)>>16)|em*-1752629248)*951274213 ^ F
	eo = ek
	ep = el
	goto J
L:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ej = hd<<8 ^ eg
	ek = eh
	el = ei
	goto K
M:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	eg = hc<<16 | ed
	eh = ee
	ei = ef
	goto L
N:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ed = hb << 24
	ee = eb
	ef = ec
	goto M
O:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ea = d8 ^ ha
	eb = (int32(uint32(ea*951274213)>>15)|ea*-1781923840)*-1578923117 ^ g
	ec = d9
	goto N
P:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	d8 = g9<<8 ^ d6
	d9 = d7
	goto O
Q:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	d6 = g8<<16 | d4
	d7 = d5
	goto P
R:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	d4 = g7 << 24
	d5 = d3
	goto Q
S:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	d2 = d1 ^ g6
	d3 = (int32(uint32(d2*-1578923117)>>14)|d2*776732672)*597399067 ^ e
	goto R
T:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	d1 = g5<<8 | d0
	goto S
bb:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	d0 = g4 << 16
	goto T
}
func Fn21496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eq, b, bV, er, bW, es, et, aE, R, bX, bY, aF, eu, bZ, ev, ew int32
	var b0, ex, u, ey, aG, S, b1, b2, aH, ez, b3, eA, eB, b4, eC, T int32
	var aI, b5, U, f, aJ, eD, eE, eF, V, eG, aK, eH, aL, eI, b6, b7 int32
	var eJ, b8, eK, eL, b9, aM, aN, eM, eN, eO, j, eP, eQ, eR, eS, aO int32
	var eT, eU, ca, eV, cb, aP, eW, aQ, W, g, eX, eY, eZ, cc, cd, e0 int32
	var ce, cf, cg, e1, ch, E, e2, ci, k, v, cj, ck, e3, e4, aR, e5 int32
	var e6, e7, e8, cl, X, e9, fa, cm, fb, w, cn, co, aS, cp, aT, F int32
	var l, fc, fd, fe, ff, fg, cq, fh, fi, fj, fk, fl, cr, fm, fn, fo int32
	var fp, d, Y, e, Z, fq, cs, aa, aU, ab, fr, ct, ac, aV, ad, fs int32
	var aW, ae, aX, af, ft, cu, cv, n, o, G, fu, ag, aY, fv, cw, cx int32
	var cy, cz, aZ, cA, a0, x, y, ah, cB, fw, cC, cD, a1, ai, fx, cE int32
	var aj, a2, ak, fy, cF, al, a3, am, fz, a4, an, a5, ao, fA, cG, cH int32
	var p, q, H, fB, ap, a6, fC, cI, cJ, cK, cL, a7, cM, a8, z, A int32
	var aq, cN, fD, cO, cP, cQ, cR, ar, r, as, cS, a9, fE, B, fF, cT int32
	var fG, cU, fH, ba, cV, cW, cX, cY, cZ, fI, fJ, fK, fL, c0, fM, fN int32
	var fO, fP, fQ, fR, c1, fS, h, fT, at, fU, fV, fW, au, c2, c3, c4 int32
	var fX, fY, fZ, av, f0, f1, f2, c5, s, c6, f3, f4, f5, f6, c7, bb int32
	var f7, f8, c8, bc, f9, ga, c9, bd, da, be, db, gb, dc, gc, gd, dd int32
	var ge, de, df, gf, gg, gh, bf, gi, gj, gk, gl, dg, gm, gn, gp, gq int32
	var gr, dh, I, gs, bg, di, gt, gu, gv, t, C, D, dj, bh, dk, bi int32
	var dl, bj, bk, J, bl, dm, dn, bm, bn, bo, aw, do, bp, bq, br, dp int32
	var bs, bt, bu, ax, dq, bv, bw, dr, ds, dt, du, K, L, dv, dw, dx int32
	var gw, gx, gy, dy, dz, gz, dA, gA, dB, gB, dC, gC, dD, gD, gE, gF int32
	var gG, gH, dE, gI, gJ, dF, gK, gL, gM, gN, gO, dG, gP, dH, dI, gQ int32
	var dJ, dK, dL, bx, by, dM, N, dN, ay, dO, bz, dP, dQ, dR, bA, dS int32
	var dT, dU, dV, dW, az, gR, dX, dY, O, bB, dZ, bC, bD, bE, aA, d0 int32
	var bF, bG, bH, d1, bI, bJ, bK, aB, d2, bL, bM, gS, bN, gT, d3, d4 int32
	var d5, gU, bO, d6, d7, d8, d9, ea, eb, P, ec, gV, ed, gW, gX, gY int32
	var gZ, ee, g0, g1, ef, g2, g3, g4, g5, bP, g6, g7, g8, g9, eg, ha int32
	var bQ, bR, eh, hb, hc, hd, he, bS, hf, hg, hh, hi, ei, bT, ej, hj int32
	var aC, hk, hl, hm, hn, ho, hp, Q, hq, ek, bU, hr, el, hs, em, ht int32
	var hu, hv, hw, hx, aD, en, eo, hy, hz, i int32
	var ep, hA, hB, hC, hD, hE int64
	_ = fK
	eq = m.G0
	b = eq - 1536
	m.G0 = b
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV
	er = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = c - 1
	bW = Fn20783(m, er, 8492823, bV)
	a = m.M
	c = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+488)) = bW
	et = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aE = *(*int32)(unsafe.Add(a, uint32(et)+4))
	R = 0
	if base.B2i32(aE == R)|0 != 0 {
		u = R
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if bX == 0 {
		u = R
		goto q
	}
	bY = aE + 20
	aF = bY
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aF)))
	bZ = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	m.StepsLeft = c - 1
	ew = Fn26276(m, ev, 8411193)
	a = m.M
	c = m.StepsLeft
	if ew != 0 {
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	u = ex
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = u
	if u == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aG = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	S = 0
	if base.B2i32(aG == S)|0 != 0 {
		T = S
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if b1 == 0 {
		T = S
		goto r
	}
	b2 = aG + 20
	aH = b2
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = c - 1
	eB = Fn26276(m, eA, 8550563)
	a = m.M
	c = m.StepsLeft
	if eB != 0 {
		goto S
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	T = eC
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	b5 = b + 12
	U = 0
	base.MemoryFill(m, b5, U, int32(360))
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(l1)+536)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+348)) = 3932
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+276)) = 30067367936
	f = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.StepsLeft = c - 1
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32))(m, b5, U, U, aJ)
	a = m.M
	c = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+103)) = 0
	m.StepsLeft = c - 1
	V = Fn21497(m, f, 8440391, 14)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if V != 0 {
		goto T
	}
U:
	m.StepsLeft = c - 1
	aL = Fn20793(m, f, 0)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if aL != 0 {
		g = aL
		goto c
	}
	b6 = b + 1528
	m.StepsLeft = c - 1
	b7 = Fn20792(m, f, b6)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if b8 == 0 {
		goto V
	}
	aM = b8
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	g = aM
c:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if eX != 0 {
		goto X
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn20720(m, aJ, eY)
	a = m.M
	c = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	if cd != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = e0
	cf = cc
Y:
	m.StepsLeft = c - 1
	cg = Fn21498(m, l1, b+12, cf, ce)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	if cg != 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if e2 != 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aT = aS + cp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	F = 3
	if cp == 0 {
		h = F
		goto d
	}
	l = aS
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(fc != 101)|base.B2i32(uint32(aT) <= uint32(l+9)) != 0 {
		goto j
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fd != 101 {
		goto j
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if fe != 120 {
		goto j
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if ff != 101 {
		goto j
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fg == 99 {
		goto ab
	}
j:
	cq = b + 12
	fh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	m.T0[fh].(func(*base.Module, int32))(m, cq)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fj != 0 {
		h = F
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	m.T0[fk].(func(*base.Module, int32))(m, cq)
	a = m.M
	c = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cr) < uint32(aT) {
		l = cr
		goto aa
	}
	h = F
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
b:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz != 0 {
		goto ac
	}
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dA != 0 {
		goto ae
	}
af:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dB != 0 {
		goto ag
	}
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dC != 0 {
		goto ai
	}
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if dD != 0 {
		goto ak
	}
al:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.StepsLeft = c - 1
	Fn20733(m, gE, dy)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.StepsLeft = c - 1
	Fn20720(m, dy, gG)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn20720(m, dE, gI)
	a = m.M
	c = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if gK == dF {
		goto am
	}
an:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	m.T0[gN].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dG|base.B2i32(l2 < 0) != 0 {
		i = dG
		goto e
	}
	if l2&65535 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gP
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = dH | 2577
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dI
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	if gQ != 0 {
		goto ap
	}
	dK = dI
aq:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if dL != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bx
	if bx != 0 {
		goto at
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if dU == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dU
k:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if dV != 0 {
		goto au
	}
	dW = 8564184
av:
	az = dW
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = az
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	dX = 0
	dY = base.B2i32(gR != dX)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dY
	O = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if O == dX {
		goto v
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(bB == 0)|base.B2i32(bB != dZ) != 0 {
		bF = bB
		bG = dZ
		goto w
	}
	bC = O + 1
	bD = 8762885
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if aA == 0 {
		bF = aA
		bG = bE
		goto w
	}
	d0 = 1
	if aA == bE {
		bC = bC + d0
		bD = bD + d0
		goto aw
	}
	bF = aA
	bG = bE
w:
	if bF-bG != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dY | 2
v:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	gS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+466)))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = gS
	bN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+470)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = bN
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+472))
	d3 = 65535
	d4 = 16
	d5 = (gT + d3) >> (uint(d4) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = d5
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+476))
	bO = (gU + d3) >> (uint(d4) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = bO
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	if d6 == 0 {
		goto az
	}
	d8 = d6
aA:
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(d5)
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(bN)
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(bO)
	d9 = bO - bN
	ea = base.I32_div_u_s(d8*12, int32(10))
	if base.I32_extend16_s(ea) < d9 {
		goto aB
	}
	eb = ea
aC:
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(eb)
	P = 0
	ec = b + 12
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+424))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	gW = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.StepsLeft = c - 1
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ec, l1, P, P, gV, dL, P, P, 14114)
	a = m.M
	c = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		goto aD
	}
aE:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+74)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(ho)
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+158))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = hp
	if bW == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281489831782755
	Q = *(*int32)(unsafe.Add(a, uint32(u)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ek = 0
	m.StepsLeft = c - 1
	bU = Fn20777(m, hq, ek, b+12, ek)
	a = m.M
	c = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bU == 0 {
		goto x
	}
	el = bU & 255
	if el == 163 {
		goto x
	}
	if el != 7 {
		i = bU
		goto e
	}
x:
	hs = 7
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(hs)
	em = 0
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	switch ht - 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	default:
		i = em
	}
e:
	m.G0 = b + 1536
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
P:
	b0 = aF + 4
	if uint32(b0) < uint32(bY+bX<<2) {
		aF = b0
		goto O
	}
	u = R
	goto q
Q:
	i = 11
	goto e
S:
	b4 = aH + 4
	if uint32(b4) < uint32(b2+b1<<2) {
		aH = b4
		goto R
	}
	T = S
	goto r
T:
	if V&255 != 2 {
		g = V
		goto c
	}
	m.StepsLeft = c - 1
	aK = Fn21497(m, f, 8706968, 10)
	a = m.M
	c = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if aK != 0 {
		g = aK
		goto c
	}
	goto U
y:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eP == 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	ca = Fn20765(m, aJ, j, b+8)
	a = m.M
	c = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cb != 0 {
		g = cb
		goto c
	}
	m.StepsLeft = c - 1
	aP = Fn20791(m, f, ca, j)
	a = m.M
	c = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if aP != 0 {
		g = aP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	aQ = j
aL:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + W
	ce = aQ
	cf = W
	goto Y
aM:
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eO)
	j = eK
	goto y
z:
	m.StepsLeft = c - 1
	aN = Fn20793(m, f, 0)
	a = m.M
	c = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if aN != 0 {
		g = aN
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = eN
	goto y
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if b7 == 32769 {
		goto aM
	}
	goto z
V:
	if 2 <= uint32((b7+32767)&65535) {
		goto z
	}
	m.StepsLeft = c - 1
	eK = Fn20812(m, f, b6)
	a = m.M
	c = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if b9 == 0 {
		goto aN
	}
	aM = b9
	goto W
aK:
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR + eS
	m.StepsLeft = c - 1
	aO = Fn20794(m, f, j)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	if aO != 0 {
		g = aO
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = eU
	goto aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	goto b
aO:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	at = 32
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(at)
	fU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fU)+1)) = uint8(at)
	fV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fV)+2)) = uint8(at)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fW)+3)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if c3 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	c4 = Fn21498(m, l1, b+12, au, c2)
	a = m.M
	c = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	if c4 != 0 {
		goto b
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	fZ = fY & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+176)) = uint8(fZ)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if av == 0 {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	f1 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if f0 != int32(1)<<(uint(f1)%32) {
		goto aP
	}
	s = av
aQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+416))
	if c6 == 0 {
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c6 == f3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s)+416)) = 0
A:
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if f4 != 0 {
		goto aR
	}
aS:
	m.StepsLeft = c - 1
	Fn21499(m, l1)
	a = m.M
	c = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c7 == 0 {
		goto f
	}
	bb = c7
aT:
	f7 = *(*int32)(unsafe.Add(a, uint32(bb)+136))
	if f7 == 0 {
		goto aU
	}
	bc = bb
aV:
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if f9 == 0 {
		goto aW
	}
	bd = bc
aX:
	da = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if da == 0 {
		goto B
	}
	be = bd + 88
	db = da
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gb != 0 {
		goto aZ
	}
	m.StepsLeft = c - 1
	Fn21499(m, l1)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if gd == 0 {
		goto f
	}
B:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if dd == 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	de = 4
	df = 0
	m.StepsLeft = c - 1
	gf = Fn20723(m, ge, de, df, dd, df, b+de)
	a = m.M
	c = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+548)) = gf
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gh == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = 0
	goto b
l:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	m.StepsLeft = c - 1
	m.T0[fQ].(func(*base.Module, int32, int32, int32))(m, fO, fP, 55665)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	c1 = 3
	fS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(c1) < uint32(fS) {
		goto aO
	}
	h = c1
	goto d
Z:
	ci = 0
	k = ci
	v = ci
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = b + 1528
	m.StepsLeft = c - 1
	ck = Fn20792(m, E, cj)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if e4|base.B2i32(1 < uint32((ck+32767)&65535)) != 0 {
		w = v
		goto g
	}
	m.StepsLeft = c - 1
	aR = Fn20812(m, E, cj)
	a = m.M
	c = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if e6 != 0 {
		w = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if ck != 32770 {
		w = v
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(e7-e8) < uint32(aR) {
		w = v
		goto g
	}
	cl = k + aR
	m.StepsLeft = c - 1
	X = Fn20776(m, ch, 1, k, cl, v, b+8)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fa != 0 {
		w = X
		goto g
	}
	m.StepsLeft = c - 1
	cm = Fn20791(m, E, k+X, aR)
	a = m.M
	c = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	if cm == 0 {
		k = cl
		v = X
		goto a0
	}
	w = X
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	cn = 3
	if k != 0 {
		goto a1
	}
	co = cn
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	if k != 0 {
		goto l
	}
	h = cn
	goto d
a1:
	co = 0
	goto a2
ab:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm + fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	m.T0[fo].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = Y - d
	Z = 0
	if base.B2i32(d&3 == Z)|base.B2i32(e == Z) == Z {
		goto a3
	}
	n = d
	o = e
	G = base.B2i32(e != Z)
m:
	if G == 0 {
		goto C
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(10 == fu)|base.B2i32(uint32(o) < 4) == 0 {
		goto a4
	}
	cA = n
	a0 = o
a5:
	if a0 == 0 {
		goto C
	}
	x = cA
	y = a0
h:
	ah = x
	cB = y
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 10 == fw {
		goto a7
	}
	cC = 1
	cD = cB - cC
	if cD != 0 {
		ah = ah + cC
		cB = cD
		goto a6
	}
C:
	a1 = 0
a8:
	if a1 != 0 {
		goto a9
	}
	cR = 1
ba:
	if uint32(Y) <= uint32(d) {
		h = F
		goto d
	}
	ar = 0
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = ar + d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(as == 9)|base.B2i32(as == 32)|base.B2i32(as == 10)|cR&base.B2i32(as == 13) != 0 {
		goto bc
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	B = a9 + fE - d - ar
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if fF != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = a9
be:
	cV = r + 3
	if uint32(Y) <= uint32(cV) {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((cW-48)&255) < 10 {
		goto D
	}
	switch cW - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
n:
	if B == 0 {
		goto l
	}
	base.MemoryCopy(m, ba, r, B)
	goto l
a3:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fq == 10 {
		goto bf
	}
	cs = 1
	aa = e - cs
	aU = 0
	ab = d + cs
	if base.B2i32(ab&3 == aU)|base.B2i32(aa == aU) != 0 {
		n = ab
		o = aa
		G = base.B2i32(aa != aU)
		goto m
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 10 {
		x = ab
		y = aa
		goto h
	}
	ct = 2
	ac = e - ct
	aV = 0
	ad = d + ct
	if base.B2i32(ad&3 == aV)|base.B2i32(ac == aV) != 0 {
		n = ad
		o = ac
		G = base.B2i32(ac != aV)
		goto m
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if fs == 10 {
		x = ad
		y = ac
		goto h
	}
	aW = 3
	ae = e - aW
	aX = 0
	af = d + aW
	if base.B2i32(af&aW == aX)|base.B2i32(ae == aX) != 0 {
		n = af
		o = ae
		G = base.B2i32(ae != aX)
		goto m
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ft == 10 {
		x = af
		y = ae
		goto h
	}
	cu = 4
	cv = e - cu
	n = d + cu
	o = cv
	G = base.B2i32(cv != 0)
	goto m
bf:
	x = d
	y = e
	goto h
a4:
	ag = n
	aY = o
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ag)))
	cw = fv ^ 168430090
	cx = -2139062144
	if (16843008-cw|cw)&cx != cx {
		x = ag
		y = aY
		goto h
	}
	cy = 4
	cz = ag + cy
	aZ = aY - cy
	if 3 < uint32(aZ) {
		ag = cz
		aY = aZ
		goto bg
	}
	cA = cz
	a0 = aZ
	goto a5
a7:
	a1 = ah
	goto a8
a9:
	ai = 0
	if base.B2i32(d&3 == ai)|base.B2i32(e == ai) == ai {
		goto bh
	}
	p = d
	q = e
	H = base.B2i32(e != ai)
o:
	if H == 0 {
		goto E
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(13 == fB)|base.B2i32(uint32(q) < 4) == 0 {
		goto bi
	}
	cM = p
	a8 = q
bj:
	if a8 == 0 {
		goto E
	}
	z = cM
	A = a8
i:
	aq = z
	cN = A
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 13 == fD {
		goto bl
	}
	cO = 1
	cP = cN - cO
	if cP != 0 {
		aq = aq + cO
		cN = cP
		goto bk
	}
E:
	cQ = 0
bm:
	cR = base.B2i32(uint32(cQ) < uint32(a1))
	goto ba
bh:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fx == 13 {
		goto bn
	}
	cE = 1
	aj = e - cE
	a2 = 0
	ak = d + cE
	if base.B2i32(ak&3 == a2)|base.B2i32(aj == a2) != 0 {
		p = ak
		q = aj
		H = base.B2i32(aj != a2)
		goto o
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fy == 13 {
		z = ak
		A = aj
		goto i
	}
	cF = 2
	al = e - cF
	a3 = 0
	am = d + cF
	if base.B2i32(am&3 == a3)|base.B2i32(al == a3) != 0 {
		p = am
		q = al
		H = base.B2i32(al != a3)
		goto o
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fz == 13 {
		z = am
		A = al
		goto i
	}
	a4 = 3
	an = e - a4
	a5 = 0
	ao = d + a4
	if base.B2i32(ao&a4 == a5)|base.B2i32(an == a5) != 0 {
		p = ao
		q = an
		H = base.B2i32(an != a5)
		goto o
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fA == 13 {
		z = ao
		A = an
		goto i
	}
	cG = 4
	cH = e - cG
	p = d + cG
	q = cH
	H = base.B2i32(cH != 0)
	goto o
bn:
	z = d
	A = e
	goto i
bi:
	ap = p
	a6 = q
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)))
	cI = fC ^ 218959117
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		z = ap
		A = a6
		goto i
	}
	cK = 4
	cL = ap + cK
	a7 = a6 - cK
	if 3 < uint32(a7) {
		ap = cL
		a6 = a7
		goto bo
	}
	cM = cL
	a8 = a7
	goto bj
bl:
	cQ = aq
	goto bm
bc:
	cS = ar + 1
	if d+cS != Y {
		ar = cS
		goto bb
	}
	h = F
	goto d
bd:
	m.StepsLeft = c - 1
	cT = Fn20765(m, ch, B+1, b+8)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cU != 0 {
		h = cU
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	ba = cT
	goto be
D:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if uint32((cX-48)&255) < 10 {
		goto bp
	}
	switch cX - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
bp:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if uint32((cY-48)&255) < 10 {
		goto bq
	}
	switch cY - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
bq:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((cZ-48)&255) < 10 {
		goto br
	}
	switch cZ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+24))
	m.StepsLeft = c - 1
	fK = m.T0[fJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, ba, B, b+1528, 0)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(c0+fM))) = uint8(fN)
	goto l
t:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+420)) = bf
	gi = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if gi != 0 {
		goto bs
	}
bt:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+52))
	if gn != 0 {
		goto F
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gp != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
F:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+396)) = gq
	hB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+428)) = hB
	gr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+400)) = gr
	dh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+424)) = dh
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if gs == 1 {
		goto bu
	}
bv:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	if 1001 <= uint32(gx) {
		goto bw
	}
bx:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(gy) < 1001 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = 0
	goto t
aP:
	m.StepsLeft = c - 1
	Fn21499(m, l1)
	a = m.M
	c = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c5 == 0 {
		goto f
	}
	s = c5
	goto aQ
aR:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if f5 != 0 {
		bb = s
		goto aT
	}
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn21499(m, l1)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c8 == 0 {
		goto f
	}
	bc = c8
	goto aV
aW:
	m.StepsLeft = c - 1
	Fn21499(m, l1)
	a = m.M
	c = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c9 == 0 {
		goto f
	}
	bd = c9
	goto aX
aZ:
	dc = db - 1
	if dc != 0 {
		be = be + 12
		db = dc
		goto aY
	}
	goto B
bs:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(l1)+404)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(l1)+392)) = gk
	hA = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(l1)+408)) = hA
	gl = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = gl
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dg
	goto bt
bu:
	bg = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg < di {
		goto by
	}
	dw = I
	dx = bg
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = dx
	*(*int32)(unsafe.Add(a, uint32(l1)+376)) = dw
	gw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = gw
	goto bv
by:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	t = 0
	C = I
	D = bg
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = gu + t<<1
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(bh)
	dk = t << 2
	bi = *(*int32)(unsafe.Add(a, uint32(gv+dk)))
	dl = dk + gt
	*(*int32)(unsafe.Add(a, uint32(dl))) = 8672987
	if base.B2i32(bi == bh)|base.B2i32(bf <= bh) != 0 {
		K = C
		L = D
		goto u
	}
	bj = dh
	bk = 0
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(bl == 0)|base.B2i32(bl != dm) != 0 {
		bp = bl
		bq = dm
		goto G
	}
	dn = 1
	bm = bi + dn
	bn = J + dn
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if aw == 0 {
		bp = aw
		bq = bo
		goto G
	}
	do = 1
	if aw == bo {
		bm = bm + do
		bn = bn + do
		goto bC
	}
	bp = aw
	bq = bo
G:
	if bp-bq == 0 {
		goto bD
	}
	du = bk + 1
	if bf != du {
		bj = bj + 4
		bk = du
		goto bB
	}
	K = C
	L = D
u:
	dv = t + 1
	if dv != di {
		t = dv
		C = K
		D = L
		goto bA
	}
	dw = K
	dx = L
	goto bz
bD:
	*(*int32)(unsafe.Add(a, uint32(dl))) = J
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(bk)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(br == 0)|base.B2i32(br != dp) != 0 {
		bv = br
		bw = dp
		goto H
	}
	bs = 8672988
	bt = J + 1
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ax == 0 {
		bv = ax
		bw = bu
		goto H
	}
	dq = 1
	if ax == bu {
		bs = bs + dq
		bt = bt + dq
		goto bE
	}
	bv = ax
	bw = bu
H:
	if bv-bw == 0 {
		K = C
		L = D
		goto u
	}
	dr = t + 1
	if dr < D {
		goto bF
	}
	ds = dr
bG:
	if t < C {
		goto bH
	}
	dt = C
bI:
	K = dt
	L = ds
	goto u
bF:
	ds = D
	goto bG
bH:
	dt = t
	goto bI
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = 7
	goto bx
ac:
	m.StepsLeft = c - 1
	m.T0[dz].(func(*base.Module, int32))(m, b+112)
	a = m.M
	c = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	m.T0[dA].(func(*base.Module, int32))(m, b+212)
	a = m.M
	c = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32))(m, b+164)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto ah
ai:
	m.StepsLeft = c - 1
	m.T0[dC].(func(*base.Module, int32))(m, b+260)
	a = m.M
	c = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto aj
ak:
	m.StepsLeft = c - 1
	m.T0[dD].(func(*base.Module, int32))(m, b+312)
	a = m.M
	c = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto al
am:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn20720(m, dE, gL)
	a = m.M
	c = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto an
ao:
	i = 6
	goto e
ap:
	dJ = dH | 2581
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = dJ
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dK | 256
	goto as
at:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if by == 0 {
		goto k
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dM == 0 {
		goto bJ
	}
	N = by
	dN = dM
	ay = bx
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = dN & 255
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dO == bz {
		goto bL
	}
	dP = dO - 32
	if dP != 13 {
		goto bM
	}
	dQ = 0
bN:
	if dQ == 0 {
		goto bO
	}
	switch bz - 32 {
	case 0, 13:
		dR = N
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto k
	default:
	}
	if bz != 0 {
		goto k
	}
	az = N
	goto s
bJ:
	az = 8564184
	goto s
bP:
	az = 8564184
	goto s
J:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dT != 0 {
		N = bA
		dN = dT
		ay = dS
		goto bK
	}
	goto bP
I:
	bA = dR
	dS = ay + 1
	goto J
bL:
	dR = N + 1
	goto I
bM:
	dQ = dP
	goto bN
bO:
	bA = N + 1
	dS = ay
	goto J
au:
	dW = dV
	goto av
ax:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if base.B2i32(bH == 0)|base.B2i32(bH != d1) != 0 {
		bL = bH
		bM = d1
		goto K
	}
	bI = O + 1
	bJ = 8641941
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if aB == 0 {
		bL = aB
		bM = bK
		goto K
	}
	d2 = 1
	if aB == bK {
		bI = bI + d2
		bJ = bJ + d2
		goto bQ
	}
	bL = aB
	bM = bK
K:
	if bL-bM != 0 {
		goto v
	}
	goto ay
az:
	d7 = 1000
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(d7)
	d8 = d7
	goto aA
aB:
	eb = d9
	goto aC
aD:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ee)
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l1)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+1508)) = base.I64_rotl(hE, int64(32))
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if g1 <= ee {
		aC = P
		goto L
	}
	ef = b + 1528
	m.StepsLeft = c - 1
	g2 = Fn21501(m, ec, 0, ef, b+8)
	a = m.M
	c = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != 0 {
		goto M
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+128))
	bP = *(*int32)(unsafe.Add(a, uint32(g5)+52))
	if bP == 0 {
		goto M
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	m.StepsLeft = c - 1
	m.T0[g8].(func(*base.Module, int32, int32))(m, g6, ef)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
M:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if ha < 2 {
		aC = eg
		goto L
	}
	bQ = eg
	bR = 1
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eh = b + 1528
	m.StepsLeft = c - 1
	hb = Fn21501(m, b+12, bR, eh, b+8)
	a = m.M
	c = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb != 0 {
		goto N
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(he)+52))
	if bS == 0 {
		goto N
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bS)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	m.StepsLeft = c - 1
	m.T0[hh].(func(*base.Module, int32, int32))(m, hf, eh)
	a = m.M
	c = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
N:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQ < ei {
		goto bS
	}
	bT = bQ
bT:
	ej = bR + 1
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if ej < hj {
		bQ = bT
		bR = ej
		goto bR
	}
	aC = bT
L:
	hk = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	m.StepsLeft = c - 1
	m.T0[hl].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = int32(uint32((aC+aC>>31+32768)&-65536) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(hn)
	goto aE
bS:
	bT = ei
	goto bT
aF:
	i = 0
	goto e
p:
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if en == 0 {
		i = em
		goto e
	}
	eo = 0
	m.StepsLeft = c - 1
	hy = Fn20777(m, en, eo, b+12, eo)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	i = hy
	goto e
aI:
	hx = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1818326065
	aD = Q + 12
	goto p
aG:
	hw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hw)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094992451
	aD = Q + 8
	goto p
aJ:
	hv = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094992453
	aD = Q + 4
	goto p
aH:
	hu = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hu)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094995778
	aD = Q
	goto p
}
func Fn24174(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var zv, n, zw, kO, zx, B, kP, kQ, e9, zy, fa, kR, kS, fb, kT, kU int32
	var kV, kW, zz, fc, zA, kX, zB, kY, kZ, zC, k0, k1, k2, k3, zD, ba int32
	var zE, ci, fd, fe, ff, ai, k4, k5, zF, zG, k6, zH, k7, k8, zI, zJ int32
	var k9, bb, cj, la, zK, lb, zL, lc, ld, le, lf, zM, zN, ck, zO, cl int32
	var fg, lg, lh, li, lj, zP, zQ, zR, zS, zT, lk, zU, c, zV, o, ll int32
	var l, lm, zW, fh, bc, w, fi, fj, ln, lo, fk, O, lp, zX, zY, lq int32
	var cm, fl, lr, ls, bd, lt, lu, lv, lw, lx, ly, fm, fn, lz, lA, lB int32
	var lC, fo, zZ, g, aC, lD, z0, lE, lF, fp, lG, aD, fq, cn, lH, fr int32
	var fs, z1, co, cp, ft, cq, fu, lI, fv, r, lJ, fw, lK, be, lL, lM int32
	var lN, fx, lO, lP, lQ, aj, lR, fy, lS, i, aE, fz, lT, cr, cs, lU int32
	var ct, z2, lV, z3, lW, z4, fA, z5, lX, lY, lZ, l6, cu, z6, l7, l8 int32
	var l9, ma, mb, fB, aF, cv, cw, cx, mc, md, me, cy, mf, mg, mh, mi int32
	var mj, mk, fC, ml, mm, cz, mn, mo, cA, cB, cC, fD, mp, mq, cD, cE int32
	var mr, ms, mt, mu, mv, mw, z7, z8, cF, z9, mx, my, Aa, aG, fE, bf int32
	var mz, mA, mB, fF, mC, mD, Ab, mE, Ac, bg, mF, mG, Ad, Ae, cG, mH int32
	var cH, fG, mI, cI, mJ, mK, bh, mL, mM, mN, mO, fH, fI, mP, mQ, mR int32
	var mS, fJ, mT, mU, fK, P, mV, Af, Ag, mW, cJ, fL, mX, mY, bi, mZ int32
	var m0, m1, m2, m3, m4, fM, fN, m5, m6, m7, m8, fO, Ah, m9, fP, Q int32
	var na, Ai, Aj, nb, cK, fQ, nc, nd, bj, ne, nf, ng, nh, ni, nj, fR int32
	var fS, nk, nl, nm, nn, fT, Ak, ak, no, fU, R, np, Al, Am, fV, cL int32
	var fW, nq, nr, bk, ns, nt, nu, nv, nw, nx, fX, fY, ny, nz, nA, nB int32
	var fZ, An, al, nC, f0, S, nD, Ao, Ap, nE, cM, f1, nF, nG, bl, nH int32
	var nI, nJ, nK, nL, nM, f2, f3, nN, nO, nP, nQ, f4, Aq, aH, f5, f6 int32
	var nR, nS, f, aI, nT, Ar, nU, nV, f7, nW, aJ, f8, cN, nX, f9, ga int32
	var As, cO, cP, gb, cQ, gc, nY, gd, s, nZ, ge, n0, bm, n1, n2, n3 int32
	var gf, n4, n5, n6, am, n7, gg, n8, j, aK, gh, n9, cR, cS, oa, cT int32
	var At, ob, Au, oc, Av, gi, Aw, od, oe, of, og, cU, Ax, oh, oi, oj int32
	var ok, ol, gj, aL, cV, cW, cX, om, on, oo, cY, op, oq, or, os, ot int32
	var ou, gk, ov, ow, cZ, ox, oy, c0, c1, c2, gl, oz, oA, c3, c4, oB int32
	var oC, oD, oE, oF, oG, Ay, Az, c5, AA, oH, oI, AB, aM, gm, bn, oJ int32
	var oK, oL, gn, oM, oN, AC, oO, AD, bo, oP, oQ, AE, AF, c6, oR, c7 int32
	var gp, oS, c8, oT, oU, bp, oV, oW, oX, oY, gq, gr, oZ, o0, o1, o2 int32
	var gs, o3, c9, o4, T, o5, AG, AH, o6, da, gt, o7, o8, bq, o9, pa int32
	var pb, pc, pd, pe, gu, gv, pf, pg, ph, pi, gw, AI, pj, gx, U, pk int32
	var AJ, AK, pl, db, gy, pm, pn, br, po, pp, pq, pr, ps, pt, gz, gA int32
	var pu, pv, pw, px, gB, AL, py, gC, V, pz, AM, AN, pA, dc, gD, pB int32
	var pC, bs, pD, pE, pF, pG, pH, pI, gE, gF, pJ, pK, pL, pM, gG, AO int32
	var gH, pN, gI, pO, e, an, aN, pP, AP, pQ, pR, gJ, pS, aO, gK, dd int32
	var pT, gL, gM, AQ, de, df, gN, dg, gO, pU, gP, t, pV, gQ, pW, bt int32
	var pX, pY, pZ, gR, p0, p1, p2, ao, p3, gS, p4, k, aP, gT, p5, dh int32
	var di, p6, dj, AR, p7, AS, p8, AT, gU, AU, p9, qa, qb, qc, dk, AV int32
	var qd, qe, qf, qg, qh, gV, aQ, dl, dm, dn, qi, qj, qk, do, ql, qm int32
	var qn, qo, qp, qq, gW, qr, qs, dp, qt, qu, dq, dr, ds, gX, qv, qw int32
	var dt, du, qx, qy, qz, qA, qB, qC, AW, AX, dv, AY, qD, qE, AZ, aR int32
	var gY, bu, qF, qG, qH, gZ, qI, qJ, A0, qK, A1, bv, qL, qM, A2, A3 int32
	var dw, qN, dx, g0, qO, dy, qP, qQ, bw, qR, qS, qT, qU, g1, g2, qV int32
	var qW, qX, qY, g3, qZ, dz, q0, A4, aS, q1, q2, dA, dB, q3, dC, A5 int32
	var q4, A6, q5, A7, g4, A8, q6, q7, q8, g5, g6, q9, A9, ra, rb, dD int32
	var rc, Ba, aT, rd, re, dE, dF, rf, dG, Bb, rg, Bc, rh, Bd, g7, Be int32
	var ri, rj, rk, g8, g9, rl, Bf, rm, rn, ro, C, rp, bx, rq, rr, rs int32
	var ha, rt, ru, rv, rw, hb, hc, rx, u, ry, dH, rz, W, rA, Bg, Bh int32
	var rB, dI, hd, rC, rD, by, rE, rF, rG, rH, rI, rJ, he, hf, rK, rL int32
	var rM, rN, hg, Bi, rO, hh, X, rP, Bj, Bk, rQ, dJ, hi, rR, rS, bz int32
	var rT, rU, rV, rW, rX, rY, hj, hk, rZ, r0, r1, r2, hl, Bl, r3, hm int32
	var Y, r4, Bm, Bn, r5, dK, hn, r6, r7, bA, r8, r9, sa, sb, sc, sd int32
	var ho, hp, se, sf, sg, sh, hq, Bo, dL, si, hr, Z, sj, Bp, Bq, sk int32
	var dM, hs, sl, sm, bB, sn, so, sp, sq, sr, ss, ht, hu, st, su, sv int32
	var sw, hv, Br, dN, sx, hw, aa, sy, Bs, Bt, sz, dO, hx, sA, sB, bC int32
	var sC, sD, sE, sF, sG, sH, hy, hz, sI, sJ, sK, sL, hA, Bu, dP, sM int32
	var hB, ab, sN, Bv, Bw, hC, dQ, hD, sO, sP, bD, sQ, sR, sS, sT, sU int32
	var sV, hE, hF, sW, sX, sY, sZ, hG, Bx, hH, hI, By, Bz, dR, hJ, bE int32
	var hK, s0, hL, s1, hM, bF, aU, bG, s2, hN, s3, dS, s4, ap, BA, s5 int32
	var s6, hO, dT, s7, ac, hP, hQ, hR, s8, BB, hS, BC, hT, BD, s9, hU int32
	var hV, ta, hW, tb, tc, hX, aV, td, hY, dU, D, bH, te, tf, tg, hZ int32
	var th, ti, tj, tk, h0, h1, tl, x, aq, dV, tm, bI, bJ, BE, h2, tn int32
	var to, h3, ar, h4, tp, BF, h5, BG, dW, tq, dX, dY, E, bK, tr, ts int32
	var tt, h6, tu, tv, tw, tx, h7, h8, ty, tz, BH, aW, tA, tB, dZ, d0 int32
	var tC, d1, BI, tD, BJ, tE, BK, h9, BL, tF, tG, tH, ia, ib, tI, BM int32
	var tJ, tK, ic, d2, F, bL, tL, tM, tN, id, tO, tP, tQ, tR, ie, ig int32
	var tS, d3, d4, d5, d6, tT, bM, bN, BN, ih, tU, tV, ii, as, ij, tW int32
	var BO, ik, BP, d7, tX, bO, tY, il, im, tZ, d, aX, y, t0, h, bP int32
	var t1, t2, in, d8, io, ip, d9, t3, BQ, t4, iq, ir, at, t5, ea, t6 int32
	var BR, t7, BS, eb, BT, BU, t8, t9, ua, ub, uc, BV, is, ud, ue, uf int32
	var ug, uh, ui, uj, uk, bQ, ul, um, BW, BX, un, it, ec, uo, iu, up int32
	var BY, uq, ur, us, ut, uu, uv, iv, bR, iw, ed, uw, BZ, ux, uy, ee int32
	var B0, uz, uA, B1, uB, ef, B2, uC, B3, uD, eg, ix, iy, uE, eh, uF int32
	var ei, uG, iz, ej, B4, uH, uI, B5, aY, uJ, uK, B6, B7, uL, iA, ek int32
	var uM, iB, uN, B8, uO, uP, uQ, uR, uS, uT, iC, bS, iD, el, uU, B9 int32
	var uV, uW, em, Ca, uX, uY, Cb, uZ, en, eo, u0, bT, bU, Cc, iE, u1 int32
	var u2, au, iF, iG, u3, Cd, ep, Ce, iH, u4, aZ, bV, iI, ad, u5, iJ int32
	var u6, eq, u7, Cf, u8, iK, iL, av, u9, er, va, Cg, vb, Ch, es, Ci int32
	var Cj, vc, vd, ve, Ck, vf, vg, bW, iM, iN, et, vh, bX, vi, vj, eu int32
	var vk, vl, Cl, Cm, vm, vn, Cn, Co, vo, iO, vp, vq, iP, vr, vs, vt int32
	var vu, vv, Cp, Cq, vw, vx, iQ, ev, Cr, vy, iR, ew, Cs, vz, vA, Ct int32
	var aw, vB, Cu, a0, ex, vC, bY, bZ, Cv, iS, vD, vE, iT, ax, iU, vF int32
	var Cw, iV, Cx, ey, vG, a1, Cy, Cz, ez, iW, b0, iX, vH, iY, vI, iZ int32
	var b1, a2, b2, vJ, i0, vK, eA, vL, ay, CA, vM, vN, i1, eB, vO, ae int32
	var i2, i3, i4, vP, CB, i5, CC, i6, CD, vQ, i7, i8, vR, i9, vS, vT int32
	var ja, a3, CE, eC, G, b3, vU, vV, vW, jb, vX, vY, vZ, v0, jc, jd int32
	var v1, eD, H, b4, v2, v3, v4, je, v5, v6, v7, v8, jf, jg, v9, jh int32
	var eE, I, b5, wa, wb, wc, ji, wd, we, wf, wg, jj, jk, wh, eF, jl int32
	var CF, CG, eG, jm, b6, jn, wi, jo, wj, jp, b7, a4, b8, wk, jq, wl int32
	var eH, wm, az, CH, wn, wo, jr, eI, wp, af, js, jt, ju, wq, CI, jv int32
	var CJ, jw, CK, wr, jx, jy, ws, jz, wt, wu, jA, a5, CL, jB, jC, CM int32
	var CN, CO, wv, ww, CP, CQ, CR, CS, CT, CU int32
	var CV, CW, eJ, b9, wx, CX, eK, wy, wz, wA, jD, wB, wC, jE, eL, wD int64
	var jF, jG, jH, CY, wE, eM, a6, a7, jI, wF, wG, aA, wH, wI, wJ, wK int64
	var wL, jJ, wM, wN, wO, z, wP, wQ, eN, wR, wS, wT, wU, wV, wW, wX int64
	var wY, eO, ca, jK, wZ, w0, w1, w2, jL, w3, w4, w5, w6, jM, eP, jN int64
	var w7, cb, A, w8, cc, w9, eQ, xa, jO, xb, eR, ag, p, xc, eS, cd int64
	var eT, eU, ce, xd, J, xe, a8, aB, xf, v, xg, eV, jP, jQ, jR, xh int64
	var xi, xj, ah, xk, CZ, a9, jS, q, xl, xm, jT, xn, K, jU, eW, xo int64
	var cf, eX, jV, xp, xq, C0, xr, C1, xs, xt, jW, xu, C2, xv, jX, xw int64
	var jY, xx, C3, C4, C5, C6, jZ, xy, C7, C8, j0, xz, xA, eY, C9, Da int64
	var j1, xB, Db, Dc, Dd, De, xC, eZ, xD, Df, xE, Dg, xF, xG, j2, xH int64
	var Dh, xI, j3, j4, xJ, L, j5, e0, xK, cg, e1, j6, xL, xM, Di, xN int64
	var Dj, xO, xP, j7, xQ, Dk, xR, j8, xS, j9, xT, Dl, Dm, Dn, Do, ka int64
	var xU, Dp, Dq, kb, xV, xW, e2, Dr, Ds, kc, xX, Dt, Du, Dv, Dw, xY int64
	var e3, xZ, Dx, x0, Dy, x1, x2, kd, x3, Dz, x4, ke, N, kf, e4, x5 int64
	var ch, e5, kg, x6, x7, DA, x8, DB, x9, ya, kh, yb, DC, yc, ki, yd int64
	var kj, ye, DD, DE, DF, DG, kk, yf, DH, DI, kl, yg, yh, e6, DJ, DK int64
	var km, yi, DL, DM, DN, DO, yj, e7, yk, DP, yl, DQ, ym, yn, kn, yo int64
	var DR, yp, ko, kp, kq, kr, yq, yr, ys, yt, e8, yu, yv, ks, kt, yw int64
	var yx, yy, ku, kv, yz, yA, yB, DS, yC, yD, DT, yE, yF, kw, yG, DU int64
	var yH, kx, ky, yI, yJ, yK, DV, yL, yM, DW, yN, yO, kz, yP, DX, yQ int64
	var kA, kB, yR, yS, yT, DY, yU, yV, DZ, yW, yX, kC, yY, D0, yZ, kD int64
	var kE, y0, D1, y1, D2, y2, y3, y4, D3, y5, y6, D4, y7, y8, kF, y9 int64
	var D5, za, kG, kH, zb, zc, zd, D6, ze, zf, D7, zg, zh, kI, zi, D8 int64
	var zj, kJ, kK, zk, zl, zm, D9, zn, zo, Ea, zp, zq, kL, zr, Eb, zs int64
	var kM, kN, zt int64
	var zu float64
	_, _, _ = zy, zH, zV
	zv = m.G0
	n = zv - 32
	m.G0 = n
	CV = int64(uint64(base.I64_reinterpret_f64(l0)) >> 63)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(CV)
	if base.F64_eq(l0, float64(0)) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l1
	CW = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = CW
	zx = m.G0
	B = zx - 32
	m.G0 = B
	zu = base.F64_abs(l0)
	eJ = base.I64_reinterpret_f64(zu)
	b9 = eJ & 4503599627370495
	wx = b9 | 4503599627370496
	kP = base.I32_wrap_i64(int64(uint64(eJ)>>52))&2047 - 1075
	kQ = n + 8
	CX = *(*int64)(unsafe.Add(a, uint32(kQ)))
	eK = eJ & 9218868437227405312
	if eK == 0 {
		goto aJ
	}
	e9 = kP
	wz = wx
aK:
	wA = wz << 11
	zy = base.B2i32(eK == 0)
	if eK == 0 {
		goto aL
	}
	jD = wx
aM:
	wB = 1
	wC = jD << (uint(wB) % 64)
	if eK == 0 {
		goto aN
	}
	fa = kP
aO:
	kR = fa - 1
	jE = wC | wB
	kS = kR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = kS - 10
	eL = jE << 10
	if uint64(jE) < 17592186044416 {
		jE = eL
		kS = fb
		goto aP
	}
	if 0 <= eL {
		goto aQ
	}
	jG = eL
	kV = fb
aR:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = kW
	jH = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = jH
	zz = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-e9), float64(0.30102999566398114))))+347, int32(8))
	fc = zz << 4
	zA = int32(*(*int16)(unsafe.Add(a, uint32(fc)+uint32(_consts[84]))))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = zA
	kX = B + 16
	CY = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(kX))) = CY
	zB = int32(*(*int16)(unsafe.Add(a, uint32(fc)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(kX)+8)) = zB
	*(*int32)(unsafe.Add(a, uint32(l4))) = kW
	wE = *(*int64)(unsafe.Add(a, uint32(B)+16))
	eM = 4294967295
	a6 = wE & eM
	a7 = 32
	jI = int64(uint64(jG) >> (uint(a7) % 64))
	wF = a6 * jI
	wG = int64(uint64(wF) >> (uint(a7) % 64))
	aA = int64(uint64(wE) >> (uint(a7) % 64))
	wH = jG & eM
	wI = aA * wH
	wJ = int64(uint64(wI) >> (uint(a7) % 64))
	wK = wG + wJ
	wL = aA * jI
	jJ = int64(uint64(wF&eM+int64(uint64(wH*a6)>>(uint(a7)%64))+wI&eM+2147483648) >> (uint(a7) % 64))
	wM = wK + wL + jJ
	kY = base.B2i32(b9 == jH) & base.B2i32(eJ&9214364837600034816 != jH)
	if kY != 0 {
		goto aS
	}
	wN = wC
aT:
	if kY != 0 {
		goto aU
	}
	kZ = kR
aV:
	wO = (wN - 1) << (uint(base.I64_extend_i32_u(kZ-kV)) % 64)
	z = 32
	wP = int64(uint64(wO) >> (uint(z) % 64))
	wQ = a6 * wP
	eN = 4294967295
	wR = wO & eN
	wS = aA * wR
	wT = int64(uint64(wQ)>>(uint(z)%64)) + int64(uint64(wS)>>(uint(z)%64))
	wU = wP * aA
	wV = 2147483648
	wW = int64(uint64(wQ&eN+int64(uint64(wR*a6)>>(uint(z)%64))+wS&eN+wV) >> (uint(z) % 64))
	wX = wM - (wT + wU + wW)
	wY = 2
	eO = wX + wY
	ca = 1
	jK = wM + ca
	wZ = 4294965248
	w0 = wA & wZ
	w1 = aA * w0
	w2 = int64(uint64(w1) >> (uint(z) % 64))
	jL = int64(uint64(wA) >> (uint(z) % 64))
	w3 = a6 * jL
	w4 = int64(uint64(w3) >> (uint(z) % 64))
	w5 = jL * aA
	w6 = int64(uint64(w1&wZ+int64(uint64(w0*a6)>>(uint(z)%64))+w3&eN+wV) >> (uint(z) % 64))
	jM = jK - (w2 + (w4 + w5) + w6)
	eP = jM + ca
	jN = jM - ca
	w7 = w4 + w2 + w6
	zC = *(*int32)(unsafe.Add(a, uint32(B)+24))
	k0 = zC + e9
	cb = base.I64_extend_i32_u(-53 - k0)
	A = ca << (uint(cb) % 64)
	w8 = A - ca
	cc = jK & w8
	k1 = (k0*1233 + 145494) >> 12
	k2 = k1 + 1
	k3 = base.I32_wrap_i64(int64(uint64(jK) >> (uint(cb) % 64)))
	zD = *(*int32)(unsafe.Add(a, uint32(k2<<2)+uint32(_consts[87])))
	if uint32(k3) < uint32(zD) {
		goto aW
	}
	ba = k2
aX:
	zE = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[87])))
	ci = base.I32_wrap_i64(CX)
	fd = ba
	fe = k3
	ff = 0
	ai = zE
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fd <= 0 {
		goto aZ
	}
	zK = *(*int32)(unsafe.Add(a, uint32(l4)))
	lb = base.I32_div_u_s(fe, ai)
	zL = lb + 48
	*(*uint8)(unsafe.Add(a, uint32(ci+zK))) = uint8(zL)
	lc = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = lc + 1
	ld = fe - lb*ai
	a8 = base.I64_extend_i32_u(ld) << (uint(cb) % 64)
	aB = a8 + cc
	if uint64(aB) < uint64(eO) {
		goto a0
	}
	zO = base.I32_div_u_s(ai, int32(10))
	cl = ff
	fg = zO
X:
	lg = fd - 1
	if uint64(eO) <= uint64(aB) {
		fd = lg
		fe = ld
		ff = cl
		ai = fg
		goto aY
	}
	lh = lg
	li = cl
a1:
	lj = 0
	if li == lj {
		lk = lj
		goto a2
	}
	zP = *(*int32)(unsafe.Add(a, uint32(kQ)))
	zQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	zR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = zQ + (lh - zR)
	zS = *(*int32)(unsafe.Add(a, uint32(l4)))
	zT = 0
	*(*uint8)(unsafe.Add(a, uint32(zP+zS))) = uint8(zT)
	lk = 1
a2:
	m.G0 = B + 32
	if lk != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l1
	CZ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = CZ
	zU = m.G0
	c = zU - 2096
	m.G0 = c
	a9 = base.I64_reinterpret_f64(zu)
	jS = a9 & 4503599627370495
	zV = base.B2i32(a9&9218868437227405312 == 0)
	if a9&9218868437227405312 == 0 {
		goto a3
	}
	q = jS | 4503599627370496
a4:
	xl = 0
	if a9&9218868437227405312 == 0 {
		goto a5
	}
	o = base.I32_wrap_i64(int64(uint64(a9)>>52))&2047 - 1075
a6:
	if q&4503599627370496 == 0 {
		goto a7
	}
	ll = o
a8:
	l = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(base.F64_mul(base.F64_convert_i32_s(ll+52), float64(0.30102999566398114)), float64(-1e-10))))
	lm = 0
	if base.B2i32(l^-1 <= lm)|1 == lm {
		goto a9
	}
	xm = q & 1
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1572)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bc
	if bc <= o {
		goto ba
	}
	if 0 <= l {
		goto bb
	}
	e = c + 1572
	an = 0
	aN = an - l
	if aN == an {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	pQ = 10
	pR = an
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = aN + pR
	pS = 1
	aO = int32(uint32(pQ) >> (uint(pS) % 32))
	if aO&pS == 0 {
		pQ = aO
		pR = gJ
		goto bd
	}
	gK = base.I32_clz(aO)
	if 3555 < (32-gK)*aN {
		goto l
	}
	dd = 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd <= aN {
		dd = dd << 1
		goto be
	}
	N = base.I64_extend_i32_u(aO)
	pT = dd >> 2
	if pT == 0 {
		goto bf
	}
	gL = an
	gM = pT
	kf = N
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = kf * kf
	if aN&gM != 0 {
		goto bh
	}
	de = gL
	ch = e4
bi:
	df = gM >> 1
	if df == 0 {
		gN = de
		dg = df
		e5 = ch
		goto Y
	}
	if uint64(ch) < 4294967296 {
		gL = de
		gM = df
		kf = ch
		goto bg
	}
	gN = de
	dg = df
	e5 = ch
Y:
	if base.B2i32(e5 == 0) == 0 {
		goto bj
	}
	t = an
bk:
	if gN&1 == 0 {
		ao = t
		goto a
	}
	switch aO {
	case 0:
		goto bl
	case 1:
		ao = t
		goto a
	default:
	}
	if t&65535 == 0 {
		goto bm
	}
	gQ = base.I32_extend16_s(t)
	if gQ <= 0 {
		ao = t
		goto a
	}
	pW = c + 1576
	if t&65535 == 1 {
		goto bn
	}
	bt = c + 1580
	pX = 0
	x7 = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = bt - 4
	DA = int64(*(*uint32)(unsafe.Add(a, uint32(pY))))
	x8 = DA*N + x7
	pZ = 268435455
	*(*int32)(unsafe.Add(a, uint32(pY))) = base.I32_wrap_i64(x8) & pZ
	DB = int64(*(*uint32)(unsafe.Add(a, uint32(bt))))
	x9 = 28
	ya = DB*N + int64(uint64(x8)>>(uint(x9)%64))
	*(*int32)(unsafe.Add(a, uint32(bt))) = base.I32_wrap_i64(ya) & pZ
	kh = int64(uint64(ya) >> (uint(x9) % 64))
	gR = pX + 2
	if gQ&32766 != gR {
		bt = bt + 8
		pX = gR
		x7 = kh
		goto bo
	}
	if t&1 == 0 {
		ki = kh
		goto bp
	}
	p0 = gR
	yb = kh
bq:
	p1 = pW + p0<<2
	DC = int64(*(*uint32)(unsafe.Add(a, uint32(p1))))
	yc = DC*N + yb
	*(*int32)(unsafe.Add(a, uint32(p1))) = base.I32_wrap_i64(yc) & 268435455
	ki = int64(uint64(yc) >> 28)
bp:
	if ki == 0 {
		ao = t
		goto a
	}
	if 128 <= uint32(t&65535) {
		goto l
	}
	p2 = t + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p2)
	*(*uint32)(unsafe.Add(a, uint32(pW+gQ<<2))) = uint32(ki)
	ao = p2
a:
	if dg != 0 {
		goto br
	}
	bv = ao
bs:
	qL = bv & 65535
	if qL == 0 {
		goto t
	}
	qM = base.I32_div_s(gJ, int32(28))
	A2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	A3 = qM + A2
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(A3)
	dw = base.I32_extend16_s(bv)
	if 128 <= dw {
		goto l
	}
	if dw <= 0 {
		goto t
	}
	qN = 28
	dx = gJ - qM*qN
	g0 = qN - dx
	qO = c + 1576
	dy = 0
	if qL != 1 {
		goto bt
	}
	qV = dy
	qW = dy
bu:
	qX = qO + qV<<2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = int32(int64(qY<<(uint(dx)%32))+int64(qW)) & 268435455
	g3 = int32(uint32(qY) >> (uint(g0) % 32))
bv:
	if g3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(qO+dw<<2))) = g3
	qZ = bv + 1
bw:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(qZ)
t:
	dz = c + 24
	q0 = 0
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint16)(unsafe.Add(a, uint32(dz)+2)) = uint16(A4)
	aS = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	if aS <= q0 {
		goto Z
	}
	if 4 <= uint32(aS) {
		goto bx
	}
	q7 = q0
by:
	q8 = q7<<2 + 4
	g5 = dz + q8
	g6 = e + q8
	q9 = aS & 3
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = A9
	ra = 4
	rb = q9 - 1
	if rb != 0 {
		g5 = g5 + ra
		g6 = g6 + ra
		q9 = rb
		goto bz
	}
Z:
	*(*uint16)(unsafe.Add(a, uint32(dz))) = uint16(aS)
	dD = c + 540
	rc = 0
	Ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(Ba)
	aT = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	if aT <= rc {
		goto aa
	}
	if 4 <= uint32(aT) {
		goto bA
	}
	rj = rc
bB:
	rk = rj<<2 + 4
	g8 = dD + rk
	g9 = e + rk
	rl = aT & 3
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = Bf
	rm = 4
	rn = rl - 1
	if rn != 0 {
		g8 = g8 + rm
		g9 = g9 + rm
		rl = rn
		goto bC
	}
aa:
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(aT)
	ro = 0
	if uint64(q) <= 1 {
		goto bD
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	rp = 0
	if base.B2i32(C == rp)|base.B2i32(C <= rp) != 0 {
		goto h
	}
	kp = q & 4294967295
	kq = int64(uint64(q)>>28) & 68719476720
	if C == 1 {
		goto bE
	}
	kr = 0
	bx = c + 1580
	rq = ro
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = bx - 4
	yq = int64(*(*uint32)(unsafe.Add(a, uint32(rr))))
	yr = 268435455
	ys = kp*yq + kr&yr
	rs = 268435455
	*(*int32)(unsafe.Add(a, uint32(rr))) = base.I32_wrap_i64(ys) & rs
	yt = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	e8 = 28
	yu = kq*yq + int64(uint64(kr)>>(uint(e8)%64)) + int64(uint64(ys)>>(uint(e8)%64))
	yv = kp*yt + yu&yr
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.I32_wrap_i64(yv) & rs
	ks = yt*kq + int64(uint64(yu)>>(uint(e8)%64)) + int64(uint64(yv)>>(uint(e8)%64))
	ha = rq + 2
	if C&32766 != ha {
		kr = ks
		bx = bx + 8
		rq = ha
		goto bF
	}
	if C&1 == 0 {
		ku = ks
		goto bG
	}
	kt = ks
	rt = ha
bH:
	ru = c + 1576 + rt<<2
	yw = int64(*(*uint32)(unsafe.Add(a, uint32(ru))))
	yx = kp*yw + kt&268435455
	*(*int32)(unsafe.Add(a, uint32(ru))) = base.I32_wrap_i64(yx) & 268435455
	yy = 28
	ku = yw*kq + int64(uint64(kt)>>(uint(yy)%64)) + int64(uint64(yx)>>(uint(yy)%64))
bG:
	if ku == 0 {
		goto h
	}
	rv = 128
	if uint32(C) <= uint32(rv) {
		goto bI
	}
	rw = C
bJ:
	kv = ku
	hb = C<<2 + e + 4
	hc = C
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rw&65535 != hc {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = n + 32
	m.StepsLeft = b
	return
aI:
	zw = 48
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(zw)
	kO = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = kO
	*(*int32)(unsafe.Add(a, uint32(l5))) = kO
	goto s
aJ:
	wy = base.I64_clz(b9)
	e9 = -1063 - base.I32_wrap_i64(wy)
	wz = b9 << (uint(52-(wy^63)) % 64)
	goto aK
aL:
	jD = b9
	goto aM
aN:
	fa = -1074
	goto aO
aQ:
	wD = eL
	kT = fb
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = kT - 1
	jF = wD << 1
	if 0 <= jF {
		wD = jF
		kT = kU
		goto bM
	}
	jG = jF
	kV = kU
	goto aR
aS:
	wN = jD << 2
	goto aT
aU:
	kZ = fa - 2
	goto aV
aW:
	ba = k1
	goto aX
aZ:
	k4 = ba >> 31 & ba
	w9 = cc
	eQ = 1
	xa = eO
	k5 = ff
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zF = *(*int32)(unsafe.Add(a, uint32(l4)))
	jO = 10
	xb = w9 * jO
	zG = base.I32_wrap_i64(int64(uint64(xb)>>(uint(cb)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(ci+zF))) = uint8(zG)
	k6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k6 + 1
	eR = eQ * jO
	ag = xa * jO
	p = xb & w8
	zH = base.B2i32(uint64(ag) <= uint64(p))
	if uint64(ag) <= uint64(p) {
		cj = k5
		goto ab
	}
	xc = eR * jM
	eS = xc + eR
	k7 = base.B2i32(uint64(ag-p) < uint64(A))
	if uint64(ag-p) < uint64(A) {
		goto bO
	}
	cd = xc - eR
	if uint64(cd) <= uint64(p) {
		J = p
		bb = k7
		goto m
	}
	k8 = k6 + ci
	eT = p
	eU = 0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = eT + A
	if base.B2i32(uint64(ce) < uint64(cd))|base.B2i32(uint64(eT+(A-cd)) <= uint64(eU+(cd-p))) == 0 {
		goto bQ
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	zJ = zI - 1
	*(*uint8)(unsafe.Add(a, uint32(k8))) = uint8(zJ)
	xd = eU + (ag - (p + A))
	k9 = base.B2i32(uint64(xd) < uint64(A))
	if uint64(cd) <= uint64(ce) {
		J = ce
		bb = k9
		goto m
	}
	if uint64(A) <= uint64(xd) {
		eT = ce
		eU = eU - A
		goto bP
	}
	J = ce
	bb = k9
m:
	if base.B2i32(uint64(eS) <= uint64(J))|bb == 0 {
		goto bR
	}
bS:
	cj = base.B2i32(uint64(eQ*20) <= uint64(J)) & base.B2i32(uint64(J) <= uint64(eQ*-40+ag))
ab:
	la = k4 - 1
	if uint64(ag) <= uint64(p) {
		k4 = la
		w9 = p
		eQ = eR
		xa = ag
		k5 = cj
		goto bN
	}
	lh = la
	li = cj
	goto a1
bO:
	J = p
	bb = k7
	goto m
bQ:
	J = eT
	bb = 0
	goto m
bR:
	xe = J + A
	if base.B2i32(uint64(xe) < uint64(eS))|base.B2i32(uint64(xe-eS) < uint64(eS-J)) != 0 {
		cj = 0
		goto ab
	}
	goto bS
a0:
	xf = eO - aB
	v = base.I64_extend_i32_u(ai) << (uint(cb) % 64)
	le = base.B2i32(uint64(xf) < uint64(v))
	if uint64(jN) <= uint64(aB) {
		ck = le
		ah = aB
		goto u
	}
	if uint64(xf) < uint64(v) {
		ck = le
		ah = aB
		goto u
	}
	lf = lc + ci
	xg = cc + v
	eV = wK + jJ + wL
	jP = xg
	jQ = cc
	jR = v + (w7 + cc + aA*(jL-jI) - wG - wJ - jJ)
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = jP + a8
	if base.B2i32(uint64(eV+(0-(w7+w5)-aB)) < uint64(a8+jR))&base.B2i32(uint64(jN) <= uint64(xh)) != 0 {
		goto bU
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	zN = zM - 1
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(zN)
	xi = jQ + v
	xj = eV + (2 - (wW + wT + wU) - (xg + a8))
	if uint64(xh) < uint64(jN) {
		goto bV
	}
bW:
	ck = base.B2i32(uint64(xj) < uint64(v))
	ah = xi + a8
u:
	if base.B2i32(uint64(eP) <= uint64(ah))|ck == 0 {
		goto bX
	}
bY:
	cl = base.B2i32(uint64(ah) <= uint64(wX-wY)) & base.B2i32(1 < uint64(ah))
	fg = ai
	goto X
bU:
	ck = 0
	ah = jQ + a8
	goto u
bV:
	if uint64(v) <= uint64(xj) {
		eV = eV - v
		jP = jP + v
		jQ = xi
		jR = v + jR
		goto bT
	}
	goto bW
bX:
	xk = ah + v
	if base.B2i32(uint64(xk) < uint64(eP))|base.B2i32(uint64(xk-eP) < uint64(eP-ah)) != 0 {
		cl = 0
		fg = ai
		goto X
	}
	goto bY
a3:
	q = jS
	goto a4
ac:
	m.G0 = c + 2096
	CT = *(*int32)(unsafe.Add(a, uint32(l4)))
	CU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+CT))) = uint8(CU)
	goto s
a5:
	o = -1074
	goto a6
a7:
	ll = o - base.I32_wrap_i64(base.I64_clz(q&4503599627370495)) + 11
	goto a8
a9:
	zW = *(*int32)(unsafe.Add(a, uint32(n)))
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(zW))) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(l4))) = fh
	*(*int32)(unsafe.Add(a, uint32(l5))) = fh
	goto ac
v:
	if base.B2i32(jS == xl)&base.B2i32(a9&9214364837600034816 != xl) != 0 {
		goto bZ
	}
b0:
	hH = c + 1572
	hI = c + 1056
	By = int32(*(*uint16)(unsafe.Add(a, uint32(hH)+2)))
	Bz = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	hJ = hH
	hK = c + 24
	hL = By
	hM = Bz
	dR = hJ
	bE = hK
	s0 = hL
	s1 = hM
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = base.I32_extend16_s(s0)
	aU = int32(*(*int16)(unsafe.Add(a, uint32(bE)+2)))
	bG = base.I32_extend16_s(s1) + bF
	s2 = int32(*(*int16)(unsafe.Add(a, uint32(bE))))
	hN = s2 + aU
	if bG < hN {
		hJ = bE
		hK = dR
		hL = aU
		hM = s2
		dR = hJ
		bE = hK
		s0 = hL
		s1 = hM
		goto b1
	}
	s3 = 1
	dS = int32(*(*int16)(unsafe.Add(a, uint32(hI)+2)))
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(hI))))
	ap = dS + s4
	if bG+s3 < ap {
		goto b2
	}
	if ap < bG {
		hX = s3
		goto ad
	}
	if hN <= bF {
		goto b3
	}
b4:
	BA = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+2)))
	if aU < bF {
		goto b5
	}
	s5 = BA
b6:
	s6 = base.I32_extend16_s(s5)
	if dS < s6 {
		goto b7
	}
	hO = s6
b8:
	if ap <= hO {
		goto b9
	}
	dT = 2
	s7 = ap << (uint(dT) % 32)
	ac = ap
	hP = dR + s7 - bF<<(uint(dT)%32)
	hQ = hI + s4<<(uint(dT)%32)
	hR = bE + s7 - aU<<(uint(dT)%32)
	s8 = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac <= bF {
		hS = 0
		goto ae
	}
	if bG < ac {
		hS = 0
		goto ae
	}
	BB = *(*int32)(unsafe.Add(a, uint32(hP)))
	hS = BB
ae:
	if ac <= aU {
		hT = 0
		goto af
	}
	if hN < ac {
		hT = 0
		goto af
	}
	BC = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = BC
af:
	if base.B2i32(ac <= dS)|base.B2i32(ap < ac) != 0 {
		goto cb
	}
	BD = *(*int32)(unsafe.Add(a, uint32(hQ)))
	s9 = BD
cc:
	hU = s9 + s8
	hV = hS + hT
	if uint32(hU) < uint32(hV) {
		goto cd
	}
	ta = hU - hV
	if 1 < uint32(ta) {
		goto ce
	}
	hW = 4
	tb = ac - 1
	if hO < tb {
		ac = tb
		hP = hP - hW
		hQ = hQ - hW
		hR = hR - hW
		s8 = ta << 28
		goto ca
	}
	if hU != hV {
		goto cf
	}
	tc = 0
cg:
	hX = tc
ad:
	aV = hX
n:
	td = base.I32_wrap_i64(xm)
	if td == 0 {
		goto ch
	}
	if aV <= 0 {
		goto ag
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l + 1
ah:
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	d4 = c + 540
	d5 = c + 24
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(d4)+2)))
	tT = int32(*(*int16)(unsafe.Add(a, uint32(d4))))
	bM = d6 + tT
	bN = int32(*(*int16)(unsafe.Add(a, uint32(d5)+2)))
	BN = int32(*(*int16)(unsafe.Add(a, uint32(d5))))
	ih = bN + BN
	if bM < ih {
		goto cj
	}
	if bM <= ih {
		goto ck
	}
cl:
	bO = 1
w:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = tY
	if xm == 0 {
		goto cm
	}
	il = tY
cn:
	im = td ^ 1
	if bO != 0 {
		goto co
	}
	tZ = d4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + 1572
	aX = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	y = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	t0 = aX + y
	h = c + 1056
	bP = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	t1 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	t2 = bP + t1
	if t0 < t2 {
		aw = 0
		goto b
	}
	if aX <= bP {
		goto cp
	}
	in = aX - bP
	d8 = in + y
	if 128 < d8 {
		goto cq
	}
	if y <= 0 {
		goto ai
	}
	io = y & 3
	if io != 0 {
		goto cr
	}
	iq = y
cs:
	if uint32(y) < 4 {
		goto ai
	}
	ir = 2
	at = iq<<(uint(ir)%32) + d - 12
	t5 = iq + 4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = at + (aX<<(uint(ir)%32) - bP<<(uint(ir)%32))
	t6 = 12
	BR = *(*int32)(unsafe.Add(a, uint32(at+t6)))
	*(*int32)(unsafe.Add(a, uint32(ea+t6))) = BR
	t7 = 8
	BS = *(*int32)(unsafe.Add(a, uint32(at+t7)))
	*(*int32)(unsafe.Add(a, uint32(ea+t7))) = BS
	eb = 4
	BT = *(*int32)(unsafe.Add(a, uint32(at+eb)))
	*(*int32)(unsafe.Add(a, uint32(ea+eb))) = BT
	BU = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = BU
	t8 = t5 - eb
	if eb < t8 {
		at = at - 16
		t5 = t8
		goto ct
	}
ai:
	t9 = in << 2
	if t9 != 0 {
		goto cu
	}
cv:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(d8)
	ua = aX - in
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ua)
	ub = base.I32_extend16_s(d8)
	uc = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	BV = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	is = ub
	ud = d8
	ue = uc + BV
	uf = uc
	ug = ub + base.I32_extend16_s(ua)
cw:
	uh = 0
	if ue < ug {
		goto cx
	}
	uD = is
	eg = ud
	ix = uh
	iy = uf
cy:
	uE = 2
	eh = *(*int32)(unsafe.Add(a, uint32(h+iy<<(uint(uE)%32))))
	uF = d + uD<<(uint(uE)%32)
	ei = *(*int32)(unsafe.Add(a, uint32(uF)))
	if iy == 1 {
		goto cz
	}
	aY = base.I32_div_u_s(ei, eh+1)
	if aY <= 2 {
		goto cA
	}
	B6 = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	B7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	uL = B6 - B7
	iA = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	if iA <= 0 {
		goto cB
	}
	ek = d + uL<<2 + 4
	uM = 0
	iB = c + 1060
	uN = iA
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	D2 = int64(*(*uint32)(unsafe.Add(a, uint32(iB))))
	y2 = base.I64_extend_i32_u(uM) + D2*base.I64_extend_i32_u(aY)
	uO = 268435455
	uP = B8 - base.I32_wrap_i64(y2)&uO
	*(*int32)(unsafe.Add(a, uint32(ek))) = uP & uO
	uQ = base.I32_wrap_i64(int64(uint64(y2)>>28)) + int32(uint32(uP)>>31)
	uR = 4
	uS = uN - 1
	if uS != 0 {
		ek = ek + uR
		uM = uQ
		iB = iB + uR
		uN = uS
		goto cC
	}
	uT = uQ
cD:
	iC = uL + iA
	bS = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if iC < bS {
		goto cE
	}
cF:
	if 0 < bS {
		goto cG
	}
	if bS != 0 {
		goto i
	}
cH:
	Cb = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(Cb)
i:
	uZ = aY + ix
	if uint32(ei) < uint32((aY+1)*eh) {
		aw = uZ
		goto b
	}
	en = uZ
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	u0 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	bT = eo + u0
	bU = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	Cc = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	iE = bU + Cc
	if bT < iE {
		goto y
	}
	if iE < bT {
		aw = en
		goto b
	}
	u1 = 2
	if bU < eo {
		goto cJ
	}
	u2 = eo
cK:
	au = bT
	iF = d + (bT<<(uint(u1)%32) - bU<<(uint(u1)%32))
	iG = h + u0<<2
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au <= u2 {
		goto y
	}
	u3 = 0
	if au <= eo {
		ep = u3
		goto aj
	}
	if bT < au {
		ep = 0
		goto aj
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(iG)))
	ep = Cd
aj:
	if base.B2i32(au <= bU)|base.B2i32(iE < au) == 0 {
		goto cM
	}
	iH = u3
cN:
	if uint32(ep) < uint32(iH) {
		goto y
	}
	u4 = 4
	if uint32(ep) <= uint32(iH) {
		au = au - 1
		iF = iF - u4
		iG = iG - u4
		goto cL
	}
	aw = en
b:
	vB = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = vB + 1
	Cu = aw&65535 + 48
	*(*uint8)(unsafe.Add(a, uint32(vB+d3))) = uint8(Cu)
	a0 = c + 540
	ex = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	vC = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	bY = ex + vC
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(a0)+2)))
	Cv = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	iS = bZ + Cv
	if bY < iS {
		goto cO
	}
	if bY <= iS {
		goto cP
	}
cQ:
	a1 = 1
z:
	Cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	Cz = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	iW = d
	iX = tZ
	iY = Cy
	iZ = Cz
	ez = iW
	b0 = iX
	vH = iY
	vI = iZ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = base.I32_extend16_s(vH)
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(b0)+2)))
	b2 = base.I32_extend16_s(vI) + b1
	vJ = int32(*(*int16)(unsafe.Add(a, uint32(b0))))
	i0 = vJ + a2
	if b2 < i0 {
		iW = b0
		iX = ez
		iY = a2
		iZ = vJ
		ez = iW
		b0 = iX
		vH = iY
		vI = iZ
		goto cR
	}
	vK = 1
	eA = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	vL = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	ay = eA + vL
	if b2+vK < ay {
		goto cS
	}
	if ay < b2 {
		ja = vK
		goto ak
	}
	if i0 <= b1 {
		goto cT
	}
cU:
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+2)))
	if a2 < b1 {
		goto cV
	}
	vM = CA
cW:
	vN = base.I32_extend16_s(vM)
	if eA < vN {
		goto cX
	}
	i1 = vN
cY:
	if ay <= i1 {
		goto cZ
	}
	eB = 2
	vO = ay << (uint(eB) % 32)
	ae = ay
	i2 = ez + vO - b1<<(uint(eB)%32)
	i3 = h + vL<<(uint(eB)%32)
	i4 = b0 + vO - a2<<(uint(eB)%32)
	vP = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae <= b1 {
		i5 = 0
		goto al
	}
	if b2 < ae {
		i5 = 0
		goto al
	}
	CB = *(*int32)(unsafe.Add(a, uint32(i2)))
	i5 = CB
al:
	if ae <= a2 {
		i6 = 0
		goto am
	}
	if i0 < ae {
		i6 = 0
		goto am
	}
	CC = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = CC
am:
	if base.B2i32(ae <= eA)|base.B2i32(ay < ae) != 0 {
		goto c1
	}
	CD = *(*int32)(unsafe.Add(a, uint32(i3)))
	vQ = CD
c2:
	i7 = vQ + vP
	i8 = i5 + i6
	if uint32(i7) < uint32(i8) {
		goto c3
	}
	vR = i7 - i8
	if 1 < uint32(vR) {
		goto c4
	}
	i9 = 4
	vS = ae - 1
	if i1 < vS {
		ae = vS
		i2 = i2 - i9
		i3 = i3 - i9
		i4 = i4 - i9
		vP = vR << 28
		goto c0
	}
	if i7 != i8 {
		goto c5
	}
	vT = 0
c6:
	ja = vT
ak:
	a3 = ja
o:
	CE = base.B2i32(a1 < im)
	if CE|base.B2i32(il < a3) != 0 {
		goto c7
	}
	y3 = 0
	eC = 0
	G = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if base.B2i32(G == eC)|base.B2i32(G <= eC) != 0 {
		goto A
	}
	if G != 1 {
		goto c8
	}
	y9 = y3
	vX = eC
c9:
	vY = c + 1576 + vX<<2
	D5 = int64(*(*uint32)(unsafe.Add(a, uint32(vY))))
	za = D5*10 + y9
	*(*int32)(unsafe.Add(a, uint32(vY))) = base.I32_wrap_i64(za) & 268435455
	kG = int64(uint64(za) >> 28)
da:
	if kG == 0 {
		goto A
	}
	vZ = 128
	if uint32(G) <= uint32(vZ) {
		goto db
	}
	v0 = G
dc:
	kH = kG
	jc = G<<2 + d + 4
	jd = G
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jd != v0&65535 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	w = c + 1572
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = fi
	if base.B2i32(q == 0) == fi {
		goto df
	}
dg:
	fk = 0
	O = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	if O == fk {
		goto B
	}
	lp = base.I32_div_s(o, int32(28))
	zX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	zY = lp + zX
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(zY)
	if 128 <= O {
		goto dh
	}
	if O <= 0 {
		goto B
	}
	lq = 28
	cm = o - lp*lq
	fl = lq - cm
	lr = c + 1576
	ls = 0
	if O != 1 {
		goto di
	}
	lz = ls
	lA = fk
dj:
	lB = lr + lA<<2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = int32(int64(lC<<(uint(cm)%32))+int64(lz)) & 268435455
	fo = int32(uint32(lC) >> (uint(fl) % 32))
dk:
	if fo == 0 {
		goto B
	}
	zZ = O + 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(zZ)
	*(*int32)(unsafe.Add(a, uint32(lr+O<<2))) = fo
B:
	g = c + 1056
	aC = 0
	if l == aC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	lE = 10
	lF = aC
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = l + lF
	lG = 1
	aD = int32(uint32(lE) >> (uint(lG) % 32))
	if aD&lG == 0 {
		lE = aD
		lF = fp
		goto dm
	}
	fq = base.I32_clz(aD)
	if 3555 < (32-fq)*l {
		goto p
	}
	cn = 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn <= l {
		cn = cn << 1
		goto dn
	}
	K = base.I64_extend_i32_u(aD)
	lH = cn >> 2
	if lH == 0 {
		goto do
	}
	fr = aC
	fs = lH
	jU = K
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = jU * jU
	if l&fs != 0 {
		goto dq
	}
	co = fr
	cf = eW
dr:
	cp = fs >> 1
	if cp == 0 {
		ft = co
		cq = cp
		eX = cf
		goto an
	}
	if uint64(cf) < 4294967296 {
		fr = co
		fs = cp
		jU = cf
		goto dp
	}
	ft = co
	cq = cp
	eX = cf
an:
	if base.B2i32(eX == 0) == 0 {
		goto ds
	}
	r = aC
dt:
	if ft&1 == 0 {
		aj = r
		goto c
	}
	switch aD {
	case 0:
		goto du
	case 1:
		aj = r
		goto c
	default:
	}
	if r&65535 == 0 {
		goto dv
	}
	fw = base.I32_extend16_s(r)
	if fw <= 0 {
		aj = r
		goto c
	}
	lK = c + 1060
	if r&65535 == 1 {
		goto dw
	}
	be = c + 1064
	lL = 0
	xq = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = be - 4
	C0 = int64(*(*uint32)(unsafe.Add(a, uint32(lM))))
	xr = C0*K + xq
	lN = 268435455
	*(*int32)(unsafe.Add(a, uint32(lM))) = base.I32_wrap_i64(xr) & lN
	C1 = int64(*(*uint32)(unsafe.Add(a, uint32(be))))
	xs = 28
	xt = C1*K + int64(uint64(xr)>>(uint(xs)%64))
	*(*int32)(unsafe.Add(a, uint32(be))) = base.I32_wrap_i64(xt) & lN
	jW = int64(uint64(xt) >> (uint(xs) % 64))
	fx = lL + 2
	if fw&32766 != fx {
		be = be + 8
		lL = fx
		xq = jW
		goto dx
	}
	if r&1 == 0 {
		jX = jW
		goto dy
	}
	lO = fx
	xu = jW
dz:
	lP = lK + lO<<2
	C2 = int64(*(*uint32)(unsafe.Add(a, uint32(lP))))
	xv = C2*K + xu
	*(*int32)(unsafe.Add(a, uint32(lP))) = base.I32_wrap_i64(xv) & 268435455
	jX = int64(uint64(xv) >> 28)
dy:
	if jX == 0 {
		aj = r
		goto c
	}
	if 128 <= uint32(r&65535) {
		goto p
	}
	lQ = r + 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(lQ)
	*(*uint32)(unsafe.Add(a, uint32(lK+fw<<2))) = uint32(jX)
	aj = lQ
c:
	if cq != 0 {
		goto dA
	}
	bg = aj
dB:
	mF = bg & 65535
	if mF == 0 {
		goto C
	}
	mG = base.I32_div_s(fp, int32(28))
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	Ae = mG + Ad
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Ae)
	cG = base.I32_extend16_s(bg)
	if 128 <= cG {
		goto p
	}
	if cG <= 0 {
		goto C
	}
	mH = 28
	cH = fp - mG*mH
	fG = mH - cH
	mI = c + 1060
	cI = 0
	if mF != 1 {
		goto dC
	}
	mP = cI
	mQ = cI
dD:
	mR = mI + mP<<2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = int32(int64(mS<<(uint(cH)%32))+int64(mQ)) & 268435455
	fJ = int32(uint32(mS) >> (uint(fG) % 32))
dE:
	if fJ == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(mI+cG<<2))) = fJ
	mT = bg + 1
dF:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(mT)
C:
	mU = 1
	fK = 0
	P = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	if P == fK {
		goto D
	}
	mV = base.I32_div_s(mU, int32(28))
	Af = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	Ag = mV + Af
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Ag)
	if 128 <= P {
		goto dG
	}
	if P <= 0 {
		goto D
	}
	mW = 28
	cJ = mU - mV*mW
	fL = mW - cJ
	mX = c + 1060
	mY = 0
	if P != 1 {
		goto dH
	}
	m5 = mY
	m6 = fK
dI:
	m7 = mX + m6<<2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = int32(int64(m8<<(uint(cJ)%32))+int64(m5)) & 268435455
	fO = int32(uint32(m8) >> (uint(fL) % 32))
dJ:
	if fO == 0 {
		goto D
	}
	Ah = P + 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Ah)
	*(*int32)(unsafe.Add(a, uint32(mX+P<<2))) = fO
D:
	m9 = 1
	fP = 0
	Q = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	if Q == fP {
		goto E
	}
	na = base.I32_div_s(m9, int32(28))
	Ai = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	Aj = na + Ai
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(Aj)
	if 128 <= Q {
		goto dK
	}
	if Q <= 0 {
		goto E
	}
	nb = 28
	cK = m9 - na*nb
	fQ = nb - cK
	nc = c + 1576
	nd = 0
	if Q != 1 {
		goto dL
	}
	nk = nd
	nl = fP
dM:
	nm = nc + nl<<2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = int32(int64(nn<<(uint(cK)%32))+int64(nk)) & 268435455
	fT = int32(uint32(nn) >> (uint(fQ) % 32))
dN:
	if fT == 0 {
		goto E
	}
	Ak = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(Ak)
	*(*int32)(unsafe.Add(a, uint32(nc+Q<<2))) = fT
E:
	ak = c + 24
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	no = 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(no)
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = no
	fU = 0
	R = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
	if R == fU {
		goto F
	}
	np = base.I32_div_s(o, int32(28))
	Al = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	Am = np + Al
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(Am)
	if 128 <= R {
		goto dO
	}
	if R <= 0 {
		goto F
	}
	fV = 28
	cL = o - np*fV
	fW = fV - cL
	nq = c + fV
	nr = 0
	if R != 1 {
		goto dP
	}
	ny = nr
	nz = fU
dQ:
	nA = nq + nz<<2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = int32(int64(nB<<(uint(cL)%32))+int64(ny)) & 268435455
	fZ = int32(uint32(nB) >> (uint(fW) % 32))
dR:
	if fZ == 0 {
		goto F
	}
	An = R + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(An)
	*(*int32)(unsafe.Add(a, uint32(nq+R<<2))) = fZ
F:
	al = c + 540
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	nC = 1
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(nC)
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = nC
	f0 = 0
	S = int32(*(*int16)(unsafe.Add(a, uint32(al))))
	if S == f0 {
		goto G
	}
	nD = base.I32_div_s(o, int32(28))
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	Ap = nD + Ao
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(Ap)
	if 128 <= S {
		goto dS
	}
	if S <= 0 {
		goto G
	}
	nE = 28
	cM = o - nD*nE
	f1 = nE - cM
	nF = c + 544
	nG = 0
	if S != 1 {
		goto dT
	}
	nN = nG
	nO = f0
dU:
	nP = nF + nO<<2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = int32(int64(nQ<<(uint(cM)%32))+int64(nN)) & 268435455
	f4 = int32(uint32(nQ) >> (uint(f1) % 32))
dV:
	if f4 == 0 {
		goto G
	}
	Aq = S + 1
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(Aq)
	*(*int32)(unsafe.Add(a, uint32(nF+S<<2))) = f4
G:
	goto v
df:
	jT = q
	fj = c + 1576
	ln = fi
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = base.I32_wrap_i64(jT) & 268435455
	lo = ln + 1
	xn = int64(uint64(jT) >> 28)
	if base.B2i32(xn == 0) == 0 {
		jT = xn
		fj = fj + 4
		ln = lo
		goto dW
	}
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(lo)
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	bd = c + 1580
	lt = ls
	lu = fk
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = bd - 4
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = 268435455
	*(*int32)(unsafe.Add(a, uint32(lv))) = int32(int64(lt)+int64(lw<<(uint(cm)%32))) & lx
	ly = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = int32(int64(ly<<(uint(cm)%32))+int64(int32(uint32(lw)>>(uint(fl)%32)))) & lx
	fm = int32(uint32(ly) >> (uint(fl) % 32))
	fn = lu + 2
	if O&32766 != fn {
		bd = bd + 8
		lt = fm
		lu = fn
		goto dX
	}
	if O&1 == 0 {
		fo = fm
		goto dk
	}
	lz = fm
	lA = fn
	goto dj
p:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	lD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = lD
	z0 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(z0)
	mT = lD
	goto dF
do:
	ft = aC
	cq = 0
	eX = K
	goto an
dq:
	z1 = base.B2i32(int64(uint64(eW)>>(uint(base.I64_extend_i32_u(fq|32))%64)) != 0)
	if int64(uint64(eW)>>(uint(base.I64_extend_i32_u(fq|32))%64)) != 0 {
		goto dY
	}
	xo = K
dZ:
	co = z1 | fr
	cf = xo * eW
	goto dr
dY:
	xo = 1
	goto dZ
ds:
	fu = c + 1060
	lI = aC
	jV = eX
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = base.I32_wrap_i64(jV) & 268435455
	fv = lI + 1
	xp = int64(uint64(jV) >> 28)
	if base.B2i32(xp == 0) == 0 {
		fu = fu + 4
		lI = fv
		jV = xp
		goto d0
	}
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(fv)
	r = fv
	goto dt
du:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = lJ
	aj = lJ
	goto c
dv:
	aj = 0
	goto c
dw:
	lO = 0
	xu = 0
	goto dz
dA:
	lR = c + 1060
	fy = cq
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = 0
	xw = 0
	i = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	if i <= 64 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bg = Ac
	goto dB
ao:
	if i < aE {
		goto d4
	}
d5:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aE)
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	z8 = z7 << 1
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(z8)
	if 0 < base.I32_extend16_s(aE) {
		goto d6
	}
	if aE&65535 != 0 {
		goto ap
	}
d7:
	Aa = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Aa)
ap:
	if l&fy == 0 {
		goto d
	}
	switch aD {
	case 0:
		goto d8
	case 1:
		goto d
	default:
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aG == 0 {
		goto d
	}
	fE = base.I32_extend16_s(aG)
	if fE <= 0 {
		goto d
	}
	if aG == 1 {
		goto d9
	}
	bf = c + 1064
	mz = 0
	xD = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = bf - 4
	Df = int64(*(*uint32)(unsafe.Add(a, uint32(mA))))
	xE = Df*K + xD
	mB = 268435455
	*(*int32)(unsafe.Add(a, uint32(mA))) = base.I32_wrap_i64(xE) & mB
	Dg = int64(*(*uint32)(unsafe.Add(a, uint32(bf))))
	xF = 28
	xG = Dg*K + int64(uint64(xE)>>(uint(xF)%64))
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.I32_wrap_i64(xG) & mB
	j2 = int64(uint64(xG) >> (uint(xF) % 64))
	fF = mz + 2
	if fE&32766 != fF {
		bf = bf + 8
		mz = fF
		xD = j2
		goto ea
	}
	if aG&1 == 0 {
		j3 = j2
		goto eb
	}
	mC = fF
	xH = j2
ec:
	mD = lR + mC<<2
	Dh = int64(*(*uint32)(unsafe.Add(a, uint32(mD))))
	xI = Dh*K + xH
	*(*int32)(unsafe.Add(a, uint32(mD))) = base.I32_wrap_i64(xI) & 268435455
	j3 = int64(uint64(xI) >> 28)
eb:
	if j3 == 0 {
		goto d
	}
	if 128 <= uint32(aG) {
		goto p
	}
	Ab = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Ab)
	*(*uint32)(unsafe.Add(a, uint32(lR+fE<<2))) = uint32(j3)
d:
	mE = fy >> 1
	if mE != 0 {
		fy = mE
		goto d1
	}
	goto d3
d2:
	aE = i << 1
	if i <= 0 {
		xA = xw
		goto ao
	}
	if 4 <= uint32(i) {
		goto ed
	}
	lY = lS
ee:
	lZ = 2
	l6 = i & 3
	cu = lY<<(uint(lZ)%32) + g + 4
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu+i<<(uint(lZ)%32)))) = z6
	l7 = l6 - 1
	if l7 != 0 {
		l6 = l7
		cu = cu + 4
		goto ef
	}
eg:
	l8 = c + 1060
	l9 = i << 2
	ma = l8 + l9
	mb = g + l9
	fB = mb
	aF = 0
	cv = 1
	jY = xw
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		goto ei
	}
	cw = fB
	cx = mb + 8
	mc = 0
	xx = jY
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = 4
	C3 = int64(*(*uint32)(unsafe.Add(a, uint32(cx-md))))
	C4 = int64(*(*uint32)(unsafe.Add(a, uint32(cw+md))))
	C5 = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	C6 = int64(*(*uint32)(unsafe.Add(a, uint32(cw))))
	jZ = C3*C4 + xx + C5*C6
	me = 8
	cy = mc + 2
	if cv&-2 != cy {
		cw = cw - me
		cx = cx + me
		mc = cy
		xx = jZ
		goto ej
	}
	if cv&1 == 0 {
		j0 = jZ
		goto ek
	}
	mf = cy
	xy = jZ
	mg = aF - cy
el:
	mh = 2
	C7 = int64(*(*uint32)(unsafe.Add(a, uint32(ma+mf<<(uint(mh)%32)))))
	C8 = int64(*(*uint32)(unsafe.Add(a, uint32(ma+mg<<(uint(mh)%32)))))
	j0 = C7*C8 + xy
ek:
	*(*int32)(unsafe.Add(a, uint32(l8+aF<<2))) = base.I32_wrap_i64(j0) & 268435455
	mi = 1
	xz = int64(uint64(j0) >> 28)
	mj = aF + mi
	if i != mj {
		fB = fB + 4
		aF = mj
		cv = cv + mi
		jY = xz
		goto eh
	}
	xA = xz
	goto ao
ed:
	fz = 2
	lT = int32(uint32(i)>>(uint(fz)%32)) & 8191
	cr = lS
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = cr + (g + i<<(uint(fz)%32))
	lU = 4
	ct = g + cr
	z2 = *(*int32)(unsafe.Add(a, uint32(ct+lU)))
	*(*int32)(unsafe.Add(a, uint32(cs+lU))) = z2
	lV = 8
	z3 = *(*int32)(unsafe.Add(a, uint32(ct+lV)))
	*(*int32)(unsafe.Add(a, uint32(cs+lV))) = z3
	lW = 12
	z4 = *(*int32)(unsafe.Add(a, uint32(ct+lW)))
	*(*int32)(unsafe.Add(a, uint32(cs+lW))) = z4
	fA = 16
	z5 = *(*int32)(unsafe.Add(a, uint32(ct+fA)))
	*(*int32)(unsafe.Add(a, uint32(cs+fA))) = z5
	lX = cr + fA
	if lT<<4 != lX {
		cr = lX
		goto em
	}
	if i&3 == 0 {
		goto eg
	}
	lY = lT << (uint(fz) % 32)
	goto ee
ei:
	mf = 0
	xy = jY
	mg = aF
	goto el
d4:
	mk = c + 1060
	fC = 2
	ml = i << (uint(fC) % 32)
	mm = mk + ml
	cz = i - 1
	mn = i - fC
	mo = g + ml
	cA = i
	cB = 0
	eY = xA
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = cA - cz
	if i <= cC {
		eZ = eY
		goto aq
	}
	if (cz-cB)&1 == 0 {
		goto eo
	}
	C9 = int64(*(*uint32)(unsafe.Add(a, uint32(mm+cC<<2))))
	Da = int64(*(*uint32)(unsafe.Add(a, uint32(mm+cz<<(uint(fC)%32)))))
	fD = cC + 1
	j1 = C9*Da + eY
	mp = mn
ep:
	if cB == mn {
		eZ = j1
		goto aq
	}
	mq = 2
	cD = mo + 8 + fD<<(uint(mq)%32)
	cE = mo + mp<<(uint(mq)%32)
	mr = i - fD
	xB = j1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = 4
	Db = int64(*(*uint32)(unsafe.Add(a, uint32(cD-ms))))
	Dc = int64(*(*uint32)(unsafe.Add(a, uint32(cE+ms))))
	Dd = int64(*(*uint32)(unsafe.Add(a, uint32(cD))))
	De = int64(*(*uint32)(unsafe.Add(a, uint32(cE))))
	xC = Db*Dc + xB + Dd*De
	mt = 8
	mu = mr - 2
	if mu != 0 {
		cD = cD + mt
		cE = cE - mt
		mr = mu
		xB = xC
		goto eq
	}
	eZ = xC
aq:
	*(*int32)(unsafe.Add(a, uint32(mk+cA<<2))) = base.I32_wrap_i64(eZ) & 268435455
	mv = 1
	mw = cA + mv
	if mw != aE {
		cA = mw
		cB = cB + mv
		eY = int64(uint64(eZ) >> 28)
		goto en
	}
	goto d5
eo:
	fD = cC
	j1 = eY
	mp = cz
	goto ep
d6:
	cF = aE
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(g+cF&65535<<2)))
	if z9 != 0 {
		goto ap
	}
	mx = 1
	my = cF - mx
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(my)
	if mx < base.I32_extend16_s(cF) {
		cF = my
		goto er
	}
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto d
d9:
	mC = 0
	xH = 0
	goto ec
dC:
	mJ = cI
	mK = cI
	bh = c + 1064
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = bh - 4
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = 268435455
	*(*int32)(unsafe.Add(a, uint32(mL))) = int32(int64(mK)+int64(mM<<(uint(cH)%32))) & mN
	mO = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = int32(int64(mO<<(uint(cH)%32))+int64(int32(uint32(mM)>>(uint(fG)%32)))) & mN
	fH = int32(uint32(mO) >> (uint(fG) % 32))
	fI = mJ + 2
	if cG&32766 != fI {
		mJ = fI
		mK = fH
		bh = bh + 8
		goto es
	}
	if bg&1 == 0 {
		fJ = fH
		goto dE
	}
	mP = fI
	mQ = fH
	goto dD
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	bi = c + 1064
	mZ = mY
	m0 = fK
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = bi - 4
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = 268435455
	*(*int32)(unsafe.Add(a, uint32(m1))) = int32(int64(mZ)+int64(m2<<(uint(cJ)%32))) & m3
	m4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = int32(int64(m4<<(uint(cJ)%32))+int64(int32(uint32(m2)>>(uint(fL)%32)))) & m3
	fM = int32(uint32(m4) >> (uint(fL) % 32))
	fN = m0 + 2
	if P&32766 != fN {
		bi = bi + 8
		mZ = fM
		m0 = fN
		goto et
	}
	if P&1 == 0 {
		fO = fM
		goto dJ
	}
	m5 = fM
	m6 = fN
	goto dI
dK:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	bj = c + 1580
	ne = nd
	nf = fP
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = bj - 4
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = 268435455
	*(*int32)(unsafe.Add(a, uint32(ng))) = int32(int64(ne)+int64(nh<<(uint(cK)%32))) & ni
	nj = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(nj<<(uint(cK)%32))+int64(int32(uint32(nh)>>(uint(fQ)%32)))) & ni
	fR = int32(uint32(nj) >> (uint(fQ) % 32))
	fS = nf + 2
	if Q&32766 != fS {
		bj = bj + 8
		ne = fR
		nf = fS
		goto eu
	}
	if Q&1 == 0 {
		fT = fR
		goto dN
	}
	nk = fR
	nl = fS
	goto dM
dO:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	bk = c + 32
	ns = nr
	nt = fU
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = bk - 4
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = 268435455
	*(*int32)(unsafe.Add(a, uint32(nu))) = int32(int64(ns)+int64(nv<<(uint(cL)%32))) & nw
	nx = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = int32(int64(nx<<(uint(cL)%32))+int64(int32(uint32(nv)>>(uint(fW)%32)))) & nw
	fX = int32(uint32(nx) >> (uint(fW) % 32))
	fY = nt + 2
	if R&32766 != fY {
		bk = bk + 8
		ns = fX
		nt = fY
		goto ev
	}
	if R&1 == 0 {
		fZ = fX
		goto dR
	}
	ny = fX
	nz = fY
	goto dQ
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	bl = c + 548
	nH = nG
	nI = f0
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = bl - 4
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = 268435455
	*(*int32)(unsafe.Add(a, uint32(nJ))) = int32(int64(nH)+int64(nK<<(uint(cM)%32))) & nL
	nM = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(nM<<(uint(cM)%32))+int64(int32(uint32(nK)>>(uint(f1)%32)))) & nL
	f2 = int32(uint32(nM) >> (uint(f1) % 32))
	f3 = nI + 2
	if S&32766 != f3 {
		bl = bl + 8
		nH = f2
		nI = f3
		goto ew
	}
	if S&1 == 0 {
		f4 = f2
		goto dV
	}
	nN = f2
	nO = f3
	goto dU
bb:
	aH = c + 1572
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = f5
	if base.B2i32(q == 0) == f5 {
		goto ex
	}
ey:
	f = c + 1056
	aI = 0
	if l == aI {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	nU = 10
	nV = aI
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = l + nV
	nW = 1
	aJ = int32(uint32(nU) >> (uint(nW) % 32))
	if aJ&nW == 0 {
		nU = aJ
		nV = f7
		goto eA
	}
	f8 = base.I32_clz(aJ)
	if 3555 < (32-f8)*l {
		goto q
	}
	cN = 1
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN <= l {
		cN = cN << 1
		goto eB
	}
	L = base.I64_extend_i32_u(aJ)
	nX = cN >> 2
	if nX == 0 {
		goto eC
	}
	f9 = aI
	ga = nX
	j5 = L
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = j5 * j5
	if l&ga != 0 {
		goto eE
	}
	cO = f9
	cg = e0
eF:
	cP = ga >> 1
	if cP == 0 {
		gb = cO
		cQ = cP
		e1 = cg
		goto ar
	}
	if uint64(cg) < 4294967296 {
		f9 = cO
		ga = cP
		j5 = cg
		goto eD
	}
	gb = cO
	cQ = cP
	e1 = cg
ar:
	if base.B2i32(e1 == 0) == 0 {
		goto eG
	}
	s = aI
eH:
	if gb&1 == 0 {
		am = s
		goto e
	}
	switch aJ {
	case 0:
		goto eI
	case 1:
		am = s
		goto e
	default:
	}
	if s&65535 == 0 {
		goto eJ
	}
	ge = base.I32_extend16_s(s)
	if ge <= 0 {
		am = s
		goto e
	}
	n0 = c + 1060
	if s&65535 == 1 {
		goto eK
	}
	bm = c + 1064
	n1 = 0
	xM = 0
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = bm - 4
	Di = int64(*(*uint32)(unsafe.Add(a, uint32(n2))))
	xN = Di*L + xM
	n3 = 268435455
	*(*int32)(unsafe.Add(a, uint32(n2))) = base.I32_wrap_i64(xN) & n3
	Dj = int64(*(*uint32)(unsafe.Add(a, uint32(bm))))
	xO = 28
	xP = Dj*L + int64(uint64(xN)>>(uint(xO)%64))
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.I32_wrap_i64(xP) & n3
	j7 = int64(uint64(xP) >> (uint(xO) % 64))
	gf = n1 + 2
	if ge&32766 != gf {
		bm = bm + 8
		n1 = gf
		xM = j7
		goto eL
	}
	if s&1 == 0 {
		j8 = j7
		goto eM
	}
	n4 = gf
	xQ = j7
eN:
	n5 = n0 + n4<<2
	Dk = int64(*(*uint32)(unsafe.Add(a, uint32(n5))))
	xR = Dk*L + xQ
	*(*int32)(unsafe.Add(a, uint32(n5))) = base.I32_wrap_i64(xR) & 268435455
	j8 = int64(uint64(xR) >> 28)
eM:
	if j8 == 0 {
		am = s
		goto e
	}
	if 128 <= uint32(s&65535) {
		goto q
	}
	n6 = s + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n6)
	*(*uint32)(unsafe.Add(a, uint32(n0+ge<<2))) = uint32(j8)
	am = n6
e:
	if cQ != 0 {
		goto eO
	}
	bo = am
eP:
	oP = bo & 65535
	if oP == 0 {
		goto H
	}
	oQ = base.I32_div_s(f7, int32(28))
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	AF = oQ + AE
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(AF)
	c6 = base.I32_extend16_s(bo)
	if 128 <= c6 {
		goto q
	}
	if c6 <= 0 {
		goto H
	}
	oR = 28
	c7 = f7 - oQ*oR
	gp = oR - c7
	oS = c + 1060
	c8 = 0
	if oP != 1 {
		goto eQ
	}
	oZ = c8
	o0 = c8
eR:
	o1 = oS + oZ<<2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = int32(int64(o2<<(uint(c7)%32))+int64(o0)) & 268435455
	gs = int32(uint32(o2) >> (uint(gp) % 32))
eS:
	if gs == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(oS+c6<<2))) = gs
	o3 = bo + 1
eT:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o3)
H:
	c9 = 0
	o4 = c9 - o
	T = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	if T == c9 {
		goto I
	}
	o5 = base.I32_div_s(o4, int32(28))
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	AH = o5 + AG
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(AH)
	if 128 <= T {
		goto eU
	}
	if T <= 0 {
		goto I
	}
	o6 = 28
	da = o4 - o5*o6
	gt = o6 - da
	o7 = c + 1060
	o8 = 0
	if T != 1 {
		goto eV
	}
	pf = o8
	pg = c9
eW:
	ph = o7 + pg<<2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = int32(int64(pi<<(uint(da)%32))+int64(pf)) & 268435455
	gw = int32(uint32(pi) >> (uint(gt) % 32))
eX:
	if gw == 0 {
		goto I
	}
	AI = T + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(AI)
	*(*int32)(unsafe.Add(a, uint32(o7+T<<2))) = gw
I:
	pj = 1
	gx = 0
	U = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	if U == gx {
		goto J
	}
	pk = base.I32_div_s(pj, int32(28))
	AJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	AK = pk + AJ
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(AK)
	if 128 <= U {
		goto eY
	}
	if U <= 0 {
		goto J
	}
	pl = 28
	db = pj - pk*pl
	gy = pl - db
	pm = c + 1060
	pn = 0
	if U != 1 {
		goto eZ
	}
	pu = pn
	pv = gx
e0:
	pw = pm + pv<<2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = int32(int64(px<<(uint(db)%32))+int64(pu)) & 268435455
	gB = int32(uint32(px) >> (uint(gy) % 32))
e1:
	if gB == 0 {
		goto J
	}
	AL = U + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(AL)
	*(*int32)(unsafe.Add(a, uint32(pm+U<<2))) = gB
J:
	py = 1
	gC = 0
	V = int32(*(*int16)(unsafe.Add(a, uint32(aH))))
	if V == gC {
		goto K
	}
	pz = base.I32_div_s(py, int32(28))
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	AN = pz + AM
	*(*uint16)(unsafe.Add(a, uint32(aH)+2)) = uint16(AN)
	if 128 <= V {
		goto e2
	}
	if V <= 0 {
		goto K
	}
	pA = 28
	dc = py - pz*pA
	gD = pA - dc
	pB = c + 1576
	pC = 0
	if V != 1 {
		goto e3
	}
	pJ = pC
	pK = gC
e4:
	pL = pB + pK<<2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = int32(int64(pM<<(uint(dc)%32))+int64(pJ)) & 268435455
	gG = int32(uint32(pM) >> (uint(gD) % 32))
e5:
	if gG == 0 {
		goto K
	}
	AO = V + 1
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(AO)
	*(*int32)(unsafe.Add(a, uint32(pB+V<<2))) = gG
K:
	gH = c + 24
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	pN = 1
	*(*uint16)(unsafe.Add(a, uint32(gH))) = uint16(pN)
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = pN
	gI = c + 540
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	pO = 1
	*(*uint16)(unsafe.Add(a, uint32(gI))) = uint16(pO)
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = pO
	goto v
ex:
	j4 = q
	f6 = c + 1576
	nR = f5
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = base.I32_wrap_i64(j4) & 268435455
	nS = nR + 1
	xJ = int64(uint64(j4) >> 28)
	if base.B2i32(xJ == 0) == 0 {
		j4 = xJ
		f6 = f6 + 4
		nR = nS
		goto e6
	}
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(nS)
	goto ey
q:
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	nT = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nT
	Ar = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Ar)
	o3 = nT
	goto eT
eC:
	gb = aI
	cQ = 0
	e1 = L
	goto ar
eE:
	As = base.B2i32(int64(uint64(e0)>>(uint(base.I64_extend_i32_u(f8|32))%64)) != 0)
	if int64(uint64(e0)>>(uint(base.I64_extend_i32_u(f8|32))%64)) != 0 {
		goto e7
	}
	xK = L
e8:
	cO = As | f9
	cg = xK * e0
	goto eF
e7:
	xK = 1
	goto e8
eG:
	gc = c + 1060
	nY = aI
	j6 = e1
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = base.I32_wrap_i64(j6) & 268435455
	gd = nY + 1
	xL = int64(uint64(j6) >> 28)
	if base.B2i32(xL == 0) == 0 {
		gc = gc + 4
		nY = gd
		j6 = xL
		goto e9
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(gd)
	s = gd
	goto eH
eI:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = nZ
	am = nZ
	goto e
eJ:
	am = 0
	goto e
eK:
	n4 = 0
	xQ = 0
	goto eN
eO:
	n7 = c + 1060
	gg = cQ
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n8 = 0
	xS = 0
	j = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	if j <= 64 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	bo = AD
	goto eP
as:
	if j < aK {
		goto fd
	}
fe:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aK)
	Ay = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	Az = Ay << 1
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Az)
	if 0 < base.I32_extend16_s(aK) {
		goto ff
	}
	if aK&65535 != 0 {
		goto at
	}
fg:
	AB = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(AB)
at:
	if l&gg == 0 {
		goto f
	}
	switch aJ {
	case 0:
		goto fh
	case 1:
		goto f
	default:
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aM == 0 {
		goto f
	}
	gm = base.I32_extend16_s(aM)
	if gm <= 0 {
		goto f
	}
	if aM == 1 {
		goto fi
	}
	bn = c + 1064
	oJ = 0
	xZ = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = bn - 4
	Dx = int64(*(*uint32)(unsafe.Add(a, uint32(oK))))
	x0 = Dx*L + xZ
	oL = 268435455
	*(*int32)(unsafe.Add(a, uint32(oK))) = base.I32_wrap_i64(x0) & oL
	Dy = int64(*(*uint32)(unsafe.Add(a, uint32(bn))))
	x1 = 28
	x2 = Dy*L + int64(uint64(x0)>>(uint(x1)%64))
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.I32_wrap_i64(x2) & oL
	kd = int64(uint64(x2) >> (uint(x1) % 64))
	gn = oJ + 2
	if gm&32766 != gn {
		bn = bn + 8
		oJ = gn
		xZ = kd
		goto fj
	}
	if aM&1 == 0 {
		ke = kd
		goto fk
	}
	oM = gn
	x3 = kd
fl:
	oN = n7 + oM<<2
	Dz = int64(*(*uint32)(unsafe.Add(a, uint32(oN))))
	x4 = Dz*L + x3
	*(*int32)(unsafe.Add(a, uint32(oN))) = base.I32_wrap_i64(x4) & 268435455
	ke = int64(uint64(x4) >> 28)
fk:
	if ke == 0 {
		goto f
	}
	if 128 <= uint32(aM) {
		goto q
	}
	AC = aM + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(AC)
	*(*uint32)(unsafe.Add(a, uint32(n7+gm<<2))) = uint32(ke)
f:
	oO = gg >> 1
	if oO != 0 {
		gg = oO
		goto fa
	}
	goto fc
fb:
	aK = j << 1
	if j <= 0 {
		xW = xS
		goto as
	}
	if 4 <= uint32(j) {
		goto fm
	}
	oe = n8
fn:
	of = 2
	og = j & 3
	cU = oe<<(uint(of)%32) + f + 4
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU+j<<(uint(of)%32)))) = Ax
	oh = og - 1
	if oh != 0 {
		og = oh
		cU = cU + 4
		goto fo
	}
fp:
	oi = c + 1060
	oj = j << 2
	ok = oi + oj
	ol = f + oj
	gj = ol
	aL = 0
	cV = 1
	j9 = xS
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto fr
	}
	cW = gj
	cX = ol + 8
	om = 0
	xT = j9
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = 4
	Dl = int64(*(*uint32)(unsafe.Add(a, uint32(cX-on))))
	Dm = int64(*(*uint32)(unsafe.Add(a, uint32(cW+on))))
	Dn = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	Do = int64(*(*uint32)(unsafe.Add(a, uint32(cW))))
	ka = Dl*Dm + xT + Dn*Do
	oo = 8
	cY = om + 2
	if cV&-2 != cY {
		cW = cW - oo
		cX = cX + oo
		om = cY
		xT = ka
		goto fs
	}
	if cV&1 == 0 {
		kb = ka
		goto ft
	}
	op = cY
	xU = ka
	oq = aL - cY
fu:
	or = 2
	Dp = int64(*(*uint32)(unsafe.Add(a, uint32(ok+op<<(uint(or)%32)))))
	Dq = int64(*(*uint32)(unsafe.Add(a, uint32(ok+oq<<(uint(or)%32)))))
	kb = Dp*Dq + xU
ft:
	*(*int32)(unsafe.Add(a, uint32(oi+aL<<2))) = base.I32_wrap_i64(kb) & 268435455
	os = 1
	xV = int64(uint64(kb) >> 28)
	ot = aL + os
	if j != ot {
		gj = gj + 4
		aL = ot
		cV = cV + os
		j9 = xV
		goto fq
	}
	xW = xV
	goto as
fm:
	gh = 2
	n9 = int32(uint32(j)>>(uint(gh)%32)) & 8191
	cR = n8
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cR + (f + j<<(uint(gh)%32))
	oa = 4
	cT = f + cR
	At = *(*int32)(unsafe.Add(a, uint32(cT+oa)))
	*(*int32)(unsafe.Add(a, uint32(cS+oa))) = At
	ob = 8
	Au = *(*int32)(unsafe.Add(a, uint32(cT+ob)))
	*(*int32)(unsafe.Add(a, uint32(cS+ob))) = Au
	oc = 12
	Av = *(*int32)(unsafe.Add(a, uint32(cT+oc)))
	*(*int32)(unsafe.Add(a, uint32(cS+oc))) = Av
	gi = 16
	Aw = *(*int32)(unsafe.Add(a, uint32(cT+gi)))
	*(*int32)(unsafe.Add(a, uint32(cS+gi))) = Aw
	od = cR + gi
	if n9<<4 != od {
		cR = od
		goto fv
	}
	if j&3 == 0 {
		goto fp
	}
	oe = n9 << (uint(gh) % 32)
	goto fn
fr:
	op = 0
	xU = j9
	oq = aL
	goto fu
fd:
	ou = c + 1060
	gk = 2
	ov = j << (uint(gk) % 32)
	ow = ou + ov
	cZ = j - 1
	ox = j - gk
	oy = f + ov
	c0 = j
	c1 = 0
	e2 = xW
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = c0 - cZ
	if j <= c2 {
		e3 = e2
		goto au
	}
	if (cZ-c1)&1 == 0 {
		goto fx
	}
	Dr = int64(*(*uint32)(unsafe.Add(a, uint32(ow+c2<<2))))
	Ds = int64(*(*uint32)(unsafe.Add(a, uint32(ow+cZ<<(uint(gk)%32)))))
	gl = c2 + 1
	kc = Dr*Ds + e2
	oz = ox
fy:
	if c1 == ox {
		e3 = kc
		goto au
	}
	oA = 2
	c3 = oy + 8 + gl<<(uint(oA)%32)
	c4 = oy + oz<<(uint(oA)%32)
	oB = j - gl
	xX = kc
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oC = 4
	Dt = int64(*(*uint32)(unsafe.Add(a, uint32(c3-oC))))
	Du = int64(*(*uint32)(unsafe.Add(a, uint32(c4+oC))))
	Dv = int64(*(*uint32)(unsafe.Add(a, uint32(c3))))
	Dw = int64(*(*uint32)(unsafe.Add(a, uint32(c4))))
	xY = Dt*Du + xX + Dv*Dw
	oD = 8
	oE = oB - 2
	if oE != 0 {
		c3 = c3 + oD
		c4 = c4 - oD
		oB = oE
		xX = xY
		goto fz
	}
	e3 = xY
au:
	*(*int32)(unsafe.Add(a, uint32(ou+c0<<2))) = base.I32_wrap_i64(e3) & 268435455
	oF = 1
	oG = c0 + oF
	if oG != aK {
		c0 = oG
		c1 = c1 + oF
		e2 = int64(uint64(e3) >> 28)
		goto fw
	}
	goto fe
fx:
	gl = c2
	kc = e2
	oz = cZ
	goto fy
ff:
	c5 = aK
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AA = *(*int32)(unsafe.Add(a, uint32(f+c5&65535<<2)))
	if AA != 0 {
		goto at
	}
	oH = 1
	oI = c5 - oH
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(oI)
	if oH < base.I32_extend16_s(c5) {
		c5 = oI
		goto fA
	}
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto f
fi:
	oM = 0
	x3 = 0
	goto fl
eQ:
	oT = c8
	oU = c8
	bp = c + 1064
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = bp - 4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = 268435455
	*(*int32)(unsafe.Add(a, uint32(oV))) = int32(int64(oU)+int64(oW<<(uint(c7)%32))) & oX
	oY = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = int32(int64(oY<<(uint(c7)%32))+int64(int32(uint32(oW)>>(uint(gp)%32)))) & oX
	gq = int32(uint32(oY) >> (uint(gp) % 32))
	gr = oT + 2
	if c6&32766 != gr {
		oT = gr
		oU = gq
		bp = bp + 8
		goto fB
	}
	if bo&1 == 0 {
		gs = gq
		goto eS
	}
	oZ = gr
	o0 = gq
	goto eR
eU:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	bq = c + 1064
	o9 = o8
	pa = c9
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = bq - 4
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = 268435455
	*(*int32)(unsafe.Add(a, uint32(pb))) = int32(int64(o9)+int64(pc<<(uint(da)%32))) & pd
	pe = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = int32(int64(pe<<(uint(da)%32))+int64(int32(uint32(pc)>>(uint(gt)%32)))) & pd
	gu = int32(uint32(pe) >> (uint(gt) % 32))
	gv = pa + 2
	if T&32766 != gv {
		bq = bq + 8
		o9 = gu
		pa = gv
		goto fC
	}
	if T&1 == 0 {
		gw = gu
		goto eX
	}
	pf = gu
	pg = gv
	goto eW
eY:
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	br = c + 1064
	po = pn
	pp = gx
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = br - 4
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = 268435455
	*(*int32)(unsafe.Add(a, uint32(pq))) = int32(int64(po)+int64(pr<<(uint(db)%32))) & ps
	pt = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = int32(int64(pt<<(uint(db)%32))+int64(int32(uint32(pr)>>(uint(gy)%32)))) & ps
	gz = int32(uint32(pt) >> (uint(gy) % 32))
	gA = pp + 2
	if U&32766 != gA {
		br = br + 8
		po = gz
		pp = gA
		goto fD
	}
	if U&1 == 0 {
		gB = gz
		goto e1
	}
	pu = gz
	pv = gA
	goto e0
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	bs = c + 1580
	pD = pC
	pE = gC
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = bs - 4
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = 268435455
	*(*int32)(unsafe.Add(a, uint32(pF))) = int32(int64(pD)+int64(pG<<(uint(dc)%32))) & pH
	pI = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = int32(int64(pI<<(uint(dc)%32))+int64(int32(uint32(pG)>>(uint(gD)%32)))) & pH
	gE = int32(uint32(pI) >> (uint(gD) % 32))
	gF = pE + 2
	if V&32766 != gF {
		bs = bs + 8
		pD = gE
		pE = gF
		goto fE
	}
	if V&1 == 0 {
		gG = gE
		goto e5
	}
	pJ = gE
	pK = gF
	goto e4
l:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	pP = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = pP
	AP = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(AP)
	qZ = pP
	goto bw
bf:
	gN = an
	dg = 0
	e5 = N
	goto Y
bh:
	AQ = base.B2i32(int64(uint64(e4)>>(uint(base.I64_extend_i32_u(gK|32))%64)) != 0)
	if int64(uint64(e4)>>(uint(base.I64_extend_i32_u(gK|32))%64)) != 0 {
		goto fF
	}
	x5 = N
fG:
	de = AQ | gL
	ch = x5 * e4
	goto bi
fF:
	x5 = 1
	goto fG
bj:
	gO = c + 1576
	pU = an
	kg = e5
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = base.I32_wrap_i64(kg) & 268435455
	gP = pU + 1
	x6 = int64(uint64(kg) >> 28)
	if base.B2i32(x6 == 0) == 0 {
		gO = gO + 4
		pU = gP
		kg = x6
		goto fH
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gP)
	t = gP
	goto bk
bl:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = pV
	ao = pV
	goto a
bm:
	ao = 0
	goto a
bn:
	p0 = 0
	yb = 0
	goto bq
br:
	p3 = c + 1576
	gS = dg
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = 0
	yd = 0
	k = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	if k <= 64 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bv = A1
	goto bs
av:
	if k < aP {
		goto fL
	}
fM:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aP)
	AW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	AX = AW << 1
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(AX)
	if 0 < base.I32_extend16_s(aP) {
		goto fN
	}
	if aP&65535 != 0 {
		goto aw
	}
fO:
	AZ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(AZ)
aw:
	if aN&gS == 0 {
		goto g
	}
	switch aO {
	case 0:
		goto fP
	case 1:
		goto g
	default:
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aR == 0 {
		goto g
	}
	gY = base.I32_extend16_s(aR)
	if gY <= 0 {
		goto g
	}
	if aR == 1 {
		goto fQ
	}
	bu = c + 1580
	qF = 0
	yk = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = bu - 4
	DP = int64(*(*uint32)(unsafe.Add(a, uint32(qG))))
	yl = DP*N + yk
	qH = 268435455
	*(*int32)(unsafe.Add(a, uint32(qG))) = base.I32_wrap_i64(yl) & qH
	DQ = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	ym = 28
	yn = DQ*N + int64(uint64(yl)>>(uint(ym)%64))
	*(*int32)(unsafe.Add(a, uint32(bu))) = base.I32_wrap_i64(yn) & qH
	kn = int64(uint64(yn) >> (uint(ym) % 64))
	gZ = qF + 2
	if gY&32766 != gZ {
		bu = bu + 8
		qF = gZ
		yk = kn
		goto fR
	}
	if aR&1 == 0 {
		ko = kn
		goto fS
	}
	qI = gZ
	yo = kn
fT:
	qJ = p3 + qI<<2
	DR = int64(*(*uint32)(unsafe.Add(a, uint32(qJ))))
	yp = DR*N + yo
	*(*int32)(unsafe.Add(a, uint32(qJ))) = base.I32_wrap_i64(yp) & 268435455
	ko = int64(uint64(yp) >> 28)
fS:
	if ko == 0 {
		goto g
	}
	if 128 <= uint32(aR) {
		goto l
	}
	A0 = aR + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A0)
	*(*uint32)(unsafe.Add(a, uint32(p3+gY<<2))) = uint32(ko)
g:
	qK = gS >> 1
	if qK != 0 {
		gS = qK
		goto fI
	}
	goto fK
fJ:
	aP = k << 1
	if k <= 0 {
		yh = yd
		goto av
	}
	if 4 <= uint32(k) {
		goto fU
	}
	qa = p4
fV:
	qb = 2
	qc = k & 3
	dk = qa<<(uint(qb)%32) + e + 4
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AV = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk+k<<(uint(qb)%32)))) = AV
	qd = qc - 1
	if qd != 0 {
		qc = qd
		dk = dk + 4
		goto fW
	}
fX:
	qe = c + 1576
	qf = k << 2
	qg = qe + qf
	qh = e + qf
	gV = qh
	aQ = 0
	dl = 1
	kj = yd
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto fZ
	}
	dm = gV
	dn = qh + 8
	qi = 0
	ye = kj
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = 4
	DD = int64(*(*uint32)(unsafe.Add(a, uint32(dn-qj))))
	DE = int64(*(*uint32)(unsafe.Add(a, uint32(dm+qj))))
	DF = int64(*(*uint32)(unsafe.Add(a, uint32(dn))))
	DG = int64(*(*uint32)(unsafe.Add(a, uint32(dm))))
	kk = DD*DE + ye + DF*DG
	qk = 8
	do = qi + 2
	if dl&-2 != do {
		dm = dm - qk
		dn = dn + qk
		qi = do
		ye = kk
		goto f0
	}
	if dl&1 == 0 {
		kl = kk
		goto f1
	}
	ql = do
	yf = kk
	qm = aQ - do
f2:
	qn = 2
	DH = int64(*(*uint32)(unsafe.Add(a, uint32(qg+ql<<(uint(qn)%32)))))
	DI = int64(*(*uint32)(unsafe.Add(a, uint32(qg+qm<<(uint(qn)%32)))))
	kl = DH*DI + yf
f1:
	*(*int32)(unsafe.Add(a, uint32(qe+aQ<<2))) = base.I32_wrap_i64(kl) & 268435455
	qo = 1
	yg = int64(uint64(kl) >> 28)
	qp = aQ + qo
	if k != qp {
		gV = gV + 4
		aQ = qp
		dl = dl + qo
		kj = yg
		goto fY
	}
	yh = yg
	goto av
fU:
	gT = 2
	p5 = int32(uint32(k)>>(uint(gT)%32)) & 8191
	dh = p4
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = dh + (e + k<<(uint(gT)%32))
	p6 = 4
	dj = e + dh
	AR = *(*int32)(unsafe.Add(a, uint32(dj+p6)))
	*(*int32)(unsafe.Add(a, uint32(di+p6))) = AR
	p7 = 8
	AS = *(*int32)(unsafe.Add(a, uint32(dj+p7)))
	*(*int32)(unsafe.Add(a, uint32(di+p7))) = AS
	p8 = 12
	AT = *(*int32)(unsafe.Add(a, uint32(dj+p8)))
	*(*int32)(unsafe.Add(a, uint32(di+p8))) = AT
	gU = 16
	AU = *(*int32)(unsafe.Add(a, uint32(dj+gU)))
	*(*int32)(unsafe.Add(a, uint32(di+gU))) = AU
	p9 = dh + gU
	if p5<<4 != p9 {
		dh = p9
		goto f3
	}
	if k&3 == 0 {
		goto fX
	}
	qa = p5 << (uint(gT) % 32)
	goto fV
fZ:
	ql = 0
	yf = kj
	qm = aQ
	goto f2
fL:
	qq = c + 1576
	gW = 2
	qr = k << (uint(gW) % 32)
	qs = qq + qr
	dp = k - 1
	qt = k - gW
	qu = e + qr
	dq = k
	dr = 0
	e6 = yh
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = dq - dp
	if k <= ds {
		e7 = e6
		goto ax
	}
	if (dp-dr)&1 == 0 {
		goto f5
	}
	DJ = int64(*(*uint32)(unsafe.Add(a, uint32(qs+ds<<2))))
	DK = int64(*(*uint32)(unsafe.Add(a, uint32(qs+dp<<(uint(gW)%32)))))
	gX = ds + 1
	km = DJ*DK + e6
	qv = qt
f6:
	if dr == qt {
		e7 = km
		goto ax
	}
	qw = 2
	dt = qu + 8 + gX<<(uint(qw)%32)
	du = qu + qv<<(uint(qw)%32)
	qx = k - gX
	yi = km
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = 4
	DL = int64(*(*uint32)(unsafe.Add(a, uint32(dt-qy))))
	DM = int64(*(*uint32)(unsafe.Add(a, uint32(du+qy))))
	DN = int64(*(*uint32)(unsafe.Add(a, uint32(dt))))
	DO = int64(*(*uint32)(unsafe.Add(a, uint32(du))))
	yj = DL*DM + yi + DN*DO
	qz = 8
	qA = qx - 2
	if qA != 0 {
		dt = dt + qz
		du = du - qz
		qx = qA
		yi = yj
		goto f7
	}
	e7 = yj
ax:
	*(*int32)(unsafe.Add(a, uint32(qq+dq<<2))) = base.I32_wrap_i64(e7) & 268435455
	qB = 1
	qC = dq + qB
	if qC != aP {
		dq = qC
		dr = dr + qB
		e6 = int64(uint64(e7) >> 28)
		goto f4
	}
	goto fM
f5:
	gX = ds
	km = e6
	qv = dp
	goto f6
fN:
	dv = aP
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = *(*int32)(unsafe.Add(a, uint32(e+dv&65535<<2)))
	if AY != 0 {
		goto aw
	}
	qD = 1
	qE = dv - qD
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(qE)
	if qD < base.I32_extend16_s(dv) {
		dv = qE
		goto f8
	}
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
fQ:
	qI = 0
	yo = 0
	goto fT
bt:
	qP = dy
	qQ = dy
	bw = c + 1580
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = bw - 4
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = 268435455
	*(*int32)(unsafe.Add(a, uint32(qR))) = int32(int64(qQ)+int64(qS<<(uint(dx)%32))) & qT
	qU = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = int32(int64(qU<<(uint(dx)%32))+int64(int32(uint32(qS)>>(uint(g0)%32)))) & qT
	g1 = int32(uint32(qU) >> (uint(g0) % 32))
	g2 = qP + 2
	if dw&32766 != g2 {
		qP = g2
		qQ = g1
		bw = bw + 8
		goto f9
	}
	if bv&1 == 0 {
		g3 = g1
		goto bv
	}
	qV = g2
	qW = g1
	goto bu
bx:
	q1 = 2
	q2 = int32(uint32(aS)>>(uint(q1)%32)) & 8191
	dA = 0
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = dz + dA
	q3 = 4
	dC = e + dA
	A5 = *(*int32)(unsafe.Add(a, uint32(dC+q3)))
	*(*int32)(unsafe.Add(a, uint32(dB+q3))) = A5
	q4 = 8
	A6 = *(*int32)(unsafe.Add(a, uint32(dC+q4)))
	*(*int32)(unsafe.Add(a, uint32(dB+q4))) = A6
	q5 = 12
	A7 = *(*int32)(unsafe.Add(a, uint32(dC+q5)))
	*(*int32)(unsafe.Add(a, uint32(dB+q5))) = A7
	g4 = 16
	A8 = *(*int32)(unsafe.Add(a, uint32(dC+g4)))
	*(*int32)(unsafe.Add(a, uint32(dB+g4))) = A8
	q6 = dA + g4
	if q2<<4 != q6 {
		dA = q6
		goto ga
	}
	if aS&3 == 0 {
		goto Z
	}
	q7 = q2 << (uint(q1) % 32)
	goto by
bA:
	rd = 2
	re = int32(uint32(aT)>>(uint(rd)%32)) & 8191
	dE = 0
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = dD + dE
	rf = 4
	dG = e + dE
	Bb = *(*int32)(unsafe.Add(a, uint32(dG+rf)))
	*(*int32)(unsafe.Add(a, uint32(dF+rf))) = Bb
	rg = 8
	Bc = *(*int32)(unsafe.Add(a, uint32(dG+rg)))
	*(*int32)(unsafe.Add(a, uint32(dF+rg))) = Bc
	rh = 12
	Bd = *(*int32)(unsafe.Add(a, uint32(dG+rh)))
	*(*int32)(unsafe.Add(a, uint32(dF+rh))) = Bd
	g7 = 16
	Be = *(*int32)(unsafe.Add(a, uint32(dG+g7)))
	*(*int32)(unsafe.Add(a, uint32(dF+g7))) = Be
	ri = dE + g7
	if re<<4 != ri {
		dE = ri
		goto gb
	}
	if aT&3 == 0 {
		goto aa
	}
	rj = re << (uint(rd) % 32)
	goto bB
h:
	u = c + 1056
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	ry = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ry
	dH = 0
	rz = dH - o
	W = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	if W == dH {
		goto L
	}
	rA = base.I32_div_s(rz, int32(28))
	Bg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	Bh = rA + Bg
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(Bh)
	if 128 <= W {
		goto gc
	}
	if W <= 0 {
		goto L
	}
	rB = 28
	dI = rz - rA*rB
	hd = rB - dI
	rC = c + 1060
	rD = 0
	if W != 1 {
		goto gd
	}
	rK = rD
	rL = dH
ge:
	rM = rC + rL<<2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = int32(int64(rN<<(uint(dI)%32))+int64(rK)) & 268435455
	hg = int32(uint32(rN) >> (uint(hd) % 32))
gf:
	if hg == 0 {
		goto L
	}
	Bi = W + 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Bi)
	*(*int32)(unsafe.Add(a, uint32(rC+W<<2))) = hg
L:
	rO = 1
	hh = 0
	X = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	if X == hh {
		goto M
	}
	rP = base.I32_div_s(rO, int32(28))
	Bj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	Bk = rP + Bj
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(Bk)
	if 128 <= X {
		goto gg
	}
	if X <= 0 {
		goto M
	}
	rQ = 28
	dJ = rO - rP*rQ
	hi = rQ - dJ
	rR = c + 1576
	rS = 0
	if X != 1 {
		goto gh
	}
	rZ = rS
	r0 = hh
gi:
	r1 = rR + r0<<2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = int32(int64(r2<<(uint(dJ)%32))+int64(rZ)) & 268435455
	hl = int32(uint32(r2) >> (uint(hi) % 32))
gj:
	if hl == 0 {
		goto M
	}
	Bl = X + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Bl)
	*(*int32)(unsafe.Add(a, uint32(rR+X<<2))) = hl
M:
	r3 = 1
	hm = 0
	Y = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	if Y == hm {
		goto N
	}
	r4 = base.I32_div_s(r3, int32(28))
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	Bn = r4 + Bm
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(Bn)
	if 128 <= Y {
		goto gk
	}
	if Y <= 0 {
		goto N
	}
	r5 = 28
	dK = r3 - r4*r5
	hn = r5 - dK
	r6 = c + 1060
	r7 = 0
	if Y != 1 {
		goto gl
	}
	se = r7
	sf = hm
gm:
	sg = r6 + sf<<2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = int32(int64(sh<<(uint(dK)%32))+int64(se)) & 268435455
	hq = int32(uint32(sh) >> (uint(hn) % 32))
gn:
	if hq == 0 {
		goto N
	}
	Bo = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Bo)
	*(*int32)(unsafe.Add(a, uint32(r6+Y<<2))) = hq
N:
	goto v
bD:
	if base.I32_wrap_i64(q) == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto h
bE:
	kt = 0
	rt = ro
	goto bH
bI:
	rw = rv
	goto bJ
bL:
	rx = hc + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(rx)
	*(*int32)(unsafe.Add(a, uint32(hb))) = base.I32_wrap_i64(kv) & 268435455
	yz = int64(uint64(kv) >> 28)
	if base.B2i32(yz == 0) == 0 {
		kv = yz
		hb = hb + 4
		hc = rx
		goto bK
	}
	goto h
gc:
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	by = c + 1064
	rE = rD
	rF = dH
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = by - 4
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = 268435455
	*(*int32)(unsafe.Add(a, uint32(rG))) = int32(int64(rE)+int64(rH<<(uint(dI)%32))) & rI
	rJ = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = int32(int64(rJ<<(uint(dI)%32))+int64(int32(uint32(rH)>>(uint(hd)%32)))) & rI
	he = int32(uint32(rJ) >> (uint(hd) % 32))
	hf = rF + 2
	if W&32766 != hf {
		by = by + 8
		rE = he
		rF = hf
		goto gp
	}
	if W&1 == 0 {
		hg = he
		goto gf
	}
	rK = he
	rL = hf
	goto ge
gg:
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	bz = c + 1580
	rT = rS
	rU = hh
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = bz - 4
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = 268435455
	*(*int32)(unsafe.Add(a, uint32(rV))) = int32(int64(rT)+int64(rW<<(uint(dJ)%32))) & rX
	rY = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(rY<<(uint(dJ)%32))+int64(int32(uint32(rW)>>(uint(hi)%32)))) & rX
	hj = int32(uint32(rY) >> (uint(hi) % 32))
	hk = rU + 2
	if X&32766 != hk {
		bz = bz + 8
		rT = hj
		rU = hk
		goto gq
	}
	if X&1 == 0 {
		hl = hj
		goto gj
	}
	rZ = hj
	r0 = hk
	goto gi
gk:
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	bA = c + 1064
	r8 = r7
	r9 = hm
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = bA - 4
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = 268435455
	*(*int32)(unsafe.Add(a, uint32(sa))) = int32(int64(r8)+int64(sb<<(uint(dK)%32))) & sc
	sd = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = int32(int64(sd<<(uint(dK)%32))+int64(int32(uint32(sb)>>(uint(hn)%32)))) & sc
	ho = int32(uint32(sd) >> (uint(hn) % 32))
	hp = r9 + 2
	if Y&32766 != hp {
		bA = bA + 8
		r8 = ho
		r9 = hp
		goto gr
	}
	if Y&1 == 0 {
		hq = ho
		goto gn
	}
	se = ho
	sf = hp
	goto gm
bZ:
	dL = c + 1056
	si = 1
	hr = 0
	Z = int32(*(*int16)(unsafe.Add(a, uint32(dL))))
	if Z == hr {
		goto O
	}
	sj = base.I32_div_s(si, int32(28))
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+2)))
	Bq = sj + Bp
	*(*uint16)(unsafe.Add(a, uint32(dL)+2)) = uint16(Bq)
	if 128 <= Z {
		goto gs
	}
	if Z <= 0 {
		goto O
	}
	sk = 28
	dM = si - sj*sk
	hs = sk - dM
	sl = c + 1060
	sm = 0
	if Z != 1 {
		goto gt
	}
	st = sm
	su = hr
gu:
	sv = sl + su<<2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = int32(int64(sw<<(uint(dM)%32))+int64(st)) & 268435455
	hv = int32(uint32(sw) >> (uint(hs) % 32))
gv:
	if hv == 0 {
		goto O
	}
	Br = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(dL))) = uint16(Br)
	*(*int32)(unsafe.Add(a, uint32(sl+Z<<2))) = hv
O:
	dN = c + 1572
	sx = 1
	hw = 0
	aa = int32(*(*int16)(unsafe.Add(a, uint32(dN))))
	if aa == hw {
		goto P
	}
	sy = base.I32_div_s(sx, int32(28))
	Bs = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+2)))
	Bt = sy + Bs
	*(*uint16)(unsafe.Add(a, uint32(dN)+2)) = uint16(Bt)
	if 128 <= aa {
		goto gw
	}
	if aa <= 0 {
		goto P
	}
	sz = 28
	dO = sx - sy*sz
	hx = sz - dO
	sA = c + 1576
	sB = 0
	if aa != 1 {
		goto gx
	}
	sI = sB
	sJ = hw
gy:
	sK = sA + sJ<<2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = int32(int64(sL<<(uint(dO)%32))+int64(sI)) & 268435455
	hA = int32(uint32(sL) >> (uint(hx) % 32))
gz:
	if hA == 0 {
		goto P
	}
	Bu = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(Bu)
	*(*int32)(unsafe.Add(a, uint32(sA+aa<<2))) = hA
P:
	dP = c + 24
	sM = 1
	hB = 0
	ab = int32(*(*int16)(unsafe.Add(a, uint32(dP))))
	if ab == hB {
		goto Q
	}
	sN = base.I32_div_s(sM, int32(28))
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+2)))
	Bw = sN + Bv
	*(*uint16)(unsafe.Add(a, uint32(dP)+2)) = uint16(Bw)
	if 128 <= ab {
		goto gA
	}
	if ab <= 0 {
		goto Q
	}
	hC = 28
	dQ = sM - sN*hC
	hD = hC - dQ
	sO = c + hC
	sP = 0
	if ab != 1 {
		goto gB
	}
	sW = sP
	sX = hB
gC:
	sY = sO + sX<<2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = int32(int64(sZ<<(uint(dQ)%32))+int64(sW)) & 268435455
	hG = int32(uint32(sZ) >> (uint(hD) % 32))
gD:
	if hG == 0 {
		goto Q
	}
	Bx = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(Bx)
	*(*int32)(unsafe.Add(a, uint32(sO+ab<<2))) = hG
Q:
	goto b0
gs:
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	bB = c + 1064
	sn = sm
	so = hr
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sp = bB - 4
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = 268435455
	*(*int32)(unsafe.Add(a, uint32(sp))) = int32(int64(sn)+int64(sq<<(uint(dM)%32))) & sr
	ss = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = int32(int64(ss<<(uint(dM)%32))+int64(int32(uint32(sq)>>(uint(hs)%32)))) & sr
	ht = int32(uint32(ss) >> (uint(hs) % 32))
	hu = so + 2
	if Z&32766 != hu {
		bB = bB + 8
		sn = ht
		so = hu
		goto gE
	}
	if Z&1 == 0 {
		hv = ht
		goto gv
	}
	st = ht
	su = hu
	goto gu
gw:
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	bC = c + 1580
	sC = sB
	sD = hw
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = bC - 4
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = 268435455
	*(*int32)(unsafe.Add(a, uint32(sE))) = int32(int64(sC)+int64(sF<<(uint(dO)%32))) & sG
	sH = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = int32(int64(sH<<(uint(dO)%32))+int64(int32(uint32(sF)>>(uint(hx)%32)))) & sG
	hy = int32(uint32(sH) >> (uint(hx) % 32))
	hz = sD + 2
	if aa&32766 != hz {
		bC = bC + 8
		sC = hy
		sD = hz
		goto gF
	}
	if aa&1 == 0 {
		hA = hy
		goto gz
	}
	sI = hy
	sJ = hz
	goto gy
gA:
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	bD = c + 32
	sQ = sP
	sR = hB
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sS = bD - 4
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = 268435455
	*(*int32)(unsafe.Add(a, uint32(sS))) = int32(int64(sQ)+int64(sT<<(uint(dQ)%32))) & sU
	sV = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = int32(int64(sV<<(uint(dQ)%32))+int64(int32(uint32(sT)>>(uint(hD)%32)))) & sU
	hE = int32(uint32(sV) >> (uint(hD) % 32))
	hF = sR + 2
	if ab&32766 != hF {
		bD = bD + 8
		sQ = hE
		sR = hF
		goto gG
	}
	if ab&1 == 0 {
		hG = hE
		goto gD
	}
	sW = hE
	sX = hF
	goto gC
b2:
	aV = -1
	goto n
b3:
	if bG < ap {
		hX = -1
		goto ad
	}
	goto b4
b5:
	s5 = aU
	goto b6
b7:
	hO = dS
	goto b8
b9:
	aV = 0
	goto n
cb:
	s9 = 0
	goto cc
cd:
	aV = 1
	goto n
ce:
	aV = -1
	goto n
cf:
	tc = -1
	goto cg
ag:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	hY = c + 1572
	yA = 0
	dU = 0
	D = int32(*(*int16)(unsafe.Add(a, uint32(hY))))
	if base.B2i32(D == dU)|base.B2i32(D <= dU) != 0 {
		goto R
	}
	if D != 1 {
		goto gH
	}
	yG = yA
	th = dU
gI:
	ti = c + 1576 + th<<2
	DU = int64(*(*uint32)(unsafe.Add(a, uint32(ti))))
	yH = DU*10 + yG
	*(*int32)(unsafe.Add(a, uint32(ti))) = base.I32_wrap_i64(yH) & 268435455
	kx = int64(uint64(yH) >> 28)
gJ:
	if kx == 0 {
		goto R
	}
	tj = 128
	if uint32(D) <= uint32(tj) {
		goto gK
	}
	tk = D
gL:
	ky = kx
	h0 = D<<2 + hY + 4
	h1 = D
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h1 != tk&65535 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if 0 <= aV {
		goto ci
	}
	goto ag
gO:
	x = c + 540
	aq = c + 24
	dV = int32(*(*int16)(unsafe.Add(a, uint32(x)+2)))
	tm = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	bI = dV + tm
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(aq)+2)))
	BE = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
	h2 = bJ + BE
	if bI < h2 {
		goto gP
	}
	if bI <= h2 {
		goto gQ
	}
gR:
	dX = 1
S:
	yJ = 0
	dY = 0
	E = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if base.B2i32(E == dY)|base.B2i32(E <= dY) != 0 {
		goto T
	}
	if E != 1 {
		goto gS
	}
	yP = yJ
	tu = dY
gT:
	tv = c + 544 + tu<<2
	DX = int64(*(*uint32)(unsafe.Add(a, uint32(tv))))
	yQ = DX*10 + yP
	*(*int32)(unsafe.Add(a, uint32(tv))) = base.I32_wrap_i64(yQ) & 268435455
	kA = int64(uint64(yQ) >> 28)
gU:
	if kA == 0 {
		goto T
	}
	tw = 128
	if uint32(E) <= uint32(tw) {
		goto gV
	}
	tx = E
gW:
	kB = kA
	h7 = E<<2 + x + 4
	h8 = E
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h8 != tx&65535 {
		goto gY
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto gO
gH:
	yB = yA
	bH = c + 1580
	te = dU
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = bH - 4
	DS = int64(*(*uint32)(unsafe.Add(a, uint32(tf))))
	yC = 10
	yD = DS*yC + yB
	tg = 268435455
	*(*int32)(unsafe.Add(a, uint32(tf))) = base.I32_wrap_i64(yD) & tg
	DT = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	yE = 28
	yF = DT*yC + int64(uint64(yD)>>(uint(yE)%64))
	*(*int32)(unsafe.Add(a, uint32(bH))) = base.I32_wrap_i64(yF) & tg
	kw = int64(uint64(yF) >> (uint(yE) % 64))
	hZ = te + 2
	if D&32766 != hZ {
		yB = kw
		bH = bH + 8
		te = hZ
		goto gZ
	}
	if D&1 == 0 {
		kx = kw
		goto gJ
	}
	yG = kw
	th = hZ
	goto gI
gK:
	tk = tj
	goto gL
gN:
	tl = h1 + 1
	*(*uint16)(unsafe.Add(a, uint32(hY))) = uint16(tl)
	*(*int32)(unsafe.Add(a, uint32(h0))) = base.I32_wrap_i64(ky) & 268435455
	yI = int64(uint64(ky) >> 28)
	if base.B2i32(yI == 0) == 0 {
		ky = yI
		h0 = h0 + 4
		h1 = tl
		goto gM
	}
	goto R
gP:
	dX = -1
	goto S
gQ:
	tn = 2
	if bJ < dV {
		goto g0
	}
	to = dV
g1:
	h3 = x + tm<<2
	ar = bI
	h4 = aq + (bI<<(uint(tn)%32) - bJ<<(uint(tn)%32))
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar <= to {
		goto g3
	}
	tp = 0
	if base.B2i32(ar <= bJ)|base.B2i32(h2 < ar) == tp {
		goto g4
	}
	h5 = tp
g5:
	if ar <= dV {
		dW = 0
		goto ay
	}
	if bI < ar {
		dW = 0
		goto ay
	}
	BG = *(*int32)(unsafe.Add(a, uint32(h3)))
	dW = BG
ay:
	if uint32(dW) < uint32(h5) {
		goto g6
	}
	tq = 4
	if uint32(dW) <= uint32(h5) {
		h3 = h3 - tq
		ar = ar - 1
		h4 = h4 - tq
		goto g2
	}
	goto gR
g0:
	to = bJ
	goto g1
g3:
	dX = 0
	goto S
g4:
	BF = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = BF
	goto g5
g6:
	dX = -1
	goto S
g7:
	if dX == 0 {
		goto g8
	}
	ic = c + 24
	yS = 0
	d2 = 0
	F = int32(*(*int16)(unsafe.Add(a, uint32(ic))))
	if base.B2i32(F == d2)|base.B2i32(F <= d2) != 0 {
		goto U
	}
	if F != 1 {
		goto g9
	}
	yY = yS
	tO = d2
ha:
	tP = c + 28 + tO<<2
	D0 = int64(*(*uint32)(unsafe.Add(a, uint32(tP))))
	yZ = D0*10 + yY
	*(*int32)(unsafe.Add(a, uint32(tP))) = base.I32_wrap_i64(yZ) & 268435455
	kD = int64(uint64(yZ) >> 28)
hb:
	if kD == 0 {
		goto U
	}
	tQ = 128
	if uint32(F) <= uint32(tQ) {
		goto hc
	}
	tR = F
hd:
	kE = kD
	ie = F<<2 + ic + 4
	ig = F
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ig != tR&65535 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto g7
gS:
	yK = yJ
	bK = c + 548
	tr = dY
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ts = bK - 4
	DV = int64(*(*uint32)(unsafe.Add(a, uint32(ts))))
	yL = 10
	yM = DV*yL + yK
	tt = 268435455
	*(*int32)(unsafe.Add(a, uint32(ts))) = base.I32_wrap_i64(yM) & tt
	DW = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	yN = 28
	yO = DW*yL + int64(uint64(yM)>>(uint(yN)%64))
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.I32_wrap_i64(yO) & tt
	kz = int64(uint64(yO) >> (uint(yN) % 64))
	h6 = tr + 2
	if E&32766 != h6 {
		yK = kz
		bK = bK + 8
		tr = h6
		goto hg
	}
	if E&1 == 0 {
		kA = kz
		goto gU
	}
	yP = kz
	tu = h6
	goto gT
gV:
	tx = tw
	goto gW
gY:
	ty = h8 + 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ty)
	*(*int32)(unsafe.Add(a, uint32(h7))) = base.I32_wrap_i64(kB) & 268435455
	yR = int64(uint64(kB) >> 28)
	if base.B2i32(yR == 0) == 0 {
		kB = yR
		h7 = h7 + 4
		h8 = ty
		goto gX
	}
	goto T
g8:
	tz = 0
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(BH)
	aW = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if aW <= tz {
		goto az
	}
	if 4 <= uint32(aW) {
		goto hh
	}
	tG = tz
hi:
	tH = tG<<2 + 4
	ia = aq + tH
	ib = x + tH
	tI = aW & 3
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BM = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = BM
	tJ = 4
	tK = tI - 1
	if tK != 0 {
		ia = ia + tJ
		ib = ib + tJ
		tI = tK
		goto hj
	}
az:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(aW)
	goto ah
hh:
	tA = 2
	tB = int32(uint32(aW)>>(uint(tA)%32)) & 8191
	dZ = 0
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = aq + dZ
	tC = 4
	d1 = x + dZ
	BI = *(*int32)(unsafe.Add(a, uint32(d1+tC)))
	*(*int32)(unsafe.Add(a, uint32(d0+tC))) = BI
	tD = 8
	BJ = *(*int32)(unsafe.Add(a, uint32(d1+tD)))
	*(*int32)(unsafe.Add(a, uint32(d0+tD))) = BJ
	tE = 12
	BK = *(*int32)(unsafe.Add(a, uint32(d1+tE)))
	*(*int32)(unsafe.Add(a, uint32(d0+tE))) = BK
	h9 = 16
	BL = *(*int32)(unsafe.Add(a, uint32(d1+h9)))
	*(*int32)(unsafe.Add(a, uint32(d0+h9))) = BL
	tF = dZ + h9
	if tB<<4 != tF {
		dZ = tF
		goto hk
	}
	if aW&3 == 0 {
		goto az
	}
	tG = tB << (uint(tA) % 32)
	goto hi
U:
	goto ah
g9:
	yT = yS
	bL = c + 32
	tL = d2
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = bL - 4
	DY = int64(*(*uint32)(unsafe.Add(a, uint32(tM))))
	yU = 10
	yV = DY*yU + yT
	tN = 268435455
	*(*int32)(unsafe.Add(a, uint32(tM))) = base.I32_wrap_i64(yV) & tN
	DZ = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	yW = 28
	yX = DZ*yU + int64(uint64(yV)>>(uint(yW)%64))
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_wrap_i64(yX) & tN
	kC = int64(uint64(yX) >> (uint(yW) % 64))
	id = tL + 2
	if F&32766 != id {
		yT = kC
		bL = bL + 8
		tL = id
		goto hl
	}
	if F&1 == 0 {
		kD = kC
		goto hb
	}
	yY = kC
	tO = id
	goto ha
hc:
	tR = tQ
	goto hd
hf:
	tS = ig + 1
	*(*uint16)(unsafe.Add(a, uint32(ic))) = uint16(tS)
	*(*int32)(unsafe.Add(a, uint32(ie))) = base.I32_wrap_i64(kE) & 268435455
	y0 = int64(uint64(kE) >> 28)
	if base.B2i32(y0 == 0) == 0 {
		kE = y0
		ie = ie + 4
		ig = tS
		goto he
	}
	goto U
cj:
	bO = -1
	goto w
ck:
	tU = 2
	if bN < d6 {
		goto hm
	}
	tV = d6
hn:
	ii = d4 + tT<<2
	as = bM
	ij = d5 + (bM<<(uint(tU)%32) - bN<<(uint(tU)%32))
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as <= tV {
		goto hp
	}
	tW = 0
	if base.B2i32(as <= bN)|base.B2i32(ih < as) == tW {
		goto hq
	}
	ik = tW
hr:
	if as <= d6 {
		d7 = 0
		goto aA
	}
	if bM < as {
		d7 = 0
		goto aA
	}
	BP = *(*int32)(unsafe.Add(a, uint32(ii)))
	d7 = BP
aA:
	if uint32(d7) < uint32(ik) {
		goto hs
	}
	tX = 4
	if uint32(d7) <= uint32(ik) {
		ii = ii - tX
		as = as - 1
		ij = ij - tX
		goto ho
	}
	goto cl
hm:
	tV = bN
	goto hn
hp:
	bO = 0
	goto w
hq:
	BO = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = BO
	goto hr
hs:
	bO = -1
	goto w
cm:
	il = -1
	goto cn
co:
	tZ = d5
	goto x
c7:
	if base.B2i32(a3 <= il)|base.B2i32(im <= a1) == 0 {
		goto ht
	}
	if a1 < im {
		goto j
	}
	CO = *(*int32)(unsafe.Add(a, uint32(l4)))
	wv = 1
	ww = d3 + CO - wv
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(ww))))
	CQ = CP + wv
	*(*uint8)(unsafe.Add(a, uint32(ww))) = uint8(CQ)
j:
	CR = *(*int32)(unsafe.Add(a, uint32(l4)))
	CS = 0
	*(*uint8)(unsafe.Add(a, uint32(d3+CR))) = uint8(CS)
	goto ac
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	is = y
	ud = y
	ue = t2
	uf = t1
	ug = t0
	goto cw
cr:
	ip = 2
	d9 = d + y<<(uint(ip)%32)
	t3 = io
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aX<<(uint(ip)%32)-bP<<(uint(ip)%32)+d9))) = BQ
	t4 = t3 - 1
	if t4 != 0 {
		d9 = d9 - 4
		t3 = t4
		goto hu
	}
	iq = y - io
	goto cs
cu:
	base.MemoryFill(m, c+1576, int32(0), t9)
	goto cv
cx:
	ui = is
	uj = uh
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(d+ui<<(uint(uk)%32))))
	if bQ <= uk {
		goto hw
	}
	BW = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	BX = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	un = BW - BX
	it = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	if it <= 0 {
		goto hx
	}
	ec = d + un<<2 + 4
	uo = 0
	iu = c + 1060
	up = it
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BY = *(*int32)(unsafe.Add(a, uint32(ec)))
	D1 = int64(*(*uint32)(unsafe.Add(a, uint32(iu))))
	y1 = base.I64_extend_i32_u(uo) + D1*base.I64_extend_i32_u(bQ)
	uq = 268435455
	ur = BY - base.I32_wrap_i64(y1)&uq
	*(*int32)(unsafe.Add(a, uint32(ec))) = ur & uq
	us = base.I32_wrap_i64(int64(uint64(y1)>>28)) + int32(uint32(ur)>>31)
	ut = 4
	uu = up - 1
	if uu != 0 {
		ec = ec + ut
		uo = us
		iu = iu + ut
		up = uu
		goto hy
	}
	uv = us
hz:
	iv = un + it
	bR = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if iv < bR {
		goto hA
	}
hB:
	if 0 < bR {
		goto hC
	}
	if bR != 0 {
		goto k
	}
hD:
	B1 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(B1)
k:
	uB = bQ + uj
	ef = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	B2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	uC = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	B3 = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	if uC+B3 < ef+B2 {
		ui = ef
		uj = uB
		goto hv
	}
	uD = ef
	eg = ef
	ix = uB
	iy = uC
	goto cy
hw:
	if bQ <= 0 {
		goto k
	}
	ul = bQ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn24161(m, d, h)
	a = m.M
	b = m.StepsLeft
	um = ul - 1
	if um != 0 {
		ul = um
		goto hE
	}
	goto k
hx:
	uv = 0
	goto hz
hA:
	iw = uv
	ed = iv<<2 + d + 4
	uw = iv
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iw == 0 {
		goto k
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(ed)))
	ux = BZ - iw
	*(*int32)(unsafe.Add(a, uint32(ed))) = ux & 268435455
	uy = uw + 1
	if uy < bR {
		iw = int32(uint32(ux) >> 31)
		ed = ed + 4
		uw = uy
		goto hF
	}
	goto hB
hC:
	ee = bR
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(d+ee&65535<<2)))
	if B0 != 0 {
		goto k
	}
	uz = 1
	uA = ee - uz
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(uA)
	if uz < base.I32_extend16_s(ee) {
		ee = uA
		goto hG
	}
	goto hD
cz:
	uG = base.I32_div_u_s(ei, eh)
	*(*int32)(unsafe.Add(a, uint32(uF))) = ei - uG*eh
	iz = uG + ix
	if 0 < base.I32_extend16_s(eg) {
		goto hH
	}
	if eg&65535 != 0 {
		aw = iz
		goto b
	}
hI:
	B5 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(B5)
	aw = iz
	goto b
hH:
	ej = eg
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(d+ej&65535<<2)))
	if B4 != 0 {
		aw = iz
		goto b
	}
	uH = 1
	uI = ej - uH
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(uI)
	if uH < base.I32_extend16_s(ej) {
		ej = uI
		goto hJ
	}
	goto hI
cA:
	if aY <= 0 {
		goto i
	}
	uJ = aY
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn24161(m, d, h)
	a = m.M
	b = m.StepsLeft
	uK = uJ - 1
	if uK != 0 {
		uJ = uK
		goto hK
	}
	goto i
cB:
	uT = 0
	goto cD
cE:
	iD = uT
	el = iC<<2 + d + 4
	uU = iC
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iD == 0 {
		goto i
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(el)))
	uV = B9 - iD
	*(*int32)(unsafe.Add(a, uint32(el))) = uV & 268435455
	uW = uU + 1
	if uW < bS {
		iD = int32(uint32(uV) >> 31)
		el = el + 4
		uU = uW
		goto hL
	}
	goto cF
cG:
	em = bS
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(d+em&65535<<2)))
	if Ca != 0 {
		goto i
	}
	uX = 1
	uY = em - uX
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(uY)
	if uX < base.I32_extend16_s(em) {
		em = uY
		goto hM
	}
	goto cH
y:
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	if bV < aZ {
		goto hN
	}
	vf = aZ
	vg = bV
hO:
	bW = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	if bW <= 0 {
		goto aB
	}
	iM = base.I32_extend16_s(vf)
	iN = base.I32_extend16_s(vg)
	et = 0
	if bW != 1 {
		goto hP
	}
	vr = et
	vs = et
hQ:
	vt = 2
	vu = vr << (uint(vt) % 32)
	vv = vu + (d + (iN-iM)<<(uint(vt)%32) + 4)
	Cp = *(*int32)(unsafe.Add(a, uint32(vv)))
	Cq = *(*int32)(unsafe.Add(a, uint32(c+1060+vu)))
	vw = Cp - (vs + Cq)
	*(*int32)(unsafe.Add(a, uint32(vv))) = vw & 268435455
	vx = vw
hR:
	if 0 <= vx {
		goto aB
	}
	iQ = 2
	ev = iN<<(uint(iQ)%32) + bW<<(uint(iQ)%32) - iM<<(uint(iQ)%32) + d + 4
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(ev)))
	vy = Cr - 1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vy & 268435455
	if vy < 0 {
		ev = ev + 4
		goto hS
	}
aB:
	iR = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if 0 < iR {
		goto hT
	}
	if iR != 0 {
		goto aC
	}
hU:
	Ct = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(Ct)
aC:
	en = en + 1
	goto cI
cJ:
	u2 = bU
	goto cK
cM:
	Ce = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = Ce
	goto cN
hV:
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	iI = aZ - bV
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	u5 = iI + ad
	if 128 < u5 {
		goto hV
	}
	if ad <= 0 {
		goto aD
	}
	if ad&3 == 0 {
		goto hW
	}
	iJ = 2
	u6 = ad & 3
	eq = d + ad<<(uint(iJ)%32)
	u7 = u6
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq+(aZ<<(uint(iJ)%32)-bV<<(uint(iJ)%32))))) = Cf
	u8 = u7 - 1
	if u8 != 0 {
		eq = eq - 4
		u7 = u8
		goto hX
	}
	iK = ad - u6
hY:
	if uint32(ad) < 4 {
		goto aD
	}
	iL = 2
	av = iK<<(uint(iL)%32) + d - 12
	u9 = iK + 4
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = av + (aZ<<(uint(iL)%32) - bV<<(uint(iL)%32))
	va = 12
	Cg = *(*int32)(unsafe.Add(a, uint32(av+va)))
	*(*int32)(unsafe.Add(a, uint32(er+va))) = Cg
	vb = 8
	Ch = *(*int32)(unsafe.Add(a, uint32(av+vb)))
	*(*int32)(unsafe.Add(a, uint32(er+vb))) = Ch
	es = 4
	Ci = *(*int32)(unsafe.Add(a, uint32(av+es)))
	*(*int32)(unsafe.Add(a, uint32(er+es))) = Ci
	Cj = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(er))) = Cj
	vc = u9 - es
	if es < vc {
		av = av - 16
		u9 = vc
		goto hZ
	}
aD:
	vd = iI << 2
	if vd != 0 {
		goto h0
	}
h1:
	ve = aZ - iI
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ve)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u5)
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	vf = ve
	vg = Ck
	goto hO
hW:
	iK = ad
	goto hY
h0:
	base.MemoryFill(m, c+1576, int32(0), vd)
	goto h1
hP:
	vh = 2
	bX = iN<<(uint(vh)%32) - iM<<(uint(vh)%32) + d + 8
	vi = et
	vj = et
	eu = c + 1064
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = 4
	vl = bX - vk
	Cl = *(*int32)(unsafe.Add(a, uint32(vl)))
	Cm = *(*int32)(unsafe.Add(a, uint32(eu-vk)))
	vm = Cl - (vj + Cm)
	vn = 268435455
	*(*int32)(unsafe.Add(a, uint32(vl))) = vm & vn
	Cn = *(*int32)(unsafe.Add(a, uint32(bX)))
	Co = *(*int32)(unsafe.Add(a, uint32(eu)))
	vo = 31
	iO = Cn - (Co + int32(uint32(vm)>>(uint(vo)%32)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO & vn
	vp = int32(uint32(iO) >> (uint(vo) % 32))
	vq = 8
	iP = vi + 2
	if bW&32766 != iP {
		bX = bX + vq
		vi = iP
		vj = vp
		eu = eu + vq
		goto h2
	}
	if bW&1 == 0 {
		vx = iO
		goto hR
	}
	vr = iP
	vs = vp
	goto hQ
hT:
	ew = iR
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(d+ew&65535<<2)))
	if Cs != 0 {
		goto aC
	}
	vz = 1
	vA = ew - vz
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(vA)
	if vz < base.I32_extend16_s(ew) {
		ew = vA
		goto h3
	}
	goto hU
cO:
	a1 = -1
	goto z
cP:
	vD = 2
	if bZ < ex {
		goto h4
	}
	vE = ex
h5:
	iT = d + vC<<2
	ax = bY
	iU = a0 + (bY<<(uint(vD)%32) - bZ<<(uint(vD)%32))
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax <= vE {
		goto h7
	}
	vF = 0
	if base.B2i32(ax <= bZ)|base.B2i32(iS < ax) == vF {
		goto h8
	}
	iV = vF
h9:
	if ax <= ex {
		ey = 0
		goto aE
	}
	if bY < ax {
		ey = 0
		goto aE
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(iT)))
	ey = Cx
aE:
	if uint32(ey) < uint32(iV) {
		goto ia
	}
	vG = 4
	if uint32(ey) <= uint32(iV) {
		iT = iT - vG
		ax = ax - 1
		iU = iU - vG
		goto h6
	}
	goto cQ
h4:
	vE = bZ
	goto h5
h7:
	a1 = 0
	goto z
h8:
	Cw = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = Cw
	goto h9
ia:
	a1 = -1
	goto z
cS:
	a3 = -1
	goto o
cT:
	if b2 < ay {
		ja = -1
		goto ak
	}
	goto cU
cV:
	vM = a2
	goto cW
cX:
	i1 = eA
	goto cY
cZ:
	a3 = 0
	goto o
c1:
	vQ = 0
	goto c2
c3:
	a3 = 1
	goto o
c4:
	a3 = -1
	goto o
c5:
	vT = -1
	goto c6
ib:
	zc = 0
	eD = 0
	H = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(H == eD)|base.B2i32(H <= eD) != 0 {
		goto V
	}
	if H != 1 {
		goto ic
	}
	zi = zc
	v5 = eD
id:
	v6 = c + 544 + v5<<2
	D8 = int64(*(*uint32)(unsafe.Add(a, uint32(v6))))
	zj = D8*10 + zi
	*(*int32)(unsafe.Add(a, uint32(v6))) = base.I32_wrap_i64(zj) & 268435455
	kJ = int64(uint64(zj) >> 28)
ie:
	if kJ == 0 {
		goto V
	}
	v7 = 128
	if uint32(H) <= uint32(v7) {
		goto ig
	}
	v8 = H
ih:
	kK = kJ
	jf = H<<2 + a0 + 4
	jg = H
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jg != v8&65535 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto ib
c8:
	y4 = y3
	b3 = c + 1580
	vU = eC
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = b3 - 4
	D3 = int64(*(*uint32)(unsafe.Add(a, uint32(vV))))
	y5 = 10
	y6 = D3*y5 + y4
	vW = 268435455
	*(*int32)(unsafe.Add(a, uint32(vV))) = base.I32_wrap_i64(y6) & vW
	D4 = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	y7 = 28
	y8 = D4*y5 + int64(uint64(y6)>>(uint(y7)%64))
	*(*int32)(unsafe.Add(a, uint32(b3))) = base.I32_wrap_i64(y8) & vW
	kF = int64(uint64(y8) >> (uint(y7) % 64))
	jb = vU + 2
	if G&32766 != jb {
		y4 = kF
		b3 = b3 + 8
		vU = jb
		goto ik
	}
	if G&1 == 0 {
		kG = kF
		goto da
	}
	y9 = kF
	vX = jb
	goto c9
db:
	v0 = vZ
	goto dc
de:
	v1 = jd + 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v1)
	*(*int32)(unsafe.Add(a, uint32(jc))) = base.I32_wrap_i64(kH) & 268435455
	zb = int64(uint64(kH) >> 28)
	if base.B2i32(zb == 0) == 0 {
		kH = zb
		jc = jc + 4
		jd = v1
		goto dd
	}
	goto A
il:
	if bO == 0 {
		goto x
	}
	jh = c + 24
	zl = 0
	eE = 0
	I = int32(*(*int16)(unsafe.Add(a, uint32(jh))))
	if base.B2i32(I == eE)|base.B2i32(I <= eE) != 0 {
		goto W
	}
	if I != 1 {
		goto im
	}
	zr = zl
	wd = eE
in:
	we = c + 28 + wd<<2
	Eb = int64(*(*uint32)(unsafe.Add(a, uint32(we))))
	zs = Eb*10 + zr
	*(*int32)(unsafe.Add(a, uint32(we))) = base.I32_wrap_i64(zs) & 268435455
	kM = int64(uint64(zs) >> 28)
io:
	if kM == 0 {
		goto W
	}
	wf = 128
	if uint32(I) <= uint32(wf) {
		goto ip
	}
	wg = I
iq:
	kN = kM
	jj = I<<2 + jh + 4
	jk = I
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jk != wg&65535 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	goto il
ic:
	zd = zc
	b4 = c + 548
	v2 = eD
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v3 = b4 - 4
	D6 = int64(*(*uint32)(unsafe.Add(a, uint32(v3))))
	ze = 10
	zf = D6*ze + zd
	v4 = 268435455
	*(*int32)(unsafe.Add(a, uint32(v3))) = base.I32_wrap_i64(zf) & v4
	D7 = int64(*(*uint32)(unsafe.Add(a, uint32(b4))))
	zg = 28
	zh = D7*ze + int64(uint64(zf)>>(uint(zg)%64))
	*(*int32)(unsafe.Add(a, uint32(b4))) = base.I32_wrap_i64(zh) & v4
	kI = int64(uint64(zh) >> (uint(zg) % 64))
	je = v2 + 2
	if H&32766 != je {
		zd = kI
		b4 = b4 + 8
		v2 = je
		goto it
	}
	if H&1 == 0 {
		kJ = kI
		goto ie
	}
	zi = kI
	v5 = je
	goto id
ig:
	v8 = v7
	goto ih
ij:
	v9 = jg + 1
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(v9)
	*(*int32)(unsafe.Add(a, uint32(jf))) = base.I32_wrap_i64(kK) & 268435455
	zk = int64(uint64(kK) >> 28)
	if base.B2i32(zk == 0) == 0 {
		kK = zk
		jf = jf + 4
		jg = v9
		goto ii
	}
	goto V
W:
	goto x
im:
	zm = zl
	b5 = c + 32
	wa = eE
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = b5 - 4
	D9 = int64(*(*uint32)(unsafe.Add(a, uint32(wb))))
	zn = 10
	zo = D9*zn + zm
	wc = 268435455
	*(*int32)(unsafe.Add(a, uint32(wb))) = base.I32_wrap_i64(zo) & wc
	Ea = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	zp = 28
	zq = Ea*zn + int64(uint64(zo)>>(uint(zp)%64))
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.I32_wrap_i64(zq) & wc
	kL = int64(uint64(zq) >> (uint(zp) % 64))
	ji = wa + 2
	if I&32766 != ji {
		zm = kL
		b5 = b5 + 8
		wa = ji
		goto iu
	}
	if I&1 == 0 {
		kM = kL
		goto io
	}
	zr = kL
	wd = ji
	goto in
ip:
	wg = wf
	goto iq
is:
	wh = jk + 1
	*(*uint16)(unsafe.Add(a, uint32(jh))) = uint16(wh)
	*(*int32)(unsafe.Add(a, uint32(jj))) = base.I32_wrap_i64(kN) & 268435455
	zt = int64(uint64(kN) >> 28)
	if base.B2i32(zt == 0) == 0 {
		kN = zt
		jj = jj + 4
		jk = wh
		goto ir
	}
	goto W
ht:
	eF = c + 1572
	jl = c + 1056
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+2)))
	CG = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	jm = eF
	jn = eF
	jo = CF
	jp = CG
	eG = jm
	b6 = jn
	wi = jo
	wj = jp
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = base.I32_extend16_s(wi)
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(b6)+2)))
	b8 = base.I32_extend16_s(wj) + b7
	wk = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	jq = wk + a4
	if b8 < jq {
		jm = b6
		jn = eG
		jo = a4
		jp = wk
		eG = jm
		b6 = jn
		wi = jo
		wj = jp
		goto iv
	}
	wl = 1
	eH = int32(*(*int16)(unsafe.Add(a, uint32(jl)+2)))
	wm = int32(*(*int16)(unsafe.Add(a, uint32(jl))))
	az = eH + wm
	if b8+wl < az {
		goto iw
	}
	if az < b8 {
		jA = wl
		goto aF
	}
	if jq <= b7 {
		goto ix
	}
iy:
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+2)))
	if a4 < b7 {
		goto iz
	}
	wn = CH
iA:
	wo = base.I32_extend16_s(wn)
	if eH < wo {
		goto iB
	}
	jr = wo
iC:
	if az <= jr {
		goto iD
	}
	eI = 2
	wp = az << (uint(eI) % 32)
	af = az
	js = eG + wp - b7<<(uint(eI)%32)
	jt = jl + wm<<(uint(eI)%32)
	ju = b6 + wp - a4<<(uint(eI)%32)
	wq = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= b7 {
		jv = 0
		goto aG
	}
	if b8 < af {
		jv = 0
		goto aG
	}
	CI = *(*int32)(unsafe.Add(a, uint32(js)))
	jv = CI
aG:
	if af <= a4 {
		jw = 0
		goto aH
	}
	if jq < af {
		jw = 0
		goto aH
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = CJ
aH:
	if base.B2i32(af <= eH)|base.B2i32(az < af) != 0 {
		goto iF
	}
	CK = *(*int32)(unsafe.Add(a, uint32(jt)))
	wr = CK
iG:
	jx = wr + wq
	jy = jv + jw
	if uint32(jx) < uint32(jy) {
		goto iH
	}
	ws = jx - jy
	if 1 < uint32(ws) {
		goto iI
	}
	jz = 4
	wt = af - 1
	if jr < wt {
		af = wt
		js = js - jz
		jt = jt - jz
		ju = ju - jz
		wq = ws << 28
		goto iE
	}
	if jx != jy {
		goto iJ
	}
	wu = 0
iK:
	jA = wu
aF:
	a5 = jA
r:
	if a5 < 0 {
		goto j
	}
	CL = *(*int32)(unsafe.Add(a, uint32(l4)))
	jB = d3 + CL - 1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if a5 != 0 {
		goto iL
	}
	if jC&1 == 0 {
		goto j
	}
	CN = jC + 1
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(CN)
	goto j
iw:
	a5 = -1
	goto r
ix:
	if b8 < az {
		jA = -1
		goto aF
	}
	goto iy
iz:
	wn = a4
	goto iA
iB:
	jr = eH
	goto iC
iD:
	a5 = 0
	goto r
iF:
	wr = 0
	goto iG
iH:
	a5 = 1
	goto r
iI:
	a5 = -1
	goto r
iJ:
	wu = -1
	goto iK
iL:
	CM = jC + 1
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(CM)
	goto j
}
func Fn24305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	cq = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[88])))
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
	Fn24276(m, c+2000, l1, l7)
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
	Fn21831(m, c+2052)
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
	Fn21881(m, gI)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn21831(m, J)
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
	Fn21831(m, H)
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
	Fn21881(m, gW)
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
	aV = 9104265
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
	h = 25677624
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
	Fn24306(m, l0, l1, l2, l3, ac, l7)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24307(m, l0, l1, ac, l7)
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
	Fn24308(m, l6, ac, 43, l7)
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
	B = Fn23012(m, d, aW)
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
	cC = Fn21877(m, C, B, d+828)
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
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[89])))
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
	Fn21831(m, d+772)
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
	cH = Fn23018(m, B)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	cJ = Fn23018(m, aW)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn23018(m, d+640)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cN = Fn23018(m, d+576)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cP = Fn23018(m, d+512)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cR = Fn23018(m, d+448)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn23018(m, d+384)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn23018(m, d+320)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cX = Fn23018(m, d+256)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cZ = Fn23018(m, d+192)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c1 = Fn23018(m, d+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c3 = Fn23018(m, d - -64)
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
	a6 = 9104265
	goto X
P:
	al = 9104265
	goto l
R:
	al = 9104265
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
	Fn21831(m, c+2052)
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
	v = Fn24312(m, c+2704, l0, 8695246, 8553447)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2644)) = uint16(i)
	j = 25677624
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
	bj = Fn21986(m, c+1796, l0)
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
	Fn24313(m, c+2932, bj, l2, bk, c+2000, l7)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ds = Fn21981(m, bj)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1732)) = uint16(k)
	l = 25677624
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
	bl = Fn21986(m, c+884, l0)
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
	Fn24313(m, c+2824, bl, l2, bm, c+1088, l7)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn21981(m, bl)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+824)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 25677624
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1668)))
	if dB&1 == 0 {
		goto ai
	}
	aq = c + 748
	bn = 8553447
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn
	m.StepsLeft = b - 1
	dE = Fn26283(m, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dE
	gY = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gY
	bo = c + 756
	m.StepsLeft = b - 1
	Fn24314(m, bo, c+8, l0, l2, l7)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+688)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, c+680, bo, ar, ar, l7)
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
	as = Fn23012(m, bp, c+1088 - -64)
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
	dK = Fn23024(m, as, c+1408)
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
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 25677624
	K = c + 548
	m.StepsLeft = b - 1
	Fn23772(m, K, bp, 0, 1, l7)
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
	Fn23777(m, c+484, au, br, bs, bs)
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
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[90]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+dY<<1)+uint32(_consts[91]))))
	O = n&31 + dZ<<2
c:
	bv = 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(bv)%32))+uint32(_consts[91]))))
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
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[90]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+d9<<1)+uint32(_consts[91]))))
	Q = p&31 + ea<<2
d:
	bz = 1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(bz)%32))+uint32(_consts[91]))))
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677624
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
	bK = Fn22279(m, c+348, 57579108)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23775(m, bJ, bK, f, c+820, l7)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn23018(m, bK)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	et = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ev = Fn23018(m, c+484)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ex = Fn23771(m, c+548)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ez = Fn23018(m, c+616)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eB = Fn23771(m, bJ)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eD = Fn23018(m, c+756)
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
	aB = Fn23012(m, c+284, c+820)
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
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 25677624
	bN = 1
	m.StepsLeft = b - 1
	Fn23772(m, e+316, aB, bN, bN, l7)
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
	W = Fn23012(m, e+252, aC)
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
	eN = Fn23024(m, W, c+2320)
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
	fj = Fn23018(m, W)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
u:
	m.StepsLeft = b - 1
	fl = Fn23771(m, e+316)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.G0 = e + 384
	m.StepsLeft = b - 1
	fn = Fn23018(m, aB)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
aG:
	z = c + 220
	m.StepsLeft = b - 1
	bW = Fn21986(m, c+16, l0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24315(m, z, bW, 8553447, c+2000, c+1088, l7)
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
	fv = Fn21877(m, X, z, A+-4)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[89])))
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
	Fn21831(m, A+-60)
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
	fA = Fn23018(m, z)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fC = Fn21981(m, bW)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	fQ = Fn23018(m, c+820)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fS = Fn23018(m, c+1728)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn23018(m, c+1664)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fW = Fn23018(m, c+1600)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fY = Fn23018(m, c+1536)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f0 = Fn23018(m, c+1472)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f2 = Fn23018(m, c+1408)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f4 = Fn23018(m, c+1344)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn23018(m, c+1280)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f8 = Fn23018(m, c+1216)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ga = Fn23018(m, c+1152)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gc = Fn23018(m, c+1088)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn23018(m, c+2640)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn23018(m, c+2576)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn23018(m, c+2512)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gk = Fn23018(m, c+2448)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gm = Fn23018(m, c+2384)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gp = Fn23018(m, c+2320)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gr = Fn23018(m, c+2256)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gt = Fn23018(m, c+2192)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gv = Fn23018(m, c+2128)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gx = Fn23018(m, c+2064)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gz = Fn23018(m, c+2000)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, v - -64)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, v+8)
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
	dd = Fn24267(m, bb, an, l7)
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
	Fn23071(m, bh)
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
	Fn21881(m, dl)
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
	fI = Fn23771(m, c+548)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn23018(m, c+616)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fM = Fn23771(m, c+680)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fO = Fn23018(m, c+756)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto e
aj:
	m.StepsLeft = b - 1
	fE = Fn23771(m, c+680)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fG = Fn23018(m, c+756)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto e
ai:
	m.StepsLeft = b - 1
	dC = Fn23024(m, c+820, c+1664)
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
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[91]))))
	O = n&31 + dW<<2
	goto c
aq:
	if uint32(n) < 56320 {
		goto aZ
	}
	bu = 0
a0:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+bu)+uint32(_consts[91]))))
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
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[90]))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+d4<<1)+uint32(_consts[91]))))
	P = o&31 + d5<<2
g:
	bx = 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(bx)%32))+uint32(_consts[91]))))
	if int32(base.Ui32(int32(28672))>>(uint(d6)%32))&bx == 0 {
		aA = r
		goto p
	}
	goto as
a1:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[91]))))
	P = o&31 + d2<<2
	goto g
a2:
	if uint32(o) < 56320 {
		goto a3
	}
	bw = 0
a4:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+bw)+uint32(_consts[91]))))
	P = o&31 + d3<<2
	goto g
a3:
	bw = 640
	goto a4
au:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[91]))))
	Q = p&31 + d7<<2
	goto d
av:
	if uint32(p) < 56320 {
		goto a5
	}
	by = 0
a6:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+by)+uint32(_consts[91]))))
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
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[90]))))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+ee<<1)+uint32(_consts[91]))))
	R = q&31 + ef<<2
h:
	bE = 1
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(bE)%32))+uint32(_consts[91]))))
	if int32(base.Ui32(int32(28672))>>(uint(eg)%32))&bE != 0 {
		ay = ay - 2
		bB = bC
		goto a7
	}
	az = bC
	S = ax
	goto q
a8:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[91]))))
	R = q&31 + ec<<2
	goto h
a9:
	if uint32(q) < 56320 {
		goto ba
	}
	bD = 0
bb:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+bD)+uint32(_consts[91]))))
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
	el = Fn23267(m, T)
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
	Fn24308(m, l6, c+2000, 43, l7)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aG
bc:
	m.StepsLeft = b - 1
	ff = Fn23771(m, e+120)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fh = Fn23018(m, e+188)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto f
bd:
	m.StepsLeft = b - 1
	fd = Fn23018(m, e+188)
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
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = 25677624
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
	Fn23773(m, e+316, W, e+188, l7)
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
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 25677624
	aE = e + 120
	bU = e + 188
	m.StepsLeft = b - 1
	Fn23772(m, aE, bU, 0, 1, l7)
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
	e0 = Fn24371(m, e+24, aE, 43, e)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e2 = Fn23026(m, t+-64, bO)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = 57580040
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = e4
	g0 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(t))) = g2
	m.StepsLeft = b - 1
	e5 = Fn23018(m, bO)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e7 = Fn23771(m, aE)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e9 = Fn23018(m, bU)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fb = Fn23018(m, W)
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
	eS = Fn23024(m, e+188, aB)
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
	b6 = 9104265
	goto aS
aK:
	aN = 9104265
	goto x
aM:
	aN = 9104265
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
	Fn23071(m, cb)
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
	Fn23071(m, ch)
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
	Fn21881(m, gP)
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
	Fn23071(m, cn)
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
func Fn24964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	eO = Fn26510(m, l3+292, l1+4, 5, 108, 111, 67, 85)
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
	e3 = Fn24956(m, l3, l4)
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
	l = Fn21879(m, 56)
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
	cK = Fn22909(m, fq)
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
	Fn22953(m, f4)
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
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25677396
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677256
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 52
	fs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bo < fs {
		goto br
	}
	ai = int32(*(*int16)(unsafe.Add(a, _consts[92])))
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
	fw = Fn22895(m, k, cN+1)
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
	k = Fn21879(m, 152)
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
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	bq = fu
	goto bt
bu:
	if bp <= ai {
		goto bv
	}
	br = 2
bw:
	cO = br<<1 + 57597936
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
	bu = br<<(uint(cT)%32) + bt<<(uint(cT)%32) + 57597936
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
	fW = Fn22894(m, fT, fU, fV)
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
	f2 = Fn22897(m, f1, bG)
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
	g = Fn24966(m, l3+20)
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
	aE = Fn24829(m, bP, aB)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gl+int32(uint32(aE)>>24)))))
	dM = 0
	if base.B2i32(2 <= uint32(aE))&base.B2i32(dL == dM) == dM {
		goto cw
	}
	m.StepsLeft = b - 1
	gm = Fn24947(m, n, aE)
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
	aH = Fn24829(m, bP, 25)
	a = m.M
	b = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(gn+int32(uint32(aH)>>24)))))
	dR = 0
	if base.B2i32(2 <= uint32(aH))&base.B2i32(dQ == dR) == dR {
		goto cD
	}
	m.StepsLeft = b - 1
	gp = Fn24947(m, n, aH)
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
	Fn24946(m, g, i, C, s, l4)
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
	Fn21881(m, gK)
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
	aU = Fn24829(m, b4, aR)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(aU)>>24)))))
	eq = 0
	if base.B2i32(2 <= uint32(aU))&base.B2i32(ep == eq) == eq {
		goto cS
	}
	m.StepsLeft = b - 1
	gT = Fn24947(m, g, aU)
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
	aX = Fn24829(m, b4, 25)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(gU+int32(uint32(aX)>>24)))))
	ev = 0
	if base.B2i32(2 <= uint32(aX))&base.B2i32(eu == ev) == ev {
		goto cZ
	}
	m.StepsLeft = b - 1
	gV = Fn24947(m, g, aX)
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
func Fn25074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 25677624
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8412240
	bN = d
S:
	m.StepsLeft = b - 1
	im = Fn23018(m, bN+128)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25677624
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8776247
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = d
b:
	m.StepsLeft = b - 1
	ik = Fn23018(m, k - -64)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8661674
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
	fP = Fn23030(m, l2, cK, a0)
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
	ga = Fn25076(m, l0, l2, l3, l0+200, f9, -1, l6)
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
	gg = Fn25050(m, gf, C, e, aw)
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
	Fn25077(m, l0, C, e, a7, K, ax, l6)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8776311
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
	A = Fn25069(m, l0, l1, l5, l6)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8774928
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
		*(*int32)(unsafe.Add(a, uint32(l5))) = 8774989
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
	fd = Fn25072(m, l0, af, ag, base.I64_extend_i32_s(l1|8), l6)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8477813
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 57612716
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
	cq = Fn24821(m, f+8, l6)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8662138
	m.StepsLeft = b - 1
	fp = Fn24818(m, f+8)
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
	fr = Fn24818(m, f+8)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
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
	cE = 8604461
br:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cE
	m.StepsLeft = b - 1
	fF = Fn23018(m, d)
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
	fH = Fn23018(m, d)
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
	cD = Fn25048(m, fC, d, l0+200, fD)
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
	cE = 9011894
	goto br
x:
	m.StepsLeft = b - 1
	ih = Fn25076(m, l0, d+128, d - -64, l0+200, eu, et, l6)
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
	fU = Fn23030(m, l3, cQ, a3)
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
	Fn25037(m, gm, C, e, ba, l6)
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25677396
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677256
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 540
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	gB = Fn22145(m, gA, W, h)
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
	ie = Fn22904(m, h)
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
	bg = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = bg
	*(*uint16)(unsafe.Add(a, uint32(c)+364)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = bg
	*(*uint16)(unsafe.Add(a, uint32(c)+300)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = bg
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = da
	*(*int32)(unsafe.Add(a, uint32(c))) = 25696456
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h == da {
		goto bE
	}
	m.StepsLeft = b - 1
	gD = Fn22913(m, h)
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
	gI = Fn22915(m, gH, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gK = Fn22914(m, gJ, de)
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
	gU = Fn23379(m, gT, bj)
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
	h6 = Fn23223(m, c)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h8 = Fn23018(m, c+296)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ia = Fn23018(m, c+360)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn23018(m, c+424)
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
	gO = Fn22915(m, gN, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gQ = Fn22914(m, gP, bh)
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
	he = Fn23054(m, o, dN, dP, e, 0, q)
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
	hj = Fn23054(m, E, dQ, dS, e, 0, q-x)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hl = Fn23029(m, hj, dk)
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
	hD = Fn23056(m, o, e, s, 2147483647)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hF = Fn23056(m, E, e, s, 2147483647)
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
	P = Fn25050(m, hK, C, o, ej)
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
	hO = Fn25050(m, hN, C, E, ek)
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
	h5 = Fn23379(m, h4, bL)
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
	g9 = Fn23267(m, bq+dC)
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
	hI = Fn23056(m, o, g, j, 2147483647)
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
	hB = Fn23029(m, o, O)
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
	hz = Fn23029(m, o, ac)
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
	Fn25037(m, hT, C, c+296, bI, l6)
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
	Fn25077(m, l0, C, c+360, ep, P, bI, l6)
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
	hZ = Fn22915(m, hY, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	h1 = Fn22914(m, h0, bJ)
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
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8477842
	k = d
	goto b
}
