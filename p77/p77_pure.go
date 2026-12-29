package p77

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p71"
	"unsafe"
)

func Fn36(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, d, h, e, s, t, i, j, k, l, c, u, v, n, f int32
	var o, p, q int32
	_, _ = t, u
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	d = 75681792
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	h = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	e = 8388608
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[8])) = s
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	m.StepsLeft = b - 1
	t = Fn26091(m, g, 0, 75681416)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26109(m)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == h {
		goto b
	}
	k = i
c:
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	if l == 32 {
		goto d
	}
	n = k
	f = l
e:
	*(*int32)(unsafe.Add(a, _consts[11])) = f + 1
	o = n + f<<2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o+132))) = p
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 8104
	q = p
f:
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 75681500
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	k = j
	goto c
d:
	m.StepsLeft = b - 1
	c = Fn26302(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		u = 75681492
		v = *(*int32)(unsafe.Add(a, _consts[10]))
		*(*int32)(unsafe.Add(a, uint32(c))) = v
		*(*int32)(unsafe.Add(a, _consts[10])) = c
		n = c
		f = 0
		goto e
	}
	q = -1
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, g, D, al, E, am, F, f, an, G, ao, ap, aq, q, ar int32
	var as, r, at, au, e, s, t, H, I, J, u, K, L, av, aw, k int32
	var N, O, P, ax, l, ay, Q, n, az, v, aA, w, o, R, S, aB int32
	var aC, aD, T, aE, aF, aG, U, aH, aI, aJ, x, aK, aL, y, aM, V int32
	var aN, aO, aP, W, aQ, aR, aS, X, aT, aU, h, Y, aV, Z, aW, aa int32
	var i, ab, aX, ac, aY, j, aZ, p, ad, a0, z, A, ae, af, ag, B int32
	var ah, ai, a1, d int32
	var a2, a3, C, aj int64
	_, _ = aQ, aT
	ak = m.G0
	c = ak - 4128
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if g != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = 0
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(F)
	f = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	G = 1
	m.StepsLeft = b - 1
	ao = Fn587(m, an, G, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	q = Fn495(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	switch q - 36 {
	case 0, 6, 7:
		goto l
	case 1, 2, 3, 4, 5, 8:
		goto c
	case 9:
		goto m
	default:
	}
	if q != 58 {
		goto c
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	x = l0 + 81998
	m.StepsLeft = b - 1
	aK = Fn589(m, aJ, x, 1024, c+4124)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 43 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	m.StepsLeft = b - 1
	C = Fn26269(m, x, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x == V {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aN != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(y == 36)&base.B2i32(uint64(C-2147483646) < 18446744071562067969)|base.B2i32(aO == 68) != 0 {
		goto d
	}
	if base.B2i32(y != 42)|base.B2i32(18446744071562067966 < uint64(C-2147483648)) != 0 {
		aj = C
		goto i
	}
d:
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	W = 0
	m.StepsLeft = b - 1
	aQ = Fn10180(m, aP, W, 8647496, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	X = 1
	m.StepsLeft = b - 1
	aT = Fn588(m, aS, X, X)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 4128
	m.StepsLeft = b
	return d
j:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto e
	}
	if D&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = 0
	goto k
o:
	m.StepsLeft = b - 1
	Fn26301(m, g)
	a = m.M
	b = m.StepsLeft
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if i != 0 {
		goto p
	}
q:
	if e <= 0 {
		goto r
	}
	m.StepsLeft = b - 1
	j = Fn9575(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	p = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ad = j + 16
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = j
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ad))) = uint8(a0)
	if uint32(e) < 11 {
		d = p
		goto b
	}
	z = c + 16
	A = 8882504
	ae = 11
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if af == ag {
		goto v
	}
	ai = af - ag
w:
	if ai != 0 {
		d = p
		goto b
	}
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(a1)
	d = p
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = aj
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if h != 0 {
		goto x
	}
y:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(aa)
	d = aa
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	r = c + 16
	m.StepsLeft = b - 1
	at = Fn589(m, as, r, 4096, c+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(e) {
		goto z
	}
	if uint32(e) < 4 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aw != 541807425 {
		goto f
	}
A:
	k = r | 4
	N = 2
B:
	O = 32
	m.StepsLeft = b - 1
	P = Fn26279(m, k, O)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ax == O {
		goto C
	}
	l = 0
D:
	if l == 0 {
		d = f
		goto b
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ay)
	Q = 1
	n = l + Q
	m.StepsLeft = b - 1
	az = Fn26287(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn26275(m, n, 58, az+Q)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		d = f
		goto b
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aA)
	w = v + 1
	o = w + (n ^ -1)
	if 254 < uint32(o) {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	R = c + 4124
	m.StepsLeft = b - 1
	S = Fn26271(m, k, R, 10)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if aC == k {
		d = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(aD == 68)|base.B2i32(16383 < uint32(S)) != 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	m.StepsLeft = b - 1
	T = Fn26271(m, w, R, 10)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if aF == w {
		d = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(aG == 68)|base.B2i32(uint32(T-65536) <= 4294901760) != 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = N
	U = l0 + 83044
	if o != 0 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(U+aH))) = uint8(aI)
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = uint16(S)
	d = 1
	goto b
G:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = a2 + 1
	k = c + 16 | 6
	N = 1
	goto B
z:
	s = r
	t = 9059117
	H = 6
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I == J {
		goto I
	}
	L = I - J
J:
	if L == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if av == 541807425 {
		goto A
	}
	goto f
I:
	u = 1
	K = H - u
	if K != 0 {
		s = s + u
		t = t + u
		H = K
		goto H
	}
	L = 0
	goto J
C:
	l = P
	goto D
E:
	base.MemoryCopy(m, U, n, o)
	goto F
n:
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	aj = a3
	goto i
x:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y&64 != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = aV - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto g
	}
	if Y&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = 0
	goto y
K:
	m.StepsLeft = b - 1
	Fn26301(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
p:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab&64 != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	if ab&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn9527(m, i)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = 0
	goto q
L:
	m.StepsLeft = b - 1
	Fn26301(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
r:
	d = 0
	goto b
s:
	base.MemoryCopy(m, ad, c+16, e)
	goto t
v:
	B = 1
	ah = ae - B
	if ah != 0 {
		z = z + B
		A = A + B
		ae = ah
		goto u
	}
	ai = 0
	goto w
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, S, T, n, v, w, x, g, h, U, V, e, r, W, X int32
	var Y, y, Z, aa, o, z, ab, ac, ad, ae, af, ag, ah, p, d, ai int32
	var A, B, i, C, aj, D, ak, al, am, an, ao, E, ap, F, s, aq int32
	var ar, G, as, at, au, av, aw, H, ax, I, ay, az, j, aA, J, aB int32
	var aC, aD, aE, k, l, aF, K, aG, L, aH, aI, aJ, aK, aL, aM, f int32
	var t, aN, aO, N, aP, O, aQ, aR, P, aS, aT, aU, aV, aW, Q, aX int32
	var u int32
	var q int64
	_, _, _, _, _, _, _, _, _, _ = Z, ab, ae, ak, an, as, av, aH, aL, aT
	R = m.G0
	c = R - 4144
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S == 0 {
		goto n
	}
	n = 1
o:
	v = 0
	if v < l2 {
		goto p
	}
	w = v
q:
	x = 1
	g = c + 48 | x
	h = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == w {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn589(m, l0, c+48, 4095, c+44)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	switch r - 36 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 8:
		goto d
	case 6:
		goto u
	case 7:
		goto g
	case 9:
		goto v
	default:
	}
	if r == 58 {
		goto g
	}
d:
	L = 1
	m.StepsLeft = b - 1
	aH = Fn588(m, l0, L, L)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+48)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	aL = Fn10180(m, aK, 0, 9079467, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn9679(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aW == 0 {
		goto w
	}
	Q = -1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aX != Q {
		goto h
	}
	u = Q
i:
	m.G0 = c + 4144
	m.StepsLeft = b
	return u
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = base.B2i32(T != 0)
	goto o
p:
	w = l2
	goto q
h:
	h = h + 1
	goto r
s:
	u = 0
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	switch l3 - x {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		t = n
		goto f
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR&64 != 0 {
		goto z
	}
	P = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aT = Fn11487(m, aS, c+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
g:
	if uint32(e) < 2 {
		goto d
	}
	k = e - 1
	m.StepsLeft = b - 1
	l = Fn9575(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	K = l + 16
	if k != 0 {
		goto B
	}
C:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k+K))) = uint8(aG)
	f = l
	goto e
D:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	f = d
	goto e
v:
	m.StepsLeft = b - 1
	Fn590(m, l0, g, e-1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn619(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
u:
	if 3 <= uint32(e) {
		goto E
	}
	if e != 2 {
		goto d
	}
F:
	m.StepsLeft = b - 1
	j = Fn9575(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	J = j + 16
	if e != 0 {
		goto G
	}
H:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+J))) = uint8(aB)
	f = j
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	m.StepsLeft = b - 1
	q = Fn26269(m, g, c+40)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if X == g {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y == 68 {
		goto l
	}
	if 18446744071562067966 < uint64(q-2147483648) {
		goto I
	}
l:
	y = 1
	m.StepsLeft = b - 1
	Z = Fn588(m, l0, y, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
I:
	if q == -1 {
		goto b
	}
	o = base.I32_wrap_i64(q)
	if 2147483646 <= uint64(q) {
		goto J
	}
	m.StepsLeft = b - 1
	ag = Fn587(m, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	p = o + 2
	m.StepsLeft = b - 1
	d = Fn9575(m, p&2147483640+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	B = d + 16
	i = A
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(i) {
		goto L
	}
	m.StepsLeft = b - 1
	C = Fn604(m, l0, i+B, p-i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < C {
		i = C + i
		goto K
	}
	D = 1
	m.StepsLeft = b - 1
	ak = Fn588(m, l0, D, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	an = Fn10159(m, am, 8461191, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	if E&128 == 0 {
		goto m
	}
	goto j
J:
	z = 1
	m.StepsLeft = b - 1
	ab = Fn588(m, l0, z, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ae = Fn10180(m, ad, 0, 8818203, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
L:
	s = o + B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq == 13 {
		goto M
	}
N:
	G = 1
	m.StepsLeft = b - 1
	as = Fn588(m, l0, G, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	av = Fn10159(m, au, 8904371, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&64 != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto b
	}
	if H&128 != 0 {
		goto j
	}
	goto m
M:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ar == 10 {
		goto D
	}
	goto N
E:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if az != 12589 {
		goto F
	}
	goto b
G:
	base.MemoryCopy(m, J, c+48, e)
	goto H
B:
	base.MemoryCopy(m, K, g, k)
	goto C
f:
	if base.B2i32(t&1 == 0)|base.B2i32(r != 36) != 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn620(m, l0, f+16, aN, c+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto c
	}
	if N&128 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
x:
	if h&1 != 0 {
		goto k
	}
	t = n
	goto f
y:
	t = h & n
	goto f
O:
	m.StepsLeft = b - 1
	Fn26301(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	P = 6
	goto A
w:
	u = -1
	goto i
}
func Fn1845(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aD, g, F, G, aE, s, aF, aG, H, I, aH, l, t, u, aI int32
	var aJ, J, K, L, aK, N, aL, aM, O, P, Q, R, S, T, U, aN int32
	var aO, V, aP, aQ, n, aR, W, aS, X, aT, aU, e, c, aV, aW, aX int32
	var aY, aZ, j, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, a9, ba, Y int32
	var bb, v, Z, aa, w, ab, ac, bc, ad, ae, bd, be, bf, bg, bh, k int32
	var x, o, af, p, y, h, ag, ah, ai, z, aj, ak, A, bi, bj, al int32
	var bk, bl, am, B, bm, bn, bo, bp, bq, an, ao, br, bs, ap, bt, aq int32
	var bu, bv, bw, bx, by, bz, d, ar, bA, bB, as, bC, bD int32
	var bE, bF, at, bG, f, C, au, bH, bI, q, bJ, bK, bL, av, aw, ax int64
	var bM, ay, az, bN, bO, bP, bQ, bR, bS, bT, bU, D, bV, bW, bX, aA int64
	var bY, bZ, E, b0, b1, aB, b2, b3, b4, b5, aC, b6 int64
	_ = bd
	r = 0
	aD = m.G0
	g = aD - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto l
	}
	s = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 6 {
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	I = Fn9632(m, s, H)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if I != 0 {
		l = I
		goto d
	}
	O = H
	P = s
	Q = 4
n:
	R = 9
	S = O
	T = P
	U = Q
o:
	m.StepsLeft = b - 1
	Fn9615(m, R, S, 0, U, T)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	aU = m.G0
	e = aU - 32
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn2074(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn1835(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	m.StepsLeft = b - 1
	Fn2098(m, c, base.I64_extend_i32_s(X))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aZ - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	bg = Fn2063(m, bG, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	k = bg
f:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	x = e + 24
	o = e + 16
	af = 0
	if f&3 != 0 {
		p = af
		goto g
	}
	bH = base.I64_rem_s(f, int64(100))
	if bH != 0 {
		p = 1
		goto g
	}
	bI = base.I64_rem_s(f, int64(400))
	p = base.B2i32(bI == 0)
g:
	q = f - 1
	if q&3 != 0 {
		y = af
		goto h
	}
	bJ = base.I64_rem_s(q, int64(100))
	if bJ != 0 {
		y = 1
		goto h
	}
	bK = base.I64_rem_s(q, int64(400))
	y = base.B2i32(bK == 0)
h:
	m.StepsLeft = b - 1
	bL = Fn2017(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	av = 1
	m.StepsLeft = b - 1
	aw = Fn2014(m, f, av, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn2014(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto r
	}
	h = base.I32_wrap_i64(aw)
s:
	ag = 1
	if p != 0 {
		goto t
	}
	ah = ag
u:
	if C <= 2 {
		goto v
	}
	ai = ah
w:
	z = base.I32_wrap_i64(bL) + ai
	if base.B2i32(h < 5)|base.B2i32(8-h < z) == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = f
i:
	bM = *(*int64)(unsafe.Add(a, uint32(o)))
	if f == bM {
		goto y
	}
z:
	switch aT - 66 {
	case 0:
		goto A
	default:
		ar = 0
	case 5, 6:
		goto B
	case 7:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 19:
		goto F
	case 21:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 34, 40:
		goto J
	case 37, 38:
		goto K
	case 39:
		goto L
	case 43, 44:
		goto M
	case 45:
		goto N
	case 49:
		goto O
	case 50:
		goto P
	case 53:
		goto Q
	case 55:
		goto R
	case 56:
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn2082(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2075(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	m.G0 = e + 32
	if ar == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	goto c
j:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = aS
	goto e
V:
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	m.StepsLeft = b - 1
	aR = Fn26079(m, n)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto W
	}
	bF = *(*int64)(unsafe.Add(a, uint32(n)))
	at = bF
X:
	m.G0 = n + 16
	W = base.I32_wrap_i64(at)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	X = W
	goto e
k:
	V = 0
	m.StepsLeft = b - 1
	Fn9114(m, V, 2, 8564973, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO == 1 {
		goto j
	}
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	Fn9614(m, G, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		R = G
		S = r
		T = r
		U = 0
		goto o
	}
b:
	m.StepsLeft = b
	return
d:
	t = 1
	if F != t {
		goto Z
	}
	L = t
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != 1 {
		goto k
	}
	if L != 0 {
		goto V
	}
	goto j
m:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	l = aG
	goto d
ab:
	N = 2
	m.StepsLeft = b - 1
	aL = Fn9639(m, u, g+12, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto Y
	}
	O = N
	P = u
	Q = 1
	goto n
Z:
	u = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aI - 1 {
	case 0:
		J = t
		K = 0
	default:
		goto ab
	case 3:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	L = J
	goto aa
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	J = 0
	K = aJ
	goto ad
W:
	m.StepsLeft = b - 1
	bE = Fn26083(m, 0)
	a = m.M
	b = m.StepsLeft
	at = bE
	goto X
p:
	m.StepsLeft = b - 1
	i = Fn2081(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + a9*3600
	ba = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	m.StepsLeft = b - 1
	Y = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v < 0 {
		goto ae
	}
	Z = 43
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 3600
	w = base.I32_div_s(v, aa)
	ab = 31
	ac = w >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w ^ ac - ac
	bc = base.I32_div_s(base.I32_extend16_s(v-w*aa), int32(60))
	ad = base.I32_extend16_s(bc)
	ae = ad >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad ^ ae - ae
	m.StepsLeft = b - 1
	bd = Fn9305(m, Y, 9, 8813606, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	k = i
	goto f
q:
	m.StepsLeft = b - 1
	j = Fn2081(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + a2*3600
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	a5 = Fn9584(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	k = j
	goto f
ae:
	Z = 45
	goto af
r:
	h = 7
	goto s
t:
	ah = 2
	goto u
v:
	ai = ag
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(o))) = q
	aj = 0
	if base.B2i32(y&base.B2i32(h == 6) == aj)&base.B2i32(h != 5) != aj {
		*(*int64)(unsafe.Add(a, uint32(x))) = 52
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 53
	goto i
y:
	if p != 0 {
		goto ag
	}
	ak = 365
ah:
	if ax == 0 {
		goto ai
	}
	A = base.I32_wrap_i64(ax)
aj:
	if ak-z < 4-A {
		goto ak
	}
	bi = base.I32_div_s(h+z-A+6, int32(7))
	az = base.I64_extend_i32_s(bi) - base.I64_extend_i32_u(base.B2i32(4 < h))
al:
	*(*int64)(unsafe.Add(a, uint32(x))) = az
	goto z
ag:
	ak = 367
	goto ah
ai:
	A = 7
	goto aj
ak:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = f + ay
	az = ay
	goto al
a:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	ar = 1
	goto T
am:
	d = 0
	goto a
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+176))
	d = bz
	goto a
I:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	d = by
	goto a
C:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = bx
	goto a
O:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = bw
	goto a
L:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = bv
	goto a
B:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = bu
	goto a
K:
	ap = 12
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bt = base.I32_rem_s(base.I32_wrap_i64(aC), ap)
	b6 = base.I64_rem_s(aC, int64(12))
	if b6 == 0 {
		goto an
	}
	aq = bt
ao:
	d = aq
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+176))
	an = base.I32_rem_s(bq, int32(86400))
	if an < -3600 {
		goto ap
	}
	ao = 36000
aq:
	br = base.I32_div_s(ao+an*10, int32(864))
	bs = base.I32_rem_s(base.I32_extend16_s(br), int32(1000))
	d = bs
	goto a
N:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = bp
	goto a
H:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bo
	goto a
R:
	b4 = *(*int64)(unsafe.Add(a, uint32(c)))
	b5 = base.I64_rem_s(b4, int64(100))
	d = base.I32_wrap_i64(b5)
	goto a
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&3 != 0 {
		goto am
	}
	bm = base.I32_rem_s(B, int32(100))
	if bm != 0 {
		d = 1
		goto a
	}
	bn = base.I32_rem_s(B, int32(400))
	d = base.B2i32(bn == 0)
	goto a
P:
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if E&3 == 0 {
		goto ar
	}
as:
	am = 10331984
at:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(am+base.I32_wrap_i64(b0)<<2))))
	d = base.I32_wrap_i64(b3)
	goto a
M:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = bl
	goto a
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = bk
	goto a
S:
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&3 == 0 {
		goto au
	}
av:
	al = 10331856
aw:
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(al+base.I32_wrap_i64(bV)<<2))))
	d = base.I32_wrap_i64(bW + bZ - 1)
	goto a
Q:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bU = Fn2015(m, bR, bS, bT, 0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bU)
	goto a
E:
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bQ = Fn2015(m, bN, bO, bP, 1)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bQ)
	goto a
J:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = bj
	goto a
au:
	bX = base.I64_rem_s(D, int64(400))
	aA = 0
	bY = base.I64_rem_s(D, int64(100))
	if base.B2i32(bX == aA)|base.B2i32(bY != aA) != 0 {
		al = 10331792
		goto aw
	}
	goto av
ar:
	b1 = base.I64_rem_s(E, int64(400))
	aB = 0
	b2 = base.I64_rem_s(E, int64(100))
	if base.B2i32(b1 == aB)|base.B2i32(b2 != aB) != 0 {
		am = 10331920
		goto at
	}
	goto as
ap:
	ao = 900000
	goto aq
an:
	aq = ap
	goto ao
U:
	as = 0
	m.StepsLeft = b - 1
	Fn9114(m, as, 2, 8616197, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, c, aC, C, aD, n, aE, aF, D, aG, aH, o, aI, E, aJ int32
	var p, aK, F, aL, G, H, I, J, K, L, N, O, P, aM, aN, aO int32
	var Q, aP, e, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, f int32
	var R, S, T, a1, U, V, W, a2, l, X, Y, Z, a3, a4, a5, a6 int32
	var a7, a8, a9, g, aa, ab, ac, ba, ad, ae, af, bb, bc, bd, be, bf int32
	var bg, bh, h, ag, ah, ai, bi, aj, ak, al, bj, bk, bl, bm, bn, bo int32
	var bp, i, am, an, ao, bq, ap, aq, ar, br, bs, bt int32
	var bu, q, j, bv, r, k float64
	var bw, s, bx, as, t, by, at, u, bz, au, v, bA, av, w, bB, aw int64
	var x, bC, ax, y, bD, ay, z, bE, az, A, bF, aA int64
	B = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC != 3 {
		goto i
	}
	n = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	aG = Fn9639(m, n, c+44, D)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto c
	}
	I = n
	J = D
	K = 0
k:
	L = K
	N = I
	O = J
	P = 9
l:
	m.StepsLeft = b - 1
	Fn9615(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto m
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn1835(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn2074(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Q
	bw = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	m.StepsLeft = b - 1
	Fn2098(m, e, bw)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn2074(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	aV = Fn2013(m, e, k, j, float64(-0.5833333333333334), 1, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aV + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = s
	f = c + 12
	if uint64(s-2147483648) <= 18446744069414584319 {
		goto q
	}
	if f != 0 {
		goto r
	}
	as = s
s:
	S = base.I32_wrap_i64(as)
t:
	T = S
u:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8694182, 7, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	if uint64(t-2147483648) <= 18446744069414584319 {
		goto v
	}
	if f != 0 {
		goto w
	}
	at = t
x:
	V = base.I32_wrap_i64(at)
y:
	W = V
z:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8458593, 6, W)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = u
	l = c + 12
	if uint64(u-2147483648) <= 18446744069414584319 {
		goto A
	}
	if l != 0 {
		goto B
	}
	au = u
C:
	Y = base.I32_wrap_i64(au)
D:
	Z = Y
E:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8453280, 7, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn2013(m, e, k, j, float64(-6), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 1 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = v
	g = c + 12
	if uint64(v-2147483648) <= 18446744069414584319 {
		goto H
	}
	if g != 0 {
		goto I
	}
	av = v
J:
	ab = base.I32_wrap_i64(av)
K:
	ac = ab
L:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8606687, 20, ac)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	if uint64(w-2147483648) <= 18446744069414584319 {
		goto M
	}
	if g != 0 {
		goto N
	}
	aw = w
O:
	ae = base.I32_wrap_i64(aw)
P:
	af = ae
Q:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8761596, 18, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	bc = Fn2013(m, e, k, j, float64(-12), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	switch bc + 1 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = x
	h = c + 12
	if uint64(x-2147483648) <= 18446744069414584319 {
		goto T
	}
	if h != 0 {
		goto U
	}
	ax = x
V:
	ah = base.I32_wrap_i64(ax)
W:
	ai = ah
X:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8606708, 23, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = y
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto Y
	}
	if h != 0 {
		goto Z
	}
	ay = y
aa:
	ak = base.I32_wrap_i64(ay)
ab:
	al = ak
ac:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8761615, 21, al)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	bk = Fn2013(m, e, k, j, float64(-18), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch bk + 1 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = z
	i = c + 12
	if uint64(z-2147483648) <= 18446744069414584319 {
		goto af
	}
	if i != 0 {
		goto ag
	}
	az = z
ah:
	an = base.I32_wrap_i64(az)
ai:
	ao = an
aj:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8606732, 27, ao)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = A
	if uint64(A-2147483648) <= 18446744069414584319 {
		goto ak
	}
	if i != 0 {
		goto al
	}
	aA = A
am:
	aq = base.I32_wrap_i64(aA)
an:
	ar = aq
ao:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8761637, 25, ar)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn2075(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2075(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
i:
	C = 3
	m.StepsLeft = b - 1
	Fn9614(m, C, C)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		L = 0
		N = B
		O = B
		P = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	o = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 5 {
		goto ap
	}
	E = 2
	m.StepsLeft = b - 1
	q = Fn9642(m, o, E)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.F64_ne(q, q) != 0 {
		G = o
		H = E
		goto aq
	}
	j = q
ar:
	p = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK == 5 {
		goto as
	}
	F = 3
	m.StepsLeft = b - 1
	r = Fn9642(m, p, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if base.F64_eq(r, r) != 0 {
		k = r
		goto d
	}
	G = p
	H = F
aq:
	I = G
	J = H
	K = 20
	goto k
j:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	goto c
ap:
	bu = *(*float64)(unsafe.Add(a, uint32(o)))
	j = bu
	goto ar
as:
	bv = *(*float64)(unsafe.Add(a, uint32(p)))
	k = bv
	goto d
m:
	m.StepsLeft = b - 1
	Fn9622(m, 2, 8686141, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn9622(m, 3, 8686141, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8694182, 7, 1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8458593, 6, 1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8694182, 7, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8458593, 6, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
q:
	R = 0
	if f == R {
		S = R
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	T = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bx = *(*int64)(unsafe.Add(a, uint32(d)+176))
	as = bx
	goto s
v:
	U = 0
	if f == U {
		V = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	W = 0
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	by = *(*int64)(unsafe.Add(a, uint32(d)+176))
	at = by
	goto x
A:
	X = 0
	if l == X {
		Y = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Z = 0
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(d)+176))
	au = bz
	goto C
G:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606687, 20, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761596, 18, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
F:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606687, 20, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761596, 18, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto f
H:
	aa = 0
	if g == aa {
		ab = aa
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	ac = 0
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(d)+176))
	av = bA
	goto J
M:
	ad = 0
	if g == ad {
		ae = ad
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	af = 0
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bB = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aw = bB
	goto O
S:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606708, 23, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761615, 21, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto g
R:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606708, 23, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761615, 21, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto g
T:
	ag = 0
	if h == ag {
		ah = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	ai = 0
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ax = bC
	goto V
Y:
	aj = 0
	if h == aj {
		ak = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	al = 0
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ay = bD
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606732, 27, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761637, 25, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto h
ad:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8606732, 27, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8761637, 25, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
af:
	am = 0
	if i == am {
		an = am
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ao = 0
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(d)+176))
	az = bE
	goto ah
ak:
	ap = 0
	if i == ap {
		aq = ap
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ar = 0
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bF = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aA = bF
	goto am
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, V, C, d, W, q, X, Y, D, Z int32
	var aa, u, E, ab, F, ac, G, ad, h, ae, af, H, I, J, v, K int32
	var ag, e, t, w, g, ah, r, ai, aj, L, ak, N, al, x, O, am int32
	var P, an, Q, ao, i, ap, aq, ar, as, n, at, au, av, f, R, aw int32
	var o, S, p, ax, T, j, k, U int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		c = l
		goto e
	}
	l = l + 1
	goto i
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - V
	C = 0
	if base.B2i32(l2 == C)|base.B2i32(s == 42) == C {
		goto k
	}
	if s == 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
j:
	if s != 42 {
		goto l
	}
	B = 160
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
	goto a
l:
	B = 162
	goto m
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(R+128) < uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s == 42 {
		j = f
		k = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aw == f {
		goto o
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) != 0 {
		p = o
		goto f
	}
	o = o + 1
	goto p
q:
	f = e + 1
	goto d
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = W & 63
	if d&32 == 0 {
		goto r
	}
	if d&16 == 0 {
		goto s
	}
	if d&8 == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = ab & u
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	G = ac & u
	if d&4 == 0 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = ad&63 | (d<<30&1073741824 | q<<24 | G<<18 | F<<12 | E<<6)
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[26]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10768752+h&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[27]))))
	if H != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
r:
	h = d<<6&1984 | q
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = X&63 | (d<<12&61440 | q<<6)
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = 63
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = Y&D | (d<<18&1835008 | q<<12 | Z&D<<6)
	goto b
u:
	h = d<<24&50331648 | q<<18 | G<<12 | F<<6 | E
	goto b
v:
	I = h
	J = H
	v = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J & 255
	if base.B2i32(K == 13)|base.B2i32(I == 95) == 0 {
		goto x
	}
y:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto z
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ah & 63
	if g&32 == 0 {
		i = r | g<<6&1984
		goto c
	}
	if g&16 == 0 {
		goto A
	}
	if g&8 == 0 {
		goto B
	}
	N = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	Q = an & x
	if g&N == 0 {
		i = O | (g<<24&50331648 | r<<18 | P<<12 | Q<<6)
		goto c
	}
	U = 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	i = ao&63 | (g<<30&1073741824 | r<<24 | P<<18 | Q<<12 | O<<(uint(U)%32))
c:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[26]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8+10768752+i&127<<1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[27]))))
	I = i
	J = ar
	v = t
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[28])))
	if ag != 1 {
		f = v
		goto d
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = ai&63 | (g<<12&61440 | r<<6)
	goto c
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = aj&L | (g<<18&1835008 | r<<12 | ak&L<<6)
	goto c
g:
	n = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	if av&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	j = f
	k = 0
	goto a
f:
	if uint32(p) < uint32(l1) {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
E:
	T = 1
	j = p + T
	k = T
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == ax {
		goto E
	}
	goto h
	goto h
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aj, N, p, ak, O, q, r, o, k, P, x, y, s, al, Q, am int32
	var an, ao, ap, z, c, d, aq, A, e, ar, as, t, at, au, R, av int32
	var aw, B, S, ax, T, ay, U, az, V, f, g, W, h, aA, aB, u int32
	var aC, aD, X, aE, aF, C, Y, aG, Z, aH, aa, aI, ab, aJ, i, j int32
	var l, n, aK, aL, ac, aM, aN, D, ad, aO, E, F, v, aP, aQ, aR int32
	var G, aS, H, I, J, ae, af, ag, K, ah, L, w, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(l0) < uint32(aj) {
		goto i
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if ak&2 != 0 {
		ai = 0
		goto g
	}
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = O + p
	r = *(*int32)(unsafe.Add(a, uint32(N+92)))
	o = r - p
	k = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 != 0 {
		goto l
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if aO != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aS-k) < uint32(o) {
		goto d
	}
	H = 0
	if o == H {
		L = H
		goto h
	}
	I = q
	J = k
	ae = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == ag {
		goto o
	}
	L = af - ag
h:
	if L != 0 {
		goto c
	}
	w = k + o
e:
	ai = w - k
	goto g
i:
	N = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if p != -1 {
		goto k
	}
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if P&655360 == 0 {
		goto p
	}
	c = q
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+O) <= uint32(c) {
		w = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	A = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P&524288 != 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = e
	j = aJ
	l = A
	n = c + 1
a:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[26]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8+10768752+j&127<<1))))
	ac = aL * 12
	if i == j {
		c = n
		d = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	if i == aM+j {
		c = n
		d = l
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[30]))))
	D = aN<<2 + 10731328
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(i) < uint32(ad) {
		goto c
	}
	if i != ad {
		D = D + 4
		goto r
	}
	c = n
	d = l
	goto f
p:
	x = q
	y = p - r
	s = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		w = k + o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(al) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q+am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ao))))
	if an != ap {
		goto c
	}
	z = 1
	x = x + z
	y = y + z
	s = s + z
	goto s
q:
	if uint32(e) < 192 {
		f = e
		g = A
		goto b
	}
	if e&32 == 0 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t = as & 63
	if e&16 == 0 {
		goto u
	}
	if e&8 == 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = 63
	S = aw & B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	T = ax & B
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	U = ay & B
	if e&4 == 0 {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = 6
	f = az&63 | (e<<30&1073741824 | t<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	g = d + V
b:
	W = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		i = f
		j = h
		l = g
		n = W
		goto a
	}
	if h&32 == 0 {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	u = aB & 63
	if h&16 == 0 {
		goto y
	}
	if h&8 == 0 {
		goto z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = 63
	Y = aF & C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = aG & C
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = aH & C
	if h&4 == 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ab = 6
	i = f
	j = aI&63 | (h<<30&1073741824 | u<<24 | aa<<18 | Z<<12 | Y<<(uint(ab)%32))
	l = g
	n = c + ab
	goto a
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = e<<6&1984 | ar&63
	g = d + 2
	goto b
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = at&63 | (e<<12&61440 | t<<6)
	g = d + 3
	goto b
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	R = 63
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = au&R | (e<<18&1835008 | t<<12 | av&R<<6)
	g = d + 4
	goto b
w:
	f = e<<24&50331648 | t<<18 | U<<12 | T<<6 | S
	g = d + 5
	goto b
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = f
	j = h<<6&1984 | aA&63
	l = g
	n = c + 2
	goto a
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aC&63 | (h<<12&61440 | u<<6)
	l = g
	n = c + 3
	goto a
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 63
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aD&X | (h<<18&1835008 | u<<12 | aE&X<<6)
	l = g
	n = c + 4
	goto a
A:
	i = f
	j = h<<24&50331648 | u<<18 | aa<<12 | Z<<6 | Y
	l = g
	n = c + 5
	goto a
m:
	E = q
	F = p - r
	v = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		w = k + o
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aP) <= uint32(v) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ != aR {
		goto c
	}
	G = 1
	E = E + G
	F = F + G
	v = v + G
	goto B
o:
	K = 1
	ah = ae - K
	if ah != 0 {
		I = I + K
		J = J + K
		ae = ah
		goto n
	}
	L = H
	goto h
}
func Fn2497(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Z, e, aa, z, ab, ac, ad, ae, f, af, A, ag, ah, ai, s int32
	var x, B, c, C, d, aj, ak, D, al, E, am, an, q, F, ao, G int32
	var ap, aq, t, g, ar, H, as, at, au, av, h, aw, I, ax, ay, az int32
	var aA, aB, J, aC, aD, aE, aF, aG, K, aH, aI, y, aJ, aK, r, L int32
	var aL, N, aM, aN, u, i, aO, O, aP, aQ, aR, aS, j, aT, P, aU int32
	var aV, aW, aX, v, k, aY, Q, aZ, a0, a1, a2, l, a3, R, a4, a5 int32
	var a6, a7, w, n, a8, S, a9, ba, bb, bc, o, bd, T, be, bf, bg int32
	var bh int32
	var U, V, W, X, Y int64
	_, _ = am, aJ
	p = l0 - 56
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z != 0 {
		goto q
	}
r:
	s = l0 - 72
	x = l0 - 68
	B = l0 + -64
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG != 1 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = 0
	m.StepsLeft = b - 1
	aJ = Fn14159(m, K, aH+16, aI, 1, c, y, y, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L&64 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	if L&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn9527(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 0 {
		goto v
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aX != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a7 != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto s
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if e == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11381(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn9651(m, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if f == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11381(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(p))) = U
	goto r
B:
	m.StepsLeft = b - 1
	Fn11809(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn11809(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
t:
	C = l0 - 60
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != 0 {
		goto E
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB != 1 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if J == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn14156(m, J)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aD)
o:
	m.StepsLeft = b - 1
	Fn11815(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
E:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak != 1 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if D == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = 0
	m.StepsLeft = b - 1
	am = Fn14173(m, D, al+16, E, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F&64 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	if G != 0 {
		goto f
	}
	if F&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9527(m, q)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn26301(m, q)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	t = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11381(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn9651(m, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11381(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(t))) = V
	goto H
I:
	m.StepsLeft = b - 1
	Fn11809(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
J:
	m.StepsLeft = b - 1
	Fn11809(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
u:
	m.StepsLeft = b - 1
	Fn26301(m, r)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	u = c + 12
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	O = aO - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aQ&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11381(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn9651(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P == 0 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11381(m, j)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(u))) = W
	goto w
K:
	m.StepsLeft = b - 1
	Fn11809(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
L:
	m.StepsLeft = b - 1
	Fn11809(m, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
x:
	v = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11381(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn9651(m, v)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	R = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R == 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a5&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11381(m, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(v))) = X
	goto y
M:
	m.StepsLeft = b - 1
	Fn11809(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto k
N:
	m.StepsLeft = b - 1
	Fn11809(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
z:
	w = c + 52
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	S = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ba&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11381(m, n)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn9651(m, w)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	T = bd - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, o)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(w))) = Y
	goto A
O:
	m.StepsLeft = b - 1
	Fn11809(m, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
P:
	m.StepsLeft = b - 1
	Fn11809(m, o)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3648(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ch, c, ci, aS, cj, D, s, ck, cl, E, cm, aT, aU, ao, ap int32
	var aV, aW, cn, co, aX, F, aY, G, aZ, cp, aq, a0, ar, cq, cr, a1 int32
	var cs, ct, cu, as, cv, cw, a2, cx, cy, at, a3, cz, cA, cB, cC, au int32
	var cD, cE, a4, cF, cG, av, cH, a5, a6, cI, cJ, n, o, p, q, r int32
	var cK, cL, t, cM, u, h, i, j, k, cN, d, a7, a8, H, a9, ba int32
	var x, I, bb, y, aw, bc, bd, J, z, K, cO, A, ax, cP, L, cQ int32
	var N, be, bf, v, bg, cR, O, cS, ay, cT, P, bh, bi, Q, bj, az int32
	var bk, bl, aA, bm, bn, aB, R, bo, bp, bq, aC, cU, br, bs, bt, bu int32
	var cV, S, cW, aD, cX, T, bv, bw, U, bx, by, aE, V, bz, bA, bB int32
	var aF, cY, bC, bD, bE, bF, cZ, W, c0, aG, c1, X, bG, bH, Y, bI int32
	var bJ, c2, Z, aa, bK, bL, w, bM, c3, ab, c4, aH, c5, ac, bN, bO int32
	var ad, bP, aI, bQ, bR, aJ, bS, bT, aK, ae, bU, aL, c6, bV, bW, bX int32
	var bY, bZ, b0, c7, af, c8, aM, c9, ag, b1, b2, ah, b3, b4, aN, ai int32
	var b5, aO, da, b6, b7, b8, b9, ca, cb, db, aj, dc, aP, dd, ak, cc int32
	var cd, al, ce, cf int32
	var l, B, de, df, dg, C, dh, aQ, e, di, am, an, dj, dk, dl, dm float64
	var f float64
	var cg, aR int64
	_, _, _, _, _, _, _, _ = cQ, cS, cW, c0, c2, c4, c8, dc
	g = 0
	ch = m.G0
	c = ch - 32
	m.G0 = c
	ci = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ci != 6 {
		goto t
	}
	D = l0 + 48
	s = *(*int32)(unsafe.Add(b, _consts[31]))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ck == 8 {
		goto u
	}
	aq = s
v:
	a0 = 1
	if aq != 0 {
		goto w
	}
	n = 18
	o = a0
	p = D
	q = g
	r = 9
b:
	m.StepsLeft = a - 1
	Fn9615(m, r, o, q, n, p)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
x:
	m.G0 = c + 32
	m.StepsLeft = a
	return
h:
	cM = *(*int32)(unsafe.Add(b, uint32(D)))
	u = *(*int32)(unsafe.Add(b, uint32(cM-40)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	cN = m.G0
	d = cN - 16
	m.G0 = d
	a7 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a7
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
	a8 = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[32])))
	H = k - i
	a9 = 31
	ba = H >> (uint(a9) % 32)
	x = H ^ ba - ba
	l = base.F64_convert_i32_u(x)
	I = j - h
	bb = I >> (uint(a9) % 32)
	y = I ^ bb - bb
	B = base.F64_convert_i32_u(y)
	if base.F64_eq(B, B)&base.F64_eq(l, l) == a7 {
		goto y
	}
	cg = base.I64_reinterpret_f64(B)
	aw = base.I32_wrap_i64(int64(uint64(cg) >> 32))
	bc = base.I32_wrap_i64(cg)
	if aw-1072693248|bc == 0 {
		goto z
	}
	bd = int32(uint32(aw)>>30) & 2
	aR = base.I64_reinterpret_f64(l)
	J = bd | base.I32_wrap_i64(int64(uint64(aR)>>63))
	z = base.I32_wrap_i64(int64(uint64(aR)>>32)) & 2147483647
	if z|base.I32_wrap_i64(aR) == 0 {
		goto A
	}
	K = aw & 2147483647
	if K|bc == 0 {
		goto B
	}
	if K == 2146435072 {
		goto C
	}
	if base.B2i32(z != 2146435072)&base.B2i32(uint32(z) <= uint32(K+67108864)) == 0 {
		goto D
	}
	if bd != 0 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	dg = Fn26180(m, base.F64_abs(base.F64_div(l, B)))
	b = m.M
	a = m.StepsLeft
	C = dg
G:
	switch J - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		aQ = C
	}
i:
	e = aQ
a:
	cO = m.G0
	A = cO - 16
	m.G0 = A
	ax = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(ax) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(ax) {
		goto L
	}
	m.StepsLeft = a - 1
	cP = Fn26183(m, e, A)
	b = m.M
	a = m.StepsLeft
	am = *(*float64)(unsafe.Add(b, uint32(A)+8))
	an = *(*float64)(unsafe.Add(b, uint32(A)))
	switch cP&3 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	m.StepsLeft = a - 1
	dj = Fn26184(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = dj
d:
	m.G0 = A + 16
	if uint32(x) <= uint32(y) {
		goto P
	}
	c2 = base.B2i32(k < i)
	if k < i {
		goto Q
	}
	Z = h
R:
	if i < k {
		goto S
	}
	aa = k
T:
	bK = d + 8
	bL = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto U
	}
	w = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
V:
	bM = *(*int32)(unsafe.Add(b, uint32(bK)))
	c3 = *(*int32)(unsafe.Add(b, uint32(bL)))
	ab = c3 + 1
	c4 = base.B2i32(ab == 4)
	if ab == 4 {
		goto W
	}
	aH = bM
X:
	if aH == 0 {
		goto j
	}
	c5 = base.I32_div_s(w, int32(-2))
	ac = Z + c5
	bN = w + ac
	if ac < bN {
		goto Y
	}
	bO = ac
Z:
	ad = ac
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == ad {
		goto j
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, ad, aa, t)
	b = m.M
	a = m.StepsLeft
	ad = ad + 1
	goto aa
ab:
	cL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = cL
	goto h
t:
	aS = 6
	m.StepsLeft = a - 1
	Fn9614(m, aS, aS)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj == 0 {
		n = 0
		o = g
		p = g
		q = g
		r = 1
		goto b
	}
c:
	m.StepsLeft = a
	return
k:
	as = l0 + 80
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if cv == 4 {
		goto ac
	}
	a2 = 3
	m.StepsLeft = a - 1
	cx = Fn9639(m, as, c+24, a2)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	if cx != 0 {
		goto l
	}
	n = 0
	o = a2
	p = as
	q = g
	r = 9
	goto b
w:
	cu = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	n = 0
	o = a0
	p = D
	q = cu + 16
	r = 3
	goto b
f:
	ar = l0 - -64
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if cq == 4 {
		goto ad
	}
	a1 = 2
	m.StepsLeft = a - 1
	cs = Fn9639(m, ar, c+28, a1)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	if cs != 0 {
		goto k
	}
	n = 0
	o = a1
	p = ar
	q = g
	r = 9
	goto b
u:
	if s == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(b, uint32(D)))
	E = *(*int32)(unsafe.Add(b, uint32(cl)+16))
	if E == s {
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(s)+16)))
	if cm&1 != 0 {
		goto ae
	}
	aX = E
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	aY = base.B2i32(F == s)
	if F == s {
		G = aY
		goto g
	}
	if F != 0 {
		aX = F
		goto af
	}
	G = aY
g:
	aZ = G
ag:
	if aZ != 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(b, _consts[31]))
	aq = cp
	goto v
ae:
	aT = *(*int32)(unsafe.Add(b, uint32(E)+272))
	if aT == 0 {
		goto ah
	}
	aU = aT + 1
	ao = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = aU - 1
	aV = 0
	aW = base.B2i32(ap != aV)
	if ap == aV {
		G = aW
		goto g
	}
	cn = *(*int32)(unsafe.Add(b, uint32(E)+288))
	co = *(*int32)(unsafe.Add(b, uint32(cn+ao)))
	if co != s {
		aU = ap
		ao = ao + 4
		goto ai
	}
	G = aW
	goto g
ah:
	aZ = 0
	goto ag
ad:
	cr = *(*int32)(unsafe.Add(b, uint32(ar)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = cr
	goto k
l:
	at = l0 + 96
	a3 = 4
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if cz == a3 {
		goto aj
	}
	m.StepsLeft = a - 1
	cB = Fn9639(m, at, c+20, 4)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	if cB != 0 {
		goto m
	}
	n = 0
	o = a3
	p = at
	q = g
	r = 9
	goto b
ac:
	cw = *(*int32)(unsafe.Add(b, uint32(as)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cw
	goto l
m:
	au = l0 + 112
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cD == 4 {
		goto ak
	}
	a4 = 5
	m.StepsLeft = a - 1
	cF = Fn9639(m, au, c+16, a4)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	if cF != 0 {
		goto n
	}
	n = 0
	o = a4
	p = au
	q = g
	r = 9
	goto b
aj:
	cA = *(*int32)(unsafe.Add(b, uint32(at)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = cA
	goto m
n:
	av = l0 + 128
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if cH == 4 {
		goto al
	}
	a6 = 6
	m.StepsLeft = a - 1
	cI = Fn9639(m, av, c+12, a6)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	if cI != 0 {
		goto ab
	}
	n = 0
	o = a6
	p = av
	q = g
	r = 9
	goto b
ak:
	cE = *(*int32)(unsafe.Add(b, uint32(au)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = cE
	goto n
al:
	a5 = *(*int32)(unsafe.Add(b, uint32(av)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a5
	t = a5
	goto h
y:
	e = base.F64_add(l, B)
	goto a
z:
	m.StepsLeft = a - 1
	de = Fn26180(m, l)
	b = m.M
	a = m.StepsLeft
	e = de
	goto a
A:
	switch J - 2 {
	case 0:
		goto am
	case 1:
	default:
		aQ = l
		goto i
	}
	e = float64(-3.141592653589793)
	goto a
am:
	e = float64(3.141592653589793)
	goto a
B:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
an:
	dh = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[33])))
	aQ = dh
	goto i
C:
	if z != 2146435072 {
		goto an
	}
	df = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[34])))
	e = df
	goto a
D:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
E:
	if uint32(z+67108864) < uint32(K) {
		C = float64(0)
		goto G
	}
	goto F
J:
	e = base.F64_add(base.F64_add(C, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
I:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(C, float64(-1.2246467991473532e-16)))
	goto a
H:
	e = base.F64_neg(C)
	goto a
K:
	if uint32(ax) < 1045430272 {
		f = e
		goto d
	}
	m.StepsLeft = a - 1
	di = Fn26184(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = di
	goto d
L:
	f = base.F64_sub(e, e)
	goto d
O:
	m.StepsLeft = a - 1
	dm = Fn26182(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dm)
	goto d
N:
	m.StepsLeft = a - 1
	dl = Fn26184(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dl)
	goto d
M:
	m.StepsLeft = a - 1
	dk = Fn26182(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = dk
	goto d
e:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto x
P:
	if h < j {
		goto ao
	}
	L = j
ap:
	cQ = base.B2i32(j < h)
	if j < h {
		goto aq
	}
	N = i
ar:
	be = d + 8
	bf = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto as
	}
	v = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
at:
	bg = *(*int32)(unsafe.Add(b, uint32(be)))
	cR = *(*int32)(unsafe.Add(b, uint32(bf)))
	O = cR + 1
	cS = base.B2i32(O == 4)
	if O == 4 {
		goto au
	}
	ay = bg
av:
	if ay == 0 {
		goto o
	}
	cT = base.I32_div_s(v, int32(-2))
	P = N + cT
	bh = v + P
	if P < bh {
		goto aw
	}
	bi = P
ax:
	Q = P
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == Q {
		goto o
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, L, Q, t)
	b = m.M
	a = m.StepsLeft
	Q = Q + 1
	goto ay
ao:
	L = h
	goto ap
aq:
	N = k
	goto ar
as:
	v = 1
	goto at
az:
	if j < h {
		goto aA
	}
	az = j
aB:
	bk = 1
	bl = (x - y) << (uint(bk) % 32)
	aA = x << (uint(bk) % 32)
	bm = aA - y
	if j < h {
		goto aC
	}
	bn = H
aD:
	if bn <= 0 {
		goto aE
	}
	aE = L
	V = bm
	bz = N
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == az {
		goto e
	}
	bA = 1
	bB = aE + bA
	aF = 0
	cY = base.B2i32(aF <= V)
	bC = bz + cY
	bD = d + 8
	bE = d + 12
	bF = *(*int32)(unsafe.Add(b, uint32(bD)))
	cZ = *(*int32)(unsafe.Add(b, uint32(bE)))
	W = cZ + bA
	c0 = base.B2i32(W == 4)
	if W == 4 {
		goto aG
	}
	aG = bF
aH:
	if aG == 0 {
		goto p
	}
	c1 = base.I32_div_s(v, int32(-2))
	X = bC + c1
	bG = v + X
	if X < bG {
		goto aI
	}
	bH = X
aJ:
	Y = X
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bH == Y {
		goto p
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, bB, Y, t)
	b = m.M
	a = m.StepsLeft
	Y = Y + 1
	goto aK
o:
	if O == 4 {
		goto aL
	}
	bj = O
aM:
	*(*int32)(unsafe.Add(b, uint32(bf))) = bj
	*(*int32)(unsafe.Add(b, uint32(be))) = ay
	goto az
au:
	ay = base.B2i32(bg == 0)
	goto av
aw:
	bi = bh
	goto ax
aL:
	bj = 0
	goto aM
aA:
	az = h
	goto aB
aC:
	bn = 0 - H
	goto aD
aE:
	aB = L
	R = bm
	bo = N
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == az {
		goto e
	}
	bp = 1
	bq = aB + bp
	aC = 0
	cU = base.B2i32(aC <= R)
	br = bo - cU
	bs = d + 8
	bt = d + 12
	bu = *(*int32)(unsafe.Add(b, uint32(bs)))
	cV = *(*int32)(unsafe.Add(b, uint32(bt)))
	S = cV + bp
	cW = base.B2i32(S == 4)
	if S == 4 {
		goto aO
	}
	aD = bu
aP:
	if aD == 0 {
		goto q
	}
	cX = base.I32_div_s(v, int32(-2))
	T = br + cX
	bv = v + T
	if T < bv {
		goto aQ
	}
	bw = T
aR:
	U = T
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bw == U {
		goto q
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, bq, U, t)
	b = m.M
	a = m.StepsLeft
	U = U + 1
	goto aS
aT:
	if aC <= R {
		goto aU
	}
	by = aA
aV:
	aB = bq
	R = by + R
	bo = br
	goto aN
q:
	if S == 4 {
		goto aW
	}
	bx = S
aX:
	*(*int32)(unsafe.Add(b, uint32(bt))) = bx
	*(*int32)(unsafe.Add(b, uint32(bs))) = aD
	goto aT
aO:
	aD = base.B2i32(bu == aC)
	goto aP
aQ:
	bw = bv
	goto aR
aW:
	bx = 0
	goto aX
aU:
	by = bl
	goto aV
aY:
	if aF <= V {
		goto aZ
	}
	bJ = aA
a0:
	aE = bB
	V = bJ + V
	bz = bC
	goto aF
p:
	if W == 4 {
		goto a1
	}
	bI = W
a2:
	*(*int32)(unsafe.Add(b, uint32(bE))) = bI
	*(*int32)(unsafe.Add(b, uint32(bD))) = aG
	goto aY
aG:
	aG = base.B2i32(bF == aF)
	goto aH
aI:
	bH = bG
	goto aJ
a1:
	bI = 0
	goto a2
aZ:
	bJ = bl
	goto a0
Q:
	Z = j
	goto R
S:
	aa = i
	goto T
U:
	w = 1
	goto V
a3:
	if k < i {
		goto a4
	}
	aI = k
a5:
	bQ = 1
	bR = (y - x) << (uint(bQ) % 32)
	aJ = y << (uint(bQ) % 32)
	bS = aJ - x
	if k < i {
		goto a6
	}
	bT = I
a7:
	if bT <= 0 {
		goto a8
	}
	aN = aa
	ai = bS
	b5 = Z
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == aI {
		goto e
	}
	aO = 0
	da = base.B2i32(aO <= ai)
	b6 = b5 + da
	b7 = 1
	b8 = aN + b7
	b9 = d + 8
	ca = d + 12
	cb = *(*int32)(unsafe.Add(b, uint32(b9)))
	db = *(*int32)(unsafe.Add(b, uint32(ca)))
	aj = db + b7
	dc = base.B2i32(aj == 4)
	if aj == 4 {
		goto ba
	}
	aP = cb
bb:
	if aP == 0 {
		goto r
	}
	dd = base.I32_div_s(w, int32(-2))
	ak = b6 + dd
	cc = w + ak
	if ak < cc {
		goto bc
	}
	cd = ak
bd:
	al = ak
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cd == al {
		goto r
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, al, b8, t)
	b = m.M
	a = m.StepsLeft
	al = al + 1
	goto be
j:
	if ab == 4 {
		goto bf
	}
	bP = ab
bg:
	*(*int32)(unsafe.Add(b, uint32(bL))) = bP
	*(*int32)(unsafe.Add(b, uint32(bK))) = aH
	goto a3
W:
	aH = base.B2i32(bM == 0)
	goto X
Y:
	bO = bN
	goto Z
bf:
	bP = 0
	goto bg
a4:
	aI = i
	goto a5
a6:
	bT = 0 - I
	goto a7
a8:
	aK = aa
	ae = bS
	bU = Z
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK == aI {
		goto e
	}
	aL = 0
	c6 = base.B2i32(aL <= ae)
	bV = bU - c6
	bW = 1
	bX = aK + bW
	bY = d + 8
	bZ = d + 12
	b0 = *(*int32)(unsafe.Add(b, uint32(bY)))
	c7 = *(*int32)(unsafe.Add(b, uint32(bZ)))
	af = c7 + bW
	c8 = base.B2i32(af == 4)
	if af == 4 {
		goto bi
	}
	aM = b0
bj:
	if aM == 0 {
		goto s
	}
	c9 = base.I32_div_s(w, int32(-2))
	ag = bV + c9
	b1 = w + ag
	if ag < b1 {
		goto bk
	}
	b2 = ag
bl:
	ah = ag
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 == ah {
		goto s
	}
	m.StepsLeft = a - 1
	Fn3878(m, u, ah, bX, t)
	b = m.M
	a = m.StepsLeft
	ah = ah + 1
	goto bm
bn:
	if aL <= ae {
		goto bo
	}
	b4 = aJ
bp:
	aK = bX
	ae = b4 + ae
	bU = bV
	goto bh
s:
	if af == 4 {
		goto bq
	}
	b3 = af
br:
	*(*int32)(unsafe.Add(b, uint32(bZ))) = b3
	*(*int32)(unsafe.Add(b, uint32(bY))) = aM
	goto bn
bi:
	aM = base.B2i32(b0 == aL)
	goto bj
bk:
	b2 = b1
	goto bl
bq:
	b3 = 0
	goto br
bo:
	b4 = bR
	goto bp
bs:
	if aO <= ai {
		goto bt
	}
	cf = aJ
bu:
	aN = b8
	ai = cf + ai
	b5 = b6
	goto a9
r:
	if aj == 4 {
		goto bv
	}
	ce = aj
bw:
	*(*int32)(unsafe.Add(b, uint32(ca))) = ce
	*(*int32)(unsafe.Add(b, uint32(b9))) = aP
	goto bs
ba:
	aP = base.B2i32(cb == aO)
	goto bb
bc:
	cd = cc
	goto bd
bv:
	ce = 0
	goto bw
bt:
	cf = bR
	goto bu
}
func Fn3850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var ar, a5, c, as, at, A, au, d, av, k, B, aw, ax, e, l, ay int32
	var f, n, a6, az, C, aA, o, D, s, E, g, aB, aC, aD, F, p int32
	var aE, h, aF, aG, aH, q, G, aI, i, aJ, aK, aL, H, I, aM, aN int32
	var aO, aP, aQ, t, J, j, a7, aR, K, L, aS, aT, u, aU, aV, N int32
	var a8, aW, aX, a9, aY, aZ, ba, O, a0, P, a1, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, ah, r, ai int32
	var aj, ak, w, al, am, an, bb, a2, a3, x, ao, ap, aq, bc, y, z int32
	var bd, a4, be int32
	ar = 0
	a5 = m.G0
	c = a5 - 1408
	m.G0 = c
	as = 3
	at = l4 << (uint(as) % 32)
	A = -32
	au = 4
	d = at&A | au
	av = 28
	k = at | av
	B = 1
	aw = 2
	ax = l3 << (uint(aw) % 32)
	e = ax&A | aw
	l = ax | 30
	ay = l2 << (uint(as) % 32)
	f = ay&A | au
	n = ay | av
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ar < az {
		C = az
	} else {
		C = ar
	}
	aA = l0 + 2064
	o = aA
	D = C
	s = 2147483647
	E = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if D != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(o-2048)))
			if g < f {
				aB = (g - f) << 1
				F = n
				p = aB * aB
			} else {
				if n < g {
					aC = (g - n) << 1
					F = f
					p = aC * aC
				} else {
					if (f+n)>>(uint(B)%32) < g {
						aD = f
					} else {
						aD = n
					}
					F = aD
					p = 0
				}
			}
			aE = (g - F) << 1
			h = *(*int32)(unsafe.Add(b, uint32(o-1024)))
			if h < e {
				aF = (h - e) * 3
				q = p + aF*aF
				G = l
			} else {
				if l < h {
					aG = (h - l) * 3
					q = p + aG*aG
					G = e
				} else {
					if (e+l)>>(uint(B)%32) < h {
						aH = e
					} else {
						aH = l
					}
					q = p
					G = aH
				}
			}
			aI = (h - G) * 3
			i = *(*int32)(unsafe.Add(b, uint32(o)))
			if i < d {
				aJ = i - d
				H = q + aJ*aJ
				I = k
			} else {
				if k < i {
					aK = i - k
					H = q + aK*aK
					I = d
				} else {
					if (d+k)>>(uint(B)%32) < i {
						aL = d
					} else {
						aL = k
					}
					H = q
					I = aL
				}
			}
			*(*int32)(unsafe.Add(b, uint32(E))) = H
			aM = i - I
			aN = aI*aI + aE*aE + aM*aM
			if aN < s {
				aO = aN
			} else {
				aO = s
			}
			aP = 4
			o = o + aP
			D = D - 1
			s = aO
			E = E + aP
			continue
		}
		break
		break
	}
	aQ = 0
	t = aQ
	J = c + 384
	j = aQ
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if t == C {
			break
		}
		a7 = *(*int32)(unsafe.Add(b, uint32(J)))
		if a7 <= s {
			*(*uint8)(unsafe.Add(b, uint32(c+128+j))) = uint8(t)
			aR = j + 1
		} else {
			aR = j
		}
		t = t + 1
		J = J + 4
		j = aR
		continue
		break
	}
	K = 127
	L = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if K < 0 {
			break
		}
		*(*int32)(unsafe.Add(b, uint32(L))) = 2147483647
		K = K - 1
		L = L + 4
		continue
		break
	}
	aS = 0
	if aS < j {
		aT = j
	} else {
		aT = aS
	}
	u = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if aT != u {
			aU = 3
			aV = int32(*(*uint8)(unsafe.Add(b, uint32(c+128+u))))
			N = aV << 2
			a8 = *(*int32)(unsafe.Add(b, uint32(l0+1040+N)))
			aW = e - a8
			aX = aW * aU
			a9 = *(*int32)(unsafe.Add(b, uint32(N+(l0+16))))
			aY = f - a9
			aZ = aY << 1
			ba = *(*int32)(unsafe.Add(b, uint32(N+aA)))
			O = d - ba
			P = c + 384
			Q = c
			S = aX*aX + aZ*aZ + O*O
			U = aU
			W = aY<<6 + 256
			a0 = P
			a1 = Q
			R = S
			T = U
			V = W
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if 0 <= T {
					Y = a0
					aa = 7
					ac = a1
					ae = R
					ag = aW*72 + 144
					X = Y
					Z = aa
					ab = ac
					ad = ae
					af = ag
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= Z {
							ah = ad
							ai = X
							ak = O<<4 - -64
							al = ab
							an = 3
							v = ah
							r = ai
							aj = ak
							w = al
							am = an
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= am {
									bb = *(*int32)(unsafe.Add(b, uint32(r)))
									if v < bb {
										*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(aV)
										*(*int32)(unsafe.Add(b, uint32(r))) = v
									} else {
									}
									a2 = 1
									ah = v + aj
									ai = r + 4
									ak = aj + 128
									al = w + a2
									an = am - a2
									v = ah
									r = ai
									aj = ak
									w = al
									am = an
									continue
								}
								break
								break
							}
							Y = r
							aa = Z - 1
							ac = w
							ae = ad + af
							ag = af + 288
							X = Y
							Z = aa
							ab = ac
							ad = ae
							af = ag
							continue
						}
						break
						break
					}
					P = X
					Q = ab
					S = R + V
					U = T - 1
					W = V + 512
					a0 = P
					a1 = Q
					R = S
					T = U
					V = W
					continue
				}
				break
				break
			}
			u = u + 1
			continue
		}
		break
		break
	}
	a3 = c
	x = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if x != 4 {
			ao = a3
			ap = 0
			aq = l3<<6&-512 + l4<<1&-8
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if ap != 8 {
					bc = *(*int32)(unsafe.Add(b, uint32(a6+l2&1073741820<<2+x<<2)))
					y = 0
					z = ao
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if y != 8 {
							bd = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
							a4 = 1
							be = bd + a4
							*(*uint16)(unsafe.Add(b, uint32(y+(bc+aq)))) = uint16(be)
							y = y + 2
							z = z + a4
							continue
						}
						break
						break
					}
					ao = z
					ap = ap + 1
					aq = aq - -64
					continue
				}
				break
				break
			}
			a3 = ao
			x = x + 1
			continue
		}
		break
		break
	}
	m.G0 = c + 1408
	m.StepsLeft = a
	return
}
func Fn4369(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, di, e, bE, dj, bF, dk, aC, dl, dm, bG, bH, dn, bI, bJ, bK int32
	var bL, do, bM, dp, f, am, dq, Z, an, dr, ds, dt, du, bN, dv, bO int32
	var bP, aD, C, bQ, aa, D, bR, bS, dw, aE, aF, dx, bT, aG, U, ao int32
	var aH, bU, aI, dy, bV, dz, aJ, aK, u, E, F, bW, bX, ap, dA, aq int32
	var bY, dB, dC, dD, V, bZ, b0, b1, b2, ar, as, aL, aM, v, G, b3 int32
	var b4, dE, aN, aO, dF, b5, aP, b6, ab, ac, H, b7, aQ, dG, b8, dH int32
	var aR, b9, g, k, l, w, ca, I, cb, cc, dI, aS, aT, dJ, cd, aU int32
	var ce, ad, ae, J, cf, aV, dK, cg, dL, aW, ch, h, n, o, ci, cj int32
	var ck, cl, aX, cm, cn, aY, aZ, a0, at, co, a1, a2, a3, a4, dM, cp int32
	var cq, cr, dN, dO, a5, cs, dP, dQ, a6, a7, ct, K, c, dR, dS, dT int32
	var dU, dV, dW, dX, dY, cu, x, dZ, cv, cw, d0, d1, a8, a9, W, d2 int32
	var af, ag, d3, d4, d5, d6, cx, d7, cy, cz, ba, L, cA, ah, N, cB int32
	var cC, d8, bb, bc, d9, cD, bd, X, au, be, cE, bf, ea, cF, eb, bg int32
	var bh, y, O, P, cG, cH, av, ec, aw, cI, cJ, ed, ee, Y, cK, cL int32
	var cM, cN, ax, ay, bi, bj, z, Q, cO, cP, ef, bk, bl, eg, cQ, bm int32
	var cR, ai, aj, R, cS, bn, eh, cT, ei, bo, cU, i, p, q, A, cV int32
	var S, cW, cX, ej, bp, bq, ek, cY, br, cZ, ak, al, T, c0, bs, el int32
	var c1, em, bt, c2, j, r, s, c3, c4, c5, c6, bu, c7, c8, bv, bw int32
	var bx, az, c9, by, bz, bA, aA, en, da, db, dc, eo, ep, bB, dd, eq int32
	var de, er, bC, bD, df, dg, es, t, d, et, eu, ev, ew, ex, ey, ez int32
	var eA, dh, B, eB, eC, eD, eE int32
	aB = 0
	di = m.G0
	e = di - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB
	bE = 1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dj != bE {
		goto Y
	}
	aC = l0 + 48
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dl == 6 {
		goto Z
	}
	bG = 1
	m.StepsLeft = b - 1
	bH = Fn9632(m, aC, bG)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bH != 0 {
		bM = bH
		goto q
	}
	bI = aC
	bJ = 9
	bK = bG
	bL = 4
aa:
	m.StepsLeft = b - 1
	Fn9615(m, bJ, bK, 0, bL, bI)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
l:
	m.G0 = e + 32
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4267(m, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f = bM + 16
	am = 0
	dq = m.G0
	Z = dq + -64
	m.G0 = Z
	an = e + 28
	m.StepsLeft = b - 1
	dr = Fn22610(m, an)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		K = am
		goto i
	}
	if f == 0 {
		goto ab
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dt == 0 {
		K = am
		goto i
	}
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if bN != 0 {
		goto ac
	}
	aq = f
ad:
	bY = *(*int32)(unsafe.Add(a, _consts[36]))
	dB = *(*int32)(unsafe.Add(a, _consts[37]))
	dC = *(*int32)(unsafe.Add(a, _consts[38]))
	dD = *(*int32)(unsafe.Add(a, _consts[39]))
	V = int32(uint32(bY) >> 1)
	bZ = bY
	b0 = am
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(dC+V<<1))))
	if bN == 0 {
		goto af
	}
	cl = dD + b1<<1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if base.B2i32(aX == 0)|base.B2i32(aX != cm) != 0 {
		a1 = aX
		a2 = cm
		goto r
	}
	cn = 1
	aY = aq + cn
	aZ = cl + cn
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if at == 0 {
		a1 = at
		a2 = a0
		goto r
	}
	co = 1
	if at == a0 {
		aY = aY + co
		aZ = aZ + co
		goto ag
	}
	a1 = at
	a2 = a0
r:
	a3 = a1 - a2
ah:
	if a3 < 0 {
		a6 = V
		a7 = b0
		goto s
	}
	if a3 != 0 {
		a6 = bZ
		a7 = V
		goto s
	}
	a4 = 0
	dM = *(*int32)(unsafe.Add(a, _consts[40]))
	cp = int32(*(*int16)(unsafe.Add(a, uint32(dM+V<<1))))
	if cp < a4 {
		goto ai
	}
aj:
	cq = *(*int32)(unsafe.Add(a, _consts[41]))
	cr = cp & 4095
	if uint32(cq) <= uint32(cr) {
		K = a4
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, _consts[42]))
	dO = *(*int32)(unsafe.Add(a, _consts[43]))
	a5 = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(dN+(dO-a5)*cq<<(uint(a5)%32)+cr<<(uint(a5)%32)))))
	if cs == 0 {
		K = a4
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, _consts[44]))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP+cs<<1))))
	K = dQ
i:
	m.G0 = Z - -64
	c = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < c {
		goto ak
	}
	cv = K & 65535
	m.StepsLeft = b - 1
	cw = Fn11441(m, cv)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cw
	m.StepsLeft = b - 1
	Fn11447(m, cw)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	a8 = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 & 65535
	if uint32(cv) <= uint32(a9) {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	d2 = m.G0
	af = d2 + -64
	m.G0 = af
	ag = e + 28
	m.StepsLeft = b - 1
	d3 = Fn22610(m, ag)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		t = W
		goto f
	}
	if f == 0 {
		goto am
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d5 == 0 {
		t = W
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[35]))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if cx != 0 {
		goto an
	}
	aw = f
ao:
	cI = *(*int32)(unsafe.Add(a, _consts[36]))
	cJ = *(*int32)(unsafe.Add(a, _consts[37]))
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	ee = *(*int32)(unsafe.Add(a, _consts[39]))
	Y = int32(uint32(cI) >> 1)
	cK = cI
	cL = W
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ed+Y<<1))))
	if cx == 0 {
		goto aq
	}
	c6 = ee + cM<<1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if base.B2i32(bu == 0)|base.B2i32(bu != c7) != 0 {
		by = bu
		bz = c7
		goto t
	}
	c8 = 1
	bv = aw + c8
	bw = c6 + c8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if az == 0 {
		by = az
		bz = bx
		goto t
	}
	c9 = 1
	if az == bx {
		bv = bv + c9
		bw = bw + c9
		goto ar
	}
	by = az
	bz = bx
t:
	bA = by - bz
as:
	if bA < 0 {
		bC = Y
		bD = cL
		goto u
	}
	if bA != 0 {
		bC = cK
		bD = Y
		goto u
	}
	aA = 0
	en = *(*int32)(unsafe.Add(a, _consts[40]))
	da = int32(*(*int16)(unsafe.Add(a, uint32(en+Y<<1))))
	if da < aA {
		goto at
	}
au:
	db = *(*int32)(unsafe.Add(a, _consts[41]))
	dc = da & 4095
	if uint32(db) <= uint32(dc) {
		t = aA
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, _consts[42]))
	ep = *(*int32)(unsafe.Add(a, _consts[43]))
	bB = 1
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(eo+(ep-bB)*db<<(uint(bB)%32)+dc<<(uint(bB)%32)))))
	if dd == 0 {
		t = aA
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, _consts[44]))
	de = eq + dd<<1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	if uint32(a9) < uint32(er) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 8
	t = aA
f:
	m.G0 = af - -64
	d = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < d {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn9682(m, l1, t)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a8 = a8 + 1
	goto al
Y:
	bF = 1
	m.StepsLeft = b - 1
	Fn9614(m, bF, bF)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		bI = aB
		bJ = bE
		bK = aB
		bL = 0
		goto aa
	}
a:
	m.StepsLeft = b
	return
Z:
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = dm
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	K = am
	goto i
v:
	K = 0
	goto i
ac:
	m.StepsLeft = b - 1
	dv = Fn26287(m, f)
	a = m.M
	b = m.StepsLeft
	if 60 <= uint32(dv) {
		goto ax
	}
	bO = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bP == bO {
		ap = Z
		goto m
	}
	aD = f
	C = bP
	bQ = bO
	aa = Z
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = aD + 1
	if base.I32_extend8_s(C) < 0 {
		goto w
	}
	bR = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(C&255)+uint32(_consts[45]))))
	switch bS {
	case 0:
		goto w
	case 1:
		goto az
	case 2:
		u = D
		E = C
		F = bR
		goto j
	default:
	}
	u = D
	E = bS
	F = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(E)
	bW = aa + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bX != 0 {
		aD = u
		C = bX
		bQ = F
		aa = bW
		goto ay
	}
	ap = bW
m:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dA)
	aq = Z
	goto ad
ax:
	*(*int32)(unsafe.Add(a, uint32(an))) = 15
	goto v
n:
	u = U
	E = ao
	F = aK
	goto j
aA:
	aK = 1
	goto n
x:
	if aG&255 == 0 {
		ap = aa
		goto m
	}
	U = aD + 2
	ao = aG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ao) < 0 {
		goto y
	}
	aH = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ao&255)+uint32(_consts[45]))))
	switch bU {
	case 0:
		goto y
	case 1:
		goto aC
	case 2:
		goto aA
	default:
		u = U
		E = bU
		F = aH
		goto j
	}
az:
	if bQ&255 != 0 {
		u = D
		E = C
		F = bR
		goto j
	}
	aE = 0
	aF = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if aF < aE {
		u = D
		E = C
		F = aE
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[45]))))
	bT = 1
	if uint32(bT) < uint32((dx-bT)&255) {
		u = D
		E = C
		F = aE
		goto j
	}
	aG = aF
	goto x
w:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = dw
	goto x
aD:
	ap = aa
	goto m
z:
	if aJ&255 != 0 {
		U = U + 1
		ao = aJ
		goto aB
	}
	goto aD
y:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aJ = dz
	goto z
aC:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if aI < 0 {
		aK = aH
		goto n
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[45]))))
	bV = 1
	if uint32((dy-bV)&255) <= uint32(bV) {
		aJ = aI
		goto z
	}
	aK = aH
	goto n
af:
	b2 = 0
	ar = aq
	as = dB + b1<<1
	aL = b2
	aM = b2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ar + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if G == 0 {
		goto aF
	}
	if G < 0 {
		goto A
	}
	b3 = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[45]))))
	switch b4 {
	case 0:
		goto A
	case 1:
		goto aG
	case 2:
		g = G
		k = v
		l = b3
		goto b
	default:
	}
	g = b4
	k = v
	l = 0
b:
	w = as + 1
	ca = 0
	I = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if I == ca {
		goto aH
	}
	if I < 0 {
		goto B
	}
	cb = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[45]))))
	switch cc {
	case 0:
		goto B
	case 1:
		goto aI
	case 2:
		h = I
		n = w
		o = cb
		goto c
	default:
	}
	h = cc
	n = w
	o = 0
c:
	if (h|g)&255 != 0 {
		goto aJ
	}
	ck = ca
aK:
	a3 = ck
	goto ah
aF:
	g = 0
	k = v
	l = aL
	goto b
C:
	g = ac
	k = H
	l = ab
	goto b
aL:
	g = ac
	k = H
	l = 1
	goto b
D:
	b6 = ar + 2
	ab = 0
	if aP&255 == ab {
		goto aM
	}
	ac = aP
	H = b6
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ac) < 0 {
		goto E
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255)+uint32(_consts[45]))))
	switch b7 {
	case 0:
		goto E
	case 1:
		goto aO
	case 2:
		goto aL
	default:
		g = b7
		k = H
		l = ab
		goto b
	}
aG:
	if aL&255 != 0 {
		g = G
		k = v
		l = b3
		goto b
	}
	aN = 0
	aO = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aO < aN {
		g = G
		k = v
		l = aN
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[45]))))
	b5 = 1
	if uint32(b5) < uint32((dF-b5)&255) {
		g = G
		k = v
		l = aN
		goto b
	}
	aP = aO
	goto D
A:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aP = dE
	goto D
aM:
	g = 0
	k = b6
	l = ab
	goto b
aP:
	g = 0
	k = b9
	l = ab
	goto b
F:
	b9 = H + 1
	if aR&255 != 0 {
		ac = aR
		H = b9
		goto aN
	}
	goto aP
E:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aR = dH
	goto F
aO:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if aQ < 0 {
		goto C
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[45]))))
	b8 = 1
	if uint32(b8) < uint32((dG-b8)&255) {
		goto C
	}
	aR = aQ
	goto F
aH:
	h = 0
	n = w
	o = aM
	goto c
G:
	h = ae
	n = J
	o = ad
	goto c
aQ:
	h = ae
	n = J
	o = 1
	goto c
H:
	ce = as + 2
	ad = 0
	if aU&255 == ad {
		goto aR
	}
	ae = aU
	J = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ae) < 0 {
		goto I
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ae&255)+uint32(_consts[45]))))
	switch cf {
	case 0:
		goto I
	case 1:
		goto aT
	case 2:
		goto aQ
	default:
		h = cf
		n = J
		o = ad
		goto c
	}
aI:
	if aM&255 != 0 {
		h = I
		n = w
		o = cb
		goto c
	}
	aS = 0
	aT = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if aT < aS {
		h = I
		n = w
		o = aS
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[45]))))
	cd = 1
	if uint32(cd) < uint32((dJ-cd)&255) {
		h = I
		n = w
		o = aS
		goto c
	}
	aU = aT
	goto H
B:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aU = dI
	goto H
aR:
	h = 0
	n = ce
	o = ad
	goto c
aU:
	h = 0
	n = ch
	o = ad
	goto c
J:
	ch = J + 1
	if aW&255 != 0 {
		ae = aW
		J = ch
		goto aS
	}
	goto aU
I:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aW = dL
	goto J
aT:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if aV < 0 {
		goto G
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[45]))))
	cg = 1
	if uint32(cg) < uint32((dK-cg)&255) {
		goto G
	}
	aW = aV
	goto J
aJ:
	ci = 255
	cj = g&ci - h&ci
	if cj == 0 {
		ar = k
		as = n
		aL = l
		aM = o
		goto aE
	}
	ck = cj
	goto aK
s:
	ct = int32(uint32(a6+a7) >> 1)
	if V != ct {
		V = ct
		bZ = a6
		b0 = a7
		goto ae
	}
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(an))) = -122
	goto aj
ak:
	if uint32(c) <= 31 {
		goto aV
	}
	if uint32(c+128) <= 8 {
		goto aW
	}
	if uint32(c-65536) <= 34 {
		goto aX
	}
	if c&-32 == 65792 {
		goto aY
	}
	if uint32(c-66048) <= 13 {
		goto aZ
	}
	if uint32(c-66304) <= 21 {
		goto a0
	}
	if uint32(c-66560) <= 8 {
		goto a1
	}
	if c&-2 == 66816 {
		goto a2
	}
	cu = 8838621
a3:
	x = cu
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	m.StepsLeft = b - 1
	Fn4345(m, 0, c, 8532191, e+16)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
aV:
	dR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[46])))
	x = dR
	goto g
aW:
	dS = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[47])))
	x = dS
	goto g
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[48])))
	x = dT
	goto g
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[49])))
	x = dU
	goto g
aZ:
	dV = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[50])))
	x = dV
	goto g
a0:
	dW = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[51])))
	x = dW
	goto g
a1:
	dX = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[52])))
	x = dX
	goto g
a2:
	dY = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[53])))
	cu = dY
	goto a3
am:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	t = W
	goto f
an:
	m.StepsLeft = b - 1
	d7 = Fn26287(m, f)
	a = m.M
	b = m.StepsLeft
	if 60 <= uint32(d7) {
		goto a4
	}
	cy = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cz == cy {
		av = af
		goto o
	}
	ba = f
	L = cz
	cA = cy
	ah = af
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ba + 1
	if base.I32_extend8_s(L) < 0 {
		goto K
	}
	cB = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(L&255)+uint32(_consts[45]))))
	switch cC {
	case 0:
		goto K
	case 1:
		goto a6
	case 2:
		y = N
		O = L
		P = cB
		goto k
	default:
	}
	y = N
	O = cC
	P = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(O)
	cG = ah + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH != 0 {
		ba = y
		L = cH
		cA = P
		ah = cG
		goto a5
	}
	av = cG
o:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ec)
	aw = af
	goto ao
a4:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 15
	t = W
	goto f
p:
	y = X
	O = au
	P = bh
	goto k
a7:
	bh = 1
	goto p
L:
	if bd&255 == 0 {
		av = ah
		goto o
	}
	X = ba + 2
	au = bd
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(au) < 0 {
		goto M
	}
	be = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[45]))))
	switch cE {
	case 0:
		goto M
	case 1:
		goto a9
	case 2:
		goto a7
	default:
		y = X
		O = cE
		P = be
		goto k
	}
a6:
	if cA&255 != 0 {
		y = N
		O = L
		P = cB
		goto k
	}
	bb = 0
	bc = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if bc < bb {
		y = N
		O = L
		P = bb
		goto k
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[45]))))
	cD = 1
	if uint32(cD) < uint32((d9-cD)&255) {
		y = N
		O = L
		P = bb
		goto k
	}
	bd = bc
	goto L
K:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bd = d8
	goto L
ba:
	av = ah
	goto o
N:
	if bg&255 != 0 {
		X = X + 1
		au = bg
		goto a8
	}
	goto ba
M:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bg = eb
	goto N
a9:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if bf < 0 {
		bh = be
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[45]))))
	cF = 1
	if uint32((ea-cF)&255) <= uint32(cF) {
		bg = bf
		goto N
	}
	bh = be
	goto p
av:
	dg = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(de+a9<<(uint(dg)%32))+2)))
	t = cJ + es<<(uint(dg)%32)
	goto f
bb:
	t = 0
	goto f
aq:
	cN = 0
	ax = aw
	ay = cJ + cM<<1
	bi = cN
	bj = cN
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = ax + 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if Q == 0 {
		goto bd
	}
	if Q < 0 {
		goto O
	}
	cO = 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[45]))))
	switch cP {
	case 0:
		goto O
	case 1:
		goto be
	case 2:
		i = Q
		p = z
		q = cO
		goto d
	default:
	}
	i = cP
	p = z
	q = 0
d:
	A = ay + 1
	cV = 0
	S = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if S == cV {
		goto bf
	}
	if S < 0 {
		goto P
	}
	cW = 1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[45]))))
	switch cX {
	case 0:
		goto P
	case 1:
		goto bg
	case 2:
		j = S
		r = A
		s = cW
		goto e
	default:
	}
	j = cX
	r = A
	s = 0
e:
	if (j|i)&255 != 0 {
		goto bh
	}
	c5 = cV
bi:
	bA = c5
	goto as
bd:
	i = 0
	p = z
	q = bi
	goto d
Q:
	i = aj
	p = R
	q = ai
	goto d
bj:
	i = aj
	p = R
	q = 1
	goto d
R:
	cR = ax + 2
	ai = 0
	if bm&255 == ai {
		goto bk
	}
	aj = bm
	R = cR
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(aj) < 0 {
		goto S
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aj&255)+uint32(_consts[45]))))
	switch cS {
	case 0:
		goto S
	case 1:
		goto bm
	case 2:
		goto bj
	default:
		i = cS
		p = R
		q = ai
		goto d
	}
be:
	if bi&255 != 0 {
		i = Q
		p = z
		q = cO
		goto d
	}
	bk = 0
	bl = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bl < bk {
		i = Q
		p = z
		q = bk
		goto d
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[45]))))
	cQ = 1
	if uint32(cQ) < uint32((eg-cQ)&255) {
		i = Q
		p = z
		q = bk
		goto d
	}
	bm = bl
	goto R
O:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bm = ef
	goto R
bk:
	i = 0
	p = cR
	q = ai
	goto d
bn:
	i = 0
	p = cU
	q = ai
	goto d
T:
	cU = R + 1
	if bo&255 != 0 {
		aj = bo
		R = cU
		goto bl
	}
	goto bn
S:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bo = ei
	goto T
bm:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if bn < 0 {
		goto Q
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[45]))))
	cT = 1
	if uint32(cT) < uint32((eh-cT)&255) {
		goto Q
	}
	bo = bn
	goto T
bf:
	j = 0
	r = A
	s = bj
	goto e
U:
	j = al
	r = T
	s = ak
	goto e
bo:
	j = al
	r = T
	s = 1
	goto e
V:
	cZ = ay + 2
	ak = 0
	if br&255 == ak {
		goto bp
	}
	al = br
	T = cZ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(al) < 0 {
		goto W
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(al&255)+uint32(_consts[45]))))
	switch c0 {
	case 0:
		goto W
	case 1:
		goto br
	case 2:
		goto bo
	default:
		j = c0
		r = T
		s = ak
		goto e
	}
bg:
	if bj&255 != 0 {
		j = S
		r = A
		s = cW
		goto e
	}
	bp = 0
	bq = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if bq < bp {
		j = S
		r = A
		s = bp
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[45]))))
	cY = 1
	if uint32(cY) < uint32((ek-cY)&255) {
		j = S
		r = A
		s = bp
		goto e
	}
	br = bq
	goto V
P:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	br = ej
	goto V
bp:
	j = 0
	r = cZ
	s = ak
	goto e
bs:
	j = 0
	r = c2
	s = ak
	goto e
X:
	c2 = T + 1
	if bt&255 != 0 {
		al = bt
		T = c2
		goto bq
	}
	goto bs
W:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bt = em
	goto X
br:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if bs < 0 {
		goto U
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[45]))))
	c1 = 1
	if uint32(c1) < uint32((el-c1)&255) {
		goto U
	}
	bt = bs
	goto X
bh:
	c3 = 255
	c4 = i&c3 - j&c3
	if c4 == 0 {
		ax = p
		ay = r
		bi = q
		bj = s
		goto bc
	}
	c5 = c4
	goto bi
u:
	df = int32(uint32(bC+bD) >> 1)
	if Y != df {
		Y = df
		cK = bC
		cL = bD
		goto ap
	}
	goto bb
at:
	*(*int32)(unsafe.Add(a, uint32(ag))) = -122
	goto au
aw:
	if uint32(d) <= 31 {
		goto bt
	}
	if uint32(d+128) <= 8 {
		goto bu
	}
	if uint32(d-65536) <= 34 {
		goto bv
	}
	if d&-32 == 65792 {
		goto bw
	}
	if uint32(d-66048) <= 13 {
		goto bx
	}
	if uint32(d-66304) <= 21 {
		goto by
	}
	if uint32(d-66560) <= 8 {
		goto bz
	}
	if d&-2 == 66816 {
		goto bA
	}
	dh = 8838621
bB:
	B = dh
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn4345(m, 0, d, 8532191, e)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11500(m, eC)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto l
bt:
	et = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[46])))
	B = et
	goto h
bu:
	eu = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[47])))
	B = eu
	goto h
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[48])))
	B = ev
	goto h
bw:
	ew = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[49])))
	B = ew
	goto h
bx:
	ex = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[50])))
	B = ex
	goto h
by:
	ey = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[51])))
	B = ey
	goto h
bz:
	ez = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[52])))
	B = ez
	goto h
bA:
	eA = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[53])))
	dh = eA
	goto bB
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, ac, h, s, ad, t, u, v, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, i, j, A, d, al, am, c, B, an, C, ao int32
	var D, ap, E, F, G, aq, ar, as, H, I, f, J, k, l, g, at int32
	var K, au, L, N, O, P, av, aw, ax, e, ay, Q, az, R, S, T int32
	var U, aA, aB, aC, V, aD, n, aE, W, aF, X, Y, Z, aa, aG, aH int32
	var aI, ab, aJ, o int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto g
	}
h:
	y = p
	z = 0
i:
	i = z
	j = y
	A = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = A & 255
	if uint32(J) < 160 {
		goto j
	}
	k = 193
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if uint32(f) < 127 {
		goto l
	}
	l = 65
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	g = base.I32_extend8_s(f)
	if base.B2i32(g < -3)|base.B2i32(192 < uint32((f-127)&255)) == 0 {
		goto n
	}
	e = f - l + (J-k)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if 11104 <= uint32(e) {
		goto o
	}
	if uint32(e-8836) <= 1879 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+ab<<2))) = n
c:
	i = 0
	goto f
e:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 15
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ak
	z = 1
	goto i
g:
	r = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ac != r {
		goto r
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == h {
		o = r
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) < uint32(t+u) {
		goto t
	}
	w = t << 2
	if w != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ag
	goto h
t:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(v)
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+u<<2, s, w)
	goto v
s:
	x = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	o = x
	goto e
w:
	m.StepsLeft = b
	return 1
d:
	goto w
x:
	i = 1
	j = H
	A = c
	goto f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(am) <= uint32(al) {
		o = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) <= 128 {
		goto z
	}
	if uint32((c+95)&255) <= 62 {
		goto A
	}
	if base.B2i32(c == 224)|base.B2i32(uint32(c) < 160)|base.B2i32(c == 252) == 0 {
		goto B
	}
	H = d + 1
	if uint32(H) < uint32(l2) {
		goto x
	}
	I = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	m.StepsLeft = b
	return I
y:
	m.StepsLeft = b
	return 0
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+B<<2))) = c
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+C<<2))) = c + 65216
	goto b
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(E+F) {
		goto C
	}
	G = E << 2
	if G != 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+F<<2, D, G)
	goto E
j:
	k = 129
	goto k
l:
	l = 64
	goto m
n:
	if 0 <= g {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(L+N) {
		goto H
	}
	P = L << 2
	if P != 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto G
H:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(O)
	goto a
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+N<<2, K, P)
	goto J
o:
	if 0 <= g {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(R+S) {
		goto M
	}
	U = R << 2
	if U != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto L
M:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
	goto a
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+S<<2, Q, U)
	goto O
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+V<<2))) = e + 48508
	goto c
q:
	if 0 <= g {
		goto P
	}
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) < uint32(X+Y) {
		goto R
	}
	aa = X << 2
	if aa != 0 {
		goto S
	}
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH + aI
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE - 1
	goto Q
R:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
S:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aG+Y<<2, W, aa)
	goto T
}
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b5, d, e, b6, n, ay, az, b7, t, aA, aB, aC, u, aD, aE, aF int32
	var b8, o, v, b9, ca, aG, w, aH, aI, cb, aJ, aK, cc, f, x, y int32
	var cd, aL, z, ce, cf, aM, i, A, aN, cg, ch, ci, aO, cj, ck, aP int32
	var cl, cm, aQ, aR, cn, co, aS, B, cp, cq, cr, cs, ct, aT, aU, aV int32
	var C, D, E, aW, cu, cv, aX, F, aY, cw, cx, G, H, aZ, cy, a0 int32
	var cz, cA, cB, a1, a2, a3, I, J, K, a4, cC, cD, a5, L, a6, cE int32
	var cF, N, O, a7, cG, cH, p, a8, a9, P, Q, R, ba, cI, cJ, bb int32
	var S, bc, cK, cL, T, U, bd, cM, cN, be, bf, bg, V, W, X, bh int32
	var cO, cP, bi, Y, bj, cQ, cR, Z, aa, bk, cS, cT, q, bl, bm, ab int32
	var ac, ad, bn, cU, cV, bo, ae, bp, cW, cX, af, ag, bq, cY, cZ, br int32
	var c0, bs, bt, c1, ah, bu, bv, bw, ai, bx, by, bz, c2, r, aj, c3 int32
	var c4, bA, ak, bB, bC, c5, bD, bE, c6, g, al, am, c7, bF, an, c8 int32
	var c9, bG, j, ao, bH, da, db, dc, bI, dd, de, bJ, k, bK, df, dg int32
	var dh, bL, h, di, dj, dk, dl, dm, bM, dn, l, ap, do, dp, bN, aq int32
	var bO, bP, dq, dr, s, bQ, ds, ar, dt, bR, bS, du, as, at, au, dv int32
	var dw, bT, av, dx, aw, dy, dz, bU, ax, bV, bW, dA, dB, dC, bX, bY int32
	var bZ, b0, dD, dE, dF, dG, dH, dI, b1, b2, b3, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, b4, c int32
	_, _, _, _, _, _ = cx, cF, cL, cR, cX, dL
	b5 = m.G0
	d = b5 - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if b6&1 != 0 {
		goto E
	}
	switch e - 173 {
	case 0, 8:
		goto k
	case 1, 2, 3, 4, 9, 10, 14, 15:
		goto f
	case 5:
		goto F
	case 6, 11, 13:
		goto G
	case 7, 12, 16:
		goto H
	default:
	}
	switch e - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto f
	case 3:
		goto K
	case 4:
		goto L
	default:
	}
	switch e - 35 {
	case 0:
		goto M
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto N
	case 6:
		goto O
	default:
	}
	if e == 87 {
		goto P
	}
	if e == 106 {
		goto Q
	}
	if e == 161 {
		goto k
	}
f:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dK)
	m.StepsLeft = b - 1
	dL = Fn5490(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dN != 0 {
		goto R
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dR)
	b4 = 1
S:
	c = b4
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
h:
	b3 = 1
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, b3)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = b3
	goto b
o:
	b1 = e - 31
	if int32(1)<<(uint(b1)%32)&1553 != 0 {
		goto T
	}
	b2 = 0
U:
	if b2 != 0 {
		goto h
	}
	if e != 101 {
		goto f
	}
	goto h
k:
	m.StepsLeft = b - 1
	dH = Fn5500(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = dH
	goto b
E:
	n = e - 178
	if 11 < uint32(n) {
		goto o
	}
	if int32(1)<<(uint(n)%32)&2502 != 0 {
		goto h
	}
	if n != 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = b7 + az<<2 - 4
	aA = az + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 0
	aC = aA - 1
	if aC == aB {
		o = aB
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(178 == aE)&base.B2i32(aD == 2) != 0 {
		o = u
		goto p
	}
	aF = 0
	m.StepsLeft = b - 1
	b8 = Fn5444(m, aE, aD, 64)
	a = m.M
	b = m.StepsLeft
	if b8 == aF {
		t = t - 4
		aA = aC
		goto W
	}
	o = aF
p:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = v
	w = b9
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = w - 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+aI<<2)))
	if cb != o {
		aG = aH
		w = aI
		goto X
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	x = aK<<2 + cc - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto aa
	}
c:
	c = 1
	goto b
V:
	if n != 3 {
		goto o
	}
	goto k
q:
	f = f - 1
	x = x - 4
	goto Z
aa:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	cd = base.B2i32(f != 1)
	if cd == 0 {
		goto ab
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cf != 2 {
		goto q
	}
	aM = y
ac:
	i = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	switch i - 178 {
	case 0:
		goto ad
	case 1, 6, 8:
		goto ae
	case 2, 7:
		goto af
	case 3:
		goto ag
	case 4, 5, 9, 10:
		goto i
	case 11:
		goto ah
	default:
	}
	switch i - 31 {
	case 0:
		goto ai
	case 1, 2, 3:
		goto i
	case 4:
		goto aj
	default:
	}
	switch i - 97 {
	case 0:
		goto ak
	case 1, 2, 3:
		goto i
	case 4:
		goto al
	default:
	}
	if i == 41 {
		goto am
	}
	if i != 89 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3745
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 0 {
		goto an
	}
	z = y
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ce == 2 {
		aM = z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto c
an:
	z = aL
	goto ao
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto c
i:
	if f != 1 {
		goto q
	}
	goto l
al:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if ck == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3754
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto c
ak:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3752
	goto c
ag:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aN != 0 {
		goto aq
	}
	aO = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3751
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3750
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3749
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3748
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3747
	goto c
af:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3746
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(cg+ch*(aN-1))))
	aO = ci
	goto ar
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3753
	goto c
g:
	c = 1
	goto b
e:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dE == 0 {
		goto as
	}
at:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dG)+144)) = 3
	c = 1
	goto b
au:
	bX = s - 18
	if int32(1)<<(uint(bX)%32)&4210721 != 0 {
		goto av
	}
	bY = 0
aw:
	if bY != 0 {
		c = l
		goto b
	}
	bZ = s - 168
	if int32(1)<<(uint(bZ)%32)&272629761 != 0 {
		goto ax
	}
	b0 = 0
ay:
	if base.B2i32(s == 55)|b0 != 0 {
		c = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 11)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	c = l
	goto b
I:
	m.StepsLeft = b - 1
	dB = Fn5490(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	c = dB
	goto b
P:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ar = 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dt != 0 {
		c = ar
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = 1 - bS
	at = du + bS<<2 - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 1 {
		goto aA
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if 181 == dv {
		goto aB
	}
aC:
	as = as + 1
	at = at - 4
	goto az
Q:
	bJ = l1 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if k == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bK == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	if df != 35 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dg != 6 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = 6
	h = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != bL {
		goto aF
	}
aG:
	if uint32(bL) <= uint32(h) {
		goto aH
	}
m:
	bJ = k + 28
	goto aD
F:
	br = 0
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, br)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = c1 + bt<<2 - 4
	bu = bt + 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 0
	bw = bu - 1
	if bw == bv {
		r = bv
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.B2i32(178 == by)&base.B2i32(bx == 2) != 0 {
		r = ai
		goto r
	}
	bz = 0
	m.StepsLeft = b - 1
	c2 = Fn5444(m, by, bx, 64)
	a = m.M
	b = m.StepsLeft
	if c2 == bz {
		ah = ah - 4
		bu = bw
		goto aI
	}
	r = bz
r:
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bA = aj
	ak = c3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ak - 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+bC<<2)))
	if c5 != r {
		bA = bB
		ak = bC
		goto aJ
	}
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	g = bE
	al = bE<<2 + c6 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto aM
	}
d:
	c = br
	goto b
H:
	q = 0
	base.MemoryFill(m, d, q, int32(48))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ab = base.B2i32(bm == q)
	ac = bl
	ad = q
	bn = bm
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto aN
	}
	bo = ac
	ae = ad
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	switch bp - 178 {
	case 0, 3:
		goto aP
	case 1, 2:
		goto t
	default:
	}
	if bp != 101 {
		goto t
	}
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cW == 2 {
		goto aQ
	}
t:
	m.StepsLeft = b - 1
	cX = Fn4882(m, bo)
	a = m.M
	b = m.StepsLeft
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bq == af {
		bo = ag
		ae = af
		goto aO
	}
	ab = 0
	ac = ag
	ad = af
	bn = bq
	goto s
G:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	V = base.B2i32(bg == be)
	W = bf
	X = be
	bh = bg
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto aR
	}
	bi = W
	Y = X
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	switch bj - 178 {
	case 0, 3:
		goto aT
	case 1, 2:
		goto v
	default:
	}
	if bj != 101 {
		goto v
	}
aT:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cQ == 2 {
		goto aU
	}
v:
	m.StepsLeft = b - 1
	cR = Fn4882(m, bi)
	a = m.M
	b = m.StepsLeft
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bk == Z {
		bi = aa
		Y = Z
		goto aS
	}
	V = 0
	W = aa
	X = Z
	bh = bk
	goto u
N:
	p = 0
	base.MemoryFill(m, d, p, int32(48))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	P = base.B2i32(a9 == p)
	Q = a8
	R = p
	ba = a9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto aV
	}
	bb = Q
	S = R
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch bc - 178 {
	case 0, 3:
		goto aX
	case 1, 2:
		goto x
	default:
	}
	if bc != 101 {
		goto x
	}
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cK == 2 {
		goto aY
	}
x:
	m.StepsLeft = b - 1
	cL = Fn4882(m, bb)
	a = m.M
	b = m.StepsLeft
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bd == T {
		bb = U
		S = T
		goto aW
	}
	P = 0
	Q = U
	R = T
	ba = bd
	goto w
O:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	I = base.B2i32(a3 == a1)
	J = a2
	K = a1
	a4 = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto aZ
	}
	a5 = J
	L = K
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	switch a6 - 178 {
	case 0, 3:
		goto a1
	case 1, 2:
		goto z
	default:
	}
	if a6 != 101 {
		goto z
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cE == 2 {
		goto a2
	}
z:
	m.StepsLeft = b - 1
	cF = Fn4882(m, a5)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if a7 == N {
		a5 = O
		L = N
		goto a0
	}
	I = 0
	J = O
	K = N
	a4 = a7
	goto y
M:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	C = base.B2i32(aV == aT)
	D = aU
	E = aT
	aW = aV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto a3
	}
	aX = D
	F = E
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	switch aY - 178 {
	case 0, 3:
		goto a5
	case 1, 2:
		goto B
	default:
	}
	if aY != 101 {
		goto B
	}
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cw == 2 {
		goto a6
	}
B:
	m.StepsLeft = b - 1
	cx = Fn4882(m, aX)
	a = m.M
	b = m.StepsLeft
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aZ == G {
		aX = H
		F = G
		goto a4
	}
	C = 0
	D = H
	E = G
	aW = aZ
	goto A
L:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 30)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto g
K:
	m.StepsLeft = b - 1
	cr = Fn5460(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = 2
	aR = *(*int32)(unsafe.Add(a, uint32(cl+cm<<(uint(aQ)%32)-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if cn != aQ {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = co - 178
	if base.B2i32(11 < uint32(aS))|base.B2i32(int32(1)<<(uint(aS)%32)&2371 == 0) != 0 {
		goto f
	}
	B = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(B)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3764
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cq
	c = B
	goto b
a:
	m.StepsLeft = b
	return 0
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	a0 = Fn4881(m, cy, 75567744)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a0
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cA = Fn5462(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3749
	goto g
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aW<<2-4)))
	C = 1
	E = cv
	goto A
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
a2:
	m.StepsLeft = b - 1
	cG = Fn5462(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3750
	goto g
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+a4<<2-4)))
	I = 1
	K = cD
	goto y
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aY:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 41
	m.StepsLeft = b - 1
	cM = Fn5462(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3750
	c = p
	goto b
aV:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+ba<<2-4)))
	P = 1
	R = cJ
	goto w
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aU:
	m.StepsLeft = b - 1
	cS = Fn5462(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3748
	goto g
aR:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+bh<<2-4)))
	V = 1
	X = cP
	goto u
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 179
	m.StepsLeft = b - 1
	cY = Fn5462(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3748
	c = q
	goto b
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+bn<<2-4)))
	ab = 1
	ad = cV
	goto s
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
C:
	g = g - 1
	al = al - 4
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	c7 = base.B2i32(g != 1)
	if c7 == 0 {
		goto bc
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if c9 != 2 {
		goto C
	}
	bG = am
bd:
	j = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	switch j - 178 {
	case 0:
		goto be
	case 1, 6, 8:
		goto bf
	case 2, 7:
		goto bg
	case 3:
		goto bh
	case 4, 5, 9, 10:
		goto j
	case 11:
		goto bi
	default:
	}
	switch j - 31 {
	case 0:
		goto bj
	case 1, 2, 3:
		goto j
	case 4:
		goto bk
	default:
	}
	switch j - 97 {
	case 0:
		goto bl
	case 1, 2, 3:
		goto j
	case 4:
		goto bm
	default:
	}
	if j == 41 {
		goto bn
	}
	if j != 89 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3745
	goto d
bc:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF != 0 {
		goto bo
	}
	an = am
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if c8 == 2 {
		bG = an
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto d
bo:
	an = bF
	goto bp
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto d
j:
	if g != 1 {
		goto C
	}
	goto n
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if de == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3754
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3744
	goto d
bl:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3752
	goto d
bh:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bH != 0 {
		goto br
	}
	bI = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bI
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3751
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3750
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3749
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3748
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3747
	goto d
bg:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3746
	goto d
br:
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	db = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(da+db*(bH-1))))
	bI = dc
	goto bs
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3753
	goto d
aH:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn5462(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bM == 0 {
		goto bt
	}
	l = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	bN = ap
	aq = do
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aq - 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bP<<2)))
	if dq != bM {
		bN = bO
		aq = bP
		goto bu
	}
bv:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dr&2 == 0 {
		c = l
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bQ = s - 100
	if base.B2i32(24 < uint32(bQ))|base.B2i32(int32(1)<<(uint(bQ)%32)&16810081 == 0) != 0 {
		goto au
	}
	c = l
	goto b
aF:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+h))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[55]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[55]))))
	if dj == dl {
		h = h + 1
		goto aE
	}
	goto aG
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
bw:
	if bT != 0 {
		c = ar
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn5462(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if av == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bU = aw
	ax = dy
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ax - 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bW<<2)))
	if dA != av {
		bU = bV
		ax = bW
		goto by
	}
bz:
	c = ar
	goto b
D:
	goto bw
bA:
	bT = au
	goto D
aA:
	bT = 0
	goto D
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if dw == 2 {
		goto bA
	}
	goto aC
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
av:
	bY = base.B2i32(uint32(bX) <= 22)
	goto aw
ax:
	b0 = base.B2i32(uint32(bZ) <= 28)
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto at
T:
	b2 = base.B2i32(uint32(b1) <= 10)
	goto U
R:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dO == 0 {
		goto bB
	}
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dQ)+144)) = 3
	b4 = 1
	goto S
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bC
}
func Fn5766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, F, g, u, i, G, j, v, k, h, l, H, f, n, I int32
	var w, x, y, z, J, K, e, L, N, O, P, Q, R, S, T, U int32
	var d, V, A, W, X, Y, Z, o, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, B, am, an, ao, ap, aq, ar, as, at, au, av, C int32
	var aw, D, ax, ay, az, aA, p, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, q, aR, E, aS, aT, aU, aV, r, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	if uint32(l0) <= 1119 {
		g = l0<<1 + 22287312
		goto f
	}
	if l0 == 8254 {
		goto o
	}
	s = l0 << 1
	if uint32(l0+-8192) <= 4351 {
		g = s + 22273168
		goto f
	}
	if uint32(l0-19968) <= 20991 {
		g = s + 22258320
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 < t {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	if F <= l0 {
		goto h
	}
	g = (l0-t)<<1 + 22340240
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		j = u
		goto i
	}
p:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 == 165 {
		goto t
	}
	if l0 == 65340 {
		goto u
	}
	if l0 != 65293 {
		goto v
	}
	d = 8541
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = V & 65280
	if A == 1280 {
		goto w
	}
	if A == 512 {
		goto x
	}
y:
	o = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 27, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = o
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 36, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 66, ai)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
x:
	B = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), am)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		c = B
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d&255, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto e
	}
	c = B
b:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return -1
e:
	c = 0
	goto b
g:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	E = aR & 65280
	if E == 1280 {
		goto z
	}
	if E == 1024 {
		goto A
	}
B:
	r = -1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, 27, aW)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		c = r
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, 40, a0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		c = r
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 74, a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		c = r
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q&127, a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		goto c
	}
	goto e
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	D = aw << 8
	if D != 0 {
		goto C
	}
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, C, aN)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		goto c
	}
	goto e
k:
	C = 0
	goto j
E:
	if 65535 < uint32(e) {
		q = e
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn5876(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		goto c
	}
	goto e
l:
	if uint32(e-160) <= 63 {
		goto F
	}
	if 37502 < uint32(e) {
		goto E
	}
	d = e
	goto d
m:
	h = 11553
	l = 22340704
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 11647 {
		goto H
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if l0 == H {
		z = h
		goto n
	}
	h = h + 1
	l = l + 2
	goto G
i:
	v = 32896
	if j&v == v {
		goto m
	}
	k = j & 65535
	if 127 < uint32(k) {
		e = k
		goto l
	}
	C = k
	goto j
h:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto p
	}
	G = base.I32_div_u_s(i&65535, int32(94))
	j = G*162 + i + 32545
	goto i
o:
	q = 65662
	goto g
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
t:
	q = 65628
	goto g
u:
	d = 8512
	goto d
v:
	if l0 != 8741 {
		goto m
	}
	d = 8514
	goto d
I:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn5876(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto c
	}
	goto e
n:
	if l0 != 0 {
		e = z
		goto l
	}
	goto k
H:
	f = 0
	n = 22341232
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 376 {
		goto I
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if I == l0 {
		w = 65535
		x = 94
		y = base.I32_div_u_s(f&w, x)
		z = (f - y*x + y<<8 + 31009) & w
		goto n
	}
	f = f + 1
	n = n + 2
	goto J
a:
	m.StepsLeft = b
	return 0
F:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if L<<8 != 1280 {
		goto K
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e-128, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		goto c
	}
	goto e
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 14, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto L
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 15, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto y
C:
	if D == 1280 {
		goto M
	}
	p = -1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 27, aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		c = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 40, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		c = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, 66, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		c = p
		goto b
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto D
M:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, 15, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto N
	}
	goto c
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, 15, aS)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto B
}
func Fn5861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, i, aG, aH, aI, aJ, h, l, e, aK, ai, aj, c, f, d, g int32
	var aL, ak, aM, al, s, t, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var L, am, u, an, N, ao, O, aX, ap, P, aq, v, ar, Q, as, R int32
	var aY, at, S, au, w, av, T, aw, U, aZ, V, W, X, Y, ax, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, ay, n, x, y, p, z, az, a9 int32
	var ba, bb, aA, j, q, A, B, C, D, aB, E, Z, aa, F, ab, aC int32
	var bc, bd, G, aD, aE, be, bf, bg, bh, bi, ac, bj, bk, o, H, ad int32
	var bl, bm, r, ae, af, bn, bo, bp, bq, I, J, K, ag, ah, k int32
	aF = m.G0
	i = aF - 16
	m.G0 = i
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	m.StepsLeft = b - 1
	aI = Fn5594(m, l2, i+12, i+8, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		k = i
		goto b
	}
	h = l0
	l = l1
	e = l2
	aK = l3
	ai = l4
	aj = l5
	c = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a8
	k = c
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = ah
	l = ag
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ag = I
	ah = J
	goto f
g:
	m.StepsLeft = b - 1
	bl = Fn5594(m, e, c+12, c+8, H+4)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		k = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 63
	af = 128
	bn = o&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bn)
	bo = int32(uint32(o)>>6)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bo)
	bp = int32(uint32(o)>>12)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bp)
	bq = int32(uint32(o)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bq)
	I = H
	J = ad
	K = r + 4
	goto c
u:
	m.StepsLeft = b - 1
	bh = Fn5594(m, e, c+12, c+8, q+2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		k = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(bj)
	bk = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bk)
	I = q
	J = A
	K = ac + 2
	goto c
j:
	m.StepsLeft = b - 1
	bc = Fn5594(m, e, c+12, c+8, ab+3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		k = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = 63
	aE = 128
	be = F&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(be)
	bf = int32(uint32(F)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bf)
	bg = int32(uint32(F)>>6)&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(bg)
	I = ab
	J = aC
	K = G + 3
	goto c
k:
	if 65535 < uint32(E) {
		o = E
		H = Z
		ad = aa
		goto g
	}
	F = E
	ab = Z
	aC = aa
	goto j
v:
	if uint32(j) <= 2047 {
		goto u
	}
	E = j
	Z = q
	aa = A
	goto k
d:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(C)
	I = B
	J = D
	K = aB + 1
	goto c
l:
	if 127 < uint32(j) {
		goto v
	}
	B = q
	C = j
	D = A
	goto d
e:
	p = aK
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == z {
		goto m
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if az <= n {
		goto x
	}
y:
	p = p + 6
	z = z + 1
	goto w
n:
	n = ay
	x = f
	y = g
	goto e
t:
	f = l - 1
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	g = h + 4
	if uint32(d) <= 1114111 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	m.StepsLeft = b - 1
	Fn5881(m, d, aj, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	m.StepsLeft = b - 1
	a5 = Fn5594(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		k = c
		goto b
	}
	ag = f
	ah = g
	goto f
z:
	if d != 35 {
		goto A
	}
	ak = 35
	if f == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aM != 8419 {
		B = f
		C = ak
		D = g
		goto d
	}
	n = 9660
	x = l - 2
	y = h + 8
	goto e
C:
	if d == 48 {
		goto D
	}
	ax = d + 10101
E:
	n = ax
	x = l - 2
	y = h + 8
	goto e
F:
	if uint32(d-127464) <= 18 {
		goto G
	}
	if d == 169 {
		goto H
	}
	if d == 174 {
		goto I
	}
	if uint32(d-8194) <= 4759 {
		goto J
	}
	if uint32(d-126980) <= 1724 {
		goto K
	}
	if 1565 < uint32(d-1042477) {
		goto L
	}
	at = d - 983040
	S = 14
	au = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= w {
		goto O
	}
	av = w + (S - 1)
	T = int32(uint32(av) >> 1)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av&-2)+uint32(_consts[59]))))
	if at < aw {
		goto P
	}
	if uint32(at) <= uint32(aw) {
		U = T
		goto o
	}
	w = T + 1
	goto N
A:
	if base.B2i32(f == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 8419 {
		goto C
	}
	B = f
	C = d
	D = g
	goto d
B:
	B = 0
	C = ak
	D = g
	goto d
p:
	if W != 0 {
		n = W
		x = X
		y = Y
		goto e
	}
	E = d
	Z = X
	aa = Y
	goto k
G:
	if f == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(al-127463) {
		goto h
	}
	s = 22935344
	t = -40
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto h
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aN+127397 == d {
		goto R
	}
S:
	s = s + 2
	t = t + 4
	goto Q
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	m.StepsLeft = b - 1
	Fn5881(m, d, aj, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	m.StepsLeft = b - 1
	aV = Fn5594(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		ag = f
		ah = g
		goto f
	}
	k = c
	goto b
T:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	W = aP
	X = l - 2
	Y = h + 8
	goto p
R:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if al == aO+127397 {
		goto T
	}
	goto S
H:
	ay = 10204
	goto n
I:
	ay = 10205
	goto n
i:
	W = V
	X = f
	Y = g
	goto p
J:
	L = 112
	am = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = am
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L <= u {
		goto W
	}
	an = u + (L - 1)
	N = int32(uint32(an) >> 1)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an&-2)+uint32(_consts[61]))))
	if d < ao {
		goto X
	}
	if uint32(d) <= uint32(ao) {
		O = N
		goto q
	}
	u = N + 1
	goto V
Y:
	if O < 0 {
		F = d
		ab = f
		aC = g
		goto j
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[62]))))
	V = aX
	goto i
q:
	goto Y
W:
	O = -1
	goto q
X:
	L = N
	am = u
	goto U
K:
	ap = d - 65536
	P = 508
	aq = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aq
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P <= v {
		goto ab
	}
	ar = v + (P - 1)
	Q = int32(uint32(ar) >> 1)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar&-2)+uint32(_consts[63]))))
	if ap < as {
		goto ac
	}
	if uint32(ap) <= uint32(as) {
		R = Q
		goto r
	}
	v = Q + 1
	goto aa
ad:
	if R < 0 {
		o = d
		H = f
		ad = g
		goto g
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[64]))))
	V = aY
	goto i
r:
	goto ad
ab:
	R = -1
	goto r
ac:
	P = Q
	aq = v
	goto Z
L:
	j = d
	q = f
	A = g
	goto l
ae:
	if U < 0 {
		o = d
		H = f
		ad = g
		goto g
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[65]))))
	V = aZ
	goto i
o:
	goto ae
O:
	U = -1
	goto o
P:
	S = T
	au = w
	goto M
D:
	ax = 10288
	goto E
af:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(z) < uint32(ai) {
		goto ag
	}
	aA = d
ah:
	j = aA
	q = x
	A = y
	goto l
m:
	goto af
ai:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ba + (n - az)
	goto m
x:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(n) <= uint32(a9) {
		goto ai
	}
	goto y
ag:
	aA = bb
	goto ah
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, i, aF, aG, aH, aI, h, l, e, c, f, d, g, aJ, ai, aK int32
	var aj, s, t, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, L, ak, u int32
	var al, N, am, O, aV, an, P, ao, v, ap, Q, aq, R, aW, ar, S int32
	var as, w, at, T, au, U, aX, V, W, X, Y, av, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, aw, n, x, y, ax, p, z, ay, a7, a8, a9 int32
	var az, j, q, A, B, C, D, aA, E, Z, aa, aB, F, ab, ba, bb int32
	var G, aC, aD, bc, bd, be, bf, bg, ac, bh, bi, ad, o, H, bj, bk int32
	var r, ae, af, bl, bm, bn, bo, I, J, K, ag, ah, k int32
	aE = m.G0
	i = aE - 16
	m.G0 = i
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	m.StepsLeft = b - 1
	aH = Fn5594(m, l2, i+12, i+8, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		k = i
		goto b
	}
	h = l0
	l = l1
	e = l2
	c = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6
	k = c
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = ag
	l = ah
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ag = I
	ah = J
	goto f
g:
	m.StepsLeft = b - 1
	bj = Fn5594(m, e, c+12, c+8, H+4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		k = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 63
	af = 128
	bl = o&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bl)
	bm = int32(uint32(o)>>6)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bm)
	bn = int32(uint32(o)>>12)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bn)
	bo = int32(uint32(o)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bo)
	I = ad
	J = H
	K = r + 4
	goto c
u:
	m.StepsLeft = b - 1
	bf = Fn5594(m, e, c+12, c+8, q+2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		k = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(bh)
	bi = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bi)
	I = A
	J = q
	K = ac + 2
	goto c
j:
	m.StepsLeft = b - 1
	ba = Fn5594(m, e, c+12, c+8, ab+3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		k = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = 63
	aD = 128
	bc = F&aC | aD
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(bc)
	bd = int32(uint32(F)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bd)
	be = int32(uint32(F)>>6)&aC | aD
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(be)
	I = aB
	J = ab
	K = G + 3
	goto c
k:
	if 65535 < uint32(E) {
		ad = aa
		o = E
		H = Z
		goto g
	}
	aB = aa
	F = E
	ab = Z
	goto j
v:
	if uint32(j) <= 2047 {
		goto u
	}
	E = j
	Z = q
	aa = A
	goto k
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(D)
	I = B
	J = C
	K = aA + 1
	goto c
l:
	if 127 < uint32(j) {
		goto v
	}
	B = A
	C = q
	D = j
	goto d
e:
	ax = 6
	p = 22938032
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == z {
		goto m
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ay <= n {
		goto x
	}
y:
	p = p + 6
	z = z + 1
	goto w
n:
	n = aw
	x = f
	y = g
	goto e
t:
	f = l - 1
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	g = h + 4
	if uint32(d) <= 1114111 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	m.StepsLeft = b - 1
	Fn5881(m, d, 4036, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	m.StepsLeft = b - 1
	a3 = Fn5594(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		k = c
		goto b
	}
	ag = g
	ah = f
	goto f
z:
	if d != 35 {
		goto A
	}
	ai = 35
	if f == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aK != 8419 {
		B = g
		C = f
		D = ai
		goto d
	}
	n = 10263
	x = l - 2
	y = h + 8
	goto e
C:
	if d == 48 {
		goto D
	}
	av = d + 10226
E:
	n = av
	x = l - 2
	y = h + 8
	goto e
F:
	if uint32(d-127464) <= 18 {
		goto G
	}
	if d == 169 {
		goto H
	}
	if d == 174 {
		goto I
	}
	if uint32(d-8482) <= 4471 {
		goto J
	}
	if uint32(d-126980) <= 1724 {
		goto K
	}
	if 2488 < uint32(d-1041605) {
		goto L
	}
	ar = d - 983040
	S = 15
	as = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = as
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= w {
		goto O
	}
	at = w + (S - 1)
	T = int32(uint32(at) >> 1)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at&-2)+uint32(_consts[66]))))
	if ar < au {
		goto P
	}
	if uint32(ar) <= uint32(au) {
		U = T
		goto o
	}
	w = T + 1
	goto N
A:
	if base.B2i32(f == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 8419 {
		goto C
	}
	B = g
	C = f
	D = d
	goto d
B:
	B = g
	C = 0
	D = ai
	goto d
p:
	if W != 0 {
		n = W
		x = X
		y = Y
		goto e
	}
	E = d
	Z = X
	aa = Y
	goto k
G:
	if f == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(aj-127463) {
		goto h
	}
	s = 22935344
	t = -40
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto h
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aL+127397 == d {
		goto R
	}
S:
	s = s + 2
	t = t + 4
	goto Q
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	m.StepsLeft = b - 1
	Fn5881(m, d, 4036, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	m.StepsLeft = b - 1
	aT = Fn5594(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		ag = g
		ah = f
		goto f
	}
	k = c
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	W = aN
	X = l - 2
	Y = h + 8
	goto p
R:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if aj == aM+127397 {
		goto T
	}
	goto S
H:
	aw = 10325
	goto n
I:
	aw = 10326
	goto n
i:
	W = V
	X = f
	Y = g
	goto p
J:
	L = 70
	ak = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ak
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L <= u {
		goto W
	}
	al = u + (L - 1)
	N = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[68]))))
	if d < am {
		goto X
	}
	if uint32(d) <= uint32(am) {
		O = N
		goto q
	}
	u = N + 1
	goto V
Y:
	if O < 0 {
		aB = g
		F = d
		ab = f
		goto j
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[69]))))
	V = aV
	goto i
q:
	goto Y
W:
	O = -1
	goto q
X:
	L = N
	ak = u
	goto U
K:
	an = d - 65536
	P = 387
	ao = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ao
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P <= v {
		goto ab
	}
	ap = v + (P - 1)
	Q = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[70]))))
	if an < aq {
		goto ac
	}
	if uint32(an) <= uint32(aq) {
		R = Q
		goto r
	}
	v = Q + 1
	goto aa
ad:
	if R < 0 {
		ad = g
		o = d
		H = f
		goto g
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[71]))))
	V = aW
	goto i
r:
	goto ad
ab:
	R = -1
	goto r
ac:
	P = Q
	ao = v
	goto Z
L:
	j = d
	q = f
	A = g
	goto l
ae:
	if U < 0 {
		ad = g
		o = d
		H = f
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[72]))))
	V = aX
	goto i
o:
	goto ae
O:
	U = -1
	goto o
P:
	S = T
	as = w
	goto M
D:
	av = 10284
	goto E
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(z) < uint32(ax) {
		goto ag
	}
	az = d
ah:
	j = az
	q = x
	A = y
	goto l
m:
	goto af
ai:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a8 + (n - ay)
	goto m
x:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(n) <= uint32(a7) {
		goto ai
	}
	goto y
ag:
	az = a9
	goto ah
}
func Fn6168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, c, u, y, ae, n, af, z, A, ag, B, o, C, ah, ai int32
	var e, p, aj, ak, D, E, al, am, h, i, an, F, G, H, ao, I int32
	var J, K, q, r, s, t, ap, L, N, k, f, j, O, aq, ar, g int32
	var P, as, Q, at, au, av, R, S, aw, ax, ay, az, aA, aB, aC, aD int32
	var T, aE, U, aF, aG, V, aH, aI, aJ, W, X, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, v, w, Y, aZ, x int32
	var Z, a0, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, ab, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, ac, bv, bw, bx, by, bz int32
	_, _, _, _, _, _, _, _, _, _, _, _ = at, aA, aC, aF, aI, aP, aT, a1, bb, bj, br, by
	d = 0
	ad = m.G0
	c = ad - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-4) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		o = B
		goto f
	}
	e = 0
l:
	if u == 1 {
		L = d
		N = d
		goto g
	}
	p = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aj - 1 {
	case 0:
		h = d
		i = d
		goto c
	default:
	case 5:
		goto m
	case 6:
		goto n
	}
	D = 2
	m.StepsLeft = b - 1
	E = Fn9632(m, p, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		h = d
		i = E
		goto c
	}
	q = 9
	r = p
	s = 27
	t = D
e:
	m.StepsLeft = b - 1
	Fn9615(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = O - ar
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	m.StepsLeft = b - 1
	S = Fn9469(m, av+16, 8825884, 18, R, R)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aC = Fn9429(m, S, 3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T == 0 {
		goto q
	}
	if 4096 <= uint32(T) {
		goto r
	}
	W = e + 16
	X = 0
	m.StepsLeft = b - 1
	aK = Fn9466(m, W, X, c+128, X)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	if aR&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aT = Fn10180(m, aS, 0, 8395084, c+112)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
g:
	k = 0
	f = L
	j = N
	goto d
t:
	k = base.B2i32(H != 0)
	f = h
	j = i
	goto d
j:
	y = 1
	m.StepsLeft = b - 1
	Fn9614(m, y, 3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		q = y
		r = d
		s = d
		t = d
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	q = 9
	r = I
	s = J
	t = K
	goto e
f:
	C = 16
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ai = Fn26287(m, o+C)
	a = m.M
	b = m.StepsLeft
	if ah == ai {
		e = o
		goto l
	}
	I = n
	J = C
	K = 1
	goto i
k:
	z = 1
	m.StepsLeft = b - 1
	A = Fn9632(m, n, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		o = A
		goto f
	}
	q = 9
	r = n
	s = 16
	t = z
	goto e
c:
	if u != 3 {
		k = 0
		f = h
		j = i
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch an - 2 {
	case 0:
		L = h
		N = i
		goto g
	case 1:
		k = 1
		f = h
		j = i
		goto d
	default:
	}
	F = 3
	G = l0 + 80
	m.StepsLeft = b - 1
	H = Fn9636(m, G, F)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if H != 2 {
		goto t
	}
	I = G
	J = 2
	K = F
	goto i
m:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	h = d
	i = am
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	h = ak
	i = d
	goto c
o:
	as = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = 0
	m.StepsLeft = b - 1
	at = Fn10180(m, as, Q, 8465444, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
p:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	aA = Fn10180(m, az, 0, 8759504, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	U = 0
	m.StepsLeft = b - 1
	aF = Fn10180(m, aE, U, 8648243, U)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
r:
	V = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + V
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	aI = Fn10180(m, aH, 0, 8624432, c+V)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	if f != 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	ab = Fn6169(m, bl, j, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ab == -1 {
		goto v
	}
	ac = 0
	if ab|base.B2i32(j == ac) == ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	m.StepsLeft = b - 1
	aM = Fn9465(m, W, 511, 1, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	aO = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aP = Fn10180(m, aO, 0, 8591690, c+32)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
u:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aV == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = aX
	v = aY
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if w == 0 {
		goto A
	}
	if w == 10 {
		goto B
	}
	x = l
	Z = w
C:
	if Z&255 != 6 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	a5 = Fn6169(m, a3, a4, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch a5 + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
A:
	l = l + (aW<<1&8 ^ 24)
	v = v - 1
	goto y
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	x = Y + 8
	Z = aZ
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
	aa = 0
	m.StepsLeft = b - 1
	a1 = Fn10180(m, a0, aa, 8682168, aa)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bg
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bj = Fn10180(m, bi, 0, 9049344, c+96)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bb = Fn10180(m, ba, 0, 8531745, c+80)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn9527(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
v:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	br = Fn10180(m, bq, 0, 8531745, c+48)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn9527(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	by = Fn10180(m, bx, 0, 9049344, c - -64)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a3, e, ak, a4, al, a5, am, an, a6, o, ao, a7, a8, ap, y int32
	var a9, ba, aq, c, p, k, d, ar, as, J, bb, z, K, at, A, bc int32
	var B, bd, be, au, bf, av, bg, aw, bh, bi, ax, ay, L, az, aA, N int32
	var f, O, bj, aB, aC, P, i, Q, bk, R, S, T, aD, bl, aE, q int32
	var U, V, W, aF, bm, aG, r, X, bn, C, aH, bo, aI, bp, aJ, bq int32
	var D, aK, br, bs, bt, bu, bv, bw, bx, aL, by, bz, bA, s, aM, aN int32
	var aO, t, aP, Y, bB, h, g, Z, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var u, bK, E, aa, ab, F, bL, bM, bN, j, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, ac, G, aQ, aR, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var aS, aT, b6, b7, b8, b9, aU, aV, l, n, ca, ad, cb, ae, af, ag int32
	var aW, cc, aX, v, ah, cd, H, aY, ce, aZ, cf, a0, cg, I, ch, a1 int32
	var ci, cj, ck, ai, cl, cm, aj, cn, a2, co, w int32
	x = 0
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	if l1 == x {
		goto x
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am == 10 {
		goto y
	}
	o = l1
	ao = am
z:
	switch ao&255 - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	m.StepsLeft = b - 1
	y = Fn11866(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ba&64 != 0 {
		goto C
	}
	aq = 262
D:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aq
	c = e + 16
	p = l2
	k = y
h:
	d = l0 - 72
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 0 {
		goto E
	}
F:
	J = 0
	m.StepsLeft = b - 1
	Fn12112(m, J, 8769707, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	z = J
G:
	K = l0 - 56
	at = 1
	A = l0 - 44
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	switch bc - 2 {
	case 0:
		ax = p
		ay = x
		L = z
		az = at
		goto n
	case 1:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	B = Fn6825(m, d, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if B == 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if c != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if au == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bf != 9 {
		goto i
	}
	av = 0
	m.StepsLeft = b - 1
	Fn12112(m, av, 8685008, av)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
m:
	w = 75657976
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return w
x:
	ak = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a4 != 3 {
		c = ak
		p = ak
		k = x
		goto h
	}
	al = 0
	m.StepsLeft = b - 1
	Fn12112(m, al, 8685008, al)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 == 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return 0
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a8 == 3 {
		goto J
	}
	ap = 0
K:
	c = o
	p = ap
	k = x
	goto h
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	c = o
	p = l2
	k = a7
	goto h
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	o = an + 8
	ao = a6
	goto z
J:
	ap = l2
	goto K
C:
	aq = 6
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		z = as
		goto G
	}
	goto F
a:
	if c != e+16 {
		w = l4
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if cm == 0 {
		w = l4
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	if a2 != 0 {
		w = l4
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, aj)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	w = l4
	goto c
o:
	if aA == 1 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		goto M
	}
N:
	if c != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL == 2 {
		goto Q
	}
	s = f
	aM = aL
R:
	if aM == 0 {
		goto S
	}
	if c == 0 {
		goto T
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = e + 12
	Y = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto U
	}
	if t != 0 {
		ab = Y
		goto p
	}
	E = s
	aa = Y
q:
	if aP == 0 {
		ab = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	ab = E
p:
	F = ab
r:
	if F != 0 {
		aS = F
		goto V
	}
	if 2 <= uint32(l3-1) {
		goto a
	}
	if c == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bM
	G = bL
	aQ = 1
W:
	aR = 0
	if base.B2i32(aR <= G)&base.B2i32(G <= ac) == aR {
		goto X
	}
Y:
	if aQ == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 < 0 {
		goto a
	}
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	b4 = Fn12432(m, b1, b2, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	aS = b4
V:
	aT = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn6833(m, d, aS, l4, aT, aT, b6, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	if L == 0 {
		goto a
	}
	aA = ax
	N = ay
	f = L
	O = az
	goto o
H:
	m.StepsLeft = b - 1
	aw = Fn6825(m, d, z)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = 1
	ay = aw
	L = aw
	az = base.B2i32(bi == 0)
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	aA = p
	N = be
	f = B
	O = at
	goto o
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b9 != 3 {
		goto a
	}
	aU = l0 - 48
	aV = l0 - 52
	l = 0
	n = N
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca < l {
		goto a
	}
	if O == 0 {
		goto ab
	}
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(aV)))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if ah == 0 {
		goto ad
	}
	if H == 0 {
		goto ae
	}
af:
	if cd != 0 {
		goto ag
	}
	aZ = 8
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(H+aZ)))
	if ah != 0 {
		goto ai
	}
	a0 = 0
aj:
	m.StepsLeft = b - 1
	cg = Fn12623(m, cf, a0)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		I = 1
		goto j
	}
ae:
	I = 0
j:
	if I == 0 {
		ai = l
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch == l {
		goto ak
	}
	ai = l + 1
t:
	cl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	l = ai
	n = cl
	goto aa
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj == 4 {
		goto Z
	}
	aB = l0 - 48
	aC = l0 - 52
	P = k + 16
	i = N
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	if O == 0 {
		goto am
	}
an:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if U == P {
		goto ao
	}
	if U == 0 {
		goto ap
	}
	if P == 0 {
		goto aq
	}
	V = U
	W = P
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aF != bm {
		goto as
	}
	aG = 1
	if aF != 0 {
		V = V + aG
		W = W + aG
		goto ar
	}
	r = 1
d:
	if r == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(aC)))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if X == 0 {
		goto at
	}
	if C == 0 {
		goto au
	}
av:
	if bn != 0 {
		goto aw
	}
	aI = 8
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(C+aI)))
	if X != 0 {
		goto ay
	}
	aJ = 0
az:
	m.StepsLeft = b - 1
	bq = Fn12623(m, bp, aJ)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		D = 1
		goto l
	}
au:
	D = 0
l:
	if D == 0 {
		goto k
	}
	aK = 0
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn6833(m, d, i, l4, aK, aK, br, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto a
k:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	i = bu
	goto al
am:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	R = bk + 16
	if Q == R {
		goto aA
	}
	if Q == 0 {
		goto aB
	}
	if R == 0 {
		goto aC
	}
	S = Q
	T = R
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aD != bl {
		goto aE
	}
	aE = 1
	if aD != 0 {
		S = S + aE
		T = T + aE
		goto aD
	}
	q = 1
e:
	if q == 0 {
		goto k
	}
	goto an
aA:
	q = 1
	goto e
aB:
	q = 0
	goto e
aC:
	q = 0
	goto e
aE:
	q = 0
	goto e
ao:
	r = 1
	goto d
ap:
	r = 0
	goto d
aq:
	r = 0
	goto d
as:
	r = 0
	goto d
at:
	aH = 1
	if C == 0 {
		D = aH
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bo != 0 {
		goto av
	}
	D = aH
	goto l
aw:
	aI = 12
	goto ax
ay:
	aJ = X + 16
	goto az
M:
	m.StepsLeft = b - 1
	Fn2153(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto N
aF:
	if l3 == 3 {
		goto aG
	}
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn6833(m, d, f, l4, 1, k, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto a
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bx != 4 {
		goto aF
	}
	goto P
T:
	if 2 <= uint32(l3-1) {
		goto a
	}
	goto s
Q:
	m.StepsLeft = b - 1
	by = Fn6825(m, d, f)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	s = by
	aM = bA
	goto R
S:
	if c == 0 {
		F = s
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN == 0 {
		F = s
		goto r
	}
	aO = 0
	if 2 <= uint32(l3-1) {
		goto a
	}
	ac = aO
	G = aN
	aQ = aO
	goto W
U:
	h = s
	g = Y
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(h == Z)|base.B2i32(base.B2i32(t < Z)|base.B2i32(g <= t) == Z) != 0 {
		E = h
		aa = g
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC != 1 {
		u = g
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bF = Fn6826(m, h, bD, bE)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		u = g
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	switch bG - 1 {
	case 0:
		goto aJ
	case 1:
		goto u
	default:
		u = g
	}
f:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h = bK
	g = u
	goto aI
u:
	if t == g {
		goto aK
	}
	u = g + 1
	goto f
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	bJ = Fn12623(m, bH, bI+16)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		u = g
		goto f
	}
	goto u
aK:
	E = h
	aa = t
	goto q
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bN
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bO != 1 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bR = Fn6826(m, j, bP, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	bT = Fn12623(m, bS, k+16)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto v
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bU
	goto aL
aM:
	if j == 0 {
		goto a
	}
	goto aH
v:
	goto aM
X:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8428772, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto Y
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	ae = cb + 16
	if ad == ae {
		goto aN
	}
	if ad == 0 {
		goto aO
	}
	if ae == 0 {
		goto aP
	}
	af = ad
	ag = ae
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aW != cc {
		goto aR
	}
	aX = 1
	if aW != 0 {
		af = af + aX
		ag = ag + aX
		goto aQ
	}
	v = 1
g:
	if v == 0 {
		ai = l
		goto t
	}
	goto ac
aN:
	v = 1
	goto g
aO:
	v = 0
	goto g
aP:
	v = 0
	goto g
aR:
	v = 0
	goto g
ad:
	aY = 1
	if H == 0 {
		I = aY
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ce != 0 {
		goto af
	}
	I = aY
	goto j
ag:
	aZ = 12
	goto ah
ai:
	a0 = ah + 16
	goto aj
ak:
	a1 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn6833(m, d, n, l4, a1, a1, ci, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gO, p, bq, gP, cB, gQ, gR, br, gS, gT, gU, gV, cC, cD, cE int32
	var cF, bs, W, gW, gX, cG, cH, gY, bt, gZ, cI, bu, g0, g1, cJ, g2 int32
	var g3, cK, bv, g4, g5, cL, cM, g6, X, Y, Z, aa, g7, bw, g8, f int32
	var s, g9, bx, ha, cN, x, t, hb, cO, cP, ab, A, ax, hc, ay, by int32
	var az, hd, aA, bz, aB, he, cQ, aC, bA, aD, hf, cR, B, C, ac, hg int32
	var aE, bB, hh, cS, cT, cU, cV, bC, cW, bD, L, N, aF, cX, hi, cY int32
	var cZ, ad, hj, aG, hk, c0, aH, bE, aI, hl, c1, aJ, bF, aK, hm, bG int32
	var aL, bH, aM, hn, c2, c3, D, E, ae, ho, aN, bI, hp, c4, c5, c6 int32
	var c7, bJ, c8, bK, O, P, aO, c9, hq, da, db, aP, bL, dc, dd, F int32
	var hr, e, hs, g, l, ht, u, de, bM, df, hu, dg, aQ, af, dh, hv int32
	var bN, di, dj, dk, aR, hw, dl, dm, bO, dn, hx, do, aS, ag, dp, hy int32
	var bP, dq, dr, ds, aT, hz, dt, du, bQ, dv, hA, dw, aU, ah, dx, hB int32
	var bR, dy, dz, dA, aV, hC, dB, dC, bS, dD, hD, dE, aW, ai, dF, hE int32
	var bT, dG, dH, dI, hF, dJ, hG, dK, q, y, G, bU, dL, dM, dN, dO int32
	var bV, dP, dQ, dR, bW, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, aX, aY, bX, bY, bZ, d7, d8, hH, Q, R, aj, b0 int32
	var d9, b1, ea, eb, ec, ed, ee, ef, h, hI, eg, hJ, eh, hK, ei, hL int32
	var ej, hM, ek, hN, el, hO, em, hP, hQ, en, eo, ep, n, eq, b2, er int32
	var hR, es, aZ, ak, et, hS, b3, eu, ev, ew, a0, hT, ex, ey, b4, ez int32
	var hU, eA, a1, al, eB, hV, b5, eC, eD, eE, a2, hW, eF, eG, b6, eH int32
	var hX, eI, a3, am, eJ, hY, b7, eK, eL, eM, a4, hZ, eN, eO, b8, eP int32
	var h0, eQ, a5, an, eR, h1, b9, eS, eT, eU, h2, c, H, h3, eV, h4 int32
	var i, j, h5, v, eW, ca, eX, h6, eY, a6, ao, eZ, h7, cb, e0, e1 int32
	var e2, a7, h8, e3, e4, cc, e5, h9, e6, a8, ap, e7, ia, cd, e8, e9 int32
	var fa, a9, ib, fb, fc, ce, fd, ic, fe, ba, aq, ff, id, cf, fg, fh int32
	var fi, bb, ie, fj, fk, cg, fl, ig, fm, bc, ar, fn, ih, ch, fo, fp int32
	var fq, ii, fr, ij, fs, r, z, I, ci, ft, fu, fv, fw, cj, fx, fy int32
	var fz, ck, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, bd, be, cl, cm, cn, fP, fQ, ik, S, T, as, co, fR, cp, fS int32
	var fT, fU, fV, fW, fX, k, il, fY, im, fZ, in, f0, io, f1, ip, f2 int32
	var iq, f3, ir, f4, is, it, f5, f6, f7, o, f8, cq, f9, iu, ga, bf int32
	var at, gb, iv, cr, gc, gd, ge, bg, iw, gf, gg, cs, gh, ix, gi, bh int32
	var au, gj, iy, ct, gk, gl, gm, bi, iz, gn, gp, cu, gq, iA, gr, bj int32
	var av, gs, iB, cv, gt, gu, gv, bk, iC, gw, gx, cw, gy, iD, gz, bl int32
	var aw, gA, iE, cx, gB, gC, gD, iF, d, J, iG, gE, iH, iI, iJ, bm int32
	var U, iK, iL, iM, gF, iN, gG, cy, iO, gH, iP, gI, iQ, K, iR, bn int32
	var iS, gJ, bo, gK, iT, w, iU, gL, iV, cz, gM, iW, iX, iY, cA, iZ int32
	var i0, i1, gN int32
	var bp, i2, i3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hB, hE, hS, hV, hY, h1, h7, ia, id, ih, iv, iy, iB, iE
	V = 0
	gO = m.G0
	p = gO - 80
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bq-5) <= 4294967292 {
		goto H
	}
	cB = l0 + 48
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gQ == 9 {
		goto I
	}
J:
	cC = 1
	cD = *(*int32)(unsafe.Add(a, _consts[77]))
	if cD != 0 {
		goto K
	}
	cE = 9
L:
	if cD != 0 {
		goto M
	}
	cF = 14
N:
	X = cE
	Y = cB
	Z = cC
	aa = cF
i:
	m.StepsLeft = b - 1
	Fn9615(m, X, Z, 0, aa, Y)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto c
	}
t:
	m.G0 = p + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn9406(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto c
	}
	if s != 0 {
		goto O
	}
	gJ = V
	bo = 0
P:
	gK = *(*int32)(unsafe.Add(a, uint32(p)+76))
	iT = m.G0
	w = iT - 80
	m.G0 = w
	if gK&1|bo == 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if iU == 0 {
		goto u
	}
	gL = 0
	m.StepsLeft = b - 1
	Fn9414(m, W, gL, 2, 1, 49, 8627279, gL)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto c
	}
	cA = -1
v:
	m.G0 = w + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	m.StepsLeft = b - 1
	Fn9409(m, W)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto c
	}
	goto t
w:
	g8 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	f = bw + 16
	s = g8
	goto n
H:
	m.StepsLeft = b - 1
	Fn9614(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP == 0 {
		X = 1
		Y = V
		Z = V
		aa = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
x:
	bs = l0 - -64
	W = *(*int32)(unsafe.Add(a, uint32(br)+16))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gW == 6 {
		goto Q
	}
	cG = 2
	m.StepsLeft = b - 1
	cH = Fn9632(m, bs, cG)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto c
	}
	if cH != 0 {
		bt = cH
		goto y
	}
	X = 9
	Y = bs
	Z = cG
	aa = 4
	goto i
I:
	gR = *(*int32)(unsafe.Add(a, _consts[78]))
	br = *(*int32)(unsafe.Add(a, uint32(cB)))
	gS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gR == gS {
		goto x
	}
	gT = *(*int32)(unsafe.Add(a, _consts[79]))
	gU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gT == gU {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8748732, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto c
	}
	goto J
K:
	cE = cC
	goto L
M:
	cF = 0
	goto N
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bq == 2 {
		goto R
	}
	bu = l0 + 80
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if g0 == 4 {
		goto S
	}
	cJ = 3
	m.StepsLeft = b - 1
	g2 = Fn9639(m, bu, p+76, cJ)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto c
	}
	if g2 != 0 {
		goto z
	}
	X = 9
	Y = bu
	Z = cJ
	aa = 0
	goto i
Q:
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = gX
	goto y
R:
	cI = 0
	f = cI
	s = cI
	goto n
z:
	if bq != 4 {
		goto T
	}
	bv = l0 + 96
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if g4 == 6 {
		goto U
	}
	cL = 4
	m.StepsLeft = b - 1
	cM = Fn9632(m, bv, cL)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto c
	}
	if cM != 0 {
		bw = cM
		goto w
	}
	X = 9
	Y = bv
	Z = cL
	aa = 4
	goto i
S:
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = g1
	goto z
T:
	cK = 0
	f = cK
	s = cK
	goto n
U:
	g5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = g5
	goto w
V:
	m.StepsLeft = b - 1
	Fn9409(m, W)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8482856, p)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto t
O:
	bx = p + 12
	ha = m.G0
	cN = 16
	x = ha - cN
	m.G0 = x
	t = p + cN
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hb == 91 {
		goto W
	}
	aG = 0
	if base.B2i32(f&3 == aG)|base.B2i32(s == aG) == aG {
		goto X
	}
	D = f
	E = s
	ae = base.B2i32(s != aG)
j:
	if ae == 0 {
		goto A
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(58 == ho)|base.B2i32(uint32(E) < 4) == 0 {
		goto Y
	}
	c8 = D
	bK = E
Z:
	if bK == 0 {
		goto A
	}
	O = c8
	P = bK
g:
	aO = O
	c9 = P
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 58 == hq {
		goto ab
	}
	da = 1
	db = c9 - da
	if db != 0 {
		aO = aO + da
		c9 = db
		goto aa
	}
A:
	aP = 0
ac:
	if aP == 0 {
		goto B
	}
	bL = f
	dc = aP
	dd = aP + 1
ad:
	m.StepsLeft = b - 1
	F = Fn26271(m, dd, 0, 10)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto c
	}
	if 65535 < uint32(F) {
		goto B
	}
	m.StepsLeft = b - 1
	e = Fn9585(m, bL, dc-bL)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto c
	}
	g = p + 24
	l = 0
	ht = m.G0
	u = ht - 16
	switch int32(1) {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 5
	H = -1
d:
	if 0 < H {
		goto ag
	}
	i = p + 20
	j = 0
	h5 = m.G0
	v = h5 - 16
	switch j {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 5
	J = -1
e:
	if 0 < J {
		goto aj
	}
	m.StepsLeft = b - 1
	iI = Fn9154(m, e, x+12, x+8)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto c
	}
	if iI == 0 {
		goto ak
	}
	gG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(gG)))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if iO == 1 {
		goto al
	}
	gI = -1
am:
	m.StepsLeft = b - 1
	Fn9153(m, gG)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto c
	}
	K = gI
f:
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto c
	}
	bn = K
o:
	m.G0 = x + 16
	if bn == -1 {
		goto V
	}
	iS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = iS
	bo = t
	goto P
B:
	bn = -1
	goto o
W:
	cO = -1
	cP = 1
	ab = f + cP
	A = s - cP
	ax = 0
	if base.B2i32(ab&3 == ax)|base.B2i32(A == ax) == ax {
		goto an
	}
	B = ab
	C = A
	ac = base.B2i32(A != ax)
k:
	if ac == 0 {
		goto C
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(93 == hg)|base.B2i32(uint32(C) < 4) == 0 {
		goto ao
	}
	cW = B
	bD = C
ap:
	if bD == 0 {
		goto C
	}
	L = cW
	N = bD
h:
	aF = L
	cX = N
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if 93 == hi {
		goto ar
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		aF = aF + cY
		cX = cZ
		goto aq
	}
C:
	ad = 0
as:
	if ad == 0 {
		bn = cO
		goto o
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hj != 58 {
		bn = cO
		goto o
	}
	bL = ab
	dc = ad
	dd = ad + 2
	goto ad
an:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if hc == 93 {
		goto at
	}
	ay = A - 1
	by = 0
	az = f + 2
	if base.B2i32(az&3 == by)|base.B2i32(ay == by) != 0 {
		B = az
		C = ay
		ac = base.B2i32(ay != by)
		goto k
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hd == 93 {
		L = az
		N = ay
		goto h
	}
	aA = A - 2
	bz = 0
	gN = 3
	aB = f + gN
	if base.B2i32(aB&gN == bz)|base.B2i32(aA == bz) != 0 {
		B = aB
		C = aA
		ac = base.B2i32(aA != bz)
		goto k
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if he == 93 {
		L = aB
		N = aA
		goto h
	}
	cQ = 3
	aC = A - cQ
	bA = 0
	aD = f + 4
	if base.B2i32(aD&cQ == bA)|base.B2i32(aC == bA) != 0 {
		B = aD
		C = aC
		ac = base.B2i32(aC != bA)
		goto k
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if hf == 93 {
		L = aD
		N = aC
		goto h
	}
	cR = A - 4
	B = f + 5
	C = cR
	ac = base.B2i32(cR != 0)
	goto k
at:
	L = ab
	N = A
	goto h
ao:
	aE = B
	bB = C
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aE)))
	cS = hh ^ 1566399837
	cT = -2139062144
	if (16843008-cS|cS)&cT != cT {
		L = aE
		N = bB
		goto h
	}
	cU = 4
	cV = aE + cU
	bC = bB - cU
	if 3 < uint32(bC) {
		aE = cV
		bB = bC
		goto au
	}
	cW = cV
	bD = bC
	goto ap
ar:
	ad = aF
	goto as
X:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hk == 58 {
		goto av
	}
	c0 = 1
	aH = s - c0
	bE = 0
	aI = f + c0
	if base.B2i32(aI&3 == bE)|base.B2i32(aH == bE) != 0 {
		D = aI
		E = aH
		ae = base.B2i32(aH != bE)
		goto j
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if hl == 58 {
		O = aI
		P = aH
		goto g
	}
	c1 = 2
	aJ = s - c1
	bF = 0
	aK = f + c1
	if base.B2i32(aK&3 == bF)|base.B2i32(aJ == bF) != 0 {
		D = aK
		E = aJ
		ae = base.B2i32(aJ != bF)
		goto j
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if hm == 58 {
		O = aK
		P = aJ
		goto g
	}
	bG = 3
	aL = s - bG
	bH = 0
	aM = f + bG
	if base.B2i32(aM&bG == bH)|base.B2i32(aL == bH) != 0 {
		D = aM
		E = aL
		ae = base.B2i32(aL != bH)
		goto j
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hn == 58 {
		O = aM
		P = aL
		goto g
	}
	c2 = 4
	c3 = s - c2
	D = f + c2
	E = c3
	ae = base.B2i32(c3 != 0)
	goto j
av:
	O = f
	P = s
	goto g
Y:
	aN = D
	bI = E
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aN)))
	c4 = hp ^ 976894522
	c5 = -2139062144
	if (16843008-c4|c4)&c5 != c5 {
		O = aN
		P = bI
		goto g
	}
	c6 = 4
	c7 = aN + c6
	bJ = bI - c6
	if 3 < uint32(bJ) {
		aN = c7
		bI = bJ
		goto aw
	}
	c8 = c7
	bK = bJ
	goto Z
ab:
	aP = aO
	goto ac
a:
	H = c
	goto d
af:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dJ == 58 {
		goto ax
	}
	dK = e
ay:
	q = 0
	y = dK
	G = -1
	bU = dJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 0
	if base.B2i32(bU&255 == 58)&base.B2i32(G < dL) == dL {
		goto aA
	}
	bW = 1
	dS = 0
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<(uint(bW)%32)))) = uint16(dS)
	dT = y + bW
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dU == dS {
		goto aB
	}
	if q != 7 {
		en = dT
		eo = q
		ep = dU
		goto D
	}
aC:
	H = 0
	goto d
ae:
	de = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bM = de - 48
	if 9 < uint32(bM) {
		c = l
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(df-48) {
		goto aD
	}
	if de == 48 {
		c = l
		goto a
	}
	hu = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	dg = 48
	aQ = hu - dg
	af = 10
	dh = bM*af + df - dg
	hv = base.B2i32(uint32(aQ) < uint32(af))
	if uint32(aQ) < uint32(af) {
		goto aE
	}
	bN = dh
aF:
	if 255 < uint32(bN) {
		c = l
		goto a
	}
	if uint32(aQ) < uint32(af) {
		goto aG
	}
	di = 2
aH:
	dj = bN
	dk = di
aI:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dj)
	aR = e + dk
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if hw != 46 {
		c = l
		goto a
	}
	dl = aR + 1
	dm = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	bO = dm - 48
	if 9 < uint32(bO) {
		c = l
		goto a
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aR)+2)))
	if 9 < uint32(dn-48) {
		goto aJ
	}
	if dm == 48 {
		c = l
		goto a
	}
	hx = int32(*(*int8)(unsafe.Add(a, uint32(aR)+3)))
	do = 48
	aS = hx - do
	ag = 10
	dp = bO*ag + dn - do
	hy = base.B2i32(uint32(aS) < uint32(ag))
	if uint32(aS) < uint32(ag) {
		goto aK
	}
	bP = dp
aL:
	if 255 < uint32(bP) {
		c = l
		goto a
	}
	if uint32(aS) < uint32(ag) {
		goto aM
	}
	dq = 2
aN:
	dr = bP
	ds = dq
aO:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dr)
	aT = ds + dl
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hz != 46 {
		c = l
		goto a
	}
	dt = aT + 1
	du = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	bQ = du - 48
	if 9 < uint32(bQ) {
		c = l
		goto a
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(aT)+2)))
	if 9 < uint32(dv-48) {
		goto aP
	}
	if du == 48 {
		c = l
		goto a
	}
	hA = int32(*(*int8)(unsafe.Add(a, uint32(aT)+3)))
	dw = 48
	aU = hA - dw
	ah = 10
	dx = bQ*ah + dv - dw
	hB = base.B2i32(uint32(aU) < uint32(ah))
	if uint32(aU) < uint32(ah) {
		goto aQ
	}
	bR = dx
aR:
	if 255 < uint32(bR) {
		c = l
		goto a
	}
	if uint32(aU) < uint32(ah) {
		goto aS
	}
	dy = 2
aT:
	dz = bR
	dA = dy
aU:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dz)
	aV = dA + dt
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hC != 46 {
		c = l
		goto a
	}
	dB = aV + 1
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	bS = dC - 48
	if 9 < uint32(bS) {
		c = l
		goto a
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if uint32(dD-48) <= 9 {
		goto aV
	}
	dH = 1
	dI = bS
aW:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dI)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dB))))
	H = base.B2i32(hF == 0)
	goto d
aD:
	dj = bM
	dk = 1
	goto aI
aE:
	bN = aQ + dh*af
	goto aF
aG:
	di = 3
	goto aH
aJ:
	dr = bO
	ds = 1
	goto aO
aK:
	bP = aS + dp*ag
	goto aL
aM:
	dq = 3
	goto aN
aP:
	dz = bQ
	dA = 1
	goto aU
aQ:
	bR = aU + dx*ah
	goto aR
aS:
	dy = 3
	goto aT
aV:
	if dC == 48 {
		c = l
		goto a
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+3)))
	dE = 48
	aW = hD - dE
	ai = 10
	dF = bS*ai + dD - dE
	hE = base.B2i32(uint32(aW) < uint32(ai))
	if uint32(aW) < uint32(ai) {
		goto aX
	}
	bT = dF
aY:
	if 255 < uint32(bT) {
		c = l
		goto a
	}
	if uint32(aW) < uint32(ai) {
		goto aZ
	}
	dG = 2
a0:
	dH = dG
	dI = bT
	goto aW
aX:
	bT = aW + dF*ai
	goto aY
aZ:
	dG = 3
	goto a0
ax:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hG == 58 {
		dK = e + 1
		goto ay
	}
	H = 0
	goto d
a1:
	n = 0
	eq = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	b2 = eq - 48
	if 9 < uint32(b2) {
		c = n
		goto a
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if 9 < uint32(er-48) {
		goto a2
	}
	if eq == 48 {
		c = n
		goto a
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	es = 48
	aZ = hR - es
	ak = 10
	et = b2*ak + er - es
	hS = base.B2i32(uint32(aZ) < uint32(ak))
	if uint32(aZ) < uint32(ak) {
		goto a3
	}
	b3 = et
a4:
	if 255 < uint32(b3) {
		c = n
		goto a
	}
	if uint32(aZ) < uint32(ak) {
		goto a5
	}
	eu = 2
a6:
	ev = b3
	ew = eu
a7:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ev)
	a0 = R + ew
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hT != 46 {
		c = n
		goto a
	}
	ex = a0 + 1
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ex))))
	b4 = ey - 48
	if 9 < uint32(b4) {
		c = n
		goto a
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(a0)+2)))
	if 9 < uint32(ez-48) {
		goto a8
	}
	if ey == 48 {
		c = n
		goto a
	}
	hU = int32(*(*int8)(unsafe.Add(a, uint32(a0)+3)))
	eA = 48
	a1 = hU - eA
	al = 10
	eB = b4*al + ez - eA
	hV = base.B2i32(uint32(a1) < uint32(al))
	if uint32(a1) < uint32(al) {
		goto a9
	}
	b5 = eB
ba:
	if 255 < uint32(b5) {
		c = n
		goto a
	}
	if uint32(a1) < uint32(al) {
		goto bb
	}
	eC = 2
bc:
	eD = b5
	eE = eC
bd:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(eD)
	a2 = eE + ex
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if hW != 46 {
		c = n
		goto a
	}
	eF = a2 + 1
	eG = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	b6 = eG - 48
	if 9 < uint32(b6) {
		c = n
		goto a
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(a2)+2)))
	if 9 < uint32(eH-48) {
		goto be
	}
	if eG == 48 {
		c = n
		goto a
	}
	hX = int32(*(*int8)(unsafe.Add(a, uint32(a2)+3)))
	eI = 48
	a3 = hX - eI
	am = 10
	eJ = b6*am + eH - eI
	hY = base.B2i32(uint32(a3) < uint32(am))
	if uint32(a3) < uint32(am) {
		goto bf
	}
	b7 = eJ
bg:
	if 255 < uint32(b7) {
		c = n
		goto a
	}
	if uint32(a3) < uint32(am) {
		goto bh
	}
	eK = 2
bi:
	eL = b7
	eM = eK
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(eL)
	a4 = eM + eF
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hZ != 46 {
		c = n
		goto a
	}
	eN = a4 + 1
	eO = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	b8 = eO - 48
	if 9 < uint32(b8) {
		c = n
		goto a
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(a4)+2)))
	if uint32(eP-48) <= 9 {
		goto bk
	}
	eT = 1
	eU = b8
bl:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(eU)
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eN))))
	c = base.B2i32(h2 == 0)
	goto a
D:
	q = q + 1
	y = en
	G = eo
	bU = ep
	goto az
bm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	en = bX + 1
	eo = G
	ep = hQ
	goto D
p:
	if aj < 0 {
		goto q
	}
	d9 = 1
	b1 = u + aj<<(uint(d9)%32)
	ea = (Q-aj)<<(uint(d9)%32) + 2
	if ea != 0 {
		goto bn
	}
bo:
	if 6 < Q {
		goto q
	}
	eb = 1
	ec = 7 - Q
	if ec <= eb {
		goto bp
	}
	ed = ec
bq:
	ee = ed << 1
	if ee == 0 {
		goto q
	}
	base.MemoryFill(m, b1, int32(0), ee)
q:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	h = 8
	hI = ef<<(uint(h)%32) | int32(uint32(ef)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(hI)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	hJ = eg<<(uint(h)%32) | int32(uint32(eg)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hJ)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	hK = eh<<(uint(h)%32) | int32(uint32(eh)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hK)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	hL = ei<<(uint(h)%32) | int32(uint32(ei)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hL)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	hM = ej<<(uint(h)%32) | int32(uint32(ej)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(hM)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	hN = ek<<(uint(h)%32) | int32(uint32(ek)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hN)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	hO = el<<(uint(h)%32) | int32(uint32(el)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hO)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	hP = em<<(uint(h)%32) | int32(uint32(em)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(hP)
	if b0 == 0 {
		goto a1
	}
	H = 1
	goto d
l:
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<1))) = uint16(aX)
	bX = y + aY
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY == 0 {
		goto br
	}
	bZ = 0
	if q == 7 {
		c = bZ
		goto a
	}
	if bY == 58 {
		goto bm
	}
	if base.B2i32(G < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(bY != 46) != 0 {
		c = bZ
		goto a
	}
	d7 = 1
	d8 = q + d7
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(u|d8&7<<(uint(d7)%32)))) = uint16(hH)
	Q = d8
	R = y
	aj = G
	b0 = bZ
	goto p
E:
	dW = 4
	dX = dV + bV<<(uint(dW)%32)
	dY = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	dZ = dY - 48
	if 10 <= uint32(dZ) {
		goto bs
	}
	d1 = dZ
bt:
	d2 = dX<<(uint(dW)%32) + d1
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	d4 = d3 - 48
	if 10 <= uint32(d4) {
		goto bu
	}
	d6 = d4
bv:
	aX = d2<<4 + d6
	aY = 4
	goto l
bw:
	dV = dR - 87
	goto E
aA:
	dM = base.I32_extend8_s(bU)
	dN = dM - 48
	if 10 <= uint32(dN) {
		goto bx
	}
	bV = dN
by:
	dP = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	dQ = dP - 48
	if uint32(dQ) < 10 {
		dV = dQ
		goto E
	}
	dR = dP | 32
	if uint32(dR-97) <= 5 {
		goto bw
	}
	aX = bV
	aY = 1
	goto l
bx:
	dO = dM | 32
	if 5 < uint32(dO-97) {
		goto aC
	}
	bV = dO - 87
	goto by
aB:
	Q = q
	R = dT
	aj = q
	b0 = bW
	goto p
bz:
	aX = d2
	aY = 3
	goto l
bA:
	aX = dX
	aY = 2
	goto l
bs:
	d0 = dY | 32
	if 5 < uint32(d0-97) {
		goto bA
	}
	d1 = d0 - 87
	goto bt
bu:
	d5 = d3 | 32
	if 5 < uint32(d5-97) {
		goto bz
	}
	d6 = d5 - 87
	goto bv
br:
	if base.B2i32(q == 7)|base.B2i32(0 <= G) != 0 {
		Q = q
		R = y
		aj = G
		b0 = 1
		goto p
	}
	H = 0
	goto d
bn:
	base.MemoryCopy(m, b1-Q<<1+14, b1, ea)
	goto bo
bp:
	ed = eb
	goto bq
a2:
	ev = b2
	ew = 1
	goto a7
a3:
	b3 = aZ + et*ak
	goto a4
a5:
	eu = 3
	goto a6
a8:
	eD = b4
	eE = 1
	goto bd
a9:
	b5 = a1 + eB*al
	goto ba
bb:
	eC = 3
	goto bc
be:
	eL = b6
	eM = 1
	goto bj
bf:
	b7 = a3 + eJ*am
	goto bg
bh:
	eK = 3
	goto bi
bk:
	if eO == 48 {
		c = n
		goto a
	}
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(a4)+3)))
	eQ = 48
	a5 = h0 - eQ
	an = 10
	eR = b8*an + eP - eQ
	h1 = base.B2i32(uint32(a5) < uint32(an))
	if uint32(a5) < uint32(an) {
		goto bB
	}
	b9 = eR
bC:
	if 255 < uint32(b9) {
		c = n
		goto a
	}
	if uint32(a5) < uint32(an) {
		goto bD
	}
	eS = 2
bE:
	eT = eS
	eU = b9
	goto bl
bB:
	b9 = a5 + eR*an
	goto bC
bD:
	eS = 3
	goto bE
ag:
	h3 = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(h3)
	eV = 8
	h4 = (F<<(uint(eV)%32) | int32(uint32(F)>>(uint(eV)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 32
	K = 0
	goto f
b:
	J = d
	goto e
ai:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fr == 58 {
		goto bF
	}
	fs = e
bG:
	r = 0
	z = fs
	I = -1
	ci = fr
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 0
	if base.B2i32(ci&255 == 58)&base.B2i32(I < ft) == ft {
		goto bI
	}
	ck = 1
	fA = 0
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<(uint(ck)%32)))) = uint16(fA)
	fB = z + ck
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fC == fA {
		goto bJ
	}
	if r != 7 {
		f5 = fB
		f6 = r
		f7 = fC
		goto F
	}
bK:
	J = 0
	goto e
ah:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ca = eW - 48
	if 9 < uint32(ca) {
		d = j
		goto b
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(eX-48) {
		goto bL
	}
	if eW == 48 {
		d = j
		goto b
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	eY = 48
	a6 = h6 - eY
	ao = 10
	eZ = ca*ao + eX - eY
	h7 = base.B2i32(uint32(a6) < uint32(ao))
	if uint32(a6) < uint32(ao) {
		goto bM
	}
	cb = eZ
bN:
	if 255 < uint32(cb) {
		d = j
		goto b
	}
	if uint32(a6) < uint32(ao) {
		goto bO
	}
	e0 = 2
bP:
	e1 = cb
	e2 = e0
bQ:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e1)
	a7 = e + e2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if h8 != 46 {
		d = j
		goto b
	}
	e3 = a7 + 1
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	cc = e4 - 48
	if 9 < uint32(cc) {
		d = j
		goto b
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+2)))
	if 9 < uint32(e5-48) {
		goto bR
	}
	if e4 == 48 {
		d = j
		goto b
	}
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+3)))
	e6 = 48
	a8 = h9 - e6
	ap = 10
	e7 = cc*ap + e5 - e6
	ia = base.B2i32(uint32(a8) < uint32(ap))
	if uint32(a8) < uint32(ap) {
		goto bS
	}
	cd = e7
bT:
	if 255 < uint32(cd) {
		d = j
		goto b
	}
	if uint32(a8) < uint32(ap) {
		goto bU
	}
	e8 = 2
bV:
	e9 = cd
	fa = e8
bW:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(e9)
	a9 = fa + e3
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ib != 46 {
		d = j
		goto b
	}
	fb = a9 + 1
	fc = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	ce = fc - 48
	if 9 < uint32(ce) {
		d = j
		goto b
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(a9)+2)))
	if 9 < uint32(fd-48) {
		goto bX
	}
	if fc == 48 {
		d = j
		goto b
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(a9)+3)))
	fe = 48
	ba = ic - fe
	aq = 10
	ff = ce*aq + fd - fe
	id = base.B2i32(uint32(ba) < uint32(aq))
	if uint32(ba) < uint32(aq) {
		goto bY
	}
	cf = ff
bZ:
	if 255 < uint32(cf) {
		d = j
		goto b
	}
	if uint32(ba) < uint32(aq) {
		goto b0
	}
	fg = 2
b1:
	fh = cf
	fi = fg
b2:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(fh)
	bb = fi + fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ie != 46 {
		d = j
		goto b
	}
	fj = bb + 1
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	cg = fk - 48
	if 9 < uint32(cg) {
		d = j
		goto b
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32(fl-48) <= 9 {
		goto b3
	}
	fp = 1
	fq = cg
b4:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fq)
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(fp+fj))))
	J = base.B2i32(ii == 0)
	goto e
bL:
	e1 = ca
	e2 = 1
	goto bQ
bM:
	cb = a6 + eZ*ao
	goto bN
bO:
	e0 = 3
	goto bP
bR:
	e9 = cc
	fa = 1
	goto bW
bS:
	cd = a8 + e7*ap
	goto bT
bU:
	e8 = 3
	goto bV
bX:
	fh = ce
	fi = 1
	goto b2
bY:
	cf = ba + ff*aq
	goto bZ
b0:
	fg = 3
	goto b1
b3:
	if fk == 48 {
		d = j
		goto b
	}
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bb)+3)))
	fm = 48
	bc = ig - fm
	ar = 10
	fn = cg*ar + fl - fm
	ih = base.B2i32(uint32(bc) < uint32(ar))
	if uint32(bc) < uint32(ar) {
		goto b5
	}
	ch = fn
b6:
	if 255 < uint32(ch) {
		d = j
		goto b
	}
	if uint32(bc) < uint32(ar) {
		goto b7
	}
	fo = 2
b8:
	fp = fo
	fq = ch
	goto b4
b5:
	ch = bc + fn*ar
	goto b6
b7:
	fo = 3
	goto b8
bF:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ij == 58 {
		fs = e + 1
		goto bG
	}
	J = 0
	goto e
b9:
	o = 0
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cq = f8 - 48
	if 9 < uint32(cq) {
		d = o
		goto b
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if 9 < uint32(f9-48) {
		goto ca
	}
	if f8 == 48 {
		d = o
		goto b
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	ga = 48
	bf = iu - ga
	at = 10
	gb = cq*at + f9 - ga
	iv = base.B2i32(uint32(bf) < uint32(at))
	if uint32(bf) < uint32(at) {
		goto cb
	}
	cr = gb
cc:
	if 255 < uint32(cr) {
		d = o
		goto b
	}
	if uint32(bf) < uint32(at) {
		goto cd
	}
	gc = 2
ce:
	gd = cr
	ge = gc
cf:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gd)
	bg = T + ge
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iw != 46 {
		d = o
		goto b
	}
	gf = bg + 1
	gg = int32(*(*int8)(unsafe.Add(a, uint32(gf))))
	cs = gg - 48
	if 9 < uint32(cs) {
		d = o
		goto b
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(bg)+2)))
	if 9 < uint32(gh-48) {
		goto cg
	}
	if gg == 48 {
		d = o
		goto b
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(bg)+3)))
	gi = 48
	bh = ix - gi
	au = 10
	gj = cs*au + gh - gi
	iy = base.B2i32(uint32(bh) < uint32(au))
	if uint32(bh) < uint32(au) {
		goto ch
	}
	ct = gj
ci:
	if 255 < uint32(ct) {
		d = o
		goto b
	}
	if uint32(bh) < uint32(au) {
		goto cj
	}
	gk = 2
ck:
	gl = ct
	gm = gk
cl:
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(gl)
	bi = gm + gf
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if iz != 46 {
		d = o
		goto b
	}
	gn = bi + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	cu = gp - 48
	if 9 < uint32(cu) {
		d = o
		goto b
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bi)+2)))
	if 9 < uint32(gq-48) {
		goto cm
	}
	if gp == 48 {
		d = o
		goto b
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(bi)+3)))
	gr = 48
	bj = iA - gr
	av = 10
	gs = cu*av + gq - gr
	iB = base.B2i32(uint32(bj) < uint32(av))
	if uint32(bj) < uint32(av) {
		goto cn
	}
	cv = gs
co:
	if 255 < uint32(cv) {
		d = o
		goto b
	}
	if uint32(bj) < uint32(av) {
		goto cp
	}
	gt = 2
cq:
	gu = cv
	gv = gt
cr:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(gu)
	bk = gv + gn
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iC != 46 {
		d = o
		goto b
	}
	gw = bk + 1
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	cw = gx - 48
	if 9 < uint32(cw) {
		d = o
		goto b
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bk)+2)))
	if uint32(gy-48) <= 9 {
		goto cs
	}
	gC = 1
	gD = cw
ct:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(gD)
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(gC+gw))))
	d = base.B2i32(iF == 0)
	goto b
F:
	r = r + 1
	z = f5
	I = f6
	ci = f7
	goto bH
cu:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	f5 = cl + 1
	f6 = I
	f7 = it
	goto F
r:
	if as < 0 {
		goto s
	}
	fR = 1
	cp = v + as<<(uint(fR)%32)
	fS = (S-as)<<(uint(fR)%32) + 2
	if fS != 0 {
		goto cv
	}
cw:
	if 6 < S {
		goto s
	}
	fT = 1
	fU = 7 - S
	if fU <= fT {
		goto cx
	}
	fV = fU
cy:
	fW = fV << 1
	if fW == 0 {
		goto s
	}
	base.MemoryFill(m, cp, int32(0), fW)
s:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	k = 8
	il = fX<<(uint(k)%32) | int32(uint32(fX)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(il)
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	im = fY<<(uint(k)%32) | int32(uint32(fY)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(im)
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	in = fZ<<(uint(k)%32) | int32(uint32(fZ)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(in)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	io = f0<<(uint(k)%32) | int32(uint32(f0)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(io)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	ip = f1<<(uint(k)%32) | int32(uint32(f1)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ip)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	iq = f2<<(uint(k)%32) | int32(uint32(f2)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(iq)
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	ir = f3<<(uint(k)%32) | int32(uint32(f3)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ir)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	is = f4<<(uint(k)%32) | int32(uint32(f4)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(is)
	if co == 0 {
		goto b9
	}
	J = 1
	goto e
m:
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<1))) = uint16(bd)
	cl = z + be
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto cz
	}
	cn = 0
	if r == 7 {
		d = cn
		goto b
	}
	if cm == 58 {
		goto cu
	}
	if base.B2i32(I < 0)&base.B2i32(uint32(r) <= 5)|base.B2i32(cm != 46) != 0 {
		d = cn
		goto b
	}
	fP = 1
	fQ = r + fP
	ik = 0
	*(*uint16)(unsafe.Add(a, uint32(v|fQ&7<<(uint(fP)%32)))) = uint16(ik)
	S = fQ
	T = z
	as = I
	co = cn
	goto r
G:
	fE = 4
	fF = fD + cj<<(uint(fE)%32)
	fG = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	fH = fG - 48
	if 10 <= uint32(fH) {
		goto cA
	}
	fJ = fH
cB:
	fK = fF<<(uint(fE)%32) + fJ
	fL = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	fM = fL - 48
	if 10 <= uint32(fM) {
		goto cC
	}
	fO = fM
cD:
	bd = fK<<4 + fO
	be = 4
	goto m
cE:
	fD = fz - 87
	goto G
bI:
	fu = base.I32_extend8_s(ci)
	fv = fu - 48
	if 10 <= uint32(fv) {
		goto cF
	}
	cj = fv
cG:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	fy = fx - 48
	if uint32(fy) < 10 {
		fD = fy
		goto G
	}
	fz = fx | 32
	if uint32(fz-97) <= 5 {
		goto cE
	}
	bd = cj
	be = 1
	goto m
cF:
	fw = fu | 32
	if 5 < uint32(fw-97) {
		goto bK
	}
	cj = fw - 87
	goto cG
bJ:
	S = r
	T = fB
	as = r
	co = ck
	goto r
cH:
	bd = fK
	be = 3
	goto m
cI:
	bd = fF
	be = 2
	goto m
cA:
	fI = fG | 32
	if 5 < uint32(fI-97) {
		goto cI
	}
	fJ = fI - 87
	goto cB
cC:
	fN = fL | 32
	if 5 < uint32(fN-97) {
		goto cH
	}
	fO = fN - 87
	goto cD
cz:
	if base.B2i32(r == 7)|base.B2i32(0 <= I) != 0 {
		S = r
		T = z
		as = I
		co = 1
		goto r
	}
	J = 0
	goto e
cv:
	base.MemoryCopy(m, cp-S<<1+14, cp, fS)
	goto cw
cx:
	fV = fT
	goto cy
ca:
	gd = cq
	ge = 1
	goto cf
cb:
	cr = bf + gb*at
	goto cc
cd:
	gc = 3
	goto ce
cg:
	gl = cs
	gm = 1
	goto cl
ch:
	ct = bh + gj*au
	goto ci
cj:
	gk = 3
	goto ck
cm:
	gu = cu
	gv = 1
	goto cr
cn:
	cv = bj + gs*av
	goto co
cp:
	gt = 3
	goto cq
cs:
	if gx == 48 {
		d = o
		goto b
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(bk)+3)))
	gz = 48
	bl = iD - gz
	aw = 10
	gA = cw*aw + gy - gz
	iE = base.B2i32(uint32(bl) < uint32(aw))
	if uint32(bl) < uint32(aw) {
		goto cJ
	}
	cx = gA
cK:
	if 255 < uint32(cx) {
		d = o
		goto b
	}
	if uint32(bl) < uint32(aw) {
		goto cL
	}
	gB = 2
cM:
	gC = gB
	gD = cx
	goto ct
cJ:
	cx = bl + gA*aw
	goto cK
cL:
	gB = 3
	goto cM
aj:
	iG = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(iG)
	gE = 8
	iH = (F<<(uint(gE)%32) | int32(uint32(F)>>(uint(gE)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iH)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	K = 0
	goto f
ak:
	bm = -1
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if U == 0 {
		K = bm
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U + 16
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8532807, x)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if iL&64 != 0 {
		K = bm
		goto f
	}
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	gF = iM - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		K = bm
		goto f
	}
	m.StepsLeft = b - 1
	Fn9527(m, U)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto c
	}
	K = bm
	goto f
al:
	i2 = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(t))) = i3
	gH = 8
	iP = (F<<(uint(gH)%32) | int32(uint32(F)>>(uint(gH)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iP)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	gI = 0
	goto am
u:
	cz = 0
	base.MemoryFill(m, w+12, cz, int32(68))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = gK
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = gZ
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bt + 16
	gM = 8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = gJ
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(base.B2i32(bo != cz))
	m.StepsLeft = b - 1
	iW = Fn9438(m, W, 7, cz, w+gM)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto c
	}
	if iW != 0 {
		cA = -1
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(w)+72))
	cA = iY
	goto v
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, C, an, ao, ap, aq, l, D, S, ar, as, n, at, au, u, av int32
	var T, o, aw, ax, U, g, ay, az, aA, aB, aC, aD, c, e, h, E int32
	var i, aE, F, aF, aG, G, V, H, I, aH, J, aI, aJ, aK, v, w int32
	var x, W, X, f, aL, p, q, aM, aN, aO, Y, aP, aQ, Z, aa, ab int32
	var ac, ad, j, d, k, K, L, r, aR, y, aS, aT, ae, aU, aV, N int32
	var z, af, O, ag, ah, aW, A, P, ai, aj, aX, Q, aY, ak, s, B int32
	var t, aZ, a0, al, a1, am, a2, a3 int32
	R = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch C {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	o = C << 3
	if 32769 <= uint32(o) {
		goto l
	}
	U = R - (o+15)&-16
	m.G0 = U
	g = U
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if az&64 == 0 {
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = g
	e = 0
	h = aC
	E = aD
	i = ay & 512
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto q
	}
	W = C - 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = Fn9588(m, W, X, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i | 22
	aa = W*X + e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = aa + f
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(Z)
	ac = 16
	ad = l0 + ac
	j = c
	d = ab + ac
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j - 8
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if 0 <= N {
		goto t
	}
	A = 0 - N
	P = d - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 10
	aj = base.I32_div_u_s(A, ai)
	aX = A - aj*ai | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	Q = P - 1
	if 9 < uint32(A) {
		A = aj
		P = Q
		goto u
	}
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aY)
	ak = Q
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	s = ak
b:
	if k != g {
		goto w
	}
	if 32769 <= uint32(o) {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if am == 0 {
		goto z
	}
	if al&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
d:
	m.G0 = R
	m.StepsLeft = b
	return
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = ap
	D = aq
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if S != 6 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if at&64 != 0 {
		u = n
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
	u = n
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if av&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = T
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	goto d
E:
	l = ao<<1&8 ^ 24 + l
	D = D - 1
	goto A
B:
	if S == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn11870(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		u = ar
		goto h
	}
a:
	m.StepsLeft = b
	return
C:
	T = 6
	goto D
l:
	m.StepsLeft = b - 1
	aw = Fn9575(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = aw
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
	goto o
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aE {
	case 0:
		v = c
		w = e
		x = i
		goto g
	default:
	case 4:
		goto F
	case 6:
		goto G
	}
	m.StepsLeft = b - 1
	J = Fn11870(m, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	v = c + 8
	w = e + aJ
	x = i & aK & 512
g:
	c = v
	e = w
	h = h + (aB<<1&8 ^ 24)
	E = E - 1
	i = x
	goto p
H:
	v = c + 8
	w = H
	x = i
	goto g
F:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	H = e + base.B2i32(G <= V)
	I = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto H
	}
	aH = base.I32_div_s(I, int32(10))
	H = H + 1
	I = aH
	goto I
G:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = c + 8
	w = e + aF
	x = i & aG & 512
	goto g
r:
	p = c - 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(p+8) {
		goto K
	}
	if uint32(o) < 32769 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
K:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aM == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aN&64 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	p = p - 8
	goto J
s:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = d - L
	if L != 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if aR == 0 {
		s = r
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if aS&64 != 0 {
		s = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = aT - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae != 0 {
		s = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	s = r
	goto b
L:
	base.MemoryCopy(m, r, K+16, L)
	goto M
t:
	z = N
	af = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = af - 1
	ag = 10
	ah = base.I32_div_u_s(z, ag)
	aW = z - ah*ag | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aW)
	if 9 < uint32(z) {
		z = ah
		af = O
		goto N
	}
	ak = O
	goto v
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s - B
	if B == 1 {
		goto O
	}
	if B == 0 {
		j = k
		d = t
		goto f
	}
	base.MemoryCopy(m, t, ad, B)
	j = k
	d = t
	goto f
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	j = k
	d = t
	goto f
x:
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn12036(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ab, d, ac, A, x, ad, B, ae, af, ag, ah, ai, aj, ak, al int32
	var q, am, C, D, l, i, e, j, an, E, ao, ap, F, aq, G, ar int32
	var H, as, I, n, at, au, av, aw, r, ax, ay, az, c, aA, aB, aC int32
	var aD, aE, J, aF, aG, aH, K, aI, f, y, aJ, aK, aL, aM, aN, L int32
	var aO, aP, aQ, N, o, aR, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, O, a5, a6, u, a7, z, a8, a9, ba, bb, bc, P int32
	var Q, bd, be, bf, bg, R, bh, S, T, bi, U, bj, V, bk, bl, bm int32
	var g, h, W, X, bn, p, k, bo, bp, Y, bq, s, br, bs, Z, bt int32
	var aa, v int32
	_, _, _, _, _ = aG, a0, a2, a5, be
	w = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	x = w
q:
	if l0 != 0 {
		goto r
	}
s:
	B = 0
	m.StepsLeft = b - 1
	Fn12116(m, 8391319, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = B
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
p:
	if l2&65536 != 0 {
		goto t
	}
	A = w
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	x = A
	goto q
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = ac
	goto u
v:
	if l2&1 != 0 {
		goto w
	}
	l = l0
	i = w
	e = l2
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	m.StepsLeft = b - 1
	j = Fn9464(m, l, d+12, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	if e&256 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ap != 0 {
		goto h
	}
	F = 0
	m.StepsLeft = b - 1
	Fn9413(m, j, l4, e, 2, 1, 44, 8520081, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = F
	k = i
c:
	if k == 0 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bo&64 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = bp - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	if base.B2i32(l3 == 0)|p != 0 {
		v = p
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto z
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if br&64 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = bs - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9527(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
i:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
	v = aa
	goto d
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad != 0 {
		goto v
	}
	goto s
a:
	m.StepsLeft = b
	return 0
w:
	if x != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ai = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	ak = Fn9101(m, l0, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = ak
B:
	am = *(*int32)(unsafe.Add(a, _consts[77]))
	if am != 0 {
		p = 0
		k = q
		goto c
	}
	if q != 0 {
		goto C
	}
	C = l0
D:
	if q != 0 {
		goto E
	}
	D = l2
F:
	l = C
	i = q
	e = D
	goto x
A:
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = ag
	goto B
C:
	C = q + 16
	goto D
E:
	D = l2&-16386 | 16384
	goto F
y:
	E = 0
	m.StepsLeft = b - 1
	Fn9410(m, 8834890, l4, e, 21, 8760646, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = E
	k = i
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if ar == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+20))
	n = l2 & 2048
	if n != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	av = Fn9584(m, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = av
I:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	c = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, ax, l1, e&-9, l3, l4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn9419(m, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto j
	}
	J = 0
	m.StepsLeft = b - 1
	Fn9413(m, j, l4, e, 2, 1, 41, 8500201, J)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn9429(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	W = J
	X = i
K:
	m.StepsLeft = b - 1
	Fn26301(m, r)
	a = m.M
	b = m.StepsLeft
	p = W
	k = X
	goto c
G:
	H = 0
	m.StepsLeft = b - 1
	Fn9413(m, j, l4, e, 2, 1, 40, 8615105, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = H
	k = i
	goto c
H:
	m.StepsLeft = b - 1
	at = Fn9605(m, I)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto I
L:
	m.StepsLeft = b - 1
	Fn9527(m, r)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = g
	k = h
	goto c
b:
	if n == 0 {
		goto L
	}
	W = g
	X = h
	goto K
J:
	if e&8 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn9419(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = 0
	h = i
	goto b
M:
	m.StepsLeft = b - 1
	Fn9418(m, r, l4, 8626958)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	K = 0
	if base.B2i32(l3 == K)|base.B2i32(i == K) != 0 {
		f = i
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI != 0 {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if y != 0 {
		goto O
	}
	if n == 0 {
		goto l
	}
P:
	m.StepsLeft = b - 1
	aJ = Fn9605(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = aJ
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = L
	if l4 == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aO|n != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[83]))
	if l4 == aP {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9470(m, c, l4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	if e&16 != 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if R == 0 {
		g = c
		h = f
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bh&1 != 0 {
		g = c
		h = f
		goto b
	}
	S = 97
	m.StepsLeft = b - 1
	T = Fn26279(m, l1, S)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bi == S {
		goto S
	}
	U = 0
T:
	if U == 0 {
		g = c
		h = f
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bj != 0 {
		g = c
		h = f
		goto b
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	m.StepsLeft = b - 1
	bk = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, V, 1, d+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		g = c
		h = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bm
	g = c
	h = f
	goto b
l:
	m.StepsLeft = b - 1
	aM = Fn9584(m, l)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = aM
	goto Q
U:
	m.StepsLeft = b - 1
	Fn9527(m, y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto l
O:
	if n == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn26301(m, y)
	a = m.M
	b = m.StepsLeft
	goto P
R:
	N = int32(uint32(e)>>5) & 1
	o = d + 8
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if N&2 != 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if aS == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	u = 0
g:
	switch u {
	case 0:
		g = c
		h = f
		goto b
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn9413(m, j, l4, e, 2, 1, 6, 8533136, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	be = Fn9429(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(a7)+96))
	if z != 0 {
		goto W
	}
	if n == 0 {
		goto o
	}
X:
	m.StepsLeft = b - 1
	a8 = Fn9605(m, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = a8
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+96)) = P
	g = Q
	h = f
	goto b
m:
	u = 2
	goto g
n:
	if N != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	aV = Fn9375(m, 0, 2097152)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = aV
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	if t == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aX = Fn9455(m, c, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	a2 = Fn9429(m, c, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = 0
	m.StepsLeft = b - 1
	a5 = Fn9448(m, a4, O, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = 1
	goto g
Z:
	m.StepsLeft = b - 1
	aT = Fn9378(m, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = aT
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	a0 = Fn9429(m, aZ, 3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	u = 3
	goto g
o:
	m.StepsLeft = b - 1
	bb = Fn9584(m, l)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = bb
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn9527(m, z)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto o
W:
	if n == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn26301(m, z)
	a = m.M
	b = m.StepsLeft
	goto X
S:
	U = T
	goto T
z:
	v = 0
	goto d
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, au, L, n, av, i, N, aw, ax, c, ay, h, az, o int32
	var O, aA, t, P, aB, Q, aC, R, S, aD, T, aE, aF, U, aG, aH int32
	var V, aI, W, aJ, X, aK, Y, Z, aa, g, aL, ab, u, v, aM, f int32
	var aN, aO, w, x, p, y, aP, z, A, B, ac, ad, ae, C, af, D int32
	var ag, aQ, aR, aS, aT, ah, aU, ai, aV, aW, aX, aY, aZ, E, aj, a0 int32
	var a1, F, ak, a2, a3, q, G, a4, e, a5, a6, al, a7, j, am, an int32
	var ao, a8, a9, r, s, ba, H, bb, bc, I, J, ap, bd, aq, be, ar int32
	var as, bf, K, bg, at, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	_ = aS
	k = m.G0
	d = k + -64
	m.G0 = d
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) < uint32(au) {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto h
	}
	if l3 == 32 {
		goto q
	}
	m.StepsLeft = b - 1
	a1 = Fn9815(m, E, 8598005, 23, 0)
	a = m.M
	b = m.StepsLeft
	F = a1
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	q = a3
	G = a2 << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a4 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != l2 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	al = Fn11436(m, 75657252, a6)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	j = a7
u:
	if j == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = l3 & am
	if an|F == 0 {
		goto v
	}
	if am&128 == 0 {
		goto w
	}
x:
	if an == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	K = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, e, l3, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	if F == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
c:
	at = 16
	q = q + at
	G = G - at
	goto s
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+l<<2)))
	n = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(n) < uint32(av) {
		goto A
	}
	l = l + 1
	goto o
b:
	n = n + 1
	goto z
i:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8446500, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8857580, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8430312, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8446235, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = *(*int32)(unsafe.Add(a, uint32(L+12+n<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N != 0 {
		goto E
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn9988(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn11928(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	O = Fn11436(m, 75657252, h)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	t = aA
H:
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto e
	}
	if P&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R&l3|base.B2i32(l4&R == 0) != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	if S&128 == 0 {
		goto l
	}
	goto i
E:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aw == 3 {
		goto D
	}
	goto F
a:
	m.StepsLeft = b
	return
G:
	t = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn26301(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
l:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
k:
	aE = *(*int32)(unsafe.Add(a, _consts[85]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	U = int32(uint32(aF)>>30) & 2
	if o != 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aS = Fn9820(m, l0, c, 0, U, l2, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto b
	}
	if ah&128 != 0 {
		goto i
	}
	goto l
J:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	V = Fn9820(m, l0, c, aG, U, l2, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	if W&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	Y = V + 32
	Z = 0
	aa = Z
	g = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aL) <= uint32(g) {
		goto b
	}
	ab = o + 12 + g<<2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 258 {
		goto C
	}
	if v == 549 {
		goto M
	}
	if aa&1 != 0 {
		goto B
	}
	ag = ab
N:
	m.StepsLeft = b - 1
	Fn9978(m, V+g*24+40, ag, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = base.B2i32(v == 549)
	g = g + 1
	goto L
K:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
M:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aN&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(Y+g*24))) = f
	w = g
	x = Y
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ag = u + 12
		goto N
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 0 {
		goto m
	}
	if f == p {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != aP {
		goto m
	}
	z = 0
	if y == z {
		D = z
		goto n
	}
	A = p + 16
	B = f + 16
	ac = y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ad == ae {
		goto S
	}
	D = ad - ae
n:
	if D == 0 {
		goto j
	}
m:
	w = w - 1
	x = x + 24
	goto Q
O:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
	goto P
S:
	C = 1
	af = ac - C
	if af != 0 {
		A = A + C
		B = B + C
		ac = af
		goto R
	}
	D = z
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = K
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8862105, k+-16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	m.StepsLeft = b - 1
	Fn12108(m, 1, 8781452, k+-32)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bh = Fn9818(m, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bk = Fn9818(m, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	m.StepsLeft = b - 1
	Fn12108(m, 1, 9017061, k+-48)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return
q:
	aj = 1
	m.StepsLeft = b - 1
	a0 = Fn9815(m, E, 8598005, 23, l2-aj+aj)
	a = m.M
	b = m.StepsLeft
	F = a0
	goto r
t:
	j = 0
	goto u
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	r = a9
	s = a8 << 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if ba == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == e {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb != bc {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == J {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ap != bd {
		goto d
	}
	aq = 16
	m.StepsLeft = b - 1
	be = Fn26274(m, I+aq, J+aq, ap)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto g
	}
d:
	ar = 16
	r = r + ar
	s = s - ar
	goto U
V:
	if s != 0 {
		goto T
	}
	goto x
g:
	goto V
}
func Fn10049(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, j, g, Z, aa, aV, ab, ac, aW, ad, ae, aX, t, u, aY int32
	var aZ, p, af, v, w, a0, ag, a1, e, ah, k, a2, a3, ai, a4, x int32
	var aj, a5, a6, l, n, a7, ak, a8, a9, ba, bb, c, bc, bd, al, be int32
	var bf, am, h, bg, bh, bi, y, q, z, bj, bk, f, A, o, bl, an int32
	var B, C, D, ao, ap, aq, E, ar, F, as, at, G, H, I, J, bm int32
	var bn, au, av, K, bo, aw, ax, ay, L, N, O, P, bp, bq, az, aA int32
	var Q, R, aB, S, br, aC, T, U, V, aD, aE, aF, W, aG, X, r int32
	var bs, bt, bu, aH, i, bv, aI, Y, aJ, s, aK, bw, bx, by, bz, aL int32
	var bA, bB, aM, aN, bC, aO, bD, bE, aP, bF, aQ, bG, bH, bI, bJ, aR int32
	var bK, bL, bM, bN, bO, aS, bP, bQ, bR, aT, bS, bT, bU, bV int32
	_ = bh
	aU = m.G0
	d = aU - 80
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[86]))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	switch g - 2 {
	case 0:
		goto r
	case 1:
		goto h
	case 2:
		goto s
	default:
	}
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	if Z != 0 {
		p = Z
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = aa
	t = aa
	u = 75657704
i:
	m.StepsLeft = b - 1
	Fn11437(m, t, 8, 6800, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aZ
e:
	af = j + 16
	v = l0 + 12
	w = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(a0) {
		goto u
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = *(*int32)(unsafe.Add(a, _consts[88]))
	if ad != 0 {
		p = ad
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = ae
	t = ae
	u = 75657712
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	if ab != 0 {
		p = ab
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = ac
		t = ac
		u = 75657708
		goto i
	}
a:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8692690, d)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8715834, d+32)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 0 {
		goto x
	}
	ai = e + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	x = Fn26275(m, ai, 92, a4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto y
	}
z:
	if x != 0 {
		goto A
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a9&64 == 0 {
		goto B
	}
C:
	if j != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8467633, d+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = e
b:
	if base.B2i32(g != 4) == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	al = Fn11928(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if g != 1 {
		f = al
		goto c
	}
	bf = m.G0
	am = 16
	h = bf - am
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + am
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn9932(m, c, h+12, h+8)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = 23994480
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bj == y {
		goto F
	}
G:
	q = q + 8
	goto E
x:
	k = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		c = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	c = k
	goto b
y:
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = aj
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ai + a5 - aj
	goto z
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	l = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	n = Fn9575(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if l != 0 {
		goto H
	}
I:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+l))) = uint8(a8)
	c = n
	goto b
H:
	base.MemoryCopy(m, ak, a6, l)
	goto I
B:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
	goto C
c:
	A = *(*int32)(unsafe.Add(a, _consts[91]))
	if c == A {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o == bl {
		goto J
	}
K:
	if o == 3 {
		goto L
	}
	aw = o
M:
	if aw != 2 {
		goto d
	}
	ax = c + 16
	ay = 8502639
	if ax == ay {
		goto N
	}
	L = ax
	N = ay
	O = 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto P
	}
	P = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[92]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[92]))))
	if az == aA {
		L = L + P
		N = N + P
		O = O - P
		goto O
	}
	Q = az - aA
k:
	if Q != 0 {
		goto d
	}
f:
	switch g - 1 - 1 {
	case 0:
		goto Q
	case 1:
		goto h
	case 2:
		goto R
	default:
		r = 8784706
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn12106(m, 8192, r, d+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
d:
	if j != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aP = Fn11436(m, 75657716, f)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = base.B2i32(bF&g != 0)
U:
	if aQ == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10074(m, g, e, c, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bH&64 == 0 {
		goto V
	}
W:
	bJ = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	aR = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aR
	m.StepsLeft = b - 1
	bL = Fn11469(m, p, f, d - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto v
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bN&64 != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = bO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
m:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bQ&64 != 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
n:
	v = v + 4
	w = w + 1
	goto t
D:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		f = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	f = c
	goto c
X:
	if z != 0 {
		goto w
	}
	f = al
	goto c
Y:
	m.G0 = h + 16
	goto X
j:
	goto Y
F:
	m.StepsLeft = b - 1
	bk = Fn11894(m, bi, y, z, y)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto j
	}
	goto G
J:
	an = 16
	B = 0
	if o == B {
		F = B
		goto o
	}
	C = c + an
	D = A + an
	ao = o
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap == aq {
		goto aa
	}
	F = ap - aq
o:
	if F == 0 {
		goto f
	}
	goto K
aa:
	E = 1
	ar = ao - E
	if ar != 0 {
		C = C + E
		D = D + E
		ao = ar
		goto Z
	}
	F = B
	goto o
L:
	as = c + 16
	at = 8460883
	if as == at {
		goto ab
	}
	G = as
	H = at
	I = 3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto ad
	}
	J = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[92]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[92]))))
	if au == av {
		G = G + J
		H = H + J
		I = I - J
		goto ac
	}
	K = au - av
p:
	if K == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bo
	goto M
ab:
	K = 0
	goto p
ad:
	K = 0
	goto p
N:
	Q = 0
	goto k
P:
	Q = 0
	goto k
R:
	r = 8963354
	goto g
Q:
	R = *(*int32)(unsafe.Add(a, _consts[91]))
	if c == R {
		goto d
	}
	aB = 8963409
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != br {
		r = aB
		goto g
	}
	aC = 16
	T = 0
	if S == T {
		X = T
		goto q
	}
	U = c + aC
	V = R + aC
	aD = S
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == aF {
		goto af
	}
	X = aE - aF
q:
	if X != 0 {
		r = aB
		goto g
	}
	goto d
af:
	W = 1
	aG = aD - W
	if aG != 0 {
		U = U + W
		V = V + W
		aD = aG
		goto ae
	}
	X = T
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = bt + bu + 1
	m.StepsLeft = b - 1
	i = Fn9575(m, aH&-8+24)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = aI
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = af + s
	if uint32(aK) < uint32(af+aJ) {
		goto ah
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+aJ))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = Y + bz
	bA = 92
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = bB + 1
	if aM != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	aN = Fn11436(m, 75657716, i)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = base.B2i32(bC&g != 0)
al:
	if aO != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn9527(m, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(bx)
	s = s + 1
	goto ag
ai:
	base.MemoryCopy(m, aL+1, f+16, aM)
	goto aj
ak:
	aO = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn10074(m, g, e, c, i)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto an
T:
	aQ = 0
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	goto W
}
func Fn10141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aZ, c, a0, d, a1, R, a2, S, a3, A, a4, a5, T, U, a6 int32
	var a7, V, W, X, Y, a8, a9, Z, aa, ba, ab, bb, ac, bc, B, bd int32
	var ad, ae, C, be, af, ag, ah, ai, bf, aj, bg, ak, bh, q, bi, al int32
	var am, an, bj, bk, ao, ap, aq, ar, bl, bm, D, bn, as, at, bo, r int32
	var e, k, au, l, bp, g, bq, br, bs, bt, av, bu, bv, bw, aw, h int32
	var bx, by, bz, bA, ax, bB, ay, bC, az, aA, s, bD, bE, E, aB, bF int32
	var bG, F, G, bH, aC, H, aD, t, u, bI, aE, bJ, bK, aF, I, aG int32
	var J, aH, K, aI, bL, bM, bN, bO, bP, bQ, aJ, bR, aK, aL, bS, bT int32
	var v, i, aM, bU, bV, L, N, bW, aN, O, aO, w, x, bX, aP, bY int32
	var bZ, aQ, P, aR, Q, aS, y, b0, b1, b2, b3, b4, j, z, n, aT int32
	var b5, aU, o, aV, b6, aW, b7, b8, p, aX, b9, aY, ca, cb int32
	_, _ = bF, bU
	f = 0
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if a1 == 4 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[94]))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if 0 <= ba {
		goto g
	}
	ab = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb != ab {
		goto x
	}
	B = l0 + 48
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd == 6 {
		goto y
	}
	ae = 1
	m.StepsLeft = b - 1
	C = Fn9632(m, B, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		r = C
		goto e
	}
	af = 9
	ag = B
	ah = ae
	ai = 4
z:
	m.StepsLeft = b - 1
	Fn9615(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	au = c + 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = m.G0
	g = bp - 32
	m.G0 = g
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 2 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if br&16 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bs = Fn9657(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		j = -1
		goto c
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if av == 0 {
		goto l
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 2 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[95]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+av)))
	aw = bw + 12
A:
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	if h != 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bL == 4 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	m.StepsLeft = b - 1
	Fn12116(m, 8859764, g+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = g + 32
	if j != -1 {
		goto F
	}
	if k == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX&64 != 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9527(m, p)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
e:
	e = r
	k = 0
	goto h
w:
	R = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != R {
		goto H
	}
	A = l0 + 48
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 == 4 {
		goto I
	}
	T = 1
	U = 0
	m.StepsLeft = b - 1
	a6 = Fn9639(m, A, c+8, T)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		e = U
		k = U
		goto h
	}
	V = A
	W = 9
	X = T
J:
	Y = 0
	m.StepsLeft = b - 1
	Fn9615(m, W, X, Y, Y, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
H:
	S = 1
	m.StepsLeft = b - 1
	Fn9614(m, S, S)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		V = f
		W = R
		X = f
		goto J
	}
a:
	m.StepsLeft = b
	return
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	r = 0
	goto e
g:
	aj = 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bg != aj {
		goto K
	}
	q = l0 + 48
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bi - 4 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
	an = 1
	m.StepsLeft = b - 1
	bj = Fn9646(m, q, c+12, c+8, an)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto N
	}
	ao = 9
	ap = q
	aq = an
	ar = 28
O:
	m.StepsLeft = b - 1
	Fn9615(m, ao, aq, 0, ar, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
x:
	ac = 1
	m.StepsLeft = b - 1
	Fn9614(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = ab
	ag = f
	ah = f
	ai = 0
	goto z
y:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	r = ad
	goto e
m:
	m.StepsLeft = b - 1
	at = Fn11863(m, as)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	e = at
	k = 1
	goto h
n:
	if D != 0 {
		r = D
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = bn
	goto m
N:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = bm
	goto n
K:
	ak = 1
	m.StepsLeft = b - 1
	Fn9614(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ao = aj
	ap = f
	aq = f
	ar = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	as = am
	goto m
M:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	D = al
	goto n
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bQ&1 == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if aJ == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, _consts[95]))
	aK = *(*int32)(unsafe.Add(a, uint32(bR+aJ)))
	if aK != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	bS = Fn9654(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	v = bS
p:
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aM == 0 {
		goto S
	}
	L = aM
T:
	N = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(N+(bW|L)<<2)))
	if aN == -1 {
		goto q
	}
	O = aN + N
	aO = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aO == i {
		Q = O
		goto r
	}
	w = O
	x = aO
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bX != L) != 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aP != bY {
		goto s
	}
	m.StepsLeft = b - 1
	bZ = Fn26274(m, x+16, i+16, aP)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		Q = w
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aQ == -1 {
		goto q
	}
	P = aQ + N
	aR = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aR != i {
		w = P
		x = aR
		goto U
	}
	Q = P
r:
	aS = Q
V:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b0 == 11 {
		goto W
	}
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	j = 0
	goto c
l:
	aw = d + 312
	goto A
B:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bx == 4 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		goto Z
	}
	F = aB
aa:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(G+(bH|F)<<2)))
	if aC == -1 {
		goto t
	}
	H = aC + G
	aD = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aD == e {
		J = H
		goto u
	}
	t = H
	u = aD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(bI != F) != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aE != bJ {
		goto v
	}
	m.StepsLeft = b - 1
	bK = Fn26274(m, u+16, e+16, aE)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		J = t
		goto u
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aF == -1 {
		goto t
	}
	I = aF + G
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != e {
		t = I
		u = aG
		goto ab
	}
	J = I
u:
	aH = J
ac:
	K = aH
ad:
	if K != 0 {
		goto P
	}
	goto C
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if by&4 != 0 {
		goto ae
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = ay + (bC|l)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto i
	}
	s = aA + ay
	bD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == bD {
		goto ag
	}
ah:
	az = s + 12
	goto af
ai:
	K = E
	goto ad
j:
	goto ai
i:
	E = 0
	goto j
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bz) <= uint32(l) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = bA + l<<4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bB != 0 {
		E = ax
		goto j
	}
	goto i
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bE == 0 {
		E = s
		goto j
	}
	goto ah
Z:
	m.StepsLeft = b - 1
	bF = Fn11997(m, e)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bG
	goto aa
t:
	aH = 0
	goto ac
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = aI
	j = aI
	goto c
E:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	m.StepsLeft = b - 1
	Fn12116(m, 8859719, g)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = -1
	goto c
o:
	v = d + 132
	goto p
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 0 {
		v = aL
		goto p
	}
	goto R
S:
	m.StepsLeft = b - 1
	bU = Fn11997(m, i)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = bV
	goto T
q:
	aS = 0
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	m.StepsLeft = b - 1
	b2 = Fn10206(m, y, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		j = -1
		goto c
	}
	goto X
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
aj:
	m.StepsLeft = b - 1
	Fn9527(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto ak
	}
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV&64 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto f
	}
	if aV&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn9527(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
ak:
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&64 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto d
	}
	if aT&128 == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn26301(m, n)
	a = m.M
	b = m.StepsLeft
	goto d
al:
	m.StepsLeft = b - 1
	Fn26301(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	m.StepsLeft = b - 1
	Fn26301(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn10294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, c, d, ag, H, k, v, w, f, l, ah, ai, n, aj, g int32
	var x, o, I, ak, al, J, am, K, y, L, an, ao, N, ap, h, aq int32
	var ar, as, at, z, au, O, av, aw, ax, ay, az, aA, aB, p, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, S, A, T, aK, B, aL, aM int32
	var U, i, C, D, E, q, aN, aO, aP, aQ, V, aR, aS, aT, r, aU int32
	var aV, aW, W, aX, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, s, a6 int32
	var a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, t, bh, bi, bj, aa int32
	var bk, F, bl, bm, ab, bn, bo, j, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, u, by, bz, bA, ac, bB, ad, ae, G int32
	_, _, _, _, _ = aw, aP, a1, bb, bt
	e = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 2 {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aM&4 != 0 {
		G = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = e
	C = 8
	D = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == i {
		ad = e
		goto k
	}
	E = l0 + D
	q = E + 56
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(i) < uint32(aO) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = aY + C
	m.StepsLeft = b - 1
	aZ = Fn9751(m, c, X-8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba == 11 {
		goto s
	}
m:
	F = E + 48
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	ab = E + 52
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if bo&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 778
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
l:
	i = i + 1
	C = C + 20
	D = D + 16
	goto p
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return G
n:
	G = 0 - ae
	goto d
c:
	ae = base.B2i32(uint32(k) < uint32(H))
	goto n
k:
	G = 0 - ad
	goto d
e:
	ad = base.B2i32(uint32(i) < uint32(U))
	goto k
t:
	bt = 75658296
	bu = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	bw = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	Fn9625(m, bw, k+1, 8786498, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	by = *(*int32)(unsafe.Add(a, _consts[77]))
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bB == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 75658664
f:
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = e
	v = e
	w = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == H {
		ae = e
		goto n
	}
	f = l0 + w
	l = f + 56
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n = ai + v
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if aj != 64 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x&255 == 11 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aK
	if x&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
b:
	k = k + 1
	v = v + 28
	w = w + 16
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = o & 1
	if I != 0 {
		goto w
	}
	J = o
x:
	if J != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10286(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+36))
	y = K
	L = K & 1
z:
	if L != 0 {
		goto A
	}
	N = y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq != 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if O&65280 != 0 {
		goto D
	}
E:
	aw = 75658296
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aA = Fn10206(m, c, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aF == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = 75658664
g:
	if aA == -1 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = T
	if A&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, _consts[95]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto x
y:
	y = o
	L = I
	goto z
a:
	m.StepsLeft = b
	return 0
A:
	an = *(*int32)(unsafe.Add(a, _consts[95]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+y)))
	N = ao
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(f+52))) = ar
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
	goto E
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
q:
	aP = 75658296
	aQ = *(*int32)(unsafe.Add(a, _consts[94]))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	aS = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	Fn9625(m, aS, i+1, 8786498, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	aU = *(*int32)(unsafe.Add(a, _consts[77]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW == 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aX == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = W
	*(*int32)(unsafe.Add(a, uint32(r))) = 75658664
h:
	goto e
r:
	a1 = 75658296
	a2 = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	a4 = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	Fn9625(m, a4, i+1, 8579922, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a6 = *(*int32)(unsafe.Add(a, _consts[77]))
	if a6 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a9 == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 75658664
i:
	goto e
s:
	bb = 75658296
	bc = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bf = Fn10206(m, c, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	bh = *(*int32)(unsafe.Add(a, _consts[77]))
	if bh == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bk == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = aa
	*(*int32)(unsafe.Add(a, uint32(t))) = 75658664
j:
	if bf == -1 {
		goto e
	}
	goto m
	goto m
}
func Fn10658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, f, c, d, aq, s, ar, as, z, A, at, au, B, av, C, p int32
	var aw, D, ax, ay, az, aA, aB, aC, E, F, j, aD, t, q, k, aE int32
	var aF, G, aG, aH, H, u, I, aI, J, l, K, L, N, O, P, Q int32
	var R, S, T, aJ, U, v, V, W, w, aK, aL, X, Y, aM, Z, aN int32
	var aO, aP, aa, aQ, ab, aR, aS, aT, ac, n, ad, aU, ae, aV, af, aW int32
	var aX, ag, aY, aZ, a0, a1, g, a2, ah, a3, ai, a4, aj, a5, ak, al int32
	var a6, h, i, a7, o, a8, am, a9, ba, bb, bc, bd, e, x, be, bf int32
	var bg, an, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, y int32
	var bu, ao, r int32
	var bv int64
	_, _, _, _, _ = bd, bi, bk, bo, bq
	ap = m.G0
	f = ap - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&536872960 == 0 {
		goto h
	}
	if s&2048 != 0 {
		goto l
	}
	z = s
m:
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	if A|base.B2i32(z&536870912 == 0) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10253(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[77]))
	B = au
o:
	if B == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if av&64 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = C - 48
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	D = aw - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C-44)))
	if ay&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac != 0 {
		goto t
	}
u:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aY&8 != 0 {
		goto v
	}
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a1 == 0 {
		h = l0
		i = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai == 26 {
		goto y
	}
	ak = g
	al = ai
z:
	if al&-1008 != 0 {
		h = l0
		i = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = l0
	i = l1
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a7&32 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ba&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11381(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bc&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = c
e:
	bt = *(*int32)(unsafe.Add(a, _consts[77]))
	if bt != 0 {
		goto C
	}
	r = i + 28
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	if aa != 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ab = aQ
F:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if aS == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	goto s
l:
	m.StepsLeft = b - 1
	Fn10251(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(d)+4))
		z = as
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	B = A
	goto o
p:
	m.StepsLeft = b - 1
	Fn11809(m, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aD) < uint32(j) {
		goto I
	}
	if F&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + j*28
g:
	U = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(j) < uint32(U) {
		goto J
	}
K:
	w = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if w&1 != 0 {
		goto L
	}
	X = w
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	if Y == 6797 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 131072
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = Z
	i = aN
	goto b
I:
	if F&262144 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aE&1 == 0 {
		goto O
	}
P:
	G = t << 4
	aG = *(*int32)(unsafe.Add(a, uint32(q)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+60))
	H = aG + aH
	if k == H {
		goto Q
	}
	l = c + G
	K = 0
	L = k - t
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + (H-k)<<4
	O = 40
	P = l + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = Q
	R = 32
	bv = *(*int64)(unsafe.Add(a, uint32(l+R)))
	*(*int64)(unsafe.Add(a, uint32(N+R))) = bv
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	S = K | Q
	T = L + 1
	if T != 0 {
		l = l - 16
		K = S
		L = T
		goto R
	}
	if S&65280 == 0 {
		goto i
	}
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ | 524288
i:
	goto g
O:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + k*28
	goto P
Q:
	u = c + G + 41
	I = k - t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI != 0 {
		goto S
	}
	J = I + 1
	if J != 0 {
		u = u - 16
		I = J
		goto T
	}
	goto i
J:
	v = j<<4 + c + 56
	V = j - U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	W = V + 1
	if W != 0 {
		v = v + 16
		V = W
		goto U
	}
	goto K
L:
	aK = *(*int32)(unsafe.Add(a, _consts[95]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	X = aL
	goto M
N:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aM | 1
	goto f
E:
	ab = aa
	goto F
G:
	m.StepsLeft = b - 1
	Fn10283(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto H
t:
	n = c + 48
	ad = ac
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aU == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn12036(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	ag = ad - 1
	if ag != 0 {
		n = n + 16
		ad = ag
		goto V
	}
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn10291(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn12036(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = l0
	i = l1
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if a4&2 == 0 {
		h = l0
		i = l1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = a5
	goto z
A:
	m.StepsLeft = b - 1
	Fn11809(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
B:
	bd = 75658288
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[98])) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[103])) = bf
	*(*int32)(unsafe.Add(a, _consts[102])) = x
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = bg - e
	if an == 16384 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, _consts[104]))
	if 31 < uint32(bm) {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, _consts[105]))
	if an == bn {
		bo = 75659396
		bp = *(*int32)(unsafe.Add(a, _consts[106]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
		*(*int32)(unsafe.Add(a, _consts[106])) = e
		bq = 75659400
		br = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = br + 1
		goto e
	}
k:
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
W:
	bh = *(*int32)(unsafe.Add(a, _consts[107]))
	if 31 < uint32(bh) {
		goto k
	}
	bi = 75659404
	bj = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, _consts[108])) = e
	bk = 75659408
	bl = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = bl + 1
	goto e
C:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bu == 149 {
		r = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = y
	ao = 75658664
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	r = ao
	goto f
}
func Fn10807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, c, aa, l, F, G, av, aw, ax, ay, az, j, x, aA int32
	var aB, aC, aD, h, aE, aF, aG, aH, ab, H, aI, aJ, e, aK, aL, aM int32
	var aN, I, J, aO, K, aP, aQ, y, L, aR, aS, aT, z, aU, aV, aW int32
	var t, aX, ac, aY, aZ, n, a0, a1, a2, a3, a4, ad, a5, a6, a7, a8 int32
	var k, u, a9, ba, bb, bc, bd, o, g, ae, be, bf, p, bg, bh, i int32
	var N, O, bi, A, af, v, bj, P, Q, ag, ah, q, B, bk, bl, ai int32
	var r, bm, bn, bo, bp, bq, f, aj, br, bs, R, S, bt, ak, T, al int32
	var C, D, bu, am, bv, bw, an, U, ao, V, W, bx, by, s, bz, bA int32
	var bB, ap, bC, aq, bD, ar, as, E, bE, bF, X, bG, Y, bH, bI, Z int32
	var w int32
	var bJ int64
	_, _ = aB, br
	at = m.G0
	d = at - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + au
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aa - 7 {
	case 0:
		k = l0
		goto k
	default:
		j = l0
		x = aa
	case 3:
		goto w
	}
x:
	switch x - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if uint32(x) <= 2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10464(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto B
	}
	p = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bg - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	m.StepsLeft = b - 1
	bn = Fn10270(m, g, p, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	switch bn - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a9) < 2 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn11466(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bc&64 != 0 {
		o = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bd - 1
	o = k
	goto c
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if G == 7 {
		k = F
		goto k
	}
	if 2 < uint32(G) {
		j = F
		x = G
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aw = Fn10271(m, l)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
J:
	m.StepsLeft = b - 1
	ay = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
		o = F
		goto c
	}
a:
	m.StepsLeft = b
	return
z:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	if l1 == 0 {
		goto l
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10267(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 75657976
m:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	m.StepsLeft = b - 1
	e = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 2, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 75657976 {
		goto K
	}
	if e == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU != 1 {
		t = e
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = bJ
	m.StepsLeft = b - 1
	Fn9571(m, z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = e
g:
	if t == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
h:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11809(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aB = Fn11355(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10250(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn10473(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto N
l:
	if l2 != 1 {
		H = l1
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH == 1 {
		goto O
	}
	ab = 0
P:
	H = l1 + ab
	goto m
O:
	ab = 16
	goto P
K:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8467500, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if I == 0 {
		goto n
	}
	if e == c {
		y = e
		L = I
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if K&65280 == 0 {
		y = c
		L = K
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = c
	L = aQ
o:
	if L&255 == 8 {
		t = y
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8467500, d+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = y
	goto g
A:
	if x == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	n = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if a1 != 2 {
		o = j
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
	m.StepsLeft = b - 1
	Fn10256(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		o = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn11500(m, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l1 == 0 {
		goto p
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a6 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10267(m, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
Q:
	m.StepsLeft = b - 1
	Fn10268(m, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto b
B:
	m.StepsLeft = b - 1
	ae = Fn11486(m, g, 75657976)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		w = ae
		goto e
	}
	m.StepsLeft = b - 1
	Fn10264(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
q:
	if Z != 0 {
		w = Z
		goto e
	}
	goto I
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bz&4 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = aq + (bD|s)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto U
	}
	E = as + aq
	bE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if s == bE {
		goto V
	}
r:
	ar = E + 12
	goto T
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj == 0 {
		goto W
	}
	R = aj
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(S+(bt|R)<<2)))
	if ak == -1 {
		goto s
	}
	T = ak + S
	al = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if al == f {
		V = T
		goto t
	}
	C = T
	D = al
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(bu != R) != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != bv {
		goto u
	}
	m.StepsLeft = b - 1
	bw = Fn26274(m, D+16, f+16, am)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		V = C
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if an == -1 {
		goto s
	}
	U = an + S
	ao = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if ao != f {
		C = U
		D = ao
		goto Y
	}
	V = U
t:
	W = V
Z:
	if W != 0 {
		w = W
		goto e
	}
	m.StepsLeft = b - 1
	bx = Fn10259(m, g, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
	goto q
F:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bm + 8
	goto C
E:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < N {
		f = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N <= 47 {
		goto aa
	}
ab:
	A = i + 16
	af = d + 44
	v = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	P = base.B2i32(bj == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(A+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	ag = O - P
	ah = 10
	if base.B2i32(ah < ag)|base.B2i32(ag == ah)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	B = P + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	if O == B {
		goto ad
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	ai = (bl - 48) & 255
	if 9 < uint32(ai) {
		r = v
		goto d
	}
	q = q*10 + ai
	B = B + 1
	goto ac
D:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bh
	goto i
aa:
	if N != 45 {
		f = i
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bi-58)&255) < 246 {
		f = i
		goto f
	}
	goto ab
ae:
	if r != 0 {
		goto i
	}
	f = i
	goto f
d:
	goto ae
ad:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 45 {
		goto af
	}
	if q < 0 {
		r = v
		goto d
	}
ag:
	r = 1
	goto d
af:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0 - q
	goto ag
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bq
	goto i
H:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bp
	goto f
W:
	m.StepsLeft = b - 1
	br = Fn11997(m, f)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = bs
	goto X
s:
	W = 0
	goto Z
j:
	m.StepsLeft = b - 1
	bH = Fn10257(m, g, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = bH
	goto q
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bA) <= uint32(s) {
		Y = s
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = bB + s<<4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bC == 0 {
		Y = s
		goto j
	}
	w = ap
	goto e
ah:
	if X != 0 {
		w = X
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = bG
	goto j
v:
	goto ah
U:
	X = 0
	goto v
V:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bF == 0 {
		X = E
		goto v
	}
	goto r
	goto r
}
func Fn12220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b6, e, aH, i, aI, aJ, aK, aL, S, aM, aN, aO, T, aP, aQ int32
	var aR, aS, aT, A, U, aU, aV, V, aW, aX, aY, W, aZ, a0, X, a1 int32
	var Y, Z, aa, B, ab, a2, a3, ac, a4, a5, a6, ad, a7, a8, ae, a9 int32
	var af, ag, r, ah, ai, ba, C, s, bb, bc, bd, b7, aj, be, ak, bf int32
	var al, bg, f, b8, bh, b9, ca, cb, am, an, cc, ao, ap, cd, bi, bj int32
	var t, aq, bk, ar, as, u, ce, cf, cg, ch, ci, j, at, cj, g, ck int32
	var au, bl, v, bm, cl, bn, bo, D, cm, bp, bq, k, br, bs, av, cn int32
	var bt, bu, E, co, F, cp, bv, cq, bw, bx, cr, cs, ct, G, by, aw int32
	var cu, ax, bz, bA, w, bB, bC, c, bD, bE, H, bF, I, cv, bG, bH int32
	var ay, bI, bJ, cw, bK, cx, J, az, cy, bL, K, bM, L, cz, bN, bO int32
	var aA, bP, bQ, cA, bR, cB, x, cC, bS, N, bT, O, cD, bU, bV, aB int32
	var bW, bX, cE, bY, cF, cG, aC, cH, h, cI, aD, cJ, aE, cK, P, cL int32
	var cM, cN, l, cO, aF, cP, Q, cQ, cR, cS, cT, cU, n, o, p, cV int32
	var y, cW, bZ, b0, b1, q, cX, b2, aG, R, cY, b3, b4, b5, cZ, d int32
	var c0, c1, c2, c3 int64
	z = 0
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	if l0 == z {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e + 16
	aI = base.I32_rotl(aH, int32(15))
	aJ = aH ^ 15104
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK == 0 {
		goto s
	}
	aL = aJ
	S = 0
	aM = aI
	aN = aK
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = S + 1
	T = (aL + aN) * 9
	aP = base.I32_rotl(T+aM, int32(7)) * 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+(l1+1)))))
	if aQ != 0 {
		aL = T
		S = aO
		aM = aP
		aN = aQ
		goto t
	}
	aR = T
	aS = aO
	aT = aP
u:
	if i != 0 {
		goto v
	}
w:
	A = aR * 9
	U = base.I32_rotl(aT+A, int32(7)) * 5
	if l2 == 0 {
		Z = A
		aa = U
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aU == 0 {
		goto x
	}
	aV = A
	V = 0
	aW = U
	aX = aU
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = V + 1
	W = (aV + aX) * 9
	aZ = base.I32_rotl(W+aW, int32(7)) * 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+(l2+1)))))
	if a0 != 0 {
		aV = W
		V = aY
		aW = aZ
		aX = a0
		goto y
	}
	X = W
	a1 = aY
	Y = aZ
z:
	if i == 0 {
		Z = X
		aa = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	Z = X
	aa = Y
f:
	B = Z * 9
	ab = base.I32_rotl(aa+B, int32(7)) * 5
	if l3 == 0 {
		ag = B
		r = ab
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto A
	}
	a3 = B
	ac = 0
	a4 = ab
	a5 = a2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ac + 1
	ad = (a3 + a5) * 9
	a7 = base.I32_rotl(ad+a4, int32(7)) * 5
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(l3+1)))))
	if a8 != 0 {
		a3 = ad
		ac = a6
		a4 = a7
		a5 = a8
		goto B
	}
	ae = ad
	a9 = a6
	af = a7
C:
	if i == 0 {
		ag = ae
		r = af
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a9
	ag = ae
	r = af
g:
	ah = ag ^ r + base.I32_rotl(r, int32(14))
	ai = ah ^ r + base.I32_rotl(ah, int32(26))
	ba = ai ^ ah + base.I32_rotl(ai, int32(5))
	C = ba ^ ai + base.I32_rotl(ba, int32(24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto D
	}
	j = 8
E:
	at = j * 20
	cj = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	g = m.T0[cj].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if g == 0 {
		goto F
	}
	if at != 0 {
		goto G
	}
H:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		goto I
	}
	bl = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = v + au*bl
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if cl == 0 {
		goto J
	}
	bn = v
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn + 20
	if uint32(bo) < uint32(bm) {
		goto L
	}
	D = v
M:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if cm != 0 {
		bn = D
		goto K
	}
	bp = D
N:
	bq = j - 1
	k = bp
	br = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs != 0 {
		goto P
	}
Q:
	bv = k + 20
	if uint32(bm) <= uint32(bv) {
		goto R
	}
	bw = bv
S:
	bx = br + 1
	if bx != au {
		k = bw
		br = bx
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, cr)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	G = bq
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	by = G & C
	aw = g + by*20
	cu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cu == 0 {
		c = aw
		goto e
	}
	ax = 0
	bz = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = by + 1 + ax
	if bA&G != 0 {
		goto V
	}
	w = g
W:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB == 0 {
		c = w
		goto e
	}
	bC = ax + 1
	if uint32(bC) <= uint32((bA-bB)&G) {
		ax = bC
		bz = w
		goto U
	}
	c = w
e:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bD != 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = cG + 1
	cH = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	h = m.T0[cH].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if h == 0 {
		goto Y
	}
	if aC != 0 {
		goto Z
	}
aa:
	aD = 0
	if l2 == aD {
		l = aD
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = cJ + 1
	cK = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	P = m.T0[cK].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	if P == 0 {
		goto ab
	}
	if aE == 0 {
		l = P
		goto h
	}
	base.MemoryCopy(m, P, l2, aE)
	l = P
h:
	if l3 == 0 {
		n = aD
		o = h
		p = l
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = cO + 1
	cP = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	Q = m.T0[cP].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if Q == 0 {
		goto ac
	}
	if aF == 0 {
		n = Q
		o = h
		p = l
		goto d
	}
	base.MemoryCopy(m, Q, l3, aF)
	n = Q
	o = h
	p = l
d:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = y + cW*20
	b0 = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + 20
	if uint32(b1) < uint32(bZ) {
		goto ae
	}
	q = y
af:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if cX != 0 {
		b0 = q
		goto ad
	}
	if uint32(q) < uint32(c) {
		goto ag
	}
	b3 = q
ah:
	b4 = b3 - c
	if b4 == 0 {
		goto i
	}
	base.MemoryCopy(m, c+20, c, b4)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = C | -2147483648
	b5 = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ + b5
	d = b5
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
q:
	d = -1
	goto a
r:
	d = -1
	goto a
s:
	aR = aJ
	aS = 0
	aT = aI
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	goto w
x:
	X = A
	a1 = 0
	Y = U
	goto z
A:
	ae = B
	a9 = 0
	af = ab
	goto C
D:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	bc = e + 12
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = b7 - 1
	be = aj & C
	ak = bd + be*20
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bf == bb {
		goto ai
	}
	al = 0
	bg = bf
	f = ak
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != C|-2147483648 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(b8 == 0)|base.B2i32(bh != l1) != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b9 != l2 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ca == l3 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	cb = Fn26280(m, bh, l1)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(l2 == am)|base.B2i32(an == am) == am {
		goto ak
	}
	if l2|an != 0 {
		goto c
	}
al:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l3 == ao)|base.B2i32(ap == ao) == ao {
		goto am
	}
	if l3|ap != 0 {
		goto c
	}
k:
	ar = f
	as = 1
l:
	*(*int32)(unsafe.Add(a, uint32(bc))) = as
	u = ar
an:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ce != 0 {
		goto ao
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ci+1) <= uint32(int32(uint32(s)>>3)*7) {
		c = u
		goto e
	}
	if base.B2i32(s < 0)|base.B2i32(107374182 < uint32(s)) != 0 {
		d = -1
		goto a
	}
	j = s << 1
	goto E
ai:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	u = ak
	goto an
c:
	bi = 0
	bj = al + (be + 1)
	if bj&aj != 0 {
		goto ap
	}
	t = bd
aq:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if aq == 0 {
		ar = t
		as = bi
		goto l
	}
	bk = al + 1
	if uint32(bk) <= uint32((bj-aq)&aj) {
		al = bk
		bg = aq
		f = t
		goto aj
	}
	ar = t
	as = bi
	goto l
ak:
	m.StepsLeft = b - 1
	cc = Fn26280(m, an, l2)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto al
	}
	goto c
am:
	m.StepsLeft = b - 1
	cd = Fn26280(m, ap, l3)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		goto c
	}
	goto k
ap:
	t = f + 20
	goto aq
ao:
	if l6 == 0 {
		d = z
		goto a
	}
	if l5 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l4
	d = z
	goto a
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, cf, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch == 0 {
		goto as
	}
b:
	m.StepsLeft = b
	return 0
F:
	d = -1
	goto a
G:
	base.MemoryFill(m, g, int32(0), at)
	goto H
I:
	G = j - 1
	goto T
J:
	bp = v
	goto N
L:
	D = bo
	goto M
P:
	av = g + bq&bs*20
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if cn != 0 {
		goto at
	}
	F = av
au:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cp
	c0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(F))) = c1
	goto Q
at:
	bt = av
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt + 20
	if uint32(bu) < uint32(j*bl+g) {
		goto aw
	}
	E = g
ax:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if co != 0 {
		bt = E
		goto av
	}
	F = E
	goto au
aw:
	E = bu
	goto ax
R:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = cq
	goto S
V:
	w = bz + 20
	goto W
X:
	bE = -1
	if l1 == 0 {
		ay = bE
		goto m
	}
	H = bD
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		ay = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bF != 0 {
		goto az
	}
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bH != 0 {
		H = bH
		goto ay
	}
	ay = 0
m:
	bI = ay
aB:
	if bI != 0 {
		goto aC
	}
	bJ = -1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bK = Fn12159(m, cw, l1, bJ)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if bK == 0 {
		d = bJ
		goto a
	}
	J = bK
aD:
	az = 0
	if l2 == az {
		x = az
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = -1
	if l2 == 0 {
		aA = bL
		goto o
	}
	K = cy
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		aA = bL
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bM != 0 {
		goto aF
	}
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bO != 0 {
		K = bO
		goto aE
	}
	aA = 0
o:
	bP = aA
aH:
	if bP != 0 {
		goto aI
	}
	bQ = -1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bR = Fn12159(m, cA, l2, bQ)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if bR == 0 {
		d = bQ
		goto a
	}
	x = bR
n:
	if l3 == 0 {
		n = az
		o = J
		p = x
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = -1
	if l3 == 0 {
		aB = bS
		goto p
	}
	N = cC
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		aB = bS
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bT != 0 {
		goto aK
	}
aL:
	bV = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bV != 0 {
		N = bV
		goto aJ
	}
	aB = 0
p:
	bW = aB
aM:
	if bW != 0 {
		goto aN
	}
	bX = -1
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bY = Fn12159(m, cE, l3, bX)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if bY != 0 {
		n = bY
		o = J
		p = x
		goto d
	}
	d = bX
	goto a
az:
	I = bF
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(I+20) {
		goto aP
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if !(uint32(cv) < uint32(l1)) {
		bI = 1
		goto aB
	}
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != 0 {
		I = bG
		goto aO
	}
	goto aA
aC:
	J = l1
	goto aD
aF:
	L = bM
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) < uint32(L+20) {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if !(uint32(cz) < uint32(l2)) {
		bP = 1
		goto aH
	}
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if bN != 0 {
		L = bN
		goto aQ
	}
	goto aG
aI:
	x = l2
	goto n
aK:
	O = bT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) < uint32(O+20) {
		goto aT
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(uint32(cD) < uint32(l3)) {
		bW = 1
		goto aM
	}
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if bU != 0 {
		O = bU
		goto aS
	}
	goto aL
aN:
	n = l3
	o = J
	p = x
	goto d
Y:
	d = -1
	goto a
Z:
	base.MemoryCopy(m, h, l1, aC)
	goto aa
ab:
	cM = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	d = -1
	goto a
ac:
	cR = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[cT].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	d = -1
	goto a
ae:
	q = b1
	goto af
ag:
	b2 = q - y
	if b2 != 0 {
		goto aU
	}
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = bZ - 20
	cY = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cY
	c2 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = c3
	b3 = R
	goto ah
aU:
	base.MemoryCopy(m, y+20, y, b2)
	goto aV
}
func Fn12927(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, f, l, c, g, n, o, p, q, r, s int32
	var t, u int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12416(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if e != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if k == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12929(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if c != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn12154(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn12928(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto k
	}
d:
	p = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	n = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12928(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ai, r, aj, s, ak, g, t, al, u, am, an, ao, ap, aq, v int32
	var ar, as, w, at, au, x, av, y, h, z, aw, A, B, ax, ay, az int32
	var C, aA, aB, D, aC, aD, E, e, F, G, aE, aF, H, aG, aH, aI int32
	var I, f, J, K, aJ, aK, L, aL, aM, aN, N, i, O, aO, aP, aQ int32
	var P, Q, j, R, aR, c, aS, S, aT, aU, T, aV, aW, aX, U, aY int32
	var aZ, V, a0, W, a1, a2, X, k, Y, a3, a4, a5, a6, Z, a7, a8 int32
	var a9, ba, aa, bb, ab, l, ac, ad, n, bc, bd, be, ae, bf, bg, o int32
	var bh, bi, p, af, bj, bk, bl, bm, ag, bn, ah, bo, bp, bq, br int32
	var d int64
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if s != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if x != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if E != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if I != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N != 0 {
		goto t
	}
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aQ != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aa != 0 {
		goto x
	}
y:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if p != 0 {
		goto z
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ag != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah != 0 {
		goto D
	}
b:
	bq = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn13100(m, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn12927(m, r)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto k
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < ak {
		goto E
	}
	w = s
F:
	at = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
E:
	g = 0
	t = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(al+g)))
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = t + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v < ar {
		g = g + 4
		t = v
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = as
	goto F
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < av {
		goto H
	}
	D = x
I:
	aC = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto o
H:
	y = 0
	h = y
	z = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	A = *(*int32)(unsafe.Add(a, uint32(aw+h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B != 0 {
		goto K
	}
L:
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = z + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if C < aA {
		h = h + 4
		z = C
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	D = aB
	goto I
K:
	m.StepsLeft = b - 1
	Fn13100(m, B)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto L
p:
	e = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != 0 {
		goto N
	}
O:
	H = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H != 0 {
		goto P
	}
Q:
	aH = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if F != 0 {
		e = F
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
N:
	aE = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn12722(m, H)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto Q
r:
	f = I
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != 0 {
		goto S
	}
T:
	L = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if L != 0 {
		goto U
	}
V:
	aM = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if J != 0 {
		f = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto s
S:
	aJ = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn12722(m, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto V
t:
	i = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if O != 0 {
		i = O
		goto W
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P != 0 {
		goto X
	}
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < a2 {
		goto Z
	}
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a9 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto w
X:
	if 0 < P {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto Y
ab:
	Q = 0
	j = Q
	R = Q
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c = *(*int32)(unsafe.Add(a, uint32(aR+j)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aS&1 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto ae
	}
af:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aX&2 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	W = R + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if W < a1 {
		j = j + 4
		R = W
		goto ad
	}
	goto ac
ae:
	aT = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn13100(m, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto ah
Z:
	X = 0
	k = X
	Y = X
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+k)))
	a5 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = Y + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Z < a7 {
		k = k + 4
		Y = Z
		goto ai
	}
	goto aa
x:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb <= 0 {
		o = aa
		goto e
	}
	ab = 0
	l = ab
	ac = ab
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = *(*int32)(unsafe.Add(a, uint32(ad+l)))
	if n == 0 {
		o = ad
		goto e
	}
	m.StepsLeft = b - 1
	Fn12930(m, l0, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = ac + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ae < bf {
		l = l + 4
		ac = ae
		goto aj
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = bg
e:
	bh = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto y
z:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if af != 0 {
		goto ak
	}
al:
	bl = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto A
ak:
	bj = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto al
B:
	m.StepsLeft = b - 1
	Fn12154(m, ag)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, d, ak, o, al, F, G, H, am, I, J, e, K, an, ao int32
	var ap, f, aq, p, ar, as, at, y, au, L, N, z, av, aw, q, ax int32
	var r, ay, az, aA, aB, O, aC, c, aD, s, aE, aF, aG, A, aH, t int32
	var aI, aJ, aK, P, Q, R, B, k, S, aL, g, aM, T, aN, U, aO int32
	var aP, V, aQ, aR, aS, aT, aU, h, W, aV, X, aW, aX, aY, aZ, a0 int32
	var a1, Y, Z, a2, u, a3, a4, aa, l, i, ab, a5, a6, a7, ac, a8 int32
	var v, a9, ad, ba, bb, bc, ae, bd, C, be, bf, bg, bh, bi, bj, D int32
	var bk, bl, bm, bn, af, n, j, ag, bo, bp, ah, bq, w, ai, br, bs int32
	var bt, x, bu int32
	E = 0
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l0 == E {
		goto b
	}
	if l1 != 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto l
	}
	F = 1
	G = o - F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != F {
		goto m
	}
	I = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	J = H + G<<2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if e == K {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ao - 1 {
	case 0, 8:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	C = Fn13184(m, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13181(m, bg, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	D = Fn13232(m, bj, C)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
t:
	bm = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if n == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bp - ag
	x = j
e:
	m.StepsLeft = b - 1
	Fn13180(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8476844
	m.StepsLeft = b - 1
	Fn13176(m, l0, 12, 9075588, d+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8544712
	m.StepsLeft = b - 1
	Fn13176(m, l0, 23, 9075588, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, uint32(H+o<<2-8)))
	I = am
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8761831
	m.StepsLeft = b - 1
	Fn13176(m, l0, 10, 9075588, d+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	ap = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	f = m.T0[ap].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+132))
	as = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	Fn12200(m, ar, 0, as, 12, p+136)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		u = f
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au <= 0 {
		u = f
		goto h
	}
	L = y
	N = f
	z = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(av+z<<2)))
	m.StepsLeft = b - 1
	q = Fn12455(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	ay = *(*int32)(unsafe.Add(a, uint32(r)+132))
	az = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn12200(m, ay, 0, az, 12, r+136)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = aB
x:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	c = Fn13232(m, aC, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn12200(m, aE, 0, aF, 12, s+136)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	A = Fn13189(m, N, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+132))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	Fn12200(m, aI, 0, aJ, 12, t+136)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	if c != 0 {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
B:
	Y = z + 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y < a2 {
		L = Z
		N = A
		z = Y
		goto v
	}
	u = A
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13181(m, a3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+200))
	if l == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a6 - ab
	m.StepsLeft = b - 1
	Fn13180(m, l0, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
w:
	O = r
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto z
C:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto E
	}
	X = P
F:
	aW = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto D
E:
	R = 0
	B = R
	k = Q
	S = R
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aL+B)))
	if g == 0 {
		h = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 18 {
		h = k
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 0 {
		h = k
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN == 18 {
		h = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U != 0 {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aU
c:
	W = S + 1
	if W < h {
		B = B + 4
		k = h
		S = W
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = aV
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
J:
	aQ = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto K
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
f:
	m.StepsLeft = b - 1
	ac = Fn13191(m, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ac == 0 {
		goto L
	}
	ae = ac
M:
	m.StepsLeft = b - 1
	Fn13180(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto N
	}
	ad = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)+132))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+128))
	m.StepsLeft = b - 1
	Fn12200(m, ba, ad, bb, 12, v+136)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = ad
	goto M
N:
	m.StepsLeft = b - 1
	Fn13180(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn13174(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn13174(m, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
d:
	m.StepsLeft = b - 1
	ah = Fn13191(m, D)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ah != 0 {
		x = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto O
	}
	ai = 0
	br = *(*int32)(unsafe.Add(a, uint32(w)+132))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.StepsLeft = b - 1
	Fn12200(m, br, ai, bs, 12, w+136)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	x = ai
	goto e
O:
	x = 0
	goto e
}
func Fn13372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ai, s, aj, ak, l, al, e, am, H, I, an, J, ao, ap, K int32
	var aq, ar, t, as, L, at, c, N, O, au, av, aw, ax, ay, az, P int32
	var Q, R, aA, aB, aC, aD, aE, aF, S, j, u, d, T, U, aG, aH int32
	var n, aI, g, aJ, V, v, w, o, aK, W, aL, aM, X, h, aN, aO int32
	var aP, x, Y, p, Z, k, aQ, f, aR, aa, aS, aT, y, ab, aU, z int32
	var A, aV, aW, aX, aY, B, C, aZ, a0, D, q, a1, a2, ac, ad, ae int32
	var r, E, a3, a4, F, G, a5, a6, a7, af, ag, a8, a9, ah, ba, bb int32
	var bc, bd int32
	_ = ba
	i = l2 + 1
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(ai) < uint32(i) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if s != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	l = Fn13331(m, l0, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = l
	e = l
l:
	m.StepsLeft = a - 1
	Fn13335(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	I = 768
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if an&32 != 0 {
		goto m
	}
	J = base.B2i32(H&2048 == 0)
n:
	if J == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	ap = Fn13883(m, ao, e, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = ap
d:
	K = 0
	m.StepsLeft = a - 1
	aq = Fn13342(m, l0, K, K)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	t = l2 + e
	as = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(as)
	m.StepsLeft = a - 1
	L = Fn26287(m, e)
	b = m.M
	a = m.StepsLeft
	if l2-L <= 12 {
		goto p
	}
	c = L + e
	N = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	O = N & 255
	if N < 0 {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = ax | (ay<<16 | O<<24 | az<<8)
r:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(c)+5)))
	R = Q & 255
	if Q < 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = aD | (aE<<16 | R<<24 | aF<<8)
t:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	u = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = 3
	U = 1
	if base.B2i32(base.B2i32(j == u)&base.B2i32(d != 2)|base.B2i32(d != T)&base.B2i32(uint32((j-U)&255) <= uint32(U)) == u)&(base.B2i32(d == 4)|base.B2i32(j != T)) == u {
		goto u
	}
	if 4 <= uint32(j) {
		goto v
	}
w:
	n = c + 11
	m.StepsLeft = a - 1
	aI = Fn26287(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn13333(m, l0, d<<2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	if d != 0 {
		goto y
	}
z:
	h = 0
	if base.B2i32(g == h)&base.B2i32(d != h)|(base.B2i32(l0 == h)|base.B2i32(l1 == h)|(base.B2i32(e == h)|base.B2i32(n == h))) == h {
		goto A
	}
B:
	m.StepsLeft = a - 1
	Fn13328(m, l0, g)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = 3
C:
	m.StepsLeft = a
	return ah
x:
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8395940)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	ba = Fn13342(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8395940)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(i) <= uint32(aj) {
		e = s
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn13328(m, l0, s)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, l, int32(0), i)
	goto k
m:
	J = base.B2i32(H&I != I)
	goto n
o:
	ah = 0
	goto C
p:
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8767858)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
q:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = 0 - (au*2147418112-(av|(aw<<8|O<<24)))&2147483647
	goto r
s:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = 0 - (aA*2147418112-(aB|(aC<<8|R<<24)))&2147483647
	goto t
u:
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8439952)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8704170)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
y:
	V = aI + c + 11
	v = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = V + 1
	*(*int32)(unsafe.Add(b, uint32(g+v<<2))) = w
	if uint32(w) <= uint32(t) {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn13328(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13323(m, l0, 8831495)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
G:
	X = v + 1
	if X != d {
		V = o
		v = X
		goto D
	}
	goto z
E:
	o = w
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aK == 0 {
		goto G
	}
	W = o + 1
	if uint32(W) <= uint32(t) {
		o = W
		goto H
	}
	goto F
A:
	m.StepsLeft = a - 1
	aN = Fn26287(m, e)
	b = m.M
	a = m.StepsLeft
	if 4 <= uint32(j) {
		goto I
	}
	if uint32(d) <= 255 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn13324(m, l0, 8439976)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	goto B
I:
	m.StepsLeft = a - 1
	Fn13324(m, l0, 8704197)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	z = aN + 1
	m.StepsLeft = a - 1
	A = Fn13333(m, l0, z)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+176)) = A
	if A == 0 {
		goto K
	}
	if z != 0 {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(b, uint32(l1)+197)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(l1)+196)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(l1)+184)) = S
	*(*int32)(unsafe.Add(b, uint32(l1)+180)) = P
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = aX | 128
	m.StepsLeft = a - 1
	aY = Fn26287(m, n)
	b = m.M
	a = m.StepsLeft
	B = aY + 1
	m.StepsLeft = a - 1
	C = Fn13333(m, l0, B)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+188)) = C
	if C == 0 {
		goto N
	}
	if B != 0 {
		goto O
	}
P:
	D = d<<2 + 4
	m.StepsLeft = a - 1
	q = Fn13333(m, l0, D)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+192)) = q
	if q == 0 {
		goto Q
	}
	if D != 0 {
		goto R
	}
S:
	if d != 0 {
		goto T
	}
U:
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = a8 | 1024
	goto b
V:
	x = g
	Y = d
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(x)))
	if p == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Z = Fn26287(m, p)
	b = m.M
	a = m.StepsLeft
	k = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = k
	m.StepsLeft = a - 1
	aR = Fn13305(m, p, Z, f+12, f+8)
	b = m.M
	a = m.StepsLeft
	if aR == k {
		y = k
		goto g
	}
	aa = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if Z != aa {
		goto X
	}
Y:
	aT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	y = aT
g:
	m.G0 = f + 16
	if y == 0 {
		goto f
	}
	ab = Y - 1
	if ab != 0 {
		x = x + 4
		Y = ab
		goto W
	}
	goto e
J:
	if d == 0 {
		goto e
	}
	goto V
Z:
	m.StepsLeft = a - 1
	Fn13324(m, l0, 8552244)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	goto Z
X:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(p+aa))))
	if aS != 0 {
		y = k
		goto g
	}
	goto Y
K:
	m.StepsLeft = a - 1
	Fn13324(m, l0, 8693366)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
L:
	base.MemoryCopy(m, A, e, z)
	goto M
N:
	m.StepsLeft = a - 1
	Fn13315(m, l0, 8479732)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
O:
	base.MemoryCopy(m, C, n, B)
	goto P
Q:
	m.StepsLeft = a - 1
	Fn13315(m, l0, 8500143)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
R:
	base.MemoryFill(m, q, int32(0), D)
	goto S
T:
	ac = 1
	if d <= ac {
		goto aa
	}
	ad = d
ab:
	ae = ad
	r = g
	E = q
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	a4 = Fn26287(m, a3)
	b = m.M
	a = m.StepsLeft
	F = a4 + 1
	m.StepsLeft = a - 1
	G = Fn13333(m, l0, F)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(E))) = G
	if G == 0 {
		goto ad
	}
	if F != 0 {
		goto ae
	}
af:
	af = 4
	ag = ae - 1
	if ag != 0 {
		ae = ag
		r = r + af
		E = E + af
		goto ac
	}
	goto U
aa:
	ad = ac
	goto ab
ad:
	m.StepsLeft = a - 1
	Fn13315(m, l0, 8552205)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
ae:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	base.MemoryCopy(m, G, a7, F)
	goto af
}
func Fn13614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, az, J, aA, h, K, aB, aC, L, n, N, aD, O, aE, j int32
	var o, aF, aG, P, Q, R, aH, aI, S, aJ, i, T, aK, aL, U, p int32
	var c, aM, aN, aO, aP, V, q, k, W, aQ, r, aR, s, aS, t, aT int32
	var u, aU, v, aV, w, aW, x, aX, aY, X, aZ, a0, a1, y, z, a2 int32
	var a3, a4, l, a5, a6, a7, g, a8, a9, A, Y, ba, Z, B, aa, ab int32
	var bb, bc, ac, ad, bd, ae, be, bf, bg, bh, C int32
	var bi, bj, af, D, ag, ah, ai, aj, ak, E, F, f, bk, al, am, bl int64
	var bm, an, ao, G, bn, bo, bp, bq, ap, H, aq, ar, as, at, au, I int64
	var av, aw, ax, br, d int64
	_, _ = a8, a9
	ay = m.G0
	e = ay - 80
	m.G0 = e
	switch l4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	case 14:
		goto m
	case 22:
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn13562(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	d = br
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
o:
	C = l1 + 32
	if C != 0 {
		goto p
	}
q:
	d = F
	goto a
l:
	ax = 0
	if l1 == 0 {
		d = ax
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn26287(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto r
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn26301(m, bd)
	a = m.M
	b = m.StepsLeft
	ae = l1 + 32
	be = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	Fn26301(m, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn13611(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26301(m, l1)
	a = m.M
	b = m.StepsLeft
	d = ax
	goto a
k:
	ab = l1 + 32
	if 8 <= uint64(l3) {
		goto t
	}
	aw = -1
u:
	d = aw
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = -4294967276
	Y = 16
	*(*int64)(unsafe.Add(a, uint32(e+Y))) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	ba = m.G0
	Z = ba - Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e
	B = e
	I = int64(1) << (uint(base.I64_extend_i32_u(int32(22))) % 64)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = B + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	av = int64(*(*int32)(unsafe.Add(a, uint32(B))))
	if 0 <= av {
		B = aa
		I = I | int64(1)<<(uint(av)%64)
		goto v
	}
	d = I
	goto a
j:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(a7)
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap | 128
	H = 0
	if ap&8 == H {
		d = H
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	a8 = base.B2i32(g == 258)
	if g == 258 {
		goto w
	}
	ar = 28
x:
	a9 = base.B2i32(g == 257)
	if g == 257 {
		goto y
	}
	as = ar
z:
	if uint64(aq) < uint64(as) {
		goto A
	}
	if g == 258 {
		goto B
	}
	at = -28
C:
	if g == 257 {
		goto D
	}
	au = at
E:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = au + aq
	d = H
	goto a
i:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == bp {
		goto F
	}
G:
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	d = 0 - bq
	goto a
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ak = ai - aj
	if uint64(l3) < uint64(ak) {
		goto H
	}
	E = ak
I:
	if E == 0 {
		goto J
	}
	F = -1
	m.StepsLeft = b - 1
	f = Fn13570(m, l0, l2, E)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if f < 0 {
		goto K
	}
	if f == 0 {
		goto L
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bk + f
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn16529(m, aN, l2, base.I32_wrap_i64(f))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 1 {
		l = 0
		goto d
	}
	if f == 0 {
		l = 1
		goto d
	}
	V = c + 24
	q = c + 8
	k = l2
	al = f
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if W == 16 {
		goto N
	}
	y = W
O:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y + z
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+V))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a4)
	am = al - 1
	if am != 0 {
		k = k + z
		al = am
		goto M
	}
	l = z
d:
	if l == 0 {
		goto o
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	an = bl
	ao = bm
	G = f
P:
	if an == ao {
		goto Q
	}
R:
	if G != 0 {
		d = G
		goto a
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	d = 0 - bn
	goto a
g:
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+28)) = uint16(az)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if J == 258 {
		goto S
	}
	af = 18
T:
	if J == 257 {
		goto U
	}
	D = af
V:
	m.StepsLeft = b - 1
	ag = Fn13570(m, l0, e+48, D)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if ag < 0 {
		goto W
	}
	if D != ag {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aD = Fn26287(m, N)
	a = m.M
	b = m.StepsLeft
	O = e + 48
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	j = l1 + 32
	m.StepsLeft = b - 1
	o = Fn13610(m, N, base.I64_extend_i32_u(aD), O, aE, e+46, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	if o != 0 {
		goto Y
	}
Z:
	d = -1
	goto a
n:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I64_extend_i32_u(base.B2i32(bi == bj))
	goto a
S:
	af = 14
	goto T
U:
	D = 10
	goto V
b:
	m.StepsLeft = b
	return 0
W:
	h = l1 + 32
	if l0 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	K = Fn13543(m, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aC
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
e:
	d = -1
	goto a
aa:
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	L = 0
	goto ab
X:
	n = l1 + 32
	if n != 0 {
		goto ac
	}
ad:
	d = -1
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 17
	goto ad
ae:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ah
	d = ah
	goto a
Y:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+46)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if P == 258 {
		goto af
	}
	Q = 16
ag:
	if P == 257 {
		goto ah
	}
	R = Q
ai:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(O+R))))
	if aG == aH {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn13611(m, o)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = S
	if j != 0 {
		goto aj
	}
ak:
	goto Z
af:
	Q = 12
	goto ag
ah:
	R = 8
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j))) = 27
	goto ak
H:
	E = l3
	goto I
J:
	an = ai
	ao = aj
	G = 0
	goto P
K:
	i = l1 + 32
	if l0 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	T = Fn13543(m, l0)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aL
am:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
f:
	d = F
	goto a
al:
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	U = 0
	goto am
L:
	p = l1 + 32
	if p != 0 {
		goto an
	}
ao:
	d = F
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 17
	goto ao
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	if r&255 == r {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	s = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(s)
	if s&255 == s {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	t = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(t)
	if t&255 == t {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	u = aT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(u)
	if u&255 == u {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	v = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	if v&255 == v {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	w = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(w)
	if w&255 == w {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	x = aW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(x)
	if x&255 == x {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aY = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aY)
c:
	X = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a0 = Fn13607(m, aZ, q, V)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		l = X
		goto d
	}
	y = X
	goto O
Q:
	m.StepsLeft = b - 1
	Fn13615(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto R
F:
	m.StepsLeft = b - 1
	Fn13615(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto G
w:
	ar = 24
	goto x
y:
	as = 20
	goto z
A:
	A = l1 + 32
	if A != 0 {
		goto ap
	}
aq:
	d = -1
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = 33
	goto aq
B:
	at = -24
	goto C
D:
	au = -20
	goto E
t:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bc
	aw = 8
	goto u
r:
	base.MemoryFill(m, ac, int32(0), ad)
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 20
	goto q
}
func Fn13907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var D, aG, aH, i, aI, E, j, k, F, l, aJ, G, n, H, I, J int32
	var aK, K, aL, aM, L, N, aN, O, o, P, p, aO, Q, q, r, R int32
	var S, aP, T, aQ, aR, U, V, W, f, b, aS, s, t, X, Y, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, u, g, ag, v, ah, ai, w int32
	var aj, x, ak, y, al, am, aW, an, aX, aY, ao, ap, aq, z, c, aZ int32
	var A, B, ar, as, at, a0, au, a1, a2, av, aw, a3, a4, e, ax, ay int32
	var a5, h, C, a6, az, aA, aB, aC, a7, aD, a8, a9, aE, aF, ba int32
	D = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if aG == D {
		goto b
	}
	i = D
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	E = aI + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if k == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))))
	o = O << 2
	P = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	r = int32(int64(aO) | int64(Q<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	f = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = b
	if 236 <= uint32((O-28)&255) {
		goto g
	}
	g = b
	ag = f
h:
	v = k - 1
	if uint32(k) < 257 {
		goto i
	}
	ah = int32(uint32(v)>>7) + 24992528
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	w = ai << 2
	aj = l2 + w
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	y = int32(int64(ag) | int64(ak<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(y)
	if 16-x < g {
		goto k
	}
	z = y
	c = g + x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	A = v - aZ
	B = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	if 16-B < c {
		goto n
	}
	a4 = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(a4)
	e = c + B
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = e
	ax = e
m:
	ay = i + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if uint32(ay) < uint32(a5) {
		i = ay
		goto c
	}
	h = ax
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(aA)
	if 16-C < h {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = C + h
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	h = aH
	goto o
d:
	F = l1 + j<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	H = int32(int64(aJ) | int64(G<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(H)
	if !(16-l < n) {
		e = l + n
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + J
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(I+aK))) = uint8(H)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + J
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(K+aL))) = uint8(aM)
	L = 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	aN = int32(uint32(G) >> (uint(L-N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(aN)
	e = l + N - L
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(R+aP))) = uint8(r)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + S
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(T+aQ))) = uint8(aR)
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	W = int32(uint32(Q) >> (uint(U-V) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(W)
	f = W
	b = p + V - U
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	s = j - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	if 16-t < b {
		goto q
	}
	ae = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(ae)
	af = ae
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = u
	g = u
	ag = af
	goto h
q:
	X = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+aT))) = uint8(X)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + Z
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+aU))) = uint8(aV)
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	ad = int32(uint32(s&65535) >> (uint(ab-ac) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(ad)
	af = ad
	u = ac + t - ab
	goto r
i:
	ah = v + 24992272
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+aW))) = uint8(y)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(aq)
	z = aq
	c = ap + x - ao
	goto l
n:
	ar = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	a3 = int32(uint32(A&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(a3)
	e = aw + B - av
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+a7))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = aF + C - aE
	m.StepsLeft = d
	return
}
func Fn14129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, i, e, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, j, ar, d, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, f, aX int32
	var g, aY, h, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	_, _, _, _, _, _, _, _, _, _ = x, z, P, R, aD, aF, aR, aT, a4, a6
	switch l1 + 16 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3, 9:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	case 7:
		goto y
	case 8:
		goto z
	}
b:
	m.StepsLeft = b
	return
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[121]))
	if a0 != 0 {
		goto A
	}
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn13926(m, h, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = l2
	m.StepsLeft = b
	return
e:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = l2
	m.StepsLeft = b
	return
s:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d != 0 {
		goto C
	}
D:
	if l0 == 0 {
		goto j
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aJ) <= uint32(l2) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aK) <= uint32(l2) {
		f = l0
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l2) < uint32(aL) {
		goto k
	}
	g = l0
	goto d
t:
	if l2 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = aq - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13923(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
w:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if an != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14021(m, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b
	return
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if ak == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn14267(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if af&16 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(ag) <= uint32(l2) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ah) <= uint32(l2) {
		f = l0
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l2) < uint32(ai) {
		goto l
	}
	g = l0
	goto d
y:
	if l2 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = aa - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(ab) <= uint32(l2) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ac) <= uint32(l2) {
		f = e
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(l2) < uint32(ad) {
		goto m
	}
	g = e
	goto d
v:
	if l2 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(V) <= uint32(l2) {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(W) <= uint32(l2) {
		f = l0
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l2) < uint32(X) {
		goto n
	}
	g = l0
	goto d
u:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&16 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(l) <= uint32(c) {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(c) {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(p) {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(D) <= uint32(l2) {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(E) <= uint32(l2) {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l2) < uint32(G) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
i:
	m.StepsLeft = b
	return
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if r != 0 {
		goto H
	}
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	if t != 0 {
		goto I
	}
J:
	B = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
F:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto f
H:
	m.StepsLeft = b - 1
	Fn13926(m, l0, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
I:
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 75669840
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = y - v
	z = 75669876
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = A - 1
	goto J
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if I != 0 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	if K != 0 {
		goto L
	}
M:
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
G:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l2
	goto i
K:
	m.StepsLeft = b - 1
	Fn13926(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
L:
	L = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 75669840
	Q = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = Q - N
	R = 75669876
	S = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = S - 1
	goto M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if Y != 0 {
		h = l0
		goto c
	}
	goto g
m:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if ae != 0 {
		h = e
		goto c
	}
	goto g
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aj != 0 {
		h = l0
		goto c
	}
	goto g
E:
	m.StepsLeft = b - 1
	Fn14044(m, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	aN = *(*int32)(unsafe.Add(a, _consts[121]))
	if aN != 0 {
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
C:
	if l0 == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(as) <= uint32(d) {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(at) <= uint32(d) {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(av) {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto h
q:
	az = *(*int32)(unsafe.Add(a, _consts[121]))
	if az != 0 {
		goto Q
	}
R:
	aH = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if ax == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn13926(m, l0, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
P:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto h
Q:
	aA = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 75669840
	aE = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = aE - aB
	aF = 75669876
	aG = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aG - 1
	goto R
k:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aM == 0 {
		goto j
	}
	h = l0
	goto c
N:
	aO = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 75669840
	aS = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = aS - aP
	aT = 75669876
	aU = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aU - 1
	goto O
A:
	a1 = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 75669840
	a5 = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = a5 - a2
	a6 = 75669876
	a7 = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = a7 - 1
	goto B
}
func Fn14597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, k, aw, l, ax, d, O, ay, az, aA, aB, aC, c, aD, aE, aF int32
	var e, s, aG, aH, aI, aJ, h, P, t, aK, Q, aL, aM, aN, n, R int32
	var u, S, T, U, v, V, W, X, aO, Y, Z, aa, w, ab, ac, x int32
	var aP, ad, ae, y, aQ, aR, aS, z, aT, af, aU, aV, aW, o, ag, A int32
	var aX, aY, B, aZ, a0, a1, a2, i, ah, ai, aj, a3, ak, al, f, C int32
	var a4, D, a5, am, a6, a7, a8, p, an, E, a9, ba, F, bb, bc, bd int32
	var be, j int32
	var g, G, ao, q, H, ap, aq, I, ar, r, J, as, K, at, L, au int64
	var N int64
	_, _, _, _, _, _ = aH, aL, aU, a0, a6, bc
	av = m.G0
	k = av - 16
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto f
	}
	c = O
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	aE = Fn14630(m, aD, k+12, l0, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn14531(m, l0, aR, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aT <= z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = z + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = aW + z*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 13
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ag != 0 {
		goto k
	}
	A = l0
l:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+27)))
	aY = aX | 2
	*(*uint16)(unsafe.Add(a, uint32(A)+27)) = uint16(aY)
	B = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aZ <= B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = a2 + B*20
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = al + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	C = al + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	m.StepsLeft = b - 1
	Fn14531(m, l0, ak, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = a8 + D*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an != 0 {
		goto p
	}
	E = l0
q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+27)))
	ba = a9 | 2
	*(*uint16)(unsafe.Add(a, uint32(E)+27)) = uint16(ba)
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bb <= F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = be + F*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j))) = 164
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ay == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	aB = Fn14112(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto g
s:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aA = az | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aA)
	goto t
a:
	m.StepsLeft = b
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(aj)
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3 | 16384
	goto b
u:
	ai = 0
	if u <= ai {
		goto b
	}
	aj = ai
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aG <= s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = aJ + s*20
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 72
w:
	if e == 0 {
		goto x
	}
	if e < 0 {
		goto b
	}
	g = base.I64_extend_i32_u(e)
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 8 <= uint32(e) {
		goto y
	}
	if e == 1 {
		goto u
	}
	x = 40
	K = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = K << 1
	if uint64(K) < 4 {
		x = x - 10
		K = at
		goto z
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&6<<1)+uint32(_consts[126]))))
	if u <= base.I32_extend16_s(x+aP-20) {
		goto b
	}
	ad = 40
	L = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = L << 1
	ae = ad - 10
	if uint64(L) < 4 {
		ad = ae
		L = au
		goto A
	}
	y = ae
	N = au
e:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&7<<1)+uint32(_consts[126]))))
	aj = y + aQ - 10
	goto d
v:
	m.StepsLeft = b - 1
	aH = Fn14125(m, c, 72, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(aK <= t) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
		aN = *(*int32)(unsafe.Add(a, uint32(c)+104))
		n = aN + t*20
		R = 0
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(n))) = 9
		goto b
	}
	Q = 0
	m.StepsLeft = b - 1
	aL = Fn14125(m, c, 9, Q, l2, Q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	S = 40
	if 256 <= uint32(e) {
		goto B
	}
	v = S
	q = g
C:
	if 16 <= uint64(q) {
		goto D
	}
	X = v
	aq = q
E:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&7<<1)+uint32(_consts[126]))))
	if u <= base.I32_extend16_s(X+aO-10) {
		goto b
	}
	Y = 40
	if 256 <= uint32(e) {
		goto F
	}
	w = Y
	r = g
G:
	if uint64(r) < 16 {
		y = w
		N = r
		goto e
	}
	ab = w
	J = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int64(uint64(J) >> 1)
	ac = ab + 10
	if 31 < uint64(J) {
		ab = ac
		J = as
		goto H
	}
	y = ac
	N = as
	goto e
B:
	T = S
	G = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int64(uint64(G) >> 4)
	U = T + 40
	if 4095 < uint64(G) {
		T = U
		G = ao
		goto I
	}
	v = U
	q = ao
	goto C
D:
	V = v
	H = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int64(uint64(H) >> 1)
	W = V + 10
	if 31 < uint64(H) {
		V = W
		H = ap
		goto J
	}
	X = W
	aq = ap
	goto E
F:
	Z = Y
	I = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int64(uint64(I) >> 4)
	aa = Z + 40
	if 4095 < uint64(I) {
		Z = aa
		I = ar
		goto K
	}
	w = aa
	r = ar
	goto G
i:
	af = 0
	m.StepsLeft = b - 1
	aU = Fn14125(m, c, 13, d, af, af)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto j
k:
	A = ag
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn14125(m, c, 17, d, l2, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
n:
	am = 0
	m.StepsLeft = b - 1
	a6 = Fn14125(m, c, 13, f, am, am)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
p:
	E = an
	goto q
r:
	m.StepsLeft = b - 1
	bc = Fn14125(m, c, 164, d, C, f)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, ab, ac, ad, k, ae, af, l, n, ag, ah, ai, aj, ak, o int32
	var al, am, p, c, q, an, d, r, ao, ap, s, aq, ar, t, u, as int32
	var v, w, h, x, y, z, at, au, av, aw, ax, A, ay, az, B, e int32
	var C, aA, f, D, aB, aC, E, aD, aE, F, G, aF, H, I, J, aG int32
	var aH, aI, aJ, K, L, aK, aL, aM, aN, N, O, aO, aP, aQ, aR, g int32
	var P, Q, aS, aT, aU, aV, R, S, aW, aX, aY, aZ, T, U, V, a0 int32
	var a1, a2, a3, W, X, a4, a5, a6, a7, Y, Z, aa, a8, a9, ba, bb int32
	if l4 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + 5
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = ad + i
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(k))) = af
g:
	if 2 <= uint32(l2) {
		goto n
	}
	if l2 != 0 {
		goto e
	}
	g = 1
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = P + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) < uint32(aS) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn13936(m, l0, l5, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aW) <= uint32(S) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = 63
	*(*uint8)(unsafe.Add(a, uint32(aY+R))) = uint8(aZ)
q:
	if l2 == 1 {
		goto b
	}
	T = l2 - 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = U + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a0) <= uint32(V) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = 44
	*(*uint8)(unsafe.Add(a, uint32(a2+U))) = uint8(a3)
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = W + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a4) <= uint32(X) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = 63
	*(*uint8)(unsafe.Add(a, uint32(a6+W))) = uint8(a7)
v:
	Y = T - 1
	if Y != 0 {
		T = Y
		goto r
	}
	if uint32(l2) < 2 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a8) <= uint32(aa) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = 41
	*(*uint8)(unsafe.Add(a, uint32(ba+Z))) = uint8(bb)
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9059111, 5)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(ak+l3<<1))))
	switch o - 65534 {
	case 0:
		c = 8931687
		goto i
	case 1:
		goto x
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	p = *(*int32)(unsafe.Add(a, uint32(am+base.I32_extend16_s(o)*12)))
	if p == 0 {
		goto y
	}
	c = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	an = Fn26287(m, c)
	a = m.M
	b = m.StepsLeft
	d = an & 1073741823
	r = q + d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ao) <= uint32(r) {
		t = c
		u = d
		goto j
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if d == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ap+q, c, d)
c:
	v = 0
	if l2 == 1 {
		g = v
		goto h
	}
	w = 1
	h = l3<<(uint(w)%32) + 2
	x = l2 - w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = y + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(at) <= uint32(z) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 44
	*(*uint8)(unsafe.Add(a, uint32(av+y))) = uint8(aw)
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ax+h))))
	switch A - 65534 {
	case 0:
		e = 8931687
		goto k
	case 1:
		goto C
	default:
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	B = *(*int32)(unsafe.Add(a, uint32(az+base.I32_extend16_s(A)*12)))
	if B == 0 {
		goto D
	}
	e = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aA = Fn26287(m, e)
	a = m.M
	b = m.StepsLeft
	f = aA & 1073741823
	D = C + f
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(D) {
		F = e
		G = f
		goto l
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if f == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aC+C, e, f)
d:
	H = x - 1
	if H != 0 {
		h = h + 2
		x = H
		goto z
	}
	if uint32(l2) < 2 {
		g = v
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = I + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aG) <= uint32(J) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = 41
	*(*uint8)(unsafe.Add(a, uint32(aI+I))) = uint8(aJ)
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = K + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aK) <= uint32(L) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aM+K))) = uint8(aN)
H:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = N + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aO) <= uint32(O) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = 40
	*(*uint8)(unsafe.Add(a, uint32(aQ+N))) = uint8(aR)
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = 40
	*(*uint8)(unsafe.Add(a, uint32(ai+l))) = uint8(aj)
	goto e
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(ag) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9029470, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn13936(m, l0, t, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
y:
	s = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aq) < uint32(ar) {
		goto c
	}
	t = s
	u = s
	goto j
x:
	c = 8766439
	goto i
A:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9004817, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto B
l:
	m.StepsLeft = b - 1
	Fn13936(m, l0, F, G)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
D:
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aD) < uint32(aE) {
		goto d
	}
	F = E
	G = E
	goto l
C:
	e = 8766439
	goto k
E:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9029317, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn13936(m, l0, l5, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9029470, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aT+P))) = uint8(aU)
	if g == 0 {
		goto f
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 8931598, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto q
s:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9004817, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 8931598, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn13936(m, l0, 9029317, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn14918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, ex, g, ey, n, o, aE, ez, eA, ch, H, eB, eC, eD, eE, I int32
	var ci, cj, eF, eG, eH, eI, p, ck, q, aF, eJ, eK, cl, J, eL, eM int32
	var eN, eO, eP, eQ, cm, cn, eR, aa, aG, aH, co, eS, ab, eT, eU, eV int32
	var eW, cp, eX, eY, aI, j, ac, cq, ad, eZ, cr, aJ, cs, e0, ct, aK int32
	var e1, cu, e2, e3, cv, e4, cw, aL, e5, K, e6, aM, cx, aN, e, c int32
	var L, e7, cy, aO, e8, cz, e9, fa, cA, aP, fb, fc, fd, cB, ae, cC int32
	var fe, cD, ff, fg, fh, fi, fj, cE, fk, cF, fl, cG, cH, fm, fn, fo int32
	var aQ, aR, fp, aS, cI, aT, fq, cJ, cK, aU, fr, aV, af, cL, fs, ft int32
	var cM, fu, fv, aW, cN, fw, fx, fy, cO, cP, cQ, ag, aX, fz, fA, fB int32
	var aY, aZ, fC, fD, cR, cS, fE, fF, cT, a0, cU, fG, a1, a2, cV, fH int32
	var fI, a3, fJ, fK, ah, N, O, cW, cX, fL, cY, a4, P, cZ, a5, a6 int32
	var a7, a8, c0, a9, c1, Q, c2, c3, c4, fM, ba, bb, R, fN, bc, fO int32
	var fP, bd, be, bf, ai, f, d, S, fQ, c5, bg, fR, c6, fS, fT, c7 int32
	var bh, fU, fV, fW, c8, aj, c9, fX, da, fY, fZ, f0, f1, f2, db, f3 int32
	var dc, f4, dd, de, f5, f6, f7, bi, bj, f8, bk, df, bl, f9, dg, dh int32
	var bm, ga, bn, ak, di, gb, gc, dj, gd, ge, bo, dk, gf, gg, gh, dl int32
	var dm, dn, al, bp, gi, gj, gk, bq, br, gl, gm, do, dp, gn, gp, dq int32
	var bs, dr, gq, bt, bu, ds, gr, gs, bv, gt, gu, am, T, U, dt, du int32
	var gv, dv, bw, V, dw, bx, by, bz, bA, dx, bB, dy, W, dz, dA, dB int32
	var gw, bC, bD, X, gx, bE, gy, gz, bF, an, dC, ao, bG, bH, bI, gA int32
	var bJ, dD, gB, dE, dF, ap, gC, dG, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO int32
	var dH, gP, gQ, r, gR, dI, gS, s, aq, Y, dJ, dK, bK, dL, ar, dM int64
	var dN, bL, as, dO, bM, bN, bO, dP, dQ, dR, t, z, bP, dS, dT, dU int64
	var bQ, bR, at, bS, dV, dW, k, gT, gU, gV, gW, dX, dY, dZ, au, d0 int64
	var bT, d1, d2, u, d3, d4, av, bU, bV, d5, bW, A, bX, v, d6, d7 int64
	var B, aw, bY, C, h, ax, Z, d8, d9, bZ, ea, ay, eb, ec, b0, az int64
	var ed, b1, b2, b3, ee, ef, eg, w, D, b4, eh, ei, ej, b5, b6, aA int64
	var b7, ek, el, l, gX, gY, gZ, g0, em, en, eo, aB, ep, b8, eq, er int64
	var x, es, et, aC, b9, ca, eu, cb, E, cc, y, ev, ew, F, aD, cd int64
	var G, i int64
	var ce, cf float64
	_, _, _, _ = eE, eO, gI, gK
	cg = 0
	dH = 0
	ex = m.G0
	g = ex - 352
	m.G0 = g
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if aE&36 != 0 {
		goto Y
	}
	if aE&8 != 0 {
		goto Z
	}
	if aE&18 == 0 {
		r = dH
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ez == 0 {
		r = dH
		goto h
	}
	eA = m.G0
	ch = 16
	H = eA - ch
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	m.StepsLeft = b - 1
	eE = Fn14105(m, eB, H+8, eC, eD)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + ch
	r = gQ
h:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I == 0 {
		p = cg
		goto v
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	cj = 514
	if ci&cj != cj {
		goto B
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	if eF != 1 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	p = eG
v:
	ck = base.I32_wrap_i64(r)
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aF&36 != 0 {
		goto aa
	}
	if aF&8 != 0 {
		goto ab
	}
	dI = 0
	if aF&18 == 0 {
		s = dI
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eJ == 0 {
		s = dI
		goto i
	}
	eK = m.G0
	cl = 16
	J = eK - cl
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	m.StepsLeft = b - 1
	eO = Fn14105(m, eL, J+8, eM, eN)
	a = m.M
	b = m.StepsLeft
	gS = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + cl
	s = gS
i:
	eP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+ck<<4)))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+372))
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = 0
	m.StepsLeft = b - 1
	cn = Fn14906(m, g+40, eQ, n, p, base.B2i32(ck == 1))
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto e
	}
	if cn == 0 {
		goto ac
	}
	ab = cn
ad:
	m.StepsLeft = b - 1
	Fn14913(m, g+40)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = cm
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+16)))
	if eV&1 == 0 {
		goto C
	}
	if ab != 2 {
		goto ae
	}
	cp = 8542819
af:
	m.StepsLeft = b - 1
	Fn14059(m, l0, cp, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto e
	}
C:
	m.G0 = g + 352
	m.StepsLeft = b
	return
Y:
	gP = *(*int64)(unsafe.Add(a, uint32(o)))
	r = gP
	goto h
Z:
	ce = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(ce, float64(-9.223372036854775e+18)) != 0 {
		goto ag
	}
	if base.F64_gt(ce, float64(9.223372036854775e+18)) != 0 {
		goto ah
	}
	r = base.I64_trunc_sat_f64_s(ce)
	goto h
ag:
	r = int64(-9223372036854775807 - 1)
	goto h
ah:
	r = 9223372036854775807
	goto h
B:
	if ci&1 != 0 {
		p = cg
		goto v
	}
	m.StepsLeft = b - 1
	eH = Fn13939(m, I, 1)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		p = eH
		goto v
	}
e:
	m.StepsLeft = b
	return
aa:
	gR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = gR
	goto i
ab:
	cf = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(cf, float64(-9.223372036854775e+18)) != 0 {
		goto ai
	}
	if base.F64_gt(cf, float64(9.223372036854775e+18)) != 0 {
		goto aj
	}
	s = base.I64_trunc_sat_f64_s(cf)
	goto i
ai:
	s = int64(-9223372036854775807 - 1)
	goto i
aj:
	s = 9223372036854775807
	goto i
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aI = eY + aH*12
	j = *(*int32)(unsafe.Add(a, uint32(g)+340))
	if aH < aG-1 {
		goto al
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if cv != e4 {
		goto am
	}
	K = j
an:
	e6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aM = e6
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(g)+348)) = cx
	aN = cx
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aN + aM
	c = g + 348
	aq = 0
	Y = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[129]))))
	switch e7 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2, 27:
		u = Y
		goto j
	case 3:
		goto D
	case 4, 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 9:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15:
		goto aC
	case 16:
		goto aD
	case 17:
		goto aE
	case 18:
		goto aF
	case 19:
		goto aG
	case 20:
		goto aH
	case 21:
		goto aI
	case 22:
		goto aJ
	case 23:
		goto aK
	case 24:
		goto aL
	case 25:
		goto aM
	case 26:
		goto aN
	default:
	case 29:
		goto aO
	case 30:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	B = 1
n:
	h = B
c:
	bd = aN + base.I32_wrap_i64(h)
	be = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if be&-2 == 184 {
		aN = bd
		goto ap
	}
	if be != 22 {
		bH = bd
		bI = be
		goto E
	}
	bf = bd
	ai = 1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = bf + aM
	d = g + 348
	ax = 0
	Z = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[129]))))
	switch fQ {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2, 27:
		x = Z
		goto k
	case 3:
		goto F
	case 4, 5:
		goto aT
	case 6:
		goto aU
	case 7:
		goto aV
	case 8:
		goto aW
	case 9:
		goto aX
	case 10:
		goto aY
	case 11:
		goto aZ
	case 12:
		goto a0
	case 13:
		goto a1
	case 14:
		goto a2
	case 15:
		goto a3
	case 16:
		goto a4
	case 17:
		goto a5
	case 18:
		goto a6
	case 19:
		goto a7
	case 20:
		goto a8
	case 21:
		goto a9
	case 22:
		goto ba
	case 23:
		goto bb
	case 24:
		goto bc
	case 25:
		goto bd
	case 26:
		goto be
	default:
	case 29:
		goto bf
	case 30:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
b:
	F = 1
o:
	i = F
d:
	bF = bf + base.I32_wrap_i64(i)
	an = *(*int32)(unsafe.Add(a, uint32(g)+348))
	switch an - 22 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	if an != 186 {
		ao = ai
		bG = an
		goto w
	}
	bH = bF
	bI = an
E:
	gA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = gA + bH
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bJ
	if bI != 25 {
		aM = bJ
		goto ao
	}
	dD = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dD
	gB = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	dE = dD
	dF = p + gB
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dF
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dE - p
	m.StepsLeft = b - 1
	ap = Fn14109(m, n, 8521046, g+16)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	dG = -1
	m.StepsLeft = b - 1
	Fn14059(m, l0, ap, dG, 1, dG)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	if ap != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	Fn14913(m, g+40)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = cm
	goto C
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+308))
	if aa == 0 {
		goto G
	}
	aG = int32(*(*int16)(unsafe.Add(a, uint32(aa)+34)))
	if aG == 1 {
		goto G
	}
	aH = base.I32_wrap_i64(s)
	if aH < aG {
		goto ak
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 125559
	*(*int32)(unsafe.Add(a, uint32(g))) = 8583516
	co = 11
	m.StepsLeft = b - 1
	Fn13921(m, co, 8838205, g)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto e
	}
	ab = co
	goto ad
ae:
	eW = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[130])))
	cp = eW
	goto af
al:
	ac = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(cq == ac)|base.B2i32(j == ac) != 0 {
		aJ = ac
		goto H
	}
	ad = j
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cq == eZ {
		goto bn
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cr != 0 {
		ad = cr
		goto bm
	}
	aJ = ac
H:
	cs = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if cs != e0 {
		goto bo
	}
	cu = j
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	dE = e2
	dF = e3
	goto bj
bn:
	aJ = ad
	goto H
bo:
	ct = j
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if e1 != cs {
		ct = aK
		goto bq
	}
	cu = aK
	goto bp
am:
	cw = j
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if e5 != cv {
		cw = aL
		goto br
	}
	K = aL
	goto an
f:
	h = 2
	goto c
l:
	h = C
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	C = bY
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	C = aw
	goto l
p:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[131]))))
	if fN&70 == 0 {
		B = v
		goto n
	}
	bc = base.I32_wrap_i64(v) + e + 1
	d6 = v
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	d7 = d6 + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[131]))))
	if fP&70 != 0 {
		bc = bc + 1
		d6 = d7
		goto bs
	}
	B = d7
	goto n
y:
	ah = 0
	N = cH
	O = cG
	av = aq
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((N-58)&255) <= 245 {
		goto bu
	}
	cX = O
bv:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(e+1)))))
	ah = ah + 1
	N = fL
	O = cX
	av = av + 1
	goto bt
j:
	a3 = e + base.I32_wrap_i64(u)
	d3 = u - 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[131]))))
	if fK&70 != 0 {
		a3 = a3 + 1
		d3 = d4
		goto bw
	}
	bY = d4
	goto x
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = 0
	goto c
aP:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fH != 187 {
		u = Y
		goto j
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fI != 191 {
		u = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	h = 3
	goto c
aq:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fF != 39 {
		u = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cT = e + 1
	dZ = 1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = dZ + 1
	a0 = cT + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[131]))))
	if fG&8 != 0 {
		cT = a0
		dZ = au
		goto bx
	}
	if cU == 39 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	a1 = a0
	bT = au
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cV = 0
	if base.B2i32(a2 == cV)|base.B2i32(a2 == 39) == cV {
		goto bB
	}
	d1 = bT
	d2 = base.I64_extend_i32_u(base.B2i32(a2 != 0))
bC:
	h = d2 + d1
	goto c
ar:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[129]))))
	if 2 < uint32(fv) {
		u = Y
		goto j
	}
	aW = e + 2
	dW = 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = dW + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[129]))))
	if uint32(fw) < 3 {
		aW = aW + 1
		dW = k
		goto bD
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[131]))))
	if fx&70 != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(k)-1))))
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[132]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[132]))))
	gV = base.I64_rem_s(gT*3^gU<<2^k, int64(127))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gV))+uint32(_consts[133]))))
	if cP != 0 {
		goto bF
	}
J:
	h = k
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cJ == 0 {
		goto bG
	}
	cK = cJ
	t = 1
	z = aq
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = cK & 255
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[131]))))
	if fr&70 != 0 {
		goto bI
	}
	if base.B2i32(aU != 40)|base.B2i32(z <= 0) == 0 {
		goto bJ
	}
	if aU != 58 {
		at = t
		bS = z
		goto K
	}
	dT = t + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(dT)))))
	if ft != 58 {
		at = t
		bS = z
		goto K
	}
	dU = dT
	bQ = z
bK:
	bR = dU + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bR)))))
	if cM != 0 {
		cK = cM
		t = bR
		z = bQ
		goto bH
	}
	at = bR
	bS = bQ
K:
	if bS != 0 {
		B = at
		goto n
	}
	dV = at
bL:
	aw = dV
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aT = e + 1
	dQ = aq
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if 246 <= uint32((fq-58)&255) {
		aT = aT + 1
		dQ = dR
		goto bM
	}
	B = dR
	goto n
bN:
	aS = e + 1
	bO = 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cI == 0 {
		aw = bO
		goto r
	}
	dP = bO + 1
	if cI != 93 {
		aS = aS + 1
		bO = dP
		goto bO
	}
	bY = dP
	goto x
D:
	cG = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cH != 48 {
		goto y
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fm|32 != 120 {
		goto y
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[131]))))
	if fo&8 == 0 {
		goto y
	}
	aQ = e + 3
	bN = 3
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[131]))))
	if fp&8 == 0 {
		goto bQ
	}
bR:
	aQ = aQ + 1
	bN = bN + 1
	goto bP
aN:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((fl-58)&255) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
bS:
	cE = cy
	bL = 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == L {
		goto bU
	}
	dO = bL
bV:
	bM = dO + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bM)))))
	if cF != 0 {
		cE = cF
		bL = bM
		goto bT
	}
	aw = bM
	goto r
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
ax:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fj != 124 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto f
aC:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fi != 61 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto f
aA:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fh - 61 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
az:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fg - 60 {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ff == 61 {
		goto b3
	}
	dN = 1
b4:
	h = dN
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
aD:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fd != 42 {
		goto I
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cB == 0 {
		goto I
	}
	ae = e + 3
	cC = cB
	ar = 3
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC == 42 {
		goto b6
	}
b7:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cD == 0 {
		dM = ar
		goto L
	}
	ae = ae + 1
	cC = cD
	ar = ar + 1
	goto b5
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
ay:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cA = fa - 45
	if cA != 0 {
		goto b8
	}
	aP = e + 2
	bK = 2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch fb {
	case 0, 10:
		goto ca
	default:
	}
	aP = aP + 1
	bK = bK + 1
	goto b9
au:
	aO = e + 1
	dJ = aq
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = dJ + 1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cz = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[131]))))
	if e9&cz != 0 {
		aO = aO + cz
		dJ = dK
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	C = dK
	goto l
av:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy != 0 {
		goto bS
	}
	aw = 1
	goto r
aw:
	if L != 93 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = 1
	goto c
cc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fc == 62 {
		goto ce
	}
	dL = 2
cf:
	h = dL
	goto c
b8:
	if cA == 17 {
		goto cd
	}
	goto cc
ca:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	C = bK
	goto l
ce:
	dL = 3
	goto cf
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	C = dM
	goto l
cg:
	dM = ar + 1
	goto L
b6:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fe == 47 {
		goto cg
	}
	goto b7
b3:
	dN = 2
	goto b4
b0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto f
b2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto f
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto f
bZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto f
bY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto f
bX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
ch:
	if L == 39 {
		goto ci
	}
	bY = as
	goto x
bU:
	as = bL + 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(as)))))
	if fk != L {
		goto ch
	}
	dO = as
	goto bV
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	C = as
	goto l
bQ:
	if aR != 95 {
		R = aR
		v = bN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bR
bG:
	dV = 1
	goto bL
bI:
	dU = t
	bQ = z + 1
	goto bK
bJ:
	aV = e + base.I32_wrap_i64(t) + 1
	bP = t + 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if af == 0 {
		goto ck
	}
	dS = bP + 1
	if af != 41 {
		goto cl
	}
cm:
	if af == 41 {
		B = dS
		goto n
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = bP
	goto c
cl:
	cL = 1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[131]))))
	if fs&cL == 0 {
		aV = aV + cL
		bP = dS
		goto cj
	}
	goto cm
bE:
	u = k + 1
	goto j
M:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	goto J
bF:
	cQ = cP
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cQ & 255
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[135]))))
	if k != gW {
		goto s
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[136]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[137]))))
	if cO&223 != fz {
		goto s
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[138]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fA != fB&223 {
		goto s
	}
	if k < 3 {
		goto M
	}
	aY = e + 2
	aZ = aX + 24995810
	dX = k - 2
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fC != fD&223 {
		goto s
	}
	cR = 1
	dY = dX - 1
	if base.B2i32(dY == 0) == 0 {
		aY = aY + cR
		aZ = aZ + cR
		dX = dY
		goto co
	}
	goto M
s:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[139]))))
	if cS != 0 {
		cQ = cS
		goto cn
	}
	goto J
by:
	d0 = 1
	if au&d0 == 0 {
		d1 = au
		d2 = d0
		goto bC
	}
	goto bz
bB:
	a1 = a1 + 1
	bT = bT + 1
	goto bA
N:
	if Q|32 != 101 {
		R = Q
		v = A
		goto p
	}
	c3 = e + c1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+1))))
	if uint32((c4-58)&255) <= 245 {
		goto cp
	}
cq:
	if c2 == 156 {
		goto cr
	}
cs:
	ba = base.I32_wrap_i64(A) + e + 2
	bX = A + 2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bb-58)&255) <= 245 {
		goto cu
	}
cv:
	ba = ba + 1
	bX = bX + 1
	goto ct
O:
	P = cY
	a5 = O
	a7 = 154
	bV = av
	a4 = P
	cZ = a5
	a6 = a7
	bU = bV
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto cw
	}
	a8 = base.I32_wrap_i64(bU)
	d5 = bU
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = a8 + 1
	bW = d5 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+(e+1)))))
	if 245 < uint32((a9-58)&255) {
		a8 = c0
		d5 = bW
		goto cx
	}
	if a9 != 95 {
		c1 = c0
		Q = a9
		c2 = cZ
		A = bW
		goto N
	}
	P = 0
	a7 = 183
	bV = bW
	a4 = P
	a6 = a7
	bU = bV
	goto P
cy:
	cY = 1
	goto O
bu:
	if N == 95 {
		cW = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cW
		cX = cW
		goto bv
	}
	if N != 46 {
		c1 = ah
		Q = N
		c2 = O
		A = av
		goto N
	}
	if O != 156 {
		goto cy
	}
	cY = 0
	goto O
cw:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	P = 1
	a5 = a6
	a4 = P
	cZ = a5
	goto P
cp:
	switch c4 - 43 {
	case 0, 2:
	default:
		R = Q
		v = A
		goto p
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c3+2))))
	if uint32((fM-58)&255) < 246 {
		R = Q
		v = A
		goto p
	}
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto cs
cu:
	if bb == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto cv
	}
	R = bb
	v = bX
	goto p
cz:
	bH = bF
	bI = bG
	goto E
g:
	i = 2
	goto d
m:
	i = G
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	G = cd
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	G = aD
	goto m
q:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[131]))))
	if gx&70 == 0 {
		F = y
		goto o
	}
	bE = base.I32_wrap_i64(y) + f + 1
	ev = y
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	ew = ev + 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[131]))))
	if gz&70 != 0 {
		bE = bE + 1
		ev = ew
		goto cA
	}
	F = ew
	goto o
A:
	am = 0
	T = de
	U = dd
	aC = ax
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((T-58)&255) <= 245 {
		goto cC
	}
	du = U
cD:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(am+(f+1)))))
	am = am + 1
	T = gv
	U = du
	aC = aC + 1
	goto cB
k:
	bv = f + base.I32_wrap_i64(x)
	es = x - 1
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = es + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[131]))))
	if gu&70 != 0 {
		bv = bv + 1
		es = et
		goto cE
	}
	cd = et
	goto z
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	i = 0
	goto d
bg:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gr != 187 {
		x = Z
		goto k
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if gs != 191 {
		x = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	i = 3
	goto d
aR:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gp != 39 {
		x = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	dq = f + 1
	eo = 1
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = eo + 1
	bs = dq + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[131]))))
	if gq&8 != 0 {
		dq = bs
		eo = aB
		goto cF
	}
	if dr == 39 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bt = bs
	b8 = aB
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	ds = 0
	if base.B2i32(bu == ds)|base.B2i32(bu == 39) == ds {
		goto cJ
	}
	eq = b8
	er = base.I64_extend_i32_u(base.B2i32(bu != 0))
cK:
	i = er + eq
	goto d
aS:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[129]))))
	if 2 < uint32(ge) {
		x = Z
		goto k
	}
	bo = f + 2
	el = 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = el + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[129]))))
	if uint32(gf) < 3 {
		bo = bo + 1
		el = l
		goto cL
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[131]))))
	if gg&70 != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(l)-1))))
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[132]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[132]))))
	gZ = base.I64_rem_s(gX*3^gY<<2^l, int64(127))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gZ))+uint32(_consts[133]))))
	if dm != 0 {
		goto cN
	}
R:
	i = l
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dg == 0 {
		goto cO
	}
	dh = dg
	w = 1
	D = ax
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = dh & 255
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[131]))))
	if ga&70 != 0 {
		goto cQ
	}
	if base.B2i32(bm != 40)|base.B2i32(D <= 0) == 0 {
		goto cR
	}
	if bm != 58 {
		aA = w
		b7 = D
		goto S
	}
	ei = w + 1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(ei)))))
	if gc != 58 {
		aA = w
		b7 = D
		goto S
	}
	ej = ei
	b5 = D
cS:
	b6 = ej + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(b6)))))
	if dj != 0 {
		dh = dj
		w = b6
		D = b5
		goto cP
	}
	aA = b6
	b7 = b5
S:
	if b7 != 0 {
		F = aA
		goto o
	}
	ek = aA
cT:
	aD = ek
	goto t
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	bl = f + 1
	ef = ax
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = ef + 1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if 246 <= uint32((f9-58)&255) {
		bl = bl + 1
		ef = eg
		goto cU
	}
	F = eg
	goto o
cV:
	bk = f + 1
	b3 = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if df == 0 {
		aD = b3
		goto t
	}
	ee = b3 + 1
	if df != 93 {
		bk = bk + 1
		b3 = ee
		goto cW
	}
	cd = ee
	goto z
F:
	dd = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if de != 48 {
		goto A
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f5|32 != 120 {
		goto A
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+uint32(_consts[131]))))
	if f7&8 == 0 {
		goto A
	}
	bi = f + 3
	b2 = 3
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[131]))))
	if f8&8 == 0 {
		goto cY
	}
cZ:
	bi = bi + 1
	b2 = b2 + 1
	goto cX
be:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 245 < uint32((f4-58)&255) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto b
c0:
	db = c5
	b0 = 1
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == S {
		goto c2
	}
	ed = b0
c3:
	b1 = ed + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(b1)))))
	if dc != 0 {
		db = dc
		b0 = b1
		goto c1
	}
	aD = b1
	goto t
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto b
aY:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f2 != 124 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto g
a3:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f1 != 61 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto g
a1:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch f0 - 61 {
	case 0:
		goto c6
	case 1:
		goto c7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto b
a0:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch fZ - 60 {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2:
		goto da
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fY == 61 {
		goto db
	}
	ec = 1
dc:
	i = ec
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto b
a4:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fW != 42 {
		goto Q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if c8 == 0 {
		goto Q
	}
	aj = f + 3
	c9 = c8
	ay = 3
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c9 == 42 {
		goto de
	}
df:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if da == 0 {
		eb = ay
		goto T
	}
	aj = aj + 1
	c9 = da
	ay = ay + 1
	goto dd
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto b
aZ:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	c7 = fT - 45
	if c7 != 0 {
		goto dg
	}
	bh = f + 2
	bZ = 2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch fU {
	case 0, 10:
		goto di
	default:
	}
	bh = bh + 1
	bZ = bZ + 1
	goto dh
aV:
	bg = f + 1
	d8 = ax
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = d8 + 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	c6 = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[131]))))
	if fS&c6 != 0 {
		bg = bg + c6
		d8 = d9
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	G = d9
	goto m
aW:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if c5 != 0 {
		goto c0
	}
	aD = 1
	goto t
aX:
	if S != 93 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	i = 1
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fV == 62 {
		goto dm
	}
	ea = 2
dn:
	i = ea
	goto d
dg:
	if c7 == 17 {
		goto dl
	}
	goto dk
di:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	G = bZ
	goto m
dm:
	ea = 3
	goto dn
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	G = eb
	goto m
do:
	eb = ay + 1
	goto T
de:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if fX == 47 {
		goto do
	}
	goto df
db:
	ec = 2
	goto dc
c8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto g
da:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto g
c9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto g
c7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto g
c6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto g
c5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto b
c4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto b
dp:
	if S == 39 {
		goto dq
	}
	cd = az
	goto z
c2:
	az = b0 + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(az)))))
	if f3 != S {
		goto dp
	}
	ed = az
	goto c3
dq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	G = az
	goto m
cY:
	if bj != 95 {
		X = bj
		y = b2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto cZ
cO:
	ek = 1
	goto cT
cQ:
	ej = w
	b5 = D + 1
	goto cS
cR:
	bn = f + base.I32_wrap_i64(w) + 1
	b4 = w + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ak == 0 {
		goto ds
	}
	eh = b4 + 1
	if ak != 41 {
		goto dt
	}
du:
	if ak == 41 {
		F = eh
		goto o
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	i = b4
	goto d
dt:
	di = 1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[131]))))
	if gb&di == 0 {
		bn = bn + di
		b4 = eh
		goto dr
	}
	goto du
cM:
	x = l + 1
	goto k
U:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	goto R
cN:
	dn = dm
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = dn & 255
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[135]))))
	if l != g0 {
		goto u
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[136]))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[137]))))
	if dl&223 != gi {
		goto u
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[138]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gj != gk&223 {
		goto u
	}
	if l < 3 {
		goto U
	}
	bq = f + 2
	br = bp + 24995810
	em = l - 2
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if gl != gm&223 {
		goto u
	}
	do = 1
	en = em - 1
	if base.B2i32(en == 0) == 0 {
		bq = bq + do
		br = br + do
		em = en
		goto dw
	}
	goto U
u:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[139]))))
	if dp != 0 {
		dn = dp
		goto dv
	}
	goto R
cG:
	ep = 1
	if aB&ep == 0 {
		eq = aB
		er = ep
		goto cK
	}
	goto cH
cJ:
	bt = bt + 1
	b8 = b8 + 1
	goto cI
V:
	if W|32 != 101 {
		X = W
		y = E
		goto q
	}
	dA = f + dy
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+1))))
	if uint32((dB-58)&255) <= 245 {
		goto dx
	}
dy:
	if dz == 156 {
		goto dz
	}
dA:
	bC = base.I32_wrap_i64(E) + f + 2
	cc = E + 2
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if uint32((bD-58)&255) <= 245 {
		goto dC
	}
dD:
	bC = bC + 1
	cc = cc + 1
	goto dB
W:
	V = dv
	bx = U
	bz = 154
	ca = aC
	bw = V
	dw = bx
	by = bz
	b9 = ca
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		goto dE
	}
	bA = base.I32_wrap_i64(b9)
	eu = b9
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = bA + 1
	cb = eu + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+(f+1)))))
	if 245 < uint32((bB-58)&255) {
		bA = dx
		eu = cb
		goto dF
	}
	if bB != 95 {
		dy = dx
		W = bB
		dz = dw
		E = cb
		goto V
	}
	V = 0
	bz = 183
	ca = cb
	bw = V
	by = bz
	b9 = ca
	goto X
dG:
	dv = 1
	goto W
cC:
	if T == 95 {
		dt = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = dt
		du = dt
		goto cD
	}
	if T != 46 {
		dy = am
		W = T
		dz = U
		E = aC
		goto V
	}
	if U != 156 {
		goto dG
	}
	dv = 0
	goto W
dE:
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	V = 1
	bx = by
	bw = V
	dw = bx
	goto X
dx:
	switch dB - 43 {
	case 0, 2:
	default:
		X = W
		y = E
		goto q
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(dA+2))))
	if uint32((gw-58)&255) < 246 {
		X = W
		y = E
		goto q
	}
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto dA
dC:
	if bD == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto dD
	}
	X = bD
	y = cc
	goto q
w:
	if 0 < ao {
		bf = bF
		ai = ao
		goto aQ
	}
	goto cz
bi:
	dC = 22
	*(*int32)(unsafe.Add(a, uint32(g)+348)) = dC
	ao = ai - 1
	bG = dC
	goto w
bh:
	ao = ai + 1
	bG = 22
	goto w
bk:
	gE = *(*int32)(unsafe.Add(a, _consts[121]))
	if gE != 0 {
		goto dH
	}
dI:
	gM = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	m.T0[gM].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto e
	}
	goto bl
dH:
	gF = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto e
	}
	gI = 75669840
	gJ = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = gJ - gG
	gK = 75669876
	gL = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = gL - 1
	goto dI
}
func Fn15129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, e, f, E, k, F, G, l, H, I, n, J, K, L, N int32
	var O, P, o, Q, R, p, S, q, T, r, U, V, W, s, X, Y int32
	var t, Z, aa, u, ab, v, ac, ad, ae, af, ag, w, ah, ai, aj, x int32
	var i, ak, al, y, z, am, an, h, A, ao, ap, aq, ar, B, as, at int32
	var au, av, aw, d, ax, C, ay, D, az, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if g != 0 {
		goto i
	}
j:
	e = 0
k:
	f = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch E {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
		c = f
	case 4:
		goto o
	case 5:
		goto p
	}
b:
	m.StepsLeft = a
	return c
i:
	j = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if j != 0 {
		e = j
		goto k
	}
	goto j
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, C, 8418108)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, d, D, D)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = C
	goto b
q:
	m.StepsLeft = a - 1
	Fn15124(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = 524301
	goto c
e:
	m.StepsLeft = a - 1
	Fn15124(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 100
	goto c
m:
	if e == 0 {
		goto r
	}
	t = 0
	m.StepsLeft = a - 1
	Z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, l0, l1, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	switch Z {
	case 0:
		d = 100
		goto c
	default:
	case 2:
		c = f
		goto b
	}
r:
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if w != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	ai = Fn15162(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto f
	}
	d = 524301
	goto c
n:
	if e == 0 {
		goto v
	}
	o = 0
	m.StepsLeft = a - 1
	Q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	switch Q {
	case 0:
		d = 100
		goto c
	default:
	case 2:
		c = f
		goto b
	}
v:
	if l2 != 0 {
		goto w
	}
	q = 0
	T = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	r = Fn17008(m, T, 9104388, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	if r == 0 {
		c = q
		goto b
	}
g:
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	W = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(V+W))) = -1
	s = 1
	if e == 0 {
		c = s
		goto b
	}
	m.StepsLeft = a - 1
	X = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	c = s
	goto b
p:
	m.StepsLeft = a - 1
	O = Fn15132(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
l:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if n != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	L = Fn15132(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
o:
	if g == 0 {
		goto y
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)+28))
	if k != 0 {
		goto z
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if l == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	H = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
y:
	m.StepsLeft = a
	return 1
z:
	m.StepsLeft = a - 1
	F = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
a:
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a
	return 1
x:
	m.StepsLeft = a - 1
	J = Fn15131(m, l0, n, l3, l4)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
w:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryFill(m, S, int32(0), p)
	goto g
f:
	if l0 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if i == 0 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if ak&2 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(i)+20))
	y = x + al
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(y))) = 0
d:
	z = 1
	am = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if 0 < am {
		goto B
	}
h:
	if e == 0 {
		c = z
		goto b
	}
	m.StepsLeft = a - 1
	at = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = z
		goto b
	}
	goto e
s:
	u = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	v = Fn17008(m, ab, 9104388, u)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	if v == 0 {
		c = u
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn15162(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto f
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn17011(m, af, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	d = 524301
	goto c
t:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryFill(m, ah, int32(0), w)
	goto u
B:
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = an
	A = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	ap = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	aq = Fn15131(m, ao+ap, h, l3, l4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto q
	}
	B = A + 1
	as = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if B < as {
		h = h + 20
		A = B
		goto C
	}
	goto h
	goto h
}
func Fn15131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, y, z, A, f, i, c, h, B, C, d, D, j, k, l int32
	var E, n, o, p, F, q, G, H, r, s, t, I, u, J, K, v int32
	var L, w, N, O, P, g int32
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = f & 4096
	if i != 0 {
		goto e
	}
	c = l0
f:
	if f&1 != 0 {
		goto g
	}
	if f&768 != 0 {
		goto h
	}
	if f&6 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn15129(m, c, z, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = O
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	c = e + 12
	goto f
a:
	g = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
g:
	h = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if B&774 != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	d = m.T0[C].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		h = n
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o != 0 {
		goto m
	}
	q = 1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == q {
		goto n
	}
	r = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	g = q
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
l:
	switch j - 1 {
	case 0, 1, 5:
		goto p
	default:
		goto a
	case 3:
	case 4:
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = H
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
i:
	m.StepsLeft = b - 1
	u = Fn17706(m, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	v = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, v, 8418021)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	w = 0
	m.StepsLeft = b - 1
	Fn16185(m, 13, 524303, w, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = v
	goto c
}
func Fn15498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ai, c, j, aj, C, ak, L, k, z, al, am, an, N, ao, ap int32
	var aq, ar, as, O, at, au, av, aw, ax, ay, az, aA, w, aB, aC, d int32
	var aD, aE, aF, f, P, aG, n, D, Q, aH, aI, E, aJ, R, aK, aL int32
	var F, aM, aN, aO, A, aP, aQ, aR, aS, aT, aU, aV, S, T, U, aW int32
	var aX, aY, aZ, a0, a1, V, x, B, a2, e, a3, a4, y, a5, W, a6 int32
	var a7, a8, G, a9, ba, X, Y, o, H, I, Z, bb, bc, bd, be, aa int32
	var bf, bg, bh, bi, l, bj, bk, bl, bm, ab, bn, bo, ac, bp, ad, bq int32
	var br, bs, bt, bu, ae, bv, bw, bx, by, bz, bA, bB, g, h, i, p int32
	var q, r, s, bC, bD, af, bE, t, u, v, bF, ag, bG, bH, bI, ah int32
	var bJ, bK, bL, J int32
	_, _, _, _, _ = ap, ar, aE, a0, bK
	K = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == K {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = aj
q:
	if l1 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = ak
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn15221(m, 58538308)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ap = Fn15235(m, z, 129, 0, c+44)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn16187(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	av = Fn17281(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn17273(m, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn16539(m, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = az
g:
	if w != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	a0 = Fn16190(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = 0
	h = 148
	i = K
b:
	p = 0
	q = g
	r = h
	s = i
c:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8574612)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn16185(m, 46, r, af, af)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	t = p
	u = q
	v = s
d:
	m.StepsLeft = b - 1
	Fn16339(m, v)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17013(m, bG, bH, 9104388, ag)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	m.StepsLeft = b - 1
	Fn17013(m, u, t, 9104388, ah)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn15222(m, z)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	J = ag
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return J
p:
	C = 0
	goto q
r:
	L = 0
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8574612)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn16185(m, 46, 524320, N, N)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = 0
	goto h
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		w = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	w = O
	goto g
i:
	g = f
	h = 194
	i = d
	goto b
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	e = Fn16399(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if e <= 0 {
		goto w
	}
	if k == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto j
	}
	X = 1
	Y = l0 + 16
x:
	o = 0
	H = X
	I = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == Z {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bc = Fn16359(m, bb, Z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 0 < bc {
		goto z
	}
	if k != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if be != 0 {
		goto l
	}
	aa = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17013(m, bf, bg, 9104388, aa)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	m.StepsLeft = b - 1
	Fn16170(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	l = aa
m:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bl = Fn16347(m, bj, 0, bk, B, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto A
	}
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn15128(m, 58523656)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	if ab == 0 {
		goto B
	}
	if n == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ac = bo
D:
	if ac&2097152 == 0 {
		goto n
	}
	if x != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ad = Fn16396(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	if ad != 0 {
		goto n
	}
	t = e
	u = l
	v = d
	goto d
o:
	V = 0
	x = V
	B = V
	goto e
v:
	m.StepsLeft = b - 1
	aB = Fn16400(m, w)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn16364(m, C, aB, L)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn16188(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = 0
	P = 101
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d != 0 {
		goto G
	}
	n = w
H:
	D = 0
	Q = base.B2i32(k != D)
	m.StepsLeft = b - 1
	aH = Fn16347(m, aG, n, D, D, Q)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		g = f
		h = P
		i = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	aT = Fn16388(m, E, aS, c+20)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		goto J
	}
	if n == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	S = aV
L:
	if S&2097152 != 0 {
		goto M
	}
	if l2 == 0 {
		goto o
	}
	g = f
	h = 194
	i = d
	goto b
G:
	n = d
	goto H
I:
	if E == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	R = aJ
O:
	m.StepsLeft = b - 1
	aK = Fn16392(m, R)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn17271(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	A = Fn16390(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if A < 0 {
		goto P
	}
	if A == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aQ = Fn17466(m, C, c, A, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if 0 < aQ {
		x = A
		B = c
		goto e
	}
	t = 0
	u = f
	v = d
	goto d
N:
	R = 0
	goto O
P:
	g = f
	h = 524294
	i = d
	goto b
J:
	g = f
	h = 102
	i = d
	goto b
K:
	S = 0
	goto L
M:
	if l2 == 0 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T-17) < 4294967283 {
		goto R
	}
	U = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aY = Fn16346(m, aW, 17, T, aX)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 < aY {
		x = U
		B = c + 20
		goto e
	}
	p = U
	q = f
	r = 184
	s = d
	goto c
Q:
	g = f
	h = 200
	i = d
	goto b
R:
	g = f
	h = 184
	i = d
	goto b
w:
	t = 0
	u = f
	v = d
	goto d
j:
	m.StepsLeft = b - 1
	y = Fn17007(m, e, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if y == 0 {
		goto S
	}
	W = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	a7 = Fn16362(m, a6, y)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		goto T
	}
	G = l0 + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 != 0 {
		o = y
		H = W
		I = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	if k != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn16170(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	X = W
	Y = G
	goto x
S:
	t = e
	u = f
	v = d
	goto d
T:
	t = e
	u = y
	v = d
	goto d
U:
	o = 0
	H = 0
	I = G
	goto k
l:
	p = e
	q = o
	r = 118
	s = d
	goto c
y:
	l = o
	goto m
z:
	l = o
	goto m
A:
	p = e
	q = l
	r = P
	s = d
	goto c
f:
	m.StepsLeft = b - 1
	Fn16339(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if H != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn17013(m, l, e, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	J = z
	goto h
B:
	p = e
	q = l
	r = 524301
	s = d
	goto c
n:
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bt = Fn16384(m, br, bs, c+20)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bv != -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn15153(m, ae)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto f
C:
	ac = 0
	goto D
E:
	base.MemoryCopy(m, c+20, B, x)
	goto F
X:
	p = e
	q = l
	r = 102
	s = d
	goto c
V:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17013(m, by, bz, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto W
}
func Fn16462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, al, c, am, an, ao, v, ap, aq, w, ar, x, as, y, at, z int32
	var A, B, au, C, av, D, aw, p, ax, l, h, n, E, F, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, q, aH, G, aI, H, aJ, I, aK, aL int32
	var aM, J, aN, aO, f, K, aP, aQ, aR, r, aS, aT, aU, L, aV, s int32
	var aW, aX, aY, N, aZ, O, P, a0, a1, a2, a3, a4, a5, Q, a6, R int32
	var a7, t, a8, S, T, a9, d, g, i, ba, bb, U, bc, V, bd, be int32
	var W, bf, X, j, bg, bh, Y, bi, Z, bj, aa, bk, bl, ab, bm, bn int32
	var bo, bp, ac, bq, ad, br, bs, ae, bt, bu, bv, bw, af, bx, by, ag int32
	var bz, ah, bA, bB, ai, bC, aj, bD, k, bE, bF, ak, e, bG, bH, bI int32
	var u int32
	o = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if l0 != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8454189)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, v, v)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = o
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
n:
	m.StepsLeft = a - 1
	Fn16717(m, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(w)+56))
	A = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if base.B2i32(z == A)|base.B2i32(z == B) == A {
		goto p
	}
	m.StepsLeft = a - 1
	p = Fn16474(m, B, 14)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, ai, 8454189)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, aj, aj)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	e = ai
b:
	m.StepsLeft = a - 1
	Fn16717(m, l0)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	bH = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16478(m, bH)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	u = e
	goto e
l:
	am = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if am != 0 {
		goto n
	}
	goto m
a:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, x, 8454189)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 154, y, y)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = x
	goto b
p:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, C, 8454189)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 786691, D, D)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = C
	goto b
c:
	bE = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16478(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ak
	if ak < k {
		u = 1
		goto e
	}
	e = k
	goto b
q:
	l = 1
	h = 0
	n = o
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)+16))
	F = 1
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = E - F
	if F < E {
		goto f
	}
	ay = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	Fn17011(m, ay, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn17133(m, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, h, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16478(m, aD)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	if l == 1 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(b, uint32(aI)+20))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	I = Fn16368(m, H, 14, p, aJ, 9530, 9531, 9532)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if I != 0 {
		f = I
		K = H
		goto g
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8454189)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 150, J, J)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -2
	goto b
t:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	be = *(*int32)(unsafe.Add(b, uint32(d)+20))
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if W == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(b, uint32(W)+108))
	X = bf
w:
	m.StepsLeft = a - 1
	j = m.T0[be].(func(*base.Module, int32) int32)(m, X)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	if j == 0 {
		goto x
	}
	if l1 != 8192 {
		goto y
	}
	if i != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if ae == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	bt = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, j, g, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	k = bt
	goto c
d:
	if g == 0 {
		goto A
	}
B:
	goto t
g:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn16475(m, K, aQ, aR)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	if r == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = c + 12
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn16627(m, aT, aU, L, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.B2i32(s == 0)|1 != 0 {
		t = n
		goto i
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	N = Fn16627(m, 0, aX, L, aY)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if N != 0 {
		t = N
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	P = 1
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = O - P
	if O <= P {
		goto D
	}
E:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, Q, 8454189)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, R, R)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = Q
	goto b
F:
	aO = *(*int32)(unsafe.Add(b, uint32(q)+12))
	f = q
	K = aO
	goto g
s:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = Fn16366(m, aF, 14, p, aG, 9530, 9531, 9532)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if q != 0 {
		goto F
	}
	G = 0
	d = G
	g = G
	i = n
	goto d
j:
	m.StepsLeft = a - 1
	Fn16478(m, r)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = f
	g = S
	i = T
	goto d
C:
	S = 0
	T = n
	goto j
i:
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a8 != 0 {
		d = f
		g = s
		i = t
		goto d
	}
	S = s
	T = t
	goto j
D:
	a0 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn17011(m, a0, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn17133(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, f, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto E
A:
	if uint32(l) < 2 {
		l = l + 1
		h = d
		n = i
		goto r
	}
	goto B
u:
	m.StepsLeft = a - 1
	Fn16207(m, d)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, U, 8454189)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, V, V)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = U
	goto b
v:
	X = 0
	goto w
x:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, Y, 8454189)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, Z, Z)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = Y
	goto b
G:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, ag, 8454189)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, ah, ah)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = ag
	goto b
y:
	if l1 != 4096 {
		goto G
	}
	if i != 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ab == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bm = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, j, g, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	k = bm
	goto c
k:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8454189)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 150, ac, ac)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = -2
	goto b
H:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if aa == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bk = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, g, i, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	k = bk
	goto c
h:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8454189)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 150, af, af)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = -2
	goto b
z:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if ad == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	br = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, g, i, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	k = br
	goto c
}
func Fn17217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, c, e, f, u, aE, v, g, S, T, w, U, V, W, x int32
	var k, aF, X, aG, Y, aH, y, Z, aa, ab, ac, l, ad, ae, aI, aJ int32
	var af, ag, ah, z, aK, aL, ai, n, o, aj, aM, aN, aO, A, aP, B int32
	var aQ, C, aR, D, aS, E, aT, F, aU, G, aV, aW, H, ak, al, I int32
	var h, J, d, am, an, ao, p, q, ap, aX, r, aY, aZ, aq, a0, a1 int32
	var a2, ar, a3, a4, a5, as, a6, a7, a8, K, L, s, at, N, a9, ba int32
	var bb, O, au, bc, bd, av, i, aw, ax, be, ay, bf, bg, P, bh, bi int32
	var bj, Q, t, bk, bl, bm, az, bn, R int32
	var bo, bp, aA, aB, aC, bq, br, bs, bt, bu, bv, bw, bx int64
	j = 0
	aD = m.G0
	c = aD - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u&64 == j {
		goto f
	}
g:
	v = u & 7
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	g = v ^ 15
	if v == 0 {
		z = j
		goto c
	}
	S = 14
	T = S - g
	if uint32(T) <= uint32(S) {
		goto h
	}
	w = 0
i:
	U = w + 1
	V = 3
	W = U & V
	if uint32(V) <= uint32(w) {
		goto j
	}
	ab = j
	ac = g
k:
	l = ac + l0
	ad = ab
	ae = W
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aJ)
	af = 1
	ag = (aI | ad) << 8
	ah = ae - af
	if ah != 0 {
		l = l + af
		ad = ag
		ae = ah
		goto l
	}
	z = ag
c:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aL)
	if l3 != aK|z {
		goto m
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aA = bp + base.I64_extend_i32_u(int32(uint32(l3+15)>>3)|1)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	if 2305843009213693952 < uint64(aA) {
		goto n
	}
	if 16 <= uint32(l3) {
		goto o
	}
	h = l1
	J = l2
	d = l3
p:
	if d == 0 {
		goto d
	}
	am = d & 3
	an = l0 + 16
	ao = 0
	if 4 <= uint32(d) {
		goto q
	}
	L = ao
r:
	s = l0 + L + 16
	at = am
	N = h + L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bb)
	O = 1
	au = at - O
	if au != 0 {
		s = s + O
		at = au
		N = N + O
		goto s
	}
t:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, an, an, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l0, c, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	av = 0
	if d != 1 {
		goto u
	}
	t = av
v:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h+t))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t+c))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(J+t))) = uint8(bm)
d:
	az = 16 - g
	if az != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l0, c, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu ^ bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw ^ bx
	R = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return R
f:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		bo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bo + 1
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	w = T
	goto i
j:
	x = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x + (l0 + g)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(X)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	Y = k + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(X)
	y = x + 4
	if U&-4 != y {
		x = y
		goto y
	}
	Z = 8
	aa = (aF<<16 | aH<<(uint(Z)%32) | aG) << (uint(Z) % 32)
	if W == 0 {
		z = aa
		goto c
	}
	ab = aa
	ac = y + g
	goto k
m:
	R = -1
	goto e
n:
	R = -2
	goto e
o:
	ai = l0 + 16
	n = l1
	o = l2
	aj = l3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n+8)))
	aC = *(*int64)(unsafe.Add(a, uint32(n)))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC ^ bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB ^ br
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, ai, ai, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l0, c, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	A = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(A)
	if A&255 == A {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	B = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(B)
	if B&255 == B {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	C = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(C)
	if C&255 == C {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	D = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(D)
	if D&255 == D {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	E = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(E)
	if E&255 == E {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	F = aT + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	if F&255 == F {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	G = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(G)
	if G&255 == G {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aW = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aW)
a:
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bs ^ aB
	bt = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bt ^ aC
	H = 16
	ak = o + H
	al = n + H
	I = aj - H
	if 15 < uint32(I) {
		n = al
		o = ak
		aj = I
		goto z
	}
	h = al
	J = ak
	d = I
	goto p
q:
	p = ao
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l0 + p
	ap = q + 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	r = h + p
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aZ)
	aq = q + 17
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a2)
	ar = q + 18
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	a5 = a3 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(a5)
	as = q + 19
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	a8 = a6 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(a8)
	K = p + 4
	if d&12 != K {
		p = K
		goto A
	}
	if am == 0 {
		goto t
	}
	L = K
	goto r
u:
	i = av
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = J + i
	ax = h + i
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = i + c
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bg)
	P = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax+P))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ay+P))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(aw+P))) = uint8(bj)
	Q = i + 2
	if d&14 != Q {
		i = Q
		goto B
	}
	if d&1 == 0 {
		goto d
	}
	t = Q
	goto v
w:
	base.MemoryFill(m, l0+g, int32(0), az)
	goto x
}
func Fn17444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, k, b, z, A, B, l, C, i, D, n, o, p, E, F, G int32
	var H, I, q, e, f, c, g, j, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, r int32
	var s, t, ax, ay, az, aA, aB, aC, u, aD, aE, aF, v, w, aG, aH int32
	var aI, aJ, aK, aL, aM, x, aN, y int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	b = Fn17008(m, 100, 9104388, h)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	m.StepsLeft = d - 1
	i = Fn16804(m, l1)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	q = 0
	e = q
	f = q
	c = k
	g = h
	j = h
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	switch J {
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
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	default:
	}
b:
	c = c + 8
	goto c
a:
	m.StepsLeft = d
	return 0
g:
	m.StepsLeft = d - 1
	Fn16183(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn16184(m, 9104388, 0, 8622756)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = d - 1
	Fn16185(m, 6, 524294, l, l)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
d:
	m.StepsLeft = d
	return y
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n - o
	if o < n {
		y = 0
		goto d
	}
	p = 0
	m.StepsLeft = d - 1
	Fn17011(m, p, 9104388, p)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn17133(m, F)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn17011(m, b, 9104388, 0)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
i:
	r = 3
	if g&-3|(base.B2i32(f != r)|base.B2i32(e != r)|base.B2i32(1 < uint32(j))) != 0 {
		goto C
	}
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = d - 1
	aE = Fn17136(m, l2)
	a = m.M
	d = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v - w
	if v <= w {
		goto D
	}
f:
	m.StepsLeft = d - 1
	Fn16183(m)
	a = m.M
	d = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn16184(m, 9104388, 0, 8622756)
	a = m.M
	d = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = d - 1
	Fn16185(m, 6, 786691, x, x)
	a = m.M
	d = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	c = c + 8
	goto c
z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	c = c + 8
	goto c
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	c = c + 8
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	e = e + 1
	c = c + 8
	goto c
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	c = c + 8
	goto c
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	c = c + 8
	goto c
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	c = c + 8
	goto c
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	c = c + 8
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	c = c + 8
	g = g + 1
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	c = c + 8
	g = g + 1
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	c = c + 8
	j = j + 1
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	c = c + 8
	goto c
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	c = c + 8
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	f = f + 1
	c = c + 8
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	f = f + 1
	c = c + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	f = f + 1
	c = c + 8
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	e = e + 1
	c = c + 8
	goto c
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	e = e + 1
	c = c + 8
	goto c
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s - t
	if s <= t {
		goto E
	}
F:
	m.StepsLeft = d - 1
	Fn16183(m)
	a = m.M
	d = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn16184(m, 9104388, 0, 8622756)
	a = m.M
	d = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = d - 1
	Fn16185(m, 6, 193, u, u)
	a = m.M
	d = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
E:
	m.StepsLeft = d - 1
	Fn17011(m, i, 9104388, 0)
	a = m.M
	d = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn17133(m, ay)
	a = m.M
	d = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn17011(m, b, 9104388, 0)
	a = m.M
	d = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	y = b
	goto d
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = d - 1
	Fn17011(m, aG, 9104388, 0)
	a = m.M
	d = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn17133(m, aI)
	a = m.M
	d = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn17011(m, b, 9104388, 0)
	a = m.M
	d = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, dX, f, dY, dZ, cd, d0, I, ce, J, K, L, i, cf, N, O int32
	var P, cg, Q, R, S, j, ch, T, U, d1, d2, V, ci, W, X, Y int32
	var k, cj, Z, aa, d3, d4, ck, ab, cl, ac, ad, ae, l, cm, af, ag int32
	var ah, cn, ai, aj, ak, n, co, al, am, an, cp, ao, ap, aq, o, cq int32
	var ar, as, d5, d6, at, cr, au, av, aw, p, cs, ax, ay, az, d7, d8 int32
	var aA, ct, aB, aC, aD, q, cu, aE, aF, aG, cv, aH, aI, aJ, r, cw int32
	var aK, aL, d9, ea, aM, cx, aN, aO, aP, s, cy, aQ, aR, eb, ec, aS int32
	var cz, aT, aU, aV, t, cA, aW, aX, ed, ee, aY, u, aZ, cB, cC, cD int32
	var ef, cE, cF, cG, cH, cI, a0, cJ, cK, cL, cM, eg, cN, a1, cO, eh int32
	var ei, a2, cP, a3, a4, a5, v, cQ, a6, a7, a8, w, a9, cR, cS, cT int32
	var ej, cU, cV, cW, cX, cY, ba, cZ, c0, c1, c2, ek, c3, bb, c4, el int32
	var em, bc, c5, bd, be, bf, x, c6, bg, bh, en, eo, c7, ep, c8, eq int32
	var bi, c9, er, es, da, et, db, eu, ev, bj, dc, bk, bl, bm, y, dd int32
	var bn, bo, bp, z, bq, de, df, dg, ew, dh, di, dj, dk, dl, br, dm int32
	var dn, do, dp, ex, dq, bs, dr, ey, d, ez, eA, eB, ds, eC, eD, eE int32
	var eF, eG, g, bt, eH, eI, eJ, bu, bv, dt, bw, bx, by, A, du, bz int32
	var bA, eK, eL, eM, eN, bB, dv, bC, bD, bE, B, dw, bF, bG, eO, eP int32
	var bH, dx, bI, bJ, bK, C, dy, bL, bM, eQ, eR, bN, dz, bO, bP, bQ int32
	var D, dA, bR, bS, bT, E, bU, dB, dC, dD, eS, dE, dF, dG, dH, dI int32
	var bV, dJ, dK, dL, dM, eT, dN, bW, dO, eU, e, eV, eW, eX, dP, eY int32
	var eZ, e0, h, bX, e1, e2, e3, bY, bZ, dQ, b0, b1, b2, F, dR, b3 int32
	var b4, e4, e5, b5, dS, b6, b7, b8, G, dT, b9, ca, cb, e6, e7, cc int32
	var e8, e9, fa, fb, dU, fc, c int32
	var dV, fd, fe, dW, ff, fg int64
	H = 0
	dX = m.G0
	f = dX - 16
	m.G0 = f
	if l2 == H {
		goto G
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ce = int32(*(*uint8)(unsafe.Add(b, _consts[140])))
	if base.B2i32(I == 0)|base.B2i32(I != ce) != 0 {
		N = I
		O = ce
		goto c
	}
	J = l1 + 1
	K = 8733909
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if i == 0 {
		N = i
		O = L
		goto c
	}
	cf = 1
	if i == L {
		J = J + cf
		K = K + cf
		goto H
	}
	N = i
	O = L
c:
	if N-O == 0 {
		goto I
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ct = int32(*(*uint8)(unsafe.Add(b, _consts[141])))
	if base.B2i32(aA == 0)|base.B2i32(aA != ct) != 0 {
		aE = aA
		aF = ct
		goto d
	}
	aB = l1 + 1
	aC = 8615585
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if q == 0 {
		aE = q
		aF = aD
		goto d
	}
	cu = 1
	if q == aD {
		aB = aB + cu
		aC = aC + cu
		goto J
	}
	aE = q
	aF = aD
d:
	if aE-aF == 0 {
		goto K
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cP = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != cP) != 0 {
		a6 = a2
		a7 = cP
		goto e
	}
	a3 = l1 + 1
	a4 = 8480298
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if v == 0 {
		a6 = v
		a7 = a5
		goto e
	}
	cQ = 1
	if v == a5 {
		a3 = a3 + cQ
		a4 = a4 + cQ
		goto L
	}
	a6 = v
	a7 = a5
e:
	if a6-a7 == 0 {
		goto M
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c5 = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if base.B2i32(bc == 0)|base.B2i32(bc != c5) != 0 {
		bg = bc
		bh = c5
		goto f
	}
	bd = l1 + 1
	be = 8567314
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if x == 0 {
		bg = x
		bh = bf
		goto f
	}
	c6 = 1
	if x == bf {
		bd = bd + c6
		be = be + c6
		goto N
	}
	bg = x
	bh = bf
f:
	if bg-bh == 0 {
		goto O
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[144])))
	if base.B2i32(bj == 0)|base.B2i32(bj != dc) != 0 {
		bn = bj
		bo = dc
		goto g
	}
	bk = l1 + 1
	bl = 8511936
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if y == 0 {
		bn = y
		bo = bm
		goto g
	}
	dd = 1
	if y == bm {
		bk = bk + dd
		bl = bl + dd
		goto P
	}
	bn = y
	bo = bm
g:
	if bn-bo == 0 {
		goto Q
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[145])))
	if base.B2i32(bv == 0)|base.B2i32(bv != dt) != 0 {
		bz = bv
		bA = dt
		goto h
	}
	bw = l1 + 1
	bx = 8762783
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if A == 0 {
		bz = A
		bA = by
		goto h
	}
	du = 1
	if A == by {
		bw = bw + du
		bx = bx + du
		goto R
	}
	bz = A
	bA = by
h:
	if bz-bA == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)))
	if eN != 912 {
		goto i
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dv = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	if base.B2i32(bB == 0)|base.B2i32(bB != dv) != 0 {
		bF = bB
		bG = dv
		goto j
	}
	bC = l1 + 1
	bD = 8762760
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	if B == 0 {
		bF = B
		bG = bE
		goto j
	}
	dw = 1
	if B == bE {
		bC = bC + dw
		bD = bD + dw
		goto T
	}
	bF = B
	bG = bE
j:
	if bF-bG == 0 {
		goto U
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dx = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	if base.B2i32(bH == 0)|base.B2i32(bH != dx) != 0 {
		bL = bH
		bM = dx
		goto k
	}
	bI = l1 + 1
	bJ = 8762633
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if C == 0 {
		bL = C
		bM = bK
		goto k
	}
	dy = 1
	if C == bK {
		bI = bI + dy
		bJ = bJ + dy
		goto V
	}
	bL = C
	bM = bK
k:
	if bL-bM == 0 {
		goto W
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dz = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if base.B2i32(bN == 0)|base.B2i32(bN != dz) != 0 {
		bR = bN
		bS = dz
		goto l
	}
	bO = l1 + 1
	bP = 8615618
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(bO))))
	if D == 0 {
		bR = D
		bS = bQ
		goto l
	}
	dA = 1
	if D == bQ {
		bO = bO + dA
		bP = bP + dA
		goto X
	}
	bR = D
	bS = bQ
l:
	if bR-bS != 0 {
		goto i
	}
	bT = l2
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = bT + 1
	bU = int32(*(*int8)(unsafe.Add(b, uint32(bT))))
	dB = bU & 255
	if base.B2i32(dB == 32)|base.B2i32(4294967290 < uint32(bU-14)) != 0 {
		bT = E
		goto Y
	}
	dC = 1
	switch dB - 43 {
	case 0:
		dD = dC
		goto m
	default:
	case 2:
		goto Z
	}
	dE = E - 1
	dF = bU
	dG = dC
aa:
	dH = 0
	dI = dF - 48
	if uint32(dI) <= 9 {
		goto ab
	}
	bW = dH
ac:
	if dG != 0 {
		goto ad
	}
	dO = bW
ae:
	eU = m.G0
	e = eU - 80
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+76)) = dO
	if l0 != 0 {
		goto af
	}
ag:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8615600)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 147, dP, dP)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bY = -2
n:
	m.G0 = e + 80
	c = bY
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
G:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8534936)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cd = 0
	m.StepsLeft = a - 1
	Fn16185(m, 4, 147, cd, cd)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 == 0 {
		c = H
		goto b
	}
a:
	m.StepsLeft = a
	return 0
ah:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8534936)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	dU = 0
	m.StepsLeft = a - 1
	Fn16185(m, 4, 118, dU, dU)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	c = -2
	goto b
I:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[149])))
	if base.B2i32(P == 0)|base.B2i32(P != cg) != 0 {
		T = P
		U = cg
		goto o
	}
	Q = l2 + 1
	R = 8986608
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if j == 0 {
		T = j
		U = S
		goto o
	}
	ch = 1
	if j == S {
		Q = Q + ch
		R = R + ch
		goto ai
	}
	T = j
	U = S
o:
	if T-U == 0 {
		goto aj
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	ci = int32(*(*uint8)(unsafe.Add(b, _consts[150])))
	if base.B2i32(V == 0)|base.B2i32(V != ci) != 0 {
		Z = V
		aa = ci
		goto p
	}
	W = l2 + 1
	X = 8709553
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if k == 0 {
		Z = k
		aa = Y
		goto p
	}
	cj = 1
	if k == Y {
		W = W + cj
		X = X + cj
		goto ak
	}
	Z = k
	aa = Y
p:
	if Z-aa == 0 {
		goto al
	}
	ck = 4
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cl = int32(*(*uint8)(unsafe.Add(b, _consts[151])))
	if base.B2i32(ab == 0)|base.B2i32(ab != cl) != 0 {
		af = ab
		ag = cl
		goto q
	}
	ac = l2 + 1
	ad = 8572063
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if l == 0 {
		af = l
		ag = ae
		goto q
	}
	cm = 1
	if l == ae {
		ac = ac + cm
		ad = ad + cm
		goto am
	}
	af = l
	ag = ae
q:
	if af-ag == 0 {
		az = ck
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cn = int32(*(*uint8)(unsafe.Add(b, _consts[152])))
	if base.B2i32(ah == 0)|base.B2i32(ah != cn) != 0 {
		al = ah
		am = cn
		goto s
	}
	ai = l2 + 1
	aj = 8571425
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if n == 0 {
		al = n
		am = ak
		goto s
	}
	co = 1
	if n == ak {
		ai = ai + co
		aj = aj + co
		goto an
	}
	al = n
	am = ak
s:
	if al-am == 0 {
		az = ck
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cp = int32(*(*uint8)(unsafe.Add(b, _consts[153])))
	if base.B2i32(an == 0)|base.B2i32(an != cp) != 0 {
		ar = an
		as = cp
		goto t
	}
	ao = l2 + 1
	ap = 8989059
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if o == 0 {
		ar = o
		as = aq
		goto t
	}
	cq = 1
	if o == aq {
		ao = ao + cq
		ap = ap + cq
		goto ao
	}
	ar = o
	as = aq
t:
	if ar-as == 0 {
		goto ap
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cr = int32(*(*uint8)(unsafe.Add(b, _consts[154])))
	if base.B2i32(at == 0)|base.B2i32(at != cr) != 0 {
		ax = at
		ay = cr
		goto u
	}
	au = l2 + 1
	av = 8481699
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if p == 0 {
		ax = p
		ay = aw
		goto u
	}
	cs = 1
	if p == aw {
		au = au + cs
		av = av + cs
		goto aq
	}
	ax = p
	ay = aw
u:
	if ax-ay != 0 {
		goto ah
	}
	az = 6
r:
	m.StepsLeft = a - 1
	d7 = Fn17585(m, l0, az)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	c = d7
	goto b
aj:
	m.StepsLeft = a - 1
	d1 = Fn17585(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = d1
	goto b
al:
	m.StepsLeft = a - 1
	d3 = Fn17585(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	c = d3
	goto b
ap:
	m.StepsLeft = a - 1
	d5 = Fn17585(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	c = d5
	goto b
K:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cv = int32(*(*uint8)(unsafe.Add(b, _consts[155])))
	if base.B2i32(aG == 0)|base.B2i32(aG != cv) != 0 {
		aK = aG
		aL = cv
		goto v
	}
	aH = l2 + 1
	aI = 8432516
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if r == 0 {
		aK = r
		aL = aJ
		goto v
	}
	cw = 1
	if r == aJ {
		aH = aH + cw
		aI = aI + cw
		goto ar
	}
	aK = r
	aL = aJ
v:
	if aK-aL == 0 {
		goto as
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cx = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if base.B2i32(aM == 0)|base.B2i32(aM != cx) != 0 {
		aQ = aM
		aR = cx
		goto w
	}
	aN = l2 + 1
	aO = 8415575
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if s == 0 {
		aQ = s
		aR = aP
		goto w
	}
	cy = 1
	if s == aP {
		aN = aN + cy
		aO = aO + cy
		goto at
	}
	aQ = s
	aR = aP
w:
	if aQ-aR == 0 {
		goto au
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cz = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if base.B2i32(aS == 0)|base.B2i32(aS != cz) != 0 {
		aW = aS
		aX = cz
		goto x
	}
	aT = l2 + 1
	aU = 8572895
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if t == 0 {
		aW = t
		aX = aV
		goto x
	}
	cA = 1
	if t == aV {
		aT = aT + cA
		aU = aU + cA
		goto av
	}
	aW = t
	aX = aV
x:
	if aW-aX == 0 {
		goto aw
	}
	aY = l2
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = aY + 1
	aZ = int32(*(*int8)(unsafe.Add(b, uint32(aY))))
	cB = aZ & 255
	if base.B2i32(cB == 32)|base.B2i32(4294967290 < uint32(aZ-14)) != 0 {
		aY = u
		goto ax
	}
	cC = 1
	switch cB - 43 {
	case 0:
		cD = cC
		goto y
	default:
	case 2:
		goto ay
	}
	cE = u - 1
	cF = aZ
	cG = cC
az:
	cH = 0
	cI = cF - 48
	if uint32(cI) <= 9 {
		goto aA
	}
	a1 = cH
aB:
	if cG != 0 {
		goto aC
	}
	cO = a1
aD:
	m.StepsLeft = a - 1
	eh = Fn17591(m, l0, cO)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c = eh
	goto b
as:
	m.StepsLeft = a - 1
	d9 = Fn17591(m, l0, -1)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	c = d9
	goto b
au:
	m.StepsLeft = a - 1
	eb = Fn17591(m, l0, -3)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c = eb
	goto b
aw:
	m.StepsLeft = a - 1
	ed = Fn17591(m, l0, -2)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c = ed
	goto b
y:
	ef = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	cE = u
	cF = ef
	cG = cD
	goto az
ay:
	cD = 0
	goto y
aA:
	a0 = cE + 1
	cJ = cI
	cK = cH
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = 10
	cM = cK*cL - cJ
	eg = int32(*(*int8)(unsafe.Add(b, uint32(a0))))
	cN = eg - 48
	if uint32(cN) < uint32(cL) {
		a0 = a0 + 1
		cJ = cN
		cK = cM
		goto aE
	}
	a1 = cM
	goto aB
aC:
	cO = 0 - a1
	goto aD
M:
	a8 = l2
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = a8 + 1
	a9 = int32(*(*int8)(unsafe.Add(b, uint32(a8))))
	cR = a9 & 255
	if base.B2i32(cR == 32)|base.B2i32(4294967290 < uint32(a9-14)) != 0 {
		a8 = w
		goto aF
	}
	cS = 1
	switch cR - 43 {
	case 0:
		cT = cS
		goto z
	default:
	case 2:
		goto aG
	}
	cU = w - 1
	cV = a9
	cW = cS
aH:
	cX = 0
	cY = cV - 48
	if uint32(cY) <= 9 {
		goto aI
	}
	bb = cX
aJ:
	if cW != 0 {
		goto aK
	}
	c4 = bb
aL:
	m.StepsLeft = a - 1
	el = Fn17592(m, l0, c4)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	c = el
	goto b
z:
	ej = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	cU = w
	cV = ej
	cW = cT
	goto aH
aG:
	cT = 0
	goto z
aI:
	ba = cU + 1
	cZ = cY
	c0 = cX
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = 10
	c2 = c0*c1 - cZ
	ek = int32(*(*int8)(unsafe.Add(b, uint32(ba))))
	c3 = ek - 48
	if uint32(c3) < uint32(c1) {
		ba = ba + 1
		cZ = c3
		c0 = c2
		goto aM
	}
	bb = c2
	goto aJ
aK:
	c4 = 0 - bb
	goto aL
O:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 0
	m.StepsLeft = a - 1
	en = Fn15284(m, f+12, l2)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		c = H
		goto b
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	ep = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ep != 0 {
		bi = c7
		goto A
	}
	m.StepsLeft = a - 1
	c8 = Fn15314(m, c7)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if c8 != 0 {
		bi = c8
		goto A
	}
	db = 0
aN:
	eu = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn15312(m, eu)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	c = db
	goto b
A:
	m.StepsLeft = a - 1
	c9 = Fn16729(m, l0, 6, 4, 4100, 0, bi)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	da = 0
	if es|base.B2i32(da < c9) == da {
		goto aO
	}
aP:
	db = c9
	goto aN
aO:
	m.StepsLeft = a - 1
	Fn15312(m, bi)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aP
Q:
	bp = l2
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = bp + 1
	bq = int32(*(*int8)(unsafe.Add(b, uint32(bp))))
	de = bq & 255
	if base.B2i32(de == 32)|base.B2i32(4294967290 < uint32(bq-14)) != 0 {
		bp = z
		goto aQ
	}
	df = 1
	switch de - 43 {
	case 0:
		dg = df
		goto B
	default:
	case 2:
		goto aR
	}
	dh = z - 1
	di = bq
	dj = df
aS:
	dk = 0
	dl = di - 48
	if uint32(dl) <= 9 {
		goto aT
	}
	bs = dk
aU:
	if dj != 0 {
		goto aV
	}
	dr = bs
aW:
	ey = m.G0
	d = ey - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = dr
	if l0 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8511918)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 147, ds, ds)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bu = -2
C:
	m.G0 = d + 80
	c = bu
	goto b
B:
	ew = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	dh = z
	di = ew
	dj = dg
	goto aS
aR:
	dg = 0
	goto B
aT:
	br = dh + 1
	dm = dl
	dn = dk
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	do = 10
	dp = dn*do - dm
	ex = int32(*(*int8)(unsafe.Add(b, uint32(br))))
	dq = ex - 48
	if uint32(dq) < uint32(do) {
		br = br + 1
		dm = dq
		dn = dp
		goto aZ
	}
	bs = dp
	goto aU
aV:
	dr = 0 - bs
	goto aW
a0:
	m.StepsLeft = a - 1
	eD = Fn16721(m, l0, 8927207)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	eF = Fn16721(m, l0, 8863593)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto D
	}
	bu = -1
	goto C
aX:
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ez&6 != 0 {
		goto a0
	}
	goto aY
D:
	g = d + 32
	*(*int64)(unsafe.Add(b, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(g))) = 8512016
	bt = d + 8
	*(*int32)(unsafe.Add(b, uint32(bt)+16)) = 0
	dV = 0
	*(*int64)(unsafe.Add(b, uint32(bt)+8)) = dV
	*(*int64)(unsafe.Add(b, uint32(bt))) = dV
	eH = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = eH
	fd = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*int64)(unsafe.Add(b, uint32(d)+60)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+52)) = fe
	m.StepsLeft = a - 1
	eI = Fn16725(m, l0, g)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bu = eI
	goto C
S:
	m.StepsLeft = a - 1
	eK = Fn16733(m, l0, 51184, 4101, l2)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	c = eK
	goto b
i:
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dQ = int32(*(*uint8)(unsafe.Add(b, _consts[158])))
	if base.B2i32(bZ == 0)|base.B2i32(bZ != dQ) != 0 {
		b3 = bZ
		b4 = dQ
		goto E
	}
	b0 = l1 + 1
	b1 = 8762621
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if F == 0 {
		b3 = F
		b4 = b2
		goto E
	}
	dR = 1
	if F == b2 {
		b0 = b0 + dR
		b1 = b1 + dR
		goto a1
	}
	b3 = F
	b4 = b2
E:
	if b3-b4 == 0 {
		goto a2
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dS = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if base.B2i32(b5 == 0)|base.B2i32(b5 != dS) != 0 {
		b9 = b5
		ca = dS
		goto F
	}
	b6 = l1 + 1
	b7 = 8634691
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if G == 0 {
		b9 = G
		ca = b8
		goto F
	}
	dT = 1
	if G == b8 {
		b6 = b6 + dT
		b7 = b7 + dT
		goto a3
	}
	b9 = G
	ca = b8
F:
	if b9-ca != 0 {
		c = -2
		goto b
	}
	m.StepsLeft = a - 1
	cb = Fn17029(m, l2, f+8)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if cb == 0 {
		goto a4
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	cc = Fn17590(m, l0, cb, e7)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if 0 < cc {
		c = cc
		goto b
	}
	m.StepsLeft = a - 1
	Fn17011(m, cb, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	c = cc
	goto b
U:
	m.StepsLeft = a - 1
	eO = Fn16733(m, l0, 4, 4101, l2)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c = eO
	goto b
W:
	m.StepsLeft = a - 1
	eQ = Fn16733(m, l0, 4, 1, l2)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	c = eQ
	goto b
m:
	eS = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	dE = E
	dF = eS
	dG = dD
	goto aa
Z:
	dD = 0
	goto m
ab:
	bV = dE + 1
	dJ = dI
	dK = dH
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dL = 10
	dM = dK*dL - dJ
	eT = int32(*(*int8)(unsafe.Add(b, uint32(bV))))
	dN = eT - 48
	if uint32(dN) < uint32(dL) {
		bV = bV + 1
		dJ = dN
		dK = dM
		goto a5
	}
	bW = dM
	goto ac
ad:
	dO = 0 - bW
	goto ae
a6:
	m.StepsLeft = a - 1
	eZ = Fn16721(m, l0, 8863593)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		bY = -1
		goto n
	}
	h = e + 32
	*(*int64)(unsafe.Add(b, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = e + 76
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(h))) = 8615676
	bX = e + 12
	*(*int32)(unsafe.Add(b, uint32(bX)+16)) = 0
	dW = 0
	*(*int64)(unsafe.Add(b, uint32(bX)+8)) = dW
	*(*int64)(unsafe.Add(b, uint32(bX))) = dW
	e1 = *(*int32)(unsafe.Add(b, uint32(e)+28))
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = e1
	ff = *(*int64)(unsafe.Add(b, uint32(e)+20))
	*(*int64)(unsafe.Add(b, uint32(e)+60)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(e)+12))
	*(*int64)(unsafe.Add(b, uint32(e)+52)) = fg
	m.StepsLeft = a - 1
	e2 = Fn16725(m, l0, h)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bY = e2
	goto n
af:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if eV&6 != 0 {
		goto a6
	}
	goto ag
a2:
	m.StepsLeft = a - 1
	e4 = Fn16733(m, l0, 1536, 4105, l2)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	c = e4
	goto b
a4:
	c = 0
	goto b
}
func Fn17903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, w, b, q, x, y, z, A, B, C, D, r, E, F, g, G int32
	var H, I, J, h, K, L, N, O, i, P, Q, R, S, T, U, s int32
	var t, V, W, X, Y, Z, aa, ab, u, j, ac, ad, ae, v, af, ag int32
	var ah, ai, aj, ak, al, am, k, l, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, f, n, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, aJ, aK, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, d int32
	e = 0
	w = m.G0
	b = w - 416
	m.G0 = b
	q = b + 256
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	y = Fn17280(m, q, 80, x, 1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	m.StepsLeft = c - 1
	A = Fn15251(m, l2, 9074627, b+240)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9104388
	m.StepsLeft = c - 1
	C = Fn15251(m, l2, 9094541, b+224)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C <= 0 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9104388
	g = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	m.StepsLeft = c - 1
	G = Fn15251(m, l2, 8520587, b+208)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G <= 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn15236(m, l2, 9104336)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9104388
	m.StepsLeft = c - 1
	T = Fn15251(m, l2, 9095262, b+160)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T <= 0 {
		d = e
		goto a
	}
	s = b + 336
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	W = Fn17280(m, s, 80, V, 1)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	m.StepsLeft = c - 1
	Y = Fn15251(m, l2, 9074646, b+144)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9104388
	m.StepsLeft = c - 1
	aa = Fn15251(m, l2, 9094553, b+128)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa <= 0 {
		d = e
		goto a
	}
	u = l3 + 8
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	switch ac {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = e
	}
a:
	m.G0 = b + 416
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	m.StepsLeft = c - 1
	N = Fn15251(m, l2, 9070643, b+192)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N <= 0 {
		d = e
		goto a
	}
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	m.StepsLeft = c - 1
	R = Fn15251(m, l2, 9070598, b+176)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R <= 0 {
		d = e
		goto a
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9104388
	m.StepsLeft = c - 1
	al = Fn15251(m, l2, 9095111, b+112)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al <= 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9104388
	l = l3 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	m.StepsLeft = c - 1
	an = Fn15251(m, l2, 9094944, b+96)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an <= 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	aq = Fn18029(m, l2, ap, l)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq <= 0 {
		goto j
	}
	m.StepsLeft = c - 1
	as = Fn15236(m, l2, 9104337)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as <= 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if au != 0 {
		goto l
	}
m:
	d = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9104388
	m.StepsLeft = c - 1
	ad = Fn15251(m, l2, 9059630, b+16)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad <= 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	m.StepsLeft = c - 1
	ah = Fn15251(m, l2, 8520914, b)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah <= 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	aj = Fn15236(m, l2, 9104337)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = base.B2i32(0 < aj)
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
k:
	d = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9104388
	m.StepsLeft = c - 1
	av = Fn15251(m, l2, 9095187, b+80)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av <= 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9104388
	n = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	m.StepsLeft = c - 1
	ax = Fn15251(m, l2, 9060257, b - -64)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax <= 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = c - 1
	aB = Fn15039(m, l2, aA)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB <= 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aD = Fn15236(m, l2, 9104337)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD <= 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9104388
	m.StepsLeft = c - 1
	aP = Fn15251(m, l2, 9060586, b+32)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP <= 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = c - 1
	aT = Fn18030(m, l2, aR, aS)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT <= 0 {
		d = 0
		goto a
	}
	goto m
n:
	d = 0
	goto a
o:
	d = 0
	goto a
p:
	d = 0
	goto a
q:
	d = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9104388
	m.StepsLeft = c - 1
	aH = Fn15251(m, l2, 9060016, b+48)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH <= 0 {
		goto v
	}
	o = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = c - 1
	aL = Fn18158(m, l2, o, aK, l3+20)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL <= 0 {
		d = o
		goto a
	}
	m.StepsLeft = c - 1
	aN = Fn15236(m, l2, 9104337)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN <= 0 {
		d = o
		goto a
	}
	goto s
v:
	d = 0
	goto a
t:
	d = 0
	goto a
u:
	d = 0
	goto a
}
func Fn18104(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, c, K, ag, ah, ai, g, aj, k, ak, al, w, L, am, an int32
	var ao, N, x, ap, aq, ar, O, h, as, P, at, i, au, y, Q, av int32
	var p, z, aw, ax, ay, A, l, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, R, aL, S, aM, aN, T, aO, aP, q, aQ, aR, d, aS int32
	var aT, r, aU, U, aV, V, s, B, aW, aX, aY, j, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, u, a7, C, a8, D, E, a9, ba, bb, o, W, F int32
	var bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl, bm, X, bn, bo, bp int32
	var bq, Y, Z, br, aa, e, bs, t, bt, bu, bv, f, bw, bx, by, G int32
	var bz, bA, H, I, bB, ab, bC, ac, bD, ad, bE, ae, bF, bG, bH, bI int32
	var bJ, J int32
	v = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if K != 0 {
		J = K
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah == 1) == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ai != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn17007(m, 20, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = g
	m.StepsLeft = b - 1
	k = Fn18065(m, l0, 401, c+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if am == 258 {
		f = v
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn15029(m, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N == 0 {
		goto g
	}
	x = N
r:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ap == 258 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn15029(m, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
g:
	O = 0
	m.StepsLeft = b - 1
	h = Fn18065(m, l0, 89, c+12)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if h == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	y = au
v:
	if y <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Q = Fn17706(m, 10349)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	if Q == 0 {
		goto x
	}
	p = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 0
	if base.B2i32(h == z)|base.B2i32(p < z) != 0 {
		A = z
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw <= p {
		A = 0
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+p<<2)))
	A = ay
h:
	m.StepsLeft = b - 1
	l = Fn18102(m, A, 0, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	aB = Fn17281(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 746 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aF = Fn17711(m, aE, l)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= aF {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aI = Fn17714(m, aH, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, R, 8688834)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn16185(m, 34, 524303, S, S)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	H = R
	I = l
k:
	m.StepsLeft = b - 1
	Fn18101(m, I)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = H
B:
	m.StepsLeft = b - 1
	Fn17717(m, h, 10114)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn17717(m, bG, 10348)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	m.StepsLeft = b - 1
	Fn17937(m, k)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
d:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	J = bJ
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return J
o:
	J = 0
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, ac, 8688834)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn16185(m, 34, ab, ad, ad)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ae = ac
	goto B
e:
	m.StepsLeft = b - 1
	Fn17937(m, k)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15081(m, G)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = b - 1
	bx = Fn15029(m, t)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	G = t
	goto e
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bw | 2048
	G = f
	goto e
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == -1 {
		goto g
	}
	f = v
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L != 0 {
		x = L
		goto r
	}
	f = 0
	goto b
s:
	f = 0
	goto b
t:
	if P != -1 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn17937(m, k)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
D:
	f = 0
	goto b
u:
	y = -1
	goto v
w:
	H = O
	I = 0
	goto k
x:
	ab = 524303
	goto l
E:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn17721(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn18101(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17717(m, h, 10114)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	d = Fn18065(m, l0, 747, c+12)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d == 0 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aU
H:
	if U == 0 {
		goto I
	}
	if d == 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aV
K:
	if V <= 0 {
		e = 1
		goto c
	}
	s = v
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	if base.B2i32(d == B)|base.B2i32(s < B) != 0 {
		j = B
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= s {
		j = 0
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+s<<2)))
	j = aY
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	a0 = Fn17281(m, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 746 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	a3 = Fn17281(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 746 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	C = Fn17711(m, a7, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = 0
	if base.B2i32(D == E)|base.B2i32(C < E) != 0 {
		o = E
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a9 <= C {
		o = 0
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+C<<2)))
	o = bb
n:
	m.G0 = u + 16
	if o == 0 {
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bm | 1
	X = o
P:
	bn = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bp = Fn17714(m, bn, bo)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
R:
	Y = 1
	Z = s + Y
	if d == 0 {
		goto S
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = br
T:
	if Z < aa {
		s = Z
		goto L
	}
	e = Y
c:
	m.StepsLeft = b - 1
	Fn17717(m, d, 10277)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e <= 0 {
		f = q
		goto b
	}
U:
	m.StepsLeft = b - 1
	t = Fn18065(m, l0, 748, c+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if t == 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bv != 258 {
		goto C
	}
	f = t
	goto b
z:
	ab = 524299
	goto l
j:
	T = p + 1
	if y != T {
		p = T
		goto y
	}
	goto E
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aN | 2048
	H = -1
	I = l
	goto k
A:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto j
F:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aT == -1 {
		goto U
	}
	f = q
	goto b
G:
	U = -1
	goto H
I:
	e = -1
	goto c
J:
	V = -1
	goto K
M:
	e = -1
	goto c
N:
	e = -1
	goto c
O:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W == 0 {
		goto R
	}
	F = 0
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	n = Fn18102(m, F, bc, bd&16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if n == 0 {
		e = F
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh | 6
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	bj = Fn17714(m, bi, n)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		X = n
		goto P
	}
	m.StepsLeft = b - 1
	Fn18101(m, n)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = F
	goto c
Q:
	e = 0
	goto c
S:
	aa = -1
	goto T
V:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu != -1 {
		f = q
		goto b
	}
	G = q
	goto e
}
func Fn20728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, h, i, d, E, ay, az, aA, k, c, aB, F, G, H, I, e int32
	var p, aC, aD, q, J, K, aE, aF, aG, L, aH, N, O, aI, z, aJ int32
	var P, Q, r, l, R, S, T, s, aK, U, aL, V, W, aM, A, aN int32
	var X, Y, n, j, Z, t, u, aO, aa, aP, B, aQ, ab, ac, ad, C int32
	var aR, ae, aS, aT, aU, v, w, af, ag, ah, D, aV, aW, aX, ai, aj int32
	var aY, ak, al, aZ, am, an, ao, a0, ap, a1, a2, aq, a3, a4, f, g int32
	var ar, a5, a6, as, a7, a8, at, a9, ba, au, bb, bc, av, bd, be, x int32
	var o, bf, y int32
	var aw, bg, bh, bi, bj int64
	ax = m.G0
	h = ax - 16
	m.G0 = h
	i = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn20726(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if E != 0 {
		f = E
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+58)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	k = az + (l1 + aA)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = base.B2i32(uint32(k) <= uint32(c))
	if aB == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	ae = Fn20726(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae != 0 {
		f = ae
		goto b
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	v = aT + (l2 + aU)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(v) {
		goto h
	}
	if uint32(k) <= uint32(c) {
		y = 0
		goto c
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		goto j
	}
	ak = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 0 {
		goto l
	}
	am = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ao != 0 {
		goto n
	}
	ap = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a1 == 0 {
		y = an
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aq = a2 << 3
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aq + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4 + aq
	y = an
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ar != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if at != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if av != 0 {
		goto x
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aw
	o = l0 + 56
	bg = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bj
	bf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bf
	y = f
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	F = 10
	if 65535 < uint32(k) {
		f = F
		goto b
	}
	G = int32(uint32(c)>>1) + c
	if uint32(G) < uint32(k) {
		goto y
	}
	H = G
z:
	I = H + 7
	if 65535 < uint32(I) {
		goto A
	}
	e = I & -8
B:
	if e|c < 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto D
	}
	if 268435455 < e {
		f = F
		goto b
	}
	if c == 0 {
		goto E
	}
	O = 3
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	z = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c<<(uint(O)%32), e<<(uint(O)%32), p)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if z != 0 {
		goto F
	}
	P = 64
G:
	if z != 0 {
		goto H
	}
	Q = p
I:
	r = P
	l = Q
J:
	R = base.B2i32(e <= c)
	if l != 0 {
		goto K
	}
	S = 1
L:
	if S != 0 {
		goto M
	}
	T = (e - c) << 3
	if T != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
P:
	s = l0 + 28
	if c == 0 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	A = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, e, W)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if A != 0 {
		goto R
	}
	X = 64
S:
	if A != 0 {
		goto T
	}
	Y = W
U:
	n = X
	j = Y
V:
	if base.B2i32(j == 0)|(n|R) != 0 {
		goto W
	}
	Z = e - c
	if Z == 0 {
		t = j
		u = s
		goto d
	}
	base.MemoryFill(m, c+j, int32(0), Z)
	t = j
	u = s
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
X:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aO != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto g
y:
	H = k
	goto z
A:
	e = 65535
	goto B
C:
	f = 6
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	if n != 0 {
		f = n
		goto b
	}
	goto X
D:
	if p != 0 {
		goto aa
	}
ab:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	J = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == q {
		t = q
		u = J
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, d, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = q
	u = J
	goto d
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, d, p)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto ab
E:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	L = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, e<<3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L != 0 {
		goto ac
	}
	N = 64
ad:
	r = N
	l = L
	goto J
ac:
	N = 0
	goto ad
F:
	P = 0
	goto G
H:
	Q = z
	goto I
K:
	S = R | r
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if r == 0 {
		goto P
	}
	f = r
	goto b
N:
	base.MemoryFill(m, l+c<<3, int32(0), T)
	goto O
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	U = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if U != 0 {
		goto ae
	}
	V = 64
af:
	n = V
	j = U
	goto V
ae:
	V = 0
	goto af
R:
	X = 0
	goto S
T:
	Y = A
	goto U
Y:
	aa = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	B = Fn20727(m, d, 8, c<<(uint(aa)%32), e<<(uint(aa)%32), aP, h+12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab != 0 {
		f = ab
		goto b
	}
	ac = 3
	ad = e << (uint(ac) % 32)
	C = c << (uint(ac) % 32)
	if C != 0 {
		goto ag
	}
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aR + ad
	goto Z
ag:
	base.MemoryCopy(m, ad+B, C+B, C)
	goto ah
h:
	if 65535 < uint32(v) {
		goto ai
	}
	af = int32(uint32(w)>>1) + w
	if uint32(af) < uint32(v) {
		goto aj
	}
	ag = af
ak:
	ah = ag + 3
	if 65535 < uint32(ah) {
		goto al
	}
	D = ah & -4
am:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aW = Fn20727(m, d, 2, w, D, aV, h+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ai != 0 {
		f = ai
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	goto i
ai:
	f = 10
	goto b
aj:
	ag = v
	goto ak
al:
	D = 65535
	goto am
j:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ak = aj + aY<<3
	goto k
l:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	am = al + aZ
	goto m
n:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ap = ao + a0<<1
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32, int32))(m, g, ar)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto q
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, g, as)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto s
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, g, at)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto u
v:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, g, au)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto w
x:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32, int32))(m, g, av)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, G, u, aL, k, H, v, b, aM, aN, aO, I, J, K, L, N int32
	var l, O, aP, P, aQ, aR, aS, Q, n, w, j, x, y, q, R, o int32
	var S, aT, T, aU, aV, aW, U, p, g, V, z, W, X, Y, h, aX int32
	var aY, aZ, Z, aa, a0, a1, r, a2, a3, f, a4, A, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, B, ak, al, am, i, C, an, ao, ap, d, e int32
	var aq, ar, as, D, E, at, au, av, aw, ax, ay, s, az, aA, aB, aC int32
	var aD, a5, aE int32
	var F, aF, aG, aH, aI, aJ, aK int64
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G&8 == t {
		goto g
	}
h:
	m.StepsLeft = c
	return
g:
	u = l1 + l2*204 + 4
	aL = *(*int32)(unsafe.Add(a, uint32(u)+200))
	F = int64(*(*int32)(unsafe.Add(a, uint32(u)+196)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = F * base.I64_extend_i32_s(k)
	aG = 63
	aH = 32768
	aI = 16
	H = aL + base.I32_wrap_i64(int64(uint64(aF+aF>>(uint(aG)%64)+aH)>>(uint(aI)%64)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = base.I64_extend_i32_s(v) * F
	b = base.I32_wrap_i64(int64(uint64(aJ+aJ>>(uint(aG)%64)+aH) >> (uint(aI) % 64)))
	if l2 == 0 {
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+109)))
	if aO != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	aE = G
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE | 8
	goto h
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = a5
	goto l
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto m
	}
	f = H
n:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	if a4 == 0 {
		d = b
		e = f
		goto b
	}
	if b <= 64 {
		goto o
	}
	aj = 48
	B = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if B <= aj {
		goto p
	}
	ak = B
q:
	al = b - B
	am = al >> 31
	if uint32(al^am-am) < 40 {
		goto r
	}
	i = b
s:
	if uint32(i) <= 191 {
		goto t
	}
	d = (i + 32) & 2147483584
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	aq = d + e
	ar = 32
	as = -64
	D = (aq+ar)&as - aq
	E = (e+ar)&as - e
	at = 31
	au = E >> (uint(at) % 32)
	av = D >> (uint(at) % 32)
	if uint32(D^av-av) < uint32(E^au-au) {
		goto u
	}
	aw = E
v:
	ax = aw + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	if Y == 0 {
		goto a
	}
	ay = 64
	if d < ay {
		goto w
	}
	s = (d + 32) & 2147483584
x:
	az = int32(uint32(s) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	aA = az + ax
	aB = -64
	aC = 32
	if s&64 != 0 {
		goto y
	}
	aD = (aA + aC) & aB
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD - az
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2492)))
	J = 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+412))
	if K == 0 {
		goto e
	}
	L = k + v
	N = *(*int32)(unsafe.Add(a, uint32(l1)+2488))
	l = l1 + 432
	O = K
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l-4)))
	P = L - aP
	if P < 0-N {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if L <= aQ+N {
		goto B
	}
	Q = O - 1
	if Q != 0 {
		l = l + 32
		O = Q
		goto A
	}
e:
	n = t
	w = J
	j = 0
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+111)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+928))
	if y == 0 {
		goto C
	}
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+2488))
	o = y<<5 + l1 + 916
	S = y
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o-8)))
	T = aT - k
	if T < q-R {
		p = j
		g = q
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if aU-R <= k {
		goto E
	}
	U = S - 1
	if U != 0 {
		o = o - 32
		S = U
		goto D
	}
	p = j
	g = q
c:
	switch p - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		Y = base.B2i32(x != 0)
		goto d
	}
i:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+108)))
	if aM == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+110)))
	Y = base.B2i32(aN != 0)
	goto d
B:
	if I == 0 {
		goto I
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	n = aS
	w = 3
	j = 1
	goto f
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+2484))
	if aR < P {
		n = t
		w = J
		j = 0
		goto f
	}
	goto J
C:
	p = j
	g = 0
	goto c
E:
	if I == 0 {
		goto K
	}
L:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	p = w
	g = aW
	goto c
K:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+2484))
	if aV <= T {
		p = j
		g = q
		goto c
	}
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if x == 0 {
		goto a
	}
	W = 64
	if b < W {
		goto M
	}
	X = (b + 32) & 2147483584
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n - b
	if x == 0 {
		goto a
	}
	V = 64
	if b < V {
		goto O
	}
	z = (b + 32) & 2147483584
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n - z
	goto a
O:
	z = V
	goto P
M:
	X = W
	goto N
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aX&8 != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn21169(m, h, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = aY
	aa = aZ
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = 1
	aK = base.I64_extend_i32_s(aa-(a0+a1>>(uint(r)%32))+Z>>(uint(r)%32)) * F
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.I32_wrap_i64(int64(uint64(aK+aK>>63+32768)>>16)) + (a2 - b>>(uint(r)%32) + a3>>(uint(r)%32))
	goto n
Q:
	Z = v
	aa = k
	goto R
o:
	if 32 <= b {
		goto S
	}
	A = (f + 32) & -64
	if b <= 0 {
		goto T
	}
	ab = b + f
	ac = (ab + 32) & -64
	ad = A - f
	ae = 31
	af = ad >> (uint(ae) % 32)
	ag = ac - ab
	ah = ag >> (uint(ae) % 32)
	if uint32(ag^ah-ah) < uint32(ad^af-af) {
		goto U
	}
	ai = A
V:
	d = b
	e = ai
	goto b
S:
	d = 64
	e = (f + int32(uint32(b)>>1)) & -64
	goto b
T:
	d = b
	e = A
	goto b
U:
	ai = ac
	goto V
p:
	ak = aj
	goto q
r:
	i = ak
	goto s
t:
	C = i & 63
	if uint32(C) < 10 {
		d = i
		e = f
		goto b
	}
	an = i & 192
	if uint32(C) <= 31 {
		goto W
	}
	ao = 54
	if uint32(C) < uint32(ao) {
		goto X
	}
	ap = i
Y:
	d = ap
	e = f
	goto b
W:
	d = an | 10
	e = f
	goto b
X:
	ap = an | ao
	goto Y
u:
	aw = D
	goto v
w:
	s = ay
	goto x
y:
	aD = aA&aB | aC
	goto z
}
func Fn21559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, h, aQ, e, aR, aS, c, i, l, aT, O, aU, P, Q, t, o int32
	var u, v, R, S, w, T, U, V, W, X, Y, aV, Z, aa, x, p int32
	var y, z, ab, ac, A, ad, ae, af, ag, ah, ai, aW, aj, ak, B, q int32
	var C, D, al, am, E, an, ao, ap, aq, ar, as, aX, d, aY, aZ, a0 int32
	var g, at, a1, a2, a3, au, av, a4, aw, ax, a5, a6, ay, az, a7, a8 int32
	var aA, a9, ba, F, bb, aB, aC, j, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, G, aD, H, aE, bo, bp, bq, aF, aG, br, bs, aH int32
	var bt, f, k, aI, I, bu, bv, bw, aJ, bx, by, bz, bA, bB, aK, bC int32
	var bD, bE, n, J, bF, r, bG, bH, aL, bI, aM, bJ, aN, bK, bL, bM int32
	var bN, K, L, bO, bP, aO, s, N int32
	_, _, _, _, _ = bd, bg, bj, bm, bp
	aP = m.G0
	h = aP - 16
	m.G0 = h
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(c) {
		goto o
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(i != 91)&base.B2i32(9 < uint32((i-48)&255)) == 0 {
		goto p
	}
	if uint32(e) <= uint32(c+17) {
		goto f
	}
	P = 8667901
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Q == 0 {
		goto q
	}
	t = c + 1
	o = P
	u = 15
	v = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(u == R)|(base.B2i32(v != S)|base.B2i32(S == R)) != 0 {
		V = o
		W = v
		goto s
	}
	w = 1
	T = o + w
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U != 0 {
		t = t + w
		o = T
		u = u - w
		v = U
		goto r
	}
	V = T
	W = 0
s:
	X = V
	Y = W
t:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y-aV != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 2
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
g:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(a0) {
		goto b
	}
	g = l1 + 92
	at = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if at == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn20724(m, l, at)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn20724(m, l, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if av == au {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = d
	aw = 0
	ax = h + 12
	m.StepsLeft = b - 1
	a5 = Fn20780(m, l, 2, aw, d, aw, ax)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = a5
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ay != 0 {
		N = ay
		goto d
	}
	az = 0
	m.StepsLeft = b - 1
	a7 = Fn20780(m, l, 4, az, d, az, ax)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a7
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aA != 0 {
		N = aA
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	F = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, g, d, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	if F != 0 {
		N = F
		goto d
	}
	if d <= 0 {
		goto i
	}
	aB = d & 3
	aC = 0
	if 4 <= uint32(d) {
		goto u
	}
	aD = aC
v:
	H = aD
	aE = aB
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, H, 8673079, 8)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		H = H + aF
		aE = aG
		goto w
	}
i:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(aH) {
		s = c
		goto e
	}
	bt = base.B2i32(i == 91)
	f = aH
	k = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aI - 93 {
	case 0:
		goto y
	default:
	case 7:
		goto z
	}
c:
	aJ = 0
	if base.B2i32(bt == aJ)&base.B2i32(9 < uint32((aI-48)&255)) == aJ {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bE != 0 {
		goto b
	}
	K = f
	L = k
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aO) < uint32(e) {
		f = aO
		k = L
		goto x
	}
	s = K
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 1
	goto b
p:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 91 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	O = m.T0[aT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 257 {
		d = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	d = 256
	goto g
f:
	if uint32(e) <= uint32(c+15) {
		goto k
	}
	Z = 8667736
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto C
	}
	x = c + 1
	p = Z
	y = 13
	z = aa
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(y == ab)|(base.B2i32(z != ac)|base.B2i32(ac == ab)) != 0 {
		af = p
		ag = z
		goto E
	}
	A = 1
	ad = p + A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ae != 0 {
		x = x + A
		p = ad
		y = y - A
		z = ae
		goto D
	}
	af = ad
	ag = 0
E:
	ah = af
	ai = ag
F:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai-aW != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 4
	goto b
q:
	X = P
	Y = 0
	goto t
k:
	if uint32(e) <= uint32(c+18) {
		goto l
	}
	aj = 8667918
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 0 {
		goto G
	}
	B = c + 1
	q = aj
	C = 16
	D = ak
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(C == al)|(base.B2i32(D != am)|base.B2i32(am == al)) != 0 {
		ap = q
		aq = D
		goto I
	}
	E = 1
	an = q + E
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao != 0 {
		B = B + E
		q = an
		C = C - E
		D = ao
		goto H
	}
	ap = an
	aq = 0
I:
	ar = ap
	as = aq
J:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-aX != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 3
	goto b
C:
	ah = Z
	ai = 0
	goto F
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 162
	goto b
G:
	ar = aj
	as = 0
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	goto b
u:
	j = aC
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 8673079, 8)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+1, 8673079, 8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+2, 8673079, 8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+3, 8673079, 8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = j + 4
	if G != d&-4 {
		j = G
		goto K
	}
	if aB == 0 {
		goto i
	}
	aD = G
	goto v
y:
	s = f + 1
	goto e
z:
	I = f + 3
	if uint32(e) <= uint32(I) {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bu != 101 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bv != 102 {
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bw {
	case 0, 9, 10, 12, 13, 32:
		s = I
		goto e
	default:
		goto c
	}
m:
	if uint32(e) <= uint32(n+2) {
		goto n
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(bF != 47)|base.B2i32(d <= k) != 0 {
		goto n
	}
	r = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(aL) {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bI != 0 {
		goto b
	}
	aM = aL - r
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	aN = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, J, r, aM+1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aN
	if aN != 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+J<<2)))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+aM))) = uint8(bN)
	K = r
	L = k + 1
	goto j
A:
	if i == 91 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != aK {
		n = aK
		J = by
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
L:
	n = f
	J = k
	goto m
n:
	if i != 91 {
		K = n
		L = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
}
func Fn21609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aN, d, aO, h, di, dj, dk, dl, R, dm, aP, aQ, S, T, aR int32
	var U, aS, aT, aU, aV, u, aW, aX, V, aY, aZ, a0, W, a1, a2, a3 int32
	var e, f, dn, do, dp, dq, c, v, w, a4, x, a5, a6, y, X, a7 int32
	var a8, a9, ba, bb, bc, bd, z, be, bf, Y, Z, bg, bh, bi, aa, bj int32
	var bk, q, bl, bm, ab, ac, bn, ad, bo, bp, bq, br, A, bs, bt, ae int32
	var bu, bv, bw, bx, by, bz, bA, af, bB, bC, bD, bE, ag, bF, B, bG int32
	var bH, dr, bI, bJ, ah, bK, bL, ai, bM, bN, C, aj, bO, ak, bP, bQ int32
	var D, bR, bS, bT, bU, bV, al, bW, bX, bY, bZ, k, b0, b1, b2, b3 int32
	var am, b4, b5, b6, b7, E, b8, b9, ca, an, cb, ao, ap, cc, cd, aq int32
	var ce, cf, ar, cg, ch, as, r, F, ci, at, au, cj, ds, ck, cl, cm int32
	var cn, co, cp, cq, l, n, cr, dt, G, av, du, cs, dv, ct, dw, cu int32
	var cv, H, cw, aw, ax, cx, cy, ay, cz, cA, az, cB, cC, cD, s, I int32
	var cE, aA, aB, cF, dx, cG, cH, cI, cJ, cK, cL, cM, o, p, cN, dy int32
	var J, aC, dz, cO, dA, cP, dB, cQ, cR, aD, aE, K, cS, cT, cU, aF int32
	var aG, cV, aH, cW, cX, cY, cZ, L, c0, c1, aI, c2, c3, c4, c5, c6 int32
	var c7, aJ, aK, dC, c8, c9, N, da, dD, db, aL, dc, dd, O, de, i int32
	var j, P, aM, dE, df, t, Q, dg, dh int32
	if l2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 0 {
		goto c
	}
	aN = g >> 31
	d = g ^ aN - aN
	aO = l3 ^ g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto h
	}
	a3 = h >> 31
	e = h ^ a3 - a3
	if uint32(d) < uint32(e) {
		goto i
	}
	f = d
j:
	dn = *(*int32)(unsafe.Add(b, uint32(l0)))
	if dn <= f {
		goto k
	}
	dq = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = dq
l:
	if uint32(e) < uint32(d) {
		goto m
	}
	v = d
n:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 <= aO^h {
		goto o
	}
	bL = 0
	ai = bL - h
	bM = int32(uint32(l2) >> 16)
	bN = l2 & 65535
	C = c
	aj = w
	bO = v
	ak = bL
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = *(*int32)(unsafe.Add(b, uint32(C)))
	bQ = *(*int32)(unsafe.Add(b, uint32(aj)))
	D = 16
	bR = int32(uint32(bQ) >> (uint(D) % 32))
	bS = bR * bN
	bT = 65535
	bU = bQ & bT
	bV = bU * bN
	al = bS + bU*bM + int32(uint32(bV)>>(uint(D)%32))
	bW = al<<(uint(D)%32) | bV&bT
	bX = bP - bW
	*(*int32)(unsafe.Add(b, uint32(C))) = bX - ak
	bY = bR * bM
	if uint32(al) < uint32(bS) {
		goto q
	}
	bZ = bY
r:
	k = int32(uint32(al)>>(uint(D)%32)) + bZ + base.B2i32(uint32(bP) < uint32(bW)) + base.B2i32(uint32(bX) < uint32(ak))
	b0 = 4
	b1 = bO - 1
	if b1 != 0 {
		C = C + b0
		aj = aj + b0
		bO = b1
		ak = k
		goto p
	}
	if uint32(d) <= uint32(e) {
		goto s
	}
	cw = *(*int32)(unsafe.Add(b, uint32(c)))
	if cw == 0 {
		goto t
	}
	cA = e
	az = c
	cB = cw
u:
	cC = 0
	*(*int32)(unsafe.Add(b, uint32(az))) = cC - cB
	cD = -1
	s = cA - 1
	if s == cC {
		aD = cD
		goto d
	}
	I = az + 4
	cE = s & 3
	if cE != 0 {
		goto v
	}
	cK = I
	cL = I
	cM = s
w:
	if 3 <= uint32(s-1) {
		goto x
	}
y:
	aD = cD
d:
	aE = e << 2
	K = c + aE
	cS = d - e
	cT = int32(uint32(l2) >> 16)
	cU = l2 & 65535
	aF = K
	aG = aE + w
	cV = cS
	aH = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = *(*int32)(unsafe.Add(b, uint32(aG)))
	cX = 65535
	cY = cW & cX
	cZ = cY * cU
	L = 16
	c0 = int32(uint32(cW) >> (uint(L) % 32))
	c1 = c0 * cU
	aI = c1 + cY*cT + int32(uint32(cZ)>>(uint(L)%32))
	c2 = cZ&cX + aH + aI<<(uint(L)%32)
	*(*int32)(unsafe.Add(b, uint32(aF))) = c2
	c3 = c0 * cT
	if uint32(aI) < uint32(c1) {
		goto A
	}
	c4 = c3
B:
	c5 = int32(uint32(aI)>>(uint(L)%32)) + c4 + base.B2i32(uint32(c2) < uint32(aH))
	c6 = 4
	c7 = cV - 1
	if c7 != 0 {
		aF = aF + c6
		aG = aG + c6
		cV = c7
		aH = c5
		goto z
	}
	aJ = k + aD
	if aJ != -1 {
		goto C
	}
	aK = 0
D:
	dC = *(*int32)(unsafe.Add(b, uint32(K)))
	c8 = aK + dC
	*(*int32)(unsafe.Add(b, uint32(K))) = c8
	if uint32(aK) <= uint32(c8) {
		aL = 0
		goto e
	}
	c9 = cS
	N = c + aE + 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	da = c9 - 1
	if da == 0 {
		aL = 1
		goto e
	}
	dD = *(*int32)(unsafe.Add(b, uint32(N)))
	db = dD + 1
	*(*int32)(unsafe.Add(b, uint32(N))) = db
	if db == 0 {
		c9 = da
		N = N + 4
		goto E
	}
	aL = 0
e:
	dc = aL + c5
	*(*int32)(unsafe.Add(b, uint32(c+f<<2))) = dc
	dd = f + base.B2i32(dc != 0)
	if aJ != -1 {
		i = dd
		j = ai
		goto a
	}
	O = K
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	de = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(O))) = de - 1
	if de == 0 {
		O = O + 4
		goto F
	}
	i = dd
	j = ai
a:
	P = i
	aM = i<<2 + c - 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(aM)))
	if dE != 0 {
		t = P
		Q = j
		goto b
	}
	df = 1
	if df < P {
		P = P - df
		aM = aM - 4
		goto G
	}
	t = 0
	Q = j
b:
	dg = 0
	if Q < dg {
		goto H
	}
	dh = t
I:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = dh
c:
	m.StepsLeft = a
	return
h:
	di = *(*int32)(unsafe.Add(b, uint32(l0)))
	if di <= d {
		goto J
	}
	dl = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	R = dl
K:
	dm = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aP = int32(uint32(l2) >> 16)
	aQ = l2 & 65535
	S = R
	T = dm
	aR = d
	U = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(T)))
	aT = 65535
	aU = aS & aT
	aV = aU * aQ
	u = 16
	aW = int32(uint32(aS) >> (uint(u) % 32))
	aX = aW * aQ
	V = aX + aU*aP + int32(uint32(aV)>>(uint(u)%32))
	aY = aV&aT + U + V<<(uint(u)%32)
	*(*int32)(unsafe.Add(b, uint32(S))) = aY
	aZ = aW * aP
	if uint32(V) < uint32(aX) {
		goto M
	}
	a0 = aZ
N:
	W = int32(uint32(V)>>(uint(u)%32)) + a0 + base.B2i32(uint32(aY) < uint32(U))
	a1 = 4
	a2 = aR - 1
	if a2 != 0 {
		S = S + a1
		T = T + a1
		aR = a2
		U = W
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(R+d<<2))) = W
	t = d + base.B2i32(W != 0)
	Q = aO
	goto b
J:
	m.StepsLeft = a - 1
	dj = Fn21648(m, l0, d+1)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		R = dj
		goto K
	}
O:
	m.StepsLeft = a
	return
M:
	a0 = aZ + 65536
	goto N
i:
	f = e
	goto j
k:
	m.StepsLeft = a - 1
	do = Fn21648(m, l0, f+1)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto O
	}
	c = do
	goto l
m:
	v = e
	goto n
o:
	a4 = v << 2
	x = c + a4
	a5 = int32(uint32(l2) >> 16)
	a6 = l2 & 65535
	y = c
	X = w
	a7 = v
	a8 = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(y)))
	ba = *(*int32)(unsafe.Add(b, uint32(X)))
	bb = 65535
	bc = ba & bb
	bd = bc * a6
	z = 16
	be = int32(uint32(ba) >> (uint(z) % 32))
	bf = be * a6
	Y = bf + bc*a5 + int32(uint32(bd)>>(uint(z)%32))
	Z = a9 + bd&bb + Y<<(uint(z)%32)
	bg = a8 + Z
	*(*int32)(unsafe.Add(b, uint32(y))) = bg
	bh = a5 * be
	if uint32(Y) < uint32(bf) {
		goto Q
	}
	bi = bh
R:
	aa = int32(uint32(Y)>>(uint(z)%32)) + bi + base.B2i32(uint32(Z) < uint32(a9)) + base.B2i32(uint32(bg) < uint32(Z))
	bj = 4
	bk = a7 - 1
	if bk != 0 {
		y = y + bj
		X = X + bj
		a7 = bk
		a8 = aa
		goto P
	}
	q = d - e
	if q == 0 {
		goto S
	}
	if 0 < q {
		goto T
	}
	bA = 0
	af = bA - q
	bB = bA
U:
	bC = *(*int32)(unsafe.Add(b, uint32(x)))
	bD = bC + aa
	*(*int32)(unsafe.Add(b, uint32(x))) = bD
	if uint32(bD) < uint32(bC) {
		goto V
	}
W:
	bJ = 0
X:
	ah = bJ + bB
	bK = af
Y:
	*(*int32)(unsafe.Add(b, uint32(x+bK<<2))) = ah
	t = f + base.B2i32(ah != 0)
	Q = h
	goto b
Q:
	bi = bh + 65536
	goto R
S:
	ah = aa
	bK = 0
	goto Y
T:
	bl = int32(uint32(l2) >> 16)
	bm = l2 & 65535
	ab = x
	ac = a4 + w
	bn = q
	ad = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = *(*int32)(unsafe.Add(b, uint32(ac)))
	bp = 65535
	bq = bo & bp
	br = bq * bm
	A = 16
	bs = int32(uint32(bo) >> (uint(A) % 32))
	bt = bs * bm
	ae = bt + bq*bl + int32(uint32(br)>>(uint(A)%32))
	bu = br&bp + ad + ae<<(uint(A)%32)
	*(*int32)(unsafe.Add(b, uint32(ab))) = bu
	bv = bs * bl
	if uint32(ae) < uint32(bt) {
		goto aa
	}
	bw = bv
ab:
	bx = int32(uint32(ae)>>(uint(A)%32)) + bw + base.B2i32(uint32(bu) < uint32(ad))
	by = 4
	bz = bn - 1
	if bz != 0 {
		ab = ab + by
		ac = ac + by
		bn = bz
		ad = bx
		goto Z
	}
	af = q
	bB = bx
	goto U
aa:
	bw = bv + 65536
	goto ab
V:
	bE = 0 - g
	if bE < g {
		goto ac
	}
	ag = bE
ad:
	if uint32(ag) < uint32(e) {
		goto ae
	}
	bF = e
af:
	B = bF<<2 + c + 4
	bG = af
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = bG - 1
	if bH == 0 {
		bJ = 1
		goto X
	}
	dr = *(*int32)(unsafe.Add(b, uint32(B)))
	bI = dr + 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bI
	if bI == 0 {
		B = B + 4
		bG = bH
		goto ag
	}
	goto W
ac:
	ag = g
	goto ad
ae:
	bF = ag
	goto af
q:
	bZ = bY + 65536
	goto r
s:
	if e != d {
		goto ah
	}
	if k != 0 {
		an = k
		goto f
	}
	i = f
	j = h
	goto a
f:
	cb = *(*int32)(unsafe.Add(b, uint32(c)))
	if cb == 0 {
		goto ai
	}
	cf = cb
	ar = c
	cg = f
aj:
	ch = 0
	*(*int32)(unsafe.Add(b, uint32(ar))) = ch - cf
	as = 1
	r = cg - as
	if r == ch {
		H = as
		goto g
	}
	F = ar + 4
	ci = r & 3
	if ci != 0 {
		goto ak
	}
	co = F
	cp = F
	cq = r
al:
	if 3 <= uint32(r-1) {
		goto am
	}
an:
	H = as
g:
	*(*int32)(unsafe.Add(b, uint32(c+f<<2))) = an - H
	i = f + base.B2i32(H != an)
	j = ai
	goto a
ah:
	b2 = c + d<<2
	b3 = *(*int32)(unsafe.Add(b, uint32(b2)))
	*(*int32)(unsafe.Add(b, uint32(b2))) = b3 - k
	if uint32(k) <= uint32(b3) {
		goto ao
	}
	am = 1
	b4 = e - d
	if b4 <= am {
		goto ap
	}
	b5 = b4
aq:
	b6 = 0 - g
	if b6 < g {
		goto ar
	}
	b7 = b6
as:
	E = b7<<2 + c + 4
	b8 = b5
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = b8 - 1
	if b9 == 0 {
		an = am
		goto f
	}
	ca = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(E))) = ca - 1
	if ca == 0 {
		E = E + 4
		b8 = b9
		goto at
	}
	i = f
	j = h
	goto a
ao:
	i = f
	j = h
	goto a
ap:
	b5 = am
	goto aq
ar:
	b7 = g
	goto as
ai:
	ao = c
	ap = f
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = 0
	*(*int32)(unsafe.Add(b, uint32(ao))) = cc
	if ap == 1 {
		H = cc
		goto g
	}
	cd = ap - 1
	aq = ao + 4
	ce = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ce == 0 {
		ao = aq
		ap = cd
		goto au
	}
	cf = ce
	ar = aq
	cg = cd
	goto aj
ak:
	at = F
	au = F
	cj = ci
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ds = *(*int32)(unsafe.Add(b, uint32(au)))
	*(*int32)(unsafe.Add(b, uint32(at))) = ds ^ -1
	ck = 4
	cl = at + ck
	cm = au + ck
	cn = cj - 1
	if cn != 0 {
		at = cl
		au = cm
		cj = cn
		goto av
	}
	co = cl
	cp = cm
	cq = r & -4
	goto al
am:
	l = co
	n = cp
	cr = cq
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = *(*int32)(unsafe.Add(b, uint32(n)))
	G = -1
	*(*int32)(unsafe.Add(b, uint32(l))) = dt ^ G
	av = 4
	du = *(*int32)(unsafe.Add(b, uint32(n+av)))
	*(*int32)(unsafe.Add(b, uint32(l+av))) = du ^ G
	cs = 8
	dv = *(*int32)(unsafe.Add(b, uint32(n+cs)))
	*(*int32)(unsafe.Add(b, uint32(l+cs))) = dv ^ G
	ct = 12
	dw = *(*int32)(unsafe.Add(b, uint32(n+ct)))
	*(*int32)(unsafe.Add(b, uint32(l+ct))) = dw ^ G
	cu = 16
	cv = cr - av
	if cv != 0 {
		l = l + cu
		n = n + cu
		cr = cv
		goto aw
	}
	goto an
t:
	aw = e
	ax = c
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = 0
	*(*int32)(unsafe.Add(b, uint32(ax))) = cx
	if aw == 1 {
		aD = cx
		goto d
	}
	cy = aw - 1
	ay = ax + 4
	cz = *(*int32)(unsafe.Add(b, uint32(ay)))
	if cz == 0 {
		aw = cy
		ax = ay
		goto ax
	}
	cA = cy
	az = ay
	cB = cz
	goto u
v:
	aA = I
	aB = I
	cF = cE
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dx = *(*int32)(unsafe.Add(b, uint32(aB)))
	*(*int32)(unsafe.Add(b, uint32(aA))) = dx ^ -1
	cG = 4
	cH = aA + cG
	cI = aB + cG
	cJ = cF - 1
	if cJ != 0 {
		aA = cH
		aB = cI
		cF = cJ
		goto ay
	}
	cK = cH
	cL = cI
	cM = s & -4
	goto w
x:
	o = cK
	p = cL
	cN = cM
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dy = *(*int32)(unsafe.Add(b, uint32(p)))
	J = -1
	*(*int32)(unsafe.Add(b, uint32(o))) = dy ^ J
	aC = 4
	dz = *(*int32)(unsafe.Add(b, uint32(p+aC)))
	*(*int32)(unsafe.Add(b, uint32(o+aC))) = dz ^ J
	cO = 8
	dA = *(*int32)(unsafe.Add(b, uint32(p+cO)))
	*(*int32)(unsafe.Add(b, uint32(o+cO))) = dA ^ J
	cP = 12
	dB = *(*int32)(unsafe.Add(b, uint32(p+cP)))
	*(*int32)(unsafe.Add(b, uint32(o+cP))) = dB ^ J
	cQ = 16
	cR = cN - aC
	if cR != 0 {
		o = o + cQ
		p = p + cQ
		cN = cR
		goto az
	}
	goto y
A:
	c4 = c3 + 65536
	goto B
C:
	aK = aJ
	goto D
H:
	dh = dg - t
	goto I
}
func Fn21677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var Y, Z, y, aa, ab, i, d, ac, z, ad, A, ae, e, j, k, af int32
	var l, ag, ah, ai, aj, ak, al, B, am, an, ao, C, n, ap, D, aq int32
	var ar, as, at, au, av, E, aw, ax, ay, az, aA, F, G, aB, H, o int32
	var I, br, p, aC, q, aD, aE, J, bs, aF, aG, f, a, aH, aI, r int32
	var g, aJ, K, aK, L, aL, h, s, t, aM, aN, u, aO, aP, aQ, aR int32
	var aS, aT, v, aU, N, O, P, w, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var Q, a3, a4, a5, R, a6, a7, a8, a9, S, T, ba, x, U, V, bb int32
	var bc, bd, be, bf, bg, bh, W, bi, bj, bk, bl, bm, bn, bo, X, bp int32
	var bq int32
	if l1 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(c, uint32(l0+l1<<2-4)))
	if uint32(l2) <= uint32(o) {
		goto f
	}
	I = l1 - 1
	if I == 0 {
		bq = o
		goto g
	}
	br = *(*int32)(unsafe.Add(c, uint32(l0+I<<2-4)))
	p = I
	aC = o
	q = br
h:
	if uint32(l2) < 256 {
		goto i
	}
	aD = 9
j:
	if uint32(l2) < 16777216 {
		goto k
	}
	aE = 25
l:
	if uint32(l2) < 65536 {
		goto m
	}
	J = aE
n:
	bs = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(l2)>>(uint(J)%32)))+uint32(_consts[160]))))
	aF = J + bs
	aG = aF - 1
	f = 33 - aF
	a = l2 << (uint(f) % 32)
	aH = int32(int64(a) ^ int64(int32(-1)))
	aI = 16
	r = int32(uint32(a) >> (uint(aI) % 32))
	g = base.I32_div_u_s(aH, r)
	aJ = 65535
	K = (aH-r*g)<<(uint(aI)%32) | aJ
	aK = a & aJ
	L = aK * g
	if uint32(L) <= uint32(K) {
		s = g
		t = K
		goto a
	}
	aL = g - 1
	h = int32(int64(K) + int64(a))
	if uint32(h) < uint32(a) {
		goto o
	}
	if uint32(L) <= uint32(h) {
		goto p
	}
	s = g - 2
	t = int32(int64(h) + int64(a))
a:
	aM = int32(int64(aC<<(uint(f)%32)) | int64(int32(uint32(q)>>(uint(aG)%32))))
	aN = t - L
	u = base.I32_div_u_s(aN, r)
	aO = (aN-u*r)<<16 | 65535
	aP = u * aK
	if uint32(aO) < uint32(aP) {
		goto q
	}
	v = u
r:
	aU = v | s<<16
	if p <= 1 {
		goto s
	}
	N = int32(uint32(aU) >> 16)
	O = v & 65535
	P = p<<2 + l0 - 8
	w = aM
	aV = q
	aW = p - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 16
	aY = int32(uint32(w) >> (uint(aX) % 32))
	aZ = aY * N
	a0 = aY * O
	a1 = w & 65535
	a2 = a1 * O
	Q = a0 + a1*N + int32(uint32(a2)>>(uint(aX)%32))
	if uint32(Q) < uint32(a0) {
		goto u
	}
	a3 = aZ
v:
	a4 = 16
	a5 = a2&65535 | Q<<(uint(a4)%32)
	R = *(*int32)(unsafe.Add(c, uint32(P)))
	a6 = int32(int64(aV<<(uint(f)%32)) | int64(int32(uint32(R)>>(uint(aG)%32))))
	a7 = a5 + a6
	a8 = (w+(a3+int32(uint32(Q)>>(uint(a4)%32)))^-1-base.B2i32(uint32(a7) < uint32(a5)))*a + a6
	if uint32(a7) < uint32(a8) {
		goto w
	}
	a9 = 0
x:
	S = a9 + a8
	if uint32(a) <= uint32(S) {
		goto y
	}
	T = S
z:
	ba = aW - 1
	if 0 < ba {
		P = P - 4
		w = T
		aV = R
		aW = ba
		goto t
	}
	x = T
	U = N
	V = O
	bb = R
A:
	bc = 16
	bd = int32(uint32(x) >> (uint(bc) % 32))
	be = bd * U
	bf = bd * V
	bg = x & 65535
	bh = bg * V
	W = bf + bg*U + int32(uint32(bh)>>(uint(bc)%32))
	if uint32(W) < uint32(bf) {
		goto B
	}
	bi = be
C:
	bj = 16
	bk = bh&65535 | W<<(uint(bj)%32)
	bl = bb << (uint(f) % 32)
	bm = int32(int64(bk) + int64(bl))
	bn = int32(int64((x+(bi+int32(uint32(W)>>(uint(bj)%32)))^-1-base.B2i32(uint32(bm) < uint32(bk)))*a) + int64(bl))
	if uint32(bm) < uint32(bn) {
		goto D
	}
	bo = 0
E:
	X = bo + bn
	if uint32(a) <= uint32(X) {
		goto F
	}
	bp = X
G:
	bq = int32(uint32(bp) >> (uint(f) % 32))
g:
	m.StepsLeft = b
	return bq
d:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int32)(unsafe.Add(c, uint32(l0+l1<<2-4)))
	if uint32(l2) <= uint32(Y) {
		goto H
	}
	Z = 0
I:
	y = Y - Z
	if l1 == 1 {
		H = y
		goto c
	}
	aa = l2 ^ -1
	ab = 16
	i = int32(uint32(l2) >> (uint(ab) % 32))
	d = base.I32_div_u_s(aa, i)
	ac = 65535
	z = (aa-d*i)<<(uint(ab)%32) | ac
	ad = l2 & ac
	A = d * ad
	if uint32(A) <= uint32(z) {
		j = d
		k = z
		goto b
	}
	ae = d - 1
	e = l2 + z
	if uint32(e) < uint32(l2) {
		goto J
	}
	if uint32(A) <= uint32(e) {
		goto K
	}
	j = d - 2
	k = l2 + e
b:
	af = k - A
	l = base.I32_div_u_s(af, i)
	ag = (af-l*i)<<16 | 65535
	ah = l * ad
	if uint32(ag) < uint32(ah) {
		goto L
	}
	B = l
M:
	if l1 < 2 {
		H = y
		goto c
	}
	am = B & 65535
	an = 16
	ao = int32(uint32(B|j<<(uint(an)%32)) >> (uint(an) % 32))
	C = l1<<2 + l0 - 8
	n = y
	ap = l1 - 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(c, uint32(C)))
	aq = 16
	ar = int32(uint32(n) >> (uint(aq) % 32))
	as = ar * ao
	at = ar * am
	au = n & 65535
	av = au * am
	E = at + au*ao + int32(uint32(av)>>(uint(aq)%32))
	if uint32(E) < uint32(at) {
		goto O
	}
	aw = as
P:
	ax = 16
	ay = D + (av&65535 | E<<(uint(ax)%32))
	az = D - (n+(aw+int32(uint32(E)>>(uint(ax)%32)))+base.B2i32(uint32(ay) < uint32(D))+1)*l2
	if uint32(ay) < uint32(az) {
		goto Q
	}
	aA = 0
R:
	F = aA + az
	if uint32(l2) <= uint32(F) {
		goto S
	}
	G = F
T:
	aB = ap - 1
	if 0 < aB {
		C = C - 4
		n = G
		ap = aB
		goto N
	}
	H = G
c:
	m.StepsLeft = b
	return H
H:
	Z = l2
	goto I
J:
	j = ae
	k = e
	goto b
K:
	j = ae
	k = e
	goto b
L:
	ai = -1
	aj = l2 + ag
	if uint32(aj) < uint32(ah) {
		goto U
	}
	ak = ai
V:
	if uint32(aj) < uint32(l2) {
		goto W
	}
	al = ak
X:
	B = l + al
	goto M
U:
	ak = -2
	goto V
W:
	al = ai
	goto X
O:
	aw = as + 65536
	goto P
Q:
	aA = l2
	goto R
S:
	G = F - l2
	goto T
f:
	p = l1
	aC = 0
	q = o
	goto h
i:
	aD = 1
	goto j
k:
	aE = 17
	goto l
m:
	J = aD
	goto n
o:
	s = aL
	t = h
	goto a
p:
	s = aL
	t = h
	goto a
q:
	aQ = -1
	aR = int32(int64(aO) + int64(a))
	if uint32(aR) < uint32(aP) {
		goto Y
	}
	aS = aQ
Z:
	if uint32(aR) < uint32(a) {
		goto aa
	}
	aT = aS
ab:
	v = u + aT
	goto r
Y:
	aS = -2
	goto Z
aa:
	aT = aQ
	goto ab
s:
	x = aM
	U = int32(uint32(aU) >> 16)
	V = v & 65535
	bb = q
	goto A
u:
	a3 = aZ + 65536
	goto v
w:
	a9 = a
	goto x
y:
	T = S - a
	goto z
B:
	bi = be + 65536
	goto C
D:
	bo = a
	goto E
F:
	bp = X - a
	goto G
}
func Fn22667(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var av, B, aw, ax, C, ac, be, ad, bf, v, bg, S, w, j, T, q int32
	var x, ae, y, af, ay, az, ag, D, z, E, F, aA, r, aB, aC, aD int32
	var ah, ai, aE, aF, aG, aH, aI, aJ, aj, U, V, ak, aK, al, aL, aM int32
	var aN, f, b, h, A, c, d, g, s, G, W, aO, i, aP, aQ, aR int32
	var bh, aS, aT, aU, aV, aW, bi, aX, aY, aZ, bj, a0, a1, bk, a2, X int32
	var am, a3, a4, an, a5, bl, a6, t, k, l, n, o, p, a7, a8, a9 int32
	var ba, bb, H, I, J, K, L, N, O, P, u, Y, Q, Z, R, aa int32
	var ab, bm, bn, bc, bd, ao, ap, aq, ar, as, at, au int32
	av = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+36)))
	if aw != 0 {
		goto i
	}
	ax = av
j:
	C = B + 37
	ac = *(*int32)(unsafe.Add(a, uint32(B)+44))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = ax
	w = be
	j = bg
	T = aw
	q = bf
	x = ac
	ae = base.B2i32(ac&16777216 == 0)
	y = int32(uint32(ac) >> 16)
	af = av
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if ae == 0 {
		goto k
	}
	if uint32(v) <= uint32(j) {
		goto l
	}
	aN = 0
	f = S
	b = w
	h = j
	A = T
	c = q
	d = x
	g = y
	s = af
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(ad) <= uint32(c) {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(C+A&255))) = uint8(G)
	W = A + 1
	if 125 < uint32(G) {
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[161]))))
	i = base.I32_extend8_s(aO)
	aP = 253
	if aO&aP != aP {
		goto p
	}
	aQ = i
q:
	aR = 255
	if g&aR == aR {
		goto r
	}
	aS = 16777216
	aT = 12
	if d&65535 != 0 {
		goto s
	}
	aU = 0
	if aQ&255 == 253 {
		goto t
	}
	ap = b
	aq = h
	ar = c
	as = aU
	at = s
	au = g
e:
	S = at
	w = ap
	j = aq
	T = A
	q = ar
	x = as
	ae = 0
	y = au
	af = s
	goto d
i:
	ax = -1
	goto j
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bm {
		ao = u
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bn == 0 {
		ao = u
		goto f
	}
	if R&65535 != 0 {
		goto u
	}
	bc = 0
v:
	if Q == v {
		goto w
	}
	bd = u
x:
	ao = bd
f:
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = R&65535 | (aa&255<<16 | ab)
	m.StepsLeft = e
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	u = H
	Y = I
	Q = J
	Z = K
	R = L
	aa = N
	ab = O
	goto c
k:
	ay = v - j
	az = (ad - q) >> 1
	if ay < az {
		goto y
	}
	ag = az
z:
	if 0 < ag {
		goto A
	}
	aH = w
	aI = j
	aJ = q
B:
	aj = aH
	U = aI
	V = aJ
	ak = 0
C:
	aK = 16777216
	if base.B2i32(uint32(V) < uint32(ad))|base.B2i32(uint32(v) <= uint32(U)) != 0 {
		u = ak
		Y = aj
		Q = U
		Z = V
		R = x
		aa = y
		ab = aK
		goto c
	}
	H = ak
	I = aj
	J = U
	K = V
	L = x
	N = y
	O = aK
	P = 15
	goto b
D:
	al = 1
	aL = 0
	aM = D + al
	S = aM
	w = z
	j = E + al
	T = aL
	q = F
	x = aL
	ae = al
	y = 255
	af = aM
	goto d
y:
	ag = ay
	goto z
A:
	D = S
	z = w
	E = j
	F = q
	aA = ag + 1
E:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(r != 92)&base.B2i32(uint32((r-32)&255) < 94) == 0 {
		goto F
	}
	if r == 43 {
		goto D
	}
G:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(r)
	if z != 0 {
		goto H
	}
	aD = D
	ah = 0
I:
	ai = 1
	aE = E + ai
	aF = F + 2
	aG = aA - ai
	if ai < aG {
		D = aD
		z = ah
		E = aE
		F = aF
		aA = aG
		goto E
	}
	aH = ah
	aI = aE
	aJ = aF
	goto B
F:
	if int32(1)<<(uint(r)%32)&9728 != 0 {
		goto J
	}
	aB = 0
K:
	if aB != 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aC = 1
	aj = z
	U = E + aC
	V = F
	ak = aC
	goto C
J:
	aB = base.B2i32(uint32(r) <= 13)
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = D
	aD = D + 1
	ah = z + 4
	goto I
l:
	u = T
	Y = w
	Q = j
	Z = q
	R = x
	aa = y
	ab = 0
	goto c
g:
	H = W
	I = b
	J = a8
	K = c
	L = a9
	N = g
	O = ba
	P = bb
	goto b
t:
	a8 = h + 1
	a9 = aU
	ba = aS
	bb = aT
	goto g
L:
	u = p
	Y = k
	Q = v
	Z = l
	R = n
	aa = o
	ab = aN
	goto c
n:
	H = A
	I = b
	J = h
	K = c
	L = d
	N = g
	O = aN
	P = 15
	goto b
p:
	if 0 <= i {
		goto M
	}
	a3 = 1
	a4 = s + a3
	an = h + a3
	a5 = 255
	if g&a5 == a5 {
		goto N
	}
	if d&65535 == 0 {
		goto O
	}
	a8 = an
	a9 = d
	ba = 16777216
	bb = 12
	goto g
o:
	aQ = 253
	goto q
r:
	bh = 43
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bh)
	H = 1
	I = b
	J = h
	K = c
	L = d
	N = 255
	O = 16777216
	P = 12
	goto b
s:
	H = A
	I = b
	J = h
	K = c
	L = d
	N = g
	O = aS
	P = aT
	goto b
a:
	a7 = h + 1
	if a7 != v {
		f = t
		b = k
		h = a7
		A = p
		c = l
		d = n
		g = o
		s = aV
		goto m
	}
	goto L
h:
	t = f
	k = b
	l = c
	n = i
	o = 1
	p = W
	goto a
M:
	aV = s + 1
	aW = g & 255
	switch aW {
	case 0:
		goto h
	case 1, 3, 4, 6:
		goto P
	case 2:
		goto Q
	case 5:
		goto R
	case 7:
		goto S
	default:
	}
	if aW == 255 {
		goto h
	}
	t = f
	k = b
	l = c
	n = d
	o = g
	p = W
	goto a
S:
	bk = d<<6 | i
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	a2 = c + 2
	if b == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	am = 0
	t = aV
	k = b + 4
	l = a2
	n = am
	o = am
	p = am
	goto a
R:
	bj = d<<2 | int32(uint32(i)>>4)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	if b != 0 {
		goto U
	}
	a0 = f
	a1 = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(G)
	t = a0
	k = a1
	l = c + 2
	n = i & 15
	o = 6
	p = 1
	goto a
Q:
	bi = d<<4 | int32(uint32(i)>>2)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bi)
	if b != 0 {
		goto W
	}
	aX = f
	aY = 0
X:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(G)
	aZ = 3
	t = aX
	k = aY
	l = c + 2
	n = i & aZ
	o = aZ
	p = 1
	goto a
P:
	t = f
	k = b
	l = c
	n = d&65535<<6 | i
	o = g + 1
	p = W
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = s
	aY = b + 4
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	a0 = s
	a1 = b + 4
	goto V
T:
	X = 0
	t = f
	k = X
	l = a2
	n = X
	o = X
	p = X
	goto a
N:
	bl = 43
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bl)
	if b != 0 {
		goto Y
	}
	a6 = 0
Z:
	ap = a6
	aq = an
	ar = c + 2
	as = d
	at = a4
	au = 255
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f - 1
	a6 = b + 4
	goto Z
O:
	ap = b
	aq = an
	ar = c
	as = 0
	at = a4
	au = g
	goto e
u:
	bc = u
	goto v
w:
	bd = bc
	goto x
}
func Fn22887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, cP, c, cQ, cR, cS, D, h, i, at, X, au, E, bw, av, aw int32
	var F, bx, by, bz, bA, ax, ay, az, Y, aA, aB, d, bB, cT, aC, aD int32
	var aE, Z, cU, aF, cV, bC, aG, bD, aH, aa, cW, G, H, bE, aI, bF int32
	var aJ, ab, cX, I, J, bG, aK, bH, aL, ac, cY, v, j, ad, bI, K int32
	var aM, e, f, w, bJ, bK, bL, x, bM, cZ, c0, bN, ae, L, aN, y int32
	var bO, c1, N, aO, bP, bQ, bR, z, bS, c2, c3, bT, af, O, aP, aQ int32
	var aR, bU, aS, aT, aU, aV, aW, aX, bV, ag, aY, aZ, bW, bX, bY, a0 int32
	var a1, bZ, b0, b1, a2, a3, a4, ah, a5, A, k, l, n, o, p, q int32
	var r, c4, b2, b3, b4, a6, b5, ai, c5, a7, c6, b6, b7, b8, aj, a8 int32
	var a9, b9, ca, ba, bb, cb, cc, cd, ak, bc, ce, c7, cf, bd, be, cg int32
	var ch, bf, ci, cj, ck, al, bg, am, cl, bh, cm, bi, cn, c8, co, c9 int32
	var bj, da, db, cp, B, cq, dc, cr, dd, P, cs, de, bk, bl, df, ct int32
	var bm, cu, bn, an, dg, Q, R, cv, bo, cw, bp, ao, dh, S, T, cx int32
	var bq, cy, br, ap, di, s, C, cz, g, cA, bs, U, cB, cC, cD, t int32
	var dj, cE, dk, dl, cF, aq, V, cG, cH, cI, dm, dn, bt, ar, cJ, cK int32
	var do, cL, cM, bu, cN, bv, u, dp, cO, W int32
	as = 0
	cP = m.G0
	c = cP - 368
	m.G0 = c
	cQ = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	cR = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	cS = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+2)))
	D = as
	h = c + 288
	i = c + 208
	at = as
	X = as
	au = cQ + (l0 + cR + cS<<16)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if 12 <= uint32(at&65535) {
		goto w
	}
	if 191 < uint32(E) {
		goto x
	}
	av = int32(uint32(E&240) >> 4)
y:
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(av)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	aw = D + av
	F = E & 15
	if 11 < uint32(F) {
		goto z
	}
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(F)
	*(*uint16)(unsafe.Add(b, uint32(h)+2)) = uint16(aw)
	by = 4
	ax = aw + F
	ay = i + by
	az = F
	Y = X + 2
	aA = h + by
i:
	aB = au + 1
	if uint32(Y&65535) < 32 {
		D = ax
		h = aA
		i = ay
		at = az
		X = Y
		au = aB
		goto v
	}
	if l4 != 0 {
		goto A
	}
	if l3 < l2 {
		W = 1
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l5)))
	cq = l0 + 18
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	dd = base.B2i32(l6 == 2)
	P = l2
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = P << 1 & 62
	de = int32(*(*uint16)(unsafe.Add(b, uint32(cs+(c+288)))))
	bk = aB + de
	bl = int32(*(*uint16)(unsafe.Add(b, uint32(c+208+cs))))
	if l6&-3 == 0 {
		s = bl
		C = bk
		goto e
	}
	if 60 <= uint32(cr) {
		goto C
	}
D:
	if bl&65535 == 0 {
		goto E
	}
	ct = bl
	bm = bk
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = 1
	bn = bm + cu
	an = ct - cu
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if dg == 59 {
		Q = an
		R = bn
		goto j
	}
	if an&65535 != 0 {
		ct = an
		bm = bn
		goto F
	}
	Q = an
	R = bn
j:
	if l6 < 2 {
		s = Q
		C = R
		goto e
	}
	if Q&65535 == 0 {
		goto G
	}
	cv = Q
	bo = R
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = 1
	bp = bo + cw
	ao = cv - cw
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if dh == 59 {
		S = ao
		T = bp
		goto k
	}
	if ao&65535 != 0 {
		cv = ao
		bo = bp
		goto H
	}
	S = ao
	T = bp
k:
	if l6 == 2 {
		s = S
		C = T
		goto e
	}
	if S&65535 == 0 {
		goto I
	}
	cx = S
	bq = T
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = 1
	br = bq + cy
	ap = cx - cy
	di = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if di == 59 {
		s = ap
		C = br
		goto e
	}
	if ap&65535 != 0 {
		cx = ap
		bq = br
		goto J
	}
	s = ap
	C = br
e:
	if s&65535 == 0 {
		u = B
		goto a
	}
	cz = s
	g = B
	cA = C
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = cz
	U = cA
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 1
	cC = U + cB
	cD = bs - cB
	t = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if uint32(cr) <= uint32(t) {
		goto M
	}
	cE = int32(*(*uint16)(unsafe.Add(b, uint32(cq+t<<1))))
	if cE == 65534 {
		goto N
	}
	aq = cC
	V = cD
	cG = cE
O:
	cH = 65535
	cI = cG & cH
	if cI != cH {
		goto P
	}
	if t != 59 {
		goto Q
	}
	if dd&base.B2i32(g == B) == 0 {
		u = g
		goto a
	}
	dn = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if dn != 65535 {
		goto R
	}
	if V&65535 != 0 {
		bs = V
		U = aq
		goto L
	}
	u = B
a:
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if dp != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5)+4)) = P
	W = 0
f:
	m.G0 = c + 368
	m.StepsLeft = a
	return W
x:
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	bz = E&63 + 12
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bz)
	bA = 2
	ax = D + bz
	ay = i + bA
	az = 0
	Y = X + 1
	aA = h + bA
	goto i
w:
	bw = 4
	av = at<<(uint(bw)%32)&48 | int32(uint32(E&240)>>(uint(bw)%32)) + 12
	goto y
z:
	bx = 2
	ax = aw
	ay = i + bx
	az = F
	Y = X + 1
	aA = h + bx
	goto i
A:
	if l2 <= l3 {
		goto S
	}
T:
	W = 1
	goto f
U:
	W = 0
	goto f
S:
	d = l2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = d << 1 & 62
	cT = int32(*(*uint16)(unsafe.Add(b, uint32(bB+(c+288)))))
	aC = aB + cT
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(c+208+bB))))
	aE = 200
	Z = 0
	cU = *(*int32)(unsafe.Add(b, uint32(l0)))
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if l6&-3 == Z {
		v = aC
		j = aD
		goto b
	}
	if uint32(aF) < 60 {
		goto l
	}
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if cV == 65535 {
		goto l
	}
	p = c
	q = aE
	r = Z
c:
	if q&65535 != 0 {
		goto W
	}
X:
	b2 = r & 65535
	if base.B2i32(l6 != 2)|b2 == 0 {
		goto Y
	}
	bj = b2
Z:
	if bj != 0 {
		goto aa
	}
ab:
	cp = d + 1
	if l3+1 != cp {
		d = cp
		goto V
	}
	goto T
b:
	if j&65535 == 0 {
		p = c
		q = aE
		r = Z
		goto c
	}
	ad = l0 + 18
	bI = l0 + cU
	K = v
	aM = j
	e = c
	f = aE
	w = Z
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = 1
	bK = K + bJ
	bL = aM - bJ
	x = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if uint32(aF) <= uint32(x) {
		goto ad
	}
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(ad+x<<1))))
	if bM == 65534 {
		goto ae
	}
	ae = bK
	L = bL
	aN = bM
af:
	if aN != 65535 {
		goto ag
	}
	if x != 59 {
		goto ah
	}
	if w&65535|base.B2i32(l6 != 2) != 0 {
		p = e
		q = f
		r = w
		goto c
	}
	y = 0
	bO = 65535
	c1 = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if base.B2i32(L&bO == y)|base.B2i32(c1 != bO) != 0 {
		p = e
		q = f
		r = y
		goto c
	}
	N = ae
	aO = L
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = 1
	bQ = N + bP
	bR = aO - bP
	z = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if uint32(aF) <= uint32(z) {
		a2 = bQ
		a3 = bR
		a4 = z
		ah = y
		goto m
	}
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(ad+z<<1))))
	if bS == 65534 {
		goto aj
	}
	af = bQ
	O = bR
	aP = bS
ak:
	if aP != 65535 {
		aU = af
		aV = O
		aW = y
		aX = aP
		goto n
	}
	if z != 59 {
		aQ = af
		aR = O
		bU = z
		aS = y
		goto o
	}
	if O&65535 != 0 {
		N = af
		aO = O
		goto ai
	}
	p = e
	q = f
	r = y
	goto c
l:
	if aD == 0 {
		goto al
	}
	bC = aD
	aG = aC
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = 1
	aH = aG + bD
	aa = bC - bD
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cW == 59 {
		G = aH
		H = aa
		goto p
	}
	if aa&65535 != 0 {
		bC = aa
		aG = aH
		goto am
	}
	G = aH
	H = aa
p:
	if l6 < 2 {
		v = G
		j = H
		goto b
	}
	if H&65535 == 0 {
		goto an
	}
	bE = H
	aI = G
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = 1
	aJ = aI + bF
	ab = bE - bF
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if cX == 59 {
		I = aJ
		J = ab
		goto q
	}
	if ab&65535 != 0 {
		bE = ab
		aI = aJ
		goto ao
	}
	I = aJ
	J = ab
q:
	if l6 == 2 {
		v = I
		j = J
		goto b
	}
	if J&65535 == 0 {
		goto ap
	}
	bG = J
	aK = I
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	aL = aK + bH
	ac = bG - bH
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if cY == 59 {
		v = aL
		j = ac
		goto b
	}
	if ac&65535 != 0 {
		bG = ac
		aK = aL
		goto aq
	}
	v = aL
	j = ac
	goto b
al:
	G = aC
	H = 0
	goto p
an:
	I = G
	J = 0
	goto q
ap:
	v = I
	j = 0
	goto b
ar:
	p = l
	q = n
	r = o
	goto c
d:
	if k&65535 != 0 {
		K = A
		aM = k
		e = l
		f = n
		w = o
		goto ac
	}
	goto ar
m:
	if a4 == 59 {
		p = e
		q = f
		r = ah
		goto c
	}
	if f&65535 == 0 {
		goto as
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(a4)
	a5 = 1
	A = a2
	k = a3
	l = e + a5
	n = f - a5
	o = ah + a5
	goto d
ad:
	a2 = bK
	a3 = bL
	a4 = x
	ah = w
	goto m
ae:
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(K)+1)))
	c0 = int32(*(*uint16)(unsafe.Add(b, uint32(ad+x<<9+cZ<<1))))
	bN = 2
	ae = K + bN
	L = aM - bN
	aN = c0
	goto af
n:
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aX+bI))))
	if bV == 0 {
		A = aU
		k = aV
		l = e
		n = f
		o = aW
		goto d
	}
	ag = e
	aY = f
	aZ = aX + (bI + 1)
	bW = bV
	bX = aW
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY&65535 != 0 {
		goto au
	}
	a0 = ag
	a1 = 0
av:
	bZ = 1
	b0 = bX + bZ
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if b1 != 0 {
		ag = a0
		aY = a1
		aZ = aZ + bZ
		bW = b1
		bX = b0
		goto at
	}
	A = aU
	k = aV
	l = a0
	n = a1
	o = b0
	goto d
ag:
	aU = ae
	aV = L
	aW = w
	aX = aN
	goto n
o:
	if f&65535 == 0 {
		goto aw
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(bU)
	aT = 1
	A = aQ
	k = aR
	l = e + aT
	n = f - aT
	o = aS + aT
	goto d
ah:
	aQ = ae
	aR = L
	bU = x
	aS = w
	goto o
aj:
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(N)+1)))
	c3 = int32(*(*uint16)(unsafe.Add(b, uint32(ad+z<<9+c2<<1))))
	bT = 2
	af = N + bT
	O = aO - bT
	aP = c3
	goto ak
aw:
	A = aQ
	k = aR
	l = e
	n = 0
	o = aS + 1
	goto d
au:
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(bW)
	bY = 1
	a0 = ag + bY
	a1 = aY - bY
	goto av
as:
	A = a2
	k = a3
	l = e
	n = 0
	o = ah + 1
	goto d
W:
	c4 = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(c4)
	goto X
Y:
	if d < 64976 {
		goto r
	}
	b3 = 30
	if uint32(d) < 65008 {
		ai = b3
		goto h
	}
	if 1114111 < uint32(d) {
		goto r
	}
	b4 = 65534
	if d&b4 == b4 {
		ai = b3
		goto h
	}
r:
	m.StepsLeft = a - 1
	a6 = Fn22445(m, d)
	b = m.M
	a = m.StepsLeft
	if a6 == 18 {
		goto ax
	}
	if 32 < uint32(a6) {
		a7 = 8579903
		goto ay
	}
	ai = a6
h:
	c5 = *(*int32)(unsafe.Add(b, uint32(ai<<2)+uint32(_consts[162])))
	a7 = c5
ay:
	c6 = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(c6)
	b6 = c + 1
	b7 = 199
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if b8 != 0 {
		goto az
	}
	ak = b6
	bc = b7
	ce = 3
aA:
	if bc&65535 != 0 {
		goto aB
	}
	bd = ak
	be = 0
aC:
	if d != 0 {
		goto aD
	}
	al = 4
aE:
	if be&65535 == 0 {
		goto s
	}
	bg = d
	am = al
	cl = be
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = bg & 15
	if uint32(bh) < 10 {
		goto aG
	}
	cm = bh + 55
aH:
	*(*uint8)(unsafe.Add(b, uint32(am+(bd-1)))) = uint8(cm)
	bi = cl - 1
	cn = bg >> 4
	if base.B2i32(cn == 0)&base.B2i32(am < 2) != 0 {
		goto aI
	}
	if bi&65535 != 0 {
		bg = cn
		am = am - 1
		cl = bi
		goto aF
	}
aI:
	if bi&65535 == 0 {
		goto s
	}
	c8 = 62
	*(*uint8)(unsafe.Add(b, uint32(bd+al))) = uint8(c8)
s:
	co = (al + ce) & 65535
	c9 = 0
	*(*uint8)(unsafe.Add(b, uint32(c+co))) = uint8(c9)
	bj = co
	goto Z
ax:
	if d&-1024 == 55296 {
		goto aJ
	}
	b5 = 32
aK:
	ai = b5
	goto h
aJ:
	b5 = 31
	goto aK
az:
	aj = b6
	a8 = b7
	a9 = 1
	b9 = b8
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8&65535 != 0 {
		goto aM
	}
	ba = aj
	bb = 0
aN:
	cb = 1
	cc = a9 + cb
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(a7+cc&65535-cb))))
	if cd != 0 {
		aj = ba
		a8 = bb
		a9 = cc
		b9 = cd
		goto aL
	}
	ak = ba
	bc = bb
	ce = a9 + 3
	goto aA
aM:
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(b9)
	ca = 1
	ba = aj + ca
	bb = a8 - ca
	goto aN
aB:
	c7 = 45
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(c7)
	cf = 1
	bd = ak + cf
	be = bc - cf
	goto aC
aD:
	cg = 0
	ch = d
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = cg + 1
	ci = ch >> 4
	if ci != 0 {
		cg = bf
		ch = ci
		goto aO
	}
	cj = 4
	if uint32(bf) <= uint32(cj) {
		goto aP
	}
	ck = bf
aQ:
	al = ck
	goto aE
aP:
	ck = cj
	goto aQ
aG:
	cm = bh | 48
	goto aH
aa:
	m.StepsLeft = a - 1
	da = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l5, d, l6, c, bj)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto aR
	}
	if da == 0 {
		goto U
	}
	goto ab
aR:
	m.StepsLeft = a
	return 0
aS:
	W = cO
	goto f
g:
	cO = 1
	if l3 != P {
		P = P + cO
		goto B
	}
	goto aS
C:
	df = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if df != 65535 {
		u = B
		goto a
	}
	goto D
E:
	Q = 0
	R = bk
	goto j
G:
	S = 0
	T = R
	goto k
I:
	s = 0
	C = T
	goto e
aT:
	u = bu
	goto a
t:
	if bv&65535 != 0 {
		cz = bv
		g = bu
		cA = cN
		goto K
	}
	goto aT
u:
	bu = g + 1
	cN = cL
	bv = cM
	goto t
P:
	bt = cI + (l0 + dc)
	ar = g
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if cJ == 0 {
		bu = ar
		cN = aq
		bv = V
		goto t
	}
	cK = 1
	do = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if do == cJ {
		bt = bt + cK
		ar = ar + cK
		goto aU
	}
	goto g
M:
	if t == 59 {
		u = g
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t != dj {
		goto g
	}
	cL = cC
	cM = cD
	goto u
N:
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	dl = int32(*(*uint16)(unsafe.Add(b, uint32(cq+t<<9+dk<<1))))
	cF = 2
	aq = U + cF
	V = bs - cF
	cG = dl
	goto O
Q:
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t == dm {
		cL = aq
		cM = V
		goto u
	}
	goto g
R:
	u = B
	goto a
}
func Fn22902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var d, e, f int32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	m.StepsLeft = b - 1
	e = Fn22903(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return e
}
func Fn22903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, Z, aa, ab, r, ac, s, ad, ae, af, ag, ah, t, u int32
	var ai, aj, ak, d, al, f, am, an, ao, v, j, w, x, y, k, ap int32
	var z, A, B, h, aq, C, ar, D, l, as, at, au, av, aw, E, n int32
	var ax, ay, F, G, az, aA, aB, o, aC, aD, aE, c, aF, H, I, g int32
	var J, aG, aH, K, aI, L, N, aJ, aK, aL, aM, O, P, Q, R, i int32
	var S, p, aN, q, T, U, aO, V, aP, W, aQ, aR, aS, aT int32
	var aU int64
	X = m.G0
	e = X - 16
	m.G0 = e
	if l0 == l1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Y|Z != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aa&1 != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = Fn22899(m, l0, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	u = t << 2
	if u != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ak == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, 856)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677396
	*(*int32)(unsafe.Add(a, uint32(d)+852)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+848)) = am
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+260)))
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(ao)
	v = 4
	j = 256
	base.MemoryCopy(m, d+v, f+v, j)
	w = 264
	base.MemoryCopy(m, d+w, f+w, j)
	x = 520
	base.MemoryCopy(m, d+x, f+x, j)
	y = 776
	base.MemoryCopy(m, d+y, f+y, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if k == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap == 0 {
		goto e
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == z {
		goto n
	}
	F = k
	G = A
o:
	m.StepsLeft = b - 1
	Fn23376(m, G, F, e+12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA <= 0 {
		goto c
	}
p:
	m.StepsLeft = b - 1
	Fn22906(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s != 0 {
		goto s
	}
t:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ae)
	goto b
q:
	m.StepsLeft = b - 1
	Fn21885(m, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto r
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn23374(m, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, ai, aj, u)
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b - 1
	Fn22906(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	m.StepsLeft = b - 1
	Fn22906(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
c:
	if l2 != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aE == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn21883(m, 320)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	J = g + I
	m.StepsLeft = b - 1
	aG = Fn22902(m, c+I, J)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(aI)
	L = *(*int32)(unsafe.Add(a, uint32(g)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(g)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = aU
	N = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if J != N {
		goto v
	}
	O = aG
	P = H
	Q = L
w:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = O
	R = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = Q + R<<3
	if i <= 128 {
		goto x
	}
	m.StepsLeft = b - 1
	p = Fn21883(m, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = p
	if p != 0 {
		q = p
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V != 0 {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	Fn22907(m, l0, W, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aC == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23374(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
n:
	B = 0
	h = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if B < aq {
		n = B
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if C == 0 {
		goto A
	}
	D = 1
	m.StepsLeft = b - 1
	l = Fn23370(m, C, 14264, 14265, D, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at <= 0 {
		n = D
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
B:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E
	n = E
i:
	if n == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	F = ay
	G = ax
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto B
v:
	m.StepsLeft = b - 1
	aJ = Fn22912(m, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+160))
	O = aJ
	P = aM
	Q = aL
	goto w
g:
	T = R << 2
	U = q + T
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = T + U
	if i == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+164))
	base.MemoryCopy(m, q, aO, i)
	goto h
x:
	S = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = S
	q = S
	goto g
y:
	m.StepsLeft = b - 1
	Fn21885(m, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto z
}
func Fn22912(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, d, g, h int32
	var e int64
	_ = g
	m.StepsLeft = c - 1
	a = Fn21883(m, 152)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+20)) = uint8(d)
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 4294967321
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 25677588
	*(*int32)(unsafe.Add(b, uint32(a))) = 25677448
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 52
	m.StepsLeft = c - 1
	g = Fn22903(m, a, l0, d)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, g, U, r, z, V, A, aM, aN, aO, aP, B, aQ, C, j, aR int32
	var W, s, X, Y, D, aS, t, u, Z, k, aa, ab, ac, aT, aU, aV int32
	var ad, aW, ae, aX, E, e, l, F, aY, aZ, a0, c, h, af, a1, ag int32
	var ah, ai, aj, ak, G, al, a2, am, a3, H, a4, an, f, n, ao, o int32
	var I, v, a5, a6, a7, a8, a9, J, ap, ba, aq, bb, ar, as, at, p int32
	var K, L, N, au, O, bc, bd, be, bf, bg, P, av, bh, aw, bi, ax int32
	var Q, ay, d, az, aA, bj, aB, aC, w, i, aD, aE, bk, q, bl, aF int32
	var R, bm, bn, aG, bo, bp, bq, br, bs, aH, aI, x, bt, bu, bv, bw int32
	var bx, by, bz, bA, S, aJ, bB, bC, bD, bE, bF, aK, aL, T int32
	_ = aS
	y = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 == g {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aT == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	m.StepsLeft = b - 1
	ad = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aX <= 0 {
		goto c
	}
	E = ae
	e = y
	l = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	if l < F {
		c = F
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aY <= l {
		c = F
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+l<<2)))
	c = a0
g:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(h) < 32 {
		i = e
		goto b
	}
	af = base.B2i32(l3 <= g)
	if af == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = h >> 5
	if h < 0 {
		goto q
	}
	ai = ah
r:
	aj = ah
	ak = ag
	G = ai - 1
s:
	if h < 0 {
		goto t
	}
	al = aj
u:
	if uint32(G) < uint32(al) {
		goto v
	}
	H = 65535
w:
	if base.B2i32(af == 0)&base.B2i32(uint32(ad) < uint32(H)) != 0 {
		q = e
		goto f
	}
	if H != ad {
		i = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if an < 0 {
		goto x
	}
	f = an >> 5
y:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < l3 {
		goto z
	}
	at = n - l3
	if at < f {
		goto A
	}
	p = f
B:
	if p < 2 {
		d = p
		goto d
	}
	K = 1
	L = f<<(uint(K)%32) - 4
	N = f - 2
	au = p - K
	O = n - K
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l1, O)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if P < 0 {
		goto D
	}
	av = P >> 5
E:
	if uint32(N) < uint32(av) {
		goto F
	}
	ax = 65535
G:
	if ax != be {
		goto h
	}
	Q = 1
	ay = au - Q
	if ay != 0 {
		L = L - 2
		N = N - Q
		au = ay
		O = O - Q
		goto C
	}
	d = p
d:
	if l4 == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < l3 {
		goto H
	}
	aA = az - l3
I:
	if d != aA {
		goto i
	}
	m.StepsLeft = b
	return 1
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == 0 {
		goto J
	}
	A = U
K:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, A, 65535)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = aO
L:
	if aa == 0 {
		goto M
	}
	if l4 != 0 {
		goto N
	}
	ab = 2
O:
	m.StepsLeft = b
	return ab
P:
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 65535 < aQ {
		k = y
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = C - 1
	if C < 2 {
		k = j
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+C<<2-8)))
	if aR < 65536 {
		k = j
		goto e
	}
	W = int32(uint32(j) >> 1)
	if W == 0 {
		k = j
		goto e
	}
	s = W
	X = j
	Y = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(B+s<<2)))
	aS = base.B2i32(65535 < D)
	if 65535 < D {
		goto R
	}
	t = s
S:
	if 65535 < D {
		goto T
	}
	u = X
U:
	Z = int32(uint32(t+u) >> 1)
	if t != Z {
		s = Z
		X = u
		Y = t
		goto Q
	}
	k = u
e:
	aa = k & 1
	goto L
J:
	r = l0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if z == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if V == 0 {
		r = z + 4
		goto V
	}
	A = V
	goto K
a:
	m.StepsLeft = b
	return 0
R:
	t = Y
	goto S
T:
	u = s
	goto U
M:
	m.StepsLeft = b
	return 0
N:
	ab = 1
	goto O
c:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 <= R {
		x = R
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	m.StepsLeft = b - 1
	aG = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l1, R)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br == 0 {
		x = aH
		goto j
	}
	if uint32(aG) < 65536 {
		goto W
	}
	aI = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + aI
	T = 2
k:
	m.StepsLeft = b
	return T
Y:
	if q == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < l3 {
		goto Z
	}
	aF = 0 - q
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + aF
	m.StepsLeft = b
	return 2
f:
	goto Y
b:
	aD = l + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aD < bk {
		E = aE
		e = i
		l = aD
		goto o
	}
	q = i
	goto f
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = h >> 5
	ak = a1
	G = 0
	goto s
q:
	ai = ag
	goto r
t:
	al = ak
	goto u
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h&2 != 0 {
		goto ab
	}
	am = a2
ac:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+am))))
	H = a3
	goto w
ab:
	am = c + 6
	goto ac
x:
	f = a4
	goto y
h:
	d = 0
	goto d
z:
	ao = l3 - n
	if ao < f {
		goto ad
	}
	o = f
ae:
	if o < 2 {
		d = o
		goto d
	}
	I = 2
	v = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l1, v+n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if J < 0 {
		goto ag
	}
	ap = J >> 5
ah:
	if uint32(v) < uint32(ap) {
		goto ai
	}
	ar = 65535
aj:
	if a7 != ar&65535 {
		goto h
	}
	as = v + 1
	if as != o {
		I = I + 2
		v = as
		goto af
	}
	d = o
	goto d
ad:
	o = ao
	goto ae
ag:
	ap = a9
	goto ah
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J&2 != 0 {
		goto ak
	}
	aq = ba
al:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aq+I))))
	ar = bb
	goto aj
ak:
	aq = c + 6
	goto al
A:
	p = at
	goto B
D:
	av = bg
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P&2 != 0 {
		goto am
	}
	aw = bh
an:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aw+L))))
	ax = bi
	goto G
am:
	aw = c + 6
	goto an
i:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aB < 0 {
		goto ao
	}
	aC = aB >> 5
ap:
	if d != aC {
		i = e
		goto b
	}
	if e < d {
		goto aq
	}
	w = e
ar:
	if l3 <= g {
		goto as
	}
	if d < e {
		q = w
		goto f
	}
	i = w
	goto b
H:
	aA = l3 - az
	goto I
ao:
	aC = bj
	goto ap
aq:
	w = d
	goto ar
as:
	i = w
	goto b
Z:
	aF = q
	goto aa
j:
	if x <= l3 {
		aK = x
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l0, bv)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz == 0 {
		aK = S
		goto l
	}
	aJ = S - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	if S <= 0 {
		aL = 2
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+40))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF - base.B2i32(65535 < uint32(bD))
	T = 2
	goto k
W:
	aI = 1
	goto X
m:
	T = aL
	goto k
l:
	aL = base.B2i32(l3 == aK) & base.B2i32(l4 != 0)
	goto m
}
func Fn23077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cO, d, w, cP, a4, e, cQ, cR, cS, cT, cU, a5, a6, cV, cW, ab int32
	var a7, cX, cY, a8, ac, ad, cZ, c0, a9, ba, bb, c1, c2, c3, c4, c5 int32
	var G, c6, bc, bd, c7, c8, c9, da, H, be, db, dc, dd, de, df, dg int32
	var dh, bf, bg, bh, bi, di, dj, dk, dl, b, bj, x, dm, dn, ae, bk int32
	var do, dp, bl, dq, dr, ds, dt, af, bm, bn, du, dv, I, ag, l, bo int32
	var y, j, bp, J, dw, bq, ah, ai, aj, z, br, bs, ak, bt, al, n int32
	var am, an, dx, dy, bu, o, f, dz, bv, bw, bx, ao, by, dA, bz, ap int32
	var aq, bA, dB, bB, bC, dC, bD, dD, p, K, ar, as, bE, dE, bF, bG int32
	var dF, bH, dG, at, L, dH, bI, bJ, au, bK, bL, bM, A, av, bN, g int32
	var N, bO, bP, bQ, aw, ax, bR, dI, bS, dJ, bT, dK, q, ay, O, az int32
	var aA, bU, dL, bV, bW, dM, bX, dN, B, P, Q, bY, R, bZ, aB, dO int32
	var dP, dQ, dR, dS, dT, dU, aC, dV, aD, b0, dW, dX, b1, dY, dZ, d0 int32
	var d1, aE, b2, b3, d2, d3, S, aF, r, b4, C, k, b5, T, d4, b6 int32
	var aG, aH, aI, D, b7, b8, aJ, b9, aK, s, aL, aM, d5, d6, ca, t int32
	var h, d7, cb, cc, cd, aN, ce, d8, cf, aO, aP, cg, d9, ch, ci, ea int32
	var cj, eb, u, U, aQ, aR, ck, ec, cl, cm, ed, cn, ee, aS, V, ef int32
	var co, cp, aT, cq, cr, cs, E, aU, ct, i, W, cu, cv, cw, aV, aW int32
	var cx, eg, cy, eh, cz, ei, v, aX, X, aY, aZ, cA, ej, cB, cC, ek int32
	var cD, el, F, Y, Z, cE, aa, cF, a0, em, en, cG, a1, cH, eo, ep int32
	var eq, er, cI, cJ, es, cK, a2, et, cL, eu, ev, cM, ew, ex, ey, ez int32
	var eA, eB, eC, eD int32
	var cN, a3 int64
	_, _, _ = dg, dS, eC
	cO = m.G0
	d = cO - 768
	m.G0 = d
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(uint32(w) < 32)|w&17 == 0 {
		goto D
	}
E:
	m.G0 = d + 768
	m.StepsLeft = c
	return l0
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = base.I32_extend16_s(w)
	if a4 < 0 {
		goto F
	}
	e = a4 >> 5
G:
	if w&8 != 0 {
		goto H
	}
	if w&4 == 0 {
		goto I
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 25677816
	if cT != 1 {
		goto j
	}
J:
	if 59 <= e {
		goto k
	}
	a5 = 0
K:
	a6 = l0 + 6
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cW&2 != 0 {
		goto L
	}
	ab = cV
M:
	if e <= 0 {
		goto l
	}
	a7 = e << 1
	if a7 == 0 {
		goto l
	}
	base.MemoryCopy(m, d - -64, ab, a7)
l:
	if a5 == 0 {
		goto N
	}
	ac = 29
	ad = 0
	m.StepsLeft = c - 1
	cZ = Fn23011(m, l0, ac, ac, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
	a9 = a6
	ba = ac
O:
	if l3 != 0 {
		goto P
	}
Q:
	m.StepsLeft = c - 1
	G = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, a9, ba, d - -64, e, 0, d+764)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if bc <= 0 {
		goto R
	}
	if bc == 15 {
		cG = d - -64
		a1 = G
		goto m
	}
S:
	m.StepsLeft = c - 1
	Fn23005(m, l0)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	eC = Fn23022(m, d+700)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto E
F:
	e = cP
	goto G
g:
	m.StepsLeft = c - 1
	Fn21887(m, d+472)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn23005(m, l0)
	a = m.M
	c = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto g
o:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if ey <= 0 {
		goto g
	}
	goto n
m:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = cH
	m.StepsLeft = c - 1
	eo = Fn23011(m, l0, a1, a1, cH, d+472, 1)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cI = er & 2
	if cI != 0 {
		goto T
	}
	cJ = eq
U:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cI != 0 {
		goto V
	}
	cK = es
W:
	m.StepsLeft = c - 1
	a2 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, cJ, cK, cG, e, 0, d+764)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+472))
	if cL != 0 {
		goto X
	}
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if 0 < ev {
		goto S
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a2 <= 1023 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	ex = cM | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ex)
	goto b
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+480)) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = d + 496
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = cN
	if da&2 != 0 {
		goto aa
	}
	H = c9
ab:
	if l3 != 0 {
		goto ac
	}
ad:
	m.StepsLeft = c - 1
	dg = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2|16384, l3, d - -64, 200, H, e, d+472, d+764)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if bf <= 0 {
		goto ae
	}
	if bf != 15 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+484))
	m.StepsLeft = c - 1
	Fn21887(m, d+472)
	a = m.M
	c = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cG = H
	a1 = em + e
	goto m
j:
	if 28 < e {
		goto k
	}
	a5 = 1
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 25677816
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 25677816
	goto J
L:
	ab = a6
	goto M
N:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cY&2 != 0 {
		goto af
	}
	a8 = cX
ag:
	a9 = ab
	ba = a8
	goto O
af:
	a8 = 29
	goto ag
a:
	m.StepsLeft = c
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(d)+696)) = d - -64
	bb = d + 700
	m.StepsLeft = c - 1
	Fn23015(m, bb, 0, d+696, e)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	m.StepsLeft = c - 1
	m.T0[c4].(func(*base.Module, int32, int32))(m, l3, bb)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto Q
R:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(G <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		c8 = bd | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c8)
		goto b
	}
	c7 = bd&31 | G<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c7)
	goto b
aa:
	H = l0 + 6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	be = d + 700
	m.StepsLeft = c - 1
	Fn23015(m, be, 0, d+60, e)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l3)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	m.StepsLeft = c - 1
	m.T0[de].(func(*base.Module, int32, int32))(m, l3, be)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ad
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+484))
	if 0 < bg {
		goto ah
	}
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+472))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+480))
	b = d + 20
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = a3
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bj)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	dm = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(d+764)))
	if x < dn {
		R = x
		goto e
	}
	ae = d + 38
	bk = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < bk {
		goto aj
	}
	af = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(bk == af)|base.B2i32(bm <= af) == af {
		goto ak
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(dv)
	I = bm
al:
	if 0 < I {
		goto am
	}
an:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l <= ag {
		goto p
	}
	bo = 1
	y = ag + bo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = ag << (uint(bo) % 32)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(j+bp))))
	if uint32(J) <= 4095 {
		goto ao
	}
	o = y
	f = J
ap:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dz)
	if uint32(f) <= 28671 {
		goto aq
	}
	bz = int32(uint32(f) >> 6)
	ap = bz & 63
	if uint32(ap) < 61 {
		p = o
		K = ap
		goto q
	}
	aq = j + o<<1
	if ap == 61 {
		goto ar
	}
	bB = 2
	bC = o + bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(aq+bB))))
	bD = 32767
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	p = bC
	K = dC&bD | (bz<<30&1073741824 | dD&bD<<15)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	ar = f & 63
	if uint32(ar) < 61 {
		at = p
		L = ar
		goto r
	}
	as = j + p<<1
	if ar == 61 {
		goto as
	}
	bF = 2
	bG = p + bF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(as+bF))))
	bH = 32767
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = bG
	L = dF&bH | (f<<30&1073741824 | dG&bH<<15)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dH != 0 {
		au = at
		bK = K
		bL = L
		goto s
	}
c:
	aB = 1
t:
	if aB == 0 {
		goto o
	}
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	dS = Fn23019(m, l0, dO, dP, d - -64, dQ, dR)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	aC = 0
	dV = *(*int32)(unsafe.Add(a, uint32(d+764)))
	if aC < dV {
		aa = aC
		goto f
	}
	aD = d + 38
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < b0 {
		goto au
	}
	aE = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(b0 == aE)|base.B2i32(b2 <= aE) == aE {
		goto av
	}
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(d3)
	S = b2
aw:
	if 0 < S {
		goto ax
	}
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= aF {
		goto u
	}
	b4 = 1
	C = aF + b4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = aF << (uint(b4) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(k+b5))))
	if uint32(T) <= 4095 {
		goto az
	}
	t = C
	h = T
aA:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d7)
	if uint32(h) <= 28671 {
		goto aB
	}
	cf = int32(uint32(h) >> 6)
	aO = cf & 63
	if uint32(aO) < 61 {
		u = t
		U = aO
		goto v
	}
	aP = k + t<<1
	if aO == 61 {
		goto aC
	}
	ch = 2
	ci = t + ch
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(aP+ch))))
	cj = 32767
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	u = ci
	U = ea&cj | (cf<<30&1073741824 | eb&cj<<15)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	aQ = h & 63
	if uint32(aQ) < 61 {
		aS = u
		V = aQ
		goto w
	}
	aR = k + u<<1
	if aQ == 61 {
		goto aD
	}
	cl = 2
	cm = u + cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(aR+cl))))
	cn = 32767
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = cm
	V = ed&cn | (h<<30&1073741824 | ee&cn<<15)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ef != 0 {
		aT = aS
		cq = U
		cr = V
		goto x
	}
d:
	a0 = 1
y:
	if a0 != 0 {
		goto at
	}
	goto o
ah:
	bh = bg + e
	bi = 0
	m.StepsLeft = c - 1
	di = Fn23011(m, l0, bh, bh, 1, bi, bi)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto g
	}
	goto ai
p:
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(ae)+8)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aB = bZ
	goto t
e:
	aB = R
	goto t
aj:
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do + dp
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dq != 0 {
		goto aE
	}
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + bl
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = dt
	goto al
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr + bl
	goto aF
ak:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bn)
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du + bn
	goto c
am:
	if I == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I - 1
	goto c
ao:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dw)
	bq = J + 1
	if l <= y {
		al = y
		n = bq
		am = J
		an = x
		goto z
	}
	ah = y
	ai = bq
	aj = bp + j + 2
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	br = base.B2i32(4095 < uint32(z))
	if 4095 < uint32(z) {
		al = ah
		n = ai
		am = z
		an = br
		goto z
	}
	bs = 1
	ak = ah + bs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	bt = ai + z + bs
	if ak != l {
		ah = ak
		ai = bt
		aj = aj + 2
		goto aG
	}
	al = l
	n = bt
	am = z
	an = br
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if dm == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx + n
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy + n
	if an == 0 {
		goto p
	}
	bu = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	o = bu
	f = am
	goto ap
s:
	if l <= au {
		goto c
	}
	bM = 1
	A = au
	av = bK
	bN = bL
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j+A<<1))))
	if uint32(g) < 4096 {
		R = bM
		goto e
	}
	N = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if uint32(g) <= 28671 {
		goto aI
	}
	bQ = int32(uint32(g) >> 6)
	aw = bQ & 63
	if uint32(aw) < 61 {
		q = N
		ay = aw
		goto A
	}
	ax = j + N<<1
	if aw == 61 {
		goto aJ
	}
	bS = A + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(ax+2))))
	bT = 32767
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	q = bS
	ay = dJ&bT | (bQ<<30&1073741824 | dK&bT<<15)
A:
	O = ay + av
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	az = g & 63
	if uint32(az) < 61 {
		goto aK
	}
	aA = j + q<<1
	if az == 61 {
		goto aL
	}
	bV = 2
	bW = q + bV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aA+bV))))
	bX = 32767
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	B = bW
	P = dM&bX | (g<<30&1073741824 | dN&bX<<15)
	Q = O
h:
	bY = P + bN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	if B < l {
		A = B
		av = Q
		bN = bY
		goto aH
	}
	R = bM
	goto e
aM:
	bI = ao * by
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = ao * bv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	au = o
	bK = bJ
	bL = bI
	goto s
aq:
	bv = int32(uint32(f) >> 12)
	bw = 1
	bx = f & 511
	ao = bx + bw
	by = int32(uint32(f)>>9) & 7
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dA != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	if bx == 0 {
		R = bw
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	goto c
ar:
	bA = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	p = bA
	K = dB & 32767
	goto q
as:
	bE = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = bE
	L = dE & 32767
	goto r
aI:
	bO = g&511 + 1
	bP = av + bO*int32(uint32(g)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	B = N
	P = int32(uint32(g)>>9) & 7 * bO
	Q = bP
	goto h
aJ:
	bR = A + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	q = bR
	ay = dI & 32767
	goto A
aK:
	B = q
	P = az
	Q = O
	goto h
aL:
	bU = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	B = bU
	P = dL & 32767
	Q = O
	goto h
u:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(aD)+8)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	a0 = cF
	goto y
f:
	a0 = aa
	goto y
au:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dW + dX
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dY != 0 {
		goto aN
	}
aO:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + b1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = d1
	goto aw
aN:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ + b1
	goto aO
av:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b3)
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2 + b3
	goto d
ax:
	if S == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - 1
	goto d
az:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d4)
	b6 = T + 1
	if r <= C {
		aK = C
		s = b6
		aL = T
		aM = aC
		goto B
	}
	aG = C
	aH = b6
	aI = b5 + k + 2
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	b7 = base.B2i32(4095 < uint32(D))
	if 4095 < uint32(D) {
		aK = aG
		s = aH
		aL = D
		aM = b7
		goto B
	}
	b8 = 1
	aJ = aG + b8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	b9 = aH + D + b8
	if aJ != r {
		aG = aJ
		aH = b9
		aI = aI + 2
		goto aP
	}
	aK = r
	s = b9
	aL = D
	aM = b7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if dU == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d5 + s
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6 + s
	if aM == 0 {
		goto u
	}
	ca = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	t = ca
	h = aL
	goto aA
x:
	if r <= aT {
		goto d
	}
	cs = 1
	E = aT
	aU = cq
	ct = cr
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(k+E<<1))))
	if uint32(i) < 4096 {
		aa = cs
		goto f
	}
	W = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if uint32(i) <= 28671 {
		goto aR
	}
	cw = int32(uint32(i) >> 6)
	aV = cw & 63
	if uint32(aV) < 61 {
		v = W
		aX = aV
		goto C
	}
	aW = k + W<<1
	if aV == 61 {
		goto aS
	}
	cy = E + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aW+2))))
	cz = 32767
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	v = cy
	aX = eh&cz | (cw<<30&1073741824 | ei&cz<<15)
C:
	X = aX + aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	aY = i & 63
	if uint32(aY) < 61 {
		goto aT
	}
	aZ = k + v<<1
	if aY == 61 {
		goto aU
	}
	cB = 2
	cC = v + cB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+cB))))
	cD = 32767
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	F = cC
	Y = ek&cD | (i<<30&1073741824 | el&cD<<15)
	Z = X
i:
	cE = Y + ct
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
	if F < r {
		E = F
		aU = Z
		ct = cE
		goto aQ
	}
	aa = cs
	goto f
aV:
	co = aN * ce
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	cp = aN * cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp
	aT = t
	cq = cp
	cr = co
	goto x
aB:
	cb = int32(uint32(h) >> 12)
	cc = 1
	cd = h & 511
	aN = cd + cc
	ce = int32(uint32(h)>>9) & 7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if d8 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	if cd == 0 {
		aa = cc
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	goto d
aC:
	cg = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	u = cg
	U = d9 & 32767
	goto v
aD:
	ck = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = ck
	V = ec & 32767
	goto w
aR:
	cu = i&511 + 1
	cv = aU + cu*int32(uint32(i)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	F = W
	Y = int32(uint32(i)>>9) & 7 * cu
	Z = cv
	goto i
aS:
	cx = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	v = cx
	aX = eg & 32767
	goto C
aT:
	F = v
	Y = aY
	Z = X
	goto i
aU:
	cA = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	F = cA
	Y = ej & 32767
	Z = X
	goto i
T:
	cJ = l0 + 6
	goto U
V:
	cK = 29
	goto W
X:
	m.StepsLeft = c - 1
	Fn21885(m, cL)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto Y
Z:
	ew = cM&31 | a2<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ew)
	goto b
}
func Fn24274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, cF, d, at, au, cG, cH, bq, br, c, av, aw, cI, ax, ay, az int32
	var cJ, bs, P, Q, aA, R, aB, aC, bt, y, S, T, z, cK, bu, bv int32
	var bw, bx, p, by, aD, bz, bA, cL, bB, A, bC, B, cM, bD, bE, f int32
	var cN, g, cO, cP, cQ, bF, bG, bH, cR, q, aE, aF, aG, aH, cS, e int32
	var r, cT, bI, bJ, cU, bK, cV, cW, bL, aI, aJ, aK, cX, bM, U, V int32
	var aL, W, aM, aN, bN, C, X, Y, D, cY, bO, bP, bQ, bR, s, bS int32
	var aO, bT, bU, cZ, bV, E, bW, F, c0, bX, bY, h, c1, i, c2, c3 int32
	var c4, bZ, b0, b1, c5, t, aP, aQ, aR, aS, c6, Z, aa, c7, aT, aU int32
	var c8, c9, b2, da, ab, ac, db, dc, b3, aV, aW, aX, dd, b4, ad, ae int32
	var aY, af, aZ, a0, b5, G, ag, ah, H, de, b6, b7, b8, b9, u, ca int32
	var a1, cb, cc, df, cd, I, ce, J, dg, cf, cg, j, dh, k, di, dj int32
	var dk, ch, ci, cj, dl, v, a2, a3, a4, a5, dm, ai, aj, dn, a6, a7 int32
	var a8, ak, a9, l, ba, al, bb, ck, cl, cm, do, bc, dp, bd, be, bf int32
	var dq, cn, am, an, bg, ao, bh, bi, co, K, ap, aq, L, dr, cp, cq int32
	var cr, cs, w, ct, bj, cu, cv, ds, cw, N, cx, O, dt, cy, cz, n int32
	var du, o, dv, dw, dx, cA, cB, cC, dy, x, bk, bl, bm, bn, dz, ar int32
	var as, dA, dB, dC, dD, cD, bo, dE, cE, dF int32
	bp = 0
	cF = m.G0
	d = cF - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	at = l0 + 52
	*(*uint8)(unsafe.Add(a, uint32(at)+8)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(at))) = l0 + 61
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = au
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(au)
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < cH {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bq <= br {
		goto b
	}
	c = l1 + 12
	av = br
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aw
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cI
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 133143986175
	ax = av
	ay = aw
	az = aw
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(cJ+ax))))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto K
	}
	Q = P + 1
	aA = int32(uint32(bs)>>23)&256 + bs
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= aB {
		goto L
	}
	if 16 <= uint32(R) {
		goto M
	}
	bz = R
	bA = Q
N:
	m.StepsLeft = b - 1
	cL = Fn21972(m, c, bA, bz, aA)
	a = m.M
	b = m.StepsLeft
	B = cL
k:
	switch B {
	case 0:
		e = ay
		r = az
		goto x
	case 1:
		goto O
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bE = 1
	f = bD + bE
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	g = int32(uint32(cN) >> (uint(bE) % 32))
	if g <= 80 {
		goto P
	}
	if uint32(g) <= 107 {
		goto Q
	}
	if uint32(g) <= 125 {
		goto R
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 126 {
		goto S
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	q = cR | (bG<<16 | bH<<24 | bF<<8)
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 2 {
		e = aE
		r = q
		goto x
	}
	aF = aE
	aG = aE
	aH = q
T:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF < cS {
		ax = aF
		ay = aG
		az = aH
		goto J
	}
	e = aG
	r = aH
x:
	if r < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cT {
		goto b
	}
	bI = r & 2147483584
	if av == 0 {
		goto U
	}
	if bI != 128 {
		goto a
	}
	aT = 1
	aU = 0
	switch r - 128 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		ab = aT
		ac = aU
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = -1
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dc <= e {
		goto a
	}
	b3 = -1
	aV = e
	aW = b3
	aX = b3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(dd+aV))))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == 0 {
		goto Z
	}
	ae = ad + 1
	aY = int32(uint32(b4)>>23)&256 + b4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= aZ {
		goto aa
	}
	if 16 <= uint32(af) {
		goto ab
	}
	cb = af
	cc = ae
ac:
	m.StepsLeft = b - 1
	df = Fn21972(m, c, cc, cb, aY)
	a = m.M
	b = m.StepsLeft
	J = df
m:
	switch J {
	case 0:
		ai = aW
		aj = aX
		goto y
	case 1:
		goto ad
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = 1
	j = cf + cg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	k = int32(uint32(dh) >> (uint(cg) % 32))
	if k <= 80 {
		goto ae
	}
	if uint32(k) <= 107 {
		goto af
	}
	if uint32(k) <= 125 {
		goto ag
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 126 {
		goto ah
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	v = dl | (ci<<16 | cj<<24 | ch<<8)
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 2 {
		ai = a2
		aj = v
		goto y
	}
	a3 = a2
	a4 = a2
	a5 = v
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 < dm {
		aV = a3
		aW = a4
		aX = a5
		goto Y
	}
	ai = a4
	aj = a5
y:
	if aj < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dn {
		goto b
	}
	a6 = ai
	a7 = aj
	a8 = ab
	ak = ac
z:
	a9 = a6
	l = a7
	ba = 0
	al = a8
	bb = 30
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 128 <= uint32(l) {
		goto ak
	}
	if 1 < uint32(ba) {
		goto a
	}
	ck = al
	cl = l + -64
	cm = 2
al:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do <= a9 {
		goto a
	}
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bc
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dp
	bd = a9
	be = bc
	bf = bc
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 1
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(dq+bd))))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto an
	}
	an = am + 1
	bg = int32(uint32(cn)>>23)&256 + cn
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= bh {
		goto ao
	}
	if 16 <= uint32(ao) {
		goto ap
	}
	cu = ao
	cv = an
aq:
	m.StepsLeft = b - 1
	ds = Fn21972(m, c, cv, cu, bg)
	a = m.M
	b = m.StepsLeft
	O = ds
n:
	switch O {
	case 0:
		ar = be
		as = bf
		goto A
	case 1:
		goto ar
	default:
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cz = 1
	n = cy + cz
	du = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	o = int32(uint32(du) >> (uint(cz) % 32))
	if o <= 80 {
		goto as
	}
	if uint32(o) <= 107 {
		goto at
	}
	if uint32(o) <= 125 {
		goto au
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o == 126 {
		goto av
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	x = dy | (cB<<16 | cC<<24 | cA<<8)
i:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 2 {
		ar = bk
		as = x
		goto A
	}
	bl = bk
	bm = bk
	bn = x
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl < dz {
		bd = bl
		be = bm
		bf = bn
		goto am
	}
	ar = bm
	as = bn
A:
	if as < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dA <= 0 {
		a9 = ar
		l = as
		ba = cm
		al = ck
		bb = cl
		goto aj
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
ax:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
O:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = cM
	aG = ay
	aH = az
	goto T
K:
	B = 0
	goto k
B:
	B = bC&1 ^ 3
	goto k
c:
	B = A
	goto k
o:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	A = bB
	goto c
L:
	if R != aA {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB - aC
	if aB != 0 {
		A = aC
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32(bt) < 32 {
		A = aC
		goto c
	}
	bC = bt
	goto B
M:
	y = R
	S = P
	T = Q
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y & 255
	if uint32(z) <= 31 {
		goto az
	}
	if y&1 != 0 {
		goto o
	}
	if uint32(z) < 162 {
		p = T
		goto p
	}
	if uint32(z) <= 215 {
		p = S + 2
		goto p
	}
	if uint32(z) <= 251 {
		p = S + 3
		goto p
	}
	bx = 1
	p = T + int32(uint32(y)>>(uint(bx)%32))&bx + 3
p:
	by = p + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 16 <= uint32(aD) {
		y = aD
		S = p
		T = by
		goto ay
	}
	bz = aD
	bA = by
	goto N
az:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aA != cK {
		goto o
	}
	bu = S + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y - 17
	bv = 1
	if z != 16 {
		A = bv
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(bw) < 32 {
		A = bv
		goto c
	}
	bC = bw
	goto B
P:
	q = g - 16
	goto g
Q:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = cO | g<<8 - 20736
	goto g
R:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = cP | (g<<16 | cQ<<8) - 7077888
	goto g
S:
	q = bG<<8 | bH<<16 | bF
	goto g
a:
	goto ax
U:
	bJ = 0
	if bI != 192 {
		goto aA
	}
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(cU)
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bK
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bK
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cW <= e {
		goto a
	}
	bL = -1
	aI = bL
	aJ = e
	aK = bL
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ + 1
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(cX+aJ))))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		goto aC
	}
	V = U + 1
	aL = int32(uint32(bM)>>23)&256 + bM
	W = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= aM {
		goto aD
	}
	if 16 <= uint32(W) {
		goto aE
	}
	bT = W
	bU = V
aF:
	m.StepsLeft = b - 1
	cZ = Fn21972(m, c, bU, bT, aL)
	a = m.M
	b = m.StepsLeft
	F = cZ
q:
	switch F {
	case 0:
		Z = aI
		aa = aK
		goto C
	case 1:
		goto aG
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = 1
	h = bX + bY
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	i = int32(uint32(c1) >> (uint(bY) % 32))
	if i <= 80 {
		goto aH
	}
	if uint32(i) <= 107 {
		goto aI
	}
	if uint32(i) <= 125 {
		goto aJ
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == 126 {
		goto aK
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	t = c5 | (b0<<16 | b1<<24 | bZ<<8)
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 2 {
		Z = aP
		aa = t
		goto C
	}
	aQ = aP
	aR = aP
	aS = t
aL:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR < c6 {
		aI = aQ
		aJ = aR
		aK = aS
		goto aB
	}
	Z = aQ
	aa = aS
C:
	if aa < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c7 {
		goto b
	}
	a6 = Z
	a7 = aa
	a8 = -1
	ak = bJ
	goto z
aA:
	a6 = e
	a7 = r
	a8 = 1
	ak = bJ
	goto z
aG:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = aI
	aR = c0
	aS = aK
	goto aL
aC:
	F = 0
	goto q
D:
	F = bW&1 ^ 3
	goto q
d:
	F = E
	goto q
r:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bV
	E = bV
	goto d
aD:
	if W != aL {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM - aN
	if aM != 0 {
		E = aN
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(bN) < 32 {
		E = aN
		goto d
	}
	bW = bN
	goto D
aE:
	C = W
	X = U
	Y = V
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C & 255
	if uint32(D) <= 31 {
		goto aN
	}
	if C&1 != 0 {
		goto r
	}
	if uint32(D) < 162 {
		s = Y
		goto s
	}
	if uint32(D) <= 215 {
		s = X + 2
		goto s
	}
	if uint32(D) <= 251 {
		s = X + 3
		goto s
	}
	bR = 1
	s = Y + int32(uint32(C)>>(uint(bR)%32))&bR + 3
s:
	bS = s + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 16 <= uint32(aO) {
		C = aO
		X = s
		Y = bS
		goto aM
	}
	bT = aO
	bU = bS
	goto aF
aN:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aL != cY {
		goto r
	}
	bO = X + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C - 17
	bP = 1
	if D != 16 {
		E = bP
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if uint32(bQ) < 32 {
		E = bP
		goto d
	}
	bW = bQ
	goto D
aH:
	t = i - 16
	goto j
aI:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = c2 | i<<8 - 20736
	goto j
aJ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = c3 | (i<<16 | c4<<8) - 7077888
	goto j
aK:
	t = b0<<8 | b1<<16 | bZ
	goto j
X:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if da != 0 {
		goto a
	}
	ab = aT
	ac = 1
	goto l
E:
	b2 = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	ab = b2
	ac = aU
	goto l
V:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(c9)
	goto E
W:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if c8 != 0 {
		goto E
	}
	ab = aT
	ac = aU
	goto l
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = dg
	a4 = aW
	a5 = aX
	goto ai
Z:
	J = 0
	goto m
F:
	J = ce&1 ^ 3
	goto m
e:
	J = I
	goto m
t:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	I = cd
	goto e
aa:
	if af != aY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ - a0
	if aZ != 0 {
		I = a0
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(b5) < 32 {
		I = a0
		goto e
	}
	ce = b5
	goto F
ab:
	G = af
	ag = ad
	ah = ae
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G & 255
	if uint32(H) <= 31 {
		goto aP
	}
	if G&1 != 0 {
		goto t
	}
	if uint32(H) < 162 {
		u = ah
		goto u
	}
	if uint32(H) <= 215 {
		u = ag + 2
		goto u
	}
	if uint32(H) <= 251 {
		u = ag + 3
		goto u
	}
	b9 = 1
	u = ah + int32(uint32(G)>>(uint(b9)%32))&b9 + 3
u:
	ca = u + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 16 <= uint32(a1) {
		G = a1
		ag = u
		ah = ca
		goto aO
	}
	cb = a1
	cc = ca
	goto ac
aP:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aY != de {
		goto t
	}
	b6 = ag + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G - 17
	b7 = 1
	if H != 16 {
		I = b7
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32(b8) < 32 {
		I = b7
		goto e
	}
	ce = b8
	goto F
ae:
	v = k - 16
	goto h
af:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = di | k<<8 - 20736
	goto h
ag:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = dj | (k<<16 | dk<<8) - 7077888
	goto h
ah:
	v = ci<<8 | cj<<16 | ch
	goto h
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l - 512
	m.StepsLeft = b - 1
	dB = Fn24271(m, l0, d+4, l2)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto aR
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dD {
		goto b
	}
	if dB|base.B2i32(ak == 0) != 1 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cD < 2 {
		goto G
	}
	if ak != 0 {
		goto aS
	}
	bo = 1
aT:
	if cD == 2 {
		goto aU
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dE != bo {
		goto a
	}
G:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cE < dF {
		av = cE
		goto I
	}
	goto b
ak:
	if uint32(l) < 256 {
		goto a
	}
	if 511 < uint32(l) {
		goto aQ
	}
	if ba != 0 {
		goto a
	}
	ck = base.I32_extend8_s(l) * al
	cl = bb
	cm = 1
	goto al
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = dt
	bm = be
	bn = bf
	goto aw
an:
	O = 0
	goto n
H:
	O = cx&1 ^ 3
	goto n
f:
	O = N
	goto n
v:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	N = cw
	goto f
ao:
	if ao != bg {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bh - bi
	if bh != 0 {
		N = bi
		goto f
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32(co) < 32 {
		N = bi
		goto f
	}
	cx = co
	goto H
ap:
	K = ao
	ap = am
	aq = an
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K & 255
	if uint32(L) <= 31 {
		goto aW
	}
	if K&1 != 0 {
		goto v
	}
	if uint32(L) < 162 {
		w = aq
		goto w
	}
	if uint32(L) <= 215 {
		w = ap + 2
		goto w
	}
	if uint32(L) <= 251 {
		w = ap + 3
		goto w
	}
	cs = 1
	w = aq + int32(uint32(K)>>(uint(cs)%32))&cs + 3
w:
	ct = w + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(bj) {
		K = bj
		ap = w
		aq = ct
		goto aV
	}
	cu = bj
	cv = ct
	goto aq
aW:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bg != dr {
		goto v
	}
	cp = ap + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K - 17
	cq = 1
	if L != 16 {
		N = cq
		goto f
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32(cr) < 32 {
		N = cq
		goto f
	}
	cx = cr
	goto H
as:
	x = o - 16
	goto i
at:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = dv | o<<8 - 20736
	goto i
au:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = dw | (o<<16 | dx<<8) - 7077888
	goto i
av:
	x = cB<<8 | cC<<16 | cA
	goto i
aR:
	m.StepsLeft = b
	return
aS:
	bo = 2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bo
	goto G
}
func Fn25787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a0, i, a1, H, a2, l, af, n, A, o, I, g, U, ag, a3 int32
	var ah, ai, a4, aj, J, a5, ak, al, am, an, V, W, ao, a6, ap, c int32
	var aq, e, a7, a8, ar, as, p, a9, ba, bb, bc, bd, be, bf, K, B int32
	var bg, X, bh, q, bi, bj, at, r, bk, bl, s, bm, bn, bo, bp, bq int32
	var br, L, bs, j, au, bt, bu, bv, bw, av, aw, ax, ay, az, bx, C int32
	var Y, t, Z, by, bz, aA, aB, D, N, u, E, v, O, h, aC, bA int32
	var aD, aE, bB, aF, P, bC, aG, aH, aI, aJ, aa, ab, aK, bD, aL, d int32
	var f, bE, bF, aM, aN, w, bG, bH, bI, bJ, bK, bL, bM, Q, F, bN int32
	var ac, bO, x, bP, bQ, aO, y, bR, bS, z, bT, bU, bV, bW, bX, bY int32
	var R, bZ, k, aP, b0, b1, b2, b3, aQ, aR, aS, aT, aU, b4, G, ad int32
	var b5, b6, aV, aW, b7, b8, aX, b9, ca, S, cb, ae, aY, cc, cd, aZ int32
	_, _, _ = by, b5, cc
	T = 0
	a0 = m.G0
	i = a0 + -64
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 <= T {
		goto s
	}
	aZ = T
t:
	m.G0 = i - -64
	m.StepsLeft = b
	return aZ
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25677816
	l = H
	af = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = int32(*(*int8)(unsafe.Add(a, uint32(A+l))))
	I = o & 255
	if 0 <= o {
		goto v
	}
	g = 65533
	U = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if n == U {
		c = g
		goto a
	}
	if 4294967264 <= uint32(o) {
		goto w
	}
	if uint32(o) < 4294967234 {
		c = g
		goto a
	}
	W = n
	ao = I & 31
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(W+A))))
	ap = (a6 ^ -128) & 255
	if 63 < uint32(ap) {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = W + 1
	c = ao<<6 | ap
a:
	aq = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(c) < uint32(a7) {
		t = aq
		goto l
	}
	if uint32(c) <= 65535 {
		goto y
	}
z:
	if c&-1024 != 55296 {
		goto A
	}
	X = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(X) < uint32(bh) {
		j = X
		goto e
	}
	q = X
B:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bi) <= uint32(q) {
		C = 0
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bj) <= uint32(q) {
		j = q
		goto e
	}
	at = q & 6
	if 3 <= uint32(at) {
		goto C
	}
	Y = int32(uint32(at) >> 1)
m:
	t = Y
l:
	Z = int32(uint32(t) >> 8)
	if base.B2i32(Z == 0)&base.B2i32(l != H) != 0 {
		ae = l
		goto n
	}
	m.StepsLeft = b - 1
	by = Fn23033(m, i, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto f
	}
	if Z == 0 {
		goto D
	}
	if uint32(Z) < uint32(af&255) {
		goto o
	}
	switch t - 33154 {
	case 0, 2:
		goto o
	default:
	}
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if t&255 == 0 {
		ae = S
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if S != cb {
		l = S
		af = t
		goto u
	}
	ae = S
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ae
E:
	aY = 1
F:
	m.StepsLeft = b - 1
	cc = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto f
	}
	aZ = aY
	goto t
v:
	c = I
	goto a
w:
	if uint32(o) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(o) {
		c = g
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ai)>>4))+uint32(_consts[163]))))
	aj = I - 240
	if int32(uint32(a4)>>(uint(aj)%32))&1 == 0 {
		c = g
		goto a
	}
	J = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = J
	if J == U {
		c = g
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(J+A))))
	ak = a5 ^ -128
	if 63 < uint32(ak&255) {
		c = g
		goto a
	}
	al = ai&63 | aj<<6
	am = ak
	an = J
H:
	V = an + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V
	if V == U {
		c = g
		goto a
	}
	W = V
	ao = am&255 | al<<6
	goto x
G:
	ag = I & 15
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[164]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	if int32(uint32(a3)>>(uint(int32(uint32(ah)>>5))%32))&1 == 0 {
		c = g
		goto a
	}
	al = ag
	am = ah & 63
	an = n
	goto H
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>8)))))
	as = 0
	if base.B2i32(ar == as)|base.B2i32(int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&ar == as) != 0 {
		t = aq
		goto l
	}
	goto z
c:
	Y = C
	goto m
e:
	au = 0
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(j) <= uint32(bt) {
		C = au
		goto c
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if j == bu|1 {
		C = au
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(j) < uint32(av) {
		goto I
	}
	aw = bw + (j - av)
J:
	ax = bv + aw&65534
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	az = int32(uint32(ay) >> 8)
	if ay&128 == 0 {
		C = az
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	C = bx<<8 | az
	goto c
A:
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(c) <= 65535 {
		goto K
	}
	if uint32(c) <= 1114111 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = bf - 1
h:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(a9+K<<1))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(B) < uint32(bg) {
		j = B
		goto e
	}
	if uint32(B) < 64512 {
		q = B
		goto B
	}
	Y = int32(uint32(B)>>1) & 255 * 257
	goto m
K:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>5)&134217726))))
	K = bb + c&63
	goto h
L:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bc <= c) {
		m.StepsLeft = b - 1
		be = Fn22741(m, p, c)
		a = m.M
		b = m.StepsLeft
		K = be
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = bd - 2
	goto h
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	s = c + int32(uint32(q)>>3) - bl
	if uint32(s) <= 65535 {
		goto M
	}
	if uint32(s) <= 1114111 {
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = br - 1
i:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bk+L<<1))))
	j = bs
	goto e
M:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm+int32(uint32(s)>>5)&134217726))))
	L = bn + s&63
	goto i
N:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bo <= s) {
		m.StepsLeft = b - 1
		bq = Fn22741(m, r, s)
		a = m.M
		b = m.StepsLeft
		L = bq
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = bp - 2
	goto i
I:
	aw = j
	goto J
f:
	m.StepsLeft = b
	return 0
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aA == aB {
		goto p
	}
	D = aA
	N = aB
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	E = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	v = int32(*(*int8)(unsafe.Add(a, uint32(E+D))))
	O = v & 255
	if 0 <= v {
		goto P
	}
	h = 65533
	if u == N {
		d = h
		goto b
	}
	if 4294967264 <= uint32(v) {
		goto Q
	}
	if uint32(v) < 4294967234 {
		d = h
		goto b
	}
	ab = u
	aK = O & 31
R:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab+E))))
	aL = (bD ^ -128) & 255
	if 63 < uint32(aL) {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ab + 1
	d = aK<<6 | aL
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(d) < uint32(bE) {
		goto q
	}
	if uint32(d) <= 65535 {
		goto S
	}
T:
	if d&-1024 != 55296 {
		goto U
	}
	ac = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(ac) < uint32(bO) {
		k = ac
		goto g
	}
	x = ac
V:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(bP) <= uint32(x) {
		G = 0
		goto d
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(bQ) <= uint32(x) {
		k = x
		goto g
	}
	aO = x & 6
	if 3 <= uint32(aO) {
		goto W
	}
	ad = int32(uint32(aO) >> 1)
r:
	if 255 < uint32(ad) {
		goto X
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn22130(m, b7, i, l0+404, l1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
	aX = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aX < b9 {
		aY = aX
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 3
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ca
	goto E
P:
	d = O
	goto b
Q:
	if uint32(v) <= 4294967279 {
		goto Y
	}
	if 4294967284 < uint32(v) {
		d = h
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+E))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aE)>>4))+uint32(_consts[163]))))
	aF = O - 240
	if int32(uint32(bB)>>(uint(aF)%32))&1 == 0 {
		d = h
		goto b
	}
	P = D + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = P
	if P == N {
		d = h
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P+E))))
	aG = bC ^ -128
	if 63 < uint32(aG&255) {
		d = h
		goto b
	}
	aH = aE&63 | aF<<6
	aI = P
	aJ = aG
Z:
	aa = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aa
	if aa == N {
		d = h
		goto b
	}
	ab = aa
	aK = aJ&255 | aH<<6
	goto R
Y:
	aC = O & 15
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[164]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u+E))))
	if int32(uint32(bA)>>(uint(int32(uint32(aD)>>5))%32))&1 == 0 {
		d = h
		goto b
	}
	aH = aC
	aI = u
	aJ = aD & 63
	goto Z
X:
	m.StepsLeft = b - 1
	b5 = Fn23033(m, i, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aV != aW {
		D = aV
		N = aW
		goto O
	}
	goto p
S:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(d)>>8)))))
	aN = 0
	if base.B2i32(aM == aN)|base.B2i32(int32(1)<<(uint(int32(uint32(d)>>5)&7)%32)&aM == aN) != 0 {
		goto q
	}
	goto T
d:
	ad = G
	goto r
g:
	aP = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(k) <= uint32(b0) {
		G = aP
		goto d
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if k == b1|1 {
		G = aP
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(k) < uint32(aQ) {
		goto aa
	}
	aR = b3 + (k - aQ)
ab:
	aS = b2 + aR&65534
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = int32(uint32(aT) >> 8)
	if aT&128 == 0 {
		G = aU
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS-1))))
	G = b4<<8 | aU
	goto d
U:
	w = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(d) <= 65535 {
		goto ac
	}
	if uint32(d) <= 1114111 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = bM - 1
j:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bG+Q<<1))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(F) < uint32(bN) {
		k = F
		goto g
	}
	if uint32(F) < 64512 {
		x = F
		goto V
	}
	ad = int32(uint32(F)>>1) & 255 * 257
	goto r
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+int32(uint32(d)>>5)&134217726))))
	Q = bI + d&63
	goto j
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(bJ <= d) {
		m.StepsLeft = b - 1
		bL = Fn22741(m, w, d)
		a = m.M
		b = m.StepsLeft
		Q = bL
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = bK - 2
	goto j
W:
	y = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	z = d + int32(uint32(x)>>3) - bS
	if uint32(z) <= 65535 {
		goto ae
	}
	if uint32(z) <= 1114111 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bY - 1
k:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bR+R<<1))))
	k = bZ
	goto g
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT+int32(uint32(z)>>5)&134217726))))
	R = bU + z&63
	goto k
af:
	bV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if !(bV <= z) {
		m.StepsLeft = b - 1
		bX = Fn22741(m, y, z)
		a = m.M
		b = m.StepsLeft
		R = bX
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bW - 2
	goto k
aa:
	aR = k
	goto ab
}
func Fn25790(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, t, n, u, Z, J, aa, f, q, D, o, ab, aU, ac, ad, aV int32
	var ae, v, aW, af, ag, ah, ai, K, E, F, aX, aj, L, w, G, aY int32
	var r, x, s, H, i, N, ak, aZ, al, am, a0, an, I, a1, ao, ap int32
	var aq, ar, O, P, as, a2, at, y, a3, au, av, Q, a4, R, S, a5 int32
	var T, aw, j, ax, ay, az, p, U, aA, a6, aB, a7, aC, aD, b, g int32
	var h, aE, a8, z, V, k, l, A, W, aF, a9, aG, aH, ba, aI, X int32
	var bb, aJ, aK, aL, aM, aN, aO, B, bc, aP, e, aQ, bd, aR, Y, aS int32
	var C, be, bf, d int32
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch aT {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aD
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	goto f
p:
	m.StepsLeft = c
	return d
a:
	goto p
b:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>5))+uint32(_consts[165]))))
	if aE == 0 {
		d = b
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[166])))
	if int32(uint32(a8)>>(uint(h)%32))&1 == 0 {
		d = b
		goto a
	}
	if b&2096897 == 3841 {
		goto h
	}
	if n == g {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z+V))))
	if base.B2i32(uint32(k) < 204)|base.B2i32(k != 234)&base.B2i32(uint32((k+28)&255) < 10) != 0 {
		goto q
	}
	l = 65533
	A = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if A == W {
		e = l
		goto c
	}
	if 224 <= uint32(k) {
		goto r
	}
	aO = A
	B = k & 31
s:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aO+z))))
	aP = bc ^ -128
	if 63 < uint32(aP&255) {
		e = l
		goto c
	}
	if 1023 < uint32(B) {
		goto t
	}
	if uint32(B) < 12 {
		goto u
	}
	e = aP&255 | B<<6
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[167]))))
	if aQ == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[168])))
	aR = int32(uint32(bd)>>(uint(e)%32)) & 1
w:
	Y = aR
i:
	if Y == 0 {
		d = b
		goto a
	}
	if uint32(b) < 128 {
		C = -1
		goto e
	}
	if 2048 <= uint32(b) {
		goto h
	}
	C = -2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = C + g
	m.StepsLeft = c - 1
	be = Fn25787(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto x
	}
	if be != 0 {
		goto f
	}
	d = -1
	goto a
g:
	b = 65533
	g = n
	h = o
	goto b
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aB
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if aB != a7 {
		goto y
	}
	aC = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aC
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if au < 0 {
		goto A
	}
	av = au >> 5
B:
	if y == av {
		goto n
	}
	Q = l0 + 404
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	if R < 0 {
		goto C
	}
	S = R >> 5
D:
	if uint32(S) <= uint32(y) {
		p = 65535
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if R&2 != 0 {
		goto E
	}
	T = a5
F:
	aw = T + y<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if j&63488 != 55296 {
		p = j
		goto d
	}
	if j&1024 == 0 {
		goto G
	}
	if y <= 0 {
		p = j
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(aw-2))))
	if az&64512 != 55296 {
		p = j
		goto d
	}
	p = j + az<<10 - 56613888
d:
	U = p
H:
	if uint32(U) < 65536 {
		goto I
	}
	aA = 2
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aA + a6
	m.StepsLeft = c
	return U
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if G == aY {
		goto o
	}
	r = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = r
	x = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	s = int32(*(*int8)(unsafe.Add(a, uint32(x+G))))
	H = s & 255
	if 0 <= s {
		goto K
	}
	i = 65533
	N = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if r == N {
		d = i
		goto a
	}
	if 4294967264 <= uint32(s) {
		goto L
	}
	if uint32(s) < 4294967234 {
		d = i
		goto a
	}
	P = r
	as = H & 31
M:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P+x))))
	at = (a2 ^ -128) & 255
	if 63 < uint32(at) {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = P + 1
	m.StepsLeft = c
	return as<<6 | at
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if t == n {
		goto N
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Z = u + t
	J = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aa = 0
	if J|base.B2i32(aa <= n) == aa {
		goto O
	}
	if 0 <= J {
		goto P
	}
	f = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = f
	q = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	D = q & 255
	if 0 <= q {
		d = D
		goto a
	}
	o = 65533
	if n == f {
		goto g
	}
	if 4294967264 <= uint32(q) {
		goto Q
	}
	if uint32(q) < 4294967234 {
		goto R
	}
	E = f
	F = D & 31
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E+u))))
	aj = (aX ^ -128) & 255
	if 63 < uint32(aj) {
		goto T
	}
	L = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = L
	w = F<<6 | aj
	if 1023 < uint32(F) {
		goto U
	}
	if uint32(w) < 192 {
		d = w
		goto a
	}
	b = w
	g = L
	h = w
	goto b
N:
	m.StepsLeft = c
	return -1
O:
	m.StepsLeft = c
	return -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = t + 1
	m.StepsLeft = c
	return J
Q:
	if uint32(q) <= 4294967279 {
		goto V
	}
	if 4294967284 < uint32(q) {
		goto W
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[163]))))
	ae = D - 240
	if int32(uint32(aV)>>(uint(ae)%32))&1 == 0 {
		goto X
	}
	v = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = v
	if n == v {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v+u))))
	af = aW ^ -128
	if 63 < uint32(af&255) {
		goto Y
	}
	ag = af
	ah = v
	ai = ad&63 | ae<<6
Z:
	K = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = K
	if n == K {
		goto g
	}
	E = K
	F = ag&255 | ai<<6
	goto S
V:
	ab = D & 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[164]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	if int32(uint32(aU)>>(uint(int32(uint32(ac)>>5))%32))&1 != 0 {
		ag = ac & 63
		ah = f
		ai = ab
		goto Z
	}
	b = 65533
	g = f
	h = o
	goto b
W:
	b = 65533
	g = f
	h = o
	goto b
X:
	b = 65533
	g = f
	h = o
	goto b
Y:
	b = 65533
	g = v
	h = o
	goto b
R:
	b = 65533
	g = f
	h = o
	goto b
T:
	b = 65533
	g = E
	h = o
	goto b
U:
	b = w
	g = L
	h = int32(uint32(F)>>4) + 55232
	goto b
K:
	m.StepsLeft = c
	return H
L:
	if uint32(s) <= 4294967279 {
		goto aa
	}
	if 4294967284 < uint32(s) {
		d = i
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r+x))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(am)>>4))+uint32(_consts[163]))))
	an = H - 240
	if int32(uint32(a0)>>(uint(an)%32))&1 == 0 {
		d = i
		goto a
	}
	I = G + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = I
	if N == I {
		d = i
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+x))))
	ao = a1 ^ -128
	if 63 < uint32(ao&255) {
		d = i
		goto a
	}
	ap = ao
	aq = I
	ar = am&63 | an<<6
ab:
	O = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = O
	if N == O {
		d = i
		goto a
	}
	P = O
	as = ap&255 | ar<<6
	goto M
aa:
	ak = H & 15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[164]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r+x))))
	if int32(uint32(aZ)>>(uint(int32(uint32(al)>>5))%32))&1 == 0 {
		d = i
		goto a
	}
	ap = al & 63
	aq = r
	ar = ak
	goto ab
A:
	av = a3
	goto B
C:
	S = a4
	goto D
E:
	T = l0 + 410
	goto F
G:
	ax = y + 1
	if ax == S {
		p = j
		goto d
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(T+ax<<1))))
	if ay&64512 != 56320 {
		p = j
		goto d
	}
	U = j<<10 + ay - 56613888
	goto H
I:
	aA = 1
	goto J
y:
	aC = 2
	goto z
h:
	if uint32(b) < 55296 {
		C = -3
		goto e
	}
	if uint32(b-1114112) < 4293910528 {
		C = 0
		goto e
	}
	if uint32(b) < 65536 {
		goto ac
	}
	aS = -4
ad:
	C = aS
	goto e
q:
	aR = 0
	goto w
r:
	if uint32(k) <= 239 {
		goto ae
	}
	if 244 < uint32(k) {
		e = l
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aH)>>4))+uint32(_consts[163]))))
	aI = k - 240
	if int32(uint32(ba)>>(uint(aI)%32))&1 == 0 {
		e = l
		goto c
	}
	X = V + 2
	if X == W {
		e = l
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(X+z))))
	aJ = bb ^ -128
	if 63 < uint32(aJ&255) {
		e = l
		goto c
	}
	aK = aH&63 | aI<<6
	aL = aJ
	aM = X
af:
	aN = aM + 1
	if aN == W {
		e = l
		goto c
	}
	aO = aN
	B = aL&255 | aK<<6
	goto s
ae:
	aF = k & 15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[164]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	if int32(uint32(a9)>>(uint(int32(uint32(aG)>>5))%32))&1 == 0 {
		e = l
		goto c
	}
	aK = aF
	aL = aG & 63
	aM = A
	goto af
t:
	e = int32(uint32(B)>>4) + 55232
	goto c
u:
	Y = 0
	goto i
v:
	Y = 0
	goto i
ac:
	aS = -3
	goto ad
x:
	m.StepsLeft = c
	return 0
}
