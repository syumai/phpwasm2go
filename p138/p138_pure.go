package p138

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p132"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, e, k, f, g, l int32
	var n int64
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if 0 <= h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c) < 2147483639 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn26038(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b
	return l0
c:
	if uint32(c) <= 10 {
		goto e
	}
	d = c & 2147483640
	m.StepsLeft = b - 1
	e = Fn26055(m, d+8)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - 2147483640
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = e
f:
	g = c + 1
	if g != 0 {
		goto g
	}
h:
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(c)
	f = l0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, f, j, g)
	goto h
}
func Fn103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, j, k, l, e, n, o, p, q, r, s int32
	f = m.G0
	c = f - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	m.StepsLeft = b - 1
	h = Fn9652(m, g, 8389552, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto d
	}
	e = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn101(m, e, d+16, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	q = Fn122(m, l1, p, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12037(m, c+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn101(m, l1, d+16, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
}
func Fn134(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, i, e, f, l, n, o, p, d, j, g, h, q, r, s int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.StepsLeft = a
	return
d:
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	e = i
	f = c + i<<4 - 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12037(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = e - 1
	f = f - 16
	goto g
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	g = j
	h = d + j<<4 - 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < g {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto e
i:
	m.StepsLeft = a - 1
	Fn12037(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = g - 1
	h = h - 16
	goto h
}
func Fn164(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, d int32
	var o, p int64
	e = m.G0
	b = e - 48
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	m.StepsLeft = c - 1
	h = Fn10208(m, 75552032, 75552080)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		d = 0
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 4 {
		goto c
	}
	m.StepsLeft = c - 1
	l = Fn11857(m, b, 0)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k
	goto b
}
func Fn172(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, q, r, j, s, t, k, l, d, e, u, f, g, n, v int32
	var h, o, p, w, x int32
	i = 0
	m.StepsLeft = b - 1
	c = Fn9583(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	j = Fn160(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = k
	d = i
	e = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l) {
		goto c
	}
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = u + d
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 4
	v = *(*int32)(unsafe.Add(a, uint32(f+n)))
	h = d + j
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(f+o)))
	*(*int32)(unsafe.Add(a, uint32(h+o))) = p
	*(*int32)(unsafe.Add(a, uint32(h+n))) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if p&65280 != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = x
	d = d + 16
	e = e + 1
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto e
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, e, i, j, k, d, f, l, n, o, p, q, r, s int32
	_ = p
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 7 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn26379(m, l1, 75662168)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	Fn170(m, r, 8466744, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(e)+8))
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e)+20))
	d = j
	f = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if l != 0 {
		goto f
	}
g:
	d = d + (i<<1&8 ^ 24)
	f = f - 1
	goto e
f:
	m.StepsLeft = a - 1
	Fn177(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	m.StepsLeft = a - 1
	p = Fn7370(m, l1, 51, c+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, j, h, k, c, l, n, o, p, i, q, d, r, s int32
	var t, u, v, w int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn182(m, 8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	c = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(h+k<<5) {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(f)+8))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(i+q<<5) {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn215(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
a:
	m.StepsLeft = a
	return 0
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn197(m, f, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn214(m, g, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = c + 32
	goto d
g:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if r == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn197(m, e, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn214(m, g, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = d + 32
	goto f
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, c, o, g, p, h, i, q, e, r, f, j, s int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn240(m, l0, k+l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + l1
	d = l1
	c = l1<<4 + l2 - 16
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			g = 1
			p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			h = (o - g) & (p - g)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
			i = 4
			q = *(*int32)(unsafe.Add(a, uint32(c+i)))
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			r = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = r + h<<(uint(i)%32)
			j = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
			*(*int32)(unsafe.Add(a, uint32(f))) = e
			if j&65280 != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
			} else {
			}
			d = d - 1
			c = c - 16
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, o, p, g, h, i, q, r, c, d, s, t, e, u int32
	var v, w, j, x, k int32
	_ = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn11441(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	if h < g {
		goto d
	}
	i = h
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = i
	d = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = t + d&(q-1)<<4
	m.StepsLeft = b - 1
	u = Fn11486(m, s, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w != 0 {
		goto g
	}
h:
	k = 1
	c = c - k
	d = d + k
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	l = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = l
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	i = g
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
	goto h
}
func Fn283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, R, S, s, T, U, V, W, X, Y, t, Z, c, u int32
	var l, v, w, x, y, z, n, aa, ab, A, B, C, ac, ad, D, o int32
	var E, F, f, h, G, ae, i, e, j, H, p, q, g, af, ag, ah int32
	var I, ai, aj, ak, al, J, am, K, L, k, r, an, ao, N, ap, O int32
	var aq int32
	var ar, as, at, au int64
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	m.StepsLeft = b - 1
	R = Fn9652(m, Q, 8638088, d+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V-8)))
	m.StepsLeft = b - 1
	Fn232(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 8
	Z = *(*int32)(unsafe.Add(a, uint32(Y-t)))
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(t) <= uint32(u) {
		goto f
	}
	n = 8
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aa) < uint32(n) {
		goto h
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn170(m, T, 8612598, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	l = 1
	v = u - l
	w = int32(uint32(v)>>(uint(l)%32)) | v
	x = int32(uint32(w)>>2) | w
	y = int32(uint32(x)>>4) | x
	z = int32(uint32(y)>>8) | y
	n = int32(uint32(z)>>16) | z + l
	goto g
h:
	m.StepsLeft = b - 1
	Fn198(m, c, n)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = B << 2
	if C != 0 {
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto k
	}
	o = B - 1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != D {
		goto l
	}
	k = E + 28
	r = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(k-16)))
	N = an + ao&o<<2
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	*(*int32)(unsafe.Add(a, uint32(N))) = r
	O = r + 1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(O) < uint32(aq) {
		k = k + 32
		r = O
		goto m
	}
c:
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, ac, int32(255), C)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
l:
	f = E
	h = A
	G = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ae == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = ak + al&o<<2
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = am
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	K = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(K) < uint32(L) {
		f = f + 32
		h = K
		G = L
		goto n
	}
	goto c
o:
	i = f
	e = f
	j = h
	H = G
	p = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 1
	if !(uint32(q) < uint32(H)) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		goto c
	}
	g = i + 32
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+40))))
	if af == 0 {
		i = g
		p = q
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = ag + ah&o<<2
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = g
	e = e + 32
	j = j + 1
	H = aj
	p = q
	goto d
}
func Fn288(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, k, l, n, o, p, d, q, e, r, g, s int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	j = Fn9652(m, i, 8389532, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	d = Fn219(m, n, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn334(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, d, o, p, f, q, r, s, t, e int32
	var u, v, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn9652(m, i, 8389961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l-8)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(o == 7) == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	f = Fn234(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn256(m, f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = f
g:
	if e != 0 {
		goto h
	}
	g = 1
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto d
b:
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	Fn170(m, s, 8466744, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	goto g
e:
	m.StepsLeft = a - 1
	p = Fn26379(m, d, 75662168)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	goto f
h:
	m.StepsLeft = a - 1
	u = Fn467(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	g = 776
	goto i
}
func Fn376(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, d, o, p, f, q, r, s, t, e int32
	var u, v, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn9652(m, i, 8389961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l-8)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(o == 7) == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	f = Fn216(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn263(m, f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = f
g:
	if e != 0 {
		goto h
	}
	g = 1
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto d
b:
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	Fn170(m, s, 8466744, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	goto g
e:
	m.StepsLeft = a - 1
	p = Fn26379(m, d, 75662168)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	goto f
h:
	m.StepsLeft = a - 1
	u = Fn472(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	g = 776
	goto i
}
func Fn447(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, d, p, e int32
	var q, r int64
	f = m.G0
	b = f - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn10208(m, 75552032, 75552080)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	e = 0
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		goto d
	}
	m.StepsLeft = c - 1
	n = Fn11857(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
e:
	m.StepsLeft = c - 1
	Fn12037(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
	goto e
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, d int32
	var e, u int64
	_ = q
	f = m.G0
	c = f - 32
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	h = Fn605(m, l2, c+12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	k = Fn670(m, l2, j, base.B2i32(g == 20), c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if n == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	q = Fn11487(m, p, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9679(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	d = -1
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	d = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn721(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, g, o, p, h, q, r, s, i, j, t, k, d, u int32
	var v, w, x, e, y, z int32
	var A, B, f int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch n - 1 {
	case 0, 1, 2, 4:
		goto d
	case 3:
		goto e
	case 5:
		goto f
	default:
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto g
	}
	k = l0
	d = i
h:
	if d == 0 {
		goto i
	}
	if d == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	x = Fn9610(m, d)
	a = m.M
	b = m.StepsLeft
	e = x
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn12114(m, 8611153, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
k:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(z)
	f = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(s == 0))
	B = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	f = B
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 1 {
		goto l
	}
	h = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	A = Fn26268(m, q+16, 0, 10)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = A
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto k
l:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = base.B2i32(p == 48)
	goto m
b:
	m.StepsLeft = b
	return 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	d = t
	goto h
i:
	e = 8631125
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = w + 16
	goto a
}
func Fn735(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, k, c, l, n, f, o, e, p, g, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn736(m, j+-64)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if f&65280 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	m.StepsLeft = b
	return
}
func Fn1067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, f, k, e, l, g, n int32
	m.StepsLeft = b - 1
	d = Fn1064(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if i != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if f&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return
}
func Fn1068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, f, k, e, l, g, n int32
	m.StepsLeft = b - 1
	d = Fn1064(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if f&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return
}
func Fn1410(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, b, j, k, d, f, l, n, s, g, t, u, e, o, h, p int32
	var q, v, i, w int32
	r = m.G0
	b = r - 32
	m.G0 = b
	j = b + 20
	if l1 < 0 {
		k = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+20)) = uint8(k)
		d = k - l1
		f = b + 19
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = 10
			n = base.I32_div_u_s(d, l)
			s = d - n*l | 48
			*(*uint8)(unsafe.Add(c, uint32(f))) = uint8(s)
			g = f - 1
			if 9 < uint32(d) {
				d = n
				f = g
				continue
			}
			break
			break
		}
		t = 45
		*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(t)
		i = g
	} else {
		u = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+20)) = uint8(u)
		e = l1
		o = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = o - 1
			p = 10
			q = base.I32_div_u_s(e, p)
			v = e - q*p | 48
			*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(v)
			if 9 < uint32(e) {
				e = q
				o = h
				continue
			}
			break
			break
		}
		i = h
	}
	m.StepsLeft = a - 1
	Fn1407(m, l0, i, j-i)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
}
func Fn1495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var D, c, E, g, h, i, j, S, T, F, G, k, H, I, l, n int32
	var o, p, U, V, J, K, q, W, r, s, d, L, t, u, v, w int32
	var X, Y, N, O, x, Z, P, y, z, A, B, aa, ab, Q, R, C int32
	var e, f int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D != 4 {
		r = D
		goto c
	}
	c = l1 + 16
	E = 8878627
	if c == E {
		goto h
	}
	g = c
	h = E
	i = 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))))
	if F == G {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = F - G
d:
	if k == 0 {
		e = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if H != 4 {
		r = H
		goto c
	}
	I = 8910536
	if c == I {
		goto k
	}
	l = c
	n = I
	o = 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto m
	}
	p = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))))
	if J == K {
		l = l + p
		n = n + p
		o = o - p
		goto l
	}
	q = J - K
e:
	if q == 0 {
		e = 2
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = W
c:
	s = 0
	if r != 5 {
		f = s
		goto b
	}
	d = l1 + 16
	L = 8878632
	if d == L {
		goto n
	}
	t = d
	u = L
	v = 5
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	w = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))))
	if N == O {
		t = t + w
		u = u + w
		v = v - w
		goto o
	}
	x = N - O
f:
	if x == 0 {
		e = 3
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != 5 {
		f = s
		goto b
	}
	P = 8910562
	if d == P {
		goto q
	}
	y = d
	z = P
	A = 5
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto s
	}
	B = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))))
	if Q == R {
		y = y + B
		z = z + B
		A = A - B
		goto r
	}
	C = Q - R
g:
	if C != 0 {
		f = s
		goto b
	}
	e = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = 1
b:
	m.StepsLeft = b
	return f
h:
	k = 0
	goto d
j:
	k = 0
	goto d
k:
	q = 0
	goto e
m:
	q = 0
	goto e
n:
	x = 0
	goto f
p:
	x = 0
	goto f
q:
	C = 0
	goto g
s:
	C = 0
	goto g
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, c, f, s, g, t, d, u, v, h, i, w, j, k, l int32
	var n, o, x, p, y, z, q int32
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		p = i
		goto b
	}
	j = d
	k = 9
	l = h
	n = 4
e:
	o = 0
	m.StepsLeft = a - 1
	Fn9615(m, k, l, o, n, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = o
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return q
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	y = Fn1420(m, l2, 8892365, 8855337, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = y
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	p = v
	goto b
}
func Fn1888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, g, s, h, t, d, u, v, i, j, w, k, l, n int32
	var o, x, e, y, p, q, z, A, B, C int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != g {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9632(m, d, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = d
	l = 9
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	if p != 0 {
		goto g
	}
	q = 10714564
h:
	m.StepsLeft = a - 1
	z = Fn2032(m, e+16, y, c+12, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1889(m, l1, z, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
g:
	q = p
	goto h
}
func Fn1892(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, k, l, n, o, p, q, r, s, d, t int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if i == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn9653(m, h, e, 8519896, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	q = Fn1893(m, n, o, p, 0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
	goto g
}
func Fn1903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, f, g, h, q, r, s int32
	var t, u, v, w, x, y int32
	_ = u
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn9653(m, j, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	g = f - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1867(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	u = Fn9661(m, l1, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1904(m, w-24, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, f, p, g, q, d, r, s, h, t, u, i, j, k int32
	var l, v, w, n, x, y, z int32
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != f {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn9639(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	i = d
	j = 9
	k = h
e:
	l = 0
	m.StepsLeft = a - 1
	Fn9615(m, j, k, l, l, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn1800(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1919(m, c+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = e
		j = f
		k = e
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	goto b
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn2035(m, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966785
	m.StepsLeft = b - 1
	q = Fn9584(m, 8790495)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+12))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn2035(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn9584(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn2048(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, g, r, s, t, u, v, d, A, e, f, h, i, w int32
	var j, k, l, n, B, C, x, y, o, z, D int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	g = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = g - 32
	if int32(1)<<(uint(r)%32)&201388801 != 0 {
		goto e
	}
	s = 0
f:
	t = 0
	if s|(base.B2i32(g == t)|base.B2i32(g == 9)) == t {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	d = Fn9583(m, v, c+v)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	e = 10351088
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	h = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn26287(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto l
	}
	if uint32(h) < uint32(i) {
		goto m
	}
	w = i
n:
	j = d
	k = f
	l = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto p
	}
	n = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[10]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[10]))))
	if x == y {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = x - y
b:
	if o == 0 {
		z = e
		goto c
	}
	e = e + 12
	goto j
e:
	s = base.B2i32(uint32(r) <= 27)
	goto f
g:
	u = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + u
	c = c + u
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, d, p, c)
	goto i
q:
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
c:
	goto q
k:
	z = 0
	goto c
l:
	o = 0
	goto b
m:
	w = h
	goto n
p:
	o = h - i
	goto b
}
func Fn2104(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, g, h, l, i, f, n, j, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if 246 <= uint32((e-58)&255) {
		goto c
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -9999999
e:
	m.StepsLeft = a - 1
	f = Fn9583(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = c - 1
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	q = Fn26269(m, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	c = 1
	g = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((g-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	h = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = c + 1
	g = l
	goto h
d:
	i = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	d = i
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, f, d, j)
	goto g
}
func Fn2116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, k, l, n, d, o, f, p, q, r int32
	var g int64
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn9651(m, 75554212)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[14])) = g
	*(*int64)(unsafe.Add(a, _consts[11])) = g
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn11809(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11809(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2232(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, i, j, k, e, d, f, l, n, g, o, p int32
	h = m.G0
	a = h - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 9104388
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	m.StepsLeft = c - 1
	j = Fn9652(m, i, 9051976, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if base.B2i32(e == d)|base.B2i32(d <= f) == d {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	m.StepsLeft = c - 1
	g = Fn2291(m, n, 0, e, f, 1)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn2175(m, l1, g, 1)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn9622(m, 2, 8656767, 0)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, e, o, p, q, r, s, d, t, u, f, v, c int32
	var g, w, h, x, i, y int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 8 {
		goto d
	}
	e = 0
e:
	if e != 0 {
		goto f
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn11866(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	e = base.B2i32(l == n)
	goto e
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b - 1
	g = Fn2279(m, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return g
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&64 != 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	c = d
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn2298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, d, i, e, j int32
	var f int64
	if l1 == 0 {
		b = 0
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		b = g & 983047
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	if base.B2i32(1 < uint32(b-6))&base.B2i32(2 <= uint32(b-65539)) == c {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 9
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 73014444048
		h = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(base.B2i32(b == 65539))
		d = base.B2i32(b == 7)
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(base.B2i32(b == 65540))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		return
	}
	if l1 == 0 {
		e = 0
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = i
	}
	if e == 1018 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 9
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 73014444048
		j = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	} else {
	}
	return
}
func Fn2430(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, k, e, l, f, j, n, g, o, h, p, q, r, s int32
	var t, u, v int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = 11
	m.StepsLeft = a - 1
	k = Fn2384(m, i, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn26300(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn2384(m, i, e)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn26301(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
c:
	j = 10
	m.StepsLeft = a - 1
	n = Fn2384(m, j, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn26300(m, n+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn2384(m, j, g)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn26301(m, g)
	b = m.M
	a = m.StepsLeft
	h = 0
e:
	m.StepsLeft = a - 1
	Fn7957(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8798743
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8434438
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8603869
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn26301(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8604070
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn26301(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8607675
	*(*int32)(unsafe.Add(b, uint32(c))) = 8434268
	m.StepsLeft = a - 1
	Fn7960(m, 2, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7959(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9214(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	f = e
	goto c
d:
	h = g
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn2443(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, e, n, o, f, p, q, g, h, i, r, s int32
	var t, u, v, w int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 72
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(d-36)))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11733(m, d-32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = d - 68
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn14153(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn13996(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn2442(m, e, i, 8530650, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	f = 0
	m.StepsLeft = a - 1
	Fn12112(m, f, 8642443, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(w)
	goto f
}
func Fn2511(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, d, s, t, e int32
	var u, f int32
	g = *(*int32)(unsafe.Add(b, _consts[16]))
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	if h != 1 {
		f = 0
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if i != 7 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	c = Fn11434(m, o, 8902848, 20)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p != 6 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r + 16
	m.StepsLeft = a - 1
	s = Fn26296(m, d, 8570065)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn26296(m, d, 8688334)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	e = 15
i:
	*(*int32)(unsafe.Add(b, _consts[16])) = e
a:
	u = *(*int32)(unsafe.Add(b, _consts[16]))
	f = u
c:
	m.StepsLeft = a
	return f
d:
	j = *(*int32)(unsafe.Add(b, _consts[20]))
	k = *(*int32)(unsafe.Add(b, uint32(j)+292))
	m.StepsLeft = a - 1
	l = Fn9963(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11862(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	e = 31
	goto i
}
func Fn2583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, h, q, d, r, s, i int32
	var t, u, v, w, x, y, z int32
	_, _ = v, y
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn11751(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn11466(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l0 - 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto b
	}
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	m.StepsLeft = b - 1
	v = Fn11470(m, e, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	y = Fn11477(m, e, 8726684, 5, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	h = Fn2651(m, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	d = h
	goto c
d:
	i = 6
	goto e
}
func Fn2628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, f, o, g, h, p, q, i, r, d, s, t int32
	var j, u, v, w, x int32
	_ = w
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = e - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+92))
	m.StepsLeft = b - 1
	w = Fn11470(m, f, v, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(e-8)))
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	i = Fn2651(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	d = i
	goto d
e:
	j = 6
	goto f
}
func Fn2675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, g, h, p, i, e, q, r, s, t, f, u, v, c, w int32
	var x, j, y, z, k, l, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 10 {
		goto d
	}
	i = l0
	e = g
e:
	if e == 0 {
		goto f
	}
	if e == 8 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn9610(m, e)
	a = m.M
	b = m.StepsLeft
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn9114(m, 0, 8192, 8695989, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v == 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	e = p
	goto e
f:
	f = 8631125
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = s + 16
	goto c
b:
	m.StepsLeft = b
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= 255 {
		goto i
	}
	if 4294967168 <= uint32(c) {
		goto j
	}
	if 0 <= c {
		goto k
	}
	if l4 != 0 {
		goto l
	}
	n = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto a
i:
	m.StepsLeft = b - 1
	w = m.T0[l2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto n
	}
	j = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
n:
	j = 3
	goto o
j:
	m.StepsLeft = b - 1
	y = m.T0[l2].(func(*base.Module, int32) int32)(m, c+256)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto p
	}
	k = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
p:
	k = 3
	goto q
k:
	if l3 != 0 {
		goto r
	}
	l = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
r:
	l = 3
	goto s
l:
	n = 3
	goto m
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, d, j, k, r, c, h, s, l, t, n, f, u, o, p int32
	var v, i, w, x, y, z, A, B, g, C, D int32
	e = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	c = r
b:
	h = 0
	if base.B2i32(c == h)|base.B2i32(l1 < h) == h {
		goto f
	}
	g = e
g:
	m.StepsLeft = b - 1
	Fn2736(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn2741(m, d+4, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		i = l
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch t - 9 {
	case 0, 4:
		goto i
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	A = Fn3228(m, c, i, w, x, y, d+12, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto e
	}
	f = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		f = o
		goto j
	}
e:
	p = 0
l:
	i = p
	goto d
k:
	p = f
	goto l
h:
	m.StepsLeft = b - 1
	Fn2742(m, l0, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, B, c, C, D, n, e, o, E, F, p, f, g, q, r int32
	var s, h, t, u, i, j, v, w, x, k, y, z, G, A, H, I int32
	var J, K int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		c = d
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	c = B
c:
	if c == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if D == 1 {
		goto f
	}
	n = l1
g:
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o)+24)))
	if E != 2 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if F == 3 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn12116(m, 8603574, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
f:
	n = 75663124
	goto g
a:
	A = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if A != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	J = Fn12620(m, e+16)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = J
	m.StepsLeft = a
	return 0
h:
	p = e + 16
	f = p
	g = 8995342
	q = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if r == s {
		goto l
	}
	u = r - s
m:
	if u == 0 {
		goto a
	}
	i = p
	j = 8991104
	v = 3
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w == x {
		goto o
	}
	z = w - x
p:
	if z == 0 {
		goto a
	}
	goto i
l:
	h = 1
	t = q - h
	if t != 0 {
		f = f + h
		g = g + h
		q = t
		goto k
	}
	u = 0
	goto m
o:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto n
	}
	z = 0
	goto p
j:
	H = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2868(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, d, i, n, b, o, f, j, p, g, q, r, k, l int32
	var s int64
	e = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	if l0 == e {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	b = n
a:
	if b == 0 {
		goto b
	}
	f = h + -60
	j = 0
	base.MemoryFill(m, f, j, int32(60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	m.StepsLeft = c - 1
	g = Fn2861(m, l0, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	if g != 0 {
		goto d
	}
e:
	l = -1
f:
	m.G0 = d - -64
	m.StepsLeft = c
	return l
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = e
	goto f
b:
	m.StepsLeft = c - 1
	Fn2687(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto e
	}
c:
	m.StepsLeft = c
	return 0
g:
	k = 6
	goto h
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, e, k, f, l, n, c, d, o, i, p, q, r int32
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	e = j
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn12485(m, e, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn26287(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, i, f, c)
	goto f
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, e, o, p, q, r, s, t int32
	var u, f, v, w int32
	_ = s
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	i = Fn9652(m, h, 8881084, c+16)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn9661(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn2731(m, e, u-16, f, v, f, 10866392)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	Fn9622(m, 1, 8657030, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, C, D, d, e, f, g, V, W, E, F, h, X, i, G, H int32
	var j, k, l, n, Y, Z, I, J, o, aa, p, K, L, q, r, s int32
	var t, ab, ac, N, O, u, ad, P, Q, R, S, v, w, x, y, ae int32
	var af, T, U, z, c, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 11 {
		goto g
	}
	i = B
h:
	if i == 10 {
		goto i
	}
	p = i
j:
	if p == 9 {
		goto k
	}
	P = p
l:
	Q = -1
	if P != 8 {
		A = Q
		goto b
	}
	R = l1 + 16
	S = 8761260
	if R == S {
		goto m
	}
	v = R
	w = S
	x = 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	y = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[5]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[5]))))
	if T == U {
		v = v + y
		w = w + y
		x = x - y
		goto n
	}
	z = T - U
c:
	if z != 0 {
		A = Q
		goto b
	}
	c = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	A = 0
b:
	m.StepsLeft = b
	return A
g:
	C = l1 + 16
	D = 8606675
	if C == D {
		goto p
	}
	d = C
	e = D
	f = 11
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto r
	}
	g = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[5]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))))
	if E == F {
		d = d + g
		e = e + g
		f = f - g
		goto q
	}
	h = E - F
d:
	if h == 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = X
	goto h
p:
	h = 0
	goto d
r:
	h = 0
	goto d
i:
	G = l1 + 16
	H = 8606664
	if G == H {
		goto s
	}
	j = G
	k = H
	l = 10
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto u
	}
	n = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	if I == J {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = I - J
e:
	if o == 0 {
		c = 2
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = aa
	goto j
s:
	o = 0
	goto e
u:
	o = 0
	goto e
k:
	K = l1 + 16
	L = 8761586
	if K == L {
		goto v
	}
	q = K
	r = L
	s = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto x
	}
	t = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))))
	if N == O {
		q = q + t
		r = r + t
		s = s - t
		goto w
	}
	u = N - O
f:
	if u == 0 {
		c = 3
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = ad
	goto l
v:
	u = 0
	goto f
x:
	u = 0
	goto f
m:
	z = 0
	goto c
o:
	z = 0
	goto c
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, f, n, o, p, g, h, i, q, r, s, t, j int32
	var k, u, v int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = g - 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = Fn2937(m, l2, t, e, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	if 4294967293 < uint32(k) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3184(m, j, l1, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn3007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, n, c, o, e, p, h, q, i, r, f, j, k, l, s int32
	var t, u, v, w, x, y int32
	_ = w
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	c = n
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+8))
	h = p + 1
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = h
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q == 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(i)+12))
	f = i + 16
	j = r
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = 0
	if base.B2i32(11 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&2054 == l) == l {
		goto h
	}
	m.StepsLeft = a - 1
	Fn12472(m, c, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 9104388
	j = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn3244(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	u = Fn12434(m, t, f, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn12446(m, c, u)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3030(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, C, s, D, t, d, c, E, F, e, G, u, v, i, j int32
	var w, x, H, I, y, f, z, g, A, J, k, B, K, l, n, o int32
	var p, q, L, N int32
	h = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[23]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	k = c
g:
	B = 1
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = d
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn9615(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn3031(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = a
	return
e:
	s = 1
	m.StepsLeft = a - 1
	Fn9614(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = h
		p = h
		q = t
		goto c
	}
d:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if e == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto j
	}
	g = z
b:
	A = g
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[23]))
	k = J
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		g = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	g = x
	goto b
l:
	A = 0
	goto k
h:
	l = B
	n = 9
	o = d
	p = h
	q = 18
	goto c
}
func Fn3091(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, l, e, f, n, o, p, q int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	m.StepsLeft = c - 1
	i = Fn9652(m, h, 8870500, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if n != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn2733(m, d, o, p, l1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, c, l, n, g, o, d, e, p, i, j int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 3 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn26287(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9575(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	Fn2687(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, i, g, d)
	goto g
}
func Fn3190(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _, _ = j, y, A
	m.StepsLeft = a - 1
	Fn11815(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 - 16
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch g - 9 {
	case 0, 4:
		goto d
	default:
	case 3:
		goto e
	}
	m.StepsLeft = a - 1
	Fn2157(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	y = Fn2126(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn2127(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	h = Fn2126(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2127(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+52))
	q = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+56))
	t = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, S, T, H, h, U, s, i, V, W, t, j, X, Y, k int32
	var u, I, d, e, v, Z, J, l, w, aa, ab, n, x, ac, ad, f int32
	var y, z, K, ae, af, A, B, L, ag, ah, C, ai, D, g, E, aj int32
	var N, o, F, ak, al, p, G, am, an, q, ao, O, P, ap, r, aq int32
	var ar, Q int32
	_ = ai
	R = m.G0
	c = R - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn3277(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto l
	}
	if l2 < 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(T) <= uint32(l2) {
		goto e
	}
	H = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if U&4 != 0 {
		goto m
	}
	t = 8
	j = H
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+t))))
	if Y != 0 {
		goto o
	}
	t = t + 24
	j = j + 1
	goto n
l:
	m.StepsLeft = a
	return
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
p:
	u = l2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < u {
		goto r
	}
	ai = 0
	D = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if uint32(g) < uint32(D) {
		goto s
	}
	E = g
t:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = aj & 4
	if N != 0 {
		goto u
	}
	p = g
	G = g*24 + 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == E {
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+G))))
	if an != 0 {
		q = p
		goto g
	}
	p = p + 1
	G = G + 24
	goto v
a:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = k
	goto p
m:
	s = 8
	i = H
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+s))))
	if W == 0 {
		s = s + 16
		i = i + 1
		goto w
	}
	k = i
	goto a
o:
	k = j
	goto a
r:
	I = c + 12
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(e) < uint32(d) {
		goto x
	}
	v = e
y:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	J = Z & 4
	if J != 0 {
		goto z
	}
	n = e
	x = e*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == v {
		goto c
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+x))))
	if ad != 0 {
		f = n
		goto h
	}
	n = n + 1
	x = x + 24
	goto A
i:
	u = u - 1
	goto q
x:
	v = d
	goto y
c:
	goto i
h:
	if uint32(d) <= uint32(f) {
		goto c
	}
	if J != 0 {
		goto B
	}
	A = f
	B = f*24 + 32
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == d-1 {
		goto j
	}
	L = A + 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag+B))))
	if ah == 0 {
		A = L
		B = B + 24
		goto C
	}
	C = L
k:
	*(*int32)(unsafe.Add(b, uint32(I))) = C
	goto i
z:
	l = e
	w = e<<4 | 8
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == v {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa+w))))
	if ab != 0 {
		f = l
		goto h
	}
	l = l + 1
	w = w + 16
	goto D
j:
	C = d
	goto k
B:
	y = f
	z = f<<4 + 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == d-1 {
		goto j
	}
	K = y + 1
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+z))))
	if af == 0 {
		y = K
		z = z + 16
		goto E
	}
	C = K
	goto k
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r)+4)))
	if aq&64 != 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(r))) = ar + 1
	Q = 262
G:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = Q
	goto f
s:
	E = D
	goto t
b:
	goto d
g:
	if uint32(D) <= uint32(q) {
		goto b
	}
	if N != 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	O = ao + q*24
	P = *(*int32)(unsafe.Add(b, uint32(O)+20))
	if P != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(b, uint32(O)+16))
	*(*int32)(unsafe.Add(b, 0)) = ap
J:
	goto d
u:
	o = g
	F = g<<4 | 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == E {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+F))))
	if al != 0 {
		q = o
		goto g
	}
	o = o + 1
	F = F + 16
	goto K
H:
	*(*int32)(unsafe.Add(b, 0)) = q
	goto J
I:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = P
	goto d
F:
	Q = 6
	goto G
}
func Fn3280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, j, k, l, n, f, o, g, c, d, p, h, q, r, s int32
	var t int32
	i = m.G0
	e = i - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn12483(m, k, 8485551, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn3272(m, l, e+15)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	g = 9104388
d:
	m.StepsLeft = a - 1
	c = Fn26287(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if r == 1 {
		goto g
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	g = f
	goto d
e:
	base.MemoryCopy(m, h, g, c)
	goto f
g:
	s = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3283(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, H, u, I, d, J, v, w, K, x, e, y, L, N, i int32
	var j, k, l, O, c, P, n, Q, z, R, S, o, p, T, A, q int32
	var B, f, g, U, C, V, W, D, r, E, s, F, G int32
	_ = R
	h = 0
	t = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != t {
		goto g
	}
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x != 0 {
		e = x
		goto c
	}
	c = 0
i:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = P - 72
	m.StepsLeft = a - 1
	Fn3277(m, n)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto j
	}
	o = z
k:
	p = *(*int32)(unsafe.Add(b, uint32(n)+16))
	T = *(*int32)(unsafe.Add(b, uint32(n)+12))
	A = *(*int32)(unsafe.Add(b, uint32(p+(T|o)<<2)))
	if A == -1 {
		goto d
	}
	q = A + p
	B = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if B == c {
		s = q
		goto e
	}
	f = q
	g = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(U != o) != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)+12))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != V {
		goto f
	}
	m.StepsLeft = a - 1
	W = Fn26274(m, g+16, c+16, C)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		s = f
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if D == -1 {
		goto d
	}
	r = D + p
	E = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if E != c {
		f = r
		g = E
		goto l
	}
	s = r
e:
	F = s
m:
	if F != 0 {
		goto n
	}
	G = 2
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9615(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	u = 1
	m.StepsLeft = a - 1
	Fn9614(m, u, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = t
		j = h
		k = h
		l = h
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	y = 16
	L = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	N = Fn26287(m, e+y)
	b = m.M
	a = m.StepsLeft
	if L == N {
		c = e
		goto i
	}
	i = 9
	j = d
	k = 1
	l = y
	goto b
h:
	v = 1
	m.StepsLeft = a - 1
	w = Fn9632(m, d, v)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto c
	}
	i = 9
	j = d
	k = v
	l = 16
	goto b
j:
	m.StepsLeft = a - 1
	R = Fn11997(m, c)
	b = m.M
	a = m.StepsLeft
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = S
	goto k
d:
	F = 0
	goto m
n:
	G = 3
	goto o
}
func Fn3284(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, j, k, q, r, s, f, t, g, h, u int32
	var i, v, l, w, x int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if o&8 != 0 {
		goto c
	}
	j = l0 + 48
	if d != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a - 1
	q = Fn3285(m, k, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = s - 72
	m.StepsLeft = a - 1
	Fn3277(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if v&64 != 0 {
		goto h
	}
	l = 262
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	w = Fn11469(m, f, i, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = g - 1
	h = h + 16
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn9615(m, 10, d, e, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	k = j
	goto e
g:
	m.StepsLeft = a - 1
	Fn3286(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	l = 6
	goto i
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, k, g, l, n, h, i, o, f, e, p, q, r, s int32
	_ = r
	d = m.G0
	c = d + -64
	m.G0 = c
	j = 29550
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	g = Fn9305(m, d+-48|2, 30, 8422628, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(l4))) = n + 1
	h = d + -48
	i = g + 2
	m.StepsLeft = a - 1
	o = Fn11434(m, l1, h, i)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto b
	}
	f = g + 3
	m.StepsLeft = a - 1
	e = Fn9575(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn3314(m, l0, e, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	r = Fn11476(m, l1, e, i, d+-16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, e, h, f)
	goto d
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, r, j, s, e, g, t, h, f, k, l, n, u, o, p int32
	var v, d, i, w, x, y, z, A, B, C, D, E, F, G, H int32
	m.StepsLeft = a - 1
	c = Fn3360(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = l1 - 1
	m.StepsLeft = a - 1
	g = Fn3334(m, l0, e, l2, c+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	if l0 == h {
		d = h
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f <= 0 {
		d = h
		goto c
	}
	k = 1
	l = f - k
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != k {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	p = n + l<<2
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = v
c:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	A = Fn26287(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn3336(m, c, z, l0, g, e, i, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13178(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3335(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	F = Fn13198(m, 9104388)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13180(m, l0, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn3328(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	j = 0
	m.StepsLeft = a - 1
	Fn12112(m, j, 8445661, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(b, uint32(n+f<<2-8)))
	o = u
	goto g
h:
	m.StepsLeft = a - 1
	Fn12114(m, 8662933, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13178(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3335(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, f, o, g, p, q, r, s, t int32
	var d, u, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(e)+20))
		if k == 0 {
			m.StepsLeft = b
			return 0
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b
		return n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2176
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
		g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		m.StepsLeft = b
		return p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	d = Fn3364(m, l0, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b
	return d
}
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, c, j, o, p, d, q, r, s, t, k, u, v, w, f int32
	var x, y, g, l, z, h, A, B, i int32
	_ = A
	e = 0
	n = m.G0
	c = n - 160
	m.G0 = c
	j = l1 + 16
	m.StepsLeft = a - 1
	o = Fn9464(m, j, c+156, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn9469(m, j, 8825884, 8, 0, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn9442(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	k = Fn3466(m, l0, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		h = k
		goto c
	}
	if l0 == 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if v&1 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	f = w
d:
	if l0 == 0 {
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if x&1 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = y
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	l = 0
	m.StepsLeft = a - 1
	Fn9114(m, l, 2, 8523405, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = l
c:
	m.StepsLeft = a - 1
	A = Fn9429(m, d, 3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = h
b:
	m.G0 = c + 160
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
f:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+33)))
	if t&64 != 0 {
		h = 8395509
		goto c
	}
	goto g
h:
	f = 28
	goto d
i:
	f = 0
	goto d
j:
	g = 8615078
	goto e
k:
	g = 0
	goto e
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, F, Y, aC, Z, q, aD, aa, G, d, aE, aF, aG, e, H int32
	var aH, aI, I, J, ab, aJ, ac, ad, ae, K, L, aK, N, af, r, aL int32
	var l, n, O, ag, s, ah, P, ai, aj, t, ak, Q, al, am, u, an int32
	var R, ao, ap, aq, f, g, o, h, aM, v, w, S, T, ar, U, as int32
	var at, V, x, y, z, i, j, k, A, B, au, av, W, aw, ax, ay int32
	var C, D, aN, az, aO, aA int32
	var aP, X, aB, aQ, aR, E int64
	_, _ = aF, aO
	c = m.G0
	p = c + -64
	m.G0 = p
	if l3&2 != 0 {
		goto g
	}
	X = l2
h:
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = X
	if 253402318799 < X {
		goto c
	}
	if l3&1 != 0 {
		goto i
	}
	q = c + -56
	aR = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	m.StepsLeft = b - 1
	aD = Fn26145(m, aR, q)
	a = m.M
	b = m.StepsLeft
	if aD < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 57621750
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	aa = q
k:
	G = aa
l:
	if G == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn26143(m, G, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto m
	}
	if d == 0 {
		goto c
	}
	aF = 9104337
	aG = m.G0
	e = aG - 32
	m.G0 = e
	H = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if H != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	aI = Fn26279(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	r = aI
d:
	m.G0 = e + 32
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(r-d+d))) = uint8(aL)
	aA = d
p:
	m.G0 = p - -64
	m.StepsLeft = b
	return aA
g:
	m.StepsLeft = b - 1
	Fn3471(m, c+-56, l2)
	a = m.M
	b = m.StepsLeft
	aP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	X = aP
	goto h
c:
	l = 9004922
	if l1 == 0 {
		goto q
	}
	n = l1 - 1
	if (l0^l)&3 != 0 {
		goto r
	}
	O = 0
	if 0|base.B2i32(n == O) == O {
		goto s
	}
	f = l
	g = n
	o = base.B2i32(n != O)
	h = l0
b:
	if o == 0 {
		C = f
		D = h
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(aM == 0)|base.B2i32(uint32(g) < 4) != 0 {
		x = f
		y = h
		z = g
		goto f
	}
	v = f
	w = h
	S = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = -2139062144
	if (16843008-T|T)&ar != ar {
		i = v
		j = w
		k = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	U = 4
	as = w + U
	at = v + U
	V = S - U
	if 3 < uint32(V) {
		v = at
		w = as
		S = V
		goto t
	}
	x = at
	y = as
	z = V
f:
	if z == 0 {
		C = x
		D = y
		goto e
	}
	i = x
	j = y
	k = z
a:
	A = i
	B = j
	au = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(av)
	if av == 0 {
		C = A
		D = B
		goto e
	}
	W = 1
	aw = B + W
	ax = A + W
	ay = au - W
	if ay != 0 {
		A = ax
		B = aw
		au = ay
		goto u
	}
	C = ax
	D = aw
e:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aN)
	az = C
v:
	m.StepsLeft = b - 1
	aO = Fn26287(m, az)
	a = m.M
	b = m.StepsLeft
	aA = l0
	goto p
i:
	F = c + -56
	aB = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	if 18310926899920143615 <= uint64(aB-67908586878892801) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[25])) = 61
	Z = 0
y:
	G = Z
	goto l
w:
	Y = 0
	m.StepsLeft = b - 1
	Fn26146(m, c+-24, c+-20, Y, c+-16)
	a = m.M
	b = m.StepsLeft
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(F)+36)))
	m.StepsLeft = b - 1
	aC = Fn26145(m, aB+aQ, F)
	a = m.M
	b = m.StepsLeft
	if Y <= aC {
		Z = F
		goto y
	}
	goto x
j:
	*(*int32)(unsafe.Add(a, _consts[25])) = 61
	aa = 0
	goto k
m:
	m.StepsLeft = b
	return 0
z:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	I = 9104338
	J = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = e + int32(uint32(J)>>3)&28
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = int32(int64(aJ) | int64(ac<<(uint(J)%32)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ad != 0 {
		I = I + ac
		J = ad
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		r = d
		goto d
	}
	K = d
	L = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(L)>>3)&28)))
	if int32(uint32(aK)>>(uint(L)%32))&1 != 0 {
		r = K
		goto d
	}
	N = K + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if af != 0 {
		K = N
		L = af
		goto B
	}
	r = N
	goto d
n:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aH != 0 {
		goto z
	}
	goto o
q:
	az = l
	goto v
r:
	x = l
	y = l0
	z = n
	goto f
s:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	if ag == 0 {
		goto C
	}
	s = l1 - 2
	ah = 0
	P = l0 + 1
	ai = 9004923
	if 0|base.B2i32(s == ah) != 0 {
		f = ai
		g = s
		o = base.B2i32(s != ah)
		h = P
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aj)
	if aj == 0 {
		i = ai
		j = P
		k = s
		goto a
	}
	t = l1 - 3
	ak = 0
	Q = l0 + 2
	al = 9004924
	if 1|base.B2i32(t == ak) != 0 {
		f = al
		g = t
		o = base.B2i32(t != ak)
		h = Q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(am)
	if am == 0 {
		i = al
		j = Q
		k = t
		goto a
	}
	u = l1 - 4
	an = 0
	R = l0 + 3
	ao = 9004925
	if 0|base.B2i32(u == an) != 0 {
		f = ao
		g = u
		o = base.B2i32(u != an)
		h = R
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ap)
	if ap == 0 {
		i = ao
		j = R
		k = u
		goto a
	}
	aq = l1 - 5
	f = 9004926
	g = aq
	o = base.B2i32(aq != 0)
	h = l0 + 4
	goto b
C:
	i = l
	j = l0
	k = n
	goto a
}
func Fn3549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, d, n, g, h, i, o, p, e, c, j, q, k, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	d = Fn9575(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = 16
	i = d + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = g
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(p) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e+(f+h)))))
	q = *(*int32)(unsafe.Add(a, uint32(l1+j<<2)))
	if q != 0 {
		goto d
	}
	k = c
e:
	e = e + 1
	c = k
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	k = c + 1
	goto e
}
func Fn3634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, C, s, D, t, h, c, E, F, d, G, u, v, i, j int32
	var w, x, H, I, y, e, z, f, A, J, k, B, K, l, n, o int32
	var p, q, L int32
	g = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto d
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[31]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto e
	}
	k = c
f:
	B = 1
	if k == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = h
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn9615(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	s = 1
	m.StepsLeft = a - 1
	Fn9614(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = g
		p = g
		q = t
		goto c
	}
h:
	m.StepsLeft = a
	return
e:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if d == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(e == c)
	if e == c {
		f = z
		goto b
	}
	if e != 0 {
		y = e
		goto j
	}
	f = z
b:
	A = f
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[31]))
	k = J
	goto f
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		f = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	f = x
	goto b
l:
	A = 0
	goto k
g:
	l = B
	n = 9
	o = h
	p = g
	q = 18
	goto c
}
func Fn3689(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, b, p, q, f int32
	var e int64
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	i = Fn9652(m, 1, 8882372, d)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l-40)))
	o = m.G0
	b = o - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1077936128
	*(*int32)(unsafe.Add(a, uint32(b))) = 1069547520
	m.StepsLeft = c - 1
	p = Fn3728(m, n, b, float32(1), float32(127))
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 48
	if p == 1 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	f = 3
	goto e
}
func Fn3763(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, e, f, j, g, k, l, n, h, i, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(l1, base.F64_add(base.F64_convert_i32_s(f), float64(-2))) == b {
		c = b
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if base.F64_le(l1, base.F64_add(base.F64_convert_i32_s(f+j-1), float64(2))) == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if base.F64_ge(l2, base.F64_add(base.F64_convert_i32_s(g), float64(-2))) == 0 {
				c = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if base.F64_le(l2, base.F64_add(base.F64_convert_i32_s(g+k-1), float64(2))) == 0 {
					c = b
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					m.StepsLeft = d - 1
					h = Fn3761(m, l, l1, l2, n, e)
					a = m.M
					d = m.StepsLeft
					i = 2130706432
					if h&i == i {
						c = b
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3))) = h
						c = 1
					}
				}
			}
		}
	}
	m.StepsLeft = d
	return c
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, c, l, n, e, f, o, g, p int32
	if l3 == 0 {
		m.StepsLeft = b
		return -6
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = base.I32_rotr(l4, int32(24))&d | base.I32_rotr(l4&d, int32(8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+4)) = j
	if l4 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		base.MemoryCopy(m, l0+k+8, l3, l4)
	} else {
	}
	c = 0
	m.StepsLeft = b - 1
	l = Fn13882(m, c, c, c)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	m.StepsLeft = b - 1
	f = Fn13882(m, l, l0+n+e, l4+e)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+o+l4)+8)) = base.I32_rotr(f, int32(24))&g | base.I32_rotr(f&g, int32(8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4 + p + 12
	m.StepsLeft = b
	return 0
}
func Fn4118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, c, d, e, f, g, h, i, j, k, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c & 3
	if d != 0 {
		e = int32(uint32(c) >> (uint(32-d<<3) % 32))
		f = b ^ (int32(uint32(e*-862048943)>>17)|e*380141568)*461845907
	} else {
		f = b
	}
	g = f ^ l
	h = 16
	i = (int32(uint32(g)>>(uint(h)%32)) ^ g) * -2048144789
	j = (int32(uint32(i)>>13) ^ i) * -1028477387
	k = int32(uint32(j)>>(uint(h)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	return
}
func Fn4265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, n, a, d, g, o, p, e, h, i, j, k, l int32
	f = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = f
	if base.B2i32(l2 < f)|base.B2i32(l1 < l2) == f {
		goto c
	}
	l = l2
d:
	m.G0 = a + 16
	m.StepsLeft = b
	return l
c:
	d = 0
	if l2 == d {
		e = d
		goto a
	}
	if l1 <= l2 {
		goto b
	}
	g = l0 + l2<<1
	o = int32(*(*uint16)(unsafe.Add(c, uint32(g-2))))
	if o&64512 != 55296 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	e = l2 - base.B2i32(p&64512 == 56320)
a:
	m.StepsLeft = b - 1
	Fn23291(m, d, d, a+12, l0, e, -1, a+8)
	c = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	if 0 < i {
		goto e
	}
	j = h
f:
	if i != 15 {
		goto g
	}
	k = h
h:
	l = k
	goto d
b:
	e = l2
	goto a
e:
	j = e
	goto f
g:
	k = j
	goto h
}
func Fn4372(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, e, l, n, d, o, p, q, r, s, f int32
	var t, u, v, w, x, y, z, A int32
	_, _ = v, y
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = Fn4374(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+-64)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	e = c + 8
	m.StepsLeft = a - 1
	l = Fn4342(m, k, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o <= 0 {
		goto c
	}
b:
	f = 0
	m.StepsLeft = a - 1
	Fn12112(m, f, 8550039, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	v = Fn4358(m, d, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	y = Fn4358(m, d, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11819(m, d - -64, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0-60)))
	m.StepsLeft = a - 1
	q = Fn4342(m, p, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = q
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if s <= 0 {
		goto e
	}
	goto b
	goto b
}
func Fn4484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, g, s, d, h, t int32
	var u, v, w, x, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4267(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn9653(m, l, f, 8882372, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4267(m, g-16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8709790, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = 3
	goto g
}
func Fn4537(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9653(m, k, e, 8827931, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4267(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(g)+240)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8565813, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4540(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t int32
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9653(m, k, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4267(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8565813, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4541(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t int32
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9653(m, k, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4267(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+252))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8565813, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t float64
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9653(m, k, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4267(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)+616))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8565813, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4593(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9653(m, k, e, 8837536, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = f - 32
	m.StepsLeft = b - 1
	Fn4267(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if s == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4594(m, g, u, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8549513, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4741(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, g, s, d, h, t int32
	var u, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4267(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn9653(m, l, f, 8882372, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4267(m, g-16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i = u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8721843, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = 0
	goto g
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, e, c, f, g, n, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn4888(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto e
	}
	c = e
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == l2 {
		goto f
	}
	if uint32(f) < uint32(l2) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto j
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto h
}
func Fn4985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, f, n, h, o, i, j, p, c, q, r, k, e, l, s int32
	var t, u, v, w, x, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto b
	}
	j = f&133955584 + 262144 | f&-133955585
c:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn4949(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn5051(m, l1, c+8, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4996(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
b:
	if f&133955584 != 0 {
		goto d
	}
	h = 262144
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != 1 {
		goto h
	}
	i = f | h
i:
	j = i
	goto c
h:
	i = h
	goto i
a:
	m.StepsLeft = b
	return 0
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = c
	goto k
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, e, f, l, n, g, b, h, o, d, i int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(e+52) {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3270
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3271
	i = h
c:
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c - 1
	f = Fn5048(m, l0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	if f != 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = n
	goto b
d:
	m.StepsLeft = c
	return 0
}
func Fn5076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, c, i, j, k, d, l, n, o, p, f, q, g, r, s int32
	_, _, _ = j, n, r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 5 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(h)+80))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return
d:
	if e != 18 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	goto b
j:
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn5069(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5069(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	goto h
i:
	m.StepsLeft = b - 1
	r = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, p, q, r, e, f, d, s, g, t, h, i, u, j int32
	var k, v, w, x, l, y, z, A, B, C int32
	_ = B
	m.StepsLeft = a - 1
	c = Fn5084(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5098(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q == l0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if e != 37 {
		goto e
	}
	f = 0
f:
	if 36 < uint32(e) {
		goto g
	}
	d = e*40 + 21818224
h:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if 17 <= uint32(g) {
		goto i
	}
	h = d
j:
	m.StepsLeft = a - 1
	i = Fn5068(m, s, h, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
k:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	k = 56
	v = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	w = Fn4917(m, c+k, l1+k, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	l = -64
	y = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	z = Fn4917(m, c-l, l1-l, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	B = Fn5086(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	j = r
	goto k
e:
	f = e
	goto f
g:
	d = f
	goto h
i:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	h = t
	goto j
}
func Fn5450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, B, f, C, e, l, D, g, h, n, o, p, E, q, r int32
	var s, F, t, u, G, i, j, v, w, x, H, y, z, k, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch A - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = 0
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(k == 46)|base.B2i32(k == 86)|base.B2i32(k == 188) != 0 {
		c = 1
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 16 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5077(m, l0, 8667713, 8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if f == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if e == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == 9 {
		goto g
	}
	t = e
	u = l
h:
	if u != 21 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	i = G
	j = 8630044
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	x = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))))
	if base.B2i32(v == x)|base.B2i32(w != y) == x {
		goto j
	}
	if y == w {
		goto c
	}
	c = d
	goto a
f:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
	h = 8630179
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))))
	p = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[37]))))
	if base.B2i32(n == p)|base.B2i32(o != q) == p {
		goto l
	}
	if q == o {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = F
	goto h
l:
	r = 1
	g = g + r
	h = h + r
	goto k
j:
	z = 1
	i = i + z
	j = j + z
	goto i
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, n, u, v, w, o, i, p, f, x, y, d, e, q, j int32
	var z, A, r, B, C, g, h, s, k, D, E, l, F int32
	t = m.G0
	c = t - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+260)) = l2
	n = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+268, c+264, c, 64, c+260)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	o = v + 1
	i = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o - 1
	if p == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(b, uint32(i)))
	x = int32(*(*uint16)(unsafe.Add(b, _consts[38])))
	y = int32(*(*uint16)(unsafe.Add(b, _consts[39])))
	d = x - 1
	e = y
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < e {
		goto c
	}
	q = int32(uint32(d+e) >> 1)
	j = q & 2147483646
	z = *(*int32)(unsafe.Add(b, uint32(q<<2|4)+uint32(_consts[40])))
	if uint32(z) < uint32(f) {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[40])))
	if uint32(A) <= uint32(f) {
		goto c
	}
	d = j - 2
	goto b
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)+264))
	n = F
	goto f
a:
	m.G0 = c + 272
	m.StepsLeft = a
	return l
g:
	l = 0
	goto a
h:
	m.StepsLeft = a
	return 0
l:
	l = r
	goto a
m:
	if e <= d {
		l = r
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(b, _consts[41])))
	C = int32(*(*uint16)(unsafe.Add(b, _consts[38])))
	g = B - 1
	h = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto e
	}
	s = int32(uint32(g+h) >> 1)
	k = s & 2147483646
	D = *(*int32)(unsafe.Add(b, uint32(s<<2|4)+uint32(_consts[40])))
	if uint32(D) < uint32(f) {
		goto n
	}
	E = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[40])))
	if uint32(E) <= uint32(f) {
		goto e
	}
	g = k - 2
	goto d
o:
	r = base.B2i32(e <= d)
	goto m
c:
	goto o
k:
	e = j + 2
	goto b
p:
	if h <= g {
		o = p
		i = i + 4
		goto i
	}
	goto l
e:
	goto p
n:
	h = k + 2
	goto d
}
func Fn5898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, i, h, j int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		j = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	i = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(i)
	a = a + 4
	g = 1
	goto a
d:
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return a + 4
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
}
func Fn5959(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, d, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, f, w, x, y int32
	_ = p
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i&1 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	k = Fn5942(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = c - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	s = r & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t&1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(u) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if f == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	Fn11815(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5961(m, b, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(j) {
		goto a
	}
	goto g
b:
	m.StepsLeft = c
	return
}
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, g, e, j, k, l, n, o, p, q, r, s, t, h int32
	var u, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = 1
	m.StepsLeft = a - 1
	e = Fn9583(m, g, 12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = 22948876
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+14)))
	l = k | 12
	*(*uint16)(unsafe.Add(b, uint32(l2)+14)) = uint16(l)
	m.StepsLeft = a - 1
	n = Fn5933(m, l3, 10, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	s = Fn13980(m, q, l1+16, r, e+4, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = g
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	Fn6038(m, l0, h, 8824084, 196)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	m.StepsLeft = a - 1
	Fn6038(m, l0, 0, 8824084, 187)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	goto b
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, i, q, r, g, s, h, f, t, j, k, l, u, v int32
	var w, x, n, y, z, o, d int32
	_ = t
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1002 {
	case 0:
		goto d
	case 1, 2:
		d = e
		goto a
	case 3:
		goto e
	default:
	}
	if l1 != 2 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5935(m, c+12, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = s * 1000
	f = 0
	*(*int32)(unsafe.Add(a, uint32(g)+464)) = f
	t = base.B2i32(f < h)
	if f < h {
		goto f
	}
	j = f
g:
	*(*int32)(unsafe.Add(a, uint32(g)+508)) = j
	if f < h {
		goto h
	}
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(g)+460)) = k
	if f < h {
		goto j
	}
	l = 0
k:
	*(*int32)(unsafe.Add(a, uint32(g)+456)) = l
c:
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	y = Fn5935(m, c+12, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 2 < uint32(o) {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = o
	goto c
d:
	m.StepsLeft = b - 1
	u = Fn5935(m, c+12, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
	n = 255
m:
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = n
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	j = h
	goto g
h:
	k = g
	goto i
j:
	l = 8599
	goto k
l:
	n = -1
	goto m
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, k, g, l, n, o, p, q, r, s, t int32
	var u, v, w, h int32
	_, _ = q, t
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d&4 != 0 {
		goto d
	}
	f = 1
	if d&f != 0 {
		goto e
	}
	if d&2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6066(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch g - 100 {
	case 0:
		h = f
		goto f
	case 1:
		goto g
	default:
	}
	if g == 1 {
		goto h
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn6038(m, v, l0, 8823908, 268)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	h = 0
f:
	m.StepsLeft = a
	return h
d:
	e = 0
	m.StepsLeft = a - 1
	Fn12112(m, e, 8657906, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	k = d & 250
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(k)
	m.StepsLeft = a
	return 1
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	o = n | 2
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	q = Fn13976(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	t = Fn13976(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6107(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	_ = p
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	h = Fn9652(m, g, 9054357, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	l = Fn6222(m, j, k, b+36)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = c - 1
	p = Fn10180(m, o, 0, 8534218, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn9527(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6109(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, l, n, o, p, e, f, q, r, s int32
	var t, u int32
	_ = r
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	i = Fn9652(m, h, 9054336, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn6214(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	o = Fn6192(m, d+16, l, n, 8, 0, b+36)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = c - 1
	r = Fn10180(m, q, 0, 8534218, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn9527(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn6129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, t, u, h int32
	var v, w, x, y, i, z, j int32
	_ = r
	k = m.G0
	c = k - 144
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if t&4 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	m.StepsLeft = b - 1
	v = Fn9466(m, u+16, h, c, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&146 != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn10180(m, q, g, 8465444, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+236)))
	if y&8 != 0 {
		goto i
	}
	i = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
i:
	i = 3
	goto j
g:
	j = 3
	goto h
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, k, l, n, g, e, o, p, d, i, q, r, s, t, u int32
	var v, w, j, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if k != 0 {
		goto c
	}
	g = f
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		d = 0
	}
a:
	i = -1
	if d < e {
		h = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q+e < d {
		h = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	s = Fn9448(m, r, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = v - w
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = s
b:
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	l = Fn6263(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l
		goto d
	}
h:
	m.StepsLeft = b
	return 0
e:
	d = l1 + e
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p + (l1 + e)
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = o + (l1 + e)
	goto a
}
func Fn6297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, k, l, d, n, e, o, p, h, q, r, i, s, f, g int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == l1 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6296(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		g = -1
		goto c
	}
	d = l1 - l0
	if d == -1 {
		goto e
	}
	e = d + 1
	if d&e == 0 {
		goto f
	}
	p = base.I32_rem_u_s(int32(-1), e)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if uint32(h) <= uint32(-2-p) {
		i = h
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn6296(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -1 {
		goto g
	}
	g = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	g = 0
	goto c
b:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	f = n
	goto a
d:
	s = base.I32_rem_u_s(i, e)
	f = s + l0
	goto a
f:
	o = *(*int32)(unsafe.Add(c, uint32(b)+12))
	i = o
	goto d
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, n, o, f, g, d, p, q, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	j = Fn9661(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l5 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = o + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	f = 8
	*(*int32)(unsafe.Add(a, uint32(e-f))) = f
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = 6
	goto d
}
func Fn6554(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, d, i, c, f, j, k, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = u, w
	h = m.G0
	e = 16
	d = h - e
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-e)))
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if r&32 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	u = Fn10180(m, t, 0, 8537070, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8466022, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if j == k {
		goto a
	}
	goto g
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn9661(m, l1, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6573(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, c, j, y, z, k, A, B, l, n, d, C, o, p int32
	var g, h, q, r, D, E, s, e, t, f, u, i int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(x-16)))
	if c == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&83 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+256))
	if l != 4407 {
		goto f
	}
	n = 0
g:
	if n != 0 {
		i = 3
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[47]))
	if d != c {
		goto h
	}
i:
	i = 3
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
j:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return
	}
k:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, _consts[45]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	Fn12112(m, k, 8466022, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	m.StepsLeft = a
	return
l:
	y = *(*int32)(unsafe.Add(b, uint32(j)+16))
	z = *(*int32)(unsafe.Add(b, _consts[46]))
	if y == z {
		goto j
	}
	goto m
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	n = l
	goto g
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if C&1 != 0 {
		goto n
	}
	s = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)+8))
	t = base.B2i32(e == d)
	if e == d {
		f = t
		goto a
	}
	if e != 0 {
		s = e
		goto o
	}
	f = t
a:
	u = f
p:
	if u == 0 {
		i = 2
		goto b
	}
	goto i
n:
	o = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if o == 0 {
		goto q
	}
	p = o + 1
	g = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = p - 1
	q = 0
	r = base.B2i32(h != q)
	if h == q {
		f = r
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+g)))
	if E != d {
		p = h
		g = g + 4
		goto r
	}
	f = r
	goto a
q:
	u = 0
	goto p
}
func Fn6630(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	c = Fn26287(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8466022, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn6643(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	c = Fn26287(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8466022, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn6662(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, B, C, n, o, D, E, p, F, q, c, r, G int32
	var H, g, h, I, s, i, t, e, f, J, u, K, L, v, j, w int32
	var k, l, N, O, x int32
	_ = G
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	A = Fn9652(m, z, 8870543, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if n == 0 {
		goto f
	}
	q = n + 132
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto g
	}
	g = r
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if s == -1 {
		goto c
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto d
	}
	e = i
	f = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn26274(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto i
	}
	k = j
d:
	l = k
j:
	if l == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O&64 != 0 {
		goto l
	}
	x = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if o != 0 {
		goto n
	}
o:
	p = 0
	m.StepsLeft = b - 1
	Fn12112(m, p, 8466022, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[46]))
	if D == E {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	G = Fn11997(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto h
c:
	l = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
l:
	x = 3
	goto m
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, n, d, o, f, p, q, g, h, r, c, s, t int32
	var i int32
	_ = l
	j = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if j != 0 {
		e = 75572268
	} else {
		e = 75572264
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	l = Fn9661(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = o
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 != 0 {
		g = 6
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		i = 6
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
		i = 262
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = i
	m.StepsLeft = b
	return
}
func Fn6771(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, g, f, o, e, p, q, r, s, d, t, u, h, v, w int32
	var x, y, z, A, i, B, C, D int32
	var j, k, l, E, F int64
	_, _, _, _ = p, v, y, B
	n = m.G0
	c = n - 560
	m.G0 = c
	g = 16
	f = c + g
	o = m.G0
	e = o - g
	m.G0 = e
	if f != 0 {
		goto b
	}
c:
	m.G0 = e + 16
	E = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = E
	r = int32(*(*uint8)(unsafe.Add(b, _consts[49])))
	*(*uint8)(unsafe.Add(b, uint32(c)+40)) = uint8(r)
	F = *(*int64)(unsafe.Add(b, uint32(c)+16))
	s = *(*int32)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = F + base.I64_extend_i32_s(s*60)
	d = c + 32
	m.StepsLeft = a - 1
	Fn6772(m, d|9, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	h = 1
	m.StepsLeft = a - 1
	v = Fn9286(m, d, u, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[50]))
	*(*int32)(unsafe.Add(b, uint32(c))) = x * 60
	m.StepsLeft = a - 1
	y = Fn9305(m, d, 513, 8814100, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	i = 1
	m.StepsLeft = a - 1
	B = Fn9286(m, d, A, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6773(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 560
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	m.StepsLeft = a - 1
	p = Fn26091(m, 0, 1000, e+8)
	b = m.M
	a = m.StepsLeft
	j = *(*int64)(unsafe.Add(b, uint32(e)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(b, uint32(f))) = l
	q = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = base.I64_extend_i32_u(q)
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn6777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, C, r, c, s, D, E, j, k, F, t, l, u, f, g int32
	var G, v, H, I, w, n, x, o, d, J, K, y, z, A, L, p int32
	var B, N, h, O, i int32
	var P int64
	_ = D
	e = 0
	q = l1 << 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	if C == e {
		i = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto f
	}
	j = s
g:
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(F|j)<<2)))
	if t == -1 {
		goto b
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == c {
		o = l
		goto c
	}
	f = l
	g = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(G != j) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != H {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn26274(m, g+16, c+16, v)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		o = f
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto b
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != c {
		f = n
		g = x
		goto h
	}
	o = n
c:
	d = o
i:
	if d == 0 {
		i = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 6 {
		i = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		h = d
		goto e
	}
	if y&255 == 10 {
		goto k
	}
	p = d
l:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	h = p
e:
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	i = 1
a:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	D = Fn11997(m, c)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = E
	goto g
b:
	d = 0
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if L == 0 {
		h = A
		goto e
	}
	p = A
	goto l
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, d, h, i, j, k, l, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn6830(m, e, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l4 != 0 {
		goto c
	}
d:
	if l5 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if l&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
a:
	m.StepsLeft = b - 1
	Fn2153(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l2))) = c + 72
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if i&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
	goto h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + 1
	goto f
}
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, f, q, r, s, t, h, g, i, d, j, k int32
	var u, v, c int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if p == r {
		goto c
	}
b:
	m.StepsLeft = b - 1
	s = Fn11800(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return s
c:
	h = 72
	g = *(*int32)(unsafe.Add(a, uint32(f-h)))
	i = *(*int32)(unsafe.Add(a, uint32(e-h)))
	if i != 0 {
		goto e
	}
	d = 1
	if g != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if j == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f-68)))
	if k == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if u != v {
		c = d
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
e:
	if g != 0 {
		m.StepsLeft = b
		return base.B2i32(g != i)
	}
	m.StepsLeft = b
	return 1
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, d, c, k, z, l, A, g, t, B, u, C, v, D, h int32
	var E, n, F, o, p, q, w, G, x, e, f, H, i, r, s int32
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto g
	}
	if l1 != 0 {
		s = j
		goto d
	}
	i = l2
	r = j
e:
	if l3 == 0 {
		s = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	s = i
d:
	m.StepsLeft = b
	return s
g:
	d = l2
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	if base.B2i32(d == k)|base.B2i32(base.B2i32(l1 < k)|base.B2i32(c <= l1) == k) != 0 {
		i = d
		r = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 1 {
		f = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	if A != 0 {
		goto l
	}
	u = 8
m:
	C = *(*int32)(unsafe.Add(a, uint32(g+u)))
	if l != 0 {
		goto n
	}
	v = 0
o:
	m.StepsLeft = b - 1
	D = Fn12623(m, C, v)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		h = 1
		goto c
	}
j:
	h = 0
c:
	if h == 0 {
		f = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch E - 1 {
	case 0:
		goto p
	case 1:
		goto f
	default:
		f = c
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = H
	c = f
	goto h
i:
	t = 1
	if g == 0 {
		h = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto k
	}
	h = t
	goto c
l:
	u = 12
	goto m
n:
	v = l + 16
	goto o
f:
	if l1 == c {
		goto q
	}
	f = c + 1
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = F + 16
	if n == o {
		goto r
	}
	if n == 0 {
		goto s
	}
	if o == 0 {
		goto t
	}
	p = n
	q = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != G {
		goto v
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto u
	}
	e = 1
b:
	if e == 0 {
		f = c
		goto a
	}
	goto f
r:
	e = 1
	goto b
s:
	e = 0
	goto b
t:
	e = 0
	goto b
v:
	e = 0
	goto b
q:
	i = d
	r = l1
	goto e
}
func Fn6914(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, f, p, g, q, h, r, s, d, e, t, u, v int32
	var w, x, i, j, k int32
	_ = w
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[54]))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	g = Fn11441(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[54]))
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	s = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = s
	e = r * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if t != 0 {
		goto h
	}
b:
	i = 24
	d = d + i
	e = e - i
	goto f
d:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	j = 7
	k = 24013224
	goto c
g:
	j = 775
	k = g
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn9719(m, u, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn11486(m, g, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, l, n, o, f, p, g, q, r, s, h, t int32
	var u, i int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	l = Fn9652(m, k, 8470497, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-4128)))
	if o == 0 {
		goto c
	}
	g = e - 4104
	m.StepsLeft = b - 1
	q = Fn26287(m, g)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	h = Fn8235(m, g, q, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto d
	}
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8769943, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = 6
	goto e
}
func Fn7117(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, k, l, n, e, o, p, f, q, r, s, g, t int32
	var h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	i = j & 240
	if i != 0 {
		goto d
	}
	f = l0 + 72
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if q != 0 {
		h = f
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn7021(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn7024(m, g, c, g, g, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return h
e:
	h = l0 + 48
	goto a
d:
	if i != 32 {
		goto e
	}
	d = l0 + 72
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if k != 0 {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7021(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if o&64 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 262
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 6
	m.StepsLeft = a
	return d
}
func Fn7128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	r = Fn10159(m, q, 8696063, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn7129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	r = Fn10159(m, q, 8696063, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn7225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, f, p, q, g, r, c, s, t, u, h, i, j, v int32
	var e, k, w, d, x int32
	var y int64
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o - 16
	m.StepsLeft = b - 1
	p = Fn7207(m, f, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if r != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	t = Fn10159(m, s, 8572075, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto b
	}
	if h&255 == 10 {
		goto i
	}
	e = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto h
	}
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if v == 0 {
		d = j
		goto b
	}
	e = j
	goto j
}
func Fn7275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, d, j, k, l, s, e, n, t int32
	var c, u int32
	var v int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = g + r*40
	d = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&65280 == 0 {
		c = d
		goto a
	}
	if j&255 == 10 {
		goto d
	}
	e = d
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	c = e
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8793079, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		c = l
		goto a
	}
	e = l
	goto e
}
func Fn7301(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d + -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8793079, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - 72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
func Fn7355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, p, g, q, h, r, s, c, t, i, j, k, u, e int32
	var l, v, d, w int32
	var x int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if p == -1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f-96)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8793079, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto b
	}
	if i&255 == 10 {
		goto g
	}
	e = c
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = e
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	e = k
	goto h
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, d, f, r, g, s, c, t, u, v, w, x, h, i, j int32
	var k, l, n, y, z, A, o, B, C, p, D int32
	e = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != f {
		goto c
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch t - 7 {
	case 0:
		h = 1
		goto d
	case 1:
		goto e
	default:
	}
	h = 0
d:
	i = h
f:
	if i != 0 {
		goto g
	}
	j = c
	k = 9
	l = 1
	n = 10
h:
	m.StepsLeft = b - 1
	Fn9615(m, k, l, 0, n, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 7 {
		goto i
	}
	o = d + 12
	m.StepsLeft = b - 1
	B = Fn7370(m, c, 5133, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	p = o
j:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
c:
	g = 1
	m.StepsLeft = b - 1
	Fn9614(m, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	x = Fn11915(m, v, w)
	a = m.M
	b = m.StepsLeft
	i = x
	goto f
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	p = A + 24
	goto j
}
func Fn7572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, g, h, t, i, j, d, u, v, k, l, w, n, o, p int32
	var e, x, y, q, r, c int32
	m.StepsLeft = b - 1
	f = Fn11901(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
		i = h + 8
		j = t
	} else {
		i = l1
		j = g
	}
	if base.B2i32(j != 8)|base.B2i32(f != 1) != 0 {
		c = f
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		u = *(*int32)(unsafe.Add(a, uint32(d)+16))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
		if v&16 == 0 {
			c = 1
		} else {
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			if k == 10 {
				l = *(*int32)(unsafe.Add(a, uint32(l0)))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
				n = l + 8
				o = w
			} else {
				n = l0
				o = k
			}
			p = -1
			if o != 8 {
				c = p
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(n)))
				x = *(*int32)(unsafe.Add(a, uint32(e)+16))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
				if y&16 == 0 {
					c = p
				} else {
					if uint32(e) < uint32(d) {
						q = -1
					} else {
						q = 1
					}
					if e != d {
						r = q
					} else {
						r = 0
					}
					c = r
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn7575(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, d, e int32
	var q, r int64
	_ = i
	f = m.G0
	b = f - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = 2
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn10208(m, 75574512, 75574560)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		goto b
	}
	m.StepsLeft = c - 1
	n = Fn11857(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12037(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = n
c:
	m.G0 = b + 48
	e = 0
	m.StepsLeft = c
	return base.B2i32(e < d) - base.B2i32(d < e)
a:
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
	goto c
}
func Fn7641(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, e, A, B, d, p, q, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	g = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	w = Fn9639(m, f, c+12, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	m.StepsLeft = a - 1
	Fn9615(m, n, k, o, o, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	if e < 0 {
		goto h
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	p = 1000000
	q = base.I32_div_u_s(e, p)
	*(*int64)(unsafe.Add(b, uint32(d))) = base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = (e - q*p) * 1000
	m.StepsLeft = a - 1
	r = Fn26081(m, d)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	goto b
f:
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = z
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	e = i
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	Fn9622(m, 1, 8422454, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[25])) = r
	goto j
}
func Fn7769(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B int32
	d = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != d {
		goto c
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[45]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn9615(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9406(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7768(m, p, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9409(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, _consts[59]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[60]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8748732, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
}
func Fn7845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, g, h, l, i, n, o, p, f, q, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = e + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	if uint32((h-48)&255) < 10 {
		e = g
		goto c
	}
	if h != 36 {
		d = -1
		goto a
	}
	if g == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn7846(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i <= 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p + f
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q - f
	d = i - f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn12116(m, 8391233, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = -2
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn12116(m, 8816436, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = -2
	goto a
}
func Fn7868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, e, h, p, i, q, j, f, r, k, s, l, t, g int32
	var u, v, w, x, n int32
	_, _ = u, w
	d = 0
	o = m.G0
	c = o - 528
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if e != 0 {
		goto c
	}
	n = d
d:
	m.G0 = c + 528
	m.StepsLeft = a
	return n
c:
	h = l1 + 66
	m.StepsLeft = a - 1
	p = Fn26282(m, h, 9004839)
	b = m.M
	a = m.StepsLeft
	i = p + h
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn7864(m, e, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.B2i32(f == 226)|base.B2i32(f == 250) != 0 {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+100))
	if k != 0 {
		goto g
	}
	l = d
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 16
	m.StepsLeft = a - 1
	Fn9413(m, l0, l, 8, 2, 1, 60, 8523382, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = -1
b:
	m.StepsLeft = a - 1
	u = Fn9439(m, e, 9103732, 6)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn9429(m, e, 3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = 0
	n = g
	goto d
e:
	j = i
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(k)+16))
	l = s
	goto h
}
func Fn7973(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, j, k, t, u, l, n, o int32
	var p, v, w, e, x int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	t = Fn9639(m, d, c+12, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	l = k
	n = 9
	o = d
f:
	p = 0
	m.StepsLeft = a - 1
	Fn9615(m, n, l, p, p, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn7954(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = w
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn9614(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = i
		n = h
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	e = j
	goto a
}
func Fn7997(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, i, A, B, C, c, j, e, n, o, p, f, d, D, q, r int32
	var k, l, s, t, E, F, u, g, v, h, w, G, x, H, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z != 7 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = B
	j = C
	e = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto d
	}
	n = 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	if o != n {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if f != d {
		goto f
	}
	x = p
g:
	H = *(*int32)(unsafe.Add(a, uint32(x-8)))
	y = int32(int64(e) | int64(int32(1)<<(uint(H-1)%32)))
h:
	c = c + (A<<1&8 ^ 24)
	j = j - 1
	e = y
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return e
e:
	if o == 0 {
		y = e
		goto h
	}
	goto a
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D&1 != 0 {
		goto i
	}
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto b
	}
	if g != 0 {
		u = g
		goto j
	}
	h = v
b:
	w = h
k:
	if w == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	x = G
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto l
	}
	r = q + 1
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r - 1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	F = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if F != d {
		r = l
		k = k + 4
		goto m
	}
	h = t
	goto b
l:
	w = 0
	goto k
}
func Fn8015(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, l, d, f, n, g, o, p, h, q, i, r, s int32
	var t, u int32
	e = l0 - 12
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = k
	f = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if n != 0 {
		goto e
	}
f:
	d = d + (j<<1&8 ^ 24)
	f = f - 1
	goto d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn11815(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn7980(m, g-56)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(b, uint32(g-16))) = -4294967296
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(g-24))) = uint8(p)
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn9319(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn11498(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn9527(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8056(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, s, F, j, G, t, H, k, I, u, J, v, w, x, y int32
	var z, A, K, l, B, C, h, f, i int32
	var L, n, d, N, o, e, O, P, Q, g, R, p, c float64
	var D, q int64
	r = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	j = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 5 {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	n = Fn9642(m, j, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if base.F64_ne(n, n) != 0 {
		v = j
		w = t
		goto g
	}
	d = n
h:
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 5 {
		goto i
	}
	u = 2
	m.StepsLeft = a - 1
	o = Fn9642(m, k, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if base.F64_eq(o, o) != 0 {
		e = o
		goto c
	}
	v = k
	w = u
g:
	x = 20
	y = v
	z = w
	A = 9
j:
	m.StepsLeft = a - 1
	Fn9615(m, A, z, 0, x, y)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	if base.F64_eq(e, e)&base.F64_eq(d, d) == 0 {
		goto k
	}
	D = base.I64_reinterpret_f64(e)
	l = base.I32_wrap_i64(int64(uint64(D) >> 32))
	B = base.I32_wrap_i64(D)
	if l-1072693248|B == 0 {
		goto l
	}
	C = int32(uint32(l)>>30) & 2
	q = base.I64_reinterpret_f64(d)
	h = C | base.I32_wrap_i64(int64(uint64(q)>>63))
	f = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if f|base.I32_wrap_i64(q) == 0 {
		goto m
	}
	i = l & 2147483647
	if i|B == 0 {
		goto n
	}
	if i == 2146435072 {
		goto o
	}
	if base.B2i32(f != 2146435072)&base.B2i32(uint32(f) <= uint32(i+67108864)) == 0 {
		goto p
	}
	if C != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Q = Fn26180(m, base.F64_abs(base.F64_div(d, e)))
	b = m.M
	a = m.StepsLeft
	g = Q
s:
	switch h - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		p = g
	}
d:
	c = p
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
e:
	s = 2
	m.StepsLeft = a - 1
	Fn9614(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		x = 0
		y = r
		z = r
		A = 1
		goto j
	}
b:
	m.StepsLeft = a
	return
f:
	L = *(*float64)(unsafe.Add(b, uint32(j)))
	d = L
	goto h
i:
	N = *(*float64)(unsafe.Add(b, uint32(k)))
	e = N
	goto c
k:
	c = base.F64_add(d, e)
	goto a
l:
	m.StepsLeft = a - 1
	O = Fn26180(m, d)
	b = m.M
	a = m.StepsLeft
	c = O
	goto a
m:
	switch h - 2 {
	case 0:
		goto w
	case 1:
	default:
		p = d
		goto d
	}
	c = float64(-3.141592653589793)
	goto a
w:
	c = float64(3.141592653589793)
	goto a
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
x:
	R = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[62])))
	p = R
	goto d
o:
	if f != 2146435072 {
		goto x
	}
	P = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[63])))
	c = P
	goto a
p:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
q:
	if uint32(f+67108864) < uint32(i) {
		g = float64(0)
		goto s
	}
	goto r
v:
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
u:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
t:
	c = base.F64_neg(g)
	goto a
}
func Fn8088(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, an, E, ao, l, ap, F, aq, n, ar, G, as, H, I, J, K int32
	var L, N, at, O, o, P, Q, R, S, p, h, T, U, V, q, i int32
	var W, X, r, Y, Z, j int32
	var au, s, c, av, t, e, aa, ab, f float64
	var g, u, d, ac, ad, ae, af, v, ag, ah, ai, w, x, y, aj, ak int64
	var z, A, k, B, al, C, am int64
	D = 0
	an = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if an != 2 {
		goto f
	}
	l = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ap == 5 {
		goto g
	}
	F = 1
	m.StepsLeft = a - 1
	s = Fn9642(m, l, F)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if base.F64_ne(s, s) != 0 {
		H = l
		I = F
		goto h
	}
	c = s
i:
	n = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ar == 5 {
		goto j
	}
	G = 2
	m.StepsLeft = a - 1
	t = Fn9642(m, n, G)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if base.F64_eq(t, t) != 0 {
		e = t
		goto c
	}
	H = n
	I = G
h:
	J = 20
	K = H
	L = I
	N = 9
k:
	m.StepsLeft = a - 1
	Fn9615(m, N, L, 0, J, K)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	g = base.I64_reinterpret_f64(e)
	u = g << 1
	if base.B2i32(u == 0)|base.F64_ne(e, e) == 0 {
		goto l
	}
m:
	aa = base.F64_mul(c, e)
	f = base.F64_div(aa, aa)
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
f:
	E = 2
	m.StepsLeft = a - 1
	Fn9614(m, E, E)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		J = 0
		K = D
		L = D
		N = 1
		goto k
	}
b:
	m.StepsLeft = a
	return
g:
	au = *(*float64)(unsafe.Add(b, uint32(l)))
	c = au
	goto i
j:
	av = *(*float64)(unsafe.Add(b, uint32(n)))
	e = av
	goto c
n:
	ac = d << 1
	if uint64(ac) <= uint64(u) {
		goto o
	}
	P = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if o == 0 {
		goto p
	}
	h = o
	v = d&4503599627370495 | 4503599627370496
q:
	if P == 0 {
		goto r
	}
	i = P
	w = g&4503599627370495 | 4503599627370496
s:
	if i < h {
		goto t
	}
	z = v
	r = h
u:
	A = z - w
	if A < 0 {
		k = z
		goto d
	}
	if A != 0 {
		k = A
		goto d
	}
	f = base.F64_mul(c, float64(0))
	goto a
l:
	d = base.I64_reinterpret_f64(c)
	O = 2047
	o = base.I32_wrap_i64(int64(uint64(d)>>52)) & O
	if o != O {
		goto n
	}
	goto m
o:
	if ac == u {
		goto v
	}
	ab = c
w:
	f = ab
	goto a
v:
	ab = base.F64_mul(c, float64(0))
	goto w
p:
	Q = 0
	ad = d << 12
	if 0 <= ad {
		goto x
	}
	p = Q
y:
	h = p
	v = d << (uint(base.I64_extend_i32_u(1-p)) % 64)
	goto q
x:
	ae = ad
	R = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = R - 1
	af = ae << 1
	if 0 <= af {
		ae = af
		R = S
		goto z
	}
	p = S
	goto y
r:
	T = 0
	ag = g << 12
	if 0 <= ag {
		goto A
	}
	q = T
B:
	i = q
	w = g << (uint(base.I64_extend_i32_u(1-q)) % 64)
	goto s
A:
	ah = ag
	U = T
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = U - 1
	ai = ah << 1
	if 0 <= ai {
		ah = ai
		U = V
		goto C
	}
	q = V
	goto B
t:
	x = v
	W = h
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x - w
	if y < 0 {
		aj = x
		goto e
	}
	if y != 0 {
		aj = y
		goto e
	}
	f = base.F64_mul(c, float64(0))
	goto a
E:
	z = ak
	r = i
	goto u
e:
	ak = aj << 1
	X = W - 1
	if i < X {
		x = ak
		W = X
		goto D
	}
	goto E
d:
	if uint64(k) <= 4503599627370495 {
		goto F
	}
	C = k
	j = r
G:
	if 0 < j {
		goto H
	}
	am = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-j)) % 64))
I:
	f = base.F64_reinterpret_i64(d&int64(-9223372036854775807-1) | am)
	goto a
F:
	B = k
	Y = r
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = Y - 1
	al = B << 1
	if uint64(B) < 2251799813685248 {
		B = al
		Y = Z
		goto J
	}
	C = al
	j = Z
	goto G
H:
	am = C - 4503599627370496 | base.I64_extend_i32_u(j)<<52
	goto I
}
func Fn8089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, u, c, v, i, w, d, x, j, y, k, l, n, o int32
	var p, q, z int32
	var A, e, r, B, f, s float64
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	e = Fn9642(m, c, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_ne(e, e) != 0 {
		k = c
		l = i
		goto e
	}
	r = e
f:
	d = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	f = Fn9642(m, d, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		s = f
		goto b
	}
	k = d
	l = j
e:
	n = 20
	o = k
	p = l
	q = 9
h:
	m.StepsLeft = a - 1
	Fn9615(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_div(r, s)
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	A = *(*float64)(unsafe.Add(b, uint32(c)))
	r = A
	goto f
g:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	s = B
	goto b
}
func Fn8090(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, u, c, v, i, w, d, x, j, y, k, l, n, o int32
	var p, q, z int32
	var A, e, r, B, f, s, C float64
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	e = Fn9642(m, c, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_ne(e, e) != 0 {
		k = c
		l = i
		goto e
	}
	r = e
f:
	d = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	f = Fn9642(m, d, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		s = f
		goto b
	}
	k = d
	l = j
e:
	n = 20
	o = k
	p = l
	q = 9
h:
	m.StepsLeft = a - 1
	Fn9615(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	m.StepsLeft = a - 1
	C = Fn26203(m, r, s)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = C
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	A = *(*float64)(unsafe.Add(b, uint32(c)))
	r = A
	goto f
g:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	s = B
	goto b
}
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, f, k, l, n, o, p, q, r, e, s, t, u, v int32
	var w, g, d, x, h, y, z, A int32
	var B int64
	_, _, _ = n, q, u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if i != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, _consts[65]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.I64_extend_i32_u(j+l2) <= B {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn9279(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	n = Fn9448(m, l, 0, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn9439(m, p, l1, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn9448(m, e, t, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w
d:
	m.StepsLeft = b - 1
	d = Fn9435(m, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	if uint32(d+h) <= uint32(h) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + d
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	g = e
	goto d
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(z)
	m.StepsLeft = b
	return d
}
func Fn8173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, h, i, r, j, k, l, n, s, c, t, u int32
	var d, v, o, w int32
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto b
	}
	h = l0 + 48
	i = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == i {
		goto c
	}
	j = 1
	k = i
	l = h
	n = 14
d:
	m.StepsLeft = a - 1
	Fn9615(m, k, j, 0, n, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn8174(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if o&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8422912, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 1
	goto g
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, c, d, h, l, n, f, e, i, o, p, q, j, g int32
	k = m.G0
	c = k - 256
	m.G0 = c
	if l3-l1 == 1 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = l0 + d
			if uint32(l2) <= uint32(h) {
				g = d
				break
			}
			l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if l4 == base.B2i32(l != n) {
				g = d
				break
			}
			d = d + 1
			continue
			break
		}
	} else {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l3) <= uint32(f) {
				break
			}
			q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			j = 1
			*(*uint8)(unsafe.Add(b, uint32(c+q))) = uint8(j)
			f = f + j
			continue
			break
		}
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l0 + e
			if uint32(l2) <= uint32(i) {
				g = e
				break
			}
			o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
			if p != l4 {
				g = e
				break
			}
			e = e + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return g
}
func Fn8267(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, o, p, x, y int32
	e = 0
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, c, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	switch w {
	case 0:
		o = 8784175
		goto f
	case 1:
		goto g
	default:
	}
	o = 8809375
f:
	p = 0
	m.StepsLeft = a - 1
	Fn9114(m, p, 8192, o, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	d = t
	goto b
}
func Fn8437(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, q, r, h, i, j, s, k, l, n, o, t, c int32
	var u, p, v int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	if e == 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	h = 1
	i = l0 + 48
	m.StepsLeft = a - 1
	j = Fn9636(m, i, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 2 {
		goto e
	}
	k = i
	l = 9
	n = 2
	o = h
f:
	m.StepsLeft = a - 1
	Fn9615(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[66]))
	if c != 0 {
		goto g
	}
	p = 12
h:
	v = *(*int32)(unsafe.Add(b, uint32(u+p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
e:
	c = base.B2i32(j != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn9614(m, g, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = g
		l = f
		n = d
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	p = 144
	goto h
}
func Fn8534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, c, e, o, g, h, p, f, i, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c = d + 32
	e = n << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn11813(m, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	goto e
}
func Fn8669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aO, h, c, ac, d, t, aP, u, aQ, aR, v, w, x, aS, ad, y int32
	var ae, aT, s, i, af, e, z, aU, A, aV, aW, B, C, D, aX, ag int32
	var ah, ai, aj, aY, j, E, k, ak, f, F, aZ, G, a0, a1, H, I int32
	var J, a2, al, am, an, ao, a3, l, n, ap, g, K, a4, L, a5, a6 int32
	var N, O, P, a7, aq, ar, as, at, a8, a9, ba int32
	var o, Q, bb, au, av, R, bc, aw, S, ax, ay, p, T, bd, az, aA int64
	var U, be, aB, V, aC, aD, q, W, bf, aE, aF, X, bg, aG, Y, aH int64
	var aI, r, Z, bh, aJ, aK, aa, bi, aL, ab, aM, aN int64
	aO = m.G0
	h = 128
	c = aO - h
	m.G0 = c
	o = base.I64_extend_i32_u(int32(uint32(l0) >> 24))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	aP = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aP)
	y = 1
i:
	ae = c + y
	aT = 46
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aT)
	p = base.I64_extend_i32_u(int32(uint32(l0)>>16) & 255)
	s = ae + 1
	i = 127 - y
	if base.B2i32(p == 0) == 0 {
		goto j
	}
	if i != 0 {
		goto k
	}
	ai = 0
l:
	aj = ai + s
	aY = 46
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(aY)
	q = base.I64_extend_i32_u(int32(uint32(l0)>>8) & 255)
	j = aj + 1
	E = c + 128
	k = E - j
	if base.B2i32(q == 0) == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
	an = 0
o:
	ao = an + j
	a3 = 46
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(a3)
	r = base.I64_extend_i32_u(l0 & 255)
	l = ao + 1
	n = E - l
	if base.B2i32(r == 0) == 0 {
		goto p
	}
	if n != 0 {
		goto q
	}
	as = 0
r:
	at = as + l
	a8 = 0
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(a8)
	m.StepsLeft = a - 1
	a9 = Fn8699(m, c, at-c, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto s
	}
	m.G0 = E
	m.StepsLeft = a
	return a9
a:
	if o < 0 {
		goto t
	}
u:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(c+u))) = uint8(aR)
	if uint32(h) < uint32(d) {
		goto v
	}
	v = d
w:
	S = aw
	w = ac - v
	x = c + v - 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		y = u
		goto i
	}
	ax = 10
	ay = base.I64_div_u_s(S, ax)
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(S-ay*ax))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(aS)
	ad = 1
	S = ay
	w = w + ad
	x = x - ad
	goto x
y:
	au = o >> 63
	av = o ^ au - au
	if uint32(d) <= uint32(h) {
		goto z
	}
	R = av
	t = h
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == t {
		goto B
	}
	bc = base.I64_div_u_s(R, int64(10))
	R = bc
	t = t + 1
	goto A
h:
	ac = base.I32_wrap_i64(int64(uint64(o) >> 63))
	Q = o
	d = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto y
	}
	bb = base.I64_div_s(Q, int64(10))
	Q = bb
	d = d + 1
	goto C
z:
	aw = av
	u = d
	goto a
B:
	aw = R
	u = h
	goto a
t:
	aQ = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aQ)
	goto u
v:
	v = h
	goto w
b:
	ai = ah
	goto l
c:
	if p < 0 {
		goto D
	}
E:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(s+A))) = uint8(aW)
	if uint32(i) < uint32(e) {
		goto F
	}
	B = e
G:
	V = aB
	C = af - B
	D = s + B - 1
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		ah = A
		goto b
	}
	aC = 10
	aD = base.I64_div_u_s(V, aC)
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(V-aD*aC))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aX)
	ag = 1
	V = aD
	C = C + ag
	D = D - ag
	goto H
k:
	aU = 48
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aU)
	ah = 1
	goto b
I:
	az = p >> 63
	aA = p ^ az - az
	if uint32(e) <= uint32(i) {
		goto J
	}
	U = aA
	z = i
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == z {
		goto L
	}
	be = base.I64_div_u_s(U, int64(10))
	U = be
	z = z + 1
	goto K
j:
	af = base.I32_wrap_i64(int64(uint64(p) >> 63))
	T = p
	e = af
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 0 {
		goto I
	}
	bd = base.I64_div_s(T, int64(10))
	T = bd
	e = e + 1
	goto M
J:
	aB = aA
	A = e
	goto c
L:
	aB = U
	A = i
	goto c
D:
	aV = 45
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aV)
	goto E
F:
	B = i
	goto G
d:
	an = am
	goto o
e:
	if q < 0 {
		goto N
	}
O:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(a1)
	if uint32(k) < uint32(f) {
		goto P
	}
	H = f
Q:
	Y = aG
	I = ak - H
	J = j + H - 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		am = G
		goto d
	}
	aH = 10
	aI = base.I64_div_u_s(Y, aH)
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(Y-aI*aH))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(a2)
	al = 1
	Y = aI
	I = I + al
	J = J - al
	goto R
n:
	aZ = 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aZ)
	am = 1
	goto d
S:
	aE = q >> 63
	aF = q ^ aE - aE
	if uint32(f) <= uint32(k) {
		goto T
	}
	X = aF
	F = k
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == F {
		goto V
	}
	bg = base.I64_div_u_s(X, int64(10))
	X = bg
	F = F + 1
	goto U
m:
	ak = base.I32_wrap_i64(int64(uint64(q) >> 63))
	W = q
	f = ak
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == 0 {
		goto S
	}
	bf = base.I64_div_s(W, int64(10))
	W = bf
	f = f + 1
	goto W
T:
	aG = aF
	G = f
	goto e
V:
	aG = X
	G = k
	goto e
N:
	a0 = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a0)
	goto O
P:
	H = k
	goto Q
f:
	as = ar
	goto r
g:
	if r < 0 {
		goto X
	}
Y:
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(l+L))) = uint8(a6)
	if uint32(n) < uint32(g) {
		goto Z
	}
	N = g
aa:
	ab = aL
	O = ap - N
	P = l + N - 1
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		ar = L
		goto f
	}
	aM = 10
	aN = base.I64_div_u_s(ab, aM)
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab-aN*aM))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(a7)
	aq = 1
	ab = aN
	O = O + aq
	P = P - aq
	goto ab
q:
	a4 = 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a4)
	ar = 1
	goto f
ac:
	aJ = r >> 63
	aK = r ^ aJ - aJ
	if uint32(g) <= uint32(n) {
		goto ad
	}
	aa = aK
	K = n
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == K {
		goto af
	}
	bi = base.I64_div_u_s(aa, int64(10))
	aa = bi
	K = K + 1
	goto ae
p:
	ap = base.I32_wrap_i64(int64(uint64(r) >> 63))
	Z = r
	g = ap
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 0 {
		goto ac
	}
	bh = base.I64_div_s(Z, int64(10))
	Z = bh
	g = g + 1
	goto ag
ad:
	aL = aK
	L = g
	goto g
af:
	aL = aa
	L = n
	goto g
X:
	a5 = 45
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a5)
	goto Y
Z:
	N = n
	goto aa
s:
	m.StepsLeft = a
	return 0
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b|j != 0 {
		goto b
	}
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= uint32(b) {
		goto d
	}
	if b == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[68])))
	e = p
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto f
	}
	h = 262
g:
	i = h
	goto c
d:
	m.StepsLeft = c - 1
	d = Fn9578(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto i
	}
j:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
	goto a
h:
	m.StepsLeft = c
	return 0
i:
	base.MemoryCopy(m, g, f, b)
	goto j
e:
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	e = n
	goto a
f:
	h = 6
	goto g
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, s, t, u, v, w, e, p, x, y, z, j, g, A, h int32
	var B, f, C, k, D, q, r, l, n, o, E, F, c int32
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(base.B2i32(l1 == i) == base.B2i32(l2 != i)) != 0 {
		c = 2
		goto a
	}
	d = 0
	s = *(*int32)(unsafe.Add(b, _consts[69]))
	if s == d {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[70]))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[71]))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[72]))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[73]))
	e = base.B2i32(w != 0)
b:
	if e != 1 {
		c = 10
		goto a
	}
	if uint32(l1) < uint32(l2) {
		goto d
	}
	p = 0
e:
	if p == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z == 91 {
		goto g
	}
	f = 0
	C = m.G0
	k = C - 16
	m.G0 = k
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) == f {
		goto h
	}
	q = f
i:
	m.G0 = k + 16
	if q != 0 {
		goto j
	}
	r = 3
k:
	l = l1
	n = l2
	o = r
c:
	m.StepsLeft = a - 1
	E = Fn8786(m, l0, o, l, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	c = E
a:
	m.StepsLeft = a
	return c
d:
	p = l1
	goto e
f:
	m.StepsLeft = a - 1
	x = Fn8786(m, l0, 3, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return x
	}
l:
	m.StepsLeft = a
	return 0
g:
	j = 1
	if l2-l1 < 2 {
		c = j
		goto a
	}
	g = l2 - 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A != 93 {
		c = j
		goto a
	}
	h = l1 + 1
	if uint32(g) <= uint32(h) {
		c = j
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B|32 == 118 {
		l = h
		n = g
		o = 2
		goto c
	}
	l = h
	n = g
	o = 1
	goto c
h:
	m.StepsLeft = a - 1
	D = Fn8755(m, k+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = base.B2i32(D == 0)
	goto i
j:
	r = f
	goto k
}
func Fn8815(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u, v int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g != 7 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn11466(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	e = Fn11475(m, o, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 1 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn9677(m, e, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = v + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	r = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	goto e
}
func Fn8874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, d, n, o, p, q, r, s, e int32
	var t, u, v, w, x int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn8873(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, u, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn12087(m, c+28, 0, 8931676, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, n, o, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn9527(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	m.StepsLeft = a - 1
	i = Fn12087(m, c+28, 0, 8931667, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn8975(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, n, d, e, o, i, p, q, r, f, s, t int32
	var g int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == 8 {
		goto e
	}
	d = 0
f:
	m.StepsLeft = b - 1
	e = Fn8976(m, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = 2
		goto b
	}
	if h == 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	f = Fn1797(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 776
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 8
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	g = 3
	goto b
i:
	m.StepsLeft = b - 1
	Fn13130(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, f, l, n, o, p, q, r, e, s, t int32
	var g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn26287(m, l0)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn11469(m, 75655496, d, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	n = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if n&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn9549(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
f:
	*(*int32)(unsafe.Add(b, uint32(f))) = e
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	goto d
e:
	m.StepsLeft = a - 1
	o = Fn9525(m, 12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto f
}
func Fn9010(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, l, n, e, o, p, q, r, s, t int32
	var u, f int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	m.StepsLeft = c - 1
	i = Fn9652(m, h, 8470482, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = c - 1
	e = Fn11718(m, l, 8394278, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = c - 1
	s = Fn11718(m, q, 8395580, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 3
	goto d
}
func Fn9056(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, d, e, f, n, o, p, q, r, s, t int32
	var u, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	j = Fn9652(m, i, 9052008, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l - 32
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn12116(m, 8465838, 0)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	o = Fn9019(m, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	t = Fn9035(m, f, q, r, s)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	g = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto e
	}
	goto d
f:
	g = 3
	goto g
}
func Fn9195(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, a, j, k, l, e, f, g, n, o, p, q, r, h int32
	d = 0
	i = m.G0
	a = i - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 112
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	m.StepsLeft = c - 1
	k = Fn9652(m, j, 8630345, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if e < 0 {
		goto d
	}
	g = e
e:
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	p = Fn9186(m, n, g, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	g = f
	goto e
f:
	m.StepsLeft = c - 1
	Fn9114(m, 8629106, 8, 8559211, 0)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
	goto g
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, f, j, k, l, n, e, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if 2 <= uint32(l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[68])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b - 1
	Fn9239(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	d = Fn9578(m, l2, 1, 24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l2 != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(j)
	e = d
	goto a
b:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, f, l1, l2)
	goto h
d:
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	e = k
	goto a
e:
	g = 6
	goto f
}
func Fn9253(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, g, h, o, j, v, k, p, l, n, w, q, x, r int32
	var d, i, y, z, e, f, A, s, B, C, D int32
	_, _ = y, C
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn11434(m, l0, 8839304, 10)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	g = 8839304
	h = 0
	m.StepsLeft = a - 1
	Fn26108(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn26279(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g == o {
		goto d
	}
	j = o - g
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[79]))))
	if v != 0 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[80]))
	if k == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)))
	if p == 0 {
		d = h
		goto a
	}
	l = p
	n = k + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26289(m, g, l, j)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(n)))
	if r != 0 {
		l = r
		n = n + 4
		goto e
	}
	d = h
a:
	i = d
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e = Fn26287(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn9575(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(e+s))) = uint8(B)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	C = Fn11477(m, l0, 8839304, 10, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	i = 0
	goto h
l:
	d = q + 1
	goto a
f:
	q = l + j
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if x == 61 {
		goto l
	}
	goto g
i:
	m.StepsLeft = a - 1
	y = Fn11496(m, l0, 8839304, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
j:
	base.MemoryCopy(m, s, i, e)
	goto k
}
func Fn9318(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 {
	case 0:
		a = l0
		goto b
	case 1, 3, 4, 5, 7:
		goto a
	case 2:
		goto c
	case 6:
		goto g
	case 8:
		goto d
	default:
	}
	switch l0 - 27 {
	case 0:
		goto h
	case 1:
		goto d
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto e
	default:
	}
	switch l0 - 41 {
	case 0:
		goto e
	case 1, 2:
		goto a
	case 3:
		goto i
	default:
	}
	switch l0 - 48 {
	case 0:
		goto j
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if l0 == 20 {
		goto k
	}
	if l0 == 58 {
		goto f
	}
	if l0 == 63 {
		goto c
	}
	if l0 != 73 {
		goto a
	}
	return 6
b:
	return a
a:
	a = 1
	goto b
f:
	return 11
g:
	return 10
e:
	return 9
c:
	return 8
h:
	return 7
i:
	return 5
k:
	return 4
d:
	return 3
j:
	return 2
}
func Fn9486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, q, h, d, r, D, E, i, j, F, s, k int32
	var t, e, f, G, u, H, I, v, l, w, n, o, J, g, K, L int32
	var N, O, x, P, y, Q, R, S, p int32
	_ = D
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	B = Fn9652(m, A, 8870543, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto f
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	if q != 0 {
		goto h
	}
	h = 75657072
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto j
	}
	i = r
k:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(F|i)<<2)))
	if s == -1 {
		goto b
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == d {
		n = k
		goto c
	}
	e = k
	f = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(G != i) != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != H {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn26274(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		n = e
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto b
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != d {
		e = l
		f = w
		goto l
	}
	n = l
c:
	o = n
m:
	if o != 0 {
		goto n
	}
	g = 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	L = Fn9463(m, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	y = 3
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != 23988400 {
		p = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn11712(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = y
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto g
h:
	h = q
	goto i
j:
	m.StepsLeft = b - 1
	D = Fn11997(m, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = E
	goto k
b:
	o = 0
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	g = J
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 16
	x = 2
	m.StepsLeft = b - 1
	Fn9413(m, g, 0, 8, x, 1, 46, 8998692, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = x
	goto e
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, f, h, p, z, e, j, A, q, c, r, B, k, l, C int32
	var D, E, s, t, u, F, v, w, G, H, i, x, y, I, n, J int32
	var K, L, N, g int32
	var O, P int64
	_, _ = D, F
	o = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		g = o
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 5:
		goto e
	case 4:
		goto f
	default:
		g = o
	}
a:
	m.StepsLeft = b
	return g
f:
	n = 0
	if l2 == n {
		g = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = P
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	N = K | L&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(N)
	g = n
	goto a
e:
	y = 0
	if l2 == y {
		g = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	h = l0 + 66
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	A = Fn26273(m, 8828135, j, 4)
	a = m.M
	b = m.StepsLeft
	if A == p {
		goto h
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn26300(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		i = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	B = Fn26278(m, h, 43)
	a = m.M
	b = m.StepsLeft
	if B == r {
		goto i
	}
	l = p
j:
	m.StepsLeft = b - 1
	C = Fn26278(m, h, 101)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	s = j
l:
	if s&255 == 97 {
		goto m
	}
	w = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if w&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn26112(m, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 17053
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 17054
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 17055
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17056
	m.StepsLeft = b - 1
	H = Fn26250(m, c)
	a = m.M
	b = m.StepsLeft
	i = H
b:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto o
	}
	x = -1
p:
	m.StepsLeft = b
	return x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	i = 0
	goto b
i:
	if j == 114 {
		goto q
	}
	k = 4
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
	goto j
q:
	k = 8
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	D = Fn26073(m, f, 2, e+16)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = E
	goto l
m:
	t = 0
	m.StepsLeft = b - 1
	u = Fn26073(m, f, 3, t)
	a = m.M
	b = m.StepsLeft
	if u&1 == t {
		goto s
	}
t:
	v = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
	m.StepsLeft = b - 1
	F = Fn26073(m, f, 4, e)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	x = 0
	goto p
}
func Fn9557(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 9)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 96)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = q ^ (r ^ (d + 92))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9558(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 10)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 112)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i = q ^ (r ^ (d + 108))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9559(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 128
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 11)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+124))
	i = q ^ (r ^ (d + 124))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9560(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+156))
	i = q ^ (r ^ (d + 156))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9561(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 192
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 13)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+188))
	i = q ^ (r ^ (d + 188))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9562(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 224
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 14)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+220))
	i = q ^ (r ^ (d + 220))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9563(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 15)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+252))
	i = q ^ (r ^ (d + 252))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9564(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 320
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 320)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+316))
	i = q ^ (r ^ (d + 316))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9565(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 384
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 17)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 384)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+380))
	i = q ^ (r ^ (d + 380))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9566(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 23)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+1020))
	i = q ^ (r ^ (d + 1020))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, f, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, e int32
	var w int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h&33554431 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	t = Fn10206(m, l0, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	Fn12037(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = -1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if f&65280 != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	l = Fn10206(m, c, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn10241(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	e = 0
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn9799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	o := m.M
	var f, c, i, j, g, d, k, l, a, h, n, e int32
	f = 0
	if l1 == f {
		e = f
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(o, uint32(l0))))
	i = 255
	if base.B2i32(base.B2i32(c == 95)|base.B2i32(126 < uint32(c))|base.B2i32(229 < uint32((c-91)&i)) == 0)&base.B2i32(uint32((c-123)&i) < 230) != 0 {
		e = f
		goto a
	}
	j = 1
	g = l0 + j
	d = l1 - j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = base.B2i32(d == 0)
	if d == 0 {
		e = k
		goto a
	}
	l = 1
	a = int32(*(*uint8)(unsafe.Add(o, uint32(g))))
	h = 255
	n = 229
	if base.B2i32(126 < uint32(a))|base.B2i32(245 < uint32((a-58)&h))|base.B2i32(a == 95)|(base.B2i32(uint32(n) < uint32((a-91)&h))|base.B2i32(uint32(n) < uint32((a-123)&h))) != 0 {
		g = g + l
		d = d - l
		goto b
	}
	e = k
a:
	m.StepsLeft = b
	return e
}
func Fn9807(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, t, j, u, v, k, l, n int32
	var o, w, x, e, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 127
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	u = Fn9639(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto e
	}
	k = 9
	l = d
	n = j
f:
	o = 0
	m.StepsLeft = a - 1
	Fn9615(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = 4
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = e
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn9614(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = h
		l = 0
		n = i
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto a
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, l, B, C, D, E, e, n, o, F, G, f, g, H, p int32
	var h, q, c, d, I, r, J, K, s, i, t, j, k, u, L, N int32
	var O, v, w, P, Q, R, S, x, y int32
	_ = F
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch z - 6 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 34, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	n = e + 88
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	f = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(g+(H|f)<<2)))
	if p == -1 {
		goto c
	}
	h = p + g
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == l2 {
		j = h
		goto d
	}
	c = h
	d = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(I != f) != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r != J {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn26274(m, d+16, l2+16, r)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		j = c
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto c
	}
	i = s + g
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != l2 {
		c = i
		d = t
		goto k
	}
	j = i
d:
	k = j
l:
	if k == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if L&4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = E
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	l = Fn10215(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O == 8 {
		goto o
	}
	y = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	F = Fn11997(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = G
	goto j
c:
	k = 0
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != e {
		goto f
	}
	goto n
o:
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, l2, v, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	x = v
r:
	y = x
	goto p
q:
	x = 3
	goto r
}
func Fn9991(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, h, i, d, r, s, g, j, k, t, u, e, f, l, n int32
	var o, p, v, w int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	i = 9104388
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s&64 != 0 {
		e = i
		f = d
		goto a
	}
	g = 9028120
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		e = g
		f = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		e = g
		f = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	l = k
	n = u
	o = g
	p = d
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	v = Fn12089(m, 0, 8389162, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return v
a:
	l = h
	n = h
	o = e
	p = f
	goto c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = i
	f = r
	goto a
d:
	m.StepsLeft = c
	return 0
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, g, y, z, h, A, i, n, B, o, C, d, p, q, r int32
	var D, s, t, E, f, F, j, G, H, u, I, J, e, v, k, K int32
	var w, L, N, O, P, l int32
	c = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if x != 256 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y != 64 {
		d = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if z != 6 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	i = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if h == i {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != B {
		d = c
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn26274(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(C == 0)
a:
	p = d
f:
	if p != 0 {
		goto g
	}
	f = 0
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if F != 256 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if G != 64 {
		e = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H != 6 {
		e = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 7 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn26274(m, u+16, 8867276, 7)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(J == 0)
b:
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	L = Fn10010(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		l = c
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn10017(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
d:
	m.StepsLeft = b
	return l
e:
	p = 1
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	r = Fn9970(m, l0, 184, q, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
		goto i
	default:
	}
j:
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E | 131072
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b
	return 0
i:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto j
h:
	v = 0
	m.StepsLeft = b - 1
	k = Fn9970(m, l0, 200, v, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
	default:
		l = k
		goto d
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	m.StepsLeft = b
	return k
}
func Fn10230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, f, p, q, g, r, e, h, i, j, s, k, t int32
	var l, u int32
	n = m.G0
	c = n - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn10198(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(p) < uint32(l1) {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 20
	r = *(*int32)(unsafe.Add(a, uint32(q+l1*g-g)))
	e = r + 16
c:
	if e != 0 {
		goto d
	}
	h = 9104388
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e != 0 {
		goto f
	}
	i = 9104388
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e != 0 {
		goto h
	}
	j = 9104388
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8750597, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = 9029317
	goto e
f:
	i = e
	goto g
h:
	j = 9040333
	goto i
j:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, k, l, n, d, o, p, q, r, s, g, t, e int32
	var u, c, v int32
	var w int64
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8750758, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	if i != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if j != 0 {
		goto d
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if l == 0 {
		c = l0
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 10 {
		goto f
	}
	e = l0
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = e
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 75657976
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		goto h
	}
	g = d + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if t == 0 {
		c = g
		goto b
	}
	e = g
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	r = Fn10277(m, l0, l1, 2, int32(uint32(q)>>31), l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
}
func Fn10571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, g, h, p, q, i, r, d, s, t, u, e int32
	var v, j, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto c
	}
	f = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p == 0 {
		goto e
	}
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn10568(m, f, i, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12036(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 56
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto d
e:
	m.StepsLeft = b - 1
	Fn10274(m, g, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = 75657976
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto h
}
func Fn10575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, f, p, q, d, r, g, s, h, t, u, v int32
	var e, w, i, x, j, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	f = c
e:
	m.StepsLeft = b - 1
	Fn10576(m, l0+16, l0+k, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12036(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12036(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, f, q, r, d, s, g, t, h, u, v int32
	var w, e, x, i, y, j, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	f = c
e:
	m.StepsLeft = b - 1
	Fn10568(m, l0+k, l0+l, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12036(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12036(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j + 1
		if e < j {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			l = 0
			n = 1105199104
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn10590(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn10597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j - 1
		if j <= e {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			l = 2097152
			n = -1042284544
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn10596(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn10672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, d, p, q, e, r, f, s, g, t, u int32
	var v, w, h, x, i int32
	var y int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn10293(m, l0+4, l, c+12, n+o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	i = l1 + 28
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12036(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto d
}
func Fn10683(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, b, e, d, l, n, f, o, p, g, h int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
b:
	h = i + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.StepsLeft = c
	return l1 + 28
a:
	if e == 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	d = Fn9551(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	g = d
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
e:
	m.StepsLeft = c
	return 0
}
func Fn10744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, n, o, d, i, p, e, q, c, j, k, r, s, t int32
	var u, v, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h == 0 {
		goto c
	}
	d = g
	i = h
d:
	if i&255 == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn11866(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	c = e
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	m.StepsLeft = b - 1
	Fn10274(m, f, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
		d = 75657976
		i = o
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = p
	goto f
}
func Fn10928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, e, s, t, d, u int32
	var f, v, g, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	e = 0
	m.StepsLeft = b - 1
	Fn12112(m, e, 8662730, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12036(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	p = Fn10221(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r))) = p
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn10983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, i, d, j, o, k, p, q, r, s, e, f, t int32
	var l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + n
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h - 1
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j) <= uint32(i) {
		goto b
	}
	k = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+k*20)+11)))
	if q&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn10982(m, l0, l1, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = b
	return r
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l1 + 28
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if o&64 == 0 {
		goto a
	}
	k = j
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	goto f
}
func Fn11085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var e, w, x, y, z, A, B, C, f, D, E, F, G, H, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d {
	case 0:
		g = c
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	f = 2
	D = *(*int32)(unsafe.Add(a, uint32(C+d&255<<(uint(f)%32))))
	m.StepsLeft = b - 1
	E = Fn11352(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(B+E<<(uint(f)%32))))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	e = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<(uint(e)%32))))
	m.StepsLeft = b - 1
	x = Fn11352(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(u+x<<(uint(e)%32))))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return z
f:
	m.StepsLeft = b
	return c | 1
e:
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s | 1
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn10663(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[85])) = n
	m.StepsLeft = b - 1
	Fn11398(m, l, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
}
func Fn11128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, c, j, k, f, l, n, g, o, p, q, r int32
	var s, t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[85])) = q
	m.StepsLeft = b - 1
	Fn11398(m, d, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	goto a
d:
	m.StepsLeft = b - 1
	Fn9571(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn11129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, h, n, o, c, i, j, k, p, f, l, q, d, r, s int32
	var t int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n == 0 {
		goto b
	}
	c = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	f = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = u
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[85])) = s
	m.StepsLeft = b - 1
	Fn11398(m, e, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn10274(m, g, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 75657976
		goto c
	}
f:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if p == 0 {
		d = k
		goto a
	}
	f = k
	goto e
}
func Fn11141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, g, h, o, c, i, e, p, q, f, j, r, k, s, t int32
	var u, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto a
	}
	c = d
	i = g
b:
	if 2 <= uint32(i) {
		goto c
	}
	l = l1 + 28
d:
	m.StepsLeft = b
	return l
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	c = h + 8
	i = o
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + q
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if s != 1 {
		l = k
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn10297(m, l0, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	m.StepsLeft = b
	return t
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn11190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, g, G, H, h, c, I, i, d, J, K, L, j, k int32
	var N, e, O, l, P, n, Q, R, S int32
	var T int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p - 1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
		h = 0
	}
l:
	c = h
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(K)
	T = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	L = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	j = d
	k = 262
n:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if O == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12036(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S + 28
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn11727(m, E)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	if F != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto l
j:
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c = D
	goto a
i:
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	c = B
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	c = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	c = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	c = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+188))
	c = G
	goto a
m:
	j = c
	k = 6
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn11219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, g, c, l, n, h, o, i, p, q, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if c&e != 0 {
		goto c
	}
	h = c
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 1 {
		goto e
	}
	i = 75663112
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	if q != 3 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if v == 1 {
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	n = *(*int32)(unsafe.Add(a, uint32(l+c)))
	h = n
	goto d
e:
	i = 75663116
	goto f
g:
	m.StepsLeft = b - 1
	Fn10247(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn10283(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l2 + g
	switch l0 - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if h != 8 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = n + 1
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a - 1
	Fn12106(m, 2, 8502418, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn12112(m, e, 8502376, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn12112(m, d, 8502395, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if i == 8 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn11436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, e, f, C, r, g, s, c, d, D, h, E, i int32
	var j, k, t, u, v, l, w, n, x, o, y, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto e
	}
	e = q
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f+(C|e)<<2)))
	if r == -1 {
		goto a
	}
	g = r + f
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == l1 {
		p = g
		goto b
	}
	c = g
	d = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != e) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != E {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = d + 16
	k = l1 + 16
	t = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto i
	}
	n = u - v
d:
	if n == 0 {
		p = c
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto a
	}
	o = x + f
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		c = o
		d = y
		goto g
	}
	p = o
b:
	m.StepsLeft = b
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	A = Fn11998(m, l1+16, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = B
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto h
	}
	n = i
	goto d
}
func Fn11441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, f, i, e int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 280
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24013224
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	if uint32(l0) < 9 {
		e = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	f = 0
	m.StepsLeft = b - 1
	Fn9522(m, f, 9007104, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn11510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, e, l, f, n, g, h, c, o, p, d int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + (n|l1)<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = h + f
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 == o {
		goto f
	}
c:
	g = c + 12
	goto e
b:
	m.StepsLeft = b
	return d
a:
	d = 0
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) <= uint32(l1) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = k + l1<<4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 0 {
		d = e
		goto b
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		d = c
		goto b
	}
	goto c
	goto c
}
func Fn11645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, f, e, g, o, p, q, r, s, h, i int32
	_ = p
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn9661(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn9575(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+f))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	p = Fn11635(m, g, o, e, 8675047, 11, e, 1, c, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[45]))
	if s != 0 {
		goto e
	}
	h = 0
f:
	i = h
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	i = -1
	goto g
c:
	base.MemoryCopy(m, f, l2, l3)
	goto d
e:
	h = -1
	goto f
}
func Fn11907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, d, e, f, g, w, o, h, i, j, p, q, r, k, s int32
	var l, t, u, x, y, c, z, A int32
	var B, C float64
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != v {
		c = 0
		goto a
	}
	d = 1
	switch n - d {
	case 0, 1, 2:
		c = d
		goto a
	case 3, 7, 8:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	default:
	}
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.B2i32(z == A)
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == u {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn11526(m, t, u, 7965, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.StepsLeft = a
	return base.B2i32(x == 0)
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	w = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != w {
		c = 0
		goto a
	}
	o = 16
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = e + o
	j = f + o
	p = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto i
	}
	l = q - r
b:
	m.StepsLeft = a
	return base.B2i32(l == 0)
d:
	B = *(*float64)(unsafe.Add(b, uint32(l0)))
	C = *(*float64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.F64_eq(B, C)
i:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto h
	}
	l = h
	goto b
g:
	m.StepsLeft = a
	return 0
}
func Fn11960(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, P, ak, Q, al, R, am, an, S, ao, c, x, f, g, y, ap int32
	var T, o, z, aq, ar, p, A, as, at, h, B, C, U, au, av, D int32
	var E, V, aw, ax, F, q, i, G, ay, W, r, H, az, aA, s, I int32
	var aB, aC, t, aD, X, aE, aF, Y, Z, aa, aG, aH, k, aI, d, ab int32
	var e, l, ac, J, K, aJ, ad, aK, ae, aL, aM, aN, u, af, aO, ag int32
	var aP, j, ah, n, aQ, v, L, aR, aS, w, N, aT, aU, ai, O, aV int32
	var aW, aX int32
	var aY int64
	m.StepsLeft = b - 1
	Fn12037(m, l0+128)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = P
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if ak == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = al - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn12036(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto e
	}
f:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = S
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ao == S {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aH != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	ab = *(*int32)(unsafe.Add(a, _consts[94]))
	e = ab + k*12
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == d {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != ac {
		goto r
	}
	u = l
s:
	if 4294967293 < uint32(u-1) {
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if af == 255 {
		goto g
	}
	aO = af - 1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(aO)
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ag != 255 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ah) < uint32(j) {
		goto v
	}
	n = ah
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto x
	}
	w = j
	N = j*24 + 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == n {
		O = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+N))))
	if aU != 0 {
		ai = w
		goto h
	}
	w = w + 1
	N = N + 24
	goto y
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = c + 32
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(g) < uint32(f) {
		goto z
	}
	y = g
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = ap & 4
	if T != 0 {
		goto B
	}
	p = g
	A = g*24 + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == y {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+A))))
	if at != 0 {
		h = p
		goto i
	}
	p = p + 1
	A = A + 24
	goto C
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) < uint32(q) {
		goto D
	}
	G = i
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = ay & 4
	if W == 0 {
		goto F
	}
	s = i
	I = i<<4 | 8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == G {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+I))))
	if aC != 0 {
		t = s
		goto l
	}
	s = s + 1
	I = I + 16
	goto G
z:
	y = f
	goto A
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if T != 0 {
		goto H
	}
	D = h
	E = h*24 + 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == f-1 {
		goto m
	}
	V = D + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+E))))
	if ax == 0 {
		D = V
		E = E + 24
		goto I
	}
	F = V
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	goto j
B:
	o = g
	z = g<<4 | 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == y {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+z))))
	if ar != 0 {
		h = o
		goto i
	}
	o = o + 1
	z = z + 16
	goto J
m:
	F = f
	goto n
H:
	B = h
	C = h<<4 + 24
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == f-1 {
		goto m
	}
	U = B + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+C))))
	if av == 0 {
		B = U
		C = C + 16
		goto K
	}
	F = U
	goto n
o:
	if aa != 3 {
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aG)
	m.StepsLeft = b
	return
D:
	G = q
	goto E
k:
	aa = 3
	goto o
l:
	aD = base.B2i32(uint32(q) <= uint32(t))
	if uint32(q) <= uint32(t) {
		goto L
	}
	X = 2
M:
	if aD|W != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*24)+20))
	if aF != 0 {
		goto O
	}
	Y = 2
P:
	Z = Y
Q:
	aa = Z
	goto o
F:
	r = i
	H = i*24 + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == G {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+H))))
	if aA != 0 {
		t = r
		goto l
	}
	r = r + 1
	H = H + 24
	goto R
L:
	X = 3
	goto M
N:
	Z = X
	goto Q
O:
	Y = 1
	goto P
S:
	aW = *(*int32)(unsafe.Add(a, _consts[94]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(aW+aX*12)+4)) = aV + 1
	goto a
b:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	goto S
r:
	J = ac
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == J {
		m.StepsLeft = b - 1
		Fn11464(m, k)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(e)))
		u = aN
		goto s
	}
	K = ab + J*12
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if d != aJ {
		aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
		J = aM
		goto T
	}
	if 4294967293 < uint32(l-1) {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	if ad == 255 {
		goto p
	}
	aK = ad - 1
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(aK)
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ae != 255 {
		goto U
	}
V:
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	m.StepsLeft = b - 1
	Fn11464(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	aL = ae + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aL)
	goto V
t:
	aP = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aP)
	goto u
v:
	n = j
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	goto b
h:
	O = ai
	goto c
x:
	v = j
	L = j<<4 | 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == n {
		O = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+L))))
	if aS != 0 {
		ai = v
		goto h
	}
	v = v + 1
	L = L + 16
	goto W
}
func Fn11970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, g, k, l, n, o, d, h, p, q, c, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(d^-1) < uint32(l1) {
		goto d
	}
	h = l1 + d
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h | 4095
	m.StepsLeft = a - 1
	p = Fn9577(m, e, h&-4096+4096, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12108(m, 1, 8417448, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	if uint32(l1) <= 255 {
		goto e
	}
	f = l1 | 4095
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = l1&-4096 + 4096
	if uint32(f) <= 2097150 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn9575(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 255
	m.StepsLeft = a - 1
	i = Fn9563(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = i
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	k = Fn9567(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn11992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, d, h, l, n, o, p, q, c, r, s, t, u, f int32
	var i, v, g int32
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return g
c:
	if i != 10 {
		g = f
		goto b
	}
	v = 10
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(v)
	g = f + 1
	goto b
d:
	d = 0
	h = 42
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == d {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, e+15, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if o != 0 {
		goto g
	}
	c = -1
h:
	if base.B2i32(c == -1)|base.B2i32(c == 10) != 0 {
		f = d
		i = c
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(c)
	d = d + 1
	h = c
	goto e
f:
	f = l2
	i = h
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	c = q
	goto h
}
func Fn12050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, h, r, i, s, j, k, e, t, u, f, v int32
	var g, d, l, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = n, w, A, G
	n = 75659152
	c = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, _consts[96]))
	s = *(*int32)(unsafe.Add(b, _consts[97]))
	j = i + (s|c)<<2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == -1 {
		goto b
	}
	e = k + i
	t = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if c == t {
		goto h
	}
i:
	j = e + 12
	goto g
j:
	if f != 0 {
		goto k
	}
	g = 0
l:
	d = g & -4
	l = g & 3
	if l != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	A = Fn11497(m, d, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if C == 0 {
		goto n
	}
d:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12051(m, l1&-4, l1&3, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	goto j
b:
	f = 0
	goto c
f:
	p = *(*int32)(unsafe.Add(b, _consts[98]))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[96]))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if r != 0 {
		f = h
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if u == 0 {
		f = e
		goto c
	}
	goto i
k:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto l
m:
	m.StepsLeft = a - 1
	w = Fn11497(m, 75659152, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = y & -129
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12051(m, d, l, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
n:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = D & -129
	m.StepsLeft = a - 1
	Fn11498(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9572(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn11497(m, 75659152, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, g, h, i, s, f, j, t int32
	var e, u int32
	var v int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn9652(m, l, 8389961, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn12060(m, p, q, 0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&65280 == 0 {
		e = d
		goto c
	}
	if g&255 == 10 {
		goto d
	}
	f = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	e = f
c:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if s == 0 {
		e = i
		goto c
	}
	f = i
	goto e
}
func Fn12157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var l, e, f, c, n, o, d, g, p, q, a, h, i, j, r int32
	l = *(*int32)(unsafe.Add(k, uint32(l0)+24))
	e = base.I32_rotl(l, int32(15))
	f = l ^ 15104
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = l1 + c
		o = int32(*(*uint8)(unsafe.Add(k, uint32(n))))
		if o == 0 {
			a = e
			h = f
			break
		}
		d = (f + o) * 9
		g = base.I32_rotl(d+e, int32(7)) * 5
		if c == -2 {
			a = g
			h = d
			break
		}
		p = int32(*(*uint8)(unsafe.Add(k, uint32(n+1))))
		if p == 0 {
			a = g
			h = d
			break
		}
		q = (d + p) * 9
		e = base.I32_rotl(q+g, int32(7)) * 5
		f = q
		c = c + 2
		continue
		break
	}
	i = a ^ h + base.I32_rotl(a, int32(14))
	j = a ^ i + base.I32_rotl(i, int32(26))
	r = j ^ i + base.I32_rotl(j, int32(5))
	m.StepsLeft = b
	return r ^ j + base.I32_rotl(r, int32(24)) | -2147483648
}
func Fn12348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var u, e, f, v, d, w, o, h, i, j, x, y, p, z, q, k int32
	var r, s, t, a, g, A, B, C, l, D, E, n int32
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn12343(m, l2, l0, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	d = l0
i:
	if l2 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+361)))
	if w&8 == 0 {
		goto c
	}
	o = 8998736
	if base.B2i32(d == o)|0 != 0 {
		goto d
	}
	if d == 0 {
		goto j
	}
	h = d
	i = o
	j = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(x)+uint32(_consts[99]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[99]))))
	q = y - z
	if q != 0 {
		r = q
		goto l
	}
	if j == 0 {
		goto d
	}
	k = 1
	if p != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto k
	}
d:
	r = 0
l:
	s = r
m:
	if s != 0 {
		goto c
	}
	switch int32(1542) {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		t = 8681942
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto e
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch int32(43) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto e
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	t = 8731345
r:
	a = t
a:
	*(*int32)(unsafe.Add(c, uint32(e)+4)) = a
	*(*int32)(unsafe.Add(c, uint32(e))) = d
	g = 0
	m.StepsLeft = b - 1
	Fn12323(m, l2, 8, 1543, 2, d, g, g, g, 9075144, e)
	c = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = g
bu:
	if f == 0 {
		n = l
		goto f
	}
	D = *(*int32)(unsafe.Add(c, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, f)
	c = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = l
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
g:
	n = 0
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	d = f
	goto i
c:
	m.StepsLeft = b - 1
	B = Fn12347(m, l2, d)
	c = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = B
	goto bu
j:
	s = -1
	goto m
bt:
	a = 8629644
	goto a
bs:
	a = 8401239
	goto a
br:
	a = 8692800
	goto a
bq:
	a = 8692829
	goto a
bp:
	a = 8638609
	goto a
bo:
	a = 8785936
	goto a
bn:
	a = 8780576
	goto a
bm:
	a = 8461219
	goto a
bl:
	a = 8544162
	goto a
bk:
	a = 8631165
	goto a
bj:
	a = 8425707
	goto a
bi:
	a = 8544240
	goto a
bh:
	a = 8543967
	goto a
bg:
	a = 8542598
	goto a
bf:
	a = 8392027
	goto a
be:
	a = 8639732
	goto a
bd:
	a = 8426329
	goto a
bc:
	a = 8483731
	goto a
bb:
	a = 8640427
	goto a
ba:
	a = 8624791
	goto a
a9:
	a = 8728108
	goto a
a8:
	a = 8708779
	goto a
a7:
	a = 8773039
	goto a
a6:
	a = 8482815
	goto a
a5:
	a = 8595345
	goto a
a4:
	a = 8776508
	goto a
a3:
	a = 8390682
	goto a
a2:
	a = 8394906
	goto a
a1:
	a = 8777938
	goto a
a0:
	a = 8752556
	goto a
aZ:
	a = 8753998
	goto a
aY:
	a = 8724777
	goto a
aX:
	a = 8542193
	goto a
aW:
	a = 8394637
	goto a
aV:
	a = 8752580
	goto a
aU:
	a = 8624718
	goto a
aT:
	a = 8657400
	goto a
aS:
	a = 8648207
	goto a
aR:
	a = 8501561
	goto a
aQ:
	a = 8513014
	goto a
aP:
	a = 8395032
	goto a
aO:
	a = 8541830
	goto a
aN:
	a = 8632425
	goto a
aM:
	a = 8482748
	goto a
aL:
	a = 8728551
	goto a
aK:
	a = 8482936
	goto a
aJ:
	a = 8474501
	goto a
aI:
	a = 8543429
	goto a
aH:
	a = 8802958
	goto a
aG:
	a = 8509274
	goto a
aF:
	a = 8797621
	goto a
aE:
	a = 8393635
	goto a
aD:
	a = 8731536
	goto a
aC:
	a = 8536403
	goto a
aB:
	a = 8724398
	goto a
aA:
	a = 8799195
	goto a
az:
	a = 8545328
	goto a
u:
	a = 8552926
	goto a
C:
	a = 8667416
	goto a
ax:
	a = 8392058
	goto a
aw:
	a = 8516641
	goto a
e:
	a = 8446483
	goto a
av:
	a = 8803223
	goto a
aj:
	a = 8667077
	goto a
au:
	a = 8657499
	goto a
at:
	a = 8603303
	goto a
ao:
	a = 8639328
	goto a
an:
	a = 8804144
	goto a
q:
	a = 8446752
	goto a
p:
	a = 8390758
	goto a
ag:
	a = 9036474
	goto a
ah:
	a = 8716543
	goto a
D:
	a = 9051838
	goto a
E:
	a = 9040023
	goto a
af:
	a = 9038888
	goto a
ae:
	a = 8758864
	goto a
W:
	a = 8780768
	goto a
z:
	a = 9038905
	goto a
ak:
	a = 8709579
	goto a
T:
	a = 8780292
	goto a
S:
	a = 8788888
	goto a
U:
	a = 8787634
	goto a
as:
	a = 8779924
	goto a
V:
	a = 8459358
	goto a
ay:
	a = 8459498
	goto a
al:
	a = 8780217
	goto a
ad:
	a = 9038875
	goto a
y:
	a = 8459437
	goto a
R:
	a = 8780371
	goto a
Q:
	a = 8780409
	goto a
aa:
	a = 8780254
	goto a
P:
	a = 8780331
	goto a
O:
	a = 8596045
	goto a
Z:
	a = 8596005
	goto a
N:
	a = 8595963
	goto a
ar:
	a = 8770943
	goto a
am:
	a = 8788772
	goto a
M:
	a = 8596506
	goto a
L:
	a = 8700026
	goto a
Y:
	a = 8717098
	goto a
K:
	a = 8715786
	goto a
ai:
	a = 9011724
	goto a
ac:
	a = 8659349
	goto a
ab:
	a = 8659500
	goto a
X:
	a = 8443253
	goto a
J:
	a = 8780474
	goto a
I:
	a = 8780444
	goto a
G:
	a = 8505900
	goto a
H:
	a = 8780550
	goto a
ap:
	a = 8459395
	goto a
F:
	a = 8780521
	goto a
aq:
	a = 8569017
	goto a
B:
	a = 9038930
	goto a
A:
	a = 8716201
	goto a
x:
	a = 8655637
	goto a
w:
	a = 8655607
	goto a
v:
	a = 8446697
	goto a
n:
	a = 8543765
	goto a
t:
	a = 8682903
	goto a
s:
	a = 8681977
	goto a
}
func Fn12578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, d, c, k, l, n, f, o, h, i, p, q, r, s, g int32
	_ = k
	e = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n&2 != 0 {
		goto d
	}
	h = e
	i = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	Fn12230(m, p, 8117, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if r&2 != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = s
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
b:
	g = 0
	goto a
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	k = Fn12533(m, l0, c, 521, 2, c, c, c, c, 9086344, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = c
		goto a
	}
f:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	h = f
	i = o
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = i
	goto h
}
func Fn12583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, aJ, c, n, L, h, f, N, O, P, Q, R, S, T, o int32
	var U, p, V, W, q, X, Y, Z, aa, r, s, t, u, ab, ac, v int32
	var ad, ae, af, d, w, ag, aK, ah, aL, aM, aN, aO, aP, ai, x, y int32
	var aj, aQ, i, ak, j, g, al, am, an, ao, ap, aq, ar, z, as, A int32
	var at, au, B, av, aw, ax, ay, C, D, E, F, az, aA, G, aB, aC int32
	var aD, e, H, aE, aR, aF, aS, aT, aU, aV, aW, aG, I, J, aH, aX int32
	var k, K, aY, aZ int32
	_ = aY
	aI = m.G0
	l = aI - 16
	m.G0 = l
	if l0 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ != 3 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if L == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if h != 0 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if ak == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if j == 0 {
		goto g
	}
	g = 0
	if base.B2i32(j == g)|base.B2i32(c == g) != 0 {
		k = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al == 0 {
		k = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 0 {
		goto n
	}
	B = ao
	av = an
o:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = B * 81
	ay = 7
	C = 5
	D = base.I32_rotl(ax+base.I32_rotl(av+B*9, ay)*C, ay) * C
	E = D ^ ax + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	az = F ^ E + base.I32_rotl(F, C)
	aA = az ^ F + base.I32_rotl(az, int32(24))
	G = al - 1
	aB = aA & G
	aC = aw + aB*20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		k = g
		goto b
	}
	e = aC
	H = 0
	aE = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != aA|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(aR == 0)|base.B2i32(aF != c) != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aU = Fn26280(m, aF, c)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aW == 0 {
		goto i
	}
d:
	aG = H + (aB + 1)
	if aG&G != 0 {
		goto q
	}
	I = aw
r:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		k = g
		goto b
	}
	aH = H + 1
	if uint32(aH) <= uint32((aG-J)&G) {
		e = I
		H = aH
		aE = J
		goto p
	}
	k = g
b:
	if k != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	K = 0
	m.StepsLeft = b - 1
	aY = Fn12533(m, l1, n, 537, 2, c, K, K, K, 9083822, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
l:
	f = 0
	if base.B2i32(h == f)|base.B2i32(c == f) != 0 {
		i = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		i = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R != 0 {
		goto t
	}
	q = Q
	X = P
u:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = q * 81
	aa = 7
	r = 5
	s = base.I32_rotl(Z+base.I32_rotl(X+q*9, aa)*r, aa) * r
	t = s ^ Z + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	ab = u ^ t + base.I32_rotl(u, r)
	ac = ab ^ u + base.I32_rotl(ab, int32(24))
	v = N - 1
	ad = ac & v
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		i = f
		goto c
	}
	d = ae
	w = 0
	ag = af
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aK == 0)|base.B2i32(ah != c) != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aM == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aN = Fn26280(m, ah, c)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP == 0 {
		goto k
	}
e:
	ai = w + (ad + 1)
	if ai&v != 0 {
		goto w
	}
	x = Y
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		i = f
		goto c
	}
	aj = w + 1
	if uint32(aj) <= uint32((ai-y)&v) {
		d = x
		w = aj
		ag = y
		goto v
	}
	i = f
c:
	if i != 0 {
		goto a
	}
	goto m
t:
	S = R
	T = Q
	o = c + 1
	U = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (T + S&255) * 9
	V = base.I32_rotl(p+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		S = W
		T = p
		o = o + 1
		U = V
		goto y
	}
	q = p
	X = V
	goto u
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = aQ
	goto c
k:
	goto z
w:
	x = d + 20
	goto x
n:
	aq = ap
	ar = ao
	z = c + 1
	as = an
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ar + aq&255) * 9
	at = base.I32_rotl(A+as, int32(7)) * 5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		aq = au
		ar = A
		z = z + 1
		as = at
		goto A
	}
	B = A
	av = at
	goto o
B:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = aX
	goto b
i:
	goto B
q:
	I = e + 20
	goto r
s:
	m.StepsLeft = b
	return
}
func Fn12617(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, P, d, u, f, g, h, Q, R, v, S, w, i, x, y, z int32
	var j, k, l, T, U, A, V, B, n, C, D, E, o, p, q, W int32
	var X, F, Y, G, r, H, I, s, J, Z, e, K, aa, ab, ac, ad int32
	var L, N, O, t int32
	c = 0
	P = m.G0
	d = P - 144
	m.G0 = d
	if l0 == c {
		t = c
		goto a
	}
	u = 8996997
	if base.B2i32(l0 == u)|0 != 0 {
		goto b
	}
	if l0 == 0 {
		goto g
	}
	f = l0
	g = u
	h = 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[99]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[99]))))
	w = R - S
	if w != 0 {
		x = w
		goto i
	}
	if h == 0 {
		goto b
	}
	i = 1
	if v != 0 {
		f = f + i
		g = g + i
		h = h - i
		goto h
	}
b:
	x = 0
i:
	y = x
j:
	if y == 0 {
		s = 16
		goto c
	}
	z = 8999837
	if base.B2i32(l0 == z)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto k
	}
	j = l0
	k = z
	l = 7
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[99]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[99]))))
	B = U - V
	if B != 0 {
		C = B
		goto m
	}
	if l == 0 {
		goto d
	}
	n = 1
	if A != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
d:
	C = 0
m:
	D = C
n:
	if D == 0 {
		s = 7
		goto c
	}
	E = 8997364
	if base.B2i32(l0 == E)|0 != 0 {
		goto e
	}
	if l0 == 0 {
		goto o
	}
	o = l0
	p = E
	q = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[99]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[99]))))
	G = X - Y
	if G != 0 {
		H = G
		goto q
	}
	if q == 0 {
		goto e
	}
	r = 1
	if F != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto p
	}
e:
	H = 0
q:
	I = H
r:
	if I != 0 {
		e = c
		goto s
	}
	s = 5
c:
	m.StepsLeft = a - 1
	J = Fn12503(m, s+l0, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if J == 0 {
		t = c
		goto a
	}
	e = J
s:
	if e != 0 {
		goto t
	}
	K = l0
u:
	m.StepsLeft = a - 1
	aa = Fn26525(m, K, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	if ab&61440 == 16384 {
		goto v
	}
	L = 1
w:
	N = 0
	if N <= aa {
		goto x
	}
	O = N
y:
	t = O
a:
	m.G0 = d + 144
	m.StepsLeft = a
	return t
g:
	y = -1
	goto j
k:
	D = -1
	goto n
o:
	I = -1
	goto r
f:
	m.StepsLeft = a
	return 0
t:
	K = e
	goto u
v:
	L = 2
	goto w
x:
	O = L
	goto y
}
func Fn12629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, e, g, h, i, n, b, j, d, k, o, l int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn26287(m, l1)
	c = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = 0
	if h < e {
		goto d
	}
	i = h
e:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	b = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 != n {
		goto b
	}
	if b == l1 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b+d))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+d))))
	if k != o {
		goto b
	}
	if d == i-1 {
		goto i
	}
	if k != 0 {
		d = d + 1
		goto h
	}
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l0
d:
	i = e
	goto e
b:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if l != 0 {
		b = b + 1
		j = l
		goto f
	}
	goto a
g:
	m.StepsLeft = a
	return b
i:
	m.StepsLeft = a
	return b
}
func Fn12707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, c, k, l, h, n, o, p, i, q, r, s, g, t int32
	var u, v, w, x, e int32
	_ = w
	j = m.G0
	d = j - 16
	m.G0 = d
	f = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn12177(m, l1, 1, d+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	w = Fn12181(m, c, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn12703(m, c, h, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn12133(m, 4000)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
		v = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn12182(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	g = 0
	m.StepsLeft = b - 1
	Fn12200(m, g, g, g, 7, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn12725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, l, i, d, n, o, e, p, q, j, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h < c {
		goto b
	}
	if c <= 0 {
		goto c
	}
	if 178956970 < uint32(c) {
		goto a
	}
	i = 1
	d = int32(uint32(c+i)>>(uint(i)%32)) + c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, d*12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = e
	f = q
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 1
	g = j + f*12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	m.StepsLeft = b
	return 0
a:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.StepsLeft = b
	return k
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = l
	f = h
	goto f
c:
	d = 10
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn12756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, e, h, p, q, i, r, f, s, j, k, l, t, n, u int32
	var g, v, c int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn12452(m, h, l1, e+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if j == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if k == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn12620(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if n != 0 {
		goto e
	}
	g = 0
	m.StepsLeft = a - 1
	Fn12200(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	c = 0
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto f
	}
	f = 0
	m.StepsLeft = a - 1
	Fn12200(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = a - 1
	Fn12321(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn12321(m, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12763(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, l, i, n, j, o, k, p, e, q, r, s, t int32
	var c int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == 0 {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	d = g
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch l - 1 {
	case 0, 1:
		goto f
	default:
	case 17:
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn12764(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return c
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = t
	goto a
g:
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if i != 0 {
		c = i
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	j = Fn12159(m, n, 8496729, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto h
	}
	e = 0
	m.StepsLeft = a - 1
	Fn12200(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
d:
	d = h
	goto e
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn12321(m, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, f, c, k, l, t, n, g, u, o, e, v, w, x, y int32
	var p, z, h, i, q, A, B, C, D, r, s int32
	j = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f == j {
		goto c
	}
	if f != 0 {
		goto g
	}
h:
	e = 0
b:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	if e == 0 {
		goto c
	}
	if l1 == 0 {
		s = -1
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn12870(m, l0, 26, w, x, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return s
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto i
	}
j:
	s = 0
	goto d
g:
	c = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 20 < uint32(k) {
		e = c
		goto b
	}
	l = int32(1) << (uint(k) % 32)
	if l&1573248 != 0 {
		goto a
	}
	if l&24 == 0 {
		e = c
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if t&4 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if n == 0 {
		goto a
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch u {
	case 0:
		goto a
	default:
		e = c
		goto b
	case 9, 10, 13, 32:
		goto m
	}
n:
	goto h
a:
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		c = o
		goto k
	}
	goto n
m:
	g = g + 1
	goto l
e:
	m.StepsLeft = a
	return 0
i:
	z = *(*int32)(unsafe.Add(b, uint32(d)+28))
	h = z
	i = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	if q != 0 {
		goto p
	}
	r = i + 1
	if p != r {
		h = h + 4
		i = r
		goto o
	}
	goto j
p:
	if l1 != 0 {
		goto q
	}
f:
	m.StepsLeft = a
	return i ^ -1
q:
	A = *(*int32)(unsafe.Add(b, uint32(q)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	m.StepsLeft = a - 1
	Fn12870(m, l0, 27, A, C, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn12895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, t, U, V, W, X, Y, f, d, u, v, w, x, y, z, A int32
	var g, B, h, C, D, i, E, F, G, H, j, k, l, n, I, J int32
	var o, K, L, N, c, p, O, Z, P, aa, ab, ac, ad, ae, Q, q int32
	var r, R, af, e, s, S, ag, ah, ai, aj int32
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+51)))
	if T&1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if t == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if W != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+24))
	if f != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12851(m, l1, ai, 1101, 9076618, l2, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
g:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12851(m, l1, U, 1, 9073844, l2, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
h:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12851(m, l1, X, 1, 9073784, l2, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
i:
	d = 0
	if base.B2i32(f == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if u == 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if y != 0 {
		goto j
	}
	i = x
	E = w
k:
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	G = i * 81
	H = 7
	j = 5
	k = base.I32_rotl(G+base.I32_rotl(E+i*9, H)*j, H) * j
	l = k ^ G + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	I = n ^ l + base.I32_rotl(n, j)
	J = I ^ n + base.I32_rotl(I, int32(24))
	o = u - 1
	K = J & o
	L = F + K*20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N == 0 {
		e = d
		goto a
	}
	c = L
	p = 0
	O = N
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != J|-2147483648 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	P = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if base.B2i32(Z == 0)|base.B2i32(P != l2) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ab == 0 {
		goto f
	}
e:
	m.StepsLeft = a - 1
	ac = Fn26280(m, P, l2)
	b = m.M
	a = m.StepsLeft
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ae == 0 {
		goto f
	}
d:
	Q = p + (K + 1)
	if Q&o != 0 {
		goto m
	}
	q = F
n:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		e = d
		goto a
	}
	R = p + 1
	if uint32(R) <= uint32((Q-r)&o) {
		c = q
		p = R
		O = r
		goto l
	}
	e = d
a:
	if e != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12851(m, l1, ag, 1101, 9076618, l2, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	m.StepsLeft = a
	return
j:
	z = y
	A = x
	g = l2 + 1
	B = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = (A + z&255) * 9
	C = base.I32_rotl(h+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D != 0 {
		z = D
		A = h
		g = g + 1
		B = C
		goto p
	}
	i = h
	E = C
	goto k
q:
	af = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = af
	goto a
f:
	goto q
m:
	q = c + 20
	goto n
o:
	s = l0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(s)+24)) = e
	S = *(*int32)(unsafe.Add(b, uint32(s)+44))
	if S != 0 {
		s = S
		goto r
	}
	goto b
	goto b
}
func Fn12926(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, f, n, o, p, g, q, r, s int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 140)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	k = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = e
	m.StepsLeft = a - 1
	g = Fn12152(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = g
	m.StepsLeft = a - 1
	r = Fn12159(m, g, l0, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = r
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	Fn12200(m, d, d, d, 16, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn12200(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 0
	o = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn12977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var p, d, q, e, r, f, g, a, h, i, s, j, t, u, v, k int32
	var w, l, x, n, y, z, A, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e == 1 {
		goto c
	}
	switch e - 1 {
	case 0, 3:
		g = 8587541
		goto d
	case 1:
		goto e
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 24:
		goto s
	case 25:
		goto t
	default:
	}
	switch e - 2000 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	g = 8445622
d:
	a = g
a:
	h = a
w:
	m.StepsLeft = b - 1
	i = Fn12634(m, q, h)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = i
	m.StepsLeft = b - 1
	j = Fn12634(m, i, 9040150)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = j
	m.StepsLeft = b - 1
	u = Fn12987(m, d+12, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn12634(m, j, u)
	c = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = k
	m.StepsLeft = b - 1
	l = Fn12634(m, k, 9040151)
	c = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if n != 0 {
		goto x
	}
	o = l
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
c:
	r = *(*int32)(unsafe.Add(c, uint32(l1)+88))
	if r == 45 {
		goto z
	}
	f = 8587541
A:
	h = f
	goto w
z:
	f = 8587255
	goto A
v:
	a = 8588527
	goto a
u:
	a = 8751018
	goto a
e:
	a = 9005885
	goto a
r:
	a = 8441519
	goto a
q:
	a = 8441495
	goto a
p:
	a = 8441546
	goto a
s:
	a = 8722527
	goto a
j:
	a = 9011989
	goto a
i:
	a = 9013587
	goto a
h:
	a = 9013564
	goto a
o:
	a = 8596463
	goto a
m:
	a = 8587146
	goto a
n:
	a = 8587123
	goto a
l:
	a = 8596484
	goto a
t:
	a = 8692920
	goto a
k:
	a = 8596443
	goto a
g:
	a = 8587255
	goto a
b:
	m.StepsLeft = b
	return 0
x:
	y = *(*int32)(unsafe.Add(c, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, n)
	c = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = A
	goto y
}
func Fn12994(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, g, k, l, n, e, o, f, p, q int32
	h = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 204)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, c+4, int32(0), int32(200))
	*(*int32)(unsafe.Add(b, uint32(c))) = 2
	m.StepsLeft = a - 1
	g = Fn12152(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = g
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = e
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn12200(m, d, d, d, 17, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn12928(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn12200(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = 0
	m.StepsLeft = a - 1
	Fn12928(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn13093(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, f, c, d, g, n, o, p, q, r, s, t, h, u int32
	var v, w, x, y, i, j, z, A int32
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	if e != 0 {
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	Fn12217(m, z, 8203)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = b - 1
	Fn12919(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	c = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if c != 0 {
		goto d
	}
	i = f
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, _consts[102])) = j
	goto c
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	i = y
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto h
	}
	h = d
i:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn12919(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = t
	goto i
}
func Fn13129(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, j, e, g, k, c, l, n, h, o, b, p, q, r, s, i int32
	_, _, _ = l, p, r
	f = 0
	j = m.G0
	e = j - 32
	m.G0 = e
	m.StepsLeft = a - 1
	g = Fn12600(m, l0, f, f)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn13123(m, g)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(d, uint32(h)+16)) = 0
	i = h
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(d, uint32(e))) = 9078099
	c = 0
	m.StepsLeft = a - 1
	l = Fn12210(m, c, c, c, c, c, 25, 1516, 3, c, c, c, c, c, 8534218, e)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = f
	goto b
d:
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = 9102103
	b = 0
	m.StepsLeft = a - 1
	p = Fn12210(m, b, b, b, b, b, 25, 2, 3, b, b, b, b, b, 8534218, e+16)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn12593(m, g)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = b
	goto b
}
func Fn13310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, e, b int32
	var f, i, g, j float64
	d = l1 - 1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+440)))
	if h == 8 {
		if uint32(d) <= 253 {
			f = float64(255)
			m.StepsLeft = a - 1
			i = Fn26203(m, base.F64_div(base.F64_convert_i32_u(l1), f), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			e = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i, f), float64(0.5))))
		} else {
			e = l1
		}
		b = e & 255
	} else {
		if 65533 < uint32(d) {
			b = l1
		} else {
			g = float64(65535)
			m.StepsLeft = a - 1
			j = Fn26203(m, base.F64_div(base.F64_convert_i32_u(l1), g), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			b = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(j, g), float64(0.5))))
		}
	}
	m.StepsLeft = a
	return b & 65535
}
func Fn13317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, v, L, N, d, j, O, P, Q, w, g, p, x, k int32
	var R, S, y, T, U, h, q, z, l, V, W, A, X, Y, i, B int32
	var n, Z, aa, C, ab, D, ac, f, r, ad, ae, e, s, E, t, F int32
	var G, u, o, af, H, ag, I, ah, ai, aj, ak, al, am int32
	J = m.G0
	c = J - 224
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	v = K & 32768
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if L&16 != 0 {
		goto f
	}
	if v != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn13313(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn13319(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn13316(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	if v == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if N == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto j
	}
	w = j
	g = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	p = int32(uint32(d) >> 16)
	x = p & 255
	if base.B2i32(uint32(x-123) < 4294967238)|base.B2i32(uint32(x-91) < 6) == 0 {
		goto l
	}
	k = c + g
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(S)
	y = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&y)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(U)
	h = g + 4
m:
	q = int32(uint32(d) >> 8)
	z = q & 255
	if base.B2i32(uint32(z-123) < 4294967238)|base.B2i32(uint32(z-91) < 6) == 0 {
		goto n
	}
	l = h + c
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(W)
	A = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&A)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&A)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(Y)
	i = h + 4
o:
	B = d & 255
	if base.B2i32(uint32(B-123) < 4294967238)|base.B2i32(uint32(B-91) < 6) == 0 {
		goto p
	}
	n = i + c
	Z = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	aa = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aa)
	C = 15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d&C)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(ab)
	D = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(D)%32))&C)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ac)
	f = i + D
q:
	r = f + c
	if l1 == 0 {
		goto r
	}
	ae = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ae)
	e = -195
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if E == 0 {
		goto t
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if F == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if G == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(G)
	u = e + 3
	if u != 0 {
		e = u
		goto s
	}
	o = u + f + 197
c:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(af)
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if I != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn13316(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(Q)
	w = 91
	g = 4
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(p)
	h = g + 1
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(q)
	i = h + 1
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(d)
	f = i + 1
	goto q
r:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
	goto w
t:
	o = e + f + 197
	goto c
v:
	o = e + f + 199
	goto c
u:
	o = e + f + 198
	goto c
a:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aj != 0 {
		goto h
	}
	goto d
	goto d
}
func Fn13361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, g, h, o, i, p, q, d, r, s, t, u, j int32
	var v, e, w, x, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	r = Fn13342(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	k = d
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	f = c + 12
	m.StepsLeft = b - 1
	Fn13335(m, l0, f, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto g
	}
	i = base.B2i32(g&2048 == 0)
h:
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn13883(m, p, f, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
i:
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	i = base.B2i32(g&h != h)
	goto h
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto j
	}
k:
	k = 3
	goto f
j:
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(t)
	if j != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x | 131072
b:
	goto k
l:
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8478282)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, h, i, o, j, p, q, d, r, s, k, t, f int32
	var u, v, w, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto d
	}
e:
	d = 0
	m.StepsLeft = b - 1
	r = Fn13342(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = d
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if 4 <= uint32(k) {
		goto f
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if v&128 != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 45455
	e = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	g = c + 15
	m.StepsLeft = b - 1
	Fn13335(m, l0, g, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto j
	}
	j = base.B2i32(h&2048 == 0)
k:
	if j == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn13883(m, p, g, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
l:
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	j = base.B2i32(h&i != i)
	goto k
f:
	m.StepsLeft = b - 1
	Fn13323(m, l0, 8767858)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u | 2048
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w != 0 {
		e = 3
		goto b
	}
	goto c
	goto c
}
func Fn13429(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, c, e, i, j, k, l, n, h int32
	if 4294967295 < uint64(l1) {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn26300(m, 24)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto a
	}
	c = g
	e = l2
c:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(base.B2i32(l2 == 0))
	m.StepsLeft = a - 1
	j = Fn13505(m, l0, e, l1, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j < 0 {
		goto e
	}
	h = c
f:
	m.StepsLeft = a
	return h
a:
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn26300(m, base.I32_wrap_i64(l1))
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn26300(m, 24)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		c = f
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return 0
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l == 1 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	h = 0
	goto f
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn26301(m, n)
	b = m.M
	a = m.StepsLeft
	goto j
g:
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = 14
	goto h
}
func Fn13526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, s, l, f, t, g, n, u, v, o, c, p, q int32
	var w, x, r, d int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto d
	}
	j = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if j != 0 {
		d = 0
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(k)
	m.StepsLeft = b - 1
	h = Fn13525(m, l0, k, 0, 2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	l = base.I32_wrap_i64(h >> 63)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn13526(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = base.B2i32(0 <= n)
	if 0 <= n {
		goto f
	}
	o = -1
g:
	if v|base.B2i32(h < 0) != 0 {
		d = o
		goto a
	}
	c = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn13543(m, p)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = x
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
b:
	d = -1
a:
	m.StepsLeft = b
	return d
d:
	e = l0 + 12
	if e != 0 {
		goto j
	}
k:
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	goto k
c:
	m.StepsLeft = b
	return 0
e:
	if h < 0 {
		d = -1
		goto a
	}
	g = l0 + 12
	if g != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 20
	goto m
f:
	o = l
	goto g
h:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	r = 0
	goto i
}
func Fn13559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, i, d, n, j, o, b, f, g int32
	var p, k, q, h int64
	_ = q
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	i = 8
	d = l0 + i
	m.StepsLeft = c - 1
	k = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, e+i, 8, 14)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if k < 0 {
		goto d
	}
	m.StepsLeft = c - 1
	b = Fn26300(m, 72)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	m.StepsLeft = c - 1
	Fn3327(m, b+12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
f:
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k & 9223372036854726911
	g = b
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return g
c:
	g = 0
	goto a
b:
	m.StepsLeft = c
	return 0
d:
	j = 0
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	q = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, d, 12, 4)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = j
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	goto i
e:
	m.StepsLeft = c - 1
	Fn13464(m, d, 14, 0)
	a = m.M
	c = m.StepsLeft
	goto f
g:
	g = 0
	goto a
}
func Fn13615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, g, n, o, h, p, q, r, e, s, t int32
	var u, v, f, w int32
	var x, y, z int64
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if j != 0 {
		goto c
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(k)
	m.StepsLeft = b - 1
	x = Fn13570(m, l0, c+6, 10)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if x <= 9 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	q = Fn13612(m, p, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn13611(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	y = *(*int64)(unsafe.Add(a, uint32(c)+6))
	z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if base.I64_extend_i32_u(u^v)&65535|(y^z) == 0 {
		goto c
	}
	f = l1 + 32
	if f != 0 {
		goto g
	}
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(w)
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	d = l1 + 32
	if l0 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn13543(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = o
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
d:
	goto b
h:
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	h = 0
	goto i
f:
	e = l1 + 32
	if e != 0 {
		goto j
	}
k:
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 20
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto b
}
func Fn13754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto a
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 24187568
		goto b
	}
	if l2 == 339 {
		goto c
	}
	if uint32(l2-896) < 80 {
		a = -896
		b = 24187664
		goto b
	}
	if uint32(l2-8208) < 40 {
		a = -8208
		b = 24187744
		goto b
	}
	if l2 == 8482 {
		goto d
	}
	if 31 < uint32(l2-8776) {
		goto e
	}
	a = -8776
	b = 24187792
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto a
	}
e:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = 207
	goto a
d:
	c = 147
	goto a
}
func Fn13764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 159 {
		a = l2
		goto a
	}
	if uint32(l2) < 256 {
		goto c
	}
	if uint32(l2-352) < 56 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if l2 == 8212 {
		goto f
	}
	if l2 != 9632 {
		goto g
	}
	a = 252
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
	return -1
c:
	b = -160
	c = 24190208
	goto b
d:
	b = -352
	c = 24190304
	goto b
e:
	b = -704
	c = 24190368
	goto b
f:
	a = 246
	goto a
h:
	a = 175
	goto a
g:
	if l2 == 8356 {
		goto h
	}
	return -1
}
func Fn13766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l2) <= 127 {
		d = l2
		goto b
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 24190656
		goto a
	}
	if uint32(l2-304) < 104 {
		a = -304
		b = 24190752
		goto a
	}
	if l2&-32 == 704 {
		goto c
	}
	if uint32(l2-8208) < 56 {
		a = -8208
		b = 24190896
		goto a
	}
	if l2&-8 != 64256 {
		goto d
	}
	a = -64256
	b = 24190952
a:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if c != 0 {
		d = c
		goto b
	}
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(d)
	return 1
c:
	a = -704
	b = 24190864
	goto a
d:
	return -1
}
func Fn13801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	e = 255
	if base.B2i32(uint32((b-33)&e) < 9)|base.B2i32(uint32((b-48)&e) <= 71) == 0 {
		goto b
	}
	if uint32(l3) < 2 {
		d = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 93 < uint32((f-33)&255) {
		goto c
	}
	c = b*94 + f
	if 4544 < uint32(c) {
		goto d
	}
	if 3965 < uint32(c) {
		goto e
	}
	g = -6270
	h = 24259872
f:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+c<<1+g))))
	if i == 65533 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = 2
a:
	return d
b:
	return -1
c:
	return -1
d:
	g = -9090
	h = 24261536
	goto f
e:
	return -1
}
func Fn13904(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if b == 16 {
		goto a
	}
	if b < 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	h = q - 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = h
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(f)
	h = f
	goto c
}
func Fn13979(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, f, l, n, g, o, p, q, h, r, i, s, t int32
	var e int32
	var u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto e
	}
	i = 21
	m.StepsLeft = a - 1
	Fn13921(m, i, 8449179, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8964841
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 94981
	*(*int32)(unsafe.Add(b, uint32(c))) = 8692047
	m.StepsLeft = a - 1
	Fn13921(m, 21, 8838205, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	e = 0
	goto b
e:
	u = *(*int64)(unsafe.Add(b, uint32(l0)+136))
	if 0 < u {
		goto f
	}
g:
	m.StepsLeft = a - 1
	f = Fn13983(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13924(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	p = Fn13984(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = p
i:
	m.StepsLeft = a - 1
	Fn13997(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = h
	goto b
f:
	m.StepsLeft = a - 1
	Fn13982(m, d, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	g = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+83)))
	if o == g {
		h = g
		goto i
	}
	goto c
	goto c
}
func Fn14032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, d, h, i, e, j, k, l, n, o, p, q, r, f int32
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == l2 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch d {
	case 0, 2:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	Fn14257(m, b)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if f != 0 {
		b = f
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(c, uint32(b)+64))
	if g != l1 {
		goto a
	}
	goto e
f:
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if h&64 != 0 {
		goto g
	}
	if d == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 0
i:
	m.StepsLeft = a - 1
	e = Fn14256(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		goto j
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	q = p & 241
	*(*uint8)(unsafe.Add(c, uint32(b)+1)) = uint8(q)
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a
	return 2835
h:
	i = 0
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(i)
	goto i
b:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn14257(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = 3
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	o = n & 241
	*(*uint8)(unsafe.Add(c, uint32(b)+1)) = uint8(o)
	goto a
}
func Fn14136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, n, o, g, p, h, d, c, q, i, r, j, s, t, u int32
	var k, v, w, l int32
	_ = s
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 3 <= uint32(e) {
		goto c
	}
	g = e
d:
	if g&255 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if h != 0 {
		goto f
	}
g:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = r & -33
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(j)
	k = j
h:
	if k&1 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn14134(m, l0, l1, l2, l3, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
j:
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a - 1
	f = Fn14137(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		l = f
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = o
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 4
b:
	m.StepsLeft = a - 1
	s = Fn14032(m, c, d, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	k = u
	goto h
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	c = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != c {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i != 0 {
		c = i
		goto k
	}
	goto g
l:
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if q == d {
		goto b
	}
	goto m
i:
	m.StepsLeft = a
	return 8
}
func Fn14164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, g, i, j, k, l, n, d int32
	h = m.G0
	c = h - 32
	m.G0 = c
	e = 7
	if l0 == 0 {
		d = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch f - 109 {
	case 0, 9:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d
	default:
	}
	if f == 186 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8767858
	g = 21
	m.StepsLeft = b - 1
	Fn13921(m, g, 8550216, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(c))) = 8692047
	m.StepsLeft = b - 1
	Fn13921(m, 21, 8838205, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = g
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if k != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = l & n
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn14208(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, e, j, k, c, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = q, s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f != 0 {
		goto c
	}
	c = d
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn14191(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto g
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = k
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if e == 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	goto b
e:
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
h:
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 75669840
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = r - o
	s = 75669876
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = t - 1
	goto i
}
func Fn14219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < l1 {
		goto b
	}
c:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < 2 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if d&4 != 0 {
		return 8
	}
d:
	switch l1 - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 1 < h {
		goto g
	}
	if c != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto c
f:
	if c != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if !(0 < e) {
		f = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = f + 1
		goto a
	}
	return 5
h:
	return 5
g:
	return 5
}
func Fn14325(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, j, k, c int64
	var b, l, n, i, f, o, p, q, r, s, d, t int32
	var g float64
	_ = r
	h = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&36 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = j
		d = b
	} else {
		if b&8 != 0 {
			g = *(*float64)(unsafe.Add(a, uint32(l0)))
			if base.F64_lt(g, float64(-9.223372036854775e+18)) != 0 {
				c = int64(-9223372036854775807 - 1)
				d = b
			} else {
				if base.F64_gt(g, float64(9.223372036854775e+18)) != 0 {
					c = 9223372036854775807
					d = b
				} else {
					c = base.I64_trunc_sat_f64_s(g)
					d = b
				}
			}
		} else {
			if b&18 == 0 {
				c = h
				d = b
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if l == 0 {
					c = h
					d = b
				} else {
					n = m.G0
					i = 16
					f = n - i
					m.G0 = f
					*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
					o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
					m.StepsLeft = e - 1
					r = Fn14105(m, o, f+8, p, q)
					a = m.M
					e = m.StepsLeft
					k = *(*int64)(unsafe.Add(a, uint32(f)+8))
					m.G0 = f + i
					s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
					c = k
					d = s
				}
			}
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	t = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	m.StepsLeft = e
	return
}
func Fn14451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, k, l, n, o, p int32
	var q, r, s, f int64
	g = m.G0
	c = g - 32
	m.G0 = c
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if uint64(q) <= uint64(r+base.I64_extend_i32_s(l0)) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	if 0 < l0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	p = Fn26287(m, o+base.I32_wrap_i64(f))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(p) + f
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	h = Fn14450(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = b
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(d)
	e = j + base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn13935(m, c+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(n)
	goto e
}
func Fn14688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, f, e, l, n, o, g, p, d, q, r, s int32
	var t int32
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<4)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	f = k + 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if l <= e {
		goto c
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e + g
	p = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = p + e*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 101
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14550(m, q, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14550(m, s, 1, 0, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	n = Fn14125(m, c, 101, l1, 1, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
}
func Fn14702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, g, h, e, l, n, o, p, c int32
	var i, f int64
	_, _ = k, n
	j = m.G0
	d = j - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn14183(m, l1, d+8)
	a = m.M
	b = m.StepsLeft
	i = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if l2 != 0 {
		goto b
	}
	f = i
c:
	g = base.I32_wrap_i64(f)
	h = base.I32_wrap_i64(int64(uint64(f) >> 32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = p + e*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	f = i ^ int64(-9223372036854775807-1)
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn14125(m, l0, 154, g, l3, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn14985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, h, i, j, b, f, k, l, n, o, p, q int32
	var d, r int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = j
d:
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	h = Fn14082(m, l0, 128)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
b:
	m.StepsLeft = c
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto g
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(d) < 2 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(r) <= uint64(d) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d + 1
	o = 44
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(d)))) = uint8(o)
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn14970(m, b, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto f
g:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	l = 23296
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	goto a
h:
	m.StepsLeft = c - 1
	Fn14452(m, b, 44)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, j, k, e, l, n, o, f, g, h, p, q, r, i, s int32
	d = l1 - 8
	if l2 == 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f = l + n&(o-1)<<2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = g + 16
	if d != g {
		f = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q - 1
	m.StepsLeft = b - 1
	Fn15008(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(j) <= uint32(k) {
		goto e
	}
	goto b
d:
	m.StepsLeft = b
	return
}
func Fn15175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, n, o, p, q, e, r, s int32
	var t, u, v int32
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn16401(m, l1, 8988589)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn15128(m, 58523976)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn17271(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i&8 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q == 0 {
		goto g
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15042(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15063(m, u, 5, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
b:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15042(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15153(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	goto d
g:
	m.StepsLeft = a - 1
	e = Fn15128(m, 58523656)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn15252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, j, f, k, l, n, o, p, e int32
	g = m.G0
	b = g - 2080
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 2048
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 0
	m.StepsLeft = a - 1
	h = Fn15253(m, b+12, b+4, b+8, b+2076, b, l1, l2)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if h == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+2076))
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn15232(m, l0, b+16, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	m.G0 = b + 2080
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn17011(m, d, 9104388, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = -1
	goto b
d:
	m.StepsLeft = a - 1
	k = Fn15232(m, l0, d, f)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, d, 9104388, 0)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn15269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, b, f, c, d, j, k, l, n, o, g, p, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(e^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e & -16
	if 0 <= l2 {
		goto a
	}
b:
	c = l2
c:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(c <= d) == d {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto e
	}
	h = c
f:
	return h
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) < uint32(l2) {
		c = f
		goto c
	}
	goto b
d:
	if c != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - c
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + c
	return c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, l1, j, c)
	goto h
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p | 9
		h = g
		goto f
	}
	return 0
}
func Fn15274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, k, g, l int32
	var n, o int64
	m.StepsLeft = a - 1
	c = Fn17008(m, 8, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn17008(m, 16, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17008(m, 16, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto g
	}
	n = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e))) = o
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = -1
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 4294967297
	g = 1
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	goto f
g:
	m.StepsLeft = a - 1
	Fn15403(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, g, c, q, d, j, e, k, l, r, n, s, o, p, f int32
	if l1 != 0 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
	c = 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != q {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < d {
		f = c
		goto a
	}
	if j <= d {
		goto g
	}
h:
	if g != 0 {
		goto i
	}
	p = -1
j:
	f = p
a:
	m.StepsLeft = b
	return f
b:
	h = l0
	goto c
d:
	if l0 != 0 {
		goto k
	}
	i = base.B2i32(l1 != 0)
l:
	m.StepsLeft = b
	return i
k:
	i = -1
	goto l
e:
	c = -1
	goto f
g:
	e = d<<2 - 4
	k = d + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k - 1
	if l <= 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(r+e)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(s+e)))
	if uint32(o) < uint32(n) {
		f = c
		goto a
	}
	if uint32(o) <= uint32(n) {
		e = e - 4
		k = l
		goto m
	}
	goto h
n:
	m.StepsLeft = b
	return 0
i:
	p = 1
	goto j
}
func Fn15361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, d, B, C, D, E, F, G, H, q, I, J, K, r, L int32
	var N, O, P, Q, R, s, c, t, S, u, h, T, e, i, f, j int32
	var v, k, w, U, V, l, n, x, o, W, X, p, Y, Z, y, z int32
	g = 0
	m.StepsLeft = b - 1
	Fn15290(m, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15292(m, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	if l1 == l2 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn15383(m, d, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = g
		goto b
	}
h:
	if l0 == l3 {
		goto i
	}
	m.StepsLeft = b - 1
	J = Fn15302(m, 0, l0, d, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if N != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn15351(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
k:
	if s != 0 {
		c = r
		goto b
	}
c:
	c = 0
b:
	if l4 != 0 {
		goto l
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	C = Fn15393(m, d, l1, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	c = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8757013)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn16185(m, 3, 524550, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	O = Fn15354(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = O
	goto k
l:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if t != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	e = *(*int32)(unsafe.Add(a, uint32(T+u<<2)))
	if uint32(h) <= uint32(e) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	f = h - e
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = i - f
	j = 1
	v = (i - j) & 15
	if f&j == 0 {
		l = f
		n = v
		goto f
	}
	k = 1
	w = f - k
	if i&15 != k {
		l = w
		n = v - k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = V
	l = w
	n = 15
f:
	if h == e+j {
		goto e
	}
	x = l
	o = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto o
	}
	p = o - 1
p:
	if p != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
	y = 15
r:
	z = x - 2
	if z != 0 {
		x = z
		o = y
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = e
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = t - 1
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = X
	p = 15
	goto p
q:
	y = p - 1
	goto r
}
func Fn15397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var g, e, h, t, u, i, v, f, j, w, x, k int64
	var a, l, n, d, o, p, q, r, s int32
	g = 0
	if l1 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if a <= 0 {
		goto b
	}
	e = base.I64_extend_i32_u(l1)
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a != 1 {
		goto c
	}
	s = a
	j = g
d:
	w = int64(*(*uint32)(unsafe.Add(c, uint32(l+s<<2-4))))
	x = base.I64_rem_u_s(w|j<<32, e)
	k = x
e:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
a:
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
c:
	n = a & 2147483646
	d = a<<2 + l - 8
	o = a
	h = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int64(*(*uint32)(unsafe.Add(c, uint32(d))))
	u = int64(*(*uint32)(unsafe.Add(c, uint32(d+4))))
	i = 32
	v = base.I64_rem_u_s(u|h<<(uint(i)%64), e)
	f = base.I64_rem_u_s(t|v<<(uint(i)%64), e)
	p = 2
	q = o - p
	r = n - p
	if r != 0 {
		n = r
		d = d - 8
		o = q
		h = f
		goto f
	}
	if a&1 == 0 {
		k = f
		goto e
	}
	s = q
	j = f
	goto d
}
func Fn15553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, P, c, g, A, k, Q, l, B, n, o, R, C, S, D, e int32
	var E, F, G, T, U, p, H, q, r, s, h, I, t, u, i, J int32
	var v, V, w, K, x, y, W, L, X, N, f, z, Y, O, Z, aa int32
	var d int32
	j = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	if l2 == j {
		d = j
		goto a
	}
	if l0 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F == 0 {
		d = j
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	G = Fn16784(m, F, c+4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if G != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	H = int32(*(*uint8)(unsafe.Add(b, _consts[114])))
	if base.B2i32(p == 0)|base.B2i32(p != H) != 0 {
		t = p
		u = H
		goto f
	}
	q = l1 + 1
	r = 8846369
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if h == 0 {
		t = h
		u = s
		goto f
	}
	I = 1
	if h == s {
		q = q + I
		r = r + I
		goto j
	}
	t = h
	u = s
f:
	if t-u != 0 {
		goto d
	}
	i = 0
	m.StepsLeft = a - 1
	Fn26108(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn26279(m, l2, 61)
	b = m.M
	a = m.StepsLeft
	if l2 == J {
		goto k
	}
	v = J - l2
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l2+v))))
	if V != 0 {
		f = i
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[80]))
	if w == 0 {
		f = i
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(w)))
	if K == 0 {
		f = i
		goto b
	}
	x = K
	y = w + 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn26289(m, l2, x, v)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto m
	}
g:
	N = *(*int32)(unsafe.Add(b, uint32(y)))
	if N != 0 {
		x = N
		y = y + 4
		goto l
	}
	f = i
b:
	z = f
n:
	if z != 0 {
		d = z
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8452772
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	O = Fn16784(m, Y, c+4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if O == 0 {
		d = 0
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(O)+8))
	d = aa
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
h:
	g = 0
	m.StepsLeft = a - 1
	Fn26108(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn26279(m, l2, 61)
	b = m.M
	a = m.StepsLeft
	if l2 == A {
		goto o
	}
	k = A - l2
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l2+k))))
	if Q != 0 {
		e = g
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[80]))
	if l == 0 {
		e = g
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	if B == 0 {
		e = g
		goto c
	}
	n = B
	o = l + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn26289(m, l2, n, k)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	if D != 0 {
		n = D
		o = o + 4
		goto p
	}
	e = g
c:
	E = e
s:
	d = E
	goto a
o:
	E = 0
	goto s
t:
	e = C + 1
	goto c
q:
	C = n + k
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if S == 61 {
		goto t
	}
	goto r
e:
	m.StepsLeft = a
	return 0
i:
	U = *(*int32)(unsafe.Add(b, uint32(G)+8))
	d = U
	goto a
k:
	z = 0
	goto n
u:
	f = L + 1
	goto b
m:
	L = x + v
	X = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if X == 61 {
		goto u
	}
	goto g
	goto g
}
func Fn15578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, n, o, p, g, q, r, c, d, h, i, j, s, t int32
	var e int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	r = m.G0
	c = r - 16
	m.G0 = c
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) == d {
		goto f
	}
b:
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8590249)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 14, 105, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8590249)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 14, 107, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	j = Fn16784(m, i, c+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	e = t
	goto c
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn15657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, c, k, e, l, v, n, o, f, p, g, q, w, r, s int32
	var h, i, x, y, z, A, B, t, C, D, E, F, G, H, I, j int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if l0 == d {
		j = d
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn26280(m, 8419352, l)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto g
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto f
	}
c:
	f = 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto d
	}
	g = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26280(m, 8825589, q)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto j
	}
	r = g + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		g = r
		q = s
		goto i
	}
d:
	h = 0
k:
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(f == i) == i {
		goto l
	}
m:
	if h != 0 {
		goto n
	}
	t = 0
o:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	D = Fn15702(m, l0, t, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		j = 1
		goto b
	}
e:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn15310(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn15312(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
g:
	f = e
	goto h
j:
	h = g
	goto k
l:
	m.StepsLeft = a - 1
	x = Fn17085(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	goto m
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	z = Fn17085(m, h, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = B
	goto o
}
func Fn15687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, d, f, aj, E, F, c, h, i, j, ak, G, al, k, g, H int32
	var I, J, l, K, L, n, o, N, O, p, q, P, r, s, Q, t int32
	var u, R, S, T, U, V, W, X, Y, am, v, Z, aa, w, ab, x int32
	var y, ac, z, A, ad, B, C, ae, af, D, an, ao, ap, aq, e, ar int32
	var as, ag, at, au, ah int32
	ai = m.G0
	d = ai - 16
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn15320(m, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		e = 106
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16752(m, l0+8, d+12, E, E)
	b = m.M
	a = m.StepsLeft
	F = 107
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == 0 {
		e = F
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = i - 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ak&4 != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(am+j<<2)))
	Z = 0
	aa = 16
	w = int32(uint32(v) >> (uint(aa) % 32))
	if w != 0 {
		goto f
	}
	ab = Z
g:
	if w != 0 {
		goto h
	}
	x = v
i:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto j
	}
	ac = 0
k:
	if y != 0 {
		goto l
	}
	z = x
m:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto n
	}
	ad = 0
o:
	if A != 0 {
		goto p
	}
	B = z
q:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto r
	}
	ae = 0
s:
	if C != 0 {
		goto t
	}
	af = B
u:
	D = j<<5 | base.B2i32(v != Z) | ab | ac | ad | ae + base.B2i32(1 < uint32(af))
c:
	if uint32(D+14) < 15 {
		e = F
		goto b
	}
	m.StepsLeft = a - 1
	an = Fn15677(m, l0, f, d+8)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	ap = Fn15702(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 1 {
		ah = 1
		goto w
	}
	e = 106
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8404253)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, e, ag, ag)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15312(m, f)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ah = 0
w:
	m.G0 = d + 16
	m.StepsLeft = a
	return ah
a:
	m.StepsLeft = a
	return 0
d:
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < G {
		goto x
	}
	X = h
y:
	if i != 0 {
		goto z
	}
	Y = 0
A:
	D = Y
	goto c
x:
	al = *(*int32)(unsafe.Add(b, uint32(c)))
	k = al
	g = j
	H = h
	I = G
	J = h
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto C
	}
	l = -1
D:
	K = 0
	L = 16
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	o = int32(uint32(n) >> (uint(L) % 32))
	if o != 0 {
		goto E
	}
	N = K
F:
	O = 0
	if o != 0 {
		goto G
	}
	p = n
H:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto I
	}
	P = O
J:
	if q != 0 {
		goto K
	}
	r = p
L:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto M
	}
	Q = 0
N:
	if s != 0 {
		goto O
	}
	t = r
P:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto Q
	}
	R = 0
R:
	if u != 0 {
		goto S
	}
	S = t
T:
	if g != 0 {
		goto U
	}
	T = N | base.B2i32(n != O) | P | Q | R + base.B2i32(1 < uint32(S))
V:
	U = (l^-1)&32 + H + T
	V = 1
	W = I - V
	if W != 0 {
		k = k + 4
		g = g - V
		H = U
		I = W
		J = l
		goto B
	}
	X = U
	goto y
C:
	l = J
	goto D
E:
	N = L
	goto F
G:
	p = o
	goto H
I:
	P = 8
	goto J
K:
	r = q
	goto L
M:
	Q = 4
	goto N
O:
	t = s
	goto P
Q:
	R = 2
	goto R
S:
	S = u
	goto T
U:
	T = K
	goto V
z:
	Y = X
	goto A
e:
	D = 0
	goto c
f:
	ab = aa
	goto g
h:
	x = w
	goto i
j:
	ac = 8
	goto k
l:
	z = y
	goto m
n:
	ad = 4
	goto o
p:
	B = A
	goto q
r:
	ae = 2
	goto s
t:
	af = C
	goto u
v:
	e = 102
	goto b
}
func Fn15806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, c, n, o, p, f, q, g, r, s, t, h int32
	var u, v, w, d int32
	if l0 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = Fn15801(m, l, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn15118(m, c, l1, 58532744)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn15123(m, c, 58532744)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = g
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8488755)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8488719)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 120, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	goto b
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8488719)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 121, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15123(m, c, 58532744)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn15878(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, j, h, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)))
	h = *(*int32)(unsafe.Add(b, uint32(j)+184))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn16841(m, 8, l0, l0+40)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn15906(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn15907(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn15310(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	Fn17011(m, t, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17013(m, l0, 60, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn15906(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, k, l, c, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if h == 6 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	Fn15375(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15312(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn15312(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn17011(m, u, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn17011(m, w, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, l0, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn15938(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(n)+48))
	if e != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, i, D, c, s, E, f, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, t, T, e, u, U, v, j, V, g, k int32
	var h, l, w, n, x, W, X, o, p, y, q, Y, Z, r, aa, ab int32
	var z, A, ac int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if B == d {
		goto g
	}
	if l3 != 0 {
		c = l3
		s = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	i = Fn15287(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		c = i
		s = i
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn15290(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn15319(m, f, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	J = Fn15354(m, f, I, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	O = Fn15304(m, l1, l2, f, L, c, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(Q == 0) == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8419013)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn16185(m, 16, 165, t, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn15289(m, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
h:
	e = 1
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(V+v<<2)))
	if uint32(j) <= uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto f
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	o = x
	p = 15
f:
	if j == g+l {
		goto e
	}
	y = o
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	z = 15
o:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - 1
	goto d
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn15990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, F, G, H, g, I, h, J, c, u, K, v, L, i, N, O int32
	var P, Q, R, S, T, w, U, x, V, d, y, W, z, j, X, e int32
	var k, f, l, A, n, B, Y, Z, o, p, C, q, aa, ab, r, ac int32
	var ad, D, E, ae, s int32
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if F != 0 {
		s = t
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn15926(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		s = t
		goto c
	}
	g = 0
	if l2 != 0 {
		c = l2
		u = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	h = Fn15285(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn15290(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn15925(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn15923(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S != 0 {
		d = 1
		goto b
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, w, 8710618)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	Fn16185(m, 16, 786691, x, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = w
b:
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = b - 1
	Fn15289(m, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = d
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(X+z<<2)))
	if uint32(j) <= uint32(e) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = j - e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - f
	l = 1
	A = (k - l) & 15
	if f&l == 0 {
		o = f
		p = A
		goto g
	}
	n = 1
	B = f - n
	if k&15 != n {
		o = B
		p = A - n
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	o = B
	p = 15
g:
	if j == e+l {
		goto f
	}
	C = o
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto k
	}
	r = q - 1
l:
	if r != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	D = 15
n:
	E = C - 2
	if E != 0 {
		C = E
		q = D
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y - 1
	goto e
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	r = 15
	goto l
m:
	D = r - 1
	goto n
}
func Fn16211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, d, l, n, o, f, p, g, q, h, r, s, t int32
	var u, c int32
	e = -1
	m.StepsLeft = a - 1
	i = Fn16210(m, l0, 0, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = Fn17007(m, k, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn16210(m, l0, d, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f == 0 {
		goto c
	}
	if base.B2i32(l3 == 0)|base.B2i32(f == l3) != 0 {
		c = 1
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, g, 8819586)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn17013(m, s, t, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = g
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn16314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, p, j, k, l, n, o, h, i, q int32
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = 1073741824
			g = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn16303(m, e, d, 8, c, g, g+128, g+256, l0+32, p)
			b = m.M
			a = m.StepsLeft
			j = d + c
			k = e + c
			l = f - c
			if f < c {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		h = l
	} else {
		n = l1
		o = l2
		h = l3
	}
	if h != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		m.StepsLeft = a - 1
		Fn16303(m, o, n, 8, h, i, i+128, i+256, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, c, o, p, h, d, q, g, e, r, s, i, t, j int32
	var k, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l != 16 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn15066(m, 58546868, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 != 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if l3 < d {
		goto f
	}
	g = d
g:
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, l2, q, g)
c:
	if d != -1 {
		j = d
		k = c
		goto h
	}
	e = c
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8660040)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 109, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
	k = e
h:
	m.StepsLeft = a - 1
	Fn15123(m, k, 58546868)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	goto e
f:
	g = l3
	goto g
}
func Fn16418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, k, p, q, g, r, h, i, s, t, u, d, l, v int32
	var j, w, n, x, e int32
	f = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	if k != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	l = Fn17283(m, c+8, 58547168, 34, 24, 9493)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		e = f
		goto a
	}
	j = l
f:
	if l2 != 0 {
		goto g
	}
h:
	n = 1
	if l3 == 0 {
		e = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	e = n
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn17721(m, k)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	g = Fn17711(m, q, c+8)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	i = 0
	if base.B2i32(h == i)|base.B2i32(g < i) != 0 {
		d = i
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s <= g {
		d = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	d = u
c:
	if d != 0 {
		j = d
		goto f
	}
	goto e
b:
	m.StepsLeft = b
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto h
}
func Fn16526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, e, n, o, p, q, r, s, t int32
	var f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17007(m, 8, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	d = base.I32_wrap_i64(f)
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = b - 1
	e = m.T0[l].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn16461(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b
	return c
}
func Fn16628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, d, e, o, p, f, q, g, h, i, r, j, s int32
	var t, u, v int32
	_ = l
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn16470(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if d == e {
		goto c
	}
	g = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn15069(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn16484(m, j, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn16478(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto j
}
func Fn16675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, n, o, g, p, q, r, s, t, u int32
	var v, w, h, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 12754
	g = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+148))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c+8, 9636, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, e, 8433363)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	d = h
	goto c
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	v = Fn16489(m, t, u, l1, 12754, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = v
	goto f
}
func Fn16746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, c, ad, ae, d, af, ag, ah, D, E, r, g, ai, h, F int32
	var i, G, H, aj, I, ak, J, K, j, s, al, am, an, ao, ap, aq int32
	var L, N, t, k, ar, l, O, n, P, Q, as, R, at, S, T, o int32
	var u, au, f, U, av, V, v, aw, p, w, q, x, W, y, X, ax int32
	var ay, z, A, Y, B, az, aA, C, aB, aC, Z, aa, aD, ab int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	m.StepsLeft = b
	return 1
l:
	m.StepsLeft = b - 1
	c = Fn15285(m, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	ab = e
n:
	m.StepsLeft = b
	return ab
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto l
	}
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn15290(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn15319(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = e
		goto b
	}
	if d != 0 {
		goto o
	}
	D = 0
p:
	if D == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto r
	}
	g = 1
s:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != ai {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F < h {
		j = g
		goto c
	}
	if F <= h {
		goto t
	}
u:
	if r != 0 {
		goto v
	}
	K = -1
w:
	j = K
c:
	s = j
e:
	if s <= 0 {
		goto x
	}
y:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn15315(m, d, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn15400(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		f = e
		goto b
	}
	if d != 0 {
		goto z
	}
	L = 0
A:
	if L == 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 0 {
		goto C
	}
	k = 1
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != ar {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O < l {
		o = k
		goto d
	}
	if O <= l {
		goto E
	}
F:
	if t != 0 {
		goto G
	}
	T = -1
H:
	o = T
d:
	u = o
f:
	if 0 <= u {
		goto I
	}
J:
	f = 1
b:
	if c != 0 {
		goto K
	}
g:
	m.StepsLeft = b - 1
	Fn15289(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = f
	goto n
o:
	D = l1
	goto p
q:
	if l1 != 0 {
		goto L
	}
	E = base.B2i32(d != 0)
M:
	s = E
	goto e
L:
	E = -1
	goto M
r:
	g = -1
	goto s
t:
	i = h<<2 - 4
	G = h + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G - 1
	if H <= 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(aj+i)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(ak+i)))
	if uint32(J) < uint32(I) {
		j = g
		goto c
	}
	if uint32(J) <= uint32(I) {
		i = i - 4
		G = H
		goto N
	}
	goto u
O:
	s = 0
	goto e
v:
	K = 1
	goto w
x:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al | 1
	goto y
z:
	L = l1
	goto A
B:
	if l1 != 0 {
		goto P
	}
	N = base.B2i32(d != 0)
Q:
	u = N
	goto f
P:
	N = -1
	goto Q
C:
	k = -1
	goto D
E:
	n = l<<2 - 4
	P = l + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P - 1
	if Q <= 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(as+n)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(at+n)))
	if uint32(S) < uint32(R) {
		o = k
		goto d
	}
	if uint32(S) <= uint32(R) {
		n = n - 4
		P = Q
		goto R
	}
	goto F
S:
	u = 0
	goto f
G:
	T = 1
	goto H
I:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = au | 2
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = av - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(aw+V<<2)))
	if uint32(v) <= uint32(p) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = v - p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w - q
	x = 1
	W = (w - x) & 15
	if q&x == 0 {
		z = q
		A = W
		goto i
	}
	y = 1
	X = q - y
	if w&15 != y {
		z = X
		A = W - y
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	z = X
	A = 15
i:
	if v == p+x {
		goto h
	}
	Y = z
	B = A
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto V
	}
	C = B - 1
W:
	if C != 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	Z = 15
Y:
	aa = Y - 2
	if aa != 0 {
		Y = aa
		B = Z
		goto U
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U - 1
	goto g
V:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	C = 15
	goto W
X:
	Z = C - 1
	goto Y
}
func Fn16776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto h
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	p = Fn16255(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	t = Fn16255(m, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	x = Fn16255(m, v, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		m.StepsLeft = b
		return 1
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn16237(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn16237(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn16237(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	c = Fn16240(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c == 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	d = Fn16240(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	e = Fn16240(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, e, f, c, p, q, j, k, l, n, o, g, r, s int32
	var t int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(b, uint32(h)+128))
	if i == 0 {
		if 1073741824 <= uint32(l3) {
			d = l1
			e = l2
			f = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = 1073741824
				p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
				q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
				m.StepsLeft = a - 1
				Fn16300(m, e, d, c, p, l0+32, q)
				b = m.M
				a = m.StepsLeft
				j = d + c
				k = e + c
				l = f - c
				if f < c {
					d = j
					e = k
					f = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			g = l
		} else {
			n = l1
			o = l2
			g = l3
		}
		if g != 0 {
			r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn16300(m, o, n, g, r, l0+32, s)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, h, l0+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn16858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, p, j, k, l, n, o, h, i, q int32
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = 1073741824
			g = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn16856(m, e, d, c, g, l0+32, g+128, g+136, p)
			b = m.M
			a = m.StepsLeft
			j = d + c
			k = e + c
			l = f - c
			if f < c {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		h = l
	} else {
		n = l1
		o = l2
		h = l3
	}
	if h != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		m.StepsLeft = a - 1
		Fn16856(m, o, n, h, i, l0+32, i+128, i+136, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var b, bG, bH, D, aE, bI, bJ, Q, aF, R, aG, ar, bK, L, z, S int32
	var t, bL, U, V, u, bM, W, bN, X, bO, Y, bP, aH, bQ, aI, aJ int32
	var as, bR, A, bS, Z, bT, bU, bV, bW, aK, aL, bX, aM, aN, at, bY int32
	var B, bZ, aa, b0, b1, b2, b3, aO, aP, au, b4, aQ, aR, av, b5, C int32
	var b6, ab, b7, b8, b9, ca, aS, aw, aT, aU, aV, aW, aX, aY, ax, ay int32
	var az, cb, aZ, a0, ac, a1, a2, a3, a4, a5, a6, ad, a7, a8, a9, aA int32
	var e, f, aB, g, d, h, i, j, k, l, n, cc, ae, E, c, cd int32
	var F, ce, G, cf, H, I, cg, ba, ch, af, ci, cj, ck, cl, bb, bc int32
	var cm, ag, cn, co, cp, cq, bd, be, N, O, bf, cr, ah, cs, ct, cu int32
	var cv, bg, bh, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, q, r, s int32
	var cw, ai, cx, cy, cz, cA, br, cB, aj, cC, cD, cE, cF, bs, cG, ak int32
	var cH, cI, cJ, cK, bt, bu, bv, bw, cL, al, cM, cN, cO, cP, bx, by int32
	var aC, bz, bA, v, bB, w, am, bC, x, y, J, K, an, ao, ap, aq int32
	var T, P, cQ, cR, bD, cS, cT, cU, bE, cV, cW, bF int32
	var aD int64
	_ = cb
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bF = 15 - cW
	if bF != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
c:
	m.StepsLeft = o
	return 1
e:
	m.StepsLeft = o - 1
	bG = Fn16399(m, l0)
	a = m.M
	o = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	D = bG << 3
	aE = 0
	bI = base.I32_div_s(D+256, int32(32))
	if base.B2i32(l1 == aE)|base.B2i32(b == aE) != 0 {
		T = -1
		goto b
	}
	if base.B2i32(D == 128)|base.B2i32(D == 256) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	Q = 16
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	R = 24
	aG = bJ<<(uint(Q)%32) | aF<<(uint(R)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	z = aG | (ar | bK<<(uint(L)%32))
	S = 2
	t = int32(uint32(D-128) >> (uint(S) % 32))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	U = z ^ bL
	V = 14
	u = 1020
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&u)+uint32(_consts[117])))
	W = 22
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(W)%32))&u)+uint32(_consts[118])))
	X = 6
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&u)+uint32(_consts[119])))
	Y = 255
	bP = *(*int32)(unsafe.Add(a, uint32(U&Y<<(uint(S)%32))+uint32(_consts[120])))
	aH = bM ^ bN ^ bO ^ bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aJ = bQ<<(uint(Q)%32) | aI<<(uint(R)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = aJ | (as | bR<<(uint(L)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	Z = A ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[117])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[118])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(X)%32))&u)+uint32(_consts[119])))
	bW = *(*int32)(unsafe.Add(a, uint32(Z&Y<<(uint(S)%32))+uint32(_consts[120])))
	aK = bT ^ bU ^ bV ^ bW
	aL = aH ^ aK
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aN = bX<<(uint(Q)%32) | aM<<(uint(R)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	B = aN | (at | bY<<(uint(L)%32))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	aa = B ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[117])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[118])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&u)+uint32(_consts[119])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa&Y<<(uint(S)%32))+uint32(_consts[120])))
	aO = b0 ^ b1 ^ b2 ^ b3
	aP = aL ^ aO
	au = 16711935
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aR = b4<<(uint(Q)%32) | aQ<<(uint(R)%32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	C = aR | (av | b5<<(uint(L)%32))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	ab = C ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(V)%32))&u)+uint32(_consts[117])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(W)%32))&u)+uint32(_consts[118])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(X)%32))&u)+uint32(_consts[119])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab&Y<<(uint(S)%32))+uint32(_consts[120])))
	aS = b7 ^ b8 ^ b9 ^ ca ^ aK
	aw = aS ^ aO
	aT = base.I32_rotl(aL^aw, Q)
	aU = aP<<(uint(L)%32)&-16711936 | int32(uint32(aP)>>(uint(L)%32))&au ^ aT
	aV = aU ^ aw
	aW = aH ^ aS
	aX = base.I32_rotr(aW&au, L) | base.I32_rotr(aW, R)&au
	aY = aT ^ aX
	ax = aV ^ aY
	ay = aX ^ aU
	az = 0
	cb = base.B2i32(uint32(D) < 129)
	if uint32(D) < 129 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = 16711935
	a1 = 8
	a2 = 24
	a3 = base.I32_rotr(a0&ac, a1) | base.I32_rotr(a0, a2)&ac
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = base.I32_rotr(a4&ac, a1) | base.I32_rotr(a4, a2)&ac
	if uint32(D) < 193 {
		aA = a5
		e = ay
		f = ax
		aB = a3
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = 16711935
	a7 = 8
	a8 = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = a5
	e = ay ^ (base.I32_rotr(a6&ad, a7) | base.I32_rotr(a6, a8)&ad)
	f = base.I32_rotr(a9&ad, a7) | base.I32_rotr(a9, a8)&ad ^ ax
	aB = a3
d:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ A
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ z
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ z
	l = aA ^ aV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ B
	n = aB ^ aw ^ aY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ C
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	ae = cc ^ e
	E = 14
	c = 1020
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[120])))
	F = 22
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[119])))
	G = 6
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[118])))
	H = 255
	I = 2
	cg = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[117])))
	ba = cd ^ ce ^ cf ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	af = ch ^ f
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[120])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[119])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[118])))
	cl = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[117])))
	bb = ci ^ cj ^ ck ^ cl
	bc = ba ^ bb
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	ag = cm ^ l
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[120])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[119])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[118])))
	cq = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[117])))
	bd = cn ^ co ^ cp ^ cq
	be = bc ^ bd
	N = 16711935
	O = 8
	bf = 24
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	ah = cr ^ n
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[120])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[119])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[118])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[117])))
	bg = cs ^ ct ^ cu ^ cv ^ bb
	bh = bd ^ bg
	bi = bc ^ bh
	bj = base.I32_rotr(be&N, O) | base.I32_rotr(be, bf)&N ^ bi
	bk = 16
	bl = base.I32_rotl(bh, bk)
	bm = bj ^ bl
	p = bm ^ B
	bn = ba ^ bg
	bo = -16711936
	bp = bn<<(uint(O)%32)&bo | int32(uint32(bn)>>(uint(O)%32))&N
	bq = bp ^ bi
	q = bq ^ (bl ^ C)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ e
	r = bj ^ z ^ bp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ l
	s = A ^ bm ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(h)%32) | int32(uint32(s)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(d)%32) | int32(uint32(s)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(j)%32) | int32(uint32(s)>>(uint(k)%32)) ^ f
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	ai = r ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[117])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[118])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[119])))
	cA = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[120])))
	br = cx ^ cy ^ cz ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	aj = s ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[118])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[119])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[120])))
	bs = cC ^ cD ^ cE ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	ak = q ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[117])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[118])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[119])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[120])))
	bt = bs ^ (cH ^ cI ^ cJ ^ cK)
	bu = br ^ bt
	bv = base.I32_rotr(bu&N, O) | base.I32_rotr(bu, bf)&N
	bw = br ^ bs
	cL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	al = p ^ cL
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(E)%32))&c)+uint32(_consts[117])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(F)%32))&c)+uint32(_consts[118])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(G)%32))&c)+uint32(_consts[119])))
	cP = *(*int32)(unsafe.Add(a, uint32(al&H<<(uint(I)%32))+uint32(_consts[120])))
	bx = cM ^ cN ^ cO ^ cP
	by = bw ^ bx
	aC = bt ^ bx
	bz = base.I32_rotl(bw^aC, bk)
	bA = by<<(uint(O)%32)&bo | int32(uint32(by)>>(uint(O)%32))&N ^ bz
	v = bv ^ e ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (at<<(uint(h)%32) | int32(uint32(C)>>(uint(i)%32)))
	bB = bz ^ bv
	w = bB ^ (n ^ aC)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (as<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	am = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (A<<(uint(d)%32) | int32(uint32(aF)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (B<<(uint(d)%32) | int32(uint32(aQ)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (A<<(uint(j)%32) | int32(uint32(aG)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (B<<(uint(j)%32) | int32(uint32(aR)>>(uint(k)%32)))
	bC = aC ^ bA
	x = bC ^ (f ^ bB)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (ar<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	y = l ^ bC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (av<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (C<<(uint(d)%32) | int32(uint32(aI)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (z<<(uint(d)%32) | int32(uint32(aM)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (C<<(uint(j)%32) | int32(uint32(aJ)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (z<<(uint(j)%32) | int32(uint32(aN)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y<<(uint(h)%32) | int32(uint32(w)>>(uint(i)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x<<(uint(h)%32) | int32(uint32(v)>>(uint(i)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w<<(uint(h)%32) | int32(uint32(x)>>(uint(i)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x<<(uint(d)%32) | int32(uint32(v)>>(uint(g)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w<<(uint(d)%32) | int32(uint32(x)>>(uint(g)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y<<(uint(d)%32) | int32(uint32(w)>>(uint(g)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v<<(uint(d)%32) | int32(uint32(y)>>(uint(g)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x<<(uint(j)%32) | int32(uint32(v)>>(uint(k)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w<<(uint(j)%32) | int32(uint32(x)>>(uint(k)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y<<(uint(j)%32) | int32(uint32(w)>>(uint(k)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v<<(uint(j)%32) | int32(uint32(y)>>(uint(k)%32)) ^ p
	if uint32(D) < 129 {
		T = az
		goto b
	}
	J = 31
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v<<(uint(J)%32) | int32(uint32(y)>>(uint(K)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x<<(uint(J)%32) | int32(uint32(v)>>(uint(K)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w<<(uint(J)%32) | int32(uint32(x)>>(uint(K)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y<<(uint(J)%32) | int32(uint32(w)>>(uint(K)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r<<(uint(J)%32) | int32(uint32(p)>>(uint(K)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s<<(uint(J)%32) | int32(uint32(r)>>(uint(K)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q<<(uint(J)%32) | int32(uint32(s)>>(uint(K)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p<<(uint(J)%32) | int32(uint32(q)>>(uint(K)%32)) ^ l
	if uint32(D) < 193 {
		T = az
		goto b
	}
	an = 19
	ao = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(an)%32) | int32(uint32(l)>>(uint(ao)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(an)%32) | int32(uint32(e)>>(uint(ao)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(an)%32) | int32(uint32(f)>>(uint(ao)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(an)%32) | int32(uint32(n)>>(uint(ao)%32)) ^ B
	ap = 31
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (ar<<(uint(ap)%32) | int32(uint32(B)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (as<<(uint(ap)%32) | int32(uint32(z)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (av<<(uint(ap)%32) | int32(uint32(A)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (at<<(uint(ap)%32) | int32(uint32(C)>>(uint(aq)%32)))
	T = az
b:
	P = b + 312
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = aD
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = 9754
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = aD
	bD = 56
	cS = (cR-1)&7 | (cQ<<2+bD)&bD
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cS)
	if T < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	goto f
a:
	m.StepsLeft = o
	return 0
i:
	if D != 192 {
		T = -2
		goto b
	}
	goto j
k:
	aZ = 0
	aA = aZ
	e = ay
	f = ax
	aB = aZ
	goto d
l:
	m.StepsLeft = o - 1
	Fn16183(m)
	a = m.M
	o = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = o - 1
	Fn16184(m, 9104388, 0, 8403621)
	a = m.M
	o = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = o - 1
	Fn16185(m, 6, 176, bE, bE)
	a = m.M
	o = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = o
	return 0
g:
	base.MemoryCopy(m, l0+32, l2, bF)
	goto h
}
func Fn16982(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, l, c, n, o, p, f, q, r, g, s, t int32
	var h int32
	m.StepsLeft = a - 1
	d = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[132])) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[133])) = e
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn17187(m, 75671556, 9841)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	n = *(*int32)(unsafe.Add(b, _consts[134]))
	if base.B2i32(k != c)&base.B2i32(n != c) == c {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn16998(m, 75671464)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[135])) = uint8(f)
	h = f
c:
	*(*int32)(unsafe.Add(b, _consts[136])) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	Fn17186(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[132])) = g
	s = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn17186(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[133])) = 0
	h = g
	goto c
}
func Fn17404(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, l, f, g, n, h, o, i, j, p, q, d, r, s int32
	var t, u, v, w int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 24, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	e = Fn17008(m, 24, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	Fn17399(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17186(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17186(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j == i {
		d = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn17400(m, j, 9995, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
	goto b
}
func Fn17720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, f, k, l, n, o, p, g, q, r, s, e int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == d {
		goto d
	}
	if 0 <= l1 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8459631)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn16185(m, 15, 524550, 8814060, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8459631)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	g = l1 << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(g+q))) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+g)))
	e = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 < l {
		goto f
	}
	goto b
	goto b
}
func Fn17812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, j, k, l, e, n, o, p, q, r, s int32
	_, _, _, _, _ = g, j, n, p, r
	d = m.G0
	c = d + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = l
	e = 9104388
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2 + 2
	m.StepsLeft = a - 1
	n = Fn15251(m, l0, 8520985, d+-48)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15053(m, l0, d+-20, 0, 8520479)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	r = Fn15236(m, l0, 9104337)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9104388
	m.StepsLeft = a - 1
	g = Fn15251(m, l0, 9095247, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	j = Fn18029(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn17915(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, p, l, f, q, g, n, r, s, o, t, u, h, v, i int32
	var j, w, x, y, k, c int32
	d = m.G0
	e = d + -64
	m.G0 = e
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = p
e:
	m.StepsLeft = b - 1
	f = Fn17281(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + -56
	if f < g {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	m.StepsLeft = b - 1
	n = Fn17283(m, d+-60, 58632736, 73, 4, 10255)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[137]))
	if o == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn17721(m, o)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	h = Fn17711(m, u, d+-56)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	j = 0
	if base.B2i32(i == j)|base.B2i32(h < j) != 0 {
		k = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w <= h {
		k = 0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+h<<2)))
	k = y
c:
	c = k
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return c
d:
	l = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	c = 0
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	c = s
	goto b
}
func Fn17948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, x, y, l, n, z, o, h, A, p, q, r, s, c int32
	var B, t, f, i, C, D, E, g, F, u, G, v, w, H, I, J int32
	var e int32
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn15085(m, j, k)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	m.StepsLeft = b
	return 30
a:
	m.StepsLeft = b
	return e
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		e = d
		goto a
	}
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	t = B
g:
	if t <= 0 {
		e = d
		goto a
	}
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(f < i) != 0 {
		g = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C <= f {
		g = 0
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+f<<2)))
	g = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 4 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	I = Fn18043(m, w, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	if I == 0 {
		e = d
		goto a
	}
k:
	e = 31
	goto a
d:
	l = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = 256
	h = z & o
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if h != A&o {
		goto l
	}
	m.StepsLeft = b - 1
	q = Fn15085(m, l, n)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto m
	}
	r = q
n:
	s = r
o:
	if s != 0 {
		goto k
	}
	goto e
l:
	if h != 0 {
		goto p
	}
	p = 1
q:
	s = p
	goto o
p:
	p = -1
	goto q
m:
	r = 0 - q
	goto n
f:
	t = -1
	goto g
i:
	u = f + 1
	if c == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	v = G
s:
	if u < v {
		f = u
		goto h
	}
	e = d
	goto a
r:
	v = -1
	goto s
j:
	m.StepsLeft = b
	return 0
}
func Fn17997(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, g, l, n, h, o, p, i, q, r, s, t, e int32
	var f, u, j, v, w int64
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == d {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn15025(m, b+40, g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto e
	}
	j = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	s = Fn15251(m, l1, 8763062, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = base.B2i32(0 < s)
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	o = Fn15025(m, b+32, h)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = d
		goto a
	}
	goto d
e:
	m.StepsLeft = c - 1
	q = Fn15025(m, b+24, i)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = d
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = u
	goto f
}
func Fn18081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, f, k, l, n, o, p, q, d, r, s, t, u, g int32
	var v, h, w, x, y, z, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	f = Fn18033(m, j, l1, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	p = Fn18034(m, o, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn18042(m, p, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8766836)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 11, 122, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = Fn17706(m, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto c
f:
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	w = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	y = Fn15109(m, 0, c+12, x, 58639708)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto c
e:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s == 16 {
		goto f
	}
	goto b
	goto b
}
func Fn18152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ag, n, ah, f, c, ai, H, d, h, I, aj, s, i, J, ak int32
	var g, j, t, o, u, K, p, L, al, v, N, am, w, O, P, an int32
	var x, Q, ao, y, z, R, ap, S, aq, ar, T, A, e, k, U, V int32
	var W, as, B, X, at, C, Y, Z, au, D, aa, av, E, ab, ac, ad int32
	var ae, F, aw, ax, ay, l, q, az, aA, af, aB, aC, aD, aE, aF, G int32
	r = 0
	ag = m.G0
	n = ag - 16
	m.G0 = n
	if l1 <= r {
		goto i
	}
	f = l1
j:
	m.StepsLeft = b - 1
	c = Fn17007(m, f+1, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		G = r
		goto d
	}
	H = 0
	if f <= 0 {
		goto k
	}
	d = f
	h = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if I < 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[138]))))
	if aj != 224 {
		goto e
	}
	s = 1
	if s < d {
		d = d - s
		h = h + s
		goto l
	}
	q = 0
f:
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	m.StepsLeft = b - 1
	aD = Fn15109(m, 0, n+12, q, 58524408)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = aD
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return G
i:
	m.StepsLeft = b - 1
	ah = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto j
a:
	m.StepsLeft = b
	return 0
b:
	q = l
	goto f
c:
	t = -1
	if g&3 != 0 {
		l = t
		goto b
	}
	if g == 0 {
		goto n
	}
	if 5 <= g {
		goto o
	}
	e = c
	k = j
	U = 3
p:
	V = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= W {
		goto q
	}
	B = V
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= X {
		goto s
	}
	C = V
t:
	Y = 255
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= Z {
		goto u
	}
	D = Y
v:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if 0 <= aa {
		goto w
	}
	E = Y
x:
	if base.I32_extend8_s(B|C|D|E) < 0 {
		l = t
		goto b
	}
	ab = 255
	ac = C&ab<<12 | B&ab<<18
	ad = D << 6 & 16320
	ae = ac | ad
	F = int32(uint32(ac) >> 16)
	switch int32(-1) {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	ax = E | ad
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	ay = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ay)
g:
	l = U - H
	goto b
k:
	g = f
	j = l0
	goto c
e:
	if uint32(d) < 4 {
		goto A
	}
	i = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+f-1+i))))
	if J < 0 {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[138]))))
	if ak&236 != 224 {
		goto h
	}
	if 4 < d+i {
		i = i - 1
		goto B
	}
	l = -1
	goto b
A:
	g = d
	j = h
	goto c
C:
	g = d + i
	j = h
	goto c
h:
	goto C
n:
	q = 0
	goto f
o:
	o = 0
	u = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 255
	p = j + u
	L = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= L {
		goto E
	}
	v = K
F:
	N = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if 0 <= N {
		goto G
	}
	w = K
H:
	O = 255
	P = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	if 0 <= P {
		goto I
	}
	x = O
J:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	if 0 <= Q {
		goto K
	}
	y = O
L:
	if base.I32_extend8_s(v|w|x|y) < 0 {
		l = t
		goto b
	}
	z = o + c
	R = x << 6
	ap = y | R
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(ap)
	S = w << 12
	aq = int32(uint32(S|R&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(aq)
	ar = int32(uint32(S&983040|v<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ar)
	T = o + 3
	A = u + 4
	if A < g-4 {
		o = T
		u = A
		goto D
	}
	e = T + c
	k = j + A
	U = o + 6
	goto p
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[138]))))
	v = al
	goto F
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[138]))))
	w = am
	goto H
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[138]))))
	x = an
	goto J
K:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[138]))))
	y = ao
	goto L
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[138]))))
	B = as
	goto r
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[138]))))
	C = at
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[138]))))
	D = au
	goto v
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[138]))))
	E = av
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	aw = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aw)
	goto g
z:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto g
m:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8746544)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn16185(m, 11, 118, af, af)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = r
	goto d
}
func Fn18245(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, e, i, j, b, f, k, g int32
	m.StepsLeft = c - 1
	d = Fn17008(m, 56, 9104388, 0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	Fn17011(m, d, 9104388, 0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
d:
	if b != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn15248(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
f:
	m.StepsLeft = c
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1049
	b = d
	goto d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	e = Fn17021(m, 8550783)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	if e != 0 {
		goto g
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10413
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10415
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 10416
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 10418
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 10419
	g = b
	goto f
}
func Fn18726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, F, o, p, d, G, H, q, e, r, I, s, t, f int32
	var J, K, u, g, v, L, w, x, h, N, O, y, i, z, P, A int32
	var B, j, k, Q, R, S, C, T, D, U, E int32
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		goto c
	}
	c = l0
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26280(m, 8673880, n)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto h
	}
	o = c + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		c = o
		n = p
		goto g
	}
c:
	d = 0
i:
	if d != 0 {
		goto j
	}
k:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		goto d
	}
	e = l0
	r = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn26280(m, 8674819, r)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto m
	}
	s = e + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		e = s
		r = t
		goto l
	}
d:
	f = 0
n:
	if f != 0 {
		goto o
	}
p:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u == 0 {
		goto e
	}
	g = l0
	v = u
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn26280(m, 8671222, v)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto r
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto q
	}
e:
	h = 0
s:
	if h != 0 {
		goto t
	}
u:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y == 0 {
		goto f
	}
	i = l0
	z = y
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn26280(m, 8443915, z)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto w
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto v
	}
f:
	j = 0
x:
	if j == 0 {
		goto y
	}
	k = 1
	m.StepsLeft = a - 1
	Q = Fn17072(m, j, int32(uint32(l3)>>(uint(k)%32))&k)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		E = k
		goto z
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, C, 8499664)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 104, D, D)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = C
z:
	m.StepsLeft = a
	return E
h:
	d = c
	goto i
j:
	m.StepsLeft = a - 1
	G = Fn17078(m, d, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	f = e
	goto n
o:
	m.StepsLeft = a - 1
	J = Fn17078(m, f, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	goto p
r:
	h = g
	goto s
t:
	m.StepsLeft = a - 1
	N = Fn17072(m, h, l3&1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	goto u
w:
	j = i
	goto x
y:
	m.StepsLeft = a
	return 1
}
func Fn18853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, g, d, k, l, f, i, n, o, p, q, r, s, t int32
	var u, v, w, x, y, e int32
	c = 0
	j = m.G0
	h = 128
	g = j - h
	m.G0 = g
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+144))
	f = *(*int32)(unsafe.Add(b, uint32(l)+12))
	base.MemoryFill(m, g, c, h)
	i = l0 + 20
	m.StepsLeft = a - 1
	n = Fn16242(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16248(m, d, l1, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn16248(m, d, g, 64-f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn16248(m, d, l3, 22)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn16248(m, d, l2, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn16250(m, d, i, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = base.B2i32(x == 1)
b:
	if f != 0 {
		goto c
	}
d:
	m.G0 = g + 128
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, l4, i, f)
	goto d
}
func Fn18855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, f, d, k, l, g, i, n, o, p, q, r, s, t int32
	var u, v, w, x, y, e int32
	c = 0
	j = m.G0
	h = 128
	f = j - h
	m.G0 = f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+144))
	g = *(*int32)(unsafe.Add(b, uint32(l)+12))
	base.MemoryFill(m, f, c, h)
	i = l0 + 20
	m.StepsLeft = a - 1
	n = Fn16242(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16248(m, d, l1, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn16248(m, d, f, 64-g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn16248(m, d, l2, 22)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn16248(m, d, l3, l4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn16250(m, d, i, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = base.B2i32(x == 1)
b:
	if g != 0 {
		goto c
	}
d:
	m.G0 = f + 128
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, l5, i, g)
	goto d
}
func Fn19034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, p, d, q, i, r, s, j, t, e, u, k, l, n int32
	var f, v, w, g int32
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	m.StepsLeft = a - 1
	d = Fn18197(m, c+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if base.B2i32(i == 6)|base.B2i32(i == 912) == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn16637(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+88))
	*(*int32)(unsafe.Add(b, uint32(e)+88)) = l + 1
	if k < l {
		goto e
	}
	n = k
f:
	f = n
c:
	m.StepsLeft = a - 1
	Fn16633(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	g = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8442370)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 127, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	goto c
e:
	n = e
	goto f
}
func Fn19082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, j, k, l, f, n, c, o, p, q, r, s, d, t int32
	var u, v, w, g, x int32
	_ = t
	if l2 == 0 {
		goto e
	}
	if l6 == 0 {
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	f = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn18253(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto c
	}
	if l7 != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	r = m.T0[l6].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l2, l3, l4, l9, l10, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
c:
	m.StepsLeft = a - 1
	t = Fn15222(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8735987)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8735987)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	k = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = a - 1
	p = Fn17111(m, l0+16, l7, l8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = f
		goto c
	}
	goto d
	goto d
}
func Fn19093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, d, k, l, n, e, o, f, p, q, r, g, s int32
	var t int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if base.B2i32(l2 == c)|base.B2i32(h == c)|(base.B2i32(i == c)|base.B2i32(j == c)) != c {
		*(*int32)(unsafe.Add(b, uint32(l4))) = -1
		*(*int32)(unsafe.Add(b, uint32(l3))) = 0
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	d = Fn15080(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn15736(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8500013)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8500013)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15081(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn19376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, d, k, e, l, n, o, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	d = Fn15128(m, 58523212)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn17271(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	q = Fn15100(m, d, n, l3, l2, p, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17014(m, g, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8575847)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524301, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15099(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17011(m, x, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = f
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	i = d
	goto d
}
func Fn19624(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 + 4
	m.StepsLeft = b - 1
	Fn18258(m, c)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17013(m, f, g, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17013(m, i, j, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17013(m, l, n, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn17013(m, p, q, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn17013(m, s, t, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn17013(m, v, w, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		base.MemoryFill(m, c, int32(0), int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn20014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var l, b, e, f, n, o, i, j, k, p, q, g, h, r, s, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if 0 <= l2 {
		g = l1
		h = l2
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	n = Fn16349(m, e, f, b+12, l1, 2147483647)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = f
		goto b
	}
	i = 2147483647
	j = l1 + i
	k = l2 - i
	if 0 <= k {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn16349(m, e, 0, b+12, j, 2147483647)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = f
		goto b
	}
	g = l1 - 2
	h = 1
c:
	m.StepsLeft = a - 1
	r = Fn16349(m, e, 0, b+12, g, h)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
d:
	c = 1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	g = j
	h = k
	goto c
}
func Fn20111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, s, t, u, j, v, k, f, l, w, n, o, g int32
	var h, p, x, y, z, A, B, C, e, D, d int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	s = Fn20076(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		d = 1
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto f
	}
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	f = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26280(m, 8432515, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto h
	}
c:
	g = 0
j:
	if g != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	B = Fn20075(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	if D == 0 {
		d = e
		goto b
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(j)))
	if base.B2i32(v == 1) == 0 {
		d = 0
		goto b
	}
	goto g
i:
	g = f
	goto j
k:
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(r)))
	if p == h {
		e = h
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn16402(m, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17091(m, g, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = h
		goto e
	}
	goto d
	goto d
}
func Fn20228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, d, j, k, l, n, o, p, q, r, f, g, h, s, t int32
	var u, v, w, x, y, c int32
	e = 0
	i = m.G0
	d = i - 80
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 16384 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn20229(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return c
c:
	if l1 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	q = Fn16248(m, p, l4, l5)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q <= 0 {
		c = e
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if g == f {
		c = e
		goto a
	}
	h = d + 16
	m.StepsLeft = a - 1
	s = Fn16250(m, g, h, d+12)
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
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn20229(m, l0, l1, l2, l3, h, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if k == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	n = Fn15809(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = n
		c = 1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn20529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	e = int32(uint32(d) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(e)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(uint32(i) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(j)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(uint32(o) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(uint32(t) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(u)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	return
}
func Fn20546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, g, aP, O, e, u, v, w, P, aQ, x, c, aR, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l, A int32
	var B, n, af, ag, C, h, i, D, aS, aT, aU, o, ah, ai, aj, aV int32
	var ak, aW, al, aX, aY, aZ, a0, p, am, an, ao, ap, aq, q, f, ar int32
	var a1, E, d, a2, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, F, G, aF, aG, aH, r, H, I, s, aI, aJ, J, j, k, K int32
	var a3, a4, a5, t, L, aK, aL, a6, aM, a7, aN, a8, a9, ba, bb, N int32
	var bc int32
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		u = l1
		v = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aQ = m.G0
			x = 16
			c = aQ - x
			m.G0 = c
			aR = *(*int32)(unsafe.Add(a, uint32(P)))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
			X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
			Y = 24
			Z = 8
			aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
			ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c))) = ab
			y = v
			z = u
			ac = 1073741824
			ad = aa
			ae = ab
			l = aR & 7
			A = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn16895(m, c, O)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					n = 16711935
					af = 8
					ag = 24
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
					h = C
					i = B
					D = A + 1
				} else {
					h = ad
					i = ae
					D = A
				}
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aU = aS ^ aT
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aU)
				o = 1
				ah = (l + o) & 7
				ai = ac - o
				if ai != 0 {
					y = y + o
					z = z + o
					ac = ai
					ad = h
					ae = i
					l = ah
					A = D
					continue
				}
				break
				break
			}
			if D == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
				aj = 8
				aV = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aV)
				ak = 16
				aW = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aW)
				al = 24
				aX = int32(uint32(h) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aX)
				aY = int32(uint32(i) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aY)
				aZ = int32(uint32(i) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aZ)
				a0 = int32(uint32(i) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a0)
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = ah
			m.G0 = c + 16
			p = 1073741824
			am = u + p
			an = v + p
			ao = w - p
			if w < p {
				u = am
				v = an
				w = ao
				continue
			}
			break
			break
		}
		ap = am
		aq = an
		q = ao
	} else {
		ap = l1
		aq = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		ar = g + 12
		a1 = m.G0
		E = 16
		d = a1 - E
		m.G0 = d
		a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
		aA = 24
		aB = 8
		aC = as | (au<<(uint(E)%32) | av<<(uint(aA)%32) | at<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		aD = aw | (ay<<(uint(E)%32) | az<<(uint(aA)%32) | ax<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d))) = aD
		aE = a2 & 7
		if q == 0 {
			N = aE
		} else {
			F = aq
			G = ap
			aF = q
			aG = aC
			aH = aD
			r = aE
			H = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					m.StepsLeft = b - 1
					Fn16895(m, d, O)
					a = m.M
					b = m.StepsLeft
					I = *(*int32)(unsafe.Add(a, uint32(d)))
					s = 16711935
					aI = 8
					aJ = 24
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(I&s, aI) | base.I32_rotr(I, aJ)&s
					J = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(J&s, aI) | base.I32_rotr(J, aJ)&s
					j = J
					k = I
					K = H + 1
				} else {
					j = aG
					k = aH
					K = H
				}
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				a5 = a3 ^ a4
				*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a5)
				t = 1
				L = (r + t) & 7
				aK = aF - t
				if aK != 0 {
					F = F + t
					G = G + t
					aF = aK
					aG = j
					aH = k
					r = L
					H = K
					continue
				}
				break
				break
			}
			if K == 0 {
				N = L
			} else {
				*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
				aL = 8
				a6 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a6)
				aM = 16
				a7 = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a7)
				aN = 24
				a8 = int32(uint32(j) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a8)
				a9 = int32(uint32(k) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a9)
				ba = int32(uint32(k) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ba)
				bb = int32(uint32(k) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bb)
				N = L
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ar))) = N
		m.G0 = d + 16
	} else {
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bc
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn20557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, g, aP, O, e, u, v, w, P, aQ, x, c, aR, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l, A int32
	var B, n, af, ag, C, h, i, D, aS, aT, aU, o, ah, ai, aj, aV int32
	var ak, aW, al, aX, aY, aZ, a0, p, am, an, ao, ap, aq, q, f, ar int32
	var a1, E, d, a2, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, F, G, aF, aG, aH, r, H, I, s, aI, aJ, J, j, k, K int32
	var a3, a4, a5, t, L, aK, aL, a6, aM, a7, aN, a8, a9, ba, bb, N int32
	var bc int32
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		u = l1
		v = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aQ = m.G0
			x = 16
			c = aQ - x
			m.G0 = c
			aR = *(*int32)(unsafe.Add(a, uint32(P)))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
			X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
			Y = 24
			Z = 8
			aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
			ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c))) = ab
			y = v
			z = u
			ac = 1073741824
			ad = aa
			ae = ab
			l = aR & 7
			A = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn16908(m, c, O)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					n = 16711935
					af = 8
					ag = 24
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
					h = C
					i = B
					D = A + 1
				} else {
					h = ad
					i = ae
					D = A
				}
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aU = aS ^ aT
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aU)
				o = 1
				ah = (l + o) & 7
				ai = ac - o
				if ai != 0 {
					y = y + o
					z = z + o
					ac = ai
					ad = h
					ae = i
					l = ah
					A = D
					continue
				}
				break
				break
			}
			if D == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
				aj = 8
				aV = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aV)
				ak = 16
				aW = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aW)
				al = 24
				aX = int32(uint32(h) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aX)
				aY = int32(uint32(i) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aY)
				aZ = int32(uint32(i) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aZ)
				a0 = int32(uint32(i) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a0)
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = ah
			m.G0 = c + 16
			p = 1073741824
			am = u + p
			an = v + p
			ao = w - p
			if w < p {
				u = am
				v = an
				w = ao
				continue
			}
			break
			break
		}
		ap = am
		aq = an
		q = ao
	} else {
		ap = l1
		aq = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		ar = g + 12
		a1 = m.G0
		E = 16
		d = a1 - E
		m.G0 = d
		a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
		aA = 24
		aB = 8
		aC = as | (au<<(uint(E)%32) | av<<(uint(aA)%32) | at<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		aD = aw | (ay<<(uint(E)%32) | az<<(uint(aA)%32) | ax<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d))) = aD
		aE = a2 & 7
		if q == 0 {
			N = aE
		} else {
			F = aq
			G = ap
			aF = q
			aG = aC
			aH = aD
			r = aE
			H = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					m.StepsLeft = b - 1
					Fn16908(m, d, O)
					a = m.M
					b = m.StepsLeft
					I = *(*int32)(unsafe.Add(a, uint32(d)))
					s = 16711935
					aI = 8
					aJ = 24
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(I&s, aI) | base.I32_rotr(I, aJ)&s
					J = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(J&s, aI) | base.I32_rotr(J, aJ)&s
					j = J
					k = I
					K = H + 1
				} else {
					j = aG
					k = aH
					K = H
				}
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				a5 = a3 ^ a4
				*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a5)
				t = 1
				L = (r + t) & 7
				aK = aF - t
				if aK != 0 {
					F = F + t
					G = G + t
					aF = aK
					aG = j
					aH = k
					r = L
					H = K
					continue
				}
				break
				break
			}
			if K == 0 {
				N = L
			} else {
				*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
				aL = 8
				a6 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a6)
				aM = 16
				a7 = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a7)
				aN = 24
				a8 = int32(uint32(j) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a8)
				a9 = int32(uint32(k) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a9)
				ba = int32(uint32(k) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ba)
				bb = int32(uint32(k) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bb)
				N = L
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ar))) = N
		m.G0 = d + 16
	} else {
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bc
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn20579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, g, aF, H, e, o, p, q, I, aG, r, c, aH, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X, Y int32
	var Z, aa, ab, v, w, x, aI, aJ, aK, i, ac, ad, j, ae, af, ag int32
	var ah, ai, k, f, aj, aL, y, d, aM, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, z, A, ax, l, B, ay, az, aA, aB, aC int32
	var C, D, E, aN, aO, aP, n, F, aD, G, aQ int32
	aE = m.G0
	g = aE - 16
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	H = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = g + 12
			aG = m.G0
			r = 16
			c = aG - r
			m.G0 = c
			aH = *(*int32)(unsafe.Add(a, uint32(I)))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
			S = 8
			T = 24
			U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
			V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = V
			s = p
			t = o
			W = 1073741824
			h = aH & 7
			u = 0
			X = U
			Y = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					Z = 1
					m.StepsLeft = b - 1
					Fn16296(m, c, H, Z)
					a = m.M
					b = m.StepsLeft
					aa = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
					ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
					v = u + Z
					w = ab
					x = aa
				} else {
					v = u
					w = X
					x = Y
				}
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aK = aI ^ aJ
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aK)
				i = 1
				ac = (h + i) & 7
				ad = W - i
				if ad != 0 {
					s = s + i
					t = t + i
					W = ad
					h = ac
					u = v
					X = w
					Y = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(I))) = ac
			m.G0 = c + 16
			j = 1073741824
			ae = o + j
			af = p + j
			ag = q - j
			if q < j {
				o = ae
				p = af
				q = ag
				continue
			}
			break
			break
		}
		ah = ae
		ai = af
		k = ag
	} else {
		ah = l1
		ai = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		aj = g + 12
		aL = m.G0
		y = 16
		d = aL - y
		m.G0 = d
		aM = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
		as = 8
		at = 24
		au = an | am<<(uint(as)%32) | al<<(uint(y)%32) | ak<<(uint(at)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
		av = ar | aq<<(uint(as)%32) | ap<<(uint(y)%32) | ao<<(uint(at)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = av
		aw = aM & 7
		if k == 0 {
			G = aw
		} else {
			z = ai
			A = ah
			ax = k
			l = aw
			B = 0
			ay = au
			az = av
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					aA = 1
					m.StepsLeft = b - 1
					Fn16296(m, d, H, aA)
					a = m.M
					b = m.StepsLeft
					aB = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
					aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
					C = B + aA
					D = aC
					E = aB
				} else {
					C = B
					D = ay
					E = az
				}
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aP = aN ^ aO
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aP)
				n = 1
				F = (l + n) & 7
				aD = ax - n
				if aD != 0 {
					z = z + n
					A = A + n
					ax = aD
					l = F
					B = C
					ay = D
					az = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(aj))) = G
		m.G0 = d + 16
	} else {
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aQ
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn20598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, g, aS, O, e, v, w, x, P, aT, c, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, y, z, ae, l, af, ag, A int32
	var B, n, ah, ai, C, h, i, D, aU, aV, aW, o, E, aj, ak, aX int32
	var al, aY, am, aZ, a0, a1, a2, F, p, an, ao, ap, aq, ar, q, f int32
	var as, a3, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, G, H, aI, r, aJ, aK, I, J, s, aL, aM, K, j, k int32
	var L, a4, a5, a6, t, N, aN, aO, a7, aP, a8, aQ, a9, ba, bb, bc int32
	var u, bd int32
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		v = l1
		w = l2
		x = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aT = m.G0
			c = aT - 16
			m.G0 = c
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			if Q < 0 {
				F = -1
			} else {
				R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(R)
				S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
				*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(S)
				T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
				*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(T)
				U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
				*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(U)
				V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
				*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(V)
				W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
				*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(W)
				X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
				*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(X)
				Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
				Z = 16
				aa = 24
				ab = 8
				ac = R | (T<<(uint(Z)%32) | U<<(uint(aa)%32) | S<<(uint(ab)%32))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
				ad = V | (X<<(uint(Z)%32) | Y<<(uint(aa)%32) | W<<(uint(ab)%32))
				*(*int32)(unsafe.Add(a, uint32(c))) = ad
				y = w
				z = v
				ae = 1073741824
				l = Q & 7
				af = ac
				ag = ad
				A = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if l == 0 {
						m.StepsLeft = b - 1
						Fn16867(m, c, O)
						a = m.M
						b = m.StepsLeft
						B = *(*int32)(unsafe.Add(a, uint32(c)))
						n = 16711935
						ah = 8
						ai = 24
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, ah) | base.I32_rotr(B, ai)&n
						C = *(*int32)(unsafe.Add(a, uint32(c)+4))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, ah) | base.I32_rotr(C, ai)&n
						h = C
						i = B
						D = A + 1
					} else {
						h = af
						i = ag
						D = A
					}
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
					aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
					aW = aU ^ aV
					*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aW)
					o = 1
					E = (l + o) & 7
					aj = ae - o
					if aj != 0 {
						y = y + o
						z = z + o
						ae = aj
						l = E
						af = h
						ag = i
						A = D
						continue
					}
					break
					break
				}
				if D == 0 {
					F = E
				} else {
					*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
					*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
					ak = 8
					aX = int32(uint32(h) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aX)
					al = 16
					aY = int32(uint32(h) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aY)
					am = 24
					aZ = int32(uint32(h) >> (uint(am) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aZ)
					a0 = int32(uint32(i) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a0)
					a1 = int32(uint32(i) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a1)
					a2 = int32(uint32(i) >> (uint(am) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a2)
					F = E
				}
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = F
			m.G0 = c + 16
			p = 1073741824
			an = v + p
			ao = w + p
			ap = x - p
			if x < p {
				v = an
				w = ao
				x = ap
				continue
			}
			break
			break
		}
		aq = an
		ar = ao
		q = ap
	} else {
		aq = l1
		ar = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		as = g + 12
		a3 = m.G0
		d = a3 - 16
		m.G0 = d
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		if at < 0 {
			u = -1
		} else {
			au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
			*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(au)
			av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
			*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(av)
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
			*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aw)
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ax)
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
			*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ay)
			az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
			*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(az)
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
			*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aB)
			aC = 16
			aD = 24
			aE = 8
			aF = au | (aw<<(uint(aC)%32) | ax<<(uint(aD)%32) | av<<(uint(aE)%32))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
			aG = ay | (aA<<(uint(aC)%32) | aB<<(uint(aD)%32) | az<<(uint(aE)%32))
			*(*int32)(unsafe.Add(a, uint32(d))) = aG
			aH = at & 7
			if q == 0 {
				u = aH
			} else {
				G = ar
				H = aq
				aI = q
				r = aH
				aJ = aF
				aK = aG
				I = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if r == 0 {
						m.StepsLeft = b - 1
						Fn16867(m, d, O)
						a = m.M
						b = m.StepsLeft
						J = *(*int32)(unsafe.Add(a, uint32(d)))
						s = 16711935
						aL = 8
						aM = 24
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aL) | base.I32_rotr(J, aM)&s
						K = *(*int32)(unsafe.Add(a, uint32(d)+4))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aL) | base.I32_rotr(K, aM)&s
						j = K
						k = J
						L = I + 1
					} else {
						j = aJ
						k = aK
						L = I
					}
					a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
					a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
					a6 = a4 ^ a5
					*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a6)
					t = 1
					N = (r + t) & 7
					aN = aI - t
					if aN != 0 {
						G = G + t
						H = H + t
						aI = aN
						r = N
						aJ = j
						aK = k
						I = L
						continue
					}
					break
					break
				}
				if L == 0 {
					u = N
				} else {
					*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
					*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
					aO = 8
					a7 = int32(uint32(j) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a7)
					aP = 16
					a8 = int32(uint32(j) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a8)
					aQ = 24
					a9 = int32(uint32(j) >> (uint(aQ) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a9)
					ba = int32(uint32(k) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ba)
					bb = int32(uint32(k) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bb)
					bc = int32(uint32(k) >> (uint(aQ) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bc)
					u = N
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(as))) = u
		m.G0 = d + 16
	} else {
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bd
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn20620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, g, aD, H, e, o, p, q, I, aE, r, c, aF, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X, Y int32
	var Z, aa, v, w, x, aG, aH, aI, i, ab, ac, j, ad, ae, af, ag int32
	var ah, k, f, ai, aJ, y, d, aK, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, z, A, aw, l, B, ax, ay, az, aA, C, D int32
	var E, aL, aM, aN, n, F, aB, G, aO int32
	aC = m.G0
	g = aC - 16
	m.G0 = g
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aD
	H = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = g + 12
			aE = m.G0
			r = 16
			c = aE - r
			m.G0 = c
			aF = *(*int32)(unsafe.Add(a, uint32(I)))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
			S = 8
			T = 24
			U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
			V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = V
			s = p
			t = o
			W = 1073741824
			h = aF & 7
			u = 0
			X = U
			Y = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					m.StepsLeft = b - 1
					Fn17485(m, c, H)
					a = m.M
					b = m.StepsLeft
					Z = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
					v = u + 1
					w = aa
					x = Z
				} else {
					v = u
					w = X
					x = Y
				}
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aI = aG ^ aH
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aI)
				i = 1
				ab = (h + i) & 7
				ac = W - i
				if ac != 0 {
					s = s + i
					t = t + i
					W = ac
					h = ab
					u = v
					X = w
					Y = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(I))) = ab
			m.G0 = c + 16
			j = 1073741824
			ad = o + j
			ae = p + j
			af = q - j
			if q < j {
				o = ad
				p = ae
				q = af
				continue
			}
			break
			break
		}
		ag = ad
		ah = ae
		k = af
	} else {
		ag = l1
		ah = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		ai = g + 12
		aJ = m.G0
		y = 16
		d = aJ - y
		m.G0 = d
		aK = *(*int32)(unsafe.Add(a, uint32(ai)))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
		ar = 8
		as = 24
		at = am | al<<(uint(ar)%32) | ak<<(uint(y)%32) | aj<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
		au = aq | ap<<(uint(ar)%32) | ao<<(uint(y)%32) | an<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = au
		av = aK & 7
		if k == 0 {
			G = av
		} else {
			z = ah
			A = ag
			aw = k
			l = av
			B = 0
			ax = at
			ay = au
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn17485(m, d, H)
					a = m.M
					b = m.StepsLeft
					az = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
					aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
					C = B + 1
					D = aA
					E = az
				} else {
					C = B
					D = ax
					E = ay
				}
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aN = aL ^ aM
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aN)
				n = 1
				F = (l + n) & 7
				aB = aw - n
				if aB != 0 {
					z = z + n
					A = A + n
					aw = aB
					l = F
					B = C
					ax = D
					ay = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ai))) = G
		m.G0 = d + 16
	} else {
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aO
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn20651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var p, b, q, i, e, f, g, r, d, j, k, l, n, o, h, s int32
	var t int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(c, uint32(l0)+108))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = q
	i = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	n = l1
	o = l2
	h = l3
d:
	if h != 0 {
		goto e
	}
a:
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l0)+108)) = t
	m.G0 = b + 16
	m.StepsLeft = a
	return 1
c:
	e = l1
	f = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn17658(m, f, e, 1073741824, i, l0+32, b+12)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = 1073741824
	j = e + d
	k = f + d
	l = g - d
	if g < d {
		e = j
		f = k
		g = l
		goto f
	}
	n = j
	o = k
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17658(m, o, n, h, i, l0+32, b+12)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20679(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, r, s, t, f, e, d, g, u int32
	var v, h, w, x, i, y, z, A, B, C, D, E, F int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn20678(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	o = Fn18265(m, l, n, c+12, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn18265(m, q, r, c+4, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	f = 20
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g != 0 {
		goto d
	}
	h = 0
e:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = h
	w = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = w
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(e))) = x
	i = 1
f:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn18258(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17011(m, z, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17013(m, B, C, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17014(m, c, 32)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	u = Fn16245(m, g)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(b, uint32(d)+4))
		h = v
		goto e
	}
	i = 0
	goto f
}
func Fn20780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, n, e, o, f, p, c, q, g, h, i int32
	if l1|l2|l3 < 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	l = base.I32_div_u_s(int32(2147483647), l1)
	if l < l3 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1*l2, l1*l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	g = 64
j:
	*(*int32)(unsafe.Add(b, uint32(l5))) = g
	if c != 0 {
		goto k
	}
	h = l4
l:
	m.StepsLeft = a
	return h
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 6
	m.StepsLeft = a
	return l4
b:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l5))) = i
	m.StepsLeft = a
	return i
d:
	d = l1
	goto e
f:
	if l4 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 10
	m.StepsLeft = a
	return l4
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1*l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	f = 64
n:
	*(*int32)(unsafe.Add(b, uint32(l5))) = f
	m.StepsLeft = a
	return e
m:
	f = 0
	goto n
i:
	g = 0
	goto j
k:
	h = c
	goto l
}
func Fn20790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, i, e, j, f, k, l, g, n, o, p, c, h, q, r int32
	var s, t int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
	} else {
		b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
		if b != i {
		} else {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
			j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
			if base.B2i32(l0 == l1)|base.B2i32(e != j) != 0 {
			} else {
				if b != 0 {
					f = b << 3
					if f != 0 {
						k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						base.MemoryCopy(m, k, l, f)
					} else {
					}
					g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
					if g != 0 {
						n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
						o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						base.MemoryCopy(m, n, o, g)
					} else {
					}
					p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
					c = p
				} else {
					c = e
				}
				if c == 0 {
				} else {
					h = c << 1
					if h == 0 {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						base.MemoryCopy(m, q, r, h)
					}
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s&-2 | t&1
			}
		}
	}
	return
}
func Fn20794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, y, g, h, i, c, z, j, k, F, G, H, I, J, K, L int32
	var N, l, A, n, o, p, d, B, q, r, O, s, C, t, u, v int32
	var e, D, w, x, P, E int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if base.B2i32(f == 0)|base.B2i32(f != y) != 0 {
		j = f
		k = y
		goto a
	}
	g = l1 + 1
	h = 8487844
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c == 0 {
		j = c
		k = i
		goto a
	}
	z = 1
	if c == i {
		g = g + z
		h = h + z
		goto e
	}
	j = c
	k = i
a:
	if j-k == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if base.B2i32(l == 0)|base.B2i32(l != A) != 0 {
		q = l
		r = A
		goto b
	}
	n = l1 + 1
	o = 8710424
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d == 0 {
		q = d
		r = p
		goto b
	}
	B = 1
	if d == p {
		n = n + B
		o = o + B
		goto g
	}
	q = d
	r = p
b:
	if q-r == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if base.B2i32(s == 0)|base.B2i32(s != C) != 0 {
		w = s
		x = C
		goto c
	}
	t = l1 + 1
	u = 8665219
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if e == 0 {
		w = e
		x = v
		goto c
	}
	D = 1
	if e == v {
		t = t + D
		u = u + D
		goto i
	}
	w = e
	x = v
c:
	if w-x != 0 {
		E = 12
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(P)
d:
	E = 0
j:
	m.StepsLeft = b
	return E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = N
	goto d
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	goto d
}
func Fn20800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, d, h, t, c, i, j, u, v, w, k, l, n, o, p int32
	var q, r, e, f int32
	g = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 85
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(c+3) {
		e = h
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = c
	n = k + c
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 16711935
	q = l
	r = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + 4
	e = 0
	f = r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	q = c
	r = 0
	goto e
b:
	j = d + 12
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 4 {
		e = h
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = w
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn20815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, e, i, r, c, j, k, s, t, u, l, n, d, v, w int32
	var x, o, p, f, g int32
	h = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	i = 85
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(c+2) {
		f = i
		g = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto c
	}
	n = c
	d = l + c
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = n
	p = v | (w<<8 | x<<16)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 3
	f = 0
	g = p
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.G0 = e + 16
	m.StepsLeft = b
	return g
c:
	o = c
	p = 0
	goto e
b:
	k = e + 13
	m.StepsLeft = b - 1
	s = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, k, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 3 {
		f = i
		g = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = u
	d = k
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn21216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, d, i, j, k, l, f, e, n, o, h, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l3 >> (uint(g) % 32)
	c = l2 >> (uint(g) % 32)
	if c < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < c {
		goto c
	}
	if base.B2i32(b < 0)|base.B2i32(d < b) != 0 {
		f = d
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1>>3-b*j))))
	if k<<(uint(l1&7)%32)&128 == 0 {
		f = d
		e = c
		goto a
	}
b:
	return
a:
	if f < e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = n + l1>>3 - e*o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = p | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	goto b
c:
	if b < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = l
	e = b
	goto a
}
func Fn21359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, c, s, h, t, d, i, u, v, j, e, f, l, w, n int32
	var o, p, k, x, q int32
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 1
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+8)))
	d = int32(uint32(t) >> (uint(h) % 32))
	m.StepsLeft = a - 1
	i = Fn20780(m, l1, h, g, d+h, g, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == 0 {
		goto c
	}
	q = g
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 0
c:
	j = 0
	if d == j {
		k = j
		goto a
	}
	e = j
	f = s
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	n = l | w<<8
	if n == 0 {
		k = e
		goto a
	}
	if uint32(n-128) < 4294967200 {
		goto f
	}
	o = l
g:
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(o)
	p = e + 1
	if d != p {
		e = p
		f = f + 2
		goto e
	}
	k = d
a:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(k+i))) = uint8(x)
	q = i
	goto d
f:
	o = 63
	goto g
}
func Fn21459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, h, n, i, j, d, o, k, g, p, q, r, s, t int32
	var e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if h != 0 {
		goto c
	}
	j = c + 12
	m.StepsLeft = b - 1
	d = Fn20722(m, f, 96, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	g = 0
	m.StepsLeft = b - 1
	p = Fn20727(m, f, 4, g, l1, g, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn20724(m, f, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != l1 {
		goto d
	}
	i = 0
e:
	e = i
	goto b
d:
	i = 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn21465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, f, c, s, t, d, g, h, i, j, u, v int32
	var w, k, l, n, x, y int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if e == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if p == 0 {
		goto b
	}
	c = e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto e
	}
	k = l1
	l = 0
f:
	m.StepsLeft = b - 1
	n = Fn21422(m, l0, d, l, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if n == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	q = Fn21421(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
		c = f
		goto c
	}
g:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b
	return t
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l1) < uint32(h) {
		goto h
	}
	i = h - 1
i:
	j = i << 2
	u = *(*int32)(unsafe.Add(a, uint32(g+j)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+j)))
	k = u
	l = w
	goto f
h:
	i = l1
	goto i
}
func Fn21466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, f, c, s, t, d, g, h, i, j, u, v int32
	var w, k, l, n, x, y int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if e == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if p == 0 {
		goto b
	}
	c = e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto e
	}
	k = l1
	l = 0
f:
	m.StepsLeft = b - 1
	n = Fn21422(m, l0, d, l, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if n == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	q = Fn21421(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
		c = f
		goto c
	}
g:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b
	return t
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l1) < uint32(h) {
		goto h
	}
	i = h - 1
i:
	j = i << 2
	u = *(*int32)(unsafe.Add(a, uint32(g+j)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+j)))
	k = u
	l = w
	goto f
h:
	i = l1
	goto i
}
func Fn21511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var l, g, n, o, d, p, h, e, q, r, b, s, t, f, u, v int32
	var w, i, j, k int32
	_ = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if n == 0 {
		k = l
		goto a
	}
	o = 16
	d = l1<<(uint(o)%32) | l2
	p = *(*int32)(unsafe.Add(a, uint32(g)+36))
	h = p + n<<4 - o
	e = p
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = 4
	r = base.I32_div_s((h-e)>>(uint(q)%32), int32(2))
	b = e + r<<(uint(q)%32)
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = s<<16 | t
	if d == f {
		goto e
	}
	w = base.B2i32(uint32(f) < uint32(d))
	if uint32(f) < uint32(d) {
		goto f
	}
	i = e
g:
	if uint32(f) < uint32(d) {
		goto h
	}
	j = b - 16
i:
	if uint32(i) <= uint32(j) {
		h = j
		e = i
		goto d
	}
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = v
	goto a
f:
	i = b + 16
	goto g
h:
	j = h
	goto i
}
func Fn21617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, h, i, j, k, d, l, v, w, e, f, n, o, p, q, r int32
	var s, g, t, u int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if a != h {
		goto a
	}
	j = 0
	k = j - a
	if k < a {
		goto b
	}
	d = k
c:
	l = d<<2 - 4
	v = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	e = w + l
	f = l + v
	n = d + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n - 1
	if o <= 0 {
		g = j
		goto e
	}
	p = *(*int32)(unsafe.Add(c, uint32(f)))
	q = *(*int32)(unsafe.Add(c, uint32(e)))
	r = 4
	if p == q {
		e = e - r
		f = f - r
		n = o
		goto d
	}
	if uint32(p) < uint32(q) {
		goto f
	}
	s = -1
g:
	g = s
e:
	t = 0
	if a < t {
		goto h
	}
	u = g
i:
	m.StepsLeft = b
	return u
a:
	if h < a {
		goto j
	}
	i = -1
k:
	m.StepsLeft = b
	return i
j:
	i = 1
	goto k
b:
	d = a
	goto c
f:
	s = 1
	goto g
h:
	u = t - g
	goto i
}
func Fn21670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, f, g, j, x, k, l, n, o, p, q, r, c, d, s, y int32
	var e, h, z, t, A, u, B, v, w int32
	i = l2 & 3
	if i != 0 {
		f = l0
		g = l1
		j = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			x = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(f))) = x ^ -1
			k = 4
			l = f + k
			n = g + k
			o = j - 1
			if o != 0 {
				f = l
				g = n
				j = o
				continue
			}
			break
			break
		}
		p = l
		q = n
		r = l2 & -4
	} else {
		p = l0
		q = l1
		r = l2
	}
	if 3 <= uint32(l2-1) {
		c = p
		d = q
		s = r
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			y = *(*int32)(unsafe.Add(a, uint32(d)))
			e = -1
			*(*int32)(unsafe.Add(a, uint32(c))) = y ^ e
			h = 4
			z = *(*int32)(unsafe.Add(a, uint32(d+h)))
			*(*int32)(unsafe.Add(a, uint32(c+h))) = z ^ e
			t = 8
			A = *(*int32)(unsafe.Add(a, uint32(d+t)))
			*(*int32)(unsafe.Add(a, uint32(c+t))) = A ^ e
			u = 12
			B = *(*int32)(unsafe.Add(a, uint32(d+u)))
			*(*int32)(unsafe.Add(a, uint32(c+u))) = B ^ e
			v = 16
			w = s - h
			if w != 0 {
				c = c + v
				d = d + v
				s = w
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn21672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, i, b, d, j, k, l, n, o, p, q, c, r, s, e, f int32
	var t, u, v, w, x, y int32
	h = int32(uint32(l3) >> 16)
	i = l3 & 65535
	b = l0
	d = l1
	j = l2
	k = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = *(*int32)(unsafe.Add(g, uint32(b)))
		n = *(*int32)(unsafe.Add(g, uint32(d)))
		o = 65535
		p = n & o
		q = p * i
		c = 16
		r = int32(uint32(n) >> (uint(c) % 32))
		s = r * i
		e = s + p*h + int32(uint32(q)>>(uint(c)%32))
		f = l + q&o + e<<(uint(c)%32)
		t = k + f
		*(*int32)(unsafe.Add(g, uint32(b))) = t
		u = h * r
		if uint32(e) < uint32(s) {
			v = u + 65536
		} else {
			v = u
		}
		w = int32(uint32(e)>>(uint(c)%32)) + v + base.B2i32(uint32(f) < uint32(l)) + base.B2i32(uint32(t) < uint32(f))
		x = 4
		y = j - 1
		if y != 0 {
			b = b + x
			d = d + x
			j = y
			k = w
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return w
}
func Fn21673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, i, b, d, j, e, k, l, c, n, o, p, q, r, f, s int32
	var t, u, v, w, x, y int32
	h = int32(uint32(l3) >> 16)
	i = l3 & 65535
	b = l0
	d = l1
	j = l2
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		k = *(*int32)(unsafe.Add(g, uint32(b)))
		l = *(*int32)(unsafe.Add(g, uint32(d)))
		c = 16
		n = int32(uint32(l) >> (uint(c) % 32))
		o = n * i
		p = 65535
		q = l & p
		r = q * i
		f = o + q*h + int32(uint32(r)>>(uint(c)%32))
		s = f<<(uint(c)%32) | r&p
		t = k - s
		*(*int32)(unsafe.Add(g, uint32(b))) = t - e
		u = n * h
		if uint32(f) < uint32(o) {
			v = u + 65536
		} else {
			v = u
		}
		w = int32(uint32(f)>>(uint(c)%32)) + v + base.B2i32(uint32(k) < uint32(s)) + base.B2i32(uint32(t) < uint32(e))
		x = 4
		y = j - 1
		if y != 0 {
			b = b + x
			d = d + x
			j = y
			e = w
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return w
}
func Fn21881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, n, E, d, F, G, c, f, e, s, H, t, g, I, o, J int32
	var K, L, N, O, p, h, P, u, v, w, x, y, i, j, z, k int32
	var Q, A, l, R, B, q, C, S, D, T, U int32
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I32_extend16_s(r)
	if r&17 != 0 {
		d = 0
		goto a
	}
	if n&2 != 0 {
		d = l1 + 6
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = E
a:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto f
	}
	c = n >> 5
g:
	f = d
	e = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = e - 1
	g = H
k:
	if uint32(g) <= 127 {
		goto l
	}
m:
	o = 0
c:
	if o == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	K = Fn21874(m, l0, c+J+1, 0, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto o
	}
	if K == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = N + O
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto p
	}
	w = d
	x = p
	y = c
q:
	if c == 1 {
		goto d
	}
	i = w
	j = x
	z = y + 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto s
	}
t:
	A = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(A)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto v
	}
e:
	B = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(B)
	q = 2
	C = z - q
	if q < C {
		i = i + 4
		j = j + q
		z = C
		goto r
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = S + c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(U)
b:
	m.StepsLeft = b
	return l0
f:
	c = G
	goto g
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if s != 0 {
		t = e
		g = s
		goto k
	}
	o = 1
	goto c
j:
	o = 1
	goto c
l:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(I)>>(uint(g)%32))&1 != 0 {
		f = f + 2
		e = t
		goto h
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
	m.StepsLeft = b
	return l0
o:
	m.StepsLeft = b
	return 0
p:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(h) <= 127 {
		goto x
	}
y:
	u = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	v = 1
	w = d + 2
	x = p + v
	y = c - v
	goto q
x:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(P)>>(uint(h)%32))&1 != 0 {
		u = h
		goto z
	}
	goto y
s:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(Q)>>(uint(k)%32))&1 != 0 {
		A = k
		goto u
	}
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(R)>>(uint(l)%32))&1 != 0 {
		B = l
		goto w
	}
	goto e
	goto e
}
func Fn21957(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, e, n, o, p, f, q, g, d, r, s, t int32
	var u, h int32
	_ = l
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	if k == 2 {
		goto c
	}
	l = 75676176
	e = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if n == e {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	if p == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	if q != 1 {
		g = e
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[144]))
	if h <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto a
i:
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn22873(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[146])) = 14323
	m.StepsLeft = b - 1
	d = Fn23177(m, 0, 8413089, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25348144
	m.StepsLeft = b - 1
	Fn23162(m, d, 9104388, c+12, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d != 0 {
		goto j
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[144])) = u
	*(*int32)(unsafe.Add(a, _consts[143])) = 2
	goto a
f:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(o)
	goto g
d:
	goto i
h:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	g = f
	goto d
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn23139(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn22014(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, b, j, g, k, h, l, f, n, d, o, p, q, r, s int32
	_ = q
	i = m.G0
	e = i - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = c - 1
	b = Fn21883(m, 168)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(b))) = 25349172
	f = b + 108
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 117
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	if base.B2i32(g == d)|base.B2i32(h == d)|base.B2i32(g < d) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	q = Fn21879(m, f, h, g, e+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s + (k - h)
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
}
func Fn22017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, g, S, T, U, k, V, w, W, X, c, f, l, Y, x int32
	var r, s, y, Z, z, A, B, C, D, E, F, d, e, G, aa, H int32
	var ab, I, ac, J, ad, n, ae, af, ag, ah, K, ai, o, aj, L, h int32
	var ak, i, p, al, t, u, N, q, O, am, v, P, Q int32
	j = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S <= j {
		goto f
	}
	Q = j
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return Q
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	k = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, g+12, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		v = j
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < W {
		v = j
		goto b
	}
	if w < 0 {
		goto h
	}
	c = w
i:
	f = l0 + 4
	m.StepsLeft = b - 1
	l = Fn23026(m, f, c+1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	if c <= 0 {
		goto c
	}
	x = c & 7
	if x == 0 {
		goto k
	}
	r = k
	s = l
	y = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(Z)
	z = s + 2
	A = 1
	B = r + A
	C = y - A
	if C != 0 {
		r = B
		s = z
		y = C
		goto l
	}
	D = B
	E = z
	F = c & -8
m:
	if uint32(c) < 8 {
		goto c
	}
	d = D
	e = E
	G = F + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	H = 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+H))) = uint16(ab)
	I = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint16)(unsafe.Add(a, uint32(e+I))) = uint16(ac)
	J = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+J))) = uint16(ad)
	n = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	*(*uint16)(unsafe.Add(a, uint32(e+n))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(ah)
	K = G - n
	if n < K {
		d = d + n
		e = e + 16
		G = K
		goto n
	}
c:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1))) = uint16(ai)
	if c < -1 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if o&16 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = o & 2
	if L != 0 {
		goto o
	}
	h = aj
p:
	if c == -1 {
		goto q
	}
	if c < h {
		goto r
	}
	N = h
s:
	q = N
t:
	if q <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	O = o | -32
v:
	am = O & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(am)
d:
	v = f
b:
	P = v
w:
	Q = P
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	X = Fn26287(m, k)
	a = m.M
	b = m.StepsLeft
	c = X
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	P = 0
	goto w
k:
	D = k
	E = l
	F = c
	goto m
o:
	h = 29
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L != 0 {
		goto x
	}
	i = ak
y:
	if h <= 0 {
		u = i
		goto e
	}
	p = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		u = p
		goto e
	}
	t = p + 2
	if uint32(t) < uint32(i+h<<1) {
		p = t
		goto z
	}
	u = t
e:
	q = (u - i) >> 1
	goto t
x:
	i = l0 + 10
	goto y
r:
	N = c
	goto s
u:
	O = o&31 | q<<5
	goto v
}
func Fn22067(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, g, h, b, i, j, d, k, l, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		goto c
	}
	m.StepsLeft = c - 1
	b = Fn21883(m, 44)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
c:
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = c - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(j)
	d = 25366420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25366280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25366560
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	m.StepsLeft = c
	return b
}
func Fn22073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, n, o, f, p, q, r, g, s, h, t, u, i, v int32
	var w, j, k, x, y, z, A, e int32
	_ = o
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if n == 2 {
		goto b
	}
	o = 75676384
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if p == f {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[147]))
	if s != 1 {
		h = f
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	if 0 < j {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, k+16, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	e = z
	goto a
b:
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	if 0 < v {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = w
	goto d
i:
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn22068(m, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	m.StepsLeft = b - 1
	Fn22873(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[150])) = 14359
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[148])) = i
	*(*int32)(unsafe.Add(a, _consts[147])) = 2
	j = i
	goto d
f:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(q)
	goto g
c:
	goto i
h:
	g = 1
	*(*int32)(unsafe.Add(a, _consts[147])) = g
	h = g
	goto c
e:
	m.StepsLeft = b
	return 0
}
func Fn22105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, w, x, y, z, A, c, B, i, C, j, k, g, l, n int32
	var D, h, o, p, E, q, F, r, G, d, H, e, s, I, t, J int32
	var u, v int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(f)+32))
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			x = *(*int32)(unsafe.Add(a, uint32(b)))
			y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
			d = y + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				z = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if z <= l1 {
					A = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = A - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if B != 0 {
						i = 128
					} else {
						i = 2040
					}
					C = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+i))))
					j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+C<<1))))
					k = j & 65535
					g = int32(uint32(l1) >> 4)
					l = g & 31
					if 0 <= j {
						n = 1
						D = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
						r = D
					} else {
						h = 1
						o = 2
						p = c + k&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(l)>>(uint(o)%32))&6
						E = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
						q = g & 7 << (uint(h) % 32)
						F = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
						r = E<<(uint(q+o)%32)&196608 | F
					}
					d = r + l1&15
				}
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = G - 1
			}
		}
		H = int32(*(*uint16)(unsafe.Add(a, uint32(w+d<<1))))
		e = H
	} else {
		e = 1
	}
	s = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(I) <= uint32(e) {
		t = 2
	} else {
		t = 0
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	if uint32(e) < uint32(J) {
		u = s
	} else {
		u = t
	}
	if 65025 < uint32(e) {
		v = s
	} else {
		v = u
	}
	return v
}
func Fn22124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+80)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(b)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(o)
	p = int32(uint32(b)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(p)
	return
}
func Fn22154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var g, c, h, a, k, l, n, e, i, j, f int32
	if l1 <= 0 {
		f = l0
		goto a
	}
	g = 1
	c = l0
	h = l1 + g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a = int32(*(*uint16)(unsafe.Add(d, uint32(c))))
	if uint32(a) <= 255 {
		goto e
	}
	if uint32(a) < 8206 {
		goto b
	}
	if uint32(a) <= 12336 {
		goto f
	}
	if 264 < uint32((a+706)&65535) {
		goto b
	}
	e = base.B2i32(uint32((a+443)&65535) < 65275)
c:
	if e != 0 {
		f = c
		goto a
	}
b:
	i = 1
	j = h - i
	if i < j {
		c = c + 2
		h = j
		goto d
	}
	f = l0 + l1<<(uint(g)%32)
a:
	m.StepsLeft = b
	return f
e:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[151]))))
	e = k & 1
	goto c
f:
	l = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[152]))))
	n = *(*int32)(unsafe.Add(d, uint32(l<<2)+uint32(_consts[153])))
	e = int32(uint32(n)>>(uint(a)%32)) & 1
	goto c
}
func Fn22177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g int64
	var k, c, l, h, n, o, d, p, q, e, i, r, s, t, f, j int32
	m.StepsLeft = b - 1
	g = Fn23297(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = base.I32_wrap_i64(g)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != l {
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e <= 0 {
		f = e
		goto d
	}
	i = e
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0+i<<2+16)))
	m.StepsLeft = b - 1
	Fn23298(m, l1, base.I64_extend_i32_s(r+c))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = t
d:
	j = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	h = 20
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	d = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3-c, h, l0+h, l0+100, 0, l0+4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if 0 < d {
		i = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn23298(m, l1, base.I64_extend32_s(g))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, c, f, k, l, n, d, e, g, o, p, q, r, s, t int32
	var u, v, w int32
	var i int64
	_, _, _ = p, r, v
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if base.B2i32(f == l0+632)|base.B2i32(f == h) == h {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*uint16)(unsafe.Add(a, uint32(e)+536)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = i
	m.StepsLeft = b - 1
	Fn23401(m, g+4)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto e
	}
b:
	m.StepsLeft = b - 1
	p = Fn23309(m, l0+480, 0, 0, c+12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	r = Fn23310(m, l0+480, l1, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn22246(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, l, n, o, d, g, p, q, r, s, h, e, i, j, t int32
	var u, v, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == l {
		goto a
	}
	h = 1
	e = (f + h) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b+e<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+600)) = j
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b+e<<(uint(h)%32))+536)))
	*(*int32)(unsafe.Add(a, uint32(i)+604)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	if v != 0 {
		goto c
	}
	k = u
d:
	m.StepsLeft = c
	return k
a:
	m.StepsLeft = c - 1
	n = Fn22268(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+4))
		g = 1
		p = n ^ g
		*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(p)
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+600)) = q
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		s = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<(uint(g)%32)+536))))
		*(*int32)(unsafe.Add(a, uint32(d)+604)) = s
		goto b
	}
	m.StepsLeft = c
	return 0
c:
	k = -1
	goto d
}
func Fn22291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k int64
	var l, n, o, g, p, q, r, s, h, t, c, d, u, e, v, w int32
	var x, f, y, i, j, z int32
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn23369(m, g, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t <= 0 {
		goto a
	}
	c = 0
	d = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 0
	if c < e {
		f = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v <= c {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+c<<2)))
	f = x
c:
	m.StepsLeft = b - 1
	Fn23378(m, u, f, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i < z {
		c = i
		d = j
		goto e
	}
a:
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return l0
}
func Fn22302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, o, p, k, q, r, s, t, u, v, w, x, y, e int32
	var z, d, j, A, B, l, C, D, E, F, G, H, I, J, K, f int32
	var L, n, N, O, P, Q, R, S, T, U, V, g, W int32
	if l1 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		if base.B2i32(uint32(h) <= 6)&(int32(base.Ui32(int32(113))>>(uint(h)%32))&1) == 0 {
			c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			if c != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				if base.B2i32(uint32(i) <= 6)&(int32(base.Ui32(int32(113))>>(uint(i)%32))&1) == 0 {
					o = *(*int32)(unsafe.Add(a, uint32(c)+8))
					m.StepsLeft = b - 1
					Fn22302(m, l0, o)
					a = m.M
					b = m.StepsLeft
					p = *(*int32)(unsafe.Add(a, uint32(c)+12))
					m.StepsLeft = b - 1
					Fn22302(m, l0, p)
					a = m.M
					b = m.StepsLeft
					k = 1
					q = *(*int32)(unsafe.Add(a, uint32(c)))
					switch q - 8 {
					case 0:
						v = *(*int32)(unsafe.Add(a, uint32(c)+8))
						w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
						if w == 0 {
							e = 0
						} else {
							x = *(*int32)(unsafe.Add(a, uint32(c)+12))
							y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+96)))
							e = base.B2i32(y != 0)
						}
					case 1:
						r = *(*int32)(unsafe.Add(a, uint32(c)+8))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+96)))
						if s != 0 {
							e = k
						} else {
							t = *(*int32)(unsafe.Add(a, uint32(c)+12))
							u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+96)))
							e = base.B2i32(u != 0)
						}
					case 2, 4:
						e = k
					default:
						e = 0
					}
				} else {
					e = int32(base.Ui32(int32(48)) >> (uint(i) % 32))
				}
				z = e & 1
				*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(z)
			} else {
			}
			d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				if base.B2i32(uint32(j) <= 6)&(int32(base.Ui32(int32(113))>>(uint(j)%32))&1) == 0 {
					A = *(*int32)(unsafe.Add(a, uint32(d)+8))
					m.StepsLeft = b - 1
					Fn22302(m, l0, A)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(d)+12))
					m.StepsLeft = b - 1
					Fn22302(m, l0, B)
					a = m.M
					b = m.StepsLeft
					l = 1
					C = *(*int32)(unsafe.Add(a, uint32(d)))
					switch C - 8 {
					case 0:
						H = *(*int32)(unsafe.Add(a, uint32(d)+8))
						I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+96)))
						if I == 0 {
							f = 0
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(d)+12))
							K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+96)))
							f = base.B2i32(K != 0)
						}
					case 1:
						D = *(*int32)(unsafe.Add(a, uint32(d)+8))
						E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+96)))
						if E != 0 {
							f = l
						} else {
							F = *(*int32)(unsafe.Add(a, uint32(d)+12))
							G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
							f = base.B2i32(G != 0)
						}
					case 2, 4:
						f = l
					default:
						f = 0
					}
				} else {
					f = int32(base.Ui32(int32(48)) >> (uint(j) % 32))
				}
				L = f & 1
				*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(L)
			} else {
			}
			n = 1
			N = *(*int32)(unsafe.Add(a, uint32(l1)))
			switch N - 8 {
			case 0:
				S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+96)))
				if T == 0 {
					g = 0
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+96)))
					g = base.B2i32(V != 0)
				}
			case 1:
				O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+96)))
				if P != 0 {
					g = n
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+96)))
					g = base.B2i32(R != 0)
				}
			case 2, 4:
				g = n
			default:
				g = 0
			}
		} else {
			g = int32(base.Ui32(int32(48)) >> (uint(h) % 32))
		}
		W = g & 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(W)
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn22415(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[154]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[154]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[155]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[154]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[154]))))
	return h & 31
}
func Fn22419(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[154]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[154]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[155]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[154]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[156]))))
	return h & 3
}
func Fn22445(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[157]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[157]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[158]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[157]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[157]))))
	return h & 31
}
func Fn22453(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[157]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[157]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[158]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[157]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[157]))))
	return int32(base.Ui32(int32(28672))>>(uint(i)%32)) & d
}
func Fn22474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, d, j, k, f, c, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = g, q
	if l1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < i {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn22779(m, 14607, 14608, 0, l2<<1, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto b
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 14264
b:
	f = 0
	m.StepsLeft = a - 1
	c = Fn22476(m, l0, f, l2, f, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if n <= 0 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn22782(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
d:
	e = 0
	m.StepsLeft = a - 1
	g = Fn22475(m, l0, e, l2, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+16))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, b, K, j, L, k, r, N, s, O, f, g, l, P, Q int32
	var t, n, h, u, v, i, w, x, y, o, z, A, B, d, C, D int32
	var R, E, F, G, H, I, J, S, p, T, U, V, W int32
	_ = V
	q = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(K+l1<<3)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if k < q {
		goto d
	}
	r = k >> 5
e:
	if uint32(j) < uint32(r) {
		goto f
	}
	f = 65535
g:
	g = l0 + 8
	l = j + 1
	P = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	n = base.I32_extend16_s(t)
	if n < 0 {
		goto h
	}
	h = n >> 5
i:
	if l < h {
		goto j
	}
	u = h
k:
	v = 0
	if v <= l {
		goto l
	}
	i = v
m:
	if t&17 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677816
	C = e + -60
	D = g + i<<1 + 6
p:
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(R)
	E = 0
	G = E
	H = E
	I = D
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(P-16)+12)) = I
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if J&17 != 0 {
		p = q
		goto a
	}
	if J&2 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = S
a:
	m.StepsLeft = c - 1
	T = Fn22511(m, l0, p+l2<<1, l3)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	V = Fn23022(m, b)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return T
d:
	r = L
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 != 0 {
		goto s
	}
	s = N
t:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+s))))
	f = O
	goto g
s:
	s = l0 + 14
	goto t
h:
	h = Q
	goto i
j:
	u = l
	goto k
l:
	i = u
	goto m
u:
	if uint32(d) <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	F = 65512
w:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(F)
	G = d
	H = o
	I = o
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677816
	y = e + -60
	o = x + i<<1
	z = h - i
	if f < z {
		goto x
	}
	A = z
y:
	B = 0
	if B <= f {
		goto z
	}
	d = B
A:
	if 0 <= d {
		goto u
	}
	C = y
	D = o
	goto p
n:
	if n&2 != 0 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w != 0 {
		x = w
		goto c
	}
	goto o
B:
	x = l0 + 14
	goto c
x:
	A = f
	goto y
z:
	d = A
	goto A
v:
	F = d<<5 | 8
	goto w
r:
	p = e + -58
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn22735(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(l0-c) < 128 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, _consts[160]))
	if uint32(l0-d) < 128 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if uint32(l0-e) < 128 {
		return 2
	}
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(l0-f) < 128 {
		return 3
	}
	g = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(l0-g) < 128 {
		return 4
	}
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	if uint32(l0-h) < 128 {
		return 5
	}
	i = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(l0-i) < 128 {
		return 6
	}
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(l0-j) < 128 {
		b = 7
	} else {
		b = -1
	}
	return b
}
func Fn22757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, d, q, e, f, r, g, s, h, t int32
	var i, u int32
	_ = l
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == 2 {
		goto b
	}
	l = 75677100
	c = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if n == c {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	if q != 1 {
		e = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b
	return u
b:
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto a
g:
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn22777(m, 14301, 14302, 0, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		goto i
	}
	h = g
j:
	*(*int32)(unsafe.Add(a, _consts[169])) = h
	*(*int32)(unsafe.Add(a, _consts[168])) = 2
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(o)
	goto e
c:
	goto g
f:
	d = 1
	*(*int32)(unsafe.Add(a, _consts[168])) = d
	e = d
	goto c
h:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 14835
	m.StepsLeft = b - 1
	Fn22873(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[170])) = 14834
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = s
	goto j
}
func Fn22814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, q, r, d, g, j, s, t, u, e, v, k, w, l int32
	var x, n, o, h, i int32
	var y int64
	f = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < q {
		i = f
		goto b
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = f
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
f:
	d = c + 16
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = 25347284
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(g)
	if g < l3 {
		goto g
	}
	j = g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	m.StepsLeft = b - 1
	s = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	Fn22815(m, l0, c+8, d, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		h = f
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if v != 0 {
		goto j
	}
	k = 0
	if base.B2i32(l4 == k)|base.B2i32(e < k) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto a
	}
	if e < l3 {
		goto k
	}
	if l3 == e {
		goto l
	}
	n = 15
m:
	o = n
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
a:
	h = e
c:
	i = h
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 0 {
		goto f
	}
	goto e
g:
	j = l3
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	h = e
	goto c
k:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(l)
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x == -124 {
		o = l
		goto n
	}
	goto a
l:
	n = -124
	goto m
}
func Fn22826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, B, j, C, f, D, E, F, c, G, o, g, p, k int32
	var l, q, d, h, r, s, t, u, n, v, w, e, x, y, H, I int32
	var J int32
	z = 0
	A = m.G0
	i = A - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(j)
	if B <= j {
		goto c
	}
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	f = i + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25347212
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < D {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	c = l1
f:
	m.StepsLeft = b - 1
	G = Fn26287(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn26275(m, c, 95, G+1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto g
	}
	g = 0
h:
	if g <= 0 {
		goto b
	}
	p = 0
	if c == p {
		goto i
	}
	k = c
	l = 8837958
	q = 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if h == 0 {
		goto k
	}
	if d == 0 {
		goto l
	}
	if uint32((h-65)&255) < 26 {
		goto m
	}
	s = h
n:
	if uint32((d-65)&255) < 26 {
		goto o
	}
	t = d
p:
	u = s - t&255
	if u != 0 {
		w = u
		goto q
	}
	n = 1
	v = q - n
	if v != 0 {
		k = k + n
		l = l + n
		q = v
		goto j
	}
	w = 0
q:
	e = w
a:
	if e != 0 {
		goto r
	}
	x = 3
s:
	if e != 0 {
		goto t
	}
	y = g - 3
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, f, c+x, y)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto v
	}
b:
	goto d
e:
	m.StepsLeft = b - 1
	E = Fn21982(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		c = E
		goto f
	}
v:
	m.StepsLeft = b
	return
g:
	g = o - c
	goto h
i:
	e = -1
	goto a
k:
	if d != 0 {
		goto w
	}
	r = 0
x:
	e = r
	goto a
w:
	r = -1
	goto x
l:
	e = 1
	goto a
m:
	s = h | 32
	goto n
o:
	t = d | 32
	goto p
r:
	x = p
	goto s
t:
	y = g
	goto u
}
func Fn22938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, d, h, e, f, i, j, q, k, r int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n|o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p&1 != 0 {
		goto a
	}
	g = 0
	if g < l2 {
		goto c
	}
	d = g
d:
	h = 0
	if h < l1 {
		goto e
	}
	e = h
f:
	if 1114111 <= e {
		goto g
	}
	f = e
h:
	if uint32(f) <= uint32(d) {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21885(m, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
c:
	d = l2
	goto d
e:
	e = l1
	goto f
g:
	f = 1114111
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = 1114111
	if uint32(i) <= uint32(d) {
		goto k
	}
	j = d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	m.StepsLeft = b - 1
	Fn22936(m, l0, c+4, 2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto j
k:
	j = i
	goto l
b:
	m.StepsLeft = b
	return 0
}
func Fn22940(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, e, j, k, v, f, g, w, h, c, l, d, i int32
	var n, x, y, z, o, A, B, p, C, q, D, E int32
	_ = D
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r|s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if t&1 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < 0 {
		goto e
	}
	j = e >> 5
f:
	switch j - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn22933(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21885(m, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	D = Fn22901(m, l0, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto l
	}
	p = B
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = C
	goto d
h:
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < k {
		goto n
	}
	g = f >> 5
o:
	if uint32(g) <= uint32(k) {
		d = 65535
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto p
	}
	h = w
q:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto c
	}
	if c&1024 == 0 {
		goto r
	}
	d = c
c:
	i = d
s:
	if 65535 < i {
		q = i
		goto d
	}
	goto i
e:
	j = u
	goto f
n:
	g = v
	goto o
p:
	h = l1 + 6
	goto q
r:
	if 1 == g {
		d = c
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if l&64512 != 56320 {
		d = c
		goto c
	}
	i = c<<10 + l - 56613888
	goto s
j:
	m.StepsLeft = b - 1
	x = Fn23387(m, n, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto a
	}
	goto k
b:
	m.StepsLeft = b
	return
l:
	p = l1 + 6
	goto m
}
func Fn23045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var N, d, s, l, O, n, e, t, u, o, v, w, x, b, P, y int32
	var p, f, Q, z, A, B, C, D, g, h, E, i, R, F, j, S int32
	var G, q, H, r, k, T, I, U, J, K, L int32
	N = m.G0
	d = N - 16
	m.G0 = d
	if l4 != 0 {
		goto c
	}
	s = 1
d:
	l = 0
	if base.B2i32(s == l)|base.B2i32(l4 < l) == l {
		goto e
	}
	L = 0
f:
	m.G0 = d + 16
	m.StepsLeft = c
	return L
c:
	s = l3
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto g
	}
	e = n >> 5
h:
	if l1 < e {
		goto i
	}
	t = e
j:
	u = 0
	if u <= l1 {
		goto k
	}
	o = u
l:
	v = e - o
	if l2 < v {
		goto m
	}
	w = v
n:
	x = 0
	if x <= l2 {
		goto o
	}
	b = x
p:
	if b <= l4 {
		goto q
	}
r:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	k = d + 12
	if base.B2i32(k == r)|base.B2i32(b < r) != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < T {
		goto a
	}
	if b < l4 {
		goto s
	}
	if l4 == b {
		goto t
	}
	J = 15
u:
	K = J
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = K
a:
	L = b
	goto f
g:
	e = O
	goto h
i:
	t = l1
	goto j
k:
	o = t
	goto l
m:
	w = l2
	goto n
o:
	b = w
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto w
	}
	y = P
x:
	p = o<<1 + y
	if b <= 0 {
		goto b
	}
	if b&1 != 0 {
		goto y
	}
	B = p
	C = l3
	D = b
z:
	if b == 1 {
		goto b
	}
	g = B
	h = C
	E = D + 2
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto B
	}
C:
	F = 0
D:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto E
	}
F:
	G = 0
G:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(G)
	q = 2
	H = E - q
	if q < H {
		g = g + 4
		h = h + q
		E = H
		goto A
	}
b:
	goto r
w:
	y = l0 + 6
	goto x
y:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(f) <= 127 {
		goto H
	}
I:
	z = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(z)
	A = 1
	B = p + 2
	C = l3 + A
	D = b - A
	goto z
H:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(Q)>>(uint(f)%32))&1 != 0 {
		z = f
		goto J
	}
	goto I
B:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(R)>>(uint(i)%32))&1 != 0 {
		F = i
		goto D
	}
	goto C
E:
	S = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[142])))
	if int32(uint32(S)>>(uint(j)%32))&1 != 0 {
		G = j
		goto G
	}
	goto F
s:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+b))) = uint8(I)
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U == -124 {
		K = I
		goto v
	}
	goto a
t:
	J = -124
	goto u
}
func Fn23070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, e, n, h, c, i, j, o, p, d, q, r, k, s, t int32
	var l int32
	f = 0
	if base.B2i32(l1 <= l4)&base.B2i32(f < l1) == f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if h < 0 {
		goto c
	}
	c = h >> 5
d:
	i = 2147483637 - c
	if base.B2i32(i < l1)|base.B2i32(i < l2) != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	o = Fn23011(m, e, l1+c, l2+c, 1, j, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if o == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if r&2 != 0 {
		goto f
	}
	k = q
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k - c
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&2 != 0 {
		goto h
	}
	l = s
i:
	m.StepsLeft = b
	return c<<1 + l
b:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	m.StepsLeft = b
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	m.StepsLeft = b
	return l3
c:
	c = n
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	k = 29
	goto g
h:
	l = d + 6
	goto i
}
func Fn23102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[157]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[157]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4876
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[158]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[157]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[157]))))
	return int32(base.Ui32(int32(-323586))>>(uint(i)%32)) & d
}
func Fn23141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, j, Q, t, R, e, c, aE, aF, S, T, u, U int32
	var V, v, W, X, Y, w, Z, f, h, k, aa, ab, ac, x, ad, ae int32
	var y, l, af, z, n, o, A, ag, ah, ai, aj, B, aG, C, d, aH int32
	var ak, al, am, D, an, ao, ap, E, aq, F, ar, G, as, at, g, i int32
	var p, au, av, aw, H, ax, ay, I, q, az, J, r, s, K, aA, aB int32
	var aC, aD int32
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto i
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(O)
	P = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	j = P
	Q = O
j:
	t = Q + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = t
	if t < 63 {
		C = j
		goto e
	}
	R = t + 1
	e = l0 + 20
	if e == j {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn21884(m, j, R)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	C = B
e:
	d = C + L
	if (l1^d)&3 != 0 {
		goto m
	}
	if l1&3 == 0 {
		g = l1
		i = d
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	al = 1
	am = d + al
	D = l1 + al
	if D&3 == 0 {
		goto n
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto a
	}
	ao = 2
	ap = d + ao
	E = l1 + ao
	if E&3 == 0 {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	if aq == 0 {
		goto a
	}
	F = 3
	ar = d + F
	G = l1 + F
	if G&F == 0 {
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	if as == 0 {
		goto a
	}
	at = 4
	g = l1 + at
	i = d + at
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	au = -2139062144
	if (16843008-p|p)&au != au {
		J = g
		r = p
		s = i
		goto g
	}
	av = g
	aw = p
	H = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	ax = 4
	ay = H + ax
	I = av + ax
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	az = -2139062144
	if (16843008-q|q)&az == az {
		av = I
		aw = q
		H = ay
		goto q
	}
	J = I
	r = q
	s = ay
g:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto a
	}
	K = J + 1
	aA = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD != 0 {
		K = K + aB
		aA = aC
		goto r
	}
a:
	m.StepsLeft = b
	return
i:
	j = N
	Q = L
	goto j
k:
	m.StepsLeft = b - 1
	c = Fn21883(m, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c == 0 {
		goto s
	}
	if (e^c)&3 != 0 {
		goto t
	}
	if e&3 == 0 {
		f = e
		h = c
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
	if S == 0 {
		goto b
	}
	T = c + 1
	u = l0 + 21
	if u&3 == 0 {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	if U == 0 {
		goto b
	}
	V = c + 2
	v = l0 + 22
	if v&3 == 0 {
		goto v
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto b
	}
	X = 3
	Y = c + X
	w = l0 + 23
	if w&X == 0 {
		goto w
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto b
	}
	f = l0 + 24
	h = c + 4
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = -2139062144
	if (16843008-k|k)&aa != aa {
		z = f
		n = k
		o = h
		goto h
	}
	ab = f
	ac = k
	x = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	ad = 4
	ae = x + ad
	y = ab + ad
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	af = -2139062144
	if (16843008-l|l)&af == af {
		ab = y
		ac = l
		x = ae
		goto x
	}
	z = y
	n = l
	o = ae
h:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(n)
	if n&255 == 0 {
		goto b
	}
	A = z + 1
	ag = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if aj != 0 {
		A = A + ah
		ag = ai
		goto y
	}
b:
	C = c
	goto e
f:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = e
	n = aF
	o = c
	goto h
u:
	f = u
	h = T
	goto d
v:
	f = v
	h = V
	goto d
w:
	f = w
	h = Y
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
m:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	J = l1
	r = aH
	s = d
	goto g
n:
	g = D
	i = am
	goto c
o:
	g = E
	i = ap
	goto c
p:
	g = G
	i = ar
	goto c
}
func Fn23160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, k, e, l, n int32
	f = m.G0
	b = f - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25679724
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < g {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	d = b + 32
	base.MemoryFill(m, d, int32(0), int32(112))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 0 {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25695688
	m.StepsLeft = c - 1
	Fn23161(m, e, b+12, b+4, l3)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	m.StepsLeft = c - 1
	Fn23139(m, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
d:
	m.StepsLeft = c - 1
	i = Fn23158(m, l0, l1, d, l3)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		goto f
	}
	e = i
	goto e
a:
	m.StepsLeft = c
	return
}
func Fn23201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, g, f, h, p, q, i, r, s, t, j, u, k, l, n int32
	var c, d, e int32
	b = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < o {
		c = b
		d = b
		e = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = g & 268435455
	switch int32(uint32(g)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	k = 0
	l = k
	n = k
d:
	c = l
	d = n
	e = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = t + f<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	l = j + 2
	n = u
	goto d
b:
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		i = q + f<<2
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		c = 0
		d = r
		e = i + 4
		goto a
	}
	h = 0
	c = h
	d = h
	e = b
	goto a
}
func Fn23347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, c, q, r, s, d, t, u, e, i, j, f, k, v, l int32
	var w, x, n, y, g, o, z, A int32
	_ = z
	h = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	q = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(b, uint32(c))) = 25677816
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	d = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if e < 0 {
		goto d
	}
	i = e >> 5
e:
	if 0 < i {
		goto f
	}
g:
	m.StepsLeft = a - 1
	z = Fn23022(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	i = u
	goto e
f:
	j = e
	f = h
	k = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if j&2 != 0 {
		goto i
	}
	l = v
j:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l+f))))
	m.StepsLeft = a - 1
	Fn23345(m, l0, w, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if g < 0 {
		goto k
	}
	o = g >> 5
l:
	if n < o {
		j = g
		f = f + 2
		k = n
		goto h
	}
	goto g
i:
	l = d + 6
	goto j
k:
	o = y
	goto l
}
func Fn23455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < g {
		c = d
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h == 0 {
		goto d
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if s == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+8))
	c = y
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < l {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if n == 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(p)
j:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(q)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	goto e
b:
	m.StepsLeft = b
	return 0
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if o != 0 {
		goto j
	}
	goto i
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < w {
		c = f
		goto a
	}
	x = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(x)
	goto g
}
func Fn23651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, c, k, l, f, g, h int32
	d = l2
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l0 == e) == e {
		goto c
	}
d:
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21885(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	c = Fn21883(m, 16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == f {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i <= 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return
f:
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn21885(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
}
func Fn23785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, e, j, d, k, l, n, o, f, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171])))
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn21883(m, 56)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(0 < o) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn23075(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn22782(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < j {
		goto c
	}
	d = c + 4
	m.StepsLeft = b - 1
	Fn22780(m, d, 14426, 14265, 0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 14264
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171]))) = c
	m.StepsLeft = b
	return
}
func Fn23791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, d, g, l, e, n, o, p, q, r, s, t, f, u int32
	var v, w, x, y, z, A, h, B, C, D, E, i, F int32
	_, _, _ = q, s, x
	j = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	d = c + 24
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 33
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(g)
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	if l0 == g {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	q = Fn21879(m, d, o, p, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn21878(m, d, 95, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = c + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	x = Fn21879(m, d, v, w, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[172]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	h = Fn22787(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	i = h
g:
	m.StepsLeft = b - 1
	Fn21835(m, c+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto e
f:
	C = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	D = Fn22787(m, C, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
	goto g
}
func Fn23871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, k, l, d, e, f, a, g, n, h, i, c int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l != 0 {
		goto b
	}
	d = l0 + 4
c:
	e = j<<1 + d
	f = e + l1<<1
	a = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if a&63488 != 55296 {
		c = a
		goto a
	}
	if a&1024 == 0 {
		goto d
	}
	if l1 <= 0 {
		c = a
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if i&64512 != 55296 {
		c = a
		goto a
	}
	c = a + i<<10 - 56613888
a:
	return c
b:
	d = k
	goto c
d:
	g = l1 + 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if g == n {
		c = a
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(e+g<<1))))
	if h&64512 != 56320 {
		c = a
		goto a
	}
	return a<<10 + h - 56613888
}
func Fn23943(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var k int32
	var f, b, c, g, d, h, i, j float64
	k = *(*int32)(unsafe.Add(e, uint32(l7)))
	if k <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	f = float64(8.64e+07)
	b = base.F64_floor(base.F64_div(l0, f))
	c = base.F64_sub(l0, base.F64_mul(b, f))
	if base.F64_lt(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ge(c, float64(8.64e+07)) == 0 {
		goto d
	}
	g = float64(1)
e:
	d = base.F64_add(b, g)
	if base.F64_eq(d, b) != 0 {
		goto f
	}
	h = base.F64_add(l0, base.F64_mul(d, float64(-8.64e+07)))
g:
	i = d
	j = h
h:
	*(*int32)(unsafe.Add(e, uint32(l6))) = base.I32_trunc_sat_f64_s(j)
	m.StepsLeft = a - 1
	Fn23942(m, base.I32_trunc_sat_f64_s(i), l1, l2, l3, l4, l5, l7)
	e = m.M
	a = m.StepsLeft
	goto b
c:
	g = float64(-1)
	goto e
d:
	i = b
	j = c
	goto h
f:
	h = float64(0)
	goto g
}
func Fn23967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ae, e, af, ag, A, ah, ai, B, l, n, C, D, f, c, g int32
	var o, p, E, F, q, G, r, s, t, H, d, aj, I, J, K, L int32
	var N, O, P, h, u, Q, R, S, T, U, i, ak, al, am, an, V int32
	var ao, W, ap, X, v, Y, w, x, Z, y, aq, ar, as, at, k, aa int32
	var j int32
	var ab, ac, ad int64
	_ = aj
	z = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < af {
		j = z
		goto a
	}
	ag = 57553728
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	if A == -1 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	B = A
	l = 57553732
	n = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = ag + n*384
	D = 0
	f = 24
	c = D
	g = B
	o = l
	p = D
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = base.B2i32(31 < g) << 2
	F = *(*int32)(unsafe.Add(a, uint32(E+(C+p<<5))))
	if F == -1 {
		goto h
	}
	q = 0
	G = F
	r = E + o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+128+G<<2)))
	if s == 0 {
		goto j
	}
	if q < s {
		goto k
	}
	t = q
l:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H != -1 {
		q = t
		G = H
		r = r + 4
		goto i
	}
	d = t
m:
	aj = base.B2i32(c < d)
	if c < d {
		goto n
	}
	I = f
o:
	if c < d {
		goto p
	}
	J = c
q:
	if base.B2i32(g < 32)|base.B2i32(d <= c) != 0 {
		h = I
		u = J
		goto c
	}
	if f == 5 {
		goto r
	}
	K = c
s:
	L = g & 31
	N = base.B2i32(L != 5) | base.B2i32(ah < ai)
	if N != 0 {
		goto t
	}
	O = K
u:
	if N != 0 {
		goto v
	}
	P = f
w:
	h = P
	u = O
c:
	Q = p + 1
	R = *(*int32)(unsafe.Add(a, uint32(C+Q<<5)))
	if R != -1 {
		f = h
		c = u
		g = R
		o = o + 32
		p = Q
		goto g
	}
	S = n + 1
	T = *(*int32)(unsafe.Add(a, uint32(S*384)+uint32(_consts[173])))
	if T != -1 {
		goto x
	}
y:
	U = h
z:
	if U != 23 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto A
	}
	V = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V < ao {
		j = V
		goto a
	}
	ab = 12
	ac = base.I64_rem_s(base.I64_extend_i32_s(am)*ab+17, int64(19))
	if ac < 0 {
		goto B
	}
	ad = ab
C:
	if base.B2i32(5 < i)&base.B2i32(ac < ad) == 0 {
		j = i
		goto a
	}
	W = i + 1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = W
	if 0^base.B2i32(W < i) != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = ap
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
d:
	X = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X < v {
		k = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if w < x {
		goto D
	}
	Z = w
E:
	y = 0
	if base.B2i32(base.B2i32(Y == w)|base.B2i32(Y <= Z) == y)|base.B2i32(x <= y) == y {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if as <= 0 {
		k = v
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	k = at
b:
	aa = k
G:
	j = aa
	goto a
e:
	U = 24
	goto z
h:
	d = 0
	goto m
j:
	h = f
	u = c
	goto c
k:
	t = s
	goto l
n:
	I = g
	goto o
p:
	J = d
	goto q
r:
	K = d
	goto s
t:
	O = d
	goto u
v:
	P = L
	goto w
x:
	if h == 24 {
		B = T
		l = l + 384
		n = S
		goto f
	}
	goto y
A:
	m.StepsLeft = b
	return 0
B:
	ad = -7
	goto C
D:
	Z = x
	goto E
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq <= 0 {
		k = v
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = ar
	goto G
}
func Fn24087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, i, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	_ = n
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	c = l0 + 52
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 61
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	n = Fn21879(m, c, k, l, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p <= 0 {
		goto a
	}
	g = 0
	e = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q+e)))
	m.StepsLeft = b - 1
	s = Fn24083(m, l0+4, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	h = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h < u {
		g = h
		e = e + 4
		goto c
	}
	goto a
	goto a
}
func Fn24113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, f, i, j, c, k, d, e, l, n, o, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < g {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if h == 0 {
		goto f
	}
g:
	if l2 != 0 {
		e = l2
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn21883(m, 320)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	d = 0
	base.MemoryFill(m, c, d, int32(320))
	*(*uint8)(unsafe.Add(a, uint32(c)+161)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = 57565060
	*(*int32)(unsafe.Add(a, uint32(c))) = 57575356
	e = c
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	m.StepsLeft = b - 1
	Fn22791(m, l, l1, e, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	if l2 == 0 {
		goto c
	}
	goto d
f:
	m.StepsLeft = b - 1
	f = Fn22777(m, 15184, 14311, 15639, l3)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 14264
	goto g
a:
	m.StepsLeft = b
	return
i:
	if l2 == 0 {
		goto c
	}
	goto d
h:
	e = 0
	goto b
}
func Fn24259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, q, r, s, t, g, h, e, u, i, d, j, k, v, f, l int32
	var w, n, o, p int32
	m.StepsLeft = c - 1
	b = Fn21883(m, 32)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = *(*int32)(unsafe.Add(a, uint32(t+l1<<3)))
		h = g >> 31
		e = s + (g ^ h - h) + l2 + 1
		if l4 != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l4)+4))
			i = u
		} else {
			i = 0
		}
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b))) = 57578300
		j = l3*37 + i + 298634171
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		if base.B2i32(e == d)|base.B2i32(l3 <= d) == d {
			k = 32
			v = base.I32_div_s(l3-k, k)
			f = e
			l = d
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				n = w + l*37
				o = f + v + 1
				if uint32(o) < uint32(e+l3) {
					f = o
					l = n
					continue
				}
				break
				break
			}
			p = n
		} else {
			p = d
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + j*37
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn24382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, p, h, q, i, r, j, f, s, g, k, l, t, n, u int32
	var v, o, w, x, y, z, A, e int32
	d = 0
	m.StepsLeft = b - 1
	c = Fn26045(m, l1, 57580184, 57580268, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		e = d
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if h&1 != 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if i&1 != 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto d
	}
	f = j >> 5
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto f
	}
	k = g >> 5
g:
	if f != k {
		e = d
		goto a
	}
	l = l0 + 4
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g&2 != 0 {
		goto h
	}
	n = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if v&2 != 0 {
		goto j
	}
	o = u
k:
	m.StepsLeft = b - 1
	w = Fn26274(m, o, n, f<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(w == 0) == 0 {
		e = d
		goto a
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if x != y {
		e = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	e = base.B2i32(z == A)
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q&1 != 0 {
		goto l
	}
	e = d
	goto a
d:
	f = r
	goto e
f:
	k = s
	goto g
h:
	n = c + 10
	goto i
j:
	o = l0 + 10
	goto k
}
func Fn24434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, q, aa, ab, ac, ad, g, ae, af, ag, c, ah, h, ai, e int32
	var aj, i, r, s, ak, t, u, v, w, j, x, y, al, z, am, A int32
	var B, C, an, k, D, E, ao, F, ap, G, H, I, J, aq, K, ar int32
	var L, N, O, as, l, n, P, at, o, au, Q, R, S, av, p, T int32
	var U, aw, d, V, ax, ay, W, az, aA, X, aB, aC, aD, aE, aF, aG int32
	var Y int32
	_, _ = ax, az
	Z = m.G0
	f = Z - 128
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn24182(m, f, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24491(m, l1+96, g, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag <= 0 {
		goto e
	}
	W = 5
f:
	m.StepsLeft = b - 1
	az = Fn24180(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aB = Fn24212(m, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, X, aB, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Y = aF
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = Y
	m.G0 = f + 128
	m.StepsLeft = b
	return
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ab = Fn24212(m, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)+108))
		Y = ad
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	c = f - -64
	m.StepsLeft = b - 1
	Fn24906(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	h = 5
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if i < 0 {
		goto h
	}
	r = i >> (uint(h) % 32)
i:
	switch r - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
c:
	d = -1
a:
	m.G0 = e + 32
	if d < 0 {
		goto o
	}
	V = d
p:
	m.StepsLeft = b - 1
	ax = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	W = V
	goto f
n:
	p = 0
	T = 5
	U = 57607032
	m.StepsLeft = b - 1
	aw = Fn23036(m, c, p, T, U, p, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	if aw == p {
		d = h
		goto a
	}
	goto c
m:
	l = 4
	n = 0
	P = 57607012
	m.StepsLeft = b - 1
	at = Fn23036(m, c, n, l, P, n, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	if at == n {
		d = l
		goto a
	}
	o = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if Q < o {
		goto q
	}
	R = Q >> 5
r:
	S = 57607022
	m.StepsLeft = b - 1
	av = Fn23036(m, c, o, R, S, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	if av != 0 {
		goto c
	}
	d = o
	goto a
l:
	k = 0
	D = 3
	E = 57606988
	m.StepsLeft = b - 1
	ao = Fn23036(m, c, k, D, E, k, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	if ao == k {
		goto s
	}
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if G < F {
		goto t
	}
	H = G >> 5
u:
	I = 57606996
	J = 0
	m.StepsLeft = b - 1
	aq = Fn23036(m, c, F, H, I, J, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	if aq == J {
		goto v
	}
	K = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if L < K {
		goto w
	}
	N = L >> 5
x:
	O = 57607004
	m.StepsLeft = b - 1
	as = Fn23036(m, c, K, N, O, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	if as != 0 {
		goto c
	}
	d = 3
	goto a
k:
	j = 0
	x = 2
	y = 57606976
	m.StepsLeft = b - 1
	al = Fn23036(m, c, j, x, y, j, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	if al == j {
		goto y
	}
	z = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < z {
		goto z
	}
	B = A >> 5
A:
	C = 57606982
	m.StepsLeft = b - 1
	an = Fn23036(m, c, z, B, C, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if an != 0 {
		goto c
	}
	d = 7
	goto a
j:
	s = 6
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto B
	}
	t = ak
C:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u == 49 {
		goto D
	}
	v = -1
E:
	if u == 48 {
		goto F
	}
	w = v
G:
	d = w
	goto a
h:
	r = aj
	goto i
B:
	t = c + s
	goto C
D:
	v = 7
	goto E
F:
	w = s
	goto G
y:
	d = 6
	goto a
z:
	B = am
	goto A
s:
	d = 1
	goto a
t:
	H = ap
	goto u
v:
	d = 2
	goto a
w:
	N = ar
	goto x
q:
	R = au
	goto r
o:
	V = h
	goto p
}
func Fn24486(m *base.Module, l0 int32, l1 float64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, i, D, E, j, p, F, G, k, f, q, H, d, l, r int32
	var I, g, J, n, s, K, L, t, u, v int32
	var e, w, x, y, z, A, B, o, h int64
	_ = K
	C = m.G0
	b = C + -64
	m.G0 = b
	if base.F64_gt(l1, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 65810
	v = 9
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b - -64
	m.StepsLeft = c
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 57577716
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i)
	m.StepsLeft = c - 1
	Fn24217(m, b, l1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn24222(m, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	w = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = F + G
	f = p + k - 1
	if 0 <= f {
		goto e
	}
	o = w
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto g
	}
	h = o
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	n = 0
	if base.I32_extend16_s(j) <= n {
		goto i
	}
	s = n
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(s)
	m.StepsLeft = c - 1
	K = Fn24180(m, b)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 5 {
		goto k
	}
	t = 5
l:
	if h == 1 {
		goto m
	}
	u = t
n:
	v = u
	goto d
a:
	m.StepsLeft = c
	return
e:
	q = 2
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	d = f - k
	l = f<<(uint(q)%32) - k<<(uint(q)%32)
	y = w
	z = base.I64_extend_i32_u(f) + 1
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H&1 != 0 {
		goto p
	}
	if 15 < uint32(d) {
		g = 0
		goto b
	}
	g = base.I32_wrap_i64(int64(uint64(x)>>(uint(base.I64_extend_i32_u(l))%64))) & 15
b:
	A = base.I64_extend8_s(base.I64_extend_i32_u(g)) + y*10
	B = z - 1
	if 0 < B {
		d = d - 1
		l = l - 4
		y = A
		z = B
		goto o
	}
	o = A
	goto f
p:
	r = 0
	if base.B2i32(d < r)|base.B2i32(p <= d) != 0 {
		g = r
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(x)))))
	g = I
	goto b
g:
	h = 0 - o
	goto h
i:
	s = n - j
	goto j
k:
	t = 7
	goto l
m:
	u = 6
	goto n
}
func Fn24510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, g, e, o, h, p, q, r, s, f, t, i int32
	var u, v, w, x, c int32
	if l0 == l1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch j - 1 {
	case 0, 1:
		goto e
	default:
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	switch g - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto c
g:
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == f {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn21883(m, 84)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	w = Fn24694(m, i, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
	goto a
f:
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == e {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn21883(m, 2848)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn23683(m, h, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto a
}
func Fn24545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, e, l, n, o, p, f, g, q, h, i int32
	var r int64
	m.StepsLeft = b - 1
	c = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	if c <= 34 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, c+12)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 0 {
		goto e
	}
f:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	f = d
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	m.StepsLeft = b - 1
	Fn24531(m, f, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h&1 != 0 {
		goto g
	}
	if h == 0 {
		goto h
	}
	i = 16
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
h:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = 34
	goto b
a:
	m.StepsLeft = b
	return
d:
	f = e
	g = c
	goto b
e:
	m.StepsLeft = b - 1
	Fn21885(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	i = 65808
	goto i
}
func Fn24553(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, l, h, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, i, e, f, j, g, k, E, F, G, H, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	n = *(*int32)(unsafe.Add(a, uint32(l-h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p-h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(o == r) == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if s != t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if u != v {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if w != x {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if y != z {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+318)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+318)))
	if A != B {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+336)))
	if C != D {
		b = c
		goto a
	}
	i = 338
	e = l0 + i
	f = l1 + i
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if g == 0 {
		goto d
	}
	k = 2
	if j == g {
		e = e + k
		f = f + k
		goto c
	}
d:
	if g-j != 0 {
		b = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+337)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+337)))
	if E != F {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	b = base.B2i32(G == H)
a:
	m.StepsLeft = d
	return b
b:
	m.StepsLeft = d
	return 1
}
func Fn24654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, g, y, j, k, z, l, d, c, A, h int32
	var n, B, o, i, C, D, e, p, f, E, F, G, q, H, I, J int32
	var r, K, L, N int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto e
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(w) < 32 {
		l = 0
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	m.StepsLeft = b - 1
	g = Fn25360(m, l1, l0+4, x)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if j < 0 {
		goto f
	}
	k = j >> 5
g:
	if g != k {
		l = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z + g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
e:
	r = 0
i:
	m.StepsLeft = b
	return r
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if h < 0 {
		goto j
	}
	n = h >> 5
k:
	if uint32(n) <= uint32(d) {
		e = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h&2 != 0 {
		goto l
	}
	o = B
m:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if i&64512 != 55296 {
		e = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= d+1 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn23039(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = D
n:
	if f == -1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	F = Fn22921(m, E, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto d
	}
	if uint32(f) < 65536 {
		goto o
	}
	q = 2
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H + q
	goto h
f:
	k = y
	goto g
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = base.B2i32(I-J == l)
	goto i
a:
	if e&63488 == 55296 {
		goto q
	}
	p = e
r:
	f = p
	goto n
j:
	n = A
	goto k
l:
	o = c + 6
	goto m
q:
	p = -1
	goto r
o:
	q = 1
	goto p
}
func Fn24781(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _ = l, s, y
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn24769(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if d&1 != 0 {
		goto d
	}
	e = d & 30
e:
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(e)
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+52))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(j)
	m.StepsLeft = a - 1
	l = Fn23003(m, l1, c+10, 0, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+52))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(q)
	m.StepsLeft = a - 1
	s = Fn23003(m, l1, c+12, 0, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+52))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(w)
	m.StepsLeft = a - 1
	y = Fn23003(m, l1, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
d:
	e = 2
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn24820(m *base.Module, l0 int32, l1 int64) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n int32
	a = base.I32_wrap_i64(l1)
	b = 255
	c = (l0-a>>8)*(a&127) + base.I32_wrap_i64(int64(uint64(l1)>>40))&b - 2
	d = base.I32_div_s(c, int32(254))
	e = d + base.I32_wrap_i64(int64(uint64(l1)>>48))&b
	if a&128 != 0 {
		f = e - 4
		g = 251
		h = base.I32_div_s(f, g)
		l = h
		n = (f-h*g)<<16 + 262144
	} else {
		i = e - 2
		j = 254
		k = base.I32_div_s(i, j)
		l = k
		n = (i-k*j)<<16 + 131072
	}
	return base.I32_wrap_i64(int64(uint64(l1)>>32))&-16777216 + l<<24 | (n | ((c-d*254)<<8 + 512))
}
func Fn24839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, d, k, l, n, o, p, f, q, r, s, g, t, h int32
	var i, u, v, w, x, y, z, A, B int32
	_ = x
	j = m.G0
	c = j - 176
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	e = l0 + 80
	m.StepsLeft = a - 1
	d = Fn22967(m, c+12, c+8, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = a - 1
	n = Fn22969(m, d, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn22968(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 176
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn23016(m, c+112, l0+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23033(m, f, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(d)+32))
	h = int32(*(*int16)(unsafe.Add(b, uint32(d)+28)))
	if h < g {
		goto d
	}
	i = h >> 5
e:
	m.StepsLeft = a - 1
	u = Fn23060(m, r, d+24, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22940(m, p, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn23022(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn22969(m, d, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	goto c
d:
	i = t
	goto e
}
func Fn24856(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x float64
	var y, i, j, k, l, n, c, o, d, e, z, A, B, C, f, D int32
	var E, F, G, H, I int32
	var p, g, h, q, r, s, t, u, v, J int64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	if 0 < l1 {
		goto a
	}
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(I)
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	w = Fn26198(m, base.F64_convert_i64_u(l1))
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	x = Fn26198(m, base.F64_convert_i32_s(y))
	a = m.M
	b = m.StepsLeft
	i = base.I32_trunc_sat_f64_s(base.F64_div(w, x))
	j = i + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = j & 65535
	if k == 0 {
		goto c
	}
	p = base.I64_extend_i32_u(k)
	if l&1 != 0 {
		goto d
	}
	g = 1
e:
	n = int32(uint32(l) >> 1)
	if n != 0 {
		goto f
	}
	u = g
g:
	v = u
h:
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	if J < v {
		goto i
	}
	d = j
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32))(m, f, D, E, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	v = 0
	goto h
d:
	g = p
	goto e
f:
	c = n
	h = p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = h * h
	if c&1 != 0 {
		goto o
	}
	s = 1
p:
	t = s * q
	o = int32(uint32(c)>>1) & 32767
	if o != 0 {
		c = o
		h = r
		q = t
		goto n
	}
	u = t
	goto g
o:
	s = r
	goto p
i:
	d = i
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, e, z, base.I32_extend16_s(d), l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
}
func Fn24925(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d float64
	var e, f, i, j, k int32
	var l, n, o, p int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	case 6:
		goto g
	case 7:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return d
i:
	p = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	h = Fn26203(m, float64(10), base.F64_convert_i32_s(f))
	b = m.M
	a = m.StepsLeft
	d = base.F64_convert_i64_s(base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(h, base.F64_convert_i64_s(p)))))
	goto a
h:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a
	return base.F64_convert_i32_s(k)
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a
	return base.F64_convert_i32_s(j)
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return base.F64_convert_i32_s(i)
e:
	o = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return base.F64_convert_i64_s(o)
d:
	n = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a
	return base.F64_convert_i64_s(n)
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != 0 {
		goto i
	}
	l = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a
	return base.F64_convert_i64_s(l)
b:
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn26203(m, float64(10), base.F64_convert_i32_s(e))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(g, c)
}
func Fn24958(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, c, i, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, w, x, y, z, A int32
	_, _ = x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57598000
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+296))
	if e != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+300))
	if c != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	m.StepsLeft = a - 1
	Fn22768(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+308))
	m.StepsLeft = a - 1
	Fn23139(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+312))
	m.StepsLeft = a - 1
	Fn23349(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+316))
	if f != 0 {
		goto i
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	m.StepsLeft = a - 1
	Fn22782(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = 0
	m.StepsLeft = a - 1
	x = Fn21985(m, l0+88)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn23022(m, l0+24)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	Fn23404(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn23075(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	s = Fn22908(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, q, e, f, h, i, j, k, r, s, t, u int32
	var g, v, w, d int32
	var x, y int64
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < n {
		d = l5
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	p = Fn25054(m, o, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != l4 {
		goto c
	}
	if l4 <= 0 {
		d = l5
		goto a
	}
	e = c
	f = l3
	h = l4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int64)(unsafe.Add(b, uint32(f)))
	y = *(*int64)(unsafe.Add(b, uint32(e)))
	if x != y {
		goto c
	}
	i = 8
	j = h - 1
	if j != 0 {
		e = e + i
		f = f + i
		h = j
		goto d
	}
	d = l5
a:
	m.G0 = c + 256
	m.StepsLeft = a
	return d
c:
	if l5 == -1 {
		goto e
	}
	g = l5
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn25041(m, v, l1, l2, g, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = g
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l3, l4, l6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = t
	goto f
}
func Fn25193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, d, l, n, e, f, g, o, p, b, q, r, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		c = -1
		goto b
	}
	switch l1 {
	case 0:
		b = 2048
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		c = 16
		goto b
	case 7:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return -1
b:
	return c
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if r&b != 0 {
		goto i
	}
	h = 16
j:
	c = h
	goto b
e:
	b = 1024
	goto a
h:
	b = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	return p >> 12
f:
	b = 1
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = n & 768
	if e == 512 {
		goto k
	}
	f = 25
l:
	if e != 0 {
		goto m
	}
	g = 16
n:
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k&12 != 0 {
		goto o
	}
	d = 21
p:
	return d
o:
	d = 20
	goto p
k:
	f = 24
	goto l
m:
	g = f
	goto n
i:
	h = 17
	goto j
}
func Fn25375(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, b, n, o, e, f, g, h, i, p, d, q, j, r, s, t int32
	var u, k int32
	_, _ = r, t
	l = m.G0
	b = l - 80
	m.G0 = b
	m.StepsLeft = a - 1
	n = Fn25376(m, l0, b+76, b+72, b+68, b - -64)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = 2
	*(*uint16)(unsafe.Add(c, uint32(b)+4)) = uint16(o)
	*(*int32)(unsafe.Add(c, uint32(b))) = 25677816
	e = *(*int32)(unsafe.Add(c, uint32(b)+72))
	f = *(*int32)(unsafe.Add(c, uint32(b)+68))
	g = *(*int32)(unsafe.Add(c, uint32(b)+64))
	h = *(*int32)(unsafe.Add(c, uint32(b)+76))
	m.StepsLeft = a - 1
	i = Fn25377(m, e, f, g, int32(uint32(h)>>31), b)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn21883(m, 136)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	t = Fn23022(m, i)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d
e:
	m.G0 = b + 80
	m.StepsLeft = a
	return k
c:
	k = 0
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	j = 60
	m.StepsLeft = a - 1
	r = Fn25238(m, d, h*((e*j+f)*j+g)*1000, i)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, q, g, r, s, h, t, u, v, i, w, x, y, j int32
	var k, z, l, n, e, f, o, A, B, C, D int32
	_, _ = u, B
	m.StepsLeft = a - 1
	c = Fn23177(m, 0, 8969480, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn23164(m, c, 8512460, 0, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn25390(m, d, l0, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < s {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 2
	i = d
e:
	m.StepsLeft = a - 1
	Fn23139(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	y = int32(*(*int8)(unsafe.Add(b, uint32(int32(uint32(x)>>28))+uint32(_consts[174]))))
	j = y
g:
	if j == 7 {
		goto h
	}
i:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	h = Fn23164(m, c, 8510675, d, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23151(m, h, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = h
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	j = -1
	goto g
h:
	k = -1
	if l2 == 0 {
		e = k
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < z {
		e = k
		goto c
	}
	if l1 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	if l&-268435456 != 1879048192 {
		goto k
	}
	n = 4
	e = l << (uint(n) % 32) >> (uint(n) % 32)
c:
	f = e
d:
	m.StepsLeft = a - 1
	o = Fn23164(m, c, 8510675, 0, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn23151(m, o, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23139(m, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	f = -1
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 17
	f = -1
	goto d
}
func Fn25440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, k, l, n, o, p, e, q, r, f, s, g, h, t int32
	var u, i, v, w, x, y, z int32
	_, _, _ = t, w, y
	d = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	n = Fn22037(m, k, l, l1, l2, l3, c+72, c+76)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if 0 < p {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if e <= 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+4)))
	if q&1 != 0 {
		goto c
	}
d:
	f = 0
	s = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l4)+4)))
	if g < f {
		goto e
	}
	h = g >> 5
f:
	m.StepsLeft = a - 1
	t = Fn23019(m, l4, f, h, n, 0, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn23014(m, c+8, l3, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23004(m, l4, i, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn23022(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
c:
	r = 2
	*(*uint16)(unsafe.Add(b, uint32(l4)+4)) = uint16(r)
	goto d
e:
	h = s
	goto f
}
func Fn25545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, l, n, o, p, e, q, r, f, s, t, c, u int32
	var v, g, h, w, x, y, z int32
	_ = o
	d = 75680664
	i = *(*int32)(unsafe.Add(a, _consts[175]))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[175]))
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if k == 0 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	if n != 0 {
		goto a
	}
	o = 75677140
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[176])) = d
	*(*int32)(unsafe.Add(a, _consts[177])) = p
	*(*int32)(unsafe.Add(a, _consts[175])) = d
a:
	e = l0 + 224
	q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if q != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if f != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if g < 0 {
		goto j
	}
	h = g >> 5
k:
	if h-l3 == u {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if w != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(l)
	goto e
f:
	m.StepsLeft = b - 1
	Fn25516(m, e, l4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto g
	}
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn25518(m, e, f, l2, l3, l3, l1, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto i
j:
	h = v
	goto k
l:
	m.StepsLeft = b
	return c
m:
	m.StepsLeft = b
	return c
}
func Fn25603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, k, l, n, o, p, q, r, s, t, u, v, c, w, x int32
	var y, d, g, e, h, i int32
	var z, A float64
	if l0 == l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	k = *(*int32)(unsafe.Add(a, uint32(j-f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n-f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l != p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q != r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if s != t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if u != v {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if c != w {
		goto a
	}
	if c <= 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = y
	g = c
	e = x
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(z, A) != 0 {
		goto a
	}
	h = 8
	i = g - 1
	if i != 0 {
		d = d + h
		g = i
		e = e + h
		goto d
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 1
}
func Fn25699(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, d, f, n, g, o, p, q, r, s, t, u, v, h int32
	var w, i, j, x, y, k, z, A int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = 0
	if base.B2i32(c == l0+24)|base.B2i32(c == e) == e {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+1052))
	f = 0
	if base.B2i32(d == f)|base.B2i32(d == l0+1056) == f {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+3124))
	if g != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+3120))
	m.StepsLeft = a - 1
	Fn25692(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+3128))
	m.StepsLeft = a - 1
	Fn25692(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3132)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+3112))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn21978(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto k
	}
	k = i
l:
	m.StepsLeft = a - 1
	Fn21885(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21885(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn21885(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn21885(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn25690(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn21978(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = y
	goto l
}
func Fn25897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, R, c, d, r, b, e, f, S, s, t, T, u, g, v, w int32
	var l, x, y, z, A, n, B, C, D, U, E, o, F, h, i, V int32
	var G, H, W, I, j, J, K, p, L, N, O, P, q, Q, X int32
	k = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	r = l3 - 15
	if k < r {
		b = r
	} else {
		b = k
	}
	e = l3 - b
	f = d + 72
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if s&2 != 0 {
		t = l2 + 6
	} else {
		t = S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = base.I32_extend16_s(s)
	if u < 0 {
		g = T
	} else {
		g = u >> 5
	}
	if b < g {
		v = b
	} else {
		v = g
	}
	w = 0
	if w <= b {
		l = v
	} else {
		l = w
	}
	x = t + l<<1
	if f == x {
	} else {
		y = g - l
		if e < y {
			z = e
		} else {
			z = y
		}
		A = 0
		if A <= e {
			n = z
		} else {
			n = A
		}
		if n <= 0 {
		} else {
			B = n << 1
			if B == 0 {
			} else {
				base.MemoryCopy(m, f, x, B)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(f+e<<1))) = uint16(C)
	D = l3 + 15
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if E < C {
		o = U
	} else {
		o = E >> 5
	}
	if D < o {
		F = D
	} else {
		F = o
	}
	h = F - l3
	i = d + 104
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if G&2 != 0 {
		H = l2 + 6
	} else {
		H = V
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		j = W
	} else {
		j = I >> 5
	}
	if l3 < j {
		J = l3
	} else {
		J = j
	}
	K = 0
	if K <= l3 {
		p = J
	} else {
		p = K
	}
	L = H + p<<1
	if i == L {
	} else {
		N = j - p
		if h < N {
			O = h
		} else {
			O = N
		}
		P = 0
		if P <= h {
			q = O
		} else {
			q = P
		}
		if q <= 0 {
		} else {
			Q = q << 1
			if Q == 0 {
			} else {
				base.MemoryCopy(m, i, L, Q)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(i+h<<1))) = uint16(X)
	m.G0 = c + 16
	return l3
}
func Fn25903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, c, q, b, d, e, R, r, s, S, t, f, u, v, k int32
	var w, x, y, z, l, A, B, C, T, D, n, E, g, h, U, F int32
	var G, V, H, i, I, J, o, K, L, N, O, p, P, W int32
	j = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l3
	q = l3 - 15
	if j < q {
		b = q
	} else {
		b = j
	}
	d = l3 - b
	e = l0 + 72
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&2 != 0 {
		s = l2 + 6
	} else {
		s = R
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_extend16_s(r)
	if t < 0 {
		f = S
	} else {
		f = t >> 5
	}
	if b < f {
		u = b
	} else {
		u = f
	}
	v = 0
	if v <= b {
		k = u
	} else {
		k = v
	}
	w = s + k<<1
	if e == w {
	} else {
		x = f - k
		if d < x {
			y = d
		} else {
			y = x
		}
		z = 0
		if z <= d {
			l = y
		} else {
			l = z
		}
		if l <= 0 {
		} else {
			A = l << 1
			if A == 0 {
			} else {
				base.MemoryCopy(m, e, w, A)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(B)
	C = l3 + 15
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if D < B {
		n = T
	} else {
		n = D >> 5
	}
	if C < n {
		E = C
	} else {
		E = n
	}
	g = E - l3
	h = l0 + 104
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if F&2 != 0 {
		G = l2 + 6
	} else {
		G = U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = base.I32_extend16_s(F)
	if H < 0 {
		i = V
	} else {
		i = H >> 5
	}
	if l3 < i {
		I = l3
	} else {
		I = i
	}
	J = 0
	if J <= l3 {
		o = I
	} else {
		o = J
	}
	K = G + o<<1
	if h == K {
	} else {
		L = i - o
		if g < L {
			N = g
		} else {
			N = L
		}
		O = 0
		if O <= g {
			p = N
		} else {
			p = O
		}
		if p <= 0 {
		} else {
			P = p << 1
			if P == 0 {
			} else {
				base.MemoryCopy(m, h, K, P)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(h+g<<1))) = uint16(W)
	m.G0 = c + 16
	return l3
}
func Fn26109(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, h, f, s, g, i, j, k, l, e, c, t, n, u int32
	var o int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	m.StepsLeft = a - 1
	r = m.Wasi_snapshot_preview1.Environ_sizes_get(m, d+12, d+8)
	b = m.M
	a = m.StepsLeft
	if r&65535 == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn26075(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(b, _consts[80])) = o
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 0 {
		goto g
	}
	f = h + 1
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	g = Fn26300(m, s)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	i = 4
	j = 0
	if f == j {
		e = j
		goto c
	}
	p = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(i)
	k = base.I32_wrap_i64(p)
	if uint32(f|i) < 65536 {
		e = k
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != 0 {
		goto h
	}
	l = k
i:
	e = l
c:
	m.StepsLeft = a - 1
	c = Fn26300(m, e)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	n = 0
	if base.B2i32(t&3 == n)|base.B2i32(e == n) != 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), e)
d:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn26301(m, g)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn26075(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 75681448
	goto a
j:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Environ_get(m, c, g)
	b = m.M
	a = m.StepsLeft
	if u&65535 == 0 {
		o = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn26301(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
h:
	l = -1
	goto i
}
func Fn26124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, e, f, g, h, n, o, p, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn26107(m, l0, c+8, 75681464, 75681468, 1)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[178]))
	m.StepsLeft = a - 1
	f = Fn26107(m, l1, c+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[179]))
	h = 0
	m.StepsLeft = a - 1
	n = Fn26287(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn26287(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = m.Wasi_snapshot_preview1.Path_rename(m, d, e, n, f, g, o)
	b = m.M
	a = m.StepsLeft
	i = p & 65535
	if i == h {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = i
	j = -1
b:
	k = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	*(*int32)(unsafe.Add(b, _consts[25])) = 44
	k = -1
	goto c
}
func Fn26132(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, g, C, h, D, E, i, F, c, q, G, r, H, I, J, s int32
	var t, K, u, L, j, N, d, k, l, ab, ac, n, O, e, v, f int32
	var P, Q, w, o, x, y, R, S, z, T, U, V, W, X, Y, ad int32
	var Z, ae, p, A, aa int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B == 0 {
		goto g
	}
	if B != 61 {
		goto h
	}
	k = l0
d:
	if l0 != k {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, _consts[25])) = 28
	m.StepsLeft = a
	return -1
k:
	ac = *(*int32)(unsafe.Add(b, _consts[80]))
	if ac == -1 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(b, _consts[80]))
	if n == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(n)))
	if O == 0 {
		goto c
	}
	e = n
	v = n
	f = O
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto p
	}
	Q = 1
	w = l0 + Q
	o = f
	x = l - Q
	y = P
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == R)|(base.B2i32(y != S)|base.B2i32(S == R)) != 0 {
		V = o
		W = y
		goto r
	}
	z = 1
	T = o + z
	U = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if U != 0 {
		w = w + z
		o = T
		x = x - z
		y = U
		goto q
	}
	V = T
	W = 0
r:
	X = V
	Y = W
s:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - ad
t:
	if Z != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f+l))))
	if ae != 61 {
		goto e
	}
	p = e
u:
	A = v + 4
	aa = *(*int32)(unsafe.Add(b, uint32(A)))
	if aa != 0 {
		e = p
		v = A
		f = aa
		goto n
	}
	if p == A {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
c:
	m.StepsLeft = a
	return 0
b:
	k = d
	goto d
a:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	G = -2139062144
	if (16843008-q|q)&G != G {
		u = c
		goto f
	}
	r = c
	H = q
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = H ^ 1027423549
	J = -2139062144
	if (16843008-I|I)&J != J {
		u = r
		goto f
	}
	s = r + 4
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	K = -2139062144
	if (16843008-t|t)&K == K {
		r = s
		H = t
		goto v
	}
	u = s
f:
	L = u - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = L + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if N == 0 {
		d = j
		goto b
	}
	if N != 61 {
		L = j
		goto w
	}
	d = j
	goto b
h:
	g = l0 + 1
	if g&3 == 0 {
		goto x
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto y
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(D == 0)|base.B2i32(D == 61) != 0 {
		d = h
		goto b
	}
	E = 3
	i = l0 + E
	if i&E == 0 {
		goto z
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(F == 0)|base.B2i32(F == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
g:
	k = l0
	goto d
x:
	c = g
	goto a
y:
	c = h
	goto a
z:
	c = i
	goto a
i:
	l = k - l0
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ab == 0 {
		goto k
	}
	goto j
l:
	m.StepsLeft = a - 1
	Fn26109(m)
	b = m.M
	a = m.StepsLeft
	goto m
e:
	if e != v {
		goto A
	}
B:
	p = e + 4
	goto u
o:
	Z = 0
	goto t
p:
	X = f
	Y = 0
	goto s
A:
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	goto B
}
func Fn26205(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if uint32(e) <= 1074 {
		goto b
	}
	h = l0
c:
	return h
b:
	if uint32(e) <= 1021 {
		goto d
	}
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) != 0 {
		goto e
	}
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto a
	}
	c = base.F64_add(f, float64(1))
a:
	if d < 0 {
		goto f
	}
	g = c
g:
	h = g
	goto c
d:
	return base.F64_mul(l0, float64(0))
e:
	c = base.F64_add(base.F64_add(a, b), float64(-1))
	goto a
f:
	g = base.F64_neg(c)
	goto g
}
func Fn26206(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if 1024 <= l1 {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if uint32(l1) < 2047 {
			a = c
			b = l1 - 1023
		} else {
			e = 3069
			if uint32(e) <= uint32(l1) {
				f = e
			} else {
				f = l1
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f - 2046
		}
	} else {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if 4294965304 < uint32(l1) {
				a = d
				b = l1 + 969
			} else {
				g = -2960
				if uint32(l1) <= uint32(g) {
					h = g
				} else {
					h = l1
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			}
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn26212(m *base.Module, l0 float32) float32 {
	var i, d, U, y, z, V, a, F, W, v, X, Y, Z, o, aa, ab float32
	var G, ac, ad, ae, af, H, j, e, ag, A, B, ah, b, I, ai, w float32
	var aj, ak, al, p, am, an, J, ao, ap, aq, ar, K, g, f, as, C float32
	var D, at, c, L, au, x, av, aw, ax, q, ay, az, M, aA, aB, aC float32
	var aD, N, h, r, aE float32
	var E, O, s, aF, P, k, aG, Q, t, aH, R, l, aI, S, u, aJ int32
	var T, n, aK int32
	i = base.F32_abs(l0)
	E = base.I32_reinterpret_f32(i)
	if 1057791829 <= uint32(E) {
		goto n
	}
	if 1048757625 <= uint32(E) {
		goto o
	}
	if uint32(E) < 8388608 {
		r = i
		goto d
	}
	f = base.F32_mul(i, float32(-2))
	S = base.I32_reinterpret_f32(f)
	u = S & 2147483647
	if 1100331076 <= uint32(u) {
		goto p
	}
	if uint32(u) < 1051816473 {
		goto q
	}
	if 1065686417 < uint32(u) {
		goto e
	}
	if 0 <= S {
		goto r
	}
	T = -1
	C = float32(-9.058001e-06)
	D = base.F32_add(f, float32(0.6931381))
f:
	at = base.F32_sub(D, C)
	c = at
	n = T
	L = base.F32_sub(base.F32_sub(D, at), C)
s:
	au = base.F32_mul(c, float32(0.5))
	x = base.F32_mul(c, au)
	av = base.F32_add(base.F32_mul(x, base.F32_add(base.F32_mul(x, float32(0.001580717)), float32(-0.033333212))), float32(1))
	aw = base.F32_sub(float32(3), base.F32_mul(av, au))
	ax = base.F32_mul(x, base.F32_div(base.F32_sub(av, aw), base.F32_sub(float32(6), base.F32_mul(c, aw))))
	if n == 0 {
		goto t
	}
	q = base.F32_sub(base.F32_sub(base.F32_mul(c, base.F32_sub(ax, L)), L), x)
	switch n + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aK = n << 23
	az = base.F32_reinterpret_i32(aK + 1065353216)
	if 57 <= uint32(n) {
		goto w
	}
	aB = float32(1)
	aC = base.F32_reinterpret_i32(1065353216 - aK)
	if uint32(n) <= 22 {
		goto x
	}
	aD = base.F32_add(base.F32_sub(c, base.F32_add(q, aC)), aB)
y:
	N = base.F32_mul(aD, az)
g:
	h = N
a:
	r = base.F32_div(base.F32_neg(h), base.F32_add(h, float32(2)))
d:
	if base.I32_reinterpret_f32(l0) < 0 {
		goto z
	}
	aE = r
A:
	return aE
n:
	if 1092616193 <= uint32(E) {
		goto B
	}
	d = base.F32_add(i, i)
	O = base.I32_reinterpret_f32(d)
	s = O & 2147483647
	if 1100331076 <= uint32(s) {
		goto C
	}
	if uint32(s) < 1051816473 {
		goto D
	}
	if 1065686417 < uint32(s) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	P = -1
	y = float32(-9.058001e-06)
	z = base.F32_add(d, float32(0.6931381))
i:
	V = base.F32_sub(z, y)
	a = V
	k = P
	F = base.F32_sub(base.F32_sub(z, V), y)
F:
	W = base.F32_mul(a, float32(0.5))
	v = base.F32_mul(a, W)
	X = base.F32_add(base.F32_mul(v, base.F32_add(base.F32_mul(v, float32(0.001580717)), float32(-0.033333212))), float32(1))
	Y = base.F32_sub(float32(3), base.F32_mul(X, W))
	Z = base.F32_mul(v, base.F32_div(base.F32_sub(X, Y), base.F32_sub(float32(6), base.F32_mul(a, Y))))
	if k == 0 {
		goto G
	}
	o = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(Z, F)), F), v)
	switch k + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	aG = k << 23
	ab = base.F32_reinterpret_i32(aG + 1065353216)
	if 57 <= uint32(k) {
		goto J
	}
	ad = float32(1)
	ae = base.F32_reinterpret_i32(1065353216 - aG)
	if uint32(k) <= 22 {
		goto K
	}
	af = base.F32_add(base.F32_sub(a, base.F32_add(o, ae)), ad)
L:
	H = base.F32_mul(af, ab)
j:
	j = H
b:
	r = base.F32_sub(float32(1), base.F32_div(float32(2), base.F32_add(j, float32(2))))
	goto d
B:
	r = base.F32_add(base.F32_div(float32(0), i), float32(1))
	goto d
D:
	if uint32(s) < 855638016 {
		H = d
		goto j
	}
	a = d
	k = 0
	F = float32(0)
	goto F
h:
	aF = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d, float32(1.442695)), base.F32_copysign(float32(0.5), d)))
	U = base.F32_convert_i32_s(aF)
	P = aF
	y = base.F32_mul(U, float32(9.058001e-06))
	z = base.F32_add(d, base.F32_mul(U, float32(-0.6931381)))
	goto i
C:
	if 2139095040 < uint32(s) {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if uint32(s) < 1118925336 {
		goto h
	}
	j = base.F32_mul(d, float32(1.7014118e+38))
	goto b
M:
	j = float32(-1)
	goto b
E:
	P = 1
	y = float32(9.058001e-06)
	z = base.F32_add(d, float32(-0.6931381))
	goto i
G:
	j = base.F32_sub(a, base.F32_sub(base.F32_mul(a, Z), v))
	goto b
I:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto N
	}
	aa = base.F32_sub(a, o)
	j = base.F32_add(base.F32_add(aa, aa), float32(1))
	goto b
H:
	j = base.F32_add(base.F32_mul(base.F32_sub(a, o), float32(0.5)), float32(-0.5))
	goto b
N:
	j = base.F32_mul(base.F32_sub(o, base.F32_add(a, float32(0.5))), float32(-2))
	goto b
J:
	G = base.F32_add(base.F32_sub(a, o), float32(1))
	if k == 128 {
		goto O
	}
	ac = base.F32_mul(G, ab)
P:
	j = base.F32_add(ac, float32(-1))
	goto b
O:
	ac = base.F32_mul(base.F32_add(G, G), float32(1.7014118e+38))
	goto P
K:
	af = base.F32_add(base.F32_sub(ad, ae), base.F32_sub(a, o))
	goto L
o:
	e = base.F32_add(i, i)
	Q = base.I32_reinterpret_f32(e)
	t = Q & 2147483647
	if 1100331076 <= uint32(t) {
		goto Q
	}
	if uint32(t) < 1051816473 {
		goto R
	}
	if 1065686417 < uint32(t) {
		goto k
	}
	if 0 <= Q {
		goto S
	}
	R = -1
	A = float32(-9.058001e-06)
	B = base.F32_add(e, float32(0.6931381))
l:
	ah = base.F32_sub(B, A)
	b = ah
	l = R
	I = base.F32_sub(base.F32_sub(B, ah), A)
T:
	ai = base.F32_mul(b, float32(0.5))
	w = base.F32_mul(b, ai)
	aj = base.F32_add(base.F32_mul(w, base.F32_add(base.F32_mul(w, float32(0.001580717)), float32(-0.033333212))), float32(1))
	ak = base.F32_sub(float32(3), base.F32_mul(aj, ai))
	al = base.F32_mul(w, base.F32_div(base.F32_sub(aj, ak), base.F32_sub(float32(6), base.F32_mul(b, ak))))
	if l == 0 {
		goto U
	}
	p = base.F32_sub(base.F32_sub(base.F32_mul(b, base.F32_sub(al, I)), I), w)
	switch l + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	aI = l << 23
	an = base.F32_reinterpret_i32(aI + 1065353216)
	if 57 <= uint32(l) {
		goto X
	}
	ap = float32(1)
	aq = base.F32_reinterpret_i32(1065353216 - aI)
	if uint32(l) <= 22 {
		goto Y
	}
	ar = base.F32_add(base.F32_sub(b, base.F32_add(p, aq)), ap)
Z:
	K = base.F32_mul(ar, an)
m:
	g = K
c:
	r = base.F32_div(g, base.F32_add(g, float32(2)))
	goto d
R:
	if uint32(t) < 855638016 {
		K = e
		goto m
	}
	b = e
	l = 0
	I = float32(0)
	goto T
k:
	aH = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e, float32(1.442695)), base.F32_copysign(float32(0.5), e)))
	ag = base.F32_convert_i32_s(aH)
	R = aH
	A = base.F32_mul(ag, float32(9.058001e-06))
	B = base.F32_add(e, base.F32_mul(ag, float32(-0.6931381)))
	goto l
Q:
	if 2139095040 < uint32(t) {
		K = e
		goto m
	}
	if Q < 0 {
		goto aa
	}
	if uint32(t) < 1118925336 {
		goto k
	}
	g = base.F32_mul(e, float32(1.7014118e+38))
	goto c
aa:
	g = float32(-1)
	goto c
S:
	R = 1
	A = float32(9.058001e-06)
	B = base.F32_add(e, float32(-0.6931381))
	goto l
U:
	g = base.F32_sub(b, base.F32_sub(base.F32_mul(b, al), w))
	goto c
W:
	if base.F32_lt(b, float32(-0.25)) != 0 {
		goto ab
	}
	am = base.F32_sub(b, p)
	g = base.F32_add(base.F32_add(am, am), float32(1))
	goto c
V:
	g = base.F32_add(base.F32_mul(base.F32_sub(b, p), float32(0.5)), float32(-0.5))
	goto c
ab:
	g = base.F32_mul(base.F32_sub(p, base.F32_add(b, float32(0.5))), float32(-2))
	goto c
X:
	J = base.F32_add(base.F32_sub(b, p), float32(1))
	if l == 128 {
		goto ac
	}
	ao = base.F32_mul(J, an)
ad:
	g = base.F32_add(ao, float32(-1))
	goto c
ac:
	ao = base.F32_mul(base.F32_add(J, J), float32(1.7014118e+38))
	goto ad
Y:
	ar = base.F32_add(base.F32_sub(ap, aq), base.F32_sub(b, p))
	goto Z
q:
	if uint32(u) < 855638016 {
		N = f
		goto g
	}
	c = f
	n = 0
	L = float32(0)
	goto s
e:
	aJ = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(f, float32(1.442695)), base.F32_copysign(float32(0.5), f)))
	as = base.F32_convert_i32_s(aJ)
	T = aJ
	C = base.F32_mul(as, float32(9.058001e-06))
	D = base.F32_add(f, base.F32_mul(as, float32(-0.6931381)))
	goto f
p:
	if 2139095040 < uint32(u) {
		N = f
		goto g
	}
	if S < 0 {
		goto ae
	}
	if uint32(u) < 1118925336 {
		goto e
	}
	h = base.F32_mul(f, float32(1.7014118e+38))
	goto a
ae:
	h = float32(-1)
	goto a
r:
	T = 1
	C = float32(9.058001e-06)
	D = base.F32_add(f, float32(-0.6931381))
	goto f
t:
	h = base.F32_sub(c, base.F32_sub(base.F32_mul(c, ax), x))
	goto a
v:
	if base.F32_lt(c, float32(-0.25)) != 0 {
		goto af
	}
	ay = base.F32_sub(c, q)
	h = base.F32_add(base.F32_add(ay, ay), float32(1))
	goto a
u:
	h = base.F32_add(base.F32_mul(base.F32_sub(c, q), float32(0.5)), float32(-0.5))
	goto a
af:
	h = base.F32_mul(base.F32_sub(q, base.F32_add(c, float32(0.5))), float32(-2))
	goto a
w:
	M = base.F32_add(base.F32_sub(c, q), float32(1))
	if n == 128 {
		goto ag
	}
	aA = base.F32_mul(M, az)
ah:
	h = base.F32_add(aA, float32(-1))
	goto a
ag:
	aA = base.F32_mul(base.F32_add(M, M), float32(1.7014118e+38))
	goto ah
x:
	aD = base.F32_add(base.F32_sub(aB, aC), base.F32_sub(c, q))
	goto y
z:
	aE = base.F32_neg(r)
	goto A
}
func Fn26246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g int64
	var e, h, i, j, f, k, l, n, o, p, q, r int32
	_ = l
	if 3 <= uint32(l2) {
		goto d
	}
	c = base.I64_extend_i32_s(l1)
	if l2 != 1 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = c - base.I64_extend_i32_s(e-h)
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == j {
		goto b
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32, int64, int32) int64)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if g < 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r & -17
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
}
func Fn26368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l1) <= 127 {
		d = l1
		goto b
	}
	if uint32(l1-160) < 88 {
		a = -160
		b = 24174560
		goto a
	}
	if uint32(l1-1024) < uint32(l3) {
		a = -1024
		b = l4
		goto a
	}
	if uint32(l1-8728) < 80 {
		a = -8728
		b = 24174816
		goto a
	}
	if l1&-8 == 8992 {
		goto c
	}
	if 167 < uint32(l1-9472) {
		goto d
	}
	a = -9472
	b = l2
a:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b+a))))
	if c != 0 {
		d = c
		goto b
	}
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l0))) = uint8(d)
	return 1
c:
	a = -8992
	b = 24174896
	goto a
d:
	return -1
}
func Fn26413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, d, e, t, i, f, j, u, k, l, g, v, w, x, n int32
	var y, o, z, p, A, q, B, r, C, c int32
	h = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 == h {
		c = h
		goto b
	}
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		c = e
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto c
	}
	f = l1
	j = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn26280(m, 8674819, j)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto e
	}
	k = f + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		f = k
		j = l
		goto d
	}
c:
	g = 0
f:
	if g == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn17075(m, g, d+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(p-l5) <= uint32(l4) {
		goto h
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+l2))) = uint8(p)
	c = e
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	g = f
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, n, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = n
	goto b
h:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, q, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 218, r, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn26472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[154]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[154]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[155]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[154]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[154]))))
	return int32(uint32(h)>>(uint(l2)%32)) & l1
}
func Fn26474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[157]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[157]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[158]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[157]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[157]))))
	return base.B2i32(h&31 == l1)
}
func Fn26483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[154]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[154]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[155]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[154]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[154]))))
	return int32(uint32(i)>>(uint(l1)%32)) & d
}
func Fn26490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, e, n, x, d, c, y, z, o, f, A, B, C, D, E int32
	var F, G, H, I, p, g, J, K, L, N, O, P, Q, R, S, T int32
	var U int32
	var V, W, q, X, Y, Z, r, aa int64
	var i, s, t, k, j, u, v, l, ab float64
	_, _, _, _ = A, F, J, T
	h = 0
	w = m.G0
	e = w - 864
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+860)) = h
	m.StepsLeft = b - 1
	n = Fn21989(m, e+4, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = e + 860
	m.StepsLeft = b - 1
	c = Fn23910(m, e+208, n, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	z = m.G0
	o = 16
	f = z - o
	m.G0 = f
	m.StepsLeft = b - 1
	A = Fn26079(m, f)
	a = m.M
	b = m.StepsLeft
	V = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	q = 1000
	X = base.I64_div_s(W, q)
	i = base.F64_convert_i64_s(V*q + X)
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	F = Fn21985(m, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+860))
	if H <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	T = Fn23439(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = e + 864
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
h:
	s = float64(1.838821689216e+17)
	if base.F64_gt(i, s) != 0 {
		goto k
	}
	t = float64(-1.84303902528e+17)
	if base.F64_lt(i, t) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn22163(m, i)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		k = i
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if C != 0 {
		k = s
		goto d
	}
	goto c
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if D != 0 {
		k = t
		goto d
	}
	goto c
i:
	I = m.G0
	p = 16
	g = I - p
	m.G0 = g
	m.StepsLeft = b - 1
	J = Fn26079(m, g)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(g)))
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	r = 1000
	aa = base.I64_div_s(Z, r)
	j = base.F64_convert_i64_s(Y*r + aa)
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn23471(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn23451(m, c, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ab
	m.StepsLeft = b - 1
	R = Fn23455(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
m:
	u = float64(1.838821689216e+17)
	if base.F64_gt(j, u) != 0 {
		goto n
	}
	v = float64(-1.84303902528e+17)
	if base.F64_lt(j, v) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	O = Fn22163(m, j)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		l = j
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if L != 0 {
		l = u
		goto e
	}
	goto b
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if N != 0 {
		l = v
		goto e
	}
	goto b
	goto b
}
func Fn26502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, e, k, x, y, z, d, c, A, B, o, f, C, D, E int32
	var F, G, H, I, J, K, p, g, L, N, O, P, Q, R, S, T int32
	var U, V, W int32
	var X, Y, q, Z, aa, ab, r, ac int64
	var i, s, t, l, j, u, v, n, ad float64
	_, _, _, _ = C, H, L, V
	h = 0
	w = m.G0
	e = w - 832
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+828)) = h
	m.StepsLeft = b - 1
	k = Fn21989(m, e+4, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn25379(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = e + 828
	m.StepsLeft = b - 1
	c = Fn23437(m, e+208, y, k, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	B = m.G0
	o = 16
	f = B - o
	m.G0 = f
	m.StepsLeft = b - 1
	C = Fn26079(m, f)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	q = 1000
	Z = base.I64_div_s(Y, q)
	i = base.F64_convert_i64_s(X*q + Z)
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	H = Fn21985(m, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+828))
	if J <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	V = Fn23439(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		m.G0 = e + 832
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
h:
	s = float64(1.838821689216e+17)
	if base.F64_gt(i, s) != 0 {
		goto k
	}
	t = float64(-1.84303902528e+17)
	if base.F64_lt(i, t) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn22163(m, i)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		l = i
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if E != 0 {
		l = s
		goto d
	}
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if F != 0 {
		l = t
		goto d
	}
	goto c
i:
	K = m.G0
	p = 16
	g = K - p
	m.G0 = g
	m.StepsLeft = b - 1
	L = Fn26079(m, g)
	a = m.M
	b = m.StepsLeft
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	r = 1000
	ac = base.I64_div_s(ab, r)
	j = base.F64_convert_i64_s(aa*r + ac)
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn23471(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn23451(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ad
	m.StepsLeft = b - 1
	T = Fn23455(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
m:
	u = float64(1.838821689216e+17)
	if base.F64_gt(j, u) != 0 {
		goto n
	}
	v = float64(-1.84303902528e+17)
	if base.F64_lt(j, v) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn22163(m, j)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		n = j
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if O != 0 {
		n = u
		goto e
	}
	goto b
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if P != 0 {
		n = v
		goto e
	}
	goto b
	goto b
}
func Fn26610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d - l3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8793079, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - l2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
