package p121

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p115"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, g, o, p, q, e, h, i, j, f, d, r, s, t int32
	var u, v, k, w, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if n&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	e = q
	h = g + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == p {
		goto b
	}
	if o != j {
		e = e + 4
		h = i
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto e
	}
	if f&1 != 0 {
		goto f
	}
	if f&268435456 != 0 {
		goto g
	}
	d = 8478797
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 16
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	m.StepsLeft = b - 1
	Fn4517(m, k, 8827947, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = 8451589
	goto a
f:
	d = 8732389
	goto a
g:
	d = 8605205
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn281(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, i, j, k, l, n, f, h, e, o, p, q, r int32
	var s, t int64
	_, _ = l, q
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+196))
	s = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	l = Fn792(m, l0, k, d+-16, 129, g, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if f != 0 {
		goto c
	}
d:
	m.G0 = b - -64
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	switch f - 13 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		e = 12
		goto a
	}
	e = int32(1) << (uint(f) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	q = Fn792(m, l0, p, d+-32, 129, 0, d+-56)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
f:
	e = 1022
	goto a
e:
	e = 2097152
	goto a
}
func Fn317(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var h, u, i, j, a, B, k, c, C, l, d, D, n, e, E, o int32
	var p, v, b, F, w, x, y, G, g, q, r, z, H, A, s, t int32
	_, _, _, _ = B, C, D, E
	h = l0 + 20
	u = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	i = h + u<<2
	j = i - 4
	a = *(*int32)(unsafe.Add(f, uint32(j)))
	B = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = 16
	} else {
		k = 0
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	C = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	D = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	E = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		v = 32
	} else {
		v = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = v
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if uint32(b) <= 10 {
		if uint32(h) < uint32(j) {
			F = *(*int32)(unsafe.Add(f, uint32(i-8)))
			w = F
		} else {
			w = 0
		}
		x = 11 - b
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(w)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if 2 <= u {
			y = i - 8
			G = *(*int32)(unsafe.Add(f, uint32(y)))
			g = G
			q = y
		} else {
			g = 0
			q = j
		}
		r = b - 11
		if r == 0 {
			s = g
			t = a
		} else {
			z = 43 - b
			if uint32(h) < uint32(q) {
				H = *(*int32)(unsafe.Add(f, uint32(q-4)))
				A = H
			} else {
				A = 0
			}
			s = int32(int64(g<<(uint(r)%32)) | int64(int32(uint32(A)>>(uint(z)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(g)>>(uint(z)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn911(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, j, n, h, o, k, l, p, q, e, f, r, s, t, c int32
	var u, v, w, i int32
	var x, y int64
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g <= 0 {
		h = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == d {
		h = d
		goto b
	}
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	o = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if o != 0 {
		goto e
	}
	k = 300
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	if 0 < l {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	f = p - q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= 0 {
		i = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r+s, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto j
	}
	if c <= 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + c
	w = 46009568
	y = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, _consts[8])) = y + base.I64_extend_i32_u(c)
	e = e + c
	f = f - c
	goto i
c:
	base.MemoryCopy(m, d, j, g)
	goto d
a:
	m.StepsLeft = b
	return i
e:
	k = 408
	goto f
g:
	x = *(*int64)(unsafe.Add(a, _consts[8]))
	if base.I64_extend_i32_u(l) < x {
		i = 0
		goto a
	}
	goto h
j:
	m.StepsLeft = b
	return 0
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, C, D, E, e, h, k, f, F, q, r, c, l, s, G, t int32
	var o, H, u, v, i, n, w, I, x, g, y, d, J, z, A, K int32
	var B, L, j, N, O int32
	_ = C
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(p) <= 5119 {
		goto e
	}
	e = p
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	F = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	q = h
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn23699(m, q, F, r)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto b
	}
	l = h - c + e
	if f < l {
		goto h
	}
	s = l
i:
	m.StepsLeft = a - 1
	G = Fn23700(m, k, c, s)
	b = m.M
	a = m.StepsLeft
	if G|0&base.B2i32(l < f) == 0 {
		goto b
	}
	t = 1
	q = c + t
	r = l - t
	goto g
e:
	m.StepsLeft = a - 1
	C = Fn911(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = E
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	if g == 0 {
		goto j
	}
	y = 5119
	if uint32(y) <= uint32(g) {
		goto k
	}
	d = g
l:
	if d != 0 {
		goto m
	}
n:
	z = l1 + d
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(A)
	if c == A {
		j = d
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(z-1))))
	if K != 13 {
		j = d
		goto c
	}
	B = d - 1
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+B))) = uint8(L)
	j = B
c:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = N - j
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = O + j
	m.StepsLeft = a
	return j
o:
	if c == 0 {
		goto p
	}
	o = c - h
	if l2 == 0 {
		g = o
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	u = h
	v = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn23699(m, u, H, v)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	n = h - i + e
	if f < n {
		goto r
	}
	w = n
s:
	m.StepsLeft = a - 1
	I = Fn23700(m, k, i, w)
	b = m.M
	a = m.StepsLeft
	if I|1&base.B2i32(n < f) == 0 {
		goto d
	}
	x = 1
	u = i + x
	v = n - x
	goto q
b:
	goto o
h:
	s = f
	goto i
p:
	g = e
	goto a
t:
	if i == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	g = o
	goto a
d:
	goto t
r:
	w = f
	goto s
j:
	m.StepsLeft = a
	return 0
k:
	d = y
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, l1, J, d)
	goto n
}
func Fn971(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, d, I, f, q, g, J, K, r, e, i, k, L, s, t int32
	var N, O, P, Q, R, S, T, U, V, u, W, c, X, Y, Z, aa int32
	var ab, v, l, w, n, x, y, o, z, A, B, ac, j, C, ad, ae int32
	var D, af, ag, E, p, ah, ai, F, G, aj int64
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	m.StepsLeft = b - 1
	d = Fn1003(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	f = h + 8
	q = 0
	D = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if base.B2i32(D == 0) == q {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if J != 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if af != 1 {
		u = 0
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = W
a:
	if c != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = 0
	l = ab
	F = 0
	w = 0
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	n = 0
	G = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if G == 0 {
		j = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if x == 0 {
		j = n
		goto b
	}
	y = base.I32_wrap_i64(G)
	o = y<<4 + x + 8
	z = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A <= 0 {
		j = n
		goto b
	}
	B = o - 16
	aj = *(*int64)(unsafe.Add(a, uint32(o-24)))
	if l0 <= aj {
		o = B
		z = A
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0 - ac
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if l != 0 {
		goto l
	}
	C = 8821103
m:
	m.StepsLeft = b - 1
	ad = Fn5039(m, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
		m.G0 = h + 16
		m.StepsLeft = b
		return d
	}
d:
	m.StepsLeft = b
	return 0
c:
	c = u
	goto a
n:
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	if l0 < ag {
		goto h
	}
	r = base.I32_wrap_i64(D) - 1
	E = *(*int64)(unsafe.Add(a, uint32(g+r<<3)))
	if l0 < E {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if N != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	P = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R-1))))
	c = P + S*20
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if g != 0 {
		goto n
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	K = Fn963(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = K
	goto a
q:
	ah = *(*int64)(unsafe.Add(a, uint32(g+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
	u = T + V*20
	goto c
o:
	e = q
	i = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto q
	}
	k = int32(uint32(e+i) >> 1)
	p = *(*int64)(unsafe.Add(a, uint32(g+k<<3)))
	L = base.B2i32(l0 < p)
	if l0 < p {
		goto s
	}
	s = i
t:
	if l0 < p {
		goto u
	}
	t = k
v:
	e = t
	i = s
	goto r
s:
	s = k
	goto t
u:
	t = e
	goto v
p:
	m.StepsLeft = b - 1
	O = Fn963(m, l1, l0, f)
	a = m.M
	b = m.StepsLeft
	c = O
	goto a
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z
	l = X + Y
	F = ai
	w = aa
	goto j
l:
	C = l
	goto m
}
func Fn1061(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, g, d, r, s, A, e, B, t, f, h, i, j, u, k int32
	var l, n, o, C, D, v, w, p, E, F, x int32
	var q, G, y int64
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch g - 45 {
	case 0, 2:
		goto a
	case 1:
		goto e
	default:
	}
	if base.B2i32(g == 9)|base.B2i32(g == 32) != 0 {
		goto a
	}
e:
	d = 1
	r = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((r&223-65)&255) <= 25 {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn5038(m, 1, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	t = d - 1
	if t != 0 {
		goto h
	}
i:
	f = 9510432
	q = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	x = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	c = x
	goto d
g:
	s = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	A = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	d = d + 1
	r = A
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, e, c, t)
	goto i
k:
	m.StepsLeft = a - 1
	i = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	if e == h {
		goto l
	}
	if uint32(i) < uint32(j) {
		goto m
	}
	u = j
n:
	k = e
	l = h
	n = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto p
	}
	o = 1
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[9]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[9]))))
	if v == w {
		k = k + o
		l = l + o
		n = n - o
		goto o
	}
	p = v - w
c:
	if p == 0 {
		goto q
	}
	y = q
r:
	f = f + 12
	q = y
	goto j
l:
	p = 0
	goto c
m:
	u = i
	goto n
p:
	p = i - j
	goto c
q:
	E = *(*int32)(unsafe.Add(b, uint32(f+4)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	G = int64(*(*int32)(unsafe.Add(b, uint32(f+8))))
	y = G
	goto r
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn691(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1087(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1184(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn690(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[10]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn691(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1087(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1187(m, d, e, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn690(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[10]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1193(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, f, g, c, l, n, e, o, p, h, i, q, r, s, t int32
	var u, v, w, j, x int32
	var y, z, A, B, C int64
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f - 8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e-20)))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int64)(unsafe.Add(a, uint32(j)+176))
	m.StepsLeft = b - 1
	Fn977(m, j, C)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1154(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(e-16)))
	m.StepsLeft = b - 1
	Fn979(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	h = e - 16
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		goto i
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	s = Fn5039(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(B)
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(e-16)))
	m.StepsLeft = b - 1
	Fn978(m, c, y)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[11]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn691(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1087(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1193(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn690(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[11]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, h, c, d, o, i, p, q, r, j, e, f, s, k, t int32
	var g int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto f
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(t)
	g = f
	goto a
c:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	q = Fn1166(m, u)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	c = Fn23713(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(p)
	g = d
	goto a
b:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, i, h, c)
	goto j
g:
	base.MemoryCopy(m, k, j, e)
	goto h
}
func Fn1260(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, d, E, F, G, e, H, I int32
	_, _, _, _, _, _, _ = j, p, u, y, B, E, H
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1261(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4595(m, l1, 8432405, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1261(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4595(m, l1, 8440373, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1261(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4595(m, l1, 8738968, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1262(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4595(m, l1, 8618779, 8, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	m.StepsLeft = a - 1
	B = Fn4595(m, l1, 8507494, 11, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+25)))
	if D != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	E = Fn4595(m, l1, 8670346, 18, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if G != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	H = Fn4595(m, l1, 8670378, 16, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	d = 3
	goto c
d:
	e = 3
	goto e
}
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, a int32
	b = 1
	switch base.I32_rotl(l1, int32(28)) {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
		a = b
	}
a:
	return a
c:
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto e
	}
	e = 0
f:
	if base.B2i32(uint32(l0-32) < 55264)|e != 0 {
		a = b
		goto a
	}
	a = base.B2i32(uint32(l0-65536) < 4294967294) & base.B2i32(uint32(l0-57344) < 1056768)
	goto a
d:
	if base.B2i32(l0 != 11)&base.B2i32(uint32(l0-9) < 5)|(base.B2i32(uint32(l0-32) < 95)|base.B2i32(uint32(l0-160) < 55136)) != 0 {
		a = b
		goto a
	}
	d = 65534
	if base.B2i32(l0&d == d)|base.B2i32(uint32(l0-1114112) < 4293910528) != 0 {
		a = 0
		goto a
	}
	return base.B2i32(uint32(l0-65008) < 4294967264)
b:
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto g
	}
	c = 0
h:
	if base.B2i32(uint32(l0-32) < 95)|c|base.B2i32(uint32(l0-160) < 55136) != 0 {
		a = b
		goto a
	}
	return base.B2i32(uint32(l0-57344) < 1056768)
g:
	c = base.B2i32(uint32(l0) <= 13)
	goto h
e:
	e = base.B2i32(uint32(l0) <= 13)
	goto f
}
func Fn1471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, c, w, h, i, x, d, y, j, k, l, n, o, z int32
	var p, q, A, r, s, t, e, f, B, C int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto f
	}
	if l1 != 1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if v != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w == 0 {
		goto c
	}
	h = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	if x == 0 {
		p = h
		q = i
		goto d
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn1327(m, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	if r != 0 {
		goto g
	}
	s = 15
h:
	if r != 0 {
		goto i
	}
	t = 8896042
j:
	e = t
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn654(m, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	if j != 0 {
		goto m
	}
	k = 15
n:
	if j != 0 {
		goto o
	}
	l = 8896042
p:
	e = l
	f = k
	goto a
q:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if z != 0 {
		e = n
		f = o
		goto a
	}
	p = n
	q = o
	goto d
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		goto q
	}
	goto l
m:
	k = 8
	goto n
o:
	l = 8662083
	goto p
g:
	s = 8
	goto h
i:
	t = 8662083
	goto j
}
func Fn1550(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, o, h, x, y, z, p, A, B, C, d, q, D, E, P int32
	var r, i, F, e, s, G, H, j, t, u, I, J, Q, v, k, K int32
	var f, w, L, N, g, l, n, R, S, T, U, V int32
	O = m.G0
	c = O - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	h = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.I32_rotr(o&h, x) | base.I32_rotr(o, y)&h
	z = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_rotr(z&h, x) | base.I32_rotr(z, y)&h
	p = 9682832
	A = 56
	B = int32(uint32(o)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	d = C - B
	q = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	D = 3
	E = q + d<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = E
	P = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = P + base.B2i32(uint32(E) < uint32(q)) + int32(uint32(d)>>29)
	r = int32(uint32(q)>>(uint(D)%32)) & 63
	i = 64 - r
	if uint32(d) < uint32(i) {
		s = 0
		G = r
	} else {
		F = l1 + 28
		if i != 0 {
			base.MemoryCopy(m, r+F, p, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1552(m, l1, F)
		b = m.M
		a = m.StepsLeft
		e = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(d) <= uint32(e+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1552(m, l1, p+e)
			b = m.M
			a = m.StepsLeft
			e = e - -64
			continue
			break
		}
		s = e
		G = 0
	}
	H = d - s
	if H != 0 {
		base.MemoryCopy(m, l1+G+28, p+s, H)
	} else {
	}
	j = 8
	t = c + j
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	I = 64
	J = u + I
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = J
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = Q + base.B2i32(uint32(J) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	k = I - v
	if uint32(j) < uint32(k) {
		w = 0
		L = v
	} else {
		K = l1 + 28
		if k != 0 {
			base.MemoryCopy(m, v+K, t, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1552(m, l1, K)
		b = m.M
		a = m.StepsLeft
		f = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(f+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1552(m, l1, t+f)
			b = m.M
			a = m.StepsLeft
			f = f - -64
			continue
			break
		}
		w = f
		L = 0
	}
	N = j - w
	if N != 0 {
		base.MemoryCopy(m, l1+L+28, t+w, N)
	} else {
	}
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 20 {
			l = l0 + g
			n = l1 + g
			R = int32(*(*uint8)(unsafe.Add(b, uint32(n)+3)))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(R)
			S = int32(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
			*(*uint8)(unsafe.Add(b, uint32(l+1))) = uint8(S)
			T = *(*int32)(unsafe.Add(b, uint32(n)))
			U = int32(uint32(T) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l+2))) = uint8(U)
			V = *(*int32)(unsafe.Add(b, uint32(n)))
			*(*uint8)(unsafe.Add(b, uint32(l+3))) = uint8(V)
			g = g + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn1572(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, o, y, z, A, B, C, p, q, g, r, h, i int32
	var j, D, E, s, F, t int32
	var e, f, k, l, n, G, u, v int64
	d = 0
	e = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn3256(m, x, o, y, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 10 {
		goto c
	}
	p = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn4521(m, D, 8643303, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 8
	u = e
f:
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = s
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	t = 8
	v = e
	goto g
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C + 8
	goto d
e:
	r = 8
	if uint32(r) <= uint32(g) {
		goto h
	}
	h = g
i:
	j = q + 16
	k = e
	n = e
	i = j
	f = k
	l = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == base.I64_extend_i32_u(h)<<3 {
		s = h
		u = l
		goto f
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	k = f + 8
	n = G<<(uint(f)%64) + l
	i = j
	f = k
	l = n
	goto j
h:
	h = r
	goto i
}
func Fn1656(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, i, u, j, g, v, w, k, l, x, n, o, p, q, y int32
	var d, r, c, z, A, e, f, B, s, C int32
	h = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != h {
		goto c
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, g, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	n = k
	o = g
	p = 9
	q = 4
e:
	m.StepsLeft = a - 1
	Fn691(m, p, n, 0, q, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	c = Fn5030(m, r&-8+24)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = A + 15
	f = c + 16
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 17 <= e+1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(C)
	m.StepsLeft = a
	return
c:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	d = w
	goto b
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e+d))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(B)
	s = 1
	e = e - s
	f = f + s
	goto f
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, y, e, z, A, n, o, B, p, c, C, D, q, r int32
	var E, s, f, F, t, u, v, G, H, I, w, x, g, h, i, j int32
	var J int32
	k = 0
	l = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d) <= uint32(l) {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, e, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		w = n
		x = e
		goto c
	}
	p = o
g:
	c = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	q = 2
	m.StepsLeft = a - 1
	r = Fn708(m, c, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		w = q
		x = c
		goto c
	}
	s = r
i:
	f = d - 2
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if F&8 != 0 {
		goto j
	}
	u = 16
	if f != 0 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = a - 1
	G = Fn1577(m, p+u, s+u, f, v, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -3 {
		goto m
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn690(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = k
		h = l
		i = k
		j = 0
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	g = w
	h = 9
	i = x
	j = 4
	goto b
f:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	p = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	s = D
	goto i
j:
	if f != 0 {
		goto n
	}
	t = 2
o:
	g = t
	h = 10
	i = c
	j = 0
	goto b
n:
	t = d
	goto o
k:
	v = l0 + 80
	goto l
m:
	m.StepsLeft = a - 1
	Fn24009(m, 8984405)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, d, k, s, l, t, n, u, v, c, o, p, q, w, e int32
	var x, y, z, A, B, C, f, g, h, i, D, E, F int32
	var G int64
	j = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	o = 1
	p = 6
	q = 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		f = p
		g = c
		h = q
		i = o
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 7 {
		goto b
	}
	f = p
	g = c
	h = q
	i = o
c:
	m.StepsLeft = b - 1
	Fn691(m, h, i, 0, f, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn1823(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1821(m, d, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = 0
		g = j
		h = k
		i = j
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
}
func Fn1898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, u, b, v, k, w, l, x, y, n, z, A, o, e, p, q int32
	var f, g, h, i, j, B, r, C, s, t, D, E int32
	_ = D
	d = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	if v != 2 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x != 7 {
		goto d
	}
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	z = Fn726(m, n, b+80, b+60, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn691(m, g, h, i, j, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	r = b + 60
	m.StepsLeft = a - 1
	Fn727(m, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1899(m, y, s, r, t, l1, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
}
func Fn1900(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, u, b, v, k, w, l, x, y, n, z, A, o, e, p, q int32
	var f, g, h, i, j, B, r, C, s, t, D, E int32
	_ = D
	d = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	if v != 2 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x != 7 {
		goto d
	}
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	z = Fn726(m, n, b+80, b+60, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn691(m, g, h, i, j, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	r = b + 60
	m.StepsLeft = a - 1
	Fn727(m, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1899(m, y, s, r, l1, t, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, j, o, k, g, p, d, q, h, e, r, l, s, t, c int32
	var u, v, w, x, y, f int32
	if l2&64 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	j = Fn4626(m, n, l1)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	k = o
f:
	if k != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if q == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn5038(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
i:
	if c == 0 {
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	v = Fn4599(m, g, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		f = c
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if x == 1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	f = 0
j:
	m.G0 = d + 16
	if f == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	m.StepsLeft = b
	return -1
e:
	k = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	m.StepsLeft = b
	return -1
h:
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	e = Fn23725(m, h)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	l = 0
	if base.B2i32(r&3 == l)|base.B2i32(h == l) != 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), h)
c:
	c = e
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return -1
}
func Fn2031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, C, q, D, r, E, F, s, G, d, H int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto c
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto f
	}
	j = 9
g:
	if i != 0 {
		goto h
	}
	k = 14
i:
	l = h
	n = j
	o = k
	p = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = C - 4
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	s = Fn5003(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn690(m, f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	r = 0
	m.StepsLeft = b - 1
	Fn4521(m, r, 8755035, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, n, b, e, o, p, q, r, s, f, t, j, u, v, g, k int32
	var w, h, x, l, y, d int32
	var z, A int64
	i = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	if base.B2i32(l1 == i)|base.B2i32(l2 == i) != 0 {
		d = 2
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	f = base.B2i32(s != 0)
b:
	if f != 1 {
		goto e
	}
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t|32 != 118 {
		goto c
	}
	d = 1
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
e:
	d = 10
	goto a
c:
	j = b + 96
	base.MemoryFill(m, j, int32(0), int32(44))
	u = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u)
	v = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(v)
	g = l2 - l1
	if 39 < uint32(g) {
		d = 1
		goto a
	}
	k = j | 3
	if g != 0 {
		goto f
	}
g:
	w = 93
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(w)
	m.StepsLeft = c - 1
	h = Fn2300(m, b+12, b+96, g+b+100)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if h != 0 {
		d = h
		goto a
	}
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	Fn2301(m, b+12)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	d = h
	goto a
f:
	base.MemoryCopy(m, k, l1, g)
	goto g
d:
	m.StepsLeft = c
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto i
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, c, e, l, n, f, o, p, h, q, g, i, r, s, t int32
	var u, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 127 {
		goto e
	}
	if c&-128 == 63360 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) < uint32(g+i) {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = j
	goto c
j:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto j
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(c)
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(c)
	goto b
g:
	m.StepsLeft = b
	return 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+i, h, g)
	goto i
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, L, w, x, l, i, n, o, y, z, p, A, B, C, D int32
	var E, F, N, G, q, r, H, e, s, I, O, f, t, g, J, P int32
	var d, Q, j, u, R, h, v, K, S int32
	m.StepsLeft = a - 1
	k = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if L != 0 {
		goto f
	}
	m.StepsLeft = a
	return
b:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch v - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto h
	default:
	}
	if v == 0 {
		goto c
	}
h:
	h = h + 1
	goto g
f:
	if k == 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if w == 0 {
		goto j
	}
	x = 1
	l = c + x
	i = l2
	n = k - x
	o = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(n == y)|(base.B2i32(o != z)|base.B2i32(z == y)) != 0 {
		C = i
		D = o
		goto l
	}
	p = 1
	A = i + p
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if B != 0 {
		l = l + p
		i = A
		n = n - p
		o = B
		goto k
	}
	C = A
	D = 0
l:
	E = C
	F = D
m:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	G = F - N
n:
	if G != 0 {
		goto b
	}
	q = c + k
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(r == 9)|base.B2i32(r == 32) != 0 {
		goto p
	}
	if r != 58 {
		goto b
	}
	H = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch s - 10 {
	case 0, 3:
		goto d
	case 1, 2:
		goto s
	default:
	}
	if s == 0 {
		goto d
	}
s:
	e = e + 1
	goto r
i:
	G = 0
	goto n
j:
	E = l2
	F = 0
	goto m
p:
	q = q + 1
	goto o
t:
	if t != 0 {
		d = c
		goto e
	}
	g = c
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(l1) {
		d = g
		goto e
	}
	J = g - 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	switch P - 10 {
	case 0, 3:
		g = J
		goto u
	default:
		d = g
	}
e:
	m.StepsLeft = a - 1
	Q = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	j = Q + 1
	u = 0
	R = base.B2i32(j == u)
	if R == u {
		goto v
	}
w:
	if j == u {
		c = d
		goto a
	}
	base.MemoryCopy(m, d, f, j)
	c = d
	goto a
x:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(t == 9)|base.B2i32(t == 32) != 0 {
		H = f
		goto q
	}
	goto t
y:
	I = base.B2i32(s == 13)
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e+I))))
	f = e + (I + base.B2i32(O == 10))
	goto x
d:
	goto y
v:
	base.MemoryCopy(m, l0+(d-l1), l0+(f-l1), j)
	goto w
z:
	c = h + (K + base.B2i32(S == 10))
	goto a
A:
	K = base.B2i32(v == 13)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h+K))))
	goto z
c:
	goto A
}
func Fn2898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, c, s, l, t, f, u, v, n, o, w, g, p, x, h int32
	var i, j, k, y, z, A, q, B, C, d, D, E, F, G, H, I int32
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	f = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, f, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto b
	}
	h = 4
	i = f
	j = n
	k = 9
c:
	m.StepsLeft = a - 1
	Fn691(m, k, j, 0, h, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, uint32(g)+12))
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2896(m, A, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn2890(m, g+16, z, q, C, -1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	G = Fn1327(m, d+16, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = e
		i = e
		j = e
		k = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 7 {
		goto g
	}
	h = 6
	i = p
	j = 2
	k = 9
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto b
}
func Fn2960(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, v, o, h, p, q, w, f, r, s, t, u, i, j, k int32
	var l, x, y, d, e, n, z, A, B, C, D, E int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	if g == 0 {
		d = c
		e = c
		goto a
	}
	o = l0 + 48
	h = 7
	p = 9
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q != h {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(o)))
	f = w
h:
	r = 2
	s = 0
	if g != r {
		d = s
		e = f
		goto a
	}
	t = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if u == 7 {
		goto i
	}
	if u == 1 {
		d = s
		e = f
		goto a
	}
	i = t
	j = p
	k = r
	l = h
c:
	m.StepsLeft = a - 1
	Fn691(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	n = Fn3214(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(n)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
e:
	m.StepsLeft = a
	return
i:
	y = *(*int32)(unsafe.Add(b, uint32(t)))
	d = y
	e = f
	goto a
f:
	m.StepsLeft = a - 1
	Fn690(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = c
		j = 1
		k = c
		l = c
		goto c
	}
b:
	m.StepsLeft = a
	return
g:
	if q == 1 {
		f = 0
		goto h
	}
	i = o
	j = p
	k = 1
	l = h
	goto c
j:
	m.StepsLeft = a - 1
	A = Fn2951(m, n, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto e
	}
	goto k
l:
	m.StepsLeft = a - 1
	C = Fn2954(m, n, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto e
	}
	goto d
	goto d
}
func Fn2990(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, cp, z, ax, cq, ay, cr, A, cs, az, aA, ct, aB, cu, B, aC int32
	var aD, cv, U, V, W, X, cw, Y, aE, aF, k, d, e, cx, i, aG int32
	var Z, aH, cy, aI, C, q, aJ, cz, aa, aK, aL, aM, D, cA, aN, aO int32
	var ab, aP, cB, aQ, E, r, aR, cC, ac, aS, aT, aU, F, cD, aV, aW int32
	var ad, aX, cE, aY, G, s, aZ, cF, ae, a0, a1, a2, H, cG, a3, a4 int32
	var af, a5, cH, a6, I, t, a7, cI, ag, a8, a9, ba, cJ, bb, cK, bc int32
	var h, j, l, ah, bd, be, bf, bg, ai, bh, bi, bj, aj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, J, K, ak, al int32
	var am, bz, bA, cL, o, p, u, an, bB, ao, bC, bD, bE, bF, bG, bH int32
	var f, cM, bI, cN, bJ, cO, bK, cP, bL, cQ, bM, cR, bN, cS, bO, cT int32
	var cU, bP, bQ, bR, g, bS, ap, bT, cV, bU, L, v, bV, cW, aq, bW int32
	var bX, bY, N, cX, bZ, b0, ar, b1, cY, b2, O, w, b3, cZ, as, b4 int32
	var b5, b6, P, c0, b7, b8, at, b9, c1, ca, Q, x, cb, c2, au, cc int32
	var cd, ce, R, c3, cf, cg, av, ch, c4, ci, S, y, cj, c5, aw, ck int32
	var cl, cm, c6, b, n, cn, co int32
	_, _, _, _, _, _, _, _ = cz, cC, cF, cI, cW, cZ, c2, c5
	T = 0
	cp = m.G0
	z = cp - 16
	m.G0 = z
	ax = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cq != ax {
		goto l
	}
	A = l0 + 48
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cs != 6 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB != 0 {
		B = aB
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, 12))
	Y = 0
	aE = cu
n:
	if aE != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.G0 = z + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn691(m, U, W, 0, X, V)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto i
	}
	goto h
l:
	ay = 1
	m.StepsLeft = c - 1
	Fn690(m, ay, ay)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr == 0 {
		U = ax
		V = T
		W = T
		X = T
		goto d
	}
i:
	m.StepsLeft = c
	return
g:
	aC = 16
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = c - 1
	cv = Fn23713(m, B+aC)
	a = m.M
	c = m.StepsLeft
	if aD == cv {
		Y = B
		aE = aD
		goto n
	}
	U = 9
	V = A
	W = 1
	X = aC
	goto d
m:
	az = 1
	m.StepsLeft = c - 1
	aA = Fn708(m, A, az)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto i
	}
	if aA != 0 {
		B = aA
		goto g
	}
	U = 9
	V = A
	W = az
	X = 16
	goto d
q:
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	co = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(cn, int32(24))&co | base.I32_rotr(cn&co, int32(8))
	goto h
o:
	aF = 16
	k = Y + aF
	d = z + 12
	e = 0
	cx = m.G0
	i = cx - aF
	switch e {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 5
	n = -1
b:
	if n == 1 {
		goto q
	}
	goto p
a:
	n = b
	goto b
s:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bb == 58 {
		goto t
	}
	bc = k
u:
	h = 0
	j = bc
	l = -1
	ah = bb
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = 0
	if base.B2i32(ah&255 == 58)&base.B2i32(l < bd) == bd {
		goto w
	}
	aj = 1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(aj)%32)))) = uint16(bk)
	bl = j + aj
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bm == bk {
		goto x
	}
	if h != 7 {
		bP = bl
		bQ = h
		bR = bm
		goto j
	}
y:
	n = 0
	goto b
r:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	Z = aG - 48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32(aH-48) {
		goto z
	}
	if aG == 48 {
		b = e
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	aI = 48
	C = cy - aI
	q = 10
	aJ = Z*q + aH - aI
	cz = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		goto A
	}
	aa = aJ
B:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(C) < uint32(q) {
		goto C
	}
	aK = 2
D:
	aL = aa
	aM = aK
E:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aL)
	D = k + aM
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cA != 46 {
		b = e
		goto a
	}
	aN = D + 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	ab = aO - 48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aP-48) {
		goto F
	}
	if aO == 48 {
		b = e
		goto a
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aQ = 48
	E = cB - aQ
	r = 10
	aR = ab*r + aP - aQ
	cC = base.B2i32(uint32(E) < uint32(r))
	if uint32(E) < uint32(r) {
		goto G
	}
	ac = aR
H:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(E) < uint32(r) {
		goto I
	}
	aS = 2
J:
	aT = ac
	aU = aS
K:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aT)
	F = aU + aN
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cD != 46 {
		b = e
		goto a
	}
	aV = F + 1
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ad = aW - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32(aX-48) {
		goto L
	}
	if aW == 48 {
		b = e
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aY = 48
	G = cE - aY
	s = 10
	aZ = ad*s + aX - aY
	cF = base.B2i32(uint32(G) < uint32(s))
	if uint32(G) < uint32(s) {
		goto M
	}
	ae = aZ
N:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(G) < uint32(s) {
		goto O
	}
	a0 = 2
P:
	a1 = ae
	a2 = a0
Q:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a1)
	H = a2 + aV
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cG != 46 {
		b = e
		goto a
	}
	a3 = H + 1
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	af = a4 - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(a5-48) <= 9 {
		goto R
	}
	a9 = 1
	ba = af
S:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ba)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a3))))
	n = base.B2i32(cJ == 0)
	goto b
z:
	aL = Z
	aM = 1
	goto E
A:
	aa = C + aJ*q
	goto B
C:
	aK = 3
	goto D
F:
	aT = ab
	aU = 1
	goto K
G:
	ac = E + aR*r
	goto H
I:
	aS = 3
	goto J
L:
	a1 = ad
	a2 = 1
	goto Q
M:
	ae = G + aZ*s
	goto N
O:
	a0 = 3
	goto P
R:
	if a4 == 48 {
		b = e
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	a6 = 48
	I = cH - a6
	t = 10
	a7 = af*t + a5 - a6
	cI = base.B2i32(uint32(I) < uint32(t))
	if uint32(I) < uint32(t) {
		goto T
	}
	ag = a7
U:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(I) < uint32(t) {
		goto V
	}
	a8 = 2
W:
	a9 = a8
	ba = ag
	goto S
T:
	ag = I + a7*t
	goto U
V:
	a8 = 3
	goto W
t:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cK == 58 {
		bc = Y + 17
		goto u
	}
	n = 0
	goto b
X:
	g = 0
	bS = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ap = bS - 48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bT-48) {
		goto Y
	}
	if bS == 48 {
		b = g
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bU = 48
	L = cV - bU
	v = 10
	bV = ap*v + bT - bU
	cW = base.B2i32(uint32(L) < uint32(v))
	if uint32(L) < uint32(v) {
		goto Z
	}
	aq = bV
aa:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(L) < uint32(v) {
		goto ab
	}
	bW = 2
ac:
	bX = aq
	bY = bW
ad:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bX)
	N = p + bY
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cX != 46 {
		b = g
		goto a
	}
	bZ = N + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	ar = b0 - 48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(b1-48) {
		goto ae
	}
	if b0 == 48 {
		b = g
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b2 = 48
	O = cY - b2
	w = 10
	b3 = ar*w + b1 - b2
	cZ = base.B2i32(uint32(O) < uint32(w))
	if uint32(O) < uint32(w) {
		goto af
	}
	as = b3
ag:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(O) < uint32(w) {
		goto ah
	}
	b4 = 2
ai:
	b5 = as
	b6 = b4
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b5)
	P = b6 + bZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c0 != 46 {
		b = g
		goto a
	}
	b7 = P + 1
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	at = b8 - 48
	if 9 < uint32(at) {
		b = g
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b9-48) {
		goto ak
	}
	if b8 == 48 {
		b = g
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	ca = 48
	Q = c1 - ca
	x = 10
	cb = at*x + b9 - ca
	c2 = base.B2i32(uint32(Q) < uint32(x))
	if uint32(Q) < uint32(x) {
		goto al
	}
	au = cb
am:
	if 255 < uint32(au) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(x) {
		goto an
	}
	cc = 2
ao:
	cd = au
	ce = cc
ap:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(cd)
	R = ce + b7
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c3 != 46 {
		b = g
		goto a
	}
	cf = R + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	av = cg - 48
	if 9 < uint32(av) {
		b = g
		goto a
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if uint32(ch-48) <= 9 {
		goto aq
	}
	cl = 1
	cm = av
ar:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cm)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cf))))
	b = base.B2i32(c6 == 0)
	goto a
j:
	h = h + 1
	j = bP
	l = bQ
	ah = bR
	goto v
as:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bP = ak + 1
	bQ = l
	bR = cU
	goto j
e:
	if u < 0 {
		goto f
	}
	bB = 1
	ao = i + u<<(uint(bB)%32)
	bC = (o-u)<<(uint(bB)%32) + 2
	if bC != 0 {
		goto at
	}
au:
	if 6 < o {
		goto f
	}
	bD = 1
	bE = 7 - o
	if bE <= bD {
		goto av
	}
	bF = bE
aw:
	bG = bF << 1
	if bG == 0 {
		goto f
	}
	base.MemoryFill(m, ao, int32(0), bG)
f:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	cM = bH<<(uint(f)%32) | int32(uint32(bH)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cM)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cN = bI<<(uint(f)%32) | int32(uint32(bI)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cN)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cO = bJ<<(uint(f)%32) | int32(uint32(bJ)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cO)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cP = bK<<(uint(f)%32) | int32(uint32(bK)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cP)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cQ = bL<<(uint(f)%32) | int32(uint32(bL)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cQ)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cR = bM<<(uint(f)%32) | int32(uint32(bM)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cR)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cS = bN<<(uint(f)%32) | int32(uint32(bN)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cS)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cT = bO<<(uint(f)%32) | int32(uint32(bO)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cT)
	if an == 0 {
		goto X
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(J)
	ak = j + K
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al == 0 {
		goto ax
	}
	am = 0
	if h == 7 {
		b = am
		goto a
	}
	if al == 58 {
		goto as
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(al != 46) != 0 {
		b = am
		goto a
	}
	bz = 1
	bA = h + bz
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bA&7<<(uint(bz)%32)))) = uint16(cL)
	o = bA
	p = j
	u = l
	an = am
	goto e
k:
	bo = 4
	bp = bn + ai<<(uint(bo)%32)
	bq = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	br = bq - 48
	if 10 <= uint32(br) {
		goto ay
	}
	bt = br
az:
	bu = bp<<(uint(bo)%32) + bt
	bv = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bw = bv - 48
	if 10 <= uint32(bw) {
		goto aA
	}
	by = bw
aB:
	J = bu<<4 + by
	K = 4
	goto c
aC:
	bn = bj - 87
	goto k
w:
	be = base.I32_extend8_s(ah)
	bf = be - 48
	if 10 <= uint32(bf) {
		goto aD
	}
	ai = bf
aE:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bi = bh - 48
	if uint32(bi) < 10 {
		bn = bi
		goto k
	}
	bj = bh | 32
	if uint32(bj-97) <= 5 {
		goto aC
	}
	J = ai
	K = 1
	goto c
aD:
	bg = be | 32
	if 5 < uint32(bg-97) {
		goto y
	}
	ai = bg - 87
	goto aE
x:
	o = h
	p = bl
	u = h
	an = aj
	goto e
aF:
	J = bu
	K = 3
	goto c
aG:
	J = bp
	K = 2
	goto c
ay:
	bs = bq | 32
	if 5 < uint32(bs-97) {
		goto aG
	}
	bt = bs - 87
	goto az
aA:
	bx = bv | 32
	if 5 < uint32(bx-97) {
		goto aF
	}
	by = bx - 87
	goto aB
ax:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = j
		u = l
		an = 1
		goto e
	}
	n = 0
	goto b
at:
	base.MemoryCopy(m, ao-o<<1+14, ao, bC)
	goto au
av:
	bF = bD
	goto aw
Y:
	bX = ap
	bY = 1
	goto ad
Z:
	aq = L + bV*v
	goto aa
ab:
	bW = 3
	goto ac
ae:
	b5 = ar
	b6 = 1
	goto aj
af:
	as = O + b3*w
	goto ag
ah:
	b4 = 3
	goto ai
ak:
	cd = at
	ce = 1
	goto ap
al:
	au = Q + cb*x
	goto am
an:
	cc = 3
	goto ao
aq:
	if cg == 48 {
		b = g
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	ci = 48
	S = c4 - ci
	y = 10
	cj = av*y + ch - ci
	c5 = base.B2i32(uint32(S) < uint32(y))
	if uint32(S) < uint32(y) {
		goto aH
	}
	aw = cj
aI:
	if 255 < uint32(aw) {
		b = g
		goto a
	}
	if uint32(S) < uint32(y) {
		goto aJ
	}
	ck = 2
aK:
	cl = ck
	cm = aw
	goto ar
aH:
	aw = S + cj*y
	goto aI
aJ:
	ck = 3
	goto aK
}
func Fn2996(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, e, l, J, n, K, h, L, o, p, N, O, q, r, s, t int32
	var P, Q, g, R, S, f, T, U, b, V, u, W, X, Y, v, w int32
	var x int32
	var d, y, i, z, j, A, B, C, D, E, F, G, H, k int64
	I = m.G0
	e = I - 16
	m.G0 = e
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != l {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	p = 1
	m.StepsLeft = c - 1
	N = Fn715(m, h, e+12, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	q = p
	r = h
	s = 9
h:
	t = 0
	m.StepsLeft = c - 1
	Fn691(m, s, q, t, t, r)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 999999999 < uint32(u) {
		w = 28
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	if y < 0 {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn23511(m, b, y, b+20)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = i - z&1
	if W|base.B2i32(j^z != i)|base.B2i32(j < i) != 0 {
		k = -1
		goto d
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(u)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + j
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	k = H
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	m.StepsLeft = c - 1
	X = Fn23531(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	v = 0
p:
	w = v
j:
	m.G0 = b + 112
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto q
	}
	x = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = Q
	goto c
e:
	n = 1
	m.StepsLeft = c - 1
	Fn690(m, n, n)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = 0
		r = 0
		s = l
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	g = o
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	m.StepsLeft = c - 1
	Fn698(m, 1, 8419198, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	v = 58
	goto p
q:
	x = g
	goto r
}
func Fn3101(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, o, p, h, i, f, g, j, q, k, e, r, s int32
	_, _ = o, r
	l = m.G0
	d = l - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1000 <= uint32(c) {
		goto a
	}
	if uint32(c) <= 7 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	i = c - 8
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(f) <= uint32(i) {
		goto c
	}
	k = h
d:
	e = k + i*12
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	r = 46097932
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = s + 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8588279, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 46097940
		p = *(*int32)(unsafe.Add(a, _consts[25]))
		*(*int32)(unsafe.Add(a, _consts[25])) = p + 1
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	e = c*12 + 46097952
	goto e
c:
	if f != 0 {
		goto h
	}
	g = 8
i:
	m.StepsLeft = b - 1
	j = Fn5031(m, h, g*12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	*(*int32)(unsafe.Add(a, _consts[27])) = j
	k = j
	goto d
h:
	g = f << 1
	goto i
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, c, I, ah, ai, aj, ak, al, am, J, an, ao, ap int32
	var j, z, K, L, N, A, l, O, P, B, n, Q, R, S, C, o int32
	var T, d, e, k, f, aq, p, q, D, E, U, F, V, W, G, r int32
	var s, t, g, h, i, u, v, X, Y, H, Z, aa, ab, w, x, ar int32
	var as, y int32
	var ac int64
	_ = as
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	c = af
h:
	I = 0
	base.MemoryFill(m, c+8, I, int32(136))
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(base.B2i32(l2 != I))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ai == 1 {
		goto i
	}
j:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	al = Fn111(m, l2, aj, c, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	ad = Fn4980(m, 144)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		c = ad
		goto h
	}
c:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 4
	goto j
e:
	if l2 != 0 {
		goto k
	}
	J = 45599100
l:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ao = Fn98(m, c, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	j = c + 66
	z = 15
	if (j^l3)&3 != 0 {
		goto m
	}
	K = 0
	if base.B2i32(l3&3 == K)|0 == K {
		goto n
	}
	d = l3
	e = z
	k = 1
	f = j
b:
	if k == 0 {
		w = d
		x = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(aq == 0)|base.B2i32(uint32(e) < 4) != 0 {
		r = d
		s = f
		t = e
		goto f
	}
	p = d
	q = f
	D = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -2139062144
	if (16843008-E|E)&U != U {
		g = p
		h = q
		i = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	F = 4
	V = q + F
	W = p + F
	G = D - F
	if 3 < uint32(G) {
		p = W
		q = V
		D = G
		goto o
	}
	r = W
	s = V
	t = G
f:
	if t == 0 {
		w = r
		x = s
		goto d
	}
	g = r
	h = s
	i = t
a:
	u = g
	v = h
	X = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	if Y == 0 {
		w = u
		x = v
		goto d
	}
	H = 1
	Z = v + H
	aa = u + H
	ab = X - H
	if ab != 0 {
		u = aa
		v = Z
		X = ab
		goto p
	}
	w = aa
	x = Z
d:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ar)
	m.StepsLeft = b - 1
	as = Fn23713(m, w)
	a = m.M
	b = m.StepsLeft
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	m.StepsLeft = b
	return c
k:
	J = 45599104
	goto l
m:
	r = l3
	s = j
	t = z
	goto f
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	if L == 0 {
		goto q
	}
	N = 14
	A = c + 67
	l = l3 + 1
	if base.B2i32(l&3 == 0)|0 != 0 {
		d = l
		e = N
		k = 1
		f = A
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(O)
	if O == 0 {
		g = l
		h = A
		i = N
		goto a
	}
	P = 13
	B = c + 68
	n = l3 + 2
	if base.B2i32(n&3 == 0)|0 != 0 {
		d = n
		e = P
		k = 1
		f = B
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	if Q == 0 {
		g = n
		h = B
		i = P
		goto a
	}
	R = 12
	S = 3
	C = c + 69
	o = l3 + S
	if base.B2i32(o&S == 0)|0 != 0 {
		d = o
		e = R
		k = 1
		f = C
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(T)
	if T == 0 {
		g = o
		h = C
		i = R
		goto a
	}
	d = l3 + 4
	e = 11
	k = 1
	f = c + 70
	goto b
q:
	g = l3
	h = j
	i = z
	goto a
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, d, k, c, l, n, o, h, i, p, q, e, r, s, t int32
	var u, v, w, x, y, f int32
	g = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == g {
		f = g
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	m.StepsLeft = b - 1
	c = Fn3206(m, l0, d+12, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, q, 8554562, l1&-9, 0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	if l1&8 == 0 {
		goto c
	}
	if c != 0 {
		goto h
	}
c:
	if c != 0 {
		goto i
	}
d:
	f = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3105(m, 8805660, l2, l1, 21, 8394324, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = g
	goto b
f:
	i = 0
	m.StepsLeft = b - 1
	Fn3108(m, c, l2, l1, 2, 1, 40, 8753685, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = i
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	s = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = s | 66
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	Fn3113(m, u, l2, 8394324)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Fn3114(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, i, t, c, j, e, k, l, u, n, g, v, w int32
	var x, y, o, f, h, z, A, B, p, C, D, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn4723(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = i
	j = i
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto j
	}
	n = l0
	g = k
k:
	switch g {
	case 0:
		o = 8615200
		goto d
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	f = y
b:
	if uint32(e-132) < 4 {
		h = 8517034
		goto e
	}
	switch e - 85 {
	case 0, 3:
		goto f
	case 1, 2:
		goto g
	default:
	}
	if e == 94 {
		goto f
	}
	if e != 32 {
		goto g
	}
f:
	h = 8516995
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4521(m, 0, h, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if D != 0 {
		goto o
	}
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	j = s
	goto i
a:
	m.StepsLeft = b
	return
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	g = u
	goto k
d:
	f = o
	goto b
m:
	o = 8660671
	goto d
l:
	f = 8674610
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = x + 16
	goto b
g:
	h = 8517086
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 1
	goto p
}
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4403(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4771(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4403(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4773(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, o, p, f, q, r, s, c, g, d, t, u, h int32
	var v, w, i, j int32
	var x int64
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn3340(m, l0+4, n, e+12, o+p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g != 10 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	j = l1 + 28
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = r
	goto e
c:
	if g == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	d = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	i = d
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto g
}
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, h, q, r, d, s, i, j, k, t, u, v, f, w int32
	var c, l, n, x, y, z, A, B, o, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 0 {
		goto e
	}
	d = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s - 8 {
	case 0:
		k = e
		goto c
	default:
	case 2:
		goto g
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	m.StepsLeft = b - 1
	Fn3321(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 46101488
		goto f
	}
b:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, n, l, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn4720(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	c = f
	l = f
	goto d
i:
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	l = u
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if j != 8 {
		goto i
	}
	k = i + 8
	goto c
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, c, p, q, r, s, t, u, v, w, x, y, z, A int32
	var f, i, j, B, k, g, C, D, E, F, h, G, H, I, J, K int32
	var d, L, N, O, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	default:
		f = c
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 10:
		goto j
	}
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 10 {
		goto l
	}
	k = f
	g = i
m:
	if g == 0 {
		goto n
	}
	if g == 8 {
		goto o
	}
	m.StepsLeft = b - 1
	F = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8703114, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = O
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = N + 28
	goto p
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = Fn4067(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	if A != 0 {
		goto d
	}
	f = 46101488
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = Fn4065(m, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = Fn4068(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	g = B
	goto m
n:
	h = 8615200
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = E + 16
	goto c
}
func Fn4073(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, n, e, G, i, h, f, H, I, o, J, K, p, j int32
	var q, L, r, g, s, t, u, v, w, x, y, z, A, N, O, B int32
	var k, C, D, l, P, Q, E, R int32
	var S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(e) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return R | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&1 == 0 {
		goto h
	}
i:
	o = i << 4
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = J + K
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + (p-f)<<4
	v = 40
	w = g + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	S = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N | 524288
b:
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
	goto g
}
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, j, k, l, y, z, h, e, n, A, o, c, p, q, B int32
	var r, i, C, D, E, F, s, f, G, H, I, t, J, u, K, L int32
	var g, N, O, v, P, w int32
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l == 0 {
		goto d
	}
	h = l
	e = k
e:
	switch h - 8 {
	case 0:
		t = e
		goto b
	default:
		o = h
		c = e
	case 2:
		goto f
	}
g:
	if o == 8 {
		t = c
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 10 {
		goto h
	}
	r = c
	i = p
i:
	switch i {
	case 0:
		s = 8615200
		goto c
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	F = Fn686(m, i)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4523(m, 8516968, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = I
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b - 1
	Fn3321(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
		h = z
		e = 46101488
		goto e
	}
m:
	m.StepsLeft = b
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + J
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = P + 28
	goto n
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = A
	c = n + 8
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	i = B
	goto i
c:
	f = s
	goto a
k:
	s = 8660671
	goto c
j:
	f = 8674610
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto a
o:
	v = 6
	goto p
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, j, k, d, l, n, o, f, p, q, r, g, s int32
	var t, u, v int32
	var w int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if h&2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 7 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8504621, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t&6 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8530165, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto h
}
func Fn4422(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, f, l, g, n, o, p, q, d, r, h, s, t, u, v int32
	var e, w, i, x, y, z, A int32
	var j int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if k&4 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4681(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn727(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
d:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn4420(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4420(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4420(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4484(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, k, l, n, h, i, o, A, p, B, q, e, C, r, s int32
	var t, g, f, u, D, v, E, F, d, w, x, j, G, y, H, I int32
	var J, K int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	if l == 0 {
		goto e
	}
	q = k
	e = l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == e {
		goto a
	}
	if q&4 == 0 {
		goto g
	}
h:
	F = m.G0
	d = F - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&4 != 0 {
		goto i
	}
	x = 8755176
j:
	if w&1 != 0 {
		goto k
	}
	j = x
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8688275, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto n
	}
o:
	m.G0 = d + 32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K | 256
	goto d
e:
	n = 46101808
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto r
	}
s:
	n = h + 32
	goto p
t:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = B
	e = p
	goto f
b:
	goto t
q:
	p = 0
	goto b
r:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o|base.B2i32(A != 1) != 0 {
		p = o
		goto b
	}
	goto s
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto u
	}
	s = c
v:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto x
	}
	if e != g {
		goto y
	}
	v = 1
z:
	if v != 0 {
		goto a
	}
	goto h
u:
	s = r
	goto v
y:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = E
	goto w
x:
	f = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	if base.B2i32(f == u)|base.B2i32(t == f) != 0 {
		v = base.B2i32(f != u)
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = D
	goto A
i:
	x = 8667800
	goto j
k:
	j = 8792794
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8830280, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto o
	}
n:
	m.StepsLeft = b
	return 0
}
func Fn4492(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, d, c, v, w, x, y, f, g, h, o, p, z, q, i, j int32
	var e, k, r, A, s, t, l, n int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u != 0 {
		d = -1073741696
	} else {
		d = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == 0 {
		n = d | 536870912
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if w&4 != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(c)+20))
			y = *(*int32)(unsafe.Add(a, uint32(c)+16))
			f = x << 4
			g = y
			h = d | 2097152
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if f == 0 {
					n = h
					break
				}
				o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if o != 0 {
					p = int32(1024) << (uint(o) % 32)
				} else {
					p = 0
				}
				f = f - 16
				g = g + 16
				h = h | p
				continue
				break
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(c)+20))
			q = *(*int32)(unsafe.Add(a, uint32(c)+16))
			i = z * 24
			j = q
			e = d
			k = q + 20
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 0 {
					n = e
					break
				}
				r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
				if r != 0 {
					A = *(*int32)(unsafe.Add(a, uint32(k)))
					if A != 0 {
						s = 8388608
					} else {
						s = 4194304
					}
					t = int32(int64(int32(1024)<<(uint(r)%32))|int64(s)) | e
				} else {
					t = e
				}
				l = 24
				i = i - l
				j = j + l
				e = t
				k = k + l
				continue
				break
			}
		}
	}
	m.StepsLeft = b
	return n
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, f, p, g, h, q, r, s, t, i, j, k, l, u int32
	var v, w, x, e, y, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = d << 1
	if 33554432 <= uint32(d) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g << 2
	j = t<<4 - i
	k = d<<5 | 8
	l = h + i
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5032(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
b:
	if e != 0 {
		goto f
	}
g:
	n = -1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e - y<<2
	n = 0
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4977(m, l1, 8968527, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	r = Fn5037(m, h+g<<2, d<<5|8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
e:
	m.StepsLeft = b - 1
	u = Fn5046(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto b
}
func Fn4756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, k, d, g, z, A, h, B, C, l, n, o, c, D, p, e int32
	var f, E, q, r, s, i, t, F, u, G, v, j int32
	var w, x float64
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	g = l1 + k
	z = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < z {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	B = Fn4704(m, g, A, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4717(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p == g {
		goto g
	}
	E = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	q = f
i:
	m.StepsLeft = a - 1
	r = Fn23700(m, p, g, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto j
	}
	s = base.B2i32(uint32(f) < uint32(e)) - E
k:
	i = s
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	u = F - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	v = 0
	j = base.B2i32(v < i) - base.B2i32(i < v)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	w = *(*float64)(unsafe.Add(b, uint32(d)))
	x = base.F64_convert_i32_s(l0)
	if base.F64_gt(w, x) != 0 {
		goto n
	}
	n = 1
o:
	if base.F64_ne(w, x) != 0 {
		goto p
	}
	o = 0
q:
	j = o
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = base.B2i32(l < l0) - base.B2i32(l0 < l)
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	n = -1
	goto o
p:
	o = n
	goto q
g:
	i = 0
	goto l
h:
	q = e
	goto i
j:
	s = r
	goto k
m:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4757(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, k, d, g, A, B, h, C, D, E, l, n, o, p, c, F int32
	var q, e, f, G, r, s, t, i, u, H, v, I, w, j int32
	var x, y float64
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	g = l1 + k
	A = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < A {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	C = Fn4704(m, g, B, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch C - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4718(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if q == g {
		goto g
	}
	G = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	r = f
i:
	m.StepsLeft = a - 1
	s = Fn23700(m, q, g, r)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto j
	}
	t = base.B2i32(uint32(f) < uint32(e)) - G
k:
	i = t
l:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	v = H - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto b
	}
	if u&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	w = 0
	j = base.B2i32(w < i) - base.B2i32(i < w)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	y = *(*float64)(unsafe.Add(b, uint32(d)))
	if base.F64_lt(l0, y) != 0 {
		goto n
	}
	o = 1
o:
	if base.F64_ne(l0, y) != 0 {
		goto p
	}
	p = 0
q:
	j = p
	goto c
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = base.F64_convert_i32_s(E)
	if base.F64_lt(l0, x) != 0 {
		goto r
	}
	l = 1
s:
	if base.F64_ne(l0, x) != 0 {
		goto t
	}
	n = 0
u:
	j = n
	goto c
a:
	m.StepsLeft = a
	return 0
r:
	l = -1
	goto s
t:
	n = l
	goto u
n:
	o = -1
	goto o
p:
	p = o
	goto q
g:
	i = 0
	goto l
h:
	r = e
	goto i
j:
	t = s
	goto k
m:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4782(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, q, c, r, l, n, o, f, p, s int32
	var t, u, v, w int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if v&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[35]))))
	if k == q {
		d = d + 1
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5030(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	l = 16
	n = c + l
	o = d - l
	if o != 0 {
		goto f
	}
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l0 + f
	if uint32(p) < uint32(i) {
		goto i
	}
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(e+n))) = uint8(u)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, n, h, o)
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(t)
	f = f + 1
	goto h
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w + 1
	goto d
}
func Fn4787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, d, f, g, h, n, i, j, b, e, o, p, q, r, k int32
	l = m.G0
	d = l - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		goto a
	}
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(f+d))) = l2 + 1
	f = f + 4
	goto c
b:
	m.G0 = d + 1024
	m.StepsLeft = a
	return k
a:
	k = 0
	goto b
d:
	g = l2
	h = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto f
	}
	j = l3 - l2
	b = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) < uint32(b) {
		goto a
	}
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == e {
		k = b
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+e))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b+e))))
	if o == p {
		e = e + 1
		goto h
	}
	if b == j {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(b+l2))))
	r = *(*int32)(unsafe.Add(c, uint32(d+q<<2)))
	b = b + r
	goto g
f:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	*(*int32)(unsafe.Add(c, uint32(d+n<<2))) = g
	i = 1
	g = g - i
	h = h + i
	goto e
}
func Fn4814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, e, p, q, r, h, s, f, t, i, u, j, v, d int32
	var k, w, l, x, n, y int32
	g = l1 + 4
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 0
	e = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(g+o<<3) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	h = 1
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn4550(m, 8989604, h, c+16, s, 8989451, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		d = f
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = a - 1
	k = Fn4816(m, l0, d, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return k
e:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	q = Fn4816(m, c, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		e = e + 8
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	d = c
	goto b
g:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
}
func Fn4823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, c, e, l int32
	var f int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	m.StepsLeft = b - 1
	Fn4555(m, l0+88, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4555(m, l0+132, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4555(m, l0+44, 8, 157, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10686980
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	if l1 == c {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	base.MemoryFill(m, l0+188, e, int32(52))
	base.MemoryFill(m, l0+244, e, int32(60))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1073745920
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, s, k, t, u, v, w, x, y, z, A, c, B, C, D int32
	var E, g, h, l, n, o, i, p, q, F, G, H, I, J, f, K int32
	var L, N, r, O, d int32
	j = -1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if s != 64 {
		d = j
		goto c
	}
	k = e + 8
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if t == 6 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	x = Fn4723(m, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = m.T0[w].(func(*base.Module, int32) int32)(m, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
e:
	m.StepsLeft = a - 1
	B = Fn4821(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = j
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8548965
	l = 20
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == o {
		goto g
	}
	q = n - o
h:
	if q != 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	H = 8
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(H)
	m.StepsLeft = a - 1
	I = Fn4871(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = I
	f = 0
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if K == 6 {
		d = f
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if L&64 != 0 {
		d = f
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	r = N - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	u = Fn4803(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	i = 1
	p = l - i
	if p != 0 {
		g = g + i
		h = h + i
		l = p
		goto f
	}
	q = 0
	goto h
j:
	G = 1
	*(*uint8)(unsafe.Add(b, _consts[38])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn4515(m, 8192, 8783702, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, b, o, p, q, e, f, r, s, g, t, u, h, d int32
	var i, v, w, x, y, j, z, A int32
	_, _, _, _ = o, q, r, z
	k = l0
	l = l2
	n = m.G0
	b = n - 16
	m.G0 = b
	o = 46101176
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	q = 46101180
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 46101184
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = c - 1
	g = Fn5031(m, s, f*20)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = g
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	h = 20
	d = g + u*h
	*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = p
	if l1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i&6 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	j = x
c:
	*(*int32)(unsafe.Add(a, uint32(d-h))) = j
	m.StepsLeft = c - 1
	z = Fn432(m, 46101048, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		m.StepsLeft = c
		return
	}
b:
	m.StepsLeft = c
	return
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	j = -1
	goto c
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, l, A, n, o, p, q, e, d, r, B, s, f int32
	var g, h, i, C, D, t, u, j, v, E, F, G, H, I int32
	var w, x int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if z&64 != 0 {
		goto c
	}
	n = l0
	o = l0 + 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + 16
	e = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d == B {
		goto f
	}
g:
	v = e + 8
	if uint32(v) < uint32(o) {
		e = v
		goto e
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l
	o = l + A<<3
	goto d
h:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	E = Fn4813(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	G = Fn4813(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8829285, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = r + 16
	if s == q {
		goto i
	}
	f = s
	g = q
	h = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	i = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[43]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[43]))))
	if t == u {
		f = f + i
		g = g + i
		h = h - i
		goto j
	}
	j = t - u
b:
	if j == 0 {
		goto h
	}
	goto g
i:
	j = 0
	goto b
k:
	j = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, g, h, k, t, i, l, u, n, c, j, o, v, p, q, w int32
	var f, r, x, s, d int32
	e = 0
	if l0 == e {
		goto b
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 == l) != 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	n = u
	c = l2
	j = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n & 255
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o != v {
		d = e
		goto a
	}
	if o != 0 {
		goto d
	}
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if w != 58 {
		d = e
		goto a
	}
	f = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f+c+2))))
	if r != x {
		goto g
	}
	s = 1
	if r != 0 {
		f = f + s
		goto f
	}
	d = s
a:
	m.StepsLeft = a
	return d
b:
	if l1 == l2 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	g = l1
	h = l2
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if k == t {
		goto l
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 1
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
l:
	i = 1
	if k != 0 {
		g = g + i
		h = h + i
		goto k
	}
	d = i
	goto a
d:
	p = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		n = q
		c = c + p
		j = j + p
		goto c
	}
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn5200(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, d, o, p, e, q, r, f, s, t, g, u, v, h int32
	var w, x, i, y, z, j, A, B, k, C, D, E, F int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto u
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
o:
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto t
u:
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, g, p, y, q, a, d, h, f, r, z, s, t, u, v, i int32
	var j, k, w, l, n, o, x int32
	e = 0
	if base.B2i32(l4 == e)|(base.B2i32(l1 == e)|base.B2i32(l2 == e)) == e {
		goto c
	}
	x = -1
d:
	m.StepsLeft = c
	return x
c:
	if l3 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)))
	if p <= 0 {
		j = l3
		k = l1
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = l3 + p
	a = l3
	d = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = l1 + d
	if uint32(l1+y) <= uint32(h) {
		l = a
		n = d
		o = -3
		goto b
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if f < 0 {
		goto g
	}
	s = a
	t = f
h:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(t)
	u = 1
	v = d + u
	i = s + u
	if uint32(i) < uint32(q) {
		a = i
		d = v
		goto f
	}
	j = i
	k = l1 + v
a:
	w = k - l1
	l = j
	n = w
	o = w
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	*(*int32)(unsafe.Add(b, uint32(l4))) = l - l3
	x = o
	goto d
e:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = c
	return g
g:
	r = -2
	if f&r != -62 {
		l = a
		n = d
		o = r
		goto b
	}
	if q-a < 2 {
		j = a
		k = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = a + 1
	t = z&63 | f<<6
	goto h
}
func Fn5422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, k, h, e, l, n, f, o, p, q, r, s, t, u, v int32
	var i, d, j, w, x, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g < c {
		goto d
	}
	if c <= 0 {
		goto e
	}
	if 536870911 < uint32(c) {
		goto f
	}
	h = 1
	e = int32(uint32(c+h)>>(uint(h)%32)) + c
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, e<<2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6061(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, j, w, x, 23, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(i+d<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	m.StepsLeft = b
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = k
	d = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f
	d = v
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto i
	}
	goto b
e:
	e = 4
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6061(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, g, k, l, n, o, e, h, p, q, r, s, t int32
	var u int32
	var d int64
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5554(m, g, l1, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	if r == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	n = Fn5074(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto h
c:
	m.StepsLeft = b - 1
	Fn5443(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	h = Fn5074(m, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	if h == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	m.StepsLeft = b
	return c
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, k, w, x, o, l, p, e, q, f, y, r, s, n int32
	var t, g, h, i, z, A, j int32
	var d int64
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if c != 0 {
		goto g
	}
	k = 45599892
	if l0 != 0 {
		goto h
	}
	g = k
	h = l2
	i = 0
a:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	j = i
b:
	m.StepsLeft = b
	return j
f:
	m.StepsLeft = b
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == 0 {
		goto i
	}
	l = 0
	p = -1
	if l2 == l {
		n = p
		goto d
	}
	e = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q != 0 {
		goto k
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		e = s
		goto j
	}
	n = 0
d:
	t = n
l:
	if t != 0 {
		j = l
		goto b
	}
	g = k
	h = l2
	i = l
	goto a
m:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if w == 0 {
		j = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	if x == 0 {
		j = c
		goto b
	}
	g = 46103528
	h = c
	i = c
	goto a
c:
	m.StepsLeft = b
	return 0
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto m
i:
	g = k
	h = l2
	i = 0
	goto a
k:
	f = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) < uint32(f+20) {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(uint32(y) < uint32(l2)) {
		t = 1
		goto l
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		f = r
		goto n
	}
	goto e
	goto e
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, h, b, i, f, j, k, l, n, o, p, q int32
	var e int64
	m.StepsLeft = c - 1
	d = Fn5462(m, l0, l1, l2, 0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	if l3 != 0 {
		goto f
	}
g:
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c - 1
	Fn5443(m, d)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
h:
	m.StepsLeft = c - 1
	Fn5443(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10763560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	m.StepsLeft = c - 1
	f = Fn5074(m, l3)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	goto g
}
func Fn5482(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, i, j, b, k, l, n, o, p, q, r, e, f int32
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch g - 14 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto c
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto h
	}
i:
	if e != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
c:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn5473(m, l0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto l
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l0 == h {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto n
l:
	m.StepsLeft = c
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 2 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == o {
		goto p
	}
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != l0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l != l0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	goto b
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	goto k
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, e, q, d, r, s, f, j, k, t, u, g, h, v int32
	var w, x, y, l, i, z, A, n int32
	o = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	switch l0 - 5 {
	case 0, 3:
		goto d
	default:
	}
e:
	f = 0
	if l1 == f {
		g = f
		h = f
		goto b
	}
	j = f
	k = l1
f:
	m.StepsLeft = a - 1
	t = Fn5074(m, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = j
	h = t
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	if g != 0 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	if l3 != 0 {
		goto k
	}
	i = l2
l:
	if i != 0 {
		goto m
	}
	n = 0
n:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l5
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5532(m, e, e, e, 20, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	d = Fn5682(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if s == 0 {
		g = d
		h = 0
		goto b
	}
	j = d
	k = d
	goto f
g:
	v = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	x = Fn5074(m, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto j
k:
	i = l3
	goto l
m:
	m.StepsLeft = a - 1
	z = Fn5074(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
	goto n
}
func Fn5756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, h, r, i, s, t, u, d, j, v, e, w, k int32
	var l, x, n, y, z, A, B, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if g != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 10
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	if c != 0 {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto c
	}
	i = 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, h, i, t, 19, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v <= j {
		goto e
	}
	o = d
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(o+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = r
	goto d
e:
	m.StepsLeft = b - 1
	e = Fn5561(m, d, 4, l0+92, 10)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
		B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		o = e
		f = B
		goto f
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == k {
		goto g
	}
	n = k
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, l, n, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = x
	goto h
}
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, c, l, n, e, o, p, f, q, r, s, g, t int32
	var u, h, v int32
	i = m.G0
	d = i - 16
	m.G0 = d
	if l3 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 4 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5767(m, l3, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+112)) = h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	l = Fn5542(m, c, j, k, c, c, 19, 1, 2, c, l1, c, c, c, 9022137, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 0 <= l {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5532(m, e, e, e, 19, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 35 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5759(m, l3, f, 1, 9036662, l1, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
e:
	g = 0
	m.StepsLeft = b - 1
	Fn5759(m, l3, g, 1, 9023247, l1, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
}
func Fn5906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, k, a, l, n, h, i, o, e, d, p, f, q, j, r, s int32
	_ = l
	g = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = g
	m.StepsLeft = c - 1
	l = Fn5879(m, a+44, g, l2)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	e = l2
f:
	d = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if l5 != 0 {
		goto g
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	Fn5887(m, l0, e, l1, 2, d, f, f, 9052394, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if j != 0 {
		goto h
	}
c:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l4
	if l3 != 0 {
		goto i
	}
	i = l2
j:
	m.StepsLeft = c - 1
	Fn5887(m, l0, i, l1, 2, h, l4, 0, 9051390, a+32)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	i = l3
	goto j
e:
	e = l3
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	Fn5887(m, l0, e, l1, 2, d, l5, 0, 9051273, a+16)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, j)
	b = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, d, q, f, r, c, e, l, s, n, h, t, u, i, v int32
	var w, j, o, g, x int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	c = k
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < e {
		goto e
	}
	if 0 < e {
		goto f
	}
	h = l1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	i = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, h<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w
	o = i
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(o+j<<2))) = l2
	m.StepsLeft = b
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c = d
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	f = 0
	m.StepsLeft = b - 1
	Fn5532(m, f, f, f, 16, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return -1
b:
	g = 0
	m.StepsLeft = b - 1
	Fn5532(m, g, g, g, 16, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = l
	o = s
	goto h
f:
	if 536870911 < uint32(e) {
		goto b
	}
	n = 1
	h = int32(uint32(e+n)>>(uint(n)%32)) + e
	goto g
}
func Fn5911(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 3:
		a = 8574699
		goto a
	case 1:
		goto b
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 23:
		goto o
	case 24:
		goto p
	case 25:
		goto q
	default:
	}
	switch l0 - 2000 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
c:
	a = 8440963
a:
	return a
s:
	return 8575685
r:
	return 8728689
b:
	return 8967627
o:
	return 8437061
n:
	return 8437037
m:
	return 8437088
p:
	return 8701466
g:
	return 8973037
f:
	return 8974571
e:
	return 8974548
l:
	return 8583027
j:
	return 8574304
k:
	return 8574281
i:
	return 8583048
q:
	return 8673425
h:
	return 8583007
d:
	return 8574413
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, g, r, h, s, t, c, u, v, w, x, y, i, z int32
	var A, d, B, C, j, D, E, F, k, G, l, H, I, n, e, J int32
	var f, K, L, N int32
	m.StepsLeft = a - 1
	o = Fn5074(m, 8997741)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1000
	if uint32(g) <= 11 {
		goto c
	}
	h = 8535328
d:
	m.StepsLeft = a - 1
	s = Fn5088(m, o, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5088(m, s, 8732579)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		i = c
	}
g:
	m.StepsLeft = a - 1
	z = Fn5088(m, i, 8602551)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
h:
	if l4 != 0 {
		goto i
	}
	j = d
j:
	m.StepsLeft = a - 1
	D = Fn5088(m, j, 8997740)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = F - 1000
	if uint32(k) <= 11 {
		goto k
	}
	l = 8535328
l:
	m.StepsLeft = a - 1
	H = Fn5088(m, D, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l5 != 0 {
		goto m
	}
	n = 8997741
n:
	m.StepsLeft = a - 1
	e = Fn5088(m, H, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5896(m, l0, 1717, l1, 0, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[51])))
	h = r
	goto d
e:
	m.StepsLeft = a - 1
	x = Fn5088(m, c, 8561174)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto g
f:
	m.StepsLeft = a - 1
	v = Fn5088(m, c, 8602562)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto h
i:
	m.StepsLeft = a - 1
	B = Fn5088(m, d, 8561171)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto j
k:
	G = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[51])))
	l = G
	goto l
m:
	n = 8685091
	goto n
o:
	L = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, c, s, t, u, v, f, g, d, h, i, j, k int32
	var w, x, y, z, A, l, B, C, D, n, E, F, e, G, H, I int32
	var J, K int32
	m.StepsLeft = a - 1
	o = Fn5074(m, 9017447)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5088(m, o, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5088(m, q, 9053335)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = 2
	g = u + v<<(uint(f)%32)
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if j == h {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn5074(m, 8389517)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5088(m, x, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5088(m, z, 8389348)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		n = l
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn5088(m, l, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
f:
	m.StepsLeft = a - 1
	Fn5871(m, l0, f, 1877, h, i, c, e, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	if c != 0 {
		goto g
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	E = Fn5088(m, n, 8979373)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto f
e:
	if d == 0 {
		goto h
	}
	k = 0
	m.StepsLeft = a - 1
	Fn5871(m, l0, 2, 1877, k, i, c, d, l3, l4, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	n = 0
	goto b
g:
	J = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6073(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, i, e, f, g, c, j, k, l, n, h int32
	_ = i
	a = l1
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(a < b) != 0 {
		h = b
		goto a
	}
	if 128 <= uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(a)
	h = 1
a:
	return h
c:
	i = base.B2i32(uint32(a) < 2048)
	if uint32(a) < 2048 {
		goto d
	}
	if uint32(a) < 65536 {
		goto e
	}
	if 1114111 < uint32(a) {
		h = 0
		goto a
	}
	e = 240
	f = 18
	g = 1
	c = 12
b:
	j = e | int32(uint32(a)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(j)
	k = int32(uint32(a)>>(uint(c)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(k)
	if uint32(a) < 2048 {
		goto f
	}
	l = int32(uint32(a)>>(uint(c-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+2)) = uint8(l)
	if g == 0 {
		goto g
	}
	n = int32(uint32(a)>>(uint(c-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+3)) = uint8(n)
	return l0 + 4 - l0
d:
	e = 192
	f = 6
	g = b
	c = 0
	goto b
e:
	e = 224
	f = 12
	g = b
	c = 6
	goto b
f:
	return l0 + 2 - l0
g:
	return l0 + 3 - l0
}
func Fn6102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, O, P, w, j, k, g, x, y, h, l, z, A, e, n, o int32
	var p, B, C, q, f, D, E, F, G, r, H, I, s, Q, R, i int32
	var S, J, t, K, L, N, u, v, T, U, V, c int32
	_ = S
	d = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l1 == O {
		c = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == 2147483647 {
		c = d
		goto a
	}
	u = N
	v = L
d:
	T = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if u < T {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U+u*20)))
	c = V
a:
	m.StepsLeft = b
	return c
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	w = *(*int32)(unsafe.Add(a, uint32(P)+24))
	j = base.I32_rotl(w, int32(15))
	k = w ^ 15104
	g = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		e = j
		n = k
		goto b
	}
	h = (k + y) * 9
	l = base.I32_rotl(h+j, int32(7)) * 5
	if g == -2 {
		e = l
		n = h
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if z == 0 {
		e = l
		n = h
		goto b
	}
	A = (h + z) * 9
	j = base.I32_rotl(A+l, int32(7)) * 5
	k = A
	g = g + 2
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f == 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = (f - 1) & C
	F = D + E<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		c = d
		goto a
	}
	r = F
	H = E
	I = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(s == 2147483647)|base.B2i32(C != I) == 0 {
		goto h
	}
i:
	i = H + 1
	S = base.B2i32(i == f)
	if i == f {
		goto j
	}
	J = i
k:
	if i == f {
		goto l
	}
	t = r + 8
m:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 0 {
		r = t
		H = J
		I = K
		goto g
	}
	c = d
	goto a
n:
	o = e ^ n + base.I32_rotl(e, int32(14))
	p = e ^ o + base.I32_rotl(o, int32(26))
	B = p ^ o + base.I32_rotl(p, int32(5))
	C = B ^ p + base.I32_rotl(B, int32(24)) | -2147483648
	goto f
b:
	goto n
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	R = *(*int32)(unsafe.Add(a, uint32(Q+s<<3)))
	if R == l1 {
		u = s
		v = q
		goto d
	}
	goto i
j:
	J = 0
	goto k
l:
	t = D
	goto m
}
func Fn6201(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, i, j, k, e, f, l, n, o, p, q, g, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	if l0 == 0 {
		goto e
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)))
	if h != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch p - 2 {
	case 0:
		goto g
	case 1, 8, 12, 14, 16:
		goto c
	default:
	case 3, 10:
		goto d
	case 15:
		goto h
	}
	v = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6201(m, v)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(c, uint32(b)+44))
	m.StepsLeft = a - 1
	Fn6201(m, x)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5482(m, b)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6203(m, b)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6204(m, b)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = z
	goto b
e:
	m.StepsLeft = a
	return
f:
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5482(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if j != 1 {
		b = d
		goto b
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	e = *(*int32)(unsafe.Add(c, uint32(k)+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if f != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(c, uint32(b)+32))
	m.StepsLeft = a - 1
	Fn5515(m, n, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		b = d
		goto b
	}
a:
	m.StepsLeft = a
	return
i:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(f)+24)))
	if l&254 != 0 {
		b = d
		goto b
	}
	goto j
c:
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6201(m, t)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
g:
	g = *(*int32)(unsafe.Add(c, uint32(b)+32))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if r != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5401(m, g, b)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6202(m, b)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, c, k, l, h, n, j, s, o, p, t, e int32
	var g, i, f int64
	q = m.G0
	d = q - 128
	m.G0 = d
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = d + 128
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	c = 0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c << 2
	l = k + (d - -64)
	h = *(*int32)(unsafe.Add(b, uint32(l)))
	if 16 <= h {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d+k)))
	*(*int32)(unsafe.Add(b, uint32(l))) = h + 1
	if n == 0 {
		e = c
		f = g
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(n+h<<2)))
	if j == 0 {
		e = c
		f = g
		goto a
	}
	i = base.I64_extend_i32_s(h) | g&-16
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < s-1 {
		goto f
	}
	if l1 == 0 {
		e = c
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int64, int32, int32))(m, i, j, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	e = c
	f = i
a:
	if 0 <= e {
		c = e
		g = f
		goto d
	}
	goto c
e:
	e = c - 1
	f = int64(uint64(g) >> 4)
	goto a
f:
	o = c + 1
	p = o << 2
	*(*int32)(unsafe.Add(b, uint32(d+p))) = j
	*(*int32)(unsafe.Add(b, uint32(d - -64 + p))) = 0
	e = o
	f = i << 4
	goto a
g:
	m.StepsLeft = a
	return
}
func Fn6403(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, f, j, g, k, l, n int32
	var o, t, d, u, v, w, h, p, q, x, r, s int64
	if l1 == 0 {
		goto a
	}
	i = l1 & 3
	if uint32(l1) < 4 {
		goto b
	}
	e = 0
	o = -3750763034362895579
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + e
	t = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = 1099511628211
	u = int64(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	v = int64(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c+3))))
	h = ((((o^t)*d^u)*d^v)*d ^ w) * d
	f = e + 4
	if l1&-4 != f {
		e = f
		o = h
		goto c
	}
	if i == 0 {
		s = h
		goto d
	}
	j = f
	p = h
e:
	g = l0 + j
	q = p
	k = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = (q ^ x) * 1099511628211
	l = 1
	n = k - l
	if n != 0 {
		g = g + l
		q = r
		k = n
		goto f
	}
	s = r
d:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return -3750763034362895579
b:
	j = 0
	p = -3750763034362895579
	goto e
}
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, au, i, av, f, aw, r, d, ax, s, c, F, G, H, I, j int32
	var ay, az, J, K, h, L, t, aA, N, O, P, u, v, aB, w, Q int32
	var R, k, l, n, o, aC, S, aD, aE, T, aF, U, e, aG, V, x int32
	var W, X, g, Y, aH, Z, y, z, aa, A, ab, ac, B, p, ad, ae int32
	var aI, aJ, aK, aL, af, aM, ag, ah, ai, aj, ak, al, am, C, an, ao int32
	var ap, aq, ar, q, as, at, D int32
	_, _ = ax, aJ
	E = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	av = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = av
	m.StepsLeft = a - 1
	f = Fn6599(m, l0, E, i+12, l2)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if f == -1 {
		D = E
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if l3 == -1 {
		goto g
	}
	d = l3
h:
	ax = base.B2i32(f == -2)
	if f == -2 {
		goto i
	}
	s = 0
j:
	if f == -2 {
		goto k
	}
	c = f
l:
	if l1 == 0 {
		goto c
	}
	F = r + 3
	if int32(1)<<(uint(F)%32)&1572865 != 0 {
		goto m
	}
	G = 0
n:
	if G == 0 {
		goto o
	}
p:
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	aJ = Fn6599(m, l0, aI, i+12, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == -2 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aM + f
c:
	ag = r + 3
	if int32(1)<<(uint(ag)%32)&1572865 != 0 {
		goto r
	}
	ah = 0
s:
	if ah != 0 {
		D = c
		goto b
	}
	if c < 0 {
		goto t
	}
	ai = 1
	if 31 <= d {
		goto u
	}
	C = ai
v:
	if s == 2 {
		goto w
	}
	an = C + 1
	if uint32(c) < 128 {
		q = an
		goto d
	}
	ao = an
	ap = c
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = ao + 1
	ar = int32(uint32(ap) >> 8)
	if ar != 0 {
		ao = aq
		ap = ar
		goto x
	}
	q = aq
d:
	if c^2147483647 <= q {
		goto y
	}
	as = c + q
z:
	at = as
A:
	D = at
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return D
a:
	m.StepsLeft = a
	return 0
g:
	d = r
	goto h
i:
	s = 2
	goto j
k:
	c = 0
	goto l
m:
	G = base.B2i32(uint32(F) <= 20)
	goto n
o:
	if f == -2 {
		goto B
	}
	H = 0
C:
	I = l4&192 | H
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d <= 30 {
		goto D
	}
	az = I | 31
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(az)
	J = -1
	K = d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = J + 1
	L = int32(uint32(K) >> 7)
	if L != 0 {
		J = h
		K = L
		goto E
	}
	t = h + j
	aA = d & 127
	*(*uint8)(unsafe.Add(b, uint32(t+1))) = uint8(aA)
	if h == 0 {
		goto e
	}
	N = h & 3
	if N != 0 {
		goto F
	}
	Q = d
	R = h
G:
	if uint32(h) < 4 {
		goto e
	}
	k = Q
	l = R - 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + j
	o = 128
	aC = int32(uint32(k)>>14) | o
	*(*uint8)(unsafe.Add(b, uint32(n+2))) = uint8(aC)
	S = 3
	aD = int32(uint32(k)>>7) | o
	*(*uint8)(unsafe.Add(b, uint32(n+S))) = uint8(aD)
	aE = int32(uint32(k)>>21) | o
	*(*uint8)(unsafe.Add(b, uint32(n+1))) = uint8(aE)
	T = int32(uint32(k) >> 28)
	aF = T | o
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aF)
	U = 4
	if U < l+S {
		k = T
		l = l - U
		goto H
	}
e:
	e = t + 2
I:
	if s == 2 {
		goto J
	}
	if 128 <= c {
		goto K
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + 1
f:
	goto p
B:
	H = 32
	goto C
D:
	ay = I | d&31
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ay)
	e = j + 1
	goto I
F:
	O = 0
	P = d
	u = O
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(uint32(P) >> 7)
	aB = v | 128
	*(*uint8)(unsafe.Add(b, uint32(u+t))) = uint8(aB)
	w = u - 1
	if O-N != w {
		P = v
		u = w
		goto L
	}
	Q = v
	R = h + w
	goto G
J:
	aG = 128
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(aG)
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + 1
	goto f
K:
	V = 0
	x = 1
	W = c
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	g = V + X
	Y = int32(uint32(W) >> 8)
	if Y != 0 {
		V = g
		x = x + X
		W = Y
		goto M
	}
	aH = g | 128
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(aH)
	if g&3 != 0 {
		goto N
	}
	ab = c
	ac = g
O:
	if 3 <= uint32(g-1) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g + e + 1
	goto f
N:
	Z = 0
	y = c
	z = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(z+(g+e)))) = uint8(y)
	aa = int32(uint32(y) >> 8)
	A = z - 1
	if Z-x&3 != A {
		y = aa
		z = A
		goto R
	}
	ab = aa
	ac = g + A
	goto O
P:
	B = ab
	p = ac - 3
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 16711935
	*(*int32)(unsafe.Add(b, uint32(p+e))) = base.I32_rotr(B, int32(24))&ad | base.I32_rotr(B&ad, int32(8))
	ae = 4
	if ae < p+3 {
		B = 0
		p = p - ae
		goto S
	}
	goto Q
q:
	aL = 0
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*uint16)(unsafe.Add(b, uint32(af))) = uint16(aL)
	*(*int32)(unsafe.Add(b, uint32(l1))) = af + 2
	goto c
r:
	ah = base.B2i32(uint32(ag) <= 20)
	goto s
t:
	at = -1
	goto A
u:
	aj = d
	ak = ai
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = ak + 1
	am = int32(uint32(aj) >> 7)
	if am != 0 {
		aj = am
		ak = al
		goto T
	}
	C = al
	goto v
w:
	q = C + 3
	goto d
y:
	as = -1
	goto z
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, A, c, q, d, f, g, r, s, h, i, j, e, t, k, l int32
	var u, v, n, B, C, w, D, E, F, G, x, y, z, H, I, J int32
	var o int32
	p = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if base.B2i32(l0 == p)|base.B2i32(l1 == p) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto a
	}
	d = l0
	f = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(g == 0)|base.B2i32(g != r) != 0 {
		k = g
		l = r
		goto b
	}
	s = 1
	h = l1 + s
	i = f + s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto b
	}
	t = 1
	if e == j {
		h = h + t
		i = i + t
		goto g
	}
	k = e
	l = j
b:
	if k-l == 0 {
		goto h
	}
	u = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = u
		f = v
		goto f
	}
a:
	o = -1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
h:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if B == n {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if C == 0 {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	m.StepsLeft = b - 1
	D = Fn6736(m, d, c+8, c+12, c+4, 5)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D == 0 {
		o = w
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = F
	z = G
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn11760(m, H, I, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	o = 1
	goto c
d:
	x = 0
	y = x
	z = x
	goto i
e:
	m.StepsLeft = b
	return 0
}
func Fn6764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, c, q, r, s, g, t, h, u, v, w, i, x, y int32
	var j, z, A, B, e, f, C, D, E, k, F, G, H, l, I, J int32
	var n, K int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto e
	}
	if l2 != 1 {
		goto f
	}
	f = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = base.I32_rem_u_s(f, D)
	k = C + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(H)
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8593336)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11752(m, 36, l, n, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	l = 786691
	goto c
e:
	l = 142
	goto c
f:
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = base.I32_rem_u_s(c, r)
	g = q + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = l1 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = t ^ u
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = base.I32_rem_u_s(c+i, x)
	j = w + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	B = z ^ A
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(B)
	e = c + 2
	if l2&-2 != e {
		c = e
		goto h
	}
	if l2&1 == 0 {
		goto b
	}
	f = e
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn6770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, e, o, c, p, q, r, s, t, f, g, u, h, v int32
	var i, j, w, x, y, z, k, A, B, C, D, E int32
	d = 0
	if l0 == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11755(m, 20, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8415926)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 218, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1
	if l1 != 0 {
		goto e
	}
	f = d
	g = 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+108))
	i = v
h:
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, g, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	if j != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8415926)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524294, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6771(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = s
	g = t
	goto f
g:
	i = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = x + 1
	m.StepsLeft = a
	return c
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, j, r, s, e, t, g, h, u, v, w, i, x int32
	var y, d, f, z, A, B, k, C, D, E, F, G, H, I, l, J int32
	var n int32
	_ = p
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	p = Fn11714(m, 64)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6280(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	e = Fn6270(m, s, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u <= e {
		i = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<2)))
	i = w
c:
	d = i
d:
	if l0 != 0 {
		goto e
	}
	f = c + 8
f:
	if d != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	H = Fn6829(m, f, l1, l2, l3, G&10246)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
h:
	if l <= 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	n = J
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	x = Fn6583(m, c+12, 10793408, 28, 20, 3195)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto d
e:
	f = l0
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&2 != 0 {
		goto k
	}
	k = A
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	E = Fn6830(m, f, l1, l2, l3, z&k, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
	goto h
k:
	k = -1
	goto l
i:
	n = 0
	goto j
}
func Fn6983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, aQ, Z, aR, aa, aS, aT, h, i, ab, ac, F, n, aU, o, ad int32
	var p, ae, af, aV, ag, aW, ah, ai, q, G, j, k, aj, ak, H, r int32
	var aX, s, al, t, am, an, aY, ao, aZ, ap, aq, u, I, J, a0, c int32
	var ar, a1, K, e, a2, f, a3, g, a4, d, a5, a6, a7, a8, a9, as int32
	var at, L, v, ba, w, au, x, av, aw, bb, ax, bc, ay, az, y, N int32
	var aA, aB, O, z, bd, A, aC, B, aD, aE, be, aF, bf, aG, aH, C int32
	var P, l, aI, bg, aJ, Q, bh, D, R, E, S, aK, T, aL, bi, bj int32
	var U, V, aM, W, bk, bl, X, bm, bn, aN, aO, bo, Y int32
	m.StepsLeft = b - 1
	aP = Fn8084(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn8084(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aP != 0 {
		goto q
	}
	aa = 1
	if Z != 0 {
		Y = aa
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aS == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aT == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto r
	}
	ab = 0
s:
	if ab == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto u
	}
	n = 1
v:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != aU {
		q = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad < o {
		q = n
		goto d
	}
	if ad <= o {
		goto w
	}
x:
	if F != 0 {
		goto y
	}
	ai = -1
z:
	q = ai
d:
	G = q
i:
	if G != 0 {
		Y = aa
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k != 0 {
		goto A
	}
	aj = 0
B:
	if aj == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto D
	}
	r = 1
E:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != aX {
		u = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al < s {
		u = r
		goto e
	}
	if al <= s {
		goto F
	}
G:
	if H != 0 {
		goto H
	}
	aq = -1
I:
	u = aq
e:
	I = u
j:
	m.StepsLeft = b
	return base.B2i32(I != 0)
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b
	return base.B2i32(Z == 0)
c:
	m.StepsLeft = b
	return Y
h:
	if l3 != 0 {
		c = l3
		ar = 0
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn6441(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if J != 0 {
		c = J
		ar = J
		goto k
	}
	m.StepsLeft = b
	return -1
r:
	ab = h
	goto s
t:
	if h != 0 {
		goto J
	}
	ac = base.B2i32(i != 0)
K:
	G = ac
	goto i
J:
	ac = -1
	goto K
u:
	n = -1
	goto v
w:
	p = o<<2 - 4
	ae = o + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae - 1
	if af <= 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV+p)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(aW+p)))
	if uint32(ah) < uint32(ag) {
		q = n
		goto d
	}
	if uint32(ah) <= uint32(ag) {
		p = p - 4
		ae = af
		goto L
	}
	goto x
M:
	G = 0
	goto i
y:
	ai = 1
	goto z
A:
	aj = j
	goto B
C:
	if j != 0 {
		goto N
	}
	ak = base.B2i32(k != 0)
O:
	I = ak
	goto j
N:
	ak = -1
	goto O
D:
	r = -1
	goto E
F:
	t = s<<2 - 4
	am = s + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am - 1
	if an <= 0 {
		goto Q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(aY+t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(aZ+t)))
	if uint32(ap) < uint32(ao) {
		u = r
		goto e
	}
	if uint32(ap) <= uint32(ao) {
		t = t - 4
		am = an
		goto P
	}
	goto G
Q:
	I = 0
	goto j
H:
	aq = 1
	goto I
k:
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = -1
	m.StepsLeft = b - 1
	e = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if d == 0 {
		l = K
		goto b
	}
	m.StepsLeft = b - 1
	a6 = Fn8083(m, l0, l1, e, f, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		l = K
		goto b
	}
	m.StepsLeft = b - 1
	a8 = Fn8083(m, l0, l2, g, d, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		l = K
		goto b
	}
	if g != 0 {
		goto R
	}
	as = 0
S:
	if as == 0 {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		goto U
	}
	v = 1
V:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != ba {
		y = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au < w {
		y = v
		goto f
	}
	if au <= w {
		goto W
	}
X:
	if L != 0 {
		goto Y
	}
	az = -1
Z:
	y = az
f:
	N = y
l:
	if N != 0 {
		l = 1
		goto b
	}
	if d != 0 {
		goto aa
	}
	aA = 0
ab:
	if aA == 0 {
		goto ac
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto ad
	}
	z = 1
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != bd {
		C = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC < A {
		C = z
		goto g
	}
	if aC <= A {
		goto af
	}
ag:
	if O != 0 {
		goto ah
	}
	aH = -1
ai:
	C = aH
g:
	P = C
m:
	l = base.B2i32(P != 0)
b:
	if c != 0 {
		goto aj
	}
n:
	m.StepsLeft = b - 1
	Fn6444(m, ar)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Y = l
	goto c
R:
	as = e
	goto S
T:
	if e != 0 {
		goto ak
	}
	at = base.B2i32(g != 0)
al:
	N = at
	goto l
ak:
	at = -1
	goto al
U:
	v = -1
	goto V
W:
	x = w<<2 - 4
	av = w + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = av - 1
	if aw <= 0 {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(bb+x)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(bc+x)))
	if uint32(ay) < uint32(ax) {
		y = v
		goto f
	}
	if uint32(ay) <= uint32(ax) {
		x = x - 4
		av = aw
		goto am
	}
	goto X
an:
	N = 0
	goto l
Y:
	az = 1
	goto Z
aa:
	aA = f
	goto ab
ac:
	if f != 0 {
		goto ao
	}
	aB = base.B2i32(d != 0)
ap:
	P = aB
	goto m
ao:
	aB = -1
	goto ap
ad:
	z = -1
	goto ae
af:
	B = A<<2 - 4
	aD = A + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD - 1
	if aE <= 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(be+B)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(bf+B)))
	if uint32(aG) < uint32(aF) {
		C = z
		goto g
	}
	if uint32(aG) <= uint32(aF) {
		B = B - 4
		aD = aE
		goto aq
	}
	goto ag
ar:
	P = 0
	goto m
ah:
	aH = 1
	goto ai
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aI != 0 {
		goto as
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = bg - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(bh+aJ<<2)))
	if uint32(Q) <= uint32(D) {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = Q - D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R - E
	S = 1
	aK = (R - S) & 15
	if E&S == 0 {
		U = E
		V = aK
		goto p
	}
	T = 1
	aL = E - T
	if R&15 != T {
		U = aL
		V = aK - T
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	U = aL
	V = 15
p:
	if Q == D+S {
		goto o
	}
	aM = U
	W = V
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto au
	}
	X = W - 1
av:
	if X != 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bn
	aN = 15
ax:
	aO = aM - 2
	if aO != 0 {
		aM = aO
		W = aN
		goto at
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	goto n
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI - 1
	goto n
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	X = 15
	goto av
aw:
	aN = X - 1
	goto ax
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, k, l, n, f, o, p, q, r, s, t, c, u int32
	var v, w, g, x, y, z, A, B, C, D, E, F, d, G int32
	e = 0
	if 1 < uint32(l3) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if base.B2i32(k == 0) == 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	l = Fn6917(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
d:
	f = 0
	if base.B2i32(l2 == f)|l3 == f {
		goto e
	}
	if l2|base.B2i32(l3 != 1) == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn8066(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn6916(m, l0, c, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l5)))
	B = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	C = Fn6916(m, l0, l1, A, B, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn8085(m, l0, l1, c, l1, l6)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = base.B2i32(E != 0)
c:
	m.StepsLeft = a - 1
	Fn8063(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	o = Fn6916(m, l0, l1, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
f:
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	s = Fn6916(m, l0, l1, q, r, l6)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612040)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 524304, g, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, f, s, g, t, h, u, v, c, w, x, d, e, y, i int32
	var j, z, k, A, l, B, n, o, p int32
	if l4 == 0 {
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	if l2 != 0 {
		goto c
	}
d:
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		o = h
		goto e
	}
	c = int32(uint32(l1) >> 3)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(w) <= uint32(c) {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = z + c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 1
	B = int32(int64(A) | int64(l<<(uint(l1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(B)
	n = l
h:
	o = n
e:
	p = base.B2i32(o != 0)
i:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8575560)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if t == 0 {
		p = g
		goto i
	}
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = c + 1
	m.StepsLeft = b - 1
	e = Fn11757(m, x, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		n = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = d - i
	if j != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	goto g
j:
	base.MemoryFill(m, i+e, int32(0), j)
	goto k
}
func Fn7263(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, b, t, c, h, e, u, n, v, i, f, w, o, x, j, g int32
	var y, p, z, q, k, l, A int32
	var B, C, D, E, F, G, r, H, I int64
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		c = b + 12
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = 0
		if base.B2i32(h == e)|e == e {
			m.StepsLeft = d - 1
			u = Fn23713(m, h)
			a = m.M
			d = m.StepsLeft
			n = u
		} else {
			n = e
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8674962
		v = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
		B = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = 0
		if base.B2i32(i == f)|f == f {
			m.StepsLeft = d - 1
			w = Fn23713(m, i)
			a = m.M
			d = m.StepsLeft
			o = w
		} else {
			o = f
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8681485
		x = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
		D = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = E
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		g = 0
		if base.B2i32(j == g)|g == g {
			m.StepsLeft = d - 1
			y = Fn23713(m, j)
			a = m.M
			d = m.StepsLeft
			p = y
		} else {
			p = g
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8790800
		z = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
		F = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = G
		q = 3
	} else {
		q = 0
	}
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(k))) = r
	l = l0 + q*20
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = I
	m.G0 = b + 32
	m.StepsLeft = d
	return
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, p, q, r, s, t, u, v int32
	var d, i, w, x, y, z, A, B, C, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+104))
	if n != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
f:
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn7019(m, d, c+4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6509(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6509(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
c:
	e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	f = Fn7019(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	if g < f {
		goto j
	}
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	h = f
	goto k
l:
	m.StepsLeft = b - 1
	u = Fn7307(m, l0, l1, l4, l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto f
d:
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	if o == p {
		goto l
	}
	goto e
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = i
	goto h
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aI, d, H, aJ, U, V, aK, aL, aM, aN, aO, aP, aQ, aR, I, e int32
	var f, W, X, Y, Z, aa, ab, ac, ad, ae, J, K, g, h, k, af int32
	var aS, ag, aT, l, aU, L, aV, ah, D, N, aW, n, ai, aX, O, aY int32
	var aZ, o, a0, a1, aj, a2, p, ak, a3, al, a4, a5, q, a6, a7, a8 int32
	var r, a9, ba, am, bb, s, bc, bd, be, t, bf, an, bg, bh, E, bi int32
	var bj, bk, bl, b, ao, ap, aq, ar, as, at, au, av, aw, P, Q, i int32
	var j, u, ax, bm, ay, bn, v, bo, R, bp, az, F, S, bq, w, aA int32
	var br, T, bs, bt, x, bu, bv, aB, bw, y, aC, bx, aD, by, bz, z int32
	var bA, bB, bC, A, bD, bE, aE, bF, B, bG, bH, bI, C, bJ, aF, bK int32
	var bL, G, bM, bN, bO, bP, bQ, bR, bS, aG, bT, aH int32
	aI = m.G0
	d = aI - 400
	m.G0 = d
	m.StepsLeft = c - 1
	H = Fn8464(m, l0, 8943813, l3)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	U = 0
	V = d + 160
	m.StepsLeft = c - 1
	aK = Fn8462(m, l2, 32, V, U, H)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8442(m, H)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	aG = U
d:
	m.StepsLeft = c - 1
	Fn6420(m, d+160, 64)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aH = aG
e:
	m.G0 = d + 400
	m.StepsLeft = c
	return aH
a:
	m.StepsLeft = c
	return 0
b:
	aH = 0
	goto e
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	aO = aN & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+191)))
	aQ = aP&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(d)+191)) = uint8(aQ)
	m.StepsLeft = c - 1
	Fn7324(m, d, V)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = d + 320
	m.StepsLeft = c - 1
	Fn7331(m, I, d+80)
	a = m.M
	c = m.StepsLeft
	e = d + 272
	m.StepsLeft = c - 1
	Fn7329(m, e, d, I)
	a = m.M
	c = m.StepsLeft
	f = d + 224
	m.StepsLeft = c - 1
	Fn7329(m, f, d+40, I)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(f)+32))
	X = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+36))
	K = 19
	g = 25
	h = 26
	k = ((W+(X+(Y+(Z+(aa+(ab+(ac+(ad+(ae+(J*K+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+J)>>(uint(g)%32)*K + ae
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
	af = 16
	aS = int32(uint32(k) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aS)
	ag = 8
	aT = int32(uint32(k) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aT)
	l = ad + k>>(uint(h)%32)
	aU = int32(uint32(l) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(aU)
	L = 6
	aV = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aV)
	ah = 24
	D = 3
	N = 2
	aW = int32(uint32(k)>>(uint(ah)%32))&D | l<<(uint(N)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(aW)
	n = ac + l>>(uint(g)%32)
	ai = 13
	aX = int32(uint32(n) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aX)
	O = 5
	aY = int32(uint32(n) >> (uint(O) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(aY)
	aZ = n<<(uint(D)%32) | int32(uint32(l&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(aZ)
	o = ab + n>>(uint(h)%32)
	a0 = int32(uint32(o) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a0)
	a1 = int32(uint32(o) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a1)
	aj = 21
	a2 = o<<(uint(O)%32) | int32(uint32(n&65011712)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a2)
	p = aa + o>>(uint(g)%32)
	ak = 18
	a3 = int32(uint32(p) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(a3)
	al = 10
	a4 = int32(uint32(p) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a4)
	a5 = int32(uint32(p) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(a5)
	q = Z + p>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(q)
	a6 = p<<(uint(L)%32) | int32(uint32(o&33030144)>>(uint(K)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a6)
	a7 = int32(uint32(q) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(a7)
	a8 = int32(uint32(q) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(a8)
	r = Y + q>>(uint(g)%32)
	a9 = int32(uint32(r) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(a9)
	ba = int32(uint32(r) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ba)
	am = 1
	bb = int32(uint32(q)>>(uint(ah)%32))&am | r<<(uint(am)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(bb)
	s = X + r>>(uint(h)%32)
	bc = int32(uint32(s) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(bc)
	bd = int32(uint32(s) >> (uint(O) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(bd)
	be = s<<(uint(D)%32) | int32(uint32(r&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(be)
	t = W + s>>(uint(g)%32)
	bf = int32(uint32(t) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(bf)
	an = 4
	bg = int32(uint32(t) >> (uint(an) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(bg)
	bh = t<<(uint(an)%32) | int32(uint32(s&31457280)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(bh)
	E = J + t>>(uint(h)%32)
	bi = int32(uint32(E) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(bi)
	bj = int32(uint32(E) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(bj)
	bk = int32(uint32(E&33292288) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bk)
	bl = E<<(uint(L)%32) | int32(uint32(t&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bl)
	b = d + 368
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Q = 19
	i = 25
	j = 26
	u = ((ao+(ap+(aq+(ar+(as+(at+(au+(av+(aw+(P*Q+16777216)>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32)+P)>>(uint(i)%32)*Q + aw
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	ax = 16
	bm = int32(uint32(u) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bm)
	ay = 8
	bn = int32(uint32(u) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bn)
	v = av + u>>(uint(j)%32)
	bo = int32(uint32(v) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bo)
	R = 6
	bp = int32(uint32(v) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bp)
	az = 24
	F = 3
	S = 2
	bq = int32(uint32(u)>>(uint(az)%32))&F | v<<(uint(S)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bq)
	w = au + v>>(uint(i)%32)
	aA = 13
	br = int32(uint32(w) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(br)
	T = 5
	bs = int32(uint32(w) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bs)
	bt = w<<(uint(F)%32) | int32(uint32(v&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bt)
	x = at + w>>(uint(j)%32)
	bu = int32(uint32(x) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bu)
	bv = int32(uint32(x) >> (uint(F) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bv)
	aB = 21
	bw = x<<(uint(T)%32) | int32(uint32(w&65011712)>>(uint(aB)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bw)
	y = as + x>>(uint(i)%32)
	aC = 18
	bx = int32(uint32(y) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bx)
	aD = 10
	by = int32(uint32(y) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(by)
	bz = int32(uint32(y) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bz)
	z = ar + y>>(uint(j)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(z)
	bA = y<<(uint(R)%32) | int32(uint32(x&33030144)>>(uint(Q)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bA)
	bB = int32(uint32(z) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bB)
	bC = int32(uint32(z) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bC)
	A = aq + z>>(uint(i)%32)
	bD = int32(uint32(A) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bD)
	bE = int32(uint32(A) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bE)
	aE = 1
	bF = int32(uint32(z)>>(uint(az)%32))&aE | A<<(uint(aE)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bF)
	B = ap + A>>(uint(j)%32)
	bG = int32(uint32(B) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bG)
	bH = int32(uint32(B) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bH)
	bI = B<<(uint(F)%32) | int32(uint32(A&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bI)
	C = ao + B>>(uint(i)%32)
	bJ = int32(uint32(C) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bJ)
	aF = 4
	bK = int32(uint32(C) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bK)
	bL = C<<(uint(aF)%32) | int32(uint32(B&31457280)>>(uint(aB)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bL)
	G = P + C>>(uint(j)%32)
	bM = int32(uint32(G) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bM)
	bN = int32(uint32(G) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bN)
	bO = int32(uint32(G&33292288) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bO)
	bP = G<<(uint(R)%32) | int32(uint32(C&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	bS = bQ ^ bR<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bS)
	aG = 1
	goto d
}
func Fn7408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, j, k, I, c, l, ac, n, ad, J, K, ae, L, o int32
	var p, q, N, O, d, r, af, s, ag, P, Q, ah, R, t, u, v int32
	var S, T, e, w, ai, x, aj, U, V, ak, W, y, f, g, X, Y int32
	var z, Z, aa, A, B, C, h, ab, D, E, i int32
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if F != G {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k != 0 {
		goto d
	}
	I = 0
e:
	if I == 0 {
		goto f
	}
	c = j
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	n = Fn6294(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	J = Fn6294(m, ad)
	b = m.M
	a = m.StepsLeft
	if n != J {
		L = J
		goto h
	}
	K = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ae != 0 {
		c = c + K
		l = l + K
		goto g
	}
	L = n
h:
	o = n - L
i:
	if o != 0 {
		i = o
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q != 0 {
		goto j
	}
	N = 0
k:
	if N == 0 {
		goto l
	}
	d = p
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	s = Fn6294(m, af)
	b = m.M
	a = m.StepsLeft
	ag = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	P = Fn6294(m, ag)
	b = m.M
	a = m.StepsLeft
	if s != P {
		R = P
		goto n
	}
	Q = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ah != 0 {
		d = d + Q
		r = r + Q
		goto m
	}
	R = s
n:
	t = s - R
o:
	if t != 0 {
		i = t
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if v != 0 {
		goto p
	}
	S = 0
q:
	if S == 0 {
		goto r
	}
	e = u
	w = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	x = Fn6294(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	m.StepsLeft = a - 1
	U = Fn6294(m, aj)
	b = m.M
	a = m.StepsLeft
	if x != U {
		W = U
		goto t
	}
	V = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ak != 0 {
		e = e + V
		w = w + V
		goto s
	}
	W = x
t:
	y = x - W
u:
	if y != 0 {
		i = y
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if g != 0 {
		goto v
	}
	X = 0
w:
	if X == 0 {
		goto x
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(z == 0)|base.B2i32(z != Z) != 0 {
		D = z
		E = Z
		goto b
	}
	aa = 1
	A = f + aa
	B = g + aa
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if h == 0 {
		D = h
		E = C
		goto b
	}
	ab = 1
	if h == C {
		A = A + ab
		B = B + ab
		goto y
	}
	D = h
	E = C
b:
	i = D - E
a:
	m.StepsLeft = a
	return i
c:
	if F < G {
		goto z
	}
	H = 1
A:
	m.StepsLeft = a
	return H
z:
	H = -1
	goto A
d:
	I = j
	goto e
f:
	if j == 0 {
		o = base.B2i32(k != 0)
		goto i
	}
	m.StepsLeft = a
	return -1
j:
	N = p
	goto k
l:
	O = 0
	if p == O {
		t = base.B2i32(q != O)
		goto o
	}
	m.StepsLeft = a
	return -1
p:
	S = u
	goto q
r:
	T = 0
	if u == T {
		y = base.B2i32(v != T)
		goto u
	}
	m.StepsLeft = a
	return -1
v:
	X = f
	goto w
x:
	if f != 0 {
		goto B
	}
	Y = base.B2i32(g != 0)
C:
	m.StepsLeft = a
	return Y
B:
	Y = -1
	goto C
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, l, n, e, o, p, q, f, g, r, s, t, u int32
	var v, w, x, y, z, A, B, C, h, D, i int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 24, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11758(m, p, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if l3 == f {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn6307(m, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8040(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6430(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8243(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11758(m, y, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411570)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524299, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	i = 1
	goto f
g:
	m.StepsLeft = a - 1
	d = Fn6600(m, 45663472)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto d
	}
	goto h
i:
	m.StepsLeft = a - 1
	e = Fn6432(m, 3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, e, k, g, u, l, v, w, h, x, y, z, d, i, n int32
	var A, B, C, o, j, D, p, E, F, G, H, q, r, I, s, J int32
	var K, c int32
	f = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == f {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto d
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn6338(m, l0, 8959600, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 1 {
		c = s
		goto a
	}
c:
	c = -1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
d:
	if k <= 0 {
		c = f
		goto a
	}
	g = e + 14
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	h = 2
	m.StepsLeft = b - 1
	x = Fn6338(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < 2 {
		c = h
		goto a
	}
	d = 1
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 35
	A = base.I32_div_u_s(d, n)
	if d == A*n {
		goto f
	}
	o = i
g:
	j = e + 14
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	m.StepsLeft = b - 1
	G = Fn6338(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 2 {
		goto c
	}
	q = o + 2
	r = d + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < I {
		d = r
		i = q
		goto e
	}
	c = q
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	B = Fn6338(m, l0, 9041129, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 2 {
		goto c
	}
	o = i + 2
	goto g
}
func Fn7603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, r, s, t, f, u, v, l, w, n, x, y, z, o int32
	var A, B, C, g, d, D, E, F, G, p, H, I, J, K, L, h int32
	var i, j, N, k int32
	e = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if r&512 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn8461(m, f, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	o = l0
i:
	m.StepsLeft = a - 1
	A = Fn8456(m, o, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	k = 0
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn8422(m, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = i
	goto d
c:
	g = -1
	m.StepsLeft = a - 1
	d = Fn8423(m, l4, l3, l5)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		i = g
		j = e
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn7600(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = g
		goto e
	}
	if l0 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = G
k:
	m.StepsLeft = a - 1
	H = Fn8438(m, d, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		h = g
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	K = Fn7601(m, d, l1, l2, c+16, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
e:
	i = h
	j = d
	goto b
f:
	m.StepsLeft = a - 1
	s = Fn8456(m, l0, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	i = e
	j = e
	goto b
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, l, 8412379)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = l
	goto d
h:
	o = f
	goto i
j:
	p = 0
	goto k
}
func Fn7674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, c, v, w, x, g, y, z, j, k, A, l, B, C, n int32
	var o, D, f, E, p, h, F, G, H, I, q, i, J, e int32
	var r, s, K, L, N, t int64
	_ = E
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v - 23 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	g = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	if base.B2i32(uint32(z-48) < 10) == 0 {
		e = d
		goto a
	}
	j = 1
	k = g + j
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = A - j
	if k < l {
		g = k
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	if C != 90 {
		e = d
		goto a
	}
	if l1 != 0 {
		goto h
	}
	n = 8
	o = c + n
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 1000000000
	m.StepsLeft = b - 1
	E = Fn23525(m, 0, s, f+n)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = base.I64_div_u_s(K, s)
	if o != 0 {
		goto i
	}
j:
	m.G0 = f + 16
	N = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = N
k:
	p = 0
	m.StepsLeft = b - 1
	h = Fn7104(m, p, t, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if h == 0 {
		i = d
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn7105(m, c+8, c+4, l0, h)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		i = d
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= H|I {
		goto l
	}
	q = 1
m:
	i = q
d:
	m.StepsLeft = b - 1
	Fn7101(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	e = i
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 15 {
		e = d
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 13 {
		goto b
	}
	e = d
	goto a
h:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	t = r
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(o))) = L
	goto j
c:
	m.StepsLeft = b
	return 0
l:
	q = -1
	goto m
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, d, f, x, y, z int32
	_, _, _, _, _, _, _ = h, j, l, o, q, u, y
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9059171
	m.StepsLeft = b - 1
	h = Fn6354(m, l2, 9015948, c+32)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn6354(m, l2, 8666906, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	o = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	q = Fn6354(m, l2, 9017144, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	u = Fn6558(m, l2, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	y = Fn6354(m, l2, 8511344, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	j = Fn7561(m, l2, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, e, o, h, p, g, i, q, j, r, s, k, t, l int32
	var d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	f = c & 2
	if l2 != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	if c&4 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
d:
	if f == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&4 == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	if c&1 != 0 {
		goto g
	}
	e = 8256
	o = base.B2i32(c&e == e)
	if c&e == e {
		goto h
	}
	h = 4
i:
	if f|o != 0 {
		d = h
		goto a
	}
	if c&8 == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if p&7 == 0 {
		goto c
	}
	m.StepsLeft = a
	return 5
g:
	m.StepsLeft = a
	return int32(uint32(c)>>4) & 1
h:
	h = 3
	goto i
c:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if q != 64 {
		goto j
	}
	m.StepsLeft = a - 1
	j = Fn7468(m, l1, 126)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto k
	}
	if 0 <= j {
		goto l
	}
m:
	d = 1
	goto a
e:
	g = 0
	if c&4 == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if base.B2i32(i == 0)|i&-193 != 0 {
		d = g
		goto a
	}
	goto b
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
l:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	k = Fn7450(m, s, j)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = base.B2i32(0 < t)
o:
	if l == 0 {
		d = 0
		goto a
	}
	goto m
n:
	l = 0
	goto o
}
func Fn8324(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, j, c, k, l, n, o, p, q, g, r, s, h, t, i int32
	var u, v, w, f int32
	var x, y int64
	e = 0
	m.StepsLeft = d - 1
	b = Fn11755(m, 60, 9059171, e)
	a = m.M
	d = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589936640
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = d - 1
	g = Fn6554(m, q)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	f = 1
b:
	m.StepsLeft = d
	return f
a:
	m.StepsLeft = d
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = d - 1
	i = Fn6310(m, h, t)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if i == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto d
}
func Fn8343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, g, o, i, p, h, q, e, f, r, j, d, s, t, u int32
	var v, w, x, k, y int32
	var z, A, B, C, l, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn8591(m, l6)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	i = Fn7031(m, l7, 8871133, l8)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	h = Fn7027(m, i)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	k = 0
c:
	m.StepsLeft = c - 1
	Fn6769(m, i)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 112
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
b:
	e = b + 32
	f = 0
	if base.B2i32(g == f)|f == f {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8428640
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8405940
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8563669
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = E
	m.StepsLeft = c - 1
	v = Fn7029(m, h, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7028(m, h)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = base.B2i32(0 < v)
	goto c
d:
	m.StepsLeft = c - 1
	r = Fn23713(m, g)
	a = m.M
	c = m.StepsLeft
	j = r
	goto e
}
func Fn8344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, q, d, f, r, h, s, t, u, i int32
	var v, e int32
	var j, w, x int64
	k = m.G0
	c = k - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8493769)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 408 {
		e = -1
		goto b
	}
c:
	if uint32(l1-2) < 4294967293 {
		e = -2
		goto b
	}
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8712353
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = x
	m.StepsLeft = b - 1
	h = Fn8432(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != -2 {
		e = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8711877)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&8 != 0 {
		goto g
	}
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, w, d, k, h, l, x, n, o, f, p, i, q, y, r, s int32
	var t, g, j, z, A, B, u, C, D, E, F, G, H, I, J, K int32
	var v, L, N, e int32
	c = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	if l0 == c {
		e = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	h = l1
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn23706(m, 8797163, l)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto f
	}
c:
	f = 0
h:
	if l2 != 0 {
		goto i
	}
	g = c
j:
	if f|g == 0 {
		e = c
		goto a
	}
	if g == 0 {
		goto d
	}
	j = l0 + 68
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	A = Fn6737(m, g, j, z, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if u == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn6439(m, D, u, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	e = c
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
g:
	f = h
	goto h
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	i = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn23706(m, 8417031, q)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto l
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto k
	}
e:
	t = 0
m:
	g = t
	goto j
l:
	t = i
	goto m
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l0 + 9
	if f != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn8368(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		e = c
		goto a
	}
o:
	v = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	N = L | v
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(N)
	e = v
	goto a
b:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	F = Fn6737(m, f, d+4, 57, d+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = c
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+8))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if H == I {
		goto o
	}
	e = c
	goto a
}
func Fn8374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, p, i, c, e, q, r, s, t, u, j, v, k, d, w int32
	var x, y, l, z, n, A, o, B, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		goto e
	}
	l = 116
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, n, 8723668)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, l, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = n
d:
	m.StepsLeft = a
	return f
e:
	h = 32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(b, uint32(p)))
	switch i - 1034 {
	case 0:
		c = h
		goto b
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		c = h
		goto b
	}
	c = 57
b:
	m.StepsLeft = a - 1
	e = Fn6310(m, g+9, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn6571(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 32
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(b, uint32(v)))
	switch k - 1034 {
	case 0:
		d = j
		goto c
	case 1:
		goto h
	default:
	}
	if k == 1087 {
		d = j
		goto c
	}
	d = 57
c:
	m.StepsLeft = a - 1
	w = Fn7427(m, l0, t, -1, 0, e, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = 1
		goto d
	}
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 524299
	goto f
g:
	c = 56
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	d = 56
	goto c
}
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, o, i, g, j, k, p, l, q, d, e, n, b, f int32
	c = 0
	if l1 == c {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if k == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	switch d - 1034 {
	case 0:
		e = l
		goto b
	case 1:
		goto g
	default:
	}
	if d == 1087 {
		e = l
		goto b
	}
	e = 57
b:
	if uint32(p) < uint32(e) {
		f = c
		goto a
	}
	n = 32
	switch d - 1034 {
	case 0:
		b = n
		goto c
	case 1:
		goto h
	default:
	}
	if d == 1087 {
		b = n
		goto c
	}
	b = 57
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, k, b)
d:
	f = 1
a:
	return f
f:
	h = 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	switch i - 1034 {
	case 0:
		g = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		g = h
		goto e
	}
	g = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto d
g:
	e = 56
	goto b
h:
	b = 56
	goto c
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, n, i, f, j, o, k, p, c, d, l, b, g int32
	e = 0
	if l1 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		g = e
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	switch c - 1034 {
	case 0:
		d = k
		goto a
	case 1:
		goto g
	default:
	}
	if c == 1087 {
		d = k
		goto a
	}
	d = 57
a:
	if uint32(o) < uint32(d) {
		g = e
		goto d
	}
	l = 32
	switch c - 1034 {
	case 0:
		b = l
		goto b
	case 1:
		goto h
	default:
	}
	if c == 1087 {
		b = l
		goto b
	}
	b = 57
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, j+9, b)
c:
	g = 1
d:
	return g
f:
	h = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	switch i - 1034 {
	case 0:
		f = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		f = h
		goto e
	}
	f = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto c
g:
	d = 56
	goto a
h:
	b = 56
	goto b
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, n, o, p, q, r, s, t, u, f, v, g int32
	var w, h, x, i, y, z, A, B, C, j, D, E int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 36, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411552)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8422(m, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8423(m, l2, l0, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, g, 8411552)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = g
d:
	m.StepsLeft = a - 1
	Fn8422(m, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8444(m, c, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	if l1 != 0 {
		goto e
	}
f:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	if r&4 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto i
	}
	f = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = u&-1025 | f
	m.StepsLeft = a
	return c
e:
	e = -1
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn8436(m, d, e, e, 15, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		i = d
		goto d
	}
	goto f
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8422(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	f = 1024
	goto j
}
func Fn8545(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, e, f, o, c, p, g, h, q, r, s, t, i, u, v int32
	var j, w, k, x, y, l, z int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if n != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	base.MemoryFill(m, l0, int32(0), int32(156))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	goto g
e:
	m.StepsLeft = b - 1
	Fn11758(m, l, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = y
	goto e
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g - h
	if h < g {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn11758(m, q, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn11509(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = c
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, j, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, d, p, i, f, j, q, k, r, s, t, l, h, n int32
	var u, v, w, x, y, z, A, B, C, e int32
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 == g {
		e = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if p != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = B
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == i {
		e = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if j != 0 {
		goto d
	}
	if f != 1 {
		goto e
	}
	h = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l2 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+92))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, c+12, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if f != 1 {
		goto h
	}
	k = 0
i:
	m.StepsLeft = b - 1
	r = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, q, l1, c+12, k+l3, l2, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto j
	}
	l = -1
k:
	e = l
	goto a
h:
	k = f
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	l = t
	goto k
e:
	h = f
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, n, l1, c+12, l3+h, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
	goto a
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, y, k, z, p, q, A, r, s, B, g, l, C int32
	var n, D, t, u, E, v, w, o, h, F, x, d, G, H, I, J int32
	var K, L, N, O, P int32
	var e int64
	_ = L
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	f = l2
	j = 8891480
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	k = Fn6294(m, y)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	p = Fn6294(m, z)
	a = m.M
	b = m.StepsLeft
	if k != p {
		r = p
		goto e
	}
	q = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		f = f + q
		j = j + q
		goto d
	}
	r = k
e:
	if k-r == 0 {
		goto f
	}
	g = l2
	l = 8887571
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	n = Fn6294(m, C)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	t = Fn6294(m, D)
	a = m.M
	b = m.StepsLeft
	if n != t {
		v = t
		goto h
	}
	u = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		g = g + u
		l = l + u
		goto g
	}
	v = n
h:
	if n-v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w + 4
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	h = 0
	if base.B2i32(o == h)|h == h {
		goto i
	}
	x = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555779
c:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	d = Fn8420(m, l0, l2, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn6901(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn8429(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn6902(m, d, i+-4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn8422(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.G0 = c - -64
	m.StepsLeft = b
	return P
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s + 4
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8473559
	goto c
i:
	m.StepsLeft = b - 1
	F = Fn23713(m, o)
	a = m.M
	b = m.StepsLeft
	x = F
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn8636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aI, d, o, y, z, g, aJ, A, p, B, h, i, C, q, D int32
	var E, F, G, H, I, J, K, L, N, O, P, r, Q, R, S, T int32
	var U, V, j, W, X, Y, Z, aa, ab, ac, ad, s, e, ae, t, af int32
	var k, l, ag, u, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var v, at, au, av, aw, ax, ay, n, az, aA, aB, aC, aD, aE, aF, w int32
	var aG, f, x, aH int32
	var aK, aL int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l2 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+396))
	if aI&-2 == 2 {
		aH = 0
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+368))
	o = *(*int32)(unsafe.Add(b, uint32(c)+376))
	if o != 0 {
		goto d
	}
	s = l1
	e = l2
e:
	if uint32(d) <= uint32(e) {
		goto f
	}
	f = e
g:
	if f == 0 {
		goto a
	}
	if f == 0 {
		x = f
		goto b
	}
	base.MemoryCopy(m, c+200, s+e-f, f)
	x = f
b:
	*(*int32)(unsafe.Add(b, uint32(c)+376)) = x
a:
	aH = 1
c:
	m.StepsLeft = a
	return aH
d:
	y = c + 200
	z = y + o
	g = d - o
	if uint32(l2) < uint32(g) {
		goto h
	}
	if g != 0 {
		goto i
	}
j:
	if uint32(d) <= uint32(d) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(c)+376)) = 0
	s = g + l1
	e = l2 - g
	goto e
h:
	if l2 != 0 {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+376))
	x = aJ + l2
	goto b
m:
	base.MemoryCopy(m, z, l1, l2)
	goto n
i:
	base.MemoryCopy(m, z, l1, g)
	goto j
k:
	A = int32(uint32(d) >> 3)
	p = y
	B = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A != 0 {
		goto p
	}
	ac = p
q:
	m.StepsLeft = a - 1
	Fn8604(m, c)
	b = m.M
	a = m.StepsLeft
	ad = B - d
	if uint32(d) <= uint32(ad) {
		p = ac
		B = ad
		goto o
	}
	goto l
p:
	h = p
	i = c
	C = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int64)(unsafe.Add(b, uint32(i)))
	q = 4
	D = *(*int32)(unsafe.Add(b, uint32(h+q)))
	E = -1431655766
	F = 3
	G = -858993460
	H = 5
	I = -252645136
	J = D & E * F & G * H & I
	K = 17
	L = *(*int32)(unsafe.Add(b, uint32(h)))
	N = 16
	O = 1431655765
	P = L & O
	r = 1
	Q = 858993459
	R = (int32(uint32(P)>>(uint(r)%32)) | P) & Q
	S = 2
	T = 252645135
	U = (int32(uint32(R)>>(uint(S)%32)) | R) & T
	V = int32(uint32(U)>>(uint(q)%32)) | U
	j = 8
	W = D & O
	X = (int32(uint32(W)>>(uint(r)%32)) | W) & Q
	Y = (int32(uint32(X)>>(uint(S)%32)) | X) & T
	Z = (int32(uint32(Y)>>(uint(q)%32)) | Y) & 16711935
	*(*int64)(unsafe.Add(b, uint32(i))) = aK ^ (base.I64_extend_i32_u(J*K&-16777216|int32(uint32(L&E*F&G*H&I*K&-16711936*257)>>(uint(N)%32))|J*4352&16711680)<<32 | base.I64_extend_i32_u(V&255|int32(uint32(V)>>(uint(j)%32))&65280|(int32(uint32(Z)>>(uint(j)%32))|Z)<<(uint(N)%32)))
	aa = h + j
	ab = C - r
	if ab != 0 {
		h = aa
		i = i + j
		C = ab
		goto r
	}
	ac = aa
	goto q
f:
	if uint32(d) <= uint32(e) {
		goto s
	}
	aG = e
t:
	f = aG
	goto g
s:
	ae = int32(uint32(d) >> 3)
	t = s
	af = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != 0 {
		goto v
	}
	aF = t
w:
	m.StepsLeft = a - 1
	Fn8604(m, c)
	b = m.M
	a = m.StepsLeft
	w = af - d
	if uint32(d) <= uint32(w) {
		t = aF
		af = w
		goto u
	}
	aG = w
	goto t
v:
	k = t
	l = c
	ag = ae
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int64)(unsafe.Add(b, uint32(l)))
	u = 4
	ah = *(*int32)(unsafe.Add(b, uint32(k+u)))
	ai = -1431655766
	aj = 3
	ak = -858993460
	al = 5
	am = -252645136
	an = ah & ai * aj & ak * al & am
	ao = 17
	ap = *(*int32)(unsafe.Add(b, uint32(k)))
	aq = 16
	ar = 1431655765
	as = ap & ar
	v = 1
	at = 858993459
	au = (int32(uint32(as)>>(uint(v)%32)) | as) & at
	av = 2
	aw = 252645135
	ax = (int32(uint32(au)>>(uint(av)%32)) | au) & aw
	ay = int32(uint32(ax)>>(uint(u)%32)) | ax
	n = 8
	az = ah & ar
	aA = (int32(uint32(az)>>(uint(v)%32)) | az) & at
	aB = (int32(uint32(aA)>>(uint(av)%32)) | aA) & aw
	aC = (int32(uint32(aB)>>(uint(u)%32)) | aB) & 16711935
	*(*int64)(unsafe.Add(b, uint32(l))) = aL ^ (base.I64_extend_i32_u(an*ao&-16777216|int32(uint32(ap&ai*aj&ak*al&am*ao&-16711936*257)>>(uint(aq)%32))|an*4352&16711680)<<32 | base.I64_extend_i32_u(ay&255|int32(uint32(ay)>>(uint(n)%32))&65280|(int32(uint32(aC)>>(uint(n)%32))|aC)<<(uint(aq)%32)))
	aD = k + n
	aE = ag - v
	if aE != 0 {
		k = aD
		l = l + n
		ag = aE
		goto x
	}
	aF = aD
	goto w
}
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, o, d, e, f, p, k, q, g, h, l, r, s, t, u, v int32
	var w, i, x, y, z, A, n, c, B, C int32
	j = 0
	o = m.G0
	d = o - 80
	m.G0 = d
	e = -1
	m.StepsLeft = a - 1
	f = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8593(m, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k <= 0 {
		c = e
		goto b
	}
	if l1 <= 0 {
		goto c
	}
	g = j
	h = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 16711935
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = base.I32_rotr(h, int32(24))&l | base.I32_rotr(h&l, int32(8))
	m.StepsLeft = a - 1
	r = Fn8453(m, f, l4, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn8454(m, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn8454(m, f, d+76, 4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto b
	}
	i = g + k
	if i <= l1 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn8456(m, f, d, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	n = l1 - g
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+g, d, n)
c:
	c = 0
b:
	m.StepsLeft = a - 1
	Fn6420(m, d, 64)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = d + 80
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	x = Fn8456(m, f, l0+g, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = e
		goto b
	}
	if i < l1 {
		g = i
		h = h + 1
		goto d
	}
	goto c
	goto c
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, c, s, j, t, k, e, l, n, f, u, v, w, x, y int32
	var g, o, z, A, h, p, q, B, C, D, E, F, G, d int32
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s != 0 {
		goto d
	}
	e = i
e:
	switch l3 {
	case 0:
		g = i
		goto c
	default:
	case 2:
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	g = y
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	o = 0
	m.StepsLeft = a - 1
	z = Fn6354(m, l0, 9053795, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = o
		goto b
	}
	h = o
	p = g
	q = 0
g:
	m.StepsLeft = a - 1
	B = Fn7195(m, l0, 8912320, q, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn7195(m, l0, 9017318, p, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn7210(m, l0, l1+8, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = base.B2i32(F != 0)
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn6508(m, j)
	b = m.M
	a = m.StepsLeft
	k = t
i:
	e = k
	goto e
h:
	k = -1
	goto i
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if n == 0 {
		g = l
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	u = Fn6345(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8406309
	m.StepsLeft = a - 1
	w = Fn6354(m, l0, 9053817, c+16)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		h = f
		p = l
		q = n
		goto g
	}
	d = f
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn9067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, r, s, f, t, u, k, c, d, l, j, v, n, w, x int32
	var y, z, A, B, o, C, g, p, D, h, q int32
	var E, F int64
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == i {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto f
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		goto g
	}
d:
	base.MemoryCopy(m, l1, l0, int32(88))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 0
	k = 16
	c = l1 + k
	d = l0 + k
	E = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l != 0 {
		n = l
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn8547(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if j != 0 {
		n = j
		goto e
	}
	q = 0
h:
	m.StepsLeft = b
	return base.B2i32(q != 0)
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = s + 1
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = u + 1
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	x = Fn8570(m, n, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn7028(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	o = Fn8666(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	if o == 0 {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	p = 1
	if g == 0 {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D + 1
	h = p
b:
	q = h
	goto h
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, e, at, f, H, I, J, i, j, w, K, L, au, N, av, c int32
	var aw, O, x, y, P, k, Q, ax, ay, R, l, S, T, z, A, U int32
	var n, V, az, W, aA, o, X, Y, Z, p, aa, ab, ac, B, C, g int32
	var ad, ae, af, h, ag, aB, ah, aC, d, aD, q, D, E, ai, r, aj int32
	var aE, aF, ak, s, al, am, F, G, an, t, ao, aG, ap, aH, u, aq int32
	var ar, v, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ int64
	as = m.G0
	e = as - 16
	m.G0 = e
	at = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	if 1073741824 <= uint32(l3) {
		f = l0 + 32
		H = l0 + 384
		I = l0 + 256
		J = l0 + 128
		i = l1
		j = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			K = 1073741824
			L = e + 12
			au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			N = 1
			av = m.G0
			c = av - 16
			m.G0 = c
			aw = *(*int32)(unsafe.Add(a, uint32(L)))
			O = aw & 7
			if int32(uint32(au)>>(uint(N)%32))&N != 0 {
				x = j
				y = i
				P = K
				k = O
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if k == 0 {
						aJ = *(*int64)(unsafe.Add(a, uint32(f)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
						m.StepsLeft = b - 1
						Fn9290(m, c+8, J, I, H)
						a = m.M
						b = m.StepsLeft
						aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(f))) = aK
					} else {
					}
					Q = f + k
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
					R = ax ^ ay
					*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
					*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
					l = 1
					S = (k + l) & 7
					T = P - l
					if T != 0 {
						x = x + l
						y = y + l
						P = T
						k = S
						continue
					}
					break
					break
				}
				Z = S
			} else {
				z = j
				A = i
				U = K
				n = O
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if n == 0 {
						aL = *(*int64)(unsafe.Add(a, uint32(f)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
						m.StepsLeft = b - 1
						Fn9290(m, c+8, J, I, H)
						a = m.M
						b = m.StepsLeft
						aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(f))) = aM
					} else {
					}
					V = f + n
					az = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
					W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
					*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
					aA = W ^ az
					*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aA)
					o = 1
					X = (n + o) & 7
					Y = U - o
					if Y != 0 {
						z = z + o
						A = A + o
						U = Y
						n = X
						continue
					}
					break
					break
				}
				Z = X
			}
			*(*int32)(unsafe.Add(a, uint32(L))) = Z
			m.G0 = c + 16
			p = 1073741824
			aa = i + p
			ab = j + p
			ac = w - p
			if w < p {
				i = aa
				j = ab
				w = ac
				continue
			}
			break
			break
		}
		B = aa
		C = ab
		g = ac
	} else {
		B = l1
		C = l2
		g = l3
	}
	if g != 0 {
		ad = l0 + 128
		ae = l0 + 256
		af = l0 + 384
		h = l0 + 32
		ag = e + 12
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		ah = 1
		aC = m.G0
		d = aC - 16
		m.G0 = d
		aD = *(*int32)(unsafe.Add(a, uint32(ag)))
		q = aD & 7
		if int32(uint32(aB)>>(uint(ah)%32))&ah != 0 {
			if g == 0 {
				v = q
			} else {
				D = C
				E = B
				ai = g
				r = q
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if r == 0 {
						aN = *(*int64)(unsafe.Add(a, uint32(h)))
						*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
						m.StepsLeft = b - 1
						Fn9290(m, d+8, ad, ae, af)
						a = m.M
						b = m.StepsLeft
						aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
						*(*int64)(unsafe.Add(a, uint32(h))) = aO
					} else {
					}
					aj = h + r
					aE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
					ak = aE ^ aF
					*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ak)
					*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
					s = 1
					al = (r + s) & 7
					am = ai - s
					if am != 0 {
						D = D + s
						E = E + s
						ai = am
						r = al
						continue
					}
					break
					break
				}
				v = al
			}
		} else {
			if g == 0 {
				v = q
			} else {
				F = C
				G = B
				an = g
				t = q
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if t == 0 {
						aP = *(*int64)(unsafe.Add(a, uint32(h)))
						*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
						m.StepsLeft = b - 1
						Fn9290(m, d+8, ad, ae, af)
						a = m.M
						b = m.StepsLeft
						aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
						*(*int64)(unsafe.Add(a, uint32(h))) = aQ
					} else {
					}
					ao = h + t
					aG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
					ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
					*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
					aH = ap ^ aG
					*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aH)
					u = 1
					aq = (t + u) & 7
					ar = an - u
					if ar != 0 {
						F = F + u
						G = G + u
						an = ar
						t = aq
						continue
					}
					break
					break
				}
				v = aq
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ag))) = v
		m.G0 = d + 16
	} else {
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aI
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
}
func Fn9682(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11755(m, 48, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn8901(m, n, o, c+12, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	t = Fn8901(m, r, s, c+4, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 32
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8894(m, c+32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11758(m, B, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11760(m, D, E, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8451(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn9691(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11755(m, 48, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn8901(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn8901(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8894(m, c+4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11758(m, B, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11760(m, D, E, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8451(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn9778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, f, d, g, o, p, q, h, r, s, t, u, v, i int32
	var w, x, j, y, z, k, A, B, C, D, E, F, G, H, I, J int32
	var K, L, e int32
	l = l1
	c = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(b, uint32(f)+15)) = uint8(l)
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = l0 + 20
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	p = Fn8668(m, d, g, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = c
		goto b
	}
	h = l0 + 84
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	s = Fn8669(m, d, h, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8669(m, d, f+15, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(l3 == i) == i {
		goto d
	}
e:
	j = 0
	if base.B2i32(l4 == j)|base.B2i32(l5 == j) == j {
		goto f
	}
g:
	k = 0
	if base.B2i32(l6 == k)|base.B2i32(l7 == k) == k {
		goto h
	}
c:
	m.StepsLeft = a - 1
	C = Fn8670(m, d, g, 0, 64)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	F = Fn8668(m, d, g, E, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = c
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn8669(m, d, h, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn8670(m, d, h, 0, 64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = base.B2i32(K != 0)
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	w = Fn8669(m, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = c
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	y = Fn8669(m, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = c
		goto b
	}
	goto g
h:
	m.StepsLeft = a - 1
	A = Fn8669(m, d, l6, l7)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn9964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, c, s, i, j, t, u, v, w, e, k, x, y, l, z int32
	var A, d, n, B, C, g, o, p, D, E, f, F, q int32
	h = 0
	if l1&135 == h {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	c = Fn6440(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	q = h
g:
	m.StepsLeft = a
	return q
e:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
f:
	if l1&4 == 0 {
		e = 1
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j&8192 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	v = Fn8815(m, i, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.B2i32(v != 0)
d:
	if l1&2 == 0 {
		d = e
		goto b
	}
	if l2 == 1 {
		goto i
	}
	l = 0
	if e == l {
		d = l
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn8139(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = base.B2i32(z != 0)
b:
	if l1&1 != 0 {
		goto j
	}
	g = d
k:
	o = 3
	if l1&o != o {
		f = g
		goto c
	}
	p = 0
	if g == p {
		f = p
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn8141(m, l0, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = base.B2i32(D != 0)
c:
	m.StepsLeft = a - 1
	Fn6444(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = f
	goto g
h:
	m.StepsLeft = a - 1
	t = Fn8814(m, i, int32(uint32(j)>>14)&1, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(0 < t)
	goto d
i:
	k = 0
	if e == k {
		d = k
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn8138(m, l0, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
	goto b
j:
	n = 0
	if d == n {
		f = n
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn8140(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = base.B2i32(B != 0)
	goto k
}
func Fn10000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, g, w, j, h, k, x, l, n, e, y, z, A, B, C int32
	var D, E, F, G, o, i, p, H, q, r, f, I, s, J, K, t int32
	var u, L, c int32
	v = m.G0
	d = v - 16
	m.G0 = d
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = g
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	h = l1
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn23706(m, 8403360, k)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	l = h + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		h = l
		k = n
		goto f
	}
c:
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	i = l1
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn23706(m, 8505588, p)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto l
	}
	q = i + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		i = q
		p = r
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		c = g
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if I != 4 {
		c = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11758(m, J, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = t
	if s == t {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6307(m, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	c = base.B2i32(u != 0)
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	c = 0
	goto a
g:
	e = h
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0 + 9
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if y != z {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn6737(m, e, d+12, 57, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6439(m, C, D, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		G = F | 1
		*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(G)
		goto j
	}
b:
	m.StepsLeft = a
	return 0
l:
	f = i
	goto m
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, n, g, h, o, k, c, i, e, p, d, l, q, r, s, t int32
	var u, v, w, x, y, z, A, B, f int32
	j = 0
	n = m.G0
	g = n - 128
	m.G0 = g
	h = l0 + 84
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(o)+144))
	c = *(*int32)(unsafe.Add(b, uint32(k)+12))
	i = base.B2i32(c == j)
	if i == j {
		goto c
	}
d:
	if i == 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(k)+52))
	d = 0
	base.MemoryFill(m, g, d, int32(128))
	l = l0 + 20
	m.StepsLeft = a - 1
	q = Fn8448(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8454(m, e, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8454(m, e, g, p-c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn8454(m, e, l2, 22)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8454(m, e, h, c<<1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn8456(m, e, l, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = base.B2i32(A == 1)
b:
	if i == 0 {
		goto g
	}
h:
	m.G0 = g + 128
	m.StepsLeft = a
	return f
c:
	base.MemoryCopy(m, h, l3, c)
	goto d
e:
	base.MemoryCopy(m, c+h, l4, c)
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, l5, l, c)
	goto h
}
func Fn10235(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, l, i, d, n, o, p, f, q, r, g, s, j, k, t int32
	var u, v, w, x, y, e int32
	h = 0
	if l0 == h {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn11755(m, 168, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
e:
	e = 0
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(168))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if d == i {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == n {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto f
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if g != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto k
	}
l:
	if l1&3 == 0 {
		e = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if u != 0 {
		goto m
	}
n:
	if l1&1 == 0 {
		e = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	e = b
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = p + 1
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q == 0 {
		goto o
	}
p:
	goto h
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = r + 1
	goto p
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s + 1
	goto j
q:
	m.StepsLeft = c - 1
	Fn10226(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
k:
	m.StepsLeft = c - 1
	k = Fn6307(m, j)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	if k == 0 {
		goto q
	}
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + w<<1
	goto n
}
func Fn10292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, e, q, P, r, s, f, t, Q, R, u, S, T, v, g int32
	var w, U, x, y, h, V, z, W, X, A, i, B, Y, C, D, j int32
	var E, Z, aa, F, ab, ac, G, k, H, ad, I, J, l, ae, af, ag int32
	var K, n, L, ah, N, O, o, ai, aj, ak, al, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	e = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn23706(m, 8712353, q)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto j
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto i
	}
c:
	f = 0
k:
	if f != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto d
	}
	g = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn23706(m, 8681573, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto o
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto n
	}
d:
	h = 0
p:
	if h != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn23706(m, 8428326, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto t
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto s
	}
e:
	j = 0
u:
	if j != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto f
	}
	k = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn23706(m, 8600609, H)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto y
	}
	I = k + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		k = I
		H = J
		goto x
	}
f:
	l = 0
z:
	if l != 0 {
		goto A
	}
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto g
	}
	n = l1
	L = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn23706(m, 8606714, L)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto D
	}
	N = n + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		n = N
		L = O
		goto C
	}
g:
	o = 0
E:
	if o != 0 {
		goto F
	}
h:
	d = 1
a:
	m.StepsLeft = a
	return d
j:
	f = e
	goto k
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == -1 {
		goto G
	}
	u = t
H:
	m.StepsLeft = a - 1
	S = Fn6719(m, f, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = c
		goto a
	}
	goto m
G:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+36))
	u = int32(uint32(R)>>12) & 1
	goto H
b:
	m.StepsLeft = a
	return 0
o:
	h = g
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch V {
	case 0:
		z = 9059171
	case 1:
		goto I
	default:
		d = c
		goto a
	}
J:
	m.StepsLeft = a - 1
	W = Fn6738(m, h, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = c
		goto a
	}
	goto r
I:
	z = 8871133
	goto J
t:
	j = i
	goto u
v:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if E != 0 {
		goto K
	}
	F = 9059171
L:
	m.StepsLeft = a - 1
	ab = Fn6738(m, j, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = c
		goto a
	}
	goto w
K:
	m.StepsLeft = a - 1
	Z = Fn8591(m, E)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	F = Z
	goto L
y:
	l = k
	goto z
A:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	af = Fn6725(m, l, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		d = c
		goto a
	}
	goto B
D:
	o = n
	goto E
F:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	ak = Fn6746(m, o, ai, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		d = c
		goto a
	}
	goto h
	goto h
}
func Fn10646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, g, h, e, i, k, f, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d int32
	j = m.G0
	g = j - 32
	m.G0 = g
	if l4 == 0 {
		goto e
	}
	h = 0
	if 255 < uint32(l3) {
		d = h
		goto c
	}
	e = l1 + l3 + 2
	if uint32(e) < uint32(l1) {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = e
	if 1025 <= uint32(e) {
		goto f
	}
	f = l5
g:
	c = g + 4
	m.StepsLeft = a - 1
	l = Fn6705(m, c, f, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn6711(m, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn6711(m, c, base.I64_extend_i32_u(l3), 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6712(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn6712(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn6709(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	d = f
c:
	m.G0 = g + 32
	m.StepsLeft = a
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(l6))) = l1
	d = l0
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn11755(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i == 0 {
		d = h
		goto c
	}
	f = i
	goto g
a:
	m.StepsLeft = a
	return 0
b:
	if l5 != f {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn6714(m, g+4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto c
h:
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, d, u, i, v, e, w, x, j, f, k, y, l, n, g int32
	var o, p, q, z, A, B, C, r, D, s, E, F, c int32
	h = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == h {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if u != 8192 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6420(m, i, 32)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
c:
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if x != 4096 {
		c = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto d
	}
	f = l1
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn23706(m, 8690837, k)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto g
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto f
	}
d:
	g = 0
h:
	if g == 0 {
		c = e
		goto a
	}
	o = l0 + 4
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = o
	p = 32
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	q = l0 + 36
	m.StepsLeft = a - 1
	z = Fn6737(m, g, q, p, d+12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if B != 32 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 1
	c = e
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
g:
	g = f
	goto h
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, r, 8490310)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 154, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6420(m, o, 32)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = 0
	c = r
	goto a
}
func Fn11105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, f, p, g, q, r, d, i, s, j, t, k, u, v, w int32
	var x, l, y, z, n, A, B, C, D, E, h, F, e int32
	o = m.G0
	c = o - 1040
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn11106(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l5)))
	if i == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = s
f:
	t = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if t == 0 {
		h = d
		goto c
	}
	k = 16
	m.StepsLeft = a - 1
	u = Fn7188(m, c+k, 1024, c+12, 0, 1, l5+k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	n = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	B = Fn10815(m, -1, z, n, A, 0, f, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6420(m, n, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = B
c:
	m.StepsLeft = a - 1
	Fn7901(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 1040
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	g = 0
	switch l3 - 6 {
	case 0:
		goto h
	default:
		e = g
		goto b
	case 10:
	}
	m.StepsLeft = a - 1
	Fn6430(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn6561(m, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = g
	goto b
e:
	j = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8915482)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 159, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = d
	goto c
}
func Fn11526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, s, R, t, u, f, S, T, v, g, w, U, x, y, h int32
	var V, W, X, z, i, A, Y, B, C, j, D, Z, aa, E, ab, ac int32
	var F, ad, ae, k, af, G, c, l, n, ag, ah, ai, d, H, I, J int32
	var o, K, aj, L, N, p, ak, al, am, O, P, an, Q, q int32
	_, _, _ = S, W, ad
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	e = l1
	s = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn23706(m, 8588991, s)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto i
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto h
	}
b:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto c
	}
	g = l1
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn23706(m, 8694562, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto n
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto m
	}
c:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto d
	}
	i = l1
	A = z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn23706(m, 8693764, A)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto s
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto r
	}
d:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k == 0 {
		q = 1
		goto e
	}
	if k == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)))
	G = af
x:
	if 0 < G {
		goto y
	}
z:
	q = 1
e:
	m.StepsLeft = a
	return q
i:
	f = e
	goto j
k:
	m.StepsLeft = a - 1
	S = Fn6745(m, f, 8956582)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
p:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	W = Fn6745(m, h, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
s:
	j = i
	goto t
u:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(b, uint32(D)+32))
	F = ac
B:
	m.StepsLeft = a - 1
	ad = Fn6745(m, j, F)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
A:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8693648)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 37, 786690, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 0
	goto B
w:
	G = -1
	goto x
y:
	c = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = 0
	if base.B2i32(l == n)|base.B2i32(c < n) != 0 {
		d = n
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l)))
	if ag <= c {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+c<<2)))
	d = ai
f:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	I = 0
	if base.B2i32(l1 == I)|base.B2i32(H == I) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto g
	}
	o = l1
	K = J
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn23706(m, H, K)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto E
	}
	L = o + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		o = L
		K = N
		goto D
	}
g:
	p = 0
F:
	if p == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	al = Fn6745(m, p, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		q = 0
		goto e
	}
G:
	O = c + 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if P == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = an
I:
	if O < Q {
		c = O
		goto C
	}
	goto z
E:
	p = o
	goto F
H:
	Q = -1
	goto I
}
func Fn11588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, f, i, j, y, ar, as, J, k, K, L, N, at, au, d int32
	var av, O, z, A, P, l, Q, aw, ax, R, n, S, T, B, C, U int32
	var o, V, ay, W, az, p, X, Y, Z, aA, aB, q, aa, ab, ac, D int32
	var E, g, aC, aD, r, ad, ae, h, af, aE, aF, e, aG, s, F, G int32
	var ag, t, ah, aH, aI, ai, u, aj, ak, H, I, al, v, am, aJ, an int32
	var aK, w, ao, ap, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU int64
	aq = m.G0
	c = aq - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	D = l1
	E = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	f = l0 + 32
	i = l1
	j = l2
	y = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn8586(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	J = 1073741824
	k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = k + 128
	L = k + 256
	N = c + 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = m.G0
	d = au - 16
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	O = av & 7
	if at != 0 {
		goto h
	}
	B = j
	C = i
	U = J
	o = O
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto j
	}
k:
	V = f + o
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	az = W ^ ay
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(az)
	p = 1
	X = (o + p) & 7
	Y = U - p
	if Y != 0 {
		B = B + p
		C = C + p
		U = Y
		o = X
		goto i
	}
	Z = X
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = Z
	m.G0 = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn8587(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 1073741824
	aa = i + q
	ab = j + q
	ac = y - q
	if y < q {
		i = aa
		j = ab
		y = ac
		goto g
	}
	D = aa
	E = ab
	g = ac
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	z = j
	A = i
	P = J
	l = O
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
o:
	Q = f + l
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	n = 1
	S = (l + n) & 7
	T = P - n
	if T != 0 {
		z = z + n
		A = A + n
		P = T
		l = S
		goto m
	}
	Z = S
	goto l
n:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = b - 1
	Fn9290(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aO
	goto o
j:
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	m.StepsLeft = b - 1
	Fn9290(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aQ
	goto k
e:
	m.StepsLeft = b - 1
	aC = Fn8586(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ad = r + 128
	ae = r + 256
	h = l0 + 32
	af = c + 8
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = m.G0
	e = aF - 16
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	s = aG & 7
	if aE != 0 {
		goto p
	}
	if g == 0 {
		x = s
		goto b
	}
	H = E
	I = D
	al = g
	v = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
s:
	am = h + v
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	aK = an ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aK)
	w = 1
	ao = (v + w) & 7
	ap = al - w
	if ap != 0 {
		H = H + w
		I = I + w
		al = ap
		v = ao
		goto q
	}
	x = ao
b:
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	m.G0 = e + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8587(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
p:
	if g == 0 {
		x = s
		goto b
	}
	F = E
	G = D
	ag = g
	t = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto u
	}
v:
	ah = h + t
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	u = 1
	aj = (t + u) & 7
	ak = ag - u
	if ak != 0 {
		F = F + u
		G = G + u
		ag = ak
		t = aj
		goto t
	}
	x = aj
	goto b
u:
	aR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	m.StepsLeft = b - 1
	Fn9290(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	goto v
r:
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	m.StepsLeft = b - 1
	Fn9290(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aU
	goto s
}
func Fn11668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, bH, bI, D, aC, bJ, bK, P, aD, Q, aE, aq, bL, L, z, R int32
	var t, bM, T, U, u, bN, V, bO, W, bP, X, bQ, aF, bR, aG, aH int32
	var ar, bS, A, bT, Y, bU, bV, bW, bX, aI, aJ, bY, aK, aL, as, bZ int32
	var B, b0, Z, b1, b2, b3, b4, aM, aN, at, b5, aO, aP, au, b6, C int32
	var b7, aa, b8, b9, ca, cb, aQ, av, aR, aS, aT, aU, aV, aW, aw, ax int32
	var ay, cc, aX, aY, ab, aZ, a0, a1, a2, a3, a4, ac, a5, a6, a7, az int32
	var f, g, aA, h, e, i, j, k, l, n, o, cd, ad, E, c, ce int32
	var F, cf, G, cg, H, I, ch, a8, ci, ae, cj, ck, cl, cm, a9, ba int32
	var cn, af, co, cp, cq, cr, bb, bc, N, O, bd, cs, ag, ct, cu, cv int32
	var cw, be, bf, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, q, r, s int32
	var cx, ah, cy, cz, cA, cB, bp, cC, ai, cD, cE, cF, cG, bq, cH, aj int32
	var cI, cJ, cK, cL, br, bs, bt, bu, cM, ak, cN, cO, cP, cQ, bv, bw int32
	var aB, bx, by, v, bz, w, al, bA, x, y, J, K, am, an, ao, ap int32
	var S, bB, cR, cS, cT, bC, cU, cV, bD, bE, cW, cX, bF, cY, cZ, c0 int32
	var bG, c1 int32
	_ = cc
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = d
	return 1
f:
	if l1 != 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if bG == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, c1, l2, bG)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
	goto g
h:
	m.StepsLeft = d - 1
	bH = Fn8588(m, l0)
	a = m.M
	d = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = bH << 3
	aC = 0
	bJ = base.I32_div_s(D+256, int32(32))
	if base.B2i32(l1 == aC)|base.B2i32(b == aC) != 0 {
		S = -1
		goto b
	}
	if base.B2i32(D == 128)|base.B2i32(D == 256) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aE = bK<<(uint(P)%32) | aD<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	z = aE | (aq | bL<<(uint(L)%32))
	R = 2
	t = int32(uint32(D-128) >> (uint(R) % 32))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	T = z ^ bM
	U = 14
	u = 1020
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&u)+uint32(_consts[57])))
	V = 22
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(V)%32))&u)+uint32(_consts[58])))
	W = 6
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&u)+uint32(_consts[59])))
	X = 255
	bQ = *(*int32)(unsafe.Add(a, uint32(T&X<<(uint(R)%32))+uint32(_consts[60])))
	aF = bN ^ bO ^ bP ^ bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = bR<<(uint(P)%32) | aG<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = aH | (ar | bS<<(uint(L)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	Y = A ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&u)+uint32(_consts[57])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&u)+uint32(_consts[58])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&u)+uint32(_consts[59])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y&X<<(uint(R)%32))+uint32(_consts[60])))
	aI = bU ^ bV ^ bW ^ bX
	aJ = aF ^ aI
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aL = bY<<(uint(P)%32) | aK<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	B = aL | (as | bZ<<(uint(L)%32))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	Z = B ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&u)+uint32(_consts[57])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[58])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[59])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z&X<<(uint(R)%32))+uint32(_consts[60])))
	aM = b1 ^ b2 ^ b3 ^ b4
	aN = aJ ^ aM
	at = 16711935
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = b5<<(uint(P)%32) | aO<<(uint(Q)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	C = aP | (au | b6<<(uint(L)%32))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	aa = C ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(U)%32))&u)+uint32(_consts[57])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[58])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[59])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(R)%32))+uint32(_consts[60])))
	aQ = b8 ^ b9 ^ ca ^ cb ^ aI
	av = aQ ^ aM
	aR = base.I32_rotl(aJ^av, P)
	aS = aN<<(uint(L)%32)&-16711936 | int32(uint32(aN)>>(uint(L)%32))&at ^ aR
	aT = aS ^ av
	aU = aF ^ aQ
	aV = base.I32_rotr(aU&at, L) | base.I32_rotr(aU, Q)&at
	aW = aR ^ aV
	aw = aT ^ aW
	ax = aV ^ aS
	ay = 0
	cc = base.B2i32(uint32(D) < 129)
	if uint32(D) < 129 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&ab, aZ) | base.I32_rotr(aY, a0)&ab
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = base.I32_rotr(a2&ab, aZ) | base.I32_rotr(a2, a0)&ab
	if uint32(D) < 193 {
		az = a3
		f = ax
		g = aw
		aA = a1
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = 16711935
	a5 = 8
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = a3
	f = ax ^ (base.I32_rotr(a4&ac, a5) | base.I32_rotr(a4, a6)&ac)
	g = base.I32_rotr(a7&ac, a5) | base.I32_rotr(a7, a6)&ac ^ aw
	aA = a1
d:
	h = 31
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g<<(uint(h)%32) | int32(uint32(f)>>(uint(e)%32)) ^ A
	i = 29
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g<<(uint(i)%32) | int32(uint32(f)>>(uint(j)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g<<(uint(e)%32) | int32(uint32(f)>>(uint(h)%32)) ^ z
	k = 13
	l = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g<<(uint(k)%32) | int32(uint32(f)>>(uint(l)%32)) ^ z
	n = az ^ aT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f<<(uint(h)%32) | int32(uint32(n)>>(uint(e)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f<<(uint(i)%32) | int32(uint32(n)>>(uint(j)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f<<(uint(e)%32) | int32(uint32(n)>>(uint(h)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<(uint(k)%32) | int32(uint32(n)>>(uint(l)%32)) ^ B
	o = aA ^ av ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o<<(uint(h)%32) | int32(uint32(g)>>(uint(e)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n<<(uint(h)%32) | int32(uint32(o)>>(uint(e)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n<<(uint(i)%32) | int32(uint32(o)>>(uint(j)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o<<(uint(i)%32) | int32(uint32(g)>>(uint(j)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o<<(uint(e)%32) | int32(uint32(g)>>(uint(h)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n<<(uint(e)%32) | int32(uint32(o)>>(uint(h)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o<<(uint(k)%32) | int32(uint32(g)>>(uint(l)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n<<(uint(k)%32) | int32(uint32(o)>>(uint(l)%32)) ^ C
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	ad = cd ^ f
	E = 14
	c = 1020
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[60])))
	F = 22
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[59])))
	G = 6
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[58])))
	H = 255
	I = 2
	ch = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[57])))
	a8 = ce ^ cf ^ cg ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	ae = ci ^ g
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[60])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[59])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[58])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[57])))
	a9 = cj ^ ck ^ cl ^ cm
	ba = a8 ^ a9
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	af = cn ^ n
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[60])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[59])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[58])))
	cr = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[57])))
	bb = co ^ cp ^ cq ^ cr
	bc = ba ^ bb
	N = 16711935
	O = 8
	bd = 24
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	ag = cs ^ o
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[60])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[59])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[58])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[57])))
	be = ct ^ cu ^ cv ^ cw ^ a9
	bf = bb ^ be
	bg = ba ^ bf
	bh = base.I32_rotr(bc&N, O) | base.I32_rotr(bc, bd)&N ^ bg
	bi = 16
	bj = base.I32_rotl(bf, bi)
	bk = bh ^ bj
	p = bk ^ B
	bl = a8 ^ be
	bm = -16711936
	bn = bl<<(uint(O)%32)&bm | int32(uint32(bl)>>(uint(O)%32))&N
	bo = bn ^ bg
	q = bo ^ (bj ^ C)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(i)%32) | int32(uint32(q)>>(uint(j)%32)) ^ f
	r = bh ^ z ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(i)%32) | int32(uint32(p)>>(uint(j)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(e)%32) | int32(uint32(q)>>(uint(h)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(e)%32) | int32(uint32(p)>>(uint(h)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(k)%32) | int32(uint32(q)>>(uint(l)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(k)%32) | int32(uint32(p)>>(uint(l)%32)) ^ n
	s = A ^ bk ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(i)%32) | int32(uint32(r)>>(uint(j)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(i)%32) | int32(uint32(s)>>(uint(j)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(e)%32) | int32(uint32(r)>>(uint(h)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(e)%32) | int32(uint32(s)>>(uint(h)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(k)%32) | int32(uint32(r)>>(uint(l)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(k)%32) | int32(uint32(s)>>(uint(l)%32)) ^ g
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	ah = r ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[57])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[58])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[59])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[60])))
	bp = cy ^ cz ^ cA ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	ai = s ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[57])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[58])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[59])))
	cG = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[60])))
	bq = cD ^ cE ^ cF ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	aj = q ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[57])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[58])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[59])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[60])))
	br = bq ^ (cI ^ cJ ^ cK ^ cL)
	bs = bp ^ br
	bt = base.I32_rotr(bs&N, O) | base.I32_rotr(bs, bd)&N
	bu = bp ^ bq
	cM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	ak = p ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[57])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[58])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[59])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[60])))
	bv = cN ^ cO ^ cP ^ cQ
	bw = bu ^ bv
	aB = br ^ bv
	bx = base.I32_rotl(bu^aB, bi)
	by = bw<<(uint(O)%32)&bm | int32(uint32(bw)>>(uint(O)%32))&N ^ bx
	v = bt ^ f ^ by
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (as<<(uint(i)%32) | int32(uint32(C)>>(uint(j)%32)))
	bz = bx ^ bt
	w = bz ^ (o ^ aB)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (ar<<(uint(i)%32) | int32(uint32(z)>>(uint(j)%32)))
	al = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (A<<(uint(e)%32) | int32(uint32(aD)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (B<<(uint(e)%32) | int32(uint32(aO)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (A<<(uint(k)%32) | int32(uint32(aE)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (B<<(uint(k)%32) | int32(uint32(aP)>>(uint(l)%32)))
	bA = aB ^ by
	x = bA ^ (g ^ bz)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (aq<<(uint(i)%32) | int32(uint32(B)>>(uint(j)%32)))
	y = n ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (au<<(uint(i)%32) | int32(uint32(A)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (C<<(uint(e)%32) | int32(uint32(aG)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (z<<(uint(e)%32) | int32(uint32(aK)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (C<<(uint(k)%32) | int32(uint32(aH)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (z<<(uint(k)%32) | int32(uint32(aL)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y<<(uint(i)%32) | int32(uint32(w)>>(uint(j)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v<<(uint(i)%32) | int32(uint32(y)>>(uint(j)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x<<(uint(i)%32) | int32(uint32(v)>>(uint(j)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w<<(uint(i)%32) | int32(uint32(x)>>(uint(j)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x<<(uint(e)%32) | int32(uint32(v)>>(uint(h)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w<<(uint(e)%32) | int32(uint32(x)>>(uint(h)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y<<(uint(e)%32) | int32(uint32(w)>>(uint(h)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v<<(uint(e)%32) | int32(uint32(y)>>(uint(h)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x<<(uint(k)%32) | int32(uint32(v)>>(uint(l)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w<<(uint(k)%32) | int32(uint32(x)>>(uint(l)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y<<(uint(k)%32) | int32(uint32(w)>>(uint(l)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v<<(uint(k)%32) | int32(uint32(y)>>(uint(l)%32)) ^ p
	if uint32(D) < 129 {
		S = ay
		goto b
	}
	J = 31
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v<<(uint(J)%32) | int32(uint32(y)>>(uint(K)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x<<(uint(J)%32) | int32(uint32(v)>>(uint(K)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w<<(uint(J)%32) | int32(uint32(x)>>(uint(K)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y<<(uint(J)%32) | int32(uint32(w)>>(uint(K)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r<<(uint(J)%32) | int32(uint32(p)>>(uint(K)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s<<(uint(J)%32) | int32(uint32(r)>>(uint(K)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q<<(uint(J)%32) | int32(uint32(s)>>(uint(K)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p<<(uint(J)%32) | int32(uint32(q)>>(uint(K)%32)) ^ n
	if uint32(D) < 193 {
		S = ay
		goto b
	}
	am = 19
	an = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f<<(uint(am)%32) | int32(uint32(n)>>(uint(an)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g<<(uint(am)%32) | int32(uint32(f)>>(uint(an)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = o<<(uint(am)%32) | int32(uint32(g)>>(uint(an)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n<<(uint(am)%32) | int32(uint32(o)>>(uint(an)%32)) ^ B
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (aq<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (ar<<(uint(ao)%32) | int32(uint32(z)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (au<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (as<<(uint(ao)%32) | int32(uint32(C)>>(uint(ap)%32)))
	S = ay
b:
	bB = b + 288
	m.StepsLeft = d - 1
	Fn9087(m, bB, b, 4441)
	a = m.M
	d = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if S < 0 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	bE = l2
o:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = d - 1
	Fn9088(m, bB, bE, cW)
	a = m.M
	d = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
e:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	m.StepsLeft = d
	return bF
a:
	m.StepsLeft = d
	return 0
j:
	if D != 192 {
		S = -2
		goto b
	}
	goto k
l:
	aX = 0
	az = aX
	f = ax
	g = aw
	aA = aX
	goto d
m:
	m.StepsLeft = d - 1
	Fn11750(m)
	a = m.M
	d = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11751(m, 9059171, 0, 8402692)
	a = m.M
	d = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = d - 1
	Fn11752(m, 6, 176, bC, bC)
	a = m.M
	d = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
n:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cV == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if bD == 0 {
		goto e
	}
	bE = bD
	goto o
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = d - 1
	Fn9088(m, b+288, l2, cZ)
	a = m.M
	d = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11807(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+800))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+800)) = c - d
	if d < c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6289(m, 2, l0, l0+728)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, l0+72, 512)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, l0+588, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	m.StepsLeft = a - 1
	Fn7818(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+668))
	m.StepsLeft = a - 1
	Fn8243(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+676))
	m.StepsLeft = a - 1
	Fn7695(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+736))
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+740))
	m.StepsLeft = a - 1
	Fn11758(m, q, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	m.StepsLeft = a - 1
	Fn11758(m, s, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+660))
	m.StepsLeft = a - 1
	Fn11758(m, u, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+772))
	m.StepsLeft = a - 1
	Fn11758(m, w, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	m.StepsLeft = a - 1
	Fn11758(m, y, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+776))
	m.StepsLeft = a - 1
	Fn11758(m, A, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11760(m, l0, 808, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn12091(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, g, p, h, i, q, e, f, r, j, s int32
	k = m.G0
	c = k - 256
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	h = base.I32_rem_s(g+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2)))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+68))
	p = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if g != p {
		goto f
	}
	goto e
g:
	m.StepsLeft = b - 1
	Fn11745(m, i, 9059171, c, 256)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(s)
	goto b
h:
	base.MemoryCopy(m, j, c, e)
	goto i
}
func Fn12272(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, k, b, l, n, o, p, e, q, r, f, g, s, h, i, d int32
	var t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn728(m, l, 8796296, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if p != 0 {
		goto c
	}
	e = 8
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	if f == 0 {
		goto e
	}
	h = f
f:
	i = 0
	m.StepsLeft = c - 1
	d = Fn12253(m, i, r, q, e, i, h)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	w = v | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(w)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 9
	goto d
e:
	m.StepsLeft = c - 1
	g = Fn3214(m)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	h = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn12302(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, g, o, p, q, f, r, d, e, s, h int32
	var t, u, v, w, x int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[74]))
	switch j {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
d:
	m.StepsLeft = a - 1
	k = Fn12264(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	g = Fn12293(m, 8587579, 23, n, 112)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn1341(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[75]))
	if f == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(d+h))) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	u = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	v = Fn1344(m, c, u, 112)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[74])) = 16384
	goto d
b:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, e, i, f, n, o, p, q, c, g, j, r int32
	var k int64
	l = m.G0
	d = l - 16
	m.G0 = d
	h = l0 + 27
	k = base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1)
	if uint64(k) < 4294967296 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4517(m, j, 8968462, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = base.I32_wrap_i64(k) & -8
	if l2 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(256-f) < uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = e + f
	c = f + i
	g = 2
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn5030(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
	g = 1
	goto c
e:
	m.StepsLeft = b - 1
	n = Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		g = 1
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn12361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, d, C, o, f, g, h, p, q, r, i, s, j, t, u int32
	var D, E, v, F, c, G, H, k, l, w, x, y, n, z, A, I int32
	var J, K int32
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if e != l1 {
		goto d
	}
e:
	t = l0 - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	c = u
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 262
	m.StepsLeft = b
	return l4
a:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8705543
	w = 5
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto j
	}
	A = x - y
k:
	if A != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	m.StepsLeft = b
	return l4
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d != C {
		goto a
	}
	o = 16
	f = 0
	if d == f {
		j = f
		goto c
	}
	g = l1 + o
	h = e + o
	p = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == r {
		goto m
	}
	j = q - r
c:
	if j != 0 {
		goto a
	}
	goto e
m:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto l
	}
	j = f
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	v = Fn12327(m, D, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(t))) = v
		c = v
		goto g
	}
n:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 6
	m.StepsLeft = b
	return l4
b:
	m.StepsLeft = b - 1
	J = Fn4450(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	m.StepsLeft = b
	return J
j:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto i
	}
	A = 0
	goto k
}
func Fn12433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, d, k, f, l, n, o, p, q, g, r, s, t int32
	var h, u int32
	m.StepsLeft = b - 1
	c = Fn5030(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(j)
	m.StepsLeft = b - 1
	d = Fn5030(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l4 != 0 {
		goto f
	}
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(l)
	m.StepsLeft = b - 1
	n = Fn12427(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, l1, l2)
	goto e
f:
	base.MemoryCopy(m, f, l3, l4)
	goto g
}
func Fn12480(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, h, e, i, j, r, d, k, s, t, f, u int32
	var l, v, w, n, x, y, z int32
	var A int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if p != 1 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = 1
	h = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	A = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	i = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if i == 0 {
		goto a
	}
	j = l0 + 72
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if s != 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n = t
f:
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, d, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if base.B2i32(f != 11101552)&base.B2i32(f != 11101624) != 0 {
		n = f
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	l = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if l == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn13496(m, l, j, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn12539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, c, n, o, v, e, p, w, q, r, h, x, k, y, d int32
	var i, l, s, j, z, A, t, f, B, C int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == g {
		e = g
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 0 {
		e = g
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(o)))
	e = v
d:
	p = 0
	if base.B2i32(e == p)|base.B2i32(l1 < p) != 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn12521(m, c+8, l0, e, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q != 0 {
		k = q
		goto c
	}
	r = e + 12
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(r)))
	if h == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if x == 1 {
		k = h
		goto c
	}
	r = h + 24
	goto f
a:
	m.StepsLeft = a - 1
	Fn12516(m, l0, f, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = k
	i = y
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(d == l)|base.B2i32(i <= l) == l {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	if d == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if A == 1 {
		goto l
	}
	t = 0
m:
	f = t
	goto a
g:
	k = 0
	goto c
j:
	s = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if j != 0 {
		goto o
	}
p:
	d = j
	i = i - 1
	goto i
o:
	z = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if z != 1 {
		s = j
		goto n
	}
	goto p
k:
	f = 0
	goto a
l:
	t = d
	goto m
h:
	m.StepsLeft = a - 1
	Fn12522(m, l0, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn12693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, f, k, l, n, g, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn12640(m, u, w, 16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return l2
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, y, l1, 47)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8186
	m.StepsLeft = b
	return l1
d:
	if d != 62 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h | 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if i&16 == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if k&1 != 0 {
		goto g
	}
	g = f
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = n
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
}
func Fn12848(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, n, o, p, q, r, s, t, u, v, w, x, f int32
	var y, c, g, z, A, B, C, D, E, F, G, H, d, I, h int32
	var i int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= uint32(j) {
		goto b
	}
c:
	m.StepsLeft = b - 1
	f = Fn12847(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn12841(m, H, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	if d != 0 {
		goto e
	}
f:
	h = d
g:
	m.StepsLeft = b
	return h
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == k {
		goto h
	}
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = i
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2407(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn2407(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn12565(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	Fn12565(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn12565(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn12565(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = f
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	goto f
}
func Fn12865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, p, c, q, e, r, s, t, u, v, w, x, j, y, f int32
	var k, z, g, A, h, B, l, C, n, D, E, F, G, H, I, o int32
	var J int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	c = p
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch r - 9 {
	case 0, 4:
		goto g
	default:
		f = e
		k = d
	case 2:
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn12860(m, l0, f, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	l = B + 1
	if l != 0 {
		goto j
	}
	n = h
k:
	D = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	E = Fn13123(m, n, g, D, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5482(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
m:
	if k != 0 {
		goto n
	}
d:
	m.StepsLeft = a
	return o
e:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
c:
	o = -1
	goto m
o:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn12425(m, u+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	j = Fn5462(m, x, v, 8406698, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	f = j
	k = 1
	goto i
g:
	m.StepsLeft = a - 1
	Fn12458(m, 13, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
j:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = l
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = C
	goto k
l:
	m.StepsLeft = a - 1
	Fn5443(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn5443(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, p, h, q, g, c, d, l, n, y, r, s, t, e, z int32
	var A, B, C, D, u, v, w, o, x, f, E, F, G, H, I, i int32
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(k) < uint32(p) {
		i = j
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = h + k
	g = h
	c = p
	d = h
	l = k
	n = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(q) {
		goto f
	}
	if base.B2i32(c == 0)|base.B2i32(q-d != c) != 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	I = Fn23700(m, d, x, c)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(I == 0)
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 1
f:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = y - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388635 == s) == s {
		goto h
	}
	v = c
	w = d
i:
	o = 1
	g = g + o
	c = v
	d = w
	l = l - o
	n = n + o
	goto e
h:
	if n-d != c {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	D = Fn23700(m, d, t, c)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(u) {
		i = j
		goto a
	}
	v = u
	w = g + 1
	goto i
j:
	e = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != c {
		goto l
	}
m:
	if base.B2i32(uint32(c) <= uint32(e)) == 0 {
		goto c
	}
	goto b
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d+e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[78]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(t+e))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[78]))))
	if A == C {
		e = e + 1
		goto k
	}
	goto m
g:
	f = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != c {
		goto o
	}
d:
	m.StepsLeft = a
	return base.B2i32(uint32(c) <= uint32(f))
o:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d+f))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[78]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(x+f))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[78]))))
	if F == H {
		f = f + 1
		goto n
	}
	goto d
	goto d
}
func Fn12937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, l, n, o, c, p, h, q, r, s, t, u, d, v int32
	var w, x, y, z, A, e, B, i, C, j, D, E, F int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != 18 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if h == 18 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+51)) = uint8(j)
	m.StepsLeft = b
	return j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+52))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = E
	m.StepsLeft = b
	return 1
b:
	switch e {
	case 0:
		i = 1
		goto e
	default:
		goto d
	case 2:
		goto j
	}
i:
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch w - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto d
	}
h:
	m.StepsLeft = b - 1
	s = Fn12940(m, l0, c, 8318)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto b
g:
	m.StepsLeft = b - 1
	q = Fn12936(m, l0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto b
l:
	m.StepsLeft = b - 1
	z = Fn12939(m, l0, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
k:
	m.StepsLeft = b - 1
	x = Fn12938(m, l0, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
e:
	m.StepsLeft = b
	return i
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	i = 1
	goto e
}
func Fn12939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, y, l, e, n, z, A, B, C, D, o, E, F int32
	var j, f, G, H, I, p, J, K, g, k, q, r, L, N, i, O int32
	var h, s, P, Q, R, t, u, S, T, U, V, W, X, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn12947(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	o = Fn12904(m, l1, c+8, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	v = o
g:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto i
f:
	F = 11272384
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+f-1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[78]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))))
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	K = base.I32_rem_u_s(H*(p*p)+f, J)
	g = K<<4 + 11272400
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == k {
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == r {
		goto k
	}
	if uint32(f) < uint32(r) {
		i = k
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = F + N<<4
	goto j
m:
	if i != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	T = Fn12972(m, l0, l1, h+20, 8318, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = t
	goto g
b:
	goto m
k:
	m.StepsLeft = b - 1
	L = Fn2630(m, q, j, f)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto l
	}
	i = g
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = O
	goto o
p:
	s = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+51)) = uint8(Q)
	m.StepsLeft = b
	return s
q:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b
	return W
}
func Fn12981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, k, l, s, t, u, n, v, o, w, p, q, x, y, z int32
	var A, e, f, i, j, g, h, r, B, C, D, E int32
	d = l2
	b = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch k - 9 {
	case 0, 1:
		f = d
		i = b
		goto b
	case 2:
		g = d
		h = b
		goto e
	case 3:
		goto h
	case 4:
		goto i
	default:
	}
	if k == 32 {
		f = d
		i = b
		goto b
	}
	g = d
	h = b
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 10
	r = h - g
	if 0 < r {
		goto j
	}
f:
	m.StepsLeft = a - 1
	D = Fn12978(m, l0, l1, h)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
c:
	m.StepsLeft = a
	return 0
b:
	j = i + 1
	if uint32(j) < uint32(l3) {
		d = f
		b = j
		goto g
	}
	g = f
	h = j
	goto e
d:
	f = e + 1
	i = e
	goto b
h:
	q = b - d
	if 0 <= q {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	A = 10
	*(*uint8)(unsafe.Add(c, uint32(z-1))) = uint8(A)
	e = b
	goto d
i:
	l = b - d
	if 0 <= l {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	n = 1
	v = 10
	*(*uint8)(unsafe.Add(c, uint32(u-n))) = uint8(v)
	o = b + n
	if uint32(l3) <= uint32(o) {
		e = b
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if w == 10 {
		goto o
	}
	p = b
p:
	e = p
	goto d
m:
	m.StepsLeft = a - 1
	s = Fn12976(m, l0, d, l+1)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	goto n
a:
	m.StepsLeft = a
	return 0
o:
	p = o
	goto p
k:
	m.StepsLeft = a - 1
	x = Fn12976(m, l0, d, q+1)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	goto l
j:
	m.StepsLeft = a - 1
	B = Fn12976(m, l0, g, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn12987(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	if uint32(l0) <= 8256 {
		goto d
	}
	if uint32(l0) < 8304 {
		goto a
	}
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) < 63744 {
		goto a
	}
	if uint32(l0) <= 65533 {
		goto f
	}
	if uint32(l0-65536) < 1048576 {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	return 1
d:
	if uint32(l0) <= 246 {
		goto g
	}
	if l0 == 247 {
		goto a
	}
	if uint32(l0) <= 8191 {
		goto h
	}
	if uint32(l0) < 8204 {
		goto a
	}
	if uint32(l0-8255) < 4294967247 {
		goto b
	}
	goto a
g:
	b = 1
	if l0 == 183 {
		a = b
		goto c
	}
	if base.B2i32(l0 == 215)|base.B2i32(uint32(l0) < 192) != 0 {
		goto a
	}
	a = b
	goto c
h:
	if l0 == 894 {
		goto a
	}
	goto b
e:
	c = 1
	if uint32(l0) < 8592 {
		a = c
		goto c
	}
	if base.B2i32(uint32(l0) < 11264)|base.B2i32(4294967279 <= uint32(l0-12289)) != 0 {
		goto a
	}
	a = c
	goto c
f:
	if uint32(l0-65008) < 4294967264 {
		goto b
	}
	goto a
	goto a
}
func Fn13072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, n, o, p, q, r, g, h, s int32
	var t, u, v, w, x, y, z, A, B int32
	_ = w
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	k = Fn728(m, j, 8848765, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto c
	}
	f = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q < 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = g - 16
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn737(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn12511(m, h, y-16, 0, z, A, 11101576)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	f = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8639569, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8639569, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13075(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, f, g, h, o, p, q, r, s, t, u, v int32
	var i, w, j, x, y, z, e int32
	d = m.G0
	b = d + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -12
	m.StepsLeft = c - 1
	l = Fn728(m, k, 8524192, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	i = Fn13064(m, g, r, t, u, v, d+-17)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if x != 1 {
		e = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = c - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn4521(m, 0, 8829032, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	e = 2
	goto c
}
func Fn13081(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, n, o, p, e, f, q, r, s, t, g, h, u, v, w int32
	var i, x, y, j, k, l, z, A, B, C, D int32
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8799438, d+-32)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != y {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	C = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	Fn13042(m, i, B, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, d+-48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if j != 0 {
		goto g
	}
c:
	l = 11277096
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	m.StepsLeft = b - 1
	Fn12458(m, 8, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != 0 {
		l = k
		goto h
	}
	goto c
	goto c
}
func Fn13212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, T, j, u, U, v, V, l, w, x, y, z, W, A, n, X int32
	var B, f, C, D, Y, Z, aa, ab, k, d, E, g, F, ac, ad, ae int32
	var af, G, e, H, ag, ah, ai, aj, ak, al, I, J, am, o, p, an int32
	var q, ao, K, c, h, r, s, L, ap, N, i, O, P, Q, R, S int32
	var aq int32
	t = 0
	T = m.G0
	j = T - 16
	m.G0 = j
	u = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != u {
		goto l
	}
	l = l0 + 48
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		f = w
		goto e
	}
	n = A
n:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != 0 {
		goto o
	}
	B = 0
p:
	f = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if D == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	k = 0
	d = ab
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch E - 9 {
	case 0, 4:
		goto r
	case 1, 3:
		goto g
	case 2, 5:
		c = k
		goto a
	default:
	}
	if E != 1 {
		goto g
	}
	g = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if F == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	ad = Fn5077(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+36))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	h = af
i:
	if f == h {
		goto t
	}
	if f == 0 {
		goto u
	}
	if h == 0 {
		goto v
	}
	r = f
	s = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L != ap {
		goto x
	}
	N = 1
	if L != 0 {
		r = r + N
		s = s + N
		goto w
	}
	i = 1
b:
	if i != 0 {
		goto y
	}
	O = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
j:
	m.G0 = j + 16
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn691(m, Q, S, 0, P, R)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	goto j
l:
	v = 1
	m.StepsLeft = b - 1
	Fn690(m, v, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		P = 0
		Q = u
		R = t
		S = t
		goto k
	}
d:
	m.StepsLeft = b
	return
m:
	y = 1
	if x == y {
		f = w
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn708(m, l, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if z != 0 {
		n = z
		goto n
	}
	P = 5
	Q = 9
	R = l
	S = y
	goto k
o:
	B = n + 16
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto j
A:
	h = c
	goto i
a:
	goto A
r:
	m.StepsLeft = b - 1
	K = Fn5499(m, d)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		d = K
		goto f
	}
	c = k
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 0 {
		c = k
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ao == 1 {
		d = q
		goto f
	}
	c = k
	goto a
h:
	G = g + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if e != 0 {
		goto C
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == o {
		c = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if an == 1 {
		g = p
		goto s
	}
	c = o
	goto a
c:
	G = e + 24
	goto B
C:
	H = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if H == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	ah = Fn12436(m, H, ag)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	al = Fn5077(m, ak, 8488963)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 0 {
		goto D
	}
E:
	h = 0
	goto i
D:
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if am != 0 {
		c = J
		goto a
	}
	goto E
t:
	i = 1
	goto b
u:
	i = 0
	goto b
v:
	i = 0
	goto b
x:
	i = 0
	goto b
y:
	O = 3
	goto z
}
func Fn13299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, e, q, r, s, t, u, v, i, d int32
	var h, j, w, f, x, y, z, A, B, C int32
	_ = x
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8474754, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	e = Fn5449(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 16
	h = 0
	if d == h {
		f = h
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	f = w
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6205(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn6206(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i-12))) = 0
	m.StepsLeft = b - 1
	Fn6233(m, d, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6231(m, d, e, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	u = Fn5074(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = u
	goto g
}
func Fn13334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, e, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x, y, z, A, B int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8918767
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn728(m, i, 8556489, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	e = Fn5289(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8648655, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5293(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5449(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	s = Fn5074(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	f = Fn13536(m, l1, u, d, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 11275116
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(w)
	m.StepsLeft = b - 1
	x = Fn12448(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	goto b
}
func Fn13425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, i, R, j, f, r, b, d, s, x, y, z, t, S, A, T int32
	var U, B, k, e, n, u, V, W, C, D, X, E, F, Y, o, v int32
	var Z, aa, G, ab, H, ac, g, ad, l, w, I, ae, J, K, L, af int32
	var h, N, O, p, ag, P, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, q int32
	Q = m.G0
	i = Q - 16
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	j = l1 + l2
	f = l1
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = f
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r == j {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = i + 12
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	e = k & 255
	if 0 <= k {
		N = e
		goto i
	}
	if uint32(k) <= 4294967263 {
		goto o
	}
	if uint32(k) <= 4294967279 {
		goto p
	}
	if 4294967284 < uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 7
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == o {
		goto q
	}
	switch e - 240 {
	case 0:
		goto r
	default:
		g = 3
	case 4:
		goto s
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ad
	w = g
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(j) <= uint32(l) {
		goto u
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -64 <= I {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I&63 | ae<<6
	J = 1
	K = l + J
	L = w - J
	if L != 0 {
		l = K
		w = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = af
j:
	if uint32(p) <= 1114111 {
		goto w
	}
	P = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, f, r-f)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	if aj != 0 {
		q = P
		goto d
	}
	if p == 3145727 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, am, 8388638, 3)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao != 0 {
		q = P
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = aq
	goto k
d:
	m.G0 = i + 16
	m.StepsLeft = c
	return q
g:
	q = 0
	goto d
m:
	if f == j {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, ar, f, j-f)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	if at == 0 {
		goto g
	}
	q = -1
	goto d
e:
	p = 2097151
	goto j
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(O)
	goto e
i:
	p = N
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	N = 3145727
	goto i
n:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if y == x {
		g = s
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(t) < uint32(y) {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(S) < uint32(t) {
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z + A
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t&63 | U<<6
	g = s - A
	goto c
o:
	if uint32(k) < 4294967234 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 31
	g = 1
	goto c
h:
	g = 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 15
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == n {
		goto y
	}
	if e != 237 {
		goto z
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -97 < E {
		goto a
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n + F
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E&31 | Y<<6
	g = F
	goto c
y:
	u = 2
	if e == 237 {
		W = 40832
		*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(W)
		h = u
		goto b
	}
	if e != 224 {
		h = u
		goto b
	}
	V = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(V)
	h = u
	goto b
z:
	if e != 224 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((C - -64)&255) < 224 {
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n + D
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C&63 | X<<6
	g = D
	goto c
q:
	v = 3
	switch e - 240 {
	case 0:
		goto A
	default:
		h = v
		goto b
	case 4:
	}
	aa = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(aa)
	h = v
	goto b
A:
	Z = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(Z)
	h = v
	goto b
s:
	H = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -113 < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H&15 | ac<<6
	goto h
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((G - -64)&255) < 208 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G&63 | ab<<6
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	h = w
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto a
w:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = ag
	goto l
f:
	m.StepsLeft = c
	return 0
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = 14
	goto g
}
func Fn13476(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, s, b, t, u, v, f, g, d, w, j, k, h, l, x, i int32
	var n, y, o, z, A, B, p, C, D, q, r, E, F, G, H, I int32
	_ = H
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	m.StepsLeft = c - 1
	u = Fn728(m, t, 8556714, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto d
	}
	g = 1
	m.StepsLeft = c - 1
	d = Fn6115(m, f, -1, g)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(d == 0)|base.B2i32(f == d) != 0 {
		i = g
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 58 {
		goto e
	}
	l = d
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	i = base.B2i32(x&255 != 0)
c:
	n = i
g:
	if n != 0 {
		goto h
	}
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B != 0 {
		goto i
	}
	p = o
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto k
	}
	q = 0
l:
	m.StepsLeft = c - 1
	r = Fn5445(m, o, z, p, q)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	H = Fn13536(m, l1, G, r, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	n = -1
	goto g
e:
	j = 1
	k = d + j
	m.StepsLeft = c - 1
	h = Fn6115(m, k, -1, j)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(h == 0)|base.B2i32(k == h) != 0 {
		i = g
		goto c
	}
	l = h
	goto f
h:
	m.StepsLeft = c - 1
	Fn12458(m, 14, 1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	p = A
	goto j
k:
	q = C
	goto l
m:
	m.StepsLeft = c - 1
	Fn12458(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, q, d, A, r, s, B, C, i, j, D, t, k, u, e int32
	var f, E, v, F, G, w, l, x, n, o, H, g, I, y, J, K int32
	var L, N, O, P, p, Q, R, S, h int32
	_ = B
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 - 8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A != d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r != 0 {
		y = r
		goto i
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto j
	}
	i = s
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(D|i)<<2)))
	if t == -1 {
		goto e
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == l1 {
		n = k
		goto f
	}
	e = k
	f = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(E != i) != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v != F {
		goto g
	}
	m.StepsLeft = b - 1
	G = Fn23700(m, f+16, l1+16, v)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		n = e
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto e
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != l1 {
		e = l
		f = x
		goto l
	}
	n = l
f:
	o = n
m:
	if o != 0 {
		goto n
	}
	g = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if g == 0 {
		goto c
	}
	y = g
i:
	if l2 == 2 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0-16, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		p = 0
	}
h:
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = p
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	R = Fn4487(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = base.B2i32(R != 0)
	goto b
j:
	m.StepsLeft = b - 1
	B = Fn4536(m, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = C
	goto k
e:
	o = 0
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	g = H
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	goto q
r:
	h = 1
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	h = 0
	goto b
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	p = base.B2i32(P != 1)
	goto h
u:
	m.StepsLeft = b - 1
	N = Fn4737(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
	goto h
}
func Fn13566(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, d, o, e, j, k, p, q, c, f, r, s, g, h, l int32
	if l1&524 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	d = Fn5030(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = 16
	k = d + j
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = e
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+(i+j)))))
	h = 0
	if base.B2i32(l1&8 != e)&base.B2i32(126 < uint32(g))|base.B2i32(base.B2i32(l1&4 == e)|base.B2i32(31 < uint32(g)) == h)|base.B2i32(base.B2i32(l1&512 == e)|base.B2i32(g != 96) == h) == h {
		goto f
	}
	l = c
g:
	c = l
	f = f + 1
	goto d
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(r)
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(g)
	l = c + 1
	goto g
}
func Fn13627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, q, r, s, i, t, j, u, d, v, k, l, e, c, f int32
	var n, g, o int32
	if l1|l2|l3 < 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		goto g
	}
	r = base.I32_div_u_s(int32(2147483647), l1)
	if r < l3 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1*l2, l1*l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	k = 64
k:
	if d != 0 {
		goto l
	}
	l = l4
m:
	e = k
	c = l
n:
	if base.B2i32(c == 0)|(base.B2i32(l3 <= l2)|e) != 0 {
		g = e
		goto b
	}
	f = 0
	n = (l3 - l2) * l1
	if n == f {
		g = f
		goto b
	}
	base.MemoryFill(m, c+l1*l2, int32(0), n)
	g = f
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = g
	m.StepsLeft = a
	return c
d:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 6
	m.StepsLeft = a
	return l4
c:
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l5))) = o
	m.StepsLeft = a
	return o
e:
	h = l1
	goto f
g:
	if l4 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 10
	m.StepsLeft = a
	return l4
i:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1*l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
	j = 64
p:
	e = j
	c = i
	goto n
o:
	j = 0
	goto p
j:
	k = 0
	goto k
l:
	l = d
	goto m
}
func Fn13649(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, k, l, n, t, u, d, f, o, p, v, i, w, c, x int32
	var q, r, j, g, h int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(s)+100))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l | 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d|f < 0 {
		goto d
	}
	o = 0
	if f == o {
		goto e
	}
	if d == 0 {
		g = o
		h = 0
		goto a
	}
	v = base.I32_div_u_s(int32(2147483647), f)
	if v < d {
		goto f
	}
	i = d * f
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = 64
i:
	r = 0
	if base.B2i32(c == r)|base.B2i32(d <= r) != 0 {
		g = c
		h = q
		goto a
	}
	j = 0
	if i == j {
		g = c
		h = j
		goto a
	}
	base.MemoryFill(m, c, int32(0), i)
	g = c
	h = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	m.StepsLeft = b
	return h
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, e, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto k
	}
g:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return 6
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	m.StepsLeft = b
	return p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return 10
h:
	q = 0
	goto i
}
func Fn13760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, q, r, s, t, u, v, i, e, d, j, w, x, y int32
	var z, k, A, l, n, f, g, B, o int32
	var C, D int64
	h = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m.StepsLeft = b - 1
	s = Fn13679(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = r
	m.G0 = c + 48
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn13744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	C = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	i = c + 16
	e = h
	d = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j = Fn13745(m, i, l0, c+40, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < uint32(x) {
		f = e
		g = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn13620(m, z, k, c+44)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		f = e
		g = d
		goto b
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto f
	}
	if n == d {
		f = l
		g = d
		goto b
	}
	o = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(o)
	goto d
h:
	o = 1
	goto g
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 0 {
		i = j
		e = f
		d = g
		goto e
	}
	goto h
f:
	f = l
	g = n
	goto b
}
func Fn13847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	d := m.M
	var G, ai, e, b, H, c, h, aj, a, s, j, ak, t, u, I, v int32
	var J, K, w, x, y, k, l, al, z, A, L, B, N, O, C, n int32
	var o, am, D, E, P, F, Q, R, f, S, an, i int32
	var T, p, U, V, W, X, ao, Y, q, Z, aa, ab, ac, ap, ad, r int64
	var ae, af, ag, ah, aq int64
	_, _, _ = ak, al, am
	G = 0
	ai = *(*int32)(unsafe.Add(d, uint32(l0)))
	if ai == G {
		goto c
	}
	e = 0
	b = 65536
	H = G
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c = *(*int32)(unsafe.Add(d, uint32(e+l2)))
	if c == 0 {
		f = b
		goto a
	}
	h = 0
	aj = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	a = *(*int32)(unsafe.Add(d, uint32(aj+e)))
	if a == h {
		i = h
		goto b
	}
	if a == c {
		f = b
		goto a
	}
	if l1&16384 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(d, uint32(e+l3)))
	if a <= w {
		i = h
		goto b
	}
	x = *(*int32)(unsafe.Add(d, uint32(e+l4)))
	if x <= a {
		i = h
		goto b
	}
	if a < c {
		goto f
	}
	C = x - a
	n = x - c
	o = 0
	ad = base.I64_extend_i32_s(n)
	am = base.B2i32(n < o)
	if n < o {
		goto g
	}
	r = ad
h:
	if r == 0 {
		goto i
	}
	ae = base.I64_extend_i32_s(C)
	if C < 0 {
		goto j
	}
	af = ae
k:
	ag = base.I64_extend_i32_s(b)
	if b < 0 {
		goto l
	}
	ah = ag
m:
	aq = base.I64_div_u_s(af*ah+int64(uint64(r)>>1), r)
	D = base.I32_wrap_i64(aq)
n:
	E = 0
	P = b>>31 | 1
	if C < E {
		goto o
	}
	F = P
p:
	if n < o {
		goto q
	}
	Q = F
r:
	if Q < 0 {
		goto s
	}
	R = D
t:
	f = R
a:
	S = H + 1
	an = *(*int32)(unsafe.Add(d, uint32(l0)))
	if uint32(S) < uint32(an) {
		e = e + 4
		b = f
		H = S
		goto d
	}
	i = f
b:
	m.StepsLeft = g
	return i
c:
	m.StepsLeft = g
	return 65536
e:
	s = 0
	if base.B2i32(base.B2i32(a < c)&base.B2i32(s < a) == s)&(base.B2i32(a <= c)|base.B2i32(s <= a)) != 0 {
		i = h
		goto b
	}
	j = 0
	T = base.I64_extend_i32_s(c)
	ak = base.B2i32(c < j)
	if c < j {
		goto u
	}
	p = T
v:
	if p == 0 {
		goto w
	}
	U = base.I64_extend_i32_s(a)
	if a < 0 {
		goto x
	}
	V = U
y:
	W = base.I64_extend_i32_s(b)
	if b < 0 {
		goto z
	}
	X = W
A:
	ao = base.I64_div_u_s(V*X+int64(uint64(p)>>1), p)
	t = base.I32_wrap_i64(ao)
B:
	u = 0
	I = b>>31 | 1
	if a < u {
		goto C
	}
	v = I
D:
	if c < j {
		goto E
	}
	J = v
F:
	if J < 0 {
		goto G
	}
	K = t
H:
	f = K
	goto a
u:
	p = 0 - T
	goto v
w:
	t = 2147483647
	goto B
x:
	V = 0 - U
	goto y
z:
	X = 0 - W
	goto A
C:
	v = u - I
	goto D
E:
	J = u - v
	goto F
G:
	K = j - t
	goto H
f:
	y = a - w
	k = c - w
	l = 0
	Y = base.I64_extend_i32_s(k)
	al = base.B2i32(k < l)
	if k < l {
		goto I
	}
	q = Y
J:
	if q == 0 {
		goto K
	}
	Z = base.I64_extend_i32_s(y)
	if y < 0 {
		goto L
	}
	aa = Z
M:
	ab = base.I64_extend_i32_s(b)
	if b < 0 {
		goto N
	}
	ac = ab
O:
	ap = base.I64_div_u_s(aa*ac+int64(uint64(q)>>1), q)
	z = base.I32_wrap_i64(ap)
P:
	A = 0
	L = b>>31 | 1
	if y < A {
		goto Q
	}
	B = L
R:
	if k < l {
		goto S
	}
	N = B
T:
	if N < 0 {
		goto U
	}
	O = z
V:
	f = O
	goto a
I:
	q = 0 - Y
	goto J
K:
	z = 2147483647
	goto P
L:
	aa = 0 - Z
	goto M
N:
	ac = 0 - ab
	goto O
Q:
	B = A - L
	goto R
S:
	N = A - B
	goto T
U:
	O = l - z
	goto V
g:
	r = 0 - ad
	goto h
i:
	D = 2147483647
	goto n
j:
	af = 0 - ae
	goto k
l:
	ah = 0 - ag
	goto m
o:
	F = E - P
	goto p
q:
	Q = E - F
	goto r
s:
	R = o - D
	goto t
}
func Fn13914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, n, o, v, d, p, q, e, f, k, r, g, h, s, i int32
	var t, w, l, u int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+532))
	if c == j {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	d = j
	p = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 65536
	if o == 0 {
		i = q
		goto a
	}
	e = 0
	f = q
	k = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(e) {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	if int32(uint32(d)>>(uint(e)%32))&1 != 0 {
		goto h
	}
	g = 65536 - r
i:
	if g <= 0 {
		goto j
	}
	if 65535 < uint32(g) {
		h = f
		goto b
	}
	h = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(g)*base.I64_extend_i32_u(f)+32768) >> 16))
b:
	s = e + 1
	if o != s {
		e = s
		f = h
		k = k + 4
		goto f
	}
	i = h
a:
	t = v + d<<2
	w = *(*int32)(unsafe.Add(b, uint32(t)))
	if i != w {
		goto k
	}
	l = p
l:
	u = d + 1
	if u != n {
		d = u
		p = l
		goto e
	}
	m.StepsLeft = a
	return base.I32_extend8_s(l - 1)
c:
	m.StepsLeft = a
	return 6
d:
	m.StepsLeft = a
	return -1
g:
	h = int32(uint32(f) >> 1)
	goto b
h:
	g = r
	goto i
j:
	i = 0
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(t))) = i
	l = 1
	goto l
}
func Fn13920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, l, n, o, p, e, q, f, g, y, h, z, r, A, s int32
	var B, i, t, u, j, k, v, C, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	l = d & 3
	n = *(*int32)(unsafe.Add(a, uint32(c)+136))
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	p = 0
	if 4 <= uint32(d) {
		goto c
	}
	t = p
d:
	u = t << 2
	j = o + u
	k = u + n
	v = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	w = 4
	x = v - 1
	if x != 0 {
		j = j + w
		k = k + w
		v = x
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	e = 0
	q = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + n
	g = e + o
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(f+h))) = z
	r = 8
	A = *(*int32)(unsafe.Add(a, uint32(g+r)))
	*(*int32)(unsafe.Add(a, uint32(f+r))) = A
	s = 12
	B = *(*int32)(unsafe.Add(a, uint32(g+s)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = B
	i = q + h
	if d&-4 != i {
		e = e + 16
		q = i
		goto f
	}
	if l == 0 {
		goto a
	}
	t = i
	goto d
}
func Fn13991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, c, H, i, v, w, j, x, I, J, K, y, f, z, L int32
	var A, N, O, B, P, Q, k, l, R, n, C, S, T, U, V, W int32
	var X, g, o, D, E, p, q, r, h, F, s, t, G, Y, d int32
	e = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if H == 2 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn13687(m, u, 8485394, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if B == 0 {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if Q == 0 {
		d = e
		goto a
	}
	k = 0
	l = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+1188))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(R+k))))
	if 391 <= uint32(n) {
		goto h
	}
	V = *(*int32)(unsafe.Add(b, uint32(B)+20))
	m.StepsLeft = a - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	g = W
i:
	if g == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(o == 0)|base.B2i32(o != D) != 0 {
		s = o
		t = D
		goto e
	}
	E = 1
	p = l1 + E
	q = g + E
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if h == 0 {
		s = h
		t = r
		goto e
	}
	F = 1
	if h == r {
		p = p + F
		q = q + F
		goto j
	}
	s = h
	t = r
e:
	if s-t == 0 {
		d = l
		goto a
	}
d:
	G = l + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(G) < uint32(Y) {
		k = k + 2
		l = G
		goto g
	}
	d = 0
a:
	m.StepsLeft = a
	return d
f:
	i = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if i == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if v == 0 {
		goto l
	}
	w = i + 20
	j = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	K = Fn23706(m, J, 8438334)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto n
	}
	y = j + 4
	if uint32(y) < uint32(w+v<<2) {
		j = y
		goto m
	}
	f = 0
c:
	m.StepsLeft = a - 1
	z = Fn13687(m, f, 8458121, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if z == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	if A == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	N = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a
	return N
k:
	f = 0
	goto c
l:
	f = 0
	goto c
n:
	f = x
	goto c
b:
	m.StepsLeft = a
	return 0
h:
	C = n - 391
	S = *(*int32)(unsafe.Add(b, uint32(c)+1356))
	if uint32(S) <= uint32(C) {
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+1360))
	U = *(*int32)(unsafe.Add(b, uint32(T+C<<2)))
	g = U
	goto i
}
func Fn14189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, d, o, p, q, h, r, s, i, e, t, u, v, w, b, f int32
	var x, j, y, z, k, g, l int32
	var A int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+760))
	o = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+3084))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = c - 1
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d+3048, l2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if uint32(s) <= uint32(h) {
		l = 3
		goto e
	}
	i = h << 2
	e = *(*int32)(unsafe.Add(a, uint32(d+i)+2024))
	if l1 == 0 {
		b = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(i+v)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	b = e
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = f
	x = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = x
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	z = *(*int32)(unsafe.Add(a, uint32(y)+1412))
	if z == 1 {
		g = j
		goto b
	}
	if uint32(f) < 1240 {
		g = 107
		goto b
	}
	if uint32(f) < 33900 {
		goto f
	}
	k = 32768
g:
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+768)) = b
	A = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+584)) = A
	l = j
e:
	m.StepsLeft = c
	return l
c:
	b = d + 1372
	goto a
d:
	m.StepsLeft = c
	return 0
f:
	k = 1131
	goto g
}
func Fn14272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, r, s, j, t, u, k, b, v, w, l int32
	var n, x, y, z, A, o, p, B, C, q, D, E, c int32
	d = 0
	if 65535 < uint32(l1) {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + 518
	g = e + 6
	h = int32(uint32(l1) >> 8)
	if h == 0 {
		goto b
	}
	j = g + h<<1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	k = t<<8 | u&248
	if k == 0 {
		c = d
		goto a
	}
	b = f + k
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = 8
	n = l1&255 - (v | w<<(uint(l)%32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(x|y<<(uint(l)%32)) <= uint32(n) {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	o = z | A<<8
	if o == 0 {
		c = d
		goto a
	}
	p = b + 6 + o + n<<1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	q = B<<8 | C
	if q == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c = (q + (D | E<<8)) & 65535
a:
	return c
b:
	i = g + l1<<1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r|s == 0 {
		b = f
		goto c
	}
	c = d
	goto a
}
func Fn14306(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var e, i, t, u, v, c, f, g, j, k, l, d, n, o, p, q int32
	var r, h, w, s, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e) < uint32(i) {
		goto b
	}
c:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(x)
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = t + e*12
	f = e
	g = u + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = 16711935
	l = base.I32_rotr(j&k, int32(8)) | base.I32_rotr(j, int32(24))&k
	if uint32(l) < uint32(g) {
		goto e
	}
	d = l
f:
	n = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = 16711935
	if uint32(base.I32_rotr(n&o, int32(8))|base.I32_rotr(n, int32(24))&o) < uint32(d) {
		goto a
	}
	p = 24
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	r = 16711935
	h = base.I32_rotr(q&r, int32(8)) | base.I32_rotr(q, p)&r
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(uint32(w) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
		m.StepsLeft = b
		return
	}
a:
	s = f + 1
	if i != s {
		c = c + 12
		f = s
		g = d
		goto d
	}
	goto c
e:
	d = g
	goto f
}
func Fn14344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, g, u, h, v, i, j, k, c, w, l, n, x int32
	var e, d, o, f, p, y, z, A int32
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	i = 142
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if j == 0 {
		f = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	c = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == w {
		goto g
	}
h:
	n = c + 16
	if uint32(n) < uint32(k+j<<4) {
		c = n
		goto f
	}
	f = i
b:
	m.StepsLeft = b
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	z = Fn13702(m, y, e, l3, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = b
	return z
a:
	if l4 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	f = 0
	goto b
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if g < u {
		goto k
	}
	h = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	e = v + l2
	d = s<<4 | 12
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = l2
	d = r
	goto a
k:
	h = g
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = x + l2
	d = l
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l != 0 {
		goto m
	}
	goto h
j:
	p = d
	goto c
i:
	m.StepsLeft = b
	return 0
}
func Fn14431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, o, d, e, f, p, q, g, c, b, h, r, s, t int32
	var u, v, y, z, i, w, j, x, A, B, C, D int32
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = k - l
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l3 & n >> (uint(o) % 32)
	if d < k {
		goto a
	}
	e = (l + l2 - 1) & n >> (uint(o) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if f < e {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	q = 0
	if q < e {
		goto c
	}
	g = q
d:
	c = int32(uint32(g) >> 3)
	b = p + c
	if d < f {
		goto e
	}
	h = f
f:
	r = 7
	s = int32(-128) >> (uint(h&r) % 32)
	t = int32(base.Ui32(int32(255)) >> (uint(g&r) % 32))
	u = h >> 3
	v = u - c
	if 0 < v {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = C | t&s
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
a:
	return
c:
	g = e
	goto d
e:
	h = d
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = y | t
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	if v == 1 {
		goto h
	}
	i = u - 1
	w = i - c
	if w == 0 {
		j = i
		goto b
	}
	base.MemoryFill(m, b+1, int32(255), w)
	j = i
b:
	x = j + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	B = A | s
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(B)
	return
h:
	j = c
	goto b
}
func Fn14608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, e, f, d, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_ = j
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn14676(m, c, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+220)))
	if i&2 != 0 {
		goto d
	}
e:
	e = c + 288
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto f
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+396))
	m.StepsLeft = a - 1
	Fn14566(m, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+396)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(c)+392))
	m.StepsLeft = a - 1
	Fn14566(m, c, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+400))
	m.StepsLeft = a - 1
	Fn14566(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+404))
	m.StepsLeft = a - 1
	Fn14566(m, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+400)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+392)) = 0
	v = *(*int32)(unsafe.Add(b, uint32(c)+728))
	m.StepsLeft = a - 1
	Fn14566(m, c, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+728)) = 0
	x = *(*int32)(unsafe.Add(b, uint32(c)+580))
	m.StepsLeft = a - 1
	Fn14566(m, c, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+580)) = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+420))
	m.StepsLeft = a - 1
	Fn14566(m, c, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+420)) = 0
	m.StepsLeft = a - 1
	Fn14565(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	j = Fn12228(m, c+232)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn14566(m, c, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto g
	}
	goto c
	goto c
}
func Fn14741(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, g, h, b, i, j, c, k, l float64
	if base.F64_gt(l0, float64(2)) != 0 {
		l = float64(0)
	} else {
		d = float64(0)
		if base.F64_le(l0, d) != 0 {
			e = d
		} else {
			e = base.F64_mul(base.F64_mul(l0, base.F64_mul(l0, l0)), float64(6))
		}
		f = float64(0)
		a = base.F64_add(l0, float64(2))
		if base.F64_le(a, f) != 0 {
			g = f
		} else {
			g = base.F64_mul(a, base.F64_mul(a, a))
		}
		h = float64(0)
		b = base.F64_add(l0, float64(1))
		if base.F64_le(b, h) != 0 {
			i = h
		} else {
			i = base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), float64(4))
		}
		j = float64(0)
		c = base.F64_add(l0, float64(-1))
		if base.F64_le(c, j) != 0 {
			k = j
		} else {
			k = base.F64_mul(base.F64_mul(c, base.F64_mul(c, c)), float64(4))
		}
		l = base.F64_mul(base.F64_sub(base.F64_add(e, base.F64_sub(g, i)), k), float64(0.1666666716337204))
	}
	return l
}
func Fn14874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, e, v, w, x, i, y, j, z, k, A, B, l, n, C int32
	var o, h, D, E, F, G, p, f, H, q, r, I, s, t, J, K int32
	var g, L, c int32
	d = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn5038(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9546
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9547
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 9548
	c = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v - 6 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto i
	}
	o = l0
	h = l
j:
	switch h {
	case 0:
		p = 8615200
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	G = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = G
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn697(m, l1, 8597107, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
e:
	m.StepsLeft = b - 1
	J = Fn14873(m, s, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
n:
	q = 0
	m.StepsLeft = b - 1
	r = Fn3211(m, k, 8796355, 8, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r == 0 {
		c = d
		goto b
	}
	s = r
	t = 1
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = j + 16
	m.StepsLeft = b - 1
	A = Fn23713(m, k)
	a = m.M
	b = m.StepsLeft
	if z == A {
		goto n
	}
	m.StepsLeft = b - 1
	Fn697(m, l1, 8498412, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	i = Fn102(m, l0, 8611746, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	s = i
	t = 0
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = C
	goto j
d:
	f = p
	goto c
l:
	p = 8660671
	goto d
k:
	f = 8674610
	goto c
m:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = F + 16
	goto c
}
func Fn14984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, n, f, o, p, q, g, h, r, s, t, u, i, j, v, w int32
	var d, x, e, y, z, A, B, C, D, E, F, k, l int32
	c = 32 - l3
	n = l2 << 2
	f = l0 + n
	o = l1 + n
	p = o - 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = q << (uint(l3) % 32)
	h = l2 - 1
	if h == 0 {
		k = g
		l = f
	} else {
		if h&1 != 0 {
			r = f - 4
			s = o - 8
			t = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(g) | int64(int32(uint32(t)>>(uint(c)%32))))
			u = s
			i = t << (uint(l3) % 32)
			j = r
			v = l2 - 2
		} else {
			u = p
			i = g
			j = f
			v = h
		}
		if l2 == 2 {
			k = i
			l = j
		} else {
			w = 8
			d = u - w
			x = i
			e = j - w
			y = v
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				z = 4
				A = *(*int32)(unsafe.Add(a, uint32(d+z)))
				*(*int32)(unsafe.Add(a, uint32(e+z))) = x | int32(uint32(A)>>(uint(c)%32))
				B = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(e))) = int32(int64(A<<(uint(l3)%32)) | int64(int32(uint32(B)>>(uint(c)%32))))
				C = 8
				D = e - C
				E = B << (uint(l3) % 32)
				F = y - 2
				if F != 0 {
					d = d - C
					x = E
					e = D
					y = F
					continue
				}
				break
				break
			}
			k = E
			l = D + 8
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = k
	m.StepsLeft = b
	return int32(uint32(q) >> (uint(c) % 32))
}
func Fn15080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, x, b, i, j, e, y, f, k, l, z, A, n, c int32
	var o, p, q, r, s, t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		return 1
	}
	g = d >> 31
	h = d ^ g - g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(x+h<<2-4)))
	if uint32(b) < 256 {
		i = 1
	} else {
		i = 9
	}
	if uint32(b) < 16777216 {
		j = 17
	} else {
		j = 25
	}
	if uint32(b) < 65536 {
		e = i
	} else {
		e = j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(e)%32)))+uint32(_consts[87]))))
	f = h<<5 + y + e - 33
	k = l1 * 20
	if l1&(l1-1) == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
		z = base.I32_div_u_s(f+l-1, l)
		return z
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	n = A + 1
	c = 16
	o = int32(uint32(n) >> (uint(c) % 32))
	p = 65535
	q = f & p
	r = o * q
	s = n & p
	t = int32(uint32(f) >> (uint(c) % 32))
	u = r + s*t + int32(uint32(s*q)>>(uint(c)%32))
	v = t * o
	if uint32(u) < uint32(r) {
		w = v + 65536
	} else {
		w = v
	}
	return int32(uint32(u)>>(uint(c)%32)) + w + 1
}
func Fn15110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var aN, aO, Y, aP, Z, A, h, aQ, aR, aa, r, aS, f, v, b, aT int32
	var B, aU, cE, ab, aV, ac, aW, aX, aY, ad, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, ae, a7, a8, a9, i, j, k, af, ag, C, ah, D, ai, ba int32
	var aj, E, ak, bb, bc, bd, be, al, am, s, cF, an, bf, bg, bh, w int32
	var bi, l, F, cG, bj, ao, ap, G, cH, bk, cI, bl, H, cJ, bm, aq int32
	var ar, I, cK, bn, cL, bo, bp, bq, e, br, x, J, c, bs, K, bt int32
	var cM, as, bu, at, bv, bw, bx, au, by, bz, bA, bB, bC, bD, bE, bF int32
	var av, bG, bH, bI, n, o, p, aw, ax, L, ay, N, az, bJ, aA, O int32
	var aB, bK, bL, bM, bN, aC, aD, t, cN, aE, bO, bP, bQ, y, bR, q int32
	var P, cO, bS, aF, aG, Q, cP, bT, cQ, bU, R, cR, bV, aH, aI, S int32
	var cS, bW, cT, bX, bY, bZ, b0, b1, b2, cU, b3, aJ, u, b4, b5, b6 int32
	var z, T, b7, U, g, aK, b8, b9, ca, V, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, W, aL, aM, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, X, cC, cD int32
	_, _ = cE, cM
	aN = 56
	aO = 5
	Y = l1 - aO
	aP = 1
	Z = base.I32_div_u_s(Y|aP, int32(3))
	A = int32(uint32(Z) >> (uint(aO) % 32))
	h = A + aP
	if uint32(aN) <= uint32(h) {
		goto g
	}
	aQ = h
h:
	aR = aQ << 2
	if aR != 0 {
		goto i
	}
j:
	if uint32(Y) < 5376 {
		goto c
	}
	aa = l0 + 224
	if 393215 < uint32(Y) {
		goto k
	}
	r = h
l:
	aS = r - 56
	f = 1792
	v = aS << 5
	b = base.I32_rem_u_s(f, int32(70))
	if b == 0 {
		goto m
	}
	if uint32(b) <= 32 {
		goto n
	}
	if uint32(b) <= 63 {
		goto o
	}
	a6 = 12
	ae = 70 - b
	a7 = 303335776
	a8 = b - 38
	a9 = 1762821251
	i = int32(int64(a9<<(uint(ae)%32)) | int64(int32(uint32(a6)>>(uint(b+-64)%32))))
	j = int32(int64(a6<<(uint(ae)%32)) | int64(int32(uint32(a7)>>(uint(a8)%32))))
	k = int32(int64(a7<<(uint(ae)%32)) | int64(int32(uint32(a9)>>(uint(a8)%32))))
a:
	ag = aS
	ah = aa
	ai = i
	aj = j
	ak = k
	af = ag
	C = ah
	D = ai
	ba = aj
	E = ak
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(d, uint32(C))) = D
	if af == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(d, uint32(C+4))) = E
	bb = 26
	bc = 6
	bd = af - 2
	if bd != 0 {
		ag = bd
		ah = C + 8
		ai = ba | D<<(uint(bc)%32)
		aj = int32(uint32(E) >> (uint(bb) % 32))
		ak = int32(uint32(D)>>(uint(bb)%32)) | E<<(uint(bc)%32)
		af = ag
		C = ah
		D = ai
		ba = aj
		E = ak
		goto p
	}
q:
	be = 2
	al = l0
	am = 4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = be + 1
	cF = *(*int32)(unsafe.Add(d, uint32(al)))
	if cF&am != 0 {
		goto d
	}
	an = s & 1
	if an != 0 {
		goto s
	}
	bf = -1
t:
	bg = s * 3
	bh = bg + an
	w = bf + (bh+2)*s
	if f+(v-1) < w {
		goto u
	}
	bi = 1
	l = (bh + bi) << (uint(bi) % 32)
	F = base.I32_rem_s(l, int32(32))
	if w < f {
		goto v
	}
	bj = w
w:
	ao = bj - f
	if ao < v {
		goto x
	}
y:
	H = (bg+6)*s + an
	if H < f {
		goto z
	}
	bm = H
A:
	aq = bm - f
	if v <= aq {
		goto d
	}
	ar = aq
	I = int32(1) << (uint(aq) % 32)
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = base.I32_div_s(ar, int32(32))
	bn = aa + cK<<2
	cL = *(*int32)(unsafe.Add(d, uint32(bn)))
	*(*int32)(unsafe.Add(d, uint32(bn))) = cL | I
	bo = ar + l
	if bo < v {
		ar = bo
		I = int32(int64(I<<(uint(F)%32)) | int64(int32(uint32(I)>>(uint(32-F)%32))))
		goto B
	}
d:
	bp = 1
	bq = base.I32_rotl(am, bp)
	be = s
	al = al + bq&bp<<2
	am = bq
	goto r
g:
	aQ = aN
	goto h
i:
	base.MemoryCopy(m, l0, int32(11425040), aR)
	goto j
c:
	b1 = 31
	if Z&b1 != b1 {
		goto C
	}
D:
	b3 = 0
	aJ = h >> 2
	if aJ != 0 {
		goto E
	}
	W = l0
	aL = b3
F:
	aM = h & 3
	if aM != 0 {
		goto G
	}
	cD = aL
H:
	m.StepsLeft = a
	return h<<5 - cD
k:
	r = h&2047 | 2048
	goto l
u:
	if uint32(A) < uint32(r) {
		goto c
	}
	e = r << 5
	br = r
	x = l0 + r<<2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 65536
	c = base.I32_rem_u_s(e, int32(70))
	if c == 0 {
		goto J
	}
	if uint32(c) <= 32 {
		goto K
	}
	if uint32(c) <= 63 {
		goto L
	}
	bF = 12
	av = 70 - c
	bG = 303335776
	bH = c - 38
	bI = 1762821251
	n = int32(int64(bI<<(uint(av)%32)) | int64(int32(uint32(bF)>>(uint(c+-64)%32))))
	o = int32(int64(bF<<(uint(av)%32)) | int64(int32(uint32(bG)>>(uint(bH)%32))))
	p = int32(int64(bG<<(uint(av)%32)) | int64(int32(uint32(bI)>>(uint(bH)%32))))
b:
	ax = 2048
	ay = x
	az = n
	aA = o
	aB = p
	aw = ax
	L = ay
	N = az
	bJ = aA
	O = aB
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(d, uint32(L))) = N
	if aw == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(d, uint32(L+4))) = O
	bK = 26
	bL = 6
	bM = aw - 2
	if bM != 0 {
		ax = bM
		ay = L + 8
		az = bJ | N<<(uint(bL)%32)
		aA = int32(uint32(O) >> (uint(bK) % 32))
		aB = int32(uint32(N)>>(uint(bK)%32)) | O<<(uint(bL)%32)
		aw = ax
		L = ay
		N = az
		bJ = aA
		O = aB
		goto M
	}
N:
	bN = 2
	aC = l0
	aD = 4
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = bN + 1
	cN = *(*int32)(unsafe.Add(d, uint32(aC)))
	if cN&aD != 0 {
		goto e
	}
	aE = t & 1
	if aE != 0 {
		goto P
	}
	bO = -1
Q:
	bP = t * 3
	bQ = bP + aE
	y = bO + (bQ+2)*t
	if e+65535 < y {
		goto R
	}
	bR = 1
	q = (bQ + bR) << (uint(bR) % 32)
	P = base.I32_rem_s(q, int32(32))
	if y < e {
		goto S
	}
	bS = y
T:
	aF = bS - e
	if aF < J {
		goto U
	}
V:
	R = (bP+6)*t + aE
	if R < e {
		goto W
	}
	bV = R
X:
	aH = bV - e
	if J <= aH {
		goto e
	}
	aI = aH
	S = int32(1) << (uint(aH) % 32)
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = base.I32_div_s(aI, int32(32))
	bW = x + cS<<2
	cT = *(*int32)(unsafe.Add(d, uint32(bW)))
	*(*int32)(unsafe.Add(d, uint32(bW))) = cT | S
	bX = aI + q
	if bX < J {
		aI = bX
		S = int32(int64(S<<(uint(P)%32)) | int64(int32(uint32(S)>>(uint(32-P)%32))))
		goto Y
	}
e:
	bY = 1
	bZ = base.I32_rotl(aD, bY)
	bN = t
	aC = aC + bZ&bY<<2
	aD = bZ
	goto O
m:
	i = 1762821251
	j = 12
	k = 303335776
	goto a
n:
	aT = 12
	B = 32
	aU = B - b
	cE = base.B2i32(b == B)
	if b == B {
		goto Z
	}
	ab = int32(int64(aT<<(uint(aU)%32)) | int64(int32(base.Ui32(int32(303335776))>>(uint(b)%32))))
aa:
	aV = 303335776
	if b == B {
		goto ab
	}
	ac = int32(int64(aV<<(uint(aU)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(b)%32))))
ac:
	if uint32(b) <= 6 {
		goto ad
	}
	aW = 1762821251
	i = ac
	j = int32(uint32(aW) >> (uint(b-6) % 32))
	k = int32(int64(ab) | int64(aW<<(uint(38-b)%32)))
	goto a
Z:
	ab = aT
	goto aa
ab:
	ac = aV
	goto ac
ad:
	i = ac
	j = int32(int64(int32(1762821251)<<(uint(6-b)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(b)%32))))
	k = ab
	goto a
o:
	aX = 303335776
	aY = b - 32
	ad = int32(int64(int32(12)<<(uint(64-b)%32)) | int64(int32(uint32(aX)>>(uint(aY)%32))))
	if !(uint32(b) <= 38) {
		a2 = 303335776
		a3 = 70 - b
		a4 = 1762821251
		a5 = b - 38
		i = int32(int64(ad) | int64(a4<<(uint(a3)%32)))
		j = int32(uint32(a2) >> (uint(a5) % 32))
		k = int32(int64(a2<<(uint(a3)%32)) | int64(int32(uint32(a4)>>(uint(a5)%32))))
		goto a
	}
	aZ = 38
	a0 = aZ - b
	a1 = int32(int64(int32(1762821251)<<(uint(a0)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(aY)%32))))
	if b == aZ {
		i = ad
		j = aX
		k = a1
		goto a
	}
	i = ad
	j = int32(int64(int32(303335776)<<(uint(a0)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(b-6)%32))))
	k = a1
	goto a
s:
	bf = s
	goto t
v:
	cG = base.I32_div_s(f+(w^-1), l)
	bj = (cG+1)*l + w
	goto w
x:
	ap = ao
	G = int32(1) << (uint(ao) % 32)
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = base.I32_div_s(ap, int32(32))
	bk = aa + cH<<2
	cI = *(*int32)(unsafe.Add(d, uint32(bk)))
	*(*int32)(unsafe.Add(d, uint32(bk))) = cI | G
	bl = ap + l
	if bl < v {
		ap = bl
		G = int32(int64(G<<(uint(F)%32)) | int64(int32(uint32(G)>>(uint(32-F)%32))))
		goto ae
	}
	goto y
z:
	cJ = base.I32_div_s(f+(H^-1), l)
	bm = (cJ+1)*l + H
	goto A
R:
	b0 = br + 2048
	if uint32(b0) <= uint32(A) {
		e = e + 65536
		br = b0
		x = x - -8192
		goto I
	}
	goto c
J:
	n = 1762821251
	o = 12
	p = 303335776
	goto b
K:
	bs = 12
	K = 32
	bt = K - c
	cM = base.B2i32(c == K)
	if c == K {
		goto af
	}
	as = int32(int64(bs<<(uint(bt)%32)) | int64(int32(base.Ui32(int32(303335776))>>(uint(c)%32))))
ag:
	bu = 303335776
	if c == K {
		goto ah
	}
	at = int32(int64(bu<<(uint(bt)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(c)%32))))
ai:
	if uint32(c) <= 6 {
		goto aj
	}
	bv = 1762821251
	n = at
	o = int32(uint32(bv) >> (uint(c-6) % 32))
	p = int32(int64(as) | int64(bv<<(uint(38-c)%32)))
	goto b
af:
	as = bs
	goto ag
ah:
	at = bu
	goto ai
aj:
	n = at
	o = int32(int64(int32(1762821251)<<(uint(6-c)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(c)%32))))
	p = as
	goto b
L:
	bw = 303335776
	bx = c - 32
	au = int32(int64(int32(12)<<(uint(64-c)%32)) | int64(int32(uint32(bw)>>(uint(bx)%32))))
	if !(uint32(c) <= 38) {
		bB = 303335776
		bC = 70 - c
		bD = 1762821251
		bE = c - 38
		n = int32(int64(au) | int64(bD<<(uint(bC)%32)))
		o = int32(uint32(bB) >> (uint(bE) % 32))
		p = int32(int64(bB<<(uint(bC)%32)) | int64(int32(uint32(bD)>>(uint(bE)%32))))
		goto b
	}
	by = 38
	bz = by - c
	bA = int32(int64(int32(1762821251)<<(uint(bz)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(bx)%32))))
	if c == by {
		n = au
		o = bw
		p = bA
		goto b
	}
	n = au
	o = int32(int64(int32(303335776)<<(uint(bz)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(c-6)%32))))
	p = bA
	goto b
P:
	bO = t
	goto Q
S:
	cO = base.I32_div_s(e+(y^-1), q)
	bS = (cO+1)*q + y
	goto T
U:
	aG = aF
	Q = int32(1) << (uint(aF) % 32)
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cP = base.I32_div_s(aG, int32(32))
	bT = x + cP<<2
	cQ = *(*int32)(unsafe.Add(d, uint32(bT)))
	*(*int32)(unsafe.Add(d, uint32(bT))) = cQ | Q
	bU = aG + q
	if bU < J {
		aG = bU
		Q = int32(int64(Q<<(uint(P)%32)) | int64(int32(uint32(Q)>>(uint(32-P)%32))))
		goto ak
	}
	goto V
W:
	cR = base.I32_div_s(e+(R^-1), q)
	bV = (cR+1)*q + R
	goto X
C:
	b2 = l0 + A<<2
	cU = *(*int32)(unsafe.Add(d, uint32(b2)))
	*(*int32)(unsafe.Add(d, uint32(b2))) = int32(int64(cU) | int64(int32(-1)<<(uint(Z+1)%32)))
	goto D
E:
	u = l0
	b4 = b3
	b5 = aJ
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = *(*int32)(unsafe.Add(d, uint32(u)))
	z = 1
	T = 1431655765
	b7 = b6 - int32(uint32(b6)>>(uint(z)%32))&T
	U = 2
	g = 858993459
	aK = 4
	b8 = *(*int32)(unsafe.Add(d, uint32(u+aK)))
	b9 = b8 - int32(uint32(b8)>>(uint(z)%32))&T
	ca = int32(uint32(b7)>>(uint(U)%32))&g + b7&g + b9&g + int32(uint32(b9)>>(uint(U)%32))&g
	V = 252645135
	cb = 8
	cc = *(*int32)(unsafe.Add(d, uint32(u+cb)))
	cd = cc - int32(uint32(cc)>>(uint(z)%32))&T
	ce = *(*int32)(unsafe.Add(d, uint32(u+12)))
	cf = ce - int32(uint32(ce)>>(uint(z)%32))&T
	cg = int32(uint32(cd)>>(uint(U)%32))&g + cd&g + cf&g + int32(uint32(cf)>>(uint(U)%32))&g
	ch = int32(uint32(ca)>>(uint(aK)%32))&V + ca&V + cg&V + int32(uint32(cg)>>(uint(aK)%32))&V
	ci = int32(uint32(ch)>>(uint(cb)%32)) + ch
	cj = 16
	ck = b4 + (int32(uint32(ci)>>(uint(cj)%32))+ci)&255
	cl = b5 - z
	if cl != 0 {
		u = u + cj
		b4 = ck
		b5 = cl
		goto al
	}
	W = l0 + aJ<<4
	aL = ck
	goto F
G:
	cm = *(*int32)(unsafe.Add(d, uint32(W)))
	cn = 1
	co = cm - int32(uint32(cm)>>(uint(cn)%32))&1431655765
	cp = 858993459
	cq = int32(uint32(co)>>2)&cp + co&cp
	cr = (int32(uint32(cq)>>4) + cq) & 252645135
	if aM == cn {
		X = cr
		goto f
	}
	cs = *(*int32)(unsafe.Add(d, uint32(W)+4))
	ct = cs - int32(uint32(cs)>>1)&1431655765
	cu = 2
	cv = 858993459
	cw = int32(uint32(ct)>>(uint(cu)%32))&cv + ct&cv
	cx = cr + (int32(uint32(cw)>>4)+cw)&252645135
	if aM == cu {
		X = cx
		goto f
	}
	cy = *(*int32)(unsafe.Add(d, uint32(W)+8))
	cz = cy - int32(uint32(cy)>>1)&1431655765
	cA = 858993459
	cB = int32(uint32(cz)>>2)&cA + cz&cA
	X = (int32(uint32(cB)>>4)+cB)&252645135 + cx
f:
	cC = X + int32(uint32(X)>>8)
	cD = (int32(uint32(cC)>>16)+cC)&255 + aL
	goto H
}
func Fn15357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, g, e, s, j, t, u, v, k, f, h, l, w, n, G int32
	var i, c, o, x, y, z, H, p, A, B, C, D, E, F, q int32
	var I int64
	r = 0
	I = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = I + base.I64_extend_i32_u(l2)<<3
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + d
	if uint32(g) <= 31 {
		if l2 == 0 {
			q = g
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			q = g
		}
	} else {
		e = g & 31
		if d != 0 {
			s = l0 + 73
			j = 32 - d
			if j != 0 {
				base.MemoryCopy(m, d+s, l1, j)
			} else {
			}
			t = j
			u = s
			v = 0
		} else {
			t = r
			u = r
			v = 1
		}
		f = v
		l = t
		n = u
		k = f
		h = l
		w = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k == 0 {
				G = m.G0
				i = G - 32
				m.G0 = i
				c = -32
				o = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if c != 0 {
						x = 32
						y = *(*int32)(unsafe.Add(b, uint32(w+c+x)))
						*(*int32)(unsafe.Add(b, uint32(c+i+x))) = y
						z = l0 + c - -64
						H = *(*int32)(unsafe.Add(b, uint32(z)))
						p = H + o
						A = y + p
						*(*int32)(unsafe.Add(b, uint32(z))) = A
						if p != 0 {
							B = 0
						} else {
							B = o
						}
						if uint32(A) < uint32(p) {
							C = 1
						} else {
							C = B
						}
						c = c + 4
						o = C
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn15359(m, l0, i)
				b = m.M
				a = m.StepsLeft
				m.G0 = i + 32
				f = 1
				k = f
				continue
			}
			D = h + 32
			if uint32(D) <= uint32(l2) {
				f = 0
				l = D
				n = l1 + h
				k = f
				h = l
				w = n
				continue
			}
			break
			break
		}
		E = l0 + 73
		if e != 0 {
			base.MemoryCopy(m, E, l1+h, e)
		} else {
		}
		F = 32 - e
		if F != 0 {
			base.MemoryFill(m, E+e, int32(0), F)
		} else {
		}
		q = e
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(q)
	m.StepsLeft = a
	return
}
func Fn15640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, e, f, o, p, q, r, g, h, i, s, t, u, v int32
	var j, k, l, w, x, y int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&16 == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	if l1 == 0 {
		goto g
	}
	if l2 < 0 {
		goto h
	}
	if c&4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = v - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k - l
	if k != l {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, w-4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	goto f
g:
	if c&4 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, o-4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	if c&4 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = r - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h - i
	if h != i {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, s-4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
}
func Fn15684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var a, k, b, g, l, n, h, i, j, o, e, p, f, q, r, s int32
	var t int32
	a = l1
	k = m.G0
	b = k - 16
	m.G0 = b
	g = 1
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto b
	}
	if uint32(a) <= 65535 {
		goto c
	}
	n = int32(uint32(a)>>12)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b)+13)) = uint8(n)
	h = b + 14
	i = int32(uint32(a)>>18) | -16
	j = 3
d:
	o = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(o)
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(i)
	e = j
e:
	p = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b+12+e))) = uint8(p)
	f = e + 1
f:
	if l3 != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(c, uint32(l2)))
	s = *(*int32)(unsafe.Add(c, uint32(r)+8))
	m.StepsLeft = d - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l2, b+12, f)
	c = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	m.G0 = b + 16
	m.StepsLeft = d
	return
a:
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(a)
	f = g
	goto f
b:
	l = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(l)
	e = g
	goto e
c:
	h = b + 13
	i = int32(uint32(a)>>12) | -32
	j = 2
	goto d
g:
	m.StepsLeft = d - 1
	Fn15676(m, l3, l0, f)
	c = m.M
	d = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto h
	}
i:
	m.StepsLeft = d
	return
}
func Fn15709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, p, e, f, q, j, g, k, l, r, s, t, u, v, c int32
	var w, x, n, y, z, A, B, C, o, D, h int32
	_ = B
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == p {
		goto e
	}
f:
	m.StepsLeft = b - 1
	c = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = c
	h = c
c:
	m.StepsLeft = b
	return h
e:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		h = i
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if d <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < j {
		goto j
	}
	g = j
k:
	if g < e {
		goto l
	}
	k = e
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s != 0 {
		goto n
	}
o:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	e = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = d
	goto k
l:
	k = g
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15495(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(n)
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	B = Fn15562(m, c, z, A, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f, d, k, c, l, e, v, w, g, x, y, n, z, A, o, B int32
	var C, p, h, q, r, i, j, s, D, E, t, u int32
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= f {
		goto a
	}
	k = d & 3
	if 4 <= uint32(d) {
		goto b
	}
	q = l1
	r = f
c:
	i = q
	j = r << 2
	s = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D+j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	t = 4
	u = s - 1
	if u != 0 {
		i = i + t
		j = j + t
		s = u
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	c = 0
	l = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l1 + c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	g = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+c+g)))
	*(*int32)(unsafe.Add(a, uint32(e+g))) = y
	n = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+c+n)))
	*(*int32)(unsafe.Add(a, uint32(e+n))) = A
	o = 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+c+o)))
	*(*int32)(unsafe.Add(a, uint32(e+o))) = C
	p = c + 16
	h = l + g
	if d&2147483644 != h {
		c = p
		l = h
		goto e
	}
	if k == 0 {
		goto a
	}
	q = l1 + p
	r = h
	goto c
}
func Fn15811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, r, k, b, l, g, s, t, d, u, h, v, w, c, e, n int32
	var i, o, x, p, y, z, q, j int32
	f = 0
	if l1 < f {
		j = f
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if r <= l1 {
			j = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)))
			if k != 0 {
				b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				l = *(*int32)(unsafe.Add(a, uint32(b)+20))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(k+l1<<1))))
				if g < l {
					s = *(*int32)(unsafe.Add(a, uint32(b)+4))
					c = b
					e = s + g
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(b)+12))
					c = b
					e = t + g - l
				}
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				h = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)))
				if 0 <= h {
					v = *(*int32)(unsafe.Add(a, uint32(d)+4))
					c = d
					e = v + h
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(d)+12))
					c = d
					e = w + h&2147483647
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = e
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if n != 0 {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(n+l1<<1))))
				o = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if o <= i {
					x = *(*int32)(unsafe.Add(a, uint32(c)+28))
					p = x + (i - o)
				} else {
					p = i
				}
				q = p | 1610612736
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				z = *(*int32)(unsafe.Add(a, uint32(y+l1<<2)))
				q = z
			}
			*(*int32)(unsafe.Add(a, uint32(l3)+12)) = q
			j = 1
		}
	}
	return j
}
func Fn15828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, C, af, c, d, ag, p, D, r, E, ah, ai, f, l, aj, ak int32
	var al, am, an, s, ao, i, j, ap, e, h, n, F, G, t, H, u int32
	var I, v, aq, J, ar, as, K, L, N, O, w, at, au, P, Q, x int32
	var R, av, S, T, U, V, W, y, aw, X, Y, ax, g, z, ay, az int32
	var aA, aB, q, o, A, aC, Z, aD, aE, aF, aa, aG, B, ab, aH, ac int32
	var k, ad, aI, aJ, aK, aL, aM int32
	if l3 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		goto e
	}
	if l0 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if C == af-1 {
		goto i
	}
	c = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(d) >> 28) {
	case 0, 6:
		goto j
	case 1, 7, 14:
		goto k
	case 2, 4, 5:
		goto l
	case 3:
		goto m
	case 8, 9:
		goto n
	default:
	}
e:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto e
m:
	m.StepsLeft = b - 1
	aL = Fn15829(m, l0, d, c, l1, l3)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	m.StepsLeft = b
	return aL
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = aB + 20
	o = -1
	if c < 0 {
		k = o
		goto b
	}
	A = d & 268435455
	switch int32(uint32(d)>>28) - 8 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		k = o
	}
b:
	ad = k
q:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aJ = Fn15829(m, l0, ad, aI, l1, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	m.StepsLeft = b
	return aJ
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = ap + 20
	h = -1
	if c < 0 {
		g = h
		goto a
	}
	n = d & 268435455
	switch int32(uint32(d)>>28) - 2 {
	case 0:
		goto r
	default:
		g = h
	case 2:
		goto s
	case 3:
		goto t
	}
a:
	z = g
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	az = Fn15829(m, l0, z, ay, l1, l3)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	m.StepsLeft = b
	return az
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = ag + 20
	D = 0
	if d&-268435456 == 1610612736 {
		goto u
	}
	if 268435455 < uint32(d) {
		i = D
		j = D
		goto c
	}
	if d != 0 {
		goto v
	}
	s = 43373776
w:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	i = s + 4
	j = ao
c:
	if l1 != 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return i
u:
	r = d & 268435455
	E = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if r < E {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = ai + (r-E)<<1
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if l&64512 != 56320 {
		goto B
	}
	if uint32(l) <= 57326 {
		goto C
	}
	if uint32(l) <= 57342 {
		goto D
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	i = f + 6
	j = al | am<<16
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+24))
	f = ah + r<<1
	goto A
B:
	m.StepsLeft = b - 1
	aj = Fn15534(m, f)
	a = m.M
	b = m.StepsLeft
	i = f
	j = aj
	goto c
C:
	i = f + 2
	j = l & 1023
	goto c
D:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	i = f + 4
	j = ak | l<<16 + 537985024
	goto c
v:
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s = an + d<<2
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto y
s:
	if n == 0 {
		g = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = T + n<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V <= c {
		g = h
		goto a
	}
	W = U + 4
	if l2 != 0 {
		goto E
	}
F:
	Y = 2
	ax = *(*int32)(unsafe.Add(a, uint32(W+V<<(uint(Y)%32)+c<<(uint(Y)%32))))
	g = ax
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = as + n<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(L) <= uint32(c) {
		g = h
		goto a
	}
	N = K + 2
	if l2 != 0 {
		goto G
	}
H:
	Q = 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(N+c<<(uint(Q)%32)+L<<(uint(Q)%32)))))
	R = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if R <= x {
		goto I
	}
	S = x
J:
	z = S | 1610612736
	goto f
r:
	if n == 0 {
		g = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = F + n<<2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(t) <= uint32(c) {
		g = h
		goto a
	}
	H = G + 2
	u = 1
	if l2 != 0 {
		goto K
	}
L:
	ar = *(*int32)(unsafe.Add(a, uint32(H+t<<(uint(u)%32)+(t^-1)&u<<(uint(u)%32)+c<<2)))
	z = ar
	goto f
K:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H+c<<1))))
	if v < I {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = aq + v - I
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	goto L
M:
	J = v + F
	goto N
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N+c<<1))))
	if w < O {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = au + w - O
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	goto H
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = at + w
	goto P
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	S = av + (x - R)
	goto J
E:
	y = *(*int32)(unsafe.Add(a, uint32(W+c<<2)))
	if 0 <= y {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = aw + y&2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	goto F
Q:
	X = y + T
	goto R
d:
	m.StepsLeft = b
	return 0
p:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = aF + A<<1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if uint32(aG) <= uint32(c) {
		k = o
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aa+c<<1)+2)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ab <= B {
		goto S
	}
	ac = B
T:
	k = ac | 1610612736
	goto b
o:
	if A == 0 {
		k = o
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = aC + A<<2
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aD <= c {
		k = o
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z+c<<2)+4))
	ad = aE
	goto q
S:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ac = aH + (B - ab)
	goto T
}
func Fn15889(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f := m.M
	var g, b, d, e, h, i, j, k, a int32
	g = 0
	b = -1
	if l0 < g {
		a = b
		goto a
	}
	if uint32(l0) < 76 {
		d = g
		e = 3
		goto b
	}
	if uint32(l0) < 4096 {
		a = b
		goto a
	}
	if uint32(l0) < 4123 {
		goto c
	}
	if uint32(l0) < 8192 {
		a = b
		goto a
	}
	if l0 == 8192 {
		goto d
	}
	if uint32(l0) < 12288 {
		a = b
		goto a
	}
	if l0 == 12288 {
		goto e
	}
	if uint32(l0) < 16384 {
		a = b
		goto a
	}
	if uint32(l0) < 16398 {
		goto f
	}
	if l0&2147483646 != 28672 {
		a = b
		goto a
	}
	d = -28672
	e = 251
b:
	h = *(*int32)(unsafe.Add(f, uint32((l0+d)<<3+e<<2)+uint32(_consts[90])))
	if h == 0 {
		a = b
		goto a
	}
	i = *(*int32)(unsafe.Add(f, uint32(h<<2)+uint32(_consts[91])))
	m.StepsLeft = c - 1
	j = Fn15887(m, i, l1)
	f = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	a = j
a:
	m.StepsLeft = c
	return a
c:
	d = -4096
	e = 157
	goto b
d:
	d = -8192
	e = 213
	goto b
e:
	d = -12288
	e = 217
	goto b
f:
	d = -16384
	e = 221
	goto b
g:
	m.StepsLeft = c
	return 0
}
func Fn16098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, s, E, F, g, t, u, j, v, G, w, x, y, h, k, H int32
	var e, l, n, I, J, K, c, L, z, N, o, p, O, q, d, A int32
	var f, B, C, D, P, i int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 2
	E = base.I32_div_s(r, s)
	if s <= r {
		goto e
	}
f:
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == h {
		i = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H <= 0 {
		i = h
		goto a
	}
	e = 0
	l = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if e < n {
		c = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if I <= e {
		c = n
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+e<<2)))
	c = K
c:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(L) < 32 {
		goto d
	}
	z = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < z {
		goto h
	}
	p = o >> 5
i:
	if uint32(p) <= uint32(z) {
		f = 65535
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto j
	}
	q = O
k:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(q+0))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto l
	}
	f = d
b:
	B = f
m:
	if l1 != B&255 {
		goto d
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return i
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = F
	t = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 255
	v = u & j
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	w = G - 1
	x = w & j
	if uint32(u^w) <= uint32(j) {
		goto o
	}
	if base.B2i32(uint32(l1) <= uint32(x))|base.B2i32(uint32(v) <= uint32(l1)) != 0 {
		i = 1
		goto a
	}
p:
	y = t - 1
	if y != 0 {
		g = g + 8
		t = y
		goto n
	}
	goto f
o:
	if base.B2i32(uint32(l1) < uint32(v))|base.B2i32(uint32(x) < uint32(l1)) != 0 {
		goto p
	}
	m.StepsLeft = b
	return 1
q:
	i = h
	goto a
d:
	C = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C < P {
		e = C
		l = D
		goto g
	}
	goto q
h:
	p = N
	goto i
j:
	q = c + 6
	goto k
l:
	if 1 == p {
		f = d
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	if A&64512 != 56320 {
		f = d
		goto b
	}
	B = d<<10 + A - 56613888
	goto m
}
func Fn16124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, i, e, d, j, n, o, p, q, f, r, g, k, s int32
	var t, u, v, w int32
	_, _, _ = p, t, v
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	h = 0
	if l1 < 32 {
		goto g
	}
	if uint32(l1) < 127 {
		e = h
		goto b
	}
	if uint32(l1) < 160 {
		goto h
	}
	if uint32(l1) < 55296 {
		e = h
		goto b
	}
	i = 65534
	if l1&i == i {
		goto i
	}
	if uint32(l1) < 57344 {
		goto j
	}
	if uint32(l1-64976) < 32 {
		e = 1
		goto b
	}
	e = base.B2i32(1114111 < uint32(l1))
b:
	d = e
a:
	j = d
k:
	if j != 0 {
		goto l
	}
	switch l1 - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto m
	default:
	}
	f = 0
	if l1 < f {
		g = f
		goto d
	}
	if uint32(l1) <= 255 {
		goto n
	}
	if 27 < uint32(l1-8206) {
		g = f
		goto d
	}
	g = base.B2i32(uint32(l1-8232) < 4294967272)
d:
	k = g
o:
	if k == 0 {
		goto e
	}
	s = 92
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(s)
	m.StepsLeft = a - 1
	t = Fn15588(m, l0, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
e:
	m.StepsLeft = a - 1
	v = Fn15618(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
p:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	j = base.B2i32(uint32(l1-127) < 4294967201)
	goto k
g:
	d = 1
	goto a
h:
	d = 1
	goto a
i:
	d = 1
	goto a
j:
	d = 1
	goto a
l:
	m.StepsLeft = a - 1
	Fn15666(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto p
	}
c:
	m.StepsLeft = a
	return
m:
	o = 92
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(o)
	m.StepsLeft = a - 1
	p = Fn15588(m, l0, c+12, 0, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto e
n:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[92]))))
	k = int32(uint32(r)>>2) & 1
	goto o
}
func Fn16218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, g, q, r, s, t, u, v, w, h, i, x, y, c, z int32
	var A, j, k, B, C, D, E, F, G, H, I, J, l, e, n, o int32
	var K, L, N, f int32
	_ = v
	d = 0
	if l1 == d {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto d
	}
	g = 46121292
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	if r != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if s == 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	if u != 0 {
		goto b
	}
	v = 46120644
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = g
	*(*int32)(unsafe.Add(a, _consts[96])) = w
	*(*int32)(unsafe.Add(a, _consts[93])) = g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if h == 0 {
		goto j
	}
	j = h
k:
	k = 0
	m.StepsLeft = b - 1
	Fn15756(m, j, l1, k, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C <= 0 {
		goto l
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		f = k
		goto f
	}
	e = l0
	n = l1
	o = 16
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K+o)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = n
f:
	m.StepsLeft = b
	return f
g:
	e = l1
	n = l
	o = 4
	goto m
d:
	if l1 == 0 {
		f = d
		goto f
	}
	l = d
	goto g
h:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(t)
	goto i
c:
	l = 0
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	i = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	c = Fn15746(m, i, 10034, 0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	j = c
	goto k
a:
	m.StepsLeft = b
	return 0
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16269(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, G, e, H, I, s, J, K, L, t, N, u, O, P, Q, v int32
	var w, R, b, S, T, U, x, y, f, V, W, X, Y, Z, aa, ab int32
	var n, j, ac, q, ad, g, ae, af, z, h, ag, ah, i, ai, aj, ak int32
	var al, am, an, o, ao, d, A, ap, aq, ar, as, B, C, D, E, F int32
	var at, k, r, p int32
	_ = I
	l = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	H = *(*int32)(unsafe.Add(a, _consts[97]))
	if H == 2 {
		goto g
	}
	I = 46121504
	s = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if J == s {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	if N != 1 {
		u = s
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	if w != 0 {
		goto m
	}
	b = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < S {
		p = l
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l0 < T {
		p = l
		goto d
	}
	if uint32(l0) <= 65535 {
		goto o
	}
p:
	if l0&-1024 != 55296 {
		goto q
	}
	q = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(q) < uint32(ad) {
		d = q
		goto b
	}
	g = q
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(ae) <= uint32(g) {
		k = 0
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(af) <= uint32(g) {
		d = g
		goto b
	}
	z = g & 6
	if 3 <= uint32(z) {
		goto s
	}
	r = int32(uint32(z) >> 1)
i:
	p = r
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return p
g:
	v = *(*int32)(unsafe.Add(a, _consts[98]))
	if v <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	goto c
t:
	if u == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	O = Fn16263(m, e+12)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = O
	m.StepsLeft = c - 1
	Fn15511(m, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[100])) = 10210
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, _consts[98])) = Q
	*(*int32)(unsafe.Add(a, _consts[97])) = 2
	goto c
j:
	m.StepsLeft = c - 1
	Fn15514(m, 28, 9958)
	a = m.M
	c = m.StepsLeft
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(K)
	goto k
h:
	goto t
l:
	t = 1
	*(*int32)(unsafe.Add(a, _consts[97])) = t
	u = t
	goto h
u:
	m.StepsLeft = c
	return 0
m:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	b = R
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l0)>>8)))))
	y = 0
	if base.B2i32(x == y)|base.B2i32(int32(1)<<(uint(int32(uint32(l0)>>5)&7)%32)&x == y) != 0 {
		p = l
		goto d
	}
	goto p
a:
	r = k
	goto i
b:
	A = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(d) <= uint32(ap) {
		k = A
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if d == aq|1 {
		k = A
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(d) < uint32(B) {
		goto v
	}
	C = as + (d - B)
w:
	D = ar + C&65534
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	F = int32(uint32(E) >> 8)
	if E&128 == 0 {
		k = F
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	k = at<<8 | F
	goto a
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l0) <= 65535 {
		goto x
	}
	if uint32(l0) <= 1114111 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = ab - 1
e:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(V+n<<1))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(j) < uint32(ac) {
		d = j
		goto b
	}
	if uint32(j) < 64512 {
		g = j
		goto r
	}
	r = int32(uint32(j)>>1) & 255 * 257
	goto i
x:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+int32(uint32(l0)>>5)&134217726))))
	n = X + l0&63
	goto e
y:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if !(Y <= l0) {
		m.StepsLeft = c - 1
		aa = Fn16041(m, f, l0)
		a = m.M
		c = m.StepsLeft
		n = aa
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = Z - 2
	goto e
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	i = l0 + int32(uint32(g)>>3) - ah
	if uint32(i) <= 65535 {
		goto z
	}
	if uint32(i) <= 1114111 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = an - 1
f:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ag+o<<1))))
	d = ao
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+int32(uint32(i)>>5)&134217726))))
	o = aj + i&63
	goto f
A:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if !(ak <= i) {
		m.StepsLeft = c - 1
		am = Fn16041(m, h, i)
		a = m.M
		c = m.StepsLeft
		o = am
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = al - 2
	goto f
v:
	C = d
	goto w
}
func Fn16277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, w, x, y, z, A, e, B, l, C, n, o, h, p, q int32
	var D, i, r, s, E, t, F, u, G, f, j, g, k, H, I, J int32
	var v, K, L, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 == 55296 {
		g = 1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= 65535 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = G - 1
b:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	if uint32(j) < 64512 {
		g = j
		goto c
	}
	c = int32(uint32(j) >> 1)
a:
	return c & 255
c:
	k = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if uint32(g) < uint32(H) {
		c = k
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(I) <= uint32(g) {
		c = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	v = J + g&65534
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K&128 == 0 {
		c = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	c = L
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
	f = y + l1&63
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z <= l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if B != 0 {
		goto g
	}
	l = 2040
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+l))))
	n = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+C<<1))))
	o = n & 65535
	h = int32(uint32(l1) >> 4)
	p = h & 31
	if 0 <= n {
		goto i
	}
	i = 1
	r = 2
	s = e + o&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(p)>>(uint(r)%32))&6
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	t = h & 7 << (uint(i) % 32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s+t)+2)))
	u = E<<(uint(t+r)%32)&196608 | F
j:
	f = u + l1&15
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = A - 2
	goto b
g:
	l = 128
	goto h
i:
	q = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e+p<<(uint(q)%32)+o<<(uint(q)%32)))))
	u = D
	goto j
}
func Fn16404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, h, I, J, K, i, L, q, r, j, s, d, f, k, l, b int32
	var t, u, v, N, w, n, c, x, O, g, y, z, A, B, P, C int32
	var D, Q, E, F, o, G, p, e int32
	H = m.G0
	h = H - 16
	m.G0 = h
	if l2 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto b
	}
	if l0 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == J<<1|base.B2i32(K != 0) {
		goto b
	}
	if l1&-7 != 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
b:
	m.G0 = h + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if 4 <= uint32(l1) {
		goto j
	}
	q = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	if l1&1 == 0 {
		goto l
	}
	r = i - 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(r+j))))
	if s < 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
g:
	i = int32(uint32(l1) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i <= L {
		goto i
	}
	goto h
j:
	q = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	goto b
m:
	d = h + 12
	f = s & 255
	if f&192 != 128 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k <= 0 {
		goto a
	}
	l = k - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	if uint32((b+62)&255) <= 50 {
		goto p
	}
	if base.B2i32(l <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		goto a
	}
	w = f & 63
	n = k - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(j+n))))
	if uint32((c+32)&255) <= 20 {
		goto q
	}
	if base.B2i32(n <= 0)|base.B2i32(-65 < base.I32_extend8_s(c)) != 0 {
		goto a
	}
	C = k - 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	if 4 < uint32((D+16)&255) {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[101]))))
	E = D & 7
	if int32(uint32(Q)>>(uint(E)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	F = c<<12&258048 | E<<18
	o = F | (b<<6&4032 | w)
	G = 65534
	if base.B2i32(uint32(o) < 64976)|1|(base.B2i32(o&G != G)|base.B2i32(1114111 < uint32(F)))&base.B2i32(65008 <= uint32(o)) != 0 {
		p = o
		goto d
	}
	e = 1114111
c:
	if 65535 < e {
		goto o
	}
	goto n
e:
	e = 65533
	goto c
d:
	e = p
	goto c
r:
	p = 65533
	goto d
a:
	goto r
p:
	if uint32(b) <= 223 {
		goto s
	}
	if uint32(b) <= 239 {
		goto t
	}
	u = b & 7
	v = int32(uint32(f)>>4)&11 + 11519472
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if int32(uint32(N)>>(uint(u)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	e = f&63 | b<<6 - 12288
	goto c
t:
	t = 5
	u = int32(uint32(f)>>(uint(t)%32)) & t
	v = b&15 + 8957455
	goto u
q:
	if uint32(c) <= 239 {
		goto v
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[101]))))
	if int32(uint32(P)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto e
v:
	x = c & 15
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))))
	if int32(uint32(O)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	g = b<<6&4032 | x<<12 | w
	if base.B2i32(uint32(g) < 64976)|1 != 0 {
		p = g
		goto d
	}
	y = 65535
	z = 65534
	if g&z == z {
		goto w
	}
	A = g
x:
	if uint32(g) < 65008 {
		goto y
	}
	B = A
z:
	e = B
	goto c
w:
	A = y
	goto x
y:
	B = y
	goto z
}
func Fn16545(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, l, d, n, b, o, p, h, q, r, j, e, s, t, u, v int32
	var w, x, y, z, A, B, f int32
	var i, k int64
	_ = w
	g = 0
	l = m.G0
	d = l - 96
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < n {
		f = g
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn15493(m, 152)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(b))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q == 0 {
		goto d
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = k
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 11519572
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	w = Fn15607(m, d+24)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= 0 {
		goto g
	}
	m.StepsLeft = c - 1
	z = Fn16079(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn15508(m, z)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = g
b:
	m.G0 = d + 96
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	f = g
	goto b
d:
	f = b
	goto b
e:
	e = d + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = j
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	Fn16256(m, t, 0, 10392, e)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto f
g:
	f = b
	goto b
}
func Fn16836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var i, b, j, k, d, f, l, u, g, n, o, p, e, h, v, q int32
	var r, s, w, t, x int32
	i = l1
	b = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + b
	k = j - 1
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if f != 32 {
		goto d
	}
	l = d + 1
	if b == 0 {
		d = l
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if u == 32 {
		d = l
		goto a
	}
e:
	*(*uint8)(unsafe.Add(c, uint32(j))) = uint8(f)
	g = 1
	n = b | g
	o = l0 + n
	p = o - g
	e = d + g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if h != 32 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	if v == 32 {
		e = e + 1
		goto f
	}
h:
	if b == 126 {
		goto i
	}
	*(*uint8)(unsafe.Add(c, uint32(o))) = uint8(h)
	i = e + 1
	b = b + 2
	goto c
j:
	if q != 0 {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(s))))
	t = r - base.B2i32(w == 32)
l:
	x = 0
	*(*uint8)(unsafe.Add(c, uint32(t+l0))) = uint8(x)
	m.StepsLeft = a
	return 1
b:
	goto j
d:
	if f != 0 {
		goto e
	}
	q = base.B2i32(b == 0)
	r = b
	s = k
	goto b
g:
	if h != 0 {
		goto h
	}
	q = 0
	r = n
	s = p
	goto b
i:
	m.StepsLeft = a
	return 0
k:
	t = 0
	goto l
}
func Fn16890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, w, c, k, l, d, e, n, f, x, o, y, p, z, g, A int32
	var q, r, s, h, i, t, B, u, v int32
	j = 0
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(w)
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if c <= j {
		goto a
	}
	if 4 <= uint32(c) {
		goto b
	}
	r = j
c:
	s = r<<2 + 4
	h = l0 + s
	i = l1 + s
	t = c & 3
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	u = 4
	v = t - 1
	if v != 0 {
		h = h + u
		i = i + u
		t = v
		goto d
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	m.StepsLeft = b
	return
b:
	k = 2
	l = int32(uint32(c)>>(uint(k)%32)) & 8191
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l0 + d
	n = 4
	f = l1 + d
	x = *(*int32)(unsafe.Add(a, uint32(f+n)))
	*(*int32)(unsafe.Add(a, uint32(e+n))) = x
	o = 8
	y = *(*int32)(unsafe.Add(a, uint32(f+o)))
	*(*int32)(unsafe.Add(a, uint32(e+o))) = y
	p = 12
	z = *(*int32)(unsafe.Add(a, uint32(f+p)))
	*(*int32)(unsafe.Add(a, uint32(e+p))) = z
	g = 16
	A = *(*int32)(unsafe.Add(a, uint32(f+g)))
	*(*int32)(unsafe.Add(a, uint32(e+g))) = A
	q = d + g
	if l<<4 != q {
		d = q
		goto e
	}
	if c&3 == 0 {
		goto a
	}
	r = l << (uint(k) % 32)
	goto c
}
func Fn17110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, I, av, J, K, L, g, h, aw, y, N, ax, O, P, ay, z int32
	var A, az, B, Q, d, R, S, T, i, U, C, V, b, W, aA, D int32
	var E, aB, F, j, X, o, c, Y, aC, aD, Z, aE, aF, aG, p, q int32
	var aa, ab, e, t, ac, ad, ae, aH, af, aI, aJ, G, ag, ah, ai, aK int32
	var aj, aL, aM, u, k, aN, ak, aO, aP, aQ, r, s, al, am, f, v int32
	var an, ao, ap, aR, aq, aS, aT, H, ar, as, at, aU, au, aV, aW, w int32
	var l, n int32
	x = 0
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if I&1 != 0 {
		n = x
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = base.I32_extend16_s(I)
	if J < 0 {
		goto o
	}
	K = J >> 5
p:
	if K == 0 {
		n = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == g {
		n = x
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if y < 0 {
		goto q
	}
	N = y >> 5
r:
	if uint32(N) <= uint32(g) {
		C = 65535
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y&2 != 0 {
		goto s
	}
	O = ax
t:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+O))))
	if base.B2i32(P&64512 != 55296)|base.B2i32(L <= g+1) != 0 {
		C = P
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if z < 0 {
		goto u
	}
	A = z >> 5
v:
	if uint32(A) <= uint32(g) {
		i = 65535
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z&2 != 0 {
		goto w
	}
	B = az
x:
	Q = B + g<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if d&63488 != 55296 {
		i = d
		goto a
	}
	if d&1024 == 0 {
		goto y
	}
	if g <= 0 {
		i = d
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if T&64512 != 55296 {
		i = d
		goto a
	}
	i = d + T<<10 - 56613888
a:
	U = i
z:
	b = U
A:
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < W {
		goto B
	}
	E = D >> 5
C:
	if uint32(E) <= uint32(W) {
		o = 65535
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D&2 != 0 {
		goto D
	}
	F = aB
E:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	if j&63488 != 55296 {
		o = j
		goto e
	}
	if j&1024 == 0 {
		goto F
	}
	o = j
e:
	c = o
G:
	Y = base.B2i32(b == c)
	if b == c {
		n = Y
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aC&1 == 0 {
		n = Y
		goto b
	}
	if uint32(b) <= 55295 {
		goto H
	}
	if uint32(b) <= 65535 {
		goto I
	}
	if 1114111 < uint32(b) {
		p = 3596
		goto f
	}
	if 919551 < uint32(b) {
		p = 13368
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[103]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aF<<1)+uint32(_consts[104]))))
	p = b&31 + aG<<2
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[104]))))
	if q&8 == 0 {
		goto J
	}
	aa = int32(uint32(q)>>3) & 8190
	ab = int32(*(*int16)(unsafe.Add(a, uint32(aa)+uint32(_consts[105]))))
	if 0 <= ab {
		goto k
	}
	if b == 73 {
		k = 305
		goto c
	}
	if b != 304 {
		goto k
	}
	k = 105
c:
	if uint32(c) <= 55295 {
		goto K
	}
	if uint32(c) <= 65535 {
		goto L
	}
	if 1114111 < uint32(c) {
		r = 3596
		goto g
	}
	if 919551 < uint32(c) {
		r = 13368
		goto g
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[103]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aP<<1)+uint32(_consts[104]))))
	r = c&31 + aQ<<2
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[104]))))
	if s&8 == 0 {
		goto M
	}
	al = int32(uint32(s)>>3) & 8190
	am = int32(*(*int16)(unsafe.Add(a, uint32(al)+uint32(_consts[105]))))
	if 0 <= am {
		goto l
	}
	if c == 73 {
		l = 305
		goto d
	}
	if c != 304 {
		goto l
	}
	l = 105
d:
	n = base.B2i32(k == l)
b:
	return n
o:
	K = av
	goto p
j:
	if C&63488 == 55296 {
		goto N
	}
	V = C
O:
	b = V
	goto A
q:
	N = aw
	goto r
s:
	O = h + 6
	goto t
u:
	A = ay
	goto v
w:
	B = h + 6
	goto x
y:
	R = g + 1
	if R == A {
		i = d
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(B+R<<1))))
	if S&64512 != 56320 {
		i = d
		goto a
	}
	U = d<<10 + S - 56613888
	goto z
N:
	V = -1
	goto O
B:
	E = aA
	goto C
D:
	F = l1 + 6
	goto E
F:
	if 1 == E {
		o = j
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if X&64512 != 56320 {
		o = j
		goto e
	}
	c = j<<10 + X - 56613888
	goto G
h:
	k = u
	goto c
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[104]))))
	p = b&31 + aD<<2
	goto f
I:
	if uint32(b) < 56320 {
		goto P
	}
	Z = 0
Q:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+Z)+uint32(_consts[104]))))
	p = b&31 + aE<<2
	goto f
P:
	Z = 640
	goto Q
J:
	if q&2 == 0 {
		u = b
		goto h
	}
	k = b + base.I32_extend16_s(q)>>7
	goto c
k:
	e = ab & 65535
	if e&512 != 0 {
		u = b
		goto h
	}
	t = aa + 43646098
	if e&16 != 0 {
		goto R
	}
	ac = 0
S:
	if ac == 0 {
		goto T
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[106]))))
	ae = 0
	if e&256 == ae {
		goto U
	}
	af = t + ad<<2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	G = aI<<16 | aJ
V:
	if e&1024 != 0 {
		goto W
	}
	ag = G
X:
	k = b + ag
	goto c
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ah)%32))^int64(int32(-1)))&e)+uint32(_consts[106]))))
	if e&256 == 0 {
		goto Y
	}
	aj = t + ai<<2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	u = aL<<16 | aM
	goto h
Z:
	if e&1 == 0 {
		u = b
		goto h
	}
	ah = 0
	goto m
R:
	ac = q & 2
	goto S
T:
	if e&2 == 0 {
		goto Z
	}
	ah = 1
	goto m
U:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(t+ad<<1))))
	G = aH
	goto V
W:
	ag = ae - G
	goto X
Y:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(t+ai<<1))))
	k = aK
	goto c
i:
	l = w
	goto d
K:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[104]))))
	r = c&31 + aN<<2
	goto g
L:
	if uint32(c) < 56320 {
		goto aa
	}
	ak = 0
ab:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ak)+uint32(_consts[104]))))
	r = c&31 + aO<<2
	goto g
aa:
	ak = 640
	goto ab
M:
	if s&2 == 0 {
		w = c
		goto i
	}
	l = c + base.I32_extend16_s(s)>>7
	goto d
l:
	f = am & 65535
	if f&512 != 0 {
		w = c
		goto i
	}
	v = al + 43646098
	if f&16 != 0 {
		goto ac
	}
	an = 0
ad:
	if an == 0 {
		goto ae
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[106]))))
	ap = 0
	if f&256 == ap {
		goto af
	}
	aq = v + ao<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	H = aS<<16 | aT
ag:
	if f&1024 != 0 {
		goto ah
	}
	ar = H
ai:
	l = c + ar
	goto d
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(as)%32))^int64(int32(-1)))&f)+uint32(_consts[106]))))
	if f&256 == 0 {
		goto aj
	}
	au = v + at<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	w = aV<<16 | aW
	goto i
ak:
	if f&1 == 0 {
		w = c
		goto i
	}
	as = 0
	goto n
ac:
	an = s & 2
	goto ad
ae:
	if f&2 == 0 {
		goto ak
	}
	as = 1
	goto n
af:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(v+ao<<1))))
	H = aR
	goto ag
ah:
	ar = ap - H
	goto ai
aj:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(v+at<<1))))
	l = aU
	goto d
}
func Fn17143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, h, q, d, r, i, j, f, g, k, l, s, t, u, v int32
	var n, o, e, w int32
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	if p <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if c != h {
		goto f
	}
	if c <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15493(m, c<<5)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c < j {
		goto g
	}
	f = j
h:
	g = c << 1
	if f < g {
		goto i
	}
	k = g
j:
	l = k << 4
	if l != 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if s != 0 {
		goto m
	}
c:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	n = v
	o = d
n:
	e = o + n<<4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = w + 1
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = h
	o = q
	goto n
b:
	m.StepsLeft = b
	return
g:
	f = c
	goto h
i:
	k = f
	goto j
k:
	base.MemoryCopy(m, d, i, l)
	goto l
m:
	m.StepsLeft = b - 1
	Fn15495(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, k, U, u, g, h, v, V, l, i, n, w, x, y, d int32
	var W, z, X, o, p, A, B, q, C, r, D, E, F, G, H, e int32
	var I, c, J, K, Y, L, Z, N, s, aa, t, O, P, ab, Q, ac int32
	var ad, R, ae, S, j int32
	f = 0
	T = m.G0
	k = T - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < f {
		goto e
	}
	g = u >> 5
f:
	h = 5
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		e = 255
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_extend16_s(v)
	if l < 0 {
		goto g
	}
	i = l >> 5
h:
	if f < i {
		goto i
	}
	n = i
j:
	w = i - n
	if g < w {
		goto k
	}
	x = w
l:
	y = 0
	if y <= g {
		goto m
	}
	d = y
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = 43716034
	X = base.B2i32(d < h)
	o = base.B2i32(h < d) - X
	if d < h {
		goto o
	}
	p = h
p:
	if p <= 0 {
		e = o
		goto a
	}
	if l&2 != 0 {
		goto q
	}
	A = W
r:
	B = n<<1 + A
	if B == z {
		e = o
		goto a
	}
	q = B
	C = p + 1
	r = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if D == E {
		goto t
	}
	e = int32(uint32(D-E)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 43716034
	if base.I32_extend8_s(e) == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		j = f
		goto b
	}
	c = I
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if J&1 != 0 {
		goto v
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if L&1 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.I32_extend16_s(J)
	if N < 0 {
		goto w
	}
	s = N >> 5
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(L)
	if t < 0 {
		goto y
	}
	O = t >> 5
z:
	if s != O {
		goto c
	}
	P = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto A
	}
	Q = ab
B:
	ac = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if ad&2 != 0 {
		goto C
	}
	R = ac
D:
	m.StepsLeft = b - 1
	ae = Fn23700(m, R, Q, s<<1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto d
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if S != 0 {
		c = S
		goto u
	}
	j = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	g = U
	goto f
g:
	i = V
	goto h
i:
	n = f
	goto j
k:
	x = g
	goto l
m:
	d = x
	goto n
o:
	p = d
	goto p
q:
	A = l1 + 6
	goto r
t:
	F = 2
	G = 1
	H = C - G
	if G < H {
		q = q + F
		C = H
		r = r + F
		goto s
	}
	e = o
	goto a
d:
	j = 1
	goto b
v:
	K = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&K != 0 {
		j = K
		goto b
	}
	goto c
w:
	s = Z
	goto x
y:
	O = aa
	goto z
A:
	Q = l1 + 6
	goto B
C:
	R = c + 10
	goto D
}
func Fn17249(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, c, l, f, e, n, g, h, o, i, p, q, r, s, j int32
	var t, u, v, w, x, y, z, A int32
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	c = Fn15493(m, 88)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 0 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	e = c + 60
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b - 1
	Fn16907(m, c, l1, d+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b - 1
	Fn16908(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p != 1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if int32(uint32(s)>>7) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15495(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17250(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, f, e, l, g, n, h, o, p, q, r, i, s int32
	var t, u, v, w, x, y, z int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	c = Fn15493(m, 88)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 0 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	e = c + 60
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b - 1
	Fn16907(m, c, l1, d+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.StepsLeft = b - 1
	Fn16908(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if p != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if int32(uint32(r)>>7) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn15495(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15495(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, i, q, r, s, d, g, j, c, e, t, u, v, w, k int32
	var f, x, y, l, n, o, z int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p+l1<<3)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = s + l3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g < d {
		goto c
	}
	l = g
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if l3 == 0 {
		goto a
	}
	o = i >> 31
	base.MemoryCopy(m, n+(l-d), r+(i^o-o)+l2+1, l3)
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return z
c:
	j = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = j << 1
	if c <= d {
		j = c
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn15493(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn15495(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		l = c
		n = e
		goto d
	}
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn15495(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return w
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, e+(c-f), k+(x-f), f)
	goto h
}
func Fn17307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, i, d, j, y, k, l, n, z, f, A, e, B, o, C int32
	var D, E, F, p, G, H, q, r, g, s, t, I, u, J, K, h int32
	var v, L, N, O, P, Q, w int32
	var R int64
	_ = P
	x = m.G0
	c = x - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	w = i
e:
	m.G0 = c + 160
	m.StepsLeft = b
	return w
d:
	d = c + 12
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	k = -1
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if l < 0 {
		f = k
		goto b
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if n < 0 {
		f = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[107])))
	f = z + n
b:
	A = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	e = A
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
i:
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	o = c + 20
	m.StepsLeft = b - 1
	Fn17308(m, o, c, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17309(m, c+52, o, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	m.StepsLeft = b - 1
	Fn17310(m, l1+4, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = c + 104
	m.StepsLeft = b - 1
	Fn15553(m, l1+52, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 < q {
		goto j
	}
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if L != 0 {
		goto l
	}
c:
	m.StepsLeft = b - 1
	P = Fn15880(m, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = l1
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(j+52)))
	e = y
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	r = 0
	g = r
	s = q
	t = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(I+g)))
	if u != 0 {
		goto n
	}
	h = s
o:
	v = t + 1
	if v < h {
		g = g + 4
		s = h
		t = v
		goto m
	}
	goto k
n:
	m.StepsLeft = b - 1
	Fn15508(m, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = K
	goto o
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn15495(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, g, p, q, r, s, t, u, v, w, x, y, h, z, i int32
	var j, k, l, d, A, e, B, C, D, E, f, n, F, G, H int32
	var I float64
	_ = x
	o = m.G0
	c = o - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, g, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < s {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16959(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn16941(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17344(m, c, u, I, l2+96, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn16996(m, l2+336, l0+4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if h <= 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if 0 < i {
		goto e
	}
f:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15495(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn17350(m, c, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	j = 0
	k = i
	l = j
	d = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = *(*int32)(unsafe.Add(b, uint32(A+d)))
	if e != 0 {
		goto h
	}
	f = k
i:
	n = l + 1
	if n < f {
		k = f
		l = n
		d = d + 4
		goto g
	}
	goto f
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+4))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	f = E
	goto i
}
func Fn17382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, i, q, r, s, e, t, f, j, g, c, k, l, u, v int32
	var w, n, o, h int32
	_, _ = q, u
	p = m.G0
	d = p - 16
	m.G0 = d
	if l4 <= 0 {
		goto a
	}
	i = l4 << 2
	if i == 0 {
		goto a
	}
	base.MemoryFill(m, l3, int32(255), i)
a:
	if l2 == 0 {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	e = Fn15592(m, l0, l2+(s^-1), 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l2 < 2 {
		goto c
	}
	f = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	g = f + j
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l1+f<<(uint(j)%32)))))
	if 257 <= uint32(c) {
		goto f
	}
	if c < l4 {
		goto g
	}
h:
	h = g
i:
	if h < l2 {
		f = h
		goto e
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	q = Fn15592(m, l0, -1, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
f:
	k = l1 + g<<1
	l = c - 256
	m.StepsLeft = a - 1
	u = Fn15588(m, e, k, 0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = k
	h = l + g
	goto i
g:
	w = *(*int32)(unsafe.Add(b, uint32(e)+8))
	n = int32(*(*int16)(unsafe.Add(b, uint32(e)+4)))
	if n < 0 {
		goto j
	}
	o = n >> 5
k:
	*(*int32)(unsafe.Add(b, uint32(l3+c<<2))) = o
	goto h
j:
	o = w
	goto k
}
func Fn17587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, h, i, e, j, k, l, f, n, g, o, p, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto c
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if o != 107 {
		goto a
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = 1
a:
	return
c:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l1 != 1 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if k != 107 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(n)
	return
f:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if h != 107 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(j)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1126769691
	q = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(q)
	goto e
}
func Fn17795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, e, c, A, i, B, f, n, o, C, D, E, j, F int32
	var g, p, q, G, r, H, s, t, I, u, k, J, l, v, K, w int32
	var L, N, x, O, h, P, Q, R, S int32
	_, _ = P, R
	y = m.G0
	d = y - 144
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	e = d + 76
	c = d + 12
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn15534(m, i)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if f <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	o = n | -32
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = D
	E = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	j = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if j == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn15534(m, j)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	q = p | -32
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if r&1 != 0 {
		goto k
	}
	s = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t&1 != 0 {
		h = s
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = base.I32_extend16_s(r)
	if u < 0 {
		goto l
	}
	k = u >> 5
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = base.I32_extend16_s(t)
	if l < 0 {
		goto n
	}
	v = l >> 5
o:
	if k != v {
		h = s
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto p
	}
	w = K
q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if N&2 != 0 {
		goto r
	}
	x = L
s:
	m.StepsLeft = b - 1
	O = Fn23700(m, x, w, k<<1)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(base.B2i32(O == 0) != 0)
a:
	m.StepsLeft = b - 1
	P = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return h
c:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(B)
	goto f
d:
	o = n&31 | f<<5
	goto e
g:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	goto j
h:
	q = p&31 | g<<5
	goto i
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = H & 1
	goto a
l:
	k = I
	goto m
n:
	v = J
	goto o
p:
	w = d + 18
	goto q
r:
	x = d + 82
	goto s
b:
	m.StepsLeft = b
	return 0
}
func Fn17815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q int64
	var c, r, s, d, t, u, v, e, w, x, f, y, z, g, A, B int32
	var h, C, D, i, E, F, j, G, H, k, I, J, l, K, L, n int32
	var N, O, o, P, Q, p, R int32
	_, _, _, _, _, _, _, _, _, _, _, _ = r, t, w, y, A, C, E, G, I, K, N, P
	q = *(*int64)(unsafe.Add(b, uint32(l1)+4))
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = q
	c = 12
	m.StepsLeft = a - 1
	r = Fn15615(m, l0+c, l1+c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 76
	m.StepsLeft = a - 1
	t = Fn15615(m, l0+d, l1+d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(b, uint32(l0)+140)) = uint8(v)
	e = 144
	m.StepsLeft = a - 1
	w = Fn15615(m, l0+e, l1+e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 208
	m.StepsLeft = a - 1
	y = Fn15615(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 272
	m.StepsLeft = a - 1
	A = Fn15615(m, l0+g, l1+g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 336
	m.StepsLeft = a - 1
	C = Fn15615(m, l0+h, l1+h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 400
	m.StepsLeft = a - 1
	E = Fn15615(m, l0+i, l1+i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 464
	m.StepsLeft = a - 1
	G = Fn15615(m, l0+j, l1+j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 528
	m.StepsLeft = a - 1
	I = Fn15615(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 592
	m.StepsLeft = a - 1
	K = Fn15615(m, l0+l, l1+l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 656
	m.StepsLeft = a - 1
	N = Fn15615(m, l0+n, l1+n)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 720
	m.StepsLeft = a - 1
	P = Fn15615(m, l0+o, l1+o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 784
	m.StepsLeft = a - 1
	Fn15553(m, l0+p, l1+p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn17924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, k, g, l, n, o, e, p, q, r, s, t, i, u int32
	var h, v, w, x, y, z, A, d, B, C int32
	_ = B
	j = m.G0
	c = j - 128
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn16970(m, c+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+80))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, f, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == p {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+144))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, l0, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < t {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn15493(m, 112)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	h = Fn17020(m, i, f, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
b:
	m.StepsLeft = b - 1
	B = Fn16977(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 128
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	d = e
	goto b
d:
	d = h
	goto b
}
func Fn17964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, f, o, p, q, r, g, s, t, u, h, v, w, d int32
	var x, y, z, A, i, j, B, k, l, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _, _, _, _, _ = s, v, z, C, I, K
	n = m.G0
	c = n - 80
	m.G0 = c
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(f)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(q)
	g = c + 12
	m.StepsLeft = b - 1
	s = Fn15588(m, l1, g, 0, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = c + 12
	j = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if k < j {
		goto f
	}
	l = k >> 5
g:
	m.StepsLeft = b - 1
	C = Fn15645(m, l1, i, j, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+52))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(G)
	m.StepsLeft = b - 1
	I = Fn15588(m, l1, c+78, 0, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn15607(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
c:
	f = 2
	goto d
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn15589(m, g, h+4, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	l = B
	goto g
}
func Fn18021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, d, c, s, f, t, j, k, g, h, l, n, u, v int32
	var w, x, y, i, o, z, e int32
	p = l3
	q = l4
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s <= d {
		goto f
	}
	i = d
	o = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	e = z + i<<4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	goto e
f:
	if d <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, d<<5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d < k {
		goto h
	}
	g = k
i:
	h = d << 1
	if g < h {
		goto j
	}
	l = h
k:
	n = l << 4
	if n != 0 {
		goto l
	}
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 0 {
		goto n
	}
c:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = y
	o = x
	goto g
b:
	m.StepsLeft = b
	return
h:
	g = d
	goto i
j:
	l = g
	goto k
l:
	base.MemoryCopy(m, f, j, n)
	goto m
n:
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn18137(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, Y, j, Z, b, u, aa, k, v, h, e, ab, l, w, ac, x int32
	var y, ad, ae, z, n, c, f, af, o, A, ag, B, C, ah, ai, D int32
	var p, E, d, F, g, aj, G, H, ak, I, i, J, K, q, L, N int32
	var O, P, r, Q, R, S, T, U, V, W, s int32
	var X int64
	t = 0
	Y = m.G0
	j = Y - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < Z {
		s = t
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = 0
	if l3|base.B2i32(l4 == k) != 0 {
		goto f
	}
	v = k
g:
	if v == 0 {
		goto h
	}
i:
	if base.B2i32(l1 <= l2)&base.B2i32(0 <= l1) == 0 {
		goto j
	}
	if u < 0 {
		goto k
	}
	h = u >> 5
l:
	X = base.I64_extend_i32_s(h)
	if l1 < X {
		goto m
	}
	c = h
n:
	if l2 < X {
		goto o
	}
	E = h
p:
	d = E - c
	F = 0
	if base.B2i32(l3 == F)|base.B2i32(l4 <= F) != 0 {
		goto q
	}
	if d < l4 {
		goto r
	}
	g = l4
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G&2 != 0 {
		goto t
	}
	H = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto v
	}
	i = I >> 5
w:
	if c < i {
		goto x
	}
	J = i
y:
	K = 0
	if K <= c {
		goto z
	}
	q = K
A:
	L = H + q<<1
	if l3 == L {
		goto a
	}
	N = i - q
	if g < N {
		goto B
	}
	O = N
C:
	P = 0
	if P <= g {
		goto D
	}
	r = P
E:
	if r <= 0 {
		goto a
	}
	Q = r << 1
	if Q == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, L, Q)
a:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	R = g + c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	S = 0
	if base.B2i32(l5 == S)|base.B2i32(d < S) != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < T {
		goto b
	}
	if d < l4 {
		goto G
	}
	if l4 == d {
		goto H
	}
	V = 15
I:
	W = V
J:
	*(*int32)(unsafe.Add(a, uint32(l5))) = W
b:
	s = d
c:
	m.G0 = j + 16
	return s
f:
	v = base.B2i32(k <= l4)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	s = 0
	goto c
k:
	h = aa
	goto l
m:
	e = base.I32_wrap_i64(l1)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < 0 {
		goto K
	}
	w = l >> 5
L:
	if uint32(e) < uint32(w) {
		goto M
	}
	z = 0
N:
	n = z
d:
	c = n
	goto n
K:
	w = ab
	goto L
M:
	if e <= 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&2 != 0 {
		goto P
	}
	x = ac
Q:
	y = e<<1 + x
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ad&-1024 != 56320 {
		goto R
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	z = e - base.B2i32(ae&64512 == 55296)
	goto N
O:
	n = e
	goto d
P:
	x = b + 6
	goto Q
R:
	n = e
	goto d
o:
	f = base.I32_wrap_i64(l2)
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto S
	}
	A = o >> 5
T:
	if uint32(f) < uint32(A) {
		goto U
	}
	D = 0
V:
	p = D
e:
	E = p
	goto p
S:
	A = af
	goto T
U:
	if f <= 0 {
		goto W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o&2 != 0 {
		goto X
	}
	B = ag
Y:
	C = f<<1 + B
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ah&-1024 != 56320 {
		goto Z
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	D = f - base.B2i32(ai&64512 == 55296)
	goto V
W:
	p = f
	goto e
X:
	B = b + 6
	goto Y
Z:
	p = f
	goto e
q:
	R = c
	goto F
r:
	g = d
	goto s
t:
	H = b + 6
	goto u
v:
	i = ak
	goto w
x:
	J = c
	goto y
z:
	q = J
	goto A
B:
	O = g
	goto C
D:
	r = O
	goto E
G:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))) = uint16(U)
	if T == -124 {
		W = U
		goto J
	}
	goto b
H:
	V = -124
	goto I
}
func Fn18159(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var n, d, b, o, p, e, q, r, f, g, s, t, u, v, w, i int32
	var z, h, j, x, y, k, A, l int32
	_ = z
	n = 0
	d = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = d + b<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 < p {
		l = n
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		q = d + e<<2
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if r < l1 {
			l = n
		} else {
			if l1 == p {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
				k = o
			} else {
				if l1 != r {
					if b != e {
						f = b
						g = e
						for {
							c--
							if c < 0 {
								c = base.StepsOut(m, c)
							}
							if g < f {
								s = 128
							} else {
								s = 0
							}
							t = 2
							u = base.I32_div_s(f+g+s, t)
							v = 127
							w = u & v
							i = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(t)%32))))
							z = base.B2i32(l1 < i)
							if l1 < i {
								h = f
							} else {
								h = (u + 1) & v
							}
							if l1 < i {
								j = w
							} else {
								j = g
							}
							if h != j {
								f = h
								g = j
								continue
							}
							break
							break
						}
						x = h
					} else {
						x = b
					}
					y = (x - 1) & 127
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
					k = d + y<<2
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
					k = q
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
			l = 1
		}
	}
	m.StepsLeft = c
	return l
}
func Fn18161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, e, n, o, p, f, q, r, s, g, t, u, v int32
	var h, j, w int32
	var i int64
	_, _, _ = o, r, u
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(l)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+103)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	m.StepsLeft = b - 1
	f = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f
	m.StepsLeft = b - 1
	g = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	h = l1 - 7
	j = 0
	if base.B2i32(8 < uint32(h))|base.B2i32(int32(base.Ui32(int32(263))>>(uint(h)%32))&1 == j) == j {
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	o = Fn15743(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	r = Fn15743(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	u = Fn15743(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	goto i
}
func Fn18454(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, c, s, g, t, e, h, i, u, v, f, w, j int32
	var x, k, l, y, z, A, B, n, C, D, o, E, F, G, H, I int32
	var J, K int32
	_, _, _ = y, A, J
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 43755832
	c = d + 80
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn15534(m, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = h | -32
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	m.StepsLeft = b - 1
	f = Fn15601(m, d+12, v+900)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < j {
		goto h
	}
	l = k >> 5
i:
	m.StepsLeft = b - 1
	y = Fn15645(m, c, f, j, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn15493(m, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn18046(m, n, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn18049(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	J = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = d + 144
	m.StepsLeft = b
	return
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto g
e:
	i = h&31 | e<<5
	goto f
a:
	m.StepsLeft = b
	return
h:
	l = x
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = o
	goto b
}
func Fn18455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, c, s, g, t, e, h, i, u, v, f, w, j int32
	var x, k, l, y, z, A, B, n, C, D, o, E, F, G, H, I int32
	var J, K int32
	_, _, _ = y, A, J
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 43755844
	c = d + 80
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn15534(m, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = h | -32
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	m.StepsLeft = b - 1
	f = Fn15601(m, d+12, v+964)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < j {
		goto h
	}
	l = k >> 5
i:
	m.StepsLeft = b - 1
	y = Fn15645(m, c, f, j, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn15493(m, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn18046(m, n, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn18049(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	J = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = d + 144
	m.StepsLeft = b
	return
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto g
e:
	i = h&31 | e<<5
	goto f
a:
	m.StepsLeft = b
	return
h:
	l = x
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	goto b
}
func Fn18697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ac, f, ad, q, c, r, ae, af, ag, ah, ai, k, aj, ak, s int32
	var al, z, am, an, ao, A, t, u, ap, aq, ar, B, C, D, E, as int32
	var F, d, at, au, G, e, l, av, v, w, H, I, aw, ax, J, K int32
	var ay, az, L, h, N, O, n, aA, P, x, y, Q, aB, i, R, g int32
	var S, aC, aD, aE, T, U, V, aF, W, aG, aH, aI, o int32
	var X, Y, Z, aJ, aK, aL, aM, aN, aO, j, aa int64
	var ab float64
	p = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l8)))
	if p < ad {
		o = p
		goto b
	}
	q = 0
	if base.B2i32(base.B2i32(1 < uint32(l1))|base.B2i32(11 < uint32(l3))|(base.B2i32(uint32(l7-32) < 4294967292)|base.B2i32(l4 <= q))|(base.B2i32(uint32((l5-8)&255) < 249)|base.B2i32(86399999 < uint32(l6))) == q)&base.B2i32(l4 <= l7) == q {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	c = 0 - l2
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if r == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c < ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, r, l1, c, l3, l4, l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	o = ah
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return o
f:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	o = p
	goto b
g:
	c = l2
	goto h
c:
	k = c - 1
	X = base.I64_extend_i32_s(k) * 365
	if 0 < c {
		goto j
	}
	s = 0 - c
	al = base.I32_div_u_s(s, int32(400))
	z = -1
	am = base.I32_div_u_s(s, int32(100))
	Y = base.I64_extend_i32_s(1721422-int32(uint32(s)>>2)) + base.I64_extend_i32_s(al^z) + X
	Z = base.I64_extend_i32_s(am ^ z)
k:
	if c&3 != 0 {
		t = 0
		goto d
	}
	an = base.I32_rem_s(c, int32(100))
	if an != 0 {
		t = 12
		goto d
	}
	ao = base.I32_rem_s(c, int32(400))
	if ao != 0 {
		goto l
	}
	A = 12
m:
	t = A
d:
	aJ = int64(*(*int16)(unsafe.Add(a, uint32(l3<<1+t<<1)+uint32(_consts[110]))))
	u = f + 12
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	B = base.I32_extend16_s(ap + (aq + ar))
	if 0 < B {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aF * 1000
	W = V + 4
o:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aG * 1000
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = aH + aI
	goto b
i:
	m.StepsLeft = b
	return 0
j:
	aj = base.I32_div_u_s(k, int32(400))
	ak = base.I32_div_u_s(k, int32(100))
	Y = base.I64_extend_i32_u(aj) + (X + base.I64_extend_i32_u(int32(uint32(k)>>2)+1721423))
	Z = base.I64_extend_i32_u(ak)
	goto k
l:
	A = 0
	goto m
n:
	ab = base.F64_floor(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_u(l6)+(aJ+(base.I64_extend_i32_s(l4)+Y-Z)-2440586)*86400000), float64(1000)))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	E = D - 2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = B & 65535
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	e = F
	l = as + F<<3 - 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= 0 {
		goto q
	}
	v = e - 1
	if e <= C {
		goto r
	}
	w = base.I32_extend16_s(v - C)
	if w < G {
		goto s
	}
	H = au + base.I32_extend16_s(w-G)<<3
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(H+4))))
	j = aN<<32 | aO
e:
	I = 0
	if 0|base.B2i32(base.F64_ge(ab, base.F64_convert_i64_s(j-86400)) == I) == I {
		goto t
	}
	aa = j
u:
	if base.F64_ge(ab, base.F64_convert_i64_s(aa)) == 0 {
		e = v
		l = l - 8
		goto p
	}
	S = D + v&65535
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aD = *(*int32)(unsafe.Add(a, uint32(d+aC<<3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD * 1000
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = 1
	U = aE<<(uint(T)%32) | T
v:
	W = d + U<<2
	goto o
q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av * 1000
	U = 1
	goto v
r:
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l+4))))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	j = aK | aL<<32
	goto e
s:
	aM = int64(*(*int32)(unsafe.Add(a, uint32(at+w<<2))))
	j = aM
	goto e
t:
	if e == 1 {
		goto w
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	K = d + J<<3
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 1
	h = ay + az
	N = J<<(uint(L)%32) | L
x:
	O = *(*int32)(unsafe.Add(a, uint32(d+N<<2)))
	n = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+E+1))))
	P = d + aA<<3
	x = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = base.B2i32(O == n) & base.B2i32(x != n)
	Q = base.B2i32(x == n) & base.B2i32(O != n)
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	i = x + aB
	if h <= i {
		goto y
	}
	if Q&1 != 0 {
		goto z
	}
	if y&0 != 0 {
		goto A
	}
	if y != 0 {
		goto B
	}
	R = i
C:
	g = R
a:
	aa = j + base.I64_extend_i32_s(g)
	goto u
w:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	h = aw + ax
	N = 1
	goto x
y:
	if 0&Q != 0 {
		g = h
		goto a
	}
	if 1&y != 0 {
		g = h
		goto a
	}
	g = i
	goto a
z:
	g = i
	goto a
A:
	g = i
	goto a
B:
	R = h
	goto C
}
func Fn18729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, v, w, l, x, g, n, y, h, i, o, c, z, p, q int32
	var r, d, e, s, t, A, B, C, j, k int32
	m.StepsLeft = a - 1
	f = Fn15639(m, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < v {
		j = 43764060
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = Fn15723(m, w, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		j = l
		goto b
	}
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(f+g))))
	if y != 0 {
		g = n
		goto d
	}
	h = (n - 2) >> 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if h < 2000-o {
		goto e
	}
	if 2000 <= h {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn15493(m, 4008)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	p = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	q = c
	r = p
h:
	d = q + r<<1 + 8
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(f+e))))
	*(*uint16)(unsafe.Add(b, uint32(d+e))) = uint16(s)
	if s != 0 {
		e = e + 2
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(t)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = h + A + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn15725(m, B, d, d, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = d
b:
	k = j
c:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
e:
	q = i
	r = o
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 5
	k = 43764060
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	k = 43764060
	goto c
}
func Fn18806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, o, f, p, g, q, h, r, d, s, t int32
	var u, v, w, x, y, z, i, A int32
	_, _ = n, x
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn15493(m, 76)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn15753(m, i, c, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	h = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn15746(m, h, 11995, 0, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t <= 0 {
		i = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11519572
	e = c + 4
	m.StepsLeft = b - 1
	n = Fn15589(m, e, l3, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	i = g
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
}
func Fn18981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, p, q, r, g, s, t, h, u, v, w, x, y, z int32
	var d, i, j, A, e, k, l, n, B, c int32
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < p {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if q <= r {
		goto c
	}
	g = 1
d:
	if g != 19 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if s <= t {
		goto e
	}
	h = 0
f:
	if h != 19 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if u <= 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = v
a:
	m.G0 = b + 16
	return c
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if z <= 0 {
		goto h
	}
	d = y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if x <= 0 {
		goto j
	}
	i = w
k:
	switch i {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto a
c:
	g = 19
	goto d
e:
	h = 19
	goto f
g:
	c = 1970
	goto a
h:
	d = 1
	goto i
l:
	e = 0
	k = 1912
	l = e - d
	n = k + l
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	if base.B2i32(l < e)^base.B2i32(n < k) != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = B
	goto a
m:
	j = d + 1911
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if 0^base.B2i32(j < d) != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = A
	goto a
j:
	i = 1
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = e
	goto a
}
func Fn19159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, j, w, e, x, y, z, f, g, k, A int32
	var h, l, n, B, d, o, i, p, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+224))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return
	}
	j = 12
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	m.StepsLeft = b - 1
	x = Fn15573(m, l1, 0-u, e+j)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		z = Fn18618(m, y, 1461, e+8)
		a = m.M
		b = m.StepsLeft
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		g = 365
		k = base.I32_div_s(f, g)
		A = base.I32_div_s(f, int32(-1460))
		*(*int32)(unsafe.Add(a, uint32(c+j))) = k + z<<2 + A
		if f == 1460 {
			h = g
		} else {
			h = f - k*g
		}
		l = 30
		n = base.I32_div_s(base.I32_extend16_s(h), l)
		*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_extend16_s(n)
		*(*int32)(unsafe.Add(a, uint32(c+4))) = base.I32_extend16_s(h - n*l + 1)
	}
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= 0 {
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+132)) = 4294967297
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
		p = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d
		q = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 5500
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q + i*30
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = d
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn19334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, p, q, r, s, e, h, i, t, j, u, v, k, l int32
	var n, f, w, x, y, z, d int32
	var A int64
	_, _ = q, u
	g = 0
	o = m.G0
	c = o - 352
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(g)
	m.StepsLeft = b - 1
	q = Fn15562(m, l1, 43784248, -1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = e
	h = c + 80
	i = 43784289
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = c + 348
	m.StepsLeft = b - 1
	u = Fn15859(m, h, 258, e, i, i, t, e, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+337)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if l <= k {
		goto c
	}
	d = l
d:
	if base.B2i32(d == 2)|base.B2i32(d <= 0) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
b:
	m.G0 = c + 352
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 43784289
	A = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	f = c + 24
	m.StepsLeft = b - 1
	Fn15981(m, f, h, c+n, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15553(m, l1, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+348))
	d = z
	goto d
}
func Fn19340(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var p, d, e, q, j, b, f, k, r, g, s, h, l, t, n, u int32
	var o, i int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if 0 < e {
		goto d
	}
e:
	i = 1
a:
	m.StepsLeft = c
	return i
b:
	e = p
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto f
	}
	j = q
g:
	b = l0 + 20
	f = j
	k = e
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch r - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto i
	default:
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(b-8)))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b-12))))
	if h < g {
		goto j
	}
	l = h >> 5
k:
	if l == 0 {
		i = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2 != 0 {
		goto l
	}
	n = t
m:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if u != 46 {
		i = g
		goto a
	}
i:
	o = k - 1
	if o != 0 {
		b = b - -64
		f = f + 2
		k = o
		goto h
	}
	goto e
f:
	j = l1 + 6
	goto g
j:
	l = s
	goto k
l:
	n = b - 10
	goto m
}
func Fn19357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, g, s, t, u, v, w, x, y, z, A, j, B, C, D int32
	var E, F, G, H, I, k, c, e, h, J, l, n, K, L, N, O int32
	var f, i, o, P, p, q, Q, R, S, T, U, V int32
	_, _, _ = C, S, U
	r = m.G0
	d = r - 144
	m.G0 = d
	m.StepsLeft = b - 1
	g = Fn15599(m, d+72, l1, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	w = Fn15723(m, v, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	U = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.G0 = d + 144
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	j = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn15728(m, A, j, 1, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+140, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = H
	k = 8
	c = d + k
	e = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	h = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if h == 0 {
		goto i
	}
	l = -1
	n = base.B2i32(e == l)
	if n&0|base.B2i32(e < l) != 0 {
		goto b
	}
	if n|0 != 0 {
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<1))))
	if K != 0 {
		goto b
	}
	f = e
	i = 8
c:
	if f <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = i | -32
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
d:
	P = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if p&1 != 0 {
		goto m
	}
	q = p & 30
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(q)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn19333(m, Q, c, g, 1, l0+8, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn15601(m, j, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	goto d
j:
	if e != -1 {
		f = e
		i = 8
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn15534(m, h)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = N
	i = O
	goto c
b:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
k:
	o = i&31 | f<<5
	goto l
m:
	q = 2
	goto n
}
func Fn19470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, s, a, h, t, i, u, v, j, w, k, x, l, f, y, g int32
	var n, o, z, p, A, B, q, C, e, D, E, F, G, r int32
	_, _ = D, F
	d = 0
	s = m.G0
	a = s - 144
	m.G0 = a
	m.StepsLeft = b - 1
	h = Fn15498(m, l1, 43709508, 43788628, d)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	r = d
d:
	m.G0 = a + 144
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(c, uint32(a)+140)) = 0
	i = a + 140
	m.StepsLeft = b - 1
	Fn18532(m, a+76, l0+320, i)
	c = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18532(m, a+12, h+320, i)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(a)+80)))
	if j&1 != 0 {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(a)+16)))
	if k&1 != 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(c, uint32(a)+84))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto f
	}
	f = l >> 5
g:
	y = *(*int32)(unsafe.Add(c, uint32(a)+20))
	g = base.I32_extend16_s(k)
	if g < 0 {
		goto h
	}
	n = g >> 5
i:
	if f != n {
		e = d
		goto b
	}
	o = a + 76
	z = *(*int32)(unsafe.Add(c, uint32(a)+28))
	if g&2 != 0 {
		goto j
	}
	p = z
k:
	A = *(*int32)(unsafe.Add(c, uint32(o)+16))
	B = int32(*(*uint16)(unsafe.Add(c, uint32(o)+4)))
	if B&2 != 0 {
		goto l
	}
	q = A
m:
	m.StepsLeft = b - 1
	C = Fn23700(m, q, p, f<<1)
	c = m.M
	b = m.StepsLeft
	e = base.B2i32(base.B2i32(C == 0) != 0)
b:
	m.StepsLeft = b - 1
	D = Fn15607(m, a+12)
	c = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn15607(m, a+76)
	c = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = e
	goto d
e:
	w = int32(*(*uint8)(unsafe.Add(c, uint32(a)+16)))
	e = w & 1
	goto b
f:
	f = x
	goto g
h:
	n = y
	goto i
j:
	p = a + 18
	goto k
l:
	q = a + 82
	goto m
}
func Fn19608(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, n, o, p, q, h, r, s, t, d, i, u, e, j int32
	var v, f, w, x, y, z, A, B, C, k int32
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	r = Fn729(m, o, h, 8849953, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	i = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	f = d - 12
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[113])) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < B {
		goto f
	}
	if y != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8553925, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16618(m, i, 8735258)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	k = 3
	goto h
}
func Fn19631(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, n, o, p, g, q, r, s, d, h, t, i, j int32
	var u, e, v, w, x, y int32
	var z float64
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	m.StepsLeft = b - 1
	Fn16610(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	if o == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	q = Fn729(m, n, g, 8786140, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	h = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if i == 0 {
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = d - 12
	m.StepsLeft = b - 1
	Fn19264(m, i, z, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[113])) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8553925, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16618(m, h, 8735233)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn19633(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, p, q, r, s, g, t, u, v, h, w, i, j, x int32
	var d, y, k, l, z, A, e, n int32
	f = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn16610(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if r == 8 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = b - 1
	t = Fn729(m, q, g, 8621603, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn16610(m, h-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = *(*int32)(unsafe.Add(a, uint32(i)+640))
	k = base.B2i32(d < y)
	l = d & 3
	if k|l != 0 {
		e = k & base.B2i32(l == 0)
		goto c
	}
	z = base.I32_rem_s(d, int32(100))
	if z != 0 {
		e = 1
		goto c
	}
	A = base.I32_rem_s(d, int32(400))
	e = base.B2i32(A == 0)
c:
	if e != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = l0 + 16
	goto e
f:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8553925, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	n = 3
	goto h
}
func Fn19682(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, q, g, r, s, t, h, i, u, d, j int32
	var v, w, x, e, y, z, A, k, B, C, D int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	Fn16610(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	r = Fn729(m, o, g, 8849953, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	i = h - 32
	m.StepsLeft = b - 1
	Fn16610(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h-24)))
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	m.StepsLeft = b - 1
	e = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn19634(m, l1, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8538491, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
g:
	m.StepsLeft = b - 1
	Fn16617(m, i, 7, 8553681)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn19746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, e, c, s, t, u, h, n, v, f, w, x, y, i, z int32
	var d, A, B, o, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, p, Q, j, q, R, S, T int32
	var k, l int64
	_, _, _, _, _ = s, F, K, N, S
	g = 0
	r = m.G0
	e = r - 160
	m.G0 = e
	c = e + 8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(c))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 60
	m.StepsLeft = b - 1
	s = Fn16108(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u <= 0 {
		goto c
	}
	h = g
	n = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = *(*int32)(unsafe.Add(a, uint32(v+h)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z != 43451620 {
		goto f
	}
	m.StepsLeft = b - 1
	K = Fn16115(m, c, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	N = Fn16103(m, l1, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P != 1 {
		j = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if p == 0 {
		j = 1
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = base.B2i32(Q == 0)
d:
	if j == 0 {
		goto c
	}
	q = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if q < R {
		h = h + 4
		n = q
		goto e
	}
c:
	m.StepsLeft = b - 1
	S = Fn16079(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.G0 = e + 160
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	d = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(d))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	o = *(*int32)(unsafe.Add(a, uint32(f)+68))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, o+4, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn16115(m, c, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn16079(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, j, s, t, f, g, k, h, u, e, v, d, i, l, w int32
	var x, y, n, o, z, A, B, p, q, C, D int32
	_, _, _ = w, z, C
	r = m.G0
	c = r - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	f = 0
	g = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 2
	h = base.I32_div_s(f+g, k)
	u = *(*int32)(unsafe.Add(b, uint32(j+h<<(uint(k)%32))))
	e = u & 16777215
	v = base.B2i32(l1 < e)
	if l1 < e {
		goto d
	}
	d = h
e:
	if v|base.B2i32(uint32(e) < uint32(l1)) == 0 {
		goto f
	}
	if l1 < e {
		goto g
	}
	i = g
h:
	if 1 < i-d {
		f = d
		g = i
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(b, uint32(j+d<<2)))
	if l1 != l&16777215 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(y+d<<1))))
	o = int32(uint32(l) >> 24)
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = 1
	q = B + n<<(uint(p)%32)
	m.StepsLeft = a - 1
	C = Fn15588(m, l2, q, 0, o+p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = q
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	d = f
	goto e
g:
	i = h
	goto h
i:
	m.StepsLeft = a - 1
	w = Fn15618(m, l2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
j:
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(n)
	m.StepsLeft = a - 1
	z = Fn15588(m, l2, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20069(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, l, n, h, o, p, e, q, i, r, s, f, t, u, v int32
	var c, d, w, j, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	m.StepsLeft = b - 1
	e = m.T0[p].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+52))
	m.StepsLeft = b - 1
	f = m.T0[s].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch u - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = f - e
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(x)
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	goto c
f:
	base.MemoryCopy(m, j, e+v+16, c)
	goto g
}
func Fn20118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, e, p, q, r, s, t, j, f, u, v, g, k, w, x, h int32
	var i, l, b, y, z, A, B, C, D, E, F, n, d, G int32
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if p != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn16620(m, l0+48)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if l1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = int32(*(*int8)(unsafe.Add(a, uint32(t)+69)))
	if j == 2 {
		goto h
	}
	l = j
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn689(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if u == 1 {
		i = 0
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	if v == 12 {
		i = 9
		goto d
	}
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+70)))
	if w != g {
		h = g
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+71)))
	if x != 2 {
		h = g
		goto e
	}
	h = 1
e:
	i = h
d:
	l = i
	goto i
j:
	if uint32(b) <= 31 {
		goto k
	}
	if uint32(b+128) <= 8 {
		goto l
	}
	if uint32(b-65536) <= 34 {
		goto m
	}
	if b&-32 == 65792 {
		goto n
	}
	if uint32(b-66048) <= 13 {
		goto o
	}
	if uint32(b-66304) <= 21 {
		goto p
	}
	if uint32(b-66560) <= 8 {
		goto q
	}
	if b&-2 == 66816 {
		goto r
	}
	n = 8809306
s:
	d = n
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	m.StepsLeft = c - 1
	Fn20108(m, l0, b, 8522161, e)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[116])))
	d = y
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[117])))
	d = z
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[118])))
	d = A
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[119])))
	d = B
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[120])))
	d = C
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[121])))
	d = D
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[122])))
	d = E
	goto a
r:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[123])))
	n = F
	goto s
}
func Fn20121(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, d, p, q, r, b, i, j, s, t, u, v, w, x, y, z int32
	var k, f, A, l, B, c, C, D, E, F, G, H, I, J, n, g int32
	var K, h int32
	o = m.G0
	d = o - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	if q == p {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if r <= 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = 0
	j = base.B2i32(b <= i)
	if j == i {
		goto h
	}
i:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	B = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if B <= l {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c <= 0 {
		h = j
		goto c
	}
	if uint32(c) <= 31 {
		goto l
	}
	if uint32(c+128) <= 8 {
		goto m
	}
	if uint32(c-65536) <= 34 {
		goto n
	}
	if c&-32 == 65792 {
		goto o
	}
	if uint32(c-66048) <= 13 {
		goto p
	}
	if uint32(c-66304) <= 21 {
		goto q
	}
	if uint32(c-66560) <= 8 {
		goto r
	}
	if c&-2 == 66816 {
		goto s
	}
	n = 8809306
t:
	g = n
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = e - 1
	Fn20108(m, l0, c, 8522161, d)
	a = m.M
	e = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	h = 0
c:
	m.G0 = d + 32
	m.StepsLeft = e
	return h
e:
	h = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 13116
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l0
	goto g
h:
	if uint32(b) <= 31 {
		goto u
	}
	if uint32(b+128) <= 8 {
		goto v
	}
	if uint32(b-65536) <= 34 {
		goto w
	}
	if b&-32 == 65792 {
		goto x
	}
	if uint32(b-66048) <= 13 {
		goto y
	}
	if uint32(b-66304) <= 21 {
		goto z
	}
	if uint32(b-66560) <= 8 {
		goto A
	}
	if b&-2 == 66816 {
		goto B
	}
	k = 8809306
C:
	f = k
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	m.StepsLeft = e - 1
	Fn20108(m, l0, b, 8522161, d+16)
	a = m.M
	e = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto i
u:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[116])))
	f = s
	goto b
v:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[117])))
	f = t
	goto b
w:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[118])))
	f = u
	goto b
x:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[119])))
	f = v
	goto b
y:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[120])))
	f = w
	goto b
z:
	x = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[121])))
	f = x
	goto b
A:
	y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[122])))
	f = y
	goto b
B:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[123])))
	k = z
	goto C
d:
	m.StepsLeft = e
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 13117
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l0
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[116])))
	g = C
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[117])))
	g = D
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[118])))
	g = E
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[119])))
	g = F
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[120])))
	g = G
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[121])))
	g = H
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[122])))
	g = I
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[123])))
	n = J
	goto t
}
func Fn20150(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, d, t, g, u, h, v, f, w, i, j, x, y, k, l int32
	var n, o, z, A, c, p, B, C, D, q, r int32
	e = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	x = Fn715(m, f, d+12, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	k = f
	l = 9
	n = j
g:
	o = 0
	m.StepsLeft = a - 1
	Fn691(m, l, n, o, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	if c <= 4095 {
		goto i
	}
	if 4122 < uint32(c) {
		goto b
	}
	p = c * 20
	B = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[125])))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, p+43625408, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = C
j:
	r = q
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	goto h
f:
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = A
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = e
	l = g
	n = e
	goto g
e:
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	c = i
	goto c
b:
	r = -1
	goto k
i:
	if uint32(c) < 76 {
		q = 1
		goto j
	}
	goto b
	goto b
}
func Fn20183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, d, j, k, l, a, n, f, o, p, q, e, r, g, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn16610(m, 0)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn20144(m, l0, d+12)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		e = 4876
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[126]))))
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[127]))))
	e = a&31 + q<<2
a:
	r = int32(*(*uint8)(unsafe.Add(c, uint32(e<<1)+uint32(_consts[127]))))
	if r&31 != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = h
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[127]))))
	e = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[127]))))
	e = a&31 + o<<2
	goto a
i:
	f = 640
	goto j
f:
	g = 3
	goto g
}
func Fn20234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var r, b, c, g, h, s, t, d, i, j, k, l, u, v, w, n int32
	var x, o, y, z, A, e, p, C, D, B, q int32
	if 0 <= l4 {
		goto c
	}
	r = l0 + l1
	if uint32(0-l4) < uint32(l3) {
		goto d
	}
	b = l0
	c = r + l4
e:
	if l3 == 1 {
		goto f
	}
	g = b
	h = c
g:
	s = 0
	if s < l4 {
		goto h
	}
	t = s
i:
	d = h
	i = h + t - g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(g) {
		q = -1
		goto a
	}
	j = 0
	if l3 == j {
		o = j
		goto b
	}
	k = d
	l = l2
	u = l3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(f, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(f, uint32(l))))
	if v == w {
		goto l
	}
	o = v - w
b:
	if o != 0 {
		goto m
	}
	q = i
a:
	m.StepsLeft = a
	return q
f:
	z = 0
	if z < l4 {
		goto n
	}
	A = z
o:
	e = c
	p = c + A - b
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(b) {
		q = -1
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(f, uint32(e))))
	D = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
	if C == D {
		goto q
	}
	B = 1
	e = e - B
	p = p - B
	goto p
c:
	b = l0 + l4
	c = l0 + l1 - l3
	goto e
d:
	g = l0
	h = r - l3
	goto g
h:
	t = l4
	goto i
l:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto k
	}
	o = j
	goto b
m:
	y = 1
	d = d - y
	i = i - y
	goto j
n:
	A = l4
	goto o
q:
	m.StepsLeft = a
	return p
}
func Fn20238(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, e, i, u, j, v, h, w, k, l, x, y, n, o, p, q int32
	var z, A, b, B, C, D, E, F, G, H, I, r, d, f, g, J int32
	var s, K int32
	t = m.G0
	e = t - 16
	m.G0 = e
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != i {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = c - 1
	x = Fn715(m, h, e+12, l)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto f
	}
	n = l
	o = h
	p = 9
g:
	q = 0
	m.StepsLeft = c - 1
	Fn691(m, p, n, q, q, o)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if b&-32 == 65792 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	r = 8809306
q:
	d = r
a:
	m.StepsLeft = c - 1
	f = Fn23713(m, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(K)
	goto h
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = A
	goto c
d:
	j = 1
	m.StepsLeft = c - 1
	Fn690(m, j, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = 0
		o = 0
		p = i
		goto g
	}
b:
	m.StepsLeft = c
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	b = k
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[116])))
	d = B
	goto a
j:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[117])))
	d = C
	goto a
k:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[118])))
	d = D
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[119])))
	d = E
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[120])))
	d = F
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[121])))
	d = G
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[122])))
	d = H
	goto a
p:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[123])))
	r = I
	goto q
r:
	base.MemoryCopy(m, s, d, f)
	goto s
}
func Fn20291(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, j, d, k, l, b, n, f, o, p, q, r, s, g, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if i&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[128]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	b = Fn5042(m, (k-int32(uint32(l^-1)>>30)&1)<<4+48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
	g = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if b != 0 {
		h = 0
		goto g
	}
h:
	h = -1
g:
	m.StepsLeft = c
	return h
b:
	m.StepsLeft = c - 1
	e = Fn4557(m)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	o = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	m.StepsLeft = c - 1
	Fn4419(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if q&64 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10686980
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b+s<<4+40))) = 0
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	g = 776
	goto f
}
func Fn20590(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, e, l, n, o, p, q, r, s int32
	var t int32
	_ = l
	f = m.G0
	c = f - 352
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8429990
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 8772995
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+80)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8617457
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8690202
	m.StepsLeft = a - 1
	Fn1417(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8583557
	j = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	if j != 0 {
		goto b
	}
	d = 8772414
c:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = 8589934595
	e = c + 96
	m.StepsLeft = a - 1
	l = Fn903(m, e, 256, 8787248, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8589270
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8966189
	m.StepsLeft = a - 1
	Fn1415(m, 1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1470(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 352
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	d = 8772995
	goto c
}
func Fn20628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, h, o, f, g, p, i, j, k, c, d, q, l, r, s int32
	var t, u, v, w int32
	if l2 != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a
	return n
d:
	h = l0 + 16
	o = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	f = o & 7
	if f != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn20634(m, h, e, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(l3 == 44180080)|base.B2i32(uint32(l1) < uint32(e)) != 0 {
		goto d
	}
	goto c
e:
	g = l1 * f
	if uint32(e) <= uint32(g) {
		goto f
	}
	i = h + g
	j = l2 * f
	k = e - g
	if uint32(j) < uint32(k) {
		goto g
	}
	c = k
h:
	if 2 <= uint32(c) {
		goto i
	}
	if c == 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = *(*int32)(unsafe.Add(b, uint32(t<<2)+uint32(_consts[130])))
	m.StepsLeft = a
	return u
f:
	p = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a
	return p
g:
	c = j
	goto h
i:
	m.StepsLeft = a - 1
	d = Fn5033(m, c, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto k
	}
l:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l))) = uint8(r)
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
k:
	base.MemoryCopy(m, l, i, c)
	goto l
j:
	s = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a
	return s
}
func Fn20748(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, C, D, l, E, F, e, G, H, I, n, J, i int32
	var K, L, N, o, O, f, d, P, p, q, j, k, r, s, Q, R int32
	var t, g, u, h, v, w, S, x, T, y int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(B) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		e = l
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn4434(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c-29))))
	if G&1 != 0 {
		goto f
	}
	n = c - 56
	J = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = Fn4559(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4622(m, i, e, 303)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c-47))))
	if N != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, _consts[131]))
	if f != d {
		goto i
	}
	x = d
j:
	m.StepsLeft = a - 1
	Fn20704(m, x, 8710406, 7, i, n)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	C = Fn4432(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto c
f:
	m.StepsLeft = a - 1
	H = Fn4584(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = H
	goto k
g:
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	O = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = O + 1
	goto h
i:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if P&1 != 0 {
		goto l
	}
	t = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(g == d)
	if g == d {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto m
	}
	h = u
b:
	v = h
n:
	if v&1 != 0 {
		goto o
	}
	w = 46127584
p:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	x = S
	goto j
l:
	p = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if p == 0 {
		goto q
	}
	q = p + 1
	j = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if R != d {
		q = k
		j = j + 4
		goto r
	}
	h = s
	goto b
q:
	v = 0
	goto n
o:
	w = 46127580
	goto p
}
func Fn20752(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, o, f, d, A, B, C, D, p, E, q, F, G, H, I int32
	var r, s, J, K, t, L, g, e, k, N, u, h, l, O, P, i int32
	var n, Q, R, j, S, v, T, U, w, x, y, V, W, X int32
	_ = W
	z = m.G0
	c = z - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = o - 56
	m.StepsLeft = a - 1
	d = Fn20708(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn728(m, B, 8621711, c+16)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn20751(m, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q - 1
	if q <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	F = Fn20708(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn20753(m, f, F)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	V = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	W = Fn545(m, V, 0, 8708095, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	r = o - 36
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == -1 {
		goto i
	}
	t = s
j:
	L = *(*int32)(unsafe.Add(b, _consts[133]))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	e = *(*int32)(unsafe.Add(b, uint32(L+t*12+4)))
	if uint32(e) < uint32(g) {
		goto k
	}
	k = e
l:
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = N & 4
	if u == 0 {
		goto m
	}
	i = e
	n = e<<4 | 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == k {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q+n))))
	if R != 0 {
		j = i
		goto e
	}
	i = i + 1
	n = n + 16
	goto n
i:
	m.StepsLeft = a - 1
	Fn20722(m, d, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(r)))
	t = K
	goto j
f:
	if y != 3 {
		goto b
	}
	goto c
k:
	k = g
	goto l
d:
	y = 3
	goto f
e:
	S = base.B2i32(uint32(g) <= uint32(j))
	if uint32(g) <= uint32(j) {
		goto o
	}
	v = 2
p:
	if S|u != 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+16))
	U = *(*int32)(unsafe.Add(b, uint32(T+j*24)+20))
	if U != 0 {
		goto r
	}
	w = 2
s:
	x = w
t:
	y = x
	goto f
m:
	h = e
	l = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == k {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+16))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O+l))))
	if P != 0 {
		j = h
		goto e
	}
	h = h + 1
	l = l + 24
	goto u
o:
	v = 3
	goto p
q:
	x = v
	goto t
r:
	w = 1
	goto s
}
func Fn20754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, C, D, E, s, t, F, G, u, H, k, d, l, I int32
	var v, g, n, J, K, h, o, L, N, i, w, e, O, x, P, f int32
	var y, z, A, Q, p, B, R, j, S int32
	var T int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 56
	m.StepsLeft = b - 1
	c = Fn20708(m, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto g
	}
	s = q - 36
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto h
	}
	u = t
i:
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(H+u*12+4)))
	if uint32(d) < uint32(k) {
		goto j
	}
	l = d
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I & 4
	if v != 0 {
		goto l
	}
	h = d
	o = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+o))))
	if N != 0 {
		i = h
		goto d
	}
	h = h + 1
	o = o + 24
	goto m
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn20722(m, c, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	u = G
	goto i
c:
	if e == 0 {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O != 12 {
		f = e
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P != 0 {
		f = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	l = k
	goto k
b:
	e = 0
	goto c
d:
	if uint32(k) <= uint32(i) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto o
	}
	e = w + i*24
	goto c
l:
	g = d
	n = d<<4 | 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	if K != 0 {
		i = g
		goto d
	}
	g = g + 1
	n = n + 16
	goto p
o:
	e = w + i<<4
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&65280 == 0 {
		j = f
		goto f
	}
	if y&255 == 10 {
		goto q
	}
	p = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
	j = p
f:
	T = *(*int64)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	m.StepsLeft = b
	return
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if Q == 0 {
		j = A
		goto f
	}
	p = A
	goto r
}
func Fn20820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn20821(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(h)+64))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if i&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(j)+64))
	k = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if k != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	n = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n
h:
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if E != 0 {
		goto i
	}
	o = 0
j:
	f = o
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	g = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = g
		goto c
	}
	goto e
f:
	l = l0 + 48
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, j, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4698(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	goto g
i:
	o = -1
	goto j
}
func Fn21021(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, p, q, r, f, s, t, u, g, e, v, h, i int32
	var j, w, x, y, k, z, l, A, B int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	p = Fn728(m, o, 8621711, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t < 0 {
		goto d
	}
	g = l0 + 16
	e = d - 4168
	m.StepsLeft = a - 1
	Fn20986(m, g, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + 1
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j <= i {
		k = j
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn20988(m, g, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		h = i
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = y
f:
	if k <= 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d-4144))))
	if z&2 != 0 {
		goto b
	}
	l = d - 4088
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = A + 1
	m.StepsLeft = a - 1
	Fn20987(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8746109, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8958705, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, i, t, u, j, g, v, d, w, k, x, y, l, z, A int32
	var n, o, B, p, h, C, D, E, F, q, e, G, H, I, r, J int32
	var f int32
	_, _ = t, x
	s = m.G0
	c = s - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if i != 0 {
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	f = r
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
e:
	t = 46128220
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	j = 1
	*(*int32)(unsafe.Add(a, _consts[134])) = u + j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	d = c + 16
	m.StepsLeft = b - 1
	Fn3256(m, i, l1 - -64, v, d, j, c+32, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = -1
	x = 46128220
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = y - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l != 6 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	f = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	if l == 0 {
		f = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto g
	}
	p = d
	h = n
h:
	switch h {
	case 0:
		q = 8615200
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	F = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	e = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4523(m, 8765604, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4698(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = k
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	h = B
	goto h
d:
	e = q
	goto c
j:
	q = 8660671
	goto d
i:
	e = 8674610
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto c
}
func Fn21060(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, r, x, y, z, A, s, B, e, k, d, l, C, t, g int32
	var n, D, E, h, o, F, G, i, u, j, f, H, p, v, I, q int32
	var J, K int32
	var L int64
	w = m.G0
	c = w - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	y = Fn728(m, x, 8389946, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	if A != 0 {
		goto f
	}
	e = r + -64
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if uint32(d) < uint32(k) {
		goto g
	}
	l = d
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = C & 4
	if t != 0 {
		goto i
	}
	h = d
	o = d*24 + 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o))))
	if G != 0 {
		i = h
		goto e
	}
	h = h + 1
	o = o + 24
	goto j
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	s = 0
	m.StepsLeft = b - 1
	Fn4521(m, s, 8753886, s)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
d:
	if j == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	if v&65280 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4698(m, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
g:
	l = k
	goto h
c:
	j = 0
	goto d
e:
	if uint32(k) <= uint32(i) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto n
	}
	j = u + i*24
	goto d
i:
	g = d
	n = d<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+n))))
	if E != 0 {
		i = g
		goto e
	}
	g = g + 1
	n = n + 16
	goto o
n:
	j = u + i<<4
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	goto m
}
func Fn21235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, d, q, r, s, h, t, u, v, e, i int32
	var w, j, f, g, x, y, z, A, B int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8796286, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	i = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = 0
	f = j
	g = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if uint32(x) <= uint32(g) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+292))
	z = *(*int32)(unsafe.Add(a, uint32(y+f)))
	m.StepsLeft = b - 1
	Fn21233(m, i, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = f + 8
	g = g + 1
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e = v
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn21232(m, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, n, o, p, q, r, s, t, u, v, f, i, w int32
	var x, y, h, g, z, d, A, B, C, D, E, F, G, c int32
	e = 0
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if j&33 != 1 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn21261(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	u = Fn21261(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(f)+8))
	x = *(*int32)(unsafe.Add(b, uint32(f)+16))
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	h = y
	g = x
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		c = i
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g+8))))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	A = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if A < 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if B != 10 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4698(m, C+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	F = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	Fn21268(m, l0, E+8, F, d+52)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	h = h - 1
	g = g + (w<<(uint(i)%32)&8 ^ 24)
	goto g
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn21255(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = e
		goto a
	}
	goto e
f:
	c = 1
	goto a
}
func Fn21291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, h, y, i, q, z, A, r, B, c, C, D, s, E, F int32
	var t, e, G, H, u, j, v, k, l, n, f, w, o, p, I, J int32
	var g int32
	x = m.G0
	d = x - 16
	m.G0 = d
	if l2 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = i - 24
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn5038(m, 1, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 44637576
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	t = i - 88
	e = 0
	m.StepsLeft = b - 1
	G = Fn21266(m, t, c+80, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = c
		goto b
	}
	u = i - 80
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if base.B2i32(j == 0)|base.B2i32(j != v) != 0 {
		o = j
		p = v
		goto c
	}
	k = u + 1
	l = 8957437
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 0 {
		o = f
		p = n
		goto c
	}
	w = 1
	if f == n {
		k = k + w
		l = l + w
		goto g
	}
	o = f
	p = n
c:
	if o-p != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	g = c
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8728215, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	r = 0
	m.StepsLeft = b - 1
	Fn4521(m, r, 8745845, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = r
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn21316(m, I, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, p, e, q, i, c, j, k, r, s, t, l, u, f, g int32
	var n, v, o int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = 7
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	e = Fn21365(m, p, base.I64_extend_i32_u(l1<<5))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	i = (l1 - d) << 5
	if i != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	if d < l1 {
		goto f
	}
g:
	g = 0
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryFill(m, e+d<<5, int32(0), i)
	goto e
f:
	c = e + d<<5
	j = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto i
	}
c:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	o = v
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = t
	m.StepsLeft = b - 1
	l = Fn21578(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	if l == 0 {
		g = h
		goto b
	}
	f = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	if l1 != f {
		c = c + 32
		j = f
		goto h
	}
	goto g
i:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 < n {
		o = n
		goto j
	}
	goto c
	goto c
}
func Fn21445(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, d, n, b, j, o, p, q, r, s, t, e, u, v, k int32
	var f, l, w, x, y, z, g int32
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == h {
		g = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if i == 2 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn21458(m, l0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
d:
	m.StepsLeft = c
	return g
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		f = j
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p != 2 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r != 1 {
		goto c
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(s)
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(l)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w - l
	x = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = c - 1
	Fn21457(m, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	goto g
b:
	if l1 != 0 {
		goto e
	}
	if f != 0 {
		g = f
		goto d
	}
	goto e
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	m.StepsLeft = c - 1
	e = Fn21454(m, b, t, 1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch e&255 - 10 {
	case 0, 3:
	default:
		f = e
		goto b
	}
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e != 0 {
		goto h
	}
	k = 14125
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	f = e
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	k = 14124
	goto i
}
func Fn21466(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y int32
	_, _ = s, u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if d != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = 0
	m.StepsLeft = b
	return
d:
	c = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(g) <= uint32(c) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(c) {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(j) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if e != 0 {
		c = e
		goto f
	}
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if l != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
h:
	m.StepsLeft = b - 1
	Fn21357(m, l0, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = 46129364
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = t - q
	u = 46129400
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = v - 1
	goto j
}
func Fn21468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _ = u, w
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(c) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(c) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	if q != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn21357(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 46129364
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = v - s
	w = 46129400
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = x - 1
	goto g
}
func Fn21469(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = t, v
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	if c == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(h) <= uint32(l1) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(k) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21357(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 46129364
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = u - r
	v = 46129400
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = w - 1
	goto j
}
func Fn21470(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = s, u
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if d&144 == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn21472(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(g) <= uint32(l0) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(h) <= uint32(l0) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(j) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
j:
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 46129364
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = t - q
	u = 46129400
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = v - 1
	goto k
}
func Fn21509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, e, k, l, n, f, o, p, q, g, h, r, s, t int32
	var u, v, i, w, x, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if j != 1 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&512 != 0 {
		goto e
	}
	if d&24578 != 2 {
		goto a
	}
	if d&4096 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r <= h {
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(s)
b:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	u = t | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = v
g:
	m.StepsLeft = b - 1
	w = Fn21580(m, i, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return w
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 0
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn21680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = b
	return y
e:
	i = c
	goto g
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 14116 {
		goto i
	}
	g = e
j:
	if g == 14117 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f+1) <= uint32(l) {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = q
	goto j
c:
	m.StepsLeft = b
	return 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(p)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 0
}
func Fn21531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, j, u, v, w, k, l, x, n, d, e, c, o, p, y int32
	var q, f, z, g, A, B, h, r, C, s int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if t < j+l1 {
		goto a
	}
	k = j
b:
	l = 20
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = x + k*l
	d = l2
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = n + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	p = 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	q = c + 8
	f = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))))
	g = 0
	if base.B2i32(z&p == g)|base.B2i32(f <= g) == g {
		goto d
	}
e:
	B = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(h)
	r = e + 20
	if l1*l != r {
		d = d + 4
		e = r
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = C + l1
	s = n
f:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b - 1
	u = Fn21518(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if u != 0 {
		s = i
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = w
	goto b
g:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + f
	goto e
}
func Fn21547(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, h, i, j, k, w, e, c, x, y, z int32
	var A, l, B, n, C, o, p, f, D, q, d int32
	g = *(*int32)(unsafe.Add(a, _consts[142]))
	if g != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == 0 {
		goto f
	}
g:
	h = base.I32_wrap_i64(l1)
	i = 0
	if i < h {
		goto h
	}
	j = i
i:
	m.StepsLeft = b - 1
	k = Fn21365(m, l0, base.I64_extend_i32_u(j))
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k != 0 {
		d = k
		goto a
	}
c:
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if x != 0 {
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if y != 0 {
		d = e
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < A {
		goto j
	}
k:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(l)
	B = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = B + 1
	n = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if n == l {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn21414(m, n, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if p == 0 {
		d = e
		goto a
	}
	f = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = D + 1
	q = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if q != 0 {
		f = q
		goto l
	}
	d = e
a:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	r = m.T0[g].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	u = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	goto g
h:
	j = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto k
}
func Fn21612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, g, p, q, k, r, l, s, t, e int32
	var d, n, u, h, o, i, v, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&4 != 0 {
		goto c
	}
	d = l3 + base.I64_extend_i32_s(l2)
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	if n < d {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	e = 0
a:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c
	return 778
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if u < d {
		goto h
	}
	f = n
i:
	if l3 <= f {
		goto b
	}
	l = base.I32_wrap_i64(l3 - f)
	if l == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, s+base.I32_wrap_i64(f), int32(0), l)
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	goto e
h:
	g = 13
	if j&2 == 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < p {
		e = g
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if h < d {
		e = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = d << 1
	if o < h {
		goto j
	}
	i = h
k:
	m.StepsLeft = c - 1
	k = Fn21365(m, q, i)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	if k == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	f = v
	goto i
j:
	i = o
	goto k
l:
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c
	return 3082
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, t+base.I32_wrap_i64(l3), l1, l2)
	goto g
}
func Fn21664(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, q, d, j, f, k, l, r, n, s, g, o, p, t int32
	var u, v, w, x, y, h, z, A, B int32
	var C, D, E int64
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e < i {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = E
	m.StepsLeft = c - 1
	Fn21666(m, h, b+232, -1, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c
	return B
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = e
	j = i
	f = q
	k = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f)))
	if l != 0 {
		goto e
	}
	g = j
	o = f
f:
	p = k + 1
	if p < g {
		d = d + 4
		j = g
		f = o
		k = p
		goto d
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn21665(m, b, l)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+96))
		*(*int32)(unsafe.Add(a, uint32(n+d))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)+24))
		g = s
		o = n
		goto f
	}
c:
	m.StepsLeft = c
	return 0
}
func Fn21717(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var k, w, l, x, d, c, n, y, o, z, A, B, f, p, g, q int32
	var C, r int32
	var h, s, D, e, E, F, G, i, t, u, H, v, j int64
	k = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x == 0 {
		goto c
	}
	h = int64(*(*uint16)(unsafe.Add(a, uint32(l)+24)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if d <= 0 {
		j = h
		goto a
	}
	if 4 <= uint32(d) {
		goto d
	}
	p = k
	t = h
e:
	g = p<<2 + l0 + 120
	q = d & 3
	u = t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int64(*(*uint16)(unsafe.Add(a, uint32(C)+24)))
	v = (H + 1) * u
	r = q - 1
	if r != 0 {
		g = g + 4
		q = r
		u = v
		goto f
	}
	j = v
a:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return -1
d:
	c = l0 + 132
	n = k
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	e = 1
	o = 4
	z = *(*int32)(unsafe.Add(a, uint32(c-o)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(c-8)))
	F = int64(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	B = *(*int32)(unsafe.Add(a, uint32(c-12)))
	G = int64(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	i = (D + e) * ((E + e) * ((F + e) * ((G + e) * s)))
	f = n + o
	if d&124 != f {
		c = c + 16
		n = f
		s = i
		goto g
	}
	if d&3 == 0 {
		j = i
		goto a
	}
	p = f
	t = i
	goto e
}
func Fn21732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, e, f int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d-1)&255) <= 5 {
		goto a
	}
	if d&254 != 8 {
		goto b
	}
	e = base.I64_extend_i32_u(d - 8)
c:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e < f {
		goto d
	}
	if f < e {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if 2 <= uint32(j) {
		goto f
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(n)
	o = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b - 1
	p = Fn21705(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = l1 + g&63
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	e = (r<<48 | s<<56 | t<<40 | u<<32 | v<<24 | w<<16 | x<<8 + y) >> (uint(z) % 64)
	goto c
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	m.StepsLeft = b
	return h
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	k = Fn21705(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn21832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, F, q, r, i, s, j, t, G, k, c, d, u, H, I int32
	var f, v, w, J, K, L, N, O, P, l, x, Q, R, S, T, e int32
	var n, g, U, y, z, A, o, V, B, W, X, Y, Z, C, aa, D int32
	var ab, ac, ad, ae, E int32
	_, _ = X, ac
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn21819(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	r = 0
	if q|base.B2i32(p <= r) == r {
		goto g
	}
h:
	if l1 == 0 {
		goto d
	}
	if q != 0 {
		goto i
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = D
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn21418(m, ab, 8850614, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn21821(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	E = 1
j:
	m.StepsLeft = b
	return E
c:
	m.StepsLeft = b
	return 0
g:
	i = p - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 1
	j = i + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i+h+s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[145]))))
	if G != 0 {
		i = j
		goto k
	}
	if t == 0 {
		goto l
	}
	k = j + h
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto n
	default:
	}
	switch u - 194 {
	case 0:
		goto o
	default:
	case 31:
		goto p
	case 32:
		goto q
	case 33:
		goto r
	case 45:
		goto s
	}
a:
	o = c + j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	if V != 0 {
		goto t
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(Z)
	C = 0
	if C < o {
		E = C
		goto j
	}
	goto h
l:
	m.StepsLeft = b
	return 0
u:
	e = c + 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = k + e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g != 226 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if U != 128 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if y&254 == 168 {
		goto x
	}
e:
	e = e + 1
	goto v
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if T != 160 {
		goto a
	}
	c = c + 2
	goto b
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if R != 154 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if S != 128 {
		goto a
	}
	c = c + 3
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch P - 128 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if N != 128 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if O != 128 {
		goto a
	}
	c = c + 3
	goto b
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if K != 187 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if L != 191 {
		goto a
	}
	c = c + 3
	goto b
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch H - 42 {
	case 0:
		goto A
	default:
		goto a
	case 5:
		goto u
	}
m:
	c = c + 1
	goto b
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if I == 0 {
		goto a
	}
	f = c + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = k + f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	if w != 47 {
		goto C
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	if J == 42 {
		c = f
		goto b
	}
D:
	f = f + 1
	goto B
C:
	if w == 0 {
		goto a
	}
	goto D
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if Q != 159 {
		goto a
	}
	c = c + 3
	goto b
y:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(l) {
		goto a
	}
	if 139 <= uint32(l) {
		goto E
	}
F:
	c = c + 3
	goto b
E:
	x = l - 168
	if base.B2i32(7 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&131 == 0) != 0 {
		goto a
	}
	goto F
f:
	c = A + base.B2i32(z != 0)
	goto b
x:
	z = y
	A = e + 2
	goto f
w:
	if base.B2i32(int32(1)<<(uint(g)%32)&9217 == 0)|base.B2i32(13 < uint32(g)) != 0 {
		goto e
	}
	z = g
	A = e
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	if l1 == 0 {
		goto d
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn21418(m, W, 8850614, -1, B, -1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn21483(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn21858(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = r, t
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 2 <= uint32(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn21821(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(f) <= uint32(l0) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(g) <= uint32(l0) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(i) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d - 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	if n != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 46129364
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = s - p
	t = 46129400
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = u - 1
	goto i
}
func Fn21939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, h, i, j, n, o, p, k, q, e, l, r, s, t int32
	var u, g, v, w, x, y int32
	f = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if base.B2i32(d == f)|base.B2i32(c == f) == f {
		goto b
	}
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = q
d:
	l = e + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(l)
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	g = c + e<<4
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	m.StepsLeft = b
	return
c:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn21889(m, w, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h < d {
		e = h
		goto d
	}
	i = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(i+d<<4-16)))
	if j != 0 {
		goto f
	}
	k = d
g:
	*(*int32)(unsafe.Add(a, uint32(k<<4+i-16))) = l3
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn21358(m, n, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
		k = p
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn21958(m, s, c, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = t
	m.StepsLeft = b
	return
}
func Fn21985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, N, i, j, O, P, k, Q, l, v, w, x, d, g, R int32
	var n, o, S, T, p, U, q, y, z, V, A, B, W, X, C, D int32
	var E, Y, F, e, h, Z, r, s, aa, ab, t, ac, u, G, H, ad int32
	var I, J, ae, af, K, L int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	c = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto j
	}
	i = f & -4
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = i
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 168 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != 0 {
		c = L
		goto i
	}
	goto h
j:
	if f&1 == 0 {
		j = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if N != l1 {
		j = f
		goto d
	}
	i = f&-4 | 2
	goto k
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q <= 0 {
		goto a
	}
	l = 8
	v = k
	w = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+v)))
	if x != 0 {
		goto q
	}
r:
	D = w + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < Y {
		l = l + 16
		v = E
		w = D
		goto p
	}
	goto a
l:
	if l2 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j & -2097153
	goto a
q:
	d = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto t
	}
	n = g & -4
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = n
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch S - 168 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn21985(m, X, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		d = C
		goto s
	}
	goto r
t:
	if g&1 == 0 {
		o = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if R != l1 {
		o = g
		goto e
	}
	n = g&-4 | 2
	goto u
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U <= 0 {
		goto b
	}
	q = 8
	y = p
	z = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+y)))
	m.StepsLeft = b - 1
	Fn21985(m, V, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if A < W {
		q = q + 16
		y = B
		z = A
		goto x
	}
	goto b
v:
	if l2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if T != l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o & -2097153
	goto b
n:
	e = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto z
	}
	r = h & -4
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	s = r
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aa - 168 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn21985(m, af, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		e = K
		goto y
	}
	goto o
z:
	if h&1 == 0 {
		s = h
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Z != l1 {
		s = h
		goto f
	}
	r = h&-4 | 2
	goto A
C:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac <= 0 {
		goto c
	}
	u = 8
	G = t
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u+G)))
	m.StepsLeft = b - 1
	Fn21985(m, ad, l1, l2)
	a = m.M
	b = m.StepsLeft
	I = H + 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if I < ae {
		u = u + 16
		G = J
		H = I
		goto D
	}
	goto c
B:
	if l2 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ab != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s & -2097153
	goto c
}
func Fn22011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, c, h, n, i, o, d, p, q, r, s, j, t, u, e int32
	var v, w, k, x, y, z, A, B, C, f, D int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = 1
	if l|base.B2i32(uint32(g) < uint32(l1-g)) != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if n != 0 {
		goto a
	}
	i = l3 * 20
	o = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = i + o
	p = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn21533(m, h, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	s = 191
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = u + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	if v != 192 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(e+21))))
	k = e + 36
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn21533(m, j, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	z = 191
	*(*uint16)(unsafe.Add(a, uint32(e+20))) = uint16(z)
a:
	if l1 != 2 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if B == 0 {
		goto d
	}
	f = 46129776
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	D = 76
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = C + l3*20
	goto e
}
func Fn22139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, n, o, p, g, q, r, e, s, h, t, u, v, w int32
	var i, x, y, j, k, f int32
	l = m.G0
	c = l - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if n != 0 {
		f = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+376))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p+l3<<4)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	r = *(*int32)(unsafe.Add(a, uint32(d)+372))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, o, 20, l1, l2, g, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 1 {
		goto d
	}
	if e&-3 == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8575942, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = e
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	f = j
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	h = Fn21382(m, 8514215, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	v = Fn21382(m, 8389938, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = v
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8753802, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 1
	k = 23
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u < 3 {
		i = h
		goto g
	}
	goto c
	goto c
}
func Fn22208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, f, e, g, u, h, v, w, i, j, k, l, c, n, o, x int32
	var p, q, y, z, r, s, d int32
	t = m.G0
	f = t - 16
	m.G0 = f
	e = 1
	g = f + 8
	m.StepsLeft = a - 1
	u = Fn21580(m, l0, g)
	b = m.M
	a = m.StepsLeft
	if 0 < u {
		d = e
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	k = base.B2i32(j == 45)
	if uint32(k^-1+l1) <= 2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return d
b:
	h = l0 + l1
	v = 48
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(v)
	m.StepsLeft = a - 1
	w = Fn21580(m, l0, g)
	b = m.M
	a = m.StepsLeft
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(i)
	if i < w {
		d = e
		goto a
	}
	goto c
d:
	if j == 45 {
		goto f
	}
	l = 0
g:
	c = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+(l0+k)))))
	if n != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[146]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[147]))))
	r = z
	s = 0
j:
	if r == s {
		d = e
		goto a
	}
	goto e
f:
	l = -1
	goto g
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[147]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[146]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[147]))))
	if o != p {
		r = p
		s = o
		goto j
	}
	q = c + 1
	if l1+l != q {
		c = q
		goto h
	}
	d = e
	goto a
}
func Fn22217(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, o, e, b, p, q, r, s, t, u, g, v, w, x, y, z int32
	var A, B, C, D, E, h, i, d int32
	var j, F, k, l, n int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = l0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	e = l0
	b = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p != o {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if q != r {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if s&64 == 0 {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = 513
	if u&g != g {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if j&F == j {
		d = e
		goto b
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	n = k & l
	if n != l {
		goto c
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if w < v {
		goto c
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if y < x {
		goto c
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if A < z {
		goto c
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c
	return d
f:
	d = h
	goto b
a:
	h = b + 56
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		e = h
		b = i
		goto e
	}
	goto f
c:
	if k != n {
		goto a
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if B < C {
		goto a
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if E <= D {
		d = e
		goto b
	}
	goto a
	goto a
}
func Fn22408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, l, n, o, p, q, e, r, s, t, u, v, f, g int32
	var w, x, h, y, j, z, k, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d&4 != 0 {
		goto d
	}
	if d&2 != 0 {
		e = d
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if n&1 == 0 {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn21406(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = q
b:
	r = e & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	m.StepsLeft = b - 1
	s = Fn22409(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch s - 100 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn21406(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn22419(m, K, l0, 8795602, 97)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8640509, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	k = z
h:
	m.StepsLeft = b - 1
	Fn21256(m, l0, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn21406(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	H = G | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	m.StepsLeft = b
	return 1
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 0
	if f == g {
		h = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if w == 0 {
		h = g
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	h = x
c:
	m.StepsLeft = b - 1
	Fn21256(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	k = 0
	goto h
}
func Fn22449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, p, q, r, s, e, t, f, c, u, v int32
	var w, x, g, y, z, h, A, B, C, D, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	k = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, k, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn806(m, l0, n, d, 2049, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+336))
	if l4 != 0 {
		goto b
	}
	e = 1
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = 0
	m.StepsLeft = b - 1
	c = Fn266(m, p+20, s, e, base.B2i32(t != 2), f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	if l4 != 0 {
		goto f
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	e = 2
	goto c
d:
	g = 6
	goto e
f:
	m.StepsLeft = b - 1
	y = Fn23713(m, l4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	h = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l4, y, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if D&64 != 0 {
		goto h
	}
	i = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	goto g
h:
	i = 6
	goto i
}
func Fn22625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, b, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, e, f, g, h, F, i, j, k, G, l, H, I, n int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	s = Fn3190(m, p, q+r, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	v = Fn3181(m, u, l1, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != l2 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+104))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D - E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < e {
		goto c
	}
	i = f
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = G
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l)+106)))
	I = H | 2
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(I)
	n = l2
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return n
a:
	m.StepsLeft = c
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = c - 1
	Fn3109(m, l0, 0, 2, 1, 4, 9006475, d)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = h
	j = F
	goto d
}
func Fn22631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, s, h, i, t, u, f, j, v, w, k, l int32
	var x, y, c, z, A, n, B, C, g, D, E, F, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	p = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if l1 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 4 {
		goto f
	}
	f = h
g:
	if f == 3 {
		goto h
	}
	k = f
i:
	if k == 2 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	y = Fn23689(m, l1+16)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(y != 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(c)
	if l5 == 1 {
		goto l
	}
	if s == 13 {
		goto m
	}
	n = q
n:
	if (n^-1|c)&1 == 0 {
		d = -1
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 13 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(c)
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
e:
	c = 0
	goto c
b:
	c = 1
	goto c
f:
	i = 4
	m.StepsLeft = b - 1
	t = Fn4747(m, l1+16, i, 8660671, i)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = u
	goto g
h:
	j = 3
	m.StepsLeft = b - 1
	v = Fn4747(m, l1+16, j, 8496781, j)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = w
	goto i
j:
	l = 2
	m.StepsLeft = b - 1
	x = Fn4747(m, l1+16, l, 8591684, l)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != 13 {
		*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(c)
		goto d
	}
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(c)
	goto d
m:
	n = p
	goto n
o:
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(c)
	D = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if D != 1 {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if E&8 != 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4620(m, 46130044, 14638, e+15)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = g
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn22750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, f, g, q, r, h, s, t, u, v, i, w int32
	var x, y, z, d, e, A, j, B, k, C, D int32
	_ = w
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn22749(m, c, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y != 11 {
		e = 2
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	if base.B2i32(d == 2)|base.B2i32(d == 65)|base.B2i32(d == 517) != 0 {
		e = 3
		goto c
	}
	e = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if q == r {
		goto a
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn545(m, v, i, 8661423, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, c, f, o, p, g, q, r, h, s, t, u, v, w int32
	var x, d, y, i, j, k, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if r == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 11 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if i&65280 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&15 != 8 {
		goto h
	}
	k = 0
i:
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4702(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f != 0 {
		goto k
	}
l:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8459948, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if o == p {
		goto b
	}
	goto l
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8579333, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	w = Fn732(m, c, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	goto g
h:
	k = j & 128
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	m.StepsLeft = b
	return
}
func Fn22838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, c, o, p, q, f, r, s, g, h, t, i, d int32
	var u, v, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	l = Fn737(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 == 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	*(*int32)(unsafe.Add(a, uint32(e-12))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 != 0 {
		goto f
	}
	i = l0
g:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	goto c
d:
	g = 6
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = t
	goto g
h:
	j = 6
	goto i
}
func Fn22845(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, p, c, C, e, q, D, E, r, F, G, H, I, J, s, K int32
	var t, u, L, N, f, d, v, O, P, i, j, Q, w, k, x, g int32
	var h, R, y, S, T, z, l, A, n, o, U, V, W int32
	_ = O
	B = m.G0
	p = 16
	c = B - p
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(C-p)))
	if e == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	H = Fn728(m, G, 8838992, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if J&1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if s == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	t = *(*int32)(unsafe.Add(a, uint32(K+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn730(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto k
	}
	i = v
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if w == -1 {
		goto e
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == d {
		n = k
		goto f
	}
	g = k
	h = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(R != i) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != S {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn23700(m, h+16, d+16, y)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		n = g
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != d {
		g = l
		h = A
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn22843(m, U, V, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	if q != 0 {
		goto p
	}
q:
	r = 0
	m.StepsLeft = b - 1
	Fn4521(m, r, 8459948, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, _consts[155]))
	if D == E {
		goto b
	}
	goto q
a:
	m.StepsLeft = b
	return
c:
	f = e + 132
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		f = u
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	O = Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = P
	goto l
e:
	o = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn22935(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, h, q, r, i, s, t, u, j, v, w int32
	var d, f, x, e, y, z, A, B, C, D, E, k int32
	_ = D
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, _consts[157]))
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = w
	f = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if x == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if z != g {
		goto c
	}
	m.StepsLeft = b - 1
	Fn22719(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	D = Fn4588(m, B, C, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	k = 24
	d = d + k
	f = f - k
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 0 {
		goto h
	}
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8459948, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if q == r {
		goto b
	}
	goto d
	goto d
}
func Fn23015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, i, j, B, k, l, n, o, p, C, D, E, F, G int32
	var q, H, I, r, J, K, d, f, s, L, g, N, h, t, u, v int32
	var w, x, O, P, Q, R, S, y, T, e int32
	var U int64
	_ = U
	z = m.G0
	c = z - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn23013(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j < 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn23520(m, j, 0)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto c
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	U = Fn23521(m, H, 0, q)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + r
	m.StepsLeft = b - 1
	f = Fn23529(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = L
e:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == N {
		e = q
		goto b
	}
	h = -1
	if g == h {
		goto f
	}
	y = 0
	m.StepsLeft = b - 1
	Fn23443(m, y, 2, 8749501, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	l = *(*int32)(unsafe.Add(a, _consts[158]))
	if l == 0 {
		goto g
	}
	o = l
h:
	if uint32(k) <= 76 {
		goto i
	}
	p = 0
j:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[159]))))
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	E = Fn23601(m, C+44714472, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8976498, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = i
	goto b
g:
	n = 62910020
	*(*int32)(unsafe.Add(a, _consts[158])) = n
	o = n
	goto h
i:
	p = k
	goto j
d:
	if f == 76 {
		goto k
	}
	s = f
l:
	*(*int32)(unsafe.Add(a, _consts[22])) = s
	g = -1
	goto e
k:
	s = 8
	goto l
f:
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, _consts[158]))
	if u == 0 {
		goto m
	}
	w = u
n:
	if uint32(t) <= 76 {
		goto o
	}
	x = 0
p:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[159]))))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Q = Fn23601(m, O+44714472, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8976324, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = h
	goto b
m:
	v = 62910020
	*(*int32)(unsafe.Add(a, _consts[158])) = v
	w = v
	goto n
o:
	x = t
	goto p
}
func Fn23026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, d, p, e, f, q, r, g, s, t, u int32
	var v, w, x, h, y, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8838992, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	if o != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 46130708, t, c+12, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y&64 != 0 {
		goto g
	}
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4521(m, d, 8657429, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4521(m, f, 8543522, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn23443(m, g, 2, 8600113, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	i = 6
	goto h
}
func Fn23038(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, f, u, v, w, j, c, x, l, g, d, k, h, i, n int32
	var y, o, p, q, r, z, A, s int32
	e = 0
	t = m.G0
	f = t - 256
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	v = Fn1534(m, f, u, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto b
	}
	s = e
c:
	m.G0 = f + 256
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	c = Fn5030(m, j&-8+24)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	l = -1
	g = int32(*(*int8)(unsafe.Add(b, _consts[165])))
	d = e
	k = e
	h = f
	i = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + i
	if i == j {
		A = 0
		*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(A)
		s = c
		goto c
	}
	if d < g {
		goto e
	}
	o = d
	p = k
	q = h
f:
	r = p & 65535
	z = int32(*(*uint8)(unsafe.Add(b, uint32(r&int32(int64(l<<(uint(g)%32))^int64(l)))+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(z)
	d = o - g
	k = int32(uint32(r) >> (uint(g) % 32))
	h = q
	i = i + 1
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = d + 8
	p = int32(int64(k) | int64(y<<(uint(d)%32)))
	q = h + 1
	goto f
}
func Fn23168(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, d, g, o, h, p, q, r, s, i int32
	var t int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto h
	}
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6235(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4698(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto g
n:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto i
o:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn4698(m, l0+48)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto k
l:
	m.StepsLeft = b - 1
	Fn5593(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto m
}
func Fn23218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, h, i, x, e, y, z, j, k, A, l, f, B, n int32
	var o, C, D, p, q, r, s, t, u, v, E, F, g, G int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn708(m, e, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = e
	q = j
	r = 4
f:
	s = 9
	t = r
	u = p
	v = q
g:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn23208(m, l1, l, g, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = F
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = i
		t = 0
		u = d
		v = d
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 1 {
		g = 0
		goto b
	}
	f = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 4 {
		goto j
	}
	o = 2
	m.StepsLeft = a - 1
	C = Fn715(m, f, c+12, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	p = f
	q = o
	r = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	l = z
	goto c
j:
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	g = n
	goto b
}
func Fn23311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, i, q, r, h, d, s, t, u, v int32
	var w, e, f, x, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8621711, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = -1
	if g == 0 {
		e = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if d == 0 {
		e = h
		goto a
	}
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		e = h
	}
a:
	f = e
d:
	if f == -1 {
		goto j
	}
	if f != 0 {
		goto k
	}
	j = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8802021, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = v
	goto d
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+276))
	f = int32(uint32(u)>>2) & 1
	goto d
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if s != 0 {
		e = 1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+104))
	f = base.B2i32(t != 0)
	goto d
j:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8390279, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
k:
	j = 3
	goto l
}
func Fn23444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, e, o, c, p, q, r, s, t, f, u int32
	var v, g, w, x, y, h, z int32
	var A, B int64
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	k = Fn728(m, j, 8621711, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4717(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(q)
	A = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[169])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn336(m, c, e, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	f = 2
	goto e
}
func Fn23464(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, N, O, P, f, g, h, i, ax, ay, Q, R, j, az, k, S int32
	var T, l, n, o, p, aA, aB, U, V, q, aC, r, W, X, s, t int32
	var u, v, aD, aE, Y, Z, w, aF, aa, ab, ac, x, y, z, A, aG int32
	var aH, ad, ae, B, aI, af, ag, C, D, E, F, aJ, aK, ah, ai, G int32
	var H, e, I, aj, ak, al, aL, am, an, ao, ap, aq, J, ar, as, at int32
	var au, aM, av, K, L, aw, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if N == 2 {
		goto i
	}
	k = N
j:
	if k == 3 {
		goto k
	}
	r = k
l:
	if r == 4 {
		goto m
	}
	aa = r
n:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8525313
	if ab == ac {
		goto o
	}
	x = ab
	y = ac
	z = 6
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	A = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[43]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+uint32(_consts[43]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto p
	}
	B = ad - ae
c:
	if B == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aI != 6 {
		goto b
	}
	af = l0 + 16
	ag = 8422656
	if af == ag {
		goto s
	}
	C = af
	D = ag
	E = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[43]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[43]))))
	if ah == ai {
		C = C + F
		D = D + F
		E = E - F
		goto t
	}
	G = ah - ai
d:
	if G == 0 {
		c = d
		goto a
	}
b:
	H = l0 + 16
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H + 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	aj = I & 255
	if base.B2i32(aj == 32)|base.B2i32(4294967290 < uint32(I-14)) != 0 {
		H = e
		goto v
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto e
	default:
	case 2:
		goto w
	}
	am = e - 1
	an = I
	ao = ak
x:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto y
	}
	K = ap
z:
	if ao != 0 {
		goto A
	}
	L = K
B:
	if 2 < uint32(L&255) {
		goto C
	}
	aw = L
D:
	c = aw
a:
	m.StepsLeft = a
	return c & 255
i:
	O = l0 + 16
	P = 8591684
	if O == P {
		goto E
	}
	f = O
	g = P
	h = 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto G
	}
	i = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[43]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[43]))))
	if Q == R {
		f = f + i
		g = g + i
		h = h - i
		goto F
	}
	j = Q - R
f:
	if j == 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = az
	goto j
E:
	j = 0
	goto f
G:
	j = 0
	goto f
k:
	S = l0 + 16
	T = 8496781
	if S == T {
		goto H
	}
	l = S
	n = T
	o = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto J
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[43]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[43]))))
	if U == V {
		l = l + p
		n = n + p
		o = o - p
		goto I
	}
	q = U - V
g:
	if q == 0 {
		c = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = aC
	goto l
H:
	q = 0
	goto g
J:
	q = 0
	goto g
m:
	W = l0 + 16
	X = 8660671
	if W == X {
		goto K
	}
	s = W
	t = X
	u = 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto M
	}
	v = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[43]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[43]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto L
	}
	w = Y - Z
h:
	if w == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aa = aF
	goto n
K:
	w = 0
	goto h
M:
	w = 0
	goto h
o:
	B = 0
	goto c
q:
	B = 0
	goto c
r:
	c = 2
	goto a
s:
	G = 0
	goto d
u:
	G = 0
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	am = e
	an = aL
	ao = al
	goto x
w:
	al = 0
	goto e
y:
	J = am + 1
	ar = aq
	as = ap
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 10
	au = as*at - ar
	aM = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	av = aM - 48
	if uint32(av) < uint32(at) {
		J = J + 1
		ar = av
		as = au
		goto N
	}
	K = au
	goto z
A:
	L = 0 - K
	goto B
C:
	aw = 1
	goto D
}
func Fn23584(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, j, k, b, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	d = 53
	j = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	b = 7
	p = base.I32_rem_u_s(k+6, b)
	q = base.I32_div_u_s(j-p+b, b)
	e = k - j
	r = base.I32_rem_u_s(e+369, b)
	f = q + base.B2i32(uint32(r) < 3)
	if f != d {
		goto d
	}
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w - 3 {
	case 0:
		goto e
	case 1:
		a = d
		goto a
	default:
	}
b:
	a = 1
a:
	return a
d:
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s - 4 {
	case 0:
	case 1:
		goto f
	default:
		a = g
		goto a
	}
c:
	return 53
f:
	t = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto c
	}
	if u != 0 {
		a = g
		goto a
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto b
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if base.B2i32(x == 0)|y != 0 {
		a = d
		goto a
	}
	goto b
g:
	i = h - 2000
	goto h
}
func Fn23669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, x, e, y, z, n, f, c, o, A, B, g int32
	var C, h, p, D, q, r, s, t, u, v, w, E int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto c
	}
	u = i
	v = 32
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | v
	m.StepsLeft = b
	return u
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto e
	}
	n = l2
	f = k
	c = 0
f:
	if base.B2i32(f == 0)|base.B2i32(1 < uint32(n)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		r = g
		s = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(D)
	q = c + p
h:
	m.StepsLeft = b
	return q
b:
	if r != 0 {
		goto i
	}
	t = 16
j:
	u = s
	v = t
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e <= 0 {
		r = e
		s = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - e
	f = z
	c = e
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	q = c
	goto h
i:
	t = 32
	goto j
}
func Fn23732(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn23923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, d, j, k, l, a, n, f, o, p, q, e, r, g, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn16610(m, 0)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn20144(m, l0, d+12)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		e = 4876
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[126]))))
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[127]))))
	e = a&31 + q<<2
a:
	r = int32(*(*uint16)(unsafe.Add(c, uint32(e<<1)+uint32(_consts[127]))))
	if r&31 == l2 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = h
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[127]))))
	e = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[127]))))
	e = a&31 + o<<2
	goto a
i:
	f = 640
	goto j
f:
	g = 3
	goto g
}
func Fn23924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var j, d, k, l, n, a, o, f, p, q, r, e, g, s, h, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn16610(m, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn20144(m, l0, d+12)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		e = 4876
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[126]))))
	r = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[127]))))
	e = a&31 + r<<2
a:
	g = 1
	s = int32(*(*uint16)(unsafe.Add(c, uint32(e<<(uint(g)%32))+uint32(_consts[127]))))
	if int32(uint32(l2)>>(uint(s)%32))&g != 0 {
		goto f
	}
	h = 2
g:
	i = h
h:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = i
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	i = 1
	goto h
d:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[127]))))
	e = a&31 + o<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[127]))))
	e = a&31 + p<<2
	goto a
i:
	f = 640
	goto j
f:
	h = 3
	goto g
}
func Fn23926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, e, d, f, g, n, o, p, q, r, s int32
	var t, u int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	k = Fn20312(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = l0
	d = l1 - 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) <= uint32(l4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	m.StepsLeft = c - 1
	Fn20559(m, g, l3, l2)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	m.StepsLeft = c - 1
	r = Fn20312(m, l2, b+12, b+8, d)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
f:
	e = e + 4
	d = d - 1
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto f
}
func Fn23935(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, z, e, A, B, j, k, C, f, g, l, n, o, D int32
	var p, q, r, s, t, u, v, E, F, d, w, G, H, x, I, J int32
	var y int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn708(m, e, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	p = e
	q = j
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn20612(m, d, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	d = F
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		s = i
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 1 {
		d = c
		goto b
	}
	g = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn708(m, g, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = g
	q = n
	r = 5
	goto f
e:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = B
	goto c
h:
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	x = Fn20648(m, l2, f+16, H, w)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	J = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if J&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto i
k:
	y = 6
	goto l
}
func Fn23995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, o, p, f, i, q, r, c, s, t, u, j, k, v int32
	var w, g, x, l, y, n, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3773(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 46101488
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 7 {
		goto f
	}
	k = l3
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4697(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	if h == 2 {
		goto h
	}
	e = l0 + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 10 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	c = p + 8
	goto a
h:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = q + 8
	goto a
c:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto i
	}
	j = l2
j:
	k = j
	goto g
i:
	j = l3
	goto j
}
