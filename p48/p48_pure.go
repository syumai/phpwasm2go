package p48

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p42"
	"math"
	"unsafe"
)

func Fn1115(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, cH, a4, h, cI, I, J, a5, i, cJ, a6, cK, cL, cM, cN, aj int32
	var t, ak, a7, cO, a8, a9, ba, cP, bb, K, cQ, cR, cS, cT, cU, bc int32
	var bd, cV, cW, cX, be, u, bf, v, al, cY, cZ, p, bg, c0, c1, c2 int32
	var bh, bi, c3, c4, am, an, j, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, bj, di, dj, dk, L, bk, dl, dm, bl, dn, c, do int32
	var dp, dq, N, dr, bm, bn, ao, ap, aq, ar, q, ds, dt, du, dv, bo int32
	var dw, bp, bq, as, O, dx, dy, dz, br, dA, bs, bt, bu, bv, w, dB int32
	var dC, dD, dE, bw, dF, bx, at, f, dG, by, dH, dI, au, av, dJ, bz int32
	var aw, bA, P, Q, dK, bB, dL, dM, bC, ax, bD, ay, az, bE, dN, dO int32
	var dP, bF, dQ, k, dR, d, dS, x, dT, aA, aB, R, S, T, dU, dV int32
	var bG, dW, U, dX, dY, V, dZ, d0, d1, e, d2, d3, bH, bI, bJ, d4 int32
	var aC, bK, d5, d6, aD, d7, bL, d8, d9, ea, eb, ec, ed, ee, bM, ef int32
	var eg, eh, ei, W, ej, aE, aF, ek, el, em, en, eo, ep, aG, aH, eq int32
	var er, X, es, bN, bO, bP, et, aI, aJ, eu, bQ, bR, ev, ew, ex, ey int32
	var ez, eA, l, y, eB, g, z, eC, aK, Y, Z, aa, eD, eE, bS, eF int32
	var aL, aM, bT, eG, eH, ab, eI, bU, aN, ac, aO, bV, bW, bX, eJ, bY int32
	var bZ, b0, b1, b2, aP, b3, b4, b5, b6, eK, b7, aQ, b8, aR, eL, b9 int32
	var A, eM, ca, eN, eO, eP, eQ, eR, eS, eT, eU, cb, cc, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, ad, r, e3, e4, B, C, e5, cd, e6, ce, e7 int32
	var cf, e8, e9, fa, fb, ae, aS, fc, n, fd, cg, o, ch, af, fe, D int32
	var E, ff, ci, fg, fh, cj, ck, fi, cl, cm, cn, fj, aT, co, aU, aV int32
	var fk, cp, cq, aW, cr, cs, ct, fl, cu, fm, aX, fn, fo, fp, ag, aY int32
	var aZ, fq, cv, cw, ah, fr, F, G, fs, cx, ft, fu, fv, cy, cz, a0 int32
	var cA, cB, fw, cC, fx, fy, fz, fA, a1, s, cD, fB, cE, fC, fD, a2 int32
	var a3, H, cF, fE, cG, fF, fG int32
	var fH, fI int64
	var fJ, fK, fL, fM float64
	_, _, _, _, _, _, _, _, _, _, _, _ = c8, di, dp, dt, dy, dC, dG, dH, ed, eo, eY, fz
	ai = 0
	cH = m.G0
	a4 = 16
	h = cH - a4
	m.G0 = h
	cI = m.G0
	I = cI - a4
	m.G0 = I
	J = h + 8
	if base.F64_gt(l2, float64(2.147483647e+09)) != 0 {
		goto r
	}
	if base.F64_gt(l3, float64(2.147483647e+09)) != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if a5 != 0 {
		goto t
	}
	am = ai
u:
	if base.B2i32(J == 0)|am != 0 {
		j = am
		goto v
	}
	an = 8779518
f:
	*(*int32)(unsafe.Add(a, uint32(J))) = an
g:
	j = 0
v:
	m.G0 = I + 16
	if j == 0 {
		goto w
	}
	if l5 == 0 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if da == 0 {
		goto h
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if db&64 == 0 {
		goto x
	}
y:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = l5
h:
	if l6 == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if de == 0 {
		goto i
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if df&64 == 0 {
		goto z
	}
A:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dh)+20)) = l6
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l7 != 0 {
		goto B
	}
	L = bj
C:
	*(*float64)(unsafe.Add(a, uint32(L)+40)) = l3
	*(*float64)(unsafe.Add(a, uint32(L)+32)) = l2
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+76)) = uint8(base.B2i32(l4 != bk))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(l2, l3), float64(1000)))
	m.StepsLeft = b - 1
	dl = Fn11611(m, 8475198, 26)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 1 {
		l = bk
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dn = m.G0
	c = dn - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn11971(m, j, bl, 4, 298, 299)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dp = Fn11962(m, c+8, 15, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bm = 15
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bm
	bn = dr + N
	fH = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(bn)+23)) = fI
	ao = j
	ap = bm
	aq = N
	ar = bl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto E
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+aq)+16)) = uint8(at)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	dG = 75658244
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if by == at {
		goto F
	}
	au = by
G:
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = *(*int32)(unsafe.Add(a, uint32(av+(dJ|au)<<2)))
	if bz == -1 {
		goto k
	}
	aw = bz + av
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bA == f {
		ay = aw
		goto l
	}
	P = aw
	Q = bA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(Q == 0)|base.B2i32(dK != au) != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bB != dL {
		goto m
	}
	m.StepsLeft = b - 1
	dM = Fn26270(m, Q+16, f+16, bB)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		ay = P
		goto l
	}
m:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bC == -1 {
		goto k
	}
	ax = bC + av
	bD = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bD != f {
		P = ax
		Q = bD
		goto H
	}
	ay = ax
l:
	az = ay
I:
	if az == 0 {
		k = at
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	dN = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	if dN == dO {
		goto J
	}
	bF = 0
	m.StepsLeft = b - 1
	Fn9110(m, bF, 2, 8748762, bF)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	k = 0
n:
	if k == 0 {
		l = f
		goto j
	}
	dR = m.G0
	d = dR - 288
	m.G0 = d
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	x = Fn9571(m, dS<<2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = x
	R = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA != R {
		goto L
	}
	S = aA
	T = aA<<2 + x - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= S {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dX&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = U
	V = ai
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) < uint32(dZ) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn9523(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.G0 = d + 288
	a1 = f
S:
	if a1 == 0 {
		goto b
	}
	s = a1
T:
	cD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cD&64 != 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	cE = fB - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto b
	}
	if cD&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn9523(m, s)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
b:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j != 0 {
		goto V
	}
o:
	m.G0 = h + 16
	m.StepsLeft = b
	return
W:
	m.StepsLeft = b - 1
	Fn12104(m, 1, 8651079, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if J == 0 {
		goto g
	}
	an = 8426204
	goto f
s:
	if J == 0 {
		goto g
	}
	an = 8426220
	goto f
t:
	m.StepsLeft = b - 1
	i = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11433(m, i, a5, a6, a6)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = cN
	t = cM
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bc != 0 {
		goto Z
	}
	bi = ai
aa:
	m.StepsLeft = b - 1
	Fn11494(m, i)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9568(m, i)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 == 0 {
		am = bi
		goto u
	}
a:
	m.StepsLeft = b
	return
Y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if ak == 0 {
		goto c
	}
	if ak == 10 {
		goto ab
	}
	a8 = t
	a9 = ak
ac:
	if a9&255 != 6 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = bb + 16
	m.StepsLeft = b - 1
	cQ = Fn26283(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cR = Fn26271(m, K, 58, cQ+1)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto ae
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	m.StepsLeft = b - 1
	Fn11480(m, i, K, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
c:
	aj = aj - 1
	t = t + (cL<<1&8 ^ 24)
	goto X
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	a8 = a7 + 8
	a9 = cO
	goto ac
ad:
	ba = 0
	m.StepsLeft = b - 1
	Fn9110(m, ba, 2, 8409333, ba)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8663832, I)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
Z:
	m.StepsLeft = b - 1
	bd = Fn9579(m, bc, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = 0
	u = cX
	bf = be
	v = be
	al = cW
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = v
		bi = bd
		goto aa
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cY&4 != 0 {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	p = cZ
	bg = u + 24
ah:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if c0 != 0 {
		goto ai
	}
	bh = v
aj:
	u = bg
	bf = p
	v = bh
	al = al - 1
	goto af
ag:
	p = bf
	bg = u + 16
	goto ah
ai:
	if p == 0 {
		goto W
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if c1&64 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(bd+v<<2))) = p
	bh = v + 1
	goto aj
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c2 + 1
	goto al
w:
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	c8 = Fn10155(m, c6, c7, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto o
x:
	dc = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dc + 1
	goto y
z:
	dg = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dg + 1
	goto A
B:
	m.StepsLeft = b - 1
	di = Fn688(m, bj, l7)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = dk
	goto C
j:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eB = m.G0
	g = eB - 1056
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn9579(m, y, 4)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aK = z
	Y = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != y {
		goto an
	}
	Z = y
	aa = y<<2 + z - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= Z {
		goto ap
	}
	aL = z
	aM = y
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn9523(m, z)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.G0 = g + 1056
	m.StepsLeft = b - 1
	e1 = Fn505(m, l0)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1|base.B2i32(l == 0) != 0 {
		a1 = l
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	r = Fn9600(m, 1, 12)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if e4&64 != 0 {
		goto as
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	C = Fn9521(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 644245094401
	cd = C + 16
	if B != 0 {
		goto at
	}
au:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cd+B))) = uint8(e6)
	ce = C
av:
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	e7 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	cf = Fn9600(m, e7, 24)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cf
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	ae = fa
	aS = fb
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		goto ax
	}
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	fy = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	fz = Fn11724(m, fx, r, fy)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	s = l
	goto T
E:
	q = ap + 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ds) <= uint32(q) {
		goto ay
	}
	bo = aq
az:
	dw = 91
	*(*uint8)(unsafe.Add(a, uint32(bo+q+15))) = uint8(dw)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	O = as + q
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(dx) <= uint32(O) {
		goto aA
	}
	bs = q
	bt = bp
aB:
	if as != 0 {
		goto aC
	}
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = O
	w = O + 1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(dB) <= uint32(w) {
		goto aE
	}
	bw = bv
aF:
	dF = 93
	*(*uint8)(unsafe.Add(a, uint32(w+bw+15))) = uint8(dF)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = w
	ao = ao + 4
	ap = w
	aq = bx
	ar = ar - 1
	goto D
ay:
	m.StepsLeft = b - 1
	dt = Fn11962(m, c+8, q, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = dv
	goto az
aA:
	m.StepsLeft = b - 1
	dy = Fn11962(m, c+8, O, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = dA
	bt = br
	goto aB
aC:
	bu = 16
	base.MemoryCopy(m, bs+bt+bu, bq+bu, as)
	goto aD
aE:
	m.StepsLeft = b - 1
	dC = Fn11962(m, c+8, w, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = dE
	goto aF
F:
	m.StepsLeft = b - 1
	dH = Fn11993(m, f)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = dI
	goto G
k:
	az = 0
	goto I
J:
	dP = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	k = dP
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	aB = aB + 4
	R = R + 1
	goto K
N:
	m.StepsLeft = b - 1
	dU = Fn26214(m)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	bG = x + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), float64(4.656612873077393e-10)), base.F64_convert_i32_u(S)))<<2
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	*(*int32)(unsafe.Add(a, uint32(bG))) = dV
	S = S - 1
	T = T - 4
	goto M
O:
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dY + 1
	goto P
R:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(x+V<<2)))
	e = d0 + d1*24
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d3
	bH = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = d2 + bH
	bI = d + bH
	m.StepsLeft = b - 1
	bJ = Fn9301(m, bI, 255, 8421754, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aC = 0
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = *(*float64)(unsafe.Add(a, uint32(aD)+32))
	fK = *(*float64)(unsafe.Add(a, uint32(aD)+40))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+76)))
	m.StepsLeft = b - 1
	bL = Fn690(m, 2, bK+16, d5, d6, fJ, fK, d7, aC, aC)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+24))
	m.StepsLeft = b - 1
	Fn689(m, bL, ea)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = bL
	m.StepsLeft = b - 1
	ed = Fn11473(m, ec, bI, bJ, d+272)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	m.StepsLeft = b - 1
	W = Fn504(m, l0, bM+16, ef, eg, ei, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aE = aC
	aF = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aF) < uint32(ek) {
		goto aH
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = W
	m.StepsLeft = b - 1
	eo = Fn11473(m, en, d+16, bJ, d+272)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	aG = 4
	aH = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(eq) <= uint32(aH) {
		goto aJ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bQ = eu + aG
	bR = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	ev = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	m.StepsLeft = b - 1
	ex = Fn504(m, l0, bR+16, ev, ew, 0, 1)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn499(m, W, ex)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	aG = aG + 8
	aH = aH + 1
	goto aI
aH:
	el = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn11727(m, W+8, el+aE)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aE = aE + 4
	aF = aF + 1
	goto aG
aJ:
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er == X {
		V = V + 1
		goto Q
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = 2
	bO = es + X<<(uint(bN)%32)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+2)))
	aI = l0 + 20 + bP<<(uint(bN)%32)
	aJ = bP
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(aJ) <= uint32(et)) {
		X = X + 1
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	aI = aI + 4
	aJ = aJ + 1
	goto aL
an:
	*(*int32)(unsafe.Add(a, uint32(aK))) = Y
	aK = aK + 4
	Y = Y + 1
	goto am
ap:
	m.StepsLeft = b - 1
	eD = Fn26214(m)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	bS = z + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(eD), float64(4.656612873077393e-10)), base.F64_convert_i32_u(Z)))<<2
	eF = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	*(*int32)(unsafe.Add(a, uint32(bS))) = eE
	Z = Z - 1
	aa = aa - 4
	goto ao
ar:
	bT = 2
	eG = *(*int32)(unsafe.Add(a, uint32(aL)))
	eH = *(*int32)(unsafe.Add(a, uint32(j+eG<<(uint(bT)%32))))
	ab = eH + 16
	m.StepsLeft = b - 1
	eI = Fn26283(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bU = Fn26271(m, ab, 58, eI+1)
	a = m.M
	b = m.StepsLeft
	aN = bU + 1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = aN + 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	bV = aO & 255
	if base.B2i32(bV == 32)|base.B2i32(4294967290 < uint32(aO-14)) != 0 {
		aN = ac
		goto aM
	}
	bW = 1
	switch bV - 43 {
	case 0:
		bX = bW
		goto p
	default:
	case 2:
		goto aN
	}
	bY = ac - 1
	bZ = aO
	b0 = bW
aO:
	b1 = 0
	b2 = bZ - 48
	if uint32(b2) <= 9 {
		goto aP
	}
	aQ = b1
aQ:
	if b0 != 0 {
		goto aR
	}
	b8 = aQ
aS:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = *(*float64)(unsafe.Add(a, uint32(aR)+32))
	fM = *(*float64)(unsafe.Add(a, uint32(aR)+40))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+76)))
	b9 = 0
	m.StepsLeft = b - 1
	A = Fn690(m, bT, ab, bU-ab, b8, fL, fM, eL, b9, b9)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	Fn573(m, A, eN, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+24))
	m.StepsLeft = b - 1
	Fn689(m, A, eR)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eU
	cb = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + cb
	cc = g + cb
	m.StepsLeft = b - 1
	eV = Fn9301(m, cc, 1024, 8421754, g)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+1048)) = 13
	*(*int32)(unsafe.Add(a, uint32(g)+1040)) = A
	m.StepsLeft = b - 1
	eY = Fn11473(m, eX, cc, eV, g+1040)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aL = aL + 4
	aM = aM - 1
	goto aq
p:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bY = ac
	bZ = eJ
	b0 = bX
	goto aO
aN:
	bX = 0
	goto p
aP:
	aP = bY + 1
	b3 = b2
	b4 = b1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 10
	b6 = b4*b5 - b3
	eK = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	b7 = eK - 48
	if uint32(b7) < uint32(b5) {
		aP = aP + 1
		b3 = b7
		b4 = b6
		goto aT
	}
	aQ = b6
	goto aQ
aR:
	b8 = 0 - aQ
	goto aS
as:
	ce = l
	goto av
at:
	base.MemoryCopy(m, cd, l+16, B)
	goto au
ax:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if fc == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	if fd != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = cf + cg*24
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if fe&64 != 0 {
		goto aU
	}
	D = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	E = Fn9521(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 644245094401
	ci = E + 16
	if D != 0 {
		goto aV
	}
aW:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(ci+D))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = fh
	ck = E
aX:
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	fi = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(fi)
	cl = n + 8
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cm
	m.StepsLeft = b - 1
	cn = Fn9521(m, cm<<2)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(n+32))) = aT
	if aT != 0 {
		goto aY
	}
	co = 0
aZ:
	aU = cn
	aV = co
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cn
	ct = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if ct == 0 {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	m.StepsLeft = b - 1
	cu = Fn9600(m, fl, 8)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cu
	aX = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fn = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	ag = fo
	aY = cu
	aZ = fp
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto q
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if fq != 0 {
		goto a3
	}
	cC = aY
a4:
	ag = ag + (fn<<1&8 ^ 24)
	aY = cC
	aZ = aZ - 1
	goto a2
d:
	ae = ae + (e9<<1&8 ^ 24)
	aS = aS - 1
	goto aw
aU:
	cj = ch
	ck = af
	goto aX
aV:
	base.MemoryCopy(m, ci, af+16, D)
	goto aW
aY:
	co = aT + 8
	goto aZ
a1:
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	cp = n + 32
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq == 0 {
		goto a5
	}
	aW = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW
	if aW != 0 {
		goto a6
	}
	cr = 0
a7:
	cs = cr
a8:
	aU = aU + 4
	aV = cs
	goto a0
a5:
	cs = 0
	goto a8
a6:
	cr = aW + 8
	goto a7
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cg + 1
	goto d
a3:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ah = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if fr&64 != 0 {
		goto a9
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.StepsLeft = b - 1
	G = Fn9521(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	cx = G + 16
	if F != 0 {
		goto ba
	}
bb:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(cx+F))) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	cy = G
	cz = fv
	a0 = fu
bc:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cA + 1
	cB = a0 + cA<<3
	*(*int32)(unsafe.Add(a, uint32(cB))) = cy
	fw = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*uint16)(unsafe.Add(a, uint32(cB)+4)) = uint16(fw)
	cC = a0
	goto a4
a9:
	cy = ah
	cz = cw
	a0 = aY
	goto bc
ba:
	base.MemoryCopy(m, cx, ah+16, F)
	goto bb
U:
	m.StepsLeft = b - 1
	Fn26296(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	a2 = j
	a3 = fD
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto o
be:
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cF&64 != 0 {
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = fE - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto e
	}
	if cF&128 != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn9523(m, H)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
e:
	a2 = a2 + 4
	a3 = a3 - 1
	goto bd
bf:
	m.StepsLeft = b - 1
	Fn26296(m, H)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn2220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cJ, c, cK, cL, cM, bd, cN, cO, cP, ah, be, bf, cQ, bg, bh int32
	var cR, ai, bi, cS, r, cT, cU, cV, bj, cW, d, cX, cY, bk, cZ, e int32
	var s, c0, c1, bl, c2, c3, u, c4, c5, c6, bm, c7, c8, bn, c9, v int32
	var da, db, bo, dc, dd, de, df, bp, j, dg, aj, dh, di, n, bq, ak int32
	var dj, dk, H, br, dl, bs, al, dm, dn, am, do, dp, U, an, dq, dr int32
	var ds, dt, bt, du, dv, dw, w, dx, bu, ao, dy, dz, dA, I, ap, bv int32
	var aq, bw, ar, bx, as, at, au, V, by, av, aw, bz, W, dB, J, ax int32
	var dC, bA, X, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bB, bC int32
	var bD, bE, bF, dO, dP, dQ, bG, dR, dS, dT, ay, dU, dV, o, az, bH int32
	var x, dW, bI, aA, dX, dY, dZ, y, d0, d1, d2, d3, d4, d5, bJ, d6 int32
	var aB, d7, d8, bK, d9, ea, Y, aC, eb, ec, ed, ee, aD, ef, eg, eh int32
	var ei, ej, aE, bL, bM, aF, ek, el, em, en, K, bN, eo, bO, ep, aG int32
	var eq, er, L, es, et, bP, eu, f, ev, ew, ex, bQ, ey, ez, eA, bR int32
	var aH, eB, eC, bS, aI, eD, bT, eE, bU, eF, bV, eG, eH, eI, Z, eJ int32
	var eK, eL, bW, eM, z, aJ, aK, eN, eO, eP, bX, eQ, eR, p, bY, bZ int32
	var eS, b0, g, N, eT, h, eU, b1, eV, l, eW, b2, eX, A, eY, b3 int32
	var eZ, e0, b4, e1, O, aa, e2, e3, e4, P, e5, Q, B, b5, e6, aL int32
	var b6, b7, C, aM, e7, e8, e9, aN, aO, b8, aP, fa, b9, fb, fc, fd int32
	var ca, cb, t, R, ab, aQ, fe, aR, ff, cc, fg, cd, aS, fh, D, ce int32
	var fi, aT, cf, cg, E, aU, fj, fk, fl, aV, aW, ch, aX, fm, ci, fn int32
	var fo, fp, cj, ck, fq, fr, cl, fs, cm, ft, aY, fu, aZ, a0, cn, co int32
	var fv, cp, fw, q, fx, fy, cq, fz, fA, cr, cs, fB, fC, ct, fD, ac int32
	var a1, fE, a2, fF, cu, fG, cv, a3, ad, fH, fI, fJ, fK, cw, cx, fL int32
	var fM, ae, fN, fO, a4, a5, a6, a7, af, a8, fP, a9, cy, cz, F, cA int32
	var cB, cC, fQ, fR, fS, fT, k, ag, i, cD, fU, fV, fW, fX, cE, fY int32
	var fZ, f0, f1, f2, f3, cF, f4, f5, f6, f7, f8, cG, f9, ba, cH, ga int32
	var gb, gc, S, gd, ge, gf, gg, gh, bb, bc, gi, gj, G, gk, cI int32
	var gl, gm int64
	_, _, _ = cT, f5, ge
	T = 0
	cJ = m.G0
	c = cJ - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = T
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 92
	m.StepsLeft = b - 1
	cL = Fn9648(m, cK, 9054186, c+16)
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
	bd = c + 100
	base.MemoryFill(m, bd, int32(0), int32(60))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	cO = Fn2272(m, bd, cN)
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
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if be == 10 {
		goto K
	}
	bg = ah
	bh = be
L:
	if bh&255 == 1 {
		goto M
	}
	ai = 0
	m.StepsLeft = b - 1
	bi = Fn2287(m, bg, ai, ai, ai, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bi
	r = bi
N:
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cT = Fn2290(m, c+100)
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
	bj = 0
	m.StepsLeft = b - 1
	Fn9110(m, bj, 2, 8405479, bj)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	G = c
h:
	m.StepsLeft = b - 1
	Fn2274(m, G+100)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cI = G
	goto J
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	bg = bf + 8
	bh = cQ
	goto L
M:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	r = cR
	goto N
l:
	m.StepsLeft = b - 1
	d = Fn15124(m, 58640092)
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
	Fn2196(m)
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
	bk = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = m.G0
	e = cZ - 288
	m.G0 = e
	s = c + 100
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bl = Fn15575(m, c0, c1, 8714893)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bl == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn15574(m, c3, bl)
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
	bm = Fn2269(m, c5, c6, 8508383)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bm != 0 {
		goto P
	}
	v = T
Q:
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	de = Fn15024(m, dd, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bp = de
S:
	if bp == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn15124(m, 58639640)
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
	bq = T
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
	br = n + 24
W:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	bs = 0
	if base.B2i32(dl == bs)|base.B2i32(H == bs) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn17278(m, H+16)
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
	Fn9110(m, 0, 2, 8716882, e - -64)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
i:
	n = br
	bq = H
	ak = ak - 1
	goto T
b:
	m.G0 = e + 288
	if z != 0 {
		bb = d
		bc = c
		goto m
	}
	aJ = c + 52
	aK = 0
	m.StepsLeft = b - 1
	Fn17759(m, aJ, aK, aK, d, aK)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn17760(m, aJ, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if bX == 0 {
		k = d
		ag = l1
		i = c
		cD = r
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eR = m.G0
	p = eR - 16
	m.G0 = p
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bY
	m.StepsLeft = b - 1
	bZ = Fn17761(m, eQ, aJ, bX, p+12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b0 = 0
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(d == bY)|base.B2i32(bZ == b0)|base.B2i32(g == b0) != 0 {
		goto Y
	}
	N = 0
	eT = m.G0
	h = eT - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	if g == N {
		goto Z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = eU
aa:
	if b1 <= 0 {
		a4 = d
		a5 = l1
		a6 = 1
		a7 = c
		af = p
		a8 = r
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	l = Fn18029(m, eV, 172, -1)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l != -1 {
		goto ab
	}
	aZ = N
ac:
	a0 = 0
	if aZ != 0 {
		goto ad
	}
	cn = g
ae:
	m.StepsLeft = b - 1
	co = Fn15114(m, cn, h+12, 58639516)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if co <= 0 {
		ae = a0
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
	fJ = Fn18035(m, cp, 172, 16, fI, co)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto ah
	}
	cx = a0
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn17007(m, fL, 9104265, 0)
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
	Fn17713(m, fN, 10109)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a4 = d
	a5 = l1
	a6 = ae
	a7 = c
	af = p
	a8 = r
o:
	m.G0 = h + 16
	fP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a9 = a4
	cy = a5
	cz = a6
	F = a7
	cA = af
	cB = a8
	cC = fP
aj:
	m.StepsLeft = b - 1
	Fn17713(m, cC, 10109)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.G0 = cA + 16
	if cz != 0 {
		k = a9
		ag = cy
		i = F
		cD = cB
		goto n
	}
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(F)+132))
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8526330, F)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bb = a9
	bc = F
m:
	m.StepsLeft = b - 1
	Fn18205(m, bb)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	G = bc
	goto h
p:
	Z = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if d == Z {
		bW = Z
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	eK = Fn18190(m, d+20, eJ)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bW = eK
ak:
	if bW != 0 {
		z = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	z = Z
	goto b
e:
	z = -1
	goto b
d:
	m.StepsLeft = b - 1
	Fn2196(m)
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
	bn = Fn15574(m, c8, bm)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bn == 0 {
		goto d
	}
	v = bn
	goto Q
R:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8602586)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bo = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524550, bo, bo)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bp = 0
	goto S
al:
	m.StepsLeft = b - 1
	Fn18173(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bk == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bk)))
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	o = dV
	az = dU
	bH = 0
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
	bN = o + 24
ap:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if eo == 0 {
		goto c
	}
	if K == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	aG = Fn17278(m, K+16)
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
	Fn9110(m, 0, 2, 8716477, e+32)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
c:
	o = bN
	az = az - 1
	bH = K
	goto am
f:
	m.StepsLeft = b - 1
	Fn18173(m, j)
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
	bu = dx
au:
	if bu <= w {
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
	bv = Fn26283(m, ap)
	a = m.M
	b = m.StepsLeft
	if uint32(bv) < 9 {
		goto k
	}
	aq = bv - 8
	bw = ap + aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if base.B2i32(ar == 0)|base.B2i32(ar != bx) != 0 {
		av = ar
		aw = bx
		goto r
	}
	as = 8452561
	at = bw + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if V == 0 {
		av = V
		aw = au
		goto r
	}
	by = 1
	if V == au {
		as = as + by
		at = at + by
		goto aw
	}
	av = V
	aw = au
r:
	if av-aw != 0 {
		goto k
	}
	bz = 200
	if uint32(bz) <= uint32(aq) {
		goto ax
	}
	W = aq
ay:
	if W != 0 {
		goto az
	}
aA:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+80+W))) = uint8(dB)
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
	bA = e + 80
aF:
	X = bA
aG:
	m.StepsLeft = b - 1
	dD = Fn17278(m, X)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dF = Fn18143(m, j, dD, -1)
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
	dI = Fn18147(m, j, X, 4096, dH, 0)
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
	bB = Fn17714(m, dN)
	a = m.M
	b = m.StepsLeft
	bC = 0
	if bC < bB {
		goto aJ
	}
	bD = bC
aK:
	bE = bD
aL:
	if bE == 0 {
		goto aM
	}
k:
	w = w + 1
	goto as
V:
	H = bq
	br = n + 16
	goto W
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dn == 7 {
		goto aN
	}
	m.StepsLeft = b - 1
	du = Fn2284(m, n, j, al)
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
	U = dp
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
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if dr != 0 {
		goto aP
	}
aQ:
	if dq&4 != 0 {
		goto aR
	}
	bt = 24
aS:
	U = U + bt
	an = an - 1
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn2284(m, U, j, al)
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
	bt = 16
	goto aS
av:
	if d != 0 {
		goto aT
	}
	bG = 0
aU:
	if bG != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
aM:
	bF = 0
	m.StepsLeft = b - 1
	Fn9110(m, bF, 2, 8720890, bF)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
at:
	bu = -1
	goto au
ax:
	W = bz
	goto ay
az:
	base.MemoryCopy(m, e+80, ap, W)
	goto aA
aD:
	X = e + 80
	goto aG
s:
	J = J + 1
	goto aB
aE:
	bA = J
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 9014478, e)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aI:
	bE = 0
	goto aL
