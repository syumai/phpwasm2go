//go:build !arm64 && !amd64

package p23

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p17"
	"unsafe"
)

func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ag, c, ah, y, ai, z, A, f, j, B, s, C, aj, D, E int32
	var t, ak, al, F, G, am, H, I, J, g, e, u, an, ao, K, ap int32
	var L, N, O, P, k, Q, aq, ar, R, as, at, v, w, au, av, S int32
	var aw, ax, T, l, U, n, ay, V, W, az, X, aA, Y, aB, aC, Z int32
	var aD, aa, aE, aF, ab, x, aG, d, aH, aI, aJ, ac, aK, aL, aM, aN int32
	var ad, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, ae, o, p, q, r, af, a9, h int32
	i = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	switch l4 - 6 {
	case 0:
		goto k
	case 1, 2, 4, 6, 9:
		goto l
	case 3:
		A = 34
		goto e
	case 5:
		goto m
	case 7, 10:
		goto n
	case 8:
		goto o
	default:
	}
	f = 2
b:
	j = f & 1
	B = j | 4
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	C = j + 3
	if base.B2i32(uint32(C) <= uint32(s))&base.B2i32(uint32(s) <= uint32(B)) == 0 {
		goto p
	}
	if j == 0 {
		goto q
	}
	E = 48
	t = l0 + E
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ak == 6 {
		goto r
	}
	F = 1
	m.StepsLeft = a - 1
	G = Fn9632(m, t, F)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G == 0 {
		L = t
		N = F
		goto s
	}
	H = G
t:
	I = E
	J = H
	g = 2
u:
	e = l0 + I
	u = e + 16
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e)+24)))
	if an == 6 {
		goto v
	}
	m.StepsLeft = a - 1
	K = Fn9632(m, u, g)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if K != 0 {
		O = K
		goto f
	}
	L = u
	N = g
s:
	o = L
	p = 4
	q = N
	r = 9
d:
	af = 0
	m.StepsLeft = a - 1
	Fn9615(m, r, q, af, p, o)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = af
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return h
e:
	f = A
	goto b
m:
	m.StepsLeft = a - 1
	ai = Fn26288(m, l3, 8909289, 11)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		goto w
	}
	z = 31
x:
	A = z
	goto e
l:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = 16
	goto b
n:
	f = 18
	goto b
k:
	m.StepsLeft = a - 1
	ah = Fn26288(m, l3, 8913863, 6)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto y
	}
	y = 30
z:
	f = y
	goto b
y:
	y = 66
	goto z
w:
	z = 16
	goto x
p:
	m.StepsLeft = a - 1
	Fn9614(m, C, B)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		D = 0
		o = D
		p = D
		q = i
		r = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	P = 32
	k = e + P
	Q = f & P
	if Q != 0 {
		goto A
	}
	l = k
	U = g + 2
	n = e + 48
B:
	if uint32(s) <= uint32(U) {
		goto C
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(e)+72)))
	if ay != 1 {
		goto D
	}
	V = 0
E:
	W = V
F:
	m.StepsLeft = a - 1
	Fn1454(m, c+4, W, f)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if X != 1 {
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	if aA == 6 {
		goto G
	}
	Z = 0
H:
	if Z != 0 {
		goto I
	}
J:
	x = 0
	m.StepsLeft = a - 1
	Fn9114(m, x, 2, 9039111, x)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = x
	goto c
q:
	I = 32
	J = i
	g = 1
	goto u
r:
	al = *(*int32)(unsafe.Add(b, uint32(t)))
	H = al
	goto t
v:
	ao = *(*int32)(unsafe.Add(b, uint32(u)))
	O = ao
	goto f
h:
	v = e + 48
	w = g + 2
	au = int32(*(*uint8)(unsafe.Add(b, uint32(e)+56)))
	if au == 4 {
		goto K
	}
	S = 0
	m.StepsLeft = a - 1
	aw = Fn9639(m, v, c+24, w)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		T = S
		goto i
	}
	o = v
	p = S
	q = w
	r = 9
	goto d
A:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(e)+40)))
	if aq == 4 {
		goto L
	}
	R = g + 1
	m.StepsLeft = a - 1
	as = Fn9639(m, k, c+28, R)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto h
	}
	o = k
	p = 0
	q = R
	r = 9
	goto d
L:
	ar = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = ar
	goto h
i:
	l = T
	U = w
	n = 0
	goto B
K:
	av = *(*int32)(unsafe.Add(b, uint32(v)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = av
	T = 0
	goto i
C:
	W = 0
	goto F
D:
	V = e - -64
	goto E
g:
	m.StepsLeft = a - 1
	d = Fn1406(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	aI = Fn1414(m, d, J)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto j
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn9114(m, ac, 2, 9051931, ac)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, d, 1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(b, uint32(l)))
	aB = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	m.StepsLeft = a - 1
	aC = Fn1456(m, Y+16, aB)
	b = m.M
	a = m.StepsLeft
	Z = aC
	goto H
I:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if aD == 6 {
		goto M
	}
	ab = 0
N:
	if ab != 0 {
		goto g
	}
	goto J
M:
	aa = *(*int32)(unsafe.Add(b, uint32(n)))
	aE = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	m.StepsLeft = a - 1
	aF = Fn1456(m, aa+16, aE)
	b = m.M
	a = m.StepsLeft
	ab = aF
	goto N
j:
	m.StepsLeft = a - 1
	aM = Fn1414(m, d, O)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto O
	}
	if Q != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn1418(m, d, l)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1418(m, d, n)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
Q:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	if aW == 1 {
		goto R
	}
S:
	if X != 0 {
		goto T
	}
U:
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if aZ == 1 {
		goto V
	}
W:
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if a1 == 1 {
		goto X
	}
Y:
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if a7 == 1 {
		goto Z
	}
	ae = 0
aa:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = ae
	h = d
	goto c
O:
	ad = 0
	m.StepsLeft = a - 1
	Fn9114(m, ad, 2, 9051931, ad)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, d, 1)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = 0
	goto c
P:
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1410(m, d, aQ)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn1410(m, d, aS)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn1407(m, d, 8909517, 7)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn1407(m, d, 8844073, 5)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = a - 1
	Fn1407(m, d, 8846539, 3)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = a - 1
	Fn1407(m, d, 8852769, 5)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1410(m, d, a3)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn1410(m, d, a5)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn1407(m, d, 8868491, 10)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ae = 17
	goto aa
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	C := m.StepsLeft
	a := m.M
	var bf, dA, eZ, dB, cv, bg, l, f, d, b, bh, n, o, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, e0, dC, bE, D, p, j, h, bF, E, F, bG, bH, bI int32
	var bJ, bK, bL, dD, ac, cw, bM, dE, bN, q, g, e, c, bO, r, s int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, e1, dF, cb, G, t, k, i, cc, H, I int32
	var cd, ce, cf, cg, ch, ci, dG, cx int32
	var cy, dH, dI, dJ, dK, dL, dM, ad, e2, e3, u, e4, v, e5, ae, e6 int64
	var e7, w, e8, x, e9, J, dN, dO, fa, fb, fc, fd, fe, ff, fg, fh int64
	var af, fi, fj, fk, fl, ag, fm, fn, fo, fp, dP, fq, fr, fs, ft, fu int64
	var fv, fw, fx, ah, fy, fz, fA, fB, ai, fC, fD, fE, fF, dQ, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, aj, fO, fP, fQ, fR, ak, fS, fT, fU, fV int64
	var dR, dS, cz, dT, K, cj, dU, cA, dV, ck, dW, cB, cC, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, al, f4, f5, f6, f7, cD, am, f8, f9, ga, gb int64
	var L, cl, gc, gd, ge, gf, gg, gh, gi, gj, an, gk, gl, gm, gn, cE int64
	var ao, gp, gq, gr, gs, cF, gt, gu, gv, gw, gx, gy, gz, gA, ap, gB int64
	var gC, gD, gE, cG, aq, gF, gG, gH, gI, cH, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, ar, gR, gS, gT, gU, dX, cI, as, gV, gW, gX, gY, dY, cJ int64
	var dZ, d0, cK, d1, d2, cL, cM, gZ, g0, g1, g2, g3, g4, g5, g6, at int64
	var g7, g8, g9, ha, cN, au, hb, hc, hd, he, Y, cm, hf, hg, hh, hi int64
	var hj, hk, hl, hm, av, hn, ho, hp, hq, cO, aw, hr, hs, ht, hu, cP int64
	var hv, hw, hx, hy, hz, hA, hB, hC, ax, hD, hE, hF, hG, cQ, ay, hH int64
	var hI, hJ, hK, cR, hL, hM, hN, hO, hP, hQ, hR, hS, az, hT, hU, hV int64
	var hW, d3, aA, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cS int64
	var d4, d5, d6, cT, cU, d7, d8, d9, ea, eb, ec, ed, cV, ee, cn, ef int64
	var eg, cW, eh, ei, ej, cX, cY, aB, h9, ia, N, ib, O, ic, cZ, aC int64
	var id, ie, P, ig, Q, ih, Z, co, ii, ij, ik, il, im, in, io, ip int64
	var aD, iq, ir, is, it, c0, aE, iu, iv, iw, ix, c1, iy, iz, iA, iB int64
	var iC, iD, iE, iF, aF, iG, iH, iI, iJ, c2, aG, iK, iL, iM, iN, c3 int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, aH, iW, iX, iY, iZ, ek, aI, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, c4, el, em, en int64
	var eo, ep, eq, aJ, jd, je, y, jf, z, jg, aK, jh, ji, A, jj, B int64
	var jk, R, er, es, jl, jm, jn, jo, jp, jq, jr, js, aL, jt, ju, jv int64
	var jw, aM, jx, jy, jz, jA, et, jB, jC, jD, jE, jF, jG, jH, jI, aN int64
	var jJ, jK, jL, jM, aO, jN, jO, jP, jQ, eu, jR, jS, jT, jU, jV, jW int64
	var jX, jY, aP, jZ, j0, j1, j2, aQ, j3, j4, j5, j6, ev, ew, c5, ex int64
	var S, cp, ey, c6, ez, cq, eA, c7, c8, j7, j8, j9, ka, kb, kc, kd int64
	var ke, aR, kf, kg, kh, ki, c9, aS, kj, kk, kl, km, T, cr, kn, ko int64
	var kp, kq, kr, ks, kt, ku, aT, kv, kw, kx, ky, da, aU, kz, kA, kB int64
	var kC, db, kD, kE, kF, kG, kH, kI, kJ, kK, aV, kL, kM, kN, kO, dc int64
	var aW, kP, kQ, kR, kS, dd, kT, kU, kV, kW, kX, kY, kZ, k0, aX, k1 int64
	var k2, k3, k4, eB, de, aY, k5, k6, k7, k8, eC, df, eD, eE, dg, eF int64
	var eG, dh, di, k9, la, lb, lc, ld, le, lf, lg, aZ, lh, li, lj, lk int64
	var dj, a0, ll, lm, ln, lo, aa, cs, lp, lq, lr, ls, lt, lu, lv, lw int64
	var a1, lx, ly, lz, lA, dk, a2, lB, lC, lD, lE, dl, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, a3, lN, lO, lP, lQ, dm, a4, lR, lS, lT, lU, dn int64
	var lV, lW, lX, lY, lZ, l3, l4, l5, a5, l6, l7, l8, l9, eH, a6, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, do, eI, eJ, eK, dp int64
	var dq, eL, eM, eN, eO, eP, eQ, eR, dr, eS, ct, eT, eU, ds, eV, eW int64
	var eX, dt, du, a7, mm, mn, U, mo, V, mp, dv, a8, mq, mr, W, ms int64
	var X, mt, ab, cu, mu, mv, mw, mx, my, mz, mA, mB, a9, mC, mD, mE int64
	var mF, dw, ba, mG, mH, mI, mJ, dx, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var bb, mS, mT, mU, mV, dy, bc, mW, mX, mY, mZ, dz, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, bd, m8, m9, na, nb, eY, be, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = bf + l2
	if uint32(dA) <= 63 {
		if l2 != 0 {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		} else {
		}
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		cx = eZ + l2
	} else {
		if bf != 0 {
			dB = l0 + 32
			cv = 64 - bf
			if cv != 0 {
				base.MemoryCopy(m, bf+dB, l1, cv)
			} else {
			}
			cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			dH = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			dI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			dJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			dK = *(*int64)(unsafe.Add(a, uint32(l0)))
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			dM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			ad = dL ^ dM
			bg = base.I32_wrap_i64(ad)
			l = 13
			f = 2040
			e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(l)%32))&f)+uint32(_consts[0])))
			d = 255
			b = 3
			e3 = *(*int64)(unsafe.Add(a, uint32(bg&d<<(uint(b)%32))+uint32(_consts[1])))
			u = 32
			e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			v = 48
			e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			ae = dJ ^ (dK - (e2 ^ e3 ^ e4 ^ e5))
			bh = base.I32_wrap_i64(ae)
			n = 21
			e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[2])))
			o = 5
			e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[3])))
			w = 40
			e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			x = 56
			e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			J = 5
			dN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fh = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[1])))
			af = dN ^ ((dO+(fa^(fb^(fc^fd))))*J - (fe ^ (ff ^ (fg ^ fh))))
			bi = base.I32_wrap_i64(af)
			fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fj = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[1])))
			fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			ag = dI ^ ((e6^e7^e8^e9+ad)*J - (fi ^ fj ^ fk ^ fl))
			bj = base.I32_wrap_i64(ag)
			fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			dP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[2])))
			ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fx = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[1])))
			ah = dP ^ ((fq^(fr^(fs^ft))+ae)*J - (fu ^ (fv ^ (fw ^ fx))))
			bk = base.I32_wrap_i64(ah)
			fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fz = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[1])))
			fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			ai = dH ^ ((fm^fn^fo^fp+af)*J - (fy ^ fz ^ fA ^ fB))
			bl = base.I32_wrap_i64(ai)
			fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			dQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fN = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[1])))
			aj = dQ ^ ((fG^(fH^(fI^fJ))+ag)*J - (fK ^ (fL ^ (fM ^ fN))))
			bm = base.I32_wrap_i64(aj)
			fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[0])))
			fP = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[1])))
			fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			ak = cy ^ ((fC^fD^fE^fF+ah)*J - (fO ^ fP ^ fQ ^ fR))
			bn = base.I32_wrap_i64(ak)
			fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[3])))
			fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			dR = -6510615555426900571
			dS = dL - (cy ^ dR)
			cz = dJ ^ dS
			dT = cz + dN
			K = -1
			cj = 19
			dU = dI - (dT ^ (cz^K)<<(uint(cj)%64))
			cA = dP ^ dU
			dV = dH + cA
			ck = 23
			dW = dQ - (dV ^ int64(uint64(cA^K)>>(uint(ck)%64)))
			cB = cy ^ dW
			cC = cB + dS
			fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[2])))
			fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[3])))
			f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[0])))
			f3 = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[1])))
			al = cC ^ ((fW^(fX^(fY^fZ))+ai)*J - (f0 ^ (f1 ^ (f2 ^ f3))))
			bo = base.I32_wrap_i64(al)
			f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[0])))
			f5 = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[1])))
			f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cD = cz - (cC ^ (cB^K)<<(uint(cj)%64))
			am = (fS^fT^fU^fV+aj)*J - (f4 ^ f5 ^ f6 ^ f7) ^ cD
			bp = base.I32_wrap_i64(am)
			f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[2])))
			f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[3])))
			ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			L = 7
			cl = dT ^ cD
			gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gj = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[1])))
			an = cl ^ ((gc^(gd^(ge^gf))+ak)*L - (gg ^ (gh ^ (gi ^ gj))))
			bq = base.I32_wrap_i64(an)
			gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gl = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[1])))
			gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cE = cl + dU
			ao = (f8^f9^ga^gb+al)*L - (gk ^ gl ^ gm ^ gn) ^ cE
			br = base.I32_wrap_i64(ao)
			gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			cF = cA - (cE ^ int64(uint64(cl^K)>>(uint(ck)%64)))
			gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gA = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[1])))
			ap = cF ^ ((gt^(gu^(gv^gw))+am)*L - (gx ^ (gy ^ (gz ^ gA))))
			bs = base.I32_wrap_i64(ap)
			gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gC = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[1])))
			gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cG = cF ^ dV
			aq = (gp^gq^gr^gs+an)*L - (gB ^ gC ^ gD ^ gE) ^ cG
			bt = base.I32_wrap_i64(aq)
			gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			cH = cG + dW
			gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gQ = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[1])))
			ar = cH ^ ((gJ^(gK^(gL^gM))+ao)*L - (gN ^ (gO ^ (gP ^ gQ))))
			bu = base.I32_wrap_i64(ar)
			gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[0])))
			gS = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[1])))
			gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			dX = 81985529216486895
			cI = cB - (cH ^ dX)
			as = (gF^gG^gH^gI+ap)*L - (gR ^ gS ^ gT ^ gU) ^ cI
			bv = base.I32_wrap_i64(as)
			gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[2])))
			gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[3])))
			gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			dY = cC - (cI ^ dR)
			cJ = dY ^ cD
			dZ = cl + cJ
			d0 = cE - (dZ ^ (cJ^K)<<(uint(cj)%64))
			cK = cF ^ d0
			d1 = cK + cG
			d2 = cH - (d1 ^ int64(uint64(cK^K)>>(uint(ck)%64)))
			cL = cI ^ d2
			cM = cL + dY
			gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[2])))
			g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[3])))
			g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[0])))
			g6 = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[1])))
			at = cM ^ ((gZ^(g0^(g1^g2))+aq)*L - (g3 ^ (g4 ^ (g5 ^ g6))))
			bw = base.I32_wrap_i64(at)
			g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[0])))
			g8 = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[1])))
			g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cN = cJ - (cM ^ (cL^K)<<(uint(cj)%64))
			au = (gV^gW^gX^gY+ar)*L - (g7 ^ g8 ^ g9 ^ ha) ^ cN
			bx = base.I32_wrap_i64(au)
			hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			Y = 9
			cm = dZ ^ cN
			hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[0])))
			hm = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[1])))
			av = cm ^ ((hf^(hg^(hh^hi))+as)*Y - (hj ^ (hk ^ (hl ^ hm))))
			by = base.I32_wrap_i64(av)
			hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[0])))
			ho = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[1])))
			hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cO = cm + d0
			aw = (hb^hc^hd^he+at)*Y - (hn ^ ho ^ hp ^ hq) ^ cO
			bz = base.I32_wrap_i64(aw)
			hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[3])))
			ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			cP = cK - (cO ^ int64(uint64(cm^K)>>(uint(ck)%64)))
			hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[0])))
			hC = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[1])))
			ax = cP ^ ((hv^(hw^(hx^hy))+au)*Y - (hz ^ (hA ^ (hB ^ hC))))
			bA = base.I32_wrap_i64(ax)
			hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[0])))
			hE = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[1])))
			hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			cQ = d1 ^ cP
			ay = (hr^hs^ht^hu+av)*Y - (hD ^ hE ^ hF ^ hG) ^ cQ
			bB = base.I32_wrap_i64(ay)
			hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			cR = cQ + d2
			hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[0])))
			hS = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[1])))
			az = cR ^ ((hL^(hM^(hN^hO))+aw)*Y - (hP ^ (hQ ^ (hR ^ hS))))
			bC = base.I32_wrap_i64(az)
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[0])))
			hU = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[1])))
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			d3 = cL - (cR ^ dX)
			aA = (hH^hI^hJ^hK+ax)*Y - (hT ^ hU ^ hV ^ hW) ^ d3
			bD = base.I32_wrap_i64(aA)
			hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[2])))
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[3])))
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
			h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
			h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[2])))
			h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[3])))
			h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
			h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[0])))
			h8 = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[1])))
			e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			cS = aA
			d4 = cm
			d5 = cM
			d6 = cQ
			cT = d3
			cU = (h1^(h2^(h3^h4))+ay)*Y - (h5 ^ (h6 ^ (h7 ^ h8)))
			d7 = cO
			d8 = cP
			d9 = cR
			ea = cN
			eb = hX ^ hY ^ hZ ^ h0 + az
			dC = e0 & 1
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				ec = eb * 9
				if dC != 0 {
					ed = d5 - (cT ^ -6510615555426900571)
					cV = ed ^ ea
					ee = d4 + cV
					cn = -1
					ef = 19
					eg = d7 - (ee ^ (cV^cn)<<(uint(ef)%64))
					cW = eg ^ d8
					eh = cW + d6
					ei = 23
					ej = d9 - (eh ^ int64(uint64(cW^cn)>>(uint(ei)%64)))
					cX = cT ^ ej
					cY = cX + ed
					aB = cU ^ cY
					bE = base.I32_wrap_i64(aB)
					D = 13
					p = 2040
					h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&p)+uint32(_consts[0])))
					j = 255
					h = 3
					ia = *(*int64)(unsafe.Add(a, uint32(bE&j<<(uint(h)%32))+uint32(_consts[1])))
					N = 32
					ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					O = 48
					ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					cZ = cV - (cY ^ (cX^cn)<<(uint(ef)%64))
					aC = ec - (h9 ^ ia ^ ib ^ ic) ^ cZ
					bF = base.I32_wrap_i64(aC)
					E = 21
					id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[2])))
					F = 5
					ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[3])))
					P = 40
					ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					Q = 56
					ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					Z = 9
					co = ee ^ cZ
					ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&p)+uint32(_consts[2])))
					il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(F)%32))&p)+uint32(_consts[3])))
					im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[0])))
					ip = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[1])))
					aD = co ^ ((ii^(ij^(ik^il))+cS)*Z - (im ^ (in ^ (io ^ ip))))
					bG = base.I32_wrap_i64(aD)
					iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[0])))
					ir = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[1])))
					is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					c0 = co + eg
					aE = (id^ie^ig^ih+aB)*Z - (iq ^ ir ^ is ^ it) ^ c0
					bH = base.I32_wrap_i64(aE)
					iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[2])))
					iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[3])))
					iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					c1 = cW - (c0 ^ int64(uint64(co^cn)>>(uint(ei)%64)))
					iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[2])))
					iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[3])))
					iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[0])))
					iF = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[1])))
					aF = c1 ^ ((iy^(iz^(iA^iB))+aC)*Z - (iC ^ (iD ^ (iE ^ iF))))
					bI = base.I32_wrap_i64(aF)
					iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[0])))
					iH = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[1])))
					iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					c2 = eh ^ c1
					aG = (iu^iv^iw^ix+aD)*Z - (iG ^ iH ^ iI ^ iJ) ^ c2
					bJ = base.I32_wrap_i64(aG)
					iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[2])))
					iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[3])))
					iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					c3 = c2 + ej
					iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[2])))
					iR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[3])))
					iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[0])))
					iV = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[1])))
					aH = c3 ^ ((iO^(iP^(iQ^iR))+aE)*Z - (iS ^ (iT ^ (iU ^ iV))))
					bK = base.I32_wrap_i64(aH)
					iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[0])))
					iX = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[1])))
					iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					ek = cX - (c3 ^ 81985529216486895)
					aI = (iK^iL^iM^iN+aF)*Z - (iW ^ iX ^ iY ^ iZ) ^ ek
					bL = base.I32_wrap_i64(aI)
					i0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[2])))
					i1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[3])))
					i2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					i3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
					i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
					i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[2])))
					i7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[3])))
					i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
					i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
					ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[0])))
					jb = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[1])))
					cS = aI
					d4 = co
					d5 = cY
					d6 = c2
					cT = ek
					cU = (i4^(i5^(i6^i7))+aG)*Z - (i8 ^ (i9 ^ (ja ^ jb)))
					d7 = c0
					d8 = c1
					d9 = c3
					ea = cZ
					eb = i0 ^ i1 ^ i2 ^ i3 + aH
					dC = 0
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU + dM
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS - dO
			*(*int64)(unsafe.Add(a, uint32(l0))) = ec ^ dK
			base.MemoryFill(m, dB, int32(0), int32(64))
			jc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jc + 512
			dD = cv
		} else {
			dD = 0
		}
		ac = dA & 63
		cw = l0 + 32
		bM = dD
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			dE = bM - -64
			if uint32(dE) <= uint32(l2) {
				base.MemoryCopy(m, cw, l1+bM, int32(64))
				c4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
				el = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				em = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				en = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				eo = *(*int64)(unsafe.Add(a, uint32(l0)))
				ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				eq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				aJ = ep ^ eq
				bN = base.I32_wrap_i64(aJ)
				q = 13
				g = 2040
				jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[0])))
				e = 255
				c = 3
				je = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[1])))
				y = 32
				jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				z = 48
				jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				aK = en ^ (eo - (jd ^ je ^ jf ^ jg))
				bO = base.I32_wrap_i64(aK)
				r = 21
				jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[2])))
				s = 5
				ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[3])))
				A = 40
				jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				B = 56
				jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				R = 5
				er = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[2])))
				jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[3])))
				jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[0])))
				js = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[1])))
				aL = er ^ ((es+(jl^(jm^(jn^jo))))*R - (jp ^ (jq ^ (jr ^ js))))
				bP = base.I32_wrap_i64(aL)
				jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[0])))
				ju = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[1])))
				jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				aM = em ^ ((jh^ji^jj^jk+aJ)*R - (jt ^ ju ^ jv ^ jw))
				bQ = base.I32_wrap_i64(aM)
				jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[2])))
				jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[3])))
				jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				et = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[2])))
				jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[3])))
				jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[0])))
				jI = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[1])))
				aN = et ^ ((jB^(jC^(jD^jE))+aK)*R - (jF ^ (jG ^ (jH ^ jI))))
				bR = base.I32_wrap_i64(aN)
				jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[0])))
				jK = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[1])))
				jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				aO = el ^ ((jx^jy^jz^jA+aL)*R - (jJ ^ jK ^ jL ^ jM))
				bS = base.I32_wrap_i64(aO)
				jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[2])))
				jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[3])))
				jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				eu = *(*int64)(unsafe.Add(a, uint32(l0)+80))
				jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[2])))
				jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[3])))
				jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				jX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[0])))
				jY = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[1])))
				aP = eu ^ ((jR^(jS^(jT^jU))+aM)*R - (jV ^ (jW ^ (jX ^ jY))))
				bT = base.I32_wrap_i64(aP)
				jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[0])))
				j0 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[1])))
				j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				aQ = c4 ^ ((jN^jO^jP^jQ+aN)*R - (jZ ^ j0 ^ j1 ^ j2))
				bU = base.I32_wrap_i64(aQ)
				j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[2])))
				j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[3])))
				j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				ev = -6510615555426900571
				ew = ep - (c4 ^ ev)
				c5 = en ^ ew
				ex = c5 + er
				S = -1
				cp = 19
				ey = em - (ex ^ (c5^S)<<(uint(cp)%64))
				c6 = et ^ ey
				ez = el + c6
				cq = 23
				eA = eu - (ez ^ int64(uint64(c6^S)>>(uint(cq)%64)))
				c7 = c4 ^ eA
				c8 = c7 + ew
				j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[2])))
				ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				kd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[0])))
				ke = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[1])))
				aR = c8 ^ ((j7^(j8^(j9^ka))+aO)*R - (kb ^ (kc ^ (kd ^ ke))))
				bV = base.I32_wrap_i64(aR)
				kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[0])))
				kg = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[1])))
				kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				c9 = c5 - (c8 ^ (c7^S)<<(uint(cp)%64))
				aS = (j3^j4^j5^j6+aP)*R - (kf ^ kg ^ kh ^ ki) ^ c9
				bW = base.I32_wrap_i64(aS)
				kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				T = 7
				cr = ex ^ c9
				kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				kt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[0])))
				ku = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[1])))
				aT = cr ^ ((kn^(ko^(kp^kq))+aQ)*T - (kr ^ (ks ^ (kt ^ ku))))
				bX = base.I32_wrap_i64(aT)
				kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[0])))
				kw = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[1])))
				kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				da = cr + ey
				aU = (kj^kk^kl^km+aR)*T - (kv ^ kw ^ kx ^ ky) ^ da
				bY = base.I32_wrap_i64(aU)
				kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				db = c6 - (da ^ int64(uint64(cr^S)>>(uint(cq)%64)))
				kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				kJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[0])))
				kK = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[1])))
				aV = db ^ ((kD^(kE^(kF^kG))+aS)*T - (kH ^ (kI ^ (kJ ^ kK))))
				bZ = base.I32_wrap_i64(aV)
				kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[0])))
				kM = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[1])))
				kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				dc = db ^ ez
				aW = (kz^kA^kB^kC+aT)*T - (kL ^ kM ^ kN ^ kO) ^ dc
				b0 = base.I32_wrap_i64(aW)
				kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				dd = dc + eA
				kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[2])))
				kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[3])))
				kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				kZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[0])))
				k0 = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[1])))
				aX = dd ^ ((kT^(kU^(kV^kW))+aU)*T - (kX ^ (kY ^ (kZ ^ k0))))
				b1 = base.I32_wrap_i64(aX)
				k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[0])))
				k2 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[1])))
				k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				eB = 81985529216486895
				de = c7 - (dd ^ eB)
				aY = (kP^kQ^kR^kS+aV)*T - (k1 ^ k2 ^ k3 ^ k4) ^ de
				b2 = base.I32_wrap_i64(aY)
				k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[2])))
				k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[3])))
				k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				eC = c8 - (de ^ ev)
				df = eC ^ c9
				eD = cr + df
				eE = da - (eD ^ (df^S)<<(uint(cp)%64))
				dg = db ^ eE
				eF = dg + dc
				eG = dd - (eF ^ int64(uint64(dg^S)>>(uint(cq)%64)))
				dh = de ^ eG
				di = dh + eC
				k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[3])))
				ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[0])))
				lg = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[1])))
				aZ = di ^ ((k9^(la^(lb^lc))+aW)*T - (ld ^ (le ^ (lf ^ lg))))
				b3 = base.I32_wrap_i64(aZ)
				lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[0])))
				li = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[1])))
				lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				dj = df - (di ^ (dh^S)<<(uint(cp)%64))
				a0 = (k5^k6^k7^k8+aX)*T - (lh ^ li ^ lj ^ lk) ^ dj
				b4 = base.I32_wrap_i64(a0)
				ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[3])))
				ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				aa = 9
				cs = eD ^ dj
				lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[2])))
				ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[3])))
				lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[0])))
				lw = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[1])))
				a1 = cs ^ ((lp^(lq^(lr^ls))+aY)*aa - (lt ^ (lu ^ (lv ^ lw))))
				b5 = base.I32_wrap_i64(a1)
				lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[0])))
				ly = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[1])))
				lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				dk = cs + eE
				a2 = (ll^lm^ln^lo+aZ)*aa - (lx ^ ly ^ lz ^ lA) ^ dk
				b6 = base.I32_wrap_i64(a2)
				lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[3])))
				lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				dl = dg - (dk ^ int64(uint64(cs^S)>>(uint(cq)%64)))
				lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[3])))
				lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[0])))
				lM = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[1])))
				a3 = dl ^ ((lF^(lG^(lH^lI))+a0)*aa - (lJ ^ (lK ^ (lL ^ lM))))
				b7 = base.I32_wrap_i64(a3)
				lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[0])))
				lO = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[1])))
				lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				dm = eF ^ dl
				a4 = (lB^lC^lD^lE+a1)*aa - (lN ^ lO ^ lP ^ lQ) ^ dm
				b8 = base.I32_wrap_i64(a4)
				lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[3])))
				lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				dn = dm + eG
				lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[2])))
				lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[3])))
				lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				l3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[0])))
				l5 = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[1])))
				a5 = dn ^ ((lV^(lW^(lX^lY))+a2)*aa - (lZ ^ (l3 ^ (l4 ^ l5))))
				b9 = base.I32_wrap_i64(a5)
				l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[0])))
				l7 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[1])))
				l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				eH = dh - (dn ^ eB)
				a6 = (lR^lS^lT^lU+a3)*aa - (l6 ^ l7 ^ l8 ^ l9) ^ eH
				ca = base.I32_wrap_i64(a6)
				ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[2])))
				mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[3])))
				mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
				mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
				mg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[2])))
				mh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[3])))
				mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
				mj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
				mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[0])))
				ml = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[1])))
				e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
				do = a6
				eI = cs
				eJ = di
				eK = dm
				dp = eH
				dq = (me^(mf^(mg^mh))+a4)*aa - (mi ^ (mj ^ (mk ^ ml)))
				eL = dk
				eM = dl
				eN = dn
				eO = dj
				eP = ma ^ mb ^ mc ^ md + a5
				dF = e1 & 1
				for {
					C--
					if C < 0 {
						C = base.StepsOut(m, C)
					}
					eQ = eP * 9
					if dF&1 != 0 {
						eR = eJ - (dp ^ -6510615555426900571)
						dr = eR ^ eO
						eS = eI + dr
						ct = -1
						eT = 19
						eU = eL - (eS ^ (dr^ct)<<(uint(eT)%64))
						ds = eU ^ eM
						eV = ds + eK
						eW = 23
						eX = eN - (eV ^ int64(uint64(ds^ct)>>(uint(eW)%64)))
						dt = dp ^ eX
						du = dt + eR
						a7 = dq ^ du
						cb = base.I32_wrap_i64(a7)
						G = 13
						t = 2040
						mm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(G)%32))&t)+uint32(_consts[0])))
						k = 255
						i = 3
						mn = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[1])))
						U = 32
						mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						V = 48
						mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						dv = dr - (du ^ (dt^ct)<<(uint(eT)%64))
						a8 = eQ - (mm ^ mn ^ mo ^ mp) ^ dv
						cc = base.I32_wrap_i64(a8)
						H = 21
						mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[2])))
						I = 5
						mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[3])))
						W = 40
						ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						X = 56
						mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						ab = 9
						cu = eS ^ dv
						mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						mv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						mw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[2])))
						mx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[3])))
						my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						mz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[0])))
						mB = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[1])))
						a9 = cu ^ ((mu^(mv^(mw^mx))+do)*ab - (my ^ (mz ^ (mA ^ mB))))
						cd = base.I32_wrap_i64(a9)
						mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[0])))
						mD = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[1])))
						mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						dw = cu + eU
						ba = (mq^mr^ms^mt+a7)*ab - (mC ^ mD ^ mE ^ mF) ^ dw
						ce = base.I32_wrap_i64(ba)
						mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[2])))
						mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[3])))
						mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						dx = ds - (dw ^ int64(uint64(cu^ct)>>(uint(eW)%64)))
						mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						mL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						mM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[2])))
						mN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[3])))
						mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						mP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[0])))
						mR = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[1])))
						bb = dx ^ ((mK^(mL^(mM^mN))+a8)*ab - (mO ^ (mP ^ (mQ ^ mR))))
						cf = base.I32_wrap_i64(bb)
						mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[0])))
						mT = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[1])))
						mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						dy = eV ^ dx
						bc = (mG^mH^mI^mJ+a9)*ab - (mS ^ mT ^ mU ^ mV) ^ dy
						cg = base.I32_wrap_i64(bc)
						mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[2])))
						mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[3])))
						mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						dz = dy + eX
						m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						m1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						m2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[2])))
						m3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[3])))
						m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						m5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[0])))
						m7 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[1])))
						bd = dz ^ ((m0^(m1^(m2^m3))+ba)*ab - (m4 ^ (m5 ^ (m6 ^ m7))))
						ch = base.I32_wrap_i64(bd)
						m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[0])))
						m9 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[1])))
						na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						eY = dt - (dz ^ 81985529216486895)
						be = (mW^mX^mY^mZ+bb)*ab - (m8 ^ m9 ^ na ^ nb) ^ eY
						ci = base.I32_wrap_i64(be)
						nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[2])))
						nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[3])))
						ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
						nh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
						ni = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[2])))
						nj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[3])))
						nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
						nl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
						nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[0])))
						nn = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[1])))
						do = be
						eI = cu
						eJ = du
						eK = dy
						dp = eY
						dq = (ng^(nh^(ni^nj))+bc)*ab - (nk ^ (nl ^ (nm ^ nn)))
						eL = dw
						eM = dx
						eN = dz
						eO = dv
						eP = nc ^ nd ^ ne ^ nf + bd
						dF = 0
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq + eq
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do - es
				*(*int64)(unsafe.Add(a, uint32(l0))) = eQ ^ eo
				no = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = no + 512
				bM = dE
				continue
			}
			break
			break
		}
		dG = 64 - ac
		if dG != 0 {
			base.MemoryFill(m, ac+cw, int32(0), dG)
		} else {
		}
		if ac == 0 {
			cx = ac
		} else {
			base.MemoryCopy(m, cw, l1+bM, ac)
			cx = ac
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cx
	m.StepsLeft = C
	return
}
func Fn4076(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, cy, dS, dT, dU, dV, dW, dX, ad, e4, e5, u, e6, v, e7 int64
	var ae, e8, e9, w, fa, x, fb, J, dY, dZ, fc, fd, fe, ff, fg, fh int64
	var fi, fj, af, fk, fl, fm, fn, ag, fo, fp, fq, fr, d0, fs, ft, fu int64
	var fv, fw, fx, fy, fz, ah, fA, fB, fC, fD, ai, fE, fF, fG, fH, d1 int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, aj, fQ, fR, fS, fT, ak, fU, fV int64
	var fW, fX, d2, d3, cz, d4, K, ck, d5, cA, d6, cl, d7, cB, cC, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, cm, ge, gf, gg, gh, gi, gj, gk, gl, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, cF, gv, gw, gx, gy, gz, gA, gB, gC int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, cH, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var d9, cJ, ea, eb, cK, ec, ed, cL, cM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, cn, hh, hi int64
	var hj, hk, hl, hm, hn, ho, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, cP, hx, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, cR, hN, hO, hP, hQ, hR, hS, hT, hU, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cS, cT, ef, eg, cU, eh, ei, ej, ek, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, cp, ik, il, im, in, io, ip int64
	var iq, ir, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, c1, iA, iB int64
	var iC, iD, iE, iF, iG, iH, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, c3, iQ, iR, iS, iT, iU, iV, iW, iX, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ew, ex, de, ey, S, cq, ez, df, eA int64
	var cr, eB, dg, dh, ki, kj, kk, kl, km, kn, ko, kp, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, cs, ky, kz, kA, kB, kC, kD, kE int64
	var kF, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, dk, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var dm, k4, k5, k6, k7, k8, k9, la, lb, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, eD, do, eE, eF, dp, eG, eH, dq, dr, lk, ll int64
	var lm, ln, lo, lp, lq, lr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, ct, lA, lB, lC, lD, lE, lF, lG, lH, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, du, lQ, lR, lS, lT, lU, lV, lW, lX, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, dw, l7, l8, l9, ma, mb int64
	var mc, md, me, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, dx, dy, eJ, eK, dz, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, cv, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, dG, mT, mU, mV, mW, mX, mY, mZ, m0, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, dI, m9, na, nb, nc, nd, ne, nf, ng, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = e3 + base.I64_extend_i32_u(cw)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK != 0 {
		dL = 8 - dK
		if dL != 0 {
			base.MemoryFill(m, cx+bh, int32(0), dL)
		} else {
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	} else {
		bf = cx
	}
	dN = bf + bh
	if 57 <= uint32(bf) {
		dO = 64 - bf
		if dO != 0 {
			base.MemoryFill(m, dN, int32(0), dO)
		} else {
		}
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		dS = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dW ^ dX
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[0])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[1])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		ae = dU ^ (dV - (e4 ^ e5 ^ e6 ^ e7))
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[2])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[3])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		J = 5
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[2])))
		ff = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fj = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[1])))
		af = dY ^ ((dZ+(fc^(fd^(fe^ff))))*J - (fg ^ (fh ^ (fi ^ fj))))
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[1])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		ag = dT ^ ((e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn))
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[2])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[2])))
		fv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fz = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[1])))
		ah = d0 ^ ((fs^(ft^(fu^fv))+ae)*J - (fw ^ (fx ^ (fy ^ fz))))
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[1])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		ai = dS ^ ((fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD))
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[2])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[2])))
		fL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fP = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[1])))
		aj = d1 ^ ((fI^(fJ^(fK^fL))+ag)*J - (fM ^ (fN ^ (fO ^ fP))))
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[1])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		ak = cy ^ ((fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT))
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[2])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[3])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		d2 = -6510615555426900571
		d3 = dW - (cy ^ d2)
		cz = dU ^ d3
		d4 = dY + cz
		K = -1
		ck = 19
		d5 = dT - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d0 ^ d5
		d6 = dS + cA
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = cy ^ d7
		cC = cB + d3
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[2])))
		f1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[3])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f5 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[1])))
		al = cC ^ ((fY^(fZ^(f0^f1))+ai)*J - (f2 ^ (f3 ^ (f4 ^ f5))))
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[1])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		L = 7
		cm = cD ^ d4
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gl = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[1])))
		an = cm ^ ((ge^(gf^(gg^gh))+ak)*L - (gi ^ (gj ^ (gk ^ gl))))
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[1])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gC = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[1])))
		ap = cF ^ ((gv^(gw^(gx^gy))+am)*L - (gz ^ (gA ^ (gB ^ gC))))
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[1])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		cH = cG + d7
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gS = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[1])))
		ar = cH ^ ((gL^(gM^(gN^gO))+ao)*L - (gP ^ (gQ ^ (gR ^ gS))))
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[1])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[2])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[3])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cm + cJ
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = cF ^ eb
		ec = cG + cK
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = cI ^ ed
		cM = cL + d9
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[2])))
		g4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[3])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[0])))
		g8 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[1])))
		at = cM ^ ((g1^(g2^(g3^g4))+aq)*L - (g5 ^ (g6 ^ (g7 ^ g8))))
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[0])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[1])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[2])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		Y = 9
		cn = cN ^ ea
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[2])))
		hk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[0])))
		ho = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[1])))
		av = cn ^ ((hh^(hi^(hj^hk))+as)*Y - (hl ^ (hm ^ (hn ^ ho))))
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[1])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cO = eb + cn
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[2])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[2])))
		hA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hE = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[1])))
		ax = cP ^ ((hx^(hy^(hz^hA))+au)*Y - (hB ^ (hC ^ (hD ^ hE))))
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[1])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[2])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		cR = cQ + ed
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[2])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[3])))
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hU = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[1])))
		az = cR ^ ((hN^(hO^(hP^hQ))+aw)*Y - (hR ^ (hS ^ (hT ^ hU))))
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[1])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[2])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[3])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[1])))
		h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[2])))
		h6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[3])))
		h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[3])))
		h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[0])))
		ia = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[1])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		cS = aA
		cT = ee
		ef = cQ
		eg = cN
		cU = (h3^(h4^(h5^h6))+ay)*Y - (h7 ^ (h8 ^ (h9 ^ ia)))
		eh = cM
		ei = cO
		ej = cn
		ek = cP
		el = cR
		em = hZ ^ h0 ^ h1 ^ h2 + az
		dP = e1 & 1
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 != 0 {
				eo = eh - (cT ^ -6510615555426900571)
				cV = eo ^ eg
				ep = ej + cV
				co = -1
				eq = 19
				er = ei - (ep ^ (cV^co)<<(uint(eq)%64))
				cW = er ^ ek
				es = cW + ef
				et = 23
				eu = el - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
				cX = cT ^ eu
				cY = cX + eo
				aB = cU ^ cY
				bG = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[0])))
				j = 255
				h = 3
				ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[1])))
				N = 32
				id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				O = 48
				ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
				aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
				bH = base.I32_wrap_i64(aC)
				E = 21
				ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[2])))
				F = 5
				ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[3])))
				P = 40
				ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				Q = 56
				ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				Z = 9
				cp = cZ ^ ep
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[2])))
				in = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[3])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[0])))
				ir = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[1])))
				aD = cp ^ ((ik^(il^(im^in))+cS)*Z - (io ^ (ip ^ (iq ^ ir))))
				bI = base.I32_wrap_i64(aD)
				is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[0])))
				it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[1])))
				iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				c0 = cp + er
				aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
				bJ = base.I32_wrap_i64(aE)
				iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[2])))
				ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[3])))
				iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[2])))
				iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[3])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[0])))
				iH = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[1])))
				aF = c1 ^ ((iA^(iB^(iC^iD))+aC)*Z - (iE ^ (iF ^ (iG ^ iH))))
				bK = base.I32_wrap_i64(aF)
				iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[0])))
				iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[1])))
				iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				c2 = es ^ c1
				aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
				bL = base.I32_wrap_i64(aG)
				iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[2])))
				iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[3])))
				iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				c3 = c2 + eu
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[2])))
				iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[3])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[0])))
				iX = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[1])))
				aH = c3 ^ ((iQ^(iR^(iS^iT))+aE)*Z - (iU ^ (iV ^ (iW ^ iX))))
				bM = base.I32_wrap_i64(aH)
				iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[0])))
				iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[1])))
				i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				ev = cX - (c3 ^ 81985529216486895)
				aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
				bN = base.I32_wrap_i64(aI)
				i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[2])))
				i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[3])))
				i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[1])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[2])))
				i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[3])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[3])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
				jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[0])))
				jd = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[1])))
				cS = aI
				cT = ev
				ef = c2
				eg = cZ
				cU = (i6^(i7^(i8^i9))+aG)*Z - (ja ^ (jb ^ (jc ^ jd)))
				eh = cY
				ei = c0
				ej = cp
				ek = c1
				el = c3
				em = i2 ^ i3 ^ i4 ^ i5 + aH
				dP = 0
				continue
			}
			break
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = aa
		c5 = aa
		c6 = aa
		c7 = aa
		c8 = aa
		c9 = aa
		da = en ^ dV
		db = cU + dX
		dc = cS - dZ
		dd = aa
	} else {
		dQ = 56 - bf
		if dQ != 0 {
			base.MemoryFill(m, dN, int32(0), dQ)
		} else {
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		c4 = ji
		c5 = jf
		c6 = je
		c7 = jg
		c8 = jh
		c9 = jj
		da = jm
		db = jk
		dc = jl
		dd = jn
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = c9 ^ db
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[0])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[1])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	aK = da - (jo ^ jp ^ jq ^ jr) ^ c4
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[2])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[3])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	jx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[2])))
	jz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[3])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jD = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[1])))
	aL = (jw^(jx^(jy^jz))+dc)*R - (jA ^ (jB ^ (jC ^ jD))) ^ c8
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[1])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c7
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[2])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[3])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	jN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[2])))
	jP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[3])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jT = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[1])))
	aN = (jM^(jN^(jO^jP))+aK)*R - (jQ ^ (jR ^ (jS ^ jT))) ^ c5
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[1])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c6
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[2])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[3])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	j3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[2])))
	j5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[3])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[0])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[1])))
	aP = (j2^(j3^(j4^j5))+aM)*R - (j6 ^ (j7 ^ (j8 ^ j9))) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[1])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[3])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	ew = -6510615555426900571
	ex = c9 - (bg ^ ew)
	de = c4 ^ ex
	ey = c8 + de
	S = -1
	cq = 19
	ez = c7 - (ey ^ (de^S)<<(uint(cq)%64))
	df = c5 ^ ez
	eA = c6 + df
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = bg ^ eB
	dh = dg + ex
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	kj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[3])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kp = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[1])))
	aR = dh ^ ((ki^(kj^(kk^kl))+aO)*R - (km ^ (kn ^ (ko ^ kp))))
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[1])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[3])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	T = 7
	cs = di ^ ey
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	kz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[3])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kF = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[1])))
	aT = cs ^ ((ky^(kz^(kA^kB))+aQ)*T - (kC ^ (kD ^ (kE ^ kF))))
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[1])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[3])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	kP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[2])))
	kR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[3])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kV = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[1])))
	aV = dk ^ ((kO^(kP^(kQ^kR))+aS)*T - (kS ^ (kT ^ (kU ^ kV))))
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[1])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[2])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[3])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	dm = dl + eB
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	k5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[2])))
	k7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[3])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lb = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[1])))
	aX = dm ^ ((k4^(k5^(k6^k7))+aU)*T - (k8 ^ (k9 ^ (la ^ lb))))
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[0])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[1])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[2])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[3])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = cs + do
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = dk ^ eF
	eG = dl + dp
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = dn ^ eH
	dr = dq + eD
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	ll = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[2])))
	ln = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[3])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lr = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[1])))
	aZ = dr ^ ((lk^(ll^(lm^ln))+aW)*T - (lo ^ (lp ^ (lq ^ lr))))
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[1])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[2])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[3])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	ab = 9
	ct = ds ^ eE
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	lB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[2])))
	lD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[3])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lH = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[1])))
	a1 = ct ^ ((lA^(lB^(lC^lD))+aY)*ab - (lE ^ (lF ^ (lG ^ lH))))
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[1])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	dt = eF + ct
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[2])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[3])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	lR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[2])))
	lT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[3])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lX = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[1])))
	a3 = du ^ ((lQ^(lR^(lS^lT))+a0)*ab - (lU ^ (lV ^ (lW ^ lX))))
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[1])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[2])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[3])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	dw = dv + eH
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[2])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[3])))
	mb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[0])))
	me = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[1])))
	a5 = dw ^ ((l7^(l8^(l9^ma))+a2)*ab - (mb ^ (mc ^ (md ^ me))))
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[0])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[1])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[2])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[3])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[1])))
	mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[2])))
	mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[3])))
	mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[3])))
	ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	mt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[0])))
	mu = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[1])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dx = a6
	dy = eI
	eJ = dv
	eK = ds
	dz = (mn^(mo^(mp^mq))+a4)*ab - (mr ^ (ms ^ (mt ^ mu)))
	eL = dr
	eM = dt
	eN = ct
	eO = du
	eP = dw
	eQ = mj ^ mk ^ ml ^ mm + a5
	dR = e2 & 1
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 != 0 {
			eS = eL - (dy ^ -6510615555426900571)
			dA = eS ^ eK
			eT = eN + dA
			cu = -1
			eU = 19
			eV = eM - (eT ^ (dA^cu)<<(uint(eU)%64))
			dB = eV ^ eO
			eW = dB + eJ
			eX = 23
			eY = eP - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
			dC = dy ^ eY
			dD = dC + eS
			a7 = dz ^ dD
			cc = base.I32_wrap_i64(a7)
			G = 13
			t = 2040
			mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[0])))
			k = 255
			i = 3
			mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[1])))
			U = 32
			mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			V = 48
			my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
			a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
			cd = base.I32_wrap_i64(a8)
			H = 21
			mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[2])))
			I = 5
			mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[3])))
			W = 40
			mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			X = 56
			mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			ac = 9
			cv = dE ^ eT
			mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[2])))
			mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[3])))
			mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			mJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[0])))
			mK = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[1])))
			a9 = cv ^ ((mD^(mE^(mF^mG))+dx)*ac - (mH ^ (mI ^ (mJ ^ mK))))
			ce = base.I32_wrap_i64(a9)
			mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[0])))
			mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[1])))
			mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			dF = cv + eV
			ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
			cf = base.I32_wrap_i64(ba)
			mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[2])))
			mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[3])))
			mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
			mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[2])))
			mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[3])))
			mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			mZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[0])))
			m0 = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[1])))
			bb = dG ^ ((mT^(mU^(mV^mW))+a8)*ac - (mX ^ (mY ^ (mZ ^ m0))))
			cg = base.I32_wrap_i64(bb)
			m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[0])))
			m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[1])))
			m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			dH = eW ^ dG
			bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
			ch = base.I32_wrap_i64(bc)
			m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[2])))
			m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[3])))
			m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			dI = dH + eY
			m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[2])))
			nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[3])))
			nd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			nf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[0])))
			ng = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[1])))
			bd = dI ^ ((m9^(na^(nb^nc))+ba)*ac - (nd ^ (ne ^ (nf ^ ng))))
			ci = base.I32_wrap_i64(bd)
			nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[0])))
			ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[1])))
			nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			eZ = dC - (dI ^ 81985529216486895)
			be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
			cj = base.I32_wrap_i64(be)
			nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[2])))
			nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[3])))
			nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			np = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[1])))
			nq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
			nr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[2])))
			ns = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[3])))
			nt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[3])))
			nu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
			nv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[0])))
			nw = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[1])))
			dx = be
			dy = eZ
			eJ = dH
			eK = dE
			dz = (np^(nq^(nr^ns))+bc)*ac - (nt ^ (nu ^ (nv ^ nw)))
			eL = dD
			eM = dF
			eN = cv
			eO = dG
			eP = dI
			eQ = nl ^ nm ^ nn ^ no + bd
			dR = 0
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz + db
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ da
	m.StepsLeft = C
	return
}
func Fn4844(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dK, g1, V, dL, dM, b, B, aN, n, y, K, z, am, u, L, cr int32
	var dN, dO, an, W, cs, ct, g2, dP, cu, cv, dQ, dR, s, C, D, X int32
	var Y, g3, dS, g4, cw, d, cx, aO, i, dT, g5, aP, ao, g6, g7, g8 int32
	var g9, cy, aQ, ha, hb, hc, cz, aR, hd, aS, he, cA, cB, cC, dU, cD int32
	var cE, cF, cG, dV, ap, aT, dW, aU, cH, dX, Z, cI, dY, hf, aV, hg int32
	var cJ, hh, cK, hi, hj, hk, aW, hl, cL, hm, aX, dZ, hn, d0, d1, d2 int32
	var cM, cN, aY, cO, cP, aq, cQ, cR, d3, d4, ho, hp, ar, aZ, d5, hq int32
	var as, hr, aa, cS, E, A, F, cT, cU, d6, a0, d7, hs, d8, a1, ht int32
	var d9, ea, ab, cV, hu, eb, ec, ed, ee, ef, cW, a2, cX, cY, eg, eh int32
	var cZ, ei, ej, ek, el, em, en, hv, eo, ep, hw, hx, hy, at, au, hz int32
	var eq, hA, c0, q, er, e, o, es, hB, hC, hD, ac, hE, av, hF, aw int32
	var hG, et, hH, ad, hI, eu, c1, ev, hJ, c2, hK, ew, p, v, c3, hL int32
	var a3, hM, a4, hN, ex, hO, ax, hP, a5, hQ, a6, ey, hR, a7, N, a8 int32
	var ae, a9, ba, ez, hS, eA, hT, bb, ay, eB, hU, c4, eC, G, eD, eE int32
	var az, bc, bd, be, bf, bg, bh, eF, hV, eG, hW, hX, hY, c5, bi, bj int32
	var eH, hZ, O, bk, H, eI, eJ, eK, eL, eM, eN, eO, bl, c6, g, eP int32
	var aA, eQ, h0, eR, bm, h1, h2, h3, w, P, bn, af, bo, bp, h4, h5 int32
	var eS, bq, h6, h7, eT, eU, eV, h8, eW, br, h9, ia, eX, eY, ib, eZ int32
	var ic, e0, bs, ag, bt, bu, bv, bw, c7, id, e1, bx, ie, ig, e2, c8 int32
	var ih, e3, e4, e5, ii, e6, ij, e7, ik, il, im, c9, by, bz, e8, e9 int32
	var in, da, db, bA, dc, dd, de, aB, fa, fb, df, io, fc, bB, ip, iq int32
	var fd, bC, fe, ff, ir, fg, dg, dh, is, fh, it, fi, iu, fj, iv, fk int32
	var bD, iw, ix, iy, Q, R, fl, fm, iz, di, ah, iA, f, r, fn, fo int32
	var fp, bE, iB, iC, t, dj, bF, iD, dk, iE, dl, iF, bG, iG, x, S int32
	var bH, bI, iH, bJ, fq, iI, ai, bK, bL, iJ, iK, fr, bM, iL, iM, fs int32
	var ft, fu, iN, fv, bN, iO, iP, fw, fx, iQ, fy, iR, fz, bO, aC, fA int32
	var iS, dm, fB, bP, aj, bQ, bR, bS, bT, dn, iT, fC, bU, iU, iV, fD int32
	var do, iW, fE, fF, fG, iX, fH, iY, fI, iZ, i0, i1, dp, bV, bW, fJ int32
	var fK, i2, dq, dr, bX, ds, dt, du, aD, fL, fM, dv, i3, fN, bY, i4 int32
	var i5, fO, bZ, fP, fQ, i6, fR, dw, dx, i7, fS, i8, fT, i9, fU, b0 int32
	var I, ja, jb, fV, b1, jc, jd, je, fW, dy, jf, fX, jg, fY, jh, fZ int32
	var ji, f0, b2, jj, jk, jl, T, U, f1, f2, jm, dz, ak, jn, jo, l int32
	var jp, jq, jr, js, jt, f3, ju, f4, jv, jw, J, f5, jx, aE, b3, b4 int32
	var jy, f6, aF, aG, aH, aI, aJ, aK, aL, dA, dB, dC, dD, jz, h, b5 int32
	var k, j, b6, b7, f7, f8, dE, f9, b8, al, ga, gb, gc, gd, jA, ge int32
	var jB, gf, gg, gh, gi, jC, jD, jE, jF, gj, jG, jH, jI, gk, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, gl, jS, jT, jU, jV, jW, jX, jY, gm int32
	var gn, gp, gq, jZ, j0, j1, j2, gr, j3, j4, gs, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, gt, kd, ke, kf, kg, kh, ki, kj, gu, gv, kk, dF, dG int32
	var gw, gx, gy, kl, dH, km, gz, kn, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, ko, b9, ca, cb, cc, cd, aM, ce, gN, cf, kp int32
	var kq, gO, kr, gP, gQ, gR, gS, gT, gU, cg, ch, ci, cj, ck, cl, cm int32
	var cn, dI, co, gV, cp, gW, gX, ks, gY, kt, dJ, cq, ku, kv, kw int32
	var gZ, g0, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK float64
	dK = 0
	gZ = 0
	g1 = m.G0
	V = g1 - 3440
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+3432)) = gZ
	*(*int64)(unsafe.Add(a, uint32(V)+3424)) = gZ
	dL = V + 16
	dM = V + 3216
	b = l0
	B = -2
	aN = dL
	n = V
	y = dK
	K = dM
	z = dM
	am = 200
	u = l0 + 40
	L = dK
	cr = dL
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(y)
	if uint32(z+am-1) <= uint32(K) {
		goto bj
	}
	s = aN
	C = K
	D = z
	X = am
	Y = cr
bk:
	if y == 16 {
		gP = B
		gQ = s
		gR = n
		gS = C
		gT = D
		gU = L
		goto am
	}
	g0 = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if g0&771450936318 != 0 {
		aF = b
		aG = B
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))))
	if B != -2 {
		J = B
		goto O
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = g4
	cx = dS
	aO = dS
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if cw <= 1 {
		goto bl
	}
	if cw != 2 {
		eL = d
		goto ao
	}
	eM = d
bm:
	eN = eM
	eO = 1
bn:
	bl = eN
	c6 = eO
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c6 == 0 {
		goto bo
	}
	f = bl
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(r) <= 223 {
		goto bp
	}
	if uint32(r) <= 239 {
		goto bq
	}
	if r == 240 {
		goto br
	}
	if uint32(r) < 244 {
		goto bs
	}
	if r != 244 {
		goto aq
	}
	bF = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	iD = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -112 <= iD {
		I = bF
		goto k
	}
	bJ = bF
ar:
	fq = f + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	iI = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -64 <= iI {
		b0 = bJ
		goto P
	}
	bO = bJ
	aC = fq
Q:
	fA = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	iS = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	if -64 <= iS {
		b0 = bO
		goto P
	}
	dm = fA
as:
	fB = dm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	f = fB
	goto F
at:
	if co != -2 {
		goto bt
	}
bu:
	dJ = gV - dI<<4
	cq = gW - dI
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cn != cq {
		goto bw
	}
	if cp+3216 != cn {
		goto bx
	}
by:
	m.G0 = cp + 3440
	m.StepsLeft = c
	return gX
G:
	cn = cl
	dI = cg
	co = ch
	gV = ci
	cp = cj
	gW = ck
	gX = cm
	goto at
am:
	cg = 0
	ch = gP
	ci = gQ
	cj = gR
	ck = gS
	cl = gT
	cm = gU
	goto G
H:
	ce = ca
	gN = cc
	cf = cd
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cf == aM {
		goto bA
	}
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[5]))))
	m.StepsLeft = c - 1
	Fn4847(m, kp, ce)
	a = m.M
	c = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto d
	}
	gO = cf - 1
	kr = int32(*(*int8)(unsafe.Add(a, uint32(gO))))
	ce = ce - 16
	gN = kr
	cf = gO
	goto bz
h:
	gM = b6 - al
	ko = int32(*(*int8)(unsafe.Add(a, uint32(gM))))
	b9 = b5
	ca = k - al<<4
	cb = j
	cc = ko
	cd = gM
	aM = b7
	goto H
au:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = gL
	goto h
bB:
	gL = 1
	goto au
av:
	goto bB
aw:
	b = gA
	B = gB
	aN = gK
	n = gC
	y = gD
	K = gE + 1
	z = gF
	am = gG
	u = gH
	L = gI
	cr = gJ
	goto bi
f:
	dG = k - al<<4
	kI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = kJ
	gw = b6 - al
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[6]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[7]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[8]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 21806208
bC:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	gA = h
	gB = b5
	gC = j
	gD = kn
	gE = gw
	gF = b7
	gG = f7
	gH = f8
	gI = dE
	gJ = f9
	gK = dG + 16
	goto aw
R:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dF
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(j))) = 24013224
	dF = 7
	goto R
bD:
	cn = W
	dI = 0
	co = B
	gV = dR
	cp = n
	gW = dQ
	gX = 1
	goto at
az:
	gu = 2
	gv = 0
	kk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if kk != 0 {
		cg = gv
		ch = B
		ci = aN
		cj = n
		ck = K
		cl = z
		cm = gu
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	cg = gv
	ch = B
	ci = aN
	cj = n
	ck = K
	cl = z
	cm = gu
	goto G
bj:
	if 9999 < am {
		goto az
	}
	dN = 10000
	dO = am << 1
	if dN <= dO {
		goto bE
	}
	an = dO
bF:
	m.StepsLeft = c - 1
	W = Fn26300(m, an*17+15)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto az
	}
	cs = K - z
	ct = cs + 1
	if ct != 0 {
		goto bG
	}
bH:
	g2 = base.I32_div_s(an+15, int32(16))
	dP = 4
	cu = W + g2<<(uint(dP)%32)
	cv = ct << (uint(dP) % 32)
	if cv != 0 {
		goto bI
	}
bJ:
	if n+3216 != z {
		goto bK
	}
bL:
	dQ = W + cs
	dR = cu + cv - 16
	if an-1 <= cs {
		goto bD
	}
	s = dR
	C = dQ
	D = W
	X = an
	Y = cu
	goto bk
bE:
	an = dN
	goto bF
bG:
	base.MemoryCopy(m, W, z, ct)
	goto bH
bI:
	base.MemoryCopy(m, cu, cr, cv)
	goto bJ
bK:
	m.StepsLeft = c - 1
	Fn26301(m, z)
	a = m.M
	c = m.StepsLeft
	goto bL
bM:
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if kj != 0 {
		b9 = aG
		ca = aH
		cb = aI
		cc = aJ
		cd = aK
		aM = aL
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = 4
	b9 = aG
	ca = aH
	cb = aI
	cc = aJ
	cd = aK
	aM = aL
	goto H
aA:
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[9]))))
	ga = s + (1-al)<<4
	kC = *(*int64)(unsafe.Add(a, uint32(ga)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(j))) = kD
	gb = 2
	switch b8 - gb {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		goto f
	case 4, 12:
		gL = gb
		goto au
	case 5:
		goto bQ
	case 7:
		goto bR
	case 8:
		goto bS
	case 9:
		goto bT
	case 10:
		goto bU
	case 13:
		goto bV
	case 15:
		goto bW
	case 16:
		goto bX
	}
N:
	if g0&328041767937 != 0 {
		goto bM
	}
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10]))))
	h = aF
	b5 = aG
	k = aH
	j = aI
	b6 = aK
	b7 = aL
	f7 = dA
	f8 = dB
	dE = dC
	f9 = dD
	b8 = jz
	goto aA
O:
	if J <= 0 {
		goto bY
	}
	if J == 256 {
		goto bZ
	}
	if 266 < uint32(J) {
		aE = J
		b3 = 2
		goto aB
	}
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[11]))))
	aE = J
	b3 = jx
aB:
	b4 = g3 + b3
	if 26 < uint32(b4) {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[8]))))
	if b3 != jy {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[12]))))
	if b4 != 20 {
		goto b0
	}
	h = b
	b5 = aE
	k = s
	j = n
	b6 = C
	b7 = D
	f7 = X
	f8 = u
	dE = L
	f9 = Y
	b8 = 0 - f6
	goto aA
e:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jp != 3204 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 3205 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 3206 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 3207 {
		goto I
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if jt == 0 {
		goto aC
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	ju = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = ju - 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	if f4 != 0 {
		goto aC
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	Fn9527(m, jv)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto d
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+3432)) = 0
	J = l
	goto O
B:
	m.StepsLeft = c - 1
	kK = Fn12012(m, d, 0)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = kK
	l = 262
	goto e
g:
	l = 266
	goto e
ao:
	eN = eL
	eO = 0
	goto bn
aD:
	e = er
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) <= 193 {
		goto b1
	}
	if uint32(o) <= 237 {
		goto b2
	}
	if 240 < uint32(o) {
		goto b3
	}
	if o == 240 {
		goto b4
	}
b5:
	aw = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	hG = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hG {
		H = aw
		goto l
	}
	bb = aw
	ay = aw
S:
	eB = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	hU = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	if -64 <= hU {
		bk = bb
		goto T
	}
	c4 = eB
aE:
	eC = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	e = eC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	goto m
C:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hu = base.B2i32(cV == 45)
	if cV == 45 {
		goto b6
	}
	eb = 0
b7:
	ec = eb - d + ab
	if uint32(ec) < 10 {
		goto aF
	}
	if ec != 10 {
		goto aG
	}
	ed = d + hu
	ee = 8952965
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ef == 0 {
		goto b8
	}
	cW = ed + 1
	a2 = ee
	cX = 9
	cY = ef
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = 0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(cX == eg)|(base.B2i32(cY != eh)|base.B2i32(eh == eg)) != 0 {
		ek = a2
		el = cY
		goto ca
	}
	cZ = 1
	ei = a2 + cZ
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if ej != 0 {
		cW = cW + cZ
		a2 = ei
		cX = cX - cZ
		cY = ej
		goto b9
	}
	ek = ei
	el = 0
ca:
	em = ek
	en = el
cb:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	eo = en - hv
	if eo < 0 {
		goto aF
	}
	ep = 0
	if base.B2i32(eo == ep)&base.B2i32(cV == 45) == ep {
		goto aG
	}
aF:
	m.StepsLeft = c - 1
	hw = Fn26271(m, d, 0, 10)
	a = m.M
	c = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hw
	l = 261
	goto e
aH:
	if d9 != 0 {
		goto p
	}
	ab = ea
	goto C
V:
	d6 = F + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if uint32(a0) <= 44 {
		goto cc
	}
	if a0 == 45 {
		goto aI
	}
	if 10 <= uint32((a0-48)&255) {
		goto W
	}
	d8 = d6
cd:
	a1 = d8 + 1
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((ht-48)&255) < 10 {
		a1 = a1 + 1
		goto ce
	}
	goto B
cf:
	if cS&223 != 69 {
		goto B
	}
	F = aa
	cT = 0
	cU = 3
	goto V
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	d9 = E
	ea = A
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if 9 < uint32((hr-48)&255) {
		E = 0
		A = as
		goto n
	}
	aa = as + 2
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 68 < uint32(cS) {
		goto cf
	}
	if uint32((cS-48)&255) < 10 {
		aa = aa + 1
		goto cg
	}
	goto B
ch:
	d5 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	hq = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	if hq < -64 {
		q = d5
		goto i
	}
	c0 = aZ
	goto U
ci:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(i) <= 93 {
		goto cj
	}
	if uint32(i) <= 125 {
		goto ck
	}
	if uint32(i) <= 236 {
		goto cl
	}
	if uint32(i) <= 240 {
		goto cm
	}
	if uint32(i) < 244 {
		goto cn
	}
	if i == 244 {
		goto co
	}
cp:
	c0 = d + 1
	goto U
bl:
	if cw != 1 {
		goto ci
	}
	er = d
	goto aD
J:
	goto ch
aK:
	cN = d
	cO = d0
	aq = d2
	cR = d1
	cM = cN
	aY = cO
	cP = aq
	cQ = cR
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cP == 0 {
		goto cq
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[13]))))
	if hp&64 == 0 {
		d = aY
		cx = aY
		aO = cQ
		goto an
	}
	cN = aY
	aq = 0
	cM = cN
	cP = aq
	goto aL
cr:
	d0 = cA
	d1 = cB
	d2 = 1
	goto aK
aM:
	d0 = cx
	d1 = aO
	d2 = 0
	goto aK
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 44
	goto e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 259
	goto e
X:
	dZ = d + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	hn = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= hn {
		c0 = aX
		goto U
	}
	ar = dZ
	aZ = aX
	goto J
cu:
	cL = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((hm+112)&255) {
		goto m
	}
	aX = cL
	goto X
aN:
	aW = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	hl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hl {
		goto m
	}
	ar = aW
	aZ = aW
	goto J
cv:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hj != 117 {
		E = cz
		A = aR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hk == 101 {
		goto ct
	}
	E = cz
	A = aR
	goto n
co:
	cK = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	hi = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hi < -112 {
		aX = cK
		goto X
	}
	goto m
cn:
	cJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	hh = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hh {
		goto m
	}
	aX = cJ
	goto X
cw:
	aV = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hg = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= hg {
		goto m
	}
	ar = aV
	aZ = aV
	goto J
cx:
	dY = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	hf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hf < -64 {
		q = dY
		goto i
	}
	goto m
cy:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 125
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 123
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 93
	goto e
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 91
	goto e
cC:
	if aT&223 != 69 {
		ab = aU
		goto C
	}
	F = aU
	cT = 1
	cU = 0
	goto V
aO:
	dX = 1
	Z = cH + dX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+1)))
	if uint32(cI) <= 68 {
		goto cD
	}
	if cI&223 != 69 {
		ab = Z
		goto C
	}
	F = Z
	cT = dX
	cU = 0
	goto V
aP:
	ap = dV + 1
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dW = ap + 1
	if 245 < uint32((aT-58)&255) {
		ap = dW
		goto cE
	}
	aU = dW - 1
	if 68 < uint32(aT) {
		goto cC
	}
	if aT != 46 {
		ab = aU
		goto C
	}
	as = aU
	goto aJ
cF:
	cF = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cG) < 48 {
		goto p
	}
	if cG == 48 {
		cH = cF
		goto aO
	}
	if 57 < uint32(cG) {
		goto p
	}
	dV = cF
	goto aP
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cE = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	er = cE
	goto aD
aQ:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	kx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx + 1
	d = cD
	cx = cC
	aO = dU
	goto an
cH:
	cA = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cB != 10 {
		goto cr
	}
	cC = cA
	dU = cB
	goto aQ
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
cj:
	if uint32(i) <= 34 {
		goto cJ
	}
	if uint32(i) <= 48 {
		goto cK
	}
	if uint32(i) <= 90 {
		goto cL
	}
	switch i - 91 {
	case 0:
		goto cB
	default:
		q = d
		goto i
	case 2:
		goto cA
	}
cJ:
	if uint32(i) <= 12 {
		goto cM
	}
	if 31 < uint32(i) {
		goto cN
	}
	if i == 13 {
		goto cH
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	goto g
cN:
	switch i - 32 {
	case 0:
		goto aM
	default:
		q = d
		goto i
	case 2:
		goto cG
	}
cM:
	if uint32(i) <= 8 {
		goto cO
	}
	if i == 9 {
		goto aM
	}
	if 11 <= uint32(i) {
		goto aR
	}
	cC = d
	dU = aO
	goto aQ
cO:
	if i != 0 {
		goto aR
	}
	dT = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dT) <= uint32(g5) {
		goto cI
	}
	l = 265
	goto e
cK:
	if uint32(i) <= 44 {
		goto cP
	}
	switch i - 45 {
	case 0:
		goto cF
	default:
		q = d
		goto i
	case 3:
		cH = d
		goto aO
	}
cP:
	if i == 44 {
		goto cs
	}
	q = d
	goto i
cL:
	if uint32(i) < 58 {
		dV = d
		goto aP
	}
	if i != 58 {
		q = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 58
	goto e
ck:
	if uint32(i) <= 115 {
		goto cQ
	}
	if uint32(i) <= 122 {
		goto cR
	}
	switch i - 123 {
	case 0:
		goto cz
	default:
		q = d
		goto i
	case 2:
		goto cy
	}
cQ:
	if uint32(i) <= 102 {
		goto cS
	}
	if i != 110 {
		q = d
		goto i
	}
	cy = 1
	aQ = d + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ha != 117 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hb != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hc != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 258
	goto e
cS:
	if i != 102 {
		q = d
		goto i
	}
	aP = 1
	ao = d + aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g6 != 97 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g7 != 108 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if g8 != 115 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g9 != 101 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	l = 260
	goto e
cR:
	if i != 116 {
		q = d
		goto i
	}
	cz = 1
	aR = d + cz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hd == 114 {
		goto cv
	}
	goto p
cl:
	if uint32(i) <= 193 {
		goto cT
	}
	if uint32(i) < 224 {
		goto cx
	}
	if i != 224 {
		goto aN
	}
	aS = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if he&224 != 160 {
		goto m
	}
	ar = aS
	aZ = aS
	goto J
cT:
	if 0 <= base.I32_extend8_s(i) {
		q = d
		goto i
	}
	goto cp
cm:
	switch i - 237 {
	case 0:
		goto cw
	default:
		goto aN
	case 3:
		goto cu
	}
cD:
	if cI == 46 {
		as = Z
		goto aJ
	}
	ab = Z
	goto C
cq:
	d3 = 1
	d4 = cM + d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	cO = d4
	aq = d3
	cR = ho
	aY = cO
	cP = aq
	cQ = cR
	goto aL
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if cT == 0 {
		goto B
	}
	d9 = cU
	ea = F
	goto aH
aI:
	d7 = F + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if 246 <= uint32((hs-58)&255) {
		d8 = d7
		goto cd
	}
	goto W
cc:
	if a0 != 43 {
		goto W
	}
	goto aI
aG:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hy&2 != 0 {
		goto cU
	}
	goto B
b6:
	eb = -1
	goto b7
b8:
	em = ee
	en = 0
	goto cb
d:
	m.StepsLeft = c
	return 0
cU:
	at = ab - d
	m.StepsLeft = c - 1
	au = Fn9575(m, at&-8+24)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	eq = au + 16
	if at != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+eq))) = uint8(hA)
	l = 263
	goto e
cV:
	base.MemoryCopy(m, eq, d, at)
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
l:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eI&3145728 != 0 {
		goto cZ
	}
	goto cY
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	H = bk
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto q
c:
	O = e + 1
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 10
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6
	goto aS
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 11
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(bj) <= 64 {
		goto c0
	}
	if uint32(bj) < 71 {
		goto aT
	}
	if uint32((bj-103)&255) < 250 {
		goto j
	}
aT:
	eH = e + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ + 8
	e = eH
	goto o
c1:
	if uint32(bi) < 71 {
		goto Y
	}
	if uint32((bi-103)&255) < 250 {
		goto j
	}
	goto Y
c2:
	if uint32(bh) < 71 {
		goto j
	}
	if 6 <= uint32((bh-97)&255) {
		O = az
		goto r
	}
	goto j
Z:
	eG = e + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if hW != 92 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if hX != 117 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if hY&223 != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 9
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(uint32(c5) < 67)|base.B2i32(uint32((c5-103)&255) < 252)&base.B2i32(71 <= uint32(c5)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 10
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(bi) {
		goto c1
	}
	if uint32((bi-58)&255) < 246 {
		goto j
	}
	goto Y
c3:
	if uint32(bg) < 71 {
		goto Z
	}
	if 6 <= uint32((bg-97)&255) {
		goto c
	}
	goto Z
aa:
	eF = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	hV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV + 3
	e = eF
	goto o
c4:
	if uint32(be) < 71 {
		goto aa
	}
	if 6 <= uint32((be-97)&255) {
		goto c
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bh) {
		goto c2
	}
	if 10 <= uint32((bh-48)&255) {
		O = az
		goto r
	}
	goto j
c5:
	if uint32(bc) < 71 {
		goto ab
	}
	if 6 <= uint32((bc-97)&255) {
		O = az
		goto r
	}
	goto ab
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bf) <= 64 {
		goto c6
	}
	if uint32(bf) < 71 {
		goto aV
	}
	if 6 <= uint32((bf-97)&255) {
		goto c
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bg) {
		goto c3
	}
	if 10 <= uint32((bg-48)&255) {
		goto c
	}
	goto Z
c7:
	if uint32((G-58)&255) < 7 {
		goto c
	}
	goto aU
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bd) <= 64 {
		goto c8
	}
	if uint32(bd) < 71 {
		goto aW
	}
	if 6 <= uint32((bd-97)&255) {
		goto c
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(be) {
		goto c4
	}
	if 10 <= uint32((be-48)&255) {
		goto c
	}
	goto aa
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(G) <= 66 {
		goto c9
	}
	if uint32(G) <= 96 {
		goto da
	}
	if uint32(G) < 99 {
		goto aU
	}
	eE = e + 1
	if 103 <= uint32(G) {
		O = eE
		goto r
	}
	az = eE
db:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bc) {
		goto c5
	}
	if 10 <= uint32((bc-48)&255) {
		O = az
		goto r
	}
	goto ab
dc:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(N) <= 57 {
		goto dd
	}
	if 70 < uint32(N) {
		goto de
	}
	if uint32(N) < 65 {
		goto c
	}
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(a7) <= 64 {
		goto df
	}
	if uint32(a7) < 71 {
		goto s
	}
	if 6 <= uint32((a7-97)&255) {
		goto c
	}
	goto s
dg:
	if v == 48 {
		goto dc
	}
	goto K
ac:
	ey = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hR = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= hR {
		bk = a6
		goto T
	}
	bb = a6
	ay = ey
	goto S
b4:
	a5 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((hQ+112)&255) {
		H = a5
		goto l
	}
	a6 = a5
	goto ac
dh:
	ax = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hP&224 != 160 {
		H = ax
		goto l
	}
	bb = ax
	ay = ax
	goto S
di:
	if uint32(v) <= 99 {
		goto dj
	}
	if v == 100 {
		goto aX
	}
	if 103 <= uint32(v) {
		goto c
	}
	goto K
dk:
	if uint32(v) < 65 {
		goto c
	}
	if v != 68 {
		goto K
	}
	goto aX
t:
	ex = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO + 1
	e = ex
	goto o
dl:
	if p != 98 {
		goto q
	}
	goto t
dm:
	a4 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	hN = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= hN {
		H = a4
		goto l
	}
	a6 = a4
	goto ac
dn:
	a3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	hM = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hM {
		H = a3
		goto l
	}
	a6 = a3
	goto ac
do:
	c3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	hL = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if hL < -64 {
		c4 = c3
		goto aE
	}
	H = c3
	goto l
dp:
	ew = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(p) <= 101 {
		goto dq
	}
	if uint32(p) <= 113 {
		goto dr
	}
	if uint32(p) <= 115 {
		goto ds
	}
	if p == 116 {
		goto t
	}
	if 118 <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 68 < uint32(v) {
		goto di
	}
	if 57 < uint32(v) {
		goto dk
	}
	if 48 <= uint32(v) {
		goto dg
	}
	goto c
dt:
	m.StepsLeft = c - 1
	ad = Fn9587(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto d
	}
	if ad == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	c1 = ad + 16
	*(*uint8)(unsafe.Add(a, uint32(c1+ac))) = uint8(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ev|hJ != 0 {
		goto du
	}
	if ac != 0 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	l = 263
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	goto g
dy:
	et = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(hH) < uint32(et) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
aY:
	bk = e + 1
	goto T
b1:
	if uint32(o) <= 34 {
		goto dA
	}
	if o == 92 {
		goto dp
	}
	if base.I32_extend8_s(o) < 0 {
		goto aY
	}
dB:
	c4 = e
	goto aE
dA:
	if o == 0 {
		goto dy
	}
	if uint32(o) < 32 {
		goto dx
	}
	if o != 34 {
		goto dB
	}
	es = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	hB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = hB + (hC + hD ^ -1 + es)
	if ac != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 6
	hE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE
	l = 264
	goto e
b3:
	if uint32(o) < 244 {
		goto dn
	}
	if o == 244 {
		goto dm
	}
	goto aY
b2:
	if uint32(o) < 224 {
		goto do
	}
	if o == 224 {
		goto dh
	}
	if o != 237 {
		goto b5
	}
	av = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	hF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -96 <= hF {
		H = av
		goto l
	}
	bb = av
	ay = av
	goto S
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
du:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	if ev == 0 {
		eL = c2
		goto ao
	}
	eM = c2
	goto bm
dv:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, c1, hK, ac)
	goto dw
dq:
	if uint32(p) <= 47 {
		goto dC
	}
	if 92 < uint32(p) {
		goto dl
	}
	if p != 92 {
		goto q
	}
	goto t
dC:
	if p == 34 {
		goto t
	}
	if p != 47 {
		goto q
	}
	goto t
dr:
	if p&119 != 102 {
		goto q
	}
	goto t
ds:
	if p != 114 {
		goto q
	}
	goto t
dj:
	if 230 <= uint32((v-97)&255) {
		goto c
	}
	goto K
df:
	if 10 <= uint32((a7-48)&255) {
		goto c
	}
	goto s
ad:
	eA = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hT + 4
	e = eA
	goto o
dD:
	if uint32(a9) < 71 {
		goto ad
	}
	if 6 <= uint32((a9-97)&255) {
		goto c
	}
	goto ad
dE:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if uint32(ba) <= 64 {
		goto dF
	}
	if uint32(ba) < 71 {
		goto aZ
	}
	if 6 <= uint32((ba-97)&255) {
		goto c
	}
aZ:
	ez = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	hS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hS + 5
	e = ez
	goto o
de:
	if 6 <= uint32((N-97)&255) {
		goto c
	}
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(a9) {
		goto dD
	}
	if 10 <= uint32((a9-48)&255) {
		goto c
	}
	goto ad
dG:
	if uint32(a8) < 71 {
		goto y
	}
	if 6 <= uint32((a8-97)&255) {
		goto c
	}
	goto y
dH:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(ae) <= 64 {
		goto dI
	}
	if uint32(ae) < 71 {
		goto y
	}
	if 6 <= uint32((ae-97)&255) {
		goto c
	}
	goto y
dd:
	if uint32(N) < 48 {
		goto c
	}
	if N == 48 {
		goto dH
	}
	if 56 <= uint32(N) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(a8) {
		goto dG
	}
	if 10 <= uint32((a8-48)&255) {
		goto c
	}
	goto y
dI:
	if uint32(ae) < 48 {
		goto c
	}
	if uint32(ae) < 56 {
		goto dE
	}
	if 58 <= uint32(ae) {
		goto c
	}
	goto y
dF:
	if 10 <= uint32((ba-48)&255) {
		goto c
	}
	goto aZ
c9:
	if 55 < uint32(G) {
		goto c7
	}
	if uint32(G) < 48 {
		goto c
	}
	goto s
da:
	eD = e + 1
	if 71 <= uint32(G) {
		O = eD
		goto r
	}
	az = eD
	goto db
c8:
	if 10 <= uint32((bd-48)&255) {
		goto c
	}
	goto aW
c6:
	if 10 <= uint32((bf-48)&255) {
		goto c
	}
	goto aV
c0:
	if uint32((bj-58)&255) < 246 {
		goto j
	}
	goto aT
cZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eI&2097152 != 0 {
		goto dJ
	}
	eK = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eJ + eK
	e = H
	goto o
dJ:
	if 2147483646 <= eJ {
		goto cX
	}
	eK = 2
	goto dK
bo:
	g = bl
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if eP != 92 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if h3 == 117 {
		goto dM
	}
dN:
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = iv + (0 + fk ^ -1)
	if bD != 0 {
		goto dO
	}
dP:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	switch Q - 110 {
	case 0:
		goto dQ
	case 1, 2, 3, 5:
		goto a1
	case 4:
		goto dR
	case 6:
		goto dS
	default:
	}
	switch Q - 98 {
	case 0:
		R = 8
		goto u
	case 1, 2, 3:
		goto a1
	case 4:
		goto dT
	default:
	}
	if base.B2i32(Q == 34)|base.B2i32(Q == 47) != 0 {
		goto dU
	}
	if Q == 92 {
		R = Q
		goto u
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
dV:
	bl = ah
	c6 = 1
	goto ap
dL:
	if eP != 34 {
		g = aA
		goto a0
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eQ
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = h0 + (eQ + eR ^ -1)
	if bm != 0 {
		goto dW
	}
dX:
	l = 263
	goto e
dW:
	if bm != 0 {
		goto dY
	}
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2 + bm
	goto dX
dY:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h1, eR, bm)
	goto dZ
D:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if iA == 0 {
		g = ah
		goto a0
	}
	goto dV
dM:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(w) <= 68 {
		goto d0
	}
	if uint32(w) <= 99 {
		goto d1
	}
	if w == 100 {
		goto a2
	}
	if uint32(w) < 103 {
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto dN
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ik != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7
	il = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if il != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8
	im = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if im&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if base.B2i32(uint32(c9) < 67)|base.B2i32(uint32((c9-103)&255) < 252)&base.B2i32(71 <= uint32(c9)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if uint32(by) <= 64 {
		goto d2
	}
	if uint32(by) < 71 {
		goto a3
	}
	if uint32((by-103)&255) < 250 {
		goto b
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if uint32(bz) <= 64 {
		goto d3
	}
	if uint32(bz) < 71 {
		goto a4
	}
	if uint32((bz-103)&255) < 250 {
		goto b
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12
	m.StepsLeft = c - 1
	e8 = Fn4843(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	e9 = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	db = in - 7
	dc = e9
	de = e9
	da = db
	bA = dc
	dd = de
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA != 16 {
		goto d5
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = io + (11 + fc ^ -1)
	if bB != 0 {
		goto d6
	}
d7:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd + bC
	fe = dd<<10&1047552 | e8&1023
	ff = fe + 65536
	ir = int32(uint32(ff)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(ir)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg + bC
	dg = 63
	dh = 128
	is = int32(uint32(ff)>>12)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(is)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh + bC
	it = int32(uint32(fe)>>6)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(it)
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi + bC
	iu = e8&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(iu)
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	ah = fj
	goto D
d8:
	if uint32(bw) < 71 {
		goto ae
	}
	if 6 <= uint32((bw-97)&255) {
		goto b
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	c7 = Fn4843(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = id + (5 + e1 ^ -1)
	if bx != 0 {
		goto d9
	}
ea:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2 + c8
	ih = int32(uint32(c7)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(ih)
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + c8
	e4 = 63
	e5 = 128
	ii = int32(uint32(c7)>>6)&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(ii)
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e6 + c8
	ij = c7&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(ij)
	e7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	ah = e7
	goto D
eb:
	if uint32(bv) < 71 {
		goto af
	}
	if 6 <= uint32((bv-97)&255) {
		goto b
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bw) {
		goto d8
	}
	if 10 <= uint32((bw-48)&255) {
		goto b
	}
	goto ae
ec:
	if uint32(bt) < 71 {
		goto ag
	}
	if 6 <= uint32((bt-97)&255) {
		goto b
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(bu) <= 64 {
		goto ed
	}
	if uint32(bu) < 71 {
		goto a5
	}
	if 6 <= uint32((bu-97)&255) {
		goto b
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bv) {
		goto eb
	}
	if 10 <= uint32((bv-48)&255) {
		goto b
	}
	goto af
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(ag) <= 64 {
		goto ee
	}
	if uint32(ag) < 67 {
		goto a6
	}
	if 2 <= uint32((ag-97)&255) {
		goto b
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bt) {
		goto ec
	}
	if 10 <= uint32((bt-48)&255) {
		goto b
	}
	goto ag
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(bs) <= 64 {
		goto ef
	}
	if uint32(bs) < 71 {
		goto v
	}
	if 6 <= uint32((bs-97)&255) {
		goto b
	}
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	eV = Fn4843(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = h8 + (5 + eW ^ -1)
	if br != 0 {
		goto eg
	}
eh:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX + eY
	ib = int32(uint32(eV)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(ib)
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ + eY
	ic = eV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(ic)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	ah = e0
	goto D
ei:
	if uint32(bo) < 71 {
		goto ah
	}
	if 6 <= uint32((bo-97)&255) {
		goto b
	}
	goto ah
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if uint32(bp) <= 64 {
		goto ek
	}
	if uint32(bp) < 71 {
		goto a7
	}
	if 6 <= uint32((bp-97)&255) {
		goto b
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	h4 = Fn4843(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = h5 + (5 + eS ^ -1)
	if bq != 0 {
		goto el
	}
em:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT + 1
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(h4)
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eU
	ah = eU
	goto D
en:
	if 6 <= uint32((P-97)&255) {
		goto b
	}
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bo) {
		goto ei
	}
	if 10 <= uint32((bo-48)&255) {
		goto b
	}
	goto ah
eo:
	if uint32(bn) < 71 {
		goto z
	}
	if 6 <= uint32((bn-97)&255) {
		goto b
	}
	goto z
ep:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(af) <= 64 {
		goto eq
	}
	if uint32(af) < 71 {
		goto z
	}
	if 6 <= uint32((af-97)&255) {
		goto b
	}
	goto z
er:
	if 70 < uint32(P) {
		goto en
	}
	if uint32(P) < 65 {
		goto b
	}
	goto v
d0:
	if uint32(w) <= 57 {
		goto es
	}
	if uint32(w) < 65 {
		goto b
	}
	if w != 68 {
		goto L
	}
	goto a2
es:
	if uint32(w) < 48 {
		goto b
	}
	if w != 48 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 57 < uint32(P) {
		goto er
	}
	if uint32(P) < 48 {
		goto b
	}
	if P == 48 {
		goto ep
	}
	if 56 <= uint32(P) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bn) {
		goto eo
	}
	if 10 <= uint32((bn-48)&255) {
		goto b
	}
	goto z
d1:
	if 230 <= uint32((w-97)&255) {
		goto b
	}
	goto L
eq:
	if uint32(af) < 48 {
		goto b
	}
	if uint32(af) < 56 {
		goto ej
	}
	if 58 <= uint32(af) {
		goto b
	}
	goto z
ek:
	if 10 <= uint32((bp-48)&255) {
		goto b
	}
	goto a7
el:
	if bq != 0 {
		goto et
	}
eu:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h7 + bq
	goto em
et:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h6, eS, bq)
	goto eu
eg:
	if br != 0 {
		goto ev
	}
ew:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ia + br
	goto eh
ev:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h9, eW, br)
	goto ew
ef:
	if 10 <= uint32((bs-48)&255) {
		goto b
	}
	goto v
ee:
	if uint32(ag) < 48 {
		goto b
	}
	if uint32(ag) < 56 {
		goto v
	}
	if 58 <= uint32(ag) {
		goto b
	}
	goto a6
ed:
	if 10 <= uint32((bu-48)&255) {
		goto b
	}
	goto a5
d9:
	if bx != 0 {
		goto ex
	}
ey:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig + bx
	goto ea
ex:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ie, e1, bx)
	goto ey
d2:
	if uint32((by-58)&255) < 246 {
		goto b
	}
	goto a3
d3:
	if uint32((bz-58)&255) < 246 {
		goto b
	}
	goto a4
d5:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	fa = aB - 48
	if uint32(fa&255) <= 9 {
		df = fa
		goto a8
	}
	if uint32((aB-65)&255) <= 5 {
		goto ez
	}
	if 6 <= uint32((aB-97)&255) {
		goto eA
	}
	fb = aB - 87
eB:
	df = fb
a8:
	db = da - 1
	dc = bA + 4
	de = int32(int64(df<<(uint(bA)%32)) | int64(dd))
	da = db
	bA = dc
	dd = de
	goto d4
ez:
	df = aB - 55
	goto a8
eA:
	fb = -1
	goto eB
d6:
	if bB != 0 {
		goto eC
	}
eD:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iq + bB
	goto d7
eC:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ip, fc, bB)
	goto eD
dO:
	if bD != 0 {
		goto eE
	}
eF:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ix + bD
	goto dP
eE:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iw, fk, bD)
	goto eF
u:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl + fm
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(R)
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	di = iz + fm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	ah = di
	goto D
dU:
	R = Q
	goto u
dT:
	R = 12
	goto u
dS:
	R = 9
	goto u
dR:
	R = 13
	goto u
dQ:
	R = 10
	goto u
eG:
	bl = ak
	c6 = 0
	goto ap
E:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jn != 0 {
		f = ak
		goto F
	}
	goto eG
a9:
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = ji + (0 + f0 ^ -1)
	if b2 != 0 {
		goto eH
	}
eI:
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	switch T - 110 {
	case 0:
		goto eJ
	case 1, 2, 3, 5:
		goto ba
	case 4:
		goto eK
	case 6:
		goto eL
	default:
	}
	switch T - 98 {
	case 0:
		U = 8
		goto w
	case 1, 2, 3:
		goto ba
	case 4:
		goto eM
	default:
	}
	if base.B2i32(T == 34)|base.B2i32(T == 47) != 0 {
		goto eN
	}
	if T == 92 {
		U = T
		goto w
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
k:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ja == 0 {
		f = I
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = jb + (0 + fV ^ -1)
	if b1 != 0 {
		goto eO
	}
eP:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if je&32 != 0 {
		goto eQ
	}
eR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f = fZ
	goto F
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	I = b0
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	goto a9
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if iZ != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if i0 != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i1&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if base.B2i32(uint32(dp) < 67)|base.B2i32(uint32((dp-103)&255) < 252)&base.B2i32(71 <= uint32(dp)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if uint32(bV) <= 64 {
		goto eS
	}
	if uint32(bV) < 71 {
		goto bb
	}
	if uint32((bV-103)&255) < 250 {
		goto a
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 11
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if uint32(bW) <= 64 {
		goto eT
	}
	if uint32(bW) < 71 {
		goto bc
	}
	if uint32((bW-103)&255) < 250 {
		goto a
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12
	m.StepsLeft = c - 1
	fJ = Fn4843(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	fK = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = i2 - 7
	ds = fK
	du = fK
	dq = dr
	bX = ds
	dt = du
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bX != 16 {
		goto eV
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = i3 + (11 + fN ^ -1)
	if bY != 0 {
		goto eW
	}
eX:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO + bZ
	fP = dt<<10&1047552 | fJ&1023
	fQ = fP + 65536
	i6 = int32(uint32(fQ)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(i6)
	fR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR + bZ
	dw = 63
	dx = 128
	i7 = int32(uint32(fQ)>>12)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(i7)
	fS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fS + bZ
	i8 = int32(uint32(fP)>>6)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(i8)
	fT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT + bZ
	i9 = fJ&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(i9)
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fU
	ak = fU
	goto E
eY:
	if uint32(bT) < 71 {
		goto ai
	}
	if 6 <= uint32((bT-97)&255) {
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	dn = Fn4843(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = iT + (5 + fC ^ -1)
	if bU != 0 {
		goto eZ
	}
e0:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD + do
	iW = int32(uint32(dn)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(iW)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fE + do
	fF = 63
	fG = 128
	iX = int32(uint32(dn)>>6)&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(iX)
	fH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH + do
	iY = dn&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(iY)
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fI
	ak = fI
	goto E
e1:
	if uint32(bS) < 71 {
		goto aj
	}
	if 6 <= uint32((bS-97)&255) {
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bT) {
		goto eY
	}
	if 10 <= uint32((bT-48)&255) {
		goto a
	}
	goto ai
e2:
	if uint32(bQ) < 71 {
		goto ak
	}
	if 6 <= uint32((bQ-97)&255) {
		goto a
	}
	goto ak
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bR) <= 64 {
		goto e3
	}
	if uint32(bR) < 71 {
		goto bd
	}
	if 6 <= uint32((bR-97)&255) {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bS) {
		goto e1
	}
	if 10 <= uint32((bS-48)&255) {
		goto a
	}
	goto aj
be:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(aj) <= 64 {
		goto e4
	}
	if uint32(aj) < 67 {
		goto bf
	}
	if 2 <= uint32((aj-97)&255) {
		goto a
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bQ) {
		goto e2
	}
	if 10 <= uint32((bQ-48)&255) {
		goto a
	}
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(bP) <= 64 {
		goto e5
	}
	if uint32(bP) < 71 {
		goto x
	}
	if 6 <= uint32((bP-97)&255) {
		goto a
	}
	goto x
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	fu = Fn4843(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = iN + (5 + fv ^ -1)
	if bN != 0 {
		goto e6
	}
e7:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fw + fx
	iQ = int32(uint32(fu)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(iQ)
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fy + fx
	iR = fu&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(iR)
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	ak = fz
	goto E
e8:
	if uint32(bK) < 71 {
		goto al
	}
	if 6 <= uint32((bK-97)&255) {
		goto a
	}
	goto al
e9:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if uint32(bL) <= 64 {
		goto fa
	}
	if uint32(bL) < 71 {
		goto bg
	}
	if 6 <= uint32((bL-97)&255) {
		goto a
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	iJ = Fn4843(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = iK + (5 + fr ^ -1)
	if bM != 0 {
		goto fb
	}
fc:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs + 1
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(iJ)
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ft
	ak = ft
	goto E
fd:
	if 6 <= uint32((S-97)&255) {
		goto a
	}
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bK) {
		goto e8
	}
	if 10 <= uint32((bK-48)&255) {
		goto a
	}
	goto al
fe:
	if uint32(bH) < 71 {
		goto A
	}
	if 6 <= uint32((bH-97)&255) {
		goto a
	}
	goto A
ff:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(ai) <= 64 {
		goto fg
	}
	if uint32(ai) < 71 {
		goto A
	}
	if 6 <= uint32((ai-97)&255) {
		goto a
	}
	goto A
fh:
	if 70 < uint32(S) {
		goto fd
	}
	if uint32(S) < 65 {
		goto a
	}
	goto x
br:
	bI = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 48 <= uint32((iH+112)&255) {
		I = bI
		goto k
	}
	bJ = bI
	goto ar
fi:
	if dj&-32 != -96 {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(x) <= 68 {
		goto fk
	}
	if uint32(x) <= 99 {
		goto fl
	}
	if x == 100 {
		goto be
	}
	if uint32(x) < 103 {
		goto M
	}
	goto a
bs:
	bG = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	iG = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iG {
		I = bG
		goto k
	}
	bJ = bG
	goto ar
fm:
	if -96 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fn:
	dl = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	iF = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iF {
		I = dl
		goto k
	}
	dm = dl
	goto as
aq:
	b0 = f + 1
	goto P
fo:
	if 194 <= uint32(r) {
		goto fn
	}
	goto aq
fp:
	dk = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iE == 117 {
		goto fj
	}
	goto a9
bp:
	if uint32(r) <= 91 {
		goto fq
	}
	if r == 92 {
		goto fp
	}
	if base.I32_extend8_s(r) < 0 {
		goto fo
	}
fr:
	dm = f
	goto as
fq:
	if r != 34 {
		goto fr
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	fo = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = fo + (fn + fp ^ -1)
	if bE != 0 {
		goto fs
	}
ft:
	l = 263
	goto e
fs:
	if bE != 0 {
		goto fu
	}
fv:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iC + bE
	goto ft
fu:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iB, fp, bE)
	goto fv
bq:
	t = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	dj = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if r == 224 {
		goto fi
	}
	if r == 237 {
		goto fm
	}
	if -64 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fk:
	if uint32(x) <= 57 {
		goto fw
	}
	if uint32(x) < 65 {
		goto a
	}
	if x != 68 {
		goto M
	}
	goto be
fw:
	if uint32(x) < 48 {
		goto a
	}
	if x != 48 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 57 < uint32(S) {
		goto fh
	}
	if uint32(S) < 48 {
		goto a
	}
	if S == 48 {
		goto ff
	}
	if 56 <= uint32(S) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bH) {
		goto fe
	}
	if 10 <= uint32((bH-48)&255) {
		goto a
	}
	goto A
fl:
	if 230 <= uint32((x-97)&255) {
		goto a
	}
	goto M
fg:
	if uint32(ai) < 48 {
		goto a
	}
	if uint32(ai) < 56 {
		goto e9
	}
	if 58 <= uint32(ai) {
		goto a
	}
	goto A
fa:
	if 10 <= uint32((bL-48)&255) {
		goto a
	}
	goto bg
fb:
	if bM != 0 {
		goto fx
	}
fy:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM + bM
	goto fc
fx:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iL, fr, bM)
	goto fy
e6:
	if bN != 0 {
		goto fz
	}
fA:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iP + bN
	goto e7
fz:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iO, fv, bN)
	goto fA
e5:
	if 10 <= uint32((bP-48)&255) {
		goto a
	}
	goto x
e4:
	if uint32(aj) < 48 {
		goto a
	}
	if uint32(aj) < 56 {
		goto x
	}
	if 58 <= uint32(aj) {
		goto a
	}
	goto bf
e3:
	if 10 <= uint32((bR-48)&255) {
		goto a
	}
	goto bd
eZ:
	if bU != 0 {
		goto fB
	}
fC:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV + bU
	goto e0
fB:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iU, fC, bU)
	goto fC
eS:
	if uint32((bV-58)&255) < 246 {
		goto a
	}
	goto bb
eT:
	if uint32((bW-58)&255) < 246 {
		goto a
	}
	goto bc
eV:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	fL = aD - 48
	if uint32(fL&255) <= 9 {
		dv = fL
		goto bh
	}
	if uint32((aD-65)&255) <= 5 {
		goto fD
	}
	if 6 <= uint32((aD-97)&255) {
		goto fE
	}
	fM = aD - 87
fF:
	dv = fM
bh:
	dr = dq - 1
	ds = bX + 4
	du = int32(int64(dv<<(uint(bX)%32)) | int64(dt))
	dq = dr
	bX = ds
	dt = du
	goto eU
fD:
	dv = aD - 55
	goto bh
fE:
	fM = -1
	goto fF
eW:
	if bY != 0 {
		goto fG
	}
fH:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i5 + bY
	goto eX
fG:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, i4, fN, bY)
	goto fH
eO:
	if b1 != 0 {
		goto fI
	}
fJ:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jd + b1
	goto eP
fI:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jc, fV, b1)
	goto fJ
eQ:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + dy
	jf = 239
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(jf)
	fX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX + dy
	jg = 191
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(jg)
	fY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fY + dy
	jh = 189
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(jh)
	goto eR
eH:
	if b2 != 0 {
		goto fK
	}
fL:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jk + b2
	goto eI
fK:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jj, f0, b2)
	goto fL
w:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f1 + f2
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(U)
	jm = *(*int32)(unsafe.Add(a, uint32(b)))
	dz = jm + f2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	ak = dz
	goto E
eN:
	U = T
	goto w
eM:
	U = 12
	goto w
eL:
	U = 9
	goto w
eK:
	U = 13
	goto w
eJ:
	U = 10
	goto w
I:
	ky = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+3432)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(n)+3424)) = kz
	J = l
	goto O
bY:
	f5 = 0
	aE = f5
	b3 = f5
	goto aB
bZ:
	b9 = 257
	ca = s
	cb = n
	cc = y
	cd = C
	aM = D
	goto H
b0:
	kA = *(*int64)(unsafe.Add(a, uint32(n)+3432))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(n)+3424))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kB
	gA = b
	gB = -2
	gC = n
	gD = f6
	gE = C
	gF = D
	gG = X
	gH = u
	gI = L
	gJ = Y
	gK = s + 16
	goto aw
bX:
	gt = k - 32
	kd = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	ke = m.T0[kd].(func(*base.Module, int32, int32, int32) int32)(m, h, gt, k)
	a = m.M
	c = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto d
	}
	if ke == -1 {
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(k-24)))
	kh = *(*int32)(unsafe.Add(a, uint32(gt)))
	ki = *(*int32)(unsafe.Add(a, uint32(k-28)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ki
	*(*int32)(unsafe.Add(a, uint32(j))) = kh
	dF = kg
	goto R
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	m.StepsLeft = c - 1
	j8 = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto d
	}
	if j8 == -1 {
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	kb = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, h, j, k)
	a = m.M
	c = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto d
	}
	if kb != -1 {
		goto f
	}
	goto h
bV:
	gs = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if gs == 3209 {
		goto ay
	}
	m.StepsLeft = c - 1
	j5 = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto d
	}
	if j5 == -1 {
		goto h
	}
	goto f
bU:
	kH = *(*int64)(unsafe.Add(a, uint32(k-16)))
	j1 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = j2 - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j1
	*(*int64)(unsafe.Add(a, uint32(j))) = kH
	gr = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if gr == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j3 = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto d
	}
	if j3 == -1 {
		goto h
	}
	goto f
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gm <= gn {
		goto fM
	}
	gp = 0
fN:
	if gp != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gn + 1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if gq == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jZ = m.T0[gq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto d
	}
	if jZ == -1 {
		goto h
	}
	goto f
bS:
	gl = k + -64
	jS = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jU = m.T0[jT].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, gl, jS, k)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto d
	}
	if jU == -1 {
		goto h
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k-56)))
	jX = *(*int32)(unsafe.Add(a, uint32(gl)))
	jY = *(*int32)(unsafe.Add(a, uint32(k-60)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(j))) = jX
	dF = jW
	goto R
bR:
	jL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m.StepsLeft = c - 1
	jM = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto d
	}
	if jM == -1 {
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jQ = m.T0[jP].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, jO, k)
	a = m.M
	c = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto d
	}
	if jQ == -1 {
		goto h
	}
	goto f
bQ:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	gk = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if jI&1&base.B2i32(gk == 3208) != 0 {
		goto ay
	}
	m.StepsLeft = c - 1
	jJ = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto d
	}
	if jJ == -1 {
		goto h
	}
	goto f
bP:
	kG = *(*int64)(unsafe.Add(a, uint32(k-16)))
	jE = *(*int32)(unsafe.Add(a, uint32(k-8)))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = jF - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jE
	*(*int64)(unsafe.Add(a, uint32(j))) = kG
	gj = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if gj == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jG = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto d
	}
	if jG == -1 {
		goto h
	}
	goto f
bO:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gf <= gg {
		goto fO
	}
	gh = 0
fP:
	if gh != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gg + 1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if gi == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jC = m.T0[gi].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto d
	}
	if jC == -1 {
		goto h
	}
	goto f
bN:
	gc = k - 16
	kE = *(*int64)(unsafe.Add(a, uint32(gc)))
	gd = k - 8
	jA = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jA
	*(*int64)(unsafe.Add(a, uint32(j))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jB = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = jB
	*(*int64)(unsafe.Add(a, uint32(ge))) = kF
	cg = al
	ch = b5
	ci = k
	cj = j
	ck = b6
	cl = b7
	cm = dE
	goto G
fO:
	gh = gf
	goto fP
fM:
	gp = gm
	goto fN
ax:
	gz = gy + 21806346
	goto bC
bA:
	gP = b9
	gQ = ce
	gR = cb
	gS = cf
	gT = aM
	gU = 1
	goto am
bt:
	if uint32(co) <= 266 {
		goto fQ
	}
	gY = 2
fR:
	m.StepsLeft = c - 1
	Fn4847(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[11]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[5]))))
	m.StepsLeft = c - 1
	Fn4847(m, kv, dJ)
	a = m.M
	c = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto d
	}
	dJ = dJ - 16
	cq = cq - 1
	goto bv
bx:
	m.StepsLeft = c - 1
	Fn26301(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
func Fn14497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ma, e, i, mb, gA, mc, md, gB, gC, dz, gD, gE, me, gF, gG int32
	var mf, c, mg, ca, gH, mh, mi, gI, mj, mk, ml, mm, mn, gJ, gK, cb int32
	var mo, dA, dB, dC, gL, mp, mq, gM, gN, mr, ms, mt, gO, gP, mu, dD int32
	var gQ, gR, mv, dE, mw, mx, gS, my, mz, gT, mA, mB, p, J, mC, mD int32
	var K, mE, mF, mG, mH, mI, L, cc, cd, mJ, ce, mK, gU, bo, dF, gV int32
	var dG, dH, dI, gW, dJ, l, au, mL, mM, ah, aU, mN, g, mO, mP, gX int32
	var av, W, cf, gY, gZ, g0, g1, g2, g3, mQ, mR, mS, g4, mT, f, mU int32
	var g5, aw, dK, dL, dM, cg, mV, mW, mX, dN, X, ch, g6, dO, g7, g8 int32
	var mY, g9, ha, ci, mZ, hb, hc, hd, he, m0, m1, dP, dQ, dR, hf, m2 int32
	var m3, hg, hh, hi, hj, cj, hk, m4, m5, dS, dT, dU, hl, m6, m7, hm int32
	var hn, N, m8, m9, na, dV, ck, ho, nb, nc, cl, dW, hp, nd, ne, cm int32
	var dX, hq, nf, ng, cn, dY, hr, nh, ni, nj, nk, nl, nm, dZ, d0, d1 int32
	var d2, d3, nn, d4, hs, d5, d6, d7, d8, ht, no, np, nq, nr, ns, nt int32
	var nu, d9, nv, bp, hu, nw, ax, hv, aV, co, bq, nx, ny, hw, hx, cp int32
	var ea, hy, cq, nz, nA, hz, nB, eb, nC, ec, nD, hA, hB, nE, nF, nG int32
	var cr, hC, br, hD, hE, nH, hF, aW, cs, nI, nJ, ct, ed, hG, hH, hI int32
	var ee, hJ, hK, ef, hL, nK, nL, hM, hN, hO, hP, hQ, hR, hS, cu, nM int32
	var nN, eg, eh, ei, hT, nO, nP, hU, hV, ej, nQ, nR, hW, bs, aX, ek int32
	var hX, el, hY, hZ, nS, nT, h0, em, h1, h2, en, eo, ep, eq, h3, nU int32
	var nV, h4, h5, ay, az, h6, er, es, cv, et, h7, h8, eu, h9, ia, ib int32
	var ev, ic, nW, nX, id, ie, ig, ih, ii, ij, ik, cw, nY, nZ, ew, ex int32
	var ey, il, n0, n1, im, in, ez, io, aY, cx, eA, ip, iq, eB, ir, bt int32
	var n2, n3, n4, is, n5, eC, eD, eE, it, n6, n7, iu, n8, iv, iw, n9 int32
	var oa, ix, cy, cz, iy, eF, eG, iz, z, iA, iB, F, aZ, cA, iC, ob int32
	var oc, iD, iE, od, iF, oe, of, iG, eH, eI, iH, og, iI, oh, oi, iJ int32
	var oj, ok, ol, eJ, iK, iL, om, on, eK, oo, op, iM, cB, cC, eL, iN int32
	var iO, eM, iP, iQ, eN, bu, oq, iR, eO, iS, or, os, ot, iT, ou, iU int32
	var eP, iV, cD, ov, ow, iW, eQ, iX, iY, eR, ox, iZ, cE, k, i0, a0 int32
	var Y, bv, i1, oy, oz, eS, eT, oA, oB, oC, i2, i3, i4, i5, i6, bw int32
	var Z, aa, eU, oD, ai, bx, d, i7, cF, oE, i8, A, q, i9, O, P int32
	var cG, oF, oG, oH, oI, by, ja, jb, a1, eV, G, oJ, oK, eW, oL, oM int32
	var oN, x, oO, jc, cH, oP, oQ, oR, jd, oS, je, aA, oT, jf, oU, jg int32
	var jh, ji, jj, oV, oW, oX, y, oY, jk, oZ, o0, o1, jl, o2, o3, aj int32
	var ak, o4, jm, o5, o6, eX, t, eY, jn, jo, jp, o7, o8, cI, o9, pa int32
	var pb, eZ, pc, pd, pe, pf, e0, pg, r, ph, jq, pi, pj, pk, jr, pl int32
	var js, pm, pn, po, pp, e1, pq, pr, ps, pt, e2, aB, jt, pu, cJ, pv int32
	var e3, pw, bz, cK, bA, px, py, ju, e4, a2, jv, pz, pA, jw, e5, pB int32
	var pC, pD, pE, bB, jx, pF, pG, jy, pH, pI, e6, pJ, pK, pL, pM, bC int32
	var jz, e7, pN, e8, pO, pP, pQ, pR, bD, jA, jB, e9, pS, pT, fa, fb int32
	var pU, pV, pW, pX, bE, jC, jD, fc, pY, pZ, p0, p1, bF, jE, p2, jF int32
	var p3, p4, cL, p5, p6, p7, p8, fd, p9, jG, qa, qb, cM, jH, jI, qc int32
	var fe, qd, qe, qf, qg, bG, ff, qh, qi, qj, qk, bH, jJ, fg, ql, qm int32
	var qn, qo, bI, cN, qp, qq, cO, qr, jK, qs, qt, qu, cP, fh, bJ, jL int32
	var fi, qv, qw, qx, qy, bK, jM, qz, cQ, qA, qB, qC, qD, cR, fj, qE int32
	var qF, qG, qH, jN, cS, qI, qJ, qK, qL, jO, qM, jP, jQ, fk, qN, qO int32
	var jR, fl, qP, qQ, qR, qS, bL, jS, cT, qT, qU, qV, jT, qW, jU, qX int32
	var qY, qZ, cU, q0, cV, q1, cW, q2, q3, q4, q5, cX, fm, q6, q7, q8 int32
	var q9, jV, cY, ra, rb, rc, rd, jW, re, jX, jY, fn, rf, rg, rh, ri int32
	var jZ, u, rj, rk, rl, rm, rn, fo, ro, rp, Q, rq, j0, rr, rs, fp int32
	var rt, ru, j1, rv, a3, fq, j2, j3, cZ, bM, fr, rw, j4, aC, fs, rx int32
	var ry, rz, rA, j5, rB, ft, rC, rD, c0, rE, j6, al, aD, ab, c1, am int32
	var aE, ac, fu, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, rF, c2, rG, rH, rI, bN, fv, an, rJ, fw, rK, c3, a4, c4 int32
	var fx, km, kn, rL, ko, rM, kp, B, aF, ad, R, aG, ae, aH, ao, aI int32
	var ap, aJ, rN, aK, fy, kq, fz, rO, rP, rQ, kr, ks, rR, rS, rT, kt int32
	var rU, rV, ku, rW, rX, kv, rY, rZ, kw, r0, r1, r2, r3, kx, fA, fB int32
	var bO, af, j, a5, s, aL, o, a6, S, bP, a7, a8, ky, r4, fC, r5 int32
	var r6, r7, r8, c5, r9, sa, sb, kz, sc, sd, se, kA, sf, sg, sh, kB int32
	var kC, kD, si, sj, sk, aq, sl, sm, c6, fD, c7, sn, so, kE, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, fE, sC, sD, sE, sF int32
	var n, C, sG, sH, kF, sI, sJ, sK, sL, kG, fF, sM, sN, sO, sP, kH int32
	var sQ, sR, sS, kI, kJ, D, fG, c8, c9, sT, da, a9, kK, kL, sU, db int32
	var dc, dd, sV, sW, sX, fH, fI, kM, kN, fJ, kO, kP, sY, kQ, kR, kS int32
	var de, sZ, s0, df, kT, kU, kV, s1, s2, s3, kW, kX, s4, s5, s6, kY int32
	var dg, s7, s8, bQ, s9, ta, dh, fK, tb, kZ, k0, k1, k2, di, bR, tc int32
	var v, fL, ba, fM, k3, aM, td, fN, te, k4, tf, tg, th, dj, k5, ti int32
	var k6, fO, k7, tj, tk, tl, tm, tn, to, tp, aN, ar, k8, k9, la, fP int32
	var tq, tr, ts, tt, tu, tv, tw, tx, ty, lb, bb, fQ, fR, dk, dl, tz int32
	var lc, tA, tB, tC, tD, dm, bS, ld, le, tE, tF, lf, lg, tG, tH, tI int32
	var tJ, tK, tL, tM, tN, tO, tP, lh, tQ, tR, tS, li, lj, tT, fS, tU int32
	var tV, dn, fT, lk, fU, ll, lm, ln, lo, fV, lp, tW, tX, lq, lr, ls int32
	var lt, lu, lv, lw, do, tY, tZ, fW, fX, fY, lx, t0, t1, ly, lz, fZ int32
	var lA, bT, lB, lC, f0, lD, bU, t2, t3, t4, lE, t5, f1, f2, f3, lF int32
	var t6, t7, lG, t8, lH, lI, bV, t9, lJ, ua, ub, uc, ud, ue, dp, lK int32
	var lL, lM, bW, uf, ug, f4, uh, lN, f5, ui, uj, lO, lP, uk, ul, um int32
	var f6, un, uo, up, lQ, lR, uq, lS, ur, us, ut, lT, uu, lU, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, lV, lW, uv, as, bX, bc, bY, dq, dr, ds, ag, bZ int32
	var bd, b0, dt, du, b1, dv, dw, b2, b3, dx, aO, dy, b4, uw, ux, uy int32
	var uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, be, bf, bg, bh, bi int32
	var bj, b5, bk, aP, aQ, aR, aS, aT, at, b6, b7, b8, b9, T, w, uK int32
	var uL, uM, uN, uO, uP, uQ, lX, lY, lZ, l6, gu, l7, uR, uS, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, U, H, I, V, E, u1, u2, u3 int32
	var gv, gw, l8, l9, gx, gy, bl, bm, bn, gz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, ob, oj, pC, pK, pP, pV, pZ, qa, qe, qi, qm, qw, qQ, qX, ro
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rr, rz, rR, rU, r0, r2, r7, sa, sf, si, sl, sn, sp, sr, st, sv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sx, sz, sE, sI, sK, s2, s5, tf, tj, to, tv, tx, tI, tK, tO, tQ
	_, _, _, _, _ = us, uw, uC, uV, uX
	h = 0
	ma = m.G0
	e = ma - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if mb != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	gA = l1 + 52
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if md&1 != 0 {
		goto aQ
	}
	gG = gA
aR:
	mf = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.StepsLeft = b - 1
	c = Fn14107(m, l0, 0, mc, mf)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ca == 0 {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	mh = *(*int32)(unsafe.Add(a, uint32(gH)+536))
	if mh == 0 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	Fn13923(m, gH, ca)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	ml = mk | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(ml)
	if c == 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mm + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if mn&2 == 0 {
		goto Q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gJ
	m.StepsLeft = b - 1
	Fn13985(m, l0, 8528897, e+32)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mt = ms | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mt)
	U = l1
	H = l2
	I = l3
	V = e
	E = i
b:
	m.StepsLeft = b - 1
	Fn14362(m, E, U)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if H != 0 {
		goto aW
	}
aX:
	if I != 0 {
		goto aY
	}
R:
	m.G0 = V + 128
	m.StepsLeft = b
	return
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(gA)))
	if gC == 0 {
		goto aZ
	}
	dz = gB + 12
	gD = -1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = gD + 1
	me = *(*int32)(unsafe.Add(a, uint32(dz)))
	if me != gC {
		dz = dz + 16
		gD = gE
		goto a0
	}
	gF = gE
a1:
	gG = gB + gF<<4
	goto aR
aZ:
	gF = -32768
	goto a1
a:
	m.StepsLeft = b
	return
aS:
	mi = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	gI = mi - 1
	*(*int32)(unsafe.Add(a, uint32(ca)+24)) = gI
	if gI != 0 {
		goto P
	}
	goto aT
Q:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if gP == 0 {
		goto a2
	}
	mu = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	dD = mu + 12
	gQ = -1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = gQ + 1
	mv = *(*int32)(unsafe.Add(a, uint32(dD)))
	if mv != gP {
		dD = dD + 16
		gQ = gR
		goto a3
	}
	dE = gR
a4:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if mw == 0 {
		goto a5
	}
a6:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if mz&1 == 0 {
		goto a7
	}
S:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gT
	p = gT
a8:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	mC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= mC {
		goto a9
	}
	K = h
ba:
	if J != 1 {
		goto bb
	}
bc:
	m.StepsLeft = b - 1
	mF = Fn14564(m, l0, c)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if mF != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
bd:
	m.StepsLeft = b - 1
	mH = Fn14636(m, l0, c, p)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	if mH != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cc = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if mJ&128 == 0 {
		bo = h
		goto T
	}
	if cd == 0 {
		goto be
	}
	ce = cd
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+55)))
	if mK&3 == 2 {
		bo = ce
		goto T
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if gU != 0 {
		ce = gU
		goto bf
	}
	bo = 0
T:
	if cd == 0 {
		goto bg
	}
	dF = cd
	gV = L
	dG = h
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF == bo {
		goto bi
	}
	dH = gV
bj:
	dI = dG + 1
	gW = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if gW != 0 {
		dF = gW
		gV = dH
		dG = dI
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dI + cc
	dJ = dH
	l = bo
	au = dI
U:
	if l5 != 0 {
		goto bk
	}
	ah = dJ
	aU = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ah
	mN = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	m.StepsLeft = b - 1
	g = Fn13946(m, i, base.I64_extend_i32_u(au+(au+mN)<<2+6))
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if g == 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	mP = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	gX = 2
	av = g + mP<<(uint(gX)%32)
	W = av + au<<(uint(gX)%32) + 4
	cf = au + 1
	gY = 0
	gZ = base.B2i32(cf == gY)
	if gZ == gY {
		goto bm
	}
bn:
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cf+W))) = uint8(g0)
	g1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if g1 <= g0 {
		goto V
	}
	g2 = g1 << 2
	if g2 == 0 {
		goto V
	}
	base.MemoryFill(m, g, int32(255), g2)
V:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = gv
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = gv
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = gv
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 512
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g3 == 0 {
		goto bo
	}
	f = g3
bp:
	mU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mU <= 0 {
		goto bq
	}
	g5 = l2 + 8
	aw = 0
	dK = h
	dL = -1
	dM = h
	cg = h
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto bs
	}
bt:
	dN = g5 + aw<<4
	X = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	ch = 0
	if X == ch {
		ci = ch
		goto W
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if g6 == 0 {
		ci = ch
		goto W
	}
	dO = X + 1
	g7 = g6
	g8 = ch
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g7&255)+uint32(_consts[15]))))
	g9 = mY + g8
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if ha != 0 {
		dO = dO + 1
		g7 = ha
		g8 = g9
		goto bu
	}
	ci = g9
W:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	hb = ci & 255
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci&15)+64)))
	he = hc + hd*12
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(he)+7)))
	if hb != m0 {
		goto X
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(he)))
	dP = X
	dQ = m1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dR == hf {
		goto bw
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[15]))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[15]))))
	if m2 != m3 {
		goto X
	}
bx:
	hg = 1
	dP = dP + hg
	dQ = dQ + hg
	goto bv
aU:
	cb = gK
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cb)))
	dA = mo
	dB = gJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC == gL {
		goto bA
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[15]))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[15]))))
	if mp != mq {
		goto bB
	}
bC:
	gM = 1
	dA = dA + gM
	dB = dB + gM
	goto bz
bB:
	gN = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if gN != 0 {
		cb = gN
		goto by
	}
	goto aV
bA:
	if dC != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cb
	goto Q
a2:
	dE = -32768
	goto a4
a7:
	m.StepsLeft = b - 1
	mA = Fn14634(m, l0, c, 130, l2, e+56)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	p = mA
	goto a8
a5:
	mx = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(mx)+28))
	if gS == 0 {
		goto S
	}
	my = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if my == 0 {
		goto S
	}
	goto a6
a9:
	mD = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = mD
	goto ba
bb:
	mE = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < mE {
		goto bd
	}
	goto bc
be:
	dJ = L
	l = h
	au = h
	goto U
bg:
	dJ = L
	l = bo
	au = h
	goto U
bi:
	dH = dG + cc
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	mM = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	ah = mM
	aU = mL
	goto bl
bm:
	base.MemoryFill(m, W, int32(1), cf)
	goto bn
Y:
	uR = *(*int32)(unsafe.Add(a, _consts[16]))
	if uR != 0 {
		goto bD
	}
bE:
	uZ = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	m.T0[uZ].(func(*base.Module, int32))(m, gu)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	U = lX
	H = lY
	I = lZ
	V = l6
	E = l7
	goto b
Z:
	uK = *(*int32)(unsafe.Add(a, uint32(w)+364))
	if uint32(uK) <= uint32(T) {
		goto aa
	}
	uL = *(*int32)(unsafe.Add(a, uint32(w)+356))
	if uint32(uL) <= uint32(T) {
		goto bF
	}
	uN = *(*int32)(unsafe.Add(a, uint32(w)+360))
	if uint32(T) < uint32(uN) {
		goto aa
	}
	uO = *(*int32)(unsafe.Add(a, uint32(w)+344))
	*(*int32)(unsafe.Add(a, uint32(T))) = uO
	*(*int32)(unsafe.Add(a, uint32(w)+344)) = T
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
d:
	if at == 0 {
		lX = aP
		lY = aQ
		lZ = aR
		l6 = aS
		gu = aT
		l7 = at
		goto Y
	}
	b6 = aP
	b7 = aQ
	b8 = aR
	b9 = aS
	T = aT
	w = at
	goto Z
bo:
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if mQ == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	g4 = Fn14112(m, l0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if g4 == 0 {
		aP = l1
		aQ = l2
		aR = l3
		aS = e
		aT = g
		at = i
		goto d
	}
	f = g4
	goto bp
bG:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mS = mR | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mS)
	goto bH
ab:
	bq = ax + co
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if nx&96 == 0 {
		goto ac
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	hw = ny
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend16_s(hw) <= 0 {
		goto ac
	}
	hx = 0
	cp = g
	ea = 8
	hy = hx
	cq = hx
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 0 <= nz {
		br = cq
		goto p
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = nA + ea
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(hz+2))))
	if nB&96 == 0 {
		br = cq
		goto p
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
	if eb == 0 {
		goto q
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nC != 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ec == 0 {
		goto q
	}
	nD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if eb <= nD {
		goto bK
	}
q:
	cr = 0
ad:
	if ax&255 != 0 {
		goto bL
	}
	hC = cr & 65533
bM:
	if hC&65535 == 0 {
		br = cq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 99999
	br = 1
p:
	hD = hy + 1
	hE = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if hD < hE {
		cp = cp + 4
		ea = ea + 12
		hy = hD
		cq = br
		goto bJ
	}
	if br != 0 {
		hw = hE
		goto bI
	}
ac:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nH == 1 {
		goto bN
	}
	l8 = 0
bO:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = l8
	hF = base.B2i32(l4 == 5)
	aW = bq & 255
	cs = 0
	nI = *(*int32)(unsafe.Add(a, uint32(l0)))
	l9 = *(*int64)(unsafe.Add(a, uint32(nI)+32))
	if l9&16384 == 0 {
		goto r
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nJ != 0 {
		goto r
	}
	if g == 0 {
		goto bP
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if hW == 0 {
		goto bQ
	}
	bs = hW
	aX = 1
	ek = cs
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if hX <= 0 {
		ay = aX
		az = ek
		goto g
	}
	el = bs + 36
	hY = hX
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(el)))
	nS = *(*int32)(unsafe.Add(a, uint32(g+hZ<<2)))
	if 0 <= nS {
		goto ae
	}
	if aW != 0 {
		goto bT
	}
bU:
	h0 = hY - 1
	if h0 != 0 {
		el = el + 8
		hY = h0
		goto bS
	}
	ay = aX
	az = ek
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if h6 != 0 {
		bs = h6
		aX = ay
		ek = az
		goto bR
	}
	er = ay
	es = az
bV:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if h7 != 0 {
		goto bW
	}
	ev = cs
bX:
	ic = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	if ic != 0 {
		goto bY
	}
	ie = cv + 60
	ig = cv - -64
bZ:
	ih = 75670236
	ii = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ii == 0 {
		ez = ih
		goto s
	}
	ij = ig
	ik = ii
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ij)))
	nY = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	if ev != nY {
		goto af
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	ew = nZ
	ex = et
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if ey == il {
		goto b2
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[15]))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[15]))))
	if n0 != n1 {
		goto af
	}
b3:
	im = 1
	ew = ew + im
	ex = ex + im
	goto b1
bq:
	ax = h
	hv = -1
	aV = h
	co = h
	goto ab
b4:
	ax = bp
	hv = d5
	aV = d6
	co = d7
	goto ab
bs:
	mV = *(*int32)(unsafe.Add(a, uint32(g5+aw<<4)))
	m.StepsLeft = b - 1
	mW = Fn14542(m, e+60, mV)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if mW != 0 {
		aP = l1
		aQ = l2
		aR = l3
		aS = e
		aT = g
		at = i
		goto d
	}
	goto bt
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	no = *(*int32)(unsafe.Add(a, uint32(ht)+372))
	if no == 0 {
		goto ah
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+201)))
	if np != 0 {
		goto ah
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)))
	nr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ns = *(*int32)(unsafe.Add(a, uint32(nr+dE<<4)))
	m.StepsLeft = b - 1
	nt = Fn14532(m, l0, 23, nq, hs, ns)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	switch nt {
	case 0:
		bp = d4
		goto t
	case 1:
		b6 = l1
		b7 = l2
		b8 = l3
		b9 = e
		T = g
		w = i
		goto Z
	default:
	}
	d9 = 0
	if N < d9 {
		bp = d9
		goto t
	}
	nv = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if d8 == nv {
		bp = d9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g+d8<<2))) = -1
ah:
	bp = d4
t:
	hu = aw + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hu < nw {
		aw = hu
		dK = bp
		dL = d5
		dM = d6
		cg = d7
		goto br
	}
	goto b4
u:
	*(*int32)(unsafe.Add(a, uint32(g+N<<2))) = aw
	nn = *(*int32)(unsafe.Add(a, uint32(d0+N*12)))
	d4 = dZ
	hs = nn
	d5 = d1
	d6 = d2
	d7 = d3
	d8 = N
	goto ag
b5:
	if 0 <= N {
		goto b6
	}
	if l != 0 {
		goto ai
	}
	cl = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cl+X))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[18]))))
	if dW == hp {
		goto b8
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[15]))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[15]))))
	if nd == ne {
		goto aj
	}
	cm = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cm+X))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[19]))))
	if dX == hq {
		goto ca
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[15]))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[15]))))
	if nf == ng {
		goto ak
	}
	cn = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cn+X))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[20]))))
	if dY == hr {
		goto cc
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[15]))))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[15]))))
	if nh != ni {
		goto ai
	}
cd:
	cn = cn + 1
	goto cb
v:
	goto b5
X:
	hh = 1
	hi = base.I32_extend16_s(mZ)
	if hi <= hh {
		goto ce
	}
	hj = hi
cf:
	cj = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = hc + cj*12
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+7)))
	if m4 != hb {
		goto al
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(hk)))
	dS = X
	dT = m5
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if dU == hl {
		goto ci
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[15]))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[15]))))
	if m6 != m7 {
		goto al
	}
cj:
	hm = 1
	dS = dS + hm
	dT = dT + hm
	goto ch
bw:
	if dR != 0 {
		goto bx
	}
	N = hd
	goto v
ce:
	hj = hh
	goto cf
ck:
	N = -1
	goto v
al:
	hn = cj + 1
	if hn != hj {
		cj = hn
		goto cg
	}
	goto ck
ci:
	if dU != 0 {
		goto cj
	}
	N = cj
	goto v
b6:
	m8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if m8 == N {
		goto cl
	}
	dV = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(ck+N*12)+10)))
	if base.B2i32(l == dV)|base.B2i32(ho&1 == dV) == dV {
		goto cm
	}
	if ho&96 == 0 {
		goto cn
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ck+N*12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nb
	m.StepsLeft = b - 1
	Fn13985(m, l0, 9045813, e+16)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	aP = l1
	aQ = l2
	aR = l3
	aS = e
	aT = g
	at = i
	goto d
cl:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = *(*int32)(unsafe.Add(a, uint32(dN)))
	dZ = 1
	d0 = m9
	d1 = aw
	d2 = na
	d3 = cg
	goto u
cm:
	dZ = dK
	d0 = ck
	d1 = dL
	d2 = dM
	d3 = 1
	goto u
cn:
	dZ = dK
	d0 = ck
	d1 = dL
	d2 = dM
	d3 = cg
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	m.StepsLeft = b - 1
	Fn13985(m, l0, 8530175, e)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	nm = nl | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(nm)
	aP = l1
	aQ = l2
	aR = l3
	aS = e
	aT = g
	at = i
	goto d
aj:
	cl = cl + 1
	goto b7
w:
	nj = *(*int32)(unsafe.Add(a, uint32(dN)))
	d4 = 1
	hs = 8917984
	d5 = aw
	d6 = nj
	d7 = cg
	d8 = -1
	goto ag
b8:
	if dW == 0 {
		goto w
	}
	goto aj
ak:
	cm = cm + 1
	goto b9
ca:
	if dX == 0 {
		goto w
	}
	goto ak
cc:
	if dY != 0 {
		goto cd
	}
	goto w
bK:
	hA = *(*int32)(unsafe.Add(a, uint32(ec+eb<<4-8)))
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gw
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gw
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gw
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 8645
	hB = 0
	if hA == hB {
		cr = hB
		goto ad
	}
	m.StepsLeft = b - 1
	nE = Fn14111(m, e+96, hA)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	cr = nG
	goto ad
bL:
	hC = cr
	goto bM
bN:
	l8 = -1
	goto bO
x:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iA == 0 {
		goto co
	}
	iB = 0
	F = iA
	aZ = hF
	cA = iB
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aW != iB)|base.B2i32(1 < uint32(z))|base.B2i32(F == l) == 0 {
		goto cq
	}
cr:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iF = od + 1
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(F)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iF + oe
	cB = iF
	cC = aZ
am:
	if cB != 0 {
		iO = cB
		eM = cC
		goto cs
	}
	eL = cC
an:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+W)+1)) = uint8(iN)
	iO = iN
	eM = eL
cs:
	*(*int32)(unsafe.Add(a, uint32(av+cA<<2))) = iO
	iP = cA + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if iQ != 0 {
		F = iQ
		aZ = eM
		cA = iP
		goto cp
	}
	eN = eM
	bu = iP
ct:
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iR = oq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iR
	eO = av + bu<<2
	*(*int32)(unsafe.Add(a, uint32(eO))) = iR
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eN
	iS = 0
	if base.B2i32(eN == iS)|gZ == iS {
		goto cu
	}
cv:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if or == 0 {
		goto cw
	}
cx:
	iT = 0
	m.StepsLeft = b - 1
	Fn14535(m, l0, base.B2i32(p|z != iT), dE)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	iU = 0
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if eP != 1 {
		goto cy
	}
	cE = iU
	k = iT
	i0 = h
	a0 = iU
	Y = h
cz:
	if J != 2 {
		goto cA
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = oy
	if K != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn14637(m, l0, c, l3, ah)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eS = i1
	eT = l0
cC:
	m.StepsLeft = b - 1
	oA = Fn14542(m, e+60, l3)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA != 0 {
		goto cD
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	i2 = oC
	i3 = eS
	i4 = 1
	i5 = eT
cE:
	i6 = i2
	bw = i4
	Z = i3
	aa = i5
cF:
	if i6&255 == 1 {
		goto cG
	}
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jZ = 1
	u = ri - jZ
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if rj&jZ == 0 {
		Q = h
		goto k
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if rk != 0 {
		Q = h
		goto k
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if rl|l5 != 0 {
		Q = h
		goto k
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	if rm&8 != 0 {
		Q = h
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fo = rn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fo
	m.StepsLeft = b - 1
	ro = Fn14398(m, f, 72, 0, fo)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	Q = fo
k:
	if bw == 0 {
		goto ao
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if rq&128 != 0 {
		goto ao
	}
	j0 = 0
	m.StepsLeft = b - 1
	rr = Fn14399(m, f, 76, j0, cE, k)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fp + 1
	m.StepsLeft = b - 1
	rt = Fn14399(m, f, 119, fp, 0, cE)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	al = j0
	aD = 0
	ab = ah
	c1 = bu
	am = fp
	aE = rt
	ac = h
ap:
	if K == 0 {
		goto cH
	}
	fu = al
	j7 = ab
	j8 = base.I32_extend16_s(ac)
	j9 = c1
	ka = am
	kb = ac
cI:
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if kc != 0 {
		goto cJ
	}
	kd = l0
cK:
	ke = 1
	*(*uint8)(unsafe.Add(a, uint32(kd)+20)) = uint8(ke)
	bO = fu
	af = fu
	j = j7
	a5 = j8
	s = h
	aL = j9
	o = ka
	a6 = K
	S = h
	bP = kb
	a7 = 1
	a8 = ke
y:
	ky = 0
	if l5 != 0 {
		goto cL
	}
	if base.B2i32(s != 2)&bw != 0 {
		goto cM
	}
cN:
	if J == 2 {
		goto l
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = fC
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fC
	if s == fC {
		goto aq
	}
	if 0 <= a6 {
		goto cO
	}
cP:
	if 0 <= aL {
		goto cQ
	}
cR:
	if s != 2 {
		goto aq
	}
	if 0 < au+(aL^-1)>>31 {
		goto cS
	}
aq:
	m.StepsLeft = b - 1
	r7 = Fn14640(m, l0, c, 114, 0, L, W, e+96, e+48)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
l:
	if s != 0 {
		goto cT
	}
	if l|a7 != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	sz = Fn14398(m, f, 35, o, u)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fE = sB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fE
	m.StepsLeft = b - 1
	sC = Fn14398(m, f, 136, o, k)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sE = Fn14399(m, f, 30, j, fE, k)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	n = fE
	C = sC
e:
	if ax&255 != 0 {
		goto cV
	}
cW:
	if p|co|z == 0 {
		goto ar
	}
	if z != 0 {
		goto cX
	}
	kH = 0
cY:
	m.StepsLeft = b - 1
	sQ = Fn14651(m, l0, p, l2, 0, 3, c, l4)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	sS = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < sS {
		goto cZ
	}
c0:
	if l|ax&255 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	s5 = Fn14398(m, f, 81, k, Y)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
ar:
	kY = 1
	m.StepsLeft = b - 1
	dg = Fn14651(m, l0, p, l2, kY, kY, c, l4)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	if dg == 0 {
		goto c1
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if s9&96 == 0 {
		di = dg
		bR = bQ
		goto z
	}
	if bQ <= 0 {
		fP = a8
		goto as
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = 0
	fK = ta + 10
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	kZ = 31
	if uint32(kZ) <= uint32(dh) {
		goto c3
	}
	k0 = dh
c4:
	k1 = 0
	if base.B2i32(tb&96 == 0)|base.B2i32(int32(uint32(dg)>>(uint(k0)%32))&1 == k1) == k1 {
		goto c5
	}
	k2 = dh + 1
	if bQ != k2 {
		dh = k2
		fK = fK + 12
		goto c2
	}
	di = dg
	bR = bQ
z:
	if base.I32_extend16_s(bR) <= 0 {
		fP = a8
		goto as
	}
	tc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	v = a0
	fL = 10
	ba = 0
	fM = g
	k3 = bR & 65535
	aM = a8
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if td == ba {
		goto c7
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(ti+fL))))
	if k6&96 != 0 {
		goto c8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 0 <= fO {
		goto c9
	}
	if int32(uint32(di)>>(uint(ba)%32))&1|(base.B2i32(tc&1 == 0)|base.B2i32(31 < uint32(ba))) != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	to = Fn14398(m, f, 76, 0, v)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	aN = v
	ar = aM
f:
	k8 = 1
	k9 = ba + k8
	la = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if k9 < la {
		v = aN + k8
		fL = fL + 12
		ba = k9
		fM = fM + 4
		k3 = la
		aM = ar
		goto c6
	}
	fP = ar
as:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if tq&96 != 0 {
		goto db
	}
dc:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ts&1 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn14546(m, f, c, a0)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14653(m, l0, p, 130, l2, 1, c, k, l4, n)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	if J == 2 {
		as = l0
		bX = l1
		bc = l2
		bY = l3
		dq = l4
		dr = l5
		ds = c
		ag = f
		bZ = e
		bd = n
		b0 = g
		dt = k
		du = s
		b1 = i
		dv = o
		dw = u
		b2 = p
		b3 = Z
		dx = C
		aO = Q
		dy = S
		b4 = aa
		goto A
	}
	if l != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	tx = Fn14399(m, f, 30, j, n, k)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
de:
	lb = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < lb {
		goto df
	}
dg:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if tE&96 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn14652(m, l0, a0, c)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
at:
	if J == 2 {
		as = l0
		bX = l1
		bc = l2
		bY = l3
		dq = l4
		dr = l5
		ds = c
		ag = f
		bZ = e
		bd = n
		b0 = g
		dt = k
		du = s
		b1 = i
		dv = o
		dw = u
		b2 = p
		b3 = Z
		dx = C
		aO = Q
		dy = S
		b4 = aa
		goto A
	}
	lf = 255
	lg = bq & lf
	m.StepsLeft = b - 1
	Fn14654(m, l0, c, av, j, aU, Y, k, lg, l4&lf, n, e+52, g, 0)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	tH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if tH|lg == 0 {
		goto au
	}
	if l != 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	tK = Fn14399(m, f, 30, j, n, k)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
au:
	if z != 0 {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	Fn14656(m, l0, c, j, aU, av, -1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if fP != 0 {
		goto dk
	}
dl:
	lh = 0
	if base.B2i32(bq&255 == lh)&base.B2i32(uint32(z) <= 1) == lh {
		goto dm
	}
dn:
	if z != 0 {
		goto do
	}
	if s == 2 {
		goto dp
	}
	lV = 4
dq:
	lW = 0
	m.StepsLeft = b - 1
	Fn14657(m, l0, c, j, aU, Y, av, lV, lW, lW)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	as = l0
	bX = l1
	bc = l2
	bY = l3
	dq = l4
	dr = l5
	ds = c
	ag = f
	bZ = e
	bd = n
	b0 = g
	dt = k
	du = s
	b1 = i
	dv = o
	dw = u
	b2 = p
	b3 = Z
	dx = C
	aO = Q
	dy = S
	b4 = aa
A:
	if aO != 0 {
		goto dr
	}
ds:
	if b2 != 0 {
		goto dt
	}
du:
	switch du - 1 {
	case 0:
		goto av
	case 1:
		goto dv
	default:
	}
	m.StepsLeft = b - 1
	Fn14600(m, ag, bd)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uC = Fn14398(m, ag, 39, dv, dx)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
av:
	m.StepsLeft = b - 1
	Fn14600(m, ag, dw)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	if uF != 0 {
		goto B
	}
	uG = *(*int32)(unsafe.Add(a, uint32(as)+116))
	if dr|uG != 0 {
		goto B
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(as)+28)))
	if uH&2 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn14644(m, as)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
B:
	if aO == 0 {
		be = bX
		bf = bc
		bg = bY
		bh = bZ
		bi = b0
		bj = b1
		b5 = b3
		bk = b4
		goto m
	}
	m.StepsLeft = b - 1
	Fn14645(m, ag, aO, 8781500)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	be = bX
	bf = bc
	bg = bY
	bh = bZ
	bi = b0
	bj = b1
	b5 = b3
	bk = b4
m:
	if bk == 0 {
		aP = be
		aQ = bf
		aR = bg
		aS = bh
		aT = bi
		at = bj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+280)) = b5
	aP = be
	aQ = bf
	aR = bg
	aS = bh
	aT = bi
	at = bj
	goto d
aw:
	z = iz
	goto x
r:
	iz = 0
	goto aw
C:
	if eG != 0 {
		iz = eF
		goto aw
	}
	goto r
bP:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if hG == 0 {
		goto dw
	}
	hH = hG
	hI = 0
	ee = ed + 1
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = (hI + hH&223) * -1640531535
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if hK != 0 {
		hH = hK
		hI = hJ
		ee = ee + 1
		goto dx
	}
	ef = hJ
dy:
	hL = *(*int32)(unsafe.Add(a, uint32(ct)+68))
	if hL != 0 {
		goto dz
	}
	hN = ct + 60
	hO = ct - -64
dA:
	hP = 75670236
	hQ = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hQ == 0 {
		ej = hP
		goto D
	}
	hR = hO
	hS = hQ
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(hR)))
	nM = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if ef != nM {
		goto ax
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	eg = nN
	eh = ed
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ei == hT {
		goto dD
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[15]))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+uint32(_consts[15]))))
	if nO != nP {
		goto ax
	}
dE:
	hU = 1
	eg = eg + hU
	eh = eh + hU
	goto dC
dw:
	ef = 0
	goto dy
dz:
	nK = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	nL = base.I32_rem_u_s(ef, nK)
	hM = hL + nL<<3
	hN = hM
	hO = hM + 4
	goto dA
D:
	nQ = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if nQ != 0 {
		goto dF
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eF = 1
	eG = base.B2i32(nR != 0)
	goto C
dG:
	ej = hP
	goto D
ax:
	hV = hS - 1
	if hV != 0 {
		hR = cu
		hS = hV
		goto dB
	}
	goto dG
dD:
	if ei != 0 {
		goto dE
	}
	ej = cu
	goto D
dF:
	z = 1
	goto x
bQ:
	er = 1
	es = cs
	goto bV
dH:
	em = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h1 == 0 {
		goto dI
	}
	en = 1
	if em == 0 {
		ay = aX
		az = en
		goto g
	}
	eo = em
	ep = h1
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if eq == h3 {
		goto dK
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[15]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+uint32(_consts[15]))))
	if nU != nV {
		ay = aX
		az = en
		goto g
	}
dL:
	h4 = 1
	eo = eo + h4
	ep = ep + h4
	goto dJ
ae:
	goto dH
bT:
	nT = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if hZ == nT {
		goto ae
	}
	goto bU
ay:
	ay = 2
	az = h5
	goto g
dI:
	h2 = 1
	if em == 0 {
		h5 = h2
		goto ay
	}
	ay = aX
	az = h2
	goto g
dK:
	if eq != 0 {
		goto dL
	}
	h5 = en
	goto ay
bW:
	h8 = h7
	eu = et + 1
	h9 = cs
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = (h9 + h8&223) * -1640531535
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if ib != 0 {
		h8 = ib
		eu = eu + 1
		h9 = ia
		goto dM
	}
	ev = ia
	goto bX
bY:
	nW = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	nX = base.I32_rem_u_s(ev, nW)
	id = ic + nX<<3
	ie = id
	ig = id + 4
	goto bZ
s:
	io = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if io == 0 {
		eF = er
		eG = es
		goto C
	}
	aY = io
	cx = er
	eA = es
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if ip <= 0 {
		cy = cx
		cz = eA
		goto az
	}
	iq = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	eB = 0
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < iq {
		goto dP
	}
dQ:
	iw = eB + 1
	if iw != ip {
		eB = iw
		goto dO
	}
	cy = cx
	cz = eA
az:
	iy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if iy != 0 {
		aY = iy
		cx = cy
		eA = cz
		goto dN
	}
	eF = cy
	eG = cz
	goto C
dR:
	ez = ih
	goto s
af:
	in = ik - 1
	if in != 0 {
		ij = cw
		ik = in
		goto b0
	}
	goto dR
b2:
	if ey != 0 {
		goto b3
	}
	ez = cw
	goto s
dS:
	if l9&34359738368 != 0 {
		goto aA
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+26)))
	if n9 == 0 {
		goto aA
	}
	z = 2
	goto x
aB:
	goto dS
dP:
	ir = *(*int32)(unsafe.Add(a, uint32(aY+eB<<3)+40))
	bt = 0
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(g+bt<<2)))
	if n2 < 0 {
		goto dU
	}
dV:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = n4 + bt*12
	if ir != 0 {
		goto dW
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(is)+10)))
	if n8&1 != 0 {
		goto aB
	}
E:
	iv = bt + 1
	if iv != iq {
		bt = iv
		goto dT
	}
	goto dQ
dU:
	if aW == 0 {
		goto E
	}
	n3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if bt != n3 {
		goto E
	}
	goto dV
dW:
	n5 = *(*int32)(unsafe.Add(a, uint32(is)))
	eC = n5
	eD = ir
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if eE == it {
		goto dY
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[15]))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(it)+uint32(_consts[15]))))
	if n6 != n7 {
		goto E
	}
dZ:
	iu = 1
	eC = eC + iu
	eD = eD + iu
	goto dX
dY:
	if eE != 0 {
		goto dZ
	}
	goto aB
aA:
	oa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if oa == c {
		goto d0
	}
	ix = cx
d1:
	cy = ix
	cz = 1
	goto az
d0:
	ix = 2
	goto d1
co:
	eN = hF
	bu = 0
	goto ct
aC:
	of = int32(*(*uint16)(unsafe.Add(a, uint32(F)+50)))
	if of == 0 {
		eL = aZ
		goto an
	}
	iG = 0
	eH = iG
	eI = 8
	iH = iG
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iI = int32(*(*int16)(unsafe.Add(a, uint32(og+eH))))
	if 0 <= iI {
		goto d3
	}
	oi = *(*int32)(unsafe.Add(a, uint32(F)+40))
	iJ = *(*int32)(unsafe.Add(a, uint32(oi+eI)))
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gy
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gy
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gy
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 8645
	if iJ != 0 {
		goto d4
	}
	eJ = 0
d5:
	if ax&255 != 0 {
		goto d6
	}
	iK = eJ & 65533
d7:
	if iK&65535 != 0 {
		goto aD
	}
d8:
	iL = iH + 1
	om = int32(*(*uint16)(unsafe.Add(a, uint32(F)+50)))
	if uint32(iL) < uint32(om) {
		eH = eH + 2
		eI = eI + 16
		iH = iL
		goto d2
	}
	eL = aZ
	goto an
cq:
	iC = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if iC == 0 {
		goto aC
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gx
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gx
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gx
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 8645
	m.StepsLeft = b - 1
	ob = Fn14111(m, e+96, iC)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if ax&255 != 0 {
		goto d9
	}
	iE = iD & 65533
ea:
	if iE == 0 {
		goto aC
	}
	goto cr
d9:
	iE = iD
	goto ea
eb:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eK = on + 1
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eK + oo
	if l4 != 11 {
		cB = eK
		cC = aZ
		goto am
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(F)+54)))
	if op == 5 {
		goto ec
	}
	iM = aZ
ed:
	cB = eK
	cC = iM
	goto am
aD:
	goto eb
d3:
	oh = *(*int32)(unsafe.Add(a, uint32(g+iI<<2)))
	if oh < 0 {
		goto d8
	}
	goto aD
d4:
	m.StepsLeft = b - 1
	oj = Fn14111(m, e+96, iJ)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	eJ = ol
	goto d5
d6:
	iK = eJ
	goto d7
ec:
	iM = 1
	goto ed
cu:
	base.MemoryFill(m, W, int32(1), cf)
	goto cv
cw:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	ot = os | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+153)) = uint8(ot)
	goto cx
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cD = iV + 1
	ov = *(*int32)(unsafe.Add(a, uint32(eO)))
	if p|co == 0 {
		goto ee
	}
ef:
	ow = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	iW = iV + 2
	eQ = cD + ow
eg:
	iX = eQ + 1
	iY = p | bq&255 | z
	if iY != 0 {
		goto eh
	}
	eR = eQ
ei:
	ox = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eR + ox
	if iY != 0 {
		goto ej
	}
	iZ = cD
ek:
	cE = ov
	k = cD
	i0 = iW
	a0 = eR + 1
	Y = iZ
	goto cz
ee:
	if z == 0 {
		iW = h
		eQ = cD
		goto eg
	}
	goto ef
eh:
	eR = iX
	goto ei
ej:
	iZ = iX
	goto ek
cA:
	bv = 0
	if K == bv {
		eS = bv
		eT = bv
		goto cC
	}
	i6 = eP
	bw = bv
	Z = bv
	aa = h
	goto cF
cB:
	i2 = eP
	i3 = i1
	i4 = 0
	i5 = l0
	goto cE
cD:
	be = l1
	bf = l2
	bg = l3
	bh = e
	bi = g
	bj = i
	b5 = eS
	bk = eT
	goto m
cG:
	eU = 0
	oD = m.G0
	ai = oD - 48
	m.G0 = ai
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i7 == eU {
		A = eU
		goto aE
	}
	cF = i7
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if bx == oE {
		goto em
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	if i8 != 0 {
		cF = i8
		goto el
	}
	A = eU
aE:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + 1
	i9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	O = i9 + 2
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+108))
	oF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if oF <= cG {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cG + 1
	oI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	by = oI + cG*20
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = ja
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ja
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(by))) = 119
	jb = cG
eo:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eV = a1 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eV
	G = a1 + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= oJ {
		goto ep
	}
	bz = eV + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bz
	cK = 0
	m.StepsLeft = b - 1
	bA = Fn14598(m, l0, l1, l3, cK, cK, cK, 4, cK)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if bA == 0 {
		goto F
	}
	py = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < py {
		goto eq
	}
er:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if pI&128 == 0 {
		goto es
	}
	jB = c + 8
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+55)))
	if pS&3 != 2 {
		jB = e9 + 20
		goto et
	}
	pT = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(pT))))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pU <= fb {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fb + 1
	pX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bE = pX + fb*20
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bE))) = 180
ev:
	jC = a1 + 2
	jD = fa + a1 + 3
	fc = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pY <= fc {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fc + 1
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bF = p1 + fc*20
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(bF))) = 82
n:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+46)))
	if p2 != 0 {
		goto ex
	}
	cM = eV + 1
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jH != 0 {
		goto ey
	}
	jI = l0
ez:
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(jI)+20)) = uint8(qc)
	fe = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qd <= fe {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fe + 1
	qg = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bG = qg + fe*20
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(bG))) = 98
eB:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qh <= ff {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ff + 1
	qk = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bH = qk + ff*20
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bH))) = 128
eD:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ql = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ql <= fg {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fg + 1
	qo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bI = qo + fg*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bI))) = 129
	cN = bA
G:
	qp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if qp == 1 {
		goto eF
	}
eG:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qr = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qr <= cO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cO + 1
	qu = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cP = qu + cO*20
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(cP))) = 35
	fh = cO
eI:
	if -1 <= i9 {
		goto eJ
	}
eK:
	m.StepsLeft = b - 1
	Fn14642(m, l0, c)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qA = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qA <= cQ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cQ + 1
	qD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cR = qD + cQ*20
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(cR))) = 7
	fj = cQ
eM:
	qE = *(*int32)(unsafe.Add(a, uint32(d)))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qE)+83)))
	if qF != 0 {
		goto H
	}
	qG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if fj < 0 {
		goto eN
	}
	jN = fj
eO:
	cS = qG + jN*20
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	if qI != 0 {
		goto eP
	}
	if A == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = A
	qK = 244
	*(*uint8)(unsafe.Add(a, uint32(cS)+1)) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = qL + 1
H:
	jO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < jO {
		goto eQ
	}
eR:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jQ != 0 {
		goto eS
	}
	fk = l0
eT:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+27)))
	qO = qN | 2
	*(*uint16)(unsafe.Add(a, uint32(fk)+27)) = uint16(qO)
	jR = fh + 1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qP = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qP <= fl {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fl + 1
	qS = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bL = qS + fl*20
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = jS
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bL))) = 39
eV:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qT = *(*int32)(unsafe.Add(a, uint32(d)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT)+83)))
	if qU != 0 {
		goto eW
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	jT = qV + fh*20
eX:
	*(*int32)(unsafe.Add(a, uint32(jT)+8)) = cT
	qW = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qW <= cT {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cT + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cU = qZ + cT*20
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(cU))) = 123
F:
	m.G0 = ai + 48
	be = l1
	bf = l2
	bg = l3
	bh = e
	bi = g
	bj = i
	b5 = Z
	bk = aa
	goto m
em:
	A = cF
	goto aE
en:
	m.StepsLeft = b - 1
	oG = Fn14125(m, d, 119, q, O, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	jb = oG
	goto eo
aF:
	m.StepsLeft = b - 1
	Fn14642(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if q2 <= cW {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cW + 1
	q5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cX = q5 + cW*20
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(cX))) = 7
	fm = cW
e0:
	q6 = *(*int32)(unsafe.Add(a, uint32(d)))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6)+83)))
	if q7 != 0 {
		goto I
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if fm < 0 {
		goto e1
	}
	jV = fm
e2:
	cY = q8 + jV*20
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	if ra != 0 {
		goto e3
	}
	if A == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = A
	rc = 244
	*(*uint8)(unsafe.Add(a, uint32(cY)+1)) = uint8(rc)
	rd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = rd + 1
I:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < jW {
		goto e4
	}
e5:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jY != 0 {
		goto e6
	}
	fn = l0
e7:
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(fn)+27)))
	rg = rf | 2
	*(*uint16)(unsafe.Add(a, uint32(fn)+27)) = uint16(rg)
	m.StepsLeft = b - 1
	Fn14609(m, bA)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto F
e8:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fd + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cV = q0 + fd*20
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cV))) = 123
	goto aF
ep:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if oK&128 == 0 {
		goto e9
	}
	je = c + 8
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(je)))
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+55)))
	if oT&3 != 2 {
		je = aA + 20
		goto fa
	}
	jf = 0
	oU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jg = int32(*(*int16)(unsafe.Add(a, uint32(oU))))
	jh = *(*int32)(unsafe.Add(a, uint32(g+jg<<2)))
	if jf <= jh {
		goto fb
	}
	oX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn13946(m, oX, 52)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if y == 0 {
		goto fc
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(y))) = bm
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = jk
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	oZ = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(oZ)
	o0 = 76
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	jl = *(*int32)(unsafe.Add(a, uint32(o1)+140))
	if jl <= jk {
		goto fd
	}
fe:
	o3 = jg + 1
	*(*uint16)(unsafe.Add(a, uint32(y)+32)) = uint16(o3)
	aj = y
	ak = aA
c:
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	jm = Fn14493(m, o4, aj)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < o6 {
		goto ff
	}
	cJ = jm
fg:
	m.StepsLeft = b - 1
	Fn14649(m, l0, q, ak, cJ, l1, l3)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	e3 = 0
	if cJ == e3 {
		cN = e3
		goto G
	}
	m.StepsLeft = b - 1
	Fn14131(m, bx, cJ)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	cN = e3
	goto G
e9:
	if aV != 0 {
		goto fh
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn13946(m, oN, 52)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if x == 0 {
		goto fi
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(x))) = bl
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	oP = 65535
	*(*uint16)(unsafe.Add(a, uint32(x)+34)) = uint16(oP)
	oQ = 76
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(oQ)
	oR = *(*int32)(unsafe.Add(a, uint32(l0)))
	jd = *(*int32)(unsafe.Add(a, uint32(oR)+140))
	if cH < jd {
		aj = x
		ak = cH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = jd
	m.StepsLeft = b - 1
	Fn13985(m, l0, 9016202, ai+16)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	aj = x
	ak = cH
	goto c
fh:
	eW = 0
	m.StepsLeft = b - 1
	oL = Fn14551(m, bx, aV, eW, eW)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	aj = oL
	ak = eW
	goto c
fi:
	jc = 0
	aj = jc
	ak = jc
	goto c
fb:
	ji = *(*int32)(unsafe.Add(a, uint32(l2+jh<<4)+8))
	if ji == 0 {
		aj = jf
		ak = aA
		goto c
	}
	jj = 0
	m.StepsLeft = b - 1
	oV = Fn14551(m, bx, ji, jj, jj)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	aj = oV
	ak = aA
	goto c
fc:
	aj = 0
	ak = aA
	goto c
fd:
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = jl
	m.StepsLeft = b - 1
	Fn13985(m, l0, 9016202, ai+32)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto fe
ff:
	eX = g
	t = jm
	eY = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 0 <= jn {
		goto fk
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn13946(m, pg, 52)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if r != 0 {
		goto fl
	}
fm:
	if t == 0 {
		goto fn
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	pq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if pq <= e1 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e1 + 1
	e2 = t + e1<<4
	*(*int32)(unsafe.Add(a, uint32(e2+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e2+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e2+8))) = r
	aB = t
h:
	jt = eY + 1
	pu = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if jt < pu {
		eX = eX + 4
		t = aB
		eY = jt
		goto fj
	}
	cJ = aB
	goto fg
fk:
	jo = *(*int32)(unsafe.Add(a, uint32(l2+8+jn<<4)))
	if jo != 0 {
		goto fp
	}
	cI = 0
fq:
	if t == 0 {
		goto fr
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	pc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if pc <= eZ {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eZ + 1
	e0 = t + eZ<<4
	*(*int32)(unsafe.Add(a, uint32(e0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e0+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e0+8))) = cI
	aB = t
	goto h
fp:
	jp = 0
	m.StepsLeft = b - 1
	o7 = Fn14551(m, bx, jo, jp, jp)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	cI = o7
	goto fq
fr:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pa = Fn14493(m, o9, cI)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aB = pa
	goto h
fs:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pe = Fn14562(m, pd, t, cI)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	aB = pe
	goto h
fl:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(r))) = bn
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = jq
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	pi = 65535
	*(*uint16)(unsafe.Add(a, uint32(r)+34)) = uint16(pi)
	pj = 76
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(pj)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)))
	jr = *(*int32)(unsafe.Add(a, uint32(pk)+140))
	if jr <= jq {
		goto ft
	}
fu:
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(js)
	pm = eY + js
	*(*uint16)(unsafe.Add(a, uint32(r)+32)) = uint16(pm)
	goto fm
ft:
	*(*int32)(unsafe.Add(a, uint32(ai))) = jr
	m.StepsLeft = b - 1
	Fn13985(m, l0, 9016202, ai)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto fu
fn:
	pn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	po = Fn14493(m, pn, r)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	aB = po
	goto h
fo:
	pr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ps = Fn14562(m, pr, t, r)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	aB = ps
	goto h
eq:
	ju = a1 + 3
	e4 = g
	a2 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 0 <= jv {
		goto fw
	}
	jw = a2 + ju
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pB <= e5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e5 + 1
	pE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bB = pE + e5*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = jw
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bB))) = 180
fy:
	jx = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if jx <= 0 {
		goto aG
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	pG = 1
	*(*uint16)(unsafe.Add(a, uint32(pF+jx*20-18))) = uint16(pG)
aG:
	jy = a2 + 1
	pH = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if jy < pH {
		e4 = e4 + 4
		a2 = jy
		goto fv
	}
	goto er
fw:
	pz = *(*int32)(unsafe.Add(a, uint32(l2+8+jv<<4)))
	m.StepsLeft = b - 1
	Fn14531(m, l0, pz, a2+ju)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto aG
fx:
	m.StepsLeft = b - 1
	pC = Fn14125(m, d, 180, P, a2, jw)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto fy
es:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pJ <= e6 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e6 + 1
	pM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bC = pM + e6*20
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = jz
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = jz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bC))) = 136
fA:
	e7 = a1 + 2
	if aV != 0 {
		goto fB
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pO <= e8 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e8 + 1
	pR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bD = pR + e8*20
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = jA
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bD))) = 136
	goto n
fz:
	m.StepsLeft = b - 1
	pK = Fn14125(m, d, 136, P, G, 0)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn14531(m, l0, aV, e7)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	goto n
fC:
	m.StepsLeft = b - 1
	pP = Fn14125(m, d, 136, P, e7, 0)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto n
eu:
	m.StepsLeft = b - 1
	pV = Fn14125(m, d, 180, P, fa, G)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	goto ev
ew:
	m.StepsLeft = b - 1
	pZ = Fn14125(m, d, 82, jD, jC, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto n
ex:
	jF = *(*int32)(unsafe.Add(a, uint32(d)))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+83)))
	if p3 == 0 {
		goto fD
	}
fE:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if fd < p9 {
		goto e8
	}
	jG = 0
	m.StepsLeft = b - 1
	qa = Fn14125(m, d, 123, P, jG, jG)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto aF
fD:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cL = p4 + jb*20
	p5 = int32(*(*int8)(unsafe.Add(a, uint32(cL)+1)))
	p6 = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	m.StepsLeft = b - 1
	Fn14129(m, jF, p5, p6)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 0
	p8 = 191
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(p8)
	goto fE
ey:
	jI = jH
	goto ez
eA:
	m.StepsLeft = b - 1
	qe = Fn14125(m, d, 98, G, O, cM)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto eB
eC:
	m.StepsLeft = b - 1
	qi = Fn14125(m, d, 128, q, bz, 0)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto eD
eE:
	m.StepsLeft = b - 1
	qm = Fn14125(m, d, 129, q, cM, bz)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	cN = bA
	goto G
eF:
	m.StepsLeft = b - 1
	Fn14609(m, cN)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	goto eG
eH:
	jK = 0
	m.StepsLeft = b - 1
	qs = Fn14125(m, d, 35, q, jK, jK)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	fh = qs
	goto eI
eJ:
	bJ = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = bJ + G
	fi = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qv <= fi {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fi + 1
	qy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bK = qy + fi*20
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bK))) = 95
fH:
	jM = bJ + 1
	if O != jM {
		bJ = jM
		goto fF
	}
	goto eK
fG:
	m.StepsLeft = b - 1
	qw = Fn14125(m, d, 95, q, bJ, jL)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto fH
eL:
	m.StepsLeft = b - 1
	qB = Fn14125(m, d, 7, 0, O, G)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	fj = qB
	goto eM
eN:
	qH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jN = qH - 1
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn14115(m, d, cS, A, -12)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	goto H
eQ:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if l4 == 11 {
		goto fI
	}
	jP = l4
fJ:
	*(*uint16)(unsafe.Add(a, uint32(qM+jO*20-18))) = uint16(jP)
	goto eR
fI:
	jP = 2
	goto fJ
eS:
	fk = jQ
	goto eT
eU:
	m.StepsLeft = b - 1
	qQ = Fn14125(m, d, 39, q, jR, 0)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	goto eV
eW:
	jT = 75670256
	goto eX
eY:
	jU = 0
	m.StepsLeft = b - 1
	qX = Fn14125(m, d, 123, q, jU, jU)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto F
eZ:
	m.StepsLeft = b - 1
	q3 = Fn14125(m, d, 7, 0, O, G)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	fm = q3
	goto e0
e1:
	q9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jV = q9 - 1
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn14115(m, d, cY, A, -12)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	goto I
e4:
	re = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if l4 == 11 {
		goto fK
	}
	jX = l4
fL:
	*(*uint16)(unsafe.Add(a, uint32(re+jW*20-18))) = uint16(jX)
	goto e5
fK:
	jX = 2
	goto fL
e6:
	fn = jY
	goto e7
i:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if rN&128 != 0 {
		goto fM
	}
	m.StepsLeft = b - 1
	rR = Fn14398(m, f, 136, ad, k)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if R == 0 {
		goto fN
	}
	ku = 0
	if ao == ku {
		fA = R
		fB = ku
		goto aH
	}
	m.StepsLeft = b - 1
	Fn14599(m, f, ao)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	fA = R
	fB = 0
aH:
	bO = B
	af = aF
	j = ad
	a5 = 0
	s = fA
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = fB
	a8 = aJ
	goto y
fO:
	c2 = 4
	if p != 0 {
		bN = c2
		goto o
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bq&255|(rG|z) != 0 {
		bN = c2
		goto o
	}
	rH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if rH != 0 {
		bN = c2
		goto o
	}
	if l3 != 0 {
		goto fP
	}
fQ:
	bN = 12
o:
	fv = 0
	m.StepsLeft = b - 1
	an = Fn14598(m, l0, l1, l3, fv, fv, fv, bN, aU)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if an == 0 {
		be = l1
		bf = l2
		bg = l3
		bh = e
		bi = g
		bj = i
		b5 = Z
		bk = aa
		goto m
	}
	fw = 1
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(an)+48)))
	c3 = rK & fw
	gz = *(*int64)(unsafe.Add(a, uint32(an)+20))
	a4 = base.I32_wrap_i64(int64(uint64(gz) >> 32))
	c4 = base.I32_wrap_i64(gz)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+46)))
	if fx == fw {
		B = al
		aF = aD
		ad = ab
		R = fw
		aG = a4
		ae = am
		aH = c4
		ao = aE
		aI = an
		ap = ac
		aJ = c3
		goto i
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if km != 0 {
		goto fR
	}
	kn = l0
fS:
	rL = 1
	*(*uint8)(unsafe.Add(a, uint32(kn)+20)) = uint8(rL)
	ko = 2
	if fx != ko {
		goto fT
	}
	if base.B2i32(ab == a4)|base.B2i32(gz < 0) != 0 {
		B = al
		aF = aD
		ad = ab
		R = ko
		aG = a4
		ae = am
		aH = c4
		ao = aE
		aI = an
		ap = ac
		aJ = c3
		goto i
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(W+(a4-L)))))
	if rM != 0 {
		goto fU
	}
	kp = 2
fV:
	B = al
	aF = aD
	ad = ab
	R = kp
	aG = a4
	ae = am
	aH = c4
	ao = aE
	aI = an
	ap = ac
	aJ = c3
	goto i
aI:
	m.StepsLeft = b - 1
	Fn14613(m, l0, l3, u, 16)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	B = kf
	aF = kg
	ad = kh
	R = 1
	aG = ki
	ae = kj
	aH = K
	ao = kk
	aI = h
	ap = kl
	aJ = h
	goto i
cH:
	if l5 == 0 {
		goto fO
	}
	kf = al
	kg = aD
	kh = ab
	ki = c1
	kj = am
	kk = aE
	kl = ac
	goto aI
fW:
	if K == 0 {
		kf = bM
		kg = cZ
		kh = ah
		ki = bu
		kj = h
		kk = h
		kl = a3
		goto aI
	}
	fu = bM
	j7 = ah
	j8 = fq
	j9 = bu
	ka = h
	kb = a3
	goto cI
ao:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto fX
	}
	a3 = 0
fY:
	fq = base.I32_extend16_s(a3)
	j2 = j1 + fq
	j3 = 1
	cZ = K + j2 + j3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cZ
	bM = j1 + j3
	if l5 != 0 {
		goto fW
	}
	fr = fq + K
	if J == 2 {
		goto fZ
	}
	j4 = 0
f0:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC + 1
	fs = j4 + fr
	if l == 0 {
		goto f1
	}
	m.StepsLeft = b - 1
	rz = Fn14399(m, f, 76, 0, bM, j2)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j5 = Fn14398(m, f, 119, aC, fs)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ft = Fn14617(m, l0, l)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	if ft == 0 {
		c0 = j5
		goto aJ
	}
	*(*uint16)(unsafe.Add(a, uint32(ft)+8)) = uint16(fs)
	m.StepsLeft = b - 1
	Fn14648(m, f, ft, -9)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	c0 = j5
aJ:
	if bw != 0 {
		al = bM
		aD = cZ
		ab = ah
		c1 = fr
		am = aC
		aE = c0
		ac = a3
		goto ap
	}
	m.StepsLeft = b - 1
	Fn14649(m, l0, aC, l, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if J == 2 {
		goto f2
	}
	j6 = ah
f3:
	al = bM
	aD = cZ
	ab = j6
	c1 = fr
	am = aC
	aE = c0
	ac = a3
	goto ap
fX:
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	a3 = rv
	goto fY
fZ:
	rw = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	j4 = rw
	goto f0
f1:
	m.StepsLeft = b - 1
	rx = Fn14398(m, f, 119, aC, fs)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	c0 = rx
	goto aJ
f2:
	j6 = aC
	goto f3
cJ:
	kd = kc
	goto cK
fP:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if rI&64 != 0 {
		bN = c2
		goto o
	}
	goto fQ
fR:
	kn = km
	goto fS
fT:
	B = al
	aF = aD
	ad = ab
	R = fx
	aG = a4
	ae = am
	aH = c4
	ao = aE
	aI = an
	ap = ac
	aJ = c3
	goto i
fU:
	kp = 0
	goto fV
aK:
	kx = 0
	fA = kx
	fB = kx
	goto aH
f4:
	kv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if kv != 0 {
		goto f5
	}
	m.StepsLeft = b - 1
	rY = Fn14641(m, i, l)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	kw = rY
f6:
	m.StepsLeft = b - 1
	r0 = Fn14529(m, f, 98, B, aK, aF, kw, aK)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r2 = Fn14126(m, f, 140, ae, aF, B, aK)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	goto aK
f7:
	m.StepsLeft = b - 1
	Fn14599(m, f, ao)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	bO = B
	af = B
	j = ad
	a5 = aK
	s = R
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = h
	a8 = aJ
	goto y
fM:
	aK = base.I32_extend16_s(ap)
	if 0 < aK {
		goto f8
	}
f9:
	if R == 0 {
		goto f4
	}
	if ao != 0 {
		goto f7
	}
	bO = B
	af = B
	j = ad
	a5 = aK
	s = R
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = h
	a8 = aJ
	goto y
f8:
	fy = 0
	kq = aK
	fz = B
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rP = int32(*(*int16)(unsafe.Add(a, uint32(rO+fy))))
	m.StepsLeft = b - 1
	Fn14639(m, f, c, ad, rP, fz)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	kr = 1
	ks = kq - kr
	if ks != 0 {
		fy = fy + 2
		kq = ks
		fz = fz + kr
		goto ga
	}
	goto f9
fN:
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	kt = rT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kt
	*(*int32)(unsafe.Add(a, uint32(eO))) = kt
	m.StepsLeft = b - 1
	rU = Fn14399(m, f, 129, ae, cE, k)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto aK
f5:
	kw = kv
	goto f6
cL:
	n = u
	C = ky
	goto e
cM:
	m.StepsLeft = b - 1
	Fn14609(m, S)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto cN
cS:
	m.StepsLeft = b - 1
	c5 = Fn14536(m, f, 15)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sa = Fn14640(m, l0, c, 114, 0, L, W, e+96, e+48)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if c5 == 0 {
		goto l
	}
	kz = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if kz-1 == c5 {
		goto gb
	}
	sc = *(*int32)(unsafe.Add(a, uint32(f)))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+83)))
	if sd != 0 {
		goto gc
	}
	se = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kA = se + c5*20
gd:
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = kz
	goto l
cO:
	r5 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+(a6-L)))) = uint8(r5)
	goto cP
cQ:
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+(aL-L)))) = uint8(r6)
	goto cR
gb:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = c5
	goto l
gc:
	kA = 75670256
	goto gd
cT:
	if base.B2i32(j == a6)|base.B2i32(j == aL) == 0 {
		goto ge
	}
gf:
	if s != 1 {
		goto gg
	}
	kC = u
gh:
	if l != 0 {
		goto gi
	}
	kD = k
gj:
	m.StepsLeft = b - 1
	si = Fn14398(m, f, 51, kD, u)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	n = kC
	C = ky
	goto e
ge:
	m.StepsLeft = b - 1
	sf = Fn14126(m, f, 27, j, u, af, a5)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto gf
gg:
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	kB = sh - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = kB
	kC = kB
	goto gh
gi:
	kD = af
	goto gj
cU:
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = sk - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aq
	m.StepsLeft = b - 1
	sl = Fn14398(m, f, 35, o, u)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if a7 != 0 {
		goto gk
	}
	m.StepsLeft = b - 1
	sv = Fn14398(m, f, 135, o, af)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sx = Fn14126(m, f, 27, j, aq, af, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gk:
	if J == 2 {
		n = aq
		C = c6
		goto e
	}
	if l != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	sr = Fn14398(m, f, 136, o, k)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	st = Fn14399(m, f, 30, j, aq, k)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gl:
	fD = base.I32_extend16_s(bP)
	if 0 < fD {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	sp = Fn14126(m, f, 27, j, aq, bO, fD)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gm:
	c7 = 0
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sn = Fn14399(m, f, 95, o, c7, c7+bO)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	kE = c7 + 1
	if fD != kE {
		c7 = kE
		goto gp
	}
	goto gn
cV:
	if bw != 0 {
		goto gq
	}
	if J == 2 {
		goto gr
	}
	kF = 0
gs:
	m.StepsLeft = b - 1
	sI = Fn14399(m, f, 95, o, kF+hv, Y)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
gt:
	m.StepsLeft = b - 1
	sK = Fn14537(m, f, 13, Y)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if kG != 0 {
		goto gu
	}
	fF = l0
gv:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(fF)+27)))
	sN = sM | 2
	*(*uint16)(unsafe.Add(a, uint32(fF)+27)) = uint16(sN)
	goto cW
gq:
	m.StepsLeft = b - 1
	Fn14531(m, l0, aV, Y)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto gt
gr:
	sH = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	kF = sH
	goto gs
gu:
	fF = kG
	goto gv
cX:
	m.StepsLeft = b - 1
	sO = Fn14650(m, l0, c)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	kH = sO
	goto cY
cZ:
	kI = kH | sQ
	kJ = 0
	D = kJ
	fG = kJ
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = base.I32_extend16_s(D)
	if c9 < 0 {
		df = c9
		goto J
	}
	sT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if sT&32 == 0 {
		df = c9
		goto J
	}
	if D&65535 == 0 {
		goto gx
	}
	da = 0
	if 3 <= uint32(D-1) {
		goto gy
	}
	kM = da
	kN = da
gz:
	fJ = c8 + kN*12 + 10
	kO = fG & 3
	kP = kM
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	kQ = 1
	kR = int32(uint32(sY^-1)>>5)&kQ + kP
	kS = kO - kQ
	if kS != 0 {
		fJ = fJ + 12
		kO = kS
		kP = kR
		goto gA
	}
	de = kR
aL:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8+c9*12)+10)))
	if sZ&32 == 0 {
		goto gB
	}
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	df = s0 + (D - de)
J:
	kT = i0 + base.I32_extend16_s(df)
	if kI == -1 {
		goto aM
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(c8+D*12)+10)))
	if uint32(D) <= 31 {
		goto gC
	}
	if kU&1 == 0 {
		goto aN
	}
aM:
	m.StepsLeft = b - 1
	Fn14639(m, f, c, j, D, kT)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
gD:
	kW = 1
	kX = D + kW
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if kX < s4 {
		D = kX
		fG = fG + kW
		goto gw
	}
	goto c0
gx:
	de = 0
	goto aL
gy:
	a9 = c8 + 46
	kK = da
	kL = da
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(a9-36))))
	db = -1
	dc = 5
	dd = 1
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(a9-24))))
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(a9-12))))
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	fH = int32(uint32(sU^db)>>(uint(dc)%32))&dd + kK + int32(uint32(sV^db)>>(uint(dc)%32))&dd + int32(uint32(sW^db)>>(uint(dc)%32))&dd + int32(uint32(sX^db)>>(uint(dc)%32))&dd
	fI = kL + 4
	if D&2147450876 != fI {
		a9 = a9 + 48
		kK = fH
		kL = fI
		goto gE
	}
	if D&3 == 0 {
		de = fH
		goto aL
	}
	kM = fH
	kN = fI
	goto gz
gB:
	df = de
	goto J
aN:
	m.StepsLeft = b - 1
	s2 = Fn14398(m, f, 76, 0, kT)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	goto gD
gC:
	kV = 1
	if int32(uint32(kI)>>(uint(D)%32))&kV|kU&kV != 0 {
		goto aM
	}
	goto aN
c1:
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	di = 0
	bR = s8
	goto z
c3:
	k0 = kZ
	goto c4
c5:
	di = -1
	bR = bQ
	goto z
c7:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+108))
	te = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if !(te <= fN) {
		*(*int32)(unsafe.Add(a, uint32(f)+108)) = fN + 1
		th = *(*int32)(unsafe.Add(a, uint32(f)+104))
		dj = th + fN*20
		k5 = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+16)) = k5
		*(*int32)(unsafe.Add(a, uint32(dj)+12)) = k5
		*(*int32)(unsafe.Add(a, uint32(dj)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(dj))) = 76
		aN = v
		ar = aM
		goto f
	}
	k4 = 0
	m.StepsLeft = b - 1
	tf = Fn14125(m, f, 76, k4, v, k4)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
c8:
	aN = k6<<26>>31 + v
	ar = aM
	goto f
c9:
	if a7 != 0 {
		goto gF
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l2+8+fO<<4)))
	m.StepsLeft = b - 1
	Fn14531(m, l0, tl, v)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
gF:
	if J == 2 {
		goto gG
	}
	k7 = base.I32_extend16_s(bP)
gH:
	m.StepsLeft = b - 1
	tj = Fn14399(m, f, 95, o, fO+k7, v)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
gG:
	k7 = k3
	goto gH
da:
	m.StepsLeft = b - 1
	Fn14639(m, f, c, j, ba, v)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	aN = v
	ar = 0
	goto f
db:
	m.StepsLeft = b - 1
	Fn14652(m, l0, a0, c)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	goto dc
dd:
	m.StepsLeft = b - 1
	tv = Fn14126(m, f, 27, j, n, af, a5)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto de
df:
	bb = a0
	fQ = g
	fR = 10
	dk = 0
	dl = lb
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(tz+fR))))
	if lc&96 != 0 {
		goto gJ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 0 <= tA {
		dm = bb
		bS = dl
		goto K
	}
	tB = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if dk == tB {
		dm = bb
		bS = dl
		goto K
	}
	m.StepsLeft = b - 1
	Fn14639(m, f, c, j, dk, bb)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	dm = bb
	bS = tD
K:
	ld = 1
	le = dk + ld
	if le < base.I32_extend16_s(bS) {
		bb = dm + ld
		fQ = fQ + 4
		fR = fR + 12
		dk = le
		dl = bS
		goto gI
	}
	goto dg
gJ:
	dm = lc<<26>>31 + bb
	bS = dl
	goto K
dh:
	m.StepsLeft = b - 1
	tI = Fn14126(m, f, 27, j, n, af, a5)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto au
di:
	m.StepsLeft = b - 1
	Fn14655(m, l0, c, k, 0, g, aW)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	tO = Fn14537(m, f, 145, j)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	tQ = Fn14398(m, f, 131, j, 0)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto dn
do:
	m.StepsLeft = b - 1
	Fn14655(m, l0, c, 0, Y, g, aW)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	if s == 2 {
		goto gK
	}
	li = 4
gL:
	lj = 0
	m.StepsLeft = b - 1
	Fn14657(m, l0, c, j, aU, Y, av, li, lj, lj)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	fS = 0
	tU = *(*int32)(unsafe.Add(a, uint32(l0)))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(tU)+33)))
	if tV&64 == fS {
		f7 = l0
		f8 = l1
		f9 = l2
		ga = l3
		gb = l4
		gc = l5
		gd = c
		ge = f
		gf = e
		gg = n
		gh = g
		gi = k
		gj = s
		gk = i
		gl = o
		gm = u
		gn = p
		gp = Z
		gq = C
		gr = Q
		gs = S
		gt = aa
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if lk != 0 {
		goto gM
	}
	fV = fS
gN:
	lp = *(*int32)(unsafe.Add(a, uint32(dn)+68))
	if lp != 0 {
		goto gO
	}
	lr = dn + 60
	ls = dn - -64
gP:
	lt = 75670236
	lu = *(*int32)(unsafe.Add(a, uint32(lr)))
	if lu == 0 {
		fZ = lt
		goto M
	}
	lv = ls
	lw = lu
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(lv)))
	tY = *(*int32)(unsafe.Add(a, uint32(do)+16))
	if fV != tY {
		goto aO
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	fW = fT
	fX = tZ
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if fY == lx {
		goto gS
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[15]))))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+uint32(_consts[15]))))
	if t0 != t1 {
		goto aO
	}
gT:
	ly = 1
	fW = fW + ly
	fX = fX + ly
	goto gR
gK:
	li = 6
	goto gL
L:
	as = f7
	bX = f8
	bc = f9
	bY = ga
	dq = gb
	dr = gc
	ds = gd
	ag = ge
	bZ = gf
	bd = gg
	b0 = gh
	dt = gi
	du = gj
	b1 = gk
	dv = gl
	dw = gm
	b2 = gn
	b3 = gp
	dx = gq
	aO = gr
	dy = gs
	b4 = gt
	goto A
gM:
	fU = fT + 1
	ll = lk
	lm = fS
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = (lm + ll&223) * -1640531535
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if lo != 0 {
		fU = fU + 1
		ll = lo
		lm = ln
		goto gU
	}
	fV = ln
	goto gN
gO:
	tW = *(*int32)(unsafe.Add(a, uint32(dn)+56))
	tX = base.I32_rem_u_s(fV, tW)
	lq = lp + tX<<3
	lr = lq
	ls = lq + 4
	goto gP
M:
	lA = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if lA == 0 {
		f7 = l0
		f8 = l1
		f9 = l2
		ga = l3
		gb = l4
		gc = l5
		gd = c
		ge = f
		gf = e
		gg = n
		gh = g
		gi = k
		gj = s
		gk = i
		gl = o
		gm = u
		gn = p
		gp = Z
		gq = C
		gr = Q
		gs = S
		gt = aa
		goto L
	}
	bT = lA
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto N
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if lB <= 0 {
		goto j
	}
	lC = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	f0 = 0
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lC {
		goto gX
	}
gY:
	lI = f0 + 1
	if lI != lB {
		f0 = lI
		goto gW
	}
j:
	lU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if lU != 0 {
		bT = lU
		goto gV
	}
	f7 = l0
	f8 = l1
	f9 = l2
	ga = l3
	gb = l4
	gc = l5
	gd = c
	ge = f
	gf = e
	gg = n
	gh = g
	gi = k
	gj = s
	gk = i
	gl = o
	gm = u
	gn = p
	gp = Z
	gq = C
	gr = Q
	gs = S
	gt = aa
	goto L
gZ:
	fZ = lt
	goto M
aO:
	lz = lw - 1
	if lz != 0 {
		lv = do
		lw = lz
		goto gQ
	}
	goto gZ
gS:
	if fY != 0 {
		goto gT
	}
	fZ = do
	goto M
N:
	m.StepsLeft = b - 1
	bV = Fn14831(m, l0, c, bT, l2)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	if bV == 0 {
		goto j
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lJ == 0 {
		goto g0
	}
	dp = lJ
g1:
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lK != 0 {
		goto g2
	}
	lL = l0
g3:
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+120))
	if lM != 0 {
		goto g4
	}
g5:
	m.StepsLeft = b - 1
	uk = Fn14828(m, l0, bV, c, 2)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(um)+68)) = -1
	f6 = uk
g6:
	if f6 == 0 {
		goto j
	}
	un = *(*int32)(unsafe.Add(a, uint32(bV)))
	if un != 0 {
		goto g7
	}
	lQ = 1
g8:
	lR = 0
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	lS = uq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lS
	ur = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	m.StepsLeft = b - 1
	us = Fn14529(m, dp, 49, k, lR, lS, ur, -4)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dp)+108))
	if lT <= 0 {
		goto j
	}
	uu = *(*int32)(unsafe.Add(a, uint32(dp)+104))
	*(*uint16)(unsafe.Add(a, uint32(uu+lT*20-18))) = uint16(base.B2i32(lQ == lR))
	goto j
gX:
	lD = *(*int32)(unsafe.Add(a, uint32(bT+f0<<3)+40))
	bU = 0
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(g+bU<<2)))
	if t2 < 0 {
		goto ha
	}
hb:
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lE = t4 + bU*12
	if lD != 0 {
		goto hc
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+10)))
	if t8&1 != 0 {
		goto N
	}
O:
	lH = bU + 1
	if lH != lC {
		bU = lH
		goto g9
	}
	goto gY
ha:
	if aW == 0 {
		goto O
	}
	t3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if bU != t3 {
		goto O
	}
	goto hb
hc:
	t5 = *(*int32)(unsafe.Add(a, uint32(lE)))
	f1 = lD
	f2 = t5
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if f3 == lF {
		goto he
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[15]))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[15]))))
	if t6 != t7 {
		goto O
	}
hf:
	lG = 1
	f1 = f1 + lG
	f2 = f2 + lG
	goto hd
he:
	if f3 != 0 {
		goto hf
	}
	goto N
g0:
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ua == 0 {
		goto hg
	}
hh:
	m.StepsLeft = b - 1
	ud = Fn14112(m, l0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	dp = ud
	goto g1
hg:
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	uc = ub | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(uc)
	goto hh
g2:
	lL = lK
	goto g3
g4:
	bW = lM
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uf != bV {
		goto aP
	}
	ug = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if ug != 2 {
		goto aP
	}
	f4 = l0
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(f4)+128))
	if uh == bV {
		goto hk
	}
hl:
	lO = *(*int32)(unsafe.Add(a, uint32(f4)+164))
	if lO != 0 {
		f4 = lO
		goto hj
	}
	f6 = bW
	goto g6
aP:
	lP = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if lP != 0 {
		bW = lP
		goto hi
	}
	goto g5
hk:
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lN != 0 {
		goto hm
	}
	f5 = l0
hn:
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(f5)+27)))
	uj = ui | 2
	*(*uint16)(unsafe.Add(a, uint32(f5)+27)) = uint16(uj)
	goto hl
hm:
	f5 = lN
	goto hn
g7:
	uo = *(*int32)(unsafe.Add(a, uint32(l0)))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(uo)+33)))
	lQ = up & 32
	goto g8
dp:
	lV = 6
	goto dq
dr:
	m.StepsLeft = b - 1
	uw = Fn14398(m, ag, 87, aO, 1)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn14653(m, as, b2, 130, bc, 2, ds, dt, dq, bd)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn14600(m, ag, bd)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14609(m, dy)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	goto av
aa:
	uP = *(*int32)(unsafe.Add(a, uint32(w)+536))
	if uP == 0 {
		lX = b6
		lY = b7
		lZ = b8
		l6 = b9
		gu = T
		l7 = w
		goto Y
	}
	m.StepsLeft = b - 1
	Fn13926(m, w, T)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
bF:
	uM = *(*int32)(unsafe.Add(a, uint32(w)+352))
	*(*int32)(unsafe.Add(a, uint32(T))) = uM
	*(*int32)(unsafe.Add(a, uint32(w)+352)) = T
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
bD:
	uS = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	uT = m.T0[uS].(func(*base.Module, int32) int32)(m, gu)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	uV = 75669840
	uW = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = uW - uT
	uX = 75669876
	uY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = uY - 1
	goto bE
aW:
	m.StepsLeft = b - 1
	Fn14131(m, E, H)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn13927(m, E, I)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto R
	goto R
}
func Fn24636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, gI, c, a6, gJ, V, k, l, Z, ag, cZ, gK, gL, gM, gN, gO int32
	var c0, gP, c1, gQ, ao, gR, gS, gT, gU, gV, aX, gW, c2, b3, c3, b4 int32
	var c4, gX, c5, c6, c7, c8, gY, gZ, g0, b5, g1, b6, c9, da, g2, b7 int32
	var db, dc, dd, de, g3, g4, g5, g6, b8, K, d, g7, ap, f, n, o int32
	var df, dg, b9, a7, g8, g, t, aq, a8, ar, a9, as, ba, at, bb, au int32
	var bc, av, bd, aw, be, ax, bf, ay, bg, az, bh, aA, bi, aB, ca, v int32
	var w, aY, g9, e, cb, ha, dh, hb, hc, hd, he, hf, ah, x, y, cc int32
	var hg, bj, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, i, u, aC, di, bk, aD, bl, aE, bm, aF int32
	var bn, aG, bo, aH, bp, aI, bq, aJ, br, aK, bs, aL, bt, aM, bu, aN int32
	var dj, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, bv, I, dk, hT, hU, hV, dl, aa, dm, dn, do, hW, cd int32
	var dp, dq, dr, ds, hX, dt, hY, du, hZ, h0, h1, dv, dw, dx, dy, h2 int32
	var ce, dz, dA, dB, dC, h3, dD, h4, cf, aZ, dE, h5, h6, h7, h8, h9 int32
	var ia, dF, cg, ib, D, a0, ic, h, id, p, dG, ie, ig, ih, ii, ij int32
	var ik, dH, dI, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, r, iG, iH, iI, iJ, iK, iL, q int32
	var iM, iN, iO, aO, iP, z, iQ, dJ, dK, ab, bw, ch, dL, dM, iR, ci int32
	var cj, iS, dN, iT, iU, dO, dP, iV, dQ, dR, ck, iW, iX, iY, iZ, dS int32
	var ai, aP, i0, A, i1, dT, dU, ac, bx, cl, dV, dW, i2, cm, cn, i3 int32
	var dX, i4, i5, dY, dZ, i6, d0, d1, co, i7, i8, i9, ja, d2, aj, aQ int32
	var jb, B, jc, d3, d4, ad, by, cp, d5, d6, jd, cq, cr, je, d7, jf int32
	var jg, d8, d9, jh, ea, eb, cs, ji, jj, jk, jl, ec, ak, al, jm, C int32
	var jn, ed, ee, ae, bz, ct, ef, eg, jo, cu, cv, jp, eh, jq, jr, ei int32
	var ej, js, ek, el, cw, jt, ju, jv, jw, em, am, en, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, eo, ep, aR, aS, aT, W, L, J, an, X, cx int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, eq, er, es, et, eu, ev, jO, jP int32
	var jQ, E, jR, jS, jT, ew, jU, ex, cy, ey, jV, cz, jW, bA, jX, jY int32
	var jZ, ez, eA, cA, j0, eB, eC, j1, j2, j3, j4, bB, cB, eD, j5, j6 int32
	var j7, eE, F, j8, j9, ka, eF, kb, eG, cC, eH, kc, cD, kd, bC, ke int32
	var kf, kg, eI, eJ, cE, kh, eK, eL, ki, kj, kk, kl, bD, cF, cG, km int32
	var eM, eN, eO, kn, ko, eP, eQ, kp, kq, aU, aV, eR, eS, cH, kr, cI int32
	var eT, eU, ks, kt, eV, ku, eW, bE, kv, kw, bF, eX, kx, eY, bG, bH int32
	var bI, a1, a2, a3, H, eZ, a4, bJ, ky, j, Y, bK, e0, kz, N, kA int32
	var cJ, kB, bL, e1, e2, kC, kD, e3, kE, kF, e4, e5, e6, kG, O, kH int32
	var cK, kI, bM, e7, e8, kJ, kK, e9, kL, kM, fa, fb, fc, kN, P, kO int32
	var cL, kP, bN, fd, fe, kQ, kR, ff, kS, kT, fg, fh, fi, kU, Q, kV int32
	var cM, kW, bO, fj, fk, kX, kY, fl, kZ, k0, fm, fn, fo, fp, k1, R int32
	var k2, cN, k3, bP, fq, fr, k4, k5, fs, k6, k7, ft, fu, fv, k8, S int32
	var k9, cO, la, bQ, fw, fx, lb, lc, fy, ld, le, fz, fA, fB, lf, T int32
	var lg, cP, lh, bR, fC, fD, li, lj, fE, lk, ll, fF, fG, fH, lm, U int32
	var ln, cQ, lo, bS, fI, fJ, lp, lq, fK, lr, ls, fL, fM, fN, cR, bT int32
	var fO, lt, fP, cS, lu, fQ, fR, cT, fS, fT, fU, fV, aW, fW, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, cU, fX, fY, cV, lH, lI int32
	var lJ, fZ, lK, lL, f0, f1, f2, lM, lN, lO, lP, G, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, f3, f4, f5, f6, mp int32
	var mq, mr, ms, cW, mt, f7, mu, mv, mw, mx, my, mz, mA, mB, f8, f9 int32
	var ga, gb, mC, mD, mE, mF, cX, mG, gc, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, gd, bU, mP, ge, mQ, mR, mS, mT, mU, mV, mW, mX, mY, bV, mZ int32
	var gf, m0, m1, m2, m3, m4, m5, m6, m7, m8, s, m9, gg, na, gh, gi int32
	var nb, nc, nd, ne, nf, bW, ng, nh, ni, nj, nk, nl, nm, nn, no, gj int32
	var np, gk, nq, nr, ns, nt, nu, bX, nv, nw, nx, ny, nz, nA, nB, nC int32
	var a5, nD, nE, nF, nG, nH, nI, gl, nJ, nK, nL, nM, nN, nO, gm, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, gn, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, af, oa, ob, oc, od, oe, of, gp, gq, gr, og int32
	var oh, gs, oi, oj, ok, ol, om, gt, on, oo, gu, op, oq, or, os, ot int32
	var gv, ou, ov, gw, ow, ox, gx, oy, oz, oA, gy, oB, oC, gz, oD, oE int32
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, cY, o2, o3, o4, o5, o6, o7, o8, o9 int32
	var pa, bY, gA, bZ, pb, gB, pc, gC, pd, pe, gD, b0, pf, b1, pg, ph int32
	var pi, pj, pk, pl, pm, pn, po, pp, pq, gE, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, gF, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL int32
	var gG, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int64
	var p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, gH, qf int64
	var qg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, hb, he, hj, hn, hr, hu, hx, is, iu, iz, iB, jx, jz, jB, jD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kE, kL, kS, kZ, k6, ld, lk, lr, lK, lX, lZ, l5, l7, l9, mb, md
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mf, mh, mj, ml, mn, mu, mA, mH, mN, mQ, mX, m0, m7, ne, ng, nm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, nv, nB, nN, nP, nV, n6, oa, oc, oe, ol, os, ou, ow, oy, oB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oD, oI, oK, oM, oO, oQ, pp, pr, pt, pw, py, pA, pC, pE, pG, pI
	_ = pK
	b2 = 0
	gI = m.G0
	c = gI - 4144
	m.G0 = c
	m.StepsLeft = b - 1
	a6 = Fn21990(m, c+3940, l1+1928)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3936)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+3934)) = uint8(V)
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+3872)) = uint16(k)
	l = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+3868)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3808)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3804)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3744)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3740)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3680)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3676)) = l
	Z = 57579888
	*(*int32)(unsafe.Add(a, uint32(c)+3672)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3670)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3608)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3604)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3544)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3540)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3480)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3476)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3416)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3412)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3408)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3406)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3344)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3340)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3280)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3276)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3216)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3212)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3152)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3148)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3144)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3142)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3080)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3076)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3016)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3012)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2952)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2948)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2888)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2884)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2880)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2878)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2816)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2752)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2748)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2688)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2684)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2624)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2620)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2616)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2614)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2552)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2548)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2488)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2484)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2424)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2420)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2360)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2356)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2352)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2350)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2288)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2224)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2220)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2160)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2156)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2096)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2092)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2088)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2086)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2024)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1960)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1956)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1896)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1892)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1832)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1828)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1824)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+1820)) = 57580032
	*(*uint8)(unsafe.Add(a, uint32(c)+1818)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+1756)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1752)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1692)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1688)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1628)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1564)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1556)) = Z
	ag = c + 1820
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cZ == 0 {
		goto C
	}
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1818)) = uint8(gM)
	m.StepsLeft = b - 1
	Fn24347(m, ag, cZ, l0, l3)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
D:
	gO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gO <= 0 {
		goto E
	}
	gF = b2
F:
	m.StepsLeft = b - 1
	pA = Fn23701(m, ag)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1556)) = 57579888
	m.StepsLeft = b - 1
	pC = Fn23022(m, c+1752)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pE = Fn23022(m, c+1688)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pG = Fn23022(m, c+1624)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pI = Fn23022(m, c+1560)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pK = Fn21985(m, a6)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL == 0 {
		m.G0 = c + 4144
		m.StepsLeft = b
		return gF
	}
a:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	Fn24346(m, c+1556, l0, l3)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3936)) = uint8(gL)
	goto D
E:
	c0 = c + 1536
	m.StepsLeft = b - 1
	Fn24345(m, c0, l0, a6, l3)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c1 = Fn23592(m, c+1308, c0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn24341(m, c+1328, c1, a6, l1, l3)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gS = Fn24090(m, c1)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aX = c + 1296
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if gW != 1 {
		goto G
	}
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+56)))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+728)))
	if 0 < c3 {
		goto H
	}
	b4 = b3
I:
	if 0 < b3 {
		goto J
	}
	c4 = b4
K:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c5 = gX
	c6 = c4
	c7 = b4
	c8 = 5
L:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c8
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(c5)
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(c6)
	gY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gY <= 0 {
		goto M
	}
	gE = b2
N:
	m.StepsLeft = b - 1
	pr = Fn23022(m, ao+144)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pt = Fn23022(m, ao+80)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21835(m, ao+24)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pw = Fn24090(m, ao+4)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	py = Fn24090(m, c+1536)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	gF = gE
	goto F
G:
	c2 = 65535
	c5 = 65534
	c6 = c2
	c7 = c2
	c8 = 0
	goto L
H:
	b4 = c3
	goto I
J:
	c4 = b3
	goto K
M:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	b5 = 1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	b6 = gU | base.B2i32(gV == b5)
	if b6&b5 != 0 {
		goto O
	}
	c9 = 128
P:
	da = gZ | g0<<4&16 ^ b5 | g1<<10 | c9
	g2 = int32(*(*int16)(unsafe.Add(a, uint32(aX))))
	if g2 <= 0 {
		goto Q
	}
	b7 = da
R:
	if l2 == 0 {
		goto S
	}
T:
	b8 = b7 | 2
U:
	if l2 != 0 {
		goto V
	}
	K = b8 | 8192
W:
	m.StepsLeft = b - 1
	d = Fn21883(m, 4236)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if d != 0 {
		goto X
	}
Y:
	e = c + 88
	m.StepsLeft = b - 1
	cb = Fn24657(m, e, K)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dh = cb + 4
	m.StepsLeft = b - 1
	hb = Fn23030(m, d+72, dh)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = 57587132
	hd = *(*int32)(unsafe.Add(a, uint32(cb)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hd
	m.StepsLeft = b - 1
	he = Fn23022(m, dh)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = a6
	ah = d + 68
	*(*int32)(unsafe.Add(a, uint32(c)+1284)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+1276)) = ao
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1276
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+164)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+236)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+1024)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+960)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+896)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+832)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+768)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+704)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+640)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+576)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+512)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+448)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+380)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+316)) = uint16(x)
	y = 25677816
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 57587312
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 57587532
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 57587444
	*(*int32)(unsafe.Add(a, uint32(e)+1020)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+956)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+828)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+764)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+700)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+572)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+508)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+444)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = 57585704
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = 57587488
	cc = c + 1172
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(cc)+8)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(cc))) = c + 1181
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+1136)) = bj
	hh = *(*int32)(unsafe.Add(a, uint32(e)+1084))
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(e)+1152)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(e)+1148)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+1144)) = c + 1244
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = bj
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+3012)) = hi
	m.StepsLeft = b - 1
	hj = Fn23030(m, d+3020, c+96)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+3084)) = hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3088)) = uint8(hm)
	m.StepsLeft = b - 1
	hn = Fn23030(m, d+3096, c+172)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+3160)) = hp
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+152)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3164)) = uint8(hq)
	m.StepsLeft = b - 1
	hr = Fn23030(m, d+3172, c+248)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+3236)) = ht
	m.StepsLeft = b - 1
	hu = Fn23030(m, d+3244, c+320)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+3308)) = hw
	m.StepsLeft = b - 1
	hx = Fn24632(m, d+3312, c+388)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24275(m, d+4152, c+1228)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24633(m, e)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	i = d + 2096
	u = 57586220
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	aC = c + 376
	di = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = di
	*(*uint8)(unsafe.Add(a, uint32(aC)+12)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aC))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c + 392
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+330)) = uint16(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = c + 418
	*(*int32)(unsafe.Add(a, uint32(aC))) = 57586884
	aD = c + 428
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = bk
	*(*uint8)(unsafe.Add(a, uint32(aD)+12)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aD))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c + 444
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+382)) = uint16(bl)
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = c + 470
	*(*int32)(unsafe.Add(a, uint32(aD))) = 57586884
	aE = c + 480
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = bl
	*(*uint8)(unsafe.Add(a, uint32(aE)+12)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c + 496
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+434)) = uint16(bm)
	*(*uint8)(unsafe.Add(a, uint32(e)+432)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+424)) = c + 522
	*(*int32)(unsafe.Add(a, uint32(aE))) = 57586884
	aF = c + 532
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = bm
	*(*uint8)(unsafe.Add(a, uint32(aF)+12)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aF))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c + 548
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+486)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+484)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = c + 574
	*(*int32)(unsafe.Add(a, uint32(aF))) = 57586884
	aG = c + 584
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = bn
	*(*uint8)(unsafe.Add(a, uint32(aG)+12)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aG))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = c + 600
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+538)) = uint16(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+536)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+528)) = c + 626
	*(*int32)(unsafe.Add(a, uint32(aG))) = 57586884
	aH = c + 636
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aH))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c + 652
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+590)) = uint16(bp)
	*(*uint8)(unsafe.Add(a, uint32(e)+588)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = c + 678
	*(*int32)(unsafe.Add(a, uint32(aH))) = 57586884
	aI = c + 688
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = bp
	*(*uint8)(unsafe.Add(a, uint32(aI)+12)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aI))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = c + 704
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+642)) = uint16(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+640)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+632)) = c + 730
	*(*int32)(unsafe.Add(a, uint32(aI))) = 57586884
	aJ = c + 740
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bq
	*(*uint8)(unsafe.Add(a, uint32(aJ)+12)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c + 756
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+694)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+692)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+684)) = c + 782
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 57586884
	aK = c + 792
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = br
	*(*uint8)(unsafe.Add(a, uint32(aK)+12)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aK))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c + 808
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+746)) = uint16(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+744)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+736)) = c + 834
	*(*int32)(unsafe.Add(a, uint32(aK))) = 57586884
	aL = c + 844
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = bs
	*(*uint8)(unsafe.Add(a, uint32(aL)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aL))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c + 860
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+798)) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(e)+796)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+788)) = c + 886
	*(*int32)(unsafe.Add(a, uint32(aL))) = 57586884
	aM = c + 896
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = bt
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aM))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c + 912
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+850)) = uint16(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+848)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = c + 938
	*(*int32)(unsafe.Add(a, uint32(aM))) = 57586884
	aN = c + 948
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = bu
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aN))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = c + 964
	*(*int32)(unsafe.Add(a, uint32(e)+912)) = d + 3012
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+902)) = uint16(dj)
	*(*uint8)(unsafe.Add(a, uint32(e)+900)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(e)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = c + 990
	*(*int32)(unsafe.Add(a, uint32(aN))) = 57586884
	hB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hB
	pM = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = pM
	hC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = hC
	pN = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = pN
	hD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = hD
	pO = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = pO
	hE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hE
	pP = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = pP
	hF = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = hF
	pQ = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = pR
	hG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = hG
	pS = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = pS
	hH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = hI
	pT = *(*int64)(unsafe.Add(a, uint32(e)+116))
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(e)+132))
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = pU
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = hJ
	pV = *(*int64)(unsafe.Add(a, uint32(e)+148))
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = pV
	hK = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = hL
	pW = *(*int64)(unsafe.Add(a, uint32(e)+164))
	*(*int64)(unsafe.Add(a, uint32(i)+164)) = pW
	hM = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = hM
	pX = *(*int64)(unsafe.Add(a, uint32(e)+180))
	*(*int64)(unsafe.Add(a, uint32(i)+180)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(e)+196))
	*(*int64)(unsafe.Add(a, uint32(i)+196)) = pY
	hN = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = hN
	pZ = *(*int64)(unsafe.Add(a, uint32(e)+212))
	*(*int64)(unsafe.Add(a, uint32(i)+212)) = pZ
	hO = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(i)+220)) = hO
	p0 = *(*int64)(unsafe.Add(a, uint32(e)+228))
	*(*int64)(unsafe.Add(a, uint32(i)+228)) = p0
	hP = *(*int32)(unsafe.Add(a, uint32(e)+236))
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = hQ
	p1 = *(*int64)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(i)+244)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(e)+260))
	*(*int64)(unsafe.Add(a, uint32(i)+260)) = p2
	hR = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = hR
	p3 = *(*int64)(unsafe.Add(a, uint32(e)+276))
	*(*int64)(unsafe.Add(a, uint32(i)+276)) = p3
	hS = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(i)+284)) = hS
	bv = b2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = i + bv
	dk = I + 300
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hT != 0 {
		goto aa
	}
ab:
	dl = 296
	aa = e + bv
	dm = aa + dl
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(I+dl))) = dn
	do = aa + 300
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(hW)
	cd = aa + 304
	dp = aa + 292
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if cd == dq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I+292))) = dq
	*(*int32)(unsafe.Add(a, uint32(dm))) = 3
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(dp))) = cd
o:
	dt = 316
	hY = *(*int32)(unsafe.Add(a, uint32(aa+dt)))
	*(*int32)(unsafe.Add(a, uint32(I+dt))) = hY
	du = I + 328
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hZ != 0 {
		goto ad
	}
ae:
	dv = 324
	dw = aa + dv
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(I+dv))) = dx
	dy = aa + 328
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(h2)
	ce = aa + 330
	dz = aa + 320
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ce == dA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I+320))) = dA
	*(*int32)(unsafe.Add(a, uint32(dw))) = 4
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(dz))) = ce
p:
	dD = bv + 52
	if dD != 624 {
		bv = dD
		goto Z
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+912))
	*(*int32)(unsafe.Add(a, uint32(i)+912)) = h4
	cf = 624
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c + 88 + cf
	dE = aZ + 236
	*(*int32)(unsafe.Add(a, uint32(dE))) = 57586884
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+276))))
	if h5 != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 57585876
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+248))))
	if h8 != 0 {
		goto aj
	}
ak:
	dF = cf - 52
	if dF != 0 {
		cf = dF
		goto ag
	}
	cg = c + 1556
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if ib != 0 {
		goto al
	}
	D = ag
am:
	a0 = 0
	ic = m.G0
	h = ic - 128
	m.G0 = h
	id = m.G0
	p = id - 320
	m.G0 = p
	dG = 256
	ie = *(*int32)(unsafe.Add(a, uint32(D)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+16))
	m.StepsLeft = b - 1
	m.T0[ig].(func(*base.Module, int32, int32, int32))(m, p+dG, D, dG)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(D)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+16))
	m.StepsLeft = b - 1
	m.T0[ij].(func(*base.Module, int32, int32, int32))(m, p+192, D, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dH = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+132)) = uint16(dH)
	dI = 25677816
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = dI
	*(*uint16)(unsafe.Add(a, uint32(p)+68)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = dI
	il = *(*int32)(unsafe.Add(a, uint32(D)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+28))
	m.StepsLeft = b - 1
	in = m.T0[im].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in != 0 {
		goto an
	}
ao:
	if K&256 != 0 {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iE = Fn24151(m, p+256, iD, l3)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE == 0 {
		goto b
	}
	r = p + 192
	iG = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iH = Fn24151(m, r, iG, l3)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH == 0 {
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iK = Fn24151(m, p+128, iJ, l3)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK == 0 {
		goto b
	}
	q = p - -64
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iN = Fn24151(m, q, iM, l3)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if iN == 0 {
		goto b
	}
	aO = 0
	iP = m.G0
	z = iP - 48
	m.G0 = z
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dJ < aO {
		goto ap
	}
	dK = dJ >> 5
aq:
	if dK == 0 {
		ai = aO
		goto c
	}
	ab = 0
	bw = aO
	ch = aO
	dL = aO
	dM = aO
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab < 0 {
		ai = bw
		goto c
	}
	if ab != 0 {
		goto as
	}
	iV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dQ < 0 {
		goto at
	}
	dR = dQ >> 5
au:
	if dR <= 0 {
		ai = bw
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dL
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = dM
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ch
	p4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = p5
	m.StepsLeft = b - 1
	Fn24147(m, z+32, z, r, l3)
	a = m.M
	b = m.StepsLeft
	ck = 0
	iW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ck < iW {
		ai = ck
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(z)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(z)+36))
	iZ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if dS != -2 {
		ab = iZ
		bw = ck
		ch = iX
		dL = iY
		dM = dS
		goto ar
	}
	ai = 1
c:
	m.G0 = z + 48
	if ai != 0 {
		goto b
	}
	aP = 0
	i0 = m.G0
	A = i0 - 48
	m.G0 = A
	i1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dT < aP {
		goto av
	}
	dU = dT >> 5
aw:
	if dU == 0 {
		aj = aP
		goto d
	}
	ac = 0
	bx = aP
	cl = aP
	dV = aP
	dW = aP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac < 0 {
		aj = bx
		goto d
	}
	if ac != 0 {
		goto ay
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if d0 < 0 {
		goto az
	}
	d1 = d0 >> 5
aA:
	if d1 <= 0 {
		aj = bx
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = dW
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = cl
	p6 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = p7
	m.StepsLeft = b - 1
	Fn24147(m, A+32, A, r, l3)
	a = m.M
	b = m.StepsLeft
	co = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if co < i7 {
		aj = co
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(A)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if d2 != -1 {
		ac = ja
		bx = co
		cl = i8
		dV = i9
		dW = d2
		goto ax
	}
	aj = 1
d:
	m.G0 = A + 48
	if aj != 0 {
		goto b
	}
	aQ = 0
	jb = m.G0
	B = jb - 48
	m.G0 = B
	jc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if d3 < aQ {
		goto aB
	}
	d4 = d3 >> 5
aC:
	if d4 == 0 {
		ak = aQ
		goto e
	}
	ad = 0
	by = aQ
	cp = aQ
	d5 = aQ
	d6 = aQ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad < 0 {
		ak = by
		goto e
	}
	if ad != 0 {
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ea < 0 {
		goto aF
	}
	eb = ea >> 5
aG:
	if eb <= 0 {
		ak = by
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = d6
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cp
	p8 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = p9
	m.StepsLeft = b - 1
	Fn24147(m, B+32, B, q, l3)
	a = m.M
	b = m.StepsLeft
	cs = 0
	ji = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cs < ji {
		ak = cs
		goto e
	}
	jj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+36))
	jl = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if ec != -2 {
		ad = jl
		by = cs
		cp = jj
		d5 = jk
		d6 = ec
		goto aD
	}
	ak = 1
e:
	m.G0 = B + 48
	if ak != 0 {
		goto b
	}
	al = 0
	jm = m.G0
	C = jm - 48
	m.G0 = C
	jn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ed = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ed < al {
		goto aH
	}
	ee = ed >> 5
aI:
	if ee == 0 {
		am = al
		goto f
	}
	ae = 0
	bz = al
	ct = al
	ef = al
	eg = al
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae < 0 {
		am = bz
		goto f
	}
	if ae != 0 {
		goto aK
	}
	js = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ek = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ek < 0 {
		goto aL
	}
	el = ek >> 5
aM:
	if el <= 0 {
		am = bz
		goto f
	}
j:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ct
	qa = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = qb
	m.StepsLeft = b - 1
	Fn24147(m, C+32, C, q, l3)
	a = m.M
	b = m.StepsLeft
	cw = 0
	jt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cw < jt {
		am = cw
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(C)+40))
	jv = *(*int32)(unsafe.Add(a, uint32(C)+36))
	jw = *(*int32)(unsafe.Add(a, uint32(C)+32))
	em = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if em != -1 {
		ae = jw
		bz = cw
		ct = ju
		ef = jv
		eg = em
		goto aJ
	}
	am = 1
f:
	m.G0 = C + 48
	if am == 0 {
		en = al
		goto aN
	}
b:
	en = 1
aN:
	m.StepsLeft = b - 1
	jx = Fn23022(m, p - -64)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jz = Fn23022(m, p+128)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn23022(m, p+192)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn23022(m, p+256)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	m.G0 = p + 320
	if en != 0 {
		goto aO
	}
aP:
	m.G0 = h + 128
	if l2 == 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	G = Fn24596(m, c+88, ao, l1, K, l3)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lR = Fn24632(m, d+1256, G)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	m.StepsLeft = b - 1
	m.T0[lU].(func(*base.Module, int32, int32))(m, d, lR)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 57585704
	m.StepsLeft = b - 1
	Fn21835(m, G+784)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lX = Fn23022(m, G+720)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn23022(m, G+656)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l5 = Fn23022(m, G+592)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l7 = Fn23022(m, G+528)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn23022(m, G+464)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mb = Fn23022(m, G+400)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	md = Fn23022(m, G+336)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mf = Fn23022(m, G+272)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mh = Fn23022(m, G+208)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn23022(m, G+144)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn23022(m, G+76)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mn = Fn23022(m, G+12)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
aS:
	if b6&1 == 0 {
		goto aT
	}
aU:
	s = c + 88
	m9 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25677816
	m.StepsLeft = b - 1
	gg = Fn23657(m, 0)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gg
	gh = c + 92
	gi = l1 + 964
	m.StepsLeft = b - 1
	nb = Fn22923(m, gg, gi)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if nb != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	ne = Fn23028(m, gh, gi)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587356
	bW = c + 92
	m.StepsLeft = b - 1
	ng = Fn23030(m, d+292, bW)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(d)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	m.StepsLeft = b - 1
	m.T0[nk].(func(*base.Module, int32, int32))(m, d, d+288)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	m.StepsLeft = b - 1
	nm = Fn23022(m, bW)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(no)
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25677816
	m.StepsLeft = b - 1
	gj = Fn23657(m, 15)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gj
	gk = l1 + 900
	m.StepsLeft = b - 1
	nq = Fn22923(m, gj, gk)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	nt = Fn23028(m, bW, gk)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587268
	bX = c + 92
	m.StepsLeft = b - 1
	nv = Fn23030(m, d+144, bX)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(d)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+8))
	m.StepsLeft = b - 1
	m.T0[nz].(func(*base.Module, int32, int32))(m, d, d+140)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	m.StepsLeft = b - 1
	nB = Fn23022(m, bX)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn23016(m, c+24, l0+372)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if nE&1 != 0 {
		goto q
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	nG = Fn22923(m, nF, a5)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if nG != 0 {
		goto q
	}
	nI = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(nI)
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25677816
	m.StepsLeft = b - 1
	gl = Fn23657(m, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gl
	m.StepsLeft = b - 1
	nK = Fn22923(m, gl, a5)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	nN = Fn23028(m, bX, a5)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587400
	gm = c + 92
	m.StepsLeft = b - 1
	nP = Fn23030(m, d+364, gm)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(d)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+8))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32, int32))(m, d, d+360)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	m.StepsLeft = b - 1
	nV = Fn23022(m, gm)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
q:
	nX = *(*int32)(unsafe.Add(a, uint32(d)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+8))
	m.StepsLeft = b - 1
	m.T0[nY].(func(*base.Module, int32, int32))(m, d, ah)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gn = Fn24626(m, c+88, l1, c+1296, K)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n1 = Fn24634(m, d+652, gn)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+8))
	m.StepsLeft = b - 1
	m.T0[n4].(func(*base.Module, int32, int32))(m, d, n1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n6 = Fn24635(m, gn)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if n8 == 1 {
		goto a1
	}
a2:
	af = c + 88
	*(*int32)(unsafe.Add(a, uint32(af))) = 57586992
	m.StepsLeft = b - 1
	oa = Fn23016(m, c+92, l1+708)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn24626(m, c+156, l1, c+1296, 48)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oe = Fn24657(m, c+324, 32768)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	gp = 2
	*(*uint16)(unsafe.Add(a, uint32(af)+376)) = uint16(gp)
	gq = 25677816
	*(*int32)(unsafe.Add(a, uint32(af)+372)) = gq
	*(*uint16)(unsafe.Add(a, uint32(af)+312)) = uint16(gp)
	*(*int32)(unsafe.Add(a, uint32(af)+308)) = gq
	gr = c + 396
	m.StepsLeft = b - 1
	og = Fn23657(m, 11)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gs = l1 + 388
	m.StepsLeft = b - 1
	oi = Fn22923(m, og, gs)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	ol = Fn23028(m, gr, gs)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
a4:
	gt = c + 460
	m.StepsLeft = b - 1
	on = Fn23657(m, 12)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	gu = l1 + 452
	m.StepsLeft = b - 1
	op = Fn22923(m, on, gu)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if op != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	os = Fn23028(m, gt, gu)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
a6:
	gv = c + 92
	m.StepsLeft = b - 1
	ou = Fn23030(m, d+824, gv)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	gw = c + 156
	m.StepsLeft = b - 1
	ow = Fn24634(m, d+888, gw)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	gx = c + 328
	m.StepsLeft = b - 1
	oy = Fn23030(m, d+1060, gx)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(af)+304))
	*(*int32)(unsafe.Add(a, uint32(d)+1124)) = oA
	gy = c + 396
	m.StepsLeft = b - 1
	oB = Fn23030(m, d+1128, gy)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	gz = c + 460
	m.StepsLeft = b - 1
	oD = Fn23030(m, d+1192, gz)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	m.StepsLeft = b - 1
	m.T0[oG].(func(*base.Module, int32, int32))(m, d, d+820)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 57586992
	m.StepsLeft = b - 1
	oI = Fn23022(m, gz)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oK = Fn23022(m, gy)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+236)) = 57587132
	m.StepsLeft = b - 1
	oM = Fn23022(m, gx)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oO = Fn24635(m, gw)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn23022(m, gv)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
a7:
	oS = *(*int32)(unsafe.Add(a, uint32(d)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+8))
	m.StepsLeft = b - 1
	m.T0[oT].(func(*base.Module, int32, int32))(m, d, d+4216)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if b6&1 != 0 {
		goto a8
	}
a9:
	if l2 != 0 {
		goto ba
	}
bb:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if o1 == 1 {
		goto bc
	}
bd:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bY = o9 + pa
	gA = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(bY == gA)|base.B2i32(bZ == 1) == gA {
		goto be
	}
	if bY != 0 {
		goto bf
	}
	if bZ != 1 {
		goto bg
	}
	gC = c + 12
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(gC))) = 0
l:
	pd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pd == 0 {
		goto bh
	}
r:
	gD = c + 88
	m.StepsLeft = b - 1
	b0 = Fn24400(m, c, c+12)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = 57588216
	b1 = c + 92
	qg = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = qg
	pg = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = pg
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	m.StepsLeft = b - 1
	Fn24403(m, d+4224, b1)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(d)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+8))
	m.StepsLeft = b - 1
	m.T0[pj].(func(*base.Module, int32, int32))(m, d, d+4220)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = 57588216
	m.StepsLeft = b - 1
	Fn24404(m, b1)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24404(m, b0)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
bi:
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(pn)
	m.StepsLeft = b - 1
	Fn24404(m, c+12)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pp = Fn23022(m, a5)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	gE = d
	goto N
O:
	c9 = 33548
	goto P
Q:
	b7 = da | 32
	goto R
S:
	db = c + 1556
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if dc != 0 {
		goto bj
	}
	dd = ag
bk:
	if dc != 0 {
		goto bl
	}
	de = 264
bm:
	g3 = *(*int32)(unsafe.Add(a, uint32(de+db)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	m.StepsLeft = b - 1
	g5 = m.T0[g4].(func(*base.Module, int32) int32)(m, dd)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 == 0 {
		b8 = b7
		goto U
	}
	goto T
bj:
	dd = db
	goto bk
bl:
	de = 0
	goto bm
V:
	K = b8
	goto W
X:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 57586676
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	f = d + 68
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+80)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+152)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+228)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+300)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+372)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+444)) = uint16(n)
	o = 25677816
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = o
	df = 57587196
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 57587268
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 57587312
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = 57587356
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+292)) = 57587400
	*(*int32)(unsafe.Add(a, uint32(f)+440)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 57587444
	*(*uint16)(unsafe.Add(a, uint32(f)+516)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+436)) = 57587488
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = 57587532
	dg = 57586548
	*(*int32)(unsafe.Add(a, uint32(f)+584)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+596)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+660)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+748)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = 57586992
	*(*int32)(unsafe.Add(a, uint32(f)+756)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+820)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+832)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+896)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+984)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+992)) = o
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(f)+740)) = gG
	*(*int64)(unsafe.Add(a, uint32(f)+976)) = gG
	*(*uint16)(unsafe.Add(a, uint32(f)+996)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+900)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+836)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+760)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+664)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+600)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+1912)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1908)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1848)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1844)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1784)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1780)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1720)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1716)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1656)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1652)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1592)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1588)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1528)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1524)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1464)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1460)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1400)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1396)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1336)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1332)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1268)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1264)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1204)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1200)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+1188)) = 57585704
	*(*uint16)(unsafe.Add(a, uint32(f)+1128)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1124)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1064)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1060)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+988)) = df
	b9 = d + 2040
	*(*uint8)(unsafe.Add(a, uint32(b9)+8)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 2049
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2024)) = a7
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+1972))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(a7)
	g = d + 2096
	t = 57586220
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	aq = d + 2384
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = a7
	*(*uint8)(unsafe.Add(a, uint32(aq)+12)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aq))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = d + 2400
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+330)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(g)+328)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = d + 2426
	*(*int32)(unsafe.Add(a, uint32(aq))) = 57586884
	ar = d + 2436
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = a8
	*(*uint8)(unsafe.Add(a, uint32(ar)+12)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ar))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d + 2452
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+382)) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+380)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+372)) = d + 2478
	*(*int32)(unsafe.Add(a, uint32(ar))) = 57586884
	as = d + 2488
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = a9
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(as))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = d + 2504
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+434)) = uint16(ba)
	*(*uint8)(unsafe.Add(a, uint32(g)+432)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(g)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+424)) = d + 2530
	*(*int32)(unsafe.Add(a, uint32(as))) = 57586884
	at = d + 2540
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = ba
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(at))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = d + 2556
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+486)) = uint16(bb)
	*(*uint8)(unsafe.Add(a, uint32(g)+484)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(g)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+476)) = d + 2582
	*(*int32)(unsafe.Add(a, uint32(at))) = 57586884
	au = d + 2592
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = bb
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(au))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d + 2608
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+538)) = uint16(bc)
	*(*uint8)(unsafe.Add(a, uint32(g)+536)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+528)) = d + 2634
	*(*int32)(unsafe.Add(a, uint32(au))) = 57586884
	av = d + 2644
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bc
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(av))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = d + 2660
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+590)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(g)+588)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(g)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+580)) = d + 2686
	*(*int32)(unsafe.Add(a, uint32(av))) = 57586884
	aw = d + 2696
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = bd
	*(*uint8)(unsafe.Add(a, uint32(aw)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aw))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = d + 2712
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+642)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(g)+640)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(g)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+632)) = d + 2738
	*(*int32)(unsafe.Add(a, uint32(aw))) = 57586884
	ax = d + 2748
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = be
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ax))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d + 2764
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+694)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+692)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(g)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+684)) = d + 2790
	*(*int32)(unsafe.Add(a, uint32(ax))) = 57586884
	ay = d + 2800
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = bf
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ay))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = d + 2816
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+746)) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(g)+744)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(g)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+736)) = d + 2842
	*(*int32)(unsafe.Add(a, uint32(ay))) = 57586884
	az = d + 2852
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = bg
	*(*uint8)(unsafe.Add(a, uint32(az)+12)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(az))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = d + 2868
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+798)) = uint16(bh)
	*(*uint8)(unsafe.Add(a, uint32(g)+796)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+788)) = d + 2894
	*(*int32)(unsafe.Add(a, uint32(az))) = 57586884
	aA = d + 2904
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = bh
	*(*uint8)(unsafe.Add(a, uint32(aA)+12)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aA))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = d + 2920
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+850)) = uint16(bi)
	*(*uint8)(unsafe.Add(a, uint32(g)+848)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(g)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+840)) = d + 2946
	*(*int32)(unsafe.Add(a, uint32(aA))) = 57586884
	aB = d + 2956
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = bi
	*(*uint8)(unsafe.Add(a, uint32(aB)+12)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aB))) = 57585876
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = d + 2972
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+902)) = uint16(ca)
	*(*uint8)(unsafe.Add(a, uint32(g)+900)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(g)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+892)) = d + 2998
	*(*int32)(unsafe.Add(a, uint32(aB))) = 57586884
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+2956)) = uint16(v)
	w = 25677816
	*(*int32)(unsafe.Add(a, uint32(f)+2952)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3032)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3028)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+2948)) = 57587312
	*(*uint16)(unsafe.Add(a, uint32(f)+3108)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3104)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3024)) = 57587532
	*(*uint16)(unsafe.Add(a, uint32(f)+3180)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3100)) = 57587444
	*(*uint16)(unsafe.Add(a, uint32(f)+3968)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3964)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3904)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3900)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3840)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3836)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3776)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3772)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3712)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3708)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3648)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3644)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3584)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3580)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3520)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3516)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3456)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3452)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3392)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3388)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3324)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3320)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3260)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3256)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3244)) = 57585704
	*(*int32)(unsafe.Add(a, uint32(f)+3172)) = 57587488
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = d + 4105
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = aY
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = d + 4168
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = 57588216
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = 57588652
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = 57588128
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = 57588440
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 57588268
	goto Y
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(I+292)))
	m.StepsLeft = b - 1
	Fn21885(m, hU)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto ab
ac:
	dr = I + 304
	*(*int32)(unsafe.Add(a, uint32(I+292))) = dr
	ds = dn << 2
	if ds == 0 {
		goto o
	}
	base.MemoryCopy(m, dr, cd, ds)
	goto o
ad:
	h0 = *(*int32)(unsafe.Add(a, uint32(I+320)))
	m.StepsLeft = b - 1
	Fn21885(m, h0)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto ae
af:
	dB = I + 330
	*(*int32)(unsafe.Add(a, uint32(I+320))) = dB
	dC = dx << 1
	if dC == 0 {
		goto p
	}
	base.MemoryCopy(m, dB, ce, dC)
	goto p
ah:
	h6 = *(*int32)(unsafe.Add(a, uint32(aZ+268)))
	m.StepsLeft = b - 1
	Fn21885(m, h6)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto ai
aj:
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ+240)))
	m.StepsLeft = b - 1
	Fn21885(m, h9)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto ak
al:
	D = cg
	goto am
an:
	ip = *(*int32)(unsafe.Add(a, uint32(D)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	m.StepsLeft = b - 1
	m.T0[iq].(func(*base.Module, int32, int32, int32))(m, p, D, 768)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	is = Fn23030(m, p+128, p)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iu = Fn23022(m, p)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(D)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+16))
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32, int32, int32))(m, p, D, 512)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iz = Fn23030(m, p - -64, p)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iB = Fn23022(m, p)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto ao
ap:
	dK = iQ
	goto aq
as:
	switch ch {
	case 0:
	default:
		goto g
	case 2:
		goto bn
	}
	iU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dO = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dO < 0 {
		goto bo
	}
	dP = dO >> 5
bp:
	if ab < dP {
		goto g
	}
	ai = bw
	goto c
bn:
	iR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if ci < 0 {
		goto bq
	}
	cj = ci >> 5
br:
	if base.B2i32(uint32(cj) <= uint32(ab))|base.B2i32(ab != cj-1) != 0 {
		goto g
	}
	iS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ci&2 != 0 {
		goto bs
	}
	dN = iS
bt:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1+dN))))
	if iT != 39 {
		goto g
	}
	ai = 0
	goto c
bq:
	cj = iR
	goto br
bs:
	dN = p + 198
	goto bt
bo:
	dP = iU
	goto bp
at:
	dR = iV
	goto au
av:
	dU = i1
	goto aw
ay:
	switch cl {
	case 0:
	default:
		goto h
	case 2:
		goto bu
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dY < 0 {
		goto bv
	}
	dZ = dY >> 5
bw:
	if ac < dZ {
		goto h
	}
	aj = bx
	goto d
bu:
	i2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if cm < 0 {
		goto bx
	}
	cn = cm >> 5
by:
	if base.B2i32(uint32(cn) <= uint32(ac))|base.B2i32(ac != cn-1) != 0 {
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cm&2 != 0 {
		goto bz
	}
	dX = i3
bA:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1+dX))))
	if i4 != 39 {
		goto h
	}
	aj = 0
	goto d
bx:
	cn = i2
	goto by
bz:
	dX = p + 198
	goto bA
bv:
	dZ = i5
	goto bw
az:
	d1 = i6
	goto aA
aB:
	d4 = jc
	goto aC
aE:
	switch cp {
	case 0:
	default:
		goto i
	case 2:
		goto bB
	}
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if d8 < 0 {
		goto bC
	}
	d9 = d8 >> 5
bD:
	if ad < d9 {
		goto i
	}
	ak = by
	goto e
bB:
	jd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cq < 0 {
		goto bE
	}
	cr = cq >> 5
bF:
	if base.B2i32(uint32(cr) <= uint32(ad))|base.B2i32(ad != cr-1) != 0 {
		goto i
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cq&2 != 0 {
		goto bG
	}
	d7 = je
bH:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1+d7))))
	if jf != 39 {
		goto i
	}
	ak = 0
	goto e
bE:
	cr = jd
	goto bF
bG:
	d7 = q + 6
	goto bH
bC:
	d9 = jg
	goto bD
aF:
	eb = jh
	goto aG
aH:
	ee = jn
	goto aI
aK:
	switch ct {
	case 0:
	default:
		goto j
	case 2:
		goto bI
	}
	jr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ei = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ei < 0 {
		goto bJ
	}
	ej = ei >> 5
bK:
	if ae < ej {
		goto j
	}
	am = bz
	goto f
bI:
	jo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cu < 0 {
		goto bL
	}
	cv = cu >> 5
bM:
	if base.B2i32(uint32(cv) <= uint32(ae))|base.B2i32(ae != cv-1) != 0 {
		goto j
	}
	jp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cu&2 != 0 {
		goto bN
	}
	eh = jp
bO:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1+eh))))
	if jq != 39 {
		goto j
	}
	am = 0
	goto f
bL:
	cv = jo
	goto bM
bN:
	eh = q + 6
	goto bO
bJ:
	ej = jr
	goto bK
aL:
	el = js
	goto aM
aO:
	jF = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(jF)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 25677816
	eo = d + 2384
	ep = K & 1024
	aR = h + 12
	aS = h + 50
	aT = h + 24
	W = a0
	L = a0
	J = a0
	an = a0
	X = a0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = W & 1
	if cx != 0 {
		goto bQ
	}
bR:
	if uint32(W&255) < 2 {
		goto bS
	}
	eq = 0
bT:
	if eq != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	er = W & 6
	if base.B2i32(ep == 0)&base.B2i32(er == 2) != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	es = 1
	et = int32(uint32(W&254) >> (uint(es) % 32))
	eu = 0
	ev = h - -64
	m.StepsLeft = b - 1
	Fn24478(m, D, es, et, eu, 5, eu, cx, ev)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(i)+912))
	m.StepsLeft = b - 1
	Fn24615(m, h+8, ev, jP, K, h+63, l3)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	E = eo + an*52
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if jR != 0 {
		goto bU
	}
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ew
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(jU)
	ex = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT == ex {
		goto bW
	}
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	cz = ex
s:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cz
	jW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = jW
	bA = E + 32
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if jX != 0 {
		goto bX
	}
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*uint8)(unsafe.Add(a, uint32(E)+40)) = uint8(eA)
	cA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aS != cA {
		goto bZ
	}
	eB = E + 42
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = eB
	eC = ez << 1
	if eC != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586884
	if eA == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn21885(m, cA)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57585876
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if j2 != 0 {
		goto b2
	}
b3:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+63)))
	cB = 0
	eD = h - -64
	m.StepsLeft = b - 1
	Fn24478(m, D, cB, et, cB, 5, cB, cx, eD)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+912))
	m.StepsLeft = b - 1
	Fn24615(m, h+8, eD, j6, K, h+7, l3)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eE = an + bB
	F = eo + eE*52
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if j8 != 0 {
		goto b4
	}
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eF
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(kb)
	eG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT == eG {
		goto b6
	}
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(kc)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	cD = eG
u:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cD
	kd = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = kd
	bC = F + 32
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(F)+40)))
	if ke != 0 {
		goto b7
	}
b8:
	eI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*uint8)(unsafe.Add(a, uint32(F)+40)) = uint8(eJ)
	cE = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aS != cE {
		goto b9
	}
	eK = F + 42
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = eK
	eL = eI << 1
	if eL != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586884
	if eJ == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn21885(m, cE)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57585876
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if kj != 0 {
		goto cc
	}
cd:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if bD != 0 {
		goto ce
	}
	cF = 0
cf:
	if bB != 0 {
		goto cg
	}
	cG = 0
ch:
	km = base.B2i32(uint32(W&255) < 2)
	if uint32(W&255) < 2 {
		aU = cF
		aV = cG
		goto w
	}
	eM = 1
	eN = bB ^ eM
	if eN != 0 {
		goto ci
	}
	eO = eM
cj:
	if eO != 0 {
		goto ck
	}
cl:
	eP = bD ^ 1
	eQ = 0
	if L|base.B2i32(eP == eQ) == eQ {
		goto cm
	}
	if base.B2i32(L == 0)|eP != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	kp = Fn24617(m, bC, L+32)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if kp != 0 {
		bG = L
		bH = J
		bI = X
		goto n
	}
	aU = L
	aV = J
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cG
	eR = 4
	eS = i + X<<(uint(eR)%32)
	qc = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eS)+4)) = qc
	cH = base.B2i32(er == eR)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	kr = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = kr
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586220
	cI = X + 1
	eT = 0
	if base.B2i32(K&128 == eT)|base.B2i32(bB&bD == eT) != 0 {
		eY = cI
		goto x
	}
	eU = 0
	if km|base.B2i32(aV == eU) == eU {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	eV = i + cI<<4
	qd = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eV)+4)) = qd
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	ku = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = ku
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586220
	eW = X + 2
	if uint32(W&255) < 2 {
		bF = eW
		goto y
	}
	bE = eW
cp:
	if aU == 0 {
		bF = bE
		goto y
	}
	m.StepsLeft = b - 1
	kv = Fn24617(m, bC, aU+32)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv != 0 {
		eY = bE
		goto x
	}
	bF = bE
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	eX = i + bF<<4
	qe = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eX)+4)) = qe
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	kx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = kx
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586220
	bG = aU
	bH = aV
	bI = bF + 1
n:
	a1 = bG
	a2 = bH
	a3 = bD + eE
	H = bI
k:
	if uint32(W&255) < 5 {
		W = W + 1
		L = a1
		J = a2
		an = a3
		X = H
		goto bP
	}
	if 2 <= H {
		goto cq
	}
cr:
	if H <= 0 {
		goto z
	}
	fU = H & 3
	fV = 0
	if 4 <= uint32(H) {
		goto cs
	}
	fX = fV
ct:
	fY = fU
	cV = i + fX<<4
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	m.StepsLeft = b - 1
	m.T0[lI].(func(*base.Module, int32, int32))(m, d, cV)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	fZ = fY - 1
	if fZ != 0 {
		fY = fZ
		cV = cV + 16
		goto cu
	}
z:
	m.StepsLeft = b - 1
	lK = Fn23022(m, h - -64)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto aP
bQ:
	jG = *(*int32)(unsafe.Add(a, uint32(D)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+20))
	m.StepsLeft = b - 1
	jI = m.T0[jH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI == 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	jK = *(*int32)(unsafe.Add(a, uint32(i)+912))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+84)))
	if jN&65505 != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	goto bR
bS:
	eq = ep
	goto bT
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	Fn21885(m, jS)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto bV
bW:
	cy = E + 16
	ey = ew << 2
	if ey == 0 {
		cz = cy
		goto s
	}
	base.MemoryCopy(m, cy, aT, ey)
	cz = cy
	goto s
bX:
	jY = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn21885(m, jY)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cA
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(j0)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aS
	goto t
b0:
	base.MemoryCopy(m, eB, aS, eC)
	goto b1
b2:
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn21885(m, j3)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto b3
b4:
	j9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn21885(m, j9)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b5
b6:
	cC = F + 16
	eH = eF << 2
	if eH == 0 {
		cD = cC
		goto u
	}
	base.MemoryCopy(m, cC, aT, eH)
	cD = cC
	goto u
b7:
	kf = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	Fn21885(m, kf)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aS
	goto v
ca:
	base.MemoryCopy(m, eK, aS, eL)
	goto cb
cc:
	kk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn21885(m, kk)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto cd
ce:
	cF = F
	goto cf
cg:
	cG = E
	goto ch
m:
	aU = L
	aV = J
	goto w
ci:
	eO = J
	goto cj
ck:
	if base.B2i32(J == 0)|eN != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	kn = Fn24617(m, bA, J+32)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn == 0 {
		goto m
	}
	goto cl
cm:
	bG = 0
	bH = J
	bI = X
	goto n
x:
	bG = aU
	bH = aV
	bI = eY
	goto n
cn:
	m.StepsLeft = b - 1
	ks = Fn24617(m, bA, aV+32)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks != 0 {
		bE = cI
		goto cp
	}
	goto co
cq:
	eZ = h + 12
	a4 = 1
	bJ = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = m.G0
	j = ky - 112
	m.G0 = j
	Y = i + a4<<4
	bK = Y - 16
	e0 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if e0 != 0 {
		goto cv
	}
	e5 = 0
cw:
	e6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if e6 != 0 {
		goto cx
	}
	fb = 0
cy:
	if fb != e5 {
		goto cz
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if fp != 0 {
		goto cA
	}
	fu = 0
cB:
	fv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fv != 0 {
		goto cC
	}
	fA = 0
cD:
	if fA == fu {
		cR = 0
		goto B
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if fB != 0 {
		goto cE
	}
	fG = 0
cF:
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fH != 0 {
		goto cG
	}
	fM = 0
cH:
	if fM < fG {
		goto cI
	}
	fN = 1
cJ:
	cR = fN
B:
	m.G0 = j + 112
	if 0 < cR {
		goto cK
	}
	fR = 1
	cT = a4 + fR
	fS = base.B2i32(cT < H)
	if cT < H {
		goto cL
	}
	fT = fR
cM:
	if (fS|bJ)&1 != 0 {
		a4 = fT
		bJ = fS & bJ
		goto A
	}
	goto cr
cv:
	kz = *(*int32)(unsafe.Add(a, uint32(e0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kz
	N = j + 44
	kA = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kA)
	*(*int32)(unsafe.Add(a, uint32(N))) = 25677816
	cJ = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cJ == 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	bL = Fn23271(m, cJ)
	a = m.M
	b = m.StepsLeft
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if bL <= 1023 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bL
	e2 = e1 | -32
cP:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(e2)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bL + 1
cQ:
	kC = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	m.StepsLeft = b - 1
	kE = Fn23022(m, N)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if e3 < 0 {
		goto cR
	}
	e4 = e3 >> 5
cS:
	e5 = e4
	goto cw
cN:
	kB = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kB)
	goto cQ
cO:
	e2 = e1&31 | bL<<5
	goto cP
cR:
	e4 = kD
	goto cS
cx:
	kG = *(*int32)(unsafe.Add(a, uint32(e6)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kG
	O = j + 44
	kH = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(O))) = 25677816
	cK = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cK == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	bM = Fn23271(m, cK)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if bM <= 1023 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bM
	e8 = e7 | -32
cV:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cK
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bM + 1
cW:
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	m.StepsLeft = b - 1
	kL = Fn23022(m, O)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if e9 < 0 {
		goto cX
	}
	fa = e9 >> 5
cY:
	fb = fa
	goto cy
cT:
	kI = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kI)
	goto cW
cU:
	e8 = e7&31 | bM<<5
	goto cV
cX:
	fa = kK
	goto cY
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if fc != 0 {
		goto cZ
	}
	fh = 0
c0:
	fi = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fi != 0 {
		goto c1
	}
	fn = 0
c2:
	if fn < fh {
		goto c3
	}
	fo = 1
c4:
	cR = fo
	goto B
cZ:
	kN = *(*int32)(unsafe.Add(a, uint32(fc)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kN
	P = j + 44
	kO = 8
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kO)
	*(*int32)(unsafe.Add(a, uint32(P))) = 25677816
	cL = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cL == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	bN = Fn23271(m, cL)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bN <= 1023 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bN
	fe = fd | -32
c7:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cL
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bN + 1
c8:
	kQ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ff = int32(*(*int16)(unsafe.Add(a, uint32(P)+4)))
	m.StepsLeft = b - 1
	kS = Fn23022(m, P)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if ff < 0 {
		goto c9
	}
	fg = ff >> 5
da:
	fh = fg
	goto c0
c5:
	kP = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kP)
	goto c8
c6:
	fe = fd&31 | bN<<5
	goto c7
c9:
	fg = kR
	goto da
c1:
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kU
	Q = j + 44
	kV = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kV)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25677816
	cM = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cM == 0 {
		goto db
	}
	m.StepsLeft = b - 1
	bO = Fn23271(m, cM)
	a = m.M
	b = m.StepsLeft
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if bO <= 1023 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bO
	fk = fj | -32
dd:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bO + 1
de:
	kX = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fl = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	m.StepsLeft = b - 1
	kZ = Fn23022(m, Q)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if fl < 0 {
		goto df
	}
	fm = fl >> 5
dg:
	fn = fm
	goto c2
db:
	kW = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kW)
	goto de
dc:
	fk = fj&31 | bO<<5
	goto dd
df:
	fm = kY
	goto dg
c3:
	fo = -1
	goto c4
cA:
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k1
	R = j + 44
	k2 = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k2)
	*(*int32)(unsafe.Add(a, uint32(R))) = 25677816
	cN = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cN == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	bP = Fn23271(m, cN)
	a = m.M
	b = m.StepsLeft
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if bP <= 1023 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bP
	fr = fq | -32
dj:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cN
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bP + 1
dk:
	k4 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fs = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	m.StepsLeft = b - 1
	k6 = Fn23022(m, R)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if fs < 0 {
		goto dl
	}
	ft = fs >> 5
dm:
	fu = ft
	goto cB
dh:
	k3 = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k3)
	goto dk
di:
	fr = fq&31 | bP<<5
	goto dj
dl:
	ft = k5
	goto dm
cC:
	k8 = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k8
	S = j + 44
	k9 = 8
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(k9)
	*(*int32)(unsafe.Add(a, uint32(S))) = 25677816
	cO = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cO == 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	bQ = Fn23271(m, cO)
	a = m.M
	b = m.StepsLeft
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if bQ <= 1023 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bQ
	fx = fw | -32
dp:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ + 1
dq:
	lb = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fy = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	m.StepsLeft = b - 1
	ld = Fn23022(m, S)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if fy < 0 {
		goto dr
	}
	fz = fy >> 5
ds:
	fA = fz
	goto cD
dn:
	la = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(la)
	goto dq
do:
	fx = fw&31 | bQ<<5
	goto dp
dr:
	fz = lc
	goto ds
cE:
	lf = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = lf
	T = j + 44
	lg = 8
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lg)
	*(*int32)(unsafe.Add(a, uint32(T))) = 25677816
	cP = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cP == 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	bR = Fn23271(m, cP)
	a = m.M
	b = m.StepsLeft
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if bR <= 1023 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bR
	fD = fC | -32
dv:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cP
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(fD)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bR + 1
dw:
	li = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fE = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	m.StepsLeft = b - 1
	lk = Fn23022(m, T)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if fE < 0 {
		goto dx
	}
	fF = fE >> 5
dy:
	fG = fF
	goto cF
dt:
	lh = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lh)
	goto dw
du:
	fD = fC&31 | bR<<5
	goto dv
dx:
	fF = lj
	goto dy
cG:
	lm = *(*int32)(unsafe.Add(a, uint32(fH)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = lm
	U = j + 44
	ln = 8
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(ln)
	*(*int32)(unsafe.Add(a, uint32(U))) = 25677816
	cQ = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cQ == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	bS = Fn23271(m, cQ)
	a = m.M
	b = m.StepsLeft
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if bS <= 1023 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bS
	fJ = fI | -32
dB:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cQ
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(fJ)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bS + 1
dC:
	lp = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(U)+4)))
	m.StepsLeft = b - 1
	lr = Fn23022(m, U)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if fK < 0 {
		goto dD
	}
	fL = fK >> 5
dE:
	fM = fL
	goto cH
dz:
	lo = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(lo)
	goto dC
dA:
	fJ = fI&31 | bS<<5
	goto dB
dD:
	fL = lq
	goto dE
cI:
	fN = -1
	goto cJ
cK:
	bT = Y - 12
	gH = *(*int64)(unsafe.Add(a, uint32(bT)))
	qf = *(*int64)(unsafe.Add(a, uint32(Y)+4))
	*(*int64)(unsafe.Add(a, uint32(bT))) = qf
	*(*int64)(unsafe.Add(a, uint32(eZ))) = gH
	fO = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = lt
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = fO
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 57586220
	fP = 1
	cS = a4 + fP
	lu = base.B2i32(cS < H)
	if cS < H {
		goto dF
	}
	fQ = fP
dG:
	a4 = fQ
	bJ = lu
	goto A
dF:
	fQ = cS
	goto dG
cL:
	fT = cT
	goto cM
cs:
	aW = i
	fW = fV
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	m.StepsLeft = b - 1
	m.T0[lw].(func(*base.Module, int32, int32))(m, d, aW)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+8))
	m.StepsLeft = b - 1
	m.T0[lz].(func(*base.Module, int32, int32))(m, d, aW+16)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	m.StepsLeft = b - 1
	m.T0[lC].(func(*base.Module, int32, int32))(m, d, aW+32)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	m.StepsLeft = b - 1
	m.T0[lF].(func(*base.Module, int32, int32))(m, d, aW+48)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	cU = fW + 4
	if H&-4 != cU {
		aW = aW - -64
		fW = cU
		goto dH
	}
	if fU == 0 {
		goto z
	}
	fX = cU
	goto ct
aQ:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f0 != 0 {
		goto dI
	}
	f1 = ag
dJ:
	if f0 != 0 {
		goto dK
	}
	f2 = 264
dL:
	lM = *(*int32)(unsafe.Add(a, uint32(f2+cg)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+20))
	m.StepsLeft = b - 1
	lO = m.T0[lN].(func(*base.Module, int32) int32)(m, f1)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		goto aS
	}
	goto aR
dI:
	f1 = cg
	goto dJ
dK:
	f2 = 0
	goto dL
aT:
	f3 = c + 1556
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f4 != 0 {
		goto dM
	}
	f5 = ag
dN:
	if f4 != 0 {
		goto dO
	}
	f6 = 264
dP:
	mp = *(*int32)(unsafe.Add(a, uint32(f6+f3)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+36))
	m.StepsLeft = b - 1
	mr = m.T0[mq].(func(*base.Module, int32, int32, int32) int32)(m, f5, -4, l3)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if mr != 0 {
		goto dQ
	}
dR:
	f8 = c + 1556
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f9 != 0 {
		goto dS
	}
	ga = ag
dT:
	if f9 != 0 {
		goto dU
	}
	gb = 264
dV:
	mC = *(*int32)(unsafe.Add(a, uint32(gb+f8)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+36))
	m.StepsLeft = b - 1
	mE = m.T0[mD].(func(*base.Module, int32, int32, int32) int32)(m, ga, -5, l3)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 0 {
		goto dW
	}
dX:
	gd = c + 88
	m.StepsLeft = b - 1
	bU = Fn24672(m, gd, l1, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	ge = bU + 4
	m.StepsLeft = b - 1
	mQ = Fn23030(m, d+580, ge)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+644)) = mS
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+72)))
	*(*uint8)(unsafe.Add(a, uint32(d)+648)) = uint8(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(d)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	m.StepsLeft = b - 1
	m.T0[mV].(func(*base.Module, int32, int32))(m, d, d+576)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 57587132
	m.StepsLeft = b - 1
	mX = Fn23022(m, ge)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bV = Fn24661(m, gd, l1, 0)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	gf = bV + 4
	m.StepsLeft = b - 1
	m0 = Fn23030(m, d+216, gf)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = m2
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+72)))
	*(*uint8)(unsafe.Add(a, uint32(d)+284)) = uint8(m3)
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	m.StepsLeft = b - 1
	m.T0[m5].(func(*base.Module, int32, int32))(m, d, d+212)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 57587132
	m.StepsLeft = b - 1
	m7 = Fn23022(m, gf)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto aU
dM:
	f5 = f3
	goto dN
dO:
	f6 = 0
	goto dP
dQ:
	m.StepsLeft = b - 1
	cW = Fn24666(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	f7 = cW + 4
	m.StepsLeft = b - 1
	mu = Fn23030(m, d+436, f7)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cW)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(d)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)+8))
	m.StepsLeft = b - 1
	m.T0[my].(func(*base.Module, int32, int32))(m, d, d+432)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 57587132
	m.StepsLeft = b - 1
	mA = Fn23022(m, f7)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto dR
dS:
	ga = f8
	goto dT
dU:
	gb = 0
	goto dV
dW:
	m.StepsLeft = b - 1
	cX = Fn24669(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gc = cX + 4
	m.StepsLeft = b - 1
	mH = Fn23030(m, d+508, gc)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+572)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(d)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	m.StepsLeft = b - 1
	m.T0[mL].(func(*base.Module, int32, int32))(m, d, d+504)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 57587132
	m.StepsLeft = b - 1
	mN = Fn23022(m, gc)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	goto dX
aV:
	m.StepsLeft = b - 1
	Fn23005(m, gh)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn23005(m, bW)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn23005(m, bX)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto a0
a1:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n9 <= 0 {
		goto a7
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn23005(m, gr)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn23005(m, gt)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto a6
a8:
	oV = *(*int32)(unsafe.Add(a, uint32(d)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	m.StepsLeft = b - 1
	m.T0[oW].(func(*base.Module, int32, int32))(m, d, d+4200)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	goto a9
ba:
	oY = *(*int32)(unsafe.Add(a, uint32(d)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+8))
	m.StepsLeft = b - 1
	m.T0[oZ].(func(*base.Module, int32, int32))(m, d, d+4204)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto bb
bc:
	cY = c + 88
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o4 = (o2 | base.B2i32(o3 != 0)) & 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+4)) = uint8(o4)
	*(*int32)(unsafe.Add(a, uint32(cY))) = 57588128
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = uint8(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(d)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+8))
	m.StepsLeft = b - 1
	m.T0[o7].(func(*base.Module, int32, int32))(m, d, d+4208)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn24407(m, c+12, base.F64_convert_i32_s(bZ), bY)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	goto l
bf:
	gB = c + 12
	*(*int64)(unsafe.Add(a, uint32(gB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = bY
	goto l
bg:
	m.StepsLeft = b - 1
	Fn24406(m, c+12, base.F64_convert_i32_s(bZ))
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto l
bh:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pe == 0 {
		goto bi
	}
	goto r
	goto r
}
func Fn25723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, ad, ld, ae, le, aL, cO, fE, lf, n, lg, fF, lh, e, li, cP int32
	var fG, lj, lk, cQ, Y, ll, bi, lm, aM, ap, ln, fH, lo, lp, lq, aN int32
	var fI, fJ, lr, aO, aP, ls, lt, lu, lv, cR, lw, cS, bj, lx, ly, lz int32
	var lA, af, fK, bk, T, bl, aq, bm, fL, ar, cT, cU, cV, fM, fN, fO int32
	var fP, fQ, fR, cW, fS, O, P, fT, fU, cX, fV, fW, cY, cZ, fX, fY int32
	var fZ, f0, f1, f2, c0, c1, f3, lB, aQ, bn, f4, bo, f5, f6, f7, bp int32
	var f8, f9, c2, c3, ga, gb, gc, gd, c4, ge, gf, lC, c5, aR, c6, gg int32
	var gh, gi, gj, gk, bq, aS, lD, lE, aT, as, br, gl, c7, c8, gm, lF int32
	var gn, gp, c9, bs, gq, at, gr, gs, au, gt, lG, gu, lH, bt, lI, lJ int32
	var gv, gw, gx, bu, gy, gz, da, gA, lK, gB, Z, aa, db, dc, av, gC int32
	var dd, bv, gD, de, df, gE, lL, gF, gG, bw, dg, gH, gI, aw, ax, gJ int32
	var lM, bx, lN, gK, lO, gL, lP, gM, gN, gO, gP, gQ, lQ, aU, dh, di int32
	var dj, gR, by, gS, gT, ay, gU, bz, lR, lS, gV, lT, lU, lV, aV, bA int32
	var dk, gW, dl, gX, gY, gZ, g0, g1, g2, lW, g3, dm, dn, do, dp, g4 int32
	var g5, lX, lY, dq, g6, az, g7, g8, lZ, l5, l6, g9, l7, ha, l8, hb int32
	var aW, aX, bB, bC, l9, hc, ma, mb, dr, r, aA, bD, hd, he, mc, md int32
	var hf, me, ds, bE, hg, dt, hh, bF, bG, du, bH, dv, bI, hi, hj, hk int32
	var mf, mg, hl, dw, mh, dx, hm, mi, hn, ho, hp, hq, hr, mj, aY, dy int32
	var hs, mk, ht, hu, hv, hw, dz, dA, ml, mm, mn, hx, dB, mo, mp, aZ int32
	var mq, dC, hy, dD, mr, bJ, ms, hz, hA, hB, dE, dF, mt, mu, dG, mv int32
	var hC, mw, mx, my, bK, ab, aB, a0, mz, dH, hD, dI, ag, hE, hF, dJ int32
	var hG, bL, dK, hH, a1, a2, hI, q, a3, hJ, mA, hK, mB, mC, hL, mD int32
	var mE, mF, bM, mG, dL, bN, hM, hN, bO, hO, mH, mI, aC, a4, hP, hQ int32
	var hR, dM, hS, ah, bP, g, G, bQ, I, hT, a5, a6, hU, h, H, hV int32
	var mJ, hW, mK, mL, hX, mM, mN, mO, bR, mP, dN, dO, hY, dP, ai, hZ int32
	var mQ, j, aj, dQ, h0, mR, mS, h1, h2, h3, mT, mU, h4, mV, mW, bS int32
	var bT, h5, h6, h7, mX, h8, h9, ia, dR, mY, ib, ic, mZ, id, ie, dS int32
	var ig, m0, ih, dT, dU, m1, m2, dV, m3, ii, dW, bU, dX, dY, m4, m5 int32
	var dZ, m6, ij, ik, m7, m8, m9, na, nb, d0, d1, d2, u, v, s, J int32
	var w, il, im, d3, in, d4, io, nc, ip, aD, bV, bW, bX, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, bY, iq, ir, is, it, iu, aE, nm, bZ, b0 int32
	var nn, no, np, nq, nr, ns, nt, d5, d6, iv, iw, ix, iy, d7, nu, iz int32
	var nv, iA, iB, b1, nw, Q, b2, nx, ny, nz, nA, U, nB, c, nC, d8 int32
	var nD, nE, b3, d9, ea, nF, iC, b4, iD, iE, nG, b5, a7, b6, eb, R int32
	var iF, aF, nH, iG, nI, iH, iI, ec, nJ, nK, ed, ee, iJ, ef, iK, nL int32
	var eg, iL, eh, iM, nM, nN, ei, iN, K, b7, iO, ej, nO, nP, b8, ek int32
	var el, nQ, iP, b9, iQ, iR, nR, iS, em, nS, nT, ca, en, eo, nU, iT int32
	var cb, iU, iV, nV, iW, ep, iX, nW, nX, iY, iZ, i0, nY, i1, i2, a8 int32
	var i3, nZ, cc, i4, i5, eq, i6, er, cd, aG, n0, n1, n2, n3, n4, n5 int32
	var i7, n6, es, i8, L, ce, i9, et, n7, n8, cf, eu, ev, n9, ja, cg int32
	var jb, jc, oa, jd, ew, ob, oc, ch, ex, ey, od, je, ci, jf, jg, oe int32
	var jh, ez, ji, of, og, jj, jk, jl, oh, oi, cj, jm, d, k, f, i int32
	var o, S, x, l, t, a9, ba, jn, jo, ck, eA, jp, jq, oj, bb, cl int32
	var jr, ok, js, jt, ol, ju, jv, jw, jx, jy, cm, om, jz, jA, on, oo int32
	var op, oq, ak, or, jB, eB, eC, jC, aH, jD, os, bc, jE, V, ot, eD int32
	var eE, jF, ou, jG, ov, ow, ox, oy, oz, al, oA, jH, jI, eF, cn, oB int32
	var eG, jJ, jK, oC, oD, jL, jM, oE, jN, oF, jO, eH, eI, eJ, eK, co int32
	var eL, jP, cp, oG, oH, eM, oI, eN, oJ, oK, eO, cq, eP, eQ, oL, jQ int32
	var cr, jR, jS, oM, jT, cs, oN, oO, oP, eR, oQ, oR, eS, ct, eT, eU int32
	var oS, jU, cu, jV, jW, oT, aI, bd, eV, oU, jX, jY, jZ, oV, oW, oX int32
	var oY, am, oZ, j0, eW, j1, o0, j2, o1, o2, o3, j3, j4, y, z, A int32
	var B, p, C, D, E, j5, o4, o5, an, o6, j6, j7, eX, j8, N, o7 int32
	var j9, ka, kb, o8, o9, pa, pb, kc, pc, pd, pe, eY, pf, pg, kd, ke int32
	var ph, pi, pj, kf, kg, kh, pk, pl, pm, eZ, e0, pn, cv, po, e1, pp int32
	var pq, cw, e2, e3, pr, ki, cx, kj, kk, ps, kl, km, e4, kn, ko, F int32
	var be, e5, pt, pu, e6, pv, pw, e7, cy, e8, e9, px, kp, cz, kq, kr int32
	var py, ks, fa, fb, aJ, kt, pz, ku, fc, fd, pA, fe, pB, pC, cA, cB int32
	var ff, fg, pD, kv, cC, kw, kx, pE, ky, cD, cE, bf, fh, kz, kA, kB int32
	var fi, kC, kD, fj, kE, kF, pF, pG, kG, kH, kI, fk, kJ, ao, pH, cF int32
	var pI, kK, pJ, pK, kL, pL, pM, kM, pN, pO, kN, kO, pP, kP, pQ, kQ int32
	var fl, kR, kS, ac, kT, fm, pR, kU, pS, fn, pT, pU, fo, cG, fp, fq int32
	var pV, kV, cH, kW, kX, pW, fr, W, pX, fs, kY, pY, cI, pZ, kZ, ft int32
	var p0, p1, fu, cJ, fv, fw, p2, k0, cK, k1, k2, p3, fx, k3, fy, p4 int32
	var k4, cL, p5, k5, cM, bg, p6, fz, p7, fA, p8, fB, fC, bh, k6, fD int32
	var k7, p9, k8, qa, qb, aK, k9, qc, cN, qd, qe, qf, qg, la, lb int32
	var qh, qi, qj, lc int64
	_ = me
	X = l3
	ad = 0
	ld = m.G0
	ae = ld - 1024
	m.G0 = ae
	if l4 == ad {
		goto d
	}
	le = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < le {
		goto d
	}
	aL = 0
	if base.B2i32(base.B2i32(l0 == aL)|base.B2i32(l1 == aL)|base.B2i32(l2 < -1) == aL)&base.B2i32(base.I32_extend8_s(X-126) < aL) == aL {
		goto ao
	}
	if l2 == -1 {
		goto ap
	}
	n = l2
aq:
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if lg == 3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dC
	hy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = hy
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = lc
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dC
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = lc
	dD = X & hy
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dD
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(base.B2i32(253 < uint32(X)))
	if n == dC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = -1
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hz != 0 {
		goto at
	}
	hA = l0 + 140
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dE == 0 {
		goto av
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= mu {
		bK = l1
		ab = n
		aB = X
		a0 = dE
		goto aw
	}
	if hB == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dG = Fn21884(m, dE, n)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if dG == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dG
	hC = dG
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = my
	ab = mx
	aB = mw
	a0 = hC
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
	if 254 <= uint32(aB&255) {
		goto ay
	}
	dH = ad
az:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if hD&4 != 0 {
		goto aA
	}
aB:
	dI = 1
	ag = aB & dI
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hF = aB & 255
	if 254 <= uint32(hF) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = hF
	aC = 10
	a4 = 0
l:
	if ab <= 0 {
		goto aD
	}
	hQ = l0 + 140
	hR = -1
	dM = 0
	hS = dM
	ah = aC
	bP = dM
	g = hR
	G = a4
	bQ = dM
	I = hR
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 1
	a5 = bP + hT
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(bK+bP<<(uint(hT)%32)))))
	if a6&64512 != 55296 {
		h = a6
		H = a5
		goto r
	}
	if ab == a5 {
		h = a6
		H = a5
		goto r
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(bK+a5<<1))))
	if hU&64512 != 56320 {
		h = a6
		H = a5
		goto r
	}
	h = a6<<10 + hU - 56613888
	H = bP + 2
r:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if hV != 0 {
		goto aF
	}
aG:
	if uint32(h) <= 55295 {
		goto aH
	}
	if uint32(h) <= 65535 {
		goto aI
	}
	if 1114111 < uint32(h) {
		bR = 3796
		goto s
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[40]))))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+mN<<1)+uint32(_consts[41]))))
	bR = h&31 + mO<<2
s:
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[41]))))
	dN = mP & 31
aJ:
	dO = H - 1
	hY = a0 + dO
	if 22 < dN {
		goto aK
	}
	dP = dN
aL:
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(dP)
	ai = dP & 255
	hZ = int32(int64(int32(1)<<(uint(ai)%32)) | int64(hS))
	if 65536 <= uint32(h) {
		goto aM
	}
	j = hZ
aN:
	if hD&2 == 0 {
		aj = bQ
		goto B
	}
	if h&-4 == 8204 {
		goto C
	}
	switch h - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		goto C
	default:
		aj = bQ
	}
B:
	if ai == 0 {
		goto aO
	}
	h2 = ai - 1
	if h2 != 12 {
		goto aP
	}
	h3 = 0
aQ:
	if h3 == 0 {
		goto aR
	}
	if uint32(ai-19) <= 2 {
		goto aS
	}
	h9 = ai - 7
	if h9 != 0 {
		goto aT
	}
	if base.B2i32(h != 13)|base.B2i32(ab <= H) != 0 {
		id = base.B2i32(H < ab)
		goto D
	}
	ic = 1
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+H<<(uint(ic)%32)))))
	if mZ != 10 {
		id = ic
		goto D
	}
	u = j
	v = ah
	s = g
	J = G
	w = I
e:
	if H < ab {
		hS = u
		ah = v
		bP = H
		g = s
		G = J
		bQ = aj
		I = w
		goto aE
	}
	if s < 0 {
		aD = u
		bV = v
		bW = aj
		bX = w
		goto t
	}
	if 125 < uint32(s) {
		goto aU
	}
	il = J
aV:
	im = 125
	if uint32(im) <= uint32(s) {
		goto aW
	}
	d3 = s
aX:
	in = il
	d4 = ae + d3<<2
	io = d3 + 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if in == 2 {
		goto aZ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(d4)))
	ip = io - 1
	if 0 < ip {
		in = nc
		d4 = d4 - 4
		io = ip
		goto aY
	}
	aD = u
	bV = v
	bW = aj
	bX = w
t:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if nd&4 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = bW
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ng+nh<<3-8))) = ab
E:
	if base.B2i32(bV&255 == 1)&dH != 0 {
		goto a1
	}
a2:
	if 254 <= uint32(aB&255) {
		goto a3
	}
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bY <= 0 {
		b1 = aD
		goto F
	}
	iq = bY & 3
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	is = 0
	if 4 <= uint32(bY) {
		goto a5
	}
	iv = is
	iw = aD
a6:
	ix = iq
	iy = iw
	d7 = iv<<3 + ir + 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(d7)))
	iz = 1
	nv = *(*int32)(unsafe.Add(a, uint32(nu&iz<<2)+uint32(_consts[42])))
	iA = nv | iy
	iB = ix - iz
	if iB != 0 {
		ix = iB
		iy = iA
		d7 = d7 + 8
		goto a7
	}
	b1 = iA
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bX
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = b1 | int32(uint32(b1&128)>>7)&base.B2i32(nw != 0)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Q
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	nx = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	ny = Fn25722(m, l0+48, l0+24, nx, Q)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
d:
	m.G0 = ae + 1024
	m.StepsLeft = b
	return
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto d
ap:
	cO = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = cO + 2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cO))))
	if lf != 0 {
		cO = fE
		goto a9
	}
	n = (fE - 2) >> 1
	goto aq
ar:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fF
	if n == fF {
		goto ba
	}
	m.StepsLeft = b - 1
	e = Fn21883(m, n*7)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if e == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cP&1 != 0 {
		goto bc
	}
bd:
	fG = X & 1
	m.StepsLeft = b - 1
	Fn25723(m, l0, l1, n, fG, l4)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lk {
		aZ = e
		goto m
	}
	cQ = e + n<<2
	Y = cQ + n<<1
	if l4 != 0 {
		goto be
	}
bf:
	aO = 0
n:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aP != 0 {
		goto bg
	}
bh:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	lu = Fn25719(m, l0, cQ, n, 2, l4)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	cR = 0
	if l4 == cR {
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lw {
		goto c
	}
	if e == 0 {
		goto bi
	}
	cS = 27
	if l0 == 0 {
		bz = cS
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != bj {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn25716(m, l0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lz {
		goto c
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lA <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < fK {
		goto bl
	}
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if 0 < lB {
		goto bn
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if lK <= 0 {
		goto c
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if gB <= 0 {
		goto c
	}
	Z = 0
	aa = cR
	db = ad
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = af + db*12
	av = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if gC == 0 {
		goto bp
	}
bq:
	dd = av - aa
	if gC == 0 {
		goto br
	}
	if dd <= 0 {
		goto bs
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dc)))
	gQ = gP & 2147483647
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = Z
	dh = dd
	di = gQ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP < 0 {
		goto bu
	}
	dj = di
bv:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(lQ+dj<<1))))
	if gR&65532 == 8204 {
		by = aU
		goto G
	}
	switch gR - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		by = aU
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+aU<<2))) = dj
	by = aU + 1
G:
	gS = 1
	gT = dh - gS
	if gT != 0 {
		aU = by
		dh = gT
		di = di + gS
		goto bt
	}
	ay = by
h:
	gU = db + 1
	if gU != gB {
		Z = ay
		aa = av
		db = gU
		goto bo
	}
c:
	lR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if lR <= 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ls
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP < hx {
		goto by
	}
	dB = hx
bz:
	if dB != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = lt
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if mp < 2 {
		aZ = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	aZ = e
m:
	m.StepsLeft = b - 1
	Fn21885(m, aZ)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 3
	goto d
ba:
	m.StepsLeft = b - 1
	Fn25723(m, l0, l1, 0, X, l4)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh == 0 {
		aZ = ad
		goto m
	}
a:
	m.StepsLeft = b
	return
bb:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aZ = 0
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cP&-4 | 2
	goto bd
be:
	ll = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ll <= 0 {
		goto bC
	}
bD:
	goto bf
bC:
	if l0 == 0 {
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi == l0 {
		goto I
	}
	if bi == 0 {
		goto H
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if lm == bi {
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	aO = 0
	goto n
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM <= 0 {
		goto bE
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ap == aM {
		goto bF
	}
	fH = l0 + 48
	lo = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	lp = Fn25722(m, fH, l0+24, lo, aM)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aO = 0
	goto n
bF:
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = ln
	goto n
bG:
	aN = *(*int32)(unsafe.Add(a, uint32(fH)))
	if ap <= 0 {
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if base.B2i32(ap == 0)|base.B2i32(aN == fI) != 0 {
		goto J
	}
	base.MemoryCopy(m, aN, fI, ap)
J:
	fJ = aM - ap
	if fJ != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aM
	aO = aN
	goto n
bH:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	base.MemoryFill(m, ap+aN, lr, fJ)
	goto bI
bg:
	base.MemoryCopy(m, Y, aO, aP)
	goto bh
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bz
	goto c
bi:
	bz = 1
	goto o
bj:
	if bj == 0 {
		bz = cS
		goto o
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if lx != bj {
		bz = cS
		goto o
	}
	goto bk
bl:
	bk = af
	T = cR
	bl = e
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 0 <= bm {
		goto bK
	}
	cY = bl
	cZ = aq + bm&2147483647 + (T ^ -1)
	fX = T
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	fY = 1
	fZ = cY + 4
	f0 = fX + fY
	if f0 < aq {
		cY = fZ
		cZ = cZ - fY
		fX = f0
		goto bL
	}
	f1 = T + 1
	if f1 < aq {
		goto bM
	}
	f2 = f1
bN:
	c0 = fZ
	c1 = f2
K:
	f3 = bk + 12
	if uint32(f3) < uint32(af+fK*12) {
		bk = f3
		T = c1
		bl = c0
		goto bJ
	}
	goto bm
bK:
	fL = T + 1
	if fL < aq {
		goto bO
	}
	ar = fL
bP:
	cT = (ar - T) & 7
	if cT == 0 {
		goto bQ
	}
	cU = bl
	cV = bm
	fM = cT
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	fN = cU + 4
	fO = 1
	fP = cV + fO
	fQ = fM - fO
	if fQ != 0 {
		cU = fN
		cV = fP
		fM = fQ
		goto bR
	}
	fR = T + cT
	cW = fN
	fS = fP
bS:
	if 4294967288 < uint32(T-ar) {
		c0 = cW
		c1 = ar
		goto K
	}
	O = cW
	P = fS
	fT = ar - fR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(O+28))) = P + 7
	*(*int32)(unsafe.Add(a, uint32(O+24))) = P + 6
	*(*int32)(unsafe.Add(a, uint32(O+20))) = P + 5
	fU = 4
	*(*int32)(unsafe.Add(a, uint32(O+16))) = P + fU
	*(*int32)(unsafe.Add(a, uint32(O+12))) = P + 3
	cX = 8
	*(*int32)(unsafe.Add(a, uint32(O+cX))) = P + 2
	*(*int32)(unsafe.Add(a, uint32(O+fU))) = P + 1
	fV = O + 32
	fW = fT - cX
	if fW != 0 {
		O = fV
		P = P + cX
		fT = fW
		goto bT
	}
	c0 = fV
	c1 = ar
	goto K
bO:
	ar = aq
	goto bP
bQ:
	fR = T
	cW = bl
	fS = bm
	goto bS
bM:
	f2 = aq
	goto bN
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aQ <= 0 {
		goto c
	}
	bn = 0
	if aQ != 1 {
		goto bU
	}
	ga = bn
	gb = bn
bV:
	gc = *(*int32)(unsafe.Add(a, uint32(af+gb*12)+8))
	gd = 0
	c4 = ga + base.B2i32(gc&5 != gd) + base.B2i32(gc&10 != gd)
bW:
	if c4 <= 0 {
		goto c
	}
	ge = e - 16
	gf = e - 4
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = c4
	aR = aQ
	c6 = lC
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = aR - 1
	gh = af + gg*12
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	if gi&10 != 0 {
		goto bY
	}
	bq = c5
	aS = c6
bZ:
	lD = base.B2i32(uint32(aR) < 2)
	if lD == 0 {
		goto b0
	}
	aT = 0
b1:
	as = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if base.B2i32(bq == 0)|base.B2i32(as <= aT) != 0 {
		bu = aS
		goto L
	}
	br = (as - aT) & 3
	if br == 0 {
		goto b2
	}
	gl = 2
	c7 = gf + as<<(uint(gl)%32)
	c8 = gf + aS<<(uint(gl)%32)
	gm = br
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = lF
	gn = 4
	gp = gm - 1
	if gp != 0 {
		c7 = c7 - gn
		c8 = c8 - gn
		gm = gp
		goto b3
	}
	c9 = as - br
	bs = aS - br
b4:
	if 4294967292 < uint32(aT-as) {
		bu = bs
		goto L
	}
	gq = 2
	at = ge + bs<<(uint(gq)%32)
	gr = c9
	gs = bs
	au = ge + c9<<(uint(gq)%32)
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 12
	lG = *(*int32)(unsafe.Add(a, uint32(au+gt)))
	*(*int32)(unsafe.Add(a, uint32(at+gt))) = lG
	gu = 8
	lH = *(*int32)(unsafe.Add(a, uint32(au+gu)))
	*(*int32)(unsafe.Add(a, uint32(at+gu))) = lH
	bt = 4
	lI = *(*int32)(unsafe.Add(a, uint32(au+bt)))
	*(*int32)(unsafe.Add(a, uint32(at+bt))) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = lJ
	gv = 16
	gw = gs - bt
	gx = gr - bt
	if aT < gx {
		at = at - gv
		gr = gx
		gs = gw
		au = au - gv
		goto b5
	}
	bu = gw
L:
	if gi&5 != 0 {
		goto b6
	}
	da = bq
	gA = bu
b7:
	if uint32(aR) < 2 {
		goto c
	}
	if 0 < da {
		c5 = da
		aR = gg
		c6 = gA
		goto bX
	}
	goto c
bU:
	f4 = bn
	bo = af + 20
	f5 = bn
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo-12)))
	f7 = 5
	bp = 0
	f8 = 10
	f9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = f4 + base.B2i32(f6&f7 != bp) + base.B2i32(f6&f8 != bp) + base.B2i32(f9&f7 != bp) + base.B2i32(f9&f8 != bp)
	c3 = f5 + 2
	if aQ&2147483646 != c3 {
		f4 = c2
		bo = bo + 24
		f5 = c3
		goto b8
	}
	if aQ&1 == 0 {
		c4 = c2
		goto bW
	}
	ga = c2
	gb = c3
	goto bV
bY:
	gj = 1
	gk = c6 - gj
	*(*int32)(unsafe.Add(a, uint32(e+gk<<2))) = -1
	bq = c5 - gj
	aS = gk
	goto bZ
b0:
	lE = *(*int32)(unsafe.Add(a, uint32(af+aR*12-20)))
	aT = lE
	goto b1
b2:
	c9 = as
	bs = aS
	goto b4
b6:
	gy = 1
	gz = bu - gy
	*(*int32)(unsafe.Add(a, uint32(e+gz<<2))) = -1
	da = bq - gy
	gA = gz
	goto b7
bp:
	if Z == aa {
		ay = av
		goto h
	}
	goto bq
br:
	if av <= aa {
		goto b9
	}
	bv = dd & 3
	if bv == 0 {
		goto ca
	}
	gD = 2
	de = e + aa<<(uint(gD)%32)
	df = e + Z<<(uint(gD)%32)
	gE = bv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = lL
	gF = 4
	gG = gE - 1
	if gG != 0 {
		de = de + gF
		df = df + gF
		gE = gG
		goto cb
	}
	bw = Z + bv
	dg = aa + bv
cc:
	if 4294967292 < uint32(aa-av) {
		ay = bw
		goto h
	}
	gH = 2
	gI = bw
	aw = e + bw<<(uint(gH)%32)
	ax = e + dg<<(uint(gH)%32)
	gJ = av - dg
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = lM
	bx = 4
	lN = *(*int32)(unsafe.Add(a, uint32(ax+bx)))
	*(*int32)(unsafe.Add(a, uint32(aw+bx))) = lN
	gK = 8
	lO = *(*int32)(unsafe.Add(a, uint32(ax+gK)))
	*(*int32)(unsafe.Add(a, uint32(aw+gK))) = lO
	gL = 12
	lP = *(*int32)(unsafe.Add(a, uint32(ax+gL)))
	*(*int32)(unsafe.Add(a, uint32(aw+gL))) = lP
	gM = 16
	gN = gI + bx
	gO = gJ - bx
	if gO != 0 {
		gI = gN
		aw = aw + gM
		ax = ax + gM
		gJ = gO
		goto cd
	}
	ay = gN
	goto h
b9:
	ay = Z
	goto h
ca:
	bw = Z
	dg = aa
	goto cc
bs:
	ay = Z
	goto h
bu:
	dj = dh + (gQ - 1)
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cP
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(gV)
	m.StepsLeft = b - 1
	Fn25723(m, l0, cQ, lu, base.B2i32(fG == gV), l4)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(lS)
	m.StepsLeft = b - 1
	Fn25716(m, l0)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lV {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aV <= 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dk = 0
	gW = ad
	dl = ad
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = bA + dl*12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	gZ = gY - gW
	if 2 <= gZ {
		goto cf
	}
	az = dk
cg:
	g7 = dl + 1
	if g7 != aV {
		dk = az
		gW = gY
		dl = g7
		goto ce
	}
	if az == 0 {
		goto ch
	}
	g8 = l0 + 60
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	m.StepsLeft = b - 1
	l5 = Fn25722(m, g8, l0+36, lZ, (az+aV)*12)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 == 0 {
		goto u
	}
	if aV == 1 {
		goto ci
	}
cj:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ha
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l8 + az
	hb = az
	aW = ha
ck:
	aX = hb
	bB = aV
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB - 1
	if bC == 0 {
		goto cm
	}
	hc = 12
	ma = *(*int32)(unsafe.Add(a, uint32(aW+bC*hc)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(aW+bB*hc-20)))
	dr = ma - mb
cn:
	r = aW + bC*12
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	bD = aA & 2147483647
	hd = int32(uint32(aA) >> 31)
	if dr <= 1 {
		goto co
	}
	hf = bD + dr - 1
	me = base.B2i32(0 <= aA)
	if 0 <= aA {
		goto cp
	}
	ds = hf
cq:
	if 0 <= aA {
		goto cr
	}
	bE = bD
cs:
	hg = bE << 2
	if 0 <= aA {
		goto ct
	}
	dt = 1
cu:
	hh = dt << 2
	bF = aX
	bG = e
	du = bE
	bH = bE
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = du + dt
	bI = *(*int32)(unsafe.Add(a, uint32(bG+hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(bG+(hg+hh))))
	hj = bI - hi
	hk = hj >> 31
	if hj^hk-hk == 1 {
		goto cw
	}
cx:
	hl = *(*int32)(unsafe.Add(a, uint32(e+bH<<2)))
	if hl < bI {
		goto cy
	}
	dw = bI
cz:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(Y+dw))))
	dx = r + bF*12
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = hm
	mi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hn = mi & 10
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = hn
	ho = du - bH
	hp = 31
	hq = ho >> (uint(hp) % 32)
	hr = -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = hm + (ho ^ hq - hq ^ hr)
	*(*int32)(unsafe.Add(a, uint32(dx))) = (hd^mh)<<(uint(hp)%32) | dw
	mj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = mj & (hn ^ hr)
	aY = bF - 1
	dy = dv
cA:
	if dv != ds {
		bF = aY
		bG = bG + hh
		du = dv
		bH = dy
		goto cv
	}
	if aY != 0 {
		goto cB
	}
cC:
	ht = 2
	hu = *(*int32)(unsafe.Add(a, uint32(e+dy<<(uint(ht)%32))))
	hv = *(*int32)(unsafe.Add(a, uint32(e+ds<<(uint(ht)%32))))
	if hu < hv {
		goto cD
	}
	hw = hv
cE:
	dz = aY
	dA = hw
cF:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(dA+Y))))
	*(*int32)(unsafe.Add(a, uint32(r+dz*12))) = (hd^ml)<<31 | dA
	if 1 < bB {
		aX = dz
		bB = bC
		goto cl
	}
u:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mn = mm ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(mn)
	goto bx
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	g1 = g0 << 2
	g2 = g0 & 2147483647
	lW = *(*int32)(unsafe.Add(a, uint32(g1+e)))
	g3 = g2 + 1
	dm = dk
	dn = lW
	do = e + 4 + g1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	g4 = dp - dn
	g5 = g4 >> 31
	if g4^g5-g5 == 1 {
		goto cH
	}
cI:
	dq = dm + 1
cJ:
	g6 = g3 + 1
	if g6 < gZ+g2 {
		g3 = g6
		dm = dq
		dn = dp
		do = do + 4
		goto cG
	}
	az = dq
	goto cg
cH:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dp+Y))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dn+Y))))
	if lX == lY {
		dq = dm
		goto cJ
	}
	goto cI
ch:
	hb = 0
	aW = bA
	goto ck
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = l7
	qh = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(g9))) = qh
	goto cj
cm:
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dr = l9
	goto cn
co:
	if aX != 0 {
		goto cK
	}
cL:
	md = *(*int32)(unsafe.Add(a, uint32(e+bD<<2)))
	dz = aX
	dA = md
	goto cF
cK:
	he = r + aX*12
	mc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = mc
	qi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(he))) = qi
	goto cL
cp:
	ds = bD
	goto cq
cr:
	bE = hf
	goto cs
ct:
	dt = -1
	goto cu
cw:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(bI+Y))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(Y+hi))))
	if mf == mg {
		aY = bF
		dy = bH
		goto cA
	}
	goto cx
cy:
	dw = hl
	goto cz
cB:
	hs = r + aY*12
	mk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = mk
	qj = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(hs))) = qj
	goto cC
cD:
	hw = hu
	goto cE
by:
	dB = aP
	goto bz
bA:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, mo, Y, dB)
	goto bB
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
cM:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	goto d
as:
	if 254 <= uint32(X) {
		goto cN
	}
cO:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bJ
	ms = *(*int32)(unsafe.Add(a, uint32(dD<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ms
	goto M
cN:
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(mr)
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(dD)
	goto cO
at:
	hA = hz
	goto au
av:
	if hB == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dF = Fn21883(m, n)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dF
	if dF != 0 {
		hC = dF
		goto ax
	}
	goto k
ay:
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dH = base.B2i32(uint32(mz-5) < 2)
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = ag
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dJ <= 0 {
		aC = ag
		a4 = dI
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bL = ad
	dK = 10
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = 1
	a1 = bL + hH
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(hG+bL<<(uint(hH)%32)))))
	if a2&64512 != 55296 {
		q = a2
		a3 = a1
		goto v
	}
	if a1 == dJ {
		q = a2
		a3 = a1
		goto v
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hG+a1<<1))))
	if hI&64512 != 56320 {
		q = a2
		a3 = a1
		goto v
	}
	q = a2<<10 + hI - 56613888
	a3 = bL + 2
v:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if hJ != 0 {
		goto cQ
	}
cR:
	if uint32(q) <= 55295 {
		goto cS
	}
	if uint32(q) <= 65535 {
		goto cT
	}
	if 1114111 < uint32(q) {
		bM = 3796
		goto w
	}
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[40]))))
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+mE<<1)+uint32(_consts[41]))))
	bM = q&31 + mF<<2
w:
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[41]))))
	dL = mG & 31
cU:
	if 22 < dL {
		goto cV
	}
	bN = dL
cW:
	if dK&255 == 10 {
		goto cX
	}
	if bN&255 == 7 {
		goto cY
	}
	hN = dK
cZ:
	bO = hN
N:
	if a3 < dJ {
		bL = a3
		dK = bO
		goto cP
	}
	switch bO & 255 {
	case 0:
		goto c0
	default:
	case 10:
		aC = ag
		a4 = dI
		goto l
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = 1
	aC = ag
	a4 = 0
	goto l
cQ:
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, mA, q)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if hK != 23 {
		dL = hK
		goto cU
	}
	goto cR
cS:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[41]))))
	bM = q&31 + mC<<2
	goto w
cT:
	if uint32(q) < 56320 {
		goto c1
	}
	hL = 0
c2:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+hL)+uint32(_consts[41]))))
	bM = q&31 + mD<<2
	goto w
c1:
	hL = 640
	goto c2
cV:
	bN = 10
	goto cW
cX:
	hM = bN & 255
	if base.B2i32(13 < uint32(hM))|base.B2i32(int32(1)<<(uint(hM)%32)&8195 == 0) != 0 {
		bO = 10
		goto N
	}
	bO = bN
	goto N
cY:
	hN = 10
	goto cZ
c0:
	hO = 0
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(mH)+4)) = hO
	aC = ag
	a4 = hO
	goto l
aD:
	hP = 0
	aD = hP
	bV = aC
	bW = hP
	bX = -1
	goto t
aF:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	hW = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, mJ, h)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hW != 23 {
		dN = hW
		goto aJ
	}
	goto aG
aH:
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[41]))))
	bR = h&31 + mL<<2
	goto s
aI:
	if uint32(h) < 56320 {
		goto c3
	}
	hX = 0
c4:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+hX)+uint32(_consts[41]))))
	bR = h&31 + mM<<2
	goto s
c3:
	hX = 640
	goto c4
aK:
	dP = 10
	goto aL
aM:
	mQ = 18
	*(*uint8)(unsafe.Add(a, uint32(H+a0-2))) = uint8(mQ)
	j = hZ | 262144
	goto aN
C:
	aj = bQ + 1
	goto B
aO:
	dQ = 0
	switch G - 1 {
	case 0:
		goto c5
	case 1:
	default:
		u = j
		v = dQ
		s = g
		J = G
		w = I
		goto e
	}
	if g < 126 {
		goto c6
	}
	h1 = j
c7:
	u = h1
	v = dQ
	s = g
	J = 3
	w = I
	goto e
c5:
	h0 = 0
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(mR+mS<<3-4))) = h0
	u = j
	v = dQ
	s = g
	J = h0
	w = I
	goto e
c6:
	h1 = j | 1048576
	goto c7
aP:
	h3 = h2
	goto aQ
aR:
	switch G - 1 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
		bS = j
		bT = G
	}
x:
	if ai == 13 {
		goto da
	}
	h5 = I
db:
	u = bS
	v = 1
	s = g
	J = bT
	w = h5
	goto e
c9:
	h4 = 3
	if 125 < g {
		bS = j
		bT = h4
		goto x
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ae+512+g<<2)))
	mW = 21
	*(*uint8)(unsafe.Add(a, uint32(a0+mV))) = uint8(mW)
	bS = j | 2097152
	bT = h4
	goto x
c8:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(mT+mU<<3-4))) = 1
	bS = j
	bT = 0
	goto x
da:
	h5 = dO
	goto db
y:
	u = d0
	v = ah
	s = d1
	J = d2
	w = I
	goto e
aS:
	h6 = g + 1
	if g <= 124 {
		goto dc
	}
dd:
	if ai == 19 {
		goto de
	}
	h8 = 3
df:
	d0 = j
	d1 = h6
	d2 = h8
	goto y
dc:
	h7 = h6 << 2
	*(*int32)(unsafe.Add(a, uint32(ae+h7))) = G
	*(*int32)(unsafe.Add(a, uint32(ae+512+h7))) = dO
	goto dd
de:
	mX = 20
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(mX)
	h8 = 2
	goto df
aT:
	if h9 != 15 {
		u = j
		v = ah
		s = g
		J = G
		w = I
		goto e
	}
	if g < 126 {
		goto dg
	}
	ia = j
dh:
	if G == 2 {
		goto di
	}
	dR = j
dj:
	if g < 0 {
		d0 = dR
		d1 = g
		d2 = G
		goto y
	}
	if g <= 125 {
		goto dk
	}
	ib = G
dl:
	d0 = dR
	d1 = g - 1
	d2 = ib
	goto y
dg:
	ia = j | 1048576
	goto dh
di:
	dR = ia
	goto dj
dk:
	mY = *(*int32)(unsafe.Add(a, uint32(ae+g<<2)))
	ib = mY
	goto dl
D:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ig = ie + dS<<3
	*(*int32)(unsafe.Add(a, uint32(ig-8))) = H
	if base.B2i32(ah&255 == 1)&dH != 0 {
		goto dm
	}
dn:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if m0&4 != 0 {
		goto do
	}
dp:
	if id == 0 {
		u = j
		v = ah
		s = g
		J = G
		w = I
		goto e
	}
	ih = dS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ih
	if ie == hQ {
		goto dq
	}
	bU = ih << 4
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dX == 0 {
		goto dr
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bU <= m5 {
		ik = dX
		goto ds
	}
	m.StepsLeft = b - 1
	dZ = Fn21884(m, dX, bU)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if dZ == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dZ
	ij = dZ
dt:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
	ik = ij
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ik
O:
	if 254 <= uint32(aB&255) {
		goto du
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	*(*int32)(unsafe.Add(a, uint32(m9+na<<3-4))) = nb
	u = j
	v = ah
	s = -1
	J = 0
	w = I
	goto e
dm:
	*(*int32)(unsafe.Add(a, uint32(ig-4))) = 1
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	goto dp
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
dq:
	if dS < 10 {
		goto O
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dT == 0 {
		goto dv
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 159 < m2 {
		dW = dT
		goto dw
	}
	m.StepsLeft = b - 1
	dV = Fn21884(m, dT, 160)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if dV == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dV
	ii = dV
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 160
	dW = ii
dw:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dW
	base.MemoryCopy(m, dW, hQ, int32(80))
	goto O
dv:
	m.StepsLeft = b - 1
	dU = Fn21883(m, 160)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dU
	if dU != 0 {
		ii = dU
		goto dx
	}
	goto p
dr:
	m.StepsLeft = b - 1
	dY = Fn21883(m, bU)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dY
	if dY != 0 {
		ij = dY
		goto dt
	}
	goto p
du:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(m7+m8<<3-4))) = ag
	u = j
	v = ag
	s = -1
	J = 1
	w = I
	goto e
aU:
	il = 2
	goto aV
aW:
	d3 = im
	goto aX
aZ:
	aD = u | 1048576
	bV = v
	bW = aj
	bX = w
	goto t
a0:
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab <= ne {
		goto E
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = nf - 1
	goto E
a1:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ni+nj<<3-4))) = 1
	goto a2
a3:
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(nl)
	goto a4
a5:
	it = is
	iu = aD
	aE = ir + 28
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aE)))
	bZ = 1
	b0 = 2
	nn = *(*int32)(unsafe.Add(a, uint32(nm&bZ<<(uint(b0)%32))+uint32(_consts[42])))
	no = *(*int32)(unsafe.Add(a, uint32(aE-8)))
	np = *(*int32)(unsafe.Add(a, uint32(no&bZ<<(uint(b0)%32))+uint32(_consts[42])))
	nq = *(*int32)(unsafe.Add(a, uint32(aE-16)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq&bZ<<(uint(b0)%32))+uint32(_consts[42])))
	ns = *(*int32)(unsafe.Add(a, uint32(aE-24)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns&bZ<<(uint(b0)%32))+uint32(_consts[42])))
	d5 = nn | (np | (nr | (nt | iu)))
	d6 = it + 4
	if bY&2147483644 != d6 {
		it = d6
		iu = d5
		aE = aE + 32
		goto dy
	}
	if iq == 0 {
		b1 = d5
		goto F
	}
	iv = d6
	iw = d5
	goto a6
dz:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if j9 <= 5 {
		goto dA
	}
	ka = l0 - -64
	kb = j9 << 4
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o8 < kb {
		goto dB
	}
dC:
	pb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = pb
dD:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = kc
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = N
	switch N {
	case 0:
		goto dE
	case 1:
		goto dF
	default:
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch pc {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	default:
	case 4:
		goto dJ
	case 5:
		goto dK
	case 6:
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = nA
	U = 0
	nB = m.G0
	c = nB - 2800
	m.G0 = c
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if nC != 0 {
		goto dM
	}
dN:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	b5 = nE
dO:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = aF
	nH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(a7&2154498 == aF)&(base.B2i32(a7&32 == aF)|base.B2i32(a7&6103000 == aF))|base.B2i32(aF < nH) != 0 {
		N = aF
		goto f
	}
	if a7&26220581 == 0 {
		goto dP
	}
	iG = 2
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if iG <= nI {
		goto dQ
	}
	if a7&7985152 == 0 {
		goto dR
	}
	L = c + 268
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(L)+500)) = ce
	*(*int32)(unsafe.Add(a, uint32(L)+492)) = ce
	*(*int32)(unsafe.Add(a, uint32(L))) = l0
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if i9 != 0 {
		goto dS
	}
dT:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jd = n8
dU:
	*(*uint8)(unsafe.Add(a, uint32(L)+504)) = uint8(jd)
	if i9 != 0 {
		goto dV
	}
dW:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jh = oc
dX:
	*(*int32)(unsafe.Add(a, uint32(L)+496)) = 0
	ez = jh & 1
	*(*int32)(unsafe.Add(a, uint32(L)+508)) = ez
	*(*uint8)(unsafe.Add(a, uint32(L)+505)) = uint8(ez)
	*(*uint8)(unsafe.Add(a, uint32(L)+506)) = uint8(ez)
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ji != 0 {
		goto dY
	}
	jj = c + 272
	jk = 20
dZ:
	*(*int32)(unsafe.Add(a, uint32(L)+488)) = jk
	*(*int32)(unsafe.Add(a, uint32(L)+484)) = jj
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	oh = base.B2i32(jl == 1) | base.B2i32(jl == 6)
	*(*uint8)(unsafe.Add(a, uint32(L)+2528)) = uint8(oh)
	oi = b5 & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(oi)
	if b6 <= 0 {
		an = U
		goto P
	}
	cj = c + 764
	jm = 0
	d = b5
	k = jm
	f = b5
	i = U
	o = U
	S = U
	x = U
	l = jm
	t = U
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = k + iF
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	switch ba - 7 {
	case 0:
		goto d1
	default:
	case 4, 5, 7, 8:
		goto d2
	case 9:
		goto d3
	case 11:
		goto d4
	case 13, 14:
		goto d5
	case 15:
		goto d6
	}
	jX = 127
	jY = d & jX
	jZ = f & jX
	if jY != jZ {
		goto d7
	}
	j2 = S
d8:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(d)
	m.StepsLeft = b - 1
	o1 = Fn25727(m, c+268, k)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if o1 == 0 {
		goto d9
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	j3 = int32(int64(int32(1)<<(uint(o3)%32)) | int64(j2))
	j4 = t
ea:
	y = d
	z = d
	A = i
	B = o
	p = j3
	C = x
	D = l
	E = j4
b:
	j5 = k + 1
	if j5 != b6 {
		d = y
		k = j5
		f = z
		i = A
		o = B
		S = p
		x = C
		l = D
		t = E
		goto d0
	}
	if p&8380376 == 0 {
		an = p
		goto P
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4&1<<2)+uint32(_consts[42])))
	an = o5 | p
P:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	j6 = 0
	j7 = an | int32(uint32(an&128)>>7)&base.B2i32(o6 != j6)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = j7
	if an&2154498 == j6 {
		goto eb
	}
ec:
	if j7&26220581 != 0 {
		goto ed
	}
	j8 = 1
ee:
	N = j8
f:
	m.G0 = c + 2800
	o7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o7 <= 0 {
		goto dz
	}
	goto d
ef:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b3 <= 0 {
		b4 = U
		goto Q
	}
	d9 = U
	ea = d8
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 0 < nF {
		b4 = d9
		goto Q
	}
	iC = d9 + 1
	if b3 != iC {
		d9 = iC
		ea = ea + 8
		goto eg
	}
	b4 = b3
Q:
	iD = b3 - 1
	if b4 < iD {
		goto eh
	}
	iE = iD
ei:
	nG = *(*int32)(unsafe.Add(a, uint32(d8+iE<<3)+4))
	b5 = nG
	goto dO
dM:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if nD <= 0 {
		goto ef
	}
	goto dN
eh:
	iE = b4
	goto ei
dP:
	N = 1
	goto f
dQ:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if iH <= 0 {
		N = iG
		goto f
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ec = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 0 < ec {
		goto ej
	}
	ed = iH
ek:
	ee = 2
	if ed < ee {
		N = ee
		goto f
	}
	iJ = 1
	ef = 12
	iK = ed
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	eg = nL + ef
	iL = *(*int32)(unsafe.Add(a, uint32(eg-4)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg-12)))
	if eh < iL {
		goto em
	}
	ei = iK
en:
	iN = iJ + 1
	if iN < ei {
		iJ = iN
		ef = ef + 8
		iK = ei
		goto el
	}
	N = ee
	goto f
ej:
	if ec != 0 {
		goto eo
	}
ep:
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ed = nK
	goto ek
eo:
	nJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	base.MemoryFill(m, R, nJ, ec)
	goto ep
em:
	iM = iL - eh
	if iM != 0 {
		goto eq
	}
er:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ei = nN
	goto en
eq:
	nM = *(*int32)(unsafe.Add(a, uint32(eg)))
	base.MemoryFill(m, eh+R, nM, iM)
	goto er
dR:
	K = c + 268
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+500)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+492)) = b7
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if iO != 0 {
		goto es
	}
et:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	iS = nP
eu:
	*(*uint8)(unsafe.Add(a, uint32(K)+504)) = uint8(iS)
	if iO != 0 {
		goto ev
	}
ew:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	iW = nT
ex:
	*(*int32)(unsafe.Add(a, uint32(K)+496)) = 0
	ep = iW & 1
	*(*int32)(unsafe.Add(a, uint32(K)+508)) = ep
	*(*uint8)(unsafe.Add(a, uint32(K)+505)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(K)+506)) = uint8(ep)
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if iX != 0 {
		goto ey
	}
	iY = c + 272
	iZ = 20
ez:
	*(*int32)(unsafe.Add(a, uint32(K)+488)) = iZ
	*(*int32)(unsafe.Add(a, uint32(K)+484)) = iY
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nY = base.B2i32(i0 == 1) | base.B2i32(i0 == 6)
	*(*uint8)(unsafe.Add(a, uint32(K)+2528)) = uint8(nY)
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < i1 {
		goto eA
	}
eB:
	N = 2
	goto f
eC:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b8 <= 0 {
		b9 = b7
		goto R
	}
	ek = b7
	el = ej
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 0 < nQ {
		b9 = ek
		goto R
	}
	iP = ek + 1
	if b8 != iP {
		ek = iP
		el = el + 8
		goto eD
	}
	b9 = b8
R:
	iQ = b8 - 1
	if b9 < iQ {
		goto eE
	}
	iR = iQ
eF:
	nR = *(*int32)(unsafe.Add(a, uint32(ej+iR<<3)+4))
	iS = nR
	goto eu
es:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nO = *(*int32)(unsafe.Add(a, uint32(ej)))
	if nO <= 0 {
		goto eC
	}
	goto et
eE:
	iR = b9
	goto eF
eG:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ca <= 0 {
		goto eH
	}
	en = 0
	eo = em
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 0 < nU {
		cb = en
		goto S
	}
	iT = en + 1
	if ca != iT {
		en = iT
		eo = eo + 8
		goto eI
	}
	cb = ca
S:
	iU = ca - 1
	if cb < iU {
		goto eJ
	}
	iV = iU
eK:
	nV = *(*int32)(unsafe.Add(a, uint32(em+iV<<3)+4))
	iW = nV
	goto ex
ev:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nS = *(*int32)(unsafe.Add(a, uint32(em)))
	if nS <= 0 {
		goto eG
	}
	goto ew
eH:
	cb = 0
	goto S
eJ:
	iV = cb
	goto eK
ey:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	nX = base.I32_div_u_s(nW, int32(24))
	iY = iX
	iZ = nX
	goto ez
eA:
	i2 = i1
	a8 = U
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if a8 != 0 {
		goto eM
	}
	cc = 0
eN:
	i4 = i3 + a8<<3
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if cc < i5 {
		goto eO
	}
	es = i2
eP:
	i8 = a8 + 1
	if i8 < es {
		i2 = es
		a8 = i8
		goto eL
	}
	goto eB
eM:
	nZ = *(*int32)(unsafe.Add(a, uint32(i3+a8<<3-8)))
	cc = nZ
	goto eN
eO:
	eq = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	i6 = 1
	er = eq & i6
	cd = eb + cc<<(uint(i6)%32)
	aG = cc
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+R))) = uint8(eq)
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+iF))))
	switch n0 - 7 {
	case 0:
		goto eR
	default:
	case 11:
		goto i
	}
	m.StepsLeft = b - 1
	n4 = Fn25727(m, c+268, aG)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if n4 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	N = 0
	goto f
eS:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	es = n6
	goto eP
i:
	i7 = aG + 1
	if i5 != i7 {
		cd = cd + 2
		aG = i7
		goto eQ
	}
	goto eS
eR:
	if b6 <= aG+1 {
		goto i
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if n1 == 13 {
		goto eT
	}
eU:
	*(*uint8)(unsafe.Add(a, uint32(c)+774)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(c)+772)) = uint8(eq)
	n3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+770)) = uint16(n3)
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = er
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(er)
	goto i
eT:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(cd+2))))
	if n2 == 10 {
		goto i
	}
	goto eU
eV:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cf <= 0 {
		cg = ce
		goto T
	}
	eu = ce
	ev = et
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 0 < n9 {
		cg = eu
		goto T
	}
	ja = eu + 1
	if cf != ja {
		eu = ja
		ev = ev + 8
		goto eW
	}
	cg = cf
T:
	jb = cf - 1
	if cg < jb {
		goto eX
	}
	jc = jb
eY:
	oa = *(*int32)(unsafe.Add(a, uint32(et+jc<<3)+4))
	jd = oa
	goto dU
dS:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	n7 = *(*int32)(unsafe.Add(a, uint32(et)))
	if n7 <= 0 {
		goto eV
	}
	goto dT
eX:
	jc = cg
	goto eY
eZ:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ch <= 0 {
		goto e0
	}
	ex = 0
	ey = ew
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 0 < od {
		ci = ex
		goto U
	}
	je = ex + 1
	if ch != je {
		ex = je
		ey = ey + 8
		goto e1
	}
	ci = ch
U:
	jf = ch - 1
	if ci < jf {
		goto e2
	}
	jg = jf
e3:
	oe = *(*int32)(unsafe.Add(a, uint32(ew+jg<<3)+4))
	jh = oe
	goto dX
dV:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ob = *(*int32)(unsafe.Add(a, uint32(ew)))
	if ob <= 0 {
		goto eZ
	}
	goto dW
e0:
	ci = 0
	goto U
e2:
	jg = ci
	goto e3
dY:
	of = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	og = base.I32_div_u_s(of, int32(24))
	jj = ji
	jk = og
	goto dZ
d4:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	y = d
	z = f
	A = i
	B = o
	p = S | 262144
	C = x
	D = l
	E = t
	goto b
d1:
	eM = S | 128
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if oI != 0 {
		goto e4
	}
e5:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jT = oK
e6:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(jT)
	cs = k + 1
	if b6 <= cs {
		goto e7
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(eb+k<<1))))
	if oN != 13 {
		goto V
	}
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(eb+cs<<1))))
	if oO != 10 {
		goto V
	}
	y = d
	z = f
	A = i
	B = o
	p = eM
	C = x
	D = l
	E = t
	goto b
d6:
	if (d^f)&127 != 0 {
		goto e8
	}
	cn = S
e9:
	if t != 0 {
		goto fa
	}
	if o != 0 {
		goto fb
	}
	oF = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(oF)
	jO = 0
	eH = i
	eI = jO
	eJ = cn
	eK = x
	co = l
	eL = jO
W:
	jP = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+co<<(uint(jP)%32)))))
	oG = cp & 127
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(cp&jP<<2)+uint32(_consts[42])))
	y = cp
	z = cp
	A = eH
	B = eI
	p = eJ | oH | 1024
	C = eK
	D = co
	E = eL
	goto b
d5:
	jy = 127
	cm = d & jy
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(cm)
	om = *(*int32)(unsafe.Add(a, uint32(d&1<<2)+uint32(_consts[42])))
	jz = S | om
	jA = f & jy
	if jA == cm {
		goto fc
	}
	on = *(*int32)(unsafe.Add(a, uint32(c)+268))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+72))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+i))))
	if int32(1)<<(uint(op)%32)&7864320 == 0 {
		goto fd
	}
fe:
	eC = jz | -2147482624
ff:
	jC = 1
	if ba == 20 {
		goto fg
	}
	aH = cm + jC | jC
fh:
	if x|(base.B2i32(125 < uint32(aH))|t) == 0 {
		goto fi
	}
	ov = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ov)
	j3 = eC
	j4 = t + 1
	goto ea
X:
	y = ju
	z = f
	A = k
	B = o
	p = jv
	C = 0
	D = jw
	E = jx
	goto b
d3:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	bb = S | 262144
	if t != 0 {
		y = d
		z = f
		A = i
		B = o
		p = bb
		C = x
		D = l
		E = t
		goto b
	}
	if x != 0 {
		goto fj
	}
	cl = 0
	if l == cl {
		goto fk
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<1))))
	if 255 < uint32(ok) {
		goto fl
	}
	js = 1
	jt = l - js
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(c+jt<<(uint(js)%32)))))
	ju = ol
	jv = bb
	jw = jt
	jx = cl
	goto X
d2:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	jn = S | 262144
	jo = 1
	if uint32(ba) <= 12 {
		goto fm
	}
	ck = d&127 + jo | jo
fn:
	if x|(base.B2i32(125 < uint32(ck))|t) == 0 {
		goto fo
	}
	y = d
	z = f
	A = i
	B = o
	p = jn
	C = x + base.B2i32(t == 0)
	D = l
	E = t
	goto b
fm:
	ck = (d + 2) & 126
	goto fn
fo:
	switch ba - 12 {
	case 0, 3:
		goto fp
	default:
		eA = ck
	}
fq:
	jp = 1
	jq = l + jp
	oj = eA & 255
	*(*uint16)(unsafe.Add(a, uint32(c+jq<<(uint(jp)%32)))) = uint16(oj)
	ju = eA
	jv = jn
	jw = jq
	jx = 0
	goto X
fp:
	eA = ck | -128
	goto fq
fj:
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = x - 1
	D = l
	E = 0
	goto b
fk:
	jr = 0
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = jr
	D = jr
	E = cl
	goto b
fl:
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = 0
	D = l
	E = cl
	goto b
fc:
	eC = jz | 1024
	goto ff
fd:
	oq = *(*int32)(unsafe.Add(a, uint32(c)+760))
	ak = cj + oq<<4
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	or = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(or)
	if uint32(jA) < uint32(cm) {
		goto fr
	}
	jB = f
fs:
	eB = jB & 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+10)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eB
	*(*uint8)(unsafe.Add(a, uint32(ak)+9)) = uint8(eB)
	goto fe
fr:
	jB = d
	goto fs
fg:
	aH = (d + 2) & 126
	goto fh
fi:
	jD = o + 1
	os = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if os <= o {
		goto ft
	}
fu:
	bc = 1
	jE = *(*int32)(unsafe.Add(a, uint32(c)+760))
	V = cj + jE<<4
	ot = 10
	*(*uint8)(unsafe.Add(a, uint32(V)+10)) = uint8(ot)
	eD = aH & bc
	*(*uint8)(unsafe.Add(a, uint32(V)+26)) = uint8(eD)
	*(*uint8)(unsafe.Add(a, uint32(V)+24)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = eD
	*(*uint8)(unsafe.Add(a, uint32(V)+25)) = uint8(eD)
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = eE
	jF = l + bc
	ou = aH | 256
	*(*uint16)(unsafe.Add(a, uint32(c+jF<<(uint(bc)%32)))) = uint16(ou)
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	*(*uint16)(unsafe.Add(a, uint32(V)+22)) = uint16(jG)
	*(*uint16)(unsafe.Add(a, uint32(V)+20)) = uint16(jG)
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = jE + bc
	y = aH
	z = d
	A = k
	B = jD
	p = int32(int64(bc<<(uint(ba)%32)) | int64(eC))
	C = eE
	D = jF
	E = eE
	goto b
ft:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = jD
	goto fu
e8:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+268))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox+i))))
	if int32(1)<<(uint(oy)%32)&7864320 == 0 {
		goto fv
	}
fw:
	cn = S | -2147483648
	goto e9
fv:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+760))
	al = cj + oz<<4
	*(*uint8)(unsafe.Add(a, uint32(al)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(oA)
	jH = 127
	if uint32(f&jH) < uint32(d&jH) {
		goto fx
	}
	jI = f
fy:
	eF = jI & 1
	*(*uint8)(unsafe.Add(a, uint32(al)+10)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = eF
	*(*uint8)(unsafe.Add(a, uint32(al)+9)) = uint8(eF)
	goto fw
fx:
	jI = d
	goto fy
fa:
	oB = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(oB)
	eH = i
	eI = o
	eJ = cn
	eK = x
	co = l
	eL = t - 1
	goto W
fb:
	eG = c + l<<1
	jJ = l
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = jJ - 1
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if uint32(oC) < 256 {
		eG = eG - 2
		jJ = jK
		goto fz
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c)+760))
	jL = 1
	jM = oD - jL
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = jM
	oE = 10
	*(*uint8)(unsafe.Add(a, uint32(jM<<4+c+774))) = uint8(oE)
	jN = 0
	eH = k
	eI = o - jL
	eJ = cn | 4194304
	eK = jN
	co = jK
	eL = jN
	goto W
fA:
	eO = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cq <= eO {
		cr = eO
		goto Y
	}
	eP = eN
	eQ = eO
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = *(*int32)(unsafe.Add(a, uint32(eP)))
	if k < oL {
		cr = eQ
		goto Y
	}
	jQ = eQ + 1
	if cq != jQ {
		eP = eP + 8
		eQ = jQ
		goto fB
	}
	cr = cq
Y:
	jR = cq - 1
	if cr < jR {
		goto fC
	}
	jS = jR
fD:
	oM = *(*int32)(unsafe.Add(a, uint32(eN+jS<<3)+4))
	jT = oM
	goto e6
e4:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	oJ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if oJ <= k {
		goto fA
	}
	goto e5
fC:
	jS = cr
	goto fD
e7:
	y = d
	z = f
	A = i
	B = o
	p = eM
	C = x
	D = l
	E = t
	goto b
V:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if oP != 0 {
		goto fE
	}
fF:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	aI = oR
fG:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+770)) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+772)) = uint8(aI)
	eV = aI & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+774)) = uint8(eV)
	oU = aI & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = eV
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(eV)
	y = aI
	z = aI
	A = i
	B = bd
	p = eM
	C = bd
	D = bd
	E = bd
	goto b
fH:
	eS = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ct <= eS {
		cu = eS
		goto Z
	}
	eT = eR
	eU = eS
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cs < oS {
		cu = eU
		goto Z
	}
	jU = eU + 1
	if ct != jU {
		eT = eT + 8
		eU = jU
		goto fI
	}
	cu = ct
Z:
	jV = ct - 1
	if cu < jV {
		goto fJ
	}
	jW = jV
fK:
	oT = *(*int32)(unsafe.Add(a, uint32(eR+jW<<3)+4))
	aI = oT
	goto fG
fE:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	oQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if oQ <= cs {
		goto fH
	}
	goto fF
fJ:
	jW = cu
	goto fK
d7:
	oV = *(*int32)(unsafe.Add(a, uint32(c)+268))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(oW+i))))
	if int32(1)<<(uint(oX)%32)&7864320 == 0 {
		goto fL
	}
fM:
	if 0 <= base.I32_extend8_s(d) {
		goto fN
	}
	j1 = 57611544
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(d&1<<2+j1)))
	j2 = S | o0 | -2147483648
	goto d8
fL:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+760))
	am = cj + oY<<4
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(am))) = i
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(oZ)
	if uint32(jZ) < uint32(jY) {
		goto fP
	}
	j0 = f
fQ:
	eW = j0 & 1
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eW
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(eW)
	goto fM
fP:
	j0 = d
	goto fQ
fN:
	j1 = 57611552
	goto fO
d9:
	N = -1
	goto f
eb:
	eX = 0
	if base.B2i32(an&32 == eX)|base.B2i32(an&6103000 == eX) != 0 {
		N = eX
		goto f
	}
	goto ec
ed:
	j8 = 2
	goto ee
dA:
	kc = l0 + 248
	goto dD
dB:
	m.StepsLeft = b - 1
	o9 = Fn25722(m, ka, l0+40, 1, kb)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == 0 {
		goto cM
	}
	goto dC
z:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	k4 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(p4 == k4)|base.B2i32(cL&1 == k4) != 0 {
		cN = cL
		goto A
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 1 < uint32(p5-5) {
		cN = cL
		goto A
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if k5 <= 0 {
		cN = cL
		goto A
	}
	cM = 0
	bg = k5
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	fz = p6 + cM<<3
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+4)))
	if p7 == 0 {
		aK = bg
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if cM != 0 {
		goto fS
	}
	fB = 0
fT:
	if fA <= fB {
		aK = bg
		goto q
	}
	fC = fA - 1
	bh = fC
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+b2))))
	if k6 == 0 {
		goto fV
	}
	if int32(1)<<(uint(k6)%32)&8194 != 0 {
		aK = bg
		goto q
	}
	if fB < bh {
		bh = bh - 1
		goto fU
	}
	aK = bg
q:
	k9 = cM + 1
	if k9 < aK {
		cM = k9
		bg = aK
		goto fR
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cN = qc
A:
	if cN&2 != 0 {
		goto fW
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	la = qf + qg
fX:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = lb
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = lb
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = la
	goto M
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto z
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto z
g:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 1 < eY {
		goto aa
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if pf < 0 {
		goto aa
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pg == 0 {
		goto fY
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ph = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ph <= 0 {
		goto fZ
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kf = pj
f0:
	kg = kf & 1
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pk = *(*int32)(unsafe.Add(a, uint32(kh)))
	if Q <= pk {
		goto f1
	}
	pm = *(*int32)(unsafe.Add(a, uint32(kh+eY<<3-4)))
	eZ = kg
	e0 = pm
ab:
	m.StepsLeft = b - 1
	Fn25724(m, l0, 0, Q, eZ, e0&1)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
f2:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if 0 < kP {
		goto f3
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if pQ&8248192 == 0 {
		goto j
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if kQ <= 0 {
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	ac = kQ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = 1
	fm = ac - kT
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(kR+fm))))
	kU = kT << (uint(pR) % 32)
	if kU&8248192 != 0 {
		goto f4
	}
	if ac < 2 {
		goto j
	}
	W = ac - 2
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(W+kR))))
	fs = int32(1) << (uint(pX) % 32)
	if fs&382976 != 0 {
		goto f6
	}
	cI = 0
	if base.B2i32(kS == cI)|base.B2i32(fs&128 == cI) == cI {
		fx = cI
		goto ad
	}
	if fs&384 == 0 {
		goto ae
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pZ != 0 {
		goto f7
	}
f8:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fx = p1
ad:
	*(*uint8)(unsafe.Add(a, uint32(W+fl))) = uint8(fx)
	k3 = 1
	if k3 < W+k3 {
		ac = W
		goto ac
	}
j:
	goto z
dG:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611416
	goto g
dL:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pe&1 != 0 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611528
	goto g
dK:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pd&1 != 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611496
	goto g
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611464
	goto g
dI:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611448
	goto g
dH:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611432
	goto g
ga:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611480
	goto g
f9:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 57611512
	goto g
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if po != 0 {
		goto gb
	}
gc:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kl = pq
gd:
	km = kl & 255
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if uint32(e4) < uint32(km) {
		goto ge
	}
	kn = e4
gf:
	ko = 1
	F = 0
	be = e4
	e5 = kn & ko
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= 0 {
		fa = e5
		goto af
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(F+b2-1))))
	if pt != 7 {
		fa = e5
		goto af
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pu != 0 {
		goto gh
	}
gi:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	ks = pw
gj:
	fa = ks & 1
af:
	fb = F + 1
	if Q <= fb {
		goto gk
	}
	aJ = fb
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+cv))))
	if kt != be&255 {
		goto gm
	}
gn:
	ku = aJ + 1
	if Q != ku {
		aJ = ku
		goto gl
	}
	fc = Q
	fd = Q - ko
gp:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pA != 0 {
		goto gq
	}
gr:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	cD = fd
	cE = fc
	bf = pC
	fh = 0
ag:
	kz = 127
	if uint32(be&kz) < uint32(bf&kz) {
		goto gs
	}
	kA = be
gt:
	kB = kA & 1
	if base.I32_extend8_s(be) < 0 {
		goto gu
	}
	m.StepsLeft = b - 1
	Fn25724(m, l0, F, cE, fa&255, kB)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
ah:
	if fh != 0 {
		F = cE
		be = bf
		e5 = kB
		goto gg
	}
	goto f2
fY:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	eZ = kd & 1
	e0 = kd
	goto ab
fZ:
	pi = *(*int32)(unsafe.Add(a, uint32(ke+eY<<3-4)))
	kf = pi
	goto f0
f1:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	eZ = kg
	e0 = pl
	goto ab
gv:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cw <= 0 {
		goto gw
	}
	e2 = 0
	e3 = e1
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 0 < pr {
		cx = e2
		goto ai
	}
	ki = e2 + 1
	if cw != ki {
		e2 = ki
		e3 = e3 + 8
		goto gx
	}
	cx = cw
ai:
	kj = cw - 1
	if cx < kj {
		goto gy
	}
	kk = kj
gz:
	ps = *(*int32)(unsafe.Add(a, uint32(e1+kk<<3)+4))
	kl = ps
	goto gd
gb:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pp = *(*int32)(unsafe.Add(a, uint32(e1)))
	if pp <= 0 {
		goto gv
	}
	goto gc
gw:
	cx = 0
	goto ai
gy:
	kk = cx
	goto gz
ge:
	kn = km
	goto gf
gA:
	e7 = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cy <= e7 {
		cz = e7
		goto aj
	}
	e8 = e6
	e9 = e7
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(e8)))
	if F < px {
		cz = e9
		goto aj
	}
	kp = e9 + 1
	if cy != kp {
		e8 = e8 + 8
		e9 = kp
		goto gB
	}
	cz = cy
aj:
	kq = cy - 1
	if cz < kq {
		goto gC
	}
	kr = kq
gD:
	py = *(*int32)(unsafe.Add(a, uint32(e6+kr<<3)+4))
	ks = py
	goto gj
gh:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if pv <= F {
		goto gA
	}
	goto gi
gC:
	kr = cz
	goto gD
gE:
	ky = 1
	cD = aJ - ky
	cE = aJ
	bf = kt
	fh = ky
	goto ag
gk:
	fc = fb
	fd = F
	goto gp
gm:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b2))))
	if int32(1)<<(uint(pz)%32)&382976 == 0 {
		goto gE
	}
	goto gn
gF:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cB <= cA {
		cC = cA
		goto ak
	}
	ff = cA
	fg = fe
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = *(*int32)(unsafe.Add(a, uint32(fg)))
	if Q <= pD {
		cC = ff
		goto ak
	}
	kv = ff + 1
	if cB != kv {
		ff = kv
		fg = fg + 8
		goto gG
	}
	cC = cB
ak:
	kw = cB - 1
	if cC < kw {
		goto gH
	}
	kx = kw
gI:
	pE = *(*int32)(unsafe.Add(a, uint32(fe+kx<<3)+4))
	cD = fd
	cE = fc
	bf = pE
	fh = cA
	goto ag
gq:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pB = *(*int32)(unsafe.Add(a, uint32(fe)))
	if pB < Q {
		goto gF
	}
	goto gr
gH:
	kx = cC
	goto gI
gs:
	kA = bf
	goto gt
gu:
	if F < cD {
		goto gJ
	}
	fi = F
gK:
	kC = fi - F
	kD = (kC + 1) & 3
	if kD != 0 {
		goto gL
	}
	fk = F
gM:
	if uint32(kC) < 3 {
		goto ah
	}
	kJ = fi - fk + 1
	ao = fk + cv
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cF = 127
	pI = pH & cF
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(pI)
	kK = ao + 1
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	pK = pJ & cF
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(pK)
	kL = ao + 2
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	pM = pL & cF
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(pM)
	kM = ao + 3
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	pO = pN & cF
	*(*uint8)(unsafe.Add(a, uint32(kM))) = uint8(pO)
	kN = 4
	kO = kJ - kN
	if kO != 0 {
		kJ = kO
		ao = ao + kN
		goto gN
	}
	goto ah
gJ:
	fi = cD
	goto gK
gL:
	fj = F
	kE = kD
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = fj + cv
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	pG = pF & 127
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(pG)
	kG = 1
	kH = fj + kG
	kI = kE - kG
	if kI != 0 {
		fj = kH
		kE = kI
		goto gO
	}
	fk = kH
	goto gM
f3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = kP
	goto d
f4:
	if kS != 0 {
		goto gP
	}
gQ:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pS != 0 {
		goto gR
	}
gS:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fr = pU
al:
	*(*uint8)(unsafe.Add(a, uint32(fm+fl))) = uint8(fr)
	if 1 < ac {
		ac = fm
		goto ac
	}
	goto j
gP:
	if kU&128 != 0 {
		fr = 0
		goto al
	}
	goto gQ
gT:
	fo = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cG <= fo {
		cH = fo
		goto am
	}
	fp = fn
	fq = fo
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = *(*int32)(unsafe.Add(a, uint32(fp)))
	if ac <= pV {
		cH = fq
		goto am
	}
	kV = fq + 1
	if cG != kV {
		fp = fp + 8
		fq = kV
		goto gU
	}
	cH = cG
am:
	kW = cG - 1
	if cH < kW {
		goto gV
	}
	kX = kW
gW:
	pW = *(*int32)(unsafe.Add(a, uint32(fn+kX<<3)+4))
	fr = pW
	goto al
gR:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pT = *(*int32)(unsafe.Add(a, uint32(fn)))
	if pT < ac {
		goto gT
	}
	goto gS
gV:
	kX = cH
	goto gW
ae:
	fy = 1
	if uint32(fy) < uint32(W+fy) {
		W = W - fy
		goto f5
	}
	goto j
f6:
	kY = W + fl
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(kY+1))))
	*(*uint8)(unsafe.Add(a, uint32(kY))) = uint8(pY)
	goto ae
gX:
	fu = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cJ <= fu {
		cK = fu
		goto an
	}
	fv = ft
	fw = fu
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if kZ <= p2 {
		cK = fw
		goto an
	}
	k0 = fw + 1
	if cJ != k0 {
		fv = fv + 8
		fw = k0
		goto gY
	}
	cK = cJ
an:
	k1 = cJ - 1
	if cK < k1 {
		goto gZ
	}
	k2 = k1
g0:
	p3 = *(*int32)(unsafe.Add(a, uint32(ft+k2<<3)+4))
	fx = p3
	goto ad
f7:
	kZ = W + 1
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if p0 < kZ {
		goto gX
	}
	goto f8
gZ:
	k2 = cK
	goto g0
fS:
	p8 = *(*int32)(unsafe.Add(a, uint32(fz-8)))
	fB = p8
	goto fT
fV:
	if bh < fC {
		goto g1
	}
	k8 = fC
g2:
	m.StepsLeft = b - 1
	Fn25725(m, l0, k8, 4)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aK = qb
	goto q
g1:
	fD = fA
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = fD - 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(fD+(b2-1)))))
	if p9 == 7 {
		fD = k7
		goto g3
	}
	k8 = k7
	goto g2
fW:
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	la = qd - qe
	goto fX
}
