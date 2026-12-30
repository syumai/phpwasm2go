//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p1"
	"unsafe"
)

func Fn5743(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bi = Fn5152(m, f)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5536(m, aY, aZ, b0, 18, 0)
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
	Fn5536(m, w, w, w, 18, w)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ba = Fn5754(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn5754(m, l1, j, 1)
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
	bn = Fn5755(m, bm, F)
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
	bv = Fn5755(m, bu, L)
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
	Fn5739(m, l1, bp, 1021, 9052083, au, au)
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
	Fn5739(m, l1, bx, 1001, 9052124, aF, aF)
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
	bR = Fn5162(m, aQ, 8398744, l, d)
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
	bB = Fn5162(m, bA, 8422876, 0, d)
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
	bJ = Fn5162(m, aN, u, l, d)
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
	bE = Fn5162(m, bD, u, 0, d)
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
	bH = Fn5162(m, aN, u, 0, d)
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
	bM = Fn5162(m, bL, 8398744, 0, d)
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
	bP = Fn5162(m, aQ, 8398744, 0, d)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn12822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, H9, d, e, px, Ia, Ib, Ic, py, Id, g, hB, Ie, pz, If, Ig int32
	var Ih, hC, hD, Ii, Ij, Ik, pA, Il, Im, In, cL, u, Io, Ip, Iq, pB int32
	var ed, h, Ir, pC, hE, Is, ee, ef, eg, pD, pE, It, pF, pG, pH, Iu int32
	var Iv, Iw, pI, eh, a9, Ix, pJ, hF, Iy, ei, ej, ek, pK, pL, Iz, pM int32
	var pN, pO, IA, c, A, IB, IC, x, pP, ID, IE, IF, IG, el, IH, pQ int32
	var hG, pR, b7, hH, pS, hI, hJ, hK, pT, II, IJ, pU, em, hL, pV, IK int32
	var IL, pW, pX, pY, pZ, hM, p0, IM, IN, IO, p1, p2, IP, IQ, IR, p3 int32
	var hN, cM, IS, IT, IU, IV, IW, IX, IY, IZ, I0, hO, I1, I2, I3, I4 int32
	var I5, I6, I7, I8, I9, Ja, p4, Jb, Jc, Jd, Je, hP, hQ, cN, bC, p5 int32
	var Jf, en, hR, p6, Jg, Jh, p7, p8, Ji, Jj, Jk, Jl, eo, Jm, hS, hT int32
	var hU, Jn, Jo, Jp, ep, Jq, Jr, Js, ao, p9, eq, hV, Jt, qa, qb, hW int32
	var Ju, qc, qd, hX, Jv, qe, hY, Jw, qf, qg, hZ, Jx, qh, qi, h0, Jy int32
	var qj, h1, Jz, qk, ql, qm, h2, JA, qn, aF, aG, JB, JC, cO, JD, h3 int32
	var er, qo, h4, qp, Z, h5, qq, qr, qs, qt, qu, qv, qw, qx, qy, JE int32
	var qz, qA, qB, JF, JG, JH, b8, es, h6, qC, JI, JJ, h7, JK, cP, JL int32
	var qD, JM, JN, JO, h8, b9, JP, JQ, et, h9, qE, qF, qG, JR, qH, eu int32
	var qI, JS, JT, qJ, qK, JU, qL, ia, qM, cQ, JV, ev, qN, qO, qP, ew int32
	var ib, ic, JW, JX, JY, id, ie, JZ, J0, J1, ig, qQ, ih, ii, J2, J3 int32
	var J4, J5, J6, qR, J7, J8, ij, J9, Ka, qS, qT, Kb, Kc, Kd, ex, Ke int32
	var Kf, Kg, ey, qU, Kh, Ki, ik, qV, cR, il, Kj, im, in, io, ip, qW int32
	var Kk, qX, qY, Kl, Km, qZ, Kn, Ko, q0, q1, ez, Kp, Kq, Kr, Ks, q2 int32
	var q3, q4, eA, iq, q5, Kt, Ku, eB, ir, q6, Kv, Kw, is, T, it, eC int32
	var q7, Kx, q8, eD, Ky, Kz, q9, KA, KB, KC, ra, KD, iu, rb, KE, KF int32
	var rc, KG, KH, KI, iv, KJ, rd, KK, re, KL, KM, ap, iw, eE, rf, rg int32
	var rh, KN, KO, eF, ri, rj, KP, KQ, ix, iy, eG, rk, rl, rm, KR, KS int32
	var eH, rn, ro, KT, KU, iz, iA, eI, rp, rq, rr, KV, KW, eJ, rs, rt int32
	var KX, KY, iB, iC, eK, ru, rv, rw, KZ, K0, eL, rx, ry, K1, K2, iD int32
	var iE, eM, rz, rA, rB, K3, K4, eN, rC, rD, K5, K6, iF, K7, rE, K8 int32
	var bD, bE, iG, eO, cS, K9, La, Lb, rF, rG, Lc, Ld, Le, Lf, Lg, Lh int32
	var Li, Lj, rH, rI, rJ, Lk, Ll, Lm, Ln, rK, rL, Lo, Lp, iH, rM, eP int32
	var iI, Lq, iJ, iK, iL, rN, rO, Lr, rP, Ls, rQ, Lt, Lu, Lv, Lw, eQ int32
	var iM, Lx, Ly, Lz, LA, LB, LC, cT, eR, iN, rR, LD, LE, eS, iO, rS int32
	var LF, LG, eT, iP, rT, LH, LI, eU, LJ, LK, LL, aq, rU, eV, iQ, LM int32
	var rV, rW, iR, LN, rX, rY, iS, LO, rZ, iT, LP, r0, r1, iU, LQ, r2 int32
	var r3, iV, LR, r4, iW, LS, r5, r6, r7, iX, LT, r8, aH, aI, LU, LV int32
	var cU, LW, iY, eW, r9, iZ, sa, aa, i0, sb, sc, sd, se, sf, sg, sh int32
	var si, sj, LX, sk, sl, sm, ba, cV, LY, LZ, L0, sn, so, sp, sq, L3 int32
	var cW, L6, sr, ss, L9, Ma, Mb, Mc, Md, Me, st, i1, eX, Mf, Mg, Mh int32
	var ar, su, eY, i2, Mi, sv, sw, i3, Mj, sx, sy, i4, Mk, sz, i5, Ml int32
	var sA, sB, i6, Mm, sC, sD, i7, Mn, sE, i8, Mo, sF, sG, sH, i9, Mp int32
	var sI, sJ, aJ, aK, sK, Mq, Mr, cX, Ms, ja, eZ, sL, jb, sM, ab, jc int32
	var sN, sO, sP, sQ, sR, sS, sT, sU, sV, Mt, sW, ca, sX, sY, Mu, Mv int32
	var Mw, sZ, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, s0, MI, MJ int32
	var e0, MK, ML, MM, as, s1, e1, jd, MN, s2, s3, je, MO, s4, s5, jf int32
	var MP, s6, jg, MQ, s7, s8, jh, MR, s9, ta, ji, MS, tb, jj, MT, tc int32
	var td, te, jk, MU, tf, aL, aM, MV, MW, cY, MX, jl, e2, tg, jm, th int32
	var ac, jn, ti, tj, tk, tl, tm, tn, to, tp, tq, MY, tr, MZ, cZ, ts int32
	var tt, M0, M1, e3, M2, M3, M4, M5, tu, M6, M7, tv, tw, M8, M9, e4 int32
	var jo, Na, Nb, jp, tx, ty, Nc, jq, e5, Nd, Ne, Nf, at, tz, e6, jr int32
	var Ng, tA, tB, js, Nh, tC, tD, jt, Ni, tE, ju, Nj, tF, tG, jv, Nk int32
	var tH, tI, jw, Nl, tJ, jx, Nm, tK, tL, tM, jy, Nn, tN, tO, aN, aO int32
	var tP, No, Np, c0, Nq, jz, e7, tQ, jA, tR, ad, jB, tS, tT, tU, tV int32
	var tW, tX, tY, tZ, t0, Nr, t1, cb, c1, t2, t3, Ns, Nt, cc, Nu, Nv int32
	var t4, t5, Nw, Nx, t6, Ny, c2, Nz, t7, NA, NB, NC, jC, cd, ND, NE int32
	var e8, jD, t8, t9, ua, NF, ub, e9, uc, NG, NH, ud, ue, NI, uf, jE int32
	var NJ, ug, NK, fa, uh, jF, ui, NL, jG, bb, uj, fb, fc, jH, jI, NM int32
	var fd, uk, NN, ul, jJ, jK, jL, jM, jN, NO, NP, um, un, NQ, NR, jO int32
	var uo, up, fe, jP, uq, NS, NT, ff, fg, ur, NU, NV, NW, NX, c3, ce int32
	var NY, NZ, fh, N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, us, Ob int32
	var Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, fi, Op, Oq int32
	var Or, au, ut, fj, jQ, Os, uu, uv, jR, Ot, uw, ux, jS, Ou, uy, jT int32
	var Ov, uz, uA, jU, Ow, uB, uC, jV, Ox, uD, jW, Oy, uE, uF, uG, jX int32
	var Oz, uH, aP, aQ, OA, OB, c4, OC, jY, fk, uI, jZ, uJ, ae, j0, uK int32
	var uL, uM, uN, uO, uP, uQ, uR, uS, OD, uT, OE, uU, OF, c5, OG, uV int32
	var OH, OI, OJ, j1, cf, OK, OL, fl, j2, uW, uX, uY, OM, uZ, fm, u0 int32
	var ON, OO, u1, u2, u3, OP, u4, j3, j4, j5, j6, u5, OQ, u6, OR, fn int32
	var u7, j7, u8, OS, j8, bc, u9, fo, fp, j9, ka, OT, fq, va, OU, vb int32
	var kb, kc, kd, ke, kf, OV, OW, vc, vd, OX, OY, OZ, ve, O0, c6, O1 int32
	var vf, O2, O3, O4, kg, cg, O5, O6, fr, kh, vg, vh, vi, O7, vj, fs int32
	var vk, O8, O9, vl, vm, Pa, vn, ki, ft, kj, vo, Pb, Pc, Pd, Pe, av int32
	var Pf, vp, fu, Pg, vq, fv, Ph, vr, Pi, Pj, vs, vt, Pk, vu, Pl, vv int32
	var fw, fx, aR, fy, fz, vw, vx, vy, kk, kl, vz, vA, Pm, km, kn, Pn int32
	var vB, fA, ko, kp, Po, vC, kq, Pp, Pq, ch, Pr, Ps, vD, Pt, Pu, vE int32
	var Pv, vF, vG, Pw, kr, Px, vH, Py, vI, vJ, vK, Pz, PA, fB, vL, vM int32
	var ks, kt, ku, vN, PB, PC, vO, kv, vP, vQ, vR, vS, kw, vT, vU, kx int32
	var vV, PD, PE, U, PF, vW, PG, PH, PI, PJ, PK, PL, PM, PN, PO, PP int32
	var PQ, PR, PS, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5 int32
	var P6, P7, vX, ky, vY, kz, ci, vZ, kA, kB, kC, v0, P8, P9, v1, Qa int32
	var Qb, v2, kD, Qc, Qd, V, bd, kE, kF, kG, kH, kI, kJ, kK, bF, bG int32
	var Qe, be, bf, Qf, Qg, fC, kL, v3, Qh, Qi, fD, kM, v4, Qj, Qk, c7 int32
	var Ql, v5, kN, Qm, v6, v7, Qn, v8, Qo, Qp, kO, v9, c8, kP, Qq, kQ int32
	var kR, kS, kT, wa, Qr, wb, wc, Qs, Qt, wd, Qu, Qv, we, wf, Qw, wg int32
	var Qx, Qy, kU, wh, c9, kV, Qz, kW, kX, kY, kZ, wi, QA, wj, wk, QB int32
	var QC, wl, QD, QE, wm, wn, QF, wo, QG, QH, k0, wp, da, k1, QI, k2 int32
	var k3, k4, k5, wq, QJ, wr, ws, QK, QL, wt, QM, QN, wu, wv, QO, QP int32
	var QQ, QR, QS, QT, QU, QV, QW, QX, ww, QY, QZ, k6, wx, db, k7, Q0 int32
	var k8, k9, la, lb, wy, Q1, wz, wA, Q2, Q3, wB, Q4, Q5, wC, wD, Q6 int32
	var Q7, Q8, Q9, Ra, Rb, Rc, wE, lc, fE, Rd, Re, Rf, aw, wF, fF, ld int32
	var Rg, wG, wH, le, Rh, wI, wJ, lf, Ri, wK, lg, Rj, wL, wM, lh, Rk int32
	var wN, wO, li, Rl, wP, lj, Rm, wQ, wR, wS, lk, Rn, wT, wU, aS, aT int32
	var wV, Ro, Rp, dc, Rq, ll, fG, wW, lm, wX, af, ln, wY, wZ, w0, w1 int32
	var w2, w3, w4, w5, w6, Rr, w7, cj, ck, dd, Rs, w8, w9, xa, Rt, fH int32
	var Ru, Rv, Rw, ax, xb, fI, lo, Rx, xc, xd, lp, Ry, xe, xf, lq, Rz int32
	var xg, lr, RA, xh, xi, ls, RB, xj, xk, lt, RC, xl, lu, RD, xm, xn int32
	var xo, lv, RE, xp, aU, aV, RF, RG, de, RH, lw, fJ, xq, lx, xr, ag int32
	var ly, xs, xt, xu, xv, xw, xx, xy, xz, xA, RI, xB, fK, xC, lz, RJ int32
	var fL, lA, lB, fM, fN, RK, lC, xD, xE, bg, fO, fP, RL, xF, RM, RN int32
	var xG, lD, cl, cm, bH, RO, bh, bi, lE, lF, lG, lH, lI, lJ, lK, bI int32
	var bJ, RP, bj, bk, RQ, RR, xH, xI, lL, xJ, lM, xK, RS, lN, xL, xM int32
	var fQ, xN, RT, lO, lP, RU, RV, xO, RW, lQ, xP, RX, RY, RZ, R0, R1 int32
	var xQ, R2, R3, R4, xR, R5, xS, R6, xT, xU, R7, lR, xV, R8, R9, Sa int32
	var Sb, Sc, Sd, bK, bL, xW, fR, lS, lT, Se, Sf, Sg, xX, Sh, Si, Sj int32
	var lU, fS, xY, cn, xZ, x0, x1, ay, Sk, Sl, Sm, Sn, lV, x2, x3, fT int32
	var So, x4, lW, co, Sp, lX, x5, lY, fU, x6, fV, Sq, Sr, Ss, x7, lZ int32
	var fW, St, Su, Sv, x8, fX, l5, l6, x9, fY, Sw, Sx, Sy, ya, fZ, yb int32
	var l7, yc, Sz, yd, SA, SB, SC, SD, SE, SF, SG, l8, ye, l9, SH, SI int32
	var yf, SJ, SK, yg, yh, yi, yj, ma, SL, yk, SM, yl, ym, SN, mb, SO int32
	var SP, SQ, SR, SS, cp, ST, f0, SU, SV, SW, az, yn, f1, mc, SX, yo int32
	var yp, md, SY, yq, yr, me, SZ, ys, mf, S0, yt, yu, mg, S1, yv, yw int32
	var mh, S2, yx, mi, S3, yy, yz, yA, mj, S4, yB, aW, aX, S5, S6, df int32
	var S7, mk, f2, yC, ml, yD, ah, mm, yE, yF, yG, yH, yI, yJ, yK, yL int32
	var yM, S8, yN, S9, yO, Ta, Tb, mn, Tc, yP, yQ, yR, mo, Td, yS, Te int32
	var Tf, Tg, Th, Ti, Tj, Tk, Tl, f3, mp, yT, Tm, Tn, f4, mq, yU, To int32
	var Tp, f5, mr, yV, Tq, Tr, f6, ms, yW, Ts, Tt, f7, mt, yX, Tu, Tv int32
	var f8, mu, yY, Tw, Tx, f9, mv, yZ, Ty, Tz, ga, mw, y0, TA, TB, TC int32
	var bl, TD, TE, y1, gb, y2, TF, TG, y3, y4, y5, y6, y7, y8, y9, gc int32
	var TH, TI, gd, mx, za, TJ, TK, zb, my, zc, zd, ze, zf, mz, TL, zg int32
	var TM, zh, zi, ge, aY, mA, gf, TN, TO, TP, aA, zj, gg, mB, TQ, zk int32
	var zl, mC, TR, zm, zn, mD, TS, zo, mE, TT, zp, zq, mF, TU, zr, zs int32
	var mG, TV, zt, mH, TW, zu, zv, zw, mI, TX, zx, zy, aZ, a0, zz, TY int32
	var TZ, dg, T1, mJ, gh, zA, mK, zB, ai, mL, zC, zD, zE, zF, zG, zH int32
	var zI, zJ, zK, T2, zL, cq, zM, mM, zN, T3, T4, zO, T5, T6, T7, mN int32
	var gi, zP, T8, T9, Ua, zQ, B, q, aB, W, bm, C, aC, bn, aj, bo int32
	var bM, bN, bp, bO, bP, zR, Ub, Uc, Ud, zS, Ue, dh, zT, gj, mO, gk int32
	var Uf, Ug, zU, zV, zW, zX, zY, zZ, cr, z0, cs, Uh, mP, z1, di, mQ int32
	var dj, Ui, Uj, z2, Uk, gl, z3, mR, mS, z4, Ul, z5, z6, dk, z7, gm int32
	var mT, Um, Un, Uo, z8, Up, Uq, z9, Ur, Us, Ut, Uu, Uv, Aa, Uw, Ux int32
	var Uy, Uz, Ab, UA, UB, UC, UD, UE, UF, UG, UH, Ac, UI, Ad, bq, mU int32
	var dl, UJ, UK, UL, mV, mW, mX, UM, Ae, Af, Ag, Ah, mY, mZ, Ai, m0 int32
	var gn, UN, Aj, gp, UO, UP, UQ, UR, dm, Ak, Al, US, gq, UT, Am, UU int32
	var UV, UW, m1, m2, UX, UY, UZ, U0, An, U1, m3, U2, U3, U4, U5, m4 int32
	var U6, U7, U8, U9, Va, Vb, Ao, Ap, Aq, dn, Ar, As, n, f, v, z int32
	var gr, do, ct, gs, gt, gu, gv, gw, m5, cu, cv, gx, gy, gz, t, Vc int32
	var Vd, At, Au, Av, Aw, Ax, m6, Ay, Az, AA, Ve, AB, AC, AD, ak, Vf int32
	var dp, m7, AE, dq, Vg, AF, dr, AG, Vh, AH, AI, Vi, AJ, AK, AL, cw int32
	var Vj, Vk, Vl, al, bQ, AM, Vm, Vn, Vo, Vp, AN, AO, Vq, AP, AQ, Vr int32
	var AR, AS, AT, ds, m8, AU, m9, Vs, AV, Vt, Vu, Vv, gA, AW, AX, cx int32
	var D, Vw, Vx, AY, Vy, Vz, VA, AZ, na, VB, VC, A0, nb, VD, VE, VF int32
	var VG, VH, VI, A1, dt, VJ, VK, VL, VM, VN, VO, VP, VQ, VR, VS, A2 int32
	var VT, VU, VV, VW, VX, VY, nc, VZ, V0, V1, A3, A4, A5, V2, A6, nd int32
	var ne, nf, A7, V3, A8, ng, V4, A9, Ba, V5, V6, gB, V7, V8, V9, Wa int32
	var Wb, Wc, Bb, Wd, We, Wf, Bc, a1, Wg, gC, Wh, X, Bd, Be, Wi, Wj int32
	var Bf, Bg, nh, Wk, Bh, Wl, Wm, Bi, Wn, Wo, Bj, ni, Wp, du, Wq, Wr int32
	var a2, nj, Bk, Ws, dv, nk, Wt, Wu, Wv, gD, Ww, nl, Bl, gE, Wx, Bm int32
	var gF, Bn, Wy, nm, nn, Wz, Bo, aD, cy, WA, no, cz, Bp, Bq, WB, gG int32
	var gH, gI, WC, WD, WE, np, nq, Br, Bs, nr, Bt, Bu, WF, Bv, Bw, Bx int32
	var gJ, WG, WH, ns, By, nt, bR, bS, a3, gK, bT, WI, nu, WJ, gL, WK int32
	var WL, WM, WN, WO, WP, WQ, nv, WR, WS, WT, nw, WU, Bz, WV, WW, WX int32
	var gM, WY, WZ, nx, W0, W1, BA, W2, W3, W4, W5, W6, ny, W7, W8, BB int32
	var BC, BD, BE, W9, Xa, BF, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk int32
	var BG, Xl, Xm, BH, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, BI, Xw, Xx int32
	var Xy, Xz, XA, XB, XC, BJ, XD, XE, XF, XG, XH, XI, XJ, nz, XK, XL int32
	var BK, BL, gN, XM, XN, XO, XP, XQ, XR, XS, BM, gO, XT, XU, XV, XW int32
	var XX, BN, XY, BO, XZ, dw, X0, X1, BP, BQ, BR, nA, BS, nB, BT, nC int32
	var X2, X3, BU, X4, X5, X6, nD, X7, X8, X9, Ya, Yb, Yc, Yd, Ye, Yf int32
	var BV, nE, nF, w, nG, dx, nH, BW, bU, BX, a4, Yg, Yh, Yi, Yj, BY int32
	var Yk, a5, BZ, nI, Yl, Ym, Yn, Yo, dy, gP, Yp, Yq, Yr, Ys, dz, B0 int32
	var Yt, Yu, Yv, Yw, nJ, B1, Yx, Yy, Yz, YA, B2, YB, YC, YD, YE, nK int32
	var YF, B3, YG, YH, YI, nL, YJ, YK, nM, YL, B4, YM, YN, YO, gQ, B5 int32
	var dA, YP, YQ, YR, B6, YS, B7, YT, YU, YV, nN, nO, YW, YX, YY, YZ int32
	var B8, Y0, nP, Y1, B9, Y2, Y3, Y4, nQ, gR, Y5, Ca, Y6, Y7, Y8, nR int32
	var nS, Y9, Za, Zb, Zc, Cb, Zd, nT, Ze, Cc, Zf, Zg, Zh, nU, Zi, gS int32
	var Zj, Cd, Zk, Zl, Zm, nV, cA, Zn, Zo, Zp, Zq, Ce, Zr, nW, Zs, Cf int32
	var Zt, Zu, Zv, nX, Cg, Ch, Zw, Zx, gT, Zy, Zz, ZA, ZB, ZC, ZD, ZE int32
	var ZF, ZG, ZH, ZI, ZJ, Ci, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, Cj, ZR, ZS int32
	var nY, dB, nZ, gU, ZT, ZU, ZV, Ck, dC, n0, ZW, ZX, ZY, ZZ, dD, Cl int32
	var n1, Z0, Z1, Z2, Z3, gV, dE, Cm, Z4, Z5, Z6, Z7, Z8, Cn, Z9, aaa int32
	var aab, aac, aad, aae, aaf, Co, aag, aah, aai, cB, aaj, Cp, n2, n3, aak, Cq int32
	var aal, aam, Cr, n4, aan, aao, aap, aaq, dF, Cs, Ct, aar, aas, aat, aau, aav int32
	var aaw, aax, aay, Cu, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, Cv, Cw int32
	var Cx, n5, gW, aaJ, aaK, aaL, aaM, aaN, Cy, Cz, CA, CB, aaO, aaP, aaQ, aaR int32
	var aaS, aaT, CC, CD, aaU, CE, gX, gY, gZ, aaV, CF, g0, aaW, aaX, aaY, aaZ int32
	var dG, CG, CH, aa0, g1, aa1, CI, aa2, aa3, aa4, n6, n7, aa5, aa6, aa7, aa8 int32
	var CJ, aa9, n8, aba, abb, abc, abd, n9, abe, abf, abg, abh, abi, abj, CK, CL int32
	var CM, oa, abk, abl, ob, oc, abm, abn, cC, Y, dH, dI, dJ, od, bV, dK int32
	var dL, cD, g2, dM, dN, dO, dP, cE, a6, CN, CO, oe, aE, abo, abp, abq int32
	var abr, of, CP, CQ, CR, og, CS, CT, CU, oh, CV, abs, abt, CW, CX, CY int32
	var CZ, C0, C1, g3, abu, abv, oi, oj, ok, C2, abw, abx, aby, C3, C4, abz int32
	var C5, abA, abB, C6, C7, ol, abC, abD, abE, abF, abG, abH, abI, abJ, abK, abL int32
	var abM, abN, abO, C8, abP, C9, bW, br, bs, a7, bt, bX, bY, bu, bZ, b0 int32
	var b1, b2, b3, b4, b5, Da, abQ, cF, g4, om, on, oo, cG, abR, Db, abS int32
	var abT, abU, abV, abW, Dc, Dd, abX, dQ, abY, De, abZ, ab0, ab1, op, cH, ab2 int32
	var ab3, g5, oq, Df, Dg, Dh, ab4, Di, g6, Dj, ab5, ab6, Dk, Dl, ab7, Dm int32
	var dR, ab8, or, dS, ab9, aca, Dn, acb, os, acc, dT, acd, ace, Do, acf, acg int32
	var g7, b6, ach, aci, Dp, ot, Dq, g8, Dr, acj, ack, acl, acm, E, dU, acn int32
	var aco, Ds, Dt, Du, ou, Dv, acp, bv, ov, acq, acr, acs, act, acu, Dw, acv int32
	var acw, acx, acy, Dx, g9, ha, acz, dV, Dy, acA, acB, acC, acD, acE, ow, acF int32
	var acG, acH, acI, acJ, Dz, DA, ox, acK, DB, acL, DC, am, dW, acM, oy, DD int32
	var acN, acO, DE, dX, DF, DG, acP, acQ, oz, DH, oA, oB, oC, DI, acR, oD int32
	var acS, oE, acT, acU, acV, acW, dY, DJ, DK, DL, oF, oG, DM, acX, acY, acZ int32
	var DN, DO, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, DP, ada, adb, adc int32
	var add, oH, ade, adf, adg, adh, hb, DQ, DR, hc, adi, adj, adk, adl, adm, an int32
	var adn, ado, adp, adq, adr, ads, adt, adu, adv, adw, adx, ady, adz, adA, adB, adC int32
	var adD, DS, adE, adF, adG, adH, adI, adJ, DT, dZ, adK, DU, DV, adL, oI, DW int32
	var DX, adM, DY, adN, bw, oJ, adO, hd, oK, adP, adQ, DZ, adR, D0, adS, D1 int32
	var adT, adU, D2, adV, D3, adW, adX, adY, D4, adZ, D5, oL, ad0, ad1, D6, D7 int32
	var oM, ad2, ad3, ad4, D8, ad5, he, D9, oN, Ea, oO, bx, ad6, oP, Eb, ad7 int32
	var ad8, Ec, Ed, ad9, aea, Ee, aeb, aec, Ef, Eg, Eh, Ei, oQ, Ej, aed, a8 int32
	var Ek, by, aee, oR, El, aef, aeg, Em, En, aeh, aei, aej, aek, Eo, Ep, Eq int32
	var oS, oT, ael, aem, aen, Er, Es, oU, Et, oV, aeo, Eu, Ev, aep, Ew, aeq int32
	var oW, aer, aes, aet, oX, aeu, aev, oY, Ex, oZ, Ey, aew, Ez, o0, EA, aex int32
	var EB, aey, EC, o1, cI, aez, aeA, aeB, aeC, ED, aeD, aeE, EE, EF, EG, aeF int32
	var d0, EH, EI, hf, aeG, o2, o3, o4, EJ, aeH, aeI, EK, hg, o5, EL, aeJ int32
	var aeK, EM, EN, o6, EO, EP, EQ, o7, ER, aeL, aeM, ES, ET, EU, EV, EW int32
	var EX, EY, hh, aeN, aeO, o8, o9, pa, EZ, aeP, aeQ, E0, E1, pb, E2, E3 int32
	var pc, pd, aeR, aeS, E4, hi, aeT, E5, bz, E6, aeU, E7, pe, E8, aeV, E9 int32
	var aeW, Fa, Fb, Fc, aeX, aeY, pf, pg, ph, d1, aeZ, pi, ae0, ae1, Fd, ae2 int32
	var ae3, ae4, ae5, ae6, ae7, ae8, ae9, afa, afb, Fe, afc, afd, afe, Ff, aff, hj int32
	var Fg, pj, Fh, afg, pk, bA, Fi, hk, hl, pl, pm, afh, hm, Fj, afi, Fk int32
	var pn, po, pp, pq, pr, afj, afk, Fl, Fm, j, i, k, l, r, o, s int32
	var p, afl, afm, afn, afo, afp, afq, afr, Fn, Fo, Fp, ps, afs, aft, afu, afv int32
	var afw, afx, afy, afz, afA, afB, bB, G, F, afC, afD, afE, afF, afG, afH, afI int32
	var afJ, afK, afL, afM, afN, afO, afP, afQ, afR, afS, H, Fq, Fr, Fs, Ft, Fu int32
	var Fv, Fw, Fx, Fy, Fz int32
	var hn, afT, d2, ho, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ, I, FK int64
	var FL, FM, FN, FO, pt, FP, FQ, FR, FS, FT, FU, FV, pu, afU, FW, d3 int64
	var hp, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6, J, F7, d4, hq, F8 int64
	var F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, K, Gi, afV, d5, hr, Gj, Gk int64
	var Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, L, Gt, Gu, Gv, Gw, Gx, Gy, Gz int64
	var GA, d6, hs, GB, GC, GD, GE, GF, GG, GH, GI, GJ, GK, N, GL, afW int64
	var afX, afY, GM, afZ, af0, af1, af2, d7, ht, GN, GO, GP, GQ, GR, GS, GT int64
	var GU, GV, GW, O, GX, af3, af4, af5, af6, GY, cJ, GZ, G1, af7, G2, G3 int64
	var G4, G5, G6, G7, af8, G8, G9, Ha, Hb, af9, aga, Hc, Hd, He, Hf, agb int64
	var pv, cK, Hg, Hh, agc, Hi, Hj, Hk, Hl, Hm, d8, hu, Hn, Ho, hv, agd int64
	var age, Hp, d9, hw, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, P, HA int64
	var agf, ea, hx, HB, HC, HD, HE, HF, HG, HH, HI, HJ, HK, Q, HL, eb int64
	var hy, HM, HN, HO, HP, HQ, HR, HS, HT, HU, HV, R, HW, ec, hz, HX int64
	var HY, HZ, H0, H1, H2, H3, H4, H5, H6, S, H7, pw, hA, agg, agh int64
	var H8 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = If, IX, I5, I7, Jm, JM, Kf, Kp, Kr, Kx, Li, Lk, Lu, Mv, My, MA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MC, NA, OH, O2, Pi, PG, PJ, PW, PY, Rs, RX, R0, R8, Sa, Sc, Se
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SJ, T8, Un, Up, Uy, UA, UC, U3, U6, Vk, Vm, Vo, Vt, Vw, VD, VQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = VV, VX, WO, WV, W4, W9, Xl, Xu, Xz, XB, XK, XR, Ya, Yc, Yi, Ym
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YD, YG, YJ, YM, Y2, Zf, Zt, ZE, ZK, ZX, Z1, Z9, aao, aaA, aaO, abb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abe, abA, abE, abK, abZ, ab8, ab9, acd, acH, acN, acU, ac0, ac3, ac6, ada, adf
	_, _, _, _, _, _, _, _, _, _, _ = ady, adA, adE, aeW, afa, afc, afw, afy, afN, afP, afX
	y = 0
	H9 = m.G0
	d = H9 - 544
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	px = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if px == y {
		goto cD
	}
	g = px
cE:
	hB = *(*int32)(unsafe.Add(a, uint32(g)+108))
	Ie = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if Ie <= hB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = hB + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(g)+104))
	hC = Ih + hB*20
	*(*int32)(unsafe.Add(a, uint32(hC)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(hC))) = 4294967466
cG:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ii = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Ii != 0 {
		goto cH
	}
	In = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+200)))
	cL = l1
	u = In
cI:
	Io = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u == 1 {
		goto cJ
	}
	if cL == 0 {
		H = d
		goto d
	}
cK:
	pB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if pB == 0 {
		H = d
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	m.StepsLeft = b - 1
	h = Fn12251(m, e, base.I64_extend_i32_u(ed)+1)
	a = m.M
	b = m.StepsLeft
	Ir = m.ExcPending
	if Ir != 0 {
		goto a
	}
	if h == 0 {
		H = d
		goto d
	}
	if ed != 0 {
		goto cL
	}
cM:
	pC = 0
	*(*uint8)(unsafe.Add(a, uint32(ed+h))) = uint8(pC)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Is = int32(*(*int8)(unsafe.Add(a, uint32(hE)+uint32(_consts[2]))))
	if Is < pC {
		goto cN
	}
cO:
	if l4 != 0 {
		goto cP
	}
	if l3 == 0 {
		c = y
		goto V
	}
	pI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if pI == 0 {
		c = y
		goto V
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	a9 = Fn12251(m, e, base.I64_extend_i32_u(eh)+1)
	a = m.M
	b = m.StepsLeft
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	if a9 == 0 {
		c = y
		goto V
	}
	if eh != 0 {
		goto cQ
	}
cR:
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(eh+a9))) = uint8(pJ)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	Iy = int32(*(*int8)(unsafe.Add(a, uint32(hF)+uint32(_consts[2]))))
	if Iy < pJ {
		goto cS
	}
cT:
	c = a9
V:
	A = u<<4 + Io
	IB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if IB != 0 {
		goto cU
	}
	x = 0
cV:
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ID = *(*int32)(unsafe.Add(a, uint32(pP)+372))
	if ID == 0 {
		goto aT
	}
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(pP)+201)))
	if IE != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	IF = Fn12837(m, l0, 19, h, c, x)
	a = m.M
	b = m.StepsLeft
	IG = m.ExcPending
	if IG != 0 {
		goto a
	}
	if IF != 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
aT:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = el
	*(*int32)(unsafe.Add(a, uint32(d)+540)) = el
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = el
	if x == el {
		goto cW
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if pQ <= 0 {
		hN = 1
		goto as
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pR = pQ - 1
	b7 = pR
	hH = hG + pR<<4
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(hH)))
	if pS == 0 {
		goto aU
	}
	hI = x
	hJ = pS
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if hK == pT {
		goto cZ
	}
	II = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[3]))))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+uint32(_consts[3]))))
	if II != IJ {
		goto aU
	}
c0:
	pU = 1
	hI = hI + pU
	hJ = hJ + pU
	goto cY
d:
	m.G0 = H + 544
	m.StepsLeft = b
	return
cD:
	Ia = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Ia == 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	py = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	if py == 0 {
		H = d
		goto d
	}
	g = py
	goto cE
c1:
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	Ic = Ib | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(Ic)
	goto c2
a:
	m.StepsLeft = b
	return
cF:
	pz = 1
	m.StepsLeft = b - 1
	If = Fn12430(m, g, 170, pz, pz, 0)
	a = m.M
	b = m.StepsLeft
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	goto cG
cH:
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+201)))
	if Ij != 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	pA = Fn12838(m, hD, l1)
	a = m.M
	b = m.StepsLeft
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	if 0 <= pA {
		cL = l2
		u = pA
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = l1
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8836004, d+496)
	a = m.M
	b = m.StepsLeft
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	H = d
	goto d
c3:
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8682941, 0)
	a = m.M
	b = m.StepsLeft
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	H = d
	goto d
cJ:
	m.StepsLeft = b - 1
	Ip = Fn12308(m, l0)
	a = m.M
	b = m.StepsLeft
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	if cL == 0 {
		H = d
		goto d
	}
	if Ip == 0 {
		goto cK
	}
	H = d
	goto d
cL:
	base.MemoryCopy(m, h, pB, ed)
	goto cM
cN:
	if hE == 91 {
		goto c4
	}
	ee = hE
c5:
	ef = h
	eg = 1
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eg+h))))
	if ee == pD {
		goto c7
	}
	pF = eg
	pG = pD
c8:
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(pG)
	pH = 1
	ef = ef + pH
	eg = pF + pH
	goto c6
c4:
	ee = 93
	goto c5
c9:
	Iu = 0
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(Iu)
	goto cO
c7:
	pE = eg + 1
	It = int32(*(*uint8)(unsafe.Add(a, uint32(h+pE))))
	if ee != It {
		goto c9
	}
	pF = pE
	pG = ee
	goto c8
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = l3
	m.StepsLeft = b - 1
	Iv = Fn12414(m, e, 8835966, d+480)
	a = m.M
	b = m.StepsLeft
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	c = Iv
	goto V
cQ:
	base.MemoryCopy(m, a9, pI, eh)
	goto cR
cS:
	if hF == 91 {
		goto da
	}
	ei = hF
db:
	ej = a9
	ek = 1
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(a9+ek))))
	if ei == pK {
		goto dd
	}
	pM = ek
	pN = pK
de:
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(pN)
	pO = 1
	ej = ej + pO
	ek = pM + pO
	goto dc
da:
	ei = 93
	goto db
df:
	IA = 0
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(IA)
	goto cT
dd:
	pL = ek + 1
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(a9+pL))))
	if ei != Iz {
		goto df
	}
	pM = pL
	pN = ei
	goto de
cU:
	IC = *(*int32)(unsafe.Add(a, uint32(A)))
	x = IC
	goto cV
W:
	if F == 0 {
		H = bB
		goto d
	}
	if G == 0 {
		goto aV
	}
	afC = *(*int32)(unsafe.Add(a, uint32(G)+364))
	if uint32(afC) <= uint32(F) {
		goto aW
	}
	afD = *(*int32)(unsafe.Add(a, uint32(G)+356))
	if uint32(afD) <= uint32(F) {
		goto dg
	}
	afF = *(*int32)(unsafe.Add(a, uint32(G)+360))
	if uint32(F) < uint32(afF) {
		goto aW
	}
	afG = *(*int32)(unsafe.Add(a, uint32(G)+344))
	*(*int32)(unsafe.Add(a, uint32(F))) = afG
	*(*int32)(unsafe.Add(a, uint32(G)+344)) = F
	H = bB
	goto d
aX:
	afs = *(*int32)(unsafe.Add(a, _consts[4]))
	if afs != 0 {
		goto dh
	}
di:
	afA = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[afA].(func(*base.Module, int32))(m, ps)
	a = m.M
	b = m.StepsLeft
	afB = m.ExcPending
	if afB != 0 {
		goto a
	}
	bB = Fn
	G = Fo
	F = Fp
	goto W
c:
	afl = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(afl) <= uint32(p) {
		goto aY
	}
	afm = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(afm) <= uint32(p) {
		goto dj
	}
	afo = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if uint32(p) < uint32(afo) {
		goto aY
	}
	afp = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(p))) = afp
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = p
	bB = r
	G = o
	F = s
	goto W
b:
	if i == 0 {
		Fn = j
		Fo = i
		Fp = k
		ps = l
		goto aX
	}
	r = j
	o = i
	s = k
	p = l
	goto c
dk:
	hP = 62
	hQ = y
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(uint32(hP+hQ) >> 1)
	bC = cN << 4
	p5 = bC + 11117584
	Jf = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[6])))
	en = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(en+h))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(en+Jf))))
	if hR == p6 {
		goto dn
	}
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+uint32(_consts[3]))))
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(p6)+uint32(_consts[3]))))
	eo = Jk - Jl
	if eo != 0 {
		goto do
	}
dp:
	en = en + 1
	goto dm
dq:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if p4 != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cM
	Je = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Je + 1
	r = d
	o = e
	s = c
	p = h
	goto c
at:
	if cM != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn12972(m, g, 1)
	a = m.M
	b = m.StepsLeft
	IS = m.ExcPending
	if IS != 0 {
		goto a
	}
	IT = *(*int32)(unsafe.Add(a, uint32(g)))
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(IT)+83)))
	if IU == 0 {
		goto du
	}
dv:
	IZ = *(*int32)(unsafe.Add(a, uint32(d)+528))
	m.StepsLeft = b - 1
	Fn12973(m, g, IZ)
	a = m.M
	b = m.StepsLeft
	I0 = m.ExcPending
	if I0 != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if hO == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	I1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if I1 != 0 {
		goto dw
	}
dx:
	I9 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[I9].(func(*base.Module, int32))(m, hO)
	a = m.M
	b = m.StepsLeft
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
as:
	cM = hN
	goto at
aZ:
	hM = *(*int32)(unsafe.Add(a, uint32(pZ+pY<<4)+4))
	if hM == 0 {
		cM = 1
		goto at
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	IM = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(p0)+4)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(e)+464))
	IO = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(IO)+64))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	if p2 != 0 {
		goto dy
	}
	p3 = 12
dz:
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = IN
	hN = p3
	goto as
a0:
	pY = 0
	pZ = pX
	goto aZ
cW:
	IH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pX = IH
	goto a0
dA:
	hN = pW
	goto as
aU:
	if b7 != 0 {
		goto a1
	}
	em = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[7]))))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(x+em))))
	if hL == pV {
		goto dC
	}
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[3]))))
	IL = int32(*(*uint8)(unsafe.Add(a, uint32(pV)+uint32(_consts[3]))))
	if IK != IL {
		goto a1
	}
dD:
	em = em + 1
	goto dB
cZ:
	if hK != 0 {
		goto c0
	}
	if 0 <= b7 {
		pY = b7
		pZ = hG
		goto aZ
	}
	cM = 1
	goto at
a1:
	pW = 1
	if 0 < b7 {
		b7 = b7 - pW
		hH = hH - 16
		goto cX
	}
	goto dA
dC:
	if hL == 0 {
		pX = hG
		goto a0
	}
	goto dD
dy:
	IP = *(*int32)(unsafe.Add(a, uint32(p2)+40))
	m.StepsLeft = b - 1
	IQ = m.T0[IP].(func(*base.Module, int32, int32, int32) int32)(m, p1, 14, d+528)
	a = m.M
	b = m.StepsLeft
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	p3 = IQ
	goto dz
dt:
	if cM == 12 {
		goto dk
	}
	goto dq
du:
	IV = *(*int32)(unsafe.Add(a, uint32(g)+116))
	IW = *(*int32)(unsafe.Add(a, uint32(d)+528))
	m.StepsLeft = b - 1
	IX = Fn12365(m, IV, IW, -1, -1)
	a = m.M
	b = m.StepsLeft
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	goto dv
dw:
	I2 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	I3 = m.T0[I2].(func(*base.Module, int32) int32)(m, hO)
	a = m.M
	b = m.StepsLeft
	I4 = m.ExcPending
	if I4 != 0 {
		goto a
	}
	I5 = 57636660
	I6 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = I6 - I3
	I7 = 57636696
	I8 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = I8 - 1
	goto dx
dr:
	*(*int32)(unsafe.Add(a, uint32(d))) = p4
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8527715, d)
	a = m.M
	b = m.StepsLeft
	Jb = m.ExcPending
	if Jb != 0 {
		goto a
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(d)+528))
	m.StepsLeft = b - 1
	Fn12238(m, Jc)
	a = m.M
	b = m.StepsLeft
	Jd = m.ExcPending
	if Jd != 0 {
		goto a
	}
	goto ds
C:
	m.StepsLeft = b - 1
	afc = Fn12841(m, g, 170)
	a = m.M
	b = m.StepsLeft
	afd = m.ExcPending
	if afd != 0 {
		goto a
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if afe == 0 {
		goto a2
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Ff <= 0 {
		goto a2
	}
	aff = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hj = aff + 4
	Fg = Ff + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = *(*int32)(unsafe.Add(a, uint32(hj)))
	if pj != 0 {
		goto dF
	}
dG:
	Fl = 1
	Fm = Fg - Fl
	if uint32(Fl) < uint32(Fm) {
		hj = hj + 16
		Fg = Fm
		goto dE
	}
a2:
	j = d
	i = e
	k = c
	l = h
	goto b
dH:
	if c == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	EF = 0
	EG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if EF < EG {
		goto dI
	}
dJ:
	pc = 0
dK:
	if pc != 0 {
		bz = pc
		goto a3
	}
	m.StepsLeft = b - 1
	pd = Fn12412(m, l0, 2, c, x)
	a = m.M
	b = m.StepsLeft
	aeR = m.ExcPending
	if aeR != 0 {
		goto a
	}
	if pd == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	aeS = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+28)))
	if aeS&128 == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(pd)+8))
	if E4 == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	hi = E4
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeT = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+55)))
	if aeT&3 == 2 {
		bz = hi
		goto a3
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(hi)+20))
	if E5 != 0 {
		hi = E5
		goto dL
	}
	j = d
	i = e
	k = c
	l = h
	goto b
dM:
	if c == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	m.StepsLeft = b - 1
	oZ = Fn12424(m, e, c, x)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(oZ)+60))
	if Ey == 0 {
		goto dN
	}
	aew = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Ez = -1
	o0 = aew + 12
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EA = Ez + 1
	aex = *(*int32)(unsafe.Add(a, uint32(o0)))
	if Ey != aex {
		Ez = EA
		o0 = o0 + 16
		goto dO
	}
	EB = EA
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 5
	m.StepsLeft = b - 1
	Fn12843(m, l0, EB)
	a = m.M
	b = m.StepsLeft
	aey = m.ExcPending
	if aey != 0 {
		goto a
	}
	EC = *(*int32)(unsafe.Add(a, uint32(oZ)+8))
	if EC == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	o1 = 0
	cI = EC
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aez = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+55)))
	aeA = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+54)))
	aeB = *(*int32)(unsafe.Add(a, uint32(cI)))
	aeC = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	ED = 0
	*(*int32)(unsafe.Add(a, uint32(d+160))) = base.B2i32(aeC != ED)
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aeB
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = base.B2i32(aeA != ED)
	aeD = *(*int32)(unsafe.Add(a, uint32(aez&3<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aeD
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o1
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8632690, d+144)
	a = m.M
	b = m.StepsLeft
	aeE = m.ExcPending
	if aeE != 0 {
		goto a
	}
	EE = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if EE != 0 {
		o1 = o1 + 1
		cI = EE
		goto dQ
	}
	j = d
	i = e
	k = c
	l = h
	goto b
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	Es = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Es <= 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	oU = 0
	Et = Es
	oV = 4
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Eu = aeo + oV
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	if Ev != 0 {
		goto dT
	}
	oY = Et
dU:
	Ex = oU + 1
	if Ex < oY {
		oU = Ex
		Et = oY
		oV = oV + 16
		goto dS
	}
	r = d
	o = e
	s = c
	p = h
	goto c
dV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	Eq = *(*int32)(unsafe.Add(a, uint32(e)+448))
	if Eq == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	oS = 0
	oT = Eq
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ael = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	aem = *(*int32)(unsafe.Add(a, uint32(ael)))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aem
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = oS
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8497275, d+192)
	a = m.M
	b = m.StepsLeft
	aen = m.ExcPending
	if aen != 0 {
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(oT)))
	if Er != 0 {
		oS = oS + 1
		oT = Er
		goto dW
	}
	r = d
	o = e
	s = c
	p = h
	goto c
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	ad5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	he = int32(uint32(ad5)>>5) & 1
	if he != 0 {
		goto dY
	}
	D9 = 3934208
dZ:
	oN = y
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(oN<<2)+uint32(_consts[12])))
	if Ea != 0 {
		goto d1
	}
d2:
	Eh = oN + 1
	if Eh != 23 {
		oN = Eh
		goto d0
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(e)+432))
	if Ei == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	oQ = Ei
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(oQ)+8))
	aed = m.G0
	a8 = aed - 32
	m.G0 = a8
	if Ej != 0 {
		goto d4
	}
d5:
	m.G0 = a8 + 32
	Ep = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if Ep != 0 {
		oQ = Ep
		goto d3
	}
	r = d
	o = e
	s = c
	p = h
	goto c
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	D7 = *(*int32)(unsafe.Add(a, uint32(e)+404))
	if D7 == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	oM = D7
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad2 = *(*int32)(unsafe.Add(a, uint32(oM)+8))
	ad3 = *(*int32)(unsafe.Add(a, uint32(ad2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = ad3
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8527735, d+240)
	a = m.M
	b = m.StepsLeft
	ad4 = m.ExcPending
	if ad4 != 0 {
		goto a
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(oM)))
	if D8 != 0 {
		oM = D8
		goto d7
	}
	r = d
	o = e
	s = c
	p = h
	goto c
d8:
	oL = -1008
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = ad0
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8527735, d+256)
	a = m.M
	b = m.StepsLeft
	ad1 = m.ExcPending
	if ad1 != 0 {
		goto a
	}
	D6 = oL + 16
	if D6 != 0 {
		oL = D6
		goto d9
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ea:
	if c == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	m.StepsLeft = b - 1
	dZ = Fn12424(m, e, c, x)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	adK = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+43)))
	if adK != 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	DU = *(*int32)(unsafe.Add(a, uint32(dZ)+48))
	if DU == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	DV = *(*int32)(unsafe.Add(a, uint32(dZ)+60))
	if DV == 0 {
		goto eb
	}
	adL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	oI = adL + 12
	DW = -1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DX = DW + 1
	adM = *(*int32)(unsafe.Add(a, uint32(oI)))
	if DV != adM {
		oI = oI + 16
		DW = DX
		goto ec
	}
	DY = DX
ed:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8
	m.StepsLeft = b - 1
	Fn12843(m, l0, DY)
	a = m.M
	b = m.StepsLeft
	adN = m.ExcPending
	if adN != 0 {
		goto a
	}
	bw = DU
	oJ = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adO = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if 0 < adO {
		goto ef
	}
eg:
	D5 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if D5 != 0 {
		bw = D5
		oJ = oJ + 1
		goto ee
	}
	j = d
	i = e
	k = c
	l = h
	goto b
eh:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b6 = g7 + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b6
	ach = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aci = *(*int32)(unsafe.Add(a, uint32(ach+u<<4)+12))
	Dp = *(*int32)(unsafe.Add(a, uint32(aci)+16))
	if Dp == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	ot = g7 + 1
	Dq = x
	g8 = Dp
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto ei
	}
	acl = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	acm = *(*int32)(unsafe.Add(a, uint32(g8)))
	E = acl
	dU = acm
ej:
	if E == 0 {
		goto a5
	}
	acn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+43)))
	if acn != 0 {
		goto a5
	}
	aco = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if aco != 0 {
		goto ek
	}
a5:
	if dU == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	g8 = dU
	goto a4
el:
	if c == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	Dd = 0
	abX = m.G0
	dQ = abX - 16
	m.G0 = dQ
	abY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((abY-58)&255) {
		goto em
	}
	m.StepsLeft = b - 1
	ab1 = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	op = ab1 & 1073741823
	cH = Dd
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab2 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[14]))))
	if op != ab2 {
		goto au
	}
	if op == 0 {
		goto a6
	}
	ab3 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[15]))))
	g5 = c
	oq = ab3 + 11135072
	Df = op + 1
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(oq))))
	if Dg != 0 {
		goto ep
	}
	ab5 = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	ab6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab5)+uint32(_consts[3]))))
	Dk = 0
	Dl = ab6
eq:
	if Dk != Dl {
		goto au
	}
a6:
	if 4294967293 < uint32(cH|-8) {
		goto au
	}
	ab7 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[16]))))
	dR = ab7
a7:
	m.G0 = dQ + 16
	ab8 = base.B2i32(dR&255 != 0)
	if dR&255 != 0 {
		goto er
	}
	or = 11112804
es:
	dS = 0
	m.StepsLeft = b - 1
	ab9 = Fn12465(m, e, 8714132, 2, 1, or, 7900, dS, dS, dS, dS, dS)
	a = m.M
	b = m.StepsLeft
	aca = m.ExcPending
	if aca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Dn = Fn12466(m, e, 8714132, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	acb = m.ExcPending
	if acb != 0 {
		goto a
	}
	if dR&255 != 0 {
		goto et
	}
	os = 4
eu:
	acc = *(*int32)(unsafe.Add(a, uint32(Dn)+4))
	*(*int32)(unsafe.Add(a, uint32(Dn)+4)) = os | acc&-2097157
	dT = 0
	m.StepsLeft = b - 1
	acd = Fn12465(m, e, 8714132, 3, 1, or, 7900, dT, dT, dT, dT, dT)
	a = m.M
	b = m.StepsLeft
	ace = m.ExcPending
	if ace != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Do = Fn12466(m, e, 8714132, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
	acf = m.ExcPending
	if acf != 0 {
		goto a
	}
	acg = *(*int32)(unsafe.Add(a, uint32(Do)+4))
	*(*int32)(unsafe.Add(a, uint32(Do)+4)) = acg&-2097157 | os
	j = d
	i = e
	k = c
	l = h
	goto b
ev:
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	zh = 100
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = zh
	zi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if zi != 0 {
		goto ew
	}
	ge = -1
ex:
	if c == 0 {
		mN = zh
		gi = y
		goto a8
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	mA = 0
	ec = 0
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gf == 45 {
		goto ey
	}
	switch gf - 43 {
	case 0:
		goto ez
	default:
		mJ = aY
		gh = gf
		HX = ec
	case 5:
		goto eA
	}
eB:
	if uint32((gh-58)&255) < 246 {
		cq = mA
		goto J
	}
	if gh&255 == 48 {
		goto eC
	}
	ai = mJ
	mL = gh
eD:
	if 10 <= uint32((mL-48)&255) {
		S = ec
		goto e
	}
	HY = base.I64_extend_i32_u(mL) & 15
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if 9 < uint32((zC-48)&255) {
		S = HY
		goto e
	}
	HZ = HY*10 + base.I64_extend_i32_u(zC)&15
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	if 9 < uint32((zD-48)&255) {
		S = HZ
		goto e
	}
	H0 = HZ*10 + base.I64_extend_i32_u(zD)&15
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	if 9 < uint32((zE-48)&255) {
		S = H0
		goto e
	}
	H1 = H0*10 + base.I64_extend_i32_u(zE)&15
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if 9 < uint32((zF-48)&255) {
		S = H1
		goto e
	}
	H2 = H1*10 + base.I64_extend_i32_u(zF)&15
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+5)))
	if 9 < uint32((zG-48)&255) {
		S = H2
		goto e
	}
	H3 = H2*10 + base.I64_extend_i32_u(zG)&15
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+6)))
	if 9 < uint32((zH-48)&255) {
		S = H3
		goto e
	}
	H4 = H3*10 + base.I64_extend_i32_u(zH)&15
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+7)))
	if 9 < uint32((zI-48)&255) {
		S = H4
		goto e
	}
	H5 = H4*10 + base.I64_extend_i32_u(zI)&15
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if 9 < uint32((zJ-48)&255) {
		S = H5
		goto e
	}
	H6 = H5*10 + base.I64_extend_i32_u(zJ)&15
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if 9 < uint32((zK-48)&255) {
		S = H6
		goto e
	}
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+10)))
	if uint32((T2-48)&255) < 10 {
		cq = mA
		goto J
	}
	S = H6*10 + base.I64_extend_i32_u(zK)&15
e:
	if 2147483647 < S+HX {
		cq = mA
		goto J
	}
	if gf == 45 {
		goto eE
	}
	H7 = S
eF:
	zL = base.I32_wrap_i64(H7)
eG:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = zL
	cq = 1
J:
	if cq != 0 {
		goto eH
	}
	zN = 0
	if zN <= ge {
		goto eI
	}
	zO = 0
eJ:
	m.StepsLeft = b - 1
	T5 = Fn12412(m, l0, zN, c, zO)
	a = m.M
	b = m.StepsLeft
	T6 = m.ExcPending
	if T6 != 0 {
		goto a
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(d)+520))
	mN = T7
	gi = T5
a8:
	zP = 1
	m.StepsLeft = b - 1
	T8 = Fn12703(m, g, 72, mN-zP, zP)
	a = m.M
	b = m.StepsLeft
	T9 = m.ExcPending
	if T9 != 0 {
		goto a
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Ua <= 0 {
		cF = g
		g4 = d
		om = e
		on = c
		oo = h
		goto a9
	}
	zQ = base.B2i32(TM&223 == 81)
	B = l0
	q = g
	aB = d
	W = e
	bm = c
	C = gi
	aC = base.B2i32(gi != 0)
	bn = h
	aj = y
	bo = ge
	bM = l0 + 132
	bN = zQ
	bp = zi
	bO = zQ
	bP = e + 396
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != bo {
		goto eL
	}
	zR = 0
eM:
	if zR != 0 {
		bW = B
		br = q
		bs = aB
		a7 = W
		bt = bm
		bX = C
		bY = aC
		bu = bn
		bZ = aj
		b0 = bo
		b1 = bM
		b2 = bN
		b3 = bp
		b4 = bO
		b5 = bP
		goto D
	}
	m.StepsLeft = b - 1
	Fn12843(m, B, aj)
	a = m.M
	b = m.StepsLeft
	Ub = m.ExcPending
	if Ub != 0 {
		goto a
	}
	Uc = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	Ud = Uc & 65407
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(Ud)
	zS = aj << 4
	Ue = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(zS+Ue)+12))
	zT = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if zT == 0 {
		bW = B
		br = q
		bs = aB
		a7 = W
		bt = bm
		bX = C
		bY = aC
		bu = bn
		bZ = aj
		b0 = bo
		b1 = bM
		b2 = bN
		b3 = bp
		b4 = bO
		b5 = bP
		goto D
	}
	gj = 0
	mO = zT
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(mO)+8))
	if C != 0 {
		goto eO
	}
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+30)))
	if Uf&2 != 0 {
		cr = gj
		goto av
	}
eP:
	Ug = *(*int32)(unsafe.Add(a, uint32(gk)+28))
	zU = int32(uint32(Ug^-1)>>7)&1 + gj
	zV = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if zV == 0 {
		cr = zU
		goto av
	}
	zW = zV
	zX = zU
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zY = zX + 1
	zZ = *(*int32)(unsafe.Add(a, uint32(zW)+20))
	if zZ != 0 {
		zW = zZ
		zX = zY
		goto eQ
	}
	cr = zY
av:
	z0 = *(*int32)(unsafe.Add(a, uint32(mO)))
	if z0 != 0 {
		gj = cr
		mO = z0
		goto eN
	}
	if cr == 0 {
		bW = B
		br = q
		bs = aB
		a7 = W
		bt = bm
		bX = C
		bY = aC
		bu = bn
		bZ = aj
		b0 = bo
		b1 = bM
		b2 = bN
		b3 = bp
		b4 = bO
		b5 = bP
		goto D
	}
	m.StepsLeft = b - 1
	cs = Fn12251(m, W, base.I64_extend_i32_u((cr+aC)<<2+4))
	a = m.M
	b = m.StepsLeft
	Uh = m.ExcPending
	if Uh != 0 {
		goto a
	}
	if cs == 0 {
		cF = q
		g4 = aB
		om = W
		on = bm
		oo = bn
		goto a9
	}
	if C != 0 {
		goto eR
	}
	mP = 0
eS:
	z1 = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if z1 != 0 {
		goto eT
	}
	gm = mP
eU:
	*(*int32)(unsafe.Add(a, uint32(cs))) = gm
	mT = gm + 8
	Um = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if Um < mT {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	Un = Fn12704(m, q, 76, 0, 8, mT)
	a = m.M
	b = m.StepsLeft
	Uo = m.ExcPending
	if Uo != 0 {
		goto a
	}
	z8 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = z8
	*(*uint8)(unsafe.Add(a, uint32(B)+19)) = uint8(z8)
	m.StepsLeft = b - 1
	Up = Fn12834(m, q, 159, 1, gm, 8, cs, -13)
	a = m.M
	b = m.StepsLeft
	Uq = m.ExcPending
	if Uq != 0 {
		goto a
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if 0 < z9 {
		goto eX
	}
eY:
	m.StepsLeft = b - 1
	Us = Fn12842(m, q, 51, 2)
	a = m.M
	b = m.StepsLeft
	Ut = m.ExcPending
	if Ut != 0 {
		goto a
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu+zS)))
	*(*int32)(unsafe.Add(a, uint32(aB)+432)) = Uv
	Aa = 0
	m.StepsLeft = b - 1
	Uw = Fn12414(m, W, 9071220, aB+432)
	a = m.M
	b = m.StepsLeft
	Ux = m.ExcPending
	if Ux != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Uy = Fn12834(m, q, 118, Aa, 3, Aa, Uw, -7)
	a = m.M
	b = m.StepsLeft
	Uz = m.ExcPending
	if Uz != 0 {
		goto a
	}
	Ab = 3
	m.StepsLeft = b - 1
	UA = Fn12704(m, q, 112, 2, Ab, Ab)
	a = m.M
	b = m.StepsLeft
	UB = m.ExcPending
	if UB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	UC = Fn12980(m, q, 0, -1)
	a = m.M
	b = m.StepsLeft
	UD = m.ExcPending
	if UD != 0 {
		goto a
	}
	UE = *(*int32)(unsafe.Add(a, uint32(q)+108))
	UF = *(*int32)(unsafe.Add(a, uint32(q)))
	UG = int32(*(*uint8)(unsafe.Add(a, uint32(UF)+83)))
	if UG != 0 {
		goto eZ
	}
	UH = *(*int32)(unsafe.Add(a, uint32(q)+104))
	Ac = UH + Us*20
e0:
	*(*int32)(unsafe.Add(a, uint32(Ac)+8)) = UE
	m.StepsLeft = b - 1
	Fn12979(m, q, 2, 9028011)
	a = m.M
	b = m.StepsLeft
	UI = m.ExcPending
	if UI != 0 {
		goto a
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if Ad == 0 {
		bW = B
		br = q
		bs = aB
		a7 = W
		bt = bm
		bX = C
		bY = aC
		bu = bn
		bZ = aj
		b0 = bo
		b1 = bM
		b2 = bN
		b3 = bp
		b4 = bO
		b5 = bP
		goto D
	}
	bq = aC
	mU = Ad
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	if C != 0 {
		goto e2
	}
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+30)))
	if UJ&2 != 0 {
		dn = bq
		goto X
	}
e3:
	UK = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+28)))
	if UK&128 == 0 {
		goto e4
	}
	mV = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if mV == 0 {
		dn = bq
		goto X
	}
	mW = mV
	mX = bq
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UM = int32(*(*uint16)(unsafe.Add(a, uint32(mW)+55)))
	if UM&3 != 2 {
		goto e6
	}
	Ag = mX
e7:
	Ah = Ag
	mY = mV
	mZ = bq
e8:
	if mY == 0 {
		goto e9
	}
	Ai = Ah + 8
	m0 = mZ
	gn = mY
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UN = *(*int32)(unsafe.Add(a, uint32(gn)+36))
	if UN == 0 {
		goto fb
	}
fc:
	Ap = m0 + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(gn)+20))
	if Aq != 0 {
		m0 = Ap
		gn = Aq
		goto fa
	}
	dn = Ap
X:
	Ar = *(*int32)(unsafe.Add(a, uint32(mU)))
	if Ar != 0 {
		bq = dn
		mU = Ar
		goto e1
	}
	As = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if As == 0 {
		bW = B
		br = q
		bs = aB
		a7 = W
		bt = bm
		bX = C
		bY = aC
		bu = bn
		bZ = aj
		b0 = bo
		b1 = bM
		b2 = bN
		b3 = bp
		b4 = bO
		b5 = bP
		goto D
	}
	n = B
	f = q
	v = aB
	z = W
	gr = bm
	do = aC
	ct = C
	gs = aC
	gt = bn
	gu = aj
	gv = dh
	gw = bo
	m5 = As
	cu = bM
	cv = bN
	gx = bp
	gy = bO
	gz = bP
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	if ct != 0 {
		goto fe
	}
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+30)))
	if Vc&2 != 0 {
		cC = n
		Y = f
		dH = v
		dI = z
		dJ = gr
		od = do
		bV = ct
		dK = gs
		dL = gt
		cD = gu
		g2 = gv
		dM = gw
		dN = cu
		dO = cv
		dP = gx
		cE = gy
		a6 = gz
		goto ba
	}
ff:
	Vd = *(*int32)(unsafe.Add(a, uint32(t)+28))
	At = Vd & 128
	Au = 0
	Av = base.B2i32(int32(uint32(At)>>7) == Au)
	Aw = Av + do
	Ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Ax == Au {
		goto fg
	}
	m6 = Ax
	Ay = Aw
	Az = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AA = Ay + 1
	Ve = *(*int32)(unsafe.Add(a, uint32(m6)+36))
	AB = Az + base.B2i32(Ve != 0)
	AC = *(*int32)(unsafe.Add(a, uint32(m6)+20))
	if AC != 0 {
		m6 = AC
		Ay = AA
		Az = AB
		goto fh
	}
	AD = AA
	ak = AB
fi:
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+43)))
	if Vf != 0 {
		goto E
	}
	dp = t + 8
	m7 = 0
	if At != 0 {
		goto fj
	}
	al = m7
	bQ = m7
fk:
	AM = 0
	m.StepsLeft = b - 1
	Vm = Fn12945(m, n, t, 113, AM, 1, AM, v+516, v+512)
	a = m.M
	b = m.StepsLeft
	Vn = m.ExcPending
	if Vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Vo = Fn12703(m, f, 72, 0, 7)
	a = m.M
	b = m.StepsLeft
	Vp = m.ExcPending
	if Vp != 0 {
		goto a
	}
	AN = 0
	if cv|base.B2i32(ak == AN) == AN {
		goto fl
	}
	cx = m7
fm:
	D = *(*int32)(unsafe.Add(a, uint32(v)+516))
	m.StepsLeft = b - 1
	Vw = Fn12703(m, f, 35, D, 0)
	a = m.M
	b = m.StepsLeft
	Vx = m.ExcPending
	if Vx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	AY = Fn12703(m, f, 87, 7, 1)
	a = m.M
	b = m.StepsLeft
	Vy = m.ExcPending
	if Vy != 0 {
		goto a
	}
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if Vz&128 == 0 {
		goto fn
	}
	AZ = dp
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = *(*int32)(unsafe.Add(a, uint32(AZ)))
	VB = int32(*(*uint16)(unsafe.Add(a, uint32(na)+55)))
	if VB&3 != 2 {
		AZ = na + 20
		goto fo
	}
	VC = int32(*(*uint16)(unsafe.Add(a, uint32(na)+52)))
	A0 = VC
fp:
	nb = A0 - 1
	m.StepsLeft = b - 1
	VD = Fn12704(m, f, 95, D, nb, 3)
	a = m.M
	b = m.StepsLeft
	VE = m.ExcPending
	if VE != 0 {
		goto a
	}
	VF = *(*int32)(unsafe.Add(a, uint32(f)))
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(VF)+83)))
	if VG == 0 {
		goto fq
	}
	dt = 57637072
fr:
	VJ = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if VJ != 3 {
		goto bb
	}
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if VK != 95 {
		goto bb
	}
	VL = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+2)))
	VM = VL | 128
	*(*uint16)(unsafe.Add(a, uint32(dt)+2)) = uint16(VM)
bb:
	if al == 0 {
		goto bc
	}
	VN = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	m.StepsLeft = b - 1
	VO = Fn12431(m, f, 41, D, 0, bQ, VN)
	a = m.M
	b = m.StepsLeft
	VP = m.ExcPending
	if VP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	VQ = Fn12842(m, f, 51, bQ)
	a = m.M
	b = m.StepsLeft
	VR = m.ExcPending
	if VR != 0 {
		goto a
	}
	VS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(v)+416)) = VS
	A2 = 0
	m.StepsLeft = b - 1
	VT = Fn12414(m, z, 8518973, v+416)
	a = m.M
	b = m.StepsLeft
	VU = m.ExcPending
	if VU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	VV = Fn12834(m, f, 118, A2, 3, A2, VT, -7)
	a = m.M
	b = m.StepsLeft
	VW = m.ExcPending
	if VW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	VX = Fn12980(m, f, D, nb)
	a = m.M
	b = m.StepsLeft
	VY = m.ExcPending
	if VY != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	VZ = *(*int32)(unsafe.Add(a, uint32(f)))
	V0 = int32(*(*uint8)(unsafe.Add(a, uint32(VZ)+83)))
	if V0 != 0 {
		goto fs
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	A3 = 20
	A4 = V1 + VO*A3
	*(*int32)(unsafe.Add(a, uint32(A4)+8)) = nc
	A5 = A4 + A3
ft:
	*(*int32)(unsafe.Add(a, uint32(A5)+8)) = nc
	V2 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	if V2 == 0 {
		goto bc
	}
	A6 = 0
	nd = A6
	ne = A6
	nf = 8
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A7 = nd + bQ
	V3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	A8 = int32(*(*int16)(unsafe.Add(a, uint32(V3+ne))))
	if A8 == -2 {
		goto fv
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Wb = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	Fn12944(m, Wa, Wb, D, A8, A7)
	a = m.M
	b = m.StepsLeft
	Wc = m.ExcPending
	if Wc != 0 {
		goto a
	}
fw:
	Bb = nd + 1
	Wd = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	if uint32(Bb) < uint32(Wd) {
		nd = Bb
		ne = ne + 2
		nf = nf + 16
		goto fu
	}
bc:
	We = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if 0 < We {
		goto fx
	}
fy:
	BO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if BO == 0 {
		goto aw
	}
	XZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+33)))
	if XZ&2 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	dw = Fn12875(m, z, BO, 0)
	a = m.M
	b = m.StepsLeft
	X0 = m.ExcPending
	if X0 != 0 {
		goto a
	}
	X1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	if X1 == 0 {
		goto fz
	}
	if dw == 0 {
		goto aw
	}
fA:
	m.StepsLeft = b - 1
	Fn12436(m, z, dw)
	a = m.M
	b = m.StepsLeft
	Yf = m.ExcPending
	if Yf != 0 {
		goto a
	}
aw:
	if cv != 0 {
		goto bd
	}
	BV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if BV == 0 {
		goto bd
	}
	nE = 0
	nF = -1
	w = BV
	nG = nE
	dx = nE
	nH = nE
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BW = *(*int32)(unsafe.Add(a, uint32(n)+64))
	bU = BW - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bU
	if w != al {
		goto fC
	}
	Cy = nF
	Cz = nG
	CA = dx
fD:
	CB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if CB != 0 {
		nF = Cy
		w = CB
		nG = Cz
		dx = CA
		nH = nH + 1
		goto fB
	}
bd:
	m.StepsLeft = b - 1
	aaO = Fn12703(m, f, 39, D, AY)
	a = m.M
	b = m.StepsLeft
	aaP = m.ExcPending
	if aaP != 0 {
		goto a
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aaR = *(*int32)(unsafe.Add(a, uint32(f)))
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(aaR)+83)))
	if aaS != 0 {
		goto fE
	}
	aaT = *(*int32)(unsafe.Add(a, uint32(f)+104))
	CC = 20
	CD = aaT + AY*CC - CC
fF:
	*(*int32)(unsafe.Add(a, uint32(CD)+8)) = aaQ
	if cx == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 2, 9028011)
	a = m.M
	b = m.StepsLeft
	aaU = m.ExcPending
	if aaU != 0 {
		goto a
	}
	CE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if CE != 0 {
		goto fG
	}
fH:
	if ak == 1 {
		goto fI
	}
	abl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ak <= abl {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = cx
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ak
Y:
	if al == 0 {
		goto E
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	if ob == 1 {
		goto fJ
	}
	abn = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ob <= abn {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bQ
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ob
E:
	cC = n
	Y = f
	dH = v
	dI = z
	dJ = gr
	od = AD
	bV = ct
	dK = gs
	dL = gt
	cD = gu
	g2 = gv
	dM = gw
	dN = cu
	dO = cv
	dP = gx
	cE = gy
	a6 = gz
ba:
	CN = *(*int32)(unsafe.Add(a, uint32(m5)))
	if CN != 0 {
		n = cC
		f = Y
		v = dH
		z = dI
		gr = dJ
		do = od
		ct = bV
		gs = dK
		gt = dL
		gu = cD
		gv = g2
		gw = dM
		m5 = CN
		cu = dN
		cv = dO
		gx = dP
		gy = cE
		gz = a6
		goto fd
	}
	CO = *(*int32)(unsafe.Add(a, uint32(g2)+16))
	if CO == 0 {
		bW = cC
		br = Y
		bs = dH
		a7 = dI
		bt = dJ
		bX = bV
		bY = dK
		bu = dL
		bZ = cD
		b0 = dM
		b1 = dN
		b2 = dO
		b3 = dP
		b4 = cE
		b5 = a6
		goto D
	}
	oe = CO
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(oe)+8))
	if bV != 0 {
		goto fL
	}
	abo = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+30)))
	if abo&2 != 0 {
		goto o
	}
fM:
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+43)))
	if abp != 1 {
		goto o
	}
	abq = int32(*(*int16)(unsafe.Add(a, uint32(aE)+34)))
	if abq <= 0 {
		goto fN
	}
fO:
	m.StepsLeft = b - 1
	abA = Fn12869(m, cC, aE)
	a = m.M
	b = m.StepsLeft
	abB = m.ExcPending
	if abB != 0 {
		goto a
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if C6 == 0 {
		goto o
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+8))
	if C7 == 0 {
		goto o
	}
	ol = *(*int32)(unsafe.Add(a, uint32(C7)))
	if ol == 0 {
		goto o
	}
	abC = *(*int32)(unsafe.Add(a, uint32(ol)))
	if abC < 4 {
		goto o
	}
	abD = *(*int32)(unsafe.Add(a, uint32(ol)+96))
	if abD == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	abE = Fn12704(m, Y, 178, cD, 3, cE)
	a = m.M
	b = m.StepsLeft
	abF = m.ExcPending
	if abF != 0 {
		goto a
	}
	abG = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = abG + 1
	m.StepsLeft = b - 1
	Fn12953(m, Y, aE, -15)
	a = m.M
	b = m.StepsLeft
	abH = m.ExcPending
	if abH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	abI = Fn12842(m, Y, 51, 3)
	a = m.M
	b = m.StepsLeft
	abJ = m.ExcPending
	if abJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	abK = Fn12980(m, Y, 0, -1)
	a = m.M
	b = m.StepsLeft
	abL = m.ExcPending
	if abL != 0 {
		goto a
	}
	abM = *(*int32)(unsafe.Add(a, uint32(Y)))
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(abM)+83)))
	if abN != 0 {
		goto fP
	}
	abO = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	C8 = abO + abI*20
fQ:
	abP = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	*(*int32)(unsafe.Add(a, uint32(C8)+8)) = abP
o:
	C9 = *(*int32)(unsafe.Add(a, uint32(oe)))
	if C9 != 0 {
		oe = C9
		goto fK
	}
	bW = cC
	br = Y
	bs = dH
	a7 = dI
	bt = dJ
	bX = bV
	bY = dK
	bu = dL
	bZ = cD
	b0 = dM
	b1 = dN
	b2 = dO
	b3 = dP
	b4 = cE
	b5 = a6
D:
	Da = bZ + 1
	abQ = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if Da < abQ {
		B = bW
		q = br
		aB = bs
		W = a7
		bm = bt
		C = bX
		aC = bY
		bn = bu
		aj = Da
		bo = b0
		bM = b1
		bN = b2
		bp = b3
		bO = b4
		bP = b5
		goto eK
	}
	cF = br
	g4 = bs
	om = a7
	on = bt
	oo = bu
a9:
	m.StepsLeft = b - 1
	cG = Fn12432(m, cF, 7, 11134944)
	a = m.M
	b = m.StepsLeft
	abR = m.ExcPending
	if abR != 0 {
		goto a
	}
	if cG != 0 {
		goto fR
	}
fS:
	abT = *(*int32)(unsafe.Add(a, uint32(cF)+108))
	abU = *(*int32)(unsafe.Add(a, uint32(cF)))
	abV = int32(*(*uint8)(unsafe.Add(a, uint32(abU)+83)))
	if abV != 0 {
		goto fT
	}
	abW = *(*int32)(unsafe.Add(a, uint32(cF)+104))
	Dc = abW
fU:
	*(*int32)(unsafe.Add(a, uint32(Dc)+12)) = abT - 2
	j = g4
	i = om
	k = on
	l = oo
	goto b
fV:
	if c == 0 {
		goto fW
	}
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Tl&64 != 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	f3 = 0
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(f3+c))))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[17]))))
	if mp == yT {
		goto fY
	}
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(mp)+uint32(_consts[3]))))
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(yT)+uint32(_consts[3]))))
	if Tm == Tn {
		goto be
	}
	f4 = 0
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(f4+c))))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[18]))))
	if mq != yU {
		goto f0
	}
	if mq != 0 {
		goto bf
	}
	bl = 11134984
z:
	TD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+12))
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if y1 != 0 {
		goto f1
	}
	gb = 2
f2:
	*(*uint8)(unsafe.Add(a, uint32(TE)+77)) = uint8(gb)
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(gb)
	y2 = *(*int32)(unsafe.Add(a, uint32(e)+452))
	if y2 != 0 {
		goto f3
	}
	y4 = e + 444
	y5 = e + 448
f4:
	y6 = 57637052
	y7 = *(*int32)(unsafe.Add(a, uint32(y4)))
	if y7 == 0 {
		my = y6
		goto ax
	}
	y8 = y5
	y9 = y7
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(y8)))
	TH = *(*int32)(unsafe.Add(a, uint32(gc)+16))
	if TH != -1458796171 {
		goto bg
	}
	TI = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	gd = 0
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(gd+TI))))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[19]))))
	if mx == za {
		goto f7
	}
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+uint32(_consts[3]))))
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(za)+uint32(_consts[3]))))
	if TJ != TK {
		goto bg
	}
f8:
	gd = gd + 1
	goto f6
f9:
	yl = 1
	ym = yl << (uint(u) % 32)
	SN = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = int32(int64(ym) | int64(SN))
	mb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	if u == yl {
		goto bh
	}
	SO = *(*int32)(unsafe.Add(a, uint32(g)))
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+16))
	SQ = *(*int32)(unsafe.Add(a, uint32(SP+u<<4)+4))
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(SQ)+9)))
	if SR == 0 {
		goto bh
	}
	SS = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = int32(int64(SS) | int64(ym))
bh:
	if c == 0 {
		goto bi
	}
	switch cN - 13 {
	case 0, 8:
		goto bi
	default:
	}
	m.StepsLeft = b - 1
	cp = Fn12432(m, g, 2, 11135048)
	a = m.M
	b = m.StepsLeft
	ST = m.ExcPending
	if ST != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+28)) = mb
	*(*int32)(unsafe.Add(a, uint32(cp)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	eb = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f0 == 45 {
		goto ga
	}
	switch f0 - 43 {
	case 0:
		goto gb
	default:
		mk = c
		f2 = f0
		HM = eb
	case 5:
		goto gc
	}
gd:
	if uint32((f2-58)&255) < 246 {
		goto K
	}
	if f2&255 == 48 {
		goto ge
	}
	ah = mk
	mm = f2
gf:
	if 10 <= uint32((mm-48)&255) {
		R = eb
		goto f
	}
	HN = base.I64_extend_i32_u(mm) & 15
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if 9 < uint32((yE-48)&255) {
		R = HN
		goto f
	}
	HO = HN*10 + base.I64_extend_i32_u(yE)&15
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if 9 < uint32((yF-48)&255) {
		R = HO
		goto f
	}
	HP = HO*10 + base.I64_extend_i32_u(yF)&15
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	if 9 < uint32((yG-48)&255) {
		R = HP
		goto f
	}
	HQ = HP*10 + base.I64_extend_i32_u(yG)&15
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if 9 < uint32((yH-48)&255) {
		R = HQ
		goto f
	}
	HR = HQ*10 + base.I64_extend_i32_u(yH)&15
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if 9 < uint32((yI-48)&255) {
		R = HR
		goto f
	}
	HS = HR*10 + base.I64_extend_i32_u(yI)&15
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+6)))
	if 9 < uint32((yJ-48)&255) {
		R = HS
		goto f
	}
	HT = HS*10 + base.I64_extend_i32_u(yJ)&15
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+7)))
	if 9 < uint32((yK-48)&255) {
		R = HT
		goto f
	}
	HU = HT*10 + base.I64_extend_i32_u(yK)&15
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if 9 < uint32((yL-48)&255) {
		R = HU
		goto f
	}
	HV = HU*10 + base.I64_extend_i32_u(yL)&15
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if 9 < uint32((yM-48)&255) {
		R = HV
		goto f
	}
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+10)))
	if uint32((S8-48)&255) < 10 {
		goto K
	}
	R = HV*10 + base.I64_extend_i32_u(yM)&15
f:
	if 2147483647 < R+HM {
		goto K
	}
	if f0 == 45 {
		goto gg
	}
	HW = R
gh:
	yN = base.I32_wrap_i64(HW)
gi:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = yN
K:
	S9 = *(*int32)(unsafe.Add(a, uint32(d)+520))
	yO = 1
	*(*uint16)(unsafe.Add(a, uint32(cp)+22)) = uint16(yO)
	*(*int32)(unsafe.Add(a, uint32(cp)+32)) = S9
	if mb != yO {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if Ta&16 == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	Tb = 191
	*(*uint8)(unsafe.Add(a, uint32(cp)+20)) = uint8(Tb)
	r = d
	o = e
	s = c
	p = h
	goto c
gj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	l9 = -164
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SH = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	Fn12979(m, g, 1, SH)
	a = m.M
	b = m.StepsLeft
	SI = m.ExcPending
	if SI != 0 {
		goto a
	}
	yf = 1
	m.StepsLeft = b - 1
	SJ = Fn12703(m, g, 85, yf, yf)
	a = m.M
	b = m.StepsLeft
	SK = m.ExcPending
	if SK != 0 {
		goto a
	}
	yg = l9 + 4
	if yg != 0 {
		l9 = yg
		goto gk
	}
	yh = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if yh < 2 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	yi = *(*int32)(unsafe.Add(a, uint32(g)+104))
	yj = yh - 1
	ma = yi + 20
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if SL != 170 {
		goto gm
	}
	SM = 191
	*(*uint8)(unsafe.Add(a, uint32(yi)+20)) = uint8(SM)
	j = d
	i = e
	k = c
	l = h
	goto b
gn:
	lW = 0
	co = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if Sp == lW {
		goto gp
	}
gq:
	if 0 < co {
		goto gr
	}
gs:
	j = d
	i = e
	k = c
	l = h
	goto b
gt:
	if c == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	ea = 0
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fH == 45 {
		goto gv
	}
	switch fH - 43 {
	case 0:
		goto gw
	default:
		lw = c
		fJ = fH
		HB = ea
	case 5:
		goto gx
	}
gy:
	if uint32((fJ-58)&255) < 246 {
		goto L
	}
	if fJ&255 == 48 {
		goto gz
	}
	ag = lw
	ly = fJ
gA:
	if 10 <= uint32((ly-48)&255) {
		Q = ea
		goto g
	}
	HC = base.I64_extend_i32_u(ly) & 15
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if 9 < uint32((xs-48)&255) {
		Q = HC
		goto g
	}
	HD = HC*10 + base.I64_extend_i32_u(xs)&15
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if 9 < uint32((xt-48)&255) {
		Q = HD
		goto g
	}
	HE = HD*10 + base.I64_extend_i32_u(xt)&15
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	if 9 < uint32((xu-48)&255) {
		Q = HE
		goto g
	}
	HF = HE*10 + base.I64_extend_i32_u(xu)&15
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if 9 < uint32((xv-48)&255) {
		Q = HF
		goto g
	}
	HG = HF*10 + base.I64_extend_i32_u(xv)&15
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	if 9 < uint32((xw-48)&255) {
		Q = HG
		goto g
	}
	HH = HG*10 + base.I64_extend_i32_u(xw)&15
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	if 9 < uint32((xx-48)&255) {
		Q = HH
		goto g
	}
	HI = HH*10 + base.I64_extend_i32_u(xx)&15
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+7)))
	if 9 < uint32((xy-48)&255) {
		Q = HI
		goto g
	}
	HJ = HI*10 + base.I64_extend_i32_u(xy)&15
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if 9 < uint32((xz-48)&255) {
		Q = HJ
		goto g
	}
	HK = HJ*10 + base.I64_extend_i32_u(xz)&15
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if 9 < uint32((xA-48)&255) {
		Q = HK
		goto g
	}
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+10)))
	if uint32((RI-48)&255) < 10 {
		goto L
	}
	Q = HK*10 + base.I64_extend_i32_u(xA)&15
g:
	if 2147483647 < Q+HB {
		goto L
	}
	if fH == 45 {
		goto gB
	}
	HL = Q
gC:
	xB = base.I32_wrap_i64(HL)
gD:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = xB
L:
	fK = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if fK&2 == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	xC = 0
	if fK&16 == xC {
		fL = fK
		lA = y
		lB = y
		fM = xC
		goto bj
	}
	lz = fK
gE:
	RJ = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if uint32(RJ-1) < 1999 {
		fL = lz
		lA = y
		lB = y
		fM = 0
		goto bj
	}
	fL = lz
	lA = 1
	lB = 2
	fM = 2000
bj:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fN + 1
	if x == 0 {
		goto gF
	}
	lC = u
gG:
	if u <= lC {
		goto gH
	}
	lT = y
gI:
	m.StepsLeft = b - 1
	Se = Fn12841(m, g, 170)
	a = m.M
	b = m.StepsLeft
	Sf = m.ExcPending
	if Sf != 0 {
		goto a
	}
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if Sg|(lA^1)|base.B2i32(lT < 101) != 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	xX = base.I32_div_u_s(fM*100, lT)
	Sh = *(*int32)(unsafe.Add(a, uint32(g)))
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(Sh)+83)))
	if Si == 0 {
		goto gJ
	}
	lU = 57637072
gK:
	fS = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if fS <= 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	xY = 100
	if uint32(xX) <= uint32(xY) {
		goto gL
	}
	cn = xX
gM:
	xZ = fS & 3
	x0 = 0
	if 4 <= uint32(fS) {
		goto gN
	}
	x2 = x0
gO:
	x3 = xZ
	fT = lU + x2*20
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if So == 152 {
		goto gQ
	}
gR:
	x4 = x3 - 1
	if x4 != 0 {
		x3 = x4
		fT = fT + 20
		goto gP
	}
	j = d
	i = e
	k = c
	l = h
	goto b
gS:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = wE
	if c == wE {
		goto bk
	}
	lc = 0
	d9 = 0
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fE == 45 {
		goto gT
	}
	switch fE - 43 {
	case 0:
		goto gU
	default:
		ll = c
		fG = fE
		Hq = d9
	case 5:
		goto gV
	}
gW:
	if uint32((fG-58)&255) < 246 {
		cj = lc
		goto M
	}
	if fG&255 == 48 {
		goto gX
	}
	af = ll
	ln = fG
gY:
	if 10 <= uint32((ln-48)&255) {
		P = d9
		goto h
	}
	Hr = base.I64_extend_i32_u(ln) & 15
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if 9 < uint32((wY-48)&255) {
		P = Hr
		goto h
	}
	Hs = Hr*10 + base.I64_extend_i32_u(wY)&15
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if 9 < uint32((wZ-48)&255) {
		P = Hs
		goto h
	}
	Ht = Hs*10 + base.I64_extend_i32_u(wZ)&15
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if 9 < uint32((w0-48)&255) {
		P = Ht
		goto h
	}
	Hu = Ht*10 + base.I64_extend_i32_u(w0)&15
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if 9 < uint32((w1-48)&255) {
		P = Hu
		goto h
	}
	Hv = Hu*10 + base.I64_extend_i32_u(w1)&15
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	if 9 < uint32((w2-48)&255) {
		P = Hv
		goto h
	}
	Hw = Hv*10 + base.I64_extend_i32_u(w2)&15
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+6)))
	if 9 < uint32((w3-48)&255) {
		P = Hw
		goto h
	}
	Hx = Hw*10 + base.I64_extend_i32_u(w3)&15
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+7)))
	if 9 < uint32((w4-48)&255) {
		P = Hx
		goto h
	}
	Hy = Hx*10 + base.I64_extend_i32_u(w4)&15
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if 9 < uint32((w5-48)&255) {
		P = Hy
		goto h
	}
	Hz = Hy*10 + base.I64_extend_i32_u(w5)&15
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if 9 < uint32((w6-48)&255) {
		P = Hz
		goto h
	}
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+10)))
	if uint32((Rr-48)&255) < 10 {
		cj = lc
		goto M
	}
	P = Hz*10 + base.I64_extend_i32_u(w6)&15
h:
	if 2147483647 < P+Hq {
		cj = lc
		goto M
	}
	if fE == 45 {
		goto gZ
	}
	HA = P
g0:
	w7 = base.I32_wrap_i64(HA)
g1:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = w7
	cj = 1
M:
	if cj == 0 {
		goto bk
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = ck
	dd = *(*int32)(unsafe.Add(a, uint32(d)+520))
	Rs = base.B2i32(ck < dd)
	if ck < dd {
		goto g2
	}
	w8 = ck
g3:
	*(*int32)(unsafe.Add(a, uint32(e)+508)) = w8
	if ck < dd {
		goto g4
	}
	w9 = 0
g5:
	*(*int32)(unsafe.Add(a, uint32(e)+460)) = w9
	if ck < dd {
		goto g6
	}
	xa = 0
g7:
	*(*int32)(unsafe.Add(a, uint32(e)+456)) = xa
bk:
	agf = int64(*(*int32)(unsafe.Add(a, uint32(e)+508)))
	m.StepsLeft = b - 1
	Fn12975(m, g, agf)
	a = m.M
	b = m.StepsLeft
	Rt = m.ExcPending
	if Rt != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
g8:
	if c == 0 {
		goto Z
	}
	ww = d + 520
	Hj = 0
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if QY != 48 {
		goto bl
	}
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if QZ|32 != 120 {
		goto bl
	}
	k6 = 1
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = 1
	db = k6 + wx
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+k6+wx))))
	if k7 == 48 {
		k6 = db
		goto g9
	}
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+uint32(_consts[2]))))
	if Q0&8 == 0 {
		goto ha
	}
	k8 = db
	k9 = k7
	Hk = Hj
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = 1
	Hl = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(k9<<(uint(la)%32)))>>7)&9+k9)&15) | Hk<<4
	lb = k8 + la
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(c+k8+la))))
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(wy)+uint32(_consts[2]))))
	if Q1&8 != 0 {
		k8 = lb
		k9 = wy
		Hk = Hl
		goto hb
	}
	wz = lb
	Hm = Hl
	wA = c + lb
hc:
	*(*int64)(unsafe.Add(a, uint32(ww))) = Hm
	if 16 < wz-db {
		wC = 2
		goto bm
	}
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(wA))))
	wD = base.B2i32(Q2 != 0)
hd:
	if wD != 0 {
		goto Z
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	Q6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q6 == 0 {
		goto he
	}
hf:
	if d8 < 0 {
		goto Z
	}
	hu = *(*int64)(unsafe.Add(a, _consts[23]))
	if d8 < hu {
		goto hg
	}
	Hn = hu
hh:
	if d8 == 0 {
		goto hi
	}
	Ho = Hn
hj:
	if 0 < hu {
		goto hk
	}
	hv = d8
hl:
	*(*int64)(unsafe.Add(a, _consts[24])) = hv
	agd = int64(*(*uint32)(unsafe.Add(a, _consts[9])))
	*(*int32)(unsafe.Add(a, _consts[25])) = base.B2i32(hv <= agd) & base.B2i32(0 < hv)
Z:
	Q9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q9 == 0 {
		goto hm
	}
hn:
	age = *(*int64)(unsafe.Add(a, _consts[24]))
	Hp = age
ho:
	m.StepsLeft = b - 1
	Fn12975(m, g, Hp)
	a = m.M
	b = m.StepsLeft
	Rc = m.ExcPending
	if Rc != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
hp:
	if c == 0 {
		goto F
	}
	wo = d + 520
	Hc = 0
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if QG != 48 {
		goto bn
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if QH|32 != 120 {
		goto bn
	}
	k0 = 1
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wp = 1
	da = k0 + wp
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+k0+wp))))
	if k1 == 48 {
		k0 = da
		goto hq
	}
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+uint32(_consts[2]))))
	if QI&8 == 0 {
		goto hr
	}
	k2 = da
	k3 = k1
	Hd = Hc
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = 1
	He = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(k3<<(uint(k4)%32)))>>7)&9+k3)&15) | Hd<<4
	k5 = k2 + k4
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(c+k2+k4))))
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(wq)+uint32(_consts[2]))))
	if QJ&8 != 0 {
		k2 = k5
		k3 = wq
		Hd = He
		goto hs
	}
	wr = k5
	Hf = He
	ws = c + k5
ht:
	*(*int64)(unsafe.Add(a, uint32(wo))) = Hf
	if 16 < wr-da {
		wu = 2
		goto bo
	}
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(ws))))
	wv = base.B2i32(QK != 0)
hu:
	if wv != 0 {
		goto F
	}
	QO = *(*int32)(unsafe.Add(a, _consts[22]))
	if QO == 0 {
		goto hv
	}
hw:
	agb = *(*int64)(unsafe.Add(a, _consts[23]))
	pv = agb
hx:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+520))
	Hg = 0
	if base.B2i32(cK <= Hg)|base.B2i32(base.B2i32(pv == Hg) == 0)&base.B2i32(pv <= cK) != 0 {
		goto F
	}
	QR = *(*int32)(unsafe.Add(a, _consts[22]))
	if QR == 0 {
		goto hy
	}
hz:
	if cK < 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = cK
	Hh = *(*int64)(unsafe.Add(a, _consts[24]))
	if base.B2i32(Hh <= cK)&base.B2i32(Hh != 0) != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[24])) = cK
F:
	QU = *(*int32)(unsafe.Add(a, _consts[22]))
	if QU == 0 {
		goto hA
	}
hB:
	agc = *(*int64)(unsafe.Add(a, _consts[23]))
	Hi = agc
hC:
	m.StepsLeft = b - 1
	Fn12975(m, g, Hi)
	a = m.M
	b = m.StepsLeft
	QX = m.ExcPending
	if QX != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
hD:
	if c == 0 {
		goto ay
	}
	wg = d + 520
	G8 = 0
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Qx != 48 {
		goto bp
	}
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Qy|32 != 120 {
		goto bp
	}
	kU = 1
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wh = 1
	c9 = kU + wh
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c+kU+wh))))
	if kV == 48 {
		kU = c9
		goto hE
	}
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+uint32(_consts[2]))))
	if Qz&8 == 0 {
		goto hF
	}
	kW = c9
	kX = kV
	G9 = G8
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = 1
	Ha = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kX<<(uint(kY)%32)))>>7)&9+kX)&15) | G9<<4
	kZ = kW + kY
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(c+kW+kY))))
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(wi)+uint32(_consts[2]))))
	if QA&8 != 0 {
		kW = kZ
		kX = wi
		G9 = Ha
		goto hG
	}
	wj = kZ
	Hb = Ha
	wk = c + kZ
hH:
	*(*int64)(unsafe.Add(a, uint32(wg))) = Hb
	if 16 < wj-c9 {
		wm = 2
		goto bq
	}
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(wk))))
	wn = base.B2i32(QB != 0)
hI:
	if wn != 0 {
		goto ay
	}
	af9 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if af9 < 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 0
ay:
	aga = int64(*(*int32)(unsafe.Add(a, uint32(e)+172)))
	m.StepsLeft = b - 1
	Fn12975(m, g, aga)
	a = m.M
	b = m.StepsLeft
	QF = m.ExcPending
	if QF != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
hJ:
	if c == 0 {
		goto az
	}
	v8 = d + 520
	G3 = 0
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Qo != 48 {
		goto br
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Qp|32 != 120 {
		goto br
	}
	kO = 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v9 = 1
	c8 = kO + v9
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c+kO+v9))))
	if kP == 48 {
		kO = c8
		goto hK
	}
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[2]))))
	if Qq&8 == 0 {
		goto hL
	}
	kQ = c8
	kR = kP
	G4 = G3
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = 1
	G5 = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kR<<(uint(kS)%32)))>>7)&9+kR)&15) | G4<<4
	kT = kQ + kS
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(c+kQ+kS))))
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(wa)+uint32(_consts[2]))))
	if Qr&8 != 0 {
		kQ = kT
		kR = wa
		G4 = G5
		goto hM
	}
	wb = kT
	G6 = G5
	wc = c + kT
hN:
	*(*int64)(unsafe.Add(a, uint32(v8))) = G6
	if 16 < wb-c8 {
		we = 2
		goto bs
	}
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(wc))))
	wf = base.B2i32(Qs != 0)
hO:
	if wf != 0 {
		goto az
	}
	G7 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if G7 < 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = base.I32_wrap_i64(G7) & 2147483647
az:
	af8 = int64(*(*int32)(unsafe.Add(a, uint32(e)+504)))
	m.StepsLeft = b - 1
	Fn12975(m, g, af8)
	a = m.M
	b = m.StepsLeft
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
hP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	m.StepsLeft = b - 1
	Fn12977(m, l0, x)
	a = m.M
	b = m.StepsLeft
	Pz = m.ExcPending
	if Pz != 0 {
		goto a
	}
	PA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if PA <= 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	fB = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x == 0 {
		goto bt
	}
	vM = *(*int32)(unsafe.Add(a, uint32(vL+fB<<4)))
	if vM == 0 {
		goto aa
	}
	ks = x
	kt = vM
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if ku == vN {
		goto hS
	}
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[3]))))
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(vN)+uint32(_consts[3]))))
	if PB != PC {
		goto aa
	}
hT:
	vO = 1
	ks = ks + vO
	kt = kt + vO
	goto hR
hU:
	if c == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn12977(m, l0, x)
	a = m.M
	b = m.StepsLeft
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn12412(m, l0, 2, c, x)
	a = m.M
	b = m.StepsLeft
	Pf = m.ExcPending
	if Pf != 0 {
		goto a
	}
	if av == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	vp = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if vp == 0 {
		fv = y
		goto bu
	}
	fu = vp
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pg = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+55)))
	if Pg&3 == 2 {
		goto hW
	}
	vq = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if vq != 0 {
		fu = vq
		goto hV
	}
	fv = y
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(av)+43)))
	if Ph != 1 {
		goto hX
	}
hY:
	m.StepsLeft = b - 1
	Pi = Fn12869(m, l0, av)
	a = m.M
	b = m.StepsLeft
	Pj = m.ExcPending
	if Pj != 0 {
		goto a
	}
	vs = int32(*(*int16)(unsafe.Add(a, uint32(av)+34)))
	if vs <= 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	vt = vs
hZ:
	Pk = base.B2i32(hn&1079201430653258997 == 0)
	if hn&1079201430653258997 == 0 {
		goto h0
	}
	vu = 8632683
h1:
	Pl = *(*int32)(unsafe.Add(a, uint32(av)+4))
	vv = 0
	fw = vv
	fx = vv
	aR = Pl
	fy = vt
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+10)))
	if fz&98 == 0 {
		goto h3
	}
	if Pk == 0 {
		goto h4
	}
	if fz&32 != 0 {
		goto h5
	}
	vx = int32(uint32(fz&64) >> 6)
	if vx != 0 {
		goto h6
	}
	vy = 1
h7:
	kk = vx
	kl = vy
bv:
	vz = fz & 1
	vA = 0
	if base.B2i32(vz == vA)|base.B2i32(fv == vA) != 0 {
		fA = vz
		goto aA
	}
	if fy <= 0 {
		fA = 1
		goto aA
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	km = 0
	kn = Pm
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pn = int32(*(*int16)(unsafe.Add(a, uint32(kn))))
	if Pn != fw {
		goto h9
	}
	fA = km + 1
aA:
	ko = 0
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+8)))
	if kp == ko {
		ch = ko
		goto ab
	}
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(av)+43)))
	if Po != 0 {
		ch = 0
		goto ab
	}
	vC = 0
	kq = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if kq == vC {
		ch = vC
		goto ab
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(kq)))
	if Pp < kp {
		ch = 0
		goto ab
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(kq+kp<<4-8)))
	ch = Pq
ab:
	Pr = *(*int32)(unsafe.Add(a, uint32(aR)))
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+10)))
	if Ps&4 != 0 {
		goto ia
	}
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	vE = int32(uint32(Pu) >> 4)
	if vE != 0 {
		goto ib
	}
	vF = 9076941
ic:
	vG = vF
id:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	kr = 0
	if kk|base.B2i32(ch == kr) == kr {
		goto ie
	}
	vH = ko
ig:
	*(*int32)(unsafe.Add(a, uint32(d+56))) = kl
	*(*int32)(unsafe.Add(a, uint32(d+52))) = fA
	*(*int32)(unsafe.Add(a, uint32(d+48))) = vH
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = base.B2i32(Pw&15 != kr)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = vG
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Pr
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = fw - fx
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, vu, d+32)
	a = m.M
	b = m.StepsLeft
	Py = m.ExcPending
	if Py != 0 {
		goto a
	}
	vI = fx
ih:
	vJ = fw + 1
	vK = int32(*(*int16)(unsafe.Add(a, uint32(av)+34)))
	if vJ < vK {
		fw = vJ
		fx = vI
		aR = aR + 12
		fy = vK
		goto h2
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ii:
	if c == 0 {
		goto ij
	}
	GY = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if OZ != 0 {
		goto ik
	}
	cJ = GY & -16385
il:
	ve = 0
	O0 = m.G0
	c6 = O0 - 16
	m.G0 = c6
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((O1-58)&255) {
		goto im
	}
	m.StepsLeft = b - 1
	O4 = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	kg = O4 & 1073741823
	cg = ve
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[14]))))
	if kg != O5 {
		goto aB
	}
	if kg == 0 {
		goto bw
	}
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[15]))))
	fr = c
	kh = O6 + 11135072
	vg = kg + 1
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	if vh != 0 {
		goto ip
	}
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(O8)+uint32(_consts[3]))))
	vl = 0
	vm = O9
iq:
	if vl != vm {
		goto aB
	}
bw:
	if 4294967293 < uint32(cg|-8) {
		goto aB
	}
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[16]))))
	ki = Pa
bx:
	m.G0 = c6 + 16
	if ki&255 != 0 {
		goto ir
	}
	af7 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = af7 & (cJ ^ -1)
	if cJ == 524288 {
		goto is
	}
	if cJ&1 == 0 {
		goto C
	}
	ft = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ft+c))))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[26]))))
	if kj == vo {
		goto iu
	}
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+uint32(_consts[3]))))
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(vo)+uint32(_consts[3]))))
	if Pc != Pd {
		goto C
	}
iv:
	ft = ft + 1
	goto it
iw:
	if c == 0 {
		goto ix
	}
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if Om == 0 {
		goto iy
	}
	if u == 1 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((Oo-58)&255) {
		goto iz
	}
	uU = 0
	OF = m.G0
	c5 = OF - 16
	m.G0 = c5
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((OG-58)&255) {
		goto iA
	}
	m.StepsLeft = b - 1
	OJ = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	j1 = OJ & 1073741823
	cf = uU
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[14]))))
	if j1 != OK {
		goto aC
	}
	if j1 == 0 {
		goto by
	}
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[15]))))
	fl = c
	j2 = OL + 11135072
	uW = j1 + 1
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	if uX != 0 {
		goto iD
	}
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(ON)+uint32(_consts[3]))))
	u1 = 0
	u2 = OO
iE:
	if u1 != u2 {
		goto aC
	}
by:
	if 4294967293 < uint32(cf|-8) {
		goto iF
	}
	u3 = 0
iG:
	if u3 != 0 {
		goto aC
	}
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[16]))))
	j3 = OP
bz:
	m.G0 = c5 + 16
	j4 = j3 & 255
iH:
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+9)) = uint8(j5)
	j6 = 7
	if j4&j6 == j6 {
		goto iI
	}
	u5 = (j4 + j5) & j6
iJ:
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(u5)
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if OQ == 0 {
		goto bA
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u6 <= 0 {
		goto bA
	}
	OR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fn = OR + 4
	u7 = u6 + 1
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if j7 != 0 {
		goto iL
	}
iM:
	vc = 1
	vd = u7 - vc
	if uint32(vc) < uint32(vd) {
		fn = fn + 16
		u7 = vd
		goto iK
	}
bA:
	r = d
	o = e
	s = c
	p = h
	goto c
iN:
	if c == 0 {
		goto iO
	}
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Oa == 0 {
		goto bB
	}
	us = *(*int32)(unsafe.Add(a, uint32(e)))
	Ob = *(*int32)(unsafe.Add(a, uint32(us)+32))
	m.StepsLeft = b - 1
	Oc = m.T0[Ob].(func(*base.Module, int32, int32, int32, int32) int32)(m, us, c, 1, d+520)
	a = m.M
	b = m.StepsLeft
	Od = m.ExcPending
	if Od != 0 {
		goto a
	}
	if Oc == 0 {
		goto iP
	}
iQ:
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8394612, 0)
	a = m.M
	b = m.StepsLeft
	Of = m.ExcPending
	if Of != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
iR:
	if c == 0 {
		goto iS
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	uo = (jO - 48) & 255
	if uint32(uo) < 3 {
		c3 = uo
		goto aD
	}
	up = jO
	fe = 0
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = up & 255
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[27]))))
	if jP == uq {
		goto iU
	}
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[3]))))
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(uq)+uint32(_consts[3]))))
	if NS == NT {
		goto bC
	}
	ff = jO
	fg = 0
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[28]))))
	if ur == ff {
		goto iW
	}
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[3]))))
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(ur)+uint32(_consts[3]))))
	if NU == NV {
		goto bD
	}
	c3 = 0
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+82)))
	if NY != c3 {
		goto iX
	}
iY:
	j = d
	i = e
	k = c
	l = h
	goto b
iZ:
	m.StepsLeft = b - 1
	Fn12975(m, g, 0)
	a = m.M
	b = m.StepsLeft
	NQ = m.ExcPending
	if NQ != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
i0:
	if c == 0 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 1
	jq = 0
	d6 = 0
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e5 == 45 {
		goto i2
	}
	switch e5 - 43 {
	case 0:
		goto i3
	default:
		jz = c
		e7 = e5
		GB = d6
	case 5:
		goto i4
	}
i5:
	if uint32((e7-58)&255) < 246 {
		cb = jq
		goto N
	}
	if e7&255 == 48 {
		goto i6
	}
	ad = jz
	jB = e7
i7:
	if 10 <= uint32((jB-48)&255) {
		N = d6
		goto i
	}
	GC = base.I64_extend_i32_u(jB) & 15
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if 9 < uint32((tS-48)&255) {
		N = GC
		goto i
	}
	GD = GC*10 + base.I64_extend_i32_u(tS)&15
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if 9 < uint32((tT-48)&255) {
		N = GD
		goto i
	}
	GE = GD*10 + base.I64_extend_i32_u(tT)&15
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if 9 < uint32((tU-48)&255) {
		N = GE
		goto i
	}
	GF = GE*10 + base.I64_extend_i32_u(tU)&15
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if 9 < uint32((tV-48)&255) {
		N = GF
		goto i
	}
	GG = GF*10 + base.I64_extend_i32_u(tV)&15
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if 9 < uint32((tW-48)&255) {
		N = GG
		goto i
	}
	GH = GG*10 + base.I64_extend_i32_u(tW)&15
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+6)))
	if 9 < uint32((tX-48)&255) {
		N = GH
		goto i
	}
	GI = GH*10 + base.I64_extend_i32_u(tX)&15
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+7)))
	if 9 < uint32((tY-48)&255) {
		N = GI
		goto i
	}
	GJ = GI*10 + base.I64_extend_i32_u(tY)&15
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if 9 < uint32((tZ-48)&255) {
		N = GJ
		goto i
	}
	GK = GJ*10 + base.I64_extend_i32_u(tZ)&15
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if 9 < uint32((t0-48)&255) {
		N = GK
		goto i
	}
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	if uint32((Nr-48)&255) < 10 {
		cb = jq
		goto N
	}
	N = GK*10 + base.I64_extend_i32_u(t0)&15
i:
	if 2147483647 < N+GB {
		cb = jq
		goto N
	}
	if e5 == 45 {
		goto i8
	}
	GL = N
i9:
	t1 = base.I32_wrap_i64(GL)
ja:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = t1
	cb = 1
N:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if cb != 0 {
		goto jb
	}
jc:
	t6 = 0
	Ny = m.G0
	c2 = Ny - 16
	m.G0 = c2
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((Nz-58)&255) {
		goto jd
	}
	m.StepsLeft = b - 1
	NC = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	jC = NC & 1073741823
	cd = t6
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[14]))))
	if jC != ND {
		goto aE
	}
	if jC == 0 {
		goto bE
	}
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[15]))))
	e8 = c
	jD = NE + 11135072
	t8 = jC + 1
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if t9 != 0 {
		goto jg
	}
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(NG)+uint32(_consts[3]))))
	ud = 0
	ue = NH
jh:
	if ud != ue {
		goto aE
	}
bE:
	if 4294967293 < uint32(cd|-8) {
		goto aE
	}
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[16]))))
	jE = NI
bF:
	m.G0 = c2 + 16
	afY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if jE&255 != 0 {
		goto ji
	}
	GM = 0
jj:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = afY&-33 | GM
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if NJ == 0 {
		goto bG
	}
	ug = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ug <= 0 {
		goto bG
	}
	NK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fa = NK + 4
	uh = ug + 1
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jF != 0 {
		goto jl
	}
jm:
	um = 1
	un = uh - um
	if uint32(um) < uint32(un) {
		fa = fa + 16
		uh = un
		goto jk
	}
bG:
	r = d
	o = e
	s = c
	p = h
	goto c
jn:
	if c == 0 {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	d5 = 0
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e0 == 45 {
		goto jp
	}
	switch e0 - 43 {
	case 0:
		goto jq
	default:
		jl = c
		e2 = e0
		Gj = d5
	case 5:
		goto jr
	}
js:
	if uint32((e2-58)&255) < 246 {
		goto O
	}
	if e2&255 == 48 {
		goto jt
	}
	ac = jl
	jn = e2
ju:
	if 10 <= uint32((jn-48)&255) {
		L = d5
		goto j
	}
	Gk = base.I64_extend_i32_u(jn) & 15
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if 9 < uint32((ti-48)&255) {
		L = Gk
		goto j
	}
	Gl = Gk*10 + base.I64_extend_i32_u(ti)&15
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if 9 < uint32((tj-48)&255) {
		L = Gl
		goto j
	}
	Gm = Gl*10 + base.I64_extend_i32_u(tj)&15
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if 9 < uint32((tk-48)&255) {
		L = Gm
		goto j
	}
	Gn = Gm*10 + base.I64_extend_i32_u(tk)&15
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if 9 < uint32((tl-48)&255) {
		L = Gn
		goto j
	}
	Go = Gn*10 + base.I64_extend_i32_u(tl)&15
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if 9 < uint32((tm-48)&255) {
		L = Go
		goto j
	}
	Gp = Go*10 + base.I64_extend_i32_u(tm)&15
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if 9 < uint32((tn-48)&255) {
		L = Gp
		goto j
	}
	Gq = Gp*10 + base.I64_extend_i32_u(tn)&15
	to = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+7)))
	if 9 < uint32((to-48)&255) {
		L = Gq
		goto j
	}
	Gr = Gq*10 + base.I64_extend_i32_u(to)&15
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if 9 < uint32((tp-48)&255) {
		L = Gr
		goto j
	}
	Gs = Gr*10 + base.I64_extend_i32_u(tp)&15
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if 9 < uint32((tq-48)&255) {
		L = Gs
		goto j
	}
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+10)))
	if uint32((MY-48)&255) < 10 {
		goto O
	}
	L = Gs*10 + base.I64_extend_i32_u(tq)&15
j:
	if 2147483647 < L+Gj {
		goto O
	}
	if e0 == 45 {
		goto jv
	}
	Gt = L
jw:
	tr = base.I32_wrap_i64(Gt)
jx:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = tr
O:
	MZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+520))
	*(*int32)(unsafe.Add(a, uint32(MZ)+80)) = cZ
	ts = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+4))
	M0 = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt)+4)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(tt)))
	e3 = *(*int32)(unsafe.Add(a, uint32(M1)+228))
	*(*int32)(unsafe.Add(a, uint32(e3)+24)) = cZ
	M2 = *(*int32)(unsafe.Add(a, _consts[29]))
	M3 = *(*int32)(unsafe.Add(a, uint32(e3)+52))
	if cZ < 0 {
		goto jy
	}
	tu = cZ
jz:
	m.StepsLeft = b - 1
	m.T0[M2].(func(*base.Module, int32, int32))(m, M3, tu)
	a = m.M
	b = m.StepsLeft
	M6 = m.ExcPending
	if M6 != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
jA:
	st = 0
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = st
	if c == st {
		goto bH
	}
	i1 = 0
	d4 = 0
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eX == 45 {
		goto jB
	}
	switch eX - 43 {
	case 0:
		goto jC
	default:
		ja = c
		eZ = eX
		F8 = d4
	case 5:
		goto jD
	}
jE:
	if uint32((eZ-58)&255) < 246 {
		ca = i1
		goto P
	}
	if eZ&255 == 48 {
		goto jF
	}
	ab = ja
	jc = eZ
jG:
	if 10 <= uint32((jc-48)&255) {
		K = d4
		goto k
	}
	F9 = base.I64_extend_i32_u(jc) & 15
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if 9 < uint32((sN-48)&255) {
		K = F9
		goto k
	}
	Ga = F9*10 + base.I64_extend_i32_u(sN)&15
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32((sO-48)&255) {
		K = Ga
		goto k
	}
	Gb = Ga*10 + base.I64_extend_i32_u(sO)&15
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if 9 < uint32((sP-48)&255) {
		K = Gb
		goto k
	}
	Gc = Gb*10 + base.I64_extend_i32_u(sP)&15
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if 9 < uint32((sQ-48)&255) {
		K = Gc
		goto k
	}
	Gd = Gc*10 + base.I64_extend_i32_u(sQ)&15
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if 9 < uint32((sR-48)&255) {
		K = Gd
		goto k
	}
	Ge = Gd*10 + base.I64_extend_i32_u(sR)&15
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if 9 < uint32((sS-48)&255) {
		K = Ge
		goto k
	}
	Gf = Ge*10 + base.I64_extend_i32_u(sS)&15
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+7)))
	if 9 < uint32((sT-48)&255) {
		K = Gf
		goto k
	}
	Gg = Gf*10 + base.I64_extend_i32_u(sT)&15
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if 9 < uint32((sU-48)&255) {
		K = Gg
		goto k
	}
	Gh = Gg*10 + base.I64_extend_i32_u(sU)&15
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if 9 < uint32((sV-48)&255) {
		K = Gh
		goto k
	}
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	if uint32((Mt-48)&255) < 10 {
		ca = i1
		goto P
	}
	K = Gh*10 + base.I64_extend_i32_u(sV)&15
k:
	if 2147483647 < K+F8 {
		ca = i1
		goto P
	}
	if eX == 45 {
		goto jH
	}
	Gi = K
jI:
	sW = base.I32_wrap_i64(Gi)
jJ:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = sW
	ca = 1
P:
	if ca == 0 {
		goto bH
	}
	sX = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if 0 < sX {
		sY = sX
		goto jK
	}
bH:
	sY = 2147483647
jK:
	m.StepsLeft = b - 1
	Fn12840(m, l0, 0, u)
	a = m.M
	b = m.StepsLeft
	Mu = m.ExcPending
	if Mu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Mv = Fn12703(m, g, 72, sY, 1)
	a = m.M
	b = m.StepsLeft
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sZ = Fn12842(m, g, 63, u)
	a = m.M
	b = m.StepsLeft
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	My = Fn12842(m, g, 85, 1)
	a = m.M
	b = m.StepsLeft
	Mz = m.ExcPending
	if Mz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	MA = Fn12703(m, g, 87, 1, -1)
	a = m.M
	b = m.StepsLeft
	MB = m.ExcPending
	if MB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	MC = Fn12703(m, g, 60, 1, sZ)
	a = m.M
	b = m.StepsLeft
	MD = m.ExcPending
	if MD != 0 {
		goto a
	}
	ME = *(*int32)(unsafe.Add(a, uint32(g)+108))
	MF = *(*int32)(unsafe.Add(a, uint32(g)))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(MF)+83)))
	if MG != 0 {
		goto jL
	}
	MH = *(*int32)(unsafe.Add(a, uint32(g)+104))
	s0 = MH + sZ*20
jM:
	*(*int32)(unsafe.Add(a, uint32(s0)+8)) = ME
	j = d
	i = e
	k = c
	l = h
	goto b
jN:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if c == 0 {
		goto jO
	}
	LC = m.G0
	cT = LC - 16
	m.G0 = cT
	eR = 0
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(eR+c))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[30]))))
	if iN == rR {
		goto jQ
	}
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[3]))))
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(rR)+uint32(_consts[3]))))
	if LD == LE {
		goto bI
	}
	eS = 0
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(eS+c))))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[31]))))
	if iO == rS {
		goto jS
	}
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+uint32(_consts[3]))))
	LG = int32(*(*uint8)(unsafe.Add(a, uint32(rS)+uint32(_consts[3]))))
	if LF == LG {
		goto bJ
	}
	eT = 0
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(eT+c))))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[32]))))
	if iP == rT {
		goto jU
	}
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[3]))))
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[3]))))
	if LH != LI {
		goto jV
	}
jW:
	eT = eT + 1
	goto jT
jX:
	Lm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(Ln)))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = -2
	if c != 0 {
		goto jY
	}
	afU = *(*int64)(unsafe.Add(a, uint32(rK)+176))
	m.StepsLeft = b - 1
	Fn12975(m, g, afU)
	a = m.M
	b = m.StepsLeft
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
jZ:
	if c == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	KM = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	ap = KM & 1073741823
	if c == 0 {
		goto j0
	}
	if 0 < ap {
		goto j1
	}
j2:
	ix = 0
bK:
	if ix == 0 {
		goto j3
	}
	if c == 0 {
		goto j4
	}
	if 0 < ap {
		goto j5
	}
j6:
	iz = 0
bL:
	if iz == 0 {
		goto j7
	}
	if c == 0 {
		goto j8
	}
	if 0 < ap {
		goto j9
	}
ka:
	iB = 0
bM:
	if iB != 0 {
		goto kb
	}
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if K7&16 != 0 {
		goto aF
	}
	bD = 2
	bE = u
G:
	iG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 < iG {
		goto kc
	}
kd:
	rJ = 1
	m.StepsLeft = b - 1
	Lk = Fn12703(m, g, 85, rJ, rJ)
	a = m.M
	b = m.StepsLeft
	Ll = m.ExcPending
	if Ll != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
ke:
	q2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q3 = 0
	q4 = -1
	if c == q3 {
		is = q4
		goto aG
	}
	eA = q3
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(eA+c))))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[33]))))
	if iq == q5 {
		goto kg
	}
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[3]))))
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(q5)+uint32(_consts[3]))))
	if Kt == Ku {
		goto bN
	}
	eB = 0
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(eB+c))))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[34]))))
	if ir == q6 {
		goto ki
	}
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+uint32(_consts[3]))))
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(q6)+uint32(_consts[3]))))
	if Kv != Kw {
		is = q4
		goto aG
	}
kj:
	eB = eB + 1
	goto kh
kk:
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = 0
	m.StepsLeft = b - 1
	Fn12843(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Kc = m.ExcPending
	if Kc != 0 {
		goto a
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ex = Kd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ex
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Ke&223 == 80 {
		goto kl
	}
	ey = 0
	if c == ey {
		ez = ey
		goto aH
	}
	qU = d + 520
	FL = 0
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Kh != 48 {
		goto bO
	}
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Ki|32 != 120 {
		goto bO
	}
	ik = 1
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = 1
	cR = ik + qV
	il = int32(*(*uint8)(unsafe.Add(a, uint32(c+ik+qV))))
	if il == 48 {
		ik = cR
		goto km
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[2]))))
	if Kj&8 == 0 {
		goto kn
	}
	im = cR
	in = il
	FM = FL
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	FN = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(in<<(uint(io)%32)))>>7)&9+in)&15) | FM<<4
	ip = im + io
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(c+im+io))))
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+uint32(_consts[2]))))
	if Kk&8 != 0 {
		im = ip
		in = qW
		FM = FN
		goto ko
	}
	qX = ip
	FO = FN
	qY = c + ip
kp:
	*(*int64)(unsafe.Add(a, uint32(qU))) = FO
	if 16 < qX-cR {
		q0 = 2
		goto bP
	}
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(qY))))
	q1 = base.B2i32(Kl != 0)
kq:
	if q1 != 0 {
		ez = ey
		goto aH
	}
	pt = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if pt < 0 {
		ez = ey
		goto aH
	}
	FP = 4294967294
	if uint64(FP) <= uint64(pt) {
		goto kr
	}
	FQ = pt
ks:
	ez = base.I32_wrap_i64(FQ)
aH:
	m.StepsLeft = b - 1
	Kp = Fn12704(m, g, 183, u, ex, ez)
	a = m.M
	b = m.StepsLeft
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
kt:
	m.StepsLeft = b - 1
	Kr = Fn12703(m, g, 85, ex, 1)
	a = m.M
	b = m.StepsLeft
	Ks = m.ExcPending
	if Ks != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ku:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if c != 0 {
		goto kv
	}
	if b8 == 0 {
		goto kw
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(qR)+4)) = J7
	J8 = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+24)))
	qT = J8
kx:
	m.StepsLeft = b - 1
	Fn12975(m, g, base.I64_extend_i32_u(int32(uint32(qT)>>2)&3))
	a = m.M
	b = m.StepsLeft
	Kb = m.ExcPending
	if Kb != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ky:
	hU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if c == 0 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	d2 = 0
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ep == 45 {
		goto kA
	}
	switch ep - 43 {
	case 0:
		goto kB
	default:
		h3 = c
		er = ep
		FA = d2
	case 5:
		goto kC
	}
kD:
	if uint32((er-58)&255) < 246 {
		goto Q
	}
	if er&255 == 48 {
		goto kE
	}
	Z = h3
	h5 = er
kF:
	if 10 <= uint32((h5-48)&255) {
		I = d2
		goto l
	}
	FB = base.I64_extend_i32_u(h5) & 15
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if 9 < uint32((qq-48)&255) {
		I = FB
		goto l
	}
	FC = FB*10 + base.I64_extend_i32_u(qq)&15
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32((qr-48)&255) {
		I = FC
		goto l
	}
	FD = FC*10 + base.I64_extend_i32_u(qr)&15
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if 9 < uint32((qs-48)&255) {
		I = FD
		goto l
	}
	FE = FD*10 + base.I64_extend_i32_u(qs)&15
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if 9 < uint32((qt-48)&255) {
		I = FE
		goto l
	}
	FF = FE*10 + base.I64_extend_i32_u(qt)&15
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if 9 < uint32((qu-48)&255) {
		I = FF
		goto l
	}
	FG = FF*10 + base.I64_extend_i32_u(qu)&15
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+6)))
	if 9 < uint32((qv-48)&255) {
		I = FG
		goto l
	}
	FH = FG*10 + base.I64_extend_i32_u(qv)&15
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if 9 < uint32((qw-48)&255) {
		I = FH
		goto l
	}
	FI = FH*10 + base.I64_extend_i32_u(qw)&15
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if 9 < uint32((qx-48)&255) {
		I = FI
		goto l
	}
	FJ = FI*10 + base.I64_extend_i32_u(qx)&15
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if 9 < uint32((qy-48)&255) {
		I = FJ
		goto l
	}
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	if uint32((JE-48)&255) < 10 {
		goto Q
	}
	I = FJ*10 + base.I64_extend_i32_u(qy)&15
l:
	if 2147483647 < I+FA {
		goto Q
	}
	if ep == 45 {
		goto kG
	}
	FK = I
kH:
	qz = base.I32_wrap_i64(FK)
kI:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = qz
Q:
	qA = *(*int32)(unsafe.Add(a, uint32(d)+520))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = qA
	qB = 0
	m.StepsLeft = b - 1
	JF = Fn12312(m, hU, qA, qB, qB)
	a = m.M
	b = m.StepsLeft
	JG = m.ExcPending
	if JG != 0 {
		goto a
	}
	if JF != 7 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn12376(m, e)
	a = m.M
	b = m.StepsLeft
	JH = m.ExcPending
	if JH != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
do:
	Jm = base.B2i32(eo < 0)
	if eo < 0 {
		goto kJ
	}
	hS = cN + 1
kK:
	if eo < 0 {
		goto kL
	}
	hT = hP
kM:
	if hS <= hT {
		hP = hT
		hQ = hS
		goto dl
	}
	j = d
	i = e
	k = c
	l = h
	goto b
dn:
	if hR != 0 {
		goto dp
	}
	hn = int64(1) << (uint(base.I64_extend_i32_u(cN)) % 64)
	if hn&9088244729404194779 == 0 {
		goto kN
	}
kO:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[35]))))
	if c != 0 {
		goto kP
	}
	p8 = 0
kQ:
	if p7&2|p8 == 0 {
		goto kR
	}
kS:
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[36]))))
	switch Jj - 1 {
	case 0:
		goto hJ
	case 1:
		goto f9
	case 2:
		goto jN
	case 3:
		goto ii
	default:
		goto gS
	case 5:
		goto jn
	case 6:
		goto i0
	case 7:
		goto el
	case 8:
		goto dV
	case 9:
		goto gj
	case 11:
		goto dR
	case 13:
		goto fV
	case 14:
		goto eh
	case 15:
		goto ea
	case 16:
		goto dX
	case 17:
		goto hp
	case 18:
		goto jA
	case 19:
		goto dH
	case 20:
		goto dM
	case 21:
		goto ev
	case 22:
		goto jZ
	case 23:
		goto jX
	case 25:
		goto ke
	case 26:
		goto kk
	case 27:
		goto iZ
	case 28:
		goto d6
	case 29:
		goto gt
	case 30:
		goto ky
	case 31:
		goto d8
	case 32:
		goto ku
	case 33:
		goto gn
	case 34:
		goto g8
	case 35:
		goto iw
	case 36:
		goto hU
	case 37:
		goto hP
	case 38:
		goto iR
	case 39:
		goto iN
	case 40:
		goto hD
	}
kN:
	m.StepsLeft = b - 1
	Jg = Fn12710(m, l0)
	a = m.M
	b = m.StepsLeft
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	if Jg != 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	goto kO
kP:
	p8 = p7 & 4
	goto kQ
kR:
	m.StepsLeft = b - 1
	Fn12974(m, g, p5)
	a = m.M
	b = m.StepsLeft
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	goto kS
kJ:
	hS = hQ
	goto kK
kL:
	hT = cN - 1
	goto kM
kz:
	if hU == 0 {
		goto kT
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	afT = int64(*(*int32)(unsafe.Add(a, uint32(Jo)+36)))
	m.StepsLeft = b - 1
	Fn12975(m, g, afT)
	a = m.M
	b = m.StepsLeft
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
kT:
	m.StepsLeft = b - 1
	Fn12975(m, g, 0)
	a = m.M
	b = m.StepsLeft
	Jn = m.ExcPending
	if Jn != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ac:
	JD = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	h3 = cO
	er = JD
	FA = ho
	goto kD
kA:
	cO = c + 1
	ho = -1
	goto ac
kB:
	cO = c + 1
	ho = d2
	goto ac
kC:
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Jq|32 != 120 {
		cO = c
		ho = d2
		goto ac
	}
	Jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(Jr)+uint32(_consts[2]))))
	if Js&8 == 0 {
		cO = c
		ho = d2
		goto ac
	}
	ao = c
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = ao + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if eq == 48 {
		ao = p9
		goto kU
	}
	hV = 0
	Jt = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[2]))))
	if Jt&8 == hV {
		aF = hV
		aG = hV
		goto p
	}
	qa = 1
	qb = (int32(uint32(base.I32_extend8_s(eq<<(uint(qa)%32)))>>7)&9 + eq) & 15
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+uint32(_consts[2]))))
	if Ju&8 == 0 {
		aF = qb
		aG = qa
		goto p
	}
	qc = 4
	qd = (int32(uint32(base.I32_extend8_s(hW<<1))>>7)&9+hW)&15 | qb<<(uint(qc)%32)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+qc))))
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[2]))))
	if Jv&8 == 0 {
		goto kV
	}
	qe = (int32(uint32(base.I32_extend8_s(hX<<1))>>7)&9+hX)&15 | qd<<4
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+uint32(_consts[2]))))
	if Jw&8 == 0 {
		aF = qe
		aG = 3
		goto p
	}
	qf = 4
	qg = (int32(uint32(base.I32_extend8_s(hY<<1))>>7)&9+hY)&15 | qe<<(uint(qf)%32)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	Jx = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[2]))))
	if Jx&8 == 0 {
		aF = qg
		aG = qf
		goto p
	}
	qh = 7
	qi = (int32(uint32(base.I32_extend8_s(hZ<<1))>>(uint(qh)%32))&9+hZ)&15 | qg<<4
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+qh))))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+uint32(_consts[2]))))
	if Jy&8 == 0 {
		goto kW
	}
	qj = (int32(uint32(base.I32_extend8_s(h0<<1))>>7)&9+h0)&15 | qi<<4
	Fq = 8
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+Fq))))
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+uint32(_consts[2]))))
	if Jz&Fq == 0 {
		aF = qj
		aG = 6
		goto p
	}
	qk = 7
	ql = 9
	qm = (int32(uint32(base.I32_extend8_s(h1<<1))>>(uint(qk)%32))&ql+h1)&15 | qj<<4
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ql))))
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[2]))))
	if JA&8 == 0 {
		aF = qm
		aG = qk
		goto p
	}
	qn = qm << 4
	if qn < 0 {
		goto Q
	}
	aF = qn | (int32(uint32(base.I32_extend8_s(h2<<1))>>7)&9+h2)&15
	aG = 8
p:
	JB = int32(*(*uint8)(unsafe.Add(a, uint32(aG+p9+1))))
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(JB)+uint32(_consts[2]))))
	if JC&8 == 0 {
		qz = aF
		goto kI
	}
	goto Q
kV:
	aF = qd
	aG = 2
	goto p
kW:
	aF = qi
	aG = 5
	goto p
kE:
	qo = h3
kX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = qo + 1
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if qp == 48 {
		qo = h4
		goto kX
	}
	Z = h4
	h5 = qp
	goto kF
kG:
	FK = 0 - I
	goto kH
kY:
	ij = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	J9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = J9
	Ka = int32(*(*uint16)(unsafe.Add(a, uint32(ij)+24)))
	qS = Ka&-13 | cQ
	*(*uint16)(unsafe.Add(a, uint32(ij)+24)) = uint16(qS)
	qT = qS
	goto kx
kv:
	es = 0
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(es+c))))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[37]))))
	if h6 == qC {
		goto k0
	}
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+uint32(_consts[3]))))
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(qC)+uint32(_consts[3]))))
	if JI != JJ {
		goto k1
	}
k2:
	es = es + 1
	goto kZ
bQ:
	JV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if JV != 0 {
		goto ad
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ev <= 0 {
		goto ad
	}
	qN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qO = 0
	if ev != 1 {
		goto k3
	}
	qQ = qO
k4:
	ih = *(*int32)(unsafe.Add(a, uint32(qN+qQ<<4)+4))
	if ih == 0 {
		goto ad
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	J2 = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = J2
	J3 = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+24)))
	J4 = J3&65523 | cQ
	*(*uint16)(unsafe.Add(a, uint32(ii)+24)) = uint16(J4)
ad:
	if b8 != 0 {
		goto kY
	}
	m.StepsLeft = b - 1
	Fn12975(m, g, 0)
	a = m.M
	b = m.StepsLeft
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
k1:
	h7 = 0
	JK = m.G0
	cP = JK - 16
	m.G0 = cP
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((JL-58)&255) {
		goto k5
	}
	m.StepsLeft = b - 1
	JO = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	h8 = JO & 1073741823
	b9 = h7
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[14]))))
	if h8 != JP {
		goto aI
	}
	if h8 == 0 {
		goto bR
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[15]))))
	et = c
	h9 = JQ + 11135072
	qE = h8 + 1
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if qF != 0 {
		goto k8
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(JS)+uint32(_consts[3]))))
	qJ = 0
	qK = JT
k9:
	if qJ != qK {
		goto aI
	}
bR:
	if 4294967293 < uint32(b9|-8) {
		goto aI
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[16]))))
	ia = JU
bS:
	m.G0 = cP + 16
	if ia&255 != 0 {
		goto la
	}
	qM = h7
lb:
	cQ = qM
	goto bQ
k0:
	if h6 != 0 {
		goto k2
	}
	cQ = 8
	goto bQ
k5:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = qD
	m.StepsLeft = b - 1
	JM = Fn12407(m, c, cP+12)
	a = m.M
	b = m.StepsLeft
	JN = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	ia = base.B2i32(JN != qD)
	goto bS
lc:
	ia = h7
	goto bS
aI:
	qL = b9 + 1
	if qL != 8 {
		b9 = qL
		goto k6
	}
	goto lc
k8:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qF)+uint32(_consts[3]))))
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(JR)+uint32(_consts[3]))))
	if qG != qH {
		qJ = qG
		qK = qH
		goto k9
	}
	eu = 1
	qI = qE - eu
	if uint32(eu) < uint32(qI) {
		et = et + eu
		h9 = h9 + eu
		qE = qI
		goto k7
	}
	goto bR
la:
	qM = 4
	goto lb
k3:
	qP = qO
	ew = qN + 20
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ew-16)))
	if ib != 0 {
		goto le
	}
lf:
	id = *(*int32)(unsafe.Add(a, uint32(ew)))
	if id != 0 {
		goto lg
	}
lh:
	ig = qP + 2
	if ev&2147483646 != ig {
		qP = ig
		ew = ew + 32
		goto ld
	}
	if ev&1 == 0 {
		goto ad
	}
	qQ = ig
	goto k4
le:
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	JW = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = JW
	JX = int32(*(*uint16)(unsafe.Add(a, uint32(ic)+24)))
	JY = JX&65523 | cQ
	*(*uint16)(unsafe.Add(a, uint32(ic)+24)) = uint16(JY)
	goto lf
lg:
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	JZ = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = JZ
	J0 = int32(*(*uint16)(unsafe.Add(a, uint32(ie)+24)))
	J1 = J0&65523 | cQ
	*(*uint16)(unsafe.Add(a, uint32(ie)+24)) = uint16(J1)
	goto lh
kw:
	m.StepsLeft = b - 1
	Fn12975(m, g, 0)
	a = m.M
	b = m.StepsLeft
	J6 = m.ExcPending
	if J6 != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
kl:
	m.StepsLeft = b - 1
	Kf = Fn12703(m, g, 182, u, ex)
	a = m.M
	b = m.StepsLeft
	Kg = m.ExcPending
	if Kg != 0 {
		goto a
	}
	goto kt
bP:
	q1 = q0
	goto kq
bO:
	m.StepsLeft = b - 1
	Km = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	qZ = Km & 1073741823
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(c+qZ))))
	m.StepsLeft = b - 1
	Ko = Fn12410(m, c, qU, qZ+base.B2i32(Kn != 0), 1)
	a = m.M
	b = m.StepsLeft
	q0 = Ko
	goto bP
kn:
	qX = cR
	FO = FL
	qY = c + cR
	goto kp
kr:
	FQ = FP
	goto ks
bT:
	if q2|base.B2i32(T != -1) != 0 {
		goto li
	}
	rd = e + 85
lj:
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(rd))))
	if KK == 1 {
		goto lk
	}
	re = 8626629
ll:
	m.StepsLeft = b - 1
	Fn12973(m, g, re)
	a = m.M
	b = m.StepsLeft
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
aG:
	T = is
	goto bT
bN:
	eA = eA + 1
	goto kf
kg:
	if iq != 0 {
		goto bN
	}
	is = 1
	goto aG
ki:
	if ir != 0 {
		goto kj
	}
	T = 0
	goto bT
li:
	if q2 == 0 {
		goto lm
	}
ln:
	KH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(KI)))
	if T < 0 {
		goto bU
	}
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+12)))
	if KJ != 0 {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(iv)+4)) = uint8(T)
bU:
	rd = iv + 4
	goto lj
lm:
	it = 2
	eC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eC <= it {
		goto ae
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eC != 3 {
		goto lo
	}
	rb = it
lp:
	if T < 0 {
		goto ae
	}
	KE = *(*int32)(unsafe.Add(a, uint32(q7+rb<<4)+4))
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(KF)))
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(rc)+12)))
	if KG != 0 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(rc)+4)) = uint8(T)
ae:
	*(*uint8)(unsafe.Add(a, uint32(e)+85)) = uint8(T)
	goto ln
lo:
	Kx = base.B2i32(T < 0)
	q8 = it
	eD = q7 + 52
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T < 0 {
		goto aJ
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(eD-16)))
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(Kz)))
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(q9)+12)))
	if KA == 0 {
		goto lr
	}
ls:
	if T < 0 {
		goto aJ
	}
	KB = *(*int32)(unsafe.Add(a, uint32(eD)))
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(KC)))
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(ra)+12)))
	if KD != 0 {
		goto aJ
	}
	*(*uint8)(unsafe.Add(a, uint32(ra)+4)) = uint8(T)
aJ:
	iu = q8 + 2
	if eC&2147483646 != iu {
		q8 = iu
		eD = eD + 32
		goto lq
	}
	if eC&1 == 0 {
		goto ae
	}
	rb = iu
	goto lp
lr:
	*(*uint8)(unsafe.Add(a, uint32(q9)+4)) = uint8(T)
	goto ls
lk:
	re = 8665930
	goto ll
aF:
	rE = -1
	K8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K8 != 0 {
		bD = rE
		bE = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	bD = rE
	bE = 0
	goto G
j0:
	ix = -1
	goto bK
bV:
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(KP)+uint32(_consts[3]))))
	ix = rj - KQ
	goto bK
j1:
	iw = c
	eE = 8674121
	rf = ap + 1
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if rg == 0 {
		goto lu
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg)+uint32(_consts[3]))))
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(KN)+uint32(_consts[3]))))
	if rh != KO {
		rj = rh
		goto bV
	}
	eF = 1
	ri = rf - eF
	if uint32(eF) < uint32(ri) {
		iw = iw + eF
		eE = eE + eF
		rf = ri
		goto lt
	}
	goto j2
lu:
	rj = 0
	goto bV
j3:
	bD = 0
	bE = u
	goto G
j4:
	iz = -1
	goto bL
bW:
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(KT)+uint32(_consts[3]))))
	iz = ro - KU
	goto bL
j5:
	iy = c
	eG = 8426428
	rk = ap + 1
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if rl == 0 {
		goto lw
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+uint32(_consts[3]))))
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(KR)+uint32(_consts[3]))))
	if rm != KS {
		ro = rm
		goto bW
	}
	eH = 1
	rn = rk - eH
	if uint32(eH) < uint32(rn) {
		iy = iy + eH
		eG = eG + eH
		rk = rn
		goto lv
	}
	goto j6
lw:
	ro = 0
	goto bW
j7:
	bD = 1
	bE = u
	goto G
j8:
	iB = -1
	goto bM
bX:
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(KX)+uint32(_consts[3]))))
	iB = rt - KY
	goto bM
j9:
	iA = c
	eI = 8661086
	rp = ap + 1
lx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	if rq == 0 {
		goto ly
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[3]))))
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(KV)+uint32(_consts[3]))))
	if rr != KW {
		rt = rr
		goto bX
	}
	eJ = 1
	rs = rp - eJ
	if uint32(eJ) < uint32(rs) {
		iA = iA + eJ
		eI = eI + eJ
		rp = rs
		goto lx
	}
	goto ka
ly:
	rt = 0
	goto bX
kb:
	if c == 0 {
		goto lz
	}
	if 0 < ap {
		goto lA
	}
lB:
	iD = 0
bY:
	if iD == 0 {
		goto lC
	}
	if c == 0 {
		goto lD
	}
	if 0 < ap {
		goto lE
	}
lF:
	iF = 0
bZ:
	if iF != 0 {
		goto aF
	}
	bD = 4
	bE = u
	goto G
lz:
	iD = -1
	goto bY
b0:
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(K1)+uint32(_consts[3]))))
	iD = ry - K2
	goto bY
lA:
	iC = c
	eK = 8677640
	ru = ap + 1
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if rv == 0 {
		goto lH
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv)+uint32(_consts[3]))))
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(KZ)+uint32(_consts[3]))))
	if rw != K0 {
		ry = rw
		goto b0
	}
	eL = 1
	rx = ru - eL
	if uint32(eL) < uint32(rx) {
		iC = iC + eL
		eK = eK + eL
		ru = rx
		goto lG
	}
	goto lB
lH:
	ry = 0
	goto b0
lC:
	bD = 3
	bE = u
	goto G
lD:
	iF = -1
	goto bZ
b1:
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(K5)+uint32(_consts[3]))))
	iF = rD - K6
	goto bZ
lE:
	iE = c
	eM = 8395888
	rz = ap + 1
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if rA == 0 {
		goto lJ
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(rA)+uint32(_consts[3]))))
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(K3)+uint32(_consts[3]))))
	if rB != K4 {
		rD = rB
		goto b1
	}
	eN = 1
	rC = rz - eN
	if uint32(eN) < uint32(rC) {
		iE = iE + eN
		eM = eM + eN
		rz = rC
		goto lI
	}
	goto lF
lJ:
	rD = 0
	goto b1
kc:
	eO = iG<<4 - 12
	cS = iG + 1
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	La = *(*int32)(unsafe.Add(a, uint32(K9+eO)))
	if La == 0 {
		goto b2
	}
	if 0-bE+cS != 2 {
		goto lL
	}
lM:
	rF = cS - 2
	rG = int32(1) << (uint(rF) % 32)
	Lc = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = int32(int64(rG) | int64(Lc))
	if cS == 3 {
		goto b3
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(g)))
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+16))
	Lf = *(*int32)(unsafe.Add(a, uint32(Le+eO)))
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(Lf)+9)))
	if Lg == 0 {
		goto b3
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = int32(int64(Lh) | int64(rG))
b3:
	m.StepsLeft = b - 1
	Li = Fn12704(m, g, 4, rF, 1, bD)
	a = m.M
	b = m.StepsLeft
	Lj = m.ExcPending
	if Lj != 0 {
		goto a
	}
b2:
	rH = 1
	rI = cS - rH
	if uint32(rH) < uint32(rI) {
		eO = eO - 16
		cS = rI
		goto lK
	}
	goto kd
lL:
	Lb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Lb != 0 {
		goto b2
	}
	goto lM
jY:
	rL = d + 520
	FR = 0
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Lo != 48 {
		goto b4
	}
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Lp|32 != 120 {
		goto b4
	}
	iH = 1
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = 1
	eP = iH + rM
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c+iH+rM))))
	if iI == 48 {
		iH = eP
		goto lN
	}
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[2]))))
	if Lq&8 == 0 {
		goto lO
	}
	iJ = eP
	iK = iI
	FS = FR
lP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = 1
	FT = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(iK<<(uint(iL)%32)))>>7)&9+iK)&15) | FS<<4
	rN = iJ + iL
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(c+iJ+iL))))
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(rO)+uint32(_consts[2]))))
	if Lr&8 != 0 {
		iJ = rN
		iK = rO
		FS = FT
		goto lP
	}
	rP = rN
	FU = FT
lQ:
	*(*int64)(unsafe.Add(a, uint32(rL))) = FU
	if 16 < rP-eP {
		goto b5
	}
lR:
	FV = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if FV < 0 {
		goto lS
	}
	pu = FV
lT:
	*(*int64)(unsafe.Add(a, uint32(rK)+176)) = pu
	m.StepsLeft = b - 1
	Fn12975(m, g, pu)
	a = m.M
	b = m.StepsLeft
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
b5:
	goto lR
b4:
	m.StepsLeft = b - 1
	Ls = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	rQ = Ls & 1073741823
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(c+rQ))))
	m.StepsLeft = b - 1
	Lu = Fn12410(m, c, rL, rQ+base.B2i32(Lt != 0), 1)
	a = m.M
	b = m.StepsLeft
	goto b5
lO:
	rP = eP
	FU = FR
	goto lQ
lS:
	pu = -1
	goto lT
jO:
	iM = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	Lx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = Lx
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+17)))
	if Ly == 0 {
		goto lU
	}
	LA = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+18)))
	if LA != 0 {
		goto lV
	}
	FW = 1
lW:
	m.StepsLeft = b - 1
	Fn12975(m, g, FW)
	a = m.M
	b = m.StepsLeft
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
lU:
	m.StepsLeft = b - 1
	Fn12975(m, g, 0)
	a = m.M
	b = m.StepsLeft
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
lV:
	FW = 2
	goto lW
lX:
	m.G0 = cT + 16
	*(*uint8)(unsafe.Add(a, uint32(e)+86)) = uint8(ba)
	cV = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	LY = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = LY
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+24)))
	if LZ&2 != 0 {
		goto lY
	}
lZ:
	*(*uint8)(unsafe.Add(a, uint32(cV)+18)) = uint8(base.B2i32(ba == 2))
	sn = 0
	*(*uint8)(unsafe.Add(a, uint32(cV)+17)) = uint8(base.B2i32(ba != sn))
	so = sn
l0:
	if so != 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	sp = 1
	sq = ba - sp
	if uint32(sp) < uint32(sq) {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	cW = Fn12432(m, g, 5, 11134896)
	a = m.M
	b = m.StepsLeft
	L6 = m.ExcPending
	if L6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+92)) = sq
	*(*int32)(unsafe.Add(a, uint32(cW)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(cW)+48)) = L3 + 4
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = u
	sr = 1
	ss = sr << (uint(u) % 32)
	L9 = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = int32(int64(ss) | int64(L9))
	if u == sr {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(g)))
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+16))
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb+u<<4)+4))
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(Mc)+9)))
	if Md == 0 {
		r = d
		o = e
		s = c
		p = h
		goto c
	}
	Me = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = int32(int64(Me) | int64(ss))
	r = d
	o = e
	s = c
	p = h
	goto c
af:
	goto lX
bI:
	eR = eR + 1
	goto jP
jQ:
	if iN != 0 {
		goto bI
	}
	ba = 0
	goto af
bJ:
	eS = eS + 1
	goto jR
jS:
	if iO != 0 {
		goto bJ
	}
	ba = 1
	goto af
jV:
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = 0
	d3 = 0
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eU == 45 {
		goto l1
	}
	switch eU - 43 {
	case 0:
		goto l2
	default:
		iY = c
		eW = eU
		FX = d3
	case 5:
		goto l3
	}
l4:
	if uint32((eW-58)&255) < 246 {
		goto R
	}
	if eW&255 == 48 {
		goto l5
	}
	aa = iY
	i0 = eW
l6:
	if 10 <= uint32((i0-48)&255) {
		J = d3
		goto m
	}
	FY = base.I64_extend_i32_u(i0) & 15
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if 9 < uint32((sb-48)&255) {
		J = FY
		goto m
	}
	FZ = FY*10 + base.I64_extend_i32_u(sb)&15
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if 9 < uint32((sc-48)&255) {
		J = FZ
		goto m
	}
	F0 = FZ*10 + base.I64_extend_i32_u(sc)&15
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if 9 < uint32((sd-48)&255) {
		J = F0
		goto m
	}
	F1 = F0*10 + base.I64_extend_i32_u(sd)&15
	se = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if 9 < uint32((se-48)&255) {
		J = F1
		goto m
	}
	F2 = F1*10 + base.I64_extend_i32_u(se)&15
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+5)))
	if 9 < uint32((sf-48)&255) {
		J = F2
		goto m
	}
	F3 = F2*10 + base.I64_extend_i32_u(sf)&15
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+6)))
	if 9 < uint32((sg-48)&255) {
		J = F3
		goto m
	}
	F4 = F3*10 + base.I64_extend_i32_u(sg)&15
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+7)))
	if 9 < uint32((sh-48)&255) {
		J = F4
		goto m
	}
	F5 = F4*10 + base.I64_extend_i32_u(sh)&15
	si = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if 9 < uint32((si-48)&255) {
		J = F5
		goto m
	}
	F6 = F5*10 + base.I64_extend_i32_u(si)&15
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if 9 < uint32((sj-48)&255) {
		J = F6
		goto m
	}
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+10)))
	if uint32((LX-48)&255) < 10 {
		goto R
	}
	J = F6*10 + base.I64_extend_i32_u(sj)&15
m:
	if 2147483647 < J+FX {
		goto R
	}
	if eU == 45 {
		goto l7
	}
	F7 = J
l8:
	sk = base.I32_wrap_i64(F7)
l9:
	*(*int32)(unsafe.Add(a, uint32(cT+12))) = sk
R:
	sl = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if uint32(sl) < 3 {
		goto ma
	}
	sm = 0
mb:
	ba = sm
	goto af
jU:
	if iP != 0 {
		goto jW
	}
	ba = 2
	goto af
ag:
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	iY = cU
	eW = LW
	FX = hp
	goto l4
l1:
	cU = c + 1
	hp = -1
	goto ag
l2:
	cU = c + 1
	hp = d3
	goto ag
l3:
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if LJ|32 != 120 {
		cU = c
		hp = d3
		goto ag
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(LK)+uint32(_consts[2]))))
	if LL&8 == 0 {
		cU = c
		hp = d3
		goto ag
	}
	aq = c
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = aq + 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	if eV == 48 {
		aq = rU
		goto mc
	}
	iQ = 0
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[2]))))
	if LM&8 == iQ {
		aH = iQ
		aI = iQ
		goto q
	}
	rV = 1
	rW = (int32(uint32(base.I32_extend8_s(eV<<(uint(rV)%32)))>>7)&9 + eV) & 15
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[2]))))
	if LN&8 == 0 {
		aH = rW
		aI = rV
		goto q
	}
	rX = 4
	rY = (int32(uint32(base.I32_extend8_s(iR<<1))>>7)&9+iR)&15 | rW<<(uint(rX)%32)
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(aq+rX))))
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+uint32(_consts[2]))))
	if LO&8 == 0 {
		goto md
	}
	rZ = (int32(uint32(base.I32_extend8_s(iS<<1))>>7)&9+iS)&15 | rY<<4
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+uint32(_consts[2]))))
	if LP&8 == 0 {
		aH = rZ
		aI = 3
		goto q
	}
	r0 = 4
	r1 = (int32(uint32(base.I32_extend8_s(iT<<1))>>7)&9+iT)&15 | rZ<<(uint(r0)%32)
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+uint32(_consts[2]))))
	if LQ&8 == 0 {
		aH = r1
		aI = r0
		goto q
	}
	r2 = 7
	r3 = (int32(uint32(base.I32_extend8_s(iU<<1))>>(uint(r2)%32))&9+iU)&15 | r1<<4
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aq+r2))))
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+uint32(_consts[2]))))
	if LR&8 == 0 {
		goto me
	}
	r4 = (int32(uint32(base.I32_extend8_s(iV<<1))>>7)&9+iV)&15 | r3<<4
	Fr = 8
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(aq+Fr))))
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[2]))))
	if LS&Fr == 0 {
		aH = r4
		aI = 6
		goto q
	}
	r5 = 7
	r6 = 9
	r7 = (int32(uint32(base.I32_extend8_s(iW<<1))>>(uint(r5)%32))&r6+iW)&15 | r4<<4
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aq+r6))))
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[2]))))
	if LT&8 == 0 {
		aH = r7
		aI = r5
		goto q
	}
	r8 = r7 << 4
	if r8 < 0 {
		goto R
	}
	aH = r8 | (int32(uint32(base.I32_extend8_s(iX<<1))>>7)&9+iX)&15
	aI = 8
q:
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(aI+rU+1))))
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(LU)+uint32(_consts[2]))))
	if LV&8 == 0 {
		sk = aH
		goto l9
	}
	goto R
md:
	aH = rY
	aI = 2
	goto q
me:
	aH = r3
	aI = 5
	goto q
l5:
	r9 = iY
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = r9 + 1
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if sa == 48 {
		r9 = iZ
		goto mf
	}
	aa = iZ
	i0 = sa
	goto l6
l7:
	F7 = 0 - J
	goto l8
ma:
	sm = sl & 255
	goto mb
lY:
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+17)))
	if L0 != base.B2i32(ba != 0) {
		so = 8
		goto l0
	}
	goto lZ
ah:
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	ja = cX
	eZ = Ms
	F8 = hq
	goto jE
jB:
	cX = c + 1
	hq = -1
	goto ah
jC:
	cX = c + 1
	hq = d4
	goto ah
jD:
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Mf|32 != 120 {
		cX = c
		hq = d4
		goto ah
	}
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(Mg)+uint32(_consts[2]))))
	if Mh&8 == 0 {
		cX = c
		hq = d4
		goto ah
	}
	ar = c
mg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	su = ar + 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	if eY == 48 {
		ar = su
		goto mg
	}
	i2 = 0
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[2]))))
	if Mi&8 == i2 {
		aJ = i2
		aK = i2
		goto r
	}
	sv = 1
	sw = (int32(uint32(base.I32_extend8_s(eY<<(uint(sv)%32)))>>7)&9 + eY) & 15
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[2]))))
	if Mj&8 == 0 {
		aJ = sw
		aK = sv
		goto r
	}
	sx = 4
	sy = (int32(uint32(base.I32_extend8_s(i3<<1))>>7)&9+i3)&15 | sw<<(uint(sx)%32)
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+sx))))
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[2]))))
	if Mk&8 == 0 {
		goto mh
	}
	sz = (int32(uint32(base.I32_extend8_s(i4<<1))>>7)&9+i4)&15 | sy<<4
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+5))))
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+uint32(_consts[2]))))
	if Ml&8 == 0 {
		aJ = sz
		aK = 3
		goto r
	}
	sA = 4
	sB = (int32(uint32(base.I32_extend8_s(i5<<1))>>7)&9+i5)&15 | sz<<(uint(sA)%32)
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+6))))
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[2]))))
	if Mm&8 == 0 {
		aJ = sB
		aK = sA
		goto r
	}
	sC = 7
	sD = (int32(uint32(base.I32_extend8_s(i6<<1))>>(uint(sC)%32))&9+i6)&15 | sB<<4
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+sC))))
	Mn = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[2]))))
	if Mn&8 == 0 {
		goto mi
	}
	sE = (int32(uint32(base.I32_extend8_s(i7<<1))>>7)&9+i7)&15 | sD<<4
	Fs = 8
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+Fs))))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+uint32(_consts[2]))))
	if Mo&Fs == 0 {
		aJ = sE
		aK = 6
		goto r
	}
	sF = 7
	sG = 9
	sH = (int32(uint32(base.I32_extend8_s(i8<<1))>>(uint(sF)%32))&sG+i8)&15 | sE<<4
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+sG))))
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+uint32(_consts[2]))))
	if Mp&8 == 0 {
		aJ = sH
		aK = sF
		goto r
	}
	sI = 0
	sJ = sH << 4
	if sJ < sI {
		ca = sI
		goto P
	}
	aJ = sJ | (int32(uint32(base.I32_extend8_s(i9<<1))>>7)&9+i9)&15
	aK = 8
r:
	sK = 0
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(aK+su+1))))
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(Mq)+uint32(_consts[2]))))
	if Mr&8 == sK {
		sW = aJ
		goto jJ
	}
	ca = sK
	goto P
mh:
	aJ = sy
	aK = 2
	goto r
mi:
	aJ = sD
	aK = 5
	goto r
jF:
	sL = ja
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = sL + 1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	if sM == 48 {
		sL = jb
		goto mj
	}
	ab = jb
	jc = sM
	goto jG
jH:
	Gi = 0 - K
	goto jI
jL:
	s0 = 57637072
	goto jM
jo:
	MI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	afV = int64(*(*int32)(unsafe.Add(a, uint32(MI)+80)))
	m.StepsLeft = b - 1
	Fn12975(m, g, afV)
	a = m.M
	b = m.StepsLeft
	MJ = m.ExcPending
	if MJ != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
ai:
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	jl = cY
	e2 = MX
	Gj = hr
	goto js
jp:
	cY = c + 1
	hr = -1
	goto ai
jq:
	cY = c + 1
	hr = d5
	goto ai
jr:
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if MK|32 != 120 {
		cY = c
		hr = d5
		goto ai
	}
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(ML)+uint32(_consts[2]))))
	if MM&8 == 0 {
		cY = c
		hr = d5
		goto ai
	}
	as = c
mk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s1 = as + 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(as+2))))
	if e1 == 48 {
		as = s1
		goto mk
	}
	jd = 0
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[2]))))
	if MN&8 == jd {
		aL = jd
		aM = jd
		goto s
	}
	s2 = 1
	s3 = (int32(uint32(base.I32_extend8_s(e1<<(uint(s2)%32)))>>7)&9 + e1) & 15
	je = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[2]))))
	if MO&8 == 0 {
		aL = s3
		aM = s2
		goto s
	}
	s4 = 4
	s5 = (int32(uint32(base.I32_extend8_s(je<<1))>>7)&9+je)&15 | s3<<(uint(s4)%32)
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(as+s4))))
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[2]))))
	if MP&8 == 0 {
		goto ml
	}
	s6 = (int32(uint32(base.I32_extend8_s(jf<<1))>>7)&9+jf)&15 | s5<<4
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(as+5))))
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[2]))))
	if MQ&8 == 0 {
		aL = s6
		aM = 3
		goto s
	}
	s7 = 4
	s8 = (int32(uint32(base.I32_extend8_s(jg<<1))>>7)&9+jg)&15 | s6<<(uint(s7)%32)
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(as+6))))
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[2]))))
	if MR&8 == 0 {
		aL = s8
		aM = s7
		goto s
	}
	s9 = 7
	ta = (int32(uint32(base.I32_extend8_s(jh<<1))>>(uint(s9)%32))&9+jh)&15 | s8<<4
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(as+s9))))
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[2]))))
	if MS&8 == 0 {
		goto mm
	}
	tb = (int32(uint32(base.I32_extend8_s(ji<<1))>>7)&9+ji)&15 | ta<<4
	Ft = 8
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(as+Ft))))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+uint32(_consts[2]))))
	if MT&Ft == 0 {
		aL = tb
		aM = 6
		goto s
	}
	tc = 7
	td = 9
	te = (int32(uint32(base.I32_extend8_s(jj<<1))>>(uint(tc)%32))&td+jj)&15 | tb<<4
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(as+td))))
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+uint32(_consts[2]))))
	if MU&8 == 0 {
		aL = te
		aM = tc
		goto s
	}
	tf = te << 4
	if tf < 0 {
		goto O
	}
	aL = tf | (int32(uint32(base.I32_extend8_s(jk<<1))>>7)&9+jk)&15
	aM = 8
s:
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+s1+1))))
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(MV)+uint32(_consts[2]))))
	if MW&8 == 0 {
		tr = aL
		goto jx
	}
	goto O
ml:
	aL = s5
	aM = 2
	goto s
mm:
	aL = ta
	aM = 5
	goto s
jt:
	tg = jl
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = tg + 1
	th = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if th == 48 {
		tg = jm
		goto mn
	}
	ac = jm
	jn = th
	goto ju
jv:
	Gt = 0 - L
	goto jw
jy:
	Gu = 1000000000
	M4 = *(*int32)(unsafe.Add(a, uint32(e3)+36))
	M5 = *(*int32)(unsafe.Add(a, uint32(e3)+32))
	Gv = base.I64_div_s(0-base.I64_extend_i32_s(cZ)<<10, base.I64_extend_i32_s(M4+M5))
	if Gu <= Gv {
		goto mo
	}
	Gw = Gv
mp:
	tu = base.I32_wrap_i64(Gw)
	goto jz
mo:
	Gw = Gu
	goto mp
i1:
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if M7&32 != 0 {
		goto mq
	}
	GA = 0
mr:
	m.StepsLeft = b - 1
	Fn12975(m, g, GA)
	a = m.M
	b = m.StepsLeft
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
mq:
	tv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+4))
	M8 = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tw)+4)) = M8
	M9 = *(*int32)(unsafe.Add(a, uint32(tw)))
	e4 = *(*int32)(unsafe.Add(a, uint32(M9)+228))
	jo = *(*int32)(unsafe.Add(a, uint32(e4)+24))
	if jo < 0 {
		goto ms
	}
	jp = jo
mt:
	tx = *(*int32)(unsafe.Add(a, uint32(e4)+28))
	if tx < jp {
		goto mu
	}
	ty = tx
mv:
	GA = base.I64_extend_i32_s(ty)
	goto mr
ms:
	Gx = 1000000000
	Na = *(*int32)(unsafe.Add(a, uint32(e4)+36))
	Nb = *(*int32)(unsafe.Add(a, uint32(e4)+32))
	Gy = base.I64_div_s(0-base.I64_extend_i32_s(jo)<<10, base.I64_extend_i32_s(Na+Nb))
	if Gx <= Gy {
		goto mw
	}
	Gz = Gy
mx:
	jp = base.I32_wrap_i64(Gz)
	goto mt
mw:
	Gz = Gx
	goto mx
mu:
	ty = jp
	goto mv
aj:
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	jz = c0
	e7 = Nq
	GB = hs
	goto i5
i2:
	c0 = c + 1
	hs = -1
	goto aj
i3:
	c0 = c + 1
	hs = d6
	goto aj
i4:
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Nd|32 != 120 {
		c0 = c
		hs = d6
		goto aj
	}
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(Ne)+uint32(_consts[2]))))
	if Nf&8 == 0 {
		c0 = c
		hs = d6
		goto aj
	}
	at = c
my:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = at + 1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	if e6 == 48 {
		at = tz
		goto my
	}
	jr = 0
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[2]))))
	if Ng&8 == jr {
		aN = jr
		aO = jr
		goto t
	}
	tA = 1
	tB = (int32(uint32(base.I32_extend8_s(e6<<(uint(tA)%32)))>>7)&9 + e6) & 15
	js = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(js)+uint32(_consts[2]))))
	if Nh&8 == 0 {
		aN = tB
		aO = tA
		goto t
	}
	tC = 4
	tD = (int32(uint32(base.I32_extend8_s(js<<1))>>7)&9+js)&15 | tB<<(uint(tC)%32)
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(at+tC))))
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+uint32(_consts[2]))))
	if Ni&8 == 0 {
		goto mz
	}
	tE = (int32(uint32(base.I32_extend8_s(jt<<1))>>7)&9+jt)&15 | tD<<4
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[2]))))
	if Nj&8 == 0 {
		aN = tE
		aO = 3
		goto t
	}
	tF = 4
	tG = (int32(uint32(base.I32_extend8_s(ju<<1))>>7)&9+ju)&15 | tE<<(uint(tF)%32)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+uint32(_consts[2]))))
	if Nk&8 == 0 {
		aN = tG
		aO = tF
		goto t
	}
	tH = 7
	tI = (int32(uint32(base.I32_extend8_s(jv<<1))>>(uint(tH)%32))&9+jv)&15 | tG<<4
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(at+tH))))
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[2]))))
	if Nl&8 == 0 {
		goto mA
	}
	tJ = (int32(uint32(base.I32_extend8_s(jw<<1))>>7)&9+jw)&15 | tI<<4
	Fu = 8
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(at+Fu))))
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[2]))))
	if Nm&Fu == 0 {
		aN = tJ
		aO = 6
		goto t
	}
	tK = 7
	tL = 9
	tM = (int32(uint32(base.I32_extend8_s(jx<<1))>>(uint(tK)%32))&tL+jx)&15 | tJ<<4
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(at+tL))))
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[2]))))
	if Nn&8 == 0 {
		aN = tM
		aO = tK
		goto t
	}
	tN = 0
	tO = tM << 4
	if tO < tN {
		cb = tN
		goto N
	}
	aN = tO | (int32(uint32(base.I32_extend8_s(jy<<1))>>7)&9+jy)&15
	aO = 8
t:
	tP = 0
	No = int32(*(*uint8)(unsafe.Add(a, uint32(aO+tz+1))))
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(No)+uint32(_consts[2]))))
	if Np&8 == tP {
		t1 = aN
		goto ja
	}
	cb = tP
	goto N
mz:
	aN = tD
	aO = 2
	goto t
mA:
	aN = tI
	aO = 5
	goto t
i6:
	tQ = jz
mB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = tQ + 1
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	if tR == 48 {
		tQ = jA
		goto mB
	}
	ad = jA
	jB = tR
	goto i7
i8:
	GL = 0 - N
	goto i9
jb:
	t2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+4))
	Ns = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t3)+4)) = Ns
	Nt = *(*int32)(unsafe.Add(a, uint32(t3)))
	cc = *(*int32)(unsafe.Add(a, uint32(Nt)+228))
	if c1 != 0 {
		goto mC
	}
mD:
	t5 = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	if t5 < 0 {
		goto mE
	}
mF:
	goto jc
mC:
	if c1 < 0 {
		goto mG
	}
	t4 = c1
mH:
	*(*int32)(unsafe.Add(a, uint32(cc)+28)) = t4
	goto mD
mG:
	Nu = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	Nv = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	afW = base.I64_div_s(0-base.I64_extend_i32_s(c1)<<10, base.I64_extend_i32_s(Nu+Nv))
	t4 = base.I32_wrap_i64(afW)
	goto mH
mE:
	Nw = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	Nx = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	afX = base.I64_div_s(0-base.I64_extend_i32_s(t5)<<10, base.I64_extend_i32_s(Nw+Nx))
	goto mF
jd:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = t7
	m.StepsLeft = b - 1
	NA = Fn12407(m, c, c2+12)
	a = m.M
	b = m.StepsLeft
	NB = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	jE = base.B2i32(NB != t7)
	goto bF
mI:
	jE = base.B2i32(c1 != t6)
	goto bF
aE:
	uf = cd + 1
	if uf != 8 {
		cd = uf
		goto je
	}
	goto mI
jg:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(t9)+uint32(_consts[3]))))
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(NF)+uint32(_consts[3]))))
	if ua != ub {
		ud = ua
		ue = ub
		goto jh
	}
	e9 = 1
	uc = t8 - e9
	if uint32(e9) < uint32(uc) {
		e8 = e8 + e9
		jD = jD + e9
		t8 = uc
		goto jf
	}
	goto bE
ji:
	GM = 32
	goto jj
jl:
	ui = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	NL = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ui)+4)) = NL
	jG = 1
	bb = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = 0
	afZ = int64(*(*uint8)(unsafe.Add(a, uint32(fa+4))))
	af0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fb = base.I32_wrap_i64(afZ | af0&56)
	fc = fb & 7
	if fc == jG {
		goto mJ
	}
	jI = 0
	NM = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+12)))
	if NM != 0 {
		jJ = jI
		jK = jI
		jL = jG
		jM = uj
		jN = jI
		goto b6
	}
	if fb&8 != 0 {
		goto mK
	}
	fd = 2
mL:
	if fb&16 != 0 {
		goto mM
	}
	uk = fd << 2
mN:
	NN = base.B2i32(2 < uint32(fc))
	if 2 < uint32(fc) {
		goto mO
	}
	ul = 0
mP:
	jJ = fd
	jK = uk | ul
	jL = 0
	jM = NN
	jN = base.B2i32(fc == 4)
b6:
	*(*uint8)(unsafe.Add(a, uint32(bb)+11)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(bb)+10)) = uint8(jJ)
	*(*uint8)(unsafe.Add(a, uint32(bb)+9)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(bb)+8)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint32(bb)+7)) = uint8(jL)
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+21)))
	NP = base.B2i32(fb&32 == 0) | NO&254
	*(*uint8)(unsafe.Add(a, uint32(bb)+21)) = uint8(NP)
	goto jm
mJ:
	jH = 0
	jJ = jH
	jK = jH
	jL = jG
	jM = uj
	jN = jH
	goto b6
mK:
	fd = 3
	goto mL
mM:
	uk = 12
	goto mN
mO:
	ul = fd
	goto mP
iS:
	af1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+82)))
	m.StepsLeft = b - 1
	Fn12975(m, g, af1)
	a = m.M
	b = m.StepsLeft
	NR = m.ExcPending
	if NR != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
bC:
	NX = int32(*(*uint8)(unsafe.Add(a, uint32(fe+(c+1)))))
	up = NX
	fe = fe + 1
	goto iT
iU:
	if jP != 0 {
		goto bC
	}
	c3 = 1
	goto aD
bD:
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(c+1+fg))))
	ff = NW
	fg = fg + 1
	goto iV
iW:
	if ff != 0 {
		goto bD
	}
	c3 = 2
	goto aD
iX:
	NZ = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(NZ)+20))
	if fh != 0 {
		goto mQ
	}
mR:
	*(*uint8)(unsafe.Add(a, uint32(ce)+82)) = uint8(c3)
b7:
	goto iY
mQ:
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+81)))
	if N0 != 0 {
		goto mS
	}
mT:
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8582933, 0)
	a = m.M
	b = m.StepsLeft
	N2 = m.ExcPending
	if N2 != 0 {
		goto a
	}
	goto b7
mU:
	N3 = *(*int32)(unsafe.Add(a, uint32(fh)+16))
	if N3 != 0 {
		goto mV
	}
	m.StepsLeft = b - 1
	Fn12346(m, fh)
	a = m.M
	b = m.StepsLeft
	N5 = m.ExcPending
	if N5 != 0 {
		goto a
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	*(*int32)(unsafe.Add(a, uint32(N6)+20)) = 0
	m.StepsLeft = b - 1
	Fn12317(m, ce)
	a = m.M
	b = m.StepsLeft
	N7 = m.ExcPending
	if N7 != 0 {
		goto a
	}
	goto mR
mS:
	N1 = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+8)))
	if N1 == 0 {
		goto mU
	}
	goto mT
mV:
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8653180, 0)
	a = m.M
	b = m.StepsLeft
	N4 = m.ExcPending
	if N4 != 0 {
		goto a
	}
	goto b7
iO:
	N8 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn12973(m, g, N8)
	a = m.M
	b = m.StepsLeft
	N9 = m.ExcPending
	if N9 != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
bB:
	Og = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn12238(m, Og)
	a = m.M
	b = m.StepsLeft
	Oh = m.ExcPending
	if Oh != 0 {
		goto a
	}
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Oi != 0 {
		goto mW
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	j = d
	i = e
	k = c
	l = h
	goto b
iP:
	Oe = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if Oe != 0 {
		goto bB
	}
	goto iQ
mW:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Oj = Fn12256(m, 8527715, d+16)
	a = m.M
	b = m.StepsLeft
	Ok = m.ExcPending
	if Ok != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = Oj
	j = d
	i = e
	k = c
	l = h
	goto b
ix:
	af2 = int64(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	m.StepsLeft = b - 1
	Fn12975(m, g, af2-1)
	a = m.M
	b = m.StepsLeft
	Ol = m.ExcPending
	if Ol != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
iy:
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8583035, 0)
	a = m.M
	b = m.StepsLeft
	On = m.ExcPending
	if On != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
iz:
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	d7 = 0
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fi == 45 {
		goto mX
	}
	switch fi - 43 {
	case 0:
		goto mY
	default:
		jY = c
		fk = fi
		GN = d7
	case 5:
		goto mZ
	}
m0:
	if uint32((fk-58)&255) < 246 {
		goto S
	}
	if fk&255 == 48 {
		goto m1
	}
	ae = jY
	j0 = fk
m2:
	if 10 <= uint32((j0-48)&255) {
		O = d7
		goto n
	}
	GO = base.I64_extend_i32_u(j0) & 15
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 9 < uint32((uK-48)&255) {
		O = GO
		goto n
	}
	GP = GO*10 + base.I64_extend_i32_u(uK)&15
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if 9 < uint32((uL-48)&255) {
		O = GP
		goto n
	}
	GQ = GP*10 + base.I64_extend_i32_u(uL)&15
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if 9 < uint32((uM-48)&255) {
		O = GQ
		goto n
	}
	GR = GQ*10 + base.I64_extend_i32_u(uM)&15
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if 9 < uint32((uN-48)&255) {
		O = GR
		goto n
	}
	GS = GR*10 + base.I64_extend_i32_u(uN)&15
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	if 9 < uint32((uO-48)&255) {
		O = GS
		goto n
	}
	GT = GS*10 + base.I64_extend_i32_u(uO)&15
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if 9 < uint32((uP-48)&255) {
		O = GT
		goto n
	}
	GU = GT*10 + base.I64_extend_i32_u(uP)&15
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+7)))
	if 9 < uint32((uQ-48)&255) {
		O = GU
		goto n
	}
	GV = GU*10 + base.I64_extend_i32_u(uQ)&15
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if 9 < uint32((uR-48)&255) {
		O = GV
		goto n
	}
	GW = GV*10 + base.I64_extend_i32_u(uR)&15
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if 9 < uint32((uS-48)&255) {
		O = GW
		goto n
	}
	OD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+10)))
	if uint32((OD-48)&255) < 10 {
		goto S
	}
	O = GW*10 + base.I64_extend_i32_u(uS)&15
n:
	if 2147483647 < O+GN {
		goto S
	}
	if fi == 45 {
		goto m3
	}
	GX = O
m4:
	uT = base.I32_wrap_i64(GX)
m5:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = uT
S:
	OE = *(*int32)(unsafe.Add(a, uint32(d)+520))
	j4 = OE
	goto iH
ak:
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	jY = c4
	fk = OC
	GN = ht
	goto m0
mX:
	c4 = c + 1
	ht = -1
	goto ak
mY:
	c4 = c + 1
	ht = d7
	goto ak
mZ:
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Op|32 != 120 {
		c4 = c
		ht = d7
		goto ak
	}
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(Oq)+uint32(_consts[2]))))
	if Or&8 == 0 {
		c4 = c
		ht = d7
		goto ak
	}
	au = c
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = au + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	if fj == 48 {
		au = ut
		goto m6
	}
	jQ = 0
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[2]))))
	if Os&8 == jQ {
		aP = jQ
		aQ = jQ
		goto u
	}
	uu = 1
	uv = (int32(uint32(base.I32_extend8_s(fj<<(uint(uu)%32)))>>7)&9 + fj) & 15
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+uint32(_consts[2]))))
	if Ot&8 == 0 {
		aP = uv
		aQ = uu
		goto u
	}
	uw = 4
	ux = (int32(uint32(base.I32_extend8_s(jR<<1))>>7)&9+jR)&15 | uv<<(uint(uw)%32)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(au+uw))))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[2]))))
	if Ou&8 == 0 {
		goto m7
	}
	uy = (int32(uint32(base.I32_extend8_s(jS<<1))>>7)&9+jS)&15 | ux<<4
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[2]))))
	if Ov&8 == 0 {
		aP = uy
		aQ = 3
		goto u
	}
	uz = 4
	uA = (int32(uint32(base.I32_extend8_s(jT<<1))>>7)&9+jT)&15 | uy<<(uint(uz)%32)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[2]))))
	if Ow&8 == 0 {
		aP = uA
		aQ = uz
		goto u
	}
	uB = 7
	uC = (int32(uint32(base.I32_extend8_s(jU<<1))>>(uint(uB)%32))&9+jU)&15 | uA<<4
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(au+uB))))
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+uint32(_consts[2]))))
	if Ox&8 == 0 {
		goto m8
	}
	uD = (int32(uint32(base.I32_extend8_s(jV<<1))>>7)&9+jV)&15 | uC<<4
	Fv = 8
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(au+Fv))))
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[2]))))
	if Oy&Fv == 0 {
		aP = uD
		aQ = 6
		goto u
	}
	uE = 7
	uF = 9
	uG = (int32(uint32(base.I32_extend8_s(jW<<1))>>(uint(uE)%32))&uF+jW)&15 | uD<<4
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(au+uF))))
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+uint32(_consts[2]))))
	if Oz&8 == 0 {
		aP = uG
		aQ = uE
		goto u
	}
	uH = uG << 4
	if uH < 0 {
		goto S
	}
	aP = uH | (int32(uint32(base.I32_extend8_s(jX<<1))>>7)&9+jX)&15
	aQ = 8
u:
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+ut+1))))
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(OA)+uint32(_consts[2]))))
	if OB&8 == 0 {
		uT = aP
		goto m5
	}
	goto S
m7:
	aP = ux
	aQ = 2
	goto u
m8:
	aP = uC
	aQ = 5
	goto u
m1:
	uI = jY
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = uI + 1
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if uJ == 48 {
		uI = jZ
		goto m9
	}
	ae = jZ
	j0 = uJ
	goto m2
m3:
	GX = 0 - O
	goto m4
iA:
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = uV
	m.StepsLeft = b - 1
	OH = Fn12407(m, c, c5+12)
	a = m.M
	b = m.StepsLeft
	OI = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	j3 = base.B2i32(OI != uV)
	goto bz
na:
	j3 = 1
	goto bz
aC:
	u4 = cf + 1
	if u4 != 8 {
		cf = u4
		goto iB
	}
	goto na
iD:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[3]))))
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(OM)+uint32(_consts[3]))))
	if uY != uZ {
		u1 = uY
		u2 = uZ
		goto iE
	}
	fm = 1
	u0 = uW - fm
	if uint32(fm) < uint32(u0) {
		fl = fl + fm
		j2 = j2 + fm
		uW = u0
		goto iC
	}
	goto by
iF:
	u3 = uU
	goto iG
iI:
	u5 = j5
	goto iJ
iL:
	u8 = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	OS = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(u8)+4)) = OS
	j8 = 1
	bc = *(*int32)(unsafe.Add(a, uint32(u8)))
	u9 = 0
	af3 = int64(*(*uint8)(unsafe.Add(a, uint32(fn+4))))
	af4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fo = base.I32_wrap_i64(af3 | af4&56)
	fp = fo & 7
	if fp == j8 {
		goto nb
	}
	ka = 0
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+12)))
	if OT != 0 {
		kb = ka
		kc = ka
		kd = j8
		ke = u9
		kf = ka
		goto b8
	}
	if fo&8 != 0 {
		goto nc
	}
	fq = 2
nd:
	if fo&16 != 0 {
		goto ne
	}
	va = fq << 2
nf:
	OU = base.B2i32(2 < uint32(fp))
	if 2 < uint32(fp) {
		goto ng
	}
	vb = 0
nh:
	kb = fq
	kc = va | vb
	kd = 0
	ke = OU
	kf = base.B2i32(fp == 4)
b8:
	*(*uint8)(unsafe.Add(a, uint32(bc)+11)) = uint8(kc)
	*(*uint8)(unsafe.Add(a, uint32(bc)+10)) = uint8(kb)
	*(*uint8)(unsafe.Add(a, uint32(bc)+9)) = uint8(kf)
	*(*uint8)(unsafe.Add(a, uint32(bc)+8)) = uint8(ke)
	*(*uint8)(unsafe.Add(a, uint32(bc)+7)) = uint8(kd)
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+21)))
	OW = base.B2i32(fo&32 == 0) | OV&254
	*(*uint8)(unsafe.Add(a, uint32(bc)+21)) = uint8(OW)
	goto iM
nb:
	j9 = 0
	kb = j9
	kc = j9
	kd = j8
	ke = u9
	kf = j9
	goto b8
nc:
	fq = 3
	goto nd
ne:
	va = 12
	goto nf
ng:
	vb = fq
	goto nh
ij:
	m.StepsLeft = b - 1
	Fn12974(m, g, p5)
	a = m.M
	b = m.StepsLeft
	OX = m.ExcPending
	if OX != 0 {
		goto a
	}
	af5 = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	af6 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	Fn12975(m, g, base.I64_extend_i32_u(base.B2i32(af5&af6 != 0)))
	a = m.M
	b = m.StepsLeft
	OY = m.ExcPending
	if OY != 0 {
		goto a
	}
	r = d
	o = e
	s = c
	p = h
	goto c
ik:
	cJ = GY
	goto il
im:
	vf = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = vf
	m.StepsLeft = b - 1
	O2 = Fn12407(m, c, c6+12)
	a = m.M
	b = m.StepsLeft
	O3 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	ki = base.B2i32(O3 != vf)
	goto bx
ni:
	ki = ve
	goto bx
aB:
	vn = cg + 1
	if vn != 8 {
		cg = vn
		goto in
	}
	goto ni
ip:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(vh)+uint32(_consts[3]))))
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(O7)+uint32(_consts[3]))))
	if vi != vj {
		vl = vi
		vm = vj
		goto iq
	}
	fs = 1
	vk = vg - fs
	if uint32(fs) < uint32(vk) {
		fr = fr + fs
		kh = kh + fs
		vg = vk
		goto io
	}
	goto bw
ir:
	GZ = 0
	G1 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if base.B2i32(base.B2i32(cJ&1 == GZ) == 0)&base.B2i32(G1&268435456 != GZ) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cJ | G1
	goto C
is:
	G2 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+528)) = G2
	*(*int64)(unsafe.Add(a, uint32(e)+520)) = G2
	goto C
iu:
	if kj != 0 {
		goto iv
	}
	m.StepsLeft = b - 1
	Fn12317(m, e)
	a = m.M
	b = m.StepsLeft
	Pb = m.ExcPending
	if Pb != 0 {
		goto a
	}
	goto C
hW:
	fv = fu
	goto bu
hX:
	vr = int32(*(*int16)(unsafe.Add(a, uint32(av)+34)))
	if 0 < vr {
		vt = vr
		goto hZ
	}
	goto hY
h0:
	vu = 8634451
	goto h1
h3:
	vw = 0
	kk = vw
	kl = vw
	goto bv
h4:
	vI = fx + 1
	goto ih
h5:
	kk = 1
	kl = 2
	goto bv
h6:
	vy = 3
	goto h7
h9:
	vB = km + 1
	if fy != vB {
		km = vB
		kn = kn + 2
		goto h8
	}
	fA = fy + 1
	goto aA
ia:
	vD = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	Pt = Fn24556(m, vD)
	a = m.M
	b = m.StepsLeft
	vG = Pt + vD + 1
	goto id
ib:
	Pv = *(*int32)(unsafe.Add(a, uint32(vE<<2)+uint32(_consts[39])))
	vF = Pv
	goto ic
ie:
	Px = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	vH = Px
	goto ig
nj:
	r = d
	o = e
	s = c
	p = h
	goto c
aa:
	v7 = fB + 1
	Qn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v7 < Qn {
		fB = v7
		goto hQ
	}
	goto nj
bt:
	kv = fB << 4
	vP = *(*int32)(unsafe.Add(a, uint32(vL+kv)+12))
	vQ = vP + 8
	vR = *(*int32)(unsafe.Add(a, uint32(vP)+12))
	if vR == 0 {
		ky = vQ
		goto b9
	}
	vS = vR
	kw = vQ
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = vS - 1
	vU = kw + 8
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(vU)))
	if kx == 0 {
		ky = kw
		goto b9
	}
	vV = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	PD = int32(*(*uint16)(unsafe.Add(a, uint32(vV)+34)))
	if PD != 0 {
		vU = kx
		goto nl
	}
	PE = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = PE
	m.StepsLeft = b - 1
	U = Fn12414(m, e, 9014477, d+96)
	a = m.M
	b = m.StepsLeft
	PF = m.ExcPending
	if PF != 0 {
		goto a
	}
	if U == 0 {
		goto al
	}
	vW = 0
	m.StepsLeft = b - 1
	PG = Fn12278(m, e, U, -1, 144, vW, d+520, vW)
	a = m.M
	b = m.StepsLeft
	PH = m.ExcPending
	if PH != 0 {
		goto a
	}
	PI = *(*int32)(unsafe.Add(a, uint32(d)+520))
	m.StepsLeft = b - 1
	PJ = Fn12284(m, PI)
	a = m.M
	b = m.StepsLeft
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	PL = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(PL) <= uint32(U) {
		goto ca
	}
	PM = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(PM) <= uint32(U) {
		goto nm
	}
	PO = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(U) < uint32(PO) {
		goto ca
	}
	PP = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(U))) = PP
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = U
al:
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if P2 != 0 {
		goto nn
	}
no:
	P6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P7 = *(*int32)(unsafe.Add(a, uint32(P6+kv)+12))
	vX = P7 + 8
	if vT != 0 {
		vS = vT
		kw = vX
		goto nk
	}
	ky = vX
b9:
	vY = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	if vY == 0 {
		goto aa
	}
	kz = vY
np:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(kz)+8))
	if c == 0 {
		goto cb
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if vZ == 0 {
		goto aK
	}
	kA = c
	kB = vZ
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if kC == v0 {
		goto nr
	}
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+uint32(_consts[3]))))
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(v0)+uint32(_consts[3]))))
	if P8 != P9 {
		goto aK
	}
ns:
	v1 = 1
	kA = kA + v1
	kB = kB + v1
	goto nq
hS:
	if ku != 0 {
		goto hT
	}
	goto bt
ca:
	PQ = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if PQ != 0 {
		goto nt
	}
	PS = *(*int32)(unsafe.Add(a, _consts[4]))
	if PS != 0 {
		goto nu
	}
nv:
	P0 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[P0].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	P1 = m.ExcPending
	if P1 != 0 {
		goto a
	}
	goto al
nm:
	PN = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(U))) = PN
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = U
	goto al
nt:
	m.StepsLeft = b - 1
	Fn12231(m, e, U)
	a = m.M
	b = m.StepsLeft
	PR = m.ExcPending
	if PR != 0 {
		goto a
	}
	goto al
nu:
	PT = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	PU = m.T0[PT].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	PV = m.ExcPending
	if PV != 0 {
		goto a
	}
	PW = 57636660
	PX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = PX - PU
	PY = 57636696
	PZ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = PZ - 1
	goto nv
nn:
	P3 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	m.StepsLeft = b - 1
	Fn12290(m, P3, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	P4 = m.ExcPending
	if P4 != 0 {
		goto a
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(P5)+12)) = 7
	goto no
aK:
	v6 = *(*int32)(unsafe.Add(a, uint32(kz)))
	if v6 != 0 {
		kz = v6
		goto np
	}
	goto aa
cb:
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+43)))
	switch Qa - 1 {
	case 0:
		goto nw
	case 1:
		kD = 8416815
		goto cc
	default:
	}
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+29)))
	if Qb&16 != 0 {
		goto nx
	}
	v2 = 8710598
ny:
	kD = v2
cc:
	Qc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc+kv)))
	V = *(*int32)(unsafe.Add(a, uint32(ci)))
	if V == 0 {
		goto nz
	}
	bd = 0
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if kE == bd {
		goto nA
	}
	if kE&223 != 83 {
		goto nB
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if kF == 0 {
		goto nC
	}
	if kF&223 != 81 {
		goto nD
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if kG == 0 {
		goto nE
	}
	if kG&223 != 76 {
		goto nF
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if kH == 0 {
		goto nG
	}
	if kH&223 != 73 {
		goto nH
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if kI == 0 {
		goto nI
	}
	if kI&223 != 84 {
		goto nJ
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if kJ == 0 {
		goto nK
	}
	if kJ&223 != 69 {
		goto nL
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	if kK == 0 {
		goto nM
	}
	if kK == 95 {
		goto nN
	}
	bF = kK + 11112448
	bG = 8820023
H:
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	be = bG
	bf = Qe
A:
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(Qf)+uint32(_consts[3]))))
	if bf != Qg {
		c7 = V
		goto T
	}
nN:
	fC = 7
nO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(V+fC))))
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+uint32(_consts[40]))))
	if kL == v3 {
		goto nP
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[3]))))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(v3)+uint32(_consts[3]))))
	if Qh == Qi {
		goto cd
	}
	fD = 7
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(V+fD))))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[41]))))
	if kM == v4 {
		goto nR
	}
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[3]))))
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(v4)+uint32(_consts[3]))))
	if Qj != Qk {
		c7 = V
		goto T
	}
nS:
	fD = fD + 1
	goto nQ
nr:
	if kC != 0 {
		goto ns
	}
	goto cb
nw:
	kD = 8624589
	goto cc
nx:
	v2 = 8416093
	goto ny
T:
	Ql = int32(*(*int16)(unsafe.Add(a, uint32(ci)+34)))
	v5 = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	kN = 1
	*(*int32)(unsafe.Add(a, uint32(d+84))) = int32(uint32(v5)>>16) & kN
	*(*int32)(unsafe.Add(a, uint32(d+80))) = int32(uint32(v5)>>7) & kN
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Ql
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = kD
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Qd
	m.StepsLeft = b - 1
	Fn12978(m, g, kN, 8634464, d - -64)
	a = m.M
	b = m.StepsLeft
	Qm = m.ExcPending
	if Qm != 0 {
		goto a
	}
	goto aK
nz:
	c7 = 0
	goto T
nA:
	be = 8820017
	bf = bd
	goto A
nB:
	bF = kE + 11112448
	bG = 8820017
	goto H
nC:
	be = 8820018
	bf = bd
	goto A
nD:
	bF = kF + 11112448
	bG = 8820018
	goto H
nE:
	be = 8820019
	bf = bd
	goto A
nF:
	bF = kG + 11112448
	bG = 8820019
	goto H
nG:
	be = 8820020
	bf = bd
	goto A
nH:
	bF = kH + 11112448
	bG = 8820020
	goto H
nI:
	be = 8820021
	bf = bd
	goto A
nJ:
	bF = kI + 11112448
	bG = 8820021
	goto H
nK:
	be = 8820022
	bf = bd
	goto A
nL:
	bF = kJ + 11112448
	bG = 8820022
	goto H
nM:
	be = 8820023
	bf = bd
	goto A
cd:
	fC = fC + 1
	goto nO
nP:
	if kL != 0 {
		goto cd
	}
	c7 = 8817241
	goto T
nR:
	if kM != 0 {
		goto nS
	}
	c7 = 8817222
	goto T
bs:
	wf = we
	goto hO
br:
	m.StepsLeft = b - 1
	Qt = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	wd = Qt & 1073741823
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(c+wd))))
	m.StepsLeft = b - 1
	Qv = Fn12410(m, c, v8, wd+base.B2i32(Qu != 0), 1)
	a = m.M
	b = m.StepsLeft
	we = Qv
	goto bs
hL:
	wb = c8
	G6 = G3
	wc = c + c8
	goto hN
bq:
	wn = wm
	goto hI
bp:
	m.StepsLeft = b - 1
	QC = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	wl = QC & 1073741823
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(c+wl))))
	m.StepsLeft = b - 1
	QE = Fn12410(m, c, wg, wl+base.B2i32(QD != 0), 1)
	a = m.M
	b = m.StepsLeft
	wm = QE
	goto bq
hF:
	wj = c9
	Hb = G8
	wk = c + c9
	goto hH
bo:
	wv = wu
	goto hu
bn:
	m.StepsLeft = b - 1
	QL = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	wt = QL & 1073741823
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(c+wt))))
	m.StepsLeft = b - 1
	QN = Fn12410(m, c, wo, wt+base.B2i32(QM != 0), 1)
	a = m.M
	b = m.StepsLeft
	wu = QN
	goto bo
hr:
	wr = da
	Hf = Hc
	ws = c + da
	goto ht
hv:
	m.StepsLeft = b - 1
	QP = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	QQ = m.ExcPending
	if QQ != 0 {
		goto a
	}
	if QP != 0 {
		pv = -1
		goto hx
	}
	goto hw
hy:
	m.StepsLeft = b - 1
	QS = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	QT = m.ExcPending
	if QT != 0 {
		goto a
	}
	if QS != 0 {
		goto F
	}
	goto hz
hA:
	m.StepsLeft = b - 1
	QV = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	QW = m.ExcPending
	if QW != 0 {
		goto a
	}
	if QV != 0 {
		Hi = -1
		goto hC
	}
	goto hB
bm:
	wD = wC
	goto hd
bl:
	m.StepsLeft = b - 1
	Q3 = Fn24563(m, c, 8927318)
	a = m.M
	b = m.StepsLeft
	wB = Q3 & 1073741823
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+wB))))
	m.StepsLeft = b - 1
	Q5 = Fn12410(m, c, ww, wB+base.B2i32(Q4 != 0), 1)
	a = m.M
	b = m.StepsLeft
	wC = Q5
	goto bm
ha:
	wz = db
	Hm = Hj
	wA = c + db
	goto hc
he:
	m.StepsLeft = b - 1
	Q7 = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	Q8 = m.ExcPending
	if Q8 != 0 {
		goto a
	}
	if Q7 != 0 {
		goto Z
	}
	goto hf
hg:
	Hn = d8
	goto hh
hi:
	Ho = hu
	goto hj
hk:
	hv = Ho
	goto hl
hm:
	m.StepsLeft = b - 1
	Ra = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	if Ra != 0 {
		Hp = -1
		goto ho
	}
	goto hn
am:
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	ll = dc
	fG = Rq
	Hq = hw
	goto gW
gT:
	dc = c + 1
	hw = -1
	goto am
gU:
	dc = c + 1
	hw = d9
	goto am
gV:
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Rd|32 != 120 {
		dc = c
		hw = d9
		goto am
	}
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(Re)+uint32(_consts[2]))))
	if Rf&8 == 0 {
		dc = c
		hw = d9
		goto am
	}
	aw = c
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wF = aw + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if fF == 48 {
		aw = wF
		goto nT
	}
	ld = 0
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[2]))))
	if Rg&8 == ld {
		aS = ld
		aT = ld
		goto v
	}
	wG = 1
	wH = (int32(uint32(base.I32_extend8_s(fF<<(uint(wG)%32)))>>7)&9 + fF) & 15
	le = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(le)+uint32(_consts[2]))))
	if Rh&8 == 0 {
		aS = wH
		aT = wG
		goto v
	}
	wI = 4
	wJ = (int32(uint32(base.I32_extend8_s(le<<1))>>7)&9+le)&15 | wH<<(uint(wI)%32)
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aw+wI))))
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+uint32(_consts[2]))))
	if Ri&8 == 0 {
		goto nU
	}
	wK = (int32(uint32(base.I32_extend8_s(lf<<1))>>7)&9+lf)&15 | wJ<<4
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+uint32(_consts[2]))))
	if Rj&8 == 0 {
		aS = wK
		aT = 3
		goto v
	}
	wL = 4
	wM = (int32(uint32(base.I32_extend8_s(lg<<1))>>7)&9+lg)&15 | wK<<(uint(wL)%32)
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+uint32(_consts[2]))))
	if Rk&8 == 0 {
		aS = wM
		aT = wL
		goto v
	}
	wN = 7
	wO = (int32(uint32(base.I32_extend8_s(lh<<1))>>(uint(wN)%32))&9+lh)&15 | wM<<4
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aw+wN))))
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[2]))))
	if Rl&8 == 0 {
		goto nV
	}
	wP = (int32(uint32(base.I32_extend8_s(li<<1))>>7)&9+li)&15 | wO<<4
	Fw = 8
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aw+Fw))))
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[2]))))
	if Rm&Fw == 0 {
		aS = wP
		aT = 6
		goto v
	}
	wQ = 7
	wR = 9
	wS = (int32(uint32(base.I32_extend8_s(lj<<1))>>(uint(wQ)%32))&wR+lj)&15 | wP<<4
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aw+wR))))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[2]))))
	if Rn&8 == 0 {
		aS = wS
		aT = wQ
		goto v
	}
	wT = 0
	wU = wS << 4
	if wU < wT {
		cj = wT
		goto M
	}
	aS = wU | (int32(uint32(base.I32_extend8_s(lk<<1))>>7)&9+lk)&15
	aT = 8
v:
	wV = 0
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(aT+wF+1))))
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(Ro)+uint32(_consts[2]))))
	if Rp&8 == wV {
		w7 = aS
		goto g1
	}
	cj = wV
	goto M
nU:
	aS = wJ
	aT = 2
	goto v
nV:
	aS = wO
	aT = 5
	goto v
gX:
	wW = ll
nW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = wW + 1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	if wX == 48 {
		wW = lm
		goto nW
	}
	af = lm
	ln = wX
	goto gY
gZ:
	HA = 0 - P
	goto g0
g2:
	w8 = dd
	goto g3
g4:
	w9 = e
	goto g5
g6:
	xa = 7827
	goto g7
gu:
	lz = 65534
	goto gE
an:
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	lw = de
	fJ = RH
	HB = hx
	goto gy
gv:
	de = c + 1
	hx = -1
	goto an
gw:
	de = c + 1
	hx = ea
	goto an
gx:
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Ru|32 != 120 {
		de = c
		hx = ea
		goto an
	}
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(Rv)+uint32(_consts[2]))))
	if Rw&8 == 0 {
		de = c
		hx = ea
		goto an
	}
	ax = c
nX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = ax + 1
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ax+2))))
	if fI == 48 {
		ax = xb
		goto nX
	}
	lo = 0
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+uint32(_consts[2]))))
	if Rx&8 == lo {
		aU = lo
		aV = lo
		goto w
	}
	xc = 1
	xd = (int32(uint32(base.I32_extend8_s(fI<<(uint(xc)%32)))>>7)&9 + fI) & 15
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[2]))))
	if Ry&8 == 0 {
		aU = xd
		aV = xc
		goto w
	}
	xe = 4
	xf = (int32(uint32(base.I32_extend8_s(lp<<1))>>7)&9+lp)&15 | xd<<(uint(xe)%32)
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(ax+xe))))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(lq)+uint32(_consts[2]))))
	if Rz&8 == 0 {
		goto nY
	}
	xg = (int32(uint32(base.I32_extend8_s(lq<<1))>>7)&9+lq)&15 | xf<<4
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ax+5))))
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+uint32(_consts[2]))))
	if RA&8 == 0 {
		aU = xg
		aV = 3
		goto w
	}
	xh = 4
	xi = (int32(uint32(base.I32_extend8_s(lr<<1))>>7)&9+lr)&15 | xg<<(uint(xh)%32)
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ax+6))))
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[2]))))
	if RB&8 == 0 {
		aU = xi
		aV = xh
		goto w
	}
	xj = 7
	xk = (int32(uint32(base.I32_extend8_s(ls<<1))>>(uint(xj)%32))&9+ls)&15 | xi<<4
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ax+xj))))
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[2]))))
	if RC&8 == 0 {
		goto nZ
	}
	xl = (int32(uint32(base.I32_extend8_s(lt<<1))>>7)&9+lt)&15 | xk<<4
	Fx = 8
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ax+Fx))))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(lu)+uint32(_consts[2]))))
	if RD&Fx == 0 {
		aU = xl
		aV = 6
		goto w
	}
	xm = 7
	xn = 9
	xo = (int32(uint32(base.I32_extend8_s(lu<<1))>>(uint(xm)%32))&xn+lu)&15 | xl<<4
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ax+xn))))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(lv)+uint32(_consts[2]))))
	if RE&8 == 0 {
		aU = xo
		aV = xm
		goto w
	}
	xp = xo << 4
	if xp < 0 {
		goto L
	}
	aU = xp | (int32(uint32(base.I32_extend8_s(lv<<1))>>7)&9+lv)&15
	aV = 8
w:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(aV+xb+1))))
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(RF)+uint32(_consts[2]))))
	if RG&8 == 0 {
		xB = aU
		goto gD
	}
	goto L
nY:
	aU = xf
	aV = 2
	goto w
nZ:
	aU = xk
	aV = 5
	goto w
gz:
	xq = lw
n0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = xq + 1
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	if xr == 48 {
		xq = lx
		goto n0
	}
	ag = lx
	ly = xr
	goto gA
gB:
	HL = 0 - Q
	goto gC
gF:
	RK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lC = RK - 1
	goto gG
gH:
	xD = fL & 1
	xE = xD | 2
	bg = u
	fO = y
	fP = 0
n1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == 1 {
		fR = fO
		lS = fP
		goto ce
	}
	m.StepsLeft = b - 1
	Fn12843(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	RL = m.ExcPending
	if RL != 0 {
		goto a
	}
	xF = bg << 4
	RM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	RN = *(*int32)(unsafe.Add(a, uint32(xF+RM)+12))
	xG = *(*int32)(unsafe.Add(a, uint32(RN)+16))
	if xG == 0 {
		fR = fO
		lS = fP
		goto ce
	}
	lD = xG
	cl = fO
	cm = fP
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+43)))
	if RO != 0 {
		bK = cl
		bL = cm
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bh != 0 {
		goto n3
	}
n4:
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+38)))
	xI = 0
	lL = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if lL != 0 {
		goto n5
	}
	fQ = xH
	xN = xI
n6:
	RT = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	lO = 0
	if base.B2i32(RT&256|fL&65536 == lO)&(base.B2i32(lL == lO)|base.B2i32(lO <= base.I32_extend16_s(fQ))) != 0 {
		bK = cl
		bL = cm
		goto U
	}
	lP = cm + 1
	if lP == 2 {
		goto n7
	}
n8:
	m.StepsLeft = b - 1
	Fn12835(m, l0, fN, bg, bH, 113)
	a = m.M
	b = m.StepsLeft
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	if 0 <= base.I32_extend16_s(fQ) {
		goto n9
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	R0 = Fn12703(m, g, 35, fN, xE+RZ)
	a = m.M
	b = m.StepsLeft
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
oa:
	xQ = xN + cl + 1
	R2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R3 = *(*int32)(unsafe.Add(a, uint32(R2+xF)))
	R4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = R4
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = R3
	m.StepsLeft = b - 1
	xR = Fn12414(m, e, 9014555, d+464)
	a = m.M
	b = m.StepsLeft
	R5 = m.ExcPending
	if R5 != 0 {
		goto a
	}
	if xD != 0 {
		goto ob
	}
	m.StepsLeft = b - 1
	Sc = Fn12834(m, g, 152, lB, fM, 0, xR, -7)
	a = m.M
	b = m.StepsLeft
	Sd = m.ExcPending
	if Sd != 0 {
		goto a
	}
	bK = xQ
	bL = lP
U:
	xW = *(*int32)(unsafe.Add(a, uint32(lD)))
	if xW != 0 {
		lD = xW
		cl = bK
		cm = bL
		goto n2
	}
	fR = bK
	lS = bL
ce:
	if bg != lC {
		bg = bg + 1
		fO = fR
		fP = lS
		goto n1
	}
	lT = fR
	goto gI
n3:
	bi = 0
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if lE == bi {
		goto oc
	}
	if lE&223 != 83 {
		goto od
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if lF == 0 {
		goto oe
	}
	if lF&223 != 81 {
		goto of
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
	if lG == 0 {
		goto og
	}
	if lG&223 != 76 {
		goto oh
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+3)))
	if lH == 0 {
		goto oi
	}
	if lH&223 != 73 {
		goto oj
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if lI == 0 {
		goto ok
	}
	if lI&223 != 84 {
		goto ol
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+5)))
	if lJ == 0 {
		goto om
	}
	if lJ&223 != 69 {
		goto on
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+6)))
	if lK == 0 {
		goto oo
	}
	if lK == 95 {
		bK = cl
		bL = cm
		goto U
	}
	bI = 8820023
	bJ = lK + 11112448
I:
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bj = RP
	bk = bI
B:
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(RQ)+uint32(_consts[3]))))
	if bj == RR {
		bK = cl
		bL = cm
		goto U
	}
	goto n4
oc:
	bj = bi
	bk = 8820017
	goto B
od:
	bI = 8820017
	bJ = lE + 11112448
	goto I
oe:
	bj = bi
	bk = 8820018
	goto B
of:
	bI = 8820018
	bJ = lF + 11112448
	goto I
og:
	bj = bi
	bk = 8820019
	goto B
oh:
	bI = 8820019
	bJ = lG + 11112448
	goto I
oi:
	bj = bi
	bk = 8820020
	goto B
oj:
	bI = 8820020
	bJ = lH + 11112448
	goto I
ok:
	bj = bi
	bk = 8820021
	goto B
ol:
	bI = 8820021
	bJ = lI + 11112448
	goto I
om:
	bj = bi
	bk = 8820022
	goto B
on:
	bI = 8820022
	bJ = lJ + 11112448
	goto I
oo:
	bj = bi
	bk = 8820023
	goto B
n5:
	xJ = xH
	lM = lL
	xK = xI
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+55)))
	if RS&128 != 0 {
		goto oq
	}
	lN = -1
or:
	xL = xK + 1
	xM = *(*int32)(unsafe.Add(a, uint32(lM)+20))
	if xM != 0 {
		xJ = lN
		lM = xM
		xK = xL
		goto op
	}
	fQ = lN
	xN = xL
	goto n6
oq:
	lN = xJ
	goto or
n7:
	m.StepsLeft = b - 1
	Fn12840(m, l0, 0, bg)
	a = m.M
	b = m.StepsLeft
	RU = m.ExcPending
	if RU != 0 {
		goto a
	}
	goto n8
n9:
	xO = 32
	RW = *(*int32)(unsafe.Add(a, uint32(g)+108))
	lQ = fQ & 65535
	if uint32(lQ) <= uint32(xO) {
		goto os
	}
	xP = lQ - 33
ot:
	m.StepsLeft = b - 1
	RX = Fn12431(m, g, xO, fN, xE+RW, xP, lQ+33)
	a = m.M
	b = m.StepsLeft
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	goto oa
os:
	xP = -1
	goto ot
ob:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if xS == 0 {
		goto ou
	}
	xU = xS - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(xU)
	R7 = *(*int32)(unsafe.Add(a, uint32(l0+132+xU&255<<2)))
	lR = R7
ov:
	xV = 0
	m.StepsLeft = b - 1
	R8 = Fn12834(m, g, 118, xV, lR, xV, xR, -7)
	a = m.M
	b = m.StepsLeft
	R9 = m.ExcPending
	if R9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Sa = Fn12703(m, g, 85, lR, 1)
	a = m.M
	b = m.StepsLeft
	Sb = m.ExcPending
	if Sb != 0 {
		goto a
	}
	bK = xQ
	bL = lP
	goto U
ou:
	R6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	xT = R6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = xT
	lR = xT
	goto ov
gJ:
	Sj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	lU = Sj
	goto gK
gL:
	cn = xY
	goto gM
gN:
	x1 = x0
	ay = lU
ow:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if Sk == 152 {
		goto ox
	}
oy:
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(ay+20))))
	if Sl == 152 {
		goto oz
	}
oA:
	Sm = int32(*(*uint8)(unsafe.Add(a, uint32(ay+40))))
	if Sm == 152 {
		goto oB
	}
oC:
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+60))))
	if Sn == 152 {
		goto oD
	}
oE:
	lV = x1 + 4
	if fS&2147483644 != lV {
		x1 = lV
		ay = ay + 80
		goto ow
	}
	if xZ == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	x2 = lV
	goto gO
ox:
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = cn
	goto oy
oz:
	*(*int32)(unsafe.Add(a, uint32(ay+28))) = cn
	goto oA
oB:
	*(*int32)(unsafe.Add(a, uint32(ay+48))) = cn
	goto oC
oD:
	*(*int32)(unsafe.Add(a, uint32(ay+68))) = cn
	goto oE
gQ:
	*(*int32)(unsafe.Add(a, uint32(fT+8))) = cn
	goto gR
gp:
	lX = 1
	if co <= 0 {
		fZ = lX
		goto aL
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if co != 1 {
		goto oF
	}
	l6 = lX
	x9 = lW
oG:
	fY = *(*int32)(unsafe.Add(a, uint32(x5+x9<<4)+4))
	if fY == 0 {
		fZ = l6
		goto aL
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	Sx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(Sw)+4)) = Sx
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+9)))
	if Sy != 0 {
		goto oH
	}
	ya = l6
oI:
	fZ = ya
aL:
	*(*uint8)(unsafe.Add(a, uint32(e)+91)) = uint8(fZ)
	goto gq
oF:
	lY = lX
	fU = x5 + 20
	x6 = lW
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fU-16)))
	if fV != 0 {
		goto oK
	}
	lZ = lY
oL:
	fW = *(*int32)(unsafe.Add(a, uint32(fU)))
	if fW != 0 {
		goto oM
	}
	fX = lZ
oN:
	l5 = x6 + 2
	if co&2147483646 != l5 {
		lY = fX
		fU = fU + 32
		x6 = l5
		goto oJ
	}
	if co&1 == 0 {
		fZ = fX
		goto aL
	}
	l6 = fX
	x9 = l5
	goto oG
oK:
	Sq = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Sr = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(Sq)+4)) = Sr
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+9)))
	if Ss != 0 {
		goto oO
	}
	x7 = lY
oP:
	lZ = x7
	goto oL
oO:
	x7 = 0
	goto oP
oM:
	St = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	Su = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(St)+4)) = Su
	Sv = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+9)))
	if Sv != 0 {
		goto oQ
	}
	x8 = lZ
oR:
	fX = x8
	goto oN
oQ:
	x8 = 0
	goto oR
oH:
	ya = 0
	goto oI
gr:
	yb = 0
	l7 = 4
	yc = co
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	yd = *(*int32)(unsafe.Add(a, uint32(Sz+l7)))
	if yd != 0 {
		goto oT
	}
	l8 = yc
oU:
	ye = yb + 1
	if ye < l8 {
		yb = ye
		l7 = l7 + 16
		yc = l8
		goto oS
	}
	goto gs
oT:
	SA = *(*int32)(unsafe.Add(a, uint32(yd)+4))
	SB = *(*int32)(unsafe.Add(a, uint32(SA)))
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+228))
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+52))
	SE = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[SE].(func(*base.Module, int32))(m, SD)
	a = m.M
	b = m.StepsLeft
	SF = m.ExcPending
	if SF != 0 {
		goto a
	}
	SG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l8 = SG
	goto oU
gm:
	yk = yj - 1
	if yk != 0 {
		yj = yk
		ma = ma + 20
		goto gl
	}
	j = d
	i = e
	k = c
	l = h
	goto b
bi:
	m.StepsLeft = b - 1
	mn = Fn12432(m, g, 3, 11135056)
	a = m.M
	b = m.StepsLeft
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(mn)+32)) = mb
	*(*int32)(unsafe.Add(a, uint32(mn)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(mn)+4)) = u
	yP = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if yP < 2 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(g)+104))
	yR = yP - 1
	mo = yQ + 20
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	if Td != 170 {
		goto oW
	}
	Te = 191
	*(*uint8)(unsafe.Add(a, uint32(yQ)+20)) = uint8(Te)
	j = d
	i = e
	k = c
	l = h
	goto b
ao:
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	mk = df
	f2 = S7
	HM = hy
	goto gd
ga:
	df = c + 1
	hy = -1
	goto ao
gb:
	df = c + 1
	hy = eb
	goto ao
gc:
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if SU|32 != 120 {
		df = c
		hy = eb
		goto ao
	}
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(SV)+uint32(_consts[2]))))
	if SW&8 == 0 {
		df = c
		hy = eb
		goto ao
	}
	az = c
oX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = az + 1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	if f1 == 48 {
		az = yn
		goto oX
	}
	mc = 0
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[2]))))
	if SX&8 == mc {
		aW = mc
		aX = mc
		goto x
	}
	yo = 1
	yp = (int32(uint32(base.I32_extend8_s(f1<<(uint(yo)%32)))>>7)&9 + f1) & 15
	md = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[2]))))
	if SY&8 == 0 {
		aW = yp
		aX = yo
		goto x
	}
	yq = 4
	yr = (int32(uint32(base.I32_extend8_s(md<<1))>>7)&9+md)&15 | yp<<(uint(yq)%32)
	me = int32(*(*uint8)(unsafe.Add(a, uint32(az+yq))))
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[2]))))
	if SZ&8 == 0 {
		goto oY
	}
	ys = (int32(uint32(base.I32_extend8_s(me<<1))>>7)&9+me)&15 | yr<<4
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(az+5))))
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+uint32(_consts[2]))))
	if S0&8 == 0 {
		aW = ys
		aX = 3
		goto x
	}
	yt = 4
	yu = (int32(uint32(base.I32_extend8_s(mf<<1))>>7)&9+mf)&15 | ys<<(uint(yt)%32)
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(az+6))))
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+uint32(_consts[2]))))
	if S1&8 == 0 {
		aW = yu
		aX = yt
		goto x
	}
	yv = 7
	yw = (int32(uint32(base.I32_extend8_s(mg<<1))>>(uint(yv)%32))&9+mg)&15 | yu<<4
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(az+yv))))
	S2 = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[2]))))
	if S2&8 == 0 {
		goto oZ
	}
	yx = (int32(uint32(base.I32_extend8_s(mh<<1))>>7)&9+mh)&15 | yw<<4
	Fy = 8
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(az+Fy))))
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[2]))))
	if S3&Fy == 0 {
		aW = yx
		aX = 6
		goto x
	}
	yy = 7
	yz = 9
	yA = (int32(uint32(base.I32_extend8_s(mi<<1))>>(uint(yy)%32))&yz+mi)&15 | yx<<4
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(az+yz))))
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+uint32(_consts[2]))))
	if S4&8 == 0 {
		aW = yA
		aX = yy
		goto x
	}
	yB = yA << 4
	if yB < 0 {
		goto K
	}
	aW = yB | (int32(uint32(base.I32_extend8_s(mj<<1))>>7)&9+mj)&15
	aX = 8
x:
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+yn+1))))
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(S5)+uint32(_consts[2]))))
	if S6&8 == 0 {
		yN = aW
		goto gi
	}
	goto K
oY:
	aW = yr
	aX = 2
	goto x
oZ:
	aW = yw
	aX = 5
	goto x
ge:
	yC = mk
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ml = yC + 1
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	if yD == 48 {
		yC = ml
		goto o0
	}
	ah = ml
	mm = yD
	goto gf
gg:
	HW = 0 - R
	goto gh
oW:
	yS = yR - 1
	if yS != 0 {
		yR = yS
		mo = mo + 20
		goto oV
	}
	j = d
	i = e
	k = c
	l = h
	goto b
fW:
	m.StepsLeft = b - 1
	Tf = Fn12710(m, l0)
	a = m.M
	b = m.StepsLeft
	Tg = m.ExcPending
	if Tg != 0 {
		goto a
	}
	if Tf != 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	Th = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(Th)+80)))
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti<<3)+uint32(_consts[43])))
	m.StepsLeft = b - 1
	Fn12973(m, g, Tj)
	a = m.M
	b = m.StepsLeft
	Tk = m.ExcPending
	if Tk != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
be:
	f3 = f3 + 1
	goto fX
fY:
	if mp != 0 {
		goto be
	}
	bl = 11134976
	goto z
o1:
	f5 = 0
o2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(f5+c))))
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[44]))))
	if mr != yV {
		goto o3
	}
	if mr == 0 {
		goto o4
	}
o5:
	f5 = f5 + 1
	goto o2
bf:
	f4 = f4 + 1
	goto fZ
f0:
	To = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+uint32(_consts[3]))))
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(yU)+uint32(_consts[3]))))
	if To == Tp {
		goto bf
	}
	goto o1
o6:
	f6 = 0
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(f6+c))))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+uint32(_consts[45]))))
	if ms != yW {
		goto o8
	}
	if ms == 0 {
		goto o9
	}
pa:
	f6 = f6 + 1
	goto o7
o4:
	bl = 11134992
	goto z
o3:
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(mr)+uint32(_consts[3]))))
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(yV)+uint32(_consts[3]))))
	if Tq == Tr {
		goto o5
	}
	goto o6
pb:
	f7 = 0
pc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(f7+c))))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[46]))))
	if mt != yX {
		goto pd
	}
	if mt == 0 {
		goto pe
	}
pf:
	f7 = f7 + 1
	goto pc
o9:
	bl = 11135000
	goto z
o8:
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(ms)+uint32(_consts[3]))))
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(yW)+uint32(_consts[3]))))
	if Ts == Tt {
		goto pa
	}
	goto pb
pg:
	f8 = 0
ph:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(f8+c))))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[47]))))
	if mu != yY {
		goto pi
	}
	if mu == 0 {
		goto pj
	}
pk:
	f8 = f8 + 1
	goto ph
pe:
	bl = 11135008
	goto z
pd:
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+uint32(_consts[3]))))
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(yX)+uint32(_consts[3]))))
	if Tu == Tv {
		goto pf
	}
	goto pg
pl:
	f9 = 0
pm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(f9+c))))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[48]))))
	if mv != yZ {
		goto pn
	}
	if mv == 0 {
		goto po
	}
pp:
	f9 = f9 + 1
	goto pm
pj:
	bl = 11135016
	goto z
pi:
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(mu)+uint32(_consts[3]))))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(yY)+uint32(_consts[3]))))
	if Tw == Tx {
		goto pk
	}
	goto pl
pq:
	ga = 0
pr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(ga+c))))
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+uint32(_consts[49]))))
	if mw != y0 {
		goto ps
	}
	if mw == 0 {
		goto pt
	}
pu:
	ga = ga + 1
	goto pr
po:
	bl = 11135024
	goto z
pn:
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+uint32(_consts[3]))))
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(yZ)+uint32(_consts[3]))))
	if Ty == Tz {
		goto pp
	}
	goto pq
pt:
	bl = 11135032
	goto z
ps:
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+uint32(_consts[3]))))
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(y0)+uint32(_consts[3]))))
	if TA == TB {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = c
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8523876, d+448)
	a = m.M
	b = m.StepsLeft
	TC = m.ExcPending
	if TC != 0 {
		goto a
	}
	j = d
	i = e
	k = c
	l = h
	goto b
f1:
	gb = y1
	goto f2
pv:
	r = d
	o = e
	s = c
	p = h
	goto c
f3:
	TF = *(*int32)(unsafe.Add(a, uint32(e)+440))
	TG = base.I32_rem_u_s(int32(-1458796171), TF)
	y3 = y2 + TG<<3
	y4 = y3
	y5 = y3 + 4
	goto f4
ax:
	zc = *(*int32)(unsafe.Add(a, uint32(my)+8))
	zd = 20
	if zc != 0 {
		goto pw
	}
	ze = 0
px:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if zf != 0 {
		goto py
	}
pz:
	goto pv
pA:
	my = y6
	goto ax
bg:
	zb = y9 - 1
	if zb != 0 {
		y8 = gc
		y9 = zb
		goto f5
	}
	goto pA
f7:
	if mx != 0 {
		goto f8
	}
	my = gc
	goto ax
pw:
	ze = zc + gb*zd - zd
	goto px
py:
	mz = zf
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TL = 2
	*(*uint8)(unsafe.Add(a, uint32(mz)+152)) = uint8(TL)
	zg = *(*int32)(unsafe.Add(a, uint32(mz)+8))
	if zg != 0 {
		mz = zg
		goto pB
	}
	goto pz
ew:
	ge = u
	goto ex
ap:
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	mJ = dg
	gh = T1
	HX = hz
	goto eB
ey:
	dg = aY + 1
	hz = -1
	goto ap
ez:
	dg = aY + 1
	hz = ec
	goto ap
eA:
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if TN|32 != 120 {
		dg = aY
		hz = ec
		goto ap
	}
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(TO)+uint32(_consts[2]))))
	if TP&8 == 0 {
		dg = aY
		hz = ec
		goto ap
	}
	aA = aY
pC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = aA + 1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	if gg == 48 {
		aA = zj
		goto pC
	}
	mB = 0
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[2]))))
	if TQ&8 == mB {
		aZ = mB
		a0 = mB
		goto y
	}
	zk = 1
	zl = (int32(uint32(base.I32_extend8_s(gg<<(uint(zk)%32)))>>7)&9 + gg) & 15
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	TR = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[2]))))
	if TR&8 == 0 {
		aZ = zl
		a0 = zk
		goto y
	}
	zm = 4
	zn = (int32(uint32(base.I32_extend8_s(mC<<1))>>7)&9+mC)&15 | zl<<(uint(zm)%32)
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+zm))))
	TS = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+uint32(_consts[2]))))
	if TS&8 == 0 {
		goto pD
	}
	zo = (int32(uint32(base.I32_extend8_s(mD<<1))>>7)&9+mD)&15 | zn<<4
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aA+5))))
	TT = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[2]))))
	if TT&8 == 0 {
		aZ = zo
		a0 = 3
		goto y
	}
	zp = 4
	zq = (int32(uint32(base.I32_extend8_s(mE<<1))>>7)&9+mE)&15 | zo<<(uint(zp)%32)
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aA+6))))
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[2]))))
	if TU&8 == 0 {
		aZ = zq
		a0 = zp
		goto y
	}
	zr = 7
	zs = (int32(uint32(base.I32_extend8_s(mF<<1))>>(uint(zr)%32))&9+mF)&15 | zq<<4
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(aA+zr))))
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[2]))))
	if TV&8 == 0 {
		goto pE
	}
	zt = (int32(uint32(base.I32_extend8_s(mG<<1))>>7)&9+mG)&15 | zs<<4
	Fz = 8
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(aA+Fz))))
	TW = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+uint32(_consts[2]))))
	if TW&Fz == 0 {
		aZ = zt
		a0 = 6
		goto y
	}
	zu = 7
	zv = 9
	zw = (int32(uint32(base.I32_extend8_s(mH<<1))>>(uint(zu)%32))&zv+mH)&15 | zt<<4
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aA+zv))))
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(mI)+uint32(_consts[2]))))
	if TX&8 == 0 {
		aZ = zw
		a0 = zu
		goto y
	}
	zx = 0
	zy = zw << 4
	if zy < zx {
		cq = zx
		goto J
	}
	aZ = zy | (int32(uint32(base.I32_extend8_s(mI<<1))>>7)&9+mI)&15
	a0 = 8
y:
	zz = 0
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(a0+zj+1))))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(TY)+uint32(_consts[2]))))
	if TZ&8 == zz {
		zL = aZ
		goto eG
	}
	cq = zz
	goto J
pD:
	aZ = zn
	a0 = 2
	goto y
pE:
	aZ = zs
	a0 = 5
	goto y
eC:
	zA = mJ
pF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = zA + 1
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	if zB == 48 {
		zA = mK
		goto pF
	}
	ai = mK
	mL = zB
	goto eD
eE:
	H7 = 0 - S
	goto eF
eH:
	zM = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if zM <= 0 {
		goto pG
	}
	mM = zM
pH:
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = mM
	mN = mM
	gi = y
	goto a8
pG:
	mM = 100
	goto pH
eI:
	T3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T4 = *(*int32)(unsafe.Add(a, uint32(T3+ge<<4)))
	zO = T4
	goto eJ
eL:
	zR = bp
	goto eM
eO:
	if gk == C {
		goto eP
	}
	cr = gj
	goto av
eR:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = 0
	mP = 1
	goto eS
eT:
	di = mP
	mQ = z1
pI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	if C != 0 {
		goto pJ
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+30)))
	if Ui&2 != 0 {
		dk = di
		goto aM
	}
pK:
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+28)))
	if Uj&128 == 0 {
		goto pL
	}
	gl = di
pM:
	z3 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if z3 == 0 {
		dk = gl
		goto aM
	}
	mR = cs + 4 + gl<<2
	mS = z3
	z4 = gl
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(mS)+44))
	*(*int32)(unsafe.Add(a, uint32(mR))) = Ul
	z5 = z4 + 1
	z6 = *(*int32)(unsafe.Add(a, uint32(mS)+20))
	if z6 != 0 {
		mR = mR + 4
		mS = z6
		z4 = z5
		goto pN
	}
	dk = z5
aM:
	z7 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if z7 != 0 {
		di = dk
		mQ = z7
		goto pI
	}
	gm = dk
	goto eU
pJ:
	if dj == C {
		goto pK
	}
	dk = di
	goto aM
pL:
	z2 = di + 1
	Uk = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	*(*int32)(unsafe.Add(a, uint32(cs+z2<<2))) = Uk
	gl = z2
	goto pM
eV:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = mT
	goto eW
eX:
	Ur = *(*int32)(unsafe.Add(a, uint32(q)+104))
	*(*uint16)(unsafe.Add(a, uint32(Ur+z9*20-18))) = uint16(aj)
	goto eY
eZ:
	Ac = 57637072
	goto e0
e2:
	if dl == C {
		goto e3
	}
	dn = bq
	goto X
e4:
	UL = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	Ah = bq
	mY = UL
	mZ = bq + 1
	goto e8
e6:
	Ae = mX + 1
	Af = *(*int32)(unsafe.Add(a, uint32(mW)+20))
	if Af != 0 {
		mW = Af
		mX = Ae
		goto e5
	}
	Ag = Ae
	goto e7
e9:
	dn = mZ
	goto X
fb:
	Aj = m0 + 8
	gp = *(*int32)(unsafe.Add(a, uint32(q)+108))
	UO = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if UO <= gp {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = gp + 1
	UR = *(*int32)(unsafe.Add(a, uint32(q)+104))
	dm = UR + gp*20
	Ak = 0
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = Ak
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = Ai
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = Ak
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = Aj
	*(*int32)(unsafe.Add(a, uint32(dm))) = 54
	Al = gp
pP:
	US = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(q)+108))
	UT = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if UT <= gq {
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = gq + 1
	UW = *(*int32)(unsafe.Add(a, uint32(q)+104))
	m1 = UW + gq*20
	*(*int32)(unsafe.Add(a, uint32(m1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(m1)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(m1))) = 118
	m2 = gq
pR:
	UX = *(*int32)(unsafe.Add(a, uint32(q)))
	UY = int32(*(*uint8)(unsafe.Add(a, uint32(UX)+83)))
	if UY == 0 {
		goto pS
	}
pT:
	m3 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	U2 = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if U2 <= m3 {
		goto pU
	}
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = m3 + 1
	U5 = *(*int32)(unsafe.Add(a, uint32(q)+104))
	m4 = U5 + m3*20
	*(*int32)(unsafe.Add(a, uint32(m4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(m4)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(m4))) = 17179869296
pV:
	m.StepsLeft = b - 1
	U6 = Fn12980(m, q, 0, -1)
	a = m.M
	b = m.StepsLeft
	U7 = m.ExcPending
	if U7 != 0 {
		goto a
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	U9 = *(*int32)(unsafe.Add(a, uint32(q)))
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(U9)+83)))
	if Va != 0 {
		goto pW
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(q)+104))
	Ao = Vb + Al*20
pX:
	*(*int32)(unsafe.Add(a, uint32(Ao)+8)) = U8
	goto fc
pO:
	m.StepsLeft = b - 1
	UP = Fn12430(m, q, 54, Aj, 0, Ai)
	a = m.M
	b = m.StepsLeft
	UQ = m.ExcPending
	if UQ != 0 {
		goto a
	}
	Al = UP
	goto pP
pQ:
	Am = 0
	m.StepsLeft = b - 1
	UU = Fn12430(m, q, 118, Am, 4, Am)
	a = m.M
	b = m.StepsLeft
	UV = m.ExcPending
	if UV != 0 {
		goto a
	}
	m2 = UU
	goto pR
pS:
	UZ = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if m2 < 0 {
		goto pY
	}
	An = m2
pZ:
	m.StepsLeft = b - 1
	Fn12420(m, q, UZ+An*20, US, 0)
	a = m.M
	b = m.StepsLeft
	U1 = m.ExcPending
	if U1 != 0 {
		goto a
	}
	goto pT
pY:
	U0 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	An = U0 - 1
	goto pZ
pU:
	m.StepsLeft = b - 1
	U3 = Fn12430(m, q, 112, 4, 2, 3)
	a = m.M
	b = m.StepsLeft
	U4 = m.ExcPending
	if U4 != 0 {
		goto a
	}
	goto pV
pW:
	Ao = 57637072
	goto pX
fe:
	if t == ct {
		goto ff
	}
	cC = n
	Y = f
	dH = v
	dI = z
	dJ = gr
	od = do
	bV = ct
	dK = gs
	dL = gt
	cD = gu
	g2 = gv
	dM = gw
	dN = cu
	dO = cv
	dP = gx
	cE = gy
	a6 = gz
	goto ba
fg:
	AD = Aw
	ak = 0
	goto fi
fj:
	AE = dp
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(AE)))
	Vg = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+55)))
	if Vg&3 != 2 {
		AE = dq + 20
		goto p0
	}
	AF = 1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+50)))
	if dr == AF {
		goto p1
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if dr <= AJ {
		goto p2
	}
	AL = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AL + dr
	cw = AL + 1
aN:
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+50)))
	m.StepsLeft = b - 1
	Vk = Fn12704(m, f, 76, AF, cw, cw+Vj-1)
	a = m.M
	b = m.StepsLeft
	Vl = m.ExcPending
	if Vl != 0 {
		goto a
	}
	al = dq
	bQ = cw
	goto fk
p1:
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if AG != 0 {
		AI = AG - 1
		*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(AI)
		Vi = *(*int32)(unsafe.Add(a, uint32(n+AI&255<<2)+132))
		cw = Vi
		goto aN
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(n)+48))
	AH = Vh + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AH
	cw = AH
	goto aN
p2:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = AJ - dr
	AK = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = AK + dr
	cw = AK
	goto aN
fl:
	if ak == 1 {
		goto p3
	}
	AR = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ak <= AR {
		goto p4
	}
	AT = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AT + ak
	ds = AT + 1
aO:
	m8 = 0
p5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AU = m8 + ds
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Vs = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Vs <= m9 {
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = m9 + 1
	Vv = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gA = Vv + m9*20
	AW = 0
	*(*int32)(unsafe.Add(a, uint32(gA)+16)) = AW
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = AW
	*(*int32)(unsafe.Add(a, uint32(gA)+8)) = AU
	*(*int64)(unsafe.Add(a, uint32(gA))) = 72
p7:
	AX = m8 + 1
	if ak != AX {
		m8 = AX
		goto p5
	}
	cx = ds
	goto fm
p3:
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if AO != 0 {
		AQ = AO - 1
		*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(AQ)
		Vr = *(*int32)(unsafe.Add(a, uint32(n+AQ&255<<2)+132))
		ds = Vr
		goto aO
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(n)+48))
	AP = Vq + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AP
	ds = AP
	goto aO
p4:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = AR - ak
	AS = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = AS + ak
	ds = AS
	goto aO
p6:
	AV = 0
	m.StepsLeft = b - 1
	Vt = Fn12430(m, f, 72, AV, AU, AV)
	a = m.M
	b = m.StepsLeft
	Vu = m.ExcPending
	if Vu != 0 {
		goto a
	}
	goto p7
fn:
	VA = int32(*(*int16)(unsafe.Add(a, uint32(t)+36)))
	A0 = VA
	goto fp
fq:
	VH = *(*int32)(unsafe.Add(a, uint32(f)+104))
	VI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	A1 = 20
	dt = VH + VI*A1 - A1
	goto fr
fs:
	*(*int32)(unsafe.Add(a, _consts[50])) = nc
	A5 = 57637072
	goto ft
fv:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = D + 1
	ng = *(*int32)(unsafe.Add(a, uint32(n)))
	V4 = *(*int32)(unsafe.Add(a, uint32(al)+40))
	A9 = *(*int32)(unsafe.Add(a, uint32(V4+nf)))
	if A9 != 0 {
		goto p8
	}
	gB = 0
p9:
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+83)))
	if V7 == 0 {
		goto qa
	}
qb:
	if gB != 0 {
		goto qc
	}
qd:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	goto fw
p8:
	Ba = 0
	m.StepsLeft = b - 1
	V5 = Fn12856(m, ng, A9, Ba, Ba)
	a = m.M
	b = m.StepsLeft
	V6 = m.ExcPending
	if V6 != 0 {
		goto a
	}
	gB = V5
	goto p9
qa:
	m.StepsLeft = b - 1
	Fn12836(m, n, gB, A7)
	a = m.M
	b = m.StepsLeft
	V8 = m.ExcPending
	if V8 != 0 {
		goto a
	}
	goto qb
qc:
	m.StepsLeft = b - 1
	Fn12232(m, ng, gB)
	a = m.M
	b = m.StepsLeft
	V9 = m.ExcPending
	if V9 != 0 {
		goto a
	}
	goto qd
fx:
	Wf = *(*int32)(unsafe.Add(a, uint32(t)+28))
	Bc = Wf & 65536
	a1 = 0
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wg = int32(*(*int16)(unsafe.Add(a, uint32(t)+32)))
	if a1 == Wg {
		goto aP
	}
	gC = a1 * 12
	Wh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = gC + Wh
	if Bc != 0 {
		goto qf
	}
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Wj = int32(*(*int8)(unsafe.Add(a, uint32(X)+5)))
	Bf = 0
	Bg = Wi
	nh = base.B2i32(65 < Wj)
qg:
	if nh|Bg&15 == 0 {
		goto aP
	}
	Wk = int32(*(*uint8)(unsafe.Add(a, uint32(X)+10)))
	if Wk&32 != 0 {
		goto qh
	}
	Wm = int32(*(*uint16)(unsafe.Add(a, uint32(X)+8)))
	if Wm == 0 {
		gD = 5
		goto cf
	}
	m.StepsLeft = b - 1
	Bi = Fn12965(m, t, X, n)
	a = m.M
	b = m.StepsLeft
	Wn = m.ExcPending
	if Wn != 0 {
		goto a
	}
	Wo = int32(*(*uint8)(unsafe.Add(a, uint32(z)+80)))
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	ni = 0
	Wp = m.G0
	du = Wp - 16
	m.G0 = du
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = ni
	if Bi == ni {
		dv = ni
		goto aq
	}
	m.StepsLeft = b - 1
	Wq = Fn12455(m, z, Bi, Wo, Bj, du+12)
	a = m.M
	b = m.StepsLeft
	Wr = m.ExcPending
	if Wr != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if Wq|base.B2i32(Bj != 69)|base.B2i32(a2 == 0) != 0 {
		dv = a2
		goto aq
	}
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+16)))
	if nj&4 == 0 {
		dv = a2
		goto aq
	}
	pw = *(*int64)(unsafe.Add(a, uint32(a2)))
	if 18446462598732840959 < uint64(pw-140737488355328) {
		dv = a2
		goto aq
	}
	Bk = 8
	Ws = nj&62016 | Bk
	*(*uint16)(unsafe.Add(a, uint32(a2)+16)) = uint16(Ws)
	if nj&Bk != 0 {
		goto qi
	}
	H8 = base.F64_convert_i64_s(pw)
qj:
	*(*float64)(unsafe.Add(a, uint32(a2))) = H8
	dv = a2
aq:
	*(*int32)(unsafe.Add(a, uint32(v+508))) = dv
	m.G0 = du + 16
	nk = *(*int32)(unsafe.Add(a, uint32(v)+508))
	if nk == 0 {
		gD = 5
		goto cf
	}
	Wt = int32(*(*uint16)(unsafe.Add(a, uint32(nk)+16)))
	m.StepsLeft = b - 1
	Fn12349(m, nk)
	a = m.M
	b = m.StepsLeft
	Wu = m.ExcPending
	if Wu != 0 {
		goto a
	}
	Wv = int32(*(*uint8)(unsafe.Add(a, uint32(Wt&63)+uint32(_consts[51]))))
	gD = Wv
cf:
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if Ww&128 != 0 {
		goto qk
	}
	aD = base.I32_extend16_s(a1)
	cy = 0
	if aD < cy {
		ns = aD
		goto cg
	}
	WA = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if WA&32 == 0 {
		ns = aD
		goto cg
	}
	no = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aD == 0 {
		gJ = cy
		goto ch
	}
	if 4 <= uint32(aD) {
		goto ql
	}
	Br = cy
	Bs = cy
qm:
	nr = Bs*12 + no + 10
	Bt = Br
	Bu = aD & 3
qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WF = int32(*(*uint16)(unsafe.Add(a, uint32(nr))))
	Bv = 1
	Bw = int32(uint32(WF^-1)>>5)&Bv + Bt
	Bx = Bu - Bv
	if Bx != 0 {
		nr = nr + 12
		Bt = Bw
		Bu = Bx
		goto qn
	}
	gJ = Bw
ch:
	WG = int32(*(*uint8)(unsafe.Add(a, uint32(no+aD*12)+10)))
	if WG&32 == 0 {
		goto qo
	}
	WH = int32(*(*uint16)(unsafe.Add(a, uint32(t)+36)))
	ns = WH + (aD - gJ)
cg:
	By = base.I32_extend16_s(ns)
qp:
	nt = By
ci:
	bR = nt
	bS = gD
	a3 = D
cj:
	gK = *(*int32)(unsafe.Add(a, uint32(n)+64))
	bT = gK - 2
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bT
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if WI&15 == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	nu = Fn12431(m, f, 18, a3, bT, bR, bS)
	a = m.M
	b = m.StepsLeft
	WJ = m.ExcPending
	if WJ != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if a3 < 0 {
		goto qq
	}
	if 0 < gL {
		goto qr
	}
qs:
	m.StepsLeft = b - 1
	WO = Fn12704(m, f, 95, a3, bR, 3)
	a = m.M
	b = m.StepsLeft
	WP = m.ExcPending
	if WP != 0 {
		goto a
	}
	WQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nv = WQ + a1*12
	WR = int32(*(*uint16)(unsafe.Add(a, uint32(nv)+8)))
	if WR != 0 {
		goto qt
	}
qu:
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+5)))
	if WT == 69 {
		goto qv
	}
qw:
	m.StepsLeft = b - 1
	WY = Fn12703(m, f, 52, 3, bT)
	a = m.M
	b = m.StepsLeft
	WZ = m.ExcPending
	if WZ != 0 {
		goto a
	}
	nx = WY
cl:
	W0 = *(*int32)(unsafe.Add(a, uint32(t)))
	W1 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(v)+404)) = W1
	*(*int32)(unsafe.Add(a, uint32(v)+400)) = W0
	BA = 0
	m.StepsLeft = b - 1
	W2 = Fn12414(m, z, 8517376, v+400)
	a = m.M
	b = m.StepsLeft
	W3 = m.ExcPending
	if W3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W4 = Fn12834(m, f, 118, BA, 3, BA, W2, -7)
	a = m.M
	b = m.StepsLeft
	W5 = m.ExcPending
	if W5 != 0 {
		goto a
	}
	if nh == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn12852(m, f, gK-1)
	a = m.M
	b = m.StepsLeft
	W6 = m.ExcPending
	if W6 != 0 {
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(f)+108))
	W7 = *(*int32)(unsafe.Add(a, uint32(f)))
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(W7)+83)))
	if W8 != 0 {
		goto qx
	}
	BB = *(*int32)(unsafe.Add(a, uint32(f)+104))
	BC = 20
	*(*int32)(unsafe.Add(a, uint32(BB+nu*BC)+8)) = ny
	BD = BB + nx*BC
qy:
	*(*int32)(unsafe.Add(a, uint32(BD)+8)) = ny
ck:
	BE = 0
	if Bf != 0 {
		goto qz
	}
	if Bc != 0 {
		goto cm
	}
	BG = int32(*(*int8)(unsafe.Add(a, uint32(X)+5)))
	if BG == 66 {
		goto qA
	}
	if BG < 67 {
		goto cm
	}
	m.StepsLeft = b - 1
	Xu = Fn12431(m, f, 18, a3, bT, bR, bS)
	a = m.M
	b = m.StepsLeft
	Xv = m.ExcPending
	if Xv != 0 {
		goto a
	}
	BI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < BI {
		goto qB
	}
qC:
	if 0 <= a3 {
		goto qD
	}
qE:
	m.StepsLeft = b - 1
	Xz = Fn12834(m, f, 97, 3, 1, 0, 8902374, -1)
	a = m.M
	b = m.StepsLeft
	XA = m.ExcPending
	if XA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	XB = Fn12431(m, f, 18, -1, bT, 3, bS)
	a = m.M
	b = m.StepsLeft
	XC = m.ExcPending
	if XC != 0 {
		goto a
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < BJ {
		goto qF
	}
qG:
	XF = *(*int32)(unsafe.Add(a, uint32(t)))
	XG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	XH = *(*int32)(unsafe.Add(a, uint32(XG+gC)))
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = XH
	*(*int32)(unsafe.Add(a, uint32(v)+384)) = XF
	m.StepsLeft = b - 1
	XI = Fn12414(m, z, 8517356, v+384)
	a = m.M
	b = m.StepsLeft
	XJ = m.ExcPending
	if XJ != 0 {
		goto a
	}
	nz = XI
cn:
	m.StepsLeft = b - 1
	XK = Fn12834(m, f, 118, BE, 3, BE, nz, -7)
	a = m.M
	b = m.StepsLeft
	XL = m.ExcPending
	if XL != 0 {
		goto a
	}
cm:
	BK = 0
	BL = BK - gK
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	XM = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	XN = *(*int32)(unsafe.Add(a, uint32(gN)+68))
	if XM+XN < BK {
		goto qH
	}
	XP = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	XQ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(XP+BL<<2))) = XQ
qI:
	m.StepsLeft = b - 1
	XR = Fn12980(m, f, D, nb)
	a = m.M
	b = m.StepsLeft
	XS = m.ExcPending
	if XS != 0 {
		goto a
	}
	BM = 1 - gK
	gO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	XT = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	XU = *(*int32)(unsafe.Add(a, uint32(gO)+68))
	if XT+XU < 0 {
		goto qJ
	}
	XW = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	XX = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(XW+BM<<2))) = XX
aP:
	BN = a1 + 1
	XY = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if BN < XY {
		a1 = BN
		goto qe
	}
	goto fy
qf:
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Be = base.B2i32(31 < uint32(Bd))
	Bf = Be
	Bg = Bd
	nh = Be
	goto qg
qh:
	Bh = 3
	m.StepsLeft = b - 1
	Fn12944(m, f, t, D, a1, Bh)
	a = m.M
	b = m.StepsLeft
	Wl = m.ExcPending
	if Wl != 0 {
		goto a
	}
	bR = Bh
	bS = 5
	a3 = -1
	goto cj
qi:
	H8 = base.F64_reinterpret_i64(pw)
	goto qj
qk:
	nl = 0
	Bl = *(*int32)(unsafe.Add(a, uint32(dp)))
	if Bl == nl {
		gF = nl
		goto co
	}
	gE = Bl
qK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wx = int32(*(*uint16)(unsafe.Add(a, uint32(gE)+55)))
	if Wx&3 == 2 {
		goto qL
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(gE)+20))
	if Bm != 0 {
		gE = Bm
		goto qK
	}
	gF = nl
co:
	Bn = int32(*(*uint16)(unsafe.Add(a, uint32(gF)+52)))
	if Bn == 0 {
		nt = -1
		goto ci
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	nm = 0
	nn = Wy
qM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wz = int32(*(*int16)(unsafe.Add(a, uint32(nn))))
	if base.I32_extend16_s(a1) == Wz {
		nt = nm
		goto ci
	}
	Bo = nm + 1
	if Bn != Bo {
		nm = Bo
		nn = nn + 2
		goto qM
	}
	bR = -1
	bS = gD
	a3 = D
	goto cj
qL:
	gF = gE
	goto co
ql:
	cz = no + 46
	Bp = cy
	Bq = cy
qN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WB = int32(*(*uint16)(unsafe.Add(a, uint32(cz-36))))
	gG = -1
	gH = 5
	gI = 1
	WC = int32(*(*uint16)(unsafe.Add(a, uint32(cz-24))))
	WD = int32(*(*uint16)(unsafe.Add(a, uint32(cz-12))))
	WE = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	np = int32(uint32(WB^gG)>>(uint(gH)%32))&gI + Bp + int32(uint32(WC^gG)>>(uint(gH)%32))&gI + int32(uint32(WD^gG)>>(uint(gH)%32))&gI + int32(uint32(WE^gG)>>(uint(gH)%32))&gI
	nq = Bq + 4
	if aD&32764 != nq {
		cz = cz + 48
		Bp = np
		Bq = nq
		goto qN
	}
	if aD&3 == 0 {
		gJ = np
		goto ch
	}
	Br = np
	Bs = nq
	goto qm
qo:
	By = base.I32_extend16_s(gJ)
	goto qp
qq:
	if gL <= 0 {
		nx = nu
		goto cl
	}
	WK = *(*int32)(unsafe.Add(a, uint32(f)+104))
	WL = 15
	*(*uint16)(unsafe.Add(a, uint32(WK+gL*20-18))) = uint16(WL)
	nx = nu
	goto cl
qr:
	WM = *(*int32)(unsafe.Add(a, uint32(f)+104))
	WN = 13
	*(*uint16)(unsafe.Add(a, uint32(WM+gL*20-18))) = uint16(WN)
	goto qs
qt:
	m.StepsLeft = b - 1
	Fn13025(m, f, t, nv)
	a = m.M
	b = m.StepsLeft
	WS = m.ExcPending
	if WS != 0 {
		goto a
	}
	goto qu
qv:
	nw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	WU = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if WU <= nw {
		goto qO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nw + 1
	WX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gM = WX + nw*20
	*(*int32)(unsafe.Add(a, uint32(gM)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(gM))) = 88
qP:
	goto qw
qO:
	Bz = 0
	m.StepsLeft = b - 1
	WV = Fn12430(m, f, 88, 3, Bz, Bz)
	a = m.M
	b = m.StepsLeft
	WW = m.ExcPending
	if WW != 0 {
		goto a
	}
	goto qP
qx:
	*(*int32)(unsafe.Add(a, _consts[50])) = ny
	BD = 57637072
	goto qy
qz:
	m.StepsLeft = b - 1
	W9 = Fn12431(m, f, 18, a3, bT, bR, bS)
	a = m.M
	b = m.StepsLeft
	Xa = m.ExcPending
	if Xa != 0 {
		goto a
	}
	BF = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < BF {
		goto qQ
	}
qR:
	Xe = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Xf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Xe)>>2)&60)+uint32(_consts[39])))
	Xg = *(*int32)(unsafe.Add(a, uint32(t)))
	Xh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh+gC)))
	*(*int32)(unsafe.Add(a, uint32(v)+360)) = Xi
	*(*int32)(unsafe.Add(a, uint32(v)+356)) = Xg
	*(*int32)(unsafe.Add(a, uint32(v)+352)) = Xf
	m.StepsLeft = b - 1
	Xj = Fn12414(m, z, 8517334, v+352)
	a = m.M
	b = m.StepsLeft
	Xk = m.ExcPending
	if Xk != 0 {
		goto a
	}
	nz = Xj
	goto cn
qQ:
	Xb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Xc = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Xd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Xc)>>4))+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(Xb+BF*20-18))) = uint16(Xd)
	goto qR
qA:
	m.StepsLeft = b - 1
	Xl = Fn12431(m, f, 18, a3, bT, bR, bS)
	a = m.M
	b = m.StepsLeft
	Xm = m.ExcPending
	if Xm != 0 {
		goto a
	}
	BH = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < BH {
		goto qS
	}
qT:
	Xp = *(*int32)(unsafe.Add(a, uint32(t)))
	Xq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq+gC)))
	*(*int32)(unsafe.Add(a, uint32(v)+372)) = Xr
	*(*int32)(unsafe.Add(a, uint32(v)+368)) = Xp
	m.StepsLeft = b - 1
	Xs = Fn12414(m, z, 8517396, v+368)
	a = m.M
	b = m.StepsLeft
	Xt = m.ExcPending
	if Xt != 0 {
		goto a
	}
	nz = Xs
	goto cn
qS:
	Xn = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Xo = 28
	*(*uint16)(unsafe.Add(a, uint32(Xn+BH*20-18))) = uint16(Xo)
	goto qT
qB:
	Xw = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Xx = 27
	*(*uint16)(unsafe.Add(a, uint32(Xw+BI*20-18))) = uint16(Xx)
	goto qC
qD:
	m.StepsLeft = b - 1
	Fn12944(m, f, t, D, a1, 3)
	a = m.M
	b = m.StepsLeft
	Xy = m.ExcPending
	if Xy != 0 {
		goto a
	}
	goto qE
qF:
	XD = *(*int32)(unsafe.Add(a, uint32(f)+104))
	XE = 28
	*(*uint16)(unsafe.Add(a, uint32(XD+BJ*20-18))) = uint16(XE)
	goto qG
qH:
	m.StepsLeft = b - 1
	Fn12982(m, gN, f, BL)
	a = m.M
	b = m.StepsLeft
	XO = m.ExcPending
	if XO != 0 {
		goto a
	}
	goto qI
qJ:
	m.StepsLeft = b - 1
	Fn12982(m, gO, f, BM)
	a = m.M
	b = m.StepsLeft
	XV = m.ExcPending
	if XV != 0 {
		goto a
	}
	goto aP
fz:
	BP = 1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = D + BP
	BQ = *(*int32)(unsafe.Add(a, uint32(n)+64))
	BR = 2
	nA = BQ - BR
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = nA
	BS = BQ - BP
	nB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if BR <= nB {
		goto qU
	}
qV:
	X4 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	m.StepsLeft = b - 1
	Fn12983(m, n, X4, nA, 16)
	a = m.M
	b = m.StepsLeft
	X5 = m.ExcPending
	if X5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12905(m, f, BS)
	a = m.M
	b = m.StepsLeft
	X6 = m.ExcPending
	if X6 != 0 {
		goto a
	}
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = nD
	X7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(v)+336)) = X7
	m.StepsLeft = b - 1
	X8 = Fn12414(m, z, 8520482, v+336)
	a = m.M
	b = m.StepsLeft
	X9 = m.ExcPending
	if X9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Ya = Fn12834(m, f, 118, nD, 3, nD, X8, -7)
	a = m.M
	b = m.StepsLeft
	Yb = m.ExcPending
	if Yb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Yc = Fn12980(m, f, 0, -1)
	a = m.M
	b = m.StepsLeft
	Yd = m.ExcPending
	if Yd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12905(m, f, nA)
	a = m.M
	b = m.StepsLeft
	Ye = m.ExcPending
	if Ye != 0 {
		goto a
	}
	goto fA
qU:
	BT = nB + 1
	nC = dw + nB<<4 - 8
qW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.StepsLeft = b - 1
	Fn12918(m, n, X2, BS, 0)
	a = m.M
	b = m.StepsLeft
	X3 = m.ExcPending
	if X3 != 0 {
		goto a
	}
	BU = BT - 1
	if 2 < uint32(BU) {
		BT = BU
		nC = nC - 16
		goto qW
	}
	goto qV
fC:
	BX = 0
	m.StepsLeft = b - 1
	a4 = Fn12984(m, n, w, D, BX, BX, v+508, nG, nF)
	a = m.M
	b = m.StepsLeft
	Yg = m.ExcPending
	if Yg != 0 {
		goto a
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if Yh != 0 {
		goto qX
	}
	BY = dx
qY:
	Yk = *(*int32)(unsafe.Add(a, uint32(v)+512))
	a5 = Yk + nH
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	nI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Yl = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Yl <= nI {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nI + 1
	Yo = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dy = Yo + nI*20
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = BZ
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(dy))) = 64796
q0:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Yp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Yp <= gP {
		goto q1
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = gP + 1
	Ys = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dz = Ys + gP*20
	*(*int32)(unsafe.Add(a, uint32(dz)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(dz))) = 46
	B0 = gP
q2:
	Yt = *(*int32)(unsafe.Add(a, uint32(f)))
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(Yt)+83)))
	if Yu != 0 {
		goto cp
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Yw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	nJ = Yv + Yw*20
	B1 = nJ - 19
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(B1))))
	if Yx != 0 {
		goto q3
	}
	Yz = 250
	*(*uint8)(unsafe.Add(a, uint32(B1))) = uint8(Yz)
	*(*int32)(unsafe.Add(a, uint32(nJ-4))) = w
cp:
	YA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = YA
	B2 = 0
	m.StepsLeft = b - 1
	YB = Fn12414(m, z, 9028099, v+320)
	a = m.M
	b = m.StepsLeft
	YC = m.ExcPending
	if YC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	YD = Fn12834(m, f, 118, B2, 3, B2, YB, -7)
	a = m.M
	b = m.StepsLeft
	YE = m.ExcPending
	if YE != 0 {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(f)+108))
	YF = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if YF <= nK {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nK + 1
	YI = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nL = YI + nK*20
	*(*int32)(unsafe.Add(a, uint32(nL)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nL)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nL))) = 30064771184
q5:
	m.StepsLeft = b - 1
	YJ = Fn12980(m, f, 0, -1)
	a = m.M
	b = m.StepsLeft
	YK = m.ExcPending
	if YK != 0 {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(f)+108))
	YL = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if YL <= nM {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nM + 1
	YO = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gQ = YO + nM*20
	B5 = 0
	*(*int32)(unsafe.Add(a, uint32(gQ)+16)) = B5
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = B5
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(gQ))) = 9
q7:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+108))
	YP = *(*int32)(unsafe.Add(a, uint32(f)))
	YQ = int32(*(*uint8)(unsafe.Add(a, uint32(YP)+83)))
	if YQ != 0 {
		goto q8
	}
	YR = *(*int32)(unsafe.Add(a, uint32(f)+104))
	B6 = YR + B0*20
q9:
	*(*int32)(unsafe.Add(a, uint32(B6)+8)) = dA
	YS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if YS <= dA {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dA + 1
	YV = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nN = YV + dA*20
	*(*int32)(unsafe.Add(a, uint32(nN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nN)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(nN))) = 118
	nO = dA
rb:
	YW = *(*int32)(unsafe.Add(a, uint32(f)))
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(YW)+83)))
	if YX == 0 {
		goto rc
	}
rd:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Y1 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Y1 <= nP {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nP + 1
	Y4 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nQ = Y4 + nP*20
	*(*int32)(unsafe.Add(a, uint32(nQ)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nQ)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nQ))) = 30064771184
rf:
	gR = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Y5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Y5 <= gR {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = gR + 1
	Y8 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nR = Y8 + gR*20
	*(*int32)(unsafe.Add(a, uint32(nR)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nR)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(nR))) = 118
	nS = gR
rh:
	Y9 = *(*int32)(unsafe.Add(a, uint32(f)))
	Za = int32(*(*uint8)(unsafe.Add(a, uint32(Y9)+83)))
	if Za == 0 {
		goto ri
	}
rj:
	nT = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Ze = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Ze <= nT {
		goto rk
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nT + 1
	Zh = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nU = Zh + nT*20
	*(*int32)(unsafe.Add(a, uint32(nU)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nU)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nU))) = 17179869296
rl:
	Zi = *(*int32)(unsafe.Add(a, uint32(w)))
	gS = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Zj = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Zj <= gS {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = gS + 1
	Zm = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nV = Zm + gS*20
	*(*int32)(unsafe.Add(a, uint32(nV)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nV)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(nV))) = 118
	cA = gS
rn:
	Zn = *(*int32)(unsafe.Add(a, uint32(f)))
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(Zn)+83)))
	if Zo == 0 {
		goto ro
	}
rp:
	nW = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Zs = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Zs <= nW {
		goto rq
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = nW + 1
	Zv = *(*int32)(unsafe.Add(a, uint32(f)+104))
	nX = Zv + nW*20
	*(*int32)(unsafe.Add(a, uint32(nX)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nX)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nX))) = 17179869296
rr:
	Cg = 0
	Ch = Cg - BW
	m.StepsLeft = b - 1
	Zw = Fn12980(m, f, Cg, -1)
	a = m.M
	b = m.StepsLeft
	Zx = m.ExcPending
	if Zx != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Zy = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	Zz = *(*int32)(unsafe.Add(a, uint32(gT)+68))
	if Zy+Zz < 0 {
		goto rs
	}
	ZB = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	ZC = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(ZB+Ch<<2))) = ZC
rt:
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if ZD&128 == 0 {
		goto ru
	}
rv:
	ZS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if ZS == 0 {
		goto cq
	}
	nY = 0
	dB = nY
	nZ = nY
	gU = nY
rw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT+nZ)))
	if ZU == 11115904 {
		dE = gU
		goto cr
	}
	if gU == 0 {
		goto rx
	}
	dC = gU
ry:
	n0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	ZW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ZW <= n0 {
		goto rz
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = n0 + 1
	ZZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dD = ZZ + n0*20
	*(*int32)(unsafe.Add(a, uint32(dD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(dD))) = 95
rA:
	Cl = dB + a4
	n1 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Z0 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Z0 <= n1 {
		goto rB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = n1 + 1
	Z3 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gV = Z3 + n1*20
	*(*int32)(unsafe.Add(a, uint32(gV)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = Cl
	*(*int32)(unsafe.Add(a, uint32(gV)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(gV))) = 12884901941
	dE = dC
cr:
	Cm = dB + 1
	Z4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if uint32(Cm) < uint32(Z4) {
		dB = Cm
		nZ = nZ + 4
		gU = dE
		goto rw
	}
	if dE == 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Z5 = Fn12841(m, f, 9)
	a = m.M
	b = m.StepsLeft
	Z6 = m.ExcPending
	if Z6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12905(m, f, dE)
	a = m.M
	b = m.StepsLeft
	Z7 = m.ExcPending
	if Z7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 3, 9028200)
	a = m.M
	b = m.StepsLeft
	Z8 = m.ExcPending
	if Z8 != 0 {
		goto a
	}
	Cn = 3
	m.StepsLeft = b - 1
	Z9 = Fn12704(m, f, 112, 7, Cn, Cn)
	a = m.M
	b = m.StepsLeft
	aaa = m.ExcPending
	if aaa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 4, 9028040)
	a = m.M
	b = m.StepsLeft
	aab = m.ExcPending
	if aab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12852(m, f, cA-1)
	a = m.M
	b = m.StepsLeft
	aac = m.ExcPending
	if aac != 0 {
		goto a
	}
	aad = *(*int32)(unsafe.Add(a, uint32(f)))
	aae = int32(*(*uint8)(unsafe.Add(a, uint32(aad)+83)))
	if aae != 0 {
		goto rC
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Co = aaf + Z5*20
rD:
	aag = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(Co)+8)) = aag
cq:
	aah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+54)))
	if aah != 0 {
		goto rE
	}
rF:
	aaF = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aaG = *(*int32)(unsafe.Add(a, uint32(f)))
	aaH = int32(*(*uint8)(unsafe.Add(a, uint32(aaG)+83)))
	if aaH != 0 {
		goto rG
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Cv = aaI + Zw*20
rH:
	*(*int32)(unsafe.Add(a, uint32(Cv)+8)) = aaF
	Cw = *(*int32)(unsafe.Add(a, uint32(v)+508))
	if Cw == 0 {
		goto cs
	}
	Cx = Cw ^ -1
	n5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	aaJ = *(*int32)(unsafe.Add(a, uint32(gW)+64))
	aaK = *(*int32)(unsafe.Add(a, uint32(gW)+68))
	if aaJ+aaK < 0 {
		goto rI
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	aaN = *(*int32)(unsafe.Add(a, uint32(n5)+108))
	*(*int32)(unsafe.Add(a, uint32(aaM+Cx<<2))) = aaN
cs:
	Cy = a4
	Cz = w
	CA = BY
	goto fD
qX:
	m.StepsLeft = b - 1
	Yi = Fn12703(m, f, 87, dx+cx, 1)
	a = m.M
	b = m.StepsLeft
	Yj = m.ExcPending
	if Yj != 0 {
		goto a
	}
	BY = dx + 1
	goto qY
qZ:
	m.StepsLeft = b - 1
	Ym = Fn12418(m, f, 28, a5, bU, a4, BZ)
	a = m.M
	b = m.StepsLeft
	Yn = m.ExcPending
	if Yn != 0 {
		goto a
	}
	goto q0
q1:
	m.StepsLeft = b - 1
	Yq = Fn12430(m, f, 46, a5, bU, a4)
	a = m.M
	b = m.StepsLeft
	Yr = m.ExcPending
	if Yr != 0 {
		goto a
	}
	B0 = Yq
	goto q2
q3:
	m.StepsLeft = b - 1
	Fn12420(m, f, nJ-20, w, -6)
	a = m.M
	b = m.StepsLeft
	Yy = m.ExcPending
	if Yy != 0 {
		goto a
	}
	goto cp
q4:
	B3 = 3
	m.StepsLeft = b - 1
	YG = Fn12430(m, f, 112, 7, B3, B3)
	a = m.M
	b = m.StepsLeft
	YH = m.ExcPending
	if YH != 0 {
		goto a
	}
	goto q5
q6:
	B4 = 0
	m.StepsLeft = b - 1
	YM = Fn12430(m, f, 9, B4, bU, B4)
	a = m.M
	b = m.StepsLeft
	YN = m.ExcPending
	if YN != 0 {
		goto a
	}
	goto q7
q8:
	B6 = 57637072
	goto q9
ra:
	B7 = 0
	m.StepsLeft = b - 1
	YT = Fn12430(m, f, 118, B7, 3, B7)
	a = m.M
	b = m.StepsLeft
	YU = m.ExcPending
	if YU != 0 {
		goto a
	}
	nO = YT
	goto rb
rc:
	YY = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if nO < 0 {
		goto rJ
	}
	B8 = nO
rK:
	m.StepsLeft = b - 1
	Fn12420(m, f, YY+B8*20, 9028200, 0)
	a = m.M
	b = m.StepsLeft
	Y0 = m.ExcPending
	if Y0 != 0 {
		goto a
	}
	goto rd
rJ:
	YZ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	B8 = YZ - 1
	goto rK
re:
	B9 = 3
	m.StepsLeft = b - 1
	Y2 = Fn12430(m, f, 112, 7, B9, B9)
	a = m.M
	b = m.StepsLeft
	Y3 = m.ExcPending
	if Y3 != 0 {
		goto a
	}
	goto rf
rg:
	Ca = 0
	m.StepsLeft = b - 1
	Y6 = Fn12430(m, f, 118, Ca, 4, Ca)
	a = m.M
	b = m.StepsLeft
	Y7 = m.ExcPending
	if Y7 != 0 {
		goto a
	}
	nS = Y6
	goto rh
ri:
	Zb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if nS < 0 {
		goto rL
	}
	Cb = nS
rM:
	m.StepsLeft = b - 1
	Fn12420(m, f, Zb+Cb*20, 9028067, 0)
	a = m.M
	b = m.StepsLeft
	Zd = m.ExcPending
	if Zd != 0 {
		goto a
	}
	goto rj
rL:
	Zc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Cb = Zc - 1
	goto rM
rk:
	Cc = 3
	m.StepsLeft = b - 1
	Zf = Fn12430(m, f, 112, 4, Cc, Cc)
	a = m.M
	b = m.StepsLeft
	Zg = m.ExcPending
	if Zg != 0 {
		goto a
	}
	goto rl
rm:
	Cd = 0
	m.StepsLeft = b - 1
	Zk = Fn12430(m, f, 118, Cd, 4, Cd)
	a = m.M
	b = m.StepsLeft
	Zl = m.ExcPending
	if Zl != 0 {
		goto a
	}
	cA = Zk
	goto rn
ro:
	Zp = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if cA < 0 {
		goto rN
	}
	Ce = cA
rO:
	m.StepsLeft = b - 1
	Fn12420(m, f, Zp+Ce*20, Zi, 0)
	a = m.M
	b = m.StepsLeft
	Zr = m.ExcPending
	if Zr != 0 {
		goto a
	}
	goto rp
rN:
	Zq = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Ce = Zq - 1
	goto rO
rq:
	Cf = 3
	m.StepsLeft = b - 1
	Zt = Fn12430(m, f, 112, 4, Cf, Cf)
	a = m.M
	b = m.StepsLeft
	Zu = m.ExcPending
	if Zu != 0 {
		goto a
	}
	goto rr
rs:
	m.StepsLeft = b - 1
	Fn12982(m, gT, f, Ch)
	a = m.M
	b = m.StepsLeft
	ZA = m.ExcPending
	if ZA != 0 {
		goto a
	}
	goto rt
ru:
	m.StepsLeft = b - 1
	ZE = Fn12703(m, f, 144, a5, 3)
	a = m.M
	b = m.StepsLeft
	ZF = m.ExcPending
	if ZF != 0 {
		goto a
	}
	ZG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	m.StepsLeft = b - 1
	ZH = Fn12704(m, f, 54, 3, 0, a4+ZG-1)
	a = m.M
	b = m.StepsLeft
	ZI = m.ExcPending
	if ZI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 3, 9028158)
	a = m.M
	b = m.StepsLeft
	ZJ = m.ExcPending
	if ZJ != 0 {
		goto a
	}
	Ci = 3
	m.StepsLeft = b - 1
	ZK = Fn12704(m, f, 112, 7, Ci, Ci)
	a = m.M
	b = m.StepsLeft
	ZL = m.ExcPending
	if ZL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 4, 9028088)
	a = m.M
	b = m.StepsLeft
	ZM = m.ExcPending
	if ZM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12852(m, f, cA-1)
	a = m.M
	b = m.StepsLeft
	ZN = m.ExcPending
	if ZN != 0 {
		goto a
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(f)))
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(ZO)+83)))
	if ZP != 0 {
		goto rP
	}
	ZQ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Cj = ZQ + ZH*20
rQ:
	ZR = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(Cj)+8)) = ZR
	goto rv
rP:
	Cj = 57637072
	goto rQ
rx:
	ZV = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Ck = ZV - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = Ck
	dC = Ck
	goto ry
rz:
	m.StepsLeft = b - 1
	ZX = Fn12430(m, f, 95, a5, dB, 3)
	a = m.M
	b = m.StepsLeft
	ZY = m.ExcPending
	if ZY != 0 {
		goto a
	}
	goto rA
rB:
	m.StepsLeft = b - 1
	Z1 = Fn12430(m, f, 53, 3, dC, Cl)
	a = m.M
	b = m.StepsLeft
	Z2 = m.ExcPending
	if Z2 != 0 {
		goto a
	}
	dE = dC
	goto cr
rC:
	Co = 57637072
	goto rD
rE:
	aai = *(*int32)(unsafe.Add(a, uint32(n)+64))
	cB = aai - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = cB
	aaj = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if aaj != 0 {
		goto rR
	}
rS:
	m.StepsLeft = b - 1
	aas = Fn12842(m, f, 39, a5)
	a = m.M
	b = m.StepsLeft
	aat = m.ExcPending
	if aat != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12852(m, f, cB)
	a = m.M
	b = m.StepsLeft
	aau = m.ExcPending
	if aau != 0 {
		goto a
	}
	aav = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aaw = *(*int32)(unsafe.Add(a, uint32(f)))
	aax = int32(*(*uint8)(unsafe.Add(a, uint32(aaw)+83)))
	if aax != 0 {
		goto rT
	}
	aay = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Cu = aay + aas*20
rU:
	*(*int32)(unsafe.Add(a, uint32(Cu)+8)) = aav
	aaz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	m.StepsLeft = b - 1
	aaA = Fn12431(m, f, 41, a5, cB, a4, aaz)
	a = m.M
	b = m.StepsLeft
	aaB = m.ExcPending
	if aaB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12979(m, f, 3, 9027984)
	a = m.M
	b = m.StepsLeft
	aaC = m.ExcPending
	if aaC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12852(m, f, cA)
	a = m.M
	b = m.StepsLeft
	aaD = m.ExcPending
	if aaD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12905(m, f, cB)
	a = m.M
	b = m.StepsLeft
	aaE = m.ExcPending
	if aaE != 0 {
		goto a
	}
	goto rF
rR:
	Cp = 0
	n2 = Cp
	n3 = Cp
rV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Cq = int32(*(*int16)(unsafe.Add(a, uint32(aak+n2))))
	if 0 <= Cq {
		goto rW
	}
rX:
	Cr = a4 + n3
	n4 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aan = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aan <= n4 {
		goto rY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = n4 + 1
	aaq = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dF = aaq + n4*20
	Cs = 0
	*(*int32)(unsafe.Add(a, uint32(dF)+16)) = Cs
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = Cs
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = Cr
	*(*int32)(unsafe.Add(a, uint32(dF))) = 51
ct:
	Ct = n3 + 1
	aar = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if uint32(Ct) < uint32(aar) {
		n2 = n2 + 2
		n3 = Ct
		goto rV
	}
	goto rS
rW:
	aal = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aam = int32(*(*uint8)(unsafe.Add(a, uint32(aal+Cq*12)+4)))
	if aam&15 != 0 {
		goto ct
	}
	goto rX
rY:
	m.StepsLeft = b - 1
	aao = Fn12430(m, f, 51, Cr, cB, 0)
	a = m.M
	b = m.StepsLeft
	aap = m.ExcPending
	if aap != 0 {
		goto a
	}
	goto ct
rT:
	Cu = 57637072
	goto rU
rG:
	Cv = 57637072
	goto rH
rI:
	m.StepsLeft = b - 1
	Fn12982(m, gW, n5, Cx)
	a = m.M
	b = m.StepsLeft
	aaL = m.ExcPending
	if aaL != 0 {
		goto a
	}
	goto cs
fE:
	CD = 57637072
	goto fF
fG:
	gX = do + Av + 8
	gY = CE
	gZ = 0
rZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(gY)+36))
	if aaV != 0 {
		goto r0
	}
	CL = gZ
r1:
	CM = *(*int32)(unsafe.Add(a, uint32(gY)+20))
	if CM != 0 {
		gX = gX + 1
		gY = CM
		gZ = CL
		goto rZ
	}
	goto fH
r0:
	CF = gZ + cx
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aaW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aaW <= g0 {
		goto r2
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = g0 + 1
	aaZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dG = aaZ + g0*20
	CG = 0
	*(*int32)(unsafe.Add(a, uint32(dG)+16)) = CG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = CG
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = CF
	*(*int32)(unsafe.Add(a, uint32(dG))) = 54
	CH = g0
r3:
	aa0 = *(*int32)(unsafe.Add(a, uint32(gY)))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aa1 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aa1 <= g1 {
		goto r4
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = g1 + 1
	aa4 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	n6 = aa4 + g1*20
	*(*int32)(unsafe.Add(a, uint32(n6)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n6)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(n6))) = 118
	n7 = g1
r5:
	aa5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa5)+83)))
	if aa6 == 0 {
		goto r6
	}
r7:
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aba = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aba <= n8 {
		goto r8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = n8 + 1
	abd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	n9 = abd + n8*20
	*(*int32)(unsafe.Add(a, uint32(n9)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n9)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(n9))) = 17179869296
r9:
	m.StepsLeft = b - 1
	abe = Fn12980(m, f, 0, -1)
	a = m.M
	b = m.StepsLeft
	abf = m.ExcPending
	if abf != 0 {
		goto a
	}
	abg = *(*int32)(unsafe.Add(a, uint32(f)+108))
	abh = *(*int32)(unsafe.Add(a, uint32(f)))
	abi = int32(*(*uint8)(unsafe.Add(a, uint32(abh)+83)))
	if abi != 0 {
		goto sa
	}
	abj = *(*int32)(unsafe.Add(a, uint32(f)+104))
	CK = abj + CH*20
sb:
	*(*int32)(unsafe.Add(a, uint32(CK)+8)) = abg
	CL = gZ + 1
	goto r1
r2:
	m.StepsLeft = b - 1
	aaX = Fn12430(m, f, 54, CF, 0, gX)
	a = m.M
	b = m.StepsLeft
	aaY = m.ExcPending
	if aaY != 0 {
		goto a
	}
	CH = aaX
	goto r3
r4:
	CI = 0
	m.StepsLeft = b - 1
	aa2 = Fn12430(m, f, 118, CI, 4, CI)
	a = m.M
	b = m.StepsLeft
	aa3 = m.ExcPending
	if aa3 != 0 {
		goto a
	}
	n7 = aa2
	goto r5
r6:
	aa7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if n7 < 0 {
		goto sc
	}
	CJ = n7
sd:
	m.StepsLeft = b - 1
	Fn12420(m, f, aa7+CJ*20, aa0, 0)
	a = m.M
	b = m.StepsLeft
	aa9 = m.ExcPending
	if aa9 != 0 {
		goto a
	}
	goto r7
sc:
	aa8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	CJ = aa8 - 1
	goto sd
r8:
	m.StepsLeft = b - 1
	abb = Fn12430(m, f, 112, 4, 2, 3)
	a = m.M
	b = m.StepsLeft
	abc = m.ExcPending
	if abc != 0 {
		goto a
	}
	goto r9
sa:
	CK = 57637072
	goto sb
fI:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if 7 < uint32(oa) {
		goto Y
	}
	abk = oa + 1
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(abk)
	*(*int32)(unsafe.Add(a, uint32(cu+oa<<2))) = cx
	goto Y
fJ:
	if bQ == 0 {
		goto E
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if 7 < uint32(oc) {
		goto E
	}
	abm = oc + 1
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(abm)
	*(*int32)(unsafe.Add(a, uint32(cu+oc<<2))) = bQ
	goto E
fL:
	if aE == bV {
		goto fM
	}
	goto o
fN:
	abr = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	of = *(*int32)(unsafe.Add(a, uint32(abr)))
	CP = 0
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(of))))
	if CQ != 0 {
		goto se
	}
	oh = CP
sf:
	CV = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if CV != 0 {
		goto sg
	}
	CX = a6 + 4
	CY = a6 + 8
sh:
	CZ = *(*int32)(unsafe.Add(a, uint32(CX)))
	if CZ != 0 {
		goto si
	}
sj:
	abz = *(*int32)(unsafe.Add(a, _consts[53]))
	C5 = abz
sk:
	if C5 == 0 {
		goto o
	}
	goto fO
se:
	CR = CQ
	og = of + 1
	CS = CP
sl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = (CS + CR&223) * -1640531535
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	if CU != 0 {
		CR = CU
		og = og + 1
		CS = CT
		goto sl
	}
	oh = CT
	goto sf
sg:
	abs = *(*int32)(unsafe.Add(a, uint32(a6)))
	abt = base.I32_rem_u_s(oh, abs)
	CW = CV + abt<<3
	CX = CW
	CY = CW + 4
	goto sh
si:
	C0 = CY
	C1 = CZ
sm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(C0)))
	abu = *(*int32)(unsafe.Add(a, uint32(g3)+16))
	if oh != abu {
		goto cu
	}
	abv = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	oi = abv
	oj = of
sn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(oi))))
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(oj))))
	if ok == C2 {
		goto so
	}
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(ok)+uint32(_consts[3]))))
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(C2)+uint32(_consts[3]))))
	if abx != aby {
		goto cu
	}
sp:
	C3 = 1
	oi = oi + C3
	oj = oj + C3
	goto sn
cu:
	C4 = C1 - 1
	if C4 != 0 {
		C0 = g3
		C1 = C4
		goto sm
	}
	goto sj
so:
	if ok != 0 {
		goto sp
	}
	abw = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	C5 = abw
	goto sk
fP:
	C8 = 57637072
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(cG)+116)) = 8777068
	Db = 255
	*(*uint8)(unsafe.Add(a, uint32(cG)+101)) = uint8(Db)
	*(*int32)(unsafe.Add(a, uint32(cG)+56)) = 8628484
	*(*uint8)(unsafe.Add(a, uint32(cG)+41)) = uint8(Db)
	abS = *(*int32)(unsafe.Add(a, uint32(g4)+520))
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 1 - abS
	goto fS
fT:
	Dc = 57637072
	goto fU
em:
	De = 0
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = De
	m.StepsLeft = b - 1
	abZ = Fn12407(m, c, dQ+12)
	a = m.M
	b = m.StepsLeft
	ab0 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	dR = base.B2i32(ab0 != De)
	goto a7
sq:
	dR = Dd
	goto a7
au:
	Dm = cH + 1
	if Dm != 8 {
		cH = Dm
		goto en
	}
	goto sq
ep:
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(Dg)+uint32(_consts[3]))))
	ab4 = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(ab4)+uint32(_consts[3]))))
	if Dh != Di {
		Dk = Dh
		Dl = Di
		goto eq
	}
	g6 = 1
	Dj = Df - g6
	if uint32(g6) < uint32(Dj) {
		g5 = g5 + g6
		oq = oq + g6
		Df = Dj
		goto eo
	}
	goto a6
er:
	or = 11135152
	goto es
et:
	os = 12
	goto eu
sr:
	j = d
	i = e
	k = c
	l = h
	goto b
ei:
	Dr = 0
	m.StepsLeft = b - 1
	acj = Fn12412(m, l0, Dr, c, Dq)
	a = m.M
	b = m.StepsLeft
	ack = m.ExcPending
	if ack != 0 {
		goto a
	}
	E = acj
	dU = Dr
	goto ej
ek:
	Ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Dt = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if Dt == 0 {
		goto ss
	}
	Du = -1
	ou = Ds + 12
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dv = Du + 1
	acp = *(*int32)(unsafe.Add(a, uint32(ou)))
	if Dt != acp {
		Du = Dv
		ou = ou + 16
		goto st
	}
	bv = Dv
su:
	ov = *(*int32)(unsafe.Add(a, uint32(Ds+bv<<4)))
	m.StepsLeft = b - 1
	Fn12843(m, l0, bv)
	a = m.M
	b = m.StepsLeft
	acq = m.ExcPending
	if acq != 0 {
		goto a
	}
	acr = *(*int32)(unsafe.Add(a, uint32(E)+20))
	acs = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn12921(m, l0, bv, acr, 0, acs)
	a = m.M
	b = m.StepsLeft
	act = m.ExcPending
	if act != 0 {
		goto a
	}
	acu = int32(*(*int16)(unsafe.Add(a, uint32(E)+34)))
	Dw = b6 + acu
	acv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if acv < Dw {
		goto sv
	}
sw:
	m.StepsLeft = b - 1
	Fn12835(m, l0, 0, bv, E, 113)
	a = m.M
	b = m.StepsLeft
	acw = m.ExcPending
	if acw != 0 {
		goto a
	}
	acx = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn12979(m, g, ot, acx)
	a = m.M
	b = m.StepsLeft
	acy = m.ExcPending
	if acy != 0 {
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if Dx == 0 {
		goto sx
	}
	g9 = Dx
	ha = 1
sy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acz = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	m.StepsLeft = b - 1
	dV = Fn12424(m, e, acz, ov)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto cv
	}
	Dy = 0
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = Dy
	acA = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	acB = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.StepsLeft = b - 1
	Fn12921(m, l0, bv, acA, Dy, acB)
	a = m.M
	b = m.StepsLeft
	acC = m.ExcPending
	if acC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	acD = Fn12985(m, l0, dV, g9, d+520, 0)
	a = m.M
	b = m.StepsLeft
	acE = m.ExcPending
	if acE != 0 {
		goto a
	}
	if acD != 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if ow == 0 {
		goto sz
	}
	acG = *(*int32)(unsafe.Add(a, uint32(ow)+44))
	m.StepsLeft = b - 1
	acH = Fn12704(m, g, 113, ha, acG, bv)
	a = m.M
	b = m.StepsLeft
	acI = m.ExcPending
	if acI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12943(m, l0, ow)
	a = m.M
	b = m.StepsLeft
	acJ = m.ExcPending
	if acJ != 0 {
		goto a
	}
cv:
	Dz = ha + 1
	DA = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if DA != 0 {
		g9 = DA
		ha = Dz
		goto sy
	}
	ox = Dz
sA:
	acK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if acK < ox {
		goto sB
	}
sC:
	m.StepsLeft = b - 1
	DB = Fn12842(m, g, 35, 0)
	a = m.M
	b = m.StepsLeft
	acL = m.ExcPending
	if acL != 0 {
		goto a
	}
	DC = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if DC != 0 {
		goto sD
	}
sE:
	m.StepsLeft = b - 1
	adE = Fn12703(m, g, 39, 0, DB+1)
	a = m.M
	b = m.StepsLeft
	adF = m.ExcPending
	if adF != 0 {
		goto a
	}
	adG = *(*int32)(unsafe.Add(a, uint32(g)+108))
	adH = *(*int32)(unsafe.Add(a, uint32(g)))
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(adH)+83)))
	if adI != 0 {
		goto sF
	}
	adJ = *(*int32)(unsafe.Add(a, uint32(g)+104))
	DT = adJ + DB*20
sG:
	*(*int32)(unsafe.Add(a, uint32(DT)+8)) = adG
	if dU != 0 {
		Dq = ov
		g8 = dU
		goto a4
	}
	goto sr
ss:
	bv = -32768
	goto su
sv:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Dw
	goto sw
sx:
	ox = 1
	goto sA
sz:
	m.StepsLeft = b - 1
	Fn12835(m, l0, ha, bv, dV, 113)
	a = m.M
	b = m.StepsLeft
	acF = m.ExcPending
	if acF != 0 {
		goto a
	}
	goto cv
sB:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ox
	goto sC
sD:
	am = DC
	dW = 1
sH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	oy = Fn12424(m, e, acM, ov)
	a = m.M
	b = m.StepsLeft
	DD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+516)) = DD
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = DD
	if oy != 0 {
		goto sI
	}
sJ:
	DE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dX = DE - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dX
	DF = *(*int32)(unsafe.Add(a, uint32(am)+20))
	DG = DF + b6
	acP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if acP < DG {
		goto sK
	}
	oz = DF
sL:
	if 0 < oz {
		goto sM
	}
	oF = oz
sN:
	oG = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if oG != 0 {
		goto sO
	}
	if oy == 0 {
		goto cw
	}
	ac5 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	ac6 = Fn12704(m, g, 29, dW, ac5+2, b6)
	a = m.M
	b = m.StepsLeft
	ac7 = m.ExcPending
	if ac7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12852(m, g, dX)
	a = m.M
	b = m.StepsLeft
	ac8 = m.ExcPending
	if ac8 != 0 {
		goto a
	}
cw:
	ac9 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if ac9&128 != 0 {
		goto sP
	}
	DP = 136
sQ:
	m.StepsLeft = b - 1
	ada = Fn12703(m, g, DP, 0, g7+2)
	a = m.M
	b = m.StepsLeft
	adb = m.ExcPending
	if adb != 0 {
		goto a
	}
	adc = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = dW - 1
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = adc
	m.StepsLeft = b - 1
	Fn12978(m, g, g7+3, 8825128, d+304)
	a = m.M
	b = m.StepsLeft
	add = m.ExcPending
	if add != 0 {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ade = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if ade <= oH {
		goto sR
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = oH + 1
	adh = *(*int32)(unsafe.Add(a, uint32(g)+104))
	hb = adh + oH*20
	*(*int32)(unsafe.Add(a, uint32(hb)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(hb)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hb))) = 85
sS:
	DQ = 0
	DR = DQ - DE
	hc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	adi = *(*int32)(unsafe.Add(a, uint32(hc)+64))
	adj = *(*int32)(unsafe.Add(a, uint32(hc)+68))
	if adi+adj < DQ {
		goto sT
	}
	adl = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	adm = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(adl+DR<<2))) = adm
sU:
	an = *(*int32)(unsafe.Add(a, uint32(d)+516))
	if an == 0 {
		goto ar
	}
	adn = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(adn) <= uint32(an) {
		goto cx
	}
	ado = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ado) <= uint32(an) {
		goto sV
	}
	adq = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(an) < uint32(adq) {
		goto cx
	}
	adr = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(an))) = adr
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = an
ar:
	DS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if DS != 0 {
		am = DS
		dW = dW + 1
		goto sH
	}
	goto sE
sI:
	m.StepsLeft = b - 1
	acN = Fn12985(m, l0, oy, am, d+520, d+516)
	a = m.M
	b = m.StepsLeft
	acO = m.ExcPending
	if acO != 0 {
		goto a
	}
	goto sJ
sK:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = DG
	acQ = *(*int32)(unsafe.Add(a, uint32(am)+20))
	oz = acQ
	goto sL
sM:
	DH = *(*int32)(unsafe.Add(a, uint32(d)+516))
	oA = 0
	oB = am + 36
	oC = DH
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if DH != 0 {
		goto sX
	}
	DI = oB
sY:
	acR = *(*int32)(unsafe.Add(a, uint32(DI)))
	oD = oA + b6
	m.StepsLeft = b - 1
	Fn12944(m, g, E, 0, acR, oD)
	a = m.M
	b = m.StepsLeft
	acS = m.ExcPending
	if acS != 0 {
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(g)+108))
	acT = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if acT <= oE {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = oE + 1
	acW = *(*int32)(unsafe.Add(a, uint32(g)+104))
	dY = acW + oE*20
	DJ = 0
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = DJ
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = DJ
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = oD
	*(*int32)(unsafe.Add(a, uint32(dY))) = 51
s0:
	DK = oA + 1
	DL = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if DK < DL {
		oA = DK
		oB = oB + 8
		oC = oC + 4
		goto sW
	}
	oF = DL
	goto sN
sX:
	DI = oC
	goto sY
sZ:
	m.StepsLeft = b - 1
	acU = Fn12430(m, g, 51, oD, dX, 0)
	a = m.M
	b = m.StepsLeft
	acV = m.ExcPending
	if acV != 0 {
		goto a
	}
	goto s0
sO:
	DM = *(*int32)(unsafe.Add(a, uint32(oG)+16))
	if DM == 0 {
		goto s1
	}
	DN = oF
	DO = DM
s2:
	m.StepsLeft = b - 1
	ac0 = Fn12834(m, g, 97, b6, oF, 0, DO, DN)
	a = m.M
	b = m.StepsLeft
	ac1 = m.ExcPending
	if ac1 != 0 {
		goto a
	}
	ac2 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	ac3 = Fn12431(m, g, 28, dW, dX, b6, ac2)
	a = m.M
	b = m.StepsLeft
	ac4 = m.ExcPending
	if ac4 != 0 {
		goto a
	}
	goto cw
s1:
	m.StepsLeft = b - 1
	acX = Fn12946(m, e, oG)
	a = m.M
	b = m.StepsLeft
	acY = m.ExcPending
	if acY != 0 {
		goto a
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(am)+20))
	DN = acZ
	DO = acX
	goto s2
sP:
	DP = 76
	goto sQ
sR:
	m.StepsLeft = b - 1
	adf = Fn12430(m, g, 85, ot, 4, 0)
	a = m.M
	b = m.StepsLeft
	adg = m.ExcPending
	if adg != 0 {
		goto a
	}
	goto sS
sT:
	m.StepsLeft = b - 1
	Fn12982(m, hc, g, DR)
	a = m.M
	b = m.StepsLeft
	adk = m.ExcPending
	if adk != 0 {
		goto a
	}
	goto sU
cx:
	ads = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if ads != 0 {
		goto s3
	}
	adu = *(*int32)(unsafe.Add(a, _consts[4]))
	if adu != 0 {
		goto s4
	}
s5:
	adC = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[adC].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	adD = m.ExcPending
	if adD != 0 {
		goto a
	}
	goto ar
sV:
	adp = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(an))) = adp
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = an
	goto ar
s3:
	m.StepsLeft = b - 1
	Fn12231(m, e, an)
	a = m.M
	b = m.StepsLeft
	adt = m.ExcPending
	if adt != 0 {
		goto a
	}
	goto ar
s4:
	adv = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	adw = m.T0[adv].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	adx = m.ExcPending
	if adx != 0 {
		goto a
	}
	ady = 57636660
	adz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = adz - adw
	adA = 57636696
	adB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = adB - 1
	goto s5
sF:
	DT = 57637072
	goto sG
eb:
	DY = -32768
	goto ed
ef:
	hd = bw + 40
	oK = 0
s6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adP = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	adQ = *(*int32)(unsafe.Add(a, uint32(hd-4)))
	DZ = 8863637
	adR = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+26)))
	D0 = (adR - 7) & 255
	if uint32(D0) <= 3 {
		goto s7
	}
	D1 = DZ
s8:
	adT = *(*int32)(unsafe.Add(a, uint32(adP+adQ*12)))
	adU = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+25)))
	D2 = (adU - 7) & 255
	if uint32(D2) <= 3 {
		goto s9
	}
	D3 = DZ
ta:
	adW = *(*int32)(unsafe.Add(a, uint32(hd)))
	adX = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(d+300))) = 8888829
	*(*int32)(unsafe.Add(a, uint32(d+296))) = D3
	*(*int32)(unsafe.Add(a, uint32(d+292))) = D1
	*(*int32)(unsafe.Add(a, uint32(d+288))) = adW
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = adT
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = adX
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = oJ
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = oK
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8477152, d+272)
	a = m.M
	b = m.StepsLeft
	adY = m.ExcPending
	if adY != 0 {
		goto a
	}
	D4 = oK + 1
	adZ = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if D4 < adZ {
		hd = hd + 8
		oK = D4
		goto s6
	}
	goto eg
s7:
	adS = *(*int32)(unsafe.Add(a, uint32(D0<<2)+uint32(_consts[54])))
	D1 = adS
	goto s8
s9:
	adV = *(*int32)(unsafe.Add(a, uint32(D2<<2)+uint32(_consts[54])))
	D3 = adV
	goto ta
dY:
	D9 = -1
	goto dZ
d1:
	oO = Ea
tb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = oO
tc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad6 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if ad6 == 0 {
		goto cy
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if oP&262144 != 0 {
		goto td
	}
	Eb = 1
te:
	if Eb == 0 {
		goto cy
	}
	ad7 = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	if ad7 == 0 {
		goto tf
	}
	Ed = 8416932
tg:
	ad9 = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	aea = int32(*(*int16)(unsafe.Add(a, uint32(bx))))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = aea
	*(*int32)(unsafe.Add(a, uint32(d+228))) = oP&D9 ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = Ed
	Ee = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Ee
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ad9
	aeb = *(*int32)(unsafe.Add(a, uint32(oP&3<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aeb
	m.StepsLeft = b - 1
	Fn12978(m, g, Ee, 8634444, d+208)
	a = m.M
	b = m.StepsLeft
	aec = m.ExcPending
	if aec != 0 {
		goto a
	}
cy:
	Ef = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if Ef != 0 {
		bx = Ef
		goto tc
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(oO)+36))
	if Eg != 0 {
		oO = Eg
		goto tb
	}
	goto d2
td:
	Eb = he
	goto te
tf:
	ad8 = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if ad8 != 0 {
		goto th
	}
	Ec = 8527735
ti:
	Ed = Ec
	goto tg
th:
	Ec = 8819674
	goto ti
d4:
	if he != 0 {
		goto tj
	}
	Ek = 3934208
tk:
	by = Ej
tl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aee = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if aee == 0 {
		goto cz
	}
	oR = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if oR&262144 != 0 {
		goto tm
	}
	El = 1
tn:
	if El == 0 {
		goto cz
	}
	aef = *(*int32)(unsafe.Add(a, uint32(by)+24))
	if aef == 0 {
		goto to
	}
	En = 8416932
tp:
	aeh = *(*int32)(unsafe.Add(a, uint32(by)+32))
	aei = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	*(*int32)(unsafe.Add(a, uint32(a8+16))) = aei
	*(*int32)(unsafe.Add(a, uint32(a8+20))) = oR&Ek ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = En
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = aeh
	aej = *(*int32)(unsafe.Add(a, uint32(oR&3<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aej
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8634444, a8)
	a = m.M
	b = m.StepsLeft
	aek = m.ExcPending
	if aek != 0 {
		goto a
	}
cz:
	Eo = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if Eo != 0 {
		by = Eo
		goto tl
	}
	goto d5
tj:
	Ek = -1
	goto tk
tm:
	El = he
	goto tn
to:
	aeg = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if aeg != 0 {
		goto tq
	}
	Em = 8527735
tr:
	En = Em
	goto tp
tq:
	Em = 8819674
	goto tr
dT:
	aep = *(*int32)(unsafe.Add(a, uint32(Eu-4)))
	Ew = 11116952
	aeq = *(*int32)(unsafe.Add(a, uint32(Ev)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(aeq)))
	aer = int32(*(*uint8)(unsafe.Add(a, uint32(oW)+15)))
	if aer != 0 {
		oX = Ew
		goto cA
	}
	aes = *(*int32)(unsafe.Add(a, uint32(oW)))
	if aes == 57385276 {
		oX = Ew
		goto cA
	}
	aet = *(*int32)(unsafe.Add(a, uint32(oW)+184))
	oX = aet
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = oX
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = aep
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = oU
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8477179, d+176)
	a = m.M
	b = m.StepsLeft
	aeu = m.ExcPending
	if aeu != 0 {
		goto a
	}
	aev = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oY = aev
	goto dU
dN:
	EB = -32768
	goto dP
a3:
	E6 = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	if E6 == 0 {
		goto ts
	}
	aeU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E7 = -1
	pe = aeU + 12
tt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E8 = E7 + 1
	aeV = *(*int32)(unsafe.Add(a, uint32(pe)))
	if E6 != aeV {
		E7 = E8
		pe = pe + 16
		goto tt
	}
	E9 = E8
tu:
	hA = hn & 1079201430653258997
	aeW = base.B2i32(hA == 0)
	if hA == 0 {
		goto tv
	}
	Fa = 3
tw:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Fa
	if hA == 0 {
		goto tx
	}
	Fb = 50
ty:
	Fc = int32(*(*uint16)(unsafe.Add(a, uint32(bz+Fb))))
	aeX = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	Fn12843(m, l0, E9)
	a = m.M
	b = m.StepsLeft
	aeY = m.ExcPending
	if aeY != 0 {
		goto a
	}
	if Fc == 0 {
		j = d
		i = e
		k = c
		l = h
		goto b
	}
	pf = 0
	pg = pf
	ph = pf
	d1 = pf
tz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeZ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	pi = int32(*(*int16)(unsafe.Add(a, uint32(aeZ+pg))))
	if 0 <= pi {
		goto tA
	}
	Fd = 0
tB:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = Fd
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = pi
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = d1
	m.StepsLeft = b - 1
	Fn12978(m, g, 1, 8825106, d+128)
	a = m.M
	b = m.StepsLeft
	ae2 = m.ExcPending
	if ae2 != 0 {
		goto a
	}
	if hA == 0 {
		goto tC
	}
tD:
	ae9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	afa = Fn12703(m, g, 85, 1, ae9)
	a = m.M
	b = m.StepsLeft
	afb = m.ExcPending
	if afb != 0 {
		goto a
	}
	Fe = d1 + 1
	if Fe != Fc {
		pg = pg + 2
		ph = ph + 4
		d1 = Fe
		goto tz
	}
	j = d
	i = e
	k = c
	l = h
	goto b
dI:
	aeF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = EF
tE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EH = base.B2i32(uint32(d0) < 2)
	EI = aeF + (d0^EH)<<4
	hf = *(*int32)(unsafe.Add(a, uint32(EI)+12))
	if x == 0 {
		goto aQ
	}
	aeG = *(*int32)(unsafe.Add(a, uint32(EI)))
	o2 = aeG
	o3 = x
tF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(o3))))
	if o4 == EJ {
		goto tG
	}
	aeH = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[3]))))
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(EJ)+uint32(_consts[3]))))
	if aeH != aeI {
		goto tH
	}
tI:
	EK = 1
	o2 = o2 + EK
	o3 = o3 + EK
	goto tF
aR:
	E3 = d0 + 1
	if E3 != EG {
		d0 = E3
		goto tE
	}
	goto dJ
aQ:
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if EM == 0 {
		goto tJ
	}
	EN = EM
	o6 = c + 1
	EO = 0
tK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EP = (EO + EN&223) * -1640531535
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(o6))))
	if EQ != 0 {
		EN = EQ
		o6 = o6 + 1
		EO = EP
		goto tK
	}
	o7 = EP
tL:
	ER = *(*int32)(unsafe.Add(a, uint32(hf)+36))
	if ER != 0 {
		goto tM
	}
	ET = hf + 28
	EU = hf + 32
tN:
	EV = 57637052
	EW = *(*int32)(unsafe.Add(a, uint32(ET)))
	if EW == 0 {
		pb = EV
		goto aS
	}
	EX = EU
	EY = EW
tO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(EX)))
	aeN = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	if o7 != aeN {
		goto cB
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	o8 = aeO
	o9 = c
tP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(o8))))
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(o9))))
	if pa == EZ {
		goto tQ
	}
	aeP = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[3]))))
	aeQ = int32(*(*uint8)(unsafe.Add(a, uint32(EZ)+uint32(_consts[3]))))
	if aeP != aeQ {
		goto cB
	}
tR:
	E0 = 1
	o8 = o8 + E0
	o9 = o9 + E0
	goto tP
tH:
	if EH != d0 {
		goto aR
	}
	hg = 0
tS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[7]))))
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(hg+x))))
	if o5 == EL {
		goto tT
	}
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(o5)+uint32(_consts[3]))))
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(EL)+uint32(_consts[3]))))
	if aeJ != aeK {
		goto aR
	}
tU:
	hg = hg + 1
	goto tS
tG:
	if o4 != 0 {
		goto tI
	}
	goto aQ
tT:
	if o5 != 0 {
		goto tU
	}
	goto aQ
tJ:
	o7 = 0
	goto tL
tM:
	aeL = *(*int32)(unsafe.Add(a, uint32(hf)+24))
	aeM = base.I32_rem_u_s(o7, aeL)
	ES = ER + aeM<<3
	ET = ES
	EU = ES + 4
	goto tN
aS:
	E2 = *(*int32)(unsafe.Add(a, uint32(pb)+8))
	if E2 != 0 {
		pc = E2
		goto dK
	}
	goto aR
tV:
	pb = EV
	goto aS
cB:
	E1 = EY - 1
	if E1 != 0 {
		EX = hh
		EY = E1
		goto tO
	}
	goto tV
tQ:
	if pa != 0 {
		goto tR
	}
	pb = hh
	goto aS
ts:
	E9 = -32768
	goto tu
tv:
	Fa = 6
	goto tw
tx:
	Fb = 52
	goto ty
tA:
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeX)+4))
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0+pi*12)))
	Fd = ae1
	goto tB
tC:
	ae3 = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae3+d1))))
	ae5 = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5+ph)))
	ae7 = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+50)))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = base.B2i32(uint32(d1) < uint32(ae7))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ae6
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ae4
	m.StepsLeft = b - 1
	Fn12978(m, g, 4, 8825127, d+112)
	a = m.M
	b = m.StepsLeft
	ae8 = m.ExcPending
	if ae8 != 0 {
		goto a
	}
	goto tD
dF:
	Fh = *(*int32)(unsafe.Add(a, uint32(pj)+4))
	afg = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(Fh)+4)) = afg
	pk = 1
	bA = *(*int32)(unsafe.Add(a, uint32(Fh)))
	Fi = 0
	agg = int64(*(*uint8)(unsafe.Add(a, uint32(hj+4))))
	agh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	hk = base.I32_wrap_i64(agg | agh&56)
	hl = hk & 7
	if hl == pk {
		goto tW
	}
	pm = 0
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+12)))
	if afh != 0 {
		pn = pm
		po = pm
		pp = pk
		pq = Fi
		pr = pm
		goto cC
	}
	if hk&8 != 0 {
		goto tX
	}
	hm = 2
tY:
	if hk&16 != 0 {
		goto tZ
	}
	Fj = hm << 2
t0:
	afi = base.B2i32(2 < uint32(hl))
	if 2 < uint32(hl) {
		goto t1
	}
	Fk = 0
t2:
	pn = hm
	po = Fj | Fk
	pp = 0
	pq = afi
	pr = base.B2i32(hl == 4)
cC:
	*(*uint8)(unsafe.Add(a, uint32(bA)+11)) = uint8(po)
	*(*uint8)(unsafe.Add(a, uint32(bA)+10)) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint32(bA)+9)) = uint8(pr)
	*(*uint8)(unsafe.Add(a, uint32(bA)+8)) = uint8(pq)
	*(*uint8)(unsafe.Add(a, uint32(bA)+7)) = uint8(pp)
	afj = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+21)))
	afk = base.B2i32(hk&32 == 0) | afj&254
	*(*uint8)(unsafe.Add(a, uint32(bA)+21)) = uint8(afk)
	goto dG
tW:
	pl = 0
	pn = pl
	po = pl
	pp = pk
	pq = Fi
	pr = pl
	goto cC
tX:
	hm = 3
	goto tY
tZ:
	Fj = 12
	goto t0
t1:
	Fk = hm
	goto t2
aY:
	afq = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if afq == 0 {
		Fn = r
		Fo = o
		Fp = s
		ps = p
		goto aX
	}
	m.StepsLeft = b - 1
	Fn12231(m, o, p)
	a = m.M
	b = m.StepsLeft
	afr = m.ExcPending
	if afr != 0 {
		goto a
	}
	bB = r
	G = o
	F = s
	goto W
dj:
	afn = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(p))) = afn
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = p
	bB = r
	G = o
	F = s
	goto W
dh:
	aft = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	afu = m.T0[aft].(func(*base.Module, int32) int32)(m, ps)
	a = m.M
	b = m.StepsLeft
	afv = m.ExcPending
	if afv != 0 {
		goto a
	}
	afw = 57636660
	afx = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = afx - afu
	afy = 57636696
	afz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = afz - 1
	goto di
aV:
	afJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if afJ != 0 {
		goto t3
	}
t4:
	afR = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[afR].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	afS = m.ExcPending
	if afS != 0 {
		goto a
	}
	H = bB
	goto d
aW:
	afH = *(*int32)(unsafe.Add(a, uint32(G)+536))
	if afH == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12231(m, G, F)
	a = m.M
	b = m.StepsLeft
	afI = m.ExcPending
	if afI != 0 {
		goto a
	}
	H = bB
	goto d
dg:
	afE = *(*int32)(unsafe.Add(a, uint32(G)+352))
	*(*int32)(unsafe.Add(a, uint32(F))) = afE
	*(*int32)(unsafe.Add(a, uint32(G)+352)) = F
	H = bB
	goto d
t3:
	afK = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	afL = m.T0[afK].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	afM = m.ExcPending
	if afM != 0 {
		goto a
	}
	afN = 57636660
	afO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = afO - afL
	afP = 57636696
	afQ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = afQ - 1
	goto t4
}
func Fn16558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jk, q, aS, c, cU, h, cV, cW, cX, jl, jm, f, d, r, v, aT int32
	var w, D, jn, e, aU, E, cY, aV, cZ, c0, c1, aW, aX, c2, c3, c4 int32
	var c5, aY, aZ, c6, c7, F, c8, G, c9, da, db, dc, dd, de, df, dg int32
	var a0, a1, x, dh, H, I, J, di, dj, dk, jo, a2, dl, a3, dm, jp int32
	var a4, dn, a5, a6, do, dp, dq, dr, ds, dt, du, dv, dw, jq, a7, dx int32
	var dy, dz, g, k, dA, dB, dC, K, a8, dD, dE, L, a9, ba, jr, dF int32
	var dG, dH, dI, dJ, dK, bb, dL, bc, dM, dN, l, i, s, n, N, y int32
	var dO, dP, bd, be, dQ, dR, dS, dT, bf, bg, dU, dV, O, dW, P, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, bh, bi, d5, d6, d7, Q, R, S, d8 int32
	var d9, ea, js, bj, eb, bk, ec, jt, bl, ed, bm, bn, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, ju, bo, en, eo, t, T, z, ep, eq, bp, bq int32
	var er, es, et, eu, br, bs, ev, ew, U, ex, V, ey, ez, eA, eB, eC int32
	var eD, eE, eF, bt, bu, eG, W, X, Y, eH, eI, eJ, jv, bv, eK, bw int32
	var eL, jw, bx, eM, by, bz, eN, eO, eP, eQ, eR, eS, eT, eU, eV, jx int32
	var bA, eW, eX, j, eY, Z, aa, ab, eZ, e0, e1, jy, bB, e2, bC, e3 int32
	var jz, bD, e4, bE, bF, e5, e6, e7, e8, e9, fa, fb, fc, fd, jA, bG int32
	var fe, ff, fg, bH, fh, bI, fi, fj, fk, fl, fm, ac, ad, ae, fn, bJ int32
	var fo, fp, fq, bK, fr, fs, ft, fu, fv, bL, fw, fx, fy, fz, fA, fB int32
	var fC, fD, jB, jC, fE, af, ag, ah, fF, bM, fG, fH, fI, bN, fJ, fK int32
	var fL, fM, fN, bO, fO, fP, fQ, fR, fS, fT, fU, fV, jD, jE, A, fW int32
	var ai, aj, ak, fX, fY, fZ, jF, bP, f0, bQ, f1, jG, bR, f2, bS, bT int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, jH, bU, gc, gd, ge, gf, bV int32
	var bW, bX, jI, gg, gh, gi, gj, al, bY, gk, gl, am, bZ, gm, jJ, gn int32
	var gp, an, gq, gr, gs, gt, gu, ao, ap, aq, gv, b0, gw, gx, gy, b1 int32
	var gz, gA, gB, gC, gD, b2, gE, gF, gG, gH, gI, gJ, gK, gL, jK, jL int32
	var gM, gN, ar, as, at, gO, b3, gP, gQ, gR, b4, gS, gT, gU, gV, b5 int32
	var b6, gW, gX, gY, gZ, g0, g1, g2, b7, g3, g4, g5, g6, g7, g8, b8 int32
	var b9, ca, g9, ha, hb, hc, au, cb, hd, o, cc, av, he, hf, aw, ax int32
	var ay, hg, hh, hi, jM, cd, hj, ce, hk, jN, cf, hl, cg, ch, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, jO, ci, hv, hw, hx, hy, cj, ck, cl int32
	var jP, hz, hA, hB, hC, p, hD, cm, hE, hF, hG, cn, co, jQ, hH, hI int32
	var cp, hJ, cq, cr, hK, az, aA, aB, jR, hL, jS, hM, jT, jU, hN, cs int32
	var jV, hO, jW, aC, hP, aD, aE, aF, hQ, hR, hS, jX, ct, hT, cu, hU int32
	var jY, cv, hV, cw, cx, hW, hX, hY, hZ, h0, h1, h2, h3, h4, jZ, cy int32
	var h5, h6, h7, h8, h9, j0, cz, j1, j2, j3, j4, j5, u, j6, B, ia int32
	var j7, aG, ib, aH, aI, aJ, ic, id, ie, j8, cA, ig, cB, ih, j9, cC int32
	var ii, cD, cE, ij, ik, il, im, in, io, ip, iq, ir, ka, cF, is, it int32
	var iu, cG, aK, cH, iv, iw, ix, iy, iz, iA, iB, aL, iC, iD, cI, cJ int32
	var iE, iF, iG, iH, iI, iJ, iK, cK, aM, cL, iL, iM, iN, iO, iP, iQ int32
	var iR, aN, iS, iT, cM, cN, iU, iV, iW, iX, iY, iZ, C, kb, kc, aO int32
	var i0, aP, aQ, aR, i1, i2, i3, kd, cO, i4, cP, i5, ke, cQ, i6, cR int32
	var cS, i7, i8, i9, ja, jb, jc, jd, je, jf, kf, cT, jg, jh, ji, kg int32
	var jj, kh int32
	_, _ = j1, j3
	jk = m.G0
	q = jk - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	aS = 1
	if l2 < l4<<(uint(aS)%32) {
		goto p
	}
	c = (l2 + 3) >> 2
q:
	cU = c * 3
	h = l2 - cU
	cV = c * 24
	cW = cV + 20
	if uint32(cW) <= 32512 {
		goto r
	}
	m.StepsLeft = b - 1
	jl = Fn16532(m, q+12, cW)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	f = jl
s:
	d = l4 - c
	r = 1
	v = c + r
	aT = 2
	w = v << (uint(aT) % 32)
	D = f + w
	m.StepsLeft = b - 1
	jn = Fn16557(m, f, D, l1, c, h, l0)
	a = m.M
	b = m.StepsLeft
	e = w + D
	aU = l1 + cU<<(uint(aT)%32)
	E = 31
	cY = h << (uint(aT) % 32)
	aV = e + cY
	cZ = aU + cY
	c0 = cZ - 4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aW = c1 << (uint(r) % 32)
	aX = h - r
	if aX == 0 {
		a0 = aW
		a1 = aV
		goto h
	}
	if aX&1 != 0 {
		goto t
	}
	c5 = c0
	aY = aW
	aZ = aV
	c6 = aX
u:
	if h == 2 {
		a0 = aY
		a1 = aZ
		goto h
	}
	c7 = 8
	F = c5 - c7
	c8 = aY
	G = aZ - c7
	c9 = c6
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 4
	db = *(*int32)(unsafe.Add(a, uint32(F+da)))
	*(*int32)(unsafe.Add(a, uint32(G+da))) = c8 | int32(uint32(db)>>(uint(E)%32))
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = db<<(uint(r)%32) | int32(uint32(dc)>>(uint(E)%32))
	dd = 8
	de = G - dd
	df = dc << (uint(r) % 32)
	dg = c9 - 2
	if dg != 0 {
		F = F - dd
		c8 = df
		G = de
		c9 = dg
		goto v
	}
	a0 = df
	a1 = de + 8
h:
	*(*int32)(unsafe.Add(a, uint32(a1-4))) = a0
	x = l1 + c<<3
	dh = 0
	if h != 1 {
		goto w
	}
	ds = e
	dt = x
	du = e
	dv = dh
x:
	dw = *(*int32)(unsafe.Add(a, uint32(du)))
	jq = *(*int32)(unsafe.Add(a, uint32(dt)))
	a7 = dw + jq
	dx = a7 + dv
	*(*int32)(unsafe.Add(a, uint32(ds))) = dx
	dy = base.B2i32(uint32(a7) < uint32(dw)) | base.B2i32(uint32(dx) < uint32(a7))
y:
	dz = int32(uint32(c1)>>(uint(E)%32)) + dy
	g = e + w
	k = c << 2
	if c == h {
		l = dz
		goto b
	}
	dA = h << 2
	dB = *(*int32)(unsafe.Add(a, uint32(dA+x)))
	dC = dB + dz
	*(*int32)(unsafe.Add(a, uint32(e+dA))) = dC
	K = c - h
	if uint32(dC) < uint32(dB) {
		goto z
	}
	bc = 0
	if base.B2i32(e == x)|base.B2i32(K < 2) != 0 {
		l = bc
		goto b
	}
	dM = (k + (l2 ^ -1)) << 2
	if dM == 0 {
		l = bc
		goto b
	}
	dN = l2<<2 - k
	base.MemoryCopy(m, dN+f+12, l1+dN+4, dM)
	l = bc
b:
	i = g + w
	s = 1
	n = jn & s
	N = 31
	y = e + c<<2
	dO = y - 4
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bd = dP << (uint(s) % 32)
	be = c - s
	if be == 0 {
		bh = bd
		bi = y
		goto i
	}
	if be&1 != 0 {
		goto A
	}
	dT = dO
	bf = bd
	bg = y
	dU = be
B:
	if c == 2 {
		bh = bf
		bi = bg
		goto i
	}
	dV = 8
	O = dT - dV
	dW = bf
	P = bg - dV
	dX = dU
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 4
	dZ = *(*int32)(unsafe.Add(a, uint32(O+dY)))
	*(*int32)(unsafe.Add(a, uint32(P+dY))) = dW | int32(uint32(dZ)>>(uint(N)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ<<(uint(s)%32) | int32(uint32(d0)>>(uint(N)%32))
	d1 = 8
	d2 = P - d1
	d3 = d0 << (uint(s) % 32)
	d4 = dX - 2
	if d4 != 0 {
		O = O - d1
		dW = d3
		P = d2
		dX = d4
		goto C
	}
	bh = d3
	bi = d2 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(bi-4))) = bh
	d5 = 1
	d6 = l1 + k
	d7 = 0
	if c != d5 {
		goto D
	}
	ei = e
	ej = d6
	ek = e
	el = d7
E:
	em = *(*int32)(unsafe.Add(a, uint32(ek)))
	ju = *(*int32)(unsafe.Add(a, uint32(ej)))
	bo = em + ju
	en = bo + el
	*(*int32)(unsafe.Add(a, uint32(ei))) = en
	eo = base.B2i32(uint32(bo) < uint32(em)) | base.B2i32(uint32(en) < uint32(bo))
F:
	t = 1
	T = 31
	z = e + c<<2
	ep = z - 4
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bp = eq << (uint(t) % 32)
	bq = c - t
	if bq == 0 {
		bt = bp
		bu = z
		goto j
	}
	if bq&1 != 0 {
		goto G
	}
	eu = ep
	br = bp
	bs = z
	ev = bq
H:
	if c == 2 {
		bt = br
		bu = bs
		goto j
	}
	ew = 8
	U = eu - ew
	ex = br
	V = bs - ew
	ey = ev
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 4
	eA = *(*int32)(unsafe.Add(a, uint32(U+ez)))
	*(*int32)(unsafe.Add(a, uint32(V+ez))) = ex | int32(uint32(eA)>>(uint(T)%32))
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eA<<(uint(t)%32) | int32(uint32(eB)>>(uint(T)%32))
	eC = 8
	eD = V - eC
	eE = eB << (uint(t) % 32)
	eF = ey - 2
	if eF != 0 {
		U = U - eC
		ex = eE
		V = eD
		ey = eF
		goto I
	}
	bt = eE
	bu = eD + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bu-4))) = bt
	eG = 0
	if c != 1 {
		goto J
	}
	eR = e
	eS = l1
	eT = e
	eU = eG
K:
	eV = *(*int32)(unsafe.Add(a, uint32(eT)))
	jx = *(*int32)(unsafe.Add(a, uint32(eS)))
	bA = eV + jx
	eW = bA + eU
	*(*int32)(unsafe.Add(a, uint32(eR))) = eW
	eX = base.B2i32(uint32(bA) < uint32(eV)) | base.B2i32(uint32(eW) < uint32(bA))
L:
	*(*int32)(unsafe.Add(a, uint32(e+k))) = (int32(uint32(dP)>>(uint(N)%32))+l<<(uint(d5)%32)+eo)<<(uint(t)%32) + int32(uint32(eq)>>(uint(T)%32)) + eX
	j = l3 + k
	if c == d {
		goto M
	}
	A = 0
	if d == A {
		al = A
		goto k
	}
	fW = 0
	if d != 1 {
		goto N
	}
	f7 = g
	f8 = l3
	f9 = j
	ga = fW
O:
	gb = *(*int32)(unsafe.Add(a, uint32(f9)))
	jH = *(*int32)(unsafe.Add(a, uint32(f8)))
	bU = gb + jH
	gc = bU + ga
	*(*int32)(unsafe.Add(a, uint32(f7))) = gc
	gd = base.B2i32(uint32(bU) < uint32(gb)) | base.B2i32(uint32(gc) < uint32(bU))
P:
	if gd == 0 {
		al = d
		goto k
	}
	ge = l4 << 2
	if c < d {
		goto Q
	}
	gf = c
R:
	bV = d
	bW = l3 + (ge - k)
	bX = ge + c<<3 + f + 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == gf {
		goto T
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bW)))
	gg = 1
	gh = jI + gg
	*(*int32)(unsafe.Add(a, uint32(bX))) = gh
	gi = 4
	gj = bV + gg
	if gh == 0 {
		bV = gj
		bW = bW + gi
		bX = bX + gi
		goto S
	}
	al = gj
k:
	if base.B2i32(l3 == g)|base.B2i32(c <= al) != 0 {
		am = A
		goto d
	}
	bY = al << 2
	gk = k - bY
	if gk == 0 {
		am = A
		goto d
	}
	gl = 12
	base.MemoryCopy(m, f+c*gl+bY+gl, l3+bY, gk)
	am = A
d:
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = am
	bZ = j - 4
	gm = l4 - c<<1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if jJ != 0 {
		goto e
	}
	gn = gm + 1
	if gn != 0 {
		bZ = bZ - 4
		gm = gn
		goto U
	}
	gp = 2
	an = l4<<(uint(gp)%32) + l3 - 4
	gq = l4 - c + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = gq - 1
	if gr <= 0 {
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, uint32(an)))
	gt = *(*int32)(unsafe.Add(a, uint32(an+(0-c<<(uint(gp)%32)))))
	if gs == gt {
		an = an - 4
		gq = gr
		goto V
	}
	if uint32(gs) < uint32(gt) {
		goto e
	}
	gu = 0
	if d != 1 {
		goto W
	}
	gI = i
	gJ = j
	gK = l3
	gL = gu
X:
	jK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = jK - jL - gL
Y:
	gM = c<<3 - l4<<2
	if gM != 0 {
		goto Z
	}
aa:
	o = n ^ 1
c:
	cc = k + i
	av = l3 + c<<2
	he = 0
	if d == he {
		p = he
		goto l
	}
	hf = 0
	if d != 1 {
		goto ab
	}
	hq = cc
	hr = g
	hs = av
	ht = hf
ac:
	hu = *(*int32)(unsafe.Add(a, uint32(hs)))
	jO = *(*int32)(unsafe.Add(a, uint32(hr)))
	ci = hu + jO
	hv = ci + ht
	*(*int32)(unsafe.Add(a, uint32(hq))) = hv
	hw = base.B2i32(uint32(ci) < uint32(hu)) | base.B2i32(uint32(hv) < uint32(ci))
ad:
	if hw == 0 {
		p = d
		goto l
	}
	hx = l4 << 2
	if v < d {
		goto ae
	}
	hy = v
af:
	cj = hx + c<<4 + f + 16
	ck = d
	cl = c<<3 + hx + f + 12
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hy == ck {
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cl)))
	hz = 1
	hA = jP + hz
	*(*int32)(unsafe.Add(a, uint32(cj))) = hA
	hB = 4
	hC = ck + hz
	if hA == 0 {
		cj = cj + hB
		ck = hC
		cl = cl + hB
		goto ag
	}
	p = hC
l:
	if base.B2i32(w == 0-k)|base.B2i32(c < p) != 0 {
		goto f
	}
	hD = c - p
	cm = (hD + 1) & 3
	if cm != 0 {
		goto ah
	}
	cp = p
ai:
	if uint32(hD) < 3 {
		goto f
	}
	hJ = cp << 2
	cq = f + c*20
	cr = f + c*12
	hK = c - cp + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = cq + hJ
	aA = 16
	aB = cr + hJ
	jR = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	*(*int32)(unsafe.Add(a, uint32(az+aA))) = jR
	hL = 20
	jS = *(*int32)(unsafe.Add(a, uint32(aB+aA)))
	*(*int32)(unsafe.Add(a, uint32(az+hL))) = jS
	hM = 24
	jT = *(*int32)(unsafe.Add(a, uint32(aB+hL)))
	*(*int32)(unsafe.Add(a, uint32(az+hM))) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(aB+hM)))
	*(*int32)(unsafe.Add(a, uint32(az+28))) = jU
	hN = hK - 4
	if hN != 0 {
		cq = cq + aA
		cr = cr + aA
		hK = hN
		goto aj
	}
f:
	cs = c << 1
	m.StepsLeft = b - 1
	Fn16569(m, l5, D, i, c)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	hO = c << 2
	jW = *(*int32)(unsafe.Add(a, uint32(D+hO)))
	if jW != 0 {
		goto ak
	}
	h7 = 0
al:
	h8 = l5 + cs<<2
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7
	h9 = h8 + 4
	m.StepsLeft = b - 1
	Fn16569(m, h9, e, cc, v)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	cz = l0 + c<<4
	if d < h {
		goto am
	}
	m.StepsLeft = b - 1
	j3 = Fn16566(m, cz, av, d, aU, h)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
an:
	j5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	u = l0 + cs<<2
	m.StepsLeft = b - 1
	Fn16569(m, u, f, g, c)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	B = c << 2
	ia = f + B
	j7 = *(*int32)(unsafe.Add(a, uint32(ia)))
	switch j7 - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		C = 0
	}
g:
	kb = *(*int32)(unsafe.Add(a, uint32(B+g)))
	if kb != 0 {
		goto ar
	}
	ji = C
as:
	*(*int32)(unsafe.Add(a, uint32(u+cs<<2))) = ji
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, c)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16540(m, l0, h9, l5, c, d+h, o, j5)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if jj != 0 {
		goto at
	}
m:
	m.G0 = q + 16
	m.StepsLeft = b
	return
p:
	c = (l4 + aS) >> (uint(aS) % 32)
	goto q
r:
	cX = q - (cV+35)&-16
	m.G0 = cX
	f = cX
	goto s
a:
	m.StepsLeft = b
	return
t:
	c2 = aV - 4
	c3 = cZ - 8
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW | int32(uint32(c4)>>(uint(E)%32))
	c5 = c3
	aY = c4 << (uint(r) % 32)
	aZ = c2
	c6 = h - 2
	goto u
w:
	H = e
	I = x
	J = e
	di = h & -2
	dj = dh
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = dk + jo
	dl = dj + a2
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	a3 = 4
	dm = *(*int32)(unsafe.Add(a, uint32(J+a3)))
	jp = *(*int32)(unsafe.Add(a, uint32(I+a3)))
	a4 = dm + jp
	dn = a4 + (base.B2i32(uint32(a2) < uint32(dk)) | base.B2i32(uint32(dl) < uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(H+a3))) = dn
	a5 = base.B2i32(uint32(a4) < uint32(dm)) | base.B2i32(uint32(dn) < uint32(a4))
	a6 = 8
	do = H + a6
	dp = J + a6
	dq = I + a6
	dr = di - 2
	if dr != 0 {
		H = do
		I = dq
		J = dp
		di = dr
		dj = a5
		goto au
	}
	if h&1 == 0 {
		dy = a5
		goto y
	}
	ds = do
	dt = dq
	du = dp
	dv = a5
	goto x
z:
	a8 = 1
	if K <= a8 {
		goto av
	}
	dD = K
aw:
	dE = l2<<2 - k
	L = 0
	a9 = l1 + dE + 4
	ba = dE + f + 12
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == dD-1 {
		l = a8
		goto b
	}
	jr = *(*int32)(unsafe.Add(a, uint32(a9)))
	dF = 1
	dG = jr + dF
	*(*int32)(unsafe.Add(a, uint32(ba))) = dG
	dH = 4
	dI = ba + dH
	dJ = a9 + dH
	dK = L + dF
	if dG == 0 {
		L = dK
		a9 = dJ
		ba = dI
		goto ax
	}
	bb = 0
	if base.B2i32(e == x)|base.B2i32(K <= L+2) != 0 {
		l = bb
		goto b
	}
	dL = (l2 ^ -1 + k - dK) << 2
	if dL == 0 {
		l = bb
		goto b
	}
	base.MemoryCopy(m, dI, dJ, dL)
	l = bb
	goto b
av:
	dD = a8
	goto aw
A:
	dQ = y - 4
	dR = y - 8
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd | int32(uint32(dS)>>(uint(N)%32))
	dT = dR
	bf = dS << (uint(s) % 32)
	bg = dQ
	dU = c - 2
	goto B
D:
	Q = e
	R = d6
	S = e
	d8 = c & -2
	d9 = d7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	js = *(*int32)(unsafe.Add(a, uint32(R)))
	bj = ea + js
	eb = d9 + bj
	*(*int32)(unsafe.Add(a, uint32(Q))) = eb
	bk = 4
	ec = *(*int32)(unsafe.Add(a, uint32(S+bk)))
	jt = *(*int32)(unsafe.Add(a, uint32(R+bk)))
	bl = ec + jt
	ed = bl + (base.B2i32(uint32(bj) < uint32(ea)) | base.B2i32(uint32(eb) < uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(Q+bk))) = ed
	bm = base.B2i32(uint32(bl) < uint32(ec)) | base.B2i32(uint32(ed) < uint32(bl))
	bn = 8
	ee = Q + bn
	ef = S + bn
	eg = R + bn
	eh = d8 - 2
	if eh != 0 {
		Q = ee
		R = eg
		S = ef
		d8 = eh
		d9 = bm
		goto ay
	}
	if c&1 == 0 {
		eo = bm
		goto F
	}
	ei = ee
	ej = eg
	ek = ef
	el = bm
	goto E
G:
	er = z - 4
	es = z - 8
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bp | int32(uint32(et)>>(uint(T)%32))
	eu = es
	br = et << (uint(t) % 32)
	bs = er
	ev = c - 2
	goto H
J:
	W = e
	X = l1
	Y = e
	eH = c & -2
	eI = eG
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	jv = *(*int32)(unsafe.Add(a, uint32(X)))
	bv = eJ + jv
	eK = eI + bv
	*(*int32)(unsafe.Add(a, uint32(W))) = eK
	bw = 4
	eL = *(*int32)(unsafe.Add(a, uint32(Y+bw)))
	jw = *(*int32)(unsafe.Add(a, uint32(X+bw)))
	bx = eL + jw
	eM = bx + (base.B2i32(uint32(bv) < uint32(eJ)) | base.B2i32(uint32(eK) < uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(W+bw))) = eM
	by = base.B2i32(uint32(bx) < uint32(eL)) | base.B2i32(uint32(eM) < uint32(bx))
	bz = 8
	eN = W + bz
	eO = Y + bz
	eP = X + bz
	eQ = eH - 2
	if eQ != 0 {
		W = eN
		X = eP
		Y = eO
		eH = eQ
		eI = by
		goto az
	}
	if c&1 == 0 {
		eX = by
		goto L
	}
	eR = eN
	eS = eP
	eT = eO
	eU = by
	goto K
M:
	eY = 0
	if c != 1 {
		goto aA
	}
	e9 = g
	fa = l3
	fb = j
	fc = eY
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(fb)))
	jA = *(*int32)(unsafe.Add(a, uint32(fa)))
	bG = fd + jA
	fe = bG + fc
	*(*int32)(unsafe.Add(a, uint32(e9))) = fe
	ff = base.B2i32(uint32(bG) < uint32(fd)) | base.B2i32(uint32(fe) < uint32(bG))
aC:
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = ff
	fg = 4
	bH = j - fg
	fh = v
	bI = c<<3 + l3 - fg
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = fh - 1
	if fi <= 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bI)))
	fk = *(*int32)(unsafe.Add(a, uint32(bH)))
	fl = 4
	if fj == fk {
		bH = bH - fl
		fh = fi
		bI = bI - fl
		goto aD
	}
	if uint32(fj) < uint32(fk) {
		goto n
	}
	fm = 0
	if c != 1 {
		goto aE
	}
	fA = i
	fB = j
	fC = l3
	fD = fm
aF:
	jB = *(*int32)(unsafe.Add(a, uint32(fB)))
	jC = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = jB - jC - fD
aG:
	o = n ^ 1
	goto c
aA:
	Z = g
	aa = l3
	ab = j
	eZ = c & -2
	e0 = eY
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	jy = *(*int32)(unsafe.Add(a, uint32(aa)))
	bB = e1 + jy
	e2 = e0 + bB
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	bC = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(ab+bC)))
	jz = *(*int32)(unsafe.Add(a, uint32(aa+bC)))
	bD = e3 + jz
	e4 = bD + (base.B2i32(uint32(bB) < uint32(e1)) | base.B2i32(uint32(e2) < uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Z+bC))) = e4
	bE = base.B2i32(uint32(bD) < uint32(e3)) | base.B2i32(uint32(e4) < uint32(bD))
	bF = 8
	e5 = Z + bF
	e6 = ab + bF
	e7 = aa + bF
	e8 = eZ - 2
	if e8 != 0 {
		Z = e5
		aa = e7
		ab = e6
		eZ = e8
		e0 = bE
		goto aH
	}
	if c&1 == 0 {
		ff = bE
		goto aC
	}
	e9 = e5
	fa = e7
	fb = e6
	fc = bE
	goto aB
n:
	fE = 0
	if c != 1 {
		goto aI
	}
	fS = i
	fT = l3
	fU = j
	fV = fE
aJ:
	jD = *(*int32)(unsafe.Add(a, uint32(fT)))
	jE = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = jD - jE - fV
aK:
	o = n
	goto c
aE:
	ac = i
	ad = j
	ae = l3
	fn = c & -2
	bJ = fm
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ad)))
	fp = *(*int32)(unsafe.Add(a, uint32(ae)))
	fq = fo - fp
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq - bJ
	bK = 4
	fr = *(*int32)(unsafe.Add(a, uint32(ad+bK)))
	fs = *(*int32)(unsafe.Add(a, uint32(ae+bK)))
	ft = fr - fs
	fu = base.B2i32(uint32(fo) < uint32(fp)) | base.B2i32(uint32(fq) < uint32(bJ))
	*(*int32)(unsafe.Add(a, uint32(ac+bK))) = ft - fu
	fv = base.B2i32(uint32(fr) < uint32(fs)) | base.B2i32(uint32(ft) < uint32(fu))
	bL = 8
	fw = ac + bL
	fx = ae + bL
	fy = ad + bL
	fz = fn - 2
	if fz != 0 {
		ac = fw
		ad = fy
		ae = fx
		fn = fz
		bJ = fv
		goto aL
	}
	if c&1 == 0 {
		goto aG
	}
	fA = fw
	fB = fy
	fC = fx
	fD = fv
	goto aF
aI:
	af = i
	ag = l3
	ah = j
	fF = c & -2
	bM = fE
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	fI = fG - fH
	*(*int32)(unsafe.Add(a, uint32(af))) = fI - bM
	bN = 4
	fJ = *(*int32)(unsafe.Add(a, uint32(ag+bN)))
	fK = *(*int32)(unsafe.Add(a, uint32(ah+bN)))
	fL = fJ - fK
	fM = base.B2i32(uint32(fG) < uint32(fH)) | base.B2i32(uint32(fI) < uint32(bM))
	*(*int32)(unsafe.Add(a, uint32(af+bN))) = fL - fM
	fN = base.B2i32(uint32(fJ) < uint32(fK)) | base.B2i32(uint32(fL) < uint32(fM))
	bO = 8
	fO = af + bO
	fP = ah + bO
	fQ = ag + bO
	fR = fF - 2
	if fR != 0 {
		af = fO
		ag = fQ
		ah = fP
		fF = fR
		bM = fN
		goto aM
	}
	if c&1 == 0 {
		goto aK
	}
	fS = fO
	fT = fQ
	fU = fP
	fV = fN
	goto aJ
N:
	ai = g
	aj = l3
	ak = j
	fX = d & -2
	fY = fW
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	jF = *(*int32)(unsafe.Add(a, uint32(aj)))
	bP = fZ + jF
	f0 = fY + bP
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	bQ = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(ak+bQ)))
	jG = *(*int32)(unsafe.Add(a, uint32(aj+bQ)))
	bR = f1 + jG
	f2 = bR + (base.B2i32(uint32(bP) < uint32(fZ)) | base.B2i32(uint32(f0) < uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(ai+bQ))) = f2
	bS = base.B2i32(uint32(bR) < uint32(f1)) | base.B2i32(uint32(f2) < uint32(bR))
	bT = 8
	f3 = ai + bT
	f4 = ak + bT
	f5 = aj + bT
	f6 = fX - 2
	if f6 != 0 {
		ai = f3
		aj = f5
		ak = f4
		fX = f6
		fY = bS
		goto aN
	}
	if d&1 == 0 {
		gd = bS
		goto P
	}
	f7 = f3
	f8 = f5
	f9 = f4
	ga = bS
	goto O
Q:
	gf = d
	goto R
T:
	am = 1
	goto d
e:
	if d == 0 {
		goto aO
	}
	gN = 0
	if d != 1 {
		goto aP
	}
	g0 = i
	g1 = l3
	g2 = j
	b7 = gN
aQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g5 = g3 - g4
	*(*int32)(unsafe.Add(a, uint32(g0))) = g5 - b7
	g6 = base.B2i32(uint32(g3) < uint32(g4)) | base.B2i32(uint32(g5) < uint32(b7))
aR:
	if g6 == 0 {
		au = d
		goto o
	}
	g7 = l4 << 2
	if c < d {
		goto aS
	}
	g8 = c
aT:
	b8 = d
	b9 = l3 + (g7 - k)
	ca = g7 + c*12 + f + 16
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == g8 {
		o = n
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g9 - ha
	hb = 4
	hc = b8 + ha
	if g9 == 0 {
		b8 = hc
		b9 = b9 + hb
		ca = ca + hb
		goto aU
	}
	au = hc
o:
	if base.B2i32(l3 == i)|base.B2i32(c <= au) != 0 {
		o = n
		goto c
	}
	cb = au << 2
	hd = k - cb
	if hd == 0 {
		o = n
		goto c
	}
	base.MemoryCopy(m, f+c<<4+cb+16, cb+l3, hd)
	o = n
	goto c
W:
	ao = i
	ap = j
	aq = l3
	gv = d & -2
	b0 = gu
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ap)))
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	gy = gw - gx
	*(*int32)(unsafe.Add(a, uint32(ao))) = gy - b0
	b1 = 4
	gz = *(*int32)(unsafe.Add(a, uint32(ap+b1)))
	gA = *(*int32)(unsafe.Add(a, uint32(aq+b1)))
	gB = gz - gA
	gC = base.B2i32(uint32(gw) < uint32(gx)) | base.B2i32(uint32(gy) < uint32(b0))
	*(*int32)(unsafe.Add(a, uint32(ao+b1))) = gB - gC
	gD = base.B2i32(uint32(gz) < uint32(gA)) | base.B2i32(uint32(gB) < uint32(gC))
	b2 = 8
	gE = ao + b2
	gF = aq + b2
	gG = ap + b2
	gH = gv - 2
	if gH != 0 {
		ao = gE
		ap = gG
		aq = gF
		gv = gH
		b0 = gD
		goto aV
	}
	if d&1 == 0 {
		goto Y
	}
	gI = gE
	gJ = gG
	gK = gF
	gL = gD
	goto X
Z:
	base.MemoryFill(m, i+d<<2, int32(0), gM)
	goto aa
aO:
	au = 0
	goto o
aP:
	ar = i
	as = l3
	at = j
	gO = d & -2
	b3 = gN
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(as)))
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	gR = gP - gQ
	*(*int32)(unsafe.Add(a, uint32(ar))) = gR - b3
	b4 = 4
	gS = *(*int32)(unsafe.Add(a, uint32(as+b4)))
	gT = *(*int32)(unsafe.Add(a, uint32(at+b4)))
	gU = gS - gT
	gV = base.B2i32(uint32(gP) < uint32(gQ)) | base.B2i32(uint32(gR) < uint32(b3))
	*(*int32)(unsafe.Add(a, uint32(ar+b4))) = gU - gV
	b5 = base.B2i32(uint32(gS) < uint32(gT)) | base.B2i32(uint32(gU) < uint32(gV))
	b6 = 8
	gW = ar + b6
	gX = at + b6
	gY = as + b6
	gZ = gO - 2
	if gZ != 0 {
		ar = gW
		as = gY
		at = gX
		gO = gZ
		b3 = b5
		goto aW
	}
	if d&1 == 0 {
		g6 = b5
		goto aR
	}
	g0 = gW
	g1 = gY
	g2 = gX
	b7 = b5
	goto aQ
aS:
	g8 = d
	goto aT
ab:
	aw = cc
	ax = g
	ay = av
	hg = d & -2
	hh = hf
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ay)))
	jM = *(*int32)(unsafe.Add(a, uint32(ax)))
	cd = hi + jM
	hj = hh + cd
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	ce = 4
	hk = *(*int32)(unsafe.Add(a, uint32(ay+ce)))
	jN = *(*int32)(unsafe.Add(a, uint32(ax+ce)))
	cf = hk + jN
	hl = cf + (base.B2i32(uint32(cd) < uint32(hi)) | base.B2i32(uint32(hj) < uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aw+ce))) = hl
	cg = base.B2i32(uint32(cf) < uint32(hk)) | base.B2i32(uint32(hl) < uint32(cf))
	ch = 8
	hm = aw + ch
	hn = ay + ch
	ho = ax + ch
	hp = hg - 2
	if hp != 0 {
		aw = hm
		ax = ho
		ay = hn
		hg = hp
		hh = cg
		goto aX
	}
	if d&1 == 0 {
		hw = cg
		goto ad
	}
	hq = hm
	hr = ho
	hs = hn
	ht = cg
	goto ac
ae:
	hy = d
	goto af
ah:
	hE = p << 2
	hF = 12
	hG = cm
	cn = hE + c*hF + f + hF
	co = c*20 + hE + f + 16
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = jQ
	hH = 4
	hI = hG - 1
	if hI != 0 {
		hG = hI
		cn = cn + hH
		co = co + hH
		goto aY
	}
	cp = cm + p
	goto ai
ak:
	aC = hO + l5
	hP = 0
	if c != 1 {
		goto aZ
	}
	h0 = aC
	h1 = aC
	h2 = i
	h3 = hP
a0:
	h4 = *(*int32)(unsafe.Add(a, uint32(h2)))
	jZ = *(*int32)(unsafe.Add(a, uint32(h1)))
	cy = h4 + jZ
	h5 = cy + h3
	*(*int32)(unsafe.Add(a, uint32(h0))) = h5
	h6 = base.B2i32(uint32(cy) < uint32(h4)) | base.B2i32(uint32(h5) < uint32(cy))
a1:
	h7 = h6
	goto al
aZ:
	aD = aC
	aE = aC
	aF = i
	hQ = c & -2
	hR = hP
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aF)))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)))
	ct = hS + jX
	hT = hR + ct
	*(*int32)(unsafe.Add(a, uint32(aD))) = hT
	cu = 4
	hU = *(*int32)(unsafe.Add(a, uint32(aF+cu)))
	jY = *(*int32)(unsafe.Add(a, uint32(aE+cu)))
	cv = hU + jY
	hV = cv + (base.B2i32(uint32(ct) < uint32(hS)) | base.B2i32(uint32(hT) < uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aD+cu))) = hV
	cw = base.B2i32(uint32(cv) < uint32(hU)) | base.B2i32(uint32(hV) < uint32(cv))
	cx = 8
	hW = aD + cx
	hX = aF + cx
	hY = aE + cx
	hZ = hQ - 2
	if hZ != 0 {
		aD = hW
		aE = hY
		aF = hX
		hQ = hZ
		hR = cw
		goto a2
	}
	if c&1 == 0 {
		h6 = cw
		goto a1
	}
	h0 = hW
	h1 = hY
	h2 = hX
	h3 = cw
	goto a0
am:
	m.StepsLeft = b - 1
	j1 = Fn16566(m, cz, aU, h, av, d)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto an
aq:
	iK = 3
	cK = 0
	aM = u + B
	cL = g
	iL = c
	iM = cK
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aM)))
	iO = *(*int32)(unsafe.Add(a, uint32(cL)))
	iP = 65535
	iQ = iO & iP
	iR = iQ * iK
	aN = 16
	iS = int32(uint32(iO) >> (uint(aN) % 32))
	iT = iS * iK
	cM = iT + iQ*cK + int32(uint32(iR)>>(uint(aN)%32))
	cN = iN + iR&iP + cM<<(uint(aN)%32)
	iU = iM + cN
	*(*int32)(unsafe.Add(a, uint32(aM))) = iU
	iV = cK * iS
	if uint32(cM) < uint32(iT) {
		goto a4
	}
	iW = iV
a5:
	iX = int32(uint32(cM)>>(uint(aN)%32)) + iW + base.B2i32(uint32(cN) < uint32(iN)) + base.B2i32(uint32(iU) < uint32(cN))
	iY = 4
	iZ = iL - 1
	if iZ != 0 {
		aM = aM + iY
		cL = cL + iY
		iL = iZ
		iM = iX
		goto a3
	}
	C = iX
	goto g
ap:
	iu = 2
	cG = 0
	aK = u + B
	cH = g
	iv = c
	iw = cG
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aK)))
	iy = *(*int32)(unsafe.Add(a, uint32(cH)))
	iz = 65535
	iA = iy & iz
	iB = iA * iu
	aL = 16
	iC = int32(uint32(iy) >> (uint(aL) % 32))
	iD = iC * iu
	cI = iD + iA*cG + int32(uint32(iB)>>(uint(aL)%32))
	cJ = ix + iB&iz + cI<<(uint(aL)%32)
	iE = iw + cJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = iE
	iF = cG * iC
	if uint32(cI) < uint32(iD) {
		goto a7
	}
	iG = iF
a8:
	iH = int32(uint32(cI)>>(uint(aL)%32)) + iG + base.B2i32(uint32(cJ) < uint32(ix)) + base.B2i32(uint32(iE) < uint32(cJ))
	iI = 4
	iJ = iv - 1
	if iJ != 0 {
		aK = aK + iI
		cH = cH + iI
		iv = iJ
		iw = iH
		goto a6
	}
	C = iH
	goto g
ao:
	aG = u + B
	ib = 0
	if c != 1 {
		goto a9
	}
	in = aG
	io = aG
	ip = g
	iq = ib
ba:
	ir = *(*int32)(unsafe.Add(a, uint32(ip)))
	ka = *(*int32)(unsafe.Add(a, uint32(io)))
	cF = ir + ka
	is = cF + iq
	*(*int32)(unsafe.Add(a, uint32(in))) = is
	it = base.B2i32(uint32(cF) < uint32(ir)) | base.B2i32(uint32(is) < uint32(cF))
bb:
	C = it
	goto g
a9:
	aH = aG
	aI = aG
	aJ = g
	ic = c & -2
	id = ib
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	cA = ie + j8
	ig = id + cA
	*(*int32)(unsafe.Add(a, uint32(aH))) = ig
	cB = 4
	ih = *(*int32)(unsafe.Add(a, uint32(aJ+cB)))
	j9 = *(*int32)(unsafe.Add(a, uint32(aI+cB)))
	cC = ih + j9
	ii = cC + (base.B2i32(uint32(cA) < uint32(ie)) | base.B2i32(uint32(ig) < uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aH+cB))) = ii
	cD = base.B2i32(uint32(cC) < uint32(ih)) | base.B2i32(uint32(ii) < uint32(cC))
	cE = 8
	ij = aH + cE
	ik = aJ + cE
	il = aI + cE
	im = ic - 2
	if im != 0 {
		aH = ij
		aI = il
		aJ = ik
		ic = im
		id = cD
		goto bc
	}
	if c&1 == 0 {
		it = cD
		goto bb
	}
	in = ij
	io = il
	ip = ik
	iq = cD
	goto ba
a7:
	iG = iF + 65536
	goto a8
a4:
	iW = iV + 65536
	goto a5
ar:
	kc = *(*int32)(unsafe.Add(a, uint32(ia)))
	aO = u + c<<2
	i0 = 0
	if c != 1 {
		goto bd
	}
	jb = aO
	jc = aO
	jd = f
	je = i0
be:
	jf = *(*int32)(unsafe.Add(a, uint32(jd)))
	kf = *(*int32)(unsafe.Add(a, uint32(jc)))
	cT = jf + kf
	jg = cT + je
	*(*int32)(unsafe.Add(a, uint32(jb))) = jg
	jh = base.B2i32(uint32(cT) < uint32(jf)) | base.B2i32(uint32(jg) < uint32(cT))
bf:
	ji = kc + C + jh
	goto as
bd:
	aP = aO
	aQ = aO
	aR = f
	i1 = c & -2
	i2 = i0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cO = i3 + kd
	i4 = i2 + cO
	*(*int32)(unsafe.Add(a, uint32(aP))) = i4
	cP = 4
	i5 = *(*int32)(unsafe.Add(a, uint32(aR+cP)))
	ke = *(*int32)(unsafe.Add(a, uint32(aQ+cP)))
	cQ = i5 + ke
	i6 = cQ + (base.B2i32(uint32(cO) < uint32(i3)) | base.B2i32(uint32(i4) < uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aP+cP))) = i6
	cR = base.B2i32(uint32(cQ) < uint32(i5)) | base.B2i32(uint32(i6) < uint32(cQ))
	cS = 8
	i7 = aP + cS
	i8 = aR + cS
	i9 = aQ + cS
	ja = i1 - 2
	if ja != 0 {
		aP = i7
		aQ = i9
		aR = i8
		i1 = ja
		i2 = cR
		goto bg
	}
	if c&1 == 0 {
		jh = cR
		goto bf
	}
	jb = i7
	jc = i9
	jd = i8
	je = cR
	goto be
at:
	m.StepsLeft = b - 1
	Fn16533(m, jj)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn16559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cM, xK, xL, e, hE, c, hF, cN, s, H, hG, t, B, cO, af, T int32
	var u, ag, hH, hI, hJ, cP, cQ, hK, hL, hM, hN, cR, cS, hO, hP, ah int32
	var hQ, ai, hR, hS, hT, hU, hV, hW, hX, hY, cT, cU, hZ, h0, d, h1 int32
	var h2, i, h3, U, I, V, aj, h4, h5, h6, cV, cW, h7, h8, h9, ia int32
	var cX, cY, ib, ic, ak, id, al, ie, ig, ih, ii, ij, ik, il, im, cZ int32
	var c0, in, io, ip, am, an, ao, iq, ir, is, xM, c1, it, c2, iu, xN int32
	var c3, iv, c4, c5, iw, ix, iy, iz, iA, iB, iC, iD, iE, xO, c6, iF int32
	var iG, xP, v, iH, ap, aq, ar, iI, iJ, iK, xQ, c7, iL, c8, iM, xR int32
	var c9, iN, da, db, iO, iP, iQ, iR, iS, iT, iU, iV, iW, xS, dc, iX int32
	var iY, iZ, i0, i1, dd, de, df, xT, i2, i3, i4, i5, C, i6, dg, i7 int32
	var dh, di, i8, xU, i9, ja, dj, jb, dk, dl, jc, as, at, xV, jd, xW int32
	var xX, xY, je, jf, jg, jh, dm, l, n, dn, w, do, dp, ji, jj, jk int32
	var au, av, aw, jl, dq, jm, jn, jo, dr, jp, jq, jr, js, jt, ds, ju int32
	var jv, jw, jx, jy, jz, jA, jB, xZ, x0, jC, ax, ay, az, jD, dt, jE int32
	var jF, jG, du, jH, jI, jJ, jK, jL, dv, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, x1, x2, dw, dx, jU, dy, jV, aA, aB, aC, jW, jX, jY, x3, dz int32
	var jZ, dA, j0, x4, dB, j1, j2, dC, j3, j4, j5, j6, j7, j8, j9, ka int32
	var x5, x6, x7, kb, f, x8, kc, dD, kd, h, ke, kf, kg, aD, aE, aF int32
	var kh, ki, kj, x9, dE, kk, dF, kl, ya, dG, km, dH, dI, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, yb, dJ, kw, kx, ky, kz, dK, dL, dM, yc int32
	var kA, kB, kC, kD, D, kE, dN, kF, dO, kG, dP, yd, kH, kI, dQ, kJ int32
	var dR, dS, kK, aG, aH, ye, kL, yf, yg, yh, kM, kN, dT, kO, kP, dU int32
	var kQ, aI, aJ, aK, kR, kS, kT, yi, dV, kU, dW, kV, yj, dX, kW, dY int32
	var dZ, kX, kY, kZ, k0, k1, k2, k3, k4, k5, yk, d0, k6, k7, d1, d2 int32
	var k8, k9, la, lb, lc, ld, aL, aM, aN, le, d3, lf, lg, lh, d4, li int32
	var lj, lk, ll, lm, d5, ln, lo, lp, lq, lr, ls, lt, lu, yl, ym, lv int32
	var aO, aP, aQ, lw, d6, lx, ly, lz, d7, lA, lB, lC, lD, d8, d9, lE int32
	var lF, lG, lH, lI, lJ, lK, ea, lL, lM, lN, lO, lP, yn, yo, aR, eb int32
	var W, aS, lQ, ec, lR, lS, lT, ed, ee, lU, lV, lW, lX, ef, eg, lY int32
	var lZ, aT, l6, aU, l7, l8, l9, ma, mb, mc, md, me, eh, ei, X, aV int32
	var mf, ej, mg, mh, mi, ek, el, mj, mk, ml, mm, em, en, mn, mo, aW int32
	var mp, aX, mq, mr, ms, mt, mu, mv, mw, mx, eo, ep, my, aY, aZ, a0 int32
	var mz, mA, mB, yp, eq, mC, er, mD, yq, es, mE, et, eu, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, yr, ev, mO, mP, ys, x, mQ, a1, a2, a3 int32
	var mR, mS, mT, yt, ew, mU, ex, mV, yu, ey, mW, ez, eA, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, yv, eB, m6, m7, m8, m9, na, eC, eD, eE int32
	var yw, nb, nc, nd, ne, E, eF, nf, eG, ng, eH, eI, nh, yx, ni, nj int32
	var eJ, nk, eK, eL, nl, a4, a5, yy, nm, yz, yA, yB, nn, no, Y, eM int32
	var y, eN, eO, np, nq, nr, a6, a7, a8, ns, eP, nt, nu, nv, eQ, nw int32
	var nx, ny, nz, nA, eR, nB, nC, nD, nE, nF, nG, nH, nI, yC, yD, nJ int32
	var a9, ba, bb, nK, eS, nL, nM, nN, eT, nO, nP, nQ, nR, nS, eU, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, yE, yF, eV, eW, n1, eX, n2, bc, bd int32
	var be, n3, n4, n5, yG, eY, n6, eZ, n7, yH, e0, n8, n9, e1, oa, ob int32
	var oc, od, oe, of, og, oh, yI, yJ, yK, yL, yM, oi, oj, yN, yO, yP int32
	var yQ, o, ok, yR, ol, yS, bf, om, k, Z, on, aa, z, J, oo, e2 int32
	var r, p, op, e3, oq, or, os, e4, e5, ot, ou, ov, ow, e6, e7, ox int32
	var oy, bg, oz, bh, oA, oB, oC, oD, oE, oF, oG, oH, e8, e9, oI, bi int32
	var bj, bk, oJ, fa, oK, oL, oM, fb, oN, oO, oP, oQ, fc, fd, oR, oS int32
	var oT, oU, oV, oW, oX, fe, oY, oZ, o0, o1, o2, o3, o4, o5, bl, o6 int32
	var g, bm, bn, o7, ff, o8, o9, pa, fg, fh, pb, pc, pd, pe, fi, fj int32
	var pf, pg, bo, ph, bp, pi, pj, pk, pl, pm, pn, po, pp, fk, fl, pq int32
	var bq, br, bs, pr, fm, ps, pt, pu, fn, pv, pw, px, py, fo, fp, pz int32
	var pA, pB, pC, pD, pE, pF, fq, pG, pH, pI, pJ, fr, pK, pL, bt, pM int32
	var fs, q, pN, yT, yU, pO, bu, pP, bv, ab, pQ, ft, pR, pS, pT, fu int32
	var fv, pU, pV, pW, pX, fw, fx, pY, pZ, bw, p0, bx, p1, p2, p3, p4 int32
	var p5, p6, p7, p8, fy, fz, p9, by, bz, bA, qa, fA, qb, qc, qd, fB int32
	var qe, qf, qg, qh, fC, fD, qi, qj, qk, ql, qm, qn, qo, fE, qp, qq int32
	var qr, qs, qt, qu, qv, qw, bB, qx, bC, bD, qy, fF, qz, qA, qB, fG int32
	var fH, qC, qD, qE, qF, fI, fJ, qG, qH, bE, qI, bF, qJ, qK, qL, qM int32
	var qN, qO, qP, qQ, fK, fL, qR, bG, bH, bI, qS, fM, qT, qU, qV, fN int32
	var qW, qX, qY, qZ, fO, fP, q0, q1, q2, q3, q4, q5, q6, fQ, q7, q8 int32
	var q9, ra, rb, rc, rd, re, bJ, rf, rg, F, rh, bK, bL, bM, ri, fR int32
	var rj, rk, rl, fS, rm, rn, ro, rp, fT, fU, rq, rr, rs, rt, ru, rv int32
	var rw, fV, rx, ry, rz, rA, rB, yV, rC, bN, bO, bP, rD, fW, rE, rF int32
	var rG, fX, rH, rI, rJ, rK, fY, fZ, rL, rM, rN, rO, rP, rQ, rR, f0 int32
	var rS, rT, rU, f1, f2, rV, bQ, rW, rX, j, rY, bR, bS, bT, rZ, f3 int32
	var r0, r1, r2, f4, r3, r4, r5, r6, r7, f5, r8, r9, sa, sb, sc, sd int32
	var se, sf, yW, yX, K, ac, yY, f6, bU, sg, f7, sh, si, sj, sk, sl int32
	var f8, sm, sn, so, sp, sq, sr, f9, ss, ga, st, L, N, su, sv, sw int32
	var sx, gb, sy, sz, sA, sB, sC, sD, sE, sF, gc, gd, sG, bV, bW, bX int32
	var sH, ge, sI, sJ, sK, gf, sL, sM, sN, sO, sP, gg, sQ, sR, sS, sT int32
	var sU, sV, sW, sX, yZ, y0, sY, bY, bZ, b0, sZ, gh, s0, s1, s2, gi int32
	var s3, s4, s5, s6, s7, gj, s8, s9, ta, tb, tc, td, te, tf, y1, y2 int32
	var tg, th, ti, tj, tk, y3, tl, tm, gk, tn, to, gl, gm, tp, gn, tq int32
	var gp, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, b1, tB, gq, gr, tC int32
	var gs, tD, b2, b3, tE, gt, gu, tF, tG, tH, tI, tJ, ad, gv, tK, gw int32
	var tL, tM, y4, gx, gy, tN, tO, tP, tQ, gz, gA, tR, tS, b4, tT, b5 int32
	var tU, tV, tW, tX, tY, tZ, t0, t1, gB, gC, t2, b6, b7, b8, t3, gD int32
	var t4, t5, t6, gE, t7, t8, t9, ua, ub, gF, uc, ud, ue, uf, ug, uh int32
	var ui, uj, y5, y6, A, uk, b9, ca, cb, ul, um, un, y7, gG, uo, gH int32
	var up, y8, gI, uq, gJ, gK, ur, us, ut, uu, uv, uw, ux, uy, uz, y9 int32
	var gL, uA, uB, uC, cc, cd, ce, uD, gM, uE, uF, uG, gN, uH, uI, uJ int32
	var uK, gO, gP, uL, uM, uN, uO, uP, uQ, uR, gQ, uS, uT, uU, uV, uW int32
	var cf, za, uX, gR, uY, cg, uZ, ch, ci, cj, u0, gS, u1, u2, u3, gT int32
	var u4, u5, u6, u7, gU, gV, u8, u9, va, vb, vc, vd, ve, gW, vf, vg int32
	var vh, vi, vj, vk, vl, ck, vm, vn, vo, gX, cl, vp, vq, cm, vr, O int32
	var vs, cn, co, cp, vt, vu, vv, zb, gY, vw, gZ, vx, zc, g0, vy, g1 int32
	var g2, vz, vA, vB, vC, vD, vE, vF, vG, vH, zd, g3, vI, vJ, vK, vL int32
	var P, vM, cq, cr, cs, vN, vO, vP, ze, g4, vQ, g5, vR, zf, g6, vS int32
	var g7, g8, vT, vU, vV, vW, vX, vY, vZ, v0, v1, zg, g9, v2, v3, zh int32
	var v4, ct, cu, cv, v5, ha, v6, v7, v8, hb, v9, wa, wb, wc, hc, hd int32
	var wd, we, wf, wg, wh, wi, wj, he, wk, wl, wm, wn, wo, wp, cw, wq int32
	var wr, ws, cx, zi, wt, wu, wv, hf, ww, cy, cz, cA, wx, hg, wy, wz int32
	var wA, hh, wB, wC, wD, wE, wF, hi, wG, wH, wI, wJ, wK, wL, wM, wN int32
	var zj, zk, hj, Q, wO, zl, wP, wQ, wR, hk, cB, hl, zm, wS, wT, wU int32
	var wV, wW, ae, cC, wX, wY, wZ, w0, hm, hn, zn, w1, ho, hp, w2, w3 int32
	var R, w4, S, zo, hq, zp, w5, zq, w6, zr, w7, w8, w9, xa, xb, xc int32
	var xd, cD, hr, cE, hs, cF, zs, xe, zt, xf, zu, ht, zv, xg, xh, xi int32
	var xj, xk, hu, hv, zw, xl, xm, G, cG, xn, xo, cH, zx, xp, xq, cI int32
	var cJ, cK, xr, xs, xt, zy, hw, xu, hx, xv, zz, hy, xw, hz, hA, xx int32
	var xy, xz, xA, xB, xC, xD, xE, xF, zA, hB, xG, hC, hD, zB, xH, zC int32
	var xI, zD, cL, zE, xJ int32
	_, _ = yN, yP
	cM = 1
	xK = base.I32_div_u_s(l2-cM, int32(6))
	xL = base.I32_div_u_s(l4-cM, int32(3))
	if l4<<(uint(cM)%32) <= l2 {
		goto y
	}
	e = xL
z:
	hE = 1
	c = e + hE
	hF = 5
	cN = c * hF
	s = 2
	H = l0 + cN<<(uint(s)%32) + 8
	hG = c * 3
	t = l0 + hG<<(uint(s)%32)
	B = l2 - cN
	m.StepsLeft = b - 1
	cO = Fn16545(m, H, t, hF, l1, c, B, s, l0)
	a = m.M
	b = m.StepsLeft
	af = c << (uint(s) % 32)
	T = l0 + af
	u = af + l3
	ag = 30
	hH = u + af
	hI = hH - 4
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	cP = hJ << (uint(s) % 32)
	cQ = c - hE
	if cQ == 0 {
		cT = cP
		cU = T
		goto e
	}
	if cQ&1 != 0 {
		goto A
	}
	hN = hI
	cR = cP
	cS = T
	hO = cQ
B:
	if c == 2 {
		cT = cR
		cU = cS
		goto e
	}
	hP = 8
	ah = hN - hP
	hQ = cR
	ai = cS - hP
	hR = hO
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = 4
	hT = *(*int32)(unsafe.Add(a, uint32(ah+hS)))
	*(*int32)(unsafe.Add(a, uint32(ai+hS))) = hQ | int32(uint32(hT)>>(uint(ag)%32))
	hU = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hT<<(uint(s)%32) | int32(uint32(hU)>>(uint(ag)%32))
	hV = 8
	hW = ai - hV
	hX = hU << (uint(s) % 32)
	hY = hR - 2
	if hY != 0 {
		ah = ah - hV
		hQ = hX
		ai = hW
		hR = hY
		goto C
	}
	cT = hX
	cU = hW + 8
e:
	*(*int32)(unsafe.Add(a, uint32(cU-4))) = cT
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(uint32(hJ) >> (uint(ag) % 32))
	hZ = c * 6
	h0 = 2
	d = l0 + hZ<<(uint(h0)%32) + 12
	h1 = 1
	h2 = c << (uint(h1) % 32)
	i = l4 - h2
	h3 = i << (uint(h0) % 32)
	U = d + h3
	I = l3 + c<<3
	V = 4
	aj = 28
	h4 = I + h3
	h5 = h4 - V
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cV = h6 << (uint(V) % 32)
	cW = i - h1
	if cW == 0 {
		cZ = cV
		c0 = U
		goto f
	}
	if cW&1 != 0 {
		goto D
	}
	ia = h5
	cX = cV
	cY = U
	ib = cW
E:
	if i == 2 {
		cZ = cX
		c0 = cY
		goto f
	}
	ic = 8
	ak = ia - ic
	id = cX
	al = cY - ic
	ie = ib
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = 4
	ih = *(*int32)(unsafe.Add(a, uint32(ak+ig)))
	*(*int32)(unsafe.Add(a, uint32(al+ig))) = id | int32(uint32(ih)>>(uint(aj)%32))
	ii = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ih<<(uint(V)%32) | int32(uint32(ii)>>(uint(aj)%32))
	ij = 8
	ik = al - ij
	il = ii << (uint(V) % 32)
	im = ie - 2
	if im != 0 {
		ak = ak - ij
		id = il
		al = ik
		ie = im
		goto F
	}
	cZ = il
	c0 = ik + 8
f:
	*(*int32)(unsafe.Add(a, uint32(c0-4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(U))) = int32(uint32(h6) >> (uint(aj) % 32))
	in = base.B2i32(c != i)
	if in == 0 {
		goto G
	}
	v = i + 1
	if v == 0 {
		C = 0
		goto g
	}
	iH = 0
	if v != 1 {
		goto H
	}
	iS = d
	iT = l3
	iU = d
	iV = iH
I:
	iW = *(*int32)(unsafe.Add(a, uint32(iU)))
	xS = *(*int32)(unsafe.Add(a, uint32(iT)))
	dc = iW + xS
	iX = dc + iV
	*(*int32)(unsafe.Add(a, uint32(iS))) = iX
	iY = base.B2i32(uint32(dc) < uint32(iW)) | base.B2i32(uint32(iX) < uint32(dc))
J:
	if iY == 0 {
		goto K
	}
	iZ = l4 << 2
	i0 = 4
	if c < v {
		goto L
	}
	i1 = c
M:
	dd = iZ + e<<(uint(i0)%32) + l0 + 32
	de = v
	df = iZ - e<<3 + l3 - i0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if de == i1 {
		jg = 1
		goto O
	}
	xT = *(*int32)(unsafe.Add(a, uint32(df)))
	i2 = 1
	i3 = xT + i2
	*(*int32)(unsafe.Add(a, uint32(dd))) = i3
	i4 = 4
	i5 = de + i2
	if i3 == 0 {
		dd = dd + i4
		de = i5
		df = df + i4
		goto N
	}
	C = i5
g:
	if base.B2i32(l3 == d)|base.B2i32(e < C) != 0 {
		goto h
	}
	i6 = e - C
	dg = (i6 + 1) & 3
	if dg != 0 {
		goto P
	}
	dj = C
Q:
	if uint32(i6) < 3 {
		goto h
	}
	jb = dj << 2
	dk = l3
	dl = l0 + e*24
	jc = e - dj + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = jb + dl
	at = dk + jb
	xV = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as+36))) = xV
	jd = 4
	xW = *(*int32)(unsafe.Add(a, uint32(at+jd)))
	*(*int32)(unsafe.Add(a, uint32(as+40))) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(at+8)))
	*(*int32)(unsafe.Add(a, uint32(as+44))) = xX
	xY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(as+48))) = xY
	je = 16
	jf = jc - jd
	if jf != 0 {
		dk = dk + je
		dl = dl + je
		jc = jf
		goto R
	}
h:
	jg = 0
O:
	*(*int32)(unsafe.Add(a, uint32(d+c<<2))) = jg
S:
	jh = 2
	dm = 4
	l = l0 + c<<(uint(dm)%32) + dm
	n = e + jh
	dn = e*28 + l0 + 40
	w = n
	do = e<<(uint(jh)%32) + l0 + dm
	dp = e*20 + l0 + 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dn)))
	jj = *(*int32)(unsafe.Add(a, uint32(do)))
	if ji != jj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dw = 4
	dx = 1
	jU = w - dx
	if uint32(dx) < uint32(jU+dx) {
		dn = dn - dw
		w = jU
		do = do - dw
		dp = dp - dw
		goto T
	}
	dy = cO
i:
	jV = 0
	if n != 1 {
		goto V
	}
	j7 = d
	j8 = d
	j9 = l0
	ka = jV
W:
	x5 = *(*int32)(unsafe.Add(a, uint32(j9)))
	x6 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = x5 + x6 + ka
X:
	m.StepsLeft = b - 1
	Fn16569(m, l0, t, l, n)
	a = m.M
	b = m.StepsLeft
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	kb = l5 + hG<<2
	f = kb + 4
	m.StepsLeft = b - 1
	Fn16569(m, f, H, d, n)
	a = m.M
	b = m.StepsLeft
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	kc = 1
	dD = h2 | kc
	kd = 2
	m.StepsLeft = b - 1
	Fn16543(m, f, dD, l0, dy, c, kd, 4)
	a = m.M
	b = m.StepsLeft
	h = l5 + hZ<<(uint(kd)%32) + 8
	m.StepsLeft = b - 1
	ke = Fn16544(m, H, t, 5, l1, c, B, l0)
	a = m.M
	b = m.StepsLeft
	kf = 0
	if i == kf {
		D = kf
		goto j
	}
	kg = 0
	if i != 1 {
		goto Y
	}
	kr = h
	ks = l3
	kt = I
	ku = kg
Z:
	kv = *(*int32)(unsafe.Add(a, uint32(kt)))
	yb = *(*int32)(unsafe.Add(a, uint32(ks)))
	dJ = kv + yb
	kw = dJ + ku
	*(*int32)(unsafe.Add(a, uint32(kr))) = kw
	kx = base.B2i32(uint32(dJ) < uint32(kv)) | base.B2i32(uint32(kw) < uint32(dJ))
aa:
	if kx == 0 {
		D = i
		goto j
	}
	ky = l4 << 2
	if c < i {
		goto ab
	}
	kz = c
ac:
	dK = ky + e<<4 + l5 + 24
	dL = ky - e<<3 + l3 - 8
	dM = i
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kz == dM {
		goto ae
	}
	yc = *(*int32)(unsafe.Add(a, uint32(dL)))
	kA = 1
	kB = yc + kA
	*(*int32)(unsafe.Add(a, uint32(dK))) = kB
	kC = 4
	kD = dM + kA
	if kB == 0 {
		dK = dK + kC
		dL = dL + kC
		dM = kD
		goto ad
	}
	D = kD
j:
	if base.B2i32(l3 == h)|base.B2i32(e < D) != 0 {
		goto k
	}
	kE = e - D
	dN = (kE + 1) & 3
	if dN != 0 {
		goto af
	}
	dQ = D
ag:
	if uint32(kE) < 3 {
		goto k
	}
	kJ = dQ << 2
	dR = l5 + e*24
	dS = l3
	kK = e - dQ + 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = dR + kJ
	aH = dS + kJ
	ye = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG+32))) = ye
	kL = 4
	yf = *(*int32)(unsafe.Add(a, uint32(aH+kL)))
	*(*int32)(unsafe.Add(a, uint32(aG+36))) = yf
	yg = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	*(*int32)(unsafe.Add(a, uint32(aG+40))) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	*(*int32)(unsafe.Add(a, uint32(aG+44))) = yh
	kM = 16
	kN = kK - kL
	if kN != 0 {
		dR = dR + kM
		dS = dS + kM
		kK = kN
		goto ah
	}
k:
	dT = 0
	kO = kc
ai:
	kP = c << 2
	dU = d + kP
	kQ = 0
	if c != 1 {
		goto aj
	}
	k1 = d
	k2 = h
	k3 = u
	k4 = kQ
ak:
	k5 = *(*int32)(unsafe.Add(a, uint32(k3)))
	yk = *(*int32)(unsafe.Add(a, uint32(k2)))
	d0 = k5 + yk
	k6 = d0 + k4
	*(*int32)(unsafe.Add(a, uint32(k1))) = k6
	k7 = base.B2i32(uint32(d0) < uint32(k5)) | base.B2i32(uint32(k6) < uint32(d0))
al:
	*(*int32)(unsafe.Add(a, uint32(dU))) = k7 + dT
	if kO == 0 {
		goto d
	}
	d1 = e*28 + l5 + 32
	d2 = e<<3 + l3 + 4
	k8 = n
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = k8 - 1
	if k9 <= 0 {
		goto d
	}
	la = *(*int32)(unsafe.Add(a, uint32(d2)))
	lb = *(*int32)(unsafe.Add(a, uint32(d1)))
	lc = 4
	if la == lb {
		d1 = d1 - lc
		d2 = d2 - lc
		k8 = k9
		goto am
	}
	if uint32(la) < uint32(lb) {
		goto d
	}
	ld = 0
	if c != 1 {
		goto an
	}
	lr = l
	ls = u
	lt = h
	lu = ld
ao:
	yl = *(*int32)(unsafe.Add(a, uint32(ls)))
	ym = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = yl - ym - lu
ap:
	*(*int32)(unsafe.Add(a, uint32(l+c<<2))) = 0
	lP = ke ^ -1
aq:
	m.StepsLeft = b - 1
	Fn16569(m, l0, t, l, n)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16569(m, l5, H, d, n)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn16543(m, l5, dD, l0, lP, c, aR, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eb = Fn16546(m, H, t, 5, l1, c, B, l0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aS = 31
	lQ = c << 2
	ec = l0 + lQ
	lR = u + lQ
	lS = lR - 4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	ed = lT << (uint(W) % 32)
	ee = c - W
	if ee == aR {
		eh = ed
		ei = ec
		goto l
	}
	if ee&1 != 0 {
		goto ar
	}
	lX = lS
	ef = ed
	eg = ec
	lY = ee
as:
	if c == 2 {
		eh = ef
		ei = eg
		goto l
	}
	lZ = 8
	aT = lX - lZ
	l6 = ef
	aU = eg - lZ
	l7 = lY
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = 4
	l9 = *(*int32)(unsafe.Add(a, uint32(aT+l8)))
	*(*int32)(unsafe.Add(a, uint32(aU+l8))) = l6 | int32(uint32(l9)>>(uint(aS)%32))
	ma = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l9<<(uint(W)%32) | int32(uint32(ma)>>(uint(aS)%32))
	mb = 8
	mc = aU - mb
	md = ma << (uint(W) % 32)
	me = l7 - 2
	if me != 0 {
		aT = aT - mb
		l6 = md
		aU = mc
		l7 = me
		goto at
	}
	eh = md
	ei = mc + 8
l:
	*(*int32)(unsafe.Add(a, uint32(ei-4))) = eh
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(uint32(lT) >> (uint(aS) % 32))
	X = 2
	aV = 30
	mf = i << (uint(X) % 32)
	ej = d + mf
	mg = I + mf
	mh = mg - 4
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	ek = mi << (uint(X) % 32)
	el = i - 1
	if el == 0 {
		eo = ek
		ep = ej
		goto m
	}
	if el&1 != 0 {
		goto au
	}
	mm = mh
	em = ek
	en = ej
	mn = el
av:
	if i == 2 {
		eo = em
		ep = en
		goto m
	}
	mo = 8
	aW = mm - mo
	mp = em
	aX = en - mo
	mq = mn
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = 4
	ms = *(*int32)(unsafe.Add(a, uint32(aW+mr)))
	*(*int32)(unsafe.Add(a, uint32(aX+mr))) = mp | int32(uint32(ms)>>(uint(aV)%32))
	mt = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ms<<(uint(X)%32) | int32(uint32(mt)>>(uint(aV)%32))
	mu = 8
	mv = aX - mu
	mw = mt << (uint(X) % 32)
	mx = mq - 2
	if mx != 0 {
		aW = aW - mu
		mp = mw
		aX = mv
		mq = mx
		goto aw
	}
	eo = mw
	ep = mv + 8
m:
	*(*int32)(unsafe.Add(a, uint32(ep-4))) = eo
	*(*int32)(unsafe.Add(a, uint32(U))) = int32(uint32(mi) >> (uint(aV) % 32))
	if in == 0 {
		goto ax
	}
	x = i + 1
	if x == 0 {
		E = aR
		goto n
	}
	mQ = 0
	if x != 1 {
		goto ay
	}
	m1 = d
	m2 = l3
	m3 = d
	m4 = mQ
az:
	m5 = *(*int32)(unsafe.Add(a, uint32(m3)))
	yv = *(*int32)(unsafe.Add(a, uint32(m2)))
	eB = m5 + yv
	m6 = eB + m4
	*(*int32)(unsafe.Add(a, uint32(m1))) = m6
	m7 = base.B2i32(uint32(eB) < uint32(m5)) | base.B2i32(uint32(m6) < uint32(eB))
aA:
	if m7 == 0 {
		goto aB
	}
	m8 = l4 << 2
	m9 = 4
	if c < x {
		goto aC
	}
	na = c
aD:
	eC = m8 + e<<(uint(m9)%32) + l0 + 32
	eD = x
	eE = m8 - e<<3 + l3 - m9
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD == na {
		Y = 1
		goto c
	}
	yw = *(*int32)(unsafe.Add(a, uint32(eE)))
	nb = 1
	nc = yw + nb
	*(*int32)(unsafe.Add(a, uint32(eC))) = nc
	nd = 4
	ne = eD + nb
	if nc == 0 {
		eC = eC + nd
		eD = ne
		eE = eE + nd
		goto aE
	}
	E = ne
n:
	eF = 0
	if base.B2i32(l3 == d)|base.B2i32(e < E) != 0 {
		Y = eF
		goto c
	}
	nf = e - E
	eG = (nf + 1) & 3
	if eG != 0 {
		goto aF
	}
	eJ = E
aG:
	if uint32(nf) < 3 {
		Y = eF
		goto c
	}
	nk = eJ << 2
	eK = l3
	eL = l0 + e*24
	nl = e - eJ + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = eL + nk
	a5 = eK + nk
	yy = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4+36))) = yy
	nm = 4
	yz = *(*int32)(unsafe.Add(a, uint32(a5+nm)))
	*(*int32)(unsafe.Add(a, uint32(a4+40))) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	*(*int32)(unsafe.Add(a, uint32(a4+44))) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	*(*int32)(unsafe.Add(a, uint32(a4+48))) = yB
	nn = 16
	no = nl - nm
	if no != 0 {
		eK = eK + nn
		eL = eL + nn
		nl = no
		goto aH
	}
	Y = eF
c:
	*(*int32)(unsafe.Add(a, uint32(dU))) = Y
	eM = e*28 + l0 + 40
	y = n
	eN = e<<2 + l0 + 4
	eO = e*20 + l0 + 24
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(eM)))
	nq = *(*int32)(unsafe.Add(a, uint32(eN)))
	if np != nq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eV = 4
	eW = 1
	n1 = y - eW
	if uint32(eW) < uint32(n1+eW) {
		eM = eM - eV
		y = n1
		eN = eN - eV
		eO = eO - eV
		goto aI
	}
	eX = eb
o:
	n2 = 0
	if n != 1 {
		goto aK
	}
	oe = d
	of = d
	og = l0
	oh = n2
aL:
	yI = *(*int32)(unsafe.Add(a, uint32(og)))
	yJ = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = yI + yJ + oh
aM:
	m.StepsLeft = b - 1
	Fn16569(m, l0, t, l, n)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16569(m, t, H, d, n)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16543(m, t, dD, l0, eX, c, 1, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, c)
	a = m.M
	b = m.StepsLeft
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	oi = l1 + cN<<2
	oj = l0 + c*28
	if i < B {
		goto aN
	}
	m.StepsLeft = b - 1
	yP = Fn16566(m, oj, I, i, oi, B)
	a = m.M
	b = m.StepsLeft
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
aO:
	o = f + c<<2
	ok = *(*int32)(unsafe.Add(a, uint32(o)))
	yR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ol = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = ok - int32(uint32(yR)>>(uint(ol)%32))
	yS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ok) < uint32(int32(uint32(yS)>>(uint(ol)%32))) {
		goto aP
	}
aQ:
	k = i + B
	Z = c * 3
	on = 2
	aa = 28
	z = c*aa + l0
	J = 4
	oo = l0 + J
	e2 = 1
	r = c << (uint(e2) % 32)
	p = r - e2
	op = p << (uint(on) % 32)
	e3 = h + op
	oq = oo + op
	or = oq - J
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	e4 = os << (uint(aa) % 32)
	e5 = p - e2
	if e5 == 0 {
		e8 = e4
		e9 = e3
		goto p
	}
	if e5&1 != 0 {
		goto aR
	}
	ow = or
	e6 = e4
	e7 = e3
	ox = e5
aS:
	if p == 2 {
		e8 = e6
		e9 = e7
		goto p
	}
	oy = 8
	bg = ow - oy
	oz = e6
	bh = e7 - oy
	oA = ox
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = 4
	oC = *(*int32)(unsafe.Add(a, uint32(bg+oB)))
	*(*int32)(unsafe.Add(a, uint32(bh+oB))) = oz | int32(uint32(oC)>>(uint(J)%32))
	oD = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = oC<<(uint(aa)%32) | int32(uint32(oD)>>(uint(J)%32))
	oE = 8
	oF = bh - oE
	oG = oD << (uint(aa) % 32)
	oH = oA - 2
	if oH != 0 {
		bg = bg - oE
		oz = oG
		bh = oF
		oA = oH
		goto aT
	}
	e8 = oG
	e9 = oF + 8
p:
	*(*int32)(unsafe.Add(a, uint32(e9-4))) = e8
	oI = 0
	if p != 1 {
		goto aU
	}
	oV = o
	oW = o
	oX = h
	fe = oI
aV:
	oY = *(*int32)(unsafe.Add(a, uint32(oW)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oX)))
	o0 = oY - oZ
	*(*int32)(unsafe.Add(a, uint32(oV))) = o0 - fe
	o1 = base.B2i32(uint32(oY) < uint32(oZ)) | base.B2i32(uint32(o0) < uint32(fe))
aW:
	o2 = o + c<<3
	o3 = o2 - 4
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = o1 + int32(uint32(os)>>(uint(J)%32))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o4 - o5
	if uint32(o4) < uint32(o5) {
		goto aX
	}
aY:
	g = l0 + Z<<(uint(on)%32)
	bm = 12
	bn = 20
	o7 = k << 2
	ff = h + o7
	o8 = z + o7
	o9 = o8 - 4
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	fg = pa << (uint(bm) % 32)
	fh = k - 1
	if fh == 0 {
		fk = fg
		fl = ff
		goto q
	}
	if fh&1 != 0 {
		goto aZ
	}
	pe = o9
	fi = fg
	fj = ff
	pf = fh
a0:
	if k == 2 {
		fk = fi
		fl = fj
		goto q
	}
	pg = 8
	bo = pe - pg
	ph = fi
	bp = fj - pg
	pi = pf
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = 4
	pk = *(*int32)(unsafe.Add(a, uint32(bo+pj)))
	*(*int32)(unsafe.Add(a, uint32(bp+pj))) = ph | int32(uint32(pk)>>(uint(bn)%32))
	pl = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = pk<<(uint(bm)%32) | int32(uint32(pl)>>(uint(bn)%32))
	pm = 8
	pn = bp - pm
	po = pl << (uint(bm) % 32)
	pp = pi - 2
	if pp != 0 {
		bo = bo - pm
		ph = po
		bp = pn
		pi = pp
		goto a1
	}
	fk = po
	fl = pn + 8
q:
	*(*int32)(unsafe.Add(a, uint32(fl-4))) = fk
	pq = 0
	if k != 1 {
		goto a2
	}
	pD = f
	pE = f
	pF = h
	fq = pq
a3:
	pG = *(*int32)(unsafe.Add(a, uint32(pE)))
	pH = *(*int32)(unsafe.Add(a, uint32(pF)))
	pI = pG - pH
	*(*int32)(unsafe.Add(a, uint32(pD))) = pI - fq
	pJ = base.B2i32(uint32(pG) < uint32(pH)) | base.B2i32(uint32(pI) < uint32(fq))
a4:
	fr = f + k<<2
	pK = *(*int32)(unsafe.Add(a, uint32(fr)))
	pL = pJ + int32(uint32(pa)>>(uint(bn)%32))
	*(*int32)(unsafe.Add(a, uint32(fr))) = pK - pL
	if uint32(pK) < uint32(pL) {
		goto a5
	}
a6:
	fs = 2
	q = g + c<<(uint(fs)%32)
	pN = *(*int32)(unsafe.Add(a, uint32(q)))
	yT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = pN - int32(uint32(yT)>>(uint(fs)%32))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(pN) < uint32(int32(uint32(yU)>>(uint(fs)%32))) {
		goto a7
	}
a8:
	bv = 30
	ab = 2
	pQ = p << (uint(ab) % 32)
	ft = h + pQ
	pR = oo + pQ
	pS = pR - 4
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	fu = pT << (uint(bv) % 32)
	fv = p - 1
	if fv == 0 {
		fy = fu
		fz = ft
		goto r
	}
	if fv&1 != 0 {
		goto a9
	}
	pX = pS
	fw = fu
	fx = ft
	pY = fv
ba:
	if p == 2 {
		fy = fw
		fz = fx
		goto r
	}
	pZ = 8
	bw = pX - pZ
	p0 = fw
	bx = fx - pZ
	p1 = pY
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = 4
	p3 = *(*int32)(unsafe.Add(a, uint32(bw+p2)))
	*(*int32)(unsafe.Add(a, uint32(bx+p2))) = p0 | int32(uint32(p3)>>(uint(ab)%32))
	p4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = p3<<(uint(bv)%32) | int32(uint32(p4)>>(uint(ab)%32))
	p5 = 8
	p6 = bx - p5
	p7 = p4 << (uint(bv) % 32)
	p8 = p1 - 2
	if p8 != 0 {
		bw = bw - p5
		p0 = p7
		bx = p6
		p1 = p8
		goto bb
	}
	fy = p7
	fz = p6 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(fz-4))) = fy
	p9 = 0
	if p != 1 {
		goto bc
	}
	qm = q
	qn = q
	qo = h
	fE = p9
bd:
	qp = *(*int32)(unsafe.Add(a, uint32(qn)))
	qq = *(*int32)(unsafe.Add(a, uint32(qo)))
	qr = qp - qq
	*(*int32)(unsafe.Add(a, uint32(qm))) = qr - fE
	qs = base.B2i32(uint32(qp) < uint32(qq)) | base.B2i32(uint32(qr) < uint32(fE))
be:
	qt = q + r<<2
	qu = qt - 4
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = qs + int32(uint32(pT)>>(uint(ab)%32))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qv - qw
	if uint32(qv) < uint32(qw) {
		goto bf
	}
bg:
	bC = 6
	bD = 26
	qy = k << 2
	fF = h + qy
	qz = z + qy
	qA = qz - 4
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	fG = qB << (uint(bC) % 32)
	fH = k - 1
	if fH == 0 {
		fK = fG
		fL = fF
		goto s
	}
	if fH&1 != 0 {
		goto bh
	}
	qF = qA
	fI = fG
	fJ = fF
	qG = fH
bi:
	if k == 2 {
		fK = fI
		fL = fJ
		goto s
	}
	qH = 8
	bE = qF - qH
	qI = fI
	bF = fJ - qH
	qJ = qG
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = 4
	qL = *(*int32)(unsafe.Add(a, uint32(bE+qK)))
	*(*int32)(unsafe.Add(a, uint32(bF+qK))) = qI | int32(uint32(qL)>>(uint(bD)%32))
	qM = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = qL<<(uint(bC)%32) | int32(uint32(qM)>>(uint(bD)%32))
	qN = 8
	qO = bF - qN
	qP = qM << (uint(bC) % 32)
	qQ = qJ - 2
	if qQ != 0 {
		bE = bE - qN
		qI = qP
		bF = qO
		qJ = qQ
		goto bj
	}
	fK = qP
	fL = qO + 8
s:
	*(*int32)(unsafe.Add(a, uint32(fL-4))) = fK
	qR = 0
	if k != 1 {
		goto bk
	}
	q4 = g
	q5 = g
	q6 = h
	fQ = qR
bl:
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q9 = q7 - q8
	*(*int32)(unsafe.Add(a, uint32(q4))) = q9 - fQ
	ra = base.B2i32(uint32(q7) < uint32(q8)) | base.B2i32(uint32(q9) < uint32(fQ))
bm:
	rb = k << 2
	rc = g + rb
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = int32(uint32(qB)>>(uint(bD)%32)) + ra
	*(*int32)(unsafe.Add(a, uint32(rc))) = rd - re
	if uint32(rd) < uint32(re) {
		goto bn
	}
bo:
	rg = c << 2
	F = l5 + rg
	rh = 0
	if r != 1 {
		goto bp
	}
	ru = F
	rv = F
	rw = l0
	fV = rh
bq:
	rx = *(*int32)(unsafe.Add(a, uint32(rv)))
	ry = *(*int32)(unsafe.Add(a, uint32(rw)))
	rz = rx - ry
	*(*int32)(unsafe.Add(a, uint32(ru))) = rz - fV
	rA = base.B2i32(uint32(rx) < uint32(ry)) | base.B2i32(uint32(rz) < uint32(fV))
br:
	rB = l5 + Z<<2
	yV = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = yV - rA
	rC = 0
	if k != 1 {
		goto bs
	}
	rP = l5
	rQ = l5
	rR = z
	f0 = rC
bt:
	rS = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rT = *(*int32)(unsafe.Add(a, uint32(rR)))
	rU = rS - rT
	*(*int32)(unsafe.Add(a, uint32(rP))) = rU - f0
	f1 = base.B2i32(uint32(rS) < uint32(rT)) | base.B2i32(uint32(rU) < uint32(f0))
bu:
	f2 = l5 + k<<2
	rV = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = rV - f1
	if uint32(rV) < uint32(f1) {
		goto bv
	}
bw:
	rX = 1
	j = Z + rX
	rY = 0
	if j != rX {
		goto bx
	}
	sc = f
	sd = f
	se = g
	sf = rY
by:
	yW = *(*int32)(unsafe.Add(a, uint32(sd)))
	yX = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = yW - yX - sf
bz:
	K = 2
	ac = 30
	yY = *(*int32)(unsafe.Add(a, uint32(f)))
	f6 = int32(uint32(yY) >> (uint(K) % 32))
	bU = j - 1
	if bU == 0 {
		gc = f
		gd = f6
		goto t
	}
	sg = bU & 3
	if sg != 0 {
		goto bA
	}
	f9 = f
	ss = f
	ga = f6
	st = bU
bB:
	if uint32(j-2) < 3 {
		gc = f9
		gd = ga
		goto t
	}
	L = f9
	N = ss + 16
	su = ga
	sv = st
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sw = 12
	sx = *(*int32)(unsafe.Add(a, uint32(N-sw)))
	*(*int32)(unsafe.Add(a, uint32(L))) = sx<<(uint(ac)%32) + su
	gb = 4
	sy = 8
	sz = *(*int32)(unsafe.Add(a, uint32(N-sy)))
	*(*int32)(unsafe.Add(a, uint32(L+gb))) = sz<<(uint(ac)%32) | int32(uint32(sx)>>(uint(K)%32))
	sA = *(*int32)(unsafe.Add(a, uint32(N-gb)))
	*(*int32)(unsafe.Add(a, uint32(L+sy))) = sA<<(uint(ac)%32) | int32(uint32(sz)>>(uint(K)%32))
	sB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L+sw))) = sB<<(uint(ac)%32) | int32(uint32(sA)>>(uint(K)%32))
	sC = 16
	sD = L + sC
	sE = int32(uint32(sB) >> (uint(K) % 32))
	sF = sv - gb
	if sF != 0 {
		L = sD
		N = N + sC
		su = sE
		sv = sF
		goto bC
	}
	gc = sD
	gd = sE
t:
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	sG = 0
	if j != 1 {
		goto bD
	}
	sU = g
	sV = g
	sW = l5
	sX = sG
bE:
	yZ = *(*int32)(unsafe.Add(a, uint32(sV)))
	y0 = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = yZ - y0 - sX
bF:
	sY = 0
	if j != 1 {
		goto bG
	}
	tc = f
	td = f
	te = g
	tf = sY
bH:
	y1 = *(*int32)(unsafe.Add(a, uint32(td)))
	y2 = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = y1 - y2 - tf
bI:
	tg = 45
	th = 2
	ti = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	tj = (th - tg*ti) * ti
	tk = tj * (th - tg*tj)
	y3 = *(*int32)(unsafe.Add(a, uint32(f)))
	tl = y3 * tk
	*(*int32)(unsafe.Add(a, uint32(f))) = tl
	if 2 <= j {
		goto bJ
	}
bK:
	b1 = 0
	if b1 < j {
		goto bL
	}
bM:
	ad = 2
	gv = 30
	tK = j << (uint(ad) % 32)
	gw = h + tK
	tL = f + tK
	tM = tL - 4
	y4 = *(*int32)(unsafe.Add(a, uint32(tM)))
	gx = y4 << (uint(ad) % 32)
	gy = j - 1
	if gy == 0 {
		gB = gx
		gC = gw
		goto u
	}
	if gy&1 != 0 {
		goto bN
	}
	tQ = tM
	gz = gx
	gA = gw
	tR = gy
bO:
	if j == 2 {
		gB = gz
		gC = gA
		goto u
	}
	tS = 8
	b4 = tQ - tS
	tT = gz
	b5 = gA - tS
	tU = tR
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tV = 4
	tW = *(*int32)(unsafe.Add(a, uint32(b4+tV)))
	*(*int32)(unsafe.Add(a, uint32(b5+tV))) = tT | int32(uint32(tW)>>(uint(gv)%32))
	tX = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = tW<<(uint(ad)%32) | int32(uint32(tX)>>(uint(gv)%32))
	tY = 8
	tZ = b5 - tY
	t0 = tX << (uint(ad) % 32)
	t1 = tU - 2
	if t1 != 0 {
		b4 = b4 - tY
		tT = t0
		b5 = tZ
		tU = t1
		goto bP
	}
	gB = t0
	gC = tZ + 8
u:
	*(*int32)(unsafe.Add(a, uint32(gC-4))) = gB
	t2 = 0
	if j != 1 {
		goto bQ
	}
	ug = g
	uh = g
	ui = h
	uj = t2
bR:
	y5 = *(*int32)(unsafe.Add(a, uint32(uh)))
	y6 = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = y5 - y6 - uj
bS:
	A = l0 + rg
	uk = 0
	if c != 1 {
		goto bT
	}
	uv = A
	uw = A
	ux = l5
	uy = uk
bU:
	uz = *(*int32)(unsafe.Add(a, uint32(ux)))
	y9 = *(*int32)(unsafe.Add(a, uint32(uw)))
	gL = uz + y9
	uA = gL + uy
	*(*int32)(unsafe.Add(a, uint32(uv))) = uA
	uB = base.B2i32(uint32(gL) < uint32(uz)) | base.B2i32(uint32(uA) < uint32(gL))
bV:
	uC = 0
	if c != 1 {
		goto bW
	}
	uP = A
	uQ = A
	uR = g
	gQ = uC
bX:
	uS = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uT = *(*int32)(unsafe.Add(a, uint32(uR)))
	uU = uS - uT
	*(*int32)(unsafe.Add(a, uint32(uP))) = uU - gQ
	uV = base.B2i32(uint32(uS) < uint32(uT)) | base.B2i32(uint32(uU) < uint32(gQ))
bY:
	uW = uB - uV
	if 0 < uW {
		goto bZ
	}
	gR = uW
b0:
	uY = r << 2
	cg = l0 + uY
	uZ = 0
	if c != 1 {
		goto b1
	}
	vc = cg
	vd = F
	ve = q
	gW = uZ
b2:
	vf = *(*int32)(unsafe.Add(a, uint32(vd)))
	vg = *(*int32)(unsafe.Add(a, uint32(ve)))
	vh = vf - vg
	*(*int32)(unsafe.Add(a, uint32(vc))) = vh - gW
	vi = base.B2i32(uint32(vf) < uint32(vg)) | base.B2i32(uint32(vh) < uint32(gW))
b3:
	vj = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = vj + gR
	if uint32(0-gR) <= uint32(vj) {
		gX = b1
		goto v
	}
	vk = 1
	if c <= vk {
		goto b4
	}
	vl = c
b5:
	ck = c<<3 + l0 + 4
	vm = vl
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vn = vm - 1
	if vn == 0 {
		goto b7
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = vo - 1
	if vo == 0 {
		ck = ck + 4
		vm = vn
		goto b6
	}
	gX = b1
v:
	cl = l5 + uY
	vp = *(*int32)(unsafe.Add(a, uint32(cl)))
	vq = gX + vi
	*(*int32)(unsafe.Add(a, uint32(cl))) = vp - vq
	if uint32(vp) < uint32(vq) {
		goto b8
	}
b9:
	O = e + 2
	vs = 0
	if O != 1 {
		goto ca
	}
	vD = g
	vE = g
	vF = cl
	vG = vs
cb:
	vH = *(*int32)(unsafe.Add(a, uint32(vF)))
	zd = *(*int32)(unsafe.Add(a, uint32(vE)))
	g3 = vH + zd
	vI = g3 + vG
	*(*int32)(unsafe.Add(a, uint32(vD))) = vI
	vJ = base.B2i32(uint32(g3) < uint32(vH)) | base.B2i32(uint32(vI) < uint32(g3))
cc:
	vK = 2
	vL = g + Z<<(uint(vK)%32)
	P = g + r<<(uint(vK)%32)
	vM = 0
	if c != 1 {
		goto cd
	}
	vX = P
	vY = P
	vZ = f
	v0 = vM
ce:
	v1 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	zg = *(*int32)(unsafe.Add(a, uint32(vY)))
	g9 = v1 + zg
	v2 = g9 + v0
	*(*int32)(unsafe.Add(a, uint32(vX))) = v2
	v3 = base.B2i32(uint32(g9) < uint32(v1)) | base.B2i32(uint32(v2) < uint32(g9))
cf:
	zh = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = v3 + zh
	v4 = 0
	if O != 1 {
		goto cg
	}
	wh = g
	wi = g
	wj = P
	he = v4
ch:
	wk = *(*int32)(unsafe.Add(a, uint32(wi)))
	wl = *(*int32)(unsafe.Add(a, uint32(wj)))
	wm = wk - wl
	*(*int32)(unsafe.Add(a, uint32(wh))) = wm - he
	wn = base.B2i32(uint32(wk) < uint32(wl)) | base.B2i32(uint32(wm) < uint32(he))
ci:
	wo = vJ - wn
	if wo < 0 {
		goto cj
	}
	wr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ws = wo + wr
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ws
	if uint32(wr) <= uint32(ws) {
		goto w
	}
	cx = c<<4 + l0 + 8
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zi = *(*int32)(unsafe.Add(a, uint32(cx)))
	wt = zi + 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = wt
	if wt == 0 {
		cx = cx + 4
		goto ck
	}
w:
	wu = l0 + c<<4
	wv = 1
	hf = r | wv
	ww = 0
	if hf != wv {
		goto cl
	}
	wK = wu
	wL = q
	wM = o
	wN = ww
cm:
	zj = *(*int32)(unsafe.Add(a, uint32(wL)))
	zk = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = zj - zk - wN
cn:
	hj = c * 24
	Q = l0 + hj
	wO = *(*int32)(unsafe.Add(a, uint32(o)))
	zl = *(*int32)(unsafe.Add(a, uint32(Q)))
	wP = wO + zl
	*(*int32)(unsafe.Add(a, uint32(Q))) = wP
	if uint32(wP) < uint32(wO) {
		goto co
	}
	w9 = 0
	if base.B2i32(Q == o)|base.B2i32(c < 2) != 0 {
		G = w9
		goto b
	}
	xa = c - 1
	xb = 3
	xc = xa & xb
	if uint32(xb) <= uint32(c-2) {
		goto cp
	}
	xh = 1
cq:
	xi = 2
	xj = xh << (uint(xi) % 32)
	xk = xc
	hu = f + (xj + c<<(uint(xi)%32))
	hv = l0 + (xj + hj)
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zw = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = zw
	xl = 4
	xm = xk - 1
	if xm != 0 {
		xk = xm
		hu = hu + xl
		hv = hv + xl
		goto cr
	}
cs:
	G = w9
b:
	cG = f + r<<2
	xn = *(*int32)(unsafe.Add(a, uint32(cG)))
	xo = xn + G
	*(*int32)(unsafe.Add(a, uint32(cG))) = xo
	if uint32(xo) < uint32(xn) {
		goto ct
	}
cu:
	xq = 0
	if c != 1 {
		goto cv
	}
	xB = z
	xC = z
	xD = cG
	xE = xq
cw:
	xF = *(*int32)(unsafe.Add(a, uint32(xD)))
	zA = *(*int32)(unsafe.Add(a, uint32(xC)))
	hB = xF + zA
	xG = hB + xE
	*(*int32)(unsafe.Add(a, uint32(xB))) = xG
	hC = base.B2i32(uint32(hB) < uint32(xF)) | base.B2i32(uint32(xG) < uint32(hB))
cx:
	if k == c {
		goto x
	}
	hD = l0 + c<<5
	zB = *(*int32)(unsafe.Add(a, uint32(hD)))
	xH = f + Z<<2
	zC = *(*int32)(unsafe.Add(a, uint32(xH)))
	xI = zB + (zC + hC)
	*(*int32)(unsafe.Add(a, uint32(hD))) = xI
	zD = *(*int32)(unsafe.Add(a, uint32(xH)))
	if uint32(zD+hC) <= uint32(xI) {
		goto x
	}
	cL = hD + 4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = *(*int32)(unsafe.Add(a, uint32(cL)))
	xJ = zE + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = xJ
	if xJ == 0 {
		cL = cL + 4
		goto cy
	}
x:
	m.StepsLeft = b
	return
y:
	e = xK
	goto z
A:
	hK = T - 4
	hL = hH - 8
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cP | int32(uint32(hM)>>(uint(ag)%32))
	hN = hL
	cR = hM << (uint(s) % 32)
	cS = hK
	hO = c - 2
	goto B
D:
	h7 = U - 4
	h8 = h4 - 8
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = cV | int32(uint32(h9)>>(uint(aj)%32))
	ia = h8
	cX = h9 << (uint(V) % 32)
	cY = h7
	ib = i - 2
	goto E
G:
	io = af + d
	ip = 0
	if c != 1 {
		goto cz
	}
	iA = d
	iB = d
	iC = l3
	iD = ip
cA:
	iE = *(*int32)(unsafe.Add(a, uint32(iC)))
	xO = *(*int32)(unsafe.Add(a, uint32(iB)))
	c6 = iE + xO
	iF = c6 + iD
	*(*int32)(unsafe.Add(a, uint32(iA))) = iF
	iG = base.B2i32(uint32(c6) < uint32(iE)) | base.B2i32(uint32(iF) < uint32(c6))
cB:
	xP = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iG + xP
	goto S
cz:
	am = d
	an = d
	ao = l3
	iq = c & -2
	ir = ip
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(ao)))
	xM = *(*int32)(unsafe.Add(a, uint32(an)))
	c1 = is + xM
	it = ir + c1
	*(*int32)(unsafe.Add(a, uint32(am))) = it
	c2 = 4
	iu = *(*int32)(unsafe.Add(a, uint32(ao+c2)))
	xN = *(*int32)(unsafe.Add(a, uint32(an+c2)))
	c3 = iu + xN
	iv = c3 + (base.B2i32(uint32(c1) < uint32(is)) | base.B2i32(uint32(it) < uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(am+c2))) = iv
	c4 = base.B2i32(uint32(c3) < uint32(iu)) | base.B2i32(uint32(iv) < uint32(c3))
	c5 = 8
	iw = am + c5
	ix = ao + c5
	iy = an + c5
	iz = iq - 2
	if iz != 0 {
		am = iw
		an = iy
		ao = ix
		iq = iz
		ir = c4
		goto cC
	}
	if c&1 == 0 {
		iG = c4
		goto cB
	}
	iA = iw
	iB = iy
	iC = ix
	iD = c4
	goto cA
H:
	ap = d
	aq = l3
	ar = d
	iI = v & -2
	iJ = iH
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	xQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	c7 = iK + xQ
	iL = iJ + c7
	*(*int32)(unsafe.Add(a, uint32(ap))) = iL
	c8 = 4
	iM = *(*int32)(unsafe.Add(a, uint32(ar+c8)))
	xR = *(*int32)(unsafe.Add(a, uint32(aq+c8)))
	c9 = iM + xR
	iN = c9 + (base.B2i32(uint32(c7) < uint32(iK)) | base.B2i32(uint32(iL) < uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ap+c8))) = iN
	da = base.B2i32(uint32(c9) < uint32(iM)) | base.B2i32(uint32(iN) < uint32(c9))
	db = 8
	iO = ap + db
	iP = ar + db
	iQ = aq + db
	iR = iI - 2
	if iR != 0 {
		ap = iO
		aq = iQ
		ar = iP
		iI = iR
		iJ = da
		goto cD
	}
	if v&1 == 0 {
		iY = da
		goto J
	}
	iS = iO
	iT = iQ
	iU = iP
	iV = da
	goto I
K:
	C = v
	goto g
L:
	i1 = v
	goto M
P:
	i7 = C << 2
	dh = i7 + e*24 + l0 + 36
	di = l3 + i7
	i8 = dg
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xU = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = xU
	i9 = 4
	ja = i8 - 1
	if ja != 0 {
		dh = dh + i9
		di = di + i9
		i8 = ja
		goto cE
	}
	dj = C + dg
	goto Q
U:
	if uint32(jj) < uint32(ji) {
		goto cF
	}
	jC = 0
	if w != 1 {
		goto cG
	}
	jQ = l
	jR = l0
	jS = d
	jT = jC
cH:
	x1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	x2 = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = x1 - x2 - jT
cI:
	dy = cO ^ -1
	goto i
cF:
	jk = 0
	if w != 1 {
		goto cJ
	}
	jy = l
	jz = d
	jA = l0
	jB = jk
cK:
	xZ = *(*int32)(unsafe.Add(a, uint32(jz)))
	x0 = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = xZ - x0 - jB
cL:
	dy = cO
	goto i
cJ:
	au = l
	av = d
	aw = l0
	jl = w & -2
	dq = jk
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(av)))
	jn = *(*int32)(unsafe.Add(a, uint32(aw)))
	jo = jm - jn
	*(*int32)(unsafe.Add(a, uint32(au))) = jo - dq
	dr = 4
	jp = *(*int32)(unsafe.Add(a, uint32(av+dr)))
	jq = *(*int32)(unsafe.Add(a, uint32(aw+dr)))
	jr = jp - jq
	js = base.B2i32(uint32(jm) < uint32(jn)) | base.B2i32(uint32(jo) < uint32(dq))
	*(*int32)(unsafe.Add(a, uint32(au+dr))) = jr - js
	jt = base.B2i32(uint32(jp) < uint32(jq)) | base.B2i32(uint32(jr) < uint32(js))
	ds = 8
	ju = au + ds
	jv = aw + ds
	jw = av + ds
	jx = jl - 2
	if jx != 0 {
		au = ju
		av = jw
		aw = jv
		jl = jx
		dq = jt
		goto cM
	}
	if w&1 == 0 {
		goto cL
	}
	jy = ju
	jz = jw
	jA = jv
	jB = jt
	goto cK
cG:
	ax = l
	ay = l0
	az = d
	jD = w & -2
	dt = jC
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ay)))
	jF = *(*int32)(unsafe.Add(a, uint32(az)))
	jG = jE - jF
	*(*int32)(unsafe.Add(a, uint32(ax))) = jG - dt
	du = 4
	jH = *(*int32)(unsafe.Add(a, uint32(ay+du)))
	jI = *(*int32)(unsafe.Add(a, uint32(az+du)))
	jJ = jH - jI
	jK = base.B2i32(uint32(jE) < uint32(jF)) | base.B2i32(uint32(jG) < uint32(dt))
	*(*int32)(unsafe.Add(a, uint32(ax+du))) = jJ - jK
	jL = base.B2i32(uint32(jH) < uint32(jI)) | base.B2i32(uint32(jJ) < uint32(jK))
	dv = 8
	jM = ax + dv
	jN = az + dv
	jO = ay + dv
	jP = jD - 2
	if jP != 0 {
		ax = jM
		ay = jO
		az = jN
		jD = jP
		dt = jL
		goto cN
	}
	if w&1 == 0 {
		goto cI
	}
	jQ = jM
	jR = jO
	jS = jN
	jT = jL
	goto cH
V:
	aA = d
	aB = d
	aC = l0
	jW = n & -2
	jX = jV
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aC)))
	x3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	dz = jY + x3
	jZ = jX + dz
	*(*int32)(unsafe.Add(a, uint32(aA))) = jZ
	dA = 4
	j0 = *(*int32)(unsafe.Add(a, uint32(aC+dA)))
	x4 = *(*int32)(unsafe.Add(a, uint32(aB+dA)))
	dB = j0 + x4
	j1 = dB + (base.B2i32(uint32(dz) < uint32(jY)) | base.B2i32(uint32(jZ) < uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aA+dA))) = j1
	j2 = base.B2i32(uint32(dB) < uint32(j0)) | base.B2i32(uint32(j1) < uint32(dB))
	dC = 8
	j3 = aA + dC
	j4 = aC + dC
	j5 = aB + dC
	j6 = jW - 2
	if j6 != 0 {
		aA = j3
		aB = j5
		aC = j4
		jW = j6
		jX = j2
		goto cO
	}
	if n&1 == 0 {
		goto X
	}
	j7 = j3
	j8 = j5
	j9 = j4
	ka = j2
	goto W
a:
	m.StepsLeft = b
	return
Y:
	aD = h
	aE = l3
	aF = I
	kh = i & -2
	ki = kg
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aF)))
	x9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	dE = kj + x9
	kk = ki + dE
	*(*int32)(unsafe.Add(a, uint32(aD))) = kk
	dF = 4
	kl = *(*int32)(unsafe.Add(a, uint32(aF+dF)))
	ya = *(*int32)(unsafe.Add(a, uint32(aE+dF)))
	dG = kl + ya
	km = dG + (base.B2i32(uint32(dE) < uint32(kj)) | base.B2i32(uint32(kk) < uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aD+dF))) = km
	dH = base.B2i32(uint32(dG) < uint32(kl)) | base.B2i32(uint32(km) < uint32(dG))
	dI = 8
	kn = aD + dI
	ko = aF + dI
	kp = aE + dI
	kq = kh - 2
	if kq != 0 {
		aD = kn
		aE = kp
		aF = ko
		kh = kq
		ki = dH
		goto cP
	}
	if i&1 == 0 {
		kx = dH
		goto aa
	}
	kr = kn
	ks = kp
	kt = ko
	ku = dH
	goto Z
ab:
	kz = i
	goto ac
ae:
	dT = 1
	kO = 0
	goto ai
af:
	kF = D << 2
	dO = kF + e*24 + l5 + 32
	kG = dN
	dP = l3 + kF
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yd = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = yd
	kH = 4
	kI = kG - 1
	if kI != 0 {
		dO = dO + kH
		kG = kI
		dP = dP + kH
		goto cQ
	}
	dQ = dN + D
	goto ag
aj:
	aI = d
	aJ = h
	aK = u
	kR = c & -2
	kS = kQ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aK)))
	yi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dV = kT + yi
	kU = kS + dV
	*(*int32)(unsafe.Add(a, uint32(aI))) = kU
	dW = 4
	kV = *(*int32)(unsafe.Add(a, uint32(aK+dW)))
	yj = *(*int32)(unsafe.Add(a, uint32(aJ+dW)))
	dX = kV + yj
	kW = dX + (base.B2i32(uint32(dV) < uint32(kT)) | base.B2i32(uint32(kU) < uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aI+dW))) = kW
	dY = base.B2i32(uint32(dX) < uint32(kV)) | base.B2i32(uint32(kW) < uint32(dX))
	dZ = 8
	kX = aI + dZ
	kY = aK + dZ
	kZ = aJ + dZ
	k0 = kR - 2
	if k0 != 0 {
		aI = kX
		aJ = kZ
		aK = kY
		kR = k0
		kS = dY
		goto cR
	}
	if c&1 == 0 {
		k7 = dY
		goto al
	}
	k1 = kX
	k2 = kZ
	k3 = kY
	k4 = dY
	goto ak
d:
	lv = 0
	if c != 1 {
		goto cS
	}
	lI = l
	lJ = h
	lK = u
	ea = lv
cT:
	lL = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)))
	lN = lL - lM
	*(*int32)(unsafe.Add(a, uint32(lI))) = lN - ea
	lO = base.B2i32(uint32(lL) < uint32(lM)) | base.B2i32(uint32(lN) < uint32(ea))
cU:
	*(*int32)(unsafe.Add(a, uint32(l+kP))) = dT - lO
	lP = ke
	goto aq
an:
	aL = l
	aM = u
	aN = h
	le = c & -2
	d3 = ld
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aM)))
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	lh = lf - lg
	*(*int32)(unsafe.Add(a, uint32(aL))) = lh - d3
	d4 = 4
	li = *(*int32)(unsafe.Add(a, uint32(aM+d4)))
	lj = *(*int32)(unsafe.Add(a, uint32(aN+d4)))
	lk = li - lj
	ll = base.B2i32(uint32(lf) < uint32(lg)) | base.B2i32(uint32(lh) < uint32(d3))
	*(*int32)(unsafe.Add(a, uint32(aL+d4))) = lk - ll
	lm = base.B2i32(uint32(li) < uint32(lj)) | base.B2i32(uint32(lk) < uint32(ll))
	d5 = 8
	ln = aL + d5
	lo = aN + d5
	lp = aM + d5
	lq = le - 2
	if lq != 0 {
		aL = ln
		aM = lp
		aN = lo
		le = lq
		d3 = lm
		goto cV
	}
	if c&1 == 0 {
		goto ap
	}
	lr = ln
	ls = lp
	lt = lo
	lu = lm
	goto ao
cS:
	aO = l
	aP = h
	aQ = u
	lw = c & -2
	d6 = lv
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aP)))
	ly = *(*int32)(unsafe.Add(a, uint32(aQ)))
	lz = lx - ly
	*(*int32)(unsafe.Add(a, uint32(aO))) = lz - d6
	d7 = 4
	lA = *(*int32)(unsafe.Add(a, uint32(aP+d7)))
	lB = *(*int32)(unsafe.Add(a, uint32(aQ+d7)))
	lC = lA - lB
	lD = base.B2i32(uint32(lx) < uint32(ly)) | base.B2i32(uint32(lz) < uint32(d6))
	*(*int32)(unsafe.Add(a, uint32(aO+d7))) = lC - lD
	d8 = base.B2i32(uint32(lA) < uint32(lB)) | base.B2i32(uint32(lC) < uint32(lD))
	d9 = 8
	lE = aO + d9
	lF = aQ + d9
	lG = aP + d9
	lH = lw - 2
	if lH != 0 {
		aO = lE
		aP = lG
		aQ = lF
		lw = lH
		d6 = d8
		goto cW
	}
	if c&1 == 0 {
		lO = d8
		goto cU
	}
	lI = lE
	lJ = lG
	lK = lF
	ea = d8
	goto cT
ar:
	lU = ec - 4
	lV = lR - 8
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = ed | int32(uint32(lW)>>(uint(aS)%32))
	lX = lV
	ef = lW << (uint(W) % 32)
	eg = lU
	lY = c - 2
	goto as
au:
	mj = ej - 4
	mk = mg - 8
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ek | int32(uint32(ml)>>(uint(aV)%32))
	mm = mk
	em = ml << (uint(X) % 32)
	en = mj
	mn = i - 2
	goto av
ax:
	my = 0
	if c != 1 {
		goto cX
	}
	mJ = d
	mK = d
	mL = l3
	mM = my
cY:
	mN = *(*int32)(unsafe.Add(a, uint32(mL)))
	yr = *(*int32)(unsafe.Add(a, uint32(mK)))
	ev = mN + yr
	mO = ev + mM
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mO
	mP = base.B2i32(uint32(ev) < uint32(mN)) | base.B2i32(uint32(mO) < uint32(ev))
cZ:
	ys = *(*int32)(unsafe.Add(a, uint32(dU)))
	Y = mP + ys
	goto c
cX:
	aY = d
	aZ = d
	a0 = l3
	mz = c & -2
	mA = my
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = *(*int32)(unsafe.Add(a, uint32(a0)))
	yp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eq = mB + yp
	mC = mA + eq
	*(*int32)(unsafe.Add(a, uint32(aY))) = mC
	er = 4
	mD = *(*int32)(unsafe.Add(a, uint32(a0+er)))
	yq = *(*int32)(unsafe.Add(a, uint32(aZ+er)))
	es = mD + yq
	mE = es + (base.B2i32(uint32(eq) < uint32(mB)) | base.B2i32(uint32(mC) < uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aY+er))) = mE
	et = base.B2i32(uint32(es) < uint32(mD)) | base.B2i32(uint32(mE) < uint32(es))
	eu = 8
	mF = aY + eu
	mG = a0 + eu
	mH = aZ + eu
	mI = mz - 2
	if mI != 0 {
		aY = mF
		aZ = mH
		a0 = mG
		mz = mI
		mA = et
		goto c0
	}
	if c&1 == 0 {
		mP = et
		goto cZ
	}
	mJ = mF
	mK = mH
	mL = mG
	mM = et
	goto cY
ay:
	a1 = d
	a2 = l3
	a3 = d
	mR = x & -2
	mS = mQ
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a3)))
	yt = *(*int32)(unsafe.Add(a, uint32(a2)))
	ew = mT + yt
	mU = mS + ew
	*(*int32)(unsafe.Add(a, uint32(a1))) = mU
	ex = 4
	mV = *(*int32)(unsafe.Add(a, uint32(a3+ex)))
	yu = *(*int32)(unsafe.Add(a, uint32(a2+ex)))
	ey = mV + yu
	mW = ey + (base.B2i32(uint32(ew) < uint32(mT)) | base.B2i32(uint32(mU) < uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(a1+ex))) = mW
	ez = base.B2i32(uint32(ey) < uint32(mV)) | base.B2i32(uint32(mW) < uint32(ey))
	eA = 8
	mX = a1 + eA
	mY = a3 + eA
	mZ = a2 + eA
	m0 = mR - 2
	if m0 != 0 {
		a1 = mX
		a2 = mZ
		a3 = mY
		mR = m0
		mS = ez
		goto c1
	}
	if x&1 == 0 {
		m7 = ez
		goto aA
	}
	m1 = mX
	m2 = mZ
	m3 = mY
	m4 = ez
	goto az
aB:
	E = x
	goto n
aC:
	na = x
	goto aD
aF:
	ng = E << 2
	eH = ng + e*24 + l0 + 36
	eI = l3 + ng
	nh = eG
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yx = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = yx
	ni = 4
	nj = nh - 1
	if nj != 0 {
		eH = eH + ni
		eI = eI + ni
		nh = nj
		goto c2
	}
	eJ = E + eG
	goto aG
aJ:
	if uint32(nq) < uint32(np) {
		goto c3
	}
	nJ = 0
	if y != 1 {
		goto c4
	}
	nX = l
	nY = l0
	nZ = d
	n0 = nJ
c5:
	yE = *(*int32)(unsafe.Add(a, uint32(nY)))
	yF = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = yE - yF - n0
c6:
	eX = eb ^ -1
	goto o
c3:
	nr = 0
	if y != 1 {
		goto c7
	}
	nF = l
	nG = d
	nH = l0
	nI = nr
c8:
	yC = *(*int32)(unsafe.Add(a, uint32(nG)))
	yD = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = yC - yD - nI
c9:
	eX = eb
	goto o
c7:
	a6 = l
	a7 = d
	a8 = l0
	ns = y & -2
	eP = nr
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = *(*int32)(unsafe.Add(a, uint32(a7)))
	nu = *(*int32)(unsafe.Add(a, uint32(a8)))
	nv = nt - nu
	*(*int32)(unsafe.Add(a, uint32(a6))) = nv - eP
	eQ = 4
	nw = *(*int32)(unsafe.Add(a, uint32(a7+eQ)))
	nx = *(*int32)(unsafe.Add(a, uint32(a8+eQ)))
	ny = nw - nx
	nz = base.B2i32(uint32(nt) < uint32(nu)) | base.B2i32(uint32(nv) < uint32(eP))
	*(*int32)(unsafe.Add(a, uint32(a6+eQ))) = ny - nz
	nA = base.B2i32(uint32(nw) < uint32(nx)) | base.B2i32(uint32(ny) < uint32(nz))
	eR = 8
	nB = a6 + eR
	nC = a8 + eR
	nD = a7 + eR
	nE = ns - 2
	if nE != 0 {
		a6 = nB
		a7 = nD
		a8 = nC
		ns = nE
		eP = nA
		goto da
	}
	if y&1 == 0 {
		goto c9
	}
	nF = nB
	nG = nD
	nH = nC
	nI = nA
	goto c8
c4:
	a9 = l
	ba = l0
	bb = d
	nK = y & -2
	eS = nJ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(ba)))
	nM = *(*int32)(unsafe.Add(a, uint32(bb)))
	nN = nL - nM
	*(*int32)(unsafe.Add(a, uint32(a9))) = nN - eS
	eT = 4
	nO = *(*int32)(unsafe.Add(a, uint32(ba+eT)))
	nP = *(*int32)(unsafe.Add(a, uint32(bb+eT)))
	nQ = nO - nP
	nR = base.B2i32(uint32(nL) < uint32(nM)) | base.B2i32(uint32(nN) < uint32(eS))
	*(*int32)(unsafe.Add(a, uint32(a9+eT))) = nQ - nR
	nS = base.B2i32(uint32(nO) < uint32(nP)) | base.B2i32(uint32(nQ) < uint32(nR))
	eU = 8
	nT = a9 + eU
	nU = bb + eU
	nV = ba + eU
	nW = nK - 2
	if nW != 0 {
		a9 = nT
		ba = nV
		bb = nU
		nK = nW
		eS = nS
		goto db
	}
	if y&1 == 0 {
		goto c6
	}
	nX = nT
	nY = nV
	nZ = nU
	n0 = nS
	goto c5
aK:
	bc = d
	bd = d
	be = l0
	n3 = n & -2
	n4 = n2
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(be)))
	yG = *(*int32)(unsafe.Add(a, uint32(bd)))
	eY = n5 + yG
	n6 = n4 + eY
	*(*int32)(unsafe.Add(a, uint32(bc))) = n6
	eZ = 4
	n7 = *(*int32)(unsafe.Add(a, uint32(be+eZ)))
	yH = *(*int32)(unsafe.Add(a, uint32(bd+eZ)))
	e0 = n7 + yH
	n8 = e0 + (base.B2i32(uint32(eY) < uint32(n5)) | base.B2i32(uint32(n6) < uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bc+eZ))) = n8
	n9 = base.B2i32(uint32(e0) < uint32(n7)) | base.B2i32(uint32(n8) < uint32(e0))
	e1 = 8
	oa = bc + e1
	ob = be + e1
	oc = bd + e1
	od = n3 - 2
	if od != 0 {
		bc = oa
		bd = oc
		be = ob
		n3 = od
		n4 = n9
		goto dc
	}
	if n&1 == 0 {
		goto aM
	}
	oe = oa
	of = oc
	og = ob
	oh = n9
	goto aL
aN:
	m.StepsLeft = b - 1
	yN = Fn16566(m, oj, oi, B, I, i)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	goto aO
aP:
	bf = o + 4
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = om - 1
	if om == 0 {
		bf = bf + 4
		goto dd
	}
	goto aQ
aR:
	ot = e3 - 4
	ou = oq - 8
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = e4 | int32(uint32(ov)>>(uint(J)%32))
	ow = ou
	e6 = ov << (uint(aa) % 32)
	e7 = ot
	ox = p - 2
	goto aS
aU:
	bi = o
	bj = o
	bk = h
	oJ = p & -2
	fa = oI
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bj)))
	oL = *(*int32)(unsafe.Add(a, uint32(bk)))
	oM = oK - oL
	*(*int32)(unsafe.Add(a, uint32(bi))) = oM - fa
	fb = 4
	oN = *(*int32)(unsafe.Add(a, uint32(bj+fb)))
	oO = *(*int32)(unsafe.Add(a, uint32(bk+fb)))
	oP = oN - oO
	oQ = base.B2i32(uint32(oK) < uint32(oL)) | base.B2i32(uint32(oM) < uint32(fa))
	*(*int32)(unsafe.Add(a, uint32(bi+fb))) = oP - oQ
	fc = base.B2i32(uint32(oN) < uint32(oO)) | base.B2i32(uint32(oP) < uint32(oQ))
	fd = 8
	oR = bi + fd
	oS = bk + fd
	oT = bj + fd
	oU = oJ - 2
	if oU != 0 {
		bi = oR
		bj = oT
		bk = oS
		oJ = oU
		fa = fc
		goto de
	}
	if p&1 == 0 {
		o1 = fc
		goto aW
	}
	oV = oR
	oW = oT
	oX = oS
	fe = fc
	goto aV
aX:
	bl = o2
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = o6 - 1
	if o6 == 0 {
		bl = bl + 4
		goto df
	}
	goto aY
aZ:
	pb = ff - 4
	pc = o8 - 8
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = fg | int32(uint32(pd)>>(uint(bn)%32))
	pe = pc
	fi = pd << (uint(bm) % 32)
	fj = pb
	pf = k - 2
	goto a0
a2:
	bq = f
	br = f
	bs = h
	pr = k & -2
	fm = pq
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = *(*int32)(unsafe.Add(a, uint32(br)))
	pt = *(*int32)(unsafe.Add(a, uint32(bs)))
	pu = ps - pt
	*(*int32)(unsafe.Add(a, uint32(bq))) = pu - fm
	fn = 4
	pv = *(*int32)(unsafe.Add(a, uint32(br+fn)))
	pw = *(*int32)(unsafe.Add(a, uint32(bs+fn)))
	px = pv - pw
	py = base.B2i32(uint32(ps) < uint32(pt)) | base.B2i32(uint32(pu) < uint32(fm))
	*(*int32)(unsafe.Add(a, uint32(bq+fn))) = px - py
	fo = base.B2i32(uint32(pv) < uint32(pw)) | base.B2i32(uint32(px) < uint32(py))
	fp = 8
	pz = bq + fp
	pA = bs + fp
	pB = br + fp
	pC = pr - 2
	if pC != 0 {
		bq = pz
		br = pB
		bs = pA
		pr = pC
		fm = fo
		goto dg
	}
	if k&1 == 0 {
		pJ = fo
		goto a4
	}
	pD = pz
	pE = pB
	pF = pA
	fq = fo
	goto a3
a5:
	bt = fr + 4
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = pM - 1
	if pM == 0 {
		bt = bt + 4
		goto dh
	}
	goto a6
a7:
	pO = 4
	bu = c<<(uint(pO)%32) + l0 + pO
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = pP - 1
	if pP == 0 {
		bu = bu + 4
		goto di
	}
	goto a8
a9:
	pU = ft - 4
	pV = pR - 8
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = fu | int32(uint32(pW)>>(uint(ab)%32))
	pX = pV
	fw = pW << (uint(bv) % 32)
	fx = pU
	pY = p - 2
	goto ba
bc:
	by = q
	bz = q
	bA = h
	qa = p & -2
	fA = p9
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bz)))
	qc = *(*int32)(unsafe.Add(a, uint32(bA)))
	qd = qb - qc
	*(*int32)(unsafe.Add(a, uint32(by))) = qd - fA
	fB = 4
	qe = *(*int32)(unsafe.Add(a, uint32(bz+fB)))
	qf = *(*int32)(unsafe.Add(a, uint32(bA+fB)))
	qg = qe - qf
	qh = base.B2i32(uint32(qb) < uint32(qc)) | base.B2i32(uint32(qd) < uint32(fA))
	*(*int32)(unsafe.Add(a, uint32(by+fB))) = qg - qh
	fC = base.B2i32(uint32(qe) < uint32(qf)) | base.B2i32(uint32(qg) < uint32(qh))
	fD = 8
	qi = by + fD
	qj = bA + fD
	qk = bz + fD
	ql = qa - 2
	if ql != 0 {
		by = qi
		bz = qk
		bA = qj
		qa = ql
		fA = fC
		goto dj
	}
	if p&1 == 0 {
		qs = fC
		goto be
	}
	qm = qi
	qn = qk
	qo = qj
	fE = fC
	goto bd
bf:
	bB = qt
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = qx - 1
	if qx == 0 {
		bB = bB + 4
		goto dk
	}
	goto bg
bh:
	qC = fF - 4
	qD = qz - 8
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = fG | int32(uint32(qE)>>(uint(bD)%32))
	qF = qD
	fI = qE << (uint(bC) % 32)
	fJ = qC
	qG = k - 2
	goto bi
bk:
	bG = g
	bH = g
	bI = h
	qS = k & -2
	fM = qR
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bH)))
	qU = *(*int32)(unsafe.Add(a, uint32(bI)))
	qV = qT - qU
	*(*int32)(unsafe.Add(a, uint32(bG))) = qV - fM
	fN = 4
	qW = *(*int32)(unsafe.Add(a, uint32(bH+fN)))
	qX = *(*int32)(unsafe.Add(a, uint32(bI+fN)))
	qY = qW - qX
	qZ = base.B2i32(uint32(qT) < uint32(qU)) | base.B2i32(uint32(qV) < uint32(fM))
	*(*int32)(unsafe.Add(a, uint32(bG+fN))) = qY - qZ
	fO = base.B2i32(uint32(qW) < uint32(qX)) | base.B2i32(uint32(qY) < uint32(qZ))
	fP = 8
	q0 = bG + fP
	q1 = bI + fP
	q2 = bH + fP
	q3 = qS - 2
	if q3 != 0 {
		bG = q0
		bH = q2
		bI = q1
		qS = q3
		fM = fO
		goto dl
	}
	if k&1 == 0 {
		ra = fO
		goto bm
	}
	q4 = q0
	q5 = q2
	q6 = q1
	fQ = fO
	goto bl
bn:
	bJ = rb + c*12 + l0 + 4
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rf - 1
	if rf == 0 {
		bJ = bJ + 4
		goto dm
	}
	goto bo
bp:
	bK = F
	bL = F
	bM = l0
	ri = r & -2
	fR = rh
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(bL)))
	rk = *(*int32)(unsafe.Add(a, uint32(bM)))
	rl = rj - rk
	*(*int32)(unsafe.Add(a, uint32(bK))) = rl - fR
	fS = 4
	rm = *(*int32)(unsafe.Add(a, uint32(bL+fS)))
	rn = *(*int32)(unsafe.Add(a, uint32(bM+fS)))
	ro = rm - rn
	rp = base.B2i32(uint32(rj) < uint32(rk)) | base.B2i32(uint32(rl) < uint32(fR))
	*(*int32)(unsafe.Add(a, uint32(bK+fS))) = ro - rp
	fT = base.B2i32(uint32(rm) < uint32(rn)) | base.B2i32(uint32(ro) < uint32(rp))
	fU = 8
	rq = bK + fU
	rr = bM + fU
	rs = bL + fU
	rt = ri - 2
	if rt != 0 {
		bK = rq
		bL = rs
		bM = rr
		ri = rt
		fR = fT
		goto dn
	}
	if r&1 == 0 {
		rA = fT
		goto br
	}
	ru = rq
	rv = rs
	rw = rr
	fV = fT
	goto bq
bs:
	bN = l5
	bO = l5
	bP = z
	rD = k & -2
	fW = rC
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bO)))
	rF = *(*int32)(unsafe.Add(a, uint32(bP)))
	rG = rE - rF
	*(*int32)(unsafe.Add(a, uint32(bN))) = rG - fW
	fX = 4
	rH = *(*int32)(unsafe.Add(a, uint32(bO+fX)))
	rI = *(*int32)(unsafe.Add(a, uint32(bP+fX)))
	rJ = rH - rI
	rK = base.B2i32(uint32(rE) < uint32(rF)) | base.B2i32(uint32(rG) < uint32(fW))
	*(*int32)(unsafe.Add(a, uint32(bN+fX))) = rJ - rK
	fY = base.B2i32(uint32(rH) < uint32(rI)) | base.B2i32(uint32(rJ) < uint32(rK))
	fZ = 8
	rL = bN + fZ
	rM = bP + fZ
	rN = bO + fZ
	rO = rD - 2
	if rO != 0 {
		bN = rL
		bO = rN
		bP = rM
		rD = rO
		fW = fY
		goto do
	}
	if k&1 == 0 {
		f1 = fY
		goto bu
	}
	rP = rL
	rQ = rN
	rR = rM
	f0 = fY
	goto bt
bv:
	bQ = f2 + 4
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rW - 1
	if rW == 0 {
		bQ = bQ + 4
		goto dp
	}
	goto bw
bx:
	bR = f
	bS = f
	bT = g
	rZ = j & -2
	f3 = rY
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	r1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	r2 = r0 - r1
	*(*int32)(unsafe.Add(a, uint32(bR))) = r2 - f3
	f4 = 4
	r3 = *(*int32)(unsafe.Add(a, uint32(bS+f4)))
	r4 = *(*int32)(unsafe.Add(a, uint32(bT+f4)))
	r5 = r3 - r4
	r6 = base.B2i32(uint32(r0) < uint32(r1)) | base.B2i32(uint32(r2) < uint32(f3))
	*(*int32)(unsafe.Add(a, uint32(bR+f4))) = r5 - r6
	r7 = base.B2i32(uint32(r3) < uint32(r4)) | base.B2i32(uint32(r5) < uint32(r6))
	f5 = 8
	r8 = bR + f5
	r9 = bT + f5
	sa = bS + f5
	sb = rZ - 2
	if sb != 0 {
		bR = r8
		bS = sa
		bT = r9
		rZ = sb
		f3 = r7
		goto dq
	}
	if j&1 == 0 {
		goto bz
	}
	sc = r8
	sd = sa
	se = r9
	sf = r7
	goto by
bA:
	f7 = f
	sh = f
	si = sg
	sj = f6
	sk = bU
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = 4
	f8 = sh + sl
	sm = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = sj + sm<<(uint(ac)%32)
	sn = 1
	so = sk - sn
	sp = f7 + sl
	sq = int32(uint32(sm) >> (uint(K) % 32))
	sr = si - sn
	if sr != 0 {
		f7 = sp
		sh = f8
		si = sr
		sj = sq
		sk = so
		goto dr
	}
	f9 = sp
	ss = f8
	ga = sq
	st = so
	goto bB
bD:
	bV = g
	bW = g
	bX = l5
	sH = j & -2
	ge = sG
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = *(*int32)(unsafe.Add(a, uint32(bW)))
	sJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	sK = sI - sJ
	*(*int32)(unsafe.Add(a, uint32(bV))) = sK - ge
	gf = 4
	sL = *(*int32)(unsafe.Add(a, uint32(bW+gf)))
	sM = *(*int32)(unsafe.Add(a, uint32(bX+gf)))
	sN = sL - sM
	sO = base.B2i32(uint32(sI) < uint32(sJ)) | base.B2i32(uint32(sK) < uint32(ge))
	*(*int32)(unsafe.Add(a, uint32(bV+gf))) = sN - sO
	sP = base.B2i32(uint32(sL) < uint32(sM)) | base.B2i32(uint32(sN) < uint32(sO))
	gg = 8
	sQ = bV + gg
	sR = bX + gg
	sS = bW + gg
	sT = sH - 2
	if sT != 0 {
		bV = sQ
		bW = sS
		bX = sR
		sH = sT
		ge = sP
		goto ds
	}
	if j&1 == 0 {
		goto bF
	}
	sU = sQ
	sV = sS
	sW = sR
	sX = sP
	goto bE
bG:
	bY = f
	bZ = f
	b0 = g
	sZ = j & -2
	gh = sY
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	s2 = s0 - s1
	*(*int32)(unsafe.Add(a, uint32(bY))) = s2 - gh
	gi = 4
	s3 = *(*int32)(unsafe.Add(a, uint32(bZ+gi)))
	s4 = *(*int32)(unsafe.Add(a, uint32(b0+gi)))
	s5 = s3 - s4
	s6 = base.B2i32(uint32(s0) < uint32(s1)) | base.B2i32(uint32(s2) < uint32(gh))
	*(*int32)(unsafe.Add(a, uint32(bY+gi))) = s5 - s6
	s7 = base.B2i32(uint32(s3) < uint32(s4)) | base.B2i32(uint32(s5) < uint32(s6))
	gj = 8
	s8 = bY + gj
	s9 = b0 + gj
	ta = bZ + gj
	tb = sZ - 2
	if tb != 0 {
		bY = s8
		bZ = ta
		b0 = s9
		sZ = tb
		gh = s7
		goto dt
	}
	if j&1 == 0 {
		goto bI
	}
	tc = s8
	td = ta
	te = s9
	tf = s7
	goto bH
bJ:
	tm = kb + 8
	gk = 0
	tn = 45
	to = j - 1
	gl = tm
	gm = tl
	tp = gk
	gn = tm
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = *(*int32)(unsafe.Add(a, uint32(gl)))
	gp = 16
	tr = int32(uint32(gm) >> (uint(gp) % 32))
	ts = tr * tn
	tt = gm & 65535
	tu = ts + tt*gk + int32(uint32(tn*tt)>>(uint(gp)%32))
	tv = gk * tr
	if uint32(tu) < uint32(ts) {
		goto dv
	}
	tw = tv
dw:
	tx = tp + int32(uint32(tu)>>(uint(gp)%32)) + tw
	ty = (tq - tx) * tk
	*(*int32)(unsafe.Add(a, uint32(gn))) = ty
	tz = 4
	tA = to - 1
	if tA != 0 {
		to = tA
		gl = gl + tz
		gm = ty
		tp = base.B2i32(uint32(tq) < uint32(tx))
		gn = gn + tz
		goto du
	}
	goto bK
dv:
	tw = tv + 65536
	goto dw
bL:
	tB = 21845
	gq = g
	gr = g
	tC = j
	gs = b1
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(gr)))
	b2 = 16
	b3 = int32(uint32(tD)>>(uint(b2)%32)) * tB
	tE = 65535
	gt = tD & tE * tB
	gu = b3 + gt + int32(uint32(gt)>>(uint(b2)%32))
	tF = gu<<(uint(b2)%32) | gt&tE
	tG = gs - tF
	*(*int32)(unsafe.Add(a, uint32(gq))) = tG
	if uint32(gu) < uint32(b3) {
		goto dy
	}
	tH = b3
dz:
	tI = 4
	tJ = tC - 1
	if tJ != 0 {
		gq = gq + tI
		gr = gr + tI
		tC = tJ
		gs = tG - (int32(uint32(gu)>>(uint(b2)%32)) + tH) - base.B2i32(uint32(gs) < uint32(tF))
		goto dx
	}
	goto bM
dy:
	tH = b3 + 65536
	goto dz
bN:
	tN = gw - 4
	tO = tL - 8
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = gx | int32(uint32(tP)>>(uint(gv)%32))
	tQ = tO
	gz = tP << (uint(ad) % 32)
	gA = tN
	tR = j - 2
	goto bO
bQ:
	b6 = g
	b7 = g
	b8 = h
	t3 = j & -2
	gD = t2
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	t5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	t6 = t4 - t5
	*(*int32)(unsafe.Add(a, uint32(b6))) = t6 - gD
	gE = 4
	t7 = *(*int32)(unsafe.Add(a, uint32(b7+gE)))
	t8 = *(*int32)(unsafe.Add(a, uint32(b8+gE)))
	t9 = t7 - t8
	ua = base.B2i32(uint32(t4) < uint32(t5)) | base.B2i32(uint32(t6) < uint32(gD))
	*(*int32)(unsafe.Add(a, uint32(b6+gE))) = t9 - ua
	ub = base.B2i32(uint32(t7) < uint32(t8)) | base.B2i32(uint32(t9) < uint32(ua))
	gF = 8
	uc = b6 + gF
	ud = b8 + gF
	ue = b7 + gF
	uf = t3 - 2
	if uf != 0 {
		b6 = uc
		b7 = ue
		b8 = ud
		t3 = uf
		gD = ub
		goto dA
	}
	if j&1 == 0 {
		goto bS
	}
	ug = uc
	uh = ue
	ui = ud
	uj = ub
	goto bR
bT:
	b9 = A
	ca = A
	cb = l5
	ul = c & -2
	um = uk
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(cb)))
	y7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	gG = un + y7
	uo = um + gG
	*(*int32)(unsafe.Add(a, uint32(b9))) = uo
	gH = 4
	up = *(*int32)(unsafe.Add(a, uint32(cb+gH)))
	y8 = *(*int32)(unsafe.Add(a, uint32(ca+gH)))
	gI = up + y8
	uq = gI + (base.B2i32(uint32(gG) < uint32(un)) | base.B2i32(uint32(uo) < uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(b9+gH))) = uq
	gJ = base.B2i32(uint32(gI) < uint32(up)) | base.B2i32(uint32(uq) < uint32(gI))
	gK = 8
	ur = b9 + gK
	us = cb + gK
	ut = ca + gK
	uu = ul - 2
	if uu != 0 {
		b9 = ur
		ca = ut
		cb = us
		ul = uu
		um = gJ
		goto dB
	}
	if c&1 == 0 {
		uB = gJ
		goto bV
	}
	uv = ur
	uw = ut
	ux = us
	uy = gJ
	goto bU
bW:
	cc = A
	cd = A
	ce = g
	uD = c & -2
	gM = uC
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cd)))
	uF = *(*int32)(unsafe.Add(a, uint32(ce)))
	uG = uE - uF
	*(*int32)(unsafe.Add(a, uint32(cc))) = uG - gM
	gN = 4
	uH = *(*int32)(unsafe.Add(a, uint32(cd+gN)))
	uI = *(*int32)(unsafe.Add(a, uint32(ce+gN)))
	uJ = uH - uI
	uK = base.B2i32(uint32(uE) < uint32(uF)) | base.B2i32(uint32(uG) < uint32(gM))
	*(*int32)(unsafe.Add(a, uint32(cc+gN))) = uJ - uK
	gO = base.B2i32(uint32(uH) < uint32(uI)) | base.B2i32(uint32(uJ) < uint32(uK))
	gP = 8
	uL = cc + gP
	uM = ce + gP
	uN = cd + gP
	uO = uD - 2
	if uO != 0 {
		cc = uL
		cd = uN
		ce = uM
		uD = uO
		gM = gO
		goto dC
	}
	if c&1 == 0 {
		uV = gO
		goto bY
	}
	uP = uL
	uQ = uN
	uR = uM
	gQ = gO
	goto bX
bZ:
	cf = F
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	za = *(*int32)(unsafe.Add(a, uint32(cf)))
	uX = za + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uX
	if uX == 0 {
		cf = cf + 4
		goto dD
	}
	gR = 0
	goto b0
b1:
	ch = cg
	ci = F
	cj = q
	u0 = c & -2
	gS = uZ
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	u2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	u3 = u1 - u2
	*(*int32)(unsafe.Add(a, uint32(ch))) = u3 - gS
	gT = 4
	u4 = *(*int32)(unsafe.Add(a, uint32(ci+gT)))
	u5 = *(*int32)(unsafe.Add(a, uint32(cj+gT)))
	u6 = u4 - u5
	u7 = base.B2i32(uint32(u1) < uint32(u2)) | base.B2i32(uint32(u3) < uint32(gS))
	*(*int32)(unsafe.Add(a, uint32(ch+gT))) = u6 - u7
	gU = base.B2i32(uint32(u4) < uint32(u5)) | base.B2i32(uint32(u6) < uint32(u7))
	gV = 8
	u8 = ch + gV
	u9 = cj + gV
	va = ci + gV
	vb = u0 - 2
	if vb != 0 {
		ch = u8
		ci = va
		cj = u9
		u0 = vb
		gS = gU
		goto dE
	}
	if c&1 == 0 {
		vi = gU
		goto b3
	}
	vc = u8
	vd = va
	ve = u9
	gW = gU
	goto b2
b4:
	vl = vk
	goto b5
b7:
	gX = 1
	goto v
b8:
	cm = c<<3 + l5 + 4
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = vr - 1
	if vr == 0 {
		cm = cm + 4
		goto dF
	}
	goto b9
ca:
	cn = g
	co = g
	cp = cl
	vt = O & -2
	vu = vs
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vv = *(*int32)(unsafe.Add(a, uint32(cp)))
	zb = *(*int32)(unsafe.Add(a, uint32(co)))
	gY = vv + zb
	vw = vu + gY
	*(*int32)(unsafe.Add(a, uint32(cn))) = vw
	gZ = 4
	vx = *(*int32)(unsafe.Add(a, uint32(cp+gZ)))
	zc = *(*int32)(unsafe.Add(a, uint32(co+gZ)))
	g0 = vx + zc
	vy = g0 + (base.B2i32(uint32(gY) < uint32(vv)) | base.B2i32(uint32(vw) < uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(cn+gZ))) = vy
	g1 = base.B2i32(uint32(g0) < uint32(vx)) | base.B2i32(uint32(vy) < uint32(g0))
	g2 = 8
	vz = cn + g2
	vA = cp + g2
	vB = co + g2
	vC = vt - 2
	if vC != 0 {
		cn = vz
		co = vB
		cp = vA
		vt = vC
		vu = g1
		goto dG
	}
	if O&1 == 0 {
		vJ = g1
		goto cc
	}
	vD = vz
	vE = vB
	vF = vA
	vG = g1
	goto cb
cd:
	cq = P
	cr = P
	cs = f
	vN = c & -2
	vO = vM
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = *(*int32)(unsafe.Add(a, uint32(cs)))
	ze = *(*int32)(unsafe.Add(a, uint32(cr)))
	g4 = vP + ze
	vQ = vO + g4
	*(*int32)(unsafe.Add(a, uint32(cq))) = vQ
	g5 = 4
	vR = *(*int32)(unsafe.Add(a, uint32(cs+g5)))
	zf = *(*int32)(unsafe.Add(a, uint32(cr+g5)))
	g6 = vR + zf
	vS = g6 + (base.B2i32(uint32(g4) < uint32(vP)) | base.B2i32(uint32(vQ) < uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cq+g5))) = vS
	g7 = base.B2i32(uint32(g6) < uint32(vR)) | base.B2i32(uint32(vS) < uint32(g6))
	g8 = 8
	vT = cq + g8
	vU = cs + g8
	vV = cr + g8
	vW = vN - 2
	if vW != 0 {
		cq = vT
		cr = vV
		cs = vU
		vN = vW
		vO = g7
		goto dH
	}
	if c&1 == 0 {
		v3 = g7
		goto cf
	}
	vX = vT
	vY = vV
	vZ = vU
	v0 = g7
	goto ce
cg:
	ct = g
	cu = g
	cv = P
	v5 = O & -2
	ha = v4
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	v7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	v8 = v6 - v7
	*(*int32)(unsafe.Add(a, uint32(ct))) = v8 - ha
	hb = 4
	v9 = *(*int32)(unsafe.Add(a, uint32(cu+hb)))
	wa = *(*int32)(unsafe.Add(a, uint32(cv+hb)))
	wb = v9 - wa
	wc = base.B2i32(uint32(v6) < uint32(v7)) | base.B2i32(uint32(v8) < uint32(ha))
	*(*int32)(unsafe.Add(a, uint32(ct+hb))) = wb - wc
	hc = base.B2i32(uint32(v9) < uint32(wa)) | base.B2i32(uint32(wb) < uint32(wc))
	hd = 8
	wd = ct + hd
	we = cv + hd
	wf = cu + hd
	wg = v5 - 2
	if wg != 0 {
		ct = wd
		cu = wf
		cv = we
		v5 = wg
		ha = hc
		goto dI
	}
	if O&1 == 0 {
		wn = hc
		goto ci
	}
	wh = wd
	wi = wf
	wj = we
	he = hc
	goto ch
cj:
	wp = 4
	cw = c<<(uint(wp)%32) + l0 + wp
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wq = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = wq - 1
	if wq == 0 {
		cw = cw + 4
		goto dJ
	}
	goto w
cl:
	cy = wu
	cz = q
	cA = o
	wx = hf & -2
	hg = ww
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wy = *(*int32)(unsafe.Add(a, uint32(cz)))
	wz = *(*int32)(unsafe.Add(a, uint32(cA)))
	wA = wy - wz
	*(*int32)(unsafe.Add(a, uint32(cy))) = wA - hg
	hh = 4
	wB = *(*int32)(unsafe.Add(a, uint32(cz+hh)))
	wC = *(*int32)(unsafe.Add(a, uint32(cA+hh)))
	wD = wB - wC
	wE = base.B2i32(uint32(wy) < uint32(wz)) | base.B2i32(uint32(wA) < uint32(hg))
	*(*int32)(unsafe.Add(a, uint32(cy+hh))) = wD - wE
	wF = base.B2i32(uint32(wB) < uint32(wC)) | base.B2i32(uint32(wD) < uint32(wE))
	hi = 8
	wG = cy + hi
	wH = cA + hi
	wI = cz + hi
	wJ = wx - 2
	if wJ != 0 {
		cy = wG
		cz = wI
		cA = wH
		wx = wJ
		hg = wF
		goto dK
	}
	if hf&1 == 0 {
		goto cn
	}
	wK = wG
	wL = wI
	wM = wH
	wN = wF
	goto cm
co:
	wQ = 1
	if c <= wQ {
		goto dL
	}
	wR = c
dM:
	hk = Q + 4
	cB = 0
	hl = c<<2 + f + 4
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wR-1 == cB {
		goto dO
	}
	zm = *(*int32)(unsafe.Add(a, uint32(hl)))
	wS = 1
	wT = zm + wS
	*(*int32)(unsafe.Add(a, uint32(hk))) = wT
	wU = 4
	wV = hk + wU
	wW = hl + wU
	ae = cB + wS
	if wT == 0 {
		hk = wV
		cB = ae
		hl = wW
		goto dN
	}
	cC = 0
	if Q == o {
		G = cC
		goto b
	}
	wX = cB + 2
	if c <= wX {
		G = cC
		goto b
	}
	wY = c ^ 2
	if (wY-ae+1)&3 != 0 {
		goto dP
	}
	hp = wX
dQ:
	if uint32(c-ae-2) < 3 {
		G = cC
		goto b
	}
	w2 = 2
	w3 = hp << (uint(w2) % 32)
	R = f + (w3 + c<<(uint(w2)%32))
	w4 = c - hp
	S = l0 + (w3 + hj)
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zo = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = zo
	hq = 4
	zp = *(*int32)(unsafe.Add(a, uint32(R+hq)))
	*(*int32)(unsafe.Add(a, uint32(S+hq))) = zp
	w5 = 8
	zq = *(*int32)(unsafe.Add(a, uint32(R+w5)))
	*(*int32)(unsafe.Add(a, uint32(S+w5))) = zq
	w6 = 12
	zr = *(*int32)(unsafe.Add(a, uint32(R+w6)))
	*(*int32)(unsafe.Add(a, uint32(S+w6))) = zr
	w7 = 16
	w8 = w4 - hq
	if w8 != 0 {
		R = R + w7
		w4 = w8
		S = S + w7
		goto dR
	}
	G = cC
	goto b
dL:
	wR = wQ
	goto dM
dO:
	G = 1
	goto b
dP:
	wZ = 0
	w0 = wZ
	hm = wV
	hn = wW
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zn = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = zn
	w1 = 4
	ho = w0 - 1
	if wZ-(wY-(ae-1))&3 != ho {
		w0 = ho
		hm = hm + w1
		hn = hn + w1
		goto dS
	}
	hp = ae - ho + 1
	goto dQ
cp:
	xd = 0
	cD = xd
	hr = xd
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + Q
	hs = 4
	cF = cD + o
	zs = *(*int32)(unsafe.Add(a, uint32(cF+hs)))
	*(*int32)(unsafe.Add(a, uint32(cE+hs))) = zs
	xe = 8
	zt = *(*int32)(unsafe.Add(a, uint32(cF+xe)))
	*(*int32)(unsafe.Add(a, uint32(cE+xe))) = zt
	xf = 12
	zu = *(*int32)(unsafe.Add(a, uint32(cF+xf)))
	*(*int32)(unsafe.Add(a, uint32(cE+xf))) = zu
	ht = 16
	zv = *(*int32)(unsafe.Add(a, uint32(cF+ht)))
	*(*int32)(unsafe.Add(a, uint32(cE+ht))) = zv
	xg = hr + hs
	if xa&-4 != xg {
		cD = cD + ht
		hr = xg
		goto dT
	}
	if xc == 0 {
		goto cs
	}
	xh = hr + 5
	goto cq
ct:
	cH = c<<3 + f + 4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zx = *(*int32)(unsafe.Add(a, uint32(cH)))
	xp = zx + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = xp
	if xp == 0 {
		cH = cH + 4
		goto dU
	}
	goto cu
cv:
	cI = z
	cJ = z
	cK = cG
	xr = c & -2
	xs = xq
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xt = *(*int32)(unsafe.Add(a, uint32(cK)))
	zy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	hw = xt + zy
	xu = xs + hw
	*(*int32)(unsafe.Add(a, uint32(cI))) = xu
	hx = 4
	xv = *(*int32)(unsafe.Add(a, uint32(cK+hx)))
	zz = *(*int32)(unsafe.Add(a, uint32(cJ+hx)))
	hy = xv + zz
	xw = hy + (base.B2i32(uint32(hw) < uint32(xt)) | base.B2i32(uint32(xu) < uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(cI+hx))) = xw
	hz = base.B2i32(uint32(hy) < uint32(xv)) | base.B2i32(uint32(xw) < uint32(hy))
	hA = 8
	xx = cI + hA
	xy = cK + hA
	xz = cJ + hA
	xA = xr - 2
	if xA != 0 {
		cI = xx
		cJ = xz
		cK = xy
		xr = xA
		xs = hz
		goto dV
	}
	if c&1 == 0 {
		hC = hz
		goto cx
	}
	xB = xx
	xC = xz
	xD = xy
	xE = hz
	goto cw
}
func Fn16560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cP, cQ, F, cR, c, j, k, cS, q, aI, z, g, aJ, d, cT, G int32
	var H, I, cU, cV, cW, iQ, aK, cX, aL, cY, iR, aM, cZ, aN, aO, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, iS, aP, c9, da, db, dc, aQ, aR int32
	var aS, iT, dd, de, df, dg, l, aT, dh, aU, aV, di, iU, dj, dk, aW int32
	var dl, aX, aY, dm, J, K, iV, aZ, iW, dn, iX, do, iY, dp, dq, a0 int32
	var dr, f, n, ds, dt, u, du, L, N, O, dv, dw, dx, iZ, a1, dy int32
	var a2, dz, i0, a3, dA, a4, a5, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var i1, a6, dK, dL, dM, dN, a7, a8, dO, dP, dQ, dR, dS, P, Q, R int32
	var dT, a9, dU, dV, dW, ba, dX, dY, dZ, d0, d1, bb, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, i2, i3, ea, S, T, U, eb, bc, ec, ed, ee, bd int32
	var ef, eg, eh, ei, be, bf, ej, ek, el, em, en, eo, ep, bg, eq, er int32
	var es, et, eu, bh, e, ev, ew, V, W, X, ex, ey, ez, i4, bi, eA int32
	var bj, eB, i5, bk, eC, bl, bm, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var i6, bn, eM, bo, eN, eO, eP, A, bp, eQ, Y, bq, br, bs, i7, eR int32
	var eS, eT, eU, eV, bt, eW, bu, bv, eX, i8, eY, eZ, e0, bw, e1, e2 int32
	var e3, e4, e5, bx, by, bz, Z, aa, e6, i9, ja, bA, jb, jc, e7, e8 int32
	var bB, e9, fa, bC, bD, jd, bE, fb, v, bF, r, je, ab, B, fc, fd int32
	var bG, bH, fe, ff, fg, fh, bI, bJ, fi, fj, ac, fk, ad, fl, fm, fn int32
	var fo, fp, fq, fr, fs, bK, bL, ft, ae, af, ag, fu, bM, fv, fw, fx int32
	var bN, fy, fz, fA, fB, bO, bP, fC, fD, fE, fF, fG, fH, fI, bQ, fJ int32
	var fK, fL, fM, s, fN, fO, ah, ai, aj, fP, fQ, fR, jf, bR, fS, bS int32
	var fT, jg, bT, fU, bU, bV, fV, fW, fX, fY, fZ, f0, f1, f2, f3, jh int32
	var bW, f4, f5, f6, f7, bX, bY, bZ, ji, f8, f9, ga, gb, o, b0, gc int32
	var b1, b2, gd, jj, ge, gf, b3, gg, b4, b5, gh, ak, al, jk, b6, jl int32
	var gi, jm, gj, jn, gk, gl, b7, gm, h, i, b8, w, gn, am, an, ao int32
	var gp, gq, gr, jo, b9, gs, ca, gt, jp, cb, gu, cc, cd, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, jq, ce, gE, gF, gG, gH, cf, cg, gI, gJ int32
	var gK, gL, gM, ap, aq, ar, gN, ch, gO, gP, gQ, ci, gR, gS, gT, gU int32
	var gV, cj, gW, gX, gY, gZ, g0, g1, g2, g3, jr, js, g4, as, at, au int32
	var g5, ck, g6, g7, g8, cl, g9, ha, hb, hc, cm, cn, hd, he, hf, hg int32
	var hh, hi, hj, co, hk, hl, hm, hn, ho, hp, av, aw, ax, hq, hr, hs int32
	var jt, cp, ht, cq, hu, ju, cr, hv, cs, ct, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, jv, cu, hF, cv, hG, hH, hI, C, cw, hJ, ay, cx, jw int32
	var hK, hL, hM, cy, hN, az, hO, jx, hP, cz, hQ, hR, hS, hT, D, cA int32
	var hU, hV, hW, hX, hY, cB, hZ, aA, h0, jy, h1, h2, t, cC, x, jz int32
	var y, aB, h3, h4, cD, cE, h5, h6, h7, h8, cF, cG, h9, ia, aC, ib int32
	var aD, ic, id, ie, ig, ih, ii, ij, ik, cH, cI, il, aE, aF, aG, im int32
	var cJ, in, io, ip, cK, iq, ir, is, it, cL, cM, iu, iv, iw, ix, iy int32
	var iz, iA, cN, iB, iC, iD, iE, iF, iG, jA, jB, E, jC, jD, iH, p int32
	var iI, iJ, jE, jF, jG, jH, iK, iL, iM, jI, jJ, iN, iO, cO, aH, iP int32
	var jK, jL, jM, jN, jO int32
	var jP, jQ int64
	_ = jG
	cP = 0
	cQ = 2
	F = l2 + cQ
	cR = 3
	c = base.I32_div_u_s(F, cR)
	j = c << (uint(cR) % 32)
	k = l1 + j
	cS = 1
	q = c << (uint(cQ) % 32)
	aI = l0 + q
	z = l5 + j
	g = l5 + c<<4 + 16
	aJ = c << (uint(cS) % 32)
	d = l2 - aJ
	if d == cP {
		l = cP
		goto f
	}
	cT = 0
	if d != 1 {
		goto m
	}
	c4 = l5
	c5 = l1
	c6 = k
	c7 = cT
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)))
	iS = *(*int32)(unsafe.Add(a, uint32(c5)))
	aP = c8 + iS
	c9 = aP + c7
	*(*int32)(unsafe.Add(a, uint32(c4))) = c9
	da = base.B2i32(uint32(aP) < uint32(c8)) | base.B2i32(uint32(c9) < uint32(aP))
o:
	if da == 0 {
		l = d
		goto f
	}
	if c < d {
		goto p
	}
	db = c
q:
	dc = l2<<2 - j
	aQ = d
	aR = l5 + dc
	aS = l1 + dc
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == db {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aS)))
	dd = 1
	de = iT + dd
	*(*int32)(unsafe.Add(a, uint32(aR))) = de
	df = 4
	dg = aQ + dd
	if de == 0 {
		aQ = dg
		aR = aR + df
		aS = aS + df
		goto r
	}
	l = dg
f:
	if base.B2i32(l1 == l5)|base.B2i32(c <= l) != 0 {
		goto g
	}
	aT = (c - l) & 3
	if aT != 0 {
		goto t
	}
	aW = l
u:
	if 4294967292 < uint32(l-c) {
		goto g
	}
	dl = aW << 2
	aX = l1
	aY = l5
	dm = c - aW
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = dl + aY
	K = aX + dl
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	aZ = 4
	iW = *(*int32)(unsafe.Add(a, uint32(K+aZ)))
	*(*int32)(unsafe.Add(a, uint32(J+aZ))) = iW
	dn = 8
	iX = *(*int32)(unsafe.Add(a, uint32(K+dn)))
	*(*int32)(unsafe.Add(a, uint32(J+dn))) = iX
	do = 12
	iY = *(*int32)(unsafe.Add(a, uint32(K+do)))
	*(*int32)(unsafe.Add(a, uint32(J+do))) = iY
	dp = 16
	dq = dm - aZ
	if dq != 0 {
		aX = aX + dp
		aY = aY + dp
		dm = dq
		goto v
	}
g:
	a0 = 0
	dr = cS
w:
	f = aI + 4
	n = z + 8
	ds = c << 2
	dt = g + ds
	u = l1 + ds
	du = 0
	if c != 1 {
		goto x
	}
	dF = g
	dG = l5
	dH = u
	dI = du
y:
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	i1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	a6 = dJ + i1
	dK = a6 + dI
	*(*int32)(unsafe.Add(a, uint32(dF))) = dK
	dL = base.B2i32(uint32(a6) < uint32(dJ)) | base.B2i32(uint32(dK) < uint32(a6))
z:
	*(*int32)(unsafe.Add(a, uint32(dt))) = dL + a0
	if dr == 0 {
		goto d
	}
	dM = 4
	dN = c + 1
	a7 = l5 + q - dM
	a8 = k - dM
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = dN - 1
	if dO <= 0 {
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	dR = 4
	if dQ == dP {
		dN = dO
		a7 = a7 - dR
		a8 = a8 - dR
		goto A
	}
	if uint32(dP) < uint32(dQ) {
		goto d
	}
	dS = 0
	if c != 1 {
		goto B
	}
	d6 = n
	d7 = u
	d8 = l5
	d9 = dS
C:
	i2 = *(*int32)(unsafe.Add(a, uint32(d7)))
	i3 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = i2 - i3 - d9
D:
	eu = 0
	bh = 1
E:
	e = l4 - aJ
	ev = c << 2
	*(*int32)(unsafe.Add(a, uint32(n+ev))) = eu
	ew = 0
	if d != 1 {
		goto F
	}
	eH = f
	eI = k
	eJ = g
	eK = ew
G:
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)))
	i6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	bn = eL + i6
	eM = bn + eK
	*(*int32)(unsafe.Add(a, uint32(eH))) = eM
	bo = base.B2i32(uint32(bn) < uint32(eL)) | base.B2i32(uint32(eM) < uint32(bn))
H:
	if c == d {
		v = bo
		goto c
	}
	eN = d << 2
	eO = *(*int32)(unsafe.Add(a, uint32(eN+g)))
	eP = eO + bo
	*(*int32)(unsafe.Add(a, uint32(f+eN))) = eP
	A = c - d
	if uint32(eP) < uint32(eO) {
		goto I
	}
	e0 = 0
	if base.B2i32(f == g)|base.B2i32(A < 2) != 0 {
		v = e0
		goto c
	}
	bw = 3
	e1 = c * bw
	e2 = e1 + (l2 ^ -1)
	e3 = e2 & bw
	if uint32(bw) <= uint32(e1-l2-2) {
		goto J
	}
	e8 = 1
K:
	bB = 2
	e9 = e8<<(uint(bB)%32) + l2<<(uint(bB)%32)
	fa = e3 << (uint(bB) % 32)
	bC = e9 + j + l5 + 16
	bD = e9 - q + l0 + 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = jd
	bE = 4
	fb = fa - bE
	if fb != 0 {
		fa = fb
		bC = bC + bE
		bD = bD + bE
		goto L
	}
M:
	v = e0
c:
	bF = l0 + j
	r = 1
	je = *(*int32)(unsafe.Add(a, uint32(dt)))
	ab = 31
	B = f + c<<2
	fc = B - 4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bG = fd << (uint(r) % 32)
	bH = c - r
	if bH == 0 {
		bK = bG
		bL = B
		goto h
	}
	if bH&1 != 0 {
		goto N
	}
	fh = fc
	bI = bG
	bJ = B
	fi = bH
O:
	if c == 2 {
		bK = bI
		bL = bJ
		goto h
	}
	fj = 8
	ac = fh - fj
	fk = bI
	ad = bJ - fj
	fl = fi
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = 4
	fn = *(*int32)(unsafe.Add(a, uint32(ac+fm)))
	*(*int32)(unsafe.Add(a, uint32(ad+fm))) = fk | int32(uint32(fn)>>(uint(ab)%32))
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = fn<<(uint(r)%32) | int32(uint32(fo)>>(uint(ab)%32))
	fp = 8
	fq = ad - fp
	fr = fo << (uint(r) % 32)
	fs = fl - 2
	if fs != 0 {
		ac = ac - fp
		fk = fr
		ad = fq
		fl = fs
		goto P
	}
	bK = fr
	bL = fq + 8
h:
	*(*int32)(unsafe.Add(a, uint32(bL-4))) = bK
	ft = 0
	if c != 1 {
		goto Q
	}
	fG = f
	fH = f
	fI = l1
	bQ = ft
R:
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)))
	fK = *(*int32)(unsafe.Add(a, uint32(fI)))
	fL = fJ - fK
	*(*int32)(unsafe.Add(a, uint32(fG))) = fL - bQ
	fM = base.B2i32(uint32(fJ) < uint32(fK)) | base.B2i32(uint32(fL) < uint32(bQ))
S:
	*(*int32)(unsafe.Add(a, uint32(f+ev))) = (je+v)<<(uint(r)%32) + int32(uint32(fd)>>(uint(ab)%32)) - fM
	s = l3 + aJ<<2
	fN = 0
	if e == fN {
		o = fN
		goto i
	}
	fO = 0
	if e != 1 {
		goto T
	}
	fZ = l5
	f0 = l3
	f1 = s
	f2 = fO
U:
	f3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	jh = *(*int32)(unsafe.Add(a, uint32(f0)))
	bW = f3 + jh
	f4 = bW + f2
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f4
	f5 = base.B2i32(uint32(bW) < uint32(f3)) | base.B2i32(uint32(f4) < uint32(bW))
V:
	if f5 == 0 {
		o = e
		goto i
	}
	if c < e {
		goto W
	}
	f6 = c
X:
	f7 = l4<<2 - j
	bX = e
	bY = l5 + f7
	bZ = l3 + f7
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX == f6 {
		goto Z
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f8 = 1
	f9 = ji + f8
	*(*int32)(unsafe.Add(a, uint32(bY))) = f9
	ga = 4
	gb = bX + f8
	if f9 == 0 {
		bX = gb
		bY = bY + ga
		bZ = bZ + ga
		goto Y
	}
	o = gb
i:
	if base.B2i32(l3 == l5)|base.B2i32(c <= o) != 0 {
		goto j
	}
	b0 = (c - o) & 3
	if b0 != 0 {
		goto aa
	}
	b3 = o
ab:
	if 4294967292 < uint32(o-c) {
		goto j
	}
	gg = b3 << 2
	b4 = l3
	b5 = l5
	gh = c - b3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = b5 + gg
	al = b4 + gg
	jk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = jk
	b6 = 4
	jl = *(*int32)(unsafe.Add(a, uint32(al+b6)))
	*(*int32)(unsafe.Add(a, uint32(ak+b6))) = jl
	gi = 8
	jm = *(*int32)(unsafe.Add(a, uint32(al+gi)))
	*(*int32)(unsafe.Add(a, uint32(ak+gi))) = jm
	gj = 12
	jn = *(*int32)(unsafe.Add(a, uint32(al+gj)))
	*(*int32)(unsafe.Add(a, uint32(ak+gj))) = jn
	gk = 16
	gl = gh - b6
	if gl != 0 {
		b4 = b4 + gk
		b5 = b5 + gk
		gh = gl
		goto ac
	}
j:
	b7 = 0
	gm = r
ad:
	h = bF + 8
	i = l5 + c*12 + 12
	b8 = c << 2
	w = l3 + b8
	gn = 0
	if c != 1 {
		goto ae
	}
	gz = l0
	gA = l5
	gB = w
	gC = gn
af:
	gD = *(*int32)(unsafe.Add(a, uint32(gB)))
	jq = *(*int32)(unsafe.Add(a, uint32(gA)))
	ce = gD + jq
	gE = ce + gC
	*(*int32)(unsafe.Add(a, uint32(gz))) = gE
	gF = base.B2i32(uint32(ce) < uint32(gD)) | base.B2i32(uint32(gE) < uint32(ce))
ag:
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF + b7
	if gm == 0 {
		goto e
	}
	gG = 4
	gH = c + 1
	cf = l3 + j - gG
	cg = l5 + b8 - gG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = gH - 1
	if gI <= 0 {
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	gK = *(*int32)(unsafe.Add(a, uint32(cg)))
	gL = 4
	if gJ == gK {
		gH = gI
		cf = cf - gL
		cg = cg - gL
		goto ah
	}
	if uint32(gJ) < uint32(gK) {
		goto e
	}
	gM = 0
	if c != 1 {
		goto ai
	}
	g0 = i
	g1 = w
	g2 = l5
	g3 = gM
aj:
	jr = *(*int32)(unsafe.Add(a, uint32(g1)))
	js = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = jr - js - g3
ak:
	*(*int32)(unsafe.Add(a, uint32(i+c<<2))) = 0
	ho = bh ^ 1
al:
	hp = 0
	if e != 1 {
		goto am
	}
	hA = h
	hB = l0
	hC = s
	hD = hp
an:
	hE = *(*int32)(unsafe.Add(a, uint32(hC)))
	jv = *(*int32)(unsafe.Add(a, uint32(hB)))
	cu = hE + jv
	hF = cu + hD
	*(*int32)(unsafe.Add(a, uint32(hA))) = hF
	cv = base.B2i32(uint32(cu) < uint32(hE)) | base.B2i32(uint32(hF) < uint32(cu))
ao:
	if c == e {
		t = cv
		goto b
	}
	hG = e << 2
	hH = *(*int32)(unsafe.Add(a, uint32(l0+hG)))
	hI = hH + cv
	*(*int32)(unsafe.Add(a, uint32(h+hG))) = hI
	C = c - e
	if uint32(hI) < uint32(hH) {
		goto ap
	}
	if C < 2 {
		goto aq
	}
	cz = 3
	hQ = c * cz
	hR = hQ + (l4 ^ -1)
	hS = hR & cz
	if uint32(cz) <= uint32(hQ-l4-2) {
		goto ar
	}
	hY = 1
as:
	cB = 2
	hZ = 0
	aA = l0 + (hY<<(uint(cB)%32) + l4<<(uint(cB)%32))
	h0 = hS << (uint(cB) % 32)
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(hZ-c<<3+aA)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = jy
	h1 = 4
	h2 = h0 - h1
	if h2 != 0 {
		aA = aA + h1
		h0 = h2
		goto at
	}
	t = hZ
b:
	cC = c << 2
	x = h + cC
	jz = *(*int32)(unsafe.Add(a, uint32(aI)))
	y = 1
	aB = 31
	h3 = x - 4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	cD = h4 << (uint(y) % 32)
	cE = c - y
	if cE == 0 {
		cH = cD
		cI = x
		goto k
	}
	if cE&1 != 0 {
		goto au
	}
	h8 = h3
	cF = cD
	cG = x
	h9 = cE
av:
	if c == 2 {
		cH = cF
		cI = cG
		goto k
	}
	ia = 8
	aC = h8 - ia
	ib = cF
	aD = cG - ia
	ic = h9
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = 4
	ie = *(*int32)(unsafe.Add(a, uint32(aC+id)))
	*(*int32)(unsafe.Add(a, uint32(aD+id))) = ib | int32(uint32(ie)>>(uint(aB)%32))
	ig = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ie<<(uint(y)%32) | int32(uint32(ig)>>(uint(aB)%32))
	ih = 8
	ii = aD - ih
	ij = ig << (uint(y) % 32)
	ik = ic - 2
	if ik != 0 {
		aC = aC - ih
		ib = ij
		aD = ii
		ic = ik
		goto aw
	}
	cH = ij
	cI = ii + 8
k:
	*(*int32)(unsafe.Add(a, uint32(cI-4))) = cH
	il = 0
	if c != 1 {
		goto ax
	}
	iy = h
	iz = h
	iA = l3
	cN = il
ay:
	iB = *(*int32)(unsafe.Add(a, uint32(iz)))
	iC = *(*int32)(unsafe.Add(a, uint32(iA)))
	iD = iB - iC
	*(*int32)(unsafe.Add(a, uint32(iy))) = iD - cN
	iE = base.B2i32(uint32(iB) < uint32(iC)) | base.B2i32(uint32(iD) < uint32(cN))
az:
	*(*int32)(unsafe.Add(a, uint32(x))) = (jz+t)<<(uint(y)%32) + int32(uint32(h4)>>(uint(aB)%32)) - iE
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	iF = 20
	iG = l5 + c*iF + iF
	jA = *(*int32)(unsafe.Add(a, uint32(cC+n)))
	jB = *(*int32)(unsafe.Add(a, uint32(cC+i)))
	E = jA | jB + c
	if uint32(E) <= 99 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn16560(m, l5, n, E, i, E, iG)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
aB:
	iH = z + 4
	p = c + 1
	iI = 20
	iJ = l5 + c*iI + iI
	if uint32(F) <= 296 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn16560(m, iH, f, p, h, p, iJ)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
aD:
	if l4 < l2 {
		goto aE
	}
	iK = l0 + q<<2
	iL = 20
	iM = l5 + c*iL + iL
	if d <= 99 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn16560(m, iK, k, d, s, d, iM)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
l:
	iN = 20
	iO = l5 + c*iN
	cO = iO + iN
	aH = l0 + q<<2
	iP = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(F) <= 296 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn16560(m, bF, g, p, l0, p, cO)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = iP
	if 299 < uint32(F) {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn16568(m, l0, l1, c, l3, c, iO+20)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
aJ:
	m.StepsLeft = b - 1
	Fn16540(m, l0, z+4, l5, c, e+d, ho, jK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	G = l5
	H = l1
	I = k
	cU = d & -2
	cV = cT
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	iQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = cW + iQ
	cX = cV + aK
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	aL = 4
	cY = *(*int32)(unsafe.Add(a, uint32(I+aL)))
	iR = *(*int32)(unsafe.Add(a, uint32(H+aL)))
	aM = cY + iR
	cZ = aM + (base.B2i32(uint32(aK) < uint32(cW)) | base.B2i32(uint32(cX) < uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(G+aL))) = cZ
	aN = base.B2i32(uint32(aM) < uint32(cY)) | base.B2i32(uint32(cZ) < uint32(aM))
	aO = 8
	c0 = G + aO
	c1 = I + aO
	c2 = H + aO
	c3 = cU - 2
	if c3 != 0 {
		G = c0
		H = c2
		I = c1
		cU = c3
		cV = aN
		goto aK
	}
	if d&1 == 0 {
		da = aN
		goto o
	}
	c4 = c0
	c5 = c2
	c6 = c1
	c7 = aN
	goto n
p:
	db = d
	goto q
s:
	a0 = 1
	dr = 0
	goto w
t:
	dh = l << 2
	aU = l1 + dh
	aV = l5 + dh
	di = aT
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = iU
	dj = 4
	dk = di - 1
	if dk != 0 {
		aU = aU + dj
		aV = aV + dj
		di = dk
		goto aL
	}
	aW = l + aT
	goto u
x:
	L = g
	N = l5
	O = u
	dv = c & -2
	dw = du
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	a1 = dx + iZ
	dy = dw + a1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	a2 = 4
	dz = *(*int32)(unsafe.Add(a, uint32(O+a2)))
	i0 = *(*int32)(unsafe.Add(a, uint32(N+a2)))
	a3 = dz + i0
	dA = a3 + (base.B2i32(uint32(a1) < uint32(dx)) | base.B2i32(uint32(dy) < uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(L+a2))) = dA
	a4 = base.B2i32(uint32(a3) < uint32(dz)) | base.B2i32(uint32(dA) < uint32(a3))
	a5 = 8
	dB = L + a5
	dC = O + a5
	dD = N + a5
	dE = dv - 2
	if dE != 0 {
		L = dB
		N = dD
		O = dC
		dv = dE
		dw = a4
		goto aM
	}
	if c&1 == 0 {
		dL = a4
		goto z
	}
	dF = dB
	dG = dD
	dH = dC
	dI = a4
	goto y
d:
	ea = 0
	if c != 1 {
		goto aN
	}
	en = n
	eo = l5
	ep = u
	bg = ea
aO:
	eq = *(*int32)(unsafe.Add(a, uint32(eo)))
	er = *(*int32)(unsafe.Add(a, uint32(ep)))
	es = eq - er
	*(*int32)(unsafe.Add(a, uint32(en))) = es - bg
	et = base.B2i32(uint32(eq) < uint32(er)) | base.B2i32(uint32(es) < uint32(bg))
aP:
	eu = a0 - et
	bh = 0
	goto E
B:
	P = n
	Q = u
	R = l5
	dT = c & -2
	a9 = dS
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)))
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	dW = dU - dV
	*(*int32)(unsafe.Add(a, uint32(P))) = dW - a9
	ba = 4
	dX = *(*int32)(unsafe.Add(a, uint32(Q+ba)))
	dY = *(*int32)(unsafe.Add(a, uint32(R+ba)))
	dZ = dX - dY
	d0 = base.B2i32(uint32(dU) < uint32(dV)) | base.B2i32(uint32(dW) < uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(P+ba))) = dZ - d0
	d1 = base.B2i32(uint32(dX) < uint32(dY)) | base.B2i32(uint32(dZ) < uint32(d0))
	bb = 8
	d2 = P + bb
	d3 = R + bb
	d4 = Q + bb
	d5 = dT - 2
	if d5 != 0 {
		P = d2
		Q = d4
		R = d3
		dT = d5
		a9 = d1
		goto aQ
	}
	if c&1 == 0 {
		goto D
	}
	d6 = d2
	d7 = d4
	d8 = d3
	d9 = d1
	goto C
aN:
	S = n
	T = l5
	U = u
	eb = c & -2
	bc = ea
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	ed = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = ec - ed
	*(*int32)(unsafe.Add(a, uint32(S))) = ee - bc
	bd = 4
	ef = *(*int32)(unsafe.Add(a, uint32(T+bd)))
	eg = *(*int32)(unsafe.Add(a, uint32(U+bd)))
	eh = ef - eg
	ei = base.B2i32(uint32(ec) < uint32(ed)) | base.B2i32(uint32(ee) < uint32(bc))
	*(*int32)(unsafe.Add(a, uint32(S+bd))) = eh - ei
	be = base.B2i32(uint32(ef) < uint32(eg)) | base.B2i32(uint32(eh) < uint32(ei))
	bf = 8
	ej = S + bf
	ek = U + bf
	el = T + bf
	em = eb - 2
	if em != 0 {
		S = ej
		T = el
		U = ek
		eb = em
		bc = be
		goto aR
	}
	if c&1 == 0 {
		et = be
		goto aP
	}
	en = ej
	eo = el
	ep = ek
	bg = be
	goto aO
F:
	V = f
	W = k
	X = g
	ex = d & -2
	ey = ew
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	i4 = *(*int32)(unsafe.Add(a, uint32(W)))
	bi = ez + i4
	eA = ey + bi
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	bj = 4
	eB = *(*int32)(unsafe.Add(a, uint32(X+bj)))
	i5 = *(*int32)(unsafe.Add(a, uint32(W+bj)))
	bk = eB + i5
	eC = bk + (base.B2i32(uint32(bi) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(V+bj))) = eC
	bl = base.B2i32(uint32(bk) < uint32(eB)) | base.B2i32(uint32(eC) < uint32(bk))
	bm = 8
	eD = V + bm
	eE = X + bm
	eF = W + bm
	eG = ex - 2
	if eG != 0 {
		V = eD
		W = eF
		X = eE
		ex = eG
		ey = bl
		goto aS
	}
	if d&1 == 0 {
		bo = bl
		goto H
	}
	eH = eD
	eI = eF
	eJ = eE
	eK = bl
	goto G
I:
	bp = 1
	if A <= bp {
		goto aT
	}
	eQ = A
aU:
	Y = l2 << 2
	bq = l5 + j + 20
	br = 1
	bs = l0 - q + 8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == eQ {
		v = bp
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bq+Y)))
	eR = 1
	eS = i7 + eR
	*(*int32)(unsafe.Add(a, uint32(bs+Y))) = eS
	eT = 4
	eU = bs + eT
	eV = bq + eT
	bt = br + eR
	if eS == 0 {
		bq = eV
		br = bt
		bs = eU
		goto aV
	}
	eW = 0
	if base.B2i32(f == g)|base.B2i32(A <= bt) != 0 {
		v = eW
		goto c
	}
	bu = eV + Y
	bv = eU + Y
	eX = A
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = i8
	eY = 4
	eZ = eX - 1
	if bt != eZ {
		bu = bu + eY
		bv = bv + eY
		eX = eZ
		goto aW
	}
	v = eW
	goto c
aT:
	eQ = bp
	goto aU
J:
	e4 = 2
	e5 = l2 << (uint(e4) % 32)
	bx = l0 - c<<(uint(e4)%32)
	by = z
	bz = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = bx + e5
	aa = by + e5
	e6 = 20
	i9 = *(*int32)(unsafe.Add(a, uint32(aa+e6)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ja
	bA = 16
	jb = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	*(*int32)(unsafe.Add(a, uint32(Z+bA))) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	*(*int32)(unsafe.Add(a, uint32(Z+e6))) = jc
	e7 = bz + 4
	if e2&-4 != e7 {
		bx = bx + bA
		by = by + bA
		bz = e7
		goto aX
	}
	if e3 == 0 {
		goto M
	}
	e8 = bz + 5
	goto K
N:
	fe = B - 4
	ff = B - 8
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bG | int32(uint32(fg)>>(uint(ab)%32))
	fh = ff
	bI = fg << (uint(r) % 32)
	bJ = fe
	fi = c - 2
	goto O
Q:
	ae = f
	af = f
	ag = l1
	fu = c & -2
	bM = ft
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	fx = fv - fw
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx - bM
	bN = 4
	fy = *(*int32)(unsafe.Add(a, uint32(af+bN)))
	fz = *(*int32)(unsafe.Add(a, uint32(ag+bN)))
	fA = fy - fz
	fB = base.B2i32(uint32(fv) < uint32(fw)) | base.B2i32(uint32(fx) < uint32(bM))
	*(*int32)(unsafe.Add(a, uint32(ae+bN))) = fA - fB
	bO = base.B2i32(uint32(fy) < uint32(fz)) | base.B2i32(uint32(fA) < uint32(fB))
	bP = 8
	fC = ae + bP
	fD = ag + bP
	fE = af + bP
	fF = fu - 2
	if fF != 0 {
		ae = fC
		af = fE
		ag = fD
		fu = fF
		bM = bO
		goto aY
	}
	if c&1 == 0 {
		fM = bO
		goto S
	}
	fG = fC
	fH = fE
	fI = fD
	bQ = bO
	goto R
T:
	ah = l5
	ai = l3
	aj = s
	fP = e & -2
	fQ = fO
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aj)))
	jf = *(*int32)(unsafe.Add(a, uint32(ai)))
	bR = fR + jf
	fS = fQ + bR
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS
	bS = 4
	fT = *(*int32)(unsafe.Add(a, uint32(aj+bS)))
	jg = *(*int32)(unsafe.Add(a, uint32(ai+bS)))
	bT = fT + jg
	fU = bT + (base.B2i32(uint32(bR) < uint32(fR)) | base.B2i32(uint32(fS) < uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ah+bS))) = fU
	bU = base.B2i32(uint32(bT) < uint32(fT)) | base.B2i32(uint32(fU) < uint32(bT))
	bV = 8
	fV = ah + bV
	fW = aj + bV
	fX = ai + bV
	fY = fP - 2
	if fY != 0 {
		ah = fV
		ai = fX
		aj = fW
		fP = fY
		fQ = bU
		goto aZ
	}
	if e&1 == 0 {
		f5 = bU
		goto V
	}
	fZ = fV
	f0 = fX
	f1 = fW
	f2 = bU
	goto U
W:
	f6 = e
	goto X
Z:
	b7 = 1
	gm = 0
	goto ad
aa:
	gc = o << 2
	b1 = l3 + gc
	b2 = l5 + gc
	gd = b0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = jj
	ge = 4
	gf = gd - 1
	if gf != 0 {
		b1 = b1 + ge
		b2 = b2 + ge
		gd = gf
		goto a0
	}
	b3 = o + b0
	goto ab
ae:
	am = l0
	an = l5
	ao = w
	gp = c & -2
	gq = gn
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ao)))
	jo = *(*int32)(unsafe.Add(a, uint32(an)))
	b9 = gr + jo
	gs = gq + b9
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	ca = 4
	gt = *(*int32)(unsafe.Add(a, uint32(ao+ca)))
	jp = *(*int32)(unsafe.Add(a, uint32(an+ca)))
	cb = gt + jp
	gu = cb + (base.B2i32(uint32(b9) < uint32(gr)) | base.B2i32(uint32(gs) < uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(am+ca))) = gu
	cc = base.B2i32(uint32(cb) < uint32(gt)) | base.B2i32(uint32(gu) < uint32(cb))
	cd = 8
	gv = am + cd
	gw = ao + cd
	gx = an + cd
	gy = gp - 2
	if gy != 0 {
		am = gv
		an = gx
		ao = gw
		gp = gy
		gq = cc
		goto a1
	}
	if c&1 == 0 {
		gF = cc
		goto ag
	}
	gz = gv
	gA = gx
	gB = gw
	gC = cc
	goto af
e:
	g4 = 0
	if c != 1 {
		goto a2
	}
	hh = i
	hi = l5
	hj = w
	co = g4
a3:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)))
	hl = *(*int32)(unsafe.Add(a, uint32(hj)))
	hm = hk - hl
	*(*int32)(unsafe.Add(a, uint32(hh))) = hm - co
	hn = base.B2i32(uint32(hk) < uint32(hl)) | base.B2i32(uint32(hm) < uint32(co))
a4:
	*(*int32)(unsafe.Add(a, uint32(b8+i))) = b7 - hn
	ho = bh
	goto al
ai:
	ap = i
	aq = w
	ar = l5
	gN = c & -2
	ch = gM
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	gP = *(*int32)(unsafe.Add(a, uint32(ar)))
	gQ = gO - gP
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ - ch
	ci = 4
	gR = *(*int32)(unsafe.Add(a, uint32(aq+ci)))
	gS = *(*int32)(unsafe.Add(a, uint32(ar+ci)))
	gT = gR - gS
	gU = base.B2i32(uint32(gO) < uint32(gP)) | base.B2i32(uint32(gQ) < uint32(ch))
	*(*int32)(unsafe.Add(a, uint32(ap+ci))) = gT - gU
	gV = base.B2i32(uint32(gR) < uint32(gS)) | base.B2i32(uint32(gT) < uint32(gU))
	cj = 8
	gW = ap + cj
	gX = ar + cj
	gY = aq + cj
	gZ = gN - 2
	if gZ != 0 {
		ap = gW
		aq = gY
		ar = gX
		gN = gZ
		ch = gV
		goto a5
	}
	if c&1 == 0 {
		goto ak
	}
	g0 = gW
	g1 = gY
	g2 = gX
	g3 = gV
	goto aj
a2:
	as = i
	at = l5
	au = w
	g5 = c & -2
	ck = g4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	g7 = *(*int32)(unsafe.Add(a, uint32(au)))
	g8 = g6 - g7
	*(*int32)(unsafe.Add(a, uint32(as))) = g8 - ck
	cl = 4
	g9 = *(*int32)(unsafe.Add(a, uint32(at+cl)))
	ha = *(*int32)(unsafe.Add(a, uint32(au+cl)))
	hb = g9 - ha
	hc = base.B2i32(uint32(g6) < uint32(g7)) | base.B2i32(uint32(g8) < uint32(ck))
	*(*int32)(unsafe.Add(a, uint32(as+cl))) = hb - hc
	cm = base.B2i32(uint32(g9) < uint32(ha)) | base.B2i32(uint32(hb) < uint32(hc))
	cn = 8
	hd = as + cn
	he = au + cn
	hf = at + cn
	hg = g5 - 2
	if hg != 0 {
		as = hd
		at = hf
		au = he
		g5 = hg
		ck = cm
		goto a6
	}
	if c&1 == 0 {
		hn = cm
		goto a4
	}
	hh = hd
	hi = hf
	hj = he
	co = cm
	goto a3
am:
	av = h
	aw = l0
	ax = s
	hq = e & -2
	hr = hp
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ax)))
	jt = *(*int32)(unsafe.Add(a, uint32(aw)))
	cp = hs + jt
	ht = hr + cp
	*(*int32)(unsafe.Add(a, uint32(av))) = ht
	cq = 4
	hu = *(*int32)(unsafe.Add(a, uint32(ax+cq)))
	ju = *(*int32)(unsafe.Add(a, uint32(aw+cq)))
	cr = hu + ju
	hv = cr + (base.B2i32(uint32(cp) < uint32(hs)) | base.B2i32(uint32(ht) < uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(av+cq))) = hv
	cs = base.B2i32(uint32(cr) < uint32(hu)) | base.B2i32(uint32(hv) < uint32(cr))
	ct = 8
	hw = av + ct
	hx = ax + ct
	hy = aw + ct
	hz = hq - 2
	if hz != 0 {
		av = hw
		aw = hy
		ax = hx
		hq = hz
		hr = cs
		goto a7
	}
	if e&1 == 0 {
		cv = cs
		goto ao
	}
	hA = hw
	hB = hy
	hC = hx
	hD = cs
	goto an
ap:
	cw = 1
	if C <= cw {
		goto a8
	}
	hJ = C
a9:
	ay = l4<<2 + l0 + 12
	cx = 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ == cx {
		t = cw
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ay+(0-c<<3)-8)))
	hK = 1
	hL = jw + hK
	*(*int32)(unsafe.Add(a, uint32(ay))) = hL
	hM = ay + 4
	cy = cx + hK
	if hL == 0 {
		ay = hM
		cx = cy
		goto ba
	}
	if C <= cy {
		goto bb
	}
	hN = 0
	az = hM
	hO = C
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(hN-c<<3+az-8)))
	*(*int32)(unsafe.Add(a, uint32(az))) = jx
	hP = hO - 1
	if cy != hP {
		az = az + 4
		hO = hP
		goto bc
	}
	t = hN
	goto b
a8:
	hJ = cw
	goto a9
bb:
	t = 0
	goto b
aq:
	t = 0
	goto b
bd:
	t = 0
	goto b
ar:
	hT = 0
	D = l0 + l4<<2
	cA = hT
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = 12
	hV = D + (hT - c<<3)
	hW = 4
	jP = *(*int64)(unsafe.Add(a, uint32(hV+hW)))
	*(*int64)(unsafe.Add(a, uint32(D+hU))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(hV+hU)))
	*(*int64)(unsafe.Add(a, uint32(D+20))) = jQ
	hX = cA + hW
	if hR&-4 != hX {
		D = D + 16
		cA = hX
		goto be
	}
	if hS == 0 {
		goto bd
	}
	hY = cA + 5
	goto as
au:
	h5 = x - 4
	h6 = x - 8
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = cD | int32(uint32(h7)>>(uint(aB)%32))
	h8 = h6
	cF = h7 << (uint(y) % 32)
	cG = h5
	h9 = c - 2
	goto av
ax:
	aE = h
	aF = h
	aG = l3
	im = c & -2
	cJ = il
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(aF)))
	io = *(*int32)(unsafe.Add(a, uint32(aG)))
	ip = in - io
	*(*int32)(unsafe.Add(a, uint32(aE))) = ip - cJ
	cK = 4
	iq = *(*int32)(unsafe.Add(a, uint32(aF+cK)))
	ir = *(*int32)(unsafe.Add(a, uint32(aG+cK)))
	is = iq - ir
	it = base.B2i32(uint32(in) < uint32(io)) | base.B2i32(uint32(ip) < uint32(cJ))
	*(*int32)(unsafe.Add(a, uint32(aE+cK))) = is - it
	cL = base.B2i32(uint32(iq) < uint32(ir)) | base.B2i32(uint32(is) < uint32(it))
	cM = 8
	iu = aE + cM
	iv = aG + cM
	iw = aF + cM
	ix = im - 2
	if ix != 0 {
		aE = iu
		aF = iw
		aG = iv
		im = ix
		cJ = cL
		goto bf
	}
	if c&1 == 0 {
		iE = cL
		goto az
	}
	iy = iu
	iz = iw
	iA = iv
	cN = cL
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn16568(m, l5, n, E, i, E, iG)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC == 0 {
		goto aB
	}
a:
	m.StepsLeft = b
	return
aC:
	m.StepsLeft = b - 1
	Fn16568(m, iH, f, p, h, p, iJ)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	jG = Fn16566(m, l0+q<<2, k, d, s, e)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto l
aF:
	m.StepsLeft = b - 1
	Fn16568(m, iK, k, d, s, d, iM)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto l
aH:
	m.StepsLeft = b - 1
	Fn16560(m, l0, l1, c, l3, c, cO)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto aJ
aG:
	m.StepsLeft = b - 1
	Fn16568(m, bF, g, p, l0, p, cO)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = iP
	goto aI
}
func Fn16563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, bK, c, bL, f, au, bM, bN, bO, A, bP, i, q, g int32
	var e, fD, bQ, d, av, j, h, fE, fF, fG, fH, fI, r, B, bR, aw int32
	var bS, bT, bU, ax, ay, bV, bW, bX, bY, az, aA, bZ, b0, C, b1, D int32
	var b2, b3, b4, b5, b6, b7, b8, b9, aB, aC, ca, cb, cc, E, F, G int32
	var cd, ce, cf, fJ, aD, cg, aE, ch, fK, aF, ci, aG, aH, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, fL, aI, cs, ct, k, H, s, cu, cv, aJ int32
	var aK, cw, cx, cy, cz, aL, aM, cA, cB, I, cC, J, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, aN, aO, cL, cM, cN, K, L, N, cO, cP, cQ, fM int32
	var aP, cR, aQ, cS, fN, aR, cT, aS, aT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, fO, aU, c3, c4, l, O, t, c5, c6, aV, aW, c7, c8, c9 int32
	var da, aX, aY, db, dc, P, dd, Q, de, df, dg, dh, di, dj, dk, dl int32
	var aZ, a0, dm, u, dn, R, S, T, do, dp, dq, fP, a1, dr, a2, ds int32
	var fQ, a3, dt, a4, a5, du, dv, dw, dx, dy, dz, dA, dB, dC, fR, a6 int32
	var dD, dE, dF, U, dG, dH, fS, dI, V, v, W, dJ, a7, dK, dL, dM int32
	var a8, a9, dN, dO, dP, dQ, ba, bb, dR, dS, X, dT, Y, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, bc, bd, d2, d3, Z, aa, ab, d4, d5, d6, fT int32
	var be, d7, bf, d8, fU, bg, d9, bh, bi, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, fV, bj, ej, ek, n, ac, w, el, em, bk, bl, en, eo, ep int32
	var eq, bm, bn, er, es, ad, et, ae, eu, ev, ew, ex, ey, ez, eA, eB int32
	var bo, bp, eC, eD, af, ag, ah, eE, eF, eG, fW, bq, eH, br, eI, fX int32
	var bs, eJ, bt, bu, eK, eL, eM, eN, eO, eP, eQ, eR, eS, fY, bv, eT int32
	var eU, o, ai, x, eV, eW, bw, bx, eX, eY, eZ, e0, by, bz, e1, e2 int32
	var aj, e3, ak, e4, e5, e6, e7, e8, e9, fa, fb, bA, bB, y, fc, al int32
	var am, an, fd, fe, ff, fZ, bC, fg, bD, fh, f0, bE, fi, bF, bG, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, f1, bH, fs, ft, fu, fv, ao, fw int32
	var fx, f2, fy, ap, fz, fA, f3, f4, f5, f6, bI, bJ, aq, fB, f7, f8 int32
	var z, f9, ga, gb, gc, gd, ge, gf, gg, gh, fC, gi, gj, ar int32
	_ = gg
	p = 0
	as = 3
	at = l2 + as
	bK = 2
	c = at >> (uint(bK) % 32)
	bL = 1
	f = c + bL
	au = c << (uint(bL) % 32)
	bM = c << (uint(as) % 32)
	bN = 4
	bO = l5 + bM + bN
	A = at & -4
	bP = l0 + A
	i = bP + bN
	q = c * as
	g = l2 - q
	e = l5 + c<<5 + 20
	m.StepsLeft = b - 1
	fD = Fn16561(m, l0, i, l1, c, g, e)
	a = m.M
	b = m.StepsLeft
	bQ = 8
	d = l0 + A<<(uint(bK)%32) + bQ
	av = l0 + bM
	j = av + bQ
	h = l4 - q
	m.StepsLeft = b - 1
	fE = Fn16561(m, d, j, l3, c, h, e)
	a = m.M
	b = m.StepsLeft
	if c <= 98 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn16560(m, l5, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16560(m, bO, i, f, j, f, e)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
m:
	r = 1
	B = 31
	bR = c << 2
	aw = l0 + bR
	bS = l1 + bR
	bT = bS - 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ax = bU << (uint(r) % 32)
	ay = c - r
	if ay == 0 {
		aB = ax
		aC = aw
		goto e
	}
	if ay&1 != 0 {
		goto n
	}
	bY = bT
	az = ax
	aA = aw
	bZ = ay
o:
	if c == 2 {
		aB = az
		aC = aA
		goto e
	}
	b0 = 8
	C = bY - b0
	b1 = az
	D = aA - b0
	b2 = bZ
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(C+b3)))
	*(*int32)(unsafe.Add(a, uint32(D+b3))) = b1 | int32(uint32(b4)>>(uint(B)%32))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b4<<(uint(r)%32) | int32(uint32(b5)>>(uint(B)%32))
	b6 = 8
	b7 = D - b6
	b8 = b5 << (uint(r) % 32)
	b9 = b2 - 2
	if b9 != 0 {
		C = C - b6
		b1 = b8
		D = b7
		b2 = b9
		goto p
	}
	aB = b8
	aC = b7 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(aC-4))) = aB
	ca = c << 2
	cb = l1 + ca
	cc = 0
	if c != 1 {
		goto q
	}
	cn = l0
	co = l0
	cp = cb
	cq = cc
r:
	cr = *(*int32)(unsafe.Add(a, uint32(cp)))
	fL = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = cr + fL
	cs = aI + cq
	*(*int32)(unsafe.Add(a, uint32(cn))) = cs
	ct = base.B2i32(uint32(aI) < uint32(cr)) | base.B2i32(uint32(cs) < uint32(aI))
s:
	k = 1
	H = 31
	s = l0 + c<<2
	cu = s - 4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aJ = cv << (uint(k) % 32)
	aK = c - k
	if aK == 0 {
		aN = aJ
		aO = s
		goto f
	}
	if aK&1 != 0 {
		goto t
	}
	cz = cu
	aL = aJ
	aM = s
	cA = aK
u:
	if c == 2 {
		aN = aL
		aO = aM
		goto f
	}
	cB = 8
	I = cz - cB
	cC = aL
	J = aM - cB
	cD = cA
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = *(*int32)(unsafe.Add(a, uint32(I+cE)))
	*(*int32)(unsafe.Add(a, uint32(J+cE))) = cC | int32(uint32(cF)>>(uint(H)%32))
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cF<<(uint(k)%32) | int32(uint32(cG)>>(uint(H)%32))
	cH = 8
	cI = J - cH
	cJ = cG << (uint(k) % 32)
	cK = cD - 2
	if cK != 0 {
		I = I - cH
		cC = cJ
		J = cI
		cD = cK
		goto v
	}
	aN = cJ
	aO = cI + 8
f:
	*(*int32)(unsafe.Add(a, uint32(aO-4))) = aN
	cL = au << 2
	cM = l1 + cL
	cN = 0
	if c != 1 {
		goto w
	}
	cY = l0
	cZ = l0
	c0 = cM
	c1 = cN
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	fO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aU = c2 + fO
	c3 = aU + c1
	*(*int32)(unsafe.Add(a, uint32(cY))) = c3
	c4 = base.B2i32(uint32(aU) < uint32(c2)) | base.B2i32(uint32(c3) < uint32(aU))
y:
	l = 1
	O = 31
	t = l0 + c<<2
	c5 = t - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aV = c6 << (uint(l) % 32)
	aW = c - l
	if aW == 0 {
		aZ = aV
		a0 = t
		goto g
	}
	if aW&1 != 0 {
		goto z
	}
	da = c5
	aX = aV
	aY = t
	db = aW
A:
	if c == 2 {
		aZ = aX
		a0 = aY
		goto g
	}
	dc = 8
	P = da - dc
	dd = aX
	Q = aY - dc
	de = db
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 4
	dg = *(*int32)(unsafe.Add(a, uint32(P+df)))
	*(*int32)(unsafe.Add(a, uint32(Q+df))) = dd | int32(uint32(dg)>>(uint(O)%32))
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg<<(uint(l)%32) | int32(uint32(dh)>>(uint(O)%32))
	di = 8
	dj = Q - di
	dk = dh << (uint(l) % 32)
	dl = de - 2
	if dl != 0 {
		P = P - di
		dd = dk
		Q = dj
		de = dl
		goto B
	}
	aZ = dk
	a0 = dj + 8
g:
	*(*int32)(unsafe.Add(a, uint32(a0-4))) = aZ
	dm = q << 2
	u = l1 + dm
	if g == 0 {
		V = p
		goto b
	}
	dn = 0
	if g != 1 {
		goto C
	}
	dy = l0
	dz = l0
	dA = u
	dB = dn
D:
	dC = *(*int32)(unsafe.Add(a, uint32(dA)))
	fR = *(*int32)(unsafe.Add(a, uint32(dz)))
	a6 = dC + fR
	dD = a6 + dB
	*(*int32)(unsafe.Add(a, uint32(dy))) = dD
	dE = base.B2i32(uint32(a6) < uint32(dC)) | base.B2i32(uint32(dD) < uint32(a6))
E:
	if dE == 0 {
		V = p
		goto b
	}
	if c < g {
		goto F
	}
	dF = c
G:
	U = l0 + (l2<<2 - c*12)
	dG = dF + q - l2 + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = dG - 1
	if dH == 0 {
		V = 1
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	dI = fS + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = dI
	if dI == 0 {
		U = U + 4
		dG = dH
		goto H
	}
	V = 0
b:
	*(*int32)(unsafe.Add(a, uint32(bP))) = V + (((int32(uint32(bU)>>(uint(B)%32))+ct)<<(uint(k)%32)+int32(uint32(cv)>>(uint(H)%32))+c4)<<(uint(l)%32) + int32(uint32(c6)>>(uint(O)%32)))
	v = 1
	W = 31
	dJ = c << 2
	a7 = d + dJ
	dK = l3 + dJ
	dL = dK - 4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	a8 = dM << (uint(v) % 32)
	a9 = c - v
	if a9 == 0 {
		bc = a8
		bd = a7
		goto h
	}
	if a9&1 != 0 {
		goto I
	}
	dQ = dL
	ba = a8
	bb = a7
	dR = a9
J:
	if c == 2 {
		bc = ba
		bd = bb
		goto h
	}
	dS = 8
	X = dQ - dS
	dT = ba
	Y = bb - dS
	dU = dR
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 4
	dW = *(*int32)(unsafe.Add(a, uint32(X+dV)))
	*(*int32)(unsafe.Add(a, uint32(Y+dV))) = dT | int32(uint32(dW)>>(uint(W)%32))
	dX = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dW<<(uint(v)%32) | int32(uint32(dX)>>(uint(W)%32))
	dY = 8
	dZ = Y - dY
	d0 = dX << (uint(v) % 32)
	d1 = dU - 2
	if d1 != 0 {
		X = X - dY
		dT = d0
		Y = dZ
		dU = d1
		goto K
	}
	bc = d0
	bd = dZ + 8
h:
	*(*int32)(unsafe.Add(a, uint32(bd-4))) = bc
	d2 = l3 + ca
	d3 = 0
	if c != 1 {
		goto L
	}
	ee = d
	ef = d
	eg = d2
	eh = d3
M:
	ei = *(*int32)(unsafe.Add(a, uint32(eg)))
	fV = *(*int32)(unsafe.Add(a, uint32(ef)))
	bj = ei + fV
	ej = bj + eh
	*(*int32)(unsafe.Add(a, uint32(ee))) = ej
	ek = base.B2i32(uint32(bj) < uint32(ei)) | base.B2i32(uint32(ej) < uint32(bj))
N:
	n = 1
	ac = 31
	w = d + c<<2
	el = w - 4
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bk = em << (uint(n) % 32)
	bl = c - n
	if bl == 0 {
		bo = bk
		bp = w
		goto i
	}
	if bl&1 != 0 {
		goto O
	}
	eq = el
	bm = bk
	bn = w
	er = bl
P:
	if c == 2 {
		bo = bm
		bp = bn
		goto i
	}
	es = 8
	ad = eq - es
	et = bm
	ae = bn - es
	eu = er
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 4
	ew = *(*int32)(unsafe.Add(a, uint32(ad+ev)))
	*(*int32)(unsafe.Add(a, uint32(ae+ev))) = et | int32(uint32(ew)>>(uint(ac)%32))
	ex = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew<<(uint(n)%32) | int32(uint32(ex)>>(uint(ac)%32))
	ey = 8
	ez = ae - ey
	eA = ex << (uint(n) % 32)
	eB = eu - 2
	if eB != 0 {
		ad = ad - ey
		et = eA
		ae = ez
		eu = eB
		goto Q
	}
	bo = eA
	bp = ez + 8
i:
	*(*int32)(unsafe.Add(a, uint32(bp-4))) = bo
	eC = l3 + cL
	eD = 0
	if c != 1 {
		goto R
	}
	eO = d
	eP = d
	eQ = eC
	eR = eD
S:
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	fY = *(*int32)(unsafe.Add(a, uint32(eP)))
	bv = eS + fY
	eT = bv + eR
	*(*int32)(unsafe.Add(a, uint32(eO))) = eT
	eU = base.B2i32(uint32(bv) < uint32(eS)) | base.B2i32(uint32(eT) < uint32(bv))
T:
	o = 1
	ai = 31
	x = d + c<<2
	eV = x - 4
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bw = eW << (uint(o) % 32)
	bx = c - o
	if bx == 0 {
		bA = bw
		bB = x
		goto j
	}
	if bx&1 != 0 {
		goto U
	}
	e0 = eV
	by = bw
	bz = x
	e1 = bx
V:
	if c == 2 {
		bA = by
		bB = bz
		goto j
	}
	e2 = 8
	aj = e0 - e2
	e3 = by
	ak = bz - e2
	e4 = e1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 4
	e6 = *(*int32)(unsafe.Add(a, uint32(aj+e5)))
	*(*int32)(unsafe.Add(a, uint32(ak+e5))) = e3 | int32(uint32(e6)>>(uint(ai)%32))
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e6<<(uint(o)%32) | int32(uint32(e7)>>(uint(ai)%32))
	e8 = 8
	e9 = ak - e8
	fa = e7 << (uint(o) % 32)
	fb = e4 - 2
	if fb != 0 {
		aj = aj - e8
		e3 = fa
		ak = e9
		e4 = fb
		goto W
	}
	bA = fa
	bB = e9 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bB-4))) = bA
	y = l3 + dm
	if h == 0 {
		ap = p
		goto c
	}
	fc = 0
	if h != 1 {
		goto X
	}
	fn = d
	fo = d
	fp = y
	fq = fc
Y:
	fr = *(*int32)(unsafe.Add(a, uint32(fp)))
	f1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	bH = fr + f1
	fs = bH + fq
	*(*int32)(unsafe.Add(a, uint32(fn))) = fs
	ft = base.B2i32(uint32(bH) < uint32(fr)) | base.B2i32(uint32(fs) < uint32(bH))
Z:
	if ft == 0 {
		ap = p
		goto c
	}
	fu = 2
	if c < h {
		goto aa
	}
	fv = c
ab:
	ao = at<<(uint(fu)%32)&-16 + l4<<(uint(fu)%32) - c*12 + l0 + 8
	fw = fv + q - l4 + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = fw - 1
	if fx == 0 {
		goto ad
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fy = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fy
	if fy == 0 {
		ao = ao + 4
		fw = fx
		goto ac
	}
	ap = p
c:
	fz = 2
	*(*int32)(unsafe.Add(a, uint32(d+c<<(uint(fz)%32)))) = ((int32(uint32(dM)>>(uint(W)%32))+ek)<<(uint(n)%32)+int32(uint32(em)>>(uint(ac)%32))+eU)<<(uint(o)%32) + int32(uint32(eW)>>(uint(ai)%32)) + ap
	fA = l5 + A<<(uint(fz)%32) + 8
	if c <= 98 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn16560(m, fA, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
af:
	m.StepsLeft = b - 1
	f5 = Fn16557(m, l0, i, l1, c, g, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f6 = Fn16557(m, d, j, l3, c, h, e)
	a = m.M
	b = m.StepsLeft
	bI = c * 6
	bJ = 2
	aq = l5 + bI<<(uint(bJ)%32) + 12
	*(*int32)(unsafe.Add(a, uint32(aq+au<<(uint(bJ)%32)))) = 0
	fB = c << (uint(bJ) % 32)
	f7 = *(*int32)(unsafe.Add(a, uint32(i+fB)))
	f8 = *(*int32)(unsafe.Add(a, uint32(fB+j)))
	z = f7 | f8 + c
	if uint32(z) <= 99 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn16560(m, aq, i, z, j, z, e)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
ah:
	if c <= 98 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn16560(m, av, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if c == 99 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn16560(m, l0, l1, c, l3, c, e)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
k:
	if l4 < l2 {
		goto ak
	}
	fC = l0 + bI<<2
	if g <= 99 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn16560(m, fC, u, g, y, g, e)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
d:
	ar = 2
	m.StepsLeft = b - 1
	Fn16562(m, l0, c, f6&ar^(f5&ar|(fD^fE)&1), l5+au<<(uint(ar)%32)+4, aq, l5, l5+A<<(uint(ar)%32)+8, g+h, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn16568(m, l5, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16568(m, bO, i, f, j, f, e)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
n:
	bV = aw - 4
	bW = bS - 8
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ax | int32(uint32(bX)>>(uint(B)%32))
	bY = bW
	az = bX << (uint(r) % 32)
	aA = bV
	bZ = c - 2
	goto o
q:
	E = l0
	F = l0
	G = cb
	cd = c & -2
	ce = cc
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = cf + fJ
	cg = ce + aD
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	aE = 4
	ch = *(*int32)(unsafe.Add(a, uint32(G+aE)))
	fK = *(*int32)(unsafe.Add(a, uint32(F+aE)))
	aF = ch + fK
	ci = aF + (base.B2i32(uint32(aD) < uint32(cf)) | base.B2i32(uint32(cg) < uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(E+aE))) = ci
	aG = base.B2i32(uint32(aF) < uint32(ch)) | base.B2i32(uint32(ci) < uint32(aF))
	aH = 8
	cj = E + aH
	ck = G + aH
	cl = F + aH
	cm = cd - 2
	if cm != 0 {
		E = cj
		F = cl
		G = ck
		cd = cm
		ce = aG
		goto am
	}
	if c&1 == 0 {
		ct = aG
		goto s
	}
	cn = cj
	co = cl
	cp = ck
	cq = aG
	goto r
t:
	cw = s - 4
	cx = s - 8
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aJ | int32(uint32(cy)>>(uint(H)%32))
	cz = cx
	aL = cy << (uint(k) % 32)
	aM = cw
	cA = c - 2
	goto u
w:
	K = l0
	L = l0
	N = cM
	cO = c & -2
	cP = cN
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	aP = cQ + fM
	cR = cP + aP
	*(*int32)(unsafe.Add(a, uint32(K))) = cR
	aQ = 4
	cS = *(*int32)(unsafe.Add(a, uint32(N+aQ)))
	fN = *(*int32)(unsafe.Add(a, uint32(L+aQ)))
	aR = cS + fN
	cT = aR + (base.B2i32(uint32(aP) < uint32(cQ)) | base.B2i32(uint32(cR) < uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K+aQ))) = cT
	aS = base.B2i32(uint32(aR) < uint32(cS)) | base.B2i32(uint32(cT) < uint32(aR))
	aT = 8
	cU = K + aT
	cV = N + aT
	cW = L + aT
	cX = cO - 2
	if cX != 0 {
		K = cU
		L = cW
		N = cV
		cO = cX
		cP = aS
		goto an
	}
	if c&1 == 0 {
		c4 = aS
		goto y
	}
	cY = cU
	cZ = cW
	c0 = cV
	c1 = aS
	goto x
z:
	c7 = t - 4
	c8 = t - 8
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV | int32(uint32(c9)>>(uint(O)%32))
	da = c8
	aX = c9 << (uint(l) % 32)
	aY = c7
	db = c - 2
	goto A
C:
	R = l0
	S = l0
	T = u
	do = g & -2
	dp = dn
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	fP = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = dq + fP
	dr = dp + a1
	*(*int32)(unsafe.Add(a, uint32(R))) = dr
	a2 = 4
	ds = *(*int32)(unsafe.Add(a, uint32(T+a2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(S+a2)))
	a3 = ds + fQ
	dt = a3 + (base.B2i32(uint32(a1) < uint32(dq)) | base.B2i32(uint32(dr) < uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(R+a2))) = dt
	a4 = base.B2i32(uint32(a3) < uint32(ds)) | base.B2i32(uint32(dt) < uint32(a3))
	a5 = 8
	du = R + a5
	dv = T + a5
	dw = S + a5
	dx = do - 2
	if dx != 0 {
		R = du
		S = dw
		T = dv
		do = dx
		dp = a4
		goto ao
	}
	if g&1 == 0 {
		dE = a4
		goto E
	}
	dy = du
	dz = dw
	dA = dv
	dB = a4
	goto D
F:
	dF = g
	goto G
I:
	dN = a7 - 4
	dO = dK - 8
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = a8 | int32(uint32(dP)>>(uint(W)%32))
	dQ = dO
	ba = dP << (uint(v) % 32)
	bb = dN
	dR = c - 2
	goto J
L:
	Z = d
	aa = d
	ab = d2
	d4 = c & -2
	d5 = d3
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	be = d6 + fT
	d7 = d5 + be
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7
	bf = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(ab+bf)))
	fU = *(*int32)(unsafe.Add(a, uint32(aa+bf)))
	bg = d8 + fU
	d9 = bg + (base.B2i32(uint32(be) < uint32(d6)) | base.B2i32(uint32(d7) < uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Z+bf))) = d9
	bh = base.B2i32(uint32(bg) < uint32(d8)) | base.B2i32(uint32(d9) < uint32(bg))
	bi = 8
	ea = Z + bi
	eb = ab + bi
	ec = aa + bi
	ed = d4 - 2
	if ed != 0 {
		Z = ea
		aa = ec
		ab = eb
		d4 = ed
		d5 = bh
		goto ap
	}
	if c&1 == 0 {
		ek = bh
		goto N
	}
	ee = ea
	ef = ec
	eg = eb
	eh = bh
	goto M
O:
	en = w - 4
	eo = w - 8
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bk | int32(uint32(ep)>>(uint(ac)%32))
	eq = eo
	bm = ep << (uint(n) % 32)
	bn = en
	er = c - 2
	goto P
R:
	af = d
	ag = d
	ah = eC
	eE = c & -2
	eF = eD
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	fW = *(*int32)(unsafe.Add(a, uint32(ag)))
	bq = eG + fW
	eH = eF + bq
	*(*int32)(unsafe.Add(a, uint32(af))) = eH
	br = 4
	eI = *(*int32)(unsafe.Add(a, uint32(ah+br)))
	fX = *(*int32)(unsafe.Add(a, uint32(ag+br)))
	bs = eI + fX
	eJ = bs + (base.B2i32(uint32(bq) < uint32(eG)) | base.B2i32(uint32(eH) < uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(af+br))) = eJ
	bt = base.B2i32(uint32(bs) < uint32(eI)) | base.B2i32(uint32(eJ) < uint32(bs))
	bu = 8
	eK = af + bu
	eL = ah + bu
	eM = ag + bu
	eN = eE - 2
	if eN != 0 {
		af = eK
		ag = eM
		ah = eL
		eE = eN
		eF = bt
		goto aq
	}
	if c&1 == 0 {
		eU = bt
		goto T
	}
	eO = eK
	eP = eM
	eQ = eL
	eR = bt
	goto S
U:
	eX = x - 4
	eY = x - 8
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bw | int32(uint32(eZ)>>(uint(ai)%32))
	e0 = eY
	by = eZ << (uint(o) % 32)
	bz = eX
	e1 = c - 2
	goto V
X:
	al = d
	am = d
	an = y
	fd = h & -2
	fe = fc
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	fZ = *(*int32)(unsafe.Add(a, uint32(am)))
	bC = ff + fZ
	fg = fe + bC
	*(*int32)(unsafe.Add(a, uint32(al))) = fg
	bD = 4
	fh = *(*int32)(unsafe.Add(a, uint32(an+bD)))
	f0 = *(*int32)(unsafe.Add(a, uint32(am+bD)))
	bE = fh + f0
	fi = bE + (base.B2i32(uint32(bC) < uint32(ff)) | base.B2i32(uint32(fg) < uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(al+bD))) = fi
	bF = base.B2i32(uint32(bE) < uint32(fh)) | base.B2i32(uint32(fi) < uint32(bE))
	bG = 8
	fj = al + bG
	fk = an + bG
	fl = am + bG
	fm = fd - 2
	if fm != 0 {
		al = fj
		am = fl
		an = fk
		fd = fm
		fe = bF
		goto ar
	}
	if h&1 == 0 {
		ft = bF
		goto Z
	}
	fn = fj
	fo = fl
	fp = fk
	fq = bF
	goto Y
aa:
	fv = h
	goto ab
ad:
	ap = 1
	goto c
ae:
	m.StepsLeft = b - 1
	Fn16568(m, fA, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn16568(m, aq, i, z, j, z, e)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn16568(m, av, l0, f, d, f, e)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16568(m, l0, l1, c, l3, c, e)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto k
aj:
	m.StepsLeft = b - 1
	Fn16568(m, l0, l1, c, l3, c, e)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto k
ak:
	m.StepsLeft = b - 1
	gg = Fn16566(m, l0+bI<<2, u, g, y, h)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto d
al:
	m.StepsLeft = b - 1
	Fn16568(m, fC, u, g, y, g, e)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var Q, G, H, au, R, S, T, U, V, l, n, I, av, W, X, aw int32
	var u, o, v, r, w, s, Y, b, h, i, j, k, t, p, Z, g int32
	var d, J, ax, e, f, ay, c, aa, az, aA, ab, aB, aC, x, aD, aE int32
	var aF, aG, K, q, ac, aH, aI, aJ, ad, ae, aK, aL, L, af, aM, aN int32
	var y, aO, aP, aQ, aR, z, M, ag, ah, aS, aT, ai, aU, aj, aV, A int32
	var N, ak, aW, aX, B, aY, aZ, a0, a1, C, al, O, a2, a3, am, a4 int32
	var a5, P, an, a6, a7, D, a8, a9, ba, bb, ao, bc, bd, E, ap, be int32
	var bf, bg, F, bh, bi, aq, bj, bk, bl, bm, bn, bo, bp, bq, ar, as int32
	var br, bs, at, bt, bu int32
	_, _, _ = av, br, bt
	Q = l2 * 17
	if Q < l4*18 {
		goto l
	}
	T = 7
	if l2*90 < l4*119 {
		goto m
	}
	U = 5
	if l2*85 < l4*126 {
		l = T
		n = U
		goto d
	}
	if l2*18 < l4*34 {
		goto n
	}
	if Q < l4*36 {
		goto o
	}
	V = 9
p:
	l = V
	n = 4
d:
	I = 1
	av = base.B2i32(l2*n < l4*l)
	if l2*n < l4*l {
		goto q
	}
	W = l2
r:
	if l2*n < l4*l {
		goto s
	}
	X = l
t:
	aw = base.I32_div_u_s(W-1, X)
	u = 1
	o = aw + u
	v = n - u
	r = l4 - o*v
	w = l - u
	s = l2 - o*w
	Y = 0
	if (l^n)&u == Y {
		b = o
		h = r
		i = s
		j = v
		k = w
		t = I
		p = Y
		goto b
	}
	if s <= 0 {
		goto u
	}
	if 0 < r {
		goto v
	}
	b = o
	h = o + r
	i = s
	j = n - 2
	k = w
	t = I
	p = 0
b:
	Z = b * 36
	g = l0 + Z + 8
	d = l0 + b*28
	J = 1
	m.StepsLeft = a - 1
	ax = Fn16542(m, g, d, k, l1, b, i, J, l0)
	a = m.StepsLeft
	e = Z + l5 + 12
	f = l0 + b<<5 + 4
	m.StepsLeft = a - 1
	ay = Fn16542(m, e, f, j, l3, b, h, J, l0)
	a = m.StepsLeft
	c = b + J
	if uint32(b) <= 98 {
		goto w
	}
	if uint32(b) <= 298 {
		goto x
	}
	x = l5 + b*40 + 16
	if uint32(b) <= 348 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, c, f, c, x)
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, l5, g, c, e, c, x)
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	K = 1
	q = b<<(uint(K)%32) | K
	ac = p + K
	m.StepsLeft = a - 1
	Fn16543(m, l5, q, l0, ax^ay, b, ac, p)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aH = Fn16544(m, g, d, k, l1, b, i, l0)
	a = m.StepsLeft
	if j == 3 {
		goto z
	}
	m.StepsLeft = a - 1
	aJ = Fn16544(m, e, f, j, l3, b, h, l0)
	a = m.StepsLeft
	ad = aJ
A:
	if uint32(b) <= 98 {
		goto B
	}
	L = l5 + b*12 + 4
	if uint32(b) <= 298 {
		goto C
	}
	y = l5 + b*40 + 16
	if uint32(b) <= 348 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, c, f, c, y)
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, L, g, c, e, c, y)
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
f:
	z = b * 3
	M = 2
	ag = l5 + z<<(uint(M)%32) + 4
	ah = 0
	m.StepsLeft = a - 1
	Fn16543(m, ag, q, l0, ad^aH, b, ah, ah)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = Fn16545(m, g, d, k, l1, b, i, M, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aT = Fn16545(m, e, f, j, l3, b, h, M, l0)
	a = m.StepsLeft
	if uint32(b) <= 98 {
		goto E
	}
	A = b * 24
	N = l5 + A + 8
	if uint32(b) <= 298 {
		goto F
	}
	B = l5 + b*40 + 16
	if uint32(b) <= 348 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, c, f, c, B)
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, N, g, c, e, c, B)
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	C = A
g:
	al = l5 + C + 8
	O = 2
	m.StepsLeft = a - 1
	Fn16543(m, al, q, l0, aS^aT, b, O, 4)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn16542(m, g, d, k, l1, b, i, O, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a3 = Fn16542(m, e, f, j, l3, b, h, O, l0)
	a = m.StepsLeft
	if uint32(b) <= 98 {
		goto H
	}
	P = l0 + z<<2
	if uint32(b) <= 298 {
		goto I
	}
	D = l5 + b*40 + 16
	if uint32(b) <= 348 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, c, f, c, D)
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, P, g, c, e, c, D)
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
h:
	ao = 1
	m.StepsLeft = a - 1
	Fn16543(m, l0+z<<2, q, l0, a2^a3, b, ac<<(uint(ao)%32), p<<(uint(ao)%32))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bc = Fn16546(m, g, d, k, l1, b, i, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bd = Fn16546(m, e, f, j, l3, b, h, l0)
	a = m.StepsLeft
	E = bc ^ bd
	if uint32(b) <= 98 {
		goto K
	}
	if 299 <= uint32(b) {
		goto L
	}
	aq = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, c, f, c, aq)
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, d, g, c, e, c, aq)
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, q, l0, E, b, 1, 2)
	a = m.StepsLeft
	if b != 99 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn16568(m, l0, l1, b, l3, b, e)
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	if t != 0 {
		goto i
	}
	ar = l0 + b*44
	if h < i {
		goto M
	}
	at = 2
	m.StepsLeft = a - 1
	bt = Fn16566(m, ar, l3+b*j<<(uint(at)%32), h, l1+b*k<<(uint(at)%32), i)
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	m.StepsLeft = a - 1
	Fn16549(m, l0, al, ag, l5, b, h+i, p, e)
	a = m.StepsLeft
	m.StepsLeft = a
	return
l:
	G = 1
	H = 5
	au = base.I32_div_u_s(l2-G, int32(6))
	R = au + G
	S = R * H
	b = R
	h = l4 - S
	i = l2 - S
	j = H
	k = H
	t = G
	p = 0
	goto b
m:
	l = T
	n = 6
	goto d
n:
	l = 8
	n = U
	goto d
o:
	V = 8
	goto p
q:
	W = l4
	goto r
s:
	X = n
	goto t
u:
	b = o
	h = r
	i = o + s
	j = v
	k = l - 2
	t = I
	p = 0
	goto b
v:
	b = o
	h = r
	i = s
	j = v
	k = w
	t = 0
	p = 1
	goto b
w:
	aa = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, c, f, c, aa)
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l5, g, c, e, c, aa)
	a = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
x:
	ab = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, c, f, c, ab)
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, l5, g, c, e, c, ab)
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
y:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, c, f, c, x)
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, l5, g, c, e, c, x)
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
z:
	m.StepsLeft = a - 1
	aI = Fn16557(m, e, f, l3, b, h, l0)
	a = m.StepsLeft
	ad = aI
	goto A
B:
	ae = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, c, f, c, ae)
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l5+b*12+4, g, c, e, c, ae)
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
C:
	af = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, c, f, c, af)
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, L, g, c, e, c, af)
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
D:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, c, f, c, y)
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, L, g, c, e, c, y)
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
E:
	ai = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, c, f, c, ai)
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aj = b * 24
	m.StepsLeft = a - 1
	Fn16568(m, l5+aj+8, g, c, e, c, ai)
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	C = aj
	goto g
F:
	ak = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, c, f, c, ak)
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, N, g, c, e, c, ak)
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	C = A
	goto g
G:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, c, f, c, B)
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, N, g, c, e, c, B)
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	C = A
	goto g
H:
	am = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, c, f, c, am)
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l0+z<<2, g, c, e, c, am)
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
I:
	an = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, c, f, c, an)
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, P, g, c, e, c, an)
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto h
J:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, c, f, c, D)
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, P, g, c, e, c, D)
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto h
K:
	ap = l5 + b*40 + 16
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, c, f, c, ap)
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, d, g, c, e, c, ap)
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, q, l0, E, b, 1, 2)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16568(m, l0, l1, b, l3, b, e)
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = a - 1
	Fn16560(m, l0, l1, b, l3, b, e)
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
N:
	m.StepsLeft = a - 1
	Fn16564(m, l0, l1, b, l3, b, e)
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = a - 1
	Fn16563(m, l0, l1, b, l3, b, e)
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
O:
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, c, f, c, F)
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, d, g, c, e, c, F)
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, q, l0, E, b, 1, 2)
	a = m.StepsLeft
	if b != 349 {
		goto N
	}
	goto k
L:
	F = l5 + b*40 + 16
	if 348 < uint32(b) {
		goto O
	}
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, c, f, c, F)
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, d, g, c, e, c, F)
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, q, l0, E, b, 1, 2)
	a = m.StepsLeft
	if b != 299 {
		goto k
	}
	goto j
M:
	as = 2
	m.StepsLeft = a - 1
	br = Fn16566(m, ar, l1+b*k<<(uint(as)%32), i, l3+b*j<<(uint(as)%32), h)
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn16565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var N, O, P, Q, aa, ab, ac, ad, ae, af, ag, n, o, R, aV, ah int32
	var ai, aW, v, q, w, s, x, t, aj, c, i, j, k, l, u, p int32
	var h, ak, al, f, d, am, aX, S, an, e, g, aY, b, ao, aZ, a0 int32
	var ap, a1, a2, y, a3, a4, a5, a6, T, aq, U, ar, as, at, a7, a8 int32
	var au, r, av, a9, ba, V, aw, bb, bc, z, bd, be, bf, bg, A, ax int32
	var ay, bh, bi, az, bj, aA, bk, B, W, aB, bl, bm, C, bn, bo, bp int32
	var bq, D, aC, aD, br, bs, aE, bt, aF, bu, E, X, aG, bv, bw, F int32
	var bx, by, bz, bA, G, aH, aI, bB, bC, aJ, bD, bE, Y, aK, bF, bG int32
	var H, bH, bI, bJ, bK, bL, bM, aL, bN, aM, bO, I, Z, aN, bP, bQ int32
	var J, bR, bS, bT, bU, K, aO, aP, bV, bW, L, aQ, bX, bY, bZ, M int32
	var b0, b1, aR, b2, b3, b4, b5, b6, b7, b8, b9, aS, aT, ca, cb, aU int32
	var cc, cd int32
	_, _, _ = aV, ca, cc
	if l2 != l4 {
		goto n
	}
o:
	P = 1
	Q = 7
	aa = (l2-P)>>3 + P
	ab = aa * Q
	c = aa
	i = l4 - ab
	j = l2 - ab
	k = Q
	l = Q
	u = P
	p = 0
b:
	h = c * 13
	ak = 2
	al = h << (uint(ak) % 32)
	f = l0 + al + 8
	d = l0 + c*44
	am = 3
	m.StepsLeft = a - 1
	aX = Fn16542(m, f, d, k, l1, c, j, am, l0)
	a = m.StepsLeft
	S = c * 12
	an = S << (uint(ak) % 32)
	e = l5 + an + 16
	g = l0 + an + 4
	m.StepsLeft = a - 1
	aY = Fn16542(m, e, g, l, l3, c, i, am, l0)
	a = m.StepsLeft
	b = c + 1
	if c <= 98 {
		goto p
	}
	if uint32(c) <= 298 {
		goto q
	}
	y = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, y)
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, l5, f, b, e, b, y)
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	T = 1
	aq = c << (uint(T) % 32)
	U = 2
	ar = aq + U
	as = 3
	at = p * as
	m.StepsLeft = a - 1
	Fn16543(m, l5, ar, l0, aX^aY, c, at+as, at)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a7 = Fn16542(m, f, d, k, l1, c, j, U, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a8 = Fn16542(m, e, g, l, l3, c, i, U, l0)
	a = m.StepsLeft
	au = p + T
	r = aq | T
	if c <= 98 {
		goto s
	}
	V = l5 + S + 4
	if uint32(c) <= 298 {
		goto t
	}
	z = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, z)
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, V, f, b, e, b, z)
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	A = c * 3
	ax = l5 + A<<2 + 4
	ay = 1
	m.StepsLeft = a - 1
	Fn16543(m, ax, r, l0, a7^a8, c, au<<(uint(ay)%32), p<<(uint(ay)%32))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bh = Fn16546(m, f, d, k, l1, c, j, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bi = Fn16546(m, e, g, l, l3, c, i, l0)
	a = m.StepsLeft
	if c <= 98 {
		goto v
	}
	B = c * 24
	W = l5 + B + 8
	if uint32(c) <= 298 {
		goto w
	}
	C = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, C)
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, W, f, b, e, b, C)
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = B
g:
	aC = l5 + D + 8
	m.StepsLeft = a - 1
	Fn16543(m, aC, r, l0, bh^bi, c, 1, 2)
	a = m.StepsLeft
	aD = 3
	m.StepsLeft = a - 1
	br = Fn16545(m, f, d, k, l1, c, j, aD, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bs = Fn16545(m, e, g, l, l3, c, i, aD, l0)
	a = m.StepsLeft
	if c <= 98 {
		goto y
	}
	E = c * 36
	X = l5 + E + 12
	if uint32(c) <= 298 {
		goto z
	}
	F = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto A
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, F)
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, X, f, b, e, b, F)
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	G = E
h:
	aH = l5 + G + 12
	m.StepsLeft = a - 1
	Fn16543(m, aH, ar, l0, br^bs, c, 3, 6)
	a = m.StepsLeft
	aI = 1
	m.StepsLeft = a - 1
	bB = Fn16542(m, f, d, k, l1, c, j, aI, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bC = Fn16542(m, e, g, l, l3, c, i, aI, l0)
	a = m.StepsLeft
	if c <= 98 {
		goto B
	}
	Y = l0 + A<<2
	if uint32(c) <= 298 {
		goto C
	}
	H = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, H)
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, Y, f, b, e, b, H)
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
i:
	m.StepsLeft = a - 1
	Fn16543(m, l0+A<<2, r, l0, bB^bC, c, au, p)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bL = Fn16544(m, f, d, k, l1, c, j, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bM = Fn16544(m, e, g, l, l3, c, i, l0)
	a = m.StepsLeft
	if c <= 98 {
		goto E
	}
	I = c * 28
	Z = l0 + I
	if uint32(c) <= 298 {
		goto F
	}
	J = l5 + h<<2 + 20
	if uint32(c) <= 348 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, J)
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, Z, f, b, e, b, J)
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	K = I
j:
	aO = 0
	m.StepsLeft = a - 1
	Fn16543(m, l0+K, r, l0, bL^bM, c, aO, aO)
	a = m.StepsLeft
	aP = 2
	m.StepsLeft = a - 1
	bV = Fn16545(m, f, d, k, l1, c, j, aP, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bW = Fn16545(m, e, g, l, l3, c, i, aP, l0)
	a = m.StepsLeft
	L = bV ^ bW
	if c <= 98 {
		goto H
	}
	if 299 <= uint32(c) {
		goto I
	}
	aR = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aR)
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, d, f, b, e, b, aR)
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, r, l0, L, c, 2, 4)
	a = m.StepsLeft
	if c != 99 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn16568(m, l0, l1, c, l3, c, e)
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
c:
	if u != 0 {
		goto k
	}
	aS = l0 + c*60
	if i < j {
		goto J
	}
	aU = 2
	m.StepsLeft = a - 1
	cc = Fn16566(m, aS, l3+c*l<<(uint(aU)%32), i, l1+c*k<<(uint(aU)%32), j)
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
k:
	m.StepsLeft = a - 1
	Fn16551(m, l0, aH, aC, ax, l5, c, i+j, p, e)
	a = m.StepsLeft
	m.StepsLeft = a
	return
K:
	ac = 9
	if l2*13 < l4<<4 {
		goto L
	}
	ad = 7
	if N < O*27 {
		n = ad
		o = ac
		goto d
	}
	ae = 10
	if N < O*33 {
		n = ad
		o = ae
		goto d
	}
	if l2<<2 < l4*7 {
		goto M
	}
	af = 6
	if l2*af < l4*13 {
		goto N
	}
	ag = 5
O:
	n = ag
	o = 11
d:
	R = 1
	aV = base.B2i32(l2*n < l4*o)
	if l2*n < l4*o {
		goto P
	}
	ah = l2
Q:
	if l2*n < l4*o {
		goto R
	}
	ai = o
S:
	aW = base.I32_div_u_s(ah-1, ai)
	v = 1
	q = aW + v
	w = n - v
	s = l4 - q*w
	x = o - v
	t = l2 - q*x
	aj = 0
	if (n+o)&v == aj {
		c = q
		i = s
		j = t
		k = x
		l = w
		u = R
		p = aj
		goto b
	}
	if t <= 0 {
		goto T
	}
	if 0 < s {
		goto U
	}
	c = q
	i = q + s
	j = t
	k = x
	l = n - 2
	u = R
	p = 0
	goto b
n:
	N = l2 * 10
	O = l4 >> 1
	if O*21 <= N {
		goto K
	}
	goto o
L:
	n = 8
	o = ac
	goto d
M:
	n = 6
	o = ae
	goto d
N:
	ag = af
	goto O
P:
	ah = l4
	goto Q
R:
	ai = n
	goto S
T:
	c = q
	i = s
	j = q + t
	k = o - 2
	l = w
	u = R
	p = 0
	goto b
U:
	c = q
	i = s
	j = t
	k = x
	l = w
	u = 0
	p = 1
	goto b
p:
	ao = l5 + al + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, ao)
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l5, f, b, e, b, ao)
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
q:
	ap = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, ap)
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, l5, f, b, e, b, ap)
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, y)
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, l5, f, b, e, b, y)
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
s:
	av = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, av)
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l5+S+4, f, b, e, b, av)
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
t:
	aw = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aw)
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, V, f, b, e, b, aw)
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto f
u:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, z)
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, V, f, b, e, b, z)
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
v:
	az = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, az)
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aA = c * 24
	m.StepsLeft = a - 1
	Fn16568(m, l5+aA+8, f, b, e, b, az)
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = aA
	goto g
w:
	aB = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aB)
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, W, f, b, e, b, aB)
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = B
	goto g
x:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, C)
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, W, f, b, e, b, C)
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	D = B
	goto g
y:
	aE = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, aE)
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aF = c * 36
	m.StepsLeft = a - 1
	Fn16568(m, l5+aF+12, f, b, e, b, aE)
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	G = aF
	goto h
z:
	aG = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aG)
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, X, f, b, e, b, aG)
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	G = E
	goto h
A:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, F)
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, X, f, b, e, b, F)
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	G = E
	goto h
B:
	aJ = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, aJ)
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, l0+A<<2, f, b, e, b, aJ)
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto i
C:
	aK = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aK)
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, Y, f, b, e, b, aK)
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto i
D:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, H)
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, Y, f, b, e, b, H)
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto i
E:
	aL = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, aL)
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aM = c * 28
	m.StepsLeft = a - 1
	Fn16568(m, l0+aM, f, b, e, b, aL)
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	K = aM
	goto j
F:
	aN = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16560(m, l0, d, b, g, b, aN)
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16560(m, Z, f, b, e, b, aN)
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	K = I
	goto j
G:
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, J)
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, Z, f, b, e, b, J)
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	K = I
	goto j
H:
	aQ = l5 + h<<2 + 20
	m.StepsLeft = a - 1
	Fn16568(m, l0, d, b, g, b, aQ)
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16568(m, d, f, b, e, b, aQ)
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, r, l0, L, c, 2, 4)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16568(m, l0, l1, c, l3, c, e)
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = a - 1
	Fn16560(m, l0, l1, c, l3, c, e)
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
V:
	m.StepsLeft = a - 1
	Fn16564(m, l0, l1, c, l3, c, e)
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = a - 1
	Fn16563(m, l0, l1, c, l3, c, e)
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
W:
	m.StepsLeft = a - 1
	Fn16564(m, l0, d, b, g, b, M)
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16564(m, d, f, b, e, b, M)
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, r, l0, L, c, 2, 4)
	a = m.StepsLeft
	if c != 349 {
		goto V
	}
	goto m
I:
	M = l5 + h<<2 + 20
	if 348 < uint32(c) {
		goto W
	}
	m.StepsLeft = a - 1
	Fn16563(m, l0, d, b, g, b, M)
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16563(m, d, f, b, e, b, M)
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16543(m, d, r, l0, L, c, 2, 4)
	a = m.StepsLeft
	if c != 299 {
		goto m
	}
	goto l
J:
	aT = 2
	m.StepsLeft = a - 1
	ca = Fn16566(m, aS, l1+c*k<<(uint(aT)%32), j, l3+c*l<<(uint(aT)%32), i)
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn16566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fv, OW, j, nD, nE, OX, OY, nF, bi, fw, nG, OZ, O0, nH, nI, O1 int32
	var nJ, nK, O2, O3, nL, bj, fx, nM, O4, O5, nN, nO, nP, nQ, O6, O7 int32
	var nR, bk, fy, nS, O8, O9, nT, nU, fz, fA, bl, nV, nW, fB, fC, nX int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, fD, n7, fE, n8, aj, ak, n9 int32
	var oa, ob, Pa, oc, od, oe, of, og, fF, fG, oh, oi, bm, oj, ok, ol int32
	var om, D, bn, fH, fI, on, oo, Pb, Pc, op, bo, fJ, oq, Pd, Pe, or int32
	var os, ot, ou, bp, bq, br, ov, ow, ox, Pf, fK, oy, fL, oz, Pg, fM int32
	var oA, fN, fO, oB, oC, oD, oE, oF, oG, oH, oI, oJ, Ph, fP, oK, oL int32
	var oM, oN, bs, Pi, oO, fQ, fR, oP, oQ, fS, fT, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, fU, fV, o0, o1, o2, H, I, o3, o4, Pj, fW, Pk int32
	var o5, Pl, o6, Pm, o7, Pn, o8, Po, o9, Pp, pa, pb, pc, pd, fX, fY int32
	var pe, pf, pg, x, N, aV, ph, pi, Pq, Pr, pj, bt, fZ, pk, Ps, Pt int32
	var pl, pm, pn, po, Pu, Pv, pp, bu, f0, pq, Pw, Px, pr, ps, f1, pt int32
	var bv, bw, bx, pu, pv, pw, Py, f2, px, f3, py, Pz, f4, pz, f5, f6 int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, PA, f7, pJ, pK, pL, pM, by int32
	var PB, pN, J, f8, E, ab, PC, bz, pO, pP, f9, ga, pQ, gb, pR, pS int32
	var pT, bA, gc, gd, al, PD, pU, pV, bB, bC, bD, pW, pX, pY, PE, ge int32
	var pZ, gf, p0, PF, gg, p1, gh, gi, p2, p3, p4, p5, p6, p7, p8, p9 int32
	var qa, PG, gj, qb, qc, PH, bE, qd, qe, qf, qg, gk, bF, qh, qi, az int32
	var am, qj, qk, PI, gl, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv int32
	var bG, PJ, qw, qx, qy, qz, gm, K, bH, O, qA, PK, PL, PM, qB, bI int32
	var bJ, bK, qC, qD, qE, PN, gn, qF, gp, qG, PO, gq, qH, gr, gs, qI int32
	var qJ, qK, qL, qM, qN, qO, qP, qQ, PP, gt, qR, qS, qT, gu, gv, gw int32
	var bL, qU, gx, qV, qW, qX, qY, qZ, q0, q1, q2, gy, q3, q4, bM, gz int32
	var q5, q6, q7, bN, q8, ac, q9, ad, PQ, gA, PR, ra, PS, rb, PT, rc int32
	var PU, rd, PV, re, PW, rf, rg, rh, ri, gB, gC, gD, rj, rk, bO, PX int32
	var rl, rm, PY, PZ, P0, gE, rn, ro, gF, P1, P2, rp, d, rq, gG, gH int32
	var rr, P3, P4, F, P, P5, P6, bP, rs, rt, gI, ru, rv, gJ, rw, gK int32
	var rx, ry, rz, bQ, gL, an, bR, P7, P8, rA, rB, bS, bT, bU, rC, rD int32
	var rE, P9, gM, rF, gN, rG, Qa, gO, rH, gP, gQ, rI, rJ, rK, rL, rM int32
	var rN, rO, rP, rQ, Qb, gR, rR, rS, Qc, bV, rT, rU, rV, rW, gS, bW int32
	var rX, rY, aA, ao, rZ, r0, Qd, gT, r1, r2, r3, r4, r5, r6, r7, r8 int32
	var r9, sa, sb, bX, Qe, sc, sd, se, gU, Q, R, gV, Qf, Qg, Qh, Qi int32
	var sf, bY, bZ, b0, sg, sh, si, Qj, gW, sj, gX, sk, Qk, gY, sl, gZ int32
	var g0, sm, sn, so, sp, sq, sr, ss, st, su, Ql, g1, sv, sw, sx, g2 int32
	var g3, g4, b1, sy, g5, sz, sA, sB, sC, sD, sE, sF, sG, g6, sH, sI int32
	var b2, g7, sJ, sK, sL, b3, sM, ae, sN, af, Qm, g8, Qn, sO, Qo, sP int32
	var Qp, sQ, Qq, sR, Qr, sS, Qs, sT, sU, sV, sW, g9, ha, hb, sX, sY int32
	var b4, Qt, sZ, s0, s1, Qu, s2, s3, s4, Qv, ap, o, aB, e, s5, hc int32
	var s6, s7, s8, s9, ta, tb, tc, aC, b5, Qw, td, hd, n, aW, S, aq int32
	var b6, te, tf, tg, he, hf, th, ti, tj, tk, hg, hh, tl, tm, b7, tn int32
	var b8, to, tp, tq, tr, ts, tt, tu, tv, hi, hj, aX, tw, tx, l, aY int32
	var b9, ty, hk, tz, tA, tB, hl, hm, tC, tD, tE, tF, hn, ho, tG, tH int32
	var ca, tI, cb, tJ, tK, tL, tM, tN, tO, tP, tQ, hp, hq, tR, cc, cd int32
	var ce, tS, tT, tU, Qx, hr, tV, hs, tW, Qy, ht, tX, hu, hv, tY, tZ int32
	var t0, t1, t2, t3, t4, t5, t6, Qz, hw, t7, t8, t9, ua, ub, uc, cf int32
	var cg, ud, ue, hx, hy, hz, QA, uf, ug, hA, uh, ui, uj, uk, hB, hC int32
	var ul, QB, um, un, uo, hD, up, uq, ur, us, aD, aE, hE, QC, hF, QD int32
	var ut, QE, uu, QF, uv, uw, ux, uy, uz, hG, hH, QG, uA, uB, aF, hI int32
	var uC, uD, hJ, z, uE, ch, ci, cj, uF, uG, uH, QH, hK, uI, hL, uJ int32
	var QI, hM, uK, uL, hN, uM, uN, uO, uP, uQ, uR, uS, uT, QJ, QK, uU int32
	var hO, hP, uV, uW, uX, uY, uZ, u0, ck, cl, cm, u1, hQ, u2, u3, u4 int32
	var hR, u5, u6, u7, u8, u9, hS, va, vb, vc, vd, ve, vf, vg, vh, QL int32
	var QM, vi, vj, cn, co, cp, vk, hT, vl, vm, vn, hU, vo, vp, vq, vr int32
	var vs, hV, vt, vu, vv, vw, vx, vy, vz, vA, QN, QO, vB, vC, QP, vD int32
	var vE, cq, cr, cs, vF, vG, vH, QQ, hW, vI, hX, vJ, QR, hY, vK, hZ int32
	var h0, vL, vM, vN, vO, vP, vQ, vR, vS, vT, QS, h1, vU, vV, vW, vX int32
	var h2, h3, h4, QT, vY, vZ, v0, v1, ar, v2, h5, v3, h6, h7, v4, QU int32
	var v5, v6, h8, v7, h9, v8, ia, ct, ib, cu, QV, v9, QW, QX, QY, wa int32
	var ic, wb, wc, wd, cv, cw, cx, we, wf, wg, QZ, id, wh, ie, wi, Q0 int32
	var ig, wj, ih, ii, wk, wl, wm, wn, wo, wp, wq, wr, ws, Q1, ij, wt int32
	var wu, Q2, wv, ik, il, ww, wx, wy, wz, wA, cy, cz, cA, wB, im, wC int32
	var wD, wE, in, wF, wG, wH, wI, wJ, io, wK, wL, wM, wN, wO, wP, wQ int32
	var wR, Q3, Q4, wS, cB, cC, cD, wT, ip, wU, wV, wW, iq, wX, wY, wZ int32
	var w0, ir, is, w1, w2, w3, w4, w5, w6, w7, it, w8, w9, xa, xb, Q5 int32
	var iu, Q6, Q7, Q8, xc, g, Q9, h, Ra, Rb, xd, xe, Rc, Rd, Re, Rf int32
	var Rg, t, xf, L, f, xg, cE, cF, cG, xh, xi, xj, Rh, iv, xk, iw int32
	var xl, Ri, ix, xm, xn, iy, xo, xp, xq, xr, xs, xt, xu, xv, Rj, Rk int32
	var xw, cH, cI, cJ, xx, iz, xy, xz, xA, iA, xB, xC, xD, xE, xF, iB int32
	var xG, xH, xI, xJ, xK, xL, xM, xN, Rl, Rm, aG, aZ, Rn, iC, cK, xO int32
	var iD, xP, xQ, xR, xS, xT, iE, xU, xV, xW, xX, xY, xZ, iF, x0, iG int32
	var x1, aH, aI, x2, x3, x4, x5, iH, x6, x7, x8, x9, ya, yb, yc, yd int32
	var iI, iJ, ye, cL, cM, cN, yf, iK, yg, yh, yi, iL, yj, yk, yl, ym int32
	var iM, iN, yn, yo, yp, yq, yr, ys, yt, iO, yu, yv, yw, yx, yy, iP int32
	var Ro, as, a0, Rp, iQ, cO, yz, iR, yA, yB, yC, yD, yE, iS, yF, yG int32
	var yH, yI, yJ, yK, iT, yL, iU, yM, aJ, aK, yN, yO, yP, yQ, iV, yR int32
	var yS, yT, yU, yV, yW, yX, yY, iW, iX, yZ, cP, cQ, cR, y0, iY, y1 int32
	var y2, y3, iZ, y4, y5, y6, y7, y8, i0, y9, za, zb, zc, zd, ze, zf int32
	var zg, Rq, Rr, at, a1, Rs, i1, cS, zh, i2, zi, zj, zk, zl, zm, i3 int32
	var zn, zo, zp, zq, zr, zs, i4, zt, i5, zu, aL, aM, zv, zw, zx, zy int32
	var i6, zz, zA, zB, zC, zD, zE, zF, zG, i7, i8, cT, zH, cU, cV, cW int32
	var zI, zJ, zK, Rt, i9, zL, ja, zM, Ru, jb, zN, zO, jc, zP, zQ, zR int32
	var zS, zT, zU, zV, zW, Rv, Rw, zX, cX, cY, cZ, zY, jd, zZ, z0, z1 int32
	var je, z2, z3, z4, z5, z6, jf, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Rx int32
	var Ry, au, a2, Rz, jg, c0, Af, jh, Ag, Ah, Ai, Aj, Ak, ji, Al, Am int32
	var An, Ao, Ap, Aq, jj, Ar, jk, As, aN, aO, At, Au, Av, Aw, jl, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, jm, jn, AF, c1, c2, c3, AG, jo, AH int32
	var AI, AJ, jp, AK, AL, AM, AN, AO, jq, AP, AQ, AR, AS, AT, AU, AV int32
	var AW, RA, RB, AX, AY, jr, js, AZ, jt, A0, c4, c5, A1, ju, jv, A2 int32
	var A3, A4, A5, A6, A7, s, A8, c6, c7, c8, A9, jw, Ba, Bb, Bc, jx int32
	var Bd, Be, Bf, Bg, Bh, jy, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, RC, RD int32
	var Bq, c9, da, db, Br, jz, Bs, Bt, Bu, jA, Bv, Bw, Bx, By, jB, jC int32
	var Bz, BA, BB, BC, BD, BE, BF, jD, BG, BH, BI, BJ, jE, RE, BK, dc int32
	var dd, de, BL, jF, BM, BN, BO, jG, BP, BQ, BR, BS, BT, jH, BU, BV int32
	var BW, BX, BY, BZ, B0, B1, RF, RG, B2, B3, jI, jJ, B4, jK, B5, df int32
	var dg, B6, jL, jM, B7, B8, B9, Ca, Cb, jN, T, ag, Cc, dh, di, dj int32
	var Cd, Ce, Cf, RH, jO, Cg, jP, Ch, RI, jQ, Ci, jR, jS, Cj, Ck, Cl int32
	var Cm, Cn, Co, Cp, Cq, Cr, RJ, jT, Cs, Ct, Cu, Cv, dk, RK, Cw, G int32
	var a3, dl, Cx, jU, Cy, Cz, CA, jV, jW, CB, CC, CD, CE, jX, jY, CF int32
	var CG, dm, CH, dn, CI, CJ, CK, CL, CM, CN, CO, CP, jZ, j0, CQ, do int32
	var dp, dq, CR, j1, CS, CT, CU, j2, CV, CW, CX, CY, j3, j4, CZ, C0 int32
	var C1, C2, C3, C4, C5, j5, C6, C7, C8, C9, Da, Db, Dc, Dd, dr, De int32
	var Df, ds, dt, du, Dg, j6, Dh, Di, Dj, j7, Dk, Dl, Dm, Dn, j8, j9 int32
	var Do, Dp, Dq, Dr, Ds, Dt, Du, ka, Dv, Dw, Dx, kb, Dy, dv, Dz, RL int32
	var DA, dw, dx, dy, DB, DC, DD, RM, kc, DE, kd, DF, RN, ke, DG, kf int32
	var kg, DH, DI, DJ, DK, DL, DM, DN, DO, DP, RO, kh, DQ, DR, DS, RP int32
	var A, DT, DU, DV, dz, dA, dB, DW, DX, DY, RQ, ki, DZ, kj, D0, RR int32
	var kk, D1, kl, km, D2, D3, D4, D5, D6, D7, D8, D9, Ea, RS, kn, Eb int32
	var Ec, av, Ed, Ee, dC, RT, Ef, Eg, RU, Eh, dD, dE, dF, Ei, Ej, Ek int32
	var RV, ko, El, kp, Em, RW, kq, En, kr, ks, Eo, Ep, Eq, Er, Es, Et int32
	var Eu, Ev, Ew, RX, kt, Ex, Ey, Ez, dG, dH, dI, EA, EB, EC, RY, ku int32
	var ED, kv, EE, RZ, kw, EF, kx, ky, EG, EH, EI, EJ, EK, EL, EM, EN int32
	var EO, R0, kz, EP, EQ, aP, dJ, kA, ER, dK, dL, dM, ES, kB, ET, EU int32
	var EV, kC, EW, EX, EY, EZ, kD, kE, E0, E1, E2, E3, E4, E5, E6, kF int32
	var E7, E8, E9, dN, dO, R1, dP, Fa, dQ, R2, Fb, Fc, dR, Fd, Fe, Ff int32
	var Fg, dS, Fh, Fi, Fj, Fk, dT, R3, Fl, Fm, Fn, dU, R4, Fo, Fp, Fq int32
	var Fr, Fs, dV, Ft, R5, R6, R7, aQ, Fu, Fv, R8, Fw, R9, p, Fx, c int32
	var kG, Fy, kH, B, u, kI, Fz, Sa, Sb, y, i, FA, U, dW, kJ, Sc int32
	var kK, kL, Sd, k, a4, dX, FB, kM, FC, FD, FE, kN, kO, FF, FG, FH int32
	var FI, kP, kQ, FJ, FK, dY, FL, dZ, FM, FN, FO, FP, FQ, FR, FS, FT int32
	var kR, kS, FU, FV, FW, d0, d1, d2, FX, FY, FZ, Se, kT, F0, kU, F1 int32
	var Sf, kV, F2, kW, kX, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Sg, kY int32
	var Gc, Gd, aR, d3, a5, Ge, Gf, kZ, k0, Gg, Gh, Gi, Gj, k1, k2, Gk int32
	var Gl, d4, Gm, d5, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, k3, k4, Gv, Gw int32
	var Gx, d6, d7, d8, Gy, Gz, GA, Sh, k5, GB, k6, GC, Si, k7, GD, k8 int32
	var k9, GE, GF, GG, GH, GI, GJ, GK, GL, GM, Sj, la, GN, GO, GP, a6 int32
	var d9, a7, GQ, GR, lb, lc, GS, GT, GU, GV, ld, le, GW, GX, ea, GY int32
	var eb, GZ, G1, G2, G3, G4, G5, G6, G7, lf, lg, G8, G9, ec, ed, ee int32
	var Ha, Hb, Hc, Sk, lh, Hd, li, He, Sl, lj, Hf, lk, ll, Hg, Hh, Hi int32
	var Hj, Hk, Hl, Hm, Hn, Ho, Sm, lm, Hp, Hq, aS, ef, a8, Hr, Hs, ln int32
	var lo, Ht, Hu, Hv, Hw, lp, lq, Hx, Hy, eg, Hz, eh, HA, HB, HC, HD int32
	var HE, HF, HG, HH, lr, ls, HI, v, ei, HJ, HK, ej, ek, el, HL, HM int32
	var HN, Sn, lt, HO, lu, HP, So, lv, HQ, lw, lx, HR, HS, HT, HU, HV int32
	var HW, HX, HY, HZ, Sp, ly, H0, H1, H2, em, H3, H4, Sq, H5, en, V int32
	var H6, aw, H7, eo, ep, eq, H8, H9, Ia, Sr, lz, Ib, lA, Ic, Ss, lB int32
	var Id, lC, lD, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, St, lE, In, Io int32
	var Ip, Iq, lF, lG, lH, Su, Ir, Is, It, Iu, a9, Iv, Iw, lI, Ix, er int32
	var Iy, lJ, lK, Iz, IA, IB, IC, ID, IE, es, et, eu, IF, lL, IG, IH int32
	var II, lM, IJ, IK, IL, IM, IN, lN, IO, IP, IQ, IR, IS, IT, IU, IV int32
	var Sv, Sw, IW, IX, IY, lO, lP, IZ, I0, I1, ev, ew, ex, I2, lQ, I3 int32
	var I4, I5, lR, I6, I7, I8, I9, lS, lT, Ja, Jb, Jc, Jd, Je, Jf, Jg int32
	var lU, Jh, Ji, Jj, Jk, lV, ey, w, ba, Jl, ez, eA, eB, Jm, Jn, Jo int32
	var Sx, lW, Jp, lX, Jq, Sy, lY, Jr, lZ, l5, Js, Jt, Ju, Jv, Jw, Jx int32
	var Jy, Jz, JA, Sz, l6, JB, JC, SA, eC, bb, eD, JD, l7, JE, JF, JG int32
	var l8, l9, JH, JI, JJ, JK, ma, mb, JL, JM, eE, JN, eF, JO, JP, JQ int32
	var JR, JS, JT, JU, JV, mc, md, JW, JX, eG, eH, eI, JY, JZ, J0, SB int32
	var me, J1, mf, J2, SC, mg, J3, mh, mi, J4, J5, J6, J7, J8, J9, Ka int32
	var Kb, Kc, SD, mj, Kd, Ke, Kf, Kg, mk, ml, mm, SE, Kh, Ki, Kj, Kk int32
	var bc, Kl, Km, eJ, Kn, Ko, Kp, Kq, Kr, eK, SF, Ks, aT, C, bd, eL int32
	var Kt, mn, Ku, Kv, Kw, mo, mp, Kx, Ky, Kz, KA, mq, mr, KB, KC, eM int32
	var KD, eN, KE, KF, KG, KH, KI, KJ, KK, KL, ms, mt, mu, mv, KM, KN int32
	var KO, KP, KQ, KR, eO, eP, eQ, KS, mw, KT, KU, KV, mx, KW, KX, KY int32
	var KZ, K0, my, K1, K2, K3, K4, K5, K6, K7, K8, SG, SH, K9, eR, eS int32
	var eT, La, mz, Lb, Lc, Ld, mA, Le, Lf, Lg, Lh, Li, mB, Lj, Lk, Ll int32
	var Lm, Ln, Lo, Lp, Lq, SI, SJ, Lr, Ls, eU, eV, eW, Lt, Lu, Lv, SK int32
	var mC, Lw, mD, Lx, SL, mE, Ly, Lz, mF, LA, LB, LC, LD, LE, LF, LG int32
	var LH, SM, SN, be, eX, LI, mG, LJ, LK, LL, mH, mI, LM, LN, LO, LP int32
	var mJ, mK, LQ, LR, eY, LS, eZ, LT, LU, LV, LW, LX, LY, LZ, L0, mL int32
	var mM, L3, e0, e1, e2, L4, L5, L7, SO, mN, Ma, mO, Mb, SP, mP, Mc int32
	var mQ, mR, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, SQ, mS, Mm, Mn, aU int32
	var e3, bf, Mo, Mp, mT, mU, Mq, Mr, Ms, Mt, mV, mW, Mu, Mv, e4, Mw int32
	var e5, Mx, My, Mz, MA, MB, MC, MD, ME, mX, mY, mZ, MF, e6, e7, e8 int32
	var MG, MH, MI, SR, m0, MJ, m1, MK, SS, m2, ML, m3, m4, MM, MN, MO int32
	var MP, MQ, MR, MS, MT, MU, ST, m5, MV, MW, MX, MY, MZ, e9, M0, SU int32
	var M1, fa, fb, SV, fc, M2, SW, M3, SX, M4, m6, M5, SY, SZ, S0, M6 int32
	var M7, S1, S2, S3, S4, M8, S5, S6, S7, S8, M9, S9, Ta, Tb, W, X int32
	var Na, Tc, Nb, Td, Te, Nc, Tf, Tg, Nd, Ne, Nf, Ng, Th, Ti, Nh, Tj int32
	var Ni, Tk, Y, Tl, ax, Tm, fd, Nj, Nk, Nl, m7, Nm, m8, Nn, fe, No int32
	var Np, m9, Nq, Nr, ay, Ns, ff, na, nb, Tn, nc, Nt, fg, fh, fi, Nu int32
	var Nv, Nw, To, nd, Nx, ne, Ny, Tp, nf, Nz, ng, nh, NA, NB, NC, ND int32
	var NE, NF, NG, NH, NI, Tq, ni, NJ, NK, NL, NM, fj, NN, NO, NP, NQ int32
	var fk, NR, nj, NS, fl, NT, NU, fm, bg, NV, bh, Tr, nk, NW, NX, NY int32
	var NZ, N0, N1, N2, N3, N4, N5, fn, Ts, N6, N7, N8, nl, Z, aa, nm int32
	var Tt, Tu, Tv, Tw, N9, fo, fp, fq, Oa, Ob, Oc, Tx, nn, Od, no, Oe int32
	var Ty, np, Of, nq, nr, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Tz, ns int32
	var Op, Oq, Or, nt, nu, nv, fr, Os, nw, Ot, Ou, Ov, Ow, Ox, Oy, Oz int32
	var OA, nx, OB, OC, fs, ny, OD, OE, OF, ft, OG, ah, OH, ai, TA, nz int32
	var TB, OI, TC, OJ, TD, OK, TE, OL, TF, OM, TG, ON, OO, OP, OQ, nA int32
	var nB, nC, OR, OS, fu, TH, OT, OU, TI, TJ, q, r, OV, TK int32
	var TL, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV, TW int64
	_, _, _, _, _, _, _, _ = Qf, Qh, Rc, Re, S5, S7, Tt, Tv
	fv = 0
	OW = m.G0
	j = OW - 128
	m.G0 = j
	if l2 <= 29 {
		goto R
	}
	if l2 == l4 {
		goto S
	}
	if l4 <= 29 {
		goto T
	}
	if uint32(l4) <= 99 {
		goto U
	}
	gE = l2 + l4
	if base.B2i32(999 < uint32(l4))&base.B2i32(6000 <= uint32(gE)) == 0 {
		goto V
	}
	if uint32(l4<<3) <= uint32(l2) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn16592(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	TJ = m.ExcPending
	if TJ != 0 {
		goto a
	}
	q = l0
	r = l2
b:
	OV = 2
	TK = *(*int32)(unsafe.Add(a, uint32(q+r<<(uint(OV)%32)+l4<<(uint(OV)%32)-4)))
	m.G0 = j + 128
	m.StepsLeft = b
	return TK
R:
	nD = 2
	nE = l2 << (uint(nD) % 32)
	OX = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	OY = Fn16531(m, l0, l1, l2, OX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+nE))) = OY
	if nD <= l4 {
		goto X
	}
Y:
	q = l0
	r = l2
	goto b
X:
	nF = 4
	bi = l0 + nF
	fw = l3 + nF
	nG = l4 + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.StepsLeft = b - 1
	O0 = Fn16534(m, bi, l1, l2, OZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi+nE))) = O0
	nH = 4
	nI = nG - 1
	if 2 < uint32(nI) {
		bi = bi + nH
		fw = fw + nH
		nG = nI
		goto Z
	}
	goto Y
S:
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, l2)
	a = m.M
	b = m.StepsLeft
	O1 = m.ExcPending
	if O1 == 0 {
		q = l0
		r = l2
		goto b
	}
a:
	m.StepsLeft = b
	return 0
T:
	if base.B2i32(l4 != 1)&base.B2i32(501 <= uint32(l2)) == 0 {
		goto aa
	}
	nP = 500
	nQ = 2000
	O6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	O7 = Fn16531(m, l0, l1, nP, O6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+nQ))) = O7
	if 2 <= l4 {
		goto ab
	}
ac:
	fz = l0 + 2000
	if l4 != 0 {
		goto ad
	}
ae:
	oh = l1 + 2000
	oi = l2 - 500
	if uint32(l2) < 1001 {
		goto af
	}
	bm = l4 - 1
	oj = 7
	ok = bm & oj
	ol = 2
	om = l4 << (uint(ol) % 32)
	D = fz
	bn = oh
	fH = om + l0 + 2004
	fI = oi
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = 500
	oo = 2000
	Pb = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Pc = Fn16531(m, D, bn, on, Pb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D+oo))) = Pc
	if 2 <= l4 {
		goto ah
	}
ai:
	ot = D + om
	ou = 0
	if l4 != 1 {
		goto aj
	}
	oF = D
	oG = D
	oH = j
	oI = ou
ak:
	oJ = *(*int32)(unsafe.Add(a, uint32(oH)))
	Ph = *(*int32)(unsafe.Add(a, uint32(oG)))
	fP = oJ + Ph
	oK = fP + oI
	*(*int32)(unsafe.Add(a, uint32(oF))) = oK
	oL = base.B2i32(uint32(fP) < uint32(oJ)) | base.B2i32(uint32(oK) < uint32(fP))
al:
	oM = *(*int32)(unsafe.Add(a, uint32(ot)))
	oN = oL + oM
	*(*int32)(unsafe.Add(a, uint32(ot))) = oN
	if uint32(oN) < uint32(oM) {
		goto am
	}
an:
	fQ = D + 2000
	if l4 != 0 {
		goto ao
	}
ap:
	pe = 2000
	pf = bn + pe
	pg = fI - 500
	if 1000 < uint32(fI) {
		D = fQ
		bn = pf
		fH = fH + pe
		fI = pg
		goto ag
	}
	x = fQ
	N = pg
	aV = pf
aq:
	if l4 < N {
		goto ar
	}
	pn = 2
	po = l4 << (uint(pn) % 32)
	Pu = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	Pv = Fn16531(m, x, l3, l4, Pu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x+po))) = Pv
	if pn <= N {
		goto as
	}
l:
	f1 = x + l4<<2
	pt = 0
	if l4 != 1 {
		goto at
	}
	pE = x
	pF = x
	pG = j
	pH = pt
au:
	pI = *(*int32)(unsafe.Add(a, uint32(pG)))
	PA = *(*int32)(unsafe.Add(a, uint32(pF)))
	f7 = pI + PA
	pJ = f7 + pH
	*(*int32)(unsafe.Add(a, uint32(pE))) = pJ
	pK = base.B2i32(uint32(f7) < uint32(pI)) | base.B2i32(uint32(pJ) < uint32(f7))
av:
	pL = *(*int32)(unsafe.Add(a, uint32(f1)))
	pM = pK + pL
	*(*int32)(unsafe.Add(a, uint32(f1))) = pM
	if uint32(pL) <= uint32(pM) {
		q = x
		r = N
		goto b
	}
	by = f1 + 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PB = *(*int32)(unsafe.Add(a, uint32(by)))
	pN = PB + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = pN
	if pN == 0 {
		by = by + 4
		goto aw
	}
	q = x
	r = N
	goto b
aa:
	nJ = 2
	nK = l2 << (uint(nJ) % 32)
	O2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	O3 = Fn16531(m, l0, l1, l2, O2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+nK))) = O3
	if nJ <= l4 {
		goto ax
	}
ay:
	q = l0
	r = l2
	goto b
ax:
	nL = 4
	bj = l0 + nL
	fx = l3 + nL
	nM = l4 + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.StepsLeft = b - 1
	O5 = Fn16534(m, bj, l1, l2, O4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj+nK))) = O5
	nN = 4
	nO = nM - 1
	if 2 < uint32(nO) {
		bj = bj + nN
		fx = fx + nN
		nM = nO
		goto az
	}
	goto ay
ab:
	nR = 4
	bk = l0 + nR
	fy = l3 + nR
	nS = l4 + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.StepsLeft = b - 1
	O9 = Fn16534(m, bk, l1, nP, O8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk+nQ))) = O9
	nT = 4
	nU = nS - 1
	if 2 < uint32(nU) {
		bk = bk + nT
		fy = fy + nT
		nS = nU
		goto aA
	}
	goto ac
ad:
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bl = l4 - 1
	if bl == 0 {
		fF = j
		fG = fA
		goto m
	}
	nV = l0 + 2004
	nW = bl & 7
	if nW != 0 {
		goto aB
	}
	fD = j
	n7 = nV
	fE = fA
	n8 = bl
aC:
	if uint32(l4-2) < 7 {
		fF = fD
		fG = fE
		goto m
	}
	aj = fD
	ak = n7
	n9 = fE
	oa = n8
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n9
	ob = 4
	Pa = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj+ob))) = Pa
	oc = 8
	TL = *(*int64)(unsafe.Add(a, uint32(ak+ob)))
	*(*int64)(unsafe.Add(a, uint32(aj+oc))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(ak+12)))
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(ak+20)))
	*(*int64)(unsafe.Add(a, uint32(aj+24))) = TN
	od = 32
	oe = aj + od
	of = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	og = oa - oc
	if og != 0 {
		aj = oe
		ak = ak + od
		n9 = of
		oa = og
		goto aD
	}
	fF = oe
	fG = of
m:
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	goto ae
aB:
	fB = j
	fC = nV
	nX = fA
	nY = bl
	nZ = nW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = nX
	n0 = 1
	n1 = nY - n0
	n2 = 4
	n3 = fC + n2
	n4 = fB + n2
	n5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	n6 = nZ - n0
	if n6 != 0 {
		fB = n4
		fC = n3
		nX = n5
		nY = n1
		nZ = n6
		goto aE
	}
	fD = n4
	n7 = n3
	fE = n5
	n8 = n1
	goto aC
af:
	x = fz
	N = oi
	aV = oh
	goto aq
ah:
	op = 4
	bo = D + op
	fJ = l3 + op
	oq = l4 + 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.StepsLeft = b - 1
	Pe = Fn16534(m, bo, bn, on, Pd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo+oo))) = Pe
	or = 4
	os = oq - 1
	if 2 < uint32(os) {
		bo = bo + or
		fJ = fJ + or
		oq = os
		goto aF
	}
	goto ai
aj:
	bp = D
	bq = D
	br = j
	ov = l4 & -2
	ow = ou
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(br)))
	Pf = *(*int32)(unsafe.Add(a, uint32(bq)))
	fK = ox + Pf
	oy = ow + fK
	*(*int32)(unsafe.Add(a, uint32(bp))) = oy
	fL = 4
	oz = *(*int32)(unsafe.Add(a, uint32(br+fL)))
	Pg = *(*int32)(unsafe.Add(a, uint32(bq+fL)))
	fM = oz + Pg
	oA = fM + (base.B2i32(uint32(fK) < uint32(ox)) | base.B2i32(uint32(oy) < uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bp+fL))) = oA
	fN = base.B2i32(uint32(fM) < uint32(oz)) | base.B2i32(uint32(oA) < uint32(fM))
	fO = 8
	oB = bp + fO
	oC = br + fO
	oD = bq + fO
	oE = ov - 2
	if oE != 0 {
		bp = oB
		bq = oD
		br = oC
		ov = oE
		ow = fN
		goto aG
	}
	if l4&1 == 0 {
		oL = fN
		goto al
	}
	oF = oB
	oG = oD
	oH = oC
	oI = fN
	goto ak
am:
	bs = fH
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(bs)))
	oO = Pi + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oO
	if oO == 0 {
		bs = bs + 4
		goto aH
	}
	goto an
ao:
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if bm == 0 {
		goto aI
	}
	oP = D + 2004
	if ok == 0 {
		goto aJ
	}
	oQ = fR
	fS = j
	fT = oP
	oR = ok
	oS = bm
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = oQ
	oT = 1
	oU = oS - oT
	oV = 4
	oW = fT + oV
	oX = fS + oV
	oY = *(*int32)(unsafe.Add(a, uint32(fT)))
	oZ = oR - oT
	if oZ != 0 {
		oQ = oY
		fS = oX
		fT = oW
		oR = oZ
		oS = oU
		goto aK
	}
	fU = oY
	fV = oX
	o0 = oW
	o1 = oU
aL:
	if uint32(l4-ol) < uint32(oj) {
		fX = fU
		fY = fV
		goto n
	}
	o2 = fU
	H = fV
	I = o0
	o3 = o1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = o2
	o4 = 4
	Pj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H+o4))) = Pj
	fW = 8
	Pk = *(*int32)(unsafe.Add(a, uint32(I+o4)))
	*(*int32)(unsafe.Add(a, uint32(H+fW))) = Pk
	o5 = 12
	Pl = *(*int32)(unsafe.Add(a, uint32(I+fW)))
	*(*int32)(unsafe.Add(a, uint32(H+o5))) = Pl
	o6 = 16
	Pm = *(*int32)(unsafe.Add(a, uint32(I+o5)))
	*(*int32)(unsafe.Add(a, uint32(H+o6))) = Pm
	o7 = 20
	Pn = *(*int32)(unsafe.Add(a, uint32(I+o6)))
	*(*int32)(unsafe.Add(a, uint32(H+o7))) = Pn
	o8 = 24
	Po = *(*int32)(unsafe.Add(a, uint32(I+o7)))
	*(*int32)(unsafe.Add(a, uint32(H+o8))) = Po
	o9 = 28
	Pp = *(*int32)(unsafe.Add(a, uint32(I+o8)))
	*(*int32)(unsafe.Add(a, uint32(H+o9))) = Pp
	pa = 32
	pb = H + pa
	pc = *(*int32)(unsafe.Add(a, uint32(I+o9)))
	pd = o3 - fW
	if pd != 0 {
		o2 = pc
		H = pb
		I = I + pa
		o3 = pd
		goto aM
	}
	fX = pc
	fY = pb
n:
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	goto ap
aI:
	fX = fR
	fY = j
	goto n
aJ:
	fU = fR
	fV = j
	o0 = oP
	o1 = bm
	goto aL
ar:
	ph = 2
	pi = N << (uint(ph) % 32)
	Pq = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Pr = Fn16531(m, x, aV, N, Pq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x+pi))) = Pr
	if ph <= l4 {
		goto aN
	}
aO:
	goto l
aN:
	pj = 4
	bt = x + pj
	fZ = l3 + pj
	pk = l4 + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ps = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.StepsLeft = b - 1
	Pt = Fn16534(m, bt, aV, N, Ps)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt+pi))) = Pt
	pl = 4
	pm = pk - 1
	if 2 < uint32(pm) {
		bt = bt + pl
		fZ = fZ + pl
		pk = pm
		goto aP
	}
	goto aO
as:
	pp = 4
	bu = x + pp
	f0 = aV + pp
	pq = N + 1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.StepsLeft = b - 1
	Px = Fn16534(m, bu, l3, l4, Pw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu+po))) = Px
	pr = 4
	ps = pq - 1
	if 2 < uint32(ps) {
		bu = bu + pr
		f0 = f0 + pr
		pq = ps
		goto aQ
	}
	goto l
at:
	bv = x
	bw = x
	bx = j
	pu = l4 & -2
	pv = pt
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bx)))
	Py = *(*int32)(unsafe.Add(a, uint32(bw)))
	f2 = pw + Py
	px = pv + f2
	*(*int32)(unsafe.Add(a, uint32(bv))) = px
	f3 = 4
	py = *(*int32)(unsafe.Add(a, uint32(bx+f3)))
	Pz = *(*int32)(unsafe.Add(a, uint32(bw+f3)))
	f4 = py + Pz
	pz = f4 + (base.B2i32(uint32(f2) < uint32(pw)) | base.B2i32(uint32(px) < uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bv+f3))) = pz
	f5 = base.B2i32(uint32(f4) < uint32(py)) | base.B2i32(uint32(pz) < uint32(f4))
	f6 = 8
	pA = bv + f6
	pB = bx + f6
	pC = bw + f6
	pD = pu - 2
	if pD != 0 {
		bv = pA
		bw = pC
		bx = pB
		pu = pD
		pv = f5
		goto aR
	}
	if l4&1 == 0 {
		pK = f5
		goto av
	}
	pE = pA
	pF = pC
	pG = pB
	pH = f5
	goto au
U:
	J = j - (l4*18&4092+271)&8176
	m.G0 = J
	f8 = l4 * 3
	if uint32(f8) <= uint32(l2) {
		goto aS
	}
	rm = l2 << 2
	if uint32(rm) < uint32(l4*5) {
		goto aT
	}
	if uint32(rm) < uint32(l4*7) {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn16558(m, l0, l1, l2, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	P0 = m.ExcPending
	if P0 != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
aS:
	E = J - l4<<4
	m.G0 = E
	ab = l4 << 1
	m.StepsLeft = b - 1
	Fn16558(m, l0, l1, ab, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PC = m.ExcPending
	if PC != 0 {
		goto a
	}
	bz = l4 << 3
	pO = l1 + bz
	pP = l0 + bz
	f9 = l2 - ab
	if f8 <= f9 {
		goto aV
	}
	K = f9
	bH = pO
	O = pP
aW:
	qA = K << 2
	if qA < l4*5 {
		goto aX
	}
	if uint32(qA) < uint32(l4*7) {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn16558(m, E, bH, K, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PM = m.ExcPending
	if PM != 0 {
		goto a
	}
o:
	qB = 0
	if l4 != 1 {
		goto aZ
	}
	qM = O
	qN = O
	qO = E
	qP = qB
a0:
	qQ = *(*int32)(unsafe.Add(a, uint32(qO)))
	PP = *(*int32)(unsafe.Add(a, uint32(qN)))
	gt = qQ + PP
	qR = gt + qP
	*(*int32)(unsafe.Add(a, uint32(qM))) = qR
	qS = base.B2i32(uint32(gt) < uint32(qQ)) | base.B2i32(uint32(qR) < uint32(gt))
a1:
	if K != 0 {
		goto a2
	}
a3:
	gD = O + l4<<2
	rj = *(*int32)(unsafe.Add(a, uint32(gD)))
	rk = rj + qS
	*(*int32)(unsafe.Add(a, uint32(gD))) = rk
	if uint32(rj) <= uint32(rk) {
		goto a4
	}
	bO = gD + 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PX = *(*int32)(unsafe.Add(a, uint32(bO)))
	rl = PX + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rl
	if rl == 0 {
		bO = bO + 4
		goto a5
	}
	q = O
	r = K
	goto b
aV:
	ga = 2
	pQ = l4 << (uint(ga) % 32)
	gb = E + pQ
	pR = l0 + l4*12
	pS = 6
	pT = f9
	bA = pR
	gc = pR + 4
	gd = pO
	al = pP
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16558(m, E, gd, ab, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PD = m.ExcPending
	if PD != 0 {
		goto a
	}
	pU = al + pQ
	pV = 0
	if l4 != 1 {
		goto a7
	}
	p6 = al
	p7 = al
	p8 = E
	p9 = pV
a8:
	qa = *(*int32)(unsafe.Add(a, uint32(p8)))
	PG = *(*int32)(unsafe.Add(a, uint32(p7)))
	gj = qa + PG
	qb = gj + p9
	*(*int32)(unsafe.Add(a, uint32(p6))) = qb
	qc = base.B2i32(uint32(gj) < uint32(qa)) | base.B2i32(uint32(qb) < uint32(gj))
a9:
	PH = *(*int32)(unsafe.Add(a, uint32(gb)))
	bE = -4
	qd = PH
	qe = ab - 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qf = 4
	*(*int32)(unsafe.Add(a, uint32(bE+bA+qf))) = qd
	qg = qe - 1
	gk = *(*int32)(unsafe.Add(a, uint32(bE+gb+8)))
	bF = bE + qf
	if bF != (ab+pS)&pS<<(uint(ga)%32) {
		bE = bF
		qd = gk
		qe = qg
		goto ba
	}
	qh = bF + bA + 4
	if base.B2i32(uint32(ab-ga) < 7) == 0 {
		goto bb
	}
	qs = qh
	qt = gk
bc:
	*(*int32)(unsafe.Add(a, uint32(qs))) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(pU)))
	qv = qu + qc
	*(*int32)(unsafe.Add(a, uint32(pU))) = qv
	if uint32(qv) < uint32(qu) {
		goto bd
	}
be:
	qx = ab << 2
	qy = gd + qx
	qz = qx + al
	gm = pT - ab
	if f8 <= gm {
		pT = gm
		bA = bA + bz
		gc = gc + bz
		gd = qy
		al = qz
		goto a6
	}
	K = gm
	bH = qy
	O = qz
	goto aW
a7:
	bB = al
	bC = al
	bD = E
	pW = l4 & -2
	pX = pV
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bD)))
	PE = *(*int32)(unsafe.Add(a, uint32(bC)))
	ge = pY + PE
	pZ = pX + ge
	*(*int32)(unsafe.Add(a, uint32(bB))) = pZ
	gf = 4
	p0 = *(*int32)(unsafe.Add(a, uint32(bD+gf)))
	PF = *(*int32)(unsafe.Add(a, uint32(bC+gf)))
	gg = p0 + PF
	p1 = gg + (base.B2i32(uint32(ge) < uint32(pY)) | base.B2i32(uint32(pZ) < uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(bB+gf))) = p1
	gh = base.B2i32(uint32(gg) < uint32(p0)) | base.B2i32(uint32(p1) < uint32(gg))
	gi = 8
	p2 = bB + gi
	p3 = bD + gi
	p4 = bC + gi
	p5 = pW - 2
	if p5 != 0 {
		bB = p2
		bC = p4
		bD = p3
		pW = p5
		pX = gh
		goto bf
	}
	if l4&1 == 0 {
		qc = gh
		goto a9
	}
	p6 = p2
	p7 = p4
	p8 = p3
	p9 = gh
	goto a8
bb:
	qi = 0
	az = bF + gb + 4
	am = qh
	qj = gk
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = qj
	qk = 4
	PI = *(*int32)(unsafe.Add(a, uint32(az+qk)))
	*(*int32)(unsafe.Add(a, uint32(am+qk))) = PI
	gl = 8
	TO = *(*int64)(unsafe.Add(a, uint32(az+gl)))
	*(*int64)(unsafe.Add(a, uint32(am+gl))) = TO
	ql = 16
	TP = *(*int64)(unsafe.Add(a, uint32(az+ql)))
	*(*int64)(unsafe.Add(a, uint32(am+ql))) = TP
	qm = 24
	TQ = *(*int64)(unsafe.Add(a, uint32(az+qm)))
	*(*int64)(unsafe.Add(a, uint32(am+qm))) = TQ
	qn = 32
	qo = am + qn
	qp = az + qn
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = qi + gl
	if qg != qr {
		qi = qr
		az = qp
		am = qo
		qj = qq
		goto bg
	}
	qs = qo
	qt = qq
	goto bc
bd:
	bG = gc
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	qw = PJ + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qw
	if qw == 0 {
		bG = bG + 4
		goto bh
	}
	goto be
aX:
	m.StepsLeft = b - 1
	Fn16568(m, E, bH, K, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	goto o
aY:
	m.StepsLeft = b - 1
	Fn16567(m, E, bH, K, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PL = m.ExcPending
	if PL != 0 {
		goto a
	}
	goto o
aZ:
	bI = O
	bJ = O
	bK = E
	qC = l4 & -2
	qD = qB
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bK)))
	PN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gn = qE + PN
	qF = qD + gn
	*(*int32)(unsafe.Add(a, uint32(bI))) = qF
	gp = 4
	qG = *(*int32)(unsafe.Add(a, uint32(bK+gp)))
	PO = *(*int32)(unsafe.Add(a, uint32(bJ+gp)))
	gq = qG + PO
	qH = gq + (base.B2i32(uint32(gn) < uint32(qE)) | base.B2i32(uint32(qF) < uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bI+gp))) = qH
	gr = base.B2i32(uint32(gq) < uint32(qG)) | base.B2i32(uint32(qH) < uint32(gq))
	gs = 8
	qI = bI + gs
	qJ = bK + gs
	qK = bJ + gs
	qL = qC - 2
	if qL != 0 {
		bI = qI
		bJ = qK
		bK = qJ
		qC = qL
		qD = gr
		goto bi
	}
	if l4&1 == 0 {
		qS = gr
		goto a1
	}
	qM = qI
	qN = qK
	qO = qJ
	qP = gr
	goto a0
a2:
	qT = l4 << 2
	gu = O + qT
	gv = qT + E
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bL = K - 1
	if bL == 0 {
		gB = gu
		gC = gw
		goto p
	}
	qU = bL & 7
	if qU != 0 {
		goto bj
	}
	bM = gu
	gz = gw
	q5 = bL
	q6 = gv
bk:
	if uint32(K-2) < 7 {
		gB = bM
		gC = gz
		goto p
	}
	q7 = gz
	bN = 0
	q8 = q5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = bM + bN
	*(*int32)(unsafe.Add(a, uint32(ac))) = q7
	q9 = 4
	ad = bN + q6
	PQ = *(*int32)(unsafe.Add(a, uint32(ad+q9)))
	*(*int32)(unsafe.Add(a, uint32(ac+q9))) = PQ
	gA = 8
	PR = *(*int32)(unsafe.Add(a, uint32(ad+gA)))
	*(*int32)(unsafe.Add(a, uint32(ac+gA))) = PR
	ra = 12
	PS = *(*int32)(unsafe.Add(a, uint32(ad+ra)))
	*(*int32)(unsafe.Add(a, uint32(ac+ra))) = PS
	rb = 16
	PT = *(*int32)(unsafe.Add(a, uint32(ad+rb)))
	*(*int32)(unsafe.Add(a, uint32(ac+rb))) = PT
	rc = 20
	PU = *(*int32)(unsafe.Add(a, uint32(ad+rc)))
	*(*int32)(unsafe.Add(a, uint32(ac+rc))) = PU
	rd = 24
	PV = *(*int32)(unsafe.Add(a, uint32(ad+rd)))
	*(*int32)(unsafe.Add(a, uint32(ac+rd))) = PV
	re = 28
	PW = *(*int32)(unsafe.Add(a, uint32(ad+re)))
	*(*int32)(unsafe.Add(a, uint32(ac+re))) = PW
	rf = 32
	rg = bN + rf
	rh = *(*int32)(unsafe.Add(a, uint32(ad+rf)))
	ri = q8 - gA
	if ri != 0 {
		q7 = rh
		bN = rg
		q8 = ri
		goto bl
	}
	gB = bM + rg
	gC = rh
p:
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	goto a3
bj:
	gx = gu
	qV = qU
	qW = gw
	qX = bL
	qY = gv
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = qW
	qZ = 1
	q0 = qX - qZ
	q1 = 4
	q2 = gx + q1
	gy = qY + q1
	q3 = *(*int32)(unsafe.Add(a, uint32(gy)))
	q4 = qV - qZ
	if q4 != 0 {
		gx = q2
		qV = q4
		qW = q3
		qX = q0
		qY = gy
		goto bm
	}
	bM = q2
	gz = q3
	q5 = q0
	q6 = gy
	goto bk
a4:
	q = O
	r = K
	goto b
aT:
	m.StepsLeft = b - 1
	Fn16568(m, l0, l1, l2, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PY = m.ExcPending
	if PY != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
aU:
	m.StepsLeft = b - 1
	Fn16567(m, l0, l1, l2, l3, l4, J)
	a = m.M
	b = m.StepsLeft
	PZ = m.ExcPending
	if PZ != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
V:
	if base.B2i32(uint32(l2*3+12) < uint32(l4<<2))&base.B2i32(300 <= uint32(l4)) == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if uint32(l4) <= 349 {
		goto bo
	}
	if uint32(l4) <= 449 {
		goto bp
	}
	Tg = base.I32_div_u_s(gE, int32(14))
	Nd = 120
	Ne = Tg*Nd + Nd
	Nf = int32(uint32(Ne) >> 1)
	if uint32(Ne) <= 61519 {
		goto bq
	}
	m.StepsLeft = b - 1
	Th = Fn16532(m, j, Nf+1756)
	a = m.M
	b = m.StepsLeft
	Ti = m.ExcPending
	if Ti != 0 {
		goto a
	}
	Nh = Th
br:
	m.StepsLeft = b - 1
	Fn16565(m, l0, l1, l2, l3, l4, Nh)
	a = m.M
	b = m.StepsLeft
	Tj = m.ExcPending
	if Tj != 0 {
		goto a
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(j)))
	if Ni == 0 {
		q = l0
		r = l2
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, Ni)
	a = m.M
	b = m.StepsLeft
	Tk = m.ExcPending
	if Tk != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	rn = l4 << 4
	ro = rn + 128
	if uint32(ro) <= 32512 {
		goto bs
	}
	m.StepsLeft = b - 1
	P1 = Fn16532(m, j, ro)
	a = m.M
	b = m.StepsLeft
	P2 = m.ExcPending
	if P2 != 0 {
		goto a
	}
	rp = j
	d = P1
bt:
	rq = l2 << 1
	gG = l4 * 5
	if uint32(gG) <= uint32(rq) {
		goto bu
	}
	s0 = l2 * 6
	s1 = l4 * 7
	if uint32(s0) < uint32(s1) {
		goto bv
	}
	if uint32(rq) < uint32(l4*3) {
		goto bw
	}
	if uint32(s0) < uint32(l4*11) {
		goto bx
	}
	if uint32(l4) <= 109 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn16559(m, l0, l1, l2, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	Tb = m.ExcPending
	if Tb != 0 {
		goto a
	}
	W = l0
	X = l2
c:
	Na = *(*int32)(unsafe.Add(a, uint32(j)))
	if Na == 0 {
		q = W
		r = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, Na)
	a = m.M
	b = m.StepsLeft
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	q = W
	r = X
	goto b
bs:
	gF = j - (rn+143)&-16
	m.G0 = gF
	rp = gF
	d = gF
	goto bt
bu:
	gH = l4 * 14 & -4
	if uint32(gH) <= 32512 {
		goto bz
	}
	m.StepsLeft = b - 1
	P3 = Fn16532(m, j, gH)
	a = m.M
	b = m.StepsLeft
	P4 = m.ExcPending
	if P4 != 0 {
		goto a
	}
	F = P3
bA:
	P = l4 << 1
	if uint32(l4) <= 109 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn16559(m, l0, l1, P, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	P6 = m.ExcPending
	if P6 != 0 {
		goto a
	}
bC:
	bP = P << 2
	rs = l1 + bP
	rt = l0 + bP
	gI = l2 - P
	if gG <= gI<<1 {
		goto bD
	}
	Q = gI
	R = rt
	gV = rs
bE:
	if Q < l4 {
		goto bF
	}
	m.StepsLeft = b - 1
	Qh = Fn16566(m, F, gV, Q, l3, l4)
	a = m.M
	b = m.StepsLeft
	Qi = m.ExcPending
	if Qi != 0 {
		goto a
	}
bG:
	sf = 0
	if l4 != 1 {
		goto bH
	}
	sq = R
	sr = R
	ss = F
	st = sf
bI:
	su = *(*int32)(unsafe.Add(a, uint32(ss)))
	Ql = *(*int32)(unsafe.Add(a, uint32(sr)))
	g1 = su + Ql
	sv = g1 + st
	*(*int32)(unsafe.Add(a, uint32(sq))) = sv
	sw = base.B2i32(uint32(g1) < uint32(su)) | base.B2i32(uint32(sv) < uint32(g1))
bJ:
	if Q != 0 {
		goto bK
	}
bL:
	hb = R + l4<<2
	sX = *(*int32)(unsafe.Add(a, uint32(hb)))
	sY = sX + sw
	*(*int32)(unsafe.Add(a, uint32(hb))) = sY
	if uint32(sX) <= uint32(sY) {
		goto bM
	}
	b4 = hb + 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(b4)))
	sZ = Qt + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sZ
	if sZ == 0 {
		b4 = b4 + 4
		goto bN
	}
	W = R
	X = Q
	goto c
bz:
	rr = rp - (gH+15)&-16
	m.G0 = rr
	F = rr
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn16558(m, l0, l1, P, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	P5 = m.ExcPending
	if P5 != 0 {
		goto a
	}
	goto bC
bD:
	ru = l4 << 3
	rv = 1
	gJ = 2
	rw = l4 << (uint(gJ) % 32)
	gK = F + rw
	rx = l0 + l4*12
	ry = 6
	rz = gI
	bQ = rx
	gL = rx + 4
	an = rt
	bR = rs
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(109 < uint32(l4)) == 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn16559(m, F, bR, P, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	P8 = m.ExcPending
	if P8 != 0 {
		goto a
	}
bQ:
	rA = an + rw
	rB = 0
	if l4 != 1 {
		goto bR
	}
	rM = an
	rN = an
	rO = F
	rP = rB
bS:
	rQ = *(*int32)(unsafe.Add(a, uint32(rO)))
	Qb = *(*int32)(unsafe.Add(a, uint32(rN)))
	gR = rQ + Qb
	rR = gR + rP
	*(*int32)(unsafe.Add(a, uint32(rM))) = rR
	rS = base.B2i32(uint32(gR) < uint32(rQ)) | base.B2i32(uint32(rR) < uint32(gR))
bT:
	Qc = *(*int32)(unsafe.Add(a, uint32(gK)))
	bV = -4
	rT = Qc
	rU = P - rv
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = 4
	*(*int32)(unsafe.Add(a, uint32(bV+bQ+rV))) = rT
	rW = rU - 1
	gS = *(*int32)(unsafe.Add(a, uint32(bV+gK+8)))
	bW = bV + rV
	if bW != (l4<<(uint(rv)%32)+ry)&ry<<(uint(gJ)%32) {
		bV = bW
		rT = gS
		rU = rW
		goto bU
	}
	rX = bW + bQ + 4
	if base.B2i32(uint32(P-gJ) < 7) == 0 {
		goto bV
	}
	r8 = rX
	r9 = gS
bW:
	*(*int32)(unsafe.Add(a, uint32(r8))) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(rA)))
	sb = sa + rS
	*(*int32)(unsafe.Add(a, uint32(rA))) = sb
	if uint32(sb) < uint32(sa) {
		goto bX
	}
bY:
	sd = bR + bP
	se = an + bP
	gU = rz - P
	if gG <= gU<<1 {
		rz = gU
		bQ = bQ + ru
		gL = gL + ru
		an = se
		bR = sd
		goto bO
	}
	Q = gU
	R = se
	gV = sd
	goto bE
bP:
	m.StepsLeft = b - 1
	Fn16558(m, F, bR, P, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	P7 = m.ExcPending
	if P7 != 0 {
		goto a
	}
	goto bQ
bR:
	bS = an
	bT = an
	bU = F
	rC = l4 & -2
	rD = rB
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bU)))
	P9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	gM = rE + P9
	rF = rD + gM
	*(*int32)(unsafe.Add(a, uint32(bS))) = rF
	gN = 4
	rG = *(*int32)(unsafe.Add(a, uint32(bU+gN)))
	Qa = *(*int32)(unsafe.Add(a, uint32(bT+gN)))
	gO = rG + Qa
	rH = gO + (base.B2i32(uint32(gM) < uint32(rE)) | base.B2i32(uint32(rF) < uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(bS+gN))) = rH
	gP = base.B2i32(uint32(gO) < uint32(rG)) | base.B2i32(uint32(rH) < uint32(gO))
	gQ = 8
	rI = bS + gQ
	rJ = bU + gQ
	rK = bT + gQ
	rL = rC - 2
	if rL != 0 {
		bS = rI
		bT = rK
		bU = rJ
		rC = rL
		rD = gP
		goto bZ
	}
	if l4&1 == 0 {
		rS = gP
		goto bT
	}
	rM = rI
	rN = rK
	rO = rJ
	rP = gP
	goto bS
bV:
	rY = 0
	aA = bW + gK + 4
	ao = rX
	rZ = gS
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = rZ
	r0 = 4
	Qd = *(*int32)(unsafe.Add(a, uint32(aA+r0)))
	*(*int32)(unsafe.Add(a, uint32(ao+r0))) = Qd
	gT = 8
	TR = *(*int64)(unsafe.Add(a, uint32(aA+gT)))
	*(*int64)(unsafe.Add(a, uint32(ao+gT))) = TR
	r1 = 16
	TS = *(*int64)(unsafe.Add(a, uint32(aA+r1)))
	*(*int64)(unsafe.Add(a, uint32(ao+r1))) = TS
	r2 = 24
	TT = *(*int64)(unsafe.Add(a, uint32(aA+r2)))
	*(*int64)(unsafe.Add(a, uint32(ao+r2))) = TT
	r3 = 32
	r4 = ao + r3
	r5 = aA + r3
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = rY + gT
	if rW != r7 {
		rY = r7
		aA = r5
		ao = r4
		rZ = r6
		goto b0
	}
	r8 = r4
	r9 = r6
	goto bW
bX:
	bX = gL
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(bX)))
	sc = Qe + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sc
	if sc == 0 {
		bX = bX + 4
		goto b1
	}
	goto bY
bF:
	m.StepsLeft = b - 1
	Qf = Fn16566(m, F, l3, l4, gV, Q)
	a = m.M
	b = m.StepsLeft
	Qg = m.ExcPending
	if Qg != 0 {
		goto a
	}
	goto bG
bH:
	bY = R
	bZ = R
	b0 = F
	sg = l4 & -2
	sh = sf
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	si = *(*int32)(unsafe.Add(a, uint32(b0)))
	Qj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gW = si + Qj
	sj = sh + gW
	*(*int32)(unsafe.Add(a, uint32(bY))) = sj
	gX = 4
	sk = *(*int32)(unsafe.Add(a, uint32(b0+gX)))
	Qk = *(*int32)(unsafe.Add(a, uint32(bZ+gX)))
	gY = sk + Qk
	sl = gY + (base.B2i32(uint32(gW) < uint32(si)) | base.B2i32(uint32(sj) < uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bY+gX))) = sl
	gZ = base.B2i32(uint32(gY) < uint32(sk)) | base.B2i32(uint32(sl) < uint32(gY))
	g0 = 8
	sm = bY + g0
	sn = b0 + g0
	so = bZ + g0
	sp = sg - 2
	if sp != 0 {
		bY = sm
		bZ = so
		b0 = sn
		sg = sp
		sh = gZ
		goto b2
	}
	if l4&1 == 0 {
		sw = gZ
		goto bJ
	}
	sq = sm
	sr = so
	ss = sn
	st = gZ
	goto bI
bK:
	sx = l4 << 2
	g2 = R + sx
	g3 = sx + F
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	b1 = Q - 1
	if b1 == 0 {
		g9 = g2
		ha = g4
		goto q
	}
	sy = b1 & 7
	if sy != 0 {
		goto b3
	}
	b2 = g2
	g7 = g4
	sJ = b1
	sK = g3
b4:
	if uint32(Q-2) < 7 {
		g9 = b2
		ha = g7
		goto q
	}
	sL = g7
	b3 = 0
	sM = sJ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = b2 + b3
	*(*int32)(unsafe.Add(a, uint32(ae))) = sL
	sN = 4
	af = b3 + sK
	Qm = *(*int32)(unsafe.Add(a, uint32(af+sN)))
	*(*int32)(unsafe.Add(a, uint32(ae+sN))) = Qm
	g8 = 8
	Qn = *(*int32)(unsafe.Add(a, uint32(af+g8)))
	*(*int32)(unsafe.Add(a, uint32(ae+g8))) = Qn
	sO = 12
	Qo = *(*int32)(unsafe.Add(a, uint32(af+sO)))
	*(*int32)(unsafe.Add(a, uint32(ae+sO))) = Qo
	sP = 16
	Qp = *(*int32)(unsafe.Add(a, uint32(af+sP)))
	*(*int32)(unsafe.Add(a, uint32(ae+sP))) = Qp
	sQ = 20
	Qq = *(*int32)(unsafe.Add(a, uint32(af+sQ)))
	*(*int32)(unsafe.Add(a, uint32(ae+sQ))) = Qq
	sR = 24
	Qr = *(*int32)(unsafe.Add(a, uint32(af+sR)))
	*(*int32)(unsafe.Add(a, uint32(ae+sR))) = Qr
	sS = 28
	Qs = *(*int32)(unsafe.Add(a, uint32(af+sS)))
	*(*int32)(unsafe.Add(a, uint32(ae+sS))) = Qs
	sT = 32
	sU = b3 + sT
	sV = *(*int32)(unsafe.Add(a, uint32(af+sT)))
	sW = sM - g8
	if sW != 0 {
		sL = sV
		b3 = sU
		sM = sW
		goto b5
	}
	g9 = b2 + sU
	ha = sV
q:
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	goto bL
b3:
	g5 = g2
	sz = sy
	sA = g4
	sB = b1
	sC = g3
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = sA
	sD = 1
	sE = sB - sD
	sF = 4
	sG = g5 + sF
	g6 = sC + sF
	sH = *(*int32)(unsafe.Add(a, uint32(g6)))
	sI = sz - sD
	if sI != 0 {
		g5 = sG
		sz = sI
		sA = sH
		sB = sE
		sC = g6
		goto b6
	}
	b2 = sG
	g7 = sH
	sJ = sE
	sK = g6
	goto b4
bM:
	W = R
	X = Q
	goto c
bv:
	m.StepsLeft = b - 1
	Fn16560(m, l0, l1, l2, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	W = l0
	X = l2
	goto c
bw:
	s2 = 1
	s3 = 2
	s4 = 3
	Qv = base.I32_div_u_s(l4-s2, s4)
	ap = l4 << (uint(s3) % 32)
	if ap <= l2*s4 {
		goto b7
	}
	o = Qv
b8:
	aB = 1
	e = o + aB
	s5 = 3
	hc = e * s5
	s6 = 2
	s7 = hc << (uint(s6) % 32)
	s8 = 12
	s9 = l0 + s7 + s8
	ta = 4
	tb = d + e<<(uint(ta)%32)
	tc = tb + 16
	aC = l2 - hc
	b5 = s7 + d + s8
	m.StepsLeft = b - 1
	Qw = Fn16561(m, s9, tc, l1, e, aC, b5)
	a = m.M
	b = m.StepsLeft
	td = e << (uint(s5) % 32)
	hd = d + td
	n = hd + 8
	aW = e << (uint(s6) % 32)
	S = n + aW
	aq = l3 + aW
	b6 = 31
	te = aq + aW
	tf = te - ta
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	he = tg << (uint(aB) % 32)
	hf = e - aB
	if hf == 0 {
		hi = he
		hj = S
		goto r
	}
	if hf&1 != 0 {
		goto b9
	}
	tk = tf
	hg = he
	hh = S
	tl = hf
ca:
	if e == 2 {
		hi = hg
		hj = hh
		goto r
	}
	tm = 8
	b7 = tk - tm
	tn = hg
	b8 = hh - tm
	to = tl
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = 4
	tq = *(*int32)(unsafe.Add(a, uint32(b7+tp)))
	*(*int32)(unsafe.Add(a, uint32(b8+tp))) = tn | int32(uint32(tq)>>(uint(b6)%32))
	tr = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = tq<<(uint(aB)%32) | int32(uint32(tr)>>(uint(b6)%32))
	ts = 8
	tt = b8 - ts
	tu = tr << (uint(aB) % 32)
	tv = to - 2
	if tv != 0 {
		b7 = b7 - ts
		tn = tu
		b8 = tt
		to = tv
		goto cb
	}
	hi = tu
	hj = tt + 8
r:
	*(*int32)(unsafe.Add(a, uint32(hj-4))) = hi
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(uint32(tg) >> (uint(b6) % 32))
	aX = td + l3
	tw = 1
	tx = e << (uint(tw) % 32)
	l = l4 - tx
	aY = 2
	b9 = 30
	ty = l << (uint(aY) % 32)
	hk = d + ty
	tz = aX + ty
	tA = tz - 4
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	hl = tB << (uint(aY) % 32)
	hm = l - tw
	if hm == 0 {
		hp = hl
		hq = hk
		goto s
	}
	if hm&1 != 0 {
		goto cc
	}
	tF = tA
	hn = hl
	ho = hk
	tG = hm
cd:
	if l == 2 {
		hp = hn
		hq = ho
		goto s
	}
	tH = 8
	ca = tF - tH
	tI = hn
	cb = ho - tH
	tJ = tG
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = 4
	tL = *(*int32)(unsafe.Add(a, uint32(ca+tK)))
	*(*int32)(unsafe.Add(a, uint32(cb+tK))) = tI | int32(uint32(tL)>>(uint(b9)%32))
	tM = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = tL<<(uint(aY)%32) | int32(uint32(tM)>>(uint(b9)%32))
	tN = 8
	tO = cb - tN
	tP = tM << (uint(aY) % 32)
	tQ = tJ - 2
	if tQ != 0 {
		ca = ca - tN
		tI = tP
		cb = tO
		tJ = tQ
		goto ce
	}
	hp = tP
	hq = tO + 8
s:
	*(*int32)(unsafe.Add(a, uint32(hq-4))) = hp
	tR = 0
	if l != 1 {
		goto cf
	}
	t2 = d
	t3 = d
	t4 = l3
	t5 = tR
cg:
	t6 = *(*int32)(unsafe.Add(a, uint32(t4)))
	Qz = *(*int32)(unsafe.Add(a, uint32(t3)))
	hw = t6 + Qz
	t7 = hw + t5
	*(*int32)(unsafe.Add(a, uint32(t2))) = t7
	t8 = base.B2i32(uint32(hw) < uint32(t6)) | base.B2i32(uint32(t7) < uint32(hw))
ch:
	t9 = int32(uint32(tB)>>(uint(b9)%32)) + t8
	if l == e {
		aF = t9
		goto d
	}
	ua = l << 2
	ub = *(*int32)(unsafe.Add(a, uint32(ua+l3)))
	uc = ub + t9
	*(*int32)(unsafe.Add(a, uint32(d+ua))) = uc
	cf = e - l
	if uint32(uc) < uint32(ub) {
		goto ci
	}
	uo = 0
	if base.B2i32(l3 == d)|base.B2i32(cf < 2) != 0 {
		aF = uo
		goto d
	}
	hD = 3
	up = o*hD - l4
	uq = up + 2
	ur = uq & hD
	if uint32(hD) <= uint32(up+1) {
		goto cj
	}
	ux = 1
ck:
	uy = ap + ux<<2 - o<<3 - 8
	uz = ur
	hG = uy + d
	hH = l3 + uy
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QG = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = QG
	uA = 4
	uB = uz - 1
	if uB != 0 {
		uz = uB
		hG = hG + uA
		hH = hH + uA
		goto cl
	}
cm:
	aF = uo
d:
	hI = 2
	uC = Qw & hI
	*(*int32)(unsafe.Add(a, uint32(d+aW))) = aF
	uD = l0 + tx<<(uint(hI)%32)
	hJ = uD + 8
	z = o + hI
	uE = 0
	if z != 1 {
		goto cn
	}
	uQ = hJ
	uR = d
	uS = n
	uT = uE
co:
	QJ = *(*int32)(unsafe.Add(a, uint32(uS)))
	QK = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = QJ + QK + uT
cp:
	uU = o + 3
	hO = o*12 + d + 20
	hP = o<<2 + d + 4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = uU - 1
	if uV <= 0 {
		goto t
	}
	uW = *(*int32)(unsafe.Add(a, uint32(hO)))
	uX = *(*int32)(unsafe.Add(a, uint32(hP)))
	uY = 4
	if uW == uX {
		uU = uV
		hO = hO - uY
		hP = hP - uY
		goto cq
	}
	if uint32(uW) < uint32(uX) {
		goto t
	}
	uZ = l0 + e<<2 + 4
	u0 = 0
	if z != 1 {
		goto cr
	}
	ve = uZ
	vf = n
	vg = d
	vh = u0
cs:
	QL = *(*int32)(unsafe.Add(a, uint32(vf)))
	QM = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = QL - QM - vh
ct:
	vB = uC ^ 2
cu:
	vC = l0 + aW<<2 + 16
	m.StepsLeft = b - 1
	QP = Fn16557(m, vC, b5, l1, e, aC, d)
	a = m.M
	b = m.StepsLeft
	vD = 0
	if l == vD {
		ar = vD
		goto u
	}
	vE = 0
	if l != 1 {
		goto cv
	}
	vP = n
	vQ = l3
	vR = aX
	vS = vE
cw:
	vT = *(*int32)(unsafe.Add(a, uint32(vR)))
	QS = *(*int32)(unsafe.Add(a, uint32(vQ)))
	h1 = vT + QS
	vU = h1 + vS
	*(*int32)(unsafe.Add(a, uint32(vP))) = vU
	vV = base.B2i32(uint32(h1) < uint32(vT)) | base.B2i32(uint32(vU) < uint32(h1))
cx:
	if vV == 0 {
		ar = l
		goto u
	}
	vW = l4 << 2
	if e < l {
		goto cy
	}
	vX = e
cz:
	h2 = l
	h3 = vW + d + 8
	h4 = vW - o<<3 + l3 - 8
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h2 == vX {
		ic = 1
		goto cB
	}
	QT = *(*int32)(unsafe.Add(a, uint32(h4)))
	vY = 1
	vZ = QT + vY
	*(*int32)(unsafe.Add(a, uint32(h3))) = vZ
	v0 = 4
	v1 = h2 + vY
	if vZ == 0 {
		h2 = v1
		h3 = h3 + v0
		h4 = h4 + v0
		goto cA
	}
	ar = v1
u:
	if base.B2i32(l3 == n)|base.B2i32(o < ar) != 0 {
		goto v
	}
	v2 = o - ar
	h5 = (v2 + 1) & 3
	if h5 != 0 {
		goto cC
	}
	h8 = ar
cD:
	if uint32(v2) < 3 {
		goto v
	}
	v7 = h8 << 2
	h9 = l3
	v8 = o - h8 + 1
	ia = d + o<<3
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = ia + v7
	ib = 16
	cu = h9 + v7
	QV = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct+ib))) = QV
	v9 = 4
	QW = *(*int32)(unsafe.Add(a, uint32(cu+v9)))
	*(*int32)(unsafe.Add(a, uint32(ct+20))) = QW
	QX = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	*(*int32)(unsafe.Add(a, uint32(ct+24))) = QX
	QY = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	*(*int32)(unsafe.Add(a, uint32(ct+28))) = QY
	wa = v8 - v9
	if wa != 0 {
		h9 = h9 + ib
		v8 = wa
		ia = ia + ib
		goto cE
	}
v:
	ic = 0
cB:
	wb = vB ^ QP&1
	*(*int32)(unsafe.Add(a, uint32(S))) = ic
	wc = l0 + e<<2
	wd = 0
	if e != 1 {
		goto cF
	}
	wo = l0
	wp = n
	wq = aq
	wr = wd
cG:
	ws = *(*int32)(unsafe.Add(a, uint32(wq)))
	Q1 = *(*int32)(unsafe.Add(a, uint32(wp)))
	ij = ws + Q1
	wt = ij + wr
	*(*int32)(unsafe.Add(a, uint32(wo))) = wt
	wu = base.B2i32(uint32(ij) < uint32(ws)) | base.B2i32(uint32(wt) < uint32(ij))
cH:
	*(*int32)(unsafe.Add(a, uint32(wc))) = wu + ic
	Q2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if Q2 != 0 {
		goto e
	}
	wv = o + 2
	ik = o<<3 + l3 + 4
	il = o*12 + d + 16
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = wv - 1
	if ww <= 0 {
		goto e
	}
	wx = *(*int32)(unsafe.Add(a, uint32(ik)))
	wy = *(*int32)(unsafe.Add(a, uint32(il)))
	wz = 4
	if wy == wx {
		wv = ww
		ik = ik - wz
		il = il - wz
		goto cI
	}
	if uint32(wx) < uint32(wy) {
		goto e
	}
	wA = 0
	if e != 1 {
		goto cJ
	}
	wO = n
	wP = aq
	wQ = n
	wR = wA
cK:
	Q3 = *(*int32)(unsafe.Add(a, uint32(wP)))
	Q4 = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = Q3 - Q4 - wR
cL:
	iu = wb ^ 1
cM:
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	Q6 = *(*int32)(unsafe.Add(a, uint32(S)))
	Q7 = *(*int32)(unsafe.Add(a, uint32(b5+e<<2)))
	m.StepsLeft = b - 1
	Fn16569(m, d, b5, n, Q6|Q7+e)
	a = m.M
	b = m.StepsLeft
	Q8 = m.ExcPending
	if Q8 != 0 {
		goto a
	}
	xc = 4
	g = hd + xc
	m.StepsLeft = b - 1
	Fn16569(m, g, tc, wc+xc, z)
	a = m.M
	b = m.StepsLeft
	Q9 = m.ExcPending
	if Q9 != 0 {
		goto a
	}
	h = tb + 8
	m.StepsLeft = b - 1
	Fn16569(m, h, s9, hJ, z)
	a = m.M
	b = m.StepsLeft
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16569(m, uD, vC, l0, z)
	a = m.M
	b = m.StepsLeft
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	xd = l1 + hc<<2
	xe = l0 + e*20
	if l < aC {
		goto cN
	}
	m.StepsLeft = b - 1
	Re = Fn16566(m, xe, aX, l, xd, aC)
	a = m.M
	b = m.StepsLeft
	Rf = m.ExcPending
	if Rf != 0 {
		goto a
	}
cO:
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, e)
	a = m.M
	b = m.StepsLeft
	Rg = m.ExcPending
	if Rg != 0 {
		goto a
	}
	t = l + aC
	xf = 1
	L = e << (uint(xf) % 32)
	f = L | xf
	if iu&2 != 0 {
		goto cP
	}
	xw = 0
	if f != 1 {
		goto cQ
	}
	xK = g
	xL = h
	xM = g
	xN = xw
cR:
	Rl = *(*int32)(unsafe.Add(a, uint32(xL)))
	Rm = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = Rl - Rm - xN
w:
	aG = 2
	aZ = 30
	Rn = *(*int32)(unsafe.Add(a, uint32(g)))
	iC = int32(uint32(Rn) >> (uint(aG) % 32))
	cK = f - 1
	if cK == 0 {
		iI = g
		iJ = iC
		goto x
	}
	xO = cK & 3
	if xO != 0 {
		goto cS
	}
	iF = g
	x0 = g
	iG = iC
	x1 = cK
cT:
	if uint32(f-2) < 3 {
		iI = iF
		iJ = iG
		goto x
	}
	aH = iF
	aI = x0 + 16
	x2 = iG
	x3 = x1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x4 = 12
	x5 = *(*int32)(unsafe.Add(a, uint32(aI-x4)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x5<<(uint(aZ)%32) + x2
	iH = 4
	x6 = 8
	x7 = *(*int32)(unsafe.Add(a, uint32(aI-x6)))
	*(*int32)(unsafe.Add(a, uint32(aH+iH))) = x7<<(uint(aZ)%32) | int32(uint32(x5)>>(uint(aG)%32))
	x8 = *(*int32)(unsafe.Add(a, uint32(aI-iH)))
	*(*int32)(unsafe.Add(a, uint32(aH+x6))) = x8<<(uint(aZ)%32) | int32(uint32(x7)>>(uint(aG)%32))
	x9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH+x4))) = x9<<(uint(aZ)%32) | int32(uint32(x8)>>(uint(aG)%32))
	ya = 16
	yb = aH + ya
	yc = int32(uint32(x9) >> (uint(aG) % 32))
	yd = x3 - iH
	if yd != 0 {
		aH = yb
		aI = aI + ya
		x2 = yc
		x3 = yd
		goto cU
	}
	iI = yb
	iJ = yc
x:
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ
	ye = 0
	if L != 1 {
		goto cV
	}
	yr = h
	ys = h
	yt = l0
	iO = ye
cW:
	yu = *(*int32)(unsafe.Add(a, uint32(ys)))
	yv = *(*int32)(unsafe.Add(a, uint32(yt)))
	yw = yu - yv
	*(*int32)(unsafe.Add(a, uint32(yr))) = yw - iO
	yx = base.B2i32(uint32(yu) < uint32(yv)) | base.B2i32(uint32(yw) < uint32(iO))
cX:
	yy = L << 2
	iP = h + yy
	Ro = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = Ro - yx
	as = 1
	a0 = 31
	Rp = *(*int32)(unsafe.Add(a, uint32(h)))
	iQ = int32(uint32(Rp) >> (uint(as) % 32))
	cO = f - as
	if cO == 0 {
		iW = h
		iX = iQ
		goto y
	}
	yz = cO & 3
	if yz != 0 {
		goto cY
	}
	iT = h
	yL = h
	iU = iQ
	yM = cO
cZ:
	if uint32(f-2) < 3 {
		iW = iT
		iX = iU
		goto y
	}
	aJ = iT
	aK = yL + 16
	yN = iU
	yO = yM
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yP = 12
	yQ = *(*int32)(unsafe.Add(a, uint32(aK-yP)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yQ<<(uint(a0)%32) + yN
	iV = 4
	yR = 8
	yS = *(*int32)(unsafe.Add(a, uint32(aK-yR)))
	*(*int32)(unsafe.Add(a, uint32(aJ+iV))) = yS<<(uint(a0)%32) | int32(uint32(yQ)>>(uint(as)%32))
	yT = *(*int32)(unsafe.Add(a, uint32(aK-iV)))
	*(*int32)(unsafe.Add(a, uint32(aJ+yR))) = yT<<(uint(a0)%32) | int32(uint32(yS)>>(uint(as)%32))
	yU = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ+yP))) = yU<<(uint(a0)%32) | int32(uint32(yT)>>(uint(as)%32))
	yV = 16
	yW = aJ + yV
	yX = int32(uint32(yU) >> (uint(as) % 32))
	yY = yO - iV
	if yY != 0 {
		aJ = yW
		aK = aK + yV
		yN = yX
		yO = yY
		goto c0
	}
	iW = yW
	iX = yX
y:
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	yZ = 0
	if f != 1 {
		goto c1
	}
	zd = h
	ze = h
	zf = g
	zg = yZ
c2:
	Rq = *(*int32)(unsafe.Add(a, uint32(ze)))
	Rr = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = Rq - Rr - zg
c3:
	at = 1
	a1 = 31
	Rs = *(*int32)(unsafe.Add(a, uint32(h)))
	i1 = int32(uint32(Rs) >> (uint(at) % 32))
	cS = f - at
	if cS == 0 {
		i7 = h
		i8 = i1
		goto z
	}
	zh = cS & 3
	if zh != 0 {
		goto c4
	}
	i4 = h
	zt = h
	i5 = i1
	zu = cS
c5:
	if uint32(f-2) < 3 {
		i7 = i4
		i8 = i5
		goto z
	}
	aL = i4
	aM = zt + 16
	zv = i5
	zw = zu
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zx = 12
	zy = *(*int32)(unsafe.Add(a, uint32(aM-zx)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = zy<<(uint(a1)%32) + zv
	i6 = 4
	zz = 8
	zA = *(*int32)(unsafe.Add(a, uint32(aM-zz)))
	*(*int32)(unsafe.Add(a, uint32(aL+i6))) = zA<<(uint(a1)%32) | int32(uint32(zy)>>(uint(at)%32))
	zB = *(*int32)(unsafe.Add(a, uint32(aM-i6)))
	*(*int32)(unsafe.Add(a, uint32(aL+zz))) = zB<<(uint(a1)%32) | int32(uint32(zA)>>(uint(at)%32))
	zC = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+zx))) = zC<<(uint(a1)%32) | int32(uint32(zB)>>(uint(at)%32))
	zD = 16
	zE = aL + zD
	zF = int32(uint32(zC) >> (uint(at) % 32))
	zG = zw - i6
	if zG != 0 {
		aL = zE
		aM = aM + zD
		zv = zF
		zw = zG
		goto c6
	}
	i7 = zE
	i8 = zF
z:
	*(*int32)(unsafe.Add(a, uint32(i7))) = i8
	cT = l0 + yy
	if iu&1 != 0 {
		goto c7
	}
	zX = 0
	if f != 1 {
		goto c8
	}
	Ab = d
	Ac = cT
	Ad = d
	Ae = zX
c9:
	Rx = *(*int32)(unsafe.Add(a, uint32(Ac)))
	Ry = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Rx - Ry - Ae
A:
	au = 1
	a2 = 31
	Rz = *(*int32)(unsafe.Add(a, uint32(d)))
	jg = int32(uint32(Rz) >> (uint(au) % 32))
	c0 = f - au
	if c0 == 0 {
		jm = d
		jn = jg
		goto B
	}
	Af = c0 & 3
	if Af != 0 {
		goto da
	}
	jj = d
	Ar = d
	jk = jg
	As = c0
db:
	if uint32(f-2) < 3 {
		jm = jj
		jn = jk
		goto B
	}
	aN = jj
	aO = Ar + 16
	At = jk
	Au = As
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Av = 12
	Aw = *(*int32)(unsafe.Add(a, uint32(aO-Av)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Aw<<(uint(a2)%32) + At
	jl = 4
	Ax = 8
	Ay = *(*int32)(unsafe.Add(a, uint32(aO-Ax)))
	*(*int32)(unsafe.Add(a, uint32(aN+jl))) = Ay<<(uint(a2)%32) | int32(uint32(Aw)>>(uint(au)%32))
	Az = *(*int32)(unsafe.Add(a, uint32(aO-jl)))
	*(*int32)(unsafe.Add(a, uint32(aN+Ax))) = Az<<(uint(a2)%32) | int32(uint32(Ay)>>(uint(au)%32))
	AA = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN+Av))) = AA<<(uint(a2)%32) | int32(uint32(Az)>>(uint(au)%32))
	AB = 16
	AC = aN + AB
	AD = int32(uint32(AA) >> (uint(au) % 32))
	AE = Au - jl
	if AE != 0 {
		aN = AC
		aO = aO + AB
		At = AD
		Au = AE
		goto dc
	}
	jm = AC
	jn = AD
B:
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	AF = 0
	if f != 1 {
		goto dd
	}
	AT = g
	AU = g
	AV = d
	AW = AF
de:
	RA = *(*int32)(unsafe.Add(a, uint32(AU)))
	RB = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = RA - RB - AW
df:
	AX = 0
	if AX < f {
		goto dg
	}
dh:
	A7 = L << 2
	s = l0 + A7
	A8 = 0
	if f != 1 {
		goto di
	}
	Bm = s
	Bn = s
	Bo = d
	Bp = A8
dj:
	RC = *(*int32)(unsafe.Add(a, uint32(Bn)))
	RD = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = RC - RD - Bp
dk:
	Bq = 0
	if L != 1 {
		goto dl
	}
	BD = s
	BE = s
	BF = l0
	jD = Bq
dm:
	BG = *(*int32)(unsafe.Add(a, uint32(BE)))
	BH = *(*int32)(unsafe.Add(a, uint32(BF)))
	BI = BG - BH
	*(*int32)(unsafe.Add(a, uint32(BD))) = BI - jD
	BJ = base.B2i32(uint32(BG) < uint32(BH)) | base.B2i32(uint32(BI) < uint32(jD))
dn:
	jE = s + A7
	RE = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = RE - BJ
	BK = 0
	if f != 1 {
		goto do
	}
	BY = h
	BZ = h
	B0 = s
	B1 = BK
dp:
	RF = *(*int32)(unsafe.Add(a, uint32(BZ)))
	RG = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BY))) = RF - RG - B1
dq:
	B2 = 0
	if B2 < f {
		goto dr
	}
ds:
	jN = e * 12
	T = l0 + jN
	ag = l0 + e<<2
	Cc = 0
	if f != 1 {
		goto dt
	}
	Cn = ag
	Co = ag
	Cp = d
	Cq = Cc
du:
	Cr = *(*int32)(unsafe.Add(a, uint32(Cp)))
	RJ = *(*int32)(unsafe.Add(a, uint32(Co)))
	jT = Cr + RJ
	Cs = jT + Cq
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cs
	Ct = base.B2i32(uint32(jT) < uint32(Cr)) | base.B2i32(uint32(Cs) < uint32(jT))
dv:
	Cu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Cv = Ct + Cu
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Cv
	if uint32(Cv) < uint32(Cu) {
		goto dw
	}
dx:
	G = l0 + e*20
	a3 = 2
	dl = 30
	Cx = t << (uint(a3) % 32)
	jU = d + Cx
	Cy = G + Cx
	Cz = Cy - 4
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	jV = CA << (uint(a3) % 32)
	jW = t - 1
	if jW == 0 {
		jZ = jV
		j0 = jU
		goto C
	}
	if jW&1 != 0 {
		goto dy
	}
	CE = Cz
	jX = jV
	jY = jU
	CF = jW
dz:
	if t == 2 {
		jZ = jX
		j0 = jY
		goto C
	}
	CG = 8
	dm = CE - CG
	CH = jX
	dn = jY - CG
	CI = CF
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CJ = 4
	CK = *(*int32)(unsafe.Add(a, uint32(dm+CJ)))
	*(*int32)(unsafe.Add(a, uint32(dn+CJ))) = CH | int32(uint32(CK)>>(uint(dl)%32))
	CL = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = CK<<(uint(a3)%32) | int32(uint32(CL)>>(uint(dl)%32))
	CM = 8
	CN = dn - CM
	CO = CL << (uint(a3) % 32)
	CP = CI - 2
	if CP != 0 {
		dm = dm - CM
		CH = CO
		dn = CN
		CI = CP
		goto dA
	}
	jZ = CO
	j0 = CN + 8
C:
	*(*int32)(unsafe.Add(a, uint32(j0-4))) = jZ
	CQ = 0
	if t != 1 {
		goto dB
	}
	C3 = g
	C4 = g
	C5 = d
	j5 = CQ
dC:
	C6 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C7 = *(*int32)(unsafe.Add(a, uint32(C5)))
	C8 = C6 - C7
	*(*int32)(unsafe.Add(a, uint32(C3))) = C8 - j5
	C9 = base.B2i32(uint32(C6) < uint32(C7)) | base.B2i32(uint32(C8) < uint32(j5))
dD:
	Da = t << 2
	Db = g + Da
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	Dd = int32(uint32(CA)>>(uint(dl)%32)) + C9
	*(*int32)(unsafe.Add(a, uint32(Db))) = Dc - Dd
	if uint32(Dc) < uint32(Dd) {
		goto dE
	}
dF:
	Df = 0
	if e != 1 {
		goto dG
	}
	Ds = ag
	Dt = ag
	Du = g
	ka = Df
dH:
	Dv = *(*int32)(unsafe.Add(a, uint32(Dt)))
	Dw = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dx = Dv - Dw
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Dx - ka
	kb = base.B2i32(uint32(Dv) < uint32(Dw)) | base.B2i32(uint32(Dx) < uint32(ka))
dI:
	Dy = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Dy - kb
	if uint32(Dy) < uint32(kb) {
		goto dJ
	}
dK:
	RL = *(*int32)(unsafe.Add(a, uint32(jE)))
	DA = 0
	if e != 1 {
		goto dL
	}
	DL = T
	DM = T
	DN = g
	DO = DA
dM:
	DP = *(*int32)(unsafe.Add(a, uint32(DN)))
	RO = *(*int32)(unsafe.Add(a, uint32(DM)))
	kh = DP + RO
	DQ = kh + DO
	*(*int32)(unsafe.Add(a, uint32(DL))) = DQ
	DR = base.B2i32(uint32(kh) < uint32(DP)) | base.B2i32(uint32(DQ) < uint32(kh))
dN:
	DS = 2
	RP = *(*int32)(unsafe.Add(a, uint32(g+L<<(uint(DS)%32))))
	A = l0 + e<<4
	DT = e << (uint(DS) % 32)
	DU = g + DT
	DV = 0
	if e != 1 {
		goto dO
	}
	D6 = A
	D7 = h
	D8 = DU
	D9 = DV
dP:
	Ea = *(*int32)(unsafe.Add(a, uint32(D8)))
	RS = *(*int32)(unsafe.Add(a, uint32(D7)))
	kn = Ea + RS
	Eb = kn + D9
	*(*int32)(unsafe.Add(a, uint32(D6))) = Eb
	Ec = base.B2i32(uint32(kn) < uint32(Ea)) | base.B2i32(uint32(Eb) < uint32(kn))
dQ:
	av = h + DT
	Ed = *(*int32)(unsafe.Add(a, uint32(av)))
	Ee = Ed + (RP + Ec)
	*(*int32)(unsafe.Add(a, uint32(av))) = Ee
	if uint32(Ee) < uint32(Ed) {
		goto dR
	}
dS:
	Eg = base.B2i32(t <= e)
	if Eg == 0 {
		goto dT
	}
	Ez = 0
	if t != 1 {
		goto dU
	}
	EK = G
	EL = G
	EM = av
	EN = Ez
dV:
	EO = *(*int32)(unsafe.Add(a, uint32(EM)))
	R0 = *(*int32)(unsafe.Add(a, uint32(EL)))
	kz = EO + R0
	EP = kz + EN
	*(*int32)(unsafe.Add(a, uint32(EK))) = EP
	EQ = base.B2i32(uint32(kz) < uint32(EO)) | base.B2i32(uint32(EP) < uint32(kz))
dW:
	aP = EQ
dX:
	dJ = RL + DR
	kA = t + e
	ER = 0
	if kA != 1 {
		goto dY
	}
	E4 = s
	E5 = s
	E6 = A
	kF = ER
dZ:
	E7 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E8 = *(*int32)(unsafe.Add(a, uint32(E6)))
	E9 = E7 - E8
	*(*int32)(unsafe.Add(a, uint32(E4))) = E9 - kF
	dN = base.B2i32(uint32(E7) < uint32(E8)) | base.B2i32(uint32(E9) < uint32(kF))
d0:
	dO = G + t<<2 - 4
	R1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 1
	if Eg == 0 {
		goto d1
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn = dJ + Fm
	*(*int32)(unsafe.Add(a, uint32(A))) = Fn
	if uint32(Fn) < uint32(Fm) {
		goto d2
	}
d3:
	Fp = t << 2
	Fq = T + Fp
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	Fs = aP + dN
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fr - Fs
	if uint32(Fs) <= uint32(Fr) {
		goto f
	}
	dV = Fp + jN + l0 + 4
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = Ft - 1
	if Ft == 0 {
		dV = dV + 4
		goto d4
	}
f:
	R5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = R1 + R5 - 1
	W = l0
	X = l2
	goto c
b7:
	o = (l2 - s2) >> (uint(s3) % 32)
	goto b8
b9:
	th = S - 4
	ti = te - 8
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = he | int32(uint32(tj)>>(uint(b6)%32))
	tk = ti
	hg = tj << (uint(aB) % 32)
	hh = th
	tl = e - 2
	goto ca
cc:
	tC = hk - 4
	tD = tz - 8
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = hl | int32(uint32(tE)>>(uint(b9)%32))
	tF = tD
	hn = tE << (uint(aY) % 32)
	ho = tC
	tG = l - 2
	goto cd
cf:
	cc = d
	cd = d
	ce = l3
	tS = l & -2
	tT = tR
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ce)))
	Qx = *(*int32)(unsafe.Add(a, uint32(cd)))
	hr = tU + Qx
	tV = tT + hr
	*(*int32)(unsafe.Add(a, uint32(cc))) = tV
	hs = 4
	tW = *(*int32)(unsafe.Add(a, uint32(ce+hs)))
	Qy = *(*int32)(unsafe.Add(a, uint32(cd+hs)))
	ht = tW + Qy
	tX = ht + (base.B2i32(uint32(hr) < uint32(tU)) | base.B2i32(uint32(tV) < uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(cc+hs))) = tX
	hu = base.B2i32(uint32(ht) < uint32(tW)) | base.B2i32(uint32(tX) < uint32(ht))
	hv = 8
	tY = cc + hv
	tZ = ce + hv
	t0 = cd + hv
	t1 = tS - 2
	if t1 != 0 {
		cc = tY
		cd = t0
		ce = tZ
		tS = t1
		tT = hu
		goto d5
	}
	if l&1 == 0 {
		t8 = hu
		goto ch
	}
	t2 = tY
	t3 = t0
	t4 = tZ
	t5 = hu
	goto cg
ci:
	cg = 1
	if cf <= cg {
		goto d6
	}
	ud = cf
d7:
	ue = o<<3 ^ -4
	hx = ue + l3
	hy = d + ue
	hz = fv
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hz == cg-ud {
		aF = cg
		goto d
	}
	QA = *(*int32)(unsafe.Add(a, uint32(hx+ap)))
	uf = 1
	ug = QA + uf
	*(*int32)(unsafe.Add(a, uint32(hy+ap))) = ug
	hA = hz - uf
	uh = 4
	ui = hy + uh
	uj = hx + uh
	if ug == 0 {
		hx = uj
		hy = ui
		hz = hA
		goto d8
	}
	uk = 0
	if base.B2i32(l3 == d)|base.B2i32(cf <= 1-hA) != 0 {
		aF = uk
		goto d
	}
	hB = uj + ap
	hC = ui + ap
	ul = l4 - o*3 - hA - 2
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QB = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = QB
	um = 4
	un = ul + 1
	if un != 0 {
		hB = hB + um
		hC = hC + um
		ul = un
		goto d9
	}
	aF = uk
	goto d
d6:
	ud = cg
	goto d7
cj:
	us = ap - o<<3 - 4
	aD = l3 + us
	aE = d + us
	hE = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QC = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = QC
	hF = 4
	QD = *(*int32)(unsafe.Add(a, uint32(aD+hF)))
	*(*int32)(unsafe.Add(a, uint32(aE+hF))) = QD
	ut = 8
	QE = *(*int32)(unsafe.Add(a, uint32(aD+ut)))
	*(*int32)(unsafe.Add(a, uint32(aE+ut))) = QE
	uu = 12
	QF = *(*int32)(unsafe.Add(a, uint32(aD+uu)))
	*(*int32)(unsafe.Add(a, uint32(aE+uu))) = QF
	uv = 16
	uw = hE + hF
	if uq&-4 != uw {
		aD = aD + uv
		aE = aE + uv
		hE = uw
		goto ea
	}
	if ur == 0 {
		goto cm
	}
	ux = hE + 5
	goto ck
cn:
	ch = hJ
	ci = d
	cj = n
	uF = z & -2
	uG = uE
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uH = *(*int32)(unsafe.Add(a, uint32(cj)))
	QH = *(*int32)(unsafe.Add(a, uint32(ci)))
	hK = uH + QH
	uI = uG + hK
	*(*int32)(unsafe.Add(a, uint32(ch))) = uI
	hL = 4
	uJ = *(*int32)(unsafe.Add(a, uint32(cj+hL)))
	QI = *(*int32)(unsafe.Add(a, uint32(ci+hL)))
	hM = uJ + QI
	uK = hM + (base.B2i32(uint32(hK) < uint32(uH)) | base.B2i32(uint32(uI) < uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ch+hL))) = uK
	uL = base.B2i32(uint32(hM) < uint32(uJ)) | base.B2i32(uint32(uK) < uint32(hM))
	hN = 8
	uM = ch + hN
	uN = cj + hN
	uO = ci + hN
	uP = uF - 2
	if uP != 0 {
		ch = uM
		ci = uO
		cj = uN
		uF = uP
		uG = uL
		goto eb
	}
	if z&1 == 0 {
		goto cp
	}
	uQ = uM
	uR = uO
	uS = uN
	uT = uL
	goto co
t:
	vi = l0 + e<<2 + 4
	vj = 0
	if z != 1 {
		goto ec
	}
	vx = vi
	vy = d
	vz = n
	vA = vj
ed:
	QN = *(*int32)(unsafe.Add(a, uint32(vy)))
	QO = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = QN - QO - vA
ee:
	vB = uC
	goto cu
cr:
	ck = uZ
	cl = n
	cm = d
	u1 = z & -2
	hQ = u0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	u3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	u4 = u2 - u3
	*(*int32)(unsafe.Add(a, uint32(ck))) = u4 - hQ
	hR = 4
	u5 = *(*int32)(unsafe.Add(a, uint32(cl+hR)))
	u6 = *(*int32)(unsafe.Add(a, uint32(cm+hR)))
	u7 = u5 - u6
	u8 = base.B2i32(uint32(u2) < uint32(u3)) | base.B2i32(uint32(u4) < uint32(hQ))
	*(*int32)(unsafe.Add(a, uint32(ck+hR))) = u7 - u8
	u9 = base.B2i32(uint32(u5) < uint32(u6)) | base.B2i32(uint32(u7) < uint32(u8))
	hS = 8
	va = ck + hS
	vb = cm + hS
	vc = cl + hS
	vd = u1 - 2
	if vd != 0 {
		ck = va
		cl = vc
		cm = vb
		u1 = vd
		hQ = u9
		goto ef
	}
	if z&1 == 0 {
		goto ct
	}
	ve = va
	vf = vc
	vg = vb
	vh = u9
	goto cs
ec:
	cn = vi
	co = d
	cp = n
	vk = z & -2
	hT = vj
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vl = *(*int32)(unsafe.Add(a, uint32(co)))
	vm = *(*int32)(unsafe.Add(a, uint32(cp)))
	vn = vl - vm
	*(*int32)(unsafe.Add(a, uint32(cn))) = vn - hT
	hU = 4
	vo = *(*int32)(unsafe.Add(a, uint32(co+hU)))
	vp = *(*int32)(unsafe.Add(a, uint32(cp+hU)))
	vq = vo - vp
	vr = base.B2i32(uint32(vl) < uint32(vm)) | base.B2i32(uint32(vn) < uint32(hT))
	*(*int32)(unsafe.Add(a, uint32(cn+hU))) = vq - vr
	vs = base.B2i32(uint32(vo) < uint32(vp)) | base.B2i32(uint32(vq) < uint32(vr))
	hV = 8
	vt = cn + hV
	vu = cp + hV
	vv = co + hV
	vw = vk - 2
	if vw != 0 {
		cn = vt
		co = vv
		cp = vu
		vk = vw
		hT = vs
		goto eg
	}
	if z&1 == 0 {
		goto ee
	}
	vx = vt
	vy = vv
	vz = vu
	vA = vs
	goto ed
cv:
	cq = n
	cr = l3
	cs = aX
	vF = l & -2
	vG = vE
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = *(*int32)(unsafe.Add(a, uint32(cs)))
	QQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	hW = vH + QQ
	vI = vG + hW
	*(*int32)(unsafe.Add(a, uint32(cq))) = vI
	hX = 4
	vJ = *(*int32)(unsafe.Add(a, uint32(cs+hX)))
	QR = *(*int32)(unsafe.Add(a, uint32(cr+hX)))
	hY = vJ + QR
	vK = hY + (base.B2i32(uint32(hW) < uint32(vH)) | base.B2i32(uint32(vI) < uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(cq+hX))) = vK
	hZ = base.B2i32(uint32(hY) < uint32(vJ)) | base.B2i32(uint32(vK) < uint32(hY))
	h0 = 8
	vL = cq + h0
	vM = cs + h0
	vN = cr + h0
	vO = vF - 2
	if vO != 0 {
		cq = vL
		cr = vN
		cs = vM
		vF = vO
		vG = hZ
		goto eh
	}
	if l&1 == 0 {
		vV = hZ
		goto cx
	}
	vP = vL
	vQ = vN
	vR = vM
	vS = hZ
	goto cw
cy:
	vX = l
	goto cz
cC:
	v3 = ar << 2
	h6 = l3 + v3
	h7 = v3 + o<<3 + d + 16
	v4 = h5
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QU = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = QU
	v5 = 4
	v6 = v4 - 1
	if v6 != 0 {
		h6 = h6 + v5
		h7 = h7 + v5
		v4 = v6
		goto ei
	}
	h8 = ar + h5
	goto cD
cF:
	cv = l0
	cw = n
	cx = aq
	we = e & -2
	wf = wd
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = *(*int32)(unsafe.Add(a, uint32(cx)))
	QZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	id = wg + QZ
	wh = wf + id
	*(*int32)(unsafe.Add(a, uint32(cv))) = wh
	ie = 4
	wi = *(*int32)(unsafe.Add(a, uint32(cx+ie)))
	Q0 = *(*int32)(unsafe.Add(a, uint32(cw+ie)))
	ig = wi + Q0
	wj = ig + (base.B2i32(uint32(id) < uint32(wg)) | base.B2i32(uint32(wh) < uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(cv+ie))) = wj
	ih = base.B2i32(uint32(ig) < uint32(wi)) | base.B2i32(uint32(wj) < uint32(ig))
	ii = 8
	wk = cv + ii
	wl = cx + ii
	wm = cw + ii
	wn = we - 2
	if wn != 0 {
		cv = wk
		cw = wm
		cx = wl
		we = wn
		wf = ih
		goto ej
	}
	if e&1 == 0 {
		wu = ih
		goto cH
	}
	wo = wk
	wp = wm
	wq = wl
	wr = ih
	goto cG
e:
	wS = 0
	if e != 1 {
		goto ek
	}
	w5 = n
	w6 = n
	w7 = aq
	it = wS
el:
	w8 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w9 = *(*int32)(unsafe.Add(a, uint32(w7)))
	xa = w8 - w9
	*(*int32)(unsafe.Add(a, uint32(w5))) = xa - it
	xb = base.B2i32(uint32(w8) < uint32(w9)) | base.B2i32(uint32(xa) < uint32(it))
em:
	Q5 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Q5 - xb
	iu = wb
	goto cM
cJ:
	cy = n
	cz = aq
	cA = n
	wB = e & -2
	im = wA
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = *(*int32)(unsafe.Add(a, uint32(cz)))
	wD = *(*int32)(unsafe.Add(a, uint32(cA)))
	wE = wC - wD
	*(*int32)(unsafe.Add(a, uint32(cy))) = wE - im
	in = 4
	wF = *(*int32)(unsafe.Add(a, uint32(cz+in)))
	wG = *(*int32)(unsafe.Add(a, uint32(cA+in)))
	wH = wF - wG
	wI = base.B2i32(uint32(wC) < uint32(wD)) | base.B2i32(uint32(wE) < uint32(im))
	*(*int32)(unsafe.Add(a, uint32(cy+in))) = wH - wI
	wJ = base.B2i32(uint32(wF) < uint32(wG)) | base.B2i32(uint32(wH) < uint32(wI))
	io = 8
	wK = cy + io
	wL = cA + io
	wM = cz + io
	wN = wB - 2
	if wN != 0 {
		cy = wK
		cz = wM
		cA = wL
		wB = wN
		im = wJ
		goto en
	}
	if e&1 == 0 {
		goto cL
	}
	wO = wK
	wP = wM
	wQ = wL
	wR = wJ
	goto cK
ek:
	cB = n
	cC = n
	cD = aq
	wT = e & -2
	ip = wS
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wU = *(*int32)(unsafe.Add(a, uint32(cC)))
	wV = *(*int32)(unsafe.Add(a, uint32(cD)))
	wW = wU - wV
	*(*int32)(unsafe.Add(a, uint32(cB))) = wW - ip
	iq = 4
	wX = *(*int32)(unsafe.Add(a, uint32(cC+iq)))
	wY = *(*int32)(unsafe.Add(a, uint32(cD+iq)))
	wZ = wX - wY
	w0 = base.B2i32(uint32(wU) < uint32(wV)) | base.B2i32(uint32(wW) < uint32(ip))
	*(*int32)(unsafe.Add(a, uint32(cB+iq))) = wZ - w0
	ir = base.B2i32(uint32(wX) < uint32(wY)) | base.B2i32(uint32(wZ) < uint32(w0))
	is = 8
	w1 = cB + is
	w2 = cD + is
	w3 = cC + is
	w4 = wT - 2
	if w4 != 0 {
		cB = w1
		cC = w3
		cD = w2
		wT = w4
		ip = ir
		goto eo
	}
	if e&1 == 0 {
		xb = ir
		goto em
	}
	w5 = w1
	w6 = w3
	w7 = w2
	it = ir
	goto el
cN:
	m.StepsLeft = b - 1
	Rc = Fn16566(m, xe, xd, aC, aX, l)
	a = m.M
	b = m.StepsLeft
	Rd = m.ExcPending
	if Rd != 0 {
		goto a
	}
	goto cO
cP:
	xg = 0
	if f != 1 {
		goto ep
	}
	xs = g
	xt = h
	xu = g
	xv = xg
eq:
	Rj = *(*int32)(unsafe.Add(a, uint32(xu)))
	Rk = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = Rj + Rk + xv
er:
	goto w
ep:
	cE = g
	cF = h
	cG = g
	xh = f & -2
	xi = xg
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xj = *(*int32)(unsafe.Add(a, uint32(cG)))
	Rh = *(*int32)(unsafe.Add(a, uint32(cF)))
	iv = xj + Rh
	xk = xi + iv
	*(*int32)(unsafe.Add(a, uint32(cE))) = xk
	iw = 4
	xl = *(*int32)(unsafe.Add(a, uint32(cG+iw)))
	Ri = *(*int32)(unsafe.Add(a, uint32(cF+iw)))
	ix = xl + Ri
	xm = ix + (base.B2i32(uint32(iv) < uint32(xj)) | base.B2i32(uint32(xk) < uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(cE+iw))) = xm
	xn = base.B2i32(uint32(ix) < uint32(xl)) | base.B2i32(uint32(xm) < uint32(ix))
	iy = 8
	xo = cE + iy
	xp = cG + iy
	xq = cF + iy
	xr = xh - 2
	if xr != 0 {
		cE = xo
		cF = xq
		cG = xp
		xh = xr
		xi = xn
		goto es
	}
	if f&1 == 0 {
		goto er
	}
	xs = xo
	xt = xq
	xu = xp
	xv = xn
	goto eq
cQ:
	cH = g
	cI = h
	cJ = g
	xx = f & -2
	iz = xw
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = *(*int32)(unsafe.Add(a, uint32(cI)))
	xz = *(*int32)(unsafe.Add(a, uint32(cJ)))
	xA = xy - xz
	*(*int32)(unsafe.Add(a, uint32(cH))) = xA - iz
	iA = 4
	xB = *(*int32)(unsafe.Add(a, uint32(cI+iA)))
	xC = *(*int32)(unsafe.Add(a, uint32(cJ+iA)))
	xD = xB - xC
	xE = base.B2i32(uint32(xy) < uint32(xz)) | base.B2i32(uint32(xA) < uint32(iz))
	*(*int32)(unsafe.Add(a, uint32(cH+iA))) = xD - xE
	xF = base.B2i32(uint32(xB) < uint32(xC)) | base.B2i32(uint32(xD) < uint32(xE))
	iB = 8
	xG = cH + iB
	xH = cJ + iB
	xI = cI + iB
	xJ = xx - 2
	if xJ != 0 {
		cH = xG
		cI = xI
		cJ = xH
		xx = xJ
		iz = xF
		goto et
	}
	if f&1 == 0 {
		goto w
	}
	xK = xG
	xL = xI
	xM = xH
	xN = xF
	goto cR
cS:
	iD = g
	xP = g
	xQ = xO
	xR = iC
	xS = cK
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = 4
	iE = xP + xT
	xU = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = xR + xU<<(uint(aZ)%32)
	xV = 1
	xW = xS - xV
	xX = iD + xT
	xY = int32(uint32(xU) >> (uint(aG) % 32))
	xZ = xQ - xV
	if xZ != 0 {
		iD = xX
		xP = iE
		xQ = xZ
		xR = xY
		xS = xW
		goto eu
	}
	iF = xX
	x0 = iE
	iG = xY
	x1 = xW
	goto cT
cV:
	cL = h
	cM = h
	cN = l0
	yf = L & -2
	iK = ye
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yg = *(*int32)(unsafe.Add(a, uint32(cM)))
	yh = *(*int32)(unsafe.Add(a, uint32(cN)))
	yi = yg - yh
	*(*int32)(unsafe.Add(a, uint32(cL))) = yi - iK
	iL = 4
	yj = *(*int32)(unsafe.Add(a, uint32(cM+iL)))
	yk = *(*int32)(unsafe.Add(a, uint32(cN+iL)))
	yl = yj - yk
	ym = base.B2i32(uint32(yg) < uint32(yh)) | base.B2i32(uint32(yi) < uint32(iK))
	*(*int32)(unsafe.Add(a, uint32(cL+iL))) = yl - ym
	iM = base.B2i32(uint32(yj) < uint32(yk)) | base.B2i32(uint32(yl) < uint32(ym))
	iN = 8
	yn = cL + iN
	yo = cN + iN
	yp = cM + iN
	yq = yf - 2
	if yq != 0 {
		cL = yn
		cM = yp
		cN = yo
		yf = yq
		iK = iM
		goto ev
	}
	if L&1 == 0 {
		yx = iM
		goto cX
	}
	yr = yn
	ys = yp
	yt = yo
	iO = iM
	goto cW
cY:
	iR = h
	yA = h
	yB = yz
	yC = iQ
	yD = cO
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yE = 4
	iS = yA + yE
	yF = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = yC + yF<<(uint(a0)%32)
	yG = 1
	yH = yD - yG
	yI = iR + yE
	yJ = int32(uint32(yF) >> (uint(as) % 32))
	yK = yB - yG
	if yK != 0 {
		iR = yI
		yA = iS
		yB = yK
		yC = yJ
		yD = yH
		goto ew
	}
	iT = yI
	yL = iS
	iU = yJ
	yM = yH
	goto cZ
c1:
	cP = h
	cQ = h
	cR = g
	y0 = f & -2
	iY = yZ
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	y2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	y3 = y1 - y2
	*(*int32)(unsafe.Add(a, uint32(cP))) = y3 - iY
	iZ = 4
	y4 = *(*int32)(unsafe.Add(a, uint32(cQ+iZ)))
	y5 = *(*int32)(unsafe.Add(a, uint32(cR+iZ)))
	y6 = y4 - y5
	y7 = base.B2i32(uint32(y1) < uint32(y2)) | base.B2i32(uint32(y3) < uint32(iY))
	*(*int32)(unsafe.Add(a, uint32(cP+iZ))) = y6 - y7
	y8 = base.B2i32(uint32(y4) < uint32(y5)) | base.B2i32(uint32(y6) < uint32(y7))
	i0 = 8
	y9 = cP + i0
	za = cR + i0
	zb = cQ + i0
	zc = y0 - 2
	if zc != 0 {
		cP = y9
		cQ = zb
		cR = za
		y0 = zc
		iY = y8
		goto ex
	}
	if f&1 == 0 {
		goto c3
	}
	zd = y9
	ze = zb
	zf = za
	zg = y8
	goto c2
c4:
	i2 = h
	zi = h
	zj = zh
	zk = i1
	zl = cS
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zm = 4
	i3 = zi + zm
	zn = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = zk + zn<<(uint(a1)%32)
	zo = 1
	zp = zl - zo
	zq = i2 + zm
	zr = int32(uint32(zn) >> (uint(at) % 32))
	zs = zj - zo
	if zs != 0 {
		i2 = zq
		zi = i3
		zj = zs
		zk = zr
		zl = zp
		goto ey
	}
	i4 = zq
	zt = i3
	i5 = zr
	zu = zp
	goto c5
c7:
	zH = 0
	if f != 1 {
		goto ez
	}
	zT = d
	zU = cT
	zV = d
	zW = zH
eA:
	Rv = *(*int32)(unsafe.Add(a, uint32(zV)))
	Rw = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zT))) = Rv + Rw + zW
eB:
	goto A
ez:
	cU = d
	cV = cT
	cW = d
	zI = f & -2
	zJ = zH
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = *(*int32)(unsafe.Add(a, uint32(cW)))
	Rt = *(*int32)(unsafe.Add(a, uint32(cV)))
	i9 = zK + Rt
	zL = zJ + i9
	*(*int32)(unsafe.Add(a, uint32(cU))) = zL
	ja = 4
	zM = *(*int32)(unsafe.Add(a, uint32(cW+ja)))
	Ru = *(*int32)(unsafe.Add(a, uint32(cV+ja)))
	jb = zM + Ru
	zN = jb + (base.B2i32(uint32(i9) < uint32(zK)) | base.B2i32(uint32(zL) < uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(cU+ja))) = zN
	zO = base.B2i32(uint32(jb) < uint32(zM)) | base.B2i32(uint32(zN) < uint32(jb))
	jc = 8
	zP = cU + jc
	zQ = cW + jc
	zR = cV + jc
	zS = zI - 2
	if zS != 0 {
		cU = zP
		cV = zR
		cW = zQ
		zI = zS
		zJ = zO
		goto eC
	}
	if f&1 == 0 {
		goto eB
	}
	zT = zP
	zU = zR
	zV = zQ
	zW = zO
	goto eA
c8:
	cX = d
	cY = cT
	cZ = d
	zY = f & -2
	jd = zX
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	z0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	z1 = zZ - z0
	*(*int32)(unsafe.Add(a, uint32(cX))) = z1 - jd
	je = 4
	z2 = *(*int32)(unsafe.Add(a, uint32(cY+je)))
	z3 = *(*int32)(unsafe.Add(a, uint32(cZ+je)))
	z4 = z2 - z3
	z5 = base.B2i32(uint32(zZ) < uint32(z0)) | base.B2i32(uint32(z1) < uint32(jd))
	*(*int32)(unsafe.Add(a, uint32(cX+je))) = z4 - z5
	z6 = base.B2i32(uint32(z2) < uint32(z3)) | base.B2i32(uint32(z4) < uint32(z5))
	jf = 8
	z7 = cX + jf
	z8 = cZ + jf
	z9 = cY + jf
	Aa = zY - 2
	if Aa != 0 {
		cX = z7
		cY = z9
		cZ = z8
		zY = Aa
		jd = z6
		goto eD
	}
	if f&1 == 0 {
		goto A
	}
	Ab = z7
	Ac = z9
	Ad = z8
	Ae = z6
	goto c9
da:
	jh = d
	Ag = d
	Ah = Af
	Ai = jg
	Aj = c0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = 4
	ji = Ag + Ak
	Al = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = Ai + Al<<(uint(a2)%32)
	Am = 1
	An = Aj - Am
	Ao = jh + Ak
	Ap = int32(uint32(Al) >> (uint(au) % 32))
	Aq = Ah - Am
	if Aq != 0 {
		jh = Ao
		Ag = ji
		Ah = Aq
		Ai = Ap
		Aj = An
		goto eE
	}
	jj = Ao
	Ar = ji
	jk = Ap
	As = An
	goto db
dd:
	c1 = g
	c2 = g
	c3 = d
	AG = f & -2
	jo = AF
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c2)))
	AI = *(*int32)(unsafe.Add(a, uint32(c3)))
	AJ = AH - AI
	*(*int32)(unsafe.Add(a, uint32(c1))) = AJ - jo
	jp = 4
	AK = *(*int32)(unsafe.Add(a, uint32(c2+jp)))
	AL = *(*int32)(unsafe.Add(a, uint32(c3+jp)))
	AM = AK - AL
	AN = base.B2i32(uint32(AH) < uint32(AI)) | base.B2i32(uint32(AJ) < uint32(jo))
	*(*int32)(unsafe.Add(a, uint32(c1+jp))) = AM - AN
	AO = base.B2i32(uint32(AK) < uint32(AL)) | base.B2i32(uint32(AM) < uint32(AN))
	jq = 8
	AP = c1 + jq
	AQ = c3 + jq
	AR = c2 + jq
	AS = AG - 2
	if AS != 0 {
		c1 = AP
		c2 = AR
		c3 = AQ
		AG = AS
		jo = AO
		goto eF
	}
	if f&1 == 0 {
		goto df
	}
	AT = AP
	AU = AR
	AV = AQ
	AW = AO
	goto de
dg:
	AY = 21845
	jr = g
	js = g
	AZ = f
	jt = AX
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(js)))
	c4 = 16
	c5 = int32(uint32(A0)>>(uint(c4)%32)) * AY
	A1 = 65535
	ju = A0 & A1 * AY
	jv = c5 + ju + int32(uint32(ju)>>(uint(c4)%32))
	A2 = jv<<(uint(c4)%32) | ju&A1
	A3 = jt - A2
	*(*int32)(unsafe.Add(a, uint32(jr))) = A3
	if uint32(jv) < uint32(c5) {
		goto eH
	}
	A4 = c5
eI:
	A5 = 4
	A6 = AZ - 1
	if A6 != 0 {
		jr = jr + A5
		js = js + A5
		AZ = A6
		jt = A3 - (int32(uint32(jv)>>(uint(c4)%32)) + A4) - base.B2i32(uint32(jt) < uint32(A2))
		goto eG
	}
	goto dh
eH:
	A4 = c5 + 65536
	goto eI
di:
	c6 = s
	c7 = s
	c8 = d
	A9 = f & -2
	jw = A8
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(c7)))
	Bb = *(*int32)(unsafe.Add(a, uint32(c8)))
	Bc = Ba - Bb
	*(*int32)(unsafe.Add(a, uint32(c6))) = Bc - jw
	jx = 4
	Bd = *(*int32)(unsafe.Add(a, uint32(c7+jx)))
	Be = *(*int32)(unsafe.Add(a, uint32(c8+jx)))
	Bf = Bd - Be
	Bg = base.B2i32(uint32(Ba) < uint32(Bb)) | base.B2i32(uint32(Bc) < uint32(jw))
	*(*int32)(unsafe.Add(a, uint32(c6+jx))) = Bf - Bg
	Bh = base.B2i32(uint32(Bd) < uint32(Be)) | base.B2i32(uint32(Bf) < uint32(Bg))
	jy = 8
	Bi = c6 + jy
	Bj = c8 + jy
	Bk = c7 + jy
	Bl = A9 - 2
	if Bl != 0 {
		c6 = Bi
		c7 = Bk
		c8 = Bj
		A9 = Bl
		jw = Bh
		goto eJ
	}
	if f&1 == 0 {
		goto dk
	}
	Bm = Bi
	Bn = Bk
	Bo = Bj
	Bp = Bh
	goto dj
dl:
	c9 = s
	da = s
	db = l0
	Br = L & -2
	jz = Bq
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(da)))
	Bt = *(*int32)(unsafe.Add(a, uint32(db)))
	Bu = Bs - Bt
	*(*int32)(unsafe.Add(a, uint32(c9))) = Bu - jz
	jA = 4
	Bv = *(*int32)(unsafe.Add(a, uint32(da+jA)))
	Bw = *(*int32)(unsafe.Add(a, uint32(db+jA)))
	Bx = Bv - Bw
	By = base.B2i32(uint32(Bs) < uint32(Bt)) | base.B2i32(uint32(Bu) < uint32(jz))
	*(*int32)(unsafe.Add(a, uint32(c9+jA))) = Bx - By
	jB = base.B2i32(uint32(Bv) < uint32(Bw)) | base.B2i32(uint32(Bx) < uint32(By))
	jC = 8
	Bz = c9 + jC
	BA = db + jC
	BB = da + jC
	BC = Br - 2
	if BC != 0 {
		c9 = Bz
		da = BB
		db = BA
		Br = BC
		jz = jB
		goto eK
	}
	if L&1 == 0 {
		BJ = jB
		goto dn
	}
	BD = Bz
	BE = BB
	BF = BA
	jD = jB
	goto dm
do:
	dc = h
	dd = h
	de = s
	BL = f & -2
	jF = BK
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BM = *(*int32)(unsafe.Add(a, uint32(dd)))
	BN = *(*int32)(unsafe.Add(a, uint32(de)))
	BO = BM - BN
	*(*int32)(unsafe.Add(a, uint32(dc))) = BO - jF
	jG = 4
	BP = *(*int32)(unsafe.Add(a, uint32(dd+jG)))
	BQ = *(*int32)(unsafe.Add(a, uint32(de+jG)))
	BR = BP - BQ
	BS = base.B2i32(uint32(BM) < uint32(BN)) | base.B2i32(uint32(BO) < uint32(jF))
	*(*int32)(unsafe.Add(a, uint32(dc+jG))) = BR - BS
	BT = base.B2i32(uint32(BP) < uint32(BQ)) | base.B2i32(uint32(BR) < uint32(BS))
	jH = 8
	BU = dc + jH
	BV = de + jH
	BW = dd + jH
	BX = BL - 2
	if BX != 0 {
		dc = BU
		dd = BW
		de = BV
		BL = BX
		jF = BT
		goto eL
	}
	if f&1 == 0 {
		goto dq
	}
	BY = BU
	BZ = BW
	B0 = BV
	B1 = BT
	goto dp
dr:
	B3 = 21845
	jI = h
	jJ = h
	B4 = f
	jK = B2
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	df = 16
	dg = int32(uint32(B5)>>(uint(df)%32)) * B3
	B6 = 65535
	jL = B5 & B6 * B3
	jM = dg + jL + int32(uint32(jL)>>(uint(df)%32))
	B7 = jM<<(uint(df)%32) | jL&B6
	B8 = jK - B7
	*(*int32)(unsafe.Add(a, uint32(jI))) = B8
	if uint32(jM) < uint32(dg) {
		goto eN
	}
	B9 = dg
eO:
	Ca = 4
	Cb = B4 - 1
	if Cb != 0 {
		jI = jI + Ca
		jJ = jJ + Ca
		B4 = Cb
		jK = B8 - (int32(uint32(jM)>>(uint(df)%32)) + B9) - base.B2i32(uint32(jK) < uint32(B7))
		goto eM
	}
	goto ds
eN:
	B9 = dg + 65536
	goto eO
dt:
	dh = ag
	di = ag
	dj = d
	Cd = f & -2
	Ce = Cc
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(dj)))
	RH = *(*int32)(unsafe.Add(a, uint32(di)))
	jO = Cf + RH
	Cg = Ce + jO
	*(*int32)(unsafe.Add(a, uint32(dh))) = Cg
	jP = 4
	Ch = *(*int32)(unsafe.Add(a, uint32(dj+jP)))
	RI = *(*int32)(unsafe.Add(a, uint32(di+jP)))
	jQ = Ch + RI
	Ci = jQ + (base.B2i32(uint32(jO) < uint32(Cf)) | base.B2i32(uint32(Cg) < uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(dh+jP))) = Ci
	jR = base.B2i32(uint32(jQ) < uint32(Ch)) | base.B2i32(uint32(Ci) < uint32(jQ))
	jS = 8
	Cj = dh + jS
	Ck = dj + jS
	Cl = di + jS
	Cm = Cd - 2
	if Cm != 0 {
		dh = Cj
		di = Cl
		dj = Ck
		Cd = Cm
		Ce = jR
		goto eP
	}
	if f&1 == 0 {
		Ct = jR
		goto dv
	}
	Cn = Cj
	Co = Cl
	Cp = Ck
	Cq = jR
	goto du
dw:
	dk = T + 8
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RK = *(*int32)(unsafe.Add(a, uint32(dk)))
	Cw = RK + 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Cw
	if Cw == 0 {
		dk = dk + 4
		goto eQ
	}
	goto dx
dy:
	CB = jU - 4
	CC = Cy - 8
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = jV | int32(uint32(CD)>>(uint(dl)%32))
	CE = CC
	jX = CD << (uint(a3) % 32)
	jY = CB
	CF = t - 2
	goto dz
dB:
	do = g
	dp = g
	dq = d
	CR = t & -2
	j1 = CQ
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CS = *(*int32)(unsafe.Add(a, uint32(dp)))
	CT = *(*int32)(unsafe.Add(a, uint32(dq)))
	CU = CS - CT
	*(*int32)(unsafe.Add(a, uint32(do))) = CU - j1
	j2 = 4
	CV = *(*int32)(unsafe.Add(a, uint32(dp+j2)))
	CW = *(*int32)(unsafe.Add(a, uint32(dq+j2)))
	CX = CV - CW
	CY = base.B2i32(uint32(CS) < uint32(CT)) | base.B2i32(uint32(CU) < uint32(j1))
	*(*int32)(unsafe.Add(a, uint32(do+j2))) = CX - CY
	j3 = base.B2i32(uint32(CV) < uint32(CW)) | base.B2i32(uint32(CX) < uint32(CY))
	j4 = 8
	CZ = do + j4
	C0 = dq + j4
	C1 = dp + j4
	C2 = CR - 2
	if C2 != 0 {
		do = CZ
		dp = C1
		dq = C0
		CR = C2
		j1 = j3
		goto eR
	}
	if t&1 == 0 {
		C9 = j3
		goto dD
	}
	C3 = CZ
	C4 = C1
	C5 = C0
	j5 = j3
	goto dC
dE:
	dr = g + Da + 4
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	De = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = De - 1
	if De == 0 {
		dr = dr + 4
		goto eS
	}
	goto dF
dG:
	ds = ag
	dt = ag
	du = g
	Dg = e & -2
	j6 = Df
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(dt)))
	Di = *(*int32)(unsafe.Add(a, uint32(du)))
	Dj = Dh - Di
	*(*int32)(unsafe.Add(a, uint32(ds))) = Dj - j6
	j7 = 4
	Dk = *(*int32)(unsafe.Add(a, uint32(dt+j7)))
	Dl = *(*int32)(unsafe.Add(a, uint32(du+j7)))
	Dm = Dk - Dl
	Dn = base.B2i32(uint32(Dh) < uint32(Di)) | base.B2i32(uint32(Dj) < uint32(j6))
	*(*int32)(unsafe.Add(a, uint32(ds+j7))) = Dm - Dn
	j8 = base.B2i32(uint32(Dk) < uint32(Dl)) | base.B2i32(uint32(Dm) < uint32(Dn))
	j9 = 8
	Do = ds + j9
	Dp = du + j9
	Dq = dt + j9
	Dr = Dg - 2
	if Dr != 0 {
		ds = Do
		dt = Dq
		du = Dp
		Dg = Dr
		j6 = j8
		goto eT
	}
	if e&1 == 0 {
		kb = j8
		goto dI
	}
	Ds = Do
	Dt = Dq
	Du = Dp
	ka = j8
	goto dH
dJ:
	dv = e<<3 + l0 + 4
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = Dz - 1
	if Dz == 0 {
		dv = dv + 4
		goto eU
	}
	goto dK
dL:
	dw = T
	dx = T
	dy = g
	DB = e & -2
	DC = DA
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DD = *(*int32)(unsafe.Add(a, uint32(dy)))
	RM = *(*int32)(unsafe.Add(a, uint32(dx)))
	kc = DD + RM
	DE = DC + kc
	*(*int32)(unsafe.Add(a, uint32(dw))) = DE
	kd = 4
	DF = *(*int32)(unsafe.Add(a, uint32(dy+kd)))
	RN = *(*int32)(unsafe.Add(a, uint32(dx+kd)))
	ke = DF + RN
	DG = ke + (base.B2i32(uint32(kc) < uint32(DD)) | base.B2i32(uint32(DE) < uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(dw+kd))) = DG
	kf = base.B2i32(uint32(ke) < uint32(DF)) | base.B2i32(uint32(DG) < uint32(ke))
	kg = 8
	DH = dw + kg
	DI = dy + kg
	DJ = dx + kg
	DK = DB - 2
	if DK != 0 {
		dw = DH
		dx = DJ
		dy = DI
		DB = DK
		DC = kf
		goto eV
	}
	if e&1 == 0 {
		DR = kf
		goto dN
	}
	DL = DH
	DM = DJ
	DN = DI
	DO = kf
	goto dM
dO:
	dz = A
	dA = h
	dB = DU
	DW = e & -2
	DX = DV
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DY = *(*int32)(unsafe.Add(a, uint32(dB)))
	RQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	ki = DY + RQ
	DZ = DX + ki
	*(*int32)(unsafe.Add(a, uint32(dz))) = DZ
	kj = 4
	D0 = *(*int32)(unsafe.Add(a, uint32(dB+kj)))
	RR = *(*int32)(unsafe.Add(a, uint32(dA+kj)))
	kk = D0 + RR
	D1 = kk + (base.B2i32(uint32(ki) < uint32(DY)) | base.B2i32(uint32(DZ) < uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(dz+kj))) = D1
	kl = base.B2i32(uint32(kk) < uint32(D0)) | base.B2i32(uint32(D1) < uint32(kk))
	km = 8
	D2 = dz + km
	D3 = dB + km
	D4 = dA + km
	D5 = DW - 2
	if D5 != 0 {
		dz = D2
		dA = D4
		dB = D3
		DW = D5
		DX = kl
		goto eW
	}
	if e&1 == 0 {
		Ec = kl
		goto dQ
	}
	D6 = D2
	D7 = D4
	D8 = D3
	D9 = kl
	goto dP
dR:
	dC = av + 4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RT = *(*int32)(unsafe.Add(a, uint32(dC)))
	Ef = RT + 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Ef
	if Ef == 0 {
		dC = dC + 4
		goto eX
	}
	goto dS
dT:
	RU = *(*int32)(unsafe.Add(a, uint32(iP)))
	Eh = 0
	if e != 1 {
		goto eY
	}
	Es = G
	Et = G
	Eu = av
	Ev = Eh
eZ:
	Ew = *(*int32)(unsafe.Add(a, uint32(Eu)))
	RX = *(*int32)(unsafe.Add(a, uint32(Et)))
	kt = Ew + RX
	Ex = kt + Ev
	*(*int32)(unsafe.Add(a, uint32(Es))) = Ex
	Ey = base.B2i32(uint32(kt) < uint32(Ew)) | base.B2i32(uint32(Ex) < uint32(kt))
e0:
	aP = RU + Ey
	goto dX
eY:
	dD = G
	dE = G
	dF = av
	Ei = e & -2
	Ej = Eh
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(dF)))
	RV = *(*int32)(unsafe.Add(a, uint32(dE)))
	ko = Ek + RV
	El = Ej + ko
	*(*int32)(unsafe.Add(a, uint32(dD))) = El
	kp = 4
	Em = *(*int32)(unsafe.Add(a, uint32(dF+kp)))
	RW = *(*int32)(unsafe.Add(a, uint32(dE+kp)))
	kq = Em + RW
	En = kq + (base.B2i32(uint32(ko) < uint32(Ek)) | base.B2i32(uint32(El) < uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(dD+kp))) = En
	kr = base.B2i32(uint32(kq) < uint32(Em)) | base.B2i32(uint32(En) < uint32(kq))
	ks = 8
	Eo = dD + ks
	Ep = dF + ks
	Eq = dE + ks
	Er = Ei - 2
	if Er != 0 {
		dD = Eo
		dE = Eq
		dF = Ep
		Ei = Er
		Ej = kr
		goto e1
	}
	if e&1 == 0 {
		Ey = kr
		goto e0
	}
	Es = Eo
	Et = Eq
	Eu = Ep
	Ev = kr
	goto eZ
dU:
	dG = G
	dH = G
	dI = av
	EA = t & -2
	EB = Ez
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EC = *(*int32)(unsafe.Add(a, uint32(dI)))
	RY = *(*int32)(unsafe.Add(a, uint32(dH)))
	ku = EC + RY
	ED = EB + ku
	*(*int32)(unsafe.Add(a, uint32(dG))) = ED
	kv = 4
	EE = *(*int32)(unsafe.Add(a, uint32(dI+kv)))
	RZ = *(*int32)(unsafe.Add(a, uint32(dH+kv)))
	kw = EE + RZ
	EF = kw + (base.B2i32(uint32(ku) < uint32(EC)) | base.B2i32(uint32(ED) < uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(dG+kv))) = EF
	kx = base.B2i32(uint32(kw) < uint32(EE)) | base.B2i32(uint32(EF) < uint32(kw))
	ky = 8
	EG = dG + ky
	EH = dI + ky
	EI = dH + ky
	EJ = EA - 2
	if EJ != 0 {
		dG = EG
		dH = EI
		dI = EH
		EA = EJ
		EB = kx
		goto e2
	}
	if t&1 == 0 {
		EQ = kx
		goto dW
	}
	EK = EG
	EL = EI
	EM = EH
	EN = kx
	goto dV
dY:
	dK = s
	dL = s
	dM = A
	ES = kA & -2
	kB = ER
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ET = *(*int32)(unsafe.Add(a, uint32(dL)))
	EU = *(*int32)(unsafe.Add(a, uint32(dM)))
	EV = ET - EU
	*(*int32)(unsafe.Add(a, uint32(dK))) = EV - kB
	kC = 4
	EW = *(*int32)(unsafe.Add(a, uint32(dL+kC)))
	EX = *(*int32)(unsafe.Add(a, uint32(dM+kC)))
	EY = EW - EX
	EZ = base.B2i32(uint32(ET) < uint32(EU)) | base.B2i32(uint32(EV) < uint32(kB))
	*(*int32)(unsafe.Add(a, uint32(dK+kC))) = EY - EZ
	kD = base.B2i32(uint32(EW) < uint32(EX)) | base.B2i32(uint32(EY) < uint32(EZ))
	kE = 8
	E0 = dK + kE
	E1 = dM + kE
	E2 = dL + kE
	E3 = ES - 2
	if E3 != 0 {
		dK = E0
		dL = E2
		dM = E1
		ES = E3
		kB = kD
		goto e3
	}
	if kA&1 == 0 {
		dN = kD
		goto d0
	}
	E4 = E0
	E5 = E2
	E6 = E1
	kF = kD
	goto dZ
d1:
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aP) < uint32(dJ) {
		goto e4
	}
	Fc = aP - dJ
	*(*int32)(unsafe.Add(a, uint32(A))) = dP - Fc
	if uint32(Fc) <= uint32(dP) {
		goto g
	}
	dR = A + 4
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = Fd - 1
	if Fd == 0 {
		dR = dR + 4
		goto e5
	}
g:
	Fe = t << 2
	Ff = T + Fe
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Ff))) = Fg - dN
	if uint32(Fg) < uint32(dN) {
		goto e6
	}
e7:
	Fi = G + e<<2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	Fk = Fj + aP
	*(*int32)(unsafe.Add(a, uint32(Fi))) = Fk
	if uint32(Fj) <= uint32(Fk) {
		goto f
	}
	dT = e*24 + l0 + 4
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(dT)))
	Fl = R3 + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Fl
	if Fl == 0 {
		dT = dT + 4
		goto e8
	}
	goto f
e4:
	Fa = dP + (dJ - aP)
	*(*int32)(unsafe.Add(a, uint32(A))) = Fa
	if uint32(dP) <= uint32(Fa) {
		goto g
	}
	dQ = A + 4
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	Fb = R2 + 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Fb
	if Fb == 0 {
		dQ = dQ + 4
		goto e9
	}
	goto g
e6:
	dS = Fe + jN + l0 + 4
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = Fh - 1
	if Fh == 0 {
		dS = dS + 4
		goto fa
	}
	goto e7
d2:
	dU = A + 4
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	Fo = R4 + 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Fo
	if Fo == 0 {
		dU = dU + 4
		goto fb
	}
	goto d3
bx:
	if base.B2i32(109 < uint32(l4))|base.B2i32(uint32(s1) <= uint32(l2<<2)) == 0 {
		goto fc
	}
	R7 = m.G0
	aQ = R7 - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 0
	Fu = 1
	Fv = 5
	R8 = base.I32_div_u_s(l2-Fu, Fv)
	Fw = 3
	R9 = base.I32_div_u_s(l4-Fu, Fw)
	if l4*Fv <= l2*Fw {
		goto fd
	}
	p = R9
fe:
	Fx = 1
	c = p + Fx
	kG = c << (uint(Fx) % 32)
	Fy = 2
	kH = c << (uint(Fy) % 32)
	B = l2 - kH
	u = p + Fy
	kI = u * 40
	if uint32(kI) <= 32512 {
		goto ff
	}
	m.StepsLeft = b - 1
	Sa = Fn16532(m, aQ+12, kI)
	a = m.M
	b = m.StepsLeft
	Sb = m.ExcPending
	if Sb != 0 {
		goto a
	}
	y = Sa
fg:
	i = l4 - kG
	FA = 2
	U = u << (uint(FA) % 32)
	dW = y + U
	kJ = 4
	m.StepsLeft = b - 1
	Sc = Fn16544(m, y, dW, kJ, l1, c, B, l0)
	a = m.M
	b = m.StepsLeft
	kK = U + dW
	kL = U + kK
	m.StepsLeft = b - 1
	Sd = Fn16546(m, kK, kL, kJ, l1, c, B, l0)
	a = m.M
	b = m.StepsLeft
	k = U + kL
	a4 = 1
	dX = 31
	FB = c << (uint(FA) % 32)
	kM = k + FB
	FC = l1 + FB
	FD = FC - kJ
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	kN = FE << (uint(a4) % 32)
	kO = c - a4
	if kO == 0 {
		kR = kN
		kS = kM
		goto D
	}
	if kO&1 != 0 {
		goto fh
	}
	FI = FD
	kP = kN
	kQ = kM
	FJ = kO
fi:
	if c == 2 {
		kR = kP
		kS = kQ
		goto D
	}
	FK = 8
	dY = FI - FK
	FL = kP
	dZ = kQ - FK
	FM = FJ
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FN = 4
	FO = *(*int32)(unsafe.Add(a, uint32(dY+FN)))
	*(*int32)(unsafe.Add(a, uint32(dZ+FN))) = FL | int32(uint32(FO)>>(uint(dX)%32))
	FP = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = FO<<(uint(a4)%32) | int32(uint32(FP)>>(uint(dX)%32))
	FQ = 8
	FR = dZ - FQ
	FS = FP << (uint(a4) % 32)
	FT = FM - 2
	if FT != 0 {
		dY = dY - FQ
		FL = FS
		dZ = FR
		FM = FT
		goto fj
	}
	kR = FS
	kS = FR + 8
D:
	*(*int32)(unsafe.Add(a, uint32(kS-4))) = kR
	FU = c << 2
	FV = l1 + FU
	FW = 0
	if c != 1 {
		goto fk
	}
	F7 = k
	F8 = k
	F9 = FV
	Ga = FW
fl:
	Gb = *(*int32)(unsafe.Add(a, uint32(F9)))
	Sg = *(*int32)(unsafe.Add(a, uint32(F8)))
	kY = Gb + Sg
	Gc = kY + Ga
	*(*int32)(unsafe.Add(a, uint32(F7))) = Gc
	Gd = base.B2i32(uint32(kY) < uint32(Gb)) | base.B2i32(uint32(Gc) < uint32(kY))
fm:
	aR = 1
	d3 = 31
	a5 = k + c<<2
	Ge = a5 - 4
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	kZ = Gf << (uint(aR) % 32)
	k0 = c - aR
	if k0 == 0 {
		k3 = kZ
		k4 = a5
		goto E
	}
	if k0&1 != 0 {
		goto fn
	}
	Gj = Ge
	k1 = kZ
	k2 = a5
	Gk = k0
fo:
	if c == 2 {
		k3 = k1
		k4 = k2
		goto E
	}
	Gl = 8
	d4 = Gj - Gl
	Gm = k1
	d5 = k2 - Gl
	Gn = Gk
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Go = 4
	Gp = *(*int32)(unsafe.Add(a, uint32(d4+Go)))
	*(*int32)(unsafe.Add(a, uint32(d5+Go))) = Gm | int32(uint32(Gp)>>(uint(d3)%32))
	Gq = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Gp<<(uint(aR)%32) | int32(uint32(Gq)>>(uint(d3)%32))
	Gr = 8
	Gs = d5 - Gr
	Gt = Gq << (uint(aR) % 32)
	Gu = Gn - 2
	if Gu != 0 {
		d4 = d4 - Gr
		Gm = Gt
		d5 = Gs
		Gn = Gu
		goto fp
	}
	k3 = Gt
	k4 = Gs + 8
E:
	*(*int32)(unsafe.Add(a, uint32(k4-4))) = k3
	Gv = kG << 2
	Gw = l1 + Gv
	Gx = 0
	if c != 1 {
		goto fq
	}
	GI = k
	GJ = k
	GK = Gw
	GL = Gx
fr:
	GM = *(*int32)(unsafe.Add(a, uint32(GK)))
	Sj = *(*int32)(unsafe.Add(a, uint32(GJ)))
	la = GM + Sj
	GN = la + GL
	*(*int32)(unsafe.Add(a, uint32(GI))) = GN
	GO = base.B2i32(uint32(la) < uint32(GM)) | base.B2i32(uint32(GN) < uint32(la))
fs:
	GP = 2
	a6 = 1
	d9 = 31
	a7 = k + c<<(uint(GP)%32)
	GQ = a7 - 4
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	lb = GR << (uint(a6) % 32)
	lc = c - a6
	if lc == 0 {
		lf = lb
		lg = a7
		goto F
	}
	if lc&1 != 0 {
		goto ft
	}
	GV = GQ
	ld = lb
	le = a7
	GW = lc
fu:
	if c == 2 {
		lf = ld
		lg = le
		goto F
	}
	GX = 8
	ea = GV - GX
	GY = ld
	eb = le - GX
	GZ = GW
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G1 = 4
	G2 = *(*int32)(unsafe.Add(a, uint32(ea+G1)))
	*(*int32)(unsafe.Add(a, uint32(eb+G1))) = GY | int32(uint32(G2)>>(uint(d9)%32))
	G3 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = G2<<(uint(a6)%32) | int32(uint32(G3)>>(uint(d9)%32))
	G4 = 8
	G5 = eb - G4
	G6 = G3 << (uint(a6) % 32)
	G7 = GZ - 2
	if G7 != 0 {
		ea = ea - G4
		GY = G6
		eb = G5
		GZ = G7
		goto fv
	}
	lf = G6
	lg = G5 + 8
F:
	*(*int32)(unsafe.Add(a, uint32(lg-4))) = lf
	G8 = l1 + c*12
	G9 = 0
	if c != 1 {
		goto fw
	}
	Hk = k
	Hl = k
	Hm = G8
	Hn = G9
fx:
	Ho = *(*int32)(unsafe.Add(a, uint32(Hm)))
	Sm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	lm = Ho + Sm
	Hp = lm + Hn
	*(*int32)(unsafe.Add(a, uint32(Hk))) = Hp
	Hq = base.B2i32(uint32(lm) < uint32(Ho)) | base.B2i32(uint32(Hp) < uint32(lm))
fy:
	aS = 1
	ef = 31
	a8 = k + c<<2
	Hr = a8 - 4
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	ln = Hs << (uint(aS) % 32)
	lo = c - aS
	if lo == 0 {
		lr = ln
		ls = a8
		goto G
	}
	if lo&1 != 0 {
		goto fz
	}
	Hw = Hr
	lp = ln
	lq = a8
	Hx = lo
fA:
	if c == 2 {
		lr = lp
		ls = lq
		goto G
	}
	Hy = 8
	eg = Hw - Hy
	Hz = lp
	eh = lq - Hy
	HA = Hx
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HB = 4
	HC = *(*int32)(unsafe.Add(a, uint32(eg+HB)))
	*(*int32)(unsafe.Add(a, uint32(eh+HB))) = Hz | int32(uint32(HC)>>(uint(ef)%32))
	HD = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = HC<<(uint(aS)%32) | int32(uint32(HD)>>(uint(ef)%32))
	HE = 8
	HF = eh - HE
	HG = HD << (uint(aS) % 32)
	HH = HA - 2
	if HH != 0 {
		eg = eg - HE
		Hz = HG
		eh = HF
		HA = HH
		goto fB
	}
	lr = HG
	ls = HF + 8
G:
	*(*int32)(unsafe.Add(a, uint32(ls-4))) = lr
	HI = 2
	v = k + U
	ei = l1 + kH<<(uint(HI)%32)
	HJ = 0
	if B == HJ {
		en = fv
		goto h
	}
	HK = 0
	if B != 1 {
		goto fC
	}
	HV = k
	HW = k
	HX = ei
	HY = HK
fD:
	HZ = *(*int32)(unsafe.Add(a, uint32(HX)))
	Sp = *(*int32)(unsafe.Add(a, uint32(HW)))
	ly = HZ + Sp
	H0 = ly + HY
	*(*int32)(unsafe.Add(a, uint32(HV))) = H0
	H1 = base.B2i32(uint32(ly) < uint32(HZ)) | base.B2i32(uint32(H0) < uint32(ly))
fE:
	if H1 == 0 {
		en = fv
		goto h
	}
	if c < B {
		goto fF
	}
	H2 = c
fG:
	em = l2<<2 + y + 16
	H3 = p<<2 + H2 - l2 + 5
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H4 = H3 - 1
	if H4 == 0 {
		en = 1
		goto h
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(em)))
	H5 = Sq + 1
	*(*int32)(unsafe.Add(a, uint32(em))) = H5
	if H5 == 0 {
		em = em + 4
		H3 = H4
		goto fH
	}
	en = 0
h:
	V = v + U
	H6 = Sd&1 | Sc&HI
	*(*int32)(unsafe.Add(a, uint32(k+FU))) = en + (((int32(uint32(FE)>>(uint(dX)%32))+Gd)<<(uint(aR)%32)+int32(uint32(Gf)>>(uint(d3)%32))+GO)<<(uint(GP)%32) + (int32(uint32(GR)>>(uint(d9)%32))+Hq)<<(uint(aS)%32) + int32(uint32(Hs)>>(uint(ef)%32)))
	aw = l3 + Gv
	if i == 0 {
		a9 = HJ
		goto H
	}
	H7 = 0
	if i != 1 {
		goto fI
	}
	Ii = v
	Ij = l3
	Ik = aw
	Il = H7
fJ:
	Im = *(*int32)(unsafe.Add(a, uint32(Ik)))
	St = *(*int32)(unsafe.Add(a, uint32(Ij)))
	lE = Im + St
	In = lE + Il
	*(*int32)(unsafe.Add(a, uint32(Ii))) = In
	Io = base.B2i32(uint32(lE) < uint32(Im)) | base.B2i32(uint32(In) < uint32(lE))
fK:
	if Io == 0 {
		a9 = i
		goto H
	}
	Ip = l4 << 2
	if c < i {
		goto fL
	}
	Iq = c
fM:
	lF = i
	lG = Ip + p*12 + y + 32
	lH = Ip - p<<3 + l3 - 8
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lF == Iq {
		goto fO
	}
	Su = *(*int32)(unsafe.Add(a, uint32(lH)))
	Ir = 1
	Is = Su + Ir
	*(*int32)(unsafe.Add(a, uint32(lG))) = Is
	It = 4
	Iu = lF + Ir
	if Is == 0 {
		lF = Iu
		lG = lG + It
		lH = lH + It
		goto fN
	}
	a9 = Iu
H:
	if base.B2i32(l3 == v)|base.B2i32(p < a9) != 0 {
		goto I
	}
	Iv = (c - a9) << 2
	if Iv == 0 {
		goto I
	}
	Iw = a9 << 2
	base.MemoryCopy(m, Iw+(y+p*20)+40, Iw+l3, Iv)
I:
	lI = 0
	Ix = c << 2
	er = v + Ix
	*(*int32)(unsafe.Add(a, uint32(er))) = lI
	Iy = Ix + l3
	lJ = p<<3 + l3 + 4
	lK = p*24 + y + 40
	Iz = u
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IA = Iz - 1
	if IA <= 0 {
		lO = lI
		lP = er
		goto i
	}
	IB = *(*int32)(unsafe.Add(a, uint32(lJ)))
	IC = *(*int32)(unsafe.Add(a, uint32(lK)))
	ID = 4
	if IB == IC {
		lJ = lJ - ID
		lK = lK - ID
		Iz = IA
		goto fP
	}
	if uint32(IB) < uint32(IC) {
		lO = lI
		lP = er
		goto i
	}
	IE = 0
	if c != 1 {
		goto fQ
	}
	IS = V
	IT = Iy
	IU = v
	IV = IE
fR:
	Sv = *(*int32)(unsafe.Add(a, uint32(IT)))
	Sw = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(IS))) = Sv - Sw - IV
fS:
	IW = 2
	*(*int32)(unsafe.Add(a, uint32(V+c<<(uint(IW)%32)))) = 0
	lV = H6 ^ IW
	ey = er
fT:
	w = U + V
	ba = l3 + c<<2
	Jl = 0
	if c != 1 {
		goto fU
	}
	Jw = v
	Jx = v
	Jy = ba
	Jz = Jl
fV:
	JA = *(*int32)(unsafe.Add(a, uint32(Jy)))
	Sz = *(*int32)(unsafe.Add(a, uint32(Jx)))
	l6 = JA + Sz
	JB = l6 + Jz
	*(*int32)(unsafe.Add(a, uint32(Jw))) = JB
	JC = base.B2i32(uint32(l6) < uint32(JA)) | base.B2i32(uint32(JB) < uint32(l6))
fW:
	SA = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = JC + SA
	eC = 0
	bb = 2
	eD = 30
	JD = i << (uint(bb) % 32)
	l7 = l0 + JD
	JE = aw + JD
	JF = JE - 4
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	l8 = JG << (uint(bb) % 32)
	l9 = i - 1
	if l9 == eC {
		mc = l8
		md = l7
		goto J
	}
	if l9&1 != 0 {
		goto fX
	}
	JK = JF
	ma = l8
	mb = l7
	JL = l9
fY:
	if i == 2 {
		mc = ma
		md = mb
		goto J
	}
	JM = 8
	eE = JK - JM
	JN = ma
	eF = mb - JM
	JO = JL
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JP = 4
	JQ = *(*int32)(unsafe.Add(a, uint32(eE+JP)))
	*(*int32)(unsafe.Add(a, uint32(eF+JP))) = JN | int32(uint32(JQ)>>(uint(eD)%32))
	JR = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = JQ<<(uint(bb)%32) | int32(uint32(JR)>>(uint(eD)%32))
	JS = 8
	JT = eF - JS
	JU = JR << (uint(bb) % 32)
	JV = JO - 2
	if JV != 0 {
		eE = eE - JS
		JN = JU
		eF = JT
		JO = JV
		goto fZ
	}
	mc = JU
	md = JT + 8
J:
	*(*int32)(unsafe.Add(a, uint32(md-4))) = mc
	JW = 0
	if i == JW {
		bc = JW
		goto K
	}
	JX = 0
	if i != 1 {
		goto f0
	}
	J8 = w
	J9 = l3
	Ka = l0
	Kb = JX
f1:
	Kc = *(*int32)(unsafe.Add(a, uint32(Ka)))
	SD = *(*int32)(unsafe.Add(a, uint32(J9)))
	mj = Kc + SD
	Kd = mj + Kb
	*(*int32)(unsafe.Add(a, uint32(J8))) = Kd
	Ke = base.B2i32(uint32(mj) < uint32(Kc)) | base.B2i32(uint32(Kd) < uint32(mj))
f2:
	if Ke == 0 {
		bc = i
		goto K
	}
	Kf = l4 << 2
	if c < i {
		goto f3
	}
	Kg = c
f4:
	mk = Kf + p*20 + y + 48
	ml = i
	mm = Kf - p<<3 + l3 - 8
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ml == Kg {
		goto f6
	}
	SE = *(*int32)(unsafe.Add(a, uint32(mm)))
	Kh = 1
	Ki = SE + Kh
	*(*int32)(unsafe.Add(a, uint32(mk))) = Ki
	Kj = 4
	Kk = ml + Kh
	if Ki == 0 {
		mk = mk + Kj
		ml = Kk
		mm = mm + Kj
		goto f5
	}
	bc = Kk
K:
	if base.B2i32(l3 == w)|base.B2i32(p < bc) != 0 {
		eJ = eC
		goto j
	}
	Kl = (c - bc) << 2
	if Kl == 0 {
		eJ = eC
		goto j
	}
	Km = bc << 2
	base.MemoryCopy(m, Km+(y+p*28)+56, l3+Km, Kl)
	eJ = eC
j:
	Kn = 2
	Ko = c << (uint(Kn) % 32)
	*(*int32)(unsafe.Add(a, uint32(w+Ko))) = eJ
	Kp = w + i<<(uint(Kn)%32)
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)))
	Kr = Kq + int32(uint32(JG)>>(uint(eD)%32))
	*(*int32)(unsafe.Add(a, uint32(Kp))) = Kr
	if uint32(Kr) < uint32(Kq) {
		goto f7
	}
f8:
	aT = w + U
	C = aT + U
	bd = 1
	eL = 31
	Kt = c << 2
	mn = l0 + Kt
	Ku = ba + Kt
	Kv = Ku - 4
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	mo = Kw << (uint(bd) % 32)
	mp = c - bd
	if mp == 0 {
		ms = mo
		mt = mn
		goto L
	}
	if mp&1 != 0 {
		goto f9
	}
	KA = Kv
	mq = mo
	mr = mn
	KB = mp
ga:
	if c == 2 {
		ms = mq
		mt = mr
		goto L
	}
	KC = 8
	eM = KA - KC
	KD = mq
	eN = mr - KC
	KE = KB
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KF = 4
	KG = *(*int32)(unsafe.Add(a, uint32(eM+KF)))
	*(*int32)(unsafe.Add(a, uint32(eN+KF))) = KD | int32(uint32(KG)>>(uint(eL)%32))
	KH = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = KG<<(uint(bd)%32) | int32(uint32(KH)>>(uint(eL)%32))
	KI = 8
	KJ = eN - KI
	KK = KH << (uint(bd) % 32)
	KL = KE - 2
	if KL != 0 {
		eM = eM - KI
		KD = KK
		eN = KJ
		KE = KL
		goto gb
	}
	ms = KK
	mt = KJ + 8
L:
	*(*int32)(unsafe.Add(a, uint32(mt-4))) = ms
	*(*int32)(unsafe.Add(a, uint32(l0+Ko))) = int32(uint32(Kw) >> (uint(eL) % 32))
	mu = p<<2 + l0 + 4
	mv = p<<5 + y + 60
	KM = p + 3
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KN = KM - 1
	if KN <= 0 {
		goto M
	}
	KO = *(*int32)(unsafe.Add(a, uint32(mu)))
	KP = *(*int32)(unsafe.Add(a, uint32(mv)))
	KQ = 4
	if KO == KP {
		mu = mu - KQ
		mv = mv - KQ
		KM = KN
		goto gc
	}
	if uint32(KO) < uint32(KP) {
		goto M
	}
	KR = 0
	if u != 1 {
		goto gd
	}
	K5 = aT
	K6 = l0
	K7 = w
	K8 = KR
ge:
	SG = *(*int32)(unsafe.Add(a, uint32(K6)))
	SH = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K5))) = SG - SH - K8
gf:
	Lr = lV ^ 1
gg:
	Ls = 0
	if u != 1 {
		goto gh
	}
	LE = w
	LF = w
	LG = l0
	LH = Ls
gi:
	SM = *(*int32)(unsafe.Add(a, uint32(LG)))
	SN = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = SM + SN + LH
gj:
	be = 1
	eX = 31
	LI = c << 2
	mG = C + LI
	LJ = l3 + LI
	LK = LJ - 4
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	mH = LL << (uint(be) % 32)
	mI = c - be
	if mI == 0 {
		mL = mH
		mM = mG
		goto N
	}
	if mI&1 != 0 {
		goto gk
	}
	LP = LK
	mJ = mH
	mK = mG
	LQ = mI
gl:
	if c == 2 {
		mL = mJ
		mM = mK
		goto N
	}
	LR = 8
	eY = LP - LR
	LS = mJ
	eZ = mK - LR
	LT = LQ
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LU = 4
	LV = *(*int32)(unsafe.Add(a, uint32(eY+LU)))
	*(*int32)(unsafe.Add(a, uint32(eZ+LU))) = LS | int32(uint32(LV)>>(uint(eX)%32))
	LW = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = LV<<(uint(be)%32) | int32(uint32(LW)>>(uint(eX)%32))
	LX = 8
	LY = eZ - LX
	LZ = LW << (uint(be) % 32)
	L0 = LT - 2
	if L0 != 0 {
		eY = eY - LX
		LS = LZ
		eZ = LY
		LT = L0
		goto gm
	}
	mL = LZ
	mM = LY + 8
N:
	*(*int32)(unsafe.Add(a, uint32(mM-4))) = mL
	L3 = 0
	if c != 1 {
		goto gn
	}
	Mh = C
	Mi = C
	Mj = ba
	Mk = L3
gp:
	Ml = *(*int32)(unsafe.Add(a, uint32(Mj)))
	SQ = *(*int32)(unsafe.Add(a, uint32(Mi)))
	mS = Ml + SQ
	Mm = mS + Mk
	*(*int32)(unsafe.Add(a, uint32(Mh))) = Mm
	Mn = base.B2i32(uint32(mS) < uint32(Ml)) | base.B2i32(uint32(Mm) < uint32(mS))
gq:
	aU = 1
	e3 = 31
	bf = C + c<<2
	Mo = bf - 4
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	mT = Mp << (uint(aU) % 32)
	mU = c - aU
	if mU == 0 {
		mX = mT
		mY = bf
		goto O
	}
	if mU&1 != 0 {
		goto gr
	}
	Mt = Mo
	mV = mT
	mW = bf
	Mu = mU
gs:
	if c == 2 {
		mX = mV
		mY = mW
		goto O
	}
	Mv = 8
	e4 = Mt - Mv
	Mw = mV
	e5 = mW - Mv
	Mx = Mu
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	My = 4
	Mz = *(*int32)(unsafe.Add(a, uint32(e4+My)))
	*(*int32)(unsafe.Add(a, uint32(e5+My))) = Mw | int32(uint32(Mz)>>(uint(e3)%32))
	MA = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = Mz<<(uint(aU)%32) | int32(uint32(MA)>>(uint(e3)%32))
	MB = 8
	MC = e5 - MB
	MD = MA << (uint(aU) % 32)
	ME = Mx - 2
	if ME != 0 {
		e4 = e4 - MB
		Mw = MD
		e5 = MC
		Mx = ME
		goto gt
	}
	mX = MD
	mY = MC + 8
O:
	*(*int32)(unsafe.Add(a, uint32(mY-4))) = mX
	mZ = 0
	if i == mZ {
		fa = mZ
		goto k
	}
	MF = 0
	if i != 1 {
		goto gu
	}
	MQ = C
	MR = C
	MS = aw
	MT = MF
gv:
	MU = *(*int32)(unsafe.Add(a, uint32(MS)))
	ST = *(*int32)(unsafe.Add(a, uint32(MR)))
	m5 = MU + ST
	MV = m5 + MT
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MV
	MW = base.B2i32(uint32(m5) < uint32(MU)) | base.B2i32(uint32(MV) < uint32(m5))
gw:
	if MW == 0 {
		fa = mZ
		goto k
	}
	MX = 1
	if c < i {
		goto gx
	}
	MY = c
gy:
	MZ = p<<(uint(MX)%32) + MY - l4 + 3
	e9 = p*28 + l4<<2 + y - -64
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M0 = MZ - 1
	if M0 == 0 {
		fa = MX
		goto k
	}
	SU = *(*int32)(unsafe.Add(a, uint32(e9)))
	M1 = SU + 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = M1
	if M1 == 0 {
		MZ = M0
		e9 = e9 + 4
		goto gz
	}
	fa = 0
k:
	fb = c << 2
	*(*int32)(unsafe.Add(a, uint32(C+fb))) = fa + ((int32(uint32(LL)>>(uint(eX)%32))+Mn)<<(uint(aU)%32) + int32(uint32(Mp)>>(uint(e3)%32)))
	m.StepsLeft = b - 1
	Fn16569(m, d, kK, w, u)
	a = m.M
	b = m.StepsLeft
	SV = m.ExcPending
	if SV != 0 {
		goto a
	}
	fc = kG << 2
	M2 = d + fc + 4
	m.StepsLeft = b - 1
	Fn16569(m, M2, kL, aT, u)
	a = m.M
	b = m.StepsLeft
	SW = m.ExcPending
	if SW != 0 {
		goto a
	}
	M3 = d + kH<<2 + 8
	m.StepsLeft = b - 1
	Fn16569(m, M3, k, C, u)
	a = m.M
	b = m.StepsLeft
	SX = m.ExcPending
	if SX != 0 {
		goto a
	}
	M4 = c * 24
	m6 = d + M4 + 12
	M5 = 0
	*(*int32)(unsafe.Add(a, uint32(m6+fc))) = M5
	SY = *(*int32)(unsafe.Add(a, uint32(fb+V)))
	SZ = *(*int32)(unsafe.Add(a, uint32(fb+dW)))
	m.StepsLeft = b - 1
	Fn16569(m, m6, dW, V, c+base.B2i32(SY|SZ != M5))
	a = m.M
	b = m.StepsLeft
	S0 = m.ExcPending
	if S0 != 0 {
		goto a
	}
	M6 = l0 + fc
	M7 = 0
	*(*int32)(unsafe.Add(a, uint32(fc+M6))) = M7
	S1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	S2 = *(*int32)(unsafe.Add(a, uint32(fb+y)))
	m.StepsLeft = b - 1
	Fn16569(m, M6, y, v, c+base.B2i32(S1|S2 != M7))
	a = m.M
	b = m.StepsLeft
	S3 = m.ExcPending
	if S3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, c)
	a = m.M
	b = m.StepsLeft
	S4 = m.ExcPending
	if S4 != 0 {
		goto a
	}
	M8 = l0 + M4
	if i < B {
		goto gA
	}
	m.StepsLeft = b - 1
	S7 = Fn16566(m, M8, aw, i, ei, B)
	a = m.M
	b = m.StepsLeft
	S8 = m.ExcPending
	if S8 != 0 {
		goto a
	}
gB:
	m.StepsLeft = b - 1
	Fn16562(m, l0, c, Lr, M2, m6, d, M3, i+B, d+c<<5+16)
	a = m.M
	b = m.StepsLeft
	M9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if M9 != 0 {
		goto gC
	}
gD:
	m.G0 = aQ + 16
	W = l0
	X = l2
	goto c
fc:
	m.StepsLeft = b - 1
	Fn16567(m, l0, l1, l2, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	R6 = m.ExcPending
	if R6 != 0 {
		goto a
	}
	W = l0
	X = l2
	goto c
fd:
	p = R8
	goto fe
ff:
	Fz = aQ - (kI+15)&-16
	m.G0 = Fz
	y = Fz
	goto fg
fh:
	FF = kM - 4
	FG = FC - 8
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = kN | int32(uint32(FH)>>(uint(dX)%32))
	FI = FG
	kP = FH << (uint(a4) % 32)
	kQ = FF
	FJ = c - 2
	goto fi
fk:
	d0 = k
	d1 = k
	d2 = FV
	FX = c & -2
	FY = FW
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	Se = *(*int32)(unsafe.Add(a, uint32(d1)))
	kT = FZ + Se
	F0 = FY + kT
	*(*int32)(unsafe.Add(a, uint32(d0))) = F0
	kU = 4
	F1 = *(*int32)(unsafe.Add(a, uint32(d2+kU)))
	Sf = *(*int32)(unsafe.Add(a, uint32(d1+kU)))
	kV = F1 + Sf
	F2 = kV + (base.B2i32(uint32(kT) < uint32(FZ)) | base.B2i32(uint32(F0) < uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(d0+kU))) = F2
	kW = base.B2i32(uint32(kV) < uint32(F1)) | base.B2i32(uint32(F2) < uint32(kV))
	kX = 8
	F3 = d0 + kX
	F4 = d2 + kX
	F5 = d1 + kX
	F6 = FX - 2
	if F6 != 0 {
		d0 = F3
		d1 = F5
		d2 = F4
		FX = F6
		FY = kW
		goto gE
	}
	if c&1 == 0 {
		Gd = kW
		goto fm
	}
	F7 = F3
	F8 = F5
	F9 = F4
	Ga = kW
	goto fl
fn:
	Gg = a5 - 4
	Gh = a5 - 8
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = kZ | int32(uint32(Gi)>>(uint(d3)%32))
	Gj = Gh
	k1 = Gi << (uint(aR) % 32)
	k2 = Gg
	Gk = c - 2
	goto fo
fq:
	d6 = k
	d7 = k
	d8 = Gw
	Gy = c & -2
	Gz = Gx
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GA = *(*int32)(unsafe.Add(a, uint32(d8)))
	Sh = *(*int32)(unsafe.Add(a, uint32(d7)))
	k5 = GA + Sh
	GB = Gz + k5
	*(*int32)(unsafe.Add(a, uint32(d6))) = GB
	k6 = 4
	GC = *(*int32)(unsafe.Add(a, uint32(d8+k6)))
	Si = *(*int32)(unsafe.Add(a, uint32(d7+k6)))
	k7 = GC + Si
	GD = k7 + (base.B2i32(uint32(k5) < uint32(GA)) | base.B2i32(uint32(GB) < uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(d6+k6))) = GD
	k8 = base.B2i32(uint32(k7) < uint32(GC)) | base.B2i32(uint32(GD) < uint32(k7))
	k9 = 8
	GE = d6 + k9
	GF = d8 + k9
	GG = d7 + k9
	GH = Gy - 2
	if GH != 0 {
		d6 = GE
		d7 = GG
		d8 = GF
		Gy = GH
		Gz = k8
		goto gF
	}
	if c&1 == 0 {
		GO = k8
		goto fs
	}
	GI = GE
	GJ = GG
	GK = GF
	GL = k8
	goto fr
ft:
	GS = a7 - 4
	GT = a7 - 8
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GS))) = lb | int32(uint32(GU)>>(uint(d9)%32))
	GV = GT
	ld = GU << (uint(a6) % 32)
	le = GS
	GW = c - 2
	goto fu
fw:
	ec = k
	ed = k
	ee = G8
	Ha = c & -2
	Hb = G9
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(ee)))
	Sk = *(*int32)(unsafe.Add(a, uint32(ed)))
	lh = Hc + Sk
	Hd = Hb + lh
	*(*int32)(unsafe.Add(a, uint32(ec))) = Hd
	li = 4
	He = *(*int32)(unsafe.Add(a, uint32(ee+li)))
	Sl = *(*int32)(unsafe.Add(a, uint32(ed+li)))
	lj = He + Sl
	Hf = lj + (base.B2i32(uint32(lh) < uint32(Hc)) | base.B2i32(uint32(Hd) < uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(ec+li))) = Hf
	lk = base.B2i32(uint32(lj) < uint32(He)) | base.B2i32(uint32(Hf) < uint32(lj))
	ll = 8
	Hg = ec + ll
	Hh = ee + ll
	Hi = ed + ll
	Hj = Ha - 2
	if Hj != 0 {
		ec = Hg
		ed = Hi
		ee = Hh
		Ha = Hj
		Hb = lk
		goto gG
	}
	if c&1 == 0 {
		Hq = lk
		goto fy
	}
	Hk = Hg
	Hl = Hi
	Hm = Hh
	Hn = lk
	goto fx
fz:
	Ht = a8 - 4
	Hu = a8 - 8
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)))
	*(*int32)(unsafe.Add(a, uint32(Ht))) = ln | int32(uint32(Hv)>>(uint(ef)%32))
	Hw = Hu
	lp = Hv << (uint(aS) % 32)
	lq = Ht
	Hx = c - 2
	goto fA
fC:
	ej = k
	ek = k
	el = ei
	HL = B & -2
	HM = HK
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HN = *(*int32)(unsafe.Add(a, uint32(el)))
	Sn = *(*int32)(unsafe.Add(a, uint32(ek)))
	lt = HN + Sn
	HO = HM + lt
	*(*int32)(unsafe.Add(a, uint32(ej))) = HO
	lu = 4
	HP = *(*int32)(unsafe.Add(a, uint32(el+lu)))
	So = *(*int32)(unsafe.Add(a, uint32(ek+lu)))
	lv = HP + So
	HQ = lv + (base.B2i32(uint32(lt) < uint32(HN)) | base.B2i32(uint32(HO) < uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ej+lu))) = HQ
	lw = base.B2i32(uint32(lv) < uint32(HP)) | base.B2i32(uint32(HQ) < uint32(lv))
	lx = 8
	HR = ej + lx
	HS = el + lx
	HT = ek + lx
	HU = HL - 2
	if HU != 0 {
		ej = HR
		ek = HT
		el = HS
		HL = HU
		HM = lw
		goto gH
	}
	if B&1 == 0 {
		H1 = lw
		goto fE
	}
	HV = HR
	HW = HT
	HX = HS
	HY = lw
	goto fD
fF:
	H2 = B
	goto fG
i:
	IZ = c << 2
	I0 = IZ + l3
	I1 = 0
	if c != 1 {
		goto gI
	}
	Je = V
	Jf = v
	Jg = I0
	lU = I1
gJ:
	Jh = *(*int32)(unsafe.Add(a, uint32(Jf)))
	Ji = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Jj = Jh - Ji
	*(*int32)(unsafe.Add(a, uint32(Je))) = Jj - lU
	Jk = base.B2i32(uint32(Jh) < uint32(Ji)) | base.B2i32(uint32(Jj) < uint32(lU))
gK:
	*(*int32)(unsafe.Add(a, uint32(V+IZ))) = lO - Jk
	lV = H6
	ey = lP
	goto fT
fO:
	IX = 1
	IY = v + c<<2
	*(*int32)(unsafe.Add(a, uint32(IY))) = IX
	lO = IX
	lP = IY
	goto i
fI:
	eo = v
	ep = l3
	eq = aw
	H8 = i & -2
	H9 = H7
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(eq)))
	Sr = *(*int32)(unsafe.Add(a, uint32(ep)))
	lz = Ia + Sr
	Ib = H9 + lz
	*(*int32)(unsafe.Add(a, uint32(eo))) = Ib
	lA = 4
	Ic = *(*int32)(unsafe.Add(a, uint32(eq+lA)))
	Ss = *(*int32)(unsafe.Add(a, uint32(ep+lA)))
	lB = Ic + Ss
	Id = lB + (base.B2i32(uint32(lz) < uint32(Ia)) | base.B2i32(uint32(Ib) < uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(eo+lA))) = Id
	lC = base.B2i32(uint32(lB) < uint32(Ic)) | base.B2i32(uint32(Id) < uint32(lB))
	lD = 8
	Ie = eo + lD
	If = eq + lD
	Ig = ep + lD
	Ih = H8 - 2
	if Ih != 0 {
		eo = Ie
		ep = Ig
		eq = If
		H8 = Ih
		H9 = lC
		goto gL
	}
	if i&1 == 0 {
		Io = lC
		goto fK
	}
	Ii = Ie
	Ij = Ig
	Ik = If
	Il = lC
	goto fJ
fL:
	Iq = i
	goto fM
fQ:
	es = V
	et = Iy
	eu = v
	IF = c & -2
	lL = IE
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IG = *(*int32)(unsafe.Add(a, uint32(et)))
	IH = *(*int32)(unsafe.Add(a, uint32(eu)))
	II = IG - IH
	*(*int32)(unsafe.Add(a, uint32(es))) = II - lL
	lM = 4
	IJ = *(*int32)(unsafe.Add(a, uint32(et+lM)))
	IK = *(*int32)(unsafe.Add(a, uint32(eu+lM)))
	IL = IJ - IK
	IM = base.B2i32(uint32(IG) < uint32(IH)) | base.B2i32(uint32(II) < uint32(lL))
	*(*int32)(unsafe.Add(a, uint32(es+lM))) = IL - IM
	IN = base.B2i32(uint32(IJ) < uint32(IK)) | base.B2i32(uint32(IL) < uint32(IM))
	lN = 8
	IO = es + lN
	IP = eu + lN
	IQ = et + lN
	IR = IF - 2
	if IR != 0 {
		es = IO
		et = IQ
		eu = IP
		IF = IR
		lL = IN
		goto gM
	}
	if c&1 == 0 {
		goto fS
	}
	IS = IO
	IT = IQ
	IU = IP
	IV = IN
	goto fR
gI:
	ev = V
	ew = v
	ex = I0
	I2 = c & -2
	lQ = I1
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	I4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	I5 = I3 - I4
	*(*int32)(unsafe.Add(a, uint32(ev))) = I5 - lQ
	lR = 4
	I6 = *(*int32)(unsafe.Add(a, uint32(ew+lR)))
	I7 = *(*int32)(unsafe.Add(a, uint32(ex+lR)))
	I8 = I6 - I7
	I9 = base.B2i32(uint32(I3) < uint32(I4)) | base.B2i32(uint32(I5) < uint32(lQ))
	*(*int32)(unsafe.Add(a, uint32(ev+lR))) = I8 - I9
	lS = base.B2i32(uint32(I6) < uint32(I7)) | base.B2i32(uint32(I8) < uint32(I9))
	lT = 8
	Ja = ev + lT
	Jb = ex + lT
	Jc = ew + lT
	Jd = I2 - 2
	if Jd != 0 {
		ev = Ja
		ew = Jc
		ex = Jb
		I2 = Jd
		lQ = lS
		goto gN
	}
	if c&1 == 0 {
		Jk = lS
		goto gK
	}
	Je = Ja
	Jf = Jc
	Jg = Jb
	lU = lS
	goto gJ
fU:
	ez = v
	eA = v
	eB = ba
	Jm = c & -2
	Jn = Jl
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(eB)))
	Sx = *(*int32)(unsafe.Add(a, uint32(eA)))
	lW = Jo + Sx
	Jp = Jn + lW
	*(*int32)(unsafe.Add(a, uint32(ez))) = Jp
	lX = 4
	Jq = *(*int32)(unsafe.Add(a, uint32(eB+lX)))
	Sy = *(*int32)(unsafe.Add(a, uint32(eA+lX)))
	lY = Jq + Sy
	Jr = lY + (base.B2i32(uint32(lW) < uint32(Jo)) | base.B2i32(uint32(Jp) < uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(ez+lX))) = Jr
	lZ = base.B2i32(uint32(lY) < uint32(Jq)) | base.B2i32(uint32(Jr) < uint32(lY))
	l5 = 8
	Js = ez + l5
	Jt = eB + l5
	Ju = eA + l5
	Jv = Jm - 2
	if Jv != 0 {
		ez = Js
		eA = Ju
		eB = Jt
		Jm = Jv
		Jn = lZ
		goto gO
	}
	if c&1 == 0 {
		JC = lZ
		goto fW
	}
	Jw = Js
	Jx = Ju
	Jy = Jt
	Jz = lZ
	goto fV
fX:
	JH = l7 - 4
	JI = JE - 8
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JH))) = l8 | int32(uint32(JJ)>>(uint(eD)%32))
	JK = JI
	ma = JJ << (uint(bb) % 32)
	mb = JH
	JL = i - 2
	goto fY
f0:
	eG = w
	eH = l3
	eI = l0
	JY = i & -2
	JZ = JX
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(eI)))
	SB = *(*int32)(unsafe.Add(a, uint32(eH)))
	me = J0 + SB
	J1 = JZ + me
	*(*int32)(unsafe.Add(a, uint32(eG))) = J1
	mf = 4
	J2 = *(*int32)(unsafe.Add(a, uint32(eI+mf)))
	SC = *(*int32)(unsafe.Add(a, uint32(eH+mf)))
	mg = J2 + SC
	J3 = mg + (base.B2i32(uint32(me) < uint32(J0)) | base.B2i32(uint32(J1) < uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(eG+mf))) = J3
	mh = base.B2i32(uint32(mg) < uint32(J2)) | base.B2i32(uint32(J3) < uint32(mg))
	mi = 8
	J4 = eG + mi
	J5 = eI + mi
	J6 = eH + mi
	J7 = JY - 2
	if J7 != 0 {
		eG = J4
		eH = J6
		eI = J5
		JY = J7
		JZ = mh
		goto gP
	}
	if i&1 == 0 {
		Ke = mh
		goto f2
	}
	J8 = J4
	J9 = J6
	Ka = J5
	Kb = mh
	goto f1
f3:
	Kg = i
	goto f4
f6:
	eJ = 1
	goto j
f7:
	eK = p*20 + l4<<2 + y + 52
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SF = *(*int32)(unsafe.Add(a, uint32(eK)))
	Ks = SF + 1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Ks
	if Ks == 0 {
		eK = eK + 4
		goto gQ
	}
	goto f8
f9:
	Kx = mn - 4
	Ky = Ku - 8
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = mo | int32(uint32(Kz)>>(uint(eL)%32))
	KA = Ky
	mq = Kz << (uint(bd) % 32)
	mr = Kx
	KB = c - 2
	goto ga
M:
	K9 = 0
	if u != 1 {
		goto gR
	}
	Ln = aT
	Lo = w
	Lp = l0
	Lq = K9
gS:
	SI = *(*int32)(unsafe.Add(a, uint32(Lo)))
	SJ = *(*int32)(unsafe.Add(a, uint32(Lp)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = SI - SJ - Lq
gT:
	Lr = lV
	goto gg
gd:
	eO = aT
	eP = l0
	eQ = w
	KS = u & -2
	mw = KR
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KT = *(*int32)(unsafe.Add(a, uint32(eP)))
	KU = *(*int32)(unsafe.Add(a, uint32(eQ)))
	KV = KT - KU
	*(*int32)(unsafe.Add(a, uint32(eO))) = KV - mw
	mx = 4
	KW = *(*int32)(unsafe.Add(a, uint32(eP+mx)))
	KX = *(*int32)(unsafe.Add(a, uint32(eQ+mx)))
	KY = KW - KX
	KZ = base.B2i32(uint32(KT) < uint32(KU)) | base.B2i32(uint32(KV) < uint32(mw))
	*(*int32)(unsafe.Add(a, uint32(eO+mx))) = KY - KZ
	K0 = base.B2i32(uint32(KW) < uint32(KX)) | base.B2i32(uint32(KY) < uint32(KZ))
	my = 8
	K1 = eO + my
	K2 = eQ + my
	K3 = eP + my
	K4 = KS - 2
	if K4 != 0 {
		eO = K1
		eP = K3
		eQ = K2
		KS = K4
		mw = K0
		goto gU
	}
	if u&1 == 0 {
		goto gf
	}
	K5 = K1
	K6 = K3
	K7 = K2
	K8 = K0
	goto ge
gR:
	eR = aT
	eS = w
	eT = l0
	La = u & -2
	mz = K9
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(eS)))
	Lc = *(*int32)(unsafe.Add(a, uint32(eT)))
	Ld = Lb - Lc
	*(*int32)(unsafe.Add(a, uint32(eR))) = Ld - mz
	mA = 4
	Le = *(*int32)(unsafe.Add(a, uint32(eS+mA)))
	Lf = *(*int32)(unsafe.Add(a, uint32(eT+mA)))
	Lg = Le - Lf
	Lh = base.B2i32(uint32(Lb) < uint32(Lc)) | base.B2i32(uint32(Ld) < uint32(mz))
	*(*int32)(unsafe.Add(a, uint32(eR+mA))) = Lg - Lh
	Li = base.B2i32(uint32(Le) < uint32(Lf)) | base.B2i32(uint32(Lg) < uint32(Lh))
	mB = 8
	Lj = eR + mB
	Lk = eT + mB
	Ll = eS + mB
	Lm = La - 2
	if Lm != 0 {
		eR = Lj
		eS = Ll
		eT = Lk
		La = Lm
		mz = Li
		goto gV
	}
	if u&1 == 0 {
		goto gT
	}
	Ln = Lj
	Lo = Ll
	Lp = Lk
	Lq = Li
	goto gS
gh:
	eU = w
	eV = w
	eW = l0
	Lt = u & -2
	Lu = Ls
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(eW)))
	SK = *(*int32)(unsafe.Add(a, uint32(eV)))
	mC = Lv + SK
	Lw = Lu + mC
	*(*int32)(unsafe.Add(a, uint32(eU))) = Lw
	mD = 4
	Lx = *(*int32)(unsafe.Add(a, uint32(eW+mD)))
	SL = *(*int32)(unsafe.Add(a, uint32(eV+mD)))
	mE = Lx + SL
	Ly = mE + (base.B2i32(uint32(mC) < uint32(Lv)) | base.B2i32(uint32(Lw) < uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(eU+mD))) = Ly
	Lz = base.B2i32(uint32(mE) < uint32(Lx)) | base.B2i32(uint32(Ly) < uint32(mE))
	mF = 8
	LA = eU + mF
	LB = eW + mF
	LC = eV + mF
	LD = Lt - 2
	if LD != 0 {
		eU = LA
		eV = LC
		eW = LB
		Lt = LD
		Lu = Lz
		goto gW
	}
	if u&1 == 0 {
		goto gj
	}
	LE = LA
	LF = LC
	LG = LB
	LH = Lz
	goto gi
gk:
	LM = mG - 4
	LN = LJ - 8
	LO = *(*int32)(unsafe.Add(a, uint32(LN)))
	*(*int32)(unsafe.Add(a, uint32(LM))) = mH | int32(uint32(LO)>>(uint(eX)%32))
	LP = LN
	mJ = LO << (uint(be) % 32)
	mK = LM
	LQ = c - 2
	goto gl
gn:
	e0 = C
	e1 = C
	e2 = ba
	L4 = c & -2
	L5 = L3
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	SO = *(*int32)(unsafe.Add(a, uint32(e1)))
	mN = L7 + SO
	Ma = L5 + mN
	*(*int32)(unsafe.Add(a, uint32(e0))) = Ma
	mO = 4
	Mb = *(*int32)(unsafe.Add(a, uint32(e2+mO)))
	SP = *(*int32)(unsafe.Add(a, uint32(e1+mO)))
	mP = Mb + SP
	Mc = mP + (base.B2i32(uint32(mN) < uint32(L7)) | base.B2i32(uint32(Ma) < uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(e0+mO))) = Mc
	mQ = base.B2i32(uint32(mP) < uint32(Mb)) | base.B2i32(uint32(Mc) < uint32(mP))
	mR = 8
	Md = e0 + mR
	Me = e2 + mR
	Mf = e1 + mR
	Mg = L4 - 2
	if Mg != 0 {
		e0 = Md
		e1 = Mf
		e2 = Me
		L4 = Mg
		L5 = mQ
		goto gX
	}
	if c&1 == 0 {
		Mn = mQ
		goto gq
	}
	Mh = Md
	Mi = Mf
	Mj = Me
	Mk = mQ
	goto gp
gr:
	Mq = bf - 4
	Mr = bf - 8
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = mT | int32(uint32(Ms)>>(uint(e3)%32))
	Mt = Mr
	mV = Ms << (uint(aU) % 32)
	mW = Mq
	Mu = c - 2
	goto gs
gu:
	e6 = C
	e7 = C
	e8 = aw
	MG = i & -2
	MH = MF
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MI = *(*int32)(unsafe.Add(a, uint32(e8)))
	SR = *(*int32)(unsafe.Add(a, uint32(e7)))
	m0 = MI + SR
	MJ = MH + m0
	*(*int32)(unsafe.Add(a, uint32(e6))) = MJ
	m1 = 4
	MK = *(*int32)(unsafe.Add(a, uint32(e8+m1)))
	SS = *(*int32)(unsafe.Add(a, uint32(e7+m1)))
	m2 = MK + SS
	ML = m2 + (base.B2i32(uint32(m0) < uint32(MI)) | base.B2i32(uint32(MJ) < uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(e6+m1))) = ML
	m3 = base.B2i32(uint32(m2) < uint32(MK)) | base.B2i32(uint32(ML) < uint32(m2))
	m4 = 8
	MM = e6 + m4
	MN = e8 + m4
	MO = e7 + m4
	MP = MG - 2
	if MP != 0 {
		e6 = MM
		e7 = MO
		e8 = MN
		MG = MP
		MH = m3
		goto gY
	}
	if i&1 == 0 {
		MW = m3
		goto gw
	}
	MQ = MM
	MR = MO
	MS = MN
	MT = m3
	goto gv
gx:
	MY = i
	goto gy
gA:
	m.StepsLeft = b - 1
	S5 = Fn16566(m, M8, ei, B, aw, i)
	a = m.M
	b = m.StepsLeft
	S6 = m.ExcPending
	if S6 != 0 {
		goto a
	}
	goto gB
gC:
	m.StepsLeft = b - 1
	Fn16533(m, M9)
	a = m.M
	b = m.StepsLeft
	S9 = m.ExcPending
	if S9 != 0 {
		goto a
	}
	goto gD
by:
	m.StepsLeft = b - 1
	Fn16558(m, l0, l1, l2, l3, l4, d)
	a = m.M
	b = m.StepsLeft
	Ta = m.ExcPending
	if Ta != 0 {
		goto a
	}
	W = l0
	X = l2
	goto c
bo:
	Nb = j - (l2*12+143)&-16
	m.G0 = Nb
	m.StepsLeft = b - 1
	Fn16563(m, l0, l1, l2, l3, l4, Nb)
	a = m.M
	b = m.StepsLeft
	Td = m.ExcPending
	if Td != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
bp:
	Te = base.I32_div_u_s(gE, int32(10))
	Nc = j - (Te*48+1591)&-16
	m.G0 = Nc
	m.StepsLeft = b - 1
	Fn16564(m, l0, l1, l2, l3, l4, Nc)
	a = m.M
	b = m.StepsLeft
	Tf = m.ExcPending
	if Tf != 0 {
		goto a
	}
	q = l0
	r = l2
	goto b
bq:
	Ng = j - (Nf+1771)&-16
	m.G0 = Ng
	Nh = Ng
	goto br
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b - 1
	Y = Fn16532(m, j, l4*18&-4)
	a = m.M
	b = m.StepsLeft
	Tl = m.ExcPending
	if Tl != 0 {
		goto a
	}
	ax = l4 * 3
	m.StepsLeft = b - 1
	Fn16592(m, l0, l1, ax, l3, l4)
	a = m.M
	b = m.StepsLeft
	Tm = m.ExcPending
	if Tm != 0 {
		goto a
	}
	fd = ax << 2
	Nj = l1 + fd
	Nk = l0 + fd
	Nl = l4 * 7
	m7 = l2 - ax
	if m7<<1 < Nl {
		goto gZ
	}
	Nm = l4 * 12
	m8 = 2
	Nn = l4 << (uint(m8) % 32)
	fe = Y + Nn
	No = 4
	Np = l0 + l4<<(uint(No)%32)
	m9 = ax - 1
	Nq = 7
	Nr = m9 & Nq
	ay = Nk
	Ns = m7
	ff = Np
	na = Np + No
	nb = Nj
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16592(m, Y, nb, ax, l3, l4)
	a = m.M
	b = m.StepsLeft
	Tn = m.ExcPending
	if Tn != 0 {
		goto a
	}
	nc = ay + Nn
	Nt = 0
	if l4 != 1 {
		goto g1
	}
	NE = ay
	NF = ay
	NG = Y
	NH = Nt
g2:
	NI = *(*int32)(unsafe.Add(a, uint32(NG)))
	Tq = *(*int32)(unsafe.Add(a, uint32(NF)))
	ni = NI + Tq
	NJ = ni + NH
	*(*int32)(unsafe.Add(a, uint32(NE))) = NJ
	NK = base.B2i32(uint32(ni) < uint32(NI)) | base.B2i32(uint32(NJ) < uint32(ni))
g3:
	NL = *(*int32)(unsafe.Add(a, uint32(fe)))
	if Nr == 0 {
		goto g4
	}
	NM = m9
	fj = 0
	NN = NL
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fj+ff))) = NN
	NO = NM - 1
	NP = 4
	NQ = *(*int32)(unsafe.Add(a, uint32(fj+fe+NP)))
	fk = fj + NP
	if fk != Nr<<(uint(m8)%32) {
		NM = NO
		fj = fk
		NN = NQ
		goto g5
	}
	NR = NO
	nj = NQ
	NS = fk + fe
	fl = fk + ff
g6:
	if uint32(ax-m8) < uint32(Nq) {
		goto g7
	}
	NT = NR
	NU = nj
	fm = 0
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = fm + fl
	*(*int32)(unsafe.Add(a, uint32(bg))) = NU
	NV = 4
	bh = fm + NS
	Tr = *(*int32)(unsafe.Add(a, uint32(bh+NV)))
	*(*int32)(unsafe.Add(a, uint32(bg+NV))) = Tr
	nk = 8
	TU = *(*int64)(unsafe.Add(a, uint32(bh+nk)))
	*(*int64)(unsafe.Add(a, uint32(bg+nk))) = TU
	NW = 16
	TV = *(*int64)(unsafe.Add(a, uint32(bh+NW)))
	*(*int64)(unsafe.Add(a, uint32(bg+NW))) = TV
	NX = 24
	TW = *(*int64)(unsafe.Add(a, uint32(bh+NX)))
	*(*int64)(unsafe.Add(a, uint32(bg+NX))) = TW
	NY = 32
	NZ = fm + NY
	N0 = *(*int32)(unsafe.Add(a, uint32(bh+NY)))
	N1 = NT - nk
	if N1 != 0 {
		NT = N1
		NU = N0
		fm = NZ
		goto g8
	}
	N2 = N0
	N3 = NZ + fl
g9:
	*(*int32)(unsafe.Add(a, uint32(N3))) = N2
	N4 = *(*int32)(unsafe.Add(a, uint32(nc)))
	N5 = N4 + NK
	*(*int32)(unsafe.Add(a, uint32(nc))) = N5
	if uint32(N5) < uint32(N4) {
		goto ha
	}
hb:
	N7 = nb + fd
	N8 = ay + fd
	nl = Ns - ax
	if Nl <= nl<<1 {
		ay = N8
		Ns = nl
		ff = ff + Nm
		na = na + Nm
		nb = N7
		goto g0
	}
	Z = N8
	aa = nl
	nm = N7
hc:
	if aa < l4 {
		goto hd
	}
	m.StepsLeft = b - 1
	Tv = Fn16566(m, Y, nm, aa, l3, l4)
	a = m.M
	b = m.StepsLeft
	Tw = m.ExcPending
	if Tw != 0 {
		goto a
	}
he:
	N9 = 0
	if l4 != 1 {
		goto hf
	}
	Ok = Z
	Ol = Z
	Om = Y
	On = N9
hg:
	Oo = *(*int32)(unsafe.Add(a, uint32(Om)))
	Tz = *(*int32)(unsafe.Add(a, uint32(Ol)))
	ns = Oo + Tz
	Op = ns + On
	*(*int32)(unsafe.Add(a, uint32(Ok))) = Op
	Oq = base.B2i32(uint32(ns) < uint32(Oo)) | base.B2i32(uint32(Op) < uint32(ns))
hh:
	if aa != 0 {
		goto hi
	}
hj:
	nC = Z + l4<<2
	OR = *(*int32)(unsafe.Add(a, uint32(nC)))
	OS = OR + Oq
	*(*int32)(unsafe.Add(a, uint32(nC))) = OS
	if uint32(OS) < uint32(OR) {
		goto hk
	}
P:
	OU = *(*int32)(unsafe.Add(a, uint32(j)))
	if OU == 0 {
		q = Z
		r = aa
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, OU)
	a = m.M
	b = m.StepsLeft
	TI = m.ExcPending
	if TI != 0 {
		goto a
	}
	q = Z
	r = aa
	goto b
gZ:
	Z = Nk
	aa = m7
	nm = Nj
	goto hc
g1:
	fg = ay
	fh = ay
	fi = Y
	Nu = l4 & -2
	Nv = Nt
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(fi)))
	To = *(*int32)(unsafe.Add(a, uint32(fh)))
	nd = Nw + To
	Nx = Nv + nd
	*(*int32)(unsafe.Add(a, uint32(fg))) = Nx
	ne = 4
	Ny = *(*int32)(unsafe.Add(a, uint32(fi+ne)))
	Tp = *(*int32)(unsafe.Add(a, uint32(fh+ne)))
	nf = Ny + Tp
	Nz = nf + (base.B2i32(uint32(nd) < uint32(Nw)) | base.B2i32(uint32(Nx) < uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(fg+ne))) = Nz
	ng = base.B2i32(uint32(nf) < uint32(Ny)) | base.B2i32(uint32(Nz) < uint32(nf))
	nh = 8
	NA = fg + nh
	NB = fi + nh
	NC = fh + nh
	ND = Nu - 2
	if ND != 0 {
		fg = NA
		fh = NC
		fi = NB
		Nu = ND
		Nv = ng
		goto hl
	}
	if l4&1 == 0 {
		NK = ng
		goto g3
	}
	NE = NA
	NF = NC
	NG = NB
	NH = ng
	goto g2
g4:
	NR = m9
	nj = NL
	NS = fe
	fl = nc
	goto g6
g7:
	N2 = nj
	N3 = fl
	goto g9
ha:
	fn = na
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(fn)))
	N6 = Ts + 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = N6
	if N6 == 0 {
		fn = fn + 4
		goto hm
	}
	goto hb
hd:
	m.StepsLeft = b - 1
	Tt = Fn16566(m, Y, l3, l4, nm, aa)
	a = m.M
	b = m.StepsLeft
	Tu = m.ExcPending
	if Tu != 0 {
		goto a
	}
	goto he
hf:
	fo = Z
	fp = Z
	fq = Y
	Oa = l4 & -2
	Ob = N9
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(fq)))
	Tx = *(*int32)(unsafe.Add(a, uint32(fp)))
	nn = Oc + Tx
	Od = Ob + nn
	*(*int32)(unsafe.Add(a, uint32(fo))) = Od
	no = 4
	Oe = *(*int32)(unsafe.Add(a, uint32(fq+no)))
	Ty = *(*int32)(unsafe.Add(a, uint32(fp+no)))
	np = Oe + Ty
	Of = np + (base.B2i32(uint32(nn) < uint32(Oc)) | base.B2i32(uint32(Od) < uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(fo+no))) = Of
	nq = base.B2i32(uint32(np) < uint32(Oe)) | base.B2i32(uint32(Of) < uint32(np))
	nr = 8
	Og = fo + nr
	Oh = fq + nr
	Oi = fp + nr
	Oj = Oa - 2
	if Oj != 0 {
		fo = Og
		fp = Oi
		fq = Oh
		Oa = Oj
		Ob = nq
		goto hn
	}
	if l4&1 == 0 {
		Oq = nq
		goto hh
	}
	Ok = Og
	Ol = Oi
	Om = Oh
	On = nq
	goto hg
hi:
	Or = l4 << 2
	nt = Z + Or
	nu = Or + Y
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	fr = aa - 1
	if fr == 0 {
		nA = nt
		nB = nv
		goto Q
	}
	Os = fr & 7
	if Os != 0 {
		goto ho
	}
	fs = nt
	ny = nv
	OD = fr
	OE = nu
hp:
	if uint32(aa-2) < 7 {
		nA = fs
		nB = ny
		goto Q
	}
	OF = ny
	ft = 0
	OG = OD
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = fs + ft
	*(*int32)(unsafe.Add(a, uint32(ah))) = OF
	OH = 4
	ai = ft + OE
	TA = *(*int32)(unsafe.Add(a, uint32(ai+OH)))
	*(*int32)(unsafe.Add(a, uint32(ah+OH))) = TA
	nz = 8
	TB = *(*int32)(unsafe.Add(a, uint32(ai+nz)))
	*(*int32)(unsafe.Add(a, uint32(ah+nz))) = TB
	OI = 12
	TC = *(*int32)(unsafe.Add(a, uint32(ai+OI)))
	*(*int32)(unsafe.Add(a, uint32(ah+OI))) = TC
	OJ = 16
	TD = *(*int32)(unsafe.Add(a, uint32(ai+OJ)))
	*(*int32)(unsafe.Add(a, uint32(ah+OJ))) = TD
	OK = 20
	TE = *(*int32)(unsafe.Add(a, uint32(ai+OK)))
	*(*int32)(unsafe.Add(a, uint32(ah+OK))) = TE
	OL = 24
	TF = *(*int32)(unsafe.Add(a, uint32(ai+OL)))
	*(*int32)(unsafe.Add(a, uint32(ah+OL))) = TF
	OM = 28
	TG = *(*int32)(unsafe.Add(a, uint32(ai+OM)))
	*(*int32)(unsafe.Add(a, uint32(ah+OM))) = TG
	ON = 32
	OO = ft + ON
	OP = *(*int32)(unsafe.Add(a, uint32(ai+ON)))
	OQ = OG - nz
	if OQ != 0 {
		OF = OP
		ft = OO
		OG = OQ
		goto hq
	}
	nA = fs + OO
	nB = OP
Q:
	*(*int32)(unsafe.Add(a, uint32(nA))) = nB
	goto hj
ho:
	nw = nt
	Ot = Os
	Ou = nv
	Ov = fr
	Ow = nu
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(nw))) = Ou
	Ox = 1
	Oy = Ov - Ox
	Oz = 4
	OA = nw + Oz
	nx = Ow + Oz
	OB = *(*int32)(unsafe.Add(a, uint32(nx)))
	OC = Ot - Ox
	if OC != 0 {
		nw = OA
		Ot = OC
		Ou = OB
		Ov = Oy
		Ow = nx
		goto hr
	}
	fs = OA
	ny = OB
	OD = Oy
	OE = nx
	goto hp
hk:
	fu = nC + 4
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TH = *(*int32)(unsafe.Add(a, uint32(fu)))
	OT = TH + 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = OT
	if OT == 0 {
		fu = fu + 4
		goto hs
	}
	goto P
	goto P
}
func Fn16567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eu, oZ, bu, c, e, ev, F, k, h, ew, G, H, I, ex, ey, ez int32
	var o0, bv, eA, bw, eB, o1, bx, eC, by, bz, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, o2, bA, eM, eN, eO, eP, bB, bC, bD, o3, eQ, eR, eS int32
	var eT, l, bE, eU, bF, bG, eV, o4, eW, eX, bH, eY, bI, bJ, eZ, J int32
	var K, o5, bK, o6, e0, o7, e1, o8, e2, e3, e4, e5, e6, bL, e7, bM int32
	var L, e8, e9, fa, fb, fc, fd, N, O, P, fe, bN, ff, fg, fh, bO int32
	var fi, fj, fk, fl, fm, bP, fn, fo, fp, fq, fr, fs, ft, fu, o9, pa int32
	var fv, Q, fw, fx, fy, fz, R, S, T, fA, bQ, fB, fC, fD, bR, fE int32
	var fF, fG, fH, bS, bT, fI, fJ, fK, fL, fM, fN, fO, bU, fP, fQ, fR int32
	var fS, fT, fU, n, bV, g, B, fV, fW, U, V, W, fX, fY, fZ, pb int32
	var bW, f0, bX, f1, pc, bY, f2, bZ, b0, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, pd, b1, gc, gd, b2, ge, gf, gg, X, Y, Z, gh, gi, gj int32
	var pe, b3, gk, b4, gl, pf, b5, gm, b6, b7, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, pg, b8, gx, b9, ca, gy, cb, gz, gA, gB, gC, gD, gE int32
	var aa, ab, ac, gF, cc, gG, gH, gI, cd, gJ, gK, gL, gM, gN, ce, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, ph, pi, gW, gX, ad, ae, af, gY, cf int32
	var gZ, g0, g1, cg, g2, g3, g4, g5, g6, ch, g7, g8, g9, ha, hb, hc int32
	var hd, he, pj, pk, hf, hg, ag, ah, ai, hh, hi, hj, pl, ci, hk, cj int32
	var hl, pm, ck, hm, cl, cm, hn, ho, hp, hq, hr, hs, ht, hu, hv, pn int32
	var cn, hw, hx, hy, hz, hA, co, cp, cq, po, hB, hC, hD, hE, o, cr int32
	var hF, hG, cs, ct, hH, pp, hI, hJ, cu, hK, hL, u, hM, v, pq, cv int32
	var pr, hN, ps, hO, pt, hP, hQ, w, cw, hR, pu, hS, hT, aj, hU, hV int32
	var hW, hX, cx, hY, ak, al, am, hZ, cy, h0, h1, h2, cz, h3, h4, h5 int32
	var h6, h7, cA, h8, h9, ia, ib, ic, id, ie, ig, pv, pw, ih, cB, cC int32
	var ii, an, ao, ap, ij, cD, ik, il, im, cE, in, io, ip, iq, cF, cG int32
	var ir, is, it, iu, iv, iw, ix, cH, iy, iz, iA, iB, iC, iD, iE, cI int32
	var cJ, cK, iF, iG, iH, iI, p, cL, iJ, cM, cN, iK, px, iL, iM, cO int32
	var iN, x, iO, y, py, cP, pz, iP, pA, iQ, pB, iR, iS, q, s, cQ int32
	var f, pC, aq, iT, ar, as, at, iU, iV, iW, pD, cR, iX, cS, iY, pE int32
	var cT, iZ, cU, cV, i0, i1, i2, i3, i4, i5, i6, i7, i8, pF, cW, i9 int32
	var ja, jb, cX, au, cY, jc, jd, je, jf, jg, jh, ji, av, jj, jk, cZ int32
	var c0, jl, jm, jn, jo, jp, jq, aw, ax, jr, ay, az, aA, js, jt, ju int32
	var pG, c1, jv, c2, jw, pH, c3, jx, c4, c5, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, pI, c6, jH, jI, jJ, jK, jL, aB, d, c7, i, pJ, jM int32
	var aC, aD, aE, jN, jO, jP, pK, c8, jQ, c9, jR, pL, da, jS, db, dc int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, pM, dd, j2, j3, j4, r, j5 int32
	var aF, aG, aH, j6, de, j7, j8, j9, df, ka, kb, kc, kd, ke, dg, kf int32
	var kg, kh, ki, kj, kk, kl, km, pN, pO, kn, aI, aJ, aK, ko, kp, kq int32
	var pP, dh, kr, di, ks, pQ, dj, kt, ku, dk, kv, kw, kx, ky, kz, kA int32
	var kB, kC, pR, pS, t, C, pT, dl, aL, kD, dm, kE, kF, kG, kH, kI int32
	var dn, kJ, kK, kL, kM, kN, kO, do, kP, dp, kQ, z, A, kR, kS, kT int32
	var kU, dq, kV, kW, kX, kY, kZ, k0, k1, k2, dr, ds, k3, j, k4, aM int32
	var aN, aO, k5, k6, k7, pU, dt, k8, du, k9, pV, dv, la, dw, dx, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, pW, dy, lk, dz, pX, pY, ll, pZ int32
	var aP, p0, lm, ln, aQ, aR, aS, lo, lp, lq, p1, dA, lr, dB, ls, p2 int32
	var dC, lt, dD, dE, lu, lv, lw, lx, ly, lz, lA, lB, lC, p3, dF, lD int32
	var lE, lF, aT, aU, aV, lG, lH, lI, p4, dG, lJ, dH, lK, p5, dI, lL int32
	var dJ, dK, lM, lN, lO, lP, lQ, lR, lS, lT, lU, p6, dL, lV, lW, lX int32
	var lY, lZ, l6, l7, aW, l8, l9, p7, ma, dM, mb, mc, aX, p8, md, me int32
	var aY, aZ, a0, mf, dN, mg, mh, mi, dO, mj, mk, ml, mm, dP, dQ, mn int32
	var mo, mp, mq, mr, ms, mt, dR, mu, mv, mw, dS, mx, a1, a2, a3, my int32
	var dT, mz, mA, mB, dU, mC, mD, mE, mF, dV, dW, mG, mH, mI, mJ, mK int32
	var mL, mM, dX, mN, mO, mP, mQ, mR, mS, mT, mU, a4, mV, mW, mX, dY int32
	var mY, mZ, a5, m0, p9, m1, qa, qb, qc, qd, m2, a6, a7, a8, m3, dZ int32
	var m4, m5, m6, d0, m7, m8, m9, na, d1, d2, nb, nc, nd, ne, nf, ng int32
	var nh, d3, ni, nj, nk, a9, qe, nl, ba, bb, bc, nm, d4, nn, no, np int32
	var d5, nq, nr, ns, nt, d6, d7, nu, nv, nw, nx, ny, nz, nA, d8, nB int32
	var nC, nD, nE, nF, d9, ea, nG, bd, nH, nI, nJ, eb, nK, be, bf, bg int32
	var nL, ec, nM, nN, nO, ed, nP, nQ, nR, nS, ee, ef, nT, nU, nV, nW int32
	var nX, nY, nZ, eg, n0, n1, n2, n3, n4, n5, n6, n7, bh, n8, n9, oa int32
	var eh, bi, ob, bj, bk, bl, oc, od, oe, qf, ei, of, ej, og, qg, ek int32
	var oh, el, em, oi, oj, ok, ol, om, on, oo, op, oq, qh, en, or, os int32
	var ot, bm, ou, ov, qi, ow, bn, ox, bo, D, E, bp, bq, br, oy, eo int32
	var oz, oA, oB, ep, oC, oD, oE, oF, eq, er, oG, oH, oI, oJ, oK, oL int32
	var oM, es, oN, oO, oP, oQ, oR, oS, oT, bs, oU, oV, et, oW, oX, bt int32
	var qj, oY int32
	_, _ = qa, qc
	eu = 3
	oZ = base.I32_div_u_s(l2+2, eu)
	bu = 1
	if l4*eu <= l2<<(uint(bu)%32) {
		goto v
	}
	c = (l4 + bu) >> (uint(bu) % 32)
w:
	e = l4 - c
	ev = c << 3
	F = l1 + ev
	k = c << 1
	h = l2 - k
	if h == 0 {
		l = 0
		goto g
	}
	ew = 0
	if h != 1 {
		goto x
	}
	eH = l0
	eI = l1
	eJ = F
	eK = ew
y:
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)))
	o2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	bA = eL + o2
	eM = bA + eK
	*(*int32)(unsafe.Add(a, uint32(eH))) = eM
	eN = base.B2i32(uint32(bA) < uint32(eL)) | base.B2i32(uint32(eM) < uint32(bA))
z:
	if eN == 0 {
		l = h
		goto g
	}
	eO = l2<<2 - ev
	if c < h {
		goto A
	}
	eP = c
B:
	bB = l0 + eO
	bC = h
	bD = l1 + eO
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == eP {
		Q = 1
		goto c
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	eQ = 1
	eR = o3 + eQ
	*(*int32)(unsafe.Add(a, uint32(bB))) = eR
	eS = 4
	eT = bC + eQ
	if eR == 0 {
		bB = bB + eS
		bC = eT
		bD = bD + eS
		goto C
	}
	l = eT
g:
	if base.B2i32(l0 == l1)|base.B2i32(c <= l) != 0 {
		goto h
	}
	bE = (c - l) & 3
	if bE != 0 {
		goto D
	}
	bH = l
E:
	if 4294967292 < uint32(l-c) {
		goto h
	}
	eY = bH << 2
	bI = l1
	bJ = l0
	eZ = c - bH
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = eY + bJ
	K = bI + eY
	o5 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = o5
	bK = 4
	o6 = *(*int32)(unsafe.Add(a, uint32(K+bK)))
	*(*int32)(unsafe.Add(a, uint32(J+bK))) = o6
	e0 = 8
	o7 = *(*int32)(unsafe.Add(a, uint32(K+e0)))
	*(*int32)(unsafe.Add(a, uint32(J+e0))) = o7
	e1 = 12
	o8 = *(*int32)(unsafe.Add(a, uint32(K+e1)))
	*(*int32)(unsafe.Add(a, uint32(J+e1))) = o8
	e2 = 16
	e3 = eZ - bK
	if e3 != 0 {
		bI = bI + e2
		bJ = bJ + e2
		eZ = e3
		goto F
	}
h:
	e4 = c << 2
	e5 = l1 + e4
	e6 = 4
	bL = l0 + e4 - e6
	e7 = c + 1
	bM = c<<3 + l1 - e6
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	e8 = e7 - 1
	if e8 <= L {
		Q = L
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	fa = *(*int32)(unsafe.Add(a, uint32(bL)))
	fb = 4
	if e9 == fa {
		bL = bL - fb
		e7 = e8
		bM = bM - fb
		goto G
	}
	if uint32(e9) < uint32(fa) {
		Q = L
		goto c
	}
	fc = l0 + k<<2
	fd = 0
	if c != 1 {
		goto H
	}
	fr = fc
	fs = e5
	ft = l0
	fu = fd
I:
	o9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	pa = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = o9 - pa - fu
J:
	fv = 1
	fT = L
	fU = fv
	n = fv
K:
	bV = c << 2
	g = l3 + bV
	B = l0 + bV
	fV = l1 + bV
	fW = 0
	if c != 1 {
		goto L
	}
	f7 = l0
	f8 = l0
	f9 = fV
	ga = fW
M:
	gb = *(*int32)(unsafe.Add(a, uint32(f9)))
	pd = *(*int32)(unsafe.Add(a, uint32(f8)))
	b1 = gb + pd
	gc = b1 + ga
	*(*int32)(unsafe.Add(a, uint32(f7))) = gc
	gd = base.B2i32(uint32(b1) < uint32(gb)) | base.B2i32(uint32(gc) < uint32(b1))
N:
	b2 = gd + fT
	if c == e {
		goto O
	}
	hf = 0
	if e == hf {
		o = hf
		goto i
	}
	hg = 0
	if e != 1 {
		goto P
	}
	hr = B
	hs = l3
	ht = g
	hu = hg
Q:
	hv = *(*int32)(unsafe.Add(a, uint32(ht)))
	pn = *(*int32)(unsafe.Add(a, uint32(hs)))
	cn = hv + pn
	hw = cn + hu
	*(*int32)(unsafe.Add(a, uint32(hr))) = hw
	hx = base.B2i32(uint32(cn) < uint32(hv)) | base.B2i32(uint32(hw) < uint32(cn))
R:
	if hx == 0 {
		o = e
		goto i
	}
	hy = 2
	hz = l4 << (uint(hy) % 32)
	if c < e {
		goto S
	}
	hA = c
T:
	co = l3 + (hz - c<<(uint(hy)%32))
	cp = e
	cq = l0 + hz
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp == hA {
		w = 1
		goto V
	}
	po = *(*int32)(unsafe.Add(a, uint32(co)))
	hB = 1
	hC = po + hB
	*(*int32)(unsafe.Add(a, uint32(cq))) = hC
	hD = 4
	hE = cp + hB
	if hC == 0 {
		co = co + hD
		cp = hE
		cq = cq + hD
		goto U
	}
	o = hE
i:
	if base.B2i32(l3 == B)|base.B2i32(c <= o) != 0 {
		goto j
	}
	cr = (c - o) & 3
	if cr != 0 {
		goto W
	}
	cu = o
X:
	if 4294967292 < uint32(o-c) {
		goto j
	}
	hK = 2
	hL = cu << (uint(hK) % 32)
	u = l0 + (hL + c<<(uint(hK)%32))
	hM = c - cu
	v = l3 + hL
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = pq
	cv = 4
	pr = *(*int32)(unsafe.Add(a, uint32(v+cv)))
	*(*int32)(unsafe.Add(a, uint32(u+cv))) = pr
	hN = 8
	ps = *(*int32)(unsafe.Add(a, uint32(v+hN)))
	*(*int32)(unsafe.Add(a, uint32(u+hN))) = ps
	hO = 12
	pt = *(*int32)(unsafe.Add(a, uint32(v+hO)))
	*(*int32)(unsafe.Add(a, uint32(u+hO))) = pt
	hP = 16
	hQ = hM - cv
	if hQ != 0 {
		u = u + hP
		hM = hQ
		v = v + hP
		goto Y
	}
j:
	w = 0
V:
	cw = c<<2 + l3 - 4
	hR = l4 - k
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cw)))
	if pu != 0 {
		goto d
	}
	hS = hR + 1
	if hS != 0 {
		cw = cw - 4
		hR = hS
		goto Z
	}
	hT = 2
	aj = l4<<(uint(hT)%32) + l3 - 4
	hU = l4 - c + 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = hU - 1
	if hV <= 0 {
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aj)))
	hX = *(*int32)(unsafe.Add(a, uint32(aj+(0-c<<(uint(hT)%32)))))
	if hW == hX {
		aj = aj - 4
		hU = hV
		goto aa
	}
	if uint32(hW) < uint32(hX) {
		goto d
	}
	cx = l0 + c*12
	hY = 0
	if e != 1 {
		goto ab
	}
	ic = cx
	id = g
	ie = l3
	ig = hY
ac:
	pv = *(*int32)(unsafe.Add(a, uint32(id)))
	pw = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = pv - pw - ig
ad:
	ih = c<<3 - l4<<2
	if ih != 0 {
		goto ae
	}
af:
	q = n ^ 1
	s = w
a:
	cQ = c << 2
	f = l0 + cQ
	m.StepsLeft = b - 1
	Fn16569(m, l5, l0, f, c)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto b
	}
	switch b2 {
	case 0:
		aw = b2
		goto k
	case 1:
		goto ag
	default:
	}
	jb = 2
	cX = 0
	au = l5 + cQ
	cY = f
	jc = c
	jd = cX
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(au)))
	jf = *(*int32)(unsafe.Add(a, uint32(cY)))
	jg = 65535
	jh = jf & jg
	ji = jh * jb
	av = 16
	jj = int32(uint32(jf) >> (uint(av) % 32))
	jk = jj * jb
	cZ = jk + jh*cX + int32(uint32(ji)>>(uint(av)%32))
	c0 = je + ji&jg + cZ<<(uint(av)%32)
	jl = jd + c0
	*(*int32)(unsafe.Add(a, uint32(au))) = jl
	jm = cX * jj
	if uint32(cZ) < uint32(jk) {
		goto ai
	}
	jn = jm
aj:
	jo = int32(uint32(cZ)>>(uint(av)%32)) + jn + base.B2i32(uint32(c0) < uint32(je)) + base.B2i32(uint32(jl) < uint32(c0))
	jp = 4
	jq = jc - 1
	if jq != 0 {
		au = au + jp
		cY = cY + jp
		jc = jq
		jd = jo
		goto ah
	}
	aw = jo
k:
	if s != 0 {
		goto ak
	}
	jJ = aw
al:
	jK = 2
	jL = k << (uint(jK) % 32)
	aB = l5 + jL
	*(*int32)(unsafe.Add(a, uint32(aB))) = jJ
	d = l0 + jL
	c7 = c * 3
	i = l0 + c7<<(uint(jK)%32)
	m.StepsLeft = b - 1
	Fn16569(m, l0, d, i, c)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto b
	}
	if fU != 0 {
		goto am
	}
	jM = 0
	if c != 1 {
		goto an
	}
	jX = f
	jY = f
	jZ = i
	j0 = jM
ao:
	j1 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	pM = *(*int32)(unsafe.Add(a, uint32(jY)))
	dd = j1 + pM
	j2 = dd + j0
	*(*int32)(unsafe.Add(a, uint32(jX))) = j2
	j3 = base.B2i32(uint32(dd) < uint32(j1)) | base.B2i32(uint32(j2) < uint32(dd))
ap:
	j4 = j3
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = j4
	r = k | 1
	if q != 0 {
		goto ar
	}
	kn = 0
	if r != 1 {
		goto as
	}
	kz = l5
	kA = l5
	kB = l0
	kC = kn
at:
	pR = *(*int32)(unsafe.Add(a, uint32(kB)))
	pS = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = pR + pS + kC
l:
	t = 1
	C = 31
	pT = *(*int32)(unsafe.Add(a, uint32(l5)))
	dl = int32(uint32(pT) >> (uint(t) % 32))
	aL = r - t
	if aL == 0 {
		dr = l5
		ds = dl
		goto m
	}
	kD = aL & 3
	if kD != 0 {
		goto au
	}
	do = l5
	kP = l5
	dp = dl
	kQ = aL
av:
	if uint32(r-2) < 3 {
		dr = do
		ds = dp
		goto m
	}
	z = do
	A = kP + 16
	kR = dp
	kS = kQ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = 12
	kU = *(*int32)(unsafe.Add(a, uint32(A-kT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = kU<<(uint(C)%32) + kR
	dq = 4
	kV = 8
	kW = *(*int32)(unsafe.Add(a, uint32(A-kV)))
	*(*int32)(unsafe.Add(a, uint32(z+dq))) = kW<<(uint(C)%32) | int32(uint32(kU)>>(uint(t)%32))
	kX = *(*int32)(unsafe.Add(a, uint32(A-dq)))
	*(*int32)(unsafe.Add(a, uint32(z+kV))) = kX<<(uint(C)%32) | int32(uint32(kW)>>(uint(t)%32))
	kY = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z+kT))) = kY<<(uint(C)%32) | int32(uint32(kX)>>(uint(t)%32))
	kZ = 16
	k0 = z + kZ
	k1 = int32(uint32(kY) >> (uint(t) % 32))
	k2 = kS - dq
	if k2 != 0 {
		z = k0
		A = A + kZ
		kR = k1
		kS = k2
		goto aw
	}
	dr = k0
	ds = k1
m:
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	k3 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = l5 + c<<2
	k4 = 0
	if c != 1 {
		goto ax
	}
	lf = d
	lg = l5
	lh = j
	li = k4
ay:
	lj = *(*int32)(unsafe.Add(a, uint32(lh)))
	pW = *(*int32)(unsafe.Add(a, uint32(lg)))
	dy = lj + pW
	lk = dy + li
	*(*int32)(unsafe.Add(a, uint32(lf))) = lk
	dz = base.B2i32(uint32(dy) < uint32(lj)) | base.B2i32(uint32(lk) < uint32(dy))
az:
	pX = *(*int32)(unsafe.Add(a, uint32(j)))
	pY = *(*int32)(unsafe.Add(a, uint32(aB)))
	ll = pX + (dz + pY)
	*(*int32)(unsafe.Add(a, uint32(j))) = ll
	pZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(ll) < uint32(dz+pZ) {
		goto aA
	}
aB:
	if q != 0 {
		goto aC
	}
	me = 0
	if c != 1 {
		goto aD
	}
	mr = l5
	ms = l5
	mt = l0
	dR = me
aE:
	mu = *(*int32)(unsafe.Add(a, uint32(ms)))
	mv = *(*int32)(unsafe.Add(a, uint32(mt)))
	mw = mu - mv
	*(*int32)(unsafe.Add(a, uint32(mr))) = mw - dR
	dS = base.B2i32(uint32(mu) < uint32(mv)) | base.B2i32(uint32(mw) < uint32(dR))
aF:
	mx = 0
	if c != 1 {
		goto aG
	}
	mK = d
	mL = d
	mM = f
	dX = mx
aH:
	mN = *(*int32)(unsafe.Add(a, uint32(mL)))
	mO = *(*int32)(unsafe.Add(a, uint32(mM)))
	mP = mN - mO
	*(*int32)(unsafe.Add(a, uint32(mK))) = mP - dX
	mQ = base.B2i32(uint32(mN) < uint32(mO)) | base.B2i32(uint32(mP) < uint32(dX))
aI:
	mR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = mR - dS
	mS = 0
	if uint32(dS) <= uint32(mR) {
		dY = mS
		goto n
	}
	mT = 1
	if c <= mT {
		goto aJ
	}
	mU = c
aK:
	a4 = c<<3 + l0 + 4
	mV = mU
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = mV - 1
	if mW == 0 {
		goto aM
	}
	mX = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = mX - 1
	if mX == 0 {
		a4 = a4 + 4
		mV = mW
		goto aL
	}
	dY = mS
n:
	mY = *(*int32)(unsafe.Add(a, uint32(j)))
	mZ = mQ + k3 + dY
	*(*int32)(unsafe.Add(a, uint32(j))) = mY - mZ
	if uint32(mZ) <= uint32(mY) {
		goto e
	}
	a5 = c<<2 + l5 + 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = m0 - 1
	if m0 == 0 {
		a5 = a5 + 4
		goto aN
	}
e:
	m.StepsLeft = b - 1
	Fn16569(m, l0, l1, l3, c)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto b
	}
	m1 = l3 + c<<2
	if e < h {
		goto aO
	}
	m.StepsLeft = b - 1
	qc = Fn16566(m, i, m1, e, F, h)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto b
	}
aP:
	m2 = 0
	if c != 1 {
		goto aQ
	}
	nf = f
	ng = f
	nh = i
	d3 = m2
aR:
	ni = *(*int32)(unsafe.Add(a, uint32(ng)))
	nj = *(*int32)(unsafe.Add(a, uint32(nh)))
	nk = ni - nj
	*(*int32)(unsafe.Add(a, uint32(nf))) = nk - d3
	a9 = base.B2i32(uint32(ni) < uint32(nj)) | base.B2i32(uint32(nk) < uint32(d3))
aS:
	qe = *(*int32)(unsafe.Add(a, uint32(aB)))
	nl = 0
	if c != 1 {
		goto aT
	}
	ny = d
	nz = d
	nA = l0
	d8 = nl
aU:
	nB = *(*int32)(unsafe.Add(a, uint32(nz)))
	nC = *(*int32)(unsafe.Add(a, uint32(nA)))
	nD = nB - nC
	*(*int32)(unsafe.Add(a, uint32(ny))) = nD - d8
	nE = base.B2i32(uint32(nB) < uint32(nC)) | base.B2i32(uint32(nD) < uint32(d8))
aV:
	nF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = nF - a9
	d9 = 0
	if uint32(a9) <= uint32(nF) {
		eb = d9
		goto o
	}
	ea = 1
	if c <= ea {
		goto aW
	}
	nG = c
aX:
	bd = c<<3 + l0 + 4
	nH = nG
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = nH - 1
	if nI == 0 {
		eb = ea
		goto o
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = nJ - 1
	if nJ == 0 {
		bd = bd + 4
		nH = nI
		goto aY
	}
	eb = 0
o:
	nK = 0
	if c != 1 {
		goto aZ
	}
	nX = i
	nY = j
	nZ = f
	eg = nK
a0:
	n0 = *(*int32)(unsafe.Add(a, uint32(nY)))
	n1 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n2 = n0 - n1
	*(*int32)(unsafe.Add(a, uint32(nX))) = n2 - eg
	n3 = base.B2i32(uint32(n0) < uint32(n1)) | base.B2i32(uint32(n2) < uint32(eg))
a1:
	n4 = *(*int32)(unsafe.Add(a, uint32(i)))
	n5 = eb + nE
	*(*int32)(unsafe.Add(a, uint32(i))) = n4 - n5
	if uint32(n5) <= uint32(n4) {
		eh = d9
		goto p
	}
	n6 = 1
	if c <= n6 {
		goto a2
	}
	n7 = c
a3:
	bh = c*12 + l0 + 4
	n8 = n7
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = n8 - 1
	if n9 == 0 {
		goto a5
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = oa - 1
	if oa == 0 {
		bh = bh + 4
		n8 = n9
		goto a4
	}
	eh = d9
p:
	bi = 0
	if c == bi {
		bn = bi
		goto f
	}
	ob = 0
	if c != 1 {
		goto a6
	}
	om = f
	on = f
	oo = l5
	op = ob
a7:
	oq = *(*int32)(unsafe.Add(a, uint32(oo)))
	qh = *(*int32)(unsafe.Add(a, uint32(on)))
	en = oq + qh
	or = en + op
	*(*int32)(unsafe.Add(a, uint32(om))) = or
	os = base.B2i32(uint32(en) < uint32(oq)) | base.B2i32(uint32(or) < uint32(en))
a8:
	if os == 0 {
		bn = bi
		goto f
	}
	if c7 < c {
		goto a9
	}
	ot = c7
ba:
	bm = d
	ou = ot - c + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = ou - 1
	if ov == 0 {
		goto bc
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bm)))
	ow = qi + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ow
	if ow == 0 {
		bm = bm + 4
		ou = ov
		goto bb
	}
	bn = bi
f:
	ox = e + h
	if ox <= c {
		goto q
	}
	bo = 0
	D = l0 + c<<4
	E = ox - c
	if E != 1 {
		goto bd
	}
	oK = d
	oL = d
	oM = D
	es = bo
be:
	oN = *(*int32)(unsafe.Add(a, uint32(oL)))
	oO = *(*int32)(unsafe.Add(a, uint32(oM)))
	oP = oN - oO
	*(*int32)(unsafe.Add(a, uint32(oK))) = oP - es
	oQ = base.B2i32(uint32(oN) < uint32(oO)) | base.B2i32(uint32(oP) < uint32(es))
bf:
	if oQ == 0 {
		et = bo
		goto r
	}
	oR = l2 + l4
	if k < E {
		goto bg
	}
	oS = k
bh:
	oT = oS ^ -1 + oR - c<<2
	bs = l0 + (oR<<2 - c<<3)
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = oT + 1
	if oU == 0 {
		goto bj
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = oV - 1
	if oV == 0 {
		oT = oU
		bs = bs + 4
		goto bi
	}
	et = bo
r:
	oW = *(*int32)(unsafe.Add(a, uint32(D)))
	oX = oW + (a9 + qe - n3 + eh + bn + et)
	*(*int32)(unsafe.Add(a, uint32(D))) = oX
	if uint32(oW) <= uint32(oX) {
		goto q
	}
	bt = D + 4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bt)))
	oY = qj + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oY
	if oY == 0 {
		bt = bt + 4
		goto bk
	}
q:
	m.StepsLeft = b
	return
v:
	c = oZ
	goto w
c:
	fw = 2
	fx = l0 + k<<(uint(fw)%32)
	fy = l1 + c<<(uint(fw)%32)
	fz = 0
	if c != 1 {
		goto bl
	}
	fM = fx
	fN = l0
	fO = fy
	bU = fz
bm:
	fP = *(*int32)(unsafe.Add(a, uint32(fN)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)))
	fR = fP - fQ
	*(*int32)(unsafe.Add(a, uint32(fM))) = fR - bU
	fS = base.B2i32(uint32(fP) < uint32(fQ)) | base.B2i32(uint32(fR) < uint32(bU))
bn:
	fT = Q
	fU = base.B2i32(fS == Q)
	n = 0
	goto K
x:
	G = l0
	H = l1
	I = F
	ex = h & -2
	ey = ew
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(I)))
	o0 = *(*int32)(unsafe.Add(a, uint32(H)))
	bv = ez + o0
	eA = ey + bv
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	bw = 4
	eB = *(*int32)(unsafe.Add(a, uint32(I+bw)))
	o1 = *(*int32)(unsafe.Add(a, uint32(H+bw)))
	bx = eB + o1
	eC = bx + (base.B2i32(uint32(bv) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(G+bw))) = eC
	by = base.B2i32(uint32(bx) < uint32(eB)) | base.B2i32(uint32(eC) < uint32(bx))
	bz = 8
	eD = G + bz
	eE = I + bz
	eF = H + bz
	eG = ex - 2
	if eG != 0 {
		G = eD
		H = eF
		I = eE
		ex = eG
		ey = by
		goto bo
	}
	if h&1 == 0 {
		eN = by
		goto z
	}
	eH = eD
	eI = eF
	eJ = eE
	eK = by
	goto y
A:
	eP = h
	goto B
D:
	eU = l << 2
	bF = l1 + eU
	bG = l0 + eU
	eV = bE
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = o4
	eW = 4
	eX = eV - 1
	if eX != 0 {
		bF = bF + eW
		bG = bG + eW
		eV = eX
		goto bp
	}
	bH = l + bE
	goto E
H:
	N = fc
	O = e5
	P = l0
	fe = c & -2
	bN = fd
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	fg = *(*int32)(unsafe.Add(a, uint32(P)))
	fh = ff - fg
	*(*int32)(unsafe.Add(a, uint32(N))) = fh - bN
	bO = 4
	fi = *(*int32)(unsafe.Add(a, uint32(O+bO)))
	fj = *(*int32)(unsafe.Add(a, uint32(P+bO)))
	fk = fi - fj
	fl = base.B2i32(uint32(ff) < uint32(fg)) | base.B2i32(uint32(fh) < uint32(bN))
	*(*int32)(unsafe.Add(a, uint32(N+bO))) = fk - fl
	fm = base.B2i32(uint32(fi) < uint32(fj)) | base.B2i32(uint32(fk) < uint32(fl))
	bP = 8
	fn = N + bP
	fo = P + bP
	fp = O + bP
	fq = fe - 2
	if fq != 0 {
		N = fn
		O = fp
		P = fo
		fe = fq
		bN = fm
		goto bq
	}
	if c&1 == 0 {
		goto J
	}
	fr = fn
	fs = fp
	ft = fo
	fu = fm
	goto I
bl:
	R = fx
	S = l0
	T = fy
	fA = c & -2
	bQ = fz
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(S)))
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	fD = fB - fC
	*(*int32)(unsafe.Add(a, uint32(R))) = fD - bQ
	bR = 4
	fE = *(*int32)(unsafe.Add(a, uint32(S+bR)))
	fF = *(*int32)(unsafe.Add(a, uint32(T+bR)))
	fG = fE - fF
	fH = base.B2i32(uint32(fB) < uint32(fC)) | base.B2i32(uint32(fD) < uint32(bQ))
	*(*int32)(unsafe.Add(a, uint32(R+bR))) = fG - fH
	bS = base.B2i32(uint32(fE) < uint32(fF)) | base.B2i32(uint32(fG) < uint32(fH))
	bT = 8
	fI = R + bT
	fJ = T + bT
	fK = S + bT
	fL = fA - 2
	if fL != 0 {
		R = fI
		S = fK
		T = fJ
		fA = fL
		bQ = bS
		goto br
	}
	if c&1 == 0 {
		fS = bS
		goto bn
	}
	fM = fI
	fN = fK
	fO = fJ
	bU = bS
	goto bm
L:
	U = l0
	V = l0
	W = fV
	fX = c & -2
	fY = fW
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	pb = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = fZ + pb
	f0 = fY + bW
	*(*int32)(unsafe.Add(a, uint32(U))) = f0
	bX = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(W+bX)))
	pc = *(*int32)(unsafe.Add(a, uint32(V+bX)))
	bY = f1 + pc
	f2 = bY + (base.B2i32(uint32(bW) < uint32(fZ)) | base.B2i32(uint32(f0) < uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(U+bX))) = f2
	bZ = base.B2i32(uint32(bY) < uint32(f1)) | base.B2i32(uint32(f2) < uint32(bY))
	b0 = 8
	f3 = U + b0
	f4 = W + b0
	f5 = V + b0
	f6 = fX - 2
	if f6 != 0 {
		U = f3
		V = f5
		W = f4
		fX = f6
		fY = bZ
		goto bs
	}
	if c&1 == 0 {
		gd = bZ
		goto N
	}
	f7 = f3
	f8 = f5
	f9 = f4
	ga = bZ
	goto M
O:
	ge = 1
	gf = 4
	gg = 0
	if c != ge {
		goto bt
	}
	gs = B
	gt = l3
	gu = g
	gv = gg
bu:
	gw = *(*int32)(unsafe.Add(a, uint32(gu)))
	pg = *(*int32)(unsafe.Add(a, uint32(gt)))
	b8 = gw + pg
	gx = b8 + gv
	*(*int32)(unsafe.Add(a, uint32(gs))) = gx
	b9 = base.B2i32(uint32(b8) < uint32(gw)) | base.B2i32(uint32(gx) < uint32(b8))
bv:
	ca = g - gf
	gy = c + ge
	cb = c<<3 + l3 - gf
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = gy - 1
	if gz <= 0 {
		goto s
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cb)))
	gB = *(*int32)(unsafe.Add(a, uint32(ca)))
	gC = 4
	if gA == gB {
		ca = ca - gC
		gy = gz
		cb = cb - gC
		goto bw
	}
	if uint32(gA) < uint32(gB) {
		goto s
	}
	gD = l0 + c*12
	gE = 0
	if c != 1 {
		goto bx
	}
	gS = gD
	gT = g
	gU = l3
	gV = gE
by:
	ph = *(*int32)(unsafe.Add(a, uint32(gT)))
	pi = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = ph - pi - gV
bz:
	q = n ^ 1
	s = b9
	goto a
bt:
	X = B
	Y = l3
	Z = g
	gh = c & -2
	gi = gg
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	pe = *(*int32)(unsafe.Add(a, uint32(Y)))
	b3 = gj + pe
	gk = gi + b3
	*(*int32)(unsafe.Add(a, uint32(X))) = gk
	b4 = 4
	gl = *(*int32)(unsafe.Add(a, uint32(Z+b4)))
	pf = *(*int32)(unsafe.Add(a, uint32(Y+b4)))
	b5 = gl + pf
	gm = b5 + (base.B2i32(uint32(b3) < uint32(gj)) | base.B2i32(uint32(gk) < uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(X+b4))) = gm
	b6 = base.B2i32(uint32(b5) < uint32(gl)) | base.B2i32(uint32(gm) < uint32(b5))
	b7 = 8
	gn = X + b7
	gp = Z + b7
	gq = Y + b7
	gr = gh - 2
	if gr != 0 {
		X = gn
		Y = gq
		Z = gp
		gh = gr
		gi = b6
		goto bA
	}
	if c&1 == 0 {
		b9 = b6
		goto bv
	}
	gs = gn
	gt = gq
	gu = gp
	gv = b6
	goto bu
s:
	gW = l0 + c*12
	gX = 0
	if c != 1 {
		goto bB
	}
	hb = gW
	hc = l3
	hd = g
	he = gX
bC:
	pj = *(*int32)(unsafe.Add(a, uint32(hc)))
	pk = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = pj - pk - he
bD:
	q = n
	s = b9
	goto a
bx:
	aa = gD
	ab = g
	ac = l3
	gF = c & -2
	cc = gE
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ab)))
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	gI = gG - gH
	*(*int32)(unsafe.Add(a, uint32(aa))) = gI - cc
	cd = 4
	gJ = *(*int32)(unsafe.Add(a, uint32(ab+cd)))
	gK = *(*int32)(unsafe.Add(a, uint32(ac+cd)))
	gL = gJ - gK
	gM = base.B2i32(uint32(gG) < uint32(gH)) | base.B2i32(uint32(gI) < uint32(cc))
	*(*int32)(unsafe.Add(a, uint32(aa+cd))) = gL - gM
	gN = base.B2i32(uint32(gJ) < uint32(gK)) | base.B2i32(uint32(gL) < uint32(gM))
	ce = 8
	gO = aa + ce
	gP = ac + ce
	gQ = ab + ce
	gR = gF - 2
	if gR != 0 {
		aa = gO
		ab = gQ
		ac = gP
		gF = gR
		cc = gN
		goto bE
	}
	if c&1 == 0 {
		goto bz
	}
	gS = gO
	gT = gQ
	gU = gP
	gV = gN
	goto by
bB:
	ad = gW
	ae = l3
	af = g
	gY = c & -2
	cf = gX
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	g0 = *(*int32)(unsafe.Add(a, uint32(af)))
	g1 = gZ - g0
	*(*int32)(unsafe.Add(a, uint32(ad))) = g1 - cf
	cg = 4
	g2 = *(*int32)(unsafe.Add(a, uint32(ae+cg)))
	g3 = *(*int32)(unsafe.Add(a, uint32(af+cg)))
	g4 = g2 - g3
	g5 = base.B2i32(uint32(gZ) < uint32(g0)) | base.B2i32(uint32(g1) < uint32(cf))
	*(*int32)(unsafe.Add(a, uint32(ad+cg))) = g4 - g5
	g6 = base.B2i32(uint32(g2) < uint32(g3)) | base.B2i32(uint32(g4) < uint32(g5))
	ch = 8
	g7 = ad + ch
	g8 = af + ch
	g9 = ae + ch
	ha = gY - 2
	if ha != 0 {
		ad = g7
		ae = g9
		af = g8
		gY = ha
		cf = g6
		goto bF
	}
	if c&1 == 0 {
		goto bD
	}
	hb = g7
	hc = g9
	hd = g8
	he = g6
	goto bC
P:
	ag = B
	ah = l3
	ai = g
	hh = e & -2
	hi = hg
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	pl = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = hj + pl
	hk = hi + ci
	*(*int32)(unsafe.Add(a, uint32(ag))) = hk
	cj = 4
	hl = *(*int32)(unsafe.Add(a, uint32(ai+cj)))
	pm = *(*int32)(unsafe.Add(a, uint32(ah+cj)))
	ck = hl + pm
	hm = ck + (base.B2i32(uint32(ci) < uint32(hj)) | base.B2i32(uint32(hk) < uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ag+cj))) = hm
	cl = base.B2i32(uint32(ck) < uint32(hl)) | base.B2i32(uint32(hm) < uint32(ck))
	cm = 8
	hn = ag + cm
	ho = ai + cm
	hp = ah + cm
	hq = hh - 2
	if hq != 0 {
		ag = hn
		ah = hp
		ai = ho
		hh = hq
		hi = cl
		goto bG
	}
	if e&1 == 0 {
		hx = cl
		goto R
	}
	hr = hn
	hs = hp
	ht = ho
	hu = cl
	goto Q
S:
	hA = e
	goto T
W:
	hF = 2
	hG = o << (uint(hF) % 32)
	cs = l0 + (hG + c<<(uint(hF)%32))
	ct = l3 + hG
	hH = cr
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = pp
	hI = 4
	hJ = hH - 1
	if hJ != 0 {
		cs = cs + hI
		ct = ct + hI
		hH = hJ
		goto bH
	}
	cu = o + cr
	goto X
d:
	cB = c * 12
	cC = l0 + cB
	if e == 0 {
		goto bI
	}
	ii = 0
	if e != 1 {
		goto bJ
	}
	iv = cC
	iw = l3
	ix = g
	cH = ii
bK:
	iy = *(*int32)(unsafe.Add(a, uint32(iw)))
	iz = *(*int32)(unsafe.Add(a, uint32(ix)))
	iA = iy - iz
	*(*int32)(unsafe.Add(a, uint32(iv))) = iA - cH
	iB = base.B2i32(uint32(iy) < uint32(iz)) | base.B2i32(uint32(iA) < uint32(cH))
bL:
	if iB == 0 {
		p = e
		goto t
	}
	iC = 2
	iD = l4 << (uint(iC) % 32)
	if c < e {
		goto bM
	}
	iE = c
bN:
	cI = l0 + (iD + c<<3)
	cJ = e
	cK = l3 + (iD - c<<(uint(iC)%32))
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == iE {
		q = n
		s = w
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cK)))
	iG = 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iF - iG
	iH = 4
	iI = cJ + iG
	if iF == 0 {
		cI = cI + iH
		cJ = iI
		cK = cK + iH
		goto bO
	}
	p = iI
t:
	if base.B2i32(l3 == cC)|base.B2i32(c <= p) != 0 {
		q = n
		s = w
		goto a
	}
	cL = (c - p) & 3
	if cL != 0 {
		goto bP
	}
	cO = p
bQ:
	if 4294967292 < uint32(p-c) {
		q = n
		s = w
		goto a
	}
	iN = cO << 2
	x = l3 + iN
	iO = c - cO
	y = l0 + (iN + cB)
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = py
	cP = 4
	pz = *(*int32)(unsafe.Add(a, uint32(x+cP)))
	*(*int32)(unsafe.Add(a, uint32(y+cP))) = pz
	iP = 8
	pA = *(*int32)(unsafe.Add(a, uint32(x+iP)))
	*(*int32)(unsafe.Add(a, uint32(y+iP))) = pA
	iQ = 12
	pB = *(*int32)(unsafe.Add(a, uint32(x+iQ)))
	*(*int32)(unsafe.Add(a, uint32(y+iQ))) = pB
	iR = 16
	iS = iO - cP
	if iS != 0 {
		x = x + iR
		iO = iS
		y = y + iR
		goto bR
	}
	q = n
	s = w
	goto a
ab:
	ak = cx
	al = g
	am = l3
	hZ = e & -2
	cy = hY
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(al)))
	h1 = *(*int32)(unsafe.Add(a, uint32(am)))
	h2 = h0 - h1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h2 - cy
	cz = 4
	h3 = *(*int32)(unsafe.Add(a, uint32(al+cz)))
	h4 = *(*int32)(unsafe.Add(a, uint32(am+cz)))
	h5 = h3 - h4
	h6 = base.B2i32(uint32(h0) < uint32(h1)) | base.B2i32(uint32(h2) < uint32(cy))
	*(*int32)(unsafe.Add(a, uint32(ak+cz))) = h5 - h6
	h7 = base.B2i32(uint32(h3) < uint32(h4)) | base.B2i32(uint32(h5) < uint32(h6))
	cA = 8
	h8 = ak + cA
	h9 = am + cA
	ia = al + cA
	ib = hZ - 2
	if ib != 0 {
		ak = h8
		al = ia
		am = h9
		hZ = ib
		cy = h7
		goto bS
	}
	if e&1 == 0 {
		goto ad
	}
	ic = h8
	id = ia
	ie = h9
	ig = h7
	goto ac
ae:
	base.MemoryFill(m, cx+e<<2, int32(0), ih)
	goto af
bI:
	p = 0
	goto t
bJ:
	an = cC
	ao = l3
	ap = g
	ij = e & -2
	cD = ii
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ao)))
	il = *(*int32)(unsafe.Add(a, uint32(ap)))
	im = ik - il
	*(*int32)(unsafe.Add(a, uint32(an))) = im - cD
	cE = 4
	in = *(*int32)(unsafe.Add(a, uint32(ao+cE)))
	io = *(*int32)(unsafe.Add(a, uint32(ap+cE)))
	ip = in - io
	iq = base.B2i32(uint32(ik) < uint32(il)) | base.B2i32(uint32(im) < uint32(cD))
	*(*int32)(unsafe.Add(a, uint32(an+cE))) = ip - iq
	cF = base.B2i32(uint32(in) < uint32(io)) | base.B2i32(uint32(ip) < uint32(iq))
	cG = 8
	ir = an + cG
	is = ap + cG
	it = ao + cG
	iu = ij - 2
	if iu != 0 {
		an = ir
		ao = it
		ap = is
		ij = iu
		cD = cF
		goto bT
	}
	if e&1 == 0 {
		iB = cF
		goto bL
	}
	iv = ir
	iw = it
	ix = is
	cH = cF
	goto bK
bM:
	iE = e
	goto bN
bP:
	iJ = p << 2
	cM = l3 + iJ
	cN = l0 + (iJ + cB)
	iK = cL
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = px
	iL = 4
	iM = iK - 1
	if iM != 0 {
		cM = cM + iL
		cN = cN + iL
		iK = iM
		goto bU
	}
	cO = p + cL
	goto bQ
b:
	m.StepsLeft = b
	return
ag:
	aq = l5 + cQ
	iT = 0
	if c != 1 {
		goto bV
	}
	i4 = aq
	i5 = aq
	i6 = f
	i7 = iT
bW:
	i8 = *(*int32)(unsafe.Add(a, uint32(i6)))
	pF = *(*int32)(unsafe.Add(a, uint32(i5)))
	cW = i8 + pF
	i9 = cW + i7
	*(*int32)(unsafe.Add(a, uint32(i4))) = i9
	ja = base.B2i32(uint32(cW) < uint32(i8)) | base.B2i32(uint32(i9) < uint32(cW))
bX:
	aw = ja
	goto k
bV:
	ar = aq
	as = aq
	at = f
	iU = c & -2
	iV = iT
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(at)))
	pD = *(*int32)(unsafe.Add(a, uint32(as)))
	cR = iW + pD
	iX = iV + cR
	*(*int32)(unsafe.Add(a, uint32(ar))) = iX
	cS = 4
	iY = *(*int32)(unsafe.Add(a, uint32(at+cS)))
	pE = *(*int32)(unsafe.Add(a, uint32(as+cS)))
	cT = iY + pE
	iZ = cT + (base.B2i32(uint32(cR) < uint32(iW)) | base.B2i32(uint32(iX) < uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ar+cS))) = iZ
	cU = base.B2i32(uint32(cT) < uint32(iY)) | base.B2i32(uint32(iZ) < uint32(cT))
	cV = 8
	i0 = ar + cV
	i1 = at + cV
	i2 = as + cV
	i3 = iU - 2
	if i3 != 0 {
		ar = i0
		as = i2
		at = i1
		iU = i3
		iV = cU
		goto bY
	}
	if c&1 == 0 {
		ja = cU
		goto bX
	}
	i4 = i0
	i5 = i2
	i6 = i1
	i7 = cU
	goto bW
ai:
	jn = jm + 65536
	goto aj
ak:
	ax = l5 + c<<2
	jr = 0
	if c != 1 {
		goto bZ
	}
	jC = ax
	jD = ax
	jE = l0
	jF = jr
b0:
	jG = *(*int32)(unsafe.Add(a, uint32(jE)))
	pI = *(*int32)(unsafe.Add(a, uint32(jD)))
	c6 = jG + pI
	jH = c6 + jF
	*(*int32)(unsafe.Add(a, uint32(jC))) = jH
	jI = base.B2i32(uint32(c6) < uint32(jG)) | base.B2i32(uint32(jH) < uint32(c6))
b1:
	jJ = jI + (aw + b2)
	goto al
bZ:
	ay = ax
	az = ax
	aA = l0
	js = c & -2
	jt = jr
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aA)))
	pG = *(*int32)(unsafe.Add(a, uint32(az)))
	c1 = ju + pG
	jv = jt + c1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jv
	c2 = 4
	jw = *(*int32)(unsafe.Add(a, uint32(aA+c2)))
	pH = *(*int32)(unsafe.Add(a, uint32(az+c2)))
	c3 = jw + pH
	jx = c3 + (base.B2i32(uint32(c1) < uint32(ju)) | base.B2i32(uint32(jv) < uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ay+c2))) = jx
	c4 = base.B2i32(uint32(c3) < uint32(jw)) | base.B2i32(uint32(jx) < uint32(c3))
	c5 = 8
	jy = ay + c5
	jz = aA + c5
	jA = az + c5
	jB = js - 2
	if jB != 0 {
		ay = jy
		az = jA
		aA = jz
		js = jB
		jt = c4
		goto b2
	}
	if c&1 == 0 {
		jI = c4
		goto b1
	}
	jC = jy
	jD = jA
	jE = jz
	jF = c4
	goto b0
am:
	j4 = 0
	goto aq
an:
	aC = f
	aD = f
	aE = i
	jN = c & -2
	jO = jM
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aE)))
	pK = *(*int32)(unsafe.Add(a, uint32(aD)))
	c8 = jP + pK
	jQ = jO + c8
	*(*int32)(unsafe.Add(a, uint32(aC))) = jQ
	c9 = 4
	jR = *(*int32)(unsafe.Add(a, uint32(aE+c9)))
	pL = *(*int32)(unsafe.Add(a, uint32(aD+c9)))
	da = jR + pL
	jS = da + (base.B2i32(uint32(c8) < uint32(jP)) | base.B2i32(uint32(jQ) < uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aC+c9))) = jS
	db = base.B2i32(uint32(da) < uint32(jR)) | base.B2i32(uint32(jS) < uint32(da))
	dc = 8
	jT = aC + dc
	jU = aE + dc
	jV = aD + dc
	jW = jN - 2
	if jW != 0 {
		aC = jT
		aD = jV
		aE = jU
		jN = jW
		jO = db
		goto b3
	}
	if c&1 == 0 {
		j3 = db
		goto ap
	}
	jX = jT
	jY = jV
	jZ = jU
	j0 = db
	goto ao
ar:
	j5 = 0
	if r != 1 {
		goto b4
	}
	kj = l5
	kk = l5
	kl = l0
	km = j5
b5:
	pN = *(*int32)(unsafe.Add(a, uint32(kk)))
	pO = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = pN - pO - km
b6:
	goto l
b4:
	aF = l5
	aG = l5
	aH = l0
	j6 = r & -2
	de = j5
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	j9 = j7 - j8
	*(*int32)(unsafe.Add(a, uint32(aF))) = j9 - de
	df = 4
	ka = *(*int32)(unsafe.Add(a, uint32(aG+df)))
	kb = *(*int32)(unsafe.Add(a, uint32(aH+df)))
	kc = ka - kb
	kd = base.B2i32(uint32(j7) < uint32(j8)) | base.B2i32(uint32(j9) < uint32(de))
	*(*int32)(unsafe.Add(a, uint32(aF+df))) = kc - kd
	ke = base.B2i32(uint32(ka) < uint32(kb)) | base.B2i32(uint32(kc) < uint32(kd))
	dg = 8
	kf = aF + dg
	kg = aH + dg
	kh = aG + dg
	ki = j6 - 2
	if ki != 0 {
		aF = kf
		aG = kh
		aH = kg
		j6 = ki
		de = ke
		goto b7
	}
	if r&1 == 0 {
		goto b6
	}
	kj = kf
	kk = kh
	kl = kg
	km = ke
	goto b5
as:
	aI = l5
	aJ = l5
	aK = l0
	ko = r & -2
	kp = kn
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aK)))
	pP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dh = kq + pP
	kr = kp + dh
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	di = 4
	ks = *(*int32)(unsafe.Add(a, uint32(aK+di)))
	pQ = *(*int32)(unsafe.Add(a, uint32(aJ+di)))
	dj = ks + pQ
	kt = dj + (base.B2i32(uint32(dh) < uint32(kq)) | base.B2i32(uint32(kr) < uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aI+di))) = kt
	ku = base.B2i32(uint32(dj) < uint32(ks)) | base.B2i32(uint32(kt) < uint32(dj))
	dk = 8
	kv = aI + dk
	kw = aK + dk
	kx = aJ + dk
	ky = ko - 2
	if ky != 0 {
		aI = kv
		aJ = kx
		aK = kw
		ko = ky
		kp = ku
		goto b8
	}
	if r&1 == 0 {
		goto l
	}
	kz = kv
	kA = kx
	kB = kw
	kC = ku
	goto at
au:
	dm = l5
	kE = l5
	kF = kD
	kG = dl
	kH = aL
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = 4
	dn = kE + kI
	kJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = kG + kJ<<(uint(C)%32)
	kK = 1
	kL = kH - kK
	kM = dm + kI
	kN = int32(uint32(kJ) >> (uint(t) % 32))
	kO = kF - kK
	if kO != 0 {
		dm = kM
		kE = dn
		kF = kO
		kG = kN
		kH = kL
		goto b9
	}
	do = kM
	kP = dn
	dp = kN
	kQ = kL
	goto av
ax:
	aM = d
	aN = l5
	aO = j
	k5 = c & -2
	k6 = k4
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	pU = *(*int32)(unsafe.Add(a, uint32(aN)))
	dt = k7 + pU
	k8 = k6 + dt
	*(*int32)(unsafe.Add(a, uint32(aM))) = k8
	du = 4
	k9 = *(*int32)(unsafe.Add(a, uint32(aO+du)))
	pV = *(*int32)(unsafe.Add(a, uint32(aN+du)))
	dv = k9 + pV
	la = dv + (base.B2i32(uint32(dt) < uint32(k7)) | base.B2i32(uint32(k8) < uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aM+du))) = la
	dw = base.B2i32(uint32(dv) < uint32(k9)) | base.B2i32(uint32(la) < uint32(dv))
	dx = 8
	lb = aM + dx
	lc = aO + dx
	ld = aN + dx
	le = k5 - 2
	if le != 0 {
		aM = lb
		aN = ld
		aO = lc
		k5 = le
		k6 = dw
		goto ca
	}
	if c&1 == 0 {
		dz = dw
		goto az
	}
	lf = lb
	lg = ld
	lh = lc
	li = dw
	goto ay
aA:
	aP = j + 4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	lm = p0 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lm
	if lm == 0 {
		aP = aP + 4
		goto cb
	}
	goto aB
aC:
	ln = 0
	if c != 1 {
		goto cc
	}
	ly = l5
	lz = l5
	lA = l0
	lB = ln
cd:
	lC = *(*int32)(unsafe.Add(a, uint32(lA)))
	p3 = *(*int32)(unsafe.Add(a, uint32(lz)))
	dF = lC + p3
	lD = dF + lB
	*(*int32)(unsafe.Add(a, uint32(ly))) = lD
	lE = base.B2i32(uint32(dF) < uint32(lC)) | base.B2i32(uint32(lD) < uint32(dF))
ce:
	lF = 0
	if c != 1 {
		goto cf
	}
	lQ = d
	lR = d
	lS = f
	lT = lF
cg:
	lU = *(*int32)(unsafe.Add(a, uint32(lS)))
	p6 = *(*int32)(unsafe.Add(a, uint32(lR)))
	dL = lU + p6
	lV = dL + lT
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lV
	lW = base.B2i32(uint32(dL) < uint32(lU)) | base.B2i32(uint32(lV) < uint32(dL))
ch:
	lX = *(*int32)(unsafe.Add(a, uint32(d)))
	lY = lE + lX
	*(*int32)(unsafe.Add(a, uint32(d))) = lY
	lZ = 0
	if uint32(lX) <= uint32(lY) {
		dM = lZ
		goto u
	}
	l6 = 1
	if c <= l6 {
		goto ci
	}
	l7 = c
cj:
	aW = c<<3 + l0 + 4
	l8 = l7
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = l8 - 1
	if l9 == 0 {
		goto cl
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	ma = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ma
	if ma == 0 {
		aW = aW + 4
		l8 = l9
		goto ck
	}
	dM = lZ
u:
	mb = *(*int32)(unsafe.Add(a, uint32(j)))
	mc = mb + (lW + k3 + dM)
	*(*int32)(unsafe.Add(a, uint32(j))) = mc
	if uint32(mb) <= uint32(mc) {
		goto e
	}
	aX = c<<2 + l5 + 4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	md = p8 + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = md
	if md == 0 {
		aX = aX + 4
		goto cm
	}
	goto e
cc:
	aQ = l5
	aR = l5
	aS = l0
	lo = c & -2
	lp = ln
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aS)))
	p1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	dA = lq + p1
	lr = lp + dA
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lr
	dB = 4
	ls = *(*int32)(unsafe.Add(a, uint32(aS+dB)))
	p2 = *(*int32)(unsafe.Add(a, uint32(aR+dB)))
	dC = ls + p2
	lt = dC + (base.B2i32(uint32(dA) < uint32(lq)) | base.B2i32(uint32(lr) < uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aQ+dB))) = lt
	dD = base.B2i32(uint32(dC) < uint32(ls)) | base.B2i32(uint32(lt) < uint32(dC))
	dE = 8
	lu = aQ + dE
	lv = aS + dE
	lw = aR + dE
	lx = lo - 2
	if lx != 0 {
		aQ = lu
		aR = lw
		aS = lv
		lo = lx
		lp = dD
		goto cn
	}
	if c&1 == 0 {
		lE = dD
		goto ce
	}
	ly = lu
	lz = lw
	lA = lv
	lB = dD
	goto cd
cf:
	aT = d
	aU = d
	aV = f
	lG = c & -2
	lH = lF
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aV)))
	p4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	dG = lI + p4
	lJ = lH + dG
	*(*int32)(unsafe.Add(a, uint32(aT))) = lJ
	dH = 4
	lK = *(*int32)(unsafe.Add(a, uint32(aV+dH)))
	p5 = *(*int32)(unsafe.Add(a, uint32(aU+dH)))
	dI = lK + p5
	lL = dI + (base.B2i32(uint32(dG) < uint32(lI)) | base.B2i32(uint32(lJ) < uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aT+dH))) = lL
	dJ = base.B2i32(uint32(dI) < uint32(lK)) | base.B2i32(uint32(lL) < uint32(dI))
	dK = 8
	lM = aT + dK
	lN = aV + dK
	lO = aU + dK
	lP = lG - 2
	if lP != 0 {
		aT = lM
		aU = lO
		aV = lN
		lG = lP
		lH = dJ
		goto co
	}
	if c&1 == 0 {
		lW = dJ
		goto ch
	}
	lQ = lM
	lR = lO
	lS = lN
	lT = dJ
	goto cg
ci:
	l7 = l6
	goto cj
cl:
	dM = 1
	goto u
aD:
	aY = l5
	aZ = l5
	a0 = l0
	mf = c & -2
	dN = me
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	mh = *(*int32)(unsafe.Add(a, uint32(a0)))
	mi = mg - mh
	*(*int32)(unsafe.Add(a, uint32(aY))) = mi - dN
	dO = 4
	mj = *(*int32)(unsafe.Add(a, uint32(aZ+dO)))
	mk = *(*int32)(unsafe.Add(a, uint32(a0+dO)))
	ml = mj - mk
	mm = base.B2i32(uint32(mg) < uint32(mh)) | base.B2i32(uint32(mi) < uint32(dN))
	*(*int32)(unsafe.Add(a, uint32(aY+dO))) = ml - mm
	dP = base.B2i32(uint32(mj) < uint32(mk)) | base.B2i32(uint32(ml) < uint32(mm))
	dQ = 8
	mn = aY + dQ
	mo = a0 + dQ
	mp = aZ + dQ
	mq = mf - 2
	if mq != 0 {
		aY = mn
		aZ = mp
		a0 = mo
		mf = mq
		dN = dP
		goto cp
	}
	if c&1 == 0 {
		dS = dP
		goto aF
	}
	mr = mn
	ms = mp
	mt = mo
	dR = dP
	goto aE
aG:
	a1 = d
	a2 = d
	a3 = f
	my = c & -2
	dT = mx
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = *(*int32)(unsafe.Add(a, uint32(a2)))
	mA = *(*int32)(unsafe.Add(a, uint32(a3)))
	mB = mz - mA
	*(*int32)(unsafe.Add(a, uint32(a1))) = mB - dT
	dU = 4
	mC = *(*int32)(unsafe.Add(a, uint32(a2+dU)))
	mD = *(*int32)(unsafe.Add(a, uint32(a3+dU)))
	mE = mC - mD
	mF = base.B2i32(uint32(mz) < uint32(mA)) | base.B2i32(uint32(mB) < uint32(dT))
	*(*int32)(unsafe.Add(a, uint32(a1+dU))) = mE - mF
	dV = base.B2i32(uint32(mC) < uint32(mD)) | base.B2i32(uint32(mE) < uint32(mF))
	dW = 8
	mG = a1 + dW
	mH = a3 + dW
	mI = a2 + dW
	mJ = my - 2
	if mJ != 0 {
		a1 = mG
		a2 = mI
		a3 = mH
		my = mJ
		dT = dV
		goto cq
	}
	if c&1 == 0 {
		mQ = dV
		goto aI
	}
	mK = mG
	mL = mI
	mM = mH
	dX = dV
	goto aH
aJ:
	mU = mT
	goto aK
aM:
	dY = 1
	goto n
aO:
	m.StepsLeft = b - 1
	qa = Fn16566(m, i, F, h, m1, e)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto b
	}
	goto aP
aQ:
	a6 = f
	a7 = f
	a8 = i
	m3 = c & -2
	dZ = m2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m6 = m4 - m5
	*(*int32)(unsafe.Add(a, uint32(a6))) = m6 - dZ
	d0 = 4
	m7 = *(*int32)(unsafe.Add(a, uint32(a7+d0)))
	m8 = *(*int32)(unsafe.Add(a, uint32(a8+d0)))
	m9 = m7 - m8
	na = base.B2i32(uint32(m4) < uint32(m5)) | base.B2i32(uint32(m6) < uint32(dZ))
	*(*int32)(unsafe.Add(a, uint32(a6+d0))) = m9 - na
	d1 = base.B2i32(uint32(m7) < uint32(m8)) | base.B2i32(uint32(m9) < uint32(na))
	d2 = 8
	nb = a6 + d2
	nc = a8 + d2
	nd = a7 + d2
	ne = m3 - 2
	if ne != 0 {
		a6 = nb
		a7 = nd
		a8 = nc
		m3 = ne
		dZ = d1
		goto cr
	}
	if c&1 == 0 {
		a9 = d1
		goto aS
	}
	nf = nb
	ng = nd
	nh = nc
	d3 = d1
	goto aR
aT:
	ba = d
	bb = d
	bc = l0
	nm = c & -2
	d4 = nl
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bb)))
	no = *(*int32)(unsafe.Add(a, uint32(bc)))
	np = nn - no
	*(*int32)(unsafe.Add(a, uint32(ba))) = np - d4
	d5 = 4
	nq = *(*int32)(unsafe.Add(a, uint32(bb+d5)))
	nr = *(*int32)(unsafe.Add(a, uint32(bc+d5)))
	ns = nq - nr
	nt = base.B2i32(uint32(nn) < uint32(no)) | base.B2i32(uint32(np) < uint32(d4))
	*(*int32)(unsafe.Add(a, uint32(ba+d5))) = ns - nt
	d6 = base.B2i32(uint32(nq) < uint32(nr)) | base.B2i32(uint32(ns) < uint32(nt))
	d7 = 8
	nu = ba + d7
	nv = bc + d7
	nw = bb + d7
	nx = nm - 2
	if nx != 0 {
		ba = nu
		bb = nw
		bc = nv
		nm = nx
		d4 = d6
		goto cs
	}
	if c&1 == 0 {
		nE = d6
		goto aV
	}
	ny = nu
	nz = nw
	nA = nv
	d8 = d6
	goto aU
aW:
	nG = ea
	goto aX
aZ:
	be = i
	bf = j
	bg = f
	nL = c & -2
	ec = nK
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bf)))
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	nO = nM - nN
	*(*int32)(unsafe.Add(a, uint32(be))) = nO - ec
	ed = 4
	nP = *(*int32)(unsafe.Add(a, uint32(bf+ed)))
	nQ = *(*int32)(unsafe.Add(a, uint32(bg+ed)))
	nR = nP - nQ
	nS = base.B2i32(uint32(nM) < uint32(nN)) | base.B2i32(uint32(nO) < uint32(ec))
	*(*int32)(unsafe.Add(a, uint32(be+ed))) = nR - nS
	ee = base.B2i32(uint32(nP) < uint32(nQ)) | base.B2i32(uint32(nR) < uint32(nS))
	ef = 8
	nT = be + ef
	nU = bg + ef
	nV = bf + ef
	nW = nL - 2
	if nW != 0 {
		be = nT
		bf = nV
		bg = nU
		nL = nW
		ec = ee
		goto ct
	}
	if c&1 == 0 {
		n3 = ee
		goto a1
	}
	nX = nT
	nY = nV
	nZ = nU
	eg = ee
	goto a0
a2:
	n7 = n6
	goto a3
a5:
	eh = -1
	goto p
a6:
	bj = f
	bk = f
	bl = l5
	oc = c & -2
	od = ob
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bl)))
	qf = *(*int32)(unsafe.Add(a, uint32(bk)))
	ei = oe + qf
	of = od + ei
	*(*int32)(unsafe.Add(a, uint32(bj))) = of
	ej = 4
	og = *(*int32)(unsafe.Add(a, uint32(bl+ej)))
	qg = *(*int32)(unsafe.Add(a, uint32(bk+ej)))
	ek = og + qg
	oh = ek + (base.B2i32(uint32(ei) < uint32(oe)) | base.B2i32(uint32(of) < uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bj+ej))) = oh
	el = base.B2i32(uint32(ek) < uint32(og)) | base.B2i32(uint32(oh) < uint32(ek))
	em = 8
	oi = bj + em
	oj = bl + em
	ok = bk + em
	ol = oc - 2
	if ol != 0 {
		bj = oi
		bk = ok
		bl = oj
		oc = ol
		od = el
		goto cu
	}
	if c&1 == 0 {
		os = el
		goto a8
	}
	om = oi
	on = ok
	oo = oj
	op = el
	goto a7
a9:
	ot = c
	goto ba
bc:
	bn = 1
	goto f
bd:
	bp = d
	bq = d
	br = D
	oy = E & -2
	eo = bo
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bq)))
	oA = *(*int32)(unsafe.Add(a, uint32(br)))
	oB = oz - oA
	*(*int32)(unsafe.Add(a, uint32(bp))) = oB - eo
	ep = 4
	oC = *(*int32)(unsafe.Add(a, uint32(bq+ep)))
	oD = *(*int32)(unsafe.Add(a, uint32(br+ep)))
	oE = oC - oD
	oF = base.B2i32(uint32(oz) < uint32(oA)) | base.B2i32(uint32(oB) < uint32(eo))
	*(*int32)(unsafe.Add(a, uint32(bp+ep))) = oE - oF
	eq = base.B2i32(uint32(oC) < uint32(oD)) | base.B2i32(uint32(oE) < uint32(oF))
	er = 8
	oG = bp + er
	oH = br + er
	oI = bq + er
	oJ = oy - 2
	if oJ != 0 {
		bp = oG
		bq = oI
		br = oH
		oy = oJ
		eo = eq
		goto cv
	}
	if E&1 == 0 {
		oQ = eq
		goto bf
	}
	oK = oG
	oL = oI
	oM = oH
	es = eq
	goto be
bg:
	oS = E
	goto bh
bj:
	et = -1
	goto r
}
func Fn16568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, d, c, f, bP, bQ, bR, bS, p, ap, bT, aq, bU, bV, bW, bX int32
	var bY, q, r, s, bZ, ar, b0, b1, b2, as, b3, b4, b5, b6, b7, at int32
	var b8, b9, ca, cb, cc, cd, ce, cf, hu, hv, cg, t, u, v, ch, au int32
	var ci, cj, ck, av, cl, cm, cn, co, cp, aw, cq, cr, cs, ct, cu, cv int32
	var cw, cx, hw, hx, cy, cz, cA, cB, cC, ax, cD, ay, cE, cF, cG, cH int32
	var cI, w, x, y, cJ, az, cK, cL, cM, aA, cN, cO, cP, cQ, cR, aB int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, hy, hz, c0, c1, c2, z, A, B int32
	var c3, aC, c4, c5, c6, aD, c7, c8, c9, da, aE, aF, db, dc, dd, de int32
	var df, dg, dh, aG, di, dj, dk, dl, h, e, aH, dm, dn, C, aI, do int32
	var aJ, dp, dq, dr, ds, dt, D, E, F, du, aK, dv, dw, dx, aL, dy int32
	var dz, dA, dB, dC, aM, dD, dE, dF, dG, dH, dI, dJ, dK, hA, hB, dL int32
	var G, H, I, dM, aN, dN, dO, dP, aO, dQ, dR, dS, dT, dU, aP, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, hC, hD, d3, d4, aQ, d5, hE, d6, d7 int32
	var J, d8, d9, aR, ea, aS, eb, ec, ed, ee, ef, K, L, N, eg, aT int32
	var eh, ei, ej, aU, ek, el, em, en, eo, aV, ep, eq, er, es, et, eu int32
	var ev, ew, hF, hG, ex, ey, ez, O, P, Q, eA, aW, eB, eC, eD, aX int32
	var eE, eF, eG, eH, aY, aZ, eI, eJ, eK, eL, eM, eN, eO, a0, eP, eQ int32
	var eR, eS, eT, eU, a1, a2, a3, eV, eW, eX, eY, i, a4, a5, eZ, a6 int32
	var a7, e0, hH, e1, e2, a8, a9, e3, k, e4, l, hI, ba, hJ, e5, hK int32
	var e6, hL, e7, e8, j, e9, fa, hM, hN, fb, R, bb, fc, hO, hP, fd int32
	var fe, hQ, bc, bd, ff, fg, fh, fi, hR, hS, fj, S, be, fk, hT, hU int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, hV, hW, fu, bf, bg, bh, fv int32
	var fw, hX, hY, fx, T, bi, fy, hZ, h0, fz, fA, fB, h1, fC, fD, h2 int32
	var h3, fE, U, bj, fF, h4, h5, fG, fH, h6, g, fI, V, W, X, fJ int32
	var fK, fL, h7, bk, fM, bl, fN, h8, bm, fO, bn, bo, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, h9, bp, fY, bq, fZ, Y, Z, aa, f0, f1, f2 int32
	var ia, br, f3, bs, f4, ib, bt, f5, bu, bv, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, ic, bw, gf, gg, ab, n, gh, gi, ac, ad, ae, gj, gk int32
	var gl, id, bx, gm, by, gn, ie, bz, gp, bA, bB, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, ig, bC, gz, gA, gB, af, gC, gD, ih, gE, ag, o int32
	var gF, gG, ah, ai, aj, gH, gI, gJ, ii, bD, gK, bE, gL, ij, bF, gM int32
	var bG, bH, gN, gO, gP, gQ, gR, gS, gT, gU, gV, ik, bI, gW, gX, gY int32
	var ak, al, am, gZ, bJ, g0, g1, g2, bK, g3, g4, g5, g6, bL, bM, g7 int32
	var g8, g9, ha, hb, hc, hd, bN, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, an, il, ho, hp, hq, hr, hs, ao, im, ht int32
	bO = 1
	d = l2 >> (uint(bO) % 32)
	c = l2 - d
	f = l4 - c
	bP = c << 2
	if l2&bO == 0 {
		goto o
	}
	cy = d << 2
	cz = *(*int32)(unsafe.Add(a, uint32(l1+cy)))
	if cz != 0 {
		goto d
	}
	cA = 2
	cB = l1 + c<<(uint(cA)%32)
	cC = 4
	ax = l1 + cy - cC
	cD = d + 1
	ay = l2<<(uint(cA)%32) + l1 - cC
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD - 1
	if cE <= 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	cH = 4
	if cF == cG {
		ax = ax - cH
		cD = cE
		ay = ay - cH
		goto p
	}
	if uint32(cF) < uint32(cG) {
		goto d
	}
	cI = 0
	if d != 1 {
		goto q
	}
	cW = l0
	cX = cB
	cY = l1
	cZ = cI
r:
	hy = *(*int32)(unsafe.Add(a, uint32(cX)))
	hz = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = hy - hz - cZ
s:
	*(*int32)(unsafe.Add(a, uint32(l0+d<<2))) = 0
	h = 1
h:
	e = l0 + bP
	if c == f {
		goto t
	}
	d3 = 1
	d4 = 2
	aQ = l2<<(uint(d4)%32) - d<<(uint(d4)%32) + l3 - 4
	d5 = l4 + d<<(uint(d3)%32) - l2<<(uint(d3)%32)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hE != 0 {
		goto e
	}
	d6 = d5 + 1
	if d6 != 0 {
		aQ = aQ - 4
		d5 = d6
		goto u
	}
	d7 = l4 + d
	J = 2
	d8 = 4
	d9 = l3 + c<<(uint(J)%32)
	aR = d7<<(uint(J)%32) - l2<<(uint(J)%32) + l3 - d8
	ea = d7 - l2 + 1
	aS = l4<<(uint(J)%32) + l3 - d8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = ea - 1
	if eb <= 0 {
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aS)))
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	ee = 4
	if ec == ed {
		aR = aR - ee
		ea = eb
		aS = aS - ee
		goto v
	}
	if uint32(ec) < uint32(ed) {
		goto e
	}
	ef = 0
	if f != 1 {
		goto w
	}
	et = e
	eu = d9
	ev = l3
	ew = ef
x:
	hF = *(*int32)(unsafe.Add(a, uint32(eu)))
	hG = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(et))) = hF - hG - ew
y:
	ex = (c - f) << 2
	if ex != 0 {
		goto z
	}
A:
	j = h ^ 1
a:
	if c <= 29 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn16568(m, l5, l0, c, e, c, l5+c<<3)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto b
	}
C:
	if f < d {
		goto D
	}
	fu = c << 2
	bf = l3 + fu
	bg = l1 + fu
	if d <= 29 {
		goto E
	}
	fB = c << 3
	m.StepsLeft = b - 1
	Fn16568(m, l0+fB, bg, d, bf, d, l5+fB)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto b
	}
c:
	if c <= 29 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn16568(m, l0, l1, c, l3, c, l5+c<<3)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto b
	}
G:
	g = l0 + c<<3
	fI = 0
	if c != 1 {
		goto H
	}
	fT = g
	fU = e
	fV = g
	fW = fI
I:
	fX = *(*int32)(unsafe.Add(a, uint32(fV)))
	h9 = *(*int32)(unsafe.Add(a, uint32(fU)))
	bp = fX + h9
	fY = bp + fW
	*(*int32)(unsafe.Add(a, uint32(fT))) = fY
	bq = base.B2i32(uint32(bp) < uint32(fX)) | base.B2i32(uint32(fY) < uint32(bp))
J:
	fZ = 0
	if c != 1 {
		goto K
	}
	ga = e
	gb = g
	gc = l0
	gd = fZ
L:
	ge = *(*int32)(unsafe.Add(a, uint32(gc)))
	ic = *(*int32)(unsafe.Add(a, uint32(gb)))
	bw = ge + ic
	gf = bw + gd
	*(*int32)(unsafe.Add(a, uint32(ga))) = gf
	gg = base.B2i32(uint32(bw) < uint32(ge)) | base.B2i32(uint32(gf) < uint32(bw))
M:
	ab = 0
	n = d - c + f
	if n == ab {
		ag = ab
		goto f
	}
	gh = g + c<<2
	gi = 0
	if n != 1 {
		goto N
	}
	gu = g
	gv = g
	gw = gh
	gx = gi
O:
	gy = *(*int32)(unsafe.Add(a, uint32(gw)))
	ig = *(*int32)(unsafe.Add(a, uint32(gv)))
	bC = gy + ig
	gz = bC + gx
	*(*int32)(unsafe.Add(a, uint32(gu))) = gz
	gA = base.B2i32(uint32(bC) < uint32(gy)) | base.B2i32(uint32(gz) < uint32(bC))
P:
	if gA == 0 {
		ag = ab
		goto f
	}
	if c < n {
		goto Q
	}
	gB = c
R:
	af = l0 + (l4+d)<<2
	gC = l2<<1 + gB - l4 - d*3 + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = gC - 1
	if gD == 0 {
		goto T
	}
	ih = *(*int32)(unsafe.Add(a, uint32(af)))
	gE = ih + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = gE
	if gE == 0 {
		af = af + 4
		gC = gD
		goto S
	}
	ag = ab
f:
	o = c << 1
	gF = ag + bq
	if j != 0 {
		goto U
	}
	gY = 0
	if o != 1 {
		goto V
	}
	hb = e
	hc = e
	hd = l5
	bN = gY
W:
	he = *(*int32)(unsafe.Add(a, uint32(hc)))
	hf = *(*int32)(unsafe.Add(a, uint32(hd)))
	hg = he - hf
	*(*int32)(unsafe.Add(a, uint32(hb))) = hg - bN
	hh = base.B2i32(uint32(he) < uint32(hf)) | base.B2i32(uint32(hg) < uint32(bN))
X:
	hi = gF - hh
	if hi != -1 {
		hk = hi
		goto i
	}
	hj = c << 2
	if hj == 0 {
		goto g
	}
	base.MemoryFill(m, g, int32(0), hj)
g:
	m.StepsLeft = b
	return
j:
	h = 0
	goto h
o:
	bQ = 2
	bR = 4
	bS = 3
	p = l1 + bP
	ap = l2<<(uint(bQ)%32) - d<<(uint(bQ)%32) + l1 - bR
	bT = c + 1
	aq = l2<<(uint(bS)%32) - d<<(uint(bS)%32) + l1 - bR
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = bT - 1
	if bU <= 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aq)))
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = 4
	if bW == bV {
		ap = ap - bX
		bT = bU
		aq = aq - bX
		goto Y
	}
	if uint32(bV) < uint32(bW) {
		goto k
	}
	bY = 0
	if c != 1 {
		goto Z
	}
	cc = l0
	cd = p
	ce = l1
	cf = bY
aa:
	hu = *(*int32)(unsafe.Add(a, uint32(cd)))
	hv = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = hu - hv - cf
ab:
	h = 1
	goto h
k:
	cg = 0
	if c != 1 {
		goto ac
	}
	cu = l0
	cv = l1
	cw = p
	cx = cg
ad:
	hw = *(*int32)(unsafe.Add(a, uint32(cv)))
	hx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = hw - hx - cx
ae:
	goto j
Z:
	q = l0
	r = p
	s = l1
	bZ = c & -2
	ar = bY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = b0 - b1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2 - ar
	as = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(r+as)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s+as)))
	b5 = b3 - b4
	b6 = base.B2i32(uint32(b0) < uint32(b1)) | base.B2i32(uint32(b2) < uint32(ar))
	*(*int32)(unsafe.Add(a, uint32(q+as))) = b5 - b6
	b7 = base.B2i32(uint32(b3) < uint32(b4)) | base.B2i32(uint32(b5) < uint32(b6))
	at = 8
	b8 = q + at
	b9 = s + at
	ca = r + at
	cb = bZ - 2
	if cb != 0 {
		q = b8
		r = ca
		s = b9
		bZ = cb
		ar = b7
		goto af
	}
	if c&1 == 0 {
		goto ab
	}
	cc = b8
	cd = ca
	ce = b9
	cf = b7
	goto aa
ac:
	t = l0
	u = l1
	v = p
	ch = c & -2
	au = cg
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	ck = ci - cj
	*(*int32)(unsafe.Add(a, uint32(t))) = ck - au
	av = 4
	cl = *(*int32)(unsafe.Add(a, uint32(u+av)))
	cm = *(*int32)(unsafe.Add(a, uint32(v+av)))
	cn = cl - cm
	co = base.B2i32(uint32(ci) < uint32(cj)) | base.B2i32(uint32(ck) < uint32(au))
	*(*int32)(unsafe.Add(a, uint32(t+av))) = cn - co
	cp = base.B2i32(uint32(cl) < uint32(cm)) | base.B2i32(uint32(cn) < uint32(co))
	aw = 8
	cq = t + aw
	cr = v + aw
	cs = u + aw
	ct = ch - 2
	if ct != 0 {
		t = cq
		u = cs
		v = cr
		ch = ct
		au = cp
		goto ag
	}
	if c&1 == 0 {
		goto ae
	}
	cu = cq
	cv = cs
	cw = cr
	cx = cp
	goto ad
d:
	c0 = 2
	c1 = l1 + c<<(uint(c0)%32)
	c2 = 0
	if d != 1 {
		goto ah
	}
	df = l0
	dg = l1
	dh = c1
	aG = c2
ai:
	di = *(*int32)(unsafe.Add(a, uint32(dg)))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)))
	dk = di - dj
	*(*int32)(unsafe.Add(a, uint32(df))) = dk - aG
	dl = base.B2i32(uint32(di) < uint32(dj)) | base.B2i32(uint32(dk) < uint32(aG))
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+d<<(uint(c0)%32)))) = cz - dl
	goto j
q:
	w = l0
	x = cB
	y = l1
	cJ = d & -2
	az = cI
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = cK - cL
	*(*int32)(unsafe.Add(a, uint32(w))) = cM - az
	aA = 4
	cN = *(*int32)(unsafe.Add(a, uint32(x+aA)))
	cO = *(*int32)(unsafe.Add(a, uint32(y+aA)))
	cP = cN - cO
	cQ = base.B2i32(uint32(cK) < uint32(cL)) | base.B2i32(uint32(cM) < uint32(az))
	*(*int32)(unsafe.Add(a, uint32(w+aA))) = cP - cQ
	cR = base.B2i32(uint32(cN) < uint32(cO)) | base.B2i32(uint32(cP) < uint32(cQ))
	aB = 8
	cS = w + aB
	cT = y + aB
	cU = x + aB
	cV = cJ - 2
	if cV != 0 {
		w = cS
		x = cU
		y = cT
		cJ = cV
		az = cR
		goto ak
	}
	if d&1 == 0 {
		goto s
	}
	cW = cS
	cX = cU
	cY = cT
	cZ = cR
	goto r
ah:
	z = l0
	A = l1
	B = c1
	c3 = d & -2
	aC = c2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	c6 = c4 - c5
	*(*int32)(unsafe.Add(a, uint32(z))) = c6 - aC
	aD = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(A+aD)))
	c8 = *(*int32)(unsafe.Add(a, uint32(B+aD)))
	c9 = c7 - c8
	da = base.B2i32(uint32(c4) < uint32(c5)) | base.B2i32(uint32(c6) < uint32(aC))
	*(*int32)(unsafe.Add(a, uint32(z+aD))) = c9 - da
	aE = base.B2i32(uint32(c7) < uint32(c8)) | base.B2i32(uint32(c9) < uint32(da))
	aF = 8
	db = z + aF
	dc = B + aF
	dd = A + aF
	de = c3 - 2
	if de != 0 {
		z = db
		A = dd
		B = dc
		c3 = de
		aC = aE
		goto al
	}
	if d&1 == 0 {
		dl = aE
		goto aj
	}
	df = db
	dg = dd
	dh = dc
	aG = aE
	goto ai
t:
	aH = 2
	dm = 4
	dn = 3
	C = l3 + c<<(uint(aH)%32)
	aI = l2<<(uint(aH)%32) - d<<(uint(aH)%32) + l3 - dm
	do = c + 1
	aJ = l2<<(uint(dn)%32) - d<<(uint(dn)%32) + l3 - dm
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = do - 1
	if dp <= 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	ds = 4
	if dq == dr {
		aI = aI - ds
		do = dp
		aJ = aJ - ds
		goto am
	}
	if uint32(dq) < uint32(dr) {
		goto l
	}
	dt = 0
	if c != 1 {
		goto an
	}
	dH = e
	dI = C
	dJ = l3
	dK = dt
ao:
	hA = *(*int32)(unsafe.Add(a, uint32(dI)))
	hB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = hA - hB - dK
ap:
	j = h ^ 1
	goto a
l:
	dL = 0
	if c != 1 {
		goto aq
	}
	dZ = e
	d0 = l3
	d1 = C
	d2 = dL
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(d0)))
	hD = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hC - hD - d2
as:
	j = h
	goto a
an:
	D = e
	E = C
	F = l3
	du = c & -2
	aK = dt
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	dx = dv - dw
	*(*int32)(unsafe.Add(a, uint32(D))) = dx - aK
	aL = 4
	dy = *(*int32)(unsafe.Add(a, uint32(E+aL)))
	dz = *(*int32)(unsafe.Add(a, uint32(F+aL)))
	dA = dy - dz
	dB = base.B2i32(uint32(dv) < uint32(dw)) | base.B2i32(uint32(dx) < uint32(aK))
	*(*int32)(unsafe.Add(a, uint32(D+aL))) = dA - dB
	dC = base.B2i32(uint32(dy) < uint32(dz)) | base.B2i32(uint32(dA) < uint32(dB))
	aM = 8
	dD = D + aM
	dE = F + aM
	dF = E + aM
	dG = du - 2
	if dG != 0 {
		D = dD
		E = dF
		F = dE
		du = dG
		aK = dC
		goto at
	}
	if c&1 == 0 {
		goto ap
	}
	dH = dD
	dI = dF
	dJ = dE
	dK = dC
	goto ao
aq:
	G = e
	H = l3
	I = C
	dM = c & -2
	aN = dL
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	dP = dN - dO
	*(*int32)(unsafe.Add(a, uint32(G))) = dP - aN
	aO = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(H+aO)))
	dR = *(*int32)(unsafe.Add(a, uint32(I+aO)))
	dS = dQ - dR
	dT = base.B2i32(uint32(dN) < uint32(dO)) | base.B2i32(uint32(dP) < uint32(aN))
	*(*int32)(unsafe.Add(a, uint32(G+aO))) = dS - dT
	dU = base.B2i32(uint32(dQ) < uint32(dR)) | base.B2i32(uint32(dS) < uint32(dT))
	aP = 8
	dV = G + aP
	dW = I + aP
	dX = H + aP
	dY = dM - 2
	if dY != 0 {
		G = dV
		H = dX
		I = dW
		dM = dY
		aN = dU
		goto au
	}
	if c&1 == 0 {
		goto as
	}
	dZ = dV
	d0 = dX
	d1 = dW
	d2 = dU
	goto ar
e:
	if f == 0 {
		goto av
	}
	ey = l3 + c<<2
	ez = 0
	if f != 1 {
		goto aw
	}
	eM = e
	eN = l3
	eO = ey
	a0 = ez
ax:
	eP = *(*int32)(unsafe.Add(a, uint32(eN)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eO)))
	eR = eP - eQ
	*(*int32)(unsafe.Add(a, uint32(eM))) = eR - a0
	eS = base.B2i32(uint32(eP) < uint32(eQ)) | base.B2i32(uint32(eR) < uint32(a0))
ay:
	if eS == 0 {
		i = f
		goto m
	}
	if c < f {
		goto az
	}
	eT = c
aA:
	eU = 2
	a1 = l0 + l4<<(uint(eU)%32)
	a2 = f
	a3 = l3 + f<<(uint(eU)%32)
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == eT {
		j = h
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eV - eW
	eX = 4
	eY = a2 + eW
	if eV == 0 {
		a1 = a1 + eX
		a2 = eY
		a3 = a3 + eX
		goto aB
	}
	i = eY
m:
	if base.B2i32(l3 == e)|base.B2i32(c <= i) != 0 {
		j = h
		goto a
	}
	a4 = (l2 - (i + d)) & 3
	if a4 != 0 {
		goto aC
	}
	a8 = i
aD:
	if 4294967292 < uint32(i-l2+d) {
		j = h
		goto a
	}
	a9 = 2
	e3 = a8 << (uint(a9) % 32)
	k = l0 + (e3 + l2<<(uint(a9)%32) - d<<(uint(a9)%32))
	e4 = d + a8 - l2
	l = l3 + e3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = hI
	ba = 4
	hJ = *(*int32)(unsafe.Add(a, uint32(l+ba)))
	*(*int32)(unsafe.Add(a, uint32(k+ba))) = hJ
	e5 = 8
	hK = *(*int32)(unsafe.Add(a, uint32(l+e5)))
	*(*int32)(unsafe.Add(a, uint32(k+e5))) = hK
	e6 = 12
	hL = *(*int32)(unsafe.Add(a, uint32(l+e6)))
	*(*int32)(unsafe.Add(a, uint32(k+e6))) = hL
	e7 = 16
	e8 = e4 + ba
	if e8 != 0 {
		k = k + e7
		e4 = e8
		l = l + e7
		goto aE
	}
	j = h
	goto a
w:
	K = e
	L = d9
	N = l3
	eg = f & -2
	aT = ef
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	ej = eh - ei
	*(*int32)(unsafe.Add(a, uint32(K))) = ej - aT
	aU = 4
	ek = *(*int32)(unsafe.Add(a, uint32(L+aU)))
	el = *(*int32)(unsafe.Add(a, uint32(N+aU)))
	em = ek - el
	en = base.B2i32(uint32(eh) < uint32(ei)) | base.B2i32(uint32(ej) < uint32(aT))
	*(*int32)(unsafe.Add(a, uint32(K+aU))) = em - en
	eo = base.B2i32(uint32(ek) < uint32(el)) | base.B2i32(uint32(em) < uint32(en))
	aV = 8
	ep = K + aV
	eq = N + aV
	er = L + aV
	es = eg - 2
	if es != 0 {
		K = ep
		L = er
		N = eq
		eg = es
		aT = eo
		goto aF
	}
	if f&1 == 0 {
		goto y
	}
	et = ep
	eu = er
	ev = eq
	ew = eo
	goto x
z:
	base.MemoryFill(m, l0+l4<<2, int32(0), ex)
	goto A
av:
	i = 0
	goto m
aw:
	O = e
	P = l3
	Q = ey
	eA = f & -2
	aW = ez
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	eD = eB - eC
	*(*int32)(unsafe.Add(a, uint32(O))) = eD - aW
	aX = 4
	eE = *(*int32)(unsafe.Add(a, uint32(P+aX)))
	eF = *(*int32)(unsafe.Add(a, uint32(Q+aX)))
	eG = eE - eF
	eH = base.B2i32(uint32(eB) < uint32(eC)) | base.B2i32(uint32(eD) < uint32(aW))
	*(*int32)(unsafe.Add(a, uint32(O+aX))) = eG - eH
	aY = base.B2i32(uint32(eE) < uint32(eF)) | base.B2i32(uint32(eG) < uint32(eH))
	aZ = 8
	eI = O + aZ
	eJ = Q + aZ
	eK = P + aZ
	eL = eA - 2
	if eL != 0 {
		O = eI
		P = eK
		Q = eJ
		eA = eL
		aW = aY
		goto aG
	}
	if f&1 == 0 {
		eS = aY
		goto ay
	}
	eM = eI
	eN = eK
	eO = eJ
	a0 = aY
	goto ax
az:
	eT = f
	goto aA
aC:
	a5 = 2
	eZ = i << (uint(a5) % 32)
	a6 = l0 + (eZ + l2<<(uint(a5)%32) - d<<(uint(a5)%32))
	a7 = l3 + eZ
	e0 = a4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = hH
	e1 = 4
	e2 = e0 - 1
	if e2 != 0 {
		a6 = a6 + e1
		a7 = a7 + e1
		e0 = e2
		goto aH
	}
	a8 = i + a4
	goto aD
B:
	e9 = 2
	fa = c << (uint(e9) % 32)
	hM = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	hN = Fn16531(m, l5, l0, c, hM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5+fa))) = hN
	if e9 <= c {
		goto aI
	}
aJ:
	goto C
aI:
	fb = 4
	R = l5 + fb
	bb = e + fb
	fc = c + 1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	hP = Fn16534(m, R, l0, c, hO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R+fa))) = hP
	fd = 4
	fe = fc - 1
	if 2 < uint32(fe) {
		R = R + fd
		bb = bb + fd
		fc = fe
		goto aK
	}
	goto aJ
b:
	m.StepsLeft = b
	return
D:
	if f <= 29 {
		goto aL
	}
	fn = c << 3
	fo = l5 + fn
	fp = 2
	fq = c << (uint(fp) % 32)
	fr = l3 + fq
	fs = l1 + fq
	ft = l0 + fn
	if d<<(uint(fp)%32) < f*5 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn16567(m, ft, fs, d, fr, f, fo)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto b
	}
	goto c
aL:
	bc = l0 + c<<3
	bd = 2
	ff = c << (uint(bd) % 32)
	fg = l1 + ff
	fh = l3 + ff
	fi = d << (uint(bd) % 32)
	hR = *(*int32)(unsafe.Add(a, uint32(fh)))
	m.StepsLeft = b - 1
	hS = Fn16531(m, bc, fg, d, hR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc+fi))) = hS
	if bd <= f {
		goto aN
	}
aO:
	goto c
aN:
	fj = 4
	S = bc + fj
	be = fh + fj
	fk = f + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = b - 1
	hU = Fn16534(m, S, fg, d, hT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S+fi))) = hU
	fl = 4
	fm = fk - 1
	if 2 < uint32(fm) {
		S = S + fl
		be = be + fl
		fk = fm
		goto aP
	}
	goto aO
aM:
	m.StepsLeft = b - 1
	Fn16568(m, ft, fs, d, fr, f, fo)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto b
	}
	goto c
E:
	bh = l0 + c<<3
	fv = 2
	fw = d << (uint(fv) % 32)
	hX = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = b - 1
	hY = Fn16531(m, bh, bg, d, hX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh+fw))) = hY
	if fv <= d {
		goto aQ
	}
aR:
	goto c
aQ:
	fx = 4
	T = bh + fx
	bi = bf + fx
	fy = d + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	h0 = Fn16534(m, T, bg, d, hZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T+fw))) = h0
	fz = 4
	fA = fy - 1
	if 2 < uint32(fA) {
		T = T + fz
		bi = bi + fz
		fy = fA
		goto aS
	}
	goto aR
F:
	fC = 2
	fD = c << (uint(fC) % 32)
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	h3 = Fn16531(m, l0, l1, c, h2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+fD))) = h3
	if fC <= c {
		goto aT
	}
aU:
	goto G
aT:
	fE = 4
	U = l0 + fE
	bj = l3 + fE
	fF = c + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	h5 = Fn16534(m, U, l1, c, h4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U+fD))) = h5
	fG = 4
	fH = fF - 1
	if 2 < uint32(fH) {
		U = U + fG
		bj = bj + fG
		fF = fH
		goto aV
	}
	goto aU
H:
	V = g
	W = e
	X = g
	fJ = c & -2
	fK = fI
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(X)))
	h7 = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = fL + h7
	fM = fK + bk
	*(*int32)(unsafe.Add(a, uint32(V))) = fM
	bl = 4
	fN = *(*int32)(unsafe.Add(a, uint32(X+bl)))
	h8 = *(*int32)(unsafe.Add(a, uint32(W+bl)))
	bm = fN + h8
	fO = bm + (base.B2i32(uint32(bk) < uint32(fL)) | base.B2i32(uint32(fM) < uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(V+bl))) = fO
	bn = base.B2i32(uint32(bm) < uint32(fN)) | base.B2i32(uint32(fO) < uint32(bm))
	bo = 8
	fP = V + bo
	fQ = X + bo
	fR = W + bo
	fS = fJ - 2
	if fS != 0 {
		V = fP
		W = fR
		X = fQ
		fJ = fS
		fK = bn
		goto aW
	}
	if c&1 == 0 {
		bq = bn
		goto J
	}
	fT = fP
	fU = fR
	fV = fQ
	fW = bn
	goto I
K:
	Y = e
	Z = g
	aa = l0
	f0 = c & -2
	f1 = fZ
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ia = *(*int32)(unsafe.Add(a, uint32(Z)))
	br = f2 + ia
	f3 = f1 + br
	*(*int32)(unsafe.Add(a, uint32(Y))) = f3
	bs = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(aa+bs)))
	ib = *(*int32)(unsafe.Add(a, uint32(Z+bs)))
	bt = f4 + ib
	f5 = bt + (base.B2i32(uint32(br) < uint32(f2)) | base.B2i32(uint32(f3) < uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Y+bs))) = f5
	bu = base.B2i32(uint32(bt) < uint32(f4)) | base.B2i32(uint32(f5) < uint32(bt))
	bv = 8
	f6 = Y + bv
	f7 = aa + bv
	f8 = Z + bv
	f9 = f0 - 2
	if f9 != 0 {
		Y = f6
		Z = f8
		aa = f7
		f0 = f9
		f1 = bu
		goto aX
	}
	if c&1 == 0 {
		gg = bu
		goto M
	}
	ga = f6
	gb = f8
	gc = f7
	gd = bu
	goto L
N:
	ac = g
	ad = g
	ae = gh
	gj = n & -2
	gk = gi
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ae)))
	id = *(*int32)(unsafe.Add(a, uint32(ad)))
	bx = gl + id
	gm = gk + bx
	*(*int32)(unsafe.Add(a, uint32(ac))) = gm
	by = 4
	gn = *(*int32)(unsafe.Add(a, uint32(ae+by)))
	ie = *(*int32)(unsafe.Add(a, uint32(ad+by)))
	bz = gn + ie
	gp = bz + (base.B2i32(uint32(bx) < uint32(gl)) | base.B2i32(uint32(gm) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ac+by))) = gp
	bA = base.B2i32(uint32(bz) < uint32(gn)) | base.B2i32(uint32(gp) < uint32(bz))
	bB = 8
	gq = ac + bB
	gr = ae + bB
	gs = ad + bB
	gt = gj - 2
	if gt != 0 {
		ac = gq
		ad = gs
		ae = gr
		gj = gt
		gk = bA
		goto aY
	}
	if n&1 == 0 {
		gA = bA
		goto P
	}
	gu = gq
	gv = gs
	gw = gr
	gx = bA
	goto O
Q:
	gB = n
	goto R
T:
	ag = 1
	goto f
i:
	hl = *(*int32)(unsafe.Add(a, uint32(g)))
	hm = hl + (bq + gg)
	*(*int32)(unsafe.Add(a, uint32(g))) = hm
	if uint32(hm) < uint32(hl) {
		goto aZ
	}
n:
	hp = l0 + c*12
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = hq + hk
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr
	if uint32(hq) <= uint32(hr) {
		goto g
	}
	hs = 12
	ao = l2*hs - d*hs + l0 + 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(ao)))
	ht = im + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ht
	if ht == 0 {
		ao = ao + 4
		goto a0
	}
	goto g
U:
	gG = 0
	if o != 1 {
		goto a1
	}
	gR = e
	gS = e
	gT = l5
	gU = gG
a2:
	gV = *(*int32)(unsafe.Add(a, uint32(gT)))
	ik = *(*int32)(unsafe.Add(a, uint32(gS)))
	bI = gV + ik
	gW = bI + gU
	*(*int32)(unsafe.Add(a, uint32(gR))) = gW
	gX = base.B2i32(uint32(bI) < uint32(gV)) | base.B2i32(uint32(gW) < uint32(bI))
a3:
	hk = gX + gF
	goto i
a1:
	ah = e
	ai = e
	aj = l5
	gH = o & -2
	gI = gG
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	ii = *(*int32)(unsafe.Add(a, uint32(ai)))
	bD = gJ + ii
	gK = gI + bD
	*(*int32)(unsafe.Add(a, uint32(ah))) = gK
	bE = 4
	gL = *(*int32)(unsafe.Add(a, uint32(aj+bE)))
	ij = *(*int32)(unsafe.Add(a, uint32(ai+bE)))
	bF = gL + ij
	gM = bF + (base.B2i32(uint32(bD) < uint32(gJ)) | base.B2i32(uint32(gK) < uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ah+bE))) = gM
	bG = base.B2i32(uint32(bF) < uint32(gL)) | base.B2i32(uint32(gM) < uint32(bF))
	bH = 8
	gN = ah + bH
	gO = aj + bH
	gP = ai + bH
	gQ = gH - 2
	if gQ != 0 {
		ah = gN
		ai = gP
		aj = gO
		gH = gQ
		gI = bG
		goto a4
	}
	if o&1 == 0 {
		gX = bG
		goto a3
	}
	gR = gN
	gS = gP
	gT = gO
	gU = bG
	goto a2
V:
	ak = e
	al = e
	am = l5
	gZ = o & -2
	bJ = gY
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	g1 = *(*int32)(unsafe.Add(a, uint32(am)))
	g2 = g0 - g1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g2 - bJ
	bK = 4
	g3 = *(*int32)(unsafe.Add(a, uint32(al+bK)))
	g4 = *(*int32)(unsafe.Add(a, uint32(am+bK)))
	g5 = g3 - g4
	g6 = base.B2i32(uint32(g0) < uint32(g1)) | base.B2i32(uint32(g2) < uint32(bJ))
	*(*int32)(unsafe.Add(a, uint32(ak+bK))) = g5 - g6
	bL = base.B2i32(uint32(g3) < uint32(g4)) | base.B2i32(uint32(g5) < uint32(g6))
	bM = 8
	g7 = ak + bM
	g8 = am + bM
	g9 = al + bM
	ha = gZ - 2
	if ha != 0 {
		ak = g7
		al = g9
		am = g8
		gZ = ha
		bJ = bL
		goto a5
	}
	if o&1 == 0 {
		hh = bL
		goto X
	}
	hb = g7
	hc = g9
	hd = g8
	bN = bL
	goto W
aZ:
	hn = 3
	an = l0 + (l2<<(uint(hn)%32) - d<<(uint(hn)%32)) + 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	ho = il + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ho
	if ho == 0 {
		an = an + 4
		goto a6
	}
	goto n
	goto n
}
func Fn16569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, r, s, h, d, e, i, t, u, j, k, v, l int32
	var w, n, x, o, y, p, z, A int32
	q = m.G0
	c = q - 1056
	m.G0 = c
	if l3 <= 29 {
		goto c
	}
	if uint32(l3) <= 99 {
		goto d
	}
	if uint32(l3) <= 299 {
		goto e
	}
	if uint32(l3) <= 349 {
		goto f
	}
	if uint32(l3) <= 449 {
		goto g
	}
	if uint32(l3) <= 2999 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16592(m, l0, l1, l3, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 1056
	m.StepsLeft = a
	return
c:
	f = 2
	g = l3 << (uint(f) % 32)
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	s = Fn16531(m, l0, l1, l3, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+g))) = s
	if f <= l3 {
		goto i
	}
j:
	goto a
i:
	h = 4
	d = l0 + h
	e = l2 + h
	i = l3 + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	u = Fn16534(m, d, l1, l3, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d+g))) = u
	j = 4
	k = i - 1
	if 2 < uint32(k) {
		d = d + j
		e = e + j
		i = k
		goto k
	}
	goto j
d:
	m.StepsLeft = a - 1
	Fn16568(m, l0, l1, l3, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	l = c - (l3*12+143)&-16
	m.G0 = l
	m.StepsLeft = a - 1
	Fn16560(m, l0, l1, l3, l2, l3, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	n = c - (l3*12+143)&-16
	m.G0 = n
	m.StepsLeft = a - 1
	Fn16563(m, l0, l1, l3, l2, l3, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	o = c - (l3<<3+1543)&-16
	m.G0 = o
	m.StepsLeft = a - 1
	Fn16564(m, l0, l1, l3, l2, l3, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
h:
	p = c - (int32(uint32(l3*15)>>1)&32764+1771)&65520
	m.G0 = p
	m.StepsLeft = a - 1
	Fn16565(m, l0, l1, l3, l2, l3, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, p, al, am, cj, i, h, an, ao, q, r, s, ap, J, aq, ar int32
	var as, K, at, au, av, aw, L, N, ax, ay, az, aA, aB, aC, aD, O int32
	var aE, aF, aG, aH, aI, aJ, t, aK, aL, aM, u, j, aN, aO, v, ck int32
	var aP, c, P, cl, Q, cm, aQ, aR, aS, w, aT, aU, cn, co, aV, aW int32
	var aX, aY, aZ, k, cp, f, a0, cq, a1, x, cr, a2, cs, a3, y, a4 int32
	var ct, a5, a6, z, cu, a7, l, n, d, cv, R, cw, a8, a9, ba, A int32
	var bb, bc, cx, cy, bd, be, bf, bg, bh, o, cz, g, bi, cA, bj, B int32
	var cB, bk, cC, bl, C, bm, cD, bn, bo, D, cE, bp, e, bq, br, bs int32
	var S, bt, T, bu, bv, bw, bx, U, by, V, bz, bA, bB, bC, W, bD int32
	var bE, X, bF, Y, bG, Z, bH, bI, bJ, bK, aa, bL, ab, bM, bN, bO int32
	var bP, ac, bQ, bR, ad, bS, cF, bT, cG, bU, cH, E, cI, cJ, cK, bV int32
	var bW, F, G, H, bX, ae, bY, bZ, b0, af, b1, b2, b3, b4, ag, ah int32
	var b5, b6, b7, b8, b9, ca, cb, ai, cc, cd, ce, cf, aj, cg, ch, I int32
	var cL, ci int32
	ak = 0
	p = (l4 - 1) * l3
	al = l5 + p<<3
	m.StepsLeft = a - 1
	Fn16574(m, al, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	am = l5 + p*12
	m.StepsLeft = a - 1
	Fn16574(m, am, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16569(m, l5, al, am, p)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	i = l3 * l4
	h = p<<1 - i
	if h == 0 {
		u = ak
		goto c
	}
	an = l5 + i<<2
	ao = 0
	if h != 1 {
		goto k
	}
	aB = l5
	aC = l5
	aD = an
	O = ao
l:
	aE = *(*int32)(unsafe.Add(b, uint32(aC)))
	aF = *(*int32)(unsafe.Add(b, uint32(aD)))
	aG = aE - aF
	*(*int32)(unsafe.Add(b, uint32(aB))) = aG - O
	aH = base.B2i32(uint32(aE) < uint32(aF)) | base.B2i32(uint32(aG) < uint32(O))
m:
	if aH == 0 {
		u = ak
		goto c
	}
	if i < h {
		goto n
	}
	aI = i
o:
	aJ = 2
	t = l5 + l3*(l4-aJ)<<(uint(aJ)%32)
	aK = aI - h + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = aK - 1
	if aL == 0 {
		u = 1
		goto c
	}
	aM = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(t))) = aM - 1
	if aM == 0 {
		t = t + 4
		aK = aL
		goto p
	}
	u = 0
c:
	j = l5 + i<<2
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	aN = *(*int32)(unsafe.Add(b, uint32(l5)))
	aO = aN + u
	*(*int32)(unsafe.Add(b, uint32(l5))) = aO
	if uint32(aO) < uint32(aN) {
		goto q
	}
r:
	c = j + 4
	P = l3 << 2
	m.StepsLeft = a - 1
	cl = Fn16527(m, c, l1, l1+P, l3)
	b = m.M
	a = m.StepsLeft
	Q = l3 << 3
	m.StepsLeft = a - 1
	cm = Fn16528(m, c, c, l1+Q, l3)
	b = m.M
	a = m.StepsLeft
	aQ = cm - cl
	aR = 1
	aS = int32(uint32(l4)>>(uint(aR)%32)) - aR
	if aS != 0 {
		goto s
	}
	aY = l1
	aZ = aQ
t:
	k = c + P
	cp = *(*int32)(unsafe.Add(b, uint32(aY+Q+P)))
	f = cp + aZ
	if f < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = f
	if f == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = a3 - f
	if uint32(a3) < uint32(f) {
		goto v
	}
w:
	ct = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	a5 = *(*int32)(unsafe.Add(b, uint32(c)))
	a6 = a5 + (f - ct)
	*(*int32)(unsafe.Add(b, uint32(c))) = a6
	if uint32(a5) <= uint32(a6) {
		goto a
	}
	z = j + 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(z)))
	a7 = cu + 1
	*(*int32)(unsafe.Add(b, uint32(z))) = a7
	if a7 == 0 {
		z = z + 4
		goto x
	}
a:
	l = l3 << 2
	n = c + l
	d = n + 4
	m.StepsLeft = a - 1
	cv = Fn16527(m, d, l2, l2+l, l3)
	b = m.M
	a = m.StepsLeft
	R = l3 << 3
	m.StepsLeft = a - 1
	cw = Fn16528(m, d, d, l2+R, l3)
	b = m.M
	a = m.StepsLeft
	a8 = cw - cv
	a9 = 1
	ba = int32(uint32(l4)>>(uint(a9)%32)) - a9
	if ba != 0 {
		goto y
	}
	bg = l2
	bh = a8
z:
	o = d + l
	cz = *(*int32)(unsafe.Add(b, uint32(bg+R+l)))
	g = cz + bh
	if g < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = g
	if g == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = bl - g
	if uint32(bl) < uint32(g) {
		goto B
	}
C:
	cD = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	bn = *(*int32)(unsafe.Add(b, uint32(d)))
	bo = bn + (g - cD)
	*(*int32)(unsafe.Add(b, uint32(d))) = bo
	if uint32(bn) <= uint32(bo) {
		goto b
	}
	D = n + 8
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = *(*int32)(unsafe.Add(b, uint32(D)))
	bp = cE + 1
	*(*int32)(unsafe.Add(b, uint32(D))) = bp
	if bp == 0 {
		D = D + 4
		goto D
	}
b:
	e = c + l3<<3 + 8
	bq = *(*int32)(unsafe.Add(b, uint32(d+l)))
	br = *(*int32)(unsafe.Add(b, uint32(n)))
	if bq|br != 0 {
		goto E
	}
	if l3 < 17 {
		goto d
	}
	bS = 3
	cF = base.I32_rem_u_s(l3, bS)
	if cF == 0 {
		E = bS
		goto g
	}
	if uint32(l3) < 32 {
		goto d
	}
	bT = 5
	cG = base.I32_rem_u_s(l3, bT)
	if cG == 0 {
		E = bT
		goto g
	}
	bU = 7
	cH = base.I32_rem_u_s(l3, bU)
	if cH != 0 {
		goto d
	}
	E = bU
g:
	cI = base.I32_div_u_s(l3, E)
	m.StepsLeft = a - 1
	Fn16573(m, e, c, d, cI, E, e)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ == 0 {
		m.StepsLeft = a - 1
		Fn16576(m, l0, l5, e, l3, l4, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
k:
	q = l5
	r = l5
	s = an
	ap = h & -2
	J = ao
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(r)))
	ar = *(*int32)(unsafe.Add(b, uint32(s)))
	as = aq - ar
	*(*int32)(unsafe.Add(b, uint32(q))) = as - J
	K = 4
	at = *(*int32)(unsafe.Add(b, uint32(r+K)))
	au = *(*int32)(unsafe.Add(b, uint32(s+K)))
	av = at - au
	aw = base.B2i32(uint32(aq) < uint32(ar)) | base.B2i32(uint32(as) < uint32(J))
	*(*int32)(unsafe.Add(b, uint32(q+K))) = av - aw
	L = base.B2i32(uint32(at) < uint32(au)) | base.B2i32(uint32(av) < uint32(aw))
	N = 8
	ax = q + N
	ay = s + N
	az = r + N
	aA = ap - 2
	if aA != 0 {
		q = ax
		r = az
		s = ay
		ap = aA
		J = L
		goto F
	}
	if h&1 == 0 {
		aH = L
		goto m
	}
	aB = ax
	aC = az
	aD = ay
	O = L
	goto l
n:
	aI = h
	goto o
q:
	v = l5 + 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = *(*int32)(unsafe.Add(b, uint32(v)))
	aP = ck + 1
	*(*int32)(unsafe.Add(b, uint32(v))) = aP
	if aP == 0 {
		v = v + 4
		goto G
	}
	goto r
s:
	w = l1
	aT = aS
	aU = aQ
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cn = Fn16527(m, c, c, w+l3*12, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	co = Fn16528(m, c, c, w+l3<<4, l3)
	b = m.M
	a = m.StepsLeft
	aV = co + (aU - cn)
	aW = w + Q
	aX = aT - 1
	if aX != 0 {
		w = aW
		aT = aX
		aU = aV
		goto H
	}
	aY = aW
	aZ = aV
	goto t
u:
	a0 = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = a0
	cq = *(*int32)(unsafe.Add(b, uint32(c)))
	a1 = cq - f
	*(*int32)(unsafe.Add(b, uint32(c))) = a1
	if uint32(a1) < uint32(a0-f) {
		goto I
	}
J:
	cs = *(*int32)(unsafe.Add(b, uint32(k)))
	if cs == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16577(m, c, l3)
	b = m.M
	a = m.StepsLeft
	goto a
I:
	x = j + 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = *(*int32)(unsafe.Add(b, uint32(x)))
	a2 = cr + 1
	*(*int32)(unsafe.Add(b, uint32(x))) = a2
	if a2 == 0 {
		x = x + 4
		goto K
	}
	goto J
v:
	y = j + 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(y))) = a4 - 1
	if a4 == 0 {
		y = y + 4
		goto L
	}
	goto w
y:
	A = l2
	bb = ba
	bc = a8
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cx = Fn16527(m, d, d, A+l3*12, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cy = Fn16528(m, d, d, A+l3<<4, l3)
	b = m.M
	a = m.StepsLeft
	bd = cy + (bc - cx)
	be = A + R
	bf = bb - 1
	if bf != 0 {
		A = be
		bb = bf
		bc = bd
		goto M
	}
	bg = be
	bh = bd
	goto z
A:
	bi = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = bi
	cA = *(*int32)(unsafe.Add(b, uint32(d)))
	bj = cA - g
	*(*int32)(unsafe.Add(b, uint32(d))) = bj
	if uint32(bj) < uint32(bi-g) {
		goto N
	}
O:
	cC = *(*int32)(unsafe.Add(b, uint32(o)))
	if cC == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16577(m, d, l3)
	b = m.M
	a = m.StepsLeft
	goto b
N:
	B = n + 8
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = *(*int32)(unsafe.Add(b, uint32(B)))
	bk = cB + 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bk
	if bk == 0 {
		B = B + 4
		goto P
	}
	goto O
B:
	C = n + 8
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = *(*int32)(unsafe.Add(b, uint32(C)))
	*(*int32)(unsafe.Add(b, uint32(C))) = bm - 1
	if bm == 0 {
		C = C + 4
		goto Q
	}
	goto C
e:
	*(*int32)(unsafe.Add(b, uint32(e+l3<<2))) = 0
	cg = *(*int32)(unsafe.Add(b, uint32(e)))
	ch = aj + cg
	*(*int32)(unsafe.Add(b, uint32(e))) = ch
	if uint32(ch) < uint32(cg) {
		goto R
	}
h:
	m.StepsLeft = a - 1
	Fn16576(m, l0, l5, e, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
E:
	if br != 0 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(b, uint32(c)))
	if bF == 0 {
		goto T
	}
	ab = e
	bM = c
	bN = l3
	bO = bF
U:
	bP = 0
	*(*int32)(unsafe.Add(b, uint32(ab))) = bP - bO
	ac = 1
	bQ = bN - ac
	if bQ == bP {
		ad = ac
		goto i
	}
	bR = 4
	m.StepsLeft = a - 1
	Fn16570(m, ab+bR, bM+bR, bQ)
	b = m.M
	a = m.StepsLeft
	ad = ac
i:
	aj = ad
	goto e
S:
	bs = *(*int32)(unsafe.Add(b, uint32(d)))
	if bs == 0 {
		goto V
	}
	V = e
	bz = d
	bA = l3
	bB = bs
W:
	bC = 0
	*(*int32)(unsafe.Add(b, uint32(V))) = bC - bB
	W = 1
	bD = bA - W
	if bD == bC {
		X = W
		goto j
	}
	bE = 4
	m.StepsLeft = a - 1
	Fn16570(m, V+bE, bz+bE, bD)
	b = m.M
	a = m.StepsLeft
	X = W
j:
	aj = X + bq
	goto e
V:
	S = e
	bt = d
	T = l3
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = 0
	*(*int32)(unsafe.Add(b, uint32(S))) = bu
	if T == 1 {
		X = bu
		goto j
	}
	bv = T - 1
	bw = 4
	bx = S + bw
	U = bt + bw
	by = *(*int32)(unsafe.Add(b, uint32(U)))
	if by == 0 {
		S = bx
		bt = U
		T = bv
		goto X
	}
	V = bx
	bz = U
	bA = bv
	bB = by
	goto W
T:
	Y = e
	bG = c
	Z = l3
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 0
	*(*int32)(unsafe.Add(b, uint32(Y))) = bH
	if Z == 1 {
		ad = bH
		goto i
	}
	bI = Z - 1
	bJ = 4
	bK = Y + bJ
	aa = bG + bJ
	bL = *(*int32)(unsafe.Add(b, uint32(aa)))
	if bL == 0 {
		Y = bK
		bG = aa
		Z = bI
		goto Y
	}
	ab = bK
	bM = aa
	bN = bI
	bO = bL
	goto U
d:
	m.StepsLeft = a - 1
	Fn16569(m, e, c, d, l3)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto f
	}
	bV = e + l3<<2
	bW = 0
	if l3 != 1 {
		goto Z
	}
	b9 = e
	ca = e
	cb = bV
	ai = bW
aa:
	cc = *(*int32)(unsafe.Add(b, uint32(ca)))
	cd = *(*int32)(unsafe.Add(b, uint32(cb)))
	ce = cc - cd
	*(*int32)(unsafe.Add(b, uint32(b9))) = ce - ai
	cf = base.B2i32(uint32(cc) < uint32(cd)) | base.B2i32(uint32(ce) < uint32(ai))
ab:
	aj = cf
	goto e
Z:
	F = e
	G = e
	H = bV
	bX = l3 & -2
	ae = bW
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = *(*int32)(unsafe.Add(b, uint32(G)))
	bZ = *(*int32)(unsafe.Add(b, uint32(H)))
	b0 = bY - bZ
	*(*int32)(unsafe.Add(b, uint32(F))) = b0 - ae
	af = 4
	b1 = *(*int32)(unsafe.Add(b, uint32(G+af)))
	b2 = *(*int32)(unsafe.Add(b, uint32(H+af)))
	b3 = b1 - b2
	b4 = base.B2i32(uint32(bY) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ae))
	*(*int32)(unsafe.Add(b, uint32(F+af))) = b3 - b4
	ag = base.B2i32(uint32(b1) < uint32(b2)) | base.B2i32(uint32(b3) < uint32(b4))
	ah = 8
	b5 = F + ah
	b6 = H + ah
	b7 = G + ah
	b8 = bX - 2
	if b8 != 0 {
		F = b5
		G = b7
		H = b6
		bX = b8
		ae = ag
		goto ac
	}
	if l3&1 == 0 {
		cf = ag
		goto ab
	}
	b9 = b5
	ca = b7
	cb = b6
	ai = ag
	goto aa
R:
	I = l3*(l4<<2+8) + l5 + 16
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = *(*int32)(unsafe.Add(b, uint32(I)))
	ci = cL + 1
	*(*int32)(unsafe.Add(b, uint32(I))) = ci
	if ci == 0 {
		I = I + 4
		goto ad
	}
	goto h
	goto h
}
func Fn16578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, z, Q, bd, g, f, R, S, j, k, l, T, A, U, V, W int32
	var B, X, Y, Z, aa, C, D, ab, ac, ad, ae, af, ag, ah, E, ai int32
	var aj, ak, al, am, an, n, ao, ap, aq, o, h, ar, as, p, be, at int32
	var c, F, bf, G, bg, au, av, aw, q, ax, ay, bh, bi, az, aA, aB int32
	var aC, aD, i, bj, e, aE, bk, aF, r, bl, aG, bm, aH, s, aI, bn int32
	var aJ, aK, t, bo, aL, H, aM, d, bp, aN, bq, aO, br, aP, bs, u int32
	var bt, bu, bv, I, aQ, v, w, x, aR, J, aS, aT, aU, K, aV, aW int32
	var aX, aY, L, N, aZ, a0, a1, a2, a3, a4, a5, O, a6, a7, a8, a9 int32
	var ba, bb, y, bw, bc int32
	P = 0
	z = (l3 - 1) * l2
	Q = l4 + z<<3
	m.StepsLeft = a - 1
	Fn16574(m, Q, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16593(m, l4, Q, z)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	g = l2 * l3
	f = z<<1 - g
	if f == 0 {
		o = P
		goto c
	}
	R = l4 + g<<2
	S = 0
	if f != 1 {
		goto g
	}
	af = l4
	ag = l4
	ah = R
	E = S
h:
	ai = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = *(*int32)(unsafe.Add(b, uint32(ah)))
	ak = ai - aj
	*(*int32)(unsafe.Add(b, uint32(af))) = ak - E
	al = base.B2i32(uint32(ai) < uint32(aj)) | base.B2i32(uint32(ak) < uint32(E))
i:
	if al == 0 {
		o = P
		goto c
	}
	if g < f {
		goto j
	}
	am = g
k:
	an = 2
	n = l4 + l2*(l3-an)<<(uint(an)%32)
	ao = am - f + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = ao - 1
	if ap == 0 {
		o = 1
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = aq - 1
	if aq == 0 {
		n = n + 4
		ao = ap
		goto l
	}
	o = 0
c:
	h = l4 + g<<2
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	ar = *(*int32)(unsafe.Add(b, uint32(l4)))
	as = ar + o
	*(*int32)(unsafe.Add(b, uint32(l4))) = as
	if uint32(as) < uint32(ar) {
		goto m
	}
n:
	c = h + 4
	F = l2 << 2
	m.StepsLeft = a - 1
	bf = Fn16527(m, c, l1, l1+F, l2)
	b = m.M
	a = m.StepsLeft
	G = l2 << 3
	m.StepsLeft = a - 1
	bg = Fn16528(m, c, c, l1+G, l2)
	b = m.M
	a = m.StepsLeft
	au = bg - bf
	av = 1
	aw = int32(uint32(l3)>>(uint(av)%32)) - av
	if aw != 0 {
		goto o
	}
	aC = l1
	aD = au
p:
	i = c + F
	bj = *(*int32)(unsafe.Add(b, uint32(aC+G+F)))
	e = bj + aD
	if e < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = e
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = aH - e
	if uint32(aH) < uint32(e) {
		goto r
	}
s:
	bn = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	aJ = *(*int32)(unsafe.Add(b, uint32(c)))
	aK = aJ + (e - bn)
	*(*int32)(unsafe.Add(b, uint32(c))) = aK
	if uint32(aJ) <= uint32(aK) {
		goto a
	}
	t = h + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = *(*int32)(unsafe.Add(b, uint32(t)))
	aL = bo + 1
	*(*int32)(unsafe.Add(b, uint32(t))) = aL
	if aL == 0 {
		t = t + 4
		goto t
	}
a:
	H = l2 << 2
	aM = c + H
	d = aM + 4
	bp = *(*int32)(unsafe.Add(b, uint32(aM)))
	if bp != 0 {
		goto u
	}
	if l2 < 25 {
		goto d
	}
	aN = 3
	bq = base.I32_rem_u_s(l2, aN)
	if bq == 0 {
		u = aN
		goto f
	}
	if uint32(l2) < 51 {
		goto d
	}
	aO = 5
	br = base.I32_rem_u_s(l2, aO)
	if br == 0 {
		u = aO
		goto f
	}
	aP = 7
	bs = base.I32_rem_u_s(l2, aP)
	if bs != 0 {
		goto d
	}
	u = aP
f:
	bt = base.I32_div_u_s(l2, u)
	m.StepsLeft = a - 1
	Fn16578(m, d, c, bt, u, d)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
v:
	m.StepsLeft = a - 1
	Fn16576(m, l0, l4, d, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
g:
	j = l4
	k = l4
	l = R
	T = f & -2
	A = S
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(k)))
	V = *(*int32)(unsafe.Add(b, uint32(l)))
	W = U - V
	*(*int32)(unsafe.Add(b, uint32(j))) = W - A
	B = 4
	X = *(*int32)(unsafe.Add(b, uint32(k+B)))
	Y = *(*int32)(unsafe.Add(b, uint32(l+B)))
	Z = X - Y
	aa = base.B2i32(uint32(U) < uint32(V)) | base.B2i32(uint32(W) < uint32(A))
	*(*int32)(unsafe.Add(b, uint32(j+B))) = Z - aa
	C = base.B2i32(uint32(X) < uint32(Y)) | base.B2i32(uint32(Z) < uint32(aa))
	D = 8
	ab = j + D
	ac = l + D
	ad = k + D
	ae = T - 2
	if ae != 0 {
		j = ab
		k = ad
		l = ac
		T = ae
		A = C
		goto w
	}
	if f&1 == 0 {
		al = C
		goto i
	}
	af = ab
	ag = ad
	ah = ac
	E = C
	goto h
j:
	am = f
	goto k
m:
	p = l4 + 4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = *(*int32)(unsafe.Add(b, uint32(p)))
	at = be + 1
	*(*int32)(unsafe.Add(b, uint32(p))) = at
	if at == 0 {
		p = p + 4
		goto x
	}
	goto n
o:
	q = l1
	ax = aw
	ay = au
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bh = Fn16527(m, c, c, q+l2*12, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bi = Fn16528(m, c, c, q+l2<<4, l2)
	b = m.M
	a = m.StepsLeft
	az = bi + (ay - bh)
	aA = q + G
	aB = ax - 1
	if aB != 0 {
		q = aA
		ax = aB
		ay = az
		goto y
	}
	aC = aA
	aD = az
	goto p
q:
	aE = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = aE
	bk = *(*int32)(unsafe.Add(b, uint32(c)))
	aF = bk - e
	*(*int32)(unsafe.Add(b, uint32(c))) = aF
	if uint32(aF) < uint32(aE-e) {
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(b, uint32(i)))
	if bm == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16577(m, c, l2)
	b = m.M
	a = m.StepsLeft
	goto a
z:
	r = h + 8
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(r)))
	aG = bl + 1
	*(*int32)(unsafe.Add(b, uint32(r))) = aG
	if aG == 0 {
		r = r + 4
		goto B
	}
	goto A
r:
	s = h + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = aI - 1
	if aI == 0 {
		s = s + 4
		goto C
	}
	goto s
e:
	m.StepsLeft = a - 1
	Fn16576(m, l0, l4, d, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
u:
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	if H == 0 {
		goto e
	}
	base.MemoryFill(m, l4+l2*(l3<<2+4)+12, int32(0), H)
	goto v
d:
	m.StepsLeft = a - 1
	Fn16593(m, d, c, l2)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	I = d + l2<<2
	aQ = 0
	if l2 != 1 {
		goto D
	}
	a3 = d
	a4 = d
	a5 = I
	O = aQ
E:
	a6 = *(*int32)(unsafe.Add(b, uint32(a4)))
	a7 = *(*int32)(unsafe.Add(b, uint32(a5)))
	a8 = a6 - a7
	*(*int32)(unsafe.Add(b, uint32(a3))) = a8 - O
	a9 = base.B2i32(uint32(a6) < uint32(a7)) | base.B2i32(uint32(a8) < uint32(O))
F:
	*(*int32)(unsafe.Add(b, uint32(I))) = 0
	ba = *(*int32)(unsafe.Add(b, uint32(d)))
	bb = a9 + ba
	*(*int32)(unsafe.Add(b, uint32(d))) = bb
	if uint32(ba) <= uint32(bb) {
		goto e
	}
	y = l2*(l3<<2+4) + l4 + 12
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = *(*int32)(unsafe.Add(b, uint32(y)))
	bc = bw + 1
	*(*int32)(unsafe.Add(b, uint32(y))) = bc
	if bc == 0 {
		y = y + 4
		goto G
	}
	goto e
D:
	v = d
	w = d
	x = I
	aR = l2 & -2
	J = aQ
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(w)))
	aT = *(*int32)(unsafe.Add(b, uint32(x)))
	aU = aS - aT
	*(*int32)(unsafe.Add(b, uint32(v))) = aU - J
	K = 4
	aV = *(*int32)(unsafe.Add(b, uint32(w+K)))
	aW = *(*int32)(unsafe.Add(b, uint32(x+K)))
	aX = aV - aW
	aY = base.B2i32(uint32(aS) < uint32(aT)) | base.B2i32(uint32(aU) < uint32(J))
	*(*int32)(unsafe.Add(b, uint32(v+K))) = aX - aY
	L = base.B2i32(uint32(aV) < uint32(aW)) | base.B2i32(uint32(aX) < uint32(aY))
	N = 8
	aZ = v + N
	a0 = x + N
	a1 = w + N
	a2 = aR - 2
	if a2 != 0 {
		v = aZ
		w = a1
		x = a0
		aR = a2
		J = L
		goto H
	}
	if l2&1 == 0 {
		a9 = L
		goto F
	}
	a3 = aZ
	a4 = a1
	a5 = a0
	O = L
	goto E
}
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, aV, c, U, o, V, e, aW, W, aX, X, Y, Z, f, g, t int32
	var u, k, aa, ab, ac, ad, ae, v, w, af, x, y, z, A, B, C int32
	var ag, D, E, ah, aY, ai, aj, p, h, ak, al, am, F, an, ao, l int32
	var ap, q, aZ, r, aq, ar, G, a0, as, at, H, au, I, a1, av, aw int32
	var ax, ay, a2, a3, i, az, J, aA, a4, aB, a5, K, L, aC, aD, a6 int32
	var j, aE, aF, N, O, aG, aH, a7, aI, aJ, P, aK, d, aL, n, aM int32
	var Q, a8, aN, a9, ba, aO, aP, bb, aQ, bc, aR, R, s, S, bd, be int32
	var bf, aS, bg, bh, aT, bi, bj, aU, bk, bl int32
	T = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	U = 1
	if l1 == ((l1-U)>>(uint(l6)%32)+U)<<(uint(l6)%32) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16554(m, 8806756, 934, 8618810)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = l1 << 5 >> (uint(l6) % 32)
	J = 1
	aA = 32
	a4 = base.I32_div_s(az-J, aA)
	aB = i << (uint(l6) % 32)
	a5 = base.I32_div_s(l6+az<<(uint(J)%32)+2, aB)
	K = (a5 + J) * aB
	L = base.I32_div_s(K, aA)
	if o != 0 {
		goto f
	}
	aC = 300
g:
	if L < aC {
		d = L
		aL = K
		goto c
	}
	aD = o << 6
	a6 = *(*int32)(unsafe.Add(b, uint32(aD)+uint32(_consts[57])))
	j = L
	aE = K
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = a6
	N = 0
	O = aD + 23096212
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j < aF {
		aJ = 4
		goto j
	}
	aG = *(*int32)(unsafe.Add(b, uint32(O)))
	aH = O + 4
	if aG != 0 {
		aF = aG
		N = N + 1
		O = aH
		goto i
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(aH-8)))
	if j < a7<<2 {
		goto k
	}
	aI = 6
l:
	aJ = aI
j:
	P = int32(1) << (uint(aJ+N) % 32)
	if (P-1)&j == 0 {
		d = j
		aL = aE
		goto c
	}
	aK = (int32(int64(P)+int64(j)) - 1) & (0 - P)
	j = aK
	aE = aK << 5
	goto h
m:
	a3 = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(a3))) = 0
	i = 32
	goto b
e:
	o = base.B2i32(l2 == l4) & base.B2i32(l3 == l5)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	V = c + 12
	m.StepsLeft = a - 1
	e = Fn16532(m, V, l6<<2+4)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn16532(m, V, int32(8)<<(uint(l6)%32))
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l6 < 0 {
		goto m
	}
	X = l6 + 1
	Y = 3
	Z = X & Y
	if uint32(Y) <= uint32(l6) {
		goto n
	}
	w = T
	af = W
o:
	y = w
	A = e + w<<2
	C = af
	D = Z
	x = y
	z = A
	B = C
	ag = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = B
	E = 1
	ah = ag - E
	if ah != 0 {
		y = x + E
		A = z + 4
		C = B + E<<(uint(x)%32)<<2
		D = ah
		x = y
		z = A
		B = C
		ag = D
		goto p
	}
q:
	aY = *(*int32)(unsafe.Add(b, uint32(e)))
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(aY))) = ai
	if l6 == ai {
		i = 32
		goto b
	}
	aj = 1
	p = aj
	h = aj
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 2
	al = h << (uint(ak) % 32)
	am = e + p<<(uint(ak)%32)
	F = *(*int32)(unsafe.Add(b, uint32(am)))
	an = *(*int32)(unsafe.Add(b, uint32(am-4)))
	ao = 0
	if h != 1 {
		goto s
	}
	au = ao
t:
	I = au << 2
	a1 = *(*int32)(unsafe.Add(b, uint32(I+an)))
	av = 1
	aw = a1 << (uint(av) % 32)
	*(*int32)(unsafe.Add(b, uint32(F+I))) = aw
	*(*int32)(unsafe.Add(b, uint32(F+al+I))) = aw | av
u:
	ax = 1
	if l6 != p {
		p = p + ax
		h = h << (uint(ax) % 32)
		goto r
	}
	if l6 == 1 {
		i = 16
		goto b
	}
	if l6 < 3 {
		i = 8
		goto b
	}
	if l6 == 3 {
		i = 4
		goto b
	}
	if 4 < l6 {
		goto v
	}
	ay = 2
w:
	i = ay
	goto b
a:
	m.StepsLeft = a
	return 0
n:
	f = T
	g = e
	t = W
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = t
	u = 4
	k = 2
	aa = t + int32(1)<<(uint(f)%32)<<(uint(k)%32)
	*(*int32)(unsafe.Add(b, uint32(g+u))) = aa
	ab = 8
	ac = aa + k<<(uint(f)%32)<<(uint(k)%32)
	*(*int32)(unsafe.Add(b, uint32(g+ab))) = ac
	ad = ac + u<<(uint(f)%32)<<(uint(k)%32)
	*(*int32)(unsafe.Add(b, uint32(g+12))) = ad
	ae = ad + ab<<(uint(f)%32)<<(uint(k)%32)
	v = f + u
	if X&-4 != v {
		f = v
		g = g + 16
		t = ae
		goto x
	}
	if Z == 0 {
		goto q
	}
	w = v
	af = ae
	goto o
s:
	l = F
	ap = ao
	q = an
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(q)))
	r = 1
	aq = aZ << (uint(r) % 32)
	*(*int32)(unsafe.Add(b, uint32(l))) = aq
	ar = l + al
	*(*int32)(unsafe.Add(b, uint32(ar))) = aq | r
	G = 4
	a0 = *(*int32)(unsafe.Add(b, uint32(q+G)))
	as = a0 << (uint(r) % 32)
	*(*int32)(unsafe.Add(b, uint32(l+G))) = as
	*(*int32)(unsafe.Add(b, uint32(ar+G))) = as | r
	at = 8
	H = ap + 2
	if h&-2 != H {
		l = l + at
		ap = H
		q = q + at
		goto y
	}
	if h&1 == 0 {
		goto u
	}
	au = H
	goto t
v:
	ay = 1
	goto w
c:
	if d < l1 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn16554(m, 8806756, 972, 8618845)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 360
	goto g
k:
	aI = 5
	goto l
z:
	n = c + 12
	aM = d + 1
	m.StepsLeft = a - 1
	Q = Fn16532(m, n, aM<<3)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aN = aM << (uint(l6) % 32) << 2
	m.StepsLeft = a - 1
	a9 = Fn16532(m, n, aN)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aO = int32(4) << (uint(l6) % 32)
	m.StepsLeft = a - 1
	aP = Fn16532(m, n, aO)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aQ = Fn16532(m, n, aO)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aR = 1
	R = aR << (uint(l6) % 32)
	s = a4 + aR
	S = aL >> (uint(l6) % 32)
	m.StepsLeft = a - 1
	Fn16582(m, a9, aP, R, d, l2, l3, s, S, Q)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if o != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	aS = Fn16532(m, c+12, aN)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16582(m, aS, aQ, R, d, l4, l5, s, S, Q)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aT = aS
B:
	m.StepsLeft = a - 1
	bi = Fn16583(m, l0, l1, l6, aP, aQ, aT, d, s, S, e, Q, o)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aU != 0 {
		goto C
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return bi
A:
	m.StepsLeft = a - 1
	be = Fn16532(m, n, (d+(R-1)*s)<<2+4)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aT = be
	goto B
C:
	m.StepsLeft = a - 1
	Fn16533(m, aU)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cN, aX, c, cO, aY, i, cP, id, j, P, aZ, cQ, cR, cS, a0, Q int32
	var a1, cT, cU, cV, ie, cW, R, cX, e, t, cY, a2, cZ, ig, a3, a4 int32
	var u, c0, c1, a5, a6, c2, c3, ih, c4, c5, a7, c6, p, c7, v, c8 int32
	var a8, ii, c9, ij, da, a9, ba, ik, S, il, D, im, db, in, dc, w int32
	var bb, x, bc, E, dd, de, df, dg, dh, bd, be, di, bf, bg, bh, bi int32
	var bj, bk, dj, bl, bm, dk, io, dl, y, T, dm, dn, do, bn, dp, dq int32
	var F, U, dr, ip, V, ds, dt, bo, iq, du, dv, bp, dw, bq, ir, dx int32
	var dy, dz, W, dA, dB, q, G, br, H, X, dC, I, bs, is, Y, dD int32
	var it, dE, bt, bu, iu, Z, dF, iv, dG, iw, ix, iy, iz, iA, iB, iC int32
	var iD, dH, dI, dJ, z, iE, dK, iF, dL, iG, dM, iH, dN, iI, r, dO int32
	var dP, bv, dQ, dR, iJ, dS, dT, bw, bx, dU, dV, iK, iL, dW, dX, k int32
	var iM, by, f, bz, dY, dZ, bA, bB, d0, aa, g, iN, iO, bC, iP, d1 int32
	var ab, ac, ad, d2, d3, d4, iQ, bD, d5, bE, d6, iR, bF, d7, bG, bH int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, iS, bI, eh, ei, bJ, iT, ej int32
	var ae, af, ag, ek, el, em, iU, bK, en, bL, eo, iV, bM, ep, bN, bO int32
	var eq, er, es, et, eu, ev, ew, ex, ey, iW, bP, ez, eA, iX, bQ, eB int32
	var eC, eD, ah, eE, eF, iY, eG, bR, eH, ai, aj, ak, eI, bS, eJ, eK int32
	var eL, bT, eM, eN, eO, eP, bU, bV, eQ, eR, eS, eT, eU, eV, eW, bW int32
	var eX, eY, eZ, e0, e1, e2, al, iZ, e3, e4, e5, e6, i0, i1, i2, e7 int32
	var J, i3, e8, bX, i4, am, e9, i5, bY, fa, an, bZ, ao, fb, fc, K int32
	var i6, b0, i7, ap, fd, fe, ff, fg, fh, l, fi, fj, L, N, fk, s int32
	var fl, b1, aq, fm, b2, fn, fo, b3, ar, as, A, O, b4, b5, fp, fq int32
	var B, fr, b6, fs, ft, at, au, av, fu, fv, fw, i8, b7, fx, b8, fy int32
	var i9, b9, fz, ca, cb, fA, fB, fC, fD, fE, fF, fG, fH, fI, ja, cc int32
	var fJ, fK, fL, aw, fM, fN, jb, fO, ax, fP, fQ, fR, fS, cd, jc, ce int32
	var fT, cf, fU, fV, fW, fX, fY, ay, fZ, f0, f1, cg, f2, f3, az, f4 int32
	var f5, f6, f7, aA, f8, f9, ga, aB, jd, gb, gc, gd, ge, aC, gf, gg int32
	var je, gh, gi, gj, gk, gl, aD, gm, gn, gp, gq, jf, gr, aE, ch, jg int32
	var gs, gt, gu, gv, aF, gw, gx, jh, gy, aG, gz, gA, gB, C, gC, gD int32
	var gE, gF, aH, aI, aJ, gG, gH, gI, ji, ci, gJ, cj, gK, jj, ck, gL int32
	var cl, cm, gM, gN, gO, gP, gQ, gR, gS, gT, gU, jk, cn, gV, gW, gX int32
	var gY, aK, gZ, g0, g1, aL, aM, g2, co, cp, cq, jl, g3, g4, cr, g5 int32
	var g6, g7, cs, g8, ct, cu, jm, g9, ha, cv, hb, cw, hc, cx, hd, cy int32
	var jn, he, hf, hg, cz, cA, aN, hh, hi, hj, hk, cB, hl, hm, hn, ho int32
	var hp, cC, hq, hr, hs, ht, aO, cD, hu, aP, hv, n, hw, o, jo, cE int32
	var jp, hx, jq, hy, jr, hz, js, hA, jt, hB, ju, hC, hD, hE, hF, cF int32
	var cG, h, d, aQ, hG, hH, aR, aS, aT, hI, cH, hJ, hK, hL, cI, hM int32
	var hN, hO, hP, cJ, cK, hQ, hR, hS, hT, hU, hV, hW, cL, hX, hY, hZ int32
	var h0, h1, aU, h2, h3, h4, aV, h5, jv, h6, h7, h8, h9, aW, ia, ib int32
	var jw, ic, cM int32
	cN = 0
	aX = 1
	c = aX << (uint(l2) % 32)
	cO = l9 + l2<<2
	aY = l8 << (uint(aX) % 32)
	m.StepsLeft = b - 1
	Fn16585(m, l3, c, cO, aY, l6, aX, l10)
	a = m.M
	b = m.StepsLeft
	if l11 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn16585(m, l4, c, cO, aY, l6, 1, l10)
	a = m.M
	b = m.StepsLeft
	i = l4
u:
	cP = 0
	id = m.G0
	j = id - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cP
	P = base.B2i32(l3 == i)
	if l3 == i {
		goto v
	}
	aZ = 300
w:
	if aZ <= l6 {
		goto x
	}
	if l6 < 17 {
		goto e
	}
	dJ = 3
	z = l6 & 65535
	iE = base.I32_rem_u_s(z, dJ)
	if iE == 0 {
		r = dJ
		goto f
	}
	if uint32(l6) < 32 {
		goto e
	}
	dK = 5
	iF = base.I32_rem_u_s(z, dK)
	if iF == 0 {
		r = dK
		goto f
	}
	dL = 7
	iG = base.I32_rem_u_s(z, dL)
	if iG == 0 {
		r = dL
		goto f
	}
	if uint32(l6) < 64 {
		goto e
	}
	dM = 13
	iH = base.I32_rem_u_s(z, dM)
	if iH == 0 {
		r = dM
		goto f
	}
	dN = 17
	iI = base.I32_rem_u_s(z, dN)
	if iI|base.B2i32(uint32(l6) < 128) != 0 {
		goto e
	}
	r = dN
f:
	dO = base.I32_div_u_s(z, r)
	if l3 == i {
		goto y
	}
	dT = j - l6<<4
	m.G0 = dT
	if c <= 0 {
		goto c
	}
	bw = l3
	bx = i
	dU = c
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	iK = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	Fn16573(m, dV, dV, iK, dO, r, dT)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	dW = 4
	dX = dU - 1
	if dX != 0 {
		bw = bw + dW
		bx = bx + dW
		dU = dX
		goto z
	}
c:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e6 != 0 {
		goto A
	}
B:
	m.G0 = j + 16
	m.StepsLeft = b - 1
	Fn16586(m, l3, c, aY, l6, l10)
	a = m.M
	b = m.StepsLeft
	e7 = l6 << 2
	J = l10 + e7 + 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	i3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e8 = l6<<6 - l2
	m.StepsLeft = b - 1
	Fn16584(m, J, i3, e8, l6)
	a = m.M
	b = m.StepsLeft
	bX = J + e7
	i4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if i4 != 0 {
		goto C
	}
D:
	if 2 <= c {
		goto E
	}
F:
	l = l6 + 1
	if l == 0 {
		goto j
	}
	fi = l6<<2 + 4
	if fi == 0 {
		goto j
	}
	base.MemoryFill(m, l10, int32(0), fi)
j:
	fj = 1
	L = c - fj
	N = l7 * L
	fk = N + l6
	s = fk + fj
	if s == 0 {
		goto k
	}
	fl = s << 2
	if fl == 0 {
		goto k
	}
	base.MemoryFill(m, l5, int32(0), fl)
k:
	if l2 == 31 {
		goto d
	}
	b1 = l7 * L
	aq = 2
	fm = b1<<(uint(aq)%32) + l5 + 4
	b2 = l6 << (uint(aq) % 32)
	fn = 0
	fo = fn - l7<<(uint(aq)%32)
	b3 = N
	ar = 1
	as = fm + b2
	A = l
	O = L
	b4 = fm
	b5 = fk
	fp = cN
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 2
	B = l5 + b3<<(uint(fq)%32)
	fr = l4 + (c-O)&L<<(uint(fq)%32)
	b6 = 0
	if l == b6 {
		ax = b6
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = 0
	if l != 1 {
		goto H
	}
	fE = B
	fF = B
	fG = fs
	fH = ft
I:
	fI = *(*int32)(unsafe.Add(a, uint32(fG)))
	ja = *(*int32)(unsafe.Add(a, uint32(fF)))
	cc = fI + ja
	fJ = cc + fH
	*(*int32)(unsafe.Add(a, uint32(fE))) = fJ
	fK = base.B2i32(uint32(cc) < uint32(fI)) | base.B2i32(uint32(fJ) < uint32(cc))
J:
	if fK == 0 {
		ax = b6
		goto g
	}
	if l < A {
		goto K
	}
	fL = l
L:
	aw = as
	fM = fn - l6 + fL
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = fM - 1
	if fN == 0 {
		goto N
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aw)))
	fO = jb + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fO
	if fO == 0 {
		aw = aw + 4
		fM = fN
		goto M
	}
	ax = 0
g:
	fP = 1
	if A <= fP {
		goto O
	}
	fQ = A
P:
	fR = 1
	if ar <= fR {
		goto Q
	}
	fS = ar
R:
	*(*int32)(unsafe.Add(a, uint32(l10+l7<<3))) = O + 1
	cd = ax + fp
	jc = *(*int32)(unsafe.Add(a, uint32(fr)))
	ce = jc + b2
	fT = l6 + aq
	cf = l10 + b2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = fT - 1
	if fU <= 0 {
		aA = cd
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cf)))
	fW = *(*int32)(unsafe.Add(a, uint32(ce)))
	fX = 4
	if fV == fW {
		ce = ce - fX
		fT = fU
		cf = cf - fX
		goto S
	}
	if uint32(fW) <= uint32(fV) {
		aA = cd
		goto l
	}
	fY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fY - 1
	if fY != 0 {
		cg = 0
		goto m
	}
	ay = b4
	fZ = fQ
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = fZ - 1
	if f0 == 0 {
		cg = -1
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = f1 - 1
	if f1 == 0 {
		ay = ay + 4
		fZ = f0
		goto T
	}
	cg = 0
m:
	f2 = l5 + b5<<2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3 - 1
	if f3 == 0 {
		goto U
	}
V:
	f7 = 0
W:
	aA = f7 + (cg + cd)
l:
	if 0 < O {
		b3 = b3 - l7
		ar = ar + l7
		as = as + fo
		A = l7 + A
		O = O - 1
		b4 = b4 + fo
		b5 = b5 - l7
		fp = aA
		goto G
	}
	switch aA + 1 {
	case 0:
		goto X
	default:
	case 2:
		goto Y
	}
d:
	gB = l1 << 1
	C = s - gB
	if 0 < C {
		goto Z
	}
	hg = s - l1
	cz = 0
	if l1 == cz {
		h = cz
		d = hg
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l5)))
	aN = l1 - 1
	if aN == 0 {
		goto aa
	}
	hh = aN & 7
	if hh == 0 {
		goto ab
	}
	hi = aN
	hj = l5
	hk = hh
	cB = l0
	hl = cA
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hl
	hm = 1
	hn = hi - hm
	ho = 4
	hp = cB + ho
	cC = hj + ho
	hq = *(*int32)(unsafe.Add(a, uint32(cC)))
	hr = hk - hm
	if hr != 0 {
		hi = hn
		hj = cC
		hk = hr
		cB = hp
		hl = hq
		goto ac
	}
	hs = hn
	ht = cC
	aO = hp
	cD = hq
ad:
	if uint32(l1-2) < 7 {
		cF = aO
		cG = cD
		goto n
	}
	hu = hs
	aP = 0
	hv = cD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = aP + aO
	*(*int32)(unsafe.Add(a, uint32(n))) = hv
	hw = 4
	o = ht + aP
	jo = *(*int32)(unsafe.Add(a, uint32(o+hw)))
	*(*int32)(unsafe.Add(a, uint32(n+hw))) = jo
	cE = 8
	jp = *(*int32)(unsafe.Add(a, uint32(o+cE)))
	*(*int32)(unsafe.Add(a, uint32(n+cE))) = jp
	hx = 12
	jq = *(*int32)(unsafe.Add(a, uint32(o+hx)))
	*(*int32)(unsafe.Add(a, uint32(n+hx))) = jq
	hy = 16
	jr = *(*int32)(unsafe.Add(a, uint32(o+hy)))
	*(*int32)(unsafe.Add(a, uint32(n+hy))) = jr
	hz = 20
	js = *(*int32)(unsafe.Add(a, uint32(o+hz)))
	*(*int32)(unsafe.Add(a, uint32(n+hz))) = js
	hA = 24
	jt = *(*int32)(unsafe.Add(a, uint32(o+hA)))
	*(*int32)(unsafe.Add(a, uint32(n+hA))) = jt
	hB = 28
	ju = *(*int32)(unsafe.Add(a, uint32(o+hB)))
	*(*int32)(unsafe.Add(a, uint32(n+hB))) = ju
	hC = 32
	hD = aP + hC
	hE = *(*int32)(unsafe.Add(a, uint32(o+hC)))
	hF = hu - cE
	if hF != 0 {
		hu = hF
		aP = hD
		hv = hE
		goto ae
	}
	cF = hD + aO
	cG = hE
n:
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	h = cz
	d = hg
b:
	aQ = 0
	if d == aQ {
		aV = aQ
		goto h
	}
	hG = l5 + l1<<2
	hH = 0
	if d != 1 {
		goto af
	}
	hU = l0
	hV = l0
	hW = hG
	cL = hH
ag:
	hX = *(*int32)(unsafe.Add(a, uint32(hV)))
	hY = *(*int32)(unsafe.Add(a, uint32(hW)))
	hZ = hX - hY
	*(*int32)(unsafe.Add(a, uint32(hU))) = hZ - cL
	h0 = base.B2i32(uint32(hX) < uint32(hY)) | base.B2i32(uint32(hZ) < uint32(cL))
ah:
	if h0 == 0 {
		aV = aQ
		goto h
	}
	if l1 < d {
		goto ai
	}
	h1 = l1
aj:
	aU = l0 + d<<2
	h2 = h1 - d + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = h2 - 1
	if h3 == 0 {
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = h4 - 1
	if h4 == 0 {
		aU = aU + 4
		h2 = h3
		goto ak
	}
	aV = aQ
h:
	h5 = aV + h
	if 0 <= h5 {
		cM = h5
		goto o
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0)))
	h6 = jv + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h6
	h7 = 0
	if h6 != 0 {
		cM = h7
		goto o
	}
	h8 = 1
	if l1 <= h8 {
		goto am
	}
	h9 = l1
an:
	aW = l0 + 4
	ia = h9
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = ia - 1
	if ib == 0 {
		goto ap
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aW)))
	ic = jw + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ic
	if ic == 0 {
		aW = aW + 4
		ia = ib
		goto ao
	}
	cM = h7
o:
	m.StepsLeft = b
	return cM
t:
	i = l3
	goto u
aq:
	m.StepsLeft = b - 1
	Fn16554(m, 8806756, 514, 8608391)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn16554(m, 8806756, 492, 8973665)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = 360
	goto w
x:
	cQ = P << 6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[57])))
	cS = cR
	a0 = cQ + 23096212
	Q = cP
	a1 = 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l6 < cS {
		R = 4
		goto at
	}
	cT = 1
	cU = *(*int32)(unsafe.Add(a, uint32(a0)))
	cV = a0 + 4
	if cU != 0 {
		cS = cU
		a0 = cV
		Q = Q - cT
		a1 = a1 + cT
		goto as
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cV-8)))
	if l6 < ie<<2 {
		goto au
	}
	cW = 6
av:
	R = cW
at:
	cX = 1
	e = R - Q
	t = cX << (uint(e) % 32)
	if (t-cX)&l6 != 0 {
		goto ar
	}
	cY = 32
	if t <= cY {
		goto aw
	}
	a2 = t
ax:
	cZ = R + (a2 + int32(uint32(l6<<5)>>(uint(e)%32))<<1) - Q + 2
	ig = base.I32_rem_s(cZ, a2)
	a3 = cZ - ig
	a4 = base.I32_div_s(a3, int32(32))
	if a4 < aZ {
		p = a4
		c7 = a3
		goto p
	}
	u = a4
	c0 = a3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = cR
	a5 = P<<6 + 23096212
	a6 = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u < c1 {
		c5 = 4
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c3 = a5 + 4
	if c2 != 0 {
		c1 = c2
		a5 = c3
		a6 = a6 + 1
		goto az
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c3-8)))
	if u < ih<<2 {
		goto aB
	}
	c4 = 6
aC:
	c5 = c4
aA:
	a7 = int32(1) << (uint(c5+a6) % 32)
	if (a7-1)&u == 0 {
		p = u
		c7 = c0
		goto p
	}
	c6 = (int32(int64(a7)+int64(u)) - 1) & (0 - a7)
	u = c6
	c0 = c6 << 5
	goto ay
au:
	cW = 5
	goto av
p:
	if l6 <= p {
		goto aq
	}
	v = j + 12
	c8 = int32(4) << (uint(e) % 32)
	m.StepsLeft = b - 1
	a8 = Fn16532(m, v, c8)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c9 = Fn16532(m, v, c8)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	da = 1
	a9 = p + da
	m.StepsLeft = b - 1
	ba = Fn16532(m, v, a9<<(uint(da)%32)<<(uint(e)%32)<<2)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn16532(m, v, a9<<3)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn16532(m, v, e<<2+4)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	db = Fn16532(m, v, int32(8)<<(uint(e)%32))
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if 3 <= uint32(e) {
		goto aD
	}
	be = 0
	di = db
aE:
	bg = be
	bi = di
	bk = D + be<<2
	bl = (a1 + R) & 3
	bf = bg
	bh = bi
	bj = bk
	dj = bl
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	bm = 1
	dk = dj - bm
	if dk != 0 {
		bg = bf + bm
		bi = bh + bm<<(uint(bf)%32)<<2
		bk = bj + 4
		bl = dk
		bf = bg
		bh = bi
		bj = bk
		dj = bl
		goto aF
	}
aG:
	io = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	dl = 1
	y = dl
	T = dl
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 2
	dn = y << (uint(dm) % 32)
	do = D + T<<(uint(dm)%32)
	bn = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(do-4)))
	dq = 0
	if y != 1 {
		goto aI
	}
	dw = dq
aJ:
	bq = dw << 2
	ir = *(*int32)(unsafe.Add(a, uint32(bq+dp)))
	dx = 1
	dy = ir << (uint(dx) % 32)
	*(*int32)(unsafe.Add(a, uint32(bn+bq))) = dy
	*(*int32)(unsafe.Add(a, uint32(bn+dn+bq))) = dy | dx
aK:
	dz = 1
	if e != T {
		y = y << (uint(dz) % 32)
		T = T + dz
		goto aH
	}
	if c <= 0 {
		goto c
	}
	W = c7 >> (uint(e) % 32)
	dA = 2
	dB = ba + a9<<(uint(e)%32)<<(uint(dA)%32)
	q = l6 << (uint(dA) % 32)
	G = int32(uint32(l6) >> (uint(e) % 32))
	br = int32(int64(G<<(uint(e)%32)) + int64(int32(1)))
	H = l3
	X = i
	dC = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	bs = I + q
	is = *(*int32)(unsafe.Add(a, uint32(bs)))
	if is != 0 {
		goto aM
	}
aN:
	if P == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn16582(m, ba, a8, t, p, I, br, G, W, S)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
aP:
	iA = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	iB = Fn16583(m, iA, l6, e, a8, c9, dB, p, G, W, D, S, P)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(iD+q))) = iB
	dH = 4
	dI = dC + 1
	if dI != c {
		H = H + dH
		X = X + dH
		dC = dI
		goto aL
	}
	goto c
aw:
	a2 = cY
	goto ax
aB:
	c4 = 5
	goto aC
a:
	m.StepsLeft = b
	return 0
aD:
	dc = e + 1
	w = 0
	bb = db
	x = D
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	bc = 4
	E = 2
	dd = bb + int32(1)<<(uint(w)%32)<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(x+bc))) = dd
	de = 8
	df = dd + E<<(uint(w)%32)<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(x+de))) = df
	dg = df + bc<<(uint(w)%32)<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dg
	dh = dg + de<<(uint(w)%32)<<(uint(E)%32)
	bd = w + bc
	if dc&-4 != bd {
		w = bd
		bb = dh
		x = x + 16
		goto aQ
	}
	if dc&3 == 0 {
		goto aG
	}
	be = bd
	di = dh
	goto aE
aI:
	F = bn
	U = dp
	dr = dq
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 1
	ds = ip << (uint(V) % 32)
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	dt = F + dn
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds | V
	bo = 4
	iq = *(*int32)(unsafe.Add(a, uint32(U+bo)))
	du = iq << (uint(V) % 32)
	*(*int32)(unsafe.Add(a, uint32(F+bo))) = du
	*(*int32)(unsafe.Add(a, uint32(dt+bo))) = du | V
	dv = 8
	bp = dr + 2
	if y&-2 != bp {
		F = F + dv
		U = U + dv
		dr = bp
		goto aR
	}
	if y&1 == 0 {
		goto aK
	}
	dw = bp
	goto aJ
aM:
	Y = I
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dD - 1
	if dD == 0 {
		Y = Y + 4
		goto aS
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs)))
	if it != 0 {
		goto aT
	}
	if q != 0 {
		goto aU
	}
aV:
	dE = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dE
	goto aN
aT:
	dE = 0
	goto aW
aU:
	base.MemoryFill(m, I, int32(0), q)
	goto aV
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	bu = bt + q
	iu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if iu != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn16582(m, ba, a8, t, p, I, br, G, W, S)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn16582(m, dB, c9, t, p, ix, br, G, W, S)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto aP
aX:
	Z = bt
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF - 1
	if dF == 0 {
		Z = Z + 4
		goto aZ
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if iv != 0 {
		goto a0
	}
	if q != 0 {
		goto a1
	}
a2:
	dG = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dG
	goto aY
a0:
	dG = 0
	goto a3
a1:
	base.MemoryFill(m, bt, int32(0), q)
	goto a2
e:
	m.StepsLeft = b - 1
	k = Fn16532(m, j+12, l6<<3)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if c <= 0 {
		goto c
	}
	by = l6 << 2
	f = k + by
	bz = 1
	dY = l6 << (uint(bz) % 32)
	if dY <= bz {
		goto a4
	}
	dZ = dY
a5:
	bA = i
	bB = l3
	d0 = cN
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bA)))
	g = *(*int32)(unsafe.Add(a, uint32(bB)))
	if l3 == i {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn16569(m, k, aa, g, l6)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
a8:
	bC = g + by
	iP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iP != 0 {
		goto a9
	}
	bJ = 0
ba:
	iT = *(*int32)(unsafe.Add(a, uint32(aa+by)))
	if iT != 0 {
		goto bb
	}
	bQ = bJ
bc:
	if bQ != 0 {
		goto bd
	}
be:
	eH = 0
	if l6 != 1 {
		goto bf
	}
	eU = g
	eV = k
	eW = f
	bW = eH
bg:
	eX = *(*int32)(unsafe.Add(a, uint32(eV)))
	eY = *(*int32)(unsafe.Add(a, uint32(eW)))
	eZ = eX - eY
	*(*int32)(unsafe.Add(a, uint32(eU))) = eZ - bW
	e0 = base.B2i32(uint32(eX) < uint32(eY)) | base.B2i32(uint32(eZ) < uint32(bW))
bh:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	e2 = e0 + e1
	*(*int32)(unsafe.Add(a, uint32(g))) = e2
	if uint32(e2) < uint32(e1) {
		goto bi
	}
bj:
	e4 = 4
	e5 = d0 + 1
	if e5 != c {
		bA = bA + e4
		bB = bB + e4
		d0 = e5
		goto a6
	}
	goto c
y:
	dP = j - (l6*12+15)&-16
	m.G0 = dP
	if c <= 0 {
		goto c
	}
	bv = l3
	dQ = c
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	Fn16578(m, dR, dR, dO, r, dP)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	dS = dQ - 1
	if dS != 0 {
		bv = bv + 4
		dQ = dS
		goto bk
	}
	goto c
a4:
	dZ = bz
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn16593(m, k, g, l6)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto a8
a9:
	d1 = 0
	if l6 != 1 {
		goto bl
	}
	ec = f
	ed = f
	ee = aa
	ef = d1
bm:
	eg = *(*int32)(unsafe.Add(a, uint32(ee)))
	iS = *(*int32)(unsafe.Add(a, uint32(ed)))
	bI = eg + iS
	eh = bI + ef
	*(*int32)(unsafe.Add(a, uint32(ec))) = eh
	ei = base.B2i32(uint32(bI) < uint32(eg)) | base.B2i32(uint32(eh) < uint32(bI))
bn:
	bJ = ei
	goto ba
bl:
	ab = f
	ac = f
	ad = aa
	d2 = l6 & -2
	d3 = d1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	iQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bD = d4 + iQ
	d5 = d3 + bD
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	bE = 4
	d6 = *(*int32)(unsafe.Add(a, uint32(ad+bE)))
	iR = *(*int32)(unsafe.Add(a, uint32(ac+bE)))
	bF = d6 + iR
	d7 = bF + (base.B2i32(uint32(bD) < uint32(d4)) | base.B2i32(uint32(d5) < uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ab+bE))) = d7
	bG = base.B2i32(uint32(bF) < uint32(d6)) | base.B2i32(uint32(d7) < uint32(bF))
	bH = 8
	d8 = ab + bH
	d9 = ad + bH
	ea = ac + bH
	eb = d2 - 2
	if eb != 0 {
		ab = d8
		ac = ea
		ad = d9
		d2 = eb
		d3 = bG
		goto bo
	}
	if l6&1 == 0 {
		ei = bG
		goto bn
	}
	ec = d8
	ed = ea
	ee = d9
	ef = bG
	goto bm
bb:
	ej = 0
	if l6 != 1 {
		goto bp
	}
	eu = f
	ev = f
	ew = g
	ex = ej
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(ew)))
	iW = *(*int32)(unsafe.Add(a, uint32(ev)))
	bP = ey + iW
	ez = bP + ex
	*(*int32)(unsafe.Add(a, uint32(eu))) = ez
	eA = base.B2i32(uint32(bP) < uint32(ey)) | base.B2i32(uint32(ez) < uint32(bP))
br:
	iX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bQ = eA + bJ + iX
	goto bc
bp:
	ae = f
	af = f
	ag = g
	ek = l6 & -2
	el = ej
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	iU = *(*int32)(unsafe.Add(a, uint32(af)))
	bK = em + iU
	en = el + bK
	*(*int32)(unsafe.Add(a, uint32(ae))) = en
	bL = 4
	eo = *(*int32)(unsafe.Add(a, uint32(ag+bL)))
	iV = *(*int32)(unsafe.Add(a, uint32(af+bL)))
	bM = eo + iV
	ep = bM + (base.B2i32(uint32(bK) < uint32(em)) | base.B2i32(uint32(en) < uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ae+bL))) = ep
	bN = base.B2i32(uint32(bM) < uint32(eo)) | base.B2i32(uint32(ep) < uint32(bM))
	bO = 8
	eq = ae + bO
	er = ag + bO
	es = af + bO
	et = ek - 2
	if et != 0 {
		ae = eq
		af = es
		ag = er
		ek = et
		el = bN
		goto bs
	}
	if l6&1 == 0 {
		eA = bN
		goto br
	}
	eu = eq
	ev = es
	ew = er
	ex = bN
	goto bq
bd:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	eD = bQ + eC
	if uint32(eC) <= uint32(eD) {
		bR = eB
		goto q
	}
	ah = k + 4
	eE = dZ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE - 1
	if eF == 0 {
		goto bu
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ah)))
	eG = iY + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG == 0 {
		ah = ah + 4
		eE = eF
		goto bt
	}
	bR = eB
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + eD
	goto be
bu:
	bR = 1
	goto q
bf:
	ai = g
	aj = k
	ak = f
	eI = l6 & -2
	bS = eH
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	eK = *(*int32)(unsafe.Add(a, uint32(ak)))
	eL = eJ - eK
	*(*int32)(unsafe.Add(a, uint32(ai))) = eL - bS
	bT = 4
	eM = *(*int32)(unsafe.Add(a, uint32(aj+bT)))
	eN = *(*int32)(unsafe.Add(a, uint32(ak+bT)))
	eO = eM - eN
	eP = base.B2i32(uint32(eJ) < uint32(eK)) | base.B2i32(uint32(eL) < uint32(bS))
	*(*int32)(unsafe.Add(a, uint32(ai+bT))) = eO - eP
	bU = base.B2i32(uint32(eM) < uint32(eN)) | base.B2i32(uint32(eO) < uint32(eP))
	bV = 8
	eQ = ai + bV
	eR = ak + bV
	eS = aj + bV
	eT = eI - 2
	if eT != 0 {
		ai = eQ
		aj = eS
		ak = eR
		eI = eT
		bS = bU
		goto bv
	}
	if l6&1 == 0 {
		e0 = bU
		goto bh
	}
	eU = eQ
	eV = eS
	eW = eR
	bW = bU
	goto bg
bi:
	al = g + 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(al)))
	e3 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = e3
	if e3 == 0 {
		al = al + 4
		goto bw
	}
	goto bj
A:
	m.StepsLeft = b - 1
	Fn16533(m, e6)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto B
C:
	am = J
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e9 - 1
	if e9 == 0 {
		am = am + 4
		goto bx
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if i5 != 0 {
		an = 0
		goto i
	}
	bY = 1
	if l6 == 0 {
		an = bY
		goto i
	}
	fa = l6 << 2
	if fa == 0 {
		an = bY
		goto i
	}
	base.MemoryFill(m, J, int32(0), fa)
	an = bY
i:
	*(*int32)(unsafe.Add(a, uint32(bX))) = an
	goto D
E:
	bZ = l6 << 2
	ao = 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = ao << 2
	fc = l3 + fb
	K = *(*int32)(unsafe.Add(a, uint32(fc-4)))
	*(*int32)(unsafe.Add(a, uint32(l4+fb))) = K
	i6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.StepsLeft = b - 1
	Fn16584(m, K, i6, e8+(ao-c)*l8, l6)
	a = m.M
	b = m.StepsLeft
	b0 = K + bZ
	i7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if i7 != 0 {
		goto bz
	}
bA:
	fh = ao + 1
	if fh != c {
		ao = fh
		goto by
	}
	goto F
bz:
	ap = K
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd - 1
	if fd == 0 {
		ap = ap + 4
		goto bB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b0)))
	ff = 0
	if fe|base.B2i32(l6 == ff) != 0 {
		goto bC
	}
	if bZ != 0 {
		goto bD
	}
bE:
	fg = 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b0))) = fg
	goto bA
bC:
	fg = base.B2i32(fe == ff)
	goto bF
bD:
	base.MemoryFill(m, K, int32(0), bZ)
	goto bE
H:
	at = B
	au = B
	av = fs
	fu = l & -2
	fv = ft
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(av)))
	i8 = *(*int32)(unsafe.Add(a, uint32(au)))
	b7 = fw + i8
	fx = fv + b7
	*(*int32)(unsafe.Add(a, uint32(at))) = fx
	b8 = 4
	fy = *(*int32)(unsafe.Add(a, uint32(av+b8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(au+b8)))
	b9 = fy + i9
	fz = b9 + (base.B2i32(uint32(b7) < uint32(fw)) | base.B2i32(uint32(fx) < uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(at+b8))) = fz
	ca = base.B2i32(uint32(b9) < uint32(fy)) | base.B2i32(uint32(fz) < uint32(b9))
	cb = 8
	fA = at + cb
	fB = av + cb
	fC = au + cb
	fD = fu - 2
	if fD != 0 {
		at = fA
		au = fC
		av = fB
		fu = fD
		fv = ca
		goto bG
	}
	if l&1 == 0 {
		fK = ca
		goto J
	}
	fE = fA
	fF = fC
	fG = fB
	fH = ca
	goto I
K:
	fL = A
	goto L
N:
	ax = 1
	goto g
O:
	fQ = fP
	goto P
Q:
	fS = fR
	goto R
U:
	az = as
	f4 = fS
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = f4 - 1
	if f5 == 0 {
		f7 = -1
		goto W
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = f6 - 1
	if f6 == 0 {
		az = az + 4
		f4 = f5
		goto bH
	}
	goto V
Y:
	gr = l5 + s<<2
	aE = l1 << 1
	if aE <= s {
		goto bI
	}
	aG = gr - l1<<2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz - 1
	if gz == 0 {
		aG = aG + 4
		goto bJ
	}
	goto d
X:
	f8 = 2
	f9 = l5 + s<<(uint(f8)%32)
	ga = l1 << (uint(f8) % 32)
	aB = f9 - ga
	jd = *(*int32)(unsafe.Add(a, uint32(aB)))
	gb = jd + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	if gb != 0 {
		goto d
	}
	gc = 2
	gd = 1
	if l1 <= gd {
		goto bK
	}
	ge = l1
bL:
	aC = b1<<(uint(gc)%32) + l6<<(uint(gc)%32) - ga + l5 + 8
	gf = ge
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = gf - 1
	if gg != 0 {
		goto bN
	}
	gi = aB - 4
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj - 1
	if gj != 0 {
		goto r
	}
	gk = 0
	if gk < l1 {
		goto bO
	}
	gl = gk
bP:
	aD = aB
	gm = gl + 1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm - 1
	if gn == 0 {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = gp - 1
	if gp == 0 {
		aD = aD + 4
		gm = gn
		goto bQ
	}
r:
	gq = f9 - 4
	jf = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = jf - 1
	goto d
bK:
	ge = gd
	goto bL
bN:
	je = *(*int32)(unsafe.Add(a, uint32(aC)))
	gh = je + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gh
	if gh == 0 {
		aC = aC + 4
		gf = gg
		goto bM
	}
	goto d
bO:
	gl = l1
	goto bP
s:
	*(*int32)(unsafe.Add(a, uint32(ch))) = gA
	goto d
bI:
	ch = gr - aE<<2
	jg = *(*int32)(unsafe.Add(a, uint32(ch)))
	gs = jg + 1
	if gs != 0 {
		gA = gs
		goto s
	}
	gt = 2
	gu = 1
	if aE <= gu {
		goto bR
	}
	gv = aE
bS:
	aF = b1<<(uint(gt)%32) + l6<<(uint(gt)%32) - l1<<3 + l5 + 8
	gw = gv
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = gw - 1
	if gx == 0 {
		goto bU
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aF)))
	gy = jh + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy == 0 {
		aF = aF + 4
		gw = gx
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	goto d
bR:
	gv = gu
	goto bS
bU:
	gA = 1
	goto s
Z:
	gC = 2
	gD = C << (uint(gC) % 32)
	gE = l5 + gB<<(uint(gC)%32)
	gF = 0
	if C != 1 {
		goto bV
	}
	gQ = l0
	gR = l5
	gS = gE
	gT = gF
bW:
	gU = *(*int32)(unsafe.Add(a, uint32(gS)))
	jk = *(*int32)(unsafe.Add(a, uint32(gR)))
	cn = gU + jk
	gV = cn + gT
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gV
	gW = base.B2i32(uint32(cn) < uint32(gU)) | base.B2i32(uint32(gV) < uint32(cn))
bX:
	gX = *(*int32)(unsafe.Add(a, uint32(gD+l5)))
	gY = gW + gX
	*(*int32)(unsafe.Add(a, uint32(l0+gD))) = gY
	aK = l1 - C
	if uint32(gY) < uint32(gX) {
		goto bY
	}
	cv = 0
	if l0 == l5 {
		goto bZ
	}
	if aK < 2 {
		goto b0
	}
	hb = 3
	cw = 2
	hc = N<<(uint(cw)%32) + l6<<(uint(cw)%32) - l1<<(uint(hb)%32) + 8
	cx = l5 + hc
	hd = l6 + N - l1*hb + cw
	cy = l0 + hc
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = jn
	he = 4
	hf = hd + 1
	if hf != 0 {
		cx = cx + he
		hd = hf
		cy = cy + he
		goto b1
	}
	h = cv
	d = l1
	goto b
bV:
	aH = l0
	aI = l5
	aJ = gE
	gG = C & -2
	gH = gF
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ji = *(*int32)(unsafe.Add(a, uint32(aI)))
	ci = gI + ji
	gJ = gH + ci
	*(*int32)(unsafe.Add(a, uint32(aH))) = gJ
	cj = 4
	gK = *(*int32)(unsafe.Add(a, uint32(aJ+cj)))
	jj = *(*int32)(unsafe.Add(a, uint32(aI+cj)))
	ck = gK + jj
	gL = ck + (base.B2i32(uint32(ci) < uint32(gI)) | base.B2i32(uint32(gJ) < uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aH+cj))) = gL
	cl = base.B2i32(uint32(ck) < uint32(gK)) | base.B2i32(uint32(gL) < uint32(ck))
	cm = 8
	gM = aH + cm
	gN = aJ + cm
	gO = aI + cm
	gP = gG - 2
	if gP != 0 {
		aH = gM
		aI = gO
		aJ = gN
		gG = gP
		gH = cl
		goto b2
	}
	if C&1 == 0 {
		gW = cl
		goto bX
	}
	gQ = gM
	gR = gO
	gS = gN
	gT = cl
	goto bW
bY:
	gZ = 2
	g0 = 3
	g1 = l7*L<<(uint(gZ)%32) - l1<<(uint(g0)%32) + 8
	aL = l6 << (uint(gZ) % 32)
	aM = 1
	if aK <= aM {
		goto b3
	}
	g2 = aK
b4:
	co = 0
	cp = g1 + l5
	cq = l0 + g1
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM-g2 == co {
		goto b6
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aL+cp)))
	g3 = 1
	g4 = jl + g3
	*(*int32)(unsafe.Add(a, uint32(aL+cq))) = g4
	cr = co - g3
	g5 = 4
	g6 = cq + g5
	g7 = cp + g5
	if g4 == 0 {
		co = cr
		cp = g7
		cq = g6
		goto b5
	}
	cs = 0
	if l0 == l5 {
		goto b7
	}
	if aK <= 1-cr {
		goto b8
	}
	g8 = l6 + N - l1*g0 - cr + 2
	ct = aL + g7
	cu = aL + g6
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = jm
	g9 = 4
	ha = g8 + 1
	if ha != 0 {
		g8 = ha
		ct = ct + g9
		cu = cu + g9
		goto b9
	}
	h = cs
	d = l1
	goto b
b3:
	g2 = aM
	goto b4
b6:
	h = aM
	d = l1
	goto b
b7:
	h = cs
	d = l1
	goto b
b8:
	h = cs
	d = l1
	goto b
bZ:
	h = cv
	d = l1
	goto b
b0:
	h = cv
	d = l1
	goto b
aa:
	cF = l0
	cG = cA
	goto n
ab:
	hs = aN
	ht = l5
	aO = l0
	cD = cA
	goto ad
af:
	aR = l0
	aS = l0
	aT = hG
	hI = d & -2
	cH = hH
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	hK = *(*int32)(unsafe.Add(a, uint32(aT)))
	hL = hJ - hK
	*(*int32)(unsafe.Add(a, uint32(aR))) = hL - cH
	cI = 4
	hM = *(*int32)(unsafe.Add(a, uint32(aS+cI)))
	hN = *(*int32)(unsafe.Add(a, uint32(aT+cI)))
	hO = hM - hN
	hP = base.B2i32(uint32(hJ) < uint32(hK)) | base.B2i32(uint32(hL) < uint32(cH))
	*(*int32)(unsafe.Add(a, uint32(aR+cI))) = hO - hP
	cJ = base.B2i32(uint32(hM) < uint32(hN)) | base.B2i32(uint32(hO) < uint32(hP))
	cK = 8
	hQ = aR + cK
	hR = aT + cK
	hS = aS + cK
	hT = hI - 2
	if hT != 0 {
		aR = hQ
		aS = hS
		aT = hR
		hI = hT
		cH = cJ
		goto ca
	}
	if d&1 == 0 {
		h0 = cJ
		goto ah
	}
	hU = hQ
	hV = hS
	hW = hR
	cL = cJ
	goto ag
ai:
	h1 = d
	goto aj
al:
	aV = -1
	goto h
am:
	h9 = h8
	goto an
ap:
	m.StepsLeft = b
	return 1
}
func Fn16588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, b0, gV, gW, h, b1, gX, b2, b3, an, ao, ap, gY, b4, b5, b6 int32
	var b7, e, aq, b8, ar, b9, as, gZ, ca, cb, at, cc, au, av, cd, w int32
	var x, g0, aw, g1, ce, g2, cf, g3, cg, ch, ci, cj, ck, y, g4, cl int32
	var g5, cm, cn, z, A, B, co, cp, cq, g6, ax, cr, ay, cs, g7, az int32
	var ct, aA, aB, cu, cv, cw, cx, cy, cz, cA, cB, cC, g8, aC, cD, cE int32
	var cF, cG, C, g9, cH, c, d, aD, D, cI, E, F, G, cJ, cK, cL int32
	var ha, aE, cM, aF, cN, hb, aG, cO, aH, aI, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, hc, aJ, cY, cZ, c0, c1, aK, aL, aM, hd, c2, c3, c4 int32
	var c5, i, aN, aO, c6, aP, aQ, c7, he, c8, c9, aR, da, aS, db, aT int32
	var H, I, hf, aU, hg, dc, hh, dd, hi, de, df, J, dg, dh, K, hj int32
	var di, hk, dj, j, dk, dl, L, N, O, dm, aV, dn, do, dp, aW, dq int32
	var dr, ds, dt, aX, aY, du, dv, dw, dx, dy, dz, dA, aZ, dB, dC, dD int32
	var dE, a0, dF, dG, dH, a1, a2, a3, dI, dJ, dK, dL, f, a4, dM, dN int32
	var a5, dO, a6, hl, dP, dQ, a7, dR, a8, dS, a9, P, dT, Q, hm, dU int32
	var dV, hn, ba, ho, hp, dW, dX, dY, dZ, d0, R, hq, d1, hr, hs, k int32
	var bb, ht, d2, bc, bd, d3, d4, hu, d5, d6, be, d7, d8, d9, ea, eb int32
	var ec, bf, hv, hw, hx, ed, l, ee, hy, ef, eg, bg, bh, bi, eh, ei int32
	var ej, ek, g, bj, el, bk, em, bl, hz, en, eo, bm, ep, bn, bo, eq int32
	var S, T, hA, bp, hB, er, hC, es, hD, et, eu, ev, ew, ex, U, hE int32
	var ey, hF, o, bq, hG, ez, hH, eA, hI, eB, hJ, eC, hK, eD, hL, p int32
	var hM, br, eE, hN, hO, eF, hP, eG, hQ, hR, eH, eI, eJ, V, W, X int32
	var eK, bs, eL, eM, eN, bt, eO, eP, eQ, eR, bu, bv, eS, eT, eU, eV int32
	var eW, eX, eY, bw, eZ, e0, e1, e2, e3, e4, Y, hS, e5, e6, bx, hT int32
	var e7, Z, aa, ab, e8, e9, fa, hU, by, fb, bz, fc, hV, bA, fd, bB int32
	var bC, fe, ff, fg, fh, fi, fj, fk, fl, fm, hW, bD, fn, fo, fp, n int32
	var t, bE, ac, fq, bF, fr, fs, ft, fu, fv, bG, fw, fx, fy, fz, fA int32
	var fB, bH, fC, bI, fD, q, r, fE, fF, fG, fH, bJ, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, bK, bL, u, fQ, hX, fR, fS, fT, fU, ad, hY, fV int32
	var s, bM, fW, ae, af, ag, fX, bN, fY, fZ, f0, bO, f1, f2, f3, f4 int32
	var bP, bQ, f5, f6, f7, f8, f9, ga, gb, bR, gc, gd, ge, bS, hZ, gf int32
	var gg, gh, v, bT, gi, gj, gk, gl, ah, gm, gn, gp, gq, gr, gs, gt int32
	var gu, ai, gv, gw, gx, h0, gy, aj, ak, al, gz, bU, gA, gB, gC, bV int32
	var gD, gE, gF, gG, bW, bX, gH, gI, gJ, gK, gL, gM, gN, bY, gO, gP int32
	var gQ, gR, gS, gT, am, gU int32
	bZ = 0
	if base.B2i32(l1&1 == bZ)&base.B2i32(16 <= l1) == bZ {
		goto p
	}
	c = int32(uint32(l1) >> 1)
	if c < l3 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn16588(m, l0, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	k = l2
	bb = l3
r:
	if uint32(l1) < 599 {
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, _consts[58]))
	d2 = ht
	bc = 23096276
	bd = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < d2 {
		d6 = 4
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	d4 = bc + 4
	if d3 != 0 {
		d2 = d3
		bc = d4
		bd = bd + 1
		goto s
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d4-8)))
	if c < hu<<2 {
		goto u
	}
	d5 = 6
v:
	d6 = d5
t:
	be = d6 + bd
	d7 = int32(int64(int32(-1)<<(uint(be)%32)) ^ int64(int32(-1)))
	if c&d7 != 0 {
		goto w
	}
	bf = be
x:
	if bf < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	hv = Fn16581(m, l4, c, k, bb, k, bb, bf)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4+c<<2))) = hv
f:
	e6 = c << 2
	bx = l4 + e6
	hT = *(*int32)(unsafe.Add(a, uint32(bx)))
	e7 = 0
	if c != 1 {
		goto y
	}
	fi = l0
	fj = l0
	fk = l4
	fl = e7
z:
	fm = *(*int32)(unsafe.Add(a, uint32(fk)))
	hW = *(*int32)(unsafe.Add(a, uint32(fj)))
	bD = fm + hW
	fn = bD + fl
	*(*int32)(unsafe.Add(a, uint32(fi))) = fn
	fo = base.B2i32(uint32(bD) < uint32(fm)) | base.B2i32(uint32(fn) < uint32(bD))
A:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 1
	t = 31
	bE = int32(uint32(fp) >> (uint(n) % 32))
	ac = c - n
	if ac == 0 {
		bK = l0
		bL = bE
		goto i
	}
	fq = ac & 3
	if fq != 0 {
		goto B
	}
	bH = l0
	fC = l0
	bI = bE
	fD = ac
C:
	if uint32(c-2) < 3 {
		bK = bH
		bL = bI
		goto i
	}
	q = bH
	r = fC + 16
	fE = bI
	fF = fD
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 12
	fH = *(*int32)(unsafe.Add(a, uint32(r-fG)))
	*(*int32)(unsafe.Add(a, uint32(q))) = fH<<(uint(t)%32) + fE
	bJ = 4
	fI = 8
	fJ = *(*int32)(unsafe.Add(a, uint32(r-fI)))
	*(*int32)(unsafe.Add(a, uint32(q+bJ))) = fJ<<(uint(t)%32) | int32(uint32(fH)>>(uint(n)%32))
	fK = *(*int32)(unsafe.Add(a, uint32(r-bJ)))
	*(*int32)(unsafe.Add(a, uint32(q+fI))) = fK<<(uint(t)%32) | int32(uint32(fJ)>>(uint(n)%32))
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q+fG))) = fL<<(uint(t)%32) | int32(uint32(fK)>>(uint(n)%32))
	fM = 16
	fN = q + fM
	fO = int32(uint32(fL) >> (uint(n) % 32))
	fP = fF - bJ
	if fP != 0 {
		q = fN
		r = r + fM
		fE = fO
		fF = fP
		goto D
	}
	bK = fN
	bL = fO
i:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	u = l0 + e6
	fQ = u - 4
	hX = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = 1
	fS = fo + hT + fp&fR
	*(*int32)(unsafe.Add(a, uint32(fQ))) = hX | fS<<31
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = fT + int32(uint32(fS)>>(uint(fR)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fU
	if uint32(fU) < uint32(fT) {
		goto E
	}
F:
	s = l3 << 1
	if s < l1 {
		goto G
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	gy = 0
	if c != 1 {
		goto H
	}
	gL = u
	gM = l0
	gN = l4
	bY = gy
I:
	gO = *(*int32)(unsafe.Add(a, uint32(gM)))
	gP = *(*int32)(unsafe.Add(a, uint32(gN)))
	gQ = gO - gP
	*(*int32)(unsafe.Add(a, uint32(gL))) = gQ - bY
	gR = base.B2i32(uint32(gO) < uint32(gP)) | base.B2i32(uint32(gQ) < uint32(bY))
J:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	gT = h0 + gR
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS - gT
	if uint32(gT) <= uint32(gS) {
		goto b
	}
	am = l0 + 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = gU - 1
	if gU == 0 {
		am = am + 4
		goto K
	}
b:
	m.StepsLeft = b
	return
p:
	if l3 < l1 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn16593(m, l4, l2, l1)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cm = l4 + l1<<2
	cn = 0
	if l1 != 1 {
		goto M
	}
	cy = l0
	cz = l4
	cA = cm
	cB = cn
N:
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	aC = cC + g8
	cD = aC + cB
	*(*int32)(unsafe.Add(a, uint32(cy))) = cD
	cE = base.B2i32(uint32(aC) < uint32(cC)) | base.B2i32(uint32(cD) < uint32(aC))
O:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = cE + cF
	*(*int32)(unsafe.Add(a, uint32(l0))) = cG
	if uint32(cF) <= uint32(cG) {
		goto b
	}
	C = l0 + 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	cH = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH == 0 {
		C = C + 4
		goto P
	}
	goto b
L:
	b0 = l3 << 1
	if b0 <= l1 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn16593(m, l4, l2, l3)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	h = b0 - l1
	b1 = 0
	if h == b1 {
		e = b1
		goto j
	}
	m.StepsLeft = b - 1
	gX = Fn16528(m, l0, l4, l4+l1<<2, h)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto R
	}
	if l1 < h {
		goto S
	}
	b2 = l1
T:
	b3 = h << 2
	an = l0 + b3
	ao = h
	ap = l4 + b3
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == b2 {
		ci = 1
		goto V
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	b4 = 1
	b5 = gY + b4
	*(*int32)(unsafe.Add(a, uint32(an))) = b5
	b6 = 4
	b7 = ao + b4
	if b5 == 0 {
		an = an + b6
		ao = b7
		ap = ap + b6
		goto U
	}
	e = b7
j:
	if base.B2i32(l0 == l4)|base.B2i32(l1 <= e) != 0 {
		goto k
	}
	aq = (l1 - e) & 3
	if aq != 0 {
		goto W
	}
	at = e
X:
	if 4294967292 < uint32(e-l1) {
		goto k
	}
	cc = at << 2
	au = l0
	av = l4
	cd = l1 - at
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = au + cc
	x = av + cc
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	aw = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	*(*int32)(unsafe.Add(a, uint32(w+aw))) = g1
	ce = 8
	g2 = *(*int32)(unsafe.Add(a, uint32(x+ce)))
	*(*int32)(unsafe.Add(a, uint32(w+ce))) = g2
	cf = 12
	g3 = *(*int32)(unsafe.Add(a, uint32(x+cf)))
	*(*int32)(unsafe.Add(a, uint32(w+cf))) = g3
	cg = 16
	ch = cd - aw
	if ch != 0 {
		au = au + cg
		av = av + cg
		cd = ch
		goto Y
	}
k:
	ci = 0
V:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = ci + cj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	if uint32(cj) <= uint32(ck) {
		goto b
	}
	y = l0 + 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	cl = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl == 0 {
		y = y + 4
		goto Z
	}
	goto b
Q:
	m.StepsLeft = b - 1
	Fn16593(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
R:
	e = h
	goto j
S:
	b2 = h
	goto T
W:
	b8 = e << 2
	ar = l4 + b8
	b9 = aq
	as = l0 + b8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = gZ
	ca = 4
	cb = b9 - 1
	if cb != 0 {
		ar = ar + ca
		b9 = cb
		as = as + ca
		goto aa
	}
	at = aq + e
	goto X
M:
	z = l0
	A = l4
	B = cm
	co = l1 & -2
	cp = cn
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	g6 = *(*int32)(unsafe.Add(a, uint32(A)))
	ax = cq + g6
	cr = cp + ax
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	ay = 4
	cs = *(*int32)(unsafe.Add(a, uint32(B+ay)))
	g7 = *(*int32)(unsafe.Add(a, uint32(A+ay)))
	az = cs + g7
	ct = az + (base.B2i32(uint32(ax) < uint32(cq)) | base.B2i32(uint32(cr) < uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(z+ay))) = ct
	aA = base.B2i32(uint32(az) < uint32(cs)) | base.B2i32(uint32(ct) < uint32(az))
	aB = 8
	cu = z + aB
	cv = B + aB
	cw = A + aB
	cx = co - 2
	if cx != 0 {
		z = cu
		A = cw
		B = cv
		co = cx
		cp = aA
		goto ab
	}
	if l1&1 == 0 {
		cE = aA
		goto O
	}
	cy = cu
	cz = cw
	cA = cv
	cB = aA
	goto N
q:
	d = l3 - c
	aD = c << 2
	D = l2 + aD
	cI = 0
	if d != 1 {
		goto ac
	}
	cT = l4
	cU = l2
	cV = D
	cW = cI
ad:
	cX = *(*int32)(unsafe.Add(a, uint32(cV)))
	hc = *(*int32)(unsafe.Add(a, uint32(cU)))
	aJ = cX + hc
	cY = aJ + cW
	*(*int32)(unsafe.Add(a, uint32(cT))) = cY
	cZ = base.B2i32(uint32(aJ) < uint32(cX)) | base.B2i32(uint32(cY) < uint32(aJ))
ae:
	if cZ != 0 {
		goto af
	}
	i = d
ag:
	aN = 0
	if base.B2i32(l2 == l4)|base.B2i32(c <= i) != 0 {
		J = aN
		goto g
	}
	aO = (c - i) & 3
	if aO != 0 {
		goto ah
	}
	aR = i
ai:
	if 4294967292 < uint32(i-c) {
		J = aN
		goto g
	}
	da = aR << 2
	aS = l2
	db = c - aR
	aT = l4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = da + aT
	I = aS + da
	hf = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = hf
	aU = 4
	hg = *(*int32)(unsafe.Add(a, uint32(I+aU)))
	*(*int32)(unsafe.Add(a, uint32(H+aU))) = hg
	dc = 8
	hh = *(*int32)(unsafe.Add(a, uint32(I+dc)))
	*(*int32)(unsafe.Add(a, uint32(H+dc))) = hh
	dd = 12
	hi = *(*int32)(unsafe.Add(a, uint32(I+dd)))
	*(*int32)(unsafe.Add(a, uint32(H+dd))) = hi
	de = 16
	df = db - aU
	if df != 0 {
		aS = aS + de
		db = df
		aT = aT + de
		goto aj
	}
	J = aN
g:
	dg = *(*int32)(unsafe.Add(a, uint32(l4)))
	dh = dg + J
	*(*int32)(unsafe.Add(a, uint32(l4))) = dh
	if uint32(dh) < uint32(dg) {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn16588(m, l0, c, l4, c, l4+aD)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dj = l4 + l1<<2
	j = dj + 8
	dk = 0
	if d == dk {
		f = dk
		goto l
	}
	dl = 0
	if d != 1 {
		goto am
	}
	dy = j
	dz = l2
	dA = D
	aZ = dl
an:
	dB = *(*int32)(unsafe.Add(a, uint32(dz)))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)))
	dD = dB - dC
	*(*int32)(unsafe.Add(a, uint32(dy))) = dD - aZ
	dE = base.B2i32(uint32(dB) < uint32(dC)) | base.B2i32(uint32(dD) < uint32(aZ))
ao:
	if dE == 0 {
		goto ap
	}
	a0 = 2
	dF = l3 << (uint(a0) % 32)
	dG = c << (uint(a0) % 32)
	if c < d {
		goto aq
	}
	dH = c
ar:
	a1 = l2 + (dF - dG)
	a2 = d
	a3 = dF + l1<<(uint(a0)%32) - dG + l4 + 8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == dH {
		dX = 1
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dI - dJ
	dK = 4
	dL = a2 + dJ
	if dI == 0 {
		a1 = a1 + dK
		a2 = dL
		a3 = a3 + dK
		goto as
	}
	f = dL
l:
	if base.B2i32(l2 == j)|base.B2i32(c <= f) != 0 {
		goto m
	}
	a4 = (c - f) & 3
	if a4 != 0 {
		goto au
	}
	a7 = f
av:
	if 4294967292 < uint32(f-c) {
		goto m
	}
	dR = a7 << 2
	a8 = l2
	dS = c - a7
	a9 = dj
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = dR + a9
	dT = 8
	Q = a8 + dR
	hm = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P+dT))) = hm
	dU = 12
	dV = 4
	hn = *(*int32)(unsafe.Add(a, uint32(Q+dV)))
	*(*int32)(unsafe.Add(a, uint32(P+dU))) = hn
	ba = 16
	ho = *(*int32)(unsafe.Add(a, uint32(Q+dT)))
	*(*int32)(unsafe.Add(a, uint32(P+ba))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(Q+dU)))
	*(*int32)(unsafe.Add(a, uint32(P+20))) = hp
	dW = dS - dV
	if dW != 0 {
		a8 = a8 + ba
		dS = dW
		a9 = a9 + ba
		goto aw
	}
m:
	dX = 0
at:
	dY = j + c<<2
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	d0 = dZ + dX
	*(*int32)(unsafe.Add(a, uint32(j))) = d0
	if uint32(d0) < uint32(dZ) {
		goto ax
	}
ay:
	hr = *(*int32)(unsafe.Add(a, uint32(dY)))
	k = j
	bb = hr + c
	goto r
ac:
	E = l4
	F = l2
	G = D
	cJ = d & -2
	cK = cI
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	ha = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = cL + ha
	cM = cK + aE
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	aF = 4
	cN = *(*int32)(unsafe.Add(a, uint32(G+aF)))
	hb = *(*int32)(unsafe.Add(a, uint32(F+aF)))
	aG = cN + hb
	cO = aG + (base.B2i32(uint32(aE) < uint32(cL)) | base.B2i32(uint32(cM) < uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(E+aF))) = cO
	aH = base.B2i32(uint32(aG) < uint32(cN)) | base.B2i32(uint32(cO) < uint32(aG))
	aI = 8
	cP = E + aI
	cQ = G + aI
	cR = F + aI
	cS = cJ - 2
	if cS != 0 {
		E = cP
		F = cR
		G = cQ
		cJ = cS
		cK = aH
		goto az
	}
	if d&1 == 0 {
		cZ = aH
		goto ae
	}
	cT = cP
	cU = cR
	cV = cQ
	cW = aH
	goto ad
af:
	c0 = l3<<2 - aD
	if c < d {
		goto aA
	}
	c1 = c
aB:
	aK = d
	aL = l2 + c0
	aM = l4 + c0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == c1 {
		J = 1
		goto g
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aL)))
	c2 = 1
	c3 = hd + c2
	*(*int32)(unsafe.Add(a, uint32(aM))) = c3
	c4 = 4
	c5 = aK + c2
	if c3 == 0 {
		aK = c5
		aL = aL + c4
		aM = aM + c4
		goto aC
	}
	i = c5
	goto ag
aA:
	c1 = d
	goto aB
ah:
	c6 = i << 2
	aP = l4 + c6
	aQ = l2 + c6
	c7 = aO
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = he
	c8 = 4
	c9 = c7 - 1
	if c9 != 0 {
		aP = aP + c8
		aQ = aQ + c8
		c7 = c9
		goto aD
	}
	aR = i + aO
	goto ai
ak:
	K = l4 + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(K)))
	di = hj + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = di
	if di == 0 {
		K = K + 4
		goto aE
	}
	goto al
am:
	L = j
	N = l2
	O = D
	dm = d & -2
	aV = dl
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	dp = dn - do
	*(*int32)(unsafe.Add(a, uint32(L))) = dp - aV
	aW = 4
	dq = *(*int32)(unsafe.Add(a, uint32(N+aW)))
	dr = *(*int32)(unsafe.Add(a, uint32(O+aW)))
	ds = dq - dr
	dt = base.B2i32(uint32(dn) < uint32(do)) | base.B2i32(uint32(dp) < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(L+aW))) = ds - dt
	aX = base.B2i32(uint32(dq) < uint32(dr)) | base.B2i32(uint32(ds) < uint32(dt))
	aY = 8
	du = L + aY
	dv = O + aY
	dw = N + aY
	dx = dm - 2
	if dx != 0 {
		L = du
		N = dw
		O = dv
		dm = dx
		aV = aX
		goto aF
	}
	if d&1 == 0 {
		dE = aX
		goto ao
	}
	dy = du
	dz = dw
	dA = dv
	aZ = aX
	goto an
ap:
	f = d
	goto l
aq:
	dH = d
	goto ar
au:
	dM = 2
	dN = f << (uint(dM) % 32)
	a5 = dN + l1<<(uint(dM)%32) + l4 + 8
	dO = a4
	a6 = l2 + dN
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hl
	dP = 4
	dQ = dO - 1
	if dQ != 0 {
		a5 = a5 + dP
		dO = dQ
		a6 = a6 + dP
		goto aG
	}
	a7 = f + a4
	goto av
ax:
	R = l1<<2 + l4 + 12
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = hq + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 == 0 {
		R = R + 4
		goto aH
	}
	goto ay
h:
	if l2 == k {
		goto aI
	}
	hF = m.G0
	o = hF - 16
	m.G0 = o
	bq = c << 2
	hG = *(*int32)(unsafe.Add(a, uint32(k+bq)))
	if hG != 0 {
		goto aJ
	}
	if uint32(c) < 25 {
		goto d
	}
	ez = 3
	hH = base.I32_rem_u_s(c, ez)
	if hH == 0 {
		p = ez
		goto e
	}
	if uint32(c) < 51 {
		goto d
	}
	eA = 5
	hI = base.I32_rem_u_s(c, eA)
	if hI == 0 {
		p = eA
		goto e
	}
	eB = 7
	hJ = base.I32_rem_u_s(c, eB)
	if hJ == 0 {
		p = eB
		goto e
	}
	if uint32(c) < 128 {
		goto d
	}
	eC = 13
	hK = base.I32_rem_u_s(c, eC)
	if hK == 0 {
		p = eC
		goto e
	}
	eD = 17
	hL = base.I32_rem_u_s(c, eD)
	if hL|base.B2i32(uint32(c) < 256) != 0 {
		goto d
	}
	p = eD
e:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	hM = base.I32_div_u_s(c, p)
	br = c * 12
	if uint32(br) <= 32512 {
		goto aK
	}
	m.StepsLeft = b - 1
	hN = Fn16532(m, o+12, br)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	eF = hN
aL:
	m.StepsLeft = b - 1
	Fn16578(m, l4, k, hM, p, eF)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eG == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16533(m, eG)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
c:
	m.G0 = o + 16
	goto f
u:
	d5 = 5
	goto v
w:
	d8 = be
	d9 = d7
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 1
	eb = d8 - ea
	ec = int32(uint32(d9) >> (uint(ea) % 32))
	if ec&c != 0 {
		d8 = eb
		d9 = ec
		goto aM
	}
	bf = eb
	goto x
aI:
	m.StepsLeft = b - 1
	Fn16593(m, l4, l2, l3)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ed = l4 + c<<2
	l = l3<<1 - c
	ee = 0
	if l == ee {
		g = ee
		goto n
	}
	m.StepsLeft = b - 1
	hy = Fn16527(m, l4, l4, ed, l)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto aN
	}
	if c < l {
		goto aO
	}
	ef = c
aP:
	eg = l4 + l<<2
	bg = eg
	bh = l
	bi = eg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == ef {
		ev = 1
		goto aR
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bi)))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eh - ei
	ej = 4
	ek = bh + ei
	if eh == 0 {
		bg = bg + ej
		bh = ek
		bi = bi + ej
		goto aQ
	}
	g = ek
n:
	if base.B2i32(l4 == l4)|base.B2i32(c <= g) != 0 {
		goto o
	}
	bj = (c - g) & 3
	if bj != 0 {
		goto aS
	}
	bm = g
aT:
	if 4294967292 < uint32(g-c) {
		goto o
	}
	ep = bm << 2
	bn = l4
	bo = l4
	eq = c - bm
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bn + ep
	T = bo + ep
	hA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = hA
	bp = 4
	hB = *(*int32)(unsafe.Add(a, uint32(T+bp)))
	*(*int32)(unsafe.Add(a, uint32(S+bp))) = hB
	er = 8
	hC = *(*int32)(unsafe.Add(a, uint32(T+er)))
	*(*int32)(unsafe.Add(a, uint32(S+er))) = hC
	es = 12
	hD = *(*int32)(unsafe.Add(a, uint32(T+es)))
	*(*int32)(unsafe.Add(a, uint32(S+es))) = hD
	et = 16
	eu = eq - bp
	if eu != 0 {
		bn = bn + et
		bo = bo + et
		eq = eu
		goto aU
	}
o:
	ev = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	ex = ev + ew
	*(*int32)(unsafe.Add(a, uint32(l4))) = ex
	if uint32(ew) <= uint32(ex) {
		goto f
	}
	U = l4 + 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(U)))
	ey = hE + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey == 0 {
		U = U + 4
		goto aV
	}
	goto f
aN:
	g = l
	goto n
aO:
	ef = l
	goto aP
aS:
	el = l4 + g<<2
	bk = el
	em = bj
	bl = el
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = hz
	en = 4
	eo = em - 1
	if eo != 0 {
		bk = bk + en
		em = eo
		bl = bl + en
		goto aW
	}
	bm = bj + g
	goto aT
aJ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	if bq == 0 {
		goto c
	}
	base.MemoryFill(m, l4+4, int32(0), bq)
	goto c
d:
	m.StepsLeft = b - 1
	Fn16593(m, l4, k, c)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	eH = c << 2
	eI = l4 + eH
	eJ = 0
	if c != 1 {
		goto aX
	}
	eW = l4
	eX = l4
	eY = eI
	bw = eJ
aY:
	eZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eY)))
	e1 = eZ - e0
	*(*int32)(unsafe.Add(a, uint32(eW))) = e1 - bw
	e2 = base.B2i32(uint32(eZ) < uint32(e0)) | base.B2i32(uint32(e1) < uint32(bw))
aZ:
	*(*int32)(unsafe.Add(a, uint32(eH+l4))) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	e4 = e2 + e3
	*(*int32)(unsafe.Add(a, uint32(l4))) = e4
	if uint32(e3) <= uint32(e4) {
		goto c
	}
	Y = l4 + 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Y)))
	e5 = hS + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 == 0 {
		Y = Y + 4
		goto a0
	}
	goto c
aK:
	eE = o - (br+15)&-16
	m.G0 = eE
	eF = eE
	goto aL
aX:
	V = l4
	W = l4
	X = eI
	eK = c & -2
	bs = eJ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	eM = *(*int32)(unsafe.Add(a, uint32(X)))
	eN = eL - eM
	*(*int32)(unsafe.Add(a, uint32(V))) = eN - bs
	bt = 4
	eO = *(*int32)(unsafe.Add(a, uint32(W+bt)))
	eP = *(*int32)(unsafe.Add(a, uint32(X+bt)))
	eQ = eO - eP
	eR = base.B2i32(uint32(eL) < uint32(eM)) | base.B2i32(uint32(eN) < uint32(bs))
	*(*int32)(unsafe.Add(a, uint32(V+bt))) = eQ - eR
	bu = base.B2i32(uint32(eO) < uint32(eP)) | base.B2i32(uint32(eQ) < uint32(eR))
	bv = 8
	eS = V + bv
	eT = X + bv
	eU = W + bv
	eV = eK - 2
	if eV != 0 {
		V = eS
		W = eU
		X = eT
		eK = eV
		bs = bu
		goto a1
	}
	if c&1 == 0 {
		e2 = bu
		goto aZ
	}
	eW = eS
	eX = eU
	eY = eT
	bw = bu
	goto aY
y:
	Z = l0
	aa = l0
	ab = l4
	e8 = c & -2
	e9 = e7
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	hU = *(*int32)(unsafe.Add(a, uint32(aa)))
	by = fa + hU
	fb = e9 + by
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	bz = 4
	fc = *(*int32)(unsafe.Add(a, uint32(ab+bz)))
	hV = *(*int32)(unsafe.Add(a, uint32(aa+bz)))
	bA = fc + hV
	fd = bA + (base.B2i32(uint32(by) < uint32(fa)) | base.B2i32(uint32(fb) < uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Z+bz))) = fd
	bB = base.B2i32(uint32(bA) < uint32(fc)) | base.B2i32(uint32(fd) < uint32(bA))
	bC = 8
	fe = Z + bC
	ff = ab + bC
	fg = aa + bC
	fh = e8 - 2
	if fh != 0 {
		Z = fe
		aa = fg
		ab = ff
		e8 = fh
		e9 = bB
		goto a2
	}
	if c&1 == 0 {
		fo = bB
		goto A
	}
	fi = fe
	fj = fg
	fk = ff
	fl = bB
	goto z
B:
	bF = l0
	fr = l0
	fs = fq
	ft = bE
	fu = ac
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 4
	bG = fr + fv
	fw = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ft + fw<<(uint(t)%32)
	fx = 1
	fy = fu - fx
	fz = bF + fv
	fA = int32(uint32(fw) >> (uint(n) % 32))
	fB = fs - fx
	if fB != 0 {
		bF = fz
		fr = bG
		fs = fB
		ft = fA
		fu = fy
		goto a3
	}
	bH = fz
	fC = bG
	bI = fA
	fD = fy
	goto C
E:
	ad = l0 + 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	fV = hY + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fV
	if fV == 0 {
		ad = ad + 4
		goto a4
	}
	goto F
G:
	bM = s - c
	fW = 0
	if bM != 1 {
		goto a5
	}
	f9 = u
	ga = l0
	gb = l4
	bR = fW
a6:
	gc = *(*int32)(unsafe.Add(a, uint32(ga)))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)))
	ge = gc - gd
	*(*int32)(unsafe.Add(a, uint32(f9))) = ge - bR
	bS = base.B2i32(uint32(gc) < uint32(gd)) | base.B2i32(uint32(ge) < uint32(bR))
a7:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	gf = 2
	gg = s << (uint(gf) % 32)
	gh = c << (uint(gf) % 32)
	v = l4 + gg - gh
	bT = l1 - s
	m.StepsLeft = b - 1
	gi = Fn16527(m, v, l0+gg-gh, v, bT)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = gj - bS
	if uint32(gj) < uint32(bS) {
		goto a8
	}
a9:
	gq = gi
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = gq + hZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = gr - gs
	if uint32(gs) <= uint32(gr) {
		goto b
	}
	gt = 1
	if s <= gt {
		goto bb
	}
	gu = s
bc:
	ai = l0 + 4
	gv = gu
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = gv - 1
	if gw == 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = gx - 1
	if gx == 0 {
		ai = ai + 4
		gv = gw
		goto bd
	}
	goto b
a5:
	ae = u
	af = l0
	ag = l4
	fX = bM & -2
	bN = fW
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(af)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	f0 = fY - fZ
	*(*int32)(unsafe.Add(a, uint32(ae))) = f0 - bN
	bO = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(af+bO)))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag+bO)))
	f3 = f1 - f2
	f4 = base.B2i32(uint32(fY) < uint32(fZ)) | base.B2i32(uint32(f0) < uint32(bN))
	*(*int32)(unsafe.Add(a, uint32(ae+bO))) = f3 - f4
	bP = base.B2i32(uint32(f1) < uint32(f2)) | base.B2i32(uint32(f3) < uint32(f4))
	bQ = 8
	f5 = ae + bQ
	f6 = ag + bQ
	f7 = af + bQ
	f8 = fX - 2
	if f8 != 0 {
		ae = f5
		af = f7
		ag = f6
		fX = f8
		bN = bP
		goto be
	}
	if bM&1 == 0 {
		bS = bP
		goto a7
	}
	f9 = f5
	ga = f7
	gb = f6
	bR = bP
	goto a6
a8:
	gk = 1
	if bT <= gk {
		goto bf
	}
	gl = bT
bg:
	ah = v + 4
	gm = gl
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm - 1
	if gn == 0 {
		goto bi
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = gp - 1
	if gp == 0 {
		ah = ah + 4
		gm = gn
		goto bh
	}
	goto a9
bf:
	gl = gk
	goto bg
bi:
	gq = gi + 1
	goto ba
bb:
	gu = gt
	goto bc
H:
	aj = u
	ak = l0
	al = l4
	gz = c & -2
	bU = gy
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ak)))
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	gC = gA - gB
	*(*int32)(unsafe.Add(a, uint32(aj))) = gC - bU
	bV = 4
	gD = *(*int32)(unsafe.Add(a, uint32(ak+bV)))
	gE = *(*int32)(unsafe.Add(a, uint32(al+bV)))
	gF = gD - gE
	gG = base.B2i32(uint32(gA) < uint32(gB)) | base.B2i32(uint32(gC) < uint32(bU))
	*(*int32)(unsafe.Add(a, uint32(aj+bV))) = gF - gG
	bW = base.B2i32(uint32(gD) < uint32(gE)) | base.B2i32(uint32(gF) < uint32(gG))
	bX = 8
	gH = aj + bX
	gI = al + bX
	gJ = ak + bX
	gK = gz - 2
	if gK != 0 {
		aj = gH
		ak = gJ
		al = gI
		gz = gK
		bU = bW
		goto bj
	}
	if c&1 == 0 {
		gR = bW
		goto J
	}
	gL = gH
	gM = gJ
	gN = gI
	bY = bW
	goto I
}
func Fn16590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, c6, jV, jW, jX, jY, l, c7, jZ, c8, c9, aK, aL, aM, j0, da int32
	var db, dc, dd, h, aN, de, aO, df, aP, j1, dg, dh, aQ, di, aR, aS int32
	var dj, F, G, j2, aT, j3, dk, j4, dl, j5, dm, dn, do, dp, dq, H int32
	var j6, dr, j7, ds, dt, I, J, K, du, dv, dw, j8, aU, dx, aV, dy int32
	var j9, aW, dz, aX, aY, dA, dB, dC, dD, dE, dF, dG, dH, dI, ka, aZ int32
	var dJ, dK, dL, dM, L, kb, dN, c, d, dO, N, dP, O, P, Q, dQ int32
	var dR, dS, kc, a0, dT, a1, dU, kd, a2, dV, a3, a4, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, ke, a5, d5, d6, d7, d8, a6, a7, a8, kf, d9 int32
	var ea, eb, ec, n, a9, ba, ed, bb, bc, ee, kg, ef, eg, bd, eh, be int32
	var ei, bf, R, S, kh, bg, ki, ej, kj, ek, kk, el, em, T, en, eo int32
	var U, kl, ep, eq, i, km, er, o, es, V, W, X, et, eu, ev, kn int32
	var bh, ew, bi, ex, ko, bj, ey, bk, bl, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, kp, bm, eI, eJ, eK, eL, eM, bn, bo, bp, kq, eN, eO, eP int32
	var eQ, p, bq, br, eR, eS, bs, bt, eT, kr, eU, eV, bu, eW, eX, v int32
	var eY, w, ks, bv, kt, eZ, ku, e0, kv, e1, e2, Y, e3, e4, Z, kw int32
	var e5, e6, e7, e8, kx, e9, f, fa, fb, aa, ab, ac, fc, bw, fd, fe int32
	var ff, bx, fg, fh, fi, fj, by, bz, fk, fl, fm, fn, fo, fp, fq, bA int32
	var fr, fs, ft, fu, bB, fv, fw, fx, bC, bD, bE, fy, fz, fA, fB, j int32
	var bF, fC, fD, bG, bH, fE, ky, fF, fG, bI, fH, bJ, fI, bK, ad, fJ int32
	var ae, kz, fK, fL, kA, bL, kB, kC, fM, fN, bM, fO, fP, af, kD, fQ int32
	var kE, fR, q, fS, fT, r, fU, ag, ah, ai, fV, bN, fW, fX, fY, bO int32
	var fZ, f0, f1, f2, bP, bQ, f3, f4, f5, f6, f7, f8, f9, bR, ga, gb int32
	var gc, gd, ge, bS, bT, bU, gf, gg, gh, gi, s, bV, bW, bX, gj, gk int32
	var bY, bZ, kF, gl, gm, b0, b1, gn, b2, b3, gp, aj, gq, ak, kG, b4 int32
	var gr, kH, kI, kJ, gs, al, gt, gu, gv, am, kK, gw, kL, kM, gx, gy int32
	var g, e, an, ao, kN, gz, b5, b6, gA, gB, kO, gC, gD, b7, gE, gF int32
	var gG, gH, gI, gJ, b8, kP, kQ, kR, kS, gK, gL, t, gM, kT, gN, gO int32
	var b9, ca, cb, gP, gQ, gR, gS, k, cc, gT, cd, gU, ce, kU, gV, gW int32
	var cf, gX, cg, ch, gY, ap, aq, kV, ci, kW, gZ, kX, g0, kY, g1, g2 int32
	var g3, g4, g5, ar, kZ, g6, k0, x, g7, g8, g9, ha, cj, hb, ck, hc int32
	var hd, he, hf, cl, hg, cm, hh, hi, hj, hk, cn, hl, hm, co, hn, cp int32
	var ho, cq, hp, hq, hr, hs, cr, ht, cs, hu, hv, hw, hx, ct, hy, hz int32
	var cu, hA, k1, hB, k2, hC, k3, hD, k4, hE, k5, y, k6, cv, hF, k7 int32
	var k8, hG, k9, hH, la, lb, hI, hJ, as, at, au, hK, cw, hL, hM, hN int32
	var cx, hO, hP, hQ, hR, cy, cz, hS, hT, hU, hV, hW, hX, hY, cA, hZ int32
	var h0, h1, h2, cB, h3, h4, av, lc, h5, h6, cC, ld, h7, aw, ax, ay int32
	var h8, h9, ia, le, cD, ib, cE, ic, lf, cF, id, cG, cH, ie, ig, ih int32
	var ii, ij, ik, il, im, in, lg, cI, io, ip, iq, u, B, cJ, az, ir int32
	var cK, is, it, iu, iv, iw, cL, ix, iy, iz, iA, iB, iC, cM, iD, cN int32
	var iE, z, A, iF, iG, iH, iI, cO, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var cP, cQ, C, iR, lh, iS, iT, iU, iV, aA, li, iW, D, cR, iX, aB int32
	var aC, aD, iY, cS, iZ, i0, i1, cT, i2, i3, i4, i5, cU, cV, i6, i7 int32
	var i8, i9, ja, jb, jc, cW, jd, je, jf, cX, lj, cY, jg, jh, ji, E int32
	var cZ, jj, jk, jl, jm, aE, jn, jo, jp, jq, jr, js, jt, ju, jv, aF int32
	var jw, jx, lk, jy, aG, aH, aI, jz, c0, jA, jB, jC, c1, jD, jE, jF int32
	var jG, c2, c3, jH, jI, jJ, jK, jL, jM, jN, c4, jO, jP, jQ, jR, jS int32
	var jT, aJ, jU int32
	_, _, _, _ = jV, jX, km, kR
	c5 = 0
	if base.B2i32(l1&1 == c5)&base.B2i32(16 <= l1) == c5 {
		goto u
	}
	c = int32(uint32(l1) >> 1)
	if c < l3 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn16590(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	gx = l2
	gy = l3
w:
	g = gx
	e = l4
	an = gy
	ao = l5
x:
	if uint32(l1) < 599 {
		goto k
	}
	kN = *(*int32)(unsafe.Add(a, _consts[57]))
	gz = kN
	b5 = 23096212
	b6 = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < gz {
		gD = 4
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b5)))
	gB = b5 + 4
	if gA != 0 {
		gz = gA
		b5 = gB
		b6 = b6 + 1
		goto y
	}
	kO = *(*int32)(unsafe.Add(a, uint32(gB-8)))
	if c < kO<<2 {
		goto A
	}
	gC = 6
B:
	gD = gC
z:
	b7 = gD + b6
	gE = int32(int64(int32(-1)<<(uint(b7)%32)) ^ int64(int32(-1)))
	if c&gE != 0 {
		goto C
	}
	b8 = b7
D:
	if b8 < 4 {
		goto k
	}
	m.StepsLeft = b - 1
	kP = Fn16581(m, l6, c, g, an, e, ao, b8)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6+c<<2))) = kP
e:
	h6 = c << 2
	cC = l6 + h6
	ld = *(*int32)(unsafe.Add(a, uint32(cC)))
	h7 = 0
	if c != 1 {
		goto E
	}
	ij = l0
	ik = l0
	il = l6
	im = h7
F:
	in = *(*int32)(unsafe.Add(a, uint32(il)))
	lg = *(*int32)(unsafe.Add(a, uint32(ik)))
	cI = in + lg
	io = cI + im
	*(*int32)(unsafe.Add(a, uint32(ij))) = io
	ip = base.B2i32(uint32(cI) < uint32(in)) | base.B2i32(uint32(io) < uint32(cI))
G:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	B = 31
	cJ = int32(uint32(iq) >> (uint(u) % 32))
	az = c - u
	if az == 0 {
		cP = l0
		cQ = cJ
		goto l
	}
	ir = az & 3
	if ir != 0 {
		goto H
	}
	cM = l0
	iD = l0
	cN = cJ
	iE = az
I:
	if uint32(c-2) < 3 {
		cP = cM
		cQ = cN
		goto l
	}
	z = cM
	A = iD + 16
	iF = cN
	iG = iE
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = 12
	iI = *(*int32)(unsafe.Add(a, uint32(A-iH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = iI<<(uint(B)%32) + iF
	cO = 4
	iJ = 8
	iK = *(*int32)(unsafe.Add(a, uint32(A-iJ)))
	*(*int32)(unsafe.Add(a, uint32(z+cO))) = iK<<(uint(B)%32) | int32(uint32(iI)>>(uint(u)%32))
	iL = *(*int32)(unsafe.Add(a, uint32(A-cO)))
	*(*int32)(unsafe.Add(a, uint32(z+iJ))) = iL<<(uint(B)%32) | int32(uint32(iK)>>(uint(u)%32))
	iM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z+iH))) = iM<<(uint(B)%32) | int32(uint32(iL)>>(uint(u)%32))
	iN = 16
	iO = z + iN
	iP = int32(uint32(iM) >> (uint(u) % 32))
	iQ = iG - cO
	if iQ != 0 {
		z = iO
		A = A + iN
		iF = iP
		iG = iQ
		goto J
	}
	cP = iO
	cQ = iP
l:
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	C = l0 + h6
	iR = C - 4
	lh = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = 1
	iT = ld + ip + iq&iS
	*(*int32)(unsafe.Add(a, uint32(iR))) = lh | iT<<31
	iU = *(*int32)(unsafe.Add(a, uint32(l0)))
	iV = iU + int32(uint32(iT)>>(uint(iS)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV
	if uint32(iV) < uint32(iU) {
		goto K
	}
L:
	D = l3 + l5
	if D < l1 {
		goto M
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cC)))
	jy = 0
	if c != 1 {
		goto N
	}
	jL = C
	jM = l0
	jN = l6
	c4 = jy
O:
	jO = *(*int32)(unsafe.Add(a, uint32(jM)))
	jP = *(*int32)(unsafe.Add(a, uint32(jN)))
	jQ = jO - jP
	*(*int32)(unsafe.Add(a, uint32(jL))) = jQ - c4
	jR = base.B2i32(uint32(jO) < uint32(jP)) | base.B2i32(uint32(jQ) < uint32(c4))
P:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = jR + lk
	*(*int32)(unsafe.Add(a, uint32(l0))) = jS - jT
	if uint32(jT) <= uint32(jS) {
		goto b
	}
	aJ = l0 + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jU - 1
	if jU == 0 {
		aJ = aJ + 4
		goto Q
	}
b:
	m.StepsLeft = b
	return
u:
	if l5 < l1 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn16569(m, l6, l2, l4, l1)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	ds = l6 + l1<<2
	dt = 0
	if l1 != 1 {
		goto S
	}
	dE = l0
	dF = l6
	dG = ds
	dH = dt
T:
	dI = *(*int32)(unsafe.Add(a, uint32(dG)))
	ka = *(*int32)(unsafe.Add(a, uint32(dF)))
	aZ = dI + ka
	dJ = aZ + dH
	*(*int32)(unsafe.Add(a, uint32(dE))) = dJ
	dK = base.B2i32(uint32(aZ) < uint32(dI)) | base.B2i32(uint32(dJ) < uint32(aZ))
U:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = dK + dL
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM
	if uint32(dL) <= uint32(dM) {
		goto b
	}
	L = l0 + 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(L)))
	dN = kb + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = dN
	if dN == 0 {
		L = L + 4
		goto V
	}
	goto b
R:
	c6 = l3 + l5
	if c6 <= l1 {
		goto W
	}
	m.StepsLeft = b - 1
	jX = Fn16566(m, l6, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	l = c6 - l1
	c7 = 0
	if l == c7 {
		h = c7
		goto m
	}
	m.StepsLeft = b - 1
	jZ = Fn16528(m, l0, l6, l6+l1<<2, l)
	a = m.M
	b = m.StepsLeft
	if jZ == 0 {
		goto X
	}
	if l1 < l {
		goto Y
	}
	c8 = l1
Z:
	c9 = l << 2
	aK = l0 + c9
	aL = l
	aM = l6 + c9
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == c8 {
		do = 1
		goto ab
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	da = 1
	db = j0 + da
	*(*int32)(unsafe.Add(a, uint32(aK))) = db
	dc = 4
	dd = aL + da
	if db == 0 {
		aK = aK + dc
		aL = dd
		aM = aM + dc
		goto aa
	}
	h = dd
m:
	if base.B2i32(l0 == l6)|base.B2i32(l1 <= h) != 0 {
		goto n
	}
	aN = (l1 - h) & 3
	if aN != 0 {
		goto ac
	}
	aQ = h
ad:
	if 4294967292 < uint32(h-l1) {
		goto n
	}
	di = aQ << 2
	aR = l0
	aS = l6
	dj = l1 - aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = aR + di
	G = aS + di
	j2 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j2
	aT = 4
	j3 = *(*int32)(unsafe.Add(a, uint32(G+aT)))
	*(*int32)(unsafe.Add(a, uint32(F+aT))) = j3
	dk = 8
	j4 = *(*int32)(unsafe.Add(a, uint32(G+dk)))
	*(*int32)(unsafe.Add(a, uint32(F+dk))) = j4
	dl = 12
	j5 = *(*int32)(unsafe.Add(a, uint32(G+dl)))
	*(*int32)(unsafe.Add(a, uint32(F+dl))) = j5
	dm = 16
	dn = dj - aT
	if dn != 0 {
		aR = aR + dm
		aS = aS + dm
		dj = dn
		goto ae
	}
n:
	do = 0
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = do + dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq
	if uint32(dp) <= uint32(dq) {
		goto b
	}
	H = l0 + 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(H)))
	dr = j6 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr == 0 {
		H = H + 4
		goto af
	}
	goto b
W:
	m.StepsLeft = b - 1
	jV = Fn16566(m, l0, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
X:
	h = l
	goto m
Y:
	c8 = l
	goto Z
ac:
	de = h << 2
	aO = l6 + de
	df = aN
	aP = l0 + de
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = j1
	dg = 4
	dh = df - 1
	if dh != 0 {
		aO = aO + dg
		df = dh
		aP = aP + dg
		goto ag
	}
	aQ = aN + h
	goto ad
S:
	I = l0
	J = l6
	K = ds
	du = l1 & -2
	dv = dt
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	j8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aU = dw + j8
	dx = dv + aU
	*(*int32)(unsafe.Add(a, uint32(I))) = dx
	aV = 4
	dy = *(*int32)(unsafe.Add(a, uint32(K+aV)))
	j9 = *(*int32)(unsafe.Add(a, uint32(J+aV)))
	aW = dy + j9
	dz = aW + (base.B2i32(uint32(aU) < uint32(dw)) | base.B2i32(uint32(dx) < uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(I+aV))) = dz
	aX = base.B2i32(uint32(aW) < uint32(dy)) | base.B2i32(uint32(dz) < uint32(aW))
	aY = 8
	dA = I + aY
	dB = K + aY
	dC = J + aY
	dD = du - 2
	if dD != 0 {
		I = dA
		J = dC
		K = dB
		du = dD
		dv = aX
		goto ah
	}
	if l1&1 == 0 {
		dK = aX
		goto U
	}
	dE = dA
	dF = dC
	dG = dB
	dH = aX
	goto T
v:
	d = l3 - c
	dO = c << 2
	N = l2 + dO
	dP = 0
	if d != 1 {
		goto ai
	}
	d0 = l6
	d1 = l2
	d2 = N
	d3 = dP
aj:
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ke = *(*int32)(unsafe.Add(a, uint32(d1)))
	a5 = d4 + ke
	d5 = a5 + d3
	*(*int32)(unsafe.Add(a, uint32(d0))) = d5
	d6 = base.B2i32(uint32(a5) < uint32(d4)) | base.B2i32(uint32(d5) < uint32(a5))
ak:
	if d6 != 0 {
		goto al
	}
	n = d
am:
	a9 = 0
	if base.B2i32(l2 == l6)|base.B2i32(c <= n) != 0 {
		T = a9
		goto f
	}
	ba = (c - n) & 3
	if ba != 0 {
		goto an
	}
	bd = n
ao:
	if 4294967292 < uint32(n-c) {
		T = a9
		goto f
	}
	eh = bd << 2
	be = l2
	ei = c - bd
	bf = l6
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = eh + bf
	S = eh + be
	kh = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = kh
	bg = 4
	ki = *(*int32)(unsafe.Add(a, uint32(S+bg)))
	*(*int32)(unsafe.Add(a, uint32(R+bg))) = ki
	ej = 8
	kj = *(*int32)(unsafe.Add(a, uint32(S+ej)))
	*(*int32)(unsafe.Add(a, uint32(R+ej))) = kj
	ek = 12
	kk = *(*int32)(unsafe.Add(a, uint32(S+ek)))
	*(*int32)(unsafe.Add(a, uint32(R+ek))) = kk
	el = 16
	em = ei - bg
	if em != 0 {
		be = be + el
		ei = em
		bf = bf + el
		goto ap
	}
	T = a9
f:
	en = *(*int32)(unsafe.Add(a, uint32(l6)))
	eo = en + T
	*(*int32)(unsafe.Add(a, uint32(l6))) = eo
	if uint32(eo) < uint32(en) {
		goto aq
	}
ar:
	eq = c << 2
	i = l6 + eq
	km = base.B2i32(l5 <= c)
	if l5 <= c {
		goto as
	}
	er = l4 + eq
	o = l5 - c
	es = 0
	if o != 1 {
		goto at
	}
	eD = i
	eE = l4
	eF = er
	eG = es
au:
	eH = *(*int32)(unsafe.Add(a, uint32(eF)))
	kp = *(*int32)(unsafe.Add(a, uint32(eE)))
	bm = eH + kp
	eI = bm + eG
	*(*int32)(unsafe.Add(a, uint32(eD))) = eI
	eJ = base.B2i32(uint32(bm) < uint32(eH)) | base.B2i32(uint32(eI) < uint32(bm))
av:
	if eJ != 0 {
		goto aw
	}
	p = o
ax:
	bq = 0
	if base.B2i32(l4 == i)|base.B2i32(c <= p) != 0 {
		Y = bq
		goto g
	}
	br = (c - p) & 3
	if br != 0 {
		goto ay
	}
	bu = p
az:
	if 4294967292 < uint32(p-c) {
		Y = bq
		goto g
	}
	eW = 2
	eX = bu << (uint(eW) % 32)
	v = l6 + (eX + c<<(uint(eW)%32))
	eY = c - bu
	w = l4 + eX
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ks
	bv = 4
	kt = *(*int32)(unsafe.Add(a, uint32(w+bv)))
	*(*int32)(unsafe.Add(a, uint32(v+bv))) = kt
	eZ = 8
	ku = *(*int32)(unsafe.Add(a, uint32(w+eZ)))
	*(*int32)(unsafe.Add(a, uint32(v+eZ))) = ku
	e0 = 12
	kv = *(*int32)(unsafe.Add(a, uint32(w+e0)))
	*(*int32)(unsafe.Add(a, uint32(v+e0))) = kv
	e1 = 16
	e2 = eY - bv
	if e2 != 0 {
		v = v + e1
		eY = e2
		w = w + e1
		goto aA
	}
	Y = bq
g:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	e4 = e3 + Y
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if uint32(e4) < uint32(e3) {
		goto aB
	}
aC:
	e6 = i + c<<2
	e7 = i
	e8 = c
aD:
	m.StepsLeft = b - 1
	Fn16590(m, l0, c, l6, c, e7, e8, e6)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e9 = l6 + l1<<2
	f = e9 + 8
	fa = 0
	if d == fa {
		j = fa
		goto o
	}
	fb = 0
	if d != 1 {
		goto aE
	}
	fo = f
	fp = l2
	fq = N
	bA = fb
aF:
	fr = *(*int32)(unsafe.Add(a, uint32(fp)))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)))
	ft = fr - fs
	*(*int32)(unsafe.Add(a, uint32(fo))) = ft - bA
	fu = base.B2i32(uint32(fr) < uint32(fs)) | base.B2i32(uint32(ft) < uint32(bA))
aG:
	if fu == 0 {
		goto aH
	}
	bB = 2
	fv = l3 << (uint(bB) % 32)
	fw = c << (uint(bB) % 32)
	if c < d {
		goto aI
	}
	fx = c
aJ:
	bC = l2 + (fv - fw)
	bD = d
	bE = fv + l1<<(uint(bB)%32) - fw + l6 + 8
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD == fx {
		fN = 1
		goto aL
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bC)))
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy - fz
	fA = 4
	fB = bD + fz
	if fy == 0 {
		bC = bC + fA
		bD = fB
		bE = bE + fA
		goto aK
	}
	j = fB
o:
	if base.B2i32(l2 == f)|base.B2i32(c <= j) != 0 {
		goto p
	}
	bF = (c - j) & 3
	if bF != 0 {
		goto aM
	}
	bI = j
aN:
	if 4294967292 < uint32(j-c) {
		goto p
	}
	fH = bI << 2
	bJ = l2
	fI = c - bI
	bK = e9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = fH + bK
	fJ = 8
	ae = bJ + fH
	kz = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad+fJ))) = kz
	fK = 12
	fL = 4
	kA = *(*int32)(unsafe.Add(a, uint32(ae+fL)))
	*(*int32)(unsafe.Add(a, uint32(ad+fK))) = kA
	bL = 16
	kB = *(*int32)(unsafe.Add(a, uint32(ae+fJ)))
	*(*int32)(unsafe.Add(a, uint32(ad+bL))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(ae+fK)))
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = kC
	fM = fI - fL
	if fM != 0 {
		bJ = bJ + bL
		fI = fM
		bK = bK + bL
		goto aO
	}
p:
	fN = 0
aL:
	bM = f + c<<2
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	fP = fO + fN
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if uint32(fP) < uint32(fO) {
		goto aP
	}
aQ:
	kE = *(*int32)(unsafe.Add(a, uint32(bM)))
	fR = kE + c
	if l5 <= c {
		gx = f
		gy = fR
		goto w
	}
	q = bM + 4
	fS = c << 2
	fT = l4 + fS
	r = l5 - c
	fU = 0
	if r != 1 {
		goto aR
	}
	f7 = q
	f8 = l4
	f9 = fT
	bR = fU
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(f8)))
	gb = *(*int32)(unsafe.Add(a, uint32(f9)))
	gc = ga - gb
	*(*int32)(unsafe.Add(a, uint32(f7))) = gc - bR
	gd = base.B2i32(uint32(ga) < uint32(gb)) | base.B2i32(uint32(gc) < uint32(bR))
aT:
	if gd != 0 {
		goto aU
	}
	s = r
aV:
	bV = 0
	if base.B2i32(l4 == q)|base.B2i32(c <= s) != 0 {
		al = bV
		goto h
	}
	bW = (c - s) & 3
	if bW != 0 {
		goto aW
	}
	b0 = s
aX:
	if 4294967292 < uint32(s-c) {
		al = bV
		goto h
	}
	b1 = 2
	gn = b0 << (uint(b1) % 32)
	b2 = l4
	b3 = l6 + (l1<<(uint(b1)%32) + c<<(uint(b1)%32))
	gp = c - b0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = gn + b3
	gq = 12
	ak = b2 + gn
	kG = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj+gq))) = kG
	b4 = 16
	gr = 4
	kH = *(*int32)(unsafe.Add(a, uint32(ak+gr)))
	*(*int32)(unsafe.Add(a, uint32(aj+b4))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	*(*int32)(unsafe.Add(a, uint32(aj+20))) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(ak+gq)))
	*(*int32)(unsafe.Add(a, uint32(aj+24))) = kJ
	gs = gp - gr
	if gs != 0 {
		b2 = b2 + b4
		b3 = b3 + b4
		gp = gs
		goto aY
	}
	al = bV
h:
	gt = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(f+gt)+4)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	gv = gu + al
	*(*int32)(unsafe.Add(a, uint32(q))) = gv
	if uint32(gv) < uint32(gu) {
		goto aZ
	}
a0:
	kL = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
	g = f
	e = q
	an = fR
	ao = kL + c
	goto x
ai:
	O = l6
	P = l2
	Q = N
	dQ = d & -2
	dR = dP
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Q)))
	kc = *(*int32)(unsafe.Add(a, uint32(P)))
	a0 = dS + kc
	dT = dR + a0
	*(*int32)(unsafe.Add(a, uint32(O))) = dT
	a1 = 4
	dU = *(*int32)(unsafe.Add(a, uint32(Q+a1)))
	kd = *(*int32)(unsafe.Add(a, uint32(P+a1)))
	a2 = dU + kd
	dV = a2 + (base.B2i32(uint32(a0) < uint32(dS)) | base.B2i32(uint32(dT) < uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(O+a1))) = dV
	a3 = base.B2i32(uint32(a2) < uint32(dU)) | base.B2i32(uint32(dV) < uint32(a2))
	a4 = 8
	dW = O + a4
	dX = Q + a4
	dY = P + a4
	dZ = dQ - 2
	if dZ != 0 {
		O = dW
		P = dY
		Q = dX
		dQ = dZ
		dR = a3
		goto a1
	}
	if d&1 == 0 {
		d6 = a3
		goto ak
	}
	d0 = dW
	d1 = dY
	d2 = dX
	d3 = a3
	goto aj
al:
	d7 = l3<<2 - dO
	if c < d {
		goto a2
	}
	d8 = c
a3:
	a6 = d
	a7 = l2 + d7
	a8 = l6 + d7
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == d8 {
		T = 1
		goto f
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a7)))
	d9 = 1
	ea = kf + d9
	*(*int32)(unsafe.Add(a, uint32(a8))) = ea
	eb = 4
	ec = a6 + d9
	if ea == 0 {
		a6 = ec
		a7 = a7 + eb
		a8 = a8 + eb
		goto a4
	}
	n = ec
	goto am
a2:
	d8 = d
	goto a3
an:
	ed = n << 2
	bb = l6 + ed
	bc = l2 + ed
	ee = ba
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = kg
	ef = 4
	eg = ee - 1
	if eg != 0 {
		bb = bb + ef
		bc = bc + ef
		ee = eg
		goto a5
	}
	bd = n + ba
	goto ao
aq:
	U = l6 + 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = *(*int32)(unsafe.Add(a, uint32(U)))
	ep = kl + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep == 0 {
		U = U + 4
		goto a6
	}
	goto ar
as:
	e6 = i
	e7 = l4
	e8 = l5
	goto aD
at:
	V = i
	W = l4
	X = er
	et = o & -2
	eu = es
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	kn = *(*int32)(unsafe.Add(a, uint32(W)))
	bh = ev + kn
	ew = eu + bh
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	bi = 4
	ex = *(*int32)(unsafe.Add(a, uint32(X+bi)))
	ko = *(*int32)(unsafe.Add(a, uint32(W+bi)))
	bj = ex + ko
	ey = bj + (base.B2i32(uint32(bh) < uint32(ev)) | base.B2i32(uint32(ew) < uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(V+bi))) = ey
	bk = base.B2i32(uint32(bj) < uint32(ex)) | base.B2i32(uint32(ey) < uint32(bj))
	bl = 8
	ez = V + bl
	eA = X + bl
	eB = W + bl
	eC = et - 2
	if eC != 0 {
		V = ez
		W = eB
		X = eA
		et = eC
		eu = bk
		goto a7
	}
	if o&1 == 0 {
		eJ = bk
		goto av
	}
	eD = ez
	eE = eB
	eF = eA
	eG = bk
	goto au
aw:
	eK = 2
	eL = l5 << (uint(eK) % 32)
	if c < o {
		goto a8
	}
	eM = c
a9:
	bn = o
	bo = l6 + eL
	bp = l4 + (eL - c<<(uint(eK)%32))
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == eM {
		Y = 1
		goto g
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bp)))
	eN = 1
	eO = kq + eN
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO
	eP = 4
	eQ = bn + eN
	if eO == 0 {
		bn = eQ
		bo = bo + eP
		bp = bp + eP
		goto ba
	}
	p = eQ
	goto ax
a8:
	eM = o
	goto a9
ay:
	eR = 2
	eS = p << (uint(eR) % 32)
	bs = l4 + eS
	bt = l6 + (eS + c<<(uint(eR)%32))
	eT = br
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = kr
	eU = 4
	eV = eT - 1
	if eV != 0 {
		bs = bs + eU
		bt = bt + eU
		eT = eV
		goto bb
	}
	bu = p + br
	goto az
aB:
	Z = c<<2 + l6 + 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = *(*int32)(unsafe.Add(a, uint32(Z)))
	e5 = kw + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e5
	if e5 == 0 {
		Z = Z + 4
		goto bc
	}
	goto aC
aE:
	aa = f
	ab = l2
	ac = N
	fc = d & -2
	bw = fb
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	ff = fd - fe
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff - bw
	bx = 4
	fg = *(*int32)(unsafe.Add(a, uint32(ab+bx)))
	fh = *(*int32)(unsafe.Add(a, uint32(ac+bx)))
	fi = fg - fh
	fj = base.B2i32(uint32(fd) < uint32(fe)) | base.B2i32(uint32(ff) < uint32(bw))
	*(*int32)(unsafe.Add(a, uint32(aa+bx))) = fi - fj
	by = base.B2i32(uint32(fg) < uint32(fh)) | base.B2i32(uint32(fi) < uint32(fj))
	bz = 8
	fk = aa + bz
	fl = ac + bz
	fm = ab + bz
	fn = fc - 2
	if fn != 0 {
		aa = fk
		ab = fm
		ac = fl
		fc = fn
		bw = by
		goto bd
	}
	if d&1 == 0 {
		fu = by
		goto aG
	}
	fo = fk
	fp = fm
	fq = fl
	bA = by
	goto aF
aH:
	j = d
	goto o
aI:
	fx = d
	goto aJ
aM:
	fC = 2
	fD = j << (uint(fC) % 32)
	bG = fD + l1<<(uint(fC)%32) + l6 + 8
	bH = l2 + fD
	fE = bF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ky
	fF = 4
	fG = fE - 1
	if fG != 0 {
		bG = bG + fF
		bH = bH + fF
		fE = fG
		goto be
	}
	bI = j + bF
	goto aN
aP:
	af = l1<<2 + l6 + 12
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int32)(unsafe.Add(a, uint32(af)))
	fQ = kD + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = fQ
	if fQ == 0 {
		af = af + 4
		goto bf
	}
	goto aQ
aR:
	ag = q
	ah = l4
	ai = fT
	fV = r & -2
	bN = fU
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ah)))
	fX = *(*int32)(unsafe.Add(a, uint32(ai)))
	fY = fW - fX
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY - bN
	bO = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(ah+bO)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai+bO)))
	f1 = fZ - f0
	f2 = base.B2i32(uint32(fW) < uint32(fX)) | base.B2i32(uint32(fY) < uint32(bN))
	*(*int32)(unsafe.Add(a, uint32(ag+bO))) = f1 - f2
	bP = base.B2i32(uint32(fZ) < uint32(f0)) | base.B2i32(uint32(f1) < uint32(f2))
	bQ = 8
	f3 = ag + bQ
	f4 = ai + bQ
	f5 = ah + bQ
	f6 = fV - 2
	if f6 != 0 {
		ag = f3
		ah = f5
		ai = f4
		fV = f6
		bN = bP
		goto bg
	}
	if r&1 == 0 {
		gd = bP
		goto aT
	}
	f7 = f3
	f8 = f5
	f9 = f4
	bR = bP
	goto aS
aU:
	if c < r {
		goto bh
	}
	ge = c
bi:
	bS = r
	bT = (l1+l5)<<2 + l6 + 12
	bU = l4 + (l5<<2 - fS)
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == ge {
		al = 1
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bU)))
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gf - gg
	gh = 4
	gi = bS + gg
	if gf == 0 {
		bS = gi
		bT = bT + gh
		bU = bU + gh
		goto bj
	}
	s = gi
	goto aV
bh:
	ge = r
	goto bi
aW:
	bX = 2
	gj = s << (uint(bX) % 32)
	gk = bW
	bY = l4 + gj
	bZ = gj + l1<<(uint(bX)%32) + c<<(uint(bX)%32) + l6 + 12
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kF
	gl = 4
	gm = gk - 1
	if gm != 0 {
		gk = gm
		bY = bY + gl
		bZ = bZ + gl
		goto bk
	}
	b0 = bW + s
	goto aX
aZ:
	am = gt + c<<2 + l6 + 16
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = *(*int32)(unsafe.Add(a, uint32(am)))
	gw = kK + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = gw
	if gw == 0 {
		am = am + 4
		goto bl
	}
	goto a0
k:
	if l4 == e {
		goto bm
	}
	k0 = m.G0
	x = k0 - 16
	m.G0 = x
	g7 = c << 2
	g8 = *(*int32)(unsafe.Add(a, uint32(e+g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g7+g)))
	if g8|g9 != 0 {
		goto bn
	}
	if uint32(c) < 17 {
		goto c
	}
	hA = 3
	k1 = base.I32_rem_u_s(c, hA)
	if k1 == 0 {
		y = hA
		goto d
	}
	if uint32(c) < 32 {
		goto c
	}
	hB = 5
	k2 = base.I32_rem_u_s(c, hB)
	if k2 == 0 {
		y = hB
		goto d
	}
	hC = 7
	k3 = base.I32_rem_u_s(c, hC)
	if k3 == 0 {
		y = hC
		goto d
	}
	if uint32(c) < 64 {
		goto c
	}
	hD = 13
	k4 = base.I32_rem_u_s(c, hD)
	if k4 == 0 {
		y = hD
		goto d
	}
	hE = 17
	k5 = base.I32_rem_u_s(c, hE)
	if k5|base.B2i32(uint32(c) < 128) != 0 {
		goto c
	}
	y = hE
d:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	k6 = base.I32_div_u_s(c, y)
	cv = c << 4
	if uint32(cv) <= 32512 {
		goto bo
	}
	m.StepsLeft = b - 1
	k7 = Fn16532(m, x+12, cv)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	hG = k7
bp:
	m.StepsLeft = b - 1
	Fn16573(m, l6, g, e, k6, y, hG)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if hH == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn16533(m, hH)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
i:
	m.G0 = x + 16
	goto e
A:
	gC = 5
	goto B
C:
	gF = b7
	gG = gE
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = 1
	gI = gF - gH
	gJ = int32(uint32(gG) >> (uint(gH) % 32))
	if gJ&c != 0 {
		gF = gI
		gG = gJ
		goto bq
	}
	b8 = gI
	goto D
bm:
	m.StepsLeft = b - 1
	kR = Fn16566(m, l6, g, an, e, ao)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	gK = l6 + c<<2
	gL = an - c + ao
	t = gL - base.B2i32(c < gL)
	gM = 0
	if t == gM {
		k = gM
		goto q
	}
	m.StepsLeft = b - 1
	kT = Fn16527(m, l6, l6, gK, t)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		goto br
	}
	if c < t {
		goto bs
	}
	gN = c
bt:
	gO = l6 + t<<2
	b9 = gO
	ca = t
	cb = gO
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca == gN {
		g3 = 1
		goto bv
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cb)))
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gP - gQ
	gR = 4
	gS = ca + gQ
	if gP == 0 {
		b9 = b9 + gR
		ca = gS
		cb = cb + gR
		goto bu
	}
	k = gS
q:
	if base.B2i32(l6 == l6)|base.B2i32(c <= k) != 0 {
		goto r
	}
	cc = (c - k) & 3
	if cc != 0 {
		goto bw
	}
	cf = k
bx:
	if 4294967292 < uint32(k-c) {
		goto r
	}
	gX = cf << 2
	cg = l6
	ch = l6
	gY = c - cf
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = cg + gX
	aq = ch + gX
	kV = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = kV
	ci = 4
	kW = *(*int32)(unsafe.Add(a, uint32(aq+ci)))
	*(*int32)(unsafe.Add(a, uint32(ap+ci))) = kW
	gZ = 8
	kX = *(*int32)(unsafe.Add(a, uint32(aq+gZ)))
	*(*int32)(unsafe.Add(a, uint32(ap+gZ))) = kX
	g0 = 12
	kY = *(*int32)(unsafe.Add(a, uint32(aq+g0)))
	*(*int32)(unsafe.Add(a, uint32(ap+g0))) = kY
	g1 = 16
	g2 = gY - ci
	if g2 != 0 {
		cg = cg + g1
		ch = ch + g1
		gY = g2
		goto by
	}
r:
	g3 = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	g5 = g3 + g4
	*(*int32)(unsafe.Add(a, uint32(l6))) = g5
	if uint32(g4) <= uint32(g5) {
		goto e
	}
	ar = l6 + 4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	g6 = kZ + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g6
	if g6 == 0 {
		ar = ar + 4
		goto bz
	}
	goto e
br:
	k = t
	goto q
bs:
	gN = t
	goto bt
bw:
	gT = l6 + k<<2
	cd = gT
	gU = cc
	ce = gT
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = kU
	gV = 4
	gW = gU - 1
	if gW != 0 {
		cd = cd + gV
		gU = gW
		ce = ce + gV
		goto bA
	}
	cf = cc + k
	goto bx
j:
	*(*int32)(unsafe.Add(a, uint32(l6+c<<2))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	h4 = h3 + cB
	*(*int32)(unsafe.Add(a, uint32(l6))) = h4
	if uint32(h3) <= uint32(h4) {
		goto i
	}
	av = l6 + 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = *(*int32)(unsafe.Add(a, uint32(av)))
	h5 = lc + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = h5
	if h5 == 0 {
		av = av + 4
		goto bB
	}
	goto i
bn:
	if g9 != 0 {
		goto bC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if hn == 0 {
		goto bD
	}
	cs = l6
	hu = g
	hv = c
	hw = hn
bE:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(cs))) = hx - hw
	ct = 1
	hy = hv - ct
	if hy == hx {
		cu = ct
		goto s
	}
	hz = 4
	m.StepsLeft = b - 1
	Fn16570(m, cs+hz, hu+hz, hy)
	a = m.M
	b = m.StepsLeft
	cu = ct
s:
	cB = cu
	goto j
bC:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if ha == 0 {
		goto bF
	}
	cm = l6
	hh = e
	hi = c
	hj = ha
bG:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = hk - hj
	cn = 1
	hl = hi - cn
	if hl == hk {
		co = cn
		goto t
	}
	hm = 4
	m.StepsLeft = b - 1
	Fn16570(m, cm+hm, hh+hm, hl)
	a = m.M
	b = m.StepsLeft
	co = cn
t:
	cB = co + g8
	goto j
bF:
	cj = l6
	hb = e
	ck = c
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(cj))) = hc
	if ck == 1 {
		co = hc
		goto t
	}
	hd = ck - 1
	he = 4
	hf = cj + he
	cl = hb + he
	hg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hg == 0 {
		cj = hf
		hb = cl
		ck = hd
		goto bH
	}
	cm = hf
	hh = cl
	hi = hd
	hj = hg
	goto bG
bD:
	cp = l6
	ho = g
	cq = c
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = hp
	if cq == 1 {
		cu = hp
		goto s
	}
	hq = cq - 1
	hr = 4
	hs = cp + hr
	cr = ho + hr
	ht = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ht == 0 {
		cp = hs
		ho = cr
		cq = hq
		goto bI
	}
	cs = hs
	hu = cr
	hv = hq
	hw = ht
	goto bE
c:
	m.StepsLeft = b - 1
	Fn16569(m, l6, g, e, c)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	hI = l6 + c<<2
	hJ = 0
	if c != 1 {
		goto bJ
	}
	hW = l6
	hX = l6
	hY = hI
	cA = hJ
bK:
	hZ = *(*int32)(unsafe.Add(a, uint32(hX)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hY)))
	h1 = hZ - h0
	*(*int32)(unsafe.Add(a, uint32(hW))) = h1 - cA
	h2 = base.B2i32(uint32(hZ) < uint32(h0)) | base.B2i32(uint32(h1) < uint32(cA))
bL:
	cB = h2
	goto j
bo:
	hF = x - (cv+15)&-16
	m.G0 = hF
	hG = hF
	goto bp
bJ:
	as = l6
	at = l6
	au = hI
	hK = c & -2
	cw = hJ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(at)))
	hM = *(*int32)(unsafe.Add(a, uint32(au)))
	hN = hL - hM
	*(*int32)(unsafe.Add(a, uint32(as))) = hN - cw
	cx = 4
	hO = *(*int32)(unsafe.Add(a, uint32(at+cx)))
	hP = *(*int32)(unsafe.Add(a, uint32(au+cx)))
	hQ = hO - hP
	hR = base.B2i32(uint32(hL) < uint32(hM)) | base.B2i32(uint32(hN) < uint32(cw))
	*(*int32)(unsafe.Add(a, uint32(as+cx))) = hQ - hR
	cy = base.B2i32(uint32(hO) < uint32(hP)) | base.B2i32(uint32(hQ) < uint32(hR))
	cz = 8
	hS = as + cz
	hT = au + cz
	hU = at + cz
	hV = hK - 2
	if hV != 0 {
		as = hS
		at = hU
		au = hT
		hK = hV
		cw = cy
		goto bM
	}
	if c&1 == 0 {
		h2 = cy
		goto bL
	}
	hW = hS
	hX = hU
	hY = hT
	cA = cy
	goto bK
E:
	aw = l0
	ax = l0
	ay = l6
	h8 = c & -2
	h9 = h7
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ay)))
	le = *(*int32)(unsafe.Add(a, uint32(ax)))
	cD = ia + le
	ib = h9 + cD
	*(*int32)(unsafe.Add(a, uint32(aw))) = ib
	cE = 4
	ic = *(*int32)(unsafe.Add(a, uint32(ay+cE)))
	lf = *(*int32)(unsafe.Add(a, uint32(ax+cE)))
	cF = ic + lf
	id = cF + (base.B2i32(uint32(cD) < uint32(ia)) | base.B2i32(uint32(ib) < uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aw+cE))) = id
	cG = base.B2i32(uint32(cF) < uint32(ic)) | base.B2i32(uint32(id) < uint32(cF))
	cH = 8
	ie = aw + cH
	ig = ay + cH
	ih = ax + cH
	ii = h8 - 2
	if ii != 0 {
		aw = ie
		ax = ih
		ay = ig
		h8 = ii
		h9 = cG
		goto bN
	}
	if c&1 == 0 {
		ip = cG
		goto G
	}
	ij = ie
	ik = ih
	il = ig
	im = cG
	goto F
H:
	cK = l0
	is = l0
	it = ir
	iu = cJ
	iv = az
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = 4
	cL = is + iw
	ix = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = iu + ix<<(uint(B)%32)
	iy = 1
	iz = iv - iy
	iA = cK + iw
	iB = int32(uint32(ix) >> (uint(u) % 32))
	iC = it - iy
	if iC != 0 {
		cK = iA
		is = cL
		it = iC
		iu = iB
		iv = iz
		goto bO
	}
	cM = iA
	iD = cL
	cN = iB
	iE = iz
	goto I
K:
	aA = l0 + 4
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	iW = li + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iW
	if iW == 0 {
		aA = aA + 4
		goto bP
	}
	goto L
M:
	cR = D - c
	iX = 0
	if cR != 1 {
		goto bQ
	}
	ja = C
	jb = l0
	jc = l6
	cW = iX
bR:
	jd = *(*int32)(unsafe.Add(a, uint32(jb)))
	je = *(*int32)(unsafe.Add(a, uint32(jc)))
	jf = jd - je
	*(*int32)(unsafe.Add(a, uint32(ja))) = jf - cW
	cX = base.B2i32(uint32(jd) < uint32(je)) | base.B2i32(uint32(jf) < uint32(cW))
bS:
	lj = *(*int32)(unsafe.Add(a, uint32(cC)))
	cY = 2
	jg = (0 - c) << (uint(cY) % 32)
	jh = l5 << (uint(cY) % 32)
	ji = l3 << (uint(cY) % 32)
	E = jg + (jh + (l6 + ji))
	cZ = l1 - D
	m.StepsLeft = b - 1
	jj = Fn16527(m, E, l0+ji+jh+jg, E, cZ)
	a = m.M
	b = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = jk - cX
	if uint32(jk) < uint32(cX) {
		goto bT
	}
bU:
	jq = jj
bV:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)))
	js = jq + lj
	*(*int32)(unsafe.Add(a, uint32(l0))) = jr - js
	if uint32(js) <= uint32(jr) {
		goto b
	}
	jt = 1
	if D <= jt {
		goto bW
	}
	ju = D
bX:
	jv = ju
	aF = l0 + 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = jv - 1
	if jw == 0 {
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = jx - 1
	if jx == 0 {
		jv = jw
		aF = aF + 4
		goto bY
	}
	goto b
bQ:
	aB = C
	aC = l0
	aD = l6
	iY = cR & -2
	cS = iX
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	i1 = iZ - i0
	*(*int32)(unsafe.Add(a, uint32(aB))) = i1 - cS
	cT = 4
	i2 = *(*int32)(unsafe.Add(a, uint32(aC+cT)))
	i3 = *(*int32)(unsafe.Add(a, uint32(aD+cT)))
	i4 = i2 - i3
	i5 = base.B2i32(uint32(iZ) < uint32(i0)) | base.B2i32(uint32(i1) < uint32(cS))
	*(*int32)(unsafe.Add(a, uint32(aB+cT))) = i4 - i5
	cU = base.B2i32(uint32(i2) < uint32(i3)) | base.B2i32(uint32(i4) < uint32(i5))
	cV = 8
	i6 = aB + cV
	i7 = aD + cV
	i8 = aC + cV
	i9 = iY - 2
	if i9 != 0 {
		aB = i6
		aC = i8
		aD = i7
		iY = i9
		cS = cU
		goto bZ
	}
	if cR&1 == 0 {
		cX = cU
		goto bS
	}
	ja = i6
	jb = i8
	jc = i7
	cW = cU
	goto bR
bT:
	jl = 1
	if cZ <= jl {
		goto b0
	}
	jm = cZ
b1:
	aE = E + 4
	jn = jm
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = jn - 1
	if jo == 0 {
		goto b3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = jp - 1
	if jp == 0 {
		aE = aE + 4
		jn = jo
		goto b2
	}
	goto bU
b0:
	jm = jl
	goto b1
b3:
	jq = jj + 1
	goto bV
bW:
	ju = jt
	goto bX
N:
	aG = C
	aH = l0
	aI = l6
	jz = c & -2
	c0 = jy
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aH)))
	jB = *(*int32)(unsafe.Add(a, uint32(aI)))
	jC = jA - jB
	*(*int32)(unsafe.Add(a, uint32(aG))) = jC - c0
	c1 = 4
	jD = *(*int32)(unsafe.Add(a, uint32(aH+c1)))
	jE = *(*int32)(unsafe.Add(a, uint32(aI+c1)))
	jF = jD - jE
	jG = base.B2i32(uint32(jA) < uint32(jB)) | base.B2i32(uint32(jC) < uint32(c0))
	*(*int32)(unsafe.Add(a, uint32(aG+c1))) = jF - jG
	c2 = base.B2i32(uint32(jD) < uint32(jE)) | base.B2i32(uint32(jF) < uint32(jG))
	c3 = 8
	jH = aG + c3
	jI = aI + c3
	jJ = aH + c3
	jK = jz - 2
	if jK != 0 {
		aG = jH
		aH = jJ
		aI = jI
		jz = jK
		c0 = c2
		goto b4
	}
	if c&1 == 0 {
		jR = c2
		goto P
	}
	jL = jH
	jM = jJ
	jN = jI
	c4 = c2
	goto O
}
func Fn16592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, K, d, e, p, i, L, q, j, k, r, s, N, t, u, v int32
	var w, h, g, x, y, z, A, O, P, Q, R, c, l, B, S, T int32
	var C, f, n, D, E, F, G, H, U, V, I, W, J, X int32
	o = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = o
	if base.B2i32(l1 != l3)|base.B2i32(l2 != l4) == o {
		goto f
	}
	c = l2 + l4
	if 16 <= c {
		goto g
	}
	C = c
h:
	f = C
b:
	n = f >> 1
	if n < l4 {
		goto i
	}
	D = n
j:
	if n < l2 {
		goto k
	}
	E = 0
l:
	F = (f + E) << 2
	G = F + 16
	if uint32(G) <= 32512 {
		goto m
	}
	m.StepsLeft = a - 1
	U = Fn16532(m, d+12, G)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	I = U
n:
	m.StepsLeft = a - 1
	Fn16590(m, l0, f, l1, l2, l3, l4, I)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if J != 0 {
		goto o
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	e = l2 << 1
	if 16 <= e {
		goto p
	}
	g = e
q:
	if g>>1 < l2 {
		goto r
	}
	x = 0
s:
	y = (x + g) << 2
	z = y + 12
	if uint32(z) <= 32512 {
		goto t
	}
	m.StepsLeft = a - 1
	P = Fn16532(m, d+12, z)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16588(m, l0, g, l1, l2, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
p:
	p = e + 1
	if uint32(e) <= 60 {
		h = p & 126
		goto c
	}
	if uint32(e) <= 120 {
		h = (e + 3) & 252
		goto c
	}
	if uint32(e) <= 718 {
		h = (e + 7) & 2040
		goto c
	}
	i = int32(uint32(p) >> 1)
	L = *(*int32)(unsafe.Add(b, _consts[58]))
	q = L
	j = 23096276
	k = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i < q {
		u = 4
		goto v
	}
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = j + 4
	if r != 0 {
		q = r
		j = s
		k = k + 1
		goto u
	}
	N = *(*int32)(unsafe.Add(b, uint32(s-8)))
	if i < N<<2 {
		goto w
	}
	t = 6
x:
	u = t
v:
	v = u + k
	w = 1
	h = ((i-w)>>(uint(v)%32) + w) << (uint(v) % 32) << 1
c:
	g = h
	goto q
w:
	t = 5
	goto x
r:
	x = l2
	goto s
t:
	A = d - (y+27)&-16
	m.G0 = A
	m.StepsLeft = a - 1
	Fn16588(m, l0, g, l1, l2, A)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	if uint32(c) <= 60 {
		goto y
	}
	if uint32(c) <= 120 {
		goto z
	}
	if uint32(c) <= 598 {
		goto A
	}
	l = 1
	B = int32(uint32(c+l) >> (uint(l) % 32))
	m.StepsLeft = a - 1
	S = Fn16579(m, B, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	T = Fn16580(m, B, S)
	b = m.M
	a = m.StepsLeft
	C = T << (uint(l) % 32)
	goto h
y:
	f = (c + 1) & 126
	goto b
z:
	f = (c + 3) & 252
	goto b
A:
	f = (c + 7) & 2040
	goto b
i:
	D = f
	goto j
k:
	E = D
	goto l
m:
	H = d - (F+31)&-16
	m.G0 = H
	I = H
	goto n
o:
	m.StepsLeft = a - 1
	Fn16533(m, J)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, l, aq, i, I, J, u, K, r, v, L, w, N, O, P, Q int32
	var ar, as, R, x, y, z, A, S, T, at, au, U, B, s, V, W int32
	var X, C, Y, t, D, Z, E, aa, ab, ac, ad, ae, af, ag, av, ah int32
	var aw, ax, ai, k, f, j, F, c, aj, g, d, p, n, ay, o, h int32
	var ak, e, q, az, al, am, G, aA, H, aB, an, aC, ao, aD int32
	_, _, _, _, _ = ay, az, aA, aB, aC
	ap = m.G0
	l = ap - 1216
	m.G0 = l
	if l2 <= 49 {
		goto b
	}
	if uint32(l2) <= 119 {
		goto c
	}
	if uint32(l2) <= 399 {
		goto d
	}
	if uint32(l2) <= 449 {
		goto e
	}
	if uint32(l2) <= 3599 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16592(m, l0, l1, l2, l1, l2)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
a:
	m.G0 = l + 1216
	m.StepsLeft = a
	return
b:
	aq = m.G0
	i = aq - 400
	m.G0 = i
	if l2 == 1 {
		goto h
	}
	P = l2 - 1
	Q = l1 + 4
	ar = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	as = Fn16531(m, i, Q, P, ar)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i+P<<2))) = as
	if 3 <= l2 {
		goto i
	}
	if l2 <= 0 {
		goto j
	}
k:
	B = l1
	s = l0
	V = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(B)))
	X = 65535
	C = W & X
	Y = C * C
	t = 16
	D = int32(uint32(W) >> (uint(t) % 32))
	Z = C * D
	E = int32(uint32(Y)>>(uint(t)%32)) + Z<<1
	*(*int32)(unsafe.Add(b, uint32(s))) = E<<(uint(t)%32) | Y&X
	aa = D * D
	if uint32(E) < uint32(Z) {
		goto m
	}
	ab = aa
n:
	*(*int32)(unsafe.Add(b, uint32(s+4))) = int32(uint32(E)>>(uint(t)%32)) + ab
	ac = V - 1
	if ac != 0 {
		B = B + 4
		s = s + 8
		V = ac
		goto l
	}
j:
	ad = 4
	ae = l0 + l2<<3 - ad
	af = 1
	ag = l2<<(uint(af)%32) - 2
	m.StepsLeft = a - 1
	av = Fn16535(m, i, i, ag, af)
	b = m.M
	a = m.StepsLeft
	ah = l0 + ad
	m.StepsLeft = a - 1
	aw = Fn16528(m, ah, ah, i, ag)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(ae))) = av + aw + ax
o:
	m.G0 = i + 400
	goto a
h:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	J = 65535
	u = I & J
	K = u * u
	r = 16
	v = int32(uint32(I) >> (uint(r) % 32))
	L = u * v
	w = int32(uint32(K)>>(uint(r)%32)) + L<<1
	*(*int32)(unsafe.Add(b, uint32(l0))) = w<<(uint(r)%32) | K&J
	N = v * v
	if uint32(w) < uint32(L) {
		goto p
	}
	O = N
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = int32(uint32(w)>>(uint(r)%32)) + O
	goto o
p:
	O = N + 65536
	goto q
i:
	R = 2
	x = Q
	y = l2 - R
	z = i + l2<<(uint(R)%32)
	A = i | 8
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = x + S
	at = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	au = Fn16534(m, A, T, y, at)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(z))) = au
	U = y - 1
	if U != 0 {
		x = T
		y = U
		z = z + S
		A = A + 8
		goto r
	}
	goto k
m:
	ab = aa + 65536
	goto n
c:
	m.StepsLeft = a - 1
	Fn16537(m, l0, l1, l2, l)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	ai = l - (l2*12+143)&-16
	m.G0 = ai
	m.StepsLeft = a - 1
	Fn16541(m, l0, l1, l2, ai)
	b = m.M
	a = m.StepsLeft
	goto a
e:
	k = l - (l2<<3+1543)&-16
	m.G0 = k
	f = 0
	j = 1
	F = base.I32_div_u_s(l2-j, int32(6))
	c = F + j
	aj = c * 36
	g = l0 + aj + 8
	d = l0 + c*28
	p = 5
	n = c*-5 + l2
	m.StepsLeft = a - 1
	ay = Fn16542(m, g, d, p, l1, c, n, j, l0)
	b = m.M
	a = m.StepsLeft
	o = 2
	h = F + o
	ak = 12
	e = k + aj + ak
	m.StepsLeft = a - 1
	Fn16537(m, l0, d, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, k, g, h, e)
	b = m.M
	a = m.StepsLeft
	q = c<<(uint(j)%32) | j
	m.StepsLeft = a - 1
	Fn16543(m, k, q, l0, f, c, j, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn16544(m, g, d, p, l1, c, n, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, l0, d, h, e)
	b = m.M
	a = m.StepsLeft
	al = c * ak
	am = 4
	G = k + al + am
	m.StepsLeft = a - 1
	Fn16537(m, G, g, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16543(m, G, q, l0, f, c, f, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aA = Fn16545(m, g, d, p, l1, c, n, o, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, l0, d, h, e)
	b = m.M
	a = m.StepsLeft
	H = F*24 + k + 32
	m.StepsLeft = a - 1
	Fn16537(m, H, g, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16543(m, H, q, l0, f, c, o, am)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aB = Fn16542(m, g, d, p, l1, c, n, o, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, l0, d, h, e)
	b = m.M
	a = m.StepsLeft
	an = l0 + al
	m.StepsLeft = a - 1
	Fn16537(m, an, g, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16543(m, an, q, l0, f, c, o, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aC = Fn16546(m, g, d, p, l1, c, n, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, l0, d, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, d, g, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16543(m, d, q, l0, f, c, j, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16537(m, l0, l1, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn16549(m, l0, H, G, k, c, n<<(uint(j)%32), f, e)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	ao = l - (int32(uint32(l2*15)>>1)&32764+1771)&65520
	m.G0 = ao
	m.StepsLeft = a - 1
	Fn16552(m, l0, l1, l2, ao)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	m.StepsLeft = a
	return
}
