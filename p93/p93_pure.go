package p93

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p87"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if base.B2i32(k == E) == 0 {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn24582(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, al, r, am, d, s, j, F, G, H, an, ao, k, ap, aq, t int32
	var I, ar, as, J, at, au, K, e, L, l, N, O, P, Q, c, av int32
	var R, S, n, T, aw, ax, U, h, o, f, V, ay, W, X, Y, g int32
	var az, aA, i, p, Z, aB, aC, aa, ab, u, ac, v, w, x, q, ad int32
	var y, z, A, B, ae, aD, af, ag, ah, aE, C, D, ai, aF, aj int32
	var ak, aG, aH, aI float32
	E = 0
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = am
	s = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = j - 9
	G = 0
	if base.B2i32(31 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&-2139095039 == G) == G {
		goto l
	}
	if j == 71 {
		goto m
	}
	t = d
	I = j
n:
	switch I - 43 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = e + K
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 255
	if base.B2i32(uint32((l-48)&N) < 10)|base.B2i32(uint32((l&223-65)&N) < 26) != 0 {
		goto d
	}
	O = l - 43
	if int32(1)<<(uint(O)%32)&21 != 0 {
		goto r
	}
	P = 0
s:
	if base.B2i32(l == 95)|P != 0 {
		goto d
	}
	Q = 1
	m.StepsLeft = b - 1
	c = Fn5040(m, Q, e+Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
u:
	if e <= 5 {
		goto v
	}
	R = 0
	A = R
	B = R
e:
	m.StepsLeft = b - 1
	ae = Fn1133(m, c, l4, r+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ae != 0 {
		goto w
	}
	af = A
x:
	ag = base.B2i32(af == 0)
	ah = B
y:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	C = ah
f:
	D = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aF != 41 {
		goto g
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + aj
	D = D - aj
	goto z
l:
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = H
	s = s + base.B2i32(j == 40)
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = J
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	at = Fn1052(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = J - at
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	ar = Fn1052(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = ar
	goto f
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if an != 77 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao != 84 {
		goto c
	}
	k = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ap - 43 {
	case 0, 2:
	default:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = k
	I = aq
	goto n
a:
	m.StepsLeft = b
	return 0
v:
	n = 0
	T = 9529968
	m.StepsLeft = b - 1
	aw = Fn1009(m, 8801634, c)
	a = m.M
	b = m.StepsLeft
	if aw == n {
		i = T
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn1009(m, 8448874, c)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		i = T
		goto b
	}
	ak = base.F32_convert_i32_s(int32(-1))
	U = 0
	h = U
	o = U
	f = 9509888
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto B
	}
	if h != 0 {
		i = o
		goto b
	}
	g = 9529984
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		goto D
	}
	aH = *(*float32)(unsafe.Add(a, uint32(g+8)))
	if base.F32_eq(ak, aH) != 0 {
		goto E
	}
F:
	g = g + 16
	goto C
d:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + S
	e = e + S
	goto q
r:
	P = base.B2i32(uint32(O) <= 4)
	goto s
t:
	base.MemoryCopy(m, c, K, e)
	goto u
h:
	if p == 0 {
		A = n
		B = n
		goto e
	}
	aI = *(*float32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aB
	m.StepsLeft = b - 1
	Fn1002(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f32_s(aI) + Z*-3600
	ab = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(u == ab)|base.B2i32(u != ac) != 0 {
		y = u
		z = ac
		goto i
	}
	v = 8899733
	w = c + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if q == 0 {
		y = q
		z = x
		goto i
	}
	ad = 1
	if q == x {
		v = v + ad
		w = w + ad
		goto G
	}
	y = q
	z = x
i:
	if y-z != 0 {
		ag = ab
		ah = aa
		goto y
	}
	A = 1
	B = aa
	goto e
j:
	p = f
	goto h
b:
	p = i
	goto h
B:
	m.StepsLeft = b - 1
	ay = Fn1009(m, c, V)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto H
	}
	X = h
	Y = o
I:
	h = X
	o = Y
	f = f + 16
	goto A
H:
	if 1&base.B2i32(h == 0) != 0 {
		goto j
	}
	aG = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(aG, ak) != 0 {
		goto j
	}
	if h != 0 {
		goto J
	}
	W = f
K:
	X = 1
	Y = W
	goto I
J:
	W = o
	goto K
D:
	i = 0
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA == n {
		i = g
		goto b
	}
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ae
	af = 1
	goto x
L:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
g:
	goto L
}
func Fn1593(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, k, v, w, S, q, T, U, x, y, V, c, r, W, z int32
	var A, X, B, C, D, E, F, G, Y, H, s, I, l, J, Z, n int32
	var K, aa, L, g, h, t, o, N, O, ab, i, ac, ad, ae, d, e int32
	var j, af, ag, ah, f, ai, P, aj, p, ak, Q int32
	u = 0
	R = m.G0
	k = R - 256
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto i
	}
	q = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn708(m, q, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if y == 0 {
		B = x
		C = q
		goto k
	}
	c = y
l:
	if v == 1 {
		goto d
	}
	r = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto m
	}
	z = 2
	m.StepsLeft = b - 1
	A = Fn708(m, r, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if A != 0 {
		s = A
		goto e
	}
	B = z
	C = r
k:
	D = 9
	E = B
	F = C
	G = 4
n:
	m.StepsLeft = b - 1
	Fn691(m, D, E, 0, G, F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
o:
	m.G0 = k + 256
	m.StepsLeft = b
	return
a:
	j = d - 16
	if e == j {
		goto p
	}
	if d == 16 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn5032(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if j != 0 {
		goto r
	}
s:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(aj)
	p = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ak&64 != 0 {
		goto t
	}
	Q = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto o
v:
	m.StepsLeft = b - 1
	Fn1589(m, I, J, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	i = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i + 16
	e = ae
	goto a
d:
	L = 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = g
	t = g + L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		d = L
		e = g
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+(c+15)))))
	if uint32(o) <= 32 {
		goto A
	}
	d = h + 16
	e = g
	goto a
e:
	I = s + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if J != 1 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	n = l
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto C
	}
	K = n - 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n+(c+15)))))
	if aa == Z {
		n = K
		goto B
	}
	d = K + 17
	e = l
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		goto d
	}
	s = H
	goto e
i:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		D = w
		E = u
		F = u
		G = 0
		goto n
	}
b:
	m.StepsLeft = b
	return
j:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	c = U
	goto l
C:
	d = 16
	e = l
	goto a
c:
	O = 1
	h = h - O
	t = t - O
	goto z
g:
	if o == 0 {
		goto c
	}
	d = t
	e = g
	goto a
A:
	if o&59 == 9 {
		goto c
	}
	N = o - 10
	if 22 < uint32(N) {
		goto g
	}
	if int32(1)<<(uint(N)%32)&4194311 != 0 {
		goto c
	}
	goto g
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c+15)))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+ac))))
	if ad != 0 {
		i = i - 1
		goto w
	}
	goto y
h:
	p = c
	goto f
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	goto h
q:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ah
	goto f
r:
	P = 16
	base.MemoryCopy(m, f+P, c+P, j)
	goto s
t:
	Q = 6
	goto u
}
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, h, J, r, K, L, N, w, O, i, x, P, Q, j, d int32
	var k, R, s, S, T, U, y, V, z, W, X, t, l, A, n, B int32
	var Y, o, C, Z, aa, f, ab, ac, ad, D, p, g, ae, af, e, ag int32
	var E, ah, ai, q, aj, F, u, G, H, ak, v, al int32
	I = m.G0
	c = I - 288
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		j = l1
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	if r&65280 != 0 {
		goto h
	}
	w = r
i:
	if w&255 == 6 {
		goto j
	}
	i = c + 16
	m.StepsLeft = b - 1
	x = Fn721(m, i, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 0 {
		j = i
		d = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = i
	H = l2
k:
	m.StepsLeft = b - 1
	Fn4700(m, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = H
l:
	if v == c {
		goto m
	}
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		t = l2
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if s&65280 != 0 {
		goto n
	}
	y = s
o:
	if y&255 == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	z = Fn721(m, c, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z != 0 {
		t = c
		l = z
		goto c
	}
	m.StepsLeft = b - 1
	Fn696(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = c
q:
	if j != c+16 {
		v = u
		goto l
	}
	G = j
	H = u
	goto k
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	w = N
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = c + 16
	d = O
	goto b
a:
	m.StepsLeft = b
	return
c:
	A = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1589(m, A, B, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto t
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ad
	p = f + 16
v:
	g = p - 16
	if g == D {
		goto e
	}
	if p != 16 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	q = ai
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aj&64 != 0 {
		goto y
	}
	F = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	u = t
	goto q
n:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = U
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = c
	l = V
	goto c
g:
	q = d
	goto f
w:
	m.StepsLeft = b - 1
	e = Fn5032(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if g != 0 {
		goto A
	}
B:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(ah)
	q = e
	goto f
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	goto g
C:
	if n != 0 {
		goto x
	}
	goto e
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = n
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto C
	}
	C = o - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d+15)))))
	if Z == Y {
		o = C
		goto D
	}
	D = n
	p = C + 17
	goto v
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d+15)))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(c+32)))))
	if ac != 0 {
		f = f - 1
		goto s
	}
	goto u
A:
	E = 16
	base.MemoryCopy(m, e+E, d+E, g)
	goto B
y:
	F = 6
	goto z
m:
	m.StepsLeft = b - 1
	Fn4700(m, v)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, E, bo, ag, bp, bq, br, aF, bs, F, aG, bt, bu, G, h int32
	var H, bv, ah, bw, bx, by, aH, bz, aI, bA, bB, I, w, aJ, x, d int32
	var g, e, p, J, bC, K, ai, L, bD, N, aj, O, bE, aK, P, ak int32
	var Q, bF, aL, j, k, y, aM, bG, R, al, bH, aN, aO, aP, aQ, am int32
	var aR, an, q, r, S, aS, bI, aT, aU, aV, ao, aW, aX, aY, aZ, bJ int32
	var f, s, i, T, bK, a0, U, ap, V, bL, a1, W, aq, X, bM, ar int32
	var Y, as, Z, bN, a2, a3, l, n, z, a4, bO, aa, at, bP, a5, a6 int32
	var a7, a8, au, a9, av, t, u, ab, ba, bQ, bb, bc, v, bR, aw, ax int32
	var ay, bd, be, bf, az, bg, aA, bS, A, ac, ad, aB, bT, bh, bi, o int32
	var B, bU, bV, bW, bX, bj, aC, bY, ae, aD, C, D, bZ, bk, b0, af int32
	var bl, bm, b1, aE, b2 int32
	bn = m.G0
	c = bn - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bo == 6 {
		G = l1
		h = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	if ag&65280 != 0 {
		goto r
	}
	aF = ag
s:
	if aF&255 == 6 {
		goto t
	}
	F = c + 16
	m.StepsLeft = b - 1
	aG = Fn721(m, F, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aG != 0 {
		G = F
		h = aG
		goto g
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bl = F
	bm = l2
u:
	m.StepsLeft = b - 1
	Fn4700(m, bl)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = bm
v:
	if aE == c {
		goto w
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bv == 6 {
		I = l2
		w = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	if ah&65280 != 0 {
		goto x
	}
	aH = ah
y:
	if aH&255 == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn721(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aI != 0 {
		I = c
		w = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn696(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	af = c
l:
	if G != c+16 {
		aE = af
		goto v
	}
	bl = G
	bm = af
	goto u
r:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = br
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 16
	h = bs
	goto g
a:
	m.StepsLeft = b
	return
h:
	aJ = 16
	x = w + aJ
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h + aJ
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch e {
	case 0:
		ae = g
		aD = d
		goto i
	case 1:
		goto A
	default:
	}
	if uint32(d) < uint32(e) {
		goto d
	}
	ao = g + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(e)) == 0 {
		goto B
	}
	bS = m.G0
	A = bS - 1024
	m.G0 = A
	if uint32(ao-g) <= uint32(e-1) {
		goto j
	}
	ac = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 1024 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac+A))) = e + 1
	ac = ac + 4
	goto C
x:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aH = by
	goto y
z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c
	w = bz
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	af = I
	goto l
i:
	C = g - ae + aD
	m.StepsLeft = b - 1
	D = Fn5032(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bk = D + 16
	if C != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bk))) = uint8(b0)
	af = I
	goto l
m:
	if aC == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aC
	aD = bY
	goto i
A:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	J = 0
	if base.B2i32(g&3 == J)|base.B2i32(d == J) == J {
		goto G
	}
	j = g
	k = d
	y = base.B2i32(d != J)
e:
	if y == 0 {
		goto n
	}
	aM = p & 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aM == bG)|base.B2i32(uint32(k) < 4) == 0 {
		goto H
	}
	aR = j
	an = k
I:
	if an == 0 {
		goto n
	}
	q = aR
	r = an
b:
	S = q
	aS = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p&255 == bI {
		goto K
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto J
	}
n:
	aV = 0
L:
	aC = aV
	goto m
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == p&255 {
		goto M
	}
	K = d - 1
	ai = 0
	L = h + 17
	if base.B2i32(L&3 == ai)|base.B2i32(K == ai) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ai)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == p&255 {
		q = L
		r = K
		goto b
	}
	N = d - 2
	aj = 0
	O = h + 18
	if base.B2i32(O&3 == aj)|base.B2i32(N == aj) != 0 {
		j = O
		k = N
		y = base.B2i32(N != aj)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == p&255 {
		q = O
		r = N
		goto b
	}
	aK = 3
	P = d - aK
	ak = 0
	Q = h + 19
	if base.B2i32(Q&aK == ak)|base.B2i32(P == ak) != 0 {
		j = Q
		k = P
		y = base.B2i32(P != ak)
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF == p&255 {
		q = Q
		r = P
		goto b
	}
	aL = d - 4
	j = h + 20
	k = aL
	y = base.B2i32(aL != 0)
	goto e
M:
	q = g
	r = d
	goto b
H:
	R = j
	al = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = bH ^ aM*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = al
		goto b
	}
	aP = 4
	aQ = R + aP
	am = al - aP
	if 3 < uint32(am) {
		R = aQ
		al = am
		goto N
	}
	aR = aQ
	an = am
	goto I
K:
	aV = S
	goto L
B:
	aW = e - 2
	aX = ao - e
	aY = 1
	aZ = e - aY
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	f = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(f) {
		goto d
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aX + aY - f
	T = 0
	if base.B2i32(f&3 == T)|base.B2i32(i == T) == T {
		goto P
	}
	l = f
	n = i
	z = base.B2i32(i != T)
f:
	if z == 0 {
		goto o
	}
	a4 = s & 255
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a4 == bO)|base.B2i32(uint32(n) < 4) == 0 {
		goto Q
	}
	a9 = l
	av = n
R:
	if av == 0 {
		goto o
	}
	t = a9
	u = av
c:
	ab = t
	ba = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if s&255 == bQ {
		goto T
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		ab = ab + bb
		ba = bc
		goto S
	}
o:
	v = 0
U:
	if v == 0 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+v))))
	if bR == bJ {
		goto V
	}
W:
	f = v + 1
	goto O
P:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == s&255 {
		goto X
	}
	a0 = 1
	U = i - a0
	ap = 0
	V = f + a0
	if base.B2i32(V&3 == ap)|base.B2i32(U == ap) != 0 {
		l = V
		n = U
		z = base.B2i32(U != ap)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bL == s&255 {
		t = V
		u = U
		goto c
	}
	a1 = 2
	W = i - a1
	aq = 0
	X = f + a1
	if base.B2i32(X&3 == aq)|base.B2i32(W == aq) != 0 {
		l = X
		n = W
		z = base.B2i32(W != aq)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bM == s&255 {
		t = X
		u = W
		goto c
	}
	ar = 3
	Y = i - ar
	as = 0
	Z = f + ar
	if base.B2i32(Z&ar == as)|base.B2i32(Y == as) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != as)
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN == s&255 {
		t = Z
		u = Y
		goto c
	}
	a2 = 4
	a3 = i - a2
	l = f + a2
	n = a3
	z = base.B2i32(a3 != 0)
	goto f
X:
	t = f
	u = i
	goto c
Q:
	aa = l
	at = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = bP ^ a4*16843009
	a6 = -2139062144
	if (16843008-a5|a5)&a6 != a6 {
		t = aa
		u = at
		goto c
	}
	a7 = 4
	a8 = aa + a7
	au = at - a7
	if 3 < uint32(au) {
		aa = a8
		at = au
		goto Y
	}
	a9 = a8
	av = au
	goto R
T:
	v = ab
	goto U
V:
	aw = 0
	if aW == aw {
		aA = aw
		goto p
	}
	ax = w + 17
	ay = v + 1
	bd = aW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if be == bf {
		goto aa
	}
	aA = be - bf
p:
	if aA == 0 {
		ae = v
		aD = d
		goto i
	}
	goto W
aa:
	az = 1
	bg = bd - az
	if bg != 0 {
		ax = ax + az
		ay = ay + az
		bd = bg
		goto Z
	}
	aA = aw
	goto p
ab:
	aC = bj
	goto m
q:
	m.G0 = A + 1024
	goto ab
j:
	bj = 0
	goto q
D:
	ad = e
	aB = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto ad
	}
	bi = ao - e
	o = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) < uint32(o) {
		goto j
	}
	B = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		bj = o
		goto q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bU == bV {
		B = B + 1
		goto af
	}
	if o == bi {
		goto j
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	bX = *(*int32)(unsafe.Add(a, uint32(A+bW<<2)))
	o = o + bX
	goto ae
ad:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(A+bT<<2))) = ad
	bh = 1
	ad = ad - bh
	aB = aB + bh
	goto ac
E:
	base.MemoryCopy(m, bk, ae, C)
	goto F
w:
	m.StepsLeft = b - 1
	Fn4700(m, aE)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aB, i, N, aC, u, aD, aE, O, P, aF, f, v, aG, aH, Q int32
	var R, aI, j, aJ, w, aK, S, T, aL, aM, aN, g, U, aO, V, W int32
	var aP, x, X, o, Y, Z, aa, aQ, e, d, c, p, aR, y, ab, ac int32
	var aS, ad, z, ae, af, ag, aT, ah, aU, ai, A, aj, ak, aV, h, aW int32
	var B, C, D, al, am, an, E, ao, F, q, aX, l, r, s, ap, aq int32
	var ar, k, G, H, I, J, aY, aZ, a0, a1, a2, t, K, L, as, at int32
	var au, av, aw, ax, ay, az, aA, a3 int32
	n = 0
	aB = m.G0
	i = aB - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N&-2 != 2 {
		goto m
	}
	u = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aD == 6 {
		goto n
	}
	O = 1
	m.StepsLeft = a - 1
	P = Fn708(m, u, O)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if P == 0 {
		as = u
		at = O
		goto g
	}
	f = P
o:
	v = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aG == 6 {
		goto p
	}
	Q = 2
	m.StepsLeft = a - 1
	R = Fn708(m, v, Q)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if R == 0 {
		as = v
		at = Q
		goto g
	}
	j = R
q:
	if N == 2 {
		goto r
	}
	w = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aK == 4 {
		goto s
	}
	T = 3
	m.StepsLeft = a - 1
	aL = Fn715(m, w, i+12, T)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		au = w
		av = T
		aw = 0
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, uint32(i)+12))
	g = aN
t:
	if 0 <= g {
		goto u
	}
	if g != -2147483648 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn698(m, 3, 8987763, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn691(m, aA, ay, 0, az, ax)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn690(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		ax = n
		ay = n
		az = n
		aA = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	ax = au
	ay = av
	az = aw
	aA = 9
	goto i
g:
	au = as
	av = at
	aw = 4
	goto h
n:
	aE = *(*int32)(unsafe.Add(b, uint32(u)))
	f = aE
	goto o
p:
	aH = *(*int32)(unsafe.Add(b, uint32(v)))
	j = aH
	goto q
e:
	p = j + 16
	switch c {
	case 0:
		L = e
		goto f
	case 1:
		goto x
	default:
	}
	z = e - d
	ae = 0
	if ae < z {
		goto y
	}
	af = ae
z:
	if uint32(af) < uint32(c) {
		goto c
	}
	if base.B2i32(1023 < z)&base.B2i32(3 <= uint32(c)) == 0 {
		goto A
	}
	q = 0
	aX = m.G0
	l = aX - 1024
	m.G0 = l
	if uint32(e-d) <= uint32(c-1) {
		t = q
		goto d
	}
	r = q
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(r+l))) = c + 1
	r = r + 4
	goto B
j:
	aa = f + 16
	aQ = *(*int32)(unsafe.Add(b, uint32(j)+12))
	e = aa + Y
	d = aa + Z
	c = aQ
	goto e
r:
	aJ = *(*int32)(unsafe.Add(b, uint32(f)+12))
	Y = aJ
	Z = 0
	goto j
s:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = S
	g = S
	goto t
u:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(g) <= uint32(U) {
		Y = U
		Z = g
		goto j
	}
	m.StepsLeft = a - 1
	Fn698(m, 3, 8987763, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	x = f + 16
	X = x + V
	o = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if uint32(W) < uint32(o) {
		e = X
		d = x
		c = o
		goto e
	}
	e = X + g + o
	d = x
	c = o
	goto e
v:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	W = 0 - g
	if uint32(W) <= uint32(V) {
		goto D
	}
	goto w
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = L - f - 16
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
k:
	if K != 0 {
		L = K
		goto f
	}
	goto c
x:
	aR = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	y = e - d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto F
	}
	ab = y - 1
	ac = ab + d
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aS != aR&255 {
		y = ab
		goto E
	}
	ad = ac
G:
	K = ad
	goto k
F:
	ad = 0
	goto G
y:
	af = z
	goto z
A:
	ag = c - 2
	aT = int32(*(*int8)(unsafe.Add(b, uint32(j)+16)))
	ah = c - 1
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(p+ah))))
	ai = e - c
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = ai - d + 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto J
	}
	aj = A - 1
	ak = aj + d
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aV != aT&255 {
		A = aj
		goto I
	}
	h = ak
K:
	if h == 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h+ah))))
	if aW == aU {
		goto L
	}
M:
	if uint32(d) <= uint32(h) {
		ai = h - 1
		goto H
	}
	goto c
J:
	h = 0
	goto K
L:
	B = 0
	if ag == B {
		F = B
		goto l
	}
	C = j + 17
	D = h + 1
	al = ag
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am == an {
		goto O
	}
	F = am - an
l:
	if F == 0 {
		L = h
		goto f
	}
	goto M
O:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto N
	}
	F = B
	goto l
P:
	K = t
	goto k
d:
	m.G0 = l + 1024
	goto P
C:
	s = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = s - 1
	if !(ap < 0) {
		a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s+(p-1)))))
		*(*int32)(unsafe.Add(b, uint32(l+a2<<2))) = s
		s = ap
		goto Q
	}
	aq = e
	ar = c
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = aq - ar
	if uint32(k) < uint32(d) {
		t = q
		goto d
	}
	G = c
	H = k
	I = p
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto T
	}
	J = 1
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aY == aZ {
		G = G - J
		H = H + J
		I = I + J
		goto S
	}
	if d == k {
		t = q
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	a1 = *(*int32)(unsafe.Add(b, uint32(l+a0<<2)))
	aq = k
	ar = a1
	goto R
T:
	t = k
	goto d
}
func Fn1711(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, c, T, u, U, v, w, x, k, V, W, y, z, X, g int32
	var l, Y, Z, A, aa, ab, B, C, D, E, F, G, H, ac, I, ad int32
	var e, ae, d, af, n, h, ag, ah, ai, aj, ak, J, K, o, i, al int32
	var am, an, ao, p, j, f, ap, aq, ar, as, L, q, N, O, at, au int32
	var r, P, Q, av, s, R int64
	t = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v-12)))
	x = *(*int32)(unsafe.Add(b, uint32(v-16)))
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	y = 1
	m.StepsLeft = a - 1
	z = Fn708(m, k, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		g = z
		goto c
	}
	E = 9
	F = k
	G = y
	H = 4
k:
	m.StepsLeft = a - 1
	Fn691(m, E, G, 0, H, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if I == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if e <= 0 {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn5032(m, e&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	n = I - 1
	if 256 <= uint32(n) {
		goto n
	}
	r = base.I64_extend_i32_u(n)
	P = int64(uint64(r)>>1) | r
	Q = int64(uint64(P)>>2) | P
	J = 16
	K = 0
	o = K
	i = K
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) <= uint32(i) {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[2]))
	if an != 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(b, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	p = ao
	j = o
	f = i
	s = av & ((int64(uint64(Q)>>4) | Q) * 72340172838076673)
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		o = j
		i = f
		goto e
	}
	R = s & 255
	if uint64(r) < uint64(R) {
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g+J+base.I32_wrap_i64(R)))))
	*(*uint8)(unsafe.Add(b, uint32(f+(d+J)))) = uint8(as)
	L = 0
	q = f + 1
	if uint32(e) <= uint32(q) {
		o = L
		i = q
		goto e
	}
	N = L
	O = q
q:
	p = p - 1
	j = N
	f = O
	s = int64(uint64(s) >> 8)
	goto o
h:
	E = D
	F = B
	G = C
	H = 0
	goto k
i:
	u = 2
	m.StepsLeft = a - 1
	Fn690(m, u, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		B = t
		C = t
		D = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
c:
	l = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Y == 4 {
		goto r
	}
	A = 2
	m.StepsLeft = a - 1
	aa = Fn715(m, l, c+28, A)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	B = l
	C = A
	D = 9
	goto h
j:
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	g = W
	goto c
r:
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = Z
	goto d
l:
	m.StepsLeft = a - 1
	Fn703(m, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn698(m, 2, 8973360, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e)+16)) = uint8(at)
	goto b
n:
	h = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == e {
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, 0, n)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[2]))
	if aj != 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(g+16+ah))))
	*(*uint8)(unsafe.Add(b, uint32(h+d+16))) = uint8(ak)
	h = h + 1
	goto s
p:
	if j < 50 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	aq = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	Fn4523(m, aq, 8470879, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
t:
	N = j + 1
	O = f
	goto q
}
func Fn1804(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, ai, aj, A, s, ak, c, l, B, al, am, g, an, C, D int32
	var E, ao, t, F, ap, n, aq, ar, as, e, h, i, o, at, u, G int32
	var H, I, J, K, f, v, j, L, w, au, N, O, P, av, Q, R int32
	var S, T, U, V, W, X, p, x, q, Y, aw, ax, Z, aa, r, y int32
	var ay, ab, az int32
	var aA int64
	var aB, ac, k, ad, ae, af, ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	A = 10
j:
	s = 0
	m.StepsLeft = b - 1
	Fn691(m, A, d, s, s, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	c = l0 + 48
	l = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto k
	}
	switch B - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	V = l
	W = c
	X = 1
n:
	p = V
	x = X
	q = W
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	if uint32(d) <= uint32(p) {
		r = q
		goto c
	}
	x = 0
	goto b
h:
	z = 1
	m.StepsLeft = b - 1
	Fn690(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		A = z
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if B != 7 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn1802(m, am, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8446631, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn696(m, 1, 6, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C&65280 == 0 {
		n = g
		goto d
	}
	if C&255 == 10 {
		goto r
	}
	t = g
s:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
	n = t
d:
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	m.StepsLeft = b
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = D + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ao == 0 {
		n = E
		goto d
	}
	t = E
	goto s
c:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	V = T
	W = U
	X = 0
	goto n
f:
	f = I
	v = K
	j = J
	k = ac
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	N = c + f<<4
	ad = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.F64_lt(k, ad)
	if O != 0 {
		goto w
	}
	ae = k
x:
	if O != 0 {
		goto y
	}
	P = j
z:
	ah = ae
	S = P
A:
	f = f + 1
	v = 0
	j = S
	k = ah
	goto g
B:
	I = h
	J = o
	ac = base.F64_convert_i32_s(e)
	K = 1
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	I = l
	J = c
	ac = aB
	K = 0
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = as
	h = l
	i = l0 - -64
	o = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		m.StepsLeft = b
		return
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch at - 4 {
	case 0:
	case 1:
		goto B
	default:
		T = h
		U = o
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < u {
		goto D
	}
	G = o
E:
	if u < e {
		goto F
	}
	H = u
G:
	e = H
	h = h + 1
	i = i + 16
	o = G
	goto C
D:
	G = i
	goto E
F:
	H = e
	goto G
H:
	v = 1
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	af = base.F64_convert_i32_s(av)
	Q = base.F64_lt(k, af)
	if Q != 0 {
		goto J
	}
	ag = k
K:
	if Q != 0 {
		goto L
	}
	R = j
M:
	ah = ag
	S = R
	goto A
v:
	if uint32(d) <= uint32(f) {
		r = j
		goto c
	}
	L = 4
	w = c + f<<(uint(L)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch au - L {
	case 0:
		goto I
	case 1:
		goto H
	default:
		T = f
		U = j
		goto e
	}
w:
	ae = ad
	goto x
y:
	P = N
	goto z
J:
	ag = af
	goto K
L:
	R = w
	goto M
o:
	Y = c + p<<4
	m.StepsLeft = b - 1
	aw = Fn4756(m, Y, q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto N
	}
	Z = q
O:
	aa = 1
	p = p + aa
	x = aa
	q = Z
	goto b
N:
	Z = Y
	goto O
t:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	goto u
}
func Fn1846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, af, k, E, ag, F, ah, r, G, H, ai, l, aj, ak int32
	var I, al, n, J, K, am, L, an, N, O, c, ao, P, Q, R, g int32
	var o, s, S, T, t, h, U, V, ap, e, u, aq, ar, as, W, X int32
	var Y, at, i, p, Z, au, av, aw, aa, q, f, ax, v, ay, az, aA int32
	var aB, aC, aD, d, aE, aF, j, ab, w, aG, ac, aH, ad, ae, aI, aJ int32
	var x, y, z, A, aK int32
	var aL int64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	k = l0 + 48
	E = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 7 {
		goto j
	}
	F = 1
	if C == F {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 2 {
	case 0:
		goto c
	case 1:
		l = F
		goto d
	default:
	}
	r = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	H = Fn712(m, G, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H == 2 {
		x = G
		y = E
		z = r
		A = r
		goto b
	}
	l = base.B2i32(H != 0)
d:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	m.StepsLeft = b - 1
	I = Fn4561(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = 0
	if l|base.B2i32(J&4 == K) == K {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = 1
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = at + X*(J<<(uint(Y)%32)&8^24)
	p = X - Y
	Z = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == -1 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if au&4 != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(i-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aa = aw
	q = av
	f = i - 24
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ax != 0 {
		goto o
	}
p:
	i = f
	p = p - 1
	Z = q
	goto l
b:
	m.StepsLeft = b - 1
	Fn691(m, y, z, 0, A, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	D = 1
	m.StepsLeft = b - 1
	Fn690(m, D, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		x = 0
		y = D
		z = B
		A = B
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	x = k
	y = E
	z = 1
	A = 6
	goto b
c:
	l = 0
	goto d
e:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ + (g - aI)
	goto e
k:
	m.StepsLeft = b - 1
	Fn4567(m, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = an + N<<(uint(O)%32)
	R = N
	g = P
	o = ao + P<<(uint(O)%32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Q
	S = 0 - R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	t = S + T
	if t == T {
		goto q
	}
	h = s - 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s-8))))
	if U == 10 {
		goto t
	}
	if U == 0 {
		s = h
		S = t
		goto s
	}
	e = h
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq != 0 {
		goto u
	}
	W = u
v:
	aL = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	Q = h
	R = 0 - t
	g = g + 1
	o = o + 16
	goto r
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap != 1 {
		e = h
		goto f
	}
	e = V + 8
	goto f
u:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	W = as
	goto v
m:
	aa = p
	q = Z
	f = i - 16
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto w
	}
	if l != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aC = Fn4605(m, v, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aE == 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(aF != 10)|base.B2i32(ab != 1) == 0 {
		goto y
	}
	ad = ab
	ae = j
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
h:
	goto p
w:
	m.StepsLeft = b - 1
	ay = Fn4592(m, v, q, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto g
x:
	m.StepsLeft = b - 1
	aA = Fn4603(m, v, aa, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto g
y:
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if ac&65280 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = aH
	ae = w
	goto z
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, c, q, al, am, an, ao, I, J, r, s, ap, aq, t, u int32
	var K, ar, L, v, N, O, as, P, w, at, au, av, aw, Q, i, ax int32
	var ay, az, aA, x, aB, aC, y, R, d, j, aD, aE, aF, g, e, S int32
	var T, U, V, aG, W, f, z, A, aH, aI, X, B, Y, aJ, Z, C int32
	var aa, k, l, aK, ab, aL, aM, ac, D, ad, E, F, aN, aO, G, H int32
	var aP, aQ, h, aR, aS, aT, ae, aU, af, aV, ag, ah, n, aW, aX, o int32
	var aY, aZ, a0, ai, a1, a2, a3, a4, a5, aj, a6, a7, a8, a9 int32
	_, _ = a3, a8
	p = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	an = Fn728(m, q, 8980964, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto c
	}
	I = 0
	if l2 != 0 {
		goto l
	}
	J = 627
m:
	r = base.B2i32(l2 != I)
	s = J
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = ap + 8
	u = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aq {
		goto p
	}
	K = u + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = t + 16
	if ar == 7 {
		t = L
		u = K
		goto o
	}
	v = L - 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N == 10 {
		goto q
	}
	P = v
	w = N
r:
	switch w {
	case 0:
		Q = 8620802
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn686(m, w)
	a = m.M
	b = m.StepsLeft
	i = aw
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, K, 8599598, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 57619192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57619144
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	al = Fn728(m, q, 8662023, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto c
	}
	r = p
	s = 626
	goto n
a:
	m.StepsLeft = b
	return
l:
	J = I
	goto m
p:
	m.StepsLeft = b - 1
	ay = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = aB
	R = p
	d = aC
	j = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aD&4 != 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aF
	e = aE
	S = j
	T = d + 24
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U != 10 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG == 1 {
		goto z
	}
	W = d
A:
	f = W
B:
	if e != 0 {
		goto C
	}
	G = 16
	H = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(H) < uint32(aP) {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a0 != 0 {
		goto F
	}
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn4603(m, a2, g, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	y = y - 1
	R = e
	d = T
	j = S
	goto v
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	w = as
	goto r
g:
	i = Q
	goto d
t:
	Q = 8667596
	goto g
s:
	i = 8681743
	goto d
u:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = av + 16
	goto d
w:
	g = j
	e = R
	S = j + 1
	T = d + 16
	goto x
y:
	if U != 0 {
		f = d
		goto B
	}
	goto b
z:
	W = V + 8
	goto A
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a5 != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a8 = Fn4592(m, a7, e, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	z = 16
	A = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aH) <= uint32(A) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aI+z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(Y|aJ)<<2)))
	if Z == -1 {
		goto h
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == e {
		E = C
		goto i
	}
	k = C
	l = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aK != Y) != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != aL {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn24540(m, l+16, e+16, ab)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		E = k
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == -1 {
		goto h
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != e {
		k = D
		l = ad
		goto L
	}
	E = D
i:
	F = E
M:
	if F != 0 {
		goto N
	}
O:
	z = z + 16
	A = A + 1
	goto K
h:
	F = 0
	goto M
N:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	goto O
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aQ+G)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aR&4 != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = af + (aV|g)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto e
	}
	n = ah + af
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g == aW {
		goto R
	}
S:
	ag = n + 12
	goto Q
T:
	if o != 0 {
		goto U
	}
V:
	G = G + 16
	H = H + 1
	goto D
f:
	goto T
e:
	o = 0
	goto f
P:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aS) <= uint32(g) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = aT + g<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aU != 0 {
		o = ae
		goto f
	}
	goto e
R:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aX == 0 {
		o = n
		goto f
	}
	goto S
U:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto V
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + 1
	goto G
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
	goto J
}
func Fn2194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, V, c, q, w, W, l, X, x, y, Y, z, Z, n, A, B int32
	var aa, C, D, o, r, ab, ac, E, ad, ae, F, G, H, I, e, f int32
	var g, h, af, i, ag, ah, ai, aj, J, K, ak, al, j, am, s, L int32
	var N, O, P, an, ao, ap, aq, Q, ar, as, d, at, R, p, t, u int32
	var au, S, av, T, U, v, aw, ax, ay, az int32
	k = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto g
	}
	l = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		n = z
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, 12))
	C = 0
	D = Z
i:
	o = 0
	if q == 1 {
		i = o
		goto c
	}
	r = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto j
	}
	E = 2
	m.StepsLeft = b - 1
	ad = Fn715(m, r, c+12, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	e = 9
	f = r
	g = o
	h = E
d:
	m.StepsLeft = b - 1
	Fn691(m, e, h, 0, g, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if D == 0 {
		goto k
	}
	if i != 0 {
		goto l
	}
	J = 0
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 3 <= uint32(K) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	j = Fn3222(m, C+16, c+8, J, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn4561(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	m.StepsLeft = b - 1
	Fn4567(m, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = at + R<<4
	t = 0
	u = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto q
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = U
	v = j + R
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax + (v - aw)
	if j == U {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4984(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		e = w
		f = k
		g = k
		h = k
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	A = 16
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	aa = Fn24553(m, n+A)
	a = m.M
	b = m.StepsLeft
	if B == aa {
		C = n
		D = B
		goto i
	}
	e = 9
	f = l
	g = A
	h = 1
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	y = Fn708(m, l, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto e
	}
	e = 9
	f = l
	g = 16
	h = x
	goto d
f:
	F = 3
	if q != F {
		i = o
		goto c
	}
	G = l0 + 80
	H = 9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == H {
		goto r
	}
	if I == 1 {
		i = o
		goto c
	}
	e = H
	f = G
	g = 15
	h = F
	goto d
j:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	goto f
r:
	i = G
	goto c
k:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	ai = Fn101(m, i, 8422293, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = ai
	goto m
n:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8474195, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == 0 {
		goto s
	}
	O = L
t:
	if uint32(s) <= 76 {
		goto u
	}
	P = 0
v:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[8]))))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	ap = Fn24441(m, an+56375288, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8526115, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	N = 74433188
	*(*int32)(unsafe.Add(a, _consts[7])) = N
	O = N
	goto t
u:
	P = s
	goto v
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(au+t)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if av&64 != 0 {
		goto w
	}
	T = 262
x:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = T
	p = p + 16
	t = t + 4
	u = u - 1
	goto p
w:
	T = 6
	goto x
}
func Fn2981(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, U, y, V, q, W, X, z, A, Y, B, C, D, E, Z int32
	var r, F, j, G, e, aa, s, t, h, k, l, H, ab, u, n, I int32
	var J, K, c, f, L, ac, v, N, ad, o, ae, O, P, af, ag, ah int32
	var ai, aj, ak, d, i, g, al, am, Q, an, ao, R, ap, aq, ar, as int32
	var at, au, av, p, S, aw, ax, T int32
	w = 0
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != x {
		goto f
	}
	q = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto g
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn708(m, q, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		r = A
		goto d
	}
	B = q
	C = 9
	D = z
	E = 4
h:
	m.StepsLeft = b - 1
	Fn691(m, C, D, 0, E, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	F = r + 16
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		goto i
	}
j:
	p = 0
k:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax&64 != 0 {
		goto m
	}
	T = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	m.StepsLeft = b
	return
f:
	y = 1
	m.StepsLeft = b - 1
	Fn690(m, y, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		B = w
		C = x
		D = w
		E = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	r = X
	goto d
i:
	G = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(j), float64(0.75))))
	m.StepsLeft = b - 1
	e = Fn5032(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = F + j
	t = e + 16
	h = F
	k = t
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(h) {
		d = h
		i = k
		g = l
		goto e
	}
	H = h + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ab & 63
	if u == 32 {
		goto p
	}
	n = u ^ 32
	if uint32(j) < uint32(n) {
		goto b
	}
	if u == 13 {
		goto q
	}
	I = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(n), float64(1.33))))
r:
	J = H + I
	if uint32(s) < uint32(J) {
		goto b
	}
	K = l + n
	c = h + 2
	f = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = c - 1
	if uint32(L) < uint32(J) {
		goto t
	}
	if 44 < uint32(n) {
		h = c
		k = f
		l = K
		goto o
	}
	d = c - 1
	i = f
	g = K
e:
	if uint32(g) <= uint32(i-t) {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = 2
	an = int32(uint32(al)>>4)&3 | am<<(uint(Q)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(an)
	if uint32(g) < uint32(Q) {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	R = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aq = int32(uint32(ao)>>(uint(R)%32))&15 | ap<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aq)
	if g == R {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = ar&63 | as<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(at)
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(au)
	p = e
	goto k
b:
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
p:
	d = H
	i = k
	g = l
	goto e
q:
	I = 60
	goto r
t:
	if uint32(s) < uint32(c+3) {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = 4
	N = 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	o = 2
	ae = int32(uint32(ac)>>(uint(v)%32))&N | ad<<(uint(o)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	O = 1
	P = c + O
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = int32(uint32(af)>>(uint(o)%32))&15 | ag<<(uint(v)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f+O))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = ai&63 | aj<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(ak)
	c = c + v
	f = f + N
	goto s
l:
	S = 0
	m.StepsLeft = b - 1
	Fn24279(m, S, 2, 8650969, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	T = 6
	goto n
}
func Fn3093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, aL, c, Z, aa, G, l, H, n, I, ab, aM, aN, J, ac, ad int32
	var ae, K, L, aO, aP, aQ, af, u, aR, aS, aT, ag, ah, ai, aj, ak int32
	var al, aU, aV, aW, aX, N, aY, aZ, a0, f, a1, a2, d, a3, o, a4 int32
	var v, O, w, a5, x, P, y, a6, am, z, Q, A, a7, an, g, h int32
	var p, a8, B, R, a9, ao, ap, aq, ar, S, as, T, i, j, C, at int32
	var ba, au, av, q, aw, U, ax, bb, ay, az, aA, bc, aB, r, V, aC int32
	var W, D, X, Y, bd, aD, be, E, aE, bf, bg, s, aF, aG, aH, aI int32
	var aJ, F, k, bh, bi, bj, bk, aK, bl, bm, bn, e int32
	t = 0
	aL = m.G0
	c = aL - 4528
	m.G0 = c
	Z = 8975445
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa != 0 {
		goto k
	}
	ae = Z
l:
	K = ae
	L = 0
f:
	m.StepsLeft = a - 1
	aO = Fn24439(m, L)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	aQ = Fn24439(m, aP)
	b = m.M
	a = m.StepsLeft
	if aO-aQ != 0 {
		goto m
	}
	af = 7
n:
	u = l1 + af
	if l3&1 == 0 {
		goto o
	}
	N = 0
	m.StepsLeft = a - 1
	aY = Fn1451(m, u, c+432, N, N, N)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		goto p
	}
	f = c + 432
	m.StepsLeft = a - 1
	a1 = Fn1446(m, f)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		e = t
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn24553(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a3 = Fn24553(m, f)
	b = m.M
	a = m.StepsLeft
	o = 0
	if base.B2i32(f&3 == o)|base.B2i32(d == o) == o {
		goto q
	}
	g = f
	h = d
	p = base.B2i32(d != o)
d:
	if p == 0 {
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(47 == a8)|base.B2i32(uint32(h) < 4) == 0 {
		goto r
	}
	as = g
	T = h
s:
	if T == 0 {
		goto g
	}
	i = as
	j = T
c:
	C = i
	at = j
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 47 == ba {
		goto u
	}
	au = 1
	av = at - au
	if av != 0 {
		C = C + au
		at = av
		goto t
	}
g:
	q = 0
v:
	if q != 0 {
		goto w
	}
	aw = o
x:
	if aw != 0 {
		s = q
		goto e
	}
	if q != 0 {
		goto y
	}
	U = 0
z:
	ax = f + U
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bb = Fn24553(m, ax)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn24541(m, ax, 47, bb+1)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto B
	}
	r = ay
C:
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
	aC = r - (c + 432)
	if uint32(aC) <= uint32(r) {
		goto D
	}
	W = V
E:
	D = V
	X = r
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != W {
		goto G
	}
	aD = W
H:
	m.StepsLeft = a - 1
	be = Fn24830(m, c+432, c+288, 0)
	b = m.M
	a = m.StepsLeft
	if be != 0 {
		goto A
	}
	E = 0
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = E + X
	bf = 47
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(bf)
	if E == aD {
		s = aE
		goto e
	}
	E = E + 1
	goto I
k:
	G = l1 + 1
	l = Z
	H = 6
	n = aa
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	ab = 0
	if base.B2i32(I == ab)|base.B2i32(H == ab) != 0 {
		K = l
		L = n
		goto f
	}
	if n != I {
		goto K
	}
L:
	J = 1
	ac = l + J
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ad != 0 {
		G = G + J
		l = ac
		H = H - J
		n = ad
		goto J
	}
	ae = ac
	goto l
K:
	m.StepsLeft = a - 1
	aM = Fn24439(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aN = Fn24439(m, I)
	b = m.M
	a = m.StepsLeft
	if aM != aN {
		K = l
		L = n
		goto f
	}
	goto L
m:
	af = t
	goto n
a:
	m.G0 = c + 4528
	m.StepsLeft = a
	return e
o:
	m.StepsLeft = a - 1
	aR = Fn1446(m, u)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		e = t
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn24392(m, u, l2)
	b = m.M
	a = m.StepsLeft
	if 0 <= aT {
		e = 1
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(b, _consts[6]))
	ai = *(*int32)(unsafe.Add(b, _consts[7]))
	if ai == ag {
		goto M
	}
	ak = ai
N:
	if uint32(ah) <= 76 {
		goto O
	}
	al = 0
P:
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(al<<1)+uint32(_consts[8]))))
	aV = *(*int32)(unsafe.Add(b, uint32(ak)+20))
	m.StepsLeft = a - 1
	aW = Fn24441(m, aU+56375288, aV)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = aW
	m.StepsLeft = a - 1
	Fn3109(m, l0, l4, l3, 2, 1, 26, 8527702, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		e = ag
		goto a
	}
b:
	m.StepsLeft = a
	return 0
M:
	aj = 74433188
	*(*int32)(unsafe.Add(b, _consts[7])) = aj
	ak = aj
	goto N
O:
	al = ah
	goto P
p:
	m.StepsLeft = a - 1
	Fn3109(m, l0, l4, l3, 2, 1, 19, 8639038, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	e = t
	goto a
e:
	aF = c + 432
	if s != 0 {
		goto Q
	}
	aG = aF
R:
	aH = aG
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn24392(m, c+432, l2)
	b = m.M
	a = m.StepsLeft
	if aI < 0 {
		goto T
	}
U:
	F = aH
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = F + 1
	if k == aF+a3 {
		goto V
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bh != 0 {
		F = k
		goto h
	}
	bi = 47
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(F+2))))
	if bj == 0 {
		F = k
		goto h
	}
	aH = k
	goto S
q:
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if a4 == 47 {
		goto W
	}
	v = d - 1
	O = 0
	w = c + 433
	if base.B2i32(w&3 == O)|base.B2i32(v == O) != 0 {
		g = w
		h = v
		p = base.B2i32(v != O)
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a5 == 47 {
		i = w
		j = v
		goto c
	}
	x = d - 2
	P = 0
	y = c + 434
	if base.B2i32(y&3 == P)|base.B2i32(x == P) != 0 {
		g = y
		h = x
		p = base.B2i32(x != P)
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a6 == 47 {
		i = y
		j = x
		goto c
	}
	am = 3
	z = d - am
	Q = 0
	A = c + 435
	if base.B2i32(A&am == Q)|base.B2i32(z == Q) != 0 {
		g = A
		h = z
		p = base.B2i32(z != Q)
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if a7 == 47 {
		i = A
		j = z
		goto c
	}
	an = d - 4
	g = c + 436
	h = an
	p = base.B2i32(an != 0)
	goto d
W:
	i = f
	j = d
	goto c
r:
	B = g
	R = h
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	ao = a9 ^ 791621423
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		i = B
		j = R
		goto c
	}
	aq = 4
	ar = B + aq
	S = R - aq
	if 3 < uint32(S) {
		B = ar
		R = S
		goto X
	}
	as = ar
	T = S
	goto s
u:
	q = C
	goto v
w:
	aw = base.B2i32(d == 1)
	goto x
y:
	U = q - c - 431
	goto z
B:
	az = 0
	if U == 1 {
		s = az
		goto e
	}
	aA = c + 432
	m.StepsLeft = a - 1
	bc = Fn24553(m, aA)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aB = Fn24541(m, aA, 47, bc+1)
	b = m.M
	a = m.StepsLeft
	if aB == 0 {
		s = az
		goto e
	}
	r = aB
	goto C
D:
	W = aC
	goto E
Y:
	bg = 0
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(bg)
	D = D + 1
	X = Y
	goto F
G:
	Y = X - 1
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd == 47 {
		goto Y
	}
	aD = D
	goto H
Q:
	aG = s
	goto R
i:
	e = 0
	goto a
j:
	m.StepsLeft = a - 1
	bl = Fn847(m, aK, c+32, 256)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bl
	m.StepsLeft = a - 1
	Fn3109(m, l0, l4, l3, 2, 1, 26, 8527702, c+16)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	e = 0
	goto a
V:
	if 0 <= aI {
		goto Z
	}
	if l3&8 == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(b, _consts[6]))
	aK = bk
	goto j
aa:
	if l3&8 != 0 {
		aK = aJ
		goto j
	}
	goto i
T:
	aJ = *(*int32)(unsafe.Add(b, _consts[6]))
	if aJ != 20 {
		goto aa
	}
	goto U
Z:
	e = 1
	goto a
}
func Fn3263(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn3262(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, q, r, H, i, j, s, t, u, v, c, w, x, e, I int32
	var J, K, L, y, N, O, P, Q, z, R, S, T, U, V, f, W int32
	var X, Y, Z, aa, A, ab, ac, d, g, ad, B, ae, af, ag, ah, l int32
	var ai, h, aj, ak, al, C, am, an, n, ao, ap, o, D, aq, ar, as int32
	var at, p, au, E, av, F, aw, ax, ay int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 12 {
		goto h
	}
	i = k
	j = q
i:
	s = j & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	c = i
	w = j
l:
	x = w & 255
	switch x - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(x) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3513(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 1
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4699(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	j = H
	goto i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn4586(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		l = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn4604(m, l, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if al != 0 {
		goto r
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if D&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	goto b
j:
	d = i
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn3522(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3511(m, e, 0, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4422(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	if j&255 != 10 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn3320(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if X != 2 {
		d = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	m.StepsLeft = b - 1
	Fn3305(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4618(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	l = g
	goto g
q:
	m.StepsLeft = b - 1
	Fn3313(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	goto s
}
func Fn3589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, j, s, t, u, v, l, d, F, G, H, I, c, J, K, L int32
	var N, O, w, P, Q, g, e, R, x, S, T, U, V, h, f, W int32
	var X, k, n, y, Y, Z, i, aa, ab, ac, ad, ae, o, af, ag, p int32
	var z, ah, ai, aj, q, ak, A, al, B, am, an, ao, ap, r, aq, C int32
	var ar, D, as, at, au, av, aw int32
	_ = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch s - 7 {
	case 0:
		g = j
		goto f
	default:
		l = s
		d = j
	case 3:
		goto i
	}
j:
	if l == 8 {
		goto k
	}
	if uint32(l) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3581(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ao&6 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4699(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 1
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
c:
	m.StepsLeft = b - 1
	f = Fn4604(m, h, 57623504)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto n
	}
	if n != 8 {
		goto o
	}
	y = l0 + k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Y != 0 {
		i = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3323(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 57623504
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ag
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4699(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(R) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	x = Fn4586(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		h = x
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = V
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		g = u
		goto f
	}
	l = v
	d = u
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3580(m, F, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	c = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if K != 2 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	m.StepsLeft = b - 1
	Fn3305(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4618(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
p:
	h = e
	goto c
m:
	m.StepsLeft = b - 1
	Fn3313(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
n:
	i = l0 + k
	goto d
o:
	if n != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
}
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, d, G, j, h, k, w, H, I, c, l, J, K, n, L int32
	var N, O, o, e, P, Q, i, R, x, p, y, S, T, U, V, f int32
	var q, W, X, Y, Z, aa, ab, g, ac, r, ad, ae, s, z, af, ag int32
	var ah, ai, A, aj, ak, al, t, am, B, an, C, ao, ap, aq, u, ar int32
	var D, as, E, at, au, av int32
	_ = aa
	v = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto k
	}
	if k != 8 {
		goto l
	}
	w = l0 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if H != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn3323(m, h, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 57623504
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	n = Fn4722(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4699(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ar == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4699(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return av + 56
k:
	c = l0 + h
	goto d
l:
	if k != 1 {
		c = v
		goto d
	}
	c = h
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3593(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	o = K
	e = 0
	goto g
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x != 15 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ae
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if z&65280 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if W&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3592(m, q, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = f
	goto f
o:
	if x != 10 {
		f = i
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	y = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = y
		goto i
	}
	m.StepsLeft = b - 1
	Fn3573(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = y
	goto f
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3676(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g, h, C, D, E, F, b, G, H, k, I, r, J, s, K int32
	var L, N, O, i, l, P, t, Q, n, R, S, T, U, V, j, u int32
	var W, v, X, Y, Z, o, aa, ab, ac, p, w, ad, x, ae, af, e int32
	var ag, ah, y, ai, aj, ak, q, d, al, am, an, z, ao, ap, A, aq int32
	var f int32
	var ar, as, at, au, av int64
	B = m.G0
	g = B - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	b = Fn3342(m, h, D, g+12, E+F)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= 12 {
		goto h
	}
	j = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) <= uint32(j) {
		goto i
	}
	v = j
j:
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+v*20)+11)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Z
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 10 {
		goto k
	}
l:
	f = l1 + 28
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if I == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4699(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = N
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ak
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if al == 10 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = d
c:
	f = l1 + 28
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	e = Fn5008(m)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn4517(m, 8, 8736560, y)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj + 28
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	t = l << 1
	if int32(uint32(P)>>(uint(t)%32))&192 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S != 10 {
		goto n
	}
o:
	f = l1 + 28
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if int32(uint32(V)>>(uint(t)%32))&128 == 0 {
		goto e
	}
	goto o
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if W&64 == 0 {
		goto d
	}
	v = u
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(w) <= uint32(j) {
		goto p
	}
	x = j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+x*20)+11)))
	if af&4 == 0 {
		goto e
	}
	goto l
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ad&64 == 0 {
		goto e
	}
	x = w
	goto q
m:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ap == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	goto c
r:
	m.StepsLeft = c - 1
	Fn5028(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, e, x, U, V, W, i int32
	var X, Y, c, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn5032(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj&ai&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn5032(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, d+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, j+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4725(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, e+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, c+16, E)
	goto j
}
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, x, U, V, W, i, X int32
	var Y, c, e, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn5032(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai&aj&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn5032(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, j+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, d+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4725(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, c+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, e+16, E)
	goto j
}
func Fn4016(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, T, U, w, V, f, d, W, X, Y, Z, aa, n, x, ab int32
	var ac, o, p, ad, y, q, z, i, j, ae, A, af, ag, B, r, C int32
	var s, g, ah, ai, D, aj, ak, t, al, E, am, F, an, ao, ap, aq int32
	var ar, k, as, G, at, au, H, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, J, u, aG, aH, aI, e, h, aJ, aK, K, aL, L int32
	var N, aM, O, aN, P, Q, aO, aP int32
	var v, aQ, R float64
	_, _ = Y, ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn4725(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = w
	d = w
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&10 != 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if X&16 == 0 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aa
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto q
	}
	o = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if y == -1 {
		goto e
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == d {
		s = q
		goto f
	}
	i = q
	j = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != o) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn24540(m, j+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto e
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != d {
		i = r
		j = C
		goto s
	}
	s = r
f:
	g = s
t:
	if f == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4699(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if g == 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto v
	}
	k = g
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as&1 == 0 {
		goto x
	}
	c = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av - 3 {
	case 0:
		goto c
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	e = 0
b:
	h = e ^ 1
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aJ != 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 18 {
		goto I
	}
	if h&1 != 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aM != 1 {
		P = N
		goto j
	}
	Q = N
K:
	m.StepsLeft = b - 1
	aO = Fn3346(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b
	return aO
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = U
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	n = 57623672
	goto p
n:
	m.StepsLeft = b - 1
	Y = Fn3274(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ac
	goto r
e:
	g = 0
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ap
	goto i
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ar
	goto w
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G == 10 {
		goto L
	}
	H = G
M:
	h = base.B2i32(1 < uint32(H&255))
	goto i
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	H = au
	goto M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aI != 0)
	goto b
c:
	e = 1
	goto b
A:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(v, v) != 0 {
		goto N
	}
	R = v
O:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
	goto G
B:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(J) {
		goto c
	}
	u = 0
	if J == u {
		e = u
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aG == 48 {
		e = u
		goto b
	}
	goto c
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e = base.B2i32(aF != 0)
	goto b
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = base.B2i32(ay != 0)
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aw + 8
	goto y
N:
	m.StepsLeft = b - 1
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	R = aQ
	goto O
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aK
j:
	m.StepsLeft = b
	return P
P:
	if h&1 == 0 {
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aN == 1 {
		Q = O
		goto K
	}
	P = O
	goto j
I:
	if K == 34 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto R
	}
	L = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = L
	m.StepsLeft = b
	return l1 + 28
R:
	L = 3
	goto S
J:
	m.StepsLeft = b
	return l1 + 56
Q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, g, o, p, q, z, A, B, C, D, E, r, F int32
	var G, i, d, H, I, c, h, f, J, s, K, j, t, k, u, L int32
	var N, O, e, l, P, Q, R, v, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = x, O, T, V, Z, ab
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn3712(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	x = Fn737(m, n, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(p) <= uint32(q) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+60))
	r = (E+(p-q)+o)<<4 + 48
	m.StepsLeft = b - 1
	F = Fn5032(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = r
	d = F
g:
	if i != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f&255 != 8 {
		j = f
		goto c
	}
	if f&6291456 != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	j = f | 2097152
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j | 17170432
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[12])) = u
	if k&393216 == t {
		goto l
	}
	if k&131072 != 0 {
		goto m
	}
	if k&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = l0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b
	return ae + 28 | 1
a:
	m.StepsLeft = b
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	A = Fn5032(m, (z+o)<<4+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+60))
	i = D<<4 + 48
	d = A
	goto g
h:
	base.MemoryCopy(m, d, l0, i)
	goto i
j:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if J == 1727 {
		j = f
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[13])) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return N + 28 | 1
m:
	m.StepsLeft = b
	return 1
n:
	O = 57623816
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[13])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
	*(*int32)(unsafe.Add(a, _consts[15])) = l
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = R - e
	if v == 16384 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	if 31 < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if v == Y {
		Z = 57624924
		aa = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
		*(*int32)(unsafe.Add(a, _consts[19])) = e
		ab = 57624928
		ac = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, _consts[17])) = ac + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	if 31 < uint32(S) {
		goto d
	}
	T = 57624932
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[21])) = e
	V = 57624936
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = W + 1
	goto b
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, c, ae, i, z, n, d, af, ag, A, ah, B, C, ai, o int32
	var D, p, j, q, r, k, E, s, F, G, aj, t, f, H, ak, al int32
	var I, am, an, J, K, L, ao, N, ap, O, P, u, Q, R, S, T int32
	var U, V, g, v, l, w, x, W, X, aq, y, h, Y, ar, as, Z int32
	var at, au, aa, ab, av, ac int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(c) < uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + av
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(ac))) = 10715036
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	z = e - c
	if uint32(z) <= uint32(e) {
		goto d
	}
	n = 0
e:
	m.StepsLeft = b - 1
	d = Fn4561(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	m.StepsLeft = b - 1
	Fn4567(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4
	C = l0 + c<<(uint(B)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = ai + o<<(uint(B)%32)
	if uint32(e) <= uint32(i) {
		goto f
	}
	if uint32(c) < uint32(i) {
		goto g
	}
	p = c
h:
	j = 0
	q = p - c
	r = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + D
	if q != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+60))
	N = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)+44))
	O = c - i
	if uint32(O) <= uint32(c) {
		goto k
	}
	P = 0
l:
	u = l0 + ao<<(uint(N)%32) + ap<<(uint(N)%32) + P<<4 + 48
	Q = p
	R = r
	S = k
m:
	T = 0
	U = e - Q
	if uint32(U) <= uint32(e) {
		goto n
	}
	V = T
o:
	g = T
	v = V
	l = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	goto c
d:
	n = z
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	u = C + 48
	Q = c
	R = o
	S = D
	goto m
g:
	p = i
	goto h
j:
	E = j + C
	s = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if s == 0 {
		goto r
	}
	F = E + 48
	if s&255 == 10 {
		goto s
	}
	t = s
	f = F
t:
	if t&65280 != 0 {
		goto u
	}
	I = t
v:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	*(*int32)(unsafe.Add(a, uint32(k+4))) = am
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	K = 1
	j = j + 16
	q = q - K
	r = r + K
	goto i
r:
	J = 1
	goto w
s:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	t = aj
	f = G + 8
	goto t
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = al
	goto v
k:
	P = O
	goto l
n:
	V = U
	goto o
q:
	w = g + S
	x = *(*int32)(unsafe.Add(a, uint32(u+g+8)))
	if x == 0 {
		goto x
	}
	W = u + g
	if x&255 == 10 {
		goto y
	}
	y = x
	h = W
z:
	if y&65280 != 0 {
		goto A
	}
	Z = y
B:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	*(*int32)(unsafe.Add(a, uint32(w+4))) = at
	aa = Z
C:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aa
	ab = 1
	g = g + 16
	v = v - ab
	l = l + ab
	goto p
x:
	aa = 1
	goto C
y:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	y = aq
	h = X + 8
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = as
	goto B
}
func Fn4271(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, r, e, g, i, D, E, j, s, F, G, c, f, h, k, H int32
	var I, l, t, J, K, d, L, N, O, n, P, u, Q, v, R, S int32
	var T, U, o, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var p, ag, y, ah, z, ai, aj, ak, al, am, an, q, ao, A, ap, B int32
	var aq, ar, as, at, au int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto i
	}
	if g != 8 {
		goto j
	}
	j = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3775(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 57623504
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 != 0 {
		goto l
	}
	if h != 8 {
		goto m
	}
	l = l0 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3775(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 57623504
c:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if L != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4699(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 != 0 {
		goto p
	}
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if am&6 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ao == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4699(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if as == 1 {
		goto r
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return au + 28
i:
	if g == 2 {
		goto s
	}
	i = l0 + e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 10 {
		c = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	c = E + 8
	goto b
s:
	c = l0 + e
	goto b
j:
	if g != 1 {
		c = 0
		goto b
	}
	c = e
	goto b
k:
	if s != 10 {
		c = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F + 8
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if h == 2 {
		goto t
	}
	k = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 10 {
		d = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I + 8
	goto c
t:
	d = l0 + f
	goto c
m:
	if h != 1 {
		d = 0
		goto c
	}
	d = f
	goto c
n:
	if t != 10 {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	d = J + 8
	goto c
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N&6 == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if P == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4699(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4699(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn3332(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, E, F, G, H, c, I, J, K, L, N, e, O, P, Q int32
	var R, S, T, U, g, V, W, n, X, Y, o, Z, p, q, h, aa int32
	var ab, ac, ad, ae, af, r, s, t, f, ag, u, ah, ai, aj, v, w int32
	var ak, x, y, z, A, i, j, B, C, D, al, d, am, an, ao int32
	_, _, _, _, _ = G, J, L, X, ae
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto h
	}
	if k&8 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + (Z|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != -1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac) < uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn4593(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = r * 24
	f = s + t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = (ag | l1) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ai+u))) = t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj <= l1 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
n:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l1 << 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(z) {
		goto e
	}
	A = z << 4
	i = y - A
	j = x + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	B = 16
	i = i - B
	j = j + B
	goto o
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	J = Fn4564(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1<<4)+8)))
	if F != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) <= uint32(l) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	L = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto r
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn4570(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 != 0 {
		goto t
	}
	if e == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	T = Fn5032(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
g:
	V = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - W<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
t:
	m.StepsLeft = b - 1
	P = Fn4982(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto g
u:
	m.StepsLeft = b - 1
	R = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
k:
	h = q + o
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == aa {
		goto v
	}
w:
	p = h + 12
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		goto d
	}
	goto w
l:
	v = l1 + 1
	if v < l1 {
		goto x
	}
	w = v
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	goto m
x:
	w = 2147483647
	goto y
e:
	C = 1
	D = l1 + C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al + C
	d = x + y
	goto n
}
func Fn4683(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, o, p, D, i, E, F, d, q, G, r, s, H, I, J int32
	var K, L, N, O, P, e, Q, t, u, v, R, f, w, x, g, S int32
	var T, U, j, V, y, W, X, k, Y, z, Z, l, aa, ab, n, ac int32
	var c, ad, ae, A, B, af, ag int32
	_, _ = H, af
	C = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if J != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if K&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 100 <= O {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	f = R
k:
	if 999999999 < uint32(f) {
		goto b
	}
	w = 999990000
	if uint32(w) <= uint32(f) {
		goto l
	}
	x = f
m:
	g = x + 10000
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(g) <= uint32(S) {
		j = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn4684(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(U) < uint32(g) {
		goto b
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, _consts[28])) = j
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(X) {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
	if l != aa {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4684(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	if n == ac {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = n + 1
	c = n
f:
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 524288
	if uint32(A) <= uint32(c) {
		goto q
	}
	B = c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae&1023 | B<<10 - 1073741824
	af = 57622992
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ag + 1
c:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	if h != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(E) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i + 1
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	d = i
	q = F
t:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 524288
	if uint32(r) <= uint32(d) {
		goto u
	}
	s = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G&1023 | s<<10 - 1073741824
	H = 57622992
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = I + 1
	goto h
s:
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	p = 2
	D = *(*int32)(unsafe.Add(a, uint32(o+h<<(uint(p)%32))))
	*(*int32)(unsafe.Add(a, _consts[24])) = int32(uint32(D) >> (uint(p) % 32))
	d = h
	q = o
	goto t
u:
	s = d&524287 | r
	goto v
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(e) <= uint32(Q) {
		f = e
		goto k
	}
	if uint32(e) < 10002 {
		goto b
	}
	t = 10001
	u = e - 10000
	if uint32(u) <= uint32(t) {
		goto w
	}
	v = u
x:
	j = v
	goto e
w:
	v = t
	goto x
l:
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4699(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	z = 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[24])) = int32(uint32(Z) >> (uint(z) % 32))
	c = k
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[27])) = l + 1
	c = l
	goto f
q:
	B = c&524287 | A
	goto r
}
func Fn4712(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, g, A, f, B, C, D, E, k int32
	var F, G, H, I, l, J, K, L, N, O, P, Q, R, S, T, n int32
	var U, V, o, e, p, W, X, h, i, Y, q, Z int32
	var d, r, j, s float64
	var aa int64
	t = m.G0
	c = t - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch u - 3 {
	case 0:
		goto e
	case 1:
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if q&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l, c+16, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4700(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if V != n {
		goto o
	}
	o = U
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn4700(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(H != 0)
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn4713(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto q
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(d)
d:
	m.StepsLeft = b - 1
	Fn4700(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn4700(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4709(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto d
r:
	m.StepsLeft = b - 1
	Fn4709(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	s = j
t:
	g = base.I32_trunc_sat_f64_u(s)
	goto d
s:
	s = base.F64_add(base.F64_ceil(j), r)
	goto t
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8519700, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	o = 1
	goto p
l:
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn5028(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5061(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, L, b, l, t, u, e, v, N, d, O, w, x, y, f, g int32
	var P, z, Q, h, A, R, B, S, C, T, U, V, n, D, E, o int32
	var i, j, F, G, W, X, Y, Z, aa, ab, p, ac, ad, ae, H, I int32
	var q, J, r, K, af, s, ag, ah, ai, aj int32
	var ak int64
	_ = U
	k = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	l = k
	t = k
	u = -1
	e = k
	v = k
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u != 1 {
		goto e
	}
	o = l
	i = t
	j = e
	F = v
f:
	if F == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[34])) = j
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	p = o & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4983(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 3
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4508(m)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 192
	m.StepsLeft = c
	return
a:
	ae = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	m.StepsLeft = c
	return
c:
	goto i
e:
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	if N != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[36])) = 2
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	x = l & w
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = c - 1
	g = Fn5032(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = g + 16
	if f != 0 {
		goto l
	}
m:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Q)
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	B = R - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4984(m, h)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[37])) = g
	C = base.B2i32(d == 0)
	if d != 0 {
		goto o
	}
p:
	U = 57623760
	V = *(*int32)(unsafe.Add(a, _consts[34]))
	n = b + 16
	*(*int32)(unsafe.Add(a, _consts[34])) = n
	D = b + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.MemoryCopy(m, z, y+16, f)
	goto m
n:
	m.StepsLeft = c - 1
	Fn24566(m, h)
	a = m.M
	c = m.StepsLeft
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	m.StepsLeft = c - 1
	Fn549(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
r:
	o = C
	i = d
	j = V
	F = 0
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	G = 1
	W = o & G
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = *(*int32)(unsafe.Add(a, _consts[39]))
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = c - 1
	Fn4512(m, G, X, Y, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
j:
	H = int32(ak)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 12
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(K == r)|base.B2i32(J == r) == r {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if s != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn24341(m, q, I)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == J {
		goto v
	}
	s = 0
w:
	goto t
v:
	s = K
	goto w
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l = ah
	t = ag
	u = s
	e = ai
	v = I
	goto d
}
func Fn5198(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, aH, j, aI, aJ, O, P, aK, aL, aM, aN, aO, aP, aQ, aR, c int32
	var g, aS, Q, aT, aU, R, aV, aW, n, aX, t, d, e, aY, h, aZ int32
	var a0, a1, S, a2, u, v, T, w, x, a3, a4, U, a5, V, W, X int32
	var Y, y, Z, z, A, a6, a7, aa, a8, ab, ac, ad, ae, B, af, C int32
	var D, a9, ba, ag, bb, ah, ai, aj, ak, E, al, F, G, bc, bd, am int32
	var be, an, ao, ap, aq, bf, H, ar, I, J, bg, bh, as, bi, at, au int32
	var av, aw, i, ax, l, bj, k, o, p, K, bk, bl, ay, L, q, N int32
	var az, aA, aB, r, f, bm, bn, bo, bp, bq, br, aC, aD, aE, aF, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aG, bC, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aM, aP, aZ, bk, bm, br, bs, bv, by, bA, bC
	s = 0
	aH = m.G0
	j = aH - 16
	m.G0 = j
	m.StepsLeft = a - 1
	aI = Fn5310(m, l0, 1, 9035021)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(O)+12))
	if P == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aK = Fn5341(m, l0, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn5310(m, l0, 1, 8927027)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	aO = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	aP = Fn5341(m, l0, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aR == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = 0
	if c == g {
		h = g
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch aS | 32 - 99 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		h = g
	case 6:
		d = 8563988
		e = c
		goto b
	case 10:
		goto k
	case 11:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	}
c:
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aZ = Fn5310(m, l0, 2, 9023688)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if a1 != 0 {
		i = s
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if S == 0 {
		i = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(S)+36))
	if a2 != 0 {
		i = s
		goto d
	}
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	T = 8661228
	if v != T {
		goto o
	}
p:
	X = 0
q:
	Y = X
r:
	if Y == 0 {
		i = u
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	Z = 8583219
	if y != Z {
		goto s
	}
t:
	ad = 0
u:
	ae = ad
v:
	if ae == 0 {
		i = u
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	af = 8801886
	if B != af {
		goto w
	}
x:
	aj = 0
y:
	ak = aj
z:
	if ak == 0 {
		i = u
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	al = 8704108
	if E != al {
		goto A
	}
B:
	ap = 0
C:
	aq = ap
D:
	if aq != 0 {
		i = 0
		goto d
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(b, uint32(bf)+8))
	ar = 8819661
	if H != ar {
		goto E
	}
F:
	av = 0
G:
	aw = av
H:
	i = base.B2i32(aw == 0)
d:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ax != 0 {
		goto I
	}
J:
	m.StepsLeft = a - 1
	bC = Fn5310(m, l0, 1, 9025811)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	m.G0 = j + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	aY = Fn5082(m, e+1, d)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(aY == 0)
	goto c
f:
	d = t
	e = c
	goto b
n:
	t = 8765274
	goto f
m:
	t = 8399549
	goto f
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aW&223 != 79 {
		h = g
		goto c
	}
	n = c + 2
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aX | 32 - 104 {
	case 0:
		d = 8661289
		e = n
		goto b
	default:
		h = g
		goto c
	case 10:
		goto K
	case 11:
		goto L
	case 15:
		goto M
	}
k:
	t = 8706055
	goto f
j:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aU | 32 - 101 {
	case 0:
		goto N
	default:
		h = g
		goto c
	case 4:
		d = 8782337
		e = c + 1
		goto b
	}
i:
	Q = c + 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aT | 32 - 104 {
	case 0:
		d = 8783182
		e = Q
		goto b
	default:
		h = g
		goto c
	case 7:
	}
	d = 8464410
	e = Q
	goto b
N:
	R = c + 2
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aV | 32 - 99 {
	case 0:
		d = 8687569
		e = R
		goto b
	default:
		h = g
		goto c
	case 3:
	}
	d = 8555530
	e = R
	goto b
M:
	d = 8563929
	e = n
	goto b
L:
	d = 8734334
	e = n
	goto b
K:
	d = 8662156
	e = n
	goto b
o:
	if v == 0 {
		goto O
	}
	w = v
	x = T
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3)+uint32(_consts[40]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[40]))))
	V = a4 - a5
	if V != 0 {
		X = V
		goto q
	}
	W = 1
	if U != 0 {
		w = w + W
		x = x + W
		goto P
	}
	goto p
O:
	Y = -1
	goto r
s:
	if y == 0 {
		goto Q
	}
	z = y
	A = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[40]))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[40]))))
	ab = a7 - a8
	if ab != 0 {
		ad = ab
		goto u
	}
	ac = 1
	if aa != 0 {
		z = z + ac
		A = A + ac
		goto R
	}
	goto t
Q:
	ae = -1
	goto v
w:
	if B == 0 {
		goto S
	}
	C = B
	D = af
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[40]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+uint32(_consts[40]))))
	ah = ba - bb
	if ah != 0 {
		aj = ah
		goto y
	}
	ai = 1
	if ag != 0 {
		C = C + ai
		D = D + ai
		goto T
	}
	goto x
S:
	ak = -1
	goto z
A:
	if E == 0 {
		goto U
	}
	F = E
	G = al
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[40]))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(am)+uint32(_consts[40]))))
	an = bd - be
	if an != 0 {
		ap = an
		goto C
	}
	ao = 1
	if am != 0 {
		F = F + ao
		G = G + ao
		goto V
	}
	goto B
U:
	aq = -1
	goto D
E:
	if H == 0 {
		goto W
	}
	I = H
	J = ar
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+uint32(_consts[40]))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(as)+uint32(_consts[40]))))
	at = bh - bi
	if at != 0 {
		av = at
		goto G
	}
	au = 1
	if as != 0 {
		I = I + au
		J = J + au
		goto X
	}
	goto F
W:
	aw = -1
	goto H
I:
	l = ax
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l)+4))
	switch bj - 3 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
e:
	aG = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if aG != 0 {
		l = aG
		goto Y
	}
	goto J
aa:
	m.StepsLeft = a - 1
	bv = Fn5310(m, l0, 1, 9014207)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	by = Fn5341(m, l0, bx)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn5310(m, l0, 1, 8925902)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
Z:
	k = *(*int32)(unsafe.Add(b, uint32(l)+40))
	if k == 0 {
		goto e
	}
	if i != 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn5309(m, l0, k, -1, 5)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
ab:
	o = 0
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = k + o
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(K != 32)&(base.B2i32(K == 11)|base.B2i32(uint32((K-14)&255) < 251)) == 0 {
		goto ad
	}
	if uint32(k) < uint32(p) {
		goto ae
	}
	ay = k
af:
	L = p
	q = ay
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L
	az = q ^ -1 + L
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	aB = az + aA
	r = N + aA
	f = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if 93 < uint32((f-33)&255) {
		goto ai
	}
	if f&251 != 34 {
		N = r
		az = aB
		goto ah
	}
ai:
	if uint32(q) < uint32(r-1) {
		goto aj
	}
ak:
	if uint32((f-127)&255) <= 161 {
		goto al
	}
	br = base.B2i32(f == 34)
	if f == 34 {
		goto am
	}
	aC = 5
an:
	if f == 34 {
		goto ao
	}
	aD = 8925691
ap:
	aE = aC
	aF = aD
aq:
	m.StepsLeft = a - 1
	bs = Fn5310(m, l0, aE, aF)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = r
	q = r
	goto ag
ad:
	o = o + 1
	goto ac
ae:
	m.StepsLeft = a - 1
	bk = Fn5310(m, l0, o, k)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = p
	goto af
aj:
	m.StepsLeft = a - 1
	bm = Fn5310(m, l0, aB, q)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ak
al:
	if f == 0 {
		goto e
	}
	bo = 37
	*(*uint8)(unsafe.Add(b, uint32(j)+13)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(f&15)+uint32(_consts[41]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+15)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(f)>>4))+uint32(_consts[41]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+14)) = uint8(bq)
	aE = 3
	aF = j + 13
	goto aq
am:
	aC = 6
	goto an
ao:
	aD = 8925594
	goto ap
}
func Fn5647(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, d, L, h, N, u, O, P, v, w, x, Q, y, z, n int32
	var A, o, R, p, B, C, S, D, q, T, i, U, V, W, X, Y int32
	var E, F, Z, G, f, e, aa, ab, H, ac, c, ad, j, ae, af, ag int32
	var k, ah, ai, aj int32
	var r, I, ak, al, am, s, J, l float64
	var g int64
	t = 0
	r = float64(0)
	K = m.G0
	d = K - 48
	m.G0 = d
	if l0 == t {
		goto b
	}
	if l1 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	switch O - 1 {
	case 0, 8:
		goto j
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8693625
	m.StepsLeft = b - 1
	Fn5571(m, l0, 11, 9048604, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8472551
	m.StepsLeft = b - 1
	Fn5571(m, l0, 12, 9048604, d+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8537820
	m.StepsLeft = b - 1
	Fn5571(m, l0, 23, 9048604, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto k
	}
	y = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == A {
		l = r
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R <= 0 {
		l = r
		goto e
	}
	p = 0
	B = o
	C = t
	I = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(S+p)))
	if D == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn5491(m, D)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	am = Fn5578(m, q)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = am
f:
	J = base.F64_add(I, s)
	E = C + 1
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if E < Z {
		p = p + 4
		B = F
		C = E
		I = J
		goto m
	}
	l = J
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(G)+200))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab - 1
	k = e
d:
	m.StepsLeft = b - 1
	Fn5575(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, ai, n)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = Q
	goto l
n:
	ak = *(*float64)(unsafe.Add(a, _consts[43]))
	s = ak
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto p
	}
q:
	al = *(*float64)(unsafe.Add(a, _consts[43]))
	s = al
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)+132))
	V = *(*int32)(unsafe.Add(a, uint32(i)+128))
	m.StepsLeft = b - 1
	Fn5534(m, U, 0, V, 12, i+136)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
c:
	H = 0
	ac = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		k = H
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+132))
	af = *(*int32)(unsafe.Add(a, uint32(j)+128))
	m.StepsLeft = b - 1
	Fn5534(m, ae, 0, af, 12, j+136)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = H
	goto d
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	k = c
	goto d
}
func Fn6173(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, l, I, n, o, p, q, J, r, f, s, d, t int32
	var u, K, v, w, L, N, x, O, P, y, Q, R, z, S, T, A int32
	var U, V, B, W, c, C, X, g, D, Y, E, Z, F, aa, G, ab int32
	var ac int32
	var H, h int64
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i <= 0 {
		goto d
	}
	e = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	k = e - j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != j {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if p == q {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6082(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < r {
		e = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = H
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = H
	d = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if d == s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372032559808512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == t {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = K << 3
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, u, int32(0), v)
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if z != 0 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if A != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto u
	}
v:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(X != c)
	g = l0 + 72
	if g != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if D != 0 {
		goto y
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if E != 0 {
		goto A
	}
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if F != 0 {
		goto C
	}
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ab == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5536(m, l0+384)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l+e<<2-8)))
	n = I
	goto h
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	O = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto r
s:
	U = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn5452(m, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn5152(m, D, 2915)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn5152(m, E, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn5695(m, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, aj, x, ak, l, p, y, z, A, B, n, g, C, q, D, E int32
	var F, G, h, H, r, o, s, i, j, c, d, t, al, I, J, K int32
	var L, N, e, O, am, an, ao, P, Q, ap, R, S, T, u, U, V int32
	var W, aq, X, Y, Z, aa, ab, k, f, v, ac, w, ad, ae, ar, as int32
	var af, at, ag, au, av, ah, aw int32
	if l4 <= 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	y = 31
	z = p & y
	if z == y {
		goto e
	}
	F = l4 - 1
	if F == 0 {
		goto a
	}
	G = z
	h = l + 1
	H = F
f:
	r = p & 32
	*(*int32)(unsafe.Add(b, uint32(l2))) = G
	*(*int32)(unsafe.Add(b, uint32(l3))) = p & 192
	o = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if o != -128 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	if r == v {
		goto a
	}
	ac = 1
	w = h + ac
	ad = v
	ae = ac
h:
	if l4+l-w < ad {
		goto i
	}
	ag = r
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	m.StepsLeft = a
	return ae | ag
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8460925)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 224, x, x)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		m.StepsLeft = a
		return 128
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8460925)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 123, ah, ah)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.StepsLeft = a
	return 128
e:
	if l4 == 1 {
		goto a
	}
	A = 2
	B = 0
	n = l + A
	g = l4 - A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = B << 7
	q = int32(*(*int8)(unsafe.Add(b, uint32(n-1))))
	if 0 <= q {
		goto l
	}
	if g == 0 {
		goto a
	}
	D = 1
	E = C | q&127
	if E <= 16777215 {
		B = E
		n = n + D
		g = g - D
		goto k
	}
	goto a
l:
	if g == 0 {
		goto a
	}
	G = q | C
	h = n
	H = g
	goto f
g:
	s = h + 1
	i = o & 127
	if 0 <= o {
		goto m
	}
	if uint32(H) <= uint32(i) {
		goto a
	}
	j = 0
	if i == j {
		k = s
		f = j
		goto c
	}
	c = i
	d = s
	t = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if al != 0 {
		goto o
	}
	I = 1
	J = c - I
	if J != 0 {
		c = J
		d = d + I
		t = t + 3
		goto n
	}
	k = i + h + 1
	f = j
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	w = k
	ad = f
	ae = 0
	goto h
m:
	k = s
	f = i
	goto c
o:
	if 4 < uint32(c) {
		goto a
	}
	if c == 0 {
		k = d
		f = j
		goto c
	}
	if uint32(0-c) <= 4294967292 {
		goto p
	}
	S = d
	T = j
q:
	u = S
	U = T
	V = t & 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = U << 8
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	X = W | aq
	Y = 1
	Z = V - Y
	if Z != 0 {
		u = u + Y
		U = X
		V = Z
		goto r
	}
	aa = W
	ab = X
s:
	if aa < 0 {
		goto a
	}
	k = c + d
	f = ab
	goto c
p:
	K = d
	L = c & 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	e = K + N
	O = L - N
	if O != 0 {
		K = e
		L = O
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e-2))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e-4))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e-3))))
	P = 8
	Q = (am | (an<<16 | ao<<(uint(P)%32))) << (uint(P) % 32)
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e-1))))
	R = Q | ap
	if c&3 == 0 {
		aa = Q
		ab = R
		goto s
	}
	S = e
	T = R
	goto q
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8460925)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 155, af, af)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	ag = r | 128
	goto j
}
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, D, E, F, G, H, I, J, K, L, N, O, s, P, Q int32
	var i, R, f, S, d, T, U, V, t, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, e, u int32
	var bt, v, j, bu, g, k, h, l, w, n, x, bv, bw, o, p, y int32
	var q, bx, by, r, bz, bA, z, A, B int32
	c = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == c {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, X, Y, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+128))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, ad, ae, l4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ak = Fn6934(m, f, aj, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, am, an, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+128))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, as, at, d, l4)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = c
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	az = Fn6934(m, d, d, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		e = c
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, d, l4)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		e = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+132))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, aF, l4)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	aL = Fn6934(m, d, aK, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		e = c
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, i, l4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	aR = Fn6934(m, f, d, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = c
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, aT, i, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		e = c
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+140))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		e = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, d, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		e = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, a6, a7, d, l4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		e = c
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	be = Fn6934(m, d, bc, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		e = c
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, f, l4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		e = c
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	bm = Fn6934(m, bk, bl, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		e = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bp = Fn6520(m, bo, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 0
	e = 1
b:
	if l4 != 0 {
		goto i
	}
c:
	B = e
j:
	m.StepsLeft = b
	return B
f:
	m.StepsLeft = b - 1
	E = Fn8083(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return E
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	I = Fn8070(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8424236)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 524304, s, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	K = Fn8090(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		B = 1
		goto j
	}
	goto l
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8424236)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 524291, t, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = c
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if u != 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	v = bt - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bu+v<<2)))
	if uint32(j) <= uint32(g) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto e
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bw
	o = x
	p = 15
e:
	if j == g+l {
		goto d
	}
	y = o
	q = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto o
	}
	r = q - 1
p:
	if r != 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bA
	z = 15
r:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = g
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = u - 1
	goto c
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = by
	r = 15
	goto p
q:
	z = r - 1
	goto r
}
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, h, p, q, r, i, s, f, t, u, j, g, e, c int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, k, V, W, X, l, Y, Z int32
	var aa, ab int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	d = Fn11758(m, 64, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	f = Fn6759(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	j = 0
	g = j
	e = j
	c = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	switch v {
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
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	default:
	}
b:
	c = c + 8
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	h = 0
	m.StepsLeft = b - 1
	Fn11761(m, h, 9076928, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612625)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 524294, i, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	Fn11761(m, f, 9076928, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn11512(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, d, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	if base.B2i32(g == 1)&base.B2i32(e == 2) == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b
	return d
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = S
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Q
	c = c + 8
	goto c
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	c = c + 8
	goto c
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	c = c + 8
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	c = c + 8
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = H
	c = c + 8
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	g = g + 1
	c = c + 8
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	c = c + 8
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	e = e + 1
	c = c + 8
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	c = c + 8
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	e = e + 1
	c = c + 8
	goto c
s:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612625)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 193, k, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
t:
	m.StepsLeft = b - 1
	W = Fn11515(m, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn7181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, e, v, P, h, Q, w, l, R, x, n, o, S, T, U int32
	var p, i, V, y, W, q, r, X, Y, Z, c, aa, f, ab, g, s int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, z, al, am, A, an, ao, ap int32
	var aq, B, ar, as, C, at, D, E, F, G, t, j, H, au, I, av int32
	var aw, J, K, ax, L, N, ay, az, d, k int32
	var aA, aB int64
	u = 0
	O = m.G0
	e = O - 1040
	m.G0 = e
	v = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != v {
		k = v
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Q + 36
	l = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if l == 0 {
		i = u
		goto d
	}
	if l == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	x = R
g:
	if x <= h {
		i = u
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = 0
	if base.B2i32(n == o)|base.B2i32(h < o) != 0 {
		p = o
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S <= h {
		p = 0
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	p = U
e:
	i = p
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 1
	if uint32(V-y) <= uint32(y) {
		goto h
	}
	q = -1
i:
	if 1024 <= q {
		goto j
	}
	r = q
k:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, r, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r < c {
		k = -1
		goto c
	}
	if c < 0 {
		goto l
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	ab = m.G0
	g = ab - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s & -2
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ac - 1 {
	case 0, 1:
		goto m
	case 2:
		goto n
	default:
		d = f
	}
b:
	m.G0 = g + 32
	k = int32(uint32(d^-1) >> 31)
c:
	m.G0 = e + 1040
	m.StepsLeft = b
	return k
f:
	x = -1
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = W
	goto i
j:
	r = 1024
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	k = c
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 0 {
		goto o
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == D {
		d = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = E
	t = e + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = base.I32_extend8_s(G)
	m.StepsLeft = b - 1
	H = Fn24545(m, F, j)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au == j&255 {
		goto q
	}
	I = 0
r:
	if I != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	K = Fn24545(m, J, j)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ax == j&255 {
		goto t
	}
	L = 0
u:
	if L == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	d = f
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c < ad {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ah < c {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto y
	}
	if c != 0 {
		goto z
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c <= ao {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	d = f
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s | 1
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412531)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(g))) = aA
	m.StepsLeft = b - 1
	Fn11755(m, 40, 101, 8484205, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s | 1
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412531)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB
	m.StepsLeft = b - 1
	Fn11755(m, 40, 100, 8484205, g+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
y:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412531)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn11755(m, 40, 105, A, A)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = -1
	goto b
z:
	base.MemoryCopy(m, z, e, c)
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+c))) = uint8(aq)
	goto C
o:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412531)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11755(m, 40, 105, C, C)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
q:
	I = H
	goto r
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	d = f
	goto b
t:
	L = K
	goto u
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N == 0 {
		d = f
		goto b
	}
	G = N
	t = t + 1
	goto p
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, l, at, d, au, i, av, Q, aw, g, ax, e, ay, y, n, az int32
	var aA, z, aB, R, h, aC, aD, S, o, A, T, U, V, aE, B, p int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, f, C, j, aN, W, aO, X, aP int32
	var Y, aQ, k, Z, aR, q, D, aS, aa, E, ab, r, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, ac, ad, F, s, a5, t, ae, u int32
	var af, ag, a6, ah, a7, ai, aj, v, G, ak, a8, a9, c, al, ba, am int32
	var H, bb, w, I, x, J, an, K, ao, bc, bd, L, N, ap, O, be int32
	var bf, P, bg, bh, aq, ar int32
	as = m.G0
	l = as + -64
	m.G0 = l
	m.StepsLeft = a - 1
	Fn6447(m, l0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6449(m, l0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6449(m, l0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn6449(m, l0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6449(m, l0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6449(m, l0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	y = -1
	n = l8 - 1
	m.StepsLeft = a - 1
	az = Fn6471(m, g, 57121464, n)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = y
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn8596(m, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z <= 0 {
		c = y
		goto b
	}
	if 0 <= l2 {
		goto j
	}
k:
	a9 = *(*int32)(unsafe.Add(b, uint32(l11)))
	*(*int32)(unsafe.Add(b, uint32(l11))) = a9 | 1
	c = 0
b:
	if l0 != 0 {
		goto l
	}
e:
	m.G0 = l - -64
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
i:
	c = -1
	goto b
j:
	R = y
	h = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	aC = Fn7255(m, l9, 0, h)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = R
		goto b
	}
n:
	S = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = S
	if 0 <= l3 {
		goto o
	}
p:
	f = -1
	C = 0
	if n < C {
		r = C
		goto c
	}
	j = int32(uint32(n) >> 5)
	aN = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aN <= j {
		r = C
		goto c
	}
	W = n & 31
	if W == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = j + 1
	aO = *(*int32)(unsafe.Add(b, uint32(d)))
	X = aO + j<<2
	aP = *(*int32)(unsafe.Add(b, uint32(X)))
	Y = -1
	*(*int32)(unsafe.Add(b, uint32(X))) = aP & int32(int64(Y<<(uint(W)%32))^int64(Y))
	aQ = *(*int32)(unsafe.Add(b, uint32(d)+4))
	k = aQ
r:
	Z = 1
	if 0 < k {
		goto s
	}
	ab = k
t:
	if ab != 0 {
		r = Z
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	r = Z
c:
	if r == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aT = Fn6516(m, i, d)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aV = Fn6476(m, i, i, g)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aX = Fn6469(m, e, l6)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aZ = Fn6475(m, 0, Q, i, e, l0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	a1 = Fn6479(m, e, Q, 57121464)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	a3 = Fn6479(m, l7, i, e)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		c = f
		goto b
	}
	if g != 0 {
		goto u
	}
	ac = 0
v:
	if ac == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(b, uint32(l7)+12))
	if F != 0 {
		goto x
	}
	s = 1
y:
	a5 = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if F != a5 {
		v = s
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l7)+4))
	ae = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if ae < t {
		v = s
		goto d
	}
	if ae <= t {
		goto z
	}
A:
	if F != 0 {
		goto B
	}
	aj = -1
C:
	v = aj
d:
	G = v
f:
	if 0 <= G {
		goto D
	}
E:
	if l2 != h {
		R = f
		h = h + 1
		goto m
	}
	goto k
o:
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = l5
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < A {
		goto H
	}
I:
	p = -1
	m.StepsLeft = a - 1
	aF = Fn8465(m, l4, l5, l, 0, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aH = Fn6521(m, l, z, e)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aJ = Fn6471(m, e, e, o*(z<<3))
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aL = Fn6476(m, d, d, e)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = p
		goto b
	}
	if l3 != o {
		o = o + 1
		goto F
	}
	goto p
H:
	T = 1
	U = A - T
	V = U + l4
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	B = aE + T
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(B)
	if B&255 != B {
		A = U
		goto G
	}
	goto I
q:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = j
	k = j
	goto r
s:
	aR = *(*int32)(unsafe.Add(b, uint32(d)))
	q = k
	D = aR + k<<2 - 4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(D)))
	if aS != 0 {
		E = q
		goto K
	}
	aa = 1
	if aa < q {
		q = q - aa
		D = D - 4
		goto J
	}
	E = 0
K:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = E
	ab = E
	goto t
u:
	ac = l7
	goto v
w:
	if l7 != 0 {
		goto L
	}
	ad = base.B2i32(g != 0)
M:
	G = ad
	goto f
L:
	ad = -1
	goto M
x:
	s = -1
	goto y
z:
	u = t<<2 - 4
	af = t + 1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = af - 1
	if ag <= 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l7)))
	ah = *(*int32)(unsafe.Add(b, uint32(a6+u)))
	a7 = *(*int32)(unsafe.Add(b, uint32(g)))
	ai = *(*int32)(unsafe.Add(b, uint32(a7+u)))
	if uint32(ai) < uint32(ah) {
		v = s
		goto d
	}
	if uint32(ai) <= uint32(ah) {
		u = u - 4
		af = ag
		goto N
	}
	goto A
O:
	G = 0
	goto f
B:
	aj = 1
	goto C
D:
	m.StepsLeft = a - 1
	ak = Fn7260(m, l7, l0, l9)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < ak {
		goto P
	}
	if ak != 0 {
		c = f
		goto b
	}
	goto E
P:
	*(*int32)(unsafe.Add(b, uint32(l10))) = h
	c = 1
	goto b
l:
	al = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if al != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	am = ba - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = am
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(b, uint32(bb+am<<2)))
	if uint32(H) <= uint32(w) {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	x = H - w
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = I - x
	J = 1
	an = (I - J) & 15
	if x&J == 0 {
		L = x
		N = an
		goto h
	}
	K = 1
	ao = x - K
	if I&15 != K {
		L = ao
		N = an - K
		goto h
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(b, uint32(bc)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bd
	L = ao
	N = 15
h:
	if H == w+J {
		goto g
	}
	ap = L
	O = N
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto S
	}
	P = O - 1
T:
	if P != 0 {
		goto U
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(b, uint32(bg)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bh
	aq = 15
V:
	ar = ap - 2
	if ar != 0 {
		ap = ar
		O = aq
		goto R
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = w
	goto e
Q:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = al - 1
	goto e
S:
	be = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(b, uint32(be)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bf
	P = 15
	goto T
U:
	aq = P - 1
	goto V
}
func Fn7317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aR, c, J, k, K, aS, L, N, h, aT, d, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, O, e, a8, a9, P, l int32
	var Q, ba, R, S, n, T, o, U, bb, V, W, p, X, q, Y, bc int32
	var Z, aa, r, bd, be, bf, bg, bh, bi, ab, s, ac, bj, ad, ae, t int32
	var bk, bl, bm, af, u, ag, bn, ah, ai, v, bo, bp, bq, aj, w, ak int32
	var br, al, am, x, bs, bt, an, y, ao, bu, ap, aq, z, bv, bw, bx int32
	var ar, A, as, by, at, au, g, bz, bA, bB, bC, bD, av, B, aw, bE int32
	var ax, ay, C, bF, bG, bH, bI, bJ, az, D, aA, bK, aB, aC, E, bL int32
	var bM, bN, bO, bP, aD, F, aE, bQ, aF, aG, G, bR, bS, bT, bU, bV int32
	var aH, H, aI, bW, aJ, aK, i, bX, aL, I, aM, bY, aN, aO, j, bZ int32
	var b0, aP, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, aQ int32
	f = 0
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if base.B2i32(l1 == f)|0 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto d
	}
	k = l1
	K = J
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aS = Fn24546(m, 8559875, K)
	b = m.M
	a = m.StepsLeft
	if aS == 0 {
		goto s
	}
	L = k + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		k = L
		K = N
		goto r
	}
d:
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	if P == 0 {
		goto e
	}
	l = l1
	Q = P
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ba = Fn24546(m, 8564676, Q)
	b = m.M
	a = m.StepsLeft
	if ba == 0 {
		goto x
	}
	R = l + 20
	S = *(*int32)(unsafe.Add(b, uint32(R)))
	if S != 0 {
		l = R
		Q = S
		goto w
	}
e:
	n = 0
y:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T == 0 {
		goto f
	}
	o = l1
	U = T
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bb = Fn24546(m, 8658978, U)
	b = m.M
	a = m.StepsLeft
	if bb == 0 {
		goto A
	}
	V = o + 20
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	if W != 0 {
		o = V
		U = W
		goto z
	}
f:
	p = 0
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(b, uint32(l1)))
	if X == 0 {
		goto g
	}
	q = l1
	Y = X
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bc = Fn24546(m, 8559460, Y)
	b = m.M
	a = m.StepsLeft
	if bc == 0 {
		goto D
	}
	Z = q + 20
	aa = *(*int32)(unsafe.Add(b, uint32(Z)))
	if aa != 0 {
		q = Z
		Y = aa
		goto C
	}
g:
	r = 0
E:
	if n != 0 {
		goto F
	}
G:
	if r != 0 {
		goto H
	}
I:
	if p != 0 {
		goto J
	}
K:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ab == 0 {
		goto h
	}
	s = l1
	ac = ab
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bj = Fn24546(m, 8411637, ac)
	b = m.M
	a = m.StepsLeft
	if bj == 0 {
		goto M
	}
	ad = s + 20
	ae = *(*int32)(unsafe.Add(b, uint32(ad)))
	if ae != 0 {
		s = ad
		ac = ae
		goto L
	}
h:
	t = 0
N:
	if t != 0 {
		goto O
	}
P:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	if af == 0 {
		goto i
	}
	u = l1
	ag = af
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bn = Fn24546(m, 8542709, ag)
	b = m.M
	a = m.StepsLeft
	if bn == 0 {
		goto R
	}
	ah = u + 20
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai != 0 {
		u = ah
		ag = ai
		goto Q
	}
i:
	v = 0
S:
	if v != 0 {
		goto T
	}
U:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aj == 0 {
		goto j
	}
	w = l1
	ak = aj
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	br = Fn24546(m, 8632326, ak)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		goto W
	}
	al = w + 20
	am = *(*int32)(unsafe.Add(b, uint32(al)))
	if am != 0 {
		w = al
		ak = am
		goto V
	}
j:
	x = 0
X:
	if x != 0 {
		goto Y
	}
Z:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)))
	if an == 0 {
		goto k
	}
	y = l1
	ao = an
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bu = Fn24546(m, 8411630, ao)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		goto ab
	}
	ap = y + 20
	aq = *(*int32)(unsafe.Add(b, uint32(ap)))
	if aq != 0 {
		y = ap
		ao = aq
		goto aa
	}
k:
	z = 0
ac:
	if z != 0 {
		goto ad
	}
ae:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ar == 0 {
		goto l
	}
	A = l1
	as = ar
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	by = Fn24546(m, 8785921, as)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		goto ag
	}
	at = A + 20
	au = *(*int32)(unsafe.Add(b, uint32(at)))
	if au != 0 {
		A = at
		as = au
		goto af
	}
l:
	g = 0
ah:
	if g != 0 {
		goto ai
	}
aj:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(b, uint32(l1)))
	if av == 0 {
		goto m
	}
	B = l1
	aw = av
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bE = Fn24546(m, 8558801, aw)
	b = m.M
	a = m.StepsLeft
	if bE == 0 {
		goto al
	}
	ax = B + 20
	ay = *(*int32)(unsafe.Add(b, uint32(ax)))
	if ay != 0 {
		B = ax
		aw = ay
		goto ak
	}
m:
	C = 0
am:
	if C != 0 {
		goto an
	}
ao:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)))
	if az == 0 {
		goto n
	}
	D = l1
	aA = az
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bK = Fn24546(m, 8658954, aA)
	b = m.M
	a = m.StepsLeft
	if bK == 0 {
		goto aq
	}
	aB = D + 20
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	if aC != 0 {
		D = aB
		aA = aC
		goto ap
	}
n:
	E = 0
ar:
	if E != 0 {
		goto as
	}
at:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aD == 0 {
		goto o
	}
	F = l1
	aE = aD
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bQ = Fn24546(m, 8407892, aE)
	b = m.M
	a = m.StepsLeft
	if bQ == 0 {
		goto av
	}
	aF = F + 20
	aG = *(*int32)(unsafe.Add(b, uint32(aF)))
	if aG != 0 {
		F = aF
		aE = aG
		goto au
	}
o:
	G = 0
aw:
	if G != 0 {
		goto ax
	}
ay:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aH == 0 {
		goto p
	}
	H = l1
	aI = aH
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bW = Fn24546(m, 8429822, aI)
	b = m.M
	a = m.StepsLeft
	if bW == 0 {
		goto aA
	}
	aJ = H + 20
	aK = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if aK != 0 {
		H = aJ
		aI = aK
		goto az
	}
p:
	i = 0
aB:
	if i != 0 {
		goto aC
	}
aD:
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	b4 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn7200(m, l0, b2, b3, b4)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn7202(m, l0, b6)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aQ = 1
aE:
	m.G0 = c + 32
	m.StepsLeft = a
	return aQ
b:
	b8 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn6513(m, b8)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6513(m, ca)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn6513(m, cc)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn6513(m, ce)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = 0
	goto aE
s:
	h = k
	goto t
u:
	aT = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if aT != 4 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aU = Fn6320(m, 8930770, d)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	aV = Fn6320(m, 8955842, d)
	b = m.M
	a = m.StepsLeft
	if aV == 0 {
		goto aG
	}
	m.StepsLeft = a - 1
	aW = Fn6320(m, 8934558, d)
	b = m.M
	a = m.StepsLeft
	if aW == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	aX = Fn6320(m, 8947435, d)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		goto aI
	}
	m.StepsLeft = a - 1
	aY = Fn6320(m, 8955750, d)
	b = m.M
	a = m.StepsLeft
	if aY == 0 {
		goto aJ
	}
	m.StepsLeft = a - 1
	aZ = Fn6320(m, 8939571, d)
	b = m.M
	a = m.StepsLeft
	if aZ == 0 {
		goto aK
	}
	m.StepsLeft = a - 1
	a0 = Fn6320(m, 8930780, d)
	b = m.M
	a = m.StepsLeft
	if a0 == 0 {
		goto aL
	}
	m.StepsLeft = a - 1
	a1 = Fn6320(m, 8955852, d)
	b = m.M
	a = m.StepsLeft
	if a1 == 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	a2 = Fn6320(m, 8934568, d)
	b = m.M
	a = m.StepsLeft
	if a2 == 0 {
		goto aN
	}
	m.StepsLeft = a - 1
	a3 = Fn6320(m, 8947445, d)
	b = m.M
	a = m.StepsLeft
	if a3 == 0 {
		goto aO
	}
	m.StepsLeft = a - 1
	a4 = Fn6320(m, 8955760, d)
	b = m.M
	a = m.StepsLeft
	if a4 == 0 {
		goto aP
	}
	m.StepsLeft = a - 1
	a5 = Fn6320(m, 8969786, d)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto aQ
	}
	m.StepsLeft = a - 1
	a6 = Fn6320(m, 8947659, d)
	b = m.M
	a = m.StepsLeft
	if a6 == 0 {
		goto aR
	}
	m.StepsLeft = a - 1
	a7 = Fn6320(m, 8935160, d)
	b = m.M
	a = m.StepsLeft
	if a7 != 0 {
		goto aS
	}
	O = 57164508
aT:
	e = O
c:
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	a8 = Fn7215(m, l0, e)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	goto v
aF:
	e = 57164144
	goto c
aG:
	e = 57164172
	goto c
aH:
	e = 57164200
	goto c
aI:
	e = 57164228
	goto c
aJ:
	e = 57164256
	goto c
aK:
	e = 57164284
	goto c
aL:
	e = 57164312
	goto c
aM:
	e = 57164340
	goto c
aN:
	e = 57164368
	goto c
aO:
	e = 57164396
	goto c
aP:
	e = 57164424
	goto c
aQ:
	e = 57164452
	goto c
aR:
	e = 57164480
	goto c
aS:
	O = 0
	goto aT
a:
	m.StepsLeft = a
	return 0
x:
	n = l
	goto y
A:
	p = o
	goto B
D:
	r = q
	goto E
F:
	m.StepsLeft = a - 1
	bd = Fn6734(m, n, c+28)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = a - 1
	bf = Fn6734(m, r, c+24)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = a - 1
	bh = Fn6734(m, p, c+20)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto b
	}
	goto K
M:
	t = s
	goto N
O:
	m.StepsLeft = a - 1
	bk = Fn6719(m, t, c+12)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = bm
	goto P
R:
	v = u
	goto S
T:
	m.StepsLeft = a - 1
	bo = Fn6719(m, v, c+12)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = bq
	goto U
W:
	x = w
	goto X
Y:
	m.StepsLeft = a - 1
	bs = Fn6734(m, x, c+16)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto b
	}
	goto Z
ab:
	z = y
	goto ac
ad:
	m.StepsLeft = a - 1
	bv = Fn6719(m, z, c+12)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = bx
	goto ae
ag:
	g = A
	goto ah
ai:
	bz = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bz != 5 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(b, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	bC = Fn7203(m, l0, bA, bB)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto b
	}
	goto aj
al:
	C = B
	goto am
an:
	m.StepsLeft = a - 1
	bF = Fn6719(m, C, c+12)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bH != 0 {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bJ & -2
aV:
	goto ao
aU:
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bI | 1
	goto aV
aq:
	E = D
	goto ar
as:
	m.StepsLeft = a - 1
	bL = Fn6719(m, E, c+12)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bN != 0 {
		goto aW
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bP & -3
aX:
	goto at
aW:
	bO = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bO | 2
	goto aX
av:
	G = F
	goto aw
ax:
	m.StepsLeft = a - 1
	bR = Fn6719(m, G, c+12)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bT != 0 {
		goto aY
	}
	bV = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bV & -5
aZ:
	goto ay
aY:
	bU = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = bU | 4
	goto aZ
aA:
	i = H
	goto aB
aC:
	bX = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if bX != 4 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aL == 0 {
		goto q
	}
	I = l1
	aM = aL
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bY = Fn24546(m, 8508458, aM)
	b = m.M
	a = m.StepsLeft
	if bY == 0 {
		goto a1
	}
	aN = I + 20
	aO = *(*int32)(unsafe.Add(b, uint32(aN)))
	if aO != 0 {
		I = aN
		aM = aO
		goto a0
	}
q:
	j = 0
a2:
	if j != 0 {
		goto a3
	}
	aP = 0
a4:
	b1 = *(*int32)(unsafe.Add(b, uint32(i)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = aP
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = b1
	goto aD
a1:
	j = I
	goto a2
a3:
	bZ = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if bZ != 4 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(j)+8))
	aP = b0
	goto a4
}
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, h, c, v, i, w, j, k, l, x, y, n, z, o int32
	var p, A, B, d, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, g, X, Y, q, r, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, s, ai, aj, ak, al, f, am, an, ao, ap int32
	var aq int32
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == e {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	h = u
g:
	m.StepsLeft = b - 1
	c = Fn11758(m, 60, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	m.StepsLeft = b - 1
	i = Fn6759(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn6364(m, h, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if n == 0 {
		goto i
	}
	d = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	switch C {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	case 10:
		goto r
	case 11:
		goto s
	case 20:
		goto t
	}
a:
	d = d + 8
	goto j
f:
	h = 0
	goto g
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6285(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11512(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j - k
	if k < j {
		f = e
		goto c
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11761(m, l, 9076928, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o - p
	if p < o {
		f = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11761(m, A, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto d
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(W == g)^base.B2i32(X == g) == g {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q - r
	if q <= r {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612547)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11755(m, 60, 786696, s, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	goto a
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	goto a
y:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn11515(m, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7226(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Y != 0 {
		goto y
	}
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11761(m, Z, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6285(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11512(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	f = c
	goto c
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, D, c, q, E, F, r, G, d, H, I, g, s, j, J, K int32
	var t, L, N, O, k, P, u, v, l, Q, R, S, T, n, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, o, af, ag, w, ah, x, ai int32
	var aj, ak, al, am, y, z, an, i, ao, ap, aq, ar, as, at, A, f int32
	var au, av, aw, ax, B, ay, az, aA, aB, aC, aD, C, aE, p, aF, aG int32
	var aH, e int32
	_, _ = Q, ab
	h = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = h
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q&2048 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626502)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 134, w, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 112
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626502)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 188, r, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+84)))
	if x&1 != 0 {
		goto i
	}
	y = o
	z = x
j:
	an = z & 254
	*(*uint8)(unsafe.Add(b, uint32(d)+84)) = uint8(an)
	i = *(*int32)(unsafe.Add(b, uint32(y)+72))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+13)))
	if ao&2 != 0 {
		goto k
	}
	A = -1
	m.StepsLeft = a - 1
	f = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		e = A
		goto b
	}
	m.StepsLeft = a - 1
	av = Fn8464(m, f, l0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto l
	}
	if i != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	aC = Fn8459(m, f, c+32, c+108)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = aC
n:
	m.StepsLeft = a - 1
	Fn8450(m, f)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = C
o:
	if i|base.B2i32(p == 0) != 0 {
		e = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	aG = Fn7604(m, d, l1, l2, c+32, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto b
f:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	if H != 256 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if I == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if s != 0 {
		goto p
	}
	j = 9076928
q:
	J = *(*int32)(unsafe.Add(b, uint32(g)+96))
	if J == 0 {
		goto r
	}
	if q&512 == 0 {
		goto s
	}
	v = d
	l = h
t:
	m.StepsLeft = a - 1
	Q = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(v)+24))
	T = *(*int32)(unsafe.Add(b, uint32(g)+96))
	m.StepsLeft = a - 1
	n = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, l2)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626502)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = Z
	m.StepsLeft = a - 1
	Fn11755(m, 6, 234, 8516625, c+16)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	ab = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn8425(m, l)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = n
	goto b
c:
	o = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if o != 0 {
		goto h
	}
	goto g
p:
	j = s
	goto q
r:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, t, 8626502)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = N
	m.StepsLeft = a - 1
	Fn11755(m, 6, 237, 8516625, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = t
	goto b
s:
	m.StepsLeft = a - 1
	k = Fn8430(m, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto v
	}
	u = d
w:
	v = u
	l = k
	goto t
v:
	u = k
	goto w
u:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = ad | 2048
	e = n
	goto b
i:
	ai = *(*int32)(unsafe.Add(b, uint32(o)+128))
	m.StepsLeft = a - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, l0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		e = h
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(d)+64))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(d)+84)))
	y = al
	z = am
	goto j
k:
	if i != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	as = Fn8459(m, l0, c+32, c+108)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto o
x:
	m.StepsLeft = a - 1
	ap = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = ar | 2048
	e = ap
	goto b
l:
	m.StepsLeft = a - 1
	Fn8450(m, f)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = A
	goto b
m:
	B = *(*int32)(unsafe.Add(b, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(b, uint32(B)+64))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+72))
	m.StepsLeft = a - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = aA
	goto n
}
func Fn7668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, c, ak, u, H, I, J, al, am, an, j, v, ao, ap, aq int32
	var w, ar, as, at, K, L, au, N, x, av, aw, ax, f, k, O, ay int32
	var y, l, az, P, Q, g, n, h, z, A, aA, aB, aC, d, aD, aE int32
	var o, R, aF, aG, S, T, aH, aI, p, i, B, aJ, aK, C, D, E int32
	var U, V, W, F, X, G, Y, q, r, Z, aa, ab, aL, ac, ad, ae int32
	var aM, af, ag, aN, aO, aP, aQ, aR, aS, aT, ah, aU, aV, aW, aX, aY int32
	var aZ, e, a0, ai, s int32
	t = 0
	aj = m.G0
	c = aj - 96
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if u <= t {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H != 0 {
		goto k
	}
l:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if base.B2i32(v == j)|0 != 0 {
		w = j
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao <= j {
		w = 0
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+0)))
	w = aq
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		s = t
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 95
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if K == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	N = au
n:
	if N <= 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	av = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn7821(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O == k {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	y = ay
p:
	m.StepsLeft = b - 1
	l = Fn7429(m, ax, c+92)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 < l {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ai = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
	s = ai
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return s
k:
	I = 5
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = u
u:
	al = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[46])))
	m.StepsLeft = b - 1
	am = Fn8234(m, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if al <= am {
		goto e
	}
	goto l
t:
	J = I
	goto u
a:
	m.StepsLeft = b
	return 0
b:
	if 0 < e {
		s = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if a0 != 0 {
		s = e
		goto d
	}
	ai = e
	goto s
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, base.B2i32(aW == 0), l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = base.B2i32(aY != 0)
	goto b
m:
	N = -1
	goto n
o:
	y = -1
	goto p
w:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ac, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = base.B2i32(aS != 0)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	P = 65
	Q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < y {
		goto x
	}
	ac = k
	ad = P
	ae = Q
y:
	m.StepsLeft = b - 1
	Fn11761(m, ae, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ad
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == af {
		goto w
	}
	m.StepsLeft = b - 1
	aN = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = aN
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn11761(m, aP, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
x:
	g = k
	n = Q
	h = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = 0
	if base.B2i32(z == A)|base.B2i32(h < A) != 0 {
		d = A
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA <= h {
		d = 0
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+h<<2)))
	d = aC
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aD != 3 {
		q = g
		r = n
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aE != 1 {
		q = g
		r = n
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g == o {
		p = g
		i = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	S = *(*int32)(unsafe.Add(a, uint32(aG+o<<2)))
	if S == 0 {
		goto B
	}
	T = c + 16
	m.StepsLeft = b - 1
	aH = Fn8465(m, R, l, T, c+12, S)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto z
	}
	p = o
	i = T
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != aJ {
		q = p
		r = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = 0
	if B == C {
		G = C
		goto j
	}
	D = i
	E = aK
	U = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if V == W {
		goto D
	}
	G = V - W
j:
	if G != 0 {
		q = p
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	aa = Y
	ab = 1
E:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ac = ab
	ad = aa
	ae = aL
	goto y
F:
	aa = P
	ab = 0
	goto E
c:
	Z = h + 1
	if y != Z {
		g = q
		n = r
		h = Z
		goto A
	}
	goto F
B:
	p = o
	i = R
	goto i
D:
	F = 1
	X = U - F
	if X != 0 {
		D = D + F
		E = E + F
		U = X
		goto C
	}
	G = C
	goto j
v:
	m.StepsLeft = b - 1
	aU = m.T0[ah].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = aU
	goto b
}
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, d, c, K, az, L, aA, N, aB, ah, aC, O, s, h, P int32
	var k, i, t, Q, l, u, R, S, aD, aE, aF, e, T, aG, aH, aI int32
	var aJ, v, n, o, U, aK, aL, aM, aN, aO, aP, V, ai, aj, W, aQ int32
	var aR, ak, aS, al, am, aT, aU, X, aV, aW, aX, Y, aY, Z, an, w int32
	var j, aa, p, aZ, ao, ap, a0, a1, x, y, g, z, A, q, ab, a2 int32
	var a3, ac, ad, ae, aq, ar, as, af, at, ag, au, a4, av, a5, a6, B int32
	var C, r, D, E, F, G, aw, H, I, J, a7, ax int32
	f = 0
	ay = m.G0
	d = ay - 96
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l2 != 0 {
		goto j
	}
	K = 10
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l2 < az {
		goto l
	}
	L = K & 3
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aA < 0 {
		goto n
	}
	N = L & 12
o:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N&aB == 0 {
		H = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = aC
q:
	if O <= 0 {
		H = f
		goto b
	}
	s = 256
	h = s
	P = s
	k = f
	i = f
	t = s
	Q = s
	l = f
	u = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 0
	if base.B2i32(R == S)|base.B2i32(k < S) != 0 {
		e = S
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD <= k {
		e = 0
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+k<<2)))
	e = aF
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(uint32(N)>>(uint(T)%32))&1 == 0 {
		B = h
		C = P
		r = i
		D = t
		E = Q
		F = l
		G = u
		goto c
	}
	if T != t {
		goto s
	}
	v = P
	n = t
	o = Q
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if U != h {
		goto u
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if X == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+X))))
	if uint32(aX) < uint32(o) {
		B = h
		C = v
		r = i
		D = n
		E = o
		F = l
		G = u
		goto c
	}
	Y = X
w:
	if v == Y {
		x = h
		y = v
		g = i
		z = o
		A = l
		q = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = h
	an = aY
	w = Y
	j = i
	aa = o
	p = l
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(aZ+w<<2)))
	if ao == 0 {
		goto y
	}
	ap = d + 16
	m.StepsLeft = b - 1
	a0 = Fn8465(m, j, p, ap, d+12, ao)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto z
	}
	x = Z
	y = w
	g = j
	z = aa
	A = p
	q = ap
f:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != a2 {
		B = x
		C = y
		r = g
		D = n
		E = z
		F = A
		G = q
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = 0
	if ab == ac {
		ag = ac
		goto g
	}
	ad = q
	ae = a3
	aq = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ar == as {
		goto B
	}
	ag = ar - as
g:
	if ag != 0 {
		B = x
		C = y
		r = g
		D = n
		E = z
		F = A
		G = q
		goto c
	}
	au = int32(base.Ui32(int32(12))>>(uint(n)%32)) & 1
	if au == 0 {
		goto C
	}
D:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = av + 1
	if base.B2i32(0 < av) == 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn7821(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	I = au
	J = g
d:
	m.StepsLeft = b - 1
	Fn11761(m, J, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = I
F:
	m.G0 = d + 96
	m.StepsLeft = b
	return ax
b:
	I = 0
	J = H
	goto d
j:
	K = 5
	goto k
l:
	L = K
	goto m
n:
	N = L
	goto o
p:
	O = -1
	goto q
z:
	I = -1
	J = j
	goto d
c:
	aw = k + 1
	if O != aw {
		h = B
		P = C
		k = aw
		i = r
		t = D
		Q = E
		l = F
		u = G
		goto r
	}
	H = r
	goto b
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aI))))
	v = 256
	n = T
	o = aJ
	goto t
u:
	m.StepsLeft = b - 1
	Fn11761(m, i, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	switch U {
	case 0:
		goto G
	case 1:
		goto H
	default:
		W = 133
	}
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8796851)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, W, ak, ak)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		ax = -1
		goto F
	}
a:
	m.StepsLeft = b
	return 0
I:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+aT))))
	Z = U
	an = am
	w = al
	j = aj
	aa = aU
	p = V
	goto x
i:
	ai = 524301
	if V < 0 {
		W = ai
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aj != 0 {
		goto I
	}
	W = ai
	goto h
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	aO = Fn7422(m, aN, d+92)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = aO
	goto i
G:
	m.StepsLeft = b - 1
	aL = Fn7820(m, l1, d+92)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = aL
	goto i
v:
	Y = 0
	goto w
y:
	x = Z
	y = w
	g = j
	z = aa
	A = p
	q = j
	goto f
B:
	af = 1
	at = aq - af
	if at != 0 {
		ad = ad + af
		ae = ae + af
		aq = at
		goto A
	}
	ag = ac
	goto g
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 <= a4 {
		H = g
		goto b
	}
	goto D
E:
	I = -1
	J = g
	goto d
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aO, c, aP, d, aQ, f, aR, g, aS, e, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, h, bb, bc int32
	var ab, bd, be, bf, k, bg, bh, bi, bj, bk, l, i, r, s, bl, ac int32
	var bm, t, n, ad, ae, af, u, ag, ah, v, w, ai, aj, x, y, ak int32
	var z, A, al, B, C, am, an, ao, ap, aq, ar, as, at, bn, D, au int32
	var av, E, aw, F, G, ax, H, I, ay, J, K, az, aA, L, aB, N int32
	var bo, aC, bp, bq, br, bs, aD, O, bt, P, bu, bv, bw, bx, by, aE int32
	var Q, bz, R, bA, bB, bC, bD, bE, bF, bG, o, bH, bI, bJ, bK, bL int32
	var bM, bN, aF, bO, S, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, aG, b1, b2, b3, b4, b5, aH, b6, aI, T, b7, p, U, q, V int32
	var aJ, W, aK, b8, b9, X, Y, aL, Z, ca, cb, aa, cc, cd, aM, aN int32
	j = 0
	m.StepsLeft = b - 1
	Fn6447(m, l3)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU | 4
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV | 4
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW | 4
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX | 4
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY | 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	a1 = Fn6479(m, c, a0, 57121464)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn6479(m, d, aZ, 57121464)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn6467(m, g, c, d, l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a7 = Fn6497(m, e, c, d, l3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a9 = Fn6475(m, f, 0, g, e, l3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = base.B2i32(a9 != 0)
c:
	if h == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aD == 0 {
		goto k
	}
	P = aD
l:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bu | 4
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bx = Fn6475(m, 0, bv, bw, c, l3)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aE == 0 {
		goto m
	}
	R = aE
n:
	bA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bA | 4
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bD = Fn6475(m, 0, bB, bC, d, l3)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6513(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn6267(m, 9)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	if o == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bI | 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bM = Fn6496(m, bJ, bK, bL, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		S = -1
		goto d
	}
	aF = 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bO + aF
	aG = aF
o:
	m.StepsLeft = b - 1
	Fn6518(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6518(m, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6518(m, f)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6518(m, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6518(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if l3 != 0 {
		goto p
	}
e:
	m.StepsLeft = b
	return aG
a:
	m.StepsLeft = b
	return 0
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6513(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6513(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn6513(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6513(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6513(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6513(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aG = S
	goto o
b:
	S = -1
	goto d
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6513(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn6515(m, l2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	if ab == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6511(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6267(m, 9)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if k == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bh | 4
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bj = Fn6496(m, bi, l2, f, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto b
	}
	l = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = r - 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bl&4 != 0 {
		goto q
	}
	if r == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(bn+s<<2)))
	au = 0
	av = 16
	E = int32(uint32(D) >> (uint(av) % 32))
	if E != 0 {
		goto s
	}
	aw = au
t:
	if E != 0 {
		goto u
	}
	F = D
v:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto w
	}
	ax = 0
x:
	if G != 0 {
		goto y
	}
	H = F
z:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto A
	}
	ay = 0
B:
	if I != 0 {
		goto C
	}
	J = H
D:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto E
	}
	az = 0
F:
	if K != 0 {
		goto G
	}
	aA = J
H:
	L = s<<5 | base.B2i32(D != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
f:
	if L <= l1>>1 {
		S = l
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aB == 0 {
		goto I
	}
	aC = aB
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	br = Fn6467(m, aC, bp, bq, l3)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	goto j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ac {
		goto K
	}
	as = l
L:
	if r != 0 {
		goto M
	}
	at = 0
N:
	L = at
	goto f
K:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	t = bm
	n = s
	ad = l
	ae = ac
	af = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto P
	}
	u = -1
Q:
	ag = 0
	ah = 16
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(uint32(v) >> (uint(ah) % 32))
	if w != 0 {
		goto R
	}
	ai = ag
S:
	aj = 0
	if w != 0 {
		goto T
	}
	x = v
U:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto V
	}
	ak = aj
W:
	if y != 0 {
		goto X
	}
	z = x
Y:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto Z
	}
	al = 0
aa:
	if A != 0 {
		goto ab
	}
	B = z
ac:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto ad
	}
	am = 0
ae:
	if C != 0 {
		goto af
	}
	an = B
ag:
	if n != 0 {
		goto ah
	}
	ao = ai | base.B2i32(v != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ai:
	ap = (u^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		t = t + 4
		n = n - aq
		ad = ap
		ae = ar
		af = u
		goto O
	}
	as = ap
	goto L
P:
	u = af
	goto Q
R:
	ai = ah
	goto S
T:
	x = w
	goto U
V:
	ak = 8
	goto W
X:
	z = y
	goto Y
Z:
	al = 4
	goto aa
ab:
	B = A
	goto ac
ad:
	am = 2
	goto ae
af:
	an = C
	goto ag
ah:
	ao = ag
	goto ai
M:
	at = as
	goto N
r:
	L = 0
	goto f
s:
	aw = av
	goto t
u:
	F = E
	goto v
w:
	ax = 8
	goto x
y:
	H = G
	goto z
A:
	ay = 4
	goto B
C:
	J = I
	goto D
E:
	az = 2
	goto F
G:
	aA = K
	goto H
I:
	m.StepsLeft = b - 1
	N = Fn6267(m, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	if N == 0 {
		goto b
	}
	aC = N
	goto J
k:
	m.StepsLeft = b - 1
	O = Fn6267(m, 9)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	if O == 0 {
		goto b
	}
	P = O
	goto l
m:
	m.StepsLeft = b - 1
	Q = Fn6267(m, 9)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	if Q == 0 {
		goto b
	}
	R = Q
	goto n
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aH != 0 {
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aI = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aI
	T = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b7+aI<<2)))
	if uint32(T) <= uint32(p) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = T - p
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = U - q
	V = 1
	aJ = (U - V) & 15
	if q&V == 0 {
		X = q
		Y = aJ
		goto h
	}
	W = 1
	aK = q - W
	if U&15 != W {
		X = aK
		Y = aJ - W
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b9
	X = aK
	Y = 15
h:
	if T == p+V {
		goto g
	}
	aL = X
	Z = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto al
	}
	aa = Z - 1
am:
	if aa != 0 {
		goto an
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cd
	aM = 15
ao:
	aN = aL - 2
	if aN != 0 {
		aL = aN
		Z = aM
		goto ak
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = p
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = aH - 1
	goto e
al:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cb
	aa = 15
	goto am
an:
	aM = aa - 1
	goto ao
}
func Fn8100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, bc, d, bd, be, c, bf, bg, bh, ag, bi, w, bj, bk, ah, bl int32
	var k, bm, ai, bn, bo, bp, bq, x, br, bs, aj, bt, bu, bv, bw, bx int32
	var ak, by, al, e, bz, bA, bB, am, bC, bD, bE, bF, bG, an, bH, bI int32
	var bJ, bK, bL, ao, bM, bN, bO, l, y, z, A, bP, ap, bQ, B, r int32
	var aq, ar, as, C, at, au, D, E, av, aw, F, G, ax, H, I, ay int32
	var J, K, az, aA, aB, aC, aD, aE, aF, aG, bR, L, aH, aI, N, aJ int32
	var O, P, aK, Q, R, aL, S, T, aM, aN, U, s, bS, bT, aO, bU int32
	var n, bV, aP, aQ, aR, V, o, aS, aT, aU, bW, aV, W, aW, X, p int32
	var aX, bX, bY, aY, aZ, a0, a1, a2, t, bZ, b0, a3, b1, q, a4, g int32
	var h, i, j, b2, b3, a5, b4, a6, Y, b5, u, Z, v, aa, a7, ab int32
	var a8, b6, b7, ac, ad, a9, ae, b8, b9, af, ca, cb, ba, bb, cc, cd int32
	f = 0
	bc = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	m.StepsLeft = a - 1
	d = Fn6442(m, bc)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6447(m, d)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6449(m, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if w == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	bm = *(*int32)(unsafe.Add(b, uint32(l3)+36))
	if bm&4096 == 0 {
		al = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if ai == 0 {
		x = f
		goto g
	}
	m.StepsLeft = a - 1
	bn = Fn6516(m, c, ai)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		x = f
		goto g
	}
	bp = *(*int32)(unsafe.Add(b, uint32(k)+12))
	bq = *(*int32)(unsafe.Add(b, uint32(bp)+4))
	x = base.B2i32(base.B2i32(bq == 0) == 0)
g:
	if x == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	bu = Fn6467(m, c, c, w, d)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		al = c
		goto f
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524291, ak, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	q = c
c:
	a4 = 0
	g = a4
	h = a4
	i = q
	j = f
b:
	m.StepsLeft = a - 1
	Fn6518(m, i)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8067(m, h)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
h:
	m.StepsLeft = a - 1
	Fn6446(m, d)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
e:
	q = 0
	goto c
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524291, ag, ag)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
m:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 125, ah, ah)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	q = c
	goto c
f:
	m.StepsLeft = a - 1
	e = Fn8069(m, k)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bD = Fn8091(m, k, e, 0, l2, al, d)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	bI = Fn8086(m, k, e, c, 0, d)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	bN = Fn8080(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	l = base.I32_div_s(bN+7, int32(8))
	y = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	A = z - 1
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if bP&4 != 0 {
		goto s
	}
	if z == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(b, uint32(c)))
	L = *(*int32)(unsafe.Add(b, uint32(bR+A<<2)))
	aH = 0
	aI = 16
	N = int32(uint32(L) >> (uint(aI) % 32))
	if N != 0 {
		goto u
	}
	aJ = aH
v:
	if N != 0 {
		goto w
	}
	O = L
x:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto y
	}
	aK = 0
z:
	if P != 0 {
		goto A
	}
	Q = O
B:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto C
	}
	aL = 0
D:
	if R != 0 {
		goto E
	}
	S = Q
F:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto G
	}
	aM = 0
H:
	if T != 0 {
		goto I
	}
	aN = S
J:
	U = A<<5 | base.B2i32(L != aH) | aJ | aK | aL | aM + base.B2i32(1 < uint32(aN))
i:
	s = base.I32_div_s(U+7, int32(8))
	if uint32(l) < uint32(s) {
		goto K
	}
	m.StepsLeft = a - 1
	n = Fn11757(m, l, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if n == 0 {
		goto L
	}
	aP = l - s
	if aP != 0 {
		goto M
	}
N:
	aQ = n + l - s
	aR = 0
	m.StepsLeft = a - 1
	V = Fn6510(m, c)
	b = m.M
	a = m.StepsLeft
	o = base.I32_div_s(V+7, int32(8))
	aS = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aS == aR {
		goto O
	}
	if uint32(V+14) < 15 {
		goto P
	}
	aT = 1
	aU = 0
	bW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aV = 2
	W = aU - bW<<(uint(aV)%32)
	aW = aU
	X = o
	p = aR
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = 31
	bX = *(*int32)(unsafe.Add(b, uint32(c)))
	bY = *(*int32)(unsafe.Add(b, uint32(bX+p&-4)))
	aY = 255
	aZ = W >> (uint(aX) % 32) & int32(uint32(bY)>>(uint(p<<3)%32)) & aY
	a0 = aZ + aW
	*(*uint8)(unsafe.Add(b, uint32(X+(aQ-aT)))) = uint8(a0)
	a1 = 1
	a2 = X - a1
	if a2 != 0 {
		W = W + a1
		aW = base.B2i32(uint32(a0&aY) < uint32(aZ))
		X = a2
		p = int32(uint32(p+(aT-aS<<(uint(aV)%32)))>>(uint(aX)%32)) + p
		goto Q
	}
R:
	t = o
d:
	if t != s {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	g = 0
	h = e
	i = c
	j = 1
	goto b
n:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524304, aj, aj)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = c
	goto c
p:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524304, am, am)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = c
	goto c
q:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 155, an, an)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
r:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 155, ao, ao)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
s:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < ap {
		goto T
	}
	aF = y
U:
	if z != 0 {
		goto V
	}
	aG = 0
W:
	U = aG
	goto i
T:
	bQ = *(*int32)(unsafe.Add(b, uint32(c)))
	B = bQ
	r = A
	aq = y
	ar = ap
	as = y
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto Y
	}
	C = -1
Z:
	at = 0
	au = 16
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	E = int32(uint32(D) >> (uint(au) % 32))
	if E != 0 {
		goto aa
	}
	av = at
ab:
	aw = 0
	if E != 0 {
		goto ac
	}
	F = D
ad:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto ae
	}
	ax = aw
af:
	if G != 0 {
		goto ag
	}
	H = F
ah:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto ai
	}
	ay = 0
aj:
	if I != 0 {
		goto ak
	}
	J = H
al:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto am
	}
	az = 0
an:
	if K != 0 {
		goto ao
	}
	aA = J
ap:
	if r != 0 {
		goto aq
	}
	aB = av | base.B2i32(D != aw) | ax | ay | az + base.B2i32(1 < uint32(aA))
ar:
	aC = (C^-1)&32 + aq + aB
	aD = 1
	aE = ar - aD
	if aE != 0 {
		B = B + 4
		r = r - aD
		aq = aC
		ar = aE
		as = C
		goto X
	}
	aF = aC
	goto U
Y:
	C = as
	goto Z
aa:
	av = au
	goto ab
ac:
	F = E
	goto ad
ae:
	ax = 8
	goto af
ag:
	H = G
	goto ah
ai:
	ay = 4
	goto aj
ak:
	J = I
	goto al
am:
	az = 2
	goto an
ao:
	aA = K
	goto ap
aq:
	aB = at
	goto ar
V:
	aG = aF
	goto W
t:
	U = 0
	goto i
u:
	aJ = aI
	goto v
w:
	O = N
	goto x
y:
	aK = 8
	goto z
A:
	Q = P
	goto B
C:
	aL = 4
	goto D
E:
	S = R
	goto F
G:
	aM = 2
	goto H
I:
	aN = T
	goto J
K:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, aO, aO)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
L:
	g = 0
	h = e
	i = c
	j = f
	goto b
M:
	base.MemoryFill(m, n, int32(0), aP)
	goto N
O:
	if uint32(V+14) < 15 {
		goto as
	}
	if o == 0 {
		goto R
	}
	base.MemoryFill(m, aQ, int32(0), o)
	t = o
	goto d
as:
	t = 0
	goto d
P:
	t = 0
	goto d
S:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8403354)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524291, a3, a3)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = n
	h = e
	i = c
	j = f
	goto b
o:
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if a5 != 0 {
		goto at
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	a6 = b4 - 1
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = a6
	Y = *(*int32)(unsafe.Add(b, uint32(d)+32))
	b5 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	u = *(*int32)(unsafe.Add(b, uint32(b5+a6<<2)))
	if uint32(Y) <= uint32(u) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = Y - u
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = Z - v
	aa = 1
	a7 = (Z - aa) & 15
	if v&aa == 0 {
		ac = v
		ad = a7
		goto k
	}
	ab = 1
	a8 = v - ab
	if Z&15 != ab {
		ac = a8
		ad = a7 - ab
		goto k
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(b, uint32(b6)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = b7
	ac = a8
	ad = 15
k:
	if Y == u+aa {
		goto j
	}
	a9 = ac
	ae = ad
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae == 0 {
		goto av
	}
	af = ae - 1
aw:
	if af != 0 {
		goto ax
	}
	ca = *(*int32)(unsafe.Add(b, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(b, uint32(ca)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cb
	ba = 15
ay:
	bb = a9 - 2
	if bb != 0 {
		a9 = bb
		ae = ba
		goto au
	}
j:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = u
	goto h
at:
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = a5 - 1
	goto h
av:
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(b, uint32(b8)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = b9
	af = 15
	goto aw
ax:
	ba = af - 1
	goto ay
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, v, w, j, x, k, y, z, i, e, g int32
	var h, d, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, f, l, W, X, n, Y, o, p, Z int32
	var aa, ab, ac, ad int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn11758(m, 60, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612598)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 524294, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	m.StepsLeft = b - 1
	k = Fn6759(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o - p
	if o <= p {
		goto k
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	m.StepsLeft = b - 1
	s = Fn11515(m, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = 0
	e = i
	g = i
	h = i
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	switch A {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	default:
		f = e
	}
b:
	e = f
	d = d + 8
	goto c
l:
	l = -3
	if e&l|(h&l|base.B2i32(g != 4)) == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612598)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 193, n, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
e:
	f = e + 1
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U != 0 {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if S != 0 {
		f = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Q != 0 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	h = h + 1
	d = d + 8
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 0 {
		f = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	h = h + 1
	d = d + 8
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if L != 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	d = d + 8
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J != 0 {
		f = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	g = g + 1
	d = d + 8
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H != 0 {
		f = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	g = g + 1
	d = d + 8
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F != 0 {
		f = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	d = d + 8
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != 0 {
		f = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	g = g + 1
	d = d + 8
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B != 0 {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	g = g + 1
	d = d + 8
	goto c
w:
	m.StepsLeft = b
	return c
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11761(m, Z, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11512(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, i, l, p, D, E, F, q, G, g, n, r, j, H, s, I int32
	var t, J, c, u, o, e, K, L, v, N, w, O, d, P, x, y int32
	var h, Q, R, z, S, k, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, A, af, ag, B, ah, ai, f int32
	C = m.G0
	i = C - 16
	m.G0 = i
	if l4 == 2 {
		c = l3
		goto g
	}
	if l0 == 0 {
		g = l3
		goto h
	}
	l = i + 12
	if l == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(l))) = D
i:
	E = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if E != -1 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	q = Fn6583(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	if q != l3 {
		goto j
	}
	g = l3
h:
	n = 0
	if base.B2i32(l1 == n)|base.B2i32(g == n) == n {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, s, 8561171)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 102, t, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = s
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return f
k:
	m.StepsLeft = a - 1
	Fn7373(m, e)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = 0
	goto b
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8561171)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, A, B, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
c:
	m.StepsLeft = a - 1
	ad = Fn8371(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		f = e
		goto b
	}
	A = 166
	goto l
d:
	m.StepsLeft = a - 1
	T = Fn8537(m, l5, d, k, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		goto k
	}
	if c == 1034 {
		goto r
	}
	if c != 1035 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aa = Z & 252
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(d)+55)))
	ac = ab | 128
	*(*uint8)(unsafe.Add(b, uint32(d)+55)) = uint8(ac)
	goto c
s:
	k = 56
	goto d
j:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8561171)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 102, z, z)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	goto b
g:
	switch c - 1034 {
	case 0:
		goto t
	case 1:
		o = 1
		goto m
	default:
	}
	if c != 1087 {
		goto u
	}
t:
	if c != 1034 {
		goto v
	}
	u = 0
w:
	o = u
m:
	m.StepsLeft = a - 1
	e = Fn7372(m, l5, o, 1, l6)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	if l4 == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	d = Fn7374(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		A = 524304
		goto l
	}
	if l4 == 2 {
		goto z
	}
	y = 32
	switch c - 1034 {
	case 0:
		h = y
		goto e
	case 1:
		goto A
	default:
	}
	if c == 1087 {
		h = y
		goto e
	}
	h = 57
e:
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l1, h)
	goto c
n:
	*(*int32)(unsafe.Add(b, uint32(l))) = -1
	goto i
a:
	m.StepsLeft = a
	return 0
o:
	g = q
	goto h
p:
	r = 32
	switch g - 1034 {
	case 0:
		j = r
		goto f
	case 1:
		goto B
	default:
	}
	if g == 1087 {
		j = r
		goto f
	}
	j = 57
f:
	if l2 == j {
		c = g
		goto g
	}
	goto q
B:
	j = 56
	goto f
u:
	o = 3
	goto m
v:
	u = 2
	goto w
x:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, v, 8561171)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524304, w, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = v
	goto b
y:
	if l2 == 0 {
		f = e
		goto b
	}
	base.MemoryCopy(m, e+9, l1, l2)
	f = e
	goto b
z:
	x = 32
	switch c - 1034 {
	case 0:
		k = x
		goto d
	case 1:
		goto s
	default:
	}
	if c == 0 {
		goto c
	}
	if c == 1087 {
		k = x
		goto d
	}
	k = 57
	goto d
A:
	h = 56
	goto e
r:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	W = V & 248
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d)+31)))
	Y = X&63 | 64
	*(*uint8)(unsafe.Add(b, uint32(d)+31)) = uint8(Y)
	goto c
}
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, c, S, j, T, s, U, V, t, u, W, X, v, w, Y int32
	var Z, aa, ab, ac, ad, p, ae, x int32
	var af, ag, ah, ai, y, d, e, z, f, k, g, l, h, n, A, B int64
	var C, D, E, i, F, G, q, H, I, J, K, L, N, O, P, r int64
	var Q, aj, ak int64
	o = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	j = Fn8669(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	x = o
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
a:
	m.StepsLeft = b
	return 0
d:
	if 16 <= uint32(l3) {
		goto f
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	if l3 != 0 {
		goto g
	}
h:
	v = 16
	w = c + v
	Y = 128
	*(*uint8)(unsafe.Add(a, uint32(w+l3))) = uint8(Y)
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = 56
	z = d << (uint(e) % 64)
	f = 65280
	k = 40
	g = 16711680
	l = 24
	h = 4278190080
	n = 8
	A = d&g<<(uint(l)%64) | d&h<<(uint(n)%64)
	B = z | d&f<<(uint(k)%64) | A
	C = B | (int64(uint64(d)>>(uint(n)%64))&h | int64(uint64(d)>>(uint(l)%64))&g | (int64(uint64(d)>>(uint(k)%64))&f | int64(uint64(d)>>(uint(e)%64))))
	D = 1
	E = C << (uint(D) % 64)
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = i << (uint(e) % 64)
	G = 63
	q = E | int64(uint64(F)>>(uint(G)%64))
	H = 7
	I = 23
	J = 39
	K = q<<(uint(e)%64) | q&f<<(uint(k)%64) | (q&g<<(uint(l)%64) | q&h<<(uint(n)%64)) | (int64(uint64(C)>>(uint(H)%64))&h | int64(uint64(A)>>(uint(I)%64))&g | (int64(uint64(B)>>(uint(J)%64))&f | int64(uint64(E)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	L = i&g<<(uint(l)%64) | i&h<<(uint(n)%64)
	N = L | (F | i&f<<(uint(k)%64))
	O = N | (int64(uint64(i)>>(uint(n)%64))&h | int64(uint64(i)>>(uint(l)%64))&g | (int64(uint64(i)>>(uint(k)%64))&f | int64(uint64(i)>>(uint(e)%64))))
	P = O << (uint(D) % 64)
	r = P ^ z>>(uint(G)%64)&135
	Q = r<<(uint(e)%64) | r&f<<(uint(k)%64) | (r&g<<(uint(l)%64) | r&h<<(uint(n)%64)) | (int64(uint64(O)>>(uint(H)%64))&h | int64(uint64(L)>>(uint(I)%64))&g | (int64(uint64(N)>>(uint(J)%64))&f | int64(uint64(P)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj ^ K
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak ^ Q
	m.StepsLeft = b - 1
	Z = Fn8672(m, j, w, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	p = o
b:
	m.StepsLeft = b - 1
	Fn7030(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = p
	goto e
c:
	m.StepsLeft = b - 1
	ab = Fn8673(m, j, l1, c+12, 16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(ab != 0) & base.B2i32(ad == 16)
	goto b
f:
	s = l3 - 16
	m.StepsLeft = b - 1
	U = Fn8672(m, j, l2, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		p = o
		goto b
	}
	t = l2 + s
	af = *(*int64)(unsafe.Add(a, uint32(t)))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af ^ ag
	ah = *(*int64)(unsafe.Add(a, uint32(t)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah ^ ai
	u = 16
	m.StepsLeft = b - 1
	W = Fn8672(m, j, c+u, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		p = o
		goto b
	}
	goto c
g:
	base.MemoryCopy(m, c+16, l2, l3)
	goto h
}
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, E, d, F, G, k, H, I, q, J, K, L, N, O, r, P int32
	var l, Q, R, s, S, n, T, U, t, V, u, W, X, v, Y, w int32
	var Z, aa, x, ab, ac, y, z, e, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, A, ao, ap, i, j, h, aq, ar, as, at, au, av, aw int32
	var ax, B, ay, az, C, o, p, D, f, aA, aB, g int32
	c = 0
	E = m.G0
	d = E - 96
	m.G0 = d
	m.StepsLeft = a - 1
	F = Fn9707(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = c
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	K = Fn8596(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if u == 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if w == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*uint8)(unsafe.Add(b, uint32(d)+95)) = uint8(w)
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	ae = Fn8456(m, e, k, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn8457(m, e, l, z)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn8457(m, e, n, y)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ak = Fn8457(m, e, d+95, 1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	am = Fn8457(m, e, u, ac)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		f = c
		goto b
	}
	A = d + 16
	m.StepsLeft = a - 1
	ao = Fn8459(m, e, A, d+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(l2) < uint32(i) {
		goto k
	}
	if i != 0 {
		goto l
	}
m:
	if uint32(l2) <= uint32(i) {
		goto d
	}
	j = i
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	m.StepsLeft = a - 1
	aq = Fn8456(m, e, k, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	as = Fn8457(m, e, l, z)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn8457(m, e, n, y)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	aw = Fn8457(m, e, l1, j)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		f = h
		goto b
	}
	B = d + 16
	m.StepsLeft = a - 1
	ay = Fn8459(m, e, B, d+12)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		f = h
		goto b
	}
	C = j + l1
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	p = o + j
	if uint32(l2) < uint32(p) {
		goto o
	}
	if o != 0 {
		goto p
	}
q:
	if uint32(p) < uint32(l2) {
		j = p
		goto n
	}
d:
	f = 1
b:
	m.StepsLeft = a - 1
	Fn8450(m, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = f
c:
	m.G0 = d + 96
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 129, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = c
	goto c
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 218, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = c
	goto c
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, s, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = c
	goto c
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 135, t, t)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = c
	goto c
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 133, v, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = c
	goto c
j:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666224)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 134, x, x)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = c
	goto c
k:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, A, l2)
	goto d
l:
	base.MemoryCopy(m, l1, d+16, i)
	goto m
o:
	D = l2 - j
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, C, B, D)
	goto d
p:
	base.MemoryCopy(m, C, d+16, o)
	goto q
}
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, E, e, c, F, d, p, f, q, G, r, g, s, H, t, h int32
	var u, I, v, i, w, J, x, j, y, K, z, k, A, L, B, l int32
	var C, N, O, P, Q, R, S, T, U, V, D, W, X, n int32
	o = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	m.StepsLeft = a - 1
	c = Fn11758(m, 168, 9076928, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l8
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l7
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 1
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d == 0 {
		goto c
	}
	p = d
	f = l2 + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p != 8 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = G
g:
	r = d
	g = l2 + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 9 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = H
j:
	t = d
	h = l2 + 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 10 {
		goto l
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = I
m:
	v = d
	i = l2 + 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v != 15 {
		goto o
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = J
p:
	x = d
	j = l2 + 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 7 {
		goto r
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = K
s:
	z = d
	k = l2 + 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z != 18 {
		goto u
	}
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = L
v:
	B = d
	l = l2 + 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B != 19 {
		goto x
	}
	N = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = N
c:
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+92)) = 6442450943
	*(*int64)(unsafe.Add(b, uint32(c)+84)) = 9223372034707292159
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 2147483647
	*(*int64)(unsafe.Add(b, uint32(c)+112)) = 3600
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = 256
	m.StepsLeft = a - 1
	O = m.T0[l3].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	if l1 == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	Q = Fn9772(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+64))
	T = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(S) <= uint32(T) {
		goto z
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8416404)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 194, D, D)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = o
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
f:
	q = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if q != 0 {
		p = q
		f = f + 8
		goto e
	}
	goto g
i:
	s = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if s != 0 {
		r = s
		g = g + 8
		goto h
	}
	goto j
l:
	u = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if u != 0 {
		t = u
		h = h + 8
		goto k
	}
	goto m
o:
	w = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if w != 0 {
		v = w
		i = i + 8
		goto n
	}
	goto p
r:
	y = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if y != 0 {
		x = y
		j = j + 8
		goto q
	}
	goto s
u:
	A = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if A != 0 {
		z = A
		k = k + 8
		goto t
	}
	goto v
x:
	C = *(*int32)(unsafe.Add(b, uint32(l+4)))
	if C != 0 {
		B = C
		l = l + 8
		goto w
	}
	goto c
y:
	n = c
	goto b
z:
	n = c
	goto b
}
func Fn9989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, H, l, I, c, J, w, K, L, N, O, P, Q, R, S, T int32
	var U, V, n, g, W, X, Y, Z, d, aa, x, ab, y, z, ac, ad int32
	var ae, af, h, i, ag, ah, ai, aj, ak, al, am, an, A, ao, o, p int32
	var ap, f, s, B, aq, ar, t, as, C, at, D, au, q, r, j, av int32
	var aw, E, ax, F, ay, az, u, aA, aB, aC, G, aD, aE, v, aF, e int32
	k = 0
	H = m.G0
	l = H - 80
	m.G0 = l
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if I == 1 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8675524)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 125, A, A)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = l + 80
	m.StepsLeft = a
	return e
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, E, 8402784)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 220, F, F)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7373(m, q)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = E
	goto b
l:
	q = f
	r = f + 9
	goto e
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, C, 8402784)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 220, D, D)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = t
	r = C
	goto e
f:
	if s != g {
		goto m
	}
n:
	if f == 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if ar&1 != 0 {
		goto l
	}
	t = f
	goto d
c:
	m.StepsLeft = a - 1
	Fn7373(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	s = o
	B = p
	goto f
g:
	o = g
	p = n
	goto c
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l1 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(b, uint32(l4)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(L) < uint32(N) {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	S = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(R) < uint32(S) {
		goto r
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+76))
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn7372(m, W, Y, 0, Z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		t = k
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn7374(m, d)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	y = 0
	if base.B2i32(g == y)|base.B2i32(n == y) != 0 {
		goto s
	}
	h = n
	i = g
t:
	m.StepsLeft = a - 1
	ag = Fn9986(m, d, x, i, h)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		o = i
		p = h
		goto c
	}
	m.StepsLeft = a - 1
	ai = Fn8371(m, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		o = i
		p = h
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	al = ak | 1
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(al)
	f = d
	s = i
	B = h
	goto f
p:
	if l2|l4 == 0 {
		e = k
		goto b
	}
	if l2 != 0 {
		goto u
	}
v:
	w = 1
	if l4 == 0 {
		e = w
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l4))) = K
	e = w
	goto b
u:
	J = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	goto v
q:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8564250)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m, 57, 142, 8621704, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		e = k
		goto b
	}
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8564250)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m, 57, 142, 8621725, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = k
	goto b
s:
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if 66 < uint32(z) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ad = Fn8537(m, ac, l, z, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		o = g
		p = n
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+28))
	h = af
	i = l
	goto t
m:
	m.StepsLeft = a - 1
	Fn6422(m, s, B)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	t = 0
	goto d
w:
	u = 0
	if r == u {
		v = u
		goto h
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aB = Fn9990(m, l0, l3, q, j, aA, j, r, j+9)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		v = u
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if G != 0 {
		goto x
	}
y:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l4))) = aE
	v = 1
h:
	m.StepsLeft = a - 1
	Fn7373(m, q)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = v
	goto b
j:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if av&1 != 0 {
		goto w
	}
	goto k
x:
	base.MemoryCopy(m, l1, r, G)
	goto y
}
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, c, i, z, j, A, B, C, d, D, E, F, k, G, H int32
	var I, J, K, l, L, n, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, o, ag, ah, p, g, ai, q int32
	var aj, ak, al, r, s, am, an, ao, ap, aq, ar, t, as, e, at, au int32
	var u, v, av, aw, ax, ay, az, w, aA, aB, aC, aD, aE, aF, aG, aH int32
	var x, aI, aJ, aK, aL, aM, aN, aO, h int32
	f = 0
	y = m.G0
	c = y - 96
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == f {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = z
g:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	d = Fn10228(m, j, l2+4, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		h = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+144))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = F<<1 + 18
	if k != l1 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn11758(m, 8, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	if l == 0 {
		goto d
	}
	n = 0
	m.StepsLeft = b - 1
	N = Fn6674(m, c+92, c+88, l1, 57303132, n, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	if W&7 == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8823009)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	m.StepsLeft = b - 1
	Fn11755(m, 57, 141, 8656030, c+48)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if w == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn6563(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	Fn6432(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn11761(m, aF, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn10229(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	h = f
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return h
f:
	j = 0
	goto g
a:
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if x != 0 {
		goto m
	}
e:
	h = d
	goto c
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8823009)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	m.StepsLeft = b - 1
	Fn11755(m, 57, 141, 8751344, c - -64)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8823009)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn11755(m, 57, 141, 8656030, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	o = Fn6573(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+92))
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = g - ai
	if q != 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	al = Fn24540(m, aj, ak, g)
	a = m.M
	b = m.StepsLeft
	r = al
q:
	s = r
r:
	if s != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+144))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if e == au<<1 {
		goto t
	}
	v = 0
u:
	if v != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8823009)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	m.StepsLeft = b - 1
	Fn11755(m, 57, 141, 8812797, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == Y+l1 {
		goto n
	}
	goto k
o:
	r = q
	goto q
p:
	s = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8823009)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	m.StepsLeft = b - 1
	Fn11755(m, 57, 141, 8405340, c+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
t:
	u = e + d
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = u
	if e != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	v = 1
	goto u
v:
	base.MemoryCopy(m, u, as, e)
	goto w
m:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn6563(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	Fn6432(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn11761(m, aN, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, g, v, w, x, k, y, d, l, z, A, B, n, C, D int32
	var o, p, q, r, E, s, F, G, h, H, i, t, I, u, J, K int32
	var L, N, O, e int32
	var f, P, Q int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = 1
	switch l1 {
	case 0:
		goto e
	default:
	case 8:
		goto f
	case 9:
		goto g
	case 16:
		goto h
	case 17:
		goto i
	case 18:
		goto j
	case 22:
		goto k
	case 23:
		e = j
		goto c
	case 37:
		goto l
	}
	e = -1
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 1
k:
	s = 0
	if l2 != 13 {
		e = s
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+5))
	*(*int64)(unsafe.Add(a, uint32(b)+153)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = Q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	h = F | G<<8
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto m
	}
	u = h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K ^ L
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N ^ O
	m.StepsLeft = c
	return 16
h:
	r = 0
	if uint32(l2-17) < 4294967280 {
		e = r
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		e = r
		goto c
	}
	if l2 != 0 {
		goto o
	}
p:
	goto a
i:
	if uint32(l2-17) < 4294967280 {
		goto q
	}
	if l3 == 0 {
		goto a
	}
	if l2 != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	goto a
j:
	if l2 != 12 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	goto a
g:
	if uint32(l2-13) < 4294967284 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	goto a
f:
	if b == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn6312(m, b, 448)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = l
	if l != 0 {
		e = j
		goto c
	}
	m.StepsLeft = c - 1
	Fn11753(m)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn11754(m, 9076928, 0, 8618303)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = c - 1
	Fn11755(m, 6, 173, n, n)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
e:
	if b != 0 {
		d = b
		goto d
	}
	m.StepsLeft = c - 1
	g = Fn11758(m, 448, 9076928, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	if g != 0 {
		d = g
		goto d
	}
	m.StepsLeft = c - 1
	Fn11753(m)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn11754(m, 9076928, 0, 8618303)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = c - 1
	Fn11755(m, 6, 134, k, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = f
	goto a
b:
	m.StepsLeft = c
	return 0
u:
	m.StepsLeft = c
	return 0
t:
	m.StepsLeft = c
	return 0
q:
	m.StepsLeft = c
	return 0
r:
	base.MemoryCopy(m, b+132, l3, l2)
	goto s
o:
	base.MemoryCopy(m, l3, b+132, l2)
	goto p
m:
	if uint32(h) < 16 {
		e = s
		goto c
	}
	i = h - 16
	t = 8
	I = i<<(uint(t)%32) | int32(uint32(i&65280)>>(uint(t)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+159)) = uint16(I)
	u = i
	goto n
}
func Fn11958(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, c, d, g, L, N, O, P, Q, R, S, k, l, n, o int32
	var p, q, r, s, t, u, v, i, w, x, y, T, U, V, W, z int32
	var e, X, Y, Z, aa, A, ab, ac, B, ad, ae, af, ag, ah, C, ai int32
	var aj, D, ak, E, al, am, an, ao, ap, F, aq, ar, as, at, au, G int32
	var av, H, aw, ax, I, ay, az, aA, aB, aC, j, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, J, aL, aM, aN, h int32
	f = 0
	K = m.G0
	c = K - 144
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	O = Fn6582(m, c, 50, N, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		h = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	R = Fn8261(m, Q, c - -64)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 2 {
		goto e
	}
	k = 1431192645
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = 16711935
	o = base.I32_rotr(l&n, int32(8)) | base.I32_rotr(l, int32(24))&n
	if o == k {
		goto f
	}
	t = o
	u = k
g:
	if uint32(t) < uint32(u) {
		goto h
	}
	v = 1
i:
	i = v
j:
	if i != 0 {
		goto k
	}
	w = 0
l:
	x = w
	y = base.B2i32(i != 0)
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	V = Fn7450(m, U, 52, -1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto d
	}
	z = 0
	m.StepsLeft = b - 1
	e = Fn7679(m, z, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
	A = 524299
o:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8699653)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11755(m, 46, A, B, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7103(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	J = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn11761(m, aL, 9076928, J)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8446(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = J
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	x = c
	y = 1
	goto m
f:
	p = 17920
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	r = 8
	s = (q<<(uint(r)%32) | int32(uint32(q)>>(uint(r)%32))) & 65535
	if s == p {
		i = 0
		goto j
	}
	t = s
	u = p
	goto g
h:
	v = -1
	goto i
k:
	w = c
	goto l
d:
	m.StepsLeft = b - 1
	ag = Fn11936(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn8446(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	D = aj
r:
	if g == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = ak
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	am = Fn7607(m, d, c+60, x, D, E, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao | 1024
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
u:
	if y == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	G = Fn6597(m, au, c+56, 57382260)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn7612(m, d, H, G)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto b
	}
	I = c - -64
	m.StepsLeft = b - 1
	ay = Fn7614(m, d, 0, I)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn11761(m, aA, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	j = Fn11757(m, aC, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aE = Fn7614(m, d, j, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8446(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn6433(m, aH, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = 1
	goto c
w:
	m.StepsLeft = b - 1
	Fn7103(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
n:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Z = Fn11934(m, l0, 52, Y, e, -1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		goto w
	}
	A = 524334
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	goto u
q:
	D = 0
	goto r
s:
	E = 0
	goto t
v:
	F = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	as = Fn7833(m, 57382260, F, F, aq, ar, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 < as {
		h = 1
		goto c
	}
	goto b
	goto b
}
func Fn12063(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, ac, c, A, ad, e, B, w, f, n, ae, C, D, x, y, E int32
	var F, af, ag, G, o, H, p, I, ah, ai, J, aj, z, K, ak, L int32
	var N, O, al, q, l, r, am, P, Q, an, R, ao, s, S, T, ap int32
	var U, V, W, aq, X, Y, Z, ar, g, h, i, j, k, as, t, u int32
	var at, aa, au, ab, av, aw, v, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI int32
	_ = aG
	d = 0
	ac = m.G0
	c = ac - 4128
	m.G0 = c
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A&-2 != 2 {
		goto k
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 8 {
		goto l
	}
	J = B
m:
	if J&255 == 6 {
		goto n
	}
	z = 1
	m.StepsLeft = a - 1
	K = Fn708(m, e, z)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K == 0 {
		goto o
	}
	L = K
p:
	q = 0
	l = L
c:
	r = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if am != 6 {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(r)))
	if R != 0 {
		s = R
		goto h
	}
	ao = *(*int32)(unsafe.Add(b, 12))
	U = 0
	V = ao
r:
	W = 1
	if A == 2 {
		t = W
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch aq - 2 {
	case 0:
		goto s
	case 1:
		t = W
		goto d
	default:
	}
	X = 3
	Y = l0 + 80
	m.StepsLeft = a - 1
	Z = Fn712(m, Y, X)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if Z == 2 {
		goto t
	}
	t = base.B2i32(Z != 0)
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a - 1
	u = Fn11837(m, q, l)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if u == 0 {
		goto u
	}
	ab = c + 32
	m.StepsLeft = a - 1
	av = Fn12047(m, U+16, V, ab)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn6794(m, ab, 8416932)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if v != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 32
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8521411, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7478(m, u)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	m.G0 = c + 4128
	m.StepsLeft = a
	return
s:
	t = 0
	goto d
b:
	m.StepsLeft = a - 1
	Fn691(m, h, k, g, j, i)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = a - 1
	Fn690(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		g = 0
		h = 1
		i = d
		j = d
		k = d
		goto b
	}
a:
	m.StepsLeft = a
	return
o:
	N = 0
	O = *(*int32)(unsafe.Add(b, _consts[47]))
	if O == N {
		goto w
	}
	al = *(*int32)(unsafe.Add(b, uint32(O)+4))
	g = al + 16
	h = 5
	i = e
	j = 0
	k = z
	goto b
l:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, _consts[47]))
	if f == 0 {
		q = w
		l = d
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if n == f {
		q = w
		l = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if ae&1 != 0 {
		goto x
	}
	G = n
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(G)+8))
	H = base.B2i32(o == f)
	if o == f {
		p = H
		goto f
	}
	if o != 0 {
		G = o
		goto y
	}
	p = H
f:
	I = p
z:
	if I != 0 {
		goto A
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	J = ai
	goto m
x:
	C = *(*int32)(unsafe.Add(b, uint32(n)+272))
	if C == 0 {
		goto B
	}
	D = C + 1
	x = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = D - 1
	E = 0
	F = base.B2i32(y != E)
	if y == E {
		p = F
		goto f
	}
	af = *(*int32)(unsafe.Add(b, uint32(n)+288))
	ag = *(*int32)(unsafe.Add(b, uint32(af+x)))
	if ag != f {
		D = y
		x = x + 4
		goto C
	}
	p = F
	goto f
B:
	I = 0
	goto z
A:
	ah = *(*int32)(unsafe.Add(b, uint32(e)))
	q = ah
	l = d
	goto c
n:
	aj = *(*int32)(unsafe.Add(b, uint32(e)))
	L = aj
	goto p
w:
	g = N
	h = 9
	i = e
	j = 34
	k = z
	goto b
h:
	S = 16
	T = *(*int32)(unsafe.Add(b, uint32(s)+12))
	m.StepsLeft = a - 1
	ap = Fn24553(m, s+S)
	b = m.M
	a = m.StepsLeft
	if T == ap {
		U = s
		V = T
		goto r
	}
	g = 0
	h = 9
	i = r
	j = S
	k = 2
	goto b
q:
	P = 2
	m.StepsLeft = a - 1
	Q = Fn708(m, r, P)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		s = Q
		goto h
	}
	g = 0
	h = 9
	i = r
	j = 16
	k = P
	goto b
t:
	g = 0
	h = 9
	i = Y
	j = 2
	k = X
	goto b
u:
	aa = 0
	m.StepsLeft = a - 1
	Fn24279(m, aa, 2, 8757635, aa)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = a - 1
	aG = Fn6329(m, v)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
v:
	if t == 0 {
		goto D
	}
E:
	m.StepsLeft = a - 1
	aA = Fn10823(m, v, u)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto j
D:
	m.StepsLeft = a - 1
	ay = Fn12009(m, v, u)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto g
	}
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 32
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8521382, c+16)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, c, B, C, D, E, F, G, d, H, I, p, J, K, q int32
	var L, N, n, O, P, Q, o, e, r, k, R, S, T, s, l, t int32
	var u, v, U, V, w, W, g, i, X, Y, Z, aa, ab, f, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, y, ak, al, am, z, an, j, ao, ap int32
	var aq, ar, as int32
	_, _ = ae, ag
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l1|base.B2i32(l3 == h) == h {
		goto g
	}
	if l6 != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	m.StepsLeft = b - 1
	n = Fn4561(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	o = P
	e = Q
	r = h
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if R&4 != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = T
	l = S
	t = k
	u = e + 24
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn4725(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = w
	i = w
m:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn12196(m, l1, l4, l3, i, l7, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
o:
	if f == 0 {
		goto b
	}
	if l9 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn4603(m, n, s, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	o = o - 1
	e = u
	r = l
	k = t
	goto i
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn697(m, 1, 8602660, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4701(m, j+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	goto c
h:
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	F = Fn12196(m, l1, l4, l3, l6, l7, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
w:
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
v:
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	m.StepsLeft = b - 1
	D = Fn12189(m, l2, l6, l6+16, C, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto w
x:
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
j:
	s = k
	l = r
	t = k + 1
	u = e + 16
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	i = V
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Y = Fn12189(m, l2, i, i+16, X, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto o
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ac) <= uint32(U) {
		goto D
	}
	goto q
r:
	x = 6
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn4592(m, n, l, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn797(m, j, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, k, c, l, h, r, W, s, X, e, t int32
	var u, j, Y, Z, v, w, aa, n, x, ab, y, ac, z, A, f, B int32
	var C, ad, D, ae, af, ag, E, ah, ai, aj, F, ak, al, am, G, an int32
	var H, I, ao, ap, aq, o, d, i, J, ar, K, as, g, L, at, N int32
	var au, av, aw, O, ax, ay, az, P, aA, Q, p int32
	q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if R&64 == q {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = aq
	d = l3
	i = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		p = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if J != 6 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = 0
	L = ar
n:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn12189(m, L, d, d+16, at, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	if N == 0 {
		goto g
	}
	Q = N
o:
	o = o - 1
	d = Q
	i = ao<<1&8 ^ 24 + i
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	goto j
b:
	m.StepsLeft = b
	return p
g:
	p = 0
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = V
	c = l3
	l = q
	h = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	t = W
r:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == j {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 1
	w = j + v
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = (Z<<(uint(v)%32)&8^24)*j + aa
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x == 0 {
		j = w
		goto s
	}
	if x == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4725(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y
	A = y
v:
	f = z
	B = w
	C = A
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	D = Fn12189(m, t, c, c+16, ad, C, l4, l5)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if D == 0 {
		goto g
	}
	H = D
	I = B
x:
	k = k - 1
	c = H
	l = I
	h = h + (T<<1&8 ^ 24)
	goto p
y:
	m.StepsLeft = b - 1
	s = Fn4725(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = s
	t = s
	goto r
q:
	if r != 0 {
		goto y
	}
	H = c
	I = l
	goto x
a:
	m.StepsLeft = b
	return 0
t:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	f = 0
	B = u
	C = Y
	goto w
u:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	z = 0
	A = ab
	goto v
z:
	m.StepsLeft = b - 1
	K = Fn4725(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = K
	L = K
	goto n
m:
	if J != 0 {
		goto z
	}
	Q = d
	goto o
}
func Fn12327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, l, n, S, o, T, U, g, V, W, X, Y, Z, aa, p int32
	var q, ab, ac, ad, ae, af, h, ag, i, r, s, t, u, v, ah, ai int32
	var w, aj, x, ak, al, am, an, e, ao, y, z, ap, aq, A, ar, B int32
	var as, at, C, au, D, E, F, G, H, I, av, aw, J, ax, K, ay int32
	var j, L, f, az, aA, N, aB, aC, c int32
	var aD, O, P, Q, aE, k, aF, aG, aH int64
	R = m.G0
	d = R - 32
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		c = l
		goto b
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if base.B2i32(4 <= uint32(n))&base.B2i32(n != 5) == 0 {
		goto j
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aa == 4 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto l
	}
	i = 0
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -2926318169871755815
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = 16711935
	t = 8
	u = 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_rotr(r&s, t) | base.I32_rotr(r, u)&s
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto n
	}
	P = 1
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	aE = base.I64_div_s(O-P, Q)
	k = (aE + P) * Q
o:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	w = m.T0[ai].(func(*base.Module, int32, int32, int32, int64) int32)(m, v, d+u, t, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	e = w
q:
	if e == 522 {
		goto f
	}
	if e != 0 {
		c = e
		goto b
	}
f:
	if i&1024 != 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	A = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, z, y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto b
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	C = m.T0[at].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, d+8, 12, aG)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto b
	}
	D = i
	E = 0
r:
	if D&1024 != 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if F == 3 {
		goto s
	}
	G = 0
t:
	H = G | F
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	J = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, I, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto b
	}
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aH
	if base.B2i32(l1 == 0)|E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b - 1
	K = Fn12554(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if K != 0 {
		c = K
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto u
	}
h:
	aB = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	c = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aD
	goto c
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)+48))
	m.StepsLeft = b - 1
	h = m.T0[af].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h&512 == 0 {
		i = h
		goto m
	}
	D = h
	E = 1
	goto r
v:
	c = 5
	goto b
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto i
	}
	goto v
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if S == 0 {
		goto x
	}
y:
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(W)
	goto k
x:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	m.StepsLeft = b - 1
	g = m.T0[U].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 5 {
		goto w
	}
	if g != 0 {
		c = g
		goto b
	}
	goto y
a:
	m.StepsLeft = b
	return 0
n:
	k = 0
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aF != -2926318169871755815 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, 11115836, 1, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto q
s:
	G = 16
	goto t
u:
	f = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(f)+28)))
	aA = az & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aA)
	N = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if N != 0 {
		f = N
		goto z
	}
	goto h
	goto h
}
func Fn12408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var L, q, r, N, k, O, P, s, t, u, Q, R, c, v, l, e int32
	var g, S, aj, w, x, h, f, n, ak, y, d, o, al, z, A, B int32
	var T, U, V, W, j, C, X, am, an, Y, i, Z, p, D, E, F int32
	var ao, ap, G, aa, ab, H int32
	var ac, I, ad, J, ae, K, af, ag, ah, ai int64
	L = 0
	ac = 0
	q = 1
	if l3 == q {
		goto h
	}
	r = 3 - l3
	N = l2 & -2
	if N <= r {
		t = r
		u = L
		goto b
	}
	k = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0+k))))
	P = base.B2i32(O != 0)
	if O != 0 {
		t = k
		u = P
		goto b
	}
	s = k + 2
	if s < N {
		k = s
		goto i
	}
	t = s
	u = P
b:
	Q = 1
	R = t ^ Q
	c = 2
	v = u
	l = l0 + l3&Q
j:
	e = l0 + R
	if uint32(e) <= uint32(l) {
		h = l
		f = q
		goto c
	}
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[48]))))
	if aj&1 != 0 {
		goto l
	}
	switch S - 43 {
	case 0:
		goto m
	default:
		x = g
	case 2:
		goto n
	}
d:
	h = x
	f = q
c:
	if uint32(e) <= uint32(h) {
		d = h
		goto e
	}
	n = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ak != 48 {
		d = n
		goto e
	}
	y = n + c
	if uint32(y) < uint32(e) {
		n = y
		goto o
	}
	d = y
e:
	if uint32(e) <= uint32(d) {
		goto p
	}
	o = 0
	I = ac
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*int8)(unsafe.Add(b, uint32(o+d))))
	z = al - 48
	if uint32(z) <= 9 {
		goto r
	}
	B = o
	J = I
s:
	T = base.B2i32(uint32(z) < 10)
	if 0 <= J {
		U = T
		V = B
		K = J
		goto f
	}
	if f != 0 {
		goto t
	}
	ae = int64(-9223372036854775807 - 1)
u:
	W = T
	j = B
	ag = ae
v:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ag
	if j|base.B2i32(h != d) == 0 {
		goto w
	}
	if W|v != 0 {
		i = v
		goto a
	}
	C = j + d
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	am = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am)+uint32(_consts[48]))))
	if an&X == 0 {
		i = X
		goto a
	}
	Y = C + c
	if uint32(Y) < uint32(e) {
		C = Y
		goto x
	}
	i = 0
a:
	Z = c * 19
	if uint32(j) < uint32(Z) {
		H = i
		goto g
	}
	if uint32(Z) < uint32(j) {
		goto y
	}
	p = 0
	D = d
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[49]))))
	ao = base.B2i32(E != F)
	if ao == 0 {
		goto A
	}
B:
	if E != F {
		goto C
	}
	ap = int32(*(*int8)(unsafe.Add(b, uint32(d+c*18))))
	G = ap - 56
D:
	if G < 0 {
		H = i
		goto g
	}
	if f != 0 {
		goto E
	}
	ah = int64(-9223372036854775807 - 1)
F:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ah
	if f != 0 {
		goto G
	}
	aa = i
H:
	if G != 0 {
		goto I
	}
	ab = aa
J:
	H = ab
g:
	m.StepsLeft = a
	return H
h:
	R = l2
	c = 1
	v = L
	l = l0
	goto j
l:
	w = g + c
	if uint32(w) < uint32(e) {
		g = w
		goto k
	}
	x = w
	goto d
m:
	x = g + c
	goto d
n:
	h = g + c
	f = 0
	goto c
f:
	if f != 0 {
		goto K
	}
	af = 0 - K
L:
	W = U
	j = V
	ag = af
	goto v
p:
	U = 1
	V = 0
	K = ac
	goto f
r:
	ad = base.I64_extend_i32_u(z) + I*10
	A = o + c
	if uint32(d+A) < uint32(e) {
		o = A
		I = ad
		goto q
	}
	B = A
	J = ad
	goto s
t:
	ae = 9223372036854775807
	goto u
K:
	af = K
	goto L
w:
	i = -1
	goto a
y:
	if f != 0 {
		goto M
	}
	ai = int64(-9223372036854775807 - 1)
N:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ai
	m.StepsLeft = a
	return 2
A:
	if uint32(p) < 17 {
		p = p + 1
		D = D + c
		goto z
	}
	goto B
C:
	G = (base.I32_extend8_s(E) - base.I32_extend8_s(F)) * 10
	goto D
E:
	ah = 9223372036854775807
	goto F
G:
	aa = 3
	goto H
I:
	ab = 2
	goto J
M:
	ai = 9223372036854775807
	goto N
}
func Fn12575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, i, c, x, T, q, y, j, z, U, r, A, V, W, X int32
	var B, C, Y, s, k, D, Z, aa, t, E, F, ab, f, ac, d, G int32
	var ad, H, ae, af, I, ag, ah, ai, u, aj, l, ak, v, J, K, al int32
	var g, am, e, L, an, N, ao, ap, O, aq, ar, as, w, at, n, h int32
	var P, au, av, Q int32
	var R, aw, S, ax, ay, az int64
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = p - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x <= o {
		goto i
	}
	q = 4
	y = x
	j = o
	z = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(U+q)))
	if r != 0 {
		goto k
	}
	s = y
	k = j
l:
	D = z + 1
	if D < s {
		q = q + 16
		y = s
		j = k
		z = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = Z - 1
	if k != 0 {
		h = k
		goto b
	}
m:
	if l1 != 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if aa == 0 {
		goto c
	}
	t = 0
	E = -1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if ab <= F {
		goto c
	}
	f = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+416))
	d = *(*int32)(unsafe.Add(a, uint32(ac+t)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == f {
		l = f
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < 2 {
		l = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af + 1
	I = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if I == 0 {
		u = f
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag < p {
		u = f
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R & -268435457
	m.StepsLeft = b - 1
	ah = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw | R&268435456
	u = ah
e:
	m.StepsLeft = b - 1
	Fn12324(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = u
d:
	if l == 0 {
		t = t + 4
		E = F
		goto n
	}
	h = l
b:
	if l1 == 2 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, _consts[50]))
	if P != 0 {
		goto q
	}
f:
	Q = h
r:
	m.StepsLeft = b
	return Q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = T - 1
	goto m
k:
	if base.B2i32(l1 != 2) == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	W = Fn12581(m, r, 1, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = W
u:
	if j != 0 {
		goto v
	}
	C = B
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = Y
	k = C
	goto l
s:
	m.StepsLeft = b - 1
	A = Fn12581(m, r, 2, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		B = A
		goto u
	}
	goto t
a:
	m.StepsLeft = b
	return 0
v:
	C = j
	goto w
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if ak == 0 {
		goto x
	}
	v = 0
	J = -1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if al <= K {
		goto z
	}
	g = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+416))
	e = *(*int32)(unsafe.Add(a, uint32(am+v)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == g {
		n = g
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if ao < 2 {
		n = g
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap + 1
	O = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if O == 0 {
		w = g
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aq < p {
		w = g
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S & -268435457
	m.StepsLeft = b - 1
	ar = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax | S&268435456
	w = ar
h:
	m.StepsLeft = b - 1
	Fn12324(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = w
g:
	if n == 0 {
		v = v + 4
		J = K
		goto y
	}
	h = n
	goto b
x:
	h = 0
	goto b
z:
	h = 0
	goto b
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = az
	goto p
q:
	m.StepsLeft = b - 1
	au = m.T0[P].(func(*base.Module, int32) int32)(m, 203)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		Q = 778
		goto r
	}
	goto f
	goto f
}
func Fn12593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, z, n, A, B, C, D, E, o, g, F, G, H, I, J int32
	var d, K, L, N, h, O, P, Q, p, k, R, S, q, T, U, i int32
	var V, r, s, W, X, Y, t, Z, aa, ab, u, v, ac, ad, ae, af int32
	var ag, w int32
	var x, ah, ai, e, aj, y int64
	var l, ak, al, j float64
	_ = I
	f = l2
	x = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&1 != 0 {
		goto a
	}
	switch l1 - 65 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	}
	P = int32(uint32(b)>>3)&2 | b
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(P)
	m.StepsLeft = c - 1
	Fn12592(m, l0, 66, f)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	k = p & -1085
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(k)
	if f != 1 {
		goto k
	}
l:
	if p&2 == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if f == S {
		i = k
		goto e
	}
	m.StepsLeft = c - 1
	q = Fn12365(m, l0, f)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if q != 0 {
		w = q
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = U
e:
	if i&25090 != 2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if V != 1 {
		goto a
	}
	if i&4096 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac <= v {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+v))) = uint8(ae)
f:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ag = af | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ag)
a:
	w = 0
n:
	m.StepsLeft = c
	return w
j:
	if b&8 != 0 {
		goto p
	}
	if b&36 != 0 {
		goto q
	}
	if b&18 == 0 {
		h = b
		j = float64(0)
		goto d
	}
	m.StepsLeft = c - 1
	al = Fn12241(m, l0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	h = N
	j = al
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	O = h&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(O)
	goto a
i:
	if b&36 != 0 {
		goto r
	}
	if b&8 != 0 {
		goto s
	}
	if b&18 == 0 {
		d = b
		e = x
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		d = b
		e = x
		goto c
	}
	E = m.G0
	o = 16
	g = E - o
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = c - 1
	I = Fn12408(m, F, g+8, G, H)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + o
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = J
	e = ai
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	K = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(K)
	goto a
h:
	m.StepsLeft = c - 1
	Fn12632(m, l0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	if b&16 != 0 {
		B = b & 62032
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(B)
		goto a
	}
	m.StepsLeft = c - 1
	Fn12592(m, l0, 66, f)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if n&2 == 0 {
		goto a
	}
	A = n&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(A)
	goto a
b:
	m.StepsLeft = c
	return 0
r:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = b
	e = ah
	goto c
s:
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		goto t
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		goto u
	}
	d = b
	e = base.I64_trunc_sat_f64_s(l)
	goto c
t:
	d = b
	e = int64(-9223372036854775807 - 1)
	goto c
u:
	d = b
	e = 9223372036854775807
	goto c
p:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = b
	j = ak
	goto d
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = b
	j = base.F64_convert_i64_s(aj)
	goto d
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R & -2
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(f)
	i = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 7809 {
		goto v
	}
	u = r
w:
	if u == 7810 {
		goto f
	}
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto x
	}
	y = 0
y:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint64(base.I64_extend_i32_s(t+1)) <= uint64(y) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = ab
	goto w
x:
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = c - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	y = base.I64_extend_i32_s(X)
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	goto f
}
func Fn12617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, h, j, q, I, J, r, k, K, e, s, L, N, O, P int32
	var t, Q, l, R, n, S, T, u, v, U, V, w, W, X, f, Y int32
	var i, Z, aa, ab, ac, o, x, ad, p, y, ae, af, ag, ah, ai, aj int32
	var ak, al, z, am, A, an, B, C, D, ao, g, ap, aq, ar, E, as int32
	var F, G, at, au, av, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	h = l0 + 70
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		goto c
	}
	if 3 <= uint32(j) {
		goto g
	}
	r = j
h:
	switch r&255 - 1 {
	case 0:
		c = 101
		goto a
	case 1:
		goto i
	default:
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	L = m.T0[s].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto d
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 80619
	*(*int32)(unsafe.Add(a, uint32(d))) = 8575399
	t = 11
	m.StepsLeft = b - 1
	Fn12224(m, t, 8820234, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+64))
	z = al + l<<1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	B = *(*int32)(unsafe.Add(a, uint32(aj+ak&(am<<(uint(A)%32)|an))))
	C = 16711935
	m.StepsLeft = b - 1
	D = Fn12634(m, l0, base.I32_rotr(B&C, A)|base.I32_rotr(B, int32(24))&C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto a
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap == 0 {
		goto m
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	av = au - 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(av)
	c = 0
	goto a
g:
	m.StepsLeft = b - 1
	q = Fn12440(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q != 0 {
		c = q
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = J
	goto h
b:
	m.StepsLeft = b
	return 0
i:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K < k {
		c = k
		goto a
	}
	goto c
n:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R != 0 {
		goto o
	}
	goto k
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if P != 0 {
		goto n
	}
	goto j
o:
	if l == 0 {
		goto e
	}
	x = l
p:
	ad = x - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ad)
	p = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ae == p {
		c = p
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if af != 0 {
		c = p
		goto a
	}
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ai = ah & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ai)
	goto f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if n == 0 {
		goto q
	}
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(T)
	u = 1
	v = n - u
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(v)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	V = U & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(V)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h+base.I32_extend8_s(n)<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(w)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	X = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(v)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = X
	f = *(*int32)(unsafe.Add(a, uint32(W)+72))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if Y&32 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn12281(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	o = ac
s:
	if o == 0 {
		goto e
	}
	x = o
	goto p
q:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	c = 101
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+144))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = aa - 1
	o = w
	goto s
m:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	E = *(*int32)(unsafe.Add(a, uint32(aq+ar)+8))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(as)
	F = 16711935
	m.StepsLeft = b - 1
	G = Fn12634(m, l0, base.I32_rotr(E, int32(24))&F|base.I32_rotr(E&F, int32(8)))
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if G == 0 {
		goto l
	}
	c = G
	goto a
}
func Fn12645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, L, w, N, x, O, g, P, Q, R, y, z, A, e, B int32
	var C, S, D, T, v, E, U, F, G, V, W, X, h, Y, l, q int32
	var Z, aa, d, ab, ac, i, ad, r, f, ae, af, ag, s, ah, ai, H int32
	var aj, ak, al, t, j, am, u, an, ao, ap, aq, ar, n, as, o int32
	var I, at, au, J, av, p, aw, K, ax int64
	k = m.G0
	c = k + -64
	m.G0 = c
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+18)))
	w = l1 + L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(N) < uint32(w) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = *(*int32)(unsafe.Add(a, uint32(g)+40))
	I = base.I64_extend_i32_u(P - 4)
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	at = base.I64_div_u_s(I+base.I64_extend_i32_u(Q-R)-1, I)
	y = base.I32_wrap_i64(at)
	if y != 0 {
		goto f
	}
g:
	o = 0
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81171
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575399
	x = 11
	m.StepsLeft = b - 1
	Fn12224(m, x, 8820234, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		o = x
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(w-4)))
	A = 16711935
	e = base.I32_rotr(z&A, int32(8)) | base.I32_rotr(z, int32(24))&A
	B = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	if 2 <= uint32(e) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81186
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575399
	D = 11
	m.StepsLeft = b - 1
	Fn12224(m, D, 8820234, k+-48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = D
	goto b
k:
	v = B - 1
	if v != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(G)+228))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	h = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, e, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+228))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aa
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == 0 {
		d = i
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l)+16))
	K = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aw + K
	ax = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ax + K
	if i == 0 {
		goto d
	}
	r = i
p:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != e {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	s = f
s:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if ai != 1 {
		goto t
	}
	m.StepsLeft = b - 1
	ak = Fn12652(m, g, s, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = ak
u:
	j = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if j == 0 {
		n = t
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if am&32 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn12281(m, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = t
c:
	if n != 0 {
		o = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v != 0 {
		e = as
		B = v
		goto h
	}
	goto g
i:
	S = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if uint32(e) <= uint32(S) {
		goto k
	}
	goto j
d:
	m.StepsLeft = b - 1
	aq = Fn12652(m, g, 0, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = aq
	goto c
l:
	m.StepsLeft = b - 1
	E = Fn12561(m, g, e, k+-8, k+-4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if F != 0 {
		s = F
		goto s
	}
	goto m
n:
	au = *(*int64)(unsafe.Add(a, uint32(l)+16))
	J = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = au + J
	av = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = av + J
	r = q
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ag
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575399
	H = 11
	m.StepsLeft = b - 1
	Fn12224(m, H, 8820234, k+-32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = H
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	an = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+128))
	*(*int32)(unsafe.Add(a, uint32(u)+128)) = ao - 1
	n = t
	goto c
}
func Fn12759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, c, v, w, e, x, k, l int64
	var y, z, A, j, d, B, C, D, E, F, G, H, I, J, n, o int32
	var K, L, N, f, p, q, O, P, Q, R, g, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, r, s, af, ag, ah, ai, aj, h int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	_, _, _, _, _ = W, Y, ag, ao, aq
	i = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(t) <= uint64(i) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(i)))) = uint8(A)
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if j == 0 {
		goto h
	}
	if j&1 != 0 {
		goto i
	}
	if j&12 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = s
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ag = Fn12292(m, af, 8862986, -1, s, -1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj - 8
	l = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2 <= uint64(l) {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	if ak != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn12755(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = u - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if C&16 != 0 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E != 0 {
		goto n
	}
	if l1 == 0 {
		e = c
		f = d
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if H != 0 {
		e = c
		f = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		e = c
		f = d
		goto c
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(J)
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(c)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	o = n - 8
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = v + 1
	m.StepsLeft = b - 1
	K = Fn12763(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 7 {
		goto o
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = w
	f = N
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p - 8
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = x + 1
	m.StepsLeft = b - 1
	Fn12371(m, f, p, e, 7810, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn12762(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12371(m, d, F, c, -1, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn12364(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = R - 8
	k = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(k) {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	m.StepsLeft = b
	return
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = k - 1
	goto e
q:
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 57636660
	X = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = X - U
	Y = 57636696
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = Z - 1
	goto r
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12364(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(h))) = l - 1
	goto d
k:
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 57636660
	ap = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ap - am
	aq = 57636696
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ar - 1
	goto l
}
func Fn12960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, h, d, i, k, l, N, O, j, u, P, Q, R, S int32
	var e, v, w, T, x, y, z, n, A, B, C, o, U, V, W, X int32
	var f, D, Y, E, F, G, Z, aa, H, p, ab, ac, ad, ae, g, af int32
	var ag, ah, ai, aj, I, ak, J, al, K, q, r, L, am int32
	_, _, _ = Q, V, ac
	s = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto f
	}
	G = s
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if Z&128 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	H = *(*int32)(unsafe.Add(a, uint32(l5+G<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab <= p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = ae + p*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 129
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = ai + aj*20
	*(*int32)(unsafe.Add(a, uint32(I-4))) = l1
	ak = 251
	*(*uint8)(unsafe.Add(a, uint32(I-19))) = uint8(ak)
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J <= 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l6 != 0 {
		goto j
	}
	K = 33
k:
	if aa != 0 {
		goto l
	}
	q = K
m:
	if l7 != 0 {
		goto n
	}
	r = q
o:
	if l8 != 0 {
		goto p
	}
	L = r
q:
	am = L & 255
	*(*uint16)(unsafe.Add(a, uint32(al+J*20-18))) = uint16(am)
b:
	m.StepsLeft = c
	return
f:
	if l8 != 0 {
		goto r
	}
	h = 0
s:
	d = t
	i = l5
	k = s
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if N == 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	u = j + 2
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P <= j {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = S + j*20
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 51
a:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if w&3 == 2 {
		goto x
	}
	y = h
y:
	z = l3 + k
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	A = n + 1
	if w&8 != 0 {
		goto z
	}
	B = 52
A:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+B))))
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U <= o {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = X + o*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = 64908
C:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D <= 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(Y+D*20-18))) = uint16(y)
d:
	E = k + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		d = F
		i = i + 4
		k = E
		goto t
	}
	G = E
	goto g
r:
	h = 16
	goto s
u:
	if l6 == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if O&8 == 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = c - 1
	Q = Fn12428(m, b, 51, l, u, 0)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto a
	}
e:
	m.StepsLeft = c
	return
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&128 != 0 {
		goto D
	}
	x = h
E:
	y = x
	goto y
D:
	x = h | l6&2 | 1
	goto E
z:
	B = 50
	goto A
B:
	m.StepsLeft = c - 1
	V = Fn12416(m, b, 140, z, n, A, C)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto C
h:
	m.StepsLeft = c - 1
	ac = Fn12428(m, b, 129, l2, H, l4)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	goto i
j:
	K = l6 | 1
	goto k
l:
	q = 0
	goto m
n:
	r = q | 8
	goto o
p:
	L = r | 16
	goto q
}
func Fn13009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, L, n, N, f, o, O, y, z, P, p, q, A, Q int32
	var R, S, T, U, r, V, h, W, B, X, Y, Z, i, s, aa, C int32
	var ab, j, e, ac, ad, D, g, t, ae, E, F, af, u, v, G, ag int32
	var ah, k, ai, H, aj, ak, al, l, d, am, an, ao, I, J, K int32
	w = l1 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if L&64 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if N&64 != 0 {
		goto b
	}
	f = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(o-173) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f = S
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	m.StepsLeft = b
	return K
g:
	e = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if ad&64 == e {
		d = e
		goto a
	}
	D = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(t-173) {
		goto k
	}
	D = g + 12
	goto j
d:
	m.StepsLeft = b - 1
	r = Fn13007(m, l0, n, l5)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	W = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if W <= h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = Z + h*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = 51
	s = h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	C = Fn13007(m, l0, aa, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if s != 0 {
		I = C
		J = r
		K = s
		goto f
	}
	j = C
	goto g
b:
	m.StepsLeft = b - 1
	T = Fn13007(m, l0, x, l4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	j = T
	goto g
i:
	if o == 176 {
		goto n
	}
	y = o
o:
	z = y & 255
	switch z - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	case 14:
		goto p
	default:
	}
	if z != 118 {
		goto d
	}
	goto b
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if P&32 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p == 0 {
		goto d
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if q < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if A == 0 {
		goto b
	}
	Q = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if Q <= q {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A+q*12)+4)))
	if R&15 != 0 {
		goto b
	}
	goto d
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	y = O
	goto o
c:
	m.StepsLeft = b
	return 0
l:
	B = 0
	m.StepsLeft = b - 1
	X = Fn12428(m, c, 51, r, B, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	s = X
	goto m
a:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = Fn13007(m, l0, am, l5)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	I = j
	J = an
	K = d
	goto f
q:
	d = k
	goto a
k:
	if t == 176 {
		goto r
	}
	E = t
s:
	F = E & 255
	switch F - 154 {
	case 0, 1, 2:
		d = e
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto e
	case 14:
		goto t
	default:
	}
	if F == 118 {
		d = e
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ai <= k {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = al + k*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l))) = 51
	goto q
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if af&32 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if u == 0 {
		goto e
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(g)+32)))
	if v < 0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if G == 0 {
		d = e
		goto a
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if ag <= v {
		d = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G+v*12)+4)))
	if ah&15 != 0 {
		d = e
		goto a
	}
	goto e
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	E = ae
	goto s
u:
	H = 0
	m.StepsLeft = b - 1
	aj = Fn12428(m, c, 51, j, H, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	d = aj
	goto a
}
func Fn13097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, q, z, g, A, f, B, C, D, l, b, E, n, F, G, r int32
	var H, d, I, J, s, K, L, N, t, O, P, Q, R, S, e, T int32
	var U, u, V, W, X, v, w, x, Y, o, Z, aa, ab, p, ac, ad int32
	var ae int32
	var h, i, j, k int64
	y = l4
	q = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	m.StepsLeft = c - 1
	C = Fn12933(m, l2, g+12, f, q)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = c - 1
	b = Fn12249(m, B, 52)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	if base.B2i32(C == n)|base.B2i32(l < n) == n {
		goto d
	}
	if b == 0 {
		goto b
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Q = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(Q)
	R = 176
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	e = Fn12249(m, S, 52)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U & 4194824
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u + 1
	V = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(V)
	W = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(X)+140))
	if u < v {
		o = e
		goto c
	}
	w = e
	x = v
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	m.StepsLeft = c - 1
	Fn12288(m, f, 8991578, g)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = w
c:
	m.StepsLeft = c - 1
	Z = Fn13066(m, l0, o, 3)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = ab + Z*48
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l3
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(y)
	ac = 64
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(ac)
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	Fn12230(m, ad, b)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	if b == 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	F = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(F)
	G = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	if l != 0 {
		goto g
	}
	r = 545261568
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	d = Fn12249(m, H, 52)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	Fn12230(m, O, b)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
g:
	r = 276826112
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J & 4194824
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 1
	K = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(K)
	L = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(N)+140))
	if t <= s {
		w = d
		x = t
		goto f
	}
	o = d
	goto c
}
func Fn13537(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, n, H, e, I, J, o, p, K, q, f, L, N, r int32
	var s, O, t, u, g, P, v, Q, R, w, S, x, T, h, y, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, z, af, ag, ah, A, ai int32
	var aj, B, ak, C, al, am, D, an, ao, ap, aq, ar, as, E, F, i int32
	var j, k, l, at int32
	_ = af
	d = 0
	G = m.G0
	c = G - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto h
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, e, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		E = e
		F = o
		goto d
	}
	q = p
j:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	m.StepsLeft = b - 1
	s = Fn708(m, f, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		E = f
		F = r
		goto d
	}
	t = s
l:
	u = 57637780
	if n == 2 {
		h = u
		goto b
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	v = 3
	m.StepsLeft = b - 1
	Q = Fn715(m, g, c+332, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto o
	}
	i = 1
	j = g
	k = v
	l = 9
e:
	m.StepsLeft = b - 1
	Fn691(m, l, k, 0, i, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	m.G0 = c + 336
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		j = d
		k = d
		l = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	i = 4
	j = E
	k = F
	l = 9
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	t = N
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[57])) = c + 48
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	U = Fn13531(m, c+328, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn13531(m, c+324, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+328))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+324))
	m.StepsLeft = b - 1
	ac = Fn13500(m, aa, ab, c+320, c+316, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	A = Fn13491(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aj&64 != 0 {
		goto s
	}
	B = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	C = Fn13491(m, ak, y)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	am = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if am&64 != 0 {
		goto u
	}
	D = 262
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	m.StepsLeft = b - 1
	an = Fn4563(m, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
c:
	m.StepsLeft = b - 1
	Fn13476(m, c+328)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+324)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+320)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+316)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	goto f
g:
	if 0 <= x {
		h = c + 332
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+332))
	x = S
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = 0
	h = u
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = w
	x = w
	goto g
p:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, _consts[58]))
	z = 0
	m.StepsLeft = b - 1
	af = Fn545(m, ae, z, 8565752, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
s:
	B = 6
	goto t
u:
	D = 6
	goto v
}
func Fn13945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aN, I, J, K, L, aO, j, N, O, P, k, Q, R, S, aP int32
	var l, n, T, U, aQ, V, d, W, X, aR, Y, Z, aS, aT, o, aa int32
	var aU, aV, aW, aX, ab, p, aY, aZ, q, f, r, s, ac, a0, a1, t int32
	var a2, a3, ad, u, ae, af, a4, ag, ah, a5, v, ai, aj, ak, w, al int32
	var am, an, a6, x, ao, ap, aq, ar, as, a7, y, at, au, av, z, g int32
	var a8, aw, a9, ax, A, ba, B, ay, az, bb, aA, e, aB, aC, bc, aD int32
	var aE, bd, be, h, aF, bf, bg, bh, C, bi, bj, D, i, E, F, aG int32
	var aH, bk, G, bl, bm, aI, H, aJ, aK, bn, aL, aM, bo, bp, bq int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aN&1 != 0 {
		goto o
	}
	ao = c - 179
	if int32(1)<<(uint(ao)%32)&1251 != 0 {
		goto p
	}
	ap = 0
q:
	if ap == 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = a7 + as<<2 - 4
	at = as + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	av = at - 1
	if av == au {
		A = au
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(g != 185)&base.B2i32(g != 180) == 0 {
		goto u
	}
v:
	aw = 0
	if base.B2i32(197 < uint32(g))|0 == aw {
		goto w
	}
	ax = 0
x:
	if base.B2i32(ax != 0) == 0 {
		y = y - 4
		at = av
		goto t
	}
	A = aw
e:
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	bo = Fn13963(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b
	return bo
h:
	aL = c - 31
	if int32(1)<<(uint(aL)%32)&1553 != 0 {
		goto y
	}
	aM = 0
z:
	if base.B2i32(c == 101)|aM != 0 {
		goto b
	}
	goto g
f:
	B = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(bb+az<<2-4)))
	e = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = e - 142
	if int32(1)<<(uint(aB)%32)&61451 != 0 {
		goto B
	}
	aC = 0
C:
	if base.B2i32(aC|(base.B2i32(e == 44)|base.B2i32(e == 113)) == 0)&base.B2i32(e != 53) != 0 {
		goto c
	}
	if B == e {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
o:
	I = c - 178
	if 11 < uint32(I) {
		goto h
	}
	J = int32(1) << (uint(I) % 32)
	if J&2371 == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = a5 + ah<<2 - 4
	ai = ah + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	ak = ai - 1
	if ak == aj {
		x = aj
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(c == am)&base.B2i32(al == 2) != 0 {
		x = w
		goto i
	}
	an = 0
	m.StepsLeft = b - 1
	a6 = Fn13960(m, am, al, 64)
	a = m.M
	b = m.StepsLeft
	if a6 == an {
		v = v - 4
		ai = ak
		goto G
	}
	x = an
i:
	if x == 0 {
		goto b
	}
	goto f
F:
	if J&132 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aO + L<<2 - 4
	N = L + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	P = N - 1
	if P == O {
		l = O
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(c == R)&base.B2i32(Q == 2) != 0 {
		l = k
		goto j
	}
	S = 0
	m.StepsLeft = b - 1
	aP = Fn13960(m, R, Q, 64)
	a = m.M
	b = m.StepsLeft
	if aP == S {
		j = j - 4
		N = P
		goto H
	}
	l = S
j:
	if l == 0 {
		goto b
	}
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+U<<2-4)))
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = d - 142
	if int32(1)<<(uint(W)%32)&61451 != 0 {
		goto J
	}
	X = 0
K:
	if base.B2i32(X|(base.B2i32(d == 44)|base.B2i32(d == 113)) == 0)&base.B2i32(d != 53) != 0 {
		goto d
	}
	if n == d {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto O
	}
	o = n
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa == aU {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ab = aX
S:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	q = p
	f = aY
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto T
	}
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = t
	u = a2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	m.StepsLeft = b
	return 1
d:
	goto N
J:
	X = base.B2i32(uint32(W) <= 15)
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aR == n {
		goto d
	}
	goto M
O:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+Z<<2-4)))
	o = aT
	goto P
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aV == 2 {
		ab = aa
		goto S
	}
	goto R
a:
	m.StepsLeft = b
	return 0
T:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+s<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if a0 != ab {
		q = r
		f = s
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a1 != 2 {
		q = r
		f = s
		goto k
	}
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u - 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+af<<2)))
	if a4 != 57637900 {
		ad = ae
		u = af
		goto V
	}
	goto X
p:
	ap = base.B2i32(uint32(ao) <= 10)
	goto q
r:
	aq = c - 35
	if base.B2i32(6 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&97 == 0) != 0 {
		goto g
	}
	goto s
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a8 == 2 {
		A = z
		goto e
	}
	goto v
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g<<5)+uint32(_consts[59])))
	ax = a9 & 64
	goto x
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto Z
	}
	h = B
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF != 185 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg == 2 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	i = bi
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto ac
	}
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = G
	H = bl
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	m.StepsLeft = b
	return 0
c:
	goto Y
B:
	aC = base.B2i32(uint32(aB) <= 15)
	goto C
D:
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bc == B {
		goto c
	}
	goto E
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+aE<<2-4)))
	h = be
	goto aa
ab:
	if aF != 180 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bf != 2 {
		goto m
	}
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i - 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bj+F<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if base.B2i32(aH != 185)&base.B2i32(aH != 180) != 0 {
		D = E
		i = F
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bk != 2 {
		D = E
		i = F
		goto n
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = H - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+aK<<2)))
	if bn != 57637900 {
		aI = aJ
		H = aK
		goto ae
	}
	goto ag
y:
	aM = base.B2i32(uint32(aL) <= 10)
	goto z
}
func Fn14369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aC, bd, x, y, z, A, aD, be, aE, e, aF, bf, r, aG, bg int32
	var s, B, C, aH, bh, aI, f, aJ, bi, aK, aL, bj, aM, bk, aN, D int32
	var E, bl, aO, F, G, bm, t, u, H, aP, bn, bo, bp, bq, aQ, I int32
	var J, br, aR, K, L, bs, v, w, N, aS, bt, bu, bv, bw, bx, by int32
	var bz, bA, O, P, Q, R, aT, bB, aU, g, S, T, U, V, aV, bC int32
	var aW, h, W, X, Y, Z, aX, bD, aY, i, aa, ab, ac, ad, aZ, bE int32
	var a0, j, bF, bG, bH, bI, ae, af, ag, ah, a1, bJ, a2, k, ai, aj int32
	var ak, al, a3, bK, a4, l, am, an, ao, ap, a5, bL, a6, n, bM, bN int32
	var aq, ar, as, at, a7, bO, a8, o, bP, bQ, bR, bS, c, au, av, aw int32
	var ax, a9, bT, ba, p, ay, az, aA, aB, bb, bU, bc, q int32
	d = 0
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if aC != bd {
		c = d
		goto a
	}
	switch aC - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 7:
		goto o
	case 4:
		goto p
	case 5, 11, 16:
		goto u
	case 6:
		goto v
	case 8, 10, 12:
		goto w
	default:
		c = d
	case 13:
		goto x
	case 17:
		goto y
	}
a:
	m.StepsLeft = a
	return c
p:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ay == az {
		goto z
	}
	if ay == 0 {
		goto A
	}
	if az == 0 {
		goto B
	}
	aA = ay
	aB = az
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if bb != bU {
		goto D
	}
	bc = 1
	if bb != 0 {
		aA = aA + bc
		aB = aB + bc
		goto C
	}
	q = 1
c:
	m.StepsLeft = a
	return base.B2i32(q != 0)
o:
	au = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if au == av {
		goto E
	}
	if au == 0 {
		goto F
	}
	if av == 0 {
		goto G
	}
	aw = au
	ax = av
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if a9 != bT {
		goto I
	}
	ba = 1
	if a9 != 0 {
		aw = aw + ba
		ax = ax + ba
		goto H
	}
	p = 1
d:
	m.StepsLeft = a
	return base.B2i32(p != 0)
q:
	m.StepsLeft = a
	return 0
w:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	bR = Fn14400(m, bP, bQ, l2)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	c = bR
	goto a
y:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aq == ar {
		goto J
	}
	if aq == 0 {
		goto K
	}
	if ar == 0 {
		goto L
	}
	as = aq
	at = ar
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if a7 != bO {
		goto N
	}
	a8 = 1
	if a7 != 0 {
		as = as + a8
		at = at + a8
		goto M
	}
	o = 1
e:
	if o == 0 {
		c = d
		goto a
	}
	goto p
u:
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	bI = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if bH != bI {
		c = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ae == af {
		goto O
	}
	if ae == 0 {
		goto P
	}
	if af == 0 {
		goto Q
	}
	ag = ae
	ah = af
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a1 != bJ {
		goto S
	}
	a2 = 1
	if a1 != 0 {
		ag = ag + a2
		ah = ah + a2
		goto R
	}
	k = 1
f:
	if k == 0 {
		c = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if ai == aj {
		goto T
	}
	if ai == 0 {
		goto U
	}
	if aj == 0 {
		goto V
	}
	ak = ai
	al = aj
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if a3 != bK {
		goto X
	}
	a4 = 1
	if a3 != 0 {
		ak = ak + a4
		al = al + a4
		goto W
	}
	l = 1
g:
	if l == 0 {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	an = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if am == an {
		goto Y
	}
	if am == 0 {
		goto Z
	}
	if an == 0 {
		goto aa
	}
	ao = am
	ap = an
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if a5 != bL {
		goto ac
	}
	a6 = 1
	if a5 != 0 {
		ao = ao + a6
		ap = ap + a6
		goto ab
	}
	n = 1
h:
	if n == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	bM = Fn14401(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	m.StepsLeft = a
	return bM
t:
	m.StepsLeft = a - 1
	bF = Fn14392(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	m.StepsLeft = a
	return bF
v:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aa == ab {
		goto ad
	}
	if aa == 0 {
		goto ae
	}
	if ab == 0 {
		goto af
	}
	ac = aa
	ad = ab
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if aZ != bE {
		goto ah
	}
	a0 = 1
	if aZ != 0 {
		ac = ac + a0
		ad = ad + a0
		goto ag
	}
	j = 1
i:
	if j == 0 {
		c = d
		goto a
	}
	goto o
x:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if O == P {
		goto ai
	}
	if O == 0 {
		goto aj
	}
	if P == 0 {
		goto ak
	}
	Q = O
	R = P
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aT != bB {
		goto am
	}
	aU = 1
	if aT != 0 {
		Q = Q + aU
		R = R + aU
		goto al
	}
	g = 1
j:
	if g == 0 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if S == T {
		goto an
	}
	if S == 0 {
		goto ao
	}
	if T == 0 {
		goto ap
	}
	U = S
	V = T
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if aV != bC {
		goto ar
	}
	aW = 1
	if aV != 0 {
		U = U + aW
		V = V + aW
		goto aq
	}
	h = 1
k:
	if h == 0 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if W == X {
		goto as
	}
	if W == 0 {
		goto at
	}
	if X == 0 {
		goto au
	}
	Y = W
	Z = X
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aX != bD {
		goto aw
	}
	aY = 1
	if aX != 0 {
		Y = Y + aY
		Z = Z + aY
		goto av
	}
	i = 1
l:
	m.StepsLeft = a
	return base.B2i32(i != 0)
s:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == y {
		goto ax
	}
	if x == 0 {
		goto ay
	}
	if y == 0 {
		goto az
	}
	z = x
	A = y
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aD != be {
		goto aB
	}
	aE = 1
	if aD != 0 {
		z = z + aE
		A = A + aE
		goto aA
	}
	e = 1
m:
	if e == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aF != 0 {
		goto aC
	}
	r = 0
aD:
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if aG != 0 {
		goto aE
	}
	s = 0
aF:
	if r == s {
		goto aG
	}
	if r == 0 {
		goto aH
	}
	if s == 0 {
		goto aI
	}
	B = r
	C = s
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aH != bh {
		goto aK
	}
	aI = 1
	if aH != 0 {
		B = B + aI
		C = C + aI
		goto aJ
	}
	f = 1
n:
	if f == 0 {
		c = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aJ != 0 {
		goto aL
	}
	aK = 0
aM:
	aL = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if aL != 0 {
		goto aN
	}
	aM = 0
aO:
	m.StepsLeft = a - 1
	bk = Fn5079(m, aK, aM)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(bk != 0) == 0 {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	D = aN
	E = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto aQ
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	F = aO
	G = 0
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto aS
	}
	if E != G {
		c = d
		goto a
	}
	t = aN
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto aU
	}
	if l2 != 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	I = aQ
	J = 0
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto aW
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	K = aR
	L = 0
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K != 0 {
		goto aY
	}
	if J != L {
		c = d
		goto a
	}
	v = aQ
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto r
	}
	w = aR
	N = 0
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 0
	if base.B2i32(w == aS)|N&1 == aS {
		goto a1
	}
	if N&1 == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(b, uint32(v)))
	v = bw
	goto aZ
ax:
	e = 1
	goto m
ay:
	e = 0
	goto m
az:
	e = 0
	goto m
aB:
	e = 0
	goto m
aC:
	bf = *(*int32)(unsafe.Add(b, uint32(aF)+12))
	r = bf
	goto aD
aE:
	bg = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	s = bg
	goto aF
aG:
	f = 1
	goto n
aH:
	f = 0
	goto n
aI:
	f = 0
	goto n
aK:
	f = 0
	goto n
aL:
	bi = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = bi
	goto aM
aN:
	bj = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	aM = bj
	goto aO
aQ:
	bl = *(*int32)(unsafe.Add(b, uint32(D)+24))
	D = bl
	E = E + 1
	goto aP
aS:
	bm = *(*int32)(unsafe.Add(b, uint32(F)+24))
	F = bm
	G = G + 1
	goto aR
aU:
	u = aO
	H = 0
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 0
	if base.B2i32(u == aP)|H&1 == aP {
		goto a3
	}
	if H&1 == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(t)+24))
	t = bq
	goto aT
a3:
	m.StepsLeft = a - 1
	bn = Fn14369(m, t, u, l2)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		bp = *(*int32)(unsafe.Add(b, uint32(u)+24))
		u = bp
		H = bn
		goto a2
	}
b:
	m.StepsLeft = a
	return 0
r:
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	bz = Fn14400(m, bx, by, l2)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = a
	return bz
aW:
	br = *(*int32)(unsafe.Add(b, uint32(I)))
	I = br
	J = J + 1
	goto aV
aY:
	bs = *(*int32)(unsafe.Add(b, uint32(K)))
	K = bs
	L = L + 1
	goto aX
a1:
	m.StepsLeft = a - 1
	bt = Fn14369(m, v, w, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(b, uint32(w)))
	w = bv
	N = bt
	goto a0
ai:
	g = 1
	goto j
aj:
	g = 0
	goto j
ak:
	g = 0
	goto j
am:
	g = 0
	goto j
an:
	h = 1
	goto k
ao:
	h = 0
	goto k
ap:
	h = 0
	goto k
ar:
	h = 0
	goto k
as:
	i = 1
	goto l
at:
	i = 0
	goto l
au:
	i = 0
	goto l
aw:
	i = 0
	goto l
ad:
	j = 1
	goto i
ae:
	j = 0
	goto i
af:
	j = 0
	goto i
ah:
	j = 0
	goto i
O:
	k = 1
	goto f
P:
	k = 0
	goto f
Q:
	k = 0
	goto f
S:
	k = 0
	goto f
T:
	l = 1
	goto g
U:
	l = 0
	goto g
V:
	l = 0
	goto g
X:
	l = 0
	goto g
Y:
	n = 1
	goto h
Z:
	n = 0
	goto h
aa:
	n = 0
	goto h
ac:
	n = 0
	goto h
J:
	o = 1
	goto e
K:
	o = 0
	goto e
L:
	o = 0
	goto e
N:
	o = 0
	goto e
E:
	p = 1
	goto d
F:
	p = 0
	goto d
G:
	p = 0
	goto d
I:
	p = 0
	goto d
z:
	q = 1
	goto c
A:
	q = 0
	goto c
B:
	q = 0
	goto c
D:
	q = 0
	goto c
}
func Fn14400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, c, n, f, g, o, h, i, d, l, p, q, r, s, j int32
	k = 0
	e = l0
	c = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	f = l1
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto e
	}
	if c != g {
		j = k
		goto a
	}
	h = l0
	i = l1
	d = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.B2i32(d == 0)
	if d == 0 {
		j = l
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn14369(m, h, i, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if p == 0 {
		j = l
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+24))
	s = *(*int32)(unsafe.Add(b, uint32(h)+24))
	h = s
	i = r
	d = d - 1
	goto f
a:
	m.StepsLeft = a
	return j
c:
	n = *(*int32)(unsafe.Add(b, uint32(e)+24))
	e = n
	c = c + 1
	goto b
e:
	o = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = o
	g = g + 1
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn14893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, L, e, h, n, N, O, P, Q, y, R, S, T, U, V, z int32
	var o, d, W, X, c, A, Y, Z, aa, ab, B, C, ac, ad, p, q int32
	var ae, D, r, E, i, j, af, F, ag, ah, G, s, H, t, f, ai int32
	var aj, ak, al, k, l, u, am, an, ao, ap, I, aq, ar, as, at, g int32
	var au, av, aw, ax, J, ay, az, v, w, K, aA, aB, aC, aD, aE, aF int32
	_, _ = ac, aD
	x = 0
	L = m.G0
	e = L - 32
	m.G0 = e
	if l1 == x {
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = x
	o = U
	d = V
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W&4 != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = X
	A = d + 24
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y == 0 {
		goto c
	}
	if c == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto p
	}
	p = C
q:
	q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q+(ae|p)<<2)))
	if D == -1 {
		goto d
	}
	r = D + q
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E == c {
		t = r
		goto e
	}
	i = r
	j = E
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(af != p) != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != ag {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn24540(m, j+16, c+16, F)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		t = i
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == -1 {
		goto d
	}
	s = G + q
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H != c {
		i = s
		j = H
		goto r
	}
	t = s
e:
	f = t
s:
	if f == 0 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 10 {
		goto u
	}
	k = f
v:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u&255 == 7 {
		goto w
	}
	if u&65280 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	I = u
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aq - 4 {
	case 0:
		goto A
	default:
	case 3:
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = as
B:
	if base.B2i32(g == 1024)|base.B2i32(uint32(g-512) < 12)|base.B2i32(uint32(g-256) < 22) == 0 {
		goto C
	}
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch av - 4 {
	case 0:
		goto D
	default:
	case 3:
		goto g
	}
	J = 0
	m.StepsLeft = b - 1
	ay = Fn4713(m, d, J)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = J
	w = ay
i:
	K = e + 16
	m.StepsLeft = b - 1
	Fn14889(m, K, -1, v, w, 33554432, 2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	if aB != 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	aD = Fn4590(m, aC, c, K)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	z = c
	o = o - 1
	d = A
	goto k
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&255 == 7 {
		goto F
	}
	if n&65280 != 0 {
		goto G
	}
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	y = n
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y
	m.StepsLeft = b - 1
	Fn14889(m, l3, -1, 0, l2, 16777216, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
F:
	m.StepsLeft = b - 1
	N = Fn4586(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = N
		y = 775
		goto I
	}
a:
	m.StepsLeft = b
	return
G:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto H
E:
	m.StepsLeft = b - 1
	Fn4700(m, e+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	c = z
	A = d + 16
	goto m
n:
	m.StepsLeft = b - 1
	Fn697(m, 2, 8466735, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8466621, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	ac = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = ad
	goto q
d:
	f = 0
	goto s
t:
	if l4 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn741(m, l3, c+16, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
u:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	k = al + 8
	goto v
w:
	m.StepsLeft = b - 1
	am = Fn4586(m, l)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	I = 775
	goto z
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	goto y
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0
	w = ax
	goto i
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	w = 0
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ar
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8800776, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn15600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, j, ab, w, ac, x, y, z, k, ad, ae, A, af, ag, h int32
	var B, c, d, C, D, ah, ai, aj, E, F, G, ak, H, I, J, K int32
	var l, n, o, i, al, am, an, L, ao, p, q, N, O, ap, P, Q int32
	var R, S, r, s, t, e, aq, ar, as, T, u, v, U, V, at, W int32
	var f, X, Y, Z int32
	aa = m.G0
	g = aa - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = ac
e:
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	k = j + 1
	if uint32(k) <= uint32(z) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	A = Fn14966(m, l1, 4, z, k, ae, g+12)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	h = A
i:
	if j != 0 {
		goto j
	}
	Y = h
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = h
l:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
d:
	x = w
	goto e
h:
	Z = 0
	goto l
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = ad
	goto i
g:
	m.StepsLeft = b
	return 0
j:
	if y == 15 {
		goto m
	}
	B = 5
n:
	c = h
	d = ab + 10
	C = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+7))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+3))
	F = 16711935
	G = base.I32_rotr(E&F, int32(8)) | base.I32_rotr(E, int32(24))&F
	if G == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = ak + G
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = 16711935
	K = base.I32_rotr(I&J, int32(8)) | base.I32_rotr(I, int32(24))&J
	if K == 0 {
		goto b
	}
	l = K
	n = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(l+n) >> 1)
	i = H + o<<2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	L = al<<8 | am<<16 | an
	if uint32(l2) < uint32(L) {
		goto q
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if uint32(l2) <= uint32(L+ao) {
		goto c
	}
	p = l
	q = o + 1
r:
	if uint32(q) < uint32(p) {
		l = p
		n = q
		goto p
	}
b:
	N = 16711935
	O = base.I32_rotr(D, int32(24))&N | base.I32_rotr(D&N, int32(8))
	if O == 0 {
		f = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = ap + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	if S == 0 {
		f = c
		goto a
	}
	r = S
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(r+s) >> 1)
	e = P + t*B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	T = aq<<8 | ar<<16 | as
	if uint32(l2) < uint32(T) {
		goto t
	}
	if uint32(l2) <= uint32(T) {
		goto u
	}
	u = r
	v = t + 1
v:
	if uint32(v) < uint32(u) {
		r = u
		s = v
		goto s
	}
	f = c
a:
	X = C - 1
	if X != 0 {
		c = f
		d = d + 11
		C = X
		goto o
	}
	Y = f
	goto k
m:
	B = 6
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai<<8 | ah<<16 | aj
	f = c + 4
	goto a
q:
	p = o
	q = n
	goto r
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if y == 15 {
		goto w
	}
	W = V<<8 | U
x:
	if W == 0 {
		f = c
		goto a
	}
	goto c
t:
	u = t
	v = s
	goto v
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	W = at | (U<<8 | V<<16)
	goto x
}
func Fn15726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ak, r, A, s, al, i, am, f, an, e, t, u, B, v, C, D int32
	var E, w, F, d, G, H, I, x, J, b, K, g, L, N, ao, y int32
	var O, j, P, k, l, n, ap, Q, R, S, T, U, z, V, W, X int32
	var Y, o, p, aq, Z, aa, ab, ac, q, ar, ad, ae, af, ag, ah, h int32
	var ai, aj, as, at int64
	_, _, _, _ = ao, ap, aq, ar
	if base.B2i32(l4 < l5)|base.B2i32(l6 < l2) != 0 {
		goto b
	}
	if l4 <= l6 {
		goto c
	}
	r = l6
d:
	if l5 <= l2 {
		goto e
	}
	s = l5
f:
	if l2 == s {
		goto g
	}
	i = s
h:
	if r < i {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(uint32(r-i) >> (uint(an) % 32))
	t = e + 1
	if uint32(am) <= uint32(f+t<<2) {
		goto i
	}
	if l1 == l3 {
		goto j
	}
	x = l3 - l1
	ai = base.I64_extend_i32_s(x)
	J = i - l2
	b = l4 - l2
	aj = base.I64_extend_i32_s(b)
	as = base.I64_div_s(ai*base.I64_extend_i32_s(J), aj)
	K = base.I32_wrap_i64(as)
	g = l1 + K
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	L = f + 4
	if e == 0 {
		goto k
	}
	N = x*J - K*b
	ao = base.B2i32(l3 < g)
	if l3 < g {
		goto l
	}
	y = N
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = base.I64_div_s(base.I64_extend_i32_s(O)*ai, aj)
	j = base.I32_wrap_i64(at)
	P = x*O - b*j
	if l3 < g {
		goto n
	}
	k = P
o:
	if l3 < g {
		goto p
	}
	l = 1
q:
	if e&1 == 0 {
		goto r
	}
	n = y + k
	ap = base.B2i32(n < b)
	if n < b {
		goto s
	}
	Q = l
t:
	R = g + j + Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	if n < b {
		goto u
	}
	S = b
v:
	T = R
	U = n - S
	z = f + 8
	V = e - 1
w:
	if e == 1 {
		h = z
		goto a
	}
	W = T
	X = U
	Y = V
	o = z
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = X + k
	aq = base.B2i32(p < b)
	if p < b {
		goto y
	}
	Z = l
z:
	aa = W + j + Z
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	ab = 0
	if p < b {
		goto A
	}
	ac = b
B:
	q = p - ac + k
	ar = base.B2i32(q < b)
	if q < b {
		goto C
	}
	ad = l
D:
	ae = aa + j + ad
	*(*int32)(unsafe.Add(a, uint32(o+4))) = ae
	if q < b {
		goto E
	}
	af = b
F:
	ag = o + 8
	ah = Y - 2
	if ah != 0 {
		W = ae
		X = q - af
		Y = ah
		o = ag
		goto x
	}
	h = ag
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
b:
	m.StepsLeft = c
	return 0
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = l4 & (0 - ak)
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = (l2 + A - 1) & (0 - A)
	goto f
g:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = al + l2
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	m.StepsLeft = c
	return 1
j:
	u = t & 7
	if u != 0 {
		goto G
	}
	E = t
	w = f
H:
	if uint32(e) < 7 {
		h = w
		goto a
	}
	F = E
	d = w
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l3
	G = 8
	*(*int32)(unsafe.Add(a, uint32(d+G))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l3
	H = d + 32
	I = F - G
	if I != 0 {
		F = I
		d = H
		goto I
	}
	h = H
	goto a
G:
	B = u
	v = f
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	C = v + 4
	D = B - 1
	if D != 0 {
		B = D
		v = C
		goto J
	}
	E = e - u + 1
	w = C
	goto H
k:
	h = L
	goto a
l:
	y = 0 - N
	goto m
n:
	k = 0 - P
	goto o
p:
	l = -1
	goto q
r:
	T = g
	U = y
	z = L
	V = e
	goto w
s:
	Q = 0
	goto t
u:
	S = 0
	goto v
y:
	Z = 0
	goto z
A:
	ac = ab
	goto B
C:
	ad = ab
	goto D
E:
	af = 0
	goto F
}
func Fn16151(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, W, s, e, c, d, ah, ai, t, aj, u, v, w, X, Y, ak int32
	var Z, x, y, z, al, f, A, aa, g, B, ab, C, D, h, E, ac int32
	var am, i, F, G, H, I, J, K, an, j, ao, k, ap, l, L, ad int32
	var n, N, o, O, P, Q, R, S, p, aq, q, ar, r, T, ae, af int32
	var as, U, at, ag int32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if V == 0 {
	} else {
		W = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		if base.B2i32(W<<(uint(s)%32) <= V)|base.B2i32(base.I32_popcnt(s) != W) != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
			c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			d = e + c
			ah = *(*int32)(unsafe.Add(a, uint32(l1)))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
			t = (0 - ah*ai) & 7
			switch base.I32_ctz(s) {
			case 0:
				if c == 0 {
				} else {
					as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if int32(uint32(as)>>(uint(t)%32)) != 0 {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
					} else {
					}
					if c < 2 {
					} else {
						U = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
							if at != 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
							} else {
							}
							ag = U - 1
							if uint32(e) < uint32(ag) {
								U = ag
								continue
							}
							break
							break
						}
					}
				}
			case 1:
				if c == 0 {
				} else {
					am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					i = int32(uint32(am) >> (uint(t) % 32))
					F = int32(uint32(i) >> 6)
					G = 3
					H = int32(uint32(i)>>4) & G
					I = int32(uint32(i)>>2) & G
					J = i & G
					K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					an = base.B2i32(K < J)
					if K < J {
						j = J
					} else {
						j = K
					}
					ao = base.B2i32(uint32(j) < uint32(I))
					if uint32(j) < uint32(I) {
						k = I
					} else {
						k = j
					}
					ap = base.B2i32(uint32(k) < uint32(H))
					if uint32(k) < uint32(H) {
						l = H
					} else {
						l = k
					}
					if uint32(l) < uint32(F) {
						L = F
					} else {
						L = l
					}
					ad = 0
					if base.B2i32(ap|(ao|an) == ad)&base.B2i32(uint32(F) <= uint32(l)) == ad {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = L
					} else {
					}
					if c < 2 {
					} else {
						n = L
						N = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
							O = int32(uint32(o) >> 6)
							P = 3
							Q = int32(uint32(o)>>4) & P
							R = int32(uint32(o)>>2) & P
							S = o & P
							if n < S {
								p = S
							} else {
								p = n
							}
							aq = base.B2i32(uint32(p) < uint32(R))
							if uint32(p) < uint32(R) {
								q = R
							} else {
								q = p
							}
							ar = base.B2i32(uint32(q) < uint32(Q))
							if uint32(q) < uint32(Q) {
								r = Q
							} else {
								r = q
							}
							if uint32(r) < uint32(O) {
								T = O
							} else {
								T = r
							}
							ae = 0
							if base.B2i32(ar|(base.B2i32(uint32(n) < uint32(S))|aq) == ae)&base.B2i32(uint32(O) <= uint32(r)) == ae {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = T
							} else {
							}
							af = N - 1
							if uint32(e) < uint32(af) {
								n = T
								N = af
								continue
							}
							break
							break
						}
					}
				}
			case 2:
				if c == 0 {
				} else {
					ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					Z = int32(uint32(ak) >> (uint(t) % 32))
					x = int32(uint32(Z) >> 4)
					y = Z & 15
					z = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					al = base.B2i32(z < y)
					if z < y {
						f = y
					} else {
						f = z
					}
					if uint32(f) < uint32(x) {
						A = x
					} else {
						A = f
					}
					aa = 0
					if base.B2i32(al == aa)&base.B2i32(uint32(x) <= uint32(f)) == aa {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = A
					} else {
					}
					if c < 2 {
					} else {
						g = A
						B = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
							C = int32(uint32(ab) >> 4)
							D = ab & 15
							if g < D {
								h = D
							} else {
								h = g
							}
							if uint32(h) < uint32(C) {
								E = C
							} else {
								E = h
							}
							if base.B2i32(uint32(C) <= uint32(h))&base.B2i32(uint32(D) <= uint32(g)) == 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = E
							} else {
							}
							ac = B - 1
							if uint32(e) < uint32(ac) {
								g = E
								B = ac
								continue
							}
							break
							break
						}
					}
				}
			case 3:
				if c == 0 {
				} else {
					aj = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					u = d
					v = aj
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						if v < w {
							*(*int32)(unsafe.Add(a, uint32(l0)+428)) = w
							X = w
						} else {
							X = v
						}
						Y = u - 1
						if uint32(e) < uint32(Y) {
							u = Y
							v = X
							continue
						}
						break
						break
					}
				}
			default:
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn16204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, F, t, u, G, v, H, I, w, J, K, L, d, N, e int32
	var j, O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p int32
	var Y, Z, q, aa, ab, r, x, i, y, z, A, B, C, s, f, ac int32
	var ad, ae, af, ag, ah, ai, aj, g, h, ak, al, am, D int32
	E = m.G0
	b = E - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	w = 0
	m.StepsLeft = c - 1
	J = Fn16176(m, l0, w, w)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	D = 0
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return D
d:
	m.StepsLeft = c - 1
	Fn16169(m, l0, b, 24)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto h
	}
	v = base.B2i32(t&2048 == 0)
i:
	if v == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	I = Fn2140(m, H, b, 24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
j:
	goto e
a:
	m.StepsLeft = c
	return 0
h:
	v = base.B2i32(t&u != u)
	goto i
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	e = 9
	j = L<<(uint(d)%32) | N<<(uint(e)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	k = O<<(uint(d)%32) | P<<(uint(e)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = Q<<(uint(d)%32) | R<<(uint(e)%32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = S<<(uint(d)%32) | T<<(uint(e)%32)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	o = U<<(uint(d)%32) | V<<(uint(e)%32)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	p = W<<(uint(d)%32) | X<<(uint(e)%32)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = Y<<(uint(d)%32) | Z<<(uint(e)%32)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	r = aa<<(uint(d)%32) | ab<<(uint(e)%32)
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = 16711935
	y = 8
	z = 24
	A = base.I32_rotr(x&i, y) | base.I32_rotr(x, z)&i
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = base.I32_rotr(B&i, y) | base.I32_rotr(B, z)&i
	s = 0
	if base.B2i32(l0 == s)|base.B2i32(l1 == s) == s {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = l
	D = 3
	goto g
k:
	f = 1
	ac = int32(uint32(r) >> (uint(f) % 32))
	ad = int32(uint32(q) >> (uint(f) % 32))
	ae = int32(uint32(p) >> (uint(f) % 32))
	af = int32(uint32(o) >> (uint(f) % 32))
	ag = int32(uint32(n) >> (uint(f) % 32))
	ah = int32(uint32(l) >> (uint(f) % 32))
	if uint32(j-131072) < 4294836223 {
		goto c
	}
	ai = int32(uint32(j) >> 1)
	if uint32(k-131072) < 4294836223 {
		goto c
	}
	aj = int32(uint32(k) >> 1)
	g = 131072
	h = -131073
	if base.B2i32(uint32(l-g) < uint32(h))|base.B2i32(uint32(n-g) < uint32(h))|base.B2i32(uint32(o-g) < uint32(h))|base.B2i32(uint32(p-g) < uint32(h))|base.B2i32(uint32(q-g) < uint32(h))|base.B2i32(uint32(r-g) < uint32(h)) == 0 {
		goto m
	}
c:
	m.StepsLeft = c - 1
	Fn16132(m, l0, 8716795)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	goto l
m:
	if !(A|C < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = C
		*(*int32)(unsafe.Add(a, uint32(l1)+80)) = A
		*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(aj)
		*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(ai)
		*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(ac)
		*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(ad)
		*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(ae)
		*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(af)
		*(*uint16)(unsafe.Add(a, uint32(l1)+66)) = uint16(ag)
		*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(ah)
		am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am | 524288
		goto b
	}
	m.StepsLeft = c - 1
	Fn16132(m, l0, 8451691)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var S, b, T, U, w, z, j, k, A, e, f, B, x, C, g, D int32
	var y, E, d int32
	var l, V, W int64
	var F, G, X, H, Y, I, Z, aa, ab, ac, J, K, n, o, p, q float64
	var r, L, s, N, O, P, h, i, t, u, Q, v, R float64
	S = m.G0
	b = S - 80
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = F
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = base.F64_convert_i32_s(U)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = G
	w = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		z = w + 16
		if z == 80 {
			break
		}
		j = b + 16 + w
		V = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
		W = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(b))) = W
		X = *(*float64)(unsafe.Add(a, uint32(l1)+32))
		H = *(*float64)(unsafe.Add(a, uint32(b)))
		Y = *(*float64)(unsafe.Add(a, uint32(l1)))
		I = *(*float64)(unsafe.Add(a, uint32(b)+8))
		Z = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(X, base.F64_add(base.F64_mul(H, Y), base.F64_mul(I, Z)))
		aa = *(*float64)(unsafe.Add(a, uint32(l1)+40))
		ab = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		ac = *(*float64)(unsafe.Add(a, uint32(l1)+24))
		*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(aa, base.F64_add(base.F64_mul(H, ab), base.F64_mul(I, ac)))
		w = z
		continue
		break
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+16))
	K = *(*float64)(unsafe.Add(a, uint32(b)+24))
	k = 0
	n = J
	o = J
	p = K
	q = K
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if k != 48 {
			A = b + 16 + k
			r = *(*float64)(unsafe.Add(a, uint32(A+24)))
			if base.F64_lt(q, r) != 0 {
				L = r
			} else {
				L = q
			}
			s = *(*float64)(unsafe.Add(a, uint32(A+16)))
			if base.F64_lt(n, s) != 0 {
				N = s
			} else {
				N = n
			}
			if base.F64_gt(p, r) != 0 {
				O = r
			} else {
				O = p
			}
			if base.F64_gt(o, s) != 0 {
				P = s
			} else {
				P = o
			}
			k = k + 16
			n = N
			o = P
			p = O
			q = L
			continue
		}
		break
		break
	}
	e = 0
	h = base.F64_floor(o)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		d = e
	} else {
		i = base.F64_floor(p)
		if 9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
			d = e
		} else {
			t = base.F64_sub(base.F64_ceil(n), h)
			if 9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
				d = e
			} else {
				u = base.F64_sub(base.F64_ceil(q), i)
				Q = float64(-2.147483648e+09)
				v = float64(2.147483647e+09)
				R = float64(0)
				if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(u)&9223372036854775807))|base.F64_lt(h, Q)|(base.F64_lt(i, Q)|base.F64_gt(h, v))|(base.F64_lt(t, R)|base.F64_gt(i, v)|(base.F64_lt(u, R)|base.F64_gt(t, v)))|base.F64_gt(u, v) != 0 {
					d = e
				} else {
					f = base.I32_trunc_sat_f64_s(h)
					B = 0
					x = base.I32_trunc_sat_f64_s(t)
					C = 2147483647
					if base.B2i32(f < B)&base.B2i32(f+C < x)|base.B2i32(f^C < x)&base.B2i32(B < f) != 0 {
						d = e
					} else {
						g = base.I32_trunc_sat_f64_s(i)
						D = 0
						y = base.I32_trunc_sat_f64_s(u)
						E = 2147483647
						if base.B2i32(g < D)&base.B2i32(g+E < y)|base.B2i32(g^E < y)&base.B2i32(D < g) != 0 {
							d = e
						} else {
							*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
							*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
							*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
							*(*int32)(unsafe.Add(a, uint32(l2))) = f
							d = 1
						}
					}
				}
			}
		}
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn16691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, g, a9, K, ba, N, O, G, bb, c6, c7, bc, c8, c9, bd, be int32
	var da, bf, bg, ar, db, bh, P, bi, bj, Q, bk, dc, t, u, v, w int32
	var R, bl, bm, bn, as, bo, at, bp, bq, br, au, c, av, r, aw, d int32
	var ax, s, ay, az, L, x, aA, H, aB, h, aC, i, aD, j, aE, S int32
	var y, bs, bt, bu, bv, T, bw, bx, by, aF, dd, bz, aG, U, aH, V int32
	var aI, I, aJ, W, aK, bA, aL, bB, aM, X, bC, aN, Y, Z, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, aa, z, bN, bO, bP, bQ, ab, bR int32
	var bS, bT, aO, de, bU, aP, ac, aQ, ad, aR, J, aS, ae, aT, bV, aU int32
	var bW, aV, af, bX, aW, aX, ag, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, aY, e, f, A, B, C, D, k, cd, ah int32
	var df, ce, ai, aj, dg, cf, aZ, dh, cg, ch, ci, cj, ak, ck, cl, cm int32
	var cn, co, cp, l, cq, al, di, cr, am, an, dj, cs, a0, dk, ct, cu int32
	var cv, cw, a1, cx, cy, cz, cA, cB, cC, cD, n, o, p, q, ao, a2 int32
	var cE, cF, cG, cH, a3, cI, cJ, cK, cL, cM, a4, cN, cO, a5, cP, ap int32
	var cQ, cR, aq, cS, E, cT, F, dl, a6, dm, cU, dn, cV, do, cW, dp int32
	var cX, dq, cY, dr, cZ, c0, c1, c2, a7, a8, ds, dt, du, dv, dw, dx int32
	var dy, dz, c3, dA, dB, dC, dD, c4 int32
	_, _, _, _, _, _, _, _ = df, dg, di, dj, dt, dv, dx, dz
	c5 = m.G0
	g = c5 - 16
	m.G0 = g
	a9 = 1
	K = l0 - a9
	ba = K << 2
	N = *(*int32)(unsafe.Add(a, uint32(l2+ba)))
	O = *(*int32)(unsafe.Add(a, uint32(l1+ba)))
	G = N | O
	if l3+a9 == l0 {
		goto j
	}
	if G < 0 {
		goto k
	}
	bd = l0 << 2
	be = bd - 12
	da = *(*int32)(unsafe.Add(a, uint32(l2+be)))
	if uint32(G) < 256 {
		goto l
	}
	bf = 9
m:
	if uint32(G) < 16777216 {
		goto n
	}
	bg = 25
o:
	if uint32(G) < 65536 {
		goto p
	}
	ar = bg
q:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(ar)%32)))+uint32(_consts[60]))))
	bh = ar + db
	P = bh - 1
	bi = bd - 8
	bj = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	Q = 33 - bh
	bk = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+be)))
	t = int32(int64(int32(uint32(da)>>(uint(P)%32))) | int64(bj<<(uint(Q)%32)))
	u = int32(int64(O<<(uint(Q)%32)) | int64(int32(uint32(bk)>>(uint(P)%32))))
	v = int32(int64(N<<(uint(Q)%32)) | int64(int32(uint32(bj)>>(uint(P)%32))))
	w = int32(int64(bk<<(uint(Q)%32)) | int64(int32(uint32(dc)>>(uint(P)%32))))
c:
	R = 0
	bl = 2
	if base.B2i32(uint32(u) < uint32(bl))|base.B2i32(uint32(v) < uint32(bl)) != 0 {
		ao = R
		goto b
	}
	if (base.B2i32(u != v)|base.B2i32(uint32(w) <= uint32(t)))&base.B2i32(uint32(u) <= uint32(v)) == 0 {
		goto r
	}
	bn = v - u - base.B2i32(uint32(t) < uint32(w))
	if uint32(bn) < 2 {
		ao = R
		goto b
	}
	as = u
	bo = w
	at = bn
	bp = t - w
	bq = 1
	br = 0
s:
	au = 1
	av = as
	aw = bo
	ax = at
	ay = bp
	L = base.B2i32(uint32(as) < uint32(at))
	aA = au
	aB = au
	aC = bq
	aD = br
	aE = au
	c = av
	r = aw
	d = ax
	s = ay
	az = L
	x = aA
	H = aB
	h = aC
	i = aD
	j = aE
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto t
	}
	if c == d {
		goto u
	}
	if uint32(d) <= 65535 {
		goto v
	}
	z = d - c - base.B2i32(uint32(s) < uint32(r))
	if uint32(z) < 2 {
		goto w
	}
	bN = s - r
	if uint32(z) <= uint32(c) {
		goto x
	}
	bO = 1
	if uint32(z) < 256 {
		goto y
	}
	bP = 9
z:
	if uint32(z) < 16777216 {
		goto A
	}
	bQ = 25
B:
	if uint32(z) < 65536 {
		goto C
	}
	ab = bQ
D:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(ab)%32)))+uint32(_consts[60]))))
	if uint32(c) < 256 {
		goto E
	}
	bS = 9
F:
	if uint32(c) < 16777216 {
		goto G
	}
	bT = 25
H:
	if uint32(c) < 65536 {
		goto I
	}
	aO = bT
J:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(aO)%32)))+uint32(_consts[60]))))
	bU = aO + de
	aP = ab + bR - bU
	aQ = z
	aR = bN
	aS = int32(int64(int32(uint32(int32(uint32(r)>>(uint(bO)%32)))>>(uint(31-aP)%32))) + int64(c<<(uint(aP)%32)))
	aT = r << (uint(aP) % 32)
	aU = 0
	aV = ab ^ -1 + bU - bR
	ac = aQ
	ad = aR
	J = aS
	ae = aT
	bV = aU
	bW = aV
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == J {
		goto L
	}
	af = base.B2i32(uint32(J) < uint32(ac))
M:
	if af != 0 {
		goto N
	}
	bX = 0
O:
	if af != 0 {
		goto P
	}
	aW = 0
Q:
	aX = ac - bX - base.B2i32(uint32(ad) < uint32(aW))
	ag = 1
	bY = ad - aW
	bZ = bV<<(uint(ag)%32) | af
	b0 = bW + ag
	if b0 != 0 {
		aQ = aX
		aR = bY
		aS = int32(uint32(J) >> (uint(ag) % 32))
		aT = J<<31 | int32(uint32(ae)>>(uint(ag)%32))
		aU = bZ
		aV = b0
		ac = aQ
		ad = aR
		J = aS
		ae = aT
		bV = aU
		bW = aV
		goto K
	}
	b1 = base.B2i32(1 < uint32(aX))
	b2 = bZ + b1
	b3 = b2*j + h
	b4 = b2*i + H
	if b1 == 0 {
		n = b4
		o = b3
		p = i
		q = j
		goto a
	}
	b5 = aX
	b6 = bY
	b7 = b4
	b8 = b3
R:
	ax = b5
	ay = b6
	L = 0
	aA = b7
	aC = b8
	d = ax
	s = ay
	az = L
	x = aA
	h = aC
	goto d
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return c4
f:
	m.StepsLeft = b - 1
	dC = Fn16690(m, l1, l2, l0, l3, 10353, l4, l5)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto S
	}
	c4 = dC
	goto e
j:
	if uint32(G) < 4 {
		goto f
	}
	bb = l0<<2 - 8
	c6 = *(*int32)(unsafe.Add(a, uint32(l2+bb)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+bb)))
	t = c6
	u = O
	v = N
	w = c7
	goto c
k:
	bc = l0<<2 - 8
	c8 = *(*int32)(unsafe.Add(a, uint32(l2+bc)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1+bc)))
	t = c8
	u = O
	v = N
	w = c9
	goto c
l:
	bf = 1
	goto m
n:
	bg = 17
	goto o
p:
	ar = bf
	goto q
T:
	if ao == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16686(m, l4, g, l5)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto U
	}
V:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	dt = Fn16529(m, l1, l5, l0, ds)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	dv = Fn16545(m, l1, l2, l0, du)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dx = Fn16529(m, l2, l2, l0, dw)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	dz = Fn16545(m, l2, l5, l0, dy)
	a = m.M
	b = m.StepsLeft
	c3 = l0<<2 - 4
	dA = *(*int32)(unsafe.Add(a, uint32(l2+c3)))
	dB = *(*int32)(unsafe.Add(a, uint32(c3+l1)))
	c4 = l0 - base.B2i32(dA|dB == 0)
	goto e
b:
	goto T
r:
	bm = u - v - base.B2i32(uint32(w) < uint32(t))
	if uint32(bm) < 2 {
		ao = R
		goto b
	}
	as = bm
	bo = w - t
	at = v
	bp = t
	bq = R
	br = 1
	goto s
a:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	ao = 1
	goto b
g:
	aY = cc
	e = b9
	f = ca
	A = cb
	B = h
	C = i
	D = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto W
	}
	l = e - f
	if uint32(l) < 131072 {
		n = A
		o = B
		p = C
		q = D
		goto a
	}
	if uint32(l) <= uint32(f) {
		goto X
	}
	if base.B2i32(uint32(l) < uint32(f<<3))&base.B2i32(uint32(f) <= 536870911) == 0 {
		goto Y
	}
	al = f << 2
	di = base.B2i32(uint32(l) < uint32(al))
	if uint32(l) < uint32(al) {
		goto Z
	}
	cr = al
aa:
	am = l - cr
	an = f << 1
	dj = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto ab
	}
	cs = an
ac:
	a0 = am - cs
	dk = base.B2i32(uint32(f) <= uint32(a0))
	if uint32(f) <= uint32(a0) {
		goto ad
	}
	ct = 0
ae:
	if uint32(am) < uint32(an) {
		goto af
	}
	cu = 2
ag:
	if uint32(l) < uint32(al) {
		goto ah
	}
	cv = 4
ai:
	cw = cu | cv | dk
	a1 = a0 - ct
aj:
	cx = base.B2i32(131071 < uint32(a1))
	cy = cw + cx
	cz = cy*D + B
	cA = cy*C + A
	if cx == 0 {
		n = cA
		o = cz
		p = C
		q = D
		goto a
	}
	cB = a1
	cC = cA
	cD = cz
ak:
	aY = 0
	e = cB
	A = cC
	B = cD
	goto h
al:
	b9 = d<<(uint(aa)%32) | int32(uint32(s)>>(uint(aa)%32))
	ca = c<<(uint(aa)%32) | int32(uint32(r)>>(uint(aa)%32))
	cb = H
	cc = 1
	goto g
t:
	if c == d {
		n = x
		o = h
		p = i
		q = j
		goto a
	}
	if uint32(c) <= 65535 {
		goto am
	}
	y = c - d - base.B2i32(uint32(r) < uint32(s))
	if uint32(y) < 2 {
		n = x
		o = h
		p = i
		q = j
		goto a
	}
	bs = r - s
	if uint32(y) <= uint32(d) {
		goto an
	}
	bt = 1
	if uint32(y) < 256 {
		goto ao
	}
	bu = 9
ap:
	if uint32(y) < 16777216 {
		goto aq
	}
	bv = 25
ar:
	if uint32(y) < 65536 {
		goto as
	}
	T = bv
at:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(T)%32)))+uint32(_consts[60]))))
	if uint32(d) < 256 {
		goto au
	}
	bx = 9
av:
	if uint32(d) < 16777216 {
		goto aw
	}
	by = 25
ax:
	if uint32(d) < 65536 {
		goto ay
	}
	aF = by
az:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(aF)%32)))+uint32(_consts[60]))))
	bz = aF + dd
	aG = T + bw - bz
	aH = y
	aI = bs
	aJ = int32(int64(int32(uint32(int32(uint32(s)>>(uint(bt)%32)))>>(uint(31-aG)%32))) + int64(d<<(uint(aG)%32)))
	aK = s << (uint(aG) % 32)
	aL = 0
	aM = T ^ -1 + bz - bw
	U = aH
	V = aI
	I = aJ
	W = aK
	bA = aL
	bB = aM
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == I {
		goto aB
	}
	X = base.B2i32(uint32(I) < uint32(U))
aC:
	if X != 0 {
		goto aD
	}
	bC = 0
aE:
	if X != 0 {
		goto aF
	}
	aN = 0
aG:
	Y = U - bC - base.B2i32(uint32(V) < uint32(aN))
	Z = 1
	bD = V - aN
	bE = bA<<(uint(Z)%32) | X
	bF = bB + Z
	if bF != 0 {
		aH = Y
		aI = bD
		aJ = int32(uint32(I) >> (uint(Z) % 32))
		aK = I<<31 | int32(uint32(W)>>(uint(Z)%32))
		aL = bE
		aM = bF
		U = aH
		V = aI
		I = aJ
		W = aK
		bA = aL
		bB = aM
		goto aA
	}
	bG = bE + base.B2i32(1 < uint32(Y))
	bH = bG*h + j
	bI = x*bG + i
	if uint32(Y) < 2 {
		n = x
		o = h
		p = bI
		q = bH
		goto a
	}
	bJ = Y
	bK = bD
	bL = bI
	bM = bH
aH:
	av = bJ
	aw = bK
	L = 1
	aB = x
	aD = bL
	aE = bM
	c = av
	r = aw
	az = L
	H = aB
	i = aD
	j = aE
	goto d
am:
	S = 16
	b9 = d<<(uint(S)%32) | int32(uint32(s)>>(uint(S)%32))
	ca = c<<(uint(S)%32) | int32(uint32(r)>>(uint(S)%32))
	cb = x
	cc = 0
	goto g
an:
	bJ = y
	bK = bs
	bL = x + i
	bM = h + j
	goto aH
ao:
	bu = bt
	goto ap
aq:
	bv = 17
	goto ar
as:
	T = bu
	goto at
au:
	bx = 1
	goto av
aw:
	by = 17
	goto ax
ay:
	aF = bx
	goto az
aB:
	X = base.B2i32(uint32(W) <= uint32(V))
	goto aC
aD:
	bC = I
	goto aE
aF:
	aN = W
	goto aG
u:
	n = H
	o = h
	p = i
	q = j
	goto a
v:
	aa = 16
	goto al
w:
	n = H
	o = h
	p = i
	q = j
	goto a
x:
	b5 = z
	b6 = bN
	b7 = H + i
	b8 = h + j
	goto R
y:
	bP = bO
	goto z
A:
	bQ = 17
	goto B
C:
	ab = bP
	goto D
E:
	bS = 1
	goto F
G:
	bT = 17
	goto H
I:
	aO = bS
	goto J
L:
	af = base.B2i32(uint32(ae) <= uint32(ad))
	goto M
N:
	bX = J
	goto O
P:
	aW = ae
	goto Q
W:
	k = f - e
	if uint32(k) < 131072 {
		n = A
		o = B
		p = C
		q = D
		goto a
	}
	if uint32(k) <= uint32(e) {
		goto aI
	}
	if base.B2i32(uint32(k) < uint32(e<<3))&base.B2i32(uint32(e) <= 536870911) == 0 {
		goto aJ
	}
	ah = e << 2
	df = base.B2i32(uint32(k) < uint32(ah))
	if uint32(k) < uint32(ah) {
		goto aK
	}
	ce = ah
aL:
	ai = k - ce
	aj = e << 1
	dg = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto aM
	}
	cf = aj
aN:
	aZ = ai - cf
	dh = base.B2i32(uint32(e) <= uint32(aZ))
	if uint32(e) <= uint32(aZ) {
		goto aO
	}
	cg = 0
aP:
	if uint32(ai) < uint32(aj) {
		goto aQ
	}
	ch = 2
aR:
	if uint32(k) < uint32(ah) {
		goto aS
	}
	ci = 4
aT:
	cj = ch | ci | dh
	ak = aZ - cg
aU:
	ck = cj + base.B2i32(131071 < uint32(ak))
	cl = ck*B + D
	cm = ck*A + C
	if uint32(ak) < 131072 {
		n = A
		o = B
		p = cm
		q = cl
		goto a
	}
	cn = ak
	co = cm
	cp = cl
aV:
	aY = 1
	f = cn
	C = co
	D = cp
	goto h
aI:
	cn = k
	co = A + C
	cp = B + D
	goto aV
aJ:
	cd = base.I32_div_u_s(k, e)
	cj = cd
	ak = k - cd*e
	goto aU
aK:
	ce = 0
	goto aL
aM:
	cf = 0
	goto aN
aO:
	cg = e
	goto aP
aQ:
	ch = 0
	goto aR
aS:
	ci = 0
	goto aT
X:
	cB = l
	cC = A + C
	cD = B + D
	goto ak
Y:
	cq = base.I32_div_u_s(l, f)
	cw = cq
	a1 = l - cq*f
	goto aj
Z:
	cr = 0
	goto aa
ab:
	cs = 0
	goto ac
ad:
	ct = f
	goto ae
af:
	cu = 0
	goto ag
ah:
	cv = 0
	goto ai
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto aW
	}
	cE = K & 7
	if cE == 0 {
		goto aX
	}
	cF = a2
	cG = l1
	cH = cE
	a3 = l5
	cI = K
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF
	cJ = 1
	cK = cI - cJ
	cL = 4
	cM = a3 + cL
	a4 = cG + cL
	cN = *(*int32)(unsafe.Add(a, uint32(a4)))
	cO = cH - cJ
	if cO != 0 {
		cF = cN
		cG = a4
		cH = cO
		a3 = cM
		cI = cK
		goto aY
	}
	a5 = cN
	cP = a4
	ap = cM
	cQ = cK
aZ:
	if uint32(l0-2) < 7 {
		a7 = a5
		a8 = ap
		goto i
	}
	cR = a5
	aq = 0
	cS = cQ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aq + ap
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	cT = 4
	F = cP + aq
	dl = *(*int32)(unsafe.Add(a, uint32(F+cT)))
	*(*int32)(unsafe.Add(a, uint32(E+cT))) = dl
	a6 = 8
	dm = *(*int32)(unsafe.Add(a, uint32(F+a6)))
	*(*int32)(unsafe.Add(a, uint32(E+a6))) = dm
	cU = 12
	dn = *(*int32)(unsafe.Add(a, uint32(F+cU)))
	*(*int32)(unsafe.Add(a, uint32(E+cU))) = dn
	cV = 16
	do = *(*int32)(unsafe.Add(a, uint32(F+cV)))
	*(*int32)(unsafe.Add(a, uint32(E+cV))) = do
	cW = 20
	dp = *(*int32)(unsafe.Add(a, uint32(F+cW)))
	*(*int32)(unsafe.Add(a, uint32(E+cW))) = dp
	cX = 24
	dq = *(*int32)(unsafe.Add(a, uint32(F+cX)))
	*(*int32)(unsafe.Add(a, uint32(E+cX))) = dq
	cY = 28
	dr = *(*int32)(unsafe.Add(a, uint32(F+cY)))
	*(*int32)(unsafe.Add(a, uint32(E+cY))) = dr
	cZ = 32
	c0 = aq + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(F+cZ)))
	c2 = cS - a6
	if c2 != 0 {
		cR = c1
		aq = c0
		cS = c2
		goto a0
	}
	a7 = c1
	a8 = c0 + ap
i:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	goto V
aW:
	a7 = a2
	a8 = l5
	goto i
aX:
	a5 = a2
	cP = l1
	ap = l5
	cQ = K
	goto aZ
S:
	m.StepsLeft = b
	return 0
}
func Fn16843(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, g, h, o, i, q, j, D int32
	var E, F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T int64
	var k, r, p, s, l, t, u, v, w, x, e, y, n, z, f, A int64
	var W, X, U, Y, Z, B, C, aa int64
	V = m.G0
	c = V - 768
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = -128
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			d = *(*int64)(unsafe.Add(a, uint32(l1+g+128)))
			N = 56
			O = 65280
			P = 40
			Q = 16711680
			R = 24
			S = 4278190080
			T = 8
			*(*int64)(unsafe.Add(a, uint32(g+c+768))) = d<<(uint(N)%64) | d&O<<(uint(P)%64) | (d&Q<<(uint(R)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(R)%64))&Q | (int64(uint64(d)>>(uint(P)%64))&O | int64(uint64(d)>>(uint(N)%64))))
			g = g + 8
			continue
		}
		break
		break
	}
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 128 {
			break
		}
		aa = *(*int64)(unsafe.Add(a, uint32(c+640+h)))
		*(*int64)(unsafe.Add(a, uint32(h+c))) = aa
		h = h + 8
		continue
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o == 512 {
			break
		}
		j = o + c
		Y = *(*int64)(unsafe.Add(a, uint32(j)))
		Z = *(*int64)(unsafe.Add(a, uint32(j+72)))
		B = *(*int64)(unsafe.Add(a, uint32(j+112)))
		D = 8
		C = *(*int64)(unsafe.Add(a, uint32(j+D)))
		*(*int64)(unsafe.Add(a, uint32(j+128))) = Y + (Z + (base.I64_rotl(B, int64(45)) ^ base.I64_rotl(B, int64(3)) ^ int64(uint64(B)>>6))) + (base.I64_rotl(C, int64(63)) ^ base.I64_rotl(C, int64(56)) ^ int64(uint64(C)>>7))
		o = o + D
		continue
		break
	}
	q = 0
	r = K
	s = G
	t = F
	v = I
	x = E
	y = L
	z = J
	A = H
	i = q
	k = r
	p = s
	l = t
	u = v
	w = x
	e = y
	n = z
	f = A
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 640 {
			W = *(*int64)(unsafe.Add(a, uint32(i+c)))
			X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
			U = W + (X + (w + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + ((p^l)&f ^ l)))
			q = i + 8
			r = e
			s = f
			t = p
			v = n
			x = l
			y = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (k&n ^ e&(k^n)) + U
			z = k
			A = U + u
			i = q
			k = r
			p = s
			l = t
			u = v
			w = x
			e = y
			n = z
			f = A
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = w + E
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l + F
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f + H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u + I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k + K
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + L
	base.MemoryFill(m, c+640, int32(0), int32(128))
	m.G0 = c + 768
	m.StepsLeft = b
	return
}
func Fn16952(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, s, t, u, v, e, f, c, g, P, w, h, Q, x, R, y int64
	var i, S, z, A, d, B, C, D, E, F, G, H int64
	var k, I, l, n, J, o, p, K, L, N, q, r, O int32
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(j) {
		s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		e = -4417276706812531889
		f = 31
		c = -7046029288634856825
		g = 8796714831421723037
		w = ((((base.I64_rotl(s, int64(7))+base.I64_rotl(t, int64(1))+base.I64_rotl(u, int64(12))+base.I64_rotl(v, int64(18))^base.I64_rotl(t*e, f)*c)*c-g^base.I64_rotl(s*e, f)*c)*c-g^base.I64_rotl(u*e, f)*c)*c-g^base.I64_rotl(v*e, f)*c)*c - g
	} else {
		P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		w = P + 2870177450012600261
	}
	k = base.I32_wrap_i64(j)
	I = l1 + 40
	l = I
	h = w + j
	n = k & 31
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 8 <= uint32(n) {
			J = 8
			Q = *(*int64)(unsafe.Add(a, uint32(l)))
			x = -7046029288634856825
			l = l + J
			h = base.I64_rotl(base.I64_rotl(Q*-4417276706812531889, int64(31))*x^h, int64(27))*x - 8796714831421723037
			n = n - J
			continue
		}
		break
		break
	}
	o = I + k&24
	p = k & 7
	if 4 <= uint32(p) {
		K = 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		L = o + K
		y = base.I64_rotl(R*-7046029288634856825^h, int64(23))*-4417276706812531889 + 1609587929392839161
		N = p - K
	} else {
		L = o
		y = h
		N = p
	}
	q = L
	i = y
	r = N
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r != 0 {
			O = 1
			S = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
			q = q + O
			i = base.I64_rotl(S*2870177450012600261^i, int64(11)) * -7046029288634856825
			r = r - O
			continue
		}
		break
		break
	}
	z = (int64(uint64(i)>>33) ^ i) * -4417276706812531889
	A = (int64(uint64(z)>>29) ^ z) * 1609587929392839161
	d = int64(uint64(A)>>32) ^ A
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (int64(uint64(d)>>(uint(H)%64))&G | int64(uint64(d)>>(uint(F)%64))&E | (int64(uint64(d)>>(uint(D)%64))&C | int64(uint64(d)>>(uint(B)%64))))
	m.StepsLeft = b
	return
}
func Fn17469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aX, V, W, aY, X, Y, aZ, z, n, f, q, Z, aa, A, B, H int32
	var I, ab, a0, t, ac, J, K, ad, ae, af, ag, ah, C, L, ai, D int32
	var aj, a1, N, ak, al, am, O, P, an, ao, ap, aq, ar, as, at, u int32
	var r, i, v, w, g, a2, Q, R, au, S, c, s, a3, o, a4, a5 int32
	var a6, av, aw, ax, a7, E, ay, F, e, h, az, aA, aB, d, a8, aC int32
	var aD, k, a9, ba, bb, aE, aF, aG, bc, x, y, T, aH, aI, G, aJ int32
	var p, aK, bd, aL, aM, aN, aO, l, aP, be, aQ, aR, bf, bg, aS, aT int32
	var aU, aV, aW, j, U int32
	if l2 < 0 {
		goto k
	}
	if l2 != 0 {
		goto h
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto m
	}
	W = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aY {
		j = W
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(X) < 32 {
		j = W
		goto a
	}
	U = X
i:
	m.StepsLeft = b
	return U&1 ^ 3
a:
	m.StepsLeft = b
	return j
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = l1
	n = l2
	f = aZ
	q = Y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= n {
		goto p
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if af != 0 {
		goto q
	}
	O = f
	P = q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	an = 1
	if 0 <= O {
		j = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(ao) < 32 {
		j = an
		goto a
	}
	U = ao
	goto i
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aX == 0 {
		goto l
	}
	goto h
m:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	j = aW
	goto a
c:
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	u = ap
	r = aq
	i = ar
	v = as
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(g) <= 15 {
		goto t
	}
	if uint32(g) <= 31 {
		goto u
	}
	if g&1 != 0 {
		goto c
	}
	if uint32(g) < 162 {
		i = w
		goto f
	}
	aS = 3
	aT = 1
	if uint32(g) <= 251 {
		goto v
	}
	aU = w + int32(uint32(g)>>(uint(aT)%32))&aT + aS
w:
	if uint32(g) <= 215 {
		goto x
	}
	aV = aU
y:
	i = aV
	goto f
z:
	ap = A + 1
	aq = 0 - I
	ar = B
	as = ab
	at = aa
	goto j
p:
	if n != 0 {
		goto A
	}
	J = f
	K = q
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	ad = 1
	if 0 <= J {
		j = ad
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(ae) < 32 {
		j = ad
		goto a
	}
	U = ae
	goto i
A:
	Z = -1
	if Z <= f {
		goto C
	}
	aa = f
D:
	A = z
	B = q
	H = f
	I = 1 - n
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if H < 0 {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab != a0 {
		goto c
	}
	t = 1
	ac = I + t
	if ac != t {
		A = A + t
		B = B + t
		H = H - t
		I = ac
		goto E
	}
	J = f - n
	K = n + q
	goto B
C:
	aa = Z
	goto D
q:
	ag = -1
	if ag <= f {
		goto F
	}
	ah = f
G:
	C = z + 1
	L = f
	ai = af
	D = q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = base.I32_extend8_s(ai)
	if L < 0 {
		goto I
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != a1 {
		goto c
	}
	N = 1
	ak = L - N
	al = D + N
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if am != 0 {
		C = C + N
		L = ak
		ai = am
		D = al
		goto H
	}
	O = ak
	P = al
	goto r
F:
	ah = ag
	goto G
I:
	ap = C
	aq = n
	ar = D
	as = aj
	at = ah
	goto j
t:
	if g != 0 {
		goto J
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Q = a2
	R = i + 2
K:
	au = Q + 1
	if 5 <= Q {
		goto L
	}
	az = au
	aA = R
M:
	aB = az + 1
	d = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 == v {
		goto O
	}
	aI = d + 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(G) < 162 {
		p = aI
		goto g
	}
	if uint32(G) <= 215 {
		p = d + 3
		goto g
	}
	if uint32(G) <= 251 {
		p = d + 4
		goto g
	}
	aJ = 1
	p = aI + int32(uint32(G)>>(uint(aJ)%32))&aJ + 3
g:
	aK = aB - 1
	if 2 < aK {
		aB = aK
		d = p
		goto N
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd == v {
		goto P
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = aN
Q:
	l = aO
d:
	if l == 0 {
		goto R
	}
	if r < 0 {
		goto S
	}
	if r == 0 {
		j = l
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aQ = r - 1
	aR = be
T:
	if l == 2 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = u + 1
	r = aQ
	i = bf
	v = base.I32_extend8_s(aR)
	goto f
J:
	Q = g
	R = w
	goto K
L:
	S = au
	c = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(S) >> 1)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v < a3 {
		goto V
	}
	E = S - s
	ay = c + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(F) < 192 {
		e = E
		h = ay
		goto b
	}
	if uint32(F) <= 239 {
		e = E
		h = c + 3
		goto b
	}
	if uint32(F) <= 253 {
		e = E
		h = c + 4
		goto b
	}
	e = E
	h = ay + F&1 + 3
b:
	if 5 < e {
		S = e
		c = h
		goto U
	}
	az = e
	aA = h
	goto M
V:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(o) < 192 {
		goto W
	}
	if uint32(o) <= 239 {
		goto X
	}
	if uint32(o) <= 253 {
		goto Y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if o == 254 {
		e = s
		h = c + 5 + (av | (aw<<8 | ax<<16))
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = s
	h = c + 6 + (a7 | (aw<<16 | ax<<24 | av<<8))
	goto b
W:
	e = s
	h = c + 2 + o
	goto b
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a4 | o<<8 + c - 49149
	goto b
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a5 | (o<<16 | a6<<8) + c - 15728636
	goto b
O:
	aC = 1
	aD = d + aC
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if k&aC != 0 {
		goto Z
	}
	if uint32(k) <= 161 {
		goto aa
	}
	if uint32(k) <= 215 {
		goto ab
	}
	if uint32(k) <= 251 {
		goto ac
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if k == 252 {
		goto ad
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	x = bc | (aF<<16 | aG<<24 | aE<<8)
	y = d + 6
e:
	T = x + y
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(aH) < 32 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = aH&1 ^ 3
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	l = 2
	goto d
aa:
	x = int32(uint32(k)>>1) - 16
	y = d + 2
	goto e
ab:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = a9 + k<<7 - 20736
	y = d + 3
	goto e
ac:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = ba | (k<<15 + bb<<8) - 7077888
	y = d + 4
	goto e
ad:
	x = aF<<8 | aG<<16 | aE
	y = d + 5
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = 1
	goto d
P:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aM) < 32 {
		aO = aL
		goto Q
	}
	l = aM&1 ^ 3
	goto d
R:
	m.StepsLeft = b
	return 0
S:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 0 {
		j = l
		goto a
	}
	aQ = r
	aR = aP
	goto T
u:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if v != bg {
		goto c
	}
	z = u
	n = r
	f = g - 17
	q = i + 2
	goto o
v:
	aU = i + aS
	goto w
x:
	aV = i + 2
	goto y
}
func Fn17734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, I, w, x, J, K, j, L, aw, ax, ay, N, O, P, Q, y int32
	var R, S, T, k, z, U, V, W, X, Y, l, Z, g, d, n, aa int32
	var ab, az, aA, h, ac, A, s, ad, f, aB, aC, t, aD, ae, aE, af int32
	var ag, B, ah, ai, aF, C, aj, ak, aG, al, aH, am, aI, an, ao, ap int32
	var q, o, i, r, e, c, p, aJ, aK, aq, ar, as, D, aL, aM, at int32
	var E, au, u, aN, aO, F, G, av, v int32
	_ = aw
	H = 0
	I = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if l2 != 0 {
		goto g
	}
	w = H
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w + 2
	J = int32(*(*uint16)(unsafe.Add(b, uint32(l1+w))))
	if J == 0 {
		goto i
	}
	if uint32(J) < uint32(I) {
		w = x
		goto h
	}
i:
	K = 2
	j = l1 + x - K
	L = 0
	if base.B2i32(l3 == L)|base.B2i32(x == K) == L {
		goto j
	}
k:
	ay = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < ay {
		goto l
	}
	N = 0
	O = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if O == N {
		S = j
		goto m
	}
	P = j
	Q = O
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto o
	}
	y = P + 2
	R = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	if R != N {
		P = y
		Q = R
		goto n
	}
	S = y
m:
	T = S
p:
	k = T
	z = j
q:
	U = 0
	V = z
	W = z
	X = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = U
	l = V
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == l {
		v = l
		goto b
	}
	Z = Y
	g = l
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(d) < uint32(I) {
		A = Z
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(b, uint32(n)+4))
	ab = 1
	az = *(*int32)(unsafe.Add(b, uint32(n)))
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(az+int32(uint32(d)>>5)&2046))))
	h = int32(*(*uint16)(unsafe.Add(b, uint32(aa+d&63<<(uint(ab)%32)+aA<<(uint(ab)%32)))))
	if h&65023 == 64512 {
		A = h
		goto c
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	if uint32(ac) <= uint32(h) {
		goto u
	}
	A = h
c:
	o = A
	i = g + 2
	r = d
a:
	if i != k {
		Z = o
		g = i
		goto t
	}
	e = o
	c = i
	p = r
d:
	if c != l {
		goto v
	}
	if uint32(p) < 65536 {
		goto w
	}
	aq = 4
x:
	ar = c + aq
	if l3 != 0 {
		D = ar
		goto e
	}
	E = ar
	au = X
	u = W
y:
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	if uint32(aN) <= uint32(e) {
		goto z
	}
A:
	if 64511 < uint32(e) {
		goto B
	}
	F = 0
C:
	G = F & 255
	if uint32(G) < 2 {
		goto D
	}
	av = u
E:
	if base.B2i32(G == 0)|base.B2i32(uint32(au&255) <= uint32(G)) != 0 {
		U = e
		V = E
		W = av
		X = F
		goto r
	}
	v = u
b:
	m.StepsLeft = a
	return v
g:
	k = l2
	z = l1
	goto q
j:
	m.StepsLeft = a - 1
	aw = Fn17724(m, l3, l1, j, l4)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto k
	}
f:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return j
o:
	T = 0
	goto p
F:
	if uint32(p) < 65536 {
		goto G
	}
	at = 4
H:
	E = c + at
	au = 0
	u = c
	goto y
u:
	if d&64512 != 55296 {
		e = h
		c = g
		p = d
		goto d
	}
	s = g + 2
	if s == k {
		o = h
		i = s
		r = d
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(s))))
	if ad&64512 != 56320 {
		o = h
		i = s
		r = d
		goto a
	}
	f = d<<10 + ad - 56613888
	aB = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if aB <= f {
		goto I
	}
	t = *(*int32)(unsafe.Add(b, uint32(n)))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(n)+22)))
	if aD != 0 {
		goto J
	}
	ae = 2040
K:
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(t+f>>14<<1+ae))))
	af = int32(*(*int16)(unsafe.Add(b, uint32(t+int32(uint32(f)>>8)&62+aE<<1))))
	ag = af & 65535
	B = int32(uint32(f) >> 4)
	ah = B & 31
	if 0 <= af {
		goto L
	}
	C = 1
	aj = 2
	ak = t + ag&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(ah)>>(uint(aj)%32))&6
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(ak))))
	al = B & 7 << (uint(C) % 32)
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(ak+al)+2)))
	am = aG<<(uint(al+aj)%32)&196608 | aH
M:
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	an = am + f&15
	ao = aI
N:
	ap = g + 4
	q = int32(*(*uint16)(unsafe.Add(b, uint32(aa+an<<1))))
	if q&65023 == 64512 {
		o = q
		i = ap
		r = f
		goto a
	}
	if uint32(ao) <= uint32(q) {
		e = q
		c = g
		p = f
		goto d
	}
	o = q
	i = ap
	r = f
	goto a
I:
	aC = *(*int32)(unsafe.Add(b, uint32(n)+12))
	an = aC - 2
	ao = ac
	goto N
J:
	ae = 128
	goto K
L:
	ai = 1
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(t+ah<<(uint(ai)%32)+ag<<(uint(ai)%32)))))
	am = aF
	goto M
e:
	m.StepsLeft = a - 1
	aL = Fn17736(m, l0, p, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	if aL != 0 {
		Y = e
		l = D
		goto s
	}
	v = D
	goto b
O:
	if uint32(p) < 65536 {
		goto P
	}
	as = 4
Q:
	D = c + as
	goto e
v:
	if l3 != 0 {
		goto R
	}
	if k != c {
		goto F
	}
	m.StepsLeft = a
	return c
R:
	m.StepsLeft = a - 1
	aJ = Fn17724(m, l3, l, c, l4)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
	if k == c {
		goto S
	}
	if aJ != 0 {
		goto O
	}
	m.StepsLeft = a
	return c
S:
	m.StepsLeft = a
	return c
w:
	aq = 2
	goto x
P:
	as = 2
	goto Q
G:
	at = 2
	goto H
z:
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+30)))
	if uint32(e) < uint32(aO) {
		v = u
		goto b
	}
	goto A
B:
	F = int32(uint32(e) >> 1)
	goto C
D:
	av = E
	goto E
}
func Fn18042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ax, ay, X, k, Y, Z, E, l, n, d, az, aA, aa, ab, e int32
	var O, q, aB, aC, aD, aE, aF, aG, aH, F, y, aI, P, aJ, r, aK int32
	var aL, ac, s, aM, aN, t, aO, aP, aQ, aR, aS, aT, G, aU, g, ad int32
	var aV, aW, aX, aY, ae, af, ag, ah, ai, aZ, z, Q, a0, o, h, A int32
	var R, i, c, aj, p, a1, a2, ak, al, H, am, f, S, u, a3, a4 int32
	var a5, a6, a7, a8, a9, I, B, ba, T, bb, v, bc, bd, an, w, be int32
	var bf, x, bg, bh, bi, bj, bk, bl, J, bm, j, ao, bn, bo, bp, bq int32
	var ap, aq, ar, as, at, br, C, U, bs, K, V, bt, au, bu, L, bv int32
	var D, bw, av, aw, bx, W int32
	N = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N < ax {
		W = N
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	k = X
	Y = ay
	Z = N
	E = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(n) < uint32(az) {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(n)>>8)))))
	if aa == 0 {
		goto v
	}
	if int32(1)<<(uint(int32(uint32(n)>>5)&7)%32)&aa == 0 {
		goto w
	}
	if base.B2i32(l == Y)|base.B2i32(n&64512 != 55296) != 0 {
		e = n
		O = l
		goto l
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&64512 != 56320 {
		e = n
		O = l
		goto l
	}
	e = n<<10 + ab - 56613888
	O = k + 4
l:
	if e&-1024 != 55296 {
		goto x
	}
	P = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(P) < uint32(aJ) {
		g = P
		goto c
	}
	r = P
y:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(aK) <= uint32(r) {
		z = 0
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(aL) <= uint32(r) {
		g = r
		goto c
	}
	ac = r & 6
	if 3 <= uint32(ac) {
		goto z
	}
	Q = int32(uint32(ac) >> 1)
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	o = Q
	h = O
	A = a0
e:
	R = int32(uint32(o) >> 8)
	if R|base.B2i32(k == A) == 0 {
		goto A
	}
	if R == 0 {
		goto B
	}
	if uint32(R) < uint32(Z&255) {
		goto n
	}
	switch o - 33154 {
	case 0, 2:
		goto n
	default:
	}
B:
	if o&255 != 0 {
		goto C
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = h
p:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(bx)
	W = 1
k:
	m.StepsLeft = b
	return W
u:
	o = 0
	h = l
	A = E
	goto e
v:
	o = 0
	h = l
	A = E
	goto e
w:
	o = 0
	h = l
	A = E
	goto e
a:
	Q = z
	goto m
c:
	ad = 0
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(g) <= uint32(aV) {
		z = ad
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if g == aW|1 {
		z = ad
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(g) < uint32(ae) {
		goto D
	}
	af = aY + (g - ae)
E:
	ag = aX + af&65534
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	ai = int32(uint32(ah) >> 8)
	if ah&128 == 0 {
		z = ai
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag-1))))
	z = aZ<<8 | ai
	goto a
x:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(e) <= 65535 {
		goto F
	}
	if uint32(e) <= 1114111 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = aH - 1
f:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aB+F<<1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(y) < uint32(aI) {
		g = y
		goto c
	}
	if uint32(y) < 64512 {
		r = y
		goto y
	}
	Q = int32(uint32(y)>>1) & 255 * 257
	goto m
F:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+int32(uint32(e)>>5)&134217726))))
	F = aD + e&63
	goto f
G:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(aE <= e) {
		m.StepsLeft = b - 1
		aG = Fn17626(m, q, e)
		a = m.M
		b = m.StepsLeft
		F = aG
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = aF - 2
	goto f
z:
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	t = e + int32(uint32(r)>>3) - aN
	if uint32(t) <= 65535 {
		goto H
	}
	if uint32(t) <= 1114111 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = aT - 1
g:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1))))
	g = aU
	goto c
H:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(t)>>5)&134217726))))
	G = aP + t&63
	goto g
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if !(aQ <= t) {
		m.StepsLeft = b - 1
		aS = Fn17626(m, s, t)
		a = m.M
		b = m.StepsLeft
		G = aS
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = aR - 2
	goto g
D:
	af = g
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = k
	goto p
n:
	i = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if i == aj {
		K = c
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(p) < uint32(a1) {
		K = c
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>8)))))
	al = 0
	if base.B2i32(ak == al)|base.B2i32(int32(1)<<(uint(int32(uint32(p)>>5)&7)%32)&ak == al) != 0 {
		K = c
		goto h
	}
	H = i + 2
	if base.B2i32(aj == H)|base.B2i32(p&64512 != 55296) != 0 {
		f = p
		S = H
		goto q
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if am&64512 != 56320 {
		f = p
		S = H
		goto q
	}
	f = p<<10 + am - 56613888
	S = i + 4
q:
	if f&-1024 != 55296 {
		goto K
	}
	T = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(T) < uint32(bb) {
		j = T
		goto d
	}
	v = T
L:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(bc) <= uint32(v) {
		C = 0
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bd) <= uint32(v) {
		j = v
		goto d
	}
	an = v & 6
	if 3 <= uint32(an) {
		goto M
	}
	U = int32(uint32(an) >> 1)
r:
	if 255 < uint32(U) {
		i = S
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	K = bs
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	m.StepsLeft = b - 1
	Fn17735(m, K, V, i, l0+408, (i-V)>>1, l1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto N
	}
	au = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au < bu {
		W = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = V
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if L&17 != 0 {
		D = 0
		goto s
	}
	if L&2 != 0 {
		D = l0 + 414
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	D = bv
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if L < 0 {
		goto O
	}
	av = L >> 5
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = D + av<<1
	goto p
b:
	U = C
	goto r
d:
	ao = 0
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(j) <= uint32(bn) {
		C = ao
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if j == bo|1 {
		C = ao
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(j) < uint32(ap) {
		goto Q
	}
	aq = bq + (j - ap)
R:
	ar = bp + aq&65534
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	at = int32(uint32(as) >> 8)
	if as&128 == 0 {
		C = at
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ar-1))))
	C = br<<8 | at
	goto b
K:
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(f) <= 65535 {
		goto S
	}
	if uint32(f) <= 1114111 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = a9 - 1
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(a3+I<<1))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(B) < uint32(ba) {
		j = B
		goto d
	}
	if uint32(B) < 64512 {
		v = B
		goto L
	}
	U = int32(uint32(B)>>1) & 255 * 257
	goto r
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+int32(uint32(f)>>5)&134217726))))
	I = a5 + f&63
	goto i
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if !(a6 <= f) {
		m.StepsLeft = b - 1
		a8 = Fn17626(m, u, f)
		a = m.M
		b = m.StepsLeft
		I = a8
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = a7 - 2
	goto i
M:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	x = f + int32(uint32(v)>>3) - bf
	if uint32(x) <= 65535 {
		goto U
	}
	if uint32(x) <= 1114111 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = bl - 1
j:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(be+J<<1))))
	j = bm
	goto d
U:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+int32(uint32(x)>>5)&134217726))))
	J = bh + x&63
	goto j
V:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(bi <= x) {
		m.StepsLeft = b - 1
		bk = Fn17626(m, w, x)
		a = m.M
		b = m.StepsLeft
		J = bk
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = bj - 2
	goto j
Q:
	aq = j
	goto R
N:
	m.StepsLeft = b
	return 0
O:
	av = bw
	goto P
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aw != h {
		k = h
		Y = aw
		Z = o
		E = A
		goto t
	}
	goto o
	goto o
}
func Fn18285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, A, k, B, C, D, d, e, l, c, n, b, o, p, g, q int32
	var r, h, s, t, E, u, F, G, i, v, w, x, H, y, I, J int32
	var f, z int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		d = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		d = 13368
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[63]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+C<<1)+uint32(_consts[62]))))
	d = l0&31 + D<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[62]))))
	if e&8 == 0 {
		goto f
	}
	l = int32(uint32(e)>>3) & 8190
	c = l + 55325154
	n = int32(*(*int16)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))))
	b = n & 65535
	if n < 0 {
		goto g
	}
	if b&128 == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[65]))))
	p = 2
	if b&256 != 0 {
		goto h
	}
	g = c + o<<1
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	r = int32(uint32(q)>>4) & 15
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + q&15<<1 + 2
	return r
j:
	return l0 ^ -1
c:
	if l0 == f {
		goto k
	}
	z = j
l:
	return z ^ f
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[62]))))
	d = l0&31 + A<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto m
	}
	k = 0
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+k)+uint32(_consts[62]))))
	d = l0&31 + B<<2
	goto a
m:
	k = 640
	goto n
f:
	if e&2 == 0 {
		f = l0
		goto c
	}
	f = l0 + base.I32_extend16_s(e)>>7
	goto c
b:
	if b&512 != 0 {
		goto o
	}
	h = 0
	if base.B2i32(e&2 == h)|base.B2i32(b&16 == h) == h {
		goto p
	}
	if b&2 != 0 {
		goto q
	}
	if b&1 == 0 {
		goto j
	}
	w = 0
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(w)%32))^int64(int32(-1)))&b)+uint32(_consts[65]))))
	if b&256 == 0 {
		goto s
	}
	y = c + x<<2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	f = I<<16 | J
	goto c
g:
	if l2&7 == 0 {
		goto t
	}
	if l0 == 73 {
		goto u
	}
	if l0 != 304 {
		goto b
	}
	return 105
t:
	if l0 == 73 {
		goto v
	}
	if l0 != 304 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55323504
	return 2
v:
	return 105
u:
	return 305
h:
	g = c + o<<(uint(p)%32) + p
	goto i
o:
	return l0 ^ -1
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[65]))))
	t = 0
	if b&256 == t {
		goto w
	}
	u = c + s<<2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	i = F<<16 | G
x:
	if b&1024 != 0 {
		goto y
	}
	v = i
z:
	return l0 + v
w:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	i = E
	goto x
y:
	v = t - i
	goto z
q:
	w = 1
	goto r
s:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+x<<1))))
	f = H
	goto c
k:
	z = -1
	goto l
}
func Fn19157(m *base.Module, l0 int32, l1 int32) {
	n := m.StepsLeft
	a := m.M
	var t, k, o, g, Y, E, p, F, G, Z, H, I, u, b, e, l int32
	var c, J, K, L, v, w, x, N, O, y, z, A, P, Q, B, C int32
	var D, q, r, s, R, S, T, f, h, d, aa, U, V, W, ab, ac int32
	var i, j, ad, X int32
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = k + 37
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(E <= t)|base.B2i32(uint32(p) <= uint32(F)) == t {
		goto g
	}
	H = t
	I = 0
h:
	u = I
	b = Y
	e = E
	l = H
	c = F
d:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	if u == 0 {
		goto i
	}
	if 3 < uint32(e) {
		f = b
		h = e
		d = l
		goto a
	}
	if uint32(g) <= uint32(b) {
		q = b
		r = e
		s = l
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(K)
	L = 1
	v = b + L
	w = K | l<<8
	x = e + L
	if x == 4 {
		goto j
	}
	if uint32(g) <= uint32(v) {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x+o))) = uint8(N)
	O = 2
	y = b + O
	z = N | w<<8
	A = e + O
	if A == 4 {
		goto l
	}
	if uint32(g) <= uint32(y) {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A+o))) = uint8(P)
	Q = 3
	B = b + Q
	C = P | z<<8
	D = e + Q
	if D == 4 {
		goto n
	}
	if uint32(B) < uint32(g) {
		goto o
	}
	q = B
	r = D
	s = C
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(R)+36)) = uint8(r)
	i = q
	j = c
b:
	if base.B2i32(uint32(j) < uint32(p))|base.B2i32(uint32(g) <= uint32(i)) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ad {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	m.StepsLeft = n
	return
p:
	H = Z - 1
	I = 1
	goto h
g:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(G)
	Z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = G
	goto p
f:
	u = 0
	b = f
	e = h
	l = d
	c = X
	goto d
i:
	if uint32(g) <= uint32(b) {
		i = b
		j = c
		goto b
	}
	J = 0
	if uint32(p) <= uint32(c) {
		i = b
		j = c
		goto b
	}
	u = 1
	e = J
	l = J
	goto d
a:
	if base.B2i32(d&2095104 == 55296)|base.B2i32(1114111 < uint32(d)) == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ac)+36)) = uint8(h)
	i = f
	j = c
	goto b
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(S)
	T = 4
	f = b + T
	h = T
	d = S | C<<8
	goto a
j:
	f = v
	h = 4
	d = w
	goto a
k:
	q = v
	r = x
	s = w
	goto c
l:
	f = y
	h = 4
	d = z
	goto a
m:
	q = y
	r = A
	s = z
	goto c
n:
	f = B
	h = 4
	d = C
	goto a
q:
	if uint32(d) <= 65535 {
		goto r
	}
	aa = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aa)
	U = d&1023 | -9216
	V = c + 2
	if uint32(V) < uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(W)+116)) = uint16(U)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+65)) = uint8(ab)
	i = f
	j = V
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	X = c + 2
	goto f
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(U)
	X = c + 4
	goto f
}
func Fn19159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var C, u, c, l, aR, v, w, ah, D, i, E, F, G, H, aS, I int32
	var J, x, K, L, N, O, P, aT, Q, R, S, y, T, U, V, W int32
	var X, n, z, f, ai, aj, Y, ak, Z, aU, aa, al, am, an, ao, ap int32
	var aq, d, ar, e, aV, as, aW, at, aX, au, aY, av, aZ, aw, a0, ax int32
	var a1, ay, a2, A, az, aA, ab, a3, aB, aC, aD, h, ac, o, g, j int32
	var B, p, aE, k, aF, aG, aH, aI, a4, ad, aJ, a5, a6, q, ae, aK int32
	var a7, r, af, aL, a8, s, ag, aM, a9, aN, aO, ba, bb, bc, aP, aQ int32
	var t, bd int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) < uint32(u) {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aR == 1 {
		goto l
	}
	ab = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if aB == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = 0
	aC = 0
	aD = 1
o:
	h = a3
	ac = aD
	o = aB
	g = C
	j = aC
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto p
	}
	if uint32(u) <= uint32(g) {
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aE&64512 != 56320 {
		aN = o
		aO = g
		goto d
	}
	k = o<<10 + aE - 56613888
	aF = g
	aG = g + 2
r:
	aH = int32(uint32(k) >> 8)
	aI = int32(uint32(k)>>16) & 31
	if uint32(h) < uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a5 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a5)
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = h
t:
	if uint32(c) <= uint32(q) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	r = q + 1
v:
	if uint32(c) <= uint32(r) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aH)
	s = r + 1
x:
	if uint32(c) <= uint32(s) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(k)
	aP = s + 1
z:
	h = aP
	ac = 0
	o = k
	g = aF
	j = aG
	goto c
l:
	v = 55406380
	w = 4
	ah = l0 + 16
	D = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto e
	}
	if uint32(i) < uint32(c) {
		goto A
	}
	U = v
	V = i
	W = w
	X = E
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	n = U
	z = V
	f = W
b:
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	if 0 < f {
		goto B
	}
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = 0
	ab = aA
	goto m
A:
	L = v
	N = w
	O = i
	P = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	Q = 1
	R = N - Q
	S = P + 4
	y = O + Q
	T = L + Q
	if uint32(N) < 2 {
		U = T
		V = y
		W = R
		X = S
		goto f
	}
	if uint32(y) < uint32(c) {
		L = T
		N = R
		O = y
		P = S
		goto D
	}
	U = T
	V = y
	W = R
	X = S
	goto f
e:
	if uint32(c) <= uint32(i) {
		goto E
	}
	F = v
	G = w
	H = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	I = 1
	J = G - I
	x = H + I
	K = F + I
	if uint32(G) < 2 {
		n = K
		z = x
		f = J
		goto b
	}
	if uint32(x) < uint32(c) {
		F = K
		G = J
		H = x
		goto F
	}
	n = K
	z = x
	f = J
	goto b
E:
	n = v
	z = i
	f = w
	goto b
B:
	if l == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(f)
	ai = l + 76
	aj = f & 7
	if aj == 0 {
		goto G
	}
	Y = n
	ak = aj
	Z = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aU)
	aa = 1
	al = Z + aa
	am = Y + aa
	an = ak - aa
	if an != 0 {
		Y = am
		ak = an
		Z = al
		goto H
	}
	ao = am
	ap = al
	aq = f & -8
I:
	if uint32(f) < 8 {
		goto g
	}
	d = ao
	ar = aq + 8
	e = ap
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aV)
	as = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+as))))
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(aW)
	at = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+at))))
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(aX)
	au = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(aY)
	av = 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	*(*uint8)(unsafe.Add(a, uint32(e+av))) = uint8(aZ)
	aw = 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	*(*uint8)(unsafe.Add(a, uint32(e+aw))) = uint8(a0)
	ax = 6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	*(*uint8)(unsafe.Add(a, uint32(e+ax))) = uint8(a1)
	ay = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay))))
	*(*uint8)(unsafe.Add(a, uint32(e+ay))) = uint8(a2)
	A = 8
	az = ar - A
	if A < az {
		d = d + A
		ar = az
		e = e + A
		goto J
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	ao = n
	ap = ai
	aq = f
	goto I
n:
	aC = C
	aD = 0
	goto o
a:
	if base.B2i32(uint32(h) < uint32(c))|base.B2i32(uint32(u) <= uint32(t)) != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	t = aQ
	goto a
i:
	goto K
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = o
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bc != 0 {
		aQ = g
		goto i
	}
	t = g
	goto a
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = aN
	aQ = aO
	goto i
p:
	if uint32(u) <= uint32(j) {
		goto L
	}
	if uint32(c) <= uint32(h) {
		goto M
	}
	B = j + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if p&63488 != 55296 {
		k = p
		aF = B
		aG = B
		goto r
	}
	if p&56320 != 55296 {
		aN = p
		aO = B
		goto d
	}
	ac = 1
	o = p
	g = B
	goto c
L:
	t = j
	goto a
M:
	t = j
	goto a
s:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a4)
	q = h + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a7 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a8 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag)+63)))
	a9 = aM + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+63)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(ag+aM+76))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aP = s
	goto z
}
func Fn19164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var C, u, c, l, aR, v, w, ah, D, i, E, F, G, H, aS, I int32
	var J, x, K, L, N, O, P, aT, Q, R, S, y, T, U, V, W int32
	var X, n, z, f, ai, aj, Y, ak, Z, aU, aa, al, am, an, ao, ap int32
	var aq, d, ar, e, aV, as, aW, at, aX, au, aY, av, aZ, aw, a0, ax int32
	var a1, ay, a2, A, az, aA, ab, a3, aB, aC, aD, h, ac, o, g, j int32
	var B, p, aE, k, aF, aG, aH, aI, ad, aJ, a4, q, ae, aK, a5, r int32
	var af, aL, a6, s, ag, aM, a7, a8, a9, aN, aO, ba, bb, bc, aP, aQ int32
	var t, bd int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) < uint32(u) {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aR == 1 {
		goto l
	}
	ab = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if aB == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = 0
	aC = 0
	aD = 1
o:
	h = a3
	ac = aD
	o = aB
	g = C
	j = aC
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto p
	}
	if uint32(u) <= uint32(g) {
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aE&64512 != 56320 {
		aN = o
		aO = g
		goto d
	}
	k = o<<10 + aE - 56613888
	aF = g
	aG = g + 2
r:
	aH = int32(uint32(k) >> 8)
	aI = int32(uint32(k)>>16) & 31
	if uint32(h) < uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a4 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = h
t:
	if uint32(c) <= uint32(q) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	r = q + 1
v:
	if uint32(c) <= uint32(r) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	s = r + 1
x:
	if uint32(c) <= uint32(s) {
		goto y
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a9)
	aP = s + 1
z:
	h = aP
	ac = 0
	o = k
	g = aF
	j = aG
	goto c
l:
	v = 55406388
	w = 4
	ah = l0 + 16
	D = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto e
	}
	if uint32(i) < uint32(c) {
		goto A
	}
	U = v
	V = i
	W = w
	X = E
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	n = U
	z = V
	f = W
b:
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	if 0 < f {
		goto B
	}
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = 0
	ab = aA
	goto m
A:
	L = v
	N = w
	O = i
	P = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	Q = 1
	R = N - Q
	S = P + 4
	y = O + Q
	T = L + Q
	if uint32(N) < 2 {
		U = T
		V = y
		W = R
		X = S
		goto f
	}
	if uint32(y) < uint32(c) {
		L = T
		N = R
		O = y
		P = S
		goto D
	}
	U = T
	V = y
	W = R
	X = S
	goto f
e:
	if uint32(c) <= uint32(i) {
		goto E
	}
	F = v
	G = w
	H = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	I = 1
	J = G - I
	x = H + I
	K = F + I
	if uint32(G) < 2 {
		n = K
		z = x
		f = J
		goto b
	}
	if uint32(x) < uint32(c) {
		F = K
		G = J
		H = x
		goto F
	}
	n = K
	z = x
	f = J
	goto b
E:
	n = v
	z = i
	f = w
	goto b
B:
	if l == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(f)
	ai = l + 76
	aj = f & 7
	if aj == 0 {
		goto G
	}
	Y = n
	ak = aj
	Z = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aU)
	aa = 1
	al = Z + aa
	am = Y + aa
	an = ak - aa
	if an != 0 {
		Y = am
		ak = an
		Z = al
		goto H
	}
	ao = am
	ap = al
	aq = f & -8
I:
	if uint32(f) < 8 {
		goto g
	}
	d = ao
	ar = aq + 8
	e = ap
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aV)
	as = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+as))))
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(aW)
	at = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+at))))
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(aX)
	au = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(aY)
	av = 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	*(*uint8)(unsafe.Add(a, uint32(e+av))) = uint8(aZ)
	aw = 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	*(*uint8)(unsafe.Add(a, uint32(e+aw))) = uint8(a0)
	ax = 6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	*(*uint8)(unsafe.Add(a, uint32(e+ax))) = uint8(a1)
	ay = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay))))
	*(*uint8)(unsafe.Add(a, uint32(e+ay))) = uint8(a2)
	A = 8
	az = ar - A
	if A < az {
		d = d + A
		ar = az
		e = e + A
		goto J
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	ao = n
	ap = ai
	aq = f
	goto I
n:
	aC = C
	aD = 0
	goto o
a:
	if base.B2i32(uint32(h) < uint32(c))|base.B2i32(uint32(u) <= uint32(t)) != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	t = aQ
	goto a
i:
	goto K
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = o
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bc != 0 {
		aQ = g
		goto i
	}
	t = g
	goto a
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = aN
	aQ = aO
	goto i
p:
	if uint32(u) <= uint32(j) {
		goto L
	}
	if uint32(c) <= uint32(h) {
		goto M
	}
	B = j + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if p&63488 != 55296 {
		k = p
		aF = B
		aG = B
		goto r
	}
	if p&56320 != 55296 {
		aN = p
		aO = B
		goto d
	}
	ac = 1
	o = p
	g = B
	goto c
L:
	t = j
	goto a
M:
	t = j
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	q = h + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a5 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a6 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag)+63)))
	a7 = aM + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+63)) = uint8(a7)
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+aM+76))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aP = s
	goto z
}
func Fn19385(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, f, D, n, i, o, E, p, F, q, G, d int32
	var H, j, I, g, r, s, J, K, L, t, N, O, u, P, e, Q int32
	var k, R, h, v, w, S, T, U, l, x, y, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq int64
	_, _, _, _, _, _, _ = X, Z, ab, ad, af, ah, aj
	z = m.G0
	b = z - 528
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 55423340
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 23198628
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	m.StepsLeft = c - 1
	Fn17231(m, b+200, b - -64)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A&1 != 0 {
		goto b
	}
	f = 55423376
c:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		goto d
	}
	n = 0
	i = f + 2
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = n + 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if E != 0 {
		n = o
		i = i + 2
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	m.StepsLeft = c - 1
	Fn17176(m, b+264, b+200, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 55423380
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23198628
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	m.StepsLeft = c - 1
	Fn17231(m, b+136, b+40)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	t = b + 328
	m.StepsLeft = c - 1
	Fn17172(m, t, b+264, b+136)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 55423390
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	m.StepsLeft = c - 1
	Fn17176(m, b+392, t, b+32)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 55423380
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23198628
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	m.StepsLeft = c - 1
	Fn17231(m, b+72, b+16)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
j:
	l = b + 456
	x = b + 392
	y = b + 72
	m.StepsLeft = c - 1
	Fn17172(m, l, x, y)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 55423394
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	m.StepsLeft = c - 1
	Fn17176(m, l0, l, b+8)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	X = Fn17192(m, l)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Z = Fn17192(m, y)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ab = Fn17192(m, x)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ad = Fn17192(m, b+328)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	af = Fn17192(m, b+136)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ah = Fn17192(m, b+264)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aj = Fn17192(m, b+200)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = b + 528
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
b:
	f = 55423354
	goto c
d:
	p = 0
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = G
	d = b + 136
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	j = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if j == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	g = Fn17119(m, j)
	a = m.M
	c = m.StepsLeft
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	s = r | -32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto h
k:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(I)
	goto n
l:
	s = r&31 | g<<5
	goto m
i:
	P = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = P
	e = b + 72
	Q = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	k = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if k == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	h = Fn17119(m, k)
	a = m.M
	c = m.StepsLeft
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if h <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	w = v | -32
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	goto j
o:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(R)
	goto r
p:
	w = v&31 | h<<5
	goto q
}
func Fn19564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Q, c, R, S, T, e, U, d, u, V, B, C, i, v, j int32
	var W, X, Y, D, k, Z, aa, l, ab, ac, ad, ae, af, p, ag, ah int32
	var ai, aj, ak, g, n, al, q, E, am, F, an, r, ao, ap, w, aq int32
	var x, G, H, ar, I, as, s, at, au, av, aw, y, J, f, h, ax int32
	var ay, az, K, L, aA, aB, aC, aD, z, N, O, aE, A, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, P int32
	var o int64
	var aV, aW float64
	_, _, _, _, _, _ = ao, at, ax, aM, aR, aT
	t = 0
	Q = m.G0
	c = Q - 256
	m.G0 = c
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if R == t {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn17186(m, c+192, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 55356824
	d = c + 112
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(u)
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if B < 0 {
		goto i
	}
	C = B >> 5
j:
	if C <= 0 {
		z = t
		goto d
	}
	i = 0
	v = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	j = Fn18555(m, c+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn19659(m, X, e, c+180, float64(10), l6, l7, j)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = c + 12
	m.StepsLeft = b - 1
	k = Fn18565(m, j, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l5 == 0 {
		g = i
		n = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aa != 0 {
		q = i
		E = k
		goto l
	}
	if i != 0 {
		p = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	l = Fn19512(m, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ac {
		goto m
	}
	if l != 0 {
		p = l
		goto e
	}
	g = 0
	n = k
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if al == 0 {
		f = g
		h = v
		goto c
	}
	q = g
	E = n
l:
	m.StepsLeft = b - 1
	Fn18545(m, d, base.I32_extend8_s(E), 0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+184))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F + an
	r = 0
	m.StepsLeft = b - 1
	ao = Fn17189(m, e, r, F, r, r, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = v + 1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if x < 0 {
		goto n
	}
	G = x >> 5
o:
	if G <= 0 {
		f = q
		h = w
		goto c
	}
	H = x
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H&2 != 0 {
		goto q
	}
	I = ar
r:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if as != 32 {
		f = q
		h = w
		goto c
	}
	s = 0
	m.StepsLeft = b - 1
	at = Fn17189(m, e, s, 1, s, s, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if y < 0 {
		goto s
	}
	J = y >> 5
t:
	if 0 < J {
		H = y
		goto p
	}
	f = q
	h = w
c:
	m.StepsLeft = b - 1
	ax = Fn18562(m, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if K < 0 {
		goto u
	}
	L = K >> 5
v:
	if 0 < L {
		goto w
	}
f:
	if f == 0 {
		z = h
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = h
d:
	N = 0
	O = N - z
	aE = m.G0
	A = aE - 16
	m.G0 = A
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == N {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aH = Fn17158(m, aG, O, c+120)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	aJ = Fn17158(m, aI, O, c+144)
	a = m.M
	b = m.StepsLeft
	if (aH|aJ)&255 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aM = Fn17158(m, aK, aL, A+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = A + 16
	m.StepsLeft = b - 1
	aV = Fn18526(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	m.StepsLeft = b - 1
	aW = m.T0[aP].(func(*base.Module, int32, float64, float64) float64)(m, l0, aV, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18568(m, l8, aW)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn18502(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = 1
x:
	m.G0 = c + 256
	m.StepsLeft = b
	return P
h:
	m.StepsLeft = b - 1
	S = Fn19552(m, l0, l1, l2, l3, float64(0), l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		P = S
		goto x
	}
a:
	m.StepsLeft = b
	return 0
i:
	C = V
	goto j
e:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, p, e, j, c+180)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn18565(m, j, c+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = p
	n = aj
	goto b
m:
	if l == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	n = k
	goto b
y:
	g = 0
	n = k
	goto b
n:
	G = aq
	goto o
q:
	I = e + 6
	goto r
s:
	J = aw
	goto t
u:
	L = az
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aA != 0 {
		i = f
		v = h
		goto k
	}
	goto f
	goto f
}
func Fn19643(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, i, c, bu, X, f, d, bv, Y, bw, bx, v, k, w, Z, by int32
	var bz, x, y, bA, l, aa, ab, z, ac, ad, ae, af, ag, ah, e, A int32
	var ai, bB, aj, B, ak, al, j, am, C, an, ao, bC, bD, D, E, bE int32
	var n, ap, aq, F, ar, as, at, au, av, aw, o, ax, bF, bG, ay, az int32
	var G, aA, bH, bI, aB, H, p, aC, aD, q, aE, aF, aG, I, aH, g int32
	var aI, aJ, bJ, aK, aL, aM, aN, aO, J, bK, aP, aQ, bL, bM, bN, bO int32
	var aR, aS, aT, aU, K, aV, L, aW, bP, bQ, N, bR, aX, aY, bS, bT int32
	var bU, bV, O, bW, bX, aZ, P, r, s, a0, a1, a2, Q, a3, a4, a5 int32
	var h, a6, a7, bY, a8, a9, ba, bb, bc, R, bZ, bd, be, b0, b1, b2 int32
	var b3, b4, bf, bg, b5, bh, bi, S, T, t, b6, bj, b7, b8, b9, u int32
	var ca, bk, cb, cc, cd int32
	var bl, U, V, bm, bn, bo, bp, bq, br int64
	var bs, bt float64
	_, _, _, _, _, _, _ = bw, bL, bN, bS, bU, b0, b2
	W = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if X < W {
		goto f
	}
	f = X >> 5
g:
	d = l0 + 16
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bv == 0 {
		goto h
	}
	v = -1
	k = f >> 31 & f
	w = f - k
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if Z&1 != 0 {
		e = v
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	if by == 0 {
		e = v
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = base.I32_extend16_s(Z)
	if x&2 != 0 {
		goto i
	}
	y = bz
j:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x < 0 {
		goto k
	}
	l = x >> 5
l:
	if k < l {
		goto m
	}
	aa = l
n:
	ab = 0
	if ab <= k {
		goto o
	}
	z = ab
p:
	ac = l - z
	if w < ac {
		goto q
	}
	ad = ac
r:
	ae = 0
	if ae <= w {
		goto s
	}
	af = ae
t:
	m.StepsLeft = b - 1
	ag = Fn17117(m, y+z<<1, af, 55426658, v)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto u
	}
	ah = -1
v:
	e = ah
b:
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ai = A >> 5
	if e < 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A < 0 {
		goto x
	}
	B = ai
y:
	if e < B {
		goto z
	}
	ak = B
A:
	al = aj
	j = ak
B:
	if A < 0 {
		goto C
	}
	am = ai
D:
	C = am - j
	an = -1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ao&1 != 0 {
		o = an
		goto c
	}
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	if bC == 0 {
		o = an
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = base.I32_extend16_s(ao)
	if D&2 != 0 {
		goto E
	}
	E = bD
F:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < 0 {
		goto G
	}
	n = D >> 5
H:
	if j < n {
		goto I
	}
	ap = n
J:
	aq = 0
	if aq <= j {
		goto K
	}
	F = aq
L:
	ar = n - F
	if C < ar {
		goto M
	}
	as = ar
N:
	at = 0
	if at <= C {
		goto O
	}
	au = at
P:
	m.StepsLeft = b - 1
	av = Fn17117(m, E+F<<1, au, 55426664, -1)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto Q
	}
	aw = -1
R:
	o = aw
c:
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if ay < 0 {
		goto S
	}
	az = ay >> 5
T:
	if o < az-1 {
		goto U
	}
V:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aS == aR {
		goto W
	}
	bl = base.I64_extend_i32_u(aS)
	if aT&1 != 0 {
		goto X
	}
	U = 1
Y:
	aU = int32(uint32(aT) >> 1)
	if aU != 0 {
		goto Z
	}
	bq = U
aa:
	br = bq
ab:
	bs = base.F64_convert_i64_u(br)
	L = 0
	if base.B2i32(base.F64_ge(l1, float64(0)) == L)|base.B2i32(base.F64_lt(l1, float64(1)) == L) == L {
		goto ac
	}
	bt = base.F64_div(l1, bs)
ad:
	if ax < aR {
		goto ae
	}
	aW = ax >> 5
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn19624(m, c, bP, base.I32_trunc_sat_f64_s(bt), l5)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	N = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aX < N {
		goto ag
	}
	aY = aX >> 5
ah:
	m.StepsLeft = b - 1
	bS = Fn17228(m, l2, l3, N, c, N, aY)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bU = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < e {
		goto ai
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bf < 0 {
		goto ak
	}
	bg = bf >> 5
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bh < 0 {
		goto am
	}
	bi = bh >> 5
an:
	S = aW + bg - bi
	T = e
ao:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t != 0 {
		goto ap
	}
aq:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u != 0 {
		goto ar
	}
as:
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	f = bu
	goto g
h:
	Y = 0
	m.StepsLeft = b - 1
	bw = Fn17228(m, l2, l3, Y, d, Y, f)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		S = W
		T = f
		goto ao
	}
a:
	m.StepsLeft = b
	return
i:
	y = l0 + 22
	goto j
k:
	l = bA
	goto l
m:
	aa = k
	goto n
o:
	z = aa
	goto p
q:
	ad = w
	goto r
s:
	af = ad
	goto t
u:
	ah = (ag - y) >> 1
	goto v
w:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = bB
	j = 0
	goto B
x:
	B = aj
	goto y
z:
	ak = e
	goto A
C:
	am = al
	goto D
E:
	E = l0 + 22
	goto F
G:
	n = bE
	goto H
I:
	ap = j
	goto J
K:
	F = ap
	goto L
M:
	as = C
	goto N
O:
	au = as
	goto P
Q:
	aw = (av - E) >> 1
	goto R
S:
	az = bG
	goto T
U:
	G = o + 2
	aA = 2147483647
	bH = m.G0
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = base.I32_extend16_s(aB)
	if H < 0 {
		goto at
	}
	p = H >> 5
au:
	if G < p {
		goto av
	}
	aC = p
aw:
	aD = 0
	if aD <= G {
		goto ax
	}
	q = aD
ay:
	if aB&17 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	aI = i + -60
	aJ = d + q<<1 + 6
aB:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(bJ)
	aK = 0
	aM = aK
	aN = aK
	aO = aJ
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(bH-16)+12)) = aO
	J = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aP < J {
		goto aD
	}
	aQ = aP >> 5
aE:
	m.StepsLeft = b - 1
	bL = Fn17228(m, l2, l3, J, c, J, aQ)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto V
at:
	p = bI
	goto au
av:
	aC = G
	goto aw
ax:
	q = aC
	goto ay
aF:
	if uint32(g) <= 1023 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = 65512
aH:
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aL)
	aM = g
	aN = I
	aO = I
	goto aC
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	aG = i + -60
	I = aF + q<<1
	aH = p - q
	if aA < aH {
		goto aI
	}
	g = aH
aJ:
	if 0 <= g {
		goto aF
	}
	aI = aG
	aJ = I
	goto aB
az:
	if H&2 != 0 {
		goto aK
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aE != 0 {
		aF = aE
		goto d
	}
	goto aA
aK:
	aF = l0 + 22
	goto d
aI:
	g = aA
	goto aJ
aG:
	aL = g<<5 | 8
	goto aH
aD:
	aQ = bK
	goto aE
W:
	br = 0
	goto ab
X:
	U = bl
	goto Y
Z:
	K = aU
	V = bl
	bm = U
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = V * V
	if K&1 != 0 {
		goto aM
	}
	bo = 1
aN:
	bp = bo * bm
	aV = int32(uint32(K)>>1) & 32767
	if aV != 0 {
		K = aV
		V = bn
		bm = bp
		goto aL
	}
	bq = bp
	goto aa
aM:
	bo = bn
	goto aN
ac:
	bt = base.F64_floor(base.F64_add(base.F64_mul(l1, bs), float64(0.5)))
	goto ad
ae:
	aW = bF
	goto af
ag:
	aY = bR
	goto ah
ai:
	O = 0
	bW = m.G0
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	P = base.I32_extend16_s(aZ)
	if P < O {
		goto aO
	}
	r = P >> 5
aP:
	if O < r {
		goto aQ
	}
	s = r
aR:
	if aZ&17 == 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	a6 = i + -60
	a7 = d + s<<1 + 6
aU:
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(bY)
	a8 = 0
	ba = a8
	bb = a8
	bc = a7
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(bW-16)+12)) = bc
	R = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bd < R {
		goto aW
	}
	be = bd >> 5
aX:
	m.StepsLeft = b - 1
	b0 = Fn17228(m, l2, l3, R, c, R, be)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b2 = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto aj
aO:
	r = bX
	goto aP
aQ:
	s = O
	goto aR
aY:
	if uint32(h) <= 1023 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	a9 = 65512
a0:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(a9)
	ba = h
	bb = Q
	bc = Q
	goto aV
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	a2 = i + -60
	Q = a1 + s<<1
	a3 = r - s
	if e < a3 {
		goto a1
	}
	a4 = a3
a2:
	a5 = 0
	if a5 <= e {
		goto a3
	}
	h = a5
a4:
	if 0 <= h {
		goto aY
	}
	a6 = a2
	a7 = Q
	goto aU
aS:
	if P&2 != 0 {
		goto a5
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a0 != 0 {
		a1 = a0
		goto e
	}
	goto aT
a5:
	a1 = l0 + 22
	goto e
a1:
	a4 = e
	goto a2
a3:
	h = a4
	goto a4
aZ:
	a9 = h<<5 | 8
	goto a0
aW:
	be = bZ
	goto aX
ak:
	bg = b4
	goto al
am:
	bi = b5
	goto an
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if T < b6 {
		goto a6
	}
	bj = 0
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, t, l1, l2, l3-bj, l4, l5)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aq
a6:
	bj = S
	goto a7
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T < ca {
		goto a8
	}
	bk = 0
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, u, l1, l2, l3-bk, l4, l5)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto as
a8:
	bk = S
	goto a9
}
func Fn20014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, av, aw, B, C, D, E, ax, F, G, ay, H, i, j, I int32
	var J, az, K, aA, aB, aC, aD, k, aE, aF, aG, aH, aI, L, l, aJ int32
	var aK, aL, aM, aN, N, O, g, aO, n, o, aP, p, P, d, Q, R int32
	var S, h, e, q, aQ, r, aR, aS, aT, aU, T, s, aV, aW, aX, aY int32
	var U, V, W, aZ, t, X, u, Y, Z, aa, a0, v, ab, w, f, a1 int32
	var a2, a3, ac, ad, ae, af, a4, ag, ah, a5, a6, a7, x, a8, a9, ba int32
	var bb, ai, aj, ak, bc, y, al, z, am, an, ao, bd, A, be, bf, ap int32
	var aq, bg, ar, as, bh, bi, at, bj int32
	_, _, _, _, _ = aF, a5, a9, be, bh
	au = m.G0
	c = au - 128
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < av {
		goto b
	}
	if 9 <= l4 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < 0 {
		goto h
	}
	C = B >> 5
i:
	if 3 <= C {
		goto j
	}
	D = 0
	E = 2147483647
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if F&2 != 0 {
		goto k
	}
	G = ax
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = base.I32_extend16_s(F)
	if H < 0 {
		goto m
	}
	i = H >> 5
n:
	if D < i {
		goto o
	}
	j = i
p:
	I = i - j
	if E < I {
		goto q
	}
	J = I
r:
	m.StepsLeft = b - 1
	az = Fn17128(m, G+j<<1, J)
	a = m.M
	b = m.StepsLeft
	if az <= 1 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	if L < aI {
		goto b
	}
t:
	l = c + 76
	m.StepsLeft = b - 1
	Fn17301(m, l, 10863, 10742, 0, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aK {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 10741
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aL {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = 10741
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N < 0 {
		goto u
	}
	O = N >> 5
v:
	if O <= 0 {
		goto d
	}
	g = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto x
	}
	o = n >> 5
y:
	if uint32(o) <= uint32(g) {
		h = 65535
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto z
	}
	p = aP
A:
	P = p + g<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if d&63488 != 55296 {
		h = d
		goto c
	}
	if d&1024 == 0 {
		goto B
	}
	if g <= 0 {
		h = d
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(P-2))))
	if S&64512 != 55296 {
		h = d
		goto c
	}
	h = d + S<<10 - 56613888
c:
	e = h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	m.StepsLeft = b - 1
	q = Fn17186(m, c+4, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	if base.B2i32(l1 == r)|base.B2i32(g == r) == r {
		goto D
	}
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn17317(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if uint32(e) < 65536 {
		goto F
	}
	T = 2
G:
	s = 0
	m.StepsLeft = b - 1
	aV = Fn17189(m, q, g, T, s, s, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20014(m, aV, l1, c+72, l3, l4+1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = c + 68
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	t = W * 12
	X = W
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = X + 1
	if aZ <= u {
		v = 0
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(U)))
	Z = 12
	aa = t + Z
	a0 = *(*int32)(unsafe.Add(a, uint32(Y+t+Z)))
	if a0 < 0 {
		t = aa
		X = u
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	v = aa + Y
I:
	if v == 0 {
		goto f
	}
	ab = v
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	f = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if f == 0 {
		goto K
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	if uint32(e) <= 65535 {
		goto L
	}
	if 1114111 < uint32(e) {
		goto M
	}
	a3 = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a3)
	ac = e&1023 | -9216
	ad = 8
	ae = 66
N:
	*(*uint16)(unsafe.Add(a, uint32(f+ad))) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ae)
M:
	af = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if ag < af {
		goto O
	}
	ah = ag >> 5
P:
	m.StepsLeft = b - 1
	a5 = Fn17230(m, f, w, af, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	x = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if x != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn17310(m, a7, x, f, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = c + 68
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	y = ak * 12
	al = ak
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = al + 1
	if bc <= z {
		A = 0
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(ai)))
	an = 12
	ao = y + an
	bd = *(*int32)(unsafe.Add(a, uint32(am+y+an)))
	if bd < 0 {
		y = ao
		al = z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	A = ao + am
T:
	if A != 0 {
		ab = A
		goto J
	}
f:
	m.StepsLeft = b - 1
	be = Fn17192(m, q)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if uint32(e) < 65536 {
		goto U
	}
	ap = 2
V:
	aq = ap + g
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ar < 0 {
		goto W
	}
	as = ar >> 5
X:
	if aq < as {
		g = aq
		goto w
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if at == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17303(m, at)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	goto b
h:
	C = aw
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto t
k:
	G = l0 + 6
	goto l
m:
	i = ay
	goto n
o:
	j = D
	goto p
q:
	J = E
	goto r
s:
	m.StepsLeft = b - 1
	K = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aB = Fn17186(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	k = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if k != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn17310(m, aD, k, aB, l3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
Z:
	m.StepsLeft = b - 1
	aF = Fn17186(m, k, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto aa
u:
	O = aN
	goto v
ab:
	m.StepsLeft = b - 1
	bh = Fn17192(m, q)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
e:
	goto ab
x:
	o = aO
	goto y
z:
	p = l0 + 6
	goto A
B:
	Q = g + 1
	if Q == o {
		h = d
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p+Q<<1))))
	if R&64512 != 56320 {
		h = d
		goto c
	}
	e = d<<10 + R - 56613888
	goto C
D:
	m.StepsLeft = b - 1
	aR = Fn17853(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto f
	}
	goto E
F:
	T = 1
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
L:
	ac = e
	ad = 6
	ae = 34
	goto N
O:
	ah = a4
	goto P
Q:
	m.StepsLeft = b - 1
	a9 = Fn17186(m, x, f)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto R
U:
	ap = 1
	goto V
W:
	as = bg
	goto X
}
func Fn20329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, c, ae, af, F, G, r, H, I, ag, j, f, ah, h, ai int32
	var s, aj, t, ak, J, K, al, am, an, L, ao, i, ap, aq, e, d int32
	var ar, N, u, v, w, O, x, y, as, P, at, au, av, aw, z, A int32
	var Q, R, k, l, S, T, ax, n, U, ay, B, o, C, V, W, X int32
	var p, az, Y, aA, Z, aB, aa, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, ab, aO, ac, q int32
	var D, E int64
	_, _ = aA, aC
	g = 0
	ad = m.G0
	c = ad - 320
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < ae {
		q = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if F < 0 {
		goto f
	}
	G = F >> 5
g:
	if 129 <= G {
		goto h
	}
	r = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	H = c + 44
	I = 128
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto i
	}
	f = j >> 5
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah <= 0 {
		goto k
	}
	J = f
l:
	K = J
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(K<<1+r))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	m.StepsLeft = b - 1
	L = Fn17308(m, an, r)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if L != 0 {
		q = L
		goto b
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 55443568
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	i = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	aq = m.G0
	e = aq - 208
	m.G0 = e
	m.StepsLeft = b - 1
	d = Fn17186(m, e+140, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < 0 {
		goto n
	}
	v = u >> 5
o:
	if v <= 0 {
		l = v
		goto c
	}
	w = u
	O = N
	x = g
	y = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w&2 != 0 {
		goto q
	}
	P = as
r:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(P+x))))
	if at == 47 {
		goto s
	}
	z = w
	A = O
t:
	Q = y + 1
	R = base.I32_extend16_s(z)
	if R < 0 {
		goto u
	}
	k = R >> 5
v:
	if Q < k {
		w = z
		O = A
		x = x + 2
		y = Q
		goto p
	}
	if k <= 128 {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
d:
	m.StepsLeft = b - 1
	aC = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.G0 = e + 208
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE == 55443946 {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aF == 55443946 {
		goto y
	}
z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aG == 55443946 {
		goto A
	}
B:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH == 55443946 {
		goto C
	}
D:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aI == 55443946 {
		goto E
	}
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aJ == 55443946 {
		goto G
	}
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aL == 55443946 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	aM = Fn20331(m, aK, c+16, l1, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ab = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO <= ab {
		goto K
	}
	ac = ab
L:
	q = ac
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return q
f:
	G = af
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	q = g
	goto b
i:
	f = ag
	goto j
k:
	if j&1|0 == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	K = f
	goto m
O:
	if base.B2i32(I < f)|base.B2i32(f <= 0) != 0 {
		t = h
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto P
	}
	s = ai
Q:
	if s == h {
		t = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn17129(m, h, s, f)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	t = aj
e:
	m.StepsLeft = b - 1
	ak = Fn17133(m, t, I, f, l2)
	a = m.M
	b = m.StepsLeft
	J = ak
	goto l
M:
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	if h|0 != 0 {
		goto O
	}
	goto N
P:
	s = l1 + 6
	goto Q
a:
	m.StepsLeft = b
	return 0
c:
	S = 0
	T = 129
	ax = m.G0
	n = ax - 16
	m.G0 = n
	U = 0
	if base.B2i32(e == U)|0 == U {
		goto R
	}
S:
	m.G0 = n + 16
	E = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = E
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = Z
	m.StepsLeft = b - 1
	Fn17426(m, ap, e, i, e+204)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if 0 < aa {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	goto d
n:
	v = N
	goto o
q:
	P = d + 6
	goto r
s:
	m.StepsLeft = b - 1
	Fn17226(m, d, y, 58)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = aw
	A = av
	goto t
u:
	k = A
	goto v
R:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if B < 0 {
		goto T
	}
	o = B >> 5
U:
	if S < o {
		goto V
	}
	C = o
W:
	V = o - C
	if l < V {
		goto X
	}
	W = V
Y:
	X = 0
	if X <= l {
		goto Z
	}
	p = X
aa:
	if p <= T {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	aA = Fn17134(m, e, T, p, n+12)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	o = ay
	goto U
V:
	C = S
	goto W
X:
	W = l
	goto Y
Z:
	p = W
	goto aa
ab:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&2 != 0 {
		goto ad
	}
	Y = az
ae:
	m.StepsLeft = b - 1
	Fn17106(m, C<<1+Y, e, p)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	Y = d + 6
	goto ae
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto J
K:
	ac = aM
	goto L
}
func Fn20473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, d, B, C, D, e, E, F, G, f, H, I, J, o, K int32
	var L, N, p, O, P, Q, R, g, S, T, U, V, q, W, X, r int32
	var Y, Z, s, aa, ab, t, ac, ad, h, ae, af, ag, u, ah, ai, i int32
	var aj, ak, al, v, am, an, j, ao, ap, aq, w, ar, as, k, at, au int32
	var av, x, aw, ax, l, ay, az, aA, y, aB, aC, n, aD, aE, aF, aG int32
	var z, aH, aI, aJ int32
	var aK, aL, aM, aN, aO int64
	_, _, _, _, _, _, _, _, _, _, _ = K, W, Y, aa, ac, ah, am, ar, aw, aB, aH
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 != l1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1248))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = 0
	o = 320
	m.StepsLeft = b - 1
	K = Fn17519(m, l0+o, l1+o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+524))
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = N
	p = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if g != 0 {
		goto k
	}
l:
	q = 536
	m.StepsLeft = b - 1
	W = Fn17198(m, l0+q, l1+q)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 1092
	m.StepsLeft = b - 1
	Y = Fn17198(m, l0+r, l1+r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 1156
	m.StepsLeft = b - 1
	aa = Fn17198(m, l0+s, l1+s)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = 600
	m.StepsLeft = b - 1
	ac = Fn17198(m, l0+t, l1+t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = 0
	u = 664
	m.StepsLeft = b - 1
	ah = Fn17198(m, l0+u, l1+u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	v = 728
	m.StepsLeft = b - 1
	am = Fn17198(m, l0+v, l1+v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	if j != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1228)) = 0
	w = 792
	m.StepsLeft = b - 1
	ar = Fn17198(m, l0+w, l1+w)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1232)) = 0
	x = 856
	m.StepsLeft = b - 1
	aw = Fn17198(m, l0+x, l1+x)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
	if l != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+1236)) = 0
	y = 920
	m.StepsLeft = b - 1
	aB = Fn17198(m, l0+y, l1+y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1240))
	if n != 0 {
		goto w
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1240)) = 0
	m.StepsLeft = b - 1
	Fn20469(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = 1024
	m.StepsLeft = b - 1
	aH = Fn17198(m, l0+z, l1+z)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+1016)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0)+1008)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+1000)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+992)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = aO
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+1088))
	*(*int32)(unsafe.Add(a, uint32(l0)+1088)) = aJ
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = U
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, L, i, p, e, N, O, P, q, Q, r, s, R, S int32
	var T, t, j, u, v, w, U, x, k, g, y, V, W, z, h, f int32
	var l, X, Y, Z, A, d, aa, ab, B, ac, C, D, n, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, E, o, an, ao, ap, F, G, aq, H int32
	var ar, as, at, au, av, I int32
	_, _, _, _, _, _, _ = R, ad, ah, al, ao, ar, au
	J = m.G0
	c = J - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < K {
		goto f
	}
	i = 0
	p = l0 >> 31
	e = l0 ^ p - p
	if base.B2i32(l2 == i)|base.B2i32(1000 <= uint32(e))&(base.B2i32(l4 == i)|base.B2i32(59999 < uint32(e))) == i {
		goto g
	}
	if 86400000 <= uint32(e) {
		goto h
	}
	t = 3600000
	j = base.I32_div_u_s(e, t)
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	u = e - j*t
	v = 60000
	w = base.I32_div_u_s(u, v)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	U = base.I32_div_u_s((u-w*v)&65535, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	x = 2
	if l4 != 0 {
		goto i
	}
	k = x
j:
	g = base.B2i32(l3 == 0)
	if uint32(g) < uint32(k) {
		goto k
	}
	f = x
l:
	if 0 <= l0 {
		goto m
	}
	l = 45
	if 3600000 <= uint32(e) {
		d = l
		goto b
	}
	if f == 1 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 0 {
		d = l
		goto b
	}
	if f == 2 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		d = l
		goto b
	}
	if f == 3 {
		d = 43
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto p
	}
	A = 43
q:
	d = A
b:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(d)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if aa&1 != 0 {
		goto r
	}
s:
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if C < B {
		goto t
	}
	D = C >> 5
u:
	n = c + 14
	m.StepsLeft = b - 1
	ad = Fn17189(m, l5, B, D, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.I32_div_u_s(e, int32(36000000))
	ag = af | 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ag)
	m.StepsLeft = b - 1
	ah = Fn17173(m, l5, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = base.I32_rem_u_s(j, int32(10))
	ak = aj | 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ak)
	m.StepsLeft = b - 1
	al = Fn17173(m, l5, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 1 {
		goto c
	}
	E = f - 1
	o = c + 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == 0 {
		goto w
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = base.I32_div_s(F, int32(10))
	aq = G + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aq)
	H = c + 14
	m.StepsLeft = b - 1
	ar = Fn17173(m, l5, H, 0, 1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = F - G*10 + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(at)
	m.StepsLeft = b - 1
	au = Fn17173(m, l5, H, 0, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = E - 1
	if I != 0 {
		E = I
		o = o + 4
		goto v
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn17175(m, l5)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	N = 90
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if O&1 != 0 {
		goto x
	}
y:
	q = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if r < q {
		goto z
	}
	s = r >> 5
A:
	m.StepsLeft = b - 1
	R = Fn17189(m, l5, q, s, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
x:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(P)
	goto y
z:
	s = Q
	goto A
h:
	m.StepsLeft = b - 1
	Fn17175(m, l5)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto c
i:
	k = 1
	goto j
k:
	if l4 != 0 {
		goto B
	}
	y = 8
C:
	V = *(*int32)(unsafe.Add(a, uint32(c+y)))
	if V != 0 {
		h = k
		goto d
	}
	if l3 == 0 {
		goto D
	}
	if l4 != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != 0 {
		goto F
	}
	z = g
G:
	h = z
d:
	f = h + 1
	goto l
B:
	y = 4
	goto C
D:
	h = g
	goto d
E:
	h = g
	goto d
F:
	z = 1
	goto G
m:
	d = 43
	goto b
n:
	d = 43
	goto b
o:
	d = 43
	goto b
p:
	A = 45
	goto q
r:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(ab)
	goto s
t:
	D = ac
	goto u
w:
	an = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(an)
	m.StepsLeft = b - 1
	ao = Fn17173(m, l5, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ai, e, aj, n, H, ak, r, al, I, o, s, J, am, p, an int32
	var t, K, u, ao, L, ap, v, aq, g, w, ar, N, O, as, P, at int32
	var k, f, au, x, q, y, z, av, aw, ax, ay, az, aA, aB, Q, aC int32
	var A, h, aD, i, B, aE, R, S, aF, T, aG, C, l, aH, D, E int32
	var aI, U, aJ, V, aK, j, F, aL, W, X, aM, Y, aN, G, Z, aO int32
	var aa, ab, ac, aP, aQ, aR, ad, aS, aT, ae, aU, d int32
	var af, ag, ah int64
	c = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < c {
		goto l
	}
	H = n >> 5
m:
	if H < 3 {
		d = c
		goto a
	}
	if n&17 != 0 {
		r = 0
		goto c
	}
	if n&2 != 0 {
		r = l0 + 6
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = ak
c:
	al = m.G0
	I = 16
	o = al - I
	m.G0 = o
	s = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	J = 3
	m.StepsLeft = b - 1
	am = Fn18296(m, r, J, 55445724, J, 69632, s, s, o+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = o + I
	if am != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < p {
		goto n
	}
	K = t >> 5
o:
	if uint32(K) < 4 {
		d = c
		goto a
	}
	u = l0 + 6
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t&2 != 0 {
		goto p
	}
	L = ao
q:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	switch ap - 43 {
	case 0:
		goto d
	default:
		d = c
	case 2:
		goto r
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
l:
	H = aj
	goto m
n:
	K = an
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	v = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	g = aq
	w = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N < 0 {
		goto t
	}
	O = N >> 5
u:
	if O <= g {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn17209(m, l0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn18225(m, as, 10)
	a = m.M
	b = m.StepsLeft
	if P < 0 {
		goto e
	}
	af = base.I64_extend_i32_u(P) + base.I64_extend_i32_s(w)*10
	if af <= 2147483647 {
		g = g + 1
		w = base.I32_wrap_i64(af)
		goto s
	}
	k = -1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x < 0 {
		goto v
	}
	q = x >> 5
w:
	if f == q {
		goto x
	}
	if base.B2i32(1 < uint32(f-5))|base.B2i32(uint32(q) <= uint32(f)) != 0 {
		d = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x&2 != 0 {
		goto y
	}
	Q = aB
z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+Q))))
	if aC != 58 {
		d = c
		goto a
	}
	A = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	if A == q {
		d = c
		goto a
	}
	h = e + 12
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aD
	B = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if R < 0 {
		goto B
	}
	S = R >> 5
C:
	if S <= i {
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn17209(m, l0, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn18225(m, aF, 10)
	a = m.M
	b = m.StepsLeft
	if T < 0 {
		goto g
	}
	ag = base.I64_extend_i32_u(T) + base.I64_extend_i32_s(B)*10
	if ag <= 2147483647 {
		i = i + 1
		B = base.I32_wrap_i64(ag)
		goto A
	}
	C = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l-A != 2 {
		d = c
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if D < 0 {
		goto D
	}
	E = D >> 5
E:
	if E <= l {
		goto b
	}
	if uint32(E) <= uint32(l) {
		d = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto F
	}
	U = aI
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+U))))
	if aJ != 58 {
		d = c
		goto a
	}
	V = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aK
	F = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto I
	}
	X = W >> 5
J:
	if X <= j {
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn17209(m, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn18225(m, aM, 10)
	a = m.M
	b = m.StepsLeft
	if Y < 0 {
		goto i
	}
	ah = base.I64_extend_i32_u(Y) + base.I64_extend_i32_s(F)*10
	if ah <= 2147483647 {
		j = j + 1
		F = base.I32_wrap_i64(ah)
		goto H
	}
	G = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z-V != 2 {
		d = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aa < 0 {
		goto K
	}
	ab = aa >> 5
L:
	if ab <= Z {
		goto b
	}
	d = c
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto d
p:
	L = u
	goto q
e:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	k = w
	goto f
t:
	O = ar
	goto u
M:
	k = -1
	goto f
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = 60
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = base.B2i32(aS < 24) & base.B2i32(aT < ae) & base.B2i32(aU < ae)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	goto b
N:
	ac = 100
	aP = base.I32_rem_s(k, ac)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = base.I32_div_s(aQ, ac)
	ad = aR
	goto k
v:
	q = au
	goto w
x:
	if 10 < uint32(f) {
		d = c
		goto a
	}
	y = int32(1) << (uint(f) % 32)
	if y&96 != 0 {
		goto b
	}
	if y&384 != 0 {
		goto N
	}
	if y&1536 == 0 {
		d = c
		goto a
	}
	z = 100
	av = base.I32_rem_s(k, z)
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = base.I32_div_s(aw, z)
	ay = base.I32_rem_s(ax, z)
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = base.I32_div_s(az, int32(10000))
	ad = aA
	goto k
y:
	Q = u
	goto z
g:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	C = B
	goto h
B:
	S = aE
	goto C
O:
	C = -1
	goto h
D:
	E = aH
	goto E
F:
	U = u
	goto G
i:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == aN {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	G = F
	goto j
I:
	X = aL
	goto J
P:
	G = -1
	goto j
K:
	ab = aO
	goto L
}
func Fn20981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bU, aH, aI, c, g, bV, X, Y, bW, Z, aJ, h, aK, aL, aM, w int32
	var i, aa, bX, ab, aN, bY, aO, ac, I, aP, bZ, ad, ae, b0, af, aQ int32
	var j, aR, aS, aT, x, aU, J, k, b1, aV, aW, b2, ag, ah, b3, ai int32
	var aX, l, aY, aZ, a0, y, u, aj, b4, ak, a1, b5, a2, a3, a4, al int32
	var z, am, a5, b6, an, ao, b7, ap, a6, n, a7, a8, a9, A, ba, K int32
	var o, b8, bb, bc, b9, aq, ar, ca, as, bd, p, be, bf, bg, B, v int32
	var at, cb, au, bh, bi, bj, cc, bk, bl, F, G, L, N, P, cd, Q int32
	var bm, av, aw, ce, bn, ax, bo, H, bp, R, cf, bq, br, O, f, cg int32
	var bs, bt, ch, ay, az, ci, aA, bu, q, bv, bw, bx, C, d, by, cj int32
	var bz, ck, cl, cm, S, bA, cn, co, bB, r, cp, bC, bD, cq, aB, aC int32
	var cr, aD, bE, s, bF, bG, bH, D, e, bI, cs, bJ, ct, cu, cv, T int32
	var bK, cw, cx, bL, cy, aE, aF, cz, aG, bM, t, bN, bO, bP, E, bQ int32
	var U, V, cA, bR, bS, bT, W int32
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aH < 0 {
		goto s
	}
	aI = aH >> 5
t:
	if 0 < aI {
		goto u
	}
	bT = l2
v:
	W = bT - l2
k:
	m.StepsLeft = b
	return W
s:
	aI = bU
	goto t
u:
	c = l2
	g = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if X < 0 {
		goto x
	}
	Y = X >> 5
y:
	if uint32(Y) <= uint32(g) {
		w = 65535
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X&2 != 0 {
		goto z
	}
	Z = bW
A:
	aJ = Z + g<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if h&63488 != 55296 {
		w = h
		goto a
	}
	if h&1024 == 0 {
		goto B
	}
	if g <= 0 {
		w = h
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ-2))))
	if aM&64512 != 55296 {
		w = h
		goto a
	}
	w = h + aM<<10 - 56613888
a:
	i = w
C:
	aa = 0
	if i < aa {
		ab = aa
		goto o
	}
	if uint32(i) <= 255 {
		goto D
	}
	if 27 < uint32(i-8206) {
		ab = aa
		goto o
	}
	ab = base.B2i32(uint32(i-8232) < 4294967272)
o:
	aN = ab
E:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aO < 0 {
		goto F
	}
	ac = aO >> 5
G:
	if uint32(i) < 65536 {
		goto H
	}
	I = 2
I:
	if aN != 0 {
		goto J
	}
	bL = -1
	if ac <= c {
		W = bL
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aE < 0 {
		goto K
	}
	aF = aE >> 5
L:
	if uint32(aF) <= uint32(c) {
		E = 65535
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aE&2 != 0 {
		goto M
	}
	aG = cz
N:
	bM = aG + c<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if t&63488 != 55296 {
		E = t
		goto b
	}
	if t&1024 == 0 {
		goto O
	}
	if c <= 0 {
		E = t
		goto b
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bM-2))))
	if bP&64512 != 55296 {
		E = t
		goto b
	}
	E = t + bP<<10 - 56613888
b:
	bQ = E
P:
	if bQ != i {
		W = bL
		goto k
	}
	U = I + g
	V = I + c
p:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bR < 0 {
		goto Q
	}
	bS = bR >> 5
R:
	if U < bS {
		c = V
		g = U
		goto w
	}
	bT = V
	goto v
x:
	Y = bV
	goto y
z:
	Z = l0 + 6
	goto A
B:
	aK = g + 1
	if aK == Y {
		w = h
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(Z+aK<<1))))
	if aL&64512 != 56320 {
		w = h
		goto a
	}
	i = h<<10 + aL - 56613888
	goto C
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))))
	aN = int32(uint32(bX)>>2) & 1
	goto E
F:
	ac = bY
	goto G
H:
	I = 1
	goto I
J:
	aP = 0
	if ac <= c {
		L = c
		N = g
		P = aP
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ad < 0 {
		goto S
	}
	ae = ad >> 5
T:
	if uint32(ae) <= uint32(c) {
		x = 65535
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad&2 != 0 {
		goto U
	}
	af = b0
V:
	aQ = af + c<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if j&63488 != 55296 {
		x = j
		goto c
	}
	if j&1024 == 0 {
		goto W
	}
	if c <= 0 {
		x = j
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aQ-2))))
	if aT&64512 != 55296 {
		x = j
		goto c
	}
	x = j + aT<<10 - 56613888
c:
	aU = x
X:
	if aU != i {
		L = c
		N = g
		P = aP
		goto l
	}
	J = I + c
	k = I + g
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aV < 0 {
		goto Y
	}
	aW = aV >> 5
Z:
	if k == aW {
		F = J
		G = k
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ag < 0 {
		goto aa
	}
	ah = ag >> 5
ab:
	if uint32(ah) <= uint32(k) {
		y = 65535
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag&2 != 0 {
		goto ac
	}
	ai = b3
ad:
	aX = ai + k<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if l&63488 != 55296 {
		y = l
		goto e
	}
	if l&1024 == 0 {
		goto ae
	}
	if k <= 0 {
		y = l
		goto e
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aX-2))))
	if a0&64512 != 55296 {
		y = l
		goto e
	}
	y = l + a0<<10 - 56613888
e:
	u = y
af:
	aj = 0
	if u < aj {
		ak = aj
		goto q
	}
	if uint32(u) <= 255 {
		goto ag
	}
	if 27 < uint32(u-8206) {
		ak = aj
		goto q
	}
	ak = base.B2i32(uint32(u-8232) < 4294967272)
q:
	a1 = ak
ah:
	if a1 == 0 {
		F = J
		G = k
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a2 < 0 {
		goto ai
	}
	a3 = a2 >> 5
aj:
	if a3 <= J {
		F = J
		G = k
		goto d
	}
	if uint32(u) < 65536 {
		goto ak
	}
	a4 = 2
al:
	al = a4
	z = J
	am = k
	a5 = u
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if an < 0 {
		goto an
	}
	ao = an >> 5
ao:
	if uint32(ao) <= uint32(z) {
		A = 65535
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an&2 != 0 {
		goto ap
	}
	ap = b7
aq:
	a6 = ap + z<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if n&63488 != 55296 {
		A = n
		goto f
	}
	if n&1024 == 0 {
		goto ar
	}
	if z <= 0 {
		A = n
		goto f
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if a9&64512 != 55296 {
		A = n
		goto f
	}
	A = n + a9<<10 - 56613888
f:
	ba = A
as:
	if ba != a5 {
		F = z
		G = am
		goto d
	}
	K = al + z
	o = al + am
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bb < 0 {
		goto at
	}
	bc = bb >> 5
au:
	if o == bc {
		F = K
		G = o
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aq < 0 {
		goto av
	}
	ar = aq >> 5
aw:
	if uint32(ar) <= uint32(o) {
		B = 65535
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq&2 != 0 {
		goto ax
	}
	as = ca
ay:
	bd = as + o<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if p&63488 != 55296 {
		B = p
		goto g
	}
	if p&1024 == 0 {
		goto az
	}
	if o <= 0 {
		B = p
		goto g
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bd-2))))
	if bg&64512 != 55296 {
		B = p
		goto g
	}
	B = p + bg<<10 - 56613888
g:
	v = B
aA:
	at = 0
	if v < at {
		au = at
		goto r
	}
	if uint32(v) <= 255 {
		goto aB
	}
	if 27 < uint32(v-8206) {
		au = at
		goto r
	}
	au = base.B2i32(uint32(v-8232) < 4294967272)
r:
	bh = au
aC:
	if bh == 0 {
		F = K
		G = o
		goto d
	}
	bi = 1
	if uint32(v) < 65536 {
		goto aD
	}
	bj = 2
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bk < 0 {
		goto aF
	}
	bl = bk >> 5
aG:
	if K < bl {
		al = bj
		z = K
		am = o
		a5 = v
		goto am
	}
	L = K
	N = o
	P = bi
l:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q&2 != 0 {
		goto aH
	}
	bm = cd
aI:
	if Q&17 != 0 {
		goto aJ
	}
	av = bm
aK:
	aw = av + N<<1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q < 0 {
		goto aL
	}
	bn = Q >> 5
aM:
	ax = bn - N
	if ax <= 0 {
		O = aw
		goto j
	}
	bo = 1
	H = aw
	bp = ax + bo
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if 256 <= uint32(R) {
		goto aO
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[68]))))
	if cf&4 == 0 {
		O = H
		goto j
	}
aP:
	bq = 1
	br = bp - bq
	if bq < br {
		H = H + 2
		bp = br
		goto aN
	}
	O = aw + ax<<(uint(bo)%32)
j:
	f = L
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bs < 0 {
		goto aR
	}
	bt = bs >> 5
aS:
	if f < bt {
		goto aT
	}
aU:
	bB = -1
	if (P^bB)&base.B2i32(L == f) != 0 {
		W = bB
		goto k
	}
	r = (O - av) >> 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bC < 0 {
		goto aW
	}
	bD = bC >> 5
aX:
	if bD <= r {
		U = r
		V = f
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aB < 0 {
		goto aY
	}
	aC = aB >> 5
aZ:
	if uint32(aC) <= uint32(r) {
		D = 65535
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB&2 != 0 {
		goto a0
	}
	aD = cr
a1:
	bE = aD + r<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if s&63488 != 55296 {
		D = s
		goto h
	}
	if s&1024 == 0 {
		goto a2
	}
	if r <= 0 {
		D = s
		goto h
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bE-2))))
	if bH&64512 != 55296 {
		D = s
		goto h
	}
	D = s + bH<<10 - 56613888
h:
	e = D
a3:
	if uint32(e) < 65536 {
		goto a4
	}
	bI = 2
a5:
	if uint32(e) <= 55295 {
		goto a6
	}
	if uint32(e) <= 65535 {
		goto a7
	}
	if 1114111 < uint32(e) {
		T = 5364
		goto m
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[69]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+cu<<1)+uint32(_consts[70]))))
	T = e&31 + cv<<2
m:
	bK = 1
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(bK)%32))+uint32(_consts[70]))))
	cx = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[71])))
	if cx&bK != 0 {
		r = bI + r
		goto aV
	}
	U = r
	V = f
	goto p
S:
	ae = bZ
	goto T
U:
	af = l1 + 6
	goto V
W:
	aR = c + 1
	if aR == ae {
		x = j
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(af+aR<<1))))
	if aS&64512 != 56320 {
		x = j
		goto c
	}
	aU = j<<10 + aS - 56613888
	goto X
d:
	L = F
	N = G
	P = 1
	goto l
Y:
	aW = b1
	goto Z
aa:
	ah = b2
	goto ab
ac:
	ai = l0 + 6
	goto ad
ae:
	aY = k + 1
	if aY == ah {
		y = l
		goto e
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aY<<1))))
	if aZ&64512 != 56320 {
		y = l
		goto e
	}
	u = l<<10 + aZ - 56613888
	goto af
ag:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[68]))))
	a1 = int32(uint32(b4)>>2) & 1
	goto ah
ai:
	a3 = b5
	goto aj
ak:
	a4 = 1
	goto al
an:
	ao = b6
	goto ao
ap:
	ap = l1 + 6
	goto aq
ar:
	a7 = z + 1
	if a7 == ao {
		A = n
		goto f
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+a7<<1))))
	if a8&64512 != 56320 {
		A = n
		goto f
	}
	ba = n<<10 + a8 - 56613888
	goto as
at:
	bc = b8
	goto au
av:
	ar = b9
	goto aw
ax:
	as = l0 + 6
	goto ay
az:
	be = o + 1
	if be == ar {
		B = p
		goto g
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(as+be<<1))))
	if bf&64512 != 56320 {
		B = p
		goto g
	}
	v = p<<10 + bf - 56613888
	goto aA
aB:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[68]))))
	bh = int32(uint32(cb)>>2) & 1
	goto aC
aD:
	bj = bi
	goto aE
aF:
	bl = cc
	goto aG
aH:
	bm = l0 + 6
	goto aI
aJ:
	av = 0
	goto aK
aL:
	bn = ce
	goto aM
aO:
	if uint32((R-8234)&65535) < 65508 {
		O = H
		goto j
	}
	if 24 <= uint32((R-8208)&65535) {
		goto aP
	}
	O = H
	goto j
aR:
	bt = cg
	goto aS
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ay < 0 {
		goto a8
	}
	az = ay >> 5
a9:
	if uint32(az) <= uint32(f) {
		C = 65535
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ay&2 != 0 {
		goto ba
	}
	aA = ci
bb:
	bu = aA + f<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if q&63488 != 55296 {
		C = q
		goto i
	}
	if q&1024 == 0 {
		goto bc
	}
	if f <= 0 {
		C = q
		goto i
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bu-2))))
	if bx&64512 != 55296 {
		C = q
		goto i
	}
	C = q + bx<<10 - 56613888
i:
	d = C
bd:
	if uint32(d) < 65536 {
		goto be
	}
	by = 2
bf:
	if uint32(d) <= 55295 {
		goto bg
	}
	if uint32(d) <= 65535 {
		goto bh
	}
	if 1114111 < uint32(d) {
		S = 5364
		goto n
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[69]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cl<<1)+uint32(_consts[70]))))
	S = d&31 + cm<<2
n:
	bA = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(bA)%32))+uint32(_consts[70]))))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[71])))
	if co&bA != 0 {
		f = by + f
		goto aQ
	}
	goto aU
a8:
	az = ch
	goto a9
ba:
	aA = l1 + 6
	goto bb
bc:
	bv = f + 1
	if bv == az {
		C = q
		goto i
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aA+bv<<1))))
	if bw&64512 != 56320 {
		C = q
		goto i
	}
	d = q<<10 + bw - 56613888
	goto bd
be:
	by = 1
	goto bf
bg:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[70]))))
	S = d&31 + cj<<2
	goto n
bh:
	if uint32(d) < 56320 {
		goto bi
	}
	bz = 0
bj:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bz)+uint32(_consts[70]))))
	S = d&31 + ck<<2
	goto n
bi:
	bz = 640
	goto bj
aW:
	bD = cp
	goto aX
aY:
	aC = cq
	goto aZ
a0:
	aD = l0 + 6
	goto a1
a2:
	bF = r + 1
	if bF == aC {
		D = s
		goto h
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aD+bF<<1))))
	if bG&64512 != 56320 {
		D = s
		goto h
	}
	e = s<<10 + bG - 56613888
	goto a3
a4:
	bI = 1
	goto a5
a6:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[70]))))
	T = e&31 + cs<<2
	goto m
a7:
	if uint32(e) < 56320 {
		goto bk
	}
	bJ = 0
bl:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+bJ)+uint32(_consts[70]))))
	T = e&31 + ct<<2
	goto m
bk:
	bJ = 640
	goto bl
K:
	aF = cy
	goto L
M:
	aG = l1 + 6
	goto N
O:
	bN = c + 1
	if bN == aF {
		E = t
		goto b
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aG+bN<<1))))
	if bO&64512 != 56320 {
		E = t
		goto b
	}
	bQ = t<<10 + bO - 56613888
	goto P
Q:
	bS = cA
	goto R
}
func Fn21708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, k, t, l, u, j, v, w, n, x, y, o, p, q, r int32
	var z, A, B, c, C, D, E, d, F, G, e, H, I, f, J, K int32
	var L, g, N, O, P, h, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac int64
	s = m.G0
	i = s - 16
	m.G0 = i
	k = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != k {
		goto d
	}
	j = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	x = Fn715(m, j, i+12, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	o = n
	p = j
	q = 9
f:
	r = 0
	m.StepsLeft = b - 1
	Fn691(m, q, o, r, r, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn18195(m, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch B {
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
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8448050, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		o = 0
		p = 0
		q = k
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	goto c
l:
	m.StepsLeft = b - 1
	h = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ac = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	S = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	goto b
k:
	m.StepsLeft = b - 1
	g = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ab = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = P
	goto b
j:
	m.StepsLeft = b - 1
	f = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aa = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	goto b
i:
	m.StepsLeft = b - 1
	e = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Y = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	goto b
h:
	m.StepsLeft = b - 1
	d = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+22)) = X
	goto b
g:
	m.StepsLeft = b - 1
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	U = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	E = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	goto b
}
func Fn21877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, e, N, f, O, g, P, h, Q, i, R, j int32
	var S, k, T, l, U, n, V, o, W, p, X, q, Y, r, Z, s int32
	var aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z, ah, A int32
	var ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H, ap, I int32
	var aq, ar int32
	switch l0 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4699(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	goto a
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ao == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if am == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto b
	}
	goto a
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ak == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto b
	}
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ai == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ag == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto b
	}
	goto a
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		goto b
	}
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto b
	}
	goto a
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto b
	}
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto b
	}
	goto a
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto b
	}
	goto a
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto b
	}
	goto a
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if L == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto b
	}
	goto a
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return
}
func Fn21979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	o := m.StepsLeft
	b := m.M
	var G, k, t, H, p, a, i, q, j, u, v, r, I, f, w, J int32
	var K, c, x, l, y, z, n, A, B, C, s, D, L, N, O, P int32
	var g, h, E, F, d, e int32
	G = m.G0
	k = G - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = t + H
	a = l2
	i = t
c:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	if base.B2i32(uint32(p) <= uint32(i))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(a)) == 0 {
		goto d
	}
	v = a
	r = i
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p - r
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = k + 16
	m.StepsLeft = o
	return (v - l2) >> 2
a:
	a = d + 4
	i = e
	goto c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	f = i + 2
	w = 1
	J = int32(*(*uint16)(unsafe.Add(b, uint32(I<<(uint(w)%32))+uint32(_consts[85]))))
	K = int32(*(*uint16)(unsafe.Add(b, uint32(j<<(uint(w)%32))+uint32(_consts[86]))))
	c = J + K
	if uint32(c) <= 137 {
		goto g
	}
	if uint32(c-10434) <= 281 {
		goto h
	}
	if uint32(c-1128) <= 93 {
		goto i
	}
	if 7807 < uint32(c) {
		goto j
	}
k:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[87]))))
	g = a
	h = N
b:
	if h != 0 {
		goto l
	}
	E = -1
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = E
	d = g
	e = f
	goto a
d:
	q = i + 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = base.I32_extend8_s(j)
	if 0 <= u {
		goto n
	}
	if uint32((u+95)&255) <= 62 {
		goto o
	}
	if q != p {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	v = a + 4
	r = p
	goto e
n:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	d = a
	e = q
	goto a
o:
	*(*int32)(unsafe.Add(b, uint32(a))) = j + 65216
	d = a
	e = q
	goto a
p:
	if base.B2i32(base.B2i32(j == 160)|base.B2i32(uint32(j-253) < 3) == 0)&base.B2i32(j != 128) != 0 {
		goto q
	}
	F = q
r:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	d = a
	e = F
	goto a
j:
	if uint32(c-8272) <= 375 {
		goto s
	}
	if uint32(c-10716) <= 387 {
		goto t
	}
	if 1879 < uint32(c-8836) {
		goto p
	}
	g = a
	h = c + 48508
	goto b
g:
	switch c - 31 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	switch c - 80 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if c == 60 {
		goto z
	}
	if c != 137 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	d = a
	e = f
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	d = a
	e = f
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	d = a
	e = f
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	d = a
	e = f
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	d = a
	e = f
	goto a
v:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	d = a
	e = f
	goto a
u:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	d = a
	e = f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 0
	x = k + 12
	if uint32(c-10434) <= 281 {
		goto A
	}
	C = 0
B:
	s = C
C:
	D = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if D == 0 {
		g = a
		h = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	g = a + 4
	h = s
	goto b
A:
	if base.B2i32(c != 10596)&base.B2i32(9 < uint32(c-10598)) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(x))) = 0
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[88]))))
	if 57344 < uint32(n) {
		goto E
	}
	A = n
F:
	if 61440 < uint32(n) {
		goto G
	}
	B = A
H:
	C = B
	goto B
D:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[88]))))
	if 57344 < uint32(l) {
		goto I
	}
	y = l
J:
	if 61440 < uint32(l) {
		goto K
	}
	z = y
L:
	*(*int32)(unsafe.Add(b, uint32(x))) = z
	s = 8419
	goto C
I:
	y = l | 983040
	goto J
K:
	z = l | 65536
	goto L
E:
	A = n | 983040
	goto F
G:
	B = n | 65536
	goto H
i:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[89]))))
	g = a
	h = L
	goto b
s:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[90]))))
	g = a
	h = O
	goto b
t:
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[91]))))
	g = a
	h = P
	goto b
l:
	E = h
	goto m
q:
	F = f
	goto r
}
func Fn22079(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var U, f, V, W, X, r, e, s, c, K, Y, h, L, Z, aa, ab int32
	var t, E, F, b, i, ac, ad, ae, u, af, ag, j, ah, ai, aj, v int32
	var G, ak, N, al, am, an, H, k, ao, ap, aq, w, O, P, l, ar int32
	var as, at, x, au, av, n, aw, ax, ay, y, I, az, z, aA, aB, aC int32
	var J, aD, o, aE, aF, aG, A, Q, R, p, aH, aI, aJ, B, aK, aL int32
	var C, aM, aN, S, T, q, aO, aP, aQ, D, aR, a, aS, aT int32
	U = 0
	f = l0 + l1
	V = l0
	W = U
	X = U
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = V
	e = W
	s = X
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = r + 4
	K = s
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = c - 4
	if uint32(Y) < uint32(f) {
		goto o
	}
	a = K ^ 1
a:
	m.StepsLeft = d
	return a & 1
l:
	r = aS
	e = aT
	s = 1
	goto b
o:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(Y))))
	if K&1 != 0 {
		goto p
	}
	if h == 38 {
		goto q
	}
	aR = 0
	if uint32((h-32)&255) < 95 {
		c = c + 1
		K = aR
		goto n
	}
	a = aR
	goto a
p:
	L = c - 3
	Z = h - 65
	if uint32(Z&255) < 26 {
		t = Z
		goto c
	}
	if uint32((h-97)&255) <= 25 {
		goto r
	}
	aa = 255
	if uint32((h-48)&aa) <= 9 {
		goto s
	}
	ab = h - 43
	if 2 < uint32(ab&255) {
		t = aa
		goto c
	}
	t = int32(base.Ui32(int32(16531262)) >> (uint(ab<<3&248) % 32))
c:
	E = t & 255
	if 252 <= uint32(E) {
		goto t
	}
	b = 0
	if L == f {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(g, uint32(L))))
	ac = i - 65
	if uint32(ac&255) < 26 {
		u = ac
		goto d
	}
	if uint32((i-97)&255) <= 25 {
		goto u
	}
	ad = 255
	if uint32((i-48)&ad) <= 9 {
		goto v
	}
	ae = i - 43
	if 2 < uint32(ae&255) {
		u = ad
		goto d
	}
	u = int32(base.Ui32(int32(16531262)) >> (uint(ae<<3&248) % 32))
d:
	af = u & 255
	if 251 < uint32(af) {
		a = b
		goto a
	}
	ag = c - 2
	if ag == f {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(g, uint32(ag))))
	ah = j - 65
	if uint32(ah&255) < 26 {
		v = ah
		goto e
	}
	if uint32((j-97)&255) <= 25 {
		goto w
	}
	ai = 255
	if uint32((j-48)&ai) <= 9 {
		goto x
	}
	aj = j - 43
	if 2 < uint32(aj&255) {
		v = ai
		goto e
	}
	v = int32(base.Ui32(int32(16531262)) >> (uint(aj<<3&248) % 32))
e:
	G = v & 255
	if 251 < uint32(G) {
		a = b
		goto a
	}
	ak = af<<4 | E<<10
	N = ak | int32(uint32(G)>>2)
	al = base.B2i32(N&64512 == 56320)
	if e|al != 0 {
		goto y
	}
	am = base.B2i32(N == 38) | base.B2i32(uint32((N-127)&65535) < 65441)
z:
	if am == 0 {
		a = b
		goto a
	}
	an = c - 1
	if an == f {
		a = b
		goto a
	}
	H = (e ^ -1) & base.B2i32(53 < uint32(E)) & base.B2i32(uint32(ak) < 56320)
	k = int32(*(*uint8)(unsafe.Add(g, uint32(an))))
	ao = k - 65
	if uint32(ao&255) < 26 {
		w = ao
		goto f
	}
	if uint32((k-97)&255) <= 25 {
		goto A
	}
	ap = 255
	if uint32((k-48)&ap) <= 9 {
		goto B
	}
	aq = k - 43
	if 2 < uint32(aq&255) {
		w = ap
		goto f
	}
	w = int32(base.Ui32(int32(16531262)) >> (uint(aq<<3&248) % 32))
f:
	O = w & 255
	if 252 <= uint32(O) {
		goto C
	}
	if c == f {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	ar = l - 65
	if uint32(ar&255) < 26 {
		x = ar
		goto g
	}
	if uint32((l-97)&255) <= 25 {
		goto D
	}
	as = 255
	if uint32((l-48)&as) <= 9 {
		goto E
	}
	at = l - 43
	if 2 < uint32(at&255) {
		x = as
		goto g
	}
	x = int32(base.Ui32(int32(16531262)) >> (uint(at<<3&248) % 32))
g:
	au = x & 255
	if 251 < uint32(au) {
		a = b
		goto a
	}
	av = c + 1
	if av == f {
		a = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(g, uint32(av))))
	aw = n - 65
	if uint32(aw&255) < 26 {
		y = aw
		goto h
	}
	if uint32((n-97)&255) <= 25 {
		goto F
	}
	ax = 255
	if uint32((n-48)&ax) <= 9 {
		goto G
	}
	ay = n - 43
	if 2 < uint32(ay&255) {
		y = ax
		goto h
	}
	y = int32(base.Ui32(int32(16531262)) >> (uint(ay<<3&248) % 32))
h:
	I = y & 255
	if 251 < uint32(I) {
		a = b
		goto a
	}
	az = 65535
	z = (O<<8 | G<<14 | au<<2 | int32(uint32(I)>>4)) & az
	aA = base.B2i32(z&64512 == 56320)
	if H|aA != 0 {
		goto H
	}
	aB = base.B2i32(z == 38) | base.B2i32(uint32((z-127)&az) < 65441)
I:
	if aB == 0 {
		a = b
		goto a
	}
	aC = c + 2
	if aC == f {
		a = b
		goto a
	}
	J = (H ^ -1) & base.B2i32(55295 < uint32(z)) & base.B2i32(uint32(z) < 56320)
	aD = c + 3
	o = int32(*(*uint8)(unsafe.Add(g, uint32(aC))))
	aE = o - 65
	if uint32(aE&255) < 26 {
		A = aE
		goto i
	}
	if uint32((o-97)&255) <= 25 {
		goto J
	}
	aF = 255
	if uint32((o-48)&aF) <= 9 {
		goto K
	}
	aG = o - 43
	if 2 < uint32(aG&255) {
		A = aF
		goto i
	}
	A = int32(base.Ui32(int32(16531262)) >> (uint(aG<<3&248) % 32))
i:
	Q = A & 255
	if 252 <= uint32(Q) {
		goto L
	}
	if aD == f {
		a = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(g, uint32(c+3))))
	aH = p - 65
	if uint32(aH&255) < 26 {
		B = aH
		goto j
	}
	if uint32((p-97)&255) <= 25 {
		goto M
	}
	aI = 255
	if uint32((p-48)&aI) <= 9 {
		goto N
	}
	aJ = p - 43
	if 2 < uint32(aJ&255) {
		B = aI
		goto j
	}
	B = int32(base.Ui32(int32(16531262)) >> (uint(aJ<<3&248) % 32))
j:
	aK = B & 255
	if 251 < uint32(aK) {
		a = b
		goto a
	}
	aL = 65535
	C = (Q<<6 | I<<12 | aK) & aL
	aM = base.B2i32(C&64512 == 56320)
	if J|aM != 0 {
		goto O
	}
	aN = base.B2i32(C == 38) | base.B2i32(uint32((C-127)&aL) < 65441)
P:
	if aN == 0 {
		a = b
		goto a
	}
	aS = c + 4
	aT = (J ^ -1) & base.B2i32(55295 < uint32(C)) & base.B2i32(uint32(C) < 56320)
	goto l
r:
	t = h - 71
	goto c
s:
	t = h + 4
	goto c
t:
	F = 0
	if (e|base.B2i32(253 < uint32(E)))&1 == F {
		r = L
		e = F
		s = F
		goto b
	}
	a = F
	goto a
u:
	u = i - 71
	goto d
v:
	u = i + 4
	goto d
w:
	v = j - 71
	goto e
x:
	v = j + 4
	goto e
y:
	am = e & al
	goto z
A:
	w = k - 71
	goto f
B:
	w = k + 4
	goto f
C:
	P = 0
	if H|(base.B2i32(G&3 != P)|base.B2i32(253 < uint32(O))) == P {
		r = c
		e = P
		s = b
		goto b
	}
	a = b
	goto a
D:
	x = l - 71
	goto g
E:
	x = l + 4
	goto g
F:
	y = n - 71
	goto h
G:
	y = n + 4
	goto h
H:
	aB = H & aA
	goto I
J:
	A = o - 71
	goto i
K:
	A = o + 4
	goto i
L:
	R = 0
	if J|(base.B2i32(I&15 != R)|base.B2i32(253 < uint32(Q))) == R {
		r = aD
		e = R
		s = b
		goto b
	}
	a = b
	goto a
M:
	B = p - 71
	goto j
N:
	B = p + 4
	goto j
O:
	aN = J & aM
	goto P
q:
	S = 0
	T = c - 3
	if T == f {
		a = S
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(g, uint32(T))))
	aO = q - 65
	if uint32(aO&255) < 26 {
		D = aO
		goto k
	}
	if uint32((q-97)&255) <= 25 {
		goto Q
	}
	aP = 255
	if uint32((q-48)&aP) <= 9 {
		goto R
	}
	aQ = q - 43
	if 2 < uint32(aQ&255) {
		D = aP
		goto k
	}
	D = int32(base.Ui32(int32(16531262)) >> (uint(aQ<<3&248) % 32))
k:
	switch D&255 - 252 {
	case 0:
	default:
		aS = T
		aT = e
		goto l
	case 3:
		a = S
		goto a
	}
	V = c - 2
	W = e
	X = S
	goto m
Q:
	D = q - 71
	goto k
R:
	D = q + 4
	goto k
}
func Fn22271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, am, c, h, O, an, r, ao, ap, P, Q, aq, R, s, t, ar int32
	var as, S, T, at, l, U, V, u, au, av, W, X, aw, i, v, ax int32
	var ay, Y, Z, az, w, x, y, z, aA, aB, aa, aC, aD, ab, ac, ad int32
	var d, e, f, n, aE, ae, aF, aG, o, p, af, ag, ah, ai, aH, A int32
	var B, C, aI, D, aj, ak, aJ, q, aK, E, F, aL, aM, G, H, aN int32
	var aO, aP, I, J, j, k, K, aQ, aR, L, aS, aT, N, aU, aV, al int32
	g = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-6) <= 4294967290 {
		goto i
	}
	r = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto j
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn708(m, r, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q == 0 {
		o = r
		p = P
		goto c
	}
	R = Q
k:
	s = 1
	if h == s {
		goto l
	}
	t = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 6 {
		goto m
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn708(m, t, S)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if T == 0 {
		o = t
		p = S
		goto c
	}
	l = T
n:
	U = 2
	V = 9076799
	if uint32(h) < 3 {
		d = U
		e = g
		f = V
		goto b
	}
	u = l0 + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if au == 6 {
		goto o
	}
	W = 3
	m.StepsLeft = b - 1
	X = Fn708(m, u, W)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if X == 0 {
		o = u
		p = W
		goto c
	}
	i = X
p:
	if h == 3 {
		d = U
		e = i
		f = V
		goto b
	}
	v = l0 + 96
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ax == 6 {
		goto q
	}
	Y = 4
	m.StepsLeft = b - 1
	Z = Fn708(m, v, Y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Z == 0 {
		o = v
		p = Y
		goto c
	}
	w = Z
r:
	x = w + 16
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h != 5 {
		d = y
		e = i
		f = x
		goto b
	}
	z = l0 + 112
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aA == 4 {
		goto s
	}
	aa = 5
	m.StepsLeft = b - 1
	aC = Fn715(m, z, c+12, aa)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		d = y
		e = i
		f = x
		goto b
	}
	ab = 9
	ac = z
	ad = aa
t:
	af = ab
	ag = ac
	ah = ad
	ai = 0
u:
	m.StepsLeft = b - 1
	Fn691(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if k == 0 {
		L = j
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ == 0 {
		L = j
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	L = base.B2i32(aR&223 != 81) & j
f:
	aS = *(*int32)(unsafe.Add(a, _consts[92]))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	N = Fn22258(m, R, aS, I, L, K, J, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aV&64 != 0 {
		goto v
	}
	al = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto d
g:
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	D = -52
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = D + 4
	if aj == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aJ != aI {
		D = aj
		goto x
	}
	q = ak
z:
	if q == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = 57524880
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = 57524880
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto F
	}
G:
	aO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	I = F
	J = A
	j = base.B2i32(aP&223 != 81)
	k = B
	K = C
	goto e
c:
	af = 9
	ag = o
	ah = p
	ai = 4
	goto u
b:
	if l == 0 {
		A = d
		B = e
		C = f
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn22196(m, l, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(ae == 0)|base.B2i32(n == 55508304) != 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aF == 0 {
		goto h
	}
	I = n
	J = d
	j = s
	k = e
	K = f
	goto e
i:
	O = 1
	m.StepsLeft = b - 1
	Fn690(m, O, 5)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		ab = O
		ac = g
		ad = g
		goto t
	}
a:
	m.StepsLeft = b
	return
j:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	R = ap
	goto k
l:
	A = 2
	B = g
	C = 9076799
	goto g
m:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	l = as
	goto n
o:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	i = av
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ay
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	d = y
	e = i
	f = x
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 16
	m.StepsLeft = b - 1
	Fn698(m, 2, 8655583, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
y:
	q = 0
	goto z
A:
	I = 56190080
	J = A
	j = s
	k = B
	K = C
	goto e
C:
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if aL != aK {
		E = E + 4
		goto B
	}
	goto D
F:
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if aN != aM {
		G = G + 4
		goto E
	}
	goto G
v:
	al = 6
	goto w
}
func Fn22859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, E, b, f, F, g, G, H, r, I, J, K, h, L, N, s int32
	var O, P, i, Q, R, t, S, T, U, u, e, j, V, W, X, Y int32
	var v, Z, aa, ab, w, ac, ad, x, y, z, ae, k, af, A, ag, l int32
	var ah, B, ai, aj, ak, al, am, an, ao, C, D, n, o, p, q, ap int32
	d = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	base.MemoryFill(m, b+16, d, int32(64))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-6) <= 4294967291 {
		goto i
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch G - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	r = 1
	m.StepsLeft = c - 1
	I = Fn722(m, g, b+52, b+48, r)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	n = g
	o = 28
	p = r
	q = 9
e:
	m.StepsLeft = c - 1
	Fn691(m, q, p, 0, o, n)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	Fn690(m, 2, 5)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		n = d
		o = d
		p = d
		q = 1
		goto e
	}
a:
	m.StepsLeft = c
	return
c:
	if f == 2 {
		e = d
		goto d
	}
	h = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto l
	}
	s = 3
	m.StepsLeft = c - 1
	O = Fn715(m, h, b+12, s)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		C = h
		D = s
		goto f
	}
m:
	if uint32(f) < 4 {
		e = d
		goto d
	}
	i = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto n
	}
	t = 4
	m.StepsLeft = c - 1
	S = Fn715(m, i, b+56, t)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		C = i
		D = t
		goto f
	}
o:
	if f != 5 {
		e = d
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U != 1 {
		goto p
	}
	u = 0
q:
	e = u
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if V == 0 {
		goto r
	}
	v = j - 88
	m.StepsLeft = c - 1
	Z = Fn22843(m, v)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x <= 0 {
		goto t
	}
	y = x - 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if e == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if z&65280 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if A&65280 != 0 {
		goto v
	}
w:
	B = b + 16
	m.StepsLeft = c - 1
	ai = Fn22844(m, B, v, base.B2i32(l2 != 0))
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto c
f:
	n = C
	o = d
	p = D
	q = 9
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto o
p:
	u = l0 + 112
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	m.StepsLeft = c - 1
	Fn4523(m, 0, 8754682, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = c - 1
	Fn698(m, 1, 8968300, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac != 0 {
		y = -1
		goto u
	}
	m.StepsLeft = c - 1
	Fn703(m, 1)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	goto w
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ak != 0 {
		goto y
	}
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if am != 0 {
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	m.StepsLeft = c - 1
	Fn4700(m, B)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = c - 1
	Fn4700(m, b+32)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn23409(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ao, d, ap, O, aq, h, ar, as, P, Q, at, R, au, r, e int32
	var s, av, aw, S, T, ax, t, u, v, w, ay, c, x, az, U, aA int32
	var aB, aC, aD, f, V, W, aE, aF, y, z, aG, X, A, Y, i, j int32
	var aH, Z, aI, aJ, aa, B, ab, C, k, l, aK, aL, aM, aN, ac, aO int32
	var ad, aP, aQ, D, E, aR, ae, F, af, n, o, aS, ag, aT, aU, ah int32
	var G, ai, H, aj, aV, aW, aX, aY, p, I, aZ, a0, a1, ak, J, a2 int32
	var K, a3, L, a4, N, a5, al, am, an, a6, g, a7, a8, a9 int32
	_, _, _, _ = aC, aE, aP, aX
	q = 0
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto o
	}
	h = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ar - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn708(m, h, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if Q == 0 {
		goto r
	}
	R = Q
s:
	r = R
	e = 0
t:
	s = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto u
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn708(m, s, S)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if T != 0 {
		c = T
		goto d
	}
	t = 4
	u = s
	v = S
	w = 9
e:
	m.StepsLeft = b - 1
	Fn691(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn3263(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if U != 0 {
		f = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	aC = Fn545(m, aB, 0, 8426019, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	O = 2
	m.StepsLeft = b - 1
	Fn690(m, O, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		t = 0
		u = q
		v = q
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
q:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	r = q
	e = au
	goto t
r:
	t = 34
	u = h
	v = P
	w = 9
	goto e
p:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	R = as
	goto s
u:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	c = aw
	goto d
f:
	V = f + 88
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto w
	}
	y = W
x:
	z = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z+(aG|y)<<2)))
	if X == -1 {
		goto g
	}
	A = X + z
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Y == c {
		C = A
		goto h
	}
	i = A
	j = Y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aH != y) != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != aI {
		goto i
	}
	m.StepsLeft = b - 1
	aJ = Fn24540(m, j+16, c+16, Z)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		C = i
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aa == -1 {
		goto g
	}
	B = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab != c {
		i = B
		j = ab
		goto y
	}
	C = B
h:
	k = C
z:
	if k != 0 {
		goto A
	}
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	m.StepsLeft = b - 1
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == 0 {
		goto B
	}
	D = ad
C:
	E = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E+(aR|D)<<2)))
	if ae == -1 {
		goto k
	}
	F = ae + E
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if af == c {
		H = F
		goto l
	}
	n = F
	o = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aS != D) != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != aT {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn24540(m, o+16, c+16, ag)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		H = n
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah == -1 {
		goto k
	}
	G = ah + E
	ai = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ai != c {
		n = G
		o = ai
		goto D
	}
	H = G
l:
	aj = H
E:
	if aj != 0 {
		p = 0
		goto c
	}
j:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aW = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	aX = Fn545(m, aW, 0, 8425798, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = az
	goto f
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4700(m, I+32)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
	ak = 262
G:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = ak
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = L
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if a4&64 != 0 {
		goto n
	}
	N = L
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a5 + 1
	al = 262
J:
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = al
	am = x - 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	g = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(x-12))) = f
	goto b
w:
	m.StepsLeft = b - 1
	aE = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aF
	goto x
g:
	k = 0
	goto z
A:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aK&4 == 0 {
		p = l
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aL != f {
		goto j
	}
	p = l
	goto c
B:
	m.StepsLeft = b - 1
	aP = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aQ
	goto C
k:
	aj = 0
	goto E
F:
	ak = 6
	goto G
n:
	al = 6
	goto J
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	K = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = K
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if a3&64 == 0 {
		N = K
		goto I
	}
	goto n
K:
	m.StepsLeft = b - 1
	Fn23410(m, an)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	goto N
}
func Fn23853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, f, n, x, S, y, h, T, p, z, A, B, U, C, q int32
	var V, D, W, d, o, r, X, Y, E, Z, aa, s, F, G, H, ab int32
	var I, t, ac, J, ad, K, L, i, j, k, l, ae, e, g, af, ag int32
	var ah, N, ai, aj, ak, al, am, an, u, ao, ap, aq, ar, as, at, au int32
	var O, av, aw, v, ax, P, ay, Q, az, aA, w, aB, aC, aD, aE int32
	_, _, _, _, _ = am, ao, aq, as, au
	c = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967291 {
		goto g
	}
	y = l0 + 48
	h = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != h {
		goto h
	}
	if n == 1 {
		e = c
		g = c
		goto b
	}
	p = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		d = c
		goto e
	}
	q = C
j:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = q + 16
	m.StepsLeft = b - 1
	W = Fn24553(m, D)
	a = m.M
	b = m.StepsLeft
	if V == W {
		d = D
		goto e
	}
	L = 2
k:
	i = L
	j = p
	k = 17
	l = h
d:
	m.StepsLeft = b - 1
	Fn691(m, l, i, 0, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = *(*int32)(unsafe.Add(a, _consts[96]))
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	N = Fn99(m, af, 8617300, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn23851(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto l
	}
	am = 57625504
	an = *(*int32)(unsafe.Add(a, _consts[98]))
	u = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = u
	ao = 57625492
	ap = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = u
	aq = 57625508
	ar = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = u
	as = 57625512
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	au = 57625500
	O = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = 1
	av = *(*int32)(unsafe.Add(a, uint32(N)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	v = Fn5854(m, 15519, 15520, av, g, e, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = an
	*(*int32)(unsafe.Add(a, _consts[99])) = ap
	*(*int32)(unsafe.Add(a, _consts[100])) = ar
	*(*int32)(unsafe.Add(a, _consts[101])) = at
	*(*int32)(unsafe.Add(a, _consts[102])) = O
	if O == 0 {
		goto m
	}
n:
	if v == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = 0
	m.StepsLeft = b - 1
	aB = Fn738(m, l1, aA, w, w, w)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5828(m, v)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
g:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, 4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		i = c
		j = c
		k = c
		l = x
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	i = 1
	j = y
	k = 14
	l = h
	goto d
e:
	o = 0
	if uint32(n) < 3 {
		e = d
		g = o
		goto b
	}
	r = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	Z = Fn715(m, r, f+12, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	i = E
	j = r
	k = 0
	l = h
	goto d
i:
	if z == 1 {
		d = c
		goto e
	}
	A = 2
	m.StepsLeft = b - 1
	B = Fn708(m, p, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		q = B
		goto j
	}
	L = A
	goto k
f:
	if n != 4 {
		e = d
		g = o
		goto b
	}
	s = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 6 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I == 0 {
		e = d
		g = o
		goto b
	}
	t = I
s:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = t + 16
	m.StepsLeft = b - 1
	ad = Fn24553(m, J)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		e = d
		g = J
		goto b
	}
	K = 4
t:
	i = K
	j = s
	k = 17
	l = h
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto f
r:
	if F == 1 {
		e = d
		g = o
		goto b
	}
	G = 4
	m.StepsLeft = b - 1
	H = Fn708(m, s, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		t = H
		goto s
	}
	K = G
	goto t
l:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8655548, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[103])) = 1
	goto n
o:
	P = 0
	m.StepsLeft = b - 1
	Fn4523(m, P, 8552717, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD-16))) = v
	goto c
}
func Fn24269(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, V, b, q, r, s, j, B, C, W, X, Y, Z, t, D, E int32
	var F, g, e, G, aa, k, ab, ac, u, ad, ae, af, H, v, ag, ah int32
	var l, ai, aj, w, I, J, K, f, d, h, n, ak, al, am, L, N int32
	var an, O, x, ao, ap, aq, ar, P, o, as, Q, at, au, R, S, y int32
	var T, z, U, av, A, aw, ax, ay, az, aA, p int32
	var aB int64
	_ = Y
	i = 0
	V = m.G0
	b = V - 400
	m.G0 = b
	q = i
	r = i
	s = i
	j = i
	B = -1
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch B - 1 {
	case 0:
		K = q
		f = r
		d = s
		h = j
		goto e
	case 1:
		F = q
		g = r
		e = s
		goto f
	default:
	}
	C = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if W != 1 {
		p = C
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if X != 0 {
		p = C
		goto b
	}
	Y = 57623760
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	t = b + 192
	*(*int32)(unsafe.Add(a, _consts[34])) = t
	D = b + 8
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 400
	m.StepsLeft = c
	return p
l:
	*(*int32)(unsafe.Add(a, _consts[34])) = d
	p = Q
	goto b
c:
	p = -1
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[34])) = d
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	goto c
a:
	au = int32(m.ExcTag)
	aB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = c
	return 0
e:
	if K != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	n = b + 368
	m.StepsLeft = c - 1
	ak = Fn4707(m, n, b+15)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if am == 1 {
		goto p
	}
	Q = ak
q:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	m.StepsLeft = c - 1
	Fn4700(m, b+368)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
f:
	if F == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
	goto c
s:
	F = 0
	g = l1 + 13
	e = Z
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = 0
	m.StepsLeft = c - 1
	Fn3258(m, H, ag, ah, b+368, l, l, l, l)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	if aj == 0 {
		goto c
	}
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[34])) = w
	I = b + 8
	J = 0
	if 0|base.B2i32(I == J) == J {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = k
	v = k
	goto g
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if aa&4 == 0 {
		H = G
		v = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	m.StepsLeft = c - 1
	k = Fn5017(m)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	base.MemoryCopy(m, k, ac, int32(156))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
	goto h
u:
	K = 0
	f = g
	d = e
	h = v
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if L == 10 {
		goto v
	}
	O = n
	x = L
w:
	switch x {
	case 0:
		P = 8620802
		goto i
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = c - 1
	ar = Fn686(m, x)
	a = m.M
	c = m.StepsLeft
	o = ar
d:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c - 1
	Fn4525(m, 8775170, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = -1
	goto q
v:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	x = an
	goto w
i:
	o = P
	goto d
y:
	P = 8667596
	goto i
x:
	o = 8681743
	goto d
z:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	o = aq + 16
	goto d
n:
	R = int32(aB)
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	T = b + 8
	z = 0
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(U == z)|base.B2i32(T == z) == z {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if A != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn24341(m, y, S)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == T {
		goto D
	}
	A = 0
E:
	goto B
D:
	A = U
	goto E
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+388))
	q = S
	r = aw
	s = ax
	j = ay
	B = A
	goto j
}