aJ:
	bD = bB
	goto aK
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	dP = Fn18175(m, d+16, j)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bG = dP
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
	bI = dW
aX:
	if bI <= x {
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
	d1 = Fn17278(m, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	d4 = Fn18029(m, d3, d1, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 0 <= d4 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = 0
	if d == aB {
		goto aY
	}
	ea = m.G0
	Y = ea - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aC = Fn17271(m, bJ, 0)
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
	aD = Fn18033(m, aC, 4096, d6, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15038(m, aC)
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
	eh = Fn18032(m, d+24, aD)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18153(m, aD)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aE = eh
v:
	m.G0 = Y + 16
	bL = 0
	if aE == bL {
		aF = bL
		goto w
	}
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	aF = bM
w:
	if aF != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(y)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 9014008, e+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto e
aW:
	bI = -1
	goto aX
u:
	x = x + 1
	goto aV
aY:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8422644)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bK = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786690, bK, bK)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8422700)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	m.StepsLeft = b - 1
	Fn16181(m, 11, 119, 8522163, Y)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aE = aB
	goto v
ao:
	K = bH
	bN = o + 16
	goto ap
aq:
	bO = 0
	m.StepsLeft = b - 1
	Fn9110(m, bO, 2, 8775621, bO)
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
	bP = Fn11862(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if bP == 0 {
		goto e
	}
	f = bP
x:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ez = Fn18035(m, d+24, aG, 4096, f+16, ev)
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
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	aH = bR
y:
	if aH == 0 {
		goto a2
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bU&64 != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bV = eF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto c
	}
	if bU&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn9523(m, f)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8918012)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786690, bQ, bQ)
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
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 9014513, e+48)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bS&64 != 0 {
		goto e
	}
	aI = -1
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = eD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		z = aI
		goto b
	}
	if bS&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn9523(m, f)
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
	Fn26296(m, f)
	a = m.M
	b = m.StepsLeft
	z = aI
	goto b
a3:
	m.StepsLeft = b - 1
	Fn26296(m, f)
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
	f2 = Fn15534(m, 58639944, k+28, 0, fZ, k, fU, fV, f0, f1)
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
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = b - 1
	Fn9110(m, cG, 2, 8431472, cG)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ba = k
a8:
	if cD == 0 {
		goto a9
	}
ba:
	if ba == 0 {
		G = i
		goto h
	}
	bb = ba
	bc = i
	goto m
Y:
	a9 = d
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
	b2 = Fn18077(m, d, 172)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8496088)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786690, b4, b4)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aY = 0
z:
	if aY == 0 {
		goto bd
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = fu
	goto ac
bb:
	a4 = d
	a5 = l1
	a6 = 0
	a7 = c
	af = p
	a8 = r
	goto o
A:
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = ft
	goto z
be:
	O = N
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if base.B2i32(g == aa)|base.B2i32(O < aa) != 0 {
		P = aa
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e2 <= O {
		P = 0
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+O<<2)))
	P = e4
B:
	if P != 0 {
		goto bg
	}
	Q = aa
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
	aL = e6
bj:
	b6 = 0
	if b6 < aL {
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
	aM = 0
	if base.B2i32(B == aM)|base.B2i32(C < aM) != 0 {
		aN = aM
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e7 <= C {
		aN = 0
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+C<<2)))
	aN = e9
C:
	aO = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b9 = aP - fa
	if b9 != 0 {
		goto bn
	}
	if aP == 0 {
		goto bo
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = b - 1
	fd = Fn26270(m, fb, fc, aP)
	a = m.M
	b = m.StepsLeft
	ca = fd
bp:
	cb = ca
bq:
	if cb != 0 {
		C = aO
		goto bm
	}
	if aO == 0 {
		goto g
	}
	t = aO - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	if base.B2i32(R == ab)|base.B2i32(t < ab) != 0 {
		aS = ab
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aQ <= t {
		aS = ab
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aR = fe + t<<2
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aQ-1 != t {
		goto bs
	}
	cd = t
bt:
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	aS = ff
D:
	m.StepsLeft = b - 1
	Fn18167(m, aS)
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
	aT = fi
bv:
	cf = 0
	if cf < aT {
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
	aU = 0
	if base.B2i32(D == aU)|base.B2i32(E < aU) != 0 {
		aV = aU
		goto E
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	if fj <= E {
		aV = 0
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+E<<2)))
	aV = fl
E:
	aW = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ci = aX - fm
	if ci != 0 {
		goto bz
	}
	if aX == 0 {
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = b - 1
	fp = Fn26270(m, fn, fo, aX)
	a = m.M
	b = m.StepsLeft
	cj = fp
bB:
	ck = cj
bC:
	if ck != 0 {
		E = aW
		goto by
	}
	if aW != 0 {
		t = aW - 1
		goto br
	}
g:
	m.StepsLeft = b - 1
	fq = Fn18088(m, A, P)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto bD
	}
	aY = 0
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
	e5 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = e5
	goto bh
bi:
	aL = -1
	goto bj
bk:
	b7 = aL
	goto bl
bn:
	ca = b9
	goto bp
bo:
	cb = 0
	goto bq
bs:
	cc = (aQ + (t ^ -1)) << 2
	if cc != 0 {
		goto bG
	}
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(R)))
	cd = fg - 1
	goto bt
bG:
	base.MemoryCopy(m, aR, aR+4, cc)
	goto bH
bu:
	aT = -1
	goto bv
bw:
	cg = aT
	goto bx
bz:
	cj = ci
	goto bB
bA:
	ck = 0
	goto bC
bD:
	cl = O + 1
	if g == 0 {
		goto bI
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = fs
bJ:
	if cm <= cl {
		goto A
	}
	O = cl
	goto bf
bI:
	cm = -1
	goto bJ
bd:
	ae = 0
	goto j
ad:
	cn = aZ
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
		a3 = ac
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 <= l {
		a3 = ac
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = fE + l<<2
	fF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1-1 != l {
		goto bO
	}
	cv = l
bP:
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	a3 = fF
F:
	ad = a3
G:
	if ad == 0 {
		ae = a0
		goto j
	}
	m.StepsLeft = b - 1
	Fn18153(m, ad)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto ag
bK:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8534448)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786690, cq, cq)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8534448)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524550, ct, ct)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ad = 0
	goto G
bO:
	cu = (a1 + (l ^ -1)) << 2
	if cu != 0 {
		goto bQ
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = fG - 1
	goto bP
bQ:
	base.MemoryCopy(m, a2, a2+4, cu)
	goto bR
ah:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	cx = cw
	goto ai
a5:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8607983)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cE = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786690, cE, cE)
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
	f5 = Fn9657(m, ag, f4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f7-8))) = k
	ba = 0
	goto a8
a9:
	cH = i + 32
	ga = *(*int32)(unsafe.Add(a, uint32(i)+152))
	m.StepsLeft = b - 1
	Fn2171(m, cH, ga, 1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+84))
	S = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if gd != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn12034(m, S+8)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = gm
	gh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = gh
H:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = 0
	goto ba
bS:
	m.StepsLeft = b - 1
	ge = Fn9718(m, S, cH)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cn = Fn2337(m, ae, l1, l2, l3, l4, l5, l6)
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
	ch = Fn2337(m, ac+3, l1, l2, l3, l4, l5, l6)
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
	y = Fn2336(m, p, l1, l2, cz, i)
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
	aA = J<<2 + 10846866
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
	ax = J<<2 + 10846866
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
	au = J<<2 + 10846866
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
	ar = J<<2 + 10846866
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
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+10768576+(b-bp<<7)<<(uint(aI)%32)))))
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
	aJ = dG<<2 + 10731152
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10731888+int32(uint32(C)>>3)&536870908)))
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
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+10768576+ec<<8))))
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
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10732656+int32(uint32(bY)>>3)&28)))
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
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10731888+int32(uint32(aO)>>3)&28)))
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
func Fn2759(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11965(m, l0, 9057595, c+16)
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
	ev = Fn11962(m, l0, Y, 0)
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
	gz = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(bX)+23)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[23]))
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
	d = Fn9954(m, c+8)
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
	eW = Fn11962(m, l0, al, 0)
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
	e2 = Fn11962(m, l0, ao, 0)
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
	Fn9523(m, d)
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
	fb = Fn11962(m, l0, as, 0)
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
	fp = Fn11962(m, l0, az, 0)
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
	fB = Fn11962(m, l0, aE, 0)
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
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+18)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(cL)+16)) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cJ
	m.StepsLeft = b - 1
	Fn6423(m, l0, n)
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
	gp = Fn11962(m, l0, aV, 0)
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
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(dt)+18)) = uint8(gs)
	gt = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+16)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = dq
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn11965(m, l0, 9040214, c)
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
	dx = Fn11962(m, l0, q, 0)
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
	h = Fn26283(m, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ak
	}
	t = h
al:
	m.StepsLeft = b - 1
	dD = Fn11962(m, l0, t, 0)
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
	dI = Fn11962(m, l0, w, 0)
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
	dO = Fn11962(m, l0, z, 0)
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
	dV = Fn11962(m, l0, D, 0)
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
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(bl)+24)) = uint8(dY)
	gv = *(*int64)(unsafe.Add(a, _consts[29]))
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
	d2 = Fn11962(m, l0, H, 0)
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
	d5 = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(br)+20)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ek = Fn11962(m, l0, R, 0)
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
	en = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(en)
	gw = *(*int64)(unsafe.Add(a, _consts[33]))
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
	eg = Fn11962(m, l0, O, 0)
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
	ea = Fn11962(m, l0, K, 0)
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
	ed = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(bz)+19)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[35]))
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
	er = Fn11962(m, l0, V, 0)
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
	gx = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(bR)+21)) = gx
	gy = *(*int64)(unsafe.Add(a, _consts[37]))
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
	eA = Fn11962(m, l0, ab, 0)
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
	eD = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b5)+19)) = eD
	eE = *(*int32)(unsafe.Add(a, _consts[39]))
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
	eI = Fn11962(m, l0, af, 0)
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
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+24)) = uint8(eL)
	gB = *(*int64)(unsafe.Add(a, _consts[41]))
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
	eP = Fn11962(m, l0, ai, 0)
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
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	as = 1
	goto O
P:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fh = Fn9956(m, fg, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn26283(m, cs)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aY
	}
	aw = k
aZ:
	m.StepsLeft = b - 1
	fk = Fn11962(m, l0, aw, 0)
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
	fK = Fn11962(m, l0, aH, 0)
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
	gi = Fn11962(m, l0, aS, 0)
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
	fX = Fn11962(m, l0, aL, 0)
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
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c3)+20)) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	fS = Fn11962(m, l0, aJ, 0)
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
	fV = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(cX)+23)) = fV
	gD = *(*int64)(unsafe.Add(a, _consts[45]))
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
	gb = Fn11962(m, l0, aP, 0)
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
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(dh)+20)) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, _consts[47]))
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
	f6 = Fn11962(m, l0, aN, 0)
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
	f9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(db)+23)) = f9
	gE = *(*int64)(unsafe.Add(a, _consts[49]))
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
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, cB, c, aq, cC, ar, l, n, r, j, S, cD, a9, T, as, U int32
	var cE, ba, V, at, W, cF, au, X, av, Y, cG, bb, bc, w, x, J int32
	var cH, Z, aw, cI, bd, be, bf, bg, ax, bh, ay, C, D, aa, bi, cJ int32
	var bj, bk, E, cK, cL, cM, az, bl, bm, bn, bo, cN, aA, aB, bp, K int32
	var cO, cP, cQ, p, s, y, F, t, ab, bq, cR, aC, aD, aE, aF, br int32
	var bs, bt, bu, bv, bw, bx, by, cS, aG, L, bz, aH, bA, bB, cT, bC int32
	var bD, cU, bE, cV, bF, cW, cX, cY, aI, bG, cZ, c0, u, G, ac, c1 int32
	var bH, bI, bJ, bK, bL, c2, N, aJ, bM, aK, bN, bO, c3, bP, bQ, c4 int32
	var bR, c5, bS, bT, c6, c7, aL, aM, aN, aO, aP, aQ, aR, aS, ad, z int32
	var O, f, k, aT, v, o, q, aU, c8, bU, bV, c9, e, da, g, P int32
	var bW, bX, ae, A, bY, db, d, dc, dd, de, df, bZ, dg, H, aV, dh int32
	var b0, di, dj, dk, b1, dl, dm, dn, do, dp, Q, dq, b2, af, ag, b3 int32
	var b4, dr, ah, b5, aW, b6, b7, ds, dt, du, dv, dw, b8, b9, ai, aj int32
	var ca, cb, dx, aX, cc, cd, ak, dy, dz, dA, dB, al, ce, cf, dC, R int32
	var cg, aY, dD, aZ, ch, a0, ci, dE, I, a1, dF, cj, dG, dH, ck, dI int32
	var dJ, dK, dL, cl, dM, cm, dN, cn, co, dO, dP, cp, cq, cr, dQ, dR int32
	var cs, dS, dT, am, dU, a2, a3, an, a4, a5, a6, ct, dV, dW, dX, dY int32
	var dZ, cu, d0, d1, d2, d3, d4, cv, d5, d6, d7, d8, d9, cw, ea, eb int32
	var ec, ed, ee, cx, ef, eg, eh, ei, ej, cy, ek, a7, el, em, h, i int32
	var cz, en, ao, ap, eo, ep, eq, cA int32
	var er, es, B float64
	_ = dF
	a8 = 0
	cB = m.G0
	c = cB - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a8
	m.StepsLeft = b - 1
	aq = Fn9560(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 1030792151040
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aq
	ar = c + 144 | 1
	l = l1
	n = -1
	r = a8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto v
	}
