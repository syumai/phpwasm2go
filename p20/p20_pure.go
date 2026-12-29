//go:build !arm64 && !amd64

package p20

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p14"
	"unsafe"
)

func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, hu, c, c8, c9, ab, ac, ad, da, db, dc, dd, de, df, dg, dh int32
	var ae, Q, R, hv, bj, bk, t, hw, hx, bl, hy, hz, di, hA, hB, hC int32
	var dj, dk, dl, f, g, j, h, i, k, dm, hD, hE, hF, hG, bm, dn int32
	var hH, do, dp, ao, p, dq, hI, S, hJ, hK, bn, hL, ap, hM, hN, F int32
	var dr, hO, hP, bo, ds, dt, hQ, hR, hS, aJ, hT, hU, hV, aK, du, dv int32
	var aL, hW, hX, af, hY, hZ, h0, bp, h1, h2, aM, h3, h4, h5, h6, aN int32
	var bq, dw, C, br, bs, bt, h7, dx, dy, h8, h9, ia, dz, bu, ib, bv int32
	var ic, id, dA, dB, dC, ie, dD, ig, dE, ih, ag, ii, ij, ik, bw, dF int32
	var il, im, in, io, ip, dG, iq, ir, bx, dH, by, aq, bz, bA, bB, is int32
	var it, dI, dJ, iu, bC, bD, bE, bF, ah, ar, iv, bG, dK, iw, dL, dM int32
	var dN, dO, dP, bH, ix, iy, iz, iA, iB, dQ, dR, dS, as, bI, bJ, dT int32
	var bK, iC, iD, iE, dU, dV, dW, at, bL, au, iF, iG, dX, iH, iI, iJ int32
	var iK, d, bM, e, dY, iL, iM, aO, dZ, d0, iN, iO, iP, d1, iQ, iR int32
	var iS, H, av, w, T, iT, aw, d2, iU, r, d3, d4, iV, iW, d5, d6 int32
	var iX, iY, iZ, i0, ax, i1, i2, i3, i4, aP, i5, bN, i6, d7, d8, bO int32
	var d9, i7, ea, i8, eb, i9, ec, ja, jb, jc, jd, je, jf, jg, ed, jh int32
	var ee, ef, eg, ji, eh, ay, jj, I, jk, aQ, bP, bQ, bR, jl, bS, jm int32
	var jn, aR, bT, jo, jp, ei, jq, jr, bU, aS, aT, js, bV, x, aU, jt int32
	var ju, ej, jv, jw, jx, jy, jz, jA, bW, ek, el, em, en, eo, ep, eq int32
	var er, aV, aW, jB, l, D, jC, es, jD, bX, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, bY, jS, jT, jU, jV, jW, y, et int32
	var eu, jX, bZ, jY, ev, ew, jZ, ex, j0, j1, ey, ez, j2, eA, eB, j3 int32
	var eC, j4, j5, eD, eE, j6, j7, b0, j8, aX, aY, j9, o, eF, eG, ka int32
	var b1, b2, kb, eH, ai, kc, kd, ke, aZ, eI, kf, kg, kh, ki, b3, kj int32
	var eJ, eK, kk, eL, kl, km, kn, eM, eN, ko, eO, kp, kq, kr, eP, a0 int32
	var b4, b5, b6, aj, eQ, ks, eR, eS, kt, eT, ku, kv, b7, b8, kw, eU int32
	var eV, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, b9, eW, kH, a1, kI int32
	var kJ, kK, ca, eX, kL, a2, eY, kM, kN, eZ, kO, z, J, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, e0, kZ, K, k0, s, e1, k1, k2, k3 int32
	var k4, k5, k6, a3, e2, k7, k8, k9, la, cb, lb, e3, e4, lc, e5, ld int32
	var le, a4, e6, lf, e7, lg, e8, lh, e9, fa, li, fb, lj, lk, fc, fd int32
	var fe, ll, lm, ln, lo, cc, lp, lq, a5, ff, cd, fg, fh, ak, lr, fi int32
	var ls, a6, lt, lu, fj, lv, lw, lx, fk, ly, lz, lA, fl, lB, lC, ce int32
	var fm, fn, cf, lD, fo, lE, lF, fp, fq, lG, a7, cg, lH, lI, L, lJ int32
	var lK, lL, ch, lM, lN, fr, lO, lP, fs, U, ft, lQ, fu, fv, lR, fw int32
	var fx, lS, fy, lT, lU, lV, lW, lX, ci, al, fz, lY, E, fA, lZ, l3 int32
	var fB, l4, fC, V, fD, l5, fE, fF, l6, fG, fH, l7, fI, l8, l9, ma int32
	var cj, mb, mc, fJ, md, me, fK, mf, mg, ck, mh, mi, mj, mk, ml, cl int32
	var mm, W, mn, u, mo, mp, mq, mr, ms, mt, mu, cm, mv, fL, fM, mw int32
	var fN, mx, my, cn, fO, fP, fQ, mz, fR, mA, fS, fT, mB, fU, mC, mD int32
	var fV, fW, fX, mE, mF, co, mG, mH, fY, mI, az, mJ, fZ, mK, mL, cp int32
	var mM, mN, mO, f0, X, cq, f1, mP, q, cr, mQ, mR, aA, f2, cs, mS int32
	var ct, cu, cv, f3, mT, mU, f4, f5, f6, f7, f8, aB, f9, mV, mW, mX int32
	var mY, cw, mZ, ga, gb, m0, gc, m1, m2, a8, m3, gd, ge, m4, gf, m5 int32
	var m6, cx, m7, gg, gh, m8, gi, m9, na, nb, gj, gk, nc, gl, nd, ne int32
	var cy, gm, cz, cA, a9, nf, gn, gp, ng, gq, nh, ni, gr, gs, nj, gt int32
	var gu, nk, nl, nm, nn, cB, no, gv, gw, np, am, cC, cD, gx, nq, gy int32
	var nr, ns, cE, ba, bb, gz, nt, v, nu, gA, nv, gB, nw, gC, nx, ny int32
	var nz, nA, nB, nC, cF, nD, nE, nF, gD, nG, gE, gF, cG, nH, N, nI int32
	var n, nJ, nK, nL, cH, cI, nM, aC, cJ, bc, gG, nN, nO, nP, nQ, cK int32
	var nR, gH, gI, nS, gJ, nT, nU, bd, nV, gK, gL, nW, gM, nX, nY, nZ int32
	var gN, gO, n0, gP, n1, n2, gQ, gR, gS, A, gT, cL, n3, n4, n5, n6 int32
	var cM, gU, n7, B, n8, gV, n9, gW, oa, gX, ob, gY, oc, gZ, od, g0 int32
	var g1, oe, g2, of, og, oh, oi, cN, cO, g3, g4, g5, g6, oj, ok, g7 int32
	var ol, om, on, g8, an, cP, g9, G, cQ, oo, op, oq, or, os, cR, cS int32
	var ot, ou, ov, ow, ha, ox, oy, oz, hb, aD, hc, oA, oB, oC, aE, oD int32
	var oE, oF, oG, hd, oH, oI, oJ, cT, Y, oK, cU, cV, he, hf, cW, cX int32
	var be, cY, oL, oM, cZ, oN, oO, bf, oP, oQ, oR, oS, Z, c0, c1, aF int32
	var oT, oU, oV, hg, hh, oW, oX, oY, oZ, o0, bg, o1, o2, o3, o4, o5 int32
	var o6, c2, aa, o7, c3, c4, hi, hj, aG, hk, o8, hl, hm, aH, o9, pa int32
	var pb, pc, pd, pe, bh, pf, pg, ph, pi, pj, bi, pk, pl, pm, pn, po int32
	var pp, pq, pr, ps, pt, pu, pv, pw, px, O, py, aI, pz, hn, ho, c5 int32
	var hp, c6, hq, pA, c7, pB, pC, pD, pE, pF, pG, pH int32
	var hr, pI int64
	var hs, ht float64
	P = 0
	hu = m.G0
	c = hu - 2288
	m.G0 = c
	c8 = l0 + 2064
	c9 = l0 + 6200
	ab = l0 + 4112
	ac = l0 + 3088
	ad = l0 + 12
	da = -1
	db = P
	dc = P
	dd = P
	de = P
	df = P
	dg = P
	dh = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if da != 1 {
		goto O
	}
	f = dc
	g = dd
	j = de
	h = df
	i = dg
	k = dh
	dm = db
P:
	if dm != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hF = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13401(m, hF, l1, 2428, 2429)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bm != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	do = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if do != 0 {
		goto T
	}
U:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp != 0 {
		goto V
	}
W:
	du = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch du {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto X
	default:
		dv = 0
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aL != 0 {
		goto Z
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	af = *(*int32)(unsafe.Add(a, uint32(c)+184))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	hs = float64(0.0254)
	ht = float64(0.5)
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	h0 = 1
	bp = 0
	if base.B2i32(hX == bp)|base.B2i32(af == bp) == bp {
		goto aa
	}
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if h2 == 0 {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	dA = base.B2i32(id != 0)
	dB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if ie != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dE = 0
	m.StepsLeft = b - 1
	Fn13383(m, dC, dB, g, f, 8, 2, dA, dE, dE)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ag = j
u:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if ii != 0 {
		goto ae
	}
af:
	bx = 0
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bx < dH {
		goto ag
	}
	by = bx
ah:
	aq = bx
	bz = by
	bA = c9
	bB = h
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz != 0 {
		goto aj
	}
	if aq != 0 {
		goto ak
	}
al:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iB != 0 {
		goto am
	}
	dV = 0
	if dV < ag {
		goto an
	}
	dW = dV
ao:
	at = c + 192
	bL = dW
	au = c8
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 0 {
		goto v
	}
	iF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(at+2))) = uint8(iF)
	iG = *(*int32)(unsafe.Add(a, uint32(au-2048)))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(iG)
	dX = 1
	iH = *(*int32)(unsafe.Add(a, uint32(au-1024)))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(iH)
	at = at + 3
	bL = bL - dX
	au = au + 4
	goto ap
aq:
	m.G0 = c + 2288
	m.StepsLeft = b
	return aI
a:
	pz = int32(m.ExcTag)
	pI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if pz == 0 {
		goto ar
	}
	m.ExcPending = 1
as:
	m.StepsLeft = b
	return 0
e:
	goto aq
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = hv
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bj
	bk = 1
	if base.B2i32(R == bj)|base.B2i32(Q == bj) != 0 {
		aI = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	t = Fn13294(m, c+12)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if t != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = t
	if t == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	di = Fn13295(m, t)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = di
	if di == 0 {
		goto aw
	}
	dj = c + 12
	dk = c + 8
	dl = 0
	if 0|base.B2i32(dk == dl) == dl {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int64)(unsafe.Add(a, uint32(t)+292)) = -4294959104
	*(*int64)(unsafe.Add(a, uint32(t)+308)) = 4294967304
	hr = 64424509448
	*(*int64)(unsafe.Add(a, uint32(t)+300)) = hr
	*(*int64)(unsafe.Add(a, uint32(t)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(t)+316)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+320)) = hr
	hx = *(*int32)(unsafe.Add(a, uint32(t)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+220)) = hx | 2097152
	bl = 0
	m.StepsLeft = b - 1
	Fn13401(m, t, bl, bl, bl)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn3861(m, 9068457, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	aI = bk
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn3861(m, 9068407, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn13405(m, c+188, 0)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aI = bk
	goto e
ay:
	f = Q
	g = R
	j = ae
	h = ac
	i = ad
	k = ab
	dm = 0
	goto P
ax:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto ay
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9076659, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13405(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aI = 1
	goto e
R:
	dn = 2147483647
	*(*int32)(unsafe.Add(a, uint32(bm)+784)) = dn
	*(*int32)(unsafe.Add(a, uint32(bm)+780)) = dn
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(do)+296)) = hH
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ao = dp << 3 & 248
	p = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if p != 0 {
		goto az
	}
aA:
	goto W
az:
	dq = 8
	switch ao & 255 {
	case 0:
		S = dq
		goto c
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5, 6, 7:
		goto aF
	default:
	}
	S = ao
c:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(S)
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+396))
	if hJ == 0 {
		aK = ao
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if hK == 1 {
		goto aG
	}
	bn = ao
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if hL == 1 {
		goto aI
	}
	ap = bn
aJ:
	if ap&224 == 0 {
		F = ap
		goto w
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)+392))
	if hM != 0 {
		F = ap
		goto w
	}
	m.StepsLeft = b - 1
	Fn13321(m, p, 8436525)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	F = ap & -225
w:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+360))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+441)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+444)))
	bo = hO * hP
	if 8 <= uint32(bo) {
		goto aK
	}
	ds = int32(uint32(dr*bo+7) >> 3)
aL:
	dt = ds + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+400))
	if hQ == 0 {
		goto aM
	}
aN:
	aJ = 1
	if uint32(int32(uint32(F)>>4)&aJ+int32(uint32(F)>>5)&aJ+int32(uint32(F)>>6)&aJ+int32(uint32(F)>>7)&aJ) < 2 {
		aK = F
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)+404))
	if hT != 0 {
		aK = F
		goto o
	}
	m.StepsLeft = b - 1
	hU = Fn13330(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+404)) = hU
	aK = F
o:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(aK)
	goto aA
aE:
	S = 128
	goto c
aD:
	S = 64
	goto c
aC:
	S = 32
	goto c
aB:
	S = 16
	goto c
aF:
	m.StepsLeft = b - 1
	Fn13322(m, p, 8996625)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	S = dq
	goto c
aG:
	bn = ao & -225
	goto aH
aI:
	ap = bn & -209
	goto aJ
aK:
	ds = dr * int32(uint32(bo)>>3)
	goto aL
aM:
	m.StepsLeft = b - 1
	hR = Fn13330(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+400)) = hR
	goto aN
X:
	dv = du
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aL)+312)) = dv
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+220))
	*(*int32)(unsafe.Add(a, uint32(aL)+220)) = hW | 1
	goto t
aa:
	*(*uint8)(unsafe.Add(a, uint32(af)+160)) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hZ), hs), ht))
	*(*int32)(unsafe.Add(a, uint32(af)+152)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hY), hs), ht))
	h1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h1 | 128
	goto ab
b:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13405(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	aI = O
	goto e
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h3 < aM {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = -1
x:
	aN = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 1024 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c+1232+aN))) = -1
	aN = aN + 4
	goto aQ
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h4 < 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	h6 = *(*int32)(unsafe.Add(a, uint32(h+h5<<2)))
	if h6 == 0 {
		goto x
	}
	goto aP
aR:
	bq = 0
	if bq < aM {
		goto aS
	}
	dw = bq
aT:
	C = bq
	br = dw
	bs = c + 1232
	bt = h
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto aV
	}
	if C == 0 {
		goto aW
	}
	if C < aM {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if C < 3 {
		bu = 1
		goto y
	}
	if uint32(C) < 5 {
		bu = 2
		goto y
	}
	if uint32(C) < 17 {
		goto aZ
	}
	dz = 8
a0:
	bu = dz
y:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	bv = 0
	m.StepsLeft = b - 1
	Fn13383(m, h9, ia, g, f, bu, 3, base.B2i32(ib != bv), bv, bv)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ag = C
	goto u
aS:
	dw = aM
	goto aT
aV:
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if h7 == 0 {
		goto a1
	}
	dx = C
a2:
	dy = 4
	C = dx
	br = br - 1
	bs = bs + dy
	bt = bt + dy
	goto aU
a1:
	*(*int32)(unsafe.Add(a, uint32(bs))) = C
	dx = C + 1
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9080342, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	O = 1
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto aY
aZ:
	dz = 4
	goto a0
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dD = 0
	m.StepsLeft = b - 1
	Fn13383(m, dC, dB, g, f, 8, 6, dA, dD, dD)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ag = j
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	d = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bM = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(d == bM)|base.B2i32(e == bM) == bM {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aE == 0 {
		goto z
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+440)))
	if 7 < uint32(oD) {
		goto z
	}
	oE = 8
	*(*uint8)(unsafe.Add(a, uint32(aE)+441)) = uint8(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	*(*int32)(unsafe.Add(a, uint32(aE)+224)) = oF | 4
z:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if oG != 0 {
		goto a5
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o4 != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pq = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn13404(m, pq, pr)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pt = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13403(m, pt, pu)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
A:
	O = 0
	goto b
ae:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if ij != 0 {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ik < 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dF = 255
	il = bw & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+972)) = uint16(il)
	im = int32(uint32(bw&65280) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(c)+970)) = uint16(im)
	in = int32(uint32(bw)>>16) & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+968)) = uint16(in)
	io = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dG = 0
	m.StepsLeft = b - 1
	Fn13387(m, io, ip, dG, dG, c+966)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if ir != 0 {
		goto f
	}
	goto af
ag:
	by = dH
	goto ah
aj:
	is = *(*int32)(unsafe.Add(a, uint32(bB)))
	if is == 0 {
		goto a7
	}
	dI = aq
a8:
	dJ = 4
	aq = dI
	bz = bz - 1
	bA = bA + dJ
	bB = bB + dJ
	goto ai
a7:
	it = *(*int32)(unsafe.Add(a, uint32(bA)))
	dI = aq + base.B2i32(it != 0)
	goto a8
ak:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iu == 0 {
		goto a9
	}
ba:
	bC = h
	bD = c9
	bE = c + 1232
	bF = by
	ah = 0
	ar = ag - 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ix = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13387(m, ix, iy, c+976, aq, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if iA != 0 {
		goto f
	}
	goto al
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto ba
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iv == 0 {
		goto bd
	}
	dO = ah
	dP = ar
be:
	bH = 4
	bC = bC + bH
	bD = bD + bH
	bE = bE + bH
	bF = bF - 1
	ah = dO
	ar = dP
	goto bb
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bG != 0 {
		goto bf
	}
	dL = ar
	dM = ah
	dN = ar - 1
bg:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dL
	dO = dM
	dP = dN
	goto be
bf:
	dK = 1
	iw = bG<<(uint(dK)%32) + int32(uint32(bG)>>6) ^ -1
	*(*uint8)(unsafe.Add(a, uint32(c+976+ah))) = uint8(iw)
	dL = ah
	dM = ah + dK
	dN = ar
	goto bg
v:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	iI = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13385(m, iI, iJ, c+192, ag)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto f
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	dR = 0
	if dR < dQ {
		goto bh
	}
	dS = dR
bi:
	as = c8
	bI = c + 1232
	bJ = dS
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 0 {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 0 <= dT {
		goto bk
	}
bl:
	dU = 4
	as = as + dU
	bI = bI + dU
	bJ = bJ - 1
	goto bj
bh:
	dS = dQ
	goto bi
bk:
	bK = c + 192 + dT*3
	iC = *(*int32)(unsafe.Add(a, uint32(as-2048)))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(iC)
	iD = *(*int32)(unsafe.Add(a, uint32(as-1024)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(iD)
	iE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2)) = uint8(iE)
	goto bl
an:
	dW = ag
	goto ao
bm:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8516284)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dY = 0
	if base.B2i32(d == dY)|base.B2i32(e == dY) != 0 {
		goto p
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iL&4 != 0 {
		goto p
	}
	iM = m.G0
	aO = iM - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 18
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 727905341920923785
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	d0 = 8
	m.StepsLeft = b - 1
	Fn13398(m, d, dZ+(aO+d0), d0-dZ)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	if uint32(iO) <= 2 {
		goto bn
	}
bo:
	d1 = 16
	m.G0 = aO + d1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iQ&d1 == 0 {
		goto B
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if iR == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn13315(m, d, 8626416)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 0
B:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	iU = m.G0
	r = iU - 16
	m.G0 = r
	switch T {
	case 0:
		goto bp
	default:
	case 2:
		goto bq
	case 3:
		goto br
	case 4:
		goto bs
	case 6:
		goto bt
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8800335)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e0&8 != 0 {
		goto bu
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lo == 3 {
		goto bm
	}
	cc = e0
bv:
	if cc&16 != 0 {
		goto bw
	}
	ci = cc
bx:
	if ci&32 != 0 {
		goto by
	}
	ck = ci
bz:
	if ck&65536 != 0 {
		goto bA
	}
	cl = ck
bB:
	if cl&64 != 0 {
		goto bC
	}
	co = cl
bD:
	if co&256 != 0 {
		goto bE
	}
	cp = co
bF:
	if cp&1024 != 0 {
		goto bG
	}
	cB = cp
bH:
	if cB&16384 != 0 {
		goto bI
	}
	cE = cB
bJ:
	if cE&128 != 0 {
		goto bK
	}
	cF = cE
bL:
	if cF&512 != 0 {
		goto bM
	}
	gD = cF
bN:
	if gD&8192 == 0 {
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if nG <= 0 {
		goto q
	}
	gE = 0
	gF = gE
	cG = gE
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int32)(unsafe.Add(a, uint32(e)+212))
	N = nH + cG
	nI = m.G0
	n = nI - 112
	m.G0 = n
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	nK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = n + 16
	m.StepsLeft = b - 1
	cI = Fn13389(m, d, nL, cH)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if cI != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8755987)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = iP | 4096
	goto bo
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+443)) = uint8(ax)
	if iT != 0 {
		goto bQ
	}
bR:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if i2&4 == 0 {
		goto C
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if i3&16 != 0 {
		goto C
	}
	if aw == 0 {
		aP = aw
		goto D
	}
	if base.B2i32(T&-5 != 2)|base.B2i32(aw != 64) != 0 {
		goto E
	}
	aP = aw
D:
	if 2 <= uint32(d2) {
		goto bS
	}
	bN = d2
bT:
	*(*uint8)(unsafe.Add(a, uint32(d)+439)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+440)) = uint8(w)
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+776)) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(d)+748)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+436)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = H
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+443)))
	d8 = d7 * w
	*(*uint8)(unsafe.Add(a, uint32(d)+442)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(d)+444)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(d)+441)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = H
	bO = d8 & 255
	if 8 <= uint32(bO) {
		goto bU
	}
	d9 = int32(uint32(bO*H+7) >> 3)
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = d9
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(aP)
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(H)
	ea = 8
	i8 = int32(uint32(H) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(i8)
	eb = 16
	i9 = int32(uint32(H) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(i9)
	ec = 24
	ja = int32(uint32(H) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(ja)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(av)
	jb = int32(uint32(av) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(jb)
	jc = int32(uint32(av) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jc)
	jd = int32(uint32(av) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(jd)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1229472850, r+3, 13)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+438)))
	if jf == 0 {
		goto bW
	}
bX:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = eg
	m.G0 = r + 16
	m.StepsLeft = b - 1
	Fn13402(m, d, e, eg)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh&2 != 0 {
		goto bY
	}
	bU = eh
bZ:
	if bU&262144 != 0 {
		goto b0
	}
	bW = bU
b1:
	if bW&524288 != 0 {
		goto b2
	}
	bY = bW
b3:
	if bY&131072 != 0 {
		goto b4
	}
	b0 = bY
b5:
	if b0&4096 != 0 {
		goto b6
	}
	b9 = b0
b7:
	if b9&2048 != 0 {
		goto b8
	}
	ca = b9
b9:
	if ca&1 != 0 {
		goto ca
	}
	eZ = ca
cb:
	if eZ&4 != 0 {
		goto cc
	}
cd:
	kY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = kY | 1024
	goto p
bt:
	switch w - 8 {
	case 0, 8:
		ax = 4
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8732150)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	switch w - 8 {
	case 0, 8:
		ax = 2
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8732074)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	d5 = 1
	if w&15 != 0 {
		goto ce
	}
	d6 = 0
cf:
	if d6 != 0 {
		ax = d5
		goto g
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8732037)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	switch w - 8 {
	case 0, 8:
		ax = 3
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8732118)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	d3 = 1
	if w&31 != 0 {
		goto cg
	}
	d4 = 0
ch:
	if d4 != 0 {
		ax = d3
		goto g
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8731966)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	d4 = base.B2i32(base.I32_popcnt(w) == d3)
	goto ch
ce:
	d6 = base.B2i32(base.I32_popcnt(w) == d5)
	goto cf
bQ:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800435)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto bR
F:
	aP = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800370)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto F
C:
	if aw == 0 {
		goto F
	}
	goto E
bS:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800470)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bN = 1
	goto bT
bU:
	d9 = int32(uint32(bO)>>3) * H
	goto bV
bW:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if jg != 3 {
		goto ci
	}
	ef = 8
cj:
	*(*uint8)(unsafe.Add(a, uint32(d)+438)) = uint8(ef)
	goto bX
ci:
	ed = 8
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(jh) < uint32(ed) {
		goto ck
	}
	ee = -8
cl:
	ef = ee
	goto cj
ck:
	ee = ed
	goto cl
bY:
	ay = e + 108
	jj = m.G0
	I = jj - 16
	m.G0 = I
	if T&2 != 0 {
		goto cm
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	if bS != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800238)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
r:
	m.G0 = I + 16
	jr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = jr
	goto bZ
G:
	if T&4 != 0 {
		goto cp
	}
	ei = aR
cq:
	m.StepsLeft = b - 1
	Fn13407(m, d, 1933723988, I+12, ei)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto r
cm:
	if T != 3 {
		goto cr
	}
	aQ = 8
cs:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(bP == 0)|base.B2i32(uint32(aQ) < uint32(bP)) != 0 {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if base.B2i32(bQ == 0)|base.B2i32(uint32(aQ) < uint32(bQ)) != 0 {
		goto s
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if bR == 0 {
		goto s
	}
	if uint32(bR) <= uint32(aQ) {
		goto ct
	}
s:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800238)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto r
cr:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	aQ = jk
	goto cs
ct:
	*(*uint8)(unsafe.Add(a, uint32(I)+14)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(I)+13)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bP)
	aR = 3
	goto G
cu:
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bS)
	aR = 1
	goto G
cn:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bS) <= uint32(jm) {
		goto cu
	}
	goto co
cp:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if bT != 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8800238)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto r
cx:
	*(*uint8)(unsafe.Add(a, uint32(I+12+aR))) = uint8(bT)
	ei = aR + 1
	goto cq
cv:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bT) <= uint32(jo) {
		goto cx
	}
	goto cw
b0:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	js = m.G0
	bV = 16
	x = js - bV
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(aT)
	aU = 8
	jt = int32(uint32(aT) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(jt)
	ju = int32(uint32(aT) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(ju)
	ej = 24
	jv = int32(uint32(aT) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(jv)
	*(*uint8)(unsafe.Add(a, uint32(x)+11)) = uint8(aS)
	jw = int32(uint32(aS) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(jw)
	jx = int32(uint32(aS) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+9)) = uint8(jx)
	jy = int32(uint32(aS) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(jy)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1665944649, x+aU, aU)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.G0 = x + 16
	jA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = jA
	goto b1
b2:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+72)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(e)+74)))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+76)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	jB = m.G0
	l = jB - 32
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+23)) = uint8(aW)
	D = 8
	jC = int32(uint32(aW) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+22)) = uint8(jC)
	es = 16
	jD = int32(uint32(aW) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(jD)
	bX = 24
	jE = int32(uint32(aW) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(jE)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aV)
	jF = int32(uint32(aV) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(jF)
	jG = int32(uint32(aV) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(jG)
	jH = int32(uint32(aV) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(jH)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(er)
	jI = int32(uint32(er) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(l)+13)) = uint8(eq)
	jJ = int32(uint32(eq) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(jJ)
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(ep)
	jK = int32(uint32(ep) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(eo)
	jL = int32(uint32(eo) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(en)
	jM = int32(uint32(en) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(em)
	jN = int32(uint32(em) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(el)
	jO = int32(uint32(el) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ek)
	jP = int32(uint32(ek) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jP)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1833190230, l, bX)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.G0 = l + 32
	jR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = jR
	goto b3
b4:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	jW = m.G0
	y = jW - 16
	m.G0 = y
	if d != 0 {
		goto cy
	}
cz:
	m.G0 = y + 16
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = j7
	goto b5
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 5783547036091547648
	et = 8
	eu = y + et
	m.StepsLeft = b - 1
	Fn13398(m, d, eu, et)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1665745744
	bZ = 0
	m.StepsLeft = b - 1
	jY = Fn13883(m, bZ, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = jY
	ev = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ew = 768
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if jZ&32 != 0 {
		goto cA
	}
	ex = base.B2i32(ev&2048 == 0)
cB:
	if ex == 0 {
		goto cC
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j1 = Fn13883(m, j0, y+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+7)) = uint8(jV)
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(y)+5)) = uint8(jT)
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(jS)
	ey = 4
	ez = y + ey
	m.StepsLeft = b - 1
	Fn13398(m, d, ez, ey)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eB = 768
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if j3&32 != 0 {
		goto cD
	}
	eC = base.B2i32(eA&2048 == 0)
cE:
	if eC == 0 {
		goto cF
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j5 = Fn13883(m, j4, ez, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j5
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eD = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eE = 16711935
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = base.I32_rotr(eD&eE, int32(8)) | base.I32_rotr(eD, int32(24))&eE
	m.StepsLeft = b - 1
	Fn13398(m, d, eu, 4)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto cz
cA:
	ex = base.B2i32(ev&ew != ew)
	goto cB
cD:
	eC = base.B2i32(eA&eB != eB)
	goto cE
b6:
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	j9 = m.G0
	o = j9 - 1136
	m.G0 = o
	if aX != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8639397)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = kG
	goto b7
cI:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8831759)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	Fn13313(m, d, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8756009)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	Fn13313(m, d, 9019705)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8880861)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8435198)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	if uint32(aY) <= 131 {
		goto cN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	eG = 16711935
	if base.I32_rotr(eF&eG, int32(8))|base.I32_rotr(eF, int32(24))&eG != aY {
		goto cM
	}
	if aY&3 != 0 {
		goto cO
	}
cP:
	b1 = o + 1040
	m.StepsLeft = b - 1
	b2 = Fn13389(m, d, j8, b1)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if b2 == 0 {
		goto cK
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b2+1041))) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	ai = b2 + 2
	m.StepsLeft = b - 1
	kc = Fn13411(m, d, 1766015824, o+4, ai)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto cJ
	}
	if d == 0 {
		goto j
	}
	ke = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = 1346585449
	aZ = ai + ke
	*(*uint8)(unsafe.Add(a, uint32(o)+1131)) = uint8(aZ)
	eI = 8
	kf = int32(uint32(aZ) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+1130)) = uint8(kf)
	kg = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o)+1129)) = uint8(kg)
	kh = int32(uint32(aZ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+1128)) = uint8(kh)
	m.StepsLeft = b - 1
	Fn13398(m, d, o+1128, eI)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1766015824
	b3 = 0
	m.StepsLeft = b - 1
	kj = Fn13883(m, b3, b3, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kj
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eK = 768
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kk&32 != 0 {
		goto cQ
	}
	eL = base.B2i32(eJ&2048 == 0)
cR:
	if eL == 0 {
		goto cS
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	km = Fn13883(m, kl, o+1132, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = km
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if ai == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn13398(m, d, b1, ai)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if ai == 0 {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eN = 768
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ko&32 != 0 {
		goto cT
	}
	eO = base.B2i32(eM&2048 == 0)
cU:
	if eO == 0 {
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kq = Fn13883(m, kp, b1, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kq
j:
	kr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eP = d + 288
	a0 = kr
	b4 = o + 16
	b5 = 1024
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if uint32(b5) < uint32(a0) {
		goto cW
	}
	aj = a0
cX:
	eQ = 0
	if base.B2i32(d == 0)|base.B2i32(aj == eQ) == eQ {
		goto cY
	}
cZ:
	b7 = a0 - aj
	b8 = 0
	if base.B2i32(b7 == b8)|base.B2i32(b6 == b8) == b8 {
		goto c0
	}
	if b7 != 0 {
		goto cI
	}
	if d != 0 {
		goto c1
	}
c2:
	m.G0 = o + 1136
	goto cH
cO:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if 4 <= uint32(ka) {
		goto cL
	}
	goto cP
cQ:
	eL = base.B2i32(eJ&eK != eK)
	goto cR
cT:
	eO = base.B2i32(eM&eN != eN)
	goto cU
cW:
	aj = b5
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn13398(m, d, b4, aj)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if aj == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eS = 768
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kt&32 != 0 {
		goto c3
	}
	eT = base.B2i32(eR&2048 == 0)
c4:
	if eT == 0 {
		goto H
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kv = Fn13883(m, ku, b4, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kv
H:
	goto cZ
c3:
	eT = base.B2i32(eR&eS != eS)
	goto c4
c0:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+292))
	eP = b6
	a0 = b7
	b4 = b6 + 4
	b5 = kw
	goto cV
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eV = 16711935
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = base.I32_rotr(eU&eV, int32(8)) | base.I32_rotr(eU, int32(24))&eV
	m.StepsLeft = b - 1
	Fn13398(m, d, o+1128, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto c2
b8:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	kH = m.G0
	a1 = kH - 16
	m.G0 = a1
	if 4 <= eW {
		goto c5
	}
c6:
	*(*uint8)(unsafe.Add(a, uint32(a1)+15)) = uint8(eW)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1934772034, a1+15, 1)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.G0 = a1 + 16
	kK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ca = kK
	goto b9
c5:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8799715)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto c6
ca:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+268))
	kL = m.G0
	a2 = kL - 16
	m.G0 = a2
	eY = 16711935
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = base.I32_rotr(eX, int32(24))&eY | base.I32_rotr(eX&eY, int32(8))
	m.StepsLeft = b - 1
	Fn13407(m, d, 1732332865, a2+12, 4)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.G0 = a2 + 16
	kN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eZ = kN
	goto cb
cc:
	kO = m.G0
	z = kO - 32
	m.G0 = z
	J = e + 236
	kP = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	Fn13406(m, z, kP)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	m.StepsLeft = b - 1
	Fn13406(m, z|4, kQ)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn13406(m, z|8, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn13406(m, z|12, kS)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Fn13406(m, z+16, kT)
	a = m.M
	b = m.StepsLeft
	kU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	Fn13406(m, z+20, kU)
	a = m.M
	b = m.StepsLeft
	kV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn13406(m, z+24, kV)
	a = m.M
	b = m.StepsLeft
	kW = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	Fn13406(m, z+28, kW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13407(m, d, 1665684045, z, 32)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	m.G0 = z + 32
	goto cd
bu:
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	k0 = m.G0
	s = k0 - 16
	m.G0 = s
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if e1 == 3 {
		goto c7
	}
	if uint32(K) <= 256 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8685575)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
I:
	m.G0 = s + 16
	ln = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = ln
	goto bv
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+424)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1163152464
	a3 = K * 3
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(a3)
	e2 = 8
	k7 = int32(uint32(a3) >> (uint(e2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(k7)
	k8 = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(k8)
	k9 = int32(uint32(a3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(k9)
	m.StepsLeft = b - 1
	Fn13398(m, d, s+4, e2)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1347179589
	cb = 0
	m.StepsLeft = b - 1
	lb = Fn13883(m, cb, cb, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lb
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	e4 = 768
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if lc&32 != 0 {
		goto da
	}
	e5 = base.B2i32(e3&2048 == 0)
db:
	if e5 == 0 {
		goto dc
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	le = Fn13883(m, ld, s+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = le
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if K != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fe = 16711935
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_rotr(fd&fe, int32(8)) | base.I32_rotr(fd, int32(24))&fe
	m.StepsLeft = b - 1
	Fn13398(m, d, s+12, 4)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = lm | 2
	goto I
c7:
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k1&1|K != 0 {
		goto df
	}
dg:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8685575)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(K) <= uint32(int32(1)<<(uint(k2)%32)) {
		goto J
	}
	goto dg
dh:
	if e1&2 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn13315(m, d, 8900939)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto I
c8:
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k4&1|K != 0 {
		goto dh
	}
	goto c9
da:
	e5 = base.B2i32(e3&e4 != e4)
	goto db
dd:
	a4 = kZ
	e6 = K
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(lf)
	e7 = 1
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(a4+e7))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(lg)
	e8 = s + e7
	m.StepsLeft = b - 1
	Fn13398(m, d, e8, 3)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fa = 768
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if li&32 != 0 {
		goto dj
	}
	fb = base.B2i32(e9&2048 == 0)
dk:
	if fb == 0 {
		goto dl
	}
	lj = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	lk = Fn13883(m, lj, e8, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lk
dl:
	fc = e6 - 1
	if fc != 0 {
		a4 = a4 + 3
		e6 = fc
		goto di
	}
	goto de
dj:
	fb = base.B2i32(e9&fa != fa)
	goto dk
bw:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+226)))
	if lp&8 == 0 {
		goto k
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lq != 3 {
		goto k
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if a5 == 0 {
		goto k
	}
	ff = 256
	if uint32(ff) <= uint32(a5) {
		goto dm
	}
	cd = a5
dn:
	fg = cd & 3
	fh = 0
	if 4 <= uint32(a5) {
		goto do
	}
	fm = fh
dp:
	fn = fg
	cf = fm
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fo = lD + cf
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	lF = lE ^ -1
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(lF)
	fp = 1
	fq = fn - fp
	if fq != 0 {
		fn = fq
		cf = cf + fp
		goto dq
	}
k:
	lG = *(*int32)(unsafe.Add(a, uint32(e)+116))
	a7 = e + 120
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lI = m.G0
	L = lI - 16
	m.G0 = L
	switch lH {
	case 0:
		goto dr
	default:
	case 2:
		goto ds
	case 3:
		goto dt
	}
	m.StepsLeft = b - 1
	Fn13321(m, d, 8634086)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
d:
	m.G0 = L + 16
	lX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = lX
	goto bx
dm:
	cd = ff
	goto dn
do:
	ak = fh
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fi = lr + ak
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	a6 = -1
	lt = ls ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(lt)
	lu = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fj = lu + ak + 1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	lw = lv ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fk = lx + ak + 2
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	lz = ly ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fl = lA + ak + 3
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	lC = lB ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(lC)
	ce = ak + 4
	if cd&508 != ce {
		ak = ce
		goto du
	}
	if fg == 0 {
		goto k
	}
	fm = ce
	goto dp
ds:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	U = 8
	ft = int32(uint32(fs) >> (uint(U) % 32))
	lQ = fs<<(uint(U)%32) | ft
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lQ)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	fv = int32(uint32(fu) >> (uint(U) % 32))
	lR = fu<<(uint(U)%32) | fv
	*(*uint16)(unsafe.Add(a, uint32(L)+12)) = uint16(lR)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	fx = int32(uint32(fw) >> (uint(U) % 32))
	lS = fw<<(uint(U)%32) | fx
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(lS)
	fy = 0
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(ft|fv|fx == fy)|base.B2i32(lT != U) == fy {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn13407(m, d, 1951551059, L+10, 6)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto d
dr:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+8)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(lM)%32) <= ch {
		goto dw
	}
	fr = 8
	lO = ch<<(uint(fr)%32) | int32(uint32(ch)>>(uint(fr)%32))
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lO)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1951551059, L+10, 2)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto d
dt:
	if cg != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	Fn13321(m, d, 8799810)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto d
dz:
	m.StepsLeft = b - 1
	Fn13407(m, d, 1951551059, lG, cg)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto d
dx:
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if uint32(cg) <= uint32(lJ) {
		goto dz
	}
	goto dy
dw:
	m.StepsLeft = b - 1
	Fn13321(m, d, 8646322)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto d
dv:
	m.StepsLeft = b - 1
	Fn13321(m, d, 8954896)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto d
by:
	al = e + 130
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lY = m.G0
	E = lY - 16
	m.G0 = E
	if fz == 3 {
		goto dA
	}
	if fz&2 != 0 {
		goto dB
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al)+8)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(mb)%32) <= cj {
		goto dC
	}
	fJ = 8
	md = cj<<(uint(fJ)%32) | int32(uint32(cj)>>(uint(fJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(md)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1649100612, E+10, 2)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
h:
	m.G0 = E + 16
	mg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = mg
	goto bz
K:
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(fK)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1649100612, E+10, 1)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto h
dA:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if fA != 0 {
		goto dD
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if lZ&1 != 0 {
		l3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		fK = l3
		goto K
	}
dD:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(fB) < uint32(fA) {
		fK = fB
		goto K
	}
	m.StepsLeft = b - 1
	Fn13315(m, d, 8413314)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto h
dB:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	V = 8
	fD = int32(uint32(fC) >> (uint(V) % 32))
	l5 = fC<<(uint(V)%32) | fD
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(l5)
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	fF = int32(uint32(fE) >> (uint(V) % 32))
	l6 = fE<<(uint(V)%32) | fF
	*(*uint16)(unsafe.Add(a, uint32(E)+12)) = uint16(l6)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	fH = int32(uint32(fG) >> (uint(V) % 32))
	l7 = fG<<(uint(V)%32) | fH
	*(*uint16)(unsafe.Add(a, uint32(E)+14)) = uint16(l7)
	fI = 0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(fD|fF|fH == fI)|base.B2i32(l8 != V) == fI {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn13407(m, d, 1649100612, E+10, 6)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto h
dE:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8954960)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto h
dC:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8646386)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto h
bA:
	mh = *(*int32)(unsafe.Add(a, uint32(e)+168))
	mi = *(*int32)(unsafe.Add(a, uint32(e)+164))
	m.StepsLeft = b - 1
	Fn13412(m, d, mh, mi)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = mk | 16384
	ml = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = ml
	goto bB
bC:
	mm = *(*int32)(unsafe.Add(a, uint32(e)+172))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	mn = m.G0
	u = mn - 16
	m.G0 = u
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if mo < W {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1414744424
	mq = W << 1
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(mq)
	mr = int32(uint32(W) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(mr)
	ms = int32(uint32(W) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(ms)
	mt = int32(uint32(W) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(mt)
	m.StepsLeft = b - 1
	Fn13398(m, d, u+4, 8)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1749635924
	cm = 0
	m.StepsLeft = b - 1
	mv = Fn13883(m, cm, cm, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mv
	fL = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fM = 768
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mw&32 != 0 {
		goto dG
	}
	fN = base.B2i32(fL&2048 == 0)
dH:
	if fN == 0 {
		goto dI
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	my = Fn13883(m, mx, u+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = my
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if 0 < W {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fW = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fX = 16711935
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = base.I32_rotr(fW&fX, int32(8)) | base.I32_rotr(fW, int32(24))&fX
	m.StepsLeft = b - 1
	Fn13398(m, d, u+12, 4)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
dL:
	m.G0 = u + 16
	mF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = mF
	goto bD
dF:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8799974)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto dL
dG:
	fN = base.B2i32(fL&fM != fM)
	goto dH
dJ:
	cn = mm
	fO = W
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	fQ = 8
	mz = fP<<(uint(fQ)%32) | int32(uint32(fP)>>(uint(fQ)%32))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(mz)
	fR = u + 1
	m.StepsLeft = b - 1
	Fn13398(m, d, fR, 2)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fT = 768
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mB&32 != 0 {
		goto dN
	}
	fU = base.B2i32(fS&2048 == 0)
dO:
	if fU == 0 {
		goto dP
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	mD = Fn13883(m, mC, fR, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mD
dP:
	fV = fO - 1
	if fV != 0 {
		cn = cn + 2
		fO = fV
		goto dM
	}
	goto dK
dN:
	fU = base.B2i32(fS&fT != fT)
	goto dO
bE:
	mG = *(*int32)(unsafe.Add(a, uint32(e)+140))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+144))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	mI = m.G0
	az = mI - 16
	m.G0 = az
	if 2 <= uint32(fY) {
		goto dQ
	}
dR:
	fZ = az + 7
	m.StepsLeft = b - 1
	Fn13406(m, fZ, mG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13406(m, az+11, mH)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(fY)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1866876531, fZ, 9)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.G0 = az + 16
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = mL
	goto bF
dQ:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8639179)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto dR
bG:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+176))
	mN = *(*int32)(unsafe.Add(a, uint32(e)+180))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+197)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	mP = m.G0
	q = mP - 96
	m.G0 = q
	if uint32(f0) < 4 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn13313(m, d, 8639423)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = nn
	goto bH
dU:
	m.StepsLeft = b - 1
	Fn13313(m, d, 8756031)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	cr = Fn13389(m, d, mM, q)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if cr == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	mR = Fn26287(m, cq)
	a = m.M
	b = m.StepsLeft
	aA = mR + base.B2i32(X != 0)
	f2 = cr + aA + 11
	m.StepsLeft = b - 1
	cs = Fn13330(m, d, X<<2)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if 0 < X {
		goto dV
	}
	aB = f2
dW:
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(q)+86)) = 1279345520
	*(*uint8)(unsafe.Add(a, uint32(q)+85)) = uint8(aB)
	f9 = 8
	mV = int32(uint32(aB) >> (uint(f9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(mV)
	mW = int32(uint32(aB) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(mW)
	mX = int32(uint32(aB) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q)+82)) = uint8(mX)
	m.StepsLeft = b - 1
	Fn13398(m, d, q+82, f9)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1883455820
	cw = 0
	m.StepsLeft = b - 1
	mZ = Fn13883(m, cw, cw, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mZ
	ga = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gb = 768
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m0&32 != 0 {
		goto dX
	}
	gc = base.B2i32(ga&2048 == 0)
dY:
	if gc == 0 {
		goto dZ
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m2 = Fn13883(m, m1, q+86, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m2
dZ:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	a8 = cr + 1
	if a8 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn13398(m, d, q, a8)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ge = 768
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m4&32 != 0 {
		goto d0
	}
	gf = base.B2i32(gd&2048 == 0)
d1:
	if gf == 0 {
		goto l
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m6 = Fn13883(m, m5, q, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m6
l:
	cx = q + 82
	m.StepsLeft = b - 1
	Fn13406(m, cx, mN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13406(m, q+86, mO)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(q)+91)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q)+90)) = uint8(f0)
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn13398(m, d, cx, 10)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gh = 768
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m8&32 != 0 {
		goto d2
	}
	gi = base.B2i32(gg&2048 == 0)
d3:
	if gi == 0 {
		goto d4
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	na = Fn13883(m, m9, cx, 10)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = na
d4:
	if aA == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn13398(m, d, cq, aA)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if aA == 0 {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gk = 768
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nc&32 != 0 {
		goto d5
	}
	gl = base.B2i32(gj&2048 == 0)
d6:
	if gl == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ne = Fn13883(m, nd, cq, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ne
m:
	if 0 < X {
		goto d7
	}
d8:
	m.StepsLeft = b - 1
	Fn13328(m, d, cs)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if d != 0 {
		goto d9
	}
ea:
	m.G0 = q + 96
	goto dT
dV:
	ct = f1
	cu = X
	cv = cs
	f3 = f2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	mU = Fn26287(m, mT)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	f5 = mU + base.B2i32(cu != f4)
	*(*int32)(unsafe.Add(a, uint32(cv))) = f5
	f6 = 4
	f7 = f3 + f5
	f8 = cu - f4
	if f8 != 0 {
		ct = ct + f6
		cu = f8
		cv = cv + f6
		f3 = f7
		goto eb
	}
	aB = f7
	goto dW
dX:
	gc = base.B2i32(ga&gb != gb)
	goto dY
d0:
	gf = base.B2i32(gd&ge != ge)
	goto d1
d2:
	gi = base.B2i32(gg&gh != gh)
	goto d3
d5:
	gl = base.B2i32(gj&gk != gk)
	goto d6
d7:
	cy = cs
	gm = X
	cz = f1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if a9 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13398(m, d, cA, a9)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if a9 == 0 {
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gp = 768
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ng&32 != 0 {
		goto ed
	}
	gq = base.B2i32(gn&2048 == 0)
ee:
	if gq == 0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ni = Fn13883(m, nh, cA, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ni
i:
	gr = 4
	gs = gm - 1
	if gs != 0 {
		cy = cy + gr
		gm = gs
		cz = cz + gr
		goto ec
	}
	goto d8
ed:
	gq = base.B2i32(gn&gp != gp)
	goto ee
d9:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	gt = *(*int32)(unsafe.Add(a, uint32(d)+416))
	gu = 16711935
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = base.I32_rotr(gt&gu, int32(8)) | base.I32_rotr(gt, int32(24))&gu
	m.StepsLeft = b - 1
	Fn13398(m, d, q+92, 4)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto ea
bI:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(e)+220)))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+224))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+228))
	np = m.G0
	am = np + -64
	m.G0 = am
	m.StepsLeft = b - 1
	cC = Fn26287(m, gv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn26287(m, gw)
	a = m.M
	b = m.StepsLeft
	gx = cC + cD + 2
	if 65 <= uint32(gx) {
		goto ef
	}
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(no)
	gy = cC + 1
	if gy != 0 {
		goto eg
	}
eh:
	if cD != 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn13407(m, d, 1933787468, am, gx)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
ek:
	m.G0 = am - -64
	ns = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = ns
	goto bJ
ef:
	m.StepsLeft = b - 1
	Fn13315(m, d, 9011953)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto ek
eg:
	base.MemoryCopy(m, am|1, gv, gy)
	goto eh
ei:
	base.MemoryCopy(m, am+cC+2, gw, cD)
	goto ej
bK:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+152))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+156))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	nt = m.G0
	v = nt - 16
	m.G0 = v
	if 2 <= uint32(gz) {
		goto el
	}
em:
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(bb)
	gA = 8
	nv = int32(uint32(bb) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+13)) = uint8(nv)
	gB = 16
	nw = int32(uint32(bb) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(nw)
	gC = 24
	nx = int32(uint32(bb) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(nx)
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(ba)
	ny = int32(uint32(ba) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(ny)
	nz = int32(uint32(ba) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(nz)
	nA = int32(uint32(ba) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(nA)
	m.StepsLeft = b - 1
	Fn13407(m, d, 1883789683, v+7, 9)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	m.G0 = v + 16
	nC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = nC
	goto bL
el:
	m.StepsLeft = b - 1
	Fn13315(m, d, 8639141)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto em
q:
	om = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if 0 < om {
		goto en
	}
eo:
	m.StepsLeft = b - 1
	Fn13402(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto a4
bM:
	m.StepsLeft = b - 1
	Fn13416(m, d, e+100)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = nE | 512
	nF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gD = nF
	goto bN
ep:
	g7 = gF + 1
	ol = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if g7 < ol {
		gF = g7
		cG = cG + 16
		goto bO
	}
	goto q
bP:
	if nJ == 8 {
		goto eq
	}
	aC = 10
er:
	cJ = N + 4
	if d != 0 {
		goto es
	}
et:
	gQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < gQ {
		goto eu
	}
ev:
	if d != 0 {
		goto ew
	}
ex:
	m.G0 = n + 112
	goto ep
eq:
	aC = 6
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(n)+10)) = 1414287475
	bc = cI + nK*aC + 2
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(bc)
	gG = 8
	nN = int32(uint32(bc) >> (uint(gG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(nN)
	nO = int32(uint32(bc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(nO)
	nP = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(nP)
	m.StepsLeft = b - 1
	Fn13398(m, d, n+6, gG)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1934642260
	cK = 0
	m.StepsLeft = b - 1
	nR = Fn13883(m, cK, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nR
	gH = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gI = 768
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nS&32 != 0 {
		goto ey
	}
	gJ = base.B2i32(gH&2048 == 0)
ez:
	if gJ == 0 {
		goto eA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nU = Fn13883(m, nT, n+10, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nU
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	bd = cI + 1
	if bd != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn13398(m, d, cJ, 1)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gO = 768
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if n0&32 != 0 {
		goto eD
	}
	gP = base.B2i32(gN&2048 == 0)
eE:
	if gP == 0 {
		goto eF
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	n2 = Fn13883(m, n1, cJ, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = n2
eF:
	goto et
ey:
	gJ = base.B2i32(gH&gI != gI)
	goto ez
eB:
	m.StepsLeft = b - 1
	Fn13398(m, d, cH, bd)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if bd == 0 {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gL = 768
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nW&32 != 0 {
		goto eG
	}
	gM = base.B2i32(gK&2048 == 0)
eH:
	if gM == 0 {
		goto L
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nY = Fn13883(m, nX, cH, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nY
L:
	goto eC
eG:
	gM = base.B2i32(gK&gL != gL)
	goto eH
eD:
	gP = base.B2i32(gN&gO != gO)
	goto eE
eu:
	gR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gS = gR
	A = gR
	gT = gQ
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if n3 == 8 {
		goto eJ
	}
	B = 8
	n8 = cL<<(uint(B)%32) | int32(uint32(cL&65280)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(n8)
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	n9 = gV<<(uint(B)%32) | int32(uint32(gV)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(n9)
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	oa = gW<<(uint(B)%32) | int32(uint32(gW)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(oa)
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	ob = gX<<(uint(B)%32) | int32(uint32(gX)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(ob)
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(A+B))))
	oc = gY<<(uint(B)%32) | int32(uint32(gY)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(oc)
eK:
	if d != 0 {
		goto eL
	}
	cN = gS
	cO = gT
eM:
	g3 = 10
	g4 = A + g3
	if uint32(g4) < uint32(cN+cO*g3) {
		gS = cN
		A = g4
		gT = cO
		goto eI
	}
	goto ev
eJ:
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(cL)
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(n4)
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(n5)
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(n6)
	cM = 8
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(A+cM))))
	n7 = gU<<(uint(cM)%32) | int32(uint32(gU)>>(uint(cM)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(n7)
	goto eK
eL:
	gZ = n + 6
	m.StepsLeft = b - 1
	Fn13398(m, d, gZ, aC)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if aC == 0 {
		goto M
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g1 = 768
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if oe&32 != 0 {
		goto eN
	}
	g2 = base.B2i32(g0&2048 == 0)
eO:
	if g2 == 0 {
		goto M
	}
	of = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	og = Fn13883(m, of, gZ, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = og
M:
	oh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cN = oi
	cO = oh
	goto eM
eN:
	g2 = base.B2i32(g0&g1 != g1)
	goto eO
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	g6 = 16711935
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = base.I32_rotr(g5&g6, int32(8)) | base.I32_rotr(g5, int32(24))&g6
	m.StepsLeft = b - 1
	Fn13398(m, d, n+108, 4)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto ex
en:
	on = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g8 = 0
	an = g8
	cP = on
	g9 = g8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = an + cP
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < cQ {
		goto eQ
	}
	switch cQ + 1 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
		aD = cP
	}
n:
	hc = g9 + 1
	oA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if hc < oA {
		an = an + 28
		cP = aD
		g9 = hc
		goto eP
	}
	goto eo
eQ:
	oo = *(*int32)(unsafe.Add(a, uint32(G+4)))
	op = *(*int32)(unsafe.Add(a, uint32(G+20)))
	oq = *(*int32)(unsafe.Add(a, uint32(G+24)))
	or = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13415(m, d, cQ, oo, op, oq, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	cS = cR + an
	ot = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ot != -1 {
		*(*int32)(unsafe.Add(a, uint32(cS))) = -2
		aD = cR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = -3
	aD = cR
	goto n
eR:
	ox = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oy = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13413(m, d, ox, oy)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(hb+an))) = -3
	aD = hb
	goto n
eS:
	ou = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ov = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13414(m, d, ou, ov)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(ha+an))) = -2
	aD = ha
	goto n
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9069010, 0)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	O = c2
	goto b
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9069010, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	O = cT
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	oI = Fn3839(m, 4, f)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	cT = 1
	if oI != 0 {
		O = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Y = Fn3483(m, f, 4)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if Y == 0 {
		goto eU
	}
	cU = 0
	if cU < f {
		goto eV
	}
	cV = cU
eW:
	he = 0
	if he < g {
		goto eX
	}
	hf = he
eY:
	if hd != 0 {
		goto eZ
	}
	cW = 3
e0:
	cX = Y
	be = cU
	cY = oH
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != cV {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oW = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13404(m, oW, Y)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13403(m, oY, oZ)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	bg = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != cV {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn9527(m, Y)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto A
eV:
	cV = f
	goto eW
eX:
	hf = g
	goto eY
eZ:
	cW = 4
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	oL = Fn3839(m, g, cW)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9068608, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	bf = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf != be {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn9527(m, Y)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	O = cT
	goto b
e9:
	oS = *(*int32)(unsafe.Add(a, uint32(cY)))
	Z = cZ
	c0 = hf
	c1 = oS
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 != 0 {
		goto fb
	}
	hh = 4
	cX = cX + hh
	be = be + 1
	cY = cY + hh
	goto e1
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	cZ = Fn9587(m, cW*g)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ
	if cZ != 0 {
		goto e9
	}
	goto e6
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oP = *(*int32)(unsafe.Add(a, uint32(Y+bf<<2)))
	m.StepsLeft = b - 1
	Fn9527(m, oP)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	bf = bf + 1
	goto e7
fb:
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aF)
	oT = int32(uint32(aF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(oT)
	oU = int32(uint32(aF) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(oU)
	if hd != 0 {
		goto fc
	}
	hg = Z + 3
fd:
	Z = hg
	c0 = c0 - 1
	c1 = c1 + 4
	goto fa
fc:
	oV = int32(uint32(aF)>>23)&254 | int32(uint32(aF)>>30)&1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(Z)+3)) = uint8(oV)
	hg = Z + 4
	goto fd
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	o1 = *(*int32)(unsafe.Add(a, uint32(Y+bg<<2)))
	m.StepsLeft = b - 1
	Fn9527(m, o1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	bg = bg + 1
	goto e3
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	o5 = Fn3839(m, 4, f)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	c2 = 1
	if o5 != 0 {
		O = c2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	m.StepsLeft = b - 1
	aa = Fn9587(m, f<<2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if aa == 0 {
		goto eT
	}
	c3 = 0
	if c3 < f {
		goto fe
	}
	c4 = c3
ff:
	hi = 0
	if hi < g {
		goto fg
	}
	hj = hi
fh:
	aG = c3
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != c4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pi = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13404(m, pi, aa)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	bi = 0
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != c4 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn9527(m, aa)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pn = *(*int32)(unsafe.Add(a, uint32(c)+188))
	po = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13403(m, pn, po)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto A
fe:
	c4 = f
	goto ff
fg:
	hj = g
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	hk = Fn9587(m, g)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	hl = aG << 2
	hm = aa + hl
	*(*int32)(unsafe.Add(a, uint32(hm))) = hk
	if hk != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn3861(m, 9068608, 0)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	bh = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != bh {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn9527(m, aa)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	O = c2
	goto b
fp:
	aG = aG + 1
	goto fi
fm:
	aH = 0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == hj {
		goto fp
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(hm)))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa+hl)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb+aH))))
	pd = *(*int32)(unsafe.Add(a, uint32(c+1232+pc<<2)))
	*(*uint8)(unsafe.Add(a, uint32(o9+aH))) = uint8(pd)
	aH = aH + 1
	goto fq
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pf = *(*int32)(unsafe.Add(a, uint32(aa+bh<<2)))
	m.StepsLeft = b - 1
	Fn9527(m, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	bh = bh + 1
	goto fn
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pk = *(*int32)(unsafe.Add(a, uint32(aa+bi<<2)))
	m.StepsLeft = b - 1
	Fn9527(m, pk)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	bi = bi + 1
	goto fk
ar:
	hn = int32(pI)
	m.G0 = c
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = c + 8
	c6 = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if base.B2i32(hq == c6)|base.B2i32(hp == c6) == c6 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	if c7 != 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	Fn26063(m, c5, ho)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	pA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pA == hp {
		goto fu
	}
	c7 = 0
fv:
	goto fs
fu:
	c7 = hq
	goto fv
ft:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+2284))
	pC = *(*int32)(unsafe.Add(a, uint32(c)+2280))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+2276))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+2272))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+2268))
	pG = *(*int32)(unsafe.Add(a, uint32(c)+2264))
	da = c7
	db = ho
	dc = pC
	dd = pB
	de = pE
	df = pF
	dg = pD
	dh = pG
	goto N
}
func Fn9997(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kM, c, kN, kO, F, kP, p, bq, br, kQ, kR, kS, at, kT, kU int32
	var kV, kW, kX, au, kY, bs, kZ, k0, bt, k1, bu, eG, k2, eH, k3, W int32
	var eI, eJ, k4, k5, k6, k7, eK, eL, k8, k9, la, bv, lb, lc, ld, le int32
	var lf, lg, lh, li, f, lj, bw, bx, lk, eM, by, bz, bA, eN, eO, eP int32
	var bB, eQ, bC, eR, eS, bD, ll, eT, lm, ln, bE, eU, lo, lp, bF, bG int32
	var lq, eV, bH, eW, av, aw, lr, eX, ls, lt, eY, bI, eZ, bJ, e0, lu int32
	var ax, lv, ay, lw, e1, lx, ly, lz, lA, lB, lC, e2, lD, lE, lF, bK int32
	var lG, lH, lI, lJ, e3, e4, lK, e5, bL, lL, lM, lN, lO, e6, lP, e7 int32
	var lQ, e8, lR, j, lS, lT, lU, lV, e9, fa, lW, lX, lY, lZ, fb, l1 int32
	var l2, l3, az, l4, bM, l5, l6, bN, l7, bO, fc, l8, fd, l9, X, fe int32
	var ff, ma, mb, fg, mc, md, fh, me, mf, mg, fi, mh, mi, mj, fj, mk int32
	var ml, mm, bP, mn, mo, mp, mq, fk, Y, k, fl, mr, ms, fm, mt, fn int32
	var mu, mv, mw, mx, my, fo, mz, fp, mA, fq, mB, mC, fr, mD, fs, ft int32
	var bQ, bR, bS, bT, mE, mF, fu, fv, bU, mG, mH, mI, mJ, mK, fw, mL int32
	var mM, fx, mN, mO, bV, mP, aA, aB, fy, fz, fA, mQ, mR, fB, mS, mT int32
	var aC, mU, fC, mV, mW, mX, bW, mY, fD, mZ, fE, m0, bX, bY, m1, m2 int32
	var fF, m3, m4, aD, fG, m5, m6, bZ, fH, fI, b0, fJ, m7, fK, b1, fL int32
	var m8, m9, fM, na, nb, aE, nc, nd, fN, l, ne, nf, ng, fO, fP, nh int32
	var b2, b3, ni, fQ, nj, fR, nk, fS, nl, nm, nn, no, b4, np, fT, nq int32
	var fU, nr, ns, nt, nu, nv, fV, fW, nw, nx, ny, nz, nA, fX, fY, fZ int32
	var nB, nC, nD, b5, nE, nF, nG, f0, nH, nI, nJ, nK, nL, nM, nN, aF int32
	var nO, nP, nQ, nR, b6, nS, nT, nU, nV, f1, nW, f2, nX, f3, f4, f5 int32
	var nY, nZ, n0, n1, n2, n3, b7, n4, n5, n6, n7, n8, b8, n9, oa, ob int32
	var oc, od, oe, f6, of, og, oh, oi, oj, ok, b9, ol, om, on, oo, op int32
	var oq, G, or, os, ot, ou, ov, ca, ow, ox, oy, oz, oA, oB, oC, oD int32
	var f7, oE, f8, oF, f9, oG, oH, oI, oJ, oK, oL, oM, oN, cb, oO, oP int32
	var oQ, cc, aG, oR, aH, H, ga, Z, aI, aJ, gb, oS, oT, gc, oU, cd int32
	var ce, gd, ge, oV, oW, gf, oX, n, gg, gh, cf, aK, cg, oY, aL, gi int32
	var oZ, o0, gj, gk, gl, I, gm, o1, o2, o3, o4, gn, o5, o6, o7, o8 int32
	var gp, gq, gr, o9, pa, aM, gs, J, pb, aN, pc, ch, pd, pe, ci, pf int32
	var cj, gt, pg, gu, ph, aa, gv, pi, pj, pk, gw, pl, pm, pn, gx, gy int32
	var aO, gz, gA, po, pp, gB, pq, gC, pr, gD, ps, pt, pu, pv, gE, pw int32
	var px, py, pz, pA, pB, pC, pD, gF, pE, gG, pF, gH, pG, pH, pI, pJ int32
	var pK, ck, pL, pM, pN, gI, pO, pP, gJ, pQ, pR, aP, ab, aQ, cl, cm int32
	var gK, cn, pS, pT, gL, pU, pV, pW, pX, pY, pZ, p0, p1, gM, p2, gN int32
	var p3, gO, p4, p5, co, gP, cp, p6, gQ, p7, gR, p8, gS, p9, qa, qb int32
	var K, gT, qc, qd, qe, gU, gV, qf, cq, ac, cr, cs, gW, gX, qg, gY int32
	var qh, aR, ct, qi, aS, gZ, cu, cv, qj, qk, ad, ql, qm, cw, aT, qn int32
	var aU, qo, g0, cx, qp, qq, g1, qr, qs, g2, cy, qt, cz, qu, qv, qw int32
	var g3, qx, g4, qy, qz, cA, qA, qB, o, t, qC, cB, qD, g5, aV, cC int32
	var aW, qE, aX, g6, qF, qG, qH, g7, qI, qJ, qK, g8, qL, qM, qN, qO int32
	var qP, g9, aY, qQ, ha, qR, qS, qT, hb, qU, qV, qW, qX, hc, qY, hd int32
	var qZ, q0, q1, cD, he, hf, hg, q2, aZ, cE, q3, hh, q4, a0, q5, hi int32
	var q6, hj, q7, hk, q8, q9, ra, hl, rb, rc, rd, re, rf, rg, rh, hm int32
	var ri, hn, rj, ho, rk, hp, rl, rm, rn, hq, ro, hr, rp, hs, rq, ht int32
	var rr, rs, rt, hu, ru, rv, rw, cF, rx, hv, hw, ry, rz, rA, hx, rB int32
	var hy, rC, rD, rE, cG, rF, hz, hA, rG, hB, rH, hC, rI, hD, rJ, rK int32
	var rL, rM, rN, rO, hE, rP, rQ, hF, rR, hG, rS, rT, rU, rV, rW, rX int32
	var rY, rZ, hH, r0, h, r1, hI, hJ, r2, r3, cH, cI, r4, hK, cJ, hL int32
	var a1, a2, r5, hM, r6, r7, hN, cK, hO, cL, hP, r8, hQ, r9, sa, sb int32
	var sc, hR, sd, se, ae, hS, sf, A, hT, sg, sh, si, sj, hU, hV, sk int32
	var hW, cM, cN, cO, sl, cP, sm, sn, hX, so, v, sp, hY, hZ, cQ, cR int32
	var cS, cT, sq, sr, h0, h1, cU, ss, st, cV, su, sv, sw, sx, sy, sz int32
	var sA, sB, cW, cX, cY, cZ, h2, a3, sC, sD, q, h3, sE, h4, r, L int32
	var af, sF, sG, sH, sI, sJ, sK, sL, sM, ag, sN, sO, sP, sQ, sR, s int32
	var c0, sS, sT, sU, B, sV, c1, h5, sW, sX, c2, c3, sY, h6, c4, h7 int32
	var a4, a5, sZ, h8, s0, s1, h9, c5, ia, c6, c7, c8, c9, s2, ib, da int32
	var db, dc, ic, id, ie, dd, ig, de, s3, s4, s5, ih, s6, s7, ii, ij int32
	var df, s8, s9, ta, tb, tc, td, te, ik, tf, tg, th, ti, tj, il, tk int32
	var im, dg, dh, tl, tm, di, dj, N, tn, in, to, tp, tq, io, tr, ts int32
	var ip, iq, tt, ir, tu, is, tv, it, tw, dk, i, tx, dl, ty, tz, tA int32
	var tB, dm, dn, tC, iu, tD, tE, tF, tG, tH, iv, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, iw, a6, tQ, a7, O, ix, tR, iy, tS, a8, tT, tU, iz int32
	var a9, iA, do, tV, tW, tX, tY, dp, ba, tZ, t0, ah, t1, t2, dq, iB int32
	var iC, t3, iD, dr, ds, iE, iF, t4, iG, iH, iI, t5, iJ, t6, t7, t8 int32
	var t9, ua, iK, w, iL, iM, ub, iN, iO, dt, du, dv, iP, uc, bb, ud int32
	var iQ, ai, ue, uf, dw, ug, iR, iS, iT, uh, iU, ui, uj, uk, P, ul int32
	var iV, iW, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, dx, iX, iY, uD, iZ, bc, uE, uF, uG, uH, dy, uI, uJ int32
	var g, i0, Q, i1, i2, dz, i3, uK, i4, i5, dA, aj, dB, bd, i6, ak int32
	var uL, e, uM, uN, uO, uP, uQ, uR, uS, uT, i7, uU, i8, R, al, uV int32
	var uW, dC, i9, uX, uY, dD, dE, uZ, ja, dF, jb, be, bf, u0, jc, u1 int32
	var u2, jd, dG, je, dH, jf, jg, u3, jh, u4, u5, u6, u7, ji, u8, u9 int32
	var dI, jj, jk, va, jl, dJ, vb, vc, vd, ve, jm, bg, vf, vg, vh, jn int32
	var dK, am, vi, vj, jo, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, u, vI, vJ int32
	var C, vK, S, vL, vM, jp, vN, vO, dL, vP, vQ, jq, jr, bh, dM, vR int32
	var js, vS, vT, vU, vV, jt, vW, vX, vY, vZ, ju, v0, v1, dN, jv, jw int32
	var jx, jy, v2, v3, jz, v4, jA, an, v5, v6, dO, x, v7, v8, v9, wa int32
	var jB, jC, jD, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var jE, jF, jG, dP, dQ, wo, dR, wp, y, wq, wr, jH, jI, jJ, jK, dS int32
	var dT, dU, dV, ws, wt, jL, jM, dW, wu, wv, ww, wx, wy, jN, wz, jO int32
	var wA, jP, wB, wC, wD, dX, jQ, jR, dY, dZ, d0, d1, wE, wF, jS, jT int32
	var d2, wG, jU, jV, jW, d3, d4, d5, d6, wH, wI, jX, jY, d7, wJ, jZ int32
	var wK, d8, d9, ea, eb, wL, bi, wM, j0, wN, j1, ec, ed, ee, wO, ef int32
	var wP, wQ, wR, j2, j3, wS, wT, wU, wV, wW, wX, ao, wY, D, wZ, bj int32
	var w0, j4, w1, w2, eg, j5, w3, eh, j6, j7, w4, j8, w5, w6, w7, w8 int32
	var w9, xa, xb, ap, E, j9, xc, xd, ka, xe, ei, ej, kb, xf, ek, el int32
	var xg, xh, xi, xj, xk, xl, xm, T, em, en, eo, kc, xn, kd, xo, ke int32
	var xp, kf, xq, xr, bk, xs, bl, kg, kh, xt, xu, xv, U, ep, xw, eq int32
	var xx, xy, aq, er, bm, ki, bn, es, et, kj, xz, kk, xA, kl, xB, km int32
	var xC, xD, bo, xE, xF, xG, xH, kn, ko, eu, kp, ev, kq, xI, z, xJ int32
	var xK, xL, xM, xN, xO, kr, ks, xP, ew, ex, xQ, ey, ez, eA, kt, ku int32
	var kv, eB, kw, eC, xR, xS, xT, xU, kx, xV, xW, xX, ky, xY, xZ, x0 int32
	var x1, x2, x3, kz, x4, x5, x6, kA, x7, x8, x9, ya, yb, yc, yd, bp int32
	var ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, kB, yp, yq, yr, kC int32
	var ys, yt, eD, yu, yv, yw, kD, yx, kE, yy, kF, yz, yA, yB, yC, yD int32
	var kG, V, kH, kI, yE, yF, kJ, yG, yH, yI, yJ, yK, yL int32
	var yM, kK, ar, eE, yN, yO, as, eF, yP, yQ, kL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, mc, mu, mM, mQ, mS, nZ, n2, og, oj, oJ, oM, o1, pB, pD, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, qo, rd, rg, rv, r2, r9, sW, td, uP, uX, wm, xh, x7, yb, yl
	_, _ = yp, yA
	d = 0
	kM = m.G0
	c = kM - 592
	m.G0 = c
	if l0 == d {
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = kN
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if kO&1 == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(F == 70)|base.B2i32(F == 132)|(base.B2i32(F == 138)|base.B2i32(F == 279))|(base.B2i32(F == 539)|base.B2i32(F == 776)) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10007(m, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch p - 262 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto h
	case 14:
		goto aK
	case 15:
		goto aL
	case 16:
		goto aM
	case 17:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23, 24:
		goto aS
	default:
	}
	switch p - 532 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3, 5, 8, 9, 11, 12:
		goto h
	case 4:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 10:
		goto aZ
	case 13:
		goto a0
	default:
	}
	switch p - 68 {
	case 0, 2:
		goto a1
	case 1:
		goto h
	case 3:
		goto a2
	default:
	}
	switch p - 772 {
	case 0:
		goto a3
	case 1, 3:
		goto h
	case 2:
		goto a4
	case 4:
		goto a5
	default:
	}
	switch p - 1024 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	switch p - 132 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch p - 139 {
	case 0:
		goto bb
	case 1, 2, 3:
		goto h
	case 4:
		goto bc
	default:
	}
	switch p - 518 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
h:
	hE = c + 568
	m.StepsLeft = b - 1
	Fn10008(m, hE, l0)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10037(m, hE)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
b:
	yD = *(*int32)(unsafe.Add(a, _consts[9]))
	kG = yD
bf:
	if kG == 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(V == 70)|base.B2i32(V == 132)|(base.B2i32(V == 138)|base.B2i32(V == 279))|(base.B2i32(V == 539)|base.B2i32(V == 776)) != 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, _consts[10]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+64))
	if kI != 0 {
		goto bg
	}
D:
	m.StepsLeft = b - 1
	kJ = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = 105
	*(*uint8)(unsafe.Add(a, uint32(kJ)+24)) = uint8(yH)
	yI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(kJ)+16)) = yI
f:
	m.G0 = c + 592
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8502395, 0)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8449112, 0)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8400875, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	bj = Fn9578(m, 4, wZ, 0)
	a = m.M
	b = m.StepsLeft
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[11]))
	w1 = *(*int32)(unsafe.Add(a, _consts[12]))
	w2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if w2|ao == 0 {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	if eg == 0 {
		goto s
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	w3 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	eh = w3 + j5*24 - 16
	j6 = j5 + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 - 1
	if j7 == 0 {
		goto s
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	j8 = eh - 24
	if w4 == 0 {
		eh = j8
		j6 = j7
		goto bi
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(j8+16)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	w7 = *(*int32)(unsafe.Add(a, _consts[10]))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+64))
	if w6 != w8 {
		goto s
	}
	m.StepsLeft = b - 1
	w9 = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	xb = 0
	*(*uint8)(unsafe.Add(a, uint32(w9)+24)) = uint8(xb)
s:
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	j9 = E + 1
	*(*int32)(unsafe.Add(a, uint32(ap)+92)) = j9
	xc = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	xd = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	m.StepsLeft = b - 1
	ka = Fn9580(m, xd, 16, j9, 0)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+100)) = ka
	ei = ka + E<<4
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ei))) = xc
	if ao != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[11])) = E
	m.StepsLeft = b - 1
	Fn9997(m, wY)
	a = m.M
	b = m.StepsLeft
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if xk != 0 {
		goto bl
	}
bm:
	T = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(em) <= uint32(T) {
		goto bn
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D+12+T<<2)))
	xs = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kg = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if kh != 0 {
		goto bo
	}
	U = kg
	ep = em
bp:
	xw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	eq = Fn9578(m, 4, xw-1, 0)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = xy
	aq = T + 1
	er = 0
	bm = kg
	ki = -1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(bn) <= uint32(er) {
		goto br
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bm+(bl+12))))
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if xE != 64 {
		goto F
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if xF == 0 {
		goto bs
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	xH = Fn9961(m, xG)
	a = m.M
	b = m.StepsLeft
	kn = xH
bt:
	if kn != 0 {
		goto F
	}
	ko = *(*int32)(unsafe.Add(a, _consts[10]))
	eu = *(*int32)(unsafe.Add(a, uint32(ko)+64))
	kp = 1
	ev = er + kp
	kq = ev - kp
	if kq|T == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	z = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	xK = 363
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(xK)
	m.StepsLeft = b - 1
	xL = Fn9988(m, bo)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xN = Fn10056(m, xL)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = xN
	kr = *(*int32)(unsafe.Add(a, _consts[10]))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(kr)+56)) = ks + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ks
	if U != 0 {
		goto bw
	}
	xU = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xU)
	kx = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kx
	if base.B2i32(aq != ep)|base.B2i32(bn != ev) == 0 {
		goto by
	}
bz:
	if bn != ev {
		goto bA
	}
bB:
	er = kq + 1
	bm = bm + 4
	ki = eu
	goto bq
aX:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jF = *(*int32)(unsafe.Add(a, _consts[9]))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = jE + 12
	dQ = d
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wo = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	if uint32(dQ) < uint32(wo) {
		goto bD
	}
	if jG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9997(m, jG)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = jF
	kG = jF
	goto bf
a1:
	m.StepsLeft = b - 1
	wm = Fn9994(m, 0, l0, 1)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto b
a8:
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if vI&16 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8497169, 0)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i0&268435456 == 0 {
		goto bF
	}
	vo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = vo
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8514321, c+336)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iO = 36
	dt = iK + 12
	du = ub
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dt)))
	iP = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	m.StepsLeft = b - 1
	bb = Fn9943(m, uc+8)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	iQ = 0
	if iP == iQ {
		dw = iQ
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if ue&64 != 0 {
		dw = ai
		goto H
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = uf + 1
	dw = ai
H:
	kK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = kK
	if iL != 0 {
		goto bH
	}
	iS = 0
	eE = kK
bI:
	if base.B2i32(iN&iO != iO) == 0 {
		goto bJ
	}
	iT = c + 568
	m.StepsLeft = b - 1
	Fn9978(m, iT, dv+12, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	iU = 0
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if base.B2i32(iS&33554431 == iU)|base.B2i32(ui == 11) == iU {
		goto bK
	}
bL:
	yO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = yO
	m.StepsLeft = b - 1
	P = Fn9733(m, w, bb, c+568, iN, dw, c+360)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if iM == 0 {
		goto I
	}
	iV = P + 20
	iW = 0
	m.StepsLeft = b - 1
	Fn10002(m, iV, iM, iW, 16, iW)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	uo = Fn9815(m, un, 8785859, 10, 0)
	a = m.M
	b = m.StepsLeft
	if uo != 0 {
		goto bM
	}
bN:
	ur = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = b - 1
	us = Fn9815(m, ur, 8748320, 8, 0)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		goto I
	}
	ut = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ut | 268435456
	uu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uu&-16781313 | 16777216
I:
	dt = dt + 4
	du = du - 1
	goto bG
aY:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	tx = *(*int32)(unsafe.Add(a, uint32(i)+292))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(i)+276))
	m.StepsLeft = b - 1
	tA = Fn9576(m, tx, (ty+tz)<<3)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = tA
	dm = dl + 12
	dn = d
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(dn) < uint32(tC) {
		goto bP
	}
	if dk == 0 {
		goto b
	}
	a6 = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if uint32(tQ) <= uint32(a6) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dk+12+a6<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if tR == 540 {
		goto bR
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	if dp&16 != 0 {
		goto bS
	}
	if dp&64 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	ba = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10051(m, ix, ba)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dp
	if O == 0 {
		goto bU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+8))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if t1&64 != 0 {
		dq = ah
		goto J
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t2 + 1
	dq = ah
J:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dq
	iB = ba
	iC = 296
bV:
	t3 = *(*int32)(unsafe.Add(a, _consts[14]))
	iD = iC + t3
	dr = *(*int32)(unsafe.Add(a, uint32(iD)))
	if dr == 0 {
		goto bW
	}
	ds = dr
	iE = -1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = iE + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if t4 != 0 {
		ds = ds + 4
		iE = iF
		goto bX
	}
	iG = iF
bY:
	iH = iG << 2
	m.StepsLeft = b - 1
	iI = Fn9576(m, dr, iH+8)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	iJ = iI + iH
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iB
	*(*int32)(unsafe.Add(a, uint32(iJ+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(iD))) = iI
	a6 = a6 + 1
	goto bQ
a2:
	it = 0
	m.StepsLeft = b - 1
	Fn9996(m, it, l0, it)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b
a0:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	im = *(*int32)(unsafe.Add(a, uint32(tk)+8))
	dg = il + 12
	dh = d
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(il)+8))
	if uint32(tl) <= uint32(dh) {
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(im)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	N = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	in = Fn10050(m, im+16, tm, N+16, tn)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tp&64 != 0 {
		goto K
	}
	tq = *(*int32)(unsafe.Add(a, uint32(N)))
	io = tq - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = io
	if io != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn9527(m, N)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = in
	ts = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if ts&64 != 0 {
		goto b0
	}
	ip = 262
b1:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ip
	m.StepsLeft = b - 1
	iq = Fn9768(m, 143, di)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if ir != 0 {
		goto b2
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(di)+2)))
	is = tu
b3:
	*(*uint16)(unsafe.Add(a, uint32(iq)+2)) = uint16(is)
	m.StepsLeft = b - 1
	Fn10049(m, iq)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	dg = dg + 4
	dh = dh + 1
	goto bZ
bc:
	m.StepsLeft = b - 1
	Fn10049(m, l0)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	goto b
bb:
	cW = d
	cX = d
	cY = d
	cZ = l0 + 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(cW) < uint32(h2) {
		goto b5
	}
	if cY == 0 {
		goto b
	}
	if 3 <= uint32(h2) {
		goto b6
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = df
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn10002(m, c+544, s8, df, 64, df)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ta = 210
	*(*uint8)(unsafe.Add(a, uint32(cX)+24)) = uint8(ta)
	tb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 13
	tc = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = tc
	m.StepsLeft = b - 1
	td = Fn10048(m, c+568)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, _consts[10]))
	tf = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = tf | 268435456
	goto b
aZ:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if sf == 0 {
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	sh = *(*int32)(unsafe.Add(a, _consts[16]))
	if sh == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8773601, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+8))
	rY = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if rY == 1 {
		goto cb
	}
cc:
	hH = *(*int32)(unsafe.Add(a, _consts[17]))
	r0 = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	m.StepsLeft = b - 1
	h = Fn9959(m, 23994864, 24, hH+16, r0, 0)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, _consts[18]))
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hJ == 0 {
		goto cd
	}
	cH = hJ
ce:
	cI = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(cI+(r4|cH)<<2)))
	if hK == -1 {
		goto L
	}
	cJ = hK + cI
	hL = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if hL == h {
		cL = cJ
		goto M
	}
	a1 = cJ
	a2 = hL
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if base.B2i32(a2 == 0)|base.B2i32(r5 != cH) != 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hM != r6 {
		goto N
	}
	m.StepsLeft = b - 1
	r7 = Fn26274(m, a2+16, h+16, hM)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		cL = a1
		goto M
	}
N:
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if hN == -1 {
		goto L
	}
	cK = hN + cI
	hO = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if hO != h {
		a1 = cK
		a2 = hO
		goto cf
	}
	cL = cK
M:
	hP = cL
cg:
	if hP == 0 {
		goto ch
	}
ci:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if sb&64 != 0 {
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = sc - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn10008(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto b
aJ:
	m.StepsLeft = b - 1
	Fn10046(m, l0)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto b
bd:
	hG = c + 568
	m.StepsLeft = b - 1
	Fn10045(m, hG, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10037(m, hG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto f
be:
	hF = 0
	m.StepsLeft = b - 1
	Fn10044(m, hF, l0, hF)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto f
cj:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8725902, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8725985, 0)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8870270, c)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8658077, 0)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8502376, 0)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if p == 285 {
		goto co
	}
	hD = 8679958
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = hD
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8776651, c+112)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if p == 285 {
		goto cq
	}
	hC = 8679958
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hC
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8491034, c+96)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if p == 285 {
		goto ct
	}
	hB = 8679958
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hB
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8424273, c+16)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	if l == 1 {
		goto cw
	}
	hz = 8534238
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hz
	if fO == 285 {
		goto cy
	}
	hA = 8679958
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hA
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8521706, c+80)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8502395, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = c + 568
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10008(m, gT, qc)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10033(m, 70, gT, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[10]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	*(*int32)(unsafe.Add(a, uint32(gU)+44)) = gV + 1
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = gV
	cq = K + 12
	ac = 0
	cr = d
	cs = cq
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cr) < uint32(gW) {
		goto cC
	}
	cw = -1
	aT = ac & 255
	if aT == 0 {
		o = d
		t = cw
		goto e
	}
	qn = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if qn&1 != 0 {
		o = d
		t = cw
		goto e
	}
	aU = 4
	qo = base.B2i32(aT == aU)
	if aT == aU {
		goto cD
	}
	g0 = 1
cE:
	if uint32(gW) <= uint32(g0) {
		o = d
		t = cw
		goto e
	}
	m.StepsLeft = b - 1
	cx = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g1 = 0
	m.StepsLeft = b - 1
	Fn11437(m, cx, qq, g1, g1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = cx
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(qs)
	if aT == aU {
		goto cF
	}
	g2 = 188
cG:
	m.StepsLeft = b - 1
	cy = Fn9970(m, 0, g2, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+25)))
	if qu != 1 {
		cA = cz
		goto Q
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cz)+124))
	qw = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	g3 = qv + qw<<4
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+9)))
	if qx == 0 {
		cA = cz
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	qy = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = qy + 1
	qz = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = qz
Q:
	qA = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	qB = base.I32_div_s(cy-qA, int32(28))
	o = cx
	t = qB
e:
	qC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	cB = Fn9578(m, 4, qC, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	g5 = 0
	aV = g5
	cC = g5
	aW = d
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cC) < uint32(qE) {
		goto cI
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn10032(m, hf)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	aZ = hf
	cE = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cE) < uint32(q3) {
		goto cK
	}
	if aW&1 != 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, _consts[10]))
	ro = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = ro + hg*28
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+24)))
	if rp == 42 {
		goto cL
	}
	hs = 8
cM:
	rq = *(*int32)(unsafe.Add(a, uint32(hq)+64))
	*(*int32)(unsafe.Add(a, uint32(hr+hs))) = rq
	if o == 0 {
		goto R
	}
	ht = *(*int32)(unsafe.Add(a, _consts[10]))
	rr = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	rs = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	*(*int32)(unsafe.Add(a, uint32(rr+t*28)+16)) = rs
R:
	rt = *(*int32)(unsafe.Add(a, _consts[10]))
	hu = *(*int32)(unsafe.Add(a, uint32(rt)+64))
	ru = *(*int32)(unsafe.Add(a, _consts[20]))
	rv = 75657664
	rw = *(*int32)(unsafe.Add(a, _consts[21]))
	cF = ru + rw*20
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = hu
	rx = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = rx
	m.StepsLeft = b - 1
	Fn11979(m, 75657536)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if hv&6 != 0 {
		goto cN
	}
	if hv != 1 {
		goto l
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+585)))
	if rA == 0 {
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+576))
	rB = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = rB - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto l
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+576))
	m.StepsLeft = b - 1
	Fn12036(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn9527(m, cB)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	goto b
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(gJ) {
		goto cO
	}
	aP = d
cP:
	ab = d
	aQ = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) < uint32(cl) {
		goto cR
	}
	if uint32(cl) < 2 {
		goto b
	}
	co = 0
	gP = cl
	cp = aP
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) < uint32(gP-1) {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn9527(m, aP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto b
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if base.B2i32(uint32(ga-512) < 4)|base.B2i32(ga == 256) != 0 {
		goto cU
	}
cV:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	gd = base.B2i32(uint32(ce-768) < 3) | base.B2i32(ce == 516) | base.B2i32(ce == 550)
cW:
	if aH == 0 {
		goto S
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ge != 129 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8449738, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = c + 568
	or = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10036(m, G, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10037(m, G)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ca = 0
	m.StepsLeft = b - 1
	Fn10033(m, ca, ca, ca)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, _consts[10]))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+64))
	m.StepsLeft = b - 1
	Fn9997(m, oq)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, _consts[10]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+64))
	m.StepsLeft = b - 1
	Fn10036(m, G, op)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10037(m, G)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[10]))
	oE = *(*int32)(unsafe.Add(a, uint32(f7)+68))
	f8 = oE + ou*28
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+24)))
	if oF == 42 {
		goto cY
	}
	f9 = 8
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(f7)+64))
	*(*int32)(unsafe.Add(a, uint32(f8+f9))) = oG
	m.StepsLeft = b - 1
	Fn10036(m, G, oo)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10007(m, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oJ = Fn10034(m, 44, G, oy)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, _consts[20]))
	oM = 75657664
	oN = *(*int32)(unsafe.Add(a, _consts[21]))
	cb = oL + oN*20
	oO = *(*int32)(unsafe.Add(a, _consts[10]))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+64))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = oP
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = oB
	oQ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = oQ
	m.StepsLeft = b - 1
	Fn11979(m, 75657536)
	a = m.M
	b = m.StepsLeft
	goto b
aV:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = 0
	m.StepsLeft = b - 1
	Fn10033(m, b8, b8, b8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, _consts[10]))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+64))
	m.StepsLeft = b - 1
	Fn9997(m, n8)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, _consts[10]))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+64))
	f6 = c + 568
	m.StepsLeft = b - 1
	Fn10008(m, f6, n7)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	og = Fn10034(m, 44, f6, ob)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, _consts[20]))
	oj = 75657664
	ok = *(*int32)(unsafe.Add(a, _consts[21]))
	b9 = oi + ok*20
	ol = *(*int32)(unsafe.Add(a, _consts[10]))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+64))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = om
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = oe
	on = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = on
	m.StepsLeft = b - 1
	Fn11979(m, 75657536)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nQ = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	b6 = 0
	m.StepsLeft = b - 1
	Fn10033(m, b6, b6, b6)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, _consts[10]))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	m.StepsLeft = b - 1
	Fn9997(m, nP)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[10]))
	nW = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f2 = nW + nQ*28
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+24)))
	if nX == 42 {
		goto c0
	}
	f3 = 8
c1:
	f4 = *(*int32)(unsafe.Add(a, uint32(f1)+64))
	*(*int32)(unsafe.Add(a, uint32(f2+f3))) = f4
	f5 = c + 568
	m.StepsLeft = b - 1
	Fn10008(m, f5, nO)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn10034(m, 44, f5, nU)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, _consts[20]))
	n2 = 75657664
	n3 = *(*int32)(unsafe.Add(a, _consts[21]))
	b7 = n1 + n3*20
	n4 = *(*int32)(unsafe.Add(a, _consts[10]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+64))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = f4
	n6 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = n6
	m.StepsLeft = b - 1
	Fn11979(m, 75657536)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	fY = *(*int32)(unsafe.Add(a, _consts[13]))
	if fY == 0 {
		goto c2
	}
	b5 = fY
c3:
	nE = *(*int32)(unsafe.Add(a, _consts[21]))
	nF = *(*int32)(unsafe.Add(a, _consts[10]))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 0
	m.StepsLeft = b - 1
	f0 = Fn11469(m, b5, fX, c+568)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if f0 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fX
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8791765, c+128)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fU = c + 568
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10008(m, fU, nr)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, _consts[10]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+64))
	m.StepsLeft = b - 1
	Fn10026(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = b - 1
	fW = Fn9970(m, fV, 253, fV, fU)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, _consts[10]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+64))
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = ny + (nu ^ -1)
	nz = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(fW)+16)) = nz
	goto b
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto c5
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if nc != 64 {
		goto cn
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if nd != 4 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if fN <= 0 {
		goto P
	}
	l = fN
c6:
	ne = *(*int32)(unsafe.Add(a, _consts[21]))
	if ne == -1 {
		goto cs
	}
	m.StepsLeft = b - 1
	nf = Fn10030(m, l, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if nf == 0 {
		goto cv
	}
	if fO != 286 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, _consts[20]))
	nh = *(*int32)(unsafe.Add(a, _consts[21]))
	b2 = l
	b3 = nh
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= b2 {
		goto c8
	}
	fQ = fP + b3*20
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if nj != 1 {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	if l == 1 {
		goto c9
	}
	if fR == -1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l + 1
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8931466, c - -64)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
i:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	b4 = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no == 285 {
		goto db
	}
	fT = -1
dc:
	*(*uint8)(unsafe.Add(a, uint32(b4)+24)) = uint8(fT)
	nq = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = nq
	goto b
aP:
	fL = c + 568
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10008(m, fL, m8)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fM = 0
	m.StepsLeft = b - 1
	na = Fn9970(m, fM, 136, fL, fM)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(na)+16)) = 0
	goto b
aM:
	mq = *(*int32)(unsafe.Add(a, _consts[10]))
	fk = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	Y = fk & 16781312
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto dd
	}
	if Y != 4096 {
		goto T
	}
	m.StepsLeft = b - 1
	mr = Fn10028(m, k)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	ms = Fn10027(m, k)
	a = m.M
	b = m.StepsLeft
	fm = ms
df:
	if fm == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn10022(m, k)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	fn = 1
	m.StepsLeft = b - 1
	mu = Fn10023(m, c+568, k, fn, fn)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
dg:
	mx = *(*int32)(unsafe.Add(a, _consts[14]))
	if mx == 0 {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, _consts[10]))
	fo = *(*int32)(unsafe.Add(a, uint32(my)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if mz == 11 {
		goto dh
	}
	fq = 1
di:
	if fq == 0 {
		goto dj
	}
	mC = *(*int32)(unsafe.Add(a, _consts[10]))
	fr = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if mD != 10 {
		goto j
	}
	fs = fr + 16
	ft = 8463390
	if fs == ft {
		goto dk
	}
	bQ = fs
	bR = ft
	bS = 10
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto dm
	}
	bT = 1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[22]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[22]))))
	if fu == fv {
		bQ = bQ + bT
		bR = bR + bT
		bS = bS - bT
		goto dl
	}
	bU = fu - fv
U:
	if bU != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8783075, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
j:
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if mH == 1 {
		goto dn
	}
do:
	mJ = *(*int32)(unsafe.Add(a, _consts[10]))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+5)))
	if mK&128 == 0 {
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if base.B2i32(fw != 8)&base.B2i32(base.B2i32(Y == 4096)&base.B2i32(fw == 4) == 0) != 0 {
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, _consts[24]))
	mM = 75657536
	fx = *(*int32)(unsafe.Add(a, _consts[24]))
	if fx <= 0 {
		goto dp
	}
	mN = *(*int32)(unsafe.Add(a, _consts[25]))
	mO = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = mN + mO*(fx-1)
dq:
	if bV == 0 {
		goto d
	}
	mP = *(*int32)(unsafe.Add(a, _consts[25]))
	aA = bV
	aB = mL + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) < uint32(mP) {
		goto d
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch fy - 159 {
	case 0:
		fz = aB
		goto ds
	case 1, 2:
		goto dt
	case 3:
		goto du
	default:
	}
	if fy == 62 {
		goto d
	}
dt:
	if aB < 2 {
		goto d
	}
	fz = aB - 1
ds:
	aA = aA - 12
	aB = fz
	goto dr
aL:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10015(m, j)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lT == 512 {
		goto dv
	}
	e9 = 0
dw:
	if e9 != 0 {
		goto dx
	}
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch l3 - 512 {
	case 0:
		goto dy
	case 1, 2:
		goto dz
	case 3:
		goto dA
	default:
	}
	az = 0
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if l4 != 256 {
		X = az
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if l5 != 64 {
		X = az
		goto m
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if l6 != 6 {
		X = az
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	l7 = *(*int32)(unsafe.Add(a, _consts[27]))
	bO = *(*int32)(unsafe.Add(a, uint32(l7)+88))
	if bN == bO {
		goto dB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if fc != l8 {
		X = az
		goto m
	}
	fd = 16
	m.StepsLeft = b - 1
	l9 = Fn26274(m, bN+fd, bO+fd, fc)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(l9 == 0)
m:
	fe = X
dC:
	if fe != 0 {
		goto cm
	}
	ff = c + 568
	m.StepsLeft = b - 1
	ma = Fn10010(m, ff, j, 5)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto dD
	}
	fh = 0
	m.StepsLeft = b - 1
	me = Fn10017(m, fh, j, 5, fh)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = 74
	*(*uint8)(unsafe.Add(a, uint32(me)+24)) = uint8(mg)
	goto b
aT:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lj = *(*int32)(unsafe.Add(a, _consts[27]))
	bw = *(*int32)(unsafe.Add(a, uint32(lj)+88))
	if f == bw {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if bx == lk {
		goto dE
	}
dF:
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if eS == 0 {
		goto dG
	}
	bE = eS
dH:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU == 0 {
		goto dI
	}
	bF = eU
dJ:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bG+(lq|bF)<<2)))
	if eV == -1 {
		goto V
	}
	bH = eV + bG
	eW = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if eW == f {
		bJ = bH
		goto W
	}
	av = bH
	aw = eW
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(lr != bF) != 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != ls {
		goto X
	}
	m.StepsLeft = b - 1
	lt = Fn26274(m, aw+16, f+16, eX)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		bJ = av
		goto W
	}
X:
	eY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eY == -1 {
		goto V
	}
	bI = eY + bG
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if eZ != f {
		av = bI
		aw = eZ
		goto dK
	}
	bJ = bI
W:
	e0 = bJ
dL:
	if e0 != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn9979(m, l0+12)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto dM
	}
	ay = 75657976
dN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if lw != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn10012(m, f, ay, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto b
aK:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	Fn10008(m, c+568, kT)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if kV != 1 {
		goto Y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kW == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn11862(m, c+576)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
Y:
	au = 0
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if kY != 256 {
		W = au
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if kZ != 64 {
		W = au
		goto n
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if k0 != 6 {
		W = au
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	k1 = *(*int32)(unsafe.Add(a, _consts[27]))
	bu = *(*int32)(unsafe.Add(a, uint32(k1)+88))
	if bt == bu {
		goto dQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if eG != k2 {
		W = au
		goto n
	}
	eH = 16
	m.StepsLeft = b - 1
	k3 = Fn26274(m, bt+eH, bu+eH, eG)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(k3 == 0)
n:
	eI = W
dR:
	if eI != 0 {
		goto cj
	}
	eJ = c + 544
	m.StepsLeft = b - 1
	k4 = Fn10010(m, eJ, at, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	k8 = Fn9970(m, c+544, 83, c+568, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k8)+16)) = 8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if la != 1 {
		goto Z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+576))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if lb&64 != 0 {
		goto Z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = lc + 1
Z:
	m.StepsLeft = b - 1
	ld = Fn9752(m, c+568)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn9759(m, 256, ld)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10011(m, lf, c+544)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
a9:
	bq = d
	br = l0 + 12
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kQ) <= uint32(bq) {
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	Fn9997(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bq = bq + 1
	br = br + 4
	goto dT
dQ:
	eI = 1
	goto dR
dS:
	m.StepsLeft = b - 1
	k6 = Fn9970(m, 0, 168, eJ, c+568)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, _consts[10]))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	*(*int32)(unsafe.Add(a, uint32(eK)+56)) = eL + 4
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = eL
	goto b
dE:
	eM = 16
	by = 0
	if bx == by {
		bC = by
		goto aa
	}
	bz = f + eM
	bA = bw + eM
	eN = bx
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eO == eP {
		goto dV
	}
	bC = eO - eP
aa:
	if bC == 0 {
		goto O
	}
	goto dF
dV:
	bB = 1
	eQ = eN - bB
	if eQ != 0 {
		bz = bz + bB
		bA = bA + bB
		eN = eQ
		goto dU
	}
	bC = by
	goto aa
dG:
	bD = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if bD != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	eT = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ln)+76)) = eT
	bE = eT
	goto dH
dW:
	ll = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ll | 16384
	goto dX
dI:
	m.StepsLeft = b - 1
	lo = Fn11997(m, f)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = lp
	goto dJ
V:
	e0 = 0
	goto dL
dY:
	lz = *(*int32)(unsafe.Add(a, _consts[10]))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+76))
	m.StepsLeft = b - 1
	lB = Fn11470(m, lA, f, 75657976)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[10]))
	lD = *(*int32)(unsafe.Add(a, uint32(e2)+64))
	lE = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+16))
	m.StepsLeft = b - 1
	bK = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = 2251
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(lH)
	m.StepsLeft = b - 1
	lI = Fn10013(m, f)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e3 = lB - lF
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = lI
	e4 = c + 568
	m.StepsLeft = b - 1
	Fn10008(m, e4, ax)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	e5 = 0
	m.StepsLeft = b - 1
	bL = Fn9970(m, e5, 183, e5, e4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = 8
	*(*uint8)(unsafe.Add(a, uint32(bL)+25)) = uint8(lM)
	m.StepsLeft = b - 1
	lN = Fn10013(m, f)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e3 | 1
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lN
	e6 = *(*int32)(unsafe.Add(a, _consts[10]))
	lP = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e7 = lP + lD*28
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+24)))
	if lQ == 42 {
		goto dZ
	}
	e8 = 8
d0:
	lR = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	*(*int32)(unsafe.Add(a, uint32(e7+e8))) = lR
	goto b
dM:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if lv != 64 {
		goto dY
	}
	ay = ax + 8
	goto dN
dO:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lx = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = lx + 1
	goto dP
dZ:
	e8 = 4
	goto d0
dv:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	lV = Fn10082(m, lU)
	a = m.M
	b = m.StepsLeft
	e9 = lV
	goto dw
dx:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fa == 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn10008(m, c+568, fa)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if lX != 1 {
		goto ab
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if lY == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn11862(m, c+576)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
ab:
	fb = 0
	m.StepsLeft = b - 1
	l1 = Fn9970(m, fb, 74, c+568, fb)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto b
dA:
	bP = 0
	m.StepsLeft = b - 1
	mn = Fn10020(m, bP, j, 5, bP, bP)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = 179
	*(*uint8)(unsafe.Add(a, uint32(mn)+24)) = uint8(mp)
	goto b
dz:
	fj = 0
	m.StepsLeft = b - 1
	mk = Fn10019(m, fj, j, 5, fj)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = 76
	*(*uint8)(unsafe.Add(a, uint32(mk)+24)) = uint8(mm)
	goto b
dy:
	fi = 0
	m.StepsLeft = b - 1
	mh = Fn10018(m, fi, j, 5, fi)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = 75
	*(*uint8)(unsafe.Add(a, uint32(mh)+24)) = uint8(mj)
	goto b
dB:
	fe = 1
	goto dC
dD:
	fg = 0
	m.StepsLeft = b - 1
	mc = Fn9970(m, fg, 153, ff, fg)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
dd:
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(fl)
	goto j
T:
	m.StepsLeft = b - 1
	Fn10008(m, c+568, k)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto dg
de:
	fm = 1
	goto df
dh:
	fp = 11
	m.StepsLeft = b - 1
	mA = Fn11894(m, fo+16, fp, 8463378, fp)
	a = m.M
	b = m.StepsLeft
	fq = mA
	goto di
dj:
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8783024, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto j
dk:
	bU = 0
	goto U
dm:
	bU = 0
	goto U
dn:
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8783487, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto do
d:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if fk&16777216 != 0 {
		bW = aC
		goto ac
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if mU&32 == 0 {
		bW = aC
		goto ac
	}
	if k != 0 {
		goto d1
	}
	fC = 0
d2:
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	m.StepsLeft = b - 1
	Fn9969(m, fC, mV-20, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, _consts[10]))
	bW = mX
ac:
	mY = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	fD = c + 568
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if mZ&6 != 0 {
		goto d3
	}
	fE = 0
d4:
	m.StepsLeft = b - 1
	Fn10026(m, fE)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if Y != 4096 {
		aD = 62
		goto t
	}
	bX = 111
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	m1 = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if mY == m1 {
		aD = bX
		goto t
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	if m2&32 == 0 {
		aD = bX
		goto t
	}
	if k != 0 {
		goto d5
	}
	fF = 0
d6:
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	m.StepsLeft = b - 1
	Fn9969(m, fF, m3-20, 0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	aD = bX
t:
	fG = 0
	m.StepsLeft = b - 1
	m5 = Fn9970(m, fG, aD, c+568, fG)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if base.B2i32(k == 0)|base.B2i32(Y != 4096) != 0 {
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(bZ-768) < 3)|base.B2i32(bZ == 516)|base.B2i32(bZ == 550) != 0 {
		b1 = 1
		goto ad
	}
	fH = 2
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(fI-512) < 4)|base.B2i32(fI == 256) == 0 {
		b1 = fH
		goto ad
	}
	b0 = k
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	switch fJ - 512 {
	case 0, 1, 3:
		goto ae
	case 2:
		goto af
	default:
	}
	switch fJ - 768 {
	case 0, 2:
		goto ae
	case 1:
		goto af
	default:
	}
	fK = 0
d8:
	if fK == 0 {
		goto b
	}
	b1 = fH
ad:
	*(*int32)(unsafe.Add(a, uint32(m5)+16)) = b1
	goto b
dp:
	bV = 0
	goto dq
du:
	if Y == 4096 {
		goto d9
	}
	fB = c + 568
	m.StepsLeft = b - 1
	mS = Fn10025(m, fB, 31, fB, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto d
d9:
	fA = c + 568
	m.StepsLeft = b - 1
	mQ = Fn9970(m, fA, 140, fA, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
d1:
	fC = c + 568
	goto d2
d3:
	fE = fD
	goto d4
d5:
	fF = fD
	goto d6
ea:
	fK = 1
	goto d8
af:
	goto ea
ae:
	m7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b0 = m7
	goto d7
c5:
	l = 1
	goto c6
c8:
	ni = *(*int32)(unsafe.Add(a, uint32(fP+b3*20)+12))
	b2 = b2 - 1
	b3 = ni
	goto c7
c9:
	if fR == -1 {
		goto eb
	}
	fS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fS
	m.StepsLeft = b - 1
	Fn12106(m, fS, 8931377, c+32)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto i
eb:
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9048142, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto i
da:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9048412, c+48)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto i
db:
	fT = -2
	goto dc
c2:
	m.StepsLeft = b - 1
	fZ = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = fZ
	m.StepsLeft = b - 1
	Fn11437(m, fZ, 8, 6799, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, _consts[13]))
	b5 = nD
	goto c3
ag:
	*(*int32)(unsafe.Add(a, uint32(f0))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = nG
	*(*int32)(unsafe.Add(a, uint32(aF))) = nE
	goto b
ec:
	m.StepsLeft = b - 1
	nM = Fn9548(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aF = nM
	goto ag
c4:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if nI&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	nJ = Fn9525(m, 8)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aF = nJ
	goto ag
c0:
	f3 = 4
	goto c1
cY:
	f9 = 4
	goto cZ
cU:
	Z = H
	aI = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if 2 <= uint32(aJ-512) {
		goto ee
	}
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	Z = oU
	aI = aI | base.B2i32(aJ == 513)
	goto ed
u:
	if cd != 0 {
		gd = 1
		goto cW
	}
	goto cV
ef:
	cd = gc
	goto u
ee:
	if aJ != 257 {
		goto eg
	}
	gb = 1
	if aI&gb != 0 {
		gc = gb
		goto eh
	}
ei:
	m.StepsLeft = b - 1
	oS = Fn10021(m, Z)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	oT = Fn10029(m, Z)
	a = m.M
	b = m.StepsLeft
	gc = oT ^ 1
eh:
	goto ef
eg:
	if base.B2i32(aJ == 517)&aI == 0 {
		goto ei
	}
	cd = 1
	goto u
ej:
	cd = 0
	goto u
S:
	if aG != 280 {
		goto ek
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n = gf
	gg = oX
el:
	if gg&65535 != 129 {
		goto em
	}
	gh = 0
	cf = n + 12
	aK = gh
	cg = gh
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cg) < uint32(oY) {
		goto eo
	}
	I = aK | base.B2i32(aG == 280)
ep:
	if gd&I == 1 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn10008(m, c+568, H)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
er:
	if I != 0 {
		goto es
	}
	gn = 77
et:
	o5 = *(*int32)(unsafe.Add(a, _consts[10]))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+64))
	m.StepsLeft = b - 1
	o7 = Fn9970(m, c+544, gn, c+568, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if I == 0 {
		goto eu
	}
	gq = 126
ev:
	gr = c + 544
	m.StepsLeft = b - 1
	Fn10033(m, 127, gr, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	gs = 0
	m.StepsLeft = b - 1
	J = Fn9970(m, gs, gq, gr, gs)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aN = 0
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pc != 256 {
		aa = aN
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if pd != 64 {
		aa = aN
		goto o
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if pe != 6 {
		aa = aN
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	pf = *(*int32)(unsafe.Add(a, _consts[27]))
	cj = *(*int32)(unsafe.Add(a, uint32(pf)+88))
	if ci == cj {
		goto ew
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if gt != pg {
		aa = aN
		goto o
	}
	gu = 16
	m.StepsLeft = b - 1
	ph = Fn26274(m, ci+gu, cj+gu, gt)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(ph == 0)
o:
	gv = aa
ex:
	if gv != 0 {
		goto cA
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pi != 256 {
		goto ah
	}
	m.StepsLeft = b - 1
	pj = Fn10010(m, c+512, n, 0)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj != 0 {
		goto ah
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gw)
	if gw == 1 {
		goto ey
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pn
p:
	if aH != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn9997(m, oR)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = pA
	m.StepsLeft = b - 1
	pB = Fn10032(m, aM)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 75657564
	gF = *(*int32)(unsafe.Add(a, _consts[10]))
	pE = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gG = 28
	pF = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	*(*int32)(unsafe.Add(a, uint32(pE+o6*gG)+8)) = pF
	gH = *(*int32)(unsafe.Add(a, _consts[10]))
	pG = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	pH = *(*int32)(unsafe.Add(a, uint32(gH)+64))
	*(*int32)(unsafe.Add(a, uint32(pG+aM*gG)+16)) = pH
	pI = *(*int32)(unsafe.Add(a, _consts[20]))
	pJ = 75657664
	pK = *(*int32)(unsafe.Add(a, _consts[21]))
	ck = pI + pK*20
	pL = *(*int32)(unsafe.Add(a, _consts[10]))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = pM
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = aM
	pN = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = pN
	m.StepsLeft = b - 1
	Fn11979(m, 75657536)
	a = m.M
	b = m.StepsLeft
	gI = 0
	m.StepsLeft = b - 1
	pO = Fn9970(m, gI, 127, c+544, gI)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto b
cX:
	if ge != 280 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8751087, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	n = cc
	gg = aG
	goto el
em:
	I = base.B2i32(aG == 280)
	goto ep
eo:
	aL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aL != 0 {
		goto eB
	}
	gl = aK
eC:
	cf = cf + 4
	aK = gl
	cg = cg + 1
	goto en
eB:
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if oZ != 129 {
		goto eD
	}
	m.StepsLeft = b - 1
	gj = Fn10039(m, gi)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(gj)
	gk = gj
eE:
	gl = base.B2i32((gk|aK)&65535 != 0)
	goto eC
eD:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+2)))
	gk = o0
	goto eE
eq:
	gm = 1
	m.StepsLeft = b - 1
	o1 = Fn10023(m, c+568, H, gm, gm)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn10040(m, c+568, H, 1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	gn = 125
	goto et
eu:
	gp = 2
	*(*uint8)(unsafe.Add(a, uint32(o7)+27)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(gp)
	gq = 78
	goto ev
ew:
	gv = 1
	goto ex
ah:
	if I != 0 {
		goto eF
	}
	gx = 2
eG:
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+44))
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(gy)+44)) = aO + gz
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(gA)
	if gA == gz {
		goto eH
	}
	gC = aO
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = gC
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pr == 129 {
		goto eJ
	}
	if I != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn10042(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto p
ey:
	m.StepsLeft = b - 1
	pl = Fn9972(m, c+520)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pl
	goto p
eF:
	gx = 4
	goto eG
eH:
	po = *(*int32)(unsafe.Add(a, _consts[10]))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+124))
	gB = pp + aO<<4
	pq = *(*int32)(unsafe.Add(a, uint32(gB)))
	yM = *(*int64)(unsafe.Add(a, uint32(gB)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = yM
	gC = pq
	goto eI
eJ:
	gD = 0
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	m.StepsLeft = b - 1
	Fn10041(m, gD, n, c+512, ps, gD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	goto p
eK:
	m.StepsLeft = b - 1
	Fn10011(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto p
ez:
	gE = c + 488
	pw = *(*int32)(unsafe.Add(a, _consts[10]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+68))
	m.StepsLeft = b - 1
	Fn26336(m, gE, px+aM*28, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10042(m, aH, gE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto eA
cO:
	m.StepsLeft = b - 1
	pQ = Fn9578(m, 4, gJ-1, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	aP = pQ
	goto cP
cR:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12+aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	Fn9997(m, gK)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
eM:
	ab = ab + 1
	aQ = aQ + 4
	goto cQ
eL:
	if ab != 0 {
		goto eN
	}
eO:
	gL = c + 568
	m.StepsLeft = b - 1
	Fn10008(m, gL, cn)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pV = Fn10034(m, 43, gL, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9997(m, gK)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if pY-1 != ab {
		goto eP
	}
eQ:
	gM = *(*int32)(unsafe.Add(a, _consts[10]))
	p2 = *(*int32)(unsafe.Add(a, uint32(gM)+68))
	gN = p2 + pV*28
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+24)))
	if p3 == 42 {
		goto eR
	}
	gO = 8
eS:
	p4 = *(*int32)(unsafe.Add(a, uint32(gM)+64))
	*(*int32)(unsafe.Add(a, uint32(gN+gO))) = p4
	goto eM
eN:
	pS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = pS
	m.StepsLeft = b - 1
	Fn10007(m, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto eO
eP:
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = pZ
	m.StepsLeft = b - 1
	p0 = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = p0
	goto eQ
eR:
	gO = 4
	goto eS
cT:
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	gQ = *(*int32)(unsafe.Add(a, _consts[10]))
	p7 = *(*int32)(unsafe.Add(a, uint32(gQ)+68))
	gR = p7 + p6*28
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+24)))
	if p8 == 42 {
		goto eT
	}
	gS = 8
eU:
	p9 = *(*int32)(unsafe.Add(a, uint32(gQ)+64))
	*(*int32)(unsafe.Add(a, uint32(gR+gS))) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = co + 1
	gP = qa
	cp = cp + 4
	goto cS
eT:
	gS = 4
	goto eU
v:
	ac = cG
	cr = cr + 1
	cs = cs + 4
	goto cB
ai:
	cG = cu
	goto v
cC:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	qg = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if qg == 0 {
		cG = ac
		goto v
	}
	gY = gX + 8
	m.StepsLeft = b - 1
	Fn9979(m, gY)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	aR = -1
	ct = *(*int32)(unsafe.Add(a, uint32(gY)))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if qi != 64 {
		o = d
		t = aR
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	switch aS - 4 {
	case 0, 2:
	default:
		o = d
		t = aR
		goto e
	}
	gZ = ac & 255
	if gZ != 0 {
		goto eV
	}
	cu = aS
eW:
	if aS != 6 {
		goto ai
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	qj = int32(*(*int8)(unsafe.Add(a, uint32(cv)+16)))
	if 57 < qj {
		goto ai
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ad = 0
	m.StepsLeft = b - 1
	ql = Fn11850(m, cv+16, qk, ad, ad, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		o = d
		t = aR
		goto e
	}
	cG = cu
	goto v
eV:
	if aS != gZ {
		o = d
		t = aR
		goto e
	}
	cu = ac
	goto eW
cD:
	g0 = aU
	goto cE
cF:
	g2 = 187
	goto cG
cI:
	aX = *(*int32)(unsafe.Add(a, uint32(aV+cq)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+2)))
	if qF == 2 {
		goto eX
	}
eY:
	if g6 == 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn10008(m, c+512, g6)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if g8 != 1 {
		goto e0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	switch qL - 2 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	}
e0:
	if g8&6 != 0 {
		goto e3
	}
	g9 = 18
e4:
	m.StepsLeft = b - 1
	aY = Fn9970(m, 0, g9, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+27)) = uint8(ha)
	if ha == 1 {
		goto e5
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	hb = qT
e6:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hb
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+25)))
	if qU != 1 {
		goto aj
	}
	qV = *(*int32)(unsafe.Add(a, _consts[10]))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+124))
	qX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hc = qW + qX<<4
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+9)))
	if qY == 0 {
		goto aj
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	qZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = qZ + 1
aj:
	m.StepsLeft = b - 1
	q0 = Fn10034(m, 44, c+544, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cD = q0
ak:
	*(*int32)(unsafe.Add(a, uint32(aV+cB))) = cD
	he = aW
e7:
	aV = aV + 4
	cC = cC + 1
	aW = he
	goto cH
eX:
	qG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = qG
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8809460, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto eY
eZ:
	g7 = 1
	if aW&g7 == 0 {
		he = g7
		goto e7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = qI
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8692060, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	qO = Fn10034(m, 44, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	cD = qO
	goto ak
e1:
	m.StepsLeft = b - 1
	qM = Fn10034(m, 43, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	cD = qM
	goto ak
e3:
	g9 = 48
	goto e4
e5:
	m.StepsLeft = b - 1
	qR = Fn9972(m, c+552)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	hb = qR
	goto e6
cK:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ+cq)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if a0 != 0 {
		goto e8
	}
	hm = *(*int32)(unsafe.Add(a, _consts[10]))
	ri = *(*int32)(unsafe.Add(a, uint32(hm)+68))
	hn = ri + hg*28
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+24)))
	if rj == 42 {
		goto e9
	}
	ho = 8
fa:
	rk = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	*(*int32)(unsafe.Add(a, uint32(hn+ho))) = rk
	if o == 0 {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, _consts[10]))
	rl = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	rm = *(*int32)(unsafe.Add(a, uint32(hp)+64))
	*(*int32)(unsafe.Add(a, uint32(rl+t*28)+16)) = rm
q:
	m.StepsLeft = b - 1
	Fn9997(m, q4)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	aZ = aZ + 4
	cE = cE + 1
	goto cJ
e8:
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ+cB)))
	hi = *(*int32)(unsafe.Add(a, _consts[10]))
	q6 = *(*int32)(unsafe.Add(a, uint32(hi)+68))
	hj = q6 + q5*28
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+24)))
	if q7 == 42 {
		goto fb
	}
	hk = 8
fc:
	q8 = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	*(*int32)(unsafe.Add(a, uint32(hj+hk))) = q8
	if o == 0 {
		goto q
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ra
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = hl
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if rb == hl {
		goto fd
	}
	rf = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rg = Fn11469(m, o, rf, c+512)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto q
fb:
	hk = 4
	goto fc
fd:
	rc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rd = Fn11482(m, o, rc, c+512)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	goto q
e9:
	ho = 4
	goto fa
cL:
	hs = 4
	goto cM
cN:
	hw = 0
	m.StepsLeft = b - 1
	ry = Fn9970(m, hw, 70, c+568, hw)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ry)+16)) = 2
	goto l
cw:
	hz = 9104388
	goto cx
cy:
	hA = 8642905
	goto cz
ct:
	hB = 8642905
	goto cu
cq:
	hC = 8642905
	goto cr
co:
	hD = 8642905
	goto cp
fe:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8708235, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if rZ&1 != 0 {
		goto fe
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	r2 = Fn11997(m, h)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = r3
	goto ce
L:
	hP = 0
	goto cg
ch:
	r8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hQ = 0
	m.StepsLeft = b - 1
	r9 = Fn10121(m, h+16, r8, rX, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto ci
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = v
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8716765, c+480)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8438370, 0)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8495591, 0)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if hS == 0 {
		cV = d
		goto al
	}
	v = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if sp == 9 {
		goto fh
	}
fi:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ss&64 != 0 {
		cV = v
		goto al
	}
	st = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = st + 1
	cV = v
al:
	*(*int32)(unsafe.Add(a, _consts[16])) = cV
	m.StepsLeft = b - 1
	Fn9938(m)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(sv)
	if ae == 0 {
		goto b
	}
	sw = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(sw)
	m.StepsLeft = b - 1
	Fn9995(m, ae)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9937(m)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto b
fj:
	if A != 0 {
		goto fk
	}
	hU = 1
fl:
	if hU != 0 {
		goto fm
	}
fn:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if sm&64 != 0 {
		goto k
	}
	sn = *(*int32)(unsafe.Add(a, uint32(A)))
	hX = sn - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	if hX != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9527(m, A)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto k
b7:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	hT = 0
	if base.B2i32(A == hT)|base.B2i32(ae == hT) != 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8495591, 0)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	si = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if si&1 == 0 {
		goto k
	}
	goto ca
fk:
	hU = ae
	goto fl
fm:
	hV = *(*int32)(unsafe.Add(a, _consts[29]))
	sk = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = -1
	cM = sk
	cN = hV + 12
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		cP = hW
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if l0 == cO {
		goto fp
	}
	if cO == 0 {
		goto fq
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if sl != 538 {
		cP = hW
		goto w
	}
fq:
	cM = cM - 1
	cN = cN + 4
	goto fo
fr:
	if cP == -1 {
		goto fg
	}
	if A == 0 {
		goto k
	}
	goto fn
w:
	goto fr
fp:
	cP = 0
	goto w
fh:
	hY = v + 16
	hZ = 8753601
	if hY == hZ {
		goto fs
	}
	cQ = hY
	cR = hZ
	cS = 9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS == 0 {
		goto fu
	}
	cT = 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(sr)+uint32(_consts[22]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+uint32(_consts[22]))))
	if h0 == h1 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto ft
	}
	cU = h0 - h1
am:
	if cU == 0 {
		goto ff
	}
	goto fi
fs:
	cU = 0
	goto am
fu:
	cU = 0
	goto am
b6:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8749345, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = B
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8692630, c+448)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = q
	m.StepsLeft = b - 1
	Fn12108(m, 64, 9038582, c+464)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if sC == 146 {
		goto fw
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(h3)
	m.StepsLeft = b - 1
	Fn9978(m, c+552, a3+12, h3)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h4&-2 == 4 {
		goto fx
	}
fy:
	m.StepsLeft = b - 1
	sS = Fn9999(m, q)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	B = m.T0[sU].(func(*base.Module, int32) int32)(m, sS)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c1 == 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if h5 == 0 {
		goto fz
	}
	c2 = h5
fA:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3+(sY|c2)<<2)))
	if h6 == -1 {
		goto ao
	}
	c4 = h6 + c3
	h7 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if h7 == q {
		c6 = c4
		goto ap
	}
	a4 = c4
	a5 = h7
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if base.B2i32(a5 == 0)|base.B2i32(sZ != c2) != 0 {
		goto aq
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h8 != s0 {
		goto aq
	}
	m.StepsLeft = b - 1
	s1 = Fn26274(m, a5+16, q+16, h8)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		c6 = a4
		goto ap
	}
aq:
	h9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if h9 == -1 {
		goto ao
	}
	c5 = h9 + c3
	ia = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if ia != q {
		a4 = c5
		a5 = ia
		goto fB
	}
	c6 = c5
ap:
	c7 = c6
fC:
	if c7 == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == B {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c9 != s2 {
		goto an
	}
	ib = 16
	da = 0
	if c9 == da {
		de = da
		goto ar
	}
	db = c8 + ib
	dc = B + ib
	ic = c9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if id == ie {
		goto fE
	}
	de = id - ie
ar:
	if de != 0 {
		goto an
	}
x:
	m.StepsLeft = b - 1
	Fn10000(m, B, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = B
	s4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if s5&64 != 0 {
		goto fF
	}
	ih = 262
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ih
	m.StepsLeft = b - 1
	s6 = Fn9970(m, 0, 143, c+568, c+544)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	ii = s6
	ij = cY
fH:
	cW = cW + 1
	cX = ii
	cY = ij
	cZ = cZ + 4
	goto b4
fw:
	ii = cX
	ij = a3
	goto fH
fx:
	r = q + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h4 == 4 {
		goto fI
	}
	ag = 0
	if L|32 != 102 {
		s = ag
		goto c
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sN|32 != 97 {
		s = ag
		goto c
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sO|32 != 108 {
		s = ag
		goto c
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sP|32 != 115 {
		s = ag
		goto c
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if sQ|32 != 101 {
		s = ag
		goto c
	}
	sR = *(*int32)(unsafe.Add(a, _consts[32]))
	s = sR
c:
	c0 = s
as:
	if c0 != 0 {
		goto fv
	}
	goto fy
fI:
	af = 0
	if L != 78 {
		goto fJ
	}
fK:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sF|32 != 117 {
		goto y
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sG|32 != 108 {
		goto y
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sH|32 != 108 {
		goto y
	}
	sI = *(*int32)(unsafe.Add(a, _consts[33]))
	c0 = sI
	goto as
at:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sJ|32 != 114 {
		s = af
		goto c
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sK|32 != 117 {
		s = af
		goto c
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sL|32 != 101 {
		s = af
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, _consts[34]))
	c0 = sM
	goto as
fJ:
	if base.B2i32(L == 84)|base.B2i32(L == 116) != 0 {
		goto at
	}
	if L != 110 {
		s = af
		goto c
	}
	goto fK
y:
	if L != 84 {
		s = af
		goto c
	}
	goto at
fz:
	m.StepsLeft = b - 1
	sW = Fn11997(m, q)
	a = m.M
	b = m.StepsLeft
	sX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c2 = sX
	goto fA
ao:
	c7 = 0
	goto fC
fE:
	dd = 1
	ig = ic - dd
	if ig != 0 {
		db = db + dd
		dc = dc + dd
		ic = ig
		goto fD
	}
	de = da
	goto ar
fF:
	ih = 6
	goto fG
b0:
	ip = 6
	goto b1
b2:
	is = ir
	goto b3
bT:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8519351, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8519407, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	t6 = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	t7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = t7
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = t6
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8859660, c+432)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iu = *(*int32)(unsafe.Add(a, uint32(dm)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if tD&1 != 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	tE = Fn10001(m, iu, 8715775)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tH = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iv = 3
	*(*int32)(unsafe.Add(a, uint32(tG+tH<<(uint(iv)%32)))) = tE
	tI = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tJ = *(*int32)(unsafe.Add(a, uint32(i)+276))
	tK = *(*int32)(unsafe.Add(a, uint32(tI+tJ<<(uint(iv)%32))))
	m.StepsLeft = b - 1
	tL = Fn11928(m, tK, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tO = *(*int32)(unsafe.Add(a, uint32(i)+276))
	*(*int32)(unsafe.Add(a, uint32(tN+tO<<3)+4)) = tL
	tP = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = tP + iw
	dm = dm + 4
	dn = dn + iw
	goto bO
bR:
	iy = 12
	tS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	a8 = Fn9575(m, tS<<2+iy)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10051(m, ix, a8)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iz
	a9 = iy
	iA = iz
	do = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iA) <= uint32(do) {
		iB = a8
		iC = 300
		goto bV
	}
	tV = *(*int32)(unsafe.Add(a, uint32(a9+O)))
	m.StepsLeft = b - 1
	tW = Fn10001(m, tV, 8715775)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8+a9))) = tW
	tY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a9 = a9 + 4
	iA = tY
	do = do + 1
	goto fM
bU:
	dq = 0
	goto J
bW:
	iG = 0
	goto bY
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = eE
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eE
	m.StepsLeft = b - 1
	uB = Fn9954(m, c+384, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	dx = c + 568
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+8)))
	if iX == 10 {
		goto fO
	}
	iZ = dx
	bc = iX
fP:
	if bc == 0 {
		goto fQ
	}
	if bc == 8 {
		goto fR
	}
	m.StepsLeft = b - 1
	uH = Fn9610(m, bc)
	a = m.M
	b = m.StepsLeft
	dy = uH
au:
	uI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = uI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = dy
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8860956, c+368)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	uz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = uz
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8509544, c+352)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = ar
	m.StepsLeft = b - 1
	uv = Fn9954(m, c+424, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = uv
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ux
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8861265, c+400)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	goto fS
bH:
	m.StepsLeft = b - 1
	Fn10003(m, c+568, iL)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ar
	iR = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	if iR&151552 != 0 {
		goto fT
	}
	iS = iR
	eE = ar
	goto bI
bK:
	yN = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = yN
	m.StepsLeft = b - 1
	uj = Fn10052(m, c+392, iT)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if uj == 0 {
		goto fN
	}
	goto bL
bM:
	up = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = up | 2048
	uq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uq&-16781313 | 16777216
	goto bN
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(dx)))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+16)))
	iZ = iY + 8
	bc = uD
	goto fP
fQ:
	dy = 8631125
	goto au
fR:
	uE = *(*int32)(unsafe.Add(a, uint32(iZ)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+16))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	dy = uG + 16
	goto au
fU:
	vG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = vG
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8399948, c+224)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	vE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vE
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8704798, c+208)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = R | 2
	kL = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kL
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = kL
	m.StepsLeft = b - 1
	vB = Fn9954(m, c+248, 0)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vB
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8680432, c+240)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	vz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = vz
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8857463, c+288)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = as
	m.StepsLeft = b - 1
	vv = Fn9954(m, c+328, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = vv
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vx
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8861310, c+304)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8514461, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8467878, 0)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8686629, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8636997, 0)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8686927, 0)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i1 = 36
	if Q&i1 == i1 {
		goto f3
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i0&1 != 0 {
		goto f4
	}
	i4 = Q
f5:
	i5 = g + 88
	dA = i3 + 12
	aj = i4
	dB = uK
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dA)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	e = Fn9943(m, uL+8)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	uN = Fn10053(m, g, e, ak)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = 75657680
	uQ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = e
	if ak == 0 {
		goto f7
	}
	if aj&64 == 0 {
		goto av
	}
	uT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = uT | 16
av:
	i7 = 0
	if dz == i7 {
		goto f8
	}
	m.StepsLeft = b - 1
	Fn10003(m, c+568, dz)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = as
	i8 = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if i8&151552 != 0 {
		goto fY
	}
	R = i8
	eF = as
f9:
	if i6 == 0 {
		dC = i7
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uV&64 != 0 {
		dC = al
		goto aw
	}
	uW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uW + 1
	dC = al
aw:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 == 0 {
		goto ga
	}
	dD = i9
gb:
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(dE+(uZ|dD)<<2)))
	if ja == -1 {
		goto ax
	}
	dF = ja + dE
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if jb == e {
		dH = dF
		goto ay
	}
	be = dF
	bf = jb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(u0 != dD) != 0 {
		goto az
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	u1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jc != u1 {
		goto az
	}
	m.StepsLeft = b - 1
	u2 = Fn26274(m, bf+16, e+16, jc)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		dH = be
		goto ay
	}
az:
	jd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jd == -1 {
		goto ax
	}
	dG = jd + dE
	je = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	if je != e {
		be = dG
		bf = je
		goto gc
	}
	dH = dG
ay:
	jf = dH
gd:
	if jf != 0 {
		goto fX
	}
	jg = bd + 12
	u3 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if u3 != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = base.B2i32(ak|R&33554431 == 0)
z:
	vh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uN != 0 {
		goto gf
	}
	jn = 0
gg:
	dK = int32(uint32(vh)>>9)&128 | jn | aj
	if dK&128 != 0 {
		goto gh
	}
gi:
	yQ = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = yQ
	m.StepsLeft = b - 1
	am = Fn9720(m, g, e, c+568, dK, dC, c+200)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	if ak != 0 {
		goto gj
	}
gk:
	if i2 == 0 {
		goto aA
	}
	jo = 0
	m.StepsLeft = b - 1
	Fn10002(m, am+16, i2, jo, 8, jo)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	vm = Fn9815(m, vl, 8748320, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto aA
	}
	vn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = vn | 268435456
aA:
	*(*int32)(unsafe.Add(a, _consts[35])) = uQ
	dA = dA + 4
	aj = dK
	dB = dB - 1
	goto f6
f4:
	if Q&32 != 0 {
		goto f2
	}
	if Q&6 != 0 {
		goto f1
	}
	if Q&64 != 0 {
		goto f0
	}
	i4 = Q | 64
	goto f5
f7:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if uR&1 != 0 {
		goto fZ
	}
	if aj&64 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8468181, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	R = 0
	eF = 0
	goto f9
ga:
	m.StepsLeft = b - 1
	uX = Fn11997(m, e)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dD = uY
	goto gb
ax:
	jf = 0
	goto gd
ge:
	jh = c + 568
	m.StepsLeft = b - 1
	Fn9978(m, jh, jg, 0)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if R&33554431 == 0 {
		goto z
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u5 == 11 {
		goto z
	}
	yP = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = yP
	m.StepsLeft = b - 1
	u6 = Fn10052(m, c+280, jh)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if u6 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eF
	m.StepsLeft = b - 1
	ji = Fn9954(m, c+272, 0)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if R&524288 == 0 {
		goto gl
	}
gm:
	dI = c + 568
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if jj == 10 {
		goto gn
	}
	jl = dI
	dJ = jj
gp:
	switch dJ {
	case 0:
		jm = 8631125
		goto aB
	default:
	case 2:
		goto gq
	case 3:
		goto gr
	case 8:
		goto gs
	}
	m.StepsLeft = b - 1
	ve = Fn9610(m, dJ)
	a = m.M
	b = m.StepsLeft
	bg = ve
A:
	vf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = vf
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bg
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8861137, c+256)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u9 == 1 {
		goto fW
	}
	goto gm
gn:
	jk = *(*int32)(unsafe.Add(a, uint32(dI)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+16)))
	jl = jk + 8
	dJ = va
	goto gp
aB:
	bg = jm
	goto A
gr:
	jm = 8679773
	goto aB
gq:
	bg = 8694171
	goto A
gs:
	vb = *(*int32)(unsafe.Add(a, uint32(jl)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+16))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	bg = vd + 16
	goto A
gf:
	jn = 512
	goto gg
gh:
	if R&33554431 == 0 {
		goto fV
	}
	if aj&16 != 0 {
		goto fU
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn10054(m, am, e, dz, ak)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto gk
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8683101, c+192)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = C
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8683055, c+176)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	C = Fn9943(m, vJ+8)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = S
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if vL&64 != 0 {
		goto gv
	}
	vM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = vM + 1
	jp = 262
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = jp
	m.StepsLeft = b - 1
	vN = Fn9755(m, c+568)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	dL = 1
	vP = *(*int32)(unsafe.Add(a, uint32(u)+148))
	vQ = *(*int32)(unsafe.Add(a, uint32(u)+140))
	jq = vQ<<(uint(dL)%32)&8 ^ 24
	jr = *(*int32)(unsafe.Add(a, uint32(u)+152))
	bh = vP + jq*(jr-dL)
	dM = jr
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		jt = dL
		goto aC
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if vR != 0 {
		goto gy
	}
gz:
	bh = bh + (0 - jq)
	dM = dM - 1
	goto gx
gv:
	jp = 6
	goto gw
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = jt
	m.StepsLeft = b - 1
	vW = Fn9755(m, c+544)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = C
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if vY&64 != 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = vZ + 1
	ju = 262
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ju
	m.StepsLeft = b - 1
	v0 = Fn9755(m, c+512)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(u)+308))
	if dN != 0 {
		goto gD
	}
	jx = jw
gE:
	if jx != 0 {
		goto gu
	}
	if dN != 0 {
		goto gF
	}
	jy = 1
gG:
	if jy == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	v2 = Fn9764(m, 1028, vN, vW, v0, dN)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v2
	jz = 0
	m.StepsLeft = b - 1
	Fn9978(m, c+488, c+540, jz)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if jA == 0 {
		dO = jz
		goto aD
	}
	an = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if v5&64 != 0 {
		dO = an
		goto aD
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v6 + 1
	dO = an
aD:
	m.StepsLeft = b - 1
	x = Fn9734(m, u, C, c+488, 1, dO)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v8 | 64
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	m.StepsLeft = b - 1
	Fn9779(m, v9)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB == 0 {
		goto b
	}
	jC = x + 20
	jD = 0
	m.StepsLeft = b - 1
	Fn10002(m, jC, jB, jD, 16, jD)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	wc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	wd = Fn9815(m, wc, 8785859, 10, 0)
	a = m.M
	b = m.StepsLeft
	if wd != 0 {
		goto gH
	}
gI:
	wf = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	wg = Fn9815(m, wf, 8748320, 8, 0)
	a = m.M
	b = m.StepsLeft
	if wg == 0 {
		goto b
	}
	wh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = wh | 268435456
	wi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = wi&-16781313 | 16777216
	goto b
aC:
	goto gA
gJ:
	vT = *(*int32)(unsafe.Add(a, uint32(js)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+20))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+8))
	jt = vV + 1
	goto aC
gy:
	js = *(*int32)(unsafe.Add(a, uint32(bh)))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(js)+12)))
	if vS&64 != 0 {
		goto gJ
	}
	goto gz
gB:
	ju = 6
	goto gC
gD:
	jx = jv
	goto gE
gF:
	jy = jw
	goto gG
gH:
	we = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = we | 2048
	goto gI
aE:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8680840, 0)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8734943, 0)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8438223, 0)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = y
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8635946, c+160)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(dP)))
	wp = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	y = *(*int32)(unsafe.Add(a, uint32(wp)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(wq))))
	if wr != 64 {
		goto gM
	}
	jH = dR + 12
	jI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if jI == 5 {
		goto gN
	}
	dX = jI
gO:
	if dX == 8 {
		goto gP
	}
	jU = dX
gQ:
	if jU == 12 {
		goto gR
	}
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = y
	m.StepsLeft = b - 1
	Fn12106(m, 128, 9038692, c+144)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
g:
	dP = dP + 4
	dQ = dQ + 1
	goto bC
gN:
	jJ = y + 16
	jK = 8501666
	if jJ == jK {
		goto gT
	}
	dS = jJ
	dT = jK
	dU = 5
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU == 0 {
		goto gV
	}
	dV = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(wt)+uint32(_consts[22]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ws)+uint32(_consts[22]))))
	if jL == jM {
		dS = dS + dV
		dT = dT + dV
		dU = dU - dV
		goto gU
	}
	dW = jL - jM
aF:
	if dW == 0 {
		goto gW
	}
	wD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dX = wD
	goto gO
gT:
	dW = 0
	goto aF
gV:
	dW = 0
	goto aF
gW:
	m.StepsLeft = b - 1
	Fn9978(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wv == 4 {
		goto gX
	}
	m.StepsLeft = b - 1
	wx = Fn11857(m, c+568, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	jN = wx
gY:
	*(*int32)(unsafe.Add(a, _consts[9])) = jN
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if wz == 0 {
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+568))
	wA = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = wA - 1
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	if jP != 0 {
		goto g
	}
	wB = *(*int32)(unsafe.Add(a, uint32(c)+568))
	m.StepsLeft = b - 1
	Fn12036(m, wB)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto g
gX:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+568))
	jN = ww
	goto gY
gZ:
	j0 = *(*int32)(unsafe.Add(a, _consts[29]))
	wN = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	j1 = -1
	ec = wN
	ed = j0 + 12
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		ef = j1
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if l0 == ee {
		goto g1
	}
	if ee == 0 {
		goto g2
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if wO != 538 {
		ef = j1
		goto B
	}
g2:
	ec = ec - 1
	ed = ed + 4
	goto g0
g3:
	jZ = *(*int32)(unsafe.Add(a, _consts[29]))
	wK = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	d8 = -1
	d9 = wK
	ea = jZ + 12
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		bi = d8
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if l0 == eb {
		goto g5
	}
	if eb == 0 {
		goto g6
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if wL != 538 {
		bi = d8
		goto r
	}
	d9 = d9 - 1
	ea = ea + 4
	goto g4
gP:
	jQ = y + 16
	jR = 8667713
	if jQ == jR {
		goto g7
	}
	dY = jQ
	dZ = jR
	d0 = 8
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d0 == 0 {
		goto g9
	}
	d1 = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(wF)+uint32(_consts[22]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+uint32(_consts[22]))))
	if jS == jT {
		dY = dY + d1
		dZ = dZ + d1
		d0 = d0 - d1
		goto g8
	}
	d2 = jS - jT
aG:
	if d2 == 0 {
		goto g3
	}
	wG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jU = wG
	goto gQ
g7:
	d2 = 0
	goto aG
g9:
	d2 = 0
	goto aG
gR:
	jV = y + 16
	jW = 8510249
	if jV == jW {
		goto ha
	}
	d3 = jV
	d4 = jW
	d5 = 12
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == 0 {
		goto hc
	}
	d6 = 1
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(wI)+uint32(_consts[22]))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+uint32(_consts[22]))))
	if jX == jY {
		d3 = d3 + d6
		d4 = d4 + d6
		d5 = d5 - d6
		goto hb
	}
	d7 = jX - jY
aH:
	if d7 == 0 {
		goto gZ
	}
	goto gS
ha:
	d7 = 0
	goto aH
hc:
	d7 = 0
	goto aH
hd:
	if bi != -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8438295, 0)
	a = m.M
	b = m.StepsLeft
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
he:
	goto hd
r:
	goto he
g5:
	bi = 0
	goto r
g6:
	bi = d8
	goto r
hf:
	if ef == -1 {
		goto gL
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if wP != 0 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn9978(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wR != 4 {
		goto aE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	if 2 <= uint32(j2) {
		goto aE
	}
	if j2 != 1 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[10]))
	wS = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = wS | -2147483648
	goto g
B:
	goto hf
g1:
	ef = 0
	goto B
bj:
	ej = *(*int32)(unsafe.Add(a, _consts[10]))
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if kb&32768 == 0 {
		goto hg
	}
	ek = ej
hh:
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	*(*int32)(unsafe.Add(a, uint32(ek)+44)) = el + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = el
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = E
	xg = 674
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(xg)
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = el
	m.StepsLeft = b - 1
	xh = Fn11977(m, 75657536, c+568)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	goto bk
hg:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = kb | 32768
	xf = *(*int32)(unsafe.Add(a, _consts[10]))
	ek = xf
	goto hh
bl:
	m.StepsLeft = b - 1
	xl = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = xl
	goto bm
hi:
	if ao != 0 {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[11])) = j4
	m.StepsLeft = b - 1
	Fn9527(m, bj)
	a = m.M
	b = m.StepsLeft
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	goto b
bn:
	en = 0
	eo = bj
	kc = em
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kc) <= uint32(en) {
		goto hi
	}
	xn = *(*int32)(unsafe.Add(a, uint32(eo)))
	kd = *(*int32)(unsafe.Add(a, _consts[10]))
	xo = *(*int32)(unsafe.Add(a, uint32(kd)+68))
	ke = xo + xn*28
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+24)))
	if xp == 42 {
		goto hm
	}
	kf = 8
hn:
	xq = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	*(*int32)(unsafe.Add(a, uint32(ke+kf))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	en = en + 1
	eo = eo + 4
	kc = xr
	goto hl
hm:
	kf = 4
	goto hn
bo:
	m.StepsLeft = b - 1
	xt = Fn9943(m, kh+8)
	a = m.M
	b = m.StepsLeft
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	xv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	U = xt
	ep = xv
	goto bp
ho:
	m.StepsLeft = b - 1
	Fn9527(m, eq)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9997(m, xs)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	if aq == ep {
		T = aq
		goto G
	}
	m.StepsLeft = b - 1
	x2 = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj+aq<<2))) = x2
	kz = *(*int32)(unsafe.Add(a, _consts[10]))
	x4 = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	x5 = *(*int32)(unsafe.Add(a, uint32(kz)+64))
	*(*int32)(unsafe.Add(a, uint32(x4+ki*28)+8)) = x5
	T = aq
	goto G
br:
	es = 0
	et = eq
	kj = bn
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kj-1) <= uint32(es) {
		goto ho
	}
	xz = *(*int32)(unsafe.Add(a, uint32(et)))
	kk = *(*int32)(unsafe.Add(a, _consts[10]))
	xA = *(*int32)(unsafe.Add(a, uint32(kk)+68))
	kl = xA + xz*28
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+24)))
	if xB == 42 {
		goto hq
	}
	km = 8
hr:
	xC = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	*(*int32)(unsafe.Add(a, uint32(kl+km))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	es = es + 1
	et = et + 4
	kj = xD
	goto hp
hq:
	km = 4
	goto hr
bs:
	kn = 0
	goto bt
bu:
	xI = *(*int32)(unsafe.Add(a, uint32(ko)+100))
	*(*int32)(unsafe.Add(a, uint32(xI+E<<4)+4)) = eu
	goto bv
bw:
	xP = *(*int32)(unsafe.Add(a, _consts[27]))
	ew = *(*int32)(unsafe.Add(a, uint32(xP)+88))
	if U == ew {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)+12))
	xQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if ex == xQ {
		goto hs
	}
ht:
	xR = 8
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xR)
	m.StepsLeft = b - 1
	xS = Fn10013(m, U)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	kx = xS
	goto bx
hs:
	ey = 0
	if ex == ey {
		eC = ey
		goto aI
	}
	ez = U + 16
	eA = ew + 16
	kt = ex
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if ku == kv {
		goto hv
	}
	eC = ku - kv
aI:
	if eC == 0 {
		goto E
	}
	goto ht
hv:
	eB = 1
	kw = kt - eB
	if kw != 0 {
		ez = ez + eB
		eA = eA + eB
		kt = kw
		goto hu
	}
	eC = ey
	goto aI
by:
	xV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = xV | 1
	goto bz
bA:
	m.StepsLeft = b - 1
	xW = Fn10032(m, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm+eq))) = xW
	ky = *(*int32)(unsafe.Add(a, _consts[10]))
	xY = *(*int32)(unsafe.Add(a, uint32(ky)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(ky)+64))
	*(*int32)(unsafe.Add(a, uint32(xY+eu*28)+8)) = xZ
	goto bB
hj:
	x6 = *(*int32)(unsafe.Add(a, _consts[10]))
	kA = *(*int32)(unsafe.Add(a, uint32(x6)+64))
	x7 = 75657536
	x8 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = x8 - 1
	x9 = 671
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(x9)
	ya = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ya
	m.StepsLeft = b - 1
	yb = Fn11977(m, 75657536, c+568)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = yd
	m.StepsLeft = b - 1
	bp = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = 2
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(yf)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = E
	yg = 162
	*(*uint8)(unsafe.Add(a, uint32(bp)+24)) = uint8(yg)
	yh = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = yh
	m.StepsLeft = b - 1
	yi = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = 42
	*(*uint8)(unsafe.Add(a, uint32(yi)+24)) = uint8(yk)
	yl = 75657689
	ym = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	yn = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(yn)
	m.StepsLeft = b - 1
	Fn9997(m, ao)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(ym)
	kB = E << 4
	yp = 75657564
	yq = *(*int32)(unsafe.Add(a, _consts[10]))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+100))
	*(*int32)(unsafe.Add(a, uint32(kB+yr)+8)) = kA + 2
	kC = *(*int32)(unsafe.Add(a, _consts[10]))
	ys = *(*int32)(unsafe.Add(a, uint32(kC)+100))
	yt = *(*int32)(unsafe.Add(a, uint32(kC)+64))
	*(*int32)(unsafe.Add(a, uint32(kB+ys)+12)) = yt
	m.StepsLeft = b - 1
	eD = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = 675
	*(*uint16)(unsafe.Add(a, uint32(eD)+24)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = yw
	kD = *(*int32)(unsafe.Add(a, _consts[10]))
	yx = *(*int32)(unsafe.Add(a, uint32(kD)+68))
	kE = yx + (kA+1)*28
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+24)))
	if yy == 42 {
		goto hw
	}
	kF = 8
hx:
	yz = *(*int32)(unsafe.Add(a, uint32(kD)+64))
	*(*int32)(unsafe.Add(a, uint32(kE+kF))) = yz
	*(*int32)(unsafe.Add(a, _consts[12])) = w1
	yA = 75657536
	yB = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = yB - 1
	goto hk
hw:
	kF = 4
	goto hx
bg:
	yE = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE+kI*28-4))))
	if yF == 105 {
		goto f
	}
	goto D
	goto D
}
func Fn13105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, n9, d, oa, ob, ah, gF, bA, oc, c8, od, gG, oe, bB, gH, gI int32
	var gJ, of, gK, og, oh, a3, gL, e, c, c9, bC, gM, gN, oi, ai, oj int32
	var ok, ol, gO, om, aj, on, gP, gQ, oo, op, da, oq, gR, gS, bD, or int32
	var ak, os, ot, ou, gT, gU, aQ, ov, gV, bE, gW, db, gX, dc, gY, dd int32
	var H, bF, de, gZ, df, g0, g1, g2, a4, g3, bG, g4, dg, g5, dh, g6 int32
	var a5, aR, g7, ow, bH, a6, ox, g8, g9, ha, o, di, dj, oy, hb, hc int32
	var dk, oz, k, oA, dl, oB, dm, hd, he, hf, dn, hg, do, oC, hh, hi int32
	var p, dp, hj, hk, hl, dq, hm, hn, ho, oD, bI, hp, bJ, dr, oE, hq int32
	var hr, hs, ds, oF, ht, oG, oH, hu, aA, I, bK, oI, oJ, oK, hv, oL int32
	var hw, hx, hy, oM, oN, dt, hz, hA, hB, hC, du, hD, oO, dv, J, dw int32
	var oP, dx, oQ, dy, hE, oR, s, hF, K, u, hG, hH, oS, hI, hJ, oT int32
	var dz, hK, hL, hM, hN, oU, hO, hP, oV, hQ, hR, hS, hT, dA, hU, hV int32
	var hW, hX, oW, z, aS, hY, dB, dC, hZ, oX, aT, dD, bL, h0, A, h1 int32
	var h2, oY, oZ, o0, o1, o2, o3, o4, h3, bM, bN, h4, h5, dE, h6, o5 int32
	var o6, al, o7, o8, am, o9, pa, pb, dF, pc, h7, a7, a8, aU, h8, h9 int32
	var dG, bO, dH, dI, ia, dJ, ib, ic, a9, pd, an, pe, pf, pg, D, ph int32
	var id, ie, ig, dK, pi, E, ih, ii, ij, ik, il, pj, dL, aB, dM, im int32
	var in, io, ip, pk, dN, L, dO, iq, ir, is, it, iu, pl, ao, pm, pn int32
	var po, pp, pq, pr, iv, ps, ap, pt, ba, iw, ix, iy, iz, bP, iA, pu int32
	var pv, pw, dP, bQ, dQ, iB, iC, iD, iE, px, iF, py, pz, l, pA, v int32
	var aV, bb, N, O, bR, iG, dR, pB, pC, bS, dS, iH, iI, dT, iJ, iK int32
	var iL, iM, iN, iO, iP, dU, dV, t, dW, bT, dX, iQ, iR, dY, iS, iT int32
	var iU, iV, iW, dZ, d0, d1, d2, d3, aC, pD, iX, iY, d4, iZ, d5, i0 int32
	var d6, i1, aD, aE, aF, i2, d7, i3, i4, pE, pF, bc, d8, bU, bd, i5 int32
	var i6, pG, d9, ea, i7, eb, i8, i9, ja, jb, be, jc, pH, ec, jd, ed int32
	var pI, je, bV, jf, pJ, aG, pK, pL, pM, jg, ee, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, bW, bX, ef, jh, ji, pV, pW, eg, jj, eh, jk, jl, pX int32
	var bY, ei, jm, jn, pY, pZ, ej, jo, ek, jp, jq, p0, bZ, el, jr, em int32
	var js, jt, p1, p2, en, ju, eo, jv, jw, p3, b0, p4, p5, jx, p6, p7 int32
	var p8, p9, jy, qa, qb, qc, qd, jz, qe, qf, qg, qh, ep, jA, eq, jB int32
	var jC, qi, qj, er, jD, es, jE, jF, qk, b1, ql, qm, jG, qn, qo, qp int32
	var qq, jH, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, aq, qB, qC, qD int32
	var qE, qF, qG, ar, b2, aW, jI, b3, aX, jJ, jK, et, qH, eu, ev, b4 int32
	var jL, bf, jM, jN, jO, jP, ew, jQ, ex, bg, ey, ez, bh, eA, eB, jR int32
	var eC, eD, eE, qI, F, qJ, qK, b5, qL, b6, qM, qN, qO, jS, eF, b7 int32
	var eG, jT, aY, jU, eH, bi, eI, jV, jW, qP, aZ, jX, jY, jZ, b8, w int32
	var j0, qQ, eJ, eK, j1, j2, qR, b9, j3, qS, G, qT, bj, qU, ca, qV int32
	var qW, qX, j4, eL, j5, j6, qY, cb, j7, j8, aH, j9, ka, qZ, kb, kc int32
	var q0, kd, ke, q1, kf, kg, q2, eM, kh, q3, eN, q4, ki, eO, cc, bk int32
	var q5, kj, eP, eQ, q6, kk, kl, km, q7, q8, q9, ra, kn, cd, rb, as int32
	var rc, rd, re, bl, rf, ko, eR, bm, rg, kp, kq, eS, kr, eT, ks, kt int32
	var eU, eV, ku, ce, rh, kv, kw, kx, ri, eW, ky, rj, rk, rl, bn, cf int32
	var kz, kA, rm, rn, kB, ro, rp, kC, a0, a1, cg, kD, kE, eX, kF, rq int32
	var eY, rr, eZ, e0, kG, rs, ch, kH, kI, rt, P, ru, rv, rw, kJ, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, kK, rG, rH, kL, kM, kN, rI, bo int32
	var rJ, at, kO, kP, kQ, rK, kR, kS, kT, rL, e1, rM, rN, kU, kV, kW int32
	var rO, kX, kY, kZ, rP, e2, e3, k0, rQ, rR, rS, k1, rT, k2, k3, k4 int32
	var rU, k5, e4, k6, rV, au, rW, rX, rY, rZ, e5, r0, k7, r1, r2, r3 int32
	var r4, r5, r6, k8, e6, k9, r7, av, r8, r9, sa, sb, sc, e7, sd, se int32
	var sf, sg, sh, si, sj, e8, la, lb, lc, sk, aw, sl, sm, sn, bp, so int32
	var ld, e9, bq, sp, le, lf, fa, lg, fb, lh, li, fc, fd, br, sq, sr int32
	var fe, ss, ci, lj, st, su, sv, sw, sx, lk, sy, sz, cj, bs, ff, sA int32
	var Q, sB, sC, sD, sE, sF, ll, sG, sH, fg, sI, sJ, ck, sK, sL, lm int32
	var ln, sM, sN, r, sO, lo, fh, fi, lp, lq, sP, cl, lr, ls, cm, lt int32
	var sQ, sR, lu, lv, sS, sT, n, sU, cn, co, lw, lx, fj, ly, fk, cp int32
	var fl, lz, fm, lA, fn, bt, lB, lC, sV, lD, lE, fo, lF, lG, lH, fp int32
	var fq, lI, lJ, sW, lK, lL, sX, sY, q, sZ, s0, s1, s2, s3, s4, s5 int32
	var fr, lM, aI, R, cq, s6, s7, s8, lN, s9, lO, lP, lQ, ta, tb, fs int32
	var lR, lS, lT, lU, ft, lV, tc, fu, S, fv, td, fw, te, tf, bu, lW int32
	var cr, lX, f, tg, fx, lY, fy, fz, lZ, l7, cs, ct, l8, th, l9, ma int32
	var mb, cu, bv, fA, mc, ti, md, aJ, T, cv, tj, tk, tl, me, tm, mf int32
	var mg, mh, tn, to, fB, mi, mj, mk, ml, fC, mm, tp, fD, U, fE, fF int32
	var fG, tq, tr, ax, fH, mn, mo, mp, ts, fI, bw, fJ, mq, tt, mr, aK int32
	var V, cw, tu, tv, tw, ms, tx, mt, mu, mv, ty, tz, fK, mw, mx, my int32
	var mz, fL, mA, tA, fM, W, fN, fO, fP, tB, tC, fQ, fR, fS, mB, fT int32
	var mC, mD, mE, tD, cx, cy, mF, fU, mG, fV, tE, tF, mH, tG, tH, cz int32
	var bx, fW, mI, tI, mJ, aL, X, cA, tJ, tK, tL, mK, tM, mL, mM, mN int32
	var tN, tO, fX, mO, mP, mQ, mR, fY, mS, tP, fZ, Y, f0, f1, f2, tQ int32
	var tR, f3, f4, x, mT, y, mU, mV, tS, mW, mX, tT, f5, mY, mZ, m0 int32
	var m1, tU, m2, m3, tV, m4, m5, m6, m7, f6, m8, m9, na, nb, tW, B int32
	var a2, f7, f8, nc, aM, Z, cB, tX, tY, tZ, nd, t0, ne, nf, ng, t1 int32
	var t2, f9, nh, ni, nj, nk, ga, nl, t3, gb, aa, gc, t4, gd, ge, gf int32
	var nm, nn, no, cC, by, gg, np, gh, t5, t6, nq, t7, t8, nr, ns, t9 int32
	var ua, gi, nt, nu, aN, ab, cD, ub, uc, ud, nv, ue, nw, nx, ny, uf int32
	var ug, gj, nz, nA, nB, nC, gk, nD, uh, gl, ac, gm, ui, gn, uj, nE int32
	var gp, uk, ay, nF, aO, ad, cE, ul, um, un, nG, uo, nH, nI, nJ, up int32
	var uq, gq, nK, nL, nM, nN, gr, nO, ur, gs, ae, gt, us, gu, ut, af int32
	var nP, uu, uv, g, uw, ux, aP, cF, gv, nQ, uy, uz, C, uA, nR, cG int32
	var nS, cH, nT, uB, gw, uC, uD, h, nU, uE, uF, nV, nW, uG, uH, i int32
	var gx, uI, uJ, j, uK, uL, ag int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, gy, uM, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, gz, c1, c2, c3, c4, c5 int64
	var gA, nX, nY, nZ, gB, c6, bz, n0, n1, n2, n3, gC, n4, uN, uO, uP float64
	var uQ, uR, uS, gD, n5, n6, n7, gE, c7, n8, uT float64
	_, _, _, _ = pL, r1, r5, uG
	az = 0
	n9 = m.G0
	d = n9 - 112
	m.G0 = d
	m.StepsLeft = b - 1
	oa = Fn13091(m)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if base.B2i32(l0 == az)|base.B2i32(oa < 0) != 0 {
		goto J
	}
	if l2 != 0 {
		goto bb
	}
bc:
	if l1 != 0 {
		goto bd
	}
	ah = 9104388
be:
	if l4 != 0 {
		e = ah
		c = az
		goto K
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch gF - 1 {
	case 0:
		e = ah
		c = az
		goto K
	case 1:
		goto bf
	default:
	}
	if 2 <= uint32(gF-45) {
		goto bg
	}
	e = ah
	c = az
K:
	c9 = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch bC {
	case 0:
		j = c
		goto f
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4, 5, 6, 7, 8, 9, 10, 11:
		goto bk
	case 12:
		goto bl
	case 13, 14:
		goto bm
	case 15:
		goto bn
	case 16:
		goto bo
	case 17:
		goto bp
	case 18:
		goto bq
	case 19:
		goto br
	case 20:
		goto bs
	case 21:
		goto bt
	case 22:
		goto bu
	case 23:
		goto bv
	case 24:
		goto bw
	case 25:
		goto bx
	case 26:
		goto by
	case 27:
		goto bz
	case 28:
		goto bA
	case 29:
		goto bB
	case 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42:
		goto bC
	case 43:
		goto bD
	case 44:
		goto bE
	case 45, 46:
		goto bF
	default:
		g = c9
	}
c:
	if c == 0 {
		ag = g
		goto l
	}
	uw = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[uw].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	ag = g
l:
	m.G0 = d + 112
	m.StepsLeft = b
	return ag
J:
	ag = -1
	goto l
a:
	m.StepsLeft = b
	return 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto bc
bd:
	ah = l1
	goto be
L:
	if a3 != 0 {
		goto bG
	}
	gL = ah
bH:
	e = gL
	c = a3
	goto K
ac:
	a3 = 0
	goto L
bg:
	m.StepsLeft = b - 1
	og = Fn13103(m, ah)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	a3 = og
	goto L
bf:
	bA = az
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bA))))
	switch oc {
	case 0:
		goto ac
	default:
	case 9, 10, 13:
		goto bJ
	}
	bA = bA + 1
	goto bI
bJ:
	m.StepsLeft = b - 1
	c8 = Fn12620(m, ah)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if c8 == 0 {
		goto ac
	}
	gG = bA + c8
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	bB = gG + 1
	gH = oe
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = gH & 255
	gJ = 0
	if base.B2i32(13 < uint32(gI))|base.B2i32(int32(1)<<(uint(gI)%32)&9728 == gJ) == gJ {
		goto bL
	}
bM:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if gK != 0 {
		bB = bB + 1
		gH = gK
		goto bK
	}
	a3 = c8
	goto L
bL:
	of = 32
	*(*uint8)(unsafe.Add(a, uint32(bB-1))) = uint8(of)
	goto bM
bG:
	gL = a3
	goto bH
f:
	if j == 0 {
		goto J
	}
	uK = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[uK].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	goto J
e:
	gx = 0
	if i == gx {
		ag = gx
		goto l
	}
	uI = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[uI].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	ag = gx
	goto l
bN:
	if aP != 0 {
		goto bO
	}
	nV = 8996977
bP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if a4 != 0 {
		goto bQ
	}
	nW = 8996977
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nW
	m.StepsLeft = b - 1
	uG = Fn26252(m, gw, nT, 8520748, d)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	i = c
	goto e
d:
	nU = 1
	if h == 0 {
		ag = nU
		goto l
	}
	uE = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[uE].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	ag = nU
	goto l
C:
	gv = aR + 1
	nQ = g7
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch nQ & 255 {
	case 0:
		goto bT
	default:
		h = c
		goto d
	case 9, 10, 13, 32:
		goto bU
	}
bV:
	aP = a5
	cF = aR
	goto C
b:
	m.StepsLeft = b - 1
	Fn13100(m, k)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	g = 1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != bC {
		goto bW
	}
	nP = 0
bX:
	if nP != 0 {
		goto b
	}
	if l2 != 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn13100(m, k)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	g = 0
	goto c
ad:
	af = 5
	goto m
ae:
	ay = k + 8
	nF = d + 96
	aO = 1
	ad = *(*int32)(unsafe.Add(a, uint32(nF)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch cE - 43 {
	case 0, 2:
		goto bZ
	case 1:
		ae = aO
		goto n
	default:
	}
	if cE != 90 {
		goto b0
	}
	un = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	nG = 1
	uo = un&57344 | nG
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(uo)
	gs = ad + nG
af:
	*(*int32)(unsafe.Add(a, uint32(nF))) = gs
	ae = 0
n:
	gt = ae
ag:
	if gt != 0 {
		goto b
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gu = us
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	switch ut {
	case 0:
		goto ad
	default:
		goto b
	case 9, 10, 13, 32:
		goto b2
	}
ah:
	nt = gi & 255
	switch nt {
	case 0, 43, 45:
		goto b3
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto b4
	default:
	}
	if nt != 90 {
		goto b
	}
b3:
	nu = d + 96
	aN = 1
	ab = *(*int32)(unsafe.Add(a, uint32(nu)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch cD - 43 {
	case 0, 2:
		goto b5
	case 1:
		ac = aN
		goto o
	default:
	}
	if cD != 90 {
		goto b6
	}
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	nv = 1
	ue = ud&57344 | nv
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ue)
	gl = ab + nv
ai:
	*(*int32)(unsafe.Add(a, uint32(nu))) = gl
	ac = 0
o:
	gm = ac
aj:
	if gm != 0 {
		goto b
	}
	ui = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gn = ui
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	switch uj {
	case 0:
		goto ak
	default:
		goto b
	case 9, 10, 13, 32:
		goto b8
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dp
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	gi = ua
	goto ah
M:
	if fH&255 != 45 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ax + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if uint32((mn-58)&255) < 246 {
		goto b
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if uint32((mo-58)&255) < 246 {
		goto b
	}
	mp = mn*10 + mo
	if 11 < uint32(mp-529) {
		goto b
	}
	ts = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = mp + ts&-16 - 528
	fI = ax + 3
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fI
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+3)))
	switch bw {
	case 0, 43, 45:
		goto b9
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		fQ = fI
		fR = bw
		goto N
	case 9, 10, 13, 32:
		goto ca
	default:
	}
	if bw != 90 {
		fQ = fI
		fR = bw
		goto N
	}
b9:
	mr = d + 96
	aK = 1
	V = *(*int32)(unsafe.Add(a, uint32(mr)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch cw - 43 {
	case 0, 2:
		goto cb
	case 1:
		W = aK
		goto p
	default:
	}
	if cw != 90 {
		goto cc
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ms = 1
	tx = tw&57344 | ms
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tx)
	fM = V + ms
al:
	*(*int32)(unsafe.Add(a, uint32(mr))) = fM
	W = 0
p:
	fN = W
am:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fN != 0 {
		goto cd
	}
	fP = fO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	switch tB {
	case 0:
		goto an
	default:
		goto b
	case 9, 10, 13, 32:
		goto cf
	}
cg:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	ax = fF
	fH = tr
	goto M
ao:
	af = 8
	goto m
ap:
	md = d + 96
	aJ = 1
	T = *(*int32)(unsafe.Add(a, uint32(md)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch cv - 43 {
	case 0, 2:
		goto ch
	case 1:
		U = aJ
		goto q
	default:
	}
	if cv != 90 {
		goto ci
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	me = 1
	tm = tl&57344 | me
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tm)
	fD = T + me
aq:
	*(*int32)(unsafe.Add(a, uint32(md))) = fD
	U = 0
q:
	fE = U
ar:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fE != 0 {
		goto cg
	}
	fG = fF
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	switch tq {
	case 0:
		goto ao
	default:
		goto b
	case 9, 10, 13, 32:
		goto ck
	}
as:
	af = 4
	goto m
at:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	if 245 < uint32((bu-58)&255) {
		goto au
	}
	switch bu&255 - 43 {
	case 0, 2:
		goto au
	default:
		goto b
	}
x:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bu = tf
	goto at
av:
	lM = d + 96
	aI = 1
	R = *(*int32)(unsafe.Add(a, uint32(lM)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch cq - 43 {
	case 0, 2:
		goto cl
	case 1:
		S = aI
		goto r
	default:
	}
	if cq != 90 {
		goto cm
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	lN = 1
	s9 = s8&57344 | lN
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(s9)
	fu = R + lN
aw:
	*(*int32)(unsafe.Add(a, uint32(lM))) = fu
	S = 0
r:
	fv = S
ax:
	if fv != 0 {
		goto x
	}
	td = *(*int32)(unsafe.Add(a, uint32(d)+96))
	fw = td
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	switch te {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
		goto co
	}
cp:
	if bL == 78 {
		goto cq
	}
	lo = 1
	fh = dD + lo
	if bL != 45 {
		cl = dD
		lr = fh
		ls = bL
		cm = 0
		goto cr
	}
	fi = fh
	lp = fh
	lq = lo
cs:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	cl = fi
	lr = lp
	ls = sP
	cm = lq
cr:
	lt = ls & 255
	if lt != 73 {
		goto O
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	if sQ != 78 {
		goto O
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
	if sR != 70 {
		goto O
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+3)))
	if lu != 0 {
		goto ct
	}
	lv = 4
cu:
	if base.B2i32(l2 == 0)|lu != 0 {
		fr = lv
		goto P
	}
	sS = *(*int32)(unsafe.Add(a, _consts[37]))
	sT = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	n = m.T0[sT].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	if l0 == sS {
		goto cv
	}
	if n == 0 {
		j = c
		goto f
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(n))) = 14
	if cm != 0 {
		goto cw
	}
	uS = *(*float64)(unsafe.Add(a, _consts[39]))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = uS
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
bt:
	if e == 0 {
		goto cx
	}
	bp = e
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	ld = so - 9
	if base.B2i32(23 < uint32(ld))|base.B2i32(int32(1)<<(uint(ld)%32)&8388627 == 0) != 0 {
		goto cz
	}
	bp = bp + 1
	goto cy
bu:
	lb = 1
	m.StepsLeft = b - 1
	lc = Fn26353(m, e, lb, lb)
	a = m.M
	b = m.StepsLeft
	if lc|base.B2i32(l2 == 0) != 0 {
		g = lc
		goto c
	}
	sk = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aw = m.T0[sk].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if aw == 0 {
		j = c
		goto f
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(aw))) = 22
	m.StepsLeft = b - 1
	sm = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = sm
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	g = 0
	goto c
bv:
	k8 = 1
	m.StepsLeft = b - 1
	e6 = Fn26353(m, e, k8, k8)
	a = m.M
	b = m.StepsLeft
	k9 = 0
	if e6|base.B2i32(l2 == k9) == k9 {
		goto cA
	}
cB:
	if base.B2i32(l3 == 0)|e6 != 0 {
		g = e6
		goto c
	}
	sb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if sb != 2 {
		goto cC
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if sc == 2 {
		g = 0
		goto c
	}
	m.StepsLeft = b - 1
	e7 = Fn13112(m, e)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if e7 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	si = Fn12549(m, l3, e)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	e8 = si
cE:
	if e8 < 0 {
		j = c
		goto f
	}
	if e8 != 0 {
		goto cF
	}
	la = 2
cG:
	g = la
	goto c
bw:
	k5 = 1
	m.StepsLeft = b - 1
	e4 = Fn26353(m, e, k5, k5)
	a = m.M
	b = m.StepsLeft
	k6 = 0
	if e4|base.B2i32(l2 == k6) == k6 {
		goto cH
	}
cI:
	if base.B2i32(l3 == 0)|e4 != 0 {
		g = e4
		goto c
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rZ != 2 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e5 = Fn13112(m, e)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if e5 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	r5 = Fn12558(m, 0, k7, e, l3)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 3
	g = 0
	goto c
bx:
	rS = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	k1 = Fn13109(m, rS, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if k1 < 0 {
		goto cM
	}
	k2 = 0
cN:
	k3 = 0
	if base.B2i32(l3 == k3)|base.B2i32(k1 < k3) != 0 {
		g = k2
		goto c
	}
	k4 = 0
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rU != 2 {
		g = k4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 4
	g = k4
	goto c
by:
	kL = 3
	kM = 1
	m.StepsLeft = b - 1
	kN = Fn26353(m, e, kM, kM)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		g = kL
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rI == 0 {
		g = kL
		goto c
	}
	if kN != 0 {
		g = kN
		goto c
	}
	m.StepsLeft = b - 1
	bo = Fn13112(m, e)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if bo != 0 {
		goto cO
	}
	if at == 0 {
		goto E
	}
	kU = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if kU == 0 {
		goto ay
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if kV == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	kW = Fn12227(m, kV, e)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		e2 = kW
		goto az
	}
ay:
	rO = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if rO == 1 {
		goto E
	}
	kX = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if kX == 0 {
		goto E
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+48))
	if kY == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	kZ = Fn12227(m, kY, e)
	a = m.M
	b = m.StepsLeft
	if kZ != 0 {
		e2 = kZ
		goto az
	}
E:
	m.StepsLeft = b - 1
	rP = Fn12168(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = rP
az:
	e3 = e2
cP:
	k0 = 4
	if e3 == 0 {
		g = k0
		goto c
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(e3)+48))
	if rQ != 3 {
		g = k0
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rR != 2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 5
	g = 0
	goto c
bz:
	if l3 == 0 {
		goto aA
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rB == 0 {
		goto aA
	}
	rC = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	rD = Fn13109(m, rC, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if rD <= 0 {
		g = 1
		goto c
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rF != 2 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 6
	g = 0
	goto c
bA:
	if e == 0 {
		goto cS
	}
	bl = e
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ko = rf - 9
	if base.B2i32(23 < uint32(ko))|base.B2i32(int32(1)<<(uint(ko)%32)&8388627 == 0) != 0 {
		goto cU
	}
	bl = bl + 1
	goto cT
bB:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q3 != 0 {
		goto cV
	}
	kn = e
	cd = c
cW:
	if l2 == 0 {
		i = cd
		goto e
	}
	rb = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	as = m.T0[rb].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if as == 0 {
		j = cd
		goto f
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(as))) = 29
	m.StepsLeft = b - 1
	rd = Fn12620(m, kn)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = rd
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	i = cd
	goto e
bD:
	aZ = e
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	jY = jX - 9
	if int32(1)<<(uint(jY)%32)&8388627 != 0 {
		goto cY
	}
	jZ = 0
cZ:
	if jZ != 0 {
		goto c0
	}
	b8 = jX
	w = c9
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((b8-48)&255) < 10 {
		goto aB
	}
	switch b8&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aB
	default:
	}
	eJ = aZ + w + 1
	eK = b8
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = eK&255 - 9
	j2 = 0
	if base.B2i32(23 < uint32(j1))|base.B2i32(int32(1)<<(uint(j1)%32)&8388627 == j2) == j2 {
		goto c3
	}
	b9 = 0
	j3 = base.B2i32(eK&255|w&1 == b9)
	if base.B2i32(l2 == b9)|base.B2i32(j3 == b9) == b9 {
		goto c4
	}
	if j3 == 0 {
		h = c
		goto d
	}
	i = c
	goto e
Q:
	if l2 == 0 {
		i = c
		goto e
	}
	qI = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	F = m.T0[qI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	if F == 0 {
		j = c
		goto f
	}
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(F))) = 44
	qK = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	b5 = m.T0[qK].(func(*base.Module, int32) int32)(m, eC+eE+1)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if b5 == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b5
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if jS != 0 {
		goto c6
	}
	jW = b5
c7:
	qP = 0
	*(*uint8)(unsafe.Add(a, uint32(jW))) = uint8(qP)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	i = c
	goto e
aC:
	if eB&3 != 0 {
		h = c
		goto d
	}
	eC = eB
	eD = jR
	eE = 0
	goto Q
c8:
	eu = b2
	ev = 0
	b4 = aW
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = 255
	if base.B2i32(uint32((b4-48)&jL) < 10)|base.B2i32(uint32((b4&-33-65)&jL) < 26) != 0 {
		h = c
		goto d
	}
	switch b4&255 - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		bf = ev
	case 18:
		goto da
	}
db:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	jN = eu + 1
	if jM != 0 {
		eu = jN
		ev = bf
		b4 = jM
		goto c9
	}
	jO = 2
	jP = jN - jO
	ew = int32(uint32(ar)>>(uint(jO)%32)) * 3
	switch bf {
	case 0:
		eB = ar
		jR = ew
		goto aC
	case 1:
		goto dc
	case 2:
		goto dd
	default:
		h = c
		goto d
	}
aD:
	qH = base.I32_div_s(et, int32(4))
	eB = et
	jR = qH * 3
	goto aC
de:
	ar = 0
	b2 = e + 1
	aW = gM
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = 255
	b3 = aW & jI
	if uint32((aW-65)&jI) <= 25 {
		goto dg
	}
	if uint32((aW-97)&255) <= 25 {
		goto dh
	}
	if uint32((aW-48)&255) <= 9 {
		goto di
	}
	switch b3 - 43 {
	case 0:
		aX = 62
		goto y
	default:
	case 4:
		goto dj
	case 18:
		goto c8
	}
	aX = -1
y:
	jJ = ar + base.B2i32(uint32(aX) < 64)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if jK != 0 {
		ar = jJ
		b2 = b2 + 1
		aW = jK
		goto df
	}
	et = jJ
	goto aD
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 0
	bU = e
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	i5 = bd - 9
	i6 = 0
	if base.B2i32(23 < uint32(i5))|base.B2i32(int32(1)<<(uint(i5)%32)&8388627 == i6) == i6 {
		goto dl
	}
	pG = base.B2i32(bd == 45)
	d9 = bU + (pG | base.B2i32(bd == 43))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if 9 < uint32((ea-48)&255) {
		h = c
		goto d
	}
	if ea&255 == 48 {
		goto dm
	}
	i9 = d9
	ja = ea
dn:
	jb = 255
	be = i9 - base.B2i32(uint32((ja-58)&jb) < 246)
	jc = 0
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if uint32((pH-48)&jb) <= 9 {
		goto do
	}
	je = be
	bV = jc
dp:
	jf = bV + 4
	pJ = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aG = m.T0[pJ].(func(*base.Module, int32) int32)(m, jf)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aG
	if aG == 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = be
	m.StepsLeft = b - 1
	pL = Fn26252(m, aG, jf, 8994558, d - -64)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if bd == 45 {
		goto dq
	}
	jg = 43
dr:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(jg)
	ee = je
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	switch pN {
	case 0:
		goto dt
	default:
	case 9, 10, 13, 32:
		goto du
	}
g:
	qx = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	h = c
	goto d
bl:
	dP = 0
	if e == dP {
		bc = -1
		goto z
	}
	bQ = e
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	iB = dQ - 9
	iC = 0
	if base.B2i32(23 < uint32(iB))|base.B2i32(int32(1)<<(uint(iB)%32)&8388627 == iC) == iC {
		goto dw
	}
	iD = 1
	iE = bQ + base.B2i32(dQ == 45)
	px = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if px != 80 {
		bc = iD
		goto z
	}
	iF = iE + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if py == 0 {
		bc = iD
		goto z
	}
	pz = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	l = m.T0[pz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if l == 0 {
		bc = -1
		goto z
	}
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = 12
	v = dP
	aV = iF
	bb = 0
	N = dP
	O = az
	bz = float64(0)
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	switch bR {
	case 0:
		goto aE
	default:
	case 9, 10, 13, 32:
		goto dy
	}
	if 5 < uint32(bb) {
		goto h
	}
	if bR == 84 {
		goto dz
	}
	if bb == 3 {
		goto h
	}
	bS = bR
	dS = aV
	iH = bb
dA:
	iI = 0
	if 9 < uint32((bS-48)&255) {
		goto dB
	}
	dT = iI
	iJ = bS
	iK = dS
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < dT {
		goto h
	}
	iL = dT * 10
	iM = iJ & 255
	if -2147483601-iM < iL {
		goto h
	}
	iN = 48
	iO = iL + iM - iN
	iP = 1
	dU = iK + iP
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if uint32((dV-iN)&255) < 10 {
		dT = iO
		iJ = dV
		iK = dU
		goto dC
	}
	t = iO
	dW = dV
	bT = dU
	dX = iP
dD:
	iQ = dW & 255
	if iQ != 46 {
		goto dE
	}
	iR = bT + 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	if 9 < uint32((dY-48)&255) {
		d1 = dY
		d2 = iR
		d3 = dX
		gC = bz
		goto aF
	}
	iS = dY
	iT = iR
	n0 = float64(1)
	n1 = bz
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = 255
	iV = 48
	n2 = base.F64_div(n0, float64(10))
	n3 = base.F64_add(base.F64_mul(base.F64_convert_i32_u(iS&iU-iV), n2), n1)
	iW = 1
	dZ = iT + iW
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if uint32((d0-iV)&iU) < 10 {
		iS = d0
		iT = dZ
		n0 = n2
		n1 = n3
		goto dF
	}
	d1 = d0
	d2 = dZ
	d3 = iW
	gC = n3
aF:
	aC = iH
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[42]))))
	if pD != d1&255 {
		goto dH
	}
	if base.B2i32(d3 == 0)|base.B2i32(iQ == 46)&base.B2i32(aC != 5) != 0 {
		goto h
	}
	switch aC {
	case 0:
		goto dI
	case 1:
		goto dJ
	case 2:
		goto dK
	case 3:
		goto dL
	case 4:
		goto dM
	case 5:
		goto dN
	default:
		aD = v
		aE = N
		aF = O
	}
v:
	i2 = 1
	v = aD
	aV = d2 + i2
	bb = aC + i2
	N = aE
	O = aF
	bz = gC
	goto dx
bs:
	m.StepsLeft = b - 1
	iv = Fn26353(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	if iv|base.B2i32(l2 == 0) != 0 {
		g = iv
		goto c
	}
	ps = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ap = m.T0[ps].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if ap == 0 {
		j = c
		goto f
	}
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ap))) = 20
	ba = e
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ix = iw - 9
	if int32(1)<<(uint(ix)%32)&8388627 != 0 {
		goto dP
	}
	iy = 0
dQ:
	if iy != 0 {
		goto dR
	}
	iz = iw
	bP = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch iz & 255 {
	case 0, 9, 10, 13, 32:
		goto dT
	default:
	}
	iA = 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bP+iA))))
	iz = pu
	bP = bP + iA
	goto dS
br:
	pp = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	pq = Fn13109(m, pp, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	g = base.B2i32(pq <= 0)
	goto c
bq:
	if e != 0 {
		goto dU
	}
	iu = -1
dV:
	if iu != 0 {
		h = c
		goto d
	}
	if l2 == 0 {
		i = c
		goto e
	}
	pl = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ao = m.T0[pl].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if ao == 0 {
		j = c
		goto f
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(ao))) = 18
	m.StepsLeft = b - 1
	pn = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = pn
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	i = c
	goto e
bp:
	if c == 0 {
		goto dW
	}
	a7 = e
	a8 = c
dX:
	aU = 0
	if a7 == aU {
		a9 = aU
		goto F
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if h8 == 0 {
		a9 = aU
		goto F
	}
	h9 = 1
	dG = aU
	bO = h8
	dH = a7 + h9
	dI = h9
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 26 <= uint32((bO&223-65)&255) {
		goto dZ
	}
d0:
	dJ = dG + 1
	ib = dI
d1:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if ic != 0 {
		dG = dJ
		bO = ic
		dH = dH + 1
		dI = ib
		goto dY
	}
	a9 = base.B2i32(uint32(dJ-1) < 8)
F:
	if a9 == 0 {
		h = a8
		goto d
	}
	if l2 == 0 {
		i = a8
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	an = m.T0[pd].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if an == 0 {
		j = a8
		goto f
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(an))) = 17
	m.StepsLeft = b - 1
	pf = Fn12620(m, a7)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = pf
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	i = a8
	goto e
bo:
	if l2 == 0 {
		i = c
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	am = m.T0[o8].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	if am == 0 {
		j = c
		goto f
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(am))) = 16
	m.StepsLeft = b - 1
	pa = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = pa
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	i = c
	goto e
bn:
	A = e
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch h1 - 9 {
	case 0, 1, 4, 23:
		goto d3
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		h = c
		goto d
	case 39:
		goto d4
	case 40:
		goto d5
	default:
	}
	h2 = h1 - 102
	if h2 == 0 {
		goto d6
	}
	if h2 == 14 {
		goto d7
	}
	h = c
	goto d
bm:
	aT = c9
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = e + aT
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	h0 = bL - 9
	if base.B2i32(23 < uint32(h0))|base.B2i32(int32(1)<<(uint(h0)%32)&8388627 == 0) != 0 {
		goto cp
	}
	aT = aT + 1
	goto d8
bk:
	o = e
	di = e + 6
	dj = e + 5
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hb = oy - 9
	hc = 0
	if base.B2i32(23 < uint32(hb))|base.B2i32(int32(1)<<(uint(hb)%32)&8388627 == hc) == hc {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	oz = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	k = m.T0[oz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if k == 0 {
		goto eb
	}
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(k))) = cL
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dl == 45 {
		goto ec
	}
	if 9 < uint32((dl-48)&255) {
		bu = dl
		goto at
	}
	s = k + 8
	hF = d + 96
	K = 1
	u = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((hG-58)&255) < 246 {
		z = K
		goto j
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if uint32((hH-58)&255) < 246 {
		z = K
		goto j
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if oS != 58 {
		z = K
		goto j
	}
	hI = hG*10 + hH
	if 552 < uint32(hI) {
		goto ed
	}
	hJ = hI << 9 & 15872
	oT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dz = hJ | oT&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dz
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if uint32((hK-58)&255) < 246 {
		z = K
		goto j
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if uint32((hL-58)&255) < 246 {
		z = K
		goto j
	}
	hM = hK*10 + hL
	if 587 < uint32(hM) {
		goto ee
	}
	hN = hM<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hN | dz&-1032193
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if oU != 58 {
		z = K
		goto j
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if uint32((hO-58)&255) < 246 {
		z = K
		goto j
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if uint32((hP-58)&255) < 246 {
		z = K
		goto j
	}
	gA = base.F64_convert_i32_u(hO*10 + hP - 528)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = gA
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if oV != 46 {
		goto ef
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if 9 < uint32((hQ-48)&255) {
		z = K
		goto j
	}
	hR = u + 9
	hS = hQ
	nX = gA
	nY = float64(1)
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 48
	nZ = base.F64_div(nY, float64(10))
	gB = base.F64_add(base.F64_mul(base.F64_convert_i32_u(hS-hT), nZ), nX)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = gB
	dA = hR + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if uint32((hU-hT)&255) < 10 {
		hR = dA
		hS = hU
		nX = gB
		nY = nZ
		goto eg
	}
	hV = dA
	c6 = gB
eh:
	hW = 0
	hX = 12288
	if base.B2i32(base.B2i32(base.F64_ge(c6, float64(0)) == hW)|base.B2i32(dz&hX == hX) == hW)&base.F64_lt(c6, float64(60)) != 0 {
		goto aG
	}
	if hJ != 4096 {
		goto ei
	}
	if hN&1032192 != 0 {
		goto ej
	}
	if base.F64_eq(c6, float64(0)) != 0 {
		goto aG
	}
	aS = 2
A:
	if aS != 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	switch dB {
	case 0, 43, 45:
		goto av
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto x
	case 9, 10, 13, 32:
		goto ek
	default:
	}
	if dB == 90 {
		goto av
	}
	goto x
bj:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gT == 0 {
		h = c
		goto d
	}
	gU = gT
	aQ = e + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch gU&255 - 9 {
	case 0, 1, 4, 23:
		goto em
	default:
	case 34:
		gV = aQ
		goto en
	case 36:
		goto eo
	}
	gV = aQ - 1
en:
	bE = gV
	gW = 43
ep:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if db == 0 {
		h = c
		goto d
	}
	if db == 48 {
		goto eq
	}
	dd = db
	H = bE
er:
	bF = 0
	if uint32((dd-48)&255) <= 9 {
		goto es
	}
	g1 = H
	g2 = dd
	a4 = bF
et:
	g3 = 255
	bG = g1 + base.B2i32(g2&g3 == 46)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if uint32((g4-48)&g3) <= 9 {
		goto eu
	}
	a5 = bF
	aR = bG
	g7 = g4
ev:
	if a5|a4 == 0 {
		goto ew
	}
	if base.B2i32(a5 == 0)|base.B2i32(uint32(aR) <= uint32(H)) != 0 {
		goto bV
	}
	bH = a5
	a6 = aR - 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ox != 48 {
		goto ey
	}
	g8 = 1
	g9 = a6 - g8
	ha = bH - g8
	if uint32(H) < uint32(a6) {
		goto ez
	}
eA:
	aP = ha
	cF = g9 + 1
	goto C
bi:
	if l5 != 0 {
		goto eB
	}
	gS = e
	bD = c
eC:
	if l2 == 0 {
		i = bD
		goto e
	}
	or = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ak = m.T0[or].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	if ak == 0 {
		j = bD
		goto f
	}
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	m.StepsLeft = b - 1
	ot = Fn12620(m, gS)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ot
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	i = bD
	goto e
bh:
	gO = 0
	if base.B2i32(l2 == gO)|base.B2i32(l6 == gO) != 0 {
		i = c
		goto e
	}
	om = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aj = m.T0[om].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if aj == 0 {
		j = c
		goto f
	}
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(aj))) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	if c != 0 {
		goto eD
	}
	gP = e
eE:
	if l5 != 0 {
		goto eF
	}
	gQ = e
eG:
	m.StepsLeft = b - 1
	oo = Fn12620(m, gQ)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	i = c
	goto e
bF:
	gN = 0
	if base.B2i32(l2 == gN)|base.B2i32(l6 == gN) != 0 {
		i = c
		goto e
	}
	oi = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ai = m.T0[oi].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if ai == 0 {
		j = c
		goto f
	}
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(ai))) = 46
	m.StepsLeft = b - 1
	ok = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ok
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	i = c
	goto e
bE:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gM != 0 {
		goto de
	}
	et = 0
	goto aD
eD:
	gP = c
	goto eE
eF:
	gQ = gP
	goto eG
eB:
	m.StepsLeft = b - 1
	da = Fn13102(m, e)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if da != 0 {
		goto eH
	}
	gR = e
eI:
	gS = gR
	bD = da
	goto eC
eH:
	gR = da
	goto eI
eo:
	bE = aQ
	gW = 45
	goto ep
em:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	gU = ov
	aQ = aQ + 1
	goto el
eq:
	gX = bE
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = gX + 1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if gY == 48 {
		gX = dc
		goto eJ
	}
	dd = gY
	H = dc
	goto er
es:
	de = bF
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = 1
	df = de + gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(de+H+gZ))))
	if uint32((g0-48)&255) < 10 {
		de = df
		goto eK
	}
	g1 = H + df
	g2 = g0
	a4 = df
	goto et
eu:
	dg = bF
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = 1
	dh = dg + g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+dg+g5))))
	if uint32((g6-48)&255) < 10 {
		dg = dh
		goto eL
	}
	a5 = dh
	aR = dh + bG
	g7 = g6
	goto ev
ew:
	if e == H {
		h = c
		goto d
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if ow == 48 {
		aP = 0
		cF = aR
		goto C
	}
	h = c
	goto d
ey:
	aP = bH
	cF = a6 + 1
	goto C
ez:
	if bH != 1 {
		bH = ha
		a6 = g9
		goto ex
	}
	goto eA
ea:
	dk = 1
	o = o + dk
	di = di + dk
	dj = dj + dk
	goto d9
eb:
	g = -1
	goto c
eM:
	if dn == 90 {
		goto ae
	}
	goto b
aH:
	af = 7
	goto m
ec:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if oB != 45 {
		goto x
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if dm == 45 {
		goto eN
	}
	if uint32((dm-58)&255) < 246 {
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if uint32((hh-58)&255) < 246 {
		goto b
	}
	hi = dm*10 + hh
	if 11 < uint32(hi-529) {
		goto b
	}
	p = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hi - 528
	dp = o + 4
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dp
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if hj != 45 {
		gi = hj
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o + 5
	hk = d + 96
	hl = 1
	dq = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if uint32((hm-58)&255) < 246 {
		bI = hl
		goto R
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	if uint32((hn-58)&255) < 246 {
		bI = hl
		goto R
	}
	ho = hm*10 + hn
	if 30 < uint32(ho-529) {
		bI = 2
		goto R
	}
	oD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = oD&-497 + ho<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(hk))) = dq + 2
	bI = 0
R:
	if bI != 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if bJ == 58 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oE = base.I32_rem_s(dr, int32(100))
	hq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hr = hq & 15
	hs = int32(uint32(hq)>>4) & 31
	ds = 0
	oF = base.I32_rem_s(dr, int32(400))
	if base.B2i32(dr&3 == ds)&base.B2i32(oE != ds) != 0 {
		goto eO
	}
	ht = oF
eP:
	if ht == 0 {
		goto eQ
	}
	oH = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[44])))
	if uint32(oH) < uint32(hs) {
		goto D
	}
eR:
	switch bJ {
	case 0, 43, 45:
		goto eS
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto eT
	default:
	}
	if bJ != 90 {
		goto b
	}
eS:
	hu = d + 96
	aA = 1
	I = *(*int32)(unsafe.Add(a, uint32(hu)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bK - 43 {
	case 0, 2:
		goto eU
	case 1:
		J = aA
		goto s
	default:
	}
	if bK != 90 {
		goto eV
	}
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	hv = 1
	oL = oK&57344 | hv
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oL)
	dv = I + hv
aI:
	*(*int32)(unsafe.Add(a, uint32(hu))) = dv
	J = 0
s:
	dw = J
aJ:
	if dw != 0 {
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dx = oP
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	switch oQ {
	case 0:
		goto aH
	default:
		goto b
	case 9, 10, 13, 32:
		goto eX
	}
eN:
	if bC == 6 {
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if uint32((hd-58)&255) < 246 {
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if uint32((he-58)&255) < 246 {
		goto b
	}
	hf = hd*10 + he
	if 30 < uint32(hf-529) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hf<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o + 5
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	switch dn {
	case 0, 43, 45:
		goto ae
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
	default:
		goto eM
	}
	hg = dn
	do = di
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hg & 255 {
	case 0:
		goto ad
	default:
		goto b
	case 9, 10, 13, 32:
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hg = oC
	do = do + 1
	goto eY
eO:
	ht = ds
	goto eP
eQ:
	oG = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[45])))
	if uint32(hs) <= uint32(oG) {
		goto eR
	}
	goto D
eT:
	dy = hp + 1
	hE = bJ
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hE & 255 {
	case 0:
		goto aH
	default:
		goto b
	case 9, 10, 13, 32:
		goto e0
	}
eU:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if uint32((hw-58)&255) < 246 {
		J = aA
		goto s
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if uint32((hx-58)&255) < 246 {
		J = aA
		goto s
	}
	hy = hw*10 + hx
	if 551 < uint32(hy) {
		goto e1
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if oM != 58 {
		J = aA
		goto s
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	dt = hy*120 + 2176 | oN&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(dt)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32((hz-58)&255) < 246 {
		J = aA
		goto s
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32((hA-58)&255) < 246 {
		J = aA
		goto s
	}
	hB = hz*10 + hA
	if 587 < uint32(hB) {
		goto e2
	}
	hC = dt + hB<<1 - 1056
	if bK == 45 {
		goto e3
	}
	du = hC
e4:
	hD = du&8190 | dt&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(hD)
	if 1680 < uint32(base.I32_extend16_s(du<<3)>>4+840) {
		J = 2
		goto s
	}
	oO = hD | 1
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oO)
	dv = I + 6
	goto aI
eV:
	if bK != 0 {
		J = aA
		goto s
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	oJ = oI & 57344
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oJ)
	dv = I
	goto aI
e1:
	dw = 2
	goto aJ
e2:
	dw = 2
	goto aJ
e3:
	du = 0 - hC&8190
	goto e4
eX:
	dx = dx + 1
	goto eW
e0:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	dy = dy + 1
	hE = oR
	goto eZ
j:
	aS = z
	goto A
ed:
	aS = 2
	goto A
ee:
	aS = 2
	goto A
ef:
	hV = u + 8
	c6 = gA
	goto eh
aG:
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if 1680 < uint32(base.I32_extend16_s(oW<<3)>>4+840) {
		z = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = hV
	z = 0
	goto j
ei:
	aS = 2
	goto A
ej:
	aS = 2
	goto A
ek:
	dC = hY + 1
	hZ = dB
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hZ & 255 {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + 1
	hZ = oX
	goto e5
G:
	h4 = A + bM
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if h5 == 0 {
		goto aK
	}
	dE = h4 + 1
	h6 = h5
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch h6 & 255 {
	case 0:
		goto aK
	default:
		h = c
		goto d
	case 9, 10, 13, 32:
		goto e7
	}
d5:
	h3 = 1
	bM = h3
	bN = h3
	goto G
d4:
	bM = 1
	bN = 0
	goto G
d6:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if o1 != 97 {
		h = c
		goto d
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if o2 != 108 {
		h = c
		goto d
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	if o3 != 115 {
		h = c
		goto d
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	if o4 != 101 {
		h = c
		goto d
	}
	bM = 5
	bN = 0
	goto G
d7:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if oY != 114 {
		h = c
		goto d
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if oZ != 117 {
		h = c
		goto d
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	if o0 != 101 {
		h = c
		goto d
	}
	bM = 4
	bN = 1
	goto G
d3:
	A = A + 1
	goto d2
aK:
	if l2 == 0 {
		i = c
		goto e
	}
	o6 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	al = m.T0[o6].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if al == 0 {
		j = c
		goto f
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(al))) = cM
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(al))) = 15
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	i = c
	goto e
e7:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + 1
	h6 = o5
	goto e6
dW:
	m.StepsLeft = b - 1
	dF = Fn13103(m, e)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if dF != 0 {
		goto e8
	}
	h7 = e
e9:
	a7 = h7
	a8 = dF
	goto dX
e8:
	h7 = dF
	goto e9
fa:
	ia = 0
	if uint32(dG-9) < 4294967288 {
		a9 = aU
		goto F
	}
	dJ = ia
	ib = ia
	goto d1
dZ:
	if bO == 45 {
		goto fa
	}
	if dI|base.B2i32(10 <= uint32((bO-48)&255)) != 0 {
		a9 = aU
		goto F
	}
	goto d0
dU:
	D = e
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	id = ph - 9
	ie = 0
	if base.B2i32(23 < uint32(id))|base.B2i32(int32(1)<<(uint(id)%32)&8388627 == ie) == ie {
		goto fc
	}
	ig = -1
	dK = 0
	pi = m.G0
	E = pi - 16
	m.G0 = E
	ih = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if ih < dK {
		goto fd
	}
	ij = ih & 255
	if dK == ij {
		L = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	ik = ij
fe:
	il = 0
	m.StepsLeft = b - 1
	pj = Fn12255(m, ik, il)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		goto ff
	}
	L = D
w:
	m.G0 = E + 16
	if base.B2i32(L == 0)|base.B2i32(D == L) != 0 {
		goto fg
	}
	dO = L
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	ir = iq - 9
	is = 0
	if base.B2i32(23 < uint32(ir))|base.B2i32(int32(1)<<(uint(ir)%32)&8388627 == is) == is {
		goto fi
	}
	it = iq
fj:
	iu = it
	goto dV
fc:
	D = D + 1
	goto fb
fd:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	m.StepsLeft = b - 1
	ii = Fn12637(m, D, E+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= ii {
		ik = ii
		goto fe
	}
	L = D
	goto w
ff:
	dL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(ig) < uint32(dL) {
		goto fk
	}
	aB = D + dL
	dM = ig - dL
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if 0 <= im {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	m.StepsLeft = b - 1
	io = Fn12637(m, aB, E+12)
	a = m.M
	b = m.StepsLeft
	if io < 0 {
		L = aB
		goto w
	}
	ip = io
fn:
	m.StepsLeft = b - 1
	pk = Fn12255(m, ip, il)
	a = m.M
	b = m.StepsLeft
	if pk == 0 {
		L = aB
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if !(uint32(dM) < uint32(dN)) {
		aB = aB + dN
		dM = dM - dN
		goto fl
	}
fk:
	L = 0
	goto w
fm:
	in = im & 255
	if dK == in {
		L = aB
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	ip = in
	goto fn
fg:
	it = 1
	goto fj
fi:
	dO = dO + 1
	goto fh
dP:
	iy = base.B2i32(uint32(ix) <= 23)
	goto dQ
dR:
	ba = ba + 1
	goto dO
dT:
	m.StepsLeft = b - 1
	pv = Fn12619(m, ba, bP)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = pv
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	g = 0
	goto c
S:
	g = d8
	goto c
z:
	d8 = bc
	goto S
dw:
	bQ = bQ + 1
	goto dv
h:
	m.StepsLeft = b - 1
	Fn13100(m, l)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	bc = 1
	goto z
fo:
	d7 = base.I32_div_s(N, int32(86400))
	if d7^2147483647 < v {
		goto h
	}
	i3 = d7 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i3
	n4 = base.F64_add(bz, base.F64_convert_i32_s(N-d7*86400))
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = n4
	if dQ == 45 {
		goto fp
	}
fq:
	if l2 != 0 {
		goto fr
	}
	m.StepsLeft = b - 1
	Fn13100(m, l)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	d8 = 0
	goto S
aE:
	goto fo
dy:
	iG = bR
	dR = aV + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch iG & 255 {
	case 0:
		goto aE
	default:
		goto h
	case 9, 10, 13, 32:
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	iG = pB
	dR = dR + 1
	goto fs
dz:
	if 3 < uint32(bb) {
		goto h
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	bS = pC
	dS = aV + 1
	iH = 3
	goto dA
dB:
	t = iI
	dW = bS
	bT = dS
	dX = 0
	goto dD
dE:
	d1 = dW
	d2 = bT
	d3 = dX
	gC = bz
	goto aF
dH:
	switch aC - 2 {
	case 0, 3:
		goto h
	default:
		aC = aC + 1
		goto dG
	}
dN:
	d6 = base.I32_div_s(t, int32(86400))
	if d6^2147483647 < v {
		goto h
	}
	i1 = d6 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i1
	aD = i1
	aE = t - d6*86400 + N
	aF = O
	goto v
dM:
	d5 = base.I32_div_s(t, int32(1440))
	if d5^2147483647 < v {
		goto h
	}
	i0 = d5 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i0
	aD = i0
	aE = (t-d5*1440)*60 + N
	aF = O
	goto v
dL:
	d4 = base.I32_div_s(t, int32(24))
	if d4^2147483647 < v {
		goto h
	}
	iZ = d4 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iZ
	aD = iZ
	aE = (t - d4*24) * 3600
	aF = O
	goto v
dK:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	aD = t
	aE = N
	aF = O
	goto v
dJ:
	if t^2147483647 < O {
		goto h
	}
	iY = t + O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iY
	aD = v
	aE = N
	aF = iY
	goto v
dI:
	if 178956970 < t {
		goto h
	}
	iX = t * 12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iX
	aD = v
	aE = N
	aF = iX
	goto v
fp:
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_neg(n4)
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i4 - i3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i4 - O
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	d8 = 0
	goto S
dl:
	bU = bU + 1
	goto dk
dm:
	i7 = d9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = i7 + 1
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if i8 == 48 {
		i7 = eb
		goto ft
	}
	i9 = eb
	ja = i8
	goto dn
do:
	ec = jc
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = 1
	ed = ec + jd
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(ec+be+jd))))
	if uint32((pI-48)&255) < 10 {
		ec = ed
		goto fu
	}
	je = be + ed
	bV = ed
	goto dp
dq:
	jg = 45
	goto dr
i:
	if l2 != 0 {
		goto fv
	}
	qD = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	i = c
	goto e
fw:
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch pO - 31 {
	case 0:
		goto fx
	case 1:
		goto fy
	case 2:
		goto fz
	case 3:
		goto fA
	case 4:
		goto fB
	case 5:
		goto fC
	case 6:
		goto fD
	case 7:
		goto fE
	case 8:
		goto fF
	case 9:
		goto fG
	case 10:
		goto fH
	case 11:
		goto fI
	default:
		goto i
	}
dt:
	goto fw
du:
	ee = ee + 1
	goto ds
fx:
	m.StepsLeft = b - 1
	qv = Fn13110(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if qv <= 0 {
		goto i
	}
	goto g
fI:
	jH = d + 96
	m.StepsLeft = b - 1
	qr = Fn13110(m, jH, 255)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if 0 < qr {
		goto g
	}
	m.StepsLeft = b - 1
	qt = Fn13110(m, jH, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt < 0 {
		goto g
	}
	goto i
fG:
	jG = d + 96
	m.StepsLeft = b - 1
	qn = Fn13110(m, jG, 65535)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if 0 < qn {
		goto g
	}
	m.StepsLeft = b - 1
	qp = Fn13110(m, jG, 0)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if 0 <= qp {
		goto i
	}
	goto g
fC:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967306
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 24151720
	ep = d + 96
	jA = d + 84
	eq = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(ep)))
	jC = jB + 1
	m.StepsLeft = b - 1
	qi = Fn26280(m, jC, 8995361)
	a = m.M
	b = m.StepsLeft
	if qi != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	qj = Fn26280(m, eq+1, 8995361)
	a = m.M
	b = m.StepsLeft
	if qj != 0 {
		goto aL
	}
	b1 = 0
T:
	if 0 < b1 {
		goto g
	}
	m.StepsLeft = b - 1
	ql = Fn13110(m, ep, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if 0 <= ql {
		goto i
	}
	goto g
fH:
	jz = d + 96
	m.StepsLeft = b - 1
	qe = Fn13110(m, jz, 127)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if 0 < qe {
		goto g
	}
	m.StepsLeft = b - 1
	qg = Fn13110(m, jz, -128)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if 0 <= qg {
		goto i
	}
	goto g
fF:
	jy = d + 96
	m.StepsLeft = b - 1
	qa = Fn13110(m, jy, 32767)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if 0 < qa {
		goto g
	}
	m.StepsLeft = b - 1
	qc = Fn13110(m, jy, -32768)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if 0 <= qc {
		goto i
	}
	goto g
fB:
	jx = d + 96
	m.StepsLeft = b - 1
	p6 = Fn13110(m, jx, 2147483647)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	if 0 < p6 {
		goto g
	}
	m.StepsLeft = b - 1
	p8 = Fn13110(m, jx, -2147483648)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if 0 <= p8 {
		goto i
	}
	goto g
fE:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967316
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 24151696
	el = d + 96
	jr = d + 84
	em = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(el)))
	jt = js + 1
	m.StepsLeft = b - 1
	p1 = Fn26280(m, jt, 8995361)
	a = m.M
	b = m.StepsLeft
	if p1 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	p2 = Fn26280(m, em+1, 8995361)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		goto aM
	}
	b0 = 0
U:
	if 0 < b0 {
		goto g
	}
	m.StepsLeft = b - 1
	p4 = Fn13110(m, el, 0)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if 0 <= p4 {
		goto i
	}
	goto g
fD:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967315
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 24151632
	bW = d + 96
	bX = d + 84
	ef = *(*int32)(unsafe.Add(a, uint32(bX)))
	jh = *(*int32)(unsafe.Add(a, uint32(bW)))
	ji = jh + 1
	m.StepsLeft = b - 1
	pV = Fn26280(m, ji, 8995361)
	a = m.M
	b = m.StepsLeft
	if pV != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	pW = Fn26280(m, ef+1, 8995361)
	a = m.M
	b = m.StepsLeft
	if pW != 0 {
		goto aN
	}
	bY = 0
V:
	if 0 < bY {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 24151664
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	jm = *(*int32)(unsafe.Add(a, uint32(bW)))
	jn = jm + 1
	m.StepsLeft = b - 1
	pY = Fn26280(m, jn, 8995361)
	a = m.M
	b = m.StepsLeft
	if pY != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	pZ = Fn26280(m, ei+1, 8995361)
	a = m.M
	b = m.StepsLeft
	if pZ != 0 {
		goto aO
	}
	bZ = 0
W:
	if 0 <= bZ {
		goto i
	}
	goto g
fz:
	m.StepsLeft = b - 1
	pT = Fn13110(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if 0 <= pT {
		goto i
	}
	goto g
fy:
	m.StepsLeft = b - 1
	pR = Fn13110(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR < 0 {
		goto i
	}
	goto g
fA:
	if bd == 45 {
		goto g
	}
	m.StepsLeft = b - 1
	pP = Fn13110(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if 0 < pP {
		goto i
	}
	goto g
aN:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg != jj {
		goto fJ
	}
	if eg == 45 {
		goto fK
	}
	eh = 1
fL:
	jk = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if jk != jl {
		goto fM
	}
	m.StepsLeft = b - 1
	pX = Fn26280(m, ji, ef+1)
	a = m.M
	b = m.StepsLeft
	bY = pX * eh
	goto V
fJ:
	bY = jj - eg
	goto V
fK:
	eh = -1
	goto fL
fM:
	bY = (jk - jl) * eh
	goto V
aO:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if ej != jo {
		goto fN
	}
	if ej == 45 {
		goto fO
	}
	ek = 1
fP:
	jp = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if jp != jq {
		goto fQ
	}
	m.StepsLeft = b - 1
	p0 = Fn26280(m, jn, ei+1)
	a = m.M
	b = m.StepsLeft
	bZ = p0 * ek
	goto W
fN:
	bZ = jo - ej
	goto W
fO:
	ek = -1
	goto fP
fQ:
	bZ = (jp - jq) * ek
	goto W
aM:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en != ju {
		goto fR
	}
	if en == 45 {
		goto fS
	}
	eo = 1
fT:
	jv = *(*int32)(unsafe.Add(a, uint32(el)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	if jv != jw {
		goto fU
	}
	m.StepsLeft = b - 1
	p3 = Fn26280(m, jt, em+1)
	a = m.M
	b = m.StepsLeft
	b0 = p3 * eo
	goto U
fR:
	b0 = ju - en
	goto U
fS:
	eo = -1
	goto fT
fU:
	b0 = (jv - jw) * eo
	goto U
aL:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if er != jD {
		goto fV
	}
	if er == 45 {
		goto fW
	}
	es = 1
fX:
	jE = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if jE != jF {
		goto fY
	}
	m.StepsLeft = b - 1
	qk = Fn26280(m, jC, eq+1)
	a = m.M
	b = m.StepsLeft
	b1 = qk * es
	goto T
fV:
	b1 = jD - er
	goto T
fW:
	es = -1
	goto fX
fY:
	b1 = (jE - jF) * es
	goto T
fZ:
	qF = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[qF].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	j = c
	goto f
fv:
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	qA = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aq = m.T0[qA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	if aq == 0 {
		goto fZ
	}
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = gy
	*(*int64)(unsafe.Add(a, uint32(aq))) = gy
	uM = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = gy
	qC = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = qC
	*(*int32)(unsafe.Add(a, uint32(aq))) = qz
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	i = c
	goto e
dg:
	aX = b3 - 65
	goto y
dh:
	aX = b3 - 71
	goto y
di:
	aX = b3 + 4
	goto y
dj:
	aX = 63
	goto y
da:
	bf = ev + 1
	goto db
dd:
	if ar&3 != 2 {
		h = c
		goto d
	}
	ez = jP
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if uint32((bh-65)&255) < 26 {
		eA = -65
		goto aP
	}
	if uint32((bh-97)&255) < 26 {
		eA = -71
		goto aP
	}
	if 10 <= uint32((bh-48)&255) {
		goto f1
	}
	eA = 4
aP:
	if (eA+bh)&15 != 0 {
		h = c
		goto d
	}
	eC = ar
	eD = ew + 1
	eE = bf
	goto Q
dc:
	jQ = 3
	if ar&jQ != jQ {
		h = c
		goto d
	}
	ex = jP
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if uint32((bg-65)&255) < 26 {
		ey = -65
		goto aQ
	}
	if uint32((bg-97)&255) < 26 {
		ey = -71
		goto aQ
	}
	if 10 <= uint32((bg-48)&255) {
		goto f3
	}
	ey = 4
aQ:
	if (ey+bg)&3 != 0 {
		h = c
		goto d
	}
	eC = ar
	eD = ew + 2
	eE = bf
	goto Q
f3:
	switch bg - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		ex = ex - 1
		goto f2
	}
f1:
	switch bh - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		ez = ez - 1
		goto f0
	}
c5:
	b6 = 0
	m.StepsLeft = b - 1
	Fn12200(m, b6, b6, b6, 15, b6)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[qN].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	h = c
	goto d
c6:
	eF = e + 1
	b7 = b5
	eG = jS
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = 255
	aY = eG & jT
	jU = aY - 65
	if uint32(jU&jT) <= 25 {
		eH = jU
		goto aR
	}
	if uint32((aY-97)&255) <= 25 {
		bi = aY - 71
		goto H
	}
	if uint32((aY-48)&255) <= 9 {
		bi = aY + 4
		goto H
	}
	switch aY - 43 {
	case 0:
		eH = 62
		goto aR
	default:
	case 4:
		goto f5
	case 18:
		goto f6
	}
	eH = -1
aR:
	bi = eH
H:
	if 0 <= bi {
		goto f7
	}
	eI = b7
f8:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jV != 0 {
		eF = eF + 1
		b7 = eI
		eG = jV
		goto f4
	}
	jW = eI
	goto c7
f6:
	bi = 64
	goto H
f5:
	bi = 63
	goto H
f7:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eG)
	eI = b7 + 1
	goto f8
cY:
	jZ = base.B2i32(uint32(jY) <= 23)
	goto cZ
c0:
	aZ = aZ + 1
	goto cX
aB:
	j0 = 1
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+w+j0))))
	b8 = qQ
	w = w + j0
	goto c1
c3:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eJ = eJ + 1
	eK = qR
	goto c2
c4:
	qS = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	G = m.T0[qS].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if G == 0 {
		j = c
		goto f
	}
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(G))) = 43
	m.StepsLeft = b - 1
	bj = Fn12619(m, aZ, w)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if bj == 0 {
		goto f9
	}
	if w == 0 {
		goto aS
	}
	j4 = w & 2
	if j4 != 0 {
		goto ga
	}
	j7 = bj
	j8 = w
gb:
	if uint32(w) < 4 {
		goto aS
	}
	aH = j7
	j9 = j8 + 4
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 97 <= uint32(ka) {
		goto gd
	}
ge:
	kb = aH + 1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	if 97 <= uint32(kc) {
		goto gf
	}
gg:
	kd = aH + 2
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if 97 <= uint32(ke) {
		goto gh
	}
gi:
	kf = aH + 3
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	if 97 <= uint32(kg) {
		goto gj
	}
gk:
	eM = 4
	kh = j9 - eM
	if eM < kh {
		aH = aH + eM
		j9 = kh
		goto gc
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = int32(uint32(w) >> 1)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	i = c
	goto e
f9:
	ca = 0
	m.StepsLeft = b - 1
	Fn12200(m, ca, ca, ca, 15, ca)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[qW].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	h = c
	goto d
ga:
	eL = 0
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = bj + eL
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if 97 <= uint32(j6) {
		goto gm
	}
gn:
	cb = eL + 1
	if j4 != cb {
		eL = cb
		goto gl
	}
	j7 = bj + cb
	j8 = w - cb
	goto gb
gm:
	qY = j6 - 32
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(qY)
	goto gn
gd:
	qZ = ka - 32
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(qZ)
	goto ge
gf:
	q0 = kc - 32
	*(*uint8)(unsafe.Add(a, uint32(kb))) = uint8(q0)
	goto gg
gh:
	q1 = ke - 32
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(q1)
	goto gi
gj:
	q2 = kg - 32
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(q2)
	goto gk
cV:
	if c == 0 {
		goto gp
	}
	eO = e
	cc = c
gq:
	m.StepsLeft = b - 1
	bk = Fn12620(m, eO)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if bk == 0 {
		j = cc
		goto f
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if kj != 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	km = Fn12506(m, bk)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if km == 0 {
		h = cc
		goto d
	}
	m.StepsLeft = b - 1
	Fn12495(m, km)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	kn = eO
	cd = cc
	goto cW
gp:
	m.StepsLeft = b - 1
	eN = Fn13103(m, e)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	if eN != 0 {
		goto gt
	}
	ki = e
gu:
	eO = ki
	cc = eN
	goto gq
gt:
	ki = eN
	goto gu
gr:
	eP = kj
	eQ = bk
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((eP-127)&255) < 162 {
		goto aT
	}
	switch eP&255 - 34 {
	case 0, 5, 26, 28, 58, 60, 62, 89, 90, 91:
		goto aT
	default:
	}
gw:
	kk = eQ + 1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if kl != 0 {
		eP = kl
		eQ = kk
		goto gv
	}
	goto gs
aT:
	q6 = 95
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(q6)
	goto gw
X:
	kD = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if kD == 0 {
		goto gx
	}
	if cg != 0 {
		g = cg
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+44))
	eX = 0
	if kE == eX {
		eY = eX
		goto aU
	}
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+36))
	if kF == 0 {
		eY = eX
		goto aU
	}
	m.StepsLeft = b - 1
	rq = Fn12227(m, kF, e)
	a = m.M
	b = m.StepsLeft
	eY = rq
aU:
	if eY == 0 {
		goto gy
	}
	kI = 0
	if l2 == kI {
		g = kI
		goto c
	}
gz:
	rt = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	P = m.T0[rt].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	if P != 0 {
		goto gA
	}
	if a1 != 0 {
		goto gB
	}
gC:
	if a0 == 0 {
		j = c
		goto f
	}
	rz = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[rz].(func(*base.Module, int32))(m, a0)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	j = c
	goto f
aV:
	ku = 0
	if eV|base.B2i32(l3 == ku) == ku {
		goto gD
	}
	kC = 0
	if l3 != 0 {
		a0 = kC
		a1 = kC
		cg = eV
		goto X
	}
	g = 3
	goto c
cS:
	eV = -1
	goto aV
cU:
	eR = 1
	m.StepsLeft = b - 1
	bm = Fn12254(m, bl, -1, eR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bm == 0)|base.B2i32(bl == bm) != 0 {
		eU = eR
		goto Y
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if rg == 58 {
		goto gE
	}
	kr = bm
gF:
	eT = kr
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	kt = ks - 9
	if base.B2i32(23 < uint32(kt))|base.B2i32(int32(1)<<(uint(kt)%32)&8388627 == 0) != 0 {
		goto gH
	}
	eT = eT + 1
	goto gG
Y:
	eV = eU
	goto aV
gE:
	kp = 1
	kq = bm + kp
	m.StepsLeft = b - 1
	eS = Fn12254(m, kq, -1, kp)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(eS == 0)|base.B2i32(kq == eS) != 0 {
		eU = eR
		goto Y
	}
	kr = eS
	goto gF
gH:
	eU = base.B2i32(ks&255 != 0)
	goto Y
gD:
	m.StepsLeft = b - 1
	ce = Fn12397(m, e, d+96)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if kv == 0 {
		goto gI
	}
	m.StepsLeft = b - 1
	kx = Fn12479(m, l3, kv)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	eW = 0
	ky = base.B2i32(kx == eW)
	if base.B2i32(l2 == eW)|ky != 0 {
		bn = ky
		cf = eW
		goto aW
	}
	rj = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	m.StepsLeft = b - 1
	rk = Fn12620(m, rj)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	bn = 0
	cf = rk
aW:
	kz = 0
	if bn != 0 {
		goto gJ
	}
	kA = l2
gK:
	if base.B2i32(ce == kz)|kA == 0 {
		goto gL
	}
gM:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if kB == 0 {
		a0 = cf
		a1 = ce
		cg = bn
		goto X
	}
	ro = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[ro].(func(*base.Module, int32))(m, kB)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	a0 = cf
	a1 = ce
	cg = bn
	goto X
gI:
	kw = 0
	bn = kw
	cf = kw
	goto aW
gJ:
	kA = kz
	goto gK
gL:
	rm = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[rm].(func(*base.Module, int32))(m, ce)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto gM
gx:
	g = 3
	goto c
gy:
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(rr)+48))
	if eZ == 0 {
		goto gN
	}
	e0 = 0
	if eZ == e0 {
		ch = e0
		goto aX
	}
	kG = *(*int32)(unsafe.Add(a, uint32(eZ)+36))
	if kG == 0 {
		ch = e0
		goto aX
	}
	m.StepsLeft = b - 1
	rs = Fn12227(m, kG, e)
	a = m.M
	b = m.StepsLeft
	ch = rs
aX:
	kH = base.B2i32(ch == 0)
	if ch == 0 {
		g = kH
		goto c
	}
	if l2 != 0 {
		goto gz
	}
	g = kH
	goto c
gN:
	g = 1
	goto c
gA:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(P))) = 28
	if a1 != 0 {
		goto gO
	}
	m.StepsLeft = b - 1
	rv = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	kJ = rv
gP:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = kJ
	if a0 != 0 {
		goto gQ
	}
gR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	g = 0
	goto c
gO:
	kJ = a1
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a0
	goto gR
gB:
	rx = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[rx].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto gC
aA:
	kK = 3
	if c == 0 {
		ag = kK
		goto l
	}
	rG = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[rG].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	ag = kK
	goto l
cR:
	g = 0
	goto c
cO:
	if at == 0 {
		goto I
	}
	kO = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if kO == 0 {
		goto aY
	}
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+48))
	if kP == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	kQ = Fn12227(m, kP, bo)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		e1 = kQ
		goto aZ
	}
aY:
	rK = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if rK == 1 {
		goto I
	}
	kR = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if kR == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+48))
	if kS == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	kT = Fn12227(m, kS, bo)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		e1 = kT
		goto aZ
	}
I:
	m.StepsLeft = b - 1
	rL = Fn12168(m, bo)
	a = m.M
	b = m.StepsLeft
	e1 = rL
aZ:
	rM = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[rM].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	e3 = e1
	goto cP
cQ:
	g = 0
	goto c
cM:
	k2 = 2
	goto cN
cH:
	rV = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	au = m.T0[rV].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	if au == 0 {
		j = c
		goto f
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(au))) = 24
	m.StepsLeft = b - 1
	rX = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = rX
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
	goto cI
cJ:
	g = 0
	goto c
cK:
	m.StepsLeft = b - 1
	r1 = Fn12558(m, 0, k7, e5, l3)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[r3].(func(*base.Module, int32))(m, e5)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto cL
cA:
	r7 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	av = m.T0[r7].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	if av == 0 {
		j = c
		goto f
	}
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(av))) = 23
	m.StepsLeft = b - 1
	r9 = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = r9
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	goto cB
cC:
	g = 0
	goto c
cD:
	m.StepsLeft = b - 1
	se = Fn12549(m, l3, e7)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[sg].(func(*base.Module, int32))(m, e7)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	e8 = se
	goto cE
cF:
	la = 0
	goto cG
a0:
	if fd != 0 {
		g = fd
		goto c
	}
	if l3 != 0 {
		goto gS
	}
	cj = 0
	if l2 == cj {
		g = cj
		goto c
	}
	bs = cj
	ff = cj
gT:
	sA = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Q = m.T0[sA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if Q == 0 {
		goto gU
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(Q))) = 21
	if bs != 0 {
		goto gV
	}
	m.StepsLeft = b - 1
	sE = Fn12620(m, e)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	ll = sE
gW:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ll
	if ff != 0 {
		goto gX
	}
gY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	g = 0
	goto c
cx:
	fd = -1
	goto a0
cz:
	e9 = 1
	m.StepsLeft = b - 1
	bq = Fn12254(m, bp, -1, e9)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bq == 0)|base.B2i32(bp == bq) != 0 {
		fc = e9
		goto Z
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if sp == 58 {
		goto gZ
	}
	lg = bq
g0:
	fb = lg
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	li = lh - 9
	if base.B2i32(23 < uint32(li))|base.B2i32(int32(1)<<(uint(li)%32)&8388627 == 0) != 0 {
		goto g2
	}
	fb = fb + 1
	goto g1
Z:
	fd = fc
	goto a0
gZ:
	le = 1
	lf = bq + le
	m.StepsLeft = b - 1
	fa = Fn12254(m, lf, -1, le)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(fa == 0)|base.B2i32(lf == fa) != 0 {
		fc = e9
		goto Z
	}
	lg = fa
	goto g0
g2:
	fc = base.B2i32(lh&255 != 0)
	goto Z
g3:
	fg = 0
	if br == fg {
		g = fg
		goto c
	}
	sI = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[sI].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	g = fg
	goto c
gS:
	m.StepsLeft = b - 1
	br = Fn12397(m, e, d+96)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d)+96))
	m.StepsLeft = b - 1
	fe = Fn12479(m, l3, sr)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+96))
	lj = 0
	if fe|base.B2i32(ci == lj) == lj {
		goto g4
	}
	if fe != 0 {
		goto g5
	}
	lk = 0
g6:
	if ci != 0 {
		goto g7
	}
g8:
	if l2 == 0 {
		goto g3
	}
	bs = br
	ff = lk
	goto gT
g4:
	st = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[st].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	if br == 0 {
		h = c
		goto d
	}
	sv = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[sv].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	h = c
	goto d
g5:
	sx = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	lk = sx
	goto g6
g7:
	sy = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[sy].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	goto g8
gU:
	if bs == 0 {
		j = c
		goto f
	}
	sC = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[sC].(func(*base.Module, int32))(m, bs)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	j = c
	goto f
gV:
	ll = bs
	goto gW
gX:
	m.StepsLeft = b - 1
	sG = Fn12620(m, ff)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = sG
	goto gY
P:
	if fr == 7 {
		h = c
		goto d
	}
	i = c
	goto e
cq:
	ck = e + aT
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(ck+1))))
	if sK != 97 {
		goto a1
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(ck+2))))
	if sL != 78 {
		goto a1
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ck+3))))
	if lm != 0 {
		goto g9
	}
	ln = 4
ha:
	if base.B2i32(l2 == 0)|lm != 0 {
		fr = ln
		goto P
	}
	sM = *(*int32)(unsafe.Add(a, _consts[37]))
	sN = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	r = m.T0[sN].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	if l0 == sM {
		goto hb
	}
	if r == 0 {
		j = c
		goto f
	}
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = gz
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gz
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(r))) = 14
	uO = *(*float64)(unsafe.Add(a, _consts[46]))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = uO
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	i = c
	goto e
a1:
	fi = ck
	lp = e + aT + 1
	lq = az
	goto cs
g9:
	ln = 7
	goto ha
hb:
	if r == 0 {
		j = c
		goto f
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(r))) = 13
	uN = *(*float64)(unsafe.Add(a, _consts[46]))
	*(*float32)(unsafe.Add(a, uint32(r)+8)) = base.F32_demote_f64(uN)
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	i = c
	goto e
O:
	if cm != 0 {
		goto hc
	}
	cn = e + base.B2i32(lt == 43) + aT
hd:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	switch co - 43 {
	case 0, 2:
		h = c
		goto d
	case 1:
		goto he
	default:
	}
	if co == 0 {
		h = c
		goto d
	}
he:
	lw = co - 58
	if 246 <= uint32(lw&255) {
		goto hf
	}
	fk = co
	cp = cn
hg:
	if fk&255 == 46 {
		goto hh
	}
	fn = fk
	bt = cp
	lB = 1
hi:
	if lB != 0 {
		goto hj
	}
	lC = 0
hk:
	if lC != 0 {
		h = c
		goto d
	}
	if (fn|32)&255 == 101 {
		goto hl
	}
	lG = fn
	lH = bt
hm:
	fp = lG
	fq = lH + 1
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = fp&255 - 9
	lJ = 0
	if base.B2i32(23 < uint32(lI))|base.B2i32(int32(1)<<(uint(lI)%32)&8388627 == lJ) == lJ {
		goto ho
	}
	lK = fp & 255
	if lK != 0 {
		goto hp
	}
	lL = 4
hq:
	if base.B2i32(l2 == 0)|lK != 0 {
		fr = lL
		goto P
	}
	sX = *(*int32)(unsafe.Add(a, _consts[37]))
	sY = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	q = m.T0[sY].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	if l0 == sX {
		goto hr
	}
	if q == 0 {
		j = c
		goto f
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(q))) = 14
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q + 8
	m.StepsLeft = b - 1
	s3 = Fn26254(m, e, 8672494, d+48)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	if s3 == 1 {
		goto hs
	}
	m.StepsLeft = b - 1
	Fn13100(m, q)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	h = c
	goto d
ct:
	lv = 7
	goto cu
cv:
	if n == 0 {
		j = c
		goto f
	}
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	if cm == 0 {
		uQ = *(*float64)(unsafe.Add(a, _consts[39]))
		*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uQ)
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		i = c
		goto e
	}
	uP = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uP)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
cw:
	uR = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = uR
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
hc:
	cn = lr
	goto hd
hf:
	lx = cn
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = lx + 1
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if uint32((ly-48)&255) < 10 {
		lx = fj
		goto ht
	}
	fk = ly
	cp = fj
	goto hg
hh:
	fl = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = 1
	fm = fl + lz
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cp+fl+lz))))
	if uint32((lA-48)&255) < 10 {
		fl = fm
		goto hu
	}
	fn = lA
	bt = fm + cp
	lB = base.B2i32(fm == 1)
	goto hi
hj:
	lC = base.B2i32(uint32(lw&255) <= 245)
	goto hk
hl:
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	switch sV - 43 {
	case 0, 2:
		goto hv
	default:
		lD = bt + 1
	}
hw:
	lE = lD - 1
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = lE + 1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if uint32((lF-48)&255) < 10 {
		lE = fo
		goto hx
	}
	lG = lF
	lH = fo
	goto hm
hv:
	lD = bt + 2
	goto hw
ho:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fp = sW
	fq = fq + 1
	goto hn
hp:
	lL = 7
	goto hq
hr:
	if q == 0 {
		j = c
		goto f
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(q))) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q + 8
	m.StepsLeft = b - 1
	s0 = Fn26254(m, e, 8673840, d+32)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	if s0 == 1 {
		goto hy
	}
	m.StepsLeft = b - 1
	Fn13100(m, q)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	h = c
	goto d
hy:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	i = c
	goto e
hs:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	i = c
	goto e
cl:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if uint32((lO-58)&255) < 246 {
		S = aI
		goto r
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if uint32((lP-58)&255) < 246 {
		S = aI
		goto r
	}
	lQ = lO*10 + lP
	if 551 < uint32(lQ) {
		goto hz
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if ta != 58 {
		S = aI
		goto r
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	fs = lQ*120 + 2176 | tb&-8191
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(fs)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if uint32((lR-58)&255) < 246 {
		S = aI
		goto r
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if uint32((lS-58)&255) < 246 {
		S = aI
		goto r
	}
	lT = lR*10 + lS
	if 587 < uint32(lT) {
		goto hA
	}
	lU = fs + lT<<1 - 1056
	if cq == 45 {
		goto hB
	}
	ft = lU
hC:
	lV = ft&8190 | fs&-8191
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(lV)
	if 1680 < uint32(base.I32_extend16_s(ft<<3)>>4+840) {
		S = 2
		goto r
	}
	tc = lV | 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(tc)
	fu = R + 6
	goto aw
cm:
	if cq != 0 {
		S = aI
		goto r
	}
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	s7 = s6 & 57344
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(s7)
	fu = R
	goto aw
hz:
	fv = 2
	goto ax
hA:
	fv = 2
	goto ax
hB:
	ft = 0 - lU&8190
	goto hC
co:
	fw = fw + 1
	goto cn
au:
	lW = 255
	cr = o + base.B2i32(bu&lW == 45)
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if 9 < uint32((lX-48)&lW) {
		goto b
	}
	f = k + 8
	tg = *(*int32)(unsafe.Add(a, uint32(f)))
	fx = tg
	lY = lX
	fy = -1
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < fx {
		goto b
	}
	fz = fx * 10
	*(*int32)(unsafe.Add(a, uint32(f))) = fz
	lZ = lY & 255
	if -2147483601-lZ < fz {
		goto b
	}
	l7 = 48
	cs = fz + lZ - l7
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ct = fy + 1
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(cr+fy+2))))
	if uint32((l8-l7)&255) < 10 {
		fx = cs
		lY = l8
		fy = ct
		goto hD
	}
	if uint32(ct) < 3 {
		goto b
	}
	if ct != 3 {
		goto hE
	}
hF:
	if bu&255 == 45 {
		goto hG
	}
	ma = cs
hH:
	if ma == 0 {
		goto b
	}
	mb = cr + ct
	cu = mb + 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	switch bv {
	case 0, 43, 45:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		ax = cu
		fH = bv
		goto M
	case 9, 10, 13, 32:
		goto hI
	default:
	}
	if bv == 90 {
		goto ap
	}
	ax = cu
	fH = bv
	goto M
hE:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if th == 48 {
		goto b
	}
	goto hF
hG:
	l9 = 0 - cs
	*(*int32)(unsafe.Add(a, uint32(f))) = l9
	ma = l9
	goto hH
hI:
	fA = mb + 2
	mc = bv
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mc & 255 {
	case 0:
		goto ao
	default:
		goto b
	case 9, 10, 13, 32:
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	fA = fA + 1
	mc = ti
	goto hJ
ch:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if uint32((mf-58)&255) < 246 {
		U = aJ
		goto q
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if uint32((mg-58)&255) < 246 {
		U = aJ
		goto q
	}
	mh = mf*10 + mg
	if 551 < uint32(mh) {
		goto hK
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	if tn != 58 {
		U = aJ
		goto q
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fB = mh*120 + 2176 | to&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fB)
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if uint32((mi-58)&255) < 246 {
		U = aJ
		goto q
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if uint32((mj-58)&255) < 246 {
		U = aJ
		goto q
	}
	mk = mi*10 + mj
	if 587 < uint32(mk) {
		goto hL
	}
	ml = fB + mk<<1 - 1056
	if cv == 45 {
		goto hM
	}
	fC = ml
hN:
	mm = fC&8190 | fB&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mm)
	if 1680 < uint32(base.I32_extend16_s(fC<<3)>>4+840) {
		U = 2
		goto q
	}
	tp = mm | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tp)
	fD = T + 6
	goto aq
ci:
	if cv != 0 {
		U = aJ
		goto q
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tk = tj & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tk)
	fD = T
	goto aq
hK:
	fE = 2
	goto ar
hL:
	fE = 2
	goto ar
hM:
	fC = 0 - ml&8190
	goto hN
ck:
	fG = fG + 1
	goto cj
N:
	if fR&255 != 45 {
		goto b
	}
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fQ + fS
	mB = d + 96
	fT = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if uint32((mC-58)&255) < 246 {
		cx = fS
		goto aa
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+1)))
	if uint32((mD-58)&255) < 246 {
		cx = fS
		goto aa
	}
	mE = mC*10 + mD
	if 30 < uint32(mE-529) {
		cx = 2
		goto aa
	}
	tD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = tD&-497 + mE<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(mB))) = fT + 2
	cx = 0
aa:
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy == 0 {
		goto b
	}
	mF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fU = mF & 15
	if 11 < uint32(fU-1) {
		goto b
	}
	mG = int32(uint32(mF)>>4) & 31
	fV = 0
	tE = base.I32_rem_s(cy, int32(400))
	tF = base.I32_rem_s(cy, int32(100))
	if base.B2i32(cy&3 == fV)&base.B2i32(tF != fV) != 0 {
		goto hO
	}
	mH = tE
hP:
	if mH == 0 {
		goto hQ
	}
	tH = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[44])))
	if uint32(tH) < uint32(mG) {
		goto b
	}
hR:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	switch bx {
	case 0, 43, 45:
		goto hS
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		f3 = cz
		f4 = bx
		goto ab
	case 9, 10, 13, 32:
		goto hT
	default:
	}
	if bx != 90 {
		f3 = cz
		f4 = bx
		goto ab
	}
hS:
	mJ = d + 96
	aL = 1
	X = *(*int32)(unsafe.Add(a, uint32(mJ)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch cA - 43 {
	case 0, 2:
		goto hU
	case 1:
		Y = aL
		goto t
	default:
	}
	if cA != 90 {
		goto hV
	}
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	mK = 1
	tM = tL&57344 | mK
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tM)
	fZ = X + mK
a2:
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fZ
	Y = 0
t:
	f0 = Y
a3:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if f0 != 0 {
		goto hW
	}
	f2 = f1
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	switch tQ {
	case 0:
		goto a4
	default:
		goto b
	case 9, 10, 13, 32:
		goto hY
	}
cd:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	fQ = fO
	fR = tC
	goto N
an:
	af = 9
	goto m
ca:
	fJ = ax + 4
	mq = bw
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mq & 255 {
	case 0:
		goto an
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	fJ = fJ + 1
	mq = tt
	goto hZ
cb:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if uint32((mt-58)&255) < 246 {
		W = aK
		goto p
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if uint32((mu-58)&255) < 246 {
		W = aK
		goto p
	}
	mv = mt*10 + mu
	if 551 < uint32(mv) {
		goto h0
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if ty != 58 {
		W = aK
		goto p
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fK = mv*120 + 2176 | tz&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fK)
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if uint32((mw-58)&255) < 246 {
		W = aK
		goto p
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if uint32((mx-58)&255) < 246 {
		W = aK
		goto p
	}
	my = mw*10 + mx
	if 587 < uint32(my) {
		goto h1
	}
	mz = fK + my<<1 - 1056
	if cw == 45 {
		goto h2
	}
	fL = mz
h3:
	mA = fL&8190 | fK&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mA)
	if 1680 < uint32(base.I32_extend16_s(fL<<3)>>4+840) {
		W = 2
		goto p
	}
	tA = mA | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tA)
	fM = V + 6
	goto al
cc:
	if cw != 0 {
		W = aK
		goto p
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tv = tu & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tv)
	fM = V
	goto al
h0:
	fN = 2
	goto am
h1:
	fN = 2
	goto am
h2:
	fL = 0 - mz&8190
	goto h3
cf:
	fP = fP + 1
	goto ce
hO:
	mH = fV
	goto hP
hQ:
	tG = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[45])))
	if uint32(mG) <= uint32(tG) {
		goto hR
	}
	goto b
ab:
	if f4&255 != 84 {
		goto b
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f3 + x
	mT = d + 96
	y = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((mU-58)&255) < 246 {
		B = x
		goto k
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32((mV-58)&255) < 246 {
		B = x
		goto k
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if tS != 58 {
		B = x
		goto k
	}
	mW = mU*10 + mV
	if 552 < uint32(mW) {
		goto h4
	}
	mX = mW << 9 & 15872
	tT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f5 = mX | tT&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f5
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	if uint32((mY-58)&255) < 246 {
		B = x
		goto k
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if uint32((mZ-58)&255) < 246 {
		B = x
		goto k
	}
	m0 = mY*10 + mZ
	if 587 < uint32(m0) {
		goto h5
	}
	m1 = m0<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = m1 | f5&-1032193
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if tU != 58 {
		B = x
		goto k
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if uint32((m2-58)&255) < 246 {
		B = x
		goto k
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	if uint32((m3-58)&255) < 246 {
		B = x
		goto k
	}
	gD = base.F64_convert_i32_u(m2*10 + m3 - 528)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gD
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if tV != 46 {
		goto h6
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if 9 < uint32((m4-48)&255) {
		B = x
		goto k
	}
	m5 = y + 9
	m6 = m4
	n5 = gD
	n6 = float64(1)
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = 48
	n7 = base.F64_div(n6, float64(10))
	gE = base.F64_add(base.F64_mul(base.F64_convert_i32_u(m6-m7), n7), n5)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gE
	f6 = m5 + 1
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if uint32((m8-m7)&255) < 10 {
		m5 = f6
		m6 = m8
		n5 = gE
		n6 = n7
		goto h7
	}
	m9 = f6
	c7 = gE
h8:
	na = 0
	nb = 12288
	if base.B2i32(base.B2i32(base.F64_ge(c7, float64(0)) == na)|base.B2i32(f5&nb == nb) == na)&base.F64_lt(c7, float64(60)) != 0 {
		goto a5
	}
	if mX != 4096 {
		goto h9
	}
	if m1&1032192 != 0 {
		goto ia
	}
	if base.F64_eq(c7, float64(0)) != 0 {
		goto a5
	}
	a2 = 2
B:
	if a2 != 0 {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	switch f8 - 43 {
	case 0, 2:
		goto a6
	case 1:
		gd = f7
		ge = x
		goto a7
	default:
	}
	if f8 == 90 {
		goto a6
	}
	if f8 != 0 {
		gd = f7
		ge = x
		goto a7
	}
a6:
	nc = d + 96
	aM = 1
	Z = *(*int32)(unsafe.Add(a, uint32(nc)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch cB - 43 {
	case 0, 2:
		goto ib
	case 1:
		aa = aM
		goto u
	default:
	}
	if cB != 90 {
		goto ic
	}
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	nd = 1
	t0 = tZ&57344 | nd
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t0)
	gb = Z + nd
a8:
	*(*int32)(unsafe.Add(a, uint32(nc))) = gb
	aa = 0
u:
	gc = aa
a9:
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gd = t4
	ge = base.B2i32(gc == 0)
a7:
	gf = gd
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	nn = nm - 9
	no = 0
	if base.B2i32(23 < uint32(nn))|base.B2i32(int32(1)<<(uint(nn)%32)&8388627 == no) == no {
		goto ie
	}
	if nm|(ge^1) != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if cC == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = by & 15
	if 11 < uint32(gg-1) {
		goto b
	}
	np = int32(uint32(by)>>4) & 31
	gh = 0
	t5 = base.I32_rem_s(cC, int32(400))
	t6 = base.I32_rem_s(cC, int32(100))
	if base.B2i32(cC&3 == gh)&base.B2i32(t6 != gh) != 0 {
		goto ig
	}
	nq = t5
ih:
	if nq == 0 {
		goto ii
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[44])))
	if uint32(t8) < uint32(np) {
		goto b
	}
ij:
	nr = 12288
	ns = 983040
	if base.B2i32(by&nr == nr)|base.B2i32(by&ns == ns) != 0 {
		goto ba
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ge(n8, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(n8, float64(60)) != 0 {
		goto ik
	}
ba:
	if by&1048064 != 12288 {
		goto b
	}
	uT = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ne(uT, float64(0)) != 0 {
		goto b
	}
ik:
	t9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	if uint32(base.I32_extend16_s(t9<<3)>>4+840) < 1681 {
		af = 11
		goto m
	}
	goto b
hW:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	f3 = f1
	f4 = tR
	goto ab
a4:
	af = 10
	goto m
hT:
	fW = cz + 1
	mI = bx
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mI & 255 {
	case 0:
		goto a4
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	fW = fW + 1
	mI = tI
	goto il
hU:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if uint32((mL-58)&255) < 246 {
		Y = aL
		goto t
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if uint32((mM-58)&255) < 246 {
		Y = aL
		goto t
	}
	mN = mL*10 + mM
	if 551 < uint32(mN) {
		goto im
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if tN != 58 {
		Y = aL
		goto t
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fX = mN*120 + 2176 | tO&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fX)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if uint32((mO-58)&255) < 246 {
		Y = aL
		goto t
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if uint32((mP-58)&255) < 246 {
		Y = aL
		goto t
	}
	mQ = mO*10 + mP
	if 587 < uint32(mQ) {
		goto in
	}
	mR = fX + mQ<<1 - 1056
	if cA == 45 {
		goto io
	}
	fY = mR
ip:
	mS = fY&8190 | fX&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mS)
	if 1680 < uint32(base.I32_extend16_s(fY<<3)>>4+840) {
		Y = 2
		goto t
	}
	tP = mS | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tP)
	fZ = X + 6
	goto a2
hV:
	if cA != 0 {
		Y = aL
		goto t
	}
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tK = tJ & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tK)
	fZ = X
	goto a2
im:
	f0 = 2
	goto a3
in:
	f0 = 2
	goto a3
io:
	fY = 0 - mR&8190
	goto ip
hY:
	f2 = f2 + 1
	goto hX
k:
	a2 = B
	goto B
h4:
	a2 = 2
	goto B
h5:
	a2 = 2
	goto B
h6:
	m9 = y + 8
	c7 = gD
	goto h8
a5:
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if 1680 < uint32(base.I32_extend16_s(tW<<3)>>4+840) {
		B = 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = m9
	B = 0
	goto k
h9:
	a2 = 2
	goto B
ia:
	a2 = 2
	goto B
ib:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if uint32((ne-58)&255) < 246 {
		aa = aM
		goto u
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if uint32((nf-58)&255) < 246 {
		aa = aM
		goto u
	}
	ng = ne*10 + nf
	if 551 < uint32(ng) {
		goto iq
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if t1 != 58 {
		aa = aM
		goto u
	}
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	f9 = ng*120 + 2176 | t2&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(f9)
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if uint32((nh-58)&255) < 246 {
		aa = aM
		goto u
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if uint32((ni-58)&255) < 246 {
		aa = aM
		goto u
	}
	nj = nh*10 + ni
	if 587 < uint32(nj) {
		goto ir
	}
	nk = f9 + nj<<1 - 1056
	if cB == 45 {
		goto is
	}
	ga = nk
it:
	nl = ga&8190 | f9&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(nl)
	if 1680 < uint32(base.I32_extend16_s(ga<<3)>>4+840) {
		aa = 2
		goto u
	}
	t3 = nl | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t3)
	gb = Z + 6
	goto a8
ic:
	if cB != 0 {
		aa = aM
		goto u
	}
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tY = tX & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tY)
	gb = Z
	goto a8
iq:
	gc = 2
	goto a9
ir:
	gc = 2
	goto a9
is:
	ga = 0 - nk&8190
	goto it
ie:
	gf = gf + 1
	goto id
ig:
	nq = gh
	goto ih
ii:
	t7 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[45])))
	if uint32(np) <= uint32(t7) {
		goto ij
	}
	goto b
ak:
	af = 6
	goto m
b4:
	nE = gi
	gp = dj
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch nE & 255 {
	case 0:
		goto ak
	default:
		goto b
	case 9, 10, 13, 32:
		goto iv
	}
b5:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if uint32((nw-58)&255) < 246 {
		ac = aN
		goto o
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if uint32((nx-58)&255) < 246 {
		ac = aN
		goto o
	}
	ny = nw*10 + nx
	if 551 < uint32(ny) {
		goto iw
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if uf != 58 {
		ac = aN
		goto o
	}
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	gj = ny*120 + 2176 | ug&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(gj)
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if uint32((nz-58)&255) < 246 {
		ac = aN
		goto o
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if uint32((nA-58)&255) < 246 {
		ac = aN
		goto o
	}
	nB = nz*10 + nA
	if 587 < uint32(nB) {
		goto ix
	}
	nC = gj + nB<<1 - 1056
	if cD == 45 {
		goto iy
	}
	gk = nC
iz:
	nD = gk&8190 | gj&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(nD)
	if 1680 < uint32(base.I32_extend16_s(gk<<3)>>4+840) {
		ac = 2
		goto o
	}
	uh = nD | 1
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(uh)
	gl = ab + 6
	goto ai
b6:
	if cD != 0 {
		ac = aN
		goto o
	}
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	uc = ub & 57344
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(uc)
	gl = ab
	goto ai
iw:
	gm = 2
	goto aj
ix:
	gm = 2
	goto aj
iy:
	gk = 0 - nC&8190
	goto iz
b8:
	gn = gn + 1
	goto b7
iv:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	nE = uk
	gp = gp + 1
	goto iu
bZ:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if uint32((nH-58)&255) < 246 {
		ae = aO
		goto n
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32((nI-58)&255) < 246 {
		ae = aO
		goto n
	}
	nJ = nH*10 + nI
	if 551 < uint32(nJ) {
		goto iA
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if up != 58 {
		ae = aO
		goto n
	}
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	gq = nJ*120 + 2176 | uq&-8191
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(gq)
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if uint32((nK-58)&255) < 246 {
		ae = aO
		goto n
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if uint32((nL-58)&255) < 246 {
		ae = aO
		goto n
	}
	nM = nK*10 + nL
	if 587 < uint32(nM) {
		goto iB
	}
	nN = gq + nM<<1 - 1056
	if cE == 45 {
		goto iC
	}
	gr = nN
iD:
	nO = gr&8190 | gq&-8191
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(nO)
	if 1680 < uint32(base.I32_extend16_s(gr<<3)>>4+840) {
		ae = 2
		goto n
	}
	ur = nO | 1
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(ur)
	gs = ad + 6
	goto af
b0:
	if cE != 0 {
		ae = aO
		goto n
	}
	ul = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	um = ul & 57344
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(um)
	gs = ad
	goto af
iA:
	gt = 2
	goto ag
iB:
	gt = 2
	goto ag
iC:
	gr = 0 - nN&8190
	goto iD
b2:
	gu = gu + 1
	goto b1
bW:
	nP = bC
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	g = 0
	goto c
bT:
	if l2 == 0 {
		i = c
		goto e
	}
	uz = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	C = m.T0[uz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	if C == 0 {
		j = c
		goto f
	}
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(C))) = 3
	nR = 1
	if uint32(a4) <= uint32(nR) {
		goto iE
	}
	cG = a4
iF:
	nS = 1
	if uint32(aP) <= uint32(nS) {
		goto iG
	}
	cH = aP
iH:
	nT = cG + cH + 3
	uB = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	gw = m.T0[uB].(func(*base.Module, int32) int32)(m, nT)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	if gw != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn13100(m, C)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	j = c
	goto f
bU:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	gv = gv + 1
	nQ = uy
	goto bS
iE:
	cG = nR
	goto iF
iG:
	cH = nS
	goto iH
bO:
	nV = cF - aP
	goto bP
bQ:
	nW = H
	goto bR
}
func Fn13109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, f, F, d, u, v, w, G, c, g, e, n, H, h, o int32
	var x, y, p, z, A, i, B, I, C, j, q, J, K, L, k, D int32
	var N, E, l, O, P, r int32
	s = 0
	t = -1
	if l1 == s {
		r = t
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn12620(m, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f == 0 {
		r = t
		goto a
	}
	if l2 != 0 {
		goto e
	}
f:
	d = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	v = u - 9
	if int32(1)<<(uint(v)%32)&8388627 != 0 {
		goto h
	}
	w = 0
i:
	if w != 0 {
		goto j
	}
	c = d
	g = u
	e = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g & 255 {
	case 0:
		goto k
	default:
	case 9, 10, 13, 32:
		goto l
	}
	y = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = y + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	switch z {
	case 0, 9, 10, 13, 32:
		c = p
		g = z
		e = e + 1
		goto c
	default:
		y = p
		goto m
	}
a:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
n:
	r = l
	goto a
h:
	w = base.B2i32(uint32(v) <= 23)
	goto i
j:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(G)
	d = d + 1
	goto g
k:
	A = 0
	if e == A {
		l = A
		goto d
	}
	i = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = i + 1
	if c == i {
		goto p
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		i = B
		goto o
	}
p:
	C = B - 1
	if c == C {
		l = e
		goto d
	}
	j = C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	m.StepsLeft = a - 1
	J = Fn13105(m, l0, j, q, l3, q, 1, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		l = -1
		goto d
	}
	m.StepsLeft = a - 1
	L = Fn26287(m, j)
	b = m.M
	a = m.StepsLeft
	k = L + j
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = k + 1
	if c == k {
		goto s
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N == 0 {
		k = D
		goto r
	}
s:
	E = D - 1
	if E != c {
		j = E
		goto q
	}
	l = e
d:
	O = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
l:
	n = c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(H)
	h = n + 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	x = o - 9
	if 23 < uint32(x) {
		c = h
		g = o
		goto c
	}
	if int32(1)<<(uint(x)%32)&8388627 != 0 {
		n = h
		goto t
	}
	c = h
	g = o
	goto c
}
func Fn14666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nJ, d, g, c, h5, h6, nK, nL, nM, nN, nO, fc, bs, fd, bF int32
	var fe, cl, ff, c1, fg, fh, fi, h7, h8, nP, a9, ba, bb, bc, bd, be int32
	var bf, nQ, h9, nR, nS, aW, nT, fj, bt, fk, nU, ia, ib, nV, fl, fm int32
	var ic, nW, nX, fn, nY, id, nZ, n0, n1, fo, fp, fq, fr, fs, ft, ie int32
	var n2, n3, n4, ig, bg, ih, n5, ii, ij, ik, n6, il, im, n7, n8, n9 int32
	var oa, ob, oc, od, c2, in, oe, io, ip, of, iq, og, oh, fu, oi, ir int32
	var c3, is, oj, it, iu, ok, iv, ol, om, fv, c4, iw, on, ix, iy, c5 int32
	var iz, oo, iA, iB, iC, op, fw, oq, or, c6, os, ot, c7, fx, iD, iE int32
	var c8, iF, fy, ou, ov, ow, c9, fz, iG, iH, ox, oy, oz, oA, da, iI int32
	var fA, oB, oC, oD, db, fB, iJ, iK, oE, oF, oG, oH, oI, iL, oJ, oK int32
	var iM, iN, oL, iO, E, W, iP, z, oM, fC, iQ, iR, at, oN, oO, fD int32
	var oP, iS, iT, oQ, oR, iU, oS, cm, iV, oT, oU, oV, dc, oW, oX, oY int32
	var oZ, iW, iX, o0, o1, iY, o2, o3, o4, o5, o6, o7, iZ, o8, i0, i1 int32
	var fE, i2, o9, bu, pa, cn, pb, i3, pc, pd, i4, pe, co, pf, i5, pg int32
	var cp, fF, i6, fG, ph, pi, dd, fH, i7, i8, pj, pk, de, pl, pm, pn int32
	var i9, fI, po, pp, fJ, fK, cq, df, Q, bh, pq, ja, pr, jb, jc, ps int32
	var dg, jd, dh, fL, pt, pu, je, jf, jg, pv, jh, ji, jj, jk, jl, pw int32
	var px, jm, jn, fM, di, dj, dk, fN, py, jo, jp, dl, fO, dm, dn, do int32
	var pz, pA, pB, fP, pC, pD, pE, jq, jr, js, dp, fQ, dq, fR, pF, pG int32
	var jt, ju, fS, jv, jw, jx, jy, dr, jz, jA, pH, H, u, h, o, X int32
	var aX, l, F, L, aY, aZ, jB, ds, fT, jC, pI, pJ, jD, jE, pK, pL int32
	var pM, pN, fU, pO, pP, dt, pQ, du, fV, pR, au, pS, fW, fX, fY, jF int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, jG, p1, jH, p2, p3, jI, jJ, p4 int32
	var jK, p5, p6, jL, p7, jM, p8, p9, qa, jN, jO, qb, qc, qd, jP, qe int32
	var qf, jQ, qg, qh, qi, qj, fZ, bi, qk, av, jR, ql, jS, qm, qn, qo int32
	var jT, qp, I, qq, qr, qs, jU, qt, qu, qv, qw, qx, qy, qz, qA, jV int32
	var qB, qC, qD, qE, jW, qF, qG, qH, jX, qI, qJ, jY, bv, qK, qL, f0 int32
	var jZ, f1, dv, j0, qM, qN, j1, f2, j2, f3, dw, j3, qO, qP, qQ, qR int32
	var j4, qS, qT, Y, a0, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, j5, j6, rb, rc, rd, j7, re, rf, rg, rh int32
	var ri, rj, A, B, rk, j8, j9, dx, ka, f4, rl, rm, dy, f5, kb, kc int32
	var dz, rn, ro, rp, rq, bG, bj, f6, cr, rr, f7, dA, rs, kd, dB, rt int32
	var ke, cs, ct, bk, ru, f8, rv, dC, kf, rw, f9, ga, gb, kg, rx, ry int32
	var rz, kh, ki, kj, gc, kk, dD, gd, kl, km, rA, rB, rC, rD, rE, rF int32
	var bH, bw, bI, bJ, bK, bL, bM, ge, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, cu, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, rG, kn, bx, cv int32
	var bl, J, Z, bm, cw, aw, cx, bn, cy, cz, by, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, gf, rH, rI, rJ, gg, ko, kp, C, dX, cK, bz int32
	var R, dY, cL, gh, dZ, rK, kq, d0, kr, ks, bN, d1, kt, ku, gi, kv int32
	var d2, kw, kx, rL, ky, d3, kz, rM, rN, kA, kB, rO, bO, kC, kD, kE int32
	var gj, kF, d4, kG, kH, rP, kI, d5, kJ, rQ, rR, kK, kL, rS, gk, gl int32
	var gm, kM, rT, rU, kN, d6, gn, kO, rV, rW, d7, gp, kP, rX, rY, d8 int32
	var gq, kQ, rZ, r0, kR, d9, gr, r1, r2, kS, kT, gs, r3, gt, gu, gv int32
	var kU, kV, cM, r4, r5, r6, kW, kX, gw, r7, r8, r9, v, sa, kY, sb int32
	var sc, sd, se, sf, sg, sh, gx, si, sj, sk, sl, gy, bA, bB, kZ, gz int32
	var gA, gB, k0, sm, k1, sn, cN, cO, cP, cQ, cR, cS, k2, ea, gC, eb int32
	var ec, ed, aa, ab, N, S, ac, ad, ae, K, af, G, ag, ah, ai, aj int32
	var O, ak, al, a1, am, T, an, ao, ap, aq, so, sp, sq, gD, gE, gF int32
	var gG, k3, sr, ss, k4, st, ee, gH, k5, su, sv, sw, sx, sy, k6, ef int32
	var sz, k7, bo, x, ax, P, U, bP, bQ, bR, bp, bS, V, bT, bq, bU int32
	var bV, bW, bX, a2, bC, bY, bZ, b0, b1, b2, eg, k8, gI, k9, la, sA int32
	var lb, lc, eh, sB, ld, le, lf, lg, sC, sD, gJ, gK, gL, lh, sE, sF int32
	var li, lj, lk, ll, ei, lm, sG, sH, gM, gN, gO, ln, sI, sJ, lo, lp int32
	var b3, sK, lq, lr, gP, sL, gQ, gR, gS, ls, lt, cT, sM, sN, sO, lu int32
	var lv, gT, sP, sQ, sR, w, sS, lw, sT, sU, sV, sW, sX, sY, sZ, gU int32
	var s0, s1, s2, s3, gV, bD, bE, s4, s5, lx, s6, s7, s8, s9, ly, ta int32
	var tb, lz, gW, gX, tc, lA, lB, lC, lD, lE, lF, ay, az, aA, a3, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var a4, aS, lG, td, cU, gY, gZ, g0, g1, g2, g3, b4, g4, g5, g6, g7 int32
	var g8, lH, ej, g9, ha, ek, hb, hc, te, lI, tf, tg, th, f, p, i int32
	var q, j, ar, D, aT, b5, el, r, as, em, en, br, b6, cV, b7, eo int32
	var ep, cW, eq, hd, ti, tj, tk, er, he, lJ, tl, tm, hf, tn, es, hg int32
	var lK, to, tp, et, hh, lL, tq, tr, hi, a5, ts, lM, eu, hj, lN, lO int32
	var tt, ev, tu, lP, ew, tv, lQ, tw, tx, n, hk, cX, ex, lR, hl, lS int32
	var lT, ty, lU, lV, ey, tz, lW, lX, lY, lZ, tA, tB, hm, hn, ho, l2 int32
	var tC, tD, l3, l4, l5, l6, ez, l7, tE, tF, hp, hq, hr, l8, tG, tH int32
	var l9, ma, b8, eA, hs, mb, tI, tJ, eB, ht, mc, tK, tL, eC, hu, md int32
	var tM, tN, tO, tP, tQ, tR, me, k, tS, eD, aU, cY, mf, eE, eF, hv int32
	var mg, tT, tU, eG, hw, mh, tV, tW, eH, hx, mi, tX, tY, tZ, t0, t1 int32
	var mj, mk, t2, t3, eI, ml, t4, b9, hy, mm, eJ, hz, t5, eK, hA, hB int32
	var hC, mn, t6, t7, mo, cZ, mp, mq, t8, mr, ms, t9, mt, ua, mu, mv int32
	var ub, mw, uc, ud, ue, uf, ug, mx, eL, uh, my, mz, mA, mB, mC, hD int32
	var ui, uj, mD, uk, ul, mE, eM, hE, mF, um, un, eN, hF, mG, uo, up int32
	var mH, uq, mI, hG, eO, hH, eP, ur, mJ, mK, us, mL, ut, uu, uv, y int32
	var uw, ux, uy, uz, uA, hI, uB, uC, uD, uE, uF, eQ, uG, uH, uI, uJ int32
	var uK, uL, eR, hJ, mM, mN, uM, uN, uO, mO, hK, eS, uP, hL, hM, uQ int32
	var mP, uR, uS, uT, hN, mQ, eT, mR, ca, mS, uU, eU, eV, eW, uV, uW int32
	var uX, hO, hP, mT, mU, mV, hQ, mW, uY, mX, mY, mZ, eX, uZ, u0, eY int32
	var u1, u2, u3, m0, u4, m1, u5, u6, hR, m2, eZ, m3, cb, m4, u7, e0 int32
	var e1, e2, u8, u9, va, hS, hT, m5, m6, m7, hU, m8, vb, m9, na, nb int32
	var e3, vc, vd, e4, ve, hV, hW, vf, vg, hX, cc, cd, aV, ce, cf, cg int32
	var vh, nc, vi, nd, vj, vk, e5, hY, vl, vm, vn, ne, nf, vo, vp, a6 int32
	var a7, a8, vq, vr, hZ, e6, ng, vs, vt, nh, h0, ni, vu, vv, nj, vw int32
	var e7, nk, vx, nl, nm, e8, vy, nn, no, np, vz, vA, nq, vB, vC, vD int32
	var nr, vE, h1, ns, vF, vG, nt, h2, nu, vH, nv, vI, nw, e9, vJ, nx int32
	var ny, fa, vK, nz, nA, nB, vL, vM, nC, vN, vO, vP, h3, vQ, nD, fb int32
	var vR, s, t int32
	var nE float64
	var ch, c0, ci, cj, nF, ck, h4, nG, nH, nI, vS int64
	_, _, _, _, _, _, _, _, _, _, _ = nR, oF, oV, pL, qw, qz, qB, qI, qS, q5, q7
	e = 0
	nJ = m.G0
	d = nJ - 304
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h5 - 20 {
	case 0, 30, 119:
		goto bu
	default:
		A = c
		B = d
	case 25, 26:
		goto bv
	case 29, 33, 34, 35, 36, 37, 38:
		goto r
	case 31, 32:
		goto bw
	case 40:
		goto bx
	case 56:
		goto by
	case 122:
		goto bz
	case 137:
		goto bA
	case 152:
		goto bB
	}
c:
	rk = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if rk != 0 {
		goto bC
	}
	j8 = 0
bD:
	s = j8
	t = B
b:
	m.G0 = t + 304
	m.StepsLeft = b
	return s
m:
	ge = 0
	dE = l1
	dF = ge
	dG = c
	dH = bH
	dI = d
	dJ = g
	dK = bw
	dL = ge
	dM = bI
	cu = g
	dN = bJ
	dO = bK
	dP = bL
	dQ = bM
	dR = c + 116
	dS = e
	dT = l1 + 44
	dU = base.B2i32(bw == ge)
	dV = e
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if dW == 0 {
		goto bF
	}
	rG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if rG <= 0 {
		goto bG
	}
	kn = 0
	bx = dE
	cv = dF
	bl = dG
	J = dW + 8
	Z = dH
	bm = dI
	cw = dJ
	aw = dK
	cx = dL
	bn = dM
	cy = kn
	cz = cu
	by = dN
	cA = dO
	cB = dP
	cC = dQ
	cD = dR
	cE = dS
	cF = dT
	cG = dU
	cH = dW
	cI = kn
	cJ = dV
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if rH&64 != 0 {
		goto bI
	}
	if aw == 0 {
		bo = bx
		x = cv
		ax = bl
		P = J
		U = Z
		bP = bm
		bQ = cw
		bR = aw
		bp = cx
		bS = bn
		V = cy
		bT = cz
		bq = by
		bU = cA
		bV = cB
		bW = cC
		bX = cD
		a2 = gf
		bC = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		goto s
	}
	aa = bx
	ab = cv
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = cx
	G = bn
	ag = cy
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = cE
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
bJ:
	if G == 0 {
		goto ar
	}
	so = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	if so != O {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	if O != 0 {
		goto ar
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if sp != 42 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if sq != 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
ar:
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gD != 0 {
		goto bK
	}
	st = *(*int32)(unsafe.Add(a, uint32(a1)))
	ee = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ee+K))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ee+st))))
	if gH == k5 {
		goto bM
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[48]))))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+uint32(_consts[48]))))
	if su != sv {
		goto bN
	}
bO:
	ee = ee + 1
	goto bL
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	rE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = rE
	bw = e
	bI = e
	bJ = rF
	bK = l1
	bL = e
	bM = l1 + 28
	goto m
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dx&40 == 0 {
		goto z
	}
	if dx&32 != 0 {
		f4 = 8495822
		goto as
	}
	if dx&4 != 0 {
		f4 = 8475499
		goto as
	}
	if dx&8 != 0 {
		goto bP
	}
	ka = 8509235
bQ:
	f4 = ka
as:
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = f4
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 8540073
	m.StepsLeft = b - 1
	Fn13985(m, c, 8526951, d+240)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = l1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if f5&81920 != 0 {
		goto z
	}
	if f5&3 == 0 {
		goto bS
	}
bT:
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if kc != 0 {
		dy = kc
		goto bR
	}
z:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if rn == 60 {
		goto bU
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	rp = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = rp
	bj = ro
	f6 = rq
bV:
	cr = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(rr) < 2 {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if f7 == 0 {
		goto L
	}
	dA = f7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = *(*int32)(unsafe.Add(a, uint32(dA)))
	if bj == rs {
		goto bX
	}
	kd = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if kd != 0 {
		dA = kd
		goto bW
	}
bY:
	dB = f7
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int32)(unsafe.Add(a, uint32(dB)))
	if f6 == rt {
		goto b0
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if ke != 0 {
		dB = ke
		goto bZ
	}
L:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	ct = l1 + 28
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 0 {
		goto b1
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if ru&6 != 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if f8 <= 0 {
		goto b3
	}
	rv = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	dC = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = rv + dC<<4
	rw = *(*int32)(unsafe.Add(a, uint32(kf)))
	f9 = bG
	ga = rw
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if gb == kg {
		goto b6
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[48]))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+uint32(_consts[48]))))
	if ry != rz {
		goto b7
	}
b8:
	kh = 1
	f9 = f9 + kh
	ga = ga + kh
	goto b5
bB:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if iM&16777216 != 0 {
		goto b9
	}
	E = e
ca:
	W = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != 0 {
		goto cb
	}
	fC = e
cc:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+80)))
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W&262144 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	at = Fn14161(m, iP, iR, fC, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if at == 0 {
		goto cf
	}
	iT = *(*int32)(unsafe.Add(a, uint32(at)+20))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	if oQ&4 == 0 {
		goto M
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oR | 524288
	if fC == 2 {
		goto cg
	}
	oY = *(*int32)(unsafe.Add(a, uint32(at)+32))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(oY))))
	if oZ == 117 {
		goto ch
	}
	iW = 125829120
ci:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = iW
M:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	o0 = *(*int32)(unsafe.Add(a, uint32(iX)+372))
	if o0 == 0 {
		goto N
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+201)))
	if o1 != 0 {
		goto N
	}
	iY = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	m.StepsLeft = b - 1
	o3 = Fn14532(m, c, 31, iY, o2, iY)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	switch o3 {
	case 0:
		goto N
	case 1:
		goto cj
	default:
	}
ck:
	o7 = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o7)
	s = 1
	t = d
	goto b
bu:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ox&16 == 0 {
		A = c
		B = d
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h5 == 20 {
		goto cl
	}
cm:
	da = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if da&46 != 0 {
		goto cn
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	oF = Fn14402(m, l0, oE)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
A:
	oH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if oH != oy {
		goto co
	}
cp:
	oK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = oK | 64
	A = c
	B = d
	goto c
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if c8&46 == 0 {
		A = c
		B = d
		goto c
	}
	if c8&32 != 0 {
		fy = 8495822
		goto at
	}
	if c8&4 != 0 {
		fy = 8475499
		goto at
	}
	if c8&8 != 0 {
		goto cq
	}
	iF = 8509235
cr:
	fy = iF
at:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = fy
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8488642
	m.StepsLeft = b - 1
	Fn13985(m, c, 8526951, d+112)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = l1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if fz&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fz&3 == 0 {
		goto ct
	}
cu:
	iH = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if iH != 0 {
		c9 = iH
		goto cs
	}
	A = c
	B = d
	goto c
r:
	oc = *(*int32)(unsafe.Add(a, uint32(c)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+83)))
	if od != 0 {
		A = c
		B = d
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if in == 176 {
		goto cv
	}
	io = in
cw:
	ip = io & 255
	if ip != 177 {
		goto cx
	}
	iq = c2
cy:
	og = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	fu = oh
cz:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if oi == 49 {
		goto cA
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if iz == 176 {
		goto cB
	}
	iA = iz
cC:
	iB = iA & 255
	if iB == 177 {
		fw = c5
		goto O
	}
	if iB == 139 {
		iC = c5
		goto au
	}
	c6 = 1
P:
	if c6 == fu {
		A = c
		B = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn13985(m, c, 8785891, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = l1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if fx&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fx&3 == 0 {
		goto cE
	}
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if iE != 0 {
		c7 = iE
		goto cD
	}
	A = c
	B = d
	goto c
bv:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ig == 0 {
		goto r
	}
	bg = ig
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if ih&532480 != 0 {
		goto cH
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	il = n6
cI:
	im = il & 255
	if base.B2i32(im != 171)&base.B2i32(im != 60) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	n7 = Fn14666(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 == 2 {
		s = 2
		t = d
		goto b
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if n9 != 171 {
		goto r
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(oa)
	ob = 175
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ob)
	s = 0
	t = d
	goto b
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fc == 0 {
		a9 = e
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	if fd == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if fe == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = e
		be = e
		bf = e
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if fg == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	if fi == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if h8 == 0 {
		a9 = bs
		ba = c1
		bb = h7
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	nP = *(*int32)(unsafe.Add(a, uint32(h8)+16))
	a9 = bs
	ba = c1
	bb = h7
	bc = bF
	bd = cl
	be = nP
	bf = fh
i:
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h9 != 0 {
		goto cJ
	}
cK:
	aW = 1
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(aW) < uint32(nT) {
		s = aW
		t = d
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = fj
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 2 <= uint32(fk-173) {
		goto cM
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bt = n4
	goto cL
by:
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = nK
	nL = 17576
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(nL)
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	nN = nM - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(h6)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = nO
	A = c
	B = d
	goto c
cJ:
	m.StepsLeft = b - 1
	nR = Fn14111(m, l0, h9)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS == 0 {
		goto cK
	}
a:
	m.StepsLeft = b
	return 0
cM:
	if fk == 176 {
		goto cN
	}
	ia = fk
cO:
	ib = ia & 255
	switch ib - 154 {
	case 0, 1, 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		s = aW
		t = d
		goto b
	case 14:
		goto cP
	default:
	}
	if ib != 118 {
		s = aW
		t = d
		goto b
	}
t:
	fn = g
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+26)))
	if nY&16 == 0 {
		s = aW
		t = d
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if id != 0 {
		fn = id
		goto cQ
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(nZ == 52)
	n0 = 156
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n0)
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n1 | 2048
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = nQ
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fo == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fo)+16)) = a9
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if fp == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+16)) = bc
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if fq == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fq)+16)) = bd
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	if fr == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+16)) = ba
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if fs == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = bf
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	if ft == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = bb
	ie = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if ie == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ie)+16)) = be
j:
	if fj != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	s = aW
	t = d
	goto b
cP:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+6)))
	if nV&32 != 0 {
		s = aW
		t = d
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	if fl == 0 {
		s = aW
		t = d
		goto b
	}
	fm = int32(*(*int16)(unsafe.Add(a, uint32(bt)+32)))
	if fm < 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if ic == 0 {
		goto t
	}
	nW = int32(*(*int16)(unsafe.Add(a, uint32(fl)+34)))
	if nW <= fm {
		goto t
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ic+fm*12)+4)))
	if nX&15 == 0 {
		s = aW
		t = d
		goto b
	}
	goto t
cN:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	ia = nU
	goto cO
cR:
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn13927(m, n2, fj)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto cS
cH:
	if ih&524288 != 0 {
		goto cT
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ii != 114 {
		il = ii
		goto cI
	}
	ij = bg + 12
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 0 {
		bg = ik
		goto cG
	}
	goto r
cT:
	n5 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	ij = n5 + 8
	goto cU
cv:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
	io = oe
	goto cw
cx:
	if ip != 139 {
		fu = 1
		goto cz
	}
	of = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	iq = of
	goto cy
O:
	oq = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	c6 = or
	goto P
au:
	op = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	fw = op
	goto O
cA:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if is == 176 {
		goto cV
	}
	it = is
cW:
	iu = it & 255
	if iu != 177 {
		goto cX
	}
	iv = c3
cY:
	ol = *(*int32)(unsafe.Add(a, uint32(iv)+20))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	fv = om
cZ:
	if fv != fu {
		c6 = fv
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ir)+24))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if iw == 176 {
		goto c0
	}
	ix = iw
c1:
	iy = ix & 255
	if iy == 139 {
		iC = c4
		goto au
	}
	if iy == 177 {
		fw = c4
		goto O
	}
	c6 = 1
	goto P
cV:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	it = oj
	goto cW
cX:
	if iu != 139 {
		fv = 1
		goto cZ
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	iv = ok
	goto cY
c0:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
	ix = on
	goto c1
cB:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
	iA = oo
	goto cC
c2:
	if fx&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ot)+68)) = iD
	A = c
	B = d
	goto c
cE:
	iD = *(*int32)(unsafe.Add(a, uint32(c7)+36))
	if 0 < iD {
		goto c2
	}
	goto cF
cq:
	iF = 8496639
	goto cr
c3:
	if fz&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ow)+68)) = iG
	A = c
	B = d
	goto c
ct:
	iG = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	if 0 < iG {
		goto c3
	}
	goto cu
cl:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oA = oz | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oA)
	goto cm
cn:
	if da&32 != 0 {
		fA = 8495822
		goto av
	}
	if da&4 != 0 {
		fA = 8475499
		goto av
	}
	if da&8 != 0 {
		goto c4
	}
	iI = 8509235
c5:
	fA = iI
av:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = fA
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8515412
	m.StepsLeft = b - 1
	Fn13985(m, c, 8526951, d+96)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	db = l1
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if fB&81920 != 0 {
		goto A
	}
	if fB&3 == 0 {
		goto c7
	}
c8:
	iK = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if iK != 0 {
		db = iK
		goto c6
	}
	goto A
c4:
	iI = 8496639
	goto c5
c9:
	if fB&1073741824 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(oD)+68)) = iJ
	goto A
c7:
	iJ = *(*int32)(unsafe.Add(a, uint32(db)+36))
	if 0 < iJ {
		goto c9
	}
	goto c8
co:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI | 64
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oJ = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = oJ | 536870912
	goto cp
b9:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+16)))
	if oL != 167 {
		goto da
	}
	iO = 0
db:
	E = iO
	goto ca
da:
	iO = iN
	goto db
cb:
	oM = *(*int32)(unsafe.Add(a, uint32(z)))
	fC = oM
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iM | 1073741824
	goto ce
e:
	if X == 0 {
		goto u
	}
	jB = *(*int32)(unsafe.Add(a, uint32(X)))
	if jB <= 0 {
		goto u
	}
	ds = jB
	fT = X + 8
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int32)(unsafe.Add(a, uint32(fT)))
	if jC != 0 {
		goto dd
	}
	if ds < 2 {
		goto u
	}
de:
	ds = ds - 1
	fT = fT + 16
	goto dc
aw:
	pH = *(*int32)(unsafe.Add(a, uint32(dr)+24))
	*(*int32)(unsafe.Add(a, uint32(dr)+24)) = pH & (base.B2i32(fS == 0) ^ -16385)
	H = jt
	u = ju
	h = fS
	o = jv
	X = jw
	aX = jx
	l = jy
	F = dr
	L = jz
	aY = jA
	aZ = 1
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l1
	m.StepsLeft = b - 1
	Fn13985(m, c, fR, d+48)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pG + 1
	if fQ != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dp
		jy = d
		dr = g
		jz = dq
		jA = W
		goto aw
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dp
	l = d
	F = g
	L = dq
	aY = W
	aZ = 0
	goto e
ax:
	dp = jq
	fQ = jr
	dq = js
	fR = 9027424
	goto Q
ay:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pz&1 != 0 {
		goto df
	}
	fP = 0
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pC == fP {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dn
		l = d
		F = g
		L = do
		aY = W
		aZ = fP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn13985(m, c, 9027488, d+16)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pE + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = fP
	goto e
dg:
	if fO != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dl
		jy = d
		dr = g
		jz = dm
		jA = W
		goto aw
	}
	dn = dl
	do = dm
	goto ay
dh:
	if cq != 0 {
		dn = bh
		do = Q
		goto ay
	}
	jq = bh
	jr = jm
	js = Q
	goto ax
az:
	if jp != 0 {
		goto dg
	}
	jq = dl
	jr = fO
	js = dm
	goto ax
R:
	py = *(*int32)(unsafe.Add(a, uint32(c)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(py)+201)))
	if base.B2i32(jo == 0)|fN&base.B2i32(jo == 2) != 0 {
		dp = di
		fQ = dj
		dq = dk
		fR = 8855236
		goto Q
	}
	jp = fM
	dl = di
	fO = dj
	dm = dk
	goto az
aA:
	if df != 0 {
		goto di
	}
	jm = 0
	if fK != 0 {
		goto dh
	}
	fM = cq
	di = bh
	dj = jm
	dk = Q
	fN = e
	goto R
dj:
	je = 1
	fM = je
	di = jb
	dj = e
	dk = jc
	fN = je
	goto R
aB:
	fL = 1
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pt&fL != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pu != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dg
	l = d
	F = g
	L = dh
	aY = W
	aZ = jd
	goto e
dk:
	jb = c + 242
	jc = 0
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(ps) < 2 {
		goto dj
	}
	dg = jb
	jd = base.B2i32(iT != 0)
	dh = jc
	goto aB
aC:
	bh = c + 242
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if 2 <= uint32(pq) {
		dg = bh
		jd = df
		dh = Q
		goto aB
	}
	ja = 0
	if base.B2i32(Q == ja)|base.B2i32(E == ja) != 0 {
		goto aA
	}
	pr = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if pr != 0 {
		goto aA
	}
	dp = bh
	fQ = df
	dq = Q
	fR = 8588917
	goto Q
cf:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	fD = Fn14161(m, oO, iR, -2, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	iS = 0
	fK = base.B2i32(fD != iS)
	cq = base.B2i32(fD == iS)
	df = e
	Q = fD
	goto aC
cg:
	iU = *(*int32)(unsafe.Add(a, uint32(z)+24))
	oS = m.G0
	cm = oS - 16
	m.G0 = cm
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = -4616189618054758400
	iV = -1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if oT != 154 {
		dc = iV
		goto aD
	}
	oU = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	m.StepsLeft = b - 1
	oV = Fn14183(m, oU, cm+8)
	a = m.M
	b = m.StepsLeft
	nE = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	if base.F64_gt(nE, float64(1)) != 0 {
		dc = iV
		goto aD
	}
	dc = base.I32_trunc_sat_f64_s(base.F64_mul(nE, float64(1.34217728e+08)))
aD:
	m.G0 = cm + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dc
	if 0 <= dc {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1
	m.StepsLeft = b - 1
	Fn13985(m, c, 8995264, d+80)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oX + 1
	goto M
ch:
	iW = 8388608
	goto ci
N:
	iZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if iZ&1048576 == 0 {
		goto dl
	}
dm:
	i0 = 0
	if z == i0 {
		goto aE
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if i1 <= 0 {
		goto aE
	}
	fE = z + 8
	i2 = i1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	bu = o9
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = pa | -2147483648
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(cn) <= 138 {
		goto dp
	}
	switch cn - 158 {
	case 0:
		i3 = bu
		goto dq
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto S
	case 15:
		goto T
	default:
	}
	if cn != 139 {
		goto S
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	i3 = pb
dq:
	pc = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	m.StepsLeft = b - 1
	Fn14737(m, pc, i0)
	a = m.M
	b = m.StepsLeft
dr:
	i4 = i2 - 1
	if i4 != 0 {
		fE = fE + 16
		i2 = i4
		goto dn
	}
aE:
	pe = *(*int32)(unsafe.Add(a, uint32(at)+4))
	co = pe
ds:
	if co&10240 != 0 {
		goto dt
	}
du:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if co&2048 == 0 {
		goto dv
	}
	pk = i5 & 46
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(pk)
	de = co
aF:
	if de&262144 == 0 {
		goto aG
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if pl != 0 {
		goto aG
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm)+24)))
	if pn&32 == 0 {
		goto dk
	}
aG:
	i9 = 0
	if de&2621440 == i9 {
		goto dw
	}
	fI = 1
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(fI) < uint32(po) {
		fJ = fI
		goto aH
	}
	m.StepsLeft = b - 1
	Fn14708(m, c, l1, at)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	fJ = fI
aH:
	fK = 1
	cq = fJ
	df = base.B2i32(iT != i9)
	Q = at
	goto aC
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1
	m.StepsLeft = b - 1
	Fn13985(m, c, 8855258, d - -64)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o6 + 1
	goto ck
dl:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 <= o8 {
		co = iZ
		goto ds
	}
	goto dm
T:
	pd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bu = pd
	goto do
S:
	goto dr
dp:
	if cn == 36 {
		goto T
	}
	if cn != 114 {
		goto S
	}
	goto T
dt:
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pf | 1048576
	goto du
dv:
	if i5&42 == 0 {
		de = co
		goto aF
	}
	pg = m.G0
	cp = pg - 16
	m.G0 = cp
	fF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if fF&32 != 0 {
		fG = 8495822
		goto aI
	}
	if fF&4 != 0 {
		fG = 8475499
		goto aI
	}
	if fF&8 != 0 {
		goto dx
	}
	i6 = 8509235
dy:
	fG = i6
aI:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(cp))) = 8494733
	m.StepsLeft = b - 1
	Fn13985(m, c, 8526951, cp)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if l1 == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = l1
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if fH&81920 != 0 {
		goto B
	}
	if fH&3 == 0 {
		goto dA
	}
dB:
	i8 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if i8 != 0 {
		dd = i8
		goto dz
	}
B:
	m.G0 = cp + 16
	pj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	de = pj
	goto aF
dx:
	i6 = 8496639
	goto dy
dC:
	if fH&1073741824 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(pi)+68)) = i7
	goto B
dA:
	i7 = *(*int32)(unsafe.Add(a, uint32(dd)+36))
	if 0 < i7 {
		goto dC
	}
	goto dB
dw:
	fJ = 1
	goto aH
dD:
	jn = 1
	if fK != 0 {
		jp = cq
		dl = bh
		fO = jn
		dm = Q
		goto az
	}
	fM = cq
	di = bh
	dj = jn
	dk = Q
	fN = e
	goto R
di:
	jf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	jg = 1
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jh = pv & 65536
	if jh != 0 {
		goto dE
	}
	ji = jg
dF:
	jj = 0
	if base.B2i32(E == jj)|jf&16384 != 0 {
		goto dG
	}
	jk = 1
dH:
	if jk == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if E|jh != 0 {
		goto dI
	}
	jl = 8688489
dJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	m.StepsLeft = b - 1
	Fn13985(m, c, 9027396, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = px + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = bh
	l = d
	F = g
	L = Q
	aY = W
	aZ = e
	goto e
dE:
	ji = E
	goto dF
dG:
	jk = base.B2i32(jf&jg == 0) | base.B2i32(ji == jj)
	goto dH
dI:
	jl = 8417660
	goto dJ
df:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	m.StepsLeft = b - 1
	Fn13985(m, c, 9027538, d+32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pB + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = 0
	goto e
u:
	jD = 1
	if aZ == 0 {
		s = jD
		t = l
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if jE != 0 {
		goto dK
	}
dL:
	if h == 0 {
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if pN != 0 {
		goto aJ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(F)+32))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32(pO) <= 1 {
		goto dM
	}
dN:
	qv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	qw = Fn14403(m, H, qv)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	qz = Fn14403(m, H, qy)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if jV != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn14731(m, fU, h)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = qE | 32768
C:
	rj = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = rj | aY&16385
	s = jD
	t = l
	goto b
dd:
	m.StepsLeft = b - 1
	pI = Fn14111(m, H, jC)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if pI != 0 {
		goto u
	}
	if 1 < ds {
		goto de
	}
	goto u
dK:
	pK = *(*int32)(unsafe.Add(a, uint32(jE)+20))
	m.StepsLeft = b - 1
	pL = Fn14403(m, H, pK)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto dL
aJ:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(jW)
	qF = 169
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qG&1 == jW {
		goto aK
	}
	qH = *(*int32)(unsafe.Add(a, uint32(u)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(qH)+40))
	if jX == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	qI = Fn14111(m, H, jX)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
aK:
	if F == 0 {
		goto C
	}
	jY = l + 256
	bv = F
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(jY))) = c0
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+272)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+280)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+288)) = c0
	*(*int32)(unsafe.Add(a, uint32(l)+276)) = 8668
	*(*int32)(unsafe.Add(a, uint32(l)+280)) = 8669
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = 8670
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = qK
	*(*int32)(unsafe.Add(a, uint32(l)+296)) = l + 248
	qL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = qL
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if f0 == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if jZ <= 0 {
		goto v
	}
	f1 = f0 + 8
	dv = jZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if j0 != 0 {
		goto dS
	}
	if dv < 2 {
		goto v
	}
dT:
	f1 = f1 + 16
	dv = dv - 1
	goto dR
dM:
	if fU != 0 {
		goto dU
	}
	dt = 0
dV:
	pQ = m.G0
	du = pQ - 16
	m.G0 = du
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if fV == 0 {
		goto aL
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if pR != 0 {
		goto aL
	}
	if dt != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(du))) = fV
	m.StepsLeft = b - 1
	Fn13985(m, o, 8528915, du)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
dY:
	m.G0 = du + 16
	qt = *(*int32)(unsafe.Add(a, uint32(o)))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+83)))
	if qu != 0 {
		A = o
		B = l
		goto c
	}
	goto dN
dU:
	pP = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	dt = pP
	goto dV
aM:
	if jP&255 != 90 {
		goto U
	}
	qe = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if qe == 0 {
		goto dZ
	}
d0:
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jQ != 0 {
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	Fn13985(m, o, 8600978, 0)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = L
	goto dY
aL:
	m.StepsLeft = b - 1
	Fn14525(m, o, h, dt)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	jP = qd
	goto aM
dW:
	au = dt
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(au)))
	fW = fV
	fX = pS
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if fY == jF {
		goto d5
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[48]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[48]))))
	if p9 != qa {
		goto d6
	}
d7:
	jN = 1
	fW = fW + jN
	fX = fX + jN
	goto d4
d6:
	jO = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if jO != 0 {
		au = jO
		goto d3
	}
	goto dX
d5:
	if fY != 0 {
		goto d7
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)))
	pU = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	pV = Fn14570(m, pT, pU, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = pV
	pX = *(*int32)(unsafe.Add(a, uint32(o)))
	pY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	pZ = Fn14570(m, pX, pY, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pZ
	jG = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if jG != 0 {
		goto d8
	}
	jI = 0
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if jJ != 0 {
		goto ea
	}
	jL = 0
eb:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = jL
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+17)))
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(p7)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jM)
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+20)))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(p8)
	jP = jM
	goto aM
d8:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)))
	jH = 0
	m.StepsLeft = b - 1
	p2 = Fn14551(m, p1, jG, jH, jH)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	jI = p2
	goto d9
ea:
	p4 = *(*int32)(unsafe.Add(a, uint32(o)))
	jK = 0
	m.StepsLeft = b - 1
	p5 = Fn14551(m, p4, jJ, jK, jK)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	jL = p5
	goto eb
U:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if qi&1 == 0 {
		goto w
	}
	qj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if qj == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn13985(m, o, 8494385, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto w
dZ:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if qf == 0 {
		goto U
	}
	goto d0
d1:
	qg = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if qg == 1 {
		goto U
	}
	goto d2
f:
	jR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if jR != 0 {
		goto ed
	}
ee:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if jS != 0 {
		goto ef
	}
eg:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	qn = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(qn)
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(qo)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(jT)
	qp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(qp)
	if jT != 87 {
		goto w
	}
	m.StepsLeft = b - 1
	I = Fn13946(m, fZ, 52)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if I != 0 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	goto w
ej:
	if bi == 25017129 {
		av = 25017200
		goto f
	}
	if bi == 25017140 {
		av = 25017216
		goto f
	}
	if bi == 25017145 {
		av = 25017232
		goto f
	}
	if bi == 25017158 {
		av = 25017248
		goto f
	}
	if bi == 25017168 {
		av = 25017264
		goto f
	}
	if bi == 25017174 {
		av = 25017280
		goto f
	}
	if bi != 25017179 {
		goto w
	}
	av = 25017296
	goto f
ec:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if bi != 25017118 {
		goto ej
	}
	av = 25017184
	goto f
ed:
	m.StepsLeft = b - 1
	Fn13927(m, fZ, jR)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn13927(m, fZ, jS)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto eg
eh:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = ch
	*(*int64)(unsafe.Add(a, uint32(I))) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ch
	qr = 65535
	*(*uint16)(unsafe.Add(a, uint32(I)+34)) = uint16(qr)
	qs = 156
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(qs)
	jU = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 276826112
	goto ei
dO:
	m.StepsLeft = b - 1
	qB = Fn14111(m, H, jV)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto dP
ek:
	if L == 0 {
		goto C
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rg = re + rf
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rg)
	rh = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = rh | (ri&134221824 ^ 134217744)
	goto C
v:
	j1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if j1 == 0 {
		goto n
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	if f2 == 0 {
		goto n
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if j2 <= 0 {
		goto n
	}
	f3 = f2 + 8
	dw = j2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if j3 != 0 {
		goto em
	}
	if dw < 2 {
		goto n
	}
en:
	f3 = f3 + 16
	dw = dw - 1
	goto el
dS:
	m.StepsLeft = b - 1
	qM = Fn14111(m, l+272, j0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if qM != 0 {
		goto v
	}
	if 1 < dv {
		goto dT
	}
	goto v
n:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qQ&1 == 0 {
		goto aN
	}
	qR = *(*int32)(unsafe.Add(a, uint32(u)+44))
	j4 = *(*int32)(unsafe.Add(a, uint32(qR)+40))
	if j4 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qS = Fn14111(m, l+272, j4)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
aN:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if Y == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	qU = *(*int32)(unsafe.Add(a, uint32(a0)+364))
	if uint32(qU) <= uint32(Y) {
		goto aO
	}
	qV = *(*int32)(unsafe.Add(a, uint32(a0)+356))
	if uint32(qV) <= uint32(Y) {
		goto eo
	}
	qX = *(*int32)(unsafe.Add(a, uint32(a0)+360))
	if uint32(Y) < uint32(qX) {
		goto aO
	}
	qY = *(*int32)(unsafe.Add(a, uint32(a0)+344))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qY
	*(*int32)(unsafe.Add(a, uint32(a0)+344)) = Y
D:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+292)))
	j6 = 0
	if base.B2i32(j5 == j6)|j5&1 == j6 {
		goto ep
	}
	goto ek
em:
	m.StepsLeft = b - 1
	qO = Fn14111(m, l+272, j3)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if qO != 0 {
		goto n
	}
	if 1 < dw {
		goto en
	}
	goto n
aO:
	qZ = *(*int32)(unsafe.Add(a, uint32(a0)+536))
	if qZ != 0 {
		goto eq
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if q1 != 0 {
		goto er
	}
es:
	q9 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[q9].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto D
eo:
	qW = *(*int32)(unsafe.Add(a, uint32(a0)+352))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qW
	*(*int32)(unsafe.Add(a, uint32(a0)+352)) = Y
	goto D
eq:
	m.StepsLeft = b - 1
	Fn13926(m, a0, Y)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto D
er:
	q2 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	q3 = m.T0[q2].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = 75669840
	q6 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = q6 - q3
	q7 = 75669876
	q8 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = q8 - 1
	goto es
ep:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rd = rb + rc + 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rd)
	j7 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if j7 != 0 {
		bv = j7
		goto dQ
	}
	goto C
bC:
	j8 = 2
	goto bD
bP:
	ka = 8496639
	goto bQ
et:
	if f5&1073741824 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(rm)+68)) = kb
	goto z
bS:
	kb = *(*int32)(unsafe.Add(a, uint32(dy)+36))
	if 0 < kb {
		goto et
	}
	goto bT
bU:
	bG = e
	bj = dz
	f6 = j9
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(dA))) = l1
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(dB))) = l1 + 44
	goto L
b1:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
b2:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
aP:
	dD = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[54]))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dD+bG))))
	if gd == kl {
		goto ev
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[48]))))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+uint32(_consts[48]))))
	if rC != rD {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = kk
		bM = ct
		goto m
	}
ew:
	dD = dD + 1
	goto eu
aQ:
	if f8 != kj {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = gc
		bM = ct
		goto m
	}
	kk = gc
	goto aP
b3:
	kj = 0
	gc = e
	goto aQ
ex:
	kk = e
	goto aP
b7:
	ki = dC + 1
	if ki != f8 {
		dC = ki
		goto b4
	}
	goto ex
b6:
	if gb != 0 {
		goto b8
	}
	rx = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kj = dC
	gc = rx
	goto aQ
ev:
	if gd != 0 {
		goto ew
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	rA = *(*int32)(unsafe.Add(a, uint32(km)))
	rB = *(*int32)(unsafe.Add(a, uint32(km)+12))
	bH = cs
	bw = cr
	bI = rA
	bJ = bk
	bK = bj
	bL = rB
	bM = ct
	goto m
o:
	vq = *(*int32)(unsafe.Add(a, uint32(as)+372))
	if vq == 0 {
		goto g
	}
	if a6 != 0 {
		goto ey
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(a8 == 0)|base.B2i32(h1 != 168)&base.B2i32(h1 != 78) != 0 {
		goto g
	}
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(i)))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+16))
	nt = -1
	h2 = vG + 12
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = nt + 1
	vH = *(*int32)(unsafe.Add(a, uint32(h2)))
	if vH != a8 {
		nt = nu
		h2 = h2 + 16
		goto ez
	}
	if h1 == 78 {
		ny = b6
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ns)))
	if nv <= 0 {
		goto g
	}
	vI = *(*int32)(unsafe.Add(a, uint32(br)))
	nw = nv
	e9 = ns + 16
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	if vI == vJ {
		ny = e9
		goto aR
	}
	nx = nw - 1
	if nx != 0 {
		nw = nx
		e9 = e9 + 48
		goto eA
	}
g:
	h3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = vQ + h3
	if ar == a7 {
		s = h3
		t = j
		goto b
	}
	nD = ar
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(nD)+12))
	vR = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = vR + 1
	if fb != a7 {
		nD = fb
		goto eB
	}
	s = h3
	t = j
	goto b
p:
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if vh&129 == 0 {
		goto eC
	}
eD:
	if aV == 0 {
		goto aS
	}
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= e5 {
		goto eE
	}
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+13)))
	vp = vo | 32768
	*(*uint16)(unsafe.Add(a, uint32(aV)+13)) = uint16(vp)
aS:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cg)
	if cc == 0 {
		s = 2
		t = j
		goto b
	}
	a6 = cd
	a7 = ce
	a8 = cf
	goto o
eF:
	hL = *(*int32)(unsafe.Add(a, uint32(br)))
	if hL == 2 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if u2&8 != 0 {
		goto eH
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	if k < 0 {
		goto eI
	}
	hV = 1
	if 31 < uint32(k) {
		goto eJ
	}
	hW = hV << (uint(k) % 32)
eK:
	if hL == 0 {
		goto eL
	}
	vg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = vg | hW
	hX = hV
aT:
	cc = hX
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 78
	goto p
V:
	if p != 0 {
		goto eM
	}
eN:
	if eP != 0 {
		goto eO
	}
	eQ = 8716367
eP:
	if b5 != 0 {
		goto eQ
	}
	if hH == 0 {
		goto eR
	}
	if eP == 0 {
		goto aU
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if uI&128 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = 8605924
	m.StepsLeft = b - 1
	Fn13985(m, i, 8930713, j+176)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
W:
	if f == 0 {
		goto E
	}
	uL = *(*int32)(unsafe.Add(a, uint32(i)))
	eR = f
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if hJ&81920 != 0 {
		goto E
	}
	if hJ&3 == 0 {
		goto eT
	}
eU:
	mN = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if mN != 0 {
		eR = mN
		goto eS
	}
E:
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+27)))
	uN = uM | 256
	*(*uint16)(unsafe.Add(a, uint32(i)+27)) = uint16(uN)
	uO = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = uO + 1
	mO = 0
	cc = mO
	cd = mO
	aV = aT
	ce = eO
	cf = aU
	cg = 122
	goto p
aV:
	mI = 1
	hG = mB
	eO = 0
	hH = mI
	eP = mI
	goto V
aW:
	uq = 171
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(uq)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hD | mH
	s = 1
	t = j
	goto b
eV:
	cc = ml
	cd = p
	aV = aT
	ce = r
	cf = aU
	cg = 168
	goto p
eW:
	mB = -1
	if D != 0 {
		goto eX
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hD&128 == 0 {
		goto aX
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(as)+201)))
	if ui != 0 {
		goto aY
	}
	nF = *(*int64)(unsafe.Add(a, uint32(as)+32))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+26)))
	if uj&1 != 0 {
		goto eY
	}
	mD = 30
eZ:
	if int32(uint32(base.I32_wrap_i64(nF))>>(uint(mD)%32))&1 == 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+224)) = q
	m.StepsLeft = b - 1
	Fn13921(m, 28, 9040698, j+224)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	ul = 118
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ul)
	s = 1
	t = j
	goto b
X:
	if b5|el != 0 {
		eD = el
		aU = en
		cY = cV
		goto Y
	}
	cW = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eq == cW {
		a5 = cW
		goto q
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ti&8 != 0 {
		goto e0
	}
	if base.B2i32(D == 0)|base.B2i32(hd == 129) != 0 {
		goto aZ
	}
	es = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[55]))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(es+D))))
	if hg == lK {
		goto e2
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[48]))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+uint32(_consts[48]))))
	if to != tp {
		goto aZ
	}
e3:
	es = es + 1
	goto e1
bF:
	f = dE
	p = dF
	i = dG
	q = dH
	j = dI
	ar = dJ
	D = dK
	aT = dL
	b5 = dM
	el = 0
	r = cu
	as = dN
	em = dO
	en = dP
	br = dQ
	b6 = dR
	cV = dS
	b7 = dT
	eo = dU
	ep = dV
	goto X
a0:
	if b4 == 0 {
		goto e4
	}
	te = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(ek))) = lI
	*(*int32)(unsafe.Add(a, uint32(ej))) = te
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+12)))
	if tf&72 != 0 {
		goto e5
	}
e6:
	th = *(*int32)(unsafe.Add(a, uint32(lI)+60))
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = b4
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = th
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
bG:
	cU = dE
	gY = dF
	gZ = dG
	g0 = dH
	g1 = dI
	g2 = dJ
	g3 = dK
	b4 = dL
	g4 = dM
	g5 = 0
	g6 = cu
	g7 = dN
	g8 = dO
	lH = dP
	ej = dQ
	g9 = dR
	ha = dS
	ek = dT
	hb = dU
	hc = dV
	goto a0
e7:
	cU = ay
	gY = az
	gZ = aA
	g0 = aB
	g1 = aC
	g2 = aD
	g3 = aE
	b4 = aF
	g4 = aG
	g5 = aH
	g6 = aI
	g7 = aJ
	g8 = aK
	lH = aL
	ej = aM
	g9 = aN
	ha = aO
	ek = aP
	hb = aQ
	hc = aS
	goto a0
d:
	lG = a4 + 1
	td = *(*int32)(unsafe.Add(a, uint32(aR)))
	if lG < td {
		bx = ay
		cv = az
		bl = aA
		J = a3 + 48
		Z = aB
		bm = aC
		cw = aD
		aw = aE
		cx = aF
		bn = aG
		cy = aH
		cz = aI
		by = aJ
		cA = aK
		cB = aL
		cC = aM
		cD = aN
		cE = aO
		cF = aP
		cG = aQ
		cH = aR
		cI = lG
		cJ = aS
		goto bH
	}
	goto e7
s:
	eg = 0
	if U == eg {
		eh = eg
		goto a1
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if k8 == 0 {
		eh = eg
		goto a1
	}
	gI = U + 1
	k9 = k8
	la = eg
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(k9&255)+uint32(_consts[48]))))
	lb = sA + la
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lc != 0 {
		gI = gI + 1
		k9 = lc
		la = lb
		goto e8
	}
	eh = lb
a1:
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+34)))
	ld = eh & 255
	le = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a2+eh&15)+64)))
	lg = le + lf*12
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+7)))
	if ld != sC {
		goto a2
	}
	sD = *(*int32)(unsafe.Add(a, uint32(lg)))
	gJ = U
	gK = sD
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if gL == lh {
		goto fa
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[48]))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+uint32(_consts[48]))))
	if sE != sF {
		goto a2
	}
fb:
	li = 1
	gJ = gJ + li
	gK = gK + li
	goto e9
Z:
	if base.B2i32(aw == 0)|gC != 0 {
		ay = bx
		az = ea
		aA = bl
		a3 = J
		aB = Z
		aC = bm
		aD = cw
		aE = aw
		aF = eb
		aG = bn
		aH = ec
		aI = cz
		aJ = by
		aK = cA
		aL = cB
		aM = cC
		aN = cD
		aO = ed
		aP = cF
		aQ = cG
		aR = cH
		a4 = cI
		aS = cJ
		goto d
	}
	aa = bx
	ab = ea
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = eb
	G = bn
	ag = ec
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = ed
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
	goto bJ
fc:
	ea = gz
	gC = gA
	eb = J
	ec = gB
	ed = k1
	goto Z
bI:
	rI = *(*int32)(unsafe.Add(a, uint32(J)+44))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	gg = *(*int32)(unsafe.Add(a, uint32(rJ)+20))
	ko = *(*int32)(unsafe.Add(a, uint32(gg)))
	if ko <= 0 {
		goto fd
	}
	kp = 0
	C = cv
	dX = kp
	cK = kp
	bz = cx
	R = cy
	dY = ko
	cL = cE
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+272)) = gh
	dZ = gg + 8 + dX<<4
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	kq = 3
	d0 = rK & kq
	kr = bm + 272
	if base.B2i32(d0 != 2)&(base.B2i32(kr == gh)|base.B2i32(d0 != kq)) != 0 {
		d9 = gh
		goto F
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	bN = 1
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = ks + bN
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d1-1))))
	ku = 0
	if base.B2i32(kt == ku)|base.B2i32(kt == 46) == ku {
		goto fg
	}
	if bn == 0 {
		goto a3
	}
	if bN == 1 {
		goto aa
	}
	gi = ks
	kv = bN
	d2 = bn
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if kw != 0 {
		goto fi
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM)+uint32(_consts[48]))))
	kA = 0
	kB = rN
fj:
	if kA == kB {
		goto aa
	}
x:
	gr = 0
a4:
	if gr == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if r1 == 0 {
		goto fk
	}
	if 0 < R {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	gz = C
	gA = cK
	gB = R
fl:
	*(*uint16)(unsafe.Add(a, uint32(bx)+32)) = uint16(dX)
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	sm = k0 | 64
	*(*uint16)(unsafe.Add(a, uint32(dZ)+9)) = uint16(sm)
	k1 = cL + 1
	if k0&128 != 0 {
		goto fc
	}
	sn = *(*int32)(unsafe.Add(a, uint32(gg)))
	cN = gz
	cO = gA
	cP = J
	cQ = gB
	cR = sn
	cS = k1
ab:
	k2 = dX + 1
	if k2 < cR {
		C = cN
		dX = k2
		cK = cO
		bz = cP
		R = cQ
		dY = cR
		cL = cS
		goto fe
	}
	ea = cN
	gC = cO
	eb = cP
	ec = cQ
	ed = cS
	goto Z
fd:
	ea = cv
	gC = 0
	eb = cx
	ec = cy
	ed = cE
	goto Z
F:
	gr = d9
	goto a4
fg:
	bN = bN + 1
	goto ff
a3:
	bO = 0
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bO+d1))))
	kD = 0
	if base.B2i32(kC == kD)|base.B2i32(kC == 46) == kD {
		goto fn
	}
	kE = bO + 1
	if aw == 0 {
		goto a5
	}
	if bO == 0 {
		goto ac
	}
	gj = d1
	kF = kE
	d4 = aw
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if kG != 0 {
		goto fp
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+uint32(_consts[48]))))
	kK = 0
	kL = rR
fq:
	if kK == kL {
		goto ac
	}
	goto x
aa:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bn-1))))
	if rO == 0 {
		goto a3
	}
	goto x
fi:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[48]))))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(rL)+uint32(_consts[48]))))
	if kx != ky {
		kA = kx
		kB = ky
		goto fj
	}
	d3 = 1
	kz = kv - d3
	if uint32(d3) < uint32(kz) {
		gi = gi + d3
		kv = kz
		d2 = d2 + d3
		goto fh
	}
	goto aa
fn:
	bO = bO + 1
	goto fm
a5:
	if Z == 0 {
		goto G
	}
	switch d0 - 2 {
	case 0:
		goto fr
	case 1:
		goto fs
	default:
		d9 = 1
		goto F
	}
ac:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aw))))
	if rS == 0 {
		goto a5
	}
	goto x
fp:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[48]))))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(rP)+uint32(_consts[48]))))
	if kH != kI {
		kK = kH
		kL = kI
		goto fq
	}
	d5 = 1
	kJ = kF - d5
	if uint32(d5) < uint32(kJ) {
		gj = gj + d5
		kF = kJ
		d4 = d4 + d5
		goto fo
	}
	goto ac
G:
	kR = 1
	if d0 != 3 {
		d9 = kR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = 1
	d9 = kR
	goto F
fs:
	d6 = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d6+Z))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[56]))))
	if gn == kO {
		goto fu
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[48]))))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[48]))))
	if rV == rW {
		goto a6
	}
	d7 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d7+Z))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[57]))))
	if gp == kP {
		goto fw
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[48]))))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[48]))))
	if rX == rY {
		goto a7
	}
	d8 = 0
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Z))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[58]))))
	if gq == kQ {
		goto fy
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[48]))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[48]))))
	if rZ == r0 {
		goto a8
	}
	goto x
fr:
	gk = kE + d1
	gl = Z
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if gm == kM {
		goto fA
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[48]))))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[48]))))
	if rT != rU {
		goto x
	}
fB:
	kN = 1
	gk = gk + kN
	gl = gl + kN
	goto fz
fA:
	if gm != 0 {
		goto fB
	}
	gr = 1
	goto a4
a6:
	d6 = d6 + 1
	goto ft
fu:
	if gn == 0 {
		goto G
	}
	goto a6
a7:
	d7 = d7 + 1
	goto fv
fw:
	if gp == 0 {
		goto G
	}
	goto a7
a8:
	d8 = d8 + 1
	goto fx
fy:
	if gq == 0 {
		goto G
	}
	goto a8
fk:
	if R <= 0 {
		goto ad
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if r2&8 == 0 {
		goto H
	}
	kS = *(*int32)(unsafe.Add(a, uint32(J)+40))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	if kT <= 0 {
		goto H
	}
	gs = 0
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(kS+4+gs<<2)))
	gt = Z
	gu = r3
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if gv == kU {
		goto fE
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[48]))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+uint32(_consts[48]))))
	if r5 != r6 {
		goto fF
	}
fG:
	kW = 1
	gt = gt + kW
	gu = gu + kW
	goto fD
k:
	kZ = 1
	gz = bA
	gA = kZ
	gB = bB + kZ
	goto fl
ad:
	bA = C
	bB = R
	goto k
fH:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+32)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	v = Fn13946(m, r9, 52)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if v == 0 {
		goto ad
	}
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(v))) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ci
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = kY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ci
	sb = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(sb)
	sc = 168
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(sc)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+32)) = uint16(r8)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2097152
	sd = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	se = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = se
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = sd
	if C == kY {
		goto fI
	}
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	si = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if si <= gx {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gx + 1
	gy = C + gx<<4
	*(*int32)(unsafe.Add(a, uint32(gy+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gy+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gy+8))) = v
	goto ad
H:
	gw = 0
	if C == gw {
		bA = gw
		bB = R
		goto k
	}
	m.StepsLeft = b - 1
	Fn14131(m, by, C)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	bA = gw
	bB = R
	goto k
fF:
	kX = gs + 1
	if kX != kT {
		gs = kX
		goto fC
	}
	goto H
fE:
	if gv != 0 {
		goto fG
	}
	if J == bz {
		goto H
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if kV&16 == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	if kV&8 != 0 {
		goto fH
	}
	cM = 0
	if C == cM {
		bA = cM
		bB = cM
		goto k
	}
	m.StepsLeft = b - 1
	Fn14131(m, by, C)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	bA = cM
	bB = cM
	goto k
fI:
	sf = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sg = Fn14493(m, sf, v)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	bA = sg
	bB = R
	goto k
fJ:
	sj = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sk = Fn14562(m, sj, C, v)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	bA = sk
	bB = R
	goto k
ae:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(N)+242)))
	if base.B2i32(gD == 0)|base.B2i32(uint32(sy) < 2) != 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+300))
	if k6 == 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	ef = k6
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ef)))
	if T == sz {
		goto fL
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if k7 != 0 {
		ef = k7
		goto fK
	}
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
bK:
	gE = K
	gF = gD
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if gG == k3 {
		goto fN
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[48]))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[48]))))
	if sr != ss {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
fO:
	k4 = 1
	gE = gE + k4
	gF = gF + k4
	goto fM
fN:
	if gG != 0 {
		goto fO
	}
	goto ae
bN:
	sw = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if sw != 1 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	m.StepsLeft = b - 1
	sx = Fn14741(m, K, a1, G)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	goto ae
bM:
	if gH != 0 {
		goto bO
	}
	goto ae
fL:
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
a9:
	if gX == 0 {
		goto fP
	}
	lD = gW
	lE = gX
	lF = bC
fQ:
	ay = bo
	az = lz
	aA = ax
	a3 = P
	aB = U
	aC = bP
	aD = bQ
	aE = bR
	aF = lD
	aG = bS
	aH = lE
	aI = bT
	aJ = bq
	aK = bU
	aL = bV
	aM = bW
	aN = bX
	aO = lF
	aP = bY
	aQ = bZ
	aR = b0
	a4 = b1
	aS = b2
	goto d
fR:
	if b3 < 0 {
		goto fS
	}
	if V <= 0 {
		goto af
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if sK&8 == 0 {
		goto ag
	}
	lq = *(*int32)(unsafe.Add(a, uint32(P)+40))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	if lr <= 0 {
		goto ag
	}
	gP = 0
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sL = *(*int32)(unsafe.Add(a, uint32(lq+4+gP<<2)))
	gQ = U
	gR = sL
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if gS == ls {
		goto fV
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[48]))))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[48]))))
	if sN != sO {
		goto fW
	}
fX:
	lu = 1
	gQ = gQ + lu
	gR = gR + lu
	goto fU
ah:
	goto fR
a2:
	lj = 1
	lk = base.I32_extend16_s(sB)
	if lk <= lj {
		goto fY
	}
	ll = lk
fZ:
	ei = 0
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = le + ei*12
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+7)))
	if sG != ld {
		goto ba
	}
	sH = *(*int32)(unsafe.Add(a, uint32(lm)))
	gM = U
	gN = sH
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if gO == ln {
		goto f2
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[48]))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[48]))))
	if sI != sJ {
		goto ba
	}
f3:
	lo = 1
	gM = gM + lo
	gN = gN + lo
	goto f1
fa:
	if gL != 0 {
		goto fb
	}
	b3 = lf
	goto ah
fY:
	ll = lj
	goto fZ
f4:
	b3 = -1
	goto ah
ba:
	lp = ei + 1
	if lp != ll {
		ei = lp
		goto f0
	}
	goto f4
f2:
	if gO != 0 {
		goto f3
	}
	b3 = ei
	goto ah
fS:
	lz = x
	gW = bp
	gX = V
	goto a9
l:
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(a2)+32)))
	if s4 == b3 {
		goto f5
	}
f6:
	lx = b3
f7:
	*(*uint16)(unsafe.Add(a, uint32(bo)+32)) = uint16(lx)
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if s6&64 != 0 {
		goto f8
	}
f9:
	lz = bD
	gW = P
	gX = bE + 1
	goto a9
af:
	bD = x
	bE = V
	goto l
ga:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+32)))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	w = Fn13946(m, sR, 52)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if w == 0 {
		goto af
	}
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = cj
	*(*int64)(unsafe.Add(a, uint32(w))) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cj
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = lw
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cj
	sT = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(sT)
	sU = 168
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(sU)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(sQ)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2097152
	sV = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = sW
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = sV
	if x == lw {
		goto gb
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if s0 <= gU {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gU + 1
	gV = x + gU<<4
	*(*int32)(unsafe.Add(a, uint32(gV+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gV+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gV+8))) = w
	goto af
ag:
	gT = 0
	if x == gT {
		bD = gT
		bE = V
		goto l
	}
	m.StepsLeft = b - 1
	Fn14131(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	bD = gT
	bE = V
	goto l
fW:
	lv = gP + 1
	if lv != lr {
		gP = lv
		goto fT
	}
	goto ag
fV:
	if gS != 0 {
		goto fX
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if lt&16 == 0 {
		ay = bo
		az = x
		aA = ax
		a3 = P
		aB = U
		aC = bP
		aD = bQ
		aE = bR
		aF = bp
		aG = bS
		aH = V
		aI = bT
		aJ = bq
		aK = bU
		aL = bV
		aM = bW
		aN = bX
		aO = bC
		aP = bY
		aQ = bZ
		aR = b0
		a4 = b1
		aS = b2
		goto d
	}
	if lt&8 != 0 {
		goto ga
	}
	cT = 0
	if x == cT {
		bD = cT
		bE = cT
		goto l
	}
	m.StepsLeft = b - 1
	Fn14131(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	bD = cT
	bE = cT
	goto l
gb:
	sX = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	sY = Fn14493(m, sX, w)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	bD = sY
	bE = V
	goto l
gc:
	s1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	s2 = Fn14562(m, s1, x, w)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	bD = s2
	bE = V
	goto l
f5:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+242)))
	if uint32(s5) < 2 {
		lx = 65535
		goto f7
	}
	goto f6
f8:
	s7 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+20))
	ly = s9 + b3<<4 + 17
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(ly))))
	tb = ta | 64
	*(*uint16)(unsafe.Add(a, uint32(ly))) = uint16(tb)
	goto f9
fP:
	tc = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	lA = tc & 512
	if lA != 0 {
		goto gd
	}
	lB = P
ge:
	lC = 0
	lD = lB
	lE = lC
	lF = base.B2i32(int32(uint32(lA)>>9) == lC) + bC
	goto fQ
gd:
	lB = gW
	goto ge
e4:
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = 0
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = lH
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
e5:
	tg = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = tg | 2097152
	goto e6
Y:
	mf = 0
	if base.B2i32(aT == mf)|(eD|base.B2i32(cY <= mf)) != 0 {
		eI = eD
		goto bb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eE&40 != 0 {
		b9 = eE
		goto I
	}
	eF = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(eF+q))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[56]))))
	if hv == mg {
		goto gg
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[48]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+uint32(_consts[48]))))
	if tT == tU {
		goto bc
	}
	eG = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eG+q))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[57]))))
	if hw == mh {
		goto gi
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[48]))))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[48]))))
	if tV == tW {
		goto bd
	}
	eH = 0
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eH+q))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[58]))))
	if hx == mi {
		goto gk
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[48]))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[48]))))
	if tX != tY {
		b9 = eE
		goto I
	}
gl:
	eH = eH + 1
	goto gj
q:
	if D == 0 {
		n = a5
		goto h
	}
	ts = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ts&512 == 0 {
		n = a5
		goto h
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lM == 0 {
		n = a5
		goto h
	}
	eu = 0
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[59]))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(eu+D))))
	if hj == lN {
		goto gn
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[48]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+uint32(_consts[48]))))
	if tw != tx {
		n = a5
		goto h
	}
gp:
	eu = eu + 1
	goto gm
ai:
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	a5 = eq
	goto q
e0:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if tj&4 == 0 {
		a5 = cW
		goto q
	}
	if D == 0 {
		goto aj
	}
	tk = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(er+D))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(er+tk))))
	if he == lJ {
		goto gr
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[48]))))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[48]))))
	if tl != tm {
		goto gs
	}
gt:
	er = er + 1
	goto gq
aj:
	hi = base.B2i32(hd != 129)
	goto ai
gs:
	hf = 0
	m.StepsLeft = b - 1
	tn = Fn14741(m, D, eq, hf)
	a = m.M
	b = m.StepsLeft
	if tn == hf {
		a5 = hf
		goto q
	}
	goto aj
gr:
	if he != 0 {
		goto gt
	}
	goto aj
aZ:
	if base.B2i32(D == 0)|base.B2i32(hd == 128) != 0 {
		a5 = cW
		goto q
	}
	et = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[60]))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(et+D))))
	if hh == lL {
		goto gv
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[48]))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+uint32(_consts[48]))))
	if tq == tr {
		goto be
	}
	a5 = cW
	goto q
e2:
	if hg != 0 {
		goto e3
	}
	hi = 1
	goto ai
be:
	et = et + 1
	goto gu
gv:
	if hh != 0 {
		goto be
	}
	hi = 0
	goto ai
h:
	hk = 0
	if n == hk {
		eD = hk
		aU = en
		cY = cV
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ex = 0
	if q == ex {
		ey = ex
		goto bf
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if lR == 0 {
		ey = ex
		goto bf
	}
	hl = q + 1
	lS = lR
	lT = ex
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(lS&255)+uint32(_consts[48]))))
	lU = ty + lT
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	if lV != 0 {
		hl = hl + 1
		lS = lV
		lT = lU
		goto gw
	}
	ey = lU
bf:
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	lW = ey & 255
	lX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(n+ey&15)+64)))
	lZ = lX + lY*12
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+7)))
	if lW != tA {
		goto bg
	}
	tB = *(*int32)(unsafe.Add(a, uint32(lZ)))
	hm = q
	hn = tB
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if ho == l2 {
		goto gy
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[48]))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[48]))))
	if tC != tD {
		goto bg
	}
gz:
	l3 = 1
	hm = hm + l3
	hn = hn + l3
	goto gx
gn:
	if hj != 0 {
		goto gp
	}
	lO = 2
	*(*int32)(unsafe.Add(a, uint32(br))) = lO
	tt = *(*int32)(unsafe.Add(a, uint32(lM)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(tt)+16))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tu) < uint32(lO) {
		n = ev
		goto h
	}
	lP = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if lP == 0 {
		n = ev
		goto h
	}
	ew = lP
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ew)))
	if b7 == tv {
		goto gB
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if lQ != 0 {
		ew = lQ
		goto gA
	}
	n = ev
	goto h
gB:
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	n = ev
	goto h
J:
	tS = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if k < tS {
		goto eF
	}
	eD = hk
	aU = cX
	cY = cV + 1
	goto Y
gC:
	if b8 < 0 {
		goto gD
	}
	tQ = int32(*(*int16)(unsafe.Add(a, uint32(n)+32)))
	if b8 != tQ {
		k = b8
		goto J
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tR) <= 1 {
		goto gE
	}
	me = b8
gF:
	k = me
	goto J
ak:
	goto gC
bg:
	l4 = 1
	l5 = base.I32_extend16_s(tz)
	if l5 <= l4 {
		goto gG
	}
	l6 = l5
gH:
	ez = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = lX + ez*12
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+7)))
	if tE != lW {
		goto bh
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l7)))
	hp = q
	hq = tF
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if hr == l8 {
		goto gK
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[48]))))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[48]))))
	if tG != tH {
		goto bh
	}
gL:
	l9 = 1
	hp = hp + l9
	hq = hq + l9
	goto gJ
gy:
	if ho != 0 {
		goto gz
	}
	b8 = lY
	goto ak
gG:
	l6 = l4
	goto gH
gM:
	b8 = -1
	goto ak
bh:
	ma = ez + 1
	if ma != l6 {
		ez = ma
		goto gI
	}
	goto gM
gK:
	if hr != 0 {
		goto gL
	}
	b8 = ez
	goto ak
gD:
	eA = 0
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eA+q))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[56]))))
	if hs == mb {
		goto gO
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[48]))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+uint32(_consts[48]))))
	if tI == tJ {
		goto bi
	}
	eB = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(eB+q))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[57]))))
	if ht == mc {
		goto gQ
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[48]))))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(mc)+uint32(_consts[48]))))
	if tK == tL {
		goto bj
	}
	eC = 0
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eC+q))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[58]))))
	if hu == md {
		goto gS
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[48]))))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[48]))))
	if tM != tN {
		goto bk
	}
gT:
	eC = eC + 1
	goto gR
bi:
	eA = eA + 1
	goto gN
bk:
	tP = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	k = tP
	goto J
al:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if tO&2 == 0 {
		k = -1
		goto J
	}
	goto bk
gO:
	if hs == 0 {
		goto al
	}
	goto bi
bj:
	eB = eB + 1
	goto gP
gQ:
	if ht == 0 {
		goto al
	}
	goto bj
gS:
	if hu != 0 {
		goto gT
	}
	goto al
gE:
	me = -1
	goto gF
I:
	if D|base.B2i32(b9&128 == 0) != 0 {
		goto am
	}
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(hy)))
	if mm <= 0 {
		goto am
	}
	eJ = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = hy + 8 + eJ<<4
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+9)))
	if t5&3 != 0 {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if eK == 0 {
		goto gV
	}
	if q == 0 {
		goto K
	}
	hA = eK
	hB = q
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if hC == mn {
		goto gX
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[48]))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[48]))))
	if t6 != t7 {
		goto K
	}
gY:
	mo = 1
	hA = hA + mo
	hB = hB + mo
	goto gW
bb:
	if eI != 0 {
		goto gZ
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b9 = t4
	goto I
bc:
	eF = eF + 1
	goto gf
an:
	tZ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ)+29)))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+13)))
	mj = t1 & 16384
	if mj != 0 {
		goto g0
	}
	mk = t0 & 2
g1:
	if mk != 0 {
		b9 = eE
		goto I
	}
	if mj == 0 {
		goto g2
	}
g3:
	t3 = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(t3)
	eI = cY
	goto bb
gg:
	if hv == 0 {
		goto an
	}
	goto bc
bd:
	eG = eG + 1
	goto gh
gi:
	if hw == 0 {
		goto an
	}
	goto bd
gk:
	if hx != 0 {
		goto gl
	}
	goto an
g0:
	mk = 0
	goto g1
g2:
	t2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(t2)
	goto g3
gZ:
	ml = 1
	if eI == ml {
		goto eV
	}
	hG = eI - 1
	eO = r
	hH = eo
	eP = 0
	goto V
am:
	mA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if mA != 0 {
		dE = f
		dF = p
		dG = i
		dH = q
		dI = j
		dJ = ar
		dK = D
		dL = aT
		dM = b5
		cu = mA
		dN = as
		dO = em
		dP = aU
		dQ = br
		dR = b6
		dS = cY
		dT = b7
		dU = eo
		dV = ep + 1
		goto bE
	}
	goto eW
K:
	mz = eJ + 1
	if mz != mm {
		eJ = mz
		goto gU
	}
	goto am
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	mp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	mq = 0
	if base.B2i32(mp&16 == mq)|b9&1 == mq {
		goto g4
	}
	mr = 0
	if b9&16384 != 0 {
		goto g5
	}
	ms = mr
g6:
	if base.B2i32(mp&32768 == mr)|ms == 0 {
		goto g7
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if mt == 176 {
		goto g8
	}
	mu = mt
g9:
	mv = mu & 255
	if mv != 177 {
		goto ha
	}
	mw = cZ
hb:
	uc = *(*int32)(unsafe.Add(a, uint32(mw)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	if ud == 1 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn13985(m, i, 8785891, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
gV:
	if q == 0 {
		goto bl
	}
	goto K
gX:
	if hC != 0 {
		goto gY
	}
	goto bl
g4:
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = eK
	m.StepsLeft = b - 1
	Fn13985(m, i, 8527390, j+144)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
g5:
	ms = base.B2i32(ar == r)
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = eK
	m.StepsLeft = b - 1
	Fn13985(m, i, 8526310, j+128)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
bm:
	m.StepsLeft = b - 1
	Fn14742(m, i, hy, eJ, f, ep)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(ug) < 2 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if mx == 0 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	eL = mx
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if f == uh {
		goto hd
	}
	my = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if my != 0 {
		eL = my
		goto hc
	}
	a6 = p
	a7 = r
	a8 = aU
	goto o
g8:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	mu = ua
	goto g9
ha:
	if mv != 139 {
		goto bm
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	mw = ub
	goto hb
hd:
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	a6 = p
	a7 = r
	a8 = aU
	goto o
eX:
	mC = 0
	hG = mB
	eO = mC
	hH = mC
	eP = 1
	goto V
aX:
	if hD&67110912 != 0 {
		goto aV
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(eM+mE))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[61]))))
	if hE == mF {
		goto hf
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[48]))))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[48]))))
	if um == un {
		goto bn
	}
	eN = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(eN+mE))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[62]))))
	if hF == mG {
		goto hh
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[48]))))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[48]))))
	if uo != up {
		goto aV
	}
hi:
	eN = eN + 1
	goto hg
eY:
	if nF&1342177281 == 1073741825 {
		goto aY
	}
	mD = 29
	goto eZ
bn:
	eM = eM + 1
	goto he
hf:
	if hE != 0 {
		goto bn
	}
	mH = 268435456
	goto aW
hh:
	if hF != 0 {
		goto hi
	}
	mH = 536870912
	goto aW
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8748517
	uP = 22700
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(uP)
	a6 = eS
	a7 = eO
	a8 = aU
	goto o
hj:
	*(*int32)(unsafe.Add(a, uint32(p))) = hI + 1
	hK = p + hI<<4
	*(*int32)(unsafe.Add(a, uint32(hK+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(hK+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(hK+8))) = y
	eS = p
	goto ao
eM:
	ur = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG == ur {
		goto hk
	}
	m.StepsLeft = b - 1
	Fn14131(m, as, p)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto eN
hk:
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mJ&8388608 != 0 {
		goto hl
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if mK != 0 {
		goto hm
	}
hn:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if mL != 0 {
		goto ho
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
hq:
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	uv = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn13946(m, uv, 52)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	if y == 0 {
		eS = p
		goto ao
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(y))) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2097152
	ux = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = uy
	uz = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(uz)
	uA = 168
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(uA)
	*(*uint16)(unsafe.Add(a, uint32(y)+32)) = uint16(uu)
	hI = *(*int32)(unsafe.Add(a, uint32(p)))
	uB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hI < uB {
		goto hj
	}
	uC = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	uD = Fn14562(m, uC, p, y)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	eS = uD
	goto ao
hl:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mJ & -8388609
	goto hq
hm:
	m.StepsLeft = b - 1
	Fn13927(m, as, mK)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn13927(m, as, mL)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto hp
eO:
	eQ = 8605924
	goto eP
eQ:
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = b5
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = eQ
	m.StepsLeft = b - 1
	Fn13985(m, i, 8523711, j+208)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto W
eR:
	*(*int32)(unsafe.Add(a, uint32(j)+200)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = eQ
	m.StepsLeft = b - 1
	Fn13985(m, i, 8523877, j+192)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	goto W
aU:
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = eQ
	m.StepsLeft = b - 1
	Fn13985(m, i, 8529541, j+160)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto W
hr:
	if hJ&1073741824 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(uL)+68)) = mM
	goto E
eT:
	mM = *(*int32)(unsafe.Add(a, uint32(eR)+36))
	if 0 < mM {
		goto hr
	}
	goto eU
eG:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	hM = 1
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(hM) < uint32(uQ) {
		goto hs
	}
	mP = 0
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+36))
	if k < mP {
		eY = k
		goto ap
	}
	uT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uT&32 == 0 {
		eY = k
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto ht
	}
	mQ = k & 3
	eT = 0
	if 4 <= uint32(k) {
		goto hu
	}
	mT = eT
	mU = eT
hv:
	mV = mT
	hQ = mU*12 + hN + 10
	mW = mQ
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	mX = 1
	mY = int32(uint32(uY^-1)>>5)&mX + mV
	mZ = mW - mX
	if mZ != 0 {
		mV = mY
		hQ = hQ + 12
		mW = mZ
		goto hw
	}
	eX = mY
bo:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN+k*12)+10)))
	if uZ&32 == 0 {
		goto hx
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	eY = u0 + (k - eX)
ap:
	u1 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = uS + base.I32_extend16_s(eY)
	cc = hM
	cd = p
	aV = mP
	ce = r
	cf = cX
	cg = 176
	goto p
hs:
	cc = hM
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 168
	goto p
ht:
	eX = 0
	goto bo
hu:
	mR = eT
	ca = hN + 46
	mS = eT
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(ca-36))))
	eU = -1
	eV = 5
	eW = 1
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(ca-24))))
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(ca-12))))
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	hO = int32(uint32(uU^eU)>>(uint(eV)%32))&eW + mR + int32(uint32(uV^eU)>>(uint(eV)%32))&eW + int32(uint32(uW^eU)>>(uint(eV)%32))&eW + int32(uint32(uX^eU)>>(uint(eV)%32))&eW
	hP = mS + 4
	if k&2147483644 != hP {
		mR = hO
		ca = ca + 48
		mS = hP
		goto hy
	}
	if mQ == 0 {
		eX = hO
		goto bo
	}
	mT = hO
	mU = hP
	goto hv
hx:
	eY = eX
	goto ap
eH:
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	u3 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u3)
	m0 = 1
	u4 = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	m1 = 0
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k < m1 {
		e4 = k
		goto aq
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if u6&32 == 0 {
		e4 = k
		goto aq
	}
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto hz
	}
	m2 = k & 3
	eZ = 0
	if 4 <= uint32(k) {
		goto hA
	}
	m5 = eZ
	m6 = eZ
hB:
	m7 = m5
	hU = m6*12 + hR + 10
	m8 = m2
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(hU))))
	m9 = 1
	na = int32(uint32(vb^-1)>>5)&m9 + m7
	nb = m8 - m9
	if nb != 0 {
		m7 = na
		hU = hU + 12
		m8 = nb
		goto hC
	}
	e3 = na
bp:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(hR+k*12)+10)))
	if vc&32 == 0 {
		goto hD
	}
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	e4 = vd + (k - e3)
aq:
	*(*int32)(unsafe.Add(a, uint32(br))) = base.I32_extend16_s(e4) + ((u4+m0)*hL + u5) + 1
	cc = m0
	cd = p
	aV = m1
	ce = r
	cf = cX
	cg = 176
	goto p
hz:
	e3 = 0
	goto bp
hA:
	m3 = eZ
	cb = hR + 46
	m4 = eZ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-36))))
	e0 = -1
	e1 = 5
	e2 = 1
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-24))))
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-12))))
	va = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	hS = int32(uint32(u7^e0)>>(uint(e1)%32))&e2 + m3 + int32(uint32(u8^e0)>>(uint(e1)%32))&e2 + int32(uint32(u9^e0)>>(uint(e1)%32))&e2 + int32(uint32(va^e0)>>(uint(e1)%32))&e2
	hT = m4 + 4
	if k&2147483644 != hT {
		m3 = hS
		cb = cb + 48
		m4 = hT
		goto hE
	}
	if m2 == 0 {
		e3 = hS
		goto bp
	}
	m5 = hS
	m6 = hT
	goto hB
hD:
	e4 = e3
	goto aq
eI:
	ve = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ve)
	hX = 1
	goto aT
eJ:
	hW = -1
	goto eK
eL:
	vf = *(*int32)(unsafe.Add(a, uint32(i)+168))
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = vf | hW
	hX = hV
	goto aT
eC:
	nc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if nc != 0 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nd != 0 {
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	vk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = vk | 8388608
	goto eD
hF:
	m.StepsLeft = b - 1
	Fn13927(m, as, nc)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	goto hG
hH:
	m.StepsLeft = b - 1
	Fn13927(m, as, nd)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto hI
eE:
	hY = *(*int32)(unsafe.Add(a, uint32(b7)))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+28)))
	if vl&96 == 0 {
		goto bq
	}
	vm = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(vm+e5*12)+10)))
	if vn&96 == 0 {
		goto bq
	}
	h4 = -1
	nG = int64(*(*int16)(unsafe.Add(a, uint32(hY)+34)))
	if 63 < nG {
		goto hJ
	}
	nH = h4<<(uint(nG)%64) ^ h4
hK:
	nI = nH
hL:
	vS = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = nI | vS
	goto aS
bq:
	ne = 63
	if uint32(ne) <= uint32(e5) {
		goto hM
	}
	nf = e5
hN:
	nI = int64(1) << (uint(base.I64_extend_i32_u(nf)) % 64)
	goto hL
hJ:
	nH = h4
	goto hK
hM:
	nf = ne
	goto hN
ey:
	vr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if vr <= 0 {
		goto g
	}
	hZ = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a6+8+hZ<<4)))
	ng = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(i)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+16))
	nh = -1
	h0 = vt + 12
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = nh + 1
	vu = *(*int32)(unsafe.Add(a, uint32(h0)))
	if vu != a8 {
		nh = ni
		h0 = h0 + 16
		goto hP
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if vv == 78 {
		nm = b6
		goto br
	}
	nj = *(*int32)(unsafe.Add(a, uint32(ng)))
	if nj <= 0 {
		goto y
	}
	vw = *(*int32)(unsafe.Add(a, uint32(e6)+28))
	e7 = ng + 16
	nk = nj
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e7+8)))
	if vw == vx {
		nm = e7
		goto br
	}
	nl = nk - 1
	if nl != 0 {
		e7 = e7 + 48
		nk = nl
		goto hQ
	}
y:
	nr = hZ + 1
	vE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if nr < vE {
		hZ = nr
		goto hO
	}
	goto g
br:
	e8 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if e8 == 0 {
		goto y
	}
	vy = *(*int32)(unsafe.Add(a, uint32(e8)))
	nn = int32(*(*int16)(unsafe.Add(a, uint32(e6)+32)))
	if 0 <= nn {
		np = nn
		goto bs
	}
	no = int32(*(*int16)(unsafe.Add(a, uint32(e8)+32)))
	if 0 <= no {
		np = no
		goto bs
	}
	nq = 8917984
hR:
	m.StepsLeft = b - 1
	vB = Fn14743(m, i, vy, nq, ni)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	if vB != 2 {
		goto y
	}
	vD = 122
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(vD)
	goto y
bs:
	vz = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(vz+np*12)))
	nq = vA
	goto hR
aR:
	fa = *(*int32)(unsafe.Add(a, uint32(ny)))
	if fa == 0 {
		goto g
	}
	vK = *(*int32)(unsafe.Add(a, uint32(fa)))
	nz = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= nz {
		nB = nz
		goto bt
	}
	nA = int32(*(*int16)(unsafe.Add(a, uint32(fa)+32)))
	if 0 <= nA {
		nB = nA
		goto bt
	}
	nC = 8917984
hS:
	m.StepsLeft = b - 1
	vN = Fn14743(m, i, vK, nC, nu)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	if vN != 2 {
		goto g
	}
	vP = 122
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(vP)
	goto g
bt:
	vL = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+nB*12)))
	nC = vM
	goto hS
}
func Fn21640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, t0, g, hb, hc, hd, c8, t1, t2, he, c9, t3, da, hf, hg, db int32
	var t4, t5, t6, hh, a0, dc, dd, de, t7, t8, t9, hi, df, hj, dg, hk int32
	var ua, ub, hl, dh, hm, di, dj, hn, ho, dk, hp, hq, A, hr, hs, uc int32
	var dl, a1, ud, ht, hu, ue, l, uf, k, hv, ug, uh, ui, n, dm, hw int32
	var hx, hy, hz, N, hA, hB, hC, hD, dn, a2, uj, hE, hF, a3, do, hG int32
	var h, c, s, hH, dp, am, hI, hJ, hK, hL, hM, hN, hO, hP, dq, hQ int32
	var hR, dr, hS, hT, ds, hU, hV, hW, hX, hY, hZ, dt, h0, h1, a4, a5 int32
	var du, dv, dw, dx, h2, dy, h3, h4, h5, a6, a7, a8, a9, ba, h6, bb int32
	var h7, h8, h9, an, uk, t, ul, Z, ia, ib, um, ic, dz, id, ie, B int32
	var ig, un, dA, bc, uo, ih, O, P, F, dB, ii, ao, up, dC, bd, ij int32
	var dD, ik, il, im, in, io, dE, ip, iq, ir, is, it, iu, dF, iv, dG int32
	var iw, aa, ab, ix, iy, iz, iA, dH, iB, iC, iD, iE, iF, iG, iH, iI int32
	var dI, dJ, dK, dL, be, iJ, iK, iL, dM, iM, iN, iO, iP, iQ, iR, dN int32
	var iS, iT, iU, bf, iV, dO, bg, iW, iX, G, iY, H, uq, dP, ur, iZ int32
	var us, i0, ut, i1, uu, i2, uv, i3, uw, i4, i5, i6, i7, dQ, dR, ux int32
	var i8, i9, ja, uy, dS, jb, jc, jd, uz, uA, e, je, d, uB, Q, ac int32
	var jf, jg, dT, uC, jh, ji, jj, dU, R, jk, jl, dV, uD, jm, jn, jo int32
	var jp, jq, uE, jr, js, bh, dW, dX, jt, ju, uF, ad, S, dY, jv, jw int32
	var jx, jy, jz, uG, uH, dZ, jA, uI, uJ, x, ap, d0, uK, uL, jB, uM int32
	var d1, u, jC, bi, bj, bk, jD, jE, jF, uN, d2, jG, d3, jH, uO, d4 int32
	var jI, d5, d6, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, uP, d7, jS, jT int32
	var uQ, jU, jV, aq, bl, ar, jW, jX, d8, d9, jY, jZ, j0, j1, ea, eb int32
	var j2, j3, bm, j4, bn, j5, j6, j7, j8, j9, ka, kb, kc, ec, ed, kd int32
	var uR, ke, kf, bo, bp, bq, kg, ee, kh, ki, kj, ef, kk, kl, km, kn int32
	var eg, eh, ko, kp, kq, kr, ks, kt, ku, ei, kv, kw, kx, ej, C, ek int32
	var ky, br, bs, bt, kz, el, kA, kB, kC, em, kD, kE, kF, kG, kH, en int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, uS, uT, kQ, bu, bv, bw, kR, eo int32
	var kS, kT, kU, ep, kV, kW, kX, kY, kZ, eq, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, uU, uV, uW, bx, k8, uX, k9, uY, uZ, ae, la, lb, by, er int32
	var u0, lc, ld, u1, u2, o, le, es, lf, u3, u4, v, lg, et, eu, lh int32
	var li, lj, lk, u5, u6, ll, bz, bA, bB, lm, ln, lo, u7, ev, lp, ew int32
	var lq, u8, ex, lr, ey, ez, ls, lt, lu, lv, lw, lx, ly, lz, lA, u9 int32
	var eA, lB, lC, lD, lE, va, as, bC, at, lF, lG, eB, eC, lH, lI, lJ int32
	var lK, eD, eE, lL, lM, bD, lN, bE, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var eF, eG, vb, lW, bF, bG, bH, lX, eH, lY, lZ, l2, eI, l3, l4, l5 int32
	var l6, eJ, eK, l7, l8, l9, ma, mb, mc, md, eL, me, mf, mg, mh, mi int32
	var mj, bI, vc, bJ, D, mk, vd, ml, bK, bL, bM, mm, eM, mn, mo, mp int32
	var eN, mq, mr, ms, mt, eO, eP, mu, mv, mw, mx, my, mz, mA, eQ, mB int32
	var mC, mD, mE, mF, eR, eS, mG, mH, eT, mI, mJ, eU, mK, bN, au, bO int32
	var mL, eV, eW, mM, ve, mN, mO, mP, mQ, mR, mS, mT, af, ag, mU, vf int32
	var bP, eX, vg, mV, vh, mW, vi, mX, mY, eY, bQ, I, av, mZ, m0, m1 int32
	var bR, bS, bT, m2, eZ, m3, m4, m5, e0, m6, m7, m8, m9, na, e1, nb int32
	var nc, nd, ne, nf, ng, nh, ni, vj, vk, nj, bU, bV, bW, nk, e2, nl int32
	var nm, nn, e3, no, np, nq, nr, ns, e4, nt, nu, nv, nw, nx, ny, nz int32
	var nA, vl, vm, e5, nB, T, vn, vo, nC, vp, bX, nD, e6, vq, nE, aw int32
	var bY, ax, nF, nG, e7, e8, nH, nI, nJ, nK, e9, fa, nL, nM, bZ, nN int32
	var b0, nO, nP, nQ, nR, nS, nT, nU, nV, fb, fc, fd, nW, b1, b2, b3 int32
	var nX, fe, nY, nZ, n0, ff, n1, n2, n3, n4, fg, fh, n5, n6, n7, n8 int32
	var n9, oa, ob, fi, oc, od, oe, of, og, fj, J, b4, oh, oi, oj, b5 int32
	var b6, b7, ok, fk, ol, om, on, fl, oo, op, oq, or, os, fm, ot, ou int32
	var ov, ow, ox, oy, oz, oA, vr, vs, oB, b8, b9, ca, oC, fn, oD, oE int32
	var oF, fo, oG, oH, oI, oJ, oK, fp, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var vt, vu, oT, oU, fq, oV, oW, cb, cc, cd, oX, oY, oZ, vv, fr, o0 int32
	var fs, o1, vw, ft, o2, fu, fv, o3, o4, o5, o6, o7, o8, o9, pa, pb int32
	var vx, fw, pc, pd, ah, fx, fy, pe, fz, pf, pg, ph, pi, fA, ce, vy int32
	var pj, cf, pk, vz, vA, fB, vB, pl, pm, fC, vC, pn, po, pp, fD, fE int32
	var pq, fF, vD, vE, ay, pr, fG, vF, ps, pt, cg, pu, pv, pw, ch, ci int32
	var cj, px, fH, py, pz, pA, fI, pB, pC, pD, pE, fJ, fK, pF, pG, pH int32
	var pI, pJ, pK, pL, fL, pM, pN, pO, pP, K, pQ, vG, pR, pS, pT, pU int32
	var ck, fM, vH, cl, pV, cm, vI, pW, pX, az, p, pY, pZ, cn, aA, p0 int32
	var fN, p1, fO, p2, aB, co, cp, p3, p4, cq, p5, p6, p7, p8, p9, qa int32
	var cr, qb, fP, fQ, fR, cs, qc, qd, qe, qf, qg, qh, qi, qj, fS, qk int32
	var ql, qm, fT, qn, qo, qp, qq, fU, fV, qr, ct, fW, fX, qs, qt, qu int32
	var qv, qw, qx, qy, fY, qz, qA, qB, qC, qD, qE, qF, fZ, qG, qH, qI int32
	var L, f0, qJ, qK, vJ, cu, qL, qM, qN, cv, cw, qO, qP, qQ, f1, f2 int32
	var qR, qS, f3, qT, qU, qV, qW, qX, qY, aC, qZ, aD, q0, q1, f4, q2 int32
	var q3, q4, q5, q6, q7, cx, f5, ai, f6, f7, f8, q8, q9, ra, cy, f9 int32
	var aE, aF, U, ga, cz, aG, gb, aH, rb, rc, rd, gc, re, cA, aI, rf int32
	var gd, rg, rh, ri, vK, ge, cB, rj, aj, vL, vM, rk, rl, rm, gf, vN int32
	var aJ, rn, ro, vO, vP, vQ, vR, vS, r, gg, y, gh, gi, f, gj, rp int32
	var rq, rr, gk, rs, rt, cC, aK, ru, gl, rv, gm, rw, aL, cD, cE, rx int32
	var cF, ry, rz, rA, rB, rC, rD, gn, rE, rF, rG, gp, cG, rH, gq, rI int32
	var rJ, rK, rL, rM, rN, gr, rO, rP, rQ, rR, rS, gs, gt, rT, gu, cH int32
	var gv, vT, cI, rU, cJ, rV, rW, gw, vU, rX, rY, aM, q, rZ, r0, cK int32
	var aN, r1, gx, r2, gy, r3, aO, cL, cM, r4, r5, cN, r6, r7, r8, r9 int32
	var sa, sb, cO, sc, gz, gA, gB, cP, sd, se, sf, sg, sh, si, sj, sk int32
	var gC, sl, sm, sn, gD, so, sp, sq, sr, gE, gF, ss, cQ, gG, gH, st int32
	var su, sv, sw, sx, sy, sz, gI, sA, sB, sC, sD, sE, sF, sG, gJ, sH int32
	var sI, gK, gL, sJ, sK, vV, cR, sL, sM, sN, cS, cT, sO, sP, sQ, gM int32
	var gN, sR, sS, gO, sT, sU, sV, sW, sX, sY, aP, sZ, aQ, s0, s1, gP int32
	var s2, s3, s4, s5, s6, s7, cU, gQ, ak, gR, gS, s8, s9, ta, cV, gT int32
	var aR, aS, V, gU, cW, aT, gV, aU, tb, tc, td, gW, te, cX, aV, tf int32
	var cY, W, w, tg, cZ, th, gX, ti, tj, gY, c0, aW, gZ, c1, vW, tk int32
	var tl, g0, tm, g1, tn, to, tp, tq, tr, ts, tt, g2, tu, g3, z, tv int32
	var vX, g4, c2, vY, tw, tx, X, j, i, ty, tz, E, vZ, g5, tA, tB int32
	var v0, c3, tC, tD, g6, v1, tE, v2, tF, tG, v3, v4, tH, c4, v5, v6 int32
	var v7, v8, v9, wa, wb, tI, c5, tJ, tK, tL, g7, c6, wc, g8, tM, wd int32
	var we, wf, wg, wh, wi, wj, wk, wl, wm, tN, wn, wo, wp, wq, wr, tO int32
	var ws, wt, wu, wv, ww, wx, wy, tP, tQ, tR, tS, wz, wA, wB, tT, wC int32
	var tU, tV, aX, wD, tW, wE, wF, wG, wH, wI, aY, wJ, wK, Y, g9, tX int32
	var wL, wM, wN, wO, ha, c7, wP, wQ, tY, wR, wS, al, tZ, wT int32
	_ = vO
	aZ = 0
	t0 = m.G0
	g = t0 - 80
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aZ
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = hb + 1
	hc = hb << 2
	hd = hc + 4
	if uint32(hd) <= 32512 {
		goto W
	}
	m.StepsLeft = b - 1
	t1 = Fn21606(m, g+28, hd)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	he = t1
	c9 = g
X:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = he
	m.StepsLeft = b - 1
	Fn21661(m, g+68, l0, 1)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = da + 1
	hf = da << 2
	hg = hf + 4
	if uint32(hg) <= 32512 {
		goto Y
	}
	m.StepsLeft = b - 1
	t4 = Fn21606(m, g+28, hg)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = t4
	a0 = t6
	dc = c9
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = hh
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = a0 << 1
	dd = a0 << 3
	if uint32(dd) <= 32512 {
		goto aa
	}
	m.StepsLeft = b - 1
	t7 = Fn21606(m, g+28, dd)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = t7
	df = t9
	hj = dc
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = hi
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = df
	dg = df << 2
	if uint32(dg) <= 32512 {
		goto ac
	}
	m.StepsLeft = b - 1
	ua = Fn21606(m, g+28, dg)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	hl = ua
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = hl
	dh = 0
	hm = g + 32
	di = g + 68
	dj = *(*int32)(unsafe.Add(a, uint32(g)+76))
	hn = dj + 4
	ho = *(*int32)(unsafe.Add(a, uint32(dj)))
	if ho == dh {
		goto ae
	}
	A = ho
	hr = hn
af:
	hs = 0
	if A&255 == hs {
		goto ag
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(A&(0-A))+uint32(_consts[63]))))
	ht = uc - 2
ah:
	hu = ht + (hr-dj)<<3 - 32
	m.StepsLeft = b - 1
	Fn21661(m, hm, di, hu)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	l = g + 56
	m.StepsLeft = b - 1
	Fn21652(m, l, 2)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	k = g + 44
	hv = hu + 1
	m.StepsLeft = b - 1
	ug = Fn21641(m, l0, l, k, hm, hv)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	if ug == 0 {
		al = dh
		goto e
	}
	ui = m.G0
	n = ui - 48
	m.G0 = n
	dm = n + 36
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hy = 31
	hz = hx >> (uint(hy) % 32)
	N = hx ^ hz - hz
	hA = N >> (uint(hy) % 32)
	hB = hA ^ N - hA
	if N == 0 {
		a3 = hB
		goto v
	}
	hC = 0 - N
	if hC < N {
		goto ai
	}
	hD = hC
aj:
	dn = hD<<2 + hw - 4
	a2 = hB
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uj != 0 {
		a3 = a2
		goto v
	}
	hE = 1
	hF = a2 - hE
	if hE < a2 {
		dn = dn - 4
		a2 = hF
		goto ak
	}
	a3 = hF
v:
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = hw
	do = 0
	*(*int32)(unsafe.Add(a, uint32(dm))) = do
	if N < do {
		goto al
	}
	hG = a3
am:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = hG
	h = *(*int32)(unsafe.Add(a, uint32(n)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)+40))
	s = 0
	hH = 3
	dp = c - hH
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
	dq = hP + hN
	hQ = hO + base.B2i32(uint32(dq) < uint32(hP))
	hR = *(*int32)(unsafe.Add(a, uint32(am+4)))
	dr = hR + hI
	hS = hJ + base.B2i32(uint32(dr) < uint32(hR))
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	ds = hT + hK
	hU = hL + base.B2i32(uint32(ds) < uint32(hT))
	hV = hM - 3
	if 2 < uint32(hV) {
		am = am + 12
		hI = dr
		hJ = hS
		hK = ds
		hL = hU
		hM = hV
		hN = dq
		hO = hQ
		goto ao
	}
	hW = 3
	hX = base.I32_div_u_s(dp, hW)
	hY = hX * hW
	hZ = 12
	dt = h + hX*hZ + hZ
	h0 = dp - hY
	h1 = c - hY - 6
	a4 = dr
	a5 = hS
	du = ds
	dv = hU
	dw = dq
	dx = hQ
ap:
	if h0 == 0 {
		a6 = a4
		a7 = a5
		a8 = du
		a9 = dv
		goto w
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	dy = h2 + du
	h3 = dv + base.B2i32(uint32(dy) < uint32(h2))
	if h1 == -2 {
		a6 = a4
		a7 = a5
		a8 = dy
		a9 = h3
		goto w
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	h5 = h4 + a4
	a6 = h5
	a7 = a5 + base.B2i32(uint32(h5) < uint32(h4))
	a8 = dy
	a9 = h3
w:
	ba = 16
	h6 = 16711680
	bb = 8
	h7 = 24
	h8 = 16777215
	h9 = 16776960
	an = dw<<(uint(ba)%32)&h6 + int32(uint32(dw)>>(uint(bb)%32)) + int32(uint32(dx)>>(uint(h7)%32)) + dx&h8 + int32(uint32(a6)>>(uint(ba)%32)) + int32(uint32(a8)>>(uint(h7)%32)) + a8&h8 + a6<<(uint(bb)%32)&h9 + int32(uint32(a7)>>(uint(bb)%32)) + a7<<(uint(ba)%32)&h6 + int32(uint32(a9)>>(uint(ba)%32)) + a9<<(uint(bb)%32)&h9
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
	cu = 2
	qL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	qM = (cu - L*qL) * qL
	qN = qM * (cu - L*qM)
	cv = 0
	cw = 11
	if c <= cu {
		goto at
	}
	qO = c
au:
	qP = qO - 1
	qQ = qP
	f1 = h
	f2 = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(f1)))
	qS = (qR - f2) * qN
	f3 = 16
	qT = int32(uint32(qS) >> (uint(f3) % 32))
	qU = qT * cw
	qV = qS & 65535
	qW = qU + qV*cv + int32(uint32(qV*cw)>>(uint(f3)%32))
	qX = cv * qT
	if uint32(qW) < uint32(qU) {
		goto aw
	}
	qY = qX
ax:
	aC = int32(uint32(qW)>>(uint(f3)%32)) + base.B2i32(uint32(qR) < uint32(f2)) + qY
	qZ = qQ - 1
	if qZ != 0 {
		qQ = qZ
		f1 = f1 + 4
		f2 = aC
		goto av
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+qP<<2)))
	if uint32(aD) <= uint32(L) {
		goto ay
	}
	q1 = (aD - aC) * qN
	f4 = 16
	q2 = int32(uint32(q1) >> (uint(f4) % 32))
	q3 = q2 * cw
	q4 = q1 & 65535
	q5 = q3 + q4*cv + int32(uint32(q4*cw)>>(uint(f4)%32))
	q6 = q2 * cv
	if uint32(q5) < uint32(q3) {
		goto az
	}
	q7 = q6
aA:
	cx = int32(uint32(q5)>>(uint(f4)%32)) + base.B2i32(uint32(aD) < uint32(aC)) + q7
i:
	f5 = L
	ai = cx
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
	ge = 17
	cB = base.I32_rem_u_s(an, ge)
	if (ge-cB)&(16-cB) != 0 {
		goto aE
	}
	rj = 0
aF:
	if rj != 0 {
		W = ge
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
	Y = aZ
d:
	m.G0 = n + 48
	if Y == 0 {
		al = dh
		goto e
	}
	g9 = 2
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if tX < g9 {
		al = g9
		goto e
	}
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	if tX-1 == base.B2i32(uint32(wM) < 573440) {
		al = g9
		goto e
	}
	if l1 < 25 {
		al = 1
		goto e
	}
	m.StepsLeft = b - 1
	Fn21658(m, di, di, 2)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, g)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	ha = l1 - 24
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = g + 56
	m.StepsLeft = b - 1
	Fn21665(m, c7, g, g+68)
	a = m.M
	b = m.StepsLeft
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21603(m, c7, c7, 3)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tY = Fn21641(m, l0, c7, g+44, g+32, hv)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	if uint32(ha) < 2 {
		goto aI
	}
	if tY != 0 {
		ha = ha - 1
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn21825(m, g)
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
	c8 = g - (hc+19)&-16
	m.G0 = c8
	he = c8
	c9 = c8
	goto X
a:
	m.StepsLeft = b
	return 0
Y:
	db = c9 - (hf+19)&-16
	m.G0 = db
	hh = db
	a0 = da
	dc = db
	goto Z
aa:
	de = dc - (dd+15)&-16
	m.G0 = de
	hi = de
	df = a0
	hj = de
	goto ab
ac:
	hk = hj - (dg+15)&-16
	m.G0 = hk
	hl = hk
	goto ad
ae:
	dk = hn
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = dk + 4
	hq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hq == 0 {
		dk = hp
		goto aK
	}
	A = hq
	hr = hp
	goto af
k:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32((hs-a1)&a1)+uint32(_consts[63]))))
	ht = ud + dl
	goto ah
aL:
	if A&16711680 != 0 {
		goto aM
	}
	dl = 22
	a1 = int32(uint32(A) >> 24)
	goto k
ag:
	if A&65280 == 0 {
		goto aL
	}
	dl = 6
	a1 = int32(uint32(A) >> 8)
	goto k
aM:
	dl = 14
	a1 = int32(uint32(A) >> 16)
	goto k
ai:
	hD = N
	goto aj
al:
	hG = do - a3
	goto am
an:
	dt = h
	h0 = c
	h1 = dp
	a4 = s
	a5 = s
	du = s
	dv = s
	dw = s
	dx = s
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
	un = int32(*(*uint8)(unsafe.Add(a, uint32(B&(0-B))+uint32(_consts[63]))))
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
	dK = h + P<<2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = c + (P ^ -1)
	if be == 0 {
		goto aS
	}
	iJ = be & 7
	if iJ == 0 {
		goto aT
	}
	iK = iJ
	iL = dK
	dM = t
	iM = be
	iN = dL
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = iN
	iO = 1
	iP = iM - iO
	iQ = 4
	iR = dM + iQ
	dN = iL + iQ
	iS = *(*int32)(unsafe.Add(a, uint32(dN)))
	iT = iK - iO
	if iT != 0 {
		iK = iT
		iL = dN
		dM = iR
		iM = iP
		iN = iS
		goto aU
	}
	iU = dN
	bf = iR
	iV = iP
	dO = iS
aV:
	if uint32(c-P-2) < 7 {
		dQ = bf
		dR = dO
		goto z
	}
	bg = aZ
	iW = iV
	iX = dO
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = bg + bf
	*(*int32)(unsafe.Add(a, uint32(G))) = iX
	iY = 4
	H = bg + iU
	uq = *(*int32)(unsafe.Add(a, uint32(H+iY)))
	*(*int32)(unsafe.Add(a, uint32(G+iY))) = uq
	dP = 8
	ur = *(*int32)(unsafe.Add(a, uint32(H+dP)))
	*(*int32)(unsafe.Add(a, uint32(G+dP))) = ur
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
	i5 = bg + i4
	i6 = *(*int32)(unsafe.Add(a, uint32(H+i4)))
	i7 = iW - dP
	if i7 != 0 {
		bg = i5
		iW = i7
		iX = i6
		goto aW
	}
	dQ = i5 + bf
	dR = i6
z:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
y:
	ux = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ux | 1
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = i8
	i9 = c - P
	ja = 4
	uy = *(*int32)(unsafe.Add(a, uint32(t+i9<<2-ja)))
	dS = i9 - base.B2i32(uy == i8)
	jb = c << (uint(ja) % 32)
	jc = jb + 24
	if uint32(jc) <= 32512 {
		goto aX
	}
	m.StepsLeft = b - 1
	uz = Fn21606(m, Z+12, jc)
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
	dT = jg
a6:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(dT)%32)))+uint32(_consts[63]))))
	jh = dT + uC
	ji = 33 - jh
	jj = 1
	dU = dS - jj
	R = *(*int32)(unsafe.Add(a, uint32(t+dU<<2)))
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
	dV = jl
bc:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(dV)%32)))+uint32(_consts[63]))))
	jm = dV + uD
	jn = 33 - jm
	if uint32(jh) <= uint32(jm) {
		goto bd
	}
	if dS < 2 {
		bh = R
		dW = dU
		dX = 0
		goto A
	}
	jp = 2
	jq = dS - jp
	uE = *(*int32)(unsafe.Add(a, uint32(t+jq<<(uint(jp)%32))))
	jr = jn - ji
	js = 32 - jr
	bh = int32(int64(int32(uint32(uE)>>(uint(js)%32))) | int64(R<<(uint(jr)%32)))
	dW = jq
	dX = js
A:
	jt = base.B2i32(uint32(ac) < uint32(bh))
	ju = jt + (dW<<5 + dX)
	uF = m.G0
	ad = uF - 16
	m.G0 = ad
	S = int32(uint32(bh) >> (uint(jt) % 32))
	if 48 <= uint32(S) {
		goto be
	}
	k9 = S << 2
	uY = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e))) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d))) = uZ
	ae = 1
B:
	m.G0 = ad + 16
	if ae == c {
		goto C
	}
	la = 2
	lb = ae << (uint(la) % 32)
	by = (c - ae) << (uint(la) % 32)
	er = 0
	u0 = base.B2i32(by == er)
	if u0 == er {
		goto bf
	}
bg:
	if by == er {
		goto C
	}
	base.MemoryFill(m, e+lb, int32(0), by)
C:
	if ju == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	o = c << 1
	le = 2
	es = (o | base.B2i32(c < le)) << (uint(le) % 32)
	if uint32(es) <= 32512 {
		goto bi
	}
	m.StepsLeft = b - 1
	u3 = Fn21606(m, Q+4, es)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	v = u3
bj:
	lg = 1
	et = o | lg
	eu = o << 2
	lh = d + eu
	li = e + eu
	lj = ju
	lk = S & lg
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21682(m, v, d, c)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21682(m, d, e, c)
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
	eA = lA + u9
	lB = eA + lz
	*(*int32)(unsafe.Add(a, uint32(lw))) = lB
	lC = base.B2i32(uint32(eA) < uint32(lA)) | base.B2i32(uint32(lB) < uint32(eA))
bn:
	*(*int32)(unsafe.Add(a, uint32(li))) = lC
	lD = 1
	lE = lk << (uint(lD) % 32)
	va = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = lE | va
	as = 2
	bC = 30
	at = v + o<<(uint(as)%32)
	lF = at - 4
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	eB = lG << (uint(as) % 32)
	eC = o - lD
	if eC == 0 {
		eF = eB
		eG = at
		goto D
	}
	if eC&1 != 0 {
		goto bo
	}
	lK = lF
	eD = eB
	eE = at
	lL = eC
bp:
	if o == 2 {
		eF = eD
		eG = eE
		goto D
	}
	lM = 8
	bD = lK - lM
	lN = eD
	bE = eE - lM
	lO = lL
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = 4
	lQ = *(*int32)(unsafe.Add(a, uint32(bD+lP)))
	*(*int32)(unsafe.Add(a, uint32(bE+lP))) = lN | int32(uint32(lQ)>>(uint(bC)%32))
	lR = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = lQ<<(uint(as)%32) | int32(uint32(lR)>>(uint(bC)%32))
	lS = 8
	lT = bE - lS
	lU = lR << (uint(as) % 32)
	lV = lO - 2
	if lV != 0 {
		bD = bD - lS
		lN = lU
		bE = lT
		lO = lV
		goto bq
	}
	eF = lU
	eG = lT + 8
D:
	*(*int32)(unsafe.Add(a, uint32(eG-4))) = eF
	vb = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = vb | (lE ^ 2)
	lW = 0
	if o != 1 {
		goto br
	}
	mb = d
	mc = v
	md = d
	eL = lW
bs:
	me = *(*int32)(unsafe.Add(a, uint32(mc)))
	mf = *(*int32)(unsafe.Add(a, uint32(md)))
	mg = me - mf
	*(*int32)(unsafe.Add(a, uint32(mb))) = mg - eL
	mh = base.B2i32(uint32(me) < uint32(mf)) | base.B2i32(uint32(mg) < uint32(eL))
bt:
	mi = int32(uint32(lG)>>(uint(bC)%32)) - mh
	*(*int32)(unsafe.Add(a, uint32(lh))) = mi
	mj = 1
	bI = lj - mj
	vc = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(bI)>>3)&536870908)))
	bJ = int32(uint32(vc)>>(uint(bI)%32)) & mj
	if bJ != 0 {
		goto bu
	}
	D = d
bv:
	if mi == -1 {
		goto bw
	}
	bQ = 0
	if c < bQ {
		T = bQ
		goto f
	}
	I = et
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
	e5 = 1
	nB = I - e5
	if uint32(e5) < uint32(nB+e5) {
		I = nB
		av = av - 4
		goto bx
	}
	T = bQ
f:
	m.StepsLeft = b - 1
	Fn21716(m, v, d, d, et, h, c)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21716(m, v, e, e, et, h, c)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	if bI != 0 {
		lj = bI
		lk = bJ
		goto bk
	}
	nC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if nC == 0 {
		bX = T
		goto l
	}
	m.StepsLeft = b - 1
	Fn21607(m, nC)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	bX = T
l:
	m.G0 = Q + 16
	nD = c
	e6 = c*je + e + 8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if vq != 0 {
		goto bA
	}
	nE = nD - 1
	if nE != 0 {
		nD = nE
		e6 = e6 - 4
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
	uo = int32(*(*uint8)(unsafe.Add(a, uint32((ib-bc)&bc)+uint32(_consts[63]))))
	ih = uo + dA
	goto aQ
aN:
	dz = ia
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = dz + 4
	ie = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ie == -1 {
		dz = id
		goto bD
	}
	B = ie ^ -1
	ig = id
	goto aO
bE:
	if B&16711680 != 0 {
		goto bF
	}
	dA = 22
	bc = int32(uint32(B) >> 24)
	goto m
aP:
	if B&65280 == 0 {
		goto bE
	}
	dA = 6
	bc = int32(uint32(B) >> 8)
	goto m
bF:
	dA = 14
	bc = int32(uint32(B) >> 16)
	goto m
aR:
	dB = h + P<<2
	ii = c - P
	ao = 32 - F
	up = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = int32(uint32(up) >> (uint(F) % 32))
	bd = ii - 1
	if bd == 0 {
		dI = t
		dJ = dC
		goto E
	}
	ij = bd & 3
	if ij != 0 {
		goto bG
	}
	dF = t
	iv = dB
	dG = dC
	iw = bd
bH:
	if uint32(ii-2) < 3 {
		dI = dF
		dJ = dG
		goto E
	}
	aa = dF
	ab = iv + 16
	ix = dG
	iy = iw
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 12
	iA = *(*int32)(unsafe.Add(a, uint32(ab-iz)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = int32(int64(iA<<(uint(ao)%32)) + int64(ix))
	dH = 4
	iB = 8
	iC = *(*int32)(unsafe.Add(a, uint32(ab-iB)))
	*(*int32)(unsafe.Add(a, uint32(aa+dH))) = int32(int64(iC<<(uint(ao)%32)) | int64(int32(uint32(iA)>>(uint(F)%32))))
	iD = *(*int32)(unsafe.Add(a, uint32(ab-dH)))
	*(*int32)(unsafe.Add(a, uint32(aa+iB))) = int32(int64(iD<<(uint(ao)%32)) | int64(int32(uint32(iC)>>(uint(F)%32))))
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa+iz))) = int32(int64(iE<<(uint(ao)%32)) | int64(int32(uint32(iD)>>(uint(F)%32))))
	iF = 16
	iG = aa + iF
	iH = int32(uint32(iE) >> (uint(F) % 32))
	iI = iy - dH
	if iI != 0 {
		aa = iG
		ab = ab + iF
		ix = iH
		iy = iI
		goto bI
	}
	dI = iG
	dJ = iH
E:
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto y
bG:
	dD = t
	ik = dB
	il = ij
	im = dC
	in = bd
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 4
	dE = ik + io
	ip = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = int32(int64(im) + int64(ip<<(uint(ao)%32)))
	iq = 1
	ir = in - iq
	is = dD + io
	it = int32(uint32(ip) >> (uint(F) % 32))
	iu = il - iq
	if iu != 0 {
		dD = is
		ik = dE
		il = iu
		im = it
		in = ir
		goto bJ
	}
	dF = is
	iv = dE
	dG = it
	iw = ir
	goto bH
aS:
	dQ = t
	dR = dL
	goto z
aT:
	iU = dK
	bf = t
	iV = be
	dO = dL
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
	dT = jf
	goto a6
a7:
	jk = jj
	goto a8
a9:
	jl = 17
	goto ba
bb:
	dV = jk
	goto bc
bd:
	jo = ji - jn
	bh = int32(uint32(R) >> (uint(jo) % 32))
	dW = dU
	dX = jo
	goto A
be:
	dY = S
	jv = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = 1
	jx = jv << (uint(jw) % 32)
	jy = int32(uint32(dY) >> (uint(jw) % 32))
	if 95 < uint32(dY) {
		dY = jy
		jv = jx
		goto bK
	}
	jz = jy << 2
	uG = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e))) = uG
	uH = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d))) = uH
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	dZ = int32(uint32(int32(uint32(S)>>5)*23)>>3) & 536870908
	if uint32(dZ) <= 32496 {
		goto bL
	}
	m.StepsLeft = b - 1
	uI = Fn21606(m, ad+12, dZ+16)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	x = uI
bM:
	ap = 1
	d0 = jx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21682(m, x, d, ap)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21682(m, d, e, ap)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	jB = 1
	uM = *(*int32)(unsafe.Add(a, uint32(x+ap<<3-4)))
	d1 = 0
	u = ap<<(uint(jB)%32) - base.B2i32(uM == d1)
	jC = u << 2
	if u != jB {
		goto bO
	}
	jN = e
	jO = x
	jP = d
	jQ = d1
bP:
	jR = *(*int32)(unsafe.Add(a, uint32(jP)))
	uP = *(*int32)(unsafe.Add(a, uint32(jO)))
	d7 = jR + uP
	jS = d7 + jQ
	*(*int32)(unsafe.Add(a, uint32(jN))) = jS
	jT = base.B2i32(uint32(d7) < uint32(jR)) | base.B2i32(uint32(jS) < uint32(d7))
bQ:
	*(*int32)(unsafe.Add(a, uint32(e+jC))) = jT
	uQ = *(*int32)(unsafe.Add(a, uint32(d)))
	jU = S & d0
	if jU != 0 {
		goto bR
	}
	jV = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = uQ | jV
	aq = 2
	bl = 30
	ar = x + u<<(uint(aq)%32)
	jW = ar - 4
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	d8 = jX << (uint(aq) % 32)
	d9 = u - 1
	if d9 == 0 {
		ec = d8
		ed = ar
		goto F
	}
	if d9&1 != 0 {
		goto bT
	}
	j1 = jW
	ea = d8
	eb = ar
	j2 = d9
bU:
	if u == 2 {
		ec = ea
		ed = eb
		goto F
	}
	j3 = 8
	bm = j1 - j3
	j4 = ea
	bn = eb - j3
	j5 = j2
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = 4
	j7 = *(*int32)(unsafe.Add(a, uint32(bm+j6)))
	*(*int32)(unsafe.Add(a, uint32(bn+j6))) = j4 | int32(uint32(j7)>>(uint(bl)%32))
	j8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = j7<<(uint(aq)%32) | int32(uint32(j8)>>(uint(bl)%32))
	j9 = 8
	ka = bn - j9
	kb = j8 << (uint(aq) % 32)
	kc = j5 - 2
	if kc != 0 {
		bm = bm - j9
		j4 = kb
		bn = ka
		j5 = kc
		goto bV
	}
	ec = kb
	ed = ka + 8
F:
	*(*int32)(unsafe.Add(a, uint32(ed-4))) = ec
	kd = int32(uint32(jX) >> (uint(bl) % 32))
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
	ei = kf
bZ:
	kv = *(*int32)(unsafe.Add(a, uint32(kt)))
	kw = *(*int32)(unsafe.Add(a, uint32(ku)))
	kx = kv - kw
	*(*int32)(unsafe.Add(a, uint32(ks))) = kx - ei
	ej = base.B2i32(uint32(kv) < uint32(kw)) | base.B2i32(uint32(kx) < uint32(ei))
b0:
	*(*int32)(unsafe.Add(a, uint32(d+jC))) = kd - ej
	C = u + base.B2i32(ej != kd)
	ek = int32(uint32(d0) >> 1)
	if ek&S != 0 {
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
	bx = C - base.B2i32(uW == 0)
b5:
	if ek != 1 {
		ap = bx
		d0 = ek
		goto bN
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if k8 == 0 {
		ae = bx
		goto B
	}
	m.StepsLeft = b - 1
	Fn21607(m, k8)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	ae = bx
	goto B
bL:
	jA = ad - (dZ+31)&2147483632
	m.G0 = jA
	x = jA
	goto bM
bO:
	bi = e
	bj = x
	bk = d
	jD = u & -2
	jE = d1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bk)))
	uN = *(*int32)(unsafe.Add(a, uint32(bj)))
	d2 = jF + uN
	jG = jE + d2
	*(*int32)(unsafe.Add(a, uint32(bi))) = jG
	d3 = 4
	jH = *(*int32)(unsafe.Add(a, uint32(bk+d3)))
	uO = *(*int32)(unsafe.Add(a, uint32(bj+d3)))
	d4 = jH + uO
	jI = d4 + (base.B2i32(uint32(d2) < uint32(jF)) | base.B2i32(uint32(jG) < uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bi+d3))) = jI
	d5 = base.B2i32(uint32(d4) < uint32(jH)) | base.B2i32(uint32(jI) < uint32(d4))
	d6 = 8
	jJ = bi + d6
	jK = bk + d6
	jL = bj + d6
	jM = jD - 2
	if jM != 0 {
		bi = jJ
		bj = jL
		bk = jK
		jD = jM
		jE = d5
		goto b6
	}
	if u&1 == 0 {
		jT = d5
		goto bQ
	}
	jN = jJ
	jO = jL
	jP = jK
	jQ = d5
	goto bP
bR:
	jV = 2
	goto bS
bT:
	jY = ar - 4
	jZ = ar - 8
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = d8 | int32(uint32(j0)>>(uint(bl)%32))
	j1 = jZ
	ea = j0 << (uint(aq) % 32)
	eb = jY
	j2 = u - 2
	goto bU
bW:
	ke = 0
	goto bX
bY:
	bo = d
	bp = x
	bq = d
	kg = u & -2
	ee = kf
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bp)))
	ki = *(*int32)(unsafe.Add(a, uint32(bq)))
	kj = kh - ki
	*(*int32)(unsafe.Add(a, uint32(bo))) = kj - ee
	ef = 4
	kk = *(*int32)(unsafe.Add(a, uint32(bp+ef)))
	kl = *(*int32)(unsafe.Add(a, uint32(bq+ef)))
	km = kk - kl
	kn = base.B2i32(uint32(kh) < uint32(ki)) | base.B2i32(uint32(kj) < uint32(ee))
	*(*int32)(unsafe.Add(a, uint32(bo+ef))) = km - kn
	eg = base.B2i32(uint32(kk) < uint32(kl)) | base.B2i32(uint32(km) < uint32(kn))
	eh = 8
	ko = bo + eh
	kp = bq + eh
	kq = bp + eh
	kr = kg - 2
	if kr != 0 {
		bo = ko
		bp = kq
		bq = kp
		kg = kr
		ee = eg
		goto b7
	}
	if u&1 == 0 {
		ej = eg
		goto b0
	}
	ks = ko
	kt = kq
	ku = kp
	ei = eg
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
	bx = C
	goto b5
b8:
	br = e
	bs = d
	bt = e
	kz = C & -2
	el = ky
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bs)))
	kB = *(*int32)(unsafe.Add(a, uint32(bt)))
	kC = kA - kB
	*(*int32)(unsafe.Add(a, uint32(br))) = kC - el
	em = 4
	kD = *(*int32)(unsafe.Add(a, uint32(bs+em)))
	kE = *(*int32)(unsafe.Add(a, uint32(bt+em)))
	kF = kD - kE
	kG = base.B2i32(uint32(kA) < uint32(kB)) | base.B2i32(uint32(kC) < uint32(el))
	*(*int32)(unsafe.Add(a, uint32(br+em))) = kF - kG
	kH = base.B2i32(uint32(kD) < uint32(kE)) | base.B2i32(uint32(kF) < uint32(kG))
	en = 8
	kI = br + en
	kJ = bt + en
	kK = bs + en
	kL = kz - 2
	if kL != 0 {
		br = kI
		bs = kK
		bt = kJ
		kz = kL
		el = kH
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
	bu = d
	bv = d
	bw = e
	kR = C & -2
	eo = kQ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bv)))
	kT = *(*int32)(unsafe.Add(a, uint32(bw)))
	kU = kS - kT
	*(*int32)(unsafe.Add(a, uint32(bu))) = kU - eo
	ep = 4
	kV = *(*int32)(unsafe.Add(a, uint32(bv+ep)))
	kW = *(*int32)(unsafe.Add(a, uint32(bw+ep)))
	kX = kV - kW
	kY = base.B2i32(uint32(kS) < uint32(kT)) | base.B2i32(uint32(kU) < uint32(eo))
	*(*int32)(unsafe.Add(a, uint32(bu+ep))) = kX - kY
	kZ = base.B2i32(uint32(kV) < uint32(kW)) | base.B2i32(uint32(kX) < uint32(kY))
	eq = 8
	k0 = bu + eq
	k1 = bw + eq
	k2 = bv + eq
	k3 = kR - 2
	if k3 != 0 {
		bu = k0
		bv = k2
		bw = k1
		kR = k3
		eo = kZ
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
	base.MemoryFill(m, d+lb, int32(0), by)
	goto bg
bh:
	lc = 0
	if ae != c {
		bX = lc
		goto l
	}
	ld = Q + 8
	m.StepsLeft = b - 1
	Fn21716(m, ld, d, d, c, h, c)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21716(m, ld, e, e, c, h, c)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	bX = lc
	goto l
bi:
	lf = Q - (es+15)&-16
	m.G0 = lf
	v = lf
	goto bj
bl:
	bz = e
	bA = v
	bB = d
	lm = o & -2
	ln = ll
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bB)))
	u7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	ev = lo + u7
	lp = ln + ev
	*(*int32)(unsafe.Add(a, uint32(bz))) = lp
	ew = 4
	lq = *(*int32)(unsafe.Add(a, uint32(bB+ew)))
	u8 = *(*int32)(unsafe.Add(a, uint32(bA+ew)))
	ex = lq + u8
	lr = ex + (base.B2i32(uint32(ev) < uint32(lo)) | base.B2i32(uint32(lp) < uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bz+ew))) = lr
	ey = base.B2i32(uint32(ex) < uint32(lq)) | base.B2i32(uint32(lr) < uint32(ex))
	ez = 8
	ls = bz + ez
	lt = bB + ez
	lu = bA + ez
	lv = lm - 2
	if lv != 0 {
		bz = ls
		bA = lu
		bB = lt
		lm = lv
		ln = ey
		goto cd
	}
	if o&1 == 0 {
		lC = ey
		goto bn
	}
	lw = ls
	lx = lu
	ly = lt
	lz = ey
	goto bm
bo:
	lH = at - 4
	lI = at - 8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = eB | int32(uint32(lJ)>>(uint(bC)%32))
	lK = lI
	eD = lJ << (uint(as) % 32)
	eE = lH
	lL = o - 2
	goto bp
br:
	bF = d
	bG = v
	bH = d
	lX = o & -2
	eH = lW
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bG)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	l2 = lY - lZ
	*(*int32)(unsafe.Add(a, uint32(bF))) = l2 - eH
	eI = 4
	l3 = *(*int32)(unsafe.Add(a, uint32(bG+eI)))
	l4 = *(*int32)(unsafe.Add(a, uint32(bH+eI)))
	l5 = l3 - l4
	l6 = base.B2i32(uint32(lY) < uint32(lZ)) | base.B2i32(uint32(l2) < uint32(eH))
	*(*int32)(unsafe.Add(a, uint32(bF+eI))) = l5 - l6
	eJ = base.B2i32(uint32(l3) < uint32(l4)) | base.B2i32(uint32(l5) < uint32(l6))
	eK = 8
	l7 = bF + eK
	l8 = bH + eK
	l9 = bG + eK
	ma = lX - 2
	if ma != 0 {
		bF = l7
		bG = l9
		bH = l8
		lX = ma
		eH = eJ
		goto ce
	}
	if o&1 == 0 {
		mh = eJ
		goto bt
	}
	mb = l7
	mc = l9
	md = l8
	eL = eJ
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
	eQ = ml
cg:
	mB = *(*int32)(unsafe.Add(a, uint32(mz)))
	mC = *(*int32)(unsafe.Add(a, uint32(mA)))
	mD = mB - mC
	*(*int32)(unsafe.Add(a, uint32(my))) = mD - eQ
	mE = base.B2i32(uint32(mB) < uint32(mC)) | base.B2i32(uint32(mD) < uint32(eQ))
ch:
	*(*int32)(unsafe.Add(a, uint32(D+eu))) = vd - mE + 1
	if bJ == 0 {
		T = mk
		goto f
	}
	mF = *(*int32)(unsafe.Add(a, uint32(d)))
	if mF == 0 {
		goto ci
	}
	mJ = o
	eU = d
	mK = mF
cj:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(eU))) = bN - mK
	au = mJ - 1
	if au == bN {
		eY = bN
		goto G
	}
	bO = eU + 4
	mL = au & 3
	if mL != 0 {
		goto ck
	}
	mR = bO
	mS = bO
	mT = au
cl:
	if 3 <= uint32(au-1) {
		goto cm
	}
cn:
	eY = bN
G:
	*(*int32)(unsafe.Add(a, uint32(lh))) = eY
	T = base.B2i32(bJ == 0)
	goto f
cf:
	bK = D
	bL = e
	bM = d
	mm = o & -2
	eM = ml
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bL)))
	mo = *(*int32)(unsafe.Add(a, uint32(bM)))
	mp = mn - mo
	*(*int32)(unsafe.Add(a, uint32(bK))) = mp - eM
	eN = 4
	mq = *(*int32)(unsafe.Add(a, uint32(bL+eN)))
	mr = *(*int32)(unsafe.Add(a, uint32(bM+eN)))
	ms = mq - mr
	mt = base.B2i32(uint32(mn) < uint32(mo)) | base.B2i32(uint32(mp) < uint32(eM))
	*(*int32)(unsafe.Add(a, uint32(bK+eN))) = ms - mt
	eO = base.B2i32(uint32(mq) < uint32(mr)) | base.B2i32(uint32(ms) < uint32(mt))
	eP = 8
	mu = bK + eP
	mv = bM + eP
	mw = bL + eP
	mx = mm - 2
	if mx != 0 {
		bK = mu
		bL = mw
		bM = mv
		mm = mx
		eM = eO
		goto co
	}
	if o&1 == 0 {
		mE = eO
		goto ch
	}
	my = mu
	mz = mw
	mA = mv
	eQ = eO
	goto cg
ci:
	eR = o
	eS = d
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	mG = 1
	if eR == mG {
		eY = mG
		goto G
	}
	mH = eR - 1
	eT = eS + 4
	mI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if mI == 0 {
		eR = mH
		eS = eT
		goto cp
	}
	mJ = mH
	eU = eT
	mK = mI
	goto cj
ck:
	eV = bO
	eW = bO
	mM = mL
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ve ^ -1
	mN = 4
	mO = eV + mN
	mP = eW + mN
	mQ = mM - 1
	if mQ != 0 {
		eV = mO
		eW = mP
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
	bP = -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vf ^ bP
	eX = 4
	vg = *(*int32)(unsafe.Add(a, uint32(ag+eX)))
	*(*int32)(unsafe.Add(a, uint32(af+eX))) = vg ^ bP
	mV = 8
	vh = *(*int32)(unsafe.Add(a, uint32(ag+mV)))
	*(*int32)(unsafe.Add(a, uint32(af+mV))) = vh ^ bP
	mW = 12
	vi = *(*int32)(unsafe.Add(a, uint32(ag+mW)))
	*(*int32)(unsafe.Add(a, uint32(af+mW))) = vi ^ bP
	mX = 16
	mY = mU - eX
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
	T = bQ
	goto f
cw:
	bR = D
	bS = d
	bT = e
	m2 = I & -2
	eZ = m1
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	m5 = m3 - m4
	*(*int32)(unsafe.Add(a, uint32(bR))) = m5 - eZ
	e0 = 4
	m6 = *(*int32)(unsafe.Add(a, uint32(bS+e0)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bT+e0)))
	m8 = m6 - m7
	m9 = base.B2i32(uint32(m3) < uint32(m4)) | base.B2i32(uint32(m5) < uint32(eZ))
	*(*int32)(unsafe.Add(a, uint32(bR+e0))) = m8 - m9
	na = base.B2i32(uint32(m6) < uint32(m7)) | base.B2i32(uint32(m8) < uint32(m9))
	e1 = 8
	nb = bR + e1
	nc = bT + e1
	nd = bS + e1
	ne = m2 - 2
	if ne != 0 {
		bR = nb
		bS = nd
		bT = nc
		m2 = ne
		eZ = na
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
	bU = D
	bV = e
	bW = d
	nk = I & -2
	e2 = nj
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bV)))
	nm = *(*int32)(unsafe.Add(a, uint32(bW)))
	nn = nl - nm
	*(*int32)(unsafe.Add(a, uint32(bU))) = nn - e2
	e3 = 4
	no = *(*int32)(unsafe.Add(a, uint32(bV+e3)))
	np = *(*int32)(unsafe.Add(a, uint32(bW+e3)))
	nq = no - np
	nr = base.B2i32(uint32(nl) < uint32(nm)) | base.B2i32(uint32(nn) < uint32(e2))
	*(*int32)(unsafe.Add(a, uint32(bU+e3))) = nq - nr
	ns = base.B2i32(uint32(no) < uint32(np)) | base.B2i32(uint32(nq) < uint32(nr))
	e4 = 8
	nt = bU + e4
	nu = bW + e4
	nv = bV + e4
	nw = nk - 2
	if nw != 0 {
		bU = nt
		bV = nv
		bW = nu
		nk = nw
		e2 = ns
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
	bY = 31
	ax = e + c<<2
	nF = ax - 4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	e7 = nG << (uint(aw) % 32)
	e8 = c - aw
	if e8 == 0 {
		fb = e7
		fc = ax
		goto H
	}
	if e8&1 != 0 {
		goto cB
	}
	nK = nF
	e9 = e7
	fa = ax
	nL = e8
cC:
	if c == 2 {
		fb = e9
		fc = fa
		goto H
	}
	nM = 8
	bZ = nK - nM
	nN = e9
	b0 = fa - nM
	nO = nL
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = 4
	nQ = *(*int32)(unsafe.Add(a, uint32(bZ+nP)))
	*(*int32)(unsafe.Add(a, uint32(b0+nP))) = nN | int32(uint32(nQ)>>(uint(bY)%32))
	nR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = nQ<<(uint(aw)%32) | int32(uint32(nR)>>(uint(bY)%32))
	nS = 8
	nT = b0 - nS
	nU = nR << (uint(aw) % 32)
	nV = nO - 2
	if nV != 0 {
		bZ = bZ - nS
		nN = nU
		b0 = nT
		nO = nV
		goto cD
	}
	fb = nU
	fc = nT + 8
H:
	*(*int32)(unsafe.Add(a, uint32(fc-4))) = fb
	fd = int32(uint32(nG) >> (uint(bY) % 32))
	if bX != 0 {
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
	fw = pb + vx
	pc = fw + pa
	*(*int32)(unsafe.Add(a, uint32(o7))) = pc
	pd = base.B2i32(uint32(fw) < uint32(pb)) | base.B2i32(uint32(pc) < uint32(fw))
cH:
	ah = pd + fd
g:
	fx = ah
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fx != 0 {
		goto n
	}
	fy = c<<2 + h - 4
	pe = c + 1
	fz = c*12 + e + 8
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = pe - 1
	if pf <= 0 {
		goto n
	}
	pg = *(*int32)(unsafe.Add(a, uint32(fy)))
	ph = *(*int32)(unsafe.Add(a, uint32(fz)))
	pi = 4
	if ph == pg {
		fy = fy - pi
		pe = pf
		fz = fz - pi
		goto cJ
	}
	if uint32(pg) < uint32(ph) {
		goto n
	}
	if 0 < c {
		goto cK
	}
	if c != 0 {
		cf = c
		goto I
	}
	K = O
	goto b
cB:
	nH = ax - 4
	nI = ax - 8
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = e7 | int32(uint32(nJ)>>(uint(bY)%32))
	nK = nI
	e9 = nJ << (uint(aw) % 32)
	fa = nH
	nL = c - 2
	goto cC
cE:
	if fd != 0 {
		goto cL
	}
	og = 0
	if c <= og {
		ah = og
		goto g
	}
	fj = c<<2 + e - 4
	J = c
	b4 = c*12 + e + 8
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b4)))
	oi = *(*int32)(unsafe.Add(a, uint32(fj)))
	if oh != oi {
		goto cN
	}
	oT = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = oT
	oU = 4
	fq = 1
	oV = J - fq
	if uint32(fq) < uint32(oV+fq) {
		fj = fj - oU
		J = oV
		b4 = b4 - oU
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
	fi = nW
cP:
	oc = *(*int32)(unsafe.Add(a, uint32(oa)))
	od = *(*int32)(unsafe.Add(a, uint32(ob)))
	oe = oc - od
	*(*int32)(unsafe.Add(a, uint32(n9))) = oe - fi
	of = base.B2i32(uint32(oc) < uint32(od)) | base.B2i32(uint32(oe) < uint32(fi))
cQ:
	ah = fd - of
	goto g
cO:
	b1 = d
	b2 = e
	b3 = d
	nX = c & -2
	fe = nW
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b2)))
	nZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	n0 = nY - nZ
	*(*int32)(unsafe.Add(a, uint32(b1))) = n0 - fe
	ff = 4
	n1 = *(*int32)(unsafe.Add(a, uint32(b2+ff)))
	n2 = *(*int32)(unsafe.Add(a, uint32(b3+ff)))
	n3 = n1 - n2
	n4 = base.B2i32(uint32(nY) < uint32(nZ)) | base.B2i32(uint32(n0) < uint32(fe))
	*(*int32)(unsafe.Add(a, uint32(b1+ff))) = n3 - n4
	fg = base.B2i32(uint32(n1) < uint32(n2)) | base.B2i32(uint32(n3) < uint32(n4))
	fh = 8
	n5 = b1 + fh
	n6 = b3 + fh
	n7 = b2 + fh
	n8 = nX - 2
	if n8 != 0 {
		b1 = n5
		b2 = n7
		b3 = n6
		nX = n8
		fe = fg
		goto cR
	}
	if c&1 == 0 {
		of = fg
		goto cQ
	}
	n9 = n5
	oa = n7
	ob = n6
	fi = fg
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
	b5 = d
	b6 = d
	b7 = e
	ok = J & -2
	fk = oj
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b6)))
	om = *(*int32)(unsafe.Add(a, uint32(b7)))
	on = ol - om
	*(*int32)(unsafe.Add(a, uint32(b5))) = on - fk
	fl = 4
	oo = *(*int32)(unsafe.Add(a, uint32(b6+fl)))
	op = *(*int32)(unsafe.Add(a, uint32(b7+fl)))
	oq = oo - op
	or = base.B2i32(uint32(ol) < uint32(om)) | base.B2i32(uint32(on) < uint32(fk))
	*(*int32)(unsafe.Add(a, uint32(b5+fl))) = oq - or
	os = base.B2i32(uint32(oo) < uint32(op)) | base.B2i32(uint32(oq) < uint32(or))
	fm = 8
	ot = b5 + fm
	ou = b7 + fm
	ov = b6 + fm
	ow = ok - 2
	if ow != 0 {
		b5 = ot
		b6 = ov
		b7 = ou
		ok = ow
		fk = os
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
	b8 = d
	b9 = e
	ca = d
	oC = J & -2
	fn = oB
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b9)))
	oE = *(*int32)(unsafe.Add(a, uint32(ca)))
	oF = oD - oE
	*(*int32)(unsafe.Add(a, uint32(b8))) = oF - fn
	fo = 4
	oG = *(*int32)(unsafe.Add(a, uint32(b9+fo)))
	oH = *(*int32)(unsafe.Add(a, uint32(ca+fo)))
	oI = oG - oH
	oJ = base.B2i32(uint32(oD) < uint32(oE)) | base.B2i32(uint32(oF) < uint32(fn))
	*(*int32)(unsafe.Add(a, uint32(b8+fo))) = oI - oJ
	oK = base.B2i32(uint32(oG) < uint32(oH)) | base.B2i32(uint32(oI) < uint32(oJ))
	fp = 8
	oL = b8 + fp
	oM = ca + fp
	oN = b9 + fp
	oO = oC - 2
	if oO != 0 {
		b8 = oL
		b9 = oN
		ca = oM
		oC = oO
		fn = oK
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
	cb = d
	cc = d
	cd = e
	oX = c & -2
	oY = oW
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	vv = *(*int32)(unsafe.Add(a, uint32(cc)))
	fr = oZ + vv
	o0 = oY + fr
	*(*int32)(unsafe.Add(a, uint32(cb))) = o0
	fs = 4
	o1 = *(*int32)(unsafe.Add(a, uint32(cd+fs)))
	vw = *(*int32)(unsafe.Add(a, uint32(cc+fs)))
	ft = o1 + vw
	o2 = ft + (base.B2i32(uint32(fr) < uint32(oZ)) | base.B2i32(uint32(o0) < uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cb+fs))) = o2
	fu = base.B2i32(uint32(ft) < uint32(o1)) | base.B2i32(uint32(o2) < uint32(ft))
	fv = 8
	o3 = cb + fv
	o4 = cd + fv
	o5 = cc + fv
	o6 = oX - 2
	if o6 != 0 {
		cb = o3
		cc = o5
		cd = o4
		oX = o6
		oY = fu
		goto c1
	}
	if c&1 == 0 {
		pd = fu
		goto cH
	}
	o7 = o3
	o8 = o5
	o9 = o4
	pa = fu
	goto cG
n:
	pw = 0
	if c != 1 {
		goto c2
	}
	pJ = d
	pK = d
	pL = h
	fL = pw
c3:
	pM = *(*int32)(unsafe.Add(a, uint32(pK)))
	pN = *(*int32)(unsafe.Add(a, uint32(pL)))
	pO = pM - pN
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pO - fL
	pP = base.B2i32(uint32(pM) < uint32(pN)) | base.B2i32(uint32(pO) < uint32(fL))
c4:
	fx = fx - pP
	goto cI
I:
	pk = 0
	if O == 1 {
		K = pk
		goto b
	}
	m.StepsLeft = b - 1
	Fn21682(m, e, d, cf)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = vA | 2
	fB = cf << 1
	if c <= fB {
		goto c5
	}
	pl = c<<2 - cf<<3
	if pl == 0 {
		goto J
	}
	base.MemoryFill(m, e+fB<<2, int32(0), pl)
J:
	pm = c
	fC = c<<2 + e - 4
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = *(*int32)(unsafe.Add(a, uint32(fC)))
	if vC != 0 {
		goto c7
	}
	pn = pm - 1
	if pn != 0 {
		pm = pn
		fC = fC - 4
		goto c6
	}
	K = 1
	goto b
cK:
	fA = c*12 + e + 8
	ce = c
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = *(*int32)(unsafe.Add(a, uint32(fA)))
	if vy != 0 {
		cf = ce
		goto I
	}
	pj = 1
	if pj < ce {
		fA = fA - 4
		ce = ce - pj
		goto c8
	}
	K = O
	goto b
c5:
	m.StepsLeft = b - 1
	Fn21716(m, d, e, e, fB, h, c)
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
	fD = 4
	fE = pp + fD
	pq = 1
	fF = po
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21682(m, fE, e, c)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21716(m, fE+c<<3, e, fE, c<<(uint(pq)%32), h, c)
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
	pv = fF - 1
	if pv != 0 {
		fF = pv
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
	cg = e + fD
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = pu - 1
	if pu == 0 {
		cg = cg + 4
		goto dg
	}
	goto K
db:
	pr = c - pq
	fG = pp - fD
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(fG)))
	if vF != 0 {
		goto df
	}
	ps = pr - 1
	if ps != 0 {
		pr = ps
		fG = fG - 4
		goto dh
	}
	goto dc
dd:
	pt = fF
	goto de
c2:
	ch = d
	ci = d
	cj = h
	px = c & -2
	fH = pw
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(ci)))
	pz = *(*int32)(unsafe.Add(a, uint32(cj)))
	pA = py - pz
	*(*int32)(unsafe.Add(a, uint32(ch))) = pA - fH
	fI = 4
	pB = *(*int32)(unsafe.Add(a, uint32(ci+fI)))
	pC = *(*int32)(unsafe.Add(a, uint32(cj+fI)))
	pD = pB - pC
	pE = base.B2i32(uint32(py) < uint32(pz)) | base.B2i32(uint32(pA) < uint32(fH))
	*(*int32)(unsafe.Add(a, uint32(ch+fI))) = pD - pE
	fJ = base.B2i32(uint32(pB) < uint32(pC)) | base.B2i32(uint32(pD) < uint32(pE))
	fK = 8
	pF = ch + fK
	pG = cj + fK
	pH = ci + fK
	pI = px - 2
	if pI != 0 {
		ch = pF
		ci = pH
		cj = pG
		px = pI
		fH = fJ
		goto di
	}
	if c&1 == 0 {
		pP = fJ
		goto c4
	}
	pJ = pF
	pK = pH
	pL = pG
	fL = fJ
	goto c3
bB:
	m.StepsLeft = b - 1
	Fn21607(m, pQ)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = cZ >> 31
	gX = cZ ^ th - th
	if uint32(gX) <= uint32(tg) {
		goto dj
	}
	tj = gX << 2
	gY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c0 = 0
	aW = gY + c0
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cZ < c0 {
		goto dk
	}
	tk = gZ | 0
	if tk == -1 {
		goto dl
	}
	to = aW
	tp = tk
dm:
	g3 = to
	z = tp ^ -1
L:
	tv = 0
	if z&255 == tv {
		goto dn
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(z&(0-z))+uint32(_consts[63]))))
	tw = vX - 2
do:
	tx = tw + (g3-gY)<<3
dp:
	X = tx
M:
	j = n + 24
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25311632
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	i = n + 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25311632
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ty = 2
	tz = int32(uint32(W) >> (uint(ty) % 32))
	if W&ty != 0 {
		goto dq
	}
	E = 0 - tz
dr:
	m.StepsLeft = b - 1
	Fn21652(m, l, 1)
	a = m.M
	b = m.StepsLeft
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if g5 == 0 {
		goto ds
	}
	tA = g5 >> 31
	tB = g5 ^ tA - tA
	v0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v0+tB<<2-4)))
	if uint32(c3) < 256 {
		goto dt
	}
	tC = 9
du:
	if uint32(c3) < 16777216 {
		goto dv
	}
	tD = 25
dw:
	if uint32(c3) < 65536 {
		goto dx
	}
	g6 = tD
dy:
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c3)>>(uint(g6)%32)))+uint32(_consts[63]))))
	tE = *(*int32)(unsafe.Add(a, _consts[67]))
	v2 = base.I32_div_u_s(tB<<5+v1+g6-33+tE-1, tE)
	tF = v2
dz:
	tG = tF - 2
	if uint32(tG) < uint32(X) {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn21652(m, k, 1)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	tH = 0 - E
	c4 = tG
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21634(m, j, k, k)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21657(m, k, l, k)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21634(m, i, k, k)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21634(m, k, l, l)
	a = m.M
	b = m.StepsLeft
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21657(m, i, j, i)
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
	Fn21610(m, j, k, tH)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
dD:
	tI = int32(uint32(c4) >> 5)
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tJ = c5 >> 31
	if uint32(c5^tJ-tJ) <= uint32(tI) {
		goto dE
	}
	tK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	tL = tI << 2
	g7 = *(*int32)(unsafe.Add(a, uint32(tK+tL)))
	if 0 <= c5 {
		g8 = g7
		goto N
	}
	c6 = tL
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 == 0 {
		g8 = 0 - g7
		goto N
	}
	wc = *(*int32)(unsafe.Add(a, uint32(c6+(tK-4))))
	if wc == 0 {
		c6 = c6 - 4
		goto dF
	}
	g8 = g7 ^ -1
N:
	tM = int32(uint32(g8)>>(uint(c4)%32)) & 1
dG:
	if tM != 0 {
		goto dH
	}
dI:
	m.StepsLeft = b - 1
	Fn21663(m, k, j, w)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21663(m, l, i, w)
	a = m.M
	b = m.StepsLeft
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	tN = c4 - 1
	if uint32(X) <= uint32(tN) {
		c4 = tN
		goto dB
	}
	wn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if wn == 0 {
		tQ = 1
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn21656(m, j, l, 0-E<<1)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21602(m, j, k, j)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21663(m, l, j, w)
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
	Fn21634(m, i, j, j)
	a = m.M
	b = m.StepsLeft
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21634(m, j, k, k)
	a = m.M
	b = m.StepsLeft
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21657(m, i, i, j)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21661(m, i, i, 2)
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
	Fn21611(m, i, j, tH)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
dM:
	m.StepsLeft = b - 1
	Fn21663(m, k, i, w)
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
	Fn21634(m, i, l, l)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21611(m, i, k, 2)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21663(m, l, i, w)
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
	Fn21634(m, aX, k, k)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	tW = n + 36
	m.StepsLeft = b - 1
	Fn21663(m, k, aX, tW)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21634(m, aX, l, l)
	a = m.M
	b = m.StepsLeft
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21611(m, aX, k, 2)
	a = m.M
	b = m.StepsLeft
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21663(m, l, aX, tW)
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
	Fn21615(m, n+24)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21615(m, n+12)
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
	ck = *(*int32)(unsafe.Add(a, uint32(h+c<<2-4)))
	if uint32(pU) <= uint32(ck) {
		goto dR
	}
	fM = c - 1
	if fM == 0 {
		qH = ck
		goto dS
	}
	vH = *(*int32)(unsafe.Add(a, uint32(h+fM<<2-4)))
	cl = fM
	pV = ck
	cm = vH
dT:
	vI = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	pW = 1 + vI
	pX = pW - 1
	az = 33 - pW
	p = pU << (uint(az) % 32)
	pY = int32(int64(p) ^ int64(int32(-1)))
	pZ = 16
	cn = int32(uint32(p) >> (uint(pZ) % 32))
	aA = base.I32_div_u_s(pY, cn)
	p0 = 65535
	fN = (pY-cn*aA)<<(uint(pZ)%32) | p0
	p1 = p & p0
	fO = p1 * aA
	if uint32(fO) <= uint32(fN) {
		co = aA
		cp = fN
		goto o
	}
	p2 = aA - 1
	aB = int32(int64(fN) + int64(p))
	if uint32(aB) < uint32(p) {
		goto dU
	}
	if uint32(fO) <= uint32(aB) {
		goto dV
	}
	co = aA - 2
	cp = int32(int64(aB) + int64(p))
o:
	p3 = int32(int64(pV<<(uint(az)%32)) | int64(int32(uint32(cm)>>(uint(pX)%32))))
	p4 = cp - fO
	cq = base.I32_div_u_s(p4, cn)
	p5 = (p4-cq*cn)<<16 | 65535
	p6 = cq * p1
	if uint32(p5) < uint32(p6) {
		goto dW
	}
	cr = cq
dX:
	qb = cr | co<<16
	if cl <= 1 {
		goto dY
	}
	fP = int32(uint32(qb) >> 16)
	fQ = cr & 65535
	fR = cl<<2 + h - 8
	cs = p3
	qc = cm
	qd = cl - 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qe = 16
	qf = int32(uint32(cs) >> (uint(qe) % 32))
	qg = qf * fP
	qh = qf * fQ
	qi = cs & 65535
	qj = qi * fQ
	fS = qh + qi*fP + int32(uint32(qj)>>(uint(qe)%32))
	if uint32(fS) < uint32(qh) {
		goto d0
	}
	qk = qg
d1:
	ql = 16
	qm = qj&65535 | fS<<(uint(ql)%32)
	fT = *(*int32)(unsafe.Add(a, uint32(fR)))
	qn = int32(int64(qc<<(uint(az)%32)) | int64(int32(uint32(fT)>>(uint(pX)%32))))
	qo = qm + qn
	qp = (cs+(qk+int32(uint32(fS)>>(uint(ql)%32)))^-1-base.B2i32(uint32(qo) < uint32(qm)))*p + qn
	if uint32(qo) < uint32(qp) {
		goto d2
	}
	qq = 0
d3:
	fU = qq + qp
	if uint32(p) <= uint32(fU) {
		goto d4
	}
	fV = fU
d5:
	qr = qd - 1
	if 0 < qr {
		fR = fR - 4
		cs = fV
		qc = fT
		qd = qr
		goto dZ
	}
	ct = fV
	fW = fP
	fX = fQ
	qs = fT
d6:
	qt = 16
	qu = int32(uint32(ct) >> (uint(qt) % 32))
	qv = qu * fW
	qw = qu * fX
	qx = ct & 65535
	qy = qx * fX
	fY = qw + qx*fW + int32(uint32(qy)>>(uint(qt)%32))
	if uint32(fY) < uint32(qw) {
		goto d7
	}
	qz = qv
d8:
	qA = 16
	qB = qy&65535 | fY<<(uint(qA)%32)
	qC = qs << (uint(az) % 32)
	qD = int32(int64(qB) + int64(qC))
	qE = int32(int64((ct+(qz+int32(uint32(fY)>>(uint(qA)%32)))^-1-base.B2i32(uint32(qD) < uint32(qB)))*p) + int64(qC))
	if uint32(qD) < uint32(qE) {
		goto d9
	}
	qF = 0
ea:
	fZ = qF + qE
	if uint32(p) <= uint32(fZ) {
		goto eb
	}
	qG = fZ
ec:
	qH = int32(uint32(qG) >> (uint(az) % 32))
dS:
	qI = qH
ed:
	f5 = pT
	ai = qI
	goto aB
dQ:
	qI = 0
	goto ed
dR:
	cl = c
	pV = 0
	cm = ck
	goto dT
dU:
	co = p2
	cp = aB
	goto o
dV:
	co = p2
	cp = aB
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
	cr = cq + qa
	goto dX
ee:
	p9 = -2
	goto ef
eg:
	qa = p7
	goto eh
dY:
	ct = p3
	fW = int32(uint32(qb) >> 16)
	fX = cr & 65535
	qs = cm
	goto d6
d0:
	qk = qg + 65536
	goto d1
d2:
	qq = p
	goto d3
d4:
	fV = fU - p
	goto d5
d7:
	qz = qv + 65536
	goto d8
d9:
	qF = p
	goto ea
eb:
	qG = fZ - p
	goto ec
as:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f0 == 0 {
		vJ = base.I32_rem_u_s(0-f0, L)
		cx = vJ
		goto i
	}
	qJ = base.I32_rem_u_s(f0, L)
	if qJ != 0 {
		goto ei
	}
	qK = 0
ej:
	cx = qK
	goto i
ei:
	qK = L - qJ
	goto ej
at:
	qO = cu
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
	cx = aC - aD + q0
	goto i
ek:
	q0 = L
	goto el
az:
	q7 = q6 + 65536
	goto aA
aC:
	f6 = 11
	f7 = 0
	if ai == f7 {
		gd = f7
		goto p
	}
	if ai&1 == 0 {
		goto em
	}
	cy = ai
	f9 = f5
en:
	if cy == 1 {
		rf = f9
		goto O
	}
	aF = cy
	ga = f6
	aG = f9
	aH = base.B2i32(uint32(f6) <= uint32(cy))
	aE = aF
	U = ga
	cz = aG
	gb = aH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gb == 0 {
		goto eo
	}
	rb = aE
	rc = cz
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = rb - U
	if rd == 0 {
		gd = f7
		goto p
	}
	gc = rd
	re = rc
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = re ^ (int32(uint32(U)>>1) ^ U)
	aI = int32(uint32(gc) >> 1)
	if gc&2 == 0 {
		gc = aI
		re = cA
		goto eq
	}
	if aI == 1 {
		rf = cA
		goto O
	}
	if uint32(U) <= uint32(aI) {
		rb = aI
		rc = cA
		goto ep
	}
	aF = aI
	aG = cA
	aH = 0
	aE = aF
	cz = aG
	gb = aH
	goto P
er:
	if gd == -1 {
		W = f6
		goto c
	}
	goto aD
p:
	goto er
em:
	f8 = ai
	q8 = f5
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q9 = q8 ^ 14
	ra = int32(uint32(f8) >> 1)
	if f8&2 == 0 {
		f8 = ra
		q8 = q9
		goto es
	}
	cy = ra
	f9 = q9
	goto en
O:
	gd = 1 - rf&2
	goto p
eo:
	aF = U
	ga = aE
	aG = aE&U ^ cz
	aH = 1
	aE = aF
	U = ga
	cz = aG
	gb = aH
	goto P
aE:
	rj = cB & (cB - 1)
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
	gg = -1
	y = h
Q:
	gi = 4
	gj = 19
	gh = gi
	f = gj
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
	cR = 2
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>1)&127)+uint32(_consts[69]))))
	sM = (cR - f*sL) * sL
	sN = sM * (cR - f*sM)
	cS = int32(uint32(f) >> 16)
	cT = f & 65535
	if r <= cR {
		goto ey
	}
	sO = r
ez:
	sP = sO - 1
	sQ = sP
	gM = y
	gN = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = *(*int32)(unsafe.Add(a, uint32(gM)))
	sS = (sR - gN) * sN
	gO = 16
	sT = int32(uint32(sS) >> (uint(gO) % 32))
	sU = sT * cT
	sV = sS & 65535
	sW = sU + sV*cS + int32(uint32(sV*cT)>>(uint(gO)%32))
	sX = cS * sT
	if uint32(sW) < uint32(sU) {
		goto eB
	}
	sY = sX
eC:
	aP = int32(uint32(sW)>>(uint(gO)%32)) + base.B2i32(uint32(sR) < uint32(gN)) + sY
	sZ = sQ - 1
	if sZ != 0 {
		sQ = sZ
		gM = gM + 4
		gN = aP
		goto eA
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y+sP<<2)))
	if uint32(aQ) <= uint32(f) {
		goto eD
	}
	s1 = (aQ - aP) * sN
	gP = 16
	s2 = int32(uint32(s1) >> (uint(gP) % 32))
	s3 = s2 * cT
	s4 = s1 & 65535
	s5 = s3 + s4*cS + int32(uint32(s4*cT)>>(uint(gP)%32))
	s6 = s2 * cS
	if uint32(s5) < uint32(s3) {
		goto eE
	}
	s7 = s6
eF:
	cU = int32(uint32(s5)>>(uint(gP)%32)) + base.B2i32(uint32(aQ) < uint32(aP)) + s7
q:
	gQ = f
	ak = cU
eG:
	if ak == 0 {
		goto eH
	}
	gR = 0
	if ak == gR {
		cY = gR
		goto r
	}
	if ak&1 == 0 {
		goto eI
	}
	cV = ak
	gT = gQ
eJ:
	if cV == 1 {
		tf = gT
		goto R
	}
	aS = cV
	gU = f
	aT = gT
	aU = base.B2i32(uint32(f) <= uint32(cV))
	aR = aS
	V = gU
	cW = aT
	gV = aU
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gV == 0 {
		goto eK
	}
	tb = aR
	tc = cW
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = tb - V
	if td == 0 {
		cY = gR
		goto r
	}
	gW = td
	te = tc
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = te ^ (int32(uint32(V)>>1) ^ V)
	aV = int32(uint32(gW) >> 1)
	if gW&2 == 0 {
		gW = aV
		te = cX
		goto eM
	}
	if aV == 1 {
		tf = cX
		goto R
	}
	if uint32(V) <= uint32(aV) {
		tb = aV
		tc = cX
		goto eL
	}
	aS = aV
	aT = cX
	aU = 0
	aR = aS
	cW = aT
	gV = aU
	goto S
aG:
	m.StepsLeft = b - 1
	vL = Fn21702(m, h, c)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	if vL == 0 {
		goto j
	}
	Y = aZ
	goto d
eu:
	m.StepsLeft = b - 1
	vO = Fn21689(m, n+24, 0, h, 2)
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
	gg = vQ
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
	gf = rm
eS:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(gf)%32)))+uint32(_consts[63]))))
	aJ = 1
	rn = int32(uint32(gf+vN-aJ) >> (uint(aJ) % 32))
	ro = int32(int64(rk<<(uint(rn-aJ)%32)) + int64(int32(uint32(int32(uint32(aj)>>(uint(aJ)%32)))>>(uint(rn)%32))))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ro
	r = aJ
	gg = ro
	y = h
	goto Q
eN:
	rl = rk
	goto eO
eP:
	rm = 17
	goto eQ
eR:
	gf = rl
	goto eS
ew:
	rp = 0
	if r == rp {
		goto eT
	}
	if f < 0 {
		goto eU
	}
	cH = *(*int32)(unsafe.Add(a, uint32(y+r<<2-4)))
	if uint32(f) <= uint32(cH) {
		goto eV
	}
	gv = r - 1
	if gv == 0 {
		sI = cH
		goto eW
	}
	vT = *(*int32)(unsafe.Add(a, uint32(y+gv<<2-4)))
	cI = gv
	rU = cH
	cJ = vT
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
	gw = rW
e3:
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(gw)%32)))+uint32(_consts[63]))))
	rX = gw + vU
	rY = rX - 1
	aM = 33 - rX
	q = f << (uint(aM) % 32)
	rZ = int32(int64(q) ^ int64(int32(-1)))
	r0 = 16
	cK = int32(uint32(q) >> (uint(r0) % 32))
	aN = base.I32_div_u_s(rZ, cK)
	r1 = 65535
	gx = (rZ-cK*aN)<<(uint(r0)%32) | r1
	r2 = q & r1
	gy = r2 * aN
	if uint32(gy) <= uint32(gx) {
		cL = aN
		cM = gx
		goto s
	}
	r3 = aN - 1
	aO = int32(int64(gx) + int64(q))
	if uint32(aO) < uint32(q) {
		goto e4
	}
	if uint32(gy) <= uint32(aO) {
		goto e5
	}
	cL = aN - 2
	cM = int32(int64(aO) + int64(q))
s:
	r4 = int32(int64(rU<<(uint(aM)%32)) | int64(int32(uint32(cJ)>>(uint(rY)%32))))
	r5 = cM - gy
	cN = base.I32_div_u_s(r5, cK)
	r6 = (r5-cN*cK)<<16 | 65535
	r7 = cN * r2
	if uint32(r6) < uint32(r7) {
		goto e6
	}
	cO = cN
e7:
	sc = cO | cL<<16
	if cI <= 1 {
		goto e8
	}
	gz = int32(uint32(sc) >> 16)
	gA = cO & 65535
	gB = cI<<2 + y - 8
	cP = r4
	sd = cJ
	se = cI - 1
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = 16
	sg = int32(uint32(cP) >> (uint(sf) % 32))
	sh = sg * gz
	si = sg * gA
	sj = cP & 65535
	sk = sj * gA
	gC = si + sj*gz + int32(uint32(sk)>>(uint(sf)%32))
	if uint32(gC) < uint32(si) {
		goto fa
	}
	sl = sh
fb:
	sm = 16
	sn = sk&65535 | gC<<(uint(sm)%32)
	gD = *(*int32)(unsafe.Add(a, uint32(gB)))
	so = int32(int64(sd<<(uint(aM)%32)) | int64(int32(uint32(gD)>>(uint(rY)%32))))
	sp = sn + so
	sq = (cP+(sl+int32(uint32(gC)>>(uint(sm)%32)))^-1-base.B2i32(uint32(sp) < uint32(sn)))*q + so
	if uint32(sp) < uint32(sq) {
		goto fc
	}
	sr = 0
fd:
	gE = sr + sq
	if uint32(q) <= uint32(gE) {
		goto fe
	}
	gF = gE
ff:
	ss = se - 1
	if 0 < ss {
		gB = gB - 4
		cP = gF
		sd = gD
		se = ss
		goto e9
	}
	cQ = gF
	gG = gz
	gH = gA
	st = gD
fg:
	su = 16
	sv = int32(uint32(cQ) >> (uint(su) % 32))
	sw = sv * gG
	sx = sv * gH
	sy = cQ & 65535
	sz = sy * gH
	gI = sx + sy*gG + int32(uint32(sz)>>(uint(su)%32))
	if uint32(gI) < uint32(sx) {
		goto fh
	}
	sA = sw
fi:
	sB = 16
	sC = sz&65535 | gI<<(uint(sB)%32)
	sD = st << (uint(aM) % 32)
	sE = int32(int64(sC) + int64(sD))
	sF = int32(int64((cQ+(sA+int32(uint32(gI)>>(uint(sB)%32)))^-1-base.B2i32(uint32(sE) < uint32(sC)))*q) + int64(sD))
	if uint32(sE) < uint32(sF) {
		goto fj
	}
	sG = 0
fk:
	gJ = sG + sF
	if uint32(q) <= uint32(gJ) {
		goto fl
	}
	sH = gJ
fm:
	sI = int32(uint32(sH) >> (uint(aM) % 32))
eW:
	gK = sI
T:
	gQ = rp
	ak = gK
	goto eG
eT:
	gK = 0
	goto T
eU:
	rq = *(*int32)(unsafe.Add(a, uint32(y+r<<2-4)))
	if uint32(f) <= uint32(rq) {
		goto fn
	}
	rr = 0
fo:
	gk = rq - rr
	if r == 1 {
		gu = gk
		goto U
	}
	rs = f ^ -1
	rt = 16
	cC = int32(uint32(f) >> (uint(rt) % 32))
	aK = base.I32_div_u_s(rs, cC)
	ru = 65535
	gl = (rs-aK*cC)<<(uint(rt)%32) | ru
	rv = f & ru
	gm = aK * rv
	if uint32(gm) <= uint32(gl) {
		cD = aK
		cE = gl
		goto t
	}
	rw = aK - 1
	aL = f + gl
	if uint32(aL) < uint32(f) {
		goto fp
	}
	if uint32(gm) <= uint32(aL) {
		goto fq
	}
	cD = aK - 2
	cE = f + aL
t:
	rx = cE - gm
	cF = base.I32_div_u_s(rx, cC)
	ry = (rx-cF*cC)<<16 | 65535
	rz = cF * rv
	if uint32(ry) < uint32(rz) {
		goto fr
	}
	gn = cF
fs:
	if r < 2 {
		gu = gk
		goto U
	}
	rE = gn & 65535
	rF = 16
	rG = int32(uint32(gn|cD<<(uint(rF)%32)) >> (uint(rF) % 32))
	gp = r<<2 + y - 8
	cG = gk
	rH = r - 1
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	rI = 16
	rJ = int32(uint32(cG) >> (uint(rI) % 32))
	rK = rJ * rG
	rL = rJ * rE
	rM = cG & 65535
	rN = rM * rE
	gr = rL + rM*rG + int32(uint32(rN)>>(uint(rI)%32))
	if uint32(gr) < uint32(rL) {
		goto fu
	}
	rO = rK
fv:
	rP = 16
	rQ = gq + (rN&65535 | gr<<(uint(rP)%32))
	rR = gq - (cG+(rO+int32(uint32(gr)>>(uint(rP)%32)))+base.B2i32(uint32(rQ) < uint32(gq))+1)*f
	if uint32(rQ) < uint32(rR) {
		goto fw
	}
	rS = 0
fx:
	gs = rS + rR
	if uint32(f) <= uint32(gs) {
		goto fy
	}
	gt = gs
fz:
	rT = rH - 1
	if 0 < rT {
		gp = gp - 4
		cG = gt
		rH = rT
		goto ft
	}
	gu = gt
U:
	gK = gu
	goto T
fn:
	rr = f
	goto fo
fp:
	cD = rw
	cE = aL
	goto t
fq:
	cD = rw
	cE = aL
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
	gn = cF + rD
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
	gt = gs - f
	goto fz
eV:
	cI = r
	rU = 0
	cJ = cH
	goto eX
eY:
	rV = 1
	goto eZ
e0:
	rW = 17
	goto e1
e2:
	gw = rV
	goto e3
e4:
	cL = r3
	cM = aO
	goto s
e5:
	cL = r3
	cM = aO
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
	cO = cN + sb
	goto e7
fE:
	sa = -2
	goto fF
fG:
	sb = r8
	goto fH
e8:
	cQ = r4
	gG = int32(uint32(sc) >> 16)
	gH = cO & 65535
	st = cJ
	goto fg
fa:
	sl = sh + 65536
	goto fb
fc:
	sr = q
	goto fd
fe:
	gF = gE - q
	goto ff
fh:
	sA = sw + 65536
	goto fi
fj:
	sG = q
	goto fk
fl:
	sH = gJ - q
	goto fm
ex:
	gL = *(*int32)(unsafe.Add(a, uint32(y)))
	if gL == 0 {
		vV = base.I32_rem_u_s(0-gL, f)
		cU = vV
		goto q
	}
	sJ = base.I32_rem_u_s(gL, f)
	if sJ != 0 {
		goto fI
	}
	sK = 0
fJ:
	cU = sK
	goto q
fI:
	sK = f - sJ
	goto fJ
ey:
	sO = cR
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
	cU = aP - aQ + s0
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
	if uint32(gg) <= uint32(f) {
		goto fN
	}
	gi = 6 - gh
	gj = gh + f
	gh = gi
	f = gj
	goto ev
fO:
	switch cY {
	case 0:
		Y = cY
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
	gS = ak
	s8 = gQ
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = s8 ^ (int32(uint32(f)>>1) ^ f)
	ta = int32(uint32(gS) >> 1)
	if gS&2 == 0 {
		gS = ta
		s8 = s9
		goto fP
	}
	cV = ta
	gT = s9
	goto eJ
R:
	cY = 1 - tf&2
	goto r
eK:
	aS = V
	gU = aR
	aT = aR&V ^ cW
	aU = 1
	aR = aS
	V = gU
	cW = aT
	gV = aU
	goto S
fN:
	Y = 1
	goto d
dj:
	if cZ < 0 {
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
		g3 = aW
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
	g2 = tt + 4
	tu = *(*int32)(unsafe.Add(a, uint32(g2)))
	if tu == 0 {
		tt = g2
		goto fS
	}
	g3 = g2
	z = tu
	goto L
fT:
	tq = gZ - 1
	goto V
dk:
	c1 = c0
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 == 0 {
		goto fT
	}
	vW = *(*int32)(unsafe.Add(a, uint32(c1+(gY-4))))
	if vW == 0 {
		c1 = c1 - 4
		goto fU
	}
	tq = gZ
	goto V
dl:
	tl = aW
	g0 = tj - c0 - 4
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g0 == 0 {
		goto fW
	}
	tm = 4
	g1 = tl + tm
	tn = *(*int32)(unsafe.Add(a, uint32(g1)))
	if tn == -1 {
		tl = g1
		g0 = g0 - tm
		goto fV
	}
	to = g1
	tp = tn
	goto dm
fW:
	X = gX << 5
	goto M
u:
	vY = int32(*(*uint8)(unsafe.Add(a, uint32((tv-c2)&c2)+uint32(_consts[63]))))
	tw = vY + g4
	goto do
fX:
	if z&16711680 != 0 {
		goto fY
	}
	g4 = 22
	c2 = int32(uint32(z) >> 24)
	goto u
dn:
	if z&65280 == 0 {
		goto fX
	}
	g4 = 6
	c2 = int32(uint32(z) >> 8)
	goto u
fY:
	g4 = 14
	c2 = int32(uint32(z) >> 16)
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
	g6 = tC
	goto dy
dA:
	m.StepsLeft = b - 1
	Fn21651(m, k, E)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	goto dN
dC:
	m.StepsLeft = b - 1
	Fn21611(m, j, k, E)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	goto dD
dE:
	tM = int32(uint32(c5) >> 31)
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn21656(m, i, i, E)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21657(m, i, j, i)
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
	Fn21610(m, i, j, E)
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
	Fn21607(m, tZ)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn22869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, tl, e, tm, tn, to, tp, tq, b5, jw, eZ, bc, jx, tr, ts, tt int32
	var jy, tu, e0, e1, tv, jz, tw, tx, ty, b6, jA, tz, jB, tA, tB, tC int32
	var tD, tE, b7, jC, e2, bd, jD, tF, tG, tH, jE, tI, e3, e4, tJ, jF int32
	var tK, tL, tM, b8, jG, tN, jH, tO, X, x, jI, tP, tQ, jJ, tR, jK int32
	var tS, aC, e5, k, be, b9, jL, tT, e6, e7, e8, jM, tU, p, tV, tW int32
	var tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, e9, jN int32
	var bf, jO, jP, aD, bg, jQ, aE, fa, ca, cb, jR, jS, ub, jT, jU, fb int32
	var cc, N, uc, bh, fc, jV, jW, ud, ue, jX, fd, uf, jY, jZ, bi, j0 int32
	var bj, bk, u, j1, j2, fe, ug, Y, cd, uh, ce, cf, ff, ui, uj, j3 int32
	var fg, j4, fh, cg, uk, fi, j5, ul, fj, j6, j7, um, un, uo, Z, fk int32
	var up, bl, fl, ch, uq, j8, j9, ur, ka, kb, kc, kd, us, ke, ut, an int32
	var kf, ci, uu, uv, cj, kg, ck, kh, aF, aG, bm, ki, cl, cm, cn, co int32
	var uw, bn, ux, bo, uy, bp, uz, fm, kj, kk, kl, cp, fn, fo, km, kn int32
	var fp, fq, bq, ko, kp, cq, uA, kq, fr, kr, ks, br, kt, ku, bs, aH int32
	var aI, kv, cr, cs, ct, cu, uB, bt, uC, bu, uD, bv, uE, fs, kw, kx int32
	var ky, cv, ft, kz, fu, kA, bw, fv, fw, kB, kC, cw, uF, kD, fx, kE int32
	var kF, cx, fy, fz, uG, kG, j, kH, i, uH, bx, kI, cy, kJ, aJ, kK int32
	var by, aK, cz, cA, cB, cC, uI, bz, uJ, bA, uK, bB, uL, fA, kL, kM int32
	var kN, cD, fB, fC, kO, kP, fD, kQ, bC, fE, kR, cE, uM, kS, fF, kT int32
	var kU, fG, uN, cF, kV, uO, kW, kX, kY, cG, aa, cH, uP, fH, bD, uQ int32
	var kZ, k0, fI, bE, fJ, cI, k1, uR, fK, fL, k2, k3, uS, fM, k4, uT int32
	var k5, k6, k7, uU, cJ, k8, k9, fN, cK, fO, fP, la, uV, uW, lb, lc int32
	var ld, fQ, le, lf, cL, uX, lg, uY, lh, uZ, li, u0, fR, lj, lk, fS int32
	var ll, lm, ao, fT, ln, lo, lp, h, lq, lr, cM, ls, O, lt, cN, lu int32
	var u1, fU, u2, fV, lv, fW, lw, fX, bF, fY, cO, lx, u3, fZ, f0, ly int32
	var lz, u4, f1, lA, u5, lB, lC, lD, u6, cP, lE, lF, f2, cQ, f3, f4 int32
	var lG, u7, u8, lH, lI, lJ, f5, lK, lL, cR, cS, ab, aL, P, cT, n int32
	var f6, f7, u9, lM, f8, l, lN, lO, ac, lP, lQ, lR, lS, f9, lT, lU int32
	var va, cU, lV, ga, gb, lW, lX, cV, vb, gc, lY, gd, lZ, l4, l5, l6 int32
	var cW, vc, l7, ge, vd, cX, cY, l8, l9, ma, gf, cZ, mb, ve, c0, vf int32
	var vg, mc, vh, md, me, mf, mg, mh, mi, gg, mj, vi, gh, mk, ml, vj int32
	var c1, mm, gi, gj, gk, gl, mn, vk, vl, mo, mp, mq, gm, mr, ms, mt int32
	var mu, vm, vn, mv, gn, vo, mw, c2, gp, gq, gr, mx, vp, vq, my, mz int32
	var mA, ad, c3, mB, gs, gt, mC, vr, mD, mE, c4, gu, mF, aM, mG, aN int32
	var mH, vs, c5, vt, mI, vu, mJ, vv, mK, mL, mM, c6, mN, mO, c7, mP int32
	var gv, bG, gw, c8, mQ, vw, gx, gy, mR, mS, vx, gz, mT, vy, mU, mV int32
	var mW, vz, c9, mX, mY, gA, da, gB, gC, mZ, vA, vB, m0, m1, m2, gD int32
	var m3, m4, db, m5, gE, vC, aO, m6, m7, aP, gF, gG, m8, aQ, aR, vD int32
	var gH, gI, vE, m9, gJ, na, gK, gL, nb, gM, gN, gO, vF, nc, ap, nd int32
	var ne, gP, nf, ng, nh, gQ, ni, nj, nk, dc, aS, nl, nm, gR, nn, no int32
	var dd, np, nq, de, nr, gS, bH, gT, df, ns, vG, gU, gV, nt, nu, vH int32
	var gW, nv, vI, nw, nx, ny, vJ, dg, nz, nA, gX, dh, gY, gZ, nB, vK int32
	var vL, nC, nD, nE, g0, nF, nG, di, aT, nH, f, C, D, q, g1, d int32
	var E, nI, ae, v, g2, F, g3, vM, vN, vO, vP, nJ, nK, vQ, nL, nM int32
	var bI, vR, nN, vS, aU, bJ, g4, dj, bK, vT, vU, nO, g5, nP, nQ, g6 int32
	var nR, nS, nT, g7, dk, g8, dl, nU, nV, vV, dm, g9, nW, nX, vW, ha int32
	var nY, vX, nZ, n0, n1, vY, dn, n2, n3, hb, do, hc, hd, n4, vZ, v0 int32
	var n5, n6, n7, he, n8, n9, dp, hf, v1, bL, bM, v2, oa, v3, aV, aq int32
	var bN, aW, bO, dq, ob, oc, hg, od, dr, oe, of, og, oh, ds, oi, oj int32
	var ok, v4, ol, om, v5, dt, on, du, v6, hh, v7, v8, hi, v9, wa, hj int32
	var oo, hk, op, hl, aX, hm, dv, wb, wc, wd, we, wf, wg, wh, wi, oq int32
	var or, os, ot, ou, ov, wj, wk, bP, aY, aZ, ow, ox, bQ, oy, oz, r int32
	var G, hn, wl, oA, wm, oB, oC, oD, y, af, bR, wn, oE, ho, wo, hp int32
	var Q, hq, ar, dw, dx, wp, hr, dy, wq, oF, as, hs, ht, oG, dz, hu int32
	var hv, oH, oI, g, a0, at, hw, hx, wr, oJ, oK, oL, oM, oN, ws, wt int32
	var dA, dB, wu, ag, dC, oO, dD, wv, hy, ww, wx, hz, oP, wy, wz, dE int32
	var oQ, hA, hB, a1, hC, wA, dF, wB, wC, wD, wE, wF, wG, wH, oR, hD int32
	var oS, wI, ah, oT, H, oU, hE, R, oV, oW, hF, oX, oY, dG, oZ, dH int32
	var o0, o1, hG, o2, o3, o4, o5, o6, wJ, o7, a2, wK, hH, o8, o9, wL int32
	var hI, pa, wM, dI, pb, hJ, dJ, hK, hL, pc, wN, wO, pd, pe, pf, hM int32
	var pg, ph, dK, wP, pi, hN, hO, au, hP, dL, pj, wQ, wR, pk, dM, pl int32
	var wS, wT, pm, pn, po, pp, pq, pr, bS, ai, dN, ps, dO, wU, pt, hQ int32
	var dP, hR, a3, pu, a4, pv, wV, pw, wW, dQ, wX, px, wY, py, pz, pA int32
	var hS, a5, dR, pB, pC, dS, pD, pE, hT, dT, hU, dU, pF, pG, wZ, dV int32
	var hV, pH, pI, w0, hW, pJ, w1, pK, pL, pM, w2, dW, pN, pO, hX, dX int32
	var hY, hZ, pP, w3, w4, pQ, pR, pS, h0, pT, pU, dY, h1, pV, pW, dZ int32
	var pX, pY, h2, d0, h3, d1, pZ, p0, w5, d2, h4, p1, p2, w6, h5, p3 int32
	var w7, p4, p5, p6, w8, d3, p7, p8, h6, d4, h7, h8, p9, w9, xa, qa int32
	var qb, qc, h9, qd, qe, d5, qf, qg, qh, ia, xb, qi, av, ib, qj, ic int32
	var id, qk, xc, xd, ql, qm, qn, qo, qp, ie, ig, qq, xe, xf, qr, qs int32
	var qt, ih, ii, d6, aw, d7, ij, ik, qu, xg, qv, d8, il, a6, qw, a7 int32
	var qx, xh, d9, xi, qy, xj, xk, qz, qA, a8, ea, qB, qC, eb, qD, qE int32
	var im, ec, in, ed, qF, qG, xl, ee, io, qH, qI, xm, ip, qJ, xn, qK int32
	var qL, qM, xo, ef, qN, qO, iq, eg, ir, is, qP, xp, xq, qQ, qR, qS int32
	var it, qT, qU, eh, iu, qV, qW, ei, qX, qY, iv, ej, iw, ek, qZ, q0 int32
	var xr, el, ix, q1, q2, xs, iy, q3, xt, q4, q5, q6, xu, em, q7, q8 int32
	var iz, en, iA, iB, q9, xv, xw, ra, rb, rc, iC, rd, re, eo, aj, ax int32
	var iD, iE, rf, iF, rg, rh, ri, rj, rk, rl, rm, rn, iG, ro, rp, rq int32
	var rr, rs, ep, eq, rt, xx, ru, xy, xz, xA, er, z, A, S, bT, iH int32
	var es, ak, xB, xC, xD, xE, xF, xG, rv, xH, xI, rw, xJ, et, iI, xK int32
	var eu, rx, ev, xL, iJ, xM, xN, iK, ry, xO, xP, ew, rz, iL, iM, ex int32
	var ey, xQ, ez, xR, rA, xS, xT, rB, xU, xV, rC, xW, xX, rD, iN, rE int32
	var rF, bU, iO, iP, rG, xY, xZ, rH, rI, rJ, rK, iQ, x0, iR, iS, T int32
	var iT, bV, iU, iV, iW, rL, x1, x2, rM, rN, rO, rP, eA, rQ, eB, rR int32
	var rS, rT, rU, iX, rV, rW, eC, rX, rY, iY, eD, iZ, eE, rZ, r0, x3 int32
	var eF, i0, r1, r2, x4, i1, r3, x5, r4, r5, r6, x6, eG, r7, r8, i2 int32
	var eH, i3, i4, r9, x7, x8, sa, sb, sc, i5, sd, se, eI, x9, sf, i6 int32
	var i7, i8, sg, sh, bW, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, ya int32
	var c, ay, B, al, U, t, az, aA, V, yb, yc, si, sj, yd, i9, ye int32
	var sk, bX, sl, ja, eT, yf, eU, sm, jb, yg, yh, sn, so, yi, yj, sp int32
	var jc, sq, jd, sr, eV, je, ss, st, yk, yl, ym, jf, su, yn, sv, bY int32
	var bZ, sw, jg, sx, yo, yp, yq, sy, sz, yr, ys, yt, eW, jh, sA, ji int32
	var yu, jj, sB, sC, yv, sD, yw, yx, b0, am, jk, o, yy, sE, sF, yz int32
	var yA, w, jl, yB, yC, yD, yE, aB, sG, sH, sI, a9, ba, sJ, yF, yG int32
	var sK, yH, yI, jm, sL, sM, sN, sO, jn, jo, yJ, sP, sQ, yK, bb, jp int32
	var b1, b2, sR, sS, jq, jr, yL, sT, sU, sV, sW, sX, sY, sZ, I, J int32
	var yM, s0, yN, eX, yO, s1, yP, s2, yQ, yR, yS, yT, s3, s4, s5, js int32
	var s6, jt, yU, s7, s8, s9, ta, tb, tc, td, K, te, L, yV, tf, yW int32
	var eY, yX, yY, yZ, y0, y1, y2, tg, th, y3, y4, W, ti, tj, tk, y5 int32
	var y6, b3, b4 int32
	var ju, jv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ug, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uI, uJ, uK, uL, uM
	_, _, _, _, _ = uO, uY, uZ, u0, wm
	s = 0
	tl = m.G0
	e = tl - 7360
	m.G0 = e
	tm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < tm {
		b3 = s
		b4 = e
		goto i
	}
	if base.B2i32(uint32(l2) < 3)&base.B2i32(uint32(l1) <= 1) == 0 {
		goto aI
	}
	switch l2 {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	}
j:
	if l1 != 0 {
		goto aL
	}
	X = 65536
aM:
	x = int32(uint32(X) >> 4)
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if jI <= 1114111 {
		goto aN
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))))
	if tQ == 0 {
		goto aO
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	tS = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[71])))
	aC = jK
	e5 = tR + tS<<2 + 60
y:
	k = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	be = l0 + 44
	b9 = jI >> 4
	if b9 <= 0 {
		aD = k
		bg = s
		goto z
	}
	jL = 4
	tT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e6 = b9<<2 + aC - jL
	e7 = b9
	e8 = b9<<(uint(jL)%32) + 511
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e6)))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(e7+(l0+51)))))
	if tU != 0 {
		goto aQ
	}
	if jM != k {
		goto b
	}
aR:
	e9 = 1
	jN = e7 - e9
	if uint32(e9) < uint32(jN+e9) {
		e6 = e6 - 4
		e7 = jN
		e8 = e8 - 16
		goto aP
	}
	aD = k
	bg = s
z:
	jQ = int32(uint32(bg) >> 4)
	if uint32(jQ) < uint32(x) {
		goto aS
	}
	jT = aC
aT:
	jU = jT
	fb = bg
	cc = X
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cc
	N = l0 + 52
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = 0
	fc = e + 416
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cc) <= uint32(bh) {
		fd = be
		goto A
	}
	jV = int32(uint32(bh) >> 4)
	jW = jU + jV<<2
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(jV+N))))
	if ud == 0 {
		fd = jW
		goto A
	}
	ue = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = 2
	fd = uc + ue<<(uint(jX)%32) + bh&15<<(uint(jX)%32)
A:
	uf = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = uf
	jY = bh + 1
	if jY != 128 {
		bh = jY
		fc = fc + 4
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -4294967296
	jZ = 4
	bi = e + 288
	j0 = e + 300
	bj = e + 32
	bk = e + 160
	u = 0
	j1 = 64
	j2 = jZ
	fe = 148
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ug = base.B2i32(u == x)
	if u == x {
		goto aX
	}
	Y = j2
aY:
	if u == x {
		goto aZ
	}
	cd = j1
a0:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = uh + u<<2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ff = u + N
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if ui == 1 {
		goto a1
	}
	if uint32(Y) < 2 {
		Z = cf
		goto o
	}
	fj = ce + 4
	j6 = u
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 + 1
	if uint32(u+Y) <= uint32(j7) {
		Z = cf
		goto o
	}
	um = *(*int32)(unsafe.Add(a, uint32(fj)))
	if um == cf {
		fj = fj + 4
		j6 = j7
		goto a2
	}
	m.StepsLeft = b - 1
	un = Fn22868(m, l0, u)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if 0 <= un {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	W = l0
	ti = e
a3:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(W)+20)) = -4294967296
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(W)+28))
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = tk
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = tk
	y5 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	m.StepsLeft = b - 1
	Fn21885(m, y5)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = 0
	b3 = tj
	b4 = ti
i:
	m.G0 = b4 + 7360
	m.StepsLeft = b
	return b3
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b3 = s
	b4 = e
	goto i
aK:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tB
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = tC
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b7 = tE >> 4
	if b7 <= 0 {
		goto p
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 != 1 {
		goto a4
	}
	e4 = s
a5:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+e4))))
	if tJ != 0 {
		goto p
	}
	jF = jC + e4<<2
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	*(*int32)(unsafe.Add(a, uint32(jF))) = tK
p:
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if tL <= 0 {
		goto j
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = tM
	jG = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*int32)(unsafe.Add(a, uint32(b8))) = tN
	jH = jG + 1
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jH < tO {
		b8 = b8 + 4
		jG = jH
		goto a6
	}
	goto j
aJ:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tn
	to = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = to
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b5 = tq >> 4
	if b5 <= 0 {
		goto q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 != 1 {
		goto a7
	}
	e1 = s
a8:
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+e1))))
	if tv != 0 {
		goto q
	}
	jz = jw + e1<<2
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	*(*int32)(unsafe.Add(a, uint32(jz))) = tw
q:
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if tx <= 0 {
		goto j
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = ty
	jA = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	*(*int32)(unsafe.Add(a, uint32(b6))) = tz
	jB = jA + 1
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB < tA {
		b6 = b6 + 4
		jA = jB
		goto a9
	}
	goto j
a7:
	eZ = s
	bc = jw
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = l0 + eZ
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(jx+52))))
	if tr == 0 {
		goto bb
	}
bc:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(jx+53))))
	if tt == 0 {
		goto bd
	}
be:
	e0 = eZ + 2
	if b5&2147483646 != e0 {
		eZ = e0
		bc = bc + 8
		goto ba
	}
	if b5&1 == 0 {
		goto q
	}
	e1 = e0
	goto a8
bb:
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ts
	goto bc
bd:
	jy = bc + 4
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(jy))))
	*(*int32)(unsafe.Add(a, uint32(jy))) = tu
	goto be
a4:
	e2 = s
	bd = jC
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = l0 + e2
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(jD+52))))
	if tF == 0 {
		goto bg
	}
bh:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(jD+53))))
	if tH == 0 {
		goto bi
	}
bj:
	e3 = e2 + 2
	if b7&2147483646 != e3 {
		e2 = e3
		bd = bd + 8
		goto bf
	}
	if b7&1 == 0 {
		goto p
	}
	e4 = e3
	goto a5
bg:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = tG
	goto bh
bi:
	jE = bd + 4
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	*(*int32)(unsafe.Add(a, uint32(jE))) = tI
	goto bj
aL:
	X = 4096
	goto aM
aN:
	tP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = tP
	e5 = l0 + 44
	goto y
aO:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = jJ
	e5 = jJ + 278524
	goto y
bk:
	bf = e8 & 2147483136
	if bf == 1114112 {
		goto bl
	}
	jP = k
bm:
	if uint32(bf) < uint32(X) {
		aD = jP
		bg = bf
		goto z
	}
	jU = aC
	fb = bf
	cc = bf
	goto aU
b:
	goto bk
aQ:
	p = tT + jM<<2
	tV = *(*int32)(unsafe.Add(a, uint32(p)))
	if tV != k {
		goto b
	}
	tW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if tW != k {
		goto b
	}
	tX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if tX != k {
		goto b
	}
	tY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if tY != k {
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if tZ != k {
		goto b
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if t0 != k {
		goto b
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if t1 != k {
		goto b
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if t2 != k {
		goto b
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if t3 != k {
		goto b
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if t4 != k {
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if t5 != k {
		goto b
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if t6 != k {
		goto b
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if t7 != k {
		goto b
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if t8 != k {
		goto b
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if t9 != k {
		goto b
	}
	ua = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if ua == k {
		goto aR
	}
	goto b
bl:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = jO
	jP = jO
	goto bm
aS:
	aE = aC + int32(uint32(bg)>>2)
	fa = jQ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = l0 + fa
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ca+52))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+53))) = uint8(cb)
	jR = 4
	*(*int32)(unsafe.Add(a, uint32(aE+jR))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+54))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+55))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = aD
	jS = fa + jR
	if x != jS {
		aE = aE + 16
		fa = jS
		goto bn
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = ub
	goto aT
bo:
	if j < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	i = Fn21883(m, j<<2)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	if i == 0 {
		goto B
	}
	base.MemoryCopy(m, i, e+416, int32(512))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bx != 0 {
		goto bp
	}
	cF = -1
bq:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kV)+16)) = 64
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	if uint32(j) < 4159 {
		goto br
	}
	if uint32(j) < 32831 {
		goto bs
	}
	uO = base.B2i32(uint32(j) < 131135)
	if uint32(j) < 131135 {
		goto bt
	}
	kW = 1500007
bu:
	if uint32(j) < 131135 {
		goto bv
	}
	kX = 2097151
bw:
	if uint32(j) < 131135 {
		goto bx
	}
	kY = 21
by:
	cG = kX
	aa = kW
	cH = kY
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	m.StepsLeft = b - 1
	Fn21885(m, 0)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	fH = aa << 2
	m.StepsLeft = b - 1
	bD = Fn21883(m, fH)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD == 0 {
		rl = l0
		rm = l1
		rn = l2
		iG = l3
		ro = e
		rp = X
		rq = be
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if fH != 0 {
		goto bz
	}
bA:
	kZ = 64
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kZ
	k0 = 128
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = 0
	fJ = i + 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k1 = i + bE<<2
	uR = *(*int32)(unsafe.Add(a, uint32(k1)))
	fK = bE + 1
	fL = fJ
	k2 = uR
	k3 = fK
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uS = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = uS + k2*37
	k4 = k3 + 1
	if k4 < cI+bE {
		fL = fL + 4
		k2 = fM
		k3 = k4
		goto bC
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k5 = fM << (uint(uT) % 32)
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k7 = 1
	uU = base.I32_rem_u_s(fM, k6-k7)
	cJ = uU + k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fI+cJ<<2)))
	if k8 == 0 {
		goto bD
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = k8
	cK = cJ
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fN&(k9^-1) != k5 {
		goto E
	}
	if 0 < cI {
		goto bF
	}
	if cI == 0 {
		cL = cK
		goto F
	}
E:
	fQ = base.I32_rem_s(cJ+cK, k6)
	le = *(*int32)(unsafe.Add(a, uint32(fI+fQ<<2)))
	if le != 0 {
		fN = le
		cK = fQ
		goto bE
	}
	lf = fQ
bG:
	cL = lf ^ -1
F:
	if cL < 0 {
		goto bH
	}
bI:
	if bE < 64 {
		bE = fK
		fJ = fJ + 4
		goto bB
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lg = uX >> 4
	if lg < 9 {
		goto bJ
	}
	uY = base.B2i32(uint32(j) < 4111)
	if uint32(j) < 4111 {
		goto bK
	}
	lh = 32767
bL:
	uZ = base.B2i32(uint32(j) < 131087)
	if uint32(j) < 131087 {
		goto bM
	}
	li = 2097151
bN:
	u0 = base.B2i32(uint32(j) < 32783)
	if uint32(j) < 32783 {
		goto bO
	}
	fR = li
bP:
	if uint32(j) < 4111 {
		goto bQ
	}
	lj = 15
bR:
	if uint32(j) < 131087 {
		goto bS
	}
	lk = 21
bT:
	if uint32(j) < 32783 {
		goto bU
	}
	fS = lk
bV:
	if uint32(j) < 4111 {
		goto bW
	}
	ll = 50021
bX:
	if uint32(j) < 131087 {
		goto bY
	}
	lm = 1500007
bZ:
	if uint32(j) < 32783 {
		goto b0
	}
	ao = lm
b1:
	fT = ao << 2
	ln = 4
	lo = 8
	lp = cH
	h = k0
	lq = cG
	lr = aa
	cM = bD
	ls = 0
	O = lo
	lt = kZ
	cN = aa
	lu = ln
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == x {
		goto b3
	}
	cS = lp
	ab = lq
	aL = lr
	P = cM
	cT = ls
	n = lt
	f6 = cN
	f7 = lu
b4:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	switch u9 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)))
	mt = 2
	mu = ms + O<<(uint(mt)%32)
	vm = *(*int32)(unsafe.Add(a, uint32(mu)))
	vn = *(*int32)(unsafe.Add(a, uint32(ms+vm<<(uint(mt)%32))))
	*(*int32)(unsafe.Add(a, uint32(mu))) = vn
	aT = h
l:
	nH = O + f7
	if nH < lg {
		lp = cS
		h = aT
		lq = ab
		lr = aL
		cM = P
		ls = cT
		O = nH
		lt = n
		cN = f6
		lu = f7
		goto b2
	}
	f = l0
	C = l1
	D = l2
	q = l3
	g1 = aT
	d = e
	E = P
	nI = f6
	ae = fb
	v = X
	g2 = s
	F = be
b7:
	g3 = 0
	vM = *(*int32)(unsafe.Add(a, uint32(q)))
	if g3 < vM {
		c = f
		ay = C
		B = D
		al = q
		U = d
		t = g3
		az = E
		aA = v
		V = F
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn21885(m, vN)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if 262160 <= uint32(g1) {
		goto b8
	}
	if cF < 0 {
		goto b9
	}
	vP = *(*int32)(unsafe.Add(a, uint32(f)))
	nJ = 2
	nK = *(*int32)(unsafe.Add(a, uint32(vP+cF<<(uint(nJ)%32))))
	vQ = *(*int32)(unsafe.Add(a, uint32(i+nK<<(uint(nJ)%32))))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = vQ
	nL = nK
ca:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = nL
	nM = 6
	bI = int32(uint32(v) >> (uint(nM) % 32))
	vR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if vR>>(uint(nM)%32) <= bI {
		goto cb
	}
	nN = 1
	vS = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = vS
	bJ = -1
	g4 = d + 5312
	dj = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*uint16)(unsafe.Add(a, uint32(g4))) = uint16(bK)
	vT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bK != vT {
		g5 = -1
		goto G
	}
	if bJ < 0 {
		g5 = dj
		goto G
	}
	vU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nO = 0
	if base.B2i32(bJ+31 != dj)|base.B2i32(nO <= vU) == nO {
		goto cd
	}
ce:
	g5 = bJ
G:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = bK + 48
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = bK + 32
	nP = 16
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = bK + nP
	nQ = dj + 1
	if int32(uint32(x-nN)>>2)+nN != nQ {
		aU = aU + nP
		bJ = g5
		g4 = g4 + 2
		dj = nQ
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4095
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539613559
	g6 = 0
	base.MemoryFill(m, E, g6, int32(24028))
	nR = 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = nR
	nS = d + 5312
	nT = bI - nR
	if g6 <= nT {
		goto cf
	}
cg:
	hf = 0
	v1 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bL = v1 >> 4
	bM = x & 4096
	v2 = base.B2i32(bL <= bM)
	if v2 == hf {
		goto ch
	}
	ox = hf
	bQ = s
ci:
	oy = 5
	oz = (bL - bM) >> (uint(oy) % 32)
	r = (oz+31)>>(uint(oy)%32) + bI
	G = r + oz + ox
	m.StepsLeft = b - 1
	hn = Fn21883(m, G<<1+2)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = hn
	if hn == 0 {
		goto cj
	}
	oA = int32(uint32(v) >> 5)
	if oA != 0 {
		goto ck
	}
cl:
	if G < 4126 {
		goto cm
	}
	if uint32(G) < 32798 {
		goto cn
	}
	wm = base.B2i32(uint32(G) < 131102)
	if uint32(G) < 131102 {
		goto co
	}
	oB = 1500007
cp:
	if uint32(G) < 131102 {
		goto cq
	}
	oC = 2097151
cr:
	if uint32(G) < 131102 {
		goto cs
	}
	oD = 21
ct:
	y = oB
	af = oC
	bR = oD
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR
	if uint32(y) <= uint32(nI) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn21885(m, E)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	oE = y << 2
	m.StepsLeft = b - 1
	ho = Fn21883(m, oE)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	hp = oE
	Q = ho
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	if hp != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 32
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = ju
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = ju
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = ju
	hq = 0
	if bQ&1 != 0 {
		goto cz
	}
	as = hq
	hs = hq
	ht = s
	oG = hq
	dz = s
cA:
	hu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= bM {
		goto cB
	}
	hv = 1
	oH = -1
	oI = hu
	g = r
	a0 = int32(uint32(v)>>2) & 16384
	at = bM
	hw = hu
	hx = g2
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wr = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if wr < 65536 {
		goto cD
	}
	oJ = 3
cE:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(at+N))))
	oL = 0
	oM = base.B2i32(oK == oL) & base.B2i32(hw < oL)
	if oM != 0 {
		goto cF
	}
	oN = oK
cG:
	switch oN {
	case 0:
		aj = oI
		ax = g
		goto e
	case 1:
		goto cH
	case 2:
		goto cI
	default:
	}
	wI = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+48))
	oT = g << 1
	H = wI + a0
	oU = at
	hE = oT
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = hE + ah
	oV = 2
	oW = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint16)(unsafe.Add(a, uint32(R+oV))) = uint16(oW)
	hF = 4
	oX = *(*int32)(unsafe.Add(a, uint32(H+hF)))
	*(*uint16)(unsafe.Add(a, uint32(R+hF))) = uint16(oX)
	oY = 6
	dG = 8
	oZ = *(*int32)(unsafe.Add(a, uint32(H+dG)))
	*(*uint16)(unsafe.Add(a, uint32(R+oY))) = uint16(oZ)
	dH = 12
	o0 = *(*int32)(unsafe.Add(a, uint32(H+dH)))
	*(*uint16)(unsafe.Add(a, uint32(R+dG))) = uint16(o0)
	o1 = 10
	hG = 16
	o2 = *(*int32)(unsafe.Add(a, uint32(H+hG)))
	*(*uint16)(unsafe.Add(a, uint32(R+o1))) = uint16(o2)
	o3 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	*(*uint16)(unsafe.Add(a, uint32(R+dH))) = uint16(o3)
	o4 = 14
	o5 = *(*int32)(unsafe.Add(a, uint32(H+24)))
	*(*uint16)(unsafe.Add(a, uint32(R+o4))) = uint16(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(H+28)))
	*(*uint16)(unsafe.Add(a, uint32(R+hG))) = uint16(o6)
	wJ = int32(uint32(o6)>>(uint(hG)%32))&3 | (int32(uint32(o5)>>(uint(o4)%32))&dH | (int32(uint32(o3)>>(uint(dH)%32))&48 | (int32(uint32(o2)>>(uint(o1)%32))&192 | (int32(uint32(o0)>>(uint(dG)%32))&768 | (int32(uint32(oZ)>>(uint(oY)%32))&3072 | (int32(uint32(oX)>>(uint(hF)%32))&12288 | int32(uint32(oW)>>(uint(oV)%32))&49152))))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(wJ)
	o7 = oU + dG
	if uint32(o7) < uint32(at+32) {
		H = H + 32
		oU = o7
		hE = hE + 18
		goto cJ
	}
	a2 = ah + oT
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	hH = a2 + 2
	o8 = wK
	o9 = g + 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	hI = wL + o8*37
	pa = o9 + 1
	if pa < g+hs {
		hH = hH + 2
		o8 = hI
		o9 = pa
		goto cK
	}
	wM = base.I32_rem_u_s(hI, ht-hv)
	dI = wM + 1
	pb = *(*int32)(unsafe.Add(a, uint32(as+dI<<2)))
	if pb == 0 {
		goto cL
	}
	hJ = pb
	dJ = dI
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ&(dz^oH) != hI<<(uint(oG)%32) {
		goto I
	}
	if bQ&1 == 0 {
		dK = dJ
		goto J
	}
	hK = ah + hJ&dz<<1 - 2
	hL = a2
	pc = hs + hv
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(hL))))
	if wN != wO {
		goto I
	}
	pd = 2
	pe = 1
	pf = pc - pe
	if pe < pf {
		hK = hK + pd
		hL = hL + pd
		pc = pf
		goto cN
	}
	dK = dJ
J:
	if dK < 0 {
		goto K
	}
	wP = *(*int32)(unsafe.Add(a, uint32(as+dK<<2)))
	pi = wP & dz
	if pi == 0 {
		goto K
	}
	qf = g
	qg = pi - 1
cO:
	aj = qg | 32768
	ax = qf
e:
	if oM != 0 {
		goto cP
	}
	iD = hw
cQ:
	iE = 0
	rf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(iD < iE)|base.B2i32(iE <= rf) == iE {
		goto cR
	}
	iF = rf
cS:
	rg = 1
	*(*uint16)(unsafe.Add(a, uint32(d+928+hx<<(uint(rg)%32)))) = uint16(aj)
	rh = hx + rg
	ri = at + 32
	if ri < bL {
		oI = iF
		g = ax
		a0 = a0 + 128
		at = ri
		hw = iD
		hx = rh
		goto cC
	}
	rs = iF
	ep = ax
	eq = rh
cT:
	if rs < 0 {
		goto cU
	}
cV:
	if ep <= 32798 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = 0
	eO = Q
	eP = as
	eQ = ae
	eR = v
	eS = F
r:
	m.StepsLeft = b - 1
	Fn21885(m, eP)
	a = m.M
	b = m.StepsLeft
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+40)) = eQ
	c = bW
	ay = eJ
	B = eK
	al = eL
	U = eM
	t = eN
	az = eO
	aA = eR
	V = eS
d:
	m.StepsLeft = b - 1
	Fn21885(m, az)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 < yc {
		W = c
		ti = U
		goto a3
	}
	si = 1
	sj = 0
	if base.B2i32(t&si == sj)|base.B2i32(B != si) == sj {
		goto cX
	}
	bX = t << 1
	if B == 0 {
		goto cY
	}
	if B != 1 {
		goto cZ
	}
	jc = bX
	sq = t
c0:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	je = sr + eV<<2
	ss = *(*int32)(unsafe.Add(a, uint32(je-4)))
	st = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ss == st {
		goto c1
	}
c2:
	if ss != jd {
		goto c3
	}
	jf = eV
	su = st
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jf + 1
	*(*int32)(unsafe.Add(a, uint32(sr+jf<<2))) = su
	yn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sv = yn
c5:
	b0 = jc
	am = sq
	jk = sv<<2 + jc
L:
	m.StepsLeft = b - 1
	o = Fn21883(m, jk+40)
	a = m.M
	b = m.StepsLeft
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	if o == 0 {
		goto c6
	}
	jv = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = jv
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = jv
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = jv
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(o)+23)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(o)+22)) = uint8(ay)
	jl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jl
	yB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(yB)
	yC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = yD
	yE = int32(uint32(jl+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(yE)
	aB = o + 40
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if jl <= aA {
		goto c7
	}
	if b0 != 0 {
		goto c8
	}
c9:
	bb = aB + am<<1
s:
	jp = o + 4
	b1 = aB + b0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch B - 1 {
	case 0:
		goto da
	case 1:
		goto db
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = bb
	if w <= 0 {
		goto c
	}
	sR = w & 7
	if sR == 0 {
		goto dc
	}
	sS = sR
	jq = bb
	jr = b2
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*uint16)(unsafe.Add(a, uint32(jq))) = uint16(yL)
	sT = jq + 2
	sU = jr + 4
	sV = sS - 1
	if sV != 0 {
		sS = sV
		jq = sT
		jr = sU
		goto dd
	}
	sW = sT
	sX = sU
	sY = w & -8
de:
	if uint32(w) < 8 {
		goto c
	}
	sZ = sY + 8
	I = sW
	J = sX
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(yM)
	s0 = 4
	yN = *(*int32)(unsafe.Add(a, uint32(J+s0)))
	*(*uint16)(unsafe.Add(a, uint32(I+2))) = uint16(yN)
	eX = 8
	yO = *(*int32)(unsafe.Add(a, uint32(J+eX)))
	*(*uint16)(unsafe.Add(a, uint32(I+s0))) = uint16(yO)
	s1 = 12
	yP = *(*int32)(unsafe.Add(a, uint32(J+s1)))
	*(*uint16)(unsafe.Add(a, uint32(I+6))) = uint16(yP)
	s2 = 16
	yQ = *(*int32)(unsafe.Add(a, uint32(J+s2)))
	*(*uint16)(unsafe.Add(a, uint32(I+eX))) = uint16(yQ)
	yR = *(*int32)(unsafe.Add(a, uint32(J+20)))
	*(*uint16)(unsafe.Add(a, uint32(I+10))) = uint16(yR)
	yS = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*uint16)(unsafe.Add(a, uint32(I+s1))) = uint16(yS)
	yT = *(*int32)(unsafe.Add(a, uint32(J+28)))
	*(*uint16)(unsafe.Add(a, uint32(I+14))) = uint16(yT)
	s3 = sZ - eX
	if eX < s3 {
		sZ = s3
		I = I + s2
		J = J + 32
		goto df
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	th = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = th
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = th
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn21885(m, y3)
	a = m.M
	b = m.StepsLeft
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b3 = o
	b4 = U
	goto i
aX:
	Y = 1
	goto aY
aZ:
	cd = 16
	goto a0
M:
	kH = u + Y
	if uint32(kH) < uint32(int32(uint32(cc)>>(uint(jZ)%32))) {
		u = kH
		j1 = cd
		j2 = Y
		fe = j
		goto aW
	}
	goto bo
k:
	j = cd + fe
	goto M
o:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 <= fk {
		goto dg
	}
dh:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < bl {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bl
	j9 = 2
	*(*int32)(unsafe.Add(a, uint32(bj+bl<<(uint(j9)%32)))) = u
	ur = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bk+ur<<(uint(j9)%32)))) = Z
	ka = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ka + 1
	kG = ka
dk:
	*(*int32)(unsafe.Add(a, uint32(bi+kG<<2))) = Y
	goto k
a1:
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j3 = 2
	fg = uj + cf<<(uint(j3)%32)
	j4 = fg + cd<<(uint(j3)%32)
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cg = fg + 4
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fh == uk {
		goto dm
	}
	j5 = cg
dn:
	if j5 != j4 {
		goto k
	}
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(ul)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fh
	Z = fh
	goto o
dm:
	fi = cg + 4
	if uint32(fi) < uint32(j4) {
		cg = fi
		goto dl
	}
	j5 = fi
	goto dn
a:
	m.StepsLeft = b
	return 0
N:
	if fz < 0 {
		goto k
	}
	uG = 2
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(uG)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fz
	j = fe
	goto M
O:
	if u != 0 {
		goto do
	}
dp:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ck <= 0 {
		goto dq
	}
	kh = ck & 3
	if uint32(ck) < 4 {
		goto dr
	}
	aF = 0
	aG = j0
	bm = 69632
	ki = -1
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	cm = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	co = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	uw = base.B2i32(co < bm)
	if co < bm {
		goto dt
	}
	bn = bm
du:
	ux = base.B2i32(cn < bn)
	if cn < bn {
		goto dv
	}
	bo = bn
dw:
	uy = base.B2i32(cm < bo)
	if cm < bo {
		goto dx
	}
	bp = bo
dy:
	uz = base.B2i32(cl < bp)
	if cl < bp {
		goto dz
	}
	fm = bp
dA:
	if co < bm {
		goto dB
	}
	kj = ki
dC:
	if cn < bn {
		goto dD
	}
	kk = kj
dE:
	if cm < bo {
		goto dF
	}
	kl = kk
dG:
	if cl < bp {
		goto dH
	}
	cp = kl
dI:
	fn = aF + 4
	if fn != ck&2147483644 {
		aF = fn
		aG = aG + 16
		bm = fm
		ki = cp
		goto ds
	}
	if kh == 0 {
		br = cp
		goto P
	}
	fo = fn
	km = fm
	kn = cp
dJ:
	fp = fo
	fq = bi + fo<<2
	bq = km
	ko = kn
	kp = kh
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(fq)))
	uA = base.B2i32(cq < bq)
	if cq < bq {
		goto dL
	}
	kq = bq
dM:
	if cq < bq {
		goto dN
	}
	fr = ko
dO:
	kr = 1
	ks = kp - kr
	if ks != 0 {
		fp = fp + kr
		fq = fq + 4
		bq = kq
		ko = fr
		kp = ks
		goto dK
	}
	br = fr
P:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = br
	kt = br << 2
	*(*int32)(unsafe.Add(a, uint32(bk+kt))) = Z
	*(*int32)(unsafe.Add(a, uint32(kt+bj))) = u
	kG = br
	goto dk
Q:
	kc = kb << 2
	kd = bi + kc
	us = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = us + Y
	ke = *(*int32)(unsafe.Add(a, uint32(kc+bj)))
	if ke != -2 {
		fz = ke
		goto N
	}
	goto O
dg:
	up = *(*int32)(unsafe.Add(a, uint32(bk+fk<<2)))
	if up == Z {
		kb = fk
		goto Q
	}
	goto dh
dP:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ch
	kb = ch
	goto Q
di:
	fl = bk
	ch = 0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uq = *(*int32)(unsafe.Add(a, uint32(fl)))
	if uq == Z {
		goto dP
	}
	j8 = ch + 1
	if bl != j8 {
		fl = fl + 4
		ch = j8
		goto dQ
	}
	if bl == 32 {
		goto O
	}
	goto dj
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cx
	fy = cx << 2
	*(*int32)(unsafe.Add(a, uint32(bk+fy))) = Z
	*(*int32)(unsafe.Add(a, uint32(fy+bj))) = an
	*(*int32)(unsafe.Add(a, uint32(fy+bi))) = ci + Y
	fz = an
	goto N
dR:
	ku = cj & 3
	if uint32(cj) < 4 {
		goto dS
	}
	bs = 69632
	aH = 0
	aI = j0
	kv = -1
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aI)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	ct = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	cu = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	uB = base.B2i32(cu < bs)
	if cu < bs {
		goto dU
	}
	bt = bs
dV:
	uC = base.B2i32(ct < bt)
	if ct < bt {
		goto dW
	}
	bu = bt
dX:
	uD = base.B2i32(cs < bu)
	if cs < bu {
		goto dY
	}
	bv = bu
dZ:
	uE = base.B2i32(cr < bv)
	if cr < bv {
		goto d0
	}
	fs = bv
d1:
	if cu < bs {
		goto d2
	}
	kw = kv
d3:
	if ct < bt {
		goto d4
	}
	kx = kw
d5:
	if cs < bu {
		goto d6
	}
	ky = kx
d7:
	if cr < bv {
		goto d8
	}
	cv = ky
d9:
	ft = aH + 4
	if ft != cj&2147483644 {
		bs = fs
		aH = ft
		aI = aI + 16
		kv = cv
		goto dT
	}
	if ku == 0 {
		cx = cv
		goto t
	}
	kz = fs
	fu = ft
	kA = cv
ea:
	bw = kz
	fv = fu
	fw = bi + fu<<2
	kB = kA
	kC = ku
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fw)))
	uF = base.B2i32(cw < bw)
	if cw < bw {
		goto ec
	}
	kD = bw
ed:
	if cw < bw {
		goto ee
	}
	fx = kB
ef:
	kE = 1
	kF = kC - kE
	if kF != 0 {
		bw = kD
		fv = fv + kE
		fw = fw + 4
		kB = fx
		kC = kF
		goto eb
	}
	cx = fx
	goto t
do:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = 0
	kf = 4
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == x {
		goto eh
	}
	ci = kf
ei:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(an+N))))
	if uu != 0 {
		goto R
	}
	uv = *(*int32)(unsafe.Add(a, uint32(ut+an<<2)))
	if uv != Z {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < cj {
		goto dR
	}
	cx = -1
	goto t
eh:
	ci = 1
	goto ei
R:
	kg = an + ci
	if kg != u {
		an = kg
		kf = ci
		goto eg
	}
	goto dp
dq:
	br = -1
	goto P
dr:
	fo = 0
	km = 69632
	kn = -1
	goto dJ
dt:
	bn = co
	goto du
dv:
	bo = cn
	goto dw
dx:
	bp = cm
	goto dy
dz:
	fm = cl
	goto dA
dB:
	kj = aF
	goto dC
dD:
	kk = aF + 1
	goto dE
dF:
	kl = aF + 2
	goto dG
dH:
	cp = aF + 3
	goto dI
dL:
	kq = cq
	goto dM
dN:
	fr = fp
	goto dO
dS:
	kz = 69632
	fu = 0
	kA = -1
	goto ea
dU:
	bt = cu
	goto dV
dW:
	bu = ct
	goto dX
dY:
	bv = cs
	goto dZ
d0:
	fs = cr
	goto d1
d2:
	kw = aH
	goto d3
d4:
	kx = aH + 1
	goto d5
d6:
	ky = aH + 2
	goto d7
d8:
	cv = aH + 3
	goto d9
ec:
	kD = cw
	goto ed
ee:
	fx = fv
	goto ef
bp:
	if bx <= 0 {
		goto ej
	}
	kI = bx & 3
	cy = 0
	kJ = -1
	if 4 <= uint32(bx) {
		goto ek
	}
	fC = cy
	kO = kJ
	kP = cy
el:
	fD = fC
	kQ = kO
	bC = kP
	fE = fC<<2 + e + 288
	kR = kI
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(fE)))
	uM = base.B2i32(bC < cE)
	if bC < cE {
		goto en
	}
	kS = bC
eo:
	if bC < cE {
		goto ep
	}
	fF = kQ
eq:
	kT = 1
	kU = kR - kT
	if kU != 0 {
		fD = fD + kT
		kQ = fF
		bC = kS
		fE = fE + 4
		kR = kU
		goto em
	}
	fG = fF
S:
	uN = *(*int32)(unsafe.Add(a, uint32(bj+fG<<2)))
	cF = uN
	goto bq
ej:
	fG = -1
	goto S
ek:
	aJ = cy
	kK = kJ
	by = cy
	aK = e + 300
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	cA = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	cB = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	cC = *(*int32)(unsafe.Add(a, uint32(aK-12)))
	uI = base.B2i32(by < cC)
	if by < cC {
		goto es
	}
	bz = by
et:
	uJ = base.B2i32(bz < cB)
	if bz < cB {
		goto eu
	}
	bA = bz
ev:
	uK = base.B2i32(bA < cA)
	if bA < cA {
		goto ew
	}
	bB = bA
ex:
	uL = base.B2i32(bB < cz)
	if bB < cz {
		goto ey
	}
	fA = bB
ez:
	if by < cC {
		goto eA
	}
	kL = kK
eB:
	if bz < cB {
		goto eC
	}
	kM = kL
eD:
	if bA < cA {
		goto eE
	}
	kN = kM
eF:
	if bB < cz {
		goto eG
	}
	cD = kN
eH:
	fB = aJ + 4
	if fB != bx&2147483644 {
		aJ = fB
		kK = cD
		by = fA
		aK = aK + 16
		goto er
	}
	if kI == 0 {
		fG = cD
		goto S
	}
	fC = fB
	kO = cD
	kP = fA
	goto el
es:
	bz = cC
	goto et
eu:
	bA = cB
	goto ev
ew:
	bB = cA
	goto ex
ey:
	fA = cz
	goto ez
eA:
	kL = aJ
	goto eB
eC:
	kM = aJ + 1
	goto eD
eE:
	kN = aJ + 2
	goto eF
eG:
	cD = aJ + 3
	goto eH
en:
	kS = cE
	goto eo
ep:
	fF = fD
	goto eq
br:
	cG = 4095
	aa = 6007
	cH = 12
	goto C
bs:
	cG = 32767
	aa = 50021
	cH = 15
	goto C
bt:
	kW = 200003
	goto bu
bv:
	kX = 131071
	goto bw
bx:
	kY = 17
	goto by
D:
	*(*int32)(unsafe.Add(a, uint32(iG))) = 7
	rr = 0
	c = rl
	ay = rm
	B = rn
	al = iG
	U = ro
	t = rr
	az = rr
	aA = rp
	V = rq
	goto d
bz:
	base.MemoryFill(m, bD, int32(0), fH)
	goto bA
bD:
	lf = cJ
	goto bG
bF:
	fO = i + fN&k9<<2 - 4
	fP = k1
	la = cI + 1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = *(*int32)(unsafe.Add(a, uint32(fO)))
	uW = *(*int32)(unsafe.Add(a, uint32(fP)))
	if uV != uW {
		goto E
	}
	lb = 4
	lc = 1
	ld = la - lc
	if lc < ld {
		fO = fO + lb
		fP = fP + lb
		la = ld
		goto eI
	}
	cL = cK
	goto F
bH:
	*(*int32)(unsafe.Add(a, uint32(fI+(cL^-1)<<2))) = int32(int64(fK) | int64(k5))
	goto bI
bJ:
	f = l0
	C = l1
	D = l2
	q = l3
	g1 = k0
	d = e
	E = bD
	nI = aa
	ae = fb
	v = X
	g2 = s
	F = be
	goto b7
bK:
	lh = 4095
	goto bL
bM:
	li = 131071
	goto bN
bO:
	fR = lh
	goto bP
bQ:
	lj = 12
	goto bR
bS:
	lk = 17
	goto bT
bU:
	fS = lj
	goto bV
bW:
	ll = 6007
	goto bX
bY:
	lm = 200003
	goto bZ
b0:
	ao = ll
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fS
	if cN < ao {
		goto eJ
	}
	fV = cM
	lv = cN
eK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if fT != 0 {
		goto eL
	}
eM:
	fW = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fW
	lw = h - fW
	if -1 < lw {
		goto eN
	}
eO:
	cS = fS
	ab = fR
	aL = ao
	P = fV
	cT = h
	n = fW
	f6 = lv
	f7 = 1
	goto b4
eJ:
	m.StepsLeft = b - 1
	Fn21885(m, cM)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn21883(m, fT)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU == 0 {
		rl = l0
		rm = l1
		rn = l2
		iG = l3
		ro = e
		rp = X
		rq = be
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	fV = fU
	lv = ao
	goto eK
eL:
	base.MemoryFill(m, fV, int32(0), fT)
	goto eM
eN:
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = 0
	fY = i + 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lx = i + bF<<2
	u3 = *(*int32)(unsafe.Add(a, uint32(lx)))
	fZ = bF + 1
	f0 = fY
	ly = u3
	lz = fZ
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = u4 + ly*37
	lA = lz + 1
	if lA < cO+bF {
		f0 = f0 + 4
		ly = f1
		lz = lA
		goto eQ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lB = f1 << (uint(u5) % 32)
	lC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lD = 1
	u6 = base.I32_rem_u_s(f1, lC-lD)
	cP = u6 + lD
	lE = *(*int32)(unsafe.Add(a, uint32(fX+cP<<2)))
	if lE == 0 {
		goto eR
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f2 = lE
	cQ = cP
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f2&(lF^-1) != lB {
		goto T
	}
	if 0 < cO {
		goto eT
	}
	if cO == 0 {
		cR = cQ
		goto U
	}
T:
	f5 = base.I32_rem_s(cP+cQ, lC)
	lK = *(*int32)(unsafe.Add(a, uint32(fX+f5<<2)))
	if lK != 0 {
		f2 = lK
		cQ = f5
		goto eS
	}
	lL = f5
eU:
	cR = lL ^ -1
U:
	if cR < 0 {
		goto eV
	}
eW:
	if bF < lw {
		bF = fZ
		fY = fY + 4
		goto eP
	}
	goto eO
eR:
	lL = cP
	goto eU
eT:
	f3 = i + f2&lF<<2 - 4
	f4 = lx
	lG = cO + 1
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	u8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if u7 != u8 {
		goto T
	}
	lH = 4
	lI = 1
	lJ = lG - lI
	if lI < lJ {
		f3 = f3 + lH
		f4 = f4 + lH
		lG = lJ
		goto eX
	}
	cR = cQ
	goto U
eV:
	*(*int32)(unsafe.Add(a, uint32(fX+(cR^-1)<<2))) = int32(int64(fZ) | int64(lB))
	goto eW
V:
	if gE < 0 {
		goto eY
	}
	vC = *(*int32)(unsafe.Add(a, uint32(P+gE<<2)))
	aO = vC&ab - 1
eZ:
	m6 = 0
	if base.B2i32(O != cF)|base.B2i32(aO < m6)|(base.B2i32(uint32(O) < uint32(x))|base.B2i32(cT <= aO)) != 0 {
		gK = base.B2i32(m6 <= aO)
		gL = aO
		goto u
	}
	m7 = h - n
	aP = aO
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = lM
	gG = 4
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if aP != m8 {
		goto e2
	}
e3:
	if m8 != aP {
		nb = aP
		goto W
	}
	if uint32(m7) <= uint32(aP) {
		goto X
	}
	aQ = aP
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ + 1
	vD = *(*int32)(unsafe.Add(a, uint32(i+aR<<2)))
	if l != vD {
		goto e5
	}
	gH = i + lo + aQ<<2
	gI = 0
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vE = *(*int32)(unsafe.Add(a, uint32(gH)))
	if l == vE {
		goto e7
	}
	gJ = aQ - gI + 2
e8:
	if gJ < m7 {
		aQ = gJ
		goto e4
	}
X:
	gM = h - n + 1
	if uint32(h) <= uint32(gM) {
		ap = h
		goto Y
	}
	gN = h
	gO = i - ln + h<<2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(gO)))
	if vF != l {
		ap = gN
		goto Y
	}
	nc = gN - 1
	if gM < nc {
		gN = nc
		gO = gO - 4
		goto e9
	}
	ap = gM
Y:
	*(*int32)(unsafe.Add(a, uint32(f8))) = ap
	nd = h - ap
	if n <= nd {
		dd = h
		goto Z
	}
	ne = (ap - h) & 3
	if ne != 0 {
		goto fa
	}
	nk = nd
	dc = h
fb:
	if uint32(ap+n+(h^-1)) < 3 {
		dd = dc
		goto Z
	}
	aS = i + dc<<2
	nl = n - nk
	nm = dc
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = l
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = l
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = l
	gR = 4
	*(*int32)(unsafe.Add(a, uint32(aS+gR))) = l
	nn = nm + gR
	no = nl - gR
	if no != 0 {
		aS = aS + 16
		nl = no
		nm = nn
		goto fc
	}
	dd = nn
Z:
	np = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nq = h - np
	if nq < 0 {
		goto fd
	}
	de = nq
fe:
	nr = dd - np
	if de < nr {
		goto ff
	}
fg:
	aT = dd
	goto l
aa:
	gE = m5 ^ -1
	goto V
ab:
	if gn < 0 {
		goto ac
	}
	vo = *(*int32)(unsafe.Add(a, uint32(P+gn<<2)))
	mw = vo & ab
	if mw <= 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mw - 1
	aT = h
	goto l
ad:
	gn = mv ^ -1
	goto ab
b6:
	l4 = 2
	if uint32(n) <= uint32(l4) {
		goto fh
	}
	l5 = n
fi:
	l6 = l5 - 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vc = *(*int32)(unsafe.Add(a, uint32(l0)))
	l7 = 2
	ge = vc + O<<(uint(l7)%32)
	vd = *(*int32)(unsafe.Add(a, uint32(ge)))
	cX = vd << (uint(l7) % 32)
	cY = cW + cX
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if n == 0 {
		goto fj
	}
	l9 = l8
	ma = 1
	gf = 0
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = gf + cY
	mb = 4
	ve = *(*int32)(unsafe.Add(a, uint32(cZ+mb)))
	c0 = 37
	vf = *(*int32)(unsafe.Add(a, uint32(cZ+8)))
	vg = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	mc = 16
	vh = *(*int32)(unsafe.Add(a, uint32(cZ+mc)))
	md = (((ve+l9*c0)*c0+vf)*c0+vg)*c0 + vh
	me = ma + mb
	mf = gf + mc
	if l6<<2&-16 != mf {
		l9 = md
		ma = me
		gf = mf
		goto fk
	}
	mg = md
	mh = me
fl:
	mi = mg
	gg = cW + (mh<<2 + cX)
	mj = l6 & 3
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = vi + mi*37
	mk = mj - 1
	if mk != 0 {
		mi = gh
		gg = gg + 4
		mj = mk
		goto fm
	}
	ml = 1
	vj = base.I32_rem_u_s(gh, aL-ml)
	c1 = vj + ml
	mm = *(*int32)(unsafe.Add(a, uint32(P+c1<<2)))
	if mm == 0 {
		goto fn
	}
	gi = c1
	gj = mm
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj&(ab^-1) != gh<<(uint(cS)%32) {
		goto ae
	}
	gk = i + gj&ab<<2 - 4
	gl = cY
	mn = n + 1
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = *(*int32)(unsafe.Add(a, uint32(gk)))
	vl = *(*int32)(unsafe.Add(a, uint32(gl)))
	if vk != vl {
		goto ae
	}
	mo = 4
	mp = 1
	mq = mn - mp
	if mp < mq {
		gk = gk + mo
		gl = gl + mo
		mn = mq
		goto fp
	}
	gn = gi
	goto ab
b5:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = lM + O<<2
	l = *(*int32)(unsafe.Add(a, uint32(f8)))
	lN = l
	lO = n - 8
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 37
	lP = (((((((lN*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac + l
	lQ = lO - 8
	if lQ != 0 {
		lN = lP
		lO = lQ
		goto fq
	}
	lR = lP
	lS = 7
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = lR*37 + l
	lT = lS - 1
	if lT != 0 {
		lR = f9
		lS = lT
		goto fr
	}
	lU = 1
	va = base.I32_rem_u_s(f9, aL-lU)
	cU = va + lU
	lV = *(*int32)(unsafe.Add(a, uint32(P+cU<<2)))
	if lV == 0 {
		goto fs
	}
	ga = cU
	gb = lV
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f9<<(uint(cS)%32) == (ab^-1)&gb {
		goto fu
	}
fv:
	gd = base.I32_rem_u_s(ga+cU, aL)
	lZ = *(*int32)(unsafe.Add(a, uint32(P+gd<<2)))
	if lZ != 0 {
		ga = gd
		gb = lZ
		goto ft
	}
	m5 = gd
	goto aa
fs:
	m5 = cU
	goto aa
fu:
	lW = i + gb&ab<<2 - 4
	lX = lW + n<<2
	cV = lW
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if l == vb {
		goto fx
	}
	lY = cV
fy:
	if lY == lX {
		gE = ga
		goto V
	}
	goto fv
fx:
	gc = cV + 4
	if uint32(gc) < uint32(lX) {
		cV = gc
		goto fw
	}
	lY = gc
	goto fy
fh:
	l5 = l4
	goto fi
fj:
	mg = l8
	mh = 1
	goto fl
fn:
	mv = c1
	goto ad
fz:
	mv = gm
	goto ad
ae:
	gm = base.I32_rem_u_s(gi+c1, aL)
	mr = *(*int32)(unsafe.Add(a, uint32(P+gm<<2)))
	if mr != 0 {
		gi = gm
		gj = mr
		goto fo
	}
	goto fz
ac:
	c2 = n
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = c2 - 1
	gq = i + (h-gp)<<2
	gr = cY
	mx = c2
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = *(*int32)(unsafe.Add(a, uint32(gq)))
	vq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if vp == vq {
		goto fC
	}
	if base.B2i32(c2 < 3) == 0 {
		c2 = gp
		goto fA
	}
	ad = 0
fD:
	*(*int32)(unsafe.Add(a, uint32(ge))) = h - ad
	if n <= ad {
		c6 = h
		goto af
	}
	c3 = (0 - ad) & 3
	if c3 != 0 {
		goto fE
	}
	c4 = h
	gu = ad
fF:
	if 4294967292 < uint32(ad-n) {
		c6 = c4
		goto af
	}
	mF = 2
	aM = i + c4<<(uint(mF)%32)
	mG = c4
	aN = cW + (cX + gu<<(uint(mF)%32))
	mH = n - gu
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vs = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = vs
	c5 = 4
	vt = *(*int32)(unsafe.Add(a, uint32(aN+c5)))
	*(*int32)(unsafe.Add(a, uint32(aM+c5))) = vt
	mI = 8
	vu = *(*int32)(unsafe.Add(a, uint32(aN+mI)))
	*(*int32)(unsafe.Add(a, uint32(aM+mI))) = vu
	mJ = 12
	vv = *(*int32)(unsafe.Add(a, uint32(aN+mJ)))
	*(*int32)(unsafe.Add(a, uint32(aM+mJ))) = vv
	mK = 16
	mL = mG + c5
	mM = mH - c5
	if mM != 0 {
		aM = aM + mK
		mG = mL
		aN = aN + mK
		mH = mM
		goto fG
	}
	c6 = mL
af:
	mN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mO = h - mN
	if mO < 0 {
		goto fH
	}
	c7 = mO
fI:
	mP = c6 - mN
	if c7 < mP {
		goto fJ
	}
fK:
	aT = c6
	goto l
fC:
	my = 4
	mz = 1
	mA = mx - mz
	if mz < mA {
		gq = gq + my
		gr = gr + my
		mx = mA
		goto fB
	}
	ad = gp
	goto fD
fE:
	mB = 2
	gs = i + h<<(uint(mB)%32)
	gt = cW + (ad<<(uint(mB)%32) + cX)
	mC = c3
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = vr
	mD = 4
	mE = mC - 1
	if mE != 0 {
		gs = gs + mD
		gt = gt + mD
		mC = mE
		goto fL
	}
	c4 = h + c3
	gu = c3 + ad
	goto fF
fH:
	c7 = -1
	goto fI
fJ:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = c7 + 1
	gw = c7<<2 + i + 8
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mQ = i + bG<<2
	vw = *(*int32)(unsafe.Add(a, uint32(mQ)))
	gx = bG + 1
	gy = gw
	mR = vw
	mS = gx
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = vx + mR*37
	mT = mS + 1
	if mT < c8+bG {
		gy = gy + 4
		mR = gz
		mS = mT
		goto fN
	}
	vy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mU = gz << (uint(vy) % 32)
	mV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mW = 1
	vz = base.I32_rem_u_s(gz, mV-mW)
	c9 = vz + mW
	mX = *(*int32)(unsafe.Add(a, uint32(gv+c9<<2)))
	if mX == 0 {
		goto fO
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gA = mX
	da = c9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA&(mY^-1) != mU {
		goto ag
	}
	if 0 < c8 {
		goto fQ
	}
	if c8 == 0 {
		db = da
		goto ah
	}
ag:
	gD = base.I32_rem_s(c9+da, mV)
	m3 = *(*int32)(unsafe.Add(a, uint32(gv+gD<<2)))
	if m3 != 0 {
		gA = m3
		da = gD
		goto fP
	}
	m4 = gD
fR:
	db = m4 ^ -1
ah:
	if db < 0 {
		goto fS
	}
fT:
	if bG < mP {
		bG = gx
		gw = gw + 4
		goto fM
	}
	goto fK
fO:
	m4 = c9
	goto fR
fQ:
	gB = i + gA&mY<<2 - 4
	gC = mQ
	mZ = c8 + 1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(gB)))
	vB = *(*int32)(unsafe.Add(a, uint32(gC)))
	if vA != vB {
		goto ag
	}
	m0 = 4
	m1 = 1
	m2 = mZ - m1
	if m1 < m2 {
		gB = gB + m0
		gC = gC + m0
		mZ = m2
		goto fU
	}
	db = da
	goto ah
fS:
	*(*int32)(unsafe.Add(a, uint32(gv+(db^-1)<<2))) = int32(int64(gx) | int64(mU))
	goto fT
eY:
	aO = -1
	goto eZ
W:
	*(*int32)(unsafe.Add(a, uint32(f8))) = nb
	aT = h
	goto l
u:
	if gK == 0 {
		goto X
	}
	nb = gL
	goto W
fV:
	gK = na
	gL = aR
	goto u
e2:
	if uint32(gG) < uint32(x) {
		gF = gF + 16
		gG = gG + 4
		goto e1
	}
	goto e3
fW:
	na = base.B2i32(-2 < aQ)
	if aQ < -1 {
		gK = na
		gL = aR
		goto u
	}
	if aR < cT {
		aP = aR
		goto e0
	}
	goto fV
e5:
	gJ = aR
	goto e8
e7:
	m9 = gI - 1
	if m9 != 1-n {
		gH = gH + 4
		gI = m9
		goto e6
	}
	goto fW
fa:
	gP = i + h<<2
	nf = 0 - h
	ng = ne
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = l
	nh = 1
	gQ = nf - nh
	ni = ng - nh
	if ni != 0 {
		gP = gP + 4
		nf = gQ
		ng = ni
		goto fX
	}
	nj = 0
	nk = nj - (ap + gQ)
	dc = nj - gQ
	goto fb
fd:
	de = -1
	goto fe
ff:
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = de + 1
	gT = de<<2 + i + 8
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ns = i + bH<<2
	vG = *(*int32)(unsafe.Add(a, uint32(ns)))
	gU = bH + 1
	gV = gT
	nt = vG
	nu = gU
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = vH + nt*37
	nv = nu + 1
	if nv < df+bH {
		gV = gV + 4
		nt = gW
		nu = nv
		goto fZ
	}
	vI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nw = gW << (uint(vI) % 32)
	nx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ny = 1
	vJ = base.I32_rem_u_s(gW, nx-ny)
	dg = vJ + ny
	nz = *(*int32)(unsafe.Add(a, uint32(gS+dg<<2)))
	if nz == 0 {
		goto f0
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gX = nz
	dh = dg
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gX&(nA^-1) != nw {
		goto ai
	}
	if 0 < df {
		goto f2
	}
	if df == 0 {
		di = dh
		goto aj
	}
ai:
	g0 = base.I32_rem_s(dg+dh, nx)
	nF = *(*int32)(unsafe.Add(a, uint32(gS+g0<<2)))
	if nF != 0 {
		gX = nF
		dh = g0
		goto f1
	}
	nG = g0
f3:
	di = nG ^ -1
aj:
	if di < 0 {
		goto f4
	}
f5:
	if bH < nr {
		bH = gU
		gT = gT + 4
		goto fY
	}
	goto fg
f0:
	nG = dg
	goto f3
f2:
	gY = i + gX&nA<<2 - 4
	gZ = ns
	nB = df + 1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = *(*int32)(unsafe.Add(a, uint32(gY)))
	vL = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if vK != vL {
		goto ai
	}
	nC = 4
	nD = 1
	nE = nB - nD
	if nD < nE {
		gY = gY + nC
		gZ = gZ + nC
		nB = nE
		goto f6
	}
	di = dh
	goto aj
f4:
	*(*int32)(unsafe.Add(a, uint32(gS+(di^-1)<<2))) = int32(int64(gU) | int64(nw))
	goto f5
b8:
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = g3
	az = E
	aA = v
	V = F
	goto d
b9:
	nL = 1048575
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32767
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = bI
	az = E
	aA = v
	V = F
	goto d
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto ce
cf:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = g6
	g8 = d + 5314
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nU = 1
	nV = nS + dk<<(uint(nU)%32)
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(nV))))
	dm = dk + nU
	g9 = g8
	nW = vV
	nX = dm
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	ha = vW + nW*37
	nY = nX + 1
	if nY < dk+dl {
		g9 = g9 + 2
		nW = ha
		nX = nY
		goto f8
	}
	vX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nZ = ha << (uint(vX) % 32)
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n1 = 1
	vY = base.I32_rem_u_s(ha, n0-n1)
	dn = vY + n1
	n2 = *(*int32)(unsafe.Add(a, uint32(g7+dn<<2)))
	if n2 == 0 {
		goto f9
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hb = n2
	do = dn
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hb&(n3^-1) != nZ {
		goto ak
	}
	if 0 < dl {
		goto gb
	}
	if dl == 0 {
		dp = do
		goto al
	}
ak:
	he = base.I32_rem_s(do+dn, n0)
	n8 = *(*int32)(unsafe.Add(a, uint32(g7+he<<2)))
	if n8 != 0 {
		hb = n8
		do = he
		goto ga
	}
	n9 = he
gc:
	dp = n9 ^ -1
al:
	if dp < 0 {
		goto gd
	}
ge:
	if dm != nT+1 {
		dk = dm
		g8 = g8 + 2
		goto f7
	}
	goto cg
f9:
	n9 = dn
	goto gc
gb:
	hc = nS + hb&n3<<1 - 2
	hd = nV
	n4 = dl + 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	if vZ != v0 {
		goto ak
	}
	n5 = 2
	n6 = 1
	n7 = n4 - n6
	if n6 < n7 {
		hc = hc + n5
		hd = hd + n5
		n4 = n7
		goto gf
	}
	dp = do
	goto al
gd:
	*(*int32)(unsafe.Add(a, uint32(g7+(dp^-1)<<2))) = int32(int64(dm) | int64(nZ))
	goto ge
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(f)))
	v3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = v3
	aq = bM
	bN = oa + int32(uint32(v)>>2)&16384
	aW = hf
	bO = s
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ob = 0
	oc = 1
	hg = ob
	od = ob
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = hg + bN
	oe = *(*int32)(unsafe.Add(a, uint32(dr+12)))
	of = *(*int32)(unsafe.Add(a, uint32(dr+8)))
	og = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	oh = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = oe | (of | (og | (oh | od)))
	oi = base.B2i32(oe == dq) & base.B2i32(of == dq) & base.B2i32(og == dq) & base.B2i32(oh == dq) & oc
	oj = hg + 16
	if oj != 128 {
		oc = oi
		hg = oj
		od = ds
		goto gh
	}
	if oi != 0 {
		goto gi
	}
	if uint32(ds) <= 65535 {
		goto gj
	}
	wk = 3
	*(*uint8)(unsafe.Add(a, uint32(aq+N))) = uint8(wk)
	bP = aV
	aY = aW + 36
	aZ = 1
m:
	ow = aq + 32
	if ow < bL {
		aV = bP
		aq = ow
		bN = bN + 128
		aW = aY
		bO = aZ
		goto gg
	}
	ox = aY
	bQ = aZ
	goto ci
gi:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+N))) = uint8(ok)
	if ok <= aV {
		bP = aV
		aY = aW
		aZ = bO
		goto m
	}
	v4 = base.B2i32(65535 < uint32(ds))
	if 65535 < uint32(ds) {
		goto gk
	}
	ol = 32
gl:
	bP = 0
	aY = ol + aW
	aZ = v4 | bO
	goto m
gk:
	ol = 36
	goto gl
gj:
	om = oa + aq<<2
	v5 = *(*int32)(unsafe.Add(a, uint32(om)))
	dt = -112
	on = v5
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt + bN
	v6 = *(*int32)(unsafe.Add(a, uint32(du+116)))
	hh = 37
	v7 = *(*int32)(unsafe.Add(a, uint32(du+120)))
	v8 = *(*int32)(unsafe.Add(a, uint32(du+124)))
	hi = ((v6+on*hh)*hh+v7)*hh + v8
	if dt != 0 {
		goto gn
	}
	wa = base.I32_rem_u_s(hi, int32(6006))
	hj = wa + 1
	oo = *(*int32)(unsafe.Add(a, uint32(E+hj<<2)))
	if oo != 0 {
		goto gp
	}
gq:
	ov = aq + N
gr:
	wj = 2
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(wj)
	bP = aV
	aY = aW + 32
	aZ = bO
	goto m
gn:
	v9 = *(*int32)(unsafe.Add(a, uint32(du+128)))
	dt = dt + 16
	on = v9 + hi*37
	goto gm
gp:
	hk = oo
	op = hj
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hk&-4096 != hi<<12 {
		goto f
	}
	hl = hk & 4095
	aX = hl<<1 + d + 5310
	hm = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = hm + bN
	wb = *(*int32)(unsafe.Add(a, uint32(dv)))
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if wb != wc {
		goto f
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	we = int32(*(*uint16)(unsafe.Add(a, uint32(aX+2))))
	if wd != we {
		goto f
	}
	wf = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(aX+4))))
	if wf != wg {
		goto f
	}
	wh = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(aX+6))))
	if wh != wi {
		goto f
	}
	oq = hm + 16
	if oq != 128 {
		aX = aX + 8
		hm = oq
		goto gt
	}
	or = aq + N
	if hl == 0 {
		ov = or
		goto gr
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(os)
	*(*int32)(unsafe.Add(a, uint32(om))) = hl - os
	bP = aV
	aY = aW
	aZ = bO
	goto m
f:
	ot = base.I32_rem_u_s(op+hj, int32(6007))
	ou = *(*int32)(unsafe.Add(a, uint32(E+ot<<2)))
	if ou != 0 {
		hk = ou
		op = ot
		goto gs
	}
	goto gq
cj:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = 0
	az = E
	aA = v
	V = F
	goto d
ck:
	base.MemoryCopy(m, hn, d+5312, oA)
	goto cl
cm:
	y = 6007
	af = 4095
	bR = 12
	goto H
cn:
	y = 50021
	af = 32767
	bR = 15
	goto H
co:
	oB = 200003
	goto cp
cq:
	oC = 131071
	goto cr
cs:
	oD = 17
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = rk
	az = rk
	aA = v
	V = F
	goto d
cu:
	hp = y << 2
	Q = E
	goto cw
cx:
	base.MemoryFill(m, Q, int32(0), hp)
	goto cy
gu:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	rj = 0
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = rj
	eO = Q
	eP = rj
	eQ = ae
	eR = v
	eS = F
	goto r
cz:
	if G <= 4129 {
		goto gv
	}
	if uint32(G) <= 32801 {
		goto gw
	}
	if uint32(G) <= 131105 {
		goto gx
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 9007194959773717
	ar = 1500007
	dw = 2097151
	dx = 21
v:
	m.StepsLeft = b - 1
	Fn21885(m, 0)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	hr = ar << 2
	m.StepsLeft = b - 1
	dy = Fn21883(m, hr)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = dy
	if dy == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = ar
	if hr != 0 {
		goto gy
	}
gz:
	oF = 36
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = oF
	as = dy
	hs = oF
	ht = ar
	oG = dx
	dz = dw
	goto cA
gv:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 17587891077132
	ar = 6007
	dw = 4095
	dx = 12
	goto v
gw:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 140733193388047
	ar = 50021
	dw = 32767
	dx = 15
	goto v
gx:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 562945658454033
	ar = 200003
	dw = 131071
	dx = 17
	goto v
gy:
	base.MemoryFill(m, dy, int32(0), hr)
	goto gz
cB:
	rs = hu
	ep = r
	eq = g2
	goto cT
am:
	if ia < 0 {
		goto an
	}
	xb = *(*int32)(unsafe.Add(a, uint32(Q+ia<<2)))
	qi = xb & af
	if qi == 0 {
		goto an
	}
	aj = qi - 1
	ax = g
	goto e
ao:
	ia = qh ^ -1
	goto am
cI:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = dA + at<<2
	wu = *(*int32)(unsafe.Add(a, uint32(dB)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dC = 0
	oO = wu
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = dC + (dA + a0)
	wv = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	hy = 37
	ww = *(*int32)(unsafe.Add(a, uint32(dD+8)))
	wx = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	hz = ((wv+oO*hy)*hy+ww)*hy + wx
	if dC != 112 {
		goto gB
	}
	wz = base.I32_rem_u_s(hz, y-hv)
	dE = wz + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(Q+dE<<2)))
	if oQ == 0 {
		goto gC
	}
	hA = oQ
	hB = dE
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hA&(af^oH) != hz<<(uint(bR)%32) {
		goto g
	}
	a1 = dB
	hC = -2
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = *(*int32)(unsafe.Add(a, uint32(a1)))
	dF = ag + hA&af<<1 + hC
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if wA != wB {
		goto g
	}
	wC = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(dF+2))))
	if wC != wD {
		goto g
	}
	wE = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(dF+4))))
	if wE != wF {
		goto g
	}
	wG = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(dF+6))))
	if wG != wH {
		goto g
	}
	oR = hC + 8
	if oR != 62 {
		a1 = a1 + 16
		hC = oR
		goto gE
	}
	ia = hB
	goto am
cH:
	ws = *(*int32)(unsafe.Add(a, uint32(f)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws+at<<2)))
	aj = wt
	ax = g
	goto e
cD:
	oJ = 2
	goto cE
cF:
	oN = oJ
	goto cG
gB:
	oP = 16
	wy = *(*int32)(unsafe.Add(a, uint32(dD+oP)))
	dC = dC + oP
	oO = wy + hz*37
	goto gA
gC:
	qh = dE
	goto ao
gF:
	qh = hD
	goto ao
g:
	hD = base.I32_rem_u_s(dE+hB, y)
	oS = *(*int32)(unsafe.Add(a, uint32(Q+hD<<2)))
	if oS != 0 {
		hA = oS
		hB = hD
		goto gD
	}
	goto gF
ap:
	dK = ph ^ -1
	goto J
cL:
	ph = dI
	goto ap
gG:
	ph = hM
	goto ap
I:
	hM = base.I32_rem_s(dJ+dI, ht)
	pg = *(*int32)(unsafe.Add(a, uint32(as+hM<<2)))
	if pg != 0 {
		hJ = pg
		dJ = hM
		goto cM
	}
	goto gG
K:
	if r == g {
		hS = r
		goto w
	}
	hN = -68
	hO = -70
	au = 35
	hP = 36
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = a2
	pj = hP
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hO))))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if wQ != wR {
		goto gJ
	}
	pq = 1
	pr = pj - pq
	if pq < pr {
		dL = dL + 2
		pj = pr
		goto gI
	}
	bS = g - au
	ai = au
gK:
	if ai <= 0 {
		hS = bS
		goto w
	}
	if 35 < uint32(ai) {
		goto gL
	}
	dN = (0 - ai) & 3
	if dN != 0 {
		goto gM
	}
	hQ = ai
	dP = g
gN:
	if 32 < uint32(ai) {
		a5 = dP
		dR = bS
		goto x
	}
	hR = 1
	a3 = ah + (g<<(uint(hR)%32) + hQ<<(uint(hR)%32))
	pu = 36 - hQ
	a4 = ah + dP<<(uint(hR)%32)
	pv = dP
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(wV)
	pw = 2
	wW = int32(*(*uint16)(unsafe.Add(a, uint32(a3+pw))))
	*(*uint16)(unsafe.Add(a, uint32(a4+pw))) = uint16(wW)
	dQ = 4
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(a3+dQ))))
	*(*uint16)(unsafe.Add(a, uint32(a4+dQ))) = uint16(wX)
	px = 6
	wY = int32(*(*uint16)(unsafe.Add(a, uint32(a3+px))))
	*(*uint16)(unsafe.Add(a, uint32(a4+px))) = uint16(wY)
	py = 8
	pz = pv + dQ
	pA = pu - dQ
	if pA != 0 {
		a3 = a3 + py
		pu = pA
		a4 = a4 + py
		pv = pz
		goto gO
	}
	a5 = pz
	dR = bS
x:
	pB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	pC = g - pB + 1
	if pC < r {
		goto gP
	}
	dS = pC
gQ:
	pD = a5 - pB
	if dS <= pD {
		goto gR
	}
gS:
	if bQ&1 != 0 {
		goto gT
	}
gU:
	qf = a5
	qg = dR
	goto cO
w:
	a5 = g + 36
	dR = hS
	goto x
gJ:
	if uint32(au) < 2 {
		goto gV
	}
	pk = au - 1
	dM = a2
	pl = au
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(dM+hN))))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if wS != wT {
		goto gX
	}
	po = 1
	pp = pl - po
	if po < pp {
		dM = dM + 2
		pl = pp
		goto gW
	}
	bS = g - pk
	ai = pk
	goto gK
gV:
	hS = g
	goto w
gX:
	pm = 4
	pn = 2
	hN = hN + pm
	hO = hO + pm
	au = au - pn
	hP = hP - pn
	goto gH
gL:
	a5 = g
	dR = bS
	goto x
gM:
	ps = dN
	dO = a2
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1+dO))))
	*(*uint16)(unsafe.Add(a, uint32(dO))) = uint16(wU)
	pt = ps - 1
	if pt != 0 {
		ps = pt
		dO = dO + 2
		goto gY
	}
	hQ = dN + ai
	dP = dN + g
	goto gN
gP:
	dS = r
	goto gQ
gR:
	pE = 1
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = dS
	hU = dS<<(uint(pE)%32) + ah + 2
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	pF = 1
	pG = ah + dT<<(uint(pF)%32)
	wZ = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	dV = dT + pF
	hV = hU
	pH = wZ
	pI = dV
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	hW = w0 + pH*37
	pJ = pI + 1
	if pJ < dT+dU {
		hV = hV + 2
		pH = hW
		pI = pJ
		goto g0
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pK = hW << (uint(w1) % 32)
	pL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pM = 1
	w2 = base.I32_rem_u_s(hW, pL-pM)
	dW = w2 + pM
	pN = *(*int32)(unsafe.Add(a, uint32(hT+dW<<2)))
	if pN == 0 {
		goto g1
	}
	pO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hX = pN
	dX = dW
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hX&(pO^-1) != pK {
		goto aq
	}
	if 0 < dU {
		goto g3
	}
	if dU == 0 {
		dY = dX
		goto ar
	}
aq:
	h0 = base.I32_rem_s(dX+dW, pL)
	pT = *(*int32)(unsafe.Add(a, uint32(hT+h0<<2)))
	if pT != 0 {
		hX = pT
		dX = h0
		goto g2
	}
	pU = h0
g4:
	dY = pU ^ -1
ar:
	if dY < 0 {
		goto g5
	}
g6:
	if dV != pD+pE {
		dT = dV
		hU = hU + 2
		goto gZ
	}
	goto gS
g1:
	pU = dW
	goto g4
g3:
	hY = ah + hX&pO<<1 - 2
	hZ = pG
	pP = dU + 1
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
	if w3 != w4 {
		goto aq
	}
	pQ = 2
	pR = 1
	pS = pP - pR
	if pR < pS {
		hY = hY + pQ
		hZ = hZ + pQ
		pP = pS
		goto g7
	}
	dY = dX
	goto ar
g5:
	*(*int32)(unsafe.Add(a, uint32(hT+(dY^-1)<<2))) = int32(int64(dV) | int64(pK))
	goto g6
gT:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	pV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	pW = g - pV + 1
	if pW < r {
		goto g8
	}
	dZ = pW
g9:
	pX = a5 - pV
	if dZ <= pX {
		goto ha
	}
hb:
	goto gU
g8:
	dZ = r
	goto g9
ha:
	pY = 1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	d0 = dZ
	h3 = dZ<<(uint(pY)%32) + h1 + 2
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	pZ = 1
	p0 = h1 + d0<<(uint(pZ)%32)
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(p0))))
	d2 = d0 + pZ
	h4 = h3
	p1 = w5
	p2 = d2
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(h4))))
	h5 = w6 + p1*37
	p3 = p2 + 1
	if p3 < d0+d1 {
		h4 = h4 + 2
		p1 = h5
		p2 = p3
		goto hd
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	p4 = h5 << (uint(w7) % 32)
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	p6 = 1
	w8 = base.I32_rem_u_s(h5, p5-p6)
	d3 = w8 + p6
	p7 = *(*int32)(unsafe.Add(a, uint32(h2+d3<<2)))
	if p7 == 0 {
		goto he
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	h6 = p7
	d4 = d3
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h6&(p8^-1) != p4 {
		goto as
	}
	if 0 < d1 {
		goto hg
	}
	if d1 == 0 {
		d5 = d4
		goto at
	}
as:
	h9 = base.I32_rem_s(d4+d3, p5)
	qd = *(*int32)(unsafe.Add(a, uint32(h2+h9<<2)))
	if qd != 0 {
		h6 = qd
		d4 = h9
		goto hf
	}
	qe = h9
hh:
	d5 = qe ^ -1
at:
	if d5 < 0 {
		goto hi
	}
hj:
	if d2 != pX+pY {
		d0 = d2
		h3 = h3 + 2
		goto hc
	}
	goto hb
he:
	qe = d3
	goto hh
hg:
	h7 = h1 + h6&p8<<1 - 2
	h8 = p0
	p9 = d1 + 1
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(h7))))
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	if w9 != xa {
		goto as
	}
	qa = 2
	qb = 1
	qc = p9 - qb
	if qb < qc {
		h7 = h7 + qa
		h8 = h8 + qa
		p9 = qc
		goto hk
	}
	d5 = d4
	goto at
hi:
	*(*int32)(unsafe.Add(a, uint32(h2+(d5^-1)<<2))) = int32(int64(d2) | int64(p4))
	goto hj
an:
	if g == r {
		goto hl
	}
	av = 31
	ib = 32
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = g - av
	ic = ag + qj<<1
	id = dB
	qk = ib
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xc = *(*int32)(unsafe.Add(a, uint32(id)))
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	if xc != xd {
		goto ho
	}
	ql = 1
	qm = qk - ql
	if ql < qm {
		ic = ic + 2
		id = id + 4
		qk = qm
		goto hn
	}
	ih = qj
	ii = av
hp:
	if 31 < ii {
		a8 = g
		ea = ih
		goto au
	}
	d6 = ih
	aw = ii
av:
	d7 = (0 - aw) & 3
	if d7 != 0 {
		goto hq
	}
	d8 = g
	il = aw
hr:
	if uint32(aw-29) < 3 {
		a8 = d8
		ea = d6
		goto au
	}
	a6 = ag + d8<<1
	qw = d8
	a7 = dA + (a0 + il<<2)
	qx = 32 - il
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(xh)
	d9 = 4
	xi = *(*int32)(unsafe.Add(a, uint32(a7+d9)))
	*(*uint16)(unsafe.Add(a, uint32(a6+2))) = uint16(xi)
	qy = 8
	xj = *(*int32)(unsafe.Add(a, uint32(a7+qy)))
	*(*uint16)(unsafe.Add(a, uint32(a6+d9))) = uint16(xj)
	xk = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	*(*uint16)(unsafe.Add(a, uint32(a6+6))) = uint16(xk)
	qz = qw + d9
	qA = qx - d9
	if qA != 0 {
		a6 = a6 + qy
		qw = qz
		a7 = a7 + 16
		qx = qA
		goto hs
	}
	a8 = qz
	ea = d6
au:
	qB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qC = g - qB + 1
	if qC < r {
		goto ht
	}
	eb = qC
hu:
	qD = a8 - qB
	if eb <= qD {
		goto hv
	}
hw:
	if bQ&1 == 0 {
		goto hx
	}
	iu = *(*int32)(unsafe.Add(a, uint32(f)+48))
	qV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	qW = g - qV + 1
	if qW < r {
		goto hy
	}
	ei = qW
hz:
	qX = a8 - qV
	if ei <= qX {
		goto hA
	}
hB:
	aj = ea
	ax = a8
	goto e
hl:
	d6 = r
	aw = 0
	goto av
ho:
	if uint32(av) < 2 {
		goto hC
	}
	qn = 1
	qo = av - qn
	qp = g - qo
	ie = ag + qp<<(uint(qn)%32)
	ig = dB
	qq = av
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ig)))
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(ie))))
	if xe != xf {
		goto hE
	}
	qs = 1
	qt = qq - qs
	if qs < qt {
		ie = ie + 2
		ig = ig + 4
		qq = qt
		goto hD
	}
	ih = qp
	ii = qo
	goto hp
hC:
	d6 = g
	aw = 0
	goto av
hE:
	qr = 2
	av = av - qr
	ib = ib - qr
	goto hm
hq:
	ij = ag + g<<1
	ik = dA + (a0 + aw<<2)
	qu = d7
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*uint16)(unsafe.Add(a, uint32(ij))) = uint16(xg)
	qv = qu - 1
	if qv != 0 {
		ij = ij + 2
		ik = ik + 4
		qu = qv
		goto hF
	}
	d8 = g + d7
	il = d7 + aw
	goto hr
ht:
	eb = r
	goto hu
hv:
	qE = 1
	im = *(*int32)(unsafe.Add(a, uint32(d)))
	ec = eb
	in = eb<<(uint(qE)%32) + ag + 2
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qF = 1
	qG = ag + ec<<(uint(qF)%32)
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(qG))))
	ee = ec + qF
	io = in
	qH = xl
	qI = ee
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	ip = xm + qH*37
	qJ = qI + 1
	if qJ < ec+ed {
		io = io + 2
		qH = ip
		qI = qJ
		goto hH
	}
	xn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qK = ip << (uint(xn) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qM = 1
	xo = base.I32_rem_u_s(ip, qL-qM)
	ef = xo + qM
	qN = *(*int32)(unsafe.Add(a, uint32(im+ef<<2)))
	if qN == 0 {
		goto hI
	}
	qO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iq = qN
	eg = ef
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iq&(qO^-1) != qK {
		goto aw
	}
	if 0 < ed {
		goto hK
	}
	if ed == 0 {
		eh = eg
		goto ax
	}
aw:
	it = base.I32_rem_s(eg+ef, qL)
	qT = *(*int32)(unsafe.Add(a, uint32(im+it<<2)))
	if qT != 0 {
		iq = qT
		eg = it
		goto hJ
	}
	qU = it
hL:
	eh = qU ^ -1
ax:
	if eh < 0 {
		goto hM
	}
hN:
	if ee != qD+qE {
		ec = ee
		in = in + 2
		goto hG
	}
	goto hw
hI:
	qU = ef
	goto hL
hK:
	ir = ag + iq&qO<<1 - 2
	is = qG
	qP = ed + 1
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	if xp != xq {
		goto aw
	}
	qQ = 2
	qR = 1
	qS = qP - qR
	if qR < qS {
		ir = ir + qQ
		is = is + qQ
		qP = qS
		goto hO
	}
	eh = eg
	goto ax
hM:
	*(*int32)(unsafe.Add(a, uint32(im+(eh^-1)<<2))) = int32(int64(ee) | int64(qK))
	goto hN
hx:
	aj = ea
	ax = a8
	goto e
hy:
	ei = r
	goto hz
hA:
	qY = 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	ej = ei
	iw = ei<<(uint(qY)%32) + iu + 2
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	qZ = 1
	q0 = iu + ej<<(uint(qZ)%32)
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(q0))))
	el = ej + qZ
	ix = iw
	q1 = xr
	q2 = el
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
	iy = xs + q1*37
	q3 = q2 + 1
	if q3 < ej+ek {
		ix = ix + 2
		q1 = iy
		q2 = q3
		goto hQ
	}
	xt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	q4 = iy << (uint(xt) % 32)
	q5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	q6 = 1
	xu = base.I32_rem_u_s(iy, q5-q6)
	em = xu + q6
	q7 = *(*int32)(unsafe.Add(a, uint32(iv+em<<2)))
	if q7 == 0 {
		goto hR
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	iz = q7
	en = em
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iz&(q8^-1) != q4 {
		goto ay
	}
	if 0 < ek {
		goto hT
	}
	if ek == 0 {
		eo = en
		goto az
	}
ay:
	iC = base.I32_rem_s(en+em, q5)
	rd = *(*int32)(unsafe.Add(a, uint32(iv+iC<<2)))
	if rd != 0 {
		iz = rd
		en = iC
		goto hS
	}
	re = iC
hU:
	eo = re ^ -1
az:
	if eo < 0 {
		goto hV
	}
hW:
	if el != qX+qY {
		ej = el
		iw = iw + 2
		goto hP
	}
	goto hB
hR:
	re = em
	goto hU
hT:
	iA = iu + iz&q8<<1 - 2
	iB = q0
	q9 = ek + 1
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(iB))))
	if xv != xw {
		goto ay
	}
	ra = 2
	rb = 1
	rc = q9 - rb
	if rb < rc {
		iA = iA + ra
		iB = iB + ra
		q9 = rc
		goto hX
	}
	eo = en
	goto az
hV:
	*(*int32)(unsafe.Add(a, uint32(iv+(eo^-1)<<2))) = int32(int64(el) | int64(q4))
	goto hW
cP:
	iD = 0
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aj
	iF = aj
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32767
	goto cV
hY:
	rt = 1
	xx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ru = f
	xy = C
	xz = D
	xA = q
	er = 32
	z = d
	A = ep
	S = xx
	bT = r
	iH = bI
	es = Q
	ak = 0
	xB = y - rt
	xC = af ^ -1
	xD = as
	xE = y
	xF = bR
	xG = eq + rt
	rv = af
	xH = ae
	xI = v
	rw = eq
	xJ = F
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = rw - ak
	if er <= et {
		goto h0
	}
	rF = A - et
	if bT <= rF {
		goto h1
	}
h2:
	T = et
aA:
	if A != bT {
		goto h3
	}
h4:
	eA = 0
h5:
	rQ = A - eA
	if T <= eA {
		rU = rQ
		iX = A
		goto h6
	}
	eB = eA
	rR = rQ
h7:
	rS = (T - eB) << 1
	if rS != 0 {
		goto h8
	}
h9:
	rU = rR
	iX = T + A - eB
h6:
	rV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	rW = A - rV + 1
	if rW < bT {
		goto ia
	}
	eC = rW
ib:
	rX = iX - rV
	if eC <= rX {
		goto ic
	}
id:
	x9 = *(*int32)(unsafe.Add(a, uint32(ru)+48))
	sf = rU
	i6 = T
	i7 = iX
	i8 = x9
ie:
	sg = 1
	*(*uint16)(unsafe.Add(a, uint32(i8+iH<<(uint(sg)%32)))) = uint16(sf)
	sh = i6 + ak
	if sh < rw {
		er = i6
		A = i7
		S = i8
		iH = iH + sg
		ak = sh
		goto hZ
	}
	bW = ru
	eJ = xy
	eK = xz
	eL = xA
	eM = z
	eN = i7
	eO = es
	eP = xD
	eQ = xH
	eR = xI
	eS = xJ
	goto r
cW:
	if 0 < eq {
		goto hY
	}
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = ep
	eO = Q
	eP = as
	eQ = ae
	eR = v
	eS = F
	goto r
aB:
	if 0 <= iR {
		sf = iR
		i6 = iS
		i7 = A
		i8 = S
		goto ie
	}
	T = iS
	goto aA
aC:
	if iQ < 0 {
		T = er
		goto aA
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(es+iQ<<2)))
	iR = x0&rv - 1
	iS = er
	goto aB
aD:
	iQ = rK ^ -1
	goto aC
h0:
	iI = z + 928 + ak<<1
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	eu = 0
	rx = xK
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = eu + iI
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(ev+2))))
	iJ = 37
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(ev+4))))
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(ev+6))))
	iK = ((xL+rx*iJ)*iJ+xM)*iJ + xN
	if eu != 56 {
		goto ih
	}
	xP = base.I32_rem_u_s(iK, xB)
	ew = xP + 1
	rz = *(*int32)(unsafe.Add(a, uint32(es+ew<<2)))
	if rz == 0 {
		goto ii
	}
	iL = rz
	iM = ew
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iL&xC != iK<<(uint(xF)%32) {
		goto h
	}
	ex = 0
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = ex + (S + iL&rv<<1 - 2)
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	ez = ex + iI
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if xQ != xR {
		goto h
	}
	rA = 2
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rA))))
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rA))))
	if xS != xT {
		goto h
	}
	rB = 4
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rB))))
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rB))))
	if xU != xV {
		goto h
	}
	rC = 6
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rC))))
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rC))))
	if xW != xX {
		goto h
	}
	rD = ex + 8
	if rD != 64 {
		ex = rD
		goto ik
	}
	iQ = iM
	goto aC
ih:
	ry = 8
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(ev+ry))))
	eu = eu + ry
	rx = xO + iK*37
	goto ig
ii:
	rK = ew
	goto aD
il:
	rK = iN
	goto aD
h:
	iN = base.I32_rem_u_s(ew+iM, xE)
	rE = *(*int32)(unsafe.Add(a, uint32(es+iN<<2)))
	if rE != 0 {
		iL = rE
		iM = iN
		goto ij
	}
	goto il
h1:
	bU = bT
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = S + bU<<1
	iP = z + 928 + ak<<1
	rG = xG - ak
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(iP))))
	if xY != xZ {
		goto io
	}
	rH = 2
	rI = 1
	rJ = rG - rI
	if rI < rJ {
		iO = iO + rH
		iP = iP + rH
		rG = rJ
		goto in
	}
	iR = bU
	iS = et
	goto aB
io:
	if base.B2i32(bU == rF) == 0 {
		bU = bU + 1
		goto im
	}
	goto h2
ip:
	eB = iT
	rR = A - iT
	goto h7
h3:
	iT = T - 1
	if T < 2 {
		goto ip
	}
	bV = iT
	iU = T
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = S + (A-bV)<<1
	iW = z + 928 + ak<<1
	rL = iU
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(iV))))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	if x1 != x2 {
		goto is
	}
	rM = 2
	rN = 1
	rO = rL - rN
	if rN < rO {
		iV = iV + rM
		iW = iW + rM
		rL = rO
		goto ir
	}
	eA = bV
	goto h5
is:
	rP = 1
	if 2 <= bV {
		bV = bV - rP
		iU = iU - rP
		goto iq
	}
	goto h4
h8:
	rT = 1
	base.MemoryCopy(m, S+A<<(uint(rT)%32), z+928+(eB+ak)<<(uint(rT)%32), rS)
	goto h9
ia:
	eC = bT
	goto ib
ic:
	rY = 1
	iY = *(*int32)(unsafe.Add(a, uint32(z)))
	eD = eC
	iZ = eC<<(uint(rY)%32) + S + 2
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)+20))
	rZ = 1
	r0 = S + eD<<(uint(rZ)%32)
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(r0))))
	eF = eD + rZ
	i0 = iZ
	r1 = x3
	r2 = eF
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(i0))))
	i1 = x4 + r1*37
	r3 = r2 + 1
	if r3 < eD+eE {
		i0 = i0 + 2
		r1 = i1
		r2 = r3
		goto iu
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r4 = i1 << (uint(x5) % 32)
	r5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	r6 = 1
	x6 = base.I32_rem_u_s(i1, r5-r6)
	eG = x6 + r6
	r7 = *(*int32)(unsafe.Add(a, uint32(iY+eG<<2)))
	if r7 == 0 {
		goto iv
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i2 = r7
	eH = eG
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i2&(r8^-1) != r4 {
		goto aE
	}
	if 0 < eE {
		goto ix
	}
	if eE == 0 {
		eI = eH
		goto aF
	}
aE:
	i5 = base.I32_rem_s(eH+eG, r5)
	sd = *(*int32)(unsafe.Add(a, uint32(iY+i5<<2)))
	if sd != 0 {
		i2 = sd
		eH = i5
		goto iw
	}
	se = i5
iy:
	eI = se ^ -1
aF:
	if eI < 0 {
		goto iz
	}
iA:
	if eF != rX+rY {
		eD = eF
		iZ = iZ + 2
		goto it
	}
	goto id
iv:
	se = eG
	goto iy
ix:
	i3 = S + i2&r8<<1 - 2
	i4 = r0
	r9 = eE + 1
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(i4))))
	if x7 != x8 {
		goto aE
	}
	sa = 2
	sb = 1
	sc = r9 - sb
	if sb < sc {
		i3 = i3 + sa
		i4 = i4 + sa
		r9 = sc
		goto iB
	}
	eI = eH
	goto aF
iz:
	*(*int32)(unsafe.Add(a, uint32(iY+(eI^-1)<<2))) = int32(int64(eF) | int64(r4))
	goto iA
cZ:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sw = (bZ + bX) & 3
	switch sw - 1 {
	case 0:
		goto iC
	case 1:
		jj = bZ
		goto aG
	case 2:
		goto iD
	default:
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sx = bY + bZ<<2
	yo = *(*int32)(unsafe.Add(a, uint32(sx-4)))
	yp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if yo != yp {
		eW = jg
		goto n
	}
	yq = *(*int32)(unsafe.Add(a, uint32(sx-8)))
	if yq != jg {
		eW = jg
		goto n
	}
aH:
	yx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = bX
	am = t
	jk = yx + bX
	goto L
cX:
	yd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i9 = 1
	ye = 65518
	*(*uint16)(unsafe.Add(a, uint32(yd+t<<(uint(i9)%32)))) = uint16(ye)
	sk = t + i9
	jc = sk << (uint(i9) % 32)
	sq = sk
	goto c0
cY:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if (eT^t)&1 != 0 {
		goto iE
	}
	eU = eT
iF:
	sm = *(*int32)(unsafe.Add(a, uint32(V)))
	jb = ja + eU<<2
	yg = *(*int32)(unsafe.Add(a, uint32(jb-4)))
	if sl == yg {
		goto iG
	}
iH:
	sn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eU + sn
	*(*int32)(unsafe.Add(a, uint32(jb))) = sm
	so = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = so + sn
	yi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ja+so<<2))) = yi
	yj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sp = yj
iI:
	b0 = bX
	am = t
	jk = (sp + t) << 1
	goto L
iE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(ja+eT<<2))) = sl
	yf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eU = yf
	goto iF
iG:
	yh = *(*int32)(unsafe.Add(a, uint32(jb-8)))
	if yh == sm {
		sp = eU
		goto iI
	}
	goto iH
c1:
	yk = *(*int32)(unsafe.Add(a, uint32(je-8)))
	if yk == jd {
		sv = eV
		goto c5
	}
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV + 1
	*(*int32)(unsafe.Add(a, uint32(je))) = jd
	yl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ym = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jf = yl
	su = ym
	goto c4
aG:
	sB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jj + sB
	sC = 2
	yv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bY+jj<<(uint(sC)%32)))) = yv
	sD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sD + sB
	yw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bY+sD<<(uint(sC)%32)))) = yw
	goto aH
n:
	jh = sw
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ji = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sA + ji
	*(*int32)(unsafe.Add(a, uint32(bY+sA<<2))) = eW
	if jh != ji {
		jh = (jh + ji) & 3
		goto iJ
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jj = yu
	goto aG
iC:
	yt = *(*int32)(unsafe.Add(a, uint32(V)))
	eW = yt
	goto n
iD:
	sy = *(*int32)(unsafe.Add(a, uint32(V)))
	sz = bY + bZ<<2
	yr = *(*int32)(unsafe.Add(a, uint32(sz-4)))
	if sy != yr {
		eW = sy
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ + 1
	ys = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(sz))) = ys
	goto aH
c6:
	*(*int32)(unsafe.Add(a, uint32(al))) = 7
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	sE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sF
	yz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn21885(m, yz)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b3 = sE
	b4 = U
	goto i
c7:
	if am <= 0 {
		bb = aB
		goto s
	}
	sG = am & 3
	sH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(am) {
		goto iK
	}
	sM = aB
	sN = 0
iL:
	sO = sG
	jn = sM
	jo = sH + sN<<2
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(yJ)
	sP = jn + 2
	sQ = sO - 1
	if sQ != 0 {
		sO = sQ
		jn = sP
		jo = jo + 16
		goto iM
	}
	bb = sP
	goto s
iK:
	sI = am & 2147483644
	a9 = aB
	ba = sH
	sJ = sI
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yF = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(yF)
	yG = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	*(*uint16)(unsafe.Add(a, uint32(a9+2))) = uint16(yG)
	sK = 4
	yH = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	*(*uint16)(unsafe.Add(a, uint32(a9+sK))) = uint16(yH)
	yI = *(*int32)(unsafe.Add(a, uint32(ba+48)))
	*(*uint16)(unsafe.Add(a, uint32(a9+6))) = uint16(yI)
	jm = a9 + 8
	sL = sJ - sK
	if sL != 0 {
		a9 = jm
		ba = ba - -64
		sJ = sL
		goto iN
	}
	if sG == 0 {
		bb = jm
		goto s
	}
	sM = jm
	sN = sI << 2
	goto iL
c8:
	yK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	base.MemoryCopy(m, aB, yK, b0)
	goto c9
db:
	*(*int32)(unsafe.Add(a, uint32(jp))) = b1
	if w <= 0 {
		goto c
	}
	s5 = w & 7
	if s5 == 0 {
		goto iO
	}
	js = b1
	s6 = s5
	jt = b2
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yU = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*uint8)(unsafe.Add(a, uint32(js))) = uint8(yU)
	s7 = 1
	s8 = js + s7
	s9 = jt + 4
	ta = s6 - s7
	if ta != 0 {
		js = s8
		s6 = ta
		jt = s9
		goto iP
	}
	tb = s8
	tc = s9
	td = w & -8
iQ:
	if uint32(w) < 8 {
		goto c
	}
	K = tb
	te = td + 8
	L = tc
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(yV)
	tf = 4
	yW = *(*int32)(unsafe.Add(a, uint32(L+tf)))
	*(*uint8)(unsafe.Add(a, uint32(K+1))) = uint8(yW)
	eY = 8
	yX = *(*int32)(unsafe.Add(a, uint32(L+eY)))
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(yX)
	yY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*uint8)(unsafe.Add(a, uint32(K+3))) = uint8(yY)
	yZ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*uint8)(unsafe.Add(a, uint32(K+tf))) = uint8(yZ)
	y0 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*uint8)(unsafe.Add(a, uint32(K+5))) = uint8(y0)
	y1 = *(*int32)(unsafe.Add(a, uint32(L+24)))
	*(*uint8)(unsafe.Add(a, uint32(K+6))) = uint8(y1)
	y2 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	*(*uint8)(unsafe.Add(a, uint32(K+7))) = uint8(y2)
	tg = te - eY
	if eY < tg {
		K = K + eY
		te = tg
		L = L + 32
		goto iR
	}
	goto c
da:
	*(*int32)(unsafe.Add(a, uint32(jp))) = b1
	s4 = w << 2
	if s4 == 0 {
		goto c
	}
	base.MemoryCopy(m, b1, b2, s4)
	goto c
dc:
	sW = bb
	sX = b2
	sY = w
	goto de
iO:
	tb = b1
	tc = b2
	td = w
	goto iQ
}
func Fn26075(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
