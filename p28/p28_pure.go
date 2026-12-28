//go:build !arm64 && !amd64

package p28

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p22"
	"unsafe"
)

func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, gv, c, gw, gx, aA, Z, b7, gy, b8, b9, a7, a8, gz, gA, ca int32
	var l, cb, cc, aB, a9, gB, aC, gC, gD, gE, gF, cd, ba, gG, ce, aD int32
	var bb, gH, cf, bc, bd, be, cg, ch, ci, bf, cj, bg, ck, h, gI, gJ int32
	var gK, gL, gM, gN, cl, cm, bh, gO, gP, cn, co, aE, cp, cq, gQ, v int32
	var cr, gR, cs, ct, gS, gT, gU, gV, cu, gW, cv, cw, gX, cx, gY, w int32
	var cy, gZ, cz, g0, g1, g2, g3, cA, aa, g4, g5, g6, g7, cB, cC, bi int32
	var cD, cE, cF, g8, cG, g9, x, cH, ha, cI, hb, hc, hd, he, hf, hg int32
	var hh, hi, cJ, cK, cL, cM, y, ab, n, ac, ad, k, ae, bj, aF, bk int32
	var cN, hj, hk, cO, hl, hm, cP, bl, r, bm, cQ, hn, ho, hp, hq, hr int32
	var hs, af, ht, e, bn, cR, o, hu, hv, cS, hw, hx, cT, bo, s, bp int32
	var cU, hy, hz, hA, hB, hC, hD, aG, hE, bq, i, hF, j, ag, cV, hG int32
	var cW, cX, cY, hH, hI, br, cZ, hJ, c0, c1, c2, hK, hL, bs, c3, hM int32
	var c4, c5, c6, hN, hO, bt, c7, hP, c8, c9, da, hQ, hR, db, hS, f int32
	var hT, hU, ah, hV, dc, hW, dd, hX, de, df, hY, dg, dh, di, hZ, dj int32
	var h0, z, dk, h1, dl, h2, h3, h4, h5, aH, h6, ai, dm, h7, dn, bu int32
	var do, h8, h9, ia, dp, bv, ib, ic, dq, dr, aI, id, ds, dt, ie, A int32
	var du, ig, dv, dw, ih, ii, ij, ik, dx, il, dy, dz, im, dA, in, B int32
	var dB, io, dC, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, C int32
	var iB, iC, dD, dE, dF, iD, iE, bw, aJ, iF, dG, iG, iH, iI, dH, dI int32
	var dJ, iJ, iK, bx, aK, iL, dK, iM, iN, iO, dL, dM, dN, iP, iQ, by int32
	var aL, iR, dO, iS, iT, iU, iV, dP, dQ, dR, dS, iW, dT, iX, D, dU int32
	var iY, dV, iZ, i0, i1, i2, i3, i4, i5, d, i6, i7, aM, i8, E, dW int32
	var i9, dX, bz, dY, ja, dZ, jb, d0, jc, d1, d2, jd, je, d3, d4, aN int32
	var jf, d5, d6, jg, F, d7, jh, d8, d9, ji, jj, jk, jl, ea, jm, eb int32
	var ec, jn, ed, jo, G, ee, jp, ef, jq, jr, js, jt, H, aO, bA, ju int32
	var jv, I, bB, jw, aj, jx, eg, jy, eh, jz, ei, ej, jA, jB, ek, el int32
	var aP, jC, em, en, jD, J, eo, jE, ep, eq, jF, jG, jH, jI, jJ, er int32
	var jK, es, et, eu, jL, ev, jM, K, ew, jN, ex, jO, jP, jQ, jR, p int32
	var aQ, L, jS, ey, jT, ez, jU, eA, eB, jV, eC, eD, eE, jW, eF, jX int32
	var N, eG, jY, eH, jZ, j0, j1, j2, j3, t, eI, aR, j4, j5, j6, eJ int32
	var j7, aS, j8, j9, eK, ka, kb, eL, eM, ak, eN, eO, kc, kd, ke, al int32
	var eP, kf, eQ, kg, kh, O, eR, ki, eS, kj, aT, eT, eU, eV, kk, kl int32
	var km, eW, kn, ko, kp, kq, eX, eY, eZ, e0, kr, am, e1, ks, e2, kt int32
	var ku, kv, kw, kx, an, aU, e3, e4, e5, e6, ky, e7, kz, P, e8, kA int32
	var e9, kB, kC, kD, kE, kF, ao, kG, fa, fb, fc, bC, fd, kH, ap, fe int32
	var kI, ff, kJ, kK, kL, kM, kN, bD, bE, bF, aV, kO, fg, fh, fi, kP int32
	var fj, kQ, Q, fk, kR, fl, kS, kT, kU, kV, fm, fn, fo, fp, fq, fr int32
	var fs, kW, ft, kX, R, fu, kY, fv, kZ, k0, k1, k2, k3, u, fw, g int32
	var k4, fx, k5, k6, k7, k8, aq, bG, bH, k9, la, fy, ar, lb, fz, as int32
	var aW, S, lc, ld, bI, le, fA, bJ, fB, fC, lf, aX, bK, aY, lg, lh int32
	var li, fD, lj, lk, ll, lm, ln, lo, lp, lq, bL, lr, ls, fE, lt, fF int32
	var fG, lu, fH, fI, q, at, bM, fJ, lv, lw, au, bN, fK, lx, fL, bO int32
	var fM, aZ, a0, ly, fN, lz, lA, fO, bP, fP, bQ, av, lB, fQ, lC, fR int32
	var T, lD, lE, bR, lF, lG, lH, a1, a2, lI, bS, lJ, lK, fS, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, bT, lT, lU, fT, lV, fU, fV, lW, fW, fX int32
	var lX, fY, lY, bU, fZ, a3, bV, bW, U, V, a4, aw, f0, bX, f1, lZ int32
	var f2, l4, l5, f3, l6, f4, f5, l7, l8, f6, bY, f7, f8, f9, l9, a5 int32
	var bZ, a6, ma, mb, mc, ga, md, b0, b1, me, gb, mf, mg, mh, mi, mj int32
	var mk, ml, mm, gc, gd, mn, mo, ge, b2, mp, gf, mq, mr, ms, mt, mu int32
	var ax, mv, mw, mx, my, mz, gg, mA, mB, b3, W, gh, mC, ay, gi, gj int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, gk, mM, mN, mO, mP, gl, gm int32
	var mQ, b4, mR, gn, gp, gq, gr, mS, az, gs, mT, gt, mU, mV, mW, mX int32
	var mY, mZ, m0, X, Y, m1, m2, gu, m3, m4, m5, m6, b5, m7 int32
	var m8, m9, na, nb, nc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gO, hg, ib, iv, iz, iH, iN, iT, i4, jd, jA, kn, kp, le, lk
	_, _, _, _ = lF, lM, mg, mE
	b6 = 0
	gv = m.G0
	c = gv - 48
	m.G0 = c
	m.StepsLeft = b - 1
	gw = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gw
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if aA == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z != 0 {
		goto ac
	}
ad:
	if l1 == 0 {
		goto ae
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	cJ = hi
	cK = aA
af:
	cL = l2 & 2
	cM = 0
	y = cK
	ab = cM
	n = cM
	ac = cJ
	ad = b6
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac
	ae = ab
	bj = 0
	aF = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	if base.B2i32(k == bk)|base.B2i32(base.B2i32(l3 == bk)|base.B2i32(aF < l3) == bk) != 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cN == 0 {
		goto ah
	}
	e = k
	bn = cN
ai:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if o == 0 {
		goto aj
	}
	if cR&16777216 == 0 {
		bq = bn
		i = o
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hu != 0 {
		aG = o
		goto i
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if hv != 8 {
		aG = o
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	hx = *(*int32)(unsafe.Add(a, _consts[2]))
	if hw != hx {
		aG = o
		goto i
	}
	bo = o + 32
	bp = cS
	cT = bo
	s = bp
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	hy = *(*int32)(unsafe.Add(a, uint32(s)+128))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+128))
	if hz != 0 {
		goto al
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hC)+32)) = cU
	hD = *(*int32)(unsafe.Add(a, uint32(s)+48))
	aG = hD
i:
	hE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = hE
	i = aG
t:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hF == 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ag&252 != 204 {
		goto b
	}
	cV = 0
	hG = base.B2i32(ag == 204)
	if ag == 204 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	cX = j + 4
	cY = 0
	if base.I32_popcnt(cW) != 1 {
		br = cY
		goto v
	}
	switch base.I32_ctz(cW) {
	case 0:
		goto am
	case 1, 2, 3:
		goto an
	default:
		br = cY
	}
v:
	cZ = br
ao:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if hJ == 0 {
		goto b
	}
	if uint32(ag) < 206 {
		goto u
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	c1 = j + 8
	c2 = 0
	if base.I32_popcnt(c0) != 1 {
		bs = c2
		goto w
	}
	switch base.I32_ctz(c0) {
	case 0:
		goto ap
	case 1, 2, 3:
		goto aq
	default:
		bs = c2
	}
w:
	c3 = bs
ar:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+8)))
	if hM == 0 {
		goto b
	}
	if ag == 207 {
		goto as
	}
	c8 = cV
at:
	c9 = c8
	da = 1
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[3]))
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	db = *(*int32)(unsafe.Add(a, uint32(hQ+hR<<2)))
	if y != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	f = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, f)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(db)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if hV&64 != 0 {
		goto ax
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hW + 1
	dd = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	de = hX
	df = dd
ay:
	hY = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	di = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dh + di
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = dh * 24
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = dj + h0
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	dk = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dk
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = (dk | h1) << 2
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dl+h2)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h4+dl))) = dj
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h5 + di
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH == 0 {
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if h6 == 1 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+104))
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+24)))
	if h7 == 149 {
		goto az
	}
	bu = dm + 20
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if h8&64 == 0 {
		goto aA
	}
	dp = ai
	bv = 6
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	ib = 57621668
	ic = *(*int32)(unsafe.Add(a, _consts[4]))
	dq = *(*int32)(unsafe.Add(a, uint32(ic)))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dr + aI
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = 24
	dt = dr * ds
	ie = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = dt + ie
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	du = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = du
	ig = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = 2
	dw = (du | ig) << (uint(dv) % 32)
	ih = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(dw+ih)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ij+dw))) = dt
	ik = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ik + aI
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dx
	il = *(*int32)(unsafe.Add(a, _consts[4]))
	dy = *(*int32)(unsafe.Add(a, uint32(il)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dz + aI
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = dz * ds
	in = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = dA + in
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	dB = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dB
	io = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dC = (dB | io) << (uint(dv) % 32)
	ip = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(dC+ip)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ir+dC))) = dA
	is = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = is + aI
	if ae == 0 {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, _consts[4]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.StepsLeft = b - 1
	iv = Fn4612(m, ae, iu)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[4]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	m.StepsLeft = b - 1
	iz = Fn4612(m, ae, iy)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
j:
	if cL == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i4 = Fn4605(m, i3, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, d)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aM == 0 {
		goto k
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if i8 == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(aM)+104))
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+24)))
	if i9 == 149 {
		goto aE
	}
	bz = dW + 20
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	dY = *(*int32)(unsafe.Add(a, uint32(bz)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ja&64 != 0 {
		goto aF
	}
	jb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = jb + 1
	d0 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = d0
	d2 = jc
aG:
	jd = 57621668
	je = *(*int32)(unsafe.Add(a, _consts[4]))
	d3 = *(*int32)(unsafe.Add(a, uint32(je)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4 + aN
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = 24
	d6 = d4 * d5
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = d6 + jg
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	d7 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d7
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = 2
	d9 = (d7 | jh) << (uint(d8) % 32)
	ji = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(d9+ji)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jk+d9))) = d6
	jl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl + aN
	ea = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ea
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	eb = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec + aN
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = ec * d5
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ed + jo
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	ee = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ee
	jp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ef = (ee | jp) << (uint(d8) % 32)
	jq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ef+jq)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(js+ef))) = ed
	jt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jt + aN
	p = E
l:
	if bj != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if L == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if jS&64 != 0 {
		goto aH
	}
	jT = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = jT + 1
	ez = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = jU
	eB = ez
aI:
	jV = *(*int32)(unsafe.Add(a, _consts[4]))
	eC = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eD + eE
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = eD * 24
	jX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = eF + jX
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = eC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	eG = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eG
	jY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = (eG | jY) << 2
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(eH+jZ)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+eH))) = eF
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j2 + eE
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j3 == 8 {
		goto aJ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eM == 0 {
		goto aK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	eN = 28
	eO = 12
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if kc&64 != 0 {
		bD = ak
		bE = eN
		bF = eO
		aV = 6
		goto A
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = kd + 1
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = ke
	bE = eN
	bF = eO
	aV = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	kO = *(*int32)(unsafe.Add(a, _consts[4]))
	fg = *(*int32)(unsafe.Add(a, uint32(kO+bF)))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fh + fi
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = fh * 24
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = fj + kQ
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = kP
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	fk = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = fk
	kR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fl = (fk | kR) << 2
	kS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(fl+kS)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kU+fl))) = fj
	kV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kV + fi
	fm = bE
aL:
	fn = *(*int32)(unsafe.Add(a, _consts[4]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+fm)))
	fp = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fq + fr
	fs = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = fq * 24
	kX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = ft + kX
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	fu = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = fu
	kY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = (fu | kY) << 2
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(fv+kZ)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k1+fv))) = ft
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k2 + fr
aK:
	if cL != 0 {
		goto m
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if k3 == 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	fH = 10715036
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	b2 = fH
aN:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if mp&8 == 0 {
		b4 = b2
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+5)))
	if mq&64 == 0 {
		b4 = b2
		goto B
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+32))
	m.StepsLeft = b - 1
	mu = Fn262(m, mt, 8544148, 18, mr)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	mv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(mv) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	mw = Fn4586(m, ax)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = mw
	my = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if my&64 != 0 {
		goto C
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = mz - 1
C:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	b3 = mA * 24
	W = mB
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 != 0 {
		goto aP
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = mQ
B:
	mR = *(*int32)(unsafe.Add(a, _consts[4]))
	gn = *(*int32)(unsafe.Add(a, uint32(mR)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gp + gq
	nc = *(*int64)(unsafe.Add(a, uint32(c)+4))
	gr = gp * 24
	mS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = gr + mS
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = gn
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = nc
	*(*int32)(unsafe.Add(a, uint32(az))) = b4
	gs = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = gs
	mT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gt = (gs | mT) << 2
	mU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(gt+mU)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mW+gt))) = gr
	mX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mX + gq
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	mZ = Fn4607(m, mY, c)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if mZ == -1 {
		goto D
	}
	X = d
	Y = aF + 1
aQ:
	m1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if m1 != 0 {
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if base.B2i32(i == 0)|bj|base.B2i32(m2&196608 != 131072) != 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gu == 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if m3 == 1 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(i)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+24)))
	if m5 != 73 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	k = e
	ae = X
	bj = 1
	aF = Y
	goto ag
a:
	m.StepsLeft = b
	return
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ac:
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	gy = 57624772
	*(*int64)(unsafe.Add(a, _consts[1])) = -4294967296
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b8 != 0 {
		goto aR
	}
	b9 = 57623824
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a7 == 0 {
		goto aT
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if a8 != 0 {
		goto aU
	}
aV:
	b9 = a7 + 32
	goto aS
E:
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == -1 {
		goto aW
	}
	ce = cb
aX:
	aD = ce
aY:
	if l == 0 {
		goto F
	}
	if Z == l {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bb != gH {
		goto G
	}
	cf = 16
	bc = 0
	if bb == bc {
		bg = bc
		goto H
	}
	bd = l + cf
	be = Z + cf
	cg = bb
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ch == ci {
		goto a1
	}
	bg = ch - ci
H:
	ck = base.B2i32(bg == 0)
a2:
	if ck == 0 {
		goto G
	}
	if aD == b7 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	h = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if gK&64 != 0 {
		goto a3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gL + 1
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = gN
	cm = gM
	bh = 262
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	gO = 57621668
	gP = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = *(*int32)(unsafe.Add(a, uint32(gP)))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = co + aE
	cp = 24
	cq = co * cp
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = cq + gQ
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	cr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = 2
	ct = (cr | gR) << (uint(cs) % 32)
	gS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(ct+gS)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(gU+ct))) = cq
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gV + aE
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	gW = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cw + aE
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = cw * cp
	gY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = cx + gY
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	cy = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cy
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cz = (cy | gZ) << (uint(cs) % 32)
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(cz+g0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(g2+cz))) = cx
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g3 + aE
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(cA)+332))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if g4&64 == 0 {
		goto a5
	}
	cB = aa
	cC = cA
	bi = 6
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cE + cF
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = cE * 24
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = cG + g9
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cH
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = (cH | ha) << 2
	hb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(cI+hb)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(hd+cI))) = cG
	he = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = he + cF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hg = Fn4605(m, hf, c)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, _consts[6])) = b7
	*(*int32)(unsafe.Add(a, _consts[1])) = Z
	goto ad
aR:
	ca = b8
a7:
	l = ca
	goto E
a8:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	ca = gA
	goto a7
aT:
	l = 0
	goto E
aU:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if gz != 1 {
		goto a8
	}
	goto aV
aW:
	cc = 57623824
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aB == 0 {
		goto ba
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if a9 != 0 {
		goto bb
	}
bc:
	cc = aB + 32
	goto a9
bd:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto be
	}
	gD = *(*int32)(unsafe.Add(a, _consts[7]))
	if gD == 0 {
		goto n
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+24)))
	if gE != 149 {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if gF != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	if cd != 0 {
		ba = cd
		goto I
	}
n:
	ba = aC
I:
	gG = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ce = gG
	goto aX
ba:
	aD = 0
	goto aY
bb:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gB != 1 {
		goto bd
	}
	goto bc
be:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	ba = gC
	goto I
aZ:
	ck = 1
	goto a2
a1:
	bf = 1
	cj = cg - bf
	if cj != 0 {
		bd = bd + bf
		be = be + bf
		cg = cj
		goto a0
	}
	bg = bc
	goto H
a3:
	cl = l
	cm = b6
	bh = 6
	goto a4
a5:
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5 + 1
	g6 = *(*int32)(unsafe.Add(a, _consts[4]))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = g7
	cC = g6
	bi = 262
	goto a6
ae:
	cJ = aA
	cK = 0
	goto af
D:
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	goto D
bf:
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10715036
	b5 = 7
	goto o
ah:
	hj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hj != 0 {
		af = k
		goto p
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if hk != 8 {
		af = k
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	hm = *(*int32)(unsafe.Add(a, _consts[2]))
	if hl != hm {
		af = k
		goto p
	}
	bl = k + 32
	bm = cO
	cP = bl
	r = bm
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	hn = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+128))
	if ho != 0 {
		goto bh
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hr)+32)) = cQ
	hs = *(*int32)(unsafe.Add(a, uint32(r)+48))
	af = hs
p:
	ht = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e = af
	bn = ht
	goto ai
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hp)+32)) = cQ
	hq = *(*int32)(unsafe.Add(a, uint32(r)+128))
	bl = r + 48
	bm = hq
	cP = bl
	r = bm
	goto bg
aj:
	if cR&131072 == 0 {
		goto c
	}
	bq = bn
	i = 0
	goto t
al:
	hA = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hA)+32)) = cU
	hB = *(*int32)(unsafe.Add(a, uint32(s)+128))
	bo = s + 48
	bp = hB
	cT = bo
	s = bp
	goto ak
u:
	c9 = cV
	da = 0
	goto au
an:
	hI = *(*int32)(unsafe.Add(a, uint32(cX)))
	br = e + hI
	goto v
am:
	hH = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = hH
	goto ao
aq:
	hL = *(*int32)(unsafe.Add(a, uint32(c1)))
	bs = e + hL
	goto w
ap:
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = hK
	goto ar
as:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	c5 = j + 32
	c6 = 0
	if base.I32_popcnt(c4) != 1 {
		bt = c6
		goto J
	}
	switch base.I32_ctz(c4) {
	case 0:
		goto bi
	case 1, 2, 3:
		goto bj
	default:
		bt = c6
	}
J:
	c7 = bt
bk:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+8)))
	if hP == 0 {
		goto b
	}
	c8 = 1
	goto at
bj:
	hO = *(*int32)(unsafe.Add(a, uint32(c5)))
	bt = e + hO
	goto J
bi:
	hN = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = hN
	goto bk
av:
	hS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hS == db {
		goto b
	}
	goto aw
ax:
	dc = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	de = ah
	df = dc
	goto ay
az:
	dn = *(*int32)(unsafe.Add(a, _consts[8]))
	if dn == 0 {
		bu = aH + 112
		goto x
	}
	bu = dn + 20
	goto x
aA:
	h9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = ia
	bv = 262
	goto aB
aC:
	m.StepsLeft = b - 1
	C = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, C)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if hG == 0 {
		goto bl
	}
bm:
	if da != 0 {
		goto bn
	}
bo:
	if c9 != 0 {
		goto bp
	}
bq:
	iV = *(*int32)(unsafe.Add(a, _consts[4]))
	dP = *(*int32)(unsafe.Add(a, uint32(iV)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dQ + dR
	dS = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = dQ * 24
	iX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = dT + iX
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	dU = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dU
	iY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dV = (dU | iY) << 2
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(dV+iZ)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i1+dV))) = dT
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i2 + dR
	goto aD
bl:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	dE = j + 4
	dF = 0
	if base.I32_popcnt(dD) != 1 {
		bw = dF
		goto K
	}
	switch base.I32_ctz(dD) {
	case 0:
		goto br
	case 1, 2, 3:
		goto bs
	default:
		bw = dF
	}
K:
	aJ = bw
bt:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+9)))
	if iF != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	iH = Fn4605(m, C, aJ)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto bm
bs:
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	bw = e + iE
	goto K
br:
	iD = *(*int32)(unsafe.Add(a, uint32(dE)))
	aJ = iD
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	iG = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = iG + 1
	goto bv
bn:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	dI = j + 8
	dJ = 0
	if base.I32_popcnt(dH) != 1 {
		bx = dJ
		goto L
	}
	switch base.I32_ctz(dH) {
	case 0:
		goto bw
	case 1, 2, 3:
		goto bx
	default:
		bx = dJ
	}
L:
	aK = bx
by:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+9)))
	if iL != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	iN = Fn4605(m, C, aK)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bo
bx:
	iK = *(*int32)(unsafe.Add(a, uint32(dI)))
	bx = e + iK
	goto L
bw:
	iJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aK = iJ
	goto by
bz:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	iM = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = iM + 1
	goto bA
bp:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	dM = j + 32
	dN = 0
	if base.I32_popcnt(dL) != 1 {
		by = dN
		goto M
	}
	switch base.I32_ctz(dL) {
	case 0:
		goto bB
	case 1, 2, 3:
		goto bC
	default:
		by = dN
	}
M:
	aL = by
bD:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+9)))
	if iR != 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	iT = Fn4605(m, C, aL)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto bq
bC:
	iQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	by = e + iQ
	goto M
bB:
	iP = *(*int32)(unsafe.Add(a, uint32(dM)))
	aL = iP
	goto bD
bE:
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	iS = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = iS + 1
	goto bF
k:
	H = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if H == aO {
		p = aO
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bA == 0 {
		goto N
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ju != 1 {
		goto N
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	if jv&4 == 0 {
		p = aO
		goto l
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if I == 0 {
		H = I
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bB == 0 {
		H = I
		goto q
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if jw == 1 {
		H = I
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if jx&64 != 0 {
		goto bG
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = jy + 1
	eh = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh
	jz = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = jz
	ej = eh
bH:
	jA = 57621668
	jB = *(*int32)(unsafe.Add(a, _consts[4]))
	ek = *(*int32)(unsafe.Add(a, uint32(jB)))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el + aP
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = 24
	en = el * em
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = en + jD
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ek
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	eo = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eo
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ep = 2
	eq = (eo | jE) << (uint(ep) % 32)
	jF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(eq+jF)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jH+eq))) = en
	jI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jI + aP
	jJ = *(*int32)(unsafe.Add(a, uint32(I)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = er
	jK = *(*int32)(unsafe.Add(a, _consts[4]))
	es = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jJ)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = eu * em
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ev + jM
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(K))) = et
	ew = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ew
	jN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ex = (ew | jN) << (uint(ep) % 32)
	jO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(ex+jO)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jQ+ex))) = ev
	jR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jR + aP
	p = aO
	goto l
aE:
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	if dX == 0 {
		bz = aM + 112
		goto y
	}
	bz = dX + 20
	goto y
aF:
	dZ = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ
	d1 = dZ
	d2 = E
	goto aG
bG:
	eg = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg
	ei = aj
	ej = eg
	goto bH
e:
	goto bf
f:
	kG = *(*int32)(unsafe.Add(a, _consts[4]))
	fa = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb + fc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	bC = 24
	m8 = *(*int64)(unsafe.Add(a, uint32(c)))
	fd = fb * bC
	kH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = fd + kH
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = fa
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = m8
	fe = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fe
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = (fe | kI) << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(ff+kJ)))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kL+ff))) = fd
	kM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kM + fc
	if l2&1 == 0 {
		fm = bC
		goto aL
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = kN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	bD = t
	bE = bC
	bF = 16
	aV = 776
	goto A
O:
	ao = 6
	goto f
z:
	al = 0
	if i == al {
		O = al
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eP == 0 {
		O = al
		goto g
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if kf == 1 {
		O = al
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+24)))
	if kg != 73 {
		O = al
		goto g
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	O = kh
g:
	if base.I32_popcnt(O) != 1 {
		goto bI
	}
	switch base.I32_ctz(O) {
	case 0:
		goto bJ
	case 1:
		aT = 60
		goto h
	case 2:
		goto bK
	case 3:
		goto bL
	case 4:
		goto bM
	default:
	}
bI:
	if p == 0 {
		goto bN
	}
	eS = *(*int32)(unsafe.Add(a, _consts[4]))
	kj = *(*int32)(unsafe.Add(a, uint32(eS)+40))
	an = kj
	aU = eS
r:
	e3 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e5 + e6
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = e5 * 24
	kz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = e7 + kz
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	e8 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = e8
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e9 = (e8 | kA) << 2
	kB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(e9+kB)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kD+e9))) = e7
	kE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kE + e6
	goto m
aH:
	ey = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	eA = L
	eB = ey
	goto aI
aJ:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eI != 0 {
		goto bO
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+68))
	if eJ == 161 {
		goto bP
	}
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+4)))
	if kb&64 != 0 {
		goto bQ
	}
	eL = 262
bR:
	ao = eL
	goto f
bO:
	aR = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if j4&64 != 0 {
		goto O
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = j5 + 1
	ao = 262
	goto f
bP:
	j7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if j8&64 != 0 {
		goto O
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j9 + 1
	ao = 262
	goto f
bQ:
	eL = 6
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	X = ae
	Y = aF
	goto aQ
h:
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+aT)))
	if n == 0 {
		an = eU
		aU = eT
		goto r
	}
	m.StepsLeft = b - 1
	eV = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if kl&64 != 0 {
		goto bS
	}
	km = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = km + 1
	eW = 262
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW
	m.StepsLeft = b - 1
	kn = Fn4605(m, eV, c)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = 57621668
	kq = *(*int32)(unsafe.Add(a, _consts[4]))
	eX = *(*int32)(unsafe.Add(a, uint32(kq)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eY + eZ
	e0 = eY * 24
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = e0 + kr
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = e1
	ks = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e2 = (e1 | ks) << 2
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(e2+kt)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kv+e2))) = e0
	kw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kw + eZ
	kx = *(*int32)(unsafe.Add(a, _consts[4]))
	an = eU
	aU = kx
	goto r
bL:
	aT = 64
	goto h
bM:
	aT = 72
	goto h
bK:
	aT = 68
	goto h
bJ:
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	ki = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	an = ki
	aU = eR
	goto r
bS:
	eW = 6
	goto bT
P:
	bW = bV + u - bU
	U = 0
	V = bU
	a4 = 0 - bV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != u {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bW
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l8 + (bW - l7)
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f6)+24)) = u
	b2 = f6
	goto aN
Q:
	bU = 0
	fZ = bG
	a3 = e + 48
	bV = aq
	goto P
R:
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+60))
	fY = 4
	lY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	bU = ar
	fZ = fW
	a3 = e + lX<<(uint(fY)%32) + lY<<(uint(fY)%32) + 48
	bV = ar + aq
	goto P
bW:
	fI = 0
	q = bG
	at = fI
	bM = fI
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == at {
		goto bY
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+80))
	au = *(*int32)(unsafe.Add(a, uint32(lw+bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(bN+(fK|lx)<<2)))
	if fL == -1 {
		goto S
	}
	bO = fL + bN
	fM = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if fM == au {
		bQ = bO
		goto T
	}
	aZ = bO
	a0 = fM
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if base.B2i32(a0 == 0)|base.B2i32(ly != fK) != 0 {
		goto U
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fN != lz {
		goto U
	}
	m.StepsLeft = b - 1
	lA = Fn24540(m, a0+16, au+16, fN)
	a = m.M
	b = m.StepsLeft
	if lA == 0 {
		bQ = aZ
		goto T
	}
U:
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if fO == -1 {
		goto S
	}
	bP = fO + bN
	fP = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if fP != au {
		aZ = bP
		a0 = fP
		goto bZ
	}
	bQ = bP
T:
	av = bQ
b0:
	if av == 0 {
		goto b1
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if lB != 12 {
		T = av
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+8)))
	if lC != 0 {
		goto b2
	}
	fR = 0
b3:
	T = fR
V:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+32))
	m.StepsLeft = b - 1
	bR = Fn262(m, lE, 8544148, 18, at)
	a = m.M
	b = m.StepsLeft
	lF = base.B2i32(bR != 0)
	if T != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bR != 0 {
		goto W
	}
	fT = 1
b5:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fU = fT
	fV = lV
b6:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fU
	*(*int32)(unsafe.Add(a, uint32(q+4))) = lW
b7:
	q = q + 16
	at = at + 1
	bM = bM + 4
	goto bX
aM:
	fw = 1
	m.StepsLeft = b - 1
	g = Fn4562(m, u)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if g == 0 {
		b5 = fw
		goto o
	}
	fx = 1
	m.StepsLeft = b - 1
	k5 = Fn4566(m, g, fx, fx)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if k5 == -1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bG = k8 + aq<<4
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if k9 != 2 {
		goto Q
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+6)))
	if la&4 != 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if uint32(u) < uint32(fy) {
		goto b9
	}
	ar = fy
ca:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if lb&16 != 0 {
		goto bW
	}
	fz = 0
	as = fz
	aW = fz
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bG + aW
	if ar == as {
		fW = S
		goto R
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	m.StepsLeft = b - 1
	bI = Fn262(m, ld, 8544148, 18, as)
	a = m.M
	b = m.StepsLeft
	le = base.B2i32(bI != 0)
	fA = e + aW
	bJ = *(*int32)(unsafe.Add(a, uint32(fA+56)))
	if bJ != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bI != 0 {
		goto X
	}
	fE = 1
cd:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fF = fE
	fG = lt
ce:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	*(*int32)(unsafe.Add(a, uint32(S+8))) = fF
	*(*int32)(unsafe.Add(a, uint32(S+4))) = lu
cf:
	as = as + 1
	aW = aW + 16
	goto cb
b8:
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	b5 = fw
	goto o
b9:
	ar = u
	goto ca
X:
	fD = c + 16
	lj = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	lk = Fn737(m, fD, lj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn254(m, lm, c+32)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(S+4))) = m9
	*(*int32)(unsafe.Add(a, uint32(S))) = lo
	lp = *(*int32)(unsafe.Add(a, _consts[5]))
	if lp == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn4700(m, fD)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bL = as + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bL
	lr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bL
	ls = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL + (ls - lr)
	goto e
cc:
	fB = fA + 48
	if bJ&255 == 10 {
		goto cg
	}
	aX = bJ
	bK = fB
ch:
	aY = *(*int32)(unsafe.Add(a, uint32(bK)))
	lg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	if bI != 0 {
		goto X
	}
	if aX&65280 == 0 {
		fF = aX
		fG = aY
		goto ce
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fE = li
	goto cd
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	lf = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	aX = lf
	bK = fC + 8
	goto ch
bY:
	fW = q
	goto R
S:
	av = 0
	goto b0
b1:
	T = 0
	goto V
b2:
	fR = fQ
	goto b3
W:
	fS = c + 16
	lL = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	lM = Fn737(m, fS, lL)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn254(m, lO, c+32)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(c)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = lQ
	*(*int64)(unsafe.Add(a, uint32(q))) = na
	lR = *(*int32)(unsafe.Add(a, _consts[5]))
	if lR == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn4700(m, fS)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bT = at + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bT
	lT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bT
	lU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bT + (lU - lT)
	goto e
b4:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if lG == 10 {
		goto ci
	}
	a1 = T
cj:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	lI = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	if bR != 0 {
		goto W
	}
	if bS&65280 == 0 {
		fU = bS
		fV = a2
		goto b6
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = lJ + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fT = lK
	goto b5
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = lH + 8
	goto cj
Y:
	ge = 1
	U = U + 16
	V = V + ge
	a4 = a4 - ge
	goto bU
Z:
	gb = c + 16
	mf = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mg = Fn737(m, gb, mf)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn254(m, mi, c+32)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nb = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(aw+4))) = nb
	*(*int32)(unsafe.Add(a, uint32(aw))) = mk
	ml = *(*int32)(unsafe.Add(a, _consts[5]))
	if ml == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4700(m, gb)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gc
	gd = gc - a4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gd
	mn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gd
	mo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mo - mn - a4
	goto e
s:
	me = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = b0
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = me
	goto Y
aa:
	md = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = ga
	b1 = md
	goto s
ab:
	f8 = U + a3
	if bY&255 == 10 {
		goto ck
	}
	a5 = bY
	bZ = f8
cl:
	a6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ma = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ma
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	if f7 != 0 {
		goto Z
	}
	if a5&65280 == 0 {
		b0 = a5
		b1 = a6
		goto s
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = mb + 1
	mc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ga = mc
	goto aa
bV:
	aw = U + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	f1 = base.B2i32(uint32(V) < uint32(bX))
	if f1 == 0 {
		goto cm
	}
cn:
	if uint32(V) < uint32(bX) {
		goto co
	}
	f2 = bX
cp:
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	m.StepsLeft = b - 1
	f3 = Fn262(m, l5, 8544148, 18, f2)
	a = m.M
	b = m.StepsLeft
	l6 = base.B2i32(f3 != 0)
	f4 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f4 != 0 {
		bY = f4
		f7 = l6
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if f3 != 0 {
		goto Z
	}
	ga = 1
	goto aa
cq:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f5 != 0 {
		bY = f5
		f7 = 0
		goto ab
	}
	b0 = 1
	b1 = f1
	goto s
cm:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+5)))
	if lZ&64 == 0 {
		goto cq
	}
	goto cn
co:
	f2 = V
	goto cp
ck:
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(f9)+16))
	a5 = l9
	bZ = f9 + 8
	goto cl
aP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if gh != 0 {
		goto cr
	}
cs:
	gm = 24
	b3 = b3 - gm
	W = W + gm
	goto aO
cr:
	if gh == 10 {
		goto ct
	}
	ay = W
cu:
	gi = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if mu != 0 {
		goto cv
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if mL != 0 {
		goto cw
	}
cx:
	mN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mO = Fn4594(m, mN, gi, ay)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	gl = mO
cy:
	if gl == -1 {
		goto e
	}
	goto cs
ct:
	mC = *(*int32)(unsafe.Add(a, uint32(W)))
	ay = mC + 8
	goto cu
cv:
	gj = c + 32
	mD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mE = Fn737(m, gj, mD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn254(m, mG, ay)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mJ = Fn4594(m, mI, gi, gj)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	gl = mJ
	goto cy
cw:
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	mM = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = mM + 1
	goto cx
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fg, jZ, d, bK, fh, j0, bL, j1, j2, fi, fj, j3, fk, fl, fm, fn int32
	var j4, R, j5, j6, j7, fo, bM, fp, j8, j9, aR, ka, al, kb, kc, kd int32
	var aS, fq, ke, kf, kg, kh, e, i, am, ki, s, q, kj, kk, kl, bN int32
	var bO, fr, fs, ft, bP, fu, fv, bQ, bR, fw, fx, fy, bS, fz, fA, bT int32
	var bU, fB, fC, fD, bV, fE, fF, km, kn, fG, ko, bW, kp, bX, bY, fH int32
	var fI, fJ, bZ, fK, fL, b0, b1, fM, fN, fO, b2, fP, fQ, b3, b4, fR int32
	var fS, fT, b5, fU, fV, kq, b6, b7, fW, fX, fY, b8, fZ, f0, f1, b9 int32
	var ca, f2, f3, f4, cb, f5, f6, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, f7, cc, kB, cd, ce, f8, f9, ga, cf, gb, gc, gd, kC, kD, kE int32
	var kF, kG, cg, kH, ge, kI, kJ, kK, kL, gf, kM, kN, kO, kP, kQ, aT int32
	var S, ch, kR, kS, gg, gh, gi, kT, kU, kV, kW, kX, kY, gj, f, gk int32
	var kZ, k0, k1, k2, an, k3, k4, k5, gl, gm, k6, k7, k8, k9, gn, la int32
	var lb, lc, ld, aU, le, lf, gp, aV, gq, gr, gs, gt, lg, lh, T, li int32
	var lj, aW, lk, ao, ci, cj, ck, v, cl, ll, cm, aX, gu, gv, ap, cn int32
	var co, cp, cq, cr, lm, cs, aY, gw, gx, aq, ct, cu, cv, cw, cx, ln int32
	var cy, lo, aZ, gy, gz, ar, cz, cA, cB, cC, cD, lp, cE, a0, gA, gB int32
	var as, cF, cG, cH, cI, cJ, lq, cK, lr, a1, ls, lt, gC, lu, lv, z int32
	var lw, lx, ly, lz, lA, A, lB, a2, gD, gE, a3, gF, at, lC, lD, lE int32
	var lF, gG, lG, lH, cL, lI, au, a4, lJ, lK, gH, lL, gI, lM, cM, lN int32
	var av, cN, cO, cP, w, cQ, lO, cR, a5, gJ, gK, aw, cS, cT, cU, cV int32
	var cW, lP, cX, a6, gL, gM, ax, cY, cZ, c0, c1, c2, lQ, c3, lR, a7 int32
	var gN, gO, ay, c4, c5, c6, c7, c8, lS, c9, a8, gP, gQ, az, da, db int32
	var dc, dd, de, lT, df, lU, gR, lV, lW, lX, lY, dg, lZ, gS, a9, gT int32
	var gU, gV, dh, l3, l4, gW, l5, l6, ba, di, l7, l8, l9, ma, dj, mb int32
	var mc, gX, gY, md, dk, gZ, me, mf, mg, mh, mi, mj, dl, mk, ml, mm int32
	var mn, mo, mp, mq, mr, g0, ms, dm, mt, K, mu, mv, mw, mx, my, mz int32
	var mA, g1, g2, g3, mB, mC, dn, do, g4, mD, mE, g5, g6, g7, g8, g9 int32
	var ha, hb, aA, mF, mG, mH, dp, mI, mJ, mK, mL, mM, mN, mO, dq, mP int32
	var mQ, hc, mR, hd, F, mS, dr, he, mT, mU, hf, mV, mW, mX, hg, hh int32
	var hi, hj, ds, hk, mY, mZ, dt, du, hl, hm, hn, dv, ho, hp, U, m0 int32
	var V, m1, m2, m3, hq, hr, m4, m5, m6, hs, ht, m7, m8, m9, na, hu int32
	var hv, nb, nc, dw, hw, nd, ne, nf, L, ng, c, bb, hx, hy, nh, hz int32
	var ni, hA, bc, hB, nj, bd, hC, nk, N, nl, nm, hD, nn, dx, dy, be int32
	var hE, no, np, dz, hF, nq, W, hG, nr, ns, nt, nu, E, u, B, t int32
	var dA, x, hH, nv, C, bf, nw, nx, dB, ny, hI, dC, dD, bg, hJ, nz int32
	var hK, hL, dE, dF, bh, hM, nA, hN, hO, dG, dH, dI, hP, nB, aB, dJ int32
	var dK, hQ, nC, dL, dM, H, hR, nD, hS, hT, nE, dN, dO, X, hU, nF int32
	var hV, dP, hW, nG, dQ, dR, dS, hX, nH, hY, dT, dU, nI, dV, hZ, nJ int32
	var h0, nK, nL, h1, nM, bi, dW, h2, dX, h3, h4, h5, nN, dY, h6, nO int32
	var h7, h8, h9, bj, nP, dZ, ia, d0, d1, d2, bk, ib, d3, d4, nQ, ic int32
	var id, ie, d5, d6, ig, ih, ii, d7, ij, ik, d8, nR, d9, il, ea, eb int32
	var ec, bl, im, ed, ee, in, bm, bn, ef, io, eg, eh, ip, nS, iq, nT int32
	var Y, Z, aa, ab, nU, ir, is, ei, ej, ek, it, nV, iu, el, em, en int32
	var iv, nW, nX, aC, nY, iw, bo, eo, ix, aD, nZ, n0, aE, ep, aF, bp int32
	var eq, er, n1, es, et, bq, iy, n2, eu, ev, br, iz, n3, bs, ew, bt int32
	var ac, iA, iB, n4, ex, ey, ez, iC, n5, iD, iE, iF, iG, n6, iH, iI int32
	var iJ, n7, bu, bv, o, ad, n8, n9, oa, eA, ob, aG, eB, oc, od, oe int32
	var of, og, iK, oh, eC, iL, iM, iN, oi, oj, ok, ol, om, on, oo, op int32
	var oq, O, iO, or, bw, ae, P, af, ag, ah, os, iP, ot, ou, iQ, ov int32
	var ow, iR, ox, oy, iS, iT, oz, ai, oA, oB, iU, oC, eD, eE, eF, iV int32
	var oD, oE, oF, eG, I, J, iW, iX, eH, iY, oG, oH, iZ, i0, i1, oI int32
	var aH, i2, i3, oJ, oK, i4, oL, eI, eJ, aj, i5, oM, i6, oN, oO, oP int32
	var i7, oQ, oR, i8, eK, oS, eL, i9, eM, ja, oT, oU, jb, oV, eN, eO int32
	var oW, jc, jd, je, eP, aI, bx, by, oX, oY, bz, jf, oZ, o0, eQ, eR int32
	var bA, G, eS, jg, jh, eT, o1, ji, eU, eV, bB, jj, o2, eW, eX, aJ int32
	var jk, o3, jl, jm, o4, o5, aK, eY, aL, eZ, jn, jo, p, ak, o6, o7 int32
	var o8, e0, o9, aM, e1, pa, pb, pc, pd, pe, jp, pf, e2, jq, jr, js int32
	var pg, ph, pi, pj, pk, pl, pm, pn, po, Q, jt, pp, ju, pq, e3, e4 int32
	var bC, jv, pr, jw, e5, jx, jy, ps, jz, pt, pu, bD, pv, jA, pw, jB int32
	var jC, px, D, jD, y, r, jE, jF, e6, e7, e8, e9, fa, fb, fc, py int32
	var jG, pz, pA, pB, pC, jH, pD, jI, pE, jJ, jK, bE, pF, pG, bF, jL int32
	var pH, pI, pJ, pK, aN, aO, pL, g, l, h, j, n, k, pM, pN, pO int32
	var pP, pQ, pR, pS, fd, pT, pU, fe, pV, pW, jM, pX, pY, pZ, jN, p0 int32
	var jO, p1, jP, p2, p3, p4, ff, jQ, p5, jR, p6, p7, jS, p8, p9, qa int32
	var bG, bH, bI, jT, jU, qb, qc, aP int32
	var qd, jV, qe, qf, qg, jW, qh, bJ, aQ, qi, qj, qk, jX, ql, jY, qm int64
	var qn, qo int64
	_, _, _, _, _, _, _, _ = mq, mM, nQ, oR, oS, pz, pX, qb
	fg = 0
	jZ = m.G0
	d = jZ - 80
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bK-3) <= 4294967293 {
		goto ak
	}
	bL = l0 + 48
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j1 == 6 {
		goto al
	}
	fi = 1
	m.StepsLeft = b - 1
	fj = Fn708(m, bL, fi)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if fj != 0 {
		R = fj
		goto F
	}
	fk = 9
	fl = fi
	fm = bL
	fn = 4
am:
	m.StepsLeft = b - 1
	Fn691(m, fk, fl, 0, fn, fm)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	aP = d
n:
	m.G0 = aP + 80
	m.StepsLeft = b
	return
F:
	if l2 == 0 {
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	j6 = Fn24553(m, R+16)
	a = m.M
	b = m.StepsLeft
	if j5 == j6 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8501023, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	aP = d
	goto n
ak:
	fh = 1
	m.StepsLeft = b - 1
	Fn690(m, fh, 2)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 == 0 {
		fk = fh
		fl = fg
		fm = fg
		fn = 0
		goto am
	}
a:
	m.StepsLeft = b
	return
al:
	j2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = j2
	goto F
G:
	fo = l0 - -64
	if bK != 1 {
		goto an
	}
	bM = 0
ao:
	if bK != 2 {
		aS = bM
		goto H
	}
	m.StepsLeft = b - 1
	fp = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j9 == 10 {
		goto ap
	}
	al = bM
aq:
	m.StepsLeft = b - 1
	Fn4701(m, al)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	aS = al
H:
	if l2 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	kg = Fn944(m, R)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e = kg
as:
	if e == 0 {
		goto at
	}
	i = 0
	am = R + 16
	ki = m.G0
	s = ki - 80
	m.G0 = s
	q = s + 68
	m.StepsLeft = b - 1
	kj = Fn3178(m, e, q, 3)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 3 {
		goto au
	}
	bN = q
	bO = 9721958
	fr = 3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fs == ft {
		goto aw
	}
	fv = fs - ft
ax:
	if fv == 0 {
		goto ay
	}
	bQ = q
	bR = 9721973
	fw = 3
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fx == fy {
		goto aA
	}
	fA = fx - fy
aB:
	if fA == 0 {
		goto aC
	}
	bT = q
	bU = 9721976
	fB = 3
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fC == fD {
		goto aE
	}
	fF = fC - fD
aF:
	if fF == 0 {
		goto aG
	}
	bX = q
	bY = 9721967
	fH = 3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fI == fJ {
		goto aI
	}
	fL = fI - fJ
aJ:
	if fL == 0 {
		goto aK
	}
	b0 = q
	b1 = 9721970
	fM = 3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fN == fO {
		goto aM
	}
	fQ = fN - fO
aN:
	if fQ == 0 {
		goto aO
	}
	b3 = q
	b4 = 9721961
	fR = 3
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fS == fT {
		goto aQ
	}
	fV = fS - fT
aR:
	if fV == 0 {
		goto aS
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if kq == 19778 {
		goto aT
	}
	b6 = q
	b7 = 9721984
	fW = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fX == fY {
		goto aV
	}
	f0 = fX - fY
aW:
	if f0 == 0 {
		goto aX
	}
	f1 = s + 71
	b9 = q
	ca = 9721999
	f2 = 3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if f3 == f4 {
		goto aZ
	}
	f6 = f3 - f4
a0:
	if f6 == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ku = Fn3178(m, e, f1, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 1 {
		goto a2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if kx == 2771273 {
		goto a3
	}
	ky = *(*int32)(unsafe.Add(a, uint32(q)))
	if ky == 704662861 {
		goto a4
	}
	kz = *(*int32)(unsafe.Add(a, uint32(q)))
	if kz == 1297239878 {
		goto a5
	}
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if kA == 65536 {
		goto a6
	}
	f7 = s + 72
	m.StepsLeft = b - 1
	cc = Fn3178(m, e, f7, 8)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cc != 8 {
		goto I
	}
	cd = q
	ce = 9721987
	f8 = 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if f9 == ga {
		goto a8
	}
	gc = f9 - ga
a9:
	if gc != 0 {
		goto I
	}
	f = 10
c:
	m.G0 = s + 80
	switch f {
	case 0:
		bG = l1
		bH = d
		bI = e
		goto o
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	case 9:
		goto bi
	case 10:
		goto J
	default:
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
	case 18:
		goto bo
	case 19:
		goto K
	case 20:
		goto bp
	}
	pz = 57617976
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if pA&4 != 0 {
		goto bq
	}
	jI = *(*int32)(unsafe.Add(a, _consts[11]))
	pE = *(*int32)(unsafe.Add(a, _consts[12]))
	jJ = jI + (pE|f)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jK == -1 {
		goto u
	}
	bE = jK + jI
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if f == pF {
		goto bs
	}
bt:
	jJ = bE + 12
	goto br
an:
	bM = fo
	goto ao
bu:
	m.StepsLeft = b - 1
	kc = Fn803(m, aR, fp)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == -1 {
		aP = d
		goto n
	}
	aS = aR + 8
	goto H
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(fo)))
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if ka != 0 {
		goto bu
	}
	al = aR + 8
	goto aq
ar:
	fq = 0
	m.StepsLeft = b - 1
	ke = Fn3212(m, R+16, 8808670, 24, fq, fq)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	e = ke
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aP = d
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = am
	m.StepsLeft = b - 1
	Fn24279(m, 0, 8, 9025951, s - -64)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	f = i
	goto c
aw:
	bP = 1
	fu = fr - bP
	if fu != 0 {
		bN = bN + bP
		bO = bO + bP
		fr = fu
		goto av
	}
	fv = 0
	goto ax
ay:
	f = 1
	goto c
aA:
	bS = 1
	fz = fw - bS
	if fz != 0 {
		bQ = bQ + bS
		bR = bR + bS
		fw = fz
		goto az
	}
	fA = 0
	goto aB
aC:
	f = 2
	goto c
aE:
	bV = 1
	fE = fB - bV
	if fE != 0 {
		bT = bT + bV
		bU = bU + bV
		fB = fE
		goto aD
	}
	fF = 0
	goto aF
aG:
	m.StepsLeft = b - 1
	km = Fn3178(m, e, s+71, 5)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km != 5 {
		goto bv
	}
	qd = *(*int64)(unsafe.Add(a, uint32(q)))
	if qd == 727905341920923785 {
		f = 3
		goto c
	}
	bW = 0
	m.StepsLeft = b - 1
	Fn24279(m, bW, 2, 8593335, bW)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	f = bW
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	fG = 0
	m.StepsLeft = b - 1
	Fn24279(m, fG, 8, 9025951, s)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	f = fG
	goto c
aI:
	bZ = 1
	fK = fH - bZ
	if fK != 0 {
		bX = bX + bZ
		bY = bY + bZ
		fH = fK
		goto aH
	}
	fL = 0
	goto aJ
aK:
	f = 4
	goto c
aM:
	b2 = 1
	fP = fM - b2
	if fP != 0 {
		b0 = b0 + b2
		b1 = b1 + b2
		fM = fP
		goto aL
	}
	fQ = 0
	goto aN
aO:
	f = 13
	goto c
aQ:
	b5 = 1
	fU = fR - b5
	if fU != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		fR = fU
		goto aP
	}
	fV = 0
	goto aR
aS:
	f = 5
	goto c
aT:
	f = 6
	goto c
aV:
	b8 = 1
	fZ = fW - b8
	if fZ != 0 {
		b6 = b6 + b8
		b7 = b7 + b8
		fW = fZ
		goto aU
	}
	f0 = 0
	goto aW
aX:
	f = 9
	goto c
bw:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kY == 1346520407 {
		goto bx
	}
	gj = 0
by:
	f = gj
	goto c
aZ:
	cb = 1
	f5 = f2 - cb
	if f5 != 0 {
		b9 = b9 + cb
		ca = ca + cb
		f2 = f5
		goto aY
	}
	f6 = 0
	goto a0
a1:
	m.StepsLeft = b - 1
	kr = Fn3178(m, e, f1, 9)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr == 9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	m.StepsLeft = b - 1
	Fn24279(m, 0, 8, 9025951, s+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f = i
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = am
	m.StepsLeft = b - 1
	Fn24279(m, 0, 8, 9025951, s+48)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f = i
	goto c
a3:
	f = 7
	goto c
a4:
	f = 8
	goto c
a5:
	f = 14
	goto c
a6:
	f = 17
	goto c
I:
	gd = 0
	m.StepsLeft = b - 1
	kC = Fn3191(m, e, gd, gd)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	kE = Fn2150(m, e)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE == 0 {
		goto L
	}
	f = 19
	goto c
a8:
	cf = 1
	gb = f8 - cf
	if gb != 0 {
		cd = cd + cf
		ce = ce + cf
		f8 = gb
		goto a7
	}
	gc = 0
	goto a9
L:
	if cc != 8 {
		goto M
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if kG != 1887007846 {
		goto M
	}
	cg = 20
	kH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kH == 828795245 {
		f = cg
		goto c
	}
	ge = s + 76
	kI = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kI == 1667851624 {
		f = cg
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kJ == 2020173160 {
		f = cg
		goto c
	}
M:
	m.StepsLeft = b - 1
	kK = Fn2156(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if kK != 0 {
		goto bz
	}
	if cc != 8 {
		goto bA
	}
	m.StepsLeft = b - 1
	kN = Fn2157(m, e, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto bB
	}
	kP = *(*int32)(unsafe.Add(a, _consts[13]))
	kQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = 0
	S = kQ
	ch = kP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 0 {
		goto bD
	}
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if kR&4 != 0 {
		goto bE
	}
	kS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gg = aT
	gh = kS
	gi = S + 24
bF:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if kT != 0 {
		goto bG
	}
bH:
	aT = gg
	S = gi
	ch = ch - 1
	goto bC
bz:
	f = 15
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = am
	gf = 0
	m.StepsLeft = b - 1
	Fn24279(m, gf, 8, 9025951, s+32)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	f = gf
	goto c
bB:
	f = 16
	goto c
bD:
	f = 0
	goto c
bE:
	gg = aT + 1
	gh = aT
	gi = S + 16
	goto bF
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(S)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 0 {
		f = gh
		goto c
	}
	goto bH
bx:
	gj = 18
	goto by
N:
	m.StepsLeft = b - 1
	qb = Fn3172(m, jU, 3)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	aP = jT
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 2
	jT = bH
	jU = bI
	goto N
b:
	if h == 0 {
		bG = g
		bH = j
		bI = n
		goto o
	}
	m.StepsLeft = b - 1
	pM = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = pM
	pO = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn748(m, g, 0, pO)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn748(m, g, 1, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn748(m, g, 2, k)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fd != 0 {
		goto bI
	}
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fe != 0 {
		goto bK
	}
bL:
	qo = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = qo
	jM = j + 16
	m.StepsLeft = b - 1
	pX = Fn903(m, jM, 41, 9022296, j)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn751(m, g, 3, jM)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
p:
	jN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if jN != 0 {
		goto bM
	}
bN:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if jO != 0 {
		goto bO
	}
bP:
	if l != 0 {
		goto bQ
	}
	if int32(base.Ui32(int32(2091007))>>(uint(k)%32))&1&base.B2i32(uint32(k) <= 20) == 0 {
		goto bR
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[14])))
	ff = p4
O:
	jQ = ff
bS:
	m.StepsLeft = b - 1
	Fn745(m, g, 8699454, 4, jQ)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jR != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn745(m, g, 8450008, 10, 8410236)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jS != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn745(m, g, 8449996, 11, 8410236)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
P:
	m.StepsLeft = b - 1
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	jT = j
	jU = n
	goto N
k:
	m.StepsLeft = b - 1
	Fn4984(m, aN)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	g = l1
	l = i
	h = aO
	j = d
	n = e
	k = f
	goto b
v:
	aN = a2
	aO = 0
	goto k
w:
	g = l1
	l = i
	h = 0
	j = d
	n = e
	k = f
	goto b
K:
	nf = m.G0
	L = nf - 112
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	ng = m.G0
	c = ng - 416
	m.G0 = c
	bb = L + 72
	if bb != 0 {
		goto bW
	}
bX:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 738
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 737
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = L + 4
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = hx
	base.MemoryFill(m, c+8, hx, int32(296))
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hy = Fn2130(m, 0, c+312, -1, c+308, c+336)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if hy != 0 {
		r = hy
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if ni == 1635018093 {
		goto bZ
	}
	m.StepsLeft = b - 1
	jC = Fn2131(m, c+312, hz)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if jC == 0 {
		goto bY
	}
	r = jC
d:
	jE = 3
	if r == jE {
		goto b0
	}
	jF = jE
b1:
	if 3 <= uint32(r) {
		e6 = l1
		e7 = i
		e8 = d
		e9 = e
		fa = f
		fb = jF
		goto Q
	}
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 1
Q:
	m.G0 = c + 416
	if fb == 0 {
		goto b2
	}
	jG = 0
b3:
	m.G0 = L + 112
	g = e6
	l = e7
	h = jG
	j = e8
	n = e9
	k = fa
	goto b
bp:
	hw = 0
	m.StepsLeft = b - 1
	nd = Fn3191(m, e, hw, hw)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd != 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	goto K
bo:
	ds = 0
	hk = d + 16
	m.StepsLeft = b - 1
	mY = Fn3178(m, e, hk, 18)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 18 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	dt = hk
	du = 9722007
	hl = 3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hm == hn {
		goto b5
	}
	hp = hm - hn
b6:
	if hp != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	m0 = base.B2i32(U != 76)
	if base.B2i32(base.B2i32(U == 32)|base.B2i32(U == 88) == 0)&m0 != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if U != 88 {
		goto b7
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	hu = 16
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = m9 | na<<(uint(hu)%32) + hv
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+31)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = nb | nc<<(uint(hu)%32) + hv
R:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dw
b8:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 8
	g = l1
	l = i
	h = V
	j = d
	n = e
	k = f
	goto b
bn:
	dq = 0
	m.StepsLeft = b - 1
	mP = Fn3178(m, e, d+16, 2)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP != 2 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if hc != 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hd = mR | hc<<8
	if hd == 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	dr = hd
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr <= 0 {
		goto S
	}
	he = 16
	m.StepsLeft = b - 1
	mT = Fn3178(m, e, d+he, he)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT != 16 {
		goto S
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(mV) <= uint32(hf) {
		goto ca
	}
cb:
	dr = dr - 1
	goto b9
bm:
	m.StepsLeft = b - 1
	mM = Fn2157(m, e, d+16)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = l1
	l = i
	h = mO
	j = d
	n = e
	k = f
	goto b
bl:
	m.StepsLeft = b - 1
	dp = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dp
	m.StepsLeft = b - 1
	mJ = Fn2156(m, e, d+16, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if mJ != 0 {
		g = l1
		l = i
		h = dp
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, dp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto w
bk:
	K = 0
	m.StepsLeft = b - 1
	mu = Fn3178(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != 8 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mw != 1296190537 {
		goto cc
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	my = Fn3178(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my != 8 {
		goto w
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	g1 = mA << 24
	if g1 < 0 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	dn = g3 | (mB<<16 | mC<<8 | g1)
	if g3&1 != 0 {
		goto cd
	}
	do = dn
ce:
	g4 = 16711935
	if base.I32_rotr(g2, int32(24))&g4|base.I32_rotr(g2&g4, int32(8)) == 1112361028 {
		goto cf
	}
	m.StepsLeft = b - 1
	mG = Fn3191(m, e, do, 1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto l
	}
	g = l1
	l = i
	h = K
	j = d
	n = e
	k = f
	goto b
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dl = Fn2164(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn3178(m, e, d+16, 4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 4 {
		goto x
	}
	if dl == 1 {
		goto w
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if mn != 1664249962 {
		goto cg
	}
	m.StepsLeft = b - 1
	mq = Fn3191(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g0 = Fn2163(m, e)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if g0 != 0 {
		g = l1
		l = i
		h = g0
		j = d
		n = e
		k = f
		goto b
	}
x:
	dm = 0
	m.StepsLeft = b - 1
	Fn24279(m, dm, 2, 8623301, dm)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	g = l1
	l = i
	h = dm
	j = d
	n = e
	k = f
	goto b
bi:
	m.StepsLeft = b - 1
	mi = Fn2163(m, e)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	g = l1
	l = i
	h = mi
	j = d
	n = e
	k = f
	goto b
bh:
	m.StepsLeft = b - 1
	mg = Fn2162(m, e, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	g = l1
	l = i
	h = mg
	j = d
	n = e
	k = f
	goto b
bg:
	m.StepsLeft = b - 1
	me = Fn2162(m, e, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	g = l1
	l = i
	h = me
	j = d
	n = e
	k = f
	goto b
bf:
	dh = 0
	m.StepsLeft = b - 1
	l3 = Fn3191(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	gW = 16
	m.StepsLeft = b - 1
	l5 = Fn3178(m, e, d+gW, gW)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != 16 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba == 12 {
		goto ch
	}
	if base.B2i32(ba&2147483631 != 108)&base.B2i32(65 <= uint32(ba))|base.B2i32(ba < 13) != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dj = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mc
	gX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gY = gX >> 31
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gX ^ gY - gY
	md = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	dk = dj
	gZ = md
ci:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = gZ
	g = l1
	l = i
	h = dk
	j = d
	n = e
	k = f
	goto b
be:
	gR = 0
	m.StepsLeft = b - 1
	lV = Fn3191(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lX = Fn3178(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX != 8 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dg = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = 16711935
	gT = 8
	gU = 24
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = base.I32_rotr(gS&a9, gT) | base.I32_rotr(gS, gU)&a9
	gV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.I32_rotr(gV&a9, gT) | base.I32_rotr(gV, gU)&a9
	g = l1
	l = i
	h = dg
	j = d
	n = e
	k = f
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 64
	a1 = 0
	m.StepsLeft = b - 1
	ls = Fn3191(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	gC = d + 16
	m.StepsLeft = b - 1
	lu = Fn3178(m, e, gC, 64)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 64 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5040(m, 1, 65)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lx = Fn2149(m, z, d+12, gC, 64)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	cM = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	cN = 0
	cP = 4
	cQ = 0
	av = cN
	cO = cP
	w = cQ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 5 {
		goto cm
	}
	a5 = w + 5
	gJ = a5 + w
	if uint32(gJ) < uint32(a5) {
		goto cn
	}
	gK = gJ
co:
	cS = a5
	cU = w - 1
	cW = 0
	aw = cS
	cT = cU
	cV = cW
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != gK {
		goto cq
	}
	a6 = 5
	gL = a6 + w
	if uint32(gL) < uint32(a6) {
		goto cr
	}
	gM = gL
cs:
	cY = a6
	c0 = w - 1
	c2 = 0
	ax = cY
	cZ = c0
	c1 = c2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != gM {
		goto cu
	}
	lR = base.I32_div_u_s(cV-c1, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR
	a7 = w*3 + 5
	gN = a7 + w
	if uint32(gN) < uint32(a7) {
		goto cv
	}
	gO = gN
cw:
	c4 = a7
	c6 = w - 1
	c8 = 0
	ay = c4
	c5 = c6
	c7 = c8
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != gO {
		goto cy
	}
	a8 = w<<1 + 5
	gP = a8 + w
	if uint32(gP) < uint32(a8) {
		goto cz
	}
	gQ = gP
cA:
	da = a8
	dc = w - 1
	de = 0
	az = da
	db = dc
	dd = de
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != gQ {
		goto cC
	}
	lU = base.I32_div_u_s(c7-dd, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = lU
	aN = z
	aO = cM
	goto k
bd:
	gt = 0
	m.StepsLeft = b - 1
	lg = Fn3191(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg != 0 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	T = d + 16
	m.StepsLeft = b - 1
	li = Fn3178(m, e, T, 32)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li != 32 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ci = 0
	ck = 4
	cl = 0
	ao = ci
	cj = ck
	v = cl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 5 {
		goto cE
	}
	aX = v + 5
	gu = aX + v
	if uint32(gu) < uint32(aX) {
		goto cF
	}
	gv = gu
cG:
	cn = aX
	cp = v - 1
	cr = 0
	ap = cn
	co = cp
	cq = cr
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != gv {
		goto cI
	}
	aY = 5
	gw = aY + v
	if uint32(gw) < uint32(aY) {
		goto cJ
	}
	gx = gw
cK:
	ct = aY
	cv = v - 1
	cx = 0
	aq = ct
	cu = cv
	cw = cx
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != gx {
		goto cM
	}
	lo = base.I32_div_u_s(cq-cw, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lo
	aZ = v*3 + 5
	gy = aZ + v
	if uint32(gy) < uint32(aZ) {
		goto cN
	}
	gz = gy
cO:
	cz = aZ
	cB = v - 1
	cD = 0
	ar = cz
	cA = cB
	cC = cD
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != gz {
		goto cQ
	}
	a0 = v<<1 + 5
	gA = a0 + v
	if uint32(gA) < uint32(a0) {
		goto cR
	}
	gB = gA
cS:
	cF = a0
	cH = v - 1
	cJ = 0
	as = cF
	cG = cH
	cI = cJ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != gB {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 0
	lr = base.I32_div_u_s(cC-cI, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = lr
	g = l1
	l = i
	h = aW
	j = d
	n = e
	k = f
	goto b
bc:
	gn = 0
	m.StepsLeft = b - 1
	la = Fn3191(m, e, 8, 1)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if la != 0 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lc = Fn3178(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if uint32(lc) < 9 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = lf
	gp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = 16711935
	gq = 8
	gr = 24
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.I32_rotr(gp&aV, gq) | base.I32_rotr(gp, gr)&aV
	gs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = base.I32_rotr(gs&aV, gq) | base.I32_rotr(gs, gr)&aV
	g = l1
	l = i
	h = aU
	j = d
	n = e
	k = f
	goto b
bb:
	if aS != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	k8 = Fn2160(m, e, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k8
	j = d
	n = e
	k = f
	goto b
ba:
	gk = 0
	m.StepsLeft = b - 1
	kZ = Fn3191(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != 0 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	k1 = Fn3178(m, e, d+16, 5)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 5 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = 3
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k4
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = k5
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	gm = 7
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = int32(uint32(base.I32_extend8_s(gl))>>(uint(gm)%32)) & (gl&gm + 1)
	g = l1
	l = i
	h = an
	j = d
	n = e
	k = f
	goto b
cV:
	m.StepsLeft = b - 1
	k6 = Fn2160(m, e, aS)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k6
	j = d
	n = e
	k = f
	goto b
cE:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ao)>>3)))))
	cm = 1
	ci = ao + cm
	ck = cj - cm
	cl = int32(int64(int32(uint32(ll)>>(uint((ao^-1)&7)%32))&cm<<(uint(cj)%32)) + int64(v))
	ao = ci
	cj = ck
	v = cl
	goto cD
cF:
	gv = aX
	goto cG
cI:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ap)>>3)))))
	cs = 1
	cn = ap + cs
	cp = co - cs
	cr = int32(int64(int32(uint32(lm)>>(uint((ap^-1)&7)%32))&cs<<(uint(co)%32)) + int64(cq))
	ap = cn
	co = cp
	cq = cr
	goto cH
cJ:
	gx = aY
	goto cK
cM:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(aq)>>3)))))
	cy = 1
	ct = aq + cy
	cv = cu - cy
	cx = int32(int64(int32(uint32(ln)>>(uint((aq^-1)&7)%32))&cy<<(uint(cu)%32)) + int64(cw))
	aq = ct
	cu = cv
	cw = cx
	goto cL
cN:
	gz = aZ
	goto cO
cQ:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ar)>>3)))))
	cE = 1
	cz = ar + cE
	cB = cA - cE
	cD = int32(int64(int32(uint32(lp)>>(uint((ar^-1)&7)%32))&cE<<(uint(cA)%32)) + int64(cC))
	ar = cz
	cA = cB
	cC = cD
	goto cP
cR:
	gB = a0
	goto cS
cU:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(as)>>3)))))
	cK = 1
	cF = as + cK
	cH = cG - cK
	cJ = int32(int64(int32(uint32(lq)>>(uint((as^-1)&7)%32))&cK<<(uint(cG)%32)) + int64(cI))
	as = cF
	cG = cH
	cI = cJ
	goto cT
cj:
	m.StepsLeft = b - 1
	lz = Fn3191(m, e, 8, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		aN = z
		aO = a1
		goto k
	}
	m.StepsLeft = b - 1
	A = Fn3197(m, e, -1)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if A == 0 {
		aN = z
		aO = a1
		goto k
	}
	a2 = 0
	gD = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a3 = gD << 1
	if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(a3))%32))) < uint32(gE) {
		goto cX
	}
	gF = a3 * gE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	m.StepsLeft = b - 1
	at = Fn5049(m, a2, 1, gF, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if at == 0 {
		goto cY
	}
	lH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	cL = Fn2149(m, at, d+8, A+16, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if 32767 < a3 {
		au = at
		a4 = cL
		goto T
	}
	if cL == -5 {
		a2 = at
		gD = a3
		goto cW
	}
	au = at
	a4 = cL
T:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lJ&64 != 0 {
		goto U
	}
	lK = *(*int32)(unsafe.Add(a, uint32(A)))
	gH = lK - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4984(m, A)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
U:
	if a4 != 0 {
		goto V
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gI == 0 {
		goto V
	}
	base.MemoryCopy(m, z, au, gI)
V:
	if au != 0 {
		goto cZ
	}
c0:
	if a4 != 0 {
		aN = z
		aO = 0
		goto k
	}
	goto ck
cX:
	au = a2
	a4 = -4
	goto T
cY:
	m.StepsLeft = b - 1
	Fn4984(m, z)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lE&64 != 0 {
		goto v
	}
	lF = *(*int32)(unsafe.Add(a, uint32(A)))
	gG = lF - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4984(m, A)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto v
cZ:
	m.StepsLeft = b - 1
	Fn4984(m, au)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto c0
cm:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(av)>>3)))))
	cR = 1
	cN = av + cR
	cP = cO - cR
	cQ = int32(int64(int32(uint32(lO)>>(uint((av^-1)&7)%32))&cR<<(uint(cO)%32)) + int64(w))
	av = cN
	cO = cP
	w = cQ
	goto cl
cn:
	gK = a5
	goto co
cq:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(aw)>>3)))))
	cX = 1
	cS = aw + cX
	cU = cT - cX
	cW = int32(int64(int32(uint32(lP)>>(uint((aw^-1)&7)%32))&cX<<(uint(cT)%32)) + int64(cV))
	aw = cS
	cT = cU
	cV = cW
	goto cp
cr:
	gM = a6
	goto cs
cu:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ax)>>3)))))
	c3 = 1
	cY = ax + c3
	c0 = cZ - c3
	c2 = int32(int64(int32(uint32(lQ)>>(uint((ax^-1)&7)%32))&c3<<(uint(cZ)%32)) + int64(c1))
	ax = cY
	cZ = c0
	c1 = c2
	goto ct
cv:
	gO = a7
	goto cw
cy:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ay)>>3)))))
	c9 = 1
	c4 = ay + c9
	c6 = c5 - c9
	c8 = int32(int64(int32(uint32(lS)>>(uint((ay^-1)&7)%32))&c9<<(uint(c5)%32)) + int64(c7))
	ay = c4
	c5 = c6
	c7 = c8
	goto cx
cz:
	gQ = a8
	goto cA
cC:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(az)>>3)))))
	df = 1
	da = az + df
	dc = db - df
	de = int32(int64(int32(uint32(lT)>>(uint((az^-1)&7)%32))&df<<(uint(db)%32)) + int64(dd))
	az = da
	db = dc
	dd = de
	goto cB
ch:
	m.StepsLeft = b - 1
	di = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l8
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dk = di
	gZ = ma
	goto ci
cg:
	if dl <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	mo = Fn3191(m, e, dl-8, 1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if mo == 0 {
		goto J
	}
	goto x
cc:
	mx = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if mx != 541934160 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	goto l
cd:
	if dn == 2147483647 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	do = dn + 1
	goto ce
cf:
	if uint32(do) < 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	mD = Fn3178(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if mD != 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	g6 = 8
	g7 = base.I32_extend16_s(g5<<(uint(g6)%32) | int32(uint32(g5)>>(uint(g6)%32)))
	if g7 <= 0 {
		goto l
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	g9 = 8
	ha = base.I32_extend16_s(g8<<(uint(g9)%32) | int32(uint32(g8)>>(uint(g9)%32)))
	if ha <= 0 {
		goto l
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if 31 < uint32((hb-1)&255) {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	g = l1
	l = i
	h = aA
	j = d
	n = e
	k = f
	goto b
c1:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg != 0 {
		goto c2
	}
	hh = 256
c3:
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hi != 0 {
		goto c4
	}
	hj = 256
c5:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hj
	g = l1
	l = i
	h = F
	j = d
	n = e
	k = f
	goto b
S:
	goto c1
ca:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = mW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hf
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = mX
	goto cb
c2:
	hh = hg
	goto c3
c4:
	hj = hi
	goto c5
b5:
	dv = 1
	ho = hl - dv
	if ho != 0 {
		dt = dt + dv
		du = du + dv
		hl = ho
		goto b4
	}
	hp = 0
	goto b6
b7:
	if U == 76 {
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
		hs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
		ht = 1
		*(*int32)(unsafe.Add(a, uint32(V))) = m6 | hs&63<<8 + ht
		m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
		dw = m7<<2 | int32(uint32(hs)>>6) | m8&15<<10 + ht
		goto R
	}
	if U != 32 {
		goto b8
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	hq = 63
	hr = 8
	*(*int32)(unsafe.Add(a, uint32(V))) = m2 | m3&hq<<(uint(hr)%32)
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = m4 | m5&hq<<(uint(hr)%32)
	goto R
bW:
	base.MemoryFill(m, bb, int32(0), int32(40))
	goto bX
W:
	r = 2
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(x)
	r = y
	goto d
m:
	y = 2
	goto e
f:
	jD = 0
	if base.B2i32(bb == jD)|D == jD {
		goto c6
	}
	if D != 0 {
		r = D
		goto d
	}
c7:
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 0
	goto Q
X:
	D = 0
	goto f
c8:
	D = 2
	goto f
Y:
	goto c8
bZ:
	hA = c + 273
	bc = hz
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hB = Fn2130(m, 1, c+312, bc, c+308, c+356)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if hB != 0 {
		r = hB
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if bd != 1717924457 {
		goto da
	}
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	bz = oY
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	jf = Fn2130(m, 2, c+312, bz, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if jf != 0 {
		bD = jf
		goto y
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if o0 == 1735223652 {
		goto dc
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jz = Fn2131(m, c+312, ps)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if jz != 0 {
		bD = jz
		goto y
	}
dd:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	bz = bz - pu
	goto db
de:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if pw != 0 {
		goto df
	}
	jB = 4
dg:
	r = jB
	goto d
g:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+356))
	jA = bc - pv
	if jA != 0 {
		bc = jA
		goto c9
	}
	goto de
da:
	if bd != 1718511977 {
		goto dh
	}
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(oy)
	iS = 4
	iT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if oz != 0 {
		goto di
	}
	ai = 2
dj:
	if uint32(iT) < uint32(ai) {
		r = iS
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	iU = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, oA, ai)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if iU == 0 {
		goto W
	}
	qi = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qi + base.I64_extend_i32_u(ai)
	eD = iU
	eE = ai
	eF = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE != 0 {
		goto dl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	eG = iT - ai
	I = oF
	J = oE
	iW = eF + 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = iW - 1
	if iX != 0 {
		goto dn
	}
	jd = I
	je = J
do:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jd)
	goto g
dh:
	if bd != 1886548073 {
		goto dp
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+372))
	dz = np
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hF = Fn2130(m, 2, c+312, dz, c+308, c+376)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if hF != 0 {
		bw = hF
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+392))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if hG != 1634562153 {
		goto dr
	}
	is = 4
	if uint32(W) < uint32(is) {
		D = is
		goto f
	}
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	it = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, 4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if it == 0 {
		D = ei
		goto f
	}
	iu = 4
	el = it
	em = iu
	en = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if em != 0 {
		goto dt
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if nX != 0 {
		goto du
	}
	aC = 2
dv:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+388))
	iw = 1
	bo = nY & iw
	eo = aC | iw
	if bo != 0 {
		goto dw
	}
	ix = -129
dx:
	qh = *(*int64)(unsafe.Add(a, uint32(c)+328))
	aD = bo + 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+109)))
	aE = iu
	ep = nZ
	aF = n0
	bp = 0
	bJ = qh + 4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == en {
		goto dz
	}
	if base.B2i32(bp == 32)|base.B2i32(31 < uint32(aF&255)) != 0 {
		goto dA
	}
	eq = aE + eo
	if uint32(W) < uint32(eq) {
		goto Z
	}
	m.StepsLeft = b - 1
	er = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, eo)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if er == 0 {
		D = ei
		goto f
	}
	es = er
	et = aC
	bq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 0 {
		goto dC
	}
	eu = er + aC
	ev = 1
	br = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ev != 0 {
		goto dE
	}
	bs = 0
	ew = ep
	bt = eq
	ac = aF
	aQ = bJ + base.I64_extend_i32_u(eo)
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != br {
		goto dG
	}
	aE = br*aD + eq
	ep = ew
	aF = ac
	bp = bp + 1
	bJ = aQ
	goto dy
dH:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iR = Fn2131(m, c+312, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if iR != 0 {
		r = iR
		goto d
	}
	goto g
dI:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jV
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(be)
	ot = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(N)
	ou = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iQ = Fn2131(m, c+312, ou-N)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if iQ != 0 {
		r = iQ
		goto d
	}
	goto g
dp:
	if bd != 1836345712 {
		goto dH
	}
	hC = 4
	nk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if nk != 0 {
		goto dJ
	}
	N = 2
dK:
	if uint32(bc) < uint32(N) {
		r = hC
		goto d
	}
	jV = *(*int64)(unsafe.Add(a, uint32(c)+328))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hD = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, nl, N)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if hD == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jV + base.I64_extend_i32_u(N)
	dx = hD
	dy = N
	be = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy != 0 {
		goto dM
	}
	if uint32(be) <= 255 {
		goto dI
	}
	r = 3
	goto d
dJ:
	N = hC
	goto dK
dM:
	hE = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	dx = dx + hE
	dy = dy - hE
	be = no | be<<8
	goto dL
q:
	os = *(*int32)(unsafe.Add(a, uint32(c)+376))
	iP = dz - os
	if iP != 0 {
		dz = iP
		goto dq
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ah)
	if P != 1 {
		r = P
		goto d
	}
	goto q
Z:
	D = 4
	goto f
z:
	if bw != 1 {
		r = bw
		goto d
	}
	goto g
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	o = c + 8
	ad = 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if n8 == 0 {
		O = ad
		goto i
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+166)))
	if n9 == 0 {
		O = ad
		goto i
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+264)))
	if oa == 0 {
		O = ad
		goto i
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if eA == 0 {
		goto aa
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	aG = c + 61
	eB = ob
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		goto aa
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if oc != eA {
		goto ab
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if od != 1 {
		goto ab
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(of)
aa:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if og != 0 {
		goto A
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if iK == 0 {
		goto ac
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	eC = c + 109
	iL = oh + 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = iL - 1
	if iM == 0 {
		goto ac
	}
	iN = eC + 2
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(eC+1))))
	if oi != iK {
		eC = iN
		iL = iM
		goto dO
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(ok)
A:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	m.StepsLeft = b - 1
	oo = Fn2135(m, o, on, 0)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		O = ad
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if op != 0 {
		goto dP
	}
dQ:
	O = 0
i:
	if O == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	iO = Fn2131(m, c+312, W-bu)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if iO == 0 {
		goto q
	}
	bw = iO
	goto z
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = 1
	goto r
dz:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = ep
	goto r
dR:
	m.StepsLeft = b - 1
	iJ = Fn2131(m, c+312, W)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if iJ != 0 {
		bw = iJ
		goto z
	}
	goto q
dr:
	if hG != 1868787817 {
		goto dR
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = nt
	u = nr
	B = 1
	t = nu
	dA = W
	x = ns
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hH = Fn2130(m, 3, c+312, dA, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if hH != 0 {
		ae = E
		P = hH
		af = u
		ag = t
		ah = x
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bf != 1127315041 {
		goto dT
	}
	h0 = 4
	if uint32(C) < 3 {
		y = h0
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	h1 = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, nK, 3)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if h1 == 0 {
		goto m
	}
	qg = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qg + 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+2)))
	if bi&96 == 32 {
		y = h0
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dW))|base.B2i32(255 < uint32(B)) == 0 {
		goto dU
	}
	dY = 1
dV:
	m.StepsLeft = b - 1
	h6 = Fn2131(m, c+312, C-3)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if h6 != 0 {
		ae = dY
		P = h6
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dY
	Z = u
	aa = t
	ab = x
s:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ir = dA - nU
	if ir != 0 {
		E = Y
		u = Z
		B = B + 1
		t = aa
		dA = ir
		x = ab
		goto dS
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	goto q
dW:
	m.StepsLeft = b - 1
	iq = Fn2131(m, c+312, C)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if iq != 0 {
		ae = E
		P = iq
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = E
	Z = u
	aa = t
	ab = x
	goto s
dX:
	if uint32(C) < 29 {
		bm = 0
		bn = t
		goto B
	}
	h7 = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	bj = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 29)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if bj == 0 {
		y = h7
		goto e
	}
	jW = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 29
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if base.B2i32(dZ == 0)|base.B2i32(dZ != ia) != 0 {
		d3 = dZ
		d4 = ia
		goto ad
	}
	d0 = bj + 1
	d1 = 8564001
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if bk == 0 {
		d3 = bk
		d4 = d2
		goto ad
	}
	ib = 1
	if bk == d2 {
		d0 = d0 + ib
		d1 = d1 + ib
		goto dY
	}
	d3 = bk
	d4 = d2
ad:
	if d3-d4 == 0 {
		goto dZ
	}
	ie = -29
	if uint32(C) < 44 {
		bm = ie
		bn = t
		goto B
	}
	d5 = bj
	d6 = 8818729
	ig = 29
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ih == ii {
		goto d1
	}
	ik = ih - ii
d2:
	if ik != 0 {
		bm = ie
		bn = t
		goto B
	}
	m.StepsLeft = b - 1
	d8 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 15)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if d8 == 0 {
		y = h7
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 44
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	il = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if base.B2i32(d9 == 0)|base.B2i32(d9 != il) != 0 {
		ed = d9
		ee = il
		goto ae
	}
	ea = d8 + 1
	eb = 8818759
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if bl == 0 {
		ed = bl
		ee = ec
		goto ae
	}
	im = 1
	if bl == ec {
		ea = ea + im
		eb = eb + im
		goto d3
	}
	ed = bl
	ee = ec
ae:
	if ed-ee != 0 {
		goto d4
	}
	in = 1
d5:
	bm = -44
	bn = in
B:
	ef = E
	io = bm
	eg = bn
	eh = x
d6:
	m.StepsLeft = b - 1
	ip = Fn2131(m, c+312, io+C)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if ip == 0 {
		Y = ef
		Z = u
		aa = eg
		ab = eh
		goto s
	}
	ae = ef
	P = ip
	af = u
	ag = eg
	ah = eh
	goto h
dT:
	if bf == 1131967841 {
		goto dX
	}
	if bf != 1769498992 {
		goto d7
	}
	aB = 4
	if C == 0 {
		y = aB
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hQ = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if hQ == 0 {
		goto m
	}
	qf = *(*int64)(unsafe.Add(a, uint32(c)+328))
	dL = hQ
	dM = 1
	H = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != 0 {
		goto d9
	}
	if H == 0 {
		y = aB
		goto e
	}
	hS = H + 1
	if uint32(C) < uint32(hS) {
		y = aB
		goto e
	}
	m.StepsLeft = b - 1
	hT = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if hT == 0 {
		goto m
	}
	dN = hT
	dO = 1
	X = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != 0 {
		goto eb
	}
	if X == 0 {
		y = aB
		goto e
	}
	hV = 1
	dP = hV
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == H {
		goto ed
	}
	m.StepsLeft = b - 1
	hW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if hW == 0 {
		goto m
	}
	dQ = hW
	dR = 1
	dS = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dR != 0 {
		goto ef
	}
	if dS != X {
		y = aB
		goto e
	}
	hY = dP + 1
	if hY != 34 {
		dP = hY
		goto ec
	}
	y = 3
	goto e
d7:
	if bf != 1701868393 {
		goto dW
	}
	if uint32(C) < 8 {
		goto eg
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	dB = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, nw, 8)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if dB == 0 {
		goto m
	}
	qe = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qe + 8
	hI = 4
	dC = dB
	dD = hI
	bg = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD != 0 {
		goto ei
	}
	hK = 0
	hL = 4
	dE = dB + hL
	dF = hL
	bh = hK
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF != 0 {
		goto ek
	}
	if base.B2i32(bg == hK)|base.B2i32(bh == 0) != 0 {
		y = hI
		goto e
	}
	hN = 255
	hO = u & hN
	if base.B2i32(7 < uint32(hO))|base.B2i32(uint32(hN) < uint32(B)) == 0 {
		goto el
	}
	dH = 1
	dI = u
em:
	m.StepsLeft = b - 1
	hP = Fn2131(m, c+312, C-8)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if hP != 0 {
		ae = dH
		P = hP
		af = dI
		ag = t
		ah = x
		goto h
	}
	Y = dH
	Z = dI
	aa = t
	ab = x
	goto s
eg:
	y = 4
	goto e
ei:
	hJ = 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + hJ
	dD = dD - hJ
	bg = nz | bg<<8
	goto eh
ek:
	hM = 1
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + hM
	dF = dF - hM
	bh = nA | bh<<8
	goto ej
el:
	dG = c + 176 + hO*12
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(B)
	dH = E
	dI = u + 1
	goto em
d9:
	hR = 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dL = dL + hR
	dM = dM - hR
	H = nD | H<<8
	goto d8
eb:
	hU = 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dN = dN + hU
	dO = dO - hU
	X = nF | X<<8
	goto ea
ed:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qf + base.I64_extend_i32_u(H-hV) + 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dT))|base.B2i32(255 < uint32(B|H|X)) == 0 {
		goto en
	}
	dV = 1
eo:
	m.StepsLeft = b - 1
	hZ = Fn2131(m, c+312, C-hS)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if hZ != 0 {
		ae = dV
		P = hZ
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dV
	Z = u
	aa = t
	ab = x
	goto s
ef:
	hX = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dQ = dQ + hX
	dR = dR - hX
	dS = nH | dS<<8
	goto ee
en:
	dU = hA + dT*3
	*(*uint8)(unsafe.Add(a, uint32(dU)+2)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(dU)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(B)
	nI = dT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nI)
	dV = E
	goto eo
dU:
	h2 = 3
	dX = hA + dW*h2
	if bi&16 != 0 {
		goto ep
	}
	h3 = h2
eq:
	*(*uint8)(unsafe.Add(a, uint32(dX)+2)) = uint8(h3)
	if bi&32 != 0 {
		goto er
	}
	h4 = 10
es:
	if bi&64 != 0 {
		goto et
	}
	h5 = 8
eu:
	*(*uint8)(unsafe.Add(a, uint32(dX)+1)) = uint8(h5)
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(B)
	nN = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nN)
	dY = E
	goto dV
ep:
	h3 = 1
	goto eq
er:
	h4 = 12
	goto es
et:
	h5 = h4
	goto eu
dZ:
	nQ = base.B2i32(uint32(B) < 256)
	if uint32(B) < 256 {
		goto ev
	}
	ic = 1
ew:
	if uint32(B) < 256 {
		goto ex
	}
	id = x
ey:
	ef = ic
	io = -29
	eg = t
	eh = id
	goto d6
ev:
	ic = E
	goto ew
ex:
	id = B
	goto ey
d1:
	d7 = 1
	ij = ig - d7
	if ij != 0 {
		d5 = d5 + d7
		d6 = d6 + d7
		ig = ij
		goto d0
	}
	ik = 0
	goto d2
d4:
	in = t
	goto d5
dt:
	iv = 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	el = el + iv
	em = em - iv
	en = nW | en<<8
	goto ds
du:
	aC = 4
	goto dv
dw:
	ix = -32769
	goto dx
dC:
	iy = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	es = es + iy
	et = et - iy
	bq = n2 | bq<<8
	goto dB
dE:
	iz = 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	eu = eu + iz
	ev = ev - iz
	br = n3 | br<<8
	goto dD
af:
	bs = bs + 1
	ew = iH
	bt = bt + aD
	ac = iI
	aQ = base.I64_extend_i32_u(aD) + aQ
	goto dF
ez:
	iH = 1
	iI = ac
	goto af
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	n6 = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(n6)
	bu = bt
	bv = 1
	goto r
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(ac)
	bu = aE + (aC | bo<<5 + 33)
	bv = 1
	goto r
dG:
	if bs == 32 {
		goto eB
	}
	iA = ac & 255
	if 31 < uint32(iA) {
		goto eA
	}
	if uint32(W) < uint32(bt+bo+1) {
		goto Z
	}
	m.StepsLeft = b - 1
	iB = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, aD)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if iB == 0 {
		D = ei
		goto f
	}
	ex = iB
	ey = aD
	ez = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey != 0 {
		goto eD
	}
	iD = ez & ix
	iE = 255
	if base.B2i32(uint32(iE) < uint32(iD))|base.B2i32(uint32(iE) < uint32(bq)) != 0 {
		goto ez
	}
	iF = 1
	iG = c + 110 + iA<<(uint(iF)%32)
	*(*uint8)(unsafe.Add(a, uint32(iG)+1)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(iD)
	iH = ew
	iI = ac + iF
	goto af
eD:
	iC = 1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	ex = ex + iC
	ey = ey - iC
	ez = n5 | ez<<8
	goto eC
ab:
	aG = aG + 3
	eB = eB - 1
	goto dN
ac:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	if ol == 0 {
		O = ad
		goto i
	}
	if eA == 0 {
		goto A
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o)+51)))
	if om == 0 {
		O = ad
		goto i
	}
	goto A
dP:
	oq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = oq + 1
	goto dQ
di:
	ai = iS
	goto dj
dl:
	iV = 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eD = eD + iV
	eE = eE - iV
	eF = oD | eF<<8
	goto dk
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bx)
	if aI != 1 {
		r = aI
		goto d
	}
	goto g
C:
	r = eP
	goto d
dn:
	eH = c + 312
	m.StepsLeft = b - 1
	iY = Fn2130(m, 2, eH, eG, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if iY != 0 {
		aI = iY
		bx = I
		by = J
		goto t
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if oH == 1701211753 {
		goto eE
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jb = Fn2131(m, c+312, oU)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if jb != 0 {
		aI = jb
		bx = I
		by = J
		goto t
	}
	eN = I
	eO = J
eF:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	jc = eG - oW
	if jc != 0 {
		eG = jc
		I = eN
		J = eO
		iW = iX
		goto dm
	}
	jd = eN
	je = eO
	goto do
eE:
	iZ = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	i1 = 2
	oI = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oI == i1 {
		goto eG
	}
	aH = iZ
eH:
	i2 = aH + 6
	if uint32(i0) < uint32(i2) {
		eP = iZ
		goto C
	}
	i3 = 2
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i4 = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, oJ, aH)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if i4 == 0 {
		eP = i3
		goto C
	}
	qj = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qj + base.I64_extend_i32_u(aH)
	eI = i4
	eJ = aH
	aj = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 0 {
		goto eJ
	}
	m.StepsLeft = b - 1
	i6 = Fn2131(m, eH, 2)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if i6 != 0 {
		aI = i6
		bx = I
		by = J
		goto t
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i7 = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, oO, 4)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if i7 == 0 {
		eP = i3
		goto C
	}
	qk = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qk + 4
	oR = base.B2i32(uint32(aj) < 256)
	if uint32(aj) < 256 {
		goto eK
	}
	i8 = 1
eL:
	eK = *(*int32)(unsafe.Add(a, uint32(i7)))
	oS = base.B2i32(eK == 1885433204)
	if eK == 1885433204 {
		goto eM
	}
	eL = I
eN:
	if uint32(aj) < 256 {
		goto eO
	}
	i9 = J
eP:
	if eK == 1885433204 {
		goto eQ
	}
	eM = J
eR:
	m.StepsLeft = b - 1
	ja = Fn2131(m, eH, i0-i2)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if ja == 0 {
		eN = eL
		eO = eM
		goto eF
	}
	aI = ja
	bx = eL
	by = eM
	goto t
eG:
	aH = i1
	goto eH
eJ:
	i5 = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	eI = eI + i5
	eJ = eJ - i5
	aj = oM | aj<<8
	goto eI
eK:
	i8 = I
	goto eL
eM:
	eL = i8
	goto eN
eO:
	i9 = aj
	goto eP
eQ:
	eM = i9
	goto eR
eS:
	if bD != 1 {
		r = bD
		goto d
	}
	goto g
y:
	goto eS
dc:
	eQ = 4
	eR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if bA != 0 {
		goto eT
	}
	G = 2
eU:
	eS = G + 2
	if uint32(eR) < uint32(eS) {
		D = eQ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	eT = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, eS)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if eT == 0 {
		goto Y
	}
	if bA != 0 {
		goto eV
	}
	ji = -36
eW:
	eU = eT
	eV = G
	bB = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV != 0 {
		goto eY
	}
	eW = eT + G
	eX = 2
	aJ = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 0 {
		goto e0
	}
	if bA != 0 {
		goto e1
	}
	jX = 1
e2:
	if bA != 0 {
		goto e3
	}
	jl = 1
e4:
	jm = 2
	ql = *(*int64)(unsafe.Add(a, uint32(c)+328))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aK = 0
	eY = G<<1 + jm
	aL = o5
	eZ = o4
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == aJ {
		goto e6
	}
	if aK != 16 {
		goto e7
	}
	jn = ji
	jo = 1
	jY = base.I64_extend_i32_u(G << 4)
e8:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jY + (ql + base.I64_extend_i32_u(eS))
	p = c + 8
	ak = 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if o6 == 0 {
		Q = ak
		goto j
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+166)))
	if o7 == 0 {
		Q = ak
		goto j
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+264)))
	if o8 == 0 {
		Q = ak
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if e0 == 0 {
		goto ag
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	aM = c + 61
	e1 = o9
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		goto ag
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if pa != e0 {
		goto ah
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	if pb != 1 {
		goto ah
	}
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(pc)
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pd)
ag:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if pe != 0 {
		goto D
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if jp == 0 {
		goto ai
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+101)))
	e2 = c + 109
	jq = pf + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = jq - 1
	if jr == 0 {
		goto ai
	}
	js = e2 + 2
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if pg != jp {
		e2 = js
		jq = jr
		goto fa
	}
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(ph)
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pi)
D:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	m.StepsLeft = b - 1
	pm = Fn2135(m, p, pl, 0)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		Q = ak
		goto j
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pn != 0 {
		goto fb
	}
fc:
	Q = 0
j:
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	jt = Fn2131(m, c+312, jn+eR)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if jt == 0 {
		goto dd
	}
	bD = jt
	goto y
eT:
	G = eQ
	goto eU
eV:
	ji = -70
	goto eW
eY:
	jj = 1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	eU = eU + jj
	eV = eV - jj
	bB = o2 | bB<<8
	goto eX
e0:
	jk = 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eW = eW + jk
	eX = eX - jk
	aJ = o3 | aJ<<8
	goto eZ
e1:
	jX = 2
	goto e2
e3:
	jl = 2
	goto e4
e7:
	if uint32(eR) < uint32(eY) {
		D = eQ
		goto f
	}
	m.StepsLeft = b - 1
	ju = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, G)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if ju == 0 {
		goto Y
	}
	e3 = ju
	e4 = G
	bC = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e4 != 0 {
		goto fe
	}
	if base.B2i32(255 < uint32(bB))|base.B2i32(255 < uint32(bC)) != 0 {
		goto aj
	}
	jw = aL & 255
	if 15 < uint32(jw) {
		goto aj
	}
	e5 = c + 61 + jw*3
	*(*uint8)(unsafe.Add(a, uint32(e5)+2)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(bC)
	jx = aL + 1
	jy = eZ
ff:
	aK = aK + 1
	eY = eY + G
	aL = jx
	eZ = jy
	goto e5
e6:
	jn = (aJ^-1)<<(uint(jl)%32) - jm
	jo = eZ
	jY = base.I64_extend_i32_u(aJ) << (uint(jX) % 64)
	goto e8
ah:
	aM = aM + 3
	e1 = e1 - 1
	goto e9
ai:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if pj == 0 {
		Q = ak
		goto j
	}
	if e0 == 0 {
		goto D
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if pk == 0 {
		Q = ak
		goto j
	}
	goto D
fb:
	po = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = po + 1
	goto fc
aj:
	jx = aL
	jy = 1
	goto ff
fe:
	jv = 1
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e3 = e3 + jv
	e4 = e4 - jv
	bC = pr | bC<<8
	goto fd
df:
	jB = 3
	goto dg
c6:
	base.MemoryCopy(m, bb, c+16, int32(40))
	goto c7
b0:
	jF = 2
	goto b1
b2:
	m.StepsLeft = b - 1
	fc = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(L)+72))
	*(*int64)(unsafe.Add(a, uint32(fc))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(L)+80))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = qn
	jG = fc
	goto b3
fg:
	if bF == 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bF)))
	pH = *(*int32)(unsafe.Add(a, uint32(jL)+16))
	m.StepsLeft = b - 1
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jL)))
	g = l1
	l = pK
	h = pI
	j = d
	n = e
	k = f
	goto b
E:
	goto fg
u:
	bF = 0
	goto E
bq:
	pB = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(pB) <= uint32(f) {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, _consts[11]))
	jH = pC + f<<4
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+8)))
	if pD != 0 {
		bF = jH
		goto E
	}
	goto u
bs:
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if pG == 0 {
		bF = bE
		goto E
	}
	goto bt
bI:
	pT = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if pT != 2 {
		goto p
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+16)))
	if pU != 30832 {
		goto p
	}
	goto bJ
bK:
	pV = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if pV != 2 {
		goto p
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(fe)+16)))
	if pW != 30832 {
		goto p
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn740(m, g, 8475918, 4, jN)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn740(m, g, 8495564, 8, jO)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bP
bQ:
	jQ = l
	goto bS
bR:
	m.StepsLeft = b - 1
	jP = Fn4628(m, 57617976, k)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		p2 = *(*int32)(unsafe.Add(a, uint32(jP)))
		p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
		ff = p3
		goto O
	}
	ff = 8616517
	goto O
bT:
	m.StepsLeft = b - 1
	Fn744(m, g, 8450008, 10, jR)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn744(m, g, 8449996, 11, jS)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn4686(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e4, i0, v, e5, cA, i1, be, i2, e6, i3, i4, e7, ag, ah, i5, e8 int32
	var i6, e9, fa, i7, fb, fc, cB, cC, i8, i9, cD, ja, jb, fd, fe, jc int32
	var ai, jd, ff, fg, je, jf, cE, jg, cF, fh, jh, cG, ji, jj, fi, fj int32
	var jk, jl, jm, jn, jo, cH, fk, jp, jq, fl, jr, js, jt, d, cI, cJ int32
	var cK, ju, jv, jw, bf, jx, fm, cL, jy, jz, fn, cM, bg, fo, fp, aj int32
	var bh, cN, fq, fr, fs, ak, jA, cO, bi, cP, ft, fu, jB, cQ, fv, jC int32
	var fw, fx, jD, al, w, cR, fy, jE, am, i, j, jF, p, bj, jG, jH int32
	var jI, cS, cT, K, L, bk, jJ, fz, an, jK, fA, jL, jM, cU, cV, cW int32
	var cX, ao, ap, jN, fB, jO, jP, jQ, cY, cZ, N, O, bl, jR, fC, aq int32
	var jS, fD, jT, jU, c0, c1, c2, c3, P, jV, c4, c5, jW, fE, c6, bm int32
	var Q, R, jX, ar, jY, fF, jZ, j0, c7, c8, c9, da, bn, bo, bp, fG int32
	var fH, j1, bq, S, j2, j3, db, j4, as, j5, fI, br, at, bs, bt, au int32
	var bu, j6, j7, dc, j8, av, j9, fJ, ka, kb, dd, de, kc, aw, kd, fK int32
	var fL, df, dg, bv, bw, bx, ax, ke, ay, kf, fM, by, az, bz, bA, bB int32
	var bC, kg, aA, kh, fN, ki, kj, dh, di, n, q, dj, fO, fP, fQ, fR int32
	var fS, dk, dl, dm, kk, dn, do, aB, fT, fU, dp, fV, kl, km, kn, dq int32
	var ko, fW, dr, fX, kp, kq, kr, ks, aC, bD, bE, fY, ds, fZ, f0, f1 int32
	var f2, f3, dt, du, f4, dv, bF, f5, f6, aD, bG, dw, f7, f8, f9, aE int32
	var kt, dx, bH, dy, ga, gb, ku, dz, gc, kv, gd, ge, kw, c, kx, bI int32
	var ky, gf, aF, bJ, gg, kz, gh, gi, bK, gj, gk, gl, x, g, y, z int32
	var bL, A, dA, aG, kA, kB, bM, kC, kD, kE, kF, kG, dB, T, kH, kI int32
	var kJ, dC, dD, B, C, bN, kK, gm, aH, kL, gn, kM, kN, dE, dF, bO int32
	var bP, aI, aJ, kO, gp, kP, kQ, kR, dG, dH, D, E, bQ, kS, gq, aK int32
	var kT, gr, kU, kV, dI, dJ, bR, bS, F, kW, dK, dL, kX, dM, kY, bT int32
	var dN, U, V, kZ, aL, k0, gs, k1, k2, dO, dP, dQ, dR, gt, k3, aM int32
	var aN, aO, aP, aQ, gu, gv, k4, W, bU, k5, k6, dS, k7, aR, k8, gw int32
	var aS, bV, bW, bX, aT, bY, k9, la, dT, lb, aU, lc, gx, ld, le, dU int32
	var dV, lf, lg, aV, lh, gy, gz, dW, dX, bZ, b0, b1, b2, aW, b3, li int32
	var aX, lj, gA, aY, b4, b5, b6, b7, b8, lk, aZ, ll, gB, lm, ln, dY int32
	var dZ, X, G, Y, Z, d0, gC, gD, gE, gF, gG, b9, d1, d2, d3, d4 int32
	var lo, gH, gI, lp, a0, gJ, ca, d5, gK, cb, d6, gL, gM, gN, d7, d8 int32
	var h, k, l, aa, d9, gO, gP, lq, lr, ea, ls, eb, gQ, lt, ec, lu int32
	var lv, gR, gS, lw, lx, ly, lz, lA, ed, gT, lB, lC, gU, lD, lE, lF int32
	var ab, ee, lG, lH, lI, lJ, lK, ef, eg, a1, a2, gV, lL, lM, lN, lO int32
	var eh, ei, gW, gX, ej, ek, lP, lQ, r, lR, gY, gZ, cc, el, ac, ad int32
	var lS, lT, lU, lV, em, en, g0, g1, g2, g3, g4, lW, lX, eo, lY, ep int32
	var g5, lZ, eq, l0, l1, g6, g7, l2, l3, l4, l5, l6, er, g8, l7, l8 int32
	var g9, l9, ma, mb, a3, a4, a5, ha, hb, mc, ae, cd, md, me, es, mf int32
	var mg, hc, hd, ce, cf, a6, he, et, mh, mi, eu, hf, mj, mk, ml, mm int32
	var ev, ew, hg, hh, ex, ey, a7, cg, mn, mo, ch, ez, ci, cj, eA, eB int32
	var mp, mq, mr, ms, eC, eD, H, s, I, eE, hi, hj, hk, hl, hm, eF int32
	var eG, eH, eI, mt, ck, mu, hn, mv, eJ, eK, mw, ho, hp, hq, o, hr int32
	var mx, my, mz, mA, mB, mC, t, mD, a8, mE, mF, mG, mH, mI, mJ, u int32
	var mK, hs, ht, mL, mM, mN, af, mO, mP, mQ, mR, hu, hv, mS, hw, mT int32
	var mU, mV, mW, mX, mY, hx, cl, hy, mZ, hz, m0, m1, cm, m2, hA, m3 int32
	var hB, m4, m5, m6, cn, m7, hC, hD, eL, a9, hE, m8, m9, na, nb, nc int32
	var hF, nd, ne, f, hG, hH, eM, nf, ng, co, nh, hI, eN, eO, hJ, hK int32
	var hL, e, hM, ni, nj, hN, nk, nl, nm, hO, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, hP, nw, nx, hQ, hR, cp, eP, eQ, hS, ny, nz, hT, hU int32
	var nA, nB, nC, nD, eR, nE, cq, nF, hV, nG, nH, nI, nJ, eS, hW, hX int32
	var eT, hY, hZ, eU, cr, h0, h1, ba, cs, eV, h2, h3, h4, bb, nK, eW int32
	var ct, eX, h5, h6, nL, eY, h7, nM, h8, J, h9, nN, nO, ia, bc, bd int32
	var nP, ib, nQ, ic, id, nR, ie, ig, eZ, e0, nS, nT, e1, nU, nV, ih int32
	var ii, nW, cu, ij, nX, ik, nY, il, im, nZ, n0, in, e2, n1, cv, n2 int32
	var io, n3, cw, n4, ip, iq int32
	var ir, is, it, iu, n5, n6, n7, cx, iv, iw, ix, iy, n8, cy, iz, iA int64
	var iB, iC, n9, oa, ob, cz, iD, iE, iF, iG, oc, od, oe, of, iH, iI int64
	var iJ, iK, og, iL, iM, iN, iO, iP, oh, oi, oj, iQ, iR, iS, iT, ok int64
	var ol, om, on, e3, iU, iV, iW, iX, iY, oo, op, oq, or, iZ, os, ot int64
	var ou int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ji, jk, jn, jp, jr, jy, lu, lw, lz, lB, lD, l0, l2, l5, l7, l9
	_, _, _, _, _, _, _, _, _ = mQ, m3, nu, ny, nA, nG, nI, n3, n4
	e4 = 0
	ir = 0
	i0 = m.G0
	v = i0 - 4128
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ir
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ir
	e5 = 8
	cA = v + e5
	i1 = m.G0
	be = i1 - 16
	m.G0 = be
	i2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	e6 = Fn24361(m, i2, 1, be+e5)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	is = *(*int64)(unsafe.Add(a, uint32(be)+8))
	it = 1000000000
	iu = base.I64_div_u_s(is, it)
	*(*int64)(unsafe.Add(a, uint32(cA))) = iu
	n5 = is - iu*it
	*(*uint32)(unsafe.Add(a, uint32(cA)+8)) = uint32(n5)
ae:
	m.G0 = be + 16
	n6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	n7 = int64(*(*int32)(unsafe.Add(a, uint32(v)+16)))
	i3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if i3 == 0 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if i4&1 != 0 {
		goto k
	}
	e7 = 57623824
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah == 0 {
		goto c
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if i5 == 1 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+24)))
	if i6 == 149 {
		goto ag
	}
	fa = e8
ah:
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	fb = base.I32_div_s(fa-i7, int32(28))
	fc = 0
	cB = fc
	cC = fc
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if uint32(i8) <= uint32(cB) {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)+96))
	cD = i9 + cC
	ja = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if uint32(fb) < uint32(ja) {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if uint32(jb) <= uint32(fb) {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fd&6 != 0 {
		goto d
	}
	fe = ag + fd&-8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+9)))
	if jc&2 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fe)))
	jd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(jd) < 1024 {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ff & 1023
	fg = int32(uint32(ff)>>10) & 1048575
	je = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(je) {
		goto aj
	}
	jn = 57622968
	jo = *(*int32)(unsafe.Add(a, _consts[21]))
	cH = 2
	fk = jo + fg<<(uint(cH)%32)
	jp = 57622976
	jq = *(*int32)(unsafe.Add(a, _consts[22]))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = jq<<(uint(cH)%32) | fl
	jr = 57622992
	js = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = js - fl
	jt = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (fk - jt) >> (uint(cH) % 32)
d:
	cB = cB + 1
	cC = cC + 12
	goto ai
ad:
	*(*int32)(unsafe.Add(a, _consts[23])) = e6
	goto ae
k:
	d = v
	cI = e4
	cJ = 1
	cK = e4
	cx = n6*-1000000000 - n7
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, _consts[18]))
	if ju != 0 {
		goto al
	}
	eS = d
	hW = cI
	hX = cJ
	eT = cK
	e3 = cx
am:
	hY = 1
	hZ = *(*int32)(unsafe.Add(a, _consts[20]))
	eU = *(*int32)(unsafe.Add(a, _consts[18]))
	if hZ != eU+hY {
		goto an
	}
ao:
	if hW&hX&1 != 0 {
		d = eS
		cI = hY
		cJ = 0
		cK = eT
		cx = e3
		goto ak
	}
	J = eS
	h9 = eT
	iU = e3
ap:
	m.StepsLeft = b - 1
	Fn4691(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(nO)
	ia = 57623824
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ia)))
	if bc != 0 {
		goto ar
	}
	n0 = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(n0)
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iV
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iV
	in = 8
	e2 = J + in
	n1 = m.G0
	cv = n1 - 16
	m.G0 = cv
	n2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	io = Fn24361(m, n2, 1, cv+in)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = 0
	iW = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	iX = 1000000000
	iY = base.I64_div_u_s(iW, iX)
	*(*int64)(unsafe.Add(a, uint32(e2))) = iY
	oo = iW - iY*iX
	*(*uint32)(unsafe.Add(a, uint32(e2)+8)) = uint32(oo)
at:
	m.G0 = cv + 16
	n3 = 57623016
	op = *(*int64)(unsafe.Add(a, _consts[24]))
	oq = int64(*(*int32)(unsafe.Add(a, uint32(J)+16)))
	or = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, _consts[24])) = op + (oq + (or*1000000000 + iU))
	ip = J
	iq = h9
au:
	m.G0 = ip + 4128
	m.StepsLeft = b
	return iq
c:
	e7 = ag + 32
	goto af
ag:
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e9 == 0 {
		goto c
	}
	fa = e9
	goto ah
aj:
	jf = *(*int32)(unsafe.Add(a, _consts[21]))
	cE = jf + fg<<2
	jg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if jg&-4 != ai {
		goto av
	}
	cG = cE
aw:
	ji = 57622976
	jj = *(*int32)(unsafe.Add(a, _consts[22]))
	fi = 2
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jj<<(uint(fi)%32) | fj
	jk = 57622992
	jl = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = jl - fj
	jm = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (cG - jm) >> (uint(fi) % 32)
	goto d
av:
	cF = cE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cF + 2097152
	jh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	if ai != jh&-4 {
		cF = fh
		goto ax
	}
	cG = fh
	goto aw
A:
	n4 = 57623016
	os = *(*int64)(unsafe.Add(a, _consts[24]))
	ot = int64(*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[26]))))
	ou = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[24])) = os + (ot + (ou*1000000000 + iZ))
	ip = cw
	iq = 0
	goto au
al:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jv == 1 {
		goto ay
	}
	cL = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(cL)
	jy = 57622996
	jz = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = jz + cL
	fn = *(*int32)(unsafe.Add(a, _consts[20]))
	cM = *(*int32)(unsafe.Add(a, _consts[18]))
	if fn != cM+cL {
		goto az
	}
aA:
	fx = *(*int32)(unsafe.Add(a, _consts[21]))
	jD = *(*int32)(unsafe.Add(a, _consts[20]))
	al = fx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = al + 4
	if fx+jD<<2 != w {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, _consts[20]))
	dl = 4
	dm = dk - 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm == 0 {
		goto aD
	}
	ko = *(*int32)(unsafe.Add(a, _consts[21]))
	fW = ko + dl
	dr = *(*int32)(unsafe.Add(a, uint32(fW)))
	if dr&3 != 0 {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if -1073741825 < fX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fX&1073741823 | 1073741824
	kp = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.StepsLeft = b - 1
	Fn4689(m, kp, d+8)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
B:
	dl = dl + 4
	dm = dm - 1
	goto aC
ay:
	iv = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = iv
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = iv
	jw = m.G0
	bf = jw - 16
	m.G0 = bf
	jx = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	fm = Fn24361(m, jx, 1, bf+8)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = 0
	iw = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	ix = 1000000000
	iy = base.I64_div_u_s(iw, ix)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = iy
	n8 = iw - iy*ix
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = uint32(n8)
aF:
	m.G0 = bf + 16
	cw = d
	iZ = cx
	goto A
aE:
	*(*int32)(unsafe.Add(a, _consts[23])) = fm
	goto aF
az:
	if cM != 0 {
		goto aG
	}
	fw = 1
aH:
	*(*int32)(unsafe.Add(a, _consts[20])) = fw
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto aA
aG:
	bg = *(*int32)(unsafe.Add(a, _consts[21]))
	fo = 2
	fp = 4
	aj = bg + fp
	bh = bg + fn<<(uint(fo)%32) - fp
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aj) < uint32(bh) {
		goto aI
	}
aJ:
	jC = *(*int32)(unsafe.Add(a, _consts[18]))
	fw = jC + 1
	goto aH
aI:
	cN = aj - 4
	fq = aj + (-4 - bg)
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 4
	fs = fq + fr
	ak = cN + fr
	jA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jA&3 != 1 {
		cN = ak
		fq = fs
		goto aK
	}
	cO = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = cO - 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP&3 == 1 {
		cO = bi
		goto aL
	}
	ft = bi + 4
	if uint32(ft) <= uint32(ak) {
		aj = ak
		bh = ft
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	fu = cP & -4
	jB = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	cQ = fs >> 2
	if 524288 <= uint32(cQ) {
		goto aM
	}
	fv = cQ
aN:
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = jB&-1073740801 + fv<<10
	if uint32(bg+cM<<(uint(fo)%32)) < uint32(bi) {
		aj = cN + 8
		bh = bi
		goto C
	}
	goto aJ
aM:
	fv = cQ&524287 | 524288
	goto aN
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if cR&3 != 0 {
		al = w
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if uint32(fy) < 3221225472 {
		al = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = fy & -1073741825
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	am = jE
	i = d + 8
	j = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = am
	bj = jF
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bj&15 - 7 {
	case 0:
		bn = p
		bo = i
		bp = j
		goto D
	case 1:
		goto aP
	default:
		n = i
		q = j
	case 3:
		goto aQ
	}
b:
	if q == 0 {
		goto aR
	}
	fO = q - 1
	fP = n
	fQ = fO
	fR = n + fO<<2 + 8
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fS != 0 {
		am = fS
		i = fP
		j = fQ
		goto l
	}
	al = w
	goto j
aT:
	bx = df
	ax = dg
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 0 {
		n = bv
		q = bw
		goto b
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(ax+9))))
	if ke&2 != 0 {
		goto aV
	}
aW:
	bx = bx - 1
	ax = ax + 16
	goto aU
m:
	goto aT
aQ:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if kc&2 == 0 {
		n = i
		q = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd - 1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if fK < -1073741824 {
		n = i
		q = j
		goto b
	}
	fL = fK&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fL
	p = aw
	bj = fL
	goto aO
D:
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if j1&4 != 0 {
		df = fH
		dg = fG
		bv = bo
		bw = bp
		goto m
	}
	bq = fH
	S = fG
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		n = bo
		q = bp
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if j2 == 12 {
		goto aY
	}
	db = S
aZ:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+9)))
	if j4&2 == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(db)))
	j5 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j5 - 1
	fI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if fI < -1073741824 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fI&1073741823 | -2147483648
	br = bq
	at = S
	bs = bo
	bt = bp
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at + 24
	bu = br - 1
	if bu == 0 {
		am = as
		i = bs
		j = bt
		goto l
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+32))))
	if j6 == 12 {
		goto a0
	}
	dc = au
a1:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+9)))
	if j8&2 == 0 {
		br = bu
		at = au
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	j9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j9 - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if fJ <= -1073741825 {
		br = bu
		at = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fJ&1073741823 | -2147483648
	if bt == 1022 {
		goto a2
	}
	dd = bs
	de = bt
a3:
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2)+8)) = av
	br = bu
	at = au
	bs = dd
	bt = de + 1
	goto n
aP:
	if bj&512 != 0 {
		n = i
		q = j
		goto b
	}
	if bj&128 == 0 {
		ao = i
		ap = j
		goto F
	}
	m.StepsLeft = b - 1
	Fn4656(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cS = jH
	cT = jI
	K = i
	L = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		ao = K
		ap = L
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cS)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if jJ&2 == 0 {
		cW = K
		cX = L
		goto G
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fz | 65536
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fz&131072 == 0 {
		goto a5
	}
a6:
	fA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if fA < -1073741824 {
		cW = K
		cX = L
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fA&1073741823 | -2147483648
	if L == 1022 {
		goto a7
	}
	cU = K
	cV = L
a8:
	*(*int32)(unsafe.Add(a, uint32(cU+cV<<2)+8)) = an
	cW = cU
	cX = cV + 1
G:
	cS = cS + 32
	cT = cT - 2
	K = cW
	L = cX
	goto a4
F:
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(jN)+88))
	if fB == 2789 {
		goto a9
	}
	m.StepsLeft = b - 1
	P = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if P == 0 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	jW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jW - 1
	fE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fE < -1073741824 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fE&1073741823 | -2147483648
	c6 = c5
	bm = c4
	Q = ao
	R = ap
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 == 0 {
		bn = P
		bo = Q
		bp = R
		goto D
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bm+9))))
	if jX&2 == 0 {
		c9 = Q
		da = R
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bm)))
	jY = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY - 1
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fF < -1073741824 {
		c9 = Q
		da = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fF&1073741823 | -2147483648
	if R == 1022 {
		goto bb
	}
	c7 = Q
	c8 = R
bc:
	*(*int32)(unsafe.Add(a, uint32(c7+c8<<2)+8)) = ar
	c9 = c7
	da = c8 + 1
H:
	c6 = c6 - 1
	bm = bm + 16
	Q = c9
	R = da
	goto ba
a:
	m.StepsLeft = b
	return 0
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = jK - 1
	goto a6
a7:
	m.StepsLeft = b - 1
	jL = Fn4688(m, K)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cU = jL
	cV = 0
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4655(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cY = jQ
	cZ = jP
	N = ao
	O = ap
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY == 0 {
		n = N
		q = O
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+9)))
	if jR&2 == 0 {
		c2 = N
		c3 = O
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = fC | 131072
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fC&65536 == 0 {
		goto be
	}
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if fD < -1073741824 {
		c2 = N
		c3 = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD&1073741823 | -2147483648
	if O == 1022 {
		goto bg
	}
	c0 = N
	c1 = O
bh:
	*(*int32)(unsafe.Add(a, uint32(c0+c1<<2)+8)) = aq
	c2 = c0
	c3 = c1 + 1
I:
	cY = cY - 1
	cZ = cZ + 16
	N = c2
	O = c3
	goto bd
be:
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS - 1
	goto bf
bg:
	m.StepsLeft = b - 1
	jT = Fn4688(m, N)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	c0 = jT
	c1 = 0
	goto bh
bb:
	m.StepsLeft = b - 1
	jZ = Fn4688(m, Q)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	c7 = jZ
	c8 = 0
	goto bc
aY:
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	db = j3
	goto aZ
E:
	bq = bq - 1
	S = S + 24
	goto aX
a0:
	j7 = *(*int32)(unsafe.Add(a, uint32(au)))
	dc = j7
	goto a1
a2:
	m.StepsLeft = b - 1
	ka = Fn4688(m, bs)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	dd = ka
	de = 0
	goto a3
bi:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fM&1073741823 | -2147483648
	by = bx
	az = ax
	bz = bv
	bA = bw
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = az + 16
	bC = by - 1
	if bC == 0 {
		am = ay
		i = bz
		j = bA
		goto l
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(az+25))))
	if kg&2 == 0 {
		by = bC
		az = bB
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bB)))
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kh - 1
	fN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if fN <= -1073741825 {
		by = bC
		az = bB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fN&1073741823 | -2147483648
	if bA == 1022 {
		goto bj
	}
	dh = bz
	di = bA
bk:
	*(*int32)(unsafe.Add(a, uint32(dh+di<<2)+8)) = aA
	by = bC
	az = bB
	bz = dh
	bA = di + 1
	goto o
aV:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kf - 1
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if -1073741824 <= fM {
		goto bi
	}
	goto aW
bj:
	m.StepsLeft = b - 1
	ki = Fn4688(m, bz)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	dh = ki
	di = 0
	goto bk
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if dj == 0 {
		al = w
		goto j
	}
	fP = dj
	fQ = 1021
	fR = dj + 4092
	goto aS
bl:
	kr = *(*int32)(unsafe.Add(a, _consts[18]))
	ks = *(*int32)(unsafe.Add(a, _consts[22]))
	aC = 4
	bD = ks
	bE = kr
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC != aB<<2 {
		goto bn
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[20]))
	dv = *(*int32)(unsafe.Add(a, _consts[18]))
	if f4 != dv+1 {
		goto bo
	}
bp:
	ge = 0
	kw = *(*int32)(unsafe.Add(a, _consts[20]))
	c = d
	kx = kw
	bI = 1
	ky = cI
	gf = cJ
	aF = ge
	bJ = ge
	gg = cK
	cy = cx
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kx != bI {
		goto br
	}
	lp = *(*int32)(unsafe.Add(a, _consts[18]))
	if lp != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn4692(m, c+8)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ne)
	J = c
	h9 = gg
	iU = cy
	goto ap
aD:
	kk = *(*int32)(unsafe.Add(a, _consts[20]))
	dn = dk
	do = dk << 2
	aB = kk
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	if dn == aB {
		goto bl
	}
	fU = do + fT
	dp = *(*int32)(unsafe.Add(a, uint32(fU)))
	if dp&3 != 0 {
		dq = aB
		goto J
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if -1073741825 < fV {
		dq = aB
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fV&1073741823 | 1073741824
	kl = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	Fn4689(m, kl, d+8)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, _consts[20]))
	dq = kn
J:
	dn = dn + 1
	do = do + 4
	aB = dq
	goto bt
bn:
	fY = aC + fT
	ds = *(*int32)(unsafe.Add(a, uint32(fY)))
	if ds&3 != 0 {
		dt = bD
		du = bE
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if 1073741823 < uint32(fZ) {
		dt = bD
		du = bE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = fZ & 1023
	f0 = 2
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(fY))) = bD<<(uint(f0)%32) | f1
	f2 = bE - f1
	*(*int32)(unsafe.Add(a, _consts[18])) = f2
	f3 = aC >> (uint(f0) % 32)
	*(*int32)(unsafe.Add(a, _consts[22])) = f3
	dt = f3
	du = f2
K:
	aC = aC + 4
	bD = dt
	bE = du
	goto bm
bo:
	if dv != 0 {
		goto bu
	}
	gd = 1
bv:
	*(*int32)(unsafe.Add(a, _consts[20])) = gd
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto bp
bu:
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	f5 = 2
	f6 = 4
	aD = bF + f6
	bG = bF + f4<<(uint(f5)%32) - f6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(bG) {
		goto bw
	}
bx:
	kv = *(*int32)(unsafe.Add(a, _consts[18]))
	gd = kv + 1
	goto bv
bw:
	dw = aD - 4
	f7 = aD + (-4 - bF)
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 4
	f9 = f7 + f8
	aE = dw + f8
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if kt&3 != 1 {
		dw = aE
		f7 = f9
		goto by
	}
	dx = bG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = dx - 4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy&3 == 1 {
		dx = bH
		goto bz
	}
	ga = bH + 4
	if uint32(ga) <= uint32(aE) {
		aD = aE
		bG = ga
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	gb = dy & -4
	ku = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	dz = f9 >> 2
	if 524288 <= uint32(dz) {
		goto bA
	}
	gc = dz
bB:
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = ku&-1073740801 + gc<<10
	if uint32(bF+dv<<(uint(f5)%32)) < uint32(bH) {
		aD = dw + 8
		bG = bH
		goto L
	}
	goto bx
bA:
	gc = dz&524287 | 524288
	goto bB
br:
	kz = *(*int32)(unsafe.Add(a, _consts[21]))
	gh = 2
	gi = kz + bI<<(uint(gh)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bK | gh
	gj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if gj&-1073741824 == 1073741824 {
		goto bC
	}
	gH = aF
	gI = bJ
bD:
	bI = bI + 1
	aF = gH
	bJ = gI
	goto bq
bC:
	gk = gj & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gk
	gl = 0
	x = gk
	g = bK
	y = gl
	z = c + 8
	bL = gl
	A = bJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = x & 15
	switch dA - 7 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	lf = base.B2i32(dA != 10)
	if dA != 10 {
		goto p
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if lg&2 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lh + 1
	gy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if gy&-1073741824 != 1073741824 {
		goto p
	}
	gz = gy & 1073741823
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = gz
	x = gz
	g = aV
	goto M
bG:
	gH = Y + aF
	gI = Z
	goto bD
N:
	goto bG
q:
	lo = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	x = lo
	g = b9
	y = d1
	z = d2
	bL = d3
	A = d4
	goto M
e:
	if X == 0 {
		goto bH
	}
	gC = X - 1
	gD = gC
	gE = G
	gF = G + gC<<2 + 8
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if gG == 0 {
		goto N
	}
	b9 = gG
	d1 = gD
	d2 = gE
	d3 = Y
	d4 = Z
	goto q
r:
	aW = dW
	b3 = dX
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		X = bZ
		G = b0
		Y = b1
		Z = b2
		goto e
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aW+9))))
	if li&2 != 0 {
		goto bK
	}
bL:
	aW = aW + 16
	b3 = b3 - 1
	goto bJ
s:
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if k4&4 != 0 {
		dW = gu
		dX = gv
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto r
	}
	W = gu
	bU = gv
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU == 0 {
		X = aN
		G = aO
		Y = aP
		Z = aQ
		goto e
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if k5 == 12 {
		goto bN
	}
	dS = W
bO:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+9)))
	if k7&2 == 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dS)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k8 + 1
	gw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if gw&-1073741824 != 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gw & 1073741823
	aS = W
	bV = bU
	bW = aN
	bX = aO
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS + 24
	bY = bV - 1
	if bY == 0 {
		b9 = aR
		d1 = bW
		d2 = bX
		d3 = aP
		d4 = aQ
		goto q
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+32))))
	if k9 == 12 {
		goto bP
	}
	dT = aT
bQ:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+9)))
	if lb&2 == 0 {
		aS = aT
		bV = bY
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(dT)))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lc + 1
	gx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gx&-1073741824 != 1073741824 {
		aS = aT
		bV = bY
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gx & 1073741823
	if bW == 1022 {
		goto bR
	}
	dU = bW
	dV = bX
bS:
	*(*int32)(unsafe.Add(a, uint32(dV+dU<<2)+8)) = aU
	aS = aT
	bV = bY
	bW = dU + 1
	bX = dV
	goto t
bE:
	gt = bL + 1
	if 1023 < uint32(x) {
		aM = g
		aN = y
		aO = z
		aP = gt
		aQ = A
		goto s
	}
	m.StepsLeft = b - 1
	Fn4690(m, g)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	aM = g
	aN = y
	aO = z
	aP = gt
	aQ = A
	goto s
bF:
	aG = bL + 1
	if x&512 != 0 {
		X = y
		G = z
		Y = aG
		Z = A
		goto e
	}
	if uint32(x) <= 1023 {
		goto bT
	}
	bM = x
bU:
	if bM&256 != 0 {
		dB = bM
		T = A
		goto P
	}
	kC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	if kD == 2727 {
		goto bV
	}
bW:
	kG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = kG
	T = 1
P:
	if dB&128 == 0 {
		aI = y
		aJ = z
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4657(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	dC = kJ
	dD = kI
	B = y
	C = z
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 0 {
		aI = B
		aJ = C
		goto Q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(dD)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	if kK&2 == 0 {
		bO = B
		bP = C
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if gm&65536 == 0 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = gm & -196609
	aH = *(*int32)(unsafe.Add(a, uint32(bN)))
	kL = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL + 1
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn&-1073741824 != 1073741824 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gn & 1073741823
	if B == 1022 {
		goto bY
	}
	dE = B
	dF = C
bZ:
	*(*int32)(unsafe.Add(a, uint32(dF+dE<<2)+8)) = aH
	bO = dE + 1
	bP = dF
u:
	dC = dC - 1
	dD = dD + 16
	B = bO
	C = bP
	goto bX
bT:
	m.StepsLeft = b - 1
	Fn4690(m, g)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = kB
	goto bU
bV:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+192))
	if kF == 0 {
		dB = bM
		T = A
		goto P
	}
	goto bW
Q:
	kO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(kO)+88))
	if gp == 2789 {
		goto b0
	}
	m.StepsLeft = b - 1
	F = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if F == 0 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kX + 1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dM&-1073741824 != 1073741824 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dM & 1073741823
	if dM&1073740800 == 0 {
		goto b1
	}
b2:
	bT = dK
	dN = dL
	U = aI
	V = aJ
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN == 0 {
		aM = F
		aN = U
		aO = V
		aP = aG
		aQ = T
		goto s
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+9))))
	if kZ&2 == 0 {
		dQ = U
		dR = V
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = k0 + 1
	gs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if gs&-1073741824 != 1073741824 {
		dQ = U
		dR = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gs & 1073741823
	if U == 1022 {
		goto b4
	}
	dO = U
	dP = V
b5:
	*(*int32)(unsafe.Add(a, uint32(dP+dO<<2)+8)) = aL
	dQ = dO + 1
	dR = dP
R:
	bT = bT + 16
	dN = dN - 1
	U = dQ
	V = dR
	goto b3
bY:
	m.StepsLeft = b - 1
	kM = Fn4688(m, C)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dE = 0
	dF = kM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4655(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	dG = kR
	dH = kQ
	D = aI
	E = aJ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		X = D
		G = E
		Y = aG
		Z = T
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+9)))
	if kS&2 == 0 {
		bR = D
		bS = E
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if gq&131072 == 0 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gq & -196609
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kT = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = kT + 1
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gr&-1073741824 != 1073741824 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gr & 1073741823
	if D == 1022 {
		goto b7
	}
	dI = D
	dJ = E
b8:
	*(*int32)(unsafe.Add(a, uint32(dJ+dI<<2)+8)) = aK
	bR = dI + 1
	bS = dJ
v:
	dG = dG - 1
	dH = dH + 16
	D = bR
	E = bS
	goto b6
b7:
	m.StepsLeft = b - 1
	kU = Fn4688(m, E)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dI = 0
	dJ = kU
	goto b8
b1:
	m.StepsLeft = b - 1
	Fn4690(m, F)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b2
b4:
	m.StepsLeft = b - 1
	k1 = Fn4688(m, V)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	dO = 0
	dP = k1
	goto b5
bN:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	dS = k6
	goto bO
O:
	W = W + 24
	bU = bU - 1
	goto bM
bP:
	la = *(*int32)(unsafe.Add(a, uint32(aT)))
	dT = la
	goto bQ
bR:
	m.StepsLeft = b - 1
	ld = Fn4688(m, bX)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	dU = 0
	dV = ld
	goto bS
p:
	X = y
	G = z
	Y = lf + bL
	Z = A
	goto e
b9:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = gA & 1073741823
	aY = aW
	b4 = b3
	b5 = bZ
	b6 = b0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aY + 16
	b8 = b4 - 1
	if b8 == 0 {
		b9 = aX
		d1 = b5
		d2 = b6
		d3 = b1
		d4 = b2
		goto q
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+25))))
	if lk&2 == 0 {
		aY = b7
		b4 = b8
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	ll = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ll + 1
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if gB&-1073741824 != 1073741824 {
		aY = b7
		b4 = b8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gB & 1073741823
	if b5 == 1022 {
		goto ca
	}
	dY = b5
	dZ = b6
cb:
	*(*int32)(unsafe.Add(a, uint32(dZ+dY<<2)+8)) = aZ
	aY = b7
	b4 = b8
	b5 = dY + 1
	b6 = dZ
	goto w
bK:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	lj = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj + 1
	gA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if gA&-1073741824 == 1073741824 {
		goto b9
	}
	goto bL
ca:
	m.StepsLeft = b - 1
	lm = Fn4688(m, b6)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	dY = 0
	dZ = lm
	goto cb
bH:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d0 == 0 {
		goto N
	}
	gD = 1021
	gE = d0
	gF = d0 + 4092
	goto bI
S:
	m.StepsLeft = b - 1
	Fn4692(m, f+8)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = iM
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iM
	ng = m.G0
	co = ng - 16
	m.G0 = co
	nh = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hI = Fn24361(m, nh, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if hI != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = 0
	iN = *(*int64)(unsafe.Add(a, uint32(co)+8))
	iO = 1000000000
	iP = base.I64_div_u_s(iN, iO)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iP
	oh = iN - iP*iO
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = uint32(oh)
cd:
	m.G0 = co + 16
	oi = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	oj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	eN = 4
	eO = a0 - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if eO == 0 {
		goto cf
	}
	hK = hJ + eN
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hL&3 != 2 {
		goto x
	}
	e = hL & -4
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch hM&15 - 7 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
x:
	eN = eN + 4
	eO = eO - 1
	goto ce
bs:
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	if bJ == 0 {
		f = c
		hG = ky
		hH = gf
		eM = aF
		iL = cy
		goto S
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = gJ + 4
	d5 = 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == a0 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eL&3 != 2 {
		goto T
	}
	a9 = eL & -4
	hE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if hE&271 != 8 {
		goto T
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	if m9 == 2727 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(ca))) = eL | 3
	nc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hF = nc | -1073741824
cm:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = hF
T:
	ca = ca + 4
	d5 = d5 + 1
	goto ci
cj:
	gK = gJ
	cb = aF
	d6 = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != d6 {
		goto co
	}
	iz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iz
	mt = m.G0
	ck = mt - 16
	m.G0 = ck
	mu = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hn = Fn24361(m, mu, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hn != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iA = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	iB = 1000000000
	iC = base.I64_div_u_s(iA, iB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iC
	n9 = iA - iC*iB
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(n9)
cq:
	m.G0 = ck + 16
	oa = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	ob = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	mv = *(*int32)(unsafe.Add(a, _consts[31]))
	if mv == 0 {
		goto cr
	}
	mC = m.G0
	t = mC - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	mD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[33])) = mD
	a8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn4693(m, t+12)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a8 == 0 {
		goto cs
	}
	mJ = m.G0
	u = mJ - 32
	m.G0 = u
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+184))
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mK)+32)) = hs
	ht = *(*int32)(unsafe.Add(a, _consts[31]))
	if ht != 0 {
		goto ct
	}
cu:
	mL = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a8)+104)) = mL
	*(*int32)(unsafe.Add(a, _consts[31])) = a8
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cz
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	m.StepsLeft = b - 1
	Fn288(m, u)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gK = gL
	cb = hD
	d6 = d6 + 1
	goto cn
co:
	gL = gK + 4
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = 3
	if gM&gN != gN {
		hD = cb
		goto U
	}
	d7 = 0
	d8 = d7
	h = gM & -4
	k = d7
	l = c + 8
	aa = d7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8&1 != 0 {
		goto cv
	}
cw:
	ab = aa + 1
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch ee&15 - 7 {
	case 0:
		a3 = h
		a4 = k
		a5 = l
		goto y
	case 1:
		goto cx
	default:
		H = k
		s = l
		I = ab
	}
f:
	if H == 0 {
		goto cy
	}
	hi = H - 1
	hj = hi
	hk = s
	hl = s + hi<<2 + 8
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if hm != 0 {
		d8 = 1
		h = hm
		k = hj
		l = hk
		aa = I
		goto V
	}
cA:
	hD = cb - I
	goto U
z:
	d8 = 1
	h = eF
	k = eG
	l = eH
	aa = eI
	goto V
W:
	a7 = hg
	cg = hh
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		H = ex
		s = ey
		I = ab
		goto f
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a7+9))))
	if mn&2 == 0 {
		goto cC
	}
	mo = *(*int32)(unsafe.Add(a, uint32(a7)))
	ch = a7
	ez = cg
	ci = ex
	cj = ey
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = ez - 1
	if eA == 0 {
		eF = mo
		eG = ci
		eH = cj
		eI = ab
		goto z
	}
	eB = ch + 16
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ch+25))))
	if mp&2 == 0 {
		ch = eB
		ez = eA
		goto X
	}
	mq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ci == 1022 {
		goto cD
	}
	eC = ci
	eD = cj
cE:
	*(*int32)(unsafe.Add(a, uint32(eD+eC<<2)+8)) = mq
	ch = eB
	ez = eA
	ci = eC + 1
	cj = eD
	goto X
y:
	ha = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if mc&4 != 0 {
		hg = ha
		hh = hb
		ex = a4
		ey = a5
		goto W
	}
	ae = ha
	cd = hb
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		H = a4
		s = a5
		I = ab
		goto f
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if md == 12 {
		goto cG
	}
	es = ae
cH:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(es)+9)))
	if mf&2 != 0 {
		goto cI
	}
	ae = ae + 24
	cd = cd - 1
	goto cF
cx:
	if ee&512 != 0 {
		H = k
		s = l
		I = ab
		goto f
	}
	if ee&128 == 0 {
		ej = k
		ek = l
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4657(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	ef = lK
	eg = lJ
	a1 = k
	a2 = l
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ef == 0 {
		ej = a1
		ek = a2
		goto Y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(eg)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+9)))
	if lL&2 != 0 {
		goto cK
	}
	gW = a1
	gX = a2
cL:
	ef = ef - 1
	eg = eg + 16
	a1 = gW
	a2 = gX
	goto cJ
cM:
	if d9&15 != 10 {
		H = k
		s = l
		I = aa
		goto f
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if lG&2 == 0 {
		H = k
		s = l
		I = aa
		goto f
	}
	lH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = lH
	eG = k
	eH = l
	eI = aa
	goto z
cv:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(1073741823 < uint32(d9))|base.B2i32(d9&1073740800 == 0) != 0 {
		goto cM
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gO & 1023
	gP = int32(uint32(gO)>>10) & 1048575
	lq = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(lq) {
		goto cN
	}
	lz = 57622968
	lA = *(*int32)(unsafe.Add(a, _consts[21]))
	ed = 2
	gT = lA + gP<<(uint(ed)%32)
	lB = 57622976
	lC = *(*int32)(unsafe.Add(a, _consts[22]))
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lC<<(uint(ed)%32) | gU
	lD = 57622992
	lE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = lE - gU
	lF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (gT - lF) >> (uint(ed) % 32)
cO:
	goto cw
cN:
	lr = *(*int32)(unsafe.Add(a, _consts[21]))
	ea = lr + gP<<2
	ls = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ls&-4 != h {
		goto cP
	}
	ec = ea
cQ:
	lu = 57622976
	lv = *(*int32)(unsafe.Add(a, _consts[22]))
	gR = 2
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = lv<<(uint(gR)%32) | gS
	lw = 57622992
	lx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = lx - gS
	ly = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (ec - ly) >> (uint(gR) % 32)
	goto cO
cP:
	eb = ea
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = eb + 2097152
	lt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[25])))
	if h != lt&-4 {
		eb = gQ
		goto cR
	}
	ec = gQ
	goto cQ
Y:
	lP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+88))
	m.StepsLeft = b - 1
	r = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if r == 0 {
		hg = gY
		hh = gZ
		ex = ej
		ey = ek
		goto W
	}
	cc = gY
	el = gZ
	ac = ej
	ad = ek
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el != 0 {
		goto cT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(1073741823 < uint32(g2))|base.B2i32(g2&1073740800 == 0) != 0 {
		a3 = r
		a4 = ac
		a5 = ad
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g3 & 1023
	g4 = int32(uint32(g3)>>10) & 1048575
	lW = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(lW) {
		goto cU
	}
	l5 = 57622968
	l6 = *(*int32)(unsafe.Add(a, _consts[21]))
	er = 2
	g8 = l6 + g4<<(uint(er)%32)
	l7 = 57622976
	l8 = *(*int32)(unsafe.Add(a, _consts[22]))
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = l8<<(uint(er)%32) | g9
	l9 = 57622992
	ma = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ma - g9
	mb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (g8 - mb) >> (uint(er) % 32)
cV:
	a3 = r
	a4 = ac
	a5 = ad
	goto y
cK:
	lM = *(*int32)(unsafe.Add(a, uint32(gV)))
	if a1 == 1022 {
		goto cW
	}
	eh = a1
	ei = a2
cX:
	*(*int32)(unsafe.Add(a, uint32(ei+eh<<2)+8)) = lM
	gW = eh + 1
	gX = ei
	goto cL
cW:
	m.StepsLeft = b - 1
	lN = Fn4688(m, a2)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eh = 0
	ei = lN
	goto cX
cT:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cc+9))))
	if lS&2 != 0 {
		goto cY
	}
	g0 = ac
	g1 = ad
cZ:
	cc = cc + 16
	el = el - 1
	ac = g0
	ad = g1
	goto cS
cY:
	lT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ac == 1022 {
		goto c0
	}
	em = ac
	en = ad
c1:
	*(*int32)(unsafe.Add(a, uint32(en+em<<2)+8)) = lT
	g0 = em + 1
	g1 = en
	goto cZ
c0:
	m.StepsLeft = b - 1
	lU = Fn4688(m, ad)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	em = 0
	en = lU
	goto c1
cU:
	lX = *(*int32)(unsafe.Add(a, _consts[21]))
	eo = lX + g4<<2
	lY = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lY&-4 != r {
		goto c2
	}
	eq = eo
c3:
	l0 = 57622976
	l1 = *(*int32)(unsafe.Add(a, _consts[22]))
	g6 = 2
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = l1<<(uint(g6)%32) | g7
	l2 = 57622992
	l3 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = l3 - g7
	l4 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (eq - l4) >> (uint(g6) % 32)
	goto cV
c2:
	ep = eo
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = ep + 2097152
	lZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	if r != lZ&-4 {
		ep = g5
		goto c4
	}
	eq = g5
	goto c3
cG:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = me
	goto cH
cI:
	mg = *(*int32)(unsafe.Add(a, uint32(es)))
	hc = ae
	hd = cd
	ce = a4
	cf = a5
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = hc + 24
	he = hd
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = he - 1
	if et == 0 {
		eF = mg
		eG = ce
		eH = cf
		eI = ab
		goto z
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	if mh == 12 {
		goto c7
	}
	eu = a6
c8:
	hf = a6 + 24
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+9)))
	if mj&2 == 0 {
		a6 = hf
		he = et
		goto c6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ce == 1022 {
		goto c9
	}
	ev = ce
	ew = cf
da:
	*(*int32)(unsafe.Add(a, uint32(ew+ev<<2)+8)) = mk
	hc = hf - 24
	hd = et
	ce = ev + 1
	cf = ew
	goto c5
c7:
	mi = *(*int32)(unsafe.Add(a, uint32(a6)))
	eu = mi
	goto c8
c9:
	m.StepsLeft = b - 1
	ml = Fn4688(m, cf)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	ev = 0
	ew = ml
	goto da
cC:
	a7 = a7 + 16
	cg = cg - 1
	goto cB
cD:
	m.StepsLeft = b - 1
	mr = Fn4688(m, cj)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	eC = 0
	eD = mr
	goto cE
cy:
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if eE == 0 {
		goto cA
	}
	hj = 1021
	hk = eE
	hl = eE + 4092
	goto cz
cp:
	*(*int32)(unsafe.Add(a, _consts[23])) = hn
	goto cq
Z:
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iD
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iD
	m1 = m.G0
	cm = m1 - 16
	m.G0 = cm
	m2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hA = Fn24361(m, m2, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	iF = 1000000000
	iG = base.I64_div_u_s(iE, iF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iG
	oc = iE - iG*iF
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(oc)
dc:
	m.G0 = cm + 16
	m3 = 57623024
	od = *(*int64)(unsafe.Add(a, _consts[36]))
	oe = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	of = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[36])) = od + (oe - oa + (of-ob)*1000000000)
	hB = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if m4 != hB {
		f = c
		hG = hB
		hH = gf
		eM = cb
		iL = cy
		goto S
	}
	m.StepsLeft = b - 1
	Fn4691(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iH
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iH
	m6 = m.G0
	cn = m6 - 16
	m.G0 = cn
	m7 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hC = Fn24361(m, m7, 1, cn+8)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	iJ = 1000000000
	iK = base.I64_div_u_s(iI, iJ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iK
	og = iI - iK*iJ
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(og)
de:
	m.G0 = cn + 16
	cw = c
	iZ = cy
	goto A
cr:
	eJ = a0 - 1
	eK = 4
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ == 0 {
		goto Z
	}
	mw = *(*int32)(unsafe.Add(a, _consts[21]))
	ho = mw + eK
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = 3
	if hp&hq != hq {
		goto aa
	}
	o = hp & -4
	*(*int32)(unsafe.Add(a, uint32(ho))) = o
	hr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hr&256 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hr | 256
	mx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mx + 1
	my = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	m.StepsLeft = b - 1
	m.T0[mz].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mB - 1
aa:
	eJ = eJ - 1
	eK = eK + 4
	goto df
dg:
	af = mH
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4693(m, t+12)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if mP != 1 {
		goto di
	}
	mQ = 57623040
	mR = *(*int32)(unsafe.Add(a, _consts[32]))
	hu = 1
	*(*int32)(unsafe.Add(a, _consts[32])) = mR + hu
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = hv
	mS = *(*int32)(unsafe.Add(a, uint32(af)))
	hw = mS - hu
	*(*int32)(unsafe.Add(a, uint32(af))) = hw
	if hw == hv {
		goto dj
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if mU&-1008 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4683(m, af)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
ab:
	m.StepsLeft = b - 1
	Fn4693(m, t+12)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mX = Fn4694(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	af = mX
	goto dh
cs:
	m.StepsLeft = b - 1
	mH = Fn4694(m)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto dg
ct:
	*(*int32)(unsafe.Add(a, uint32(ht)+180)) = hs
	goto cu
di:
	*(*int32)(unsafe.Add(a, _consts[8])) = mE
	hx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, _consts[7])) = hx
	if base.B2i32(hx == 0)|mG != 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if cl == 0 {
		goto g
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if hy == 0 {
		goto g
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if mZ == 1 {
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cl)))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+24)))
	if m0 == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = hz
	*(*int32)(unsafe.Add(a, uint32(cl))) = 57624192
g:
	m.G0 = t + 16
	goto Z
dj:
	m.StepsLeft = b - 1
	Fn4422(m, af)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ab
db:
	*(*int32)(unsafe.Add(a, _consts[23])) = hA
	goto dc
dd:
	*(*int32)(unsafe.Add(a, _consts[23])) = hC
	goto de
dk:
	hF = hE | 256
	goto cm
ck:
	na = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+192))
	if nb == 0 {
		goto dk
	}
	goto cl
cc:
	*(*int32)(unsafe.Add(a, _consts[23])) = hI
	goto cd
cf:
	hQ = 4
	hR = hJ + hQ
	cp = hR
	eP = hR
	eQ = a0<<2 - hQ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eQ != 0 {
		goto dm
	}
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iQ
	nE = m.G0
	cq = nE - 16
	m.G0 = cq
	nF = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hV = Fn24361(m, nF, 1, cq+8)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = 0
	iR = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	iS = 1000000000
	iT = base.I64_div_u_s(iR, iS)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iT
	ok = iR - iT*iS
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = uint32(ok)
do:
	m.G0 = cq + 16
	nG = 57623000
	nH = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = nH + eM
	nI = 57623032
	ol = *(*int64)(unsafe.Add(a, _consts[40]))
	om = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	on = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[40])) = ol + (om - oi + (on-oj)*1000000000)
	nJ = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(nJ)
	eS = f
	hW = hG
	hX = hH
	eT = eM + gg
	e3 = iL
	goto am
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hM&-32 | 17
	m.StepsLeft = b - 1
	Fn4616(m, e)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto x
ch:
	ni = *(*int32)(unsafe.Add(a, _consts[41]))
	nj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hN = 2
	*(*int32)(unsafe.Add(a, uint32(ni+nj<<(uint(hN)%32)))) = e | 1
	nk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nk&-32 | 17
	nl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = e - nm | hN
	hO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hO&512 == 0 {
		goto dp
	}
dq:
	ns = *(*int32)(unsafe.Add(a, _consts[41]))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	nu = 57624136
	nv = *(*int32)(unsafe.Add(a, _consts[42]))
	hP = 1
	*(*int32)(unsafe.Add(a, uint32(ns+nt<<2))) = nv<<(uint(hP)%32) | hP
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[42])) = nw
	goto x
dp:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hO | 512
	nn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nn + 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+20))
	np = *(*int32)(unsafe.Add(a, uint32(no)+4))
	m.StepsLeft = b - 1
	m.T0[np].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nr - 1
	goto dq
dm:
	hS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if hS&3 == 2 {
		goto dr
	}
ds:
	eR = 4
	cp = cp + eR
	eP = eP + eR
	eQ = eQ - eR
	goto dl
dr:
	ny = 57622976
	nz = *(*int32)(unsafe.Add(a, _consts[22]))
	hT = 2
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nz<<(uint(hT)%32) | hU
	nA = 57622992
	nB = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = nB - hU
	nC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (eP - nC) >> (uint(hT) % 32)
	m.StepsLeft = b - 1
	Fn4984(m, hS&-4)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto ds
dn:
	*(*int32)(unsafe.Add(a, _consts[23])) = hV
	goto do
an:
	if eU != 0 {
		goto dt
	}
	h8 = 1
du:
	*(*int32)(unsafe.Add(a, _consts[20])) = h8
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto ao
dt:
	cr = *(*int32)(unsafe.Add(a, _consts[21]))
	h0 = 2
	h1 = 4
	ba = cr + h1
	cs = cr + hZ<<(uint(h0)%32) - h1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba) < uint32(cs) {
		goto dv
	}
dw:
	nM = *(*int32)(unsafe.Add(a, _consts[18]))
	h8 = nM + 1
	goto du
dv:
	eV = ba - 4
	h2 = ba + (-4 - cr)
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = 4
	h4 = h2 + h3
	bb = eV + h3
	nK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if nK&3 != 1 {
		eV = bb
		h2 = h4
		goto dx
	}
	eW = cs
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX&3 == 1 {
		eW = ct
		goto dy
	}
	h5 = ct + 4
	if uint32(h5) <= uint32(bb) {
		ba = bb
		cs = h5
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	h6 = eX & -4
	nL = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	eY = h4 >> 2
	if 524288 <= uint32(eY) {
		goto dz
	}
	h7 = eY
dA:
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = nL&-1073740801 + h7<<10
	if uint32(cr+eU<<(uint(h0)%32)) < uint32(ct) {
		ba = eV + 8
		cs = ct
		goto ac
	}
	goto dw
dz:
	h7 = eY&524287 | 524288
	goto dA
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		goto h
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nP == 1 {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+24)))
	if nQ == 149 {
		goto dB
	}
	id = ib
dC:
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	ie = base.I32_div_s(id-nR, int32(28))
	ig = 0
	eZ = ig
	e0 = ig
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	if uint32(nS) <= uint32(eZ) {
		goto h
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+96))
	e1 = nT + e0
	nU = *(*int32)(unsafe.Add(a, uint32(e1+4)))
	if uint32(ie) < uint32(nU) {
		goto h
	}
	nV = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	if uint32(nV) <= uint32(ie) {
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ih&6 != 0 {
		goto i
	}
	ii = bc + ih&-8
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+9)))
	if nW&2 == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ij == 26 {
		goto dE
	}
	il = cu
	im = ij
dF:
	if im&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4683(m, il)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
i:
	eZ = eZ + 1
	e0 = e0 + 12
	goto dD
h:
	ia = bc + 32
	goto aq
dB:
	ic = *(*int32)(unsafe.Add(a, _consts[8]))
	if ic == 0 {
		goto h
	}
	id = ic
	goto dC
dE:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+17)))
	if nX&2 == 0 {
		goto i
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = ik
	im = nY
	goto dF
as:
	*(*int32)(unsafe.Add(a, _consts[23])) = io
	goto at
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cj, s, ck, aW, aX, aY, d, aw, cl, B, cm, C, cn, D, co int32
	var E, cp, F, cq, G, cr, H, cs, I, ct, J, cu, aZ, a0, e, a1 int32
	var cv, K, cw, a2, cx, aa, ab, ac, ax, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a3, a4, cM, cN, cO, cP, cQ, cR, cS int32
	var ad, a5, f, g, l, cT, c, ay, az, j, a6, cU, p, cV, cW, ae int32
	var a7, L, a8, t, u, a9, ba, cX, aA, bb, aB, bc, bd, cY, cZ, c0 int32
	var af, c1, aC, ag, aD, c2, c3, h, i, c4, be, aE, bf, c5, c6, c7 int32
	var c8, bg, bh, bi, aF, c9, da, db, dc, bj, dd, de, df, dg, bk, dh int32
	var di, dj, dk, bl, dl, dm, dn, do, bm, dp, dq, dr, ds, bn, dt, du int32
	var dv, dw, dx, bo, dy, N, ah, q, O, ai, dz, bp, n, bq, P, aj int32
	var dA, br, aG, aH, bs, bt, ak, dB, aI, v, al, dC, bu, w, Q, x int32
	var bv, bw, dD, dE, bx, by, bz, bA, bB, bC, aJ, dF, am, bD, dG, R int32
	var bE, aK, S, dH, dI, bF, dJ, dK, bG, dL, dM, bH, dN, dO, aL, bI int32
	var an, bJ, dP, dQ, bK, bL, aM, bM, dR, dS, bN, dT, dU, dV, dW, dX int32
	var bO, dY, T, ao, r, U, ap, dZ, bP, o, bQ, V, aq, d0, bR, aN int32
	var aO, bS, bT, ar, d1, aP, y, as, d2, bU, z, W, A, bV, bW, d3 int32
	var d4, bX, bY, bZ, b0, b1, b2, aQ, d5, at, b3, d6, X, b4, aR, Y int32
	var d7, d8, b5, d9, ea, b6, eb, ec, b7, ed, ee, aS, b8, au, b9, ef int32
	var eg, ca, cb, aT, cc, eh, ei, aU, cd, ce, cf, cg, ch, ej, ek, Z int32
	var aV, ci, el, em, en, eo, k int32
	av = 0
	cj = m.G0
	s = cj - 32
	m.G0 = s
	if l6 == av {
		k = av
		goto c
	}
	if l7 == 1 {
		goto F
	}
G:
	aW = 57625440
	if 23 < uint32(l5) {
		d = aW
		aw = 0
		goto q
	}
	aX = 0
	if int32(1)<<(uint(l5)%32)&8388922 == aX {
		d = aW
		aw = aX
		goto q
	}
	if l3 != 0 {
		goto H
	}
	aY = 57625440
I:
	d = aY
	aw = l3
q:
	if l4 == 0 {
		goto J
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cl == 1 {
		e = l4
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if B == 0 {
		e = l4
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cm == 1 {
		goto K
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == 0 {
		e = B
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cn == 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		e = C
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if co == 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == 0 {
		e = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cp == 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F == 0 {
		e = E
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cq == 1 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == 0 {
		e = F
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cr == 1 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		e = G
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cs == 1 {
		goto Q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		e = H
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ct == 1 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J == 0 {
		e = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cu == 1 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aZ != 0 {
		goto T
	}
	a0 = J
U:
	e = a0
b:
	if l8 != 0 {
		K = l8
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a1 == 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	K = cv
r:
	if l9 != 0 {
		aa = e
		ab = K
		ac = l9
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	cx = Fn5500(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = e
	ab = K
	ac = cx
i:
	ax = -1
	m.StepsLeft = b - 1
	cy = Fn5538(m, d, aw, aa, l5, l6, l7, ab, ac, l10, l11, l12, l13, l14, l15, l16)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		k = ax
		goto c
	}
	if d != 57625440 {
		goto Y
	}
Z:
	if l0 != 0 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, _consts[43]))
	if cP != 0 {
		goto ab
	}
	ad = 0
	if l1 == ad {
		k = ad
		goto c
	}
	a5 = 0
	if base.B2i32(base.B2i32(l1 == 2866)|base.B2i32(l1 == 2867)|(base.B2i32(l1 == 2859)|base.B2i32(l1 == 2908)) == a5)&base.B2i32(l1 != 2858) == a5 {
		goto ac
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 8527702, s)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	k = ad
c:
	m.G0 = s + 32
	m.StepsLeft = b
	return k
F:
	ck = *(*int32)(unsafe.Add(a, _consts[44]))
	if ck == 0 {
		k = av
		goto c
	}
	goto G
H:
	aY = l3 + 384
	goto I
J:
	aa = 0
	ab = l8
	ac = l9
	goto i
K:
	e = B
	goto b
L:
	e = C
	goto b
M:
	e = D
	goto b
N:
	e = E
	goto b
O:
	e = F
	goto b
P:
	e = G
	goto b
Q:
	e = H
	goto b
R:
	e = I
	goto b
S:
	e = J
	goto b
T:
	a0 = aZ
	goto U
V:
	K = 0
	goto r
W:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if uint32((a2-1)&65535) < 65534 {
		aa = e
		ab = K
		ac = a2
		goto i
	}
	goto X
a:
	m.StepsLeft = b
	return 0
Y:
	if d == 0 {
		k = ax
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a3
	if a3 != 0 {
		goto ad
	}
	a4 = 0
ae:
	m.StepsLeft = b - 1
	cM = Fn5539(m, 57625440, cL, cK, cJ, cI, cH, cG, cF, cE, cD, cC, cB, cA, a4, s+16)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 0 {
		k = ax
		goto c
	}
	goto Z
ad:
	a4 = 8527702
	goto ae
aa:
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	k = 0
	goto c
ab:
	cQ = *(*int32)(unsafe.Add(a, _consts[45]))
	cR = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32, int32))(m, cQ, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	k = 0
	goto c
ac:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	l = 0
	cT = m.G0
	c = cT - 496
	m.G0 = c
	if base.B2i32(d == l)|base.B2i32(f == l) != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 23 < uint32(j) {
		p = 0
		goto s
	}
	a6 = 0
	if int32(1)<<(uint(j)%32)&8388922 == a6 {
		p = a6
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	p = cU
s:
	if az == 0 {
		ae = l
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if base.B2i32(j == 17)|base.B2i32(cV != 1) != 0 {
		ae = l
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ae = cW
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if u == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a9 == 0 {
		goto af
	}
	aB = u
	bc = l
	bd = a9
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bd
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9033954, c+304)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	h = aB
	i = bc
e:
	if ae != 0 {
		goto ah
	}
ai:
	be = 1
	aE = j - be
	bf = 0
	if base.B2i32(29 < uint32(aE))|base.B2i32(int32(base.Ui32(int32(1048558845))>>(uint(aE)%32))&be == bf) == bf {
		goto aj
	}
ak:
	if uint32(a7) <= 3 {
		goto al
	}
am:
	if t != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8786571
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+192)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
v:
	if p == 0 {
		goto f
	}
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj != 0 {
		goto ao
	}
	if ay != 81 {
		goto g
	}
ap:
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(df) <= uint32(de) {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8926179, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dh) <= uint32(bk) {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = di
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8826410, c+176)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = dk + 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dl) <= uint32(bl) {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dm
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8826410, c+160)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = do + 2
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dp) <= uint32(bm) {
		goto h
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dq
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8826410, c+144)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = ds + 3
	dt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dt) <= uint32(bn) {
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = du
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8826410, c+128)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9076877, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
g:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dx == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bo = c + 488
	dy = m.G0
	N = dy - 16
	m.G0 = N
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) <= uint32(O) {
		n = q
		goto w
	}
	ai = q
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch dz - 10 {
	case 0, 3:
		goto ar
	default:
		n = ai
	}
w:
	bq = 0
	if base.B2i32(ah <= bq)|base.B2i32(uint32(n) <= uint32(O)) == bq {
		goto as
	}
	aI = n
	v = n
x:
	if uint32(q) <= uint32(v) {
		w = v
		goto k
	}
	al = v
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if -65 < dC {
		w = al
		goto k
	}
	bu = al + 1
	if bu != q {
		al = bu
		goto at
	}
	w = v + (q - aI)
k:
	Q = w
	x = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(1)<<(uint(bv)%32)&9217 != 0 {
		goto av
	}
	bw = 0
aw:
	if bw != 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dD - Q
	m.StepsLeft = b - 1
	dE = Fn5093(m, Q, N+12)
	a = m.M
	b = m.StepsLeft
	if dE < 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	by = bx + x
	if ah < by {
		goto l
	}
	Q = Q + bx
	x = by
	goto au
d:
	m.G0 = c + 496
	k = ad
	goto c
y:
	if base.B2i32(L == 0)|base.B2i32(j != 1) != 0 {
		h = ag
		i = aD
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c2
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9033994, c+288)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	h = ag
	i = aD
	goto e
u:
	if a8 != 0 {
		goto ax
	}
	af = 0
	if L == af {
		aC = af
		goto m
	}
	if j&-4 == 16 {
		goto z
	}
	switch j - 1 {
	case 0, 3:
		goto z
	default:
		h = af
		i = l
		goto e
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ba < 2 {
		ag = u
		aD = l
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(cX+ba<<2-8)))
	bb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bb == 0 {
		ag = aA
		aD = u
		goto y
	}
	aB = aA
	bc = u
	bd = bb
	goto ag
m:
	h = aC
	i = l
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = a8
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9033954, c+272)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aC = 0
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = L
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9033994, c+256)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aC = af
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ae
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9032953, c+240)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ai
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[48])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c5, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ak
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c7, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto am
an:
	if t == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	bg = Fn24553(m, t)
	a = m.M
	b = m.StepsLeft
	bh = 0
	if bh < bg {
		goto az
	}
	bi = bh
aA:
	aF = bi
aB:
	if aF <= 0 {
		goto A
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+t-1))))
	if c9 == 10 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+224)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8527702, c+208)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto v
ay:
	aF = 0
	goto aB
az:
	bi = bg
	goto aA
f:
	if j != 12 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 99 < cd {
		goto d
	}
	if aU == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ce = Fn24553(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = 0
	if cf < ce {
		goto aD
	}
	cg = cf
aE:
	ch = cg
aF:
	if ch <= cd {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ej
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+16)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Z <= 0 {
		goto aG
	}
	if Z == 0 {
		aV = Z
		goto B
	}
	base.MemoryFill(m, c+320, int32(32), Z)
	aV = Z
B:
	ci = c + 320
	el = 94
	*(*uint16)(unsafe.Add(a, uint32(aV+ci))) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto d
j:
	if i == 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN != 0 {
		goto aH
	}
	if L == 0 {
		goto n
	}
	if j&-4 == 16 {
		goto C
	}
	switch j - 1 {
	case 0, 3:
		goto C
	default:
	}
n:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dX == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bO = c + 488
	dY = m.G0
	T = dY - 16
	m.G0 = T
	ao = *(*int32)(unsafe.Add(a, uint32(bO)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(r) <= uint32(U) {
		o = r
		goto D
	}
	ap = r
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch dZ - 10 {
	case 0, 3:
		goto aJ
	default:
		o = ap
	}
D:
	bQ = 0
	if base.B2i32(ao <= bQ)|base.B2i32(uint32(o) <= uint32(U)) == bQ {
		goto aK
	}
	aP = o
	y = o
E:
	if uint32(r) <= uint32(y) {
		z = y
		goto o
	}
	as = y
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if -65 < d2 {
		z = as
		goto o
	}
	bU = as + 1
	if bU != r {
		as = bU
		goto aL
	}
	z = y + (r - aP)
o:
	W = z
	A = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if int32(1)<<(uint(bV)%32)&9217 != 0 {
		goto aN
	}
	bW = 0
aO:
	if bW != 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d3 - W
	m.StepsLeft = b - 1
	d4 = Fn5093(m, W, T+12)
	a = m.M
	b = m.StepsLeft
	if d4 < 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bY = bX + A
	if ao < bY {
		goto p
	}
	W = W + bX
	A = bY
	goto aM
ao:
	if ay != 81 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if dd == 0 {
		goto ap
	}
	goto g
aP:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aJ != 0 {
		goto aQ
	}
aR:
	am = 0
	bD = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aJ+bD))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bD
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+112)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < R {
		goto aS
	}
	aM = am
aT:
	bM = c + 320
	dR = 94
	*(*uint16)(unsafe.Add(a, uint32(bM+aM))) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bM
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+96)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto j
aU:
	n = O
	goto w
ar:
	bp = ai - 1
	if uint32(O) < uint32(bp) {
		ai = bp
		goto aq
	}
	goto aU
as:
	P = n
	aj = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch dA - 10 {
	case 0, 3:
		goto aW
	default:
	}
	br = 1
	aG = P - br
	aH = aj + br
	if base.B2i32(uint32(O) < uint32(aG))&base.B2i32(aH < ah) != 0 {
		P = aG
		aj = aH
		goto aV
	}
	bt = n - aH
	ak = aG
aX:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch dB - 10 {
	case 0, 3:
		goto aY
	default:
		aI = bt
		v = ak
		goto x
	}
aW:
	bs = n - aj
	if aj == 0 {
		aI = bs
		v = P
		goto x
	}
	bt = bs
	ak = P
	goto aX
aY:
	w = ak + 1
	goto k
aZ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	*(*int32)(unsafe.Add(a, uint32(c+492))) = w
	bz = q - w
	bA = ah - 1
	if x < bA {
		goto a0
	}
	bB = bA
a1:
	if bz < x {
		goto a2
	}
	bC = bB
a3:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = bC
	m.G0 = N + 16
	goto aP
l:
	goto aZ
av:
	bw = base.B2i32(uint32(bv) <= 13)
	goto aw
a0:
	bB = x
	goto a1
a2:
	bC = bz
	goto a3
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, dF, aJ)
	goto aR
aS:
	bE = R & 3
	if 4 <= uint32(R) {
		goto a4
	}
	bI = am
a5:
	an = c + 320 + bI
	bJ = bE
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dP != 9 {
		goto a7
	}
a8:
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto a6
	}
a9:
	aM = R
	goto aT
a4:
	aK = am
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = c + 320 + aK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dH != 9 {
		goto bb
	}
bc:
	bF = S + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dJ != 9 {
		goto bd
	}
be:
	bG = S + 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dL != 9 {
		goto bf
	}
bg:
	bH = S + 3
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dN != 9 {
		goto bh
	}
bi:
	aL = aK + 4
	if R&2147483644 != aL {
		aK = aL
		goto ba
	}
	if bE == 0 {
		goto a9
	}
	bI = aL
	goto a5
bb:
	dI = 32
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dI)
	goto bc
bd:
	dK = 32
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dK)
	goto be
bf:
	dM = 32
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dM)
	goto bg
bh:
	dO = 32
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(dO)
	goto bi
a7:
	dQ = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dQ)
	goto a8
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bN
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9076375, c+80)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto n
C:
	dV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dV
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9076384, c - -64)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto n
bj:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aQ != 0 {
		goto bk
	}
bl:
	at = 0
	b3 = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aQ+b3))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+48)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < X {
		goto bm
	}
	aT = at
bn:
	cc = c + 320
	eh = 94
	*(*uint16)(unsafe.Add(a, uint32(cc+aT))) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 9048604, c+32)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto f
bo:
	o = U
	goto D
aJ:
	bP = ap - 1
	if uint32(U) < uint32(bP) {
		ap = bP
		goto aI
	}
	goto bo
aK:
	V = o
	aq = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch d0 - 10 {
	case 0, 3:
		goto bq
	default:
	}
	bR = 1
	aN = V - bR
	aO = aq + bR
	if base.B2i32(uint32(U) < uint32(aN))&base.B2i32(aO < ao) != 0 {
		V = aN
		aq = aO
		goto bp
	}
	bT = o - aO
	ar = aN
br:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch d1 - 10 {
	case 0, 3:
		goto bs
	default:
		aP = bT
		y = ar
		goto E
	}
bq:
	bS = o - aq
	if aq == 0 {
		aP = bS
		y = V
		goto E
	}
	bT = bS
	ar = V
	goto br
bs:
	z = ar + 1
	goto o
bt:
	*(*int32)(unsafe.Add(a, uint32(bO))) = A
	*(*int32)(unsafe.Add(a, uint32(c+492))) = z
	bZ = r - z
	b0 = ao - 1
	if A < b0 {
		goto bu
	}
	b1 = b0
bv:
	if bZ < A {
		goto bw
	}
	b2 = b1
bx:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = b2
	m.G0 = T + 16
	goto bj
p:
	goto bt
aN:
	bW = base.B2i32(uint32(bV) <= 13)
	goto aO
bu:
	b1 = A
	goto bv
bw:
	b2 = bZ
	goto bx
bk:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, d5, aQ)
	goto bl
bm:
	b4 = X & 3
	if 4 <= uint32(X) {
		goto by
	}
	b8 = at
bz:
	au = c + 320 + b8
	b9 = b4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ef != 9 {
		goto bB
	}
bC:
	ca = 1
	cb = b9 - ca
	if cb != 0 {
		au = au + ca
		b9 = cb
		goto bA
	}
bD:
	aT = X
	goto bn
by:
	aR = at
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = c + 320 + aR
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if d7 != 9 {
		goto bF
	}
bG:
	b5 = Y + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if d9 != 9 {
		goto bH
	}
bI:
	b6 = Y + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if eb != 9 {
		goto bJ
	}
bK:
	b7 = Y + 3
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ed != 9 {
		goto bL
	}
bM:
	aS = aR + 4
	if X&2147483644 != aS {
		aR = aS
		goto bE
	}
	if b4 == 0 {
		goto bD
	}
	b8 = aS
	goto bz
bF:
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(d8)
	goto bG
bH:
	ea = 32
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ea)
	goto bI
bJ:
	ec = 32
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ec)
	goto bK
bL:
	ee = 32
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ee)
	goto bM
bB:
	eg = 32
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eg)
	goto bC
aC:
	ch = 0
	goto aF
aD:
	cg = ce
	goto aE
aG:
	aV = 0
	goto B
}
func Fn13395(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var id, be, uW, uX, b, uY, cP, uZ, ie, u0, u1, u2, ig, u3, ih, ii int32
	var ij, u4, u5, ik, u6, u7, il, im, u8, u9, va, vb, in, e0, e1, al int32
	var vc, vd, ve, vf, vg, vh, e2, io, ip, vi, e3, e4, vj, iq, ir, dH int32
	var e5, vk, vl, vm, is, vn, e6, it, dI, vo, iu, vp, dJ, vq, iv, vr int32
	var iw, vs, vt, vu, ix, dK, vv, iy, vw, iz, vx, vy, iA, vz, iB, vA int32
	var iC, vB, aT, iD, iE, am, vC, vD, vE, vF, vG, vH, iF, vI, vJ, vK int32
	var e7, e8, vL, iG, e9, vM, vN, iH, vO, vP, iI, vQ, vR, cs, iJ, cQ int32
	var vS, cR, iK, vT, iL, vU, iM, vV, iN, vW, iO, iP, vX, iQ, iR, iS int32
	var iT, iU, vY, iV, vZ, v0, aU, iW, iX, an, v1, v2, v3, v4, v5, v6 int32
	var iY, v7, v8, iZ, i0, v9, wa, i1, wb, i2, wc, i3, wd, i4, we, i5 int32
	var wf, i6, dL, wg, wh, wi, i7, wj, wk, wl, wm, i8, wn, wo, wp, i9 int32
	var wq, wr, ws, ja, jb, wt, jc, jd, je, jf, jg, wu, jh, wv, ww, wx int32
	var fa, wy, ji, jj, wz, wA, jk, wB, wC, wD, wE, wF, jl, wG, wH, Z int32
	var bN, bO, dM, wI, wJ, fb, jm, jn, fc, jo, wK, fd, wL, fe, jp, ff int32
	var jq, wM, wN, fg, fh, jr, fi, js, wO, wP, jt, bP, ct, cu, fj, ju int32
	var bQ, jv, jw, jx, jy, jz, jA, wQ, dN, cS, Q, wR, cT, wS, cU, wT int32
	var cV, cW, wU, jB, wV, dO, wW, wX, wY, wZ, jC, w0, dP, w1, w2, w3 int32
	var w4, jD, w5, dQ, w6, w7, w8, w9, jE, xa, dR, xb, xc, xd, xe, jF int32
	var jG, jH, bR, jI, jJ, jK, jL, jM, xf, xg, xh, xi, xj, jN, q, r int32
	var s, xk, jO, xl, jP, xm, jQ, xn, jR, xo, jS, xp, jT, xq, jU, xr int32
	var jV, xs, jW, xt, jX, xu, jY, xv, jZ, xw, j0, xx, j1, xy, j2, xz int32
	var j3, xA, j4, xB, j5, xC, j6, xD, fk, dS, fl, ao, j7, fm, xE, bf int32
	var aV, xF, ap, j8, xG, xH, j9, xI, xJ, ka, xK, xL, kb, xM, xN, kc int32
	var xO, xP, kd, xQ, xR, ke, kf, xS, xT, kg, kh, fn, bg, bh, dT, xU int32
	var xV, fo, xW, ki, xX, fp, xY, xZ, fq, x0, x1, fr, x2, x3, fs, x4 int32
	var x5, ft, x6, x7, bi, kj, x8, kk, kl, km, kn, bS, x9, ko, fu, dU int32
	var ya, yb, yc, yd, fv, ye, yf, kp, yg, yh, aa, bT, bU, dV, yi, yj int32
	var fw, kq, kr, fx, ks, yk, fy, yl, fz, kt, fA, ku, ym, yn, fB, fC int32
	var kv, fD, kw, yo, yp, kx, bV, cv, cw, fE, ky, bW, kz, kA, kB, kC int32
	var kD, kE, yq, dW, cX, R, yr, cY, ys, cZ, yt, c0, c1, yu, kF, yv int32
	var dX, yw, yx, yy, yz, kG, yA, dY, yB, yC, yD, yE, kH, yF, dZ, yG int32
	var yH, yI, yJ, kI, yK, d0, yL, yM, yN, yO, kJ, kK, kL, bX, kM, kN int32
	var kO, kP, kQ, yP, yQ, yR, yS, yT, kR, t, u, v, yU, kS, yV, kT int32
	var yW, kU, yX, kV, yY, kW, yZ, kX, y0, kY, y1, kZ, y2, k0, y3, k1 int32
	var y4, k2, y5, k3, y6, k4, y7, k5, y8, k6, y9, k7, za, k8, zb, k9 int32
	var zc, la, zd, fF, d1, fG, aq, lb, fH, ze, bj, aW, zf, ar, lc, zg int32
	var zh, ld, zi, zj, le, zk, zl, lf, zm, zn, lg, zo, zp, lh, zq, zr int32
	var li, lj, zs, zt, lk, ll, fI, bk, bl, d2, zu, zv, fJ, zw, lm, zx int32
	var fK, zy, zz, fL, zA, zB, fM, zC, zD, fN, zE, zF, fO, zG, zH, bm int32
	var ln, zI, f, lo, lp, lq, zJ, zK, lr, zL, zM, ls, lt, zN, zO, zP int32
	var zQ, lu, lv, lw, as, zR, zS, zT, zU, zV, zW, lx, zX, zY, fP, ly int32
	var lz, c2, zZ, z0, z1, z2, aX, z3, z4, fQ, z5, ab, bY, d3, z6, z7 int32
	var fR, lA, lB, fS, lC, z8, fT, z9, fU, lD, fV, lE, Aa, Ab, fW, fX int32
	var lF, fY, lG, Ac, Ad, lH, bZ, cx, cy, fZ, lI, b0, lJ, lK, lL, lM int32
	var lN, lO, Ae, d4, c3, S, Af, c4, Ag, c5, Ah, c6, c7, Ai, lP, Aj int32
	var d5, Ak, Al, Am, An, lQ, Ao, d6, Ap, Aq, Ar, As, lR, At, d7, Au int32
	var Av, Aw, Ax, lS, Ay, d8, Az, AA, AB, AC, lT, lU, lV, b1, lW, lX int32
	var lY, lZ, l2, AD, AE, AF, AG, AH, l3, w, x, y, AI, l4, AJ, l5 int32
	var AK, l6, AL, l7, AM, l8, AN, l9, AO, ma, AP, mb, AQ, mc, AR, md int32
	var AS, me, AT, mf, AU, mg, AV, mh, AW, mi, AX, mj, AY, mk, AZ, ml int32
	var A0, mm, A1, f0, d9, f1, at, mn, f2, A2, bn, aY, A3, au, mo, A4 int32
	var A5, mp, A6, A7, mq, A8, A9, mr, Ba, Bb, ms, Bc, Bd, mt, Be, Bf int32
	var mu, mv, Bg, Bh, mw, mx, f3, bo, bp, ea, Bi, Bj, f4, Bk, my, Bl int32
	var f5, Bm, Bn, f6, Bo, Bp, f7, Bq, Br, f8, Bs, Bt, f9, Bu, Bv, bq int32
	var mz, Bw, g, mA, mB, mC, Bx, By, mD, Bz, BA, mE, mF, BB, BC, BD int32
	var BE, mG, mH, mI, av, BF, BG, BH, BI, BJ, BK, mJ, BL, BM, ga, mK int32
	var mL, BN, BO, BP, c8, eb, mM, mN, BQ, BR, gb, BS, BT, mO, BU, BV int32
	var ac, b2, b3, ec, BW, BX, gc, mP, mQ, gd, mR, BY, ge, BZ, gf, mS int32
	var gg, mT, B0, B1, gh, gi, mU, gj, mV, B2, B3, mW, b4, cz, cA, gk int32
	var mX, b5, mY, mZ, m0, m1, m2, m3, B4, ed, c9, T, B5, da, B6, db int32
	var B7, dc, dd, B8, m4, B9, ee, Ca, Cb, Cc, Cd, m5, Ce, ef, Cf, Cg int32
	var Ch, Ci, m6, Cj, eg, Ck, Cl, Cm, Cn, m7, Co, eh, Cp, Cq, Cr, Cs int32
	var m8, m9, na, b6, nb, nc, nd, ne, nf, Ct, Cu, Cv, Cw, Cx, ng, z int32
	var A, B, Cy, nh, Cz, ni, CA, nj, CB, nk, CC, nl, CD, nm, CE, nn int32
	var CF, no, CG, np, CH, nq, CI, nr, CJ, ns, CK, nt, CL, nu, CM, nv int32
	var CN, nw, CO, nx, CP, ny, CQ, nz, CR, gl, ei, gm, aw, nA, gn, CS int32
	var br, aZ, CT, ax, nB, CU, CV, nC, CW, CX, nD, CY, CZ, nE, C0, C1 int32
	var nF, C2, C3, nG, C4, C5, nH, nI, C6, C7, nJ, nK, gp, bs, bt, ej int32
	var C8, C9, gq, Da, nL, Db, gr, Dc, Dd, gs, De, Df, gt, Dg, Dh, gu int32
	var Di, Dj, gv, Dk, Dl, bu, nM, Dm, Dn, Do, de, nN, ek, Dp, Dq, nO int32
	var Dr, Ds, ad, b7, b8, el, Dt, Du, gw, nP, nQ, gx, nR, Dv, gy, Dw int32
	var gz, nS, gA, nT, Dx, Dy, gB, gC, nU, gD, nV, Dz, DA, nW, b9, cB int32
	var cC, gE, nX, ca, nY, nZ, n0, n1, n2, n3, DB, em, df, U, DC, dg int32
	var DD, dh, DE, di, dj, DF, n4, DG, en, DH, DI, DJ, DK, n5, DL, eo int32
	var DM, DN, DO, DP, n6, DQ, ep, DR, DS, DT, DU, n7, DV, eq, DW, DX int32
	var DY, DZ, n8, n9, oa, cb, ob, oc, od, oe, of, D0, D1, D2, D3, D4 int32
	var og, C, D, E, D5, oh, D6, oi, D7, oj, D8, ok, D9, ol, Ea, om int32
	var Eb, on, Ec, oo, Ed, op, Ee, oq, Ef, or, Eg, os, Eh, ot, Ei, ou int32
	var Ej, ov, Ek, ow, El, ox, Em, oy, En, oz, Eo, gF, er, gG, ay, oA int32
	var gH, Ep, bv, a0, Eq, az, oB, Er, Es, oC, Et, Eu, oD, Ev, Ew, oE int32
	var Ex, Ey, oF, Ez, EA, oG, EB, EC, oH, oI, ED, EE, oJ, oK, gI, bw int32
	var bx, es, EF, EG, gJ, EH, oL, EI, gK, EJ, EK, gL, EL, EM, gM, EN int32
	var EO, gN, EP, EQ, gO, ER, ES, by, oM, h, oN, oO, oP, ET, EU, oQ int32
	var EV, EW, oR, oS, EX, EY, EZ, E0, oT, oU, oV, aA, E1, E2, E3, E4 int32
	var E5, E6, oW, E7, E8, E9, oX, gP, dk, oY, oZ, o0, Fa, o1, Fb, Fc int32
	var Fd, o2, Fe, Ff, ae, cc, cd, et, Fg, Fh, gQ, o3, o4, gR, o5, Fi int32
	var gS, Fj, gT, o6, gU, o7, Fk, Fl, gV, gW, o8, gX, o9, Fm, Fn, pa int32
	var ce, cD, cE, gY, pb, cf, pc, pd, pe, pf, pg, ph, Fo, eu, dl, V int32
	var Fp, dm, Fq, dn, Fr, do, dp, Fs, pi, Ft, ev, Fu, Fv, Fw, Fx, pj int32
	var Fy, ew, Fz, FA, FB, FC, pk, FD, ex, FE, FF, FG, FH, pl, FI, ey int32
	var FJ, FK, FL, FM, pm, pn, po, cg, pp, pq, pr, ps, pt, FN, FO, FP int32
	var FQ, FR, pu, F, G, H, FS, pv, FT, pw, FU, px, FV, py, FW, pz int32
	var FX, pA, FY, pB, FZ, pC, F0, pD, F1, pE, F2, pF, F3, pG, F4, pH int32
	var F5, pI, F6, pJ, F7, pK, F8, pL, F9, pM, Ga, pN, Gb, gZ, ez, g0 int32
	var aB, pO, g1, Gc, bz, a1, Gd, aC, pP, Ge, Gf, pQ, Gg, Gh, pR, Gi int32
	var Gj, pS, Gk, Gl, pT, Gm, Gn, pU, Go, Gp, pV, pW, Gq, Gr, pX, pY int32
	var g2, bA, bB, eA, Gs, Gt, g3, Gu, pZ, Gv, g4, Gw, Gx, g5, Gy, Gz int32
	var g6, GA, GB, g7, GC, GD, g8, GE, GF, bC, p0, GG, GH, GI, dq, p1 int32
	var eB, GJ, GK, p2, GL, GM, af, ch, ci, eC, GN, GO, g9, p3, p4, ha int32
	var p5, GP, hb, GQ, hc, p6, hd, p7, GR, GS, he, hf, p8, hg, p9, GT int32
	var GU, qa, cj, cF, cG, hh, qb, ck, qc, qd, qe, qf, qg, qh, GV, eD int32
	var dr, W, GW, ds, GX, dt, GY, du, dv, GZ, qi, G0, eE, G1, G2, G3 int32
	var G4, qj, G5, eF, G6, G7, G8, G9, qk, Ha, eG, Hb, Hc, Hd, He, ql int32
	var Hf, eH, Hg, Hh, Hi, Hj, qm, qn, qo, cl, qp, qq, qr, qs, qt, Hk int32
	var Hl, Hm, Hn, Ho, qu, I, J, K, Hp, qv, Hq, qw, Hr, qx, Hs, qy int32
	var Ht, qz, Hu, qA, Hv, qB, Hw, qC, Hx, qD, Hy, qE, Hz, qF, HA, qG int32
	var HB, qH, HC, qI, HD, qJ, HE, qK, HF, qL, HG, qM, HH, qN, HI, hi int32
	var eI, hj, aD, qO, hk, HJ, bD, a2, HK, aE, qP, HL, HM, qQ, HN, HO int32
	var qR, HP, HQ, qS, HR, HS, qT, HT, HU, qU, HV, HW, qV, qW, HX, HY int32
	var qX, qY, hl, bE, bF, eJ, HZ, H0, hm, H1, qZ, H2, hn, H3, H4, ho int32
	var H5, H6, hp, H7, H8, hq, H9, Ia, hr, Ib, Ic, bG, q0, i, q1, q2 int32
	var q3, Id, Ie, q4, If, Ig, q5, q6, Ih, Ii, Ij, Ik, q7, q8, q9, aF int32
	var Il, Im, In, Io, Ip, Iq, ra, Ir, Is, It, rb, hs, dw, rc, rd, re int32
	var Iu, rf, Iv, Iw, Ix, rg, Iy, Iz, ag, cm, cn, eK, IA, IB, ht, rh int32
	var ri, hu, rj, IC, hv, ID, hw, rk, hx, rl, IE, IF, hy, hz, rm, hA int32
	var rn, IG, IH, ro, co, cH, cI, hB, rp, cp, rq, rr, rs, rt, ru, rv int32
	var II, eL, dx, X, IJ, dy, IK, dz, IL, dA, dB, IM, rw, IN, eM, IO int32
	var IP, IQ, IR, rx, IS, eN, IT, IU, IV, IW, ry, IX, eO, IY, IZ, I0 int32
	var I1, rz, I2, eP, I3, I4, I5, I6, rA, rB, rC, cq, rD, rE, rF, rG int32
	var rH, I7, I8, I9, Ja, Jb, rI, L, N, O, Jc, rJ, Jd, rK, Je, rL int32
	var Jf, rM, Jg, rN, Jh, rO, Ji, rP, Jj, rQ, Jk, rR, Jl, rS, Jm, rT int32
	var Jn, rU, Jo, rV, Jp, rW, Jq, rX, Jr, rY, Js, rZ, Jt, r0, Ju, r1 int32
	var Jv, hC, eQ, hD, aG, r2, hE, Jw, bH, a3, Jx, aH, r3, Jy, Jz, r4 int32
	var JA, JB, r5, JC, JD, r6, JE, JF, r7, JG, JH, r8, JI, JJ, r9, sa int32
	var JK, JL, sb, sc, hF, bI, bJ, eR, JM, JN, hG, JO, sd, JP, hH, JQ int32
	var JR, hI, JS, JT, hJ, JU, JV, hK, JW, JX, hL, JY, JZ, bK, se, J0 int32
	var J1, J2, sf, a4, sg, sh, aI, J3, J4, J5, J6, J7, J8, si, J9, Ka int32
	var hM, sj, Kb, Kc, sk, Kd, Ke, Kf, hN, Kg, a5, sl, sm, aJ, Kh, Ki int32
	var Kj, Kk, Kl, Km, sn, Kn, Ko, Kp, eS, dC, cJ, Kq, Kr, Y, ah, c int32
	var so, Ks, Kt, Ku, Kv, hO, Kw, Kx, sp, sq, cK, Ky, sr, Kz, ss, KA int32
	var st, KB, KC, KD, KE, su, KF, KG, hP, KH, sv, KI, a6, j, sw, sx int32
	var sy, KJ, KK, sz, KL, KM, sA, sB, KN, KO, KP, KQ, sC, sD, sE, aK int32
	var KR, KS, KT, KU, KV, KW, sF, KX, KY, KZ, hQ, K0, sG, K1, K2, a7 int32
	var k, sH, sI, sJ, K3, K4, sK, K5, K6, sL, sM, K7, K8, K9, La, sN int32
	var sO, sP, aL, Lb, Lc, Ld, Le, Lf, Lg, sQ, Lh, Li, Lj, sR, Lk, Ll int32
	var Lm, hR, Ln, sS, Lo, Lp, a8, l, sT, sU, sV, Lq, Lr, sW, Ls, Lt int32
	var sX, sY, Lu, Lv, Lw, Lx, sZ, s0, s1, aM, Ly, Lz, LA, LB, LC, LD int32
	var s2, LE, LF, LG, hS, dD, s3, LH, s4, eT, s5, aN, hT, s6, dE, ai int32
	var LI, LJ, LK, hU, hV, bL, s7, LL, s8, LM, s9, LN, ta, LO, tb, LP int32
	var tc, LQ, td, LR, te, LS, bM, tf, eU, hW, cL, LT, tg, LU, th, ti int32
	var LV, tj, tk, LW, tl, tm, LX, LY, LZ, tn, L0, L4, L5, L6, to, dF int32
	var L7, tp, hX, L8, tq, cM, Ma, tr, ts, Mb, tt, Mc, tu, Md, Me, Mf int32
	var Mg, tv, tw, Mh, Mi, hY, Mj, tx, Mk, a9, n, ty, tz, tA, Ml, Mm int32
	var tB, Mn, Mo, tC, tD, Mp, Mq, Mr, Ms, tE, tF, tG, aO, Mt, Mu, Mv int32
	var Mw, Mx, My, tH, Mz, MA, MB, hZ, MC, tI, MD, ME, ba, o, tJ, tK int32
	var tL, MF, MG, tM, MH, MI, tN, tO, MJ, MK, ML, MM, tP, tQ, tR, aP int32
	var MN, MO, MP, MQ, MR, MS, tS, MT, MU, MV, tT, MW, MX, MY, h0, MZ int32
	var tU, M0, M1, bb, p, tV, tW, tX, M2, M3, tY, M4, M5, tZ, t0, M6 int32
	var M7, M8, M9, t1, t2, t3, aQ, Na, Nb, Nc, Nd, Ne, Nf, t4, Ng, Nh int32
	var Ni, h1, dG, Nj, Nk, Nl, cN, Nm, Nn, h2, h3, t5, t6, No, t7, Np int32
	var Nq, t8, t9, h4, eV, ua, ub, Nr, uc, Ns, Nt, ud, Nu, h5, eW, ue int32
	var uf, Nv, ug, Nw, Nx, uh, ui, Ny, Nz, NA, uj, eX, eY, NB, uk, ul int32
	var um, NC, un, ND, NE, uo, up, NF, uq, h6, eZ, ur, us, NG, ut, NH int32
	var NI, uu, NJ, h7, NK, uv, cO, NL, uw, NM, ux, NN, NO, uy, NP, NQ int32
	var NR, NS, h8, uz, NT, NU, h9, bc, uA, uB, aR, NV, NW, NX, NY, NZ int32
	var N0, uC, N1, N2, P, ia, e, uD, ib, uE, cr, N3, uF, N4, N5, uG int32
	var N6, uH, N7, N8, uI, N9, Oa, uJ, Ob, Oc, uK, Od, Oe, Of, uL, Og int32
	var Oh, Oi, uM, ic, Oj, Ok, uN, Ol, Om, uO, On, uP, Oo, uQ, uR, Op int32
	var bd, uS, uT, aS, Oq, Or, Os, Ot, Ou, Ov, uU, Ow, uV, Ox, aj, Oy int32
	var ak int32
	id = 0
	be = -2
	if l0 == id {
		aj = be
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uW == 0 {
		aj = be
		goto a
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uX == 0 {
		aj = be
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		aj = be
		goto a
	}
	uY = *(*int32)(unsafe.Add(a, uint32(b)))
	if uY != l0 {
		aj = be
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cP - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		aj = be
		goto a
	default:
	}
	if cP == 666 {
		goto G
	}
	if cP != 42 {
		aj = be
		goto a
	}
G:
	if 5 < uint32(l1) {
		aj = be
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uZ == 0 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ie != 0 {
		goto am
	}
an:
	if base.B2i32(l1 == 4)|base.B2i32(cP != 666) != 0 {
		goto ao
	}
H:
	u1 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u1
	m.StepsLeft = d
	return -2
b:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = -1
	m.StepsLeft = d
	return 0
x:
	Oy = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Oy
	m.StepsLeft = d
	return -5
a:
	m.StepsLeft = d
	return aj
ao:
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u2 == 0 {
		goto x
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u3 != 0 {
		goto ap
	}
	if l1 == 5 {
		goto aq
	}
	iq = 0
ar:
	if 4 < ig {
		goto as
	}
	ir = 0
at:
	if ie|(base.B2i32(l1 == 4)|base.B2i32(ig<<1+ir < l1<<1+iq)) != 0 {
		dH = cP
		e5 = id
		goto I
	}
	goto x
am:
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u0 == 0 {
		goto H
	}
	goto an
I:
	if dH != 42 {
		goto au
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vl == 0 {
		goto av
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	is = 0
	vn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vn {
		dI = is
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e6 < 2 {
		dI = is
		goto y
	}
	if uint32(e6) < 6 {
		dI = 64
		goto y
	}
	if e6 == 6 {
		goto aw
	}
	it = 192
ax:
	dI = it
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5 + 1
	vo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iu = dI | (vm<<12 - 30720)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vp != 0 {
		goto ay
	}
	dJ = iu
az:
	vq = int32(uint32(dJ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(vo+e5))) = uint8(vq)
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv + 1
	vr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iw = 31
	vs = base.I32_rem_u_s(dJ, iw)
	vt = vs | dJ ^ iw
	*(*uint8)(unsafe.Add(a, uint32(iv+vr))) = uint8(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vu != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn13386(m, aT)
	a = m.M
	d = m.StepsLeft
	iD = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iD) < uint32(iE) {
		goto aC
	}
	am = iE
aD:
	if am == 0 {
		goto J
	}
	if am != 0 {
		goto aE
	}
aF:
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = vE + am
	vF = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vF + am
	vG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vG + am
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vH - am
	iF = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = iF - am
	if iF != am {
		goto J
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vI
J:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if vJ != 0 {
		ak = b
		goto b
	}
	vK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = vK
aG:
	if e7 == 57 {
		goto aH
	}
	kk = e7
aI:
	switch kk - 69 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 22:
		goto M
	case 34:
		goto N
	}
O:
	Kp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Kp != 0 {
		Y = l0
		ah = l1
		c = b
		goto P
	}
	eS = l0
	dC = l1
	cJ = b
aJ:
	Kq = *(*int32)(unsafe.Add(a, uint32(cJ)+116))
	if Kq != 0 {
		Y = eS
		ah = dC
		c = cJ
		goto P
	}
	if dC == 0 {
		goto aK
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if Kr == 666 {
		P = eS
		ia = dC
		e = cJ
		goto z
	}
	Y = eS
	ah = dC
	c = cJ
P:
	so = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if so == 0 {
		goto aL
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch Kt - 2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(so*12)+uint32(_consts[52])))
	m.StepsLeft = d - 1
	Nk = m.T0[Nj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = m.StepsLeft
	Nl = m.ExcPending
	if Nl != 0 {
		goto aM
	}
	cN = Nk
C:
	if cN&-2 == 2 {
		goto aN
	}
aO:
	if cN&-3 == 0 {
		goto aP
	}
	if cN != 1 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	switch ah - 1 {
	case 0:
		goto aQ
	default:
	case 4:
		goto m
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if 14 <= eY {
		goto aR
	}
	NF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	uq = int32(int64(NF) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(uq)
	h6 = uq
	eZ = eY + 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = eZ
	if 9 <= eZ {
		goto aT
	}
	if eZ <= 0 {
		goto Q
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uu + 1
	NJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uu+NJ))) = uint8(h6)
Q:
	h7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(h7)
	NK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = h7
	uv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uv + cO
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = (NK-cO)&7 + cO
	NL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uv+NL))) = uint8(eX)
	uw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uw + cO
	NM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uw+NM))) = uint8(h7)
	ux = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ux + cO
	NN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NO = 65535
	*(*uint8)(unsafe.Add(a, uint32(ux+NN))) = uint8(NO)
	uy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uy + cO
	NP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NQ = 255
	*(*uint8)(unsafe.Add(a, uint32(uy+NP))) = uint8(NQ)
	NR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = NR + eX
	if ah != 3 {
		goto m
	}
	NS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	h8 = NS<<1 - 2
	uz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	NT = 0
	*(*uint16)(unsafe.Add(a, uint32(h8+uz))) = uint16(NT)
	if h8 != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 0
	NU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if NU != 0 {
		goto m
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h9
m:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m.StepsLeft = d - 1
	Fn13386(m, bc)
	a = m.M
	d = m.StepsLeft
	uA = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	uB = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(uA) < uint32(uB) {
		goto aW
	}
	aR = uB
aX:
	if aR == 0 {
		goto R
	}
	if aR != 0 {
		goto aY
	}
aZ:
	NX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = NX + aR
	NY = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = NY + aR
	NZ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = NZ + aR
	N0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = N0 - aR
	uC = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = uC - aR
	if uC != aR {
		goto R
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = N1
R:
	N2 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if N2 != 0 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	ak = c
	goto b
ap:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if ih == 16 {
		goto a0
	}
	if ih < 8 {
		goto a1
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im + 1
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(im+u8))) = uint8(u9)
	va = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint16(va)
	vb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	in = vb - 8
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = in
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e0) < uint32(e1) {
		goto a3
	}
	al = e1
a4:
	if al == 0 {
		e3 = e1
		e4 = e0
		goto S
	}
	if al != 0 {
		goto a5
	}
a6:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ve + al
	vf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vf + al
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vg + al
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = vh - al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e2
	io = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ip = io - al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	if al != io {
		e3 = e2
		e4 = ip
		goto S
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vi
	e3 = e2
	e4 = 0
S:
	if e3 != 0 {
		goto a7
	}
	ak = b
	goto b
a0:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(ii+u4))) = uint8(u5)
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik + ij
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(ik+u6))) = uint8(u7)
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint16(il)
	in = il
	goto a2
a3:
	al = e0
	goto a4
a5:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, vc, vd, al)
	goto a6
a7:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = vj
	e5 = e4
	goto I
aq:
	iq = -9
	goto ar
as:
	ir = -9
	goto at
z:
	if ia != 4 {
		goto a8
	}
	uD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uD <= 0 {
		aj = 1
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if uD == 2 {
		goto a9
	}
	uM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uM + ic
	Oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Ok = int32(uint32(ib) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(uM+Oj))) = uint8(Ok)
	uN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uN + ic
	Ol = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Om = int32(uint32(ib) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(uN+Ol))) = uint8(Om)
	uO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uO + ic
	On = *(*int32)(unsafe.Add(a, uint32(e)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(P)+48))
	Oo = int32(uint32(uP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uO+On))) = uint8(Oo)
	uQ = uP
ba:
	uR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uR + 1
	Op = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uR+Op))) = uint8(uQ)
	bd = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = d - 1
	Fn13386(m, bd)
	a = m.M
	d = m.StepsLeft
	uS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if uint32(uS) < uint32(uT) {
		goto bb
	}
	aS = uT
bc:
	if aS == 0 {
		goto T
	}
	if aS != 0 {
		goto bd
	}
be:
	Os = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Os + aS
	Ot = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ot + aS
	Ou = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Ou + aS
	Ov = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = Ov - aS
	uU = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = uU - aS
	if uU != aS {
		goto T
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ow
T:
	uV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < uV {
		goto bf
	}
bg:
	Ox = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = base.B2i32(Ox == 0)
	goto a
au:
	if dH != 666 {
		e7 = dH
		goto aG
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if vk == 0 {
		eS = l0
		dC = l1
		cJ = b
		goto aJ
	}
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	goto O
aw:
	it = 128
	goto ax
ay:
	dJ = iu | 32
	goto az
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ix + dK
	vv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vw = int32(uint32(iy) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ix+vv))) = uint8(vw)
	iz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz + dK
	vx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vy = int32(uint32(iy) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(iz+vx))) = uint8(vy)
	iA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + dK
	vz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vA = int32(uint32(iB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iA+vz))) = uint8(vA)
	iC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iC + dK
	vB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iC+vB))) = uint8(iB)
	goto aB
aC:
	am = iD
	goto aD
aE:
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	base.MemoryCopy(m, vC, vD, am)
	goto aF
N:
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+44))
	if J1 != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn13386(m, a5)
	a = m.M
	d = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sl) < uint32(sm) {
		goto bj
	}
	aJ = sm
bk:
	if aJ == 0 {
		goto U
	}
	if aJ != 0 {
		goto bl
	}
bm:
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Kj + aJ
	Kk = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kk + aJ
	Kl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Kl + aJ
	Km = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Km - aJ
	sn = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = sn - aJ
	if sn != aJ {
		goto U
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kn
U:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ko == 0 {
		goto O
	}
	ak = b
	goto b
M:
	GG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+36))
	if GH == 0 {
		goto D
	}
	GI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = GI
bn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eB == GJ {
		goto bo
	}
	hs = eB
	dw = dq
	rc = p1
bp:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rd + re
	Iu = *(*int32)(unsafe.Add(a, uint32(rc)+36))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(rd+Iu))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hs + re
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Iv+hs))) = uint8(rf)
	if rf != 0 {
		dq = dw
		goto bn
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+44))
	if Ix == 0 {
		goto D
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(rg) <= uint32(dw) {
		goto D
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = Iz + dw
	cm = rg - dw
	cn = 0
	if ag == cn {
		goto bq
	}
	eK = Iy ^ -1
	if 23 <= uint32(cm) {
		goto br
	}
	hC = ag
	eQ = cm
	hD = eK
bs:
	if 8 <= uint32(eQ) {
		goto bt
	}
	bI = hC
	bJ = eQ
	eR = hD
bu:
	if bJ == 0 {
		bK = eR
		goto c
	}
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	JN = *(*int32)(unsafe.Add(a, uint32((JM^eR)&255<<2)+uint32(_consts[59])))
	hG = JN ^ int32(uint32(eR)>>8)
	if bJ == 1 {
		bK = hG
		goto c
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	sd = 2
	JP = *(*int32)(unsafe.Add(a, uint32((JO^hG)&255<<(uint(sd)%32))+uint32(_consts[59])))
	hH = JP ^ int32(uint32(hG)>>8)
	if bJ == sd {
		bK = hH
		goto c
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	JR = *(*int32)(unsafe.Add(a, uint32((JQ^hH)&255<<2)+uint32(_consts[59])))
	hI = JR ^ int32(uint32(hH)>>8)
	if bJ == 3 {
		bK = hI
		goto c
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3)))
	JT = *(*int32)(unsafe.Add(a, uint32((JS^hI)&255<<2)+uint32(_consts[59])))
	hJ = JT ^ int32(uint32(hI)>>8)
	if bJ == 4 {
		bK = hJ
		goto c
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	JV = *(*int32)(unsafe.Add(a, uint32((JU^hJ)&255<<2)+uint32(_consts[59])))
	hK = JV ^ int32(uint32(hJ)>>8)
	if bJ == 5 {
		bK = hK
		goto c
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	JX = *(*int32)(unsafe.Add(a, uint32((JW^hK)&255<<2)+uint32(_consts[59])))
	hL = JX ^ int32(uint32(hK)>>8)
	if bJ == 6 {
		bK = hL
		goto c
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+6)))
	JZ = *(*int32)(unsafe.Add(a, uint32((JY^hL)&255<<2)+uint32(_consts[59])))
	bK = JZ ^ int32(uint32(hL)>>8)
c:
	se = bK ^ -1
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = se
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto N
L:
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+28))
	if Dn != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto M
K:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+16))
	if km != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto L
aH:
	e8 = 0
	m.StepsLeft = d - 1
	vL = Fn2139(m, e8, e8, e8)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = vL
	iG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iG + e9
	vM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vN = 31
	*(*uint8)(unsafe.Add(a, uint32(iG+vM))) = uint8(vN)
	iH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iH + e9
	vO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vP = 139
	*(*uint8)(unsafe.Add(a, uint32(iH+vO))) = uint8(vP)
	iI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iI + e9
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vR = 8
	*(*uint8)(unsafe.Add(a, uint32(iI+vQ))) = uint8(vR)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs == 0 {
		goto bA
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iZ + 1
	i0 = 2
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(cs)))
	i1 = 0
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	if wb != 0 {
		goto bB
	}
	i2 = i1
bC:
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if wc != 0 {
		goto bD
	}
	i3 = 0
bE:
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	if wd != 0 {
		goto bF
	}
	i4 = 0
bG:
	we = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	if we != 0 {
		goto bH
	}
	i5 = 0
bI:
	wf = base.B2i32(wa != i1) | i2 | i3 | i4 | i5
	*(*uint8)(unsafe.Add(a, uint32(iZ+v9))) = uint8(wf)
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i6 + dL
	wg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+4))
	*(*uint8)(unsafe.Add(a, uint32(i6+wg))) = uint8(wi)
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i7 + dL
	wj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+4))
	wm = int32(uint32(wl) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i7+wj))) = uint8(wm)
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8 + dL
	wn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo)+6)))
	*(*uint8)(unsafe.Add(a, uint32(i8+wn))) = uint8(wp)
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9 + dL
	wq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(wr)+7)))
	*(*uint8)(unsafe.Add(a, uint32(i9+wq))) = uint8(ws)
	ja = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ja != 9 {
		goto bJ
	}
	je = i0
bK:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	wu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(jf+wu))) = uint8(je)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jh + jg
	wv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ww = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+12))
	*(*uint8)(unsafe.Add(a, uint32(jh+wv))) = uint8(wx)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wy = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if wy != 0 {
		goto bL
	}
	jl = fa
bM:
	wG = *(*int32)(unsafe.Add(a, uint32(jl)+44))
	if wG != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto K
bP:
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = x8
	goto aI
bA:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iJ + cQ
	vS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(iJ+vS))) = uint8(cR)
	iK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iK + cQ
	vT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iK+vT))) = uint8(cR)
	iL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iL + cQ
	vU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iL+vU))) = uint8(cR)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM + cQ
	vV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iM+vV))) = uint8(cR)
	iN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iN + cQ
	vW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iN+vW))) = uint8(cR)
	iO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iO != 9 {
		goto bQ
	}
	iS = 2
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT + iU
	vY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iT+vY))) = uint8(iS)
	iV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV + iU
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v0 = 3
	*(*uint8)(unsafe.Add(a, uint32(iV+vZ))) = uint8(v0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn13386(m, aU)
	a = m.M
	d = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iW) < uint32(iX) {
		goto bS
	}
	an = iX
bT:
	if an == 0 {
		goto V
	}
	if an != 0 {
		goto bU
	}
bV:
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v3 + an
	v4 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v4 + an
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v5 + an
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v6 - an
	iY = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = iY - an
	if iY != an {
		goto V
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v7
V:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v8 == 0 {
		goto bP
	}
	ak = b
	goto b
bQ:
	iP = 4
	vX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vX {
		goto bW
	}
	iQ = 0
bX:
	if iO < 2 {
		goto bY
	}
	iR = iQ
bZ:
	iS = iR
	goto bR
bW:
	iQ = iP
	goto bX
bY:
	iR = iP
	goto bZ
bS:
	an = iW
	goto bT
bU:
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	base.MemoryCopy(m, v1, v2, an)
	goto bV
bB:
	i2 = i0
	goto bC
bD:
	i3 = 4
	goto bE
bF:
	i4 = 8
	goto bG
bH:
	i5 = 16
	goto bI
bJ:
	jb = 4
	wt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < wt {
		goto b0
	}
	jc = 0
b1:
	if ja < 2 {
		goto b2
	}
	jd = jc
b3:
	je = jd
	goto bK
b0:
	jc = jb
	goto b1
b2:
	jd = jb
	goto b3
bL:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ji + jj
	wz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wA = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	*(*uint8)(unsafe.Add(a, uint32(ji+wz))) = uint8(wA)
	jk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jj
	wB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+20))
	wE = int32(uint32(wD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jk+wB))) = uint8(wE)
	wF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jl = wF
	goto bM
bN:
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = 0
	if Z == bO {
		goto b4
	}
	dM = wH ^ -1
	if 23 <= uint32(bN) {
		goto b5
	}
	fk = Z
	dS = bN
	fl = dM
b6:
	if 8 <= uint32(dS) {
		goto b7
	}
	bg = fk
	bh = dS
	dT = fl
b8:
	if bh == 0 {
		bi = dT
		goto d
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	xV = *(*int32)(unsafe.Add(a, uint32((xU^dT)&255<<2)+uint32(_consts[59])))
	fo = xV ^ int32(uint32(dT)>>8)
	if bh == 1 {
		bi = fo
		goto d
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	ki = 2
	xX = *(*int32)(unsafe.Add(a, uint32((xW^fo)&255<<(uint(ki)%32))+uint32(_consts[59])))
	fp = xX ^ int32(uint32(fo)>>8)
	if bh == ki {
		bi = fp
		goto d
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	xZ = *(*int32)(unsafe.Add(a, uint32((xY^fp)&255<<2)+uint32(_consts[59])))
	fq = xZ ^ int32(uint32(fp)>>8)
	if bh == 3 {
		bi = fq
		goto d
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	x1 = *(*int32)(unsafe.Add(a, uint32((x0^fq)&255<<2)+uint32(_consts[59])))
	fr = x1 ^ int32(uint32(fq)>>8)
	if bh == 4 {
		bi = fr
		goto d
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	x3 = *(*int32)(unsafe.Add(a, uint32((x2^fr)&255<<2)+uint32(_consts[59])))
	fs = x3 ^ int32(uint32(fr)>>8)
	if bh == 5 {
		bi = fs
		goto d
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+5)))
	x5 = *(*int32)(unsafe.Add(a, uint32((x4^fs)&255<<2)+uint32(_consts[59])))
	ft = x5 ^ int32(uint32(fs)>>8)
	if bh == 6 {
		bi = ft
		goto d
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	x7 = *(*int32)(unsafe.Add(a, uint32((x6^ft)&255<<2)+uint32(_consts[59])))
	bi = x7 ^ int32(uint32(ft)>>8)
d:
	kj = bi ^ -1
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kj
	goto bO
b4:
	kj = 0
	goto b9
b5:
	if Z&3 == 0 {
		bP = Z
		ct = bN
		cu = dM
		goto n
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	wJ = *(*int32)(unsafe.Add(a, uint32((wI^dM)&255<<2)+uint32(_consts[59])))
	fb = wJ ^ int32(uint32(dM)>>8)
	jm = 1
	jn = bN - jm
	fc = 0
	jo = Z + jm
	if base.B2i32(jn == fc)|base.B2i32(jo&3 == fc) == fc {
		goto ca
	}
	bP = jo
	ct = jn
	cu = fb
n:
	fj = base.I32_div_u_s(ct, int32(20))
	ju = fj - 1
	if ju == 0 {
		goto cb
	}
	bQ = bP
	jv = cu
	jw = 0
	jx = ju
	jy = bO
	jz = bO
	jA = bO
cc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dN = wQ ^ jv
	cS = 22
	Q = 1020
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cS)%32))&Q)+uint32(_consts[60])))
	cT = 14
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cT)%32))&Q)+uint32(_consts[61])))
	cU = 6
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cU)%32))&Q)+uint32(_consts[62])))
	cV = 255
	cW = 2
	wU = *(*int32)(unsafe.Add(a, uint32(dN&cV<<(uint(cW)%32))+uint32(_consts[63])))
	jB = wR ^ (wS ^ (wT ^ wU))
	wV = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	dO = wV ^ jy
	wW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cS)%32))&Q)+uint32(_consts[60])))
	wX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[61])))
	wY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[62])))
	wZ = *(*int32)(unsafe.Add(a, uint32(dO&cV<<(uint(cW)%32))+uint32(_consts[63])))
	jC = wW ^ (wX ^ (wY ^ wZ))
	w0 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	dP = w0 ^ jz
	w1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cS)%32))&Q)+uint32(_consts[60])))
	w2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[61])))
	w3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[62])))
	w4 = *(*int32)(unsafe.Add(a, uint32(dP&cV<<(uint(cW)%32))+uint32(_consts[63])))
	jD = w1 ^ (w2 ^ (w3 ^ w4))
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	dQ = w5 ^ jw
	w6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cS)%32))&Q)+uint32(_consts[60])))
	w7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[61])))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[62])))
	w9 = *(*int32)(unsafe.Add(a, uint32(dQ&cV<<(uint(cW)%32))+uint32(_consts[63])))
	jE = w6 ^ (w7 ^ (w8 ^ w9))
	xa = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dR = xa ^ jA
	xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cS)%32))&Q)+uint32(_consts[60])))
	xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[61])))
	xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[62])))
	xe = *(*int32)(unsafe.Add(a, uint32(dR&cV<<(uint(cW)%32))+uint32(_consts[63])))
	jF = xb ^ (xc ^ (xd ^ xe))
	jG = jx - 1
	if jG != 0 {
		bQ = bQ + 20
		jv = jB
		jw = jE
		jx = jG
		jy = jC
		jz = jD
		jA = jF
		goto cc
	}
	jH = 20
	bR = bP + fj*jH - jH
	jI = jB
	jJ = jE
	jK = jC
	jL = jD
	jM = jF
cd:
	xf = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	xg = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(bR)))
	jN = xj ^ jI
	q = 8
	r = 255
	s = 2
	xk = *(*int32)(unsafe.Add(a, uint32(jN&r<<(uint(s)%32))+uint32(_consts[59])))
	jO = int32(uint32(jN)>>(uint(q)%32)) ^ xk
	xl = *(*int32)(unsafe.Add(a, uint32(jO&r<<(uint(s)%32))+uint32(_consts[59])))
	jP = int32(uint32(jO)>>(uint(q)%32)) ^ xl
	xm = *(*int32)(unsafe.Add(a, uint32(jP&r<<(uint(s)%32))+uint32(_consts[59])))
	jQ = int32(uint32(jP)>>(uint(q)%32)) ^ xm
	xn = *(*int32)(unsafe.Add(a, uint32(jQ&r<<(uint(s)%32))+uint32(_consts[59])))
	jR = xi ^ (xn ^ jM) ^ int32(uint32(jQ)>>(uint(q)%32))
	xo = *(*int32)(unsafe.Add(a, uint32(jR&r<<(uint(s)%32))+uint32(_consts[59])))
	jS = int32(uint32(jR)>>(uint(q)%32)) ^ xo
	xp = *(*int32)(unsafe.Add(a, uint32(jS&r<<(uint(s)%32))+uint32(_consts[59])))
	jT = int32(uint32(jS)>>(uint(q)%32)) ^ xp
	xq = *(*int32)(unsafe.Add(a, uint32(jT&r<<(uint(s)%32))+uint32(_consts[59])))
	jU = int32(uint32(jT)>>(uint(q)%32)) ^ xq
	xr = *(*int32)(unsafe.Add(a, uint32(jU&r<<(uint(s)%32))+uint32(_consts[59])))
	jV = xh ^ (xr ^ jJ) ^ int32(uint32(jU)>>(uint(q)%32))
	xs = *(*int32)(unsafe.Add(a, uint32(jV&r<<(uint(s)%32))+uint32(_consts[59])))
	jW = int32(uint32(jV)>>(uint(q)%32)) ^ xs
	xt = *(*int32)(unsafe.Add(a, uint32(jW&r<<(uint(s)%32))+uint32(_consts[59])))
	jX = int32(uint32(jW)>>(uint(q)%32)) ^ xt
	xu = *(*int32)(unsafe.Add(a, uint32(jX&r<<(uint(s)%32))+uint32(_consts[59])))
	jY = int32(uint32(jX)>>(uint(q)%32)) ^ xu
	xv = *(*int32)(unsafe.Add(a, uint32(jY&r<<(uint(s)%32))+uint32(_consts[59])))
	jZ = xg ^ (xv ^ jL) ^ int32(uint32(jY)>>(uint(q)%32))
	xw = *(*int32)(unsafe.Add(a, uint32(jZ&r<<(uint(s)%32))+uint32(_consts[59])))
	j0 = int32(uint32(jZ)>>(uint(q)%32)) ^ xw
	xx = *(*int32)(unsafe.Add(a, uint32(j0&r<<(uint(s)%32))+uint32(_consts[59])))
	j1 = int32(uint32(j0)>>(uint(q)%32)) ^ xx
	xy = *(*int32)(unsafe.Add(a, uint32(j1&r<<(uint(s)%32))+uint32(_consts[59])))
	j2 = int32(uint32(j1)>>(uint(q)%32)) ^ xy
	xz = *(*int32)(unsafe.Add(a, uint32(j2&r<<(uint(s)%32))+uint32(_consts[59])))
	j3 = xf ^ (xz ^ jK) ^ int32(uint32(j2)>>(uint(q)%32))
	xA = *(*int32)(unsafe.Add(a, uint32(j3&r<<(uint(s)%32))+uint32(_consts[59])))
	j4 = int32(uint32(j3)>>(uint(q)%32)) ^ xA
	xB = *(*int32)(unsafe.Add(a, uint32(j4&r<<(uint(s)%32))+uint32(_consts[59])))
	j5 = int32(uint32(j4)>>(uint(q)%32)) ^ xB
	xC = *(*int32)(unsafe.Add(a, uint32(j5&r<<(uint(s)%32))+uint32(_consts[59])))
	j6 = int32(uint32(j5)>>(uint(q)%32)) ^ xC
	xD = *(*int32)(unsafe.Add(a, uint32(j6&r<<(uint(s)%32))+uint32(_consts[59])))
	fk = bR + 20
	dS = ct + fj*-20
	fl = int32(uint32(j6)>>(uint(q)%32)) ^ xD
	goto b6
ca:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	fd = 2
	wL = *(*int32)(unsafe.Add(a, uint32((wK^fb)&255<<(uint(fd)%32))+uint32(_consts[59])))
	fe = wL ^ int32(uint32(fb)>>8)
	jp = bN - fd
	ff = 0
	jq = Z + fd
	if base.B2i32(jp == ff)|base.B2i32(jq&3 == ff) != ff {
		bP = jq
		ct = jp
		cu = fe
		goto n
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	wN = *(*int32)(unsafe.Add(a, uint32((wM^fe)&255<<2)+uint32(_consts[59])))
	fg = wN ^ int32(uint32(fe)>>8)
	fh = 3
	jr = bN - fh
	fi = 0
	js = Z + fh
	if base.B2i32(jr == fi)|base.B2i32(js&fh == fi) != fi {
		bP = js
		ct = jr
		cu = fg
		goto n
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	wP = *(*int32)(unsafe.Add(a, uint32((wO^fg)&255<<2)+uint32(_consts[59])))
	jt = 4
	bP = Z + jt
	ct = bN - jt
	cu = wP ^ int32(uint32(fg)>>8)
	goto n
cb:
	bR = bP
	jI = cu
	jJ = 0
	jK = bO
	jL = bO
	jM = bO
	goto cd
b7:
	ao = fk
	j7 = dS
	fm = fl
ce:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bf = 255
	aV = 2
	xF = *(*int32)(unsafe.Add(a, uint32((xE^fm)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	ap = 8
	j8 = xF ^ int32(uint32(fm)>>(uint(ap)%32))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	xH = *(*int32)(unsafe.Add(a, uint32((xG^j8)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	j9 = int32(uint32(j8)>>(uint(ap)%32)) ^ xH
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aV))))
	xJ = *(*int32)(unsafe.Add(a, uint32((xI^j9)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	ka = int32(uint32(j9)>>(uint(ap)%32)) ^ xJ
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	xL = *(*int32)(unsafe.Add(a, uint32((xK^ka)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	kb = int32(uint32(ka)>>(uint(ap)%32)) ^ xL
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	xN = *(*int32)(unsafe.Add(a, uint32((xM^kb)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	kc = int32(uint32(kb)>>(uint(ap)%32)) ^ xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	xP = *(*int32)(unsafe.Add(a, uint32((xO^kc)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	kd = int32(uint32(kc)>>(uint(ap)%32)) ^ xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	xR = *(*int32)(unsafe.Add(a, uint32((xQ^kd)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	ke = int32(uint32(kd)>>(uint(ap)%32)) ^ xR
	kf = 7
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+kf))))
	xT = *(*int32)(unsafe.Add(a, uint32((xS^ke)&bf<<(uint(aV)%32))+uint32(_consts[59])))
	kg = int32(uint32(ke)>>(uint(ap)%32)) ^ xT
	kh = ao + ap
	fn = j7 - ap
	if uint32(kf) < uint32(fn) {
		ao = kh
		j7 = fn
		fm = kg
		goto ce
	}
	bg = kh
	bh = fn
	dT = kg
	goto b8
by:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(kl)+20)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = x9 - ko
	if uint32(kn) < uint32(bS+fu) {
		goto cf
	}
	c8 = bS
	eb = fu
	mM = ko
	mN = km
cg:
	if eb != 0 {
		goto ch
	}
ci:
	BR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gb = BR + eb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	BS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+44))
	mO = 0
	if base.B2i32(BT == mO)|base.B2i32(uint32(gb) <= uint32(c8)) == mO {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bz
cf:
	dU = kn - bS
	if dU != 0 {
		goto cl
	}
cm:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	ye = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+44))
	kp = 0
	if base.B2i32(yf == kp)|base.B2i32(uint32(fv) <= uint32(bS)) == kp {
		goto cn
	}
co:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zI + dU
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	lo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	if lo == 16 {
		goto cp
	}
	if lo < 8 {
		goto cq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lt + 1
	zN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(lt+zN))) = uint8(zO)
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = uint16(zP)
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	lu = zQ - 8
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = lu
cq:
	lv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(lv) < uint32(lw) {
		goto cs
	}
	as = lw
ct:
	if as == 0 {
		goto W
	}
	if as != 0 {
		goto cu
	}
cv:
	zT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = zT + as
	zU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zU + as
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zV + as
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = zW - as
	lx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lx - as
	if as != lx {
		goto W
	}
	zX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zX
W:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zY != 0 {
		ak = b
		goto b
	}
	fP = fu - dU
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ly) < uint32(fP) {
		goto cw
	}
	mL = fP
cx:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+16))
	c8 = 0
	eb = mL
	mM = BN
	mN = BP
	goto cg
cl:
	ya = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+16))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ya+bS, yc+yd, dU)
	goto cm
cn:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = yh + bS
	bT = fv - bS
	bU = 0
	if aa == bU {
		goto cy
	}
	dV = yg ^ -1
	if 23 <= uint32(bT) {
		goto cz
	}
	fF = aa
	d1 = bT
	fG = dV
cA:
	if 8 <= uint32(d1) {
		goto cB
	}
	bk = fF
	bl = d1
	d2 = fG
cC:
	if bl == 0 {
		bm = d2
		goto e
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	zv = *(*int32)(unsafe.Add(a, uint32((zu^d2)&255<<2)+uint32(_consts[59])))
	fJ = zv ^ int32(uint32(d2)>>8)
	if bl == 1 {
		bm = fJ
		goto e
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	lm = 2
	zx = *(*int32)(unsafe.Add(a, uint32((zw^fJ)&255<<(uint(lm)%32))+uint32(_consts[59])))
	fK = zx ^ int32(uint32(fJ)>>8)
	if bl == lm {
		bm = fK
		goto e
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	zz = *(*int32)(unsafe.Add(a, uint32((zy^fK)&255<<2)+uint32(_consts[59])))
	fL = zz ^ int32(uint32(fK)>>8)
	if bl == 3 {
		bm = fL
		goto e
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
	zB = *(*int32)(unsafe.Add(a, uint32((zA^fL)&255<<2)+uint32(_consts[59])))
	fM = zB ^ int32(uint32(fL)>>8)
	if bl == 4 {
		bm = fM
		goto e
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	zD = *(*int32)(unsafe.Add(a, uint32((zC^fM)&255<<2)+uint32(_consts[59])))
	fN = zD ^ int32(uint32(fM)>>8)
	if bl == 5 {
		bm = fN
		goto e
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	zF = *(*int32)(unsafe.Add(a, uint32((zE^fN)&255<<2)+uint32(_consts[59])))
	fO = zF ^ int32(uint32(fN)>>8)
	if bl == 6 {
		bm = fO
		goto e
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	zH = *(*int32)(unsafe.Add(a, uint32((zG^fO)&255<<2)+uint32(_consts[59])))
	bm = zH ^ int32(uint32(fO)>>8)
e:
	ln = bm ^ -1
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ln
	goto co
cy:
	ln = 0
	goto cD
cz:
	if aa&3 == 0 {
		bV = aa
		cv = bT
		cw = dV
		goto o
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	yj = *(*int32)(unsafe.Add(a, uint32((yi^dV)&255<<2)+uint32(_consts[59])))
	fw = yj ^ int32(uint32(dV)>>8)
	kq = 1
	kr = bT - kq
	fx = 0
	ks = aa + kq
	if base.B2i32(kr == fx)|base.B2i32(ks&3 == fx) == fx {
		goto cE
	}
	bV = ks
	cv = kr
	cw = fw
o:
	fE = base.I32_div_u_s(cv, int32(20))
	ky = fE - 1
	if ky == 0 {
		goto cF
	}
	bW = bV
	kz = cw
	kA = 0
	kB = ky
	kC = bU
	kD = bU
	kE = bU
cG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	yq = *(*int32)(unsafe.Add(a, uint32(bW)))
	dW = yq ^ kz
	cX = 22
	R = 1020
	yr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cX)%32))&R)+uint32(_consts[60])))
	cY = 14
	ys = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cY)%32))&R)+uint32(_consts[61])))
	cZ = 6
	yt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cZ)%32))&R)+uint32(_consts[62])))
	c0 = 255
	c1 = 2
	yu = *(*int32)(unsafe.Add(a, uint32(dW&c0<<(uint(c1)%32))+uint32(_consts[63])))
	kF = yr ^ (ys ^ (yt ^ yu))
	yv = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	dX = yv ^ kC
	yw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cX)%32))&R)+uint32(_consts[60])))
	yx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[61])))
	yy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[62])))
	yz = *(*int32)(unsafe.Add(a, uint32(dX&c0<<(uint(c1)%32))+uint32(_consts[63])))
	kG = yw ^ (yx ^ (yy ^ yz))
	yA = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	dY = yA ^ kD
	yB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cX)%32))&R)+uint32(_consts[60])))
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[61])))
	yD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[62])))
	yE = *(*int32)(unsafe.Add(a, uint32(dY&c0<<(uint(c1)%32))+uint32(_consts[63])))
	kH = yB ^ (yC ^ (yD ^ yE))
	yF = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	dZ = yF ^ kA
	yG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cX)%32))&R)+uint32(_consts[60])))
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[61])))
	yI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[62])))
	yJ = *(*int32)(unsafe.Add(a, uint32(dZ&c0<<(uint(c1)%32))+uint32(_consts[63])))
	kI = yG ^ (yH ^ (yI ^ yJ))
	yK = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	d0 = yK ^ kE
	yL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cX)%32))&R)+uint32(_consts[60])))
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[61])))
	yN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[62])))
	yO = *(*int32)(unsafe.Add(a, uint32(d0&c0<<(uint(c1)%32))+uint32(_consts[63])))
	kJ = yL ^ (yM ^ (yN ^ yO))
	kK = kB - 1
	if kK != 0 {
		bW = bW + 20
		kz = kF
		kA = kI
		kB = kK
		kC = kG
		kD = kH
		kE = kJ
		goto cG
	}
	kL = 20
	bX = bV + fE*kL - kL
	kM = kF
	kN = kI
	kO = kG
	kP = kH
	kQ = kJ
cH:
	yP = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	yR = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	yS = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	yT = *(*int32)(unsafe.Add(a, uint32(bX)))
	kR = yT ^ kM
	t = 8
	u = 255
	v = 2
	yU = *(*int32)(unsafe.Add(a, uint32(kR&u<<(uint(v)%32))+uint32(_consts[59])))
	kS = int32(uint32(kR)>>(uint(t)%32)) ^ yU
	yV = *(*int32)(unsafe.Add(a, uint32(kS&u<<(uint(v)%32))+uint32(_consts[59])))
	kT = int32(uint32(kS)>>(uint(t)%32)) ^ yV
	yW = *(*int32)(unsafe.Add(a, uint32(kT&u<<(uint(v)%32))+uint32(_consts[59])))
	kU = int32(uint32(kT)>>(uint(t)%32)) ^ yW
	yX = *(*int32)(unsafe.Add(a, uint32(kU&u<<(uint(v)%32))+uint32(_consts[59])))
	kV = yS ^ (yX ^ kQ) ^ int32(uint32(kU)>>(uint(t)%32))
	yY = *(*int32)(unsafe.Add(a, uint32(kV&u<<(uint(v)%32))+uint32(_consts[59])))
	kW = int32(uint32(kV)>>(uint(t)%32)) ^ yY
	yZ = *(*int32)(unsafe.Add(a, uint32(kW&u<<(uint(v)%32))+uint32(_consts[59])))
	kX = int32(uint32(kW)>>(uint(t)%32)) ^ yZ
	y0 = *(*int32)(unsafe.Add(a, uint32(kX&u<<(uint(v)%32))+uint32(_consts[59])))
	kY = int32(uint32(kX)>>(uint(t)%32)) ^ y0
	y1 = *(*int32)(unsafe.Add(a, uint32(kY&u<<(uint(v)%32))+uint32(_consts[59])))
	kZ = yR ^ (y1 ^ kN) ^ int32(uint32(kY)>>(uint(t)%32))
	y2 = *(*int32)(unsafe.Add(a, uint32(kZ&u<<(uint(v)%32))+uint32(_consts[59])))
	k0 = int32(uint32(kZ)>>(uint(t)%32)) ^ y2
	y3 = *(*int32)(unsafe.Add(a, uint32(k0&u<<(uint(v)%32))+uint32(_consts[59])))
	k1 = int32(uint32(k0)>>(uint(t)%32)) ^ y3
	y4 = *(*int32)(unsafe.Add(a, uint32(k1&u<<(uint(v)%32))+uint32(_consts[59])))
	k2 = int32(uint32(k1)>>(uint(t)%32)) ^ y4
	y5 = *(*int32)(unsafe.Add(a, uint32(k2&u<<(uint(v)%32))+uint32(_consts[59])))
	k3 = yQ ^ (y5 ^ kP) ^ int32(uint32(k2)>>(uint(t)%32))
	y6 = *(*int32)(unsafe.Add(a, uint32(k3&u<<(uint(v)%32))+uint32(_consts[59])))
	k4 = int32(uint32(k3)>>(uint(t)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(k4&u<<(uint(v)%32))+uint32(_consts[59])))
	k5 = int32(uint32(k4)>>(uint(t)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(k5&u<<(uint(v)%32))+uint32(_consts[59])))
	k6 = int32(uint32(k5)>>(uint(t)%32)) ^ y8
	y9 = *(*int32)(unsafe.Add(a, uint32(k6&u<<(uint(v)%32))+uint32(_consts[59])))
	k7 = yP ^ (y9 ^ kO) ^ int32(uint32(k6)>>(uint(t)%32))
	za = *(*int32)(unsafe.Add(a, uint32(k7&u<<(uint(v)%32))+uint32(_consts[59])))
	k8 = int32(uint32(k7)>>(uint(t)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(k8&u<<(uint(v)%32))+uint32(_consts[59])))
	k9 = int32(uint32(k8)>>(uint(t)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(k9&u<<(uint(v)%32))+uint32(_consts[59])))
	la = int32(uint32(k9)>>(uint(t)%32)) ^ zc
	zd = *(*int32)(unsafe.Add(a, uint32(la&u<<(uint(v)%32))+uint32(_consts[59])))
	fF = bX + 20
	d1 = cv + fE*-20
	fG = int32(uint32(la)>>(uint(t)%32)) ^ zd
	goto cA
cE:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	fy = 2
	yl = *(*int32)(unsafe.Add(a, uint32((yk^fw)&255<<(uint(fy)%32))+uint32(_consts[59])))
	fz = yl ^ int32(uint32(fw)>>8)
	kt = bT - fy
	fA = 0
	ku = aa + fy
	if base.B2i32(kt == fA)|base.B2i32(ku&3 == fA) != fA {
		bV = ku
		cv = kt
		cw = fz
		goto o
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	yn = *(*int32)(unsafe.Add(a, uint32((ym^fz)&255<<2)+uint32(_consts[59])))
	fB = yn ^ int32(uint32(fz)>>8)
	fC = 3
	kv = bT - fC
	fD = 0
	kw = aa + fC
	if base.B2i32(kv == fD)|base.B2i32(kw&fC == fD) != fD {
		bV = kw
		cv = kv
		cw = fB
		goto o
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	yp = *(*int32)(unsafe.Add(a, uint32((yo^fB)&255<<2)+uint32(_consts[59])))
	kx = 4
	bV = aa + kx
	cv = bT - kx
	cw = yp ^ int32(uint32(fB)>>8)
	goto o
cF:
	bX = bV
	kM = cw
	kN = 0
	kO = bU
	kP = bU
	kQ = bU
	goto cH
cB:
	aq = fF
	lb = d1
	fH = fG
cI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bj = 255
	aW = 2
	zf = *(*int32)(unsafe.Add(a, uint32((ze^fH)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	ar = 8
	lc = zf ^ int32(uint32(fH)>>(uint(ar)%32))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	zh = *(*int32)(unsafe.Add(a, uint32((zg^lc)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	ld = int32(uint32(lc)>>(uint(ar)%32)) ^ zh
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+aW))))
	zj = *(*int32)(unsafe.Add(a, uint32((zi^ld)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	le = int32(uint32(ld)>>(uint(ar)%32)) ^ zj
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	zl = *(*int32)(unsafe.Add(a, uint32((zk^le)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	lf = int32(uint32(le)>>(uint(ar)%32)) ^ zl
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	zn = *(*int32)(unsafe.Add(a, uint32((zm^lf)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	lg = int32(uint32(lf)>>(uint(ar)%32)) ^ zn
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	zp = *(*int32)(unsafe.Add(a, uint32((zo^lg)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	lh = int32(uint32(lg)>>(uint(ar)%32)) ^ zp
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	zr = *(*int32)(unsafe.Add(a, uint32((zq^lh)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	li = int32(uint32(lh)>>(uint(ar)%32)) ^ zr
	lj = 7
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+lj))))
	zt = *(*int32)(unsafe.Add(a, uint32((zs^li)&bj<<(uint(aW)%32))+uint32(_consts[59])))
	lk = int32(uint32(li)>>(uint(ar)%32)) ^ zt
	ll = aq + ar
	fI = lb - ar
	if uint32(lj) < uint32(fI) {
		aq = ll
		lb = fI
		fH = lk
		goto cI
	}
	bk = ll
	bl = fI
	d2 = lk
	goto cC
cp:
	lp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lq = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lp + lq
	zJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(lp+zJ))) = uint8(zK)
	lr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lr + lq
	zL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(lr+zL))) = uint8(zM)
	ls = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = uint16(ls)
	lu = ls
	goto cr
cs:
	as = lv
	goto ct
cu:
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	zS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, zR, zS, as)
	goto cv
cw:
	lz = fP
	c2 = ly
cJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c2 != 0 {
		goto cK
	}
cL:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+44))
	fQ = 0
	if base.B2i32(z4 == fQ)|base.B2i32(aX == fQ) == fQ {
		goto cM
	}
cN:
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Bw + c2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if mA == 16 {
		goto cO
	}
	if mA < 8 {
		goto cP
	}
	mF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mF + 1
	BB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(mF+BB))) = uint8(BC)
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))) = uint16(BD)
	BE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	mG = BE - 8
cQ:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))) = mG
cP:
	mH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(mH) < uint32(mI) {
		goto cR
	}
	av = mI
cS:
	if av == 0 {
		goto X
	}
	if av != 0 {
		goto cT
	}
cU:
	BH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = BH + av
	BI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BI + av
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BJ + av
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = BK - av
	mJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mJ - av
	if av != mJ {
		goto X
	}
	BL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BL
X:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BM != 0 {
		ak = b
		goto b
	}
	ga = lz - c2
	mK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(mK) < uint32(ga) {
		lz = ga
		c2 = mK
		goto cJ
	}
	mL = ga
	goto cx
cK:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+16))
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, zZ, z1+z2, c2)
	goto cL
cM:
	z5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = 0
	if ab == bY {
		goto cV
	}
	d3 = z5 ^ -1
	if 23 <= uint32(aX) {
		goto cW
	}
	f0 = ab
	d9 = aX
	f1 = d3
cX:
	if 8 <= uint32(d9) {
		goto cY
	}
	bo = f0
	bp = d9
	ea = f1
cZ:
	if bp == 0 {
		bq = ea
		goto f
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	Bj = *(*int32)(unsafe.Add(a, uint32((Bi^ea)&255<<2)+uint32(_consts[59])))
	f4 = Bj ^ int32(uint32(ea)>>8)
	if bp == 1 {
		bq = f4
		goto f
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	my = 2
	Bl = *(*int32)(unsafe.Add(a, uint32((Bk^f4)&255<<(uint(my)%32))+uint32(_consts[59])))
	f5 = Bl ^ int32(uint32(f4)>>8)
	if bp == my {
		bq = f5
		goto f
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	Bn = *(*int32)(unsafe.Add(a, uint32((Bm^f5)&255<<2)+uint32(_consts[59])))
	f6 = Bn ^ int32(uint32(f5)>>8)
	if bp == 3 {
		bq = f6
		goto f
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	Bp = *(*int32)(unsafe.Add(a, uint32((Bo^f6)&255<<2)+uint32(_consts[59])))
	f7 = Bp ^ int32(uint32(f6)>>8)
	if bp == 4 {
		bq = f7
		goto f
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	Br = *(*int32)(unsafe.Add(a, uint32((Bq^f7)&255<<2)+uint32(_consts[59])))
	f8 = Br ^ int32(uint32(f7)>>8)
	if bp == 5 {
		bq = f8
		goto f
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+5)))
	Bt = *(*int32)(unsafe.Add(a, uint32((Bs^f8)&255<<2)+uint32(_consts[59])))
	f9 = Bt ^ int32(uint32(f8)>>8)
	if bp == 6 {
		bq = f9
		goto f
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+6)))
	Bv = *(*int32)(unsafe.Add(a, uint32((Bu^f9)&255<<2)+uint32(_consts[59])))
	bq = Bv ^ int32(uint32(f9)>>8)
f:
	mz = bq ^ -1
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mz
	goto cN
cV:
	mz = 0
	goto c0
cW:
	if ab&3 == 0 {
		bZ = ab
		cx = aX
		cy = d3
		goto p
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z7 = *(*int32)(unsafe.Add(a, uint32((z6^d3)&255<<2)+uint32(_consts[59])))
	fR = z7 ^ int32(uint32(d3)>>8)
	lA = 1
	lB = aX - lA
	fS = 0
	lC = ab + lA
	if base.B2i32(lB == fS)|base.B2i32(lC&3 == fS) == fS {
		goto c1
	}
	bZ = lC
	cx = lB
	cy = fR
p:
	fZ = base.I32_div_u_s(cx, int32(20))
	lI = fZ - 1
	if lI == 0 {
		goto c2
	}
	b0 = bZ
	lJ = cy
	lK = 0
	lL = lI
	lM = bY
	lN = bY
	lO = bY
c3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b0)))
	d4 = Ae ^ lJ
	c3 = 22
	S = 1020
	Af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c3)%32))&S)+uint32(_consts[60])))
	c4 = 14
	Ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c4)%32))&S)+uint32(_consts[61])))
	c5 = 6
	Ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c5)%32))&S)+uint32(_consts[62])))
	c6 = 255
	c7 = 2
	Ai = *(*int32)(unsafe.Add(a, uint32(d4&c6<<(uint(c7)%32))+uint32(_consts[63])))
	lP = Af ^ (Ag ^ (Ah ^ Ai))
	Aj = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	d5 = Aj ^ lM
	Ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c3)%32))&S)+uint32(_consts[60])))
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[61])))
	Am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[62])))
	An = *(*int32)(unsafe.Add(a, uint32(d5&c6<<(uint(c7)%32))+uint32(_consts[63])))
	lQ = Ak ^ (Al ^ (Am ^ An))
	Ao = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	d6 = Ao ^ lN
	Ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c3)%32))&S)+uint32(_consts[60])))
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[61])))
	Ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[62])))
	As = *(*int32)(unsafe.Add(a, uint32(d6&c6<<(uint(c7)%32))+uint32(_consts[63])))
	lR = Ap ^ (Aq ^ (Ar ^ As))
	At = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	d7 = At ^ lK
	Au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c3)%32))&S)+uint32(_consts[60])))
	Av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[61])))
	Aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[62])))
	Ax = *(*int32)(unsafe.Add(a, uint32(d7&c6<<(uint(c7)%32))+uint32(_consts[63])))
	lS = Au ^ (Av ^ (Aw ^ Ax))
	Ay = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	d8 = Ay ^ lO
	Az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c3)%32))&S)+uint32(_consts[60])))
	AA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[61])))
	AB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[62])))
	AC = *(*int32)(unsafe.Add(a, uint32(d8&c6<<(uint(c7)%32))+uint32(_consts[63])))
	lT = Az ^ (AA ^ (AB ^ AC))
	lU = lL - 1
	if lU != 0 {
		b0 = b0 + 20
		lJ = lP
		lK = lS
		lL = lU
		lM = lQ
		lN = lR
		lO = lT
		goto c3
	}
	lV = 20
	b1 = bZ + fZ*lV - lV
	lW = lP
	lX = lS
	lY = lQ
	lZ = lR
	l2 = lT
c4:
	AD = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	AF = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(b1)))
	l3 = AH ^ lW
	w = 8
	x = 255
	y = 2
	AI = *(*int32)(unsafe.Add(a, uint32(l3&x<<(uint(y)%32))+uint32(_consts[59])))
	l4 = int32(uint32(l3)>>(uint(w)%32)) ^ AI
	AJ = *(*int32)(unsafe.Add(a, uint32(l4&x<<(uint(y)%32))+uint32(_consts[59])))
	l5 = int32(uint32(l4)>>(uint(w)%32)) ^ AJ
	AK = *(*int32)(unsafe.Add(a, uint32(l5&x<<(uint(y)%32))+uint32(_consts[59])))
	l6 = int32(uint32(l5)>>(uint(w)%32)) ^ AK
	AL = *(*int32)(unsafe.Add(a, uint32(l6&x<<(uint(y)%32))+uint32(_consts[59])))
	l7 = AG ^ (AL ^ l2) ^ int32(uint32(l6)>>(uint(w)%32))
	AM = *(*int32)(unsafe.Add(a, uint32(l7&x<<(uint(y)%32))+uint32(_consts[59])))
	l8 = int32(uint32(l7)>>(uint(w)%32)) ^ AM
	AN = *(*int32)(unsafe.Add(a, uint32(l8&x<<(uint(y)%32))+uint32(_consts[59])))
	l9 = int32(uint32(l8)>>(uint(w)%32)) ^ AN
	AO = *(*int32)(unsafe.Add(a, uint32(l9&x<<(uint(y)%32))+uint32(_consts[59])))
	ma = int32(uint32(l9)>>(uint(w)%32)) ^ AO
	AP = *(*int32)(unsafe.Add(a, uint32(ma&x<<(uint(y)%32))+uint32(_consts[59])))
	mb = AF ^ (AP ^ lX) ^ int32(uint32(ma)>>(uint(w)%32))
	AQ = *(*int32)(unsafe.Add(a, uint32(mb&x<<(uint(y)%32))+uint32(_consts[59])))
	mc = int32(uint32(mb)>>(uint(w)%32)) ^ AQ
	AR = *(*int32)(unsafe.Add(a, uint32(mc&x<<(uint(y)%32))+uint32(_consts[59])))
	md = int32(uint32(mc)>>(uint(w)%32)) ^ AR
	AS = *(*int32)(unsafe.Add(a, uint32(md&x<<(uint(y)%32))+uint32(_consts[59])))
	me = int32(uint32(md)>>(uint(w)%32)) ^ AS
	AT = *(*int32)(unsafe.Add(a, uint32(me&x<<(uint(y)%32))+uint32(_consts[59])))
	mf = AE ^ (AT ^ lZ) ^ int32(uint32(me)>>(uint(w)%32))
	AU = *(*int32)(unsafe.Add(a, uint32(mf&x<<(uint(y)%32))+uint32(_consts[59])))
	mg = int32(uint32(mf)>>(uint(w)%32)) ^ AU
	AV = *(*int32)(unsafe.Add(a, uint32(mg&x<<(uint(y)%32))+uint32(_consts[59])))
	mh = int32(uint32(mg)>>(uint(w)%32)) ^ AV
	AW = *(*int32)(unsafe.Add(a, uint32(mh&x<<(uint(y)%32))+uint32(_consts[59])))
	mi = int32(uint32(mh)>>(uint(w)%32)) ^ AW
	AX = *(*int32)(unsafe.Add(a, uint32(mi&x<<(uint(y)%32))+uint32(_consts[59])))
	mj = AD ^ (AX ^ lY) ^ int32(uint32(mi)>>(uint(w)%32))
	AY = *(*int32)(unsafe.Add(a, uint32(mj&x<<(uint(y)%32))+uint32(_consts[59])))
	mk = int32(uint32(mj)>>(uint(w)%32)) ^ AY
	AZ = *(*int32)(unsafe.Add(a, uint32(mk&x<<(uint(y)%32))+uint32(_consts[59])))
	ml = int32(uint32(mk)>>(uint(w)%32)) ^ AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(ml&x<<(uint(y)%32))+uint32(_consts[59])))
	mm = int32(uint32(ml)>>(uint(w)%32)) ^ A0
	A1 = *(*int32)(unsafe.Add(a, uint32(mm&x<<(uint(y)%32))+uint32(_consts[59])))
	f0 = b1 + 20
	d9 = cx + fZ*-20
	f1 = int32(uint32(mm)>>(uint(w)%32)) ^ A1
	goto cX
c1:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fT = 2
	z9 = *(*int32)(unsafe.Add(a, uint32((z8^fR)&255<<(uint(fT)%32))+uint32(_consts[59])))
	fU = z9 ^ int32(uint32(fR)>>8)
	lD = aX - fT
	fV = 0
	lE = ab + fT
	if base.B2i32(lD == fV)|base.B2i32(lE&3 == fV) != fV {
		bZ = lE
		cx = lD
		cy = fU
		goto p
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	Ab = *(*int32)(unsafe.Add(a, uint32((Aa^fU)&255<<2)+uint32(_consts[59])))
	fW = Ab ^ int32(uint32(fU)>>8)
	fX = 3
	lF = aX - fX
	fY = 0
	lG = ab + fX
	if base.B2i32(lF == fY)|base.B2i32(lG&fX == fY) != fY {
		bZ = lG
		cx = lF
		cy = fW
		goto p
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	Ad = *(*int32)(unsafe.Add(a, uint32((Ac^fW)&255<<2)+uint32(_consts[59])))
	lH = 4
	bZ = ab + lH
	cx = aX - lH
	cy = Ad ^ int32(uint32(fW)>>8)
	goto p
c2:
	b1 = bZ
	lW = cy
	lX = 0
	lY = bY
	lZ = bY
	l2 = bY
	goto c4
cY:
	at = f0
	mn = d9
	f2 = f1
c5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bn = 255
	aY = 2
	A3 = *(*int32)(unsafe.Add(a, uint32((A2^f2)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	au = 8
	mo = A3 ^ int32(uint32(f2)>>(uint(au)%32))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	A5 = *(*int32)(unsafe.Add(a, uint32((A4^mo)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mp = int32(uint32(mo)>>(uint(au)%32)) ^ A5
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+aY))))
	A7 = *(*int32)(unsafe.Add(a, uint32((A6^mp)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mq = int32(uint32(mp)>>(uint(au)%32)) ^ A7
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	A9 = *(*int32)(unsafe.Add(a, uint32((A8^mq)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mr = int32(uint32(mq)>>(uint(au)%32)) ^ A9
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	Bb = *(*int32)(unsafe.Add(a, uint32((Ba^mr)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	ms = int32(uint32(mr)>>(uint(au)%32)) ^ Bb
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	Bd = *(*int32)(unsafe.Add(a, uint32((Bc^ms)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mt = int32(uint32(ms)>>(uint(au)%32)) ^ Bd
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	Bf = *(*int32)(unsafe.Add(a, uint32((Be^mt)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mu = int32(uint32(mt)>>(uint(au)%32)) ^ Bf
	mv = 7
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(at+mv))))
	Bh = *(*int32)(unsafe.Add(a, uint32((Bg^mu)&bn<<(uint(aY)%32))+uint32(_consts[59])))
	mw = int32(uint32(mu)>>(uint(au)%32)) ^ Bh
	mx = at + au
	f3 = mn - au
	if uint32(mv) < uint32(f3) {
		at = mx
		mn = f3
		f2 = mw
		goto c5
	}
	bo = mx
	bp = f3
	ea = mw
	goto cZ
cO:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mC = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mB + mC
	Bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	By = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(mB+Bx))) = uint8(By)
	mD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mD + mC
	Bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(mD+Bz))) = uint8(BA)
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))) = uint16(mE)
	mG = mE
	goto cQ
cR:
	av = mH
	goto cS
cT:
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	BG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, BF, BG, av)
	goto cU
ch:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, BQ+c8, mM+mN, eb)
	goto ci
cj:
	BU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = BV + c8
	b2 = gb - c8
	b3 = 0
	if ac == b3 {
		goto c6
	}
	ec = BU ^ -1
	if 23 <= uint32(b2) {
		goto c7
	}
	gl = ac
	ei = b2
	gm = ec
c8:
	if 8 <= uint32(ei) {
		goto c9
	}
	bs = gl
	bt = ei
	ej = gm
da:
	if bt == 0 {
		bu = ej
		goto g
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	C9 = *(*int32)(unsafe.Add(a, uint32((C8^ej)&255<<2)+uint32(_consts[59])))
	gq = C9 ^ int32(uint32(ej)>>8)
	if bt == 1 {
		bu = gq
		goto g
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	nL = 2
	Db = *(*int32)(unsafe.Add(a, uint32((Da^gq)&255<<(uint(nL)%32))+uint32(_consts[59])))
	gr = Db ^ int32(uint32(gq)>>8)
	if bt == nL {
		bu = gr
		goto g
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	Dd = *(*int32)(unsafe.Add(a, uint32((Dc^gr)&255<<2)+uint32(_consts[59])))
	gs = Dd ^ int32(uint32(gr)>>8)
	if bt == 3 {
		bu = gs
		goto g
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	Df = *(*int32)(unsafe.Add(a, uint32((De^gs)&255<<2)+uint32(_consts[59])))
	gt = Df ^ int32(uint32(gs)>>8)
	if bt == 4 {
		bu = gt
		goto g
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	Dh = *(*int32)(unsafe.Add(a, uint32((Dg^gt)&255<<2)+uint32(_consts[59])))
	gu = Dh ^ int32(uint32(gt)>>8)
	if bt == 5 {
		bu = gu
		goto g
	}
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	Dj = *(*int32)(unsafe.Add(a, uint32((Di^gu)&255<<2)+uint32(_consts[59])))
	gv = Dj ^ int32(uint32(gu)>>8)
	if bt == 6 {
		bu = gv
		goto g
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+6)))
	Dl = *(*int32)(unsafe.Add(a, uint32((Dk^gv)&255<<2)+uint32(_consts[59])))
	bu = Dl ^ int32(uint32(gv)>>8)
g:
	nM = bu ^ -1
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = nM
	goto ck
c6:
	nM = 0
	goto db
c7:
	if ac&3 == 0 {
		b4 = ac
		cz = b2
		cA = ec
		goto q
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	BX = *(*int32)(unsafe.Add(a, uint32((BW^ec)&255<<2)+uint32(_consts[59])))
	gc = BX ^ int32(uint32(ec)>>8)
	mP = 1
	mQ = b2 - mP
	gd = 0
	mR = ac + mP
	if base.B2i32(mQ == gd)|base.B2i32(mR&3 == gd) == gd {
		goto dc
	}
	b4 = mR
	cz = mQ
	cA = gc
q:
	gk = base.I32_div_u_s(cz, int32(20))
	mX = gk - 1
	if mX == 0 {
		goto dd
	}
	b5 = b4
	mY = cA
	mZ = 0
	m0 = mX
	m1 = b3
	m2 = b3
	m3 = b3
de:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ed = B4 ^ mY
	c9 = 22
	T = 1020
	B5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c9)%32))&T)+uint32(_consts[60])))
	da = 14
	B6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(da)%32))&T)+uint32(_consts[61])))
	db = 6
	B7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(db)%32))&T)+uint32(_consts[62])))
	dc = 255
	dd = 2
	B8 = *(*int32)(unsafe.Add(a, uint32(ed&dc<<(uint(dd)%32))+uint32(_consts[63])))
	m4 = B5 ^ (B6 ^ (B7 ^ B8))
	B9 = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	ee = B9 ^ m1
	Ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(c9)%32))&T)+uint32(_consts[60])))
	Cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[61])))
	Cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[62])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee&dc<<(uint(dd)%32))+uint32(_consts[63])))
	m5 = Ca ^ (Cb ^ (Cc ^ Cd))
	Ce = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ef = Ce ^ m2
	Cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(c9)%32))&T)+uint32(_consts[60])))
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[61])))
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[62])))
	Ci = *(*int32)(unsafe.Add(a, uint32(ef&dc<<(uint(dd)%32))+uint32(_consts[63])))
	m6 = Cf ^ (Cg ^ (Ch ^ Ci))
	Cj = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	eg = Cj ^ mZ
	Ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(c9)%32))&T)+uint32(_consts[60])))
	Cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[61])))
	Cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[62])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eg&dc<<(uint(dd)%32))+uint32(_consts[63])))
	m7 = Ck ^ (Cl ^ (Cm ^ Cn))
	Co = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	eh = Co ^ m3
	Cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(c9)%32))&T)+uint32(_consts[60])))
	Cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[61])))
	Cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[62])))
	Cs = *(*int32)(unsafe.Add(a, uint32(eh&dc<<(uint(dd)%32))+uint32(_consts[63])))
	m8 = Cp ^ (Cq ^ (Cr ^ Cs))
	m9 = m0 - 1
	if m9 != 0 {
		b5 = b5 + 20
		mY = m4
		mZ = m7
		m0 = m9
		m1 = m5
		m2 = m6
		m3 = m8
		goto de
	}
	na = 20
	b6 = b4 + gk*na - na
	nb = m4
	nc = m7
	nd = m5
	ne = m6
	nf = m8
df:
	Ct = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	Cu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Cv = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Cx = *(*int32)(unsafe.Add(a, uint32(b6)))
	ng = Cx ^ nb
	z = 8
	A = 255
	B = 2
	Cy = *(*int32)(unsafe.Add(a, uint32(ng&A<<(uint(B)%32))+uint32(_consts[59])))
	nh = int32(uint32(ng)>>(uint(z)%32)) ^ Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(nh&A<<(uint(B)%32))+uint32(_consts[59])))
	ni = int32(uint32(nh)>>(uint(z)%32)) ^ Cz
	CA = *(*int32)(unsafe.Add(a, uint32(ni&A<<(uint(B)%32))+uint32(_consts[59])))
	nj = int32(uint32(ni)>>(uint(z)%32)) ^ CA
	CB = *(*int32)(unsafe.Add(a, uint32(nj&A<<(uint(B)%32))+uint32(_consts[59])))
	nk = Cw ^ (CB ^ nf) ^ int32(uint32(nj)>>(uint(z)%32))
	CC = *(*int32)(unsafe.Add(a, uint32(nk&A<<(uint(B)%32))+uint32(_consts[59])))
	nl = int32(uint32(nk)>>(uint(z)%32)) ^ CC
	CD = *(*int32)(unsafe.Add(a, uint32(nl&A<<(uint(B)%32))+uint32(_consts[59])))
	nm = int32(uint32(nl)>>(uint(z)%32)) ^ CD
	CE = *(*int32)(unsafe.Add(a, uint32(nm&A<<(uint(B)%32))+uint32(_consts[59])))
	nn = int32(uint32(nm)>>(uint(z)%32)) ^ CE
	CF = *(*int32)(unsafe.Add(a, uint32(nn&A<<(uint(B)%32))+uint32(_consts[59])))
	no = Cv ^ (CF ^ nc) ^ int32(uint32(nn)>>(uint(z)%32))
	CG = *(*int32)(unsafe.Add(a, uint32(no&A<<(uint(B)%32))+uint32(_consts[59])))
	np = int32(uint32(no)>>(uint(z)%32)) ^ CG
	CH = *(*int32)(unsafe.Add(a, uint32(np&A<<(uint(B)%32))+uint32(_consts[59])))
	nq = int32(uint32(np)>>(uint(z)%32)) ^ CH
	CI = *(*int32)(unsafe.Add(a, uint32(nq&A<<(uint(B)%32))+uint32(_consts[59])))
	nr = int32(uint32(nq)>>(uint(z)%32)) ^ CI
	CJ = *(*int32)(unsafe.Add(a, uint32(nr&A<<(uint(B)%32))+uint32(_consts[59])))
	ns = Cu ^ (CJ ^ ne) ^ int32(uint32(nr)>>(uint(z)%32))
	CK = *(*int32)(unsafe.Add(a, uint32(ns&A<<(uint(B)%32))+uint32(_consts[59])))
	nt = int32(uint32(ns)>>(uint(z)%32)) ^ CK
	CL = *(*int32)(unsafe.Add(a, uint32(nt&A<<(uint(B)%32))+uint32(_consts[59])))
	nu = int32(uint32(nt)>>(uint(z)%32)) ^ CL
	CM = *(*int32)(unsafe.Add(a, uint32(nu&A<<(uint(B)%32))+uint32(_consts[59])))
	nv = int32(uint32(nu)>>(uint(z)%32)) ^ CM
	CN = *(*int32)(unsafe.Add(a, uint32(nv&A<<(uint(B)%32))+uint32(_consts[59])))
	nw = Ct ^ (CN ^ nd) ^ int32(uint32(nv)>>(uint(z)%32))
	CO = *(*int32)(unsafe.Add(a, uint32(nw&A<<(uint(B)%32))+uint32(_consts[59])))
	nx = int32(uint32(nw)>>(uint(z)%32)) ^ CO
	CP = *(*int32)(unsafe.Add(a, uint32(nx&A<<(uint(B)%32))+uint32(_consts[59])))
	ny = int32(uint32(nx)>>(uint(z)%32)) ^ CP
	CQ = *(*int32)(unsafe.Add(a, uint32(ny&A<<(uint(B)%32))+uint32(_consts[59])))
	nz = int32(uint32(ny)>>(uint(z)%32)) ^ CQ
	CR = *(*int32)(unsafe.Add(a, uint32(nz&A<<(uint(B)%32))+uint32(_consts[59])))
	gl = b6 + 20
	ei = cz + gk*-20
	gm = int32(uint32(nz)>>(uint(z)%32)) ^ CR
	goto c8
dc:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	ge = 2
	BZ = *(*int32)(unsafe.Add(a, uint32((BY^gc)&255<<(uint(ge)%32))+uint32(_consts[59])))
	gf = BZ ^ int32(uint32(gc)>>8)
	mS = b2 - ge
	gg = 0
	mT = ac + ge
	if base.B2i32(mS == gg)|base.B2i32(mT&3 == gg) != gg {
		b4 = mT
		cz = mS
		cA = gf
		goto q
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	B1 = *(*int32)(unsafe.Add(a, uint32((B0^gf)&255<<2)+uint32(_consts[59])))
	gh = B1 ^ int32(uint32(gf)>>8)
	gi = 3
	mU = b2 - gi
	gj = 0
	mV = ac + gi
	if base.B2i32(mU == gj)|base.B2i32(mV&gi == gj) != gj {
		b4 = mV
		cz = mU
		cA = gh
		goto q
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	B3 = *(*int32)(unsafe.Add(a, uint32((B2^gh)&255<<2)+uint32(_consts[59])))
	mW = 4
	b4 = ac + mW
	cz = b2 - mW
	cA = B3 ^ int32(uint32(gh)>>8)
	goto q
dd:
	b6 = b4
	nb = cA
	nc = 0
	nd = b3
	ne = b3
	nf = b3
	goto df
c9:
	aw = gl
	nA = ei
	gn = gm
dg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	br = 255
	aZ = 2
	CT = *(*int32)(unsafe.Add(a, uint32((CS^gn)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	ax = 8
	nB = CT ^ int32(uint32(gn)>>(uint(ax)%32))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	CV = *(*int32)(unsafe.Add(a, uint32((CU^nB)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nC = int32(uint32(nB)>>(uint(ax)%32)) ^ CV
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+aZ))))
	CX = *(*int32)(unsafe.Add(a, uint32((CW^nC)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nD = int32(uint32(nC)>>(uint(ax)%32)) ^ CX
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	CZ = *(*int32)(unsafe.Add(a, uint32((CY^nD)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nE = int32(uint32(nD)>>(uint(ax)%32)) ^ CZ
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	C1 = *(*int32)(unsafe.Add(a, uint32((C0^nE)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nF = int32(uint32(nE)>>(uint(ax)%32)) ^ C1
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	C3 = *(*int32)(unsafe.Add(a, uint32((C2^nF)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nG = int32(uint32(nF)>>(uint(ax)%32)) ^ C3
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	C5 = *(*int32)(unsafe.Add(a, uint32((C4^nG)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nH = int32(uint32(nG)>>(uint(ax)%32)) ^ C5
	nI = 7
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+nI))))
	C7 = *(*int32)(unsafe.Add(a, uint32((C6^nH)&br<<(uint(aZ)%32))+uint32(_consts[59])))
	nJ = int32(uint32(nH)>>(uint(ax)%32)) ^ C7
	nK = aw + ax
	gp = nA - ax
	if uint32(nI) < uint32(gp) {
		aw = nK
		nA = gp
		gn = nJ
		goto dg
	}
	bs = nK
	bt = gp
	ej = nJ
	goto da
bw:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = Do
dh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ek == Dp {
		goto di
	}
	gP = ek
	dk = de
	oY = nN
dj:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oZ + o0
	Fa = *(*int32)(unsafe.Add(a, uint32(oY)+28))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ+Fa))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + o0
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Fb+gP))) = uint8(o1)
	if o1 != 0 {
		de = dk
		goto dh
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+44))
	if Fd == 0 {
		goto Y
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o2) <= uint32(dk) {
		goto Y
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = Ff + dk
	cc = o2 - dk
	cd = 0
	if ae == cd {
		goto dk
	}
	et = Fe ^ -1
	if 23 <= uint32(cc) {
		goto dl
	}
	gZ = ae
	ez = cc
	g0 = et
dm:
	if 8 <= uint32(ez) {
		goto dn
	}
	bA = gZ
	bB = ez
	eA = g0
do:
	if bB == 0 {
		bC = eA
		goto h
	}
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	Gt = *(*int32)(unsafe.Add(a, uint32((Gs^eA)&255<<2)+uint32(_consts[59])))
	g3 = Gt ^ int32(uint32(eA)>>8)
	if bB == 1 {
		bC = g3
		goto h
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	pZ = 2
	Gv = *(*int32)(unsafe.Add(a, uint32((Gu^g3)&255<<(uint(pZ)%32))+uint32(_consts[59])))
	g4 = Gv ^ int32(uint32(g3)>>8)
	if bB == pZ {
		bC = g4
		goto h
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	Gx = *(*int32)(unsafe.Add(a, uint32((Gw^g4)&255<<2)+uint32(_consts[59])))
	g5 = Gx ^ int32(uint32(g4)>>8)
	if bB == 3 {
		bC = g5
		goto h
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	Gz = *(*int32)(unsafe.Add(a, uint32((Gy^g5)&255<<2)+uint32(_consts[59])))
	g6 = Gz ^ int32(uint32(g5)>>8)
	if bB == 4 {
		bC = g6
		goto h
	}
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	GB = *(*int32)(unsafe.Add(a, uint32((GA^g6)&255<<2)+uint32(_consts[59])))
	g7 = GB ^ int32(uint32(g6)>>8)
	if bB == 5 {
		bC = g7
		goto h
	}
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	GD = *(*int32)(unsafe.Add(a, uint32((GC^g7)&255<<2)+uint32(_consts[59])))
	g8 = GD ^ int32(uint32(g7)>>8)
	if bB == 6 {
		bC = g8
		goto h
	}
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	GF = *(*int32)(unsafe.Add(a, uint32((GE^g8)&255<<2)+uint32(_consts[59])))
	bC = GF ^ int32(uint32(g8)>>8)
h:
	p0 = bC ^ -1
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bx
di:
	Dq = *(*int32)(unsafe.Add(a, uint32(nN)+44))
	nO = 0
	if base.B2i32(Dq == nO)|base.B2i32(uint32(ek) <= uint32(de)) == nO {
		goto dq
	}
dr:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if oN == 16 {
		goto ds
	}
	if oN < 8 {
		goto dt
	}
	oS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oS + 1
	EX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(oS+EX))) = uint8(EY)
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = uint16(EZ)
	E0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	oT = E0 - 8
du:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))) = oT
dt:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(oU) < uint32(oV) {
		goto dv
	}
	aA = oV
dw:
	if aA == 0 {
		goto Z
	}
	if aA != 0 {
		goto dx
	}
dy:
	E3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E3 + aA
	E4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E4 + aA
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E5 + aA
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E6 - aA
	oW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oW - aA
	if aA != oW {
		goto Z
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E7
Z:
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E8 != 0 {
		ak = b
		goto b
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oX = 0
	gP = oX
	dk = oX
	oY = E9
	goto dj
dq:
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Ds + de
	b7 = ek - de
	b8 = 0
	if ad == b8 {
		goto dz
	}
	el = Dr ^ -1
	if 23 <= uint32(b7) {
		goto dA
	}
	gF = ad
	er = b7
	gG = el
dB:
	if 8 <= uint32(er) {
		goto dC
	}
	bw = gF
	bx = er
	es = gG
dD:
	if bx == 0 {
		by = es
		goto i
	}
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	EG = *(*int32)(unsafe.Add(a, uint32((EF^es)&255<<2)+uint32(_consts[59])))
	gJ = EG ^ int32(uint32(es)>>8)
	if bx == 1 {
		by = gJ
		goto i
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	oL = 2
	EI = *(*int32)(unsafe.Add(a, uint32((EH^gJ)&255<<(uint(oL)%32))+uint32(_consts[59])))
	gK = EI ^ int32(uint32(gJ)>>8)
	if bx == oL {
		by = gK
		goto i
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	EK = *(*int32)(unsafe.Add(a, uint32((EJ^gK)&255<<2)+uint32(_consts[59])))
	gL = EK ^ int32(uint32(gK)>>8)
	if bx == 3 {
		by = gL
		goto i
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+3)))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^gL)&255<<2)+uint32(_consts[59])))
	gM = EM ^ int32(uint32(gL)>>8)
	if bx == 4 {
		by = gM
		goto i
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	EO = *(*int32)(unsafe.Add(a, uint32((EN^gM)&255<<2)+uint32(_consts[59])))
	gN = EO ^ int32(uint32(gM)>>8)
	if bx == 5 {
		by = gN
		goto i
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+5)))
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^gN)&255<<2)+uint32(_consts[59])))
	gO = EQ ^ int32(uint32(gN)>>8)
	if bx == 6 {
		by = gO
		goto i
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^gO)&255<<2)+uint32(_consts[59])))
	by = ES ^ int32(uint32(gO)>>8)
i:
	oM = by ^ -1
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = oM
	goto dr
dz:
	oM = 0
	goto dE
dA:
	if ad&3 == 0 {
		b9 = ad
		cB = b7
		cC = el
		goto r
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	Du = *(*int32)(unsafe.Add(a, uint32((Dt^el)&255<<2)+uint32(_consts[59])))
	gw = Du ^ int32(uint32(el)>>8)
	nP = 1
	nQ = b7 - nP
	gx = 0
	nR = ad + nP
	if base.B2i32(nQ == gx)|base.B2i32(nR&3 == gx) == gx {
		goto dF
	}
	b9 = nR
	cB = nQ
	cC = gw
r:
	gE = base.I32_div_u_s(cB, int32(20))
	nX = gE - 1
	if nX == 0 {
		goto dG
	}
	ca = b9
	nY = cC
	nZ = 0
	n0 = nX
	n1 = b8
	n2 = b8
	n3 = b8
dH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ca)))
	em = DB ^ nY
	df = 22
	U = 1020
	DC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(df)%32))&U)+uint32(_consts[60])))
	dg = 14
	DD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dg)%32))&U)+uint32(_consts[61])))
	dh = 6
	DE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dh)%32))&U)+uint32(_consts[62])))
	di = 255
	dj = 2
	DF = *(*int32)(unsafe.Add(a, uint32(em&di<<(uint(dj)%32))+uint32(_consts[63])))
	n4 = DC ^ (DD ^ (DE ^ DF))
	DG = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	en = DG ^ n1
	DH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(df)%32))&U)+uint32(_consts[60])))
	DI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[61])))
	DJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[62])))
	DK = *(*int32)(unsafe.Add(a, uint32(en&di<<(uint(dj)%32))+uint32(_consts[63])))
	n5 = DH ^ (DI ^ (DJ ^ DK))
	DL = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	eo = DL ^ n2
	DM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(df)%32))&U)+uint32(_consts[60])))
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[61])))
	DO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[62])))
	DP = *(*int32)(unsafe.Add(a, uint32(eo&di<<(uint(dj)%32))+uint32(_consts[63])))
	n6 = DM ^ (DN ^ (DO ^ DP))
	DQ = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	ep = DQ ^ nZ
	DR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(df)%32))&U)+uint32(_consts[60])))
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[61])))
	DT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[62])))
	DU = *(*int32)(unsafe.Add(a, uint32(ep&di<<(uint(dj)%32))+uint32(_consts[63])))
	n7 = DR ^ (DS ^ (DT ^ DU))
	DV = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	eq = DV ^ n3
	DW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(df)%32))&U)+uint32(_consts[60])))
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[61])))
	DY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[62])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eq&di<<(uint(dj)%32))+uint32(_consts[63])))
	n8 = DW ^ (DX ^ (DY ^ DZ))
	n9 = n0 - 1
	if n9 != 0 {
		ca = ca + 20
		nY = n4
		nZ = n7
		n0 = n9
		n1 = n5
		n2 = n6
		n3 = n8
		goto dH
	}
	oa = 20
	cb = b9 + gE*oa - oa
	ob = n4
	oc = n7
	od = n5
	oe = n6
	of = n8
dI:
	D0 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	D1 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	D2 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	D3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	D4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	og = D4 ^ ob
	C = 8
	D = 255
	E = 2
	D5 = *(*int32)(unsafe.Add(a, uint32(og&D<<(uint(E)%32))+uint32(_consts[59])))
	oh = int32(uint32(og)>>(uint(C)%32)) ^ D5
	D6 = *(*int32)(unsafe.Add(a, uint32(oh&D<<(uint(E)%32))+uint32(_consts[59])))
	oi = int32(uint32(oh)>>(uint(C)%32)) ^ D6
	D7 = *(*int32)(unsafe.Add(a, uint32(oi&D<<(uint(E)%32))+uint32(_consts[59])))
	oj = int32(uint32(oi)>>(uint(C)%32)) ^ D7
	D8 = *(*int32)(unsafe.Add(a, uint32(oj&D<<(uint(E)%32))+uint32(_consts[59])))
	ok = D3 ^ (D8 ^ of) ^ int32(uint32(oj)>>(uint(C)%32))
	D9 = *(*int32)(unsafe.Add(a, uint32(ok&D<<(uint(E)%32))+uint32(_consts[59])))
	ol = int32(uint32(ok)>>(uint(C)%32)) ^ D9
	Ea = *(*int32)(unsafe.Add(a, uint32(ol&D<<(uint(E)%32))+uint32(_consts[59])))
	om = int32(uint32(ol)>>(uint(C)%32)) ^ Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(om&D<<(uint(E)%32))+uint32(_consts[59])))
	on = int32(uint32(om)>>(uint(C)%32)) ^ Eb
	Ec = *(*int32)(unsafe.Add(a, uint32(on&D<<(uint(E)%32))+uint32(_consts[59])))
	oo = D2 ^ (Ec ^ oc) ^ int32(uint32(on)>>(uint(C)%32))
	Ed = *(*int32)(unsafe.Add(a, uint32(oo&D<<(uint(E)%32))+uint32(_consts[59])))
	op = int32(uint32(oo)>>(uint(C)%32)) ^ Ed
	Ee = *(*int32)(unsafe.Add(a, uint32(op&D<<(uint(E)%32))+uint32(_consts[59])))
	oq = int32(uint32(op)>>(uint(C)%32)) ^ Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(oq&D<<(uint(E)%32))+uint32(_consts[59])))
	or = int32(uint32(oq)>>(uint(C)%32)) ^ Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(or&D<<(uint(E)%32))+uint32(_consts[59])))
	os = D1 ^ (Eg ^ oe) ^ int32(uint32(or)>>(uint(C)%32))
	Eh = *(*int32)(unsafe.Add(a, uint32(os&D<<(uint(E)%32))+uint32(_consts[59])))
	ot = int32(uint32(os)>>(uint(C)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ot&D<<(uint(E)%32))+uint32(_consts[59])))
	ou = int32(uint32(ot)>>(uint(C)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(ou&D<<(uint(E)%32))+uint32(_consts[59])))
	ov = int32(uint32(ou)>>(uint(C)%32)) ^ Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(ov&D<<(uint(E)%32))+uint32(_consts[59])))
	ow = D0 ^ (Ek ^ od) ^ int32(uint32(ov)>>(uint(C)%32))
	El = *(*int32)(unsafe.Add(a, uint32(ow&D<<(uint(E)%32))+uint32(_consts[59])))
	ox = int32(uint32(ow)>>(uint(C)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(ox&D<<(uint(E)%32))+uint32(_consts[59])))
	oy = int32(uint32(ox)>>(uint(C)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(oy&D<<(uint(E)%32))+uint32(_consts[59])))
	oz = int32(uint32(oy)>>(uint(C)%32)) ^ En
	Eo = *(*int32)(unsafe.Add(a, uint32(oz&D<<(uint(E)%32))+uint32(_consts[59])))
	gF = cb + 20
	er = cB + gE*-20
	gG = int32(uint32(oz)>>(uint(C)%32)) ^ Eo
	goto dB
dF:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	gy = 2
	Dw = *(*int32)(unsafe.Add(a, uint32((Dv^gw)&255<<(uint(gy)%32))+uint32(_consts[59])))
	gz = Dw ^ int32(uint32(gw)>>8)
	nS = b7 - gy
	gA = 0
	nT = ad + gy
	if base.B2i32(nS == gA)|base.B2i32(nT&3 == gA) != gA {
		b9 = nT
		cB = nS
		cC = gz
		goto r
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	Dy = *(*int32)(unsafe.Add(a, uint32((Dx^gz)&255<<2)+uint32(_consts[59])))
	gB = Dy ^ int32(uint32(gz)>>8)
	gC = 3
	nU = b7 - gC
	gD = 0
	nV = ad + gC
	if base.B2i32(nU == gD)|base.B2i32(nV&gC == gD) != gD {
		b9 = nV
		cB = nU
		cC = gB
		goto r
	}
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	DA = *(*int32)(unsafe.Add(a, uint32((Dz^gB)&255<<2)+uint32(_consts[59])))
	nW = 4
	b9 = ad + nW
	cB = b7 - nW
	cC = DA ^ int32(uint32(gB)>>8)
	goto r
dG:
	cb = b9
	ob = cC
	oc = 0
	od = b8
	oe = b8
	of = b8
	goto dI
dC:
	ay = gF
	oA = er
	gH = gG
dJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bv = 255
	a0 = 2
	Eq = *(*int32)(unsafe.Add(a, uint32((Ep^gH)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	az = 8
	oB = Eq ^ int32(uint32(gH)>>(uint(az)%32))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	Es = *(*int32)(unsafe.Add(a, uint32((Er^oB)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oC = int32(uint32(oB)>>(uint(az)%32)) ^ Es
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(ay+a0))))
	Eu = *(*int32)(unsafe.Add(a, uint32((Et^oC)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oD = int32(uint32(oC)>>(uint(az)%32)) ^ Eu
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	Ew = *(*int32)(unsafe.Add(a, uint32((Ev^oD)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oE = int32(uint32(oD)>>(uint(az)%32)) ^ Ew
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(ay+4))))
	Ey = *(*int32)(unsafe.Add(a, uint32((Ex^oE)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oF = int32(uint32(oE)>>(uint(az)%32)) ^ Ey
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(ay+5))))
	EA = *(*int32)(unsafe.Add(a, uint32((Ez^oF)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oG = int32(uint32(oF)>>(uint(az)%32)) ^ EA
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+6))))
	EC = *(*int32)(unsafe.Add(a, uint32((EB^oG)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oH = int32(uint32(oG)>>(uint(az)%32)) ^ EC
	oI = 7
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(ay+oI))))
	EE = *(*int32)(unsafe.Add(a, uint32((ED^oH)&bv<<(uint(a0)%32))+uint32(_consts[59])))
	oJ = int32(uint32(oH)>>(uint(az)%32)) ^ EE
	oK = ay + az
	gI = oA - az
	if uint32(oI) < uint32(gI) {
		ay = oK
		oA = gI
		gH = oJ
		goto dJ
	}
	bw = oK
	bx = gI
	es = oJ
	goto dD
ds:
	oO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oO + oP
	ET = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(oO+ET))) = uint8(EU)
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oQ + oP
	EV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+EV))) = uint8(EW)
	oR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = uint16(oR)
	oT = oR
	goto du
dv:
	aA = oU
	goto dw
dx:
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, E1, E2, aA)
	goto dy
dk:
	p0 = 0
	goto dp
dl:
	if ae&3 == 0 {
		ce = ae
		cD = cc
		cE = et
		goto s
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fh = *(*int32)(unsafe.Add(a, uint32((Fg^et)&255<<2)+uint32(_consts[59])))
	gQ = Fh ^ int32(uint32(et)>>8)
	o3 = 1
	o4 = cc - o3
	gR = 0
	o5 = ae + o3
	if base.B2i32(o4 == gR)|base.B2i32(o5&3 == gR) == gR {
		goto dK
	}
	ce = o5
	cD = o4
	cE = gQ
s:
	gY = base.I32_div_u_s(cD, int32(20))
	pb = gY - 1
	if pb == 0 {
		goto dL
	}
	cf = ce
	pc = cE
	pd = 0
	pe = pb
	pf = cd
	pg = cd
	ph = cd
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(cf)))
	eu = Fo ^ pc
	dl = 22
	V = 1020
	Fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dl)%32))&V)+uint32(_consts[60])))
	dm = 14
	Fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dm)%32))&V)+uint32(_consts[61])))
	dn = 6
	Fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dn)%32))&V)+uint32(_consts[62])))
	do = 255
	dp = 2
	Fs = *(*int32)(unsafe.Add(a, uint32(eu&do<<(uint(dp)%32))+uint32(_consts[63])))
	pi = Fp ^ (Fq ^ (Fr ^ Fs))
	Ft = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	ev = Ft ^ pf
	Fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dl)%32))&V)+uint32(_consts[60])))
	Fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[61])))
	Fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[62])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ev&do<<(uint(dp)%32))+uint32(_consts[63])))
	pj = Fu ^ (Fv ^ (Fw ^ Fx))
	Fy = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ew = Fy ^ pg
	Fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dl)%32))&V)+uint32(_consts[60])))
	FA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[61])))
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[62])))
	FC = *(*int32)(unsafe.Add(a, uint32(ew&do<<(uint(dp)%32))+uint32(_consts[63])))
	pk = Fz ^ (FA ^ (FB ^ FC))
	FD = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	ex = FD ^ pd
	FE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dl)%32))&V)+uint32(_consts[60])))
	FF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[61])))
	FG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[62])))
	FH = *(*int32)(unsafe.Add(a, uint32(ex&do<<(uint(dp)%32))+uint32(_consts[63])))
	pl = FE ^ (FF ^ (FG ^ FH))
	FI = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	ey = FI ^ ph
	FJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dl)%32))&V)+uint32(_consts[60])))
	FK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[61])))
	FL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[62])))
	FM = *(*int32)(unsafe.Add(a, uint32(ey&do<<(uint(dp)%32))+uint32(_consts[63])))
	pm = FJ ^ (FK ^ (FL ^ FM))
	pn = pe - 1
	if pn != 0 {
		cf = cf + 20
		pc = pi
		pd = pl
		pe = pn
		pf = pj
		pg = pk
		ph = pm
		goto dM
	}
	po = 20
	cg = ce + gY*po - po
	pp = pi
	pq = pl
	pr = pj
	ps = pk
	pt = pm
dN:
	FN = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	FO = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	FP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(cg)))
	pu = FR ^ pp
	F = 8
	G = 255
	H = 2
	FS = *(*int32)(unsafe.Add(a, uint32(pu&G<<(uint(H)%32))+uint32(_consts[59])))
	pv = int32(uint32(pu)>>(uint(F)%32)) ^ FS
	FT = *(*int32)(unsafe.Add(a, uint32(pv&G<<(uint(H)%32))+uint32(_consts[59])))
	pw = int32(uint32(pv)>>(uint(F)%32)) ^ FT
	FU = *(*int32)(unsafe.Add(a, uint32(pw&G<<(uint(H)%32))+uint32(_consts[59])))
	px = int32(uint32(pw)>>(uint(F)%32)) ^ FU
	FV = *(*int32)(unsafe.Add(a, uint32(px&G<<(uint(H)%32))+uint32(_consts[59])))
	py = FQ ^ (FV ^ pt) ^ int32(uint32(px)>>(uint(F)%32))
	FW = *(*int32)(unsafe.Add(a, uint32(py&G<<(uint(H)%32))+uint32(_consts[59])))
	pz = int32(uint32(py)>>(uint(F)%32)) ^ FW
	FX = *(*int32)(unsafe.Add(a, uint32(pz&G<<(uint(H)%32))+uint32(_consts[59])))
	pA = int32(uint32(pz)>>(uint(F)%32)) ^ FX
	FY = *(*int32)(unsafe.Add(a, uint32(pA&G<<(uint(H)%32))+uint32(_consts[59])))
	pB = int32(uint32(pA)>>(uint(F)%32)) ^ FY
	FZ = *(*int32)(unsafe.Add(a, uint32(pB&G<<(uint(H)%32))+uint32(_consts[59])))
	pC = FP ^ (FZ ^ pq) ^ int32(uint32(pB)>>(uint(F)%32))
	F0 = *(*int32)(unsafe.Add(a, uint32(pC&G<<(uint(H)%32))+uint32(_consts[59])))
	pD = int32(uint32(pC)>>(uint(F)%32)) ^ F0
	F1 = *(*int32)(unsafe.Add(a, uint32(pD&G<<(uint(H)%32))+uint32(_consts[59])))
	pE = int32(uint32(pD)>>(uint(F)%32)) ^ F1
	F2 = *(*int32)(unsafe.Add(a, uint32(pE&G<<(uint(H)%32))+uint32(_consts[59])))
	pF = int32(uint32(pE)>>(uint(F)%32)) ^ F2
	F3 = *(*int32)(unsafe.Add(a, uint32(pF&G<<(uint(H)%32))+uint32(_consts[59])))
	pG = FO ^ (F3 ^ ps) ^ int32(uint32(pF)>>(uint(F)%32))
	F4 = *(*int32)(unsafe.Add(a, uint32(pG&G<<(uint(H)%32))+uint32(_consts[59])))
	pH = int32(uint32(pG)>>(uint(F)%32)) ^ F4
	F5 = *(*int32)(unsafe.Add(a, uint32(pH&G<<(uint(H)%32))+uint32(_consts[59])))
	pI = int32(uint32(pH)>>(uint(F)%32)) ^ F5
	F6 = *(*int32)(unsafe.Add(a, uint32(pI&G<<(uint(H)%32))+uint32(_consts[59])))
	pJ = int32(uint32(pI)>>(uint(F)%32)) ^ F6
	F7 = *(*int32)(unsafe.Add(a, uint32(pJ&G<<(uint(H)%32))+uint32(_consts[59])))
	pK = FN ^ (F7 ^ pr) ^ int32(uint32(pJ)>>(uint(F)%32))
	F8 = *(*int32)(unsafe.Add(a, uint32(pK&G<<(uint(H)%32))+uint32(_consts[59])))
	pL = int32(uint32(pK)>>(uint(F)%32)) ^ F8
	F9 = *(*int32)(unsafe.Add(a, uint32(pL&G<<(uint(H)%32))+uint32(_consts[59])))
	pM = int32(uint32(pL)>>(uint(F)%32)) ^ F9
	Ga = *(*int32)(unsafe.Add(a, uint32(pM&G<<(uint(H)%32))+uint32(_consts[59])))
	pN = int32(uint32(pM)>>(uint(F)%32)) ^ Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(pN&G<<(uint(H)%32))+uint32(_consts[59])))
	gZ = cg + 20
	ez = cD + gY*-20
	g0 = int32(uint32(pN)>>(uint(F)%32)) ^ Gb
	goto dm
dK:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	gS = 2
	Fj = *(*int32)(unsafe.Add(a, uint32((Fi^gQ)&255<<(uint(gS)%32))+uint32(_consts[59])))
	gT = Fj ^ int32(uint32(gQ)>>8)
	o6 = cc - gS
	gU = 0
	o7 = ae + gS
	if base.B2i32(o6 == gU)|base.B2i32(o7&3 == gU) != gU {
		ce = o7
		cD = o6
		cE = gT
		goto s
	}
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	Fl = *(*int32)(unsafe.Add(a, uint32((Fk^gT)&255<<2)+uint32(_consts[59])))
	gV = Fl ^ int32(uint32(gT)>>8)
	gW = 3
	o8 = cc - gW
	gX = 0
	o9 = ae + gW
	if base.B2i32(o8 == gX)|base.B2i32(o9&gW == gX) != gX {
		ce = o9
		cD = o8
		cE = gV
		goto s
	}
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	Fn = *(*int32)(unsafe.Add(a, uint32((Fm^gV)&255<<2)+uint32(_consts[59])))
	pa = 4
	ce = ae + pa
	cD = cc - pa
	cE = Fn ^ int32(uint32(gV)>>8)
	goto s
dL:
	cg = ce
	pp = cE
	pq = 0
	pr = cd
	ps = cd
	pt = cd
	goto dN
dn:
	aB = gZ
	pO = ez
	g1 = g0
dO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bz = 255
	a1 = 2
	Gd = *(*int32)(unsafe.Add(a, uint32((Gc^g1)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	aC = 8
	pP = Gd ^ int32(uint32(g1)>>(uint(aC)%32))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	Gf = *(*int32)(unsafe.Add(a, uint32((Ge^pP)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pQ = int32(uint32(pP)>>(uint(aC)%32)) ^ Gf
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+a1))))
	Gh = *(*int32)(unsafe.Add(a, uint32((Gg^pQ)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pR = int32(uint32(pQ)>>(uint(aC)%32)) ^ Gh
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^pR)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pS = int32(uint32(pR)>>(uint(aC)%32)) ^ Gj
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(aB+4))))
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^pS)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pT = int32(uint32(pS)>>(uint(aC)%32)) ^ Gl
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^pT)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pU = int32(uint32(pT)>>(uint(aC)%32)) ^ Gn
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(aB+6))))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^pU)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pV = int32(uint32(pU)>>(uint(aC)%32)) ^ Gp
	pW = 7
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(aB+pW))))
	Gr = *(*int32)(unsafe.Add(a, uint32((Gq^pV)&bz<<(uint(a1)%32))+uint32(_consts[59])))
	pX = int32(uint32(pV)>>(uint(aC)%32)) ^ Gr
	pY = aB + aC
	g2 = pO - aC
	if uint32(pW) < uint32(g2) {
		aB = pY
		pO = g2
		g1 = pX
		goto dO
	}
	bA = pY
	bB = g2
	eA = pX
	goto do
bo:
	GK = *(*int32)(unsafe.Add(a, uint32(p1)+44))
	p2 = 0
	if base.B2i32(GK == p2)|base.B2i32(uint32(eB) <= uint32(dq)) == p2 {
		goto dP
	}
dQ:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if q1 == 16 {
		goto dR
	}
	if q1 < 8 {
		goto dS
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q6 + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(q6+Ih))) = uint8(Ii)
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = uint16(Ij)
	Ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	q7 = Ik - 8
dT:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))) = q7
dS:
	q8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(q8) < uint32(q9) {
		goto dU
	}
	aF = q9
dV:
	if aF == 0 {
		goto aa
	}
	if aF != 0 {
		goto dW
	}
dX:
	In = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = In + aF
	Io = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Io + aF
	Ip = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ip + aF
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Iq - aF
	ra = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ra - aF
	if aF != ra {
		goto aa
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Ir
aa:
	Is = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Is != 0 {
		ak = b
		goto b
	}
	It = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rb = 0
	hs = rb
	dw = rb
	rc = It
	goto bp
dP:
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	GM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = GM + dq
	ch = eB - dq
	ci = 0
	if af == ci {
		goto dY
	}
	eC = GL ^ -1
	if 23 <= uint32(ch) {
		goto dZ
	}
	hi = af
	eI = ch
	hj = eC
d0:
	if 8 <= uint32(eI) {
		goto d1
	}
	bE = hi
	bF = eI
	eJ = hj
d2:
	if bF == 0 {
		bG = eJ
		goto j
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	H0 = *(*int32)(unsafe.Add(a, uint32((HZ^eJ)&255<<2)+uint32(_consts[59])))
	hm = H0 ^ int32(uint32(eJ)>>8)
	if bF == 1 {
		bG = hm
		goto j
	}
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	qZ = 2
	H2 = *(*int32)(unsafe.Add(a, uint32((H1^hm)&255<<(uint(qZ)%32))+uint32(_consts[59])))
	hn = H2 ^ int32(uint32(hm)>>8)
	if bF == qZ {
		bG = hn
		goto j
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	H4 = *(*int32)(unsafe.Add(a, uint32((H3^hn)&255<<2)+uint32(_consts[59])))
	ho = H4 ^ int32(uint32(hn)>>8)
	if bF == 3 {
		bG = ho
		goto j
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	H6 = *(*int32)(unsafe.Add(a, uint32((H5^ho)&255<<2)+uint32(_consts[59])))
	hp = H6 ^ int32(uint32(ho)>>8)
	if bF == 4 {
		bG = hp
		goto j
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	H8 = *(*int32)(unsafe.Add(a, uint32((H7^hp)&255<<2)+uint32(_consts[59])))
	hq = H8 ^ int32(uint32(hp)>>8)
	if bF == 5 {
		bG = hq
		goto j
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	Ia = *(*int32)(unsafe.Add(a, uint32((H9^hq)&255<<2)+uint32(_consts[59])))
	hr = Ia ^ int32(uint32(hq)>>8)
	if bF == 6 {
		bG = hr
		goto j
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+6)))
	Ic = *(*int32)(unsafe.Add(a, uint32((Ib^hr)&255<<2)+uint32(_consts[59])))
	bG = Ic ^ int32(uint32(hr)>>8)
j:
	q0 = bG ^ -1
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q0
	goto dQ
dY:
	q0 = 0
	goto d3
dZ:
	if af&3 == 0 {
		cj = af
		cF = ch
		cG = eC
		goto t
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	GO = *(*int32)(unsafe.Add(a, uint32((GN^eC)&255<<2)+uint32(_consts[59])))
	g9 = GO ^ int32(uint32(eC)>>8)
	p3 = 1
	p4 = ch - p3
	ha = 0
	p5 = af + p3
	if base.B2i32(p4 == ha)|base.B2i32(p5&3 == ha) == ha {
		goto d4
	}
	cj = p5
	cF = p4
	cG = g9
t:
	hh = base.I32_div_u_s(cF, int32(20))
	qb = hh - 1
	if qb == 0 {
		goto d5
	}
	ck = cj
	qc = cG
	qd = 0
	qe = qb
	qf = ci
	qg = ci
	qh = ci
d6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	GV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eD = GV ^ qc
	dr = 22
	W = 1020
	GW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dr)%32))&W)+uint32(_consts[60])))
	ds = 14
	GX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(ds)%32))&W)+uint32(_consts[61])))
	dt = 6
	GY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dt)%32))&W)+uint32(_consts[62])))
	du = 255
	dv = 2
	GZ = *(*int32)(unsafe.Add(a, uint32(eD&du<<(uint(dv)%32))+uint32(_consts[63])))
	qi = GW ^ (GX ^ (GY ^ GZ))
	G0 = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	eE = G0 ^ qf
	G1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dr)%32))&W)+uint32(_consts[60])))
	G2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[61])))
	G3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[62])))
	G4 = *(*int32)(unsafe.Add(a, uint32(eE&du<<(uint(dv)%32))+uint32(_consts[63])))
	qj = G1 ^ (G2 ^ (G3 ^ G4))
	G5 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	eF = G5 ^ qg
	G6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dr)%32))&W)+uint32(_consts[60])))
	G7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[61])))
	G8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[62])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eF&du<<(uint(dv)%32))+uint32(_consts[63])))
	qk = G6 ^ (G7 ^ (G8 ^ G9))
	Ha = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	eG = Ha ^ qd
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dr)%32))&W)+uint32(_consts[60])))
	Hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[61])))
	Hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[62])))
	He = *(*int32)(unsafe.Add(a, uint32(eG&du<<(uint(dv)%32))+uint32(_consts[63])))
	ql = Hb ^ (Hc ^ (Hd ^ He))
	Hf = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	eH = Hf ^ qh
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dr)%32))&W)+uint32(_consts[60])))
	Hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[61])))
	Hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[62])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eH&du<<(uint(dv)%32))+uint32(_consts[63])))
	qm = Hg ^ (Hh ^ (Hi ^ Hj))
	qn = qe - 1
	if qn != 0 {
		ck = ck + 20
		qc = qi
		qd = ql
		qe = qn
		qf = qj
		qg = qk
		qh = qm
		goto d6
	}
	qo = 20
	cl = cj + hh*qo - qo
	qp = qi
	qq = ql
	qr = qj
	qs = qk
	qt = qm
d7:
	Hk = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Hl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Hm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ho = *(*int32)(unsafe.Add(a, uint32(cl)))
	qu = Ho ^ qp
	I = 8
	J = 255
	K = 2
	Hp = *(*int32)(unsafe.Add(a, uint32(qu&J<<(uint(K)%32))+uint32(_consts[59])))
	qv = int32(uint32(qu)>>(uint(I)%32)) ^ Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(qv&J<<(uint(K)%32))+uint32(_consts[59])))
	qw = int32(uint32(qv)>>(uint(I)%32)) ^ Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(qw&J<<(uint(K)%32))+uint32(_consts[59])))
	qx = int32(uint32(qw)>>(uint(I)%32)) ^ Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(qx&J<<(uint(K)%32))+uint32(_consts[59])))
	qy = Hn ^ (Hs ^ qt) ^ int32(uint32(qx)>>(uint(I)%32))
	Ht = *(*int32)(unsafe.Add(a, uint32(qy&J<<(uint(K)%32))+uint32(_consts[59])))
	qz = int32(uint32(qy)>>(uint(I)%32)) ^ Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(qz&J<<(uint(K)%32))+uint32(_consts[59])))
	qA = int32(uint32(qz)>>(uint(I)%32)) ^ Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(qA&J<<(uint(K)%32))+uint32(_consts[59])))
	qB = int32(uint32(qA)>>(uint(I)%32)) ^ Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(qB&J<<(uint(K)%32))+uint32(_consts[59])))
	qC = Hm ^ (Hw ^ qq) ^ int32(uint32(qB)>>(uint(I)%32))
	Hx = *(*int32)(unsafe.Add(a, uint32(qC&J<<(uint(K)%32))+uint32(_consts[59])))
	qD = int32(uint32(qC)>>(uint(I)%32)) ^ Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(qD&J<<(uint(K)%32))+uint32(_consts[59])))
	qE = int32(uint32(qD)>>(uint(I)%32)) ^ Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(qE&J<<(uint(K)%32))+uint32(_consts[59])))
	qF = int32(uint32(qE)>>(uint(I)%32)) ^ Hz
	HA = *(*int32)(unsafe.Add(a, uint32(qF&J<<(uint(K)%32))+uint32(_consts[59])))
	qG = Hl ^ (HA ^ qs) ^ int32(uint32(qF)>>(uint(I)%32))
	HB = *(*int32)(unsafe.Add(a, uint32(qG&J<<(uint(K)%32))+uint32(_consts[59])))
	qH = int32(uint32(qG)>>(uint(I)%32)) ^ HB
	HC = *(*int32)(unsafe.Add(a, uint32(qH&J<<(uint(K)%32))+uint32(_consts[59])))
	qI = int32(uint32(qH)>>(uint(I)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qI&J<<(uint(K)%32))+uint32(_consts[59])))
	qJ = int32(uint32(qI)>>(uint(I)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qJ&J<<(uint(K)%32))+uint32(_consts[59])))
	qK = Hk ^ (HE ^ qr) ^ int32(uint32(qJ)>>(uint(I)%32))
	HF = *(*int32)(unsafe.Add(a, uint32(qK&J<<(uint(K)%32))+uint32(_consts[59])))
	qL = int32(uint32(qK)>>(uint(I)%32)) ^ HF
	HG = *(*int32)(unsafe.Add(a, uint32(qL&J<<(uint(K)%32))+uint32(_consts[59])))
	qM = int32(uint32(qL)>>(uint(I)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qM&J<<(uint(K)%32))+uint32(_consts[59])))
	qN = int32(uint32(qM)>>(uint(I)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(qN&J<<(uint(K)%32))+uint32(_consts[59])))
	hi = cl + 20
	eI = cF + hh*-20
	hj = int32(uint32(qN)>>(uint(I)%32)) ^ HI
	goto d0
d4:
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	hb = 2
	GQ = *(*int32)(unsafe.Add(a, uint32((GP^g9)&255<<(uint(hb)%32))+uint32(_consts[59])))
	hc = GQ ^ int32(uint32(g9)>>8)
	p6 = ch - hb
	hd = 0
	p7 = af + hb
	if base.B2i32(p6 == hd)|base.B2i32(p7&3 == hd) != hd {
		cj = p7
		cF = p6
		cG = hc
		goto t
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	GS = *(*int32)(unsafe.Add(a, uint32((GR^hc)&255<<2)+uint32(_consts[59])))
	he = GS ^ int32(uint32(hc)>>8)
	hf = 3
	p8 = ch - hf
	hg = 0
	p9 = af + hf
	if base.B2i32(p8 == hg)|base.B2i32(p9&hf == hg) != hg {
		cj = p9
		cF = p8
		cG = he
		goto t
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	GU = *(*int32)(unsafe.Add(a, uint32((GT^he)&255<<2)+uint32(_consts[59])))
	qa = 4
	cj = af + qa
	cF = ch - qa
	cG = GU ^ int32(uint32(he)>>8)
	goto t
d5:
	cl = cj
	qp = cG
	qq = 0
	qr = ci
	qs = ci
	qt = ci
	goto d7
d1:
	aD = hi
	qO = eI
	hk = hj
d8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bD = 255
	a2 = 2
	HK = *(*int32)(unsafe.Add(a, uint32((HJ^hk)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	aE = 8
	qP = HK ^ int32(uint32(hk)>>(uint(aE)%32))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	HM = *(*int32)(unsafe.Add(a, uint32((HL^qP)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qQ = int32(uint32(qP)>>(uint(aE)%32)) ^ HM
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(aD+a2))))
	HO = *(*int32)(unsafe.Add(a, uint32((HN^qQ)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qR = int32(uint32(qQ)>>(uint(aE)%32)) ^ HO
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(aD+3))))
	HQ = *(*int32)(unsafe.Add(a, uint32((HP^qR)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qS = int32(uint32(qR)>>(uint(aE)%32)) ^ HQ
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(aD+4))))
	HS = *(*int32)(unsafe.Add(a, uint32((HR^qS)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qT = int32(uint32(qS)>>(uint(aE)%32)) ^ HS
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	HU = *(*int32)(unsafe.Add(a, uint32((HT^qT)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qU = int32(uint32(qT)>>(uint(aE)%32)) ^ HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+6))))
	HW = *(*int32)(unsafe.Add(a, uint32((HV^qU)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qV = int32(uint32(qU)>>(uint(aE)%32)) ^ HW
	qW = 7
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(aD+qW))))
	HY = *(*int32)(unsafe.Add(a, uint32((HX^qV)&bD<<(uint(a2)%32))+uint32(_consts[59])))
	qX = int32(uint32(qV)>>(uint(aE)%32)) ^ HY
	qY = aD + aE
	hl = qO - aE
	if uint32(qW) < uint32(hl) {
		aD = qY
		qO = hl
		hk = qX
		goto d8
	}
	bE = qY
	bF = hl
	eJ = qX
	goto d2
dR:
	q2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q3 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q2 + q3
	Id = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+Id))) = uint8(Ie)
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q4 + q3
	If = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(q4+If))) = uint8(Ig)
	q5 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = uint16(q5)
	q7 = q5
	goto dT
dU:
	aF = q8
	goto dV
dW:
	Il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Im = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, Il, Im, aF)
	goto dX
bq:
	se = 0
	goto bv
br:
	if ag&3 == 0 {
		co = ag
		cH = cm
		cI = eK
		goto u
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	IB = *(*int32)(unsafe.Add(a, uint32((IA^eK)&255<<2)+uint32(_consts[59])))
	ht = IB ^ int32(uint32(eK)>>8)
	rh = 1
	ri = cm - rh
	hu = 0
	rj = ag + rh
	if base.B2i32(ri == hu)|base.B2i32(rj&3 == hu) == hu {
		goto d9
	}
	co = rj
	cH = ri
	cI = ht
u:
	hB = base.I32_div_u_s(cH, int32(20))
	rp = hB - 1
	if rp == 0 {
		goto ea
	}
	cp = co
	rq = cI
	rr = 0
	rs = rp
	rt = cn
	ru = cn
	rv = cn
eb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	II = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = II ^ rq
	dx = 22
	X = 1020
	IJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dx)%32))&X)+uint32(_consts[60])))
	dy = 14
	IK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dy)%32))&X)+uint32(_consts[61])))
	dz = 6
	IL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dz)%32))&X)+uint32(_consts[62])))
	dA = 255
	dB = 2
	IM = *(*int32)(unsafe.Add(a, uint32(eL&dA<<(uint(dB)%32))+uint32(_consts[63])))
	rw = IJ ^ (IK ^ (IL ^ IM))
	IN = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	eM = IN ^ rt
	IO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dx)%32))&X)+uint32(_consts[60])))
	IP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[61])))
	IQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[62])))
	IR = *(*int32)(unsafe.Add(a, uint32(eM&dA<<(uint(dB)%32))+uint32(_consts[63])))
	rx = IO ^ (IP ^ (IQ ^ IR))
	IS = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	eN = IS ^ ru
	IT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dx)%32))&X)+uint32(_consts[60])))
	IU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[61])))
	IV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[62])))
	IW = *(*int32)(unsafe.Add(a, uint32(eN&dA<<(uint(dB)%32))+uint32(_consts[63])))
	ry = IT ^ (IU ^ (IV ^ IW))
	IX = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	eO = IX ^ rr
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dx)%32))&X)+uint32(_consts[60])))
	IZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[61])))
	I0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[62])))
	I1 = *(*int32)(unsafe.Add(a, uint32(eO&dA<<(uint(dB)%32))+uint32(_consts[63])))
	rz = IY ^ (IZ ^ (I0 ^ I1))
	I2 = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	eP = I2 ^ rv
	I3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dx)%32))&X)+uint32(_consts[60])))
	I4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[61])))
	I5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[62])))
	I6 = *(*int32)(unsafe.Add(a, uint32(eP&dA<<(uint(dB)%32))+uint32(_consts[63])))
	rA = I3 ^ (I4 ^ (I5 ^ I6))
	rB = rs - 1
	if rB != 0 {
		cp = cp + 20
		rq = rw
		rr = rz
		rs = rB
		rt = rx
		ru = ry
		rv = rA
		goto eb
	}
	rC = 20
	cq = co + hB*rC - rC
	rD = rw
	rE = rz
	rF = rx
	rG = ry
	rH = rA
ec:
	I7 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	I8 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	I9 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Ja = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	rI = Jb ^ rD
	L = 8
	N = 255
	O = 2
	Jc = *(*int32)(unsafe.Add(a, uint32(rI&N<<(uint(O)%32))+uint32(_consts[59])))
	rJ = int32(uint32(rI)>>(uint(L)%32)) ^ Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(rJ&N<<(uint(O)%32))+uint32(_consts[59])))
	rK = int32(uint32(rJ)>>(uint(L)%32)) ^ Jd
	Je = *(*int32)(unsafe.Add(a, uint32(rK&N<<(uint(O)%32))+uint32(_consts[59])))
	rL = int32(uint32(rK)>>(uint(L)%32)) ^ Je
	Jf = *(*int32)(unsafe.Add(a, uint32(rL&N<<(uint(O)%32))+uint32(_consts[59])))
	rM = Ja ^ (Jf ^ rH) ^ int32(uint32(rL)>>(uint(L)%32))
	Jg = *(*int32)(unsafe.Add(a, uint32(rM&N<<(uint(O)%32))+uint32(_consts[59])))
	rN = int32(uint32(rM)>>(uint(L)%32)) ^ Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(rN&N<<(uint(O)%32))+uint32(_consts[59])))
	rO = int32(uint32(rN)>>(uint(L)%32)) ^ Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(rO&N<<(uint(O)%32))+uint32(_consts[59])))
	rP = int32(uint32(rO)>>(uint(L)%32)) ^ Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(rP&N<<(uint(O)%32))+uint32(_consts[59])))
	rQ = I9 ^ (Jj ^ rE) ^ int32(uint32(rP)>>(uint(L)%32))
	Jk = *(*int32)(unsafe.Add(a, uint32(rQ&N<<(uint(O)%32))+uint32(_consts[59])))
	rR = int32(uint32(rQ)>>(uint(L)%32)) ^ Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(rR&N<<(uint(O)%32))+uint32(_consts[59])))
	rS = int32(uint32(rR)>>(uint(L)%32)) ^ Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(rS&N<<(uint(O)%32))+uint32(_consts[59])))
	rT = int32(uint32(rS)>>(uint(L)%32)) ^ Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(rT&N<<(uint(O)%32))+uint32(_consts[59])))
	rU = I8 ^ (Jn ^ rG) ^ int32(uint32(rT)>>(uint(L)%32))
	Jo = *(*int32)(unsafe.Add(a, uint32(rU&N<<(uint(O)%32))+uint32(_consts[59])))
	rV = int32(uint32(rU)>>(uint(L)%32)) ^ Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(rV&N<<(uint(O)%32))+uint32(_consts[59])))
	rW = int32(uint32(rV)>>(uint(L)%32)) ^ Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(rW&N<<(uint(O)%32))+uint32(_consts[59])))
	rX = int32(uint32(rW)>>(uint(L)%32)) ^ Jq
	Jr = *(*int32)(unsafe.Add(a, uint32(rX&N<<(uint(O)%32))+uint32(_consts[59])))
	rY = I7 ^ (Jr ^ rF) ^ int32(uint32(rX)>>(uint(L)%32))
	Js = *(*int32)(unsafe.Add(a, uint32(rY&N<<(uint(O)%32))+uint32(_consts[59])))
	rZ = int32(uint32(rY)>>(uint(L)%32)) ^ Js
	Jt = *(*int32)(unsafe.Add(a, uint32(rZ&N<<(uint(O)%32))+uint32(_consts[59])))
	r0 = int32(uint32(rZ)>>(uint(L)%32)) ^ Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(r0&N<<(uint(O)%32))+uint32(_consts[59])))
	r1 = int32(uint32(r0)>>(uint(L)%32)) ^ Ju
	Jv = *(*int32)(unsafe.Add(a, uint32(r1&N<<(uint(O)%32))+uint32(_consts[59])))
	hC = cq + 20
	eQ = cH + hB*-20
	hD = int32(uint32(r1)>>(uint(L)%32)) ^ Jv
	goto bs
d9:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	hv = 2
	ID = *(*int32)(unsafe.Add(a, uint32((IC^ht)&255<<(uint(hv)%32))+uint32(_consts[59])))
	hw = ID ^ int32(uint32(ht)>>8)
	rk = cm - hv
	hx = 0
	rl = ag + hv
	if base.B2i32(rk == hx)|base.B2i32(rl&3 == hx) != hx {
		co = rl
		cH = rk
		cI = hw
		goto u
	}
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	IF = *(*int32)(unsafe.Add(a, uint32((IE^hw)&255<<2)+uint32(_consts[59])))
	hy = IF ^ int32(uint32(hw)>>8)
	hz = 3
	rm = cm - hz
	hA = 0
	rn = ag + hz
	if base.B2i32(rm == hA)|base.B2i32(rn&hz == hA) != hA {
		co = rn
		cH = rm
		cI = hy
		goto u
	}
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	IH = *(*int32)(unsafe.Add(a, uint32((IG^hy)&255<<2)+uint32(_consts[59])))
	ro = 4
	co = ag + ro
	cH = cm - ro
	cI = IH ^ int32(uint32(hy)>>8)
	goto u
ea:
	cq = co
	rD = cI
	rE = 0
	rF = cn
	rG = cn
	rH = cn
	goto ec
bt:
	aG = hC
	r2 = eQ
	hE = hD
ed:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bH = 255
	a3 = 2
	Jx = *(*int32)(unsafe.Add(a, uint32((Jw^hE)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	aH = 8
	r3 = Jx ^ int32(uint32(hE)>>(uint(aH)%32))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	Jz = *(*int32)(unsafe.Add(a, uint32((Jy^r3)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r4 = int32(uint32(r3)>>(uint(aH)%32)) ^ Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(aG+a3))))
	JB = *(*int32)(unsafe.Add(a, uint32((JA^r4)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r5 = int32(uint32(r4)>>(uint(aH)%32)) ^ JB
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	JD = *(*int32)(unsafe.Add(a, uint32((JC^r5)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r6 = int32(uint32(r5)>>(uint(aH)%32)) ^ JD
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	JF = *(*int32)(unsafe.Add(a, uint32((JE^r6)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r7 = int32(uint32(r6)>>(uint(aH)%32)) ^ JF
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	JH = *(*int32)(unsafe.Add(a, uint32((JG^r7)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r8 = int32(uint32(r7)>>(uint(aH)%32)) ^ JH
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	JJ = *(*int32)(unsafe.Add(a, uint32((JI^r8)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	r9 = int32(uint32(r8)>>(uint(aH)%32)) ^ JJ
	sa = 7
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(aG+sa))))
	JL = *(*int32)(unsafe.Add(a, uint32((JK^r9)&bH<<(uint(a3)%32))+uint32(_consts[59])))
	sb = int32(uint32(r9)>>(uint(aH)%32)) ^ JL
	sc = aG + aH
	hF = r2 - aH
	if uint32(sa) < uint32(hF) {
		aG = sc
		r2 = hF
		hE = sb
		goto ed
	}
	bI = sc
	bJ = hF
	eR = sb
	goto bu
bh:
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(J2) < uint32(sf+2) {
		goto ee
	}
	hM = sf
ef:
	sj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM + sj
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Kc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(Kb+hM))) = uint8(Kc)
	sk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sk + sj
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Kf = int32(uint32(Ke) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(sk+Kd))) = uint8(Kf)
	hN = 0
	m.StepsLeft = d - 1
	Kg = Fn2139(m, hN, hN, hN)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Kg
	goto bi
ee:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn13386(m, a4)
	a = m.M
	d = m.StepsLeft
	sg = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sg) < uint32(sh) {
		goto eg
	}
	aI = sh
eh:
	if aI == 0 {
		goto ab
	}
	if aI != 0 {
		goto ei
	}
ej:
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J5 + aI
	J6 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J6 + aI
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J7 + aI
	J8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J8 - aI
	si = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = si - aI
	if si != aI {
		goto ab
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J9
ab:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ka != 0 {
		ak = b
		goto b
	}
	hM = 0
	goto ef
eg:
	aI = sg
	goto eh
ei:
	J3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J4 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	base.MemoryCopy(m, J3, J4, aI)
	goto ej
bj:
	aJ = sl
	goto bk
bl:
	Kh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ki = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	base.MemoryCopy(m, Kh, Ki, aJ)
	goto bm
aK:
	m.StepsLeft = d
	return 0
aL:
	m.StepsLeft = d - 1
	Ks = Fn13397(m, c, ah)
	a = m.M
	d = m.StepsLeft
	cN = Ks
	goto C
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 259 <= uint32(s3) {
		goto ek
	}
	m.StepsLeft = d - 1
	Fn13394(m, c)
	a = m.M
	d = m.StepsLeft
	s4 = 0
	eT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah|base.B2i32(259 <= uint32(eT)) == s4 {
		dG = s4
		goto v
	}
	if eT == 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(eT) < 3 {
		dF = s5
		goto l
	}
	aN = s5
	hT = eT
em:
	if aN == 0 {
		dF = aN
		goto l
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dE = s6 + aN
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(dE-1))))
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if ai != LI {
		dF = aN
		goto l
	}
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+1)))
	if ai != LJ {
		dF = aN
		goto l
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+2)))
	if ai != LK {
		dF = aN
		goto l
	}
	hU = s6
	hV = 2
en:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bL = aN + hU
	s7 = bL + 3
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(s7))))
	if ai != LL {
		bM = s7
		goto k
	}
	s8 = bL + 4
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(s8))))
	if ai != LM {
		bM = s8
		goto k
	}
	s9 = bL + 5
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	if ai != LN {
		bM = s9
		goto k
	}
	ta = bL + 6
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if ai != LO {
		bM = ta
		goto k
	}
	tb = bL + 7
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	if ai != LP {
		bM = tb
		goto k
	}
	tc = bL + 8
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(tc))))
	if ai != LQ {
		bM = tc
		goto k
	}
	td = bL + 9
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	if ai != LR {
		bM = td
		goto k
	}
	te = hU + 8
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(bL+10))))
	if LS == ai {
		goto eo
	}
ep:
	bM = aN + te + 2
k:
	tf = bM - (dE + 258) + 258
	if uint32(tf) < uint32(hT) {
		goto eq
	}
	eU = hT
er:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eU
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if uint32(eU) < 3 {
		tp = aN
		hX = hW
		goto ac
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = hW + cL
	LT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(LT+hW))) = uint8(cL)
	tg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = tg + cL
	LU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(tg+LU))) = uint8(th)
	ti = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = ti + cL
	LV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	tj = eU - 3
	*(*uint8)(unsafe.Add(a, uint32(ti+LV))) = uint8(tj)
	tk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(tj&255)+uint32(_consts[66]))))
	tl = 2
	tm = c + 1176 + LW<<(uint(tl)%32)
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(tm))))
	LY = LX + cL
	*(*uint16)(unsafe.Add(a, uint32(tm))) = uint16(LY)
	LZ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	tn = c + 2440 + LZ<<(uint(tl)%32)
	L0 = int32(*(*uint16)(unsafe.Add(a, uint32(tn))))
	L4 = L0 + cL
	*(*uint16)(unsafe.Add(a, uint32(tn))) = uint16(L4)
	L5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = L5 - tk
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	to = tk + L6
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = to
	tw = to
es:
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	Mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if Mh != Mi {
		goto B
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hY {
		goto et
	}
	tx = 0
eu:
	m.StepsLeft = d - 1
	Fn13387(m, c, tx, tw-hY, 0)
	a = m.M
	d = m.StepsLeft
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Mk
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ty = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	if ty == 16 {
		goto ev
	}
	if ty < 8 {
		goto ew
	}
	tD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tD + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(tD+Mp))) = uint8(Mq)
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = uint16(Mr)
	Ms = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	tE = Ms - 8
ex:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53]))) = tE
ew:
	tF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tG = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if uint32(tF) < uint32(tG) {
		goto ey
	}
	aO = tG
ez:
	if aO == 0 {
		goto ad
	}
	if aO != 0 {
		goto eA
	}
eB:
	Mv = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = Mv + aO
	Mw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mw + aO
	Mx = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = Mx + aO
	My = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = My - aO
	tH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tH - aO
	if tH != aO {
		goto ad
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mz
ad:
	MA = *(*int32)(unsafe.Add(a, uint32(c)))
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+16))
	if MB != 0 {
		goto B
	}
	dG = 0
v:
	cN = dG
	goto C
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Ku != 0 {
		goto ae
	}
	m.StepsLeft = d - 1
	Fn13394(m, c)
	a = m.M
	d = m.StepsLeft
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Kv != 0 {
		goto ae
	}
	if ah != 0 {
		goto eC
	}
	dD = 0
w:
	cN = dD
	goto C
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = 0
	if ah == 4 {
		goto eD
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if Lm == 0 {
		goto af
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hR {
		goto eE
	}
	sS = 0
eF:
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn13387(m, c, sS, Lo-hR, 0)
	a = m.M
	d = m.StepsLeft
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Lp
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if sT == 16 {
		goto eG
	}
	if sT < 8 {
		goto eH
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sY + 1
	Lu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sY+Lu))) = uint8(Lv)
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = uint16(Lw)
	Lx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	sZ = Lx - 8
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))) = sZ
eH:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	s1 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if uint32(s0) < uint32(s1) {
		goto eJ
	}
	aM = s1
eK:
	if aM == 0 {
		goto ag
	}
	if aM != 0 {
		goto eL
	}
eM:
	LA = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = LA + aM
	LB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LB + aM
	LC = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = LC + aM
	LD = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = LD - aM
	s2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s2 - aM
	if s2 != aM {
		goto ag
	}
	LE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LE
ag:
	LF = *(*int32)(unsafe.Add(a, uint32(c)))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+16))
	if LG != 0 {
		goto af
	}
	dD = 0
	goto w
eN:
	dD = 0
	goto w
ae:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hO
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Kx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(Kw+Kx))))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = sq + cK
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(sq+Ky))) = uint8(hO)
	sr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = sr + cK
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(sr+Kz))) = uint8(hO)
	ss = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = ss + cK
	KA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(ss+KA))) = uint8(sp)
	st = c + 148 + sp<<2
	KB = int32(*(*uint16)(unsafe.Add(a, uint32(st))))
	KC = KB + cK
	*(*uint16)(unsafe.Add(a, uint32(st))) = uint16(KC)
	KD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = KD - cK
	KE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	su = KE + cK
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = su
	KF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if KF != KG {
		goto A
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hP {
		goto eO
	}
	sv = 0
eP:
	m.StepsLeft = d - 1
	Fn13387(m, c, sv, su-hP, 0)
	a = m.M
	d = m.StepsLeft
	KI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = KI
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	sw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if sw == 16 {
		goto eQ
	}
	if sw < 8 {
		goto eR
	}
	sB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sB + 1
	KN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sB+KN))) = uint8(KO)
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = uint16(KP)
	KQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	sC = KQ - 8
eS:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = sC
eR:
	sD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sE = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if uint32(sD) < uint32(sE) {
		goto eT
	}
	aK = sE
eU:
	if aK == 0 {
		goto ah
	}
	if aK != 0 {
		goto eV
	}
eW:
	KT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = KT + aK
	KU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KU + aK
	KV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = KV + aK
	KW = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = KW - aK
	sF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sF - aK
	if sF != aK {
		goto ah
	}
	KX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KX
ah:
	KY = *(*int32)(unsafe.Add(a, uint32(c)))
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+16))
	if KZ != 0 {
		goto A
	}
	goto eN
eO:
	KH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sv = KH + hP
	goto eP
eQ:
	sx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sy = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sx + sy
	KJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sx+KJ))) = uint8(KK)
	sz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sz + sy
	KL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(sz+KL))) = uint8(KM)
	sA = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = uint16(sA)
	sC = sA
	goto eS
eT:
	aK = sD
	goto eU
eV:
	KR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	KS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, KR, KS, aK)
	goto eW
E:
	dD = hS
	goto w
eD:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hQ {
		goto eX
	}
	sG = 0
eY:
	K1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn13387(m, c, sG, K1-hQ, 1)
	a = m.M
	d = m.StepsLeft
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K2
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	sH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	if sH == 16 {
		goto eZ
	}
	if sH < 8 {
		goto e0
	}
	sM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sM + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sM+K7))) = uint8(K8)
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))) = uint16(K9)
	La = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	sN = La - 8
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = sN
e0:
	sO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sP = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if uint32(sO) < uint32(sP) {
		goto e2
	}
	aL = sP
e3:
	if aL == 0 {
		goto ai
	}
	if aL != 0 {
		goto e4
	}
e5:
	Ld = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Ld + aL
	Le = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Le + aL
	Lf = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = Lf + aL
	Lg = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = Lg - aL
	sQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sQ - aL
	if sQ != aL {
		goto ai
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Lh
ai:
	Li = *(*int32)(unsafe.Add(a, uint32(c)))
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+16))
	if Lj == 0 {
		goto e6
	}
e7:
	dD = 3
	goto w
eX:
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sG = K0 + hQ
	goto eY
eZ:
	sI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sJ = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sI + sJ
	K3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sI+K3))) = uint8(K4)
	sK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sK + sJ
	K5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(sK+K5))) = uint8(K6)
	sL = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))) = uint16(sL)
	sN = sL
	goto e1
e2:
	aL = sO
	goto e3
e4:
	Lb = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Lc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, Lb, Lc, aL)
	goto e5
e6:
	sR = 2
	Lk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Lk != 0 {
		hS = sR
		goto E
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Ll != 0 {
		hS = sR
		goto E
	}
	goto e7
af:
	hS = 1
	goto E
eE:
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sS = Ln + hR
	goto eF
eG:
	sU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sV = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sU + sV
	Lq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(sU+Lq))) = uint8(Lr)
	sW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sW + sV
	Ls = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(sW+Ls))) = uint8(Lt)
	sX = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = uint16(sX)
	sZ = sX
	goto eI
eJ:
	aM = s0
	goto eK
eL:
	Ly = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Lz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, Ly, Lz, aM)
	goto eM
el:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = 0
	if ah == 4 {
		goto e8
	}
	MY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if MY == 0 {
		goto aj
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= h0 {
		goto e9
	}
	tU = 0
fa:
	M0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn13387(m, c, tU, M0-h0, 0)
	a = m.M
	d = m.StepsLeft
	M1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = M1
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	if tV == 16 {
		goto fb
	}
	if tV < 8 {
		goto fc
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t0 + 1
	M6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(t0+M6))) = uint8(M7)
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))) = uint16(M8)
	M9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	t1 = M9 - 8
fd:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53]))) = t1
fc:
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	t3 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(t2) < uint32(t3) {
		goto fe
	}
	aQ = t3
ff:
	if aQ == 0 {
		goto ak
	}
	if aQ != 0 {
		goto fg
	}
fh:
	Nc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = Nc + aQ
	Nd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Nd + aQ
	Ne = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = Ne + aQ
	Nf = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = Nf - aQ
	t4 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t4 - aQ
	if t4 != aQ {
		goto ak
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Ng
ak:
	Nh = *(*int32)(unsafe.Add(a, uint32(c)))
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+16))
	if Ni != 0 {
		goto aj
	}
	dG = 0
	goto v
ac:
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(L8+tp))))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = hX + cM
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(Ma+hX))) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = ts + cM
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(ts+Mb))) = uint8(tr)
	tt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = tt + cM
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(tt+Mc))) = uint8(tq)
	tu = c + 148 + tq<<2
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(tu))))
	Me = Md + cM
	*(*uint16)(unsafe.Add(a, uint32(tu))) = uint16(Me)
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Mf - cM
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	tv = Mg + cM
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tv
	tw = tv
	goto es
l:
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	tp = dF
	hX = L7
	goto ac
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	LH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aN = LH
	hT = s3
	goto em
eo:
	if uint32(hV) < 250 {
		hU = te
		hV = hV + 8
		goto en
	}
	goto ep
eq:
	eU = tf
	goto er
et:
	Mj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tx = Mj + hY
	goto eu
ev:
	tz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tA = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tz + tA
	Ml = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(tz+Ml))) = uint8(Mm)
	tB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tB + tA
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(tB+Mn))) = uint8(Mo)
	tC = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = uint16(tC)
	tE = tC
	goto ex
ey:
	aO = tF
	goto ez
eA:
	Mt = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Mu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, Mt, Mu, aO)
	goto eB
F:
	dG = h1
	goto v
e8:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hZ {
		goto fi
	}
	tI = 0
fj:
	MD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn13387(m, c, tI, MD-hZ, 1)
	a = m.M
	d = m.StepsLeft
	ME = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ME
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	tJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if tJ == 16 {
		goto fk
	}
	if tJ < 8 {
		goto fl
	}
	tO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tO + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(tO+MJ))) = uint8(MK)
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))) = uint16(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	tP = MM - 8
fm:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))) = tP
fl:
	tQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tR = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if uint32(tQ) < uint32(tR) {
		goto fn
	}
	aP = tR
fo:
	if aP == 0 {
		goto al
	}
	if aP != 0 {
		goto fp
	}
fq:
	MP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = MP + aP
	MQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MQ + aP
	MR = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = MR + aP
	MS = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = MS - aP
	tS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tS - aP
	if tS != aP {
		goto al
	}
	MT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MT
al:
	MU = *(*int32)(unsafe.Add(a, uint32(c)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+16))
	if MV == 0 {
		goto fr
	}
fs:
	dG = 3
	goto v
fi:
	MC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tI = MC + hZ
	goto fj
fk:
	tK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tL = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tK + tL
	MF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(tK+MF))) = uint8(MG)
	tM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tM + tL
	MH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(tM+MH))) = uint8(MI)
	tN = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))) = uint16(tN)
	tP = tN
	goto fm
fn:
	aP = tQ
	goto fo
fp:
	MN = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	MO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, MN, MO, aP)
	goto fq
fr:
	tT = 2
	MW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if MW != 0 {
		h1 = tT
		goto F
	}
	MX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if MX != 0 {
		h1 = tT
		goto F
	}
	goto fs
aj:
	h1 = 1
	goto F
e9:
	MZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tU = MZ + h0
	goto fa
fb:
	tW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tX = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tW + tX
	M2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(tW+M2))) = uint8(M3)
	tY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tY + tX
	M4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(tY+M4))) = uint8(M5)
	tZ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))) = uint16(tZ)
	t1 = tZ
	goto fd
fe:
	aQ = t2
	goto ff
fg:
	Na = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Nb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	base.MemoryCopy(m, Na, Nb, aQ)
	goto fh
aM:
	m.StepsLeft = d
	return 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 666
	goto aO
aP:
	Nm = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Nm != 0 {
		aj = 0
		goto a
	}
	ak = c
	goto b
aQ:
	Nn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	h3 = int32(int64(Nn) | int64(int32(2)<<(uint(h2)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(h3)
	if 14 <= h2 {
		goto ft
	}
	h4 = h3
	eV = h2 + 3
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = eV
	if 10 <= eV {
		goto fv
	}
	h5 = h4
	eW = eV + 7
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = eW
	if eW == 16 {
		goto fx
	}
	if eW < 8 {
		goto fy
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ui + 1
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ui+Ny))) = uint8(h5)
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(Nz)
	NA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	uj = NA - 8
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uj
fy:
	goto m
ft:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t6 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t5 + t6
	No = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(t5+No))) = uint8(h3)
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t7 + t6
	Np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(t7+Np))) = uint8(Nq)
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	t9 = int32(base.Ui32(int32(2)) >> (uint(16-t8) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(t9)
	h4 = t9
	eV = t8 - 13
	goto fu
fv:
	ua = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ub = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ua + ub
	Nr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ua+Nr))) = uint8(h4)
	uc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uc + ub
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(uc+Ns))) = uint8(Nt)
	ud = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(ud)
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	h5 = ud
	eW = Nu - 9
	goto fw
fx:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ue + uf
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ue+Nv))) = uint8(h5)
	ug = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ug + uf
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(ug+Nw))) = uint8(Nx)
	uh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(uh)
	uj = uh
	goto fz
aR:
	NB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	uk = int32(int64(NB) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(uk)
	ul = *(*int32)(unsafe.Add(a, uint32(c)+20))
	um = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ul + um
	NC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ul+NC))) = uint8(uk)
	un = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = un + um
	ND = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(un+ND))) = uint8(NE)
	uo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	up = int32(base.Ui32(int32(0)) >> (uint(16-uo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint16(up)
	h6 = up
	eZ = uo - 13
	goto aS
aT:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+20))
	us = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ur + us
	NG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ur+NG))) = uint8(h6)
	ut = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ut + us
	NH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(ut+NH))) = uint8(NI)
	goto Q
aU:
	base.MemoryFill(m, uz, int32(0), h8)
	goto aV
aW:
	aR = uA
	goto aX
aY:
	NV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	NW = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	base.MemoryCopy(m, NV, NW, aR)
	goto aZ
a8:
	m.StepsLeft = d
	return 0
a9:
	uE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uE + cr
	N3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uE+N3))) = uint8(ib)
	uF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uF + cr
	N4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N5 = *(*int32)(unsafe.Add(a, uint32(P)+48))
	uG = 8
	N6 = int32(uint32(N5) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uF+N4))) = uint8(N6)
	uH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uH + cr
	N7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N8 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+50)))
	*(*uint8)(unsafe.Add(a, uint32(uH+N7))) = uint8(N8)
	uI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uI + cr
	N9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(P)+51)))
	*(*uint8)(unsafe.Add(a, uint32(uI+N9))) = uint8(Oa)
	uJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uJ + cr
	Ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*uint8)(unsafe.Add(a, uint32(uJ+Ob))) = uint8(Oc)
	uK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uK + cr
	Od = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oe = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Of = int32(uint32(Oe) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uK+Od))) = uint8(Of)
	uL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uL + cr
	Og = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+10)))
	*(*uint8)(unsafe.Add(a, uint32(uL+Og))) = uint8(Oh)
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(P)+11)))
	uQ = Oi
	goto ba
bb:
	aS = uS
	goto bc
bd:
	Oq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Or = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	base.MemoryCopy(m, Oq, Or, aS)
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0 - uV
	goto bg
}
func Fn14798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gv, d, al, gw, gx, gy, dx, a7, gz, gA, bQ, dy, dz, gB, gC int32
	var gD, F, dA, dB, gE, a8, dC, gF, r, dD, dE, gG, dF, a9, gH, dG int32
	var ba, gI, dH, dI, bb, gJ, Y, Z, az, dJ, gK, bc, bR, gL, dK, dL int32
	var dM, dN, bS, dO, bT, am, an, bd, dP, gM, dQ, dR, be, dS, dT, dU int32
	var aA, dV, dW, gN, dX, dY, dZ, bU, bf, bg, d0, bV, d1, bh, bW, bi int32
	var bX, gO, d2, d3, d4, bY, bj, bZ, b0, d5, d6, b1, d7, d8, d9, ea int32
	var eb, ec, gP, ed, ee, b2, bk, b3, b4, ef, eg, b5, eh, ei, ej, ek int32
	var el, em, gQ, en, eo, ep, gR, gS, eq, gT, Q, gU, gV, gW, gX, gY int32
	var b6, gZ, bl, J, er, es, et, g0, b7, b8, eu, ev, g1, g2, ew, ex int32
	var g3, g4, ey, R, g5, g6, g7, g8, g9, b9, ha, ez, ca, ao, hb, aB int32
	var eA, eB, eC, hc, cb, S, D, K, aa, bm, aC, ab, aD, aE, cc, ap int32
	var bn, eD, hd, eE, eF, cd, eG, eH, eI, eJ, he, hf, eK, eL, eM, hg int32
	var hh, eN, v, hi, hj, hk, hl, hm, ce, hn, eO, ho, w, eP, eQ, eR int32
	var hp, hq, cf, eS, bo, bp, hr, cg, eT, hs, bq, ht, aF, hu, eU, eV int32
	var hv, eW, ch, eX, hw, br, hx, eY, hy, eZ, hz, hA, hB, e0, hC, hD int32
	var e1, ac, hE, hF, hG, hH, hI, ci, hJ, aG, hK, c, cj, hL, hM, hN int32
	var hO, f, hP, aq, j, hQ, ad, ck, e2, hR, e3, hS, hT, e4, cl, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, aH, h8, cm int32
	var h9, ia, cn, ae, e5, ar, L, aI, e6, co, aJ, ib, e7, e8, e9, ic int32
	var id, fa, cp, fb, ie, cq, aK, cr, ig, fc, ih, fd, as, ii, fe, bs int32
	var bt, ij, cs, ff, ik, fg, ct, cu, at, cv, il, im, fh, in, fi, fj int32
	var cw, io, ip, iq, ir, bu, bv, cx, cy, fk, au, cz, bw, is, bx, aL int32
	var it, iu, aM, fl, iv, aN, aO, iw, ix, fm, iy, fn, iz, iA, iB, iC int32
	var fo, aP, aQ, cA, cB, cC, iD, aR, iE, by, aS, iF, iG, aT, bz, fp int32
	var fq, iH, aU, iI, fr, cD, bA, cE, fs, iJ, ft, cF, p, cG, iK, q int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, cH, cI, fu, cJ, i3, bB, cK, i4, i5, i6, cL, fv, i7, i8 int32
	var i9, ja, fw, jb, jc, jd, je, jf, cM, cN, fx, fy, fz, cO, fA, fB int32
	var fC, jg, jh, fD, ji, jj, jk, jl, jm, jn, fE, jo, fF, jp, jq, jr int32
	var js, jt, ju, fG, jv, bC, jw, jx, fH, jy, bD, cP, fI, bE, cQ, jz int32
	var jA, cR, cS, cT, fJ, fK, fL, fM, fN, jB, jC, jD, fO, jE, jF, jG int32
	var T, jH, jI, fP, jJ, jK, fQ, jL, jM, cU, jN, jO, N, aV, aW, U int32
	var aX, fR, jP, jQ, fS, jR, jS, jT, jU, jV, x, A, G, H, O, s int32
	var jW, jX, jY, jZ, j0, e, bF, cV, cW, y, j1, bG, j2, j3, j4, j5 int32
	var j6, j7, bH, j8, t, j9, n, aY, cX, ka, cY, aZ, kb, cZ, kc, kd int32
	var fT, a0, ke, c0, kf, B, a1, kg, fU, a2, kh, fV, fW, bI, c1, z int32
	var ki, kj, av, l, V, c2, C, kk, kl, km, kn, fX, ko, kp, kq, c3 int32
	var kr, ks, c4, kt, ku, c5, kv, kw, c6, kx, ky, fY, af, c7, fZ, kz int32
	var c8, kA, c9, kB, f0, da, k, g, db, a3, W, f1, aw, dc, X, ag int32
	var a4, ah, ax, dd, de, ai, f2, f3, f4, f5, kC, f6, kD, bJ, f7, f8 int32
	var f9, ga, gb, df, gc, dg, dh, di, bK, gd, dj, dk, aj, ge, kE, kF int32
	var kG, kH, kI, gf, kJ, kK, kL, kM, kN, kO, bL, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, gg, a5, gh, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, h, i int32
	var gi, gj, ll, a6, bM, lm, ln, lo, lp, lq, I, dl, dm, P, lr, bN int32
	var bO, gk, ls, lt, lu, lv, gl, gm, lw, lx, gn, ay, dn, ly, lz, u int32
	var E, o, do, gp, dp, dq, gq, dr, ds, dt, bP, gr, du, dv, lA, gs int32
	var lB, lC, lD, lE, lF, lG, lH, gt, gu int32
	var lI, dw, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int64
	ak = 0
	gv = m.G0
	d = gv - 336
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = 8398100
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ak
	al = d + 144
	if l1 != 0 {
		goto ay
	}
	a7 = -1
az:
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	if l2 != 0 {
		goto aA
	}
	if a7 != -1 {
		goto aB
	}
aC:
	base.MemoryFill(m, d+152, int32(0), int32(144))
K:
	*(*int32)(unsafe.Add(a, uint32(al)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(al)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+156)) = l4
	*(*int32)(unsafe.Add(a, uint32(al)+152)) = l3
	gA = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = gA
	switch l4 {
	case 0:
		I = l0
		dl = 8391467
		dm = l4
		P = d
		goto t
	case 1:
		goto aD
	default:
	}
	bQ = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dy&2097152 != 0 {
		goto aE
	}
	dz = 0
	m.StepsLeft = b - 1
	gB = Fn14731(m, l0, d+144, dz, dz, d+328, d+324, d+320)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = gB
	dA = gD
aF:
	if dA&8192 != 0 {
		b6 = bQ
		goto u
	}
	dB = d + 144
	gE = m.G0
	a8 = gE - 16
	m.G0 = a8
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dC&16779264 != 0 {
		Q = ak
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dB)+156))
	if uint32(gF) < 512 {
		Q = ak
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(dB)+152))
	dD = 0
	dE = 100
	if base.B2i32(r&3 == dD)|0 == dD {
		goto aG
	}
	Y = r
	Z = dE
	az = 1
l:
	if az == 0 {
		goto L
	}
	dJ = 0
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(dJ == gK)|base.B2i32(uint32(Z) < 4) == dJ {
		goto aH
	}
	dO = Y
	bT = Z
aI:
	if bT == 0 {
		goto L
	}
	am = dO
	an = bT
i:
	bd = am
	dP = an
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if 0 == gM {
		goto aK
	}
	dQ = 1
	dR = dP - dQ
	if dR != 0 {
		bd = bd + dQ
		dP = dR
		goto aJ
	}
L:
	be = 0
aL:
	dS = 0
	if base.B2i32(be == dS)|base.B2i32(uint32(be) < uint32(r+8)) == dS {
		goto aM
	}
aN:
	dT = dC & 1040
	dU = r + 148
	aA = ak
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = -1
	if aA == 8 {
		bV = dV
		goto v
	}
	dW = aA + dU
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	dX = gN - 9
	if int32(1)<<(uint(dX)%32)&8388639 != 0 {
		goto aP
	}
	dY = 0
aQ:
	if dY == 0 {
		goto aR
	}
	aA = aA + 1
	goto aO
ay:
	m.StepsLeft = b - 1
	gw = Fn926(m, l1, 1, al, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if gw != 0 {
		goto aS
	}
	dx = gy
aT:
	a7 = dx
	goto az
a:
	m.StepsLeft = b
	return 0
aS:
	dx = -1
	goto aT
aA:
	base.MemoryCopy(m, d+152, l2, int32(144))
	goto K
aB:
	m.StepsLeft = b - 1
	gz = Fn24349(m, a7, d+152)
	a = m.M
	b = m.StepsLeft
	if gz != -1 {
		goto K
	}
	goto aC
c:
	do = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if do == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	gp = Fn24553(m, do)
	a = m.M
	b = m.StepsLeft
	if uint32(gp) < 4 {
		goto w
	}
	dp = do + gp - 3
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if base.B2i32(dq == 0)|base.B2i32(dq != gq) != 0 {
		du = dq
		dv = gq
		goto M
	}
	dr = dp + 1
	ds = 9034389
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if bP == 0 {
		du = bP
		dv = dt
		goto M
	}
	gr = 1
	if bP == dt {
		dr = dr + gr
		ds = ds + gr
		goto aU
	}
	du = bP
	dv = dt
M:
	if du-dv != 0 {
		goto w
	}
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(lA)
w:
	gs = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if gs&1024 == 0 {
		goto N
	}
	if gs&16 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	lB = Fn14794(m, u, 8925206, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB != -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+332)) = -1
O:
	lD = *(*int32)(unsafe.Add(a, uint32(o)+324))
	*(*int32)(unsafe.Add(a, uint32(o))) = lD
	m.StepsLeft = b - 1
	lE = Fn14794(m, u, 8527702, o)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE != -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o)+332)) = -1
N:
	m.StepsLeft = b - 1
	Fn4984(m, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14730(m, o+144)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+332))
	m.G0 = o + 336
	if gt != 0 {
		goto aV
	}
	gu = E
aW:
	m.StepsLeft = b
	return gu
t:
	lr = m.G0
	bN = lr - 16
	m.G0 = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if bO&1040 != 0 {
		goto aX
	}
	if bO&2048 != 0 {
		goto aY
	}
	gm = 0
	if bO&16777216 == gm {
		ay = gm
		goto m
	}
	m.StepsLeft = b - 1
	lw = Fn14794(m, I, 8909017, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == -1 {
		goto aZ
	}
	gn = 1
a0:
	ay = gn
m:
	m.G0 = bN + 16
	*(*int32)(unsafe.Add(a, uint32(P)+332)) = ay
	dn = 1
	if ay != 0 {
		u = I
		E = dn
		o = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = dl
	m.StepsLeft = b - 1
	ly = Fn14794(m, I, 8527702, P+16)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly != -1 {
		u = I
		E = dn
		o = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+332)) = -1
	u = I
	E = dn
	o = P
	goto c
aD:
	I = l0
	dl = 8991865
	dm = l4
	P = d
	goto t
u:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if gZ&64 != 0 {
		b9 = b6
		goto P
	}
	bl = m.G0
	J = bl + -64
	m.G0 = J
	er = d + 144
	es = *(*int32)(unsafe.Add(a, uint32(er)+152))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if et&16779264 != 0 {
		goto a1
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(er)+156))
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = dw
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = dw
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = dw
	b7 = 0
	m.StepsLeft = b - 1
	b8 = Fn14735(m, bl+-4, es+g0, bl+-32, b7)
	a = m.M
	b = m.StepsLeft
	if b8 == b7 {
		R = b7
		goto n
	}
	eu = et & 1040
	if eu != 0 {
		goto a2
	}
	if b8 == 1 {
		goto a3
	}
	ex = 9030588
a4:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ex
	m.StepsLeft = b - 1
	g3 = Fn14794(m, l0, 8812780, bl+-48)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 == -1 {
		goto a5
	}
	ey = 1
a6:
	R = ey
n:
	m.G0 = J - -64
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if g5&1 != 0 {
		goto a7
	}
a8:
	if R == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	g8 = Fn14799(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 != 0 {
		u = l0
		E = R
		o = d
		goto c
	}
	b9 = R
P:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if ha&8 != 0 {
		ce = b9
		goto Q
	}
	ez = d + 144
	ca = *(*int32)(unsafe.Add(a, uint32(d)+328))
	ao = 0
	hb = m.G0
	aB = hb - 16
	m.G0 = aB
	if F == ao {
		v = ao
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eA&16779264 != 0 {
		v = ao
		goto d
	}
	eB = eA & 1040
	eC = *(*int32)(unsafe.Add(a, uint32(ez)+152))
	hc = *(*int32)(unsafe.Add(a, uint32(ez)+156))
	cb = eC + hc
	D = eC
	aa = ao
	aC = ao
	aD = ao
	S = D
	K = aa
	bm = aC
	ab = aD
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(cb) {
		goto ba
	}
	eJ = 0
	if base.B2i32(ab == eJ)|base.B2i32(uint32(bm) < 2) != 0 {
		v = eJ
		goto d
	}
bb:
	if eB != 0 {
		goto bc
	}
	if ca != 0 {
		goto bd
	}
	eL = 9076928
be:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = eL
	if ca != 0 {
		goto bf
	}
	eM = 9076928
bg:
	*(*int32)(unsafe.Add(a, uint32(aB))) = eM
	m.StepsLeft = b - 1
	hg = Fn14794(m, l0, 8420620, aB)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == -1 {
		goto bh
	}
	eN = 1
bi:
	v = eN
d:
	m.G0 = aB + 16
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hi&1 != 0 {
		goto bj
	}
bk:
	if v == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	hl = Fn14799(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if hl != 0 {
		u = l0
		E = v
		o = d
		goto c
	}
	ce = v
Q:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if hn&128 != 0 {
		ci = ce
		goto x
	}
	eO = d + 144
	ho = m.G0
	w = ho - 16
	m.G0 = w
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eP&16779264 != 0 {
		goto o
	}
	eQ = eP & 1040
	eR = 0
	hp = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(eO)+156))
	cf = *(*int32)(unsafe.Add(a, uint32(eO)+152))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cf
	eS = hq + cf
	bo = eR
	bp = eR
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if eS-hr < 4 {
		goto y
	}
	cg = w + 12
	eT = w + 8
	hs = *(*int32)(unsafe.Add(a, uint32(cg)))
	bq = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ht + 4
	if bq != -1 {
		goto bm
	}
	aF = -1
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hu != 0 {
		goto o
	}
	if aF == -1 {
		goto bo
	}
	eU = 0
bp:
	if eU != 0 {
		goto y
	}
	if aF == 0 {
		goto bq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = hv + aF
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eW
	if eS-eW < 4 {
		goto y
	}
	ch = w + 12
	eX = w + 8
	hw = *(*int32)(unsafe.Add(a, uint32(ch)))
	br = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = hx + 4
	if br != -1 {
		goto br
	}
	eY = -1
bs:
	hy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hy|base.B2i32(aF != eY) != 0 {
		goto o
	}
	bp = bp + 1
	goto R
aE:
	F = bQ
	dA = dy
	goto aF
h:
	m.G0 = a8 + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gU&1 != 0 {
		goto bt
	}
bu:
	if Q == 0 {
		b6 = bQ
		goto u
	}
	m.StepsLeft = b - 1
	gX = Fn14799(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		u = l0
		E = Q
		o = d
		goto c
	}
	b6 = Q
	goto u
S:
	Q = 0
	goto h
aG:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if gG == 0 {
		goto bv
	}
	dF = 99
	a9 = r + 1
	if base.B2i32(a9&3 == 0)|0 != 0 {
		Y = a9
		Z = dF
		az = 1
		goto l
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gH == 0 {
		am = a9
		an = dF
		goto i
	}
	dG = 98
	ba = r + 2
	if base.B2i32(ba&3 == 0)|0 != 0 {
		Y = ba
		Z = dG
		az = 1
		goto l
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if gI == 0 {
		am = ba
		an = dG
		goto i
	}
	dH = 3
	dI = 97
	bb = r + dH
	if base.B2i32(bb&dH == 0)|0 != 0 {
		Y = bb
		Z = dI
		az = 1
		goto l
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gJ == 0 {
		am = bb
		an = dI
		goto i
	}
	Y = r + 4
	Z = 96
	az = 1
	goto l
bv:
	am = r
	an = dE
	goto i
aH:
	bc = Y
	bR = Z
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bc)))
	dK = gL ^ 0
	dL = -2139062144
	if (16843008-dK|dK)&dL != dL {
		am = bc
		an = bR
		goto i
	}
	dM = 4
	dN = bc + dM
	bS = bR - dM
	if 3 < uint32(bS) {
		bc = dN
		bR = bS
		goto bw
	}
	dO = dN
	bT = bS
	goto aI
aK:
	be = bd
	goto aL
aM:
	lI = *(*int64)(unsafe.Add(a, uint32(be-7)))
	if lI == 13842196066232111 {
		goto S
	}
	goto aN
v:
	d1 = 0
	bh = d1
	bW = d1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 512 {
		goto by
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bh+r))))
	bh = bh + 1
	bW = bW + gT
	goto bx
z:
	bV = bU
	goto v
bz:
	if bg != 0 {
		bV = dV
		goto v
	}
	goto z
aP:
	dY = base.B2i32(uint32(dX) <= 23)
	goto aQ
aR:
	dZ = 0
	bU = dZ
	bf = dZ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 8-aA {
		goto z
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+dW))))
	if bg&248 == 48 {
		goto bB
	}
	d0 = bg - 9
	if base.B2i32(23 < uint32(d0))|base.B2i32(int32(1)<<(uint(d0)%32)&8388639 == 0) != 0 {
		goto bz
	}
	goto z
bB:
	bU = (bg-48)&255 | bU<<3
	bf = bf + 1
	goto bA
by:
	bi = 0
	bX = bW
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 8 {
		goto bD
	}
	if bX+256 != bV {
		goto S
	}
	d2 = r + 257
	d3 = 9034890
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if d4 == 0 {
		goto bE
	}
	bY = r + 258
	bj = d3
	bZ = 7
	b0 = d4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 0
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if base.B2i32(bZ == d5)|(base.B2i32(b0 != d6)|base.B2i32(d6 == d5)) != 0 {
		d9 = bj
		ea = b0
		goto bG
	}
	b1 = 1
	d7 = bj + b1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if d8 != 0 {
		bY = bY + b1
		bj = d7
		bZ = bZ - b1
		b0 = d8
		goto bF
	}
	d9 = d7
	ea = 0
bG:
	eb = d9
	ec = ea
bH:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if ec-gP != 0 {
		goto bI
	}
	eo = 3
bJ:
	if dT == 1024 {
		goto bK
	}
	if dT != 0 {
		goto bL
	}
	ep = eo<<5 + 11343680
bM:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ep
	m.StepsLeft = b - 1
	gR = Fn14794(m, l0, 8527702, a8)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if gR == -1 {
		goto bN
	}
	eq = 1
bO:
	Q = eq
	goto h
bD:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(bi+dU))))
	bi = bi + 1
	bX = bX - gO
	goto bC
bE:
	eb = d3
	ec = 0
	goto bH
bI:
	ed = 8556211
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if ee == 0 {
		goto bP
	}
	b2 = r + 258
	bk = ed
	b3 = 7
	b4 = ee
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 0
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if base.B2i32(b3 == ef)|(base.B2i32(b4 != eg)|base.B2i32(eg == ef)) != 0 {
		ej = bk
		ek = b4
		goto bR
	}
	b5 = 1
	eh = bk + b5
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if ei != 0 {
		b2 = b2 + b5
		bk = eh
		b3 = b3 - b5
		b4 = ei
		goto bQ
	}
	ej = eh
	ek = 0
bR:
	el = ej
	em = ek
bS:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em-gQ != 0 {
		goto bT
	}
	en = 2
bU:
	eo = en
	goto bJ
bP:
	el = ed
	em = 0
	goto bS
bT:
	en = 1
	goto bU
bK:
	Q = 1
	goto h
bL:
	ep = 8556313
	goto bM
bN:
	eq = -1
	goto bO
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Q
	gV = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, gV, 9058621, d+128)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto bu
a1:
	R = 0
	goto n
a2:
	if eu == 1024 {
		goto bV
	}
	if b8 == 1 {
		goto bW
	}
	ev = 8573907
bX:
	*(*int32)(unsafe.Add(a, uint32(J))) = ev
	m.StepsLeft = b - 1
	g1 = Fn14794(m, l0, 8517202, J)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 == -1 {
		goto bY
	}
	ew = 1
bZ:
	R = ew
	goto n
bV:
	R = 1
	goto n
bW:
	ev = 8573911
	goto bX
bY:
	ew = -1
	goto bZ
a3:
	ex = 9076928
	goto a4
a5:
	ey = -1
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = R
	g6 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, g6, 9058635, d+112)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto a8
a9:
	b9 = 0
	goto P
ba:
	aE = S + 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cc != 10 {
		goto b0
	}
	cd = bm + 1
	if cd == 10 {
		goto b1
	}
	if ab == 0 {
		goto b2
	}
	eI = 0
	if K == ab {
		D = aE
		aa = eI
		aC = cd
		aD = K
		S = D
		K = aa
		bm = aC
		ab = aD
		goto j
	}
	v = eI
	goto d
b0:
	if cc == 44 {
		D = aE
		aa = K + 1
		S = D
		K = aa
		goto j
	}
	if cc != 34 {
		D = aE
		S = D
		goto j
	}
	ap = aE
	bn = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cb) <= uint32(ap) {
		goto b3
	}
	eD = ap + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if hd == 34 {
		goto b4
	}
	eE = 1
	if bn&eE != 0 {
		ap = eD
		bn = eE
		goto T
	}
	eF = ap
b5:
	D = eF
	S = D
	goto j
b4:
	ap = eD
	bn = bn ^ 1
	goto T
b3:
	eF = cb
	goto b5
b1:
	eG = 0
	if uint32(ab) < 2 {
		v = eG
		goto d
	}
	if K == ab {
		goto bb
	}
	v = eG
	goto d
b2:
	eH = 0
	if K != 0 {
		D = aE
		aa = eH
		aC = cd
		aD = K
		S = D
		K = aa
		bm = aC
		ab = aD
		goto j
	}
	v = eH
	goto d
bc:
	if eB == 1024 {
		v = 1
		goto d
	}
	m.StepsLeft = b - 1
	he = Fn14794(m, l0, 8417041, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he == -1 {
		goto b6
	}
	eK = 1
b7:
	v = eK
	goto d
b6:
	eK = -1
	goto b7
bd:
	eL = 9035021
	goto be
bf:
	eM = ca
	goto bg
bh:
	eN = -1
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = v
	hj = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, hj, 9058607, d+96)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bk
bl:
	ce = 0
	goto Q
x:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if hJ&4 != 0 {
		e = l0
		bF = F
		cV = ci
		cW = l4
		y = d
		goto A
	}
	aG = 0
	hK = m.G0
	c = hK - 640
	m.G0 = c
	cj = d + 144
	hL = *(*int32)(unsafe.Add(a, uint32(cj)))
	hM = *(*int32)(unsafe.Add(a, uint32(cj)+152))
	hN = *(*int32)(unsafe.Add(a, uint32(cj)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = hN
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = hL
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hO&16779264 != 0 {
		x = l0
		A = aG
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	f = c + 112
	hP = m.G0
	aq = 512
	j = hP - aq
	m.G0 = j
	hQ = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(hQ)
	ad = c + 628
	ck = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if e2 == ck {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(hR) < 512 {
		goto U
	}
	base.MemoryCopy(m, j, ck+e2, aq)
	cl = aq
V:
	if cl == -1 {
		cn = -1
		goto W
	}
	lK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lM
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+24)))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(hU)
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+26)))
	*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(hV)
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(hW)
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+30)))
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(hX)
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(hY)
	lN = *(*int64)(unsafe.Add(a, uint32(j)+34))
	*(*int64)(unsafe.Add(a, uint32(f)+34)) = lN
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+42)))
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(hZ)
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = h7
	aH = 76
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 512 {
		goto b9
	}
	cm = 109
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm != 0 {
		goto cb
	}
	lO = *(*int64)(unsafe.Add(a, uint32(f)))
	if lO != -2226271756974174256 {
		goto X
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if 20 < uint32(h9) {
		goto X
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	if uint32(ia) < 21 {
		cn = 0
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	cn = -1
W:
	m.G0 = j + 512
	if cn == -1 {
		x = l0
		A = aG
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	ae = c + 104
	e5 = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	L = e5 << (uint(ar) % 32)
	aI = int32(uint32(L)>>2) - e5
	e6 = c + 188
	co = e6
	aJ = aG
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == -109 {
		goto Y
	}
	ib = *(*int32)(unsafe.Add(a, uint32(co)))
	if ib == -1 {
		goto Y
	}
	co = co + 4
	aJ = aJ - 1
	goto cc
p:
	m.G0 = w + 16
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hE&1 != 0 {
		goto cd
	}
ce:
	if ac == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	hH = Fn14799(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH != 0 {
		u = l0
		E = ac
		o = d
		goto c
	}
	ci = ac
	goto x
o:
	ac = 0
	goto p
Z:
	hz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if base.B2i32(bp == 0)|base.B2i32(eZ == hz-cf) != 0 {
		goto o
	}
	if eQ != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	hC = Fn14794(m, l0, 8813466, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == -1 {
		goto ch
	}
	e1 = 1
ci:
	ac = e1
	goto p
cj:
	eZ = bo << 2
	goto Z
y:
	goto cj
bm:
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.B2i32(bq&251658240 != 0)
	aF = bq&16777215 + bq&1
	goto bn
bo:
	eU = bo | bp
	goto bp
bq:
	eV = bo + 1
	if eV != 10 {
		bo = eV
		goto R
	}
	eZ = 40
	goto Z
br:
	*(*int32)(unsafe.Add(a, uint32(eX))) = base.B2i32(br&251658240 != 0)
	eY = br&16777215 + br&1
	goto bs
cg:
	if eQ == 1024 {
		ac = 1
		goto p
	}
	m.StepsLeft = b - 1
	hA = Fn14794(m, l0, 8812560, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == -1 {
		goto ck
	}
	e0 = 1
cl:
	ac = e0
	goto p
ck:
	e0 = -1
	goto cl
ch:
	e1 = -1
	goto ci
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ac
	hF = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, hF, 9058650, d+80)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto ce
cf:
	ci = 0
	goto x
A:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if j1&64 != 0 {
		bH = cV
		goto aa
	}
	m.StepsLeft = b - 1
	bG = Fn14763(m, e, y+144, 32, bF)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if j3&1 != 0 {
		goto cm
	}
cn:
	if bG == 0 {
		bH = 0
		goto aa
	}
	m.StepsLeft = b - 1
	j6 = Fn14799(m, e, y+332)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 0 {
		u = e
		E = bG
		o = y
		goto c
	}
	bH = bG
aa:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if j8&2 == 0 {
		goto co
	}
	if bH != 0 {
		u = e
		E = bH
		o = y
		goto c
	}
cp:
	I = e
	dl = 8814311
	dm = cW
	P = y
	goto t
e:
	m.G0 = O + 640
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if jW&1 != 0 {
		goto cq
	}
cr:
	if A == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	jZ = Fn14799(m, x, s+332)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ != 0 {
		u = x
		E = A
		o = s
		goto c
	}
	e = x
	bF = G
	cV = A
	cW = H
	y = s
	goto A
U:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if e3 != -1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
cu:
	cl = -1
	goto V
ct:
	m.StepsLeft = b - 1
	lJ = Fn24357(m, e3, base.I64_extend_i32_s(ck), 0)
	a = m.M
	b = m.StepsLeft
	if lJ == -1 {
		goto cu
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	hT = Fn24358(m, hS, j, aq)
	a = m.M
	b = m.StepsLeft
	if hT != aq {
		goto cv
	}
	e4 = aq
cw:
	cl = e4
	goto V
cv:
	e4 = -1
	goto cw
b9:
	h8 = *(*int32)(unsafe.Add(a, uint32(j+aH)))
	*(*int32)(unsafe.Add(a, uint32(f+aH))) = h8
	aH = aH + 4
	goto b8
cb:
	cm = cm - 1
	goto ca
ab:
	fR = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if fR&1040 == 0 {
		goto cx
	}
	if fR&16 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	jU = Fn14794(m, N, 8718497, 0)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == -1 {
		x = N
		A = -1
		G = aV
		H = aW
		O = U
		s = aX
		goto e
	}
B:
	x = N
	A = 1
	G = aV
	H = aW
	O = U
	s = aX
	goto e
q:
	if bu == -1 {
		goto cy
	}
	bv = 0
	cx = c + 112
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+60))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+30)))
	au = c + 96
	*(*int32)(unsafe.Add(a, uint32(au))) = bv
	cz = c + 104
	bw = int32(1) << (uint(fk) % 32)
	if cy == -2 {
		aM = bv
		goto ac
	}
	is = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bx = cy
	aL = bv
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= bx {
		goto cA
	}
	if aL != 0 {
		aM = aL
		goto ac
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	aM = -1
ac:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aM
	if aM == -1 {
		goto C
	}
	m.StepsLeft = b - 1
	fl = Fn5045(m, aM, bw)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fl
	if fl == 0 {
		goto D
	}
	aN = 0
	aO = cy
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO < 0 {
		fo = bv
		goto ad
	}
	if aN == 10000 {
		goto C
	}
	iw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(iw) <= uint32(aN) {
		goto C
	}
	ix = *(*int32)(unsafe.Add(a, uint32(au)))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+30)))
	if uint32(aO) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fm)%32))) {
		goto cD
	}
	fn = -1
cE:
	if fn != bw {
		goto D
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cz)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+aO<<2)))
	aN = aN + 1
	aO = iA
	goto cC
cF:
	e7 = 0 - aJ
	if aI != 0 {
		goto cG
	}
	if uint32(int32(base.Ui32(int32(67108863))>>(uint(ar)%32))) < uint32(e7) {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fa = id
cH:
	cp = fa*aI - aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cp
	if uint32(int32(base.Ui32(int32(16777216))>>(uint(ar)%32))) < uint32(cp) {
		goto cI
	}
	m.StepsLeft = b - 1
	fb = Fn5045(m, cp, L)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fb
	if fb != 0 {
		goto cJ
	}
cK:
	bu = -1
	goto q
Y:
	goto cF
E:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	bu = -1
	goto q
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	e9 = int32(base.Ui32(int32(67108863)) >> (uint(ar) % 32))
	ic = base.I32_div_u_s(e9, aI)
	if uint32(ic) < uint32(e8) {
		goto E
	}
	if uint32(e7) <= uint32(e9) {
		fa = e8
		goto cH
	}
	goto E
cI:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	bu = -1
	goto q
cJ:
	cq = e6
	aK = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 109 {
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr < 0 {
		goto ae
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cr) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fc)%32))) {
		goto cM
	}
	fd = -1
cN:
	if fd == L {
		cq = cq + 4
		aK = aK + 1
		goto cL
	}
af:
	iq = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	Fn4984(m, iq)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto cK
cO:
	m.StepsLeft = b - 1
	as = Fn5045(m, 1, L)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if as == 0 {
		goto af
	}
	fe = c + 180
	bs = aK
	bt = aG
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if uint32(ij) <= uint32(bt) {
		cw = bs
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(fe)))
	if cs < 0 {
		cw = bs
		goto F
	}
	if bt == 10000 {
		goto ag
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cs) <= uint32(int32(base.Ui32(int32(-1))>>(uint(ff)%32))) {
		goto cQ
	}
	fg = -1
cR:
	if fg != L {
		goto G
	}
	ct = aI
	cu = as
	at = bs
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct != 0 {
		goto cT
	}
	fe = as + aI<<2
	bs = at
	bt = bt + 1
	goto cP
ae:
	goto cO
cM:
	m.StepsLeft = b - 1
	ih = Fn14741(m, ad, (cr+1)<<(uint(fc)%32), int32(int64(ig)+int64(aK<<(uint(ar)%32))), L)
	a = m.M
	b = m.StepsLeft
	fd = ih
	goto cN
G:
	m.StepsLeft = b - 1
	Fn4984(m, as)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	goto G
cU:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cw
	m.StepsLeft = b - 1
	Fn4984(m, as)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bu = 0
	goto q
F:
	goto cU
cQ:
	m.StepsLeft = b - 1
	ik = Fn14741(m, ad, (cs+1)<<(uint(ff)%32), as+0, L)
	a = m.M
	b = m.StepsLeft
	fg = ik
	goto cR
cT:
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv < 0 {
		cw = at
		goto F
	}
	il = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(il) <= uint32(at) {
		goto ag
	}
	im = *(*int32)(unsafe.Add(a, uint32(ae)))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cv) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fh)%32))) {
		goto cV
	}
	fi = -1
cW:
	if fi != L {
		goto G
	}
	fj = 1
	ct = ct - fj
	cu = cu + 4
	at = at + fj
	goto cS
cV:
	m.StepsLeft = b - 1
	in = Fn14741(m, ad, (cv+1)<<(uint(fh)%32), int32(int64(im)+int64(at<<(uint(ar)%32))), L)
	a = m.M
	b = m.StepsLeft
	fi = in
	goto cW
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8835595
	N = l0
	aV = F
	aW = l4
	U = c
	aX = d
	goto ab
cA:
	if base.B2i32(9999 < uint32(aL))|base.B2i32(uint32(int32(uint32(is*bw)>>2)) <= uint32(bx)) != 0 {
		goto cB
	}
	it = *(*int32)(unsafe.Add(a, uint32(cz)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+bx<<2)))
	bx = iu
	aL = aL + 1
	goto cz
ad:
	if fo == -1 {
		goto cX
	}
	aP = c + 56
	aQ = 0
	cA = c + 104
	cB = c + 112
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+30)))
	aR = int32(1) << (uint(iD) % 32)
	if cC == -2 {
		aT = aQ
		goto ah
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	by = cC
	aS = aQ
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= by {
		goto cZ
	}
	if aS != 0 {
		aT = aS
		goto ah
	}
c0:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	aT = -1
ah:
	if aT == -1 {
		goto H
	}
	bz = int32(uint32(aR) >> 7)
	fp = bz * aT
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fp
	m.StepsLeft = b - 1
	fq = Fn5045(m, fp, 136)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fq
	if fq == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aU = Fn5044(m, aR)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if aU == 0 {
		goto c1
	}
	fr = aQ
	cD = aQ
	bA = cC
	cE = aQ
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE != aT {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn4984(m, aU)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cH = 0
ai:
	if cH == -1 {
		goto c4
	}
	cI = c + 80
	fu = c + 48
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	cJ = c + 56
	i3 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	bB = 124
	cK = i3
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK == 0 {
		goto aj
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4+bB-58))))
	if i5 != 5 {
		goto c6
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = i6 + bB
	*(*int32)(unsafe.Add(a, uint32(fu))) = cL - 124
	fv = *(*int32)(unsafe.Add(a, uint32(cL-4)))
	if fv < 0 {
		goto aj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.StepsLeft = b - 1
	i8 = Fn14744(m, c+628, c+112, c+104, fv, i7, cI)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	fw = i8
c7:
	if fw == -1 {
		goto c8
	}
	m.StepsLeft = b - 1
	jb = Fn14746(m, c+628, c+112, c+104, c+96, c+80, c+56, 8553668, c - -64)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb != -1 {
		goto c9
	}
da:
	m.StepsLeft = b - 1
	jl = Fn14746(m, c+628, c+112, c+104, c+96, c+80, c+56, 8587788, c - -64)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == -1 {
		goto db
	}
	fE = c - -64
	jo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	fF = Fn14750(m, l0, c+628, c+112, c+104, c+96, c+80, c+56, fE, jo, c+52)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14740(m, fE)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if 0 < fF {
		T = fF
		goto f
	}
ak:
	m.StepsLeft = b - 1
	jr = Fn14746(m, c+628, c+112, c+104, c+96, c+80, c+56, 8587760, c - -64)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr == -1 {
		goto dc
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	fG = Fn14750(m, l0, c+628, c+112, c+104, c+96, c+80, c+56, c - -64, ju, c+52)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if 0 < fG {
		T = fG
		goto f
	}
al:
	bC = 0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jw) <= uint32(bC) {
		goto I
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fH = jx + bC*136
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+66)))
	bD = 0
	cP = 11344700
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD != 6 {
		goto df
	}
	bC = bC + 1
	goto dd
D:
	iB = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn4984(m, iB)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fo = -1
	goto ad
C:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	goto D
cD:
	m.StepsLeft = b - 1
	iy = Fn14741(m, c+628, (aO+1)<<(uint(fm)%32), int32(int64(ix)+int64(aN<<(uint(fk)%32))), bw)
	a = m.M
	b = m.StepsLeft
	fn = iy
	goto cE
am:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn4984(m, jN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if cU != -1 {
		x = l0
		A = cU
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	N = l0
	aV = F
	aW = l4
	U = c
	aX = d
	goto ab
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8835579
	cU = -1
	goto am
an:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn4984(m, jL)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cU = fQ
	goto am
c1:
	i1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn4984(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	cH = -1
	goto ai
H:
	cH = -1
	goto ai
cZ:
	if base.B2i32(9999 < uint32(aS))|base.B2i32(uint32(int32(uint32(iE*aR)>>2)) <= uint32(by)) != 0 {
		goto c0
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+by<<2)))
	by = iG
	aS = aS + 1
	goto cY
ao:
	iY = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn4984(m, iY)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, aU)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	goto H
c3:
	if 9999 < uint32(fr) {
		goto ao
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+30)))
	if uint32(bA) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fs)%32))) {
		goto dg
	}
	ft = -1
dh:
	if ft != aR {
		goto ao
	}
	cF = bz
	p = aU
	cG = cD
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cF != 0 {
		goto dj
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cA)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+bA<<2)))
	fr = bz + 1
	cD = cD + bz*136
	bA = iW
	cE = cE + 1
	goto c2
dg:
	m.StepsLeft = b - 1
	iJ = Fn14741(m, c+628, (bA+1)<<(uint(fs)%32), aU+0, aR)
	a = m.M
	b = m.StepsLeft
	ft = iJ
	goto dh
dj:
	iK = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = iK + cG
	base.MemoryCopy(m, q, p, int32(64))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+64)))
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(iL)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+66)))
	*(*uint8)(unsafe.Add(a, uint32(q)+66)) = uint8(iM)
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+67)))
	*(*uint8)(unsafe.Add(a, uint32(q)+67)) = uint8(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(p)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = iQ
	lP = *(*int64)(unsafe.Add(a, uint32(p)+80))
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(p)+88))
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = lQ
	iR = *(*int32)(unsafe.Add(a, uint32(p)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = iR
	lR = *(*int64)(unsafe.Add(a, uint32(p)+100))
	*(*int64)(unsafe.Add(a, uint32(q)+104)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(p)+108))
	*(*int64)(unsafe.Add(a, uint32(q)+112)) = lS
	iS = *(*int32)(unsafe.Add(a, uint32(p)+116))
	*(*int32)(unsafe.Add(a, uint32(q)+120)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(p)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+124)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(p)+124))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = iU
	cF = cF - 1
	p = p + 128
	cG = cG + 136
	goto di
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8394655
	fQ = -1
	goto an
ap:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4984(m, jJ)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fQ = fP
	goto an
aj:
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	m.StepsLeft = b - 1
	Fn14740(m, cI)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	fw = 0
	goto c7
c6:
	bB = bB + 136
	cK = cK - 1
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8616595
	fP = -1
	goto ap
f:
	m.StepsLeft = b - 1
	Fn14740(m, c - -64)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14740(m, c+80)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fP = T
	goto ap
aq:
	T = 1
	goto f
c9:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	je = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(jd*je) < 17 {
		goto ar
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cM = jf
	cN = 8708504
	fx = 17
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if fy == fz {
		goto dl
	}
	fB = fy - fz
dm:
	if fB != 0 {
		goto ar
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fC&1040 == 0 {
		goto dn
	}
	fD = 1
	if fC&16 == 0 {
		T = fD
		goto f
	}
	m.StepsLeft = b - 1
	ji = Fn14794(m, l0, 8559510, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji == -1 {
		x = l0
		A = -1
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	T = fD
	goto f
ar:
	m.StepsLeft = b - 1
	Fn14740(m, c - -64)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto da
dl:
	cO = 1
	fA = fx - cO
	if fA != 0 {
		cM = cM + cO
		cN = cN + cO
		fx = fA
		goto dk
	}
	fB = 0
	goto dm
dn:
	m.StepsLeft = b - 1
	jg = Fn14794(m, l0, 8971977, 0)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg == -1 {
		x = l0
		A = -1
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	goto aq
db:
	jn = *(*int32)(unsafe.Add(a, _consts[23]))
	if jn == 71 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8567832
	goto ak
dc:
	jt = *(*int32)(unsafe.Add(a, _consts[23]))
	if jt == 71 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8567832
	goto al
do:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8567857
	T = -1
	goto f
I:
	goto do
df:
	fI = bD * 48
	bE = cP
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bE-20)))
	if cQ == 0 {
		bD = bD + 1
		cP = cP + 48
		goto de
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if jz != jy {
		goto as
	}
	m.StepsLeft = b - 1
	jA = Fn24553(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = cQ
	cS = fH
	cT = jA + 1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		goto dr
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if fJ != fK {
		goto ds
	}
	fL = 1
	cR = cR + fL
	cS = cS + 2
	cT = cT - fL
	goto dq
as:
	bE = bE + 4
	goto dp
at:
	if fM != 0 {
		goto as
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fN&1040 == 0 {
		goto dt
	}
	fO = 1
	if fN&16 == 0 {
		T = fO
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jE
	m.StepsLeft = b - 1
	jF = Fn14794(m, l0, 8517202, c+32)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != -1 {
		T = fO
		goto f
	}
	goto I
ds:
	fM = fJ&255 - fK
	goto at
dr:
	fM = 0
	goto at
dt:
	jB = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	m.StepsLeft = b - 1
	jC = Fn14794(m, l0, 8526589, c+16)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC != -1 {
		goto aq
	}
	goto I
cx:
	m.StepsLeft = b - 1
	jP = Fn14794(m, N, 8444081, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP == -1 {
		x = N
		A = -1
		G = aV
		H = aW
		O = U
		s = aX
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(U)+52))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if jR == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	m.StepsLeft = b - 1
	jS = Fn14794(m, N, 8527323, U)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS != -1 {
		goto B
	}
	x = N
	A = -1
	G = aV
	H = aW
	O = U
	s = aX
	goto e
cq:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = A
	jX = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, jX, 9058665, s - -64)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto cr
cs:
	e = x
	bF = G
	cV = 0
	cW = H
	y = s
	goto A
cm:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = bG
	j4 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, j4, 9058679, y+48)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto cn
co:
	t = 0
	j9 = m.G0
	n = j9 - 208
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aY = n + 24
	cX = y + 144
	base.MemoryCopy(m, aY, cX, int32(176))
	ka = *(*int32)(unsafe.Add(a, uint32(cX)+152))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+156))
	aZ = cY
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aZ) {
		goto dv
	}
	cZ = base.B2i32(cY != t)
dw:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = cZ + cZ&base.B2i32(cY&1 == 0)
	m.StepsLeft = b - 1
	kc = Fn14731(m, e, aY, n+204, n+200, n+20, n+16, n+12)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto dx
	}
	bM = t
dy:
	lm = *(*int32)(unsafe.Add(a, uint32(n)+204))
	m.StepsLeft = b - 1
	Fn4984(m, lm)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	m.G0 = n + 208
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if lo&1 != 0 {
		goto dz
	}
dA:
	if bM == 0 {
		goto cp
	}
	u = e
	E = bM
	o = y
	goto c
dB:
	aZ = aZ - 1
	goto du
dv:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka-1+aZ))))
	if kb == 0 {
		goto dB
	}
	cZ = aZ
	goto dw
dx:
	fT = *(*int32)(unsafe.Add(a, uint32(n)+204))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+200))
	ke = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kf = m.G0
	B = kf - 224
	m.G0 = B
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+152))
	fU = *(*int32)(unsafe.Add(a, uint32(aY)+156))
	a2 = fU
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(a2) {
		goto dD
	}
	fV = base.B2i32(fU != 0)
dE:
	if uint32(fV) < 2 {
		a6 = t
		goto r
	}
	fW = 1
	bI = -1
	if a0 == 0 {
		goto dF
	}
	if a1&16384 != 0 {
		da = a1
		k = bI
		g = t
		db = fW
		goto au
	}
	if 715827882 < uint32(a0) {
		a6 = bI
		goto r
	}
	c1 = a0 * 6
	m.StepsLeft = b - 1
	z = Fn5032(m, c1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if z == 0 {
		goto dG
	}
	av = c1 + z
	l = z
	V = fT
	c2 = a0
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c2 != 0 {
		goto dI
	}
	af = B + 48
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fZ = n + 32
	*(*int32)(unsafe.Add(a, uint32(af))) = c7
	if fZ != 0 {
		goto dJ
	}
	if c7 != -1 {
		goto dK
	}
dL:
	base.MemoryFill(m, B+56, int32(0), int32(144))
av:
	*(*int32)(unsafe.Add(a, uint32(af)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = l - z
	*(*int32)(unsafe.Add(a, uint32(af)+152)) = z
	m.StepsLeft = b - 1
	c8 = Fn14763(m, e, af, 64, bF)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if c8 != 0 {
		goto dM
	}
	c9 = -1
dN:
	m.StepsLeft = b - 1
	Fn14730(m, af)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if f0&16779264 != 0 {
		goto dO
	}
	da = f0
	k = c9
	g = z
	db = base.B2i32(c8 == 0)
au:
	if da&16779264 != 0 {
		aj = g
		goto g
	}
	a3 = 0
	W = a3
	f1 = -1
	aw = a3
	dc = fT
	X = a3
	ag = a3
	a4 = a3
	ah = t
	ax = t
	dd = t
	de = t
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != a0 {
		goto dQ
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if base.B2i32(df == 0)|base.B2i32(df != gc) != 0 {
		dj = df
		dk = gc
		goto aw
	}
	dg = c0 + 1
	dh = 8398101
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if bK == 0 {
		dj = bK
		dk = di
		goto aw
	}
	gd = 1
	if bK == di {
		dg = dg + gd
		dh = dh + gd
		goto dR
	}
	dj = bK
	dk = di
aw:
	if dj-dk != 0 {
		goto dS
	}
	aj = g
g:
	h = 0
	i = aj
b:
	if i == 0 {
		a6 = h
		goto r
	}
	gi = h
	gj = i
dT:
	m.StepsLeft = b - 1
	Fn4984(m, gj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	a6 = gi
r:
	m.G0 = B + 224
	bM = a6
	goto dy
dU:
	a2 = a2 - 1
	goto dC
dD:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg-1+a2))))
	if kh == 0 {
		goto dU
	}
	fV = a2
	goto dE
dO:
	gi = base.B2i32(c9 != -1)
	gj = z
	goto dT
dS:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a1&1040 != 0 {
		goto dV
	}
	gf = 1
	if ge == 0 {
		bL = gf
		goto J
	}
	m.StepsLeft = b - 1
	kJ = Fn14803(m, e, 9014323)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	switch kJ + 1 {
	case 0:
		h = k
		i = g
		goto b
	case 1:
		goto dW
	default:
		bL = gf
	}
J:
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ke
	m.StepsLeft = b - 1
	kP = Fn14794(m, e, 8527702, B+32)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == -1 {
		h = k
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = c0
	m.StepsLeft = b - 1
	kR = Fn14794(m, e, 8527529, B+16)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR == -1 {
		h = k
		i = g
		goto b
	}
	if bL == 0 {
		goto dX
	}
dY:
	if aw != 0 {
		goto dZ
	}
d0:
	if ag|ax != 0 {
		goto d1
	}
	gg = 1
d2:
	if a4 != 0 {
		goto d3
	}
	a5 = ax
d4:
	gh = ag | a5 | X | ah
	if base.B2i32(gh == 0)|ag|a5|X != 0 {
		goto d5
	}
d6:
	if de != 0 {
		goto d7
	}
d8:
	if dd == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	lj = Fn14794(m, e, 8654036, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == -1 {
		h = k
		i = g
		goto b
	}
s:
	h = 1
	i = g
	goto b
dF:
	da = a1
	k = bI
	g = t
	db = fW
	goto au
dG:
	m.StepsLeft = b - 1
	Fn14796(m, e, c1)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	a6 = bI
	goto r
dI:
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(C) <= 127 {
		goto d9
	}
	if uint32(C) <= 2047 {
		goto ea
	}
	if uint32(C) <= 65535 {
		goto eb
	}
	if uint32(C) <= 2097151 {
		goto ec
	}
	if uint32(C) <= 67108863 {
		goto ed
	}
	fX = 0
	if base.B2i32(C < fX)|base.B2i32(av-l < 6) != 0 {
		h = fX
		i = z
		goto b
	}
	ko = int32(uint32(C)>>30) | 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ko)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	kq = kp&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(kq)
	c3 = l + 2
ee:
	kr = *(*int32)(unsafe.Add(a, uint32(V)))
	ks = int32(uint32(kr)>>18)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(ks)
	c4 = c3
ef:
	kt = *(*int32)(unsafe.Add(a, uint32(V)))
	ku = int32(uint32(kt)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c4)+1)) = uint8(ku)
	c5 = c4 + 2
eg:
	kv = *(*int32)(unsafe.Add(a, uint32(V)))
	kw = int32(uint32(kv)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(kw)
	c6 = c5
eh:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	ky = kx&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c6)+1)) = uint8(ky)
	fY = c6 + 2
ei:
	l = fY
	V = V + 4
	c2 = c2 - 1
	goto dH
d9:
	if av-l <= 0 {
		aj = z
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(C)
	fY = l + 1
	goto ei
ea:
	if av-l < 2 {
		aj = z
		goto g
	}
	kk = int32(uint32(C)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kk)
	c6 = l
	goto eh
eb:
	if av-l < 3 {
		aj = z
		goto g
	}
	kl = int32(uint32(C)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kl)
	c5 = l + 1
	goto eg
ec:
	if av-l < 4 {
		aj = z
		goto g
	}
	km = int32(uint32(C)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(km)
	c4 = l
	goto ef
ed:
	if av-l < 5 {
		aj = z
		goto g
	}
	kn = int32(uint32(C)>>24) | 248
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kn)
	c3 = l + 1
	goto ee
dJ:
	base.MemoryCopy(m, B+56, fZ, int32(144))
	goto av
dK:
	m.StepsLeft = b - 1
	kz = Fn24349(m, c7, B+56)
	a = m.M
	b = m.StepsLeft
	if kz != -1 {
		goto av
	}
	goto dL
dM:
	c9 = c8
	goto dN
dQ:
	ai = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ai == 10 {
		goto ej
	}
	f2 = f1
	f3 = ag
	f4 = ah
	f5 = a4 + ax
ek:
	kC = base.B2i32(ai == 13)
	if ai == 13 {
		goto el
	}
	f6 = f2
em:
	kD = base.B2i32(ai == 133)
	if ai == 133 {
		goto en
	}
	bJ = f6
eo:
	f7 = W - bJ
	if uint32(aw) < uint32(f7) {
		goto ep
	}
	f8 = aw
eq:
	if uint32(bJ+300) < uint32(W) {
		goto er
	}
	f9 = aw
es:
	if ai == 8 {
		goto et
	}
	ga = dd
eu:
	if ai == 27 {
		goto ev
	}
	gb = de
ew:
	W = W + 1
	f1 = bJ
	aw = f9
	dc = dc + 4
	X = X + kD
	ag = f3
	a4 = kC
	ah = f4
	ax = f5
	dd = ga
	de = gb
	goto dP
ej:
	f2 = W
	f3 = ag + a4
	f4 = ah + (a4^-1)&1
	f5 = ax
	goto ek
el:
	f6 = W
	goto em
en:
	bJ = W
	goto eo
ep:
	f8 = f7
	goto eq
er:
	f9 = f8
	goto es
et:
	ga = 1
	goto eu
ev:
	gb = 1
	goto ew
dV:
	if a1&16 == 0 {
		goto s
	}
	if ge == 0 {
		goto ax
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if kE&32 == 0 {
		goto s
	}
	if db != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	kF = Fn14797(m, e)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == -1 {
		h = k
		i = g
		goto b
	}
ax:
	m.StepsLeft = b - 1
	kH = Fn14794(m, e, 8597844, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if kH != -1 {
		goto s
	}
	h = k
	i = g
	goto b
dW:
	m.StepsLeft = b - 1
	kL = Fn14803(m, e, 9014340)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	switch kL + 1 {
	case 0:
		h = k
		i = g
		goto b
	case 1:
	default:
		bL = 0
		goto J
	}
	m.StepsLeft = b - 1
	kN = Fn14794(m, e, 9034615, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == -1 {
		h = k
		i = g
		goto b
	}
	bL = 1
	goto J
dX:
	m.StepsLeft = b - 1
	kT = Fn14794(m, e, 8710068, 0)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT == -1 {
		h = k
		i = g
		goto b
	}
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(B))) = aw
	m.StepsLeft = b - 1
	kV = Fn14794(m, e, 8982727, B)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == -1 {
		h = k
		i = g
		goto b
	}
	goto d0
d1:
	gg = ax
	goto d2
d3:
	a5 = gg
	goto d4
d5:
	m.StepsLeft = b - 1
	kX = Fn14794(m, e, 8635930, 0)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX == -1 {
		h = k
		i = g
		goto b
	}
	if gh == 0 {
		goto ex
	}
	if ag != 0 {
		goto ey
	}
ez:
	if a5 != 0 {
		goto eA
	}
eB:
	if ah != 0 {
		goto eC
	}
	if X == 0 {
		goto k
	}
eD:
	m.StepsLeft = b - 1
	ld = Fn14794(m, e, 8871807, 0)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == -1 {
		h = k
		i = g
		goto b
	}
k:
	m.StepsLeft = b - 1
	lf = Fn14794(m, e, 8481681, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf == -1 {
		h = k
		i = g
		goto b
	}
	goto d6
ex:
	m.StepsLeft = b - 1
	kZ = Fn14794(m, e, 8566217, 0)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != -1 {
		goto k
	}
	h = k
	i = g
	goto b
ey:
	m.StepsLeft = b - 1
	k1 = Fn14794(m, e, 8883269, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 == -1 {
		h = k
		i = g
		goto b
	}
	if a5|ah|X == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	k3 = Fn14794(m, e, 8980933, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 == -1 {
		h = k
		i = g
		goto b
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	k5 = Fn14794(m, e, 8858355, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if k5 == -1 {
		h = k
		i = g
		goto b
	}
	if X|ah == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	k7 = Fn14794(m, e, 8980933, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if k7 == -1 {
		h = k
		i = g
		goto b
	}
	goto eB
eC:
	m.StepsLeft = b - 1
	k9 = Fn14794(m, e, 8883313, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 == -1 {
		h = k
		i = g
		goto b
	}
	if X == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	lb = Fn14794(m, e, 8980933, 0)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb != -1 {
		goto eD
	}
	h = k
	i = g
	goto b
d7:
	m.StepsLeft = b - 1
	lh = Fn14794(m, e, 8510484, 0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == -1 {
		h = k
		i = g
		goto b
	}
	goto d8
dz:
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bM
	lp = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn24509(m, lp, 9058699, y+32)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto dA
aX:
	if bO&16 != 0 {
		goto eE
	}
eF:
	ay = 1
	goto m
eE:
	if dm != 0 {
		goto eG
	}
	gk = 8390625
eH:
	*(*int32)(unsafe.Add(a, uint32(bN))) = gk
	m.StepsLeft = b - 1
	ls = Fn14794(m, I, 8517202, bN)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls == -1 {
		ay = -1
		goto m
	}
	goto eF
eG:
	gk = 8616529
	goto eH
aY:
	m.StepsLeft = b - 1
	lu = Fn14794(m, I, 8865193, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == -1 {
		goto eI
	}
	gl = 1
eJ:
	ay = gl
	goto m
eI:
	gl = -1
	goto eJ
aZ:
	gn = -1
	goto a0
aV:
	gu = gt
	goto aW
}
func Fn14947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cl, c, cm, cn, aj, aJ, co, aK, j, aL, o, cp, cq, aM, cr int32
	var cs, aN, aO, aP, ct, cu, U, aQ, H, aR, aS, cv, cw, cx, aT, aU int32
	var aV, aW, V, v, cy, cz, aX, cA, cB, cC, aY, aZ, W, cD, cE, cF int32
	var a0, ak, a1, al, am, an, X, a2, ao, ap, k, a3, aq, cG, cH, a4 int32
	var cI, a5, cJ, a6, cK, a7, cL, cM, I, ar, as, a8, w, p, q, a9 int32
	var ba, f, r, s, bb, at, cN, cO, bc, au, bd, cP, cQ, be, J, cR int32
	var Y, cS, cT, cU, bf, cV, cW, bg, cX, cY, cZ, bh, c0, c1, c2, K int32
	var bi, Z, aa, ab, ac, av, l, ad, ae, L, c3, d, bj, c4, x, aw int32
	var bk, bl, bm, ax, c5, c6, bn, c7, c8, c9, bo, bp, y, ay, N, az int32
	var bq, da, af, db, br, dc, bs, dd, aA, de, bt, bu, z, df, bv, dg int32
	var bw, bx, dh, di, dj, by, ag, O, bz, bA, bB, dk, dl, bC, dm, dn int32
	var bD, do, dp, bE, dq, dr, bF, ds, dt, bG, du, dv, bH, dw, dx, bI int32
	var dy, dz, bJ, dA, dB, aB, bK, bL, bM, bN, P, bO, aC, dC, bP, bQ int32
	var dD, dE, dF, aD, bR, bS, bT, bU, A, B, C, Q, dG, bV, bW, dH int32
	var dI, dJ, bX, dK, t, dL, e, aE, aF, bY, dM, bZ, dN, dO, aG, aH int32
	var b0, b1, b2, dP, n, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var R, dQ, dR, D, E, ce, cf, cg, ch, aI, F, dS, ci, ah, ai, dT int32
	var dU, dV, u, G, S, T, cj, dW, g, h int32
	var ck int64
	_ = dd
	i = 0
	cl = m.G0
	c = cl - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if l1 == i {
		goto w
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cm&2 != 0 {
		goto x
	}
	aj = i
y:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(aj)
	m.StepsLeft = b - 1
	aJ = Fn14928(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aJ != 0 {
		w = aJ
		p = i
		q = i
		goto g
	}
	aK = 0
	if base.B2i32(l2 < aK)|l3 == aK {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL&8 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq&1 == 0 {
		goto A
	}
	aM = 0
	if aL&16 != 0 {
		goto B
	}
	aN = aM
	aO = aM
C:
	m.StepsLeft = b - 1
	aP = Fn14948(m, o, c+8, c+3, l2, aO, aN, c+4)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aP == 0 {
		bX = o
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	U = aP
	aQ = cu
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		u = c
		G = U
		S = o
		T = j
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if aS != 0 {
		goto E
	}
F:
	if aQ&255 != 0 {
		u = c
		G = U
		S = o
		T = j
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32, int32))(m, aR, H)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	u = c
	G = U
	S = o
	T = j
e:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cj == 0 {
		g = u
		h = G
		goto b
	}
	m.StepsLeft = b - 1
	Fn14953(m, T, cj, S)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	g = u
	h = G
b:
	m.G0 = g + 272
	m.StepsLeft = b
	return h
w:
	g = c
	h = 6
	goto b
x:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = base.B2i32(cn != 0)
	goto y
l:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	t = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, 12)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if t == 0 {
		goto G
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = t
I:
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = t
	if 0 <= l2 {
		goto J
	}
K:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG&1 == 0 {
		goto m
	}
	aH = int32(*(*int16)(unsafe.Add(a, uint32(e)+74)))
	if aH < 0 {
		goto L
	}
	b1 = aH
M:
	if aG&32 != 0 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+78)) = uint16(b1)
m:
	if aG&2 == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b2 <= 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n = dP
	b3 = b2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 0
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	if b5 < b4 {
		goto O
	}
	b8 = b4
P:
	b9 = n + 8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca < 0 {
		goto Q
	}
R:
	cb = n + 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc < 0 {
		goto S
	}
T:
	if b8 != 0 {
		goto U
	}
V:
	cd = b3 - 1
	if cd != 0 {
		n = n + 16
		b3 = cd
		goto N
	}
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(R))) = 65536
	dQ = 255
	*(*uint8)(unsafe.Add(a, uint32(R)+56)) = uint8(dQ)
	if l3 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn14952(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	g = c
	h = 0
	goto b
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto o
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if bW != 0 {
		goto X
	}
Y:
	if dG != 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	m.StepsLeft = b - 1
	m.T0[dI].(func(*base.Module, int32, int32))(m, bV, Q)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
o:
	u = c
	G = A
	S = B
	T = C
	goto e
p:
	bT = 2
	if aD&255 == bT {
		goto Z
	}
	bU = aD
aa:
	A = bU
	B = bR
	C = bS
	goto d
q:
	aC = 0
	if bO != 0 {
		g = c
		h = aC
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if bQ != 0 {
		goto ab
	}
ac:
	if dC != 0 {
		g = c
		h = aC
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	m.StepsLeft = b - 1
	m.T0[dE].(func(*base.Module, int32, int32))(m, bP, P)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	g = c
	h = aC
	goto b
r:
	if aB != 0 {
		aD = aB
		bR = bL
		bS = bM
		goto p
	}
	P = bK
	bO = bN
	goto q
h:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c3&4 == 0 {
		aB = av
		bK = l
		bL = ad
		bM = ae
		bN = L
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = bj
	aw = 22146704
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = c + 144 + x
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if L == bl {
		goto ae
	}
af:
	bn = c + 48 + x
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, c4, bk, c+96+x)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c8
ag:
	bo = x + 4
	if bo != 36 {
		x = bo
		aw = aw + 8
		goto ad
	}
	bp = 0
	y = bp
	ay = 22146708
	N = bp
	az = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	af = da - 3
	if base.B2i32(y&255 == bq)|base.B2i32(1 < uint32(af)) == bq {
		goto ai
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+48+N)))
	if db != 0 {
		ag = y
		O = az
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+144+N)))
	if br != 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = dc
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	dd = base.B2i32(uint32(af) < 2)
	m.StepsLeft = b - 1
	aA = Fn14928(m, l0, c+16, c+12)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if aA != 0 {
		goto al
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c+96+N)))
	m.StepsLeft = b - 1
	bv = Fn14950(m, l0, z, df, l2, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if z != 0 {
		goto am
	}
an:
	if bv == 0 {
		goto ao
	}
	if uint32(af) < 2 {
		goto ap
	}
	by = y
aq:
	ag = by
	O = bv
i:
	bz = N + 4
	if bz != 36 {
		y = ag
		ay = ay + 8
		N = bz
		az = O
		goto ah
	}
	bA = O
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bB != 0 {
		goto as
	}
at:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bC != 0 {
		goto au
	}
av:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bD != 0 {
		goto aw
	}
ax:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bE != 0 {
		goto ay
	}
az:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bF != 0 {
		goto aA
	}
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bG != 0 {
		goto aC
	}
aD:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if bH != 0 {
		goto aE
	}
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bI != 0 {
		goto aG
	}
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bJ != 0 {
		goto aI
	}
aJ:
	if bA == 0 {
		P = l
		bO = L
		goto q
	}
	A = 2
	B = ad
	C = ae
	goto d
f:
	av = 85
	l = Z
	ad = aa
	ae = ab
	L = ac
	goto h
s:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bb != 0 {
		goto aK
	}
aL:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au == bc {
		Z = f
		aa = r
		ab = s
		ac = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bd != 0 {
		goto aM
	}
	be = 128
	if uint32(be) <= uint32(au) {
		goto aN
	}
	J = au
aO:
	if J == 0 {
		Y = J
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, c+144, cR, J)
	Y = J
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	if uint32(Y) < 128 {
		Z = f
		aa = r
		ab = s
		ac = i
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if cS != 0 {
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+218)))
	if cT != 0 {
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if cU != 0 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+145)))
	if uint32((bf-34)&255) < 223 {
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+207)))
	if cV != 0 {
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+144+bf)+2)))
	if cW != 0 {
		goto c
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(c)+227)))
	if bg < 0 {
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+230)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	m.StepsLeft = b - 1
	bh = Fn14950(m, l0, f, (cX|(cY<<16|bg<<24|cZ<<8)+127)&2147483520+128, l2, l3)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bh&255 != 2 {
		K = bh
		goto aP
	}
c:
	m.StepsLeft = b - 1
	c1 = Fn14950(m, l0, f, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	K = c1
aP:
	bi = K & 255
	if bi == 85 {
		av = K
		l = f
		ad = r
		ae = s
		L = i
		goto h
	}
	if bi != 2 {
		aB = K
		bK = f
		bL = r
		bM = s
		bN = i
		goto r
	}
	av = K
	l = f
	ad = r
	ae = s
	L = i
	goto h
g:
	a9 = w & 255
	switch a9 - 81 {
	case 0, 4:
		goto aQ
	case 1, 2, 3:
		A = w
		B = p
		C = q
		goto d
	default:
	}
	if a9 != 2 {
		A = w
		B = p
		C = q
		goto d
	}
aQ:
	if l4 == 0 {
		aD = w
		bR = p
		bS = q
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 0 {
		f = ba
		r = p
		s = q
		goto s
	}
	Z = 0
	aa = p
	ab = q
	ac = 1
	goto f
a:
	m.StepsLeft = b
	return 0
z:
	A = 6
	B = i
	C = i
	goto d
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT == 0 {
		goto aR
	}
	aU = l0 + 20
	aV = 11
	aW = 0
	V = aU
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if cz&1 != 0 {
		goto aT
	}
	ar = aV
	as = aW
aU:
	a8 = V + 4
	if uint32(a8) < uint32(aU+aT<<2) {
		aV = ar
		aW = as
		V = a8
		goto aS
	}
	w = ar
	p = as
	q = j
	goto g
A:
	U = 32
	aQ = aj
	goto D
B:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aN = cs
	aO = cr
	goto C
E:
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto F
aR:
	A = 11
	B = i
	C = j
	goto d
aT:
	aX = 0
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cA&16 != 0 {
		goto aV
	}
	aY = aX
	aZ = aX
aW:
	m.StepsLeft = b - 1
	W = Fn14948(m, v, c+8, c+3, l2, aY, aZ, c+4)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if W == 0 {
		goto aX
	}
	if l4 == 0 {
		I = W
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(ak == 0)|base.B2i32(ak != a1) != 0 {
		ao = ak
		ap = a1
		goto u
	}
	al = a0 + 1
	am = 8687762
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if X == 0 {
		ao = X
		ap = an
		goto u
	}
	a2 = 1
	if X == an {
		al = al + a2
		am = am + a2
		goto aY
	}
	ao = X
	ap = an
u:
	if ao-ap|base.B2i32(W&255 != 142) != 0 {
		I = W
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a3 != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	a4 = Fn14949(m, l0, k, l2, l3)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if a4 != 0 {
		I = a4
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if a6 != 0 {
		goto a1
	}
a2:
	a7 = 0
	if cJ != 0 {
		g = c
		h = a7
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32, int32))(m, a5, k)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = c
	h = a7
	goto b
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = cB
	aZ = cC
	goto aW
aX:
	bX = v
	goto l
j:
	if I&255 != 2 {
		w = I
		p = v
		q = j
		goto g
	}
	ar = I
	as = v
	goto aU
aZ:
	aq = 0
	m.StepsLeft = b - 1
	cG = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, aq, aq, aq)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		f = k
		r = v
		s = j
		goto s
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto a2
aK:
	at = 0
	m.StepsLeft = b - 1
	cN = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, at, at, at)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		Z = f
		aa = r
		ab = s
		ac = i
		goto f
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	cP = m.T0[bd].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 0, c+144, 128)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Y = cP
	goto t
aN:
	J = be
	goto aO
a3:
	*(*int32)(unsafe.Add(a, uint32(c+48+x))) = 85
	goto ag
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bm != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	goto af
a4:
	ax = 0
	m.StepsLeft = b - 1
	c5 = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto a3
	}
	goto a5
ai:
	ag = 1
	O = az
	goto i
aj:
	bs = br
	goto ak
al:
	if aA&255 == 81 {
		goto a6
	}
	bt = y
a7:
	if uint32(af) < 2 {
		goto a8
	}
	bu = y
a9:
	ag = bu
	O = aA
	goto i
a6:
	bt = 1
	goto a7
a8:
	bu = bt
	goto a9
am:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bx != 0 {
		goto ba
	}
bb:
	di = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, int32))(m, bw, z)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto an
ba:
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto bb
ao:
	bA = 0
	goto ar
ap:
	by = 1
	goto aq
as:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dk].(func(*base.Module, int32, int32))(m, d, bB)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	goto at
au:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32, int32))(m, d, bC)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto av
aw:
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32, int32))(m, d, bD)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	goto ax
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32))(m, d, bE)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	goto az
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[ds].(func(*base.Module, int32, int32))(m, d, bF)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto aB
aC:
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32, int32))(m, d, bG)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	goto aD
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32, int32))(m, d, bH)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	goto aF
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32, int32))(m, d, bI)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	goto aH
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32, int32))(m, d, bJ)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aJ
ab:
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto ac
Z:
	bU = bT
	goto aa
X:
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto Y
G:
	u = c
	G = 64
	S = bX
	T = j
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = t
	goto I
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if E == 0 {
		g = c
		h = D
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+128))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(ce)+64)) = cf - cg
	if cg < cf {
		g = c
		h = D
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ch == 0 {
		g = c
		h = D
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = ch
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if e != dS {
		goto bd
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ah
bf:
	if ah != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ai
bh:
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	m.StepsLeft = b - 1
	m.T0[dT].(func(*base.Module, int32, int32))(m, aI, F)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14953(m, aI, e, E)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g = c
	h = D
	goto b
J:
	m.StepsLeft = b - 1
	bY = Fn14936(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bY != 0 {
		D = bY
		goto v
	}
	m.StepsLeft = b - 1
	bZ = Fn14951(m, e, c+144)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bZ != 0 {
		D = bZ
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = dO
	goto K
L:
	b0 = 0 - aH
	*(*uint16)(unsafe.Add(a, uint32(e)+74)) = uint16(b0)
	b1 = b0
	goto M
O:
	b6 = 0
	b7 = b6 - b5
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b7)
	b8 = base.B2i32(base.I32_extend16_s(b7) < b6)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0 - ca
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0 - cc
	goto T
U:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(n))) = ck
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	g = c
	h = 0
	goto b
bd:
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ci != 0 {
		F = ci
		goto bc
	}
	g = c
	h = D
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	goto bh
}
func Fn14949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, g, a8, d, p, U, V, a9, ba, bb, W, X, j, Y, q, Z int32
	var aa, ab, ac, bc, bd, be, bf, ad, y, z, A, bg, bh, ae, B, af int32
	var bi, ag, bj, bk, C, ah, ai, D, E, aj, h, e, ak, r, al, am int32
	var an, ao, bl, bm, bn, bo, ap, k, F, aq, ar, as, at, au, G, bp int32
	var av, bq, br, H, aw, I, ax, bs, i, ay, s, J, az, aA, bt, bu int32
	var bv, bw, aB, aC, aD, aE, aF, aG, K, aH, t, l, aI, aJ, bx, by int32
	var bz, aK, aL, aM, aN, aO, aP, u, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var L, N, O, v, w, aY, f, n, P, Q, R, aZ, a0, bA, bB, bC int32
	var x, bD, a1, bE, bF, bG, S, a2, bH, a3, a4, bI, bJ, o, T, a5 int32
	var a6, bK, bL, bM, c int32
	a7 = m.G0
	g = a7 - 16
	m.G0 = g
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(a8) <= uint32(d+3) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d + 4
	T = 2
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a5 != 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(d) <= uint32(bM) {
		goto g
	}
	c = 85
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
h:
	c = 85
	goto a
i:
	c = 85
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	q = j + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	Z = 16711935
	if base.I32_rotr(Y, int32(24))&Z|base.I32_rotr(Y&Z, int32(8)) != 1954115633 {
		T = 2
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) <= uint32(j+5) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ab != 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		goto x
	}
	y = ad + q
	z = q
	A = 0
y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 2
	ae = 8
	B = z + ae
	af = bg | bh<<(uint(ae)%32)
	if A == 0 {
		goto z
	}
	ag = 0
	m.StepsLeft = b - 1
	bj = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, B, ag, ag)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj == 0 {
		D = B
		E = af
		goto k
	}
	c = 85
	goto a
e:
	c = 85
	goto a
t:
	V = g + 12
	m.StepsLeft = b - 1
	a9 = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, V, 4)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 4 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = V
	j = bb
	goto j
b:
	m.StepsLeft = b
	return 0
u:
	X = W + d
	j = d
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	aj = 142
	if E == 0 {
		c = aj
		goto a
	}
	if 0 < l2 {
		goto A
	}
	h = l2
B:
	e = D
	ak = E
	r = -1
	al = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(am) <= uint32(e+3) {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == 0 {
		goto E
	}
	k = e
	F = 0
	aq = ap + e
F:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k + 4
	as = 16711935
	at = 8
	au = base.I32_rotr(ar, int32(24))&as | base.I32_rotr(ar&as, at)
	G = k + at
	if F == 0 {
		goto G
	}
	av = 0
	m.StepsLeft = b - 1
	bq = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, G, av, av)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq == 0 {
		goto H
	}
	c = 85
	goto a
l:
	if uint32(C) <= uint32(ah) {
		D = C
		E = ai
		goto k
	}
	c = 85
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j + 6
	C = j + 12
	ah = aa
	ai = 0
	goto l
w:
	ac = g + 12
	m.StepsLeft = b - 1
	bc = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, q, ac, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 2 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = ac
	z = be
	A = bf
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = B
	ah = bi
	ai = af
	goto l
A:
	h = l2 & 65535
	goto B
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(uint32(Q) < uint32(n))|base.B2i32(uint32(Q-n) < uint32(f)) != 0 {
		c = 8
		goto a
	}
	R = n + d
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aZ != 0 {
		goto J
	}
	if uint32(R) <= uint32(Q) {
		goto m
	}
	c = 85
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	if uint32(s) <= uint32(ay+11) {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if az != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == 0 {
		goto L
	}
	aC = i
	aD = s
	aE = i + aB
M:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 16711935
	K = aC
	aH = aD
	t = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
N:
	l = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	if uint32(aH) <= uint32(K+7) {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aI != 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK == 0 {
		goto P
	}
	aL = l
	aM = aK + l
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = 16711935
	aP = aL
	u = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
R:
	aQ = aP + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	if J != 1415139377 {
		goto S
	}
	aV = 24
	aW = u - aV
	aX = t + aV
	L = 0
	if h < L {
		f = aW
		n = aX
		P = L
		goto c
	}
	N = aW
	O = aX
	v = r + 1
	w = L
q:
	if base.B2i32(h == v)&base.B2i32(0 <= h) != 0 {
		f = N
		n = O
		P = w
		goto c
	}
	aY = ak - 1
	if aY == 0 {
		c = aj
		goto a
	}
	e = aQ
	ak = aY
	r = v
	al = w
	goto C
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = G
	ay = k
	s = bs
	J = au
	goto n
r:
	if uint32(H) <= uint32(I) {
		i = H
		ay = aw
		s = I
		J = ax
		goto n
	}
	c = 85
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 4
	H = e + 8
	aw = e
	I = am
	ax = 0
	goto r
D:
	ao = g + 12
	m.StepsLeft = b - 1
	bl = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, e, ao, 4)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 4 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = bo
	F = bn
	aq = ao
	goto F
G:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = G
	aw = k
	I = bp
	ax = au
	goto r
L:
	K = i
	aH = s
	t = 0
	goto N
o:
	c = 85
	goto a
K:
	aA = g + 12
	m.StepsLeft = b - 1
	bt = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, i, aA, 4)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt != 4 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = bw
	aD = bv
	aE = aA
	goto M
P:
	aP = l
	u = 0
	goto R
p:
	c = 85
	goto a
O:
	aJ = g + 12
	m.StepsLeft = b - 1
	bx = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l, aJ, 4)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx != 4 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = bz
	aM = aJ
	goto Q
c:
	goto I
S:
	if J != 1128875040 {
		N = u
		O = t
		v = r
		w = al
		goto q
	}
	aR = 22
	aS = u - aR
	aT = t + aR
	aU = 1
	if h < 0 {
		f = aS
		n = aT
		P = aU
		goto c
	}
	N = aS
	O = aT
	v = r + 1
	w = aU
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	if 0 < f {
		goto T
	}
	if f == 0 {
		goto U
	}
	c = 6
	goto a
J:
	a0 = 0
	m.StepsLeft = b - 1
	bA = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, R, a0, a0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA == 0 {
		goto m
	}
	c = 85
	goto a
d:
	if o&255 != 2 {
		c = o
		goto a
	}
	T = o
	goto f
s:
	if P != 0 {
		goto V
	}
	a4 = 8964252
W:
	m.StepsLeft = b - 1
	bI = Fn15016(m, l0, a3, f, h>>31&h, a4, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	o = bI
	goto d
U:
	S = 0
	m.StepsLeft = b - 1
	a2 = Fn14981(m, l1, S, S)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if a2 != 0 {
		o = a2
		goto d
	}
	a3 = S
	goto s
X:
	m.StepsLeft = b - 1
	a1 = Fn14981(m, l1, x, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if a1 == 0 {
		a3 = x
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32))(m, p, x)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	o = a1
	goto d
T:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	x = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if x != 0 {
		goto X
	}
	c = 64
	goto a
V:
	a4 = 8753599
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	c = T
	goto a
v:
	a6 = 0
	m.StepsLeft = b - 1
	bK = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, a6, a6)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if bK == 0 {
		goto g
	}
	c = 85
	goto a
}
func Fn14950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, e, C, aj, bS, c, ak, al, bT, bU, am, bV, P, D, an, ao int32
	var bW, bX, ap, aq, r, bY, E, ar, as, at, au, bZ, b0, av, aw, b1 int32
	var ax, j, b2, b3, b4, k, ay, b5, az, aA, b6, aB, F, b7, b8, b9 int32
	var G, aC, aD, s, aE, aF, ca, cb, cc, cd, aG, ce, aH, cf, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, Q int32
	var aY, aZ, cx, cy, cz, cA, cB, a0, a1, H, a2, a3, cC, cD, cE, d int32
	var a4, a5, a6, cF, cG, t, a7, a8, R, I, a9, S, ba, h, bb, bc int32
	var cH, cI, cJ, bd, be, bf, bg, cK, cL, cM, bh, bi, u, cN, cO, cP int32
	var bj, T, bk, v, bl, w, cQ, f, cR, bm, cS, l, U, i, J, bn int32
	var n, V, bo, bp, cT, cU, cV, bq, W, cW, cX, cY, cZ, c0, x, br int32
	var y, bs, X, c1, c2, c3, bt, bu, c4, bv, K, bw, bx, by, bz, bA int32
	var c5, Y, Z, bB, aa, bC, ab, z, ac, bD, c6, bE, ad, c7, c8, c9 int32
	var da, db, A, bF, dc, ae, af, ag, ah, L, N, bG, bH, dd, de, df int32
	var o, dg, bI, dh, di, ai, bJ, bK, dj, dk, dl, dm, B, dn, bL, do int32
	var dp, dq, dr, bM, bN, ds, dt, bO, g, du, dv, bP, dw, dx, bQ, p int32
	var dy, dz, O, dA, q int32
	bR = m.G0
	e = bR - 32
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = e + 16
	bS = m.G0
	c = bS - 48
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ak != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) <= uint32(am) {
		P = am
		goto j
	}
	d = 85
b:
	m.G0 = c + 48
	if d != 0 {
		q = d
		goto f
	}
	a4 = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cF = Fn14985(m, l0, l1, a5, a6, 1347375956, a4, e+12, e+8)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bF = Fn14985(m, l0, l1, a5, a6, 1936092788, 0, e+12, e+8)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bF != 0 {
		q = bF
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = base.I32_rem_s(l3, af)
	ah = ag>>31 ^ ag
	if ah < af {
		goto s
	}
	bO = 1
	if ae == 0 {
		q = bO
		goto f
	}
	g = bO
c:
	du = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32, int32))(m, C, ae)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if g != 0 {
		q = g
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bP))) = af
t:
	q = 0
f:
	m.G0 = e + 32
	m.StepsLeft = b
	return q
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	D = 85
	if uint32(P) <= uint32(l2) {
		d = D
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto u
	}
	ap = 16
	aq = P - l2
	if uint32(ap) <= uint32(aq) {
		goto v
	}
	r = aq
w:
	if r == 0 {
		E = r
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, c+16, bY+l2, r)
	E = r
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l2 + E
	if uint32(E) < 16 {
		d = D
		goto b
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if ar < 0 {
		goto x
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+20)))
	if as < 0 {
		goto y
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	if at < 0 {
		goto z
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+28)))
	if au < 0 {
		goto A
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	av = 16
	aw = 24
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ax = 8
	j = bZ | (b0<<(uint(av)%32) | ar<<(uint(aw)%32) | b1<<(uint(ax)%32))
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	k = b2 | (b3<<(uint(av)%32) | as<<(uint(aw)%32) | b4<<(uint(ax)%32))
	if k == 0 {
		goto B
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	az = 16
	aA = 24
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aB = 8
	F = ay | (b5<<(uint(az)%32) | au<<(uint(aA)%32) | b6<<(uint(aB)%32))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	G = b7 | (b8<<(uint(az)%32) | at<<(uint(aA)%32) | b9<<(uint(aB)%32))
	if uint32(j) < uint32(k) {
		goto C
	}
	if k <= j-F {
		goto l
	}
	d = 2
	goto b
D:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = bV
	goto j
q:
	al = 0
	m.StepsLeft = b - 1
	bT = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, al, al)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto D
	}
	d = 85
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	ao = 16
	m.StepsLeft = b - 1
	bW = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, c+ao, ao)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	E = bW
	goto k
v:
	r = ap
	goto w
x:
	d = 2
	goto b
y:
	d = 2
	goto b
z:
	d = 2
	goto b
A:
	d = 2
	goto b
B:
	d = 2
	goto b
l:
	if uint32(G^2147483647) < uint32(j) {
		goto E
	}
	if uint32(F^2147483647) < uint32(k) {
		goto F
	}
	if j+G^2147483647 < l2 {
		goto G
	}
	if k+F^2147483647 < l2 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = l2 + j
	if uint32(aC) < uint32(G+aD) {
		goto I
	}
	s = l2 + k
	if uint32(aC) < uint32(F+s) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aE != 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cd) < uint32(s) {
		d = D
		goto b
	}
	aG = ay
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	ce = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ce)
	m.StepsLeft = b - 1
	aH = Fn14981(m, l1, c, 16)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aH != 0 {
		d = aH
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aI|(aJ|(aK|(aL|(aM|(aN|(aO|(aP|(aQ|(aR|(aS|(aT|(aU|(aV|(aW|aX)))))))))))))) == 0 {
		goto m
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(aW == cg)&base.B2i32(aX == ch)&base.B2i32(aV == ci)&base.B2i32(aU == cj)&base.B2i32(aT == ck)&base.B2i32(aS == cl)&base.B2i32(aR == cm)&base.B2i32(aQ == cn)&base.B2i32(aP == co)&base.B2i32(aO == cp)&base.B2i32(aN == cq)&base.B2i32(aM == cr)&base.B2i32(aL == cs)&base.B2i32(aK == ct)&base.B2i32(aJ == cu)&base.B2i32(aI == cv) != 0 {
		goto m
	}
	d = 2
	goto b
C:
	if j <= k-G {
		goto l
	}
	d = 2
	goto b
E:
	d = 2
	goto b
F:
	d = 2
	goto b
G:
	d = 2
	goto b
H:
	d = 2
	goto b
I:
	d = 2
	goto b
J:
	d = 2
	goto b
K:
	aF = 0
	m.StepsLeft = b - 1
	ca = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, s, aF, aF)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		d = D
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aG = cc
	goto L
m:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = cw + 8
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aY != 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cz) < uint32(Q) {
		goto n
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
n:
	m.StepsLeft = b - 1
	cA = Fn14982(m, l1, c+44)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a0 != 0 {
		d = a0
		goto b
	}
	a1 = base.I32_extend16_s(cA)
	if a1 < 0 {
		d = 2
		goto b
	}
	H = s + a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a2 != 0 {
		goto O
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cE) < uint32(H) {
		d = 85
		goto b
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e+20))) = H
	d = 0
	goto b
M:
	aZ = 0
	m.StepsLeft = b - 1
	cx = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, Q, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto N
	}
	goto n
O:
	a3 = 0
	m.StepsLeft = b - 1
	cC = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, H, a3, a3)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto P
	}
	d = 85
	goto b
i:
	if O != 0 {
		q = O
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 1
	goto t
e:
	dy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32, int32))(m, C, t)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	O = p
	goto i
d:
	dw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32, int32))(m, I, f)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bQ = 1
	if t == 0 {
		O = bQ
		goto i
	}
	p = bQ
	goto e
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = 1
	if uint32(a7) < uint32(l3+a7) {
		A = a4
		goto g
	}
	a8 = 10
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R <= 0 {
		A = a8
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = R
	S = t
	ba = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bb != 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bd) < uint32(h) {
		goto h
	}
	be = bd
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	if uint32(be) <= uint32(h+3) {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bf != 0 {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh == 0 {
		goto U
	}
	bi = h
	u = h + bh
V:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bi + 4
	if bj == 0 {
		T = cP<<16 | bj<<24 | cO | cN<<8
		goto o
	}
	p = 9
	goto e
h:
	p = 85
	goto e
g:
	if t != 0 {
		p = A
		goto e
	}
	O = A
	goto i
W:
	if uint32(v) < 4 {
		A = a8
		goto g
	}
	w = v + 2
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	f = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, I, w)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if f == 0 {
		goto X
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2)) = bm
	cS = 384
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cS)
	l = 6
	U = t
	i = bm
	J = 1
	bn = R
	n = 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bo != 0 {
		goto Z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cV) < uint32(V) {
		goto d
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	bq = e + 24
	m.StepsLeft = b - 1
	W = Fn14986(m, l1, bq)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cX|base.B2i32(W < 0) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cY = Fn14982(m, l1, bq)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c0 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10
	x = int32(uint32(cY) >> 8)
	if x != 0 {
		goto ab
	}
	Y = l
	Z = i
	bB = J
	aa = n
ac:
	bC = bn - 1
	if bC != 0 {
		l = Y
		U = U + 4
		i = Z
		J = bB
		bn = bC
		n = aa
		goto Y
	}
	ab = Y
	z = Z
	ac = aa
ad:
	bD = ab + 2
	if uint32(w) < uint32(bD) {
		goto d
	}
	c6 = 896
	*(*uint16)(unsafe.Add(a, uint32(ab+f))) = uint16(c6)
	bE = ac + 3
	if uint32(w) < uint32(bE) {
		goto d
	}
	ad = f + ac
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(z)
	c7 = int32(uint32(z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bE+f))) = uint8(c7)
	c8 = int32(uint32(z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ad+2))) = uint8(c8)
	c9 = int32(uint32(z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ad+1))) = uint8(c9)
	m.StepsLeft = b - 1
	da = Fn15016(m, l0, f, bD, 0, 8964252, l4)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	A = da
	goto g
R:
	bc = 0
	m.StepsLeft = b - 1
	cH = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, h, bc, bc)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = cJ
	goto S
o:
	bk = ba + 6
	if uint32(16777215-T) < uint32(bk) {
		goto ae
	}
	v = T + bk
	bl = a9 - 1
	if bl != 0 {
		a9 = bl
		S = S + 4
		ba = v
		goto Q
	}
	goto W
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + 4
	T = 0
	goto o
T:
	bg = e + 28
	m.StepsLeft = b - 1
	cK = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, h, bg, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 4 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = cM
	u = bg
	goto V
ae:
	p = 9
	goto e
X:
	p = 64
	goto e
Z:
	bp = 0
	m.StepsLeft = b - 1
	cT = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, V, bp, bp)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto aa
	}
	goto d
ab:
	br = W - 2
	if uint32(br) <= uint32(W) {
		goto af
	}
	y = 0
ag:
	if x == J {
		goto ah
	}
	bs = n + 3
	if uint32(w) < uint32(bs) {
		goto d
	}
	X = f + n
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(i)
	c1 = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bs+f))) = uint8(c1)
	c2 = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(X+2))) = uint8(c2)
	c3 = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(c3)
	if x == 5 {
		ab = l
		z = i
		ac = n
		goto ad
	}
	bt = l + 6
	if uint32(w) < uint32(bt) {
		goto d
	}
	bu = l + f
	c4 = 128
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(c4)
	bv = l + 2
	*(*int32)(unsafe.Add(a, uint32(f+bv))) = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+1))) = uint8(x)
	K = bt
	bw = x
	bx = bv
	by = y
ai:
	if uint32(v) < uint32(K) {
		goto d
	}
	bz = K + y
	if uint32(v) < uint32(bz) {
		goto d
	}
	m.StepsLeft = b - 1
	bA = Fn14981(m, l1, K+f, y)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bA
	if bA != 0 {
		goto d
	}
	Y = bz
	Z = by
	bB = bw
	aa = bx
	goto ac
af:
	y = br
	goto ag
ah:
	K = l
	bw = J
	bx = n
	by = i + y
	goto ai
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(ae+ah<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bG != 0 {
		goto aj
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if !(uint32(N) <= uint32(df)) {
		g = 85
		goto c
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	m.StepsLeft = b - 1
	o = Fn14986(m, l1, e+28)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bI != 0 {
		g = bI
		goto c
	}
	if o == 0 {
		goto al
	}
	if 16777215 < uint32(o) {
		goto am
	}
	m.StepsLeft = b - 1
	dh = Fn14949(m, l0, l1, ah, l4)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto an
	}
	ai = N + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bJ != 0 {
		goto ao
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ai) <= uint32(dl) {
		goto p
	}
	g = 85
	goto c
aj:
	bH = 0
	m.StepsLeft = b - 1
	dd = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, N, bH, bH)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto ak
	}
	g = 85
	goto c
al:
	g = 1
	goto c
am:
	g = 9
	goto c
an:
	g = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	dm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	B = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, L, o)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if B == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bL = Fn14981(m, l1, B, o)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bL != 0 {
		goto aq
	}
	if 5 <= uint32(o) {
		goto ar
	}
	bN = 8687761
as:
	m.StepsLeft = b - 1
	ds = Fn15016(m, l0, B, o, 0, bN, l4)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = ds
	goto c
ao:
	bK = 0
	m.StepsLeft = b - 1
	dj = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, ai, bK, bK)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto p
	}
	g = 85
	goto c
ap:
	g = 64
	goto c
aq:
	dp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	m.StepsLeft = b - 1
	m.T0[dp].(func(*base.Module, int32, int32))(m, L, B)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g = bL
	goto c
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if dr == 1330926671 {
		goto at
	}
	bM = 8687761
au:
	bN = bM
	goto as
at:
	bM = 8661163
	goto au
}
func Fn15016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, e, q, r, h, s, C, t, i, u, v, j, k, l, g int32
	var w, n, o, x, y, z, D, E, F, c, G, H, I, A, J, K int32
	var f int32
	var p int64
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 != 0 {
		goto e
	}
	y = 2
f:
	if l1 != 0 {
		goto g
	}
	f = 6
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	c = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, 40)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		goto h
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9213
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	J = Fn14947(m, l0, d, l3, l5, A)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	f = J
	goto a
c:
	z = 11
	if l1 == 0 {
		f = z
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = z
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto c
	}
	r = l0 + 20
	h = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(C)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if base.B2i32(i == 0)|base.B2i32(i != u) != 0 {
		n = i
		o = u
		goto d
	}
	v = 1
	j = t + v
	k = l4 + v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == 0 {
		n = g
		o = l
		goto d
	}
	w = 1
	if g == l {
		j = j + w
		k = k + w
		goto j
	}
	n = g
	o = l
d:
	if n-o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
		y = 10
		goto f
	}
	x = h + 4
	if uint32(x) < uint32(r+q<<2) {
		h = x
		goto i
	}
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	f = 64
	goto a
}
func Fn16266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, nr, ns, a5, nt, nu, nv, c, dF, U, dG, j, nw, ia, nx, bR int32
	var ib, ic, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, f, nI, dH, am int32
	var nJ, dI, id, ie, nK, nL, nM, V, nN, dJ, ig, bS, dK, dL, dM, ih int32
	var bT, dN, bU, dO, dP, dQ, dR, dS, bV, dT, ii, ij, ik, il, im, bW int32
	var nO, nP, nQ, nR, dU, dV, nS, in, bX, nT, io, ip, iq, nU, bY, nV int32
	var nW, dW, dX, ir, is, bZ, nX, it, iu, dY, iv, nY, nZ, g, n0, w int32
	var k, W, a6, X, a7, dZ, an, b0, n1, d0, d1, n2, x, ao, b1, n3 int32
	var d2, d3, n4, Y, ap, b2, n5, d4, d5, n6, y, aq, b3, n7, d6, d7 int32
	var n8, a8, ar, b4, n9, d8, d9, oa, as, at, b5, ob, ea, eb, oc, ec int32
	var iw, ix, iy, ed, b6, ee, b7, od, ef, eg, eh, oe, iz, ei, K, iA int32
	var a9, b8, ej, b9, iB, ek, of, iC, iD, iE, iF, iG, ca, el, em, ba int32
	var cb, og, iH, iI, d, cc, iJ, iK, iL, iM, bb, au, en, oh, oi, oj int32
	var ok, ol, om, cd, Z, eo, ep, eq, bc, er, es, et, bd, eu, on, iN int32
	var ev, ew, ce, cf, ex, cg, ch, be, iO, iP, iQ, iR, ey, ez, oo, op int32
	var oq, iS, iT, iU, ci, iV, bf, or, os, ot, ou, h, ov, ow, ox, oy int32
	var oz, eA, iW, iX, eB, iY, iZ, eC, i0, i1, i2, i3, i4, i5, z, l int32
	var aa, bg, ab, bh, eD, av, cj, oA, eE, eF, oB, A, aw, ck, oC, eG int32
	var eH, oD, ac, ax, cl, oE, eI, eJ, oF, B, ay, cm, oG, eK, eL, oH int32
	var bi, az, cn, oI, eM, eN, oJ, aA, aB, co, oK, eO, eP, oL, eQ, i6 int32
	var i7, i8, eR, cp, eS, cq, oM, eT, eU, eV, oN, C, n, ad, bj, ae int32
	var bk, eW, aC, cr, oO, eX, eY, oP, D, aD, cs, oQ, eZ, e0, oR, af int32
	var aE, ct, oS, e1, e2, oT, E, aF, cu, oU, e3, e4, oV, bl, aG, cv int32
	var oW, e5, e6, oX, aH, aI, cw, oY, e7, e8, oZ, e9, i9, ja, jb, fa int32
	var cx, fb, cy, o0, fc, fd, fe, o1, bm, cz, o2, cA, jc, jd, je, ff int32
	var jf, cB, jg, o3, jh, o4, ji, o5, o6, o7, jj, jk, fg, fh, jl, F int32
	var p, cC, fi, fj, fk, fl, fm, cD, fn, cE, fo, fp, cF, jm, jn, cG int32
	var o8, jo, cH, o9, pa, jp, jq, fq, fr, fs, ft, pb, jr, pc, js, pd int32
	var jt, ju, fu, fv, jv, fw, jw, jx, pe, pf, jy, jz, fx, fy, fz, jA int32
	var jB, jC, pg, q, jD, jE, fA, jF, aJ, jG, bn, fB, jH, jI, aK, bo int32
	var jJ, aL, bp, ph, jK, fC, jL, bq, fD, cI, fE, aM, jM, jN, jO, fF int32
	var br, jP, aN, jQ, jR, jS, bs, fG, jT, aO, jU, jV, jW, fH, fI, jX int32
	var jY, jZ, j0, j1, cJ, fJ, aP, pi, j2, fK, fL, j3, j4, cK, j5, j6 int32
	var fM, pj, j7, j8, pk, j9, ka, pl, fN, kb, fO, kc, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, cL, f6, bt int32
	var f7, f8, f9, cM, ga, gb, gc, pm, kd, ke, cN, gd, ge, gf, pn, cO int32
	var cP, po, kf, pp, pq, kg, kh, gg, pr, ps, pt, cQ, gh, pu, cR, pv int32
	var cS, pw, gi, gj, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, px, cT, kv, py, pz, pA, pB, gk, gl, gm, kw, kx, cU, pC, ky int32
	var gn, pD, gp, gq, kz, kA, kB, pE, r, kC, kD, gr, kE, aQ, kF, bu int32
	var gs, kG, kH, aR, bv, kI, aS, bw, pF, kJ, gt, kK, bx, gu, cV, gv int32
	var aT, kL, kM, kN, gw, by, kO, aU, kP, kQ, kR, bz, gx, kS, aV, kT int32
	var kU, kV, gy, gz, kW, kX, kY, kZ, k0, cW, gA, aW, pG, k1, gB, gC int32
	var k2, k3, cX, k4, k5, gD, pH, k6, k7, pI, k8, k9, pJ, gE, la, gF int32
	var lb, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cY, gX, bA, gY, gZ, g0, cZ, g1, g2, g3, pK, lc, ld, c0 int32
	var g4, g5, g6, pL, c1, c2, pM, le, pN, pO, lf, lg, lh, li, lj, pP int32
	var lk, g7, pQ, o, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, bB int32
	var p2, c3, ll, c4, p3, p4, p5, g8, g9, ag, p6, L, p7, p8, lm, p9 int32
	var qa, ln, qb, qc, lo, qd, qe, lp, lq, e, qf, qg, qh, G, c5, ha int32
	var lr, qi, hb, hc, hd, he, c6, c7, ls, qj, lt, lu, hf, hg, c8, hh int32
	var hi, qk, c9, ql, hj, qm, qn, qo, lv, hk, lw, lx, ly, ah, N, da int32
	var hl, db, qp, dc, dd, qq, de, qr, df, qs, dg, hm, ai, bC, aX, hn int32
	var bD, ho, qt, qu, qv, qw, lz, hp, lA, lB, dh, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, qx, lQ, qy, O, lR, di, qz int32
	var lS, qA, lT, qB, lU, qC, lV, hq, lW, hr, lX, lY, lZ, dj, l4, aY int32
	var hs, P, Q, l5, dk, qD, l6, qE, l7, qF, l8, qG, ht, R, l9, dl int32
	var qH, ma, qI, mb, qJ, mc, qK, bE, qL, hu, qM, md, qN, me, mf, aZ int32
	var mg, mh, mi, qO, qP, mj, bF, hv, qQ, qR, hw, hx, mk, hy, bG, dm int32
	var ml, mm, qS, mn, mo, mp, hz, mq, hA, hB, dn, hC, hD, qT, mr, hE int32
	var hF, H, I, hG, do, hH, ms, s, mt, hI, dp, dq, S, dr, qU, mu int32
	var mv, t, qV, qW, qX, qY, qZ, q0, q1, q2, q3, mw, hJ, mx, my, mz int32
	var mA, q4, mB, hK, mC, hL, hM, q5, q6, a0, q7, q8, hN, ds, hO, bH int32
	var dt, q9, hP, ra, rb, rc, bI, rd, mD, re, rf, mE, bJ, hQ, du, hR int32
	var mF, mG, mH, mI, mJ, hS, aj, dv, dw, dx, T, a1, bK, rg, bL, rh int32
	var hT, mK, ri, mL, mM, mN, mO, hU, rj, mP, mQ, dy, rk, mR, mS, hV int32
	var rl, u, ak, a2, bM, rm, hW, rn, mT, mU, mV, mW, hX, ro, mX, mY int32
	var dz, rp, mZ, m0, hY, m1, rq, rr, rs, hZ, rt, ru, i, dA, m2, a3 int32
	var bN, h0, m3, m4, rv, rw, m5, dB, rx, m6, m7, dC, h1, ry, rz, rA int32
	var rB, rC, rD, rE, m8, h2, dD, rF, m9, rG, rH, rI, rJ, rK, rL, bO int32
	var bP, na, bQ, rM, nb, rN, nc, rO, rP, rQ, rR, al, rS, rT, nd, h3 int32
	var h4, ne, rU, nf, rV, rW, h5, ng, rX, nh, a4, v, rY, dE, h6, ni int32
	var rZ, r0, nj, r1, nk, r2, r3, h7 int32
	var nl int64
	var nm, h8, h9, nn, no, np, nq float64
	_, _, _ = of, og, qU
	J = 0
	if l3 != 0 {
		goto as
	}
	nu = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if nu == 0 {
		goto d
	}
	c = l0
	dF = l0 + 7224
at:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	if 0 <= U {
		goto au
	}
	dG = 256
av:
	if l2 < dG {
		goto aw
	}
	j = dG
ax:
	if l3 == 0 {
		goto ay
	}
	nF = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[78])))
	if nF != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn15762(m, c)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
az:
	lk = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[79])))
	if lk != 0 {
		goto aA
	}
	g7 = 2
aB:
	pQ = m.G0
	o = pQ - 1072
	m.G0 = o
	base.MemoryFill(m, o+48, int32(0), int32(1024))
	if uint32(j-257) <= 4294967039 {
		goto aC
	}
	pS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	pT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	pU = Fn15752(m, pS, pT)
	b = m.M
	a = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU != 0 {
		i = J
		goto b
	}
	pW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	pX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	pY = Fn15752(m, pW*pX, 4)
	b = m.M
	a = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	if pY != 0 {
		i = J
		goto b
	}
	p0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p1 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	bB = Fn5044(m, p0*p1<<2)
	b = m.M
	a = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if bB == 0 {
		i = J
		goto b
	}
	if g7 <= 0 {
		goto aD
	}
	c3 = g7
aE:
	ll = bB
	c4 = J
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p3 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c4 < p3 {
		goto aG
	}
	m.StepsLeft = a - 1
	e = Fn5044(m, 8340)
	b = m.M
	a = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	qg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = e + 1040
	c5 = 0
	base.MemoryFill(m, G, c5, int32(5120))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c3
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[80]))) = bB
	ha = qg * qh << 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = ha
	lr = e + 6160
	qi = base.I32_div_u_s(int32(65536), j)
	hb = c5
	hc = j
	hd = c5
	he = c5
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hc != 0 {
		goto aI
	}
	qj = base.I32_div_s(c3-1, int32(3))
	*(*int32)(unsafe.Add(b, uint32(e))) = qj + 30
	lt = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[80])))
	lu = 0
	hf = e + 8208
	hg = hf
	c8 = lu
	hh = lu
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c8 != 32 {
		goto aK
	}
	hi = 32
	*(*int32)(unsafe.Add(b, uint32(o)+32)) = hi
	m.StepsLeft = a - 1
	Fn15758(m, 5, 9057295, o+hi)
	b = m.M
	a = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	c9 = base.I32_div_s(ha, c3<<2)
	ql = base.I32_div_s(c9, int32(100))
	hj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	qm = base.I32_rem_s(hj, int32(499))
	if qm != 0 {
		hk = 1996
		goto o
	}
	qn = base.I32_rem_s(hj, int32(491))
	if qn != 0 {
		hk = 1964
		goto o
	}
	qo = base.I32_rem_s(hj, int32(487))
	if qo != 0 {
		goto aL
	}
	lv = 2012
aM:
	hk = lv
o:
	if uint32(c9+99) < 199 {
		goto aN
	}
	lw = ql
aO:
	lx = 0
	if lx < c9 {
		goto aP
	}
	ly = lx
aQ:
	ah = lt
	N = 1024
	da = hi
	hl = 2048
	db = J
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if db != ly {
		goto aR
	}
	*(*float64)(unsafe.Add(b, uint32(o)+16)) = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(N), float32(0.0009765625)))
	m.StepsLeft = a - 1
	Fn15758(m, 5, 9076294, o+16)
	b = m.M
	a = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if hw < hx {
		goto aS
	}
	mk = hw
aT:
	hy = G
	bG = hw
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mk == bG {
		goto aV
	}
	dm = 0
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dm != 16 {
		goto aX
	}
	mp = 20
	*(*int32)(unsafe.Add(b, uint32(e+bG*mp)+1056)) = bG
	hy = hy + mp
	bG = bG + 1
	goto aU
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return h7
c:
	if v == 0 {
		h7 = a4
		goto g
	}
	rY = *(*int32)(unsafe.Add(b, uint32(v)))
	if rY == 0 {
		goto h
	}
	dE = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(v)))
	if dE == 128 {
		goto aZ
	}
	ni = *(*int32)(unsafe.Add(b, uint32(h6+dE)))
	if ni != 0 {
		goto a0
	}
a1:
	dE = dE + 4
	goto aY
a2:
	m.StepsLeft = a - 1
	Fn15762(m, c)
	b = m.M
	a = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	nh = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = nh
	a4 = nh
	v = al
	goto c
i:
	ng = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = ng
	a4 = ng
	v = h5
	goto c
e:
	rS = *(*int32)(unsafe.Add(b, uint32(dF)))
	if rS == 0 {
		goto a3
	}
	if l3 != 0 {
		goto a2
	}
	rT = *(*int32)(unsafe.Add(b, uint32(c)))
	if rT == 0 {
		h5 = al
		goto i
	}
	nd = 0
	h3 = nd
	h4 = nd
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ne = *(*int32)(unsafe.Add(b, uint32(c)))
	rU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if rU <= h3 {
		goto a5
	}
	nf = *(*int32)(unsafe.Add(b, uint32(ne+h4)))
	if nf != 0 {
		goto a6
	}
a7:
	h3 = h3 + 1
	h4 = h4 + 4
	goto a4
q:
	al = 0
	goto e
d:
	m.StepsLeft = a
	return 1
r:
	nR = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dU = nR*6 + 12
	m.StepsLeft = a - 1
	dV = Fn15756(m, nL, dU)
	b = m.M
	a = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dV
	if dV == 0 {
		al = f
		goto e
	}
	if dU != 0 {
		goto a8
	}
a9:
	in = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = in
	bX = in
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bX != 128 {
		goto bb
	}
	io = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ip = 0
	if ip < io {
		goto bc
	}
	iq = ip
bd:
	nU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bY = 0
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bY != iq {
		goto bf
	}
	m.StepsLeft = a - 1
	nY = Fn15752(m, j, 32)
	b = m.M
	a = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	if nY != 0 {
		bm = am
		goto j
	}
	m.StepsLeft = a - 1
	g = Fn5044(m, j<<5)
	b = m.M
	a = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if g == 0 {
		bm = am
		goto j
	}
	nl = 133143986176
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = nl
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 270582939648
	*(*int64)(unsafe.Add(b, uint32(g))) = nl
	w = *(*int32)(unsafe.Add(b, uint32(g)+20))
	k = *(*int32)(unsafe.Add(b, uint32(g)+16))
	W = *(*int32)(unsafe.Add(b, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(b, uint32(g)+8))
	X = *(*int32)(unsafe.Add(b, uint32(f)))
	a7 = *(*int32)(unsafe.Add(b, uint32(g)+4))
	dZ = *(*int32)(unsafe.Add(b, uint32(g)))
	if a7 <= dZ {
		goto s
	}
	an = dZ
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a7 < an {
		goto s
	}
	b0 = a6
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b0 <= W {
		goto bi
	}
	an = an + 1
	goto bg
bj:
	nQ = *(*int32)(unsafe.Add(b, uint32(dF)))
	if nQ == 0 {
		h7 = J
		goto g
	}
	h5 = J
	goto i
bk:
	bW = 0
	nO = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	nP = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15796(m, a5, l0, bW, bW, bW, bW, nO, nP)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	goto d
bl:
	nv = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if nv == 0 {
		goto bk
	}
	c = a5
	dF = l0 + 7224
	goto at
as:
	nr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ns = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a5 = Fn15760(m, nr, ns)
	b = m.M
	a = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	if a5 != 0 {
		goto bl
	}
	goto f
a:
	m.StepsLeft = a
	return 0
au:
	dG = 255
	goto av
aw:
	j = l2
	goto ax
m:
	m.StepsLeft = a - 1
	f = Fn5045(m, 20, 1)
	b = m.M
	a = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	dH = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dH
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dH
	m.StepsLeft = a - 1
	am = Fn5044(m, 128)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	dI = dH
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	id = dI + 4
	if id != 132 {
		goto bn
	}
	m.StepsLeft = a - 1
	nL = Fn5044(m, 6)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn5044(m, 2044)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = V
	if V == 0 {
		goto r
	}
	dJ = V + 1020
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dJ
	ig = 0
	bS = ig
	dK = dJ
	dL = ig
	dM = dJ
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bS == 16 {
		goto bp
	}
	*(*int32)(unsafe.Add(b, uint32(dM))) = bS
	*(*int32)(unsafe.Add(b, uint32(dK))) = dL
	il = 4
	im = 1
	bS = bS + im
	dK = dK - il
	dL = dL - im
	dM = dM + il
	goto bo
bq:
	nH = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[78])))
	if nH == 2 {
		goto az
	}
	goto m
ay:
	nw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ia = Fn5045(m, 4, nw)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ia
	if ia == 0 {
		goto bj
	}
	bR = 0
	ib = -1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ic = ib + 1
	ny = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ny <= ic {
		goto bq
	}
	nz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	nA = Fn5045(m, 1, nz)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(nC+bR))) = nA
	nD = *(*int32)(unsafe.Add(b, uint32(c)))
	nE = *(*int32)(unsafe.Add(b, uint32(nD+bR)))
	if nE != 0 {
		bR = bR + 4
		ib = ic
		goto br
	}
	goto q
bn:
	m.StepsLeft = a - 1
	ie = Fn5044(m, 4096)
	b = m.M
	a = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(dI+am))) = ie
	if ie != 0 {
		dI = id
		goto bm
	}
	al = f
	goto e
bp:
	ih = 16
	dN = ih
	dO = ih
	dQ = V + 956
	dS = V + 1084
	bT = dN
	bU = dO
	dP = dQ
	dR = dS
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bT != 48 {
		*(*int32)(unsafe.Add(b, uint32(dR))) = bU
		*(*int32)(unsafe.Add(b, uint32(dP))) = 0 - bU
		ij = 4
		ik = 1
		dN = bT + ik
		dO = bU + bT&ik
		dQ = dP - ij
		dS = dR + ij
		bT = dN
		bU = dO
		dP = dQ
		dR = dS
		goto bs
	}
	bV = 828
	dT = V + 1212
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bV == -4 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(dT))) = 32
	*(*int32)(unsafe.Add(b, uint32(bV+V))) = -32
	ii = 4
	bV = bV - ii
	dT = dT + ii
	goto bt
a8:
	base.MemoryFill(m, dV, int32(0), dU)
	goto a9
bb:
	nT = *(*int32)(unsafe.Add(b, uint32(am+bX)))
	base.MemoryFill(m, nT, int32(0), int32(4096))
	bX = bX + 4
	goto ba
bc:
	iq = io
	goto bd
bf:
	nV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[81])))
	nW = *(*int32)(unsafe.Add(b, uint32(nV+bY<<2)))
	dW = nU
	dX = nW
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 < dW) {
		bY = bY + 1
		goto be
	}
	ir = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	is = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(dX)))
	if base.B2i32(is <= ir)&base.B2i32(ir == bZ) == is {
		goto bv
	}
bw:
	dW = dW - 1
	dX = dX + 4
	goto bu
bv:
	nX = *(*int32)(unsafe.Add(b, uint32(am+int32(uint32(bZ)>>17)&124)))
	it = nX + int32(uint32(bZ)>>4)&4032 + int32(uint32(bZ)>>2)&62
	iu = int32(*(*uint16)(unsafe.Add(b, uint32(it))))
	dY = iu + 1
	if dY != dY&65535 {
		goto bx
	}
	iv = dY
by:
	*(*uint16)(unsafe.Add(b, uint32(it))) = uint16(iv)
	goto bw
bx:
	iv = iu
	goto by
j:
	cz = 0
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cz != 128 {
		goto bA
	}
	if l1 != 0 {
		goto bB
	}
	ks = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	kt = 0
	if kt < ks {
		goto bC
	}
	ku = kt
bD:
	px = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cT = 0
bE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cT == ku {
		goto t
	}
	kv = cT << 2
	py = *(*int32)(unsafe.Add(b, uint32(c)))
	pz = *(*int32)(unsafe.Add(b, uint32(kv+py)))
	pA = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[81])))
	pB = *(*int32)(unsafe.Add(b, uint32(pA+kv)))
	gk = px
	gl = pz
	gm = pB
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < gk {
		goto bG
	}
	cT = cT + 1
	goto bE
bH:
	iz = 1
	if j <= iz {
		goto bI
	}
	ei = j
bJ:
	K = 1
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K != ei {
		goto bL
	}
	cc = ei
bM:
	iJ = c + 1040
	iK = c + 16
	iL = c + 3088
	iM = c + 2064
	bb = 0
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cc != bb {
		goto bO
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = cc
	iV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	if 0 <= iV {
		goto bP
	}
bQ:
	m.StepsLeft = a - 1
	Fn4984(m, g)
	b = m.M
	a = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(b, uint32(f)))
	bm = ou
	goto j
u:
	if a7 <= x {
		goto v
	}
	ao = a7
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao < x {
		goto v
	}
	b1 = a6
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b1 <= W {
		goto bT
	}
	ao = ao - 1
	goto bR
s:
	x = dZ
	goto u
bi:
	n1 = *(*int32)(unsafe.Add(b, uint32(X+an<<2)))
	d0 = k
	d1 = n1 + b0<<6 + k<<1
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d0 <= w) {
		b0 = b0 + 1
		goto bh
	}
	n2 = int32(*(*uint16)(unsafe.Add(b, uint32(d1))))
	if n2 == 0 {
		d0 = d0 + 1
		d1 = d1 + 2
		goto bU
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = an
	x = an
	goto u
w:
	if W <= a6 {
		goto x
	}
	ap = a6
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W < ap {
		goto x
	}
	b2 = x
bW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 <= Y {
		goto bX
	}
	ap = ap + 1
	goto bV
v:
	Y = a7
	goto w
bT:
	n3 = *(*int32)(unsafe.Add(b, uint32(X+ao<<2)))
	d2 = k
	d3 = n3 + b1<<6 + k<<1
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d2 <= w) {
		b1 = b1 + 1
		goto bS
	}
	n4 = int32(*(*uint16)(unsafe.Add(b, uint32(d3))))
	if n4 == 0 {
		d2 = d2 + 1
		d3 = d3 + 2
		goto bY
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = ao
	Y = ao
	goto w
y:
	if W <= y {
		goto z
	}
	aq = W
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq < y {
		goto z
	}
	b3 = x
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b3 <= Y {
		goto b1
	}
	aq = aq - 1
	goto bZ
x:
	y = a6
	goto y
bX:
	n5 = *(*int32)(unsafe.Add(b, uint32(X+b2<<2)))
	d4 = k
	d5 = n5 + ap<<6 + k<<1
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d4 <= w) {
		b2 = b2 + 1
		goto bW
	}
	n6 = int32(*(*uint16)(unsafe.Add(b, uint32(d5))))
	if n6 == 0 {
		d4 = d4 + 1
		d5 = d5 + 2
		goto b2
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = ap
	y = ap
	goto y
A:
	if w <= k {
		goto B
	}
	ar = k
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < ar {
		goto B
	}
	b4 = x
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b4 <= Y {
		goto b5
	}
	ar = ar + 1
	goto b3
z:
	a8 = W
	goto A
b1:
	n7 = *(*int32)(unsafe.Add(b, uint32(X+b3<<2)))
	d6 = k
	d7 = n7 + aq<<6 + k<<1
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d6 <= w) {
		b3 = b3 + 1
		goto b0
	}
	n8 = int32(*(*uint16)(unsafe.Add(b, uint32(d7))))
	if n8 == 0 {
		d6 = d6 + 1
		d7 = d7 + 2
		goto b6
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = aq
	a8 = aq
	goto A
C:
	if w <= as {
		goto D
	}
	at = w
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if at < as {
		goto D
	}
	b5 = x
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b5 <= Y {
		goto b9
	}
	at = at - 1
	goto b7
B:
	as = k
	goto C
b5:
	n9 = *(*int32)(unsafe.Add(b, uint32(X+b4<<2)))
	d8 = y
	d9 = n9 + y<<6 + ar<<1
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d8 <= a8) {
		b4 = b4 + 1
		goto b4
	}
	oa = int32(*(*uint16)(unsafe.Add(b, uint32(d9))))
	if oa == 0 {
		d8 = d8 + 1
		d9 = d9 - -64
		goto ca
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = ar
	as = ar
	goto C
E:
	iw = (a8 - y) * 12
	ix = (Y - x) << 4
	iy = (ec - as) << 3
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = iw*iw + ix*ix + iy*iy
	ed = 0
	b6 = x
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b6 <= Y {
		goto cc
	}
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = ed
	goto bH
D:
	ec = w
	goto E
b9:
	ob = *(*int32)(unsafe.Add(b, uint32(X+b5<<2)))
	ea = y
	eb = ob + y<<6 + at<<1
cd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ea <= a8) {
		b5 = b5 + 1
		goto b8
	}
	oc = int32(*(*uint16)(unsafe.Add(b, uint32(eb))))
	if oc == 0 {
		ea = ea + 1
		eb = eb - -64
		goto cd
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = at
	ec = at
	goto E
ce:
	ed = ee
	b6 = b6 + 1
	goto cb
cc:
	ee = ed
	b7 = y
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8 < b7 {
		goto ce
	}
	od = *(*int32)(unsafe.Add(b, uint32(X+b6<<2)))
	ef = od + b7<<6 + as<<1
	eg = ee
	eh = as
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eh <= ec) {
		ee = eg
		b7 = b7 + 1
		goto cf
	}
	oe = int32(*(*uint16)(unsafe.Add(b, uint32(ef))))
	ef = ef + 2
	eg = eg + base.B2i32(oe != 0)
	eh = eh + 1
	goto cg
bI:
	ei = iz
	goto bJ
ch:
	h = g + K<<5
	ov = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = ov
	ow = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = ow
	ox = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = ox
	oy = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(h))) = oy
	oz = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = oz
	eA = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = eA
	iW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	iX = *(*int32)(unsafe.Add(b, uint32(d)))
	eB = (iW - iX) << 4
	iY = *(*int32)(unsafe.Add(b, uint32(d)+12))
	iZ = *(*int32)(unsafe.Add(b, uint32(d)+8))
	eC = (iY - iZ) * 12
	i0 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if eC < eB {
		goto ci
	}
	i1 = eC
cj:
	if i1 < (i0-eA)<<3 {
		goto ck
	}
	i2 = base.B2i32(eB <= eC)
cl:
	switch i2 - 1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	i3 = base.I32_div_s(iW+iX, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i3
	*(*int32)(unsafe.Add(b, uint32(h))) = i3 + 1
F:
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	bh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	eD = *(*int32)(unsafe.Add(b, uint32(d)))
	if bh <= eD {
		goto G
	}
	av = eD
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh < av {
		goto G
	}
	cj = bg
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cj <= aa {
		goto cq
	}
	av = av + 1
	goto co
bL:
	if K<<1 <= j {
		goto cr
	}
	iG = 0
	ca = g
	el = iG
	em = K
	ba = iG
cs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if em == 0 {
		d = el
		goto H
	}
	cb = *(*int32)(unsafe.Add(b, uint32(ca+24)))
	og = base.B2i32(ba < cb)
	if ba < cb {
		goto ct
	}
	iH = ba
cu:
	if ba < cb {
		goto cv
	}
	iI = el
cw:
	ca = ca + 32
	el = iI
	em = em - 1
	ba = iH
	goto cs
H:
	if d != 0 {
		goto ch
	}
	cc = K
	goto bM
cr:
	iA = 0
	a9 = g
	b8 = iA
	ej = K
	b9 = iA
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ej == 0 {
		d = b8
		goto H
	}
	iB = *(*int32)(unsafe.Add(b, uint32(a9+28)))
	if b9 < iB {
		goto cy
	}
	iE = b8
	iF = b9
cz:
	a9 = a9 + 32
	b8 = iE
	ej = ej - 1
	b9 = iF
	goto cx
cy:
	ek = *(*int32)(unsafe.Add(b, uint32(a9+24)))
	of = base.B2i32(0 < ek)
	if 0 < ek {
		goto cA
	}
	iC = b8
cB:
	if 0 < ek {
		goto cC
	}
	iD = b9
cD:
	iE = iC
	iF = iD
	goto cz
cA:
	iC = a9
	goto cB
cC:
	iD = iB
	goto cD
ct:
	iH = cb
	goto cu
cv:
	iI = ca
	goto cw
bO:
	au = g + bb<<5
	en = *(*int32)(unsafe.Add(b, uint32(au)+16))
	oh = *(*int32)(unsafe.Add(b, uint32(au)+20))
	oi = *(*int32)(unsafe.Add(b, uint32(au)+12))
	oj = *(*int32)(unsafe.Add(b, uint32(au)+8))
	ok = *(*int32)(unsafe.Add(b, uint32(au)+4))
	ol = *(*int32)(unsafe.Add(b, uint32(au)))
	om = *(*int32)(unsafe.Add(b, uint32(f)))
	cd = 0
	Z = cd
	eo = cd
	ep = cd
	eq = cd
	bc = ol
cE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc <= ok {
		goto cF
	}
	if Z == 0 {
		goto cG
	}
	ez = Z >> 1
	oo = base.I32_div_s(eq+ez, Z)
	op = base.I32_div_s(ez+eo, Z)
	oq = base.I32_div_s(ez+ep, Z)
	iS = op
	iT = oo
	iU = oq
cH:
	ci = bb << 2
	*(*int32)(unsafe.Add(b, uint32(iJ+ci))) = iS
	*(*int32)(unsafe.Add(b, uint32(ci+iK))) = iU
	*(*int32)(unsafe.Add(b, uint32(ci+iM))) = iT
	*(*int32)(unsafe.Add(b, uint32(ci+iL))) = 0
	bb = bb + 1
	goto bN
cF:
	er = Z
	es = eo
	et = ep
	bd = oj
	eu = eq
cI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(bd <= oi) {
		Z = er
		eo = es
		ep = et
		eq = eu
		bc = bc + 1
		goto cE
	}
	on = *(*int32)(unsafe.Add(b, uint32(om+bc<<2)))
	iN = 2
	ev = en
	ew = on + bd<<6 + en<<1
	ce = er
	cf = es
	ex = en<<3 | 4
	cg = et
	ch = eu
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ev <= oh) {
		er = ce
		es = cf
		et = cg
		bd = bd + 1
		eu = ch
		goto cI
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(ew))))
	if be != 0 {
		goto cK
	}
	iO = ce
	iP = cf
	iQ = cg
	iR = ch
cL:
	ev = ev + 1
	ew = ew + 2
	ce = iO
	cf = iP
	ex = ex + 8
	cg = iQ
	ch = iR
	goto cJ
cK:
	iO = ce + be
	iP = be*(bd<<(uint(iN)%32)|iN) + cf
	iQ = be*(bc<<3|4) + cg
	iR = ex*be + ch
	goto cL
cG:
	ey = 255
	iS = ey
	iT = ey
	iU = ey
	goto cH
bP:
	bf = cc << 2
	*(*int32)(unsafe.Add(b, uint32(iK+bf))) = int32(uint32(iV)>>16) & 255
	or = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[82]))))
	*(*int32)(unsafe.Add(b, uint32(bf+iJ))) = or
	os = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[26]))))
	*(*int32)(unsafe.Add(b, uint32(bf+c)+uint32(_consts[83]))) = 127
	*(*int32)(unsafe.Add(b, uint32(bf+iM))) = os
	*(*int32)(unsafe.Add(b, uint32(bf+iL))) = 0
	goto bQ
cn:
	i5 = base.I32_div_s(eA+i0, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = i5
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = i5 + 1
	goto F
cm:
	i4 = base.I32_div_s(iZ+iY, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i4
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = i4 + 1
	goto F
ci:
	i1 = eB
	goto cj
ck:
	i2 = 2
	goto cl
cM:
	C = *(*int32)(unsafe.Add(b, uint32(h)+20))
	n = *(*int32)(unsafe.Add(b, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(b, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(b, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	bk = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eW = *(*int32)(unsafe.Add(b, uint32(h)))
	if bk <= eW {
		goto I
	}
	aC = eW
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bk < aC {
		goto I
	}
	cr = bj
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cr <= ad {
		goto cP
	}
	aC = aC + 1
	goto cN
J:
	if bh <= A {
		goto K
	}
	aw = bh
cQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw < A {
		goto K
	}
	ck = bg
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ck <= aa {
		goto cS
	}
	aw = aw - 1
	goto cQ
G:
	A = eD
	goto J
cq:
	oA = *(*int32)(unsafe.Add(b, uint32(ab+av<<2)))
	eE = l
	eF = oA + cj<<6 + l<<1
cT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eE <= z) {
		cj = cj + 1
		goto cp
	}
	oB = int32(*(*uint16)(unsafe.Add(b, uint32(eF))))
	if oB == 0 {
		eE = eE + 1
		eF = eF + 2
		goto cT
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = av
	A = av
	goto J
L:
	if aa <= bg {
		goto M
	}
	ax = bg
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa < ax {
		goto M
	}
	cl = A
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cl <= ac {
		goto cW
	}
	ax = ax + 1
	goto cU
K:
	ac = bh
	goto L
cS:
	oC = *(*int32)(unsafe.Add(b, uint32(ab+aw<<2)))
	eG = l
	eH = oC + ck<<6 + l<<1
cX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eG <= z) {
		ck = ck + 1
		goto cR
	}
	oD = int32(*(*uint16)(unsafe.Add(b, uint32(eH))))
	if oD == 0 {
		eG = eG + 1
		eH = eH + 2
		goto cX
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aw
	ac = aw
	goto L
N:
	if aa <= B {
		goto O
	}
	ay = aa
cY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ay < B {
		goto O
	}
	cm = A
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cm <= ac {
		goto c0
	}
	ay = ay - 1
	goto cY
M:
	B = bg
	goto N
cW:
	oE = *(*int32)(unsafe.Add(b, uint32(ab+cl<<2)))
	eI = l
	eJ = oE + ax<<6 + l<<1
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eI <= z) {
		cl = cl + 1
		goto cV
	}
	oF = int32(*(*uint16)(unsafe.Add(b, uint32(eJ))))
	if oF == 0 {
		eI = eI + 1
		eJ = eJ + 2
		goto c1
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = ax
	B = ax
	goto N
P:
	if z <= l {
		goto Q
	}
	az = l
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z < az {
		goto Q
	}
	cn = A
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cn <= ac {
		goto c4
	}
	az = az + 1
	goto c2
O:
	bi = aa
	goto P
c0:
	oG = *(*int32)(unsafe.Add(b, uint32(ab+cm<<2)))
	eK = l
	eL = oG + ay<<6 + l<<1
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eK <= z) {
		cm = cm + 1
		goto cZ
	}
	oH = int32(*(*uint16)(unsafe.Add(b, uint32(eL))))
	if oH == 0 {
		eK = eK + 1
		eL = eL + 2
		goto c5
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ay
	bi = ay
	goto P
R:
	if z <= aA {
		goto S
	}
	aB = z
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB < aA {
		goto S
	}
	co = A
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if co <= ac {
		goto c8
	}
	aB = aB - 1
	goto c6
Q:
	aA = l
	goto R
c4:
	oI = *(*int32)(unsafe.Add(b, uint32(ab+cn<<2)))
	eM = B
	eN = oI + B<<6 + az<<1
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eM <= bi) {
		cn = cn + 1
		goto c3
	}
	oJ = int32(*(*uint16)(unsafe.Add(b, uint32(eN))))
	if oJ == 0 {
		eM = eM + 1
		eN = eN - -64
		goto c9
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = az
	aA = az
	goto R
T:
	i6 = (bi - B) * 12
	i7 = (ac - A) << 4
	i8 = (eQ - aA) << 3
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i6*i6 + i7*i7 + i8*i8
	eR = 0
	cp = A
da:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cp <= ac {
		goto db
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = eR
	goto cM
S:
	eQ = z
	goto T
c8:
	oK = *(*int32)(unsafe.Add(b, uint32(ab+co<<2)))
	eO = B
	eP = oK + B<<6 + aB<<1
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eO <= bi) {
		co = co + 1
		goto c7
	}
	oL = int32(*(*uint16)(unsafe.Add(b, uint32(eP))))
	if oL == 0 {
		eO = eO + 1
		eP = eP - -64
		goto dc
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = aB
	eQ = aB
	goto T
dd:
	eR = eS
	cp = cp + 1
	goto da
db:
	eS = eR
	cq = B
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi < cq {
		goto dd
	}
	oM = *(*int32)(unsafe.Add(b, uint32(ab+cp<<2)))
	eT = oM + cq<<6 + aA<<1
	eU = eS
	eV = aA
df:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eV <= eQ) {
		eS = eU
		cq = cq + 1
		goto de
	}
	oN = int32(*(*uint16)(unsafe.Add(b, uint32(eT))))
	eT = eT + 2
	eU = eU + base.B2i32(oN != 0)
	eV = eV + 1
	goto df
dg:
	K = K + 1
	goto bK
U:
	if bk <= D {
		goto V
	}
	aD = bk
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD < D {
		goto V
	}
	cs = bj
di:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cs <= ad {
		goto dj
	}
	aD = aD - 1
	goto dh
I:
	D = eW
	goto U
cP:
	oO = *(*int32)(unsafe.Add(b, uint32(ae+aC<<2)))
	eX = n
	eY = oO + cr<<6 + n<<1
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eX <= C) {
		cr = cr + 1
		goto cO
	}
	oP = int32(*(*uint16)(unsafe.Add(b, uint32(eY))))
	if oP == 0 {
		eX = eX + 1
		eY = eY + 2
		goto dk
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = aC
	D = aC
	goto U
W:
	if ad <= bj {
		goto X
	}
	aE = bj
dl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < aE {
		goto X
	}
	ct = D
dm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ct <= af {
		goto dn
	}
	aE = aE + 1
	goto dl
V:
	af = bk
	goto W
dj:
	oQ = *(*int32)(unsafe.Add(b, uint32(ae+aD<<2)))
	eZ = n
	e0 = oQ + cs<<6 + n<<1
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eZ <= C) {
		cs = cs + 1
		goto di
	}
	oR = int32(*(*uint16)(unsafe.Add(b, uint32(e0))))
	if oR == 0 {
		eZ = eZ + 1
		e0 = e0 + 2
		goto do
	}
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = aD
	af = aD
	goto W
Y:
	if ad <= E {
		goto Z
	}
	aF = ad
dp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF < E {
		goto Z
	}
	cu = D
dq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cu <= af {
		goto dr
	}
	aF = aF - 1
	goto dp
X:
	E = bj
	goto Y
dn:
	oS = *(*int32)(unsafe.Add(b, uint32(ae+ct<<2)))
	e1 = n
	e2 = oS + aE<<6 + n<<1
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e1 <= C) {
		ct = ct + 1
		goto dm
	}
	oT = int32(*(*uint16)(unsafe.Add(b, uint32(e2))))
	if oT == 0 {
		e1 = e1 + 1
		e2 = e2 + 2
		goto ds
	}
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = aE
	E = aE
	goto Y
aa:
	if C <= n {
		goto ab
	}
	aG = n
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C < aG {
		goto ab
	}
	cv = D
du:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cv <= af {
		goto dv
	}
	aG = aG + 1
	goto dt
Z:
	bl = ad
	goto aa
dr:
	oU = *(*int32)(unsafe.Add(b, uint32(ae+cu<<2)))
	e3 = n
	e4 = oU + aF<<6 + n<<1
dw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e3 <= C) {
		cu = cu + 1
		goto dq
	}
	oV = int32(*(*uint16)(unsafe.Add(b, uint32(e4))))
	if oV == 0 {
		e3 = e3 + 1
		e4 = e4 + 2
		goto dw
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aF
	bl = aF
	goto aa
ac:
	if C <= aH {
		goto ad
	}
	aI = C
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI < aH {
		goto ad
	}
	cw = D
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cw <= af {
		goto dz
	}
	aI = aI - 1
	goto dx
ab:
	aH = n
	goto ac
dv:
	oW = *(*int32)(unsafe.Add(b, uint32(ae+cv<<2)))
	e5 = E
	e6 = oW + E<<6 + aG<<1
dA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e5 <= bl) {
		cv = cv + 1
		goto du
	}
	oX = int32(*(*uint16)(unsafe.Add(b, uint32(e6))))
	if oX == 0 {
		e5 = e5 + 1
		e6 = e6 - -64
		goto dA
	}
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = aG
	aH = aG
	goto ac
ae:
	i9 = (bl - E) * 12
	ja = (af - D) << 4
	jb = (e9 - aH) << 3
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = i9*i9 + ja*ja + jb*jb
	fa = 0
	cx = D
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cx <= af {
		goto dC
	}
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = fa
	goto dg
ad:
	e9 = C
	goto ae
dz:
	oY = *(*int32)(unsafe.Add(b, uint32(ae+cw<<2)))
	e7 = E
	e8 = oY + E<<6 + aI<<1
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e7 <= bl) {
		cw = cw + 1
		goto dy
	}
	oZ = int32(*(*uint16)(unsafe.Add(b, uint32(e8))))
	if oZ == 0 {
		e7 = e7 + 1
		e8 = e8 - -64
		goto dD
	}
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = aI
	e9 = aI
	goto ae
dE:
	fa = fb
	cx = cx + 1
	goto dB
dC:
	fb = fa
	cy = E
dF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bl < cy {
		goto dE
	}
	o0 = *(*int32)(unsafe.Add(b, uint32(ae+cx<<2)))
	fc = o0 + cy<<6 + aH<<1
	fd = fb
	fe = aH
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(fe <= e9) {
		fb = fd
		cy = cy + 1
		goto dF
	}
	o1 = int32(*(*uint16)(unsafe.Add(b, uint32(fc))))
	fc = fc + 2
	fd = fd + base.B2i32(o1 != 0)
	fe = fe + 1
	goto dG
bA:
	o2 = *(*int32)(unsafe.Add(b, uint32(bm+cz)))
	base.MemoryFill(m, o2, int32(0), int32(4096))
	cz = cz + 4
	goto bz
t:
	if 0 <= U {
		goto dH
	}
dI:
	lj = 1
	if l3 != 0 {
		a4 = lj
		v = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn16270(m, l0)
	b = m.M
	a = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	a4 = lj
	v = f
	goto c
bB:
	cA = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if cA == 0 {
		al = f
		goto e
	}
	jc = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	jd = 0
	if jd < jc {
		goto dJ
	}
	je = jd
dK:
	ff = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	jf = ff - 1
	cB = 0
dL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cB == je {
		goto t
	}
	jg = cB << 2
	o3 = *(*int32)(unsafe.Add(b, uint32(c)))
	jh = *(*int32)(unsafe.Add(b, uint32(jg+o3)))
	o4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[81])))
	ji = *(*int32)(unsafe.Add(b, uint32(o4+jg)))
	o5 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o5 != 0 {
		goto dM
	}
	o7 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh
	jk = ji
	fg = 1
	fh = 3
	jl = o7
dN:
	F = 0
	p = jl
	cC = jj
	fi = ff
	fj = jk
	fk = F
	fl = F
	fm = F
	cD = F
	fn = F
	cE = F
	fo = F
	fp = F
	cF = F
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < fi {
		goto dP
	}
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(cD)
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(cF)
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(cE)
	cB = cB + 1
	goto dL
dJ:
	je = jc
	goto dK
dM:
	o6 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh + jf
	jk = ji + jf*12
	fg = -1
	fh = -3
	jl = o6 + ff*6 + 6
	goto dN
dP:
	jm = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	jn = 0
	cG = *(*int32)(unsafe.Add(b, uint32(fj)))
	if base.B2i32(jm < jn)|base.B2i32(jm != cG) == jn {
		goto dQ
	}
	jo = 255
	cH = p + fh<<1
	o9 = int32(*(*int16)(unsafe.Add(b, uint32(cH))))
	pa = *(*int32)(unsafe.Add(b, uint32(cA+(fn+o9+8)>>4<<2)))
	jp = pa + int32(uint32(cG)>>16)&jo
	jq = 0
	if jq < jp {
		goto dR
	}
	fq = jq
dS:
	if 255 <= fq {
		goto dT
	}
	fr = fq
dU:
	fs = int32(uint32(fr) >> 3)
	ft = 2
	pb = *(*int32)(unsafe.Add(b, uint32(bm+fs<<(uint(ft)%32))))
	jr = 255
	pc = int32(*(*int16)(unsafe.Add(b, uint32(cH+ft))))
	js = 8
	pd = *(*int32)(unsafe.Add(b, uint32(cA+(fo+pc+js)>>4<<(uint(ft)%32))))
	jt = pd + int32(uint32(cG)>>(uint(js)%32))&jr
	ju = 0
	if ju < jt {
		goto dV
	}
	fu = ju
dW:
	if 255 <= fu {
		goto dX
	}
	fv = fu
dY:
	jv = 2
	fw = int32(uint32(fv) >> (uint(jv) % 32))
	jw = 255
	jx = 4
	pe = int32(*(*int16)(unsafe.Add(b, uint32(cH+jx))))
	pf = *(*int32)(unsafe.Add(b, uint32(cA+(fl+pe+8)>>(uint(jx)%32)<<(uint(jv)%32))))
	jy = pf + cG&jw
	jz = 0
	if jz < jy {
		goto dZ
	}
	fx = jz
d0:
	if 255 <= fx {
		goto d1
	}
	fy = fx
d2:
	fz = int32(uint32(fy) >> 3)
	jA = pb + fw<<6 + fz<<1
	jB = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if jB != 0 {
		goto d3
	}
	jC = 0
	pg = m.G0
	q = pg - 1408
	m.G0 = q
	jD = 3
	jE = fz << (uint(jD) % 32)
	fA = -32
	jF = 4
	aJ = jE&fA | jF
	jG = 28
	bn = jE | jG
	fB = 1
	jH = 2
	jI = fw << (uint(jH) % 32)
	aK = jI&fA | jH
	bo = jI | 30
	jJ = fs << (uint(jD) % 32)
	aL = jJ&fA | jF
	bp = jJ | jG
	ph = *(*int32)(unsafe.Add(b, uint32(f)))
	jK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if jC < jK {
		goto d4
	}
	fC = jC
d5:
	jL = c + 2064
	bq = jL
	fD = fC
	cI = 2147483647
	fE = q + 384
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fD != 0 {
		goto d7
	}
	j1 = 0
	cJ = j1
	fJ = q + 384
	aP = j1
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cJ == fC {
		goto d9
	}
	pi = *(*int32)(unsafe.Add(b, uint32(fJ)))
	if pi <= cI {
		goto ea
	}
	j2 = aP
eb:
	cJ = cJ + 1
	fJ = fJ + 4
	aP = j2
	goto d8
af:
	p = kj
	cC = cC + fg
	fi = fi - 1
	fj = fj + fg<<2
	fk = ki
	fl = kk
	fm = kl
	cD = km
	fn = kn
	cE = ko
	fo = kp
	fp = kq
	cF = kr
	goto dO
dQ:
	o8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(o8)
	*(*int64)(unsafe.Add(b, uint32(p))) = 0
	ki = fk
	kj = p + fh<<1
	kk = fl
	kl = fm
	km = cD
	kn = fn
	ko = cE
	kp = fo
	kq = fp
	kr = cF
	goto af
dR:
	fq = jp
	goto dS
dT:
	fr = jo
	goto dU
dV:
	fu = jt
	goto dW
dX:
	fv = jr
	goto dY
dZ:
	fx = jy
	goto d0
d1:
	fy = jw
	goto d2
d3:
	kg = jB
ec:
	kh = kg&65535 - 1
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(kh)
	gg = kh << 2
	pr = *(*int32)(unsafe.Add(b, uint32(c+16+gg)))
	ps = *(*int32)(unsafe.Add(b, uint32(gg+(c+1040))))
	pt = *(*int32)(unsafe.Add(b, uint32(gg+(c+2064))))
	cQ = fy - pt
	gh = 3
	pu = cQ*gh + cD
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(pu)
	cR = fv - ps
	pv = cR*gh + cF
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(pv)
	cS = fr - pr
	pw = cS*gh + cE
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(pw)
	gi = 7
	gj = 5
	ki = cQ
	kj = cH
	kk = cQ * gi
	kl = cS
	km = cQ*gj + fk
	kn = cS * gi
	ko = cS*gj + fm
	kp = cR * gi
	kq = cR
	kr = cR*gj + fp
	goto af
ed:
	pq = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	kg = pq
	goto ec
d4:
	fC = jK
	goto d5
d9:
	fK = 127
	fL = q + 384
ee:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fK < 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(b, uint32(fL))) = 2147483647
	fK = fK - 1
	fL = fL + 4
	goto ee
d7:
	aM = *(*int32)(unsafe.Add(b, uint32(bq-2048)))
	if aM < aL {
		goto eg
	}
	if bp < aM {
		goto eh
	}
	if (aL+bp)>>(uint(fB)%32) < aM {
		goto ei
	}
	jO = bp
ej:
	fF = jO
	br = 0
ag:
	jP = (aM - fF) << 1
	aN = *(*int32)(unsafe.Add(b, uint32(bq-1024)))
	if aN < aK {
		goto ek
	}
	if bo < aN {
		goto el
	}
	if (aK+bo)>>(uint(fB)%32) < aN {
		goto em
	}
	jS = bo
en:
	bs = br
	fG = jS
ah:
	jT = (aN - fG) * 3
	aO = *(*int32)(unsafe.Add(b, uint32(bq)))
	if aO < aJ {
		goto eo
	}
	if bn < aO {
		goto ep
	}
	if (aJ+bn)>>(uint(fB)%32) < aO {
		goto eq
	}
	jW = bn
er:
	fH = bs
	fI = jW
ai:
	*(*int32)(unsafe.Add(b, uint32(fE))) = fH
	jX = aO - fI
	jY = jT*jT + jP*jP + jX*jX
	if jY < cI {
		goto es
	}
	jZ = cI
et:
	j0 = 4
	bq = bq + j0
	fD = fD - 1
	cI = jZ
	fE = fE + j0
	goto d6
eg:
	jM = (aM - aL) << 1
	fF = bp
	br = jM * jM
	goto ag
eh:
	jN = (aM - bp) << 1
	fF = aL
	br = jN * jN
	goto ag
ei:
	jO = aL
	goto ej
ek:
	jQ = (aN - aK) * 3
	bs = br + jQ*jQ
	fG = bo
	goto ah
el:
	jR = (aN - bo) * 3
	bs = br + jR*jR
	fG = aK
	goto ah
em:
	jS = aK
	goto en
eo:
	jU = aO - aJ
	fH = bs + jU*jU
	fI = bn
	goto ai
ep:
	jV = aO - bn
	fH = bs + jV*jV
	fI = aJ
	goto ai
eq:
	jW = aJ
	goto er
es:
	jZ = jY
	goto et
ea:
	*(*uint8)(unsafe.Add(b, uint32(q+128+aP))) = uint8(cJ)
	j2 = aP + 1
	goto eb
ef:
	j3 = 0
	if j3 < aP {
		goto eu
	}
	j4 = j3
ev:
	cK = 0
ew:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j4 != cK {
		goto ex
	}
	ke = q
	cN = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cN != 4 {
		goto ez
	}
	m.G0 = q + 1408
	goto ed
eu:
	j4 = aP
	goto ev
ex:
	j5 = 3
	j6 = int32(*(*uint8)(unsafe.Add(b, uint32(q+128+cK))))
	fM = j6 << 2
	pj = *(*int32)(unsafe.Add(b, uint32(c+1040+fM)))
	j7 = aK - pj
	j8 = j7 * j5
	pk = *(*int32)(unsafe.Add(b, uint32(fM+(c+16))))
	j9 = aL - pk
	ka = j9 << 1
	pl = *(*int32)(unsafe.Add(b, uint32(fM+jL)))
	fN = aJ - pl
	fO = q + 384
	fP = q
	fR = j8*j8 + ka*ka + fN*fN
	fT = j5
	fV = j9<<6 + 256
	kb = fO
	kc = fP
	fQ = fR
	fS = fT
	fU = fV
eA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fS) {
		cK = cK + 1
		goto ew
	}
	fX = kb
	fZ = 7
	f1 = kc
	f3 = fQ
	f5 = j7*72 + 144
	fW = fX
	fY = fZ
	f0 = f1
	f2 = f3
	f4 = f5
eB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fY) {
		fO = fW
		fP = f0
		fR = fQ + fU
		fT = fS - 1
		fV = fU + 512
		kb = fO
		kc = fP
		fQ = fR
		fS = fT
		fU = fV
		goto eA
	}
	f6 = f2
	f7 = fW
	f9 = fN<<4 - -64
	ga = f0
	gc = 3
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gb) {
		fX = bt
		fZ = fY - 1
		f1 = cM
		f3 = f2 + f4
		f5 = f4 + 288
		fW = fX
		fY = fZ
		f0 = f1
		f2 = f3
		f4 = f5
		goto eB
	}
	pm = *(*int32)(unsafe.Add(b, uint32(bt)))
	if cL < pm {
		goto eD
	}
eE:
	kd = 1
	f6 = cL + f8
	f7 = bt + 4
	f9 = f8 + 128
	ga = cM + kd
	gc = gb - kd
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
	goto eC
eD:
	*(*uint8)(unsafe.Add(b, uint32(cM))) = uint8(j6)
	*(*int32)(unsafe.Add(b, uint32(bt))) = cL
	goto eE
ez:
	gd = ke
	ge = 0
	gf = fw<<6&-512 + fz<<1&-8
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ge == 8 {
		ke = gd
		cN = cN + 1
		goto ey
	}
	pn = *(*int32)(unsafe.Add(b, uint32(ph+fs&1073741820<<2+cN<<2)))
	cO = 0
	cP = gd
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cO == 8 {
		gd = cP
		ge = ge + 1
		gf = gf - -64
		goto eF
	}
	po = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	kf = 1
	pp = po + kf
	*(*uint16)(unsafe.Add(b, uint32(cO+(pn+gf)))) = uint16(pp)
	cO = cO + 2
	cP = cP + kf
	goto eG
bC:
	ku = ks
	goto bD
bG:
	kw = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	kx = 0
	cU = *(*int32)(unsafe.Add(b, uint32(gm)))
	if base.B2i32(kw < kx)|base.B2i32(kw != cU) == kx {
		goto eH
	}
	ky = 31
	gn = int32(uint32(cU)>>19) & ky
	pD = *(*int32)(unsafe.Add(b, uint32(bm+gn<<2)))
	gp = int32(uint32(cU)>>10) & 63
	gq = int32(uint32(cU)>>3) & ky
	kz = pD + gp<<6 + gq<<1
	kA = int32(*(*uint16)(unsafe.Add(b, uint32(kz))))
	if kA != 0 {
		goto eI
	}
	kB = 0
	pE = m.G0
	r = pE - 1408
	m.G0 = r
	kC = 3
	kD = gq << (uint(kC) % 32)
	gr = -32
	kE = 4
	aQ = kD&gr | kE
	kF = 28
	bu = kD | kF
	gs = 1
	kG = 2
	kH = gp << (uint(kG) % 32)
	aR = kH&gr | kG
	bv = kH | 30
	kI = gn << (uint(kC) % 32)
	aS = kI&gr | kE
	bw = kI | kF
	pF = *(*int32)(unsafe.Add(b, uint32(f)))
	kJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if kB < kJ {
		goto eJ
	}
	gt = kB
eK:
	kK = c + 2064
	bx = kK
	gu = gt
	cV = 2147483647
	gv = r + 384
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gu != 0 {
		goto eM
	}
	k0 = 0
	cW = k0
	gA = r + 384
	aW = k0
eN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cW == gt {
		goto eO
	}
	pG = *(*int32)(unsafe.Add(b, uint32(gA)))
	if pG <= cV {
		goto eP
	}
	k1 = aW
eQ:
	cW = cW + 1
	gA = gA + 4
	aW = k1
	goto eN
aj:
	*(*uint8)(unsafe.Add(b, uint32(gl))) = uint8(lg)
	lh = 1
	gk = gk - lh
	gl = gl + lh
	gm = gm + 4
	goto bF
eH:
	pC = *(*int32)(unsafe.Add(b, uint32(c)+12))
	lg = pC
	goto aj
eI:
	lf = kA
eR:
	lg = lf - 1
	goto aj
eS:
	pO = int32(*(*uint8)(unsafe.Add(b, uint32(kz))))
	lf = pO
	goto eR
eJ:
	gt = kJ
	goto eK
eO:
	gB = 127
	gC = r + 384
eT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gB < 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(b, uint32(gC))) = 2147483647
	gB = gB - 1
	gC = gC + 4
	goto eT
eM:
	aT = *(*int32)(unsafe.Add(b, uint32(bx-2048)))
	if aT < aS {
		goto eV
	}
	if bw < aT {
		goto eW
	}
	if (aS+bw)>>(uint(gs)%32) < aT {
		goto eX
	}
	kN = bw
eY:
	gw = kN
	by = 0
ak:
	kO = (aT - gw) << 1
	aU = *(*int32)(unsafe.Add(b, uint32(bx-1024)))
	if aU < aR {
		goto eZ
	}
	if bv < aU {
		goto e0
	}
	if (aR+bv)>>(uint(gs)%32) < aU {
		goto e1
	}
	kR = bv
e2:
	bz = by
	gx = kR
al:
	kS = (aU - gx) * 3
	aV = *(*int32)(unsafe.Add(b, uint32(bx)))
	if aV < aQ {
		goto e3
	}
	if bu < aV {
		goto e4
	}
	if (aQ+bu)>>(uint(gs)%32) < aV {
		goto e5
	}
	kV = bu
e6:
	gy = bz
	gz = kV
am:
	*(*int32)(unsafe.Add(b, uint32(gv))) = gy
	kW = aV - gz
	kX = kS*kS + kO*kO + kW*kW
	if kX < cV {
		goto e7
	}
	kY = cV
e8:
	kZ = 4
	bx = bx + kZ
	gu = gu - 1
	cV = kY
	gv = gv + kZ
	goto eL
eV:
	kL = (aT - aS) << 1
	gw = bw
	by = kL * kL
	goto ak
eW:
	kM = (aT - bw) << 1
	gw = aS
	by = kM * kM
	goto ak
eX:
	kN = aS
	goto eY
eZ:
	kP = (aU - aR) * 3
	bz = by + kP*kP
	gx = bv
	goto al
e0:
	kQ = (aU - bv) * 3
	bz = by + kQ*kQ
	gx = aR
	goto al
e1:
	kR = aR
	goto e2
e3:
	kT = aV - aQ
	gy = bz + kT*kT
	gz = bu
	goto am
e4:
	kU = aV - bu
	gy = bz + kU*kU
	gz = aQ
	goto am
e5:
	kV = aQ
	goto e6
e7:
	kY = kX
	goto e8
eP:
	*(*uint8)(unsafe.Add(b, uint32(r+128+aW))) = uint8(cW)
	k1 = aW + 1
	goto eQ
eU:
	k2 = 0
	if k2 < aW {
		goto e9
	}
	k3 = k2
fa:
	cX = 0
fb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k3 != cX {
		goto fc
	}
	ld = r
	c0 = 0
fd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c0 != 4 {
		goto fe
	}
	m.G0 = r + 1408
	goto eS
e9:
	k3 = aW
	goto fa
fc:
	k4 = 3
	k5 = int32(*(*uint8)(unsafe.Add(b, uint32(r+128+cX))))
	gD = k5 << 2
	pH = *(*int32)(unsafe.Add(b, uint32(c+1040+gD)))
	k6 = aR - pH
	k7 = k6 * k4
	pI = *(*int32)(unsafe.Add(b, uint32(gD+(c+16))))
	k8 = aS - pI
	k9 = k8 << 1
	pJ = *(*int32)(unsafe.Add(b, uint32(gD+kK)))
	gE = aQ - pJ
	gF = r + 384
	gG = r
	gI = k7*k7 + k9*k9 + gE*gE
	gK = k4
	gM = k8<<6 + 256
	la = gF
	lb = gG
	gH = gI
	gJ = gK
	gL = gM
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gJ) {
		cX = cX + 1
		goto fb
	}
	gO = la
	gQ = 7
	gS = lb
	gU = gH
	gW = k6*72 + 144
	gN = gO
	gP = gQ
	gR = gS
	gT = gU
	gV = gW
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gP) {
		gF = gN
		gG = gR
		gI = gH + gL
		gK = gJ - 1
		gM = gL + 512
		la = gF
		lb = gG
		gH = gI
		gJ = gK
		gL = gM
		goto ff
	}
	gX = gT
	gY = gN
	g0 = gE<<4 - -64
	g1 = gR
	g3 = 3
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
fh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= g2) {
		gO = bA
		gQ = gP - 1
		gS = cZ
		gU = gT + gV
		gW = gV + 288
		gN = gO
		gP = gQ
		gR = gS
		gT = gU
		gV = gW
		goto fg
	}
	pK = *(*int32)(unsafe.Add(b, uint32(bA)))
	if cY < pK {
		goto fi
	}
fj:
	lc = 1
	gX = cY + gZ
	gY = bA + 4
	g0 = gZ + 128
	g1 = cZ + lc
	g3 = g2 - lc
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
	goto fh
fi:
	*(*uint8)(unsafe.Add(b, uint32(cZ))) = uint8(k5)
	*(*int32)(unsafe.Add(b, uint32(bA))) = cY
	goto fj
fe:
	g4 = ld
	g5 = 0
	g6 = gp<<6&-512 + gq<<1&-8
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g5 == 8 {
		ld = g4
		c0 = c0 + 1
		goto fd
	}
	pL = *(*int32)(unsafe.Add(b, uint32(pF+gn&1073741820<<2+c0<<2)))
	c1 = 0
	c2 = g4
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c1 == 8 {
		g4 = c2
		g5 = g5 + 1
		g6 = g6 - -64
		goto fk
	}
	pM = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	le = 1
	pN = pM + le
	*(*uint16)(unsafe.Add(b, uint32(c1+(pL+g6)))) = uint16(pN)
	c1 = c1 + 2
	c2 = c2 + le
	goto fl
dH:
	li = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26]))) = li
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = li + 1
	goto dI
aA:
	g7 = lk
	goto aB
b:
	m.G0 = o + 1072
	if i == 0 {
		goto f
	}
	if U < 0 {
		goto an
	}
	dA = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26])))
	m2 = 0
	a3 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if base.B2i32(dA < m2)|base.B2i32(a3 <= dA) == m2 {
		goto fm
	}
	if a3 <= 255 {
		goto fn
	}
fo:
	m.StepsLeft = a - 1
	Fn15762(m, i)
	b = m.M
	a = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto f
aC:
	*(*int32)(unsafe.Add(b, uint32(o))) = 256
	m.StepsLeft = a - 1
	Fn15757(m, 9058020, o)
	b = m.M
	a = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	i = J
	goto b
aD:
	c3 = 3
	goto aE
aG:
	p4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[81])))
	p5 = *(*int32)(unsafe.Add(b, uint32(p4+c4<<2)))
	g8 = 0
	g9 = p5
	ag = ll
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p6 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(g8 < p6) {
		ll = ag
		c4 = c4 + 1
		goto aF
	}
	L = *(*int32)(unsafe.Add(b, uint32(g9)))
	p7 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if p7 != 0 {
		goto fq
	}
	p8 = *(*int32)(unsafe.Add(b, uint32(l0+6200+L<<2)))
	lm = p8
fr:
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(lm)
	p9 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if p9 != 0 {
		goto fs
	}
	qa = *(*int32)(unsafe.Add(b, uint32(l0+16+L<<2)))
	ln = qa
ft:
	*(*uint8)(unsafe.Add(b, uint32(ag+1))) = uint8(ln)
	qb = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if qb != 0 {
		goto fu
	}
	qc = *(*int32)(unsafe.Add(b, uint32(l0+2064+L<<2)))
	lo = qc
fv:
	*(*uint8)(unsafe.Add(b, uint32(ag+2))) = uint8(lo)
	qd = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77])))
	if qd != 0 {
		goto fw
	}
	qe = *(*int32)(unsafe.Add(b, uint32(l0+1040+L<<2)))
	lp = qe
fx:
	*(*uint8)(unsafe.Add(b, uint32(ag+3))) = uint8(lp)
	lq = 4
	g8 = g8 + 1
	g9 = g9 + lq
	ag = ag + lq
	goto fp
fq:
	lm = int32(uint32(L)>>24) & 127
	goto fr
fs:
	ln = int32(uint32(L) >> 16)
	goto ft
fu:
	lo = L
	goto fv
fw:
	lp = int32(uint32(L) >> 8)
	goto fx
ao:
	m.StepsLeft = a - 1
	Fn4984(m, bB)
	b = m.M
	a = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if e == 0 {
		i = hZ
		goto b
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	i = hZ
	goto b
n:
	hZ = 0
	goto ao
aI:
	c6 = he + e
	c7 = base.I32_div_u_s(hb, j)
	*(*int32)(unsafe.Add(b, uint32(c6+1048))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1052))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1044))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1040))) = c7
	ls = hd + e
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[84]))) = 0
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[85]))) = qi
	hb = hb + 4096
	hc = hc - 1
	hd = hd + 4
	he = he + 20
	goto aH
aK:
	*(*int32)(unsafe.Add(b, uint32(hg))) = (262144 - c8*hh) & 523264
	hg = hg + 4
	c8 = c8 + 1
	hh = hh + 256
	goto aJ
aL:
	lv = 1948
	goto aM
aN:
	lw = 1
	goto aO
aP:
	ly = c9
	goto aQ
aR:
	qp = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+1)))
	dc = 4
	dd = qp << (uint(dc) % 32)
	qq = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+3)))
	de = qq << (uint(dc) % 32)
	qr = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+2)))
	df = qr << (uint(dc) % 32)
	qs = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	dg = qs << (uint(dc) % 32)
	nm = float64(2.147483647e+09)
	hm = 0
	ai = hm
	bC = lr
	aX = e + 1052
	hn = hm
	bD = hm
	h8 = nm
	h9 = nm
fy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if bD < ho {
		goto fz
	}
	lO = hn << 2
	lP = e + 7184 + lO
	qx = *(*int32)(unsafe.Add(b, uint32(lP)))
	*(*int32)(unsafe.Add(b, uint32(lP))) = qx - -64
	lQ = lO + lr
	qy = *(*int32)(unsafe.Add(b, uint32(lQ)))
	*(*int32)(unsafe.Add(b, uint32(lQ))) = qy - 65536
	O = G + ai*20
	lR = *(*int32)(unsafe.Add(b, uint32(O)))
	di = -1024
	qz = base.I32_div_s((lR-dg)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O))) = qz + lR
	lS = *(*int32)(unsafe.Add(b, uint32(O)+4))
	qA = base.I32_div_s((lS-df)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = qA + lS
	lT = *(*int32)(unsafe.Add(b, uint32(O)+8))
	qB = base.I32_div_s((lT-de)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+8)) = qB + lT
	lU = *(*int32)(unsafe.Add(b, uint32(O)+12))
	qC = base.I32_div_s((lU-dd)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+12)) = qC + lU
	if da == 0 {
		goto ap
	}
	lV = ai + da
	if lV < ho {
		goto fA
	}
	hq = ho
fB:
	lW = ai - da
	if lW < 0 {
		goto fC
	}
	hr = lW
fD:
	lX = ai
	lY = hf
	lZ = ai + 1
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = lX - 1
	l4 = lY
	aY = lZ
fF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(dj <= hr)&base.B2i32(hq <= aY) != 0 {
		goto ap
	}
	hs = l4 + 4
	P = *(*int32)(unsafe.Add(b, uint32(hs)))
	if aY < hq {
		goto fG
	}
	ht = aY
fH:
	if dj <= hr {
		l4 = hs
		aY = ht
		goto fF
	}
	R = G + dj*20
	l9 = *(*int32)(unsafe.Add(b, uint32(R)))
	dl = -262144
	qH = base.I32_div_s((l9-dg)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R))) = qH + l9
	ma = *(*int32)(unsafe.Add(b, uint32(R)+4))
	qI = base.I32_div_s((ma-df)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = qI + ma
	mb = *(*int32)(unsafe.Add(b, uint32(R)+8))
	qJ = base.I32_div_s((mb-de)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+8)) = qJ + mb
	mc = *(*int32)(unsafe.Add(b, uint32(R)+12))
	qK = base.I32_div_s(P*(mc-dd), dl)
	*(*int32)(unsafe.Add(b, uint32(R)+12)) = qK + mc
	lX = dj
	lY = hs
	lZ = ht
	goto fE
fz:
	qt = *(*int32)(unsafe.Add(b, uint32(aX-4)))
	qu = *(*int32)(unsafe.Add(b, uint32(aX-8)))
	qv = *(*int32)(unsafe.Add(b, uint32(aX-12)))
	qw = *(*int32)(unsafe.Add(b, uint32(aX)))
	lz = bC + 1024
	hp = *(*int32)(unsafe.Add(b, uint32(lz)))
	*(*int32)(unsafe.Add(b, uint32(lz))) = hp - hp>>10
	lA = *(*int32)(unsafe.Add(b, uint32(bC)))
	*(*int32)(unsafe.Add(b, uint32(bC))) = lA + hp&-1024
	lB = qu - df
	dh = 31
	lC = lB >> (uint(dh) % 32)
	lD = qv - dg
	lE = lD >> (uint(dh) % 32)
	lF = qt - de
	lG = lF >> (uint(dh) % 32)
	lH = qw - dd
	lI = lH >> (uint(dh) % 32)
	lJ = lB ^ lC - lC + (lD ^ lE - lE) + (lF ^ lG - lG) + (lH ^ lI - lI)
	nn = base.F64_convert_i32_u(lJ)
	lK = base.F64_gt(h8, nn)
	if lK != 0 {
		goto fI
	}
	no = h8
fJ:
	np = base.F64_convert_i32_s(lJ - lA>>12)
	lL = base.F64_gt(h9, np)
	if lL != 0 {
		goto fK
	}
	nq = h9
fL:
	if lK != 0 {
		goto fM
	}
	lM = hn
fN:
	if lL != 0 {
		goto fO
	}
	lN = ai
fP:
	ai = lN
	bC = bC + 4
	aX = aX + 20
	hn = lM
	bD = bD + 1
	h8 = no
	h9 = nq
	goto fy
fI:
	no = nn
	goto fJ
fK:
	nq = np
	goto fL
fM:
	lM = bD
	goto fN
fO:
	lN = bD
	goto fP
ap:
	bE = ah + hk
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(lt+ha) <= uint32(bE) {
		goto fR
	}
	hu = db + 1
	qM = base.I32_rem_s(hu, lw)
	if qM != 0 {
		ah = bE
		db = hu
		goto p
	}
	md = 0
	qN = base.I32_div_s(hl, int32(-30))
	me = qN + hl
	mf = me >> 6
	if 2 <= mf {
		goto fS
	}
	aZ = md
fT:
	mg = 0
	if mg < aZ {
		goto fU
	}
	mh = mg
fV:
	mi = aZ * aZ
	qO = *(*int32)(unsafe.Add(b, uint32(e)))
	qP = base.I32_div_s(N, qO)
	mj = N - qP
	bF = md
	hv = hf
fW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mh == bF {
		ah = bE
		N = mj
		da = aZ
		hl = me
		db = hu
		goto p
	}
	qQ = base.I32_div_s((mi-bF*bF)<<8, mi)
	*(*int32)(unsafe.Add(b, uint32(hv))) = qQ * mj
	bF = bF + 1
	hv = hv + 4
	goto fW
fA:
	hq = lV
	goto fB
fC:
	hr = -1
	goto fD
fG:
	Q = G + aY*20
	l5 = *(*int32)(unsafe.Add(b, uint32(Q)))
	dk = -262144
	qD = base.I32_div_s((l5-dg)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q))) = qD + l5
	l6 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	qE = base.I32_div_s((l6-df)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+4)) = qE + l6
	l7 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	qF = base.I32_div_s((l7-de)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+8)) = qF + l7
	l8 = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	qG = base.I32_div_s((l8-dd)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = qG + l8
	ht = aY + 1
	goto fH
fR:
	qL = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bE = bE - qL
	goto fQ
fS:
	aZ = mf
	goto fT
fU:
	mh = aZ
	goto fV
aS:
	mk = hx
	goto aT
aV:
	hz = e + 1052
	mq = o + 48
	hA = 0
	hB = hx
fX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hA < hB {
		goto fY
	}
	hE = e + 16
	hF = 0
	H = hF
	I = hF
	hG = hB
	do = hF
	hH = e + 1068
fZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H < hG {
		goto f0
	}
	mB = I << 2
	hK = 255
	*(*int32)(unsafe.Add(b, uint32(hE+mB))) = int32(uint32(do+hK) >> 1)
	if I <= hK {
		goto f1
	}
	mC = I
f2:
	hL = mC - I
	hM = mB + e + 20
f3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hL != 0 {
		goto f4
	}
	q5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q6 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a0 = Fn15760(m, q5, q6)
	b = m.M
	a = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if a0 == 0 {
		goto n
	}
	q8 = *(*int32)(unsafe.Add(b, uint32(a0)+12))
	hN = q8
	ds = 0
	hO = j
f5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hO != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = hN
	bI = 0
f7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rd = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rd <= bI {
		hZ = a0
		goto ao
	}
	mD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	re = *(*int32)(unsafe.Add(b, uint32(a0)))
	rf = *(*int32)(unsafe.Add(b, uint32(re+bI<<2)))
	mE = mD
	bJ = 0
f8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bJ < mE {
		goto f9
	}
	bI = bI + 1
	goto f7
aX:
	ml = hy + dm
	mm = 255
	qS = *(*int32)(unsafe.Add(b, uint32(ml)))
	mn = (qS + 8) >> 4
	if mm <= mn {
		goto ga
	}
	mo = mn
gb:
	*(*int32)(unsafe.Add(b, uint32(ml))) = mo
	dm = dm + 4
	goto aW
ga:
	mo = mm
	goto gb
gc:
	rs = *(*int32)(unsafe.Add(b, uint32(e)+12))
	hz = hz + 20
	mq = dn
	hA = hA + 1
	hB = rs
	goto fX
fY:
	dn = mq
	hC = 3
	hD = hz
gd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hC < 0 {
		goto gc
	}
	qT = *(*int32)(unsafe.Add(b, uint32(hD)))
	*(*uint8)(unsafe.Add(b, uint32(dn))) = uint8(qT)
	mr = 1
	dn = dn + mr
	hC = hC - mr
	hD = hD - 4
	goto gd
f0:
	ms = H + 1
	s = G + H*20
	mt = *(*int32)(unsafe.Add(b, uint32(s)+8))
	hI = hH
	dp = H
	dq = ms
	S = mt
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dq != hG {
		goto gf
	}
	if H != dp {
		goto gg
	}
gh:
	if I != S {
		goto gi
	}
	mz = I
	mA = do
gj:
	q4 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = ms
	I = mz
	hG = q4
	do = mA
	hH = hH + 20
	goto fZ
gf:
	dr = *(*int32)(unsafe.Add(b, uint32(hI)))
	qU = base.B2i32(dr < S)
	if dr < S {
		goto gk
	}
	mu = S
gl:
	if dr < S {
		goto gm
	}
	mv = dp
gn:
	hI = hI + 20
	dp = mv
	dq = dq + 1
	S = mu
	goto ge
gk:
	mu = dr
	goto gl
gm:
	mv = dq
	goto gn
gg:
	t = G + dp*20
	qV = *(*int32)(unsafe.Add(b, uint32(t)))
	qW = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(t))) = qW
	qX = *(*int32)(unsafe.Add(b, uint32(t)+4))
	qY = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = qY
	qZ = *(*int32)(unsafe.Add(b, uint32(t)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+8)) = mt
	q0 = *(*int32)(unsafe.Add(b, uint32(t)+12))
	q1 = *(*int32)(unsafe.Add(b, uint32(s)+12))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = q1
	*(*int32)(unsafe.Add(b, uint32(s))) = qV
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = qX
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = qZ
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = q0
	q2 = *(*int32)(unsafe.Add(b, uint32(t)+16))
	q3 = *(*int32)(unsafe.Add(b, uint32(s)+16))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = q3
	*(*int32)(unsafe.Add(b, uint32(s)+16)) = q2
	goto gh
gi:
	mw = int32(uint32(H+do) >> 1)
	hJ = hE + I<<2
	mx = I
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(hJ))) = mw
	my = mx + 1
	if my < S {
		mw = H
		hJ = hJ + 4
		mx = my
		goto gp
	}
	mz = S
	mA = H
	goto gj
f1:
	mC = hK
	goto f2
f4:
	*(*int32)(unsafe.Add(b, uint32(hM))) = 255
	hL = hL - 1
	hM = hM + 4
	goto f3
f6:
	bH = ds + a0
	dt = o + 48 + ds
	q9 = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	*(*int32)(unsafe.Add(b, uint32(bH+16))) = q9
	*(*int32)(unsafe.Add(b, uint32(bH+3088))) = 0
	hP = 1
	ra = int32(*(*uint8)(unsafe.Add(b, uint32(dt+hP))))
	*(*int32)(unsafe.Add(b, uint32(bH+1040))) = ra
	rb = int32(*(*uint8)(unsafe.Add(b, uint32(dt+2))))
	*(*int32)(unsafe.Add(b, uint32(bH+2064))) = rb
	rc = int32(*(*uint8)(unsafe.Add(b, uint32(dt+3))))
	*(*int32)(unsafe.Add(b, uint32(bH)+uint32(_consts[83]))) = rc
	hN = hN + hP
	ds = ds + 4
	hO = hO - hP
	goto f5
f9:
	hQ = 2
	du = bB + (bJ+mD*bI)<<(uint(hQ)%32)
	hR = int32(*(*uint8)(unsafe.Add(b, uint32(du+3))))
	mF = *(*int32)(unsafe.Add(b, uint32(hE+hR<<(uint(hQ)%32))))
	mG = 1
	mH = int32(*(*uint8)(unsafe.Add(b, uint32(du))))
	mI = int32(*(*uint8)(unsafe.Add(b, uint32(du+mG))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(du+hQ))))
	hS = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aj = mF - mG
	dv = 1000
	dw = mF
	dx = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = dv
	a1 = dw
	bK = dx
gq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rg = base.B2i32(hS <= a1)
	if rg&base.B2i32(aj < 0) != 0 {
		goto gr
	}
	if hS <= a1 {
		u = T
		ak = a1
		a2 = bK
		goto l
	}
	bL = G + a1*20
	rh = *(*int32)(unsafe.Add(b, uint32(bL)+8))
	hT = rh - hR
	if T <= hT {
		goto gs
	}
	mK = a1 + 1
	ri = *(*int32)(unsafe.Add(b, uint32(bL)+4))
	mL = ri - mJ
	mM = 31
	mN = mL >> (uint(mM) % 32)
	mO = hT >> (uint(mM) % 32)
	hU = mL ^ mN - mN + (hT ^ mO - mO)
	if hU < T {
		goto gt
	}
	dy = hU
gu:
	if dy < T {
		goto gv
	}
	hV = dy
gw:
	if T <= hV {
		u = T
		ak = mK
		a2 = bK
		goto l
	}
	rl = *(*int32)(unsafe.Add(b, uint32(bL)+16))
	u = hV
	ak = mK
	a2 = rl
l:
	if aj < 0 {
		T = u
		a1 = ak
		bK = a2
		goto gq
	}
	bM = G + aj*20
	rm = *(*int32)(unsafe.Add(b, uint32(bM)+8))
	hW = hR - rm
	if u <= hW {
		aj = -1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rn = *(*int32)(unsafe.Add(b, uint32(bM)+4))
	mT = rn - mJ
	mU = 31
	mV = mT >> (uint(mU) % 32)
	mW = hW >> (uint(mU) % 32)
	hX = mT ^ mV - mV + (hW ^ mW - mW)
	if hX < u {
		goto gx
	}
	dz = hX
gy:
	if dz < u {
		goto gz
	}
	hY = dz
gA:
	m1 = aj - 1
	if u <= hY {
		aj = m1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rq = *(*int32)(unsafe.Add(b, uint32(bM)+16))
	aj = m1
	dv = hY
	dw = ak
	dx = rq
	goto k
gr:
	*(*uint8)(unsafe.Add(b, uint32(bJ+rf))) = uint8(bK)
	rr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	mE = rr
	bJ = bJ + 1
	goto f8
gs:
	u = T
	ak = hS
	a2 = bK
	goto l
gt:
	rj = *(*int32)(unsafe.Add(b, uint32(bL)+12))
	mP = rj - mI
	mQ = mP >> 31
	dy = hU + (mP ^ mQ - mQ)
	goto gu
gv:
	rk = *(*int32)(unsafe.Add(b, uint32(bL)))
	mR = rk - mH
	mS = mR >> 31
	hV = dy + (mR ^ mS - mS)
	goto gw
gx:
	ro = *(*int32)(unsafe.Add(b, uint32(bM)+12))
	mX = ro - mI
	mY = mX >> 31
	dz = mX ^ mY - mY + hX
	goto gy
gz:
	rp = *(*int32)(unsafe.Add(b, uint32(bM)))
	mZ = rp - mH
	m0 = mZ >> 31
	hY = mZ ^ m0 - m0 + dz
	goto gA
an:
	if l3 != 0 {
		goto gB
	}
	m.StepsLeft = a - 1
	Fn16270(m, l0)
	b = m.M
	a = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	m8 = 0
	h2 = m8
	dD = m8
gC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rF = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if h2 < rF {
		goto gD
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[77]))) = 0
	rK = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = rK
	rL = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26]))) = rL
	bO = -1024
gE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO != 0 {
		goto gF
	}
	m.StepsLeft = a - 1
	Fn15762(m, i)
	b = m.M
	a = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
aq:
	dB = 0
gG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rx = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rx <= dB {
		goto an
	}
	m6 = 0
	m7 = dB << 2
	dC = m6
	h1 = m6
gH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ry = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if dC < ry {
		goto gI
	}
	dB = dB + 1
	goto gG
fm:
	*(*int32)(unsafe.Add(b, uint32(i+dA<<2)+uint32(_consts[83]))) = 127
	m5 = dA
	goto aq
fn:
	bN = i + a3<<2
	h0 = 255
	*(*int32)(unsafe.Add(b, uint32(bN+1040))) = int32(uint32(U)>>8) & h0
	m3 = 16
	*(*int32)(unsafe.Add(b, uint32(bN+m3))) = int32(uint32(U)>>(uint(m3)%32)) & h0
	*(*int32)(unsafe.Add(b, uint32(bN+2064))) = U & h0
	*(*int32)(unsafe.Add(b, uint32(bN)+uint32(_consts[83]))) = 127
	m4 = 0
	*(*int32)(unsafe.Add(b, uint32(bN+3088))) = m4
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26]))) = a3
	rv = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = rv + 1
	if m4 <= a3 {
		m5 = a3
		goto aq
	}
	goto fo
gI:
	rz = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[81])))
	rA = *(*int32)(unsafe.Add(b, uint32(rz+m7)))
	rB = *(*int32)(unsafe.Add(b, uint32(rA+h1)))
	if U == rB {
		goto gJ
	}
gK:
	dC = dC + 1
	h1 = h1 + 4
	goto gH
gJ:
	rC = *(*int32)(unsafe.Add(b, uint32(i)))
	rD = *(*int32)(unsafe.Add(b, uint32(rC+m7)))
	*(*uint8)(unsafe.Add(b, uint32(rD+dC))) = uint8(m5)
	goto gK
gB:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	goto d
gD:
	m9 = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if m9 != 0 {
		goto gL
	}
gM:
	h2 = h2 + 1
	dD = dD + 4
	goto gC
gL:
	rG = *(*int32)(unsafe.Add(b, uint32(l0)))
	rH = *(*int32)(unsafe.Add(b, uint32(rG+dD)))
	rI = *(*int32)(unsafe.Add(b, uint32(i)))
	rJ = *(*int32)(unsafe.Add(b, uint32(rI+dD)))
	base.MemoryCopy(m, rH, rJ, m9)
	goto gM
gF:
	bP = bO + l0
	na = 1040
	bQ = bO + i
	rM = *(*int32)(unsafe.Add(b, uint32(bQ+na)))
	*(*int32)(unsafe.Add(b, uint32(bP+na))) = rM
	nb = 2064
	rN = *(*int32)(unsafe.Add(b, uint32(bQ+nb)))
	*(*int32)(unsafe.Add(b, uint32(bP+nb))) = rN
	nc = 3088
	rO = *(*int32)(unsafe.Add(b, uint32(bQ+nc)))
	*(*int32)(unsafe.Add(b, uint32(bP+nc))) = rO
	rP = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[77]))) = rP
	rQ = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[26]))) = rQ
	bO = bO + 4
	goto gE
a3:
	a4 = 0
	v = al
	goto c
a5:
	m.StepsLeft = a - 1
	Fn4984(m, ne)
	b = m.M
	a = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	h5 = al
	goto i
a6:
	m.StepsLeft = a - 1
	Fn4984(m, nf)
	b = m.M
	a = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto a7
h:
	nj = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if nj != 0 {
		goto gN
	}
gO:
	nk = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if nk != 0 {
		goto gP
	}
ar:
	m.StepsLeft = a - 1
	Fn4984(m, v)
	b = m.M
	a = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	h7 = a4
	goto g
aZ:
	if h6 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4984(m, h6)
	b = m.M
	a = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto h
a0:
	m.StepsLeft = a - 1
	Fn4984(m, ni)
	b = m.M
	a = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto a1
gN:
	m.StepsLeft = a - 1
	Fn4984(m, nj)
	b = m.M
	a = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto gO
gP:
	m.StepsLeft = a - 1
	Fn4984(m, nk)
	b = m.M
	a = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto ar
	goto ar
}
func Fn16856(m *base.Module, l0 int32) {
	aj := m.StepsLeft
	a := m.M
	var s, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, t, gH, d, ar, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, c, u, gT, as, b, gU, gV, gW, gX, gY, gZ, v int32
	var at, g0, hJ, g1, w, e, au, av, x, ak, aw, ax, ay, az, g2, g3 int32
	var y, j, aA, g4, z, aB, g5, A, aC, g6, aD, hK, B, aE, aF, C int32
	var f, aG, aH, aI, aJ, al, aK, g, aL, am, aM, aN, aO, aP, h, aQ int32
	var aR, aS, an, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, k, a3, l int32
	var a4, a5, a6, a7, a8, ao, a9, ba, bb, n, bc, bd, o, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, p, bq, q, br, bs, D, bt int32
	var bu, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, r, bK, bL, bM, bN, bO, ap, bP, bQ, aq, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, g7, g8, E, b3, g9, ha, F, b4, hb int32
	var G, b5, hc, hd, hL, H, b6, b7, he, I, b8, b9, ca, cb, hf, hg int32
	var J, cc, hh, K, cd, hi, L, ce, hj, cf, hM, N, cg, ch, O, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, hk, hl, P, dF, hm, hn, Q, dG, ho, R, dH, hp int32
	var hq, hN, hr, S, dI, T, dJ, dK, dL, dM, dN, hs, ht, U, dO, hu int32
	var V, dP, hv, W, dQ, hw, dR, hO, X, dS, Y, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, hx, hy, Z, fh, hz, hA, aa, fi, hB, ab, fj, hC, fk, hP, hD int32
	var ac, fl, ad, fm, hE, hF, ae, fn, hG, af, fo, hH, ag, fp, hI, hQ int32
	var fq, fr, ah, fs, ft, fu, ai, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, hR int32
	s = 23137088
	for {
		aj--
		if aj < 0 {
			aj = base.StepsOut(m, aj)
		}
		f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		f8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		f9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		ga = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		gb = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		gc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		gd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		ge = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		gf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		gh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		gi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		gj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		gk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		gl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		gm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		gp = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		gq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		gr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		gt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		gw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		gx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		gy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		gz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		gA = gv ^ (gw ^ (gx ^ (gy ^ gz)))
		gB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		gC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		gD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		gE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		gF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		gG = gB ^ (gC ^ (gD ^ (gE ^ gF)))
		t = gA ^ gG
		gH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = 22
		ar = base.I32_rotl(t^gH, d)
		gI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		gJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		gK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		gM = *(*int32)(unsafe.Add(a, uint32(l0)))
		gN = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
		gO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		gP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		gQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		gS = gO ^ (gP ^ (gQ ^ gR ^ gH))
		c = 1
		u = gN ^ base.I32_rotl(gS, c)
		gT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		as = base.I32_rotl(u^gT, d)
		b = -1
		gU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		gV = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		gW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		gX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		gZ = gU ^ (gV ^ (gW ^ (gX ^ gY)))
		v = gZ ^ base.I32_rotl(gG, c)
		at = gM ^ v
		g0 = ar&(as^b) ^ at
		*(*int32)(unsafe.Add(a, uint32(l0))) = g0
		hJ = *(*int32)(unsafe.Add(a, uint32(s)))
		g1 = gq ^ (gr ^ (gs ^ (gu ^ gt)))
		w = gA ^ base.I32_rotl(g1, c)
		e = 7
		au = base.I32_rotl(gU^w, e)
		av = au ^ as&(at^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = av
		x = gS ^ gZ
		ak = 11
		aw = base.I32_rotl(gp^x, ak)
		ax = aw ^ at&(au^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
		ay = au&(aw^b) ^ ar
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ay
		az = aw&(ar^b) ^ as
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
		g2 = gf ^ (gg ^ (gh ^ (gi ^ gT)))
		g3 = gb ^ (gp ^ (gc ^ (ge ^ gd)))
		y = g2 ^ base.I32_rotl(g3, c)
		j = 21
		aA = base.I32_rotl(gl^y, j)
		g4 = gj ^ (gk ^ (gl ^ (gm ^ gn)))
		z = g1 ^ g4
		aB = base.I32_rotl(gE^z, d)
		g5 = f6 ^ (f7 ^ (f8 ^ (f9 ^ ga)))
		A = g2 ^ g5
		aC = gu ^ A
		g6 = aA&(aB^b) ^ aC
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
		aD = g0 ^ hJ
		*(*int32)(unsafe.Add(a, uint32(l0))) = aD
		hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
		B = g3 ^ gN
		aE = base.I32_rotl(f6^B, e)
		aF = aE ^ aB&(aC^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aF
		C = g4 ^ base.I32_rotl(g5, c)
		f = 10
		aG = base.I32_rotl(gw^C, f)
		aH = aG ^ aC&(aE^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aH
		aI = aE&(aG^b) ^ aA
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
		aJ = aG&(aA^b) ^ aB
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
		al = 2
		aK = base.I32_rotl(A^gs, al)
		g = 31
		aL = base.I32_rotl(t^gO, g)
		am = 23
		aM = base.I32_rotl(z^gC, am)
		aN = aK ^ aL&(aM^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aN
		aO = base.I32_rotl(w^gX, f)
		aP = aO ^ aM&(aK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
		h = 14
		aQ = base.I32_rotl(C^gz, h)
		aR = aQ ^ aK&(aO^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
		aS = base.I32_rotl(v^gK, c)
		an = 30
		aT = base.I32_rotl(y^gj, an)
		aU = base.I32_rotl(u^gg, d)
		aV = aS ^ aT&(aU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aV
		aW = base.I32_rotl(f9^B, f)
		aX = aW ^ aU&(aS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aX
		aY = base.I32_rotl(x^ge, h)
		aZ = aY ^ aS&(aW^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aZ
		a0 = aO&(aQ^b) ^ aL
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
		a1 = aQ&(aL^b) ^ aM
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
		a2 = base.I32_rotl(z^gF, c)
		k = 13
		a3 = base.I32_rotl(x^gc, k)
		l = 3
		a4 = base.I32_rotl(y^gm, l)
		a5 = a2 ^ a3&(a4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a5
		a6 = aT ^ aW&(aY^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a6
		a7 = aY&(aT^b) ^ aU
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7
		a8 = u ^ gi
		ao = 12
		a9 = base.I32_rotl(C^gx, ao)
		ba = base.I32_rotl(t^gQ, l)
		bb = a8 ^ a9&(ba^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bb
		n = 9
		bc = base.I32_rotl(v^gI, n)
		bd = bc ^ a4&(a2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bd
		o = 4
		be = base.I32_rotl(w^gV, o)
		bf = be ^ a2&(bc^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bf
		bg = bc&(be^b) ^ a3
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bg
		bh = be&(a3^b) ^ a4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
		bi = g6 ^ hK
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
		bj = base.I32_rotl(A^gq, n)
		bk = bj ^ ba&(a8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bk
		bl = base.I32_rotl(f7^B, o)
		bm = bl ^ a8&(bj^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
		bn = bj&(bl^b) ^ a9
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bn
		bo = ba ^ bl&(a9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
		bp = base.I32_rotl(ga^B, h)
		p = 5
		bq = base.I32_rotl(u^gh, p)
		q = 18
		br = base.I32_rotl(v^gL, q)
		bs = bp ^ bq&(br^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
		D = 8
		bt = base.I32_rotl(t^gP, D)
		bu = bt&(bq^b) ^ br
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bu
		i = 28
		bv = base.I32_rotl(C^gv, i)
		bw = bq ^ bv&(bt^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bw
		bx = bt ^ bp&(bv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bx
		by = bv ^ br&(bp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
		bz = base.I32_rotl(w^gY, k)
		bA = base.I32_rotl(z^gD, p)
		bB = base.I32_rotl(A^gt, q)
		bC = bz ^ bA&(bB^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bC
		bD = base.I32_rotl(y^gk, e)
		bE = bD&(bA^b) ^ bB
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bE
		bF = base.I32_rotl(x^gb, i)
		bG = bF&(bD^b) ^ bA
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bG
		bH = bz&(bF^b) ^ bD
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bH
		bI = bB&(bz^b) ^ bF
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
		bJ = base.I32_rotl(y^gn, g)
		r = 20
		bK = base.I32_rotl(f8^B, r)
		bL = base.I32_rotl(x^gd, i)
		bM = bJ ^ bK&(bL^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
		bN = base.I32_rotl(A^gr, j)
		bO = bN&(bK^b) ^ bL
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bO
		ap = 27
		bP = base.I32_rotl(C^gy, ap)
		bQ = base.I32_rotl(v^gJ, r)
		aq = 19
		bR = base.I32_rotl(w^gW, aq)
		bS = bP ^ bQ&(bR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bS
		bT = base.I32_rotl(t^gR, g)
		bU = bT ^ bR&(bP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bU
		bV = base.I32_rotl(u^gf, c)
		bW = bV ^ bL&(bJ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bW
		bX = bJ&(bV^b) ^ bN
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bX
		bY = bK ^ bV&(bN^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
		bZ = base.I32_rotl(z^gB, c)
		b0 = bZ ^ bP&(bT^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b0
		b1 = bT&(bZ^b) ^ bQ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b1
		b2 = bR ^ bZ&(bQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2
		g7 = bX ^ (bf ^ (a1 ^ ax) ^ bx)
		g8 = bo ^ (aX ^ aJ) ^ bE ^ bS
		E = g7 ^ g8
		b3 = base.I32_rotl(E^bn, d)
		g9 = bs ^ (a5 ^ (aR ^ aD)) ^ bM
		ha = aV ^ aI ^ bn ^ bG ^ b2
		F = g9 ^ base.I32_rotl(ha, c)
		b4 = base.I32_rotl(F^aP, d)
		hb = bd ^ (a0 ^ av) ^ by ^ bW
		G = hb ^ base.I32_rotl(g8, c)
		b5 = aD ^ G
		hc = b3&(b4^b) ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0))) = hc
		hd = s + D
		hL = *(*int32)(unsafe.Add(a, uint32(hd)))
		H = ha ^ hb
		b6 = base.I32_rotl(bH^H, ak)
		b7 = b6&(b3^b) ^ b4
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b7
		he = bb ^ (bi ^ aZ) ^ bC ^ bU
		I = g7 ^ base.I32_rotl(he, c)
		b8 = base.I32_rotl(bW^I, e)
		b9 = b5&(b8^b) ^ b6
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b9
		ca = b8&(b6^b) ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
		cb = b8 ^ b4&(b5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
		hf = bu ^ (bh ^ (az ^ aP)) ^ bO
		hg = bm ^ (a7 ^ aH) ^ bH ^ b1
		J = hf ^ base.I32_rotl(hg, c)
		cc = base.I32_rotl(bg^J, j)
		hh = bw ^ (bg ^ (aN ^ ay)) ^ bY
		K = he ^ hh
		cd = base.I32_rotl(aX^K, d)
		hi = bk ^ (a6 ^ aF) ^ bI ^ b0
		L = hf ^ hi
		ce = bi ^ L
		hj = cc&(cd^b) ^ ce
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hj
		cf = hc ^ hL
		*(*int32)(unsafe.Add(a, uint32(l0))) = cf
		hM = *(*int32)(unsafe.Add(a, uint32(hd)+4))
		N = hh ^ base.I32_rotl(hi, c)
		cg = base.I32_rotl(bx^N, f)
		ch = cg&(cc^b) ^ cd
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ch
		O = hg ^ g9
		ci = base.I32_rotl(b0^O, e)
		cj = cg ^ ce&(ci^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cj
		ck = ci&(cg^b) ^ cc
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
		cl = base.I32_rotl(N^ax, h)
		cm = base.I32_rotl(L^bb, al)
		cn = base.I32_rotl(I^a0, f)
		co = cl ^ cm&(cn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = co
		cp = ci ^ cd&(ce^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
		cq = base.I32_rotl(K^bE, am)
		cr = cn ^ cq&(cm^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cr
		cs = base.I32_rotl(E^b2, g)
		ct = cl&(cs^b) ^ cq
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ct
		cu = cs&(cq^b) ^ cm
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
		cv = base.I32_rotl(H^aH, h)
		cw = base.I32_rotl(G^a5, c)
		cx = base.I32_rotl(O^a6, f)
		cy = cv ^ cw&(cx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cy
		cz = cn&(cl^b) ^ cs
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cz
		cA = base.I32_rotl(F^bu, d)
		cB = cx ^ cA&(cw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cB
		cC = base.I32_rotl(J^bY, an)
		cD = cv&(cC^b) ^ cA
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cD
		cE = cC&(cA^b) ^ cw
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cE
		cF = base.I32_rotl(K^aJ, c)
		cG = base.I32_rotl(H^bm, k)
		cH = base.I32_rotl(J^aN, l)
		cI = cF ^ cG&(cH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cI
		cJ = cC ^ cx&(cv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cJ
		cK = base.I32_rotl(bM^G, n)
		cL = base.I32_rotl(by^I, o)
		cM = cK&(cL^b) ^ cG
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cM
		cN = cL&(cG^b) ^ cH
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cN
		cO = cL ^ cF&(cK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cO
		cP = hj ^ hM
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
		cQ = F ^ az
		cR = base.I32_rotl(N^bf, ao)
		cS = base.I32_rotl(E^aV, l)
		cT = cQ ^ cR&(cS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cT
		cU = cH&(cF^b) ^ cK
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
		cV = base.I32_rotl(bI^O, o)
		cW = cS ^ cV&(cR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cW
		cX = base.I32_rotl(L^bU, n)
		cY = cR ^ cX&(cV^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cY
		cZ = cV ^ cQ&(cX^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cZ
		c0 = base.I32_rotl(O^aF, h)
		c1 = base.I32_rotl(F^bh, p)
		c2 = base.I32_rotl(G^aR, q)
		c3 = c0 ^ c1&(c2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c3
		c4 = cS&(cQ^b) ^ cX
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c4
		c5 = base.I32_rotl(bG^E, D)
		c6 = c5&(c1^b) ^ c2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c6
		c7 = base.I32_rotl(N^bX, i)
		c8 = c1 ^ c7&(c5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c8
		c9 = c5 ^ c0&(c7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c9
		da = c7 ^ c2&(c0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = da
		db = base.I32_rotl(K^bo, p)
		dc = base.I32_rotl(H^b1, i)
		dd = base.I32_rotl(J^bw, e)
		de = db ^ dc&(dd^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = de
		df = base.I32_rotl(I^av, k)
		dg = base.I32_rotl(L^aZ, q)
		dh = df ^ db&(dg^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = dh
		di = dd&(db^b) ^ dg
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di
		dj = df&(dc^b) ^ dd
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dj
		dk = dg&(df^b) ^ dc
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dk
		dl = base.I32_rotl(J^ay, g)
		dm = base.I32_rotl(O^bk, r)
		dn = base.I32_rotl(H^a7, i)
		do = dl ^ dm&(dn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do
		dp = base.I32_rotl(L^bC, j)
		dq = dp&(dm^b) ^ dn
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = dq
		dr = base.I32_rotl(F^bO, c)
		ds = dm ^ dr&(dp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ds
		dt = dn&(dl^b) ^ dr
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dt
		du = dl&(dr^b) ^ dp
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = du
		dv = base.I32_rotl(N^a1, ap)
		dw = base.I32_rotl(G^bs, r)
		dx = base.I32_rotl(I^bd, aq)
		dy = dv ^ dw&(dx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = dy
		dz = base.I32_rotl(E^aI, g)
		dA = dz ^ dx&(dv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dA
		dB = base.I32_rotl(K^bS, c)
		dC = dx ^ dB&(dw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dC
		dD = dv&(dz^b) ^ dB
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dD
		dE = dz&(dB^b) ^ dw
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dE
		hk = du ^ (cO ^ (ct ^ b9) ^ c9)
		hl = cW ^ (cB ^ ch) ^ di ^ dy
		P = hk ^ hl
		dF = base.I32_rotl(P^cY, d)
		hm = c3 ^ (cI ^ (co ^ cf)) ^ do
		hn = cE ^ ck ^ cY ^ de ^ dC
		Q = hm ^ base.I32_rotl(hn, c)
		dG = base.I32_rotl(Q^cr, d)
		ho = cU ^ (cz ^ cb) ^ da ^ dt
		R = ho ^ base.I32_rotl(hl, c)
		dH = cf ^ R
		hp = dF&(dG^b) ^ dH
		*(*int32)(unsafe.Add(a, uint32(l0))) = hp
		hq = s + 16
		hN = *(*int32)(unsafe.Add(a, uint32(hq)))
		hr = cT ^ (cP ^ cy) ^ dh ^ dA
		S = hk ^ base.I32_rotl(hr, c)
		dI = base.I32_rotl(dt^S, e)
		T = hn ^ ho
		dJ = base.I32_rotl(dj^T, ak)
		dK = dI&(dJ^b) ^ dF
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = dK
		dL = dJ&(dF^b) ^ dG
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL
		dM = dI ^ dG&(dH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dM
		dN = dH&(dI^b) ^ dJ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dN
		hs = c6 ^ (cN ^ (b7 ^ cr)) ^ dq
		ht = cZ ^ (cD ^ cj) ^ dj ^ dE
		U = hs ^ base.I32_rotl(ht, c)
		dO = base.I32_rotl(cM^U, j)
		hu = c8 ^ (cM ^ (cu ^ ca)) ^ ds
		V = hr ^ hu
		dP = base.I32_rotl(cB^V, d)
		hv = c4 ^ (cJ ^ cp) ^ dk ^ dD
		W = hs ^ hv
		dQ = cP ^ W
		hw = dO&(dP^b) ^ dQ
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hw
		dR = hp ^ hN
		*(*int32)(unsafe.Add(a, uint32(l0))) = dR
		hO = *(*int32)(unsafe.Add(a, uint32(hq)+4))
		X = ht ^ hm
		dS = base.I32_rotl(dD^X, e)
		Y = hu ^ base.I32_rotl(hv, c)
		dT = base.I32_rotl(c9^Y, f)
		dU = dS&(dT^b) ^ dO
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dU
		dV = dT&(dO^b) ^ dP
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dV
		dW = dS ^ dP&(dQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dW
		dX = dT ^ dQ&(dS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dX
		dY = base.I32_rotl(Y^b9, h)
		dZ = base.I32_rotl(W^cT, al)
		d0 = base.I32_rotl(S^cz, f)
		d1 = dY ^ dZ&(d0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d1
		d2 = base.I32_rotl(di^V, am)
		d3 = base.I32_rotl(P^dC, g)
		d4 = d2 ^ dY&(d3^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = d4
		d5 = d3&(d2^b) ^ dZ
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d5
		d6 = d0 ^ d2&(dZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d6
		d7 = base.I32_rotl(T^cj, h)
		d8 = base.I32_rotl(R^cI, c)
		d9 = base.I32_rotl(X^cJ, f)
		ea = d7 ^ d8&(d9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ea
		eb = d0&(dY^b) ^ d3
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eb
		ec = base.I32_rotl(Q^c6, d)
		ed = base.I32_rotl(U^ds, an)
		ee = ec ^ d7&(ed^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ee
		ef = ed&(ec^b) ^ d8
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ef
		eg = d9 ^ ec&(d8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eg
		eh = ed ^ d9&(d7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eh
		ei = base.I32_rotl(U^cu, l)
		ej = base.I32_rotl(da^S, o)
		ek = base.I32_rotl(T^cZ, k)
		el = ei ^ ej&(ek^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = el
		em = base.I32_rotl(V^ch, c)
		en = em ^ ek&(ei^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = en
		eo = base.I32_rotl(R^do, n)
		ep = eo ^ ei&(em^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ep
		eq = ej ^ em&(eo^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eq
		er = eo&(ej^b) ^ ek
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
		es = hw ^ hO
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
		et = base.I32_rotl(P^cE, l)
		eu = base.I32_rotl(dk^X, o)
		ev = base.I32_rotl(Y^cO, ao)
		ew = et ^ eu&(ev^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ew
		ex = Q ^ b7
		ey = ex ^ ev&(et^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ey
		ez = base.I32_rotl(W^dA, n)
		eA = ev ^ ez&(eu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eA
		eB = eu ^ ex&(ez^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eB
		eC = et&(ex^b) ^ ez
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = eC
		eD = base.I32_rotl(X^cp, h)
		eE = base.I32_rotl(Q^cN, p)
		eF = base.I32_rotl(R^co, q)
		eG = eD ^ eE&(eF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eG
		eH = base.I32_rotl(Y^du, i)
		eI = base.I32_rotl(de^P, D)
		eJ = eH&(eI^b) ^ eE
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eJ
		eK = eI&(eE^b) ^ eF
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eK
		eL = eI ^ eD&(eH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL
		eM = eH ^ eF&(eD^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eM
		eN = base.I32_rotl(S^cb, k)
		eO = base.I32_rotl(V^cW, p)
		eP = base.I32_rotl(W^cy, q)
		eQ = eN ^ eO&(eP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eQ
		eR = base.I32_rotl(U^c8, e)
		eS = eR&(eO^b) ^ eP
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eS
		eT = base.I32_rotl(T^dE, i)
		eU = eO ^ eT&(eR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eU
		eV = eN&(eT^b) ^ eR
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eV
		eW = eP&(eN^b) ^ eT
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eW
		eX = base.I32_rotl(U^ca, g)
		eY = base.I32_rotl(X^c4, r)
		eZ = base.I32_rotl(T^cD, i)
		e0 = eX ^ eY&(eZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e0
		e1 = base.I32_rotl(W^dh, j)
		e2 = e1&(eY^b) ^ eZ
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = e2
		e3 = base.I32_rotl(Q^dq, c)
		e4 = eY ^ e3&(e1^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e4
		e5 = eX&(e3^b) ^ e1
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e5
		e6 = base.I32_rotl(Y^ct, ap)
		e7 = base.I32_rotl(R^c3, r)
		e8 = base.I32_rotl(S^cU, aq)
		e9 = e6 ^ e7&(e8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = e9
		fa = base.I32_rotl(P^ck, g)
		fb = fa ^ e8&(e6^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fb
		fc = eZ&(eX^b) ^ e3
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fc
		fd = base.I32_rotl(V^dy, c)
		fe = fa&(fd^b) ^ e7
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fe
		ff = e8 ^ fd&(e7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ff
		fg = e6&(fa^b) ^ fd
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
		hx = e5 ^ (eq ^ (d4 ^ dN) ^ eL)
		hy = ew ^ (eg ^ dV) ^ eS ^ e9
		Z = hx ^ hy
		fh = base.I32_rotl(Z^eA, d)
		hz = eG ^ (en ^ (d1 ^ dR)) ^ e0
		hA = ef ^ dU ^ eA ^ eU ^ ff
		aa = hz ^ base.I32_rotl(hA, c)
		fi = base.I32_rotl(aa^d6, d)
		hB = ep ^ (eb ^ dM) ^ eM ^ fc
		ab = hB ^ base.I32_rotl(hy, c)
		fj = dR ^ ab
		hC = fh&(fi^b) ^ fj
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC
		fk = s + 24
		hP = *(*int32)(unsafe.Add(a, uint32(fk)))
		hD = ey ^ (ea ^ es) ^ eQ ^ fb
		ac = hx ^ base.I32_rotl(hD, c)
		fl = base.I32_rotl(fc^ac, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fl ^ fi&(fj^b)
		ad = hA ^ hB
		fm = base.I32_rotl(eV^ad, ak)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fm ^ fj&(fl^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fl&(fm^b) ^ fh
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm&(fh^b) ^ fi
		hE = eK ^ (el ^ (dL ^ d6)) ^ e2
		hF = eB ^ (ee ^ dX) ^ eV ^ fe
		ae = hE ^ base.I32_rotl(hF, c)
		fn = base.I32_rotl(er^ae, j)
		hG = eJ ^ (er ^ (d5 ^ dK)) ^ e4
		af = hD ^ hG
		fo = base.I32_rotl(eg^af, d)
		hH = eC ^ (eh ^ dW) ^ eW ^ fg
		ag = hE ^ hH
		fp = es ^ ag
		hI = fn&(fo^b) ^ fp
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hI
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC ^ hP
		hQ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
		fq = base.I32_rotl(ff^Z, g)
		fr = base.I32_rotl(ac^eb, f)
		ah = hG ^ base.I32_rotl(hH, c)
		fs = base.I32_rotl(dN^ah, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = fq ^ fr&(fs^b)
		ft = base.I32_rotl(af^eS, am)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ft ^ fs&(fq^b)
		fu = base.I32_rotl(ey^ag, al)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fu ^ fq&(ft^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fr ^ ft&(fu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fu&(fr^b) ^ fs
		ai = hF ^ hz
		fv = base.I32_rotl(fg^ai, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv ^ fo&(fp^b)
		fw = base.I32_rotl(eL^ah, f)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fw ^ fp&(fv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv&(fw^b) ^ fn
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fw&(fn^b) ^ fo
		fx = base.I32_rotl(ab^e0, n)
		fy = base.I32_rotl(ae^d5, l)
		fz = base.I32_rotl(af^dV, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = fx ^ fy&(fz^b)
		fA = base.I32_rotl(eM^ac, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fA ^ fz&(fx^b)
		fB = base.I32_rotl(ad^eB, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = fB ^ fx&(fA^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = fA&(fB^b) ^ fy
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = fB&(fy^b) ^ fz
		fC = base.I32_rotl(ae^e4, an)
		fD = base.I32_rotl(ai^eh, f)
		fE = base.I32_rotl(ad^dX, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = fC ^ fD&(fE^b)
		fF = base.I32_rotl(aa^eK, d)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fF ^ fE&(fC^b)
		fG = base.I32_rotl(ab^en, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fG ^ fC&(fF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fD ^ fF&(fG^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fG&(fD^b) ^ fE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hQ ^ hI
		fH = base.I32_rotl(ah^e5, i)
		fI = base.I32_rotl(ab^d1, q)
		fJ = base.I32_rotl(ai^dW, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fH ^ fI&(fJ^b)
		fK = base.I32_rotl(eU^Z, D)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fK ^ fJ&(fH^b)
		fL = base.I32_rotl(aa^el, p)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fL ^ fH&(fK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = fK&(fL^b) ^ fI
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = fJ ^ fL&(fI^b)
		fM = base.I32_rotl(ag^fb, n)
		fN = base.I32_rotl(Z^ef, l)
		fO = aa ^ dL
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = fM ^ fN&(fO^b)
		fP = base.I32_rotl(eW^ai, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fP ^ fO&(fM^b)
		fQ = base.I32_rotl(ah^eq, ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fQ ^ fM&(fP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fN ^ fP&(fQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fQ&(fN^b) ^ fO
		fR = base.I32_rotl(ac^dM, k)
		fS = base.I32_rotl(af^ew, p)
		fT = base.I32_rotl(ag^ea, q)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fR ^ fS&(fT^b)
		fU = base.I32_rotl(ae^eJ, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = fU&(fS^b) ^ fT
		fV = base.I32_rotl(ad^fe, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fS ^ fV&(fU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fR&(fV^b) ^ fU
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = fT&(fR^b) ^ fV
		fW = base.I32_rotl(ae^dK, g)
		fX = base.I32_rotl(ai^eC, r)
		fY = base.I32_rotl(ad^ee, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fW ^ fX&(fY^b)
		fZ = base.I32_rotl(ag^eQ, j)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fZ&(fX^b) ^ fY
		f0 = base.I32_rotl(aa^e2, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = fX ^ f0&(fZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fW&(f0^b) ^ fZ
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = fY&(fW^b) ^ f0
		f1 = base.I32_rotl(af^e9, c)
		f2 = base.I32_rotl(ah^d4, ap)
		f3 = base.I32_rotl(Z^dU, g)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f1 ^ f2&(f3^b)
		f4 = base.I32_rotl(ab^eG, r)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = f4 ^ f3&(f1^b)
		f5 = base.I32_rotl(ac^ep, aq)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f5 ^ f1&(f4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f4&(f5^b) ^ f2
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f5&(f2^b) ^ f3
		hR = *(*int32)(unsafe.Add(a, uint32(fk)+8))
		if hR != 255 {
			s = s + 32
			continue
		}
		break
		break
	}
	m.StepsLeft = aj
	return
}
func Fn20179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f3, p, cQ, f4, cR, f5, bn, f6, f7, cS, cT, f8, cU, cV, cW int32
	var cX, f9, bo, ai, cY, bp, cZ, c0, ga, aw, c1, O, gb, gc, gd, ge int32
	var bq, aQ, br, ax, u, d, gf, c2, c3, aR, gg, c4, gh, h, n, c5 int32
	var gi, aj, gj, bs, gk, f, ay, aS, gl, c6, v, gm, c7, aT, gn, c8 int32
	var c9, da, bt, az, gp, db, gq, dc, gr, gs, gt, gu, gv, bu, aA, gw int32
	var gx, gy, bv, aU, gz, dd, E, de, gA, bw, aV, gB, df, ak, gC, bx int32
	var aW, gD, dg, al, gE, aB, by, aX, gF, dh, P, di, dj, bz, aY, gG int32
	var bA, bB, am, aC, gH, bC, gI, bD, aZ, bE, a0, dk, an, bF, a1, gJ int32
	var dl, a2, aD, a3, gK, gL, gM, gN, gO, dm, gP, gQ, gR, gS, dn, gT int32
	var gU, gV, gW, gX, gY, do, gZ, g0, g1, dp, g2, g3, aE, bG, g4, g int32
	var g5, g6, dq, g7, bH, bI, g8, g9, ha, hb, w, hc, hd, dr, he, hf int32
	var bJ, hg, hh, ds, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, dt, B int32
	var y, hs, e, c, ht, hu, hv, hw, hx, du, hy, hz, hA, dv, hB, dw int32
	var ao, hC, hD, hE, hF, hG, hH, r, hI, aF, o, a4, a5, hJ, hK, hL int32
	var F, dx, hM, hN, bK, dy, dz, hO, dA, dB, hP, dC, hQ, Q, dD, R int32
	var hR, bL, dE, dF, hS, dG, dH, hT, dI, hU, S, dJ, dK, dL, hV, hW int32
	var hX, hY, hZ, h0, h1, dM, h2, dN, h3, bM, h4, dO, dP, ap, h5, h6 int32
	var h7, h8, h9, T, dQ, bN, dR, dS, ia, dT, dU, ib, dV, ic, U, dW int32
	var id, ie, dX, ig, ih, ii, ij, ik, dY, aG, dZ, bO, il, im, d0, a6 int32
	var d1, d2, d3, d4, bP, in, a7, bQ, d5, d6, d7, d8, V, d9, ea, eb int32
	var ec, ed, i, a8, G, ee, ef, io, eg, eh, aH, bR, bS, ei, bT, ip int32
	var iq, ir, bU, aI, is, it, iu, iv, iw, ix, W, ej, bV, ek, el, iy int32
	var em, en, iz, eo, iA, X, ep, iB, iC, iD, eq, aq, iE, iF, iG, iH int32
	var er, iI, iJ, es, iK, iL, bW, iM, iN, iO, et, eu, ev, iP, iQ, iR int32
	var iS, iT, iU, iV, ew, iW, iX, ex, bX, iY, l, ey, ez, iZ, i0, i1 int32
	var i2, i3, bY, i4, i5, eA, z, Y, x, bZ, a9, ar, b0, i6, q, i7 int32
	var i8, eB, i9, ja, jb, jc, jd, je, jf, jg, jh, eC, ji, jj, b1, jk int32
	var jl, jm, jn, jo, jp, eD, jq, jr, js, jt, aJ, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, eE, jD, jE, ba, bb, b2, jF, b3, eF, jG, bc, b4 int32
	var jH, jI, jJ, jK, jL, jM, eG, jN, jO, jP, jQ, as, eH, jR, eI, jS int32
	var eJ, jT, jU, aK, H, Z, aa, jV, eK, b5, jW, jX, jY, eL, eM, b6 int32
	var aL, ab, jZ, j0, j1, j2, j3, b7, j4, j5, j6, j7, j8, eN, j9, ka int32
	var I, eO, b8, kb, kc, kd, bd, b9, eP, ca, aM, ac, ke, kf, kg, kh int32
	var ki, cb, kj, kk, kl, km, kn, eQ, ko, kp, at, eR, kq, cc, be, kr int32
	var ks, kt, bf, ku, kv, kw, kx, ky, eS, kz, kA, kB, kC, cd, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, eT, kM, eU, kN, kO, kP, kQ, kR, kS int32
	var aN, k, kT, kU, kV, kW, kX, eV, kY, eW, kZ, k0, bg, k1, k2, k3 int32
	var k4, k5, ad, eX, ce, eY, eZ, k6, e0, e1, k7, e2, k8, ae, e3, k9 int32
	var t, A, j, la, s, lb, e4, lc, e5, cf, bh, ld, le, e6, lf, lg int32
	var e7, lh, li, cg, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, ch, lt int32
	var lu, lv, e8, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, ci, lG, lH int32
	var lI, lJ, cj, lK, lL, lM, e9, lN, lO, lP, lQ, fa, lR, bi, fb, lS int32
	var fc, fd, lT, lU, lV, lW, fe, lX, lY, bj, lZ, l2, l3, l4, l5, af int32
	var ff, ck, fg, fh, l6, fi, fj, l7, fk, l8, ag, fl, l9, ma, fm, mb int32
	var mc, md, me, mf, fn, fo, mg, mh, mi, fp, mj, mk, fq, ml, fr, mm int32
	var fs, mn, mo, mp, ft, fu, fv, fw, fx, fy, mq, mr, cl, ms, mt, mu int32
	var bk, mv, mw, mx, my, fz, mz, mA, mB, fA, fB, fC, aO, J, fD, fE int32
	var mC, fF, mD, fG, fH, fI, mE, cm, mF, mG, mH, cn, fJ, fK, fL, co int32
	var mI, cp, mJ, mK, mL, mM, cq, fM, mN, mO, cr, fN, fO, cs, fP, mP int32
	var mQ, fQ, mR, mS, mT, mU, mV, mW, mX, ct, mY, mZ, m0, cu, cv, ah int32
	var cw, cx, cy, cz, cA, m1, m2, m3, cB, m4, m5, m6, cC, m7, m8, m9 int32
	var cD, na, nb, nc, cE, cF, cG, K, cH, cI, cJ, fR, fS, fT, cK, fU int32
	var fV, nd, ne, cL, nf, ng, nh, ni, cM, fW, fX, bl, nj, nk, nl, nm int32
	var nn, no, au, L, C, cN, cO, np, nq, nr, ns, nt, aP, nu, fY, nv int32
	var nw, av int32
	var nx, fZ, cP, ny, nz, nA, bm, f0, f1, f2, N int64
	_, _, _, _, _, _, _, _, _ = gr, gL, gV, gZ, ha, hp, hx, ig, mb
	D = 0
	f3 = m.G0
	p = f3 - 192
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = D
	cQ = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f4 != cQ {
		goto al
	}
	bn = l0 + 48
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f6 == 6 {
		goto am
	}
	cS = 1
	m.StepsLeft = b - 1
	cT = Fn708(m, bn, cS)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if cT != 0 {
		bo = cT
		goto G
	}
	cU = bn
	cV = 9
	cW = cS
	cX = 4
an:
	m.StepsLeft = b - 1
	Fn691(m, cV, cW, 0, cX, cU)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	av = p
k:
	m.G0 = av + 192
	m.StepsLeft = b
	return
G:
	ai = bo + 16
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if 158 <= uint32(cY) {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	O = Fn17443(m, 0, p+188)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)+188))
	*(*int32)(unsafe.Add(a, _consts[86])) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if 0 < gd {
		goto aq
	}
	bq = p + 16
	aQ = p + 12
	br = 0
	ax = m.G0
	u = ax + -64
	m.G0 = u
	d = p + 188
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if br < gf {
		au = l1
		L = br
		C = p
		cN = u
		cO = O
		goto H
	}
	c2 = 0
	if O != 0 {
		goto ar
	}
	c3 = 1
as:
	if c3 != 0 {
		goto at
	}
	aR = ax + -28
	*(*int32)(unsafe.Add(a, uint32(aR))) = ai
	if ai == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	gg = Fn24553(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gg
av:
	nx = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nx
	c4 = ax + -56
	gh = m.G0
	h = gh - 272
	m.G0 = h
	n = ax + -20
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = fZ
	*(*int64)(unsafe.Add(a, uint32(n)+5)) = fZ
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c5
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5 < gi {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn17078(m, 252)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if aj == 0 {
		goto aw
	}
	base.MemoryFill(m, aj+8, int32(0), int32(244))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(aj))) = aj + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = bs
	gk = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	f = bs + gk
	ay = bs
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(ay) {
		v = ay
		goto J
	}
	aS = ay
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gl != 32 {
		v = aS
		goto J
	}
	c6 = aS + 1
	if c6 != f {
		aS = c6
		goto ax
	}
	v = f
J:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = v
	if v != f {
		goto ay
	}
az:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gO {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dm-gP < 2 {
		goto c
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if gQ&1 == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	dn = 0
	m.StepsLeft = b - 1
	Fn17274(m, gS, dm, 12, 12515, dn, dn, d)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
c:
	dp = 272
	m.G0 = h + dp
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 55439928
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = g2 - g3
	aE = ax + -48
	bG = 0
	g4 = m.G0
	g = g4 - dp
	m.G0 = g
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG < g5 {
		cE = bG
		cF = l1
		cG = g
		K = n
		cH = p
		cI = u
		cJ = O
		goto K
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = cP
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+252)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 8589934591
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = cP
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = cP
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dq = Fn17282(m, O, 0, d)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if dq != 0 {
		goto aB
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hr {
		goto L
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if dt <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
L:
	B = g + 8
	y = g + 232
	hs = m.G0
	e = hs - 176
	m.G0 = e
	c = g + 28
	m.StepsLeft = b - 1
	ht = Fn17482(m, d)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ht
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	if hv <= 0 {
		goto aC
	}
	dN = 0
aD:
	h3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nA = *(*int64)(unsafe.Add(a, uint32(y)+24))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bm
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM < h4 {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = f0
	dP = 9076928
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 8746638
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = f0
	if dO != 0 {
		goto aE
	}
	dY = 0
	aG = D
aF:
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dZ == 0 {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	if bO <= 0 {
		bf = aG
		goto m
	}
	m.StepsLeft = b - 1
	il = Fn17078(m, bO<<2)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = il
	d0 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f1 = base.I64_extend_i32_u(a6) * 28
	d1 = base.I32_wrap_i64(f1)
	d2 = d1 + 4
	if uint32(d2) < uint32(d1) {
		goto aH
	}
	d3 = d2
aI:
	if base.I32_wrap_i64(int64(uint64(f1)>>32)) != 0 {
		goto aJ
	}
	d4 = d3
aK:
	m.StepsLeft = b - 1
	bP = Fn17078(m, d4)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if bP == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = a6
	a7 = bP + 4
	if a6 == 0 {
		goto N
	}
	bQ = 28
	d5 = a6 * bQ
	d6 = d5 - bQ
	d7 = base.I32_div_u_s(d6, bQ)
	d8 = 3
	if d7&d8 != d8 {
		goto aM
	}
	ed = a7
aN:
	if uint32(d6) < 84 {
		goto N
	}
	i = ed
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 8746638
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = N
	G = 9076928
	*(*int32)(unsafe.Add(a, uint32(i+8))) = G
	*(*int32)(unsafe.Add(a, uint32(i+4))) = G
	*(*int64)(unsafe.Add(a, uint32(i+20))) = N
	*(*int64)(unsafe.Add(a, uint32(i+40))) = N
	*(*int32)(unsafe.Add(a, uint32(i+36))) = G
	*(*int32)(unsafe.Add(a, uint32(i+32))) = G
	*(*int32)(unsafe.Add(a, uint32(i+28))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+48))) = N
	*(*int64)(unsafe.Add(a, uint32(i+68))) = N
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = G
	*(*int32)(unsafe.Add(a, uint32(i+60))) = G
	*(*int32)(unsafe.Add(a, uint32(i+56))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+76))) = N
	*(*int32)(unsafe.Add(a, uint32(i+92))) = G
	*(*int32)(unsafe.Add(a, uint32(i+88))) = G
	*(*int32)(unsafe.Add(a, uint32(i+84))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+104))) = N
	*(*int64)(unsafe.Add(a, uint32(i+96))) = N
	ee = i + 112
	if ee != a7+d5 {
		i = ee
		goto aO
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ef != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
b:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if kR == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn17461(m, e+148)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
M:
	m.G0 = e + 176
	aN = m.G0
	k = aN + -64
	m.G0 = k
	kT = *(*int32)(unsafe.Add(a, uint32(d)))
	if kT <= 0 {
		goto aR
	}
aS:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	kY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = kY
v:
	m.G0 = k - -64
	bk = 0
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	if mv <= bk {
		goto aT
	}
	fI = bk
aU:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if mE == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm == 0 {
		goto O
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cm)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	m.StepsLeft = b - 1
	m.T0[mG].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
O:
	cn = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cn < fJ {
		goto aV
	}
aW:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn17080(m, mN)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cr != 0 {
		goto aX
	}
aY:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn17303(m, mS)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn17080(m, mU)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn17080(m, mW)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ct != 0 {
		goto aZ
	}
a0:
	cu = fI
	cv = l1
	ah = g
	cw = n
	cx = p
	cy = u
	cz = O
a1:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+236))
	if cA != 0 {
		goto a2
	}
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+248))
	if cB != 0 {
		goto a4
	}
a5:
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+264))
	if cC != 0 {
		goto a6
	}
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+268))
	if cD == 0 {
		cE = cu
		cF = cv
		cG = ah
		K = cw
		cH = cx
		cI = cy
		cJ = cz
		goto K
	}
	na = *(*int32)(unsafe.Add(a, uint32(cD)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+4))
	m.StepsLeft = b - 1
	m.T0[nb].(func(*base.Module, int32))(m, cD)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	cE = cu
	cF = cv
	cG = ah
	K = cw
	cH = cx
	cI = cy
	cJ = cz
K:
	m.G0 = cG + 272
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if fS == fR {
		goto P
	}
	fT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < fT {
		goto a8
	}
	bl = fS
a9:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if nj != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn17093(m, bl)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
P:
	nn = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	Fn17303(m, nn)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	au = cF
	L = cE
	C = cH
	cN = cI
	cO = cJ
H:
	m.G0 = cN - -64
	m.StepsLeft = b - 1
	Fn17277(m, cO)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(C)+188))
	*(*int32)(unsafe.Add(a, _consts[86])) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(C)+188))
	if 0 < nr {
		goto bc
	}
	if 0 <= L {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = C
	goto k
al:
	cR = 1
	m.StepsLeft = b - 1
	Fn690(m, cR, cR)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 == 0 {
		cU = D
		cV = cQ
		cW = D
		cX = 0
		goto an
	}
a:
	m.StepsLeft = b
	return
am:
	f7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = f7
	goto G
bf:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8646194)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	av = p
	goto k
ao:
	bp = ai
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 44
	m.StepsLeft = b - 1
	c0 = Fn24545(m, bp, cZ)
	a = m.M
	b = m.StepsLeft
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if ga == cZ {
		goto bh
	}
	aw = 0
bi:
	if aw != 0 {
		goto bj
	}
	c1 = cY + ai
bk:
	if 157 < uint32(c1-bp) {
		goto bf
	}
	if aw != 0 {
		bp = aw + 1
		goto bg
	}
	goto ap
bh:
	aw = c0
	goto bi
bj:
	c1 = aw
	goto bk
aq:
	m.StepsLeft = b - 1
	Fn18197(m, 0, 8428122)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	av = p
	goto k
ar:
	c3 = base.B2i32(bq == c2) | base.B2i32(ai == c2)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	au = l1
	L = br
	C = p
	cN = u
	cO = O
	goto H
au:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 0
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto c
bl:
	m.StepsLeft = b - 1
	Fn20137(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	do = aD + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = do
	m.StepsLeft = b - 1
	gZ = Fn17523(m, aA)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17560(m, h+212)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ay = do
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	gV = Fn17523(m, aA)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17560(m, h+212)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto c
bm:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gU == 44 {
		goto bl
	}
	goto d
ay:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gm == 44 {
		goto bn
	}
	if uint32(v) < uint32(f) {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
bn:
	c7 = v + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = c7
	ay = c7
	goto I
bq:
	az = h + 212
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+8)) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(az))) = h + 221
	db = 0
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = db
	gq = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(db)
	dc = bt - v
	m.StepsLeft = b - 1
	gr = Fn17147(m, az, v, dc, d)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gt {
		goto br
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)+212))
	bu = 0
	m.StepsLeft = b - 1
	aA = Fn17527(m, h+8, gv, bu, bu, bu)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	if gx != 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+268))
	bv = gy + dc
	if uint32(f) <= uint32(bv) {
		E = bv
		goto Q
	}
	aU = bv
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gz != 32 {
		E = aU
		goto Q
	}
	dd = aU + 1
	if dd != f {
		aU = dd
		goto bs
	}
	E = f
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = E
	de = 1000
	if E == f {
		aD = E
		a3 = de
		goto R
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if gA != 59 {
		aD = E
		a3 = de
		goto R
	}
	bw = E + 1
	if uint32(f) <= uint32(bw) {
		ak = bw
		goto S
	}
	aV = bw
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gB != 32 {
		ak = aV
		goto S
	}
	df = aV + 1
	if df != f {
		aV = df
		goto bt
	}
	ak = f
S:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = ak
	if ak == f {
		goto d
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if gC != 113 {
		goto d
	}
	bx = ak + 1
	if uint32(f) <= uint32(bx) {
		al = bx
		goto T
	}
	aW = bx
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gD != 32 {
		al = aW
		goto T
	}
	dg = aW + 1
	if dg != f {
		aW = dg
		goto bu
	}
	al = f
T:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al
	if al == f {
		goto d
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gE != 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al + 1
	aB = h + 268
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(f) <= uint32(by) {
		P = by
		goto U
	}
	aX = by
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gF != 32 {
		P = aX
		goto U
	}
	dh = aX + 1
	if dh != f {
		aX = dh
		goto bv
	}
	P = f
U:
	*(*int32)(unsafe.Add(a, uint32(aB))) = P
	di = -1
	if P == f {
		an = di
		goto n
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((dj-50)&255) < 254 {
		an = di
		goto n
	}
	bz = P + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	aY = dj*1000 - 48000
	if f == bz {
		an = aY
		goto n
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if gG != 46 {
		an = aY
		goto n
	}
	bA = P + 2
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA
	if bA == f {
		a0 = aY
		goto V
	}
	bB = bA
	am = 100
	aC = aY
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = (gH - 48) & 255
	if 9 < uint32(bC) {
		a0 = aC
		goto V
	}
	if 0 < am {
		goto bx
	}
	if am != 0 {
		bD = am
		aZ = aC
		goto W
	}
	bD = -1
	aZ = aC + base.B2i32(4 < uint32(bC))
W:
	bE = bB + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	if bE != f {
		bB = bE
		am = bD
		aC = aZ
		goto bw
	}
	a0 = aZ
V:
	if 1001 <= a0 {
		goto by
	}
	dk = a0
bz:
	an = dk
n:
	if an < 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(f) <= uint32(bF) {
		a2 = bF
		goto X
	}
	a1 = bF
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gJ != 32 {
		a2 = a1
		goto X
	}
	dl = a1 + 1
	if dl != f {
		a1 = dl
		goto bA
	}
	a2 = f
X:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = a2
	aD = a2
	a3 = an
R:
	if aD != f {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn20137(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gL = Fn17523(m, aA)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17560(m, h+212)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto az
bo:
	aT = v
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c8 = gn - 32
	if int32(1)<<(uint(c8)%32)&134221825 != 0 {
		goto bC
	}
	c9 = 0
bD:
	if c9 != 0 {
		bt = aT
		goto bE
	}
	da = aT + 1
	if da != f {
		aT = da
		goto bB
	}
	bt = f
bE:
	if v != bt {
		goto bq
	}
	goto bp
bC:
	c9 = base.B2i32(uint32(c8) <= 27)
	goto bD
br:
	m.StepsLeft = b - 1
	Fn17560(m, az)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto c
bx:
	gI = base.I32_div_u_s(am, int32(10))
	bD = gI
	aZ = am*bC + aC
	goto W
by:
	dk = -1
	goto bz
aB:
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn17527(m, g+28, dq, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+228)))
	if g9 != 0 {
		goto bF
	}
	w = g + 232
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hc {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hd == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	ds = Fn17531(m, bI)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if ds != 0 {
		goto Y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
Y:
	hk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn17338(m, hk, ds, w)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	hp = Fn17523(m, bI)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto aA
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	ha = Fn17523(m, bI)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cu = 0
	cv = l1
	ah = g
	cw = n
	cx = p
	cy = u
	cz = O
	goto a1
bI:
	hm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	m.StepsLeft = b - 1
	m.T0[hn].(func(*base.Module, int32))(m, bJ)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto o
bG:
	m.StepsLeft = b - 1
	dr = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if dr == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	bJ = Fn17331(m, dr, 10741, 0, w)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bJ
	goto bH
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hf {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto o
aC:
	hw = *(*int32)(unsafe.Add(a, _consts[87]))
	if hw == 2 {
		goto Z
	}
	hx = 57648288
	du = 0
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if hy == du {
		goto bK
	}
bL:
	hA = *(*int32)(unsafe.Add(a, _consts[87]))
	if hA == 0 {
		goto bM
	}
	hB = *(*int32)(unsafe.Add(a, _consts[87]))
	if hB != 1 {
		dw = du
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h2 = *(*int32)(unsafe.Add(a, _consts[89]))
	dN = h2
	goto aD
Z:
	dM = *(*int32)(unsafe.Add(a, _consts[90]))
	if dM <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	goto w
bN:
	if dw == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	ao = Fn17482(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if hD <= 0 {
		goto bO
	}
bP:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[90])) = h1
	*(*int32)(unsafe.Add(a, _consts[87])) = 2
	goto w
bK:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	hz = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(hz)
	goto bL
aa:
	goto bN
bM:
	dv = 1
	*(*int32)(unsafe.Add(a, _consts[87])) = dv
	dw = dv
	goto aa
bO:
	hE = *(*int32)(unsafe.Add(a, uint32(ao)+268))
	if hE == 0 {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	if hF == 0 {
		goto x
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+276))
	if hG == 0 {
		goto x
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+288))
	if hH != 0 {
		goto bQ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
ab:
	goto bP
bQ:
	m.StepsLeft = b - 1
	r = Fn17078(m, 56)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if r == 0 {
		goto bR
	}
	aF = m.G0
	o = aF + -64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -1
	a4 = ao + 268
	ny = *(*int64)(unsafe.Add(a, uint32(a4)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = ny
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = hL
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dx
	nz = *(*int64)(unsafe.Add(a, uint32(a4)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = nz
	hM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = hM
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = F
	hN = 8843244
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hN
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 8572458
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 8607017
	bK = int32(*(*int8)(unsafe.Add(a, _consts[91])))
	if uint32((bK-48)&255) <= 9 {
		goto bS
	}
	dB = bK - 65
	if 25 < uint32(dB) {
		Q = F
		goto e
	}
	hP = int32(*(*int8)(unsafe.Add(a, _consts[92])))
	dC = hP - 65
	if 25 < uint32(dC) {
		Q = F
		goto e
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if hQ != 0 {
		Q = F
		goto e
	}
	Q = dB*26 + dC + 1001
e:
	dD = Q
bT:
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = dD
	R = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	hR = 8903052
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8572458
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 8607017
	bL = int32(*(*int8)(unsafe.Add(a, _consts[94])))
	if uint32((bL-48)&255) <= 9 {
		goto bU
	}
	dH = bL - 65
	if 25 < uint32(dH) {
		S = R
		goto f
	}
	hT = int32(*(*int8)(unsafe.Add(a, _consts[95])))
	dI = hT - 65
	if 25 < uint32(dI) {
		S = R
		goto f
	}
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if hU != 0 {
		S = R
		goto f
	}
	S = dH*26 + dI + 1001
f:
	dJ = S
bV:
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = dJ
	dK = aF + -56
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dK
	dL = 0
	m.StepsLeft = b - 1
	hV = Fn20142(m, r, aF+-28, aF+-60, 1, 400, dL, dL)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = int32(uint32(hV)>>3) & 127
	hX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if hX != 0 {
		goto bW
	}
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if hZ != 0 {
		goto bY
	}
bZ:
	m.G0 = o - -64
	*(*int32)(unsafe.Add(a, _consts[89])) = r
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[97])) = 12518
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	goto ab
bS:
	dy = int32(*(*int8)(unsafe.Add(a, _consts[92])))
	if uint32((dy-58)&255) < 246 {
		Q = F
		goto e
	}
	dz = int32(*(*int8)(unsafe.Add(a, _consts[93])))
	if uint32((dz-58)&255) < 246 {
		Q = F
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if hO != 0 {
		Q = F
		goto e
	}
	dA = 10
	dD = (bK*dA+dy)*dA + dz - 5327
	goto bT
bU:
	dE = int32(*(*int8)(unsafe.Add(a, _consts[95])))
	if uint32((dE-58)&255) < 246 {
		S = R
		goto f
	}
	dF = int32(*(*int8)(unsafe.Add(a, _consts[96])))
	if uint32((dF-58)&255) < 246 {
		S = R
		goto f
	}
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if hS != 0 {
		S = R
		goto f
	}
	dG = 10
	dJ = (bL*dG+dE)*dG + dF - 5327
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn17461(m, dK)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn17461(m, aF+-28)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bZ
aE:
	m.StepsLeft = b - 1
	ap = Fn17531(m, dO)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	if ap == 0 {
		goto b0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h6 {
		goto ac
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+200)))
	if h7 != 0 {
		goto ac
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if h9 != 0 {
		goto b1
	}
ac:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	dQ = 9076928
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8746638
	bN = int32(*(*int8)(unsafe.Add(a, _consts[100])))
	if uint32((bN-48)&255) <= 9 {
		goto b2
	}
	dU = bN - 65
	if 25 < uint32(dU) {
		U = T
		goto g
	}
	ib = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	dV = ib - 65
	if 25 < uint32(dV) {
		U = T
		goto g
	}
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ic != 0 {
		U = T
		goto g
	}
	U = dU*26 + dV + 1001
g:
	dW = U
b3:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dW
b4:
	dX = e + 36
	m.StepsLeft = b - 1
	ig = Fn17462(m, e+148, dX)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ii != 0 {
		goto b5
	}
b6:
	ik = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ik {
		goto b
	}
	dY = e + 148
	aG = ap
	goto aF
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
b1:
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn17483(m, e+36, id, ap, 0, d)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto b4
b2:
	dR = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	if uint32((dR-58)&255) < 246 {
		U = T
		goto g
	}
	dS = int32(*(*int8)(unsafe.Add(a, _consts[102])))
	if uint32((dS-58)&255) < 246 {
		U = T
		goto g
	}
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if ia != 0 {
		U = T
		goto g
	}
	dT = 10
	dW = (bN*dT+dR)*dT + dS - 5327
	goto b3
b5:
	m.StepsLeft = b - 1
	Fn17461(m, dX)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto b6
m:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	ku = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ku == 1 {
		goto b7
	}
b8:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= kx {
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if ky != 0 {
		goto b9
	}
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kQ
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bf = aG
	goto m
aP:
	io = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eg = io << 2
	if eg != 0 {
		goto ca
	}
cb:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < eh {
		goto cc
	}
	ev = eh
cd:
	m.StepsLeft = b - 1
	iP = Fn17300(m, 12519, 12520, 10740, ev, d)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iP
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iR {
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	iT = Fn17078(m, iS<<2)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iT
	iV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ew = Fn17078(m, iV<<2)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ew
	iX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ew != 0 {
		goto ce
	}
	ex = 0
cf:
	if ex == 0 {
		goto cg
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + 36
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 100
	*(*int32)(unsafe.Add(a, uint32(l))) = e + 45
	if base.B2i32(bX < 101)|base.B2i32(ey < iY) != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	ez = Fn17078(m, bX)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if ez == 0 {
		goto ad
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if i0 != 0 {
		goto ch
	}
ci:
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(i3)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
ad:
	bY = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if i4 <= bY {
		goto cj
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kb == 0 {
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn17080(m, kc)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto b
aH:
	d3 = d0
	goto aI
aJ:
	d4 = d0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto aQ
aM:
	V = a7
	d9 = 0 - (d7+1)&3
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 8746638
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = f2
	ea = 9076928
	*(*int32)(unsafe.Add(a, uint32(V+8))) = ea
	*(*int32)(unsafe.Add(a, uint32(V+4))) = ea
	*(*int64)(unsafe.Add(a, uint32(V+20))) = f2
	eb = V + 28
	ec = d9 + 1
	if ec != 0 {
		V = eb
		d9 = ec
		goto ck
	}
	ed = eb
	goto aN
ca:
	base.MemoryFill(m, ef, int32(0), eg)
	goto cb
cc:
	aH = bG
	bR = 0
	bS = D
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = 0
	if aH < bT {
		bU = bT
		goto ae
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ip <= aH {
		bU = bT
		goto ae
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+aH<<2)))
	bU = ir
ae:
	m.StepsLeft = b - 1
	aI = Fn17531(m, bU)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(it+bR))) = aI
	if aI == 0 {
		goto cm
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iu {
		goto af
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+200)))
	if iv != 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if ix != 0 {
		goto cn
	}
af:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	ej = 9076928
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8746638
	bV = int32(*(*int8)(unsafe.Add(a, _consts[100])))
	if uint32((bV-48)&255) <= 9 {
		goto co
	}
	en = bV - 65
	if 25 < uint32(en) {
		X = W
		goto h
	}
	iz = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	eo = iz - 65
	if 25 < uint32(eo) {
		X = W
		goto h
	}
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if iA != 0 {
		X = W
		goto h
	}
	X = en*26 + eo + 1001
h:
	ep = X
cp:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ep
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eq = e + 36
	m.StepsLeft = b - 1
	aq = Fn17462(m, iD+bS, eq)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if iF != 0 {
		goto cr
	}
cs:
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if iH == 0 {
		goto ct
	}
cu:
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iO {
		goto b
	}
	et = aH + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if et < eu {
		aH = et
		bR = bR + 4
		bS = bS + 28
		goto cl
	}
	ev = eu
	goto cd
cm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
cn:
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn17483(m, e+36, iB, aI, 0, d)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto cq
co:
	ek = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	if uint32((ek-58)&255) < 246 {
		X = W
		goto h
	}
	el = int32(*(*int8)(unsafe.Add(a, _consts[102])))
	if uint32((el-58)&255) < 246 {
		X = W
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if iy != 0 {
		X = W
		goto h
	}
	em = 10
	ep = (bV*em+ek)*em + el - 5327
	goto cp
cr:
	m.StepsLeft = b - 1
	Fn17461(m, eq)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto cs
ct:
	er = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	iI = Fn24553(m, er)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iJ = Fn17136(m, er, iI)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	iK = Fn24553(m, es)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iL = Fn17136(m, es, iK)
	a = m.M
	b = m.StepsLeft
	bW = 37
	iM = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = ((iL+iJ*bW)*bW+iM)*bW + iN
	goto cu
ce:
	ex = iX
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn17080(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto ci
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kr == 0 {
		bf = be
		goto m
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn17080(m, ks)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	bf = be
	goto m
z:
	if b9 <= 0 {
		cc = bd
		be = Z
		goto y
	}
	eP = 0
	ca = eP
	aM = eP
	ac = bd
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l)))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+aM))))
	if kf != 3 {
		at = ac
		goto p
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kg {
		at = ac
		goto p
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = ki + ca
	m.StepsLeft = b - 1
	kj = Fn17319(m, kh, cb)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 0 {
		at = ac
		goto p
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn17315(m, kl, cb, aM, d)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kn {
		at = ac
		goto p
	}
	eQ = ac << 2
	ko = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eQ+ko))) = cb
	kp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kp+eQ))) = aM
	at = ac + 1
p:
	eR = aM + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eR < kq {
		ca = ca + 28
		aM = eR
		ac = at
		goto cv
	}
	cc = at
	be = Z
	goto y
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i5 <= 0 {
		cc = bY
		be = aG
		goto y
	}
	eA = 0
	z = dY
	Y = eA
	x = bY
	bZ = eA
	a9 = aG
	ar = D
	b0 = D
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = i6 + bZ
	if z != 0 {
		goto ag
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if i7&1 == 0 {
		goto ag
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(i8+b0)))
	i9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ja = 1
	*(*uint8)(unsafe.Add(a, uint32(i9+Y))) = uint8(ja)
	jb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jb {
		goto A
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	jd = Fn17319(m, jc, q)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd != 0 {
		goto cx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn17315(m, jf, q, 0, d)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jh {
		goto A
	}
	eC = x << 2
	ji = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eC+ji))) = q
	jj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jj+eC))) = 0
	aK = q
	H = x + 1
	Z = eB
	aa = ar
q:
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jV {
		goto A
	}
	eK = Y + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eK < b5 {
		z = aK
		Y = eK
		x = H
		bZ = bZ + 28
		a9 = Z
		ar = aa
		b0 = b0 + 4
		goto cw
	}
	eL = 0
	if base.B2i32(b5 <= eL)|base.B2i32(aa <= eL) != 0 {
		bd = H
		b9 = b5
		goto z
	}
	eM = 0
	b6 = eM
	aL = eM
	ab = H
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+aL))))
	if j0 != 2 {
		I = ab
		goto r
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j1 {
		I = ab
		goto r
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = j3 + b6
	m.StepsLeft = b - 1
	j4 = Fn17319(m, j2, b7)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 != 0 {
		I = ab
		goto r
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn17315(m, j6, b7, aL, d)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j8 {
		I = ab
		goto r
	}
	eN = ab << 2
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eN+j9))) = b7
	ka = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ka+eN))) = aL
	I = ab + 1
r:
	eO = aL + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b8 <= eO {
		bd = I
		b9 = b8
		goto z
	}
	if I < H+aa {
		b6 = b6 + 28
		aL = eO
		ab = I
		goto cy
	}
	bd = I
	b9 = b8
	goto z
cz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if jW == 0 {
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn17080(m, jX)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto b
A:
	goto cz
ag:
	if z == 0 {
		goto ah
	}
	b1 = 0
	jk = *(*int32)(unsafe.Add(a, uint32(q)))
	jl = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	jm = Fn24546(m, jk, jl)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		aJ = b1
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	jp = Fn24546(m, jn, jo)
	a = m.M
	b = m.StepsLeft
	if jp != 0 {
		aJ = b1
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if eD != jq {
		aJ = b1
		goto s
	}
	if 0 < eD {
		aJ = 1
		goto s
	}
	jr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	jt = Fn24546(m, jr, js)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(jt == 0)
s:
	if aJ == 0 {
		goto ah
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l)))
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(ju+Y))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jw {
		ba = x
		goto B
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	jy = Fn17319(m, jx, q)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		ba = x
		goto B
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn17315(m, jA, q, Y, d)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jC {
		ba = x
		goto B
	}
	eE = x << 2
	jD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eE+jD))) = q
	jE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jE+eE))) = Y
	ba = x + 1
B:
	aK = z
	H = ba
	Z = a9
	aa = ar
	goto q
cx:
	aK = q
	H = x
	Z = eB
	aa = ar
	goto q
ah:
	bb = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if jF <= bb {
		eI = bb
		goto cA
	}
	b3 = bb
	eF = bb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	bc = jG + b3
	b4 = 0
	jH = *(*int32)(unsafe.Add(a, uint32(q)))
	jI = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	jJ = Fn24546(m, jH, jI)
	a = m.M
	b = m.StepsLeft
	if jJ != 0 {
		as = b4
		goto t
	}
	jK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	jM = Fn24546(m, jK, jL)
	a = m.M
	b = m.StepsLeft
	if jM != 0 {
		as = b4
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if eG != jN {
		as = b4
		goto t
	}
	if 0 < eG {
		as = 1
		goto t
	}
	jO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	jQ = Fn24546(m, jO, jP)
	a = m.M
	b = m.StepsLeft
	as = base.B2i32(jQ == 0)
t:
	if as != 0 {
		goto cC
	}
	eH = eF + 1
	jR = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if eH < jR {
		b3 = b3 + 28
		eF = eH
		goto cB
	}
cC:
	eI = base.B2i32(as != 0)
cA:
	jS = *(*int32)(unsafe.Add(a, uint32(l)))
	eJ = jS + Y
	if eI == 0 {
		jU = 3
		*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jU)
		aK = z
		H = x
		Z = a9
		aa = ar
		goto q
	}
	jT = 2
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jT)
	aK = z
	H = x
	Z = a9
	aa = ar + 1
	goto q
b7:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kw
	goto b8
b9:
	eS = e + 36
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	kA = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	Fn20145(m, eS, kz, kA, d)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eS
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = e + 4
	kD = *(*int32)(unsafe.Add(a, uint32(c)))
	kE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	m.StepsLeft = b - 1
	Fn20145(m, cd, kD, kE, d)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	kI = Fn20142(m, kC, cd, e+32, 1, 800, kG, kH)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if kK != 0 {
		goto cD
	}
cE:
	eT = 0
	kM = *(*int32)(unsafe.Add(a, uint32(d)))
	if kM <= eT {
		goto cF
	}
	eU = eT
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	kN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kN == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17461(m, e+36)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
cD:
	m.StepsLeft = b - 1
	Fn17461(m, cd)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto cE
cF:
	eU = int32(uint32(kI)>>3)&127 + 1
	goto cG
cH:
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aE
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	m.StepsLeft = b - 1
	bg = m.T0[k0].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bg
	k2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < k2 {
		goto ai
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+200)))
	if k3 != 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if k5 != 0 {
		goto cI
	}
ai:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad
	eX = 9076928
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8746638
	ce = int32(*(*int8)(unsafe.Add(a, _consts[100])))
	if uint32((ce-48)&255) <= 9 {
		goto cJ
	}
	e1 = ce - 65
	if 25 < uint32(e1) {
		ae = ad
		goto i
	}
	k7 = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	e2 = k7 - 65
	if 25 < uint32(e2) {
		ae = ad
		goto i
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if k8 != 0 {
		ae = ad
		goto i
	}
	ae = e1*26 + e2 + 1001
i:
	e3 = ae
cK:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e3
cL:
	t = aN + -32
	A = aN + -60
	j = aN + -24
	la = m.G0
	s = la - 32
	m.G0 = s
	lb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lb {
		goto cM
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e5 = -1
	cf = lc << 3
	bh = D
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ld == 0 {
		goto aj
	}
	le = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if le == 0 {
		goto cO
	}
cP:
	ll = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ll)
	lm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ln = Fn17309(m, lm, A, s+4)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if lp == 0 {
		goto aj
	}
	if j == 0 {
		goto u
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lq {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	lr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lr == 1 {
		goto cQ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ch != 0 {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	e8 = Fn17078(m, 204)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if e8 != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
u:
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(t))) = ln
l:
	m.G0 = s + 32
	mj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if mj != 0 {
		goto cU
	}
cV:
	fq = 0
	ml = *(*int32)(unsafe.Add(a, uint32(d)))
	if ml <= fq {
		goto cW
	}
cX:
	fs = -1
	fu = fs
	fv = fs
	fw = fq
	fx = 0
	fy = g + 84
cY:
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	mq = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if mr != 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if cl == 0 {
		goto v
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cl)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	m.StepsLeft = b - 1
	m.T0[mt].(func(*base.Module, int32))(m, cl)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto v
aR:
	kU = *(*int32)(unsafe.Add(a, uint32(aE)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW != 0 {
		goto cH
	}
	goto aS
cI:
	m.StepsLeft = b - 1
	Fn17483(m, aN+-60, eW, bg, 0, d)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto cL
cJ:
	eY = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	if uint32((eY-58)&255) < 246 {
		ae = ad
		goto i
	}
	eZ = int32(*(*int8)(unsafe.Add(a, _consts[102])))
	if uint32((eZ-58)&255) < 246 {
		ae = ad
		goto i
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if k6 != 0 {
		ae = ad
		goto i
	}
	e0 = 10
	e3 = (ce*e0+eY)*e0 + eZ - 5327
	goto cK
cM:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e4)
	goto l
C:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fp)
	goto l
cZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto C
c0:
	if bi < 0 {
		goto c1
	}
	mg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(mg)
	mh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mi = *(*int32)(unsafe.Add(a, uint32(mh+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = mi
	goto l
aj:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	ci = Fn20142(m, lB, A, lC, lD, cf, lE, lF)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if 0 <= ci {
		goto c2
	}
	bi = e5
	fb = cf
c3:
	if j == 0 {
		goto D
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fc = fb - lS<<3
	if fc <= 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(fd)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	m.StepsLeft = b - 1
	lV = m.T0[lU].(func(*base.Module, int32) int32)(m, fd)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(fe)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+12))
	m.StepsLeft = b - 1
	bj = m.T0[lY].(func(*base.Module, int32) int32)(m, fe)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bj
	l2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < l2 {
		goto ak
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+200)))
	if l3 != 0 {
		goto ak
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if l5 != 0 {
		goto c4
	}
ak:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	ff = 9076928
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8746638
	ck = int32(*(*int8)(unsafe.Add(a, _consts[100])))
	if uint32((ck-48)&255) <= 9 {
		goto c5
	}
	fj = ck - 65
	if 25 < uint32(fj) {
		ag = af
		goto j
	}
	l7 = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	fk = l7 - 65
	if 25 < uint32(fk) {
		ag = af
		goto j
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if l8 != 0 {
		ag = af
		goto j
	}
	ag = fj*26 + fk + 1001
j:
	fl = ag
c6:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fl
c7:
	fm = s + 4
	m.StepsLeft = b - 1
	mb = Fn17462(m, A, fm)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if md != 0 {
		goto c8
	}
c9:
	mf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mf {
		goto da
	}
	e5 = bi
	cf = fc
	bh = bh + 1
	goto cN
cO:
	e6 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	lf = Fn24553(m, e6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lg = Fn17136(m, e6, lf)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	lh = Fn24553(m, e7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	li = Fn17136(m, e7, lh)
	a = m.M
	b = m.StepsLeft
	cg = 37
	lj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ((li+lg*cg)*cg+lj)*cg + lk
	goto cP
cQ:
	ls = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ls
	goto u
cR:
	lt = *(*int32)(unsafe.Add(a, uint32(ch)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	m.StepsLeft = b - 1
	m.T0[lu].(func(*base.Module, int32))(m, ch)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto cS
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	ly = Fn17528(m, e8, lx)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ly
	goto u
c2:
	if j != 0 {
		goto db
	}
dc:
	bi = int32(uint32(ci) >> 10)
	fb = ci & 1023
	goto c3
db:
	lH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lH {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	lI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lI == 1 {
		goto dd
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cj != 0 {
		goto de
	}
df:
	m.StepsLeft = b - 1
	e9 = Fn17078(m, 204)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if e9 == 0 {
		goto cZ
	}
	lO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	lP = Fn17528(m, e9, lO)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fa = lP
dg:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = fa
	lR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lR {
		goto C
	}
	goto dc
dd:
	lJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fa = lJ
	goto dg
de:
	lK = *(*int32)(unsafe.Add(a, uint32(cj)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	m.StepsLeft = b - 1
	m.T0[lL].(func(*base.Module, int32))(m, cj)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto df
D:
	goto c0
c4:
	l9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn17483(m, s+4, l9, bj, 0, d)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto c7
c5:
	fg = int32(*(*int8)(unsafe.Add(a, _consts[101])))
	if uint32((fg-58)&255) < 246 {
		ag = af
		goto j
	}
	fh = int32(*(*int8)(unsafe.Add(a, _consts[102])))
	if uint32((fh-58)&255) < 246 {
		ag = af
		goto j
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if l6 != 0 {
		ag = af
		goto j
	}
	fi = 10
	fl = (ck*fi+fg)*fi + fh - 5327
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn17461(m, fm)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto c9
da:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fn)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fn)
	goto l
c1:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fo)
	goto l
cU:
	m.StepsLeft = b - 1
	Fn17461(m, A)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto cV
dh:
	mn = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(k)+60))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fu = ft
	fv = mo
	fw = mn
	fx = fr
	fy = mp + ft<<2
	goto cY
cW:
	fr = 1
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if mm&fr != 0 {
		goto dh
	}
	goto cX
aT:
	mw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 <= mw {
		goto di
	}
	if aQ == 0 {
		J = bk
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	J = bk
E:
	fD = 156
	fE = 0
	if base.B2i32(d == fE)|base.B2i32(J < fE) != 0 {
		goto F
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mC {
		goto F
	}
	if J < fD {
		goto dj
	}
	if fD == J {
		goto dk
	}
	fG = 15
dl:
	fH = fG
dm:
	*(*int32)(unsafe.Add(a, uint32(d))) = fH
F:
	fI = J
	goto aU
di:
	if aQ == 0 {
		goto dn
	}
	my = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(fz)+32))
	mA = *(*int32)(unsafe.Add(a, uint32(my)+32))
	m.StepsLeft = b - 1
	mB = Fn24546(m, mz, mA)
	a = m.M
	b = m.StepsLeft
	if mB == 0 {
		goto do
	}
	fA = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	fB = fz
dq:
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	m.StepsLeft = b - 1
	aO = Fn24553(m, fC)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(156 < aO)|base.B2i32(aO == 0) != 0 {
		J = aO
		goto E
	}
	base.MemoryCopy(m, bq, fC, aO)
	J = aO
	goto E
dn:
	mx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fB = mx
	goto dq
do:
	fA = 1
	goto dp
dj:
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+J))) = uint8(fF)
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if mD == -124 {
		fH = fF
		goto dm
	}
	goto F
dk:
	fG = -124
	goto dl
aV:
	fK = cn
	fL = fJ
	co = cn
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(mI+co)))
	if cp != 0 {
		goto ds
	}
	cq = fL
dt:
	fM = fK + 1
	if fM < cq {
		fK = fM
		fL = cq
		co = co + 4
		goto dr
	}
	goto aW
ds:
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	m.StepsLeft = b - 1
	m.T0[mK].(func(*base.Module, int32))(m, cp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = mM
	goto dt
aX:
	fN = cr - 4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO != 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn17093(m, fN)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto aY
du:
	cs = fO * 28
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = cr + cs
	mP = *(*int32)(unsafe.Add(a, uint32(fP-16)))
	if mP != 0 {
		goto dx
	}
dy:
	fQ = cs - 28
	if fQ != 0 {
		cs = fQ
		goto dw
	}
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn17461(m, fP-28)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto dy
aZ:
	mY = *(*int32)(unsafe.Add(a, uint32(ct)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	m.StepsLeft = b - 1
	m.T0[mZ].(func(*base.Module, int32))(m, ct)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto a0
a2:
	m1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	m.StepsLeft = b - 1
	m.T0[m2].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto a3
a4:
	m4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m.StepsLeft = b - 1
	m.T0[m5].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto a5
a6:
	m7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+4))
	m.StepsLeft = b - 1
	m.T0[m8].(func(*base.Module, int32))(m, cC)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto a7
a8:
	cK = 0
	fU = fR
	fV = fT
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(K)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	cL = *(*int32)(unsafe.Add(a, uint32(ne+cK)))
	if cL != 0 {
		goto dA
	}
	cM = fV
dB:
	fW = fU + 1
	if fW < cM {
		cK = cK + 12
		fU = fW
		fV = cM
		goto dz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(K)))
	if fX == 0 {
		goto P
	}
	bl = fX
	goto a9
dA:
	nf = *(*int32)(unsafe.Add(a, uint32(cL)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	m.StepsLeft = b - 1
	m.T0[ng].(func(*base.Module, int32))(m, cL)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = ni
	goto dB
ba:
	nk = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	Fn17080(m, nk)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn18197(m, 0, 8713754)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = C
	goto k
dC:
	m.StepsLeft = b - 1
	aP = Fn5032(m, L&2147483640+24)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP))) = 94489280513
	fY = aP + 16
	if L != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(au))) = aP
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(fY+L))) = uint8(nv)
	av = C
	goto k
bd:
	nt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if nt != 0 {
		goto dC
	}
	goto be
dD:
	base.MemoryCopy(m, fY, C+16, L)
	goto dE
}
func Fn24441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn24444(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