w:
	if n < 0 {
		goto x
	}
	if l4 != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	m.StepsLeft = b - 1
	Fn12112(m, 8612798, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
c:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn9523(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cA = 0
z:
	m.G0 = c + 656
	m.StepsLeft = b
	return cA
a:
	m.StepsLeft = b
	return 0
e:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = eo
	n = ao
	r = ap
	goto u
b:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h + cz
	en = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = en - cz
	ao = n
	ap = i
	goto e
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if c8 == 108 {
		goto A
	}
	e = aU
B:
	da = base.B2i32(O == -1)
	g = ad + da
	if O == -1 {
		goto C
	}
	P = O
D:
	if l3 <= P {
		goto E
	}
	bX = 0
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	A = ae & 255
	bY = 2
	if base.B2i32(v == bX)|base.B2i32(z != -1)|base.B2i32(uint32(A-71) < uint32(bY))|base.B2i32(uint32(A-103) < uint32(bY)) == bX {
		goto F
	}
	d = l2 + P<<4
	switch A - 98 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4, 5, 6:
		goto l
	case 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 21:
		a7 = ae
		goto h
	case 13:
		goto J
	case 17:
		goto K
	case 19:
		goto L
	case 22:
		goto M
	default:
	}
	if uint32(A-69) < 4 {
		goto l
	}
	if A == 37 {
		goto N
	}
	if A == 88 {
		goto O
	}
	if A != 0 {
		a7 = ae
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dc != 0 {
		a7 = 0
		goto h
	}
	m.StepsLeft = b - 1
	Fn12112(m, 8661917, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
i:
	ad = aL
	z = aM
	O = aN
	f = aO
	k = aP
	aT = aQ
	v = 0
	o = aR
	q = aS
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c1 != 46 {
		goto P
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if bJ == 42 {
		goto Q
	}
	bS = 0
	if 9 < uint32((bJ-48)&255) {
		goto R
	}
	m.StepsLeft = b - 1
	bT = Fn7842(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if 0 <= bT {
		ad = u
		z = bT
		O = K
		f = y
		k = F
		aT = bS
		v = 1
		o = G
		q = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2147483647
	m.StepsLeft = b - 1
	Fn12112(m, 8817234, c+96)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
S:
	m.StepsLeft = b - 1
	Fn12112(m, 8552675, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bG
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+bG)+16)) = uint8(cZ)
	cA = aI
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4 + n + 1
	m.StepsLeft = b - 1
	Fn12111(m, 8612942, c+16)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
T:
	if E == j {
		goto U
	}
	m.StepsLeft = b - 1
	Fn7845(m, c+120, c+124, j, E-j)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	az = E
	bl = l + j - E
V:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bl - bm
	bn = az + bm
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if bo == 37 {
		goto W
	}
	aA = 32
	if uint32((bo|aA-97)&255) < 26 {
		goto X
	}
	m.StepsLeft = b - 1
	K = Fn7841(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if K == -2 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	p = cQ
	s = cP
	y = aA
	F = 1
	t = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ab - 39 {
	case 0:
		goto Z
	case 1, 2, 5, 7, 8:
		goto m
	case 3:
		goto aa
	case 4:
		goto ab
	case 6:
		br = p
		bs = 0
		bt = s
		bu = y
		bv = t
		goto ac
	case 9:
		goto ad
	default:
	}
	if ab != 32 {
		goto m
	}
ad:
	aC = p
	aD = s
	aE = ab
	aF = t
n:
	br = aC
	bs = F
	bt = aD
	bu = aE
	bv = aF
ac:
	bw = 1
	p = br + bw
	s = bt - bw
	y = bu
	F = bs
	t = bv
	goto Y
v:
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	S = 0
	if base.B2i32(j&3 == S)|base.B2i32(l == S) == S {
		goto ae
	}
	w = j
	x = l
	J = base.B2i32(l != S)
f:
	if J == 0 {
		goto o
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(37 == cH)|base.B2i32(uint32(x) < 4) == 0 {
		goto af
	}
	bh = w
	ay = x
ag:
	if ay == 0 {
		goto o
	}
	C = bh
	D = ay
d:
	aa = C
	bi = D
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 37 == cJ {
		goto ai
	}
	bj = 1
	bk = bi - bj
	if bk != 0 {
		aa = aa + bj
		bi = bk
		goto ah
	}
o:
	E = 0
aj:
	if E != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn7845(m, c+120, c+124, j, l)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
ae:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cD == 37 {
		goto ak
	}
	a9 = 1
	T = l - a9
	as = 0
	U = j + a9
	if base.B2i32(U&3 == as)|base.B2i32(T == as) != 0 {
		w = U
		x = T
		J = base.B2i32(T != as)
		goto f
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cE == 37 {
		C = U
		D = T
		goto d
	}
	ba = 2
	V = l - ba
	at = 0
	W = j + ba
	if base.B2i32(W&3 == at)|base.B2i32(V == at) != 0 {
		w = W
		x = V
		J = base.B2i32(V != at)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cF == 37 {
		C = W
		D = V
		goto d
	}
	au = 3
	X = l - au
	av = 0
	Y = j + au
	if base.B2i32(Y&au == av)|base.B2i32(X == av) != 0 {
		w = Y
		x = X
		J = base.B2i32(X != av)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cG == 37 {
		C = Y
		D = X
		goto d
	}
	bb = 4
	bc = l - bb
	w = j + bb
	x = bc
	J = base.B2i32(bc != 0)
	goto f
ak:
	C = j
	D = l
	goto d
af:
	Z = w
	aw = x
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	bd = cI ^ 623191333
	be = -2139062144
	if (16843008-bd|bd)&be != be {
		C = Z
		D = aw
		goto d
	}
	bf = 4
	bg = Z + bf
	ax = aw - bf
	if 3 < uint32(ax) {
		Z = bg
		aw = ax
		goto al
	}
	bh = bg
	ay = ax
	goto ag
ai:
	E = aa
	goto aj
U:
	az = j
	bl = l
	goto V
W:
	m.StepsLeft = b - 1
	Fn7846(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = bn
	i = r
	goto b
X:
	aB = 0
	bp = 1
	aL = r
	aM = aB
	aN = -1
	aO = aA
	aP = bp
	aQ = bp
	aR = aB
	aS = aB
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p
	if 9 < uint32((ab-48)&255) {
		goto am
	}
	m.StepsLeft = b - 1
	bF = Fn7842(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if 0 <= bF {
		u = r
		G = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 2147483647
	m.StepsLeft = b - 1
	Fn12112(m, 8817269, c - -64)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
aa:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s - bx
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p + bx
	m.StepsLeft = b - 1
	by = Fn7841(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	switch by + 2 {
	case 0:
		goto c
	case 1:
		goto an
	default:
		aG = r
		L = by
	}
ao:
	if l3 <= L {
		goto ap
	}
	aH = l2 + L<<4
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bA == 10 {
		goto aq
	}
	bC = aH
	bD = bA
ar:
	if bD&255 != 4 {
		goto as
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 <= bE {
		u = aG
		G = bE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2147483647
	m.StepsLeft = b - 1
	Fn12112(m, 8817269, c+112)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
ab:
	aC = p
	aD = s
	aE = y
	aF = 1
	goto n
Z:
	if uint32(s) < 2 {
		goto S
	}
	bq = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aC = p + bq
	aD = s - bq
	aE = cR
	aF = t
	goto n
an:
	aG = r + 1
	L = r
	goto ao
ap:
	if L < n {
		goto at
	}
	bz = L
au:
	ao = bz
	ap = aG
	goto e
at:
	bz = n
	goto au
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	bC = bB + 8
	bD = cT
	goto ar
as:
	m.StepsLeft = b - 1
	Fn12112(m, 8558052, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto c
am:
	u = r
	G = 0
	goto j
P:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = 1
	aR = G
	aS = t
	goto i
Q:
	bK = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bK
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bK
	m.StepsLeft = b - 1
	bL = Fn7841(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	switch bL + 2 {
	case 0:
		goto c
	case 1:
		goto av
	default:
		N = bL
		aJ = u
	}
aw:
	if l3 <= N {
		goto ax
	}
	aK = l2 + N<<4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if bN == 10 {
		goto ay
	}
	bP = aK
	bQ = bN
az:
	if bQ&255 != 4 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if -2 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2147483647
	m.StepsLeft = b - 1
	Fn12112(m, 8817117, c+80)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
av:
	N = u
	aJ = u + 1
	goto aw
ax:
	if N < n {
		goto aC
	}
	bM = N
aD:
	ao = bM
	ap = aJ
	goto e
aC:
	bM = n
	goto aD
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	bP = bO + 8
	bQ = c3
	goto az
aA:
	m.StepsLeft = b - 1
	Fn12112(m, 8558023, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
aB:
	ad = aJ
	z = bR
	O = K
	f = y
	k = F
	aT = 0
	v = 1
	o = G
	q = t
	goto g
R:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = bS
	aR = G
	aS = t
	goto i
A:
	bU = 1
	bV = aU + bU
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bV
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c9 - bU
	e = bV
	goto B
C:
	P = ad
	goto D
E:
	if P < n {
		goto aE
	}
	bW = P
aF:
	ao = bW
	ap = g
	goto e
aE:
	bW = n
	goto aF
F:
	m.StepsLeft = b - 1
	Fn12112(m, 8900298, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
N:
	m.StepsLeft = b - 1
	Fn7846(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h = e
	i = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	m.StepsLeft = b - 1
	Fn12112(m, 9048423, c+32)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
G:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eg == 4 {
		goto aG
	}
	m.StepsLeft = b - 1
	ei = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cy = ei
aH:
	m.StepsLeft = b - 1
	Fn7848(m, c+120, c+124, cy, o, base.I32_extend8_s(f), k, 1, 23040672, v)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	h = e
	i = g
	goto b
O:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eb == 4 {
		goto aI
	}
	m.StepsLeft = b - 1
	ed = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cx = ed
aJ:
	m.StepsLeft = b - 1
	Fn7848(m, c+120, c+124, cx, o, base.I32_extend8_s(f), k, 4, 23040704, v)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h = e
	i = g
	goto b
M:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d6 == 4 {
		goto aK
	}
	m.StepsLeft = b - 1
	d8 = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cw = d8
aL:
	m.StepsLeft = b - 1
	Fn7848(m, c+120, c+124, cw, o, base.I32_extend8_s(f), k, 4, 23040672, v)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h = e
	i = g
	goto b
J:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d1 == 4 {
		goto aM
	}
	m.StepsLeft = b - 1
	d3 = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cv = d3
aN:
	m.StepsLeft = b - 1
	Fn7848(m, c+120, c+124, cv, o, base.I32_extend8_s(f), k, 3, 23040672, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
H:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dW == 4 {
		goto aO
	}
	m.StepsLeft = b - 1
	dY = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cu = dY
aP:
	m.StepsLeft = b - 1
	Fn7846(m, c+120, c+124, base.I32_extend8_s(cu))
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
l:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dz == 5 {
		goto aQ
	}
	m.StepsLeft = b - 1
	es = Fn11865(m, d)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = dB
	B = es
aR:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ce
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(ce)
	if aT != 0 {
		R = 6
		goto p
	}
	if z < 54 {
		goto aS
	}
	cf = 53
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	m.StepsLeft = b - 1
	Fn9110(m, 0, 8, 8479939, c+48)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	R = cf
p:
	if base.F64_ne(B, B) != 0 {
		goto aT
	}
	if base.F64_eq(base.F64_abs(B), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
	I = al & 255
	switch I - 69 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
	}
	a1 = 0
	switch I - 101 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
		a4 = a1
		a5 = a1
		a6 = a1
	}
s:
	ct = 0
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, a4, o, ct, base.I32_extend8_s(f), k, a5, a6, ct, q)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h = e
	i = g
	goto b
L:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dt == 4 {
		goto aV
	}
	m.StepsLeft = b - 1
	dv = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b8 = dv
aW:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(b9)
	ai = b8
	aj = b9
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 10
	cb = base.I32_div_u_s(ai, ca)
	dx = cb*246 + ai + 48
	*(*uint8)(unsafe.Add(a, uint32(c+aj+642))) = uint8(dx)
	aX = aj - 1
	if uint32(ai) < uint32(ca) {
		goto aY
	}
	if aj != -498 {
		ai = cb
		aj = aX
		goto aX
	}
aY:
	if k != 0 {
		goto aZ
	}
	cc = 32
a0:
	if f&255 == 48 {
		goto a1
	}
	cd = f
a2:
	ak = 0
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, c+aX+643, o, 0, base.I32_extend8_s(cd), k, ak-aX, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	h = e
	i = g
	goto b
I:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dm == 4 {
		goto a3
	}
	m.StepsLeft = b - 1
	do = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Q = do
a4:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(dq)
	b2 = Q >> 31
	af = Q ^ b2 - b2
	ag = 498
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 10
	b4 = base.I32_div_u_s(af, b3)
	dr = b4*246 + af + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+ag))) = uint8(dr)
	ah = ag - 1
	if uint32(af) < uint32(b3) {
		goto a6
	}
	if 2 < uint32(ag+1) {
		af = b4
		ag = ah
		goto a5
	}
a6:
	if Q < 0 {
		goto a7
	}
	if q == 0 {
		goto a8
	}
	b5 = 43
a9:
	*(*uint8)(unsafe.Add(a, uint32(c+144+ah))) = uint8(b5)
	aW = ah
ba:
	if k != 0 {
		goto bb
	}
	b6 = 32
bc:
	if f&255 == 48 {
		goto bd
	}
	b7 = f
be:
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, c+144+aW, o, 0, base.I32_extend8_s(b7), k, 499-aW, int32(uint32(Q)>>31), 0, q)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	h = e
	i = g
	goto b
K:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if de == 6 {
		goto bf
	}
	m.StepsLeft = b - 1
	bZ = Fn11866(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	H = bZ
	aV = bZ
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b0 = 0
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, aV+16, o, z, base.I32_extend8_s(f), k, dh, b0, v, b0)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if H == 0 {
		h = e
		i = g
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if dj&64 != 0 {
		h = e
		i = g
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = dk - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		h = e
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bf:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	aV = df
	goto bg
a3:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = dn
	goto a4
a7:
	b5 = 45
	goto a9
a8:
	aW = ah + 1
	goto ba
bb:
	b6 = f
	goto bc
bd:
	b7 = b6
	goto be
aV:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = du
	goto aW
aZ:
	cc = f
	goto a0
a1:
	cd = cc
	goto a2
aQ:
	er = *(*float64)(unsafe.Add(a, uint32(d)))
	al = ae
	B = er
	goto aR
aS:
	R = z
	goto p
aT:
	cg = 3
	aY = 0
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, 8882257, cg, aY, base.I32_extend8_s(f), k, cg, aY, aY, q)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aU:
	aZ = base.F64_lt(B, float64(0))
	if aZ != 0 {
		goto bh
	}
	ch = 8904155
bi:
	if aZ != 0 {
		goto bj
	}
	a0 = 3
bk:
	ci = 0
	m.StepsLeft = b - 1
	Fn7847(m, c+120, c+124, ch, a0, ci, base.I32_extend8_s(f), k, a0, aZ, ci, q)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bh:
	ch = 8904154
	goto bi
bj:
	a0 = 4
	goto bk
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = an
	a4 = a2
	a5 = an
	a6 = a3
	goto s
r:
	cn = 1
	if uint32(R) <= uint32(cn) {
		goto bl
	}
	co = R
bm:
	if al&223 == 71 {
		goto bn
	}
	cp = 46
bo:
	if uint32(I) < 73 {
		goto bp
	}
	cq = 101
bq:
	m.StepsLeft = b - 1
	cr = Fn12030(m, B, co, base.I32_extend8_s(cp), cq, ar)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dR)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == 45 {
		goto br
	}
	if q == 0 {
		am = cr
		goto t
	}
	dT = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dT)
	am = c + 144
t:
	m.StepsLeft = b - 1
	dU = Fn26283(m, am)
	a = m.M
	b = m.StepsLeft
	a2 = am
	a3 = base.B2i32(cs == 45)
	an = dU
	goto k
q:
	dF = base.B2i32(I == 102)
	if I == 102 {
		goto bs
	}
	cj = al
bt:
	if I == 102 {
		goto bu
	}
	ck = 46
bv:
	m.StepsLeft = b - 1
	dI = Fn9296(m, base.I32_extend8_s(cj), B, 0, R, base.I32_extend8_s(ck), c+139, ar, c+140)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+139)))
	if dK == 1 {
		goto bw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if q == 0 {
		goto bx
	}
	dN = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dN)
	a2 = c + 144
	a3 = 0
	an = cm + 1
	goto k
bs:
	cj = 70
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, _consts[50]))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	ck = dH
	goto bv
bw:
	dL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dL)
	cl = 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a2 = c + 144
	a3 = cl
	an = dM + cl
	goto k
bx:
	a4 = dI
	a5 = cm
	a6 = 0
	goto s
bl:
	co = cn
	goto bm
bn:
	dO = *(*int32)(unsafe.Add(a, _consts[50]))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	cp = dP
	goto bo
bp:
	cq = 69
	goto bq
br:
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dS)
	am = ar
	goto t
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = dX
	goto aP
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = d2
	goto aN
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = d7
	goto aL
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = ec
	goto aJ
aG:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = eh
	goto aH
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn9645(m, 8773064)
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
	Fn9645(m, 8659699)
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
	Fn26324(m, 8477038)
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
	Fn9645(m, 8488319)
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
	H = Fn10193(m)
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
	aG = 8426740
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
	aI = 8534176
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	m.StepsLeft = b - 1
	Fn12111(m, 8612850, n)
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
	Fn9523(m, H)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	t = Q
	goto d
W:
	aG = 8433048
	goto X
Y:
	aH = 8399428
	goto Z
aa:
	ai = G
	goto ab
ac:
	aI = 9104265
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn26296(m, H)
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
	cq = *(*int32)(unsafe.Add(a, _consts[51]))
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
	dK = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn9617(m, d, 8534156, n+32)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.StepsLeft = b - 1
	Fn9523(m, dP)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn9616(m, d, p, I)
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
	Fn9523(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto k
aJ:
	m.StepsLeft = b - 1
	Fn9614(m, d, v, I)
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
	b6 = 9104265
aO:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = b6
	m.StepsLeft = b - 1
	dI = Fn12083(m, n+76, 0, 8614128, n - -64)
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
	dF = *(*int32)(unsafe.Add(a, _consts[51]))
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
	cv = Fn11462(m, S)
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
	dD = Fn9635(m, c, j, d)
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
	b1 = Fn9628(m, c, d)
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
	dA = Fn9639(m, c, j, d)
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
	Fn9647(m, av)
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
	di = *(*int32)(unsafe.Add(a, _consts[52]))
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
	cT = Fn26283(m, an+16)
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
	cP = Fn26283(m, a7)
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
	a2 = Fn9628(m, c, d)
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
	aB = Fn9638(m, c, d)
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
	a5 = Fn9628(m, c, d)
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
	al = Fn9628(m, c, d)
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
	bi = Fn9632(m, c, d)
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
	c3 = Fn11462(m, bs)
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
	B = Fn10211(m, dq)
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
	dg = Fn9628(m, c, d)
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
		bM = 8631063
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
	dn = Fn9606(m, as)
	a = m.M
	b = m.StepsLeft
	ae = dn
o:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ae
	if e&1 != 0 {
		goto bY
	}
	bN = 9104265
bZ:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bN
	m.StepsLeft = b - 1
	do = Fn12083(m, n+76, 0, 8610370, n+48)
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
	bM = 8679681
	goto G
bV:
	ae = 8694079
	goto o
bX:
	dk = *(*int32)(unsafe.Add(a, uint32(bL)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ae = dm + 16
	goto o
bY:
	bN = 8630996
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
	bY = Fn9646(m, c, j, av, n+76)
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
	b6 = 8630996
	goto aO
aP:
	b7 = 31
	goto aQ
aL:
	b9 = 17
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn9613(m, d, v)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto f
aH:
	m.StepsLeft = b - 1
	Fn9612(m, d, v)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aK:
	m.StepsLeft = b - 1
	Fn9615(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11543(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bo = 8399885
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8399898
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8858058, c+16)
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
	Fn11453(m, l0+44, dE+br, 0)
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
	Fn12104(m, 64, 8859839, c - -64)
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
	Fn12104(m, 64, 8858478, c+48)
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
	bq = 8456185
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8858818, c+32)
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
	Fn12104(m, 64, 8858658, c+80)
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
	Fn9523(m, h)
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
	cg = Fn9571(m, aU)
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
	cv = Fn12114(m)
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
	Fn11453(m, l0+88, cF+a3, 0)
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
	bQ = Fn9571(m, ay)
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
	bH = Fn9571(m, av)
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
	Fn9523(m, H)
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
	bF = Fn9521(m, av)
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
	Fn26296(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn9521(m, ay)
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
	b7 = Fn9571(m, aL)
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
	Fn9523(m, R)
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
	b5 = Fn9521(m, aL)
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
	Fn26296(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn9521(m, aU)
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
	Fn11531(m, l0, aa, cT)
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
	Fn11544(m, cK, cL, l0)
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
	Fn11453(m, ab, cV+a6, 0)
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
	c3 = Fn26270(m, E+16, e+16, ba)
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
	q = *(*int32)(unsafe.Add(a, _consts[53]))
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
	g = Fn9571(m, ai)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[53])) = g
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
	bh = Fn9521(m, 40)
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
		dm = Fn11994(m, e+16, dl)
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
	c4 = Fn11545(m, l0, p, e)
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
	bo = 8400008
	goto y
z:
	bp = 8400017
	goto A
G:
	bq = 8754435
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
	Fn11546(m, dJ, dK, l0, 0, bs)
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
	Fn12104(m, 1, 9023558, c)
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
	Fn11547(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn13520(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, eb, ec, A, aM, B, ed, U, b2, V, aN, C, ee, b3, ef, W int64
	var aO, t, eg, b4, eh, b5, b6, aP, b7, aQ, D, b8, b9, s, ca, cb int64
	var X, ei, cc, cd, Y, ej, ek, ce, aR, aS, el, em, Z, cf, en, eo int64
	var ep, eq, er, cg, aT, aU, es, et, aa, ch, ci, cj, aV, aW, eu, ev int64
	var ab, ck, cl, aX, aY, ew, ex, ac, cm, ey, ez, eA, cn, eB, co, cp int64
	var u, cq, eC, eD, aZ, cr, a0, v, eE, cs, a1, ad, ct, cu, a2, ae int64
	var eF, cv, a3, cw, a4, eG, E, cx, cy, a5, a6, eH, eI, af, cz, cA int64
	var a7, a8, eJ, eK, ag, cB, a9, F, ah, cC, cD, ai, cE, cF, cG, ba int64
	var cH, cI, G, H, aj, cJ, bb, ak, I, eL, cK, eM, bc, al, J, bd int64
	var K, am, cL, cM, an, cN, cO, cP, be, cQ, cR, L, N, ao, cS, bf int64
	var ap, O, eN, cT, eO, bg, aq, P, cU, ar, eP, cV, bh, cW, cX, cY int64
	var cZ, c0, bi, bj, as, Q, c1, at, c2, R, c3, au, eQ, c4, c5, av int64
	var eR, eS, eT, bk, bl, bm, c6, c7, c8, c9, bn, eU, aw, w, ax, da int64
	var eV, db, dc, bo, x, dd, de, df, bp, eW, ay, dg, dh, bq, eX, d int64
	var di, eY, g, dj, h, br, i, bs, j, eZ, dk, dl, e0, bt, dm, dn int32
	var c, do, bu, az, e1, dp, dq, dr, ds, dt, e2, du, dv, dw, aA, e3 int32
	var bv, e4, bw, e5, bx, e6, e7, by, dx, e8, e9, bz, aB, aC, fa, bA int32
	var fb, bB, dy, fc, fd, S, n, aD, fe, bC, ff, bD, fg, bE, fh, fi int32
	var bF, dz, fj, fk, fl, fm, fn, fo, o, aE, fp, bG, fq, bH, fr, bI int32
	var fs, ft, bJ, dA, fu, fv, p, aF, fw, bK, fx, bL, fy, bM, fz, fA int32
	var bN, dB, fB, fC, dC, k, dD, dE, fD, dF, fE, dG, fF, dH, dI, dJ int32
	var dK, dL, fG, dM, l, dN, bO, q, aG, fH, bP, fI, bQ, fJ, bR, fK int32
	var fL, bS, dO, fM, fN, r, aH, fO, bT, fP, bU, fQ, bV, fR, fS, bW int32
	var dP, fT, fU, y, fV, dQ, dR, dS, z, fW, dT, dU, dV, fX, dW, fY int32
	var dX, bX, dY, fZ, f0, e, f1, dZ, aI, f2, d0, d1, d2, d3, f3, d4 int32
	var d5, d6, f4, bY, d7, f5, f6, f7, f8, d8, bZ, T, b0, f9, aJ, ga int32
	var gb, b1, aK, gc, aL, d9, ea, gd int32
	f = 0
	di = 0
	eY = m.G0
	g = eY - 96
	m.G0 = g
	switch l3 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		d = f
		goto a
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
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	default:
	case 17:
		goto T
	case 19:
		goto U
	case 22:
		goto V
	}
	if l0 != 0 {
		goto W
	}
b:
	d = -1
a:
	m.G0 = g + 96
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
X:
	if l0 != 0 {
		goto Y
	}
Z:
	goto b
O:
	if l2 < 0 {
		goto aa
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if uint64(-65536-cZ) < uint64(l2) {
		goto ab
	}
	c0 = l2 + cZ
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(f1+base.I32_wrap_i64(bi)<<3)))
	if uint64(c0) <= uint64(bj) {
		goto l
	}
	as = int64(uint64(c0-bj+65535)>>16) + bi
	Q = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if uint64(Q) < uint64(as) {
		goto ac
	}
	bk = bi
ad:
	if uint64(as) <= uint64(bk) {
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = bk
	bm = bj + 65536
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = f4 + base.I32_wrap_i64(bl)*24
	m.StepsLeft = b - 1
	d7 = Fn26295(m, 65536)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY))) = d7
	if d7 == 0 {
		goto af
	}
	c6 = 65536
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = c6
	c7 = bl + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c7
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(f5+base.I32_wrap_i64(c7)<<3))) = bm
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+16)) = uint8(f6)
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(c8) < uint64(as) {
		bl = c8
		bm = bm + c6
		goto ae
	}
l:
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if l2 == 0 {
		goto ag
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = *(*int64)(unsafe.Add(a, uint32(f7+base.I32_wrap_i64(bn)<<3)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 0
	w = c9 - eU
	ax = bn
	d8 = f8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = base.I32_wrap_i64(ax) * 24
	T = d8 + bZ
	da = *(*int64)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b0 == 0 {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	eV = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	if uint64(eV) <= uint64(ax) {
		goto aj
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b0)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+bZ)))
	if gb != aJ {
		goto ak
	}
	b1 = base.I32_wrap_i64(da)
	m.StepsLeft = b - 1
	aK = Fn26295(m, b1)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto X
	}
	if b1 != 0 {
		goto al
	}
am:
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(T))) = aK
	aL = aK
g:
	db = l2 - aw
	dc = da - w
	if uint64(db) < uint64(dc) {
		goto an
	}
	bo = dc
ao:
	if 4294967295 <= uint64(bo) {
		goto ap
	}
	x = bo
aq:
	d9 = base.I32_wrap_i64(x)
	if d9 != 0 {
		goto ar
	}
as:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = *(*int64)(unsafe.Add(a, uint32(ea+bZ)+8))
	gd = base.B2i32(x == dd-w)
	if x == dd-w {
		goto at
	}
	de = w + x
au:
	df = ax + base.I64_extend_i32_u(gd)
	bp = aw + x
	if uint64(bp) < uint64(l2) {
		aw = bp
		w = de
		ax = df
		d8 = ea
		goto ah
	}
	eW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ay = bp
	dg = eW
	dh = df
av:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = dh
	bq = ay + dg
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bq
	eX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if uint64(bq) <= uint64(eX) {
		d = ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bq
	d = ay
	goto a
Q:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cY = *(*int64)(unsafe.Add(a, uint32(f0)+40))
	if 0 <= cY {
		d = cY
		goto a
	}
	if l0 != 0 {
		goto aw
	}
ax:
	goto b
K:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cX = *(*int64)(unsafe.Add(a, uint32(fZ)+40))
	if 0 <= cX {
		d = cX
		goto a
	}
	if l0 != 0 {
		goto ay
	}
az:
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(g+72))) = -1
	*(*int64)(unsafe.Add(a, uint32(g - -64))) = 85899345931
	*(*int64)(unsafe.Add(a, uint32(g+56))) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(g+48))) = 42949672975
	*(*int64)(unsafe.Add(a, uint32(g+40))) = 38654705681
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 34359738375
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 25769803781
	dW = 16
	*(*int64)(unsafe.Add(a, uint32(g+dW))) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(g))) = 19
	fY = m.G0
	dX = fY - dW
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = g
	bX = g
	bh = int64(1) << (uint(base.I64_extend_i32_u(int32(22))) % 64)
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = dY
	cW = int64(*(*int32)(unsafe.Add(a, uint32(bX))))
	if 0 <= cW {
		bX = dY
		bh = bh | int64(1)<<(uint(cW)%64)
		goto aA
	}
	d = bh
	goto a
