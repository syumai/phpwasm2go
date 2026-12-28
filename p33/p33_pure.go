package p33

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p27"
	"unsafe"
)

func Fn70(m *base.Module) {
	return
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, d, c, aV, S, aW, g4, cl, g5, g6, g7, g8, g9, ha, E, T int32
	var aX, aY, aZ, e, f, g, y, q, a0, a1, o, v, a2, hb, hc, cm int32
	var n, h, F, cn, co, hd, a3, cp, he, hf, U, a4, hg, cq, cr, cs int32
	var hh, V, a5, hi, ct, cu, cv, cw, a6, cx, a7, cy, cz, W, cA, hj int32
	var cB, cC, cD, hk, hl, hm, hn, ho, z, cE, hp, cF, cG, hq, hr, hs int32
	var ht, hu, hv, hw, hx, cH, cI, cJ, hy, X, a8, hz, cK, cL, cM, cN int32
	var a9, cO, ba, cP, cQ, Y, cR, hA, cS, cT, cU, hB, hC, hD, hE, hF int32
	var bb, hG, hH, cV, cW, cX, hI, Z, bc, hJ, cY, cZ, c0, c1, bd, c2 int32
	var be, c3, c4, aa, c5, hK, c6, c7, c8, hL, hM, hN, hO, hP, c9, hQ int32
	var hR, da, db, dc, dd, hS, ab, bf, hT, de, df, dg, dh, bg, di, bh int32
	var dj, dk, ac, dl, hU, dm, dn, do, hV, hW, hX, hY, ad, hZ, dp, dq int32
	var dr, h0, ae, bi, h1, ds, dt, du, dv, bj, dw, bk, dx, dy, af, dz int32
	var h2, dA, dB, dC, h3, h4, h5, h6, h7, h8, h9, ia, ib, dD, dE, dF int32
	var ic, ag, bl, id, dG, dH, dI, dJ, bm, dK, bn, ah, ai, aj, dL, ie int32
	var dM, dN, dO, ig, dP, ih, ii, ij, ik, dQ, dR, dS, il, ak, bo, im int32
	var dT, dU, dV, dW, bp, dX, bq, dY, dZ, al, d0, in, d1, d2, d3, io int32
	var ip, iq, ir, d4, is, d5, d6, d7, it, am, br, iu, d8, d9, ea, eb int32
	var bs, ec, bt, ed, ee, an, ef, iv, eg, eh, ei, iw, ix, iy, iz, iA int32
	var ej, iB, ek, bu, bv, G, H, el, iC, iD, iE, iF, em, en, eo, iG int32
	var ao, bw, iH, ep, eq, er, es, bx, et, by, ap, aq, ar, eu, iI, ev int32
	var ew, ex, ey, as, bz, ez, iJ, bA, iK, iL, eA, eB, eC, iM, at, bB int32
	var iN, eD, eE, eF, eG, bC, eH, bD, eI, eJ, au, eK, iO, eL, eM, eN int32
	var iP, iQ, iR, iS, eO, eP, eQ, eR, iT, av, bE, iU, eS, eT, eU, eV int32
	var bF, eW, bG, eX, eY, aw, eZ, iV, e0, e1, e2, iW, iX, iY, iZ, e3 int32
	var e4, e5, e6, i0, ax, bH, i1, e7, e8, e9, fa, bI, fb, bJ, fc, fd int32
	var ay, fe, i2, ff, fg, fh, i3, i4, i5, fi, i6, i7, fj, fk, fl, i8 int32
	var az, bK, i9, fm, fn, fo, fp, bL, fq, bM, fr, fs, aA, ft, ja, fu int32
	var fv, fw, jb, jc, jd, fx, je, jf, fy, jg, A, aB, jh, ji, jj, bN int32
	var fz, jk, jl, jm, jn, fA, fB, fC, jo, aC, bO, jp, fD, fE, fF, fG int32
	var bP, fH, bQ, aD, aE, aF, fI, jq, fJ, fK, fL, jr, js, p, fM, I int32
	var jt, J, ju, bR, jv, jw, fN, K, fO, fP, jx, bS, jy, jz, t, r int32
	var fQ, jA, fR, jB, aG, bT, jC, jD, fS, fT, fU, jE, aH, bU, jF, fV int32
	var fW, fX, fY, bV, fZ, bW, bX, bY, aI, f0, jG, f1, f2, f3, jH, f4 int32
	var jI, jJ, jK, bZ, jL, jM, jN, jO, b0, jP, jQ, jR, f5, jS, jT, jU int32
	var f6, jV, jW, b1, aJ, jX, jY, f7, f8, jZ, j0, f9, j1, j2, j3, ga int32
	var gb, gc, b2, b3, L, gd, ge, j4, N, gf, u, s, j5, aK, j6, w int32
	var j7, aL, j8, aM, j9, O, b4, b5, ka, aN, kb, kc, B, gg, gh, gi int32
	var b6, gj, b7, gk, b8, b9, kd, ca, gl, ke, cb, kf, cc, gm, kg, gn int32
	var kh, ki, cd, gp, i, j, k, l, gq, gr, gs, gt, gu, kj, gv, gw int32
	var gx, x, gy, kk, gz, kl, gA, gB, gC, P, gD, gE, gF, km, gG, gH int64
	var kn, Q, gI, gJ, gK, gL, gM, gN, gO, gP, R, ko, kp, gQ, aO, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, gR, aP, kA, kB, kC, kD, kE int64
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, C, gS, gT int64
	var ce, gU, kS, kT, gV, aQ, aR, D, aS, cf, kU, kV, cg, aT, gW, aU int64
	var kW, gX, gY, ch, gZ, g0, g1, g2, g3, ci, cj, kX int64
	var kY, kZ float64
	_ = jw
	ck = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	base.MemoryFill(m, d+-52, ck, int32(48))
	m.StepsLeft = b - 1
	aW = Fn5004(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = gx
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	m.StepsLeft = b - 1
	cl = Fn995(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cl
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cl))) = x
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g6)+16)) = x
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = x
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g8)+24)) = x
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g9)+32)) = x
	ha = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ha)+40)) = x
	E = -9999999
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(T)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	aX = ck
	aY = l1
	aZ = l0
	e = E
	f = E
	g = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aZ
	q = aY
	a0 = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	o = base.I32_extend8_s(a1)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto I
	}
	if o == 0 {
		goto f
	}
	if aX&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 538, 8802007, l1, q)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
K:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ga == 0 {
		goto f
	}
	gb = ga
L:
	gc = 0
	b2 = gb
	b3 = y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc|base.B2i32(b2&255 == 0) != 0 {
		goto f
	}
	L = aV
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = 15
	if L == 0 {
		N = gd
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ge == 0 {
		N = gd
		goto p
	}
	if base.I32_extend8_s(b2)&255 != ge {
		goto O
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = j4
p:
	switch N - 23 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if N == 0 {
		aK = N
		goto g
	}
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 539, 8462701, l1, q)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	aK = 1
g:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	gc = aK
	b2 = j6
	b3 = b3 + 1
	goto M
R:
	m.StepsLeft = b
	return ki
a:
	m.StepsLeft = b
	return 0
q:
	y = y + 1
	q = gv
	a0 = gw
	goto H
r:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aX = gq
	aY = kj
	aZ = gr + 1
	e = gs
	f = gt
	g = gu
	goto G
b:
	gq = aX
	gr = i
	gs = j
	gt = k
	gu = l
	goto r
h:
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(bu)+184)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cd + gp
	if Q == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = Q + gL
	i = h
	j = e
	k = f
	l = g
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if kH == -9999999 {
		goto S
	}
	aL = w
T:
	kL = *(*int64)(unsafe.Add(a, uint32(aL)+32))
	if kL == -9999999 {
		goto U
	}
	aM = aL
V:
	kM = *(*int64)(unsafe.Add(a, uint32(aM)+40))
	if kM == -9999999 {
		goto W
	}
	O = aM
X:
	kN = *(*int64)(unsafe.Add(a, uint32(O)+48))
	if kN != -9999999 {
		b4 = O
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(O)+48)) = 0
	b4 = O
s:
	kO = *(*int64)(unsafe.Add(a, uint32(b4)))
	if kO != -9999999 {
		goto Y
	}
Z:
	if g == -9999999 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kP = *(*int64)(unsafe.Add(a, uint32(aN)))
	if kP != -9999999 {
		goto u
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if kQ != -9999999 {
		goto u
	}
	kR = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if kR == -9999999 {
		B = aN
		goto aa
	}
u:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 549, 8747226, l1, q)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = kc
aa:
	C = base.I64_extend_i32_s(g)
	if f == -9999999 {
		goto ab
	}
	gg = f
ac:
	if e == -9999999 {
		goto ad
	}
	gh = e
ae:
	gS = 7
	gT = 1
	m.StepsLeft = b - 1
	ce = Fn980(m, C, gT, gT)
	a = m.M
	b = m.StepsLeft
	if 4 < ce {
		goto af
	}
	gU = ce
ag:
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	gi = 0
	if base.B2i32(C&3 == 0) == gi {
		b6 = gi
		goto v
	}
	kS = base.I64_rem_s(C, int64(100))
	if base.B2i32(kS == 0) == 0 {
		b6 = 1
		goto v
	}
	kT = base.I64_rem_s(C, int64(400))
	b6 = base.B2i32(kT == 0)
v:
	gV = 1
	gj = b6
	aQ = C + gV
	aR = base.I64_extend_i32_s(gg)*gS + base.I64_extend_i32_s(gh) - gU - 7 + gV
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aR {
		goto ai
	}
	aU = aQ - 2
	*(*int64)(unsafe.Add(a, uint32(B))) = aU
	if base.B2i32(aU&3 == 0) == 0 {
		goto aj
	}
	kW = base.I64_rem_s(aU, int64(100))
	if base.B2i32(kW == 0) == 0 {
		goto ak
	}
	gX = base.I64_rem_s(aU, int64(400))
	kd = base.B2i32(gX == 0)
	if gX == 0 {
		goto al
	}
	gY = 365
am:
	ca = kd
	ch = gY
w:
	gj = ca
	aQ = aQ - 1
	aR = ch + aR
	goto ah
I:
	if o == 0 {
		gb = v
		goto L
	}
	if S != 0 {
		goto an
	}
	n = aY
	h = aZ
ao:
	F = aV
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 15
	if F == 0 {
		a3 = cn
		goto x
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 0 {
		a3 = cn
		goto x
	}
	if v&255 != co {
		goto aq
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a3 = hd
x:
	switch a3 {
	case 0:
		gq = 1
		gr = h
		gs = e
		gt = f
		gu = g
		goto r
	case 1:
		goto ar
	case 2, 3:
		goto as
	case 4:
		goto at
	default:
	case 6:
		goto au
	case 7:
		goto av
	case 9:
		goto aw
	case 10:
		goto ax
	case 11, 12:
		goto ay
	case 13, 14:
		goto az
	case 16:
		goto aA
	case 17:
		goto aB
	case 18:
		goto aC
	case 19:
		goto aD
	case 20, 21:
		goto aE
	case 22:
		goto aF
	case 23:
		goto aG
	case 24:
		goto aH
	case 25:
		goto aI
	case 26:
		goto aJ
	case 27:
		goto aK
	case 28, 29:
		goto aL
	case 30, 31:
		goto aM
	case 32:
		goto aN
	case 33:
		goto aO
	case 34:
		goto aP
	case 36:
		goto aQ
	case 37:
		goto aR
	case 38:
		goto aS
	case 39:
		goto aT
	case 40:
		goto aU
	}
	if v != o {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
an:
	a2 = v & 255
	hb = base.B2i32(a2 == S)
	if (a0|hb)&1 != 0 {
		goto aX
	}
aY:
	if v != o {
		goto aZ
	}
a0:
	cm = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cm
	gv = cm
	gw = 0
	goto q
y:
	n = q
	h = y
	goto ao
a1:
	if a2 == S {
		gv = q
		gw = 1
		goto q
	}
	goto y
aX:
	if a0&1 == 0 {
		goto a1
	}
	if S != a2 {
		goto y
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 548, 8735883, l1, q)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto a0
aO:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch a1 - 43 {
	case 0, 2:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b1)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 547, 8499156, l1, n)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aN:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	jT = Fn1051(m, d+-4, f5+68, f5, d+-56, jS)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f6)+56)) = jT
	jV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jV != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+192)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
at:
	m.StepsLeft = b - 1
	kz = Fn1058(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	b0 = base.I32_wrap_i64(kz)
	if b0 == -9999999 {
		goto a5
	}
	if uint32(b0-8) <= 4294967288 {
		goto a6
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jR)+188)) = 1
a7:
	i = h
	j = b0
	k = f
	l = g
	goto b
aP:
	m.StepsLeft = b - 1
	ky = Fn1058(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	bZ = base.I32_wrap_i64(ky)
	if bZ == -9999999 {
		goto a8
	}
	if uint32(bZ-54) <= 4294967242 {
		goto a9
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jN)+188)) = 1
ba:
	i = h
	j = e
	k = bZ
	l = g
	goto b
aU:
	m.StepsLeft = b - 1
	kx = Fn1058(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	f4 = base.I32_wrap_i64(kx)
	if f4 == -9999999 {
		goto bb
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jJ)+188)) = 1
	i = h
	j = e
	k = f
	l = f4
	goto b
aK:
	aG = n + 1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	jC = 8913607
	jD = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if jD == bT&255 {
		goto bd
	}
	fS = 18
	fT = 8913608
	fU = bT & 255
	jE = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if base.B2i32(fU == jE)|0 == 0 {
		goto be
	}
	fZ = fT
	bW = fS
bf:
	if bW == 0 {
		goto bg
	}
	bX = fZ
	bY = bW
z:
	aI = bX
	f0 = bY
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bT&255 == jG {
		goto bi
	}
	f1 = 1
	f2 = f0 - f1
	if f2 != 0 {
		aI = aI + f1
		f0 = f2
		goto bh
	}
bg:
	f3 = 0
bj:
	if f3 == 0 {
		aG = aG + 1
		goto bc
	}
	i = h
	j = e
	k = f
	l = g
	goto b
ax:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fQ == 0 {
		goto bk
	}
	fR = h + 1
	if fQ != o&255 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = fR
	j = e
	k = f
	l = g
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aH:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kq = *(*int64)(unsafe.Add(a, uint32(r)))
	if kq == -9999999 {
		goto bm
	}
bn:
	kr = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if kr == -9999999 {
		goto bo
	}
bp:
	ks = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ks == -9999999 {
		goto bq
	}
br:
	kt = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if kt == -9999999 {
		goto bs
	}
bt:
	ku = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if ku == -9999999 {
		goto bu
	}
bv:
	kv = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if kv == -9999999 {
		goto bw
	}
bx:
	kw = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if kw == -9999999 {
		goto by
	}
bz:
	i = h
	j = e
	k = f
	l = g
	goto b
aG:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aO
	i = h
	j = e
	k = f
	l = g
	goto b
aJ:
	if v != o {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
ar:
	K = aV
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 15
	if K == 0 {
		bS = fO
		goto A
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if fP == 0 {
		bS = fO
		goto A
	}
	if o&255 != fP {
		goto bC
	}
	jx = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bS = jx
A:
	if bS != 26 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aw:
	jk = 8913626
	jl = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if jl == o&255 {
		goto bE
	}
	jm = 8913627
	jn = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if jn == o&255 {
		aD = jm
		aE = 12
		goto i
	}
	fA = 11
	fB = 8913628
	fC = o & 255
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if base.B2i32(fC == jo)|0 == 0 {
		goto bF
	}
	fH = fB
	bQ = fA
bG:
	if bQ == 0 {
		goto bH
	}
	aD = fH
	aE = bQ
i:
	aF = aD
	fI = aE
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if o&255 == jq {
		goto bJ
	}
	fJ = 1
	fK = fI - fJ
	if fK != 0 {
		aF = aF + fJ
		fI = fK
		goto bI
	}
bH:
	fL = 0
bK:
	if fL == 0 {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	R = Fn1060(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fM
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = R
	I = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = I
	jt = m.G0
	J = jt - 16
	m.G0 = J
	ju = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch ju - fM {
	case 0, 1:
		goto bN
	case 2:
		goto bO
	default:
	}
	m.StepsLeft = b - 1
	Fn975(m, p, R)
	a = m.M
	b = m.StepsLeft
B:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fN
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fN
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = I
	m.G0 = J + 16
	i = h
	j = e
	k = f
	l = g
	goto b
aQ:
	fy = d + -4
	jg = *(*int32)(unsafe.Add(a, uint32(fy)))
	A = jg
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aB == 9)|base.B2i32(aB == 32) != 0 {
		bN = 1
		goto C
	}
	if aB != 194 {
		goto bQ
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jj != 160 {
		goto c
	}
	bN = 2
C:
	fz = bN + A
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	A = fz
	goto bP
aC:
	fj = 8913644
	fk = 11
	fl = o & 255
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(fl == i8)|0 == 0 {
		goto bR
	}
	fq = fj
	bM = fk
bS:
	if bM == 0 {
		goto bT
	}
	fr = fq
	fs = bM
bU:
	aA = fr
	ft = fs
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if o&255 == ja {
		goto bW
	}
	fu = 1
	fv = ft - fu
	if fv != 0 {
		aA = aA + fu
		ft = fv
		goto bV
	}
bT:
	fw = 0
bX:
	if fw == 0 {
		goto bY
	}
bZ:
	m.StepsLeft = b - 1
	gP = Fn1058(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if gP != -9999999 {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 540, 8737751, l1, n)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aB:
	e4 = 8913644
	e5 = 11
	e6 = o & 255
	i0 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(e6 == i0)|0 == 0 {
		goto b2
	}
	fb = e4
	bJ = e5
b3:
	if bJ == 0 {
		goto b4
	}
	fc = fb
	fd = bJ
b5:
	ay = fc
	fe = fd
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if o&255 == i2 {
		goto b7
	}
	ff = 1
	fg = fe - ff
	if fg != 0 {
		ay = ay + ff
		fe = fg
		goto b6
	}
b4:
	fh = 0
b8:
	if fh == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	gO = Fn1058(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if gO != -9999999 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 533, 8737708, l1, n)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aI:
	eP = 8913644
	eQ = 11
	eR = o & 255
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(eR == iT)|0 == 0 {
		goto cd
	}
	eW = eP
	bG = eQ
ce:
	if bG == 0 {
		goto cf
	}
	eX = eW
	eY = bG
cg:
	aw = eX
	eZ = eY
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if o&255 == iV {
		goto ci
	}
	e0 = 1
	e1 = eZ - e0
	if e1 != 0 {
		aw = aw + e0
		eZ = e1
		goto ch
	}
cf:
	e2 = 0
cj:
	if e2 == 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	gN = Fn1059(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 532, 8737796, l1, n)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aD:
	eA = 8913644
	eB = 11
	eC = o & 255
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(eC == iM)|0 == 0 {
		goto co
	}
	eH = eA
	bD = eB
cp:
	if bD == 0 {
		goto cq
	}
	eI = eH
	eJ = bD
cr:
	au = eI
	eK = eJ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if o&255 == iO {
		goto ct
	}
	eL = 1
	eM = eK - eL
	if eM != 0 {
		au = au + eL
		eK = eM
		goto cs
	}
cq:
	eN = 0
cu:
	if eN == 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	gM = Fn1059(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cx
	}
cy:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 531, 8737615, l1, n)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aA:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gH = *(*int64)(unsafe.Add(a, uint32(ej)+24))
	if gH == -9999999 {
		goto cz
	}
	bu = ej
	Q = gH
cA:
	bv = 0
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = n + bv
	H = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	el = H & 255
	if el == 0 {
		goto j
	}
	iC = 8560430
	iD = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if iD == H&255 {
		goto cC
	}
	iE = 8560431
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if iF == H&255 {
		ap = iE
		aq = 4
		goto k
	}
	em = 3
	en = 8560432
	eo = H & 255
	iG = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if base.B2i32(eo == iG)|1 == 0 {
		goto cD
	}
	et = en
	by = em
cE:
	if by == 0 {
		goto cF
	}
	ap = et
	aq = by
k:
	ar = ap
	eu = aq
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if H&255 == iI {
		goto cH
	}
	ev = 1
	ew = eu - ev
	if ew != 0 {
		ar = ar + ev
		eu = ew
		goto cG
	}
cF:
	ex = 0
cI:
	if ex == 0 {
		goto cJ
	}
	if Q == 12 {
		goto cK
	}
	gI = 0
cL:
	gJ = 12
	if Q != gJ {
		goto cM
	}
	gK = 0
cN:
	if el|32 == 97 {
		goto cO
	}
	gL = gK
cP:
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bz != 46 {
		goto cQ
	}
	ez = G + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ez
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if iJ|32 != 109 {
		goto j
	}
	bA = G + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bA
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if iK == 46 {
		cd = bA
		goto h
	}
j:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 530, 8737386, l1, n)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
az:
	d5 = 8913644
	d6 = 11
	d7 = o & 255
	it = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(d7 == it)|0 == 0 {
		goto cR
	}
	ec = d5
	bt = d6
cS:
	if bt == 0 {
		goto cT
	}
	ed = ec
	ee = bt
cU:
	an = ed
	ef = ee
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if o&255 == iv {
		goto cW
	}
	eg = 1
	eh = ef - eg
	if eh != 0 {
		an = an + eg
		ef = eh
		goto cV
	}
cT:
	ei = 0
cX:
	if ei == 0 {
		goto cY
	}
cZ:
	m.StepsLeft = b - 1
	gG = Fn1058(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iy)+24)) = gG
	if gG == -9999999 {
		goto c0
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iA)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
ay:
	dQ = 8913644
	dR = 11
	dS = o & 255
	il = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(dS == il)|0 == 0 {
		goto c1
	}
	dX = dQ
	bq = dR
c2:
	if bq == 0 {
		goto c3
	}
	dY = dX
	dZ = bq
c4:
	al = dY
	d0 = dZ
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if o&255 == in {
		goto c6
	}
	d1 = 1
	d2 = d0 - d1
	if d2 != 0 {
		al = al + d1
		d0 = d2
		goto c5
	}
c3:
	d3 = 0
c7:
	if d3 == 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	gF = Fn1058(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iq)+24)) = gF
	if gF == -9999999 {
		goto da
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	km = *(*int64)(unsafe.Add(a, uint32(d4)+24))
	if 13 <= km {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aT:
	h8 = 8913626
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if h9 == o&255 {
		goto dc
	}
	ia = 8913627
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ib == o&255 {
		ah = ia
		ai = 12
		goto l
	}
	dD = 11
	dE = 8913628
	dF = o & 255
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if base.B2i32(dF == ic)|0 == 0 {
		goto dd
	}
	dK = dE
	bn = dD
de:
	if bn == 0 {
		goto df
	}
	ah = dK
	ai = bn
l:
	aj = ah
	dL = ai
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if o&255 == ie {
		goto dh
	}
	dM = 1
	dN = dL - dM
	if dN != 0 {
		aj = aj + dM
		dL = dN
		goto dg
	}
df:
	dO = 0
di:
	if dO == 0 {
		goto dj
	}
dk:
	dP = d + -52
	m.StepsLeft = b - 1
	gE = Fn1060(m, dP, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ii))) = gE
	if gE == -9999999 {
		goto dl
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ik)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aS:
	dp = 8913644
	dq = 11
	dr = o & 255
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(dr == h0)|0 == 0 {
		goto dm
	}
	dw = dp
	bk = dq
dn:
	if bk == 0 {
		goto do
	}
	dx = dw
	dy = bk
dp:
	af = dx
	dz = dy
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if o&255 == h2 {
		goto dr
	}
	dA = 1
	dB = dz - dA
	if dB != 0 {
		af = af + dA
		dz = dB
		goto dq
	}
do:
	dC = 0
ds:
	if dC == 0 {
		goto dt
	}
du:
	m.StepsLeft = b - 1
	gD = Fn1058(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(h5))) = gD
	if gD == -9999999 {
		goto dv
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h7)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	db = 8913644
	dc = 11
	dd = o & 255
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(dd == hS)|0 == 0 {
		goto dw
	}
	di = db
	bh = dc
dx:
	if bh == 0 {
		goto dy
	}
	dj = di
	dk = bh
dz:
	ac = dj
	dl = dk
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if o&255 == hU {
		goto dB
	}
	dm = 1
	dn = dl - dm
	if dn != 0 {
		ac = ac + dm
		dl = dn
		goto dA
	}
dy:
	do = 0
dC:
	if do == 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	gC = Fn1059(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hX))) = gC
	if gC == -9999999 {
		goto dF
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ad)+188)) = 1
	P = *(*int64)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(99 < P)|base.B2i32(P == -9999999) != 0 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < hZ {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	if P <= 69 {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = P + 1900
	i = h
	j = e
	k = f
	l = g
	goto b
aM:
	m.StepsLeft = b - 1
	c9 = Fn1067(m, d+-4)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if c9 == 0 {
		goto dH
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(da)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = base.I64_extend_i32_s(c9)
	i = h
	j = e
	k = f
	l = g
	goto b
aE:
	cV = 8913644
	cW = 11
	cX = o & 255
	hI = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(cX == hI)|0 == 0 {
		goto dI
	}
	c2 = cV
	be = cW
dJ:
	if be == 0 {
		goto dK
	}
	c3 = c2
	c4 = be
dL:
	aa = c3
	c5 = c4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if o&255 == hK {
		goto dN
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aa = aa + c6
		c5 = c7
		goto dM
	}
dK:
	c8 = 0
dO:
	if c8 == 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	gB = Fn1058(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = gB
	if gB == -9999999 {
		goto dR
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hP)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
au:
	cH = 8913644
	cI = 11
	cJ = o & 255
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(cJ == hy)|0 == 0 {
		goto dS
	}
	cO = cH
	ba = cI
dT:
	if ba == 0 {
		goto dU
	}
	cP = cO
	cQ = ba
dV:
	Y = cP
	cR = cQ
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if o&255 == hA {
		goto dX
	}
	cS = 1
	cT = cR - cS
	if cT != 0 {
		Y = Y + cS
		cR = cT
		goto dW
	}
dU:
	cU = 0
dY:
	if cU == 0 {
		goto dZ
	}
d0:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kk = *(*int64)(unsafe.Add(a, uint32(hC)))
	if kk == -9999999 {
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	gz = Fn1058(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if gz == -9999999 {
		goto d3
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kl = *(*int64)(unsafe.Add(a, uint32(bb)))
	if kl == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(bb)+188)) = 1
	hG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hG)+16)) = gz + gA
	hH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn991(m, hH)
	a = m.M
	b = m.StepsLeft
	i = h
	j = e
	k = f
	l = g
	goto b
av:
	z = d + -4
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cF = hp - 9
	if int32(1)<<(uint(cF)%32)&8388639 != 0 {
		goto d4
	}
	cG = 0
d5:
	if cG != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	hq = Fn1010(m, cE, 8739454)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto m
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hs = Fn1010(m, hr, 8734336)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		goto m
	}
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hu = Fn1010(m, ht, 8429188)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hw = Fn1010(m, hv, 8633244)
	a = m.M
	b = m.StepsLeft
	if hw != 0 {
		goto D
	}
m:
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hx + 2
D:
	i = h
	j = e
	k = f
	l = g
	goto b
as:
	cq = 8913644
	cr = 11
	cs = o & 255
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(cs == hh)|0 == 0 {
		goto d6
	}
	cx = cq
	a7 = cr
d7:
	if a7 == 0 {
		goto d8
	}
	cy = cx
	cz = a7
d9:
	W = cy
	cA = cz
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if o&255 == hj {
		goto eb
	}
	cB = 1
	cC = cA - cB
	if cC != 0 {
		W = W + cB
		cA = cC
		goto ea
	}
d8:
	cD = 0
ec:
	if cD == 0 {
		goto ed
	}
ee:
	m.StepsLeft = b - 1
	gy = Fn1058(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hm)+16)) = gy
	if gy == -9999999 {
		goto ef
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ho)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aL:
	m.StepsLeft = b - 1
	cp = Fn1068(m, d+-4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if cp == 0 {
		goto eg
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(U)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+168)) = a4
	hg = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+128)) = hg
	*(*int32)(unsafe.Add(a, uint32(U)+132)) = a4
	i = h
	j = e
	k = f
	l = g
	goto b
aq:
	F = F + 8
	goto ap
eg:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 520, 8737018, l1, n)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
d6:
	V = cq
	a5 = cr
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(V)))
	ct = hi ^ cs*16843009
	cu = -2139062144
	if (16843008-ct|ct)&cu != cu {
		cy = V
		cz = a5
		goto d9
	}
	cv = 4
	cw = V + cv
	a6 = a5 - cv
	if 3 < uint32(a6) {
		V = cw
		a5 = a6
		goto eh
	}
	cx = cw
	a7 = a6
	goto d7
eb:
	cD = W
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 521, 8736983, l1, n)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
d4:
	cG = base.B2i32(uint32(cF) <= 23)
	goto d5
dS:
	X = cH
	a8 = cI
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(X)))
	cK = hz ^ cJ*16843009
	cL = -2139062144
	if (16843008-cK|cK)&cL != cL {
		cP = X
		cQ = a8
		goto dV
	}
	cM = 4
	cN = X + cM
	a9 = a8 - cM
	if 3 < uint32(a9) {
		X = cN
		a8 = a9
		goto ei
	}
	cO = cN
	ba = a9
	goto dT
dX:
	cU = Y
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 529, 8736523, l1, n)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 522, 8737185, l1, n)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dI:
	Z = cV
	bc = cW
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	cY = hJ ^ cX*16843009
	cZ = -2139062144
	if (16843008-cY|cY)&cZ != cZ {
		c3 = Z
		c4 = bc
		goto dL
	}
	c0 = 4
	c1 = Z + c0
	bd = bc - c0
	if 3 < uint32(bd) {
		Z = c1
		bc = bd
		goto ej
	}
	c2 = c1
	be = bd
	goto dJ
dN:
	c8 = aa
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 523, 8737543, l1, n)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dH:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 524, 8737580, l1, n)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dw:
	ab = db
	bf = dc
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ab)))
	de = hT ^ dd*16843009
	df = -2139062144
	if (16843008-de|de)&df != df {
		dj = ab
		dk = bf
		goto dz
	}
	dg = 4
	dh = ab + dg
	bg = bf - dg
	if 3 < uint32(bg) {
		ab = dh
		bf = bg
		goto ek
	}
	di = dh
	bh = bg
	goto dx
dB:
	do = ac
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 525, 8737267, l1, n)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dG:
	*(*int64)(unsafe.Add(a, uint32(ad))) = P + 2000
	i = h
	j = e
	k = f
	l = g
	goto b
dm:
	ae = dp
	bi = dq
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ds = h1 ^ dr*16843009
	dt = -2139062144
	if (16843008-ds|ds)&dt != dt {
		dx = ae
		dy = bi
		goto dp
	}
	du = 4
	dv = ae + du
	bj = bi - du
	if 3 < uint32(bj) {
		ae = dv
		bi = bj
		goto el
	}
	dw = dv
	bk = bj
	goto dn
dr:
	dC = af
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 526, 8737230, l1, n)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dc:
	ah = h8
	ai = 13
	goto l
dd:
	ag = dE
	bl = dD
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(ag)))
	dG = id ^ dF*16843009
	dH = -2139062144
	if (16843008-dG|dG)&dH != dH {
		ah = ag
		ai = bl
		goto l
	}
	dI = 4
	dJ = ag + dI
	bm = bl - dI
	if 3 < uint32(bm) {
		ag = dJ
		bl = bm
		goto em
	}
	dK = dJ
	bn = bm
	goto de
dh:
	dO = aj
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn1070(m, dP, 526, 8737303, l1, n)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
c1:
	ak = dQ
	bo = dR
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(ak)))
	dT = im ^ dS*16843009
	dU = -2139062144
	if (16843008-dT|dT)&dU != dU {
		dY = ak
		dZ = bo
		goto c4
	}
	dV = 4
	dW = ak + dV
	bp = bo - dV
	if 3 < uint32(bp) {
		ak = dW
		bo = bp
		goto en
	}
	dX = dW
	bq = bp
	goto c2
c6:
	d3 = al
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 527, 8737108, l1, n)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
db:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 528, 8944651, l1, n)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cR:
	am = d5
	br = d6
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(am)))
	d8 = iu ^ d7*16843009
	d9 = -2139062144
	if (16843008-d8|d8)&d9 != d9 {
		ed = am
		ee = br
		goto cU
	}
	ea = 4
	eb = am + ea
	bs = br - ea
	if 3 < uint32(bs) {
		am = eb
		br = bs
		goto eo
	}
	ec = eb
	bt = bs
	goto cS
cW:
	ei = an
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 527, 8737108, l1, n)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cz:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 529, 8736471, l1, n)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kn = *(*int64)(unsafe.Add(a, uint32(ek)+24))
	bu = ek
	Q = kn
	goto cA
cC:
	ap = iC
	aq = 5
	goto k
cD:
	ao = en
	bw = em
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ep = iH ^ eo*16843009
	eq = -2139062144
	if (16843008-ep|ep)&eq != eq {
		ap = ao
		aq = bw
		goto k
	}
	er = 4
	es = ao + er
	bx = bw - er
	if 3 < uint32(bx) {
		ao = es
		bw = bx
		goto ep
	}
	et = es
	by = bx
	goto cE
cH:
	ex = ar
	goto cI
cJ:
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G + ey
	bv = bv + ey
	goto cB
cK:
	gI = -12
	goto cL
cM:
	gK = gJ
	goto cN
cO:
	gL = gI
	goto cP
cQ:
	if bz == 109 {
		cd = as
		goto h
	}
	if bz != 77 {
		goto j
	}
	cd = as
	goto h
co:
	at = eA
	bB = eB
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(at)))
	eD = iN ^ eC*16843009
	eE = -2139062144
	if (16843008-eD|eD)&eE != eE {
		eI = at
		eJ = bB
		goto cr
	}
	eF = 4
	eG = at + eF
	bC = bB - eF
	if 3 < uint32(bC) {
		at = eG
		bB = bC
		goto eq
	}
	eH = eG
	bD = bC
	goto cp
ct:
	eN = au
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto cw
er:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eO)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eO)+32)) = gM
	i = h
	j = e
	k = f
	l = g
	goto b
cx:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iR == 2 {
		goto er
	}
	goto cy
cd:
	av = eP
	bE = eQ
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(av)))
	eS = iU ^ eR*16843009
	eT = -2139062144
	if (16843008-eS|eS)&eT != eT {
		eX = av
		eY = bE
		goto cg
	}
	eU = 4
	eV = av + eU
	bF = bE - eU
	if 3 < uint32(bF) {
		av = eV
		bE = bF
		goto es
	}
	eW = eV
	bG = bF
	goto ce
ci:
	e2 = aw
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto cl
et:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e3)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e3)+40)) = gN
	i = h
	j = e
	k = f
	l = g
	goto b
cm:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iY == 2 {
		goto et
	}
	goto cn
b2:
	ax = e4
	bH = e5
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	e7 = i1 ^ e6*16843009
	e8 = -2139062144
	if (16843008-e7|e7)&e8 != e8 {
		fc = ax
		fd = bH
		goto b5
	}
	e9 = 4
	fa = ax + e9
	bI = bH - e9
	if 3 < uint32(bI) {
		ax = fa
		bH = bI
		goto eu
	}
	fb = fa
	bJ = bI
	goto b3
b7:
	fh = ay
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto ca
ev:
	m.StepsLeft = b - 1
	kY = Fn23636(m, float64(10), base.F64_convert_i32_s(6-fi))
	a = m.M
	b = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(i7)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(kY, base.F64_convert_i64_s(gO)))
	i = h
	j = e
	k = f
	l = g
	goto b
cb:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fi = i5 - n
	if 0 < fi {
		goto ev
	}
	goto cc
bR:
	az = fj
	bK = fk
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(az)))
	fm = i9 ^ fl*16843009
	fn = -2139062144
	if (16843008-fm|fm)&fn != fn {
		fr = az
		fs = bK
		goto bU
	}
	fo = 4
	fp = az + fo
	bL = bK - fo
	if 3 < uint32(bL) {
		az = fp
		bK = bL
		goto ew
	}
	fq = fp
	bM = bL
	goto bS
bW:
	fw = aA
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto bZ
ex:
	m.StepsLeft = b - 1
	kZ = Fn23636(m, float64(10), base.F64_convert_i32_s(3-fx))
	a = m.M
	b = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jf)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(kZ, base.F64_convert_i64_s(gP)), float64(1000)))
	i = h
	j = e
	k = f
	l = g
	goto b
b0:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fx = jd - n
	if 0 < fx {
		goto ex
	}
	goto b1
ey:
	i = h
	j = e
	k = f
	l = g
	goto b
c:
	goto ey
bQ:
	if aB != 226 {
		goto c
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jh != 128 {
		goto c
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if ji != 175 {
		goto c
	}
	bN = 3
	goto C
bE:
	aD = jk
	aE = 13
	goto i
bF:
	aC = fB
	bO = fA
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aC)))
	fD = jp ^ fC*16843009
	fE = -2139062144
	if (16843008-fD|fD)&fE != fE {
		aD = aC
		aE = bO
		goto i
	}
	fF = 4
	fG = aC + fF
	bP = bO - fF
	if 3 < uint32(bP) {
		aC = fG
		bO = bP
		goto ez
	}
	fH = fG
	bQ = bP
	goto bG
bJ:
	fL = aF
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 519, 8965079, l1, n)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto bM
bO:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bR
	jv = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	jw = Fn972(m, R, jv, J+12, bR, bR)
	a = m.M
	b = m.StepsLeft
	ko = *(*int64)(unsafe.Add(a, uint32(p)+176))
	kp = int64(*(*int32)(unsafe.Add(a, uint32(J)+12)))
	m.StepsLeft = b - 1
	Fn975(m, p, ko+kp)
	a = m.M
	b = m.StepsLeft
	goto B
bN:
	m.StepsLeft = b - 1
	Fn975(m, p, base.I64_extend_i32_s(int32(0))+(R+base.I64_extend_i32_s(I)))
	a = m.M
	b = m.StepsLeft
	goto B
bC:
	K = K + 8
	goto bB
bD:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 534, 8737834, l1, n)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bA:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 534, 8737416, l1, n)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bm:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto br
bs:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bt
bu:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bv
bw:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto bz
bk:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 535, 8755417, l1, n)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bl:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 536, 8737144, l1, n)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	i = fR
	j = e
	k = f
	l = g
	goto b
bd:
	bX = jC
	bY = 19
	goto z
be:
	aH = fT
	bU = fS
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aH)))
	fV = jF ^ fU*16843009
	fW = -2139062144
	if (16843008-fV|fV)&fW != fW {
		bX = aH
		bY = bU
		goto z
	}
	fX = 4
	fY = aH + fX
	bV = bU - fX
	if 3 < uint32(bV) {
		aH = fY
		bU = bV
		goto eA
	}
	fZ = fY
	bW = bV
	goto bf
bi:
	f3 = aI
	goto bj
bb:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 541, 8737345, l1, n)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = -9999999
	goto b
a8:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 542, 8737503, l1, n)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	i = h
	j = e
	k = -9999999
	l = g
	goto b
a9:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 543, 8938403, l1, n)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto ba
a5:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 544, 8737457, l1, n)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	i = h
	j = -9999999
	k = f
	l = g
	goto b
a6:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 545, 8920483, l1, n)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto a7
a4:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 514, 8675927, l1, n)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
E:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+68)) = f8
	*(*int64)(unsafe.Add(a, uint32(b1)+212)) = 4294967297
	m.StepsLeft = b - 1
	jZ = Fn23697(m, n+1, f8, 10)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f9)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f9)+56)) = jZ * f7
	i = h
	j = e
	k = f
	l = g
	goto b
eB:
	f7 = -60
	goto E
a2:
	aJ = n + 1
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((jX-48)&255) < 10 {
		aJ = aJ + 1
		goto eC
	}
	switch a1 - 43 {
	case 0:
		f7 = 60
		goto E
	default:
		goto a3
	case 2:
		goto eB
	}
aV:
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 537, 8635961, l1, n)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto aW
J:
	m.StepsLeft = b - 1
	Fn1073(m, d+-52, 282, 8802007, l1, q)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto K
Q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kA = *(*int64)(unsafe.Add(a, uint32(s)))
	if kA == -9999999 {
		goto eD
	}
eE:
	kB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if kB == -9999999 {
		goto eF
	}
eG:
	kC = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if kC == -9999999 {
		goto eH
	}
eI:
	kD = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if kD == -9999999 {
		goto eJ
	}
eK:
	kE = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if kE == -9999999 {
		goto eL
	}
eM:
	kF = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if kF == -9999999 {
		goto eN
	}
eO:
	kG = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if kG == -9999999 {
		goto eP
	}
eQ:
	aK = 0
	goto g
P:
	gf = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = gf
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aP
	aK = gf
	goto g
O:
	L = L + 8
	goto N
eD:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	goto eE
eF:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
	goto eG
eH:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
	goto eI
eJ:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	goto eK
eL:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eM
eN:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto eO
eP:
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 0
	goto eQ
S:
	kI = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if kI != -9999999 {
		goto F
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if kJ != -9999999 {
		goto F
	}
	kK = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if kK == -9999999 {
		b4 = w
		goto s
	}
F:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = j7
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aM = j8
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	O = j9
	goto X
n:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gZ = *(*int64)(unsafe.Add(a, uint32(cb)+24))
	if gZ == -9999999 {
		goto d
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(cb)+32))
	if g0 == -9999999 {
		goto d
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(cb)+40))
	if g1 == -9999999 {
		goto d
	}
	g2 = 60
	if base.B2i32(uint64(gZ) < 24)&base.B2i32(uint64(g0) < uint64(g2))&base.B2i32(uint64(g1) < uint64(g2)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1073(m, d+-52, 258, 8744098, l1, q)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
d:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int64)(unsafe.Add(a, uint32(cc)))
	if g3 == -9999999 {
		goto e
	}
	ci = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	if ci == -9999999 {
		goto e
	}
	cj = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	if cj == -9999999 {
		goto e
	}
	if base.B2i32(uint64(ci-13) < 18446744073709551604)|base.B2i32(cj <= 0) != 0 {
		goto eR
	}
	m.StepsLeft = b - 1
	kX = Fn984(m, g3, ci)
	a = m.M
	b = m.StepsLeft
	gm = base.B2i32(cj <= kX)
eS:
	if gm != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1073(m, d+-52, 259, 8744070, l1, q)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
e:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto eT
	}
	m.StepsLeft = b - 1
	Fn1005(m, gn)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
eU:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto R
t:
	gl = -9999999
	if base.B2i32(f == gl)&base.B2i32(e == gl) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1073(m, d+-52, 259, 8744070, l1, q)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto n
Y:
	b5 = -9999999
	if base.B2i32(base.B2i32(f != b5)|base.B2i32(g != b5) == 0)&base.B2i32(e == b5) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1070(m, d+-52, 549, 8747226, l1, q)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto Z
ab:
	gg = 1
	goto ac
ad:
	gh = 1
	goto ae
af:
	gU = ce - gS
	goto ag
ai:
	b7 = gj
	D = aQ
	aS = aR
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7&1 != 0 {
		goto eW
	}
	cf = 365
eX:
	if cf < aS {
		goto eY
	}
	if b7&1 != 0 {
		goto eZ
	}
	gk = 9490420
e0:
	b8 = gk
	cg = 1
	aT = aS
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cg
	gW = int64(*(*int32)(unsafe.Add(a, uint32(b8))))
	if gW < aT {
		goto e2
	}
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aT
	goto n
o:
	b7 = b9
	D = D + 1
	aS = aS - cf
	goto eV
eW:
	cf = 366
	goto eX
eY:
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if base.B2i32(D&3 == 0) == 0 {
		goto e3
	}
	kU = base.I64_rem_s(D, int64(100))
	if base.B2i32(kU == 0) == 0 {
		goto e4
	}
	kV = base.I64_rem_s(D, int64(400))
	b9 = base.B2i32(kV == 0)
	goto o
e3:
	b9 = 0
	goto o
e4:
	b9 = 1
	goto o
eZ:
	gk = 9490356
	goto e0
e2:
	b8 = b8 + 4
	cg = cg + 1
	aT = aT - gW
	goto e1
aj:
	ca = 0
	ch = 365
	goto w
ak:
	ca = 1
	ch = 366
	goto w
al:
	gY = 366
	goto am
eR:
	gm = 0
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn
	goto eU
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ex, c, cn, ey, e, aQ, x, co, u, ez, eA, bi, bj, bk, bl int32
	var D, L, N, aR, al, E, aS, cp, bm, aT, bn, cq, ab, eB, bo, eC int32
	var cr, cs, ct, cu, bp, cv, cw, aU, aV, am, T, ac, aW, aX, cx, eD int32
	var eE, bq, cy, eF, an, br, cz, cA, cB, O, bs, cC, ao, cD, cE, aY int32
	var cF, cG, bt, cH, cI, cJ, eG, eH, cK, eI, eJ, eK, cL, aZ, cM, cN int32
	var eL, ap, cO, cP, eM, cQ, cR, cS, eN, cT, ad, cU, eO, eP, cV, ae int32
	var cW, cX, eQ, aq, eR, eS, eT, bu, cY, bv, bw, cZ, c0, eU, bx, by int32
	var c1, c2, eV, c3, eW, eX, eY, eZ, e0, c4, c5, c6, c7, c8, e1, e2 int32
	var e3, e4, c9, da, af, ar, y, z, P, A, ag, as, bz, a0, e5, db int32
	var bA, a1, dc, dd, e6, e7, bB, e8, de, a2, bC, d, v, df, e9, fa int32
	var dg, dh, fb, a3, at, w, di, dj, fc, a4, ah, bD, dk, dl, au, fd int32
	var fe, ff, fg, dm, dn, do, dp, q, i, t, g, h, dq, dr, ds, a5 int32
	var dt, du, fh, f, bE, bF, bG, dv, dw, dx, dy, dz, av, dA, dB, aw int32
	var fi, fj, fk, ax, ay, fl, dC, fm, fn, dD, dE, dF, ai, B, bH, bI int32
	var a6, bJ, bK, az, aA, dG, dH, fo, aj, ak, U, dI, bL, fp, dJ, dK int32
	var bM, aB, dL, fq, dM, dN, aC, fr, fs, ft, fu, dO, dP, V, r, j int32
	var Q, I, bN, dQ, dR, a7, bO, dS, bP, R, S, bQ, bR, fv, J, F int32
	var G, s, bS, fw, dT, H, bT, bU, aD, fx, dU, fy, fz, dV, dW, bV int32
	var aE, fA, fB, fC, dX, aF, aG, fD, dY, fE, fF, dZ, d0, bW, aH, fG int32
	var fH, fI, fJ, d1, fK, bX, fL, W, a8, bY, d2, a9, fM, bZ, d3, b0 int32
	var b1, d4, b2, aI, b3, b4, b5, d5, d6, aJ, fN, d7, fO, fP, aK, ba int32
	var d8, d9, ea, eb, ec, K, b6, X, Y, Z, bb, bc, ed, fQ, b7, fR int32
	var ee, ef, eg, b8, b9, ca, bd, eh, ei, ej, ek, aL, el, be, cb, cc int32
	var bf, cd, fS, em, fT, ce, fU, en, eo, ep, eq, er, es, aa, fV, fW int32
	var et, eu, aM, fX, fY, fZ, aN, aO, f0, ev, f1, f2, bg, f3, k, l int32
	var n, o, p, ew, cf, cg, ch, ci, cj, ck, f4, bh, f5, cl, f6, aP int32
	var cm float64
	_, _, _, _ = eD, eY, fy, fM
	C = 0
	ex = m.G0
	c = ex - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	cn = c + 88
	ey = m.G0
	e = ey - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l1
	if l2 < C {
		goto S
	}
	aQ = C
T:
	x = l2 - aQ
	co = 0
	if co < x {
		goto U
	}
	u = co
V:
	if u < 17 {
		goto W
	}
	m.StepsLeft = b - 1
	ez = Fn5033(m, 4, u, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bi = ez
	bj = u
X:
	bk = bj
	bl = bi
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto Z
	}
	D = l1
	L = bi
	N = bj
	aR = C
	al = C
	E = C
	aS = C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cp != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = D
	if E != 0 {
		goto ab
	}
	cE = al
ac:
	if u != 0 {
		goto ad
	}
	aY = cE
ae:
	if cn != 0 {
		goto af
	}
ag:
	cF = 0
	if cF < aY {
		goto ah
	}
	cG = cF
ai:
	bt = L
	cH = cG + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH - 1
	if cI == 0 {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 2 <= cJ {
		goto al
	}
	if cJ|E != 0 {
		bt = bt + 4
		cH = cI
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4525(m, 8482969, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
e:
	cZ = -2
	if L == e - -64 {
		bx = cZ
		goto s
	}
	c0 = cZ
am:
	m.StepsLeft = b - 1
	Fn4982(m, L)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bx = c0
s:
	m.G0 = e + 144
	if bx != 0 {
		goto an
	}
	eY = base.B2i32(x <= 0)
	if x <= 0 {
		goto ao
	}
	c9 = aQ - 1
ap:
	if x <= 0 {
		goto aq
	}
	da = aQ
ar:
	af = l1
	ar = da
	y = l0
	z = C
	P = C
	A = C
	ag = C
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if as == 0 {
		goto i
	}
	bz = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz
	if 5 <= uint32(as-9) {
		goto at
	}
au:
	a0 = y
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	db = e5 - 9
	if base.B2i32(23 < uint32(db))|base.B2i32(int32(1)<<(uint(db)%32)&8388639 == 0) != 0 {
		cf = ar
		cg = a0
		ch = z
		ci = P
		cj = A
		ck = ag
		goto m
	}
	a0 = a0 + 1
	goto av
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return aP
S:
	aQ = 256
	goto T
U:
	u = x
	goto V
W:
	bi = e - -64
	bj = 16
	goto X
a:
	m.StepsLeft = b
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bk = bk - 1
	bl = bl + 4
	goto Y
t:
	c2 = by + T<<2
	eV = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = eV + c3
	eW = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = eW
	L = by
	N = c1
	aR = am
	al = T + c3
	E = ac
	aS = aW
	goto h
u:
	if aX != 0 {
		D = cV
		aR = am
		al = T
		E = ac
		aS = aW
		goto h
	}
	if T < N {
		by = L
		c1 = N
		goto t
	}
	if ac != 0 {
		goto aw
	}
	ae = N + 16
ax:
	if e - -64 == L {
		goto ay
	}
	m.StepsLeft = b - 1
	eS = Fn5031(m, L, ae<<2)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bu = eS
az:
	if N < ae {
		goto aA
	}
	cY = N
aB:
	bv = cY - N
	bw = bu + N<<2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv != 0 {
		goto aD
	}
	by = bu
	c1 = ae
	goto t
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	cV = ad
	goto u
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(ao)
	m.StepsLeft = b - 1
	Fn4525(m, 9005851, e+32)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4525(m, 8643579, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto e
v:
	if cO&255 != 93 {
		goto aG
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eM == 0 {
		goto j
	}
	cQ = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cQ
	cR = ap
	cS = cQ
aH:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cT = eN
	ad = cS
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT&255 == 93 {
		goto aE
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cU != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	goto j
aK:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ap = aZ
	cO = eL
	cP = O
	goto v
w:
	cV = O
	goto u
aL:
	if base.B2i32(ao == 88)|base.B2i32(uint32(ao-68) < 2) != 0 {
		goto w
	}
	if ao != 91 {
		goto aF
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cL == 0 {
		goto j
	}
	aZ = O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aZ
	if cL != 94 {
		goto aK
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cM == 0 {
		goto j
	}
	cN = O + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cN
	ap = cN
	cO = cM
	cP = aZ
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8483084
	m.StepsLeft = b - 1
	Fn4525(m, 8524179, e+48)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto e
aM:
	m.StepsLeft = b - 1
	Fn4525(m, 8483131, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8707847
	m.StepsLeft = b - 1
	Fn4525(m, 8524179, e+16)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
aN:
	if am == 0 {
		goto aM
	}
	goto n
aa:
	bm = D + 1
	if cp != 37 {
		D = bm
		goto h
	}
	aT = D + 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bn == 37 {
		D = aT
		goto h
	}
	if bn == 42 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aT
	if 9 < uint32((bn-48)&255) {
		goto y
	}
	m.StepsLeft = b - 1
	ab = Fn23696(m, bm, e+136, 10)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+136))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eC != 36 {
		goto y
	}
	cr = bo + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cr
	if aS != 0 {
		goto x
	}
	cs = 0
	if base.B2i32(u != cs)&base.B2i32(u < ab)|base.B2i32(ab <= cs) != 0 {
		goto n
	}
	if u == 0 {
		goto aP
	}
	cu = E
aQ:
	bp = 1
	cv = 0
	aU = cr
	aV = bo + bp
	am = bp
	T = ab - bp
	ac = cu
	aW = cv
	aX = cv
z:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((cx-48)&255) <= 9 {
		goto aR
	}
	an = aU
	br = aV
	cz = cx
aS:
	cA = cz & 255
	switch cA - 104 {
	case 0, 4:
		goto A
	case 1, 2, 3:
		O = an
		bs = br
		goto B
	default:
	}
	if cA == 76 {
		goto A
	}
	O = an
	bs = br
B:
	cC = 0
	if base.B2i32(base.B2i32(u == cC)|aX == cC)&base.B2i32(u <= T) != 0 {
		goto aN
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	cD = ao - 99
	if base.B2i32(21 < uint32(cD))|base.B2i32(int32(1)<<(uint(cD)%32)&2431071 == 0) != 0 {
		goto aL
	}
	goto w
aO:
	cq = D + 3
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cq
	aU = cq
	aV = aT
	am = aR
	T = al
	ac = E
	aW = aS
	aX = 1
	goto z
y:
	if aR != 0 {
		goto x
	}
	cw = 0
	aU = aT
	aV = bm
	am = cw
	T = al
	ac = E
	aW = 1
	aX = cw
	goto z
aP:
	if 255 < uint32(ab) {
		goto n
	}
	if ab < E {
		goto aT
	}
	ct = ab
aU:
	cu = ct
	goto aQ
aT:
	ct = E
	goto aU
aR:
	m.StepsLeft = b - 1
	eD = Fn23696(m, aU-1, e+140, 10)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cy = bq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cy
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	an = cy
	br = bq
	cz = eF
	goto aS
A:
	cB = an + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cB
	O = cB
	bs = an
	goto B
ab:
	cE = E
	goto ac
ad:
	aY = u
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(cn))) = aY
	goto ag
ah:
	cG = aY
	goto ai
ak:
	cK = 0
	if L != e - -64 {
		c0 = cK
		goto am
	}
	bx = cK
	goto s
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8483023
	m.StepsLeft = b - 1
	Fn4525(m, 8524179, e)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto e
aG:
	cR = cP
	cS = ap
	goto aH
aJ:
	cT = cU
	ad = ad + 1
	goto aI
aw:
	ae = ac
	goto ax
ay:
	cW = 0
	m.StepsLeft = b - 1
	cX = Fn5033(m, ae, 4, cW)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aq = cW
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 64 {
		bu = cX
		goto az
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e - -64 + aq)))
	*(*int32)(unsafe.Add(a, uint32(aq+cX))) = eR
	aq = aq + 4
	goto aV
aA:
	cY = ae
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bv = bv - 1
	bw = bw + 4
	goto aC
an:
	m.StepsLeft = b - 1
	Fn1578(m, u, l4)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aP = -2
	goto g
ao:
	m.StepsLeft = b - 1
	eZ = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = eZ
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c5 = 0
	if c5 < c4 {
		goto aW
	}
	c6 = c5
aX:
	c7 = c6 + 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 - 1
	if c8 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	e2 = Fn4602(m, e1, c+16)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		c7 = c8
		goto aY
	}
	m.StepsLeft = b - 1
	Fn4713(m, l4)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aP = -1
	goto g
aW:
	c6 = c4
	goto aX
aZ:
	c9 = -1
	goto ap
aq:
	da = 0
	goto ar
i:
	cl = 0
	if x <= cl {
		aP = cl
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, l4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aP = cl
	goto g
a0:
	if base.B2i32(bh == 0)|ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1578(m, u, l4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aP = -1
	goto g
k:
	goto a0
m:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = f4
	ar = cf
	y = cg
	z = ch
	P = ci
	A = cj
	ag = ck
	goto as
C:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ew == 0 {
		goto a1
	}
	if ew != as {
		goto i
	}
	cf = ar
	cg = y + 1
	ch = z
	ci = P
	cj = A
	ck = ag
	goto m
a2:
	bA = af + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if a1 == 37 {
		goto C
	}
	if a1 == 42 {
		goto a3
	}
	dd = 0
	if 9 < uint32((a1-48)&255) {
		goto D
	}
	m.StepsLeft = b - 1
	e6 = Fn23696(m, bz, c+84, 10)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if e8 != 36 {
		goto D
	}
	de = bB + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = de
	a2 = de
	bC = bB + 1
	d = e6 + c9
	v = dd
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if uint32((df-48)&255) <= 9 {
		goto a4
	}
	a3 = df
	at = a2
	w = 0
a5:
	di = a3 & 255
	switch di - 104 {
	case 0, 4:
		goto a6
	case 1, 2, 3:
		a4 = a3
		ah = at
		goto F
	default:
	}
	if di != 76 {
		a4 = a3
		ah = at
		goto F
	}
a6:
	dj = at + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dj
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a4 = fc
	ah = dj
F:
	bD = a4 & 255
	switch bD - 91 {
	case 0:
		goto a7
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	case 8:
		goto a8
	case 9:
		goto G
	case 10, 11, 12:
		goto H
	case 14:
		goto a9
	case 19:
		goto ba
	case 20:
		goto bb
	case 24:
		dm = z
		dn = A
		goto I
	case 26:
		goto bc
	case 29:
		goto bd
	default:
	}
	switch bD - 68 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if bD != 88 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
bd:
	q = w
	i = 16
	t = v
	g = 105
	h = 538
c:
	dq = 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dr == 0 {
		bh = dq
		goto k
	}
	if t&1 != 0 {
		f = y
		goto o
	}
	ds = dr
	a5 = y
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = ds & 255
	switch dt {
	case 0:
		bh = dq
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = a5
		goto o
	case 9, 10, 11, 12, 13:
		goto bf
	default:
	}
	if dt != 32 {
		f = a5
		goto o
	}
bf:
	du = a5 + 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ds = fh
	a5 = du
	goto be
at:
	if as == 37 {
		goto a2
	}
	if as != 32 {
		goto C
	}
	goto au
a3:
	dc = af + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dc
	a2 = dc
	bC = bA
	d = ar
	v = 2
	goto E
D:
	a2 = bA
	bC = bz
	d = ar
	v = dd
	goto E
a4:
	m.StepsLeft = b - 1
	e9 = Fn23696(m, a2-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dh
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	a3 = fb
	at = dh
	w = e9
	goto a5
b:
	cf = k
	cg = l
	ch = n
	ci = o
	cj = p
	ck = ag + 1
	goto m
a7:
	q = w
	i = z
	t = v | 1
	g = 91
	h = A
	goto c
a8:
	do = 1
	if uint32(w) <= uint32(do) {
		goto bg
	}
	dp = w
bh:
	q = dp
	i = z
	t = v | 1
	g = 115
	h = A
	goto c
I:
	q = w
	i = dm
	t = v
	g = a4
	h = dn
	goto c
a9:
	dm = 0
	dn = 538
	goto I
H:
	q = w
	i = z
	t = v
	g = 102
	h = A
	goto c
bc:
	q = w
	i = 10
	t = v | 4
	g = 105
	h = 539
	goto c
bb:
	q = w
	i = 8
	t = v
	g = 105
	h = 538
	goto c
G:
	q = w
	i = 10
	t = v
	g = 105
	h = 538
	goto c
ba:
	if a1 == 42 {
		k = d
		l = y
		n = z
		o = P
		p = A
		goto b
	}
	dk = 0
	dl = base.B2i32(x <= dk)
	if base.B2i32(dl == dk)&base.B2i32(l2 <= d) != 0 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
	if dl == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn748(m, l4, d, y-l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
J:
	k = d + 1
	l = y
	n = z
	o = P
	p = A
	goto b
bi:
	au = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if fd != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4699(m, au+8)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = y - l0
	goto J
bj:
	m.StepsLeft = b - 1
	Fn797(m, au, y-l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto J
bg:
	dp = do
	goto bh
o:
	bE = g & 255
	switch bE - 99 {
	case 0:
		goto bk
	case 1, 2, 4, 5:
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	case 3:
		goto bl
	case 6:
		goto bm
	default:
	}
	if bE == 91 {
		goto bn
	}
	if bE != 115 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	if q != 0 {
		goto bo
	}
	bF = -1
bp:
	bG = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = bG + f
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dx = dw - 9
	if int32(1)<<(uint(dx)%32)&8388639 != 0 {
		goto br
	}
	dy = 0
bs:
	if dy|base.B2i32(dw == 0) != 0 {
		av = dv
		goto bt
	}
	dz = bG + 1
	if bF != dz {
		bG = dz
		goto bq
	}
	av = f + bF
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	if t&2 != 0 {
		bg = d
		goto p
	}
	dA = 0
	dB = base.B2i32(x <= dA)
	if base.B2i32(dB == dA)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if dB == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn752(m, l4, d, f, av-f)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
K:
	bg = d + 1
p:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = bg
	l = f3
	n = i
	o = g
	p = h
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bX != 94 {
		goto bv
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	W = ah + 1
	a8 = fL
bw:
	if q != 0 {
		goto bx
	}
	bY = -1
by:
	d2 = W + 2
	a9 = W + 1
	fM = base.B2i32(a8&255 == 93)
	if a8&255 == 93 {
		goto bz
	}
	bZ = a9
bA:
	if a8&255 == 93 {
		goto bB
	}
	d3 = W
bC:
	b1 = bZ
	b2 = d3
	b3 = 0
	b5 = bZ + (W ^ -1)
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d5 != 45 {
		goto bE
	}
	d8 = aI + 1
bF:
	d9 = 1
	b1 = b0 + d9
	b2 = b0
	b3 = d8
	b5 = b4 + d9
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
	goto bD
L:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bh = base.B2i32(fK == 0)
	goto k
bm:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dO)
	if uint32(q+-64) < 4294967233 {
		goto bG
	}
	dP = q
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	V = dO
	r = t | 112
	j = i
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + V
	I = c + 16 + V
	if V == dP {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bN - 43 {
	case 0, 2:
		goto bJ
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		J = I
		F = r
		G = Q
		s = j
		goto d
	case 5:
		goto bK
	case 6, 7, 8, 9, 10, 11, 12:
		goto bL
	case 13, 14:
		goto bM
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto bN
	case 45:
		goto bO
	default:
	}
	if bN != 120 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
bO:
	if base.B2i32(r&128 == 0)|base.B2i32(V != 1) != 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = 16
	S = r & -129
f:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bN)
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I + bQ
	bR = V + bQ
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(V+f+bQ))))
	if fv != 0 {
		V = bR
		r = S
		j = R
		goto bI
	}
	J = c + 16 + bR
	F = S
	G = bR + f
	s = R
d:
	if F&32 != 0 {
		d1 = G
		goto L
	}
	bS = J - 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw|32 != 120 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bS
	dT = bS
	H = G - 1
bQ:
	if F&2 != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(bT)
	bU = c + 16
	m.StepsLeft = b - 1
	aD = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, bU, bT, s)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dU = 0
	if base.B2i32(F&4 == bT)|base.B2i32(dU <= aD) == dU {
		goto bR
	}
	dZ = 0
	d0 = base.B2i32(x <= dZ)
	if base.B2i32(d0 == dZ)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bW = d + 1
	if d0 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn748(m, l4, d, aD)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bl:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dD)
	if uint32(q+-64) < 4294967233 {
		goto bT
	}
	dE = q
bU:
	dF = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dF
	ai = dD
	B = t | 816
	bH = dF
	bI = f
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == ai {
		goto l
	}
	a6 = c + 16 + ai
	bJ = ai + f
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	switch bK - 43 {
	case 0, 2:
		goto bW
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		aj = a6
		ak = B
		U = bJ
		goto q
	case 3:
		goto bX
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bY
	case 26:
		goto bZ
	default:
	}
	if bK != 101 {
		aj = a6
		ak = B
		U = bJ
		goto q
	}
bZ:
	if B&544 != 512 {
		goto l
	}
	az = B&-817 | 48
r:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(bK)
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a6 + aA
	dG = ai + aA
	dH = bI + aA
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ai+f+aA))))
	if fo != 0 {
		ai = dG
		B = az
		bH = bH + aA
		bI = dH
		goto bV
	}
	aj = c + 16 + dG
	ak = az
	U = dH
q:
	if ak&32 == 0 {
		goto b0
	}
	if ak&512 != 0 {
		d1 = U
		goto L
	}
	dI = 1
	bL = aj - dI
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bL
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fp|32 == 101 {
		bM = bL
		aB = U - dI
		goto M
	}
	dJ = 2
	dK = aj - dJ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dK
	bM = dK
	aB = U - dJ
M:
	if ak&2 != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dL)
	m.StepsLeft = b - 1
	cm = Fn305(m, c+16, dL)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dM = 0
	dN = base.B2i32(x <= dM)
	if base.B2i32(dN == dM)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	if dN == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn750(m, l4, d, cm)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
N:
	k = d + 1
	l = aB
	n = i
	o = g
	p = h
	goto b
bo:
	bF = q
	goto bp
br:
	dy = base.B2i32(uint32(dx) <= 23)
	goto bs
bu:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if fi != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn4699(m, aw+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ax = av - f
	m.StepsLeft = b - 1
	ay = Fn5030(m, ax&-8+24)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 94489280513
	dC = ay + 16
	if ax != 0 {
		goto b3
	}
b4:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+dC))) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ay
	goto K
b2:
	m.StepsLeft = b - 1
	Fn802(m, aw, f, av-f)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto K
b3:
	base.MemoryCopy(m, dC, f, ax)
	goto b4
bT:
	dE = 63
	goto bU
l:
	aj = bH
	ak = B
	U = bI
	goto q
bX:
	if B&256 == 0 {
		goto l
	}
	az = B & -273
	goto r
bW:
	if B&16 == 0 {
		goto l
	}
	az = B & -17
	goto r
bY:
	az = B & -49
	goto r
b0:
	bM = aj
	aB = U
	goto M
b1:
	aC = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if fr != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn4699(m, aC+8)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aC)+8)) = cm
	goto N
b5:
	m.StepsLeft = b - 1
	Fn798(m, aC, cm)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto N
bG:
	dP = 63
	goto bH
bJ:
	if r&16 == 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -17
	goto f
bN:
	if j < 11 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -177
	goto f
bM:
	if j != 0 {
		goto b6
	}
	bP = 10
b7:
	if bP < 9 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = bP
	S = r & -177
	goto f
bL:
	if j != 0 {
		goto b8
	}
	dS = 10
b9:
	R = dS
	S = r & -177
	goto f
bK:
	dQ = r | 128
	if j == 16 {
		goto ca
	}
	dR = r
cb:
	if j != 0 {
		goto cc
	}
	a7 = dQ
cd:
	if j != 0 {
		goto ce
	}
	bO = 8
cf:
	if a7&64 != 0 {
		R = bO
		S = a7 & -113
		goto f
	}
	R = bO
	S = a7 & -241
	goto f
ca:
	dR = dQ
	goto cb
cc:
	a7 = dR
	goto cd
ce:
	bO = j
	goto cf
b8:
	dS = j
	goto b9
b6:
	bP = j
	goto b7
bP:
	dT = J
	H = G
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	m.StepsLeft = b - 1
	fy = Fn903(m, bU, 64, 8419325, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dV = 0
	dW = base.B2i32(x <= dV)
	if base.B2i32(dW == dV)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bV = d + 1
	if dW == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn751(m, l4, d, c+16)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
cg:
	aE = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if fA != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn4699(m, aE+8)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dX = c + 16
	m.StepsLeft = b - 1
	aF = Fn23713(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn5030(m, aF&-8+24)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	dY = aG + 16
	if aF != 0 {
		goto ci
	}
cj:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+dY))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aG
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ch:
	m.StepsLeft = b - 1
	Fn801(m, aE, bU)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ci:
	base.MemoryCopy(m, dY, dX, aF)
	goto cj
bS:
	aH = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fG = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if fG != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4699(m, aH+8)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aD
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
ck:
	m.StepsLeft = b - 1
	Fn797(m, aH, aD)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bv:
	W = ah
	a8 = bX
	goto bw
bx:
	bY = q
	goto by
bz:
	bZ = d2
	goto bA
bB:
	d3 = a9
	goto bC
O:
	K = ea
	b6 = eb
	X = 0
	Y = ec
	Z = ba
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if bb != 93 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	eh = 0
	if eh < X {
		goto cn
	}
	ei = eh
co:
	ej = 0
	if ej < K {
		goto cp
	}
	ek = ej
cq:
	aL = f
	el = bY
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if be == 0 {
		aa = aL
		goto P
	}
	cb = ek
	cc = aJ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == 0 {
		goto ct
	}
	ce = 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fU != be&255 {
		cb = cb - ce
		cc = cc + ce
		goto cs
	}
	en = ce
cu:
	eo = en
	ep = 0
cv:
	if bX == 94 {
		goto cw
	}
	eq = eo
cx:
	if eq == 0 {
		aa = aL
		goto P
	}
	er = 1
	es = el - er
	if es != 0 {
		aL = aL + er
		el = es
		goto cr
	}
	aa = f + bY
P:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	m.StepsLeft = b - 1
	Fn4982(m, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if aK != 0 {
		goto cy
	}
cz:
	if aa == f {
		goto i
	}
	if t&2 != 0 {
		bg = d
		goto p
	}
	et = 0
	eu = base.B2i32(x <= et)
	if base.B2i32(eu == et)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if eu == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn752(m, l4, d, f, aa-f)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
Q:
	bg = d + 1
	goto p
cB:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(ba)
	ea = 1
	eb = a9
	ec = d2
	goto O
bE:
	if d5 != 93 {
		d8 = aI
		goto bF
	}
	d6 = 0
	m.StepsLeft = b - 1
	aJ = Fn5033(m, 1, b4, d6)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	d7 = 0
	if d7 < aI {
		goto cC
	}
	aK = d7
cD:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(ba == 93)|base.B2i32(ba == 45) != 0 {
		goto cB
	}
	ea = d6
	eb = W
	ec = a9
	goto O
cC:
	m.StepsLeft = b - 1
	fO = Fn5033(m, 2, aI, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aK = fO
	goto cD
cm:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if bc == 45 {
		goto cE
	}
	if bb == 45 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(K+aJ))) = uint8(bb)
	eg = K + 1
cG:
	b8 = eg
	b9 = X
	ca = Z
	bd = Y
R:
	K = b8
	b6 = bd
	X = b9
	Y = bd + 1
	Z = ca
	goto cl
cE:
	b8 = K
	b9 = X
	ca = bb
	bd = Y
	goto R
cF:
	if bc == 93 {
		goto cH
	}
	b7 = aK + X<<1
	if base.I32_extend8_s(Z) < bc {
		goto cI
	}
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(bc)
	ee = Z
cJ:
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(ee)
	ef = 1
	b8 = K
	b9 = X + ef
	ca = Z
	bd = Y + ef
	goto R
cH:
	ed = K + aJ
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(Z)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint8)(unsafe.Add(a, uint32(ed+1))) = uint8(fQ)
	eg = K + 2
	goto cG
cI:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(Z)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ee = fR
	goto cJ
cn:
	ei = X
	goto co
cp:
	ek = K
	goto cq
ct:
	bf = aK
	cd = ei
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto cL
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if fS <= be {
		goto cM
	}
cN:
	bf = bf + 2
	cd = cd - 1
	goto cK
cL:
	eo = 0
	ep = 1
	goto cv
cM:
	em = 1
	fT = int32(*(*int8)(unsafe.Add(a, uint32(bf+em))))
	if be <= fT {
		en = em
		goto cu
	}
	goto cN
cw:
	eq = ep
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4982(m, aK)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto cz
cA:
	aM = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if fX != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn4699(m, aM+8)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aN = aa - f
	m.StepsLeft = b - 1
	aO = Fn5030(m, aN&-8+24)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ev = aO + 16
	if aN != 0 {
		goto cP
	}
cQ:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+ev))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aO
	goto Q
cO:
	m.StepsLeft = b - 1
	Fn802(m, aM, f, aa-f)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto Q
cP:
	base.MemoryCopy(m, ev, f, aN)
	goto cQ
a1:
	bh = 1
	goto k
}
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h8, d1, d, d2, c, x, y, d3, h9, ia, ib, ic, d4, aY, d5, aZ int32
	var a0, d6, id, d7, H, a1, ie, a2, d8, a3, a4, d9, ig, ea, I, ih int32
	var a5, eb, a6, a7, ec, ii, ed, J, ij, a8, ee, a9, ba, ef, ik, eg int32
	var K, il, im, in, eh, f, ei, ej, bb, ek, bc, bd, el, io, em, L int32
	var be, en, bf, bg, eo, ip, ep, N, bh, eq, bi, bj, er, iq, es, O int32
	var bk, et, bl, bm, eu, ir, ev, P, bn, ew, bo, bp, ex, is, ey, Q int32
	var bq, ez, br, bs, eA, it, eB, R, bt, eC, bu, bv, eD, iu, eE, S int32
	var bw, eF, bx, by, eG, iv, eH, T, iw, ix, iy, bz, eI, bA, bB, eJ int32
	var iz, eK, U, bC, eL, bD, bE, eM, iA, eN, V, bF, eO, bG, bH, eP int32
	var iB, eQ, W, iC, iD, iE, bI, eR, bJ, bK, eS, iF, eT, X, bL, eU int32
	var bM, bN, eV, iG, eW, Y, bO, eX, bP, bQ, eY, iH, eZ, Z, iI, iJ int32
	var iK, bR, e0, bS, bT, e1, iL, e2, aa, bU, e3, bV, bW, e4, iM, e5 int32
	var ab, bX, e6, bY, bZ, e7, iN, e8, ac, iO, iP, iQ, b0, e9, b1, b2 int32
	var fa, iR, fb, ad, iS, iT, t, iU, iV, ae, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, b3, fc, b4, b5, fd, i8, fe, af, i9, ja int32
	var jb, b6, ff, b7, b8, fg, jc, fh, ag, fi, jd, fj, b9, ah, je, fk int32
	var jf, g, o, jg, fl, jh, ji, jj, ai, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, z, jz, n, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, fm, ca, fn, jN, jO, cb, cc, cd int32
	var fo, jP, fp, A, fq, jQ, fr, jR, q, jS, fs, jT, jU, j, jV, ft int32
	var fu, jW, fv, jX, jY, jZ, j0, j1, j2, j3, fw, aj, j4, fx, ak, j5 int32
	var j6, j7, j8, fy, j9, ce, ka, fz, fA, kb, fB, kc, kd, ke, cf, fC int32
	var kf, fD, cg, kg, fE, fF, kh, fG, ki, kj, kk, kl, fH, ch, fI, al int32
	var km, fJ, ci, kn, ko, kp, am, fK, fL, fM, kq, fN, kr, ks, kt, ku int32
	var cj, fO, ck, cl, fP, kv, fQ, an, B, kw, fR, kx, ky, C, kz, i int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, fS, kK, fT, cm, ao, kL int32
	var fU, kM, u, kN, fV, cn, fW, kO, kP, co, cp, cq, fX, kQ, fY, D int32
	var fZ, kR, cr, kS, p, kT, f0, kU, kV, k, kW, cs, f1, kX, f2, kY int32
	var kZ, k0, k1, k2, k3, k4, f3, ap, k5, f4, aq, k6, k7, k8, k9, f5 int32
	var la, ct, lb, cu, f6, lc, f7, ld, le, lf, cv, cw, lg, cx, lh, li int32
	var lj, f8, cy, lk, cz, f9, ll, ga, lm, ln, lo, lp, gb, ar, cA, gc int32
	var as, lq, gd, cB, lr, ls, lt, at, ge, gf, gg, lu, gh, gi, au, lv int32
	var gj, r, gk, lw, lx, ly, cC, gl, cD, cE, gm, lz, gn, av, lA, cF int32
	var gp, cG, cH, gq, lB, gr, aw, gs, lC, gt, h, lD, lE, cI, gu, cJ int32
	var cK, gv, lF, gw, ax, gx, cL, gy, cM, cN, gz, lG, gA, ay, lH, gB int32
	var lI, cO, gC, cP, cQ, gD, lJ, gE, az, lK, cR, gF, cS, cT, gG, lL int32
	var gH, aA, s, lM, lN, lO, lP, lQ, lR, gI, aB, gJ, lS, gK, gL, v int32
	var gM, gN, cU, gO, lT, E, aC, cV, cW, cX, gP, lU, gQ, gR, gS, cY int32
	var lV, lW, lX, lY, lZ, l2, l3, l4, l5, cZ, gT, c0, c1, gU, l6, gV int32
	var aD, l7, c2, gW, c3, c4, gX, l8, gY, aE, gZ, c5, g0, g1, l, l9 int32
	var ma, mb, mc, md, me, mf, c6, g2, c7, c8, g3, mg, g4, aF, c9, g5 int32
	var da, db, g6, mh, g7, aG, F, mi, mj, mk, ml, G, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, mv, g8, mw, g9, mx, aH, dc, my, mz, mA, dd int32
	var mB, mC, mD, mE, mF, de, ha, df, dg, hb, mG, hc, aI, mH, mI, dh int32
	var hd, di, dj, he, mJ, hf, aJ, dk, hg, dl, dm, hh, mK, hi, aK, dn int32
	var hj, do, dp, hk, mL, hl, aL, mM, mN, hm, aM, mO, dq, mP, mQ, mR int32
	var mS, mT, dr, hn, ds, dt, ho, mU, hp, aN, hq, hr, mV, du, hs, dv int32
	var dw, ht, mW, hu, aO, mX, hv, dx, hw, dy, dz, hx, mY, hy, aP, mZ int32
	var dA, hz, dB, dC, hA, m0, hB, aQ, hC, hD, m1, hE, m2, hF, dD, m3 int32
	var dE, m4, dF, hG, dG, dH, hH, m5, hI, aR, m6, dI, hJ, dJ, dK, hK int32
	var m7, hL, aS, hM, m8, m9, na, dL, hN, dM, dN, hO, nb, hP, aT, dO int32
	var nc, dP, nd, ne, hQ, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, dQ, hR, dR, dS, hS, nt, hT, aU, nu, hU, nv, dT, hV int32
	var dU, dV, hW, nw, hX, aV, aW, nx, hY, w, hZ, ny, nz, nA, nB, h0 int32
	var nC, nD, nE, nF, nG, h1, h2, dW, h3, aX, dX, h4, nH, nI, nJ, nK int32
	var nL, e, dY, h5, dZ, h6, nM, nN int32
	var d0, h7 int64
	_, _, _, _, _, _, _, _, _, _ = j7, k8, mo, mt, mC, mH, mQ, m8, nj, nA
	h8 = m.G0
	d1 = h8 - 16
	m.G0 = d1
	d = l0
	d2 = l1
	c = l1
	x = 0
	y = d1
	d3 = l0 + 120
	h9 = l0 + 104
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto aN
	}
aO:
	ic = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch ic - 1 {
	case 0:
		goto aP
	default:
		e = c
	case 2, 3:
		goto aQ
	}
b:
	dY = c
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(dY)+24))
	if h5 != 0 {
		c = h5
		x = e
		goto ap
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(dY)+20))
	if d2 != dZ {
		goto aS
	}
	h6 = 0
aT:
	if h6 != 0 {
		dY = dZ
		goto aR
	}
	if e != 0 {
		goto aU
	}
aq:
	m.G0 = y + 16
	m.StepsLeft = a
	return
aN:
	m.StepsLeft = a - 1
	Fn5482(m, x)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5443(m, x)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib == 0 {
		goto aO
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1032, 9029264, n, 0)
	b = m.M
	a = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if g != 0 {
		goto aV
	}
aW:
	nK = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[nK].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	e = c
	goto b
ar:
	dX = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if dX == 0 {
		e = aX
		goto b
	}
	h4 = *(*int32)(unsafe.Add(b, uint32(dX)+4))
	if base.B2i32(17 < uint32(h4))|base.B2i32(int32(1)<<(uint(h4)%32)&131168 == 0) != 0 {
		c = dX
		x = aX
		goto ap
	}
	e = aX
	goto b
k:
	aX = 0
	goto ar
d:
	dT = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hV = 8417087
	if dT == hV {
		goto aX
	}
	if dT == 0 {
		goto aY
	}
	dU = dT
	dV = hV
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hW = int32(*(*uint8)(unsafe.Add(b, uint32(dU))))
	nw = int32(*(*uint8)(unsafe.Add(b, uint32(dV))))
	if hW != nw {
		goto a0
	}
	hX = 1
	if hW != 0 {
		dU = dU + hX
		dV = dV + hX
		goto aZ
	}
	aV = 1
l:
	if aV == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aW = Fn5518(m, c, 8489371)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if hY != 0 {
		goto a1
	}
a2:
	if aW != 0 {
		goto a3
	}
a4:
	h1 = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if h1 == 0 {
		e = c
		goto b
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if h2 == 0 {
		e = c
		goto b
	}
	dW = h2 + 48
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h3 = *(*int32)(unsafe.Add(b, uint32(dW)))
	if h3 != 0 {
		dW = h3
		goto a5
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(dW))) = h1
	e = c
	goto b
m:
	dL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hN = 8696541
	if dL == hN {
		goto a6
	}
	if dL == 0 {
		goto a7
	}
	dM = dL
	dN = hN
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hO = int32(*(*uint8)(unsafe.Add(b, uint32(dM))))
	nb = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	if hO != nb {
		goto a9
	}
	hP = 1
	if hO != 0 {
		dM = dM + hP
		dN = dN + hP
		goto a8
	}
	aT = 1
n:
	if aT == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dO = Fn5489(m, c)
	b = m.M
	a = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if dO == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dP = Fn5431(m, dO, y+12)
	b = m.M
	a = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if dP != 0 {
		goto ba
	}
bb:
	nr = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[nr].(func(*base.Module, int32))(m, dO)
	b = m.M
	a = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
as:
	dQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hR = 8696914
	if dQ == hR {
		goto bc
	}
	if dQ == 0 {
		goto bd
	}
	dR = dQ
	dS = hR
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hS = int32(*(*uint8)(unsafe.Add(b, uint32(dR))))
	nt = int32(*(*uint8)(unsafe.Add(b, uint32(dS))))
	if hS != nt {
		goto bf
	}
	hT = 1
	if hS != 0 {
		dR = dR + hT
		dS = dS + hT
		goto be
	}
	aU = 1
o:
	if aU == 0 {
		goto d
	}
	nu = int32(*(*uint8)(unsafe.Add(b, uint32(d)+33)))
	if nu&2 == 0 {
		goto d
	}
	hU = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1085, 9024466, hU, hU)
	b = m.M
	a = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = a - 1
	Fn5737(m, d, c)
	b = m.M
	a = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mV
	e = 0
	goto b
au:
	m.StepsLeft = a - 1
	m8 = Fn5522(m, c, 8489371, 9059171)
	b = m.M
	a = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto m
aQ:
	hF = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if hF == 0 {
		goto av
	}
	dD = hF
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m3 = int32(*(*uint8)(unsafe.Add(b, uint32(dD))))
	switch m3 {
	case 0:
		goto av
	default:
		goto k
	case 9, 10, 13, 32:
		goto bh
	}
aP:
	d4 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if d4 != 0 {
		goto bi
	}
bj:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if a1 == 0 {
		e = c
		goto b
	}
	ie = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	if ie != 1 {
		e = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	d8 = 8696541
	if a2 == d8 {
		goto bk
	}
	if a2 == 0 {
		goto bl
	}
	a3 = a2
	a4 = d8
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if d9 != ig {
		goto bn
	}
	ea = 1
	if d9 != 0 {
		a3 = a3 + ea
		a4 = a4 + ea
		goto bm
	}
	I = 1
p:
	if I != 0 {
		goto aw
	}
	ih = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(b, uint32(ih)+8))
	eb = 8663963
	if a5 == eb {
		goto bo
	}
	if a5 == 0 {
		goto bp
	}
	a6 = a5
	a7 = eb
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	ii = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if ec != ii {
		goto br
	}
	ed = 1
	if ec != 0 {
		a6 = a6 + ed
		a7 = a7 + ed
		goto bq
	}
	J = 1
q:
	if J != 0 {
		goto aw
	}
	ij = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(b, uint32(ij)+8))
	ee = 8610534
	if a8 == ee {
		goto bs
	}
	if a8 == 0 {
		goto bt
	}
	a9 = a8
	ba = ee
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	ik = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if ef != ik {
		goto bv
	}
	eg = 1
	if ef != 0 {
		a9 = a9 + eg
		ba = ba + eg
		goto bu
	}
	K = 1
r:
	if K == 0 {
		e = c
		goto b
	}
aw:
	il = *(*int32)(unsafe.Add(b, uint32(c)+20))
	im = *(*int32)(unsafe.Add(b, uint32(il)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1035, 9024808, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	e = c
	goto b
bw:
	eh = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if eh != 0 {
		goto bx
	}
by:
	b6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ff = 8654621
	if b6 == ff {
		goto bz
	}
	if b6 == 0 {
		goto bA
	}
	b7 = b6
	b8 = ff
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	jc = int32(*(*uint8)(unsafe.Add(b, uint32(b8))))
	if fg != jc {
		goto bC
	}
	fh = 1
	if fg != 0 {
		b7 = b7 + fh
		b8 = b8 + fh
		goto bB
	}
	ag = 1
s:
	if ag != 0 {
		goto bD
	}
	cj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	fO = 8711452
	if cj == fO {
		goto bE
	}
	if cj == 0 {
		goto bF
	}
	ck = cj
	cl = fO
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	kv = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if fP != kv {
		goto bH
	}
	fQ = 1
	if fP != 0 {
		ck = ck + fQ
		cl = cl + fQ
		goto bG
	}
	an = 1
t:
	if an != 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g2 = 8444999
	if c6 == g2 {
		goto bJ
	}
	if c6 == 0 {
		goto bK
	}
	c7 = c6
	c8 = g2
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g3 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	mg = int32(*(*uint8)(unsafe.Add(b, uint32(c8))))
	if g3 != mg {
		goto bM
	}
	g4 = 1
	if g3 != 0 {
		c7 = c7 + g4
		c8 = c8 + g4
		goto bL
	}
	aF = 1
u:
	if aF == 0 {
		goto bN
	}
bO:
	m.StepsLeft = a - 1
	F = Fn5518(m, c, 8696541)
	b = m.M
	a = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if mj != 0 {
		goto bP
	}
	mv = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	g8 = Fn5474(m, c, mv, 8696541, F)
	b = m.M
	a = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if g8 != 0 {
		aH = g8
		dc = 0
		goto ax
	}
bQ:
	g9 = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1008, 9023285, F, g9)
	b = m.M
	a = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	aH = g9
	dc = 1
ax:
	m.StepsLeft = a - 1
	Fn5521(m, c, 8696541)
	b = m.M
	a = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[mz].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dd = Fn5518(m, c, 8489371)
	b = m.M
	a = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if dd != 0 {
		goto bR
	}
	de = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ha = 8665854
	if de == ha {
		goto bS
	}
	if de == 0 {
		goto bT
	}
	df = de
	dg = ha
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hb = int32(*(*uint8)(unsafe.Add(b, uint32(df))))
	mG = int32(*(*uint8)(unsafe.Add(b, uint32(dg))))
	if hb != mG {
		goto bV
	}
	hc = 1
	if hb != 0 {
		df = df + hc
		dg = dg + hc
		goto bU
	}
	aI = 1
v:
	if aI == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	mH = Fn5522(m, aH, 8489371, 9059171)
	b = m.M
	a = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto d
bi:
	aY = *(*int32)(unsafe.Add(b, uint32(d4)+8))
	d5 = 8958035
	if aY == d5 {
		goto bW
	}
	if aY == 0 {
		goto bX
	}
	aZ = aY
	a0 = d5
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	id = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if d6 != id {
		goto bZ
	}
	d7 = 1
	if d6 != 0 {
		aZ = aZ + d7
		a0 = a0 + d7
		goto bY
	}
	H = 1
w:
	if H != 0 {
		goto bw
	}
	goto bj
bW:
	H = 1
	goto w
bX:
	H = 0
	goto w
bZ:
	H = 0
	goto w
bk:
	I = 1
	goto p
bl:
	I = 0
	goto p
bn:
	I = 0
	goto p
bo:
	J = 1
	goto q
bp:
	J = 0
	goto q
br:
	J = 0
	goto q
bs:
	K = 1
	goto r
bt:
	K = 0
	goto r
bv:
	K = 0
	goto r
bx:
	f = eh
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ei = *(*int32)(unsafe.Add(b, uint32(f)+24))
	ej = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if ej != 0 {
		goto b1
	}
b2:
	be = *(*int32)(unsafe.Add(b, uint32(f)+8))
	en = 8696541
	if be == en {
		goto b3
	}
	if be == 0 {
		goto b4
	}
	bf = be
	bg = en
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	ip = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if eo != ip {
		goto b6
	}
	ep = 1
	if eo != 0 {
		bf = bf + ep
		bg = bg + ep
		goto b5
	}
	N = 1
x:
	if N != 0 {
		goto b7
	}
	bz = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eI = 8686675
	if bz == eI {
		goto b8
	}
	if bz == 0 {
		goto b9
	}
	bA = bz
	bB = eI
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if eJ != iz {
		goto cb
	}
	eK = 1
	if eJ != 0 {
		bA = bA + eK
		bB = bB + eK
		goto ca
	}
	U = 1
y:
	if U != 0 {
		goto cc
	}
	bI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eR = 8654498
	if bI == eR {
		goto cd
	}
	if bI == 0 {
		goto ce
	}
	bJ = bI
	bK = eR
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	iF = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	if eS != iF {
		goto cg
	}
	eT = 1
	if eS != 0 {
		bJ = bJ + eT
		bK = bK + eT
		goto cf
	}
	X = 1
z:
	if X != 0 {
		goto ch
	}
	bR = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e0 = 8690459
	if bR == e0 {
		goto ci
	}
	if bR == 0 {
		goto cj
	}
	bS = bR
	bT = e0
ck:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	iL = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if e1 != iL {
		goto cl
	}
	e2 = 1
	if e1 != 0 {
		bS = bS + e2
		bT = bT + e2
		goto ck
	}
	aa = 1
A:
	if aa != 0 {
		goto cm
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e9 = 8397689
	if b0 == e9 {
		goto cn
	}
	if b0 == 0 {
		goto co
	}
	b1 = b0
	b2 = e9
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	iR = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if fa != iR {
		goto cq
	}
	fb = 1
	if fa != 0 {
		b1 = b1 + fb
		b2 = b2 + fb
		goto cp
	}
	ad = 1
B:
	if ad != 0 {
		goto cr
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	fc = 8489371
	if b3 == fc {
		goto cs
	}
	if b3 == 0 {
		goto ct
	}
	b4 = b3
	b5 = fc
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	i8 = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if fd != i8 {
		goto cv
	}
	fe = 1
	if fd != 0 {
		b4 = b4 + fe
		b5 = b5 + fe
		goto cu
	}
	af = 1
C:
	if af != 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ja = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1113, 9028494, i9, ja)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
c:
	if ei != 0 {
		f = ei
		goto b0
	}
	goto by
b1:
	bb = *(*int32)(unsafe.Add(b, uint32(ej)+8))
	ek = 8958035
	if bb == ek {
		goto cw
	}
	if bb == 0 {
		goto cx
	}
	bc = bb
	bd = ek
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	el = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	io = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if el != io {
		goto cz
	}
	em = 1
	if el != 0 {
		bc = bc + em
		bd = bd + em
		goto cy
	}
	L = 1
D:
	if L == 0 {
		goto c
	}
	goto b2
cw:
	L = 1
	goto D
cx:
	L = 0
	goto D
cz:
	L = 0
	goto D
b3:
	N = 1
	goto x
b4:
	N = 0
	goto x
b6:
	N = 0
	goto x
b7:
	bh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eq = 8444999
	if bh == eq {
		goto cA
	}
	if bh == 0 {
		goto cB
	}
	bi = bh
	bj = eq
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	iq = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if er != iq {
		goto cD
	}
	es = 1
	if er != 0 {
		bi = bi + es
		bj = bj + es
		goto cC
	}
	O = 1
E:
	if O != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	et = 8665854
	if bk == et {
		goto cE
	}
	if bk == 0 {
		goto cF
	}
	bl = bk
	bm = et
cG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	ir = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if eu != ir {
		goto cH
	}
	ev = 1
	if eu != 0 {
		bl = bl + ev
		bm = bm + ev
		goto cG
	}
	P = 1
F:
	if P != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ew = 8654559
	if bn == ew {
		goto cI
	}
	if bn == 0 {
		goto cJ
	}
	bo = bn
	bp = ew
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	is = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	if ex != is {
		goto cL
	}
	ey = 1
	if ex != 0 {
		bo = bo + ey
		bp = bp + ey
		goto cK
	}
	Q = 1
G:
	if Q != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ez = 8654611
	if bq == ez {
		goto cM
	}
	if bq == 0 {
		goto cN
	}
	br = bq
	bs = ez
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	it = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if eA != it {
		goto cP
	}
	eB = 1
	if eA != 0 {
		br = br + eB
		bs = bs + eB
		goto cO
	}
	R = 1
H:
	if R != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eC = 8610534
	if bt == eC {
		goto cQ
	}
	if bt == 0 {
		goto cR
	}
	bu = bt
	bv = eC
cS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	iu = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if eD != iu {
		goto cT
	}
	eE = 1
	if eD != 0 {
		bu = bu + eE
		bv = bv + eE
		goto cS
	}
	S = 1
I:
	if S != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eF = 8690446
	if bw == eF {
		goto cU
	}
	if bw == 0 {
		goto cV
	}
	bx = bw
	by = eF
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	iv = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if eG != iv {
		goto cX
	}
	eH = 1
	if eG != 0 {
		bx = bx + eH
		by = by + eH
		goto cW
	}
	T = 1
J:
	if T != 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ix = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1034, 9028522, iw, ix)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto c
cA:
	O = 1
	goto E
cB:
	O = 0
	goto E
cD:
	O = 0
	goto E
cE:
	P = 1
	goto F
cF:
	P = 0
	goto F
cH:
	P = 0
	goto F
cI:
	Q = 1
	goto G
cJ:
	Q = 0
	goto G
cL:
	Q = 0
	goto G
cM:
	R = 1
	goto H
cN:
	R = 0
	goto H
cP:
	R = 0
	goto H
cQ:
	S = 1
	goto I
cR:
	S = 0
	goto I
cT:
	S = 0
	goto I
cU:
	T = 1
	goto J
cV:
	T = 0
	goto J
cX:
	T = 0
	goto J
b8:
	U = 1
	goto y
b9:
	U = 0
	goto y
cb:
	U = 0
	goto y
cc:
	bC = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eL = 8663963
	if bC == eL {
		goto cY
	}
	if bC == 0 {
		goto cZ
	}
	bD = bC
	bE = eL
c0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	iA = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if eM != iA {
		goto c1
	}
	eN = 1
	if eM != 0 {
		bD = bD + eN
		bE = bE + eN
		goto c0
	}
	V = 1
K:
	if V != 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eO = 8802967
	if bF == eO {
		goto c2
	}
	if bF == 0 {
		goto c3
	}
	bG = bF
	bH = eO
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	iB = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if eP != iB {
		goto c5
	}
	eQ = 1
	if eP != 0 {
		bG = bG + eQ
		bH = bH + eQ
		goto c4
	}
	W = 1
L:
	if W != 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iD = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1034, 9028522, iC, iD)
	b = m.M
	a = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto c
cY:
	V = 1
	goto K
cZ:
	V = 0
	goto K
c1:
	V = 0
	goto K
c2:
	W = 1
	goto L
c3:
	W = 0
	goto L
c5:
	W = 0
	goto L
cd:
	X = 1
	goto z
ce:
	X = 0
	goto z
cg:
	X = 0
	goto z
ch:
	bL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eU = 8654621
	if bL == eU {
		goto c6
	}
	if bL == 0 {
		goto c7
	}
	bM = bL
	bN = eU
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	iG = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	if eV != iG {
		goto c9
	}
	eW = 1
	if eV != 0 {
		bM = bM + eW
		bN = bN + eW
		goto c8
	}
	Y = 1
M:
	if Y != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eX = 8711452
	if bO == eX {
		goto da
	}
	if bO == 0 {
		goto db
	}
	bP = bO
	bQ = eX
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	iH = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if eY != iH {
		goto dd
	}
	eZ = 1
	if eY != 0 {
		bP = bP + eZ
		bQ = bQ + eZ
		goto dc
	}
	Z = 1
N:
	if Z != 0 {
		goto c
	}
	iI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iJ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1034, 9028522, iI, iJ)
	b = m.M
	a = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto c
c6:
	Y = 1
	goto M
c7:
	Y = 0
	goto M
c9:
	Y = 0
	goto M
da:
	Z = 1
	goto N
db:
	Z = 0
	goto N
dd:
	Z = 0
	goto N
ci:
	aa = 1
	goto A
cj:
	aa = 0
	goto A
cl:
	aa = 0
	goto A
cm:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e3 = 8432405
	if bU == e3 {
		goto de
	}
	if bU == 0 {
		goto df
	}
	bV = bU
	bW = e3
dg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	iM = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if e4 != iM {
		goto dh
	}
	e5 = 1
	if e4 != 0 {
		bV = bV + e5
		bW = bW + e5
		goto dg
	}
	ab = 1
O:
	if ab != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e6 = 8690446
	if bX == e6 {
		goto di
	}
	if bX == 0 {
		goto dj
	}
	bY = bX
	bZ = e6
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if e7 != iN {
		goto dl
	}
	e8 = 1
	if e7 != 0 {
		bY = bY + e8
		bZ = bZ + e8
		goto dk
	}
	ac = 1
P:
	if ac != 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1034, 9028522, iO, iP)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto c
de:
	ab = 1
	goto O
df:
	ab = 0
	goto O
dh:
	ab = 0
	goto O
di:
	ac = 1
	goto P
dj:
	ac = 0
	goto P
dl:
	ac = 0
	goto P
cn:
	ad = 1
	goto B
co:
	ad = 0
	goto B
cq:
	ad = 0
	goto B
cr:
	iS = *(*int32)(unsafe.Add(b, uint32(c)+32))
	iT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	t = Fn5455(m, iS, iT, 1)
	b = m.M
	a = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	iV = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if iV == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	ae = Fn5211(m, t)
	b = m.M
	a = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if ae == 0 {
		goto dm
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(ae)))
	if iZ == 0 {
		goto dn
	}
do:
	i2 = *(*int32)(unsafe.Add(b, uint32(ae)+32))
	if i2 != 0 {
		goto dp
	}
dq:
	m.StepsLeft = a - 1
	Fn5200(m, ae)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
ay:
	i6 = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[i6].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto c
dm:
	iX = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1050, 9030210, iX, t)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto ay
dn:
	i0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1118, 9035292, i0, t)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto do
dp:
	i3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1117, 9042295, i3, t)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto dq
cs:
	af = 1
	goto C
ct:
	af = 0
	goto C
cv:
	af = 0
	goto C
bz:
	ag = 1
	goto s
bA:
	ag = 0
	goto s
bC:
	ag = 0
	goto s
bD:
	m.StepsLeft = a - 1
	fi = Fn5518(m, c, 8489371)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if fi != 0 {
		g = fi
		goto Q
	}
	fj = c
dr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = 0
	ah = *(*int32)(unsafe.Add(b, uint32(fj)+20))
	if ah == b9 {
		g = b9
		goto Q
	}
	je = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	if je != 1 {
		g = b9
		goto Q
	}
	m.StepsLeft = a - 1
	fk = Fn5518(m, ah, 8489371)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if fk == 0 {
		fj = ah
		goto dr
	}
	g = fk
Q:
	m.StepsLeft = a - 1
	o = Fn5518(m, c, 8654498)
	b = m.M
	a = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if o == 0 {
		goto ds
	}
	m.StepsLeft = a - 1
	ai = Fn5211(m, o)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if ai == 0 {
		goto dt
	}
	jq = *(*int32)(unsafe.Add(b, uint32(ai)+32))
	if jq != 0 {
		goto du
	}
	m.StepsLeft = a - 1
	Fn5200(m, ai)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	z = Fn5505(m, jy, c)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5218(m, o, z)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if n == 0 {
		goto dv
	}
	jI = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jI].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if z != 0 {
		goto dw
	}
dx:
	jM = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if jM <= 0 {
		goto az
	}
	fm = 0
	ca = fm
	fn = fm
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jN = *(*int32)(unsafe.Add(b, uint32(d)+108))
	jO = *(*int32)(unsafe.Add(b, uint32(jN+ca)))
	cb = *(*int32)(unsafe.Add(b, uint32(jO)+4))
	if cb == n {
		goto dz
	}
	if cb == 0 {
		goto dA
	}
	if n == 0 {
		goto dB
	}
	cc = cb
	cd = n
dC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	jP = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	if fo != jP {
		goto dD
	}
	fp = 1
	if fo != 0 {
		cc = cc + fp
		cd = cd + fp
		goto dC
	}
	A = 1
i:
	if A == 0 {
		goto dE
	}
	fr = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, fr, 1033, 9028268, n, fr)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto h
ds:
	fl = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1052, 9035848, fl, fl)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	ji = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[ji].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	e = c
	goto b
dt:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1041, 9029184, o, 0)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if g != 0 {
		goto dF
	}
dG:
	jo = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jo].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e = c
	goto b
dF:
	jm = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jm].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto dG
du:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1041, 9029218, o, 0)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if g != 0 {
		goto dH
	}
dI:
	m.StepsLeft = a - 1
	Fn5200(m, ai)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jv].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e = c
	goto b
dH:
	js = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[js].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto dI
dv:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1041, 9029142, o, 0)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if g != 0 {
		goto dJ
	}
dK:
	jE = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jE].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if z == 0 {
		e = c
		goto b
	}
	jG = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jG].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	e = c
	goto b
dJ:
	jC = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jC].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto dK
dw:
	jK = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[jK].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto dx
az:
	m.StepsLeft = a - 1
	q = Fn5736(m, d, n)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if q == 0 {
		goto dL
	}
	jU = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	j = m.T0[jU].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if j == 0 {
		goto dM
	}
	d0 = 0
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = d0
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = d0
	*(*int64)(unsafe.Add(b, uint32(j))) = d0
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = q
	m.StepsLeft = a - 1
	j1 = Fn5074(m, n)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = j1
	*(*int32)(unsafe.Add(b, uint32(j)+20)) = 1
	j3 = *(*int32)(unsafe.Add(b, uint32(d)+60))
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(j))) = j3
	if g == 0 {
		goto R
	}
	if q == 0 {
		goto aA
	}
	fw = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fw == 0 {
		goto aA
	}
	aj = fw
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	if j4 == 1 {
		goto dO
	}
	fx = *(*int32)(unsafe.Add(b, uint32(aj)+24))
	if fx != 0 {
		aj = fx
		goto dN
	}
aA:
	ak = 0
dP:
	if ak == 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j5 = Fn5516(m, ak, 8489371)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j7 = Fn5522(m, ak, 8489371, g)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
R:
	fy = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if fy != 0 {
		cf = fy
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(d)+100)) = 17179869184
	j9 = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	ce = m.T0[j9].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+108)) = ce
	if ce != 0 {
		cf = ce
		goto aB
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fA == fz {
		goto dQ
	}
	fB = fz
dR:
	kc = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kc + 1
	kd = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, fA, fB, kd, 18, 0)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
aC:
	if q == 0 {
		goto aD
	}
	fI = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fI == 0 {
		goto aD
	}
	al = fI
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = *(*int32)(unsafe.Add(b, uint32(al)+4))
	if km == 1 {
		goto dT
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(al)+24))
	if fJ != 0 {
		al = fJ
		goto dS
	}
aD:
	ci = 0
dU:
	if ci == 0 {
		goto dV
	}
	m.StepsLeft = a - 1
	Fn5737(m, d, ci)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if 0 < am {
		goto dW
	}
dX:
	if g != 0 {
		goto dY
	}
dZ:
	kt = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kt].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	goto d
dz:
	A = 1
	goto i
dA:
	A = 0
	goto i
dB:
	A = 0
	goto i
dD:
	A = 0
	goto i
dE:
	fq = fn + 1
	jQ = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if fq < jQ {
		ca = ca + 4
		fn = fq
		goto dy
	}
	goto az
dL:
	fs = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, fs, 1065, 9030058, n, fs)
	b = m.M
	a = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto h
dM:
	ft = 0
	fu = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fu == ft {
		goto d0
	}
	fv = ft
d1:
	jX = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = jX + 1
	jY = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, fu, fv, jY, 18, 0)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5450(m, q)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto h
d0:
	jW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fv = jW
	goto d1
dO:
	ak = aj
	goto dP
aB:
	fC = *(*int32)(unsafe.Add(b, uint32(d)+100))
	kf = *(*int32)(unsafe.Add(b, uint32(d)+104))
	if kf <= fC {
		goto d2
	}
	fH = cf
	ch = fC
d3:
	*(*int32)(unsafe.Add(b, uint32(fH+ch<<2))) = j
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = ch + 1
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = j
	goto aC
dQ:
	kb = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fB = kb
	goto dR
d2:
	fD = 4
	m.StepsLeft = a - 1
	cg = Fn5561(m, cf, fD, h9, fD)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if cg != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+108)) = cg
		kl = *(*int32)(unsafe.Add(b, uint32(d)+100))
		fH = cg
		ch = kl
		goto d3
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fF == fE {
		goto d4
	}
	fG = fE
d5:
	ki = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ki + 1
	kj = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, fF, fG, kj, 18, 0)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto aC
d4:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fG = kh
	goto d5
dT:
	ci = al
	goto dU
dV:
	kn = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5735(m, d, q, 1022, 9020560, kn, 0)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = 0
	goto h
dW:
	fK = 1
	fL = am - fK
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = fL
	fM = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if am != fK {
		goto d6
	}
	fN = 0
d7:
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = fN
	*(*int32)(unsafe.Add(b, uint32(fM+fL<<2))) = 0
	goto dX
d6:
	kq = *(*int32)(unsafe.Add(b, uint32(fM+am<<2-8)))
	fN = kq
	goto d7
dY:
	kr = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kr].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto dZ
bE:
	an = 1
	goto t
bF:
	an = 0
	goto t
bH:
	an = 0
	goto t
bI:
	m.StepsLeft = a - 1
	B = Fn5518(m, c, 8654498)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if B == 0 {
		goto d8
	}
	ky = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	C = Fn5505(m, ky, c)
	b = m.M
	a = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5218(m, B, C)
	b = m.M
	a = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if i == 0 {
		goto d9
	}
	kG = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kG].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if C != 0 {
		goto ea
	}
eb:
	m.StepsLeft = a - 1
	fS = Fn5518(m, c, 8489371)
	b = m.M
	a = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if fS != 0 {
		u = fS
		goto S
	}
	fT = c
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = 0
	ao = *(*int32)(unsafe.Add(b, uint32(fT)+20))
	if ao == cm {
		u = cm
		goto S
	}
	kL = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	if kL != 1 {
		u = cm
		goto S
	}
	m.StepsLeft = a - 1
	fU = Fn5518(m, ao, 8489371)
	b = m.M
	a = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if fU == 0 {
		fT = ao
		goto ec
	}
	u = fU
S:
	kN = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if kN <= 0 {
		goto aE
	}
	fV = 0
	cn = fV
	fW = fV
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kO = *(*int32)(unsafe.Add(b, uint32(d)+124))
	kP = *(*int32)(unsafe.Add(b, uint32(kO+cn)))
	co = *(*int32)(unsafe.Add(b, uint32(kP)+4))
	if co == i {
		goto ee
	}
	if co == 0 {
		goto ef
	}
	if i == 0 {
		goto eg
	}
	cp = co
	cq = i
eh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	kQ = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if fX != kQ {
		goto ei
	}
	fY = 1
	if fX != 0 {
		cp = cp + fY
		cq = cq + fY
		goto eh
	}
	D = 1
j:
	if D == 0 {
		goto ej
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, cr, 1044, 9028310, i, cr)
	b = m.M
	a = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	l = cr
e:
	if u != 0 {
		goto ek
	}
el:
	if l == 0 {
		goto em
	}
	me = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[me].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = l
	goto d
d8:
	fR = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1052, 9035900, fR, fR)
	b = m.M
	a = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e = c
	goto b
d9:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1041, 9029661, B, 0)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kC].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	kE = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kE].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	e = c
	goto b
ea:
	kI = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[kI].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto eb
aE:
	m.StepsLeft = a - 1
	p = Fn5736(m, d, i)
	b = m.M
	a = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if p == 0 {
		goto en
	}
	kV = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	k = m.T0[kV].(func(*base.Module, int32) int32)(m, 20)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if k == 0 {
		goto eo
	}
	h7 = 0
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = p
	m.StepsLeft = a - 1
	k2 = Fn5074(m, i)
	b = m.M
	a = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = k2
	k4 = *(*int32)(unsafe.Add(b, uint32(d)+64))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = k
	*(*int32)(unsafe.Add(b, uint32(k))) = k4
	if u == 0 {
		goto T
	}
	if p == 0 {
		goto aF
	}
	f3 = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if f3 == 0 {
		goto aF
	}
	ap = f3
ep:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k5 = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	if k5 == 1 {
		goto eq
	}
	f4 = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	if f4 != 0 {
		ap = f4
		goto ep
	}
aF:
	aq = 0
er:
	if aq == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k6 = Fn5516(m, aq, 8489371)
	b = m.M
	a = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k8 = Fn5522(m, aq, 8489371, u)
	b = m.M
	a = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
T:
	f5 = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if f5 != 0 {
		cv = f5
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(d)+116)) = 17179869184
	la = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	ct = m.T0[la].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+124)) = ct
	if ct != 0 {
		cv = ct
		goto aG
	}
	cu = 0
	f6 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f6 == cu {
		goto es
	}
	f7 = cu
et:
	ld = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ld + 1
	le = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, f6, f7, le, 18, 0)
	b = m.M
	a = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	l = cu
	goto e
ee:
	D = 1
	goto j
ef:
	D = 0
	goto j
eg:
	D = 0
	goto j
ei:
	D = 0
	goto j
ej:
	fZ = fW + 1
	kR = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if fZ < kR {
		cn = cn + 4
		fW = fZ
		goto ed
	}
	goto aE
en:
	f0 = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1065, 9030058, i, f0)
	b = m.M
	a = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	l = f0
	goto e
eo:
	cs = 0
	f1 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f1 == cs {
		goto eu
	}
	f2 = cs
ev:
	kY = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kY + 1
	kZ = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, f1, f2, kZ, 18, 0)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5450(m, p)
	b = m.M
	a = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	l = cs
	goto e
eu:
	kX = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f2 = kX
	goto ev
eq:
	aq = ap
	goto er
aG:
	cw = *(*int32)(unsafe.Add(b, uint32(d)+116))
	lg = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if lg <= cw {
		goto ew
	}
	lj = *(*int32)(unsafe.Add(b, uint32(d3)))
	if lj <= cw {
		goto ex
	}
	gb = cv
	ar = cw
ey:
	*(*int32)(unsafe.Add(b, uint32(gb+ar<<2))) = k
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = ar + 1
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k
	cA = 0
	if ar < cA {
		l = cA
		goto e
	}
	if p == 0 {
		goto aH
	}
	gc = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gc == 0 {
		goto aH
	}
	as = gc
ez:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lq = *(*int32)(unsafe.Add(b, uint32(as)+4))
	if lq == 1 {
		goto eA
	}
	gd = *(*int32)(unsafe.Add(b, uint32(as)+24))
	if gd != 0 {
		as = gd
		goto ez
	}
aH:
	cB = 0
eB:
	if cB == 0 {
		goto eC
	}
	m.StepsLeft = a - 1
	Fn5737(m, d, cB)
	b = m.M
	a = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if 0 < at {
		goto eD
	}
eE:
	if p == 0 {
		goto aI
	}
	gi = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gi == 0 {
		goto aI
	}
	au = gi
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lv = *(*int32)(unsafe.Add(b, uint32(au)+4))
	if lv == 1 {
		goto eG
	}
	gj = *(*int32)(unsafe.Add(b, uint32(au)+24))
	if gj != 0 {
		au = gj
		goto eF
	}
aI:
	r = 0
eH:
	if r == 0 {
		goto eI
	}
	lx = *(*int32)(unsafe.Add(b, uint32(r)+36))
	if lx == 0 {
		goto U
	}
	ly = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if ly != 1 {
		goto U
	}
	cC = *(*int32)(unsafe.Add(b, uint32(r)+8))
	gl = 8552323
	if cC == gl {
		goto eJ
	}
	if cC == 0 {
		goto eK
	}
	cD = cC
	cE = gl
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	lz = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	if gm != lz {
		goto eM
	}
	gn = 1
	if gm != 0 {
		cD = cD + gn
		cE = cE + gn
		goto eL
	}
	av = 1
V:
	if av == 0 {
		goto U
	}
	lA = *(*int32)(unsafe.Add(b, uint32(r)+36))
	cF = *(*int32)(unsafe.Add(b, uint32(lA)+8))
	gp = 8958035
	if cF == gp {
		goto eN
	}
	if cF == 0 {
		goto eO
	}
	cG = cF
	cH = gp
eP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(cG))))
	lB = int32(*(*uint8)(unsafe.Add(b, uint32(cH))))
	if gq != lB {
		goto eQ
	}
	gr = 1
	if gq != 0 {
		cG = cG + gr
		cH = cH + gr
		goto eP
	}
	aw = 1
W:
	if aw != 0 {
		goto eR
	}
U:
	gs = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1038, 9032164, i, gs)
	b = m.M
	a = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	l = gs
	goto e
es:
	lc = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f7 = lc
	goto et
ew:
	cx = 0
	lh = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	Fn5735(m, d, lh, 1065, 9039967, cx, cx)
	b = m.M
	a = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	l = cx
	goto e
ex:
	f8 = 4
	m.StepsLeft = a - 1
	cy = Fn5561(m, cv, f8, d3, f8)
	b = m.M
	a = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if cy != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+124)) = cy
		lp = *(*int32)(unsafe.Add(b, uint32(d)+116))
		gb = cy
		ar = lp
		goto ey
	}
	cz = 0
	f9 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f9 == cz {
		goto eS
	}
	ga = cz
eT:
	lm = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = lm + 1
	ln = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5532(m, f9, ga, ln, 18, 0)
	b = m.M
	a = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	l = cz
	goto e
eS:
	ll = *(*int32)(unsafe.Add(b, uint32(d)+4))
	ga = ll
	goto eT
eA:
	cB = as
	goto eB
eC:
	lr = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5735(m, d, p, 1022, 9020560, lr, 0)
	b = m.M
	a = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 0
	l = cA
	goto e
eD:
	ge = 1
	gf = at - ge
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = gf
	gg = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if at != ge {
		goto eU
	}
	gh = 0
eV:
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = gh
	*(*int32)(unsafe.Add(b, uint32(gg+gf<<2))) = 0
	goto eE
eU:
	lu = *(*int32)(unsafe.Add(b, uint32(gg+at<<2-8)))
	gh = lu
	goto eV
eG:
	r = au
	goto eH
eI:
	gk = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1022, 9027229, i, gk)
	b = m.M
	a = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	l = gk
	goto e
eR:
	gt = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if gt != 0 {
		goto eW
	}
eX:
	l = k
	goto e
eJ:
	av = 1
	goto V
eK:
	av = 0
	goto V
eM:
	av = 0
	goto V
eN:
	aw = 1
	goto W
eO:
	aw = 0
	goto W
eQ:
	aw = 0
	goto W
eW:
	h = gt
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lD = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if lD == 0 {
		goto g
	}
	lE = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lE != 1 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gu = 8432405
	if cI == gu {
		goto eY
	}
	if cI == 0 {
		goto eZ
	}
	cJ = cI
	cK = gu
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	lF = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	if gv != lF {
		goto e1
	}
	gw = 1
	if gv != 0 {
		cJ = cJ + gw
		cK = cK + gw
		goto e0
	}
	ax = 1
X:
	gx = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if ax != 0 {
		goto e2
	}
	gB = gx
e3:
	if gB == 0 {
		goto g
	}
	lI = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lI != 1 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gC = 8690446
	if cO == gC {
		goto e4
	}
	if cO == 0 {
		goto e5
	}
	cP = cO
	cQ = gC
e6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	lJ = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if gD != lJ {
		goto e7
	}
	gE = 1
	if gD != 0 {
		cP = cP + gE
		cQ = cQ + gE
		goto e6
	}
	az = 1
Y:
	if az == 0 {
		goto f
	}
	lK = *(*int32)(unsafe.Add(b, uint32(h)+36))
	cR = *(*int32)(unsafe.Add(b, uint32(lK)+8))
	gF = 8958035
	if cR == gF {
		goto e8
	}
	if cR == 0 {
		goto e9
	}
	cS = cR
	cT = gF
fa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	lL = int32(*(*uint8)(unsafe.Add(b, uint32(cT))))
	if gG != lL {
		goto fb
	}
	gH = 1
	if gG != 0 {
		cS = cS + gH
		cT = cT + gH
		goto fa
	}
	aA = 1
Z:
	if aA == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn5518(m, h, 8696541)
	b = m.M
	a = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if s != 0 {
		goto fc
	}
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1053, 9036752, i, 0)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
f:
	l4 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if l4 == 0 {
		goto g
	}
	l5 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if l5 != 1 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gT = 8417087
	if cZ == gT {
		goto fd
	}
	if cZ == 0 {
		goto fe
	}
	c0 = cZ
	c1 = gT
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(c0))))
	l6 = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if gU != l6 {
		goto fg
	}
	gV = 1
	if gU != 0 {
		c0 = c0 + gV
		c1 = c1 + gV
		goto ff
	}
	aD = 1
aa:
	if aD == 0 {
		goto g
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	c2 = *(*int32)(unsafe.Add(b, uint32(l7)+8))
	gW = 8958035
	if c2 == gW {
		goto fh
	}
	if c2 == 0 {
		goto fi
	}
	c3 = c2
	c4 = gW
fj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gX = int32(*(*uint8)(unsafe.Add(b, uint32(c3))))
	l8 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if gX != l8 {
		goto fk
	}
	gY = 1
	if gX != 0 {
		c3 = c3 + gY
		c4 = c4 + gY
		goto fj
	}
	aE = 1
ab:
	if aE == 0 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if gZ != 0 {
		h = gZ
		goto aJ
	}
g:
	c5 = h
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(c5)+24))
	if g0 != 0 {
		h = g0
		goto aJ
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(c5)+20))
	if g1 != c {
		c5 = g1
		goto fl
	}
	goto eX
eY:
	ax = 1
	goto X
eZ:
	ax = 0
	goto X
e1:
	ax = 0
	goto X
fc:
	gI = 0
	if s == gI {
		goto ac
	}
	aB = gI
fm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gJ = s + aB
	lS = int32(*(*uint8)(unsafe.Add(b, uint32(gJ))))
	gK = lS - 9
	gL = 0
	if base.B2i32(23 < uint32(gK))|base.B2i32(int32(1)<<(uint(gK)%32)&8388627 == gL) == gL {
		goto fn
	}
	if aB == 0 {
		goto fo
	}
	E = s
	aC = gJ
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	switch cV {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cV
		gR = aC
	case 9, 10, 13, 32:
		goto fq
	}
fr:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(gQ)
	gS = 1
	E = E + gS
	aC = gR + gS
	goto fp
fs:
	lO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lP = Fn5775(m, lO, 0)
	b = m.M
	a = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1107, 9031990, i, 0)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto f
e2:
	cL = *(*int32)(unsafe.Add(b, uint32(gx)+8))
	gy = 8958035
	if cL == gy {
		goto ft
	}
	if cL == 0 {
		goto fu
	}
	cM = cL
	cN = gy
fv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	lG = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	if gz != lG {
		goto fw
	}
	gA = 1
	if gz != 0 {
		cM = cM + gA
		cN = cN + gA
		goto fv
	}
	ay = 1
ae:
	if ay != 0 {
		goto fs
	}
	lH = *(*int32)(unsafe.Add(b, uint32(h)+36))
	gB = lH
	goto e3
ft:
	ay = 1
	goto ae
fu:
	ay = 0
	goto ae
fw:
	ay = 0
	goto ae
e4:
	az = 1
	goto Y
e5:
	az = 0
	goto Y
e7:
	az = 0
	goto Y
e8:
	aA = 1
	goto Z
e9:
	aA = 0
	goto Z
fb:
	aA = 0
	goto Z
fx:
	lW = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lX = Fn5775(m, lW, s)
	b = m.M
	a = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		goto fy
	}
fz:
	l2 = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	goto f
ac:
	goto fx
fn:
	aB = aB + 1
	goto fm
ad:
	lV = 0
	*(*uint8)(unsafe.Add(b, uint32(cY))) = uint8(lV)
	goto ac
fo:
	v = s
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gM = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch gM {
	case 0:
		goto ac
	default:
	case 9, 10, 13, 32:
		goto fA
	}
	v = v + 1
	goto aK
fA:
	gN = gM
	cU = v
fB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gN & 255 {
	case 0:
		cY = v
		goto ad
	default:
	case 9, 10, 13, 32:
		goto fC
	}
	v = cU
	goto aK
fC:
	gO = cU + 1
	lT = int32(*(*uint8)(unsafe.Add(b, uint32(gO))))
	gN = lT
	cU = gO
	goto fB
fq:
	cW = cV
	cX = aC
fD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch cW & 255 {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cW
		gR = cX
		goto fr
	case 9, 10, 13, 32:
	}
	gP = cX + 1
	lU = int32(*(*uint8)(unsafe.Add(b, uint32(gP))))
	cW = lU
	cX = gP
	goto fD
fy:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1013, 9032055, i, s)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto fz
fd:
	aD = 1
	goto aa
fe:
	aD = 0
	goto aa
fg:
	aD = 0
	goto aa
fh:
	aE = 1
	goto ab
fi:
	aE = 0
	goto ab
fk:
	aE = 0
	goto ab
ek:
	l9 = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[l9].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto el
em:
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1043, 9029699, i, 0)
	b = m.M
	a = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[mc].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	e = c
	goto b
fE:
	dh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hd = 8696541
	if dh == hd {
		goto fF
	}
	if dh == 0 {
		goto fG
	}
	di = dh
	dj = hd
fH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	he = int32(*(*uint8)(unsafe.Add(b, uint32(di))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(dj))))
	if he != mJ {
		goto fI
	}
	hf = 1
	if he != 0 {
		di = di + hf
		dj = dj + hf
		goto fH
	}
	aJ = 1
af:
	if aJ != 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hg = 8696914
	if dk == hg {
		goto fJ
	}
	if dk == 0 {
		goto fK
	}
	dl = dk
	dm = hg
fL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(dl))))
	mK = int32(*(*uint8)(unsafe.Add(b, uint32(dm))))
	if hh != mK {
		goto fM
	}
	hi = 1
	if hh != 0 {
		dl = dl + hi
		dm = dm + hi
		goto fL
	}
	aK = 1
ag:
	if aK != 0 {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hj = 8663963
	if dn == hj {
		goto fN
	}
	if dn == 0 {
		goto fO
	}
	do = dn
	dp = hj
fP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(do))))
	mL = int32(*(*uint8)(unsafe.Add(b, uint32(dp))))
	if hk != mL {
		goto fQ
	}
	hl = 1
	if hk != 0 {
		do = do + hl
		dp = dp + hl
		goto fP
	}
	aL = 1
ah:
	if aL == 0 {
		goto fR
	}
aL:
	m.StepsLeft = a - 1
	mM = Fn5516(m, c, 8489371)
	b = m.M
	a = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM != 0 {
		goto m
	}
	hm = c
fS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(hm)+20))
	if aM == 0 {
		goto au
	}
	mO = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	if mO != 1 {
		goto au
	}
	m.StepsLeft = a - 1
	dq = Fn5518(m, aM, 8489371)
	b = m.M
	a = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if dq == 0 {
		hm = aM
		goto fS
	}
	m.StepsLeft = a - 1
	mQ = Fn5522(m, c, 8489371, dq)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[mS].(func(*base.Module, int32))(m, dq)
	b = m.M
	a = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto m
bJ:
	aF = 1
	goto u
bK:
	aF = 0
	goto u
bM:
	aF = 0
	goto u
bN:
	c9 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g5 = 8665854
	if c9 == g5 {
		goto fT
	}
	if c9 == 0 {
		goto fU
	}
	da = c9
	db = g5
fV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	mh = int32(*(*uint8)(unsafe.Add(b, uint32(db))))
	if g6 != mh {
		goto fW
	}
	g7 = 1
	if g6 != 0 {
		da = da + g7
		db = db + g7
		goto fV
	}
	aG = 1
ai:
	if aG == 0 {
		goto fE
	}
	goto bO
fT:
	aG = 1
	goto ai
fU:
	aG = 0
	goto ai
fW:
	aG = 0
	goto ai
bP:
	mk = *(*int32)(unsafe.Add(b, uint32(c)+32))
	ml = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	G = Fn5462(m, mk, ml, 8696541, 0)
	b = m.M
	a = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if G == 0 {
		goto bQ
	}
	mn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	mo = Fn5478(m, mn, G)
	b = m.M
	a = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	mr = Fn5452(m, mq, F)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mt = Fn5480(m, G, mr)
	b = m.M
	a = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	aH = G
	dc = 0
	goto ax
bR:
	if dc == 0 {
		goto fX
	}
fY:
	mE = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[mE].(func(*base.Module, int32))(m, dd)
	b = m.M
	a = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto d
fX:
	m.StepsLeft = a - 1
	mC = Fn5522(m, aH, 8489371, dd)
	b = m.M
	a = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto fY
bS:
	aI = 1
	goto v
bT:
	aI = 0
	goto v
bV:
	aI = 0
	goto v
fR:
	dr = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hn = 8434428
	if dr == hn {
		goto fZ
	}
	if dr == 0 {
		goto f0
	}
	ds = dr
	dt = hn
f1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(ds))))
	mU = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	if ho != mU {
		goto f2
	}
	hp = 1
	if ho != 0 {
		ds = ds + hp
		dt = dt + hp
		goto f1
	}
	aN = 1
aj:
	hq = 0
	if base.B2i32(aN == hq)|base.B2i32(d2 == c) == hq {
		goto f3
	}
	dA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hz = 8696710
	if dA == hz {
		goto f4
	}
	if dA == 0 {
		goto f5
	}
	dB = dA
	dC = hz
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(dB))))
	m0 = int32(*(*uint8)(unsafe.Add(b, uint32(dC))))
	if hA != m0 {
		goto f7
	}
	hB = 1
	if hA != 0 {
		dB = dB + hB
		dC = dC + hB
		goto f6
	}
	aQ = 1
ak:
	if aQ == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if hC&256 != 0 {
		goto f8
	}
	if hC&512 == 0 {
		goto d
	}
	hE = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1084, 9024416, hE, hE)
	b = m.M
	a = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto d
fF:
	aJ = 1
	goto af
fG:
	aJ = 0
	goto af
fI:
	aJ = 0
	goto af
fJ:
	aK = 1
	goto ag
fK:
	aK = 0
	goto ag
fM:
	aK = 0
	goto ag
fN:
	aL = 1
	goto ah
fO:
	aL = 0
	goto ah
fQ:
	aL = 0
	goto ah
fZ:
	aN = 1
	goto aj
f0:
	aN = 0
	goto aj
f2:
	aN = 0
	goto aj
f3:
	hr = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hr == 0 {
		goto d
	}
	mV = *(*int32)(unsafe.Add(b, uint32(d)+32))
	du = *(*int32)(unsafe.Add(b, uint32(hr)+8))
	hs = 8696710
	if du == hs {
		goto f9
	}
	if du == 0 {
		goto ga
	}
	dv = du
	dw = hs
gb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(dv))))
	mW = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	if ht != mW {
		goto gc
	}
	hu = 1
	if ht != 0 {
		dv = dv + hu
		dw = dw + hu
		goto gb
	}
	aO = 1
al:
	if aO != 0 {
		goto gd
	}
	hv = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hv == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(b, uint32(hv)+8))
	hw = 8696914
	if dx == hw {
		goto ge
	}
	if dx == 0 {
		goto gf
	}
	dy = dx
	dz = hw
gg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hx = int32(*(*uint8)(unsafe.Add(b, uint32(dy))))
	mY = int32(*(*uint8)(unsafe.Add(b, uint32(dz))))
	if hx != mY {
		goto gh
	}
	hy = 1
	if hx != 0 {
		dy = dy + hy
		dz = dz + hy
		goto gg
	}
	aP = 1
am:
	if aP == 0 {
		goto d
	}
	mZ = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mZ | 512
	goto at
f9:
	aO = 1
	goto al
ga:
	aO = 0
	goto al
gc:
	aO = 0
	goto al
gd:
	mX = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mX | 256
	goto at
ge:
	aP = 1
	goto am
gf:
	aP = 0
	goto am
gh:
	aP = 0
	goto am
f4:
	aQ = 1
	goto ak
f5:
	aQ = 0
	goto ak
f7:
	aQ = 0
	goto ak
f8:
	hD = 0
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1066, 9024365, hD, hD)
	b = m.M
	a = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto d
av:
	dE = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if dE == 0 {
		e = c
		goto b
	}
	m4 = *(*int32)(unsafe.Add(b, uint32(dE)+4))
	if m4 != 1 {
		e = c
		goto b
	}
	dF = *(*int32)(unsafe.Add(b, uint32(dE)+8))
	hG = 8663963
	if dF == hG {
		goto gi
	}
	if dF == 0 {
		goto gj
	}
	dG = dF
	dH = hG
gk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hH = int32(*(*uint8)(unsafe.Add(b, uint32(dG))))
	m5 = int32(*(*uint8)(unsafe.Add(b, uint32(dH))))
	if hH != m5 {
		goto gl
	}
	hI = 1
	if hH != 0 {
		dG = dG + hI
		dH = dH + hI
		goto gk
	}
	aR = 1
an:
	if aR != 0 {
		goto k
	}
	m6 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	dI = *(*int32)(unsafe.Add(b, uint32(m6)+8))
	hJ = 8610534
	if dI == hJ {
		goto gm
	}
	if dI == 0 {
		goto gn
	}
	dJ = dI
	dK = hJ
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(dJ))))
	m7 = int32(*(*uint8)(unsafe.Add(b, uint32(dK))))
	if hK != m7 {
		goto gq
	}
	hL = 1
	if hK != 0 {
		dJ = dJ + hL
		dK = dK + hL
		goto gp
	}
	aS = 1
ao:
	if aS != 0 {
		goto gr
	}
	hM = c
gs:
	aX = hM
	goto ar
bh:
	dD = dD + 1
	goto bg
gi:
	aR = 1
	goto an
gj:
	aR = 0
	goto an
gl:
	aR = 0
	goto an
gm:
	aS = 1
	goto ao
gn:
	aS = 0
	goto ao
gq:
	aS = 0
	goto ao
gr:
	hM = 0
	goto gs
a6:
	aT = 1
	goto n
a7:
	aT = 0
	goto n
a9:
	aT = 0
	goto n
ba:
	ne = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	hQ = Fn5513(m, c, ne)
	b = m.M
	a = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if hQ == 0 {
		goto gt
	}
	ni = *(*int32)(unsafe.Add(b, uint32(hQ)+8))
	m.StepsLeft = a - 1
	nj = Fn5522(m, c, 8489371, ni)
	b = m.M
	a = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5506(m, c, dP)
	b = m.M
	a = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
gu:
	nm = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[nm].(func(*base.Module, int32))(m, dP)
	b = m.M
	a = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(b, uint32(y)+12))
	np = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[np].(func(*base.Module, int32))(m, no)
	b = m.M
	a = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto bb
gt:
	ng = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	Fn5735(m, d, c, 1097, 9027465, ng, 0)
	b = m.M
	a = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto gu
bc:
	aU = 1
	goto o
bd:
	aU = 0
	goto o
bf:
	aU = 0
	goto o
aX:
	aV = 1
	goto l
aY:
	aV = 0
	goto l
a0:
	aV = 0
	goto l
a1:
	w = hY
	hZ = c
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW == 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	ny = Fn5516(m, w, 8489371)
	b = m.M
	a = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	nA = Fn5522(m, w, 8489371, aW)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
aM:
	h0 = *(*int32)(unsafe.Add(b, uint32(w)+24))
	m.StepsLeft = a - 1
	Fn5482(m, w)
	b = m.M
	a = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	nD = Fn5475(m, hZ, w)
	b = m.M
	a = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if h0 != 0 {
		w = h0
		hZ = nD
		goto gv
	}
	goto a2
a3:
	nF = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[nF].(func(*base.Module, int32))(m, aW)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto a4
aV:
	nI = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	m.T0[nI].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto aW
aS:
	h6 = dZ
	goto aT
aU:
	m.StepsLeft = a - 1
	Fn5482(m, e)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5443(m, e)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn12066(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, dr, d, ds, dt, du, bf, dv, dw, Y, dx, dy, aE, aZ, dz, T int32
	var dA, dB, bg, dC, b5, dD, dE, dF, aF, dG, bh, dH, b6, dI, dJ, dK int32
	var aG, dL, bi, dM, b7, dN, dO, dP, aH, dQ, bj, dR, b8, dS, dT, dU int32
	var aI, dV, bk, dW, b9, dX, dY, dZ, aJ, d0, bl, d1, ca, d2, d3, d4 int32
	var aK, d5, bm, d6, cb, d7, d8, d9, aL, ea, bn, eb, cc, ec, ed, ee int32
	var aM, as, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, bo, ev, ew, ex, ey, ez, bp, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cd, eM, eN, eO, ak, eP, bq, eQ, I, ce, af int32
	var eR, ag, eS, eT, br, eU, cf, eV, eW, eX, aN, eY, bs, eZ, cg, e0 int32
	var e1, e2, aO, e3, bt, e4, ch, e5, e6, e7, aP, e8, bu, e9, ci, fa int32
	var fb, fc, at, bv, fd, bw, fe, cj, ff, fg, fh, au, av, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, al, fs, ft, fu, fv, fw, ck, fx, fy int32
	var fz, fA, fB, a0, fC, fD, fE, fF, fG, aw, ax, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, cl, fS, fT, fU, fV, am, fW, bx, fX, J int32
	var cm, ac, fY, ah, fZ, f0, by, f1, cn, f2, f3, f4, ay, f5, bz, f6 int32
	var co, f7, f8, f9, aQ, ga, bA, gb, cp, gc, gd, ge, az, gf, bB, gg int32
	var cq, gh, gi, gj, ad, bC, gk, bD, gl, cr, gm, gn, gp, an, aR, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aA, gy, ai, gz, gA, bE, gB, gC, gD int32
	var gE, gF, cs, gG, gH, gI, gJ, ct, gK, gL, gM, bF, cu, cv, a1, gN int32
	var gO, aS, cw, ao, gP, gQ, gR, gS, gT, cx, gU, gV, gW, gX, cy, gY int32
	var a2, gZ, g0, g1, g2, g3, cz, ap, aq, ar, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, cA, hf, hg, hh, hi, x, hj, bG, hk, e, a3 int32
	var f, hl, Z, hm, y, hn, a4, ho, aT, hp, cB, hq, bH, hr, hs, cC int32
	var ht, hu, bI, hv, cD, hw, hx, hy, cE, hz, bJ, hA, cF, hB, hC, hD int32
	var K, hE, bK, hF, cG, hG, hH, hI, L, hJ, bL, hK, cH, hL, hM, hN int32
	var N, hO, bM, hP, cI, hQ, hR, hS, O, bN, cJ, cK, hT, cL, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, z, h5, U, h6, h7, a5, h8 int32
	var cM, cN, h9, ia, cO, ib, ic, id, cP, ie, bO, ig, cQ, ih, ii, ij int32
	var ae, ik, bP, il, cR, im, aj, in, a6, cS, io, bQ, ip, iq, cT, ir int32
	var is, it, iu, aB, aC, iv, a7, iw, cU, cV, ix, iy, cW, iz, iA, iB int32
	var a8, iC, bR, iD, cX, iE, a9, iF, iG, iH, aD, iI, iJ, iK, iL, A int32
	var g, cY, B, C, D, E, F, G, H, cZ, iM, bS, iN, c0, iO, iP int32
	var iQ, V, iR, bT, iS, c1, iT, iU, iV, P, iW, bU, iX, c2, iY, iZ int32
	var i0, Q, aU, i1, c3, aV, i2, i3, i4, i5, c4, c5, ba, i6, i7, i8 int32
	var c6, aW, bV, c7, i9, ja, jb, jc, aa, R, W, X, ab, jd, bW, je int32
	var jf, jg, jh, ji, jj, c8, jk, S, aX, jl, jm, c9, jn, da, jo, jp int32
	var jq, db, jr, js, dc, dd, jt, ju, jv, jw, de, jx, df, bb, jy, jz int32
	var dg, jA, jB, jC, jD, jE, jF, jG, jH, jI, bX, bY, bc, bd, be, dh int32
	var di, dj, dk, dl, bZ, dm, dn, do, dp, aY, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, dq, j7, j8, j9, ka, b0, kb, kc, kd, ke, b1, kf, kg, kh, ki int32
	var b2, kj, kk, kl, km, b3, kn, ko, b4, kp, kq, kr, ks, kt, ku, kv int32
	var kw int32
	var kx, ky int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ej, el, en, ep, er, et, ey, fi, fk, fm, fo, fq, fF, gq
	_, _, _, _, _, _ = gs, gu, gw, gN, g2, jH
	c = 0
	dr = m.G0
	d = dr - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	ds = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 16
	m.StepsLeft = a - 1
	dt = Fn728(m, ds, 9010646, d)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	bf = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if bf == 0 {
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+8)))
	if dv != 7 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(b, uint32(bf)))
	m.StepsLeft = a - 1
	Y = Fn4552(m, dw, 8804559, 3)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto u
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if dx != 7 {
		goto u
	}
	dy = m.G0
	aE = dy - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(b, uint32(aE)+12)) = 0
	m.StepsLeft = a - 1
	aZ = Fn11980(m, 8891480)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bg = Fn4552(m, dB, 8602976, 1)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		aF = c
		goto v
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+8)))
	if dC != 6 {
		aF = c
		goto v
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(bg)))
	dD = *(*int32)(unsafe.Add(b, uint32(b5)+12))
	m.StepsLeft = a - 1
	dE = Fn6519(m, b5+16, dD, 0)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aF = dE
v:
	dG = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bh = Fn4552(m, dG, 8732752, 1)
	b = m.M
	a = m.StepsLeft
	if bh == 0 {
		aG = c
		goto w
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(bh)+8)))
	if dH != 6 {
		aG = c
		goto w
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(bh)))
	dI = *(*int32)(unsafe.Add(b, uint32(b6)+12))
	m.StepsLeft = a - 1
	dJ = Fn6519(m, b6+16, dI, 0)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aG = dJ
w:
	dL = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bi = Fn4552(m, dL, 8790547, 1)
	b = m.M
	a = m.StepsLeft
	if bi == 0 {
		aH = c
		goto x
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(bi)+8)))
	if dM != 6 {
		aH = c
		goto x
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(bi)))
	dN = *(*int32)(unsafe.Add(b, uint32(b7)+12))
	m.StepsLeft = a - 1
	dO = Fn6519(m, b7+16, dN, 0)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aH = dO
x:
	dQ = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bj = Fn4552(m, dQ, 8560527, 1)
	b = m.M
	a = m.StepsLeft
	if bj == 0 {
		aI = c
		goto y
	}
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(bj)+8)))
	if dR != 6 {
		aI = c
		goto y
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(bj)))
	dS = *(*int32)(unsafe.Add(b, uint32(b8)+12))
	m.StepsLeft = a - 1
	dT = Fn6519(m, b8+16, dS, 0)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aI = dT
y:
	dV = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bk = Fn4552(m, dV, 8555379, 1)
	b = m.M
	a = m.StepsLeft
	if bk == 0 {
		aJ = c
		goto z
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+8)))
	if dW != 6 {
		aJ = c
		goto z
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(bk)))
	dX = *(*int32)(unsafe.Add(b, uint32(b9)+12))
	m.StepsLeft = a - 1
	dY = Fn6519(m, b9+16, dX, 0)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aJ = dY
z:
	d0 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bl = Fn4552(m, d0, 8950015, 4)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		aK = c
		goto A
	}
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+8)))
	if d1 != 6 {
		aK = c
		goto A
	}
	ca = *(*int32)(unsafe.Add(b, uint32(bl)))
	d2 = *(*int32)(unsafe.Add(b, uint32(ca)+12))
	m.StepsLeft = a - 1
	d3 = Fn6519(m, ca+16, d2, 0)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aK = d3
A:
	d5 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bm = Fn4552(m, d5, 8950005, 4)
	b = m.M
	a = m.StepsLeft
	if bm == 0 {
		aL = c
		goto B
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(bm)+8)))
	if d6 != 6 {
		aL = c
		goto B
	}
	cb = *(*int32)(unsafe.Add(b, uint32(bm)))
	d7 = *(*int32)(unsafe.Add(b, uint32(cb)+12))
	m.StepsLeft = a - 1
	d8 = Fn6519(m, cb+16, d7, 0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aL = d8
B:
	ea = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bn = Fn4552(m, ea, 8557254, 4)
	b = m.M
	a = m.StepsLeft
	if bn == 0 {
		aM = c
		goto C
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(bn)+8)))
	if eb != 6 {
		aM = c
		goto C
	}
	cc = *(*int32)(unsafe.Add(b, uint32(bn)))
	ec = *(*int32)(unsafe.Add(b, uint32(cc)+12))
	m.StepsLeft = a - 1
	ed = Fn6519(m, cc+16, ec, 0)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aM = ed
C:
	as = 0
	if base.B2i32(aZ == as)|base.B2i32(T == as)|(base.B2i32(aF == as)|base.B2i32(aH == as)) != 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ef = Fn7072(m, T, 8602976, aF)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eh = Fn7072(m, T, 8790547, aH)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aG != 0 {
		goto an
	}
ao:
	if aI != 0 {
		goto ap
	}
aq:
	if aJ != 0 {
		goto ar
	}
as:
	if aK != 0 {
		goto at
	}
au:
	if aL != 0 {
		goto av
	}
aw:
	if aM != 0 {
		goto ax
	}
ay:
	m.StepsLeft = a - 1
	bo = Fn7077(m, T)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if bo == 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ew = Fn6908(m, aZ)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if 0 < ew {
		goto az
	}
aA:
	bp = bo
D:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8422(m, aZ)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6898(m, bp)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7068(m, T)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aF)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aG)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aH)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aI)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aJ)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aK)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aL)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aM)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, uint32(aE)+12))
	m.G0 = aE + 16
	if cd == 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn12014(m, l1, cd, 1)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	b4 = d + 20
	base.MemoryFill(m, b4, int32(0), int32(60))
	kp = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	kq = Fn11820(m, b4, kp)
	b = m.M
	a = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ks = Fn11838(m, b4)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == 0 {
		goto E
	}
	ku = *(*int32)(unsafe.Add(b, uint32(d)+72))
	m.StepsLeft = a - 1
	Fn12014(m, l1, ku, 1)
	b = m.M
	a = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 0
E:
	m.StepsLeft = a - 1
	Fn11822(m, d+20)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto c
u:
	eN = *(*int32)(unsafe.Add(b, uint32(d)+16))
	eO = *(*int32)(unsafe.Add(b, uint32(eN)))
	m.StepsLeft = a - 1
	ak = Fn4552(m, eO, 8805098, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto F
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+8)))
	if eP != 7 {
		goto F
	}
	bq = d + 20
	eQ = m.G0
	I = eQ - 16
	m.G0 = I
	ce = 0
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = ce
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = ce
	m.StepsLeft = a - 1
	af = Fn11980(m, 8891528)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	br = Fn4552(m, eT, 8560527, 1)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		aN = c
		goto G
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(br)+8)))
	if eU != 6 {
		aN = c
		goto G
	}
	cf = *(*int32)(unsafe.Add(b, uint32(br)))
	eV = *(*int32)(unsafe.Add(b, uint32(cf)+12))
	m.StepsLeft = a - 1
	eW = Fn6519(m, cf+16, eV, 0)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aN = eW
G:
	eY = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bs = Fn4552(m, eY, 8555379, 1)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		aO = c
		goto H
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(bs)+8)))
	if eZ != 6 {
		aO = c
		goto H
	}
	cg = *(*int32)(unsafe.Add(b, uint32(bs)))
	e0 = *(*int32)(unsafe.Add(b, uint32(cg)+12))
	m.StepsLeft = a - 1
	e1 = Fn6519(m, cg+16, e0, 0)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aO = e1
H:
	e3 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bt = Fn4552(m, e3, 8652248, 1)
	b = m.M
	a = m.StepsLeft
	if bt == 0 {
		aP = c
		goto I
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bt)+8)))
	if e4 != 6 {
		aP = c
		goto I
	}
	ch = *(*int32)(unsafe.Add(b, uint32(bt)))
	e5 = *(*int32)(unsafe.Add(b, uint32(ch)+12))
	m.StepsLeft = a - 1
	e6 = Fn6519(m, ch+16, e5, 0)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aP = e6
I:
	e8 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bu = Fn4552(m, e8, 8402584, 8)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		at = c
		goto J
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(bu)+8)))
	if e9 != 6 {
		at = c
		goto J
	}
	ci = *(*int32)(unsafe.Add(b, uint32(bu)))
	fa = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	fb = Fn6519(m, ci+16, fa, 0)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	at = fb
J:
	bv = 0
	fd = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bw = Fn4552(m, fd, 8403320, 7)
	b = m.M
	a = m.StepsLeft
	if bw == bv {
		au = bv
		goto K
	}
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(bw)+8)))
	if fe != 6 {
		au = bv
		goto K
	}
	cj = *(*int32)(unsafe.Add(b, uint32(bw)))
	ff = *(*int32)(unsafe.Add(b, uint32(cj)+12))
	m.StepsLeft = a - 1
	fg = Fn6519(m, cj+16, ff, 0)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	au = fg
K:
	av = 0
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(av)
	if base.B2i32(aP == av)|(base.B2i32(af == av)|base.B2i32(ag == av)|(base.B2i32(aN == av)|base.B2i32(aO == av))) != 0 {
		goto L
	}
	m.StepsLeft = a - 1
	fi = Fn7072(m, ag, 8560527, aN)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fk = Fn7072(m, ag, 8555379, aO)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fm = Fn7072(m, ag, 8652248, aP)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if au == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fo = Fn7072(m, ag, 8797163, au)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if at == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fq = Fn7072(m, ag, 8417031, at)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
M:
	m.StepsLeft = a - 1
	al = Fn7077(m, ag)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if al == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	ft = Fn6908(m, af)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft <= 0 {
		aw = al
		ax = af
		goto f
	}
	m.StepsLeft = a - 1
	fv = Fn6909(m, af, I+12, 135, al)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv <= 0 {
		aw = al
		ax = af
		goto f
	}
	if au != 0 {
		goto aC
	}
	fz = 1
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(fz)
	m.StepsLeft = a - 1
	Fn8422(m, af)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	a0 = Fn11981(m, fB)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fD = Fn6901(m, a0)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD <= 0 {
		aw = al
		ax = a0
		goto f
	}
	m.StepsLeft = a - 1
	fF = Fn6905(m, a0, I+8)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aw = al
	ax = a0
f:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	Fn8243(m, fI)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8422(m, ax)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6898(m, aw)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7068(m, ag)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aN)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aO)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aP)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, at)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, au)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.G0 = I + 16
	if cl == 0 {
		goto aD
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12014(m, l1, cl, fS)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
an:
	m.StepsLeft = a - 1
	ej = Fn7072(m, T, 8732752, aG)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = a - 1
	el = Fn7072(m, T, 8949702, aI)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aq
ar:
	m.StepsLeft = a - 1
	en = Fn7072(m, T, 8940637, aJ)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto as
at:
	m.StepsLeft = a - 1
	ep = Fn7072(m, T, 8945886, aK)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto au
av:
	m.StepsLeft = a - 1
	er = Fn7072(m, T, 8940328, aL)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aw
ax:
	m.StepsLeft = a - 1
	et = Fn7072(m, T, 8945900, aM)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ay
az:
	m.StepsLeft = a - 1
	ey = Fn6909(m, aZ, aE+12, 135, bo)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aA
aB:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
F:
	fU = *(*int32)(unsafe.Add(b, uint32(d)+16))
	fV = *(*int32)(unsafe.Add(b, uint32(fU)))
	m.StepsLeft = a - 1
	am = Fn4552(m, fV, 8634752, 2)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto N
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(am)+8)))
	if fW != 7 {
		goto N
	}
	bx = d + 20
	fX = m.G0
	J = fX - 16
	m.G0 = J
	cm = 0
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = cm
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = cm
	m.StepsLeft = a - 1
	ac = Fn11980(m, 8866408)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	by = Fn4552(m, f0, 8560527, 1)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		ay = c
		goto O
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(by)+8)))
	if f1 != 6 {
		ay = c
		goto O
	}
	cn = *(*int32)(unsafe.Add(b, uint32(by)))
	f2 = *(*int32)(unsafe.Add(b, uint32(cn)+12))
	m.StepsLeft = a - 1
	f3 = Fn6519(m, cn+16, f2, 0)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ay = f3
O:
	f5 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bz = Fn4552(m, f5, 8555379, 1)
	b = m.M
	a = m.StepsLeft
	if bz == 0 {
		aQ = c
		goto P
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(bz)+8)))
	if f6 != 6 {
		aQ = c
		goto P
	}
	co = *(*int32)(unsafe.Add(b, uint32(bz)))
	f7 = *(*int32)(unsafe.Add(b, uint32(co)+12))
	m.StepsLeft = a - 1
	f8 = Fn6519(m, co+16, f7, 0)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aQ = f8
P:
	ga = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bA = Fn4552(m, ga, 8652248, 1)
	b = m.M
	a = m.StepsLeft
	if bA == 0 {
		az = c
		goto Q
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+8)))
	if gb != 6 {
		az = c
		goto Q
	}
	cp = *(*int32)(unsafe.Add(b, uint32(bA)))
	gc = *(*int32)(unsafe.Add(b, uint32(cp)+12))
	m.StepsLeft = a - 1
	gd = Fn6519(m, cp+16, gc, 0)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	az = gd
Q:
	gf = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bB = Fn4552(m, gf, 8402584, 8)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		ad = c
		goto R
	}
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(bB)+8)))
	if gg != 6 {
		ad = c
		goto R
	}
	cq = *(*int32)(unsafe.Add(b, uint32(bB)))
	gh = *(*int32)(unsafe.Add(b, uint32(cq)+12))
	m.StepsLeft = a - 1
	gi = Fn6519(m, cq+16, gh, 0)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ad = gi
R:
	bC = 0
	gk = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bD = Fn4552(m, gk, 8403320, 7)
	b = m.M
	a = m.StepsLeft
	if bD == bC {
		an = bC
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+8)))
	if gl != 6 {
		an = bC
		goto S
	}
	cr = *(*int32)(unsafe.Add(b, uint32(bD)))
	gm = *(*int32)(unsafe.Add(b, uint32(cr)+12))
	m.StepsLeft = a - 1
	gn = Fn6519(m, cr+16, gm, 0)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	an = gn
S:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(aR)
	if base.B2i32(ac == aR)|base.B2i32(ah == aR)|(base.B2i32(ay == aR)|base.B2i32(az == aR)) != 0 {
		cz = an
		goto T
	}
	m.StepsLeft = a - 1
	gq = Fn7072(m, ah, 8560527, ay)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gs = Fn7072(m, ah, 8652248, az)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if aQ != 0 {
		goto aE
	}
aF:
	if ad != 0 {
		goto aG
	}
	if an != 0 {
		a1 = an
		goto i
	}
	cv = 0
	aS = cv
	cw = cv
aH:
	m.StepsLeft = a - 1
	ao = Fn7077(m, ah)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if ao == 0 {
		cz = aS
		goto T
	}
	m.StepsLeft = a - 1
	gQ = Fn6908(m, ac)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	m.StepsLeft = a - 1
	gS = Fn6909(m, ac, J+12, 135, ao)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	if cw != 0 {
		goto aI
	}
	gW = 1
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(gW)
	m.StepsLeft = a - 1
	Fn8422(m, ac)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cy = 0
	gY = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	a2 = Fn11981(m, gY)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g0 = Fn6901(m, a2)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 <= 0 {
		ap = cy
		aq = ao
		ar = a2
		goto e
	}
	m.StepsLeft = a - 1
	g2 = Fn6905(m, a2, J+8)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ap = cy
	aq = ao
	ar = a2
e:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	Fn8243(m, g5)
	b = m.M
	a = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8422(m, ar)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6898(m, aq)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7068(m, ah)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, ay)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, aQ)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, az)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, ad)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, ap)
	b = m.M
	a = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(b, uint32(J)+8))
	m.G0 = J + 16
	if cA == 0 {
		goto aJ
	}
	hf = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12014(m, l1, cA, hf)
	b = m.M
	a = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto c
L:
	aw = 0
	ax = af
	goto f
aC:
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(base.B2i32(at != 0))
	ck = *(*int32)(unsafe.Add(b, uint32(I)+12))
	fx = *(*int32)(unsafe.Add(b, uint32(ck)+28))
	*(*int32)(unsafe.Add(b, uint32(ck)+28)) = fx + 1
	fy = *(*int32)(unsafe.Add(b, uint32(I)+12))
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = fy
	aw = al
	ax = af
	goto f
aD:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
N:
	hh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	hi = *(*int32)(unsafe.Add(b, uint32(hh)))
	m.StepsLeft = a - 1
	x = Fn4552(m, hi, 8794369, 2)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto U
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(x)+8)))
	if hj != 7 {
		goto U
	}
	bG = d + 20
	hk = m.G0
	e = hk - 32
	m.G0 = e
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = a3
	m.StepsLeft = a - 1
	f = Fn11980(m, 8887571)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn6441(m)
	b = m.M
	a = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(a4)
	if base.B2i32(Z == a4)|(base.B2i32(f == a4)|base.B2i32(y == a4)) != 0 {
		goto V
	}
	ho = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	aT = Fn4552(m, ho, 8694348, 10)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		goto j
	}
	hp = int32(*(*uint8)(unsafe.Add(b, uint32(aT)+8)))
	if hp != 6 {
		goto j
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aT)))
	hq = *(*int32)(unsafe.Add(b, uint32(cB)+12))
	if hq == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	bH = Fn6576(m, cB+16)
	b = m.M
	a = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bH == 0 {
		goto aK
	}
	hu = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	bI = Fn6998(m, hu, bH)
	b = m.M
	a = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if bI == 0 {
		goto V
	}
	cD = *(*int32)(unsafe.Add(b, uint32(aT)))
	hw = *(*int32)(unsafe.Add(b, uint32(cD)+12))
	m.StepsLeft = a - 1
	hx = Fn7075(m, y, 8555779, cD+16, hw)
	b = m.M
	a = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 0 {
		A = 0
		g = bI
		cY = bH
		B = c
		C = c
		D = c
		E = c
		F = c
		G = c
		H = c
		goto W
	}
	cE = 0
	dn = bI
	do = cE
	dp = cE
aL:
	aY = 0
	h = aY
	i = dp
	j = dn
	k = do
	l = f
	n = aY
	o = aY
	p = c
	q = aY
	r = aY
	s = c
	t = c
	u = c
	v = c
	w = c
b:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	Fn8243(m, jK)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8422(m, l)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6444(m, Z)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6898(m, k)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7068(m, y)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8062(m, j)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8063(m, s)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8063(m, i)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	Fn11758(m, jT, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	Fn11758(m, jV, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, n)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, o)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, q)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, r)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, v)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, w)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, h)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, p)
	b = m.M
	a = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, t)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, u)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.G0 = e + 32
	if dq == 0 {
		goto aM
	}
	j7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12014(m, l1, dq, j7)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto c
T:
	ap = cz
	aq = 0
	ar = ac
	goto e
aE:
	m.StepsLeft = a - 1
	gu = Fn7072(m, ah, 8555379, aQ)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aF
i:
	m.StepsLeft = a - 1
	gN = Fn7072(m, ah, 8797163, a1)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aS = a1
	cw = 1
	goto aH
aG:
	m.StepsLeft = a - 1
	gw = Fn7072(m, ah, 8417031, ad)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if an != 0 {
		a1 = an
		goto i
	}
	m.StepsLeft = a - 1
	aA = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if aA == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ai = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if ai == 0 {
		goto aN
	}
	m.StepsLeft = a - 1
	bE = Fn6441(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if bE == 0 {
		goto aO
	}
	kx = *(*int64)(unsafe.Add(b, uint32(ad)))
	*(*int64)(unsafe.Add(b, uint32(ai))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(ad)+8))
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = ky
	gE = *(*int32)(unsafe.Add(b, uint32(ad)+16))
	gF = *(*int32)(unsafe.Add(b, uint32(ai)+16))
	*(*int32)(unsafe.Add(b, uint32(ai)+16)) = gE&-4 | (gF&1 | 4) | 2
	cs = 0
	m.StepsLeft = a - 1
	gG = Fn6927(m, aA, az, ai, ay, bE, cs)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		goto aP
	}
	m.StepsLeft = a - 1
	Fn6511(m, aA)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ct = cs
aQ:
	m.StepsLeft = a - 1
	Fn6511(m, ai)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6444(m, bE)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bF = ct
aR:
	if bF != 0 {
		a1 = bF
		goto i
	}
	cu = 0
	ap = cu
	aq = cu
	ar = ac
	goto e
k:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bF = 0
	goto aR
aN:
	m.StepsLeft = a - 1
	Fn6511(m, aA)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto k
aO:
	m.StepsLeft = a - 1
	Fn6511(m, aA)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, ai)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto k
aP:
	ct = aA
	goto aQ
aI:
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(base.B2i32(ad != 0))
	cx = *(*int32)(unsafe.Add(b, uint32(J)+12))
	gU = *(*int32)(unsafe.Add(b, uint32(cx)+28))
	*(*int32)(unsafe.Add(b, uint32(cx)+28)) = gU + 1
	gV = *(*int32)(unsafe.Add(b, uint32(J)+12))
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = gV
	ap = aS
	aq = ao
	ar = ac
	goto e
aJ:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
U:
	j9 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ka = *(*int32)(unsafe.Add(b, uint32(j9)))
	m.StepsLeft = a - 1
	b0 = Fn4552(m, ka, 8913995, 6)
	b = m.M
	a = m.StepsLeft
	if b0 == 0 {
		goto X
	}
	kb = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+8)))
	if kb != 7 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn11982(m, l1, 8914059, b0)
	b = m.M
	a = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto c
l:
	dm = 0
	dn = dm
	do = bZ
	dp = dm
	goto aL
V:
	bZ = 0
	goto l
Y:
	h = 0
	i = dl
	j = dj
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = dk
	t = c
	u = c
	v = c
	w = c
	goto b
Z:
	di = 0
	dj = dh
	dk = di
	dl = di
	goto Y
d:
	dh = 0
	goto Z
h:
	h = 0
	i = bc
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = bd
	w = be
	goto b
m:
	bc = 0
	bd = bX
	be = bY
	goto h
n:
	m.StepsLeft = a - 1
	ab = Fn7077(m, y)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if ab == 0 {
		goto aS
	}
	bW = 0
	if base.B2i32(R == bW)&(base.B2i32(W == bW)|base.B2i32(X == bW)) != 0 {
		S = f
		goto aa
	}
	m.StepsLeft = a - 1
	je = Fn6908(m, f)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jg = Fn6909(m, f, e+20, 135, ab)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	Fn8422(m, f)
	b = m.M
	a = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	c8 = Fn8426(m, jj, 0)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if c8 != 0 {
		S = c8
		goto aa
	}
	h = A
	i = aa
	j = g
	k = ab
	l = 0
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ab:
	m.StepsLeft = a - 1
	c7 = Fn6942(m, g, aW, 2, e+24, Z)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if c7 == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	ja = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	jb = Fn7076(m, y, 8797163, ja, c7)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aa = aW
	R = V
	W = P
	X = Q
	goto n
aT:
	aa = cZ
	R = 0
	W = P
	X = Q
	goto n
aU:
	h = a9
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
W:
	cZ = 0
	if cY == 1172 {
		aa = cZ
		R = c
		W = c
		X = c
		goto n
	}
	iM = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bS = Fn4552(m, iM, 8790547, 1)
	b = m.M
	a = m.StepsLeft
	if bS == 0 {
		V = c
		goto ac
	}
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+8)))
	if iN != 6 {
		V = c
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(bS)))
	iO = *(*int32)(unsafe.Add(b, uint32(c0)+12))
	m.StepsLeft = a - 1
	iP = Fn6519(m, c0+16, iO, 0)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	V = iP
ac:
	iR = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bT = Fn4552(m, iR, 8413626, 1)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		P = c
		goto ad
	}
	iS = int32(*(*uint8)(unsafe.Add(b, uint32(bT)+8)))
	if iS != 6 {
		P = c
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(bT)))
	iT = *(*int32)(unsafe.Add(b, uint32(c1)+12))
	m.StepsLeft = a - 1
	iU = Fn6519(m, c1+16, iT, 0)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	P = iU
ad:
	iW = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bU = Fn4552(m, iW, 8409518, 1)
	b = m.M
	a = m.StepsLeft
	if bU == 0 {
		Q = c
		goto ae
	}
	iX = int32(*(*uint8)(unsafe.Add(b, uint32(bU)+8)))
	if iX != 6 {
		Q = c
		goto ae
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(bU)))
	iY = *(*int32)(unsafe.Add(b, uint32(c2)+12))
	m.StepsLeft = a - 1
	iZ = Fn6519(m, c2+16, iY, 0)
	b = m.M
	a = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	Q = iZ
ae:
	if V != 0 {
		goto aV
	}
	c4 = 0
	if base.B2i32(P == c4)|base.B2i32(Q == c4) != 0 {
		goto aT
	}
	c5 = 0
	m.StepsLeft = a - 1
	ba = Fn8066(m, g)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if ba == 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	i7 = Fn8081(m, g, ba, P, Q, Z)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		aW = ba
		bV = c5
		goto ab
	}
	c6 = ba
aX:
	h = A
	i = c6
	j = g
	k = c5
	l = f
	n = B
	o = C
	p = 0
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
j:
	hz = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bJ = Fn4552(m, hz, 8560527, 1)
	b = m.M
	a = m.StepsLeft
	if bJ == 0 {
		K = c
		goto af
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(bJ)+8)))
	if hA != 6 {
		K = c
		goto af
	}
	cF = *(*int32)(unsafe.Add(b, uint32(bJ)))
	hB = *(*int32)(unsafe.Add(b, uint32(cF)+12))
	m.StepsLeft = a - 1
	hC = Fn6519(m, cF+16, hB, 0)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	K = hC
af:
	hE = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bK = Fn4552(m, hE, 8808317, 1)
	b = m.M
	a = m.StepsLeft
	if bK == 0 {
		L = c
		goto ag
	}
	hF = int32(*(*uint8)(unsafe.Add(b, uint32(bK)+8)))
	if hF != 6 {
		L = c
		goto ag
	}
	cG = *(*int32)(unsafe.Add(b, uint32(bK)))
	hG = *(*int32)(unsafe.Add(b, uint32(cG)+12))
	m.StepsLeft = a - 1
	hH = Fn6519(m, cG+16, hG, 0)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	L = hH
ag:
	hJ = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bL = Fn4552(m, hJ, 8799504, 1)
	b = m.M
	a = m.StepsLeft
	if bL == 0 {
		N = c
		goto ah
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(bL)+8)))
	if hK != 6 {
		N = c
		goto ah
	}
	cH = *(*int32)(unsafe.Add(b, uint32(bL)))
	hL = *(*int32)(unsafe.Add(b, uint32(cH)+12))
	m.StepsLeft = a - 1
	hM = Fn6519(m, cH+16, hL, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	N = hM
ah:
	hO = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bM = Fn4552(m, hO, 8548174, 5)
	b = m.M
	a = m.StepsLeft
	if bM == 0 {
		O = c
		goto ai
	}
	hP = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+8)))
	if hP != 6 {
		O = c
		goto ai
	}
	cI = *(*int32)(unsafe.Add(b, uint32(bM)))
	hQ = *(*int32)(unsafe.Add(b, uint32(cI)+12))
	m.StepsLeft = a - 1
	hR = Fn6519(m, cI+16, hQ, 0)
	b = m.M
	a = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	O = hR
ai:
	bN = 0
	if O != 0 {
		goto aY
	}
	cJ = 1
aZ:
	if cJ != 0 {
		goto a0
	}
	m.StepsLeft = a - 1
	hV = Fn7072(m, y, 8560527, K)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hX = Fn7072(m, y, 8808317, L)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hZ = Fn7072(m, y, 8799504, N)
	b = m.M
	a = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h1 = Fn7072(m, y, 8548174, O)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h3 = Fn7075(m, y, 8681593, 8740651, 0)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn6994(m, K, L, N, Z)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	U = Fn8066(m, z)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if U == 0 {
		dh = z
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a5 = Fn4552(m, h7, 8530285, 9)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto o
	}
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(a5)+8)))
	if h8 != 6 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(b, uint32(a5)))
	cN = *(*int32)(unsafe.Add(b, uint32(cM)+12))
	if cN == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	h9 = Fn6941(m, z, U, cM+16, cN, Z)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		dj = z
		dk = U
		dl = 0
		goto Y
	}
	cO = *(*int32)(unsafe.Add(b, uint32(a5)))
	ib = *(*int32)(unsafe.Add(b, uint32(cO)+12))
	m.StepsLeft = a - 1
	ic = Fn7076(m, y, 8530285, cO+16, ib)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		aB = c
		aC = c
		goto aj
	}
	cP = 0
	h = cP
	i = cP
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = c
	w = c
	goto b
aK:
	hs = *(*int32)(unsafe.Add(b, uint32(aT)))
	*(*int32)(unsafe.Add(b, uint32(e))) = hs
	cC = 0
	m.StepsLeft = a - 1
	Fn23443(m, cC, 2, 8830325, e)
	b = m.M
	a = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bZ = cC
	goto l
aY:
	cJ = base.B2i32(N == bN) | (base.B2i32(K == bN) | base.B2i32(L == bN))
	goto aZ
a0:
	if K|L|(N|O) == 0 {
		goto a1
	}
	cL = 0
	m.StepsLeft = a - 1
	Fn23443(m, cL, 2, 8548135, cL)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
a1:
	cK = 0
	m.StepsLeft = a - 1
	Fn23443(m, cK, 2, 8694332, cK)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	bZ = c
	goto l
aj:
	iv = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a7 = Fn4552(m, iv, 8775982, 4)
	b = m.M
	a = m.StepsLeft
	if a7 == 0 {
		goto p
	}
	iw = int32(*(*uint8)(unsafe.Add(b, uint32(a7)+8)))
	if iw != 6 {
		goto p
	}
	cU = *(*int32)(unsafe.Add(b, uint32(a7)))
	cV = *(*int32)(unsafe.Add(b, uint32(cU)+12))
	if cV == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	ix = Fn8074(m, z, cU+16, cV)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		bX = aB
		bY = aC
		goto m
	}
	cW = *(*int32)(unsafe.Add(b, uint32(a7)))
	iz = *(*int32)(unsafe.Add(b, uint32(cW)+12))
	m.StepsLeft = a - 1
	iA = Fn7076(m, y, 8775982, cW+16, iz)
	b = m.M
	a = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA == 0 {
		bX = aB
		bY = aC
		goto m
	}
p:
	a8 = 0
	iC = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bR = Fn4552(m, iC, 8528061, 8)
	b = m.M
	a = m.StepsLeft
	if bR == a8 {
		aD = a8
		goto q
	}
	iD = int32(*(*uint8)(unsafe.Add(b, uint32(bR)+8)))
	if iD != 6 {
		aD = a8
		goto q
	}
	cX = *(*int32)(unsafe.Add(b, uint32(bR)))
	iE = *(*int32)(unsafe.Add(b, uint32(cX)+12))
	m.StepsLeft = a - 1
	a9 = Fn6519(m, cX+16, iE, 0)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if a9 == 0 {
		aD = a8
		goto q
	}
	m.StepsLeft = a - 1
	iG = Fn7072(m, y, 8528061, a9)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG == 0 {
		goto aU
	}
	aD = a9
q:
	m.StepsLeft = a - 1
	iI = Fn8069(m, z, U, O, aD)
	b = m.M
	a = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	iK = Fn8814(m, z, 0, Z)
	b = m.M
	a = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	A = aD
	g = z
	cY = iK
	B = K
	C = L
	D = N
	E = O
	F = U
	G = aB
	H = aC
	goto W
o:
	ie = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bO = Fn4552(m, ie, 8413408, 3)
	b = m.M
	a = m.StepsLeft
	if bO == 0 {
		ae = c
		goto ak
	}
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+8)))
	if ig != 6 {
		ae = c
		goto ak
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(bO)))
	ih = *(*int32)(unsafe.Add(b, uint32(cQ)+12))
	m.StepsLeft = a - 1
	ii = Fn6519(m, cQ+16, ih, 0)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ae = ii
ak:
	ik = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bP = Fn4552(m, ik, 8409459, 3)
	b = m.M
	a = m.StepsLeft
	if bP == 0 {
		a6 = c
		goto r
	}
	il = int32(*(*uint8)(unsafe.Add(b, uint32(bP)+8)))
	if il != 6 {
		a6 = c
		goto r
	}
	cR = *(*int32)(unsafe.Add(b, uint32(bP)))
	im = *(*int32)(unsafe.Add(b, uint32(cR)+12))
	m.StepsLeft = a - 1
	aj = Fn6519(m, cR+16, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if ae == 0 {
		a6 = aj
		goto r
	}
	if aj != 0 {
		goto a3
	}
	a6 = aj
r:
	cS = 0
	m.StepsLeft = a - 1
	Fn23443(m, cS, 2, 8409422, cS)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bX = ae
	bY = a6
	goto m
a3:
	bQ = 0
	m.StepsLeft = a - 1
	ip = Fn8081(m, z, U, ae, aj, Z)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	m.StepsLeft = a - 1
	cT = Fn6942(m, z, U, 2, e+28, Z)
	b = m.M
	a = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if cT == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	is = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	it = Fn7076(m, y, 8530285, is, cT)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	aB = ae
	aC = aj
	goto aj
a2:
	h = aD
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
aV:
	m.StepsLeft = a - 1
	aU = Fn8066(m, g)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if aU == 0 {
		goto a4
	}
	aV = 0
	m.StepsLeft = a - 1
	i2 = Fn8088(m, g, aU, V, aV, aV, Z)
	b = m.M
	a = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	i4 = Fn7072(m, y, 8417031, V)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aW = aU
	bV = aV
	goto ab
a4:
	c3 = 0
	h = A
	i = c3
	j = g
	k = c3
	l = f
	n = B
	o = C
	p = V
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
aW:
	c6 = 0
	goto aX
aS:
	h = A
	i = aa
	j = g
	k = 0
	l = f
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
aa:
	aX = *(*int32)(unsafe.Add(b, uint32(S)+72))
	if aX == 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	da = Fn8285(m, S, 3, 0)
	b = m.M
	a = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if da == -1 {
		goto a6
	}
	df = da
a7:
	bb = df
s:
	if bb == 0 {
		goto a8
	}
a9:
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(base.B2i32(R != 0))
	dg = *(*int32)(unsafe.Add(b, uint32(e)+20))
	jA = *(*int32)(unsafe.Add(b, uint32(dg)+28))
	*(*int32)(unsafe.Add(b, uint32(dg)+28)) = jA + 1
	jB = *(*int32)(unsafe.Add(b, uint32(e)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = jB
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ba:
	jC = 1
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(jC)
	m.StepsLeft = a - 1
	jD = Fn6901(m, S)
	b = m.M
	a = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jF = Fn8429(m, S, ab)
	b = m.M
	a = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jH = Fn6902(m, S, e+16)
	b = m.M
	a = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
a5:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624951)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	c9 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 154, c9, c9)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bb = 0
	goto s
a6:
	jp = *(*int32)(unsafe.Add(b, uint32(aX)))
	if jp == 0 {
		goto t
	}
	jq = *(*int32)(unsafe.Add(b, uint32(S)+64))
	db = *(*int32)(unsafe.Add(b, uint32(jq)+116))
	if db != 0 {
		goto bb
	}
	dc = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	if dc == 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(b, uint32(dc)+116))
	if dd == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	jt = m.T0[dd].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	bb = jt
	goto s
t:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624951)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	de = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 150, de, de)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	df = -2
	goto a7
bb:
	m.StepsLeft = a - 1
	jr = m.T0[db].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	bb = jr
	goto s
a8:
	m.StepsLeft = a - 1
	jy = Fn8284(m, S, 1)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto ba
	}
	goto a9
aM:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
X:
	kd = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ke = *(*int32)(unsafe.Add(b, uint32(kd)))
	m.StepsLeft = a - 1
	b1 = Fn4552(m, ke, 8914027, 7)
	b = m.M
	a = m.StepsLeft
	if b1 == 0 {
		goto al
	}
	kf = int32(*(*uint8)(unsafe.Add(b, uint32(b1)+8)))
	if kf != 7 {
		goto al
	}
	m.StepsLeft = a - 1
	Fn11982(m, l1, 8914082, b1)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto c
al:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ki = *(*int32)(unsafe.Add(b, uint32(kh)))
	m.StepsLeft = a - 1
	b2 = Fn4552(m, ki, 8916990, 4)
	b = m.M
	a = m.StepsLeft
	if b2 == 0 {
		goto am
	}
	kj = int32(*(*uint8)(unsafe.Add(b, uint32(b2)+8)))
	if kj != 7 {
		goto am
	}
	m.StepsLeft = a - 1
	Fn11982(m, l1, 8917049, b2)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto c
am:
	kl = *(*int32)(unsafe.Add(b, uint32(d)+16))
	km = *(*int32)(unsafe.Add(b, uint32(kl)))
	m.StepsLeft = a - 1
	b3 = Fn4552(m, km, 8917018, 5)
	b = m.M
	a = m.StepsLeft
	if b3 == 0 {
		goto g
	}
	kn = int32(*(*uint8)(unsafe.Add(b, uint32(b3)+8)))
	if kn != 7 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11982(m, l1, 8917070, b3)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aI, e, b3, aJ, es, aK, et, b4, b5, eu, b6, ev, aL, b7, b8 int32
	var ew, b9, ca, aM, cb, ex, cc, cd, ey, ce, ez, aN, cf, eA, cg, ch int32
	var V, ci, bc, W, aO, eB, cj, ck, bd, be, cl, cm, eC, eD, cn, aP int32
	var co, aQ, cp, eE, eF, cq, eG, bf, cr, eH, cs, ct, eI, aR, l, cu int32
	var ac, cv, J, bg, eJ, eK, cw, eL, eM, bh, eN, eO, cx, eP, eQ, aS int32
	var cy, cz, cA, eR, cB, bi, cC, cD, eS, cE, cF, eT, ad, bj, bk, bl int32
	var r, s, t, u, v, eU, q, K, bm, h, eV, eW, cG, eX, g, eY int32
	var bn, eZ, e0, bo, L, bp, e1, cH, D, e2, cI, e3, cJ, N, e4, cK int32
	var e5, o, O, ae, k, e6, e7, e8, cL, e9, bq, fa, cM, fb, fc, fd int32
	var br, aT, fe, i, w, ff, fg, fh, fi, cN, fj, x, fk, c, fl, fm int32
	var cO, fn, cP, fo, cQ, fp, fq, cR, cS, fr, cT, fs, bs, ft, fu, cU int32
	var fv, fw, cV, fx, fy, cW, fz, fA, cX, cY, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, E, fK, fL, fM, fN, fO, fP, fQ, cZ, fR, c0, X, c1 int32
	var bt, bu, fS, fT, fU, bv, fV, c2, fW, fX, fY, fZ, f0, bw, c3, f1 int32
	var c4, bx, c5, f2, c6, aU, f3, f4, f5, c7, f6, f7, f8, f9, ga, gb int32
	var gc, gd, c8, ge, c9, gf, gg, gh, gi, gj, gk, da, gl, db, gm, gn int32
	var gp, dc, gq, j, gr, gs, gt, gu, by, gv, dd, bz, gw, de, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, bA, gK, df, bB, gL int32
	var dg, gM, gN, gO, gP, gQ, gR, bC, gS, dh, bD, gT, di, gU, gV, gW int32
	var gX, gY, gZ, bE, g0, dj, bF, g1, dk, g2, g3, g4, g5, g6, g7, bG int32
	var g8, dl, bH, g9, dm, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, P, ho, aV, hp, aW, bI, dn, hq, Y, do, hr, hs, ht int32
	var hu, hv, hw, dp, hx, hy, hz, bJ, Z, hA, hB, dq, hC, aX, hD, hE int32
	var hF, hG, aY, aZ, hH, hI, dr, hJ, hK, hL, af, hM, a0, bK, hN, ag int32
	var hO, hP, hQ, ah, hR, hS, hT, hU, hV, hW, hX, hY, hZ, a1, h0, h1 int32
	var h2, h3, ds, h4, dt, a2, h5, bL, h6, h7, h8, h9, bM, bN, ia, ib int32
	var du, ic, id, ie, ai, a3, ig, a4, bO, ih, aj, ii, ij, ik, ak, il int32
	var im, in, io, ip, iq, ir, is, it, a5, iu, dv, dw, iv, iw, ix, iy int32
	var iz, dx, iA, dy, iB, A, iC, dz, al, bP, iD, iE, iF, aa, iG, iH int32
	var iI, dA, iJ, dB, bQ, iK, dC, iL, iM, iN, dD, dE, iO, iP, dF, iQ int32
	var iR, iS, dG, iT, iU, iV, dH, iW, dI, iX, iY, dJ, iZ, bR, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, dK, jb, bS, jc, dL, jd, je int32
	var dM, bT, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, dN, jp, dO, jq int32
	var jr, dP, js, dQ, bU, jt, dR, ju, jv, jw, jx, dS, jy, d, jz, bV int32
	var ab, am, F, an, ao, ap, p, aq, ar, dT, as, at, jA, dU, au, bW int32
	var jB, jC, jD, bX, jE, jF, dV, jG, dW, jH, jI, jJ, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, jK, jL, dX, jM, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, jN, B, a6, y, n, a7, z, a8, a9 int32
	var ba, bY, bZ, jO, d9, jP, ea, jQ, jR, eb, b0, jS, jT, Q, ec, b1 int32
	var jU, jV, jW, bb, ed, ee, ef, jX, aH, jY, jZ, C, eg, j0, j1, j2 int32
	var j3, eh, ei, j4, ej, j5, ek, el, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, em, kh, ki, kj, kk, en, kl, km, kn, eo, ep, eq, R int32
	var G, H, S, T, I, U, ko, kp, kq, kr, ks, kt, er, ku, b2 int32
	_, _, _, _, _, _ = fp, fX, hP, ij, ko, kq
	f = 0
	aI = m.G0
	e = aI + -64
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = f
	b3 = 1
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = b3
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aJ-9) <= 4294967291 {
		goto ad
	}
	aK = l0 + 48
	et = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if et != 6 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(aK)))
	if b6 != 0 {
		aL = b6
		goto x
	}
	ev = *(*int32)(unsafe.Add(b, 12))
	b9 = ev
	ca = 0
af:
	aM = l0 - -64
	cb = 16
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ex != 6 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(b, uint32(aM)))
	if ce != 0 {
		aN = ce
		goto y
	}
	ez = *(*int32)(unsafe.Add(b, 12))
	cg = ez
	ch = 0
ah:
	V = l0 + 80
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ci == 8 {
		goto ai
	}
	cq = ci
aj:
	if cq&255 == 6 {
		goto ak
	}
	bf = 3
	m.StepsLeft = a - 1
	cr = Fn708(m, V, bf)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if cr == 0 {
		goto al
	}
	cs = cr
am:
	aR = 0
	l = cs
n:
	cu = l0 + 112
	ac = 9
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cv == 7 {
		goto an
	}
	if cv != 1 {
		goto ao
	}
	J = 0
ap:
	if aJ == 5 {
		goto g
	}
	bg = l0 + 128
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if eJ == 4 {
		goto aq
	}
	cw = 6
	m.StepsLeft = a - 1
	eL = Fn715(m, bg, aI+-4, cw)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		bj = cw
		bk = bg
		bl = ac
		goto o
	}
ar:
	if uint32(aJ) < 7 {
		goto g
	}
	bh = l0 + 144
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+152)))
	if eN == 4 {
		goto as
	}
	cx = 7
	m.StepsLeft = a - 1
	eP = Fn715(m, bh, aI+-8, cx)
	b = m.M
	a = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		bj = cx
		bk = bh
		bl = ac
		goto o
	}
at:
	if aJ != 8 {
		goto g
	}
	aS = l0 + 160
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+168)))
	if cy != 6 {
		goto au
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aS)))
	if cB == 0 {
		goto g
	}
	bi = cB
av:
	cC = *(*int32)(unsafe.Add(b, uint32(bi)+12))
	cD = bi + 16
	m.StepsLeft = a - 1
	eS = Fn23713(m, cD)
	b = m.M
	a = m.StepsLeft
	if cC != eS {
		goto aw
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	cE = 8
	m.StepsLeft = a - 1
	cF = Fn11827(m, cD, cC, cE)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if cF != 0 {
		q = cF
		K = l1 + cE
		goto z
	}
	ad = 0
	R = ad
	G = ad
	H = e
	S = ad
	T = ad
	I = ad
	U = l
f:
	m.StepsLeft = a - 1
	ko = Fn6327(m, R)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	kq = Fn6327(m, T)
	b = m.M
	a = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if I != 0 {
		goto ax
	}
A:
	m.StepsLeft = a - 1
	Fn8243(m, S)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	er = 0
	if base.B2i32(G == er)|base.B2i32(U == er) != 0 {
		b2 = H
		goto B
	}
	m.StepsLeft = a - 1
	Fn7818(m, G)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	b2 = H
B:
	m.G0 = b2 - -64
	m.StepsLeft = a
	return
z:
	bm = 0
	m.StepsLeft = a - 1
	h = Fn11835(m, l0+96, bm, 9059171, bm, 4)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if h == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	g = Fn11825(m, aR, l, 3)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if g == 0 {
		goto az
	}
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+56)))
	bo = 0
	L = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if base.B2i32(e0&1 == bo)|base.B2i32(L&64 == bo) == bo {
		goto aA
	}
	cH = ca + 16
	m.StepsLeft = a - 1
	D = Fn11839(m, cH, b9, 1, 8554562)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if D == 0 {
		goto aB
	}
	cJ = ch + 16
	m.StepsLeft = a - 1
	N = Fn11839(m, cJ, cg, 2, 8416217)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if N == 0 {
		goto aC
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+60))
	O = 0
	ae = 524334
	m.StepsLeft = a - 1
	k = Fn11964(m, O, O)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if k == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	m.StepsLeft = a - 1
	e7 = Fn11953(m, k)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	if o&524288 != 0 {
		goto aD
	}
aE:
	if h == 0 {
		ab = D
		am = g
		F = k
		an = e
		ao = h
		ap = N
		p = q
		aq = J
		ar = l
		dT = ae
		as = K
		at = L
		goto C
	}
	aT = 0
	fe = m.G0
	i = fe - 112
	m.G0 = i
	if k != 0 {
		goto aF
	}
	w = aT
aG:
	m.StepsLeft = a - 1
	ff = Fn8483(m, g, h)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	x = Fn11953(m, k)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if x == 0 {
		d = aT
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6600(m, 45858548)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if c == 0 {
		goto aI
	}
	cQ = -1
	m.StepsLeft = a - 1
	fp = Fn7932(m, g, cQ, cQ)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, uint32(g)+112))
	*(*int32)(unsafe.Add(b, uint32(g)+112)) = cR + 1
	if base.B2i32(0 < cR) == 0 {
		d = c
		goto b
	}
	cS = *(*int32)(unsafe.Add(b, uint32(h)+28))
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = cS + 1
	if base.B2i32(0 < cS) == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	m.StepsLeft = a - 1
	cT = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bs = 0
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = cT
	if cT == bs {
		goto aK
	}
	if o&65536 != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	cW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	fz = Fn11978(m, cW+4, g)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		d = c
		goto b
	}
	cX = cW
	cY = 0
aM:
	*(*int32)(unsafe.Add(b, uint32(cX))) = cY
	m.StepsLeft = a - 1
	fB = Fn8257(m, h, i+48)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB <= 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(b, uint32(i)+48))
	m.StepsLeft = a - 1
	fI = Fn6573(m, fH)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn8034(m, fI)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if E == 0 {
		goto aO
	}
	fP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8044(m, fP, E)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if cZ == 0 {
		goto aP
	}
	fR = *(*int32)(unsafe.Add(b, uint32(cZ)))
	c0 = fR
aQ:
	if c0 <= 0 {
		goto aR
	}
	X = 0
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = i + 108
	bt = 0
	bu = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if base.B2i32(bu == bt)|base.B2i32(X < bt) != 0 {
		bv = bt
		goto D
	}
	fS = *(*int32)(unsafe.Add(b, uint32(bu)))
	if fS <= X {
		bv = 0
		goto D
	}
	fT = *(*int32)(unsafe.Add(b, uint32(bu)+4))
	fU = *(*int32)(unsafe.Add(b, uint32(fT+X<<2)))
	bv = fU
D:
	if c1 != 0 {
		goto aT
	}
aU:
	c2 = i + 48
	fW = *(*int32)(unsafe.Add(b, uint32(i)+108))
	m.StepsLeft = a - 1
	fX = Fn6580(m, c2, 50, fW, 0)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fZ = Fn8590(m, E, c2)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ != 0 {
		bx = X
		goto E
	}
	bw = X + 1
	c3 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if c3 == 0 {
		goto aV
	}
	f1 = *(*int32)(unsafe.Add(b, uint32(c3)))
	c4 = f1
aW:
	if bw < c4 {
		X = bw
		goto aS
	}
	bx = bw
E:
	c5 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if c5 == 0 {
		goto aX
	}
	f2 = *(*int32)(unsafe.Add(b, uint32(c5)))
	c6 = f2
aY:
	if c6 != bx {
		goto F
	}
	m.StepsLeft = a - 1
	aU = Fn6600(m, 45663472)
	b = m.M
	a = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if aU == 0 {
		goto aZ
	}
	m.StepsLeft = a - 1
	Fn8044(m, aU, E)
	b = m.M
	a = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	f9 = Fn6273(m, f8, aU)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn8040(m, aU)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524303, c8, c8)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a - 1
	Fn6652(m, d, 45858548)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	bV = aT
G:
	m.G0 = i + 112
	if bV != 0 {
		ab = D
		am = g
		F = k
		an = e
		ao = h
		ap = N
		p = q
		aq = J
		ar = l
		dT = ae
		as = K
		at = L
		goto C
	}
	av = D
	aw = g
	ax = k
	ay = e
	az = h
	aA = N
	aB = q
	aC = J
	aD = l
	aE = 99
	aF = K
	aG = L
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8412169)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dX = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, aE, dX, dX)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	dY = av
	dZ = aw
	d0 = ax
	d1 = ay
	d2 = az
	d3 = aA
	d4 = aB
	d5 = aC
	d6 = aD
	d7 = aF
	d8 = aG
a0:
	m.StepsLeft = a - 1
	Fn11960(m, d0)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	B = dY
	a6 = dZ
	y = 0
	n = d1
	a7 = d2
	z = d3
	a8 = d4
	a9 = d5
	ba = d6
	bY = d7
	bZ = d8
H:
	if y == 0 {
		goto a1
	}
	ea = 0
	m.StepsLeft = a - 1
	jQ = Fn6341(m, B, 1, ea, ea)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ != 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(b, uint32(n)+56))
	if base.B2i32(a9 == 0)|base.B2i32(eb != 1) != 0 {
		ek = eb
		goto I
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(a9)))
	jS = *(*int32)(unsafe.Add(b, uint32(b0)+20))
	jT = *(*int32)(unsafe.Add(b, uint32(b0)+16))
	Q = jT
	ec = 0
	b1 = jS
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b1 == 0 {
		goto a3
	}
	jV = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+8)))
	if jV&4 != 0 {
		goto a4
	}
	jW = *(*int32)(unsafe.Add(b, uint32(Q)+20))
	bb = jW
	ed = Q + 24
a5:
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+8)))
	if ee != 6 {
		goto a6
	}
	aH = *(*int32)(unsafe.Add(b, uint32(Q)))
	jY = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+4)))
	if jY&64 != 0 {
		C = aH
		goto J
	}
	jZ = *(*int32)(unsafe.Add(b, uint32(aH)))
	*(*int32)(unsafe.Add(b, uint32(aH))) = jZ + 1
	C = aH
J:
	if bb != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(b, uint32(n)+32)) = C + 16
	m.StepsLeft = a - 1
	j2 = Fn6354(m, z, 9031526, n+32)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	eh = j2
a8:
	ei = *(*int32)(unsafe.Add(b, uint32(C)+4))
	if ei&64 != 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(C)))
	ej = j4 - 1
	*(*int32)(unsafe.Add(b, uint32(C))) = ej
	if ej != 0 {
		goto p
	}
	if ei&128 != 0 {
		goto a9
	}
	m.StepsLeft = a - 1
	Fn4982(m, C)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
p:
	if eh < 0 {
		goto d
	}
ba:
	Q = ed
	ec = bb
	b1 = b1 - 1
	goto a2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	q = 0
	K = l1 + 8
	goto z
c:
	m.StepsLeft = a - 1
	Fn691(m, v, s, t, r, u)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	b2 = e
	goto B
o:
	r = 0
	s = bj
	t = f
	u = bk
	v = bl
	goto c
ad:
	m.StepsLeft = a - 1
	Fn690(m, 5, 8)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es == 0 {
		bj = f
		bk = f
		bl = b3
		goto o
	}
a:
	m.StepsLeft = a
	return
x:
	b7 = 16
	b8 = *(*int32)(unsafe.Add(b, uint32(aL)+12))
	m.StepsLeft = a - 1
	ew = Fn23713(m, aL+b7)
	b = m.M
	a = m.StepsLeft
	if b8 == ew {
		b9 = b8
		ca = aL
		goto af
	}
	r = b7
	s = 1
	t = f
	u = aK
	v = 9
	goto c
ae:
	b4 = 1
	m.StepsLeft = a - 1
	b5 = Fn708(m, aK, b4)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if b5 != 0 {
		aL = b5
		goto x
	}
	r = 16
	s = b4
	t = f
	u = aK
	v = 9
	goto c
y:
	cf = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	m.StepsLeft = a - 1
	eA = Fn23713(m, aN+16)
	b = m.M
	a = m.StepsLeft
	if cf == eA {
		cg = cf
		ch = aN
		goto ah
	}
	r = cb
	s = 2
	t = f
	u = aM
	v = 9
	goto c
ag:
	cc = 2
	m.StepsLeft = a - 1
	cd = Fn708(m, aM, cc)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if cd != 0 {
		aN = cd
		goto y
	}
	r = cb
	s = cc
	t = f
	u = aM
	v = 9
	goto c
al:
	ct = *(*int32)(unsafe.Add(b, _consts[14]))
	if ct == 0 {
		goto bb
	}
	eI = *(*int32)(unsafe.Add(b, uint32(ct)+4))
	r = 0
	s = bf
	t = eI + 16
	u = V
	v = 5
	goto c
ai:
	bc = *(*int32)(unsafe.Add(b, uint32(V)))
	W = *(*int32)(unsafe.Add(b, _consts[14]))
	if W == 0 {
		aR = bc
		l = f
		goto n
	}
	aO = *(*int32)(unsafe.Add(b, uint32(bc)+16))
	if aO == W {
		aR = bc
		l = f
		goto n
	}
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(W)+16)))
	if eB&1 != 0 {
		goto bc
	}
	cn = aO
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(cn)+8))
	co = base.B2i32(aP == W)
	if aP == W {
		aQ = co
		goto q
	}
	if aP != 0 {
		cn = aP
		goto bd
	}
	aQ = co
q:
	cp = aQ
be:
	if cp != 0 {
		goto bf
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	cq = eF
	goto aj
bc:
	cj = *(*int32)(unsafe.Add(b, uint32(aO)+272))
	if cj == 0 {
		goto bg
	}
	ck = cj + 1
	bd = 0
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = ck - 1
	cl = 0
	cm = base.B2i32(be != cl)
	if be == cl {
		aQ = cm
		goto q
	}
	eC = *(*int32)(unsafe.Add(b, uint32(aO)+288))
	eD = *(*int32)(unsafe.Add(b, uint32(eC+bd)))
	if eD != W {
		ck = be
		bd = bd + 4
		goto bh
	}
	aQ = cm
	goto q
bg:
	cp = 0
	goto be
bf:
	eE = *(*int32)(unsafe.Add(b, uint32(V)))
	aR = eE
	l = f
	goto n
ak:
	eG = *(*int32)(unsafe.Add(b, uint32(V)))
	cs = eG
	goto am
bb:
	r = 34
	s = bf
	t = f
	u = V
	v = 9
	goto c
an:
	J = cu
	goto ap
ao:
	r = 7
	s = 5
	t = f
	u = cu
	v = ac
	goto c
aq:
	eK = *(*int32)(unsafe.Add(b, uint32(bg)))
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = eK
	goto ar
as:
	eO = *(*int32)(unsafe.Add(b, uint32(bh)))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = eO
	goto at
au:
	if cy == 1 {
		goto g
	}
	cz = 8
	m.StepsLeft = a - 1
	cA = Fn708(m, aS, cz)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if cA != 0 {
		bi = cA
		goto av
	}
	r = 17
	s = cz
	t = f
	u = aS
	v = ac
	goto c
aw:
	r = 17
	s = 8
	t = f
	u = aS
	v = ac
	goto c
K:
	eq = 0
	R = eq
	G = eo
	H = e
	S = ep
	T = eq
	I = q
	U = l
	goto f
L:
	eo = bm
	ep = 0
	goto K
ay:
	eW = *(*int32)(unsafe.Add(b, _consts[15]))
	if eW != 0 {
		goto L
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn23443(m, cG, 2, 8404216, cG)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto L
az:
	bn = 0
	m.StepsLeft = a - 1
	Fn23443(m, bn, 2, 8748873, bn)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	eo = bn
	ep = h
	goto K
aA:
	bp = 0
	m.StepsLeft = a - 1
	Fn23443(m, bp, 2, 8649269, bp)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	R = bp
	G = g
	H = e
	S = h
	T = 0
	I = q
	U = l
	goto f
aB:
	*(*int32)(unsafe.Add(b, uint32(e))) = cH
	cI = 0
	m.StepsLeft = a - 1
	Fn23443(m, cI, 2, 9009374, e)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	R = cI
	G = g
	H = e
	S = h
	T = 0
	I = q
	U = l
	goto f
aC:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = cJ
	cK = 0
	m.StepsLeft = a - 1
	Fn23443(m, cK, 2, 9009344, aI+-48)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	R = D
	G = g
	H = e
	S = h
	T = cK
	I = q
	U = l
	goto f
aD:
	m.StepsLeft = a - 1
	cL = Fn6571(m, 787)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bq = Fn11970(m, k)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if bq == 0 {
		br = O
		goto M
	}
	if cL != 0 {
		goto bi
	}
bj:
	br = 1
M:
	if br == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	goto aE
bi:
	m.StepsLeft = a - 1
	cM = Fn6554(m, cL)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if cM == 0 {
		br = O
		goto M
	}
	fc = *(*int32)(unsafe.Add(b, uint32(bq)))
	m.StepsLeft = a - 1
	Fn6561(m, fc)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bq))) = cM
	goto bj
C:
	if p == 0 {
		goto bk
	}
	jA = *(*int32)(unsafe.Add(b, uint32(p)))
	dU = jA
bl:
	if 0 < dU {
		goto bm
	}
bn:
	if o&64 == 0 {
		goto bo
	}
bp:
	if o&20480 != 0 {
		B = ab
		a6 = am
		y = F
		n = an
		a7 = ao
		z = ap
		a8 = p
		a9 = aq
		ba = ar
		bY = as
		bZ = at
		goto H
	}
	m.StepsLeft = a - 1
	jI = Fn11944(m, F, ab, o)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 0 {
		B = ab
		a6 = am
		y = F
		n = an
		a7 = ao
		z = ap
		a8 = p
		a9 = aq
		ba = ar
		bY = as
		bZ = at
		goto H
	}
	dY = ab
	dZ = am
	d0 = F
	d1 = an
	d2 = ao
	d3 = ap
	d4 = p
	d5 = aq
	d6 = ar
	d7 = as
	d8 = at
	goto a0
aF:
	w = k + 8
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cN = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 136, cN, cN)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bV = aT
	goto G
aI:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, cO, 8542751)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524301, cP, cP)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	d = cO
	goto b
aJ:
	m.StepsLeft = a - 1
	Fn7818(m, g)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = c
	goto b
aK:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cU = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524294, cU, cU)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = c
	goto b
aL:
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	fw = *(*int32)(unsafe.Add(b, uint32(x)))
	if fw <= 2 {
		goto bq
	}
br:
	cV = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	fx = Fn11979(m, cV+4, g)
	b = m.M
	a = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		d = c
		goto b
	}
	cX = cV
	cY = 1
	goto aM
bq:
	*(*int32)(unsafe.Add(b, uint32(x))) = 3
	goto br
aN:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(i))) = fF
	m.StepsLeft = a - 1
	Fn11752(m, 46, 128, 8787109, i)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = c
	goto b
aO:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(i)+48))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = fN
	m.StepsLeft = a - 1
	Fn11752(m, 46, 128, 8787121, i+16)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = c
	goto b
aP:
	c0 = -1
	goto aQ
aR:
	bx = 0
	goto E
aT:
	fV = *(*int32)(unsafe.Add(b, uint32(bv)))
	*(*int32)(unsafe.Add(b, uint32(c1))) = fV
	goto aU
aV:
	c4 = -1
	goto aW
F:
	c9 = o & 262144
	if c9 != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	gf = Fn11954(m, c, 0)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(i)+32)) = gj
	m.StepsLeft = a - 1
	Fn11752(m, 46, 195, 8787109, i+32)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	d = c
	goto b
aX:
	c6 = -1
	goto aY
aZ:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c7 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524301, c7, c7)
	b = m.M
	a = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	d = c
	goto b
N:
	da = o & 256
	if da != 0 {
		goto j
	}
	gl = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if gl != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	db = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = db
	if db != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dc = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524303, dc, dc)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	d = c
	goto b
j:
	if o&2 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	i7 = Fn11973(m, k, g)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dK = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524334, dK, dK)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	d = c
	goto b
O:
	if o&512 == 0 {
		goto bs
	}
bt:
	if o&4194304 != 0 {
		goto bu
	}
bv:
	if o&1048576 == 0 {
		goto bw
	}
	m.StepsLeft = a - 1
	hy = Fn8590(m, E, 8951619)
	b = m.M
	a = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if hy == 0 {
		goto bx
	}
	bJ = 524342
	m.StepsLeft = a - 1
	Z = Fn6600(m, 45862220)
	b = m.M
	a = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if Z == 0 {
		aY = 0
		aZ = bJ
		goto r
	}
	hB = *(*int32)(unsafe.Add(b, uint32(Z)))
	if hB != 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	dq = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Z))) = dq
	if dq != 0 {
		goto Q
	}
	aY = 0
	aZ = 524303
r:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448696)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = a - 1
	Fn11752(m, 54, aZ, dr, dr)
	b = m.M
	a = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11922(m, Z)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11920(m, aY)
	b = m.M
	a = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	af = 0
by:
	if af == 0 {
		d = c
		goto b
	}
	hM = m.G0
	a0 = hM - 16
	m.G0 = a0
	m.StepsLeft = a - 1
	bK = Fn11921(m, af, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if bK <= 0 {
		a1 = O
		goto s
	}
	m.StepsLeft = a - 1
	ag = Fn11754(m, bK, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if ag == 0 {
		a1 = O
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = ag
	m.StepsLeft = a - 1
	hP = Fn11921(m, af, a0+12)
	b = m.M
	a = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn6429(m)
	b = m.M
	a = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if ah != 0 {
		goto bz
	}
bA:
	m.StepsLeft = a - 1
	Fn6430(m, ah)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, ag, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	a1 = O
s:
	m.G0 = a0 + 16
	m.StepsLeft = a - 1
	Fn11922(m, af)
	b = m.M
	a = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dv = a1
bB:
	if dv == 0 {
		d = c
		goto b
	}
bw:
	if o&32768 == 0 {
		goto j
	}
	dw = 0
	iv = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	iw = Fn6581(m, iv)
	b = m.M
	a = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iw != 22 {
		goto bC
	}
	dy = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if dy == 0 {
		A = dw
		goto R
	}
	iB = *(*int32)(unsafe.Add(b, uint32(dy)+20))
	A = iB
R:
	if A == 0 {
		goto bD
	}
	iC = *(*int32)(unsafe.Add(b, uint32(A)))
	dz = iC
bE:
	if 0 < dz {
		goto bF
	}
bG:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428685)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	dJ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 131, dJ, dJ)
	b = m.M
	a = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	bR = 0
S:
	if bR == 0 {
		d = c
		goto b
	}
	i0 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	i1 = *(*int32)(unsafe.Add(b, uint32(i0)+8))
	i2 = *(*int32)(unsafe.Add(b, uint32(i1)))
	m.StepsLeft = a - 1
	i3 = Fn11931(m, c, 50, 6, i2, -1)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 <= 0 {
		d = c
		goto b
	}
	if o&278528 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i5 = Fn11955(m, c)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 == 0 {
		d = c
		goto b
	}
	goto j
bx:
	dt = 524342
	m.StepsLeft = a - 1
	a2 = Fn6600(m, 45862296)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if a2 == 0 {
		goto bH
	}
	m.StepsLeft = a - 1
	bL = Fn11928(m, E, g)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if bL == 0 {
		goto bI
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(a2)))
	m.StepsLeft = a - 1
	h8 = Fn6273(m, h7, bL)
	b = m.M
	a = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 == 0 {
		goto bJ
	}
	ai = a2
bK:
	if ai == 0 {
		d = c
		goto b
	}
	a3 = 0
	ig = m.G0
	a4 = ig - 16
	m.G0 = a4
	m.StepsLeft = a - 1
	bO = Fn11925(m, ai, a3)
	b = m.M
	a = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if bO <= 0 {
		a5 = a3
		goto t
	}
	m.StepsLeft = a - 1
	aj = Fn11754(m, bO, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if aj == 0 {
		a5 = a3
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(a4)+12)) = aj
	m.StepsLeft = a - 1
	ij = Fn11925(m, ai, a4+12)
	b = m.M
	a = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6429(m)
	b = m.M
	a = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if ak != 0 {
		goto bL
	}
bM:
	m.StepsLeft = a - 1
	Fn6430(m, ak)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, aj, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	a5 = a3
t:
	m.G0 = a4 + 16
	m.StepsLeft = a - 1
	Fn11926(m, ai)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	dv = a5
	goto bB
T:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524334, ds, ds)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	d = c
	goto b
bN:
	m.StepsLeft = a - 1
	Fn6276(m, bI, 7681)
	b = m.M
	a = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto T
bs:
	*(*int32)(unsafe.Add(b, uint32(i)+48)) = 0
	j = i + 48
	m.StepsLeft = a - 1
	gr = Fn6573(m, 427)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gt = Fn8031(m, gr)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	by = Fn8042(m, 427, -1, 0)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if by == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(b, uint32(j)))
	if dd == 0 {
		goto bO
	}
	de = dd
bP:
	m.StepsLeft = a - 1
	gx = Fn6273(m, de, by)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto U
	}
bQ:
	m.StepsLeft = a - 1
	Fn8040(m, by)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	aW = 0
u:
	bI = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if aW == 0 {
		goto bN
	}
	dn = 0
	hq = m.G0
	Y = hq - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(b, uint32(Y)+12)) = dn
	m.StepsLeft = a - 1
	do = Fn6595(m, bI, Y+12, 45663544)
	b = m.M
	a = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if 0 < do {
		goto bR
	}
	dp = dn
bS:
	m.G0 = Y + 16
	m.StepsLeft = a - 1
	Fn6276(m, bI, 7681)
	b = m.M
	a = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if dp == 0 {
		goto T
	}
	goto bt
k:
	m.StepsLeft = a - 1
	Fn8040(m, aV)
	b = m.M
	a = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aW = 0
	goto u
h:
	m.StepsLeft = a - 1
	Fn6430(m, 0)
	b = m.M
	a = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	aW = 0
	goto u
U:
	m.StepsLeft = a - 1
	gA = Fn11956(m, j, 982)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gC = Fn11956(m, j, 983)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gE = Fn11956(m, j, 809)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gG = Fn6573(m, 813)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gI = Fn8031(m, gG)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI == 0 {
		goto V
	}
	m.StepsLeft = a - 1
	bA = Fn8042(m, 813, -1, 0)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if bA == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(b, uint32(j)))
	if df == 0 {
		goto bT
	}
	dg = df
bU:
	m.StepsLeft = a - 1
	gM = Fn6273(m, dg, bA)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		goto V
	}
bV:
	aV = bA
	goto k
bO:
	m.StepsLeft = a - 1
	bz = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bz
	if bz == 0 {
		goto bQ
	}
	de = bz
	goto bP
e:
	aW = P
	goto u
V:
	m.StepsLeft = a - 1
	gO = Fn6573(m, 423)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gQ = Fn8031(m, gO)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ == 0 {
		goto W
	}
	m.StepsLeft = a - 1
	bC = Fn8042(m, 423, -1, 0)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if bC == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(b, uint32(j)))
	if dh == 0 {
		goto bW
	}
	di = dh
bX:
	m.StepsLeft = a - 1
	gU = Fn6273(m, di, bC)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		goto W
	}
bY:
	aV = bC
	goto k
bT:
	m.StepsLeft = a - 1
	bB = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bB
	if bB == 0 {
		goto bV
	}
	dg = bB
	goto bU
W:
	m.StepsLeft = a - 1
	gW = Fn6573(m, 419)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gY = Fn8031(m, gW)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		goto X
	}
	m.StepsLeft = a - 1
	bE = Fn8042(m, 419, -1, 0)
	b = m.M
	a = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if bE == 0 {
		goto h
	}
	dj = *(*int32)(unsafe.Add(b, uint32(j)))
	if dj == 0 {
		goto bZ
	}
	dk = dj
b0:
	m.StepsLeft = a - 1
	g2 = Fn6273(m, dk, bE)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != 0 {
		goto X
	}
b1:
	aV = bE
	goto k
bW:
	m.StepsLeft = a - 1
	bD = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bD
	if bD == 0 {
		goto bY
	}
	di = bD
	goto bX
X:
	m.StepsLeft = a - 1
	g4 = Fn6573(m, 44)
	b = m.M
	a = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g6 = Fn8031(m, g4)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	bG = Fn8042(m, 44, -1, 0)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if bG == 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)))
	if dl == 0 {
		goto b2
	}
	dm = dl
b3:
	m.StepsLeft = a - 1
	ha = Fn6273(m, dm, bG)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha != 0 {
		goto Y
	}
b4:
	aV = bG
	goto k
bZ:
	m.StepsLeft = a - 1
	bF = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bF
	if bF == 0 {
		goto b1
	}
	dk = bF
	goto b0
Y:
	m.StepsLeft = a - 1
	hc = Fn6573(m, 37)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	he = Fn8031(m, hc)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he != 0 {
		goto b5
	}
b6:
	m.StepsLeft = a - 1
	hi = Fn11958(m, j, 37, 64)
	b = m.M
	a = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	hk = Fn11958(m, j, 31, -1)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	hm = Fn11958(m, j, 37, 40)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	P = hm
	goto e
b2:
	m.StepsLeft = a - 1
	bH = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bH
	if bH == 0 {
		goto b4
	}
	dm = bH
	goto b3
b5:
	m.StepsLeft = a - 1
	hg = Fn11957(m, j, 37, 128)
	b = m.M
	a = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == 0 {
		P = f
		goto e
	}
	goto b6
bR:
	hs = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	m.StepsLeft = a - 1
	ht = Fn11931(m, c, 167, 16, hs, do)
	b = m.M
	a = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	m.StepsLeft = a - 1
	Fn11758(m, hv, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dp = ht
	goto bS
bu:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 1
	goto bv
Q:
	m.StepsLeft = a - 1
	aX = Fn11927(m, g)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if aX == 0 {
		aY = aX
		aZ = bJ
		goto r
	}
	hE = *(*int32)(unsafe.Add(b, uint32(Z)))
	m.StepsLeft = a - 1
	hF = Fn6273(m, hE, aX)
	b = m.M
	a = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF == 0 {
		aY = aX
		aZ = bJ
		goto r
	}
	af = Z
	goto by
b7:
	m.StepsLeft = a - 1
	Fn11758(m, ag, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	hX = Fn11931(m, c, 223, 16, ah, -1)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, ah)
	b = m.M
	a = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	a1 = hX
	goto s
bz:
	m.StepsLeft = a - 1
	hS = Fn6427(m, ah, ag, bK)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS != 0 {
		goto b7
	}
	goto bA
v:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448748)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	du = 0
	m.StepsLeft = a - 1
	Fn11752(m, 54, bN, du, du)
	b = m.M
	a = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11926(m, a2)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11924(m, bM)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ai = 0
	goto bK
bH:
	bM = 0
	bN = dt
	goto v
bI:
	bM = 0
	bN = dt
	goto v
bJ:
	bM = bL
	bN = 524303
	goto v
b8:
	m.StepsLeft = a - 1
	Fn11758(m, aj, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ir = Fn11931(m, c, 1086, 16, ak, -1)
	b = m.M
	a = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, ak)
	b = m.M
	a = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	a5 = ir
	goto t
bL:
	m.StepsLeft = a - 1
	im = Fn6427(m, ak, aj, bO)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im != 0 {
		goto b8
	}
	goto bM
bC:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8766790)
	b = m.M
	a = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dx = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 108, dx, dx)
	b = m.M
	a = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	A = dw
	goto R
bD:
	dz = -1
	goto bE
bF:
	al = 0
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = 0
	if base.B2i32(A == bP)|base.B2i32(al < bP) != 0 {
		aa = bP
		goto Z
	}
	iD = *(*int32)(unsafe.Add(b, uint32(A)))
	if iD <= al {
		aa = 0
		goto Z
	}
	iE = *(*int32)(unsafe.Add(b, uint32(A)+4))
	iF = *(*int32)(unsafe.Add(b, uint32(iE+al<<2)))
	aa = iF
Z:
	if aa == c {
		goto w
	}
	iG = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	m.StepsLeft = a - 1
	iH = Fn6277(m, iG)
	b = m.M
	a = m.StepsLeft
	if iH < 0 {
		goto w
	}
	iI = *(*int32)(unsafe.Add(b, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(b, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	dB = *(*int32)(unsafe.Add(b, uint32(iJ)))
	bQ = *(*int32)(unsafe.Add(b, uint32(dA)+12))
	iK = *(*int32)(unsafe.Add(b, uint32(dB)+12))
	dC = bQ - iK
	if dC != 0 {
		goto ca
	}
	if bQ == 0 {
		goto cb
	}
	iL = *(*int32)(unsafe.Add(b, uint32(dA)+16))
	iM = *(*int32)(unsafe.Add(b, uint32(dB)+16))
	m.StepsLeft = a - 1
	iN = Fn23700(m, iL, iM, bQ)
	b = m.M
	a = m.StepsLeft
	dD = iN
cc:
	dE = dD
cd:
	if dE != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	iO = Fn6571(m, 51)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dF = Fn11932(m, aa, iO, 4)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if dF == 0 {
		goto ce
	}
	m.StepsLeft = a - 1
	iU = Fn11931(m, c, 51, 4, dF, -1)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bR = base.B2i32(iU != 0)
	goto S
w:
	dH = al + 1
	if A == 0 {
		goto cf
	}
	iW = *(*int32)(unsafe.Add(b, uint32(A)))
	dI = iW
cg:
	if dH < dI {
		al = dH
		goto b9
	}
	goto bG
ca:
	dD = dC
	goto cc
cb:
	dE = 0
	goto cd
ce:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8428685)
	b = m.M
	a = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	dG = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 114, dG, dG)
	b = m.M
	a = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	bR = 0
	goto S
cf:
	dI = -1
	goto cg
P:
	if c9 == 0 {
		goto aa
	}
	bS = c + 40
	if da != 0 {
		goto ch
	}
	jl = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	jm = Fn8591(m, E)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if w == 0 {
		goto ci
	}
	jo = *(*int32)(unsafe.Add(b, uint32(w)))
	dN = jo
cj:
	if w == 0 {
		goto ck
	}
	jp = *(*int32)(unsafe.Add(b, uint32(w)+4))
	dO = jp
cl:
	m.StepsLeft = a - 1
	jq = Fn7604(m, jl, bS, jm, dN, dO, h)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq <= 0 {
		goto cm
	}
	dP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	js = *(*int32)(unsafe.Add(b, uint32(dP)+12))
	*(*int32)(unsafe.Add(b, uint32(dP)+12)) = js | 1024
aa:
	dQ = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if dQ == 0 {
		goto cn
	}
	dR = dQ
co:
	m.StepsLeft = a - 1
	ju = Fn6273(m, dR, c)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju == 0 {
		goto ab
	}
	bV = c
	goto G
ch:
	if w == 0 {
		goto cp
	}
	jc = *(*int32)(unsafe.Add(b, uint32(w)))
	dL = jc
cq:
	jd = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if w == 0 {
		goto cr
	}
	je = *(*int32)(unsafe.Add(b, uint32(w)+4))
	dM = je
cs:
	m.StepsLeft = a - 1
	bT = Fn8423(m, dL, jd, dM)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bT
	if bT == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	jg = Fn7597(m, bT)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		d = c
		goto b
	}
	ji = *(*int32)(unsafe.Add(b, uint32(bS)))
	m.StepsLeft = a - 1
	jj = Fn8438(m, ji, E)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if 0 < jj {
		goto aa
	}
	d = c
	goto b
cp:
	dL = 0
	goto cq
cr:
	dM = 0
	goto cs
ci:
	dN = 0
	goto cj
ck:
	dO = 0
	goto cl
cm:
	*(*int32)(unsafe.Add(b, uint32(bS))) = 0
	d = c
	goto b
ab:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8542751)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dS = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524303, dS, dS)
	b = m.M
	a = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	d = c
	goto b
cn:
	m.StepsLeft = a - 1
	bU = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = bU
	if bU == 0 {
		goto ab
	}
	dR = bU
	goto co
bk:
	dU = -1
	goto bl
bm:
	au = 0
ct:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = 0
	if base.B2i32(p == bW)|base.B2i32(au < bW) != 0 {
		bX = bW
		goto ac
	}
	jB = *(*int32)(unsafe.Add(b, uint32(p)))
	if jB <= au {
		bX = 0
		goto ac
	}
	jC = *(*int32)(unsafe.Add(b, uint32(p)+4))
	jD = *(*int32)(unsafe.Add(b, uint32(jC+au<<2)))
	bX = jD
ac:
	m.StepsLeft = a - 1
	jE = Fn11973(m, F, bX)
	b = m.M
	a = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if jE == 0 {
		av = ab
		aw = am
		ax = F
		ay = an
		az = ao
		aA = ap
		aB = p
		aC = aq
		aD = ar
		aE = dT
		aF = as
		aG = at
		goto i
	}
	dV = au + 1
	if p == 0 {
		goto cu
	}
	jG = *(*int32)(unsafe.Add(b, uint32(p)))
	dW = jG
cv:
	if dV < dW {
		au = dV
		goto ct
	}
	goto bn
cu:
	dW = -1
	goto cv
bo:
	m.StepsLeft = a - 1
	Fn11966(m, F)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto bp
a1:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	d9 = 0
	m.StepsLeft = a - 1
	Fn23443(m, d9, 2, 9009699, d9)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	R = B
	G = a6
	H = n
	S = a7
	T = z
	I = a8
	U = ba
	goto f
l:
	m.StepsLeft = a - 1
	Fn11960(m, y)
	b = m.M
	a = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	R = B
	G = a6
	H = n
	S = a7
	T = z
	I = a8
	U = ba
	goto f
d:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto l
I:
	el = bZ & 20480
	switch ek {
	case 0:
		goto cw
	case 1:
		goto cx
	case 2:
		goto cy
	default:
	}
	en = 0
	m.StepsLeft = a - 1
	Fn23443(m, en, 2, 8649244, en)
	b = m.M
	a = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto l
a3:
	jU = *(*int32)(unsafe.Add(b, uint32(n)+56))
	ek = jU
	goto I
a4:
	bb = ec
	ed = Q + 16
	goto a5
a6:
	if ee == 0 {
		goto ba
	}
	m.StepsLeft = a - 1
	ef = Fn4720(m, Q)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if ef != 0 {
		C = ef
		goto J
	}
	goto l
a7:
	eg = 16
	*(*int32)(unsafe.Add(b, uint32(n)+52)) = C + eg
	*(*int32)(unsafe.Add(b, uint32(n)+48)) = bb + eg
	m.StepsLeft = a - 1
	j0 = Fn6354(m, z, 9030441, n+48)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eh = j0
	goto a8
a9:
	m.StepsLeft = a - 1
	Fn23726(m, C)
	b = m.M
	a = m.StepsLeft
	goto p
m:
	*(*int32)(unsafe.Add(b, uint32(bY))) = 3
	goto l
cy:
	if el == 16384 {
		goto cz
	}
cA:
	em = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if em&4096 != 0 {
		goto cB
	}
	m.StepsLeft = a - 1
	kj = Fn11877(m, z, y)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj == 0 {
		goto d
	}
	goto m
cw:
	if el == 16384 {
		goto cC
	}
cD:
	m.StepsLeft = a - 1
	kc = Fn11876(m, z, y)
	b = m.M
	a = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 1 {
		goto d
	}
	goto m
cx:
	j6 = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	j7 = Fn11879(m, z, y, B, j6)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if j7 == 0 {
		goto d
	}
	goto m
cC:
	j9 = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	ka = Fn11944(m, y, B, j9)
	b = m.M
	a = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka != 1 {
		goto d
	}
	goto cD
cz:
	ke = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	kf = Fn11944(m, y, B, ke)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf != 1 {
		goto d
	}
	goto cA
cB:
	m.StepsLeft = a - 1
	kh = Fn11878(m, z, y, B, em)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if kh == 0 {
		goto d
	}
	goto m
ax:
	m.StepsLeft = a - 1
	Fn6276(m, I, 3584)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn15160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ha, t0, g, hb, hc, hd, c7, t1, t2, he, c8, t3, c9, hf, hg, da int32
	var t4, t5, t6, hh, aZ, db, dc, dd, t7, t8, t9, hi, de, hj, df, hk int32
	var ua, ub, hl, dg, hm, dh, di, hn, ho, dj, hp, hq, A, hr, hs, uc int32
	var dk, a0, ud, ht, hu, ue, l, uf, k, hv, ug, uh, ui, n, dl, hw int32
	var hx, hy, hz, N, hA, hB, hC, hD, a1, dm, uj, hE, hF, a2, dn, hG int32
	var h, c, s, hH, do, am, hI, hJ, hK, hL, hM, hN, hO, hP, dp, hQ int32
	var hR, dq, hS, hT, dr, hU, hV, hW, hX, hY, hZ, ds, h0, h1, a3, a4 int32
	var dt, du, dv, dw, h2, dx, h3, h4, h5, a5, a6, a7, a8, a9, h6, ba int32
	var h7, h8, h9, an, uk, t, ul, Z, ia, ib, um, ic, dy, id, ie, B int32
	var ig, un, dz, bb, uo, ih, O, P, F, dA, ii, ao, up, dB, bc, ij int32
	var dC, ik, il, im, in, io, dD, ip, iq, ir, is, it, iu, dE, iv, dF int32
	var iw, aa, ab, ix, iy, iz, iA, dG, iB, iC, iD, iE, iF, iG, iH, iI int32
	var dH, dI, dJ, dK, bd, iJ, iK, dL, iL, iM, iN, iO, iP, iQ, iR, dM int32
	var iS, iT, be, iU, dN, iV, bf, iW, iX, G, iY, H, uq, dO, ur, iZ int32
	var us, i0, ut, i1, uu, i2, uv, i3, uw, i4, i5, i6, i7, dP, dQ, ux int32
	var i8, i9, ja, uy, dR, jb, jc, jd, uz, uA, e, je, d, uB, Q, ac int32
	var jf, jg, dS, uC, jh, ji, jj, dT, R, jk, jl, dU, uD, jm, jn, jo int32
	var jp, jq, uE, jr, js, bg, dV, dW, jt, ju, uF, ad, S, dX, jv, jw int32
	var jx, jy, jz, uG, uH, dY, jA, uI, uJ, x, ap, dZ, uK, uL, jB, uM int32
	var d0, u, jC, bh, bi, bj, jD, jE, jF, uN, d1, jG, d2, jH, uO, d3 int32
	var jI, d4, d5, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, uP, d6, jS, jT int32
	var uQ, jU, jV, aq, bk, ar, jW, jX, d7, d8, jY, jZ, j0, j1, d9, ea int32
	var j2, j3, bl, j4, bm, j5, j6, j7, j8, j9, ka, kb, kc, eb, ec, kd int32
	var uR, ke, kf, bn, bo, bp, kg, ed, kh, ki, kj, ee, kk, kl, km, kn int32
	var ef, eg, ko, kp, kq, kr, ks, kt, ku, eh, kv, kw, kx, ei, C, ej int32
	var ky, bq, br, bs, kz, ek, kA, kB, kC, el, kD, kE, kF, kG, kH, em int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, uS, uT, kQ, bt, bu, bv, kR, en int32
	var kS, kT, kU, eo, kV, kW, kX, kY, kZ, ep, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, uU, uV, uW, bw, k8, uX, k9, uY, uZ, ae, la, lb, bx, eq int32
	var u0, lc, ld, u1, u2, o, le, er, lf, u3, u4, v, lg, es, et, lh int32
	var li, lj, lk, u5, u6, ll, by, bz, bA, lm, ln, lo, u7, eu, lp, ev int32
	var lq, u8, ew, lr, ex, ey, ls, lt, lu, lv, lw, lx, ly, lz, lA, u9 int32
	var ez, lB, lC, lD, lE, va, as, bB, at, lF, lG, eA, eB, lH, lI, lJ int32
	var lK, eC, eD, lL, lM, bC, lN, bD, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var eE, eF, vb, lW, bE, bF, bG, lX, eG, lY, lZ, l2, eH, l3, l4, l5 int32
	var l6, eI, eJ, l7, l8, l9, ma, mb, mc, md, eK, me, mf, mg, mh, mi int32
	var mj, bH, vc, bI, D, mk, vd, ml, bJ, bK, bL, mm, eL, mn, mo, mp int32
	var eM, mq, mr, ms, mt, eN, eO, mu, mv, mw, mx, my, mz, mA, eP, mB int32
	var mC, mD, mE, mF, eQ, eR, mG, mH, eS, mI, mJ, eT, mK, bM, au, bN int32
	var mL, eU, eV, mM, ve, mN, mO, mP, mQ, mR, mS, mT, af, ag, mU, vf int32
	var bO, eW, vg, mV, vh, mW, vi, mX, mY, eX, bP, I, av, mZ, m0, m1 int32
	var bQ, bR, bS, m2, eY, m3, m4, m5, eZ, m6, m7, m8, m9, na, e0, nb int32
	var nc, nd, ne, nf, ng, nh, ni, vj, vk, nj, bT, bU, bV, nk, e1, nl int32
	var nm, nn, e2, no, np, nq, nr, ns, e3, nt, nu, nv, nw, nx, ny, nz int32
	var nA, vl, vm, e4, nB, T, vn, vo, nC, vp, bW, nD, e5, vq, nE, aw int32
	var bX, ax, nF, nG, e6, e7, nH, nI, nJ, nK, e8, e9, nL, nM, bY, nN int32
	var bZ, nO, nP, nQ, nR, nS, nT, nU, nV, fa, fb, fc, nW, b0, b1, b2 int32
	var nX, fd, nY, nZ, n0, fe, n1, n2, n3, n4, ff, fg, n5, n6, n7, n8 int32
	var n9, oa, ob, fh, oc, od, oe, of, og, J, fi, b3, oh, oi, oj, b4 int32
	var b5, b6, ok, fj, ol, om, on, fk, oo, op, oq, or, os, fl, ot, ou int32
	var ov, ow, ox, oy, oz, oA, vr, vs, oB, b7, b8, b9, oC, fm, oD, oE int32
	var oF, fn, oG, oH, oI, oJ, oK, fo, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var vt, vu, oT, oU, fp, oV, oW, ca, cb, cc, oX, oY, oZ, vv, fq, o0 int32
	var fr, o1, vw, fs, o2, ft, fu, o3, o4, o5, o6, o7, o8, o9, pa, pb int32
	var vx, fv, pc, pd, ah, fw, pe, fx, fy, pf, pg, ph, pi, fz, cd, vy int32
	var pj, ce, pk, vz, vA, fA, vB, pl, pm, fB, vC, pn, po, pp, fC, fD int32
	var pq, fE, vD, vE, ay, pr, fF, vF, ps, pt, cf, pu, pv, pw, cg, ch int32
	var ci, px, fG, py, pz, pA, fH, pB, pC, pD, pE, fI, fJ, pF, pG, pH int32
	var pI, pJ, pK, pL, fK, pM, pN, pO, pP, K, pQ, vG, pR, pS, pT, pU int32
	var cj, fL, vH, ck, pV, cl, vI, pW, pX, az, p, pY, pZ, cm, aA, p0 int32
	var fM, p1, fN, p2, aB, cn, co, p3, p4, cp, p5, p6, p7, p8, p9, qa int32
	var cq, qb, fO, fP, fQ, cr, qc, qd, qe, qf, qg, qh, qi, qj, fR, qk int32
	var ql, qm, fS, qn, qo, qp, qq, fT, fU, qr, cs, fV, fW, qs, qt, qu int32
	var qv, qw, qx, qy, fX, qz, qA, qB, qC, qD, qE, qF, fY, qG, qH, qI int32
	var L, fZ, qJ, qK, vJ, ct, qL, qM, qN, cu, cv, qO, qP, qQ, f0, f1 int32
	var qR, qS, f2, qT, qU, qV, qW, qX, qY, aC, qZ, aD, q0, q1, f3, q2 int32
	var q3, q4, q5, q6, q7, cw, f4, ai, f5, f6, f7, q8, q9, ra, cx, f8 int32
	var aE, aF, U, f9, cy, aG, ga, aH, rb, rc, rd, gb, re, cz, aI, rf int32
	var gc, rg, rh, ri, vK, gd, cA, rj, aj, vL, vM, rk, rl, rm, ge, vN int32
	var aJ, rn, ro, vO, vP, vQ, vR, vS, r, gf, y, f, gg, gh, gi, rp int32
	var rq, rr, gj, rs, rt, cB, aK, ru, gk, rv, gl, rw, aL, cC, cD, rx int32
	var cE, ry, rz, rA, rB, rC, rD, gm, rE, rF, rG, gn, cF, rH, gp, rI int32
	var rJ, rK, rL, rM, rN, gq, rO, rP, rQ, rR, rS, gr, gs, rT, gt, cG int32
	var gu, vT, cH, rU, cI, rV, rW, gv, vU, rX, rY, aM, q, rZ, r0, cJ int32
	var aN, r1, gw, r2, gx, r3, aO, cK, cL, r4, r5, cM, r6, r7, r8, r9 int32
	var sa, sb, cN, sc, gy, gz, gA, cO, sd, se, sf, sg, sh, si, sj, sk int32
	var gB, sl, sm, sn, gC, so, sp, sq, sr, gD, gE, ss, cP, gF, gG, st int32
	var su, sv, sw, sx, sy, sz, gH, sA, sB, sC, sD, sE, sF, sG, gI, sH int32
	var sI, gJ, gK, sJ, sK, vV, cQ, sL, sM, sN, cR, cS, sO, sP, sQ, gL int32
	var gM, sR, sS, gN, sT, sU, sV, sW, sX, sY, aP, sZ, aQ, s0, s1, gO int32
	var s2, s3, s4, s5, s6, s7, cT, gP, ak, gQ, gR, s8, s9, ta, cU, gS int32
	var aR, aS, V, gT, cV, aT, gU, aU, tb, tc, td, gV, te, cW, aV, tf int32
	var cX, W, w, tg, cY, th, gW, ti, tj, gX, cZ, aW, gY, c0, vW, tk int32
	var tl, gZ, tm, g0, tn, to, tp, tq, tr, ts, tt, g1, tu, g2, z, tv int32
	var vX, g3, c1, vY, tw, tx, X, j, i, ty, tz, E, vZ, g4, tA, tB int32
	var v0, c2, tC, tD, g5, v1, tE, v2, tF, tG, v3, v4, tH, c3, v5, v6 int32
	var v7, v8, v9, wa, wb, tI, c4, tJ, tK, tL, g6, c5, wc, g7, tM, wd int32
	var we, wf, wg, wh, wi, wj, wk, wl, wm, tN, wn, wo, wp, wq, wr, tO int32
	var ws, wt, wu, wv, ww, wx, wy, tP, tQ, tR, tS, wz, wA, wB, tT, wC int32
	var tU, tV, aX, wD, tW, wE, wF, wG, wH, wI, aY, wJ, wK, Y, g8, tX int32
	var wL, wM, wN, wO, g9, c6, wP, wQ, tY, wR, wS, al, tZ, wT int32
	_ = vO
	ha = 0
	t0 = m.G0
	g = t0 - 80
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = hb + 1
	hc = hb << 2
	hd = hc + 4
	if uint32(hd) <= 32512 {
		goto W
	}
	m.StepsLeft = b - 1
	t1 = Fn14981(m, g+28, hd)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	he = t1
	c8 = g
X:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = he
	m.StepsLeft = b - 1
	Fn15112(m, g+68, l0, 1)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = c9 + 1
	hf = c9 << 2
	hg = hf + 4
	if uint32(hg) <= 32512 {
		goto Y
	}
	m.StepsLeft = b - 1
	t4 = Fn14981(m, g+28, hg)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = t4
	aZ = t6
	db = c8
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = hh
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aZ << 1
	dc = aZ << 3
	if uint32(dc) <= 32512 {
		goto aa
	}
	m.StepsLeft = b - 1
	t7 = Fn14981(m, g+28, dc)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = t7
	de = t9
	hj = db
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = hi
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = de
	df = de << 2
	if uint32(df) <= 32512 {
		goto ac
	}
	m.StepsLeft = b - 1
	ua = Fn14981(m, g+28, df)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	hl = ua
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = hl
	dg = 0
	hm = g + 32
	dh = g + 68
	di = *(*int32)(unsafe.Add(a, uint32(g)+76))
	hn = di + 4
	ho = *(*int32)(unsafe.Add(a, uint32(di)))
	if ho == dg {
		goto ae
	}
	A = ho
	hr = hn
af:
	hs = 0
	if A&255 == hs {
		goto ag
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(A&(0-A))+uint32(_consts[16]))))
	ht = uc - 2
ah:
	hu = ht + (hr-di)<<3 - 32
	m.StepsLeft = b - 1
	Fn15112(m, hm, dh, hu)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	l = g + 56
	m.StepsLeft = b - 1
	Fn15044(m, l, 2)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	k = g + 44
	hv = hu + 1
	m.StepsLeft = b - 1
	ug = Fn15161(m, l0, l, k, hm, hv)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	if ug == 0 {
		al = dg
		goto e
	}
	ui = m.G0
	n = ui - 48
	m.G0 = n
	dl = n + 36
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hy = 31
	hz = hx >> (uint(hy) % 32)
	N = hx ^ hz - hz
	hA = N >> (uint(hy) % 32)
	hB = hA ^ N - hA
	if N == 0 {
		a2 = hB
		goto v
	}
	hC = 0 - N
	if hC < N {
		goto ai
	}
	hD = hC
aj:
	a1 = hB
	dm = hD<<2 + hw - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = *(*int32)(unsafe.Add(a, uint32(dm)))
	if uj != 0 {
		a2 = a1
		goto v
	}
	hE = 1
	hF = a1 - hE
	if hE < a1 {
		a1 = hF
		dm = dm - 4
		goto ak
	}
	a2 = hF
v:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = hw
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn
	if N < dn {
		goto al
	}
	hG = a2
am:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = hG
	h = *(*int32)(unsafe.Add(a, uint32(n)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)+40))
	s = 0
	hH = 3
	do = c - hH
	if c < hH {
		goto an
	}
	am = h
	hI = s
	hJ = s
	hK = s
	hL = s
	hM = c
	hN = s
	hO = s
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(am+8)))
	dp = hP + hN
	hQ = hO + base.B2i32(uint32(dp) < uint32(hP))
	hR = *(*int32)(unsafe.Add(a, uint32(am+4)))
	dq = hR + hI
	hS = hJ + base.B2i32(uint32(dq) < uint32(hR))
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	dr = hT + hK
	hU = hL + base.B2i32(uint32(dr) < uint32(hT))
	hV = hM - 3
	if 2 < uint32(hV) {
		am = am + 12
		hI = dq
		hJ = hS
		hK = dr
		hL = hU
		hM = hV
		hN = dp
		hO = hQ
		goto ao
	}
	hW = 3
	hX = base.I32_div_u_s(do, hW)
	hY = hX * hW
	hZ = 12
	ds = h + hX*hZ + hZ
	h0 = do - hY
	h1 = c - hY - 6
	a3 = dq
	a4 = hS
	dt = dr
	du = hU
	dv = dp
	dw = hQ
ap:
	if h0 == 0 {
		a5 = a3
		a6 = a4
		a7 = dt
		a8 = du
		goto w
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dx = h2 + dt
	h3 = du + base.B2i32(uint32(dx) < uint32(h2))
	if h1 == -2 {
		a5 = a3
		a6 = a4
		a7 = dx
		a8 = h3
		goto w
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	h5 = h4 + a3
	a5 = h5
	a6 = a4 + base.B2i32(uint32(h5) < uint32(h4))
	a7 = dx
	a8 = h3
w:
	a9 = 16
	h6 = 16711680
	ba = 8
	h7 = 24
	h8 = 16777215
	h9 = 16776960
	an = dv<<(uint(a9)%32)&h6 + int32(uint32(dv)>>(uint(ba)%32)) + int32(uint32(dw)>>(uint(h7)%32)) + dw&h8 + int32(uint32(a5)>>(uint(a9)%32)) + int32(uint32(a7)>>(uint(h7)%32)) + a7&h8 + a5<<(uint(ba)%32)&h9 + int32(uint32(a6)>>(uint(ba)%32)) + a6<<(uint(a9)%32)&h6 + int32(uint32(a8)>>(uint(a9)%32)) + a8<<(uint(ba)%32)&h9
	uk = base.I32_rem_u_s(an, int32(5))
	if uk&2 != 0 {
		goto aq
	}
	pR = 7
	pS = base.I32_rem_u_s(an, pR)
	if pS&(pS-1) != 0 {
		W = pR
		goto c
	}
	if 10 <= c {
		goto ar
	}
	L = 11
	if c == 1 {
		goto as
	}
	ct = 2
	qL = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	qM = (ct - L*qL) * qL
	qN = qM * (ct - L*qM)
	cu = 0
	cv = 11
	if c <= ct {
		goto at
	}
	qO = c
au:
	qP = qO - 1
	qQ = qP
	f0 = h
	f1 = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(f0)))
	qS = (qR - f1) * qN
	f2 = 16
	qT = int32(uint32(qS) >> (uint(f2) % 32))
	qU = qT * cv
	qV = qS & 65535
	qW = qU + qV*cu + int32(uint32(qV*cv)>>(uint(f2)%32))
	qX = cu * qT
	if uint32(qW) < uint32(qU) {
		goto aw
	}
	qY = qX
ax:
	aC = int32(uint32(qW)>>(uint(f2)%32)) + base.B2i32(uint32(qR) < uint32(f1)) + qY
	qZ = qQ - 1
	if qZ != 0 {
		qQ = qZ
		f0 = f0 + 4
		f1 = aC
		goto av
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+qP<<2)))
	if uint32(aD) <= uint32(L) {
		goto ay
	}
	q1 = (aD - aC) * qN
	f3 = 16
	q2 = int32(uint32(q1) >> (uint(f3) % 32))
	q3 = q2 * cv
	q4 = q1 & 65535
	q5 = q3 + q4*cu + int32(uint32(q4*cv)>>(uint(f3)%32))
	q6 = q2 * cu
	if uint32(q5) < uint32(q3) {
		goto az
	}
	q7 = q6
aA:
	cw = int32(uint32(q5)>>(uint(f3)%32)) + base.B2i32(uint32(aD) < uint32(aC)) + q7
i:
	f4 = L
	ai = cw
aB:
	if ai != 0 {
		goto aC
	}
aD:
	rg = 13
	rh = base.I32_rem_u_s(an, rg)
	ri = (rh - int32(uint32(rh)>>3)) & 7
	if base.B2i32(4 < uint32(ri))|base.B2i32(ri == 2) != 0 {
		W = rg
		goto c
	}
	vK = base.I32_rem_u_s(an, int32(3))
	if vK == 2 {
		W = 15
		goto c
	}
	gd = 17
	cA = base.I32_rem_u_s(an, gd)
	if (gd-cA)&(16-cA) != 0 {
		goto aE
	}
	rj = 0
aF:
	if rj != 0 {
		W = gd
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&6 != 0 {
		goto j
	}
	if 0 < c {
		goto aG
	}
	if c < 0 {
		goto j
	}
	Y = 0
d:
	m.G0 = n + 48
	if Y == 0 {
		al = dg
		goto e
	}
	g8 = 2
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if tX < g8 {
		al = g8
		goto e
	}
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	if tX-1 == base.B2i32(uint32(wM) < 573440) {
		al = g8
		goto e
	}
	if l1 < 25 {
		al = 1
		goto e
	}
	m.StepsLeft = b - 1
	Fn15089(m, dh, dh, 2)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15130(m, g)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	g9 = l1 - 24
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = g + 56
	m.StepsLeft = b - 1
	Fn15132(m, c6, g, g+68)
	a = m.M
	b = m.StepsLeft
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15088(m, c6, c6, 3)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tY = Fn15161(m, l0, c6, g+44, g+32, hv)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	if uint32(g9) < 2 {
		goto aI
	}
	if tY != 0 {
		g9 = g9 - 1
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn14964(m, g)
	a = m.M
	b = m.StepsLeft
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	al = tY
e:
	tZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if tZ != 0 {
		goto aJ
	}
x:
	m.G0 = g + 80
	m.StepsLeft = b
	return al
W:
	c7 = g - (hc+19)&-16
	m.G0 = c7
	he = c7
	c8 = c7
	goto X
a:
	m.StepsLeft = b
	return 0
Y:
	da = c8 - (hf+19)&-16
	m.G0 = da
	hh = da
	aZ = c9
	db = da
	goto Z
aa:
	dd = db - (dc+15)&-16
	m.G0 = dd
	hi = dd
	de = aZ
	hj = dd
	goto ab
ac:
	hk = hj - (df+15)&-16
	m.G0 = hk
	hl = hk
	goto ad
ae:
	dj = hn
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = dj + 4
	hq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if hq == 0 {
		dj = hp
		goto aK
	}
	A = hq
	hr = hp
	goto af
k:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32((hs-a0)&a0)+uint32(_consts[16]))))
	ht = ud + dk
	goto ah
aL:
	if A&16711680 != 0 {
		goto aM
	}
	dk = 22
	a0 = int32(uint32(A) >> 24)
	goto k
ag:
	if A&65280 == 0 {
		goto aL
	}
	dk = 6
	a0 = int32(uint32(A) >> 8)
	goto k
aM:
	dk = 14
	a0 = int32(uint32(A) >> 16)
	goto k
ai:
	hD = N
	goto aj
al:
	hG = dn - a2
	goto am
an:
	ds = h
	h0 = c
	h1 = do
	a3 = s
	a4 = s
	dt = s
	du = s
	dv = s
	dw = s
	goto ap
aq:
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ul = m.G0
	Z = ul - 16
	m.G0 = Z
	ia = h + 4
	ib = 0
	um = *(*int32)(unsafe.Add(a, uint32(h)))
	ic = um ^ -1
	if ic == ib {
		goto aN
	}
	B = ic
	ig = ia
aO:
	if B&255 == 0 {
		goto aP
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(B&(0-B))+uint32(_consts[16]))))
	ih = un - 2
aQ:
	O = ih + (ig-h)<<3 - 32
	P = int32(uint32(O) >> 5)
	F = O & 31
	if F != 0 {
		goto aR
	}
	if c == P {
		goto y
	}
	dJ = h + P<<2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bd = c + (P ^ -1)
	if bd == 0 {
		goto aS
	}
	iJ = bd & 7
	if iJ == 0 {
		goto aT
	}
	iK = iJ
	dL = t
	iL = bd
	iM = dK
	iN = dJ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iM
	iO = 1
	iP = iL - iO
	iQ = 4
	iR = dL + iQ
	dM = iN + iQ
	iS = *(*int32)(unsafe.Add(a, uint32(dM)))
	iT = iK - iO
	if iT != 0 {
		iK = iT
		dL = iR
		iL = iP
		iM = iS
		iN = dM
		goto aU
	}
	be = iR
	iU = iP
	dN = iS
	iV = dM
aV:
	if uint32(c-P-2) < 7 {
		dP = be
		dQ = dN
		goto z
	}
	bf = ha
	iW = iU
	iX = dN
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = be + bf
	*(*int32)(unsafe.Add(a, uint32(G))) = iX
	iY = 4
	H = bf + iV
	uq = *(*int32)(unsafe.Add(a, uint32(H+iY)))
	*(*int32)(unsafe.Add(a, uint32(G+iY))) = uq
	dO = 8
	ur = *(*int32)(unsafe.Add(a, uint32(H+dO)))
	*(*int32)(unsafe.Add(a, uint32(G+dO))) = ur
	iZ = 12
	us = *(*int32)(unsafe.Add(a, uint32(H+iZ)))
	*(*int32)(unsafe.Add(a, uint32(G+iZ))) = us
	i0 = 16
	ut = *(*int32)(unsafe.Add(a, uint32(H+i0)))
	*(*int32)(unsafe.Add(a, uint32(G+i0))) = ut
	i1 = 20
	uu = *(*int32)(unsafe.Add(a, uint32(H+i1)))
	*(*int32)(unsafe.Add(a, uint32(G+i1))) = uu
	i2 = 24
	uv = *(*int32)(unsafe.Add(a, uint32(H+i2)))
	*(*int32)(unsafe.Add(a, uint32(G+i2))) = uv
	i3 = 28
	uw = *(*int32)(unsafe.Add(a, uint32(H+i3)))
	*(*int32)(unsafe.Add(a, uint32(G+i3))) = uw
	i4 = 32
	i5 = bf + i4
	i6 = *(*int32)(unsafe.Add(a, uint32(H+i4)))
	i7 = iW - dO
	if i7 != 0 {
		bf = i5
		iW = i7
		iX = i6
		goto aW
	}
	dP = be + i5
	dQ = i6
z:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
y:
	ux = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ux | 1
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = i8
	i9 = c - P
	ja = 4
	uy = *(*int32)(unsafe.Add(a, uint32(t+i9<<2-ja)))
	dR = i9 - base.B2i32(uy == i8)
	jb = c << (uint(ja) % 32)
	jc = jb + 24
	if uint32(jc) <= 32512 {
		goto aX
	}
	m.StepsLeft = b - 1
	uz = Fn14981(m, Z+12, jc)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	e = uz
aY:
	je = 12
	d = e + c<<3 + je
	uB = m.G0
	Q = uB - 16
	m.G0 = Q
	if 93368853 < uint32(c) {
		goto aZ
	}
	ac = c * 46
a0:
	if uint32(ac) < 256 {
		goto a1
	}
	jf = 9
a2:
	if uint32(ac) < 16777216 {
		goto a3
	}
	jg = 25
a4:
	if uint32(ac) < 65536 {
		goto a5
	}
	dS = jg
a6:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(dS)%32)))+uint32(_consts[16]))))
	jh = dS + uC
	ji = 33 - jh
	jj = 1
	dT = dR - jj
	R = *(*int32)(unsafe.Add(a, uint32(t+dT<<2)))
	if uint32(R) < 256 {
		goto a7
	}
	jk = 9
a8:
	if uint32(R) < 16777216 {
		goto a9
	}
	jl = 25
ba:
	if uint32(R) < 65536 {
		goto bb
	}
	dU = jl
bc:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(dU)%32)))+uint32(_consts[16]))))
	jm = dU + uD
	jn = 33 - jm
	if uint32(jh) <= uint32(jm) {
		goto bd
	}
	if dR < 2 {
		bg = R
		dV = dT
		dW = 0
		goto A
	}
	jp = 2
	jq = dR - jp
	uE = *(*int32)(unsafe.Add(a, uint32(t+jq<<(uint(jp)%32))))
	jr = jn - ji
	js = 32 - jr
	bg = int32(int64(int32(uint32(uE)>>(uint(js)%32))) | int64(R<<(uint(jr)%32)))
	dV = jq
	dW = js
A:
	jt = base.B2i32(uint32(ac) < uint32(bg))
	ju = jt + (dV<<5 + dW)
	uF = m.G0
	ad = uF - 16
	m.G0 = ad
	S = int32(uint32(bg) >> (uint(jt) % 32))
	if 48 <= uint32(S) {
		goto be
	}
	k9 = S << 2
	uY = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e))) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d))) = uZ
	ae = 1
B:
	m.G0 = ad + 16
	if ae == c {
		goto C
	}
	la = 2
	lb = ae << (uint(la) % 32)
	bx = (c - ae) << (uint(la) % 32)
	eq = 0
	u0 = base.B2i32(bx == eq)
	if u0 == eq {
		goto bf
	}
bg:
	if bx == eq {
		goto C
	}
	base.MemoryFill(m, e+lb, int32(0), bx)
C:
	if ju == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	o = c << 1
	le = 2
	er = (o | base.B2i32(c < le)) << (uint(le) % 32)
	if uint32(er) <= 32512 {
		goto bi
	}
	m.StepsLeft = b - 1
	u3 = Fn14981(m, Q+4, er)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	v = u3
bj:
	lg = 1
	es = o | lg
	et = o << 2
	lh = d + et
	li = e + et
	lj = ju
	lk = S & lg
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15042(m, v, d, c)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15042(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	ll = 0
	if o != 1 {
		goto bl
	}
	lw = e
	lx = v
	ly = d
	lz = ll
bm:
	lA = *(*int32)(unsafe.Add(a, uint32(ly)))
	u9 = *(*int32)(unsafe.Add(a, uint32(lx)))
	ez = lA + u9
	lB = ez + lz
	*(*int32)(unsafe.Add(a, uint32(lw))) = lB
	lC = base.B2i32(uint32(ez) < uint32(lA)) | base.B2i32(uint32(lB) < uint32(ez))
bn:
	*(*int32)(unsafe.Add(a, uint32(li))) = lC
	lD = 1
	lE = lk << (uint(lD) % 32)
	va = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = lE | va
	as = 2
	bB = 30
	at = v + o<<(uint(as)%32)
	lF = at - 4
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	eA = lG << (uint(as) % 32)
	eB = o - lD
	if eB == 0 {
		eE = eA
		eF = at
		goto D
	}
	if eB&1 != 0 {
		goto bo
	}
	lK = lF
	eC = eA
	eD = at
	lL = eB
bp:
	if o == 2 {
		eE = eC
		eF = eD
		goto D
	}
	lM = 8
	bC = lK - lM
	lN = eC
	bD = eD - lM
	lO = lL
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = 4
	lQ = *(*int32)(unsafe.Add(a, uint32(bC+lP)))
	*(*int32)(unsafe.Add(a, uint32(bD+lP))) = lN | int32(uint32(lQ)>>(uint(bB)%32))
	lR = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = lQ<<(uint(as)%32) | int32(uint32(lR)>>(uint(bB)%32))
	lS = 8
	lT = bD - lS
	lU = lR << (uint(as) % 32)
	lV = lO - 2
	if lV != 0 {
		bC = bC - lS
		lN = lU
		bD = lT
		lO = lV
		goto bq
	}
	eE = lU
	eF = lT + 8
D:
	*(*int32)(unsafe.Add(a, uint32(eF-4))) = eE
	vb = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = vb | (lE ^ 2)
	lW = 0
	if o != 1 {
		goto br
	}
	mb = d
	mc = v
	md = d
	eK = lW
bs:
	me = *(*int32)(unsafe.Add(a, uint32(mc)))
	mf = *(*int32)(unsafe.Add(a, uint32(md)))
	mg = me - mf
	*(*int32)(unsafe.Add(a, uint32(mb))) = mg - eK
	mh = base.B2i32(uint32(me) < uint32(mf)) | base.B2i32(uint32(mg) < uint32(eK))
bt:
	mi = int32(uint32(lG)>>(uint(bB)%32)) - mh
	*(*int32)(unsafe.Add(a, uint32(lh))) = mi
	mj = 1
	bH = lj - mj
	vc = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(bH)>>3)&536870908)))
	bI = int32(uint32(vc)>>(uint(bH)%32)) & mj
	if bI != 0 {
		goto bu
	}
	D = d
bv:
	if mi == -1 {
		goto bw
	}
	bP = 0
	if c < bP {
		T = bP
		goto f
	}
	I = es
	av = c << 3
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(av+d)))
	m0 = *(*int32)(unsafe.Add(a, uint32(av+e)))
	if mZ != m0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(av+D))) = 0
	e4 = 1
	nB = I - e4
	if uint32(e4) < uint32(nB+e4) {
		I = nB
		av = av - 4
		goto bx
	}
	T = bP
f:
	m.StepsLeft = b - 1
	Fn15069(m, v, d, d, es, h, c)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15069(m, v, e, e, es, h, c)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	if bH != 0 {
		lj = bH
		lk = bI
		goto bk
	}
	nC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if nC == 0 {
		bW = T
		goto l
	}
	m.StepsLeft = b - 1
	Fn14982(m, nC)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	bW = T
l:
	m.G0 = Q + 16
	nD = c
	e5 = c*je + e + 8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = *(*int32)(unsafe.Add(a, uint32(e5)))
	if vq != 0 {
		goto bA
	}
	nE = nD - 1
	if nE != 0 {
		nD = nE
		e5 = e5 - 4
		goto bz
	}
	K = O
b:
	pQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if pQ != 0 {
		goto bB
	}
bC:
	m.G0 = Z + 16
	Y = base.B2i32(K != 0)
	goto d
m:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32((ib-bb)&bb)+uint32(_consts[16]))))
	ih = uo + dz
	goto aQ
aN:
	dy = ia
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = dy + 4
	ie = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ie == -1 {
		dy = id
		goto bD
	}
	B = ie ^ -1
	ig = id
	goto aO
bE:
	if B&16711680 != 0 {
		goto bF
	}
	dz = 22
	bb = int32(uint32(B) >> 24)
	goto m
aP:
	if B&65280 == 0 {
		goto bE
	}
	dz = 6
	bb = int32(uint32(B) >> 8)
	goto m
bF:
	dz = 14
	bb = int32(uint32(B) >> 16)
	goto m
aR:
	dA = h + P<<2
	ii = c - P
	ao = 32 - F
	up = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = int32(uint32(up) >> (uint(F) % 32))
	bc = ii - 1
	if bc == 0 {
		dH = t
		dI = dB
		goto E
	}
	ij = bc & 3
	if ij != 0 {
		goto bG
	}
	dE = t
	iv = dA
	dF = dB
	iw = bc
bH:
	if uint32(ii-2) < 3 {
		dH = dE
		dI = dF
		goto E
	}
	aa = dE
	ab = iv + 16
	ix = dF
	iy = iw
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 12
	iA = *(*int32)(unsafe.Add(a, uint32(ab-iz)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = int32(int64(iA<<(uint(ao)%32)) + int64(ix))
	dG = 4
	iB = 8
	iC = *(*int32)(unsafe.Add(a, uint32(ab-iB)))
	*(*int32)(unsafe.Add(a, uint32(aa+dG))) = int32(int64(iC<<(uint(ao)%32)) | int64(int32(uint32(iA)>>(uint(F)%32))))
	iD = *(*int32)(unsafe.Add(a, uint32(ab-dG)))
	*(*int32)(unsafe.Add(a, uint32(aa+iB))) = int32(int64(iD<<(uint(ao)%32)) | int64(int32(uint32(iC)>>(uint(F)%32))))
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa+iz))) = int32(int64(iE<<(uint(ao)%32)) | int64(int32(uint32(iD)>>(uint(F)%32))))
	iF = 16
	iG = aa + iF
	iH = int32(uint32(iE) >> (uint(F) % 32))
	iI = iy - dG
	if iI != 0 {
		aa = iG
		ab = ab + iF
		ix = iH
		iy = iI
		goto bI
	}
	dH = iG
	dI = iH
E:
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	goto y
bG:
	dC = t
	ik = dA
	il = ij
	im = dB
	in = bc
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 4
	dD = ik + io
	ip = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = int32(int64(im) + int64(ip<<(uint(ao)%32)))
	iq = 1
	ir = in - iq
	is = dC + io
	it = int32(uint32(ip) >> (uint(F) % 32))
	iu = il - iq
	if iu != 0 {
		dC = is
		ik = dD
		il = iu
		im = it
		in = ir
		goto bJ
	}
	dE = is
	iv = dD
	dF = it
	iw = ir
	goto bH
aS:
	dP = t
	dQ = dK
	goto z
aT:
	be = t
	iU = bd
	dN = dK
	iV = dJ
	goto aV
aX:
	jd = Z - (jb+39)&-16
	m.G0 = jd
	e = jd
	goto aY
aZ:
	ac = -1
	goto a0
a1:
	jf = 1
	goto a2
a3:
	jg = 17
	goto a4
a5:
	dS = jf
	goto a6
a7:
	jk = jj
	goto a8
a9:
	jl = 17
	goto ba
bb:
	dU = jk
	goto bc
bd:
	jo = ji - jn
	bg = int32(uint32(R) >> (uint(jo) % 32))
	dV = dT
	dW = jo
	goto A
be:
	dX = S
	jv = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = 1
	jx = jv << (uint(jw) % 32)
	jy = int32(uint32(dX) >> (uint(jw) % 32))
	if 95 < uint32(dX) {
		dX = jy
		jv = jx
		goto bK
	}
	jz = jy << 2
	uG = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e))) = uG
	uH = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d))) = uH
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	dY = int32(uint32(int32(uint32(S)>>5)*23)>>3) & 536870908
	if uint32(dY) <= 32496 {
		goto bL
	}
	m.StepsLeft = b - 1
	uI = Fn14981(m, ad+12, dY+16)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	x = uI
bM:
	ap = 1
	dZ = jx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15042(m, x, d, ap)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15042(m, d, e, ap)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	jB = 1
	uM = *(*int32)(unsafe.Add(a, uint32(x+ap<<3-4)))
	d0 = 0
	u = ap<<(uint(jB)%32) - base.B2i32(uM == d0)
	jC = u << 2
	if u != jB {
		goto bO
	}
	jN = e
	jO = x
	jP = d
	jQ = d0
bP:
	jR = *(*int32)(unsafe.Add(a, uint32(jP)))
	uP = *(*int32)(unsafe.Add(a, uint32(jO)))
	d6 = jR + uP
	jS = d6 + jQ
	*(*int32)(unsafe.Add(a, uint32(jN))) = jS
	jT = base.B2i32(uint32(d6) < uint32(jR)) | base.B2i32(uint32(jS) < uint32(d6))
bQ:
	*(*int32)(unsafe.Add(a, uint32(e+jC))) = jT
	uQ = *(*int32)(unsafe.Add(a, uint32(d)))
	jU = S & dZ
	if jU != 0 {
		goto bR
	}
	jV = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = uQ | jV
	aq = 2
	bk = 30
	ar = x + u<<(uint(aq)%32)
	jW = ar - 4
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	d7 = jX << (uint(aq) % 32)
	d8 = u - 1
	if d8 == 0 {
		eb = d7
		ec = ar
		goto F
	}
	if d8&1 != 0 {
		goto bT
	}
	j1 = jW
	d9 = d7
	ea = ar
	j2 = d8
bU:
	if u == 2 {
		eb = d9
		ec = ea
		goto F
	}
	j3 = 8
	bl = j1 - j3
	j4 = d9
	bm = ea - j3
	j5 = j2
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = 4
	j7 = *(*int32)(unsafe.Add(a, uint32(bl+j6)))
	*(*int32)(unsafe.Add(a, uint32(bm+j6))) = j4 | int32(uint32(j7)>>(uint(bk)%32))
	j8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = j7<<(uint(aq)%32) | int32(uint32(j8)>>(uint(bk)%32))
	j9 = 8
	ka = bm - j9
	kb = j8 << (uint(aq) % 32)
	kc = j5 - 2
	if kc != 0 {
		bl = bl - j9
		j4 = kb
		bm = ka
		j5 = kc
		goto bV
	}
	eb = kb
	ec = ka + 8
F:
	*(*int32)(unsafe.Add(a, uint32(ec-4))) = eb
	kd = int32(uint32(jX) >> (uint(bk) % 32))
	uR = *(*int32)(unsafe.Add(a, uint32(x)))
	if jU != 0 {
		goto bW
	}
	ke = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(x))) = uR | ke
	kf = 0
	if u != 1 {
		goto bY
	}
	ks = d
	kt = x
	ku = d
	eh = kf
bZ:
	kv = *(*int32)(unsafe.Add(a, uint32(kt)))
	kw = *(*int32)(unsafe.Add(a, uint32(ku)))
	kx = kv - kw
	*(*int32)(unsafe.Add(a, uint32(ks))) = kx - eh
	ei = base.B2i32(uint32(kv) < uint32(kw)) | base.B2i32(uint32(kx) < uint32(eh))
b0:
	*(*int32)(unsafe.Add(a, uint32(d+jC))) = kd - ei
	C = u + base.B2i32(ei != kd)
	ej = int32(uint32(dZ) >> 1)
	if ej&S != 0 {
		goto b1
	}
	kQ = 0
	if C != 1 {
		goto b2
	}
	k4 = d
	k5 = d
	k6 = e
	k7 = kQ
b3:
	uU = *(*int32)(unsafe.Add(a, uint32(k5)))
	uV = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = uU - uV - k7
b4:
	uW = *(*int32)(unsafe.Add(a, uint32(d+C<<2-4)))
	bw = C - base.B2i32(uW == 0)
b5:
	if ej != 1 {
		ap = bw
		dZ = ej
		goto bN
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if k8 == 0 {
		ae = bw
		goto B
	}
	m.StepsLeft = b - 1
	Fn14982(m, k8)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	ae = bw
	goto B
bL:
	jA = ad - (dY+31)&2147483632
	m.G0 = jA
	x = jA
	goto bM
bO:
	bh = e
	bi = x
	bj = d
	jD = u & -2
	jE = d0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bj)))
	uN = *(*int32)(unsafe.Add(a, uint32(bi)))
	d1 = jF + uN
	jG = jE + d1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jG
	d2 = 4
	jH = *(*int32)(unsafe.Add(a, uint32(bj+d2)))
	uO = *(*int32)(unsafe.Add(a, uint32(bi+d2)))
	d3 = jH + uO
	jI = d3 + (base.B2i32(uint32(d1) < uint32(jF)) | base.B2i32(uint32(jG) < uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bh+d2))) = jI
	d4 = base.B2i32(uint32(d3) < uint32(jH)) | base.B2i32(uint32(jI) < uint32(d3))
	d5 = 8
	jJ = bh + d5
	jK = bj + d5
	jL = bi + d5
	jM = jD - 2
	if jM != 0 {
		bh = jJ
		bi = jL
		bj = jK
		jD = jM
		jE = d4
		goto b6
	}
	if u&1 == 0 {
		jT = d4
		goto bQ
	}
	jN = jJ
	jO = jL
	jP = jK
	jQ = d4
	goto bP
bR:
	jV = 2
	goto bS
bT:
	jY = ar - 4
	jZ = ar - 8
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = d7 | int32(uint32(j0)>>(uint(bk)%32))
	j1 = jZ
	d9 = j0 << (uint(aq) % 32)
	ea = jY
	j2 = u - 2
	goto bU
bW:
	ke = 0
	goto bX
bY:
	bn = d
	bo = x
	bp = d
	kg = u & -2
	ed = kf
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bo)))
	ki = *(*int32)(unsafe.Add(a, uint32(bp)))
	kj = kh - ki
	*(*int32)(unsafe.Add(a, uint32(bn))) = kj - ed
	ee = 4
	kk = *(*int32)(unsafe.Add(a, uint32(bo+ee)))
	kl = *(*int32)(unsafe.Add(a, uint32(bp+ee)))
	km = kk - kl
	kn = base.B2i32(uint32(kh) < uint32(ki)) | base.B2i32(uint32(kj) < uint32(ed))
	*(*int32)(unsafe.Add(a, uint32(bn+ee))) = km - kn
	ef = base.B2i32(uint32(kk) < uint32(kl)) | base.B2i32(uint32(km) < uint32(kn))
	eg = 8
	ko = bn + eg
	kp = bp + eg
	kq = bo + eg
	kr = kg - 2
	if kr != 0 {
		bn = ko
		bo = kq
		bp = kp
		kg = kr
		ed = ef
		goto b7
	}
	if u&1 == 0 {
		ei = ef
		goto b0
	}
	ks = ko
	kt = kq
	ku = kp
	eh = ef
	goto bZ
b1:
	ky = 0
	if C != 1 {
		goto b8
	}
	kM = e
	kN = d
	kO = e
	kP = ky
b9:
	uS = *(*int32)(unsafe.Add(a, uint32(kN)))
	uT = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = uS - uT - kP
ca:
	bw = C
	goto b5
b8:
	bq = e
	br = d
	bs = e
	kz = C & -2
	ek = ky
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = *(*int32)(unsafe.Add(a, uint32(br)))
	kB = *(*int32)(unsafe.Add(a, uint32(bs)))
	kC = kA - kB
	*(*int32)(unsafe.Add(a, uint32(bq))) = kC - ek
	el = 4
	kD = *(*int32)(unsafe.Add(a, uint32(br+el)))
	kE = *(*int32)(unsafe.Add(a, uint32(bs+el)))
	kF = kD - kE
	kG = base.B2i32(uint32(kA) < uint32(kB)) | base.B2i32(uint32(kC) < uint32(ek))
	*(*int32)(unsafe.Add(a, uint32(bq+el))) = kF - kG
	kH = base.B2i32(uint32(kD) < uint32(kE)) | base.B2i32(uint32(kF) < uint32(kG))
	em = 8
	kI = bq + em
	kJ = bs + em
	kK = br + em
	kL = kz - 2
	if kL != 0 {
		bq = kI
		br = kK
		bs = kJ
		kz = kL
		ek = kH
		goto cb
	}
	if C&1 == 0 {
		goto ca
	}
	kM = kI
	kN = kK
	kO = kJ
	kP = kH
	goto b9
b2:
	bt = d
	bu = d
	bv = e
	kR = C & -2
	en = kQ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bu)))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)))
	kU = kS - kT
	*(*int32)(unsafe.Add(a, uint32(bt))) = kU - en
	eo = 4
	kV = *(*int32)(unsafe.Add(a, uint32(bu+eo)))
	kW = *(*int32)(unsafe.Add(a, uint32(bv+eo)))
	kX = kV - kW
	kY = base.B2i32(uint32(kS) < uint32(kT)) | base.B2i32(uint32(kU) < uint32(en))
	*(*int32)(unsafe.Add(a, uint32(bt+eo))) = kX - kY
	kZ = base.B2i32(uint32(kV) < uint32(kW)) | base.B2i32(uint32(kX) < uint32(kY))
	ep = 8
	k0 = bt + ep
	k1 = bv + ep
	k2 = bu + ep
	k3 = kR - 2
	if k3 != 0 {
		bt = k0
		bu = k2
		bv = k1
		kR = k3
		en = kZ
		goto cc
	}
	if C&1 == 0 {
		goto b4
	}
	k4 = k0
	k5 = k2
	k6 = k1
	k7 = kZ
	goto b3
bf:
	base.MemoryFill(m, d+lb, int32(0), bx)
	goto bg
bh:
	lc = 0
	if ae != c {
		bW = lc
		goto l
	}
	ld = Q + 8
	m.StepsLeft = b - 1
	Fn15069(m, ld, d, d, c, h, c)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15069(m, ld, e, e, c, h, c)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	bW = lc
	goto l
bi:
	lf = Q - (er+15)&-16
	m.G0 = lf
	v = lf
	goto bj
bl:
	by = e
	bz = v
	bA = d
	lm = o & -2
	ln = ll
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bA)))
	u7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	eu = lo + u7
	lp = ln + eu
	*(*int32)(unsafe.Add(a, uint32(by))) = lp
	ev = 4
	lq = *(*int32)(unsafe.Add(a, uint32(bA+ev)))
	u8 = *(*int32)(unsafe.Add(a, uint32(bz+ev)))
	ew = lq + u8
	lr = ew + (base.B2i32(uint32(eu) < uint32(lo)) | base.B2i32(uint32(lp) < uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(by+ev))) = lr
	ex = base.B2i32(uint32(ew) < uint32(lq)) | base.B2i32(uint32(lr) < uint32(ew))
	ey = 8
	ls = by + ey
	lt = bA + ey
	lu = bz + ey
	lv = lm - 2
	if lv != 0 {
		by = ls
		bz = lu
		bA = lt
		lm = lv
		ln = ex
		goto cd
	}
	if o&1 == 0 {
		lC = ex
		goto bn
	}
	lw = ls
	lx = lu
	ly = lt
	lz = ex
	goto bm
bo:
	lH = at - 4
	lI = at - 8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = eA | int32(uint32(lJ)>>(uint(bB)%32))
	lK = lI
	eC = lJ << (uint(as) % 32)
	eD = lH
	lL = o - 2
	goto bp
br:
	bE = d
	bF = v
	bG = d
	lX = o & -2
	eG = lW
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bF)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	l2 = lY - lZ
	*(*int32)(unsafe.Add(a, uint32(bE))) = l2 - eG
	eH = 4
	l3 = *(*int32)(unsafe.Add(a, uint32(bF+eH)))
	l4 = *(*int32)(unsafe.Add(a, uint32(bG+eH)))
	l5 = l3 - l4
	l6 = base.B2i32(uint32(lY) < uint32(lZ)) | base.B2i32(uint32(l2) < uint32(eG))
	*(*int32)(unsafe.Add(a, uint32(bE+eH))) = l5 - l6
	eI = base.B2i32(uint32(l3) < uint32(l4)) | base.B2i32(uint32(l5) < uint32(l6))
	eJ = 8
	l7 = bE + eJ
	l8 = bG + eJ
	l9 = bF + eJ
	ma = lX - 2
	if ma != 0 {
		bE = l7
		bF = l9
		bG = l8
		lX = ma
		eG = eI
		goto ce
	}
	if o&1 == 0 {
		mh = eI
		goto bt
	}
	mb = l7
	mc = l9
	md = l8
	eK = eI
	goto bs
bu:
	D = e
	goto bv
bw:
	mk = 1
	vd = *(*int32)(unsafe.Add(a, uint32(li)))
	ml = 0
	if o != mk {
		goto cf
	}
	my = D
	mz = e
	mA = d
	eP = ml
cg:
	mB = *(*int32)(unsafe.Add(a, uint32(mz)))
	mC = *(*int32)(unsafe.Add(a, uint32(mA)))
	mD = mB - mC
	*(*int32)(unsafe.Add(a, uint32(my))) = mD - eP
	mE = base.B2i32(uint32(mB) < uint32(mC)) | base.B2i32(uint32(mD) < uint32(eP))
ch:
	*(*int32)(unsafe.Add(a, uint32(D+et))) = vd - mE + 1
	if bI == 0 {
		T = mk
		goto f
	}
	mF = *(*int32)(unsafe.Add(a, uint32(d)))
	if mF == 0 {
		goto ci
	}
	mJ = o
	eT = d
	mK = mF
cj:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(eT))) = bM - mK
	au = mJ - 1
	if au == bM {
		eX = bM
		goto G
	}
	bN = eT + 4
	mL = au & 3
	if mL != 0 {
		goto ck
	}
	mR = bN
	mS = bN
	mT = au
cl:
	if 3 <= uint32(au-1) {
		goto cm
	}
cn:
	eX = bM
G:
	*(*int32)(unsafe.Add(a, uint32(lh))) = eX
	T = base.B2i32(bI == 0)
	goto f
cf:
	bJ = D
	bK = e
	bL = d
	mm = o & -2
	eL = ml
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bK)))
	mo = *(*int32)(unsafe.Add(a, uint32(bL)))
	mp = mn - mo
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mp - eL
	eM = 4
	mq = *(*int32)(unsafe.Add(a, uint32(bK+eM)))
	mr = *(*int32)(unsafe.Add(a, uint32(bL+eM)))
	ms = mq - mr
	mt = base.B2i32(uint32(mn) < uint32(mo)) | base.B2i32(uint32(mp) < uint32(eL))
	*(*int32)(unsafe.Add(a, uint32(bJ+eM))) = ms - mt
	eN = base.B2i32(uint32(mq) < uint32(mr)) | base.B2i32(uint32(ms) < uint32(mt))
	eO = 8
	mu = bJ + eO
	mv = bL + eO
	mw = bK + eO
	mx = mm - 2
	if mx != 0 {
		bJ = mu
		bK = mw
		bL = mv
		mm = mx
		eL = eN
		goto co
	}
	if o&1 == 0 {
		mE = eN
		goto ch
	}
	my = mu
	mz = mw
	mA = mv
	eP = eN
	goto cg
ci:
	eQ = o
	eR = d
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	mG = 1
	if eQ == mG {
		eX = mG
		goto G
	}
	mH = eQ - 1
	eS = eR + 4
	mI = *(*int32)(unsafe.Add(a, uint32(eS)))
	if mI == 0 {
		eQ = mH
		eR = eS
		goto cp
	}
	mJ = mH
	eT = eS
	mK = mI
	goto cj
ck:
	eU = bN
	eV = bN
	mM = mL
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = ve ^ -1
	mN = 4
	mO = eU + mN
	mP = eV + mN
	mQ = mM - 1
	if mQ != 0 {
		eU = mO
		eV = mP
		mM = mQ
		goto cq
	}
	mR = mO
	mS = mP
	mT = au & -4
	goto cl
cm:
	af = mR
	ag = mS
	mU = mT
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bO = -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vf ^ bO
	eW = 4
	vg = *(*int32)(unsafe.Add(a, uint32(ag+eW)))
	*(*int32)(unsafe.Add(a, uint32(af+eW))) = vg ^ bO
	mV = 8
	vh = *(*int32)(unsafe.Add(a, uint32(ag+mV)))
	*(*int32)(unsafe.Add(a, uint32(af+mV))) = vh ^ bO
	mW = 12
	vi = *(*int32)(unsafe.Add(a, uint32(ag+mW)))
	*(*int32)(unsafe.Add(a, uint32(af+mW))) = vi ^ bO
	mX = 16
	mY = mU - eW
	if mY != 0 {
		af = af + mX
		ag = ag + mX
		mU = mY
		goto cr
	}
	goto cn
by:
	if uint32(m0) < uint32(mZ) {
		goto cs
	}
	nj = 0
	if I != 1 {
		goto ct
	}
	nx = D
	ny = e
	nz = d
	nA = nj
cu:
	vl = *(*int32)(unsafe.Add(a, uint32(ny)))
	vm = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = vl - vm - nA
cv:
	T = 1
	goto f
cs:
	m1 = 0
	if I != 1 {
		goto cw
	}
	nf = D
	ng = d
	nh = e
	ni = m1
cx:
	vj = *(*int32)(unsafe.Add(a, uint32(ng)))
	vk = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = vj - vk - ni
cy:
	T = bP
	goto f
cw:
	bQ = D
	bR = d
	bS = e
	m2 = I & -2
	eY = m1
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	m5 = m3 - m4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m5 - eY
	eZ = 4
	m6 = *(*int32)(unsafe.Add(a, uint32(bR+eZ)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bS+eZ)))
	m8 = m6 - m7
	m9 = base.B2i32(uint32(m3) < uint32(m4)) | base.B2i32(uint32(m5) < uint32(eY))
	*(*int32)(unsafe.Add(a, uint32(bQ+eZ))) = m8 - m9
	na = base.B2i32(uint32(m6) < uint32(m7)) | base.B2i32(uint32(m8) < uint32(m9))
	e0 = 8
	nb = bQ + e0
	nc = bS + e0
	nd = bR + e0
	ne = m2 - 2
	if ne != 0 {
		bQ = nb
		bR = nd
		bS = nc
		m2 = ne
		eY = na
		goto cz
	}
	if I&1 == 0 {
		goto cy
	}
	nf = nb
	ng = nd
	nh = nc
	ni = na
	goto cx
ct:
	bT = D
	bU = e
	bV = d
	nk = I & -2
	e1 = nj
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bU)))
	nm = *(*int32)(unsafe.Add(a, uint32(bV)))
	nn = nl - nm
	*(*int32)(unsafe.Add(a, uint32(bT))) = nn - e1
	e2 = 4
	no = *(*int32)(unsafe.Add(a, uint32(bU+e2)))
	np = *(*int32)(unsafe.Add(a, uint32(bV+e2)))
	nq = no - np
	nr = base.B2i32(uint32(nl) < uint32(nm)) | base.B2i32(uint32(nn) < uint32(e1))
	*(*int32)(unsafe.Add(a, uint32(bT+e2))) = nq - nr
	ns = base.B2i32(uint32(no) < uint32(np)) | base.B2i32(uint32(nq) < uint32(nr))
	e3 = 8
	nt = bT + e3
	nu = bV + e3
	nv = bU + e3
	nw = nk - 2
	if nw != 0 {
		bT = nt
		bU = nv
		bV = nu
		nk = nw
		e1 = ns
		goto cA
	}
	if I&1 == 0 {
		goto cv
	}
	nx = nt
	ny = nv
	nz = nu
	nA = ns
	goto cu
bA:
	aw = 1
	bX = 31
	ax = e + c<<2
	nF = ax - 4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	e6 = nG << (uint(aw) % 32)
	e7 = c - aw
	if e7 == 0 {
		fa = e6
		fb = ax
		goto H
	}
	if e7&1 != 0 {
		goto cB
	}
	nK = nF
	e8 = e6
	e9 = ax
	nL = e7
cC:
	if c == 2 {
		fa = e8
		fb = e9
		goto H
	}
	nM = 8
	bY = nK - nM
	nN = e8
	bZ = e9 - nM
	nO = nL
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = 4
	nQ = *(*int32)(unsafe.Add(a, uint32(bY+nP)))
	*(*int32)(unsafe.Add(a, uint32(bZ+nP))) = nN | int32(uint32(nQ)>>(uint(bX)%32))
	nR = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nQ<<(uint(aw)%32) | int32(uint32(nR)>>(uint(bX)%32))
	nS = 8
	nT = bZ - nS
	nU = nR << (uint(aw) % 32)
	nV = nO - 2
	if nV != 0 {
		bY = bY - nS
		nN = nU
		bZ = nT
		nO = nV
		goto cD
	}
	fa = nU
	fb = nT + 8
H:
	*(*int32)(unsafe.Add(a, uint32(fb-4))) = fa
	fc = int32(uint32(nG) >> (uint(bX) % 32))
	if bW != 0 {
		goto cE
	}
	oW = 0
	if c != 1 {
		goto cF
	}
	o7 = d
	o8 = d
	o9 = e
	pa = oW
cG:
	pb = *(*int32)(unsafe.Add(a, uint32(o9)))
	vx = *(*int32)(unsafe.Add(a, uint32(o8)))
	fv = pb + vx
	pc = fv + pa
	*(*int32)(unsafe.Add(a, uint32(o7))) = pc
	pd = base.B2i32(uint32(fv) < uint32(pb)) | base.B2i32(uint32(pc) < uint32(fv))
cH:
	ah = pd + fc
g:
	fw = ah
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fw != 0 {
		goto n
	}
	pe = c + 1
	fx = c<<2 + h - 4
	fy = c*12 + e + 8
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = pe - 1
	if pf <= 0 {
		goto n
	}
	pg = *(*int32)(unsafe.Add(a, uint32(fx)))
	ph = *(*int32)(unsafe.Add(a, uint32(fy)))
	pi = 4
	if pg == ph {
		pe = pf
		fx = fx - pi
		fy = fy - pi
		goto cJ
	}
	if uint32(pg) < uint32(ph) {
		goto n
	}
	if 0 < c {
		goto cK
	}
	if c != 0 {
		ce = c
		goto I
	}
	K = O
	goto b
cB:
	nH = ax - 4
	nI = ax - 8
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = e6 | int32(uint32(nJ)>>(uint(bX)%32))
	nK = nI
	e8 = nJ << (uint(aw) % 32)
	e9 = nH
	nL = c - 2
	goto cC
cE:
	if fc != 0 {
		goto cL
	}
	og = 0
	if c <= og {
		ah = og
		goto g
	}
	J = c
	fi = c<<2 + e - 4
	b3 = c*12 + e + 8
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b3)))
	oi = *(*int32)(unsafe.Add(a, uint32(fi)))
	if oh != oi {
		goto cN
	}
	oT = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = oT
	oU = 4
	fp = 1
	oV = J - fp
	if uint32(fp) < uint32(oV+fp) {
		J = oV
		fi = fi - oU
		b3 = b3 - oU
		goto cM
	}
	ah = oT
	goto g
cL:
	nW = 0
	if c != 1 {
		goto cO
	}
	n9 = d
	oa = e
	ob = d
	fh = nW
cP:
	oc = *(*int32)(unsafe.Add(a, uint32(oa)))
	od = *(*int32)(unsafe.Add(a, uint32(ob)))
	oe = oc - od
	*(*int32)(unsafe.Add(a, uint32(n9))) = oe - fh
	of = base.B2i32(uint32(oc) < uint32(od)) | base.B2i32(uint32(oe) < uint32(fh))
cQ:
	ah = fc - of
	goto g
cO:
	b0 = d
	b1 = e
	b2 = d
	nX = c & -2
	fd = nW
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b1)))
	nZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	n0 = nY - nZ
	*(*int32)(unsafe.Add(a, uint32(b0))) = n0 - fd
	fe = 4
	n1 = *(*int32)(unsafe.Add(a, uint32(b1+fe)))
	n2 = *(*int32)(unsafe.Add(a, uint32(b2+fe)))
	n3 = n1 - n2
	n4 = base.B2i32(uint32(nY) < uint32(nZ)) | base.B2i32(uint32(n0) < uint32(fd))
	*(*int32)(unsafe.Add(a, uint32(b0+fe))) = n3 - n4
	ff = base.B2i32(uint32(n1) < uint32(n2)) | base.B2i32(uint32(n3) < uint32(n4))
	fg = 8
	n5 = b0 + fg
	n6 = b2 + fg
	n7 = b1 + fg
	n8 = nX - 2
	if n8 != 0 {
		b0 = n5
		b1 = n7
		b2 = n6
		nX = n8
		fd = ff
		goto cR
	}
	if c&1 == 0 {
		of = ff
		goto cQ
	}
	n9 = n5
	oa = n7
	ob = n6
	fh = ff
	goto cP
cN:
	if uint32(oi) < uint32(oh) {
		goto cS
	}
	oB = 0
	if J != 1 {
		goto cT
	}
	oP = d
	oQ = e
	oR = d
	oS = oB
cU:
	vt = *(*int32)(unsafe.Add(a, uint32(oQ)))
	vu = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = vt - vu - oS
cV:
	ah = 0
	goto g
cS:
	oj = 0
	if J != 1 {
		goto cW
	}
	ox = d
	oy = d
	oz = e
	oA = oj
cX:
	vr = *(*int32)(unsafe.Add(a, uint32(oy)))
	vs = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = vr - vs - oA
cY:
	ah = 0
	goto g
cW:
	b4 = d
	b5 = d
	b6 = e
	ok = J & -2
	fj = oj
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b5)))
	om = *(*int32)(unsafe.Add(a, uint32(b6)))
	on = ol - om
	*(*int32)(unsafe.Add(a, uint32(b4))) = on - fj
	fk = 4
	oo = *(*int32)(unsafe.Add(a, uint32(b5+fk)))
	op = *(*int32)(unsafe.Add(a, uint32(b6+fk)))
	oq = oo - op
	or = base.B2i32(uint32(ol) < uint32(om)) | base.B2i32(uint32(on) < uint32(fj))
	*(*int32)(unsafe.Add(a, uint32(b4+fk))) = oq - or
	os = base.B2i32(uint32(oo) < uint32(op)) | base.B2i32(uint32(oq) < uint32(or))
	fl = 8
	ot = b4 + fl
	ou = b6 + fl
	ov = b5 + fl
	ow = ok - 2
	if ow != 0 {
		b4 = ot
		b5 = ov
		b6 = ou
		ok = ow
		fj = os
		goto cZ
	}
	if J&1 == 0 {
		goto cY
	}
	ox = ot
	oy = ov
	oz = ou
	oA = os
	goto cX
cT:
	b7 = d
	b8 = e
	b9 = d
	oC = J & -2
	fm = oB
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b8)))
	oE = *(*int32)(unsafe.Add(a, uint32(b9)))
	oF = oD - oE
	*(*int32)(unsafe.Add(a, uint32(b7))) = oF - fm
	fn = 4
	oG = *(*int32)(unsafe.Add(a, uint32(b8+fn)))
	oH = *(*int32)(unsafe.Add(a, uint32(b9+fn)))
	oI = oG - oH
	oJ = base.B2i32(uint32(oD) < uint32(oE)) | base.B2i32(uint32(oF) < uint32(fm))
	*(*int32)(unsafe.Add(a, uint32(b7+fn))) = oI - oJ
	oK = base.B2i32(uint32(oG) < uint32(oH)) | base.B2i32(uint32(oI) < uint32(oJ))
	fo = 8
	oL = b7 + fo
	oM = b9 + fo
	oN = b8 + fo
	oO = oC - 2
	if oO != 0 {
		b7 = oL
		b8 = oN
		b9 = oM
		oC = oO
		fm = oK
		goto c0
	}
	if J&1 == 0 {
		goto cV
	}
	oP = oL
	oQ = oN
	oR = oM
	oS = oK
	goto cU
cF:
	ca = d
	cb = d
	cc = e
	oX = c & -2
	oY = oW
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	vv = *(*int32)(unsafe.Add(a, uint32(cb)))
	fq = oZ + vv
	o0 = oY + fq
	*(*int32)(unsafe.Add(a, uint32(ca))) = o0
	fr = 4
	o1 = *(*int32)(unsafe.Add(a, uint32(cc+fr)))
	vw = *(*int32)(unsafe.Add(a, uint32(cb+fr)))
	fs = o1 + vw
	o2 = fs + (base.B2i32(uint32(fq) < uint32(oZ)) | base.B2i32(uint32(o0) < uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ca+fr))) = o2
	ft = base.B2i32(uint32(fs) < uint32(o1)) | base.B2i32(uint32(o2) < uint32(fs))
	fu = 8
	o3 = ca + fu
	o4 = cc + fu
	o5 = cb + fu
	o6 = oX - 2
	if o6 != 0 {
		ca = o3
		cb = o5
		cc = o4
		oX = o6
		oY = ft
		goto c1
	}
	if c&1 == 0 {
		pd = ft
		goto cH
	}
	o7 = o3
	o8 = o5
	o9 = o4
	pa = ft
	goto cG
n:
	pw = 0
	if c != 1 {
		goto c2
	}
	pJ = d
	pK = d
	pL = h
	fK = pw
c3:
	pM = *(*int32)(unsafe.Add(a, uint32(pK)))
	pN = *(*int32)(unsafe.Add(a, uint32(pL)))
	pO = pM - pN
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pO - fK
	pP = base.B2i32(uint32(pM) < uint32(pN)) | base.B2i32(uint32(pO) < uint32(fK))
c4:
	fw = fw - pP
	goto cI
I:
	pk = 0
	if O == 1 {
		K = pk
		goto b
	}
	m.StepsLeft = b - 1
	Fn15042(m, e, d, ce)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = vA | 2
	fA = ce << 1
	if c <= fA {
		goto c5
	}
	pl = c<<2 - ce<<3
	if pl == 0 {
		goto J
	}
	base.MemoryFill(m, e+fA<<2, int32(0), pl)
J:
	pm = c
	fB = c<<2 + e - 4
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if vC != 0 {
		goto c7
	}
	pn = pm - 1
	if pn != 0 {
		pm = pn
		fB = fB - 4
		goto c6
	}
	K = 1
	goto b
cK:
	fz = c*12 + e + 8
	cd = c
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if vy != 0 {
		ce = cd
		goto I
	}
	pj = 1
	if pj < cd {
		fz = fz - 4
		cd = cd - pj
		goto c8
	}
	K = O
	goto b
c5:
	m.StepsLeft = b - 1
	Fn15069(m, d, e, e, fA, h, c)
	a = m.M
	b = m.StepsLeft
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	goto J
c7:
	po = O - 2
	if po == 0 {
		K = pk
		goto b
	}
	pp = e + c<<2
	fC = 4
	fD = pp + fC
	pq = 1
	fE = po
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15042(m, fD, e, c)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15069(m, fD+c<<3, e, fD, c<<(uint(pq)%32), h, c)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ay) <= 4 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay - 2
K:
	pv = fE - 1
	if pv != 0 {
		fE = pv
		goto c9
	}
	K = 0
	goto b
da:
	if c != 1 {
		goto db
	}
dc:
	if ay == 2 {
		goto dd
	}
	pt = 0
de:
	K = pt
	goto b
df:
	*(*int32)(unsafe.Add(a, uint32(e))) = ay - 2
	if 1 < uint32(ay) {
		goto K
	}
	cf = e + fC
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = pu - 1
	if pu == 0 {
		cf = cf + 4
		goto dg
	}
	goto K
db:
	pr = c - pq
	fF = pp - fC
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(fF)))
	if vF != 0 {
		goto df
	}
	ps = pr - 1
	if ps != 0 {
		pr = ps
		fF = fF - 4
		goto dh
	}
	goto dc
dd:
	pt = fE
	goto de
c2:
	cg = d
	ch = d
	ci = h
	px = c & -2
	fG = pw
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(ch)))
	pz = *(*int32)(unsafe.Add(a, uint32(ci)))
	pA = py - pz
	*(*int32)(unsafe.Add(a, uint32(cg))) = pA - fG
	fH = 4
	pB = *(*int32)(unsafe.Add(a, uint32(ch+fH)))
	pC = *(*int32)(unsafe.Add(a, uint32(ci+fH)))
	pD = pB - pC
	pE = base.B2i32(uint32(py) < uint32(pz)) | base.B2i32(uint32(pA) < uint32(fG))
	*(*int32)(unsafe.Add(a, uint32(cg+fH))) = pD - pE
	fI = base.B2i32(uint32(pB) < uint32(pC)) | base.B2i32(uint32(pD) < uint32(pE))
	fJ = 8
	pF = cg + fJ
	pG = ci + fJ
	pH = ch + fJ
	pI = px - 2
	if pI != 0 {
		cg = pF
		ch = pH
		ci = pG
		px = pI
		fG = fI
		goto di
	}
	if c&1 == 0 {
		pP = fI
		goto c4
	}
	pJ = pF
	pK = pH
	pL = pG
	fK = fI
	goto c3
bB:
	m.StepsLeft = b - 1
	Fn14982(m, pQ)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	goto bC
c:
	w = n + 36
	tg = 0
	cY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = cY >> 31
	gW = cY ^ th - th
	if uint32(gW) <= uint32(tg) {
		goto dj
	}
	tj = gW << 2
	gX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cZ = 0
	aW = gX + cZ
	gY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cY < cZ {
		goto dk
	}
	tk = gY | 0
	if tk == -1 {
		goto dl
	}
	to = aW
	tp = tk
dm:
	g2 = to
	z = tp ^ -1
L:
	tv = 0
	if z&255 == tv {
		goto dn
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(z&(0-z))+uint32(_consts[16]))))
	tw = vX - 2
do:
	tx = tw + (g2-gX)<<3
dp:
	X = tx
M:
	j = n + 24
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 11419088
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	i = n + 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 11419088
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ty = 2
	tz = int32(uint32(W) >> (uint(ty) % 32))
	if W&ty != 0 {
		goto dq
	}
	E = 0 - tz
dr:
	m.StepsLeft = b - 1
	Fn15044(m, l, 1)
	a = m.M
	b = m.StepsLeft
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if g4 == 0 {
		goto ds
	}
	tA = g4 >> 31
	tB = g4 ^ tA - tA
	v0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(v0+tB<<2-4)))
	if uint32(c2) < 256 {
		goto dt
	}
	tC = 9
du:
	if uint32(c2) < 16777216 {
		goto dv
	}
	tD = 25
dw:
	if uint32(c2) < 65536 {
		goto dx
	}
	g5 = tD
dy:
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2)>>(uint(g5)%32)))+uint32(_consts[16]))))
	tE = *(*int32)(unsafe.Add(a, _consts[20]))
	v2 = base.I32_div_u_s(tB<<5+v1+g5-33+tE-1, tE)
	tF = v2
dz:
	tG = tF - 2
	if uint32(tG) < uint32(X) {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn15044(m, k, 1)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	tH = 0 - E
	c3 = tG
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15043(m, j, k, k)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14979(m, k, l, k)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15043(m, i, k, k)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15043(m, k, l, l)
	a = m.M
	b = m.StepsLeft
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14979(m, i, j, i)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	if 0 < E {
		goto dC
	}
	m.StepsLeft = b - 1
	Fn15119(m, j, k, tH)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
dD:
	tI = int32(uint32(c3) >> 5)
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tJ = c4 >> 31
	if uint32(c4^tJ-tJ) <= uint32(tI) {
		goto dE
	}
	tK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	tL = tI << 2
	g6 = *(*int32)(unsafe.Add(a, uint32(tK+tL)))
	if 0 <= c4 {
		g7 = g6
		goto N
	}
	c5 = tL
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 == 0 {
		g7 = 0 - g6
		goto N
	}
	wc = *(*int32)(unsafe.Add(a, uint32(c5+(tK-4))))
	if wc == 0 {
		c5 = c5 - 4
		goto dF
	}
	g7 = g6 ^ -1
N:
	tM = int32(uint32(g7)>>(uint(c3)%32)) & 1
dG:
	if tM != 0 {
		goto dH
	}
dI:
	m.StepsLeft = b - 1
	Fn15070(m, k, j, w)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15070(m, l, i, w)
	a = m.M
	b = m.StepsLeft
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	tN = c3 - 1
	if uint32(X) <= uint32(tN) {
		c3 = tN
		goto dB
	}
	wn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if wn == 0 {
		tQ = 1
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn15122(m, j, l, 0-E<<1)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14978(m, j, k, j)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15070(m, l, j, w)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tO = base.B2i32(wr == 0)
	if tO|base.B2i32(uint32(X) < 2) != 0 {
		tP = tO
		goto dK
	}
	m.StepsLeft = b - 1
	Fn15043(m, i, j, j)
	a = m.M
	b = m.StepsLeft
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15043(m, j, k, k)
	a = m.M
	b = m.StepsLeft
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14979(m, i, i, j)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15112(m, i, i, 2)
	a = m.M
	b = m.StepsLeft
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	if 0 < E {
		goto dL
	}
	m.StepsLeft = b - 1
	Fn15120(m, i, j, tH)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
dM:
	m.StepsLeft = b - 1
	Fn15070(m, k, i, w)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
dN:
	tP = 0
dK:
	tQ = tP
dJ:
	if tQ != 0 {
		aY = X
		goto h
	}
	tR = X - 1
	tS = 0
	if tR == tS {
		aY = tS
		goto h
	}
	m.StepsLeft = b - 1
	Fn15043(m, i, l, l)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15120(m, i, k, 2)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15070(m, l, i, w)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	tT = 1
	wC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if wC == 0 {
		aY = tT
		goto h
	}
	tU = tR
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tV = tU - 1
	if tV == 0 {
		goto dP
	}
	aX = n + 12
	m.StepsLeft = b - 1
	Fn15043(m, aX, k, k)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	tW = n + 36
	m.StepsLeft = b - 1
	Fn15070(m, k, aX, tW)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15043(m, aX, l, l)
	a = m.M
	b = m.StepsLeft
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15120(m, aX, k, 2)
	a = m.M
	b = m.StepsLeft
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15070(m, l, aX, tW)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	wI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if wI != 0 {
		tU = tV
		goto dO
	}
	aY = tT
h:
	m.StepsLeft = b - 1
	Fn14968(m, n+24)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14968(m, n+12)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	Y = base.B2i32(aY != 0)
	goto d
ar:
	pT = 0
	pU = 11
	if c == pT {
		goto dQ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h+c<<2-4)))
	if uint32(pU) <= uint32(cj) {
		goto dR
	}
	fL = c - 1
	if fL == 0 {
		qH = cj
		goto dS
	}
	vH = *(*int32)(unsafe.Add(a, uint32(h+fL<<2-4)))
	ck = fL
	pV = cj
	cl = vH
dT:
	vI = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	pW = 1 + vI
	pX = pW - 1
	az = 33 - pW
	p = pU << (uint(az) % 32)
	pY = int32(int64(p) ^ int64(int32(-1)))
	pZ = 16
	cm = int32(uint32(p) >> (uint(pZ) % 32))
	aA = base.I32_div_u_s(pY, cm)
	p0 = 65535
	fM = (pY-cm*aA)<<(uint(pZ)%32) | p0
	p1 = p & p0
	fN = p1 * aA
	if uint32(fN) <= uint32(fM) {
		cn = aA
		co = fM
		goto o
	}
	p2 = aA - 1
	aB = int32(int64(fM) + int64(p))
	if uint32(aB) < uint32(p) {
		goto dU
	}
	if uint32(fN) <= uint32(aB) {
		goto dV
	}
	cn = aA - 2
	co = int32(int64(aB) + int64(p))
o:
	p3 = int32(int64(pV<<(uint(az)%32)) | int64(int32(uint32(cl)>>(uint(pX)%32))))
	p4 = co - fN
	cp = base.I32_div_u_s(p4, cm)
	p5 = (p4-cp*cm)<<16 | 65535
	p6 = cp * p1
	if uint32(p5) < uint32(p6) {
		goto dW
	}
	cq = cp
dX:
	qb = cq | cn<<16
	if ck <= 1 {
		goto dY
	}
	fO = int32(uint32(qb) >> 16)
	fP = cq & 65535
	fQ = ck<<2 + h - 8
	cr = p3
	qc = cl
	qd = ck - 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qe = 16
	qf = int32(uint32(cr) >> (uint(qe) % 32))
	qg = qf * fO
	qh = qf * fP
	qi = cr & 65535
	qj = qi * fP
	fR = qh + qi*fO + int32(uint32(qj)>>(uint(qe)%32))
	if uint32(fR) < uint32(qh) {
		goto d0
	}
	qk = qg
d1:
	ql = 16
	qm = qj&65535 | fR<<(uint(ql)%32)
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	qn = int32(int64(qc<<(uint(az)%32)) | int64(int32(uint32(fS)>>(uint(pX)%32))))
	qo = qm + qn
	qp = (cr+(qk+int32(uint32(fR)>>(uint(ql)%32)))^-1-base.B2i32(uint32(qo) < uint32(qm)))*p + qn
	if uint32(qo) < uint32(qp) {
		goto d2
	}
	qq = 0
d3:
	fT = qq + qp
	if uint32(p) <= uint32(fT) {
		goto d4
	}
	fU = fT
d5:
	qr = qd - 1
	if 0 < qr {
		fQ = fQ - 4
		cr = fU
		qc = fS
		qd = qr
		goto dZ
	}
	cs = fU
	fV = fO
	fW = fP
	qs = fS
d6:
	qt = 16
	qu = int32(uint32(cs) >> (uint(qt) % 32))
	qv = qu * fV
	qw = qu * fW
	qx = cs & 65535
	qy = qx * fW
	fX = qw + qx*fV + int32(uint32(qy)>>(uint(qt)%32))
	if uint32(fX) < uint32(qw) {
		goto d7
	}
	qz = qv
d8:
	qA = 16
	qB = qy&65535 | fX<<(uint(qA)%32)
	qC = qs << (uint(az) % 32)
	qD = int32(int64(qB) + int64(qC))
	qE = int32(int64((cs+(qz+int32(uint32(fX)>>(uint(qA)%32)))^-1-base.B2i32(uint32(qD) < uint32(qB)))*p) + int64(qC))
	if uint32(qD) < uint32(qE) {
		goto d9
	}
	qF = 0
ea:
	fY = qF + qE
	if uint32(p) <= uint32(fY) {
		goto eb
	}
	qG = fY
ec:
	qH = int32(uint32(qG) >> (uint(az) % 32))
dS:
	qI = qH
ed:
	f4 = pT
	ai = qI
	goto aB
dQ:
	qI = 0
	goto ed
dR:
	ck = c
	pV = 0
	cl = cj
	goto dT
dU:
	cn = p2
	co = aB
	goto o
dV:
	cn = p2
	co = aB
	goto o
dW:
	p7 = -1
	p8 = int32(int64(p5) + int64(p))
	if uint32(p8) < uint32(p6) {
		goto ee
	}
	p9 = p7
ef:
	if uint32(p8) < uint32(p) {
		goto eg
	}
	qa = p9
eh:
	cq = cp + qa
	goto dX
ee:
	p9 = -2
	goto ef
eg:
	qa = p7
	goto eh
dY:
	cs = p3
	fV = int32(uint32(qb) >> 16)
	fW = cq & 65535
	qs = cl
	goto d6
d0:
	qk = qg + 65536
	goto d1
d2:
	qq = p
	goto d3
d4:
	fU = fT - p
	goto d5
d7:
	qz = qv + 65536
	goto d8
d9:
	qF = p
	goto ea
eb:
	qG = fY - p
	goto ec
as:
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if fZ == 0 {
		vJ = base.I32_rem_u_s(0-fZ, L)
		cw = vJ
		goto i
	}
	qJ = base.I32_rem_u_s(fZ, L)
	if qJ != 0 {
		goto ei
	}
	qK = 0
ej:
	cw = qK
	goto i
ei:
	qK = L - qJ
	goto ej
at:
	qO = ct
	goto au
aw:
	qY = qX + 65536
	goto ax
ay:
	if uint32(aC) < uint32(aD) {
		goto ek
	}
	q0 = 0
el:
	cw = aC - aD + q0
	goto i
ek:
	q0 = L
	goto el
az:
	q7 = q6 + 65536
	goto aA
aC:
	f5 = 11
	f6 = 0
	if ai == f6 {
		gc = f6
		goto p
	}
	if ai&1 == 0 {
		goto em
	}
	cx = ai
	f8 = f4
en:
	if cx == 1 {
		rf = f8
		goto O
	}
	aF = cx
	f9 = f5
	aG = f8
	aH = base.B2i32(uint32(f5) <= uint32(cx))
	aE = aF
	U = f9
	cy = aG
	ga = aH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 0 {
		goto eo
	}
	rb = aE
	rc = cy
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = rb - U
	if rd == 0 {
		gc = f6
		goto p
	}
	gb = rd
	re = rc
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = re ^ (int32(uint32(U)>>1) ^ U)
	aI = int32(uint32(gb) >> 1)
	if gb&2 == 0 {
		gb = aI
		re = cz
		goto eq
	}
	if aI == 1 {
		rf = cz
		goto O
	}
	if uint32(U) <= uint32(aI) {
		rb = aI
		rc = cz
		goto ep
	}
	aF = aI
	aG = cz
	aH = 0
	aE = aF
	cy = aG
	ga = aH
	goto P
er:
	if gc == -1 {
		W = f5
		goto c
	}
	goto aD
p:
	goto er
em:
	f7 = ai
	q8 = f4
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q9 = q8 ^ 14
	ra = int32(uint32(f7) >> 1)
	if f7&2 == 0 {
		f7 = ra
		q8 = q9
		goto es
	}
	cx = ra
	f8 = q9
	goto en
O:
	gc = 1 - rf&2
	goto p
eo:
	aF = U
	f9 = aE
	aG = aE&U ^ cy
	aH = 1
	aE = aF
	U = f9
	cy = aG
	ga = aH
	goto P
aE:
	rj = cA & (cA - 1)
	goto aF
j:
	switch c - 1 {
	case 0:
		goto et
	case 1:
		goto eu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = -1
	r = c
	gf = -1
	y = h
Q:
	gg = 19
	gi = 4
	f = gg
	gh = gi
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(r < 10) == 0 {
		goto ew
	}
	if r == 1 {
		goto ex
	}
	cQ = 2
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>1)&127)+uint32(_consts[22]))))
	sM = (cQ - f*sL) * sL
	sN = sM * (cQ - f*sM)
	cR = int32(uint32(f) >> 16)
	cS = f & 65535
	if r <= cQ {
		goto ey
	}
	sO = r
ez:
	sP = sO - 1
	sQ = sP
	gL = y
	gM = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = *(*int32)(unsafe.Add(a, uint32(gL)))
	sS = (sR - gM) * sN
	gN = 16
	sT = int32(uint32(sS) >> (uint(gN) % 32))
	sU = sT * cS
	sV = sS & 65535
	sW = sU + sV*cR + int32(uint32(sV*cS)>>(uint(gN)%32))
	sX = cR * sT
	if uint32(sW) < uint32(sU) {
		goto eB
	}
	sY = sX
eC:
	aP = int32(uint32(sW)>>(uint(gN)%32)) + base.B2i32(uint32(sR) < uint32(gM)) + sY
	sZ = sQ - 1
	if sZ != 0 {
		sQ = sZ
		gL = gL + 4
		gM = aP
		goto eA
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y+sP<<2)))
	if uint32(aQ) <= uint32(f) {
		goto eD
	}
	s1 = (aQ - aP) * sN
	gO = 16
	s2 = int32(uint32(s1) >> (uint(gO) % 32))
	s3 = s2 * cS
	s4 = s1 & 65535
	s5 = s3 + s4*cR + int32(uint32(s4*cS)>>(uint(gO)%32))
	s6 = s2 * cR
	if uint32(s5) < uint32(s3) {
		goto eE
	}
	s7 = s6
eF:
	cT = int32(uint32(s5)>>(uint(gO)%32)) + base.B2i32(uint32(aQ) < uint32(aP)) + s7
q:
	gP = f
	ak = cT
eG:
	if ak == 0 {
		goto eH
	}
	gQ = 0
	if ak == gQ {
		cX = gQ
		goto r
	}
	if ak&1 == 0 {
		goto eI
	}
	cU = ak
	gS = gP
eJ:
	if cU == 1 {
		tf = gS
		goto R
	}
	aS = cU
	gT = f
	aT = gS
	aU = base.B2i32(uint32(f) <= uint32(cU))
	aR = aS
	V = gT
	cV = aT
	gU = aU
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gU == 0 {
		goto eK
	}
	tb = aR
	tc = cV
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = tb - V
	if td == 0 {
		cX = gQ
		goto r
	}
	gV = td
	te = tc
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = te ^ (int32(uint32(V)>>1) ^ V)
	aV = int32(uint32(gV) >> 1)
	if gV&2 == 0 {
		gV = aV
		te = cW
		goto eM
	}
	if aV == 1 {
		tf = cW
		goto R
	}
	if uint32(V) <= uint32(aV) {
		tb = aV
		tc = cW
		goto eL
	}
	aS = aV
	aT = cW
	aU = 0
	aR = aS
	cV = aT
	gU = aU
	goto S
aG:
	m.StepsLeft = b - 1
	vL = Fn15116(m, h, c)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	if vL == 0 {
		goto j
	}
	Y = 0
	goto d
eu:
	m.StepsLeft = b - 1
	vO = Fn15105(m, n+24, 0, h, 2)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	vR = *(*int32)(unsafe.Add(a, uint32(n)+40))
	vS = *(*int32)(unsafe.Add(a, uint32(n)+44))
	r = vR
	gf = vQ
	y = vS
	goto Q
et:
	rk = 1
	if uint32(aj) < 256 {
		goto eN
	}
	rl = 9
eO:
	if uint32(aj) < 16777216 {
		goto eP
	}
	rm = 25
eQ:
	if uint32(aj) < 65536 {
		goto eR
	}
	ge = rm
eS:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ge)%32)))+uint32(_consts[16]))))
	aJ = 1
	rn = int32(uint32(ge+vN-aJ) >> (uint(aJ) % 32))
	ro = int32(int64(rk<<(uint(rn-aJ)%32)) + int64(int32(uint32(int32(uint32(aj)>>(uint(aJ)%32)))>>(uint(rn)%32))))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ro
	r = aJ
	gf = ro
	y = h
	goto Q
eN:
	rl = rk
	goto eO
eP:
	rm = 17
	goto eQ
eR:
	ge = rl
	goto eS
ew:
	rp = 0
	if r == rp {
		goto eT
	}
	if f < 0 {
		goto eU
	}
	cG = *(*int32)(unsafe.Add(a, uint32(y+r<<2-4)))
	if uint32(f) <= uint32(cG) {
		goto eV
	}
	gu = r - 1
	if gu == 0 {
		sI = cG
		goto eW
	}
	vT = *(*int32)(unsafe.Add(a, uint32(y+gu<<2-4)))
	cH = gu
	rU = cG
	cI = vT
eX:
	if uint32(f) < 256 {
		goto eY
	}
	rV = 9
eZ:
	if uint32(f) < 16777216 {
		goto e0
	}
	rW = 25
e1:
	if uint32(f) < 65536 {
		goto e2
	}
	gv = rW
e3:
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(gv)%32)))+uint32(_consts[16]))))
	rX = gv + vU
	rY = rX - 1
	aM = 33 - rX
	q = f << (uint(aM) % 32)
	rZ = int32(int64(q) ^ int64(int32(-1)))
	r0 = 16
	cJ = int32(uint32(q) >> (uint(r0) % 32))
	aN = base.I32_div_u_s(rZ, cJ)
	r1 = 65535
	gw = (rZ-cJ*aN)<<(uint(r0)%32) | r1
	r2 = q & r1
	gx = r2 * aN
	if uint32(gx) <= uint32(gw) {
		cK = aN
		cL = gw
		goto s
	}
	r3 = aN - 1
	aO = int32(int64(gw) + int64(q))
	if uint32(aO) < uint32(q) {
		goto e4
	}
	if uint32(gx) <= uint32(aO) {
		goto e5
	}
	cK = aN - 2
	cL = int32(int64(aO) + int64(q))
s:
	r4 = int32(int64(rU<<(uint(aM)%32)) | int64(int32(uint32(cI)>>(uint(rY)%32))))
	r5 = cL - gx
	cM = base.I32_div_u_s(r5, cJ)
	r6 = (r5-cM*cJ)<<16 | 65535
	r7 = cM * r2
	if uint32(r6) < uint32(r7) {
		goto e6
	}
	cN = cM
e7:
	sc = cN | cK<<16
	if cH <= 1 {
		goto e8
	}
	gy = int32(uint32(sc) >> 16)
	gz = cN & 65535
	gA = cH<<2 + y - 8
	cO = r4
	sd = cI
	se = cH - 1
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = 16
	sg = int32(uint32(cO) >> (uint(sf) % 32))
	sh = sg * gy
	si = sg * gz
	sj = cO & 65535
	sk = sj * gz
	gB = si + sj*gy + int32(uint32(sk)>>(uint(sf)%32))
	if uint32(gB) < uint32(si) {
		goto fa
	}
	sl = sh
fb:
	sm = 16
	sn = sk&65535 | gB<<(uint(sm)%32)
	gC = *(*int32)(unsafe.Add(a, uint32(gA)))
	so = int32(int64(sd<<(uint(aM)%32)) | int64(int32(uint32(gC)>>(uint(rY)%32))))
	sp = sn + so
	sq = (cO+(sl+int32(uint32(gB)>>(uint(sm)%32)))^-1-base.B2i32(uint32(sp) < uint32(sn)))*q + so
	if uint32(sp) < uint32(sq) {
		goto fc
	}
	sr = 0
fd:
	gD = sr + sq
	if uint32(q) <= uint32(gD) {
		goto fe
	}
	gE = gD
ff:
	ss = se - 1
	if 0 < ss {
		gA = gA - 4
		cO = gE
		sd = gC
		se = ss
		goto e9
	}
	cP = gE
	gF = gy
	gG = gz
	st = gC
fg:
	su = 16
	sv = int32(uint32(cP) >> (uint(su) % 32))
	sw = sv * gF
	sx = sv * gG
	sy = cP & 65535
	sz = sy * gG
	gH = sx + sy*gF + int32(uint32(sz)>>(uint(su)%32))
	if uint32(gH) < uint32(sx) {
		goto fh
	}
	sA = sw
fi:
	sB = 16
	sC = sz&65535 | gH<<(uint(sB)%32)
	sD = st << (uint(aM) % 32)
	sE = int32(int64(sC) + int64(sD))
	sF = int32(int64((cP+(sA+int32(uint32(gH)>>(uint(sB)%32)))^-1-base.B2i32(uint32(sE) < uint32(sC)))*q) + int64(sD))
	if uint32(sE) < uint32(sF) {
		goto fj
	}
	sG = 0
fk:
	gI = sG + sF
	if uint32(q) <= uint32(gI) {
		goto fl
	}
	sH = gI
fm:
	sI = int32(uint32(sH) >> (uint(aM) % 32))
eW:
	gJ = sI
T:
	gP = rp
	ak = gJ
	goto eG
eT:
	gJ = 0
	goto T
eU:
	rq = *(*int32)(unsafe.Add(a, uint32(y+r<<2-4)))
	if uint32(f) <= uint32(rq) {
		goto fn
	}
	rr = 0
fo:
	gj = rq - rr
	if r == 1 {
		gt = gj
		goto U
	}
	rs = f ^ -1
	rt = 16
	cB = int32(uint32(f) >> (uint(rt) % 32))
	aK = base.I32_div_u_s(rs, cB)
	ru = 65535
	gk = (rs-aK*cB)<<(uint(rt)%32) | ru
	rv = f & ru
	gl = aK * rv
	if uint32(gl) <= uint32(gk) {
		cC = aK
		cD = gk
		goto t
	}
	rw = aK - 1
	aL = f + gk
	if uint32(aL) < uint32(f) {
		goto fp
	}
	if uint32(gl) <= uint32(aL) {
		goto fq
	}
	cC = aK - 2
	cD = f + aL
t:
	rx = cD - gl
	cE = base.I32_div_u_s(rx, cB)
	ry = (rx-cE*cB)<<16 | 65535
	rz = cE * rv
	if uint32(ry) < uint32(rz) {
		goto fr
	}
	gm = cE
fs:
	if r < 2 {
		gt = gj
		goto U
	}
	rE = gm & 65535
	rF = 16
	rG = int32(uint32(gm|cC<<(uint(rF)%32)) >> (uint(rF) % 32))
	gn = r<<2 + y - 8
	cF = gj
	rH = r - 1
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	rI = 16
	rJ = int32(uint32(cF) >> (uint(rI) % 32))
	rK = rJ * rG
	rL = rJ * rE
	rM = cF & 65535
	rN = rM * rE
	gq = rL + rM*rG + int32(uint32(rN)>>(uint(rI)%32))
	if uint32(gq) < uint32(rL) {
		goto fu
	}
	rO = rK
fv:
	rP = 16
	rQ = gp + (rN&65535 | gq<<(uint(rP)%32))
	rR = gp - (cF+(rO+int32(uint32(gq)>>(uint(rP)%32)))+base.B2i32(uint32(rQ) < uint32(gp))+1)*f
	if uint32(rQ) < uint32(rR) {
		goto fw
	}
	rS = 0
fx:
	gr = rS + rR
	if uint32(f) <= uint32(gr) {
		goto fy
	}
	gs = gr
fz:
	rT = rH - 1
	if 0 < rT {
		gn = gn - 4
		cF = gs
		rH = rT
		goto ft
	}
	gt = gs
U:
	gJ = gt
	goto T
fn:
	rr = f
	goto fo
fp:
	cC = rw
	cD = aL
	goto t
fq:
	cC = rw
	cD = aL
	goto t
fr:
	rA = -1
	rB = f + ry
	if uint32(rB) < uint32(rz) {
		goto fA
	}
	rC = rA
fB:
	if uint32(rB) < uint32(f) {
		goto fC
	}
	rD = rC
fD:
	gm = cE + rD
	goto fs
fA:
	rC = -2
	goto fB
fC:
	rD = rA
	goto fD
fu:
	rO = rK + 65536
	goto fv
fw:
	rS = f
	goto fx
fy:
	gs = gr - f
	goto fz
eV:
	cH = r
	rU = 0
	cI = cG
	goto eX
eY:
	rV = 1
	goto eZ
e0:
	rW = 17
	goto e1
e2:
	gv = rV
	goto e3
e4:
	cK = r3
	cL = aO
	goto s
e5:
	cK = r3
	cL = aO
	goto s
e6:
	r8 = -1
	r9 = int32(int64(r6) + int64(q))
	if uint32(r9) < uint32(r7) {
		goto fE
	}
	sa = r8
fF:
	if uint32(r9) < uint32(q) {
		goto fG
	}
	sb = sa
fH:
	cN = cM + sb
	goto e7
fE:
	sa = -2
	goto fF
fG:
	sb = r8
	goto fH
e8:
	cP = r4
	gF = int32(uint32(sc) >> 16)
	gG = cN & 65535
	st = cI
	goto fg
fa:
	sl = sh + 65536
	goto fb
fc:
	sr = q
	goto fd
fe:
	gE = gD - q
	goto ff
fh:
	sA = sw + 65536
	goto fi
fj:
	sG = q
	goto fk
fl:
	sH = gI - q
	goto fm
ex:
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if gK == 0 {
		vV = base.I32_rem_u_s(0-gK, f)
		cT = vV
		goto q
	}
	sJ = base.I32_rem_u_s(gK, f)
	if sJ != 0 {
		goto fI
	}
	sK = 0
fJ:
	cT = sK
	goto q
fI:
	sK = f - sJ
	goto fJ
ey:
	sO = cQ
	goto ez
eB:
	sY = sX + 65536
	goto eC
eD:
	if uint32(aP) < uint32(aQ) {
		goto fK
	}
	s0 = 0
fL:
	cT = aP - aQ + s0
	goto q
fK:
	s0 = f
	goto fL
eE:
	s7 = s6 + 65536
	goto eF
eH:
	Y = 0
	goto d
fM:
	if uint32(gf) <= uint32(f) {
		goto fN
	}
	gg = f + gh
	gi = 6 - gh
	f = gg
	gh = gi
	goto ev
fO:
	switch cX {
	case 0:
		Y = cX
		goto d
	case 1:
		goto fM
	default:
		W = f
		goto c
	}
r:
	goto fO
eI:
	gR = ak
	s8 = gP
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = s8 ^ (int32(uint32(f)>>1) ^ f)
	ta = int32(uint32(gR) >> 1)
	if gR&2 == 0 {
		gR = ta
		s8 = s9
		goto fP
	}
	cU = ta
	gS = s9
	goto eJ
R:
	cX = 1 - tf&2
	goto r
eK:
	aS = V
	gT = aR
	aT = aR&V ^ cV
	aU = 1
	aR = aS
	V = gT
	cV = aT
	gU = aU
	goto S
fN:
	Y = 1
	goto d
dj:
	if cY < 0 {
		goto fQ
	}
	ti = tg
fR:
	X = ti
	goto M
fQ:
	ti = -1
	goto fR
V:
	tr = -1
	ts = tq & tr
	if ts != 0 {
		g2 = aW
		z = ts
		goto L
	}
	if 4 == tj {
		tx = tr
		goto dp
	}
	tt = aW
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = tt + 4
	tu = *(*int32)(unsafe.Add(a, uint32(g1)))
	if tu == 0 {
		tt = g1
		goto fS
	}
	g2 = g1
	z = tu
	goto L
fT:
	tq = gY - 1
	goto V
dk:
	c0 = cZ
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 == 0 {
		goto fT
	}
	vW = *(*int32)(unsafe.Add(a, uint32(c0+(gX-4))))
	if vW == 0 {
		c0 = c0 - 4
		goto fU
	}
	tq = gY
	goto V
dl:
	tl = aW
	gZ = tj - cZ - 4
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gZ == 0 {
		goto fW
	}
	tm = 4
	g0 = tl + tm
	tn = *(*int32)(unsafe.Add(a, uint32(g0)))
	if tn == -1 {
		tl = g0
		gZ = gZ - tm
		goto fV
	}
	to = g0
	tp = tn
	goto dm
fW:
	X = gW << 5
	goto M
u:
	vY = int32(*(*uint8)(unsafe.Add(a, uint32((tv-c1)&c1)+uint32(_consts[16]))))
	tw = vY + g3
	goto do
fX:
	if z&16711680 != 0 {
		goto fY
	}
	g3 = 22
	c1 = int32(uint32(z) >> 24)
	goto u
dn:
	if z&65280 == 0 {
		goto fX
	}
	g3 = 6
	c1 = int32(uint32(z) >> 8)
	goto u
fY:
	g3 = 14
	c1 = int32(uint32(z) >> 16)
	goto u
dq:
	E = tz + 1
	goto dr
ds:
	tF = 1
	goto dz
dt:
	tC = 1
	goto du
dv:
	tD = 17
	goto dw
dx:
	g5 = tC
	goto dy
dA:
	m.StepsLeft = b - 1
	Fn15079(m, k, E)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	goto dN
dC:
	m.StepsLeft = b - 1
	Fn15120(m, j, k, E)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	goto dD
dE:
	tM = int32(uint32(c4) >> 31)
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn15122(m, i, i, E)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14979(m, i, j, i)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(j)))
	wg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = wk
	*(*int32)(unsafe.Add(a, uint32(i))) = wf
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = wh
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = wj
	goto dI
dL:
	m.StepsLeft = b - 1
	Fn15119(m, i, j, E)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	goto dM
dP:
	aY = 0
	goto h
aJ:
	m.StepsLeft = b - 1
	Fn14982(m, tZ)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn16321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bO, hX, ef, c, hY, eg, eh, e, d, bP, bQ, ao, bR, bS, ap, br int32
	var ei, ej, ek, hZ, el, em, en, eo, h0, ep, eq, er, es, cp, h1, et int32
	var eu, bT, aq, l, bU, cq, cr, h2, ar, ev, h3, bV, H, I, as, ew int32
	var ex, at, cs, ey, h4, ez, h5, h6, eA, au, bs, h7, eB, eC, ct, eD int32
	var eE, cu, cv, cw, h8, eF, eG, eH, h9, n, J, cx, eI, bW, i, av int32
	var bX, bY, aw, bt, eJ, eK, eL, ia, eM, eN, eO, eP, ib, eQ, eR, eS int32
	var eT, cy, ic, eU, eV, bZ, ax, o, b0, cz, id, ay, eW, ie, b1, K int32
	var L, az, eX, eY, aA, cA, eZ, ig, e0, ih, ii, e1, aB, bu, ij, e2 int32
	var e3, cB, e4, e5, cC, cD, cE, ik, e6, e7, e8, il, p, N, cF, e9 int32
	var b2, C, cG, fa, fb, fc, fd, fe, bv, b3, b4, b5, bw, im, cH, aC int32
	var in, ff, cI, cJ, fg, cK, fh, O, fi, cL, cM, io, aD, fj, ip, b6 int32
	var P, Q, aE, fk, fl, aF, cN, fm, iq, fn, ir, is, fo, aG, bx, it int32
	var fp, fq, cO, fr, fs, cP, cQ, cR, iu, ft, fu, fv, iv, q, r, cS int32
	var fw, cT, fx, cU, g, by, iw, cV, aH, ix, fy, cW, cX, fz, cY, fA int32
	var R, fB, cZ, iy, aI, fC, iz, b7, S, T, aJ, fD, fE, aK, c0, fF int32
	var iA, fG, iB, iC, fH, aL, bz, iD, fI, fJ, c1, fK, fL, c2, c3, c4 int32
	var iE, fM, fN, fO, iF, s, t, c5, fP, c6, fQ, c7, j, c8, fR, fS int32
	var fT, fU, fV, b8, b9, ca, bA, iG, c9, aM, iH, fW, da, db, aN, dc int32
	var dd, iI, aO, fX, iJ, cb, U, V, aP, fY, fZ, aQ, de, f0, iK, f1 int32
	var iL, iM, f2, aR, bB, iN, f3, f4, df, f5, f6, dg, dh, di, iO, f7 int32
	var f8, f9, iP, u, E, W, ga, gb, gc, aS, k, bC, iQ, dj, aT, iR int32
	var gd, dk, dl, aU, dm, iS, aV, ge, iT, cc, X, Y, aW, gf, gg, aX int32
	var dn, gh, iU, gi, iV, iW, gj, aY, bD, iX, gk, gl, do, gm, gn, dp int32
	var dq, dr, iY, gp, gq, gr, iZ, v, F, Z, gs, gt, gu, aZ, D, ds int32
	var gv, dt, du, gw, gx, gy, gz, a0, i0, dv, dw, dx, gA, cd, ce, bE int32
	var i1, dy, a1, i2, gB, dz, dA, a2, dB, dC, i3, a3, gC, i4, cf, aa int32
	var ab, a4, gD, gE, a5, dD, gF, i5, gG, i6, i7, gH, a6, bF, i8, gI int32
	var gJ, dE, gK, gL, dF, dG, dH, i9, gM, gN, gO, ja, w, ac, ad, cg int32
	var gP, gQ, gR, gS, gT, dI, h, bG, jb, dJ, a7, jc, gU, dK, dL, a8 int32
	var dM, jd, a9, gV, je, ch, ae, af, ba, gW, gX, bb, dN, gY, jf, gZ int32
	var jg, jh, g0, bc, bH, ji, g1, g2, dO, g3, g4, dP, dQ, dR, jj, g5 int32
	var g6, g7, jk, x, ag, ah, ci, g8, g9, ha, hb, hc, dS, y, dT, hd int32
	var bI, bJ, he, hf, hg, hh, hi, hj, cj, ck, cl, bK, jl, dU, bd, jm int32
	var hk, dV, dW, be, dX, dY, jn, bf, hl, jo, cm, ai, aj, bg, hm, hn int32
	var bh, dZ, ho, jp, hp, jq, jr, hq, bi, bL, js, hr, hs, d0, ht, hu int32
	var d1, d2, d3, jt, hv, hw, hx, ju, z, bj, ak, hy, hz, hA, d4, A int32
	var bM, jv, d5, bk, jw, hB, d6, d7, bl, d8, jx, bm, hC, jy, cn, al int32
	var am, bn, hD, hE, bo, d9, hF, jz, hG, jA, jB, hH, bp, bN, jC, hI int32
	var hJ, ea, hK, hL, eb, ec, ed, jD, hM, hN, hO, jE, B, bq, an, hP int32
	var hQ, hR, ee, G, co, hS, hT, hU, hV, hW, f int32
	_ = i0
	bO = 0
	hX = m.G0
	ef = 16
	c = hX - ef
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	eg = l2 & 2
	eh = l2 & 65535
	e = int32(uint32(l2) >> (uint(ef) % 32))
	d = l0 + hY<<1
	bP = bO
	bQ = bO
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != 0 {
		i = bQ
		goto p
	}
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == bR {
		goto aY
	}
	bS = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ao))))
	br = base.I32_extend8_s(ap)
	if 0 <= br {
		goto aZ
	}
	if base.B2i32(bR == bS)|base.B2i32(uint32((br+58)&255) < 252) != 0 {
		goto O
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(l3+bS))))
	if -65 < el {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 2
	em = el&255 + ap<<6 - 12416
	en = em << 1
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(l1+en))))
	if eo != 0 {
		i = eo
		goto p
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+en))))
	bT = em
	aq = h0
J:
	if uint32(aq) < 4096 {
		l = aq
		bU = bT
		goto x
	}
	i = aq & 64512
p:
	if bP != 0 {
		C = bP
		goto q
	}
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == bX {
		goto a1
	}
	bY = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l5+av))))
	bt = base.I32_extend8_s(aw)
	if 0 <= bt {
		goto a2
	}
	if base.B2i32(bX == bY)|base.B2i32(uint32((bt+58)&255) < 252) != 0 {
		goto P
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(l5+bY))))
	if -65 < eM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 2
	eN = eM&255 + aw<<6 - 12416
	eO = eN << 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eO))))
	if eP != 0 {
		C = eP
		goto q
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(d+eO))))
	bZ = eN
	ax = ib
K:
	if uint32(ax) < 4096 {
		o = ax
		b0 = bZ
		goto y
	}
	C = ax & 64512
q:
	if C == i {
		goto a3
	}
	fa = 65535
	fb = i & fa
	fc = C & fa
	if fb != fc {
		goto a4
	}
	if i == 2 {
		goto Q
	}
	fe = 16
	bP = int32(uint32(C) >> (uint(fe) % 32))
	bQ = int32(uint32(i) >> (uint(fe) % 32))
	goto N
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a5:
	bv = l2 & 61440
	if bv == 0 {
		goto L
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	b4 = b3
	b5 = b3
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 != 0 {
		g = b5
		goto l
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == im {
		goto a6
	}
	cH = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bw))))
	if 0 <= base.I32_extend8_s(aC) {
		goto a7
	}
	if uint32(aC) <= 197 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw + 3
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cH+1))))
	if aC != 226 {
		goto a9
	}
	cI = d + ff<<1 + 512
T:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if 4096 <= uint32(cJ) {
		fg = cJ
		goto U
	}
	O = cJ
ba:
	fi = 192
	if uint32(e) < uint32(O) {
		g = fi
		goto l
	}
	cL = c + 4
	cM = c + 12
	if uint32(O-3072) < 4294965248 {
		q = O
		goto b
	}
	if 2048 <= uint32(O) {
		goto bb
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cM)))
	fj = 0
	if aC|base.B2i32(fj <= aD) == fj {
		goto bc
	}
	b6 = O&1023 + 448
	P = *(*int32)(unsafe.Add(a, uint32(cL)))
	if P == aD {
		cP = b6
		goto V
	}
	Q = P + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+P))))
	fk = base.I32_extend8_s(aE)
	if 0 <= fk {
		goto bd
	}
	if base.B2i32(Q == aD)|base.B2i32(uint32((fk+58)&255) < 252) != 0 {
		goto W
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(l3+Q))))
	if -65 < fl {
		goto W
	}
	aG = fl&255 + aE<<6 - 12416
	bx = P + 2
z:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(d+b6<<1))))
	fp = b6
	fq = it
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(uint32(fq)>>9) + fp
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(d+cO<<1))))
	fs = fr & 511
	if fs < aG {
		fp = cO
		fq = fr
		goto be
	}
	if aG != fs {
		cP = b6
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = bx
	cP = cO
V:
	cQ = 1
	cR = d + cP<<(uint(cQ)%32)
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	ft = int32(uint32(iu) >> 9)
	if ft == cQ {
		q = cQ
		goto b
	}
	fu = 2
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cR+fu))))
	if ft == fu {
		q = fv
		goto b
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(cR+4))))
	q = iv<<16 | fv
b:
	r = q
X:
	if uint32(r) <= 65535 {
		goto bf
	}
	fx = r & 65535
	if uint32(fx) <= 4095 {
		goto bg
	}
	g = r&65012704 + 2097184
l:
	if b4 != 0 {
		j = b4
		goto m
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by == iw {
		goto bh
	}
	cV = by + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(by+l5))))
	if 0 <= base.I32_extend8_s(aH) {
		goto bi
	}
	if uint32(aH) <= 197 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 3
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cV+1))))
	if aH != 226 {
		goto bk
	}
	cW = d + fy<<1 + 512
Z:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	if 4096 <= uint32(cX) {
		fz = cX
		goto aa
	}
	R = cX
bl:
	fB = 192
	if uint32(e) < uint32(R) {
		j = fB
		goto m
	}
	cZ = c + 8
	if uint32(R-3072) < 4294965248 {
		s = R
		goto c
	}
	if 2048 <= uint32(R) {
		goto bm
	}
	aI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fC = 0
	if aH|base.B2i32(fC <= aI) == fC {
		goto bn
	}
	b7 = R&1023 + 448
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == aI {
		c2 = b7
		goto ab
	}
	T = S + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5+S))))
	fD = base.I32_extend8_s(aJ)
	if 0 <= fD {
		goto bo
	}
	if base.B2i32(T == aI)|base.B2i32(uint32((fD+58)&255) < 252) != 0 {
		goto ac
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(l5+T))))
	if -65 < fE {
		goto ac
	}
	aL = fE&255 + aJ<<6 - 12416
	bz = S + 2
A:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(d+b7<<1))))
	fI = b7
	fJ = iD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(uint32(fJ)>>9) + fI
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(d+c1<<1))))
	fL = fK & 511
	if fL < aL {
		fI = c1
		fJ = fK
		goto bp
	}
	if aL != fL {
		c2 = b7
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	c2 = c1
ab:
	c3 = 1
	c4 = d + c2<<(uint(c3)%32)
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	fM = int32(uint32(iE) >> 9)
	if fM == c3 {
		s = c3
		goto c
	}
	fN = 2
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c4+fN))))
	if fM == fN {
		s = fO
		goto c
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(c4+4))))
	s = iF<<16 | fO
c:
	t = s
ad:
	if uint32(t) <= 65535 {
		goto bq
	}
	fQ = t & 65535
	if uint32(fQ) <= 4095 {
		goto br
	}
	j = t&65012704 + 2097184
m:
	if j == g {
		goto bs
	}
	fR = 65535
	fS = g & fR
	fT = j & fR
	if fS != fT {
		goto bt
	}
	if g == 2 {
		goto L
	}
	fU = 16
	b4 = int32(uint32(j) >> (uint(fU) % 32))
	b5 = int32(uint32(g) >> (uint(fU) % 32))
	goto R
bu:
	i = bW
	goto p
aY:
	i = 2
	goto p
x:
	if uint32(e) < uint32(l) {
		goto bv
	}
	cq = c + 4
	cr = c + 12
	if uint32(l-3072) < 4294965248 {
		n = l
		goto d
	}
	if 2048 <= uint32(l) {
		goto bw
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	ev = 0
	if bU|base.B2i32(ev <= ar) == ev {
		goto bx
	}
	bV = l&1023 + 448
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	if H == ar {
		cu = bV
		goto ae
	}
	I = H + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3+H))))
	ew = base.I32_extend8_s(as)
	if 0 <= ew {
		goto by
	}
	if base.B2i32(I == ar)|base.B2i32(uint32((ew+58)&255) < 252) != 0 {
		goto af
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(l3+I))))
	if -65 < ex {
		goto af
	}
	au = ex&255 + as<<6 - 12416
	bs = H + 2
B:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bV<<1))))
	eB = bV
	eC = h7
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(uint32(eC)>>9) + eB
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(d+ct<<1))))
	eE = eD & 511
	if eE < au {
		eB = ct
		eC = eD
		goto bz
	}
	if au != eE {
		cu = bV
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = bs
	cu = ct
ae:
	cv = 1
	cw = d + cu<<(uint(cv)%32)
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	eF = int32(uint32(h8) >> 9)
	if eF == cv {
		n = cv
		goto d
	}
	eG = 2
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cw+eG))))
	if eF == eG {
		n = eH
		goto d
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(cw+4))))
	n = h9<<16 | eH
d:
	J = n
ag:
	if J == 1 {
		goto bA
	}
	cx = J & 65535
	if 4096 <= uint32(cx) {
		bW = J & -67044352
		goto ah
	}
	if uint32(e) < uint32(cx) {
		bW = J & -458760
		goto ah
	}
	if uint32(cx) <= 3071 {
		goto bB
	}
	eI = 0
bC:
	bW = eI
ah:
	if bW == 0 {
		goto aX
	}
	goto bu
aZ:
	ei = ap << 1
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ei))))
	if ej != 0 {
		i = ej
		goto p
	}
	ek = 0
	if base.B2i32(eg == ek)|base.B2i32(uint32((br-58)&255) <= 245) != ek {
		hZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+ei))))
		bT = ap
		aq = hZ
		goto J
	}
	f = -2
	goto a
O:
	ep = 1
	eq = ao + 2
	if base.B2i32(bR <= eq)&base.B2i32(0 <= bR) != 0 {
		l = ep
		bU = ap
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 3
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bS))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l3+eq))))
	cp = base.I32_extend8_s(es)
	if base.B2i32(br != -30)|base.B2i32(er != 128)|base.B2i32(-65 < cp) == 0 {
		goto bD
	}
	if base.B2i32(br != -17)|base.B2i32(er != 191) != 0 {
		l = ep
		bU = ap
		goto x
	}
	et = 239
	if cp == -66 {
		l = 3
		bU = et
		goto x
	}
	if cp == -65 {
		goto bE
	}
	eu = 1
bF:
	bT = et
	aq = eu
	goto J
bD:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+es<<1)+512)))
	bT = 226
	aq = h1
	goto J
bE:
	eu = 64680
	goto bF
bv:
	i = l & 4088
	goto p
bw:
	h2 = *(*int32)(unsafe.Add(a, uint32(d+l&1023<<1+896)))
	J = h2
	goto ag
bx:
	h3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = h3 - 1
	J = 2
	goto ag
by:
	if as != 0 {
		goto bG
	}
	if 0 <= ar {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = H
	au = -1
	bs = I
	goto B
af:
	at = 1
	cs = H + 2
	if base.B2i32(ar <= cs)&base.B2i32(0 <= ar) != 0 {
		n = at
		goto d
	}
	ey = as - 226
	if ey != 0 {
		goto bI
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+I))))
	if h4 != 128 {
		n = at
		goto d
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(l3+cs))))
	if -65 < ez {
		n = at
		goto d
	}
	eA = ez&255 | 256
bJ:
	au = eA
	bs = H + 3
	goto B
bK:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+I))))
	if h5 != 191 {
		n = at
		goto d
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cs))))
	if h6&254 != 190 {
		n = at
		goto d
	}
	eA = -1
	goto bJ
bI:
	if ey == 13 {
		goto bK
	}
	n = at
	goto d
bG:
	au = as
	bs = I
	goto B
bH:
	au = as
	bs = I
	goto B
bA:
	f = -2
	goto a
bB:
	eI = J
	goto bC
bL:
	C = b2
	goto q
a1:
	C = 2
	goto q
y:
	if uint32(e) < uint32(o) {
		goto bM
	}
	cz = c + 8
	if uint32(o-3072) < 4294965248 {
		p = o
		goto e
	}
	if 2048 <= uint32(o) {
		goto bN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cz)))
	eW = 0
	if b0|base.B2i32(eW <= ay) == eW {
		goto bO
	}
	b1 = o&1023 + 448
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == ay {
		cC = b1
		goto ai
	}
	L = K + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l5+K))))
	eX = base.I32_extend8_s(az)
	if 0 <= eX {
		goto bP
	}
	if base.B2i32(L == ay)|base.B2i32(uint32((eX+58)&255) < 252) != 0 {
		goto aj
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(l5+L))))
	if -65 < eY {
		goto aj
	}
	aB = eY&255 + az<<6 - 12416
	bu = K + 2
C:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(d+b1<<1))))
	e2 = b1
	e3 = ij
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(uint32(e3)>>9) + e2
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cB<<1))))
	e5 = e4 & 511
	if e5 < aB {
		e2 = cB
		e3 = e4
		goto bQ
	}
	if aB != e5 {
		cC = b1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	cC = cB
ai:
	cD = 1
	cE = d + cC<<(uint(cD)%32)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	e6 = int32(uint32(ik) >> 9)
	if e6 == cD {
		p = cD
		goto e
	}
	e7 = 2
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cE+e7))))
	if e6 == e7 {
		p = e8
		goto e
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(cE+4))))
	p = il<<16 | e8
e:
	N = p
ak:
	if N == 1 {
		goto bR
	}
	cF = N & 65535
	if 4096 <= uint32(cF) {
		b2 = N & -67044352
		goto al
	}
	if uint32(e) < uint32(cF) {
		b2 = N & -458760
		goto al
	}
	if uint32(cF) <= 3071 {
		goto bS
	}
	e9 = 0
bT:
	b2 = e9
al:
	if b2 == 0 {
		goto a0
	}
	goto bL
a2:
	eJ = aw << 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eJ))))
	if eK != 0 {
		C = eK
		goto q
	}
	eL = 0
	if base.B2i32(eg == eL)|base.B2i32(uint32((bt-58)&255) <= 245) != eL {
		ia = int32(*(*uint16)(unsafe.Add(a, uint32(d+eJ))))
		bZ = aw
		ax = ia
		goto K
	}
	f = -2
	goto a
P:
	eQ = 1
	eR = av + 2
	if base.B2i32(bX <= eR)&base.B2i32(0 <= bX) != 0 {
		o = eQ
		b0 = aw
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 3
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l5+bY))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l5+eR))))
	cy = base.I32_extend8_s(eT)
	if base.B2i32(bt != -30)|base.B2i32(eS != 128)|base.B2i32(-65 < cy) == 0 {
		goto bU
	}
	if base.B2i32(bt != -17)|base.B2i32(eS != 191) != 0 {
		o = eQ
		b0 = aw
		goto y
	}
	eU = 239
	if cy == -66 {
		o = 3
		b0 = eU
		goto y
	}
	if cy == -65 {
		goto bV
	}
	eV = 1
bW:
	bZ = eU
	ax = eV
	goto K
bU:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(d+eT<<1)+512)))
	bZ = 226
	ax = ic
	goto K
bV:
	eV = 64680
	goto bW
bM:
	C = o & 4088
	goto q
bN:
	id = *(*int32)(unsafe.Add(a, uint32(d+o&1023<<1+896)))
	N = id
	goto ak
bO:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ie - 1
	N = 2
	goto ak
bP:
	if az != 0 {
		goto bX
	}
	if 0 <= ay {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	aB = -1
	bu = L
	goto C
aj:
	aA = 1
	cA = K + 2
	if base.B2i32(ay <= cA)&base.B2i32(0 <= ay) != 0 {
		p = aA
		goto e
	}
	eZ = az - 226
	if eZ != 0 {
		goto bZ
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l5+L))))
	if ig != 128 {
		p = aA
		goto e
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(l5+cA))))
	if -65 < e0 {
		p = aA
		goto e
	}
	e1 = e0&255 | 256
b0:
	aB = e1
	bu = K + 3
	goto C
b1:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l5+L))))
	if ih != 191 {
		p = aA
		goto e
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cA))))
	if ii&254 != 190 {
		p = aA
		goto e
	}
	e1 = -1
	goto b0
bZ:
	if eZ == 13 {
		goto b1
	}
	p = aA
	goto e
bX:
	aB = az
	bu = L
	goto C
bY:
	aB = az
	bu = L
	goto C
bR:
	f = -2
	goto a
bS:
	e9 = N
	goto bT
Q:
	goto a5
a3:
	cG = 0
	if base.B2i32(i == 2) == cG {
		bP = cG
		bQ = cG
		goto N
	}
	goto Q
a4:
	if uint32(fb) < uint32(fc) {
		goto b2
	}
	fd = 1
b3:
	f = fd
	goto a
b2:
	fd = -1
	goto b3
L:
	if l2&1024 == 0 {
		goto M
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	b9 = b8
	ca = b8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 != 0 {
		k = b9
		goto r
	}
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA == iG {
		goto b5
	}
	c9 = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bA))))
	if 0 <= base.I32_extend8_s(aM) {
		goto b6
	}
	if uint32(aM) <= 197 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA + 3
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c9+1))))
	if aM != 226 {
		goto b8
	}
	da = d + fW<<1 + 512
an:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if 3071 < uint32(db) {
		W = db
		goto b9
	}
	aN = db
ca:
	dc = c + 4
	dd = c + 12
	if uint32(aN-3072) < 4294965248 {
		u = aN
		goto f
	}
	if 2048 <= uint32(aN) {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(dd)))
	fX = 0
	if aM|base.B2i32(fX <= aO) == fX {
		goto cc
	}
	cb = aN&1023 + 448
	U = *(*int32)(unsafe.Add(a, uint32(dc)))
	if U == aO {
		dg = cb
		goto ao
	}
	V = U + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+U))))
	fY = base.I32_extend8_s(aP)
	if 0 <= fY {
		goto cd
	}
	if base.B2i32(V == aO)|base.B2i32(uint32((fY+58)&255) < 252) != 0 {
		goto ap
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(l3+V))))
	if -65 < fZ {
		goto ap
	}
	aR = fZ&255 + aP<<6 - 12416
	bB = U + 2
D:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(d+cb<<1))))
	f3 = cb
	f4 = iN
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(uint32(f4)>>9) + f3
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+df<<1))))
	f6 = f5 & 511
	if f6 < aR {
		f3 = df
		f4 = f5
		goto ce
	}
	if aR != f6 {
		dg = cb
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = bB
	dg = df
ao:
	dh = 1
	di = d + dg<<(uint(dh)%32)
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	f7 = int32(uint32(iO) >> 9)
	if f7 == dh {
		u = dh
		goto f
	}
	f8 = 2
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(di+f8))))
	if f7 == f8 {
		u = f9
		goto f
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(di+4))))
	u = iP<<16 | f9
f:
	E = u
aq:
	if 65535 < uint32(E) {
		goto cf
	}
	W = E
b9:
	if 4096 <= uint32(W) {
		goto cg
	}
	if uint32(W) <= uint32(e) {
		goto ch
	}
	k = 8
r:
	if ca != 0 {
		D = ca
		goto s
	}
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC == iQ {
		goto cj
	}
	dj = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bC+l5))))
	if 0 <= base.I32_extend8_s(aT) {
		goto ck
	}
	if uint32(aT) <= 197 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 3
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dj+1))))
	if aT != 226 {
		goto cm
	}
	dk = d + gd<<1 + 512
ar:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if 3071 < uint32(dl) {
		Z = dl
		goto cn
	}
	aU = dl
co:
	dm = c + 8
	if uint32(aU-3072) < 4294965248 {
		v = aU
		goto g
	}
	if 2048 <= uint32(aU) {
		goto cp
	}
	aV = *(*int32)(unsafe.Add(a, uint32(dm)))
	ge = 0
	if aT|base.B2i32(ge <= aV) == ge {
		goto cq
	}
	cc = aU&1023 + 448
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X == aV {
		dp = cc
		goto as
	}
	Y = X + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l5+X))))
	gf = base.I32_extend8_s(aW)
	if 0 <= gf {
		goto cr
	}
	if base.B2i32(Y == aV)|base.B2i32(uint32((gf+58)&255) < 252) != 0 {
		goto at
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(l5+Y))))
	if -65 < gg {
		goto at
	}
	aY = gg&255 + aW<<6 - 12416
	bD = X + 2
E:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(d+cc<<1))))
	gk = cc
	gl = iX
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(uint32(gl)>>9) + gk
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(d+do<<1))))
	gn = gm & 511
	if gn < aY {
		gk = do
		gl = gm
		goto cs
	}
	if aY != gn {
		dp = cc
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	dp = do
as:
	dq = 1
	dr = d + dp<<(uint(dq)%32)
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	gp = int32(uint32(iY) >> 9)
	if gp == dq {
		v = dq
		goto g
	}
	gq = 2
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(dr+gq))))
	if gp == gq {
		v = gr
		goto g
	}
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(dr+4))))
	v = iZ<<16 | gr
g:
	F = v
au:
	if 65535 < uint32(F) {
		goto ct
	}
	Z = F
cn:
	if 4096 <= uint32(Z) {
		goto cu
	}
	if uint32(Z) <= uint32(e) {
		goto cv
	}
	D = 8
s:
	if k == D {
		goto cw
	}
	gv = 65535
	dt = k & gv
	du = D & gv
	if dt != du {
		goto cx
	}
	if k == 2 {
		goto M
	}
	gy = 16
	b9 = int32(uint32(k) >> (uint(gy) % 32))
	ca = int32(uint32(D) >> (uint(gy) % 32))
	goto am
cy:
	if uint32(fS) < uint32(fT) {
		goto cz
	}
	fV = 1
cA:
	f = fV
	goto a
a6:
	g = 2
	goto l
U:
	cK = fg & 992
	if uint32(cK) < 384 {
		goto cB
	}
	fh = cK<<16 + 2097344
cC:
	g = fh
	goto l
a9:
	if ff == 190 {
		O = 3
		goto ba
	}
	fg = 64680
	goto U
a7:
	cI = d + aC<<1
	goto T
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw + 2
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cH))))
	cI = d + aC<<7 + in<<1 - 24832
	goto T
cB:
	fh = cK + 32
	goto cC
bb:
	io = *(*int32)(unsafe.Add(a, uint32(d+O&1023<<1+896)))
	r = io
	goto X
bc:
	ip = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ip - 1
	r = 2
	goto X
bd:
	if aE != 0 {
		goto cD
	}
	if 0 <= aD {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = P
	aG = -1
	bx = Q
	goto z
W:
	aF = 1
	cN = P + 2
	if base.B2i32(aD <= cN)&base.B2i32(0 <= aD) != 0 {
		q = aF
		goto b
	}
	fm = aE - 226
	if fm != 0 {
		goto cF
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Q))))
	if iq != 128 {
		q = aF
		goto b
	}
	fn = int32(*(*int8)(unsafe.Add(a, uint32(l3+cN))))
	if -65 < fn {
		q = aF
		goto b
	}
	fo = fn&255 | 256
cG:
	aG = fo
	bx = P + 3
	goto z
cH:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Q))))
	if ir != 191 {
		q = aF
		goto b
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cN))))
	if is&254 != 190 {
		q = aF
		goto b
	}
	fo = -1
	goto cG
cF:
	if fm == 13 {
		goto cH
	}
	q = aF
	goto b
cD:
	aG = aE
	bx = Q
	goto z
cE:
	aG = aE
	bx = Q
	goto z
bf:
	if 4096 <= uint32(r) {
		goto cI
	}
	if uint32(e) < uint32(r) {
		g = fi
		goto l
	}
	if uint32(r) <= 3071 {
		goto cJ
	}
	cT = 0
cK:
	if cT == 0 {
		goto S
	}
	g = cT
	goto l
cI:
	cS = r & 992
	if uint32(cS) < 384 {
		goto cL
	}
	fw = cS<<16 + 2097344
cM:
	g = fw
	goto l
cL:
	fw = cS + 32
	goto cM
cJ:
	cT = r
	goto cK
bg:
	if uint32(e) < uint32(fx) {
		goto cN
	}
	cU = 0
cO:
	if cU == 0 {
		goto S
	}
	g = cU
	goto l
cN:
	cU = 12583104
	goto cO
bh:
	j = 2
	goto m
aa:
	cY = fz & 992
	if uint32(cY) < 384 {
		goto cP
	}
	fA = cY<<16 + 2097344
cQ:
	j = fA
	goto m
bk:
	if fy == 190 {
		R = 3
		goto bl
	}
	fz = 64680
	goto aa
bi:
	cW = d + aH<<1
	goto Z
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 2
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cV))))
	cW = d + aH<<7 + ix<<1 - 24832
	goto Z
cP:
	fA = cY + 32
	goto cQ
bm:
	iy = *(*int32)(unsafe.Add(a, uint32(d+R&1023<<1+896)))
	t = iy
	goto ad
bn:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iz - 1
	t = 2
	goto ad
bo:
	if aJ != 0 {
		goto cR
	}
	if 0 <= aI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = S
	aL = -1
	bz = T
	goto A
ac:
	aK = 1
	c0 = S + 2
	if base.B2i32(aI <= c0)&base.B2i32(0 <= aI) != 0 {
		s = aK
		goto c
	}
	fF = aJ - 226
	if fF != 0 {
		goto cT
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l5+T))))
	if iA != 128 {
		s = aK
		goto c
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(l5+c0))))
	if -65 < fG {
		s = aK
		goto c
	}
	fH = fG&255 | 256
cU:
	aL = fH
	bz = S + 3
	goto A
cV:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l5+T))))
	if iB != 191 {
		s = aK
		goto c
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c0))))
	if iC&254 != 190 {
		s = aK
		goto c
	}
	fH = -1
	goto cU
cT:
	if fF == 13 {
		goto cV
	}
	s = aK
	goto c
cR:
	aL = aJ
	bz = T
	goto A
cS:
	aL = aJ
	bz = T
	goto A
bq:
	if 4096 <= uint32(t) {
		goto cW
	}
	if uint32(e) < uint32(t) {
		j = fB
		goto m
	}
	if uint32(t) <= 3071 {
		goto cX
	}
	c6 = 0
cY:
	if c6 == 0 {
		goto Y
	}
	j = c6
	goto m
cW:
	c5 = t & 992
	if uint32(c5) < 384 {
		goto cZ
	}
	fP = c5<<16 + 2097344
c0:
	j = fP
	goto m
cZ:
	fP = c5 + 32
	goto c0
cX:
	c6 = t
	goto cY
br:
	if uint32(e) < uint32(fQ) {
		goto c1
	}
	c7 = 0
c2:
	if c7 == 0 {
		goto Y
	}
	j = c7
	goto m
c1:
	c7 = 12583104
	goto c2
bs:
	c8 = 0
	if base.B2i32(g == 2) == c8 {
		b4 = c8
		b5 = c8
		goto R
	}
	goto L
bt:
	if l2&2048 == 0 {
		goto cy
	}
	f = -2
	goto a
cz:
	fV = -1
	goto cA
M:
	if uint32(eh) < 8192 {
		goto c3
	}
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	a0 = l2 & 1536
	i0 = base.B2i32(a0 == 512)
	if a0 == 512 {
		goto c4
	}
	dv = 32
c5:
	if a0 == 512 {
		goto c6
	}
	dw = 458759
c7:
	if a0 == 512 {
		goto c8
	}
	dx = 2097184
c9:
	gA = 0
	cd = gA
	ce = gA
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd != 0 {
		h = cd
		goto n
	}
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE == i1 {
		goto db
	}
	dy = bE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dy
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bE))))
	if 0 <= base.I32_extend8_s(a1) {
		goto dc
	}
	if uint32(a1) <= 197 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE + 3
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dy+1))))
	if a1 != 226 {
		goto de
	}
	dz = d + gB<<1 + 512
aw:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if 3071 < uint32(dA) {
		ad = dA
		goto df
	}
	a2 = dA
dg:
	dB = c + 4
	dC = c + 12
	if uint32(a2-3072) < 4294965248 {
		w = a2
		goto h
	}
	if 2048 <= uint32(a2) {
		goto dh
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(dC)))
	gC = 0
	if a1|base.B2i32(gC <= a3) == gC {
		goto di
	}
	cf = a2&1023 + 448
	aa = *(*int32)(unsafe.Add(a, uint32(dB)))
	if aa == a3 {
		dF = cf
		goto ax
	}
	ab = aa + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aa))))
	gD = base.I32_extend8_s(a4)
	if 0 <= gD {
		goto dj
	}
	if base.B2i32(ab == a3)|base.B2i32(uint32((gD+58)&255) < 252) != 0 {
		goto ay
	}
	gE = int32(*(*int8)(unsafe.Add(a, uint32(l3+ab))))
	if -65 < gE {
		goto ay
	}
	a6 = gE&255 + a4<<6 - 12416
	bF = aa + 2
F:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cf<<1))))
	gI = cf
	gJ = i8
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(uint32(gJ)>>9) + gI
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(d+dE<<1))))
	gL = gK & 511
	if gL < a6 {
		gI = dE
		gJ = gK
		goto dk
	}
	if a6 != gL {
		dF = cf
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = bF
	dF = dE
ax:
	dG = 1
	dH = d + dF<<(uint(dG)%32)
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	gM = int32(uint32(i9) >> 9)
	if gM == dG {
		w = dG
		goto h
	}
	gN = 2
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(dH+gN))))
	if gM == gN {
		w = gO
		goto h
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(dH+4))))
	w = ja<<16 | gO
h:
	ac = w
az:
	if 65535 < uint32(ac) {
		goto dl
	}
	ad = ac
df:
	if 4096 <= uint32(ad) {
		cg = ad
		goto aA
	}
	if uint32(ad) <= uint32(e) {
		goto dm
	}
	h = ad&7 | dv
n:
	if ce != 0 {
		y = ce
		goto o
	}
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG == jb {
		goto do
	}
	dJ = bG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+l5))))
	if 0 <= base.I32_extend8_s(a7) {
		goto dp
	}
	if uint32(a7) <= 197 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 3
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dJ+1))))
	if a7 != 226 {
		goto dr
	}
	dK = d + gU<<1 + 512
aB:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if 3071 < uint32(dL) {
		ah = dL
		goto ds
	}
	a8 = dL
dt:
	dM = c + 8
	if uint32(a8-3072) < 4294965248 {
		x = a8
		goto i
	}
	if 2048 <= uint32(a8) {
		goto du
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	gV = 0
	if a7|base.B2i32(gV <= a9) == gV {
		goto dv
	}
	ch = a8&1023 + 448
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == a9 {
		dP = ch
		goto aC
	}
	af = ae + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ae))))
	gW = base.I32_extend8_s(ba)
	if 0 <= gW {
		goto dw
	}
	if base.B2i32(af == a9)|base.B2i32(uint32((gW+58)&255) < 252) != 0 {
		goto aD
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(l5+af))))
	if -65 < gX {
		goto aD
	}
	bc = gX&255 + ba<<6 - 12416
	bH = ae + 2
G:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(d+ch<<1))))
	g1 = ch
	g2 = ji
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(uint32(g2)>>9) + g1
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dO<<1))))
	g4 = g3 & 511
	if g4 < bc {
		g1 = dO
		g2 = g3
		goto dx
	}
	if bc != g4 {
		dP = ch
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	dP = dO
aC:
	dQ = 1
	dR = d + dP<<(uint(dQ)%32)
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	g5 = int32(uint32(jj) >> 9)
	if g5 == dQ {
		x = dQ
		goto i
	}
	g6 = 2
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(dR+g6))))
	if g5 == g6 {
		x = g7
		goto i
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(dR+4))))
	x = jk<<16 | g7
i:
	ag = x
aE:
	if 65535 < uint32(ag) {
		goto dy
	}
	ah = ag
ds:
	if 4096 <= uint32(ah) {
		ci = ah
		goto aF
	}
	if uint32(ah) <= uint32(e) {
		goto dz
	}
	y = ah&7 | dv
o:
	if h == y {
		goto dA
	}
	hd = 65535
	bI = h & hd
	bJ = y & hd
	if bI != bJ {
		goto dB
	}
	if h == 2 {
		goto aG
	}
	hj = 16
	cd = int32(uint32(h) >> (uint(hj) % 32))
	ce = int32(uint32(y) >> (uint(hj) % 32))
	goto av
dC:
	k = aS
	goto r
b5:
	k = 2
	goto r
t:
	if aS == 0 {
		goto b4
	}
	goto dC
ch:
	if uint32(W) <= 3071 {
		goto dD
	}
	gc = 0
dE:
	aS = gc
	goto t
cf:
	gb = E & 65535
	if 4096 <= uint32(gb) {
		goto dF
	}
	if uint32(gb) <= uint32(e) {
		aS = 0
		goto t
	}
	k = 524296
	goto r
b8:
	if fW == 190 {
		aN = 3
		goto ca
	}
	k = 8
	goto r
b6:
	da = d + aM<<1
	goto an
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA + 2
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c9))))
	da = d + aM<<7 + iH<<1 - 24832
	goto an
cb:
	iI = *(*int32)(unsafe.Add(a, uint32(d+aN&1023<<1+896)))
	E = iI
	goto aq
cc:
	iJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = iJ - 1
	E = 2
	goto aq
cd:
	if aP != 0 {
		goto dG
	}
	if 0 <= aO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = U
	aR = -1
	bB = V
	goto D
ap:
	aQ = 1
	de = U + 2
	if base.B2i32(aO <= de)&base.B2i32(0 <= aO) != 0 {
		u = aQ
		goto f
	}
	f0 = aP - 226
	if f0 != 0 {
		goto dI
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if iK != 128 {
		u = aQ
		goto f
	}
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(l3+de))))
	if -65 < f1 {
		u = aQ
		goto f
	}
	f2 = f1&255 | 256
dJ:
	aR = f2
	bB = U + 3
	goto D
dK:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if iL != 191 {
		u = aQ
		goto f
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+de))))
	if iM&254 != 190 {
		u = aQ
		goto f
	}
	f2 = -1
	goto dJ
dI:
	if f0 == 13 {
		goto dK
	}
	u = aQ
	goto f
dG:
	aR = aP
	bB = V
	goto D
dH:
	aR = aP
	bB = V
	goto D
cg:
	ga = W & 24
	if base.B2i32(bv == 0)|base.B2i32(uint32(W&896) < 384) != 0 {
		aS = ga
		goto t
	}
	k = ga | 524288
	goto r
dF:
	if bv|base.B2i32(67108863 < uint32(E)) == 0 {
		aS = E & 24
		goto t
	}
	aS = E & 1572888
	goto t
dD:
	gc = W
	goto dE
dL:
	D = aZ
	goto s
cj:
	D = 2
	goto s
u:
	if aZ == 0 {
		goto ci
	}
	goto dL
cv:
	if uint32(Z) <= 3071 {
		goto dM
	}
	gu = 0
dN:
	aZ = gu
	goto u
ct:
	gt = F & 65535
	if 4096 <= uint32(gt) {
		goto dO
	}
	if uint32(gt) <= uint32(e) {
		aZ = 0
		goto u
	}
	D = 524296
	goto s
cm:
	if gd == 190 {
		aU = 3
		goto co
	}
	D = 8
	goto s
ck:
	dk = d + aT<<1
	goto ar
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 2
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dj))))
	dk = d + aT<<7 + iR<<1 - 24832
	goto ar
cp:
	iS = *(*int32)(unsafe.Add(a, uint32(d+aU&1023<<1+896)))
	F = iS
	goto au
cq:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = iT - 1
	F = 2
	goto au
cr:
	if aW != 0 {
		goto dP
	}
	if 0 <= aV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = X
	aY = -1
	bD = Y
	goto E
at:
	aX = 1
	dn = X + 2
	if base.B2i32(aV <= dn)&base.B2i32(0 <= aV) != 0 {
		v = aX
		goto g
	}
	gh = aW - 226
	if gh != 0 {
		goto dR
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if iU != 128 {
		v = aX
		goto g
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(l5+dn))))
	if -65 < gi {
		v = aX
		goto g
	}
	gj = gi&255 | 256
dS:
	aY = gj
	bD = X + 3
	goto E
dT:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if iV != 191 {
		v = aX
		goto g
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dn))))
	if iW&254 != 190 {
		v = aX
		goto g
	}
	gj = -1
	goto dS
dR:
	if gh == 13 {
		goto dT
	}
	v = aX
	goto g
dP:
	aY = aW
	bD = Y
	goto E
dQ:
	aY = aW
	bD = Y
	goto E
cu:
	gs = Z & 24
	if base.B2i32(bv == 0)|base.B2i32(uint32(Z&896) < 384) != 0 {
		aZ = gs
		goto u
	}
	D = gs | 524288
	goto s
dO:
	if bv|base.B2i32(67108863 < uint32(F)) == 0 {
		aZ = F & 24
		goto u
	}
	aZ = F & 1572888
	goto u
dM:
	gu = Z
	goto dN
cw:
	ds = 0
	if base.B2i32(k == 2) == ds {
		b9 = ds
		ca = ds
		goto am
	}
	goto M
cx:
	if l2&256 == 0 {
		goto dU
	}
	if uint32(dt) < uint32(du) {
		goto dV
	}
	gx = -1
dW:
	f = gx
	goto a
dU:
	if uint32(dt) < uint32(du) {
		goto dX
	}
	gw = 1
dY:
	f = gw
	goto a
dX:
	gw = -1
	goto dY
dV:
	gx = 1
	goto dW
c3:
	f = 0
	goto a
c4:
	dv = 40
	goto c5
c6:
	dw = 2031647
	goto c7
c8:
	dx = 2621480
	goto c9
dZ:
	if uint32(eh) < 12288 {
		goto d0
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	ck = cj
	cl = cj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		A = cl
		goto v
	}
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK == jl {
		goto d2
	}
	dU = bK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dU
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bK+l3))))
	if 0 <= base.I32_extend8_s(bd) {
		goto d3
	}
	if uint32(bd) <= 197 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK + 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dU+1))))
	if bd != 226 {
		goto d5
	}
	dV = d + hk<<1 + 512
aI:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	if 3071 < uint32(dW) {
		ak = dW
		goto d6
	}
	be = dW
d7:
	dX = c + 4
	dY = c + 12
	if uint32(be-3072) < 4294965248 {
		z = be
		goto j
	}
	if 2048 <= uint32(be) {
		goto d8
	}
	bf = *(*int32)(unsafe.Add(a, uint32(dY)))
	hl = 0
	if bd|base.B2i32(hl <= bf) == hl {
		goto d9
	}
	cm = be&1023 + 448
	ai = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ai == bf {
		d1 = cm
		goto aJ
	}
	aj = ai + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ai))))
	hm = base.I32_extend8_s(bg)
	if 0 <= hm {
		goto ea
	}
	if base.B2i32(aj == bf)|base.B2i32(uint32((hm+58)&255) < 252) != 0 {
		goto aK
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(l3+aj))))
	if -65 < hn {
		goto aK
	}
	bi = hn&255 + bg<<6 - 12416
	bL = ai + 2
H:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(d+cm<<1))))
	hr = cm
	hs = js
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(uint32(hs)>>9) + hr
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(d+d0<<1))))
	hu = ht & 511
	if hu < bi {
		hr = d0
		hs = ht
		goto eb
	}
	if bi != hu {
		d1 = cm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = bL
	d1 = d0
aJ:
	d2 = 1
	d3 = d + d1<<(uint(d2)%32)
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	hv = int32(uint32(jt) >> 9)
	if hv == d2 {
		z = d2
		goto j
	}
	hw = 2
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(d3+hw))))
	if hv == hw {
		z = hx
		goto j
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(d3+4))))
	z = ju<<16 | hx
j:
	bj = z
aL:
	if 65535 < uint32(bj) {
		goto ec
	}
	ak = bj
d6:
	if 4096 <= uint32(ak) {
		hy = ak
		goto aM
	}
	if uint32(ak) <= uint32(e) {
		goto ed
	}
	A = 64512
v:
	if ck != 0 {
		G = ck
		goto w
	}
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM == jv {
		goto ef
	}
	d5 = bM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bM+l5))))
	if 0 <= base.I32_extend8_s(bk) {
		goto eg
	}
	if uint32(bk) <= 197 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 3
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d5+l5+1))))
	if bk != 226 {
		goto ei
	}
	d6 = d + hB<<1 + 512
aN:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if 3071 < uint32(d7) {
		an = d7
		goto ej
	}
	bl = d7
ek:
	d8 = c + 8
	if uint32(bl-3072) < 4294965248 {
		B = bl
		goto k
	}
	if 2048 <= uint32(bl) {
		goto el
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	hC = 0
	if bk|base.B2i32(hC <= bm) == hC {
		goto em
	}
	cn = bl&1023 + 448
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == bm {
		eb = cn
		goto aO
	}
	am = al + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l5+al))))
	hD = base.I32_extend8_s(bn)
	if 0 <= hD {
		goto en
	}
	if base.B2i32(am == bm)|base.B2i32(uint32((hD+58)&255) < 252) != 0 {
		goto aP
	}
	hE = int32(*(*int8)(unsafe.Add(a, uint32(l5+am))))
	if -65 < hE {
		goto aP
	}
	bp = hE&255 + bn<<6 - 12416
	bN = al + 2
I:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(d+cn<<1))))
	hI = cn
	hJ = jC
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(uint32(hJ)>>9) + hI
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(d+ea<<1))))
	hL = hK & 511
	if hL < bp {
		hI = ea
		hJ = hK
		goto eo
	}
	if bp != hL {
		eb = cn
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	eb = ea
aO:
	ec = 1
	ed = d + eb<<(uint(ec)%32)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	hM = int32(uint32(jD) >> 9)
	if hM == ec {
		B = ec
		goto k
	}
	hN = 2
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(ed+hN))))
	if hM == hN {
		B = hO
		goto k
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(ed+4))))
	B = jE<<16 | hO
k:
	bq = B
aQ:
	if 65535 < uint32(bq) {
		goto ep
	}
	an = bq
ej:
	if 4096 <= uint32(an) {
		hP = an
		goto aR
	}
	if uint32(an) <= uint32(e) {
		goto eq
	}
	G = 64512
w:
	if G == A {
		goto er
	}
	hS = 65535
	hT = A & hS
	hU = G & hS
	if hT != hU {
		goto es
	}
	if A == 2 {
		goto aS
	}
	hW = 16
	ck = int32(uint32(G) >> (uint(hW) % 32))
	cl = int32(uint32(A) >> (uint(hW) % 32))
	goto aH
et:
	h = dI
	goto n
db:
	h = 2
	goto n
aT:
	if dI == 0 {
		goto da
	}
	goto et
dm:
	if uint32(ad) <= 3071 {
		goto eu
	}
	gT = 0
ev:
	dI = gT
	goto aT
dl:
	gS = ac & 65535
	if 4096 <= uint32(gS) {
		goto ew
	}
	if uint32(gS) <= uint32(e) {
		dI = 0
		goto aT
	}
	h = ac&458759 | dx
	goto n
aA:
	gP = cg & 896
	if a0 == 512 {
		goto ex
	}
	if 383 < uint32(gP) {
		goto ey
	}
	gR = 32
ez:
	h = cg&7 | gR
	goto n
de:
	if gB == 190 {
		a2 = 3
		goto dg
	}
	cg = 64680
	goto aA
dc:
	dz = d + a1<<1
	goto aw
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE + 2
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dy))))
	dz = d + a1<<7 + i2<<1 - 24832
	goto aw
dh:
	i3 = *(*int32)(unsafe.Add(a, uint32(d+a2&1023<<1+896)))
	ac = i3
	goto az
di:
	i4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = i4 - 1
	ac = 2
	goto az
dj:
	if a4 != 0 {
		goto eA
	}
	if 0 <= a3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = aa
	a6 = -1
	bF = ab
	goto F
ay:
	a5 = 1
	dD = aa + 2
	if base.B2i32(a3 <= dD)&base.B2i32(0 <= a3) != 0 {
		w = a5
		goto h
	}
	gF = a4 - 226
	if gF != 0 {
		goto eC
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if i5 != 128 {
		w = a5
		goto h
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(l3+dD))))
	if -65 < gG {
		w = a5
		goto h
	}
	gH = gG&255 | 256
eD:
	a6 = gH
	bF = aa + 3
	goto F
eE:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if i6 != 191 {
		w = a5
		goto h
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dD))))
	if i7&254 != 190 {
		w = a5
		goto h
	}
	gH = -1
	goto eD
eC:
	if gF == 13 {
		goto eE
	}
	w = a5
	goto h
eA:
	a6 = a4
	bF = ab
	goto F
eB:
	a6 = a4
	bF = ab
	goto F
ex:
	if 383 < uint32(gP) {
		goto eF
	}
	gQ = 32
eG:
	h = cg&31 | gQ
	goto n
eF:
	gQ = 2621472
	goto eG
ey:
	gR = 2097184
	goto ez
ew:
	h = ac&dw | 2097184
	goto n
eu:
	gT = ad
	goto ev
eH:
	y = dS
	goto o
do:
	y = 2
	goto o
aU:
	if dS == 0 {
		goto dn
	}
	goto eH
dz:
	if uint32(ah) <= 3071 {
		goto eI
	}
	hc = 0
eJ:
	dS = hc
	goto aU
dy:
	hb = ag & 65535
	if 4096 <= uint32(hb) {
		goto eK
	}
	if uint32(hb) <= uint32(e) {
		dS = 0
		goto aU
	}
	y = ag&458759 | dx
	goto o
aF:
	g8 = ci & 896
	if a0 == 512 {
		goto eL
	}
	if 383 < uint32(g8) {
		goto eM
	}
	ha = 32
eN:
	y = ci&7 | ha
	goto o
dr:
	if gU == 190 {
		a8 = 3
		goto dt
	}
	ci = 64680
	goto aF
dp:
	dK = d + a7<<1
	goto aB
dq:
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 2
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dJ))))
	dK = d + a7<<7 + jc<<1 - 24832
	goto aB
du:
	jd = *(*int32)(unsafe.Add(a, uint32(d+a8&1023<<1+896)))
	ag = jd
	goto aE
dv:
	je = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = je - 1
	ag = 2
	goto aE
dw:
	if ba != 0 {
		goto eO
	}
	if 0 <= a9 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ae
	bc = -1
	bH = af
	goto G
aD:
	bb = 1
	dN = ae + 2
	if base.B2i32(a9 <= dN)&base.B2i32(0 <= a9) != 0 {
		x = bb
		goto i
	}
	gY = ba - 226
	if gY != 0 {
		goto eQ
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jf != 128 {
		x = bb
		goto i
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(l5+dN))))
	if -65 < gZ {
		x = bb
		goto i
	}
	g0 = gZ&255 | 256
eR:
	bc = g0
	bH = ae + 3
	goto G
eS:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jg != 191 {
		x = bb
		goto i
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dN))))
	if jh&254 != 190 {
		x = bb
		goto i
	}
	g0 = -1
	goto eR
eQ:
	if gY == 13 {
		goto eS
	}
	x = bb
	goto i
eO:
	bc = ba
	bH = af
	goto G
eP:
	bc = ba
	bH = af
	goto G
eL:
	if 383 < uint32(g8) {
		goto eT
	}
	g9 = 32
eU:
	y = ci&31 | g9
	goto o
eT:
	g9 = 2621472
	goto eU
eM:
	ha = 2097184
	goto eN
eK:
	y = ag&dw | 2097184
	goto o
eI:
	hc = ah
	goto eJ
aG:
	goto dZ
dA:
	dT = 0
	if base.B2i32(h == 2) == dT {
		cd = dT
		ce = dT
		goto av
	}
	goto aG
dB:
	if l2&1792 == 768 {
		goto eV
	}
	hg = bJ
	hh = bI
eW:
	if uint32(hh) < uint32(hg) {
		goto eX
	}
	hi = 1
eY:
	f = hi
	goto a
eV:
	if 3 < uint32(bJ) {
		goto eZ
	}
	he = bJ
e0:
	if 3 < uint32(bI) {
		goto e1
	}
	hf = bI
e2:
	hg = he
	hh = hf
	goto eW
eZ:
	he = bJ ^ 24
	goto e0
e1:
	hf = bI ^ 24
	goto e2
eX:
	hi = -1
	goto eY
d0:
	f = 0
	goto a
aS:
	f = 0
	goto a
e3:
	A = d4
	goto v
d2:
	A = 2
	goto v
aV:
	if d4 == 0 {
		goto d1
	}
	goto e3
ed:
	if 3071 < uint32(ak) {
		goto e4
	}
	hA = ak
e5:
	d4 = hA
	goto aV
ec:
	if uint32(bj&65535) <= uint32(e) {
		d4 = bj & -458760
		goto aV
	}
	A = -67044352
	goto v
aM:
	if 383 < uint32(hy&896) {
		goto e6
	}
	hz = 64512
e7:
	A = hz
	goto v
d5:
	if hk == 190 {
		be = 3
		goto d7
	}
	hy = 64680
	goto aM
d3:
	dV = d + bd<<1
	goto aI
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK + 2
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dU))))
	dV = d + bd<<7 + jm<<1 - 24832
	goto aI
d8:
	jn = *(*int32)(unsafe.Add(a, uint32(d+be&1023<<1+896)))
	bj = jn
	goto aL
d9:
	jo = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = jo - 1
	bj = 2
	goto aL
ea:
	if bg != 0 {
		goto e8
	}
	if 0 <= bf {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ai
	bi = -1
	bL = aj
	goto H
aK:
	bh = 1
	dZ = ai + 2
	if base.B2i32(bf <= dZ)&base.B2i32(0 <= bf) != 0 {
		z = bh
		goto j
	}
	ho = bg - 226
	if ho != 0 {
		goto fa
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jp != 128 {
		z = bh
		goto j
	}
	hp = int32(*(*int8)(unsafe.Add(a, uint32(l3+dZ))))
	if -65 < hp {
		z = bh
		goto j
	}
	hq = hp&255 | 256
fb:
	bi = hq
	bL = ai + 3
	goto H
fc:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jq != 191 {
		z = bh
		goto j
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dZ))))
	if jr&254 != 190 {
		z = bh
		goto j
	}
	hq = -1
	goto fb
fa:
	if ho == 13 {
		goto fc
	}
	z = bh
	goto j
e8:
	bi = bg
	bL = aj
	goto H
e9:
	bi = bg
	bL = aj
	goto H
e6:
	hz = -67044352
	goto e7
e4:
	hA = ak & 4088
	goto e5
fd:
	G = ee
	goto w
ef:
	G = 2
	goto w
aW:
	if ee == 0 {
		goto ee
	}
	goto fd
eq:
	if 3071 < uint32(an) {
		goto fe
	}
	hR = an
ff:
	ee = hR
	goto aW
ep:
	if uint32(bq&65535) <= uint32(e) {
		ee = bq & -458760
		goto aW
	}
	G = -67044352
	goto w
aR:
	if 383 < uint32(hP&896) {
		goto fg
	}
	hQ = 64512
fh:
	G = hQ
	goto w
ei:
	if hB == 190 {
		bl = 3
		goto ek
	}
	hP = 64680
	goto aR
eg:
	d6 = d + bk<<1
	goto aN
eh:
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 2
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(d5+l5))))
	d6 = d + bk<<7 + jw<<1 - 24832
	goto aN
el:
	jx = *(*int32)(unsafe.Add(a, uint32(d+bl&1023<<1+896)))
	bq = jx
	goto aQ
em:
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = jy - 1
	bq = 2
	goto aQ
en:
	if bn != 0 {
		goto fi
	}
	if 0 <= bm {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = al
	bp = -1
	bN = am
	goto I
aP:
	bo = 1
	d9 = al + 2
	if base.B2i32(bm <= d9)&base.B2i32(0 <= bm) != 0 {
		B = bo
		goto k
	}
	hF = bn - 226
	if hF != 0 {
		goto fk
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l5+am))))
	if jz != 128 {
		B = bo
		goto k
	}
	hG = int32(*(*int8)(unsafe.Add(a, uint32(l5+d9))))
	if -65 < hG {
		B = bo
		goto k
	}
	hH = hG&255 | 256
fl:
	bp = hH
	bN = al + 3
	goto I
fm:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l5+am))))
	if jA != 191 {
		B = bo
		goto k
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l5+d9))))
	if jB&254 != 190 {
		B = bo
		goto k
	}
	hH = -1
	goto fl
fk:
	if hF == 13 {
		goto fm
	}
	B = bo
	goto k
fi:
	bp = bn
	bN = am
	goto I
fj:
	bp = bn
	bN = am
	goto I
fg:
	hQ = -67044352
	goto fh
fe:
	hR = an & 4088
	goto ff
er:
	co = 0
	if base.B2i32(A == 2) == co {
		ck = co
		cl = co
		goto aH
	}
	f = co
	goto a
es:
	if uint32(hT) < uint32(hU) {
		goto fn
	}
	hV = 1
fo:
	f = hV
	goto a
fn:
	hV = -1
	goto fo
	goto aS
}
func Fn17167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, gD, h, gE, n, gF, a3, gG, cz, gH, f, gI, d, gJ, gK, t int32
	var ao, cA, gL, gM, gN, gO, ap, gP, gQ, u, aq, cB, gR, gS, gT, gU int32
	var v, ar, cC, gV, gW, gX, gY, cD, as, gZ, g0, w, at, cE, g1, g2 int32
	var g3, g4, g5, cF, g6, cG, au, a4, g7, av, g8, cH, g9, cI, ha, hb int32
	var hc, hd, he, a5, hf, hg, hh, cJ, cK, hi, hj, hk, hl, hm, hn, x int32
	var aw, cL, ho, hp, hq, hr, hs, ax, cM, ht, K, ay, hu, cN, cO, cP int32
	var cQ, az, aA, cR, aB, hv, cS, aC, hw, cT, a6, cU, a7, hx, hy, y int32
	var aD, cV, hz, hA, hB, hC, L, hD, hE, z, aE, cW, hF, hG, hH, hI int32
	var hJ, a8, hK, cX, cY, hL, cZ, hM, hN, hO, hP, hQ, hR, hS, c0, hT int32
	var c1, hU, c2, c3, hV, hW, hX, c4, hY, hZ, c5, c6, h0, c7, c8, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, c9, ia, ib, ic, id, ie, ig, ih int32
	var da, db, ii, dc, ij, ik, il, im, in, io, dd, c, ip, l, iq, k int32
	var ir, de, is, df, dg, it, a9, iu, dh, e, di, iv, g, ba, iw, dj int32
	var aF, N, dk, ix, bb, aG, bc, dl, dm, dn, O, iy, do, iz, bd, be int32
	var dp, dq, bf, dr, bg, ds, dt, du, dv, dw, P, bh, iA, dx, aH, Q int32
	var dy, iB, bi, aI, bj, dz, dA, dB, R, iC, dC, iD, bk, bl, dD, dE int32
	var bm, dF, bn, dG, dH, dI, dJ, dK, S, bo, iE, dL, aJ, T, dM, iF int32
	var bp, aK, bq, dN, dO, dP, U, iG, dQ, iH, br, bs, dR, dS, bt, dT int32
	var bu, dU, dV, dW, dX, dY, V, bv, iI, dZ, aL, W, d0, iJ, bw, aM int32
	var bx, d1, d2, d3, X, iK, d4, iL, by, bz, d5, d6, bA, d7, bB, d8 int32
	var d9, ea, eb, ec, Y, bC, iM, ed, aN, Z, ee, iN, bD, aO, bE, ef int32
	var eg, eh, aa, iO, ei, iP, bF, bG, ej, ek, bH, el, bI, em, en, eo int32
	var ep, eq, ab, bJ, iQ, er, aP, ac, es, iR, bK, aQ, bL, et, eu, ev int32
	var ad, iS, ew, iT, bM, bN, ex, ey, bO, ez, bP, eA, eB, eC, eD, eE int32
	var ae, bQ, iU, eF, aR, af, eG, iV, bR, aS, bS, eH, eI, eJ, ag, iW int32
	var eK, iX, bT, bU, eL, eM, bV, eN, bW, eO, eP, eQ, eR, eS, ah, eT int32
	var iY, eU, eV, iZ, i0, i1, eW, i2, eX, eY, i3, i4, i5, eZ, i6, e0 int32
	var e1, i7, i8, i9, e2, ja, e3, e4, jb, jc, jd, e5, je, e6, e7, jf int32
	var jg, jh, e8, ji, e9, fa, jj, jk, jl, fb, jm, fc, fd, jn, jo, jp int32
	var fe, jq, ff, fg, jr, js, jt, fh, ju, fi, fj, jv, jw, jx, fk, i int32
	var jy, fl, fm, fn, jz, fo, jA, fp, fq, jB, jC, jD, fr, jE, jF, fs int32
	var jG, bX, ft, p, jH, jI, jJ, aT, fu, A, jK, bY, bZ, fv, q, jL int32
	var jM, jN, jO, jP, jQ, jR, fw, jS, jT, o, jU, jV, jW, aU, jX, jY int32
	var jZ, j0, fx, j1, j2, j3, B, aV, j4, j5, j6, j7, fy, j8, j9, fz int32
	var ka, kb, kc, kd, b0, ke, kf, fA, b1, kg, D, b2, kh, fB, fC, ki int32
	var fD, kj, aW, kk, b3, fE, b4, kl, E, b5, km, fF, fG, kn, fH, ko int32
	var aX, kp, b6, kq, kr, ks, fI, b7, kt, F, b8, ku, fJ, fK, kv, fL int32
	var kw, ai, kx, fM, b9, ky, kz, kA, fN, ca, kB, kC, fO, fP, cb, kD int32
	var G, cc, kE, fQ, fR, kF, fS, kG, aY, kH, fT, cd, kI, kJ, kK, ce int32
	var fU, fV, cf, kL, kM, cg, ch, kN, kO, fW, fX, fY, r, aj, kP, kQ int32
	var kR, kS, fZ, kT, kU, kV, C, ak, kW, kX, kY, kZ, f0, k0, k1, k2 int32
	var k3, f1, j, k4, f2, ci, cj, k5, k6, ck, f3, cl, f4, al, cm, cn int32
	var co, k7, f5, aZ, a0, f6, k8, cp, a1, cq, f7, f8, f9, am, k9, ga int32
	var la, cr, cs, gb, gc, ct, gd, cu, ge, gf, gg, gh, gi, an, cv, gj int32
	var gk, cw, cx, lb, lc, ld, le, lf, lg, gl, lh, gm, gn, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, gp, ls, gq, gr, lt, lu, lv, lw, H int32
	var lx, cy, gs, s, ly, lz, lA, I, lB, gt, lC, lD, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, J int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ha, hV, hY, h1, h4, h6, h8, ie, ik, im, iu, k5, li, lt, lI, lK
	_ = lM
	a2 = 0
	gD = m.G0
	h = gD - 224
	m.G0 = h
	gE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 < gE {
		J = a2
		goto j
	}
	if 2 <= l1 {
		goto Z
	}
	m.StepsLeft = b - 1
	n = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if n == 0 {
		goto aa
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cz
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 43715968
	gH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gH <= cz {
		goto ab
	}
ac:
	lO = *(*int32)(unsafe.Add(a, uint32(n)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	m.StepsLeft = b - 1
	m.T0[lP].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	J = 0
j:
	m.G0 = h + 224
	m.StepsLeft = b
	return J
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	J = a2
	goto j
a:
	m.StepsLeft = b
	return 0
aa:
	a3 = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 < gG {
		J = a3
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	J = a3
	goto j
ab:
	f = h + 160
	gI = m.G0
	d = gI - 480
	m.G0 = d
	gJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+416)) = uint16(gJ)
	*(*int32)(unsafe.Add(a, uint32(d)+412)) = 11519572
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gK {
		goto ad
	}
	m.StepsLeft = b - 1
	ap = Fn15856(m, 0, 8493151, l2)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gQ {
		goto ae
	}
	switch l1 {
	case 0:
		cD = 8504959
		goto A
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	v = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	ar = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ar)
	if ar&2 != 0 {
		goto ag
	}
	gV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gW
	if ar < 0 {
		goto ah
	}
ai:
	gY = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gY)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
g:
	if ap == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn15818(m, ap)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	ie = Fn15607(m, d+412)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	m.G0 = d + 480
	ih = *(*int32)(unsafe.Add(a, uint32(h)+168))
	da = int32(*(*int16)(unsafe.Add(a, uint32(h)+164)))
	if da < 0 {
		goto aj
	}
	db = da >> 5
ak:
	if db == 0 {
		goto al
	}
am:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = gv
	io = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+76)) = uint16(io)
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dd
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 43716104
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = gv
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 11519572
	c = h + 60
	ip = m.G0
	l = ip - 16
	m.G0 = l
	iq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dd < iq {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + 160
	k = h + 72
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = int32(*(*int16)(unsafe.Add(a, uint32(de)+4)))
	if df < 0 {
		goto an
	}
	dg = df >> 5
ao:
	if dg <= ir {
		goto h
	}
	m.StepsLeft = b - 1
	Fn17165(m, c, l2)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iu = base.B2i32(0 < a9)
	if 0 < a9 {
		goto h
	}
	if 0 < a9 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	switch dh {
	case 0, 3:
		fl = dh
		goto ap
	default:
	}
	e = h + 72
	di = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iv = m.G0
	g = iv - 112
	m.G0 = g
	if di != 10 {
		i = di
		goto c
	}
	ba = 0
	iw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dj < ba {
		goto aq
	}
	aF = dj >> 5
ar:
	N = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dk&N != 0 {
		P = 255
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = base.I32_extend16_s(dk)
	if bb < 0 {
		goto as
	}
	aG = bb >> 5
at:
	if ba < aG {
		goto au
	}
	bc = aG
av:
	dl = aG - bc
	if aF < dl {
		goto aw
	}
	dm = dl
ax:
	dn = 0
	if dn <= aF {
		goto ay
	}
	O = dn
az:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	do = 43716112
	iz = base.B2i32(O < N)
	bd = base.B2i32(N < O) - iz
	if O < N {
		goto aA
	}
	be = N
aB:
	if be <= 0 {
		P = bd
		goto k
	}
	if bb&2 != 0 {
		goto aC
	}
	dp = iy
aD:
	dq = bc<<1 + dp
	if dq == do {
		P = bd
		goto k
	}
	bf = dq
	dr = be + 1
	bg = do
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if ds == dt {
		goto aF
	}
	P = int32(uint32(ds-dt)>>15) | 1
k:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 43716112
	if base.I32_extend8_s(P) == 0 {
		goto aG
	}
	bh = 0
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dx < bh {
		goto aH
	}
	aH = dx >> 5
aI:
	Q = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dy&Q != 0 {
		S = 255
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = base.I32_extend16_s(dy)
	if bi < 0 {
		goto aJ
	}
	aI = bi >> 5
aK:
	if bh < aI {
		goto aL
	}
	bj = aI
aM:
	dz = aI - bj
	if aH < dz {
		goto aN
	}
	dA = dz
aO:
	dB = 0
	if dB <= aH {
		goto aP
	}
	R = dB
aQ:
	iC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dC = 43716116
	iD = base.B2i32(R < Q)
	bk = base.B2i32(Q < R) - iD
	if R < Q {
		goto aR
	}
	bl = Q
aS:
	if bl <= 0 {
		S = bk
		goto l
	}
	if bi&2 != 0 {
		goto aT
	}
	dD = iC
aU:
	dE = bj<<1 + dD
	if dE == dC {
		S = bk
		goto l
	}
	bm = dE
	dF = bl + 1
	bn = dC
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if dG == dH {
		goto aW
	}
	S = int32(uint32(dG-dH)>>15) | 1
l:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 43716116
	if base.I32_extend8_s(S) == 0 {
		goto aX
	}
	bo = 0
	iE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dL < bo {
		goto aY
	}
	aJ = dL >> 5
aZ:
	T = 1
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dM&T != 0 {
		V = 255
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = base.I32_extend16_s(dM)
	if bp < 0 {
		goto a0
	}
	aK = bp >> 5
a1:
	if bo < aK {
		goto a2
	}
	bq = aK
a3:
	dN = aK - bq
	if aJ < dN {
		goto a4
	}
	dO = dN
a5:
	dP = 0
	if dP <= aJ {
		goto a6
	}
	U = dP
a7:
	iG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dQ = 43716120
	iH = base.B2i32(U < T)
	br = base.B2i32(T < U) - iH
	if U < T {
		goto a8
	}
	bs = T
a9:
	if bs <= 0 {
		V = br
		goto m
	}
	if bp&2 != 0 {
		goto ba
	}
	dR = iG
bb:
	dS = bq<<1 + dR
	if dS == dQ {
		V = br
		goto m
	}
	bt = dS
	dT = bs + 1
	bu = dQ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dU == dV {
		goto bd
	}
	V = int32(uint32(dU-dV)>>15) | 1
m:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 43716120
	if base.I32_extend8_s(V) == 0 {
		goto be
	}
	bv = 0
	iI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dZ < bv {
		goto bf
	}
	aL = dZ >> 5
bg:
	W = 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if d0&W != 0 {
		Y = 255
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = base.I32_extend16_s(d0)
	if bw < 0 {
		goto bh
	}
	aM = bw >> 5
bi:
	if bv < aM {
		goto bj
	}
	bx = aM
bk:
	d1 = aM - bx
	if aL < d1 {
		goto bl
	}
	d2 = d1
bm:
	d3 = 0
	if d3 <= aL {
		goto bn
	}
	X = d3
bo:
	iK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = 43716124
	iL = base.B2i32(X < W)
	by = base.B2i32(W < X) - iL
	if X < W {
		goto bp
	}
	bz = W
bq:
	if bz <= 0 {
		Y = by
		goto n
	}
	if bw&2 != 0 {
		goto br
	}
	d5 = iK
bs:
	d6 = bx<<1 + d5
	if d6 == d4 {
		Y = by
		goto n
	}
	bA = d6
	d7 = bz + 1
	bB = d4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if d8 == d9 {
		goto bu
	}
	Y = int32(uint32(d8-d9)>>15) | 1
n:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 43716124
	if base.I32_extend8_s(Y) == 0 {
		goto bv
	}
	bC = 0
	iM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ed = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ed < bC {
		goto bw
	}
	aN = ed >> 5
bx:
	Z = 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ee&Z != 0 {
		ab = 255
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = base.I32_extend16_s(ee)
	if bD < 0 {
		goto by
	}
	aO = bD >> 5
bz:
	if bC < aO {
		goto bA
	}
	bE = aO
bB:
	ef = aO - bE
	if aN < ef {
		goto bC
	}
	eg = ef
bD:
	eh = 0
	if eh <= aN {
		goto bE
	}
	aa = eh
bF:
	iO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ei = 43716128
	iP = base.B2i32(aa < Z)
	bF = base.B2i32(Z < aa) - iP
	if aa < Z {
		goto bG
	}
	bG = Z
bH:
	if bG <= 0 {
		ab = bF
		goto o
	}
	if bD&2 != 0 {
		goto bI
	}
	ej = iO
bJ:
	ek = bE<<1 + ej
	if ek == ei {
		ab = bF
		goto o
	}
	bH = ek
	el = bG + 1
	bI = ei
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if em == en {
		goto bL
	}
	ab = int32(uint32(em-en)>>15) | 1
o:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 43716128
	if base.I32_extend8_s(ab) == 0 {
		goto bM
	}
	bJ = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if er < bJ {
		goto bN
	}
	aP = er >> 5
bO:
	ac = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if es&ac != 0 {
		ae = 255
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = base.I32_extend16_s(es)
	if bK < 0 {
		goto bP
	}
	aQ = bK >> 5
bQ:
	if bJ < aQ {
		goto bR
	}
	bL = aQ
bS:
	et = aQ - bL
	if aP < et {
		goto bT
	}
	eu = et
bU:
	ev = 0
	if ev <= aP {
		goto bV
	}
	ad = ev
bW:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ew = 43716132
	iT = base.B2i32(ad < ac)
	bM = base.B2i32(ac < ad) - iT
	if ad < ac {
		goto bX
	}
	bN = ac
bY:
	if bN <= 0 {
		ae = bM
		goto p
	}
	if bK&2 != 0 {
		goto bZ
	}
	ex = iS
b0:
	ey = bL<<1 + ex
	if ey == ew {
		ae = bM
		goto p
	}
	bO = ey
	ez = bN + 1
	bP = ew
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if eA == eB {
		goto b2
	}
	ae = int32(uint32(eA-eB)>>15) | 1
p:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 43716132
	if base.I32_extend8_s(ae) == 0 {
		goto b3
	}
	bQ = 0
	iU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eF < bQ {
		goto b4
	}
	aR = eF >> 5
b5:
	af = 1
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eG&af != 0 {
		ah = 255
		goto q
	}
	iV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = base.I32_extend16_s(eG)
	if bR < 0 {
		goto b6
	}
	aS = bR >> 5
b7:
	if bQ < aS {
		goto b8
	}
	bS = aS
b9:
	eH = aS - bS
	if aR < eH {
		goto ca
	}
	eI = eH
cb:
	eJ = 0
	if eJ <= aR {
		goto cc
	}
	ag = eJ
cd:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eK = 43716136
	iX = base.B2i32(ag < af)
	bT = base.B2i32(af < ag) - iX
	if ag < af {
		goto ce
	}
	bU = af
cf:
	if bU <= 0 {
		ah = bT
		goto q
	}
	if bR&2 != 0 {
		goto cg
	}
	eL = iW
ch:
	eM = bS<<1 + eL
	if eM == eK {
		ah = bT
		goto q
	}
	bV = eM
	eN = bU + 1
	bW = eK
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if eO == eP {
		goto cj
	}
	ah = int32(uint32(eO-eP)>>15) | 1
q:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 43716136
	if base.I32_extend8_s(ah) == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = 43716140
	eT = 0
	iY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eU < eT {
		goto cl
	}
	eV = eU >> 5
cm:
	iZ = *(*int32)(unsafe.Add(a, uint32(g+108)))
	m.StepsLeft = b - 1
	i0 = Fn15621(m, e, eT, eV, iZ, 0, 2)
	a = m.M
	b = m.StepsLeft
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = i1
	if i0 == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 43716146
	eW = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eX < eW {
		goto co
	}
	eY = eX >> 5
cp:
	i3 = *(*int32)(unsafe.Add(a, uint32(g+104)))
	m.StepsLeft = b - 1
	i4 = Fn15621(m, e, eW, eY, i3, 0, 3)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = i5
	if i4 == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = 43716154
	eZ = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e0 < eZ {
		goto cr
	}
	e1 = e0 >> 5
cs:
	i7 = *(*int32)(unsafe.Add(a, uint32(g+100)))
	m.StepsLeft = b - 1
	i8 = Fn15621(m, e, eZ, e1, i7, 0, 2)
	a = m.M
	b = m.StepsLeft
	i9 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i9
	if i8 == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = 43716160
	e2 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e3 < e2 {
		goto cu
	}
	e4 = e3 >> 5
cv:
	jb = *(*int32)(unsafe.Add(a, uint32(g+96)))
	m.StepsLeft = b - 1
	jc = Fn15621(m, e, e2, e4, jb, 0, 6)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(g)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = jd
	if jc == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = 43716174
	e5 = 0
	je = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e6 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e6 < e5 {
		goto cx
	}
	e7 = e6 >> 5
cy:
	jf = *(*int32)(unsafe.Add(a, uint32(g+92)))
	m.StepsLeft = b - 1
	jg = Fn15621(m, e, e5, e7, jf, 0, 3)
	a = m.M
	b = m.StepsLeft
	jh = *(*int32)(unsafe.Add(a, uint32(g)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = jh
	if jg == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 43716182
	e8 = 0
	ji = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e9 < e8 {
		goto cA
	}
	fa = e9 >> 5
cB:
	jj = *(*int32)(unsafe.Add(a, uint32(g+88)))
	m.StepsLeft = b - 1
	jk = Fn15621(m, e, e8, fa, jj, 0, 3)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jl
	if jk == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 43716190
	fb = 0
	jm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fc = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if fc < fb {
		goto cD
	}
	fd = fc >> 5
cE:
	jn = *(*int32)(unsafe.Add(a, uint32(g+84)))
	m.StepsLeft = b - 1
	jo = Fn15621(m, e, fb, fd, jn, 0, 2)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jp
	if jo == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 43716208
	fe = 0
	jq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ff = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ff < fe {
		goto cG
	}
	fg = ff >> 5
cH:
	jr = *(*int32)(unsafe.Add(a, uint32(g+80)))
	m.StepsLeft = b - 1
	js = Fn15621(m, e, fe, fg, jr, 0, 7)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = jt
	if js == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 43716224
	fh = 0
	ju = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if fi < fh {
		goto cJ
	}
	fj = fi >> 5
cK:
	jv = *(*int32)(unsafe.Add(a, uint32(g+76)))
	m.StepsLeft = b - 1
	jw = Fn15621(m, e, fh, fj, jv, 0, 7)
	a = m.M
	b = m.StepsLeft
	jx = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = jx
	if jw != 0 {
		goto cL
	}
	fk = 29
cM:
	i = fk
c:
	m.G0 = g + 112
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	jy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fl = jy
ap:
	switch fl {
	case 0, 3:
		goto cN
	case 1:
		goto cO
	case 2:
		goto cP
	default:
	case 5:
		goto cQ
	case 6:
		goto cR
	case 8, 13, 15, 16, 17, 19:
		goto cS
	case 10:
		goto cT
	case 11, 12:
		goto cU
	case 14:
		goto cV
	case 20:
		goto cW
	case 21, 22, 23, 24, 25, 26, 27:
		goto cX
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
d:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jF {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch fs - 1 {
	case 0:
		goto cY
	case 1:
		goto cZ
	default:
	case 9:
		goto c0
	case 10:
		goto c1
	case 11:
		goto c2
	case 12:
		goto c3
	case 13:
		goto c4
	case 14, 15, 18:
		goto D
	case 16:
		goto c5
	case 20, 21, 22, 23, 24, 25, 26:
		goto c6
	case 27:
		goto c7
	case 28:
		goto c8
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jG
	goto C
ad:
	t = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	ao = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ao)
	if ao&2 != 0 {
		goto c9
	}
	gL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gM
	if ao < 0 {
		goto da
	}
db:
	gO = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(gO)
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
s:
	goto B
c9:
	if f == t {
		goto s
	}
	cA = ao >> 5 << 1
	if cA == 0 {
		goto s
	}
	base.MemoryCopy(m, h+166, d+418, cA)
	goto s
da:
	gN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gN
	goto db
ae:
	u = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	aq = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
	if aq&2 != 0 {
		goto dc
	}
	gR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gS
	if aq < 0 {
		goto dd
	}
de:
	gU = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gU)
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
t:
	goto g
dc:
	if f == u {
		goto t
	}
	cB = aq >> 5 << 1
	if cB == 0 {
		goto t
	}
	base.MemoryCopy(m, h+166, d+418, cB)
	goto t
dd:
	gT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gT
	goto de
A:
	m.StepsLeft = b - 1
	as = Fn15843(m, ap, cD, 0, l2)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	m.StepsLeft = b - 1
	cF = Fn15845(m, as, g5, d+408, l2)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if cF == 0 {
		goto dg
	}
	ax = cF
dh:
	cM = d + 144
	ht = *(*int32)(unsafe.Add(a, uint32(d)+408))
	K = ht + 1
	if K <= 0 {
		goto E
	}
	if K&1 != 0 {
		goto di
	}
	cO = ax
	cP = cM
	cQ = K
dj:
	if K == 1 {
		goto E
	}
	az = cO
	aA = cP
	cR = cQ + 2
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if uint32(aB) <= 127 {
		goto dl
	}
dm:
	cS = 0
dn:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cS)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(az+2))))
	if uint32(aC) <= 127 {
		goto do
	}
dp:
	cT = 0
dq:
	*(*uint8)(unsafe.Add(a, uint32(aA+1))) = uint8(cT)
	a6 = 2
	cU = cR - a6
	if a6 < cU {
		az = az + 4
		aA = aA + a6
		cR = cU
		goto dk
	}
E:
	m.StepsLeft = b - 1
	a7 = Fn15843(m, ap, 8503686, 0, l2)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hy {
		goto dr
	}
	m.StepsLeft = b - 1
	L = Fn15843(m, a7, d+144, 0, l2)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hE {
		goto ds
	}
	if L == 0 {
		goto dt
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(L)+108))
	a8 = hJ
du:
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = cX
	if a8 <= cX {
		goto F
	}
	cY = a8
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(hL)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	cZ = Fn15828(m, L, d+12, d+140, l2)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cZ
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hN <= 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn15590(m, d+76)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
dx:
	hS = *(*int32)(unsafe.Add(a, uint32(d)+140))
	m.StepsLeft = b - 1
	c0 = Fn15599(m, d+12, hS, -1)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	c1 = 0
	hU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if c2 < c1 {
		goto dy
	}
	c3 = c2 >> 5
dz:
	m.StepsLeft = b - 1
	hV = Fn15645(m, f, c0, c1, c3)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = 58
	*(*uint16)(unsafe.Add(a, uint32(d)+476)) = uint16(hX)
	c4 = d + 476
	m.StepsLeft = b - 1
	hY = Fn15588(m, f, c4, 0, 1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	c5 = d + 76
	c6 = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+80)))
	if c7 < c6 {
		goto dA
	}
	c8 = c7 >> 5
dB:
	m.StepsLeft = b - 1
	h1 = Fn15645(m, f, c5, c6, c8)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+476)) = uint16(h3)
	m.StepsLeft = b - 1
	h4 = Fn15588(m, f, c4, 0, 1)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h6 = Fn15607(m, c0)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h8 = Fn15607(m, c5)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	c9 = cY - 1
	if c9 != 0 {
		cY = c9
		goto dv
	}
F:
	if L == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn15818(m, L)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
G:
	if a7 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn15818(m, a7)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
u:
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15818(m, as)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto g
af:
	cD = 8493186
	goto A
ag:
	if f == v {
		goto g
	}
	cC = ar >> 5 << 1
	if cC == 0 {
		goto g
	}
	base.MemoryCopy(m, h+166, d+418, cC)
	goto g
ah:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gX
	goto ai
df:
	w = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	at = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
	if at&2 != 0 {
		goto dC
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g2
	if at < 0 {
		goto dD
	}
dE:
	g4 = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
v:
	goto u
dC:
	if f == w {
		goto v
	}
	cE = at >> 5 << 1
	if cE == 0 {
		goto v
	}
	base.MemoryCopy(m, h+166, d+418, cE)
	goto v
dD:
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g3
	goto dE
dg:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cG
	au = d + 400
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	if a4 == cG {
		goto dF
	}
	m.StepsLeft = b - 1
	g7 = Fn23713(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g7
dG:
	gu = *(*int64)(unsafe.Add(a, uint32(au)))
	av = d + 144
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(g8)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 153
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cH
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(cH)
	cI = d + 12
	m.StepsLeft = b - 1
	ha = Fn15562(m, av, base.I32_wrap_i64(gu), base.I32_wrap_i64(int64(uint64(gu)>>32)), cI)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	Fn15991(m, d+76, hc, cI)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if he != 0 {
		goto H
	}
dH:
	m.StepsLeft = b - 1
	Fn15975(m, d+76)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, d+144)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	x = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	aw = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aw)
	if aw&2 != 0 {
		goto dI
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hp
	if aw < 0 {
		goto dJ
	}
dK:
	hr = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(hr)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
w:
	goto u
dF:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	goto dG
dL:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	Fn15975(m, d+144)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ax = cK
	goto dh
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = d + 76
	m.StepsLeft = b - 1
	Fn15553(m, d+144, a5)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, a5)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cJ = d + 12
	m.StepsLeft = b - 1
	cK = Fn15845(m, as, hh, d+408, cJ)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if cK != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	Fn15991(m, a5, hj, cJ)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if hl != 0 {
		goto H
	}
	goto dH
dI:
	if f == x {
		goto w
	}
	cL = aw >> 5 << 1
	if cL == 0 {
		goto w
	}
	base.MemoryCopy(m, h+166, d+418, cL)
	goto w
dJ:
	hq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hq
	goto dK
di:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(ay) <= 127 {
		goto dM
	}
dN:
	cN = 0
dO:
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(cN)
	cO = ax + 2
	cP = d + 145
	cQ = K - 1
	goto dj
dM:
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>3)&8188)+uint32(_consts[23])))
	if int32(uint32(hu)>>(uint(ay)%32))&1 != 0 {
		cN = ay
		goto dO
	}
	goto dN
dl:
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>3)&8188)+uint32(_consts[23])))
	if int32(uint32(hv)>>(uint(aB)%32))&1 != 0 {
		cS = aB
		goto dn
	}
	goto dm
do:
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>3)&8188)+uint32(_consts[23])))
	if int32(uint32(hw)>>(uint(aC)%32))&1 != 0 {
		cT = aC
		goto dq
	}
	goto dp
dr:
	y = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	aD = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aD)
	if aD&2 != 0 {
		goto dP
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hA
	if aD < 0 {
		goto dQ
	}
dR:
	hC = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(hC)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
x:
	goto G
dP:
	if f == y {
		goto x
	}
	cV = aD >> 5 << 1
	if cV == 0 {
		goto x
	}
	base.MemoryCopy(m, h+166, d+418, cV)
	goto x
dQ:
	hB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hB
	goto dR
ds:
	z = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	aE = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aE)
	if aE&2 != 0 {
		goto dS
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hG
	if aE < 0 {
		goto dT
	}
dU:
	hI = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(hI)
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
y:
	goto F
dS:
	if f == z {
		goto y
	}
	cW = aE >> 5 << 1
	if cW == 0 {
		goto y
	}
	base.MemoryCopy(m, h+166, d+418, cW)
	goto y
dT:
	hH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hH
	goto dU
dt:
	a8 = 0
	goto du
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = cZ
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn15600(m, d+76, 1, d+476, hO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+476))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hQ
	goto dx
dy:
	c3 = hU
	goto dz
dA:
	c8 = h0
	goto dB
dV:
	m.StepsLeft = b - 1
	lM = Fn15607(m, h+160)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto ac
aj:
	db = ih
	goto ak
al:
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ii == 7 {
		goto dV
	}
	m.StepsLeft = b - 1
	dc = Fn16841(m, h+60, 43716016)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ik = Fn15615(m, f, dc)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	im = Fn15607(m, dc)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto am
h:
	m.G0 = l + 16
	gt = h + 4
	m.StepsLeft = b - 1
	Fn17124(m, gt, l0, l2)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17125(m, h+56, gt, l2)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = lE
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 0
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if lF != 0 {
		goto dW
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 43716104
	m.StepsLeft = b - 1
	lI = Fn15607(m, h+72)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lK = Fn15607(m, h+160)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	J = n
	goto j
f:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lB
	goto h
dX:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto f
an:
	dg = is
	goto ao
aq:
	aF = iw
	goto ar
as:
	aG = ix
	goto at
au:
	bc = ba
	goto av
aw:
	dm = aF
	goto ax
ay:
	O = dm
	goto az
aA:
	be = O
	goto aB
aC:
	dp = h + 78
	goto aD
aF:
	du = 2
	dv = 1
	dw = dr - dv
	if dv < dw {
		bf = bf + du
		dr = dw
		bg = bg + du
		goto aE
	}
	P = bd
	goto k
aG:
	i = 21
	goto c
aH:
	aH = iA
	goto aI
aJ:
	aI = iB
	goto aK
aL:
	bj = bh
	goto aM
aN:
	dA = aH
	goto aO
aP:
	R = dA
	goto aQ
aR:
	bl = R
	goto aS
aT:
	dD = h + 78
	goto aU
aW:
	dI = 2
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		bm = bm + dI
		dF = dK
		bn = bn + dI
		goto aV
	}
	S = bk
	goto l
aX:
	i = 22
	goto c
aY:
	aJ = iE
	goto aZ
a0:
	aK = iF
	goto a1
a2:
	bq = bo
	goto a3
a4:
	dO = aJ
	goto a5
a6:
	U = dO
	goto a7
a8:
	bs = U
	goto a9
ba:
	dR = h + 78
	goto bb
bd:
	dW = 2
	dX = 1
	dY = dT - dX
	if dX < dY {
		bt = bt + dW
		dT = dY
		bu = bu + dW
		goto bc
	}
	V = br
	goto m
be:
	i = 23
	goto c
bf:
	aL = iI
	goto bg
bh:
	aM = iJ
	goto bi
bj:
	bx = bv
	goto bk
bl:
	d2 = aL
	goto bm
bn:
	X = d2
	goto bo
bp:
	bz = X
	goto bq
br:
	d5 = h + 78
	goto bs
bu:
	ea = 2
	eb = 1
	ec = d7 - eb
	if eb < ec {
		bA = bA + ea
		d7 = ec
		bB = bB + ea
		goto bt
	}
	Y = by
	goto n
bv:
	i = 25
	goto c
bw:
	aN = iM
	goto bx
by:
	aO = iN
	goto bz
bA:
	bE = bC
	goto bB
bC:
	eg = aN
	goto bD
bE:
	aa = eg
	goto bF
bG:
	bG = aa
	goto bH
bI:
	ej = h + 78
	goto bJ
bL:
	eo = 2
	ep = 1
	eq = el - ep
	if ep < eq {
		bH = bH + eo
		el = eq
		bI = bI + eo
		goto bK
	}
	ab = bF
	goto o
bM:
	i = 26
	goto c
bN:
	aP = iQ
	goto bO
bP:
	aQ = iR
	goto bQ
bR:
	bL = bJ
	goto bS
bT:
	eu = aP
	goto bU
bV:
	ad = eu
	goto bW
bX:
	bN = ad
	goto bY
bZ:
	ex = h + 78
	goto b0
b2:
	eC = 2
	eD = 1
	eE = ez - eD
	if eD < eE {
		bO = bO + eC
		ez = eE
		bP = bP + eC
		goto b1
	}
	ae = bM
	goto p
b3:
	i = 27
	goto c
b4:
	aR = iU
	goto b5
b6:
	aS = iV
	goto b7
b8:
	bS = bQ
	goto b9
ca:
	eI = aR
	goto cb
cc:
	ag = eI
	goto cd
ce:
	bU = ag
	goto cf
cg:
	eL = h + 78
	goto ch
cj:
	eQ = 2
	eR = 1
	eS = eN - eR
	if eR < eS {
		bV = bV + eQ
		eN = eS
		bW = bW + eQ
		goto ci
	}
	ah = bT
	goto q
ck:
	i = 24
	goto c
cl:
	eV = iY
	goto cm
cn:
	i = 20
	goto c
co:
	eY = i2
	goto cp
cq:
	i = 11
	goto c
cr:
	e1 = i6
	goto cs
ct:
	i = 15
	goto c
cu:
	e4 = ja
	goto cv
cw:
	i = 19
	goto c
cx:
	e7 = je
	goto cy
cz:
	i = 14
	goto c
cA:
	fa = ji
	goto cB
cC:
	i = 13
	goto c
cD:
	fd = jm
	goto cE
cF:
	i = 12
	goto c
cG:
	fg = jq
	goto cH
cI:
	i = 28
	goto c
cJ:
	fj = ju
	goto cK
cL:
	fk = 10
	goto cM
cR:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jE&-2 == 28 {
		goto d
	}
	goto e
cO:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(30 < uint32(fr))|base.B2i32(int32(1)<<(uint(fr)%32)&1075566924 == 0) != 0 {
		goto e
	}
	goto d
cP:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jD != 1 {
		goto e
	}
	goto d
cU:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 7 <= uint32(jC-21) {
		goto e
	}
	goto d
cS:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jB != 1 {
		goto e
	}
	goto d
cV:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(19 < uint32(fq))|base.B2i32(int32(1)<<(uint(fq)%32)&557058 == 0) != 0 {
		goto e
	}
	goto d
cW:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fp = jA - 1
	if base.B2i32(fp == 0)|base.B2i32(fp == 13) != 0 {
		goto d
	}
	goto e
cQ:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(fo-21) < 7 {
		goto d
	}
	if fo != 6 {
		goto e
	}
	goto d
cT:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jz != 5 {
		goto e
	}
	goto d
cX:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(20 < uint32(fn))|base.B2i32(int32(1)<<(uint(fn)%32)&1826816 == 0) != 0 {
		goto e
	}
	goto d
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fm == 10 {
		goto d
	}
	if fm != 30 {
		goto e
	}
	goto d
i:
	goto dX
b:
	lz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lA <= 0 {
		goto C
	}
	goto h
J:
	m.StepsLeft = b - 1
	H = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if H == 0 {
		I = f1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 43716072
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = H
	cy = H
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if gs != 0 {
		cy = gs
		goto dY
	}
	m.StepsLeft = b - 1
	s = Fn15493(m, 36)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if s != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = s
	goto b
c7:
	m.StepsLeft = b - 1
	Fn17165(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ln {
		goto f
	}
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch lo - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto d2
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gp = 0
	ls = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gq < gp {
		goto d3
	}
	gr = gq >> 5
d4:
	m.StepsLeft = b - 1
	lt = Fn15645(m, lr+76, k, gp, gr)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
d5:
	m.StepsLeft = b - 1
	Fn17165(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lw <= 0 {
		goto d1
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto b
d6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(bX)+28)) = 0
	goto K
d7:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	goto J
c8:
	m.StepsLeft = b - 1
	Fn17165(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lc {
		goto f
	}
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch ld - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto d9
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gl = 0
	lh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gm = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gm < gl {
		goto ea
	}
	gn = gm >> 5
eb:
	m.StepsLeft = b - 1
	li = Fn15645(m, lg+140, k, gl, gn)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
ec:
	m.StepsLeft = b - 1
	Fn17165(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ll <= 0 {
		goto d8
	}
	goto f
c0:
	f1 = 7
	m.StepsLeft = b - 1
	j = Fn15493(m, 212)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if j == 0 {
		I = f1
		goto i
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = f2
	*(*uint16)(unsafe.Add(a, uint32(j)+204)) = uint16(f2)
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+144)) = uint16(ci)
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(j))) = 43716088
	cj = 11519572
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cj
	m.StepsLeft = b - 1
	k5 = Fn15613(m, j+4, k)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ck == 0 {
		goto d7
	}
	f3 = ck + 68
	cl = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	if f4 == cl {
		cw = cl
		cx = f3
		goto L
	}
	al = f4
	cm = f3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = al + 4
	co = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(al)+8)))
	if f5 < co {
		goto ee
	}
	aZ = f5 >> 5
ef:
	a0 = 5
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+4)))
	if f6&1 != 0 {
		an = 255
		goto r
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	cp = base.I32_extend16_s(f6)
	if cp < 0 {
		goto eg
	}
	a1 = cp >> 5
eh:
	if co < a1 {
		goto ei
	}
	cq = a1
ej:
	f7 = a1 - cq
	if aZ < f7 {
		goto ek
	}
	f8 = f7
el:
	f9 = 0
	if f9 <= aZ {
		goto em
	}
	am = f9
en:
	k9 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	ga = 43716034
	la = base.B2i32(am < a0)
	cr = base.B2i32(a0 < am) - la
	if am < a0 {
		goto eo
	}
	cs = a0
ep:
	if cs <= 0 {
		an = cr
		goto r
	}
	if cp&2 != 0 {
		goto eq
	}
	gb = k9
er:
	gc = cq<<1 + gb
	if gc == ga {
		an = cr
		goto r
	}
	ct = gc
	gd = cs + 1
	cu = ga
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if ge == gf {
		goto et
	}
	an = int32(uint32(ge-gf)>>15) | 1
r:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 43716034
	cv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.I32_extend8_s(an) == 0 {
		goto eu
	}
	gj = cv + 68
	gk = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	if gk != 0 {
		al = gk
		cm = gj
		goto ed
	}
	cw = cl
	cx = gj
L:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = j
	goto J
c6:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k3)+24)) = fs
	goto b
c3:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k2)+4)) = 1
	goto b
cZ:
	fX = 65792
	fY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if fY == 0 {
		I = fX
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	if r == 0 {
		I = fX
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	if -1 <= aj {
		goto ev
	}
ew:
	m.StepsLeft = b - 1
	kQ = Fn16017(m, r, aj+1, l2)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ == 0 {
		goto ex
	}
	kS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fZ = kS
ey:
	kT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(kT+fZ<<2))) = -1
	kU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = kU + 1
ex:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	C = *(*int32)(unsafe.Add(a, uint32(kV)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ak
	if -1 <= ak {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	kX = Fn16017(m, C, ak+1, l2)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX == 0 {
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f0 = kZ
eB:
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(k0+f0<<2))) = -1
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k1 + 1
	goto b
cY:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ke = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if ke != 1 {
		goto M
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if kf != -1 {
		goto M
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fA
	b1 = l + 12
	kg = *(*int32)(unsafe.Add(a, uint32(b1)))
	D = kg
	b2 = fA
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fB = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fB < 0 {
		goto eD
	}
	fC = fB >> 5
eE:
	if fC <= D {
		goto N
	}
	m.StepsLeft = b - 1
	ki = Fn15624(m, k, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn16640(m, ki, 10)
	a = m.M
	b = m.StepsLeft
	if fD < 0 {
		goto N
	}
	gy = base.I64_extend_i32_u(fD) + base.I64_extend_i32_s(b2)*10
	if gy <= 2147483647 {
		D = D + 1
		b2 = base.I32_wrap_i64(gy)
		goto eC
	}
	aW = -1
O:
	if aW == -1 {
		goto eF
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kk)+8)) = aW
	goto b
D:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+16))
	if jR != 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	fw = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if fw == 0 {
		goto eH
	}
	m.StepsLeft = b - 1
	o = Fn16009(m, fw, l2)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jV <= 0 {
		goto eI
	}
	kb = *(*int32)(unsafe.Add(a, uint32(o)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	m.StepsLeft = b - 1
	m.T0[kc].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto b
c5:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jO)+20)) = uint8(jP)
	goto D
c4:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(jM)+20)) = uint8(jN)
	goto b
c2:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	aT = jJ
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if fu != 0 {
		aT = fu
		goto eJ
	}
	m.StepsLeft = b - 1
	A = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if A == 0 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = A
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(A))) = 43716072
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bY
	bZ = A
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if fv != 0 {
		bZ = fv
		goto eL
	}
	m.StepsLeft = b - 1
	q = Fn15493(m, 36)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if q != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
eN:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = q
	goto b
c1:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ft = *(*int32)(unsafe.Add(a, uint32(bX)+32))
	if 0 < ft {
		goto eO
	}
	m.StepsLeft = b - 1
	p = Fn15493(m, 36)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if p == 0 {
		goto d6
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = gw
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(p))) = 43716056
	*(*int32)(unsafe.Add(a, uint32(bX)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	goto b
eO:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ft
	goto K
eK:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto f
eM:
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = gx
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(q))) = 43716056
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = gx
	goto eN
eG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
eH:
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jT {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
eI:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(jW)+16)) = o
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if -1 <= aU {
		goto eP
	}
eQ:
	m.StepsLeft = b - 1
	jY = Fn16017(m, o, aU+1, l2)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if jY == 0 {
		goto eR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = j0
eS:
	j1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+fx<<2))) = -1
	j2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j2 + 1
eR:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = *(*int32)(unsafe.Add(a, uint32(j3)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if -1 <= aV {
		goto eT
	}
eU:
	m.StepsLeft = b - 1
	j5 = Fn16017(m, B, aV+1, l2)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 == 0 {
		goto eV
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fy = j7
eW:
	j8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(j8+fy<<2))) = -1
	j9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j9 + 1
eV:
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4294967296
	fz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = 2147483647
	ka = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(fz)+21)) = uint8(base.B2i32(ka != 19))
	goto b
eP:
	jX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aU < jX {
		fx = aU
		goto eS
	}
	goto eQ
eT:
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aV < j4 {
		fy = aV
		goto eW
	}
	goto eU
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b3 == 0 {
		goto eX
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b6 < 0 {
		goto z
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if kq <= b6 {
		goto z
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+b6<<2)))
	if ks != -1 {
		goto z
	}
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fI
	b7 = l + 12
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	F = kt
	b8 = fI
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fJ < 0 {
		goto eZ
	}
	fK = fJ >> 5
e0:
	if fK <= F {
		goto P
	}
	m.StepsLeft = b - 1
	kv = Fn15624(m, k, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fL = Fn16640(m, kv, 10)
	a = m.M
	b = m.StepsLeft
	if fL < 0 {
		goto P
	}
	gA = base.I64_extend_i32_u(fL) + base.I64_extend_i32_s(b8)*10
	if gA <= 2147483647 {
		F = F + 1
		b8 = base.I32_wrap_i64(gA)
		goto eY
	}
	ai = -1
Q:
	if ai == -1 {
		goto e1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fM = *(*int32)(unsafe.Add(a, uint32(kx)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b9 < 0 {
		goto R
	}
	ky = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if ky <= b9 {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	*(*int32)(unsafe.Add(a, uint32(kz+b9<<2))) = ai
R:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(kA)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ca < 0 {
		goto S
	}
	kB = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if kB <= ca {
		goto S
	}
	kC = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	*(*int32)(unsafe.Add(a, uint32(kC+ca<<2))) = ai
S:
	goto b
N:
	kj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if D == kj {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = D
	aW = b2
	goto O
eD:
	fC = kh
	goto eE
e2:
	aW = -1
	goto O
eF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
eX:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fE
	b4 = l + 12
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	E = kl
	b5 = fE
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fF < 0 {
		goto e4
	}
	fG = fF >> 5
e5:
	if fG <= E {
		goto T
	}
	m.StepsLeft = b - 1
	kn = Fn15624(m, k, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fH = Fn16640(m, kn, 10)
	a = m.M
	b = m.StepsLeft
	if fH < 0 {
		goto T
	}
	gz = base.I64_extend_i32_u(fH) + base.I64_extend_i32_s(b5)*10
	if gz <= 2147483647 {
		E = E + 1
		b5 = base.I32_wrap_i64(gz)
		goto e3
	}
	aX = -1
U:
	if aX == -1 {
		goto e6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = aX
	goto b
T:
	ko = *(*int32)(unsafe.Add(a, uint32(b4)))
	if E == ko {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = E
	aX = b5
	goto U
e4:
	fG = km
	goto e5
e7:
	aX = -1
	goto U
e6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
z:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fO
	fP = 65792
	cb = l + 12
	kD = *(*int32)(unsafe.Add(a, uint32(cb)))
	G = kD
	cc = fO
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fQ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fQ < 0 {
		goto e9
	}
	fR = fQ >> 5
fa:
	if fR <= G {
		goto V
	}
	m.StepsLeft = b - 1
	kF = Fn15624(m, k, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fS = Fn16640(m, kF, 10)
	a = m.M
	b = m.StepsLeft
	if fS < 0 {
		goto V
	}
	gB = base.I64_extend_i32_u(fS) + base.I64_extend_i32_s(cc)*10
	if gB <= 2147483647 {
		G = G + 1
		cc = base.I32_wrap_i64(gB)
		goto e8
	}
	aY = -1
W:
	if aY == -1 {
		I = fP
		goto i
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fT = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cd < 0 {
		goto X
	}
	kI = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if kI <= cd {
		goto X
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	*(*int32)(unsafe.Add(a, uint32(kJ+cd<<2))) = aY
X:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ce = *(*int32)(unsafe.Add(a, uint32(kK)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fV = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cf < fV {
		cg = fV
		goto Y
	}
	if fU <= cf {
		cg = 0
		goto Y
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(kL+cf<<2)))
	cg = kM
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(ch < 0)|base.B2i32(fU <= ch) != 0 {
		goto fb
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+ch<<2)))
	fW = kO
fc:
	if cg <= fW {
		goto b
	}
	I = fP
	goto i
P:
	kw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if F == kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = F
	ai = b8
	goto Q
eZ:
	fK = ku
	goto e0
fd:
	ai = -1
	goto Q
e1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
V:
	kG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if G == kG {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = G
	aY = cc
	goto W
e9:
	fR = kE
	goto fa
fe:
	aY = -1
	goto W
fb:
	fW = 0
	goto fc
ev:
	kP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aj < kP {
		fZ = aj
		goto ey
	}
	goto ew
ez:
	kW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ak < kW {
		f0 = ak
		goto eB
	}
	goto eA
ee:
	aZ = k7
	goto ef
eg:
	a1 = k8
	goto eh
ei:
	cq = co
	goto ej
ek:
	f8 = aZ
	goto el
em:
	am = f8
	goto en
eo:
	cs = am
	goto ep
eq:
	gb = al + 10
	goto er
et:
	gg = 2
	gh = 1
	gi = gd - gh
	if gh < gi {
		ct = ct + gg
		gd = gi
		cu = cu + gg
		goto es
	}
	an = cr
	goto r
eu:
	cw = cv
	cx = cm
	goto L
d9:
	le = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(le)+205)) = uint8(lf)
	goto ec
ea:
	gn = lh
	goto eb
d2:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+204)) = uint8(lq)
	goto d5
d3:
	gr = ls
	goto d4
dZ:
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = gC
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(s))) = 43716056
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = gC
	goto d0
dW:
	lG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn15495(m, lG)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto I
	goto I
}
func Fn17423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dH, c, bm, dI, dJ, dK, dL, dM, bn, bo, k, dN, bp, dO, dP int32
	var dQ, dR, t, dS, bq, dT, dU, dV, dW, dX, dY, dZ, d0, ah, br, d1 int32
	var bs, d2, ai, d3, d4, d5, d6, d7, d8, d9, bt, bu, ea, eb, ec, ed int32
	var bv, ee, o, ef, p, eg, I, eh, bw, bx, by, bz, bA, aj, bB, bC int32
	var bD, bE, bF, bG, y, bH, bI, z, bJ, u, A, J, ei, v, ej, ek int32
	var bK, el, em, bL, en, eo, bM, ep, eq, bN, er, es, bO, et, eu, bP int32
	var bQ, K, bR, l, q, ev, bS, L, ew, ex, ak, ey, ez, eA, eB, eC int32
	var eD, eE, eF, bT, bU, N, eG, bV, eH, eI, eJ, eK, bW, O, P, al int32
	var am, an, bX, bY, ao, ap, aq, Q, bZ, ar, as, R, eL, b0, b1, at int32
	var eM, b2, eN, eO, au, g, h, av, aw, b3, eP, B, eQ, b4, eR, eS int32
	var eT, eU, eV, eW, b5, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, ax, e9, fa, S, fb, b6, fc, ay, b7, fd, fe, ff, fg, fh, fi int32
	var az, b8, fj, aA, b9, fk, ca, cb, fl, fm, fn, fo, cc, aB, cd, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, ce, fD, fE int32
	var fF, cf, fG, cg, T, fH, aC, s, fI, ch, fJ, ci, fK, fL, fM, cj int32
	var fN, fO, fP, aD, fQ, fR, fS, fT, fU, fV, i, j, aE, fW, ck, fX int32
	var fY, fZ, cl, f0, f1, f2, aF, cm, f3, f4, f5, f6, f7, f8, f9, ga int32
	var aG, cn, gb, gc, gd, ge, gf, gg, gh, gi, co, gj, gk, gl, gm, gn int32
	var aH, cp, gp, cq, gq, gr, gs, aI, gt, gu, gv, gw, gx, gy, n, aJ int32
	var aK, U, C, cr, gz, gA, aL, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var cs, gK, gL, gM, gN, gO, gP, gQ, gR, gS, V, ct, gT, cu, d, gU int32
	var cv, gV, gW, aM, aN, gX, cw, aO, cx, gY, aP, W, aQ, cy, X, gZ int32
	var cz, cA, cB, cC, g0, aR, aS, cD, w, g1, aT, aU, g2, cE, g3, e int32
	var g4, cF, g5, g6, g7, Y, cG, g8, g9, aV, cH, ha, cI, hb, cJ, aW int32
	var hc, hd, cK, he, cL, cM, cN, hf, hg, Z, aX, cO, hh, aY, aa, cP int32
	var cQ, aZ, cR, ab, hi, cS, cT, cU, cV, hj, a0, a1, D, hk, a2, cW int32
	var hl, cX, hm, f, hn, cY, ho, hp, hq, ac, cZ, hr, a3, hs, ht, c0 int32
	var hu, c1, c2, hv, hw, c3, hx, a4, c4, hy, c5, hz, a5, hA, hB, a6 int32
	var hC, c6, c7, hD, hE, a7, a8, c8, hF, a9, ba, hG, ad, bb, c9, da int32
	var db, dc, dd, de, df, hH, hI, hJ, hK, bc, hL, hM, bd, hN, dg, dh int32
	var di, hO, hP, dj, E, F, hQ, hR, hS, x, hT, dk, hU, hV, dl, hW int32
	var hX, dm, dn, be, hY, hZ, h0, h1, h2, h3, h4, h5, bf, h6, h7, h8 int32
	var h9, ia, ib, do, ic, id, ie, ig, dp, ih, ii, dq, dr, bg, ij, ik int32
	var il, im, in, io, ip, iq, ir, ds, dt, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, G, iG, iH, iI, bh, iJ, iK, iL, iM int32
	var iN, iO, iP, bi, du, dv, dw, ae, af, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int32
	var jd, dx, bj, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, dy, dz, ag, dA, r int32
	var bk, jC, jD, dB, jE, jF, jG, jH, bl, dC, jI, dD, dE, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, dF, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, j3, j4 int32
	var j5, j6, j7, dG, j8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dX, eB, eI, eL, eN, eS, fg, fn, fs, fu, fL, fR, fT, fY, f5, f7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f9, gd, gf, gh, gl, gt, gv, gx, gD, gG, gI, gV, hf, hv, hD, hH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hJ, hO, hQ, h0, h2, h4, h8, id, il, in, ip, is, iu, iw, iy, iA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iC, iE, iG, iK, iM, iO, iQ, iS, iU, iW, iY, i0, i2, i4, i6, i8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, jc, je, jg, ji, jk, jm, jo, jq, js, ju, jw, jy, jA, jE, jG
	_, _, _, _, _, _, _, _ = jJ, jL, jN, jP, jR, jZ, j1, j3
	H = 0
	dH = m.G0
	c = dH - 3024
	m.G0 = c
	bm = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H < bm {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dI == 2 {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dJ != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn17303(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l5)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bn = dL
	bo = base.B2i32(dM == 0)
E:
	if bo|base.B2i32(0 < bn) != 0 {
		goto f
	}
	k = c + 2992
	dN = 16
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(dN)
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(k))) = 43712032
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+2988)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+2984)) = dP
	j5 = *(*int64)(unsafe.Add(a, uint32(c)+2984))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j5
	m.StepsLeft = b - 1
	dQ = Fn17000(m, c+48, k)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto F
	}
	ah = c + 2912
	br = 8503013
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	m.StepsLeft = b - 1
	d1 = Fn23713(m, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d1
	j6 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j6
	bs = c + 2920
	m.StepsLeft = b - 1
	Fn17424(m, bs, c+40, l1, l2, l5)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2852)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+2848)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, c+2844, bs, ai, ai, l5)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d4 <= 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	jZ = Fn17376(m, c+2844)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j1 = Fn15607(m, c+2920)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	j3 = Fn17004(m, k)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
f:
	m.G0 = c + 3024
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	goto f
D:
	bn = bm
	bo = 0
	goto E
a:
	m.StepsLeft = b
	return
F:
	t = c + 1648
	dS = 16
	*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(dS)
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(t))) = 43712032
	dT = *(*int32)(unsafe.Add(a, uint32(k)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, k, t)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dX = Fn17004(m, t)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dV != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn17416(m, l1, k, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17417(m, l1, k, l4, l5)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn15590(m, l4)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2800)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4 - -64)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2804)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+128)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+192)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+256)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+324)))
	if bt&1 != 0 {
		goto I
	}
	bu = bt & 30
J:
	*(*uint16)(unsafe.Add(a, uint32(l4)+324)) = uint16(bu)
	*(*int64)(unsafe.Add(a, uint32(c)+2816)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+384)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2824)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+448)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2828)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+512)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2832)) = 0
	m.StepsLeft = b - 1
	Fn15590(m, l4+576)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2836)) = 0
	bv = l4 + 640
	m.StepsLeft = b - 1
	Fn15590(m, bv)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2840)) = 0
	m.StepsLeft = b - 1
	o = Fn17422(m, c+2680, l1, 8619381, 8503013)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn17422(m, c+2560, l1, 8675711, 8503013)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn17422(m, c+2440, l1, 8675711, 8537298)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < bw {
		goto K
	}
	ag = H
L:
	dA = ag & 65535
	r = l4
	bk = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c+2800+bk)))
	switch jC - 2 {
	case 0:
		goto N
	default:
	case 2:
		goto O
	}
l:
	dF = bk + 4
	if dF != 32 {
		r = r - -64
		bk = dF
		goto M
	}
m:
	m.StepsLeft = b - 1
	Fn15975(m, I - -64)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, I+8)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, p - -64)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, p+8)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, o - -64)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, o+8)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto H
I:
	bu = 2
	goto J
K:
	bx = c + 1712
	by = c + 1776
	bz = c + 1840
	bA = c + 1904
	aj = c + 1968
	bB = c + 2032
	bC = c + 2096
	bD = c + 2160
	bE = c + 2224
	bF = c + 2288
	bG = c + 1184
	y = c + 1504
	bH = c + 126
	bI = c + 132
	z = l3
	bJ = bw
	u = H
	A = 9059171
	J = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(ei+u<<2)))
	if u < bJ-1 {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)+64))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if es != 0 {
		goto R
	}
	bO = er
S:
	et = *(*int32)(unsafe.Add(a, uint32(o)+64))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if eu != 0 {
		goto T
	}
	bP = et
U:
	bQ = z
	K = bO
	bR = A
	l = bP
V:
	q = c + 2428
	ev = 16
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(ev)
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 43712032
	L = c + 2420
	ew = *(*int32)(unsafe.Add(a, _consts[24]))
	ex = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = *(*int32)(unsafe.Add(a, uint32(ew+ex<<2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	if ak == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	ey = Fn23713(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ey
X:
	j7 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j7
	m.StepsLeft = b - 1
	ez = Fn17000(m, c+32, q)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn17420(m, c+2356, l1, q, l5)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+2364))
	bT = int32(*(*int16)(unsafe.Add(a, uint32(c)+2360)))
	if bT < 0 {
		goto Z
	}
	bU = bT >> 5
aa:
	if bU == 0 {
		goto ab
	}
	N = c + 1648
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(N))) = c + 1657
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1700)) = bV
	eH = *(*int32)(unsafe.Add(a, uint32(c)+1648))
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(bV)
	m.StepsLeft = b - 1
	eI = Fn15564(m, N, c+2356, c+864)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+864))
	if 0 < eK {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+1648))
	O = 7
	P = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O <= P {
		goto ae
	}
	al = int32(uint32(O+P) >> 1)
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[25])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(an == 0)|base.B2i32(an != bX) != 0 {
		ar = an
		as = bX
		goto n
	}
	bY = 1
	ao = bW + bY
	ap = am + bY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if Q == 0 {
		ar = Q
		as = aq
		goto n
	}
	bZ = 1
	if Q == aq {
		ao = ao + bZ
		ap = ap + bZ
		goto af
	}
	ar = Q
	as = aq
n:
	R = ar - as
	eL = base.B2i32(0 < R)
	if 0 < R {
		goto ag
	}
	b0 = al
ah:
	if 0 < R {
		goto ai
	}
	b1 = P
aj:
	if R != 0 {
		O = b0
		P = b1
		goto ad
	}
	at = am
o:
	m.StepsLeft = b - 1
	Fn15975(m, c+1648)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b2 = at
ak:
	m.StepsLeft = b - 1
	eN = Fn15607(m, c+2356)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2292)) = uint16(g)
	h = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+2288)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2228)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+2224)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2164)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+2160)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2100)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+2096)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2036)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+2032)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1972)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1968)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1908)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1904)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1844)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1780)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1776)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1716)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1712)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1652)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+1648)) = h
	av = base.B2i32(au == 1)
	if av == 0 {
		goto al
	}
	cg = K
am:
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1580)) = uint16(fH)
	*(*int32)(unsafe.Add(a, uint32(c)+1576)) = 11519572
	aC = base.B2i32(T == 30)
	if aC == 0 {
		goto an
	}
ao:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1508)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1444)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1380)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1316)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1252)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1188)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1124)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1060)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(i)
	j = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+1504)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1376)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1312)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1248)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1184)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1120)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = j
	aE = c + 120
	m.StepsLeft = b - 1
	Fn17311(m, aE, v, l5)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ck = c + 864
	m.StepsLeft = b - 1
	Fn17416(m, l1, aE, l2, cg, ck, l5)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fY = Fn17004(m, aE)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cl = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cl < f0 {
		ae = cl
		af = J
		goto g
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1508)))
	if f1&1 == 0 {
		goto ap
	}
aq:
	n = l4
	aJ = c + 864 | 4
	aK = 0
	U = c + 2800
	C = J
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = n + 4
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gz&1 != 0 {
		goto as
	}
at:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gL != 0 {
		goto au
	}
	ct = aK
av:
	gT = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(gT)
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = 11519572
	cu = ct << 6
	m.StepsLeft = b - 1
	d = Fn15601(m, c+120, cu+(c+864))
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
	if cv&1 == 0 {
		aN = cv
		goto p
	}
	m.StepsLeft = b - 1
	gV = Fn15613(m, d, bG)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
	if aM&1 == 0 {
		aN = aM
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	aN = aM
p:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cw = 0
	aO = 3
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cx&1 != 0 {
		goto aw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = base.I32_extend16_s(cx)
	if aP < 0 {
		goto ax
	}
	W = aP >> 5
ay:
	if cw < W {
		goto az
	}
	aQ = W
aA:
	cy = W - aQ
	if aO < cy {
		goto aB
	}
	X = cy
aC:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = 43720636
	if aO != X {
		goto aD
	}
	cA = 1
	if X == 0 {
		aR = cA
		goto q
	}
	if aP&2 != 0 {
		goto aE
	}
	cB = gZ
aF:
	cC = aQ<<1 + cB
	if cC == cz {
		aR = cA
		goto q
	}
	m.StepsLeft = b - 1
	g0 = Fn15545(m, cC, cz, X)
	a = m.M
	b = m.StepsLeft
	aR = base.B2i32(g0 == 0)
q:
	aS = aR
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 43720636
	cD = base.I32_extend16_s(aN)
	if cD < 0 {
		goto aG
	}
	w = cD >> 5
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(c)+124)))
	if aT < 0 {
		goto aI
	}
	aU = aT >> 5
aJ:
	if aS != 0 {
		goto aK
	}
	Z = 3
	aX = aU - Z
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cO&1 != 0 {
		goto aL
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = base.I32_extend16_s(cO)
	if aY < 0 {
		goto aM
	}
	aa = aY >> 5
aN:
	if aX < aa {
		goto aO
	}
	cP = aa
aP:
	cQ = 0
	if cQ <= aX {
		goto aQ
	}
	aZ = cQ
aR:
	cR = aa - aZ
	if Z < cR {
		goto aS
	}
	ab = cR
aT:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = 43720636
	if Z != ab {
		goto aU
	}
	cT = 1
	if ab == 0 {
		a0 = cT
		goto s
	}
	if aY&2 != 0 {
		goto aV
	}
	cU = hi
aW:
	cV = aZ<<1 + cU
	if cV == cS {
		a0 = cT
		goto s
	}
	m.StepsLeft = b - 1
	hj = Fn15545(m, cV, cS, ab)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(hj == 0)
s:
	a1 = a0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 43720636
	if a1 != 0 {
		goto aX
	}
	a7 = 1
	a8 = w - 2
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if c8&1 != 0 {
		df = -1
		goto aY
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = base.I32_extend16_s(c8)
	if a9&2 != 0 {
		goto aZ
	}
	ba = hF
a0:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 < 0 {
		goto a1
	}
	ad = a9 >> 5
a2:
	if a7 < ad {
		goto a3
	}
	bb = ad
a4:
	c9 = ad - bb
	if a8 < c9 {
		goto a5
	}
	da = c9
a6:
	db = 0
	if db <= a8 {
		goto a7
	}
	dc = db
a8:
	m.StepsLeft = b - 1
	dd = Fn15532(m, ba+bb<<1, dc, 43720636, 3)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		goto a9
	}
	de = -1
ba:
	df = de
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43720636
	m.StepsLeft = b - 1
	hH = Fn15613(m, c+800, d)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if df == -1 {
		E = 0
		F = a7
		goto b
	}
	m.StepsLeft = b - 1
	hJ = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	G = C
d:
	m.StepsLeft = b - 1
	iG = Fn15607(m, c+800)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ae = 0
	af = G
g:
	m.StepsLeft = b - 1
	iQ = Fn15607(m, y)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iS = Fn15607(m, c+1440)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn15607(m, c+1376)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iW = Fn15607(m, c+1312)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iY = Fn15607(m, c+1248)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i0 = Fn15607(m, bG)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn15607(m, c+1120)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn15607(m, c+1056)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn15607(m, c+992)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn15607(m, c+928)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ja = Fn15607(m, c+864)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jc = Fn15607(m, c+1576)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	dx = ae
	bj = af
bb:
	m.StepsLeft = b - 1
	je = Fn15607(m, bF)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jg = Fn15607(m, bE)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ji = Fn15607(m, bD)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jk = Fn15607(m, bC)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jm = Fn15607(m, bB)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jo = Fn15607(m, aj)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jq = Fn15607(m, bA)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	js = Fn15607(m, bz)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ju = Fn15607(m, by)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jw = Fn15607(m, bx)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jy = Fn15607(m, c+1648)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jA = Fn17004(m, q)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if dx == 0 {
		goto m
	}
	dy = u + 1
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dy < dz {
		z = bQ
		bJ = dz
		u = dy
		A = bR
		J = bj
		goto P
	}
	ag = bj
	goto L
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ek != 0 {
		goto bc
	}
	bK = ej
bd:
	el = *(*int32)(unsafe.Add(a, uint32(o)+8))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if em != 0 {
		goto be
	}
	bL = el
bf:
	en = *(*int32)(unsafe.Add(a, uint32(o)+64))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if eo != 0 {
		goto bg
	}
	bM = en
bh:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+64))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if eq != 0 {
		goto bi
	}
	bN = ep
bj:
	bQ = bN
	K = bK
	bR = bM
	l = bL
	goto V
bc:
	bK = z
	goto bd
be:
	bL = A
	goto bf
bg:
	bM = A
	goto bh
bi:
	bN = z
	goto bj
R:
	bO = z
	goto S
T:
	bP = A
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	m.StepsLeft = b - 1
	eB = Fn17004(m, q)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto m
Z:
	bU = eF
	goto aa
ab:
	b2 = 9059171
	goto ak
ac:
	at = 9059171
	goto o
ae:
	at = 9059171
	goto o
ag:
	b0 = O
	goto ah
ai:
	b1 = al + 1
	goto aj
al:
	aw = c + 1640
	b3 = 8537289
	*(*int32)(unsafe.Add(a, uint32(aw))) = b3
	m.StepsLeft = b - 1
	eP = Fn23713(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = eP
	dG = *(*int64)(unsafe.Add(a, uint32(aw)))
	B = c + 120
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(B))) = c + 129
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = b4
	eR = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(b4)
	m.StepsLeft = b - 1
	eS = Fn15562(m, B, base.I32_wrap_i64(dG), base.I32_wrap_i64(int64(uint64(dG)>>32)), l5)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15563(m, B, au, l5)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+172))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+1584)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+1580)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+1576)) = 43721128
	b5 = c + 1648
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = b5
	m.StepsLeft = b - 1
	Fn15590(m, b5)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bx)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, by)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bz)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bA)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, aj)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bB)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bC)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bD)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bE)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, bF)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	ax = Fn15835(m, 8448369, e8, l5)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fa <= 0 {
		goto bk
	}
bl:
	if ax != 0 {
		goto bm
	}
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ce {
		goto bo
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fF != 0 {
		goto bp
	}
	cf = fE
bq:
	m.StepsLeft = b - 1
	Fn15975(m, c+120)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cg = cf
	goto am
bk:
	S = c + 864
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(S))) = c + 873
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = b6
	fc = *(*int32)(unsafe.Add(a, uint32(c)+864))
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(b6)
	ay = c + 800
	b7 = 8472873
	*(*int32)(unsafe.Add(a, uint32(ay))) = b7
	m.StepsLeft = b - 1
	fd = Fn23713(m, b7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+804))
	m.StepsLeft = b - 1
	fg = Fn15562(m, S, fe, ff, l5)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch fi {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
bt:
	cc = c + 864
	aB = c + 3008
	cd = 8962456
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd
	m.StepsLeft = b - 1
	fp = Fn23713(m, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(aB)))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+3012))
	m.StepsLeft = b - 1
	fs = Fn15562(m, cc, fq, fr, l5)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fu = Fn15562(m, cc, eW, eV, l5)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+3004)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(c)+864))
	m.StepsLeft = b - 1
	Fn15839(m, ax, fx, c+1576, c+3004)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fz == 1 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn15975(m, c+864)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bl
u:
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	fm = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	fn = Fn15562(m, c+864, fl, fm, l5)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bt
bs:
	aA = c + 3016
	b9 = 8431152
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9
	m.StepsLeft = b - 1
	fk = Fn23713(m, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fk
	ca = aA
	cb = c + 3020
	goto u
br:
	az = c + 56
	b8 = 8414229
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	m.StepsLeft = b - 1
	fj = Fn23713(m, b8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fj
	ca = az
	cb = c + 60
	goto u
bu:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+3004))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fA
	goto bv
bm:
	m.StepsLeft = b - 1
	Fn15818(m, ax)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto bn
bo:
	if base.B2i32(ce != 17)|base.B2i32(au < 4) == 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn15975(m, c+120)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dx = 0
	bj = J
	goto bb
bw:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	goto bx
bp:
	cf = K
	goto bq
an:
	s = c + 120
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(s))) = c + 129
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ch
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(ch)
	if uint32(T+59) < 8 {
		goto by
	}
	ci = 10
bz:
	m.StepsLeft = b - 1
	Fn15563(m, s, ci, l5)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fL = Fn15561(m, s, 112, l5)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if uint32(T+59) < 8 {
		goto bA
	}
	cj = -30
bB:
	m.StepsLeft = b - 1
	Fn15563(m, s, cj+T, l5)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+1572)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+1568)) = fP
	j8 = *(*int64)(unsafe.Add(a, uint32(c)+1568))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j8
	aD = c + 864
	m.StepsLeft = b - 1
	Fn17424(m, aD, c+24, l1, l2, l5)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fR = Fn15615(m, c+1576, aD)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fT = Fn15607(m, aD)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 30
	m.StepsLeft = b - 1
	Fn15975(m, s)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto ao
by:
	ci = 1024
	goto bz
bA:
	cj = 60
	goto bB
ap:
	f2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 11519572
	if aC == 0 {
		goto bC
	}
bD:
	if av == 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	co = Fn15943(m, c+188, l1)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17421(m, c+800, co, 8503013, l5)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gl = Fn15938(m, co)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+808))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(c)+804)))
	if aH < 0 {
		goto bG
	}
	cp = aH >> 5
bH:
	if cp == 1 {
		goto bI
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+644)))
	if gs&1 == 0 {
		goto e
	}
	aI = c + 800
v:
	m.StepsLeft = b - 1
	gt = Fn15613(m, bv, aI)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	gv = Fn15607(m, c+800)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gx = Fn15607(m, c+120)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto aq
bC:
	aF = c + 800
	m.StepsLeft = b - 1
	cm = Fn15943(m, c+596, l1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17425(m, aF, cm, 8410560, ck, 0, l5)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f5 = Fn15615(m, y, aF)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f7 = Fn15607(m, aF)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f9 = Fn15938(m, cm)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto bD
bE:
	aG = c + 800
	m.StepsLeft = b - 1
	cn = Fn15943(m, c+392, l1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17425(m, aG, cn, 8537298, c+864, 0, l5)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gd = Fn15615(m, y, aG)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gf = Fn15607(m, aG)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gh = Fn15938(m, cn)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bF
bG:
	cp = gn
	goto bH
bI:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+816))
	if aH&2 != 0 {
		goto bJ
	}
	cq = gp
bK:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	switch gq - 48 {
	case 0:
		goto bL
	case 1:
	default:
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == gr-1 {
		aI = y
		goto v
	}
	goto e
bL:
	if u == 0 {
		aI = y
		goto v
	}
	goto e
bJ:
	cq = c + 806
	goto bK
bM:
	ae = dv
	af = bi
	goto g
w:
	du = -64
	dv = 1
	dw = aK + dv
	if dw != 8 {
		n = n - du
		aJ = aJ - du
		aK = dw
		U = U + 4
		C = bi
		goto ar
	}
	goto bM
as:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gA&1 != 0 {
		bi = C
		goto w
	}
	m.StepsLeft = b - 1
	aL = Fn15601(m, c+120, n)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if gC&1 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	gD = Fn15613(m, aL, l4+320)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if gF&1 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
x:
	m.StepsLeft = b - 1
	gG = Fn15615(m, n, aL)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gI = Fn15607(m, aL)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cs = 0
	gK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cs < gK {
		ae = cs
		af = C
		goto g
	}
	goto at
au:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch gM - 100 {
	case 0:
		goto bN
	default:
	case 3:
		goto bO
	case 12:
		goto bP
	}
c:
	m.StepsLeft = b - 1
	gS = Fn17036(m, l, l5)
	a = m.M
	b = m.StepsLeft
	V = gS
h:
	ct = V
	goto av
bP:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if gP != 101 {
		goto c
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if gQ != 114 {
		goto c
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if gR != 0 {
		goto c
	}
	V = 9
	goto h
bO:
	m.StepsLeft = b - 1
	gO = Fn23706(m, l+1, 8548373)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		goto c
	}
	V = 10
	goto h
bN:
	m.StepsLeft = b - 1
	gN = Fn23706(m, l+1, 8610615)
	a = m.M
	b = m.StepsLeft
	if gN != 0 {
		goto c
	}
	V = 8
	goto h
aw:
	aS = 0
	goto r
ax:
	W = gY
	goto ay
az:
	aQ = cw
	goto aA
aB:
	X = aO
	goto aC
aD:
	aS = 0
	goto r
aE:
	cB = d + 6
	goto aF
aG:
	w = gX
	goto aH
aI:
	aU = g1
	goto aJ
y:
	m.StepsLeft = b - 1
	iO = Fn15607(m, c+800)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	bi = x
	goto w
bQ:
	iI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(iI)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 11519572
	bh = c + 120
	m.StepsLeft = b - 1
	Fn17380(m, c+2844, n, c+800, bh, l5)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn15613(m, n, bh)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iM = Fn15607(m, bh)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto y
b:
	m.StepsLeft = b - 1
	hQ = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(U)))
	if hS == 0 {
		goto bR
	}
	x = C
bS:
	if aC == 0 {
		goto bT
	}
bU:
	if av == 0 {
		goto bV
	}
bW:
	ir = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ds = int32(*(*int16)(unsafe.Add(a, uint32(cr))))
	if ds < 0 {
		goto bX
	}
	dt = ds >> 5
bY:
	if dt != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	is = Fn15613(m, n, c+800)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto y
z:
	E = dj
	F = 2
	goto b
bZ:
	bc = c + 800
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if hL&1 != 0 {
		goto b0
	}
b1:
	bd = 0
	hN = *(*int32)(unsafe.Add(a, uint32(c)+808))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(c)+804)))
	if dg < bd {
		goto b2
	}
	dh = dg >> 5
b3:
	di = 3
	m.StepsLeft = b - 1
	hO = Fn15643(m, bc, bd, dh, d, di, w-di)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dj = bd
	goto z
aK:
	if 4 <= uint32(aU) {
		goto b4
	}
	e = 65535
b5:
	if uint32(e) <= 55295 {
		goto b6
	}
	if uint32(e) <= 65535 {
		goto b7
	}
	if 1114111 < uint32(e) {
		Y = 4876
		goto i
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[26]))))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+g6<<1)+uint32(_consts[27]))))
	Y = e&31 + g7<<2
i:
	cG = 1
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(cG)%32))+uint32(_consts[27]))))
	if int32(base.Ui32(int32(28672))>>(uint(g8)%32))&cG == 0 {
		goto bZ
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(c)+124)))
	if aV < 0 {
		goto b8
	}
	cH = aV >> 5
b9:
	if 4 <= uint32(cH) {
		goto ca
	}
	cJ = 65535
cb:
	aW = c + 800
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if hc&1 != 0 {
		goto cc
	}
cd:
	cK = 0
	he = *(*int32)(unsafe.Add(a, uint32(c)+808))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(c)+804)))
	if cL < cK {
		goto ce
	}
	cM = cL >> 5
cf:
	cN = 4
	m.StepsLeft = b - 1
	hf = Fn15643(m, aW, cK, cM, d, cN, w-cN)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dj = cJ
	goto z
b4:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aT&2 != 0 {
		goto cg
	}
	cE = g2 + 6
ch:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	e = g3
	goto b5
cg:
	cE = bI
	goto ch
b6:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[27]))))
	Y = e&31 + g4<<2
	goto i
b7:
	if uint32(e) < 56320 {
		goto ci
	}
	cF = 0
cj:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+cF)+uint32(_consts[27]))))
	Y = e&31 + g5<<2
	goto i
ci:
	cF = 640
	goto cj
b8:
	cH = g9
	goto b9
ca:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aV&2 != 0 {
		goto ck
	}
	cI = ha + 6
cl:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	cJ = hb
	goto cb
ck:
	cI = bI
	goto cl
cc:
	hd = 2
	*(*uint16)(unsafe.Add(a, uint32(aW)+4)) = uint16(hd)
	goto cd
ce:
	cM = he
	goto cf
aL:
	a1 = 0
	goto t
aM:
	aa = hh
	goto aN
aO:
	cP = aX
	goto aP
aQ:
	aZ = cP
	goto aR
aS:
	ab = Z
	goto aT
aU:
	a1 = 0
	goto t
aV:
	cU = d + 6
	goto aW
aX:
	D = w - 4
	hk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+124)))
	if a2 < 0 {
		goto cm
	}
	cW = a2 >> 5
cn:
	if uint32(D) < uint32(cW) {
		goto co
	}
	f = 65535
cp:
	if uint32(f) <= 55295 {
		goto cq
	}
	if uint32(f) <= 65535 {
		goto cr
	}
	if 1114111 < uint32(f) {
		ac = 4876
		goto j
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[26]))))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+hp<<1)+uint32(_consts[27]))))
	ac = f&31 + hq<<2
j:
	cZ = 1
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(cZ)%32))+uint32(_consts[27]))))
	if int32(base.Ui32(int32(28672))>>(uint(hr)%32))&cZ != 0 {
		goto cs
	}
	a5 = c + 800
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if hA&1 != 0 {
		goto ct
	}
cu:
	a6 = 0
	hC = *(*int32)(unsafe.Add(a, uint32(c)+808))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+804)))
	if c6 < a6 {
		goto cv
	}
	c7 = c6 >> 5
cw:
	m.StepsLeft = b - 1
	hD = Fn15643(m, a5, a6, c7, d, 0, w-3)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	E = a6
	F = 4
	goto b
cm:
	cW = hk
	goto cn
co:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if a2&2 != 0 {
		goto cx
	}
	cX = hl
cy:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1+cX))))
	f = hm
	goto cp
cx:
	cX = bH
	goto cy
cq:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[27]))))
	ac = f&31 + hn<<2
	goto j
cr:
	if uint32(f) < 56320 {
		goto cz
	}
	cY = 0
cA:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+cY)+uint32(_consts[27]))))
	ac = f&31 + ho<<2
	goto j
cz:
	cY = 640
	goto cA
cs:
	a3 = c + 800
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if hs&1 != 0 {
		goto cB
	}
cC:
	c0 = 0
	hu = *(*int32)(unsafe.Add(a, uint32(c)+808))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+804)))
	if c1 < c0 {
		goto cD
	}
	c2 = c1 >> 5
cE:
	m.StepsLeft = b - 1
	hv = Fn15643(m, a3, c0, c2, d, 0, D)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	c3 = 4
	hx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+124)))
	if a4 < 0 {
		goto cF
	}
	c4 = a4 >> 5
cG:
	if uint32(c4) <= uint32(D) {
		E = 65535
		F = c3
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if a4&2 != 0 {
		goto cH
	}
	c5 = hy
cI:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1+c5))))
	E = hz
	F = c3
	goto b
cB:
	ht = 2
	*(*uint16)(unsafe.Add(a, uint32(a3)+4)) = uint16(ht)
	goto cC
cD:
	c2 = hu
	goto cE
cF:
	c4 = hx
	goto cG
cH:
	c5 = bH
	goto cI
ct:
	hB = 2
	*(*uint16)(unsafe.Add(a, uint32(a5)+4)) = uint16(hB)
	goto cu
cv:
	c7 = hC
	goto cw
aZ:
	ba = d + 6
	goto a0
a1:
	ad = hG
	goto a2
a3:
	bb = a7
	goto a4
a5:
	da = a8
	goto a6
a7:
	dc = da
	goto a8
a9:
	de = (dd - ba) >> 1
	goto ba
b0:
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(bc)+4)) = uint16(hM)
	goto b1
b2:
	dh = hN
	goto b3
bR:
	*(*int32)(unsafe.Add(a, uint32(U))) = F
	x = E
	goto bS
cJ:
	m.StepsLeft = b - 1
	iC = Fn15607(m, c+56)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iE = Fn17376(m, c+120)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	G = x
	goto d
cK:
	m.StepsLeft = b - 1
	iy = Fn15607(m, c+56)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iA = Fn17376(m, c+120)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	G = x
	goto d
cL:
	m.StepsLeft = b - 1
	iw = Fn17376(m, c+120)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	G = x
	goto d
cM:
	m.StepsLeft = b - 1
	iu = Fn17376(m, c+120)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	G = x
	goto d
bT:
	hT = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(hT)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 11519572
	dk = 1
	m.StepsLeft = b - 1
	Fn17377(m, c+120, c+1576, dk, dk, l5)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hV {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 11519572
	dl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(dl)
	hW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hW == dl {
		goto cN
	}
cO:
	dm = c + 120
	dn = c + 800
	be = c + 56
	m.StepsLeft = b - 1
	Fn17378(m, dm, dn, be, l5)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hZ {
		goto cK
	}
	m.StepsLeft = b - 1
	h0 = Fn15613(m, dn, be)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h2 = Fn15607(m, be)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h4 = Fn17376(m, dm)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto bU
cN:
	m.StepsLeft = b - 1
	Fn17383(m, c+800, l1)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto cO
bV:
	m.StepsLeft = b - 1
	bf = Fn15601(m, c+56, c+1648+cu)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if h7&1 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	h8 = Fn15613(m, bf, aj)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if ia&1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
A:
	ib = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(ib)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 11519572
	do = 1
	m.StepsLeft = b - 1
	Fn17377(m, c+120, bf, do, do, l5)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	id = Fn15607(m, bf)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ig {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 11519572
	dp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(dp)
	ih = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ih == dp {
		goto cP
	}
cQ:
	dq = c + 120
	dr = c + 800
	bg = c + 56
	m.StepsLeft = b - 1
	Fn17378(m, dq, dr, bg, l5)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ik {
		goto cJ
	}
	m.StepsLeft = b - 1
	il = Fn15613(m, dr, bg)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	in = Fn15607(m, bg)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ip = Fn17376(m, dq)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto bW
cP:
	m.StepsLeft = b - 1
	Fn17383(m, c+800, l1)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto cQ
bX:
	dt = ir
	goto bY
O:
	if dA != 0 {
		goto cR
	}
B:
	m.StepsLeft = b - 1
	jR = Fn15588(m, r, 43720636, 0, 3)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43720636
	goto l
N:
	jD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1652)) = uint16(jD)
	*(*int32)(unsafe.Add(a, uint32(c)+1648)) = 11519572
	dB = c + 1648
	m.StepsLeft = b - 1
	jE = Fn15588(m, dB, 43720636, 0, 3)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43720636
	if dA != 0 {
		goto cS
	}
cT:
	bl = c + 1648
	dC = 0
	jI = *(*int32)(unsafe.Add(a, uint32(r+8)))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(r+4))))
	if dD < dC {
		goto cU
	}
	dE = dD >> 5
cV:
	m.StepsLeft = b - 1
	jJ = Fn15645(m, bl, r, dC, dE)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jL = Fn15613(m, r, bl)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jN = Fn15607(m, bl)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto l
cS:
	*(*uint16)(unsafe.Add(a, uint32(c)+864)) = uint16(ag)
	m.StepsLeft = b - 1
	jG = Fn15588(m, dB, c+864, 0, 1)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto cT
cU:
	dE = jI
	goto cV
cR:
	*(*uint16)(unsafe.Add(a, uint32(c)+1648)) = uint16(ag)
	m.StepsLeft = b - 1
	jP = Fn15588(m, r, c+1648, 0, 1)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn17635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var cM, e1, j, ap, cN, cO, c, C, cP, e2, e3, cQ, f, e4, L, e5 int32
	var e6, ay, T, N, O, g, D, aq, z, U, bd, cR, cS, be, cT, cU int32
	var bf, aV, cV, bq, cW, e7, br, al, az, ar, bs, bg, aW, aX, cX, e8 int32
	var bt, bu, bv, cY, cZ, c0, c1, c2, c3, c4, e, V, am, an, c5, as int32
	var at, au, e9, c6, fa, fb, fc, fd, fe, ff, fg, fh, G, c7, c8, bw int32
	var aA, fi, c9, bx, da, by, aY, bz, fj, db, bA, fk, dc, aa, dd, de int32
	var bB, W, df, dg, bC, dh, di, bD, bE, bh, dj, bF, aB, fl, dk, bG int32
	var aZ, bH, dl, bI, fm, dm, bJ, fn, dn, aC, aD, aE, aF, bi, bj, do int32
	var bK, bL, av, P, x, fo, fp, fq, fr, fs, ft, fu, fv, H, fw, dp int32
	var dq, bM, aG, fx, dr, bN, ds, bO, a0, bP, fy, dt, bQ, fz, du, fA int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, Q, ab, dF, a1, dG, bR int32
	var dH, bS, aH, fB, dI, bT, dJ, bU, a2, bV, fC, dK, bW, fD, dL, dM int32
	var dN, dO, ao, I, bX, l, k, A, B, bk, E, r, d, dP, fE, bY int32
	var a3, a4, R, s, dQ, fF, bZ, b0, b1, b2, dR, b3, dS, dT, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, J, dU, dV, b4, aI, fO, dW, b5, dX, b6 int32
	var a5, b7, fP, dY, b8, fQ, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, S, ac, ea, a6, eb, b9, ec, ca, aJ, fR, ed, cb, ee, cc, a7 int32
	var cd, fS, ef, ce, fT, eg, fU, eh, ei, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, F, a8, a9, ej, cf, aK, f3, ek, cg, el, ch, ba, ci, f4, em int32
	var cj, f5, en, f6, f7, f8, f9, ga, gb, gc, gd, eo, X, ep, ge, ad int32
	var eq, er, ck, Y, es, cl, et, eu, cm, cn, bl, ev, co, aL, gf, ew int32
	var cp, bb, cq, ex, cr, gg, ey, cs, gh, ez, gi, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, h, t, i int32
	var n, u, y, o, v, q, w, p, gj, ct, gk, cu, eS, gl, gm, cv int32
	var cw, gn, bm, bn, eT, gp, eU, eV, aw, K, Z, aM, cx, bc, aN, bo int32
	var aO, cy, cz, gq, cA, gr, cB, gs, eW, ax, eX, bp, gt, gu, gv, gw int32
	var eY, cC, cD, eZ, e0, cE, cF, cG, cH, cI, cJ, cK, cL, ae, af, ag int32
	var ah, ai, aj, ak, aP, aQ, aR, aS, aT, aU int32
	cM = 0
	e1 = m.G0
	j = e1 - 16
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if cN != 0 {
		goto L
	}
	cO = cM
M:
	c = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	C = c + 32
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	e2 = *(*int32)(unsafe.Add(a, uint32(C+cP<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c + 76
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	ay = cN
	T = e5
	N = cQ
	O = e4
	g = cP
	D = e2
	aq = cO
	z = e6
	U = e3 - cQ
	bd = cM
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = 0
	cS = base.B2i32(ay != cR) & base.B2i32(cR < U)
	if z != 0 {
		goto O
	}
	if cS == 0 {
		goto P
	}
	aC = ay
	aD = T
	aE = N
	aF = O
	bi = aq
	bj = U
	do = bd
Q:
	if uint32(L) <= uint32(aD) {
		goto R
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bK&64512 != 56320 {
		goto S
	}
	bL = do + 1
	av = aD + 2
	P = aC<<10 + bK
	x = P - 56613888
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(x-fo) < 128 {
		H = 0
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(x-fp) < 128 {
		H = 1
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(x-fq) < 128 {
		H = 2
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(x-fr) < 128 {
		H = 3
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(x-fs) < 128 {
		H = 4
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(x-ft) < 128 {
		H = 5
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(x-fu) < 128 {
		H = 6
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(x-fv) {
		goto t
	}
	H = 7
g:
	if uint32(av) < uint32(L) {
		goto T
	}
U:
	dp = *(*int32)(unsafe.Add(a, uint32(C+H<<2)))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bM = dq
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM <= 0 {
		goto W
	}
	aG = bM - 1
X:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+aG))))
	if fx != H {
		bM = aG
		goto V
	}
	dr = aG + 1
	if dr != 8 {
		goto Y
	}
	bN = 0
Z:
	if dq != bN {
		goto aa
	}
	du = aG
ab:
	*(*uint8)(unsafe.Add(a, uint32(du+f))) = uint8(H)
	h = x - dp | H<<8 | 57472
	t = av
	i = aE
	n = aF
	u = H
	y = dp
	o = bi
	v = 1
	q = bj
	w = bL
	p = 2
a:
	if uint32(q) < uint32(p) {
		goto ac
	}
	if n == 0 {
		goto ad
	}
	switch p - 3 {
	case 0:
		cv = i
		cw = n
		goto u
	case 1:
		goto ae
	default:
		bm = i
		bn = n
	}
af:
	eT = 8
	gp = int32(uint32(h) >> (uint(eT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	*(*uint8)(unsafe.Add(a, uint32(bm)+1)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = o
	eU = bm
	eV = bn + eT
ag:
	ay = 0
	T = t
	N = eU + 2
	O = eV
	g = u
	D = y
	aq = w
	z = v
	U = q - p
	bd = w
	goto N
L:
	cO = -1
	goto M
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	m.G0 = j + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	aP = ae
	aQ = af
	aR = ag
	aS = ah
	aT = ai
	aU = aj
	goto l
n:
	ae = 0
	af = cG
	ag = cH
	ah = cL
	ai = cI
	aj = cJ
	ak = cK
	goto b
ah:
	cy = ap + 76
	cz = cx - bo
	switch cz - 1 {
	case 0:
		eW = cy
		goto v
	case 1:
		cB = cy
		goto w
	case 2:
		cA = cy
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*uint8)(unsafe.Add(a, uint32(ap)+63)) = uint8(cz)
	ax = int32(uint32(aw) >> (uint(cz<<3) % 32))
	eX = 0
	bp = 15
	switch bo - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
		ae = eX
		af = aO
		ag = K
		ah = Z
		ai = aM
		aj = aN
		ak = bp
		goto b
	}
o:
	goto ah
y:
	h = eK
	t = eL
	i = eM
	n = eN
	u = g
	y = D
	o = eO
	v = eP
	q = eQ
	w = eR
	p = 2
	goto a
p:
	h = d | 917504
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 3
	goto a
z:
	h = eD
	t = eE
	i = eF
	n = eG
	u = g
	y = D
	o = eH
	v = 0
	q = eI
	w = eJ
	p = 3
	goto a
A:
	h = eA
	t = V
	i = am
	n = an
	u = eB
	y = eC
	o = as
	v = 1
	q = at
	w = au
	p = 2
	goto a
B:
	ao = ay
	I = T
	bX = dO
	l = N
	k = O
	A = aq
	B = U
	bk = bd
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX == 0 {
		goto an
	}
	if uint32(L) <= uint32(I) {
		aP = ao
		aQ = I
		aR = l
		aS = k
		aT = g
		aU = z
		goto l
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bY&64512 != 56320 {
		goto ao
	}
	a3 = bk + 1
	a4 = I + 2
	R = ao<<10 + bY
	s = R - 56613888
	dQ = s - D
	if 127 < uint32(dQ) {
		goto ap
	}
	fF = dQ | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fF)
	if k == 0 {
		b1 = a4
		b2 = a3
		goto q
	}
	bZ = a4
	b0 = a3
D:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	dR = k + 4
	b3 = b0
	dS = bZ
aq:
	dT = 1
	ao = 0
	I = dS
	bX = 0
	l = l + dT
	k = dR
	A = b3
	B = B - dT
	bk = b3
	goto C
ar:
	dO = 1
	goto B
O:
	if cS != 0 {
		goto ar
	}
	dO = 0
	goto B
as:
	ae = e
	af = V
	ag = am
	ah = an
	ai = g
	aj = 0
	ak = 12
	goto b
at:
	dN = 2
	aw = aX
	K = aW + dN
	Z = al
	aM = g
	cx = dN
	bc = ar
	aN = 0
	bo = bq
	aO = bg + 4
	goto o
au:
	dM = 2
	cG = bg + dM
	cH = aW + dM
	cI = g
	cJ = 0
	cK = cT
	cL = al
	goto n
av:
	eD = e | 15728640
	eE = V
	eF = am
	eG = an
	eH = as
	eI = at
	eJ = au
	goto z
P:
	if uint32(L) <= uint32(T) {
		goto aw
	}
	be = 0
	cT = 15
	if U <= be {
		ae = ay
		af = T
		ag = N
		ah = O
		ai = g
		aj = be
		ak = cT
		goto b
	}
	cU = bd + 1
	bf = T + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	cV = aV - 13312
	if 41983 < uint32(cV) {
		goto ax
	}
	bq = 1
	if U == bq {
		goto ay
	}
	cW = 8
	e7 = aV<<(uint(cW)%32) | int32(uint32(aV)>>(uint(cW)%32))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(e7)
	if O != 0 {
		goto az
	}
	br = 0
aA:
	if uint32(L) <= uint32(bf) {
		goto aB
	}
	al = br
	az = 0
	ar = cU
	bs = U
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = T + az
	aW = N + az
	if bs < 3 {
		goto au
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(bg+2))))
	cX = aX - 13312
	if 41983 < uint32(cX) {
		goto aD
	}
	if az == U-3 {
		goto at
	}
	e8 = int32(uint32(aX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aW+2))) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(aW+3))) = uint8(aX)
	if al != 0 {
		goto aE
	}
	bt = 0
aF:
	bu = 2
	bv = az + bu
	cY = T + bv
	if uint32(cY+bu) < uint32(L) {
		al = bt
		az = bv
		ar = ar + 1
		bs = bs - bu
		goto aC
	}
	cZ = 2
	c0 = bt
	c1 = N + bv + cZ
	c2 = 0
	c3 = cY + cZ
aG:
	aP = 0
	aQ = c3
	aR = c1
	aS = c0
	aT = g
	aU = c2
	goto l
aw:
	aP = ay
	aQ = T
	aR = N
	aS = O
	aT = g
	aU = 0
	goto l
ax:
	e = aV
	V = bf
	am = N
	an = O
	c5 = cV
	as = aq
	at = U
	au = cU
aH:
	if 48896 <= uint32(c5) {
		goto aI
	}
	if 57343 < uint32(e) {
		goto av
	}
	if e&1024 != 0 {
		goto as
	}
	aC = e
	aD = V
	aE = am
	aF = an
	bi = as
	bj = at
	do = au
	goto Q
ay:
	aw = aV
	K = N
	Z = O
	aM = g
	cx = 2
	bc = aq
	aN = be
	bo = bq
	aO = bf
	goto o
az:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	br = O + 8
	goto aA
aD:
	c4 = 2
	e = aX
	V = bg + 4
	am = aW + c4
	an = al
	c5 = cX
	as = ar
	at = U - az - c4
	au = ar + 1
	goto aH
aB:
	c0 = br
	c1 = N + 2
	c2 = be
	c3 = bf
	goto aG
aE:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(al))) = ar
	bt = al + 8
	goto aF
aI:
	if uint32(L) <= uint32(V) {
		goto aJ
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if !(41984 <= uint32((e9-13312)&65535)) {
		h = e
		t = V
		i = am
		n = an
		u = g
		y = D
		o = as
		v = 0
		q = at
		w = au
		p = 2
		goto a
	}
aJ:
	c6 = 65535
	if base.B2i32(25 < uint32((e&65503-65)&c6))&base.B2i32(10 <= uint32((e-48)&c6)) == 0 {
		goto aK
	}
	fa = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(e-fa) < 128 {
		G = 0
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(e-fb) < 128 {
		G = 1
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(e-fc) < 128 {
		G = 2
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e-fd) < 128 {
		G = 3
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(e-fe) < 128 {
		G = 4
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(e-ff) < 128 {
		G = 5
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(e-fg) < 128 {
		G = 6
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(e-fh) {
		goto aL
	}
	G = 7
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(C+G<<2)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bw = c8
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw <= 0 {
		goto aN
	}
	aA = bw - 1
aO:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f+aA))))
	if fi != G {
		bw = aA
		goto aM
	}
	c9 = aA + 1
	if c9 != 8 {
		goto aP
	}
	bx = 0
aQ:
	if c8 != bx {
		goto aR
	}
	dc = aA
aS:
	*(*uint8)(unsafe.Add(a, uint32(dc+f))) = uint8(G)
	eA = e - c7 | G<<8 | 57472
	eB = G
	eC = c7
	goto A
aK:
	eA = g&255<<8 + 57344 | e
	eB = g
	eC = D
	goto A
aL:
	aa = j + 12
	if uint32(e-192) <= 127 {
		goto aT
	}
	if uint32(e-592) < 128 {
		goto aU
	}
	if uint32(e-880) < 128 {
		goto aV
	}
	if uint32(e-1328) < 128 {
		goto aW
	}
	if uint32(e-12352) < 128 {
		goto aX
	}
	if uint32(e-12448) < 128 {
		goto aY
	}
	if uint32(e-65376) < 128 {
		goto aZ
	}
	dd = -1
	if uint32(e) < 128 {
		bB = dd
		goto E
	}
	de = 0
	if base.B2i32(base.B2i32(uint32(e-118784) < 12288)|base.B2i32(uint32(e) < 13312) == de)&base.B2i32(e&-16384 != 65536) == de {
		goto a0
	}
	if base.B2i32(e == 65279)|base.B2i32(8175 < uint32(e-57344)) != 0 {
		bB = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e & 65408
	bB = int32(uint32(e-44032) >> 7)
E:
	W = bB
c:
	if W < 0 {
		eK = e
		eL = V
		eM = am
		eN = an
		eO = as
		eP = 0
		eQ = at
		eR = au
		goto y
	}
	df = 1
	dg = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+dg))))
	dh = dg + df
	if dh&255 != 8 {
		goto a1
	}
	di = 0
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(di)
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(C+bC<<2))) = bD
	bE = base.I32_extend8_s(bC)
	bh = c + 76
	dj = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bF = dj
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF <= 0 {
		goto a4
	}
	aB = bF - 1
a5:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aB))))
	if fl != bE&255 {
		bF = aB
		goto a3
	}
	dk = aB + 1
	if dk != 8 {
		goto a6
	}
	bG = 0
a7:
	if dj != bG {
		goto a8
	}
	dn = aB
a9:
	*(*uint8)(unsafe.Add(a, uint32(dn+bh))) = uint8(bE)
	h = e - bD | (bC<<16 + 15204352 | W<<8) | 128
	t = V
	i = am
	n = an
	u = bE
	y = bD
	o = as
	v = df
	q = at
	w = au
	p = 3
	goto a
aN:
	aA = 7
	goto aO
aP:
	bx = c9
	goto aQ
aR:
	by = aA
	bz = bx
	da = by
	aY = bz
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f+aY))))
	*(*uint8)(unsafe.Add(a, uint32(da+f))) = uint8(fj)
	db = aY + 1
	if db != 8 {
		goto bb
	}
	bA = 0
bc:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bA != fk {
		by = aY
		bz = bA
		da = by
		aY = bz
		goto ba
	}
	dc = aY
	goto aS
bb:
	bA = db
	goto bc
aT:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 192
	W = 249
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 592
	W = 250
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 880
	W = 251
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1328
	W = 252
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12352
	W = 253
	goto c
aY:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12448
	W = 254
	goto c
aZ:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 65376
	W = 255
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(aa))) = e & 130944
	W = int32(uint32(e) >> 7)
	goto c
a1:
	di = dh
	goto a2
a4:
	aB = 7
	goto a5
a6:
	bG = dk
	goto a7
a8:
	bH = bG
	bI = aB
	aZ = bH
	dl = bI
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(dl+bh))) = uint8(fm)
	dm = aZ + 1
	if dm != 8 {
		goto be
	}
	bJ = 0
bf:
	fn = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bJ != fn {
		bH = bJ
		bI = aZ
		aZ = bH
		dl = bI
		goto bd
	}
	dn = aZ
	goto a9
be:
	bJ = dm
	goto bf
R:
	aP = aC
	aQ = aD
	aR = aE
	aS = aF
	aT = g
	aU = 0
	goto l
S:
	ae = aC
	af = aD
	ag = aE
	ah = aF
	ai = g
	aj = 0
	ak = 12
	goto b
t:
	if uint32(L) <= uint32(av) {
		goto m
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if fA != aC&65535 {
		goto m
	}
	if uint32(P-56614080) <= 127 {
		goto bg
	}
	if uint32(P-56614480) < 128 {
		goto bh
	}
	if uint32(P-56614768) < 128 {
		goto bi
	}
	if uint32(P-56615216) < 128 {
		goto bj
	}
	if uint32(P-56626240) < 128 {
		goto bk
	}
	if uint32(P-56626336) < 128 {
		goto bl
	}
	if uint32(P-56679264) < 128 {
		goto bm
	}
	if uint32(x) < 128 {
		goto m
	}
	dC = 0
	if base.B2i32(base.B2i32(uint32(P-56732672) < 12288)|base.B2i32(uint32(x) < 13312) == dC)&base.B2i32(x&-16384 != 65536) == dC {
		goto bn
	}
	if base.B2i32(x == 65279)|base.B2i32(8175 < uint32(P-56671232)) != 0 {
		goto m
	}
	dE = x & 65408
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dE
	Q = dE
	ab = int32(uint32(P-56657920) >> 7)
d:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+dF))))
	*(*int32)(unsafe.Add(a, uint32(C+a1<<2))) = Q
	dG = dF + 1
	if dG&255 != 8 {
		goto bo
	}
	bR = 0
bp:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(bR)
	dH = base.I32_extend8_s(bR)
	bS = dH
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS <= 0 {
		goto br
	}
	aH = bS - 1
bs:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if fB != a1 {
		bS = aH
		goto bq
	}
	dI = aH + 1
	if dI != 8 {
		goto bt
	}
	bT = 0
bu:
	if dH != bT {
		goto bv
	}
	dL = aH
bw:
	*(*uint8)(unsafe.Add(a, uint32(dL+f))) = uint8(a1)
	h = x - Q | (ab<<8 + 268304384 | a1<<21) | -251658112
	t = av
	i = aE
	n = aF
	u = a1
	y = Q
	o = bi
	v = 1
	q = bj
	w = bL
	p = 4
	goto a
T:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if uint32((fw-13312)&65535) < 41984 {
		goto t
	}
	goto U
W:
	aG = 7
	goto X
Y:
	bN = dr
	goto Z
aa:
	bO = aG
	bP = bN
	ds = bO
	a0 = bP
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint8)(unsafe.Add(a, uint32(ds+f))) = uint8(fy)
	dt = a0 + 1
	if dt != 8 {
		goto by
	}
	bQ = 0
bz:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bQ != fz {
		bO = a0
		bP = bQ
		ds = bO
		a0 = bP
		goto bx
	}
	du = a0
	goto ab
by:
	bQ = dt
	goto bz
m:
	h = aC<<16 | bK
	t = av
	i = aE
	n = aF
	u = g
	y = D
	o = bi
	v = 0
	q = bj
	w = bL
	p = 4
	goto a
bg:
	dv = 192
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dv
	Q = dv
	ab = 249
	goto d
bh:
	dw = 592
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dw
	Q = dw
	ab = 250
	goto d
bi:
	dx = 880
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dx
	Q = dx
	ab = 251
	goto d
bj:
	dy = 1328
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dy
	Q = dy
	ab = 252
	goto d
bk:
	dz = 12352
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dz
	Q = dz
	ab = 253
	goto d
bl:
	dA = 12448
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dA
	Q = dA
	ab = 254
	goto d
bm:
	dB = 65376
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dB
	Q = dB
	ab = 255
	goto d
bn:
	dD = x & 130944
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dD
	Q = dD
	ab = int32(uint32(x) >> 7)
	goto d
bo:
	bR = dG
	goto bp
br:
	aH = 7
	goto bs
bt:
	bT = dI
	goto bu
bv:
	bU = aH
	bV = bT
	dJ = bU
	a2 = bV
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a2))))
	*(*uint8)(unsafe.Add(a, uint32(dJ+f))) = uint8(fC)
	dK = a2 + 1
	if dK != 8 {
		goto bB
	}
	bW = 0
bC:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bW != fD {
		bU = a2
		bV = bW
		dJ = bU
		a2 = bV
		goto bA
	}
	dL = a2
	goto bw
bB:
	bW = dK
	goto bC
bD:
	ae = d
	af = r
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 12
	goto b
bE:
	if uint32(d) <= 159 {
		goto bF
	}
	if base.B2i32(d == 65279)|base.B2i32(65520 <= uint32(d)) != 0 {
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(d-fV) < 128 {
		F = 0
		goto i
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(d-fW) < 128 {
		F = 1
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(d-fX) < 128 {
		F = 2
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(d-fY) < 128 {
		F = 3
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(d-fZ) < 128 {
		F = 4
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(d-f0) < 128 {
		F = 5
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(d-f1) < 128 {
		F = 6
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(d-f2) {
		goto bG
	}
	F = 7
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(C+F<<2)))
	if uint32(L) <= uint32(r) {
		goto r
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(a8+127) < uint32(a9) {
		goto s
	}
	if uint32(a8) <= uint32(a9) {
		goto r
	}
	if 127 < uint32(a9) {
		goto s
	}
	if 31 < uint32(a9) {
		goto r
	}
	if int32(1)<<(uint(a9)%32)&9729 == 0 {
		goto s
	}
r:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	cf = ej
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf <= 0 {
		goto bI
	}
	aK = cf - 1
bJ:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aK))))
	if f3 != F {
		cf = aK
		goto bH
	}
	ek = aK + 1
	if ek != 8 {
		goto bK
	}
	cg = 0
bL:
	if ej != cg {
		goto bM
	}
	en = aK
bN:
	*(*uint8)(unsafe.Add(a, uint32(en+f))) = uint8(F)
	h = d - a8 | F<<8 | 4224
	t = r
	i = l
	n = k
	u = F
	y = a8
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
ap:
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(s-fG) < 128 {
		J = 0
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(s-fH) < 128 {
		J = 1
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(s-fI) < 128 {
		J = 2
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(s-fJ) < 128 {
		J = 3
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(s-fK) < 128 {
		J = 4
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(s-fL) < 128 {
		J = 5
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(s-fM) < 128 {
		J = 6
		goto j
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(s-fN) {
		goto bO
	}
	J = 7
j:
	dU = *(*int32)(unsafe.Add(a, uint32(C+J<<2)))
	dV = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	b4 = dV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 <= 0 {
		goto bQ
	}
	aI = b4 - 1
bR:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f+aI))))
	if fO != J {
		b4 = aI
		goto bP
	}
	dW = aI + 1
	if dW != 8 {
		goto bS
	}
	b5 = 0
bT:
	if dV != b5 {
		goto bU
	}
	dZ = aI
bV:
	*(*uint8)(unsafe.Add(a, uint32(dZ+f))) = uint8(J)
	h = s - dU | J<<8 | 4224
	t = a4
	i = l
	n = k
	u = J
	y = dU
	o = A
	v = z
	q = B
	w = a3
	p = 2
	goto a
q:
	dR = 0
	b3 = b2
	dS = b1
	goto aq
an:
	if uint32(L) <= uint32(I) {
		aP = ao
		aQ = I
		aR = l
		aS = k
		aT = g
		aU = z
		goto l
	}
	if B <= 0 {
		goto bW
	}
	E = bk + 1
	r = I + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if 95 < uint32((d-32)&65535) {
		goto bX
	}
bY:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	if k == 0 {
		b1 = r
		b2 = E
		goto q
	}
	bZ = r
	b0 = E
	goto D
bW:
	ae = ao
	af = I
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 15
	goto b
bZ:
	dP = d - D
	if uint32(dP) <= 127 {
		goto b0
	}
	if d&63488 != 55296 {
		goto bE
	}
	if d&1024 != 0 {
		goto bD
	}
	ao = d
	I = r
	bX = 1
	bk = E
	goto C
b1:
	eK = d | 256
	eL = r
	eM = l
	eN = k
	eO = A
	eP = z
	eQ = B
	eR = E
	goto y
bX:
	if 31 < uint32(d) {
		goto bZ
	}
	if int32(1)<<(uint(d)%32)&9729 == 0 {
		goto b1
	}
	goto bY
b0:
	fE = dP | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fE)
	if k != 0 {
		bZ = r
		b0 = E
		goto D
	}
	b1 = r
	b2 = E
	goto q
ao:
	ae = ao
	af = I
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 12
	goto b
bO:
	if uint32(R-56614080) <= 127 {
		goto b2
	}
	if uint32(R-56614480) < 128 {
		goto b3
	}
	if uint32(R-56614768) < 128 {
		goto b4
	}
	if uint32(R-56615216) < 128 {
		goto b5
	}
	if uint32(R-56626240) < 128 {
		goto b6
	}
	if uint32(R-56626336) < 128 {
		goto b7
	}
	if uint32(R-56679264) < 128 {
		goto b8
	}
	if uint32(s) < 128 {
		goto F
	}
	d7 = 0
	if base.B2i32(base.B2i32(uint32(R-56732672) < 12288)|base.B2i32(uint32(s) < 13312) == d7)&base.B2i32(s&-16384 != 65536) == d7 {
		goto b9
	}
	if base.B2i32(s == 65279)|base.B2i32(8175 < uint32(R-56671232)) != 0 {
		goto F
	}
	d9 = s & 65408
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d9
	S = d9
	ac = int32(uint32(R-56657920) >> 7)
e:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ea))))
	*(*int32)(unsafe.Add(a, uint32(C+a6<<2))) = S
	eb = ea + 1
	if eb&255 != 8 {
		goto ca
	}
	b9 = 0
cb:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(b9)
	ec = base.I32_extend8_s(b9)
	ca = ec
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca <= 0 {
		goto cd
	}
	aJ = ca - 1
ce:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	if fR != a6 {
		ca = aJ
		goto cc
	}
	ed = aJ + 1
	if ed != 8 {
		goto cf
	}
	cb = 0
cg:
	if ec != cb {
		goto ch
	}
	eg = aJ
ci:
	*(*uint8)(unsafe.Add(a, uint32(eg+f))) = uint8(a6)
	h = s - S | (ac<<8 - 131072 | a6<<21) | 184549504
	t = a4
	i = l
	n = k
	u = a6
	y = S
	o = A
	v = z
	q = B
	w = a3
	p = 4
	goto a
bQ:
	aI = 7
	goto bR
bS:
	b5 = dW
	goto bT
bU:
	b6 = aI
	b7 = b5
	dX = b6
	a5 = b7
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f+a5))))
	*(*uint8)(unsafe.Add(a, uint32(dX+f))) = uint8(fP)
	dY = a5 + 1
	if dY != 8 {
		goto ck
	}
	b8 = 0
cl:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if b8 != fQ {
		b6 = a5
		b7 = b8
		dX = b6
		a5 = b7
		goto cj
	}
	dZ = a5
	goto bV
ck:
	b8 = dY
	goto cl
F:
	fU = 15
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fU)
	eh = 1
	if k != 0 {
		goto cm
	}
	ei = 0
cn:
	h = ao<<16 | bY
	t = a4
	i = l + eh
	n = ei
	u = g
	y = D
	o = A
	v = 0
	q = B - eh
	w = a3
	p = 4
	goto a
b2:
	d0 = 192
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d0
	S = d0
	ac = 249
	goto e
b3:
	d1 = 592
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d1
	S = d1
	ac = 250
	goto e
b4:
	d2 = 880
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d2
	S = d2
	ac = 251
	goto e
b5:
	d3 = 1328
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d3
	S = d3
	ac = 252
	goto e
b6:
	d4 = 12352
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d4
	S = d4
	ac = 253
	goto e
b7:
	d5 = 12448
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d5
	S = d5
	ac = 254
	goto e
b8:
	d6 = 65376
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d6
	S = d6
	ac = 255
	goto e
b9:
	d8 = s & 130944
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d8
	S = d8
	ac = int32(uint32(s) >> 7)
	goto e
ca:
	b9 = eb
	goto cb
cd:
	aJ = 7
	goto ce
cf:
	cb = ed
	goto cg
ch:
	cc = aJ
	cd = cb
	ee = cc
	a7 = cd
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(f+a7))))
	*(*uint8)(unsafe.Add(a, uint32(ee+f))) = uint8(fS)
	ef = a7 + 1
	if ef != 8 {
		goto cp
	}
	ce = 0
cq:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if ce != fT {
		cc = a7
		cd = ce
		ee = cc
		a7 = cd
		goto co
	}
	eg = a7
	goto ci
cp:
	ce = ef
	goto cq
cm:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	ei = k + 4
	goto cn
bF:
	h = d&127 | 512
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
bG:
	f6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(d-f6) < 128 {
		goto cr
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(d-f7) < 128 {
		goto cs
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(d-f8) < 128 {
		goto ct
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(d-f9) < 128 {
		goto cu
	}
	ga = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(d-ga) < 128 {
		goto cv
	}
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(d-gb) < 128 {
		goto cw
	}
	gc = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(d-gc) < 128 {
		goto cx
	}
	gd = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(d-gd) < 128 {
		goto cy
	}
	eo = -1
cz:
	X = eo
k:
	if 0 <= X {
		goto cA
	}
	ad = j + 12
	if uint32(d-192) <= 127 {
		goto cB
	}
	if uint32(d-592) < 128 {
		goto cC
	}
	if uint32(d-880) < 128 {
		goto cD
	}
	if uint32(d-1328) < 128 {
		goto cE
	}
	if uint32(d-12352) < 128 {
		goto cF
	}
	if uint32(d-12448) < 128 {
		goto cG
	}
	if uint32(d-65376) < 128 {
		goto cH
	}
	eq = -1
	if uint32(d) < 128 {
		ck = eq
		goto G
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(d-118784) < 12288)|base.B2i32(uint32(d) < 13312) == er)&base.B2i32(d&-16384 != 65536) == er {
		goto cI
	}
	if base.B2i32(d == 65279)|base.B2i32(8175 < uint32(d-57344)) != 0 {
		ck = eq
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d & 65408
	ck = int32(uint32(d-44032) >> 7)
G:
	Y = ck
f:
	if 0 <= Y {
		goto cJ
	}
	if 41983 < uint32((d-13312)&65535) {
		goto p
	}
	if uint32(r) < uint32(L) {
		goto cK
	}
cL:
	eD = d | 983040
	eE = r
	eF = l
	eG = k
	eH = A
	eI = B
	eJ = E
	goto z
s:
	h = F<<8 + 384 | (d - a8)
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
bI:
	aK = 7
	goto bJ
bK:
	cg = ek
	goto bL
bM:
	ch = aK
	ci = cg
	el = ch
	ba = ci
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ba))))
	*(*uint8)(unsafe.Add(a, uint32(el+f))) = uint8(f4)
	em = ba + 1
	if em != 8 {
		goto cN
	}
	cj = 0
cO:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if cj != f5 {
		ch = ba
		ci = cj
		el = ch
		ba = ci
		goto cM
	}
	en = ba
	goto bN
cN:
	cj = em
	goto cO
cr:
	X = 0
	goto k
cs:
	X = 1
	goto k
ct:
	X = 2
	goto k
cu:
	X = 3
	goto k
cv:
	X = 4
	goto k
cw:
	X = 5
	goto k
cx:
	X = 6
	goto k
cy:
	eo = 7
	goto cz
cA:
	ep = 2
	ge = *(*int32)(unsafe.Add(a, uint32(X<<(uint(ep)%32))+uint32(_consts[28])))
	h = X<<8 + 256 | (d - ge)
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = ep
	goto a
cB:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 192
	Y = 249
	goto f
cC:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 592
	Y = 250
	goto f
cD:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 880
	Y = 251
	goto f
cE:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1328
	Y = 252
	goto f
cF:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12352
	Y = 253
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12448
	Y = 254
	goto f
cH:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 65376
	Y = 255
	goto f
cI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = d & 130944
	Y = int32(uint32(d) >> 7)
	goto f
cJ:
	es = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+es))))
	et = es + 1
	if et&255 != 8 {
		goto cP
	}
	eu = 0
cQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(eu)
	cm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(C+cl<<2))) = cm
	cn = base.I32_extend8_s(cl)
	bl = c + 76
	ev = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	co = ev
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co <= 0 {
		goto cS
	}
	aL = co - 1
cT:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bl+aL))))
	if gf != cn&255 {
		co = aL
		goto cR
	}
	ew = aL + 1
	if ew != 8 {
		goto cU
	}
	cp = 0
cV:
	if ev != cp {
		goto cW
	}
	ez = aL
cX:
	*(*uint8)(unsafe.Add(a, uint32(ez+bl))) = uint8(cn)
	h = d - cm | (cl<<16 + 1572864 | Y<<8) | 128
	t = r
	i = l
	n = k
	u = cn
	y = cm
	o = A
	v = z
	q = B
	w = E
	p = 3
	goto a
cP:
	eu = et
	goto cQ
cS:
	aL = 7
	goto cT
cU:
	cp = ew
	goto cV
cW:
	cq = cp
	cr = aL
	bb = cq
	ex = cr
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bb))))
	*(*uint8)(unsafe.Add(a, uint32(ex+bl))) = uint8(gg)
	ey = bb + 1
	if ey != 8 {
		goto cZ
	}
	cs = 0
c0:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if cs != gh {
		cq = cs
		cr = bb
		bb = cq
		ex = cr
		goto cY
	}
	ez = bb
	goto cX
cZ:
	cs = ey
	goto c0
cK:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 41983 < uint32((gi-13312)&65535) {
		goto p
	}
	goto cL
ac:
	aw = h
	K = i
	Z = n
	aM = u
	cx = p
	bc = o
	aN = v
	bo = q
	aO = t
	goto o
ad:
	switch p - 3 {
	case 0:
		ct = i
		goto H
	case 1:
		goto c1
	default:
		cu = i
	}
c2:
	eS = 8
	gl = h<<(uint(eS)%32) | int32(uint32(h&65280)>>(uint(eS)%32))
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(gl)
	eU = cu
	eV = 0
	goto ag
H:
	gk = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(gk)
	cu = ct + 1
	goto c2
c1:
	gj = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gj)
	ct = i + 1
	goto H
u:
	gn = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(cw))) = o
	bm = cv + 1
	bn = cw + 4
	goto af
ae:
	gm = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gm)
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	cv = i + 1
	cw = n + 4
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(aw)
	goto aj
w:
	gs = int32(uint32(aw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(gs)
	eW = cB + 1
	goto v
x:
	gr = int32(uint32(aw) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(gr)
	cB = cA + 1
	goto w
ai:
	gq = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ap)+76)) = uint8(gq)
	cA = ap + 77
	goto x
I:
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(ax)
	cG = aO
	cH = cF + 1
	cI = aM
	cJ = aN
	cK = bp
	cL = 0
	goto n
J:
	*(*int32)(unsafe.Add(a, uint32(cE))) = bc
	ae = eX
	af = aO
	ag = e0
	ah = cE + 4
	ai = aM
	aj = aN
	ak = bp
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	eZ = K + 1
	if Z != 0 {
		e0 = eZ
		cE = Z
		goto J
	}
	cG = aO
	cH = eZ
	cI = aM
	cJ = aN
	cK = bp
	cL = 0
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(cD))) = bc
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(ax)
	e0 = cC + 1
	cE = cD + 4
	goto J
al:
	gw = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(gw)
	eY = K + 1
	if Z == 0 {
		cF = eY
		goto I
	}
	cC = eY
	cD = Z
	goto K
am:
	gt = int32(uint32(ax) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(gt)
	if Z != 0 {
		*(*int32)(unsafe.Add(a, uint32(Z))) = bc
		gv = int32(uint32(ax) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(gv)
		cC = K + 2
		cD = Z + 4
		goto K
	}
	gu = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(gu)
	cF = K + 2
	goto I
}
func Fn18280(m *base.Module, l0 int32) int32 {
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
	var dO, av, br, C, r, aw, bs, T, U, bt, bu, dP, dQ, dR, bv, dS int32
	var dT, bw, s, bx, by, dU, dV, dW, dX, bz, bA, ax, dY, dZ, bB, bC int32
	var d0, d1, ay, d2, d3, d4, bD, d5, bE, az, e, aA, aB, aC, V, D int32
	var bF, bG, bH, d6, n, d7, d8, d9, ea, eb, W, ec, bI, ed, bJ, bK int32
	var aD, bL, bM, ee, aE, bN, bO, ef, bP, eg, bQ, eh, X, ei, bR, bS int32
	var E, t, aF, bT, Y, Z, bU, bV, ej, ek, el, bW, em, en, bX, u int32
	var bY, bZ, eo, ep, eq, er, b0, b1, aG, es, et, b2, b3, eu, ev, aH int32
	var b4, ew, b5, aI, f, aJ, aK, aL, aa, F, b6, b7, b8, ex, o, ey int32
	var ez, eA, eB, eC, ab, eD, b9, eE, ca, cb, aM, cc, cd, eF, aN, ce int32
	var cf, eG, cg, eH, ch, eI, ac, eJ, aO, ci, G, v, aP, cj, ad, ae int32
	var ck, cl, eK, eL, eM, cm, eN, eO, cn, w, co, cp, eP, eQ, eR, eS int32
	var cq, cr, aQ, eT, eU, cs, ct, eV, eW, aR, cu, eX, cv, aS, g, aT int32
	var aU, aV, af, H, cw, cx, cy, eY, p, eZ, e0, e1, e2, e3, ag, e4 int32
	var cz, e5, cA, cB, aW, cC, cD, e6, aX, cE, cF, e7, cG, e8, cH, e9 int32
	var ah, fa, cI, cJ, I, x, aY, cK, ai, aj, cL, cM, fb, fc, fd, cN int32
	var fe, ff, cO, y, cP, cQ, fg, fh, fi, fj, cR, cS, aZ, fk, fl, cT int32
	var cU, fm, fn, a0, z, fo, cV, a1, fp, fq, fr, fs, cW, cX, a2, ft int32
	var q, fu, A, fv, fw, fx, cY, fy, fz, cZ, fA, fB, fC, c0, fD, fE int64
	var c1, fF, fG, c2, fH, fI, c3, fJ, fK, c4, fL, fM, c5, fN int64
	_, _ = d3, fr
	a3 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(c7)+23)))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = a3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	q = base.I64_extend_i32_s(h)
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	A = q - fu
	fv = int64(*(*int32)(unsafe.Add(a, uint32(l0)+508)))
	J = base.B2i32(0 <= A) & base.B2i32(A < fv)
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
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	bw = *(*int32)(unsafe.Add(a, uint32(dT+bt<<2)))
	if bw < 0 {
		s = B
		goto e
	}
	cV = U
	a1 = bw
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = a1
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(cV)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = fp
	m.StepsLeft = b
	return a1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = a2
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = ft
	m.StepsLeft = b
	return a2
f:
	m.StepsLeft = b - 1
	Fn18113(m, c, q)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fr = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fN = Fn18112(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = 0
	cW = base.I32_wrap_i64(fN)
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = cW
	m.StepsLeft = b
	return cW
c:
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+656)) = uint8(fo)
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = z
	m.StepsLeft = b
	return z
r:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cv = eX & 2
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
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	p = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(g) <= 65535 {
		goto ac
	}
	if base.B2i32(1114111 < uint32(g)) == 0 {
		goto ad
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ah = e9 - 1
g:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+eZ))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = fa + base.B2i32(uint32(K) <= uint32(cI))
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
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	cO = *(*int32)(unsafe.Add(a, uint32(ff+cL<<2)))
	if cO < 0 {
		y = H
		goto h
	}
	cX = aj
	a2 = cO
	goto q
u:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = ew & 2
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
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	o = *(*int32)(unsafe.Add(a, uint32(ex)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(f) <= 65535 {
		goto ai
	}
	if base.B2i32(1114111 < uint32(f)) == 0 {
		goto aj
	}
	eI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = eI - 1
i:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	aO = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ey+ac<<(uint(aO)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = eJ + base.B2i32(uint32(K) <= uint32(ci))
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
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	cn = *(*int32)(unsafe.Add(a, uint32(eO+ck<<2)))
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
	Fn18113(m, c, q)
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
	a6 = Fn18109(m, c)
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
	Fn18113(m, c, q)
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
	a8 = Fn18109(m, c)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = d5 & 2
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
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	n = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(e) <= 65535 {
		goto ar
	}
	if base.B2i32(1114111 < uint32(e)) == 0 {
		goto as
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = eh - 1
k:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(X+d7))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = ei + base.B2i32(uint32(K) <= uint32(bR))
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
	en = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	bX = *(*int32)(unsafe.Add(a, uint32(en+bU<<2)))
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
	Fn18113(m, c, q)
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
	ba = Fn18109(m, c)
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
	Fn18113(m, c, q)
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
	bc = Fn18109(m, c)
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
	Fn18113(m, c, q)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d3 = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fA = Fn18112(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = 0
	z = base.I32_wrap_i64(fA)
	goto b
G:
	goto av
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if dY <= ax {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(dZ+ax<<1))))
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
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = dS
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
	fx = m.T0[dR].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	cY = fx
aI:
	bv = base.I32_wrap_i64(cY)
	goto aG
aH:
	fw = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	cY = fw + base.I64_extend_i32_u(bu)
	goto aI
aC:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if by <= dU {
		goto aJ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+40))
	m.StepsLeft = b - 1
	fz = m.T0[dW].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = fz
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(dX+bx<<2))) = uint32(cZ)
	goto aD
aJ:
	fy = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	cZ = fy + base.I64_extend_i32_u(by)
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
	d0 = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ap = 1
	d = d0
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
	es = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if es <= aG {
		goto J
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(et+aG<<1))))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+int32(uint32(e)>>6)<<1))))
	X = e&63 + d9
	goto k
as:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ea <= e {
		goto aP
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if ec != 0 {
		goto aQ
	}
	bI = 2040
aR:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(W+e>>14<<1+bI))))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(W+int32(uint32(e)>>8)&62+ed<<1))))
	bK = bJ & 65535
	aD = int32(uint32(e) >> 4)
	bL = aD & 31
	if 0 <= bJ {
		goto aS
	}
	aE = 1
	bN = 2
	bO = W + bK&32767<<(uint(aE)%32) + aD&24<<(uint(aE)%32) + int32(uint32(bL)>>(uint(bN)%32))&6
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	bP = aD & 7 << (uint(aE) % 32)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bO+bP)+2)))
	bQ = ef<<(uint(bP+bN)%32)&196608 | eg
aT:
	X = bQ + e&15
	goto k
aP:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = eb - 2
	goto k
aQ:
	bI = 128
	goto aR
aS:
	bM = 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(W+bL<<(uint(bM)%32)+bK<<(uint(bM)%32)))))
	bQ = ee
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
	em = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = em
	u = bW
	goto l
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if bV <= ej {
		goto aZ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+40))
	m.StepsLeft = b - 1
	fC = m.T0[el].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = fC
a0:
	bW = base.I32_wrap_i64(c0)
	goto aY
aZ:
	fB = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c0 = fB + base.I64_extend_i32_u(bV)
	goto a0
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if bZ <= eo {
		goto a1
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	m.StepsLeft = b - 1
	fE = m.T0[eq].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = fE
a2:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(er+bY<<2))) = uint32(c1)
	goto aV
a1:
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c1 = fD + base.I64_extend_i32_u(bZ)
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
	eu = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	az = 1
	e = eu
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
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if eT <= aQ {
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(eU+aQ<<1))))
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
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+int32(uint32(f)>>6)<<1))))
	ac = f&63 + eA
	goto i
aj:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eB <= f {
		goto a7
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if eD != 0 {
		goto a8
	}
	b9 = 2040
a9:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(ab+f>>14<<1+b9))))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(ab+int32(uint32(f)>>8)&62+eE<<1))))
	cb = ca & 65535
	aM = int32(uint32(f) >> 4)
	cc = aM & 31
	if 0 <= ca {
		goto ba
	}
	aN = 1
	ce = 2
	cf = ab + cb&32767<<(uint(aN)%32) + aM&24<<(uint(aN)%32) + int32(uint32(cc)>>(uint(ce)%32))&6
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	cg = aM & 7 << (uint(aN) % 32)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cf+cg)+2)))
	ch = eG<<(uint(cg+ce)%32)&196608 | eH
bb:
	ac = ch + f&15
	goto i
a7:
	eC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = eC - 2
	goto i
a8:
	b9 = 128
	goto a9
ba:
	cd = 1
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ab+cc<<(uint(cd)%32)+cb<<(uint(cd)%32)))))
	ch = eF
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
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = eN
	w = cm
	goto j
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cl <= eK {
		goto bh
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+40))
	m.StepsLeft = b - 1
	fG = m.T0[eM].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = fG
bi:
	cm = base.I32_wrap_i64(c2)
	goto bg
bh:
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c2 = fF + base.I64_extend_i32_u(cl)
	goto bi
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cp <= eP {
		goto bj
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+40))
	m.StepsLeft = b - 1
	fI = m.T0[eR].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = fI
bk:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(eS+co<<2))) = uint32(c3)
	goto bd
bj:
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c3 = fH + base.I64_extend_i32_u(cp)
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
	eV = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	aI = 1
	f = eV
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
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if fk <= aZ {
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(fl+aZ<<1))))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0+int32(uint32(g)>>6)<<1))))
	ah = g&63 + e1
	goto g
ad:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if e2 <= g {
		goto bp
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if e4 != 0 {
		goto bq
	}
	cz = 2040
br:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+g>>14<<1+cz))))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(ag+int32(uint32(g)>>8)&62+e5<<1))))
	cB = cA & 65535
	aW = int32(uint32(g) >> 4)
	cC = aW & 31
	if 0 <= cA {
		goto bs
	}
	aX = 1
	cE = 2
	cF = ag + cB&32767<<(uint(aX)%32) + aW&24<<(uint(aX)%32) + int32(uint32(cC)>>(uint(cE)%32))&6
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	cG = aW & 7 << (uint(aX) % 32)
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cF+cG)+2)))
	cH = e7<<(uint(cG+cE)%32)&196608 | e8
bt:
	ah = cH + g&15
	goto g
bp:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ah = e3 - 2
	goto g
bq:
	cz = 128
	goto br
bs:
	cD = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+cC<<(uint(cD)%32)+cB<<(uint(cD)%32)))))
	cH = e6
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
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = fe
	y = cN
	goto h
bx:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cM <= fb {
		goto bz
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+40))
	m.StepsLeft = b - 1
	fK = m.T0[fd].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c4 = fK
bA:
	cN = base.I32_wrap_i64(c4)
	goto by
bz:
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c4 = fJ + base.I64_extend_i32_u(cM)
	goto bA
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cQ <= fg {
		goto bB
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+40))
	m.StepsLeft = b - 1
	fM = m.T0[fi].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = fM
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(fj+cP<<2))) = uint32(c5)
	goto bv
bB:
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c5 = fL + base.I64_extend_i32_u(cQ)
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
	fm = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	aS = 1
	g = fm
	aT = y
	aU = x
	aV = ai
	goto s
}
func Fn19440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn19441(m, l0, -1, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn19441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dO, k, ac, by, dP, i, g, bz, bA, bB, dQ, dR, dS, bC, dT int32
	var ad, dU, dV, dW, dX, dY, bD, dZ, S, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, bE, eb, ec, ed, j, ee, aF, ef, T, eg, eh, ei int32
	var aG, bF, bG, bH, bI, bJ, bK, aH, ej, ek, el, bL, em, bM, aI, aJ int32
	var bN, bO, bP, en, aK, bQ, aL, bR, eo, U, ep, l, bS, F, ae, eq int32
	var bT, bU, er, es, et, eu, G, af, bV, aM, ev, ew, ex, ey, ag, ez int32
	var V, bW, s, bX, ah, aN, bY, ai, bZ, b0, eA, eB, eC, eD, eE, eF int32
	var eG, eH, b1, eI, d, eJ, aj, e, aO, aP, n, eK, aQ, ak, eL, eM int32
	var eN, eO, b2, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, b3 int32
	var e1, c, e2, e3, e4, al, e5, e6, e7, e8, e9, fa, t, fb, C, fc int32
	var fd, aR, b4, aS, aT, aU, am, b5, aV, aW, b6, fe, ff, aX, b7, fg int32
	var H, fh, b8, fi, fj, fk, W, fl, fm, fn, fo, fp, an, b9, fq, fr int32
	var fs, ft, fu, fv, aY, fw, fx, aZ, ca, cb, cc, fy, fz, a0, a1, a2 int32
	var fA, h, cd, ce, cf, fB, cg, fC, fD, fE, fF, fG, X, ch, fH, fI int32
	var fJ, fK, fL, Y, fM, ci, Z, cj, fN, fO, ao, fP, ck, fQ, fR, ap int32
	var fS, fT, cl, fU, fV, a3, aq, a4, cm, a5, a6, a7, ar, cn, a8, a9 int32
	var as, D, fW, fX, aa, co, fY, fZ, f0, f1, f2, f3, cp, cq, ba, at int32
	var bb, bc, cr, cs, bd, ct, cu, cv, cw, cx, cy, f4, cz, cA, be, au int32
	var bf, bg, cB, cC, bh, cD, cE, cF, cG, cH, cI, f5, I, f6, cJ, f7 int32
	var f8, bi, f9, ga, gb, gc, gd, J, ge, gf, u, gg, bj, gh, av, cK int32
	var cL, gi, bk, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, cM, cN, K, gy, gz, cO, cP, gA, gB, q, gC, gD, gE, gF, cQ int32
	var gG, gH, gI, cR, cS, bl, gJ, gK, gL, gM, gN, gO, gP, cT, gQ, gR int32
	var gS, gT, gU, gV, r, gW, gX, gY, cU, gZ, g0, g1, cV, cW, bm, g2 int32
	var g3, g4, g5, g6, g7, g8, cX, o, L, g9, aw, ha, cY, cZ, hb, hc int32
	var hd, he, N, ax, c0, hf, c1, hg, hh, bn, c2, hi, O, hj, c3, hk int32
	var hl, hm, ab, hn, ho, hp, hq, hr, ay, c4, hs, ht, hu, hv, hw, hx int32
	var bo, hy, hz, c5, c6, c7, hA, hB, bp, hC, P, c8, hD, c9, hE, hF int32
	var da, hG, db, dc, hH, hI, dd, p, Q, hJ, az, hK, de, df, hL, hM int32
	var hN, hO, R, aA, dg, bq, br, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, dh, di, h2, h3, h4, dj, dk, v, h5, h6, h7, h8 int32
	var dl, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, dm, dn, bs, do, ik int32
	var il, im, in, w, io, ip, iq, ir, dp, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, dq, dr, bt, ds, iC, iD, iE, iF, dt, iG, aB, iH, iI int32
	var x, iJ, iK, iL, iM, iN, iO, bu, iP, iQ, du, iR, dv, iS, iT, iU int32
	var dw, iV, iW, iX, iY, dx, iZ, i0, i1, i2, dy, i3, bv, dz, i4, y int32
	var i5, z, f, i6, i7, dA, dB, aC, i8, dC, i9, dD, aD, ja, jb, jc int32
	var jd, dE, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, jt, ju, bw, jv, jw, jx, jy, jz, A, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, bx, jM, jN, dF, jO, dG, jP, jQ, jR, dH int32
	var jS, jT, jU, jV, dI, jW, jX, jY, jZ, E int32
	var dJ, aE, dK, dL, dM, j0, dN int64
	var j1, j2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, dX, d3, ew, eN, eR, eV, eZ, fj, ft, gk, gm, gp, gu, gw, hl
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hR, hT, hX, hZ, h2, iH, iJ, jc, jg, jk, jo, jC
	B = 0
	dO = m.G0
	k = dO - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	if l1 == -1 {
		goto q
	}
	ac = l1 - 4
	if ac&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	by = Fn15493(m, 696)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if by == 0 {
		goto U
	}
	i = k + 12
	m.StepsLeft = b - 1
	g = Fn16871(m, by)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(g)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 43788180
	*(*int32)(unsafe.Add(a, uint32(g)+472)) = ac
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = bz
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+408)) = uint16(bA)
	bB = 11519572
	*(*int32)(unsafe.Add(a, uint32(g)+404)) = bB
	*(*uint16)(unsafe.Add(a, uint32(g)+344)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(g)+340)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 43787836
	m.StepsLeft = b - 1
	dQ = Fn15943(m, g+476, l2)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+688)) = dJ
	*(*int64)(unsafe.Add(a, uint32(g)+680)) = dJ
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if dS <= 0 {
		goto V
	}
e:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eE <= 0 {
		E = g
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
q:
	m.StepsLeft = b - 1
	b1 = Fn15493(m, 776)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if b1 != 0 {
		goto W
	}
	dy = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i3 <= dy {
		E = dy
		goto c
	}
X:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bv
	m.StepsLeft = b - 1
	dz = Fn15493(m, 776)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if dz == 0 {
		E = bv
		goto c
	}
	y = k + 12
	i5 = m.G0
	z = i5 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	f = Fn16871(m, dz)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 43788180
	*(*int32)(unsafe.Add(a, uint32(f))) = 43786872
	i6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+340)) = uint16(i6)
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 43787040
	j0 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = j0
	m.StepsLeft = b - 1
	Fn15646(m, f+336, z)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+468)) = uint16(dA)
	dB = 11519572
	*(*int32)(unsafe.Add(a, uint32(f)+464)) = dB
	*(*uint16)(unsafe.Add(a, uint32(f)+404)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(f)+400)) = dB
	m.StepsLeft = b - 1
	aC = Fn15943(m, f+528, l2)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+772)) = dC
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+760)) = dN
	*(*int64)(unsafe.Add(a, uint32(f)+732)) = dN
	i9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if dC < i9 {
		goto f
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dD
	aD = z + 8
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+108))
	m.StepsLeft = b - 1
	jc = m.T0[jb].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, dD, 1, aD)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	dE = 1
	je = *(*int32)(unsafe.Add(a, uint32(f)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+108))
	m.StepsLeft = b - 1
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, dE, dE, aD)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(f)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+108))
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 2, 1, aD)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(f)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+108))
	m.StepsLeft = b - 1
	jo = m.T0[jn].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 3, 1, aD)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)))
	if jq <= 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	bw = Fn19290(m, aC, y)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = bw
	jw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < jw {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn15590(m, f+400)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, f+464)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19369(m, f, aC, y)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < jL {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+320))
	if bx == 0 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bx)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+204))
	m.StepsLeft = b - 1
	dF = m.T0[jN].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+768)) = uint8(dF)
	if dF != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(f)+744)) = 4503599627370496
	dI = -1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+756)) = dI
f:
	m.G0 = z + 16
	jW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jW <= 0 {
		goto ae
	}
	jX = *(*int32)(unsafe.Add(a, uint32(f)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	m.StepsLeft = b - 1
	m.T0[jY].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	E = bv
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return E
a:
	m.StepsLeft = b
	return 0
U:
	E = 0
	goto c
V:
	if uint32(ac-132) <= 4294967291 {
		goto af
	}
	if uint32(l0-4) <= 4294967290 {
		goto ag
	}
	m.StepsLeft = b - 1
	bC = Fn19443(m, ac&3, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bC == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	ad = Fn15498(m, bC, 43788512, 43787688, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = ad
	if ad != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = 16
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
ai:
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+120))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, ad, g+340)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if l0 == -1 {
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn19440(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bD == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	S = Fn15498(m, bD, 43788512, 43787688, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+120))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, S, g+404)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
k:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < d8 {
		goto l
	}
	m.StepsLeft = b - 1
	d9 = Fn18925(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn19186(m, d9, l2, i)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = bE
	if bE != 0 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ec {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
l:
	ed = m.G0
	j = ed - 80
	m.G0 = j
	ee = *(*int32)(unsafe.Add(a, uint32(g+476)+196))
	m.StepsLeft = b - 1
	aF = Fn15835(m, 0, ee, i)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn15837(m, aF, 8485887, 0, i)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < eh {
		goto m
	}
	if T == 0 {
		goto ak
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)+108))
	aG = ei
al:
	if aG < 9 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	if 13 <= uint32(aG) {
		goto am
	}
	bK = 8
an:
	m.StepsLeft = b - 1
	aH = Fn15833(m, T, bK, j+76, i)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ek {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if el < 3 {
		goto n
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	em = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	bM = bL - em
	if bM|base.B2i32(bL == 0) != 0 {
		aL = bM
		goto r
	}
	aI = aH + 2
	aJ = 43787984
	bN = 3
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN - 1
	if bO == 0 {
		goto ap
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	aK = bP - en
	if bP == 0 {
		aL = aK
		goto r
	}
	bQ = 2
	if aK == 0 {
		aI = aI + bQ
		aJ = aJ + bQ
		bN = bO
		goto ao
	}
	aL = aK
r:
	bR = aL
aq:
	if bR != 0 {
		goto n
	}
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+688)) = uint8(eo)
n:
	m.StepsLeft = b - 1
	U = Fn15493(m, 68)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if U == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH
	l = j + 12
	bS = 8
	F = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l))) = 11519572
	ae = *(*int32)(unsafe.Add(a, uint32(j+bS)))
	if ae == 0 {
		goto as
	}
	bT = -1
	bU = base.B2i32(F == bT)
	if bU&0|base.B2i32(F < bT) != 0 {
		goto s
	}
	if bU|0 != 0 {
		goto at
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(ae+F<<1))))
	if er != 0 {
		goto s
	}
	G = F
	af = 8
t:
	if G <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	bV = af | -32
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G + 1
u:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+8)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, U, l, aM, aM, i)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = U
	m.StepsLeft = b - 1
	ew = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ey
m:
	*(*int32)(unsafe.Add(a, uint32(g)+680)) = 6
	m.StepsLeft = b - 1
	ag = Fn15493(m, 72)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+684)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 43788040
	V = *(*int32)(unsafe.Add(a, uint32(g)+680))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	if V <= 0 {
		goto v
	}
	bW = V & 3
	if 4 <= uint32(V) {
		goto aw
	}
	bY = B
ax:
	ai = ag + bY*12
	bZ = bW
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = 0
	b0 = bZ - 1
	if b0 != 0 {
		ai = ai + 12
		bZ = b0
		goto ay
	}
v:
	m.StepsLeft = b - 1
	Fn15841(m, aF, 8658583, j+12, i)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15818(m, aF)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < eC {
		goto az
	}
aA:
	if T != 0 {
		goto aB
	}
aC:
	m.G0 = j + 80
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = 0
	goto aj
ak:
	aG = 0
	goto al
am:
	bF = 8
	bG = *(*int32)(unsafe.Add(a, uint32(g)+472))
	bH = bG & -129
	if 132 <= bH {
		goto aD
	}
	bI = bH + 9
aE:
	if bG < 0 {
		goto aF
	}
	bJ = bI
aG:
	bK = bJ
	goto an
aD:
	bI = bF
	goto aE
aF:
	bJ = bF
	goto aG
ap:
	bR = 0
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = 0
	goto m
as:
	eq = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eq)
	goto u
at:
	if F != -1 {
		G = F
		af = 8
		goto t
	}
	m.StepsLeft = b - 1
	et = Fn15534(m, ae)
	a = m.M
	b = m.StepsLeft
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	G = et
	af = eu
	goto t
s:
	es = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(es)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto u
au:
	bV = af&31 | G<<5
	goto av
aw:
	s = ag
	bX = B
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = -4294967296
	*(*int64)(unsafe.Add(a, uint32(s))) = aE
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(s+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(s+32))) = ah
	*(*int64)(unsafe.Add(a, uint32(s+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(s+44))) = ah
	*(*int64)(unsafe.Add(a, uint32(s+24))) = aE
	*(*int64)(unsafe.Add(a, uint32(s+36))) = aE
	aN = bX + 4
	if V&2147483644 != aN {
		s = s + 48
		bX = aN
		goto aH
	}
	if bW == 0 {
		goto v
	}
	bY = aN
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(g)+680)) = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn15818(m, T)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aC
W:
	d = k + 12
	eJ = m.G0
	aj = eJ - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	e = Fn16871(m, b1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 43788180
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+468)) = uint16(aO)
	aP = 11519572
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = aP
	*(*uint16)(unsafe.Add(a, uint32(e)+404)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = aP
	*(*uint16)(unsafe.Add(a, uint32(e)+340)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = 43786872
	m.StepsLeft = b - 1
	n = Fn15943(m, e+528, l2)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = aQ
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+760)) = dK
	*(*int64)(unsafe.Add(a, uint32(e)+732)) = dK
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aQ
	ak = aj + 12
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+108))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, aQ, 1, ak)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b2 = 1
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+108))
	m.StepsLeft = b - 1
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b2, b2, ak)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+108))
	m.StepsLeft = b - 1
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 2, 1, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+108))
	m.StepsLeft = b - 1
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 3, 1, ak)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b3 = 0
	e1 = m.G0
	c = e1 - 752
	m.G0 = c
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 < e2 {
		goto o
	}
	m.StepsLeft = b - 1
	e3 = Fn18926(m, n)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn19186(m, e3, n, d)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = al
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < e6 {
		goto o
	}
	if al != 0 {
		goto aI
	}
	t = B
aJ:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	C = Fn15835(m, 0, fb, d)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fd {
		goto w
	}
	if t != 0 {
		goto aK
	}
aL:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	m.StepsLeft = b - 1
	fe = Fn15837(m, C, 8485887, b6, d)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	a0 = fe
	a1 = 1
	a2 = B
x:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	h = a0
	cd = fA
	ce = a1
	cf = a2
aM:
	if 0 < cd {
		goto d
	}
	if h == 0 {
		goto aN
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)+108))
	cg = fB
aO:
	if cg <= 8 {
		goto aP
	}
	if d == 0 {
		goto aQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 0 {
		goto aR
	}
aS:
	X = 0
g:
	ch = 0
	if d == ch {
		goto aT
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	if fH <= 0 {
		goto aU
	}
aV:
	Y = 0
h:
	fM = m.G0
	ci = 16
	Z = fM - ci
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e + 161
	m.StepsLeft = b - 1
	Fn16688(m, Z+8, X, Y)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + ci
	m.StepsLeft = b - 1
	cj = Fn19290(m, n, d)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+732)) = cj
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fO {
		goto d
	}
	if cj == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 0
	ao = e + 400
	m.StepsLeft = b - 1
	Fn15590(m, ao)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ck = e + 464
	m.StepsLeft = b - 1
	Fn15590(m, ck)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 11519572
	if 3 < uint32(l0) {
		goto p
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = ap
	m.StepsLeft = b - 1
	fS = Fn15964(m, n, 8638112, ap, ap, c+724)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS <= 0 {
		goto aX
	}
aY:
	a3 = 1
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if aq == 0 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if base.B2i32(a4 == 0)|base.B2i32(a4 != cm) != 0 {
		a8 = a4
		a9 = cm
		goto y
	}
	a5 = aq + 1
	a6 = 8738241
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ar == 0 {
		a8 = ar
		a9 = a7
		goto y
	}
	cn = 1
	if ar == a7 {
		a5 = a5 + cn
		a6 = a6 + cn
		goto a0
	}
	a8 = ar
	a9 = a7
y:
	if a8-a9 == 0 {
		goto p
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = as
	m.StepsLeft = b - 1
	D = Fn15942(m, c+444, aq, as, as, as)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = m.G0
	aa = fX - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e + 161
	co = c + 240
	m.StepsLeft = b - 1
	Fn16687(m, co, aa+8, 1, c+648)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.G0 = aa + 16
	if a3 == 0 {
		goto a1
	}
a2:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+22)))
	if f3 != 0 {
		goto a3
	}
a4:
	cz = c + 244
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D+4))))
	if cA == 0 {
		goto a5
	}
	be = D + 5
	au = cz
	bf = 11
	bg = cA
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(bf == cB)|(base.B2i32(bg != cC)|base.B2i32(cC == cB)) != 0 {
		cF = au
		cG = bg
		goto a7
	}
	bh = 1
	cD = au + bh
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cE != 0 {
		be = be + bh
		au = cD
		bf = bf - bh
		bg = cE
		goto a6
	}
	cF = cD
	cG = 0
a7:
	cH = cF
	cI = cG
a8:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if base.B2i32(cI-f5 == 0)&(a3^-1) != 0 {
		goto i
	}
a9:
	I = c + 648
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < f6 {
		goto z
	}
	m.StepsLeft = b - 1
	cJ = Fn15493(m, 4748)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if cJ == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	bi = Fn19327(m, cJ, n, I, 1)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(I)))
	if ga <= 0 {
		J = bi
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, bi)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
z:
	J = 0
A:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if ge <= 0 {
		goto bb
	}
	if J == 0 {
		goto i
	}
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(J)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	m.StepsLeft = b - 1
	m.T0[gs].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	gu = Fn15938(m, c+240)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gw = Fn15938(m, D)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
p:
	cM = -1
	cN = base.B2i32(l0 == cM)
	if cN|base.B2i32(l1 == cM) == 0 {
		goto bd
	}
	if cN == 0 {
		goto be
	}
	if l1 != -1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	dt = 0
bg:
	m.StepsLeft = b - 1
	Fn19369(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	x = dt
b:
	m.StepsLeft = b - 1
	iJ = Fn15607(m, c+656)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15818(m, x)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
d:
	if h == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn15818(m, h)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
w:
	if C == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn15818(m, C)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
o:
	m.G0 = c + 752
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iO {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if bu == 0 {
		goto B
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bu)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+204))
	m.StepsLeft = b - 1
	du = m.T0[iQ].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+768)) = uint8(du)
	if du != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(e)+744)) = 4503599627370496
	dx = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = dx
B:
	m.G0 = aj + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if iZ <= 0 {
		E = e
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(e)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	m.StepsLeft = b - 1
	m.T0[i1].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto X
aI:
	e7 = *(*int32)(unsafe.Add(a, uint32(al)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	t = e9
	goto aJ
bj:
	aX = c + 744
	b7 = 8959800
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7
	m.StepsLeft = b - 1
	fg = Fn23713(m, b7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = fg
	dL = *(*int64)(unsafe.Add(a, uint32(aX)))
	H = c + 444
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 453
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = b8
	fi = *(*int32)(unsafe.Add(a, uint32(c)+444))
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(b8)
	m.StepsLeft = b - 1
	fj = Fn15562(m, H, base.I32_wrap_i64(dL), base.I32_wrap_i64(int64(uint64(dL)>>32)), d)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	W = c + 736
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	if t == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	fl = Fn23713(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fl
bl:
	fm = *(*int32)(unsafe.Add(a, uint32(W)))
	fn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	fo = Fn15562(m, H, fm, fn, d)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	an = c + 728
	b9 = 8485905
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	m.StepsLeft = b - 1
	fq = Fn23713(m, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(an)))
	fs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.StepsLeft = b - 1
	ft = Fn15562(m, fo, fr, fs, d)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	aY = Fn15837(m, C, fv, 0, d)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, H)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aZ = 1
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca != 2 {
		goto bm
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	m.StepsLeft = b - 1
	cc = Fn15837(m, C, 8485887, cb, d)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if aY == 0 {
		a0 = cc
		a1 = B
		a2 = aZ
		goto x
	}
	m.StepsLeft = b - 1
	Fn15818(m, aY)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	a0 = cc
	a1 = B
	a2 = aZ
	goto x
aK:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if base.B2i32(aR == 0)|base.B2i32(aR != b4) != 0 {
		aV = aR
		aW = b4
		goto C
	}
	aS = t + 1
	aT = 8602242
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if am == 0 {
		aV = am
		aW = aU
		goto C
	}
	b5 = 1
	if am == aU {
		aS = aS + b5
		aT = aT + b5
		goto bn
	}
	aV = am
	aW = aU
C:
	if aV-aW != 0 {
		goto bj
	}
	goto aL
bk:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	goto bl
bm:
	h = aY
	cd = ca
	ce = B
	cf = aZ
	goto aM
aN:
	cg = 0
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto d
aQ:
	X = 0
	goto g
aR:
	if h == 0 {
		goto bo
	}
	switch int32(1) {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto aS
bo:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	X = 0
	goto g
bq:
	fF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	X = fG
	goto g
bp:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	X = fE
	goto g
aT:
	Y = 0
	goto h
aU:
	if h == 0 {
		goto br
	}
	switch ch {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto aV
br:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	Y = 0
	goto h
bt:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	Y = fL
	goto h
bs:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	Y = fJ
	goto h
aW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto d
aX:
	cl = 0
	m.StepsLeft = b - 1
	fU = Fn15964(m, n, 8478850, cl, cl, c+652)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU <= 0 {
		a3 = b3
		goto aZ
	}
	goto aY
a1:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if 0 < fZ {
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+32))
	m.StepsLeft = b - 1
	f2 = Fn23706(m, f0, f1)
	a = m.M
	b = m.StepsLeft
	if f2 == 0 {
		goto i
	}
	goto a2
a3:
	cp = c + 262
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D+22))))
	if cq == 0 {
		goto bu
	}
	ba = D + 23
	at = cp
	bb = 3
	bc = cq
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 0
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(bb == cr)|(base.B2i32(bc != cs)|base.B2i32(cs == cr)) != 0 {
		cv = at
		cw = bc
		goto bw
	}
	bd = 1
	ct = at + bd
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cu != 0 {
		ba = ba + bd
		at = ct
		bb = bb - bd
		bc = cu
		goto bv
	}
	cv = ct
	cw = 0
bw:
	cx = cv
	cy = cw
bx:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if cy-f4 != 0 {
		goto a9
	}
	goto a4
bu:
	cx = cp
	cy = 0
	goto bx
a5:
	cH = cz
	cI = 0
	goto a8
ba:
	f8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < f8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 7
	J = 0
	goto A
bb:
	gf = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = gf
	u = c + 176
	gg = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(u))) = 11519572
	bj = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if bj == 0 {
		goto by
	}
	m.StepsLeft = b - 1
	av = Fn15534(m, bj)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if av <= 1023 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = av
	cL = cK | -32
bA:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bj
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av + 1
bB:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gi
	bk = c + 108
	m.StepsLeft = b - 1
	Fn19343(m, bk, J, u, I)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gk = Fn15615(m, c+656, bk)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gm = Fn15607(m, bk)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gp = Fn15607(m, u)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto bc
by:
	gh = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gh)
	goto bB
bz:
	cL = cK&31 | av<<5
	goto bA
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	m.StepsLeft = b - 1
	iH = Fn15607(m, K)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	x = aB
	goto b
bd:
	m.StepsLeft = b - 1
	K = Fn15601(m, c+240, c+656)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if cO < 0 {
		goto bC
	}
	cP = cO >> 5
bD:
	if cP != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	q = Fn15830(m, h, l0, 0, d)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gD {
		aB = q
		goto j
	}
	if q == 0 {
		goto bF
	}
	gE = *(*int32)(unsafe.Add(a, uint32(q)+88))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gE)>>28))+uint32(_consts[40]))))
	cQ = gF
bG:
	switch cQ {
	case 0:
		goto bH
	default:
		aB = q
		goto j
	case 8:
		goto bI
	}
D:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gW {
		aB = r
		goto j
	}
	if r == 0 {
		goto bJ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(r)+88))
	gY = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gX)>>28))+uint32(_consts[40]))))
	cU = gY
bK:
	switch cU {
	case 0:
		goto bL
	default:
		aB = r
		goto j
	case 8:
		goto bM
	}
bC:
	cP = gz
	goto bD
bE:
	m.StepsLeft = b - 1
	gA = Fn15830(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	r = gA
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cT
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn15600(m, K, 1, c+100, gQ)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	m.StepsLeft = b - 1
	gT = Fn15830(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if q != 0 {
		goto bN
	}
bO:
	r = gT
	goto D
bI:
	m.StepsLeft = b - 1
	gJ = Fn15833(m, q, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gL = Fn15833(m, q, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gL
	gN = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn15600(m, ck, 1, c+104, gN)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gP
	cT = gJ
	goto E
bH:
	if d != 0 {
		goto bP
	}
bQ:
	bl = 0
F:
	cT = bl
	goto E
bF:
	cQ = -1
	goto bG
bP:
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gG {
		bl = 0
		goto F
	}
	if q != 0 {
		goto bR
	}
	cS = 1
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	goto bQ
bR:
	gH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(q)+88))
	m.StepsLeft = b - 1
	cR = Fn15792(m, gH+20, gI, c+724)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		bl = cR
		goto F
	}
	cS = 17
	goto bS
bN:
	m.StepsLeft = b - 1
	Fn15818(m, q)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto bO
G:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cX
	o = c + 176
	L = *(*int32)(unsafe.Add(a, uint32(c)+724))
	g9 = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
	aw = *(*int32)(unsafe.Add(a, uint32(c+92)))
	if aw == 0 {
		goto bT
	}
	cY = -1
	cZ = base.B2i32(L == cY)
	if cZ&0|base.B2i32(L < cY) != 0 {
		goto H
	}
	if cZ|0 != 0 {
		goto bU
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(aw+L<<1))))
	if hb != 0 {
		goto H
	}
	N = L
	ax = 8
I:
	if N <= 1023 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	c0 = ax | -32
bW:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = N + 1
J:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hf
	if cf == 0 {
		goto bX
	}
	bn = c + 80
	c2 = 8959800
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2
	m.StepsLeft = b - 1
	hi = Fn23713(m, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = hi
	dM = *(*int64)(unsafe.Add(a, uint32(bn)))
	O = c + 444
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(hj)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(O))) = c + 453
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c3
	hk = *(*int32)(unsafe.Add(a, uint32(c)+444))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(c3)
	m.StepsLeft = b - 1
	hl = Fn15562(m, O, base.I32_wrap_i64(dM), base.I32_wrap_i64(int64(uint64(dM)>>32)), d)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ab = c + 72
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	if t == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	hn = Fn23713(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = hn
bZ:
	ho = *(*int32)(unsafe.Add(a, uint32(ab)))
	hp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	hq = Fn15562(m, O, ho, hp, d)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	ay = c - -64
	c4 = 8692211
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4
	m.StepsLeft = b - 1
	hs = Fn23713(m, c4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(ay)))
	hu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	hv = Fn15562(m, hq, ht, hu, d)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	bo = Fn15837(m, C, hx, 0, d)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, O)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(c5 == 2)|ce == 0 {
		goto b0
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	m.StepsLeft = b - 1
	c7 = Fn15837(m, C, 8692193, c6, d)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if bo == 0 {
		bp = c7
		goto K
	}
	m.StepsLeft = b - 1
	Fn15818(m, bo)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	bp = c7
K:
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bp
	c8 = hC
b1:
	if 0 < c8 {
		goto L
	}
	if P == 0 {
		goto b2
	}
	hD = *(*int32)(unsafe.Add(a, uint32(P)+108))
	c9 = hD
b3:
	if c9 < 4 {
		goto L
	}
	m.StepsLeft = b - 1
	hE = Fn15833(m, P, l1-4, c+724, d)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dd = hE
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dd
	p = c + 108
	Q = *(*int32)(unsafe.Add(a, uint32(c)+724))
	hJ = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hJ)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	az = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if az == 0 {
		goto b5
	}
	de = -1
	df = base.B2i32(Q == de)
	if df&0|base.B2i32(Q < de) != 0 {
		goto M
	}
	if df|0 != 0 {
		goto b6
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(az+Q<<1))))
	if hL != 0 {
		goto M
	}
	R = Q
	aA = 8
N:
	if R <= 1023 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	dg = aA | -32
b8:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = az
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R + 1
O:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+452)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 11519572
	br = c + 444
	m.StepsLeft = b - 1
	Fn17377(m, br, p, bq, bq, d)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17380(m, br, K, o, e+336, d)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hR = Fn17376(m, br)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hT = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hV
	if P != 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	hX = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hZ = Fn15607(m, K)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19369(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	x = r
	goto b
bM:
	m.StepsLeft = b - 1
	g2 = Fn15833(m, r, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g4 = Fn15833(m, r, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn15600(m, ao, 1, c+96, g6)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g8
	cX = g2
	goto G
bL:
	if d != 0 {
		goto cb
	}
cc:
	bm = 0
P:
	cX = bm
	goto G
bJ:
	cU = -1
	goto bK
cb:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gZ {
		bm = 0
		goto P
	}
	if r != 0 {
		goto cd
	}
	cW = 1
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	goto cc
cd:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	m.StepsLeft = b - 1
	cV = Fn15792(m, g0+20, g1, c+724)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		bm = cV
		goto P
	}
	cW = 17
	goto ce
bT:
	ha = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ha)
	goto J
bU:
	if L != -1 {
		N = L
		ax = 8
		goto I
	}
	m.StepsLeft = b - 1
	hd = Fn15534(m, aw)
	a = m.M
	b = m.StepsLeft
	he = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	N = hd
	ax = he
	goto I
H:
	hc = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hc)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto J
bV:
	c0 = ax&31 | N<<5
	goto bW
bX:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	m.StepsLeft = b - 1
	hg = Fn15837(m, C, 8692193, c1, d)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	bp = hg
	goto K
bY:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	goto bZ
b0:
	P = bo
	c8 = c5
	goto b1
L:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if h == da {
		goto cf
	}
	hG = *(*int32)(unsafe.Add(a, uint32(h)+108))
	db = hG
cg:
	if db <= 12 {
		goto ch
	}
	dc = l1 + 5
ci:
	m.StepsLeft = b - 1
	hH = Fn15833(m, h, dc, c+724, d)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dd = hH
	goto b4
b2:
	c9 = 0
	goto b3
cf:
	db = 0
	goto cg
ch:
	dc = 8
	goto ci
b5:
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hK)
	goto O
b6:
	if Q != -1 {
		R = Q
		aA = 8
		goto N
	}
	m.StepsLeft = b - 1
	hN = Fn15534(m, az)
	a = m.M
	b = m.StepsLeft
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	R = hN
	aA = hO
	goto N
M:
	hM = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hM)
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto O
b7:
	dg = aA&31 | R<<5
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn15818(m, P)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto ca
be:
	dh = 0
	di = e + 336
	m.StepsLeft = b - 1
	h2 = Fn15589(m, di, c+656, dh)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(e)+340)))
	if dj < 0 {
		goto cj
	}
	dk = dj >> 5
ck:
	if dk != 0 {
		dt = dh
		goto bg
	}
	m.StepsLeft = b - 1
	v = Fn15830(m, h, l0, 0, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h6 {
		goto cl
	}
	if v == 0 {
		goto cm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(h7)>>28))+uint32(_consts[40]))))
	dl = h8
cn:
	switch dl {
	case 0:
		goto co
	default:
	case 8:
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = v
	goto b
cj:
	dk = h4
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = v
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = do
	ik = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn15600(m, di, 1, c+52, ik)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = im
	m.StepsLeft = b - 1
	Fn19369(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	x = v
	goto b
co:
	if d != 0 {
		goto cq
	}
cr:
	bs = 0
R:
	do = bs
	goto Q
cp:
	m.StepsLeft = b - 1
	h9 = Fn15833(m, v, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ib = Fn15833(m, v, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ib
	id = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn15600(m, ao, 1, c+56, id)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ig
	do = h9
	goto Q
cm:
	dl = -1
	goto cn
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ih {
		bs = 0
		goto R
	}
	if v != 0 {
		goto cs
	}
	dn = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	goto cr
cs:
	ii = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(v)+88))
	m.StepsLeft = b - 1
	dm = Fn15792(m, ii+20, ij, c+724)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		bs = dm
		goto R
	}
	dn = 17
	goto ct
bf:
	m.StepsLeft = b - 1
	w = Fn15830(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ip {
		goto cu
	}
	if w == 0 {
		goto cv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ir = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(iq)>>28))+uint32(_consts[40]))))
	dp = ir
cw:
	switch dp {
	case 0:
		goto cx
	default:
	case 8:
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = w
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = w
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ds
	iC = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn15600(m, e+336, 1, c+44, iC)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iE
	m.StepsLeft = b - 1
	Fn19369(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	x = w
	goto b
cx:
	if d != 0 {
		goto cz
	}
cA:
	bt = 0
T:
	ds = bt
	goto S
cy:
	m.StepsLeft = b - 1
	is = Fn15833(m, w, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iu = Fn15833(m, w, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iu
	iw = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn15600(m, ao, 1, c+48, iw)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iy
	ds = is
	goto S
cv:
	dp = -1
	goto cw
cz:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iz {
		bt = 0
		goto T
	}
	if w != 0 {
		goto cB
	}
	dr = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	goto cA
cB:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	dq = Fn15792(m, iA+20, iB, c+724)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		bt = dq
		goto T
	}
	dr = 17
	goto cC
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+320))
	iS = *(*int32)(unsafe.Add(a, uint32(dv)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+208))
	m.StepsLeft = b - 1
	j1 = m.T0[iT].(func(*base.Module, int32) float64)(m, dv)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+744)) = j1
	dw = *(*int32)(unsafe.Add(a, uint32(e)+320))
	iV = *(*int32)(unsafe.Add(a, uint32(dw)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+212))
	m.StepsLeft = b - 1
	iX = m.T0[iW].(func(*base.Module, int32) int32)(m, dw)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	dx = iX
	goto bi
Y:
	m.StepsLeft = b - 1
	jr = Fn18926(m, aC)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jt = Fn19186(m, jr, aC, y)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = jt
	goto Z
cD:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if bw != 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	A = Fn15493(m, 968)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if A == 0 {
		goto cD
	}
	jB = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+160)) = uint16(jB)
	*(*int32)(unsafe.Add(a, uint32(A))) = 43782632
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 11519572
	m.StepsLeft = b - 1
	jC = Fn15940(m, A+308)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+516)) = uint16(jE)
	*(*int32)(unsafe.Add(a, uint32(A)+512)) = 11519572
	m.StepsLeft = b - 1
	jF = Fn15936(m)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19288(m, A, jF, 0, y, 1)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = A
	goto ab
cE:
	m.StepsLeft = b - 1
	jx = Fn19298(m, bw)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, jx)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto cF
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+320))
	jP = *(*int32)(unsafe.Add(a, uint32(dG)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+208))
	m.StepsLeft = b - 1
	j2 = m.T0[jQ].(func(*base.Module, int32) float64)(m, dG)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+744)) = j2
	dH = *(*int32)(unsafe.Add(a, uint32(f)+320))
	jS = *(*int32)(unsafe.Add(a, uint32(dH)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+212))
	m.StepsLeft = b - 1
	jU = m.T0[jT].(func(*base.Module, int32) int32)(m, dH)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	dI = jU
	goto ad
ae:
	E = f
	goto c
}
func Fn19443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	b = -1
	if l0 == b {
		c = b
	} else {
		c = l0 + 4
	}
	m.StepsLeft = a - 1
	d = Fn19441(m, b, c, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn22174(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, d, b, i, cH, ba, cI, f, q, an, w, ao, cJ, bb, bc, bd int32
	var be, bf, cK, bg, bh, ap, cL, V, n, k, cM, bi, aq, bj, bk, bl int32
	var bm, bn, bo, cN, bp, bq, br, cO, bs, ar, as, bt, bu, l, o, bv int32
	var at, cP, cQ, cR, cS, x, bw, t, cT, cU, au, bx, av, cV, by, cW int32
	var cX, cY, W, bz, bA, bB, aw, cZ, c0, c1, c2, y, u, c3, c4, c5 int32
	var c6, z, bC, bD, ax, c7, c8, c9, da, A, bE, bF, ay, db, dc, dd int32
	var de, B, az, df, aA, X, dg, aB, Y, aC, aD, dh, bG, di, dj, dk int32
	var bH, dl, dm, bI, dn, h, bJ, Z, do, dp, dq, dr, C, bK, aa, ds int32
	var aE, dt, du, dv, dw, D, bL, dx, dy, dz, bM, p, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, bN int32
	var dT, aF, E, dU, dV, dW, dX, F, aG, dY, bO, dZ, d0, d1, ab, bP int32
	var d2, d3, d4, d5, bQ, d6, d7, bR, bS, ac, d8, d9, ea, eb, ec, bT int32
	var ad, ed, ee, ef, eg, G, bU, aH, eh, ei, ej, bV, bW, bX, aI, ek int32
	var aJ, el, aK, em, aL, en, eo, ep, H, e, aM, ae, bY, aN, af, bZ int32
	var eq, b0, b1, er, g, b2, aO, es, b3, et, eu, ev, ag, b4, ew, ex int32
	var b5, b6, aP, ey, ez, eA, eB, eC, I, eD, aQ, eE, eF, eG, eH, ah int32
	var b7, b8, aR, eI, eJ, eK, eL, J, eM, b9, aS, eN, eO, eP, eQ, K int32
	var aT, eR, eS, eT, eU, L, ca, cb, cc, aU, eV, eW, eX, eY, N, cd int32
	var ce, ai, eZ, e0, e1, e2, e3, cf, e4, e5, cg, ch, aV, aj, ci, e6 int32
	var cj, ck, e7, j, v, cl, aW, e8, cm, e9, fa, fb, ak, cn, fc, co int32
	var cp, aX, fd, fe, ff, fg, O, aY, fh, fi, fj, fk, P, cq, cr, aZ int32
	var a0, fl, fm, fn, fo, Q, cs, ct, fp, cu, cv, fq, r, fr, cw, a1 int32
	var fs, ft, fu, fv, R, a2, a3, fw, fx, fy, fz, s, a4, a5, fA, a6 int32
	var fB, fC, fD, fE, S, cx, cy, a7, fF, fG, fH, fI, T, cz, cA, al int32
	var fJ, fK, fL, fM, fN, cB, a8, cC, fO, cD, cE, cF, a9, fP, fQ, fR int32
	var fS, U, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cW, c0, c4, c8, dc, du, dL, dN, dV, dZ, ee, et, ez, eF, eJ
	_, _, _, _, _, _, _, _, _, _, _, _ = eO, eS, eW, e9, fe, fi, fm, ft, fx, fC, fG, fQ
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if cH != 0 {
		goto p
	}
	H = d + 132
	e = i
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if base.B2i32(ae != 44662432)&base.B2i32(ae != 44662442) == 0 {
		goto r
	}
	if base.B2i32(ae != 44662214)&base.B2i32(ae != 44662219) != 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	aj = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ci == 0 {
		goto s
	}
	ck = ci - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ck)
	e7 = *(*int32)(unsafe.Add(a, uint32(H+ck&255<<2)))
	j = e7
t:
	v = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cg <= 2 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	co = fc + 2
	cp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fd <= aX {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = fg + aX*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O))) = 95
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh <= aY {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = fk + aY*20
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(P))) = 136
x:
	cr = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if cg <= 1 {
		goto y
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ct == 0 {
		goto z
	}
	cv = ct - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	fq = *(*int32)(unsafe.Add(a, uint32(H+cv&255<<2)))
	r = fq
A:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+80))
	cw = fr + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fs <= a1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = fv + a1*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(R))) = 95
C:
	if cr == 44662214 {
		goto D
	}
	a2 = 108
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fw <= a3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	fz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = fz + a3*20
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(a4)
G:
	if r == 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(a5) {
		goto e
	}
	fA = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(H+a5<<2))) = r
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fB <= a6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = fE + a6*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S))) = 29
I:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fF <= a7 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = fI + a7*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(T))) = 95
K:
	cz = 0
	cA = cz - ch
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fK = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fJ+fK < cz {
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al)+72))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fM+cA<<2))) = fN
M:
	if j == 0 {
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(cB) {
		goto c
	}
	a8 = cB
	cC = j
N:
	fO = a8 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(H+a8<<2))) = cC
c:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cD != 0 {
		e = cD
		goto q
	}
O:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= a9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = fS + a9*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(U))) = 10
	m.StepsLeft = c
	return
p:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ba != 0 {
		goto Q
	}
	f = 0
R:
	q = *(*int32)(unsafe.Add(a, uint32(i)+60))
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	w = an - 2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ao == 0 {
		goto S
	}
	bc = ao - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bc)
	bd = bc & 255
	be = *(*int32)(unsafe.Add(a, uint32(d+bd<<2)+132))
	if bd != 0 {
		goto T
	}
	bf = be
U:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bg = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	V = 0
	n = bf
	k = bg
V:
	if f == 0 {
		l = am
		o = am
		goto f
	}
	if f == 1 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aq < f {
		goto X
	}
	bj = aq - f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + f
	ar = bj
	as = bk
Y:
	if f <= ar {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bu + f
	l = bu + 1
	o = as
f:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cP <= at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cS + at*20
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(x))) = 136
ab:
	t = an - 1
	cT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = c - 1
	Fn22221(m, l0, cT, o)
	a = m.M
	c = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	au = i
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+52))
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cV <= av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av + 1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = cY + av*20
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(W))) = 76
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if bA != 0 {
		au = bA
		goto ac
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ <= aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = c2 + aw*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y))) = 23
ag:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 <= u {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = c6 + u*20
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z))) = 136
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 <= ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = da + ax*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(A))) = 55
ak:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	bF = bE - 67
	if bF == 0 {
		goto g
	}
	if bF == 19 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if az != 0 {
		goto am
	}
	h = 0
	bJ = bE
an:
	if bJ&255 != 95 {
		aa = am
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if do <= Z {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = dr + Z*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C))) = 54
	aa = Z
k:
	if h != 0 {
		goto ap
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY <= aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = d1 + aG*20
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(ab))) = 9
i:
	if aa == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+83)))
	if d4 != 0 {
		goto ar
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bQ = d5 + aa*20
as:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = d2
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn22222(m, l0, i, q, 0, d6)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bR = 0
	bS = bR - an
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if d8+d9 < bR {
		goto at
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ec+bS<<2))) = bT
	ad = bT
au:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed <= ad {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = eg + ad*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G))) = 39
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+83)))
	if ei != 0 {
		goto ax
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = 20
	bW = ej + u*bV
	*(*int32)(unsafe.Add(a, uint32(bW-12))) = aH
	bX = bW + bV
ay:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aH
	if k == 0 {
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aI) {
		goto l
	}
	ek = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(d+aI<<2)+132)) = k
l:
	if n == 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aJ) {
		goto m
	}
	el = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(d+aJ<<2)+132)) = n
m:
	if f == 0 {
		goto d
	}
	if f == 1 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f <= eo {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
d:
	m.StepsLeft = c - 1
	Fn22173(m, l0, 1)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto O
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = cI
	goto R
T:
	bh = 2
	ap = ao - bh
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ap)
	cL = *(*int32)(unsafe.Add(a, uint32(d+ap&255<<(uint(bh)%32))+132))
	V = ap
	n = be
	k = cL
	goto V
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bb = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	bf = bb
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bs + f
	ar = aq
	as = bs + 1
	goto Y
aA:
	bq = 2
	br = V - bq
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(br)
	cO = *(*int32)(unsafe.Add(a, uint32(d+br&255<<(uint(bq)%32))+132))
	l = cO
	o = bn
	goto f
n:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bp
	l = bp
	o = bo
	goto f
aB:
	bl = V - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bl)
	bm = bl & 255
	bn = *(*int32)(unsafe.Add(a, uint32(d+bm<<2)+132))
	if bm != 0 {
		goto aA
	}
	bo = bn
	goto n
W:
	if V&255 != 0 {
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = cM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	bo = bi
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar - f
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bt + f
	l = bt
	o = as
	goto f
aa:
	m.StepsLeft = c - 1
	cQ = Fn21529(m, b, 136, bv, n, 0)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR == 0 {
		goto ab
	}
a:
	m.StepsLeft = c
	return
ad:
	by = 0
	m.StepsLeft = c - 1
	cW = Fn21529(m, b, 76, by, bx, by)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = c - 1
	c0 = Fn21529(m, b, 23, q, w, bB)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	c4 = Fn21529(m, b, 136, q, k, 0)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	c8 = Fn21529(m, b, 55, bD, w, k)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ak
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	db = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(db <= ay) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay + 1
		de = *(*int32)(unsafe.Add(a, uint32(b)+104))
		B = de + ay*20
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(B))) = 54
		goto g
	}
	m.StepsLeft = c - 1
	dc = Fn21529(m, b, 54, n, t, k)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto g
am:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = c - 1
	X = Fn22024(m, df, aA, 1)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aB = 0
	if base.B2i32(X == aB)|base.B2i32(aA <= aB) == aB {
		goto aC
	}
aD:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	h = X
	bJ = dn
	goto an
aC:
	Y = az + 8
	aC = 0
	aD = X + 20
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = c - 1
	bG = Fn21550(m, d, dh)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bG != 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bH = dk
aG:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	dl = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	*(*uint8)(unsafe.Add(a, uint32(dl+aC))) = uint8(dm)
	bI = aC + 1
	if aA != bI {
		Y = Y + 16
		aC = bI
		aD = aD + 4
		goto aE
	}
	goto aD
aF:
	bH = bG
	goto aG
ao:
	m.StepsLeft = c - 1
	dp = Fn21529(m, b, 54, n, 0, k)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aa = dp
	goto k
ap:
	m.StepsLeft = c - 1
	Fn22221(m, l0, q, l)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dt <= aE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = dw + aE*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = 91
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+83)))
	if dx != 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bN = dR + dS*20
	*(*int32)(unsafe.Add(a, uint32(bN-4))) = h
	dT = 247
	*(*uint8)(unsafe.Add(a, uint32(bN-19))) = uint8(dT)
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = aF + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dU <= aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = dX + aF*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = 14
	goto i
aH:
	m.StepsLeft = c - 1
	du = Fn21529(m, b, 91, l, o, f)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aI
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(bL)+536))
	if dy != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	bM = dz - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(dA) <= uint32(h) {
		goto aL
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(dB) <= uint32(h) {
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if !(uint32(h) < uint32(dD)) {
		dE = *(*int32)(unsafe.Add(a, uint32(p)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = dE
		*(*int32)(unsafe.Add(a, uint32(p)+344)) = h
		goto b
	}
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if dF != 0 {
		goto aN
	}
	dH = *(*int32)(unsafe.Add(a, _consts[41]))
	if dH != 0 {
		goto aO
	}
aP:
	dP = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = c - 1
	m.T0[dP].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = h
	goto b
aN:
	m.StepsLeft = c - 1
	Fn21357(m, p, h)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
aO:
	dI = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = c - 1
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 46129364
	dM = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = dM - dJ
	dN = 46129400
	dO = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = dO - 1
	goto aP
aK:
	m.StepsLeft = c - 1
	dV = Fn21529(m, b, 14, E, t, E)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto i
aq:
	bO = 0
	m.StepsLeft = c - 1
	dZ = Fn21529(m, b, 9, bO, t, bO)
	a = m.M
	c = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto i
ar:
	bQ = 46129776
	goto as
at:
	m.StepsLeft = c - 1
	Fn22073(m, ac, b, bS)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = eb
	goto au
av:
	m.StepsLeft = c - 1
	ee = Fn21529(m, b, 39, q, u, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[46])) = aH
	bX = 46129776
	goto ay
az:
	if l == 0 {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aK) {
		goto o
	}
	em = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d+aK<<2)+132)) = l
o:
	if o == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aL) {
		goto d
	}
	en = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(d+aL<<2)+132)) = o
	goto d
r:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aN = bY - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aN
	af = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bZ == 0 {
		goto aQ
	}
	b1 = bZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b1)
	er = *(*int32)(unsafe.Add(a, uint32(H+b1&255<<2)))
	g = er
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es <= aO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	ev = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = ev + aO*20
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(ag))) = 76
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if ew == 44662432 {
		goto aU
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE <= aQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = eH + aQ*20
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967368
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= aR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = eL + aR*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = 107
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+64))
	b9 = eM + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eN <= aS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = eQ + aS*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(K))) = 55
aZ:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eR <= aT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = eU + aT*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L))) = 29
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eV <= aU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = eY + aU*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N))) = 95
a3:
	cd = 0
	ce = cd - bY
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if eZ+e0 < cd {
		goto a4
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(e2+ce<<2))) = e3
a5:
	if g == 0 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32(cf) < 8 {
		a8 = cf
		cC = g
		goto N
	}
	goto c
aQ:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b0 = eq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b0
	g = b0
	goto aR
aS:
	b3 = 0
	m.StepsLeft = c - 1
	et = Fn21529(m, b, 76, b3, b2, b3)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aT
aU:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+80))
	b5 = ex + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ey <= aP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = eC + aP*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(I))) = 95
	m.StepsLeft = c - 1
	Fn22172(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto j
a6:
	m.StepsLeft = c - 1
	ez = Fn21529(m, b, 95, b6, b5, g)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn22172(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto j
aV:
	m.StepsLeft = c - 1
	eF = Fn21529(m, b, 72, 1, g, 0)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto j
aW:
	m.StepsLeft = c - 1
	eJ = Fn21529(m, b, 107, g, b8, g)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = c - 1
	eO = Fn21529(m, b, 55, b9, aN, g)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = c - 1
	eS = Fn21529(m, b, 29, af, 0, g)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c - 1
	eW = Fn21529(m, b, 95, af, cc, cb)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn22073(m, ai, b, ce)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto a5
s:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cj
	j = cj
	goto t
u:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(e8 <= aW) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
		fb = *(*int32)(unsafe.Add(a, uint32(b)+104))
		ak = fb + aW*20
		cn = 0
		*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cl
		*(*int64)(unsafe.Add(a, uint32(ak))) = 76
		goto h
	}
	cm = 0
	m.StepsLeft = c - 1
	e9 = Fn21529(m, b, 76, cm, cl, cm)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto h
v:
	m.StepsLeft = c - 1
	fe = Fn21529(m, b, 95, v, co, cp)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto h
w:
	m.StepsLeft = c - 1
	fi = Fn21529(m, b, 136, v, j, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto x
y:
	if cr == 44662214 {
		goto a7
	}
	aZ = -1
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fl <= a0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = fo + a0*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = 87
	goto e
a7:
	aZ = 1
	goto a8
a9:
	m.StepsLeft = c - 1
	fm = Fn21529(m, b, 87, j, aZ, 0)
	a = m.M
	c = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto e
z:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cu = fp + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cu
	r = cu
	goto A
B:
	m.StepsLeft = c - 1
	ft = Fn21529(m, b, 95, v, cw, r)
	a = m.M
	c = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto C
D:
	a2 = 107
	goto E
F:
	m.StepsLeft = c - 1
	fx = Fn21529(m, b, a2, r, j, j)
	a = m.M
	c = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = c - 1
	fC = Fn21529(m, b, 29, aj, aV, j)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = c - 1
	fG = Fn21529(m, b, 95, aj, cy, cx)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn22073(m, al, b, cA)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto M
P:
	m.StepsLeft = c - 1
	fQ = Fn21529(m, b, 10, cF, cE, 0)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = c
	return
}
func Fn22931(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e1, b, e2, e3, e4, e, bY, e5, e6, bZ, e7, b0, b1, e8, e9, t int32
	var fa, b2, fb, b3, b4, fc, fd, fe, b5, ff, K, b6, b7, fg, fh, b8 int32
	var ab, b9, ac, fi, fj, fk, ca, fl, ad, cb, cc, fm, cd, fn, fo, ce int32
	var fp, cf, ae, cg, af, fq, ag, fr, fs, ch, ft, ci, ah, L, ai, fu int32
	var n, aj, cj, ck, fv, d, fw, cl, ak, fx, al, fy, fz, cm, fA, cn int32
	var co, cp, cq, am, fB, an, fC, fD, cr, fE, cs, ct, cu, cv, fF, cw int32
	var ao, fG, ap, fH, fI, cx, fJ, cy, cz, cA, cB, aq, fK, ar, fL, fM int32
	var cC, fN, cD, cE, cF, cG, fO, fP, N, fQ, cH, fR, cI, fS, as, cJ int32
	var at, fT, au, fU, fV, cK, fW, cL, av, cM, cN, aw, fX, fY, fZ, cO int32
	var f0, cP, cQ, f1, cR, f2, f3, O, j, ax, f4, f5, f, f6, f7, f8 int32
	var ay, az, cS, aA, f9, aB, ga, gb, cT, gc, aC, cU, cV, cW, gd, ge int32
	var cX, aD, cY, aE, gf, aF, gg, gh, cZ, gi, c0, c1, c2, gj, gk, aG int32
	var aH, gl, gm, c3, c4, gn, aI, gp, aJ, c5, aK, gq, aL, gr, gs, c6 int32
	var gt, c7, c8, o, aM, aN, gu, u, gv, gw, gx, c9, gy, P, da, db int32
	var aO, gz, dc, aP, v, gA, gB, dd, gC, de, df, dg, dh, aQ, gD, gE int32
	var gF, di, gG, dj, dk, gH, gI, aR, gJ, gK, dl, gL, aS, dm, aT, gM int32
	var w, k, Q, gN, gO, x, gP, gQ, gR, dn, gS, R, do, dp, aU, gT int32
	var dq, aV, y, gU, gV, dr, gW, ds, dt, du, dv, aW, gX, gY, gZ, dw int32
	var g0, dx, dy, g1, g2, aX, g3, g4, dz, g5, aY, dA, aZ, g6, a0, a1 int32
	var g7, a2, dB, dC, a3, g8, g9, dD, ha, dE, dF, dG, hb, hc, dH, a4 int32
	var dI, hd, a5, dJ, a6, he, a7, hf, hg, dK, hh, hi, z, dL, S, A int32
	var dM, hj, T, U, hk, hl, hm, dN, hn, dO, dP, dQ, dR, dS, a8, a9 int32
	var ho, hp, hq, dT, hr, dU, dV, hs, dW, B, ht, hu, dX, hv, dY, hw int32
	var hx, V, ba, p, hy, hz, bb, hA, hB, hC, bc, dZ, hD, bd, C, be int32
	var d0, bf, hE, bg, hF, hG, d1, hH, bh, d2, d3, d4, d5, bi, hI, bj int32
	var d6, bk, hJ, bl, hK, hL, d7, hM, d8, d9, ea, hN, D, hO, hP, eb int32
	var hQ, ec, hR, hS, W, bm, q, hT, bn, hU, hV, bo, ed, bp, hW, bq int32
	var hX, hY, ee, hZ, br, ef, eg, bs, h0, eh, h1, X, ei, bt, ej, bu int32
	var h2, bv, h3, h4, ek, h5, el, em, en, h6, eo, h7, h8, E, bw, g int32
	var h9, Y, ia, ep, eq, er, es, bx, et, by, F, G, bz, ib, ic, eu int32
	var ev, ew, Z, aa, id, ie, ig, r, ex, ih, ey, ez, eA, bA, bB, bC int32
	var bD, ii, ij, eB, eC, bE, bF, ik, bG, il, bH, im, in, io, bI, eD int32
	var ip, iq, ir, l, eE, is, bJ, H, bK, eF, bL, it, bM, iu, iv, eG int32
	var iw, bN, eH, eI, eJ, eK, bO, ix, bP, eL, bQ, iy, bR, iz, iA, eM int32
	var iB, eN, eO, eP, iC, I, iD, iE, eQ, iF, bS, eR, bT, iG, bU, iH int32
	var iI, eS, iJ, bV, eT, eU, iK, eV, iL, h, i, iM, iN, iO, J, iP int32
	var iQ, s, iR, eW, eX, eY, eZ, iS, iT, bW, bX, iU, e0 int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fd, fj, fr, fy, fC, fH, fL, fU, fY, ga, gg, gr, gv, gA, gE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gJ, gP, gU, gY, g3, g8, hf, hl, hp, hF, hK, hX, h3, im, iu, iz
	_ = iH
	e1 = m.G0
	b = e1 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e2 != 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(e4-16)))
	if e == 0 {
		goto t
	}
	b0 = 12
	b1 = b + 144
	m.StepsLeft = c - 1
	e8 = Fn5063(m, b1, b0, 0)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 12
	b2 = t + fa
	fb = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fb
	iV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = iV
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if b3 == 1 {
		goto u
	}
	b8 = t
	ab = b0
	b9 = b3
v:
	if b9&255 == 2 {
		goto w
	}
x:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fn
	if cd != 0 {
		goto y
	}
	ce = 8895888
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 9020138, b+128)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cf != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	O = f3
	j = 0
	ax = f2 * 24
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ax != 0 {
		goto D
	}
	if j == 0 {
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hd != 0 {
		goto E
	}
	B = j
F:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ht&64 != 0 {
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)))
	dX = hu - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4982(m, B)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	hw = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	V = hx
	ba = hw * 24
	p = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ba != 0 {
		goto H
	}
	if p != 0 {
		goto I
	}
J:
	D = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if D == 0 {
		goto d
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hO&64 != 0 {
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = hP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4982(m, D)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
d:
	ec = *(*int32)(unsafe.Add(a, _consts[51]))
	hR = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	W = hS
	bm = hR * 24
	q = 1
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bm != 0 {
		goto L
	}
	if q&1 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	eo = *(*int32)(unsafe.Add(a, _consts[52]))
	h7 = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	E = h8
	bw = h7 * 24
	g = 0
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw != 0 {
		goto P
	}
	if g != 0 {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto e
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if iD&64 != 0 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	eQ = iE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	if eQ != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4982(m, I)
	a = m.M
	c = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bS == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = eR + 2
	iG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bT) < uint32(iG) {
		bV = bT
		eT = bS
		eU = eR
		goto T
	}
	bU = bT
U:
	m.StepsLeft = c - 1
	iH = Fn5063(m, b+144, bU, 0)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bV = bU
	eT = eS
	eU = iJ
T:
	iK = 2685
	*(*uint16)(unsafe.Add(a, uint32(eT+eU)+16)) = uint16(iK)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(eV+bV)+16)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bV
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(iM) <= uint32(i) {
		goto V
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iN&64 != 0 {
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if iO != 1 {
		goto j
	}
	m.StepsLeft = c - 1
	J = Fn5035(m, h, 1, i, 24)
	a = m.M
	c = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = iQ & -513
	bW = J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bX = bW
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	iU = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if iU&64 != 0 {
		goto X
	}
	e0 = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e0
f:
	m.G0 = b + 160
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	Fn689(m)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return
t:
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	if bY != 0 {
		goto Z
	}
aa:
	bZ = 0
	m.StepsLeft = c - 1
	Fn4521(m, bZ, 8459948, bZ)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto f
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	e6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if e5 == e6 {
		goto f
	}
	goto aa
u:
	b4 = 24
	fc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fc) <= uint32(b4) {
		goto ab
	}
	K = t
	b6 = 12
ac:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 24
	b7 = K + b6
	fg = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fg
	iW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = iW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	b8 = K
	ab = b4
	b9 = fh
	goto v
ab:
	m.StepsLeft = c - 1
	fd = Fn5063(m, b1, 24, 0)
	a = m.M
	c = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ff = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	K = b5
	b6 = ff
	goto ac
w:
	ac = ab + 11
	fi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fi) <= uint32(ac) {
		goto ad
	}
	ad = b8
	cb = ab
ae:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	cc = ad + cb
	fm = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cc)+23)) = fm
	iX = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = iX
	goto x
ad:
	m.StepsLeft = c - 1
	fj = Fn5063(m, b+144, ac, 0)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ad = ca
	cb = fl
	goto ae
y:
	ce = cd
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = cg + 20
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(af) < uint32(fq) {
		ci = cg
		ah = af
		L = ae
		goto ag
	}
	ag = af
ah:
	m.StepsLeft = c - 1
	fr = Fn5063(m, b+144, ag, 0)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ft
	ah = ag
	L = ch
ag:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	ai = ci + L
	fu = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fu
	iY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = iZ
	n = cf
	aj = ah
	cj = L
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck != 0 {
		goto aj
	}
	aw = aj + 4
	fX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fX) <= uint32(aw) {
		goto ak
	}
	cP = cj
	cQ = aj
al:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP)+16)) = 175972384
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = aw
	goto B
af:
	ag = 20
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 8989496, b+112)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	switch fw - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	if d == 0 {
		goto ap
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = cB + 5
	fK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(aq) < uint32(fK) {
		cD = d
		cE = aq
		cF = cB
		goto aq
	}
	ar = aq
ar:
	m.StepsLeft = c - 1
	fL = Fn5063(m, b+144, ar, 0)
	a = m.M
	c = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fN = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = cC
	cE = ar
	cF = fN
aq:
	cG = cD + cF
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+20)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = fP
	N = cE
g:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = N
	cH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cH != 0 {
		goto as
	}
at:
	cI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cI != 0 {
		goto au
	}
av:
	as = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if as == 0 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cJ + 4
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(at) < uint32(fT) {
		cL = as
		av = at
		cM = cJ
		goto ax
	}
	au = at
ay:
	m.StepsLeft = c - 1
	fU = Fn5063(m, b+144, au, 0)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	av = au
	cM = fW
ax:
	*(*int32)(unsafe.Add(a, uint32(cL+cM)+16)) = 173875241
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = av
	n = n + 16
	aj = av
	cj = cN
	goto ai
ao:
	if d == 0 {
		goto az
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = cw + 8
	fG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ao) < uint32(fG) {
		cy = d
		cz = ao
		cA = cw
		goto aA
	}
	ap = ao
aB:
	m.StepsLeft = c - 1
	fH = Fn5063(m, b+144, ap, 0)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fJ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = ap
	cA = fJ
aA:
	*(*int64)(unsafe.Add(a, uint32(cy+cA)+16)) = 7809644653626814543
	N = cz
	goto g
an:
	if d == 0 {
		goto aC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = cq + 9
	fB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(am) < uint32(fB) {
		cs = d
		ct = am
		cu = cq
		goto aD
	}
	an = am
aE:
	m.StepsLeft = c - 1
	fC = Fn5063(m, b+144, an, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = an
	cu = fE
aD:
	cv = cs + cu
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+24)) = uint8(fF)
	i0 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = i0
	N = ct
	goto g
am:
	if d == 0 {
		goto aF
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = cl + 8
	fx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ak) < uint32(fx) {
		cn = d
		co = ak
		cp = cl
		goto aG
	}
	al = ak
aH:
	m.StepsLeft = c - 1
	fy = Fn5063(m, b+144, al, 0)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fA = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	co = al
	cp = fA
aG:
	*(*int64)(unsafe.Add(a, uint32(cn+cp)+16)) = 7234314173708068178
	N = co
	goto g
aF:
	al = 8
	goto aH
aC:
	an = 9
	goto aE
az:
	ap = 8
	goto aB
ap:
	ar = 5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 8524006, b+96)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 8524006, b+80)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto av
aw:
	au = 4
	goto ay
ak:
	m.StepsLeft = c - 1
	fY = Fn5063(m, b+144, aw, 0)
	a = m.M
	c = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f0 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = cO
	cQ = f0
	goto al
D:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if f4 == 0 {
		a4 = j
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if f5 != f6 {
		a4 = j
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	m.StepsLeft = c - 1
	Fn5066(m, b+152, 8911941, b - -64)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ay == 7 {
		goto aI
	}
	if ay&1 != 0 {
		goto aJ
	}
	aG = ay
	aH = 9059171
aK:
	if aG&2 != 0 {
		goto aL
	}
	c3 = aH
	c4 = aG
aM:
	if c4&4 != 0 {
		goto aN
	}
aO:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto aP
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = gp
	c5 = aI
aQ:
	aK = aJ + 4
	gq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aK) < uint32(gq) {
		c7 = aJ
		c8 = c5
		o = aK
		goto aR
	}
	aL = aK
aS:
	m.StepsLeft = c - 1
	gr = Fn5063(m, b+152, aL, 0)
	a = m.M
	c = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = gt
	c8 = c6
	o = aL
aR:
	*(*int32)(unsafe.Add(a, uint32(c7+c8)+16)) = 173875262
	aM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gu != 0 {
		goto aT
	}
	aR = o + 19
	if uint32(aN) <= uint32(aR) {
		goto aU
	}
	aS = aM
	dm = o
aV:
	aT = aS + dm
	gM = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aT)+31)) = gM
	i3 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = i4
	w = aS
	k = aR
aW:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if gN != 1 {
		goto aX
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if gO != 0 {
		goto aY
	}
	aX = k + 19
	if uint32(Q) <= uint32(aX) {
		goto aZ
	}
	aY = w
	dA = k
a0:
	aZ = aY + dA
	g6 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+31)) = g6
	i7 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = i8
	a0 = aX
	a1 = aY
a1:
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a2 = a0
	dB = a1
	dC = g7
a2:
	a3 = a2 + 6
	if uint32(dC) <= uint32(a3) {
		goto a3
	}
	dE = dB
	dF = a2
a4:
	dG = dF + dE
	hb = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+20)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dG)+16)) = hc
	dH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = a3
	a4 = dH
l:
	dI = 24
	O = O + dI
	j = a4
	ax = ax - dI
	goto C
aI:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto a5
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = cS + 3
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aA) < uint32(f9) {
		aC = aA
		cU = cS
		cV = az
		goto a6
	}
	aB = aA
a7:
	m.StepsLeft = c - 1
	ga = Fn5063(m, b+152, aB, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aC = aB
	cU = gc
	cV = cT
a6:
	cW = cU + cV
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+18)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(ge)
	cX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aC
	aJ = aC
	c5 = cX
	goto aQ
a5:
	aB = 3
	goto a7
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aD == 0 {
		goto a8
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = cY + 4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aE) < uint32(gf) {
		c0 = aD
		c1 = cY
		c2 = aE
		goto a9
	}
	aF = aE
ba:
	m.StepsLeft = c - 1
	gg = Fn5063(m, b+152, aF, 0)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gi = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = gi
	c2 = aF
a9:
	*(*int32)(unsafe.Add(a, uint32(c0+c1)+16)) = 1380275029
	gj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = c2
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	aG = gk
	aH = 8966688
	goto aK
a8:
	aF = 4
	goto ba
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	m.StepsLeft = c - 1
	Fn5066(m, b+152, 8843407, b+48)
	a = m.M
	c = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c3 = 8966688
	c4 = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	m.StepsLeft = c - 1
	Fn5066(m, b+152, 8855402, b+32)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto aO
aP:
	aL = 4
	goto aS
aT:
	u = o + 17
	if uint32(aN) <= uint32(u) {
		goto bb
	}
	P = aM
	da = o
	db = aN
bc:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = u
	aO = P + da
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(gz)
	i1 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = i2
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	v = aP + u
	if uint32(db) <= uint32(v) {
		goto bd
	}
	de = P
	df = u
be:
	if aP != 0 {
		goto bf
	}
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = v
	aQ = v + 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gD) <= uint32(aQ) {
		goto bh
	}
	dj = dh
	dk = v
bi:
	gH = 2599
	*(*uint16)(unsafe.Add(a, uint32(dj+dk)+16)) = uint16(gH)
	gI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = gI
	k = aQ
	goto aW
bb:
	m.StepsLeft = c - 1
	gv = Fn5063(m, b+152, u, 0)
	a = m.M
	c = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gy = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	P = c9
	da = gy
	db = gx
	goto bc
bd:
	m.StepsLeft = c - 1
	gA = Fn5063(m, b+152, v, 0)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gC = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = gC
	goto be
bf:
	dg = 16
	base.MemoryCopy(m, de+df+dg, dc+dg, aP)
	goto bg
bh:
	m.StepsLeft = c - 1
	gE = Fn5063(m, b+152, aQ, 0)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gG = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = gG
	goto bi
aU:
	m.StepsLeft = c - 1
	gJ = Fn5063(m, b+152, aR, 0)
	a = m.M
	c = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gL = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	aS = dl
	dm = gL
	goto aV
aX:
	a2 = k
	dB = w
	dC = Q
	goto a2
aY:
	x = k + 17
	if uint32(Q) <= uint32(x) {
		goto bj
	}
	R = w
	do = k
	dp = Q
bk:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = x
	aU = R + do
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(gT)
	i5 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = i6
	dq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	y = aV + x
	if uint32(dp) <= uint32(y) {
		goto bl
	}
	ds = R
	dt = x
bm:
	if aV != 0 {
		goto bn
	}
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = y
	aW = y + 2
	gX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gX) <= uint32(aW) {
		goto bp
	}
	dx = dv
	dy = y
bq:
	g1 = 2599
	*(*uint16)(unsafe.Add(a, uint32(dx+dy)+16)) = uint16(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a0 = aW
	a1 = g2
	goto a1
bj:
	m.StepsLeft = c - 1
	gP = Fn5063(m, b+152, x, 0)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	R = dn
	do = gS
	dp = gR
	goto bk
bl:
	m.StepsLeft = c - 1
	gU = Fn5063(m, b+152, y, 0)
	a = m.M
	c = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = gW
	goto bm
bn:
	du = 16
	base.MemoryCopy(m, ds+dt+du, dq+du, aV)
	goto bo
bp:
	m.StepsLeft = c - 1
	gY = Fn5063(m, b+152, aW, 0)
	a = m.M
	c = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = g0
	goto bq
aZ:
	m.StepsLeft = c - 1
	g3 = Fn5063(m, b+152, aX, 0)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aY = dz
	dA = g5
	goto a0
a3:
	m.StepsLeft = c - 1
	g8 = Fn5063(m, b+152, a3, 0)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ha = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = ha
	goto a4
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = dJ + 11
	he = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(a6) < uint32(he) {
		z = a5
		dL = dJ
		S = j
		A = a6
		goto bs
	}
	a7 = a6
bt:
	m.StepsLeft = c - 1
	hf = Fn5063(m, b+144, a7, 0)
	a = m.M
	c = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hh = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = dK
	dL = hh
	S = hi
	A = a7
bs:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	dM = z + dL
	hj = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(dM)+23)) = hj
	i9 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(dM)+16)) = i9
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto m
	}
	U = A + T
	hk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(hk) <= uint32(U) {
		goto bu
	}
	dO = z
	dP = A
bv:
	if T != 0 {
		goto bw
	}
bx:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = U
	dS = dR
	a8 = U
by:
	a9 = a8 + 4
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ho) <= uint32(a9) {
		goto bz
	}
	dU = dS
	dV = a8
bA:
	*(*int32)(unsafe.Add(a, uint32(dU+dV)+16)) = 175972384
	hs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hs)+12)) = a9
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW == 0 {
		goto c
	}
	B = dW
	goto F
br:
	a7 = 11
	goto bt
m:
	dS = z
	a8 = A
	goto by
bu:
	m.StepsLeft = c - 1
	hl = Fn5063(m, b+144, U, 0)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hn = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = dN
	dP = hn
	goto bv
bw:
	dQ = 16
	base.MemoryCopy(m, dO+dP+dQ, S+dQ, T)
	goto bx
bz:
	m.StepsLeft = c - 1
	hp = Fn5063(m, b+144, a9, 0)
	a = m.M
	c = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hr = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	dV = hr
	goto bA
H:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if hy == 0 {
		bc = p
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	hA = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if hz != int32(uint32(hA)>>8) {
		bc = p
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = c - 1
	Fn22932(m, b+152, hB, bb, 9018235)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bc = p + 1
n:
	dZ = 24
	V = V + dZ
	ba = ba - dZ
	p = bc
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 9019924, b+16)
	a = m.M
	c = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bd == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if C == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		goto bB
	}
	bg = C
bC:
	m.StepsLeft = c - 1
	hF = Fn5063(m, b+144, bg, 0)
	a = m.M
	c = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hH = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bh = bg
	d2 = d1
	d3 = hH
bD:
	if C != 0 {
		goto bE
	}
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bh
	bj = bh
	d6 = d5
bG:
	bk = bj + 4
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bk) < uint32(hJ) {
		d8 = bj
		d9 = d6
		ea = bk
		goto bH
	}
	bl = bk
bI:
	m.StepsLeft = c - 1
	hK = Fn5063(m, b+144, bl, 0)
	a = m.M
	c = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = hM
	d9 = d7
	ea = bl
bH:
	*(*int32)(unsafe.Add(a, uint32(d8+d9)+16)) = 175972384
	hN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = ea
	goto J
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto bJ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = hI
	d6 = bi
	goto bG
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = d0 + C
	hE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bf) < uint32(hE) {
		bh = bf
		d2 = be
		d3 = d0
		goto bD
	}
	bg = bf
	goto bC
bE:
	d4 = 16
	base.MemoryCopy(m, d2+d3+d4, bd+d4, C)
	goto bF
bJ:
	bl = 4
	goto bI
L:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if hT == 0 {
		X = q
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hU != 1 {
		X = q
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bn)+60))
	if hV != e {
		X = q
		goto h
	}
	if q&1 != 0 {
		goto bK
	}
bL:
	eh = 0
	m.StepsLeft = c - 1
	Fn22684(m, b+144, bn, eh, 9018235)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	X = eh
h:
	ei = 24
	W = W + ei
	bm = bm - ei
	q = X
	goto K
bK:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo == 0 {
		goto bM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = ed + 17
	hW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bp) < uint32(hW) {
		br = bo
		ef = ed
		eg = bp
		goto bN
	}
	bq = bp
bO:
	m.StepsLeft = c - 1
	hX = Fn5063(m, b+144, bq, 0)
	a = m.M
	c = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hZ = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	br = ee
	ef = hZ
	eg = bq
bN:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = eg
	bs = br + ef
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+32)) = uint8(h0)
	ja = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = jb
	goto bL
bM:
	bq = 17
	goto bO
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bt == 0 {
		goto bP
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ej + 4
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bu) < uint32(h2) {
		el = bt
		em = bu
		en = ej
		goto bQ
	}
	bv = bu
bR:
	m.StepsLeft = c - 1
	h3 = Fn5063(m, b+144, bv, 0)
	a = m.M
	c = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h5 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = ek
	em = bv
	en = h5
bQ:
	*(*int32)(unsafe.Add(a, uint32(el+en)+16)) = 175972384
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = em
	goto N
bP:
	bv = 4
	goto bR
P:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if h9 == 0 {
		l = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ia != 1 {
		l = g
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+324))
	if ep == 0 {
		l = g
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E+20)))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	es = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = 0
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if et == bx {
		Z = es
		aa = bx
		goto i
	}
	by = er + 1
	F = es
	G = et
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		goto bT
	}
	if G == bz {
		goto p
	}
	m.StepsLeft = c - 1
	ib = Fn23599(m, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ic = Fn23599(m, bz)
	a = m.M
	c = m.StepsLeft
	if ib == ic {
		goto p
	}
	Z = F
	aa = G
i:
	m.StepsLeft = c - 1
	id = Fn23599(m, aa)
	a = m.M
	c = m.StepsLeft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = c - 1
	ig = Fn23599(m, ie)
	a = m.M
	c = m.StepsLeft
	if id-ig != 0 {
		l = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if r != ih {
		l = g
		goto b
	}
	ey = 16
	ez = ex + ey
	eA = eq + ey
	if ez == eA {
		goto bU
	}
	bA = ez
	bB = eA
	bC = r
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bC == 0 {
		goto bW
	}
	bD = 1
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[86]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[86]))))
	if eB == eC {
		bA = bA + bD
		bB = bB + bD
		bC = bC - bD
		goto bV
	}
	bE = eB - eC
q:
	if bE != 0 {
		l = g
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto bX
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ik + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(bG) < uint32(il) {
		bI = bG
		eD = bF
		goto bY
	}
	bH = bG
bZ:
	m.StepsLeft = c - 1
	im = Fn5063(m, b+152, bH, 0)
	a = m.M
	c = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bI = bH
	eD = io
bY:
	ip = 10
	*(*uint8)(unsafe.Add(a, uint32(bI+eD+15))) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = bI
	m.StepsLeft = c - 1
	Fn22821(m, b+152, Y, 0, 9018235)
	a = m.M
	c = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	l = g + 1
b:
	eE = 24
	E = E + eE
	bw = bw - eE
	g = l
	goto O
b0:
	Z = ev
	aa = bx
	goto i
bT:
	Z = F
	aa = G
	goto i
p:
	eu = 1
	ev = F + eu
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ew != 0 {
		by = by + eu
		F = ev
		G = ew
		goto bS
	}
	goto b0
bU:
	bE = 0
	goto q
bW:
	bE = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto q
bX:
	bH = 1
	goto bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn5066(m, b+144, 8389352, b)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bJ == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if H == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto b1
	}
	bM = H
b2:
	m.StepsLeft = c - 1
	iu = Fn5063(m, b+144, bM, 0)
	a = m.M
	c = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iw = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bN = bM
	eH = iw
	eI = eG
b3:
	if H != 0 {
		goto b4
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = bN
	bP = bN
	eL = eK
b6:
	bQ = bP + 4
	iy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bQ) < uint32(iy) {
		eN = bP
		eO = eL
		eP = bQ
		goto b7
	}
	bR = bQ
b8:
	m.StepsLeft = c - 1
	iz = Fn5063(m, b+144, bR, 0)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iB = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = iB
	eO = eM
	eP = bR
b7:
	*(*int32)(unsafe.Add(a, uint32(eN+eO)+16)) = 175972384
	iC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iC)+12)) = eP
	goto R
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bO == 0 {
		goto b9
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = ix
	eL = bO
	goto b6
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = eF + H
	it = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bL) < uint32(it) {
		bN = bL
		eH = eF
		eI = bK
		goto b3
	}
	bM = bL
	goto b2
b4:
	eJ = 16
	base.MemoryCopy(m, eH+eI+eJ, bJ+eJ, H)
	goto b5
b9:
	bR = 4
	goto b8
S:
	bU = 2
	goto U
V:
	bX = h
	goto W
j:
	m.StepsLeft = c - 1
	s = Fn5030(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(i) < uint32(eW) {
		goto ca
	}
	eX = eW
cb:
	eY = eX + 1
	if eY != 0 {
		goto cc
	}
cd:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iS&64 != 0 {
		bW = s
		goto k
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iT - 1
	bW = s
	goto k
ca:
	eX = i
	goto cb
cc:
	eZ = 16
	base.MemoryCopy(m, s+eZ, h+eZ, eY)
	goto cd
X:
	e0 = 6
	goto Y
}