G:
	if uint64(l2) <= 63 {
		goto aB
	}
	cU = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 220
	eP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = eP
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cV = *(*int64)(unsafe.Add(a, uint32(fX)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = cV
	d = 64
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = *(*int64)(unsafe.Add(a, uint32(z)+40))
	K = *(*int64)(unsafe.Add(a, uint32(z)+32))
	if uint64(l2) < 16 {
		goto h
	}
	if l1 == 0 {
		goto aC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch fW {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
h:
	m.StepsLeft = b - 1
	Fn13460(m, l0, 18, 0)
	a = m.M
	b = m.StepsLeft
aC:
	N = -1
aG:
	if N < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = N
	ao = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if ao == 0 {
		P = f
		goto d
	}
	cS = ao - 1
	if cS == 0 {
		P = f
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = cS
	ap = f
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int64(uint64(bf-ap)>>1) + ap
	eN = *(*int64)(unsafe.Add(a, uint32(dV+base.I32_wrap_i64(O)<<3)))
	if uint64(N) < uint64(eN) {
		goto aI
	}
	if O == ao {
		goto aJ
	}
	cT = O + 1
	eO = *(*int64)(unsafe.Add(a, uint32(dV+base.I32_wrap_i64(cT)<<3)))
	if uint64(N) < uint64(eO) {
		P = O
		goto d
	}
	bg = bf
	aq = cT
aK:
	if uint64(aq) < uint64(bg) {
		bf = bg
		ap = aq
		goto aH
	}
	P = aq
d:
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = P
	d = 0
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	F = *(*int64)(unsafe.Add(a, uint32(y)+32))
	if uint64(l2) < 16 {
		goto i
	}
	if l1 == 0 {
		goto aL
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch fV {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
i:
	m.StepsLeft = b - 1
	Fn13460(m, l0, 18, 0)
	a = m.M
	b = m.StepsLeft
aL:
	H = -1
aP:
	if H < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aj == 0 {
		J = f
		goto e
	}
	cJ = aj - 1
	if cJ == 0 {
		J = f
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb = cJ
	ak = f
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int64(uint64(bb-ak)>>1) + ak
	eL = *(*int64)(unsafe.Add(a, uint32(dS+base.I32_wrap_i64(I)<<3)))
	if uint64(H) < uint64(eL) {
		goto aR
	}
	if I == aj {
		goto aS
	}
	cK = I + 1
	eM = *(*int64)(unsafe.Add(a, uint32(dS+base.I32_wrap_i64(cK)<<3)))
	if uint64(H) < uint64(eM) {
		J = I
		goto e
	}
	bc = bb
	al = cK
aT:
	if uint64(al) < uint64(bc) {
		bb = bc
		ak = al
		goto aQ
	}
	J = al
e:
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = J
	d = 0
	goto a
N:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	d = f
	goto a
S:
	m.StepsLeft = b - 1
	l = Fn26295(m, 56)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aW
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dN
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = E
	m.StepsLeft = b - 1
	bO = Fn26295(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bO
	if bO == dN {
		goto aX
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(bO))) = cx
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	d = f
	goto a
F:
	if l2 < 0 {
		goto a0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eB = *(*int64)(unsafe.Add(a, uint32(k)+32))
	co = *(*int64)(unsafe.Add(a, uint32(k)+40))
	cp = eB - co
	if uint64(l2) < uint64(cp) {
		goto a1
	}
	u = cp
a2:
	if u == 0 {
		d = f
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(k)+48))
	dD = base.I32_wrap_i64(cq)
	dE = dD * 24
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	dF = dE + fD
	eC = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = *(*int64)(unsafe.Add(a, uint32(fE+dD<<3)))
	aZ = co - eD
	cr = eC - aZ
	if uint64(u) < uint64(cr) {
		goto a3
	}
	a0 = cr
a4:
	if 4294967295 <= uint64(a0) {
		goto a5
	}
	v = a0
a6:
	dG = base.I32_wrap_i64(v)
	if dG != 0 {
		goto a7
	}
a8:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	eE = *(*int64)(unsafe.Add(a, uint32(dH+dE)+8))
	cs = cq + base.I64_extend_i32_u(base.B2i32(v == eE-aZ))
	if uint64(v) < uint64(u) {
		goto a9
	}
	cw = cs
	a4 = v
ba:
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = cw
	eG = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eG + a4
	d = a4
	goto a
E:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(dC)+48)) = cn
	*(*int64)(unsafe.Add(a, uint32(dC)+40)) = cn
	d = f
	goto a
U:
	if uint64(l2) <= 23 {
		goto bb
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eA
	d = 24
	goto a
I:
	if l0 == 0 {
		d = f
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn26296(m, fo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto bc
	}
bd:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto be
	}
bf:
	m.StepsLeft = b - 1
	Fn26296(m, l0)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
H:
	if 8 <= uint64(l2) {
		goto bg
	}
	ci = -1
bh:
	d = ci
	goto a
M:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != 0 {
		goto bi
	}
bj:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fl
	d = f
	goto a
T:
	if l2 == 0 {
		goto bk
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ed = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint64(ed) < uint64(l2) {
		goto bl
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if eZ != 0 {
		goto bm
	}
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if U == 0 {
		t = f
		goto f
	}
	b2 = U - 1
	if b2 == 0 {
		t = f
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = f
	aN = b2
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int64(uint64(aN-V)>>1) + V
	ee = *(*int64)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(C)<<3)))
	if uint64(l2) < uint64(ee) {
		goto bo
	}
	if C == U {
		goto bp
	}
	b3 = C + 1
	ef = *(*int64)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(b3)<<3)))
	if uint64(l2) < uint64(ef) {
		t = C
		goto f
	}
	W = b3
	aO = aN
bq:
	if uint64(W) < uint64(aO) {
		V = W
		aN = aO
		goto bn
	}
	t = W
f:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = base.I32_wrap_i64(t)
	eg = *(*int64)(unsafe.Add(a, uint32(e0+bt<<3)))
	b4 = l2 - eg
	if base.B2i32(b4 == 0) == 0 {
		goto br
	}
	b5 = t - 1
	dm = base.I32_wrap_i64(b5)
	b6 = *(*int64)(unsafe.Add(a, uint32(dl+dm*24)+8))
	aP = b5
	b7 = b6
	aQ = b6
	dn = dm
bs:
	if uint64(l2) < uint64(b7-aQ) {
		goto bt
	}
	m.StepsLeft = b - 1
	c = Fn26295(m, 56)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto bu
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = do
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	m.StepsLeft = b - 1
	bu = Fn26295(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	if bu == do {
		goto bv
	}
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = b9
	s = aP + b9
	if s == b8 {
		goto m
	}
	az = c + 16
	ca = 24
	if base.B2i32(s == 0) == 0 {
		goto bw
	}
bx:
	dr = 1
by:
	if dr != 0 {
		goto bz
	}
bA:
	if c != 0 {
		goto bB
	}
bC:
	goto c
L:
	m.StepsLeft = b - 1
	h = Fn26295(m, 56)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto bD
	}
bE:
	if l0 != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
V:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eb = *(*int64)(unsafe.Add(a, uint32(dj+40)))
	ec = *(*int64)(unsafe.Add(a, uint32(dj+32)))
	d = base.I64_extend_i32_u(base.B2i32(eb == ec))
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = aM
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aM
	d = f
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = A
	m.StepsLeft = b - 1
	br = Fn26295(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	if br != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn26296(m, h)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bG
n:
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S
	er = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = er
	d = 0
	goto a
bI:
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	S = i
	goto n
bk:
	m.StepsLeft = b - 1
	i = Fn26295(m, 56)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = B
	m.StepsLeft = b - 1
	bs = Fn26295(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs
	if bs != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn26296(m, i)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto bK
	}
bL:
	goto c
bJ:
	if l0 != 0 {
		goto bM
	}
bN:
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bN
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bL
bl:
	if l0 != 0 {
		goto bO
	}
bP:
	goto c
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto bP
bm:
	if l0 != 0 {
		goto bQ
	}
bR:
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 29
	goto bR
bo:
	W = V
	aO = C - 1
	goto bq
bp:
	t = U
	goto f
br:
	eh = *(*int64)(unsafe.Add(a, uint32(dl+bt*24)+8))
	aP = t
	b7 = eh
	aQ = b4
	dn = bt
	goto bs
bt:
	if l0 != 0 {
		goto bS
	}
bT:
	goto c
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto bT
bu:
	if l0 != 0 {
		goto bU
	}
bV:
	goto c
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bV
bv:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto bW
	}
bX:
	goto c
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bX
m:
	bz = 1
	aB = di
	aC = di
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = fa + aB
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = fb + aB
	en = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = ep
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int64)(unsafe.Add(a, uint32(fc+aC)))
	*(*int64)(unsafe.Add(a, uint32(dy+aC))) = eq
	if uint64(base.I64_extend_i32_u(bz)) <= uint64(aP) {
		bz = bz + 1
		aB = aB + 24
		aC = aC + 8
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(fd+dn*24)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(dy+base.I32_wrap_i64(s)<<3))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2
	S = c
	goto n
o:
	dq = 0
	m.StepsLeft = b - 1
	Fn13460(m, l0, 14, dq)
	a = m.M
	b = m.StepsLeft
	dr = dq
	goto by
bw:
	cb = *(*int64)(unsafe.Add(a, uint32(az)))
	X = cb + s
	if uint64(cb) <= uint64(X) {
		goto bZ
	}
b0:
	goto o
b1:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	dp = Fn26298(m, e1, base.I32_wrap_i64(ca*X))
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	goto bx
bZ:
	ei = base.I64_div_u_s(int64(4294967295), ca)
	if uint64(X) <= uint64(ei) {
		goto b1
	}
	goto b0
bz:
	ds = c + 4
	dt = g + 88
	cc = 8
	if base.B2i32(s == 0) == 0 {
		goto b2
	}
b3:
	dw = 1
b4:
	if dw != 0 {
		goto m
	}
	ek = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(az))) = ek - s
	goto bA
p:
	dv = 0
	m.StepsLeft = b - 1
	Fn13460(m, l0, 14, dv)
	a = m.M
	b = m.StepsLeft
	dw = dv
	goto b4
b2:
	cd = *(*int64)(unsafe.Add(a, uint32(dt)))
	Y = cd + s
	if uint64(cd) <= uint64(Y) {
		goto b5
	}
b6:
	goto p
b7:
	e2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.StepsLeft = b - 1
	du = Fn26298(m, e2, base.I32_wrap_i64(cc*Y))
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(dt))) = Y
	*(*int32)(unsafe.Add(a, uint32(ds))) = du
	goto b3
b5:
	ej = base.I64_div_u_s(int64(4294967295), cc)
	if uint64(Y) <= uint64(ej) {
		goto b7
	}
	goto b6
bB:
	ce = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(ce == 0) == 0 {
		goto b8
	}
b9:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx != 0 {
		goto ca
	}
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn26296(m, e8)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26296(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto bC
b8:
	aA = 0
	aR = ce
	aS = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = e3 + aA
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+16))))
	if e4 != 1 {
		Z = aR
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bw == 0 {
		goto cd
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	el = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if uint64(el) <= uint64(aS) {
		by = bx
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+aA)))
	if bx == e7 {
		Z = aR
		goto q
	}
	by = bx
r:
	m.StepsLeft = b - 1
	Fn26296(m, by)
	a = m.M
	b = m.StepsLeft
	em = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Z = em
q:
	cf = aS + 1
	if uint64(cf) < uint64(Z) {
		aA = aA + 24
		aR = Z
		aS = cf
		goto cc
	}
	goto b9
cd:
	e5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	by = e5
	goto r
ca:
	*(*int32)(unsafe.Add(a, uint32(dx)+24)) = 0
	goto cb
bi:
	cg = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(cg == 0) == 0 {
		goto ce
	}
cf:
	dz = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if dz != 0 {
		goto cg
	}
ch:
	fj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn26296(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, n)
	a = m.M
	b = m.StepsLeft
	goto bj
ce:
	aD = 0
	aT = cg
	aU = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = fe + aD
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bC+16))))
	if ff != 1 {
		aa = aT
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bD == 0 {
		goto cj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC)))
	es = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	if uint64(es) <= uint64(aU) {
		bF = bE
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bD)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+aD)))
	if bE == fi {
		aa = aT
		goto s
	}
	bF = bE
t:
	m.StepsLeft = b - 1
	Fn26296(m, bF)
	a = m.M
	b = m.StepsLeft
	et = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aa = et
s:
	ch = aU + 1
	if uint64(ch) < uint64(aa) {
		aD = aD + 24
		aT = aa
		aU = ch
		goto ci
	}
	goto cf
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(bC)))
	bF = fg
	goto t
cg:
	*(*int32)(unsafe.Add(a, uint32(dz)+24)) = 0
	goto ch
bg:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fn
	ci = 8
	goto bh
bc:
	cj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(cj == 0) == 0 {
		goto ck
	}
cl:
	dA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if dA != 0 {
		goto cm
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn26296(m, fu)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, o)
	a = m.M
	b = m.StepsLeft
	goto bd
ck:
	aE = 0
	aV = cj
	aW = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = fp + aE
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bG+16))))
	if fq != 1 {
		ab = aV
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bH == 0 {
		goto cp
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	eu = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if uint64(eu) <= uint64(aW) {
		bJ = bI
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bH)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+aE)))
	if bI == ft {
		ab = aV
		goto u
	}
	bJ = bI
v:
	m.StepsLeft = b - 1
	Fn26296(m, bJ)
	a = m.M
	b = m.StepsLeft
	ev = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ab = ev
u:
	ck = aW + 1
	if uint64(ck) < uint64(ab) {
		aE = aE + 24
		aV = ab
		aW = ck
		goto co
	}
	goto cl
cp:
	fr = *(*int32)(unsafe.Add(a, uint32(bG)))
	bJ = fr
	goto v
cm:
	*(*int32)(unsafe.Add(a, uint32(dA)+24)) = 0
	goto cn
be:
	cl = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(cl == 0) == 0 {
		goto cq
	}
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if dB != 0 {
		goto cs
	}
ct:
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn26296(m, fB)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, p)
	a = m.M
	b = m.StepsLeft
	goto bf
cq:
	aF = 0
	aX = cl
	aY = 0
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = fw + aF
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	if fx != 1 {
		ac = aX
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bL == 0 {
		goto cv
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	ew = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	if uint64(ew) <= uint64(aY) {
		bN = bM
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bL)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+aF)))
	if bM == fA {
		ac = aX
		goto w
	}
	bN = bM
x:
	m.StepsLeft = b - 1
	Fn26296(m, bN)
	a = m.M
	b = m.StepsLeft
	ex = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ac = ex
w:
	cm = aY + 1
	if uint64(cm) < uint64(ac) {
		aF = aF + 24
		aX = ac
		aY = cm
		goto cu
	}
	goto cr
cv:
	fy = *(*int32)(unsafe.Add(a, uint32(bK)))
	bN = fy
	goto x
cs:
	*(*int32)(unsafe.Add(a, uint32(dB)+24)) = 0
	goto ct
bb:
	if l0 != 0 {
		goto cw
	}
cx:
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto cx
a0:
	if l0 != 0 {
		goto cy
	}
cz:
	goto b
cy:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto cz
a1:
	u = l2
	goto a2
a3:
	a0 = u
	goto a4
a5:
	v = 4294967295
	goto a6
a7:
	fF = *(*int32)(unsafe.Add(a, uint32(dF)))
	base.MemoryCopy(m, l1, fF+base.I32_wrap_i64(aZ), dG)
	goto a8
a9:
	dI = dH
	a1 = cs
	ad = v
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = u - ad
	dJ = base.I32_wrap_i64(a1) * 24
	dK = dI + dJ
	cu = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	if uint64(ct) < uint64(cu) {
		goto cB
	}
	a2 = cu
cC:
	if 4294967295 <= uint64(a2) {
		goto cD
	}
	ae = a2
cE:
	dL = base.I32_wrap_i64(ae)
	if dL != 0 {
		goto cF
	}
cG:
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	eF = *(*int64)(unsafe.Add(a, uint32(dM+dJ)+8))
	cv = a1 + base.I64_extend_i32_u(base.B2i32(ae == eF))
	a3 = ad + ae
	if uint64(a3) < uint64(u) {
		dI = dM
		a1 = cv
		ad = a3
		goto cA
	}
	cw = cv
	a4 = a3
	goto ba
cB:
	a2 = ct
	goto cC
cD:
	ae = 4294967295
	goto cE
cF:
	fG = *(*int32)(unsafe.Add(a, uint32(dK)))
	base.MemoryCopy(m, l1+base.I32_wrap_i64(ad), fG, dL)
	goto cG
aW:
	if l0 != 0 {
		goto cH
	}
cI:
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto cI
aX:
	m.StepsLeft = b - 1
	Fn26296(m, l)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto cJ
	}
cK:
	goto b
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto cK
aY:
	cy = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(cy == 0) == 0 {
		goto cL
	}
cM:
	dO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if dO != 0 {
		goto cN
	}
cO:
	fM = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn26296(m, fM)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, q)
	a = m.M
	b = m.StepsLeft
	goto aZ
cL:
	aG = 0
	a5 = cy
	a6 = cx
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = fH + aG
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bP+16))))
	if fI != 1 {
		af = a5
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if bQ == 0 {
		goto cQ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	eH = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	if uint64(eH) <= uint64(a6) {
		bS = bR
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+aG)))
	if bR == fL {
		af = a5
		goto y
	}
	bS = bR
z:
	m.StepsLeft = b - 1
	Fn26296(m, bS)
	a = m.M
	b = m.StepsLeft
	eI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	af = eI
y:
	cz = a6 + 1
	if uint64(cz) < uint64(af) {
		aG = aG + 24
		a5 = af
		a6 = cz
		goto cP
	}
	goto cM
cQ:
	fJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = fJ
	goto z
cN:
	*(*int32)(unsafe.Add(a, uint32(dO)+24)) = 0
	goto cO
aU:
	cA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(cA == 0) == 0 {
		goto cR
	}
cS:
	dP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if dP != 0 {
		goto cT
	}
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn26296(m, fT)
	a = m.M
	b = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn26296(m, fU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, r)
	a = m.M
	b = m.StepsLeft
	goto aV
cR:
	aH = 0
	a7 = cA
	a8 = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = fO + aH
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bT+16))))
	if fP != 1 {
		ag = a7
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if bU == 0 {
		goto cW
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	eJ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	if uint64(eJ) <= uint64(a8) {
		bW = bV
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bU)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+aH)))
	if bV == fS {
		ag = a7
		goto A
	}
	bW = bV
B:
	m.StepsLeft = b - 1
	Fn26296(m, bW)
	a = m.M
	b = m.StepsLeft
	eK = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ag = eK
A:
	cB = a8 + 1
	if uint64(cB) < uint64(ag) {
		aH = aH + 24
		a7 = ag
		a8 = cB
		goto cV
	}
	goto cS
cW:
	fQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = fQ
	goto B
cT:
	*(*int32)(unsafe.Add(a, uint32(dP)+24)) = 0
	goto cU
j:
	if G == -1 {
		goto i
	}
	if uint64(G) <= uint64(F) {
		H = G
		goto aP
	}
	goto i
aM:
	cG = -1
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(F) < uint64(ba) {
		goto cX
	}
	cH = ba
cY:
	if ba < 0 {
		goto cZ
	}
	cI = cH
c0:
	G = cI
	goto j
aO:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	cE = 0
	if ai < cE {
		goto c1
	}
	dR = base.B2i32(uint64(ai^9223372036854775807) < uint64(F))
c2:
	if dR != 0 {
		goto c3
	}
	cF = ai + F
c4:
	G = cF
	goto j
aN:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	cC = 0
	if ah < cC {
		goto c5
	}
	dQ = base.B2i32(uint64(ah^9223372036854775807) < uint64(a9))
c6:
	if dQ != 0 {
		goto c7
	}
	cD = ah + a9
c8:
	G = cD
	goto j
c5:
	dQ = base.B2i32(uint64(a9) < uint64(cC-ah))
	goto c6
c7:
	cD = -1
	goto c8
c1:
	dR = base.B2i32(uint64(F) < uint64(cE-ai))
	goto c2
c3:
	cF = -1
	goto c4
cX:
	cH = cG
	goto cY
cZ:
	cI = cG
	goto c0
aR:
	bc = I - 1
	al = ak
	goto aT
aS:
	J = aj
	goto e
k:
	if L == -1 {
		goto h
	}
	if uint64(L) <= uint64(K) {
		N = L
		goto aG
	}
	goto h
aD:
	cP = -1
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(K) < uint64(be) {
		goto c9
	}
	cQ = be
da:
	if be < 0 {
		goto db
	}
	cR = cQ
dc:
	L = cR
	goto k
aF:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	cN = 0
	if an < cN {
		goto dd
	}
	dU = base.B2i32(uint64(an^9223372036854775807) < uint64(K))
de:
	if dU != 0 {
		goto df
	}
	cO = an + K
dg:
	L = cO
	goto k
aE:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	cL = 0
	if am < cL {
		goto dh
	}
	dT = base.B2i32(uint64(am^9223372036854775807) < uint64(bd))
di:
	if dT != 0 {
		goto dj
	}
	cM = am + bd
dk:
	L = cM
	goto k
dh:
	dT = base.B2i32(uint64(bd) < uint64(cL-am))
	goto di
dj:
	cM = -1
	goto dk
dd:
	dU = base.B2i32(uint64(K) < uint64(cN-an))
	goto de
df:
	cO = -1
	goto dg
c9:
	cQ = cP
	goto da
db:
	cR = cP
	goto dc
aI:
	bg = O - 1
	aq = ap
	goto aK
aJ:
	P = ao
	goto d
aB:
	if l0 != 0 {
		goto dl
	}
dm:
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto dm
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto az
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto ax
aa:
	if l0 != 0 {
		goto dn
	}
do:
	d = -1
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto do
ab:
	if l0 != 0 {
		goto dp
	}
dq:
	goto b
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto dq
ac:
	dZ = e + 4
	aI = e + 16
	if Q == 0 {
		goto dr
	}
	c1 = Q
ds:
	at = c1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(at) < uint64(as) {
		at = at << 1
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = Q + 1
	c2 = 24
	R = at - Q
	if base.B2i32(R == 0) == 0 {
		goto du
	}
dv:
	d2 = 1
dw:
	if d2 != 0 {
		goto dx
	}
dy:
	if l0 != 0 {
		goto dz
	}
dA:
	goto b
dr:
	c1 = 16
	goto ds
dB:
	eT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bk = eT
	goto ad
C:
	d1 = 0
	m.StepsLeft = b - 1
	Fn13460(m, l0, 14, d1)
	a = m.M
	b = m.StepsLeft
	d2 = d1
	goto dw
du:
	c3 = *(*int64)(unsafe.Add(a, uint32(aI)))
	au = c3 + R
	if uint64(c3) <= uint64(au) {
		goto dC
	}
dD:
	goto C
dE:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	d0 = Fn26298(m, f2, base.I32_wrap_i64(c2*au))
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = au
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	goto dv
dC:
	eQ = base.I64_div_u_s(int64(4294967295), c2)
	if uint64(au) <= uint64(eQ) {
		goto dE
	}
	goto dD
dx:
	d3 = g + 88
	c4 = 8
	if base.B2i32(R == 0) == 0 {
		goto dF
	}
dG:
	d6 = 1
dH:
	if d6 != 0 {
		goto dB
	}
	eS = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eS - R
	goto dy
D:
	d5 = 0
	m.StepsLeft = b - 1
	Fn13460(m, l0, 14, d5)
	a = m.M
	b = m.StepsLeft
	d6 = d5
	goto dH
dF:
	c5 = *(*int64)(unsafe.Add(a, uint32(d3)))
	av = c5 + R
	if uint64(c5) <= uint64(av) {
		goto dI
	}
dJ:
	goto D
dK:
	f3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.StepsLeft = b - 1
	d4 = Fn26298(m, f3, base.I32_wrap_i64(c4*av))
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(d3))) = av
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d4
	goto dG
dI:
	eR = base.I64_div_u_s(int64(4294967295), c4)
	if uint64(av) <= uint64(eR) {
		goto dK
	}
	goto dJ
dz:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto dA
af:
	if l0 != 0 {
		goto dL
	}
dM:
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto dM
ag:
	ay = 0
	dg = c9
	dh = bn
	goto av
ai:
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = f9
	goto g
aj:
	aL = aJ
	goto g
ak:
	aL = aJ
	goto g
al:
	base.MemoryCopy(m, aK, aJ, b1)
	goto am
an:
	bo = db
	goto ao
ap:
	x = 4294967295
	goto aq
ar:
	base.MemoryCopy(m, aL+base.I32_wrap_i64(w), l1+base.I32_wrap_i64(aw), d9)
	goto as
at:
	de = 0
	goto au
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto Z
}
func Fn14103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = Fn14115(m, e, l2, l3)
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
	aC = 8723478
J:
	if l3 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8529479, f)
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
	aH = Fn14114(m, e, aG, aF, aG)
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
	aJ = Fn14114(m, e, K-2, aF, 0)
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
	aU = 75670044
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[54]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[54]))))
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
	l = 8837877
	n = X + 24994992
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = l
	k = bH
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[54]))))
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
	bK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[55])))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[54]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[54]))))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b7 != 0 {
		goto au
	}
	cl = *(*int32)(unsafe.Add(a, _consts[57]))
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
	A = 8581969
	B = ah + 24994992
m:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = A
	t = bR
g:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[54]))))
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[58]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if ai == a5 {
		goto aI
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[54]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[54]))))
	if bU == bV {
		goto t
	}
	D = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))))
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
	j = 8837871
	k = i
	goto c
Y:
	l = 8837871
	n = w + 24994992
	goto e
Z:
	j = 8837872
	k = i
	goto c
aa:
	l = 8837872
	n = S + 24994992
	goto e
ab:
	j = 8837873
	k = i
	goto c
ac:
	l = 8837873
	n = T + 24994992
	goto e
ad:
	j = 8837874
	k = i
	goto c
ae:
	l = 8837874
	n = U + 24994992
	goto e
af:
	j = 8837875
	k = i
	goto c
ag:
	l = 8837875
	n = V + 24994992
	goto e
ah:
	j = 8837876
	k = i
	goto c
ai:
	l = 8837876
	n = W + 24994992
	goto e
aj:
	j = 8837877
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
	bL = Fn14139(m, e, l2, 25000020, a2+25000128)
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
	s = 8581966
	t = r
	goto g
aA:
	A = 8581966
	B = a4 + 24994992
	goto m
aB:
	s = 8581967
	t = r
	goto g
aC:
	A = 8581967
	B = af + 24994992
	goto m
aD:
	s = 8581968
	t = r
	goto g
aE:
	A = 8581968
	B = ag + 24994992
	goto m
aF:
	s = 8581969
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
	b2 = Fn14139(m, e, G, 58505172, 0)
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
	G = 8654952
	goto h
aS:
	E = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[60]))))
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
	G = 8732365
	goto h
aK:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[54]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[54]))))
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[61]))))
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
	G = 8654962
	goto h
aU:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[54]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[54]))))
	if bY == bZ {
		goto aW
	}
	goto aX
a0:
	G = 8732375
	goto h
aZ:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[54]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[54]))))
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
	b5 = Fn13942(m, c, 80)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aq = b5
	goto av
au:
	b8 = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	bb = m.T0[b8].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ca) <= 79 {
		goto a2
	}
a3:
	bh = *(*int64)(unsafe.Add(a, _consts[64]))
	if bh <= 0 {
		goto x
	}
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	bj = base.I64_extend_i32_s(bb)
	if bh-bj <= bi {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
x:
	cb = *(*int32)(unsafe.Add(a, _consts[57]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[65]))
	ao = ce + cg
	*(*int32)(unsafe.Add(a, _consts[65])) = ao
	ch = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ch) < uint32(ao) {
		goto a5
	}
a6:
	ci = 75669684
	cj = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = cj + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
	ck = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ap) <= uint32(ck) {
		d = H
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = ap
	d = H
	goto q
a2:
	*(*int32)(unsafe.Add(a, _consts[63])) = 80
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	bk = *(*int64)(unsafe.Add(a, _consts[71]))
	if base.B2i32(bk == 0)|base.B2i32(bi < bk-bj) != 0 {
		goto x
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, _consts[68])) = ao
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
	cO = Fn26283(m, p)
	a = m.M
	b = m.StepsLeft
	au = cO + at
	m.StepsLeft = b - 1
	av = Fn13942(m, c, base.I64_extend_i32_u(au))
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
	Fn14116(m, l0, d, av)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn14116(m, l0, d, ax)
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
	cS = Fn26283(m, ay)
	a = m.M
	b = m.StepsLeft
	az = cS + 1
	m.StepsLeft = b - 1
	aA = Fn13942(m, c, base.I64_extend_i32_u(az))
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
	Fn14116(m, l0, d, aB)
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
	bd = Fn14117(m, c, d, h, cW, f+44)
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
	Fn13981(m, l0, 8534156, f+32)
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
	Fn13919(m, c, q)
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
	co = Fn26283(m, ar)
	a = m.M
	b = m.StepsLeft
	as = co + 1
	bl = base.I64_extend_i32_u(as)
	if c != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	cr = Fn13928(m, bl)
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
	cp = Fn13942(m, c, bl)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	p = cp
	goto bk
r:
	cA = *(*int32)(unsafe.Add(a, _consts[56]))
	if cA != 0 {
		goto bl
	}
bm:
	cI = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn13922(m, c, d)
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
	cB = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 75669648
	cF = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = cF - cC
	cG = 75669684
	cH = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = cH - 1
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
	c8 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c8 != 0 {
		goto bo
	}
bp:
	dg = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn13922(m, c, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto i
bo:
	c9 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 75669648
	dd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = dd - da
	de = 75669684
	df = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = df - 1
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
	aC = 8418298
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8523815, f+16)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14490(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn14103(m, l0, 0, cH, cK)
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
	Fn13919(m, a6, O)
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
	Fn13981(m, l0, 8528835, e)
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
	Fn14358(m, h, s)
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
	bw = 75670044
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
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[54]))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[54]))))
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
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[54]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[54]))))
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
	dg = Fn14560(m, l0, d)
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
	di = Fn14632(m, l0, d, al)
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
	bL = Fn14528(m, l0, 9, dn, 0, do)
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
	bS = Fn14108(m, l0)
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
	bi = Fn14630(m, l0, d, 129, bh, bh)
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
	dz = Fn13999(m, q)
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
	dF = Fn14538(m, p+-44, l2)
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
	dM = Fn14394(m, c, 72, 0, au)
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
	Fn14612(m, l0, n, dP, 1, dQ)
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
	d0 = Fn14395(m, c, 149, dZ, n, bX)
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
	Fn14640(m, l0)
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
	Fn14633(m, l0, d, l2, j)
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
	ec = Fn14394(m, c, 119, ay, ax)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14634(m, l0, H)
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
	v = Fn14594(m, l0, l1, l2, aB, aB, aB, b4, ap)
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
	Fn14635(m, c, d, j, -1, J)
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
	l = Fn13942(m, i, base.I64_extend_i32_u(ar+2))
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
	aF = Fn14532(m, c, 15)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ey = Fn14636(m, l0, d, 114, 8, j, l, p+-4, p+-8)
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
	eY = Fn14122(m, c, 27, cr, V, U, r)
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
	Fn14638(m, l0, d)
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
	e9 = Fn14533(m, c, 123, j)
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
	fd = Fn14525(m, c, 7, 0, 1, cu, aT, -12)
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
	Fn14543(m, c, L)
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
	dV = Fn14525(m, c, 149, dT, n, bV, dU, -1)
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
	d3 = Fn14121(m, c, 149, bY, n, 0)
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
	d9 = Fn14394(m, c, 76, b5, aw)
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
	ei = Fn14533(m, c, 145, j)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	ek = Fn14394(m, c, 87, k, 1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aZ
D:
	m.StepsLeft = b - 1
	Fn14596(m, c, cD)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14605(m, v)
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
	Fn14639(m, l0, d, al, fh, fi, aL, ct, base.B2i32(fj == 0), 11, x, cc)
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
	e2 = Fn14395(m, c, 47, az, cs, K)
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
	e0 = Fn14394(m, c, 135, w, K)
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
	eU = Fn14636(m, l0, d, 114, 8, j, l, p+-4, p+-8)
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
	Fn14605(m, v)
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
	cn = Fn14533(m, c, 35, w)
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
	eP = Fn14395(m, c, 95, w, co, K)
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
	eI = Fn14394(m, c, 160, az, J)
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
	eC = Fn14637(m, eB, u)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cl = eC
bD:
	m.StepsLeft = b - 1
	eE = Fn14525(m, c, 98, I, r, W, cl, r)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eG = Fn14122(m, c, 140, w, W, I, r)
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
	Fn14635(m, c, d, j, en, aD)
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
	Fn14605(m, v)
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
	Fn14595(m, c, aA)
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
	eL = Fn14636(m, l0, d, 114, 8, j, 0, p+-4, p+-8)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bA
bx:
	cp = 75670064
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
	fn = Fn14394(m, c, 39, w, L+1)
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
	cE = 75670064
	goto bI
bp:
	cF = 75670064
	goto bq
aL:
	m.StepsLeft = b - 1
	Fn14641(m, c, k, 8778402)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto aM
L:
	m.StepsLeft = b - 1
	Fn13923(m, h, o)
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
	fM = *(*int32)(unsafe.Add(a, _consts[56]))
	if fM != 0 {
		goto bK
	}
bL:
	fU = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn13922(m, h, g)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
bK:
	fN = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 75669648
	fR = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = fR - fO
	fS = 75669684
	fT = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = fT - 1
	goto bL
}
func Fn14822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bs = Fn14108(m, d)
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
	if bx == 25017200 {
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
	bA = Fn14121(m, b, 95, l2, aC, aB)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
Z:
	m.StepsLeft = c - 1
	bF = Fn14121(m, b, 95, aE, aD, ay)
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
	bN = Fn14121(m, b, 95, l2, aJ, l)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = c - 1
	bR = Fn14121(m, b, 17, l, 0, 1)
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
	if cD == 8677 {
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
	ak = Fn14658(m, d, cI, O)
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
	S = 75670064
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
	T = 75670064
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
	bZ = Fn14121(m, b, 51, l4, aK, aK)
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
	b4 = Fn14121(m, b, 87, aM, 1, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	b8 = Fn14121(m, b, 82, l4, aN, 0)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = c - 1
	cc = Fn14121(m, b, 98, ac, 2, aP)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	ch = Fn14121(m, b, 140, aR, aQ, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto j
P:
	m.StepsLeft = c - 1
	cl = Fn14109(m, b, 23, aT, 0, l4, 1)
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
	cp = Fn14121(m, b, 131, aV, aW, aW)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
T:
	aY = 75670064
	goto U
V:
	aZ = 75670064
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
	cA = Fn14121(m, b, 87, a1, 1, 0)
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
	cL = Fn14121(m, z, 82, ak, O, 0)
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
	Q = 75670064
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
	bh = Fn14145(m, d, c4)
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
	c8 = Fn14525(m, b, 86, ao, ao, ao, bi, -2)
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
	dd = Fn14121(m, b, 60, aq, 0, 1)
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
	dh = Fn14121(m, b, X, l3, i, bk)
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
	dt = *(*int32)(unsafe.Add(a, _consts[56]))
	if dt != 0 {
		goto aO
	}
aP:
	dB = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn13922(m, g, f)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aO:
	du = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 75669648
	dy = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = dy - dv
	dz = 75669684
	dA = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = dA - 1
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
	bm = 75670064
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
	bn = 75670064
	goto aT
}
func Fn16555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bD = Fn16556(m, l0, l1)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, bE, 8502895)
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
	Fn16181(m, 6, 786689, 8838600, c)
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
	Q = Fn16720(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	f6 = Fn26283(m, g)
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
	gb = Fn26276(m, cH, cK)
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
	f = Fn17004(m, dm, 9104265, 0)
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
	Fn15308(m, gY)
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
	e2 = Fn26283(m, co)
	a = m.M
	b = m.StepsLeft
	if 3 < uint32(e2+(cn+cp)) {
		y = aO
		goto i
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8502895)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 786691, cq, cq)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8502895)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, bH, bH)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, bG, 8502895)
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
	Fn16181(m, 6, 524556, 8838600, c+16)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, cb, 8502895)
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
	Fn16181(m, 6, 524556, 8632389, c+32)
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
	aF = Fn17003(m, b7, 9104265, aE)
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
	en = Fn15319(m, em, aF, b8, b9, b9)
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
	Fn17007(m, eo, 9104265, 0)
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
	eB = Fn26283(m, aJ)
	a = m.M
	b = m.StepsLeft
	ce = eB
	goto at
W:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8502895)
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
	Fn16181(m, 6, 147, 8771819, c - -64)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, ct, 8502895)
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
	Fn16181(m, 6, 524556, 8816769, c+80)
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
	fq = Fn17093(m, fo, fp, l2+28, 7)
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
	fm = Fn17086(m, fk, l2+24, fl, l2+20)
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
	fi = Fn17084(m, ff, fg, fh)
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
	fd = Fn17071(m, cr, l2+20)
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
	e9 = Fn17066(m, e8, l2+20)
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
	fb = Fn17081(m, cr, cs)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cC = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, cC, 8502895)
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
	Fn16181(m, 6, 524556, 8816823, c+96)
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
	fW = Fn17095(m, fT, fV, cv)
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
	fR = Fn17089(m, fP, fQ, cv)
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
	fN = Fn17087(m, fL, fM)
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
	fJ = Fn17074(m, cA, J)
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
	fF = Fn17068(m, fE, J)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cx = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, cx, 8502895)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 786691, cy, cy)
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
	fH = Fn17082(m, cA, cB)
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
	Fn15308(m, g3)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8424832)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dT = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 103, dT, dT)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
bB:
	m.StepsLeft = b - 1
	gC = Fn26283(m, g)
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
	dk = Fn26283(m, g)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8424832)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 524550, dj, dj)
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
	gf = Fn15280(m, h+8, g)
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
	gp = Fn15395(m, cR, 1)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8424832)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 116, di, di)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto c
bC:
	m.StepsLeft = b - 1
	gd = Fn15278(m, h+8, g)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8424832)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 122, cP, cP)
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
	gF = Fn15319(m, dn, f, e, do, do)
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
	gT = Fn17024(m, f, e, h+12, g)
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
	Fn15308(m, gV)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17007(m, f, 9104265, 0)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8502895)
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
	Fn16181(m, 6, 147, 8522045, c+48)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn17992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 9104265
	m.StepsLeft = b - 1
	bV = Fn15247(m, l2, 9095114, c+352)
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
	bO = Fn15021(m, c+384, ay)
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
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 9104265
	m.StepsLeft = b - 1
	bQ = Fn15247(m, l2, 9095593, c+368)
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
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 9104265
	m.StepsLeft = b - 1
	bT = Fn15247(m, l2, 9095095, c+336)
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
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 9104265
	m.StepsLeft = b - 1
	ct = Fn15247(m, l2, 9095303, c+320)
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
	gm = Fn15232(m, l2, 9104214)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9104265
	m.StepsLeft = b - 1
	bY = Fn15247(m, l2, 9060501, c+16)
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
	cp = Fn15232(m, l2, 9016554)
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
	cr = Fn15232(m, l2, 9104214)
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
	cb = Fn15232(m, l2, 9055776)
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
	ce = Fn15485(m, l2, cd)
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
	ci = Fn15247(m, l2, 8520852, c)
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
	b1 = Fn15232(m, l2, 9056295)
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
	b4 = Fn15485(m, l2, b3)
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
	b6 = Fn15232(m, l2, 9057397)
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
	b9 = Fn15485(m, l2, b8)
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
	ck = Fn15232(m, l2, 9056461)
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
	cn = Fn15485(m, l2, cm)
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
	cw = Fn15232(m, l2, 9104214)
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
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 9104265
	m.StepsLeft = b - 1
	cB = Fn15247(m, l2, 9095192, c+304)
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
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 9104265
	m.StepsLeft = b - 1
	cE = Fn15247(m, l2, 9094890, c+288)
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
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 9104265
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l3 + 16
	m.StepsLeft = b - 1
	cK = Fn15247(m, l2, 8520941, c+272)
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
	cO = Fn15232(m, l2, 8993805)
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
	cQ = Fn15232(m, l2, 9061245)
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
	cU = Fn15232(m, l2, 8949543)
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
	cW = Fn15232(m, l2, 9104214)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9104265
	m.StepsLeft = b - 1
	f0 = Fn15247(m, l2, 9059543, c - -64)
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
	f6 = Fn15021(m, c+392, au)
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
	f8 = Fn15247(m, l2, 8762963, c+48)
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
	ge = Fn15021(m, c+392, ax)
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
	gg = Fn15232(m, l2, 9061476)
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
	gi = Fn15247(m, l2, 8762963, c+32)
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
	cM = Fn17993(m, aG, l2)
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
	cS = Fn17993(m, aH, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 9104265
	m.StepsLeft = b - 1
	c9 = Fn15247(m, l2, 9059533, c+256)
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
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 9104265
	m.StepsLeft = b - 1
	c7 = Fn15247(m, l2, 9060016, c+208)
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
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 9104265
	m.StepsLeft = b - 1
	c1 = Fn15247(m, l2, 9060292, c+240)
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
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 9104265
	m.StepsLeft = b - 1
	c4 = Fn15247(m, l2, 9060335, c+224)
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
	d8 = Fn15232(m, l2, 9104214)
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
	dI = Fn17994(m, l2, dH)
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
	dh = Fn15021(m, c+392, W)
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
	dn = Fn15247(m, l2, 8763025, c+192)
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
	dv = Fn15021(m, c+392, Z)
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
	dx = Fn15232(m, l2, 9061476)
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
	dD = Fn15247(m, l2, 8763025, c+176)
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
	dk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH)<<2)+uint32(_consts[73])))
	m.StepsLeft = b - 1
	dl = Fn15232(m, l2, dk)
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
	dA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[73])))
	m.StepsLeft = b - 1
	dB = Fn15232(m, l2, dA)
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
	dU = Fn15232(m, l2, 9058557)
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
	dS = Fn15232(m, l2, 9058549)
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
	dQ = Fn15232(m, l2, 9058963)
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
	dO = Fn15232(m, l2, 9058970)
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
	dM = Fn15232(m, l2, 9057835)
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
	d6 = Fn17994(m, l2, d5)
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
	d0 = Fn15021(m, c+392, dZ)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[73])))
	m.StepsLeft = b - 1
	d3 = Fn15232(m, l2, d2)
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
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9104265
	m.StepsLeft = b - 1
	eh = Fn15247(m, l2, 9059578, c+160)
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
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9104265
	m.StepsLeft = b - 1
	ef = Fn15247(m, l2, 9060038, c+128)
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
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9104265
	m.StepsLeft = b - 1
	ec = Fn15247(m, l2, 9060358, c+144)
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
	fj = Fn15232(m, l2, 9104214)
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
	fh = Fn15232(m, l2, 8637031)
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
	eB = Fn15021(m, c+392, ah)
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
	eD = Fn15232(m, l2, 9061476)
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
	eF = Fn15247(m, l2, 8763025, c+96)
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
	ev = Fn15232(m, l2, 8892024)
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
	ep = Fn15021(m, c+392, ae)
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
	er = Fn15247(m, l2, 8763025, c+112)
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
	ff = Fn15232(m, l2, 9061476)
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
	fb = Fn15232(m, l2, 8646080)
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
	e9 = Fn15232(m, l2, 9061476)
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
	e5 = Fn15232(m, l2, 8756423)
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
	e3 = Fn15232(m, l2, 9061476)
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
	eZ = Fn15232(m, l2, 8761107)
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
	eL = Fn15232(m, l2, 8426679)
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
	eP = Fn15232(m, l2, 9061476)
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
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9104265
	m.StepsLeft = b - 1
	fm = Fn15247(m, l2, 9059589, c+80)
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
	fX = Fn15232(m, l2, 9104214)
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
	aq = 58636288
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
	fH = Fn15021(m, c+392, ao)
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
	fJ = Fn15232(m, l2, 9061476)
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
	fL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM)<<2)+uint32(_consts[74])))
	m.StepsLeft = b - 1
	fM = Fn15232(m, l2, fL)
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
	fB = Fn15232(m, l2, 8892024)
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
	fu = Fn15021(m, c+392, al)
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
	fw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[74])))
	m.StepsLeft = b - 1
	fx = Fn15232(m, l2, fw)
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
	fS = Fn15232(m, l2, 9061476)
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
	fV = Fn15232(m, l2, fU)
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
func Fn19499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	tW = Fn19500(m, l0, l3)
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
	lv = Fn16530(m, tZ, 8823300, t0)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 150, 8823287, 0)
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
	lw = Fn16254(m, t6, 8979992, t7)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 129, 8979979, 0)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	lx = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 131, lx, lx)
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
	uH = Fn17004(m, lL, 9104265, 0)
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
	J = Fn16236(m)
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
	uV = Fn16243(m, J, uU, 0)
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
	uX = Fn16244(m, J, aJ, 4)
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
	uZ = Fn16244(m, J, aJ, 4)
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
	u1 = Fn16244(m, J, aJ, 4)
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
	u3 = Fn16244(m, J, aJ, 4)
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
	u5 = Fn16244(m, J, aJ, lN)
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
	u7 = Fn16244(m, J, aJ, 4)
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
	u9 = Fn16244(m, J, aJ, 4)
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
	vc = Fn16244(m, J, lO, vb)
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
	Fn17010(m, vf, vg)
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
	vj = Fn16244(m, J, n+80, 4)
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
	vp = Fn16244(m, J, n+80, 4)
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
	vs = Fn16244(m, J, lQ, vr)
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
	Fn17010(m, vv, vw)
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
	vz = Fn16244(m, J, n+80, 4)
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
	vE = Fn16246(m, J, n, n+76)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn16237(m, J)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, n - -64, 8)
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
	Fn17010(m, n+80, 1024)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, n, 72)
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
	Fn19506(m, wg, l1, wh, ae, cm)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, q5, 1024)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, ae, 1024)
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
	Fn17009(m, q7, q6, 9104265, 0)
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
	ui = Fn26276(m, 8674727, lz)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	lD = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 106, lD, lD)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	lE = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, lE, 8647170)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4
	m.StepsLeft = b - 1
	Fn16181(m, 57, 217, 8422598, aV)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 125, 8706803, 0)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ux
	m.StepsLeft = b - 1
	Fn16181(m, 57, 234, 8400583, aU)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8678476)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 235, 8511525, 0)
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
	uF = Fn17012(m, lL, 9104265, 0)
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
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	lM = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, lM, 8674855)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 235, 8396041, 0)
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
	vm = Fn16244(m, J, lP, vl)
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
	vC = Fn16244(m, J, lR, vB)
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
	Fn19506(m, vJ, n+80, 1024, n, 72)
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
	Fn19506(m, vN, lU, 1024, n, 72)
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
	Fn17009(m, qQ, qP, 9104265, 0)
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
	Fn17014(m, qQ, qP, 9104265, 0)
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
	Fn17014(m, q7, q6, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dA, l, dB, dC, dD, dE, dF, dG, dH, dI, i, f, dJ, dK, dL int32
	var d, bl, bm, dM, dN, C, X, g, D, K, dO, bn, dP, dQ, dR, dS int32
	var bo, dT, bp, dU, dV, dW, Y, bq, dX, dY, Z, L, dZ, d0, s, d1 int32
	var d2, t, c, ap, br, bs, bt, aq, d3, d4, d5, d6, ar, bu, d7, d8 int32
	var p, bv, d9, ea, eb, ec, ed, ee, ef, eg, as, u, bw, bx, aa, by int32
	var E, at, au, ab, bz, F, bA, bB, G, bC, bD, bE, bF, bG, av, bH int32
	var bI, bJ, bK, H, bL, bM, bN, bO, bP, aw, bQ, bR, bS, ax, eh, ei int32
	var ej, bT, ek, el, ay, bU, bV, bW, az, em, en, eo, ep, aA, aB, eq int32
	var n, er, aC, aD, v, bX, bY, aE, aF, aG, ac, bZ, aH, b0, b1, b2 int32
	var es, b3, b4, aI, b5, aJ, b6, b7, b8, b9, ad, aK, ca, N, cb, ae int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aL, aM int32
	var aN, aO, eH, eI, eJ, eK, aP, cc, cd, ce, I, eL, aQ, cf, cg, ch int32
	var aR, eM, eN, eO, eP, aS, ci, cj, ck, eQ, eR, eS, h, cl, aT, aU int32
	var cm, cn, aV, eT, eU, co, O, af, j, eV, eW, eX, aW, cp, cq, cr int32
	var aX, eY, eZ, e0, e1, aY, aZ, cs, ct, cu, e2, P, cv, cw, cx, cy int32
	var cz, ag, e3, e4, e5, e6, e7, e8, e9, e, a0, fa, Q, w, ah, cA int32
	var fb, fc, cB, cC, cD, o, J, cE, cF, cG, ai, fd, x, fe, cH, cI int32
	var ff, cJ, fg, cK, fh, fi, cL, fj, fk, cM, cN, cO, cP, cQ, aj, cR int32
	var a1, a2, cS, fl, fm, cT, ak, a3, cU, a4, al, fn, fo, fp, fq, a5 int32
	var a6, cV, cW, cX, a7, fr, cY, cZ, am, a8, a9, ba, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, R, fB, c0, fC, fD, fE, c1, fF, fG, fH, c2 int32
	var c3, bb, c4, fI, fJ, fK, fL, bc, bd, fM, fN, fO, fP, fQ, be, c5 int32
	var S, T, c6, c7, c8, bf, fR, fS, fT, fU, bg, c9, da, db, fV, fW int32
	var dc, dd, de, U, fX, q, fY, fZ, f0, f1, df, f2, y, r, z, A int32
	var f3, f4, V, an, B, ao, f5, bh, bi int32
	var dg, dh, f6, f7, di, f8, dj, f9, bj, dk, dl, ga, dm, dn, do, dp int64
	var dq, dr, gb, gc, ds, gd, dt, ge, bk, du, dv, gf, dw, dx, dy, W int64
	var dz int64
	k = 0
	dg = 0
	dA = m.G0
	l = dA - 32
	m.G0 = l
	if l1 == k {
		i = k
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dB != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if dC != 0 {
		i = k
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	m.StepsLeft = b - 1
	dH = Fn17457(m, dG, l, dF, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		bh = k
		bi = l
		goto j
	}
	i = l
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dL = m.G0
	d = dL - 1232
	m.G0 = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	if l1 == bl {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn20456(m, l4, l5, l0+8, dJ, dK, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bm == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = bm
	X = dN
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+144))
	K = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(K) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if dR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+152))
	m.StepsLeft = b - 1
	dX = Fn17038(m, d+1132, l1, K)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		y = 0
		r = d
		z = l
		A = i
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if Z < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z
	L = d + 1168
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = L
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	s = d + 1040
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	t = 1
	c = d + 1132
	ap = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br == ap {
		goto z
	}
	aq = br
A:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d3&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = aq + d6
l:
	bu = ar
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	p = g + d0<<1
	if i != 0 {
		goto D
	}
	bv = p
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, g+d8, bv, C, X, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		q = t
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, bu, p, g+ed*3, C, X, L, 49)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		q = t
		goto b
	}
	as = int32(uint32(dV*dW+7) >> 3)
	if uint32(Z) < uint32(as) {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z - as
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = as + L
	u = d + 1160
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	by = bx - aa + 7
	E = int32(uint32(by) >> 3)
	if uint32(bw) < uint32(E) {
		ax = k
		goto m
	}
	at = bw - E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = au + E
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	bz = aa + 7
	F = int32(uint32(bz) >> 3)
	if uint32(at) < uint32(F) {
		ax = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at - F
	*(*int32)(unsafe.Add(a, uint32(u))) = F + ab
	if E != 0 {
		goto F
	}
	do = 0
G:
	*(*int64)(unsafe.Add(a, uint32(d+1080))) = do
	if F != 0 {
		goto H
	}
	bS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(d+1076))) = bS
	ax = 1
m:
	if ax == 0 {
		q = t
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(d)+1080))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32, int64))(m, s, dy)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32))(m, s, 3)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+1076))
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, s, bT)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ay = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bU == ay {
		goto J
	}
	az = bU
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if em&1 != 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = az + ep
n:
	aB = aA
M:
	eq = m.G0
	n = eq - 208
	m.G0 = n
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(er)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if aD == 0 {
		I = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	bX = -1
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = L
	aF = 0
	aG = n + 32
	ac = k
	bZ = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac) < uint32(v) {
		goto O
	}
	b5 = aE
	aJ = aF
	b6 = ac
P:
	b7 = b6 - v
	*(*int32)(unsafe.Add(a, uint32(aG))) = int32(uint32(aJ)>>(uint(b7)%32)) & int32(int64(bX<<(uint(v)%32))^int64(bX))
	b8 = bZ + 1
	if b8 != aD {
		aE = b5
		aF = aJ
		aG = aG + 4
		ac = b7
		bZ = b8
		goto N
	}
	b9 = 0
	ad = b9
	aK = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n+32+aK<<2)))
	N = n + 176
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+148))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	m.StepsLeft = b - 1
	m.T0[et].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	m.T0[ev].(func(*base.Module, int32, int32))(m, N, 6)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	m.StepsLeft = b - 1
	m.T0[ez].(func(*base.Module, int32, int32))(m, N, ad+ca)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cb)+152))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, N, n, 32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eF = Fn17045(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto S
	}
	if v != 0 {
		goto T
	}
U:
	cd = 1
	ce = aK + cd
	if ce != aD {
		ad = int32(int64(ad) + int64(int32(1)<<(uint(v)%32)))
		aK = ce
		goto Q
	}
	I = cd
c:
	m.StepsLeft = b - 1
	Fn17010(m, n, 32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.G0 = n + 208
	if I == 0 {
		q = t
		goto b
	}
	aQ = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == aQ {
		goto V
	}
	aR = cf
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eM&1 != 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = aR + eP
o:
	ci = aS
Y:
	cj = ci - aB
	if cj < 0 {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = aB
	ck = d + 1088
	m.StepsLeft = b - 1
	eQ = Fn20455(m, f, u, L, p, s, ck)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		q = t
		goto b
	}
	eS = m.G0
	h = eS - 80
	m.G0 = h
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+148))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, h+48)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if cn != 0 {
		goto Z
	}
aa:
	if aU == 0 {
		goto ab
	}
	co = -1
	O = bT
	af = k
	W = dy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 48
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32))(m, j, af)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int64))(m, j, W)
	a = m.M
	b = m.StepsLeft
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp == aW {
		goto ad
	}
	aX = cp
ae:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eY&1 != 0 {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX + e1
p:
	aZ = aY
ag:
	cs = 16
	ct = h + cs
	cu = 0
	e2 = m.G0
	P = e2 - 48
	m.G0 = P
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cz = P + cs
	ag = *(*int32)(unsafe.Add(a, uint32(cv)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[e3].(func(*base.Module, int32, int32))(m, cz, j)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32, int32))(m, j, O)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = m.G0
	e = e9 - 144
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	w = Q << 1
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+148))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	cB = 0
	if Q == cB {
		am = cB
		goto h
	}
	cC = Q & 3
	cD = e - -64
	if 4 <= uint32(Q) {
		goto ah
	}
	cP = cD
	cQ = ct
ai:
	aj = cP
	cR = cC
	a1 = cQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fl = cS & 15
	*(*uint8)(unsafe.Add(a, uint32(aj+a2))) = uint8(fl)
	fm = int32(uint32(cS) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fm)
	cT = cR - a2
	if cT != 0 {
		aj = aj + 2
		cR = cT
		a1 = a1 + a2
		goto aj
	}
ak:
	ak = 0
	if w == ak {
		am = ak
		goto h
	}
	a3 = 0
	if 4 <= uint32(w) {
		goto al
	}
	cV = ak
	cW = a3
am:
	cX = cV
	a7 = a3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + cW + a7))))
	cY = cX + fr
	cZ = a7 + 1
	if cZ != 2 {
		cX = cY
		a7 = cZ
		goto an
	}
	am = cY
h:
	a8 = e - -64 + w
	a9 = 15
	ba = w*a9 - am
	fs = ba & a9
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(fs)
	ft = int32(uint32(ba&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(ft)
	fu = int32(uint32(ba)>>8) & a9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int32))(m, e, 5)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	R = cu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, e, R)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = 32
	m.StepsLeft = b - 1
	fC = m.T0[fc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, e, e+c0, c0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, j, R)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c1 = 0
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + R))))
	m.StepsLeft = b - 1
	fG = Fn18856(m, f, e+32, c1, fF, p, j, c)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		bb = c1
		goto q
	}
	c2 = 1
	c3 = R + c2
	if w+3 != c3 {
		R = c3
		goto ao
	}
	bb = c2
q:
	c4 = 32
	m.StepsLeft = b - 1
	Fn17010(m, e+c4, c4)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, e - -64, 67)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.G0 = e + 144
	if bb == 0 {
		S = cu
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32, int32))(m, j, cz)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cx == 0 {
		goto aq
	}
	bc = O
	bd = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fM = Fn17033(m, c, cy, P+12)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	fP = Fn18857(m, f, g, bc^1, bd, p, j, fO, cy)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto at
	}
	be = 1
	c5 = bd + be
	if cx != c5 {
		bc = int32(uint32(bc) >> (uint(be) % 32))
		bd = c5
		goto ar
	}
	S = be
e:
	m.G0 = P + 48
	if S == 0 {
		goto au
	}
	if uint32(af) < uint32(aU-1) {
		goto av
	}
	dc = O
	dz = W
aw:
	dd = 1
	de = af + dd
	if aU != de {
		O = dc
		af = de
		W = dz
		goto ac
	}
	U = dd
f:
	m.StepsLeft = b - 1
	Fn17010(m, h+16, 32)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = h + 80
	q = base.B2i32(U == 0)
b:
	m.StepsLeft = b - 1
	fY = Fn17042(m, d+1132)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, d+1168, 49)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, d+1088, 32)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if q != 0 {
		goto ax
	}
	df = fY
ay:
	if df != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn17010(m, l1, K)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	y = 0
	r = d
	z = l
	A = i
d:
	if l4 == C {
		V = y
		an = r
		B = z
		ao = A
		goto i
	}
	if r+16 != C {
		goto az
	}
	m.StepsLeft = b - 1
	Fn17010(m, r+16, 1024)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
i:
	m.G0 = an + 1232
	if B != ao {
		bh = V
		bi = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn17010(m, B, 32)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bh = V
	bi = B
j:
	m.G0 = bi + 32
	m.StepsLeft = b
	return bh
s:
	i = l0 + 268
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	C = d + 16
	X = k
	goto v
u:
	V = 0
	an = d
	B = l
	ao = i
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	y = 1
	r = d
	z = l
	A = i
	goto d
w:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, bn, 8636193)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn16181(m, 57, 179, 8419874, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	y = bn
	r = d
	z = l
	A = i
	goto d
x:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bo = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, bo, 8636193)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 128, bp, bp)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = bo
	r = d
	z = l
	A = i
	goto d
y:
	q = 1
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs == 0 {
		ar = ap
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		ar = ap
		goto l
	}
	aq = bt
	goto A
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = aq + d4 - d5
	goto C
D:
	bv = i
	goto E
F:
	bA = E & 3
	if 32 <= uint32(by) {
		goto aA
	}
	bF = au
	dk = dg
aB:
	bG = bA
	av = bF
	dl = dk
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	dm = ga | dl<<8
	bH = 1
	bI = bG - bH
	if bI != 0 {
		bG = bI
		av = av + bH
		dl = dm
		goto aC
	}
	dn = dm
aD:
	do = dn & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(aa-bx - -64))%64))
	goto G
aA:
	bB = E & 536870908
	G = au
	dh = dg
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	di = 16
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	dj = 8
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	bj = f6 | ((f7|(dh<<(uint(di)%64)|f8<<(uint(dj)%64)))<<(uint(di)%64) | f9<<(uint(dj)%64))
	bC = 4
	bD = G + bC
	bE = bB - bC
	if bE != 0 {
		bB = bE
		G = bD
		dh = bj
		goto aE
	}
	if bA == 0 {
		dn = bj
		goto aD
	}
	bF = bD
	dk = bj
	goto aB
H:
	dp = -1
	bJ = F & 3
	dq = 0
	if 32 <= uint32(bz) {
		goto aF
	}
	bO = ab
	du = dq
aG:
	bP = bJ
	aw = bO
	dv = du
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dw = gf | dv<<8
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		aw = aw + bQ
		dv = dw
		goto aH
	}
	dx = dw
aI:
	bS = base.I32_wrap_i64(dx & (dp<<(uint(base.I64_extend_i32_u(aa))%64) ^ dp))
	goto I
aF:
	bK = F & 536870908
	H = ab
	dr = dq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	ds = 16
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(H))))
	dt = 8
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	bk = gb | ((gc|(dr<<(uint(ds)%64)|gd<<(uint(dt)%64)))<<(uint(ds)%64) | ge<<(uint(dt)%64))
	bL = 4
	bM = H + bL
	bN = bK - bL
	if bN != 0 {
		bK = bN
		H = bM
		dr = bk
		goto aJ
	}
	if bJ == 0 {
		dx = bk
		goto aI
	}
	bO = bM
	du = bk
	goto aG
J:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		aA = ay
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		aA = ay
		goto n
	}
	az = bW
	goto K
L:
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = az + en - eo
	goto M
O:
	aH = aE
	b0 = aF
	b1 = ac
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = aH + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b3 = 8
	b4 = es | b0<<(uint(b3)%32)
	aI = b1 + b3
	if uint32(aI) < uint32(v) {
		aH = b2
		b0 = b4
		b1 = aI
		goto aK
	}
	b5 = b2
	aJ = b4
	b6 = aI
	goto P
R:
	I = 0
	goto c
S:
	I = 0
	goto c
T:
	aL = 0
	aM = aL
	aN = ad
	aO = ca
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eH = Fn20454(m, f, g, p, s, aO^1+aN, aM, n)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		I = aL
		goto c
	}
	m.StepsLeft = b - 1
	eJ = Fn17045(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		I = aL
		goto c
	}
	aP = 1
	cc = aM + aP
	if v != cc {
		aM = cc
		aN = int32(uint32(aN) >> (uint(aP) % 32))
		aO = int32(uint32(aO) >> (uint(aP) % 32))
		goto aL
	}
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg == 0 {
		aS = aQ
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		aS = aQ
		goto o
	}
	aR = ch
	goto W
X:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = aR + eN - eO
	goto Y
Z:
	base.MemoryCopy(m, h+16, ck, cn)
	goto aa
ab:
	U = 1
	goto f
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		aY = aW
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		aY = aW
		goto p
	}
	aX = cr
	goto ae
af:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = aX + eZ - e0
	goto ag
ah:
	o = cD
	J = ct
	cE = Q & -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = 15
	fd = cG & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cF))) = uint8(fd)
	x = 4
	fe = int32(uint32(cG) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fe)
	cH = 3
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J+cF))))
	ff = cI & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cH))) = uint8(ff)
	cJ = 2
	fg = int32(uint32(cI) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+cJ))) = uint8(fg)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(J+cJ))))
	fh = cK & ai
	*(*uint8)(unsafe.Add(a, uint32(o+5))) = uint8(fh)
	fi = int32(uint32(cK) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+x))) = uint8(fi)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(J+cH))))
	fj = cL & ai
	*(*uint8)(unsafe.Add(a, uint32(o+7))) = uint8(fj)
	fk = int32(uint32(cL) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+6))) = uint8(fk)
	cM = J + x
	cN = o + 8
	cO = cE - x
	if cO != 0 {
		o = cN
		J = cM
		cE = cO
		goto aM
	}
	if cC == 0 {
		goto ak
	}
	cP = cN
	cQ = cM
	goto ai
al:
	cU = ak
	a4 = a3
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e - -64 + a4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	a5 = cU + fn + fo + fp + fq
	a6 = a4 + 4
	if w&-4 != a6 {
		cU = a5
		a4 = a6
		goto aN
	}
	if w&2 == 0 {
		am = a5
		goto h
	}
	cV = a5
	cW = a6
	goto am
ap:
	bb = 0
	goto q
aq:
	S = 1
	goto e
as:
	S = 0
	goto e
at:
	S = 0
	goto e
au:
	U = 0
	goto f
av:
	T = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 == T {
		goto aO
	}
	bf = c6
aP:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fR&1 != 0 {
		goto aQ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = bf + fU
r:
	c9 = bg
aR:
	da = c9 - aZ
	if da < 0 {
		U = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	db = h + 16
	m.StepsLeft = b - 1
	fV = Fn18858(m, f, O, h+8, db, p, h+48, db)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		U = T
		goto f
	}
	dc = base.I32_wrap_i64(W) & int32(int64(co<<(uint(cm)%32))^int64(co))
	dz = int64(uint64(W) >> (uint(base.I64_extend_i32_u(cm)) % 64))
	goto aw
aO:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7 == 0 {
		bg = T
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		bg = T
		goto r
	}
	bf = c8
	goto aP
aQ:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = bf + fS - fT
	goto aR
ax:
	df = 0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn17009(m, C, X, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
	goto i
}
func Fn20957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.T0[ex].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, b+708, d, l1, l0, aw, int32(uint32(l3)>>16)&15, 13638, 13639)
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
	eM = Fn20960(m, eL+1204, e, b+12, b+28)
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
	Fn20959(m, d, b+12, Q)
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
func Fn21719(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s9 = Fn21676(m, i, v, e, f, c)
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
	tv = Fn21676(m, k, o, e, n, c)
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
	tG = Fn21676(m, k, g, e, d, c)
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
	tR = Fn21676(m, d, g, s, f, c)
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
	ul = Fn21676(m, i, g, s, j, c)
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
	uL = Fn21676(m, i, p, e, l2, r)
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
	uS = Fn21676(m, k, g, s, f, r)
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
	sT = Fn21676(m, D, o, e, q, c)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sV = Fn21676(m, H, w, e, t, c)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sX = Fn21676(m, q, v, e, t, c)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sZ = Fn21676(m, t, p, e, l2, c)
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
	sL = Fn21676(m, D, q, c, o, e)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sN = Fn21676(m, H, t, c, w, e)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sP = Fn21676(m, q, t, c, v, e)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sR = Fn21676(m, t, l2, c, p, e)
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
	s7 = Fn21676(m, i, f, c, v, e)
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
	tt = Fn21676(m, k, n, c, o, e)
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
	tE = Fn21676(m, k, d, c, g, e)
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
	t0 = Fn21676(m, d, g, e, f, r)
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
	tP = Fn21676(m, d, f, c, g, s)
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
	tY = Fn21676(m, d, f, r, g, e)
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
	uj = Fn21676(m, i, j, c, g, s)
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
	uJ = Fn21676(m, i, l2, r, p, e)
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
	uQ = Fn21676(m, k, f, r, g, s)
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
func Fn22248(m *base.Module, l0 int32) int32 {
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
	Fn23294(m, c, q)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fA = Fn23290(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fX = Fn23293(m, c)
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
	Fn23294(m, c, q)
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
	a6 = Fn23290(m, c)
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
	Fn23294(m, c, q)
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
	a8 = Fn23290(m, c)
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
	Fn23294(m, c, q)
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
	ba = Fn23290(m, c)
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
	Fn23294(m, c, q)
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
	bc = Fn23290(m, c)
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
	Fn23294(m, c, q)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d5 = Fn23290(m, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn23293(m, c)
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
	d2 = Fn23290(m, c)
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
	ez = Fn23290(m, c)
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
	e2 = Fn23290(m, c)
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
	fv = Fn23290(m, c)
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
func Fn22565(m *base.Module, l0 int32, l1 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var y, bo, j, P, z, b, E, v, al, bp, bq, br, bs, bt, bu, bv int32
	var Q, R, S, F, o, n, u, q, k, r, bw, e, s, bx, by, bz int32
	var bA, am, bB, an, ao, ap, T, bC, U, aq, x, bD, l, p, ar, bE int32
	var as, bF, at, bG, bH, bI, au, bJ, av, bK, bL, bM, bN, aw, ax, ay int32
	var az, w, aA, aB, V, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, W int32
	var bO, aM, aN, bP, bQ, X, aO, aP, f, d, g, i, aQ, bR, aR, bS int32
	var bT, Y, Z, bU, aS, aT, bV, aU, G, bW, aV, aa, aW, aX, bX, bY int32
	var bZ, b0, ab, aY, aZ, a0, A, b1, B, ac, a1, b2, c, b3, ad, a2 int32
	var a3, a4, a5, b4, a6, C, a7, ae, a8, af, t, a9, ag, ah, H, ba int32
	var I, D, bb, b5, bc, b6, b7, bd, b8, J, b9, be, ca, cb, bf, cc int32
	var cd, ce, cf, cg, bg, ch, bh, ci, ai, K, aj, bi, bj, bk, ak, cj int32
	var ck, cl, cm, bl, cn, bm, co, cp, cq, cr, bn, cs, ct, cu, cv, L int32
	var N, O int32
	y = 0
	bo = m.G0
	j = bo - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(z)+8))
	E = b + 48
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp == y {
		goto s
	}
	Q = y
	R = y
	S = 1
l:
	F = S
	o = P
	n = al
	u = Q
	q = R
	k = z
h:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	switch F {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	az = 93
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aA = w - 33
	if base.B2i32(uint32(az) < uint32((u+223)&254))|base.B2i32(uint32(az) < uint32(aA&255)) == 0 {
		goto v
	}
	X = 65535
	if uint32(aA&255) < 94 {
		goto w
	}
	aO = 0
	if base.B2i32(int32(1)<<(uint(w)%32)&134266880 == aO)|base.B2i32(31 < uint32(w)) == aO {
		goto x
	}
	aP = o + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aP
	f = u<<8 | w + 65536
	d = X
	g = aP
	i = q
a:
	if uint32(d) <= 65533 {
		goto y
	}
	if 65536 <= uint32(d) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 256 <= uint32(f) {
		goto A
	}
	aY = 1
	aZ = f
B:
	*(*uint8)(unsafe.Add(a, uint32(ab)+37)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(ab)+36)) = uint8(aY)
	if d == 65534 {
		goto C
	}
	a0 = 12
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	A = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
E:
	m.G0 = j + 16
	m.StepsLeft = h
	return
F:
	Q = bv
	R = bu
	S = 2
	goto l
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+36)))
	if base.B2i32(bq != 1)|base.B2i32(uint32(v) <= uint32(P)) != 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if !(uint32(br) <= uint32(al)) {
		bs = 0
		*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(bs)
		bt = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(E+bt))))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(z)+37)))
		goto F
	}
G:
	Q = y
	R = y
	S = 0
	goto l
f:
	F = 0
	o = L
	n = N
	q = O
	goto h
u:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	B = j + 8
	ac = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(v) <= uint32(a1) {
		goto d
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ad = a1
	a2 = b3
H:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	b4 = a5 + a3
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(a5+(k+37)))) = uint8(a4)
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(a4)+uint32(_consts[75]))))
	if a6 == 0 {
		I = ac
		goto i
	}
	C = a2<<5 + a6
	a7 = 0
	ae = 74
	a8 = a7
	af = a7
I:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	t = (ae + af) >> 1
	if a8 == t {
		I = ac
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[76])))
	if a9 <= C {
		goto J
	}
	ag = t
	ah = af
K:
	if ah != ag {
		ae = ag
		a8 = t
		af = ah
		goto I
	}
	I = ac
i:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
L:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	if ai < 2 {
		goto d
	}
	K = base.I32_extend8_s(ai - b2)
	aj = base.I32_extend8_s(ai - 1)
	if aj <= K {
		goto M
	}
	bi = K - aj
	*(*uint8)(unsafe.Add(a, uint32(k)+254)) = uint8(bi)
	bj = 0
	bk = bj - base.I32_extend8_s(bi)
	if bk == bj {
		ak = K
		goto m
	}
	base.MemoryCopy(m, k+222, k+38, bk)
	ak = K
m:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ck - ak
d:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cl != 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn == 0 {
		goto O
	}
	bm = bl
P:
	if 0 < bm {
		goto j
	}
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cp == 0 {
		goto R
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = cr
	N = n
	O = q
	goto f
t:
	if uint32(v) <= uint32(o) {
		A = o
		goto e
	}
	r = o
T:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(bw) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	A = r
	goto e
V:
	A = v
	goto e
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ax)
	ay = r + 1
	if ay != v {
		r = ay
		goto T
	}
	goto V
U:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = base.I32_extend8_s(e)
	switch e - 10 {
	case 0, 3:
		goto W
	default:
	case 4:
		goto X
	case 5:
		goto Y
	case 17:
		goto Z
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bC)
	U = r + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(E+aq))))
	if 62 < uint32((s+95)&255) {
		l = x
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 4 {
		l = x
		goto k
	}
	if x&252 != 4 {
		goto aa
	}
	l = x
k:
	p = r + 1
	switch l {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
	case 8:
		goto af
	}
	if uint32(p) < uint32(v) {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bK)+37)) = uint8(s)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+36)) = uint8(bM)
	A = p
	goto e
ah:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bN)
	aw = r + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	f = 15
	d = 65535
	g = aw
	i = q
	goto a
af:
	if 63 <= uint32((s-33)&255) {
		goto ai
	}
	av = e + 65344
aj:
	f = e
	d = av
	g = p
	i = l
	goto a
ae:
	if s < 0 {
		f = e
		d = 65535
		g = p
		i = l
		goto a
	}
	if uint32(s) < 92 {
		goto ak
	}
	if e != 126 {
		goto al
	}
	f = e
	d = 8254
	g = p
	i = l
	goto a
ad:
	if 0 <= s {
		goto am
	}
	au = 65535
an:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bJ)
	f = e
	d = au
	g = p
	i = l
	goto a
ac:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bF)
	if s < 0 {
		goto ao
	}
	at = e | 128
ap:
	f = e
	d = at
	g = p
	i = l
	goto a
ab:
	if s < 0 {
		goto aq
	}
	as = e
ar:
	f = e
	d = as
	g = p
	i = l
	goto a
aa:
	ar = e + 65216
	if aq < 2 {
		goto as
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bE)
	f = e
	d = ar
	g = U
	i = x
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch an {
	case 0, 3:
		ap = an
		goto at
	default:
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ao)
	ap = ao
at:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(T)
	l = ap
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = 1
	o = r
	k = bB
	goto h
X:
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == 3 {
		goto au
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bA)
	am = r + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	f = 14
	d = 65535
	g = am
	i = q
	goto a
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bx != 3 {
		goto ah
	}
	ax = 0
	goto n
au:
	bz = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(bz)
	ax = 1
	goto n
as:
	f = e
	d = ar
	g = U
	i = x
	goto a
aq:
	as = 65535
	goto ar
ao:
	at = 65535
	goto ap
am:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+36))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+(s|128)&255<<2))))
	au = bI
	goto an
ak:
	f = e
	d = e
	g = p
	i = l
	goto a
al:
	if e == 92 {
		f = e
		d = 165
		g = p
		i = l
		goto a
	}
	f = e
	d = e
	g = p
	i = l
	goto a
ai:
	av = 65535
	goto aj
ag:
	F = 2
	o = p
	u = e
	q = l
	goto h
v:
	aB = o + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	V = u<<8 | w
	switch q - 4 {
	case 0:
		goto av
	default:
		W = V
	case 3:
		goto aw
	}
ax:
	bO = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(bO)
	aM = W
ay:
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aM)
	aN = 2
	bP = *(*int32)(unsafe.Add(a, uint32(b+base.I32_extend8_s(q)<<(uint(aN)%32))))
	m.StepsLeft = h - 1
	bQ = Fn22708(m, bP, j+14, aN)
	a = m.M
	h = m.StepsLeft
	f = V
	d = bQ
	g = aB
	i = q
	goto a
aw:
	W = V + 32896
	goto ax
av:
	aC = 1
	aD = u & aC
	aE = aD + u
	aF = aE & 255
	aG = int32(uint32(aF) >> (uint(aC) % 32))
	aH = 0
	if aH <= base.I32_extend8_s(aE) {
		goto az
	}
	aI = aH
aA:
	if uint32(aF) < 96 {
		goto aB
	}
	aJ = aI
aC:
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aJ)
	if uint32(w) < 96 {
		goto aD
	}
	aK = 32
aE:
	if aD != 0 {
		goto aF
	}
	aL = 126
aG:
	aM = w + aL
	goto ay
az:
	aI = aG - 80
	goto aA
aB:
	aJ = aG + 112
	goto aC
aD:
	aK = 31
	goto aE
aF:
	aL = aK
	goto aG
w:
	f = u
	d = X
	g = o
	i = q
	goto a
x:
	f = u
	d = X
	g = o
	i = q
	goto a
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ != 0 {
		goto aH
	}
aI:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(d)
	L = g
	N = n + 2
	O = i
	goto f
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 256 {
		goto aJ
	}
	aR = -2
aK:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ+(n-bR)<<1))) = aR + g - bS
	goto aI
aJ:
	aR = -1
	goto aK
z:
	bT = int32(uint32(d+67043328)>>10) - 10240
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bT)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == 0 {
		goto aL
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 256 {
		goto aM
	}
	aT = -2
aN:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = aT + g - bV
	*(*int32)(unsafe.Add(a, uint32(Y+(n-aS)<<1))) = aU
	G = n + 2
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) < uint32(bW) {
		goto aO
	}
	aV = G
aP:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aa)+65)))
	aX = 1
	bX = aW + aX
	*(*uint8)(unsafe.Add(a, uint32(aa)+65)) = uint8(bX)
	bY = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aa+aW<<(uint(aX)%32)+116))) = uint16(bY)
	L = g
	N = aV
	O = i
	goto f
o:
	L = g
	N = n + 4
	O = i
	goto f
aO:
	b0 = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(Y+(G-aS)<<1))) = aU
	goto o
aQ:
	bZ = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bZ)
	goto o
aL:
	Z = n + 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Z) < uint32(bU) {
		goto aQ
	}
	aV = Z
	goto aP
aM:
	aT = -1
	goto aN
A:
	*(*uint8)(unsafe.Add(a, uint32(ab)+38)) = uint8(f)
	aY = 2
	aZ = int32(uint32(f) >> 8)
	goto B
C:
	a0 = 10
	goto D
p:
	switch int32(-1) {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))))
	bb = base.I32_extend8_s(D)
	switch D - 1 {
	case 0, 1:
		goto aT
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto aU
	case 15:
		goto aV
	default:
	}
	if D == 255 {
		goto c
	}
aU:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<(uint(bg)%32))+uint32(_consts[78]))))
	if int32(uint32(ch)>>(uint(bb)%32))&bg == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh <= 0 {
		goto aW
	}
	switch bh - 18 {
	case 0:
		goto L
	case 1:
		goto q
	default:
		goto d
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto p
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	if H == 0 {
		goto d
	}
	if H == 255 {
		goto g
	}
	goto p
aZ:
	I = C
	goto i
a0:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[79]))))
	if uint32(H-1) < 2 {
		goto aX
	}
	if H != 255 {
		goto a1
	}
	goto aZ
J:
	if C <= a9 {
		goto a0
	}
	ag = ae
	ah = t
	goto K
a1:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(v) <= uint32(ba) {
		goto aY
	}
	ad = ba
	a2 = C
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(k)+256)) = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto q
aR:
	if t != 48 {
		goto c
	}
	goto b
aS:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[80]))))
	switch J - 1 {
	case 0, 32:
		goto r
	case 1:
		goto a2
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto a3
	case 15:
		goto a4
	case 16:
		goto a5
	case 33:
		goto a6
	default:
	}
	if J == 255 {
		goto c
	}
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cf == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(J)
	goto b
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bd = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<(uint(bd)%32))+uint32(_consts[78]))))
	if int32(uint32(b8)>>(uint(bb)%32))&bd == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(D)
	goto b
aV:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if b5 == 0 {
		goto g
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if bc <= 1 {
		goto a7
	}
a8:
	b6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(b6)
	goto b
a7:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(bc)
	goto a8
a6:
	ce = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(ce)
	goto b
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(J)
	goto b
a2:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cd == 0 {
		goto c
	}
	goto r
a5:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if cb == 0 {
		goto g
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if bf <= 1 {
		goto a9
	}
ba:
	cc = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(cc)
	goto b
a4:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if b9 == 0 {
		goto g
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if be <= 1 {
		goto bb
	}
bc:
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ca)
	goto b
bb:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(be)
	goto bc
a9:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(bf)
	goto ba
aW:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(ci)
	goto d
M:
	ak = aj
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cv)
	goto E
bd:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bn)+256)) = 2
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = b1 + (cs - o)
	*(*uint8)(unsafe.Add(a, uint32(bn)+36)) = uint8(ct)
	goto j
O:
	if 0 < bl {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if co != 0 {
		goto bd
	}
	goto Q
N:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = cm
	goto P
R:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cq)
	goto S
}
func Fn22567(m *base.Module, l0 int32, l1 int32) {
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
	bN = int32(*(*int8)(unsafe.Add(a, uint32(dN)+uint32(_consts[81]))))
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
	en = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<(uint(ch)%32))+uint32(_consts[78]))))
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
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(cs)%32))+uint32(_consts[82]))))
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
	eE = Fn22601(m, cF, d, P, P, P, P, aC+12, base.I32_extend8_s(f), 1)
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
	eR = Fn22601(m, c1, d, R, R, R, R, aG+12, base.I32_extend8_s(f), 1)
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
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2)) = uint8(e1)
	e2 = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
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
	base.MemoryCopy(m, dK, dN*6+25651104, bN)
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
func Fn24053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, au, n, bu, dr, o, ds, X, av, dt, H, du, bv, dv, dw, dx int32
	var dy, dz, I, dA, dB, dC, dD, dE, dF, Y, dG, bw, dH, dI, dJ, dK int32
	var dL, dM, dN, bx, dO, J, dP, D, dQ, aw, ax, dR, dS, dT, dU, dV int32
	var by, dW, bz, dX, E, dY, c, dZ, bA, d0, Z, d1, d2, d3, aa, d4 int32
	var ab, ay, bB, bC, az, bD, bE, aA, bF, bG, aB, bH, bI, aC, bJ, aD int32
	var aE, bK, bL, aF, bM, bN, v, y, w, K, d5, aG, ac, ad, aH, bO int32
	var aI, bP, bQ, aJ, ae, aK, af, bR, bS, bT, aL, aM, ag, bU, aN, bV int32
	var bW, aO, x, z, d6, d7, d8, d9, A, aP, bX, aQ, aR, aS, ah, bY int32
	var aT, aU, ea, bZ, b0, aV, b1, b2, aW, b3, b4, b5, aX, b6, B, F int32
	var ai, b7, b8, b9, aY, ca, cb, aZ, aj, cc, a0, ak, al, a1, cd, ce int32
	var cf, cg, eb, ec, ed, e, ch, ci, f, ee, ef, eg, eh, ei, ej, s int32
	var ek, a2, el, a3, em, en, d, C, eo, ep, eq, g, er, a4, es, am int32
	var cj, ck, et, cl, eu, cm, ev, cn, a5, ew, a6, co, ex, cp, ey, ez int32
	var cq, eA, L, cr, eB, cs, eC, ct, a7, eD, a8, cu, eE, cv, eF, eG int32
	var cw, eH, N, p, eI, a9, eJ, an, cx, cy, eK, i, eL, ba, eM, bb int32
	var eN, eO, cz, cA, eP, eQ, cB, cC, eR, eS, eT, eU, eV, j, eW, bc int32
	var eX, ao, cD, cE, eY, cF, eZ, cG, cH, e0, cI, bd, e1, be, cJ, e2 int32
	var cK, e3, e4, cL, e5, O, ap, e6, cM, cN, e7, cO, bf, e8, P, cP int32
	var e9, cQ, fa, fb, cR, fc, aq, Q, cS, q, fd, bg, fe, ar, cT, cU int32
	var ff, k, fg, bh, fh, bi, fi, fj, cV, cW, fk, fl, cX, cY, fm, fn int32
	var fo, cZ, fp, fq, fr, fs, ft, fu, fv, fw, h, fx, bj, fy, as, c0 int32
	var c1, fz, c2, fA, c3, fB, c4, bk, fC, bl, c5, fD, c6, fE, fF, c7 int32
	var fG, R, c8, fH, c9, fI, da, bm, fJ, bn, db, fK, dc, fL, fM, dd int32
	var fN, S, fO, fP, r, fQ, bo, fR, at, de, df, fS, l, fT, bp, fU int32
	var bq, fV, fW, dg, dh, fX, fY, di, dj, fZ, f0, f1, f2, f3, t, f4 int32
	var br, f5, bs, f6, G, f7, f8, f9, ga, gb, T, gc, gd, ge, gf, gg int32
	var gh, gi, gj, U, dk, gk, dl, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var dm, gv, gw, gx, gy, gz, gA, dn, gB, do, V, gC, gD, gE, dp, gF int32
	var W, gG int32
	var dq, bt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dD, dM, eS, eU, fn, fp, fr, fO, f0, f2, gc, ge, gg, gi, gr
	_ = gC
	u = 0
	switch l1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
v:
	m.StepsLeft = b
	return 0
l:
	n = *(*int32)(unsafe.Add(a, uint32(au+l2<<2)))
	bu = 0
	dr = m.G0
	o = dr - 144
	m.G0 = o
	ds = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ds <= bu {
		goto G
	}
	dp = bu
H:
	m.G0 = o + 144
	gF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < gF {
		goto v
	}
	m.StepsLeft = b - 1
	W = Fn21879(m, 12)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if W != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto v
F:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 57572384
	goto l
E:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 57572372
	goto l
D:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 57572360
	goto l
G:
	X = o + 80
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	dt = Fn26283(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dt
K:
	dq = *(*int64)(unsafe.Add(a, uint32(X)))
	H = o + 88
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(H))) = o + 97
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(o)+140)) = bv
	dv = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(bv)
	m.StepsLeft = b - 1
	dw = Fn21875(m, H, base.I32_wrap_i64(dq), base.I32_wrap_i64(int64(uint64(dq)>>32)), l3)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn21874(m, H, 58, l3)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	I = o + 72
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	if n == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	dA = Fn26283(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dA
M:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	dD = Fn21875(m, dy, dB, dC, l3)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Y = Fn23010(m, o+8, dF, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bw = 75678828
	dH = *(*int32)(unsafe.Add(a, _consts[85]))
	if dH != 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, _consts[85]))
	if dI != 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if dJ == 0 {
		goto N
	}
O:
	dL = *(*int32)(unsafe.Add(a, _consts[85]))
	if dL != 0 {
		goto m
	}
	dM = 75676948
	dN = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bw
	*(*int32)(unsafe.Add(a, _consts[88])) = dN
	*(*int32)(unsafe.Add(a, _consts[85])) = bw
m:
	bx = *(*int32)(unsafe.Add(a, _consts[89]))
	if bx != 0 {
		goto P
	}
	dO = m.G0
	J = dO - 16
	m.G0 = J
	dP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dP {
		goto w
	}
	m.StepsLeft = b - 1
	D = Fn21879(m, 56)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if D != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
w:
	m.G0 = J + 16
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, _consts[89]))
	by = dV
S:
	dW = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	bz = Fn22783(m, dW, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bz != 0 {
		V = bz
		goto e
	}
	E = 0
	dY = m.G0
	c = dY - 320
	m.G0 = c
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bA = Fn23152(m, E, dZ, l3)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn23154(m, bA, 8581224, bA, l3)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d2 {
		goto T
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = bt
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 57571788
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = bt
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = bt
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+316)) = uint8(d4)
	ab = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	ay = 24
	if (c^n)&3 != 0 {
		goto U
	}
	if n&3 == 0 {
		goto V
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
	if bB == 0 {
		goto W
	}
	bC = 1
	az = c + bC
	bD = 23
	bE = 0
	aA = n + bC
	if base.B2i32(aA&3 == bE)|0 == bE {
		goto X
	}
	v = bD
	y = aA
	w = az
	K = 1
f:
	if K == 0 {
		aO = w
		goto x
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if d5 == 0 {
		goto Y
	}
	if uint32(v) < 4 {
		ae = v
		aK = y
		af = w
		goto y
	}
	aG = v
	ac = y
	ad = w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	bO = -2139062144
	if (16843008-aH|aH)&bO != bO {
		bR = aG
		bS = ac
		bT = ad
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	aI = 4
	bP = ad + aI
	bQ = ac + aI
	aJ = aG - aI
	if 3 < uint32(aJ) {
		aG = aJ
		ac = bQ
		ad = bP
		goto Z
	}
	ae = aJ
	aK = bQ
	af = bP
y:
	if ae == 0 {
		aO = af
		goto x
	}
	bR = ae
	bS = aK
	bT = af
aa:
	aL = bR
	aM = bS
	ag = bT
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bU)
	if bU == 0 {
		goto ac
	}
	aN = 1
	bV = ag + aN
	bW = aL - aN
	if bW != 0 {
		aL = bW
		aM = aM + aN
		ag = bV
		goto ab
	}
	aO = bV
x:
	x = 0
	z = aO
c:
	if x != 0 {
		goto ad
	}
ae:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d6)
	m.StepsLeft = b - 1
	Fn23158(m, Z, c, c+32, l3)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d8 {
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	if d9 == 0 {
		goto g
	}
	A = c + 292
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aP == 0)|base.B2i32(aP != bX) != 0 {
		aT = aP
		aU = bX
		goto z
	}
	aQ = c + 1
	aR = c + 293
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ah == 0 {
		aT = ah
		aU = aS
		goto z
	}
	bY = 1
	if ah == aS {
		aQ = aQ + bY
		aR = aR + bY
		goto ag
	}
	aT = ah
	aU = aS
z:
	if aT-aU == 0 {
		goto g
	}
	if (A^c)&3 != 0 {
		goto ah
	}
	if A&3 == 0 {
		B = A
		F = c
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bZ)
	if bZ == 0 {
		goto d
	}
	b0 = c + 1
	aV = c + 293
	if aV&3 == 0 {
		goto ai
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(b1)
	if b1 == 0 {
		goto d
	}
	b2 = c + 2
	aW = c + 294
	if aW&3 == 0 {
		goto aj
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if b3 == 0 {
		goto d
	}
	b4 = 3
	b5 = c + b4
	aX = c + 295
	if aX&b4 == 0 {
		goto ak
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(b6)
	if b6 == 0 {
		goto d
	}
	B = c + 296
	F = c + 4
h:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	b7 = -2139062144
	if (16843008-ai|ai)&b7 != b7 {
		a0 = B
		ak = ai
		al = F
		goto A
	}
	b8 = B
	b9 = ai
	aY = F
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b9
	ca = 4
	cb = aY + ca
	aZ = b8 + ca
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cc = -2139062144
	if (16843008-aj|aj)&cc == cc {
		b8 = aZ
		b9 = aj
		aY = cb
		goto al
	}
	a0 = aZ
	ak = aj
	al = cb
A:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto d
	}
	a1 = a0 + 1
	cd = al
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1
	cf = cd + ce
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	if cg != 0 {
		a1 = a1 + ce
		cd = cf
		goto am
	}
d:
	m.StepsLeft = b - 1
	Fn23158(m, Z, c, c+32, l3)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ec {
		goto g
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	if ed != 0 {
		goto af
	}
g:
	e = c + 228
	ch = c + 164
	ci = c + 100
	f = c + 36
	m.StepsLeft = b - 1
	Fn23135(m, Z)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ef {
		T = E
		goto i
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if uint32(eg) < 32 {
		goto n
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	if uint32(eh) < 32 {
		goto n
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c)+168)))
	if uint32(ei) < 32 {
		goto n
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c)+232)))
	if 31 < uint32(ej) {
		goto an
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	T = E
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 57571788
	m.StepsLeft = b - 1
	gc = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn23018(m, ch)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn23018(m, ci)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	U = T
ao:
	m.G0 = c + 320
	dk = 0
	gk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dk < gk {
		V = dk
		goto e
	}
	dl = 75678828
	gl = *(*int32)(unsafe.Add(a, _consts[85]))
	if gl != 0 {
		goto o
	}
	gm = *(*int32)(unsafe.Add(a, _consts[85]))
	if gm != 0 {
		goto o
	}
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if gn == 0 {
		goto ap
	}
aq:
	gq = *(*int32)(unsafe.Add(a, _consts[85]))
	if gq != 0 {
		goto o
	}
	gr = 75676948
	gs = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dl
	*(*int32)(unsafe.Add(a, _consts[88])) = gs
	*(*int32)(unsafe.Add(a, _consts[85])) = dl
o:
	gt = *(*int32)(unsafe.Add(a, _consts[89]))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.StepsLeft = b - 1
	dm = Fn22783(m, gu, Y)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if dm != 0 {
		goto ar
	}
	gz = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	Fn22326(m, gz, Y, U, l3)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dn = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gB <= dn {
		goto as
	}
	do = dn
at:
	V = do
e:
	m.StepsLeft = b - 1
	gC = Fn23018(m, Y)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, o+88)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dp = V
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 0
	goto K
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	goto M
N:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	dK = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(dK)
	goto O
R:
	V = 0
	goto e
P:
	by = bx
	goto S
Q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aw
	ax = D + 4
	m.StepsLeft = b - 1
	Fn22776(m, ax, 14424, 14263, aw, J+12)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if dS <= 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[89])) = D
	dT = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = 15601
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[90])) = 16725
	*(*int32)(unsafe.Add(a, _consts[91])) = 15602
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 14262
	goto av
T:
	m.StepsLeft = b - 1
	Fn23135(m, Z)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	U = E
	goto ao
U:
	ae = ay
	aK = n
	af = c
	goto y
V:
	v = ay
	y = n
	w = c
	K = 1
	goto f
W:
	x = ay
	z = c
	goto c
X:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bF)
	if bF == 0 {
		x = bD
		z = az
		goto c
	}
	bG = 2
	aB = c + bG
	bH = 22
	bI = 0
	aC = n + bG
	if base.B2i32(aC&3 == bI)|0 != bI {
		v = bH
		y = aC
		w = aB
		K = 1
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bJ)
	if bJ == 0 {
		x = bH
		z = aB
		goto c
	}
	aD = 3
	aE = c + aD
	bK = 21
	bL = 0
	aF = n + aD
	if base.B2i32(aF&aD == bL)|0 != bL {
		v = bK
		y = aF
		w = aE
		K = 1
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bM)
	if bM == 0 {
		x = bK
		z = aE
		goto c
	}
	bN = 4
	v = 20
	y = n + bN
	w = c + bN
	K = 1
	goto f
Y:
	x = v
	z = w
	goto c
ac:
	x = aL
	z = ag
	goto c
ad:
	base.MemoryFill(m, z, int32(0), x)
	goto ae
ah:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a0 = A
	ak = ea
	al = c
	goto A
ai:
	B = aV
	F = b0
	goto h
aj:
	B = aW
	F = b2
	goto h
ak:
	B = aX
	F = b5
	goto h
an:
	m.StepsLeft = b - 1
	s = Fn21879(m, 144)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if s == 0 {
		goto aw
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, s+4, ci, a2, a2, l3)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+80)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, s+72, ch, a3, a3, l3)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = m.G0
	d = en - 240
	m.G0 = d
	C = l0 + 4
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch eo - 101 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	case 4:
		goto az
	}
b:
	m.StepsLeft = b - 1
	t = Fn21879(m, 140)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if t == 0 {
		goto aA
	}
	br = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(t))) = 57572224
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, t+4, f, br, br, l3)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+80)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, t+72, e, bs, bs, l3)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	G = t
j:
	m.G0 = d + 240
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = G
	if G != 0 {
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f7 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
B:
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f8 <= 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	f9 = Fn24048(m, s)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, f9)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	T = E
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	T = E
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 57572288
	h = d + 176
	fx = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677624
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bj == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	as = Fn23267(m, bj)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if as <= 1023 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	c1 = c0 | -32
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bj
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as + 1
aF:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fz
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if c2&1 != 0 {
		goto aG
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if c3&1 != 0 {
		R = u
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c4 = base.I32_extend16_s(c2)
	if c4 < 0 {
		goto aH
	}
	bk = c4 >> 5
aI:
	fC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = base.I32_extend16_s(c3)
	if bl < 0 {
		goto aJ
	}
	c5 = bl >> 5
aK:
	if bk != c5 {
		R = u
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bl&2 != 0 {
		goto aL
	}
	c6 = fD
aM:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fF&2 != 0 {
		goto aN
	}
	c7 = fE
aO:
	m.StepsLeft = b - 1
	fG = Fn26270(m, c7, c6, bk<<1)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(base.B2i32(fG == 0) != 0)
p:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if c8&1 != 0 {
		goto aP
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if c9&1 != 0 {
		S = u
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = base.I32_extend16_s(c8)
	if da < 0 {
		goto aQ
	}
	bm = da >> 5
aR:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = base.I32_extend16_s(c9)
	if bn < 0 {
		goto aS
	}
	db = bn >> 5
aT:
	if bm != db {
		S = u
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bn&2 != 0 {
		goto aU
	}
	dc = fK
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if fM&2 != 0 {
		goto aW
	}
	dd = fL
aX:
	m.StepsLeft = b - 1
	fN = Fn26270(m, dd, dc, bm<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(base.B2i32(fN == 0) != 0)
q:
	if R|S == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 57572306
	r = d + 108
	fQ = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25677624
	bo = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bo == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	at = Fn23267(m, bo)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if at <= 1023 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	df = de | -32
a1:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bo
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = at + 1
a2:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fS
	m.StepsLeft = b - 1
	l = Fn21879(m, 280)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if l != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	f0 = Fn23018(m, r)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f2 = Fn23018(m, h)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	G = l
	goto j
az:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if fv != 119 {
		goto b
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if fw != 0 {
		goto b
	}
	goto C
ay:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ft != 101 {
		goto b
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if fu == 0 {
		goto C
	}
	goto b
ax:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ep != 115 {
		goto b
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if eq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 57572036
	g = d + 176
	er = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677624
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if a4 == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	am = Fn23267(m, a4)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if am <= 1023 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	ck = cj | -32
a7:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a4
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am + 1
a8:
	et = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = et
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cl&1 != 0 {
		goto a9
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cm&1 != 0 {
		L = u
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = base.I32_extend16_s(cl)
	if cn < 0 {
		goto ba
	}
	a5 = cn >> 5
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = base.I32_extend16_s(cm)
	if a6 < 0 {
		goto bc
	}
	co = a6 >> 5
bd:
	if a5 != co {
		L = u
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a6&2 != 0 {
		goto be
	}
	cp = ex
bf:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ez&2 != 0 {
		goto bg
	}
	cq = ey
bh:
	m.StepsLeft = b - 1
	eA = Fn26270(m, cq, cp, a5<<1)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(base.B2i32(eA == 0) != 0)
r:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cr&1 != 0 {
		goto bi
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cs&1 != 0 {
		N = u
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = base.I32_extend16_s(cr)
	if ct < 0 {
		goto bj
	}
	a7 = ct >> 5
bk:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = base.I32_extend16_s(cs)
	if a8 < 0 {
		goto bl
	}
	cu = a8 >> 5
bm:
	if a7 != cu {
		N = u
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a8&2 != 0 {
		goto bn
	}
	cv = eE
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eG&2 != 0 {
		goto bp
	}
	cw = eF
bq:
	m.StepsLeft = b - 1
	eH = Fn26270(m, cw, cv, a7<<1)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(base.B2i32(eH == 0) != 0)
s:
	if L|N != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 57572248
	j = d + 108
	eW = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25677624
	bc = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if bc == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	ao = Fn23267(m, bc)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if ao <= 1023 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	cE = cD | -32
bu:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bc
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ao + 1
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eY
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cF&1 != 0 {
		goto bw
	}
	cG = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cH&1 != 0 {
		O = cG
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = base.I32_extend16_s(cF)
	if cI < 0 {
		goto bx
	}
	bd = cI >> 5
by:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	be = base.I32_extend16_s(cH)
	if be < 0 {
		goto bz
	}
	cJ = be >> 5
bA:
	if bd != cJ {
		O = cG
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if be&2 != 0 {
		goto bB
	}
	cK = e2
bC:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if e4&2 != 0 {
		goto bD
	}
	cL = e3
bE:
	m.StepsLeft = b - 1
	e5 = Fn26270(m, cL, cK, bd<<1)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(base.B2i32(e5 == 0) != 0)
t:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ap&1 != 0 {
		goto bF
	}
	cM = 0
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cN&1 != 0 {
		aq = ap
		Q = cM
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = base.I32_extend16_s(ap)
	if cO < 0 {
		goto bG
	}
	bf = cO >> 5
bH:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = base.I32_extend16_s(cN)
	if P < 0 {
		goto bI
	}
	cP = P >> 5
bJ:
	if bf != cP {
		aq = P
		Q = cM
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if P&2 != 0 {
		goto bK
	}
	cQ = e9
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if fb&2 != 0 {
		goto bM
	}
	cR = fa
bN:
	m.StepsLeft = b - 1
	fc = Fn26270(m, cR, cQ, bf<<1)
	a = m.M
	b = m.StepsLeft
	aq = P
	Q = base.B2i32(base.B2i32(fc == 0) != 0)
u:
	cS = Q | O
	if cS != 0 {
		goto bO
	}
	cZ = aq
bP:
	m.StepsLeft = b - 1
	fp = Fn23018(m, j)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fr = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if cS == 0 {
		goto b
	}
	G = cZ
	goto j
a5:
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(es)
	goto a8
a6:
	ck = cj&31 | am<<5
	goto a7
a9:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	L = eu & 1
	goto r
ba:
	a5 = ev
	goto bb
bc:
	co = ew
	goto bd
be:
	cp = d + 182
	goto bf
bg:
	cq = c + 42
	goto bh
bi:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	N = eB & 1
	goto s
bj:
	a7 = eC
	goto bk
bl:
	cu = eD
	goto bm
bn:
	cv = d + 182
	goto bo
bp:
	cw = c + 234
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 57572056
	p = d + 108
	eI = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25677624
	a9 = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if a9 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	an = Fn23267(m, a9)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if an <= 1023 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	cy = cx | -32
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a9
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = an + 1
bT:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	m.StepsLeft = b - 1
	i = Fn21879(m, 280)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if i != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	eS = Fn23018(m, p)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eU = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	G = i
	goto j
bQ:
	eJ = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eJ)
	goto bT
bR:
	cy = cx&31 | an<<5
	goto bS
bU:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(i))) = 57572224
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, i+4, f, ba, ba, l3)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+80)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, i+72, e, bb, bb, l3)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = 15603
	*(*int32)(unsafe.Add(a, uint32(i))) = 57572084
	if L != 0 {
		goto bW
	}
	cz = f
bX:
	cA = 2
	m.StepsLeft = b - 1
	Fn23772(m, i+144, cz, cA, cA, l3)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+220)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(i)+216)) = 25677624
	if N != 0 {
		goto bY
	}
	cB = e
bZ:
	cC = 2
	m.StepsLeft = b - 1
	Fn23772(m, i+212, cB, cC, cC, l3)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bV
bW:
	cz = p
	goto bX
bY:
	cB = p
	goto bZ
bs:
	eX = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eX)
	goto bv
bt:
	cE = cD&31 | ao<<5
	goto bu
bw:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	O = eZ & 1
	goto t
bx:
	bd = e0
	goto by
bz:
	cJ = e1
	goto bA
bB:
	cK = d + 114
	goto bC
bD:
	cL = c + 42
	goto bE
bF:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	aq = ap
	Q = e6 & 1
	goto u
bG:
	bf = e7
	goto bH
bI:
	cP = e8
	goto bJ
bK:
	cQ = d + 114
	goto bL
bM:
	cR = c + 234
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 57572268
	q = d + 36
	fd = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25677624
	bg = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bg == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	ar = Fn23267(m, bg)
	a = m.M
	b = m.StepsLeft
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if ar <= 1023 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	cU = cT | -32
b2:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bg
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar + 1
b3:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ff
	m.StepsLeft = b - 1
	k = Fn21879(m, 280)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if k != 0 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	fn = Fn23018(m, q)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cZ = k
	goto bP
b0:
	fe = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fe)
	goto b3
b1:
	cU = cT&31 | ar<<5
	goto b2
b4:
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 57572224
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, k+4, f, bh, bh, l3)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+80)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, k+72, e, bi, bi, l3)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+152)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(k)+148)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 15604
	*(*int32)(unsafe.Add(a, uint32(k))) = 57572084
	if O != 0 {
		goto b6
	}
	cV = f
b7:
	cW = 2
	m.StepsLeft = b - 1
	Fn23772(m, k+144, cV, cW, cW, l3)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+220)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = 25677624
	if Q != 0 {
		goto b8
	}
	cX = e
b9:
	cY = 2
	m.StepsLeft = b - 1
	Fn23772(m, k+212, cX, cY, cY, l3)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b5
b6:
	cV = q
	goto b7
b8:
	cX = q
	goto b9
aC:
	fy = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fy)
	goto aF
aD:
	c1 = c0&31 | as<<5
	goto aE
aG:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	R = fA & 1
	goto p
aH:
	bk = fB
	goto aI
aJ:
	c5 = fC
	goto aK
aL:
	c6 = d + 182
	goto aM
aN:
	c7 = c + 42
	goto aO
aP:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	S = fH & 1
	goto q
aQ:
	bm = fI
	goto aR
aS:
	db = fJ
	goto aT
aU:
	dc = d + 182
	goto aV
aW:
	dd = c + 234
	goto aX
aY:
	m.StepsLeft = b - 1
	fO = Fn23018(m, h)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto b
aZ:
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fR)
	goto a2
a0:
	df = de&31 | at<<5
	goto a1
a3:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l))) = 57572224
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, l+4, f, bp, bp, l3)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+80)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, l+72, e, bq, bq, l3)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(l)+148)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = 15605
	*(*int32)(unsafe.Add(a, uint32(l))) = 57572084
	if R != 0 {
		goto ca
	}
	dg = f
cb:
	dh = 2
	m.StepsLeft = b - 1
	Fn23772(m, l+144, dg, dh, dh, l3)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+220)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(l)+216)) = 25677624
	if S != 0 {
		goto cc
	}
	di = e
cd:
	dj = 2
	m.StepsLeft = b - 1
	Fn23772(m, l+212, di, dj, dj, l3)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto a4
ca:
	dg = r
	goto cb
cc:
	di = r
	goto cd
aA:
	G = 0
	goto j
aB:
	T = s
	goto i
ap:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	gp = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(gp)
	goto aq
ar:
	if U != 0 {
		goto ce
	}
cf:
	V = dm
	goto e
ce:
	m.StepsLeft = b - 1
	gw = Fn24048(m, U)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, gw)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto cf
as:
	do = U
	goto at
I:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 57571768
	m.StepsLeft = b
	return W
}
func Fn25700(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dp, d, dq, Y, dr, ds, dt, aY, du, dv, aZ, Z, dw, a0, dx, dy int32
	var a1, dz, a2, a3, dA, dB, dC, dD, dE, dF, dG, aa, dH, dI, dJ, a4 int32
	var dK, dL, a5, a6, dM, a7, dN, a8, a9, dO, dP, ab, dQ, dR, dS, ba int32
	var dT, dU, bb, dV, dW, dX, dY, dZ, d0, i, bc, bd, be, w, d1, g int32
	var d2, d3, d4, d5, d6, d7, d8, c, d9, ac, ea, eb, bf, bg, x, ad int32
	var ec, ed, ee, ef, eg, bh, ae, eh, bi, ei, bj, af, bk, bl, bm, bn int32
	var ej, ek, bo, el, em, en, ag, eo, ep, eq, er, y, ah, bp, bq, ai int32
	var es, et, eu, ev, br, ew, bs, ex, bt, bu, bv, ey, ez, eA, bw, bx int32
	var eB, by, q, f, L, bz, bA, aj, bB, bC, eC, eD, bD, eE, bE, eF int32
	var bF, bG, ak, al, N, am, an, O, P, j, eG, Q, bH, bI, eH, R int32
	var ao, eI, bJ, eJ, eK, bK, bL, eL, bM, ap, eM, S, bN, bO, bP, bQ int32
	var bR, bS, aq, ar, bT, bU, bV, bW, T, z, A, eN, as, bX, bY, at int32
	var au, bZ, b0, av, eO, eP, eQ, b1, b2, eR, eS, b3, aw, h, ax, eT int32
	var b4, b5, b6, B, ay, eU, eV, eW, eX, eY, b7, az, eZ, b8, e0, b9 int32
	var aA, ca, cb, cc, cd, e1, e2, ce, e3, e4, e5, aB, e6, e7, cf, cg int32
	var e8, e9, aC, r, ch, ci, cj, ck, aD, fa, fb, fc, cl, fd, cm, fe int32
	var ff, cn, s, e, co, cp, aE, C, D, fg, fh, fi, fj, cq, cr, cs int32
	var E, ct, cu, F, fk, fl, fm, fn, cv, fo, cw, fp, cx, U, cy, aF int32
	var cz, fq, fr, fs, ft, k, fu, cA, cB, cC, G, aG, fv, fw, fx, fy int32
	var fz, cD, aH, fA, cE, fB, cF, aI, cG, cH, cI, cJ, fC, fD, cK, fE int32
	var fF, fG, aJ, fH, fI, t, cL, cM, fJ, cN, l, V, fK, cO, cP, cQ int32
	var H, aK, fL, fM, fN, fO, fP, cR, aL, fQ, cS, fR, cT, aM, cU, cV int32
	var cW, cX, fS, fT, cY, fU, fV, fW, aN, fX, fY, aO, fZ, cZ, c0, c1 int32
	var I, aP, f0, f1, f2, f3, f4, c2, aQ, f5, c3, f6, c4, aR, c5, c6 int32
	var c7, c8, f7, f8, c9, f9, ga, gb, aS, gc, gd, W, da, db, aT, u int32
	var ge, gf, aU, aV, n, o, p, dc, gg, dd, de, df, J, dg, dh, v int32
	var di, gh, X, dj, dk, gi, aW, gj, gk, gl, dl, gm, gn, dm int32
	var gp, gq, gr, aX, gs, dn, K, do, gt, gu, gv, gw int64
	dp = m.G0
	d = dp - 16
	m.G0 = d
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dq {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if dw != 0 {
		goto O
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dZ = Fn24843(m, dY)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	i = dZ
u:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	bd = d + 8
	be = d + 4
	w = 0
	d1 = m.G0
	g = d1 - 1568
	m.G0 = g
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < d2 {
		X = w
		goto i
	}
	if i < 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d3 == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 < i {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d6 != 0 {
		goto P
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	X = w
i:
	m.G0 = g + 1568
	if X != 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aW)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+28)))
	if gk != 0 {
		goto R
	}
	dl = 0
S:
	m.StepsLeft = b - 1
	Fn25693(m, gj, dl, d+12)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gn {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dm <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(Y)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if ds != 0 {
		goto T
	}
	aY = 0
U:
	m.StepsLeft = b - 1
	Fn25693(m, dr, aY, d+12)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dv {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	goto b
T:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aY = dt
	goto U
a:
	m.StepsLeft = b
	return
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if a0 != -1 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn25701(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a1 = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dz <= a1 {
		goto W
	}
X:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+28)))
	if dI != 0 {
		goto Y
	}
	a4 = 0
Z:
	m.StepsLeft = b - 1
	Fn25693(m, dH, a4, d+12)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dL {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	goto b
V:
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	i = a0 + dx - 1
	goto u
k:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dP {
		goto aa
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dW = Fn24843(m, dV)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = dW
	goto u
ab:
	a6 = a1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	a7 = 0
	m.StepsLeft = b - 1
	gp = Fn25690(m, dM, a7, a7, l1)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if gp == 9223372036854775807 {
		goto k
	}
	a8 = 1
	a9 = a6 + a8
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if a9 < dO-a8 {
		a6 = a9
		goto ac
	}
	goto k
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	if a2 == 0 {
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn25685(m, a2, dE)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if dG < 2 {
		goto k
	}
	goto ab
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = 0
	goto X
ad:
	m.StepsLeft = b - 1
	a3 = Fn21879(m, 288)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if a3 == 0 {
		goto af
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dC = Fn25684(m, a3, dB)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = dC
	goto ae
Y:
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a4 = dJ
	goto Z
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	if dR != 0 {
		goto ag
	}
	ba = 0
ah:
	m.StepsLeft = b - 1
	Fn25693(m, dQ, ba, d+12)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dU {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	goto b
ag:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ba = dS
	goto ah
P:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if d7 == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	c = Fn25702(m, g, l0, l1)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if i < ea {
		goto ak
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn25693(m, ez, i, l1)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bw = 0
al:
	bx = 0
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx < eB {
		v = bx
		goto e
	}
	by = -1
	q = by
	f = bw
	L = by
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bA = base.I32_rem_s(f, bz)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if base.B2i32(aj <= f)&base.B2i32(f < bB) == 0 {
		goto an
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	if ak == 0 {
		goto v
	}
	al = ak
	N = ak + bA<<4
ao:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if am < an {
		goto ap
	}
	as = al
	bX = am
	bY = an
aq:
	at = bY + f + bX
	au = at - 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	b0 = base.I32_rem_s(au, bZ)
	av = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if au < av {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if eO <= au {
		goto w
	}
	aw = as + b0<<4
ar:
	h = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = 1
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eT {
		n = ax
		o = q
		p = h
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if b5 != 0 {
		aB = b5
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if b6 != 0 {
		aB = b6
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	ay = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU <= ay {
		goto as
	}
	cb = 0
at:
	cc = cb
au:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	m.StepsLeft = b - 1
	ce = Fn22417(m, cc, e1, e2, l1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = ce
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e5 <= 0 {
		aB = ce
		goto l
	}
	n = ax
	o = q
	p = h
c:
	dc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gg <= dc {
		goto av
	}
	dd = dc
aw:
	de = o
	df = p
	J = dd
ax:
	if bd != 0 {
		goto ay
	}
az:
	if be == 0 {
		v = J
		goto e
	}
	if J != 0 {
		goto aA
	}
	dh = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(be))) = dh
	v = J
e:
	di = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	if di == c {
		X = v
		goto i
	}
	m.StepsLeft = b - 1
	Fn21881(m, di)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	X = v
	goto i
ai:
	m.StepsLeft = b - 1
	Fn25701(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eb {
		v = w
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bf != 0 {
		ag = bf
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bg != 0 {
		ag = bg
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	ad = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ec <= ad {
		goto aC
	}
	bl = 0
aD:
	bm = bl
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(bn)))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bo = Fn22417(m, bm, ej, ek, l1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = bo
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < en {
		v = w
		goto e
	}
	ag = bo
x:
	m.StepsLeft = b - 1
	eo = Fn22426(m, ag, i)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn25693(m, eq, eo, l1)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	y = 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = y - 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bq = base.I32_rem_s(ah, bp)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if ah < ai {
		goto y
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if es <= ah {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bu = et
aG:
	bv = y + 1
	ey = *(*int32)(unsafe.Add(a, uint32(bu+bq<<4)+8))
	if i <= ey {
		y = bv
		goto aF
	}
	bw = bv - 2
	goto al
aC:
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if ed != 57602840 {
		goto aH
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ee {
		af = ad
		goto m
	}
	switch int32(1) {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bk = 0
aK:
	bl = bk
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	bm = 0
	goto aE
m:
	bk = af
	goto aK
z:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+200)))
	if eh != 0 {
		af = ad
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ei != 0 {
		goto aL
	}
	bj = 8438886
aM:
	af = bj
	goto m
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if eg != 0 {
		goto aN
	}
	bh = ef + 88
aO:
	ae = bh
	goto z
aJ:
	ae = x + 20
	goto z
aN:
	bh = x + 20
	goto aO
aL:
	bj = bi
	goto aM
y:
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = y
	if bp <= y-ai {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+3124))
	br = bq << 4
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bs = br + ew
	m.StepsLeft = b - 1
	gq = Fn25691(m, ev, bs+8, bs+12, g+1564)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	*(*int64)(unsafe.Add(a, uint32(bt+br))) = gq
	bu = bt
	goto aG
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = ai + 1
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	de = q
	df = L
	J = 0
	goto ax
v:
	goto aR
an:
	if bB != f {
		goto v
	}
	bC = f + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = bC
	if bz <= bC-aj {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+3124))
	bD = bA << 4
	eE = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bE = bD + eE
	m.StepsLeft = b - 1
	gr = Fn25691(m, eD, bE+8, bE+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bG = bF + bD
	*(*int64)(unsafe.Add(a, uint32(bG))) = gr
	al = bF
	N = bG
	goto ao
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = aj + 1
	goto aT
n:
	q = aU
	f = f + 1
	L = aV
	goto am
ap:
	O = al
	P = an
	j = am
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	Q = eG + (f + j - P)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bI = base.I32_rem_s(Q, bH)
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	R = P - 1
	aX = *(*int64)(unsafe.Add(a, uint32(eH+R<<3)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if Q < ao {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if eI <= Q {
		goto A
	}
	gs = *(*int64)(unsafe.Add(a, uint32(O+bI<<4)))
	ap = O
	K = gs
aV:
	if K == aX {
		T = j
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+10)))
	if S == 0 {
		goto g
	}
	do = 32
	bN = base.I32_wrap_i64(int64(uint64(K) >> (uint(do) % 64)))
	bO = -65536
	bP = bN & bO
	bQ = base.I32_wrap_i64(int64(uint64(aX) >> (uint(do) % 64)))
	bR = bQ & bO
	if bP != bR {
		goto aW
	}
	bS = 65535
	aq = bN & bS
	ar = bQ & bS
	if aq != ar {
		goto aX
	}
	bU = -65536
	bV = base.I32_wrap_i64(K) & bU
	bW = base.I32_wrap_i64(aX) & bU
	if base.B2i32(bV == bW)|base.B2i32(bW == 327680) != 0 {
		T = j
		goto f
	}
	if base.B2i32(S == 4)&base.B2i32(bV == 327680) == 0 {
		goto g
	}
	z = R
	A = j
o:
	if 0 < z {
		O = ap
		P = z
		j = A
		goto aU
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	as = ap
	bX = A
	bY = eN
	goto aq
A:
	bJ = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = bJ
	if bH <= bJ-ao {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+3124))
	bK = bI << 4
	bL = O + bK
	m.StepsLeft = b - 1
	dn = Fn25691(m, eK, bL+8, bL+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	*(*int64)(unsafe.Add(a, uint32(bM+bK))) = dn
	ap = bM
	K = dn
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = ao + 1
	goto aZ
f:
	z = R
	A = T
	goto o
B:
	T = j - 1
	goto f
g:
	if K != 9223372036854775807 {
		aU = q
		aV = L
		goto n
	}
	n = 0
	o = q
	p = L
	goto c
C:
	z = P
	A = j + 1
	goto o
aW:
	if bP == 0 {
		goto C
	}
	if bR|base.B2i32(S != 4) != 0 {
		goto g
	}
	goto B
aX:
	if aq == 0 {
		goto C
	}
	bT = base.B2i32(S == 4)
	if bT&base.B2i32(ar == 0) != 0 {
		goto B
	}
	if ar == 5 {
		T = j
		goto f
	}
	if base.B2i32(aq == 5)&bT != 0 {
		z = R
		A = j
		goto o
	}
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = at
	if bZ <= at-av {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+3124))
	b1 = b0 << 4
	b2 = as + b1
	m.StepsLeft = b - 1
	gt = Fn25691(m, eQ, b2+8, b2+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	b3 = eS + b1
	*(*int64)(unsafe.Add(a, uint32(b3))) = gt
	aw = b3
	goto ar
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = av + 1
	goto a1
l:
	m.StepsLeft = b - 1
	e6 = Fn22427(m, aB, h)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cf = 0
	cg = base.B2i32(e6&255 != cf)
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cf < e8 {
		goto a2
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aC = cg & base.B2i32(h != e9)
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if f != 0 {
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if c0 != 0 {
		aS = c0
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if c1 != 0 {
		aS = c1
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aP = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f0 <= aP {
		goto a4
	}
	c6 = 0
a5:
	c7 = c6
a6:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	m.StepsLeft = b - 1
	c9 = Fn22417(m, c7, f7, f8, l1)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = c9
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gb {
		W = r
		goto a7
	}
	aS = c9
D:
	m.StepsLeft = b - 1
	gc = Fn22426(m, aS, r)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	W = gc
a7:
	if i < W {
		goto a8
	}
	da = W
a9:
	if 0 < W {
		goto ba
	}
	db = i
bb:
	aT = aC
	u = db
E:
	m.StepsLeft = b - 1
	ge = Fn25705(m, l0, h, u)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		aU = u
		aV = h
		goto n
	}
	if aT != 0 {
		n = ax
		o = u
		p = h
		goto c
	}
	aU = u
	aV = h
	goto n
as:
	eV = *(*int32)(unsafe.Add(a, uint32(B)))
	if eV != 57602840 {
		goto bc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eW {
		aA = ay
		goto p
	}
	switch int32(1) {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ca = 0
bf:
	cb = ca
	goto at
bc:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cc = 0
	goto au
p:
	ca = aA
	goto bf
F:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+200)))
	if eZ != 0 {
		aA = ay
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+32))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if e0 != 0 {
		goto bg
	}
	b9 = 8438886
bh:
	aA = b9
	goto p
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+228)))
	if eY != 0 {
		goto bi
	}
	b7 = eX + 88
bj:
	az = b7
	goto F
be:
	az = B + 20
	goto F
bi:
	b7 = B + 20
	goto bj
bg:
	b9 = b8
	goto bh
a2:
	n = cg
	o = q
	p = h
	goto c
a3:
	ch = f - 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	cj = base.I32_rem_s(ch, ci)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if base.B2i32(ck < f)|base.B2i32(f <= aD) == 0 {
		goto bk
	}
	if ch != ck {
		s = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = f
	if ci <= f-aD {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+3124))
	cl = cj << 4
	fd = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	cm = cl + fd
	m.StepsLeft = b - 1
	gu = Fn25691(m, fc, cm+8, cm+12, g+1564)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	cn = ff + cl
	*(*int64)(unsafe.Add(a, uint32(cn))) = gu
	s = cn
G:
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	co = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if e == co {
		goto bn
	}
	aE = aC
bo:
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if fg == 0 {
		k = C
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fh <= e {
		k = C
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if fi != 0 {
		k = C
		goto d
	}
	gw = *(*int64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(co <= e)|base.B2i32(uint64(gw) < 281474976710656) != 0 {
		k = C
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if e < fj {
		k = C
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cr <= e {
		F = -1
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(cs+e<<1))))
	if E&64512 != 55296 {
		F = E
		goto h
	}
	ct = e + 1
	if ct == cr {
		F = E
		goto h
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(cs+ct<<1))))
	if cu&64512 != 56320 {
		F = E
		goto h
	}
	F = E<<10 + cu - 56613888
h:
	fk = *(*int32)(unsafe.Add(a, uint32(cq)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+60))
	m.StepsLeft = b - 1
	fm = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, cq, F)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		k = 0
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	fo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e <= 0 {
		goto bp
	}
	cw = 1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cx = fp + e<<(uint(cw)%32)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(cx-2))))
	if base.B2i32(e == cw)|base.B2i32(U&64512 != 56320) != 0 {
		aF = U
		goto H
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx-4))))
	if cy&64512 != 55296 {
		aF = U
		goto H
	}
	aF = U + cy<<10 - 56613888
H:
	cz = aF
bq:
	fq = *(*int32)(unsafe.Add(a, uint32(cv)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+64))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, cv, cz)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	k = base.B2i32(fs == 0)
d:
	if r < e {
		goto br
	}
	l = e
bs:
	if k == 0 {
		aT = aE
		u = l
		goto E
	}
	if l <= e {
		goto bt
	}
	V = 0
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fK {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if cP != 0 {
		aN = cP
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if cQ != 0 {
		aN = cQ
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aK = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fL <= aK {
		goto bw
	}
	cV = 0
bx:
	cW = cV
by:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	fS = *(*int32)(unsafe.Add(a, uint32(cX)))
	fT = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	m.StepsLeft = b - 1
	cY = Fn22417(m, cW, fS, fT, l1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = cY
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fW <= 0 {
		aN = cY
		goto q
	}
	n = V
	o = l
	p = h
	goto c
bk:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	s = fa + cj<<4
	goto G
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = aD + 1
	goto bm
bn:
	gv = *(*int64)(unsafe.Add(a, uint32(s)))
	if gv == 9223372036854775807 {
		goto bz
	}
	cp = 0
bA:
	aE = cp
	goto bo
bz:
	cp = aC
	goto bA
bp:
	cz = -1
	goto bq
br:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fu {
		t = r
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if cB != 0 {
		aJ = cB
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if cC != 0 {
		aJ = cC
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aG = 0
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fv <= aG {
		goto bB
	}
	cH = 0
bC:
	cI = cH
bD:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fD = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	m.StepsLeft = b - 1
	cK = Fn22417(m, cI, fC, fD, l1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cK
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fG {
		t = r
		goto I
	}
	aJ = cK
J:
	m.StepsLeft = b - 1
	fH = Fn22426(m, aJ, r)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	t = fH
I:
	if t < e {
		goto bE
	}
	cL = e
bF:
	if k != 0 {
		goto bG
	}
	cM = cL
bH:
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fJ <= t {
		goto bI
	}
	cN = e
bJ:
	l = cN
	goto bs
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if fw != 57602840 {
		goto bK
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fx {
		aI = aG
		goto r
	}
	switch int32(1) {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cG = 0
bN:
	cH = cG
	goto bC
bK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cI = 0
	goto bD
r:
	cG = aI
	goto bN
K:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+200)))
	if fA != 0 {
		aI = aG
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fB != 0 {
		goto bO
	}
	cF = 8438886
bP:
	aI = cF
	goto r
bL:
	fy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+228)))
	if fz != 0 {
		goto bQ
	}
	cD = fy + 88
bR:
	aH = cD
	goto K
bM:
	aH = G + 20
	goto K
bQ:
	cD = G + 20
	goto bR
bO:
	cF = cE
	goto bP
bE:
	cL = t
	goto bF
bG:
	cM = t
	goto bH
bI:
	cN = cM
	goto bJ
bt:
	V = aE
	goto bu
bv:
	n = V
	o = l
	p = h
	goto c
q:
	m.StepsLeft = b - 1
	fX = Fn22427(m, aN, l)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX&255 != 0 {
		goto bS
	}
	aO = 0
bT:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fZ <= 0 {
		aT = aO
		u = l
		goto E
	}
	n = aO
	o = l
	p = h
	goto c
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(H)))
	if fM != 57602840 {
		goto bU
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fN {
		aM = aK
		goto s
	}
	switch int32(1) {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cU = 0
bX:
	cV = cU
	goto bx
bU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cW = 0
	goto by
s:
	cU = aM
	goto bX
L:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+200)))
	if fQ != 0 {
		aM = aK
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fR != 0 {
		goto bY
	}
	cT = 8438886
bZ:
	aM = cT
	goto s
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+228)))
	if fP != 0 {
		goto b0
	}
	cR = fO + 88
b1:
	aL = cR
	goto L
bW:
	aL = H + 20
	goto L
b0:
	cR = H + 20
	goto b1
bY:
	cT = cS
	goto bZ
bS:
	aO = V
	goto bT
a4:
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f1 != 57602840 {
		goto b2
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f2 {
		aR = aP
		goto t
	}
	switch int32(1) {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c5 = 0
b5:
	c6 = c5
	goto a5
b2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	c7 = 0
	goto a6
t:
	c5 = aR
	goto b5
M:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+200)))
	if f5 != 0 {
		aR = aP
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if f6 != 0 {
		goto b6
	}
	c4 = 8438886
b7:
	aR = c4
	goto t
b3:
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+228)))
	if f4 != 0 {
		goto b8
	}
	c2 = f3 + 88
b9:
	aQ = c2
	goto M
b4:
	aQ = I + 20
	goto M
b8:
	c2 = I + 20
	goto b9
b6:
	c4 = c3
	goto b7
a8:
	da = i
	goto a9
ba:
	db = da
	goto bb
av:
	dd = n
	goto aw
ay:
	if J != 0 {
		goto ca
	}
	dg = -1
cb:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg
	goto az
ca:
	dg = df
	goto cb
aA:
	dh = de
	goto aB
Q:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = dk
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+24)) = gi - dk
	goto b
R:
	gl = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dl = gl
	goto S
}
